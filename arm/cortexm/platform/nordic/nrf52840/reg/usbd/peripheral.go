//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package usbd

import (
	"unsafe"
	"volatile"
)

var (
	Usbd = (*_usbd)(unsafe.Pointer(uintptr(0x40027000)))
)

type _usbd struct {
	_                 [4]byte
	Tasksstartepin    [8]RegisterTasksstartepinType
	Tasksstartisoin   RegisterTasksstartisoinType
	Tasksstartepout   [8]RegisterTasksstartepoutType
	Tasksstartisoout  RegisterTasksstartisooutType
	Tasksep0rcvout    RegisterTasksep0rcvoutType
	Tasksep0status    RegisterTasksep0statusType
	Tasksep0stall     RegisterTasksep0stallType
	Tasksdpdmdrive    RegisterTasksdpdmdriveType
	Tasksdpdmnodrive  RegisterTasksdpdmnodriveType
	_                 [160]byte
	Eventsusbreset    RegisterEventsusbresetType
	Eventsstarted     RegisterEventsstartedType
	Eventsendepin     [8]RegisterEventsendepinType
	Eventsep0datadone RegisterEventsep0datadoneType
	Eventsendisoin    RegisterEventsendisoinType
	Eventsendepout    [8]RegisterEventsendepoutType
	Eventsendisoout   RegisterEventsendisooutType
	Eventssof         RegisterEventssofType
	Eventsusbevent    RegisterEventsusbeventType
	Eventsep0setup    RegisterEventsep0setupType
	Eventsepdata      RegisterEventsepdataType
	_                 [156]byte
	Shorts            RegisterShortsType
	_                 [252]byte
	Inten             RegisterIntenType
	Intenset          RegisterIntensetType
	Intenclr          RegisterIntenclrType
	_                 [244]byte
	Eventcause        RegisterEventcauseType
	_                 [28]byte
	Halted            _subHalted
	_                 [4]byte
	Epstatus          RegisterEpstatusType
	Epdatastatus      RegisterEpdatastatusType
	Usbaddr           RegisterUsbaddrType
	_                 [12]byte
	Bmrequesttype     RegisterBmrequesttypeType
	Brequest          RegisterBrequestType
	Wvaluel           RegisterWvaluelType
	Wvalueh           RegisterWvaluehType
	Windexl           RegisterWindexlType
	Windexh           RegisterWindexhType
	Wlengthl          RegisterWlengthlType
	Wlengthh          RegisterWlengthhType
	Size              _subSize
	_                 [60]byte
	Enable            RegisterEnableType
	Usbpullup         RegisterUsbpullupType
	Dpdmvalue         RegisterDpdmvalueType
	Dtoggle           RegisterDtoggleType
	Epinen            RegisterEpinenType
	Epouten           RegisterEpoutenType
	Epstall           RegisterEpstallType
	Isosplit          RegisterIsosplitType
	Framecntr         RegisterFramecntrType
	_                 [8]byte
	Lowpower          RegisterLowpowerType
	Isoinconfig       RegisterIsoinconfigType
	_                 [204]byte
	Epin              [8]_subEpin
	Isoin             _subIsoin
	_                 [84]byte
	Epout             [8]_subEpout
	Isoout            _subIsoout
}

type _subHalted struct {
	Epin  [8]RegisterEpinType
	_     [4]byte
	Epout [8]RegisterHaltedepoutType
}

type _subSize struct {
	Epout  [8]RegisterSizeepoutType
	Isoout RegisterIsooutType
}

type _subEpin struct {
	Ptr    RegisterPtrType
	Maxcnt RegisterEpinmaxcntType
	Amount RegisterEpinamountType
	_      [8]byte
}

type _subIsoin struct {
	Ptr    RegisterPtrType
	Maxcnt RegisterIsoinmaxcntType
	Amount RegisterIsoinamountType
}

type _subEpout struct {
	Ptr    RegisterPtrType
	Maxcnt RegisterEpoutmaxcntType
	Amount RegisterEpoutamountType
	_      [8]byte
}

type _subIsoout struct {
	Ptr    RegisterPtrType
	Maxcnt RegisterIsooutmaxcntType
	Amount RegisterIsooutamountType
}

// RegisterTasksstartepinType Description collection: Captures the EPIN[n].PTR and EPIN[n].MAXCNT registers values, and enables endpoint IN n to respond to traffic from host
type RegisterTasksstartepinType uint32

func (r *RegisterTasksstartepinType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksstartepinType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksstartepinType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksstartepinType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksstartepinType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksstartepinFieldTasks_startepinEnumType bool

const (
	// RegisterTasksstartepinFieldTasksstartepinEnumTrigger Trigger task
	RegisterTasksstartepinFieldTasksstartepinEnumTrigger RegisterTasksstartepinFieldTasks_startepinEnumType = true

	RegisterTasksstartepinFieldTasksstartepinShift = 0
	RegisterTasksstartepinFieldTasksstartepinMask  = 0x1
)

// SetTasksstartepin Captures the EPIN[n].PTR and EPIN[n].MAXCNT registers values, and enables endpoint IN n to respond to traffic from host
func (r *RegisterTasksstartepinType) SetTasksstartepin(value RegisterTasksstartepinFieldTasks_startepinEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstartepinFieldTasksstartepinMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstartepinFieldTasksstartepinMask)
	}
}

// RegisterTasksstartisoinType Captures the ISOIN.PTR and ISOIN.MAXCNT registers values, and enables sending data on ISO endpoint
type RegisterTasksstartisoinType uint32

func (r *RegisterTasksstartisoinType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksstartisoinType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksstartisoinType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksstartisoinType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksstartisoinType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksstartisoinFieldTasks_startisoinEnumType bool

const (
	// RegisterTasksstartisoinFieldTasksstartisoinEnumTrigger Trigger task
	RegisterTasksstartisoinFieldTasksstartisoinEnumTrigger RegisterTasksstartisoinFieldTasks_startisoinEnumType = true

	RegisterTasksstartisoinFieldTasksstartisoinShift = 0
	RegisterTasksstartisoinFieldTasksstartisoinMask  = 0x1
)

// SetTasksstartisoin Captures the ISOIN.PTR and ISOIN.MAXCNT registers values, and enables sending data on ISO endpoint
func (r *RegisterTasksstartisoinType) SetTasksstartisoin(value RegisterTasksstartisoinFieldTasks_startisoinEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstartisoinFieldTasksstartisoinMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstartisoinFieldTasksstartisoinMask)
	}
}

// RegisterTasksstartepoutType Description collection: Captures the EPOUT[n].PTR and EPOUT[n].MAXCNT registers values, and enables endpoint n to respond to traffic from host
type RegisterTasksstartepoutType uint32

func (r *RegisterTasksstartepoutType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksstartepoutType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksstartepoutType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksstartepoutType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksstartepoutType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksstartepoutFieldTasks_startepoutEnumType bool

const (
	// RegisterTasksstartepoutFieldTasksstartepoutEnumTrigger Trigger task
	RegisterTasksstartepoutFieldTasksstartepoutEnumTrigger RegisterTasksstartepoutFieldTasks_startepoutEnumType = true

	RegisterTasksstartepoutFieldTasksstartepoutShift = 0
	RegisterTasksstartepoutFieldTasksstartepoutMask  = 0x1
)

// SetTasksstartepout Captures the EPOUT[n].PTR and EPOUT[n].MAXCNT registers values, and enables endpoint n to respond to traffic from host
func (r *RegisterTasksstartepoutType) SetTasksstartepout(value RegisterTasksstartepoutFieldTasks_startepoutEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstartepoutFieldTasksstartepoutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstartepoutFieldTasksstartepoutMask)
	}
}

// RegisterTasksstartisooutType Captures the ISOOUT.PTR and ISOOUT.MAXCNT registers values, and enables receiving of data on ISO endpoint
type RegisterTasksstartisooutType uint32

func (r *RegisterTasksstartisooutType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksstartisooutType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksstartisooutType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksstartisooutType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksstartisooutType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksstartisooutFieldTasks_startisooutEnumType bool

const (
	// RegisterTasksstartisooutFieldTasksstartisooutEnumTrigger Trigger task
	RegisterTasksstartisooutFieldTasksstartisooutEnumTrigger RegisterTasksstartisooutFieldTasks_startisooutEnumType = true

	RegisterTasksstartisooutFieldTasksstartisooutShift = 0
	RegisterTasksstartisooutFieldTasksstartisooutMask  = 0x1
)

// SetTasksstartisoout Captures the ISOOUT.PTR and ISOOUT.MAXCNT registers values, and enables receiving of data on ISO endpoint
func (r *RegisterTasksstartisooutType) SetTasksstartisoout(value RegisterTasksstartisooutFieldTasks_startisooutEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstartisooutFieldTasksstartisooutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstartisooutFieldTasksstartisooutMask)
	}
}

// RegisterTasksep0rcvoutType Allows OUT data stage on control endpoint 0
type RegisterTasksep0rcvoutType uint32

func (r *RegisterTasksep0rcvoutType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksep0rcvoutType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksep0rcvoutType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksep0rcvoutType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksep0rcvoutType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksep0rcvoutFieldTasks_ep0rcvoutEnumType bool

const (
	// RegisterTasksep0rcvoutFieldTasksep0rcvoutEnumTrigger Trigger task
	RegisterTasksep0rcvoutFieldTasksep0rcvoutEnumTrigger RegisterTasksep0rcvoutFieldTasks_ep0rcvoutEnumType = true

	RegisterTasksep0rcvoutFieldTasksep0rcvoutShift = 0
	RegisterTasksep0rcvoutFieldTasksep0rcvoutMask  = 0x1
)

// SetTasksep0rcvout Allows OUT data stage on control endpoint 0
func (r *RegisterTasksep0rcvoutType) SetTasksep0rcvout(value RegisterTasksep0rcvoutFieldTasks_ep0rcvoutEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksep0rcvoutFieldTasksep0rcvoutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksep0rcvoutFieldTasksep0rcvoutMask)
	}
}

// RegisterTasksep0statusType Allows status stage on control endpoint 0
type RegisterTasksep0statusType uint32

func (r *RegisterTasksep0statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksep0statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksep0statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksep0statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksep0statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksep0statusFieldTasks_ep0statusEnumType bool

const (
	// RegisterTasksep0statusFieldTasksep0statusEnumTrigger Trigger task
	RegisterTasksep0statusFieldTasksep0statusEnumTrigger RegisterTasksep0statusFieldTasks_ep0statusEnumType = true

	RegisterTasksep0statusFieldTasksep0statusShift = 0
	RegisterTasksep0statusFieldTasksep0statusMask  = 0x1
)

// SetTasksep0status Allows status stage on control endpoint 0
func (r *RegisterTasksep0statusType) SetTasksep0status(value RegisterTasksep0statusFieldTasks_ep0statusEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksep0statusFieldTasksep0statusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksep0statusFieldTasksep0statusMask)
	}
}

// RegisterTasksep0stallType Stalls data and status stage on control endpoint 0
type RegisterTasksep0stallType uint32

func (r *RegisterTasksep0stallType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksep0stallType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksep0stallType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksep0stallType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksep0stallType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksep0stallFieldTasks_ep0stallEnumType bool

const (
	// RegisterTasksep0stallFieldTasksep0stallEnumTrigger Trigger task
	RegisterTasksep0stallFieldTasksep0stallEnumTrigger RegisterTasksep0stallFieldTasks_ep0stallEnumType = true

	RegisterTasksep0stallFieldTasksep0stallShift = 0
	RegisterTasksep0stallFieldTasksep0stallMask  = 0x1
)

// SetTasksep0stall Stalls data and status stage on control endpoint 0
func (r *RegisterTasksep0stallType) SetTasksep0stall(value RegisterTasksep0stallFieldTasks_ep0stallEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksep0stallFieldTasksep0stallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksep0stallFieldTasksep0stallMask)
	}
}

// RegisterTasksdpdmdriveType Forces D+ and D- lines into the state defined in the DPDMVALUE register
type RegisterTasksdpdmdriveType uint32

func (r *RegisterTasksdpdmdriveType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksdpdmdriveType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksdpdmdriveType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksdpdmdriveType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksdpdmdriveType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksdpdmdriveFieldTasks_dpdmdriveEnumType bool

const (
	// RegisterTasksdpdmdriveFieldTasksdpdmdriveEnumTrigger Trigger task
	RegisterTasksdpdmdriveFieldTasksdpdmdriveEnumTrigger RegisterTasksdpdmdriveFieldTasks_dpdmdriveEnumType = true

	RegisterTasksdpdmdriveFieldTasksdpdmdriveShift = 0
	RegisterTasksdpdmdriveFieldTasksdpdmdriveMask  = 0x1
)

// SetTasksdpdmdrive Forces D+ and D- lines into the state defined in the DPDMVALUE register
func (r *RegisterTasksdpdmdriveType) SetTasksdpdmdrive(value RegisterTasksdpdmdriveFieldTasks_dpdmdriveEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksdpdmdriveFieldTasksdpdmdriveMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksdpdmdriveFieldTasksdpdmdriveMask)
	}
}

// RegisterTasksdpdmnodriveType Stops forcing D+ and D- lines into any state (USB engine takes control)
type RegisterTasksdpdmnodriveType uint32

func (r *RegisterTasksdpdmnodriveType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksdpdmnodriveType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksdpdmnodriveType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksdpdmnodriveType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksdpdmnodriveType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksdpdmnodriveFieldTasks_dpdmnodriveEnumType bool

const (
	// RegisterTasksdpdmnodriveFieldTasksdpdmnodriveEnumTrigger Trigger task
	RegisterTasksdpdmnodriveFieldTasksdpdmnodriveEnumTrigger RegisterTasksdpdmnodriveFieldTasks_dpdmnodriveEnumType = true

	RegisterTasksdpdmnodriveFieldTasksdpdmnodriveShift = 0
	RegisterTasksdpdmnodriveFieldTasksdpdmnodriveMask  = 0x1
)

// SetTasksdpdmnodrive Stops forcing D+ and D- lines into any state (USB engine takes control)
func (r *RegisterTasksdpdmnodriveType) SetTasksdpdmnodrive(value RegisterTasksdpdmnodriveFieldTasks_dpdmnodriveEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksdpdmnodriveFieldTasksdpdmnodriveMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksdpdmnodriveFieldTasksdpdmnodriveMask)
	}
}

// RegisterEventsusbresetType Signals that a USB reset condition has been detected on USB lines
type RegisterEventsusbresetType uint32

func (r *RegisterEventsusbresetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsusbresetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsusbresetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsusbresetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsusbresetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsusbresetFieldEvents_usbresetEnumType bool

const (
	// RegisterEventsusbresetFieldEventsusbresetEnumNotgenerated Event not generated
	RegisterEventsusbresetFieldEventsusbresetEnumNotgenerated RegisterEventsusbresetFieldEvents_usbresetEnumType = false

	// RegisterEventsusbresetFieldEventsusbresetEnumGenerated Event generated
	RegisterEventsusbresetFieldEventsusbresetEnumGenerated RegisterEventsusbresetFieldEvents_usbresetEnumType = true

	RegisterEventsusbresetFieldEventsusbresetShift = 0
	RegisterEventsusbresetFieldEventsusbresetMask  = 0x1
)

// GetEventsusbreset Signals that a USB reset condition has been detected on USB lines
func (r *RegisterEventsusbresetType) GetEventsusbreset() RegisterEventsusbresetFieldEvents_usbresetEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsusbresetFieldEventsusbresetMask) != 0
}

// SetEventsusbreset Signals that a USB reset condition has been detected on USB lines
func (r *RegisterEventsusbresetType) SetEventsusbreset(value RegisterEventsusbresetFieldEvents_usbresetEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsusbresetFieldEventsusbresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsusbresetFieldEventsusbresetMask)
	}
}

// RegisterEventsstartedType Confirms that the EPIN[n].PTR and EPIN[n].MAXCNT, or EPOUT[n].PTR and EPOUT[n].MAXCNT registers have been captured on all endpoints reported in the EPSTATUS register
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

// GetEventsstarted Confirms that the EPIN[n].PTR and EPIN[n].MAXCNT, or EPOUT[n].PTR and EPOUT[n].MAXCNT registers have been captured on all endpoints reported in the EPSTATUS register
func (r *RegisterEventsstartedType) GetEventsstarted() RegisterEventsstartedFieldEvents_startedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsstartedFieldEventsstartedMask) != 0
}

// SetEventsstarted Confirms that the EPIN[n].PTR and EPIN[n].MAXCNT, or EPOUT[n].PTR and EPOUT[n].MAXCNT registers have been captured on all endpoints reported in the EPSTATUS register
func (r *RegisterEventsstartedType) SetEventsstarted(value RegisterEventsstartedFieldEvents_startedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsstartedFieldEventsstartedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsstartedFieldEventsstartedMask)
	}
}

// RegisterEventsendepinType Description collection: The whole EPIN[n] buffer has been consumed. The buffer can be accessed safely by software.
type RegisterEventsendepinType uint32

func (r *RegisterEventsendepinType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsendepinType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsendepinType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsendepinType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsendepinType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsendepinFieldEvents_endepinEnumType bool

const (
	// RegisterEventsendepinFieldEventsendepinEnumNotgenerated Event not generated
	RegisterEventsendepinFieldEventsendepinEnumNotgenerated RegisterEventsendepinFieldEvents_endepinEnumType = false

	// RegisterEventsendepinFieldEventsendepinEnumGenerated Event generated
	RegisterEventsendepinFieldEventsendepinEnumGenerated RegisterEventsendepinFieldEvents_endepinEnumType = true

	RegisterEventsendepinFieldEventsendepinShift = 0
	RegisterEventsendepinFieldEventsendepinMask  = 0x1
)

// GetEventsendepin The whole EPIN[n] buffer has been consumed. The buffer can be accessed safely by software.
func (r *RegisterEventsendepinType) GetEventsendepin() RegisterEventsendepinFieldEvents_endepinEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsendepinFieldEventsendepinMask) != 0
}

// SetEventsendepin The whole EPIN[n] buffer has been consumed. The buffer can be accessed safely by software.
func (r *RegisterEventsendepinType) SetEventsendepin(value RegisterEventsendepinFieldEvents_endepinEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsendepinFieldEventsendepinMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsendepinFieldEventsendepinMask)
	}
}

// RegisterEventsep0datadoneType An acknowledged data transfer has taken place on the control endpoint
type RegisterEventsep0datadoneType uint32

func (r *RegisterEventsep0datadoneType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsep0datadoneType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsep0datadoneType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsep0datadoneType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsep0datadoneType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsep0datadoneFieldEvents_ep0datadoneEnumType bool

const (
	// RegisterEventsep0datadoneFieldEventsep0datadoneEnumNotgenerated Event not generated
	RegisterEventsep0datadoneFieldEventsep0datadoneEnumNotgenerated RegisterEventsep0datadoneFieldEvents_ep0datadoneEnumType = false

	// RegisterEventsep0datadoneFieldEventsep0datadoneEnumGenerated Event generated
	RegisterEventsep0datadoneFieldEventsep0datadoneEnumGenerated RegisterEventsep0datadoneFieldEvents_ep0datadoneEnumType = true

	RegisterEventsep0datadoneFieldEventsep0datadoneShift = 0
	RegisterEventsep0datadoneFieldEventsep0datadoneMask  = 0x1
)

// GetEventsep0datadone An acknowledged data transfer has taken place on the control endpoint
func (r *RegisterEventsep0datadoneType) GetEventsep0datadone() RegisterEventsep0datadoneFieldEvents_ep0datadoneEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsep0datadoneFieldEventsep0datadoneMask) != 0
}

// SetEventsep0datadone An acknowledged data transfer has taken place on the control endpoint
func (r *RegisterEventsep0datadoneType) SetEventsep0datadone(value RegisterEventsep0datadoneFieldEvents_ep0datadoneEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsep0datadoneFieldEventsep0datadoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsep0datadoneFieldEventsep0datadoneMask)
	}
}

// RegisterEventsendisoinType The whole ISOIN buffer has been consumed. The buffer can be accessed safely by software.
type RegisterEventsendisoinType uint32

func (r *RegisterEventsendisoinType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsendisoinType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsendisoinType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsendisoinType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsendisoinType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsendisoinFieldEvents_endisoinEnumType bool

const (
	// RegisterEventsendisoinFieldEventsendisoinEnumNotgenerated Event not generated
	RegisterEventsendisoinFieldEventsendisoinEnumNotgenerated RegisterEventsendisoinFieldEvents_endisoinEnumType = false

	// RegisterEventsendisoinFieldEventsendisoinEnumGenerated Event generated
	RegisterEventsendisoinFieldEventsendisoinEnumGenerated RegisterEventsendisoinFieldEvents_endisoinEnumType = true

	RegisterEventsendisoinFieldEventsendisoinShift = 0
	RegisterEventsendisoinFieldEventsendisoinMask  = 0x1
)

// GetEventsendisoin The whole ISOIN buffer has been consumed. The buffer can be accessed safely by software.
func (r *RegisterEventsendisoinType) GetEventsendisoin() RegisterEventsendisoinFieldEvents_endisoinEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsendisoinFieldEventsendisoinMask) != 0
}

// SetEventsendisoin The whole ISOIN buffer has been consumed. The buffer can be accessed safely by software.
func (r *RegisterEventsendisoinType) SetEventsendisoin(value RegisterEventsendisoinFieldEvents_endisoinEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsendisoinFieldEventsendisoinMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsendisoinFieldEventsendisoinMask)
	}
}

// RegisterEventsendepoutType Description collection: The whole EPOUT[n] buffer has been consumed. The buffer can be accessed safely by software.
type RegisterEventsendepoutType uint32

func (r *RegisterEventsendepoutType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsendepoutType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsendepoutType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsendepoutType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsendepoutType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsendepoutFieldEvents_endepoutEnumType bool

const (
	// RegisterEventsendepoutFieldEventsendepoutEnumNotgenerated Event not generated
	RegisterEventsendepoutFieldEventsendepoutEnumNotgenerated RegisterEventsendepoutFieldEvents_endepoutEnumType = false

	// RegisterEventsendepoutFieldEventsendepoutEnumGenerated Event generated
	RegisterEventsendepoutFieldEventsendepoutEnumGenerated RegisterEventsendepoutFieldEvents_endepoutEnumType = true

	RegisterEventsendepoutFieldEventsendepoutShift = 0
	RegisterEventsendepoutFieldEventsendepoutMask  = 0x1
)

// GetEventsendepout The whole EPOUT[n] buffer has been consumed. The buffer can be accessed safely by software.
func (r *RegisterEventsendepoutType) GetEventsendepout() RegisterEventsendepoutFieldEvents_endepoutEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsendepoutFieldEventsendepoutMask) != 0
}

// SetEventsendepout The whole EPOUT[n] buffer has been consumed. The buffer can be accessed safely by software.
func (r *RegisterEventsendepoutType) SetEventsendepout(value RegisterEventsendepoutFieldEvents_endepoutEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsendepoutFieldEventsendepoutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsendepoutFieldEventsendepoutMask)
	}
}

// RegisterEventsendisooutType The whole ISOOUT buffer has been consumed. The buffer can be accessed safely by software.
type RegisterEventsendisooutType uint32

func (r *RegisterEventsendisooutType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsendisooutType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsendisooutType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsendisooutType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsendisooutType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsendisooutFieldEvents_endisooutEnumType bool

const (
	// RegisterEventsendisooutFieldEventsendisooutEnumNotgenerated Event not generated
	RegisterEventsendisooutFieldEventsendisooutEnumNotgenerated RegisterEventsendisooutFieldEvents_endisooutEnumType = false

	// RegisterEventsendisooutFieldEventsendisooutEnumGenerated Event generated
	RegisterEventsendisooutFieldEventsendisooutEnumGenerated RegisterEventsendisooutFieldEvents_endisooutEnumType = true

	RegisterEventsendisooutFieldEventsendisooutShift = 0
	RegisterEventsendisooutFieldEventsendisooutMask  = 0x1
)

// GetEventsendisoout The whole ISOOUT buffer has been consumed. The buffer can be accessed safely by software.
func (r *RegisterEventsendisooutType) GetEventsendisoout() RegisterEventsendisooutFieldEvents_endisooutEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsendisooutFieldEventsendisooutMask) != 0
}

// SetEventsendisoout The whole ISOOUT buffer has been consumed. The buffer can be accessed safely by software.
func (r *RegisterEventsendisooutType) SetEventsendisoout(value RegisterEventsendisooutFieldEvents_endisooutEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsendisooutFieldEventsendisooutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsendisooutFieldEventsendisooutMask)
	}
}

// RegisterEventssofType Signals that a SOF (start of frame) condition has been detected on USB lines
type RegisterEventssofType uint32

func (r *RegisterEventssofType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventssofType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventssofType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventssofType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventssofType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventssofFieldEvents_sofEnumType bool

const (
	// RegisterEventssofFieldEventssofEnumNotgenerated Event not generated
	RegisterEventssofFieldEventssofEnumNotgenerated RegisterEventssofFieldEvents_sofEnumType = false

	// RegisterEventssofFieldEventssofEnumGenerated Event generated
	RegisterEventssofFieldEventssofEnumGenerated RegisterEventssofFieldEvents_sofEnumType = true

	RegisterEventssofFieldEventssofShift = 0
	RegisterEventssofFieldEventssofMask  = 0x1
)

// GetEventssof Signals that a SOF (start of frame) condition has been detected on USB lines
func (r *RegisterEventssofType) GetEventssof() RegisterEventssofFieldEvents_sofEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventssofFieldEventssofMask) != 0
}

// SetEventssof Signals that a SOF (start of frame) condition has been detected on USB lines
func (r *RegisterEventssofType) SetEventssof(value RegisterEventssofFieldEvents_sofEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventssofFieldEventssofMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventssofFieldEventssofMask)
	}
}

// RegisterEventsusbeventType An event or an error not covered by specific events has occurred. Check EVENTCAUSE register to find the cause.
type RegisterEventsusbeventType uint32

func (r *RegisterEventsusbeventType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsusbeventType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsusbeventType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsusbeventType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsusbeventType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsusbeventFieldEvents_usbeventEnumType bool

const (
	// RegisterEventsusbeventFieldEventsusbeventEnumNotgenerated Event not generated
	RegisterEventsusbeventFieldEventsusbeventEnumNotgenerated RegisterEventsusbeventFieldEvents_usbeventEnumType = false

	// RegisterEventsusbeventFieldEventsusbeventEnumGenerated Event generated
	RegisterEventsusbeventFieldEventsusbeventEnumGenerated RegisterEventsusbeventFieldEvents_usbeventEnumType = true

	RegisterEventsusbeventFieldEventsusbeventShift = 0
	RegisterEventsusbeventFieldEventsusbeventMask  = 0x1
)

// GetEventsusbevent An event or an error not covered by specific events has occurred. Check EVENTCAUSE register to find the cause.
func (r *RegisterEventsusbeventType) GetEventsusbevent() RegisterEventsusbeventFieldEvents_usbeventEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsusbeventFieldEventsusbeventMask) != 0
}

// SetEventsusbevent An event or an error not covered by specific events has occurred. Check EVENTCAUSE register to find the cause.
func (r *RegisterEventsusbeventType) SetEventsusbevent(value RegisterEventsusbeventFieldEvents_usbeventEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsusbeventFieldEventsusbeventMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsusbeventFieldEventsusbeventMask)
	}
}

// RegisterEventsep0setupType A valid SETUP token has been received (and acknowledged) on the control endpoint
type RegisterEventsep0setupType uint32

func (r *RegisterEventsep0setupType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsep0setupType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsep0setupType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsep0setupType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsep0setupType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsep0setupFieldEvents_ep0setupEnumType bool

const (
	// RegisterEventsep0setupFieldEventsep0setupEnumNotgenerated Event not generated
	RegisterEventsep0setupFieldEventsep0setupEnumNotgenerated RegisterEventsep0setupFieldEvents_ep0setupEnumType = false

	// RegisterEventsep0setupFieldEventsep0setupEnumGenerated Event generated
	RegisterEventsep0setupFieldEventsep0setupEnumGenerated RegisterEventsep0setupFieldEvents_ep0setupEnumType = true

	RegisterEventsep0setupFieldEventsep0setupShift = 0
	RegisterEventsep0setupFieldEventsep0setupMask  = 0x1
)

// GetEventsep0setup A valid SETUP token has been received (and acknowledged) on the control endpoint
func (r *RegisterEventsep0setupType) GetEventsep0setup() RegisterEventsep0setupFieldEvents_ep0setupEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsep0setupFieldEventsep0setupMask) != 0
}

// SetEventsep0setup A valid SETUP token has been received (and acknowledged) on the control endpoint
func (r *RegisterEventsep0setupType) SetEventsep0setup(value RegisterEventsep0setupFieldEvents_ep0setupEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsep0setupFieldEventsep0setupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsep0setupFieldEventsep0setupMask)
	}
}

// RegisterEventsepdataType A data transfer has occurred on a data endpoint, indicated by the EPDATASTATUS register
type RegisterEventsepdataType uint32

func (r *RegisterEventsepdataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsepdataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsepdataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsepdataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsepdataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsepdataFieldEvents_epdataEnumType bool

const (
	// RegisterEventsepdataFieldEventsepdataEnumNotgenerated Event not generated
	RegisterEventsepdataFieldEventsepdataEnumNotgenerated RegisterEventsepdataFieldEvents_epdataEnumType = false

	// RegisterEventsepdataFieldEventsepdataEnumGenerated Event generated
	RegisterEventsepdataFieldEventsepdataEnumGenerated RegisterEventsepdataFieldEvents_epdataEnumType = true

	RegisterEventsepdataFieldEventsepdataShift = 0
	RegisterEventsepdataFieldEventsepdataMask  = 0x1
)

// GetEventsepdata A data transfer has occurred on a data endpoint, indicated by the EPDATASTATUS register
func (r *RegisterEventsepdataType) GetEventsepdata() RegisterEventsepdataFieldEvents_epdataEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsepdataFieldEventsepdataMask) != 0
}

// SetEventsepdata A data transfer has occurred on a data endpoint, indicated by the EPDATASTATUS register
func (r *RegisterEventsepdataType) SetEventsepdata(value RegisterEventsepdataFieldEvents_epdataEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsepdataFieldEventsepdataMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsepdataFieldEventsepdataMask)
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

type RegisterShortsFieldEp0datadone_startepin0EnumType bool

const (
	// RegisterShortsFieldEp0datadonestartepin0EnumDisabled Disable shortcut
	RegisterShortsFieldEp0datadonestartepin0EnumDisabled RegisterShortsFieldEp0datadone_startepin0EnumType = false

	// RegisterShortsFieldEp0datadonestartepin0EnumEnabled Enable shortcut
	RegisterShortsFieldEp0datadonestartepin0EnumEnabled RegisterShortsFieldEp0datadone_startepin0EnumType = true

	RegisterShortsFieldEp0datadonestartepin0Shift = 0
	RegisterShortsFieldEp0datadonestartepin0Mask  = 0x1
)

// GetEp0datadonestartepin0 Shortcut between event EP0DATADONE and task STARTEPIN[0]
func (r *RegisterShortsType) GetEp0datadonestartepin0() RegisterShortsFieldEp0datadone_startepin0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldEp0datadonestartepin0Mask) != 0
}

// SetEp0datadonestartepin0 Shortcut between event EP0DATADONE and task STARTEPIN[0]
func (r *RegisterShortsType) SetEp0datadonestartepin0(value RegisterShortsFieldEp0datadone_startepin0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldEp0datadonestartepin0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldEp0datadonestartepin0Mask)
	}
}

type RegisterShortsFieldEp0datadone_startepout0EnumType bool

const (
	// RegisterShortsFieldEp0datadonestartepout0EnumDisabled Disable shortcut
	RegisterShortsFieldEp0datadonestartepout0EnumDisabled RegisterShortsFieldEp0datadone_startepout0EnumType = false

	// RegisterShortsFieldEp0datadonestartepout0EnumEnabled Enable shortcut
	RegisterShortsFieldEp0datadonestartepout0EnumEnabled RegisterShortsFieldEp0datadone_startepout0EnumType = true

	RegisterShortsFieldEp0datadonestartepout0Shift = 1
	RegisterShortsFieldEp0datadonestartepout0Mask  = 0x2
)

// GetEp0datadonestartepout0 Shortcut between event EP0DATADONE and task STARTEPOUT[0]
func (r *RegisterShortsType) GetEp0datadonestartepout0() RegisterShortsFieldEp0datadone_startepout0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldEp0datadonestartepout0Mask) != 0
}

// SetEp0datadonestartepout0 Shortcut between event EP0DATADONE and task STARTEPOUT[0]
func (r *RegisterShortsType) SetEp0datadonestartepout0(value RegisterShortsFieldEp0datadone_startepout0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldEp0datadonestartepout0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldEp0datadonestartepout0Mask)
	}
}

type RegisterShortsFieldEp0datadone_ep0statusEnumType bool

const (
	// RegisterShortsFieldEp0datadoneep0statusEnumDisabled Disable shortcut
	RegisterShortsFieldEp0datadoneep0statusEnumDisabled RegisterShortsFieldEp0datadone_ep0statusEnumType = false

	// RegisterShortsFieldEp0datadoneep0statusEnumEnabled Enable shortcut
	RegisterShortsFieldEp0datadoneep0statusEnumEnabled RegisterShortsFieldEp0datadone_ep0statusEnumType = true

	RegisterShortsFieldEp0datadoneep0statusShift = 2
	RegisterShortsFieldEp0datadoneep0statusMask  = 0x4
)

// GetEp0datadoneep0status Shortcut between event EP0DATADONE and task EP0STATUS
func (r *RegisterShortsType) GetEp0datadoneep0status() RegisterShortsFieldEp0datadone_ep0statusEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldEp0datadoneep0statusMask) != 0
}

// SetEp0datadoneep0status Shortcut between event EP0DATADONE and task EP0STATUS
func (r *RegisterShortsType) SetEp0datadoneep0status(value RegisterShortsFieldEp0datadone_ep0statusEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldEp0datadoneep0statusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldEp0datadoneep0statusMask)
	}
}

type RegisterShortsFieldEndepout0_ep0statusEnumType bool

const (
	// RegisterShortsFieldEndepout0ep0statusEnumDisabled Disable shortcut
	RegisterShortsFieldEndepout0ep0statusEnumDisabled RegisterShortsFieldEndepout0_ep0statusEnumType = false

	// RegisterShortsFieldEndepout0ep0statusEnumEnabled Enable shortcut
	RegisterShortsFieldEndepout0ep0statusEnumEnabled RegisterShortsFieldEndepout0_ep0statusEnumType = true

	RegisterShortsFieldEndepout0ep0statusShift = 3
	RegisterShortsFieldEndepout0ep0statusMask  = 0x8
)

// GetEndepout0ep0status Shortcut between event ENDEPOUT[0] and task EP0STATUS
func (r *RegisterShortsType) GetEndepout0ep0status() RegisterShortsFieldEndepout0_ep0statusEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldEndepout0ep0statusMask) != 0
}

// SetEndepout0ep0status Shortcut between event ENDEPOUT[0] and task EP0STATUS
func (r *RegisterShortsType) SetEndepout0ep0status(value RegisterShortsFieldEndepout0_ep0statusEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldEndepout0ep0statusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldEndepout0ep0statusMask)
	}
}

type RegisterShortsFieldEndepout0_ep0rcvoutEnumType bool

const (
	// RegisterShortsFieldEndepout0ep0rcvoutEnumDisabled Disable shortcut
	RegisterShortsFieldEndepout0ep0rcvoutEnumDisabled RegisterShortsFieldEndepout0_ep0rcvoutEnumType = false

	// RegisterShortsFieldEndepout0ep0rcvoutEnumEnabled Enable shortcut
	RegisterShortsFieldEndepout0ep0rcvoutEnumEnabled RegisterShortsFieldEndepout0_ep0rcvoutEnumType = true

	RegisterShortsFieldEndepout0ep0rcvoutShift = 4
	RegisterShortsFieldEndepout0ep0rcvoutMask  = 0x10
)

// GetEndepout0ep0rcvout Shortcut between event ENDEPOUT[0] and task EP0RCVOUT
func (r *RegisterShortsType) GetEndepout0ep0rcvout() RegisterShortsFieldEndepout0_ep0rcvoutEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldEndepout0ep0rcvoutMask) != 0
}

// SetEndepout0ep0rcvout Shortcut between event ENDEPOUT[0] and task EP0RCVOUT
func (r *RegisterShortsType) SetEndepout0ep0rcvout(value RegisterShortsFieldEndepout0_ep0rcvoutEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldEndepout0ep0rcvoutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldEndepout0ep0rcvoutMask)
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

type RegisterIntenFieldUsbresetEnumType bool

const (
	// RegisterIntenFieldUsbresetEnumDisabled Disable
	RegisterIntenFieldUsbresetEnumDisabled RegisterIntenFieldUsbresetEnumType = false

	// RegisterIntenFieldUsbresetEnumEnabled Enable
	RegisterIntenFieldUsbresetEnumEnabled RegisterIntenFieldUsbresetEnumType = true

	RegisterIntenFieldUsbresetShift = 0
	RegisterIntenFieldUsbresetMask  = 0x1
)

// GetUsbreset Enable or disable interrupt for event USBRESET
func (r *RegisterIntenType) GetUsbreset() RegisterIntenFieldUsbresetEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldUsbresetMask) != 0
}

// SetUsbreset Enable or disable interrupt for event USBRESET
func (r *RegisterIntenType) SetUsbreset(value RegisterIntenFieldUsbresetEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldUsbresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldUsbresetMask)
	}
}

type RegisterIntenFieldStartedEnumType bool

const (
	// RegisterIntenFieldStartedEnumDisabled Disable
	RegisterIntenFieldStartedEnumDisabled RegisterIntenFieldStartedEnumType = false

	// RegisterIntenFieldStartedEnumEnabled Enable
	RegisterIntenFieldStartedEnumEnabled RegisterIntenFieldStartedEnumType = true

	RegisterIntenFieldStartedShift = 1
	RegisterIntenFieldStartedMask  = 0x2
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

type RegisterIntenFieldEndepin0EnumType bool

const (
	// RegisterIntenFieldEndepin0EnumDisabled Disable
	RegisterIntenFieldEndepin0EnumDisabled RegisterIntenFieldEndepin0EnumType = false

	// RegisterIntenFieldEndepin0EnumEnabled Enable
	RegisterIntenFieldEndepin0EnumEnabled RegisterIntenFieldEndepin0EnumType = true

	RegisterIntenFieldEndepin0Shift = 2
	RegisterIntenFieldEndepin0Mask  = 0x4
)

// GetEndepin0 Enable or disable interrupt for event ENDEPIN[0]
func (r *RegisterIntenType) GetEndepin0() RegisterIntenFieldEndepin0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldEndepin0Mask) != 0
}

// SetEndepin0 Enable or disable interrupt for event ENDEPIN[0]
func (r *RegisterIntenType) SetEndepin0(value RegisterIntenFieldEndepin0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldEndepin0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldEndepin0Mask)
	}
}

type RegisterIntenFieldEndepin1EnumType bool

const (
	// RegisterIntenFieldEndepin1EnumDisabled Disable
	RegisterIntenFieldEndepin1EnumDisabled RegisterIntenFieldEndepin1EnumType = false

	// RegisterIntenFieldEndepin1EnumEnabled Enable
	RegisterIntenFieldEndepin1EnumEnabled RegisterIntenFieldEndepin1EnumType = true

	RegisterIntenFieldEndepin1Shift = 3
	RegisterIntenFieldEndepin1Mask  = 0x8
)

// GetEndepin1 Enable or disable interrupt for event ENDEPIN[1]
func (r *RegisterIntenType) GetEndepin1() RegisterIntenFieldEndepin1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldEndepin1Mask) != 0
}

// SetEndepin1 Enable or disable interrupt for event ENDEPIN[1]
func (r *RegisterIntenType) SetEndepin1(value RegisterIntenFieldEndepin1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldEndepin1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldEndepin1Mask)
	}
}

type RegisterIntenFieldEndepin2EnumType bool

const (
	// RegisterIntenFieldEndepin2EnumDisabled Disable
	RegisterIntenFieldEndepin2EnumDisabled RegisterIntenFieldEndepin2EnumType = false

	// RegisterIntenFieldEndepin2EnumEnabled Enable
	RegisterIntenFieldEndepin2EnumEnabled RegisterIntenFieldEndepin2EnumType = true

	RegisterIntenFieldEndepin2Shift = 4
	RegisterIntenFieldEndepin2Mask  = 0x10
)

// GetEndepin2 Enable or disable interrupt for event ENDEPIN[2]
func (r *RegisterIntenType) GetEndepin2() RegisterIntenFieldEndepin2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldEndepin2Mask) != 0
}

// SetEndepin2 Enable or disable interrupt for event ENDEPIN[2]
func (r *RegisterIntenType) SetEndepin2(value RegisterIntenFieldEndepin2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldEndepin2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldEndepin2Mask)
	}
}

type RegisterIntenFieldEndepin3EnumType bool

const (
	// RegisterIntenFieldEndepin3EnumDisabled Disable
	RegisterIntenFieldEndepin3EnumDisabled RegisterIntenFieldEndepin3EnumType = false

	// RegisterIntenFieldEndepin3EnumEnabled Enable
	RegisterIntenFieldEndepin3EnumEnabled RegisterIntenFieldEndepin3EnumType = true

	RegisterIntenFieldEndepin3Shift = 5
	RegisterIntenFieldEndepin3Mask  = 0x20
)

// GetEndepin3 Enable or disable interrupt for event ENDEPIN[3]
func (r *RegisterIntenType) GetEndepin3() RegisterIntenFieldEndepin3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldEndepin3Mask) != 0
}

// SetEndepin3 Enable or disable interrupt for event ENDEPIN[3]
func (r *RegisterIntenType) SetEndepin3(value RegisterIntenFieldEndepin3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldEndepin3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldEndepin3Mask)
	}
}

type RegisterIntenFieldEndepin4EnumType bool

const (
	// RegisterIntenFieldEndepin4EnumDisabled Disable
	RegisterIntenFieldEndepin4EnumDisabled RegisterIntenFieldEndepin4EnumType = false

	// RegisterIntenFieldEndepin4EnumEnabled Enable
	RegisterIntenFieldEndepin4EnumEnabled RegisterIntenFieldEndepin4EnumType = true

	RegisterIntenFieldEndepin4Shift = 6
	RegisterIntenFieldEndepin4Mask  = 0x40
)

// GetEndepin4 Enable or disable interrupt for event ENDEPIN[4]
func (r *RegisterIntenType) GetEndepin4() RegisterIntenFieldEndepin4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldEndepin4Mask) != 0
}

// SetEndepin4 Enable or disable interrupt for event ENDEPIN[4]
func (r *RegisterIntenType) SetEndepin4(value RegisterIntenFieldEndepin4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldEndepin4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldEndepin4Mask)
	}
}

type RegisterIntenFieldEndepin5EnumType bool

const (
	// RegisterIntenFieldEndepin5EnumDisabled Disable
	RegisterIntenFieldEndepin5EnumDisabled RegisterIntenFieldEndepin5EnumType = false

	// RegisterIntenFieldEndepin5EnumEnabled Enable
	RegisterIntenFieldEndepin5EnumEnabled RegisterIntenFieldEndepin5EnumType = true

	RegisterIntenFieldEndepin5Shift = 7
	RegisterIntenFieldEndepin5Mask  = 0x80
)

// GetEndepin5 Enable or disable interrupt for event ENDEPIN[5]
func (r *RegisterIntenType) GetEndepin5() RegisterIntenFieldEndepin5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldEndepin5Mask) != 0
}

// SetEndepin5 Enable or disable interrupt for event ENDEPIN[5]
func (r *RegisterIntenType) SetEndepin5(value RegisterIntenFieldEndepin5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldEndepin5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldEndepin5Mask)
	}
}

type RegisterIntenFieldEndepin6EnumType bool

const (
	// RegisterIntenFieldEndepin6EnumDisabled Disable
	RegisterIntenFieldEndepin6EnumDisabled RegisterIntenFieldEndepin6EnumType = false

	// RegisterIntenFieldEndepin6EnumEnabled Enable
	RegisterIntenFieldEndepin6EnumEnabled RegisterIntenFieldEndepin6EnumType = true

	RegisterIntenFieldEndepin6Shift = 8
	RegisterIntenFieldEndepin6Mask  = 0x100
)

// GetEndepin6 Enable or disable interrupt for event ENDEPIN[6]
func (r *RegisterIntenType) GetEndepin6() RegisterIntenFieldEndepin6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldEndepin6Mask) != 0
}

// SetEndepin6 Enable or disable interrupt for event ENDEPIN[6]
func (r *RegisterIntenType) SetEndepin6(value RegisterIntenFieldEndepin6EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldEndepin6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldEndepin6Mask)
	}
}

type RegisterIntenFieldEndepin7EnumType bool

const (
	// RegisterIntenFieldEndepin7EnumDisabled Disable
	RegisterIntenFieldEndepin7EnumDisabled RegisterIntenFieldEndepin7EnumType = false

	// RegisterIntenFieldEndepin7EnumEnabled Enable
	RegisterIntenFieldEndepin7EnumEnabled RegisterIntenFieldEndepin7EnumType = true

	RegisterIntenFieldEndepin7Shift = 9
	RegisterIntenFieldEndepin7Mask  = 0x200
)

// GetEndepin7 Enable or disable interrupt for event ENDEPIN[7]
func (r *RegisterIntenType) GetEndepin7() RegisterIntenFieldEndepin7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldEndepin7Mask) != 0
}

// SetEndepin7 Enable or disable interrupt for event ENDEPIN[7]
func (r *RegisterIntenType) SetEndepin7(value RegisterIntenFieldEndepin7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldEndepin7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldEndepin7Mask)
	}
}

type RegisterIntenFieldEp0datadoneEnumType bool

const (
	// RegisterIntenFieldEp0datadoneEnumDisabled Disable
	RegisterIntenFieldEp0datadoneEnumDisabled RegisterIntenFieldEp0datadoneEnumType = false

	// RegisterIntenFieldEp0datadoneEnumEnabled Enable
	RegisterIntenFieldEp0datadoneEnumEnabled RegisterIntenFieldEp0datadoneEnumType = true

	RegisterIntenFieldEp0datadoneShift = 10
	RegisterIntenFieldEp0datadoneMask  = 0x400
)

// GetEp0datadone Enable or disable interrupt for event EP0DATADONE
func (r *RegisterIntenType) GetEp0datadone() RegisterIntenFieldEp0datadoneEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldEp0datadoneMask) != 0
}

// SetEp0datadone Enable or disable interrupt for event EP0DATADONE
func (r *RegisterIntenType) SetEp0datadone(value RegisterIntenFieldEp0datadoneEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldEp0datadoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldEp0datadoneMask)
	}
}

type RegisterIntenFieldEndisoinEnumType bool

const (
	// RegisterIntenFieldEndisoinEnumDisabled Disable
	RegisterIntenFieldEndisoinEnumDisabled RegisterIntenFieldEndisoinEnumType = false

	// RegisterIntenFieldEndisoinEnumEnabled Enable
	RegisterIntenFieldEndisoinEnumEnabled RegisterIntenFieldEndisoinEnumType = true

	RegisterIntenFieldEndisoinShift = 11
	RegisterIntenFieldEndisoinMask  = 0x800
)

// GetEndisoin Enable or disable interrupt for event ENDISOIN
func (r *RegisterIntenType) GetEndisoin() RegisterIntenFieldEndisoinEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldEndisoinMask) != 0
}

// SetEndisoin Enable or disable interrupt for event ENDISOIN
func (r *RegisterIntenType) SetEndisoin(value RegisterIntenFieldEndisoinEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldEndisoinMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldEndisoinMask)
	}
}

type RegisterIntenFieldEndepout0EnumType bool

const (
	// RegisterIntenFieldEndepout0EnumDisabled Disable
	RegisterIntenFieldEndepout0EnumDisabled RegisterIntenFieldEndepout0EnumType = false

	// RegisterIntenFieldEndepout0EnumEnabled Enable
	RegisterIntenFieldEndepout0EnumEnabled RegisterIntenFieldEndepout0EnumType = true

	RegisterIntenFieldEndepout0Shift = 12
	RegisterIntenFieldEndepout0Mask  = 0x1000
)

// GetEndepout0 Enable or disable interrupt for event ENDEPOUT[0]
func (r *RegisterIntenType) GetEndepout0() RegisterIntenFieldEndepout0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldEndepout0Mask) != 0
}

// SetEndepout0 Enable or disable interrupt for event ENDEPOUT[0]
func (r *RegisterIntenType) SetEndepout0(value RegisterIntenFieldEndepout0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldEndepout0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldEndepout0Mask)
	}
}

type RegisterIntenFieldEndepout1EnumType bool

const (
	// RegisterIntenFieldEndepout1EnumDisabled Disable
	RegisterIntenFieldEndepout1EnumDisabled RegisterIntenFieldEndepout1EnumType = false

	// RegisterIntenFieldEndepout1EnumEnabled Enable
	RegisterIntenFieldEndepout1EnumEnabled RegisterIntenFieldEndepout1EnumType = true

	RegisterIntenFieldEndepout1Shift = 13
	RegisterIntenFieldEndepout1Mask  = 0x2000
)

// GetEndepout1 Enable or disable interrupt for event ENDEPOUT[1]
func (r *RegisterIntenType) GetEndepout1() RegisterIntenFieldEndepout1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldEndepout1Mask) != 0
}

// SetEndepout1 Enable or disable interrupt for event ENDEPOUT[1]
func (r *RegisterIntenType) SetEndepout1(value RegisterIntenFieldEndepout1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldEndepout1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldEndepout1Mask)
	}
}

type RegisterIntenFieldEndepout2EnumType bool

const (
	// RegisterIntenFieldEndepout2EnumDisabled Disable
	RegisterIntenFieldEndepout2EnumDisabled RegisterIntenFieldEndepout2EnumType = false

	// RegisterIntenFieldEndepout2EnumEnabled Enable
	RegisterIntenFieldEndepout2EnumEnabled RegisterIntenFieldEndepout2EnumType = true

	RegisterIntenFieldEndepout2Shift = 14
	RegisterIntenFieldEndepout2Mask  = 0x4000
)

// GetEndepout2 Enable or disable interrupt for event ENDEPOUT[2]
func (r *RegisterIntenType) GetEndepout2() RegisterIntenFieldEndepout2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldEndepout2Mask) != 0
}

// SetEndepout2 Enable or disable interrupt for event ENDEPOUT[2]
func (r *RegisterIntenType) SetEndepout2(value RegisterIntenFieldEndepout2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldEndepout2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldEndepout2Mask)
	}
}

type RegisterIntenFieldEndepout3EnumType bool

const (
	// RegisterIntenFieldEndepout3EnumDisabled Disable
	RegisterIntenFieldEndepout3EnumDisabled RegisterIntenFieldEndepout3EnumType = false

	// RegisterIntenFieldEndepout3EnumEnabled Enable
	RegisterIntenFieldEndepout3EnumEnabled RegisterIntenFieldEndepout3EnumType = true

	RegisterIntenFieldEndepout3Shift = 15
	RegisterIntenFieldEndepout3Mask  = 0x8000
)

// GetEndepout3 Enable or disable interrupt for event ENDEPOUT[3]
func (r *RegisterIntenType) GetEndepout3() RegisterIntenFieldEndepout3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldEndepout3Mask) != 0
}

// SetEndepout3 Enable or disable interrupt for event ENDEPOUT[3]
func (r *RegisterIntenType) SetEndepout3(value RegisterIntenFieldEndepout3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldEndepout3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldEndepout3Mask)
	}
}

type RegisterIntenFieldEndepout4EnumType bool

const (
	// RegisterIntenFieldEndepout4EnumDisabled Disable
	RegisterIntenFieldEndepout4EnumDisabled RegisterIntenFieldEndepout4EnumType = false

	// RegisterIntenFieldEndepout4EnumEnabled Enable
	RegisterIntenFieldEndepout4EnumEnabled RegisterIntenFieldEndepout4EnumType = true

	RegisterIntenFieldEndepout4Shift = 16
	RegisterIntenFieldEndepout4Mask  = 0x10000
)

// GetEndepout4 Enable or disable interrupt for event ENDEPOUT[4]
func (r *RegisterIntenType) GetEndepout4() RegisterIntenFieldEndepout4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldEndepout4Mask) != 0
}

// SetEndepout4 Enable or disable interrupt for event ENDEPOUT[4]
func (r *RegisterIntenType) SetEndepout4(value RegisterIntenFieldEndepout4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldEndepout4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldEndepout4Mask)
	}
}

type RegisterIntenFieldEndepout5EnumType bool

const (
	// RegisterIntenFieldEndepout5EnumDisabled Disable
	RegisterIntenFieldEndepout5EnumDisabled RegisterIntenFieldEndepout5EnumType = false

	// RegisterIntenFieldEndepout5EnumEnabled Enable
	RegisterIntenFieldEndepout5EnumEnabled RegisterIntenFieldEndepout5EnumType = true

	RegisterIntenFieldEndepout5Shift = 17
	RegisterIntenFieldEndepout5Mask  = 0x20000
)

// GetEndepout5 Enable or disable interrupt for event ENDEPOUT[5]
func (r *RegisterIntenType) GetEndepout5() RegisterIntenFieldEndepout5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldEndepout5Mask) != 0
}

// SetEndepout5 Enable or disable interrupt for event ENDEPOUT[5]
func (r *RegisterIntenType) SetEndepout5(value RegisterIntenFieldEndepout5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldEndepout5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldEndepout5Mask)
	}
}

type RegisterIntenFieldEndepout6EnumType bool

const (
	// RegisterIntenFieldEndepout6EnumDisabled Disable
	RegisterIntenFieldEndepout6EnumDisabled RegisterIntenFieldEndepout6EnumType = false

	// RegisterIntenFieldEndepout6EnumEnabled Enable
	RegisterIntenFieldEndepout6EnumEnabled RegisterIntenFieldEndepout6EnumType = true

	RegisterIntenFieldEndepout6Shift = 18
	RegisterIntenFieldEndepout6Mask  = 0x40000
)

// GetEndepout6 Enable or disable interrupt for event ENDEPOUT[6]
func (r *RegisterIntenType) GetEndepout6() RegisterIntenFieldEndepout6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldEndepout6Mask) != 0
}

// SetEndepout6 Enable or disable interrupt for event ENDEPOUT[6]
func (r *RegisterIntenType) SetEndepout6(value RegisterIntenFieldEndepout6EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldEndepout6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldEndepout6Mask)
	}
}

type RegisterIntenFieldEndepout7EnumType bool

const (
	// RegisterIntenFieldEndepout7EnumDisabled Disable
	RegisterIntenFieldEndepout7EnumDisabled RegisterIntenFieldEndepout7EnumType = false

	// RegisterIntenFieldEndepout7EnumEnabled Enable
	RegisterIntenFieldEndepout7EnumEnabled RegisterIntenFieldEndepout7EnumType = true

	RegisterIntenFieldEndepout7Shift = 19
	RegisterIntenFieldEndepout7Mask  = 0x80000
)

// GetEndepout7 Enable or disable interrupt for event ENDEPOUT[7]
func (r *RegisterIntenType) GetEndepout7() RegisterIntenFieldEndepout7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldEndepout7Mask) != 0
}

// SetEndepout7 Enable or disable interrupt for event ENDEPOUT[7]
func (r *RegisterIntenType) SetEndepout7(value RegisterIntenFieldEndepout7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldEndepout7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldEndepout7Mask)
	}
}

type RegisterIntenFieldEndisooutEnumType bool

const (
	// RegisterIntenFieldEndisooutEnumDisabled Disable
	RegisterIntenFieldEndisooutEnumDisabled RegisterIntenFieldEndisooutEnumType = false

	// RegisterIntenFieldEndisooutEnumEnabled Enable
	RegisterIntenFieldEndisooutEnumEnabled RegisterIntenFieldEndisooutEnumType = true

	RegisterIntenFieldEndisooutShift = 20
	RegisterIntenFieldEndisooutMask  = 0x100000
)

// GetEndisoout Enable or disable interrupt for event ENDISOOUT
func (r *RegisterIntenType) GetEndisoout() RegisterIntenFieldEndisooutEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldEndisooutMask) != 0
}

// SetEndisoout Enable or disable interrupt for event ENDISOOUT
func (r *RegisterIntenType) SetEndisoout(value RegisterIntenFieldEndisooutEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldEndisooutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldEndisooutMask)
	}
}

type RegisterIntenFieldSofEnumType bool

const (
	// RegisterIntenFieldSofEnumDisabled Disable
	RegisterIntenFieldSofEnumDisabled RegisterIntenFieldSofEnumType = false

	// RegisterIntenFieldSofEnumEnabled Enable
	RegisterIntenFieldSofEnumEnabled RegisterIntenFieldSofEnumType = true

	RegisterIntenFieldSofShift = 21
	RegisterIntenFieldSofMask  = 0x200000
)

// GetSof Enable or disable interrupt for event SOF
func (r *RegisterIntenType) GetSof() RegisterIntenFieldSofEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldSofMask) != 0
}

// SetSof Enable or disable interrupt for event SOF
func (r *RegisterIntenType) SetSof(value RegisterIntenFieldSofEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldSofMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldSofMask)
	}
}

type RegisterIntenFieldUsbeventEnumType bool

const (
	// RegisterIntenFieldUsbeventEnumDisabled Disable
	RegisterIntenFieldUsbeventEnumDisabled RegisterIntenFieldUsbeventEnumType = false

	// RegisterIntenFieldUsbeventEnumEnabled Enable
	RegisterIntenFieldUsbeventEnumEnabled RegisterIntenFieldUsbeventEnumType = true

	RegisterIntenFieldUsbeventShift = 22
	RegisterIntenFieldUsbeventMask  = 0x400000
)

// GetUsbevent Enable or disable interrupt for event USBEVENT
func (r *RegisterIntenType) GetUsbevent() RegisterIntenFieldUsbeventEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldUsbeventMask) != 0
}

// SetUsbevent Enable or disable interrupt for event USBEVENT
func (r *RegisterIntenType) SetUsbevent(value RegisterIntenFieldUsbeventEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldUsbeventMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldUsbeventMask)
	}
}

type RegisterIntenFieldEp0setupEnumType bool

const (
	// RegisterIntenFieldEp0setupEnumDisabled Disable
	RegisterIntenFieldEp0setupEnumDisabled RegisterIntenFieldEp0setupEnumType = false

	// RegisterIntenFieldEp0setupEnumEnabled Enable
	RegisterIntenFieldEp0setupEnumEnabled RegisterIntenFieldEp0setupEnumType = true

	RegisterIntenFieldEp0setupShift = 23
	RegisterIntenFieldEp0setupMask  = 0x800000
)

// GetEp0setup Enable or disable interrupt for event EP0SETUP
func (r *RegisterIntenType) GetEp0setup() RegisterIntenFieldEp0setupEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldEp0setupMask) != 0
}

// SetEp0setup Enable or disable interrupt for event EP0SETUP
func (r *RegisterIntenType) SetEp0setup(value RegisterIntenFieldEp0setupEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldEp0setupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldEp0setupMask)
	}
}

type RegisterIntenFieldEpdataEnumType bool

const (
	// RegisterIntenFieldEpdataEnumDisabled Disable
	RegisterIntenFieldEpdataEnumDisabled RegisterIntenFieldEpdataEnumType = false

	// RegisterIntenFieldEpdataEnumEnabled Enable
	RegisterIntenFieldEpdataEnumEnabled RegisterIntenFieldEpdataEnumType = true

	RegisterIntenFieldEpdataShift = 24
	RegisterIntenFieldEpdataMask  = 0x1000000
)

// GetEpdata Enable or disable interrupt for event EPDATA
func (r *RegisterIntenType) GetEpdata() RegisterIntenFieldEpdataEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldEpdataMask) != 0
}

// SetEpdata Enable or disable interrupt for event EPDATA
func (r *RegisterIntenType) SetEpdata(value RegisterIntenFieldEpdataEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldEpdataMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldEpdataMask)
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

type RegisterIntensetFieldUsbresetEnumType bool

const (
	// RegisterIntensetFieldUsbresetEnumDisabled Read: Disabled
	RegisterIntensetFieldUsbresetEnumDisabled RegisterIntensetFieldUsbresetEnumType = false

	// RegisterIntensetFieldUsbresetEnumEnabled Read: Enabled
	RegisterIntensetFieldUsbresetEnumEnabled RegisterIntensetFieldUsbresetEnumType = true

	// RegisterIntensetFieldUsbresetEnumSet Enable
	RegisterIntensetFieldUsbresetEnumSet RegisterIntensetFieldUsbresetEnumType = true

	RegisterIntensetFieldUsbresetShift = 0
	RegisterIntensetFieldUsbresetMask  = 0x1
)

// GetUsbreset Write '1' to enable interrupt for event USBRESET
func (r *RegisterIntensetType) GetUsbreset() RegisterIntensetFieldUsbresetEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldUsbresetMask) != 0
}

// SetUsbreset Write '1' to enable interrupt for event USBRESET
func (r *RegisterIntensetType) SetUsbreset(value RegisterIntensetFieldUsbresetEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldUsbresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldUsbresetMask)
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

	RegisterIntensetFieldStartedShift = 1
	RegisterIntensetFieldStartedMask  = 0x2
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

type RegisterIntensetFieldEndepin0EnumType bool

const (
	// RegisterIntensetFieldEndepin0EnumDisabled Read: Disabled
	RegisterIntensetFieldEndepin0EnumDisabled RegisterIntensetFieldEndepin0EnumType = false

	// RegisterIntensetFieldEndepin0EnumEnabled Read: Enabled
	RegisterIntensetFieldEndepin0EnumEnabled RegisterIntensetFieldEndepin0EnumType = true

	// RegisterIntensetFieldEndepin0EnumSet Enable
	RegisterIntensetFieldEndepin0EnumSet RegisterIntensetFieldEndepin0EnumType = true

	RegisterIntensetFieldEndepin0Shift = 2
	RegisterIntensetFieldEndepin0Mask  = 0x4
)

// GetEndepin0 Write '1' to enable interrupt for event ENDEPIN[0]
func (r *RegisterIntensetType) GetEndepin0() RegisterIntensetFieldEndepin0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEndepin0Mask) != 0
}

// SetEndepin0 Write '1' to enable interrupt for event ENDEPIN[0]
func (r *RegisterIntensetType) SetEndepin0(value RegisterIntensetFieldEndepin0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEndepin0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEndepin0Mask)
	}
}

type RegisterIntensetFieldEndepin1EnumType bool

const (
	// RegisterIntensetFieldEndepin1EnumDisabled Read: Disabled
	RegisterIntensetFieldEndepin1EnumDisabled RegisterIntensetFieldEndepin1EnumType = false

	// RegisterIntensetFieldEndepin1EnumEnabled Read: Enabled
	RegisterIntensetFieldEndepin1EnumEnabled RegisterIntensetFieldEndepin1EnumType = true

	// RegisterIntensetFieldEndepin1EnumSet Enable
	RegisterIntensetFieldEndepin1EnumSet RegisterIntensetFieldEndepin1EnumType = true

	RegisterIntensetFieldEndepin1Shift = 3
	RegisterIntensetFieldEndepin1Mask  = 0x8
)

// GetEndepin1 Write '1' to enable interrupt for event ENDEPIN[1]
func (r *RegisterIntensetType) GetEndepin1() RegisterIntensetFieldEndepin1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEndepin1Mask) != 0
}

// SetEndepin1 Write '1' to enable interrupt for event ENDEPIN[1]
func (r *RegisterIntensetType) SetEndepin1(value RegisterIntensetFieldEndepin1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEndepin1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEndepin1Mask)
	}
}

type RegisterIntensetFieldEndepin2EnumType bool

const (
	// RegisterIntensetFieldEndepin2EnumDisabled Read: Disabled
	RegisterIntensetFieldEndepin2EnumDisabled RegisterIntensetFieldEndepin2EnumType = false

	// RegisterIntensetFieldEndepin2EnumEnabled Read: Enabled
	RegisterIntensetFieldEndepin2EnumEnabled RegisterIntensetFieldEndepin2EnumType = true

	// RegisterIntensetFieldEndepin2EnumSet Enable
	RegisterIntensetFieldEndepin2EnumSet RegisterIntensetFieldEndepin2EnumType = true

	RegisterIntensetFieldEndepin2Shift = 4
	RegisterIntensetFieldEndepin2Mask  = 0x10
)

// GetEndepin2 Write '1' to enable interrupt for event ENDEPIN[2]
func (r *RegisterIntensetType) GetEndepin2() RegisterIntensetFieldEndepin2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEndepin2Mask) != 0
}

// SetEndepin2 Write '1' to enable interrupt for event ENDEPIN[2]
func (r *RegisterIntensetType) SetEndepin2(value RegisterIntensetFieldEndepin2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEndepin2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEndepin2Mask)
	}
}

type RegisterIntensetFieldEndepin3EnumType bool

const (
	// RegisterIntensetFieldEndepin3EnumDisabled Read: Disabled
	RegisterIntensetFieldEndepin3EnumDisabled RegisterIntensetFieldEndepin3EnumType = false

	// RegisterIntensetFieldEndepin3EnumEnabled Read: Enabled
	RegisterIntensetFieldEndepin3EnumEnabled RegisterIntensetFieldEndepin3EnumType = true

	// RegisterIntensetFieldEndepin3EnumSet Enable
	RegisterIntensetFieldEndepin3EnumSet RegisterIntensetFieldEndepin3EnumType = true

	RegisterIntensetFieldEndepin3Shift = 5
	RegisterIntensetFieldEndepin3Mask  = 0x20
)

// GetEndepin3 Write '1' to enable interrupt for event ENDEPIN[3]
func (r *RegisterIntensetType) GetEndepin3() RegisterIntensetFieldEndepin3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEndepin3Mask) != 0
}

// SetEndepin3 Write '1' to enable interrupt for event ENDEPIN[3]
func (r *RegisterIntensetType) SetEndepin3(value RegisterIntensetFieldEndepin3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEndepin3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEndepin3Mask)
	}
}

type RegisterIntensetFieldEndepin4EnumType bool

const (
	// RegisterIntensetFieldEndepin4EnumDisabled Read: Disabled
	RegisterIntensetFieldEndepin4EnumDisabled RegisterIntensetFieldEndepin4EnumType = false

	// RegisterIntensetFieldEndepin4EnumEnabled Read: Enabled
	RegisterIntensetFieldEndepin4EnumEnabled RegisterIntensetFieldEndepin4EnumType = true

	// RegisterIntensetFieldEndepin4EnumSet Enable
	RegisterIntensetFieldEndepin4EnumSet RegisterIntensetFieldEndepin4EnumType = true

	RegisterIntensetFieldEndepin4Shift = 6
	RegisterIntensetFieldEndepin4Mask  = 0x40
)

// GetEndepin4 Write '1' to enable interrupt for event ENDEPIN[4]
func (r *RegisterIntensetType) GetEndepin4() RegisterIntensetFieldEndepin4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEndepin4Mask) != 0
}

// SetEndepin4 Write '1' to enable interrupt for event ENDEPIN[4]
func (r *RegisterIntensetType) SetEndepin4(value RegisterIntensetFieldEndepin4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEndepin4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEndepin4Mask)
	}
}

type RegisterIntensetFieldEndepin5EnumType bool

const (
	// RegisterIntensetFieldEndepin5EnumDisabled Read: Disabled
	RegisterIntensetFieldEndepin5EnumDisabled RegisterIntensetFieldEndepin5EnumType = false

	// RegisterIntensetFieldEndepin5EnumEnabled Read: Enabled
	RegisterIntensetFieldEndepin5EnumEnabled RegisterIntensetFieldEndepin5EnumType = true

	// RegisterIntensetFieldEndepin5EnumSet Enable
	RegisterIntensetFieldEndepin5EnumSet RegisterIntensetFieldEndepin5EnumType = true

	RegisterIntensetFieldEndepin5Shift = 7
	RegisterIntensetFieldEndepin5Mask  = 0x80
)

// GetEndepin5 Write '1' to enable interrupt for event ENDEPIN[5]
func (r *RegisterIntensetType) GetEndepin5() RegisterIntensetFieldEndepin5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEndepin5Mask) != 0
}

// SetEndepin5 Write '1' to enable interrupt for event ENDEPIN[5]
func (r *RegisterIntensetType) SetEndepin5(value RegisterIntensetFieldEndepin5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEndepin5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEndepin5Mask)
	}
}

type RegisterIntensetFieldEndepin6EnumType bool

const (
	// RegisterIntensetFieldEndepin6EnumDisabled Read: Disabled
	RegisterIntensetFieldEndepin6EnumDisabled RegisterIntensetFieldEndepin6EnumType = false

	// RegisterIntensetFieldEndepin6EnumEnabled Read: Enabled
	RegisterIntensetFieldEndepin6EnumEnabled RegisterIntensetFieldEndepin6EnumType = true

	// RegisterIntensetFieldEndepin6EnumSet Enable
	RegisterIntensetFieldEndepin6EnumSet RegisterIntensetFieldEndepin6EnumType = true

	RegisterIntensetFieldEndepin6Shift = 8
	RegisterIntensetFieldEndepin6Mask  = 0x100
)

// GetEndepin6 Write '1' to enable interrupt for event ENDEPIN[6]
func (r *RegisterIntensetType) GetEndepin6() RegisterIntensetFieldEndepin6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEndepin6Mask) != 0
}

// SetEndepin6 Write '1' to enable interrupt for event ENDEPIN[6]
func (r *RegisterIntensetType) SetEndepin6(value RegisterIntensetFieldEndepin6EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEndepin6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEndepin6Mask)
	}
}

type RegisterIntensetFieldEndepin7EnumType bool

const (
	// RegisterIntensetFieldEndepin7EnumDisabled Read: Disabled
	RegisterIntensetFieldEndepin7EnumDisabled RegisterIntensetFieldEndepin7EnumType = false

	// RegisterIntensetFieldEndepin7EnumEnabled Read: Enabled
	RegisterIntensetFieldEndepin7EnumEnabled RegisterIntensetFieldEndepin7EnumType = true

	// RegisterIntensetFieldEndepin7EnumSet Enable
	RegisterIntensetFieldEndepin7EnumSet RegisterIntensetFieldEndepin7EnumType = true

	RegisterIntensetFieldEndepin7Shift = 9
	RegisterIntensetFieldEndepin7Mask  = 0x200
)

// GetEndepin7 Write '1' to enable interrupt for event ENDEPIN[7]
func (r *RegisterIntensetType) GetEndepin7() RegisterIntensetFieldEndepin7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEndepin7Mask) != 0
}

// SetEndepin7 Write '1' to enable interrupt for event ENDEPIN[7]
func (r *RegisterIntensetType) SetEndepin7(value RegisterIntensetFieldEndepin7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEndepin7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEndepin7Mask)
	}
}

type RegisterIntensetFieldEp0datadoneEnumType bool

const (
	// RegisterIntensetFieldEp0datadoneEnumDisabled Read: Disabled
	RegisterIntensetFieldEp0datadoneEnumDisabled RegisterIntensetFieldEp0datadoneEnumType = false

	// RegisterIntensetFieldEp0datadoneEnumEnabled Read: Enabled
	RegisterIntensetFieldEp0datadoneEnumEnabled RegisterIntensetFieldEp0datadoneEnumType = true

	// RegisterIntensetFieldEp0datadoneEnumSet Enable
	RegisterIntensetFieldEp0datadoneEnumSet RegisterIntensetFieldEp0datadoneEnumType = true

	RegisterIntensetFieldEp0datadoneShift = 10
	RegisterIntensetFieldEp0datadoneMask  = 0x400
)

// GetEp0datadone Write '1' to enable interrupt for event EP0DATADONE
func (r *RegisterIntensetType) GetEp0datadone() RegisterIntensetFieldEp0datadoneEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEp0datadoneMask) != 0
}

// SetEp0datadone Write '1' to enable interrupt for event EP0DATADONE
func (r *RegisterIntensetType) SetEp0datadone(value RegisterIntensetFieldEp0datadoneEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEp0datadoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEp0datadoneMask)
	}
}

type RegisterIntensetFieldEndisoinEnumType bool

const (
	// RegisterIntensetFieldEndisoinEnumDisabled Read: Disabled
	RegisterIntensetFieldEndisoinEnumDisabled RegisterIntensetFieldEndisoinEnumType = false

	// RegisterIntensetFieldEndisoinEnumEnabled Read: Enabled
	RegisterIntensetFieldEndisoinEnumEnabled RegisterIntensetFieldEndisoinEnumType = true

	// RegisterIntensetFieldEndisoinEnumSet Enable
	RegisterIntensetFieldEndisoinEnumSet RegisterIntensetFieldEndisoinEnumType = true

	RegisterIntensetFieldEndisoinShift = 11
	RegisterIntensetFieldEndisoinMask  = 0x800
)

// GetEndisoin Write '1' to enable interrupt for event ENDISOIN
func (r *RegisterIntensetType) GetEndisoin() RegisterIntensetFieldEndisoinEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEndisoinMask) != 0
}

// SetEndisoin Write '1' to enable interrupt for event ENDISOIN
func (r *RegisterIntensetType) SetEndisoin(value RegisterIntensetFieldEndisoinEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEndisoinMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEndisoinMask)
	}
}

type RegisterIntensetFieldEndepout0EnumType bool

const (
	// RegisterIntensetFieldEndepout0EnumDisabled Read: Disabled
	RegisterIntensetFieldEndepout0EnumDisabled RegisterIntensetFieldEndepout0EnumType = false

	// RegisterIntensetFieldEndepout0EnumEnabled Read: Enabled
	RegisterIntensetFieldEndepout0EnumEnabled RegisterIntensetFieldEndepout0EnumType = true

	// RegisterIntensetFieldEndepout0EnumSet Enable
	RegisterIntensetFieldEndepout0EnumSet RegisterIntensetFieldEndepout0EnumType = true

	RegisterIntensetFieldEndepout0Shift = 12
	RegisterIntensetFieldEndepout0Mask  = 0x1000
)

// GetEndepout0 Write '1' to enable interrupt for event ENDEPOUT[0]
func (r *RegisterIntensetType) GetEndepout0() RegisterIntensetFieldEndepout0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEndepout0Mask) != 0
}

// SetEndepout0 Write '1' to enable interrupt for event ENDEPOUT[0]
func (r *RegisterIntensetType) SetEndepout0(value RegisterIntensetFieldEndepout0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEndepout0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEndepout0Mask)
	}
}

type RegisterIntensetFieldEndepout1EnumType bool

const (
	// RegisterIntensetFieldEndepout1EnumDisabled Read: Disabled
	RegisterIntensetFieldEndepout1EnumDisabled RegisterIntensetFieldEndepout1EnumType = false

	// RegisterIntensetFieldEndepout1EnumEnabled Read: Enabled
	RegisterIntensetFieldEndepout1EnumEnabled RegisterIntensetFieldEndepout1EnumType = true

	// RegisterIntensetFieldEndepout1EnumSet Enable
	RegisterIntensetFieldEndepout1EnumSet RegisterIntensetFieldEndepout1EnumType = true

	RegisterIntensetFieldEndepout1Shift = 13
	RegisterIntensetFieldEndepout1Mask  = 0x2000
)

// GetEndepout1 Write '1' to enable interrupt for event ENDEPOUT[1]
func (r *RegisterIntensetType) GetEndepout1() RegisterIntensetFieldEndepout1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEndepout1Mask) != 0
}

// SetEndepout1 Write '1' to enable interrupt for event ENDEPOUT[1]
func (r *RegisterIntensetType) SetEndepout1(value RegisterIntensetFieldEndepout1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEndepout1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEndepout1Mask)
	}
}

type RegisterIntensetFieldEndepout2EnumType bool

const (
	// RegisterIntensetFieldEndepout2EnumDisabled Read: Disabled
	RegisterIntensetFieldEndepout2EnumDisabled RegisterIntensetFieldEndepout2EnumType = false

	// RegisterIntensetFieldEndepout2EnumEnabled Read: Enabled
	RegisterIntensetFieldEndepout2EnumEnabled RegisterIntensetFieldEndepout2EnumType = true

	// RegisterIntensetFieldEndepout2EnumSet Enable
	RegisterIntensetFieldEndepout2EnumSet RegisterIntensetFieldEndepout2EnumType = true

	RegisterIntensetFieldEndepout2Shift = 14
	RegisterIntensetFieldEndepout2Mask  = 0x4000
)

// GetEndepout2 Write '1' to enable interrupt for event ENDEPOUT[2]
func (r *RegisterIntensetType) GetEndepout2() RegisterIntensetFieldEndepout2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEndepout2Mask) != 0
}

// SetEndepout2 Write '1' to enable interrupt for event ENDEPOUT[2]
func (r *RegisterIntensetType) SetEndepout2(value RegisterIntensetFieldEndepout2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEndepout2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEndepout2Mask)
	}
}

type RegisterIntensetFieldEndepout3EnumType bool

const (
	// RegisterIntensetFieldEndepout3EnumDisabled Read: Disabled
	RegisterIntensetFieldEndepout3EnumDisabled RegisterIntensetFieldEndepout3EnumType = false

	// RegisterIntensetFieldEndepout3EnumEnabled Read: Enabled
	RegisterIntensetFieldEndepout3EnumEnabled RegisterIntensetFieldEndepout3EnumType = true

	// RegisterIntensetFieldEndepout3EnumSet Enable
	RegisterIntensetFieldEndepout3EnumSet RegisterIntensetFieldEndepout3EnumType = true

	RegisterIntensetFieldEndepout3Shift = 15
	RegisterIntensetFieldEndepout3Mask  = 0x8000
)

// GetEndepout3 Write '1' to enable interrupt for event ENDEPOUT[3]
func (r *RegisterIntensetType) GetEndepout3() RegisterIntensetFieldEndepout3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEndepout3Mask) != 0
}

// SetEndepout3 Write '1' to enable interrupt for event ENDEPOUT[3]
func (r *RegisterIntensetType) SetEndepout3(value RegisterIntensetFieldEndepout3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEndepout3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEndepout3Mask)
	}
}

type RegisterIntensetFieldEndepout4EnumType bool

const (
	// RegisterIntensetFieldEndepout4EnumDisabled Read: Disabled
	RegisterIntensetFieldEndepout4EnumDisabled RegisterIntensetFieldEndepout4EnumType = false

	// RegisterIntensetFieldEndepout4EnumEnabled Read: Enabled
	RegisterIntensetFieldEndepout4EnumEnabled RegisterIntensetFieldEndepout4EnumType = true

	// RegisterIntensetFieldEndepout4EnumSet Enable
	RegisterIntensetFieldEndepout4EnumSet RegisterIntensetFieldEndepout4EnumType = true

	RegisterIntensetFieldEndepout4Shift = 16
	RegisterIntensetFieldEndepout4Mask  = 0x10000
)

// GetEndepout4 Write '1' to enable interrupt for event ENDEPOUT[4]
func (r *RegisterIntensetType) GetEndepout4() RegisterIntensetFieldEndepout4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEndepout4Mask) != 0
}

// SetEndepout4 Write '1' to enable interrupt for event ENDEPOUT[4]
func (r *RegisterIntensetType) SetEndepout4(value RegisterIntensetFieldEndepout4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEndepout4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEndepout4Mask)
	}
}

type RegisterIntensetFieldEndepout5EnumType bool

const (
	// RegisterIntensetFieldEndepout5EnumDisabled Read: Disabled
	RegisterIntensetFieldEndepout5EnumDisabled RegisterIntensetFieldEndepout5EnumType = false

	// RegisterIntensetFieldEndepout5EnumEnabled Read: Enabled
	RegisterIntensetFieldEndepout5EnumEnabled RegisterIntensetFieldEndepout5EnumType = true

	// RegisterIntensetFieldEndepout5EnumSet Enable
	RegisterIntensetFieldEndepout5EnumSet RegisterIntensetFieldEndepout5EnumType = true

	RegisterIntensetFieldEndepout5Shift = 17
	RegisterIntensetFieldEndepout5Mask  = 0x20000
)

// GetEndepout5 Write '1' to enable interrupt for event ENDEPOUT[5]
func (r *RegisterIntensetType) GetEndepout5() RegisterIntensetFieldEndepout5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEndepout5Mask) != 0
}

// SetEndepout5 Write '1' to enable interrupt for event ENDEPOUT[5]
func (r *RegisterIntensetType) SetEndepout5(value RegisterIntensetFieldEndepout5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEndepout5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEndepout5Mask)
	}
}

type RegisterIntensetFieldEndepout6EnumType bool

const (
	// RegisterIntensetFieldEndepout6EnumDisabled Read: Disabled
	RegisterIntensetFieldEndepout6EnumDisabled RegisterIntensetFieldEndepout6EnumType = false

	// RegisterIntensetFieldEndepout6EnumEnabled Read: Enabled
	RegisterIntensetFieldEndepout6EnumEnabled RegisterIntensetFieldEndepout6EnumType = true

	// RegisterIntensetFieldEndepout6EnumSet Enable
	RegisterIntensetFieldEndepout6EnumSet RegisterIntensetFieldEndepout6EnumType = true

	RegisterIntensetFieldEndepout6Shift = 18
	RegisterIntensetFieldEndepout6Mask  = 0x40000
)

// GetEndepout6 Write '1' to enable interrupt for event ENDEPOUT[6]
func (r *RegisterIntensetType) GetEndepout6() RegisterIntensetFieldEndepout6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEndepout6Mask) != 0
}

// SetEndepout6 Write '1' to enable interrupt for event ENDEPOUT[6]
func (r *RegisterIntensetType) SetEndepout6(value RegisterIntensetFieldEndepout6EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEndepout6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEndepout6Mask)
	}
}

type RegisterIntensetFieldEndepout7EnumType bool

const (
	// RegisterIntensetFieldEndepout7EnumDisabled Read: Disabled
	RegisterIntensetFieldEndepout7EnumDisabled RegisterIntensetFieldEndepout7EnumType = false

	// RegisterIntensetFieldEndepout7EnumEnabled Read: Enabled
	RegisterIntensetFieldEndepout7EnumEnabled RegisterIntensetFieldEndepout7EnumType = true

	// RegisterIntensetFieldEndepout7EnumSet Enable
	RegisterIntensetFieldEndepout7EnumSet RegisterIntensetFieldEndepout7EnumType = true

	RegisterIntensetFieldEndepout7Shift = 19
	RegisterIntensetFieldEndepout7Mask  = 0x80000
)

// GetEndepout7 Write '1' to enable interrupt for event ENDEPOUT[7]
func (r *RegisterIntensetType) GetEndepout7() RegisterIntensetFieldEndepout7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEndepout7Mask) != 0
}

// SetEndepout7 Write '1' to enable interrupt for event ENDEPOUT[7]
func (r *RegisterIntensetType) SetEndepout7(value RegisterIntensetFieldEndepout7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEndepout7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEndepout7Mask)
	}
}

type RegisterIntensetFieldEndisooutEnumType bool

const (
	// RegisterIntensetFieldEndisooutEnumDisabled Read: Disabled
	RegisterIntensetFieldEndisooutEnumDisabled RegisterIntensetFieldEndisooutEnumType = false

	// RegisterIntensetFieldEndisooutEnumEnabled Read: Enabled
	RegisterIntensetFieldEndisooutEnumEnabled RegisterIntensetFieldEndisooutEnumType = true

	// RegisterIntensetFieldEndisooutEnumSet Enable
	RegisterIntensetFieldEndisooutEnumSet RegisterIntensetFieldEndisooutEnumType = true

	RegisterIntensetFieldEndisooutShift = 20
	RegisterIntensetFieldEndisooutMask  = 0x100000
)

// GetEndisoout Write '1' to enable interrupt for event ENDISOOUT
func (r *RegisterIntensetType) GetEndisoout() RegisterIntensetFieldEndisooutEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEndisooutMask) != 0
}

// SetEndisoout Write '1' to enable interrupt for event ENDISOOUT
func (r *RegisterIntensetType) SetEndisoout(value RegisterIntensetFieldEndisooutEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEndisooutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEndisooutMask)
	}
}

type RegisterIntensetFieldSofEnumType bool

const (
	// RegisterIntensetFieldSofEnumDisabled Read: Disabled
	RegisterIntensetFieldSofEnumDisabled RegisterIntensetFieldSofEnumType = false

	// RegisterIntensetFieldSofEnumEnabled Read: Enabled
	RegisterIntensetFieldSofEnumEnabled RegisterIntensetFieldSofEnumType = true

	// RegisterIntensetFieldSofEnumSet Enable
	RegisterIntensetFieldSofEnumSet RegisterIntensetFieldSofEnumType = true

	RegisterIntensetFieldSofShift = 21
	RegisterIntensetFieldSofMask  = 0x200000
)

// GetSof Write '1' to enable interrupt for event SOF
func (r *RegisterIntensetType) GetSof() RegisterIntensetFieldSofEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldSofMask) != 0
}

// SetSof Write '1' to enable interrupt for event SOF
func (r *RegisterIntensetType) SetSof(value RegisterIntensetFieldSofEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldSofMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldSofMask)
	}
}

type RegisterIntensetFieldUsbeventEnumType bool

const (
	// RegisterIntensetFieldUsbeventEnumDisabled Read: Disabled
	RegisterIntensetFieldUsbeventEnumDisabled RegisterIntensetFieldUsbeventEnumType = false

	// RegisterIntensetFieldUsbeventEnumEnabled Read: Enabled
	RegisterIntensetFieldUsbeventEnumEnabled RegisterIntensetFieldUsbeventEnumType = true

	// RegisterIntensetFieldUsbeventEnumSet Enable
	RegisterIntensetFieldUsbeventEnumSet RegisterIntensetFieldUsbeventEnumType = true

	RegisterIntensetFieldUsbeventShift = 22
	RegisterIntensetFieldUsbeventMask  = 0x400000
)

// GetUsbevent Write '1' to enable interrupt for event USBEVENT
func (r *RegisterIntensetType) GetUsbevent() RegisterIntensetFieldUsbeventEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldUsbeventMask) != 0
}

// SetUsbevent Write '1' to enable interrupt for event USBEVENT
func (r *RegisterIntensetType) SetUsbevent(value RegisterIntensetFieldUsbeventEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldUsbeventMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldUsbeventMask)
	}
}

type RegisterIntensetFieldEp0setupEnumType bool

const (
	// RegisterIntensetFieldEp0setupEnumDisabled Read: Disabled
	RegisterIntensetFieldEp0setupEnumDisabled RegisterIntensetFieldEp0setupEnumType = false

	// RegisterIntensetFieldEp0setupEnumEnabled Read: Enabled
	RegisterIntensetFieldEp0setupEnumEnabled RegisterIntensetFieldEp0setupEnumType = true

	// RegisterIntensetFieldEp0setupEnumSet Enable
	RegisterIntensetFieldEp0setupEnumSet RegisterIntensetFieldEp0setupEnumType = true

	RegisterIntensetFieldEp0setupShift = 23
	RegisterIntensetFieldEp0setupMask  = 0x800000
)

// GetEp0setup Write '1' to enable interrupt for event EP0SETUP
func (r *RegisterIntensetType) GetEp0setup() RegisterIntensetFieldEp0setupEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEp0setupMask) != 0
}

// SetEp0setup Write '1' to enable interrupt for event EP0SETUP
func (r *RegisterIntensetType) SetEp0setup(value RegisterIntensetFieldEp0setupEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEp0setupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEp0setupMask)
	}
}

type RegisterIntensetFieldEpdataEnumType bool

const (
	// RegisterIntensetFieldEpdataEnumDisabled Read: Disabled
	RegisterIntensetFieldEpdataEnumDisabled RegisterIntensetFieldEpdataEnumType = false

	// RegisterIntensetFieldEpdataEnumEnabled Read: Enabled
	RegisterIntensetFieldEpdataEnumEnabled RegisterIntensetFieldEpdataEnumType = true

	// RegisterIntensetFieldEpdataEnumSet Enable
	RegisterIntensetFieldEpdataEnumSet RegisterIntensetFieldEpdataEnumType = true

	RegisterIntensetFieldEpdataShift = 24
	RegisterIntensetFieldEpdataMask  = 0x1000000
)

// GetEpdata Write '1' to enable interrupt for event EPDATA
func (r *RegisterIntensetType) GetEpdata() RegisterIntensetFieldEpdataEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEpdataMask) != 0
}

// SetEpdata Write '1' to enable interrupt for event EPDATA
func (r *RegisterIntensetType) SetEpdata(value RegisterIntensetFieldEpdataEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEpdataMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEpdataMask)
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

type RegisterIntenclrFieldUsbresetEnumType bool

const (
	// RegisterIntenclrFieldUsbresetEnumDisabled Read: Disabled
	RegisterIntenclrFieldUsbresetEnumDisabled RegisterIntenclrFieldUsbresetEnumType = false

	// RegisterIntenclrFieldUsbresetEnumEnabled Read: Enabled
	RegisterIntenclrFieldUsbresetEnumEnabled RegisterIntenclrFieldUsbresetEnumType = true

	// RegisterIntenclrFieldUsbresetEnumClear Disable
	RegisterIntenclrFieldUsbresetEnumClear RegisterIntenclrFieldUsbresetEnumType = true

	RegisterIntenclrFieldUsbresetShift = 0
	RegisterIntenclrFieldUsbresetMask  = 0x1
)

// GetUsbreset Write '1' to disable interrupt for event USBRESET
func (r *RegisterIntenclrType) GetUsbreset() RegisterIntenclrFieldUsbresetEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldUsbresetMask) != 0
}

// SetUsbreset Write '1' to disable interrupt for event USBRESET
func (r *RegisterIntenclrType) SetUsbreset(value RegisterIntenclrFieldUsbresetEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldUsbresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldUsbresetMask)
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

	RegisterIntenclrFieldStartedShift = 1
	RegisterIntenclrFieldStartedMask  = 0x2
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

type RegisterIntenclrFieldEndepin0EnumType bool

const (
	// RegisterIntenclrFieldEndepin0EnumDisabled Read: Disabled
	RegisterIntenclrFieldEndepin0EnumDisabled RegisterIntenclrFieldEndepin0EnumType = false

	// RegisterIntenclrFieldEndepin0EnumEnabled Read: Enabled
	RegisterIntenclrFieldEndepin0EnumEnabled RegisterIntenclrFieldEndepin0EnumType = true

	// RegisterIntenclrFieldEndepin0EnumClear Disable
	RegisterIntenclrFieldEndepin0EnumClear RegisterIntenclrFieldEndepin0EnumType = true

	RegisterIntenclrFieldEndepin0Shift = 2
	RegisterIntenclrFieldEndepin0Mask  = 0x4
)

// GetEndepin0 Write '1' to disable interrupt for event ENDEPIN[0]
func (r *RegisterIntenclrType) GetEndepin0() RegisterIntenclrFieldEndepin0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEndepin0Mask) != 0
}

// SetEndepin0 Write '1' to disable interrupt for event ENDEPIN[0]
func (r *RegisterIntenclrType) SetEndepin0(value RegisterIntenclrFieldEndepin0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEndepin0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEndepin0Mask)
	}
}

type RegisterIntenclrFieldEndepin1EnumType bool

const (
	// RegisterIntenclrFieldEndepin1EnumDisabled Read: Disabled
	RegisterIntenclrFieldEndepin1EnumDisabled RegisterIntenclrFieldEndepin1EnumType = false

	// RegisterIntenclrFieldEndepin1EnumEnabled Read: Enabled
	RegisterIntenclrFieldEndepin1EnumEnabled RegisterIntenclrFieldEndepin1EnumType = true

	// RegisterIntenclrFieldEndepin1EnumClear Disable
	RegisterIntenclrFieldEndepin1EnumClear RegisterIntenclrFieldEndepin1EnumType = true

	RegisterIntenclrFieldEndepin1Shift = 3
	RegisterIntenclrFieldEndepin1Mask  = 0x8
)

// GetEndepin1 Write '1' to disable interrupt for event ENDEPIN[1]
func (r *RegisterIntenclrType) GetEndepin1() RegisterIntenclrFieldEndepin1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEndepin1Mask) != 0
}

// SetEndepin1 Write '1' to disable interrupt for event ENDEPIN[1]
func (r *RegisterIntenclrType) SetEndepin1(value RegisterIntenclrFieldEndepin1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEndepin1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEndepin1Mask)
	}
}

type RegisterIntenclrFieldEndepin2EnumType bool

const (
	// RegisterIntenclrFieldEndepin2EnumDisabled Read: Disabled
	RegisterIntenclrFieldEndepin2EnumDisabled RegisterIntenclrFieldEndepin2EnumType = false

	// RegisterIntenclrFieldEndepin2EnumEnabled Read: Enabled
	RegisterIntenclrFieldEndepin2EnumEnabled RegisterIntenclrFieldEndepin2EnumType = true

	// RegisterIntenclrFieldEndepin2EnumClear Disable
	RegisterIntenclrFieldEndepin2EnumClear RegisterIntenclrFieldEndepin2EnumType = true

	RegisterIntenclrFieldEndepin2Shift = 4
	RegisterIntenclrFieldEndepin2Mask  = 0x10
)

// GetEndepin2 Write '1' to disable interrupt for event ENDEPIN[2]
func (r *RegisterIntenclrType) GetEndepin2() RegisterIntenclrFieldEndepin2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEndepin2Mask) != 0
}

// SetEndepin2 Write '1' to disable interrupt for event ENDEPIN[2]
func (r *RegisterIntenclrType) SetEndepin2(value RegisterIntenclrFieldEndepin2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEndepin2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEndepin2Mask)
	}
}

type RegisterIntenclrFieldEndepin3EnumType bool

const (
	// RegisterIntenclrFieldEndepin3EnumDisabled Read: Disabled
	RegisterIntenclrFieldEndepin3EnumDisabled RegisterIntenclrFieldEndepin3EnumType = false

	// RegisterIntenclrFieldEndepin3EnumEnabled Read: Enabled
	RegisterIntenclrFieldEndepin3EnumEnabled RegisterIntenclrFieldEndepin3EnumType = true

	// RegisterIntenclrFieldEndepin3EnumClear Disable
	RegisterIntenclrFieldEndepin3EnumClear RegisterIntenclrFieldEndepin3EnumType = true

	RegisterIntenclrFieldEndepin3Shift = 5
	RegisterIntenclrFieldEndepin3Mask  = 0x20
)

// GetEndepin3 Write '1' to disable interrupt for event ENDEPIN[3]
func (r *RegisterIntenclrType) GetEndepin3() RegisterIntenclrFieldEndepin3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEndepin3Mask) != 0
}

// SetEndepin3 Write '1' to disable interrupt for event ENDEPIN[3]
func (r *RegisterIntenclrType) SetEndepin3(value RegisterIntenclrFieldEndepin3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEndepin3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEndepin3Mask)
	}
}

type RegisterIntenclrFieldEndepin4EnumType bool

const (
	// RegisterIntenclrFieldEndepin4EnumDisabled Read: Disabled
	RegisterIntenclrFieldEndepin4EnumDisabled RegisterIntenclrFieldEndepin4EnumType = false

	// RegisterIntenclrFieldEndepin4EnumEnabled Read: Enabled
	RegisterIntenclrFieldEndepin4EnumEnabled RegisterIntenclrFieldEndepin4EnumType = true

	// RegisterIntenclrFieldEndepin4EnumClear Disable
	RegisterIntenclrFieldEndepin4EnumClear RegisterIntenclrFieldEndepin4EnumType = true

	RegisterIntenclrFieldEndepin4Shift = 6
	RegisterIntenclrFieldEndepin4Mask  = 0x40
)

// GetEndepin4 Write '1' to disable interrupt for event ENDEPIN[4]
func (r *RegisterIntenclrType) GetEndepin4() RegisterIntenclrFieldEndepin4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEndepin4Mask) != 0
}

// SetEndepin4 Write '1' to disable interrupt for event ENDEPIN[4]
func (r *RegisterIntenclrType) SetEndepin4(value RegisterIntenclrFieldEndepin4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEndepin4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEndepin4Mask)
	}
}

type RegisterIntenclrFieldEndepin5EnumType bool

const (
	// RegisterIntenclrFieldEndepin5EnumDisabled Read: Disabled
	RegisterIntenclrFieldEndepin5EnumDisabled RegisterIntenclrFieldEndepin5EnumType = false

	// RegisterIntenclrFieldEndepin5EnumEnabled Read: Enabled
	RegisterIntenclrFieldEndepin5EnumEnabled RegisterIntenclrFieldEndepin5EnumType = true

	// RegisterIntenclrFieldEndepin5EnumClear Disable
	RegisterIntenclrFieldEndepin5EnumClear RegisterIntenclrFieldEndepin5EnumType = true

	RegisterIntenclrFieldEndepin5Shift = 7
	RegisterIntenclrFieldEndepin5Mask  = 0x80
)

// GetEndepin5 Write '1' to disable interrupt for event ENDEPIN[5]
func (r *RegisterIntenclrType) GetEndepin5() RegisterIntenclrFieldEndepin5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEndepin5Mask) != 0
}

// SetEndepin5 Write '1' to disable interrupt for event ENDEPIN[5]
func (r *RegisterIntenclrType) SetEndepin5(value RegisterIntenclrFieldEndepin5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEndepin5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEndepin5Mask)
	}
}

type RegisterIntenclrFieldEndepin6EnumType bool

const (
	// RegisterIntenclrFieldEndepin6EnumDisabled Read: Disabled
	RegisterIntenclrFieldEndepin6EnumDisabled RegisterIntenclrFieldEndepin6EnumType = false

	// RegisterIntenclrFieldEndepin6EnumEnabled Read: Enabled
	RegisterIntenclrFieldEndepin6EnumEnabled RegisterIntenclrFieldEndepin6EnumType = true

	// RegisterIntenclrFieldEndepin6EnumClear Disable
	RegisterIntenclrFieldEndepin6EnumClear RegisterIntenclrFieldEndepin6EnumType = true

	RegisterIntenclrFieldEndepin6Shift = 8
	RegisterIntenclrFieldEndepin6Mask  = 0x100
)

// GetEndepin6 Write '1' to disable interrupt for event ENDEPIN[6]
func (r *RegisterIntenclrType) GetEndepin6() RegisterIntenclrFieldEndepin6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEndepin6Mask) != 0
}

// SetEndepin6 Write '1' to disable interrupt for event ENDEPIN[6]
func (r *RegisterIntenclrType) SetEndepin6(value RegisterIntenclrFieldEndepin6EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEndepin6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEndepin6Mask)
	}
}

type RegisterIntenclrFieldEndepin7EnumType bool

const (
	// RegisterIntenclrFieldEndepin7EnumDisabled Read: Disabled
	RegisterIntenclrFieldEndepin7EnumDisabled RegisterIntenclrFieldEndepin7EnumType = false

	// RegisterIntenclrFieldEndepin7EnumEnabled Read: Enabled
	RegisterIntenclrFieldEndepin7EnumEnabled RegisterIntenclrFieldEndepin7EnumType = true

	// RegisterIntenclrFieldEndepin7EnumClear Disable
	RegisterIntenclrFieldEndepin7EnumClear RegisterIntenclrFieldEndepin7EnumType = true

	RegisterIntenclrFieldEndepin7Shift = 9
	RegisterIntenclrFieldEndepin7Mask  = 0x200
)

// GetEndepin7 Write '1' to disable interrupt for event ENDEPIN[7]
func (r *RegisterIntenclrType) GetEndepin7() RegisterIntenclrFieldEndepin7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEndepin7Mask) != 0
}

// SetEndepin7 Write '1' to disable interrupt for event ENDEPIN[7]
func (r *RegisterIntenclrType) SetEndepin7(value RegisterIntenclrFieldEndepin7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEndepin7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEndepin7Mask)
	}
}

type RegisterIntenclrFieldEp0datadoneEnumType bool

const (
	// RegisterIntenclrFieldEp0datadoneEnumDisabled Read: Disabled
	RegisterIntenclrFieldEp0datadoneEnumDisabled RegisterIntenclrFieldEp0datadoneEnumType = false

	// RegisterIntenclrFieldEp0datadoneEnumEnabled Read: Enabled
	RegisterIntenclrFieldEp0datadoneEnumEnabled RegisterIntenclrFieldEp0datadoneEnumType = true

	// RegisterIntenclrFieldEp0datadoneEnumClear Disable
	RegisterIntenclrFieldEp0datadoneEnumClear RegisterIntenclrFieldEp0datadoneEnumType = true

	RegisterIntenclrFieldEp0datadoneShift = 10
	RegisterIntenclrFieldEp0datadoneMask  = 0x400
)

// GetEp0datadone Write '1' to disable interrupt for event EP0DATADONE
func (r *RegisterIntenclrType) GetEp0datadone() RegisterIntenclrFieldEp0datadoneEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEp0datadoneMask) != 0
}

// SetEp0datadone Write '1' to disable interrupt for event EP0DATADONE
func (r *RegisterIntenclrType) SetEp0datadone(value RegisterIntenclrFieldEp0datadoneEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEp0datadoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEp0datadoneMask)
	}
}

type RegisterIntenclrFieldEndisoinEnumType bool

const (
	// RegisterIntenclrFieldEndisoinEnumDisabled Read: Disabled
	RegisterIntenclrFieldEndisoinEnumDisabled RegisterIntenclrFieldEndisoinEnumType = false

	// RegisterIntenclrFieldEndisoinEnumEnabled Read: Enabled
	RegisterIntenclrFieldEndisoinEnumEnabled RegisterIntenclrFieldEndisoinEnumType = true

	// RegisterIntenclrFieldEndisoinEnumClear Disable
	RegisterIntenclrFieldEndisoinEnumClear RegisterIntenclrFieldEndisoinEnumType = true

	RegisterIntenclrFieldEndisoinShift = 11
	RegisterIntenclrFieldEndisoinMask  = 0x800
)

// GetEndisoin Write '1' to disable interrupt for event ENDISOIN
func (r *RegisterIntenclrType) GetEndisoin() RegisterIntenclrFieldEndisoinEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEndisoinMask) != 0
}

// SetEndisoin Write '1' to disable interrupt for event ENDISOIN
func (r *RegisterIntenclrType) SetEndisoin(value RegisterIntenclrFieldEndisoinEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEndisoinMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEndisoinMask)
	}
}

type RegisterIntenclrFieldEndepout0EnumType bool

const (
	// RegisterIntenclrFieldEndepout0EnumDisabled Read: Disabled
	RegisterIntenclrFieldEndepout0EnumDisabled RegisterIntenclrFieldEndepout0EnumType = false

	// RegisterIntenclrFieldEndepout0EnumEnabled Read: Enabled
	RegisterIntenclrFieldEndepout0EnumEnabled RegisterIntenclrFieldEndepout0EnumType = true

	// RegisterIntenclrFieldEndepout0EnumClear Disable
	RegisterIntenclrFieldEndepout0EnumClear RegisterIntenclrFieldEndepout0EnumType = true

	RegisterIntenclrFieldEndepout0Shift = 12
	RegisterIntenclrFieldEndepout0Mask  = 0x1000
)

// GetEndepout0 Write '1' to disable interrupt for event ENDEPOUT[0]
func (r *RegisterIntenclrType) GetEndepout0() RegisterIntenclrFieldEndepout0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEndepout0Mask) != 0
}

// SetEndepout0 Write '1' to disable interrupt for event ENDEPOUT[0]
func (r *RegisterIntenclrType) SetEndepout0(value RegisterIntenclrFieldEndepout0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEndepout0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEndepout0Mask)
	}
}

type RegisterIntenclrFieldEndepout1EnumType bool

const (
	// RegisterIntenclrFieldEndepout1EnumDisabled Read: Disabled
	RegisterIntenclrFieldEndepout1EnumDisabled RegisterIntenclrFieldEndepout1EnumType = false

	// RegisterIntenclrFieldEndepout1EnumEnabled Read: Enabled
	RegisterIntenclrFieldEndepout1EnumEnabled RegisterIntenclrFieldEndepout1EnumType = true

	// RegisterIntenclrFieldEndepout1EnumClear Disable
	RegisterIntenclrFieldEndepout1EnumClear RegisterIntenclrFieldEndepout1EnumType = true

	RegisterIntenclrFieldEndepout1Shift = 13
	RegisterIntenclrFieldEndepout1Mask  = 0x2000
)

// GetEndepout1 Write '1' to disable interrupt for event ENDEPOUT[1]
func (r *RegisterIntenclrType) GetEndepout1() RegisterIntenclrFieldEndepout1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEndepout1Mask) != 0
}

// SetEndepout1 Write '1' to disable interrupt for event ENDEPOUT[1]
func (r *RegisterIntenclrType) SetEndepout1(value RegisterIntenclrFieldEndepout1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEndepout1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEndepout1Mask)
	}
}

type RegisterIntenclrFieldEndepout2EnumType bool

const (
	// RegisterIntenclrFieldEndepout2EnumDisabled Read: Disabled
	RegisterIntenclrFieldEndepout2EnumDisabled RegisterIntenclrFieldEndepout2EnumType = false

	// RegisterIntenclrFieldEndepout2EnumEnabled Read: Enabled
	RegisterIntenclrFieldEndepout2EnumEnabled RegisterIntenclrFieldEndepout2EnumType = true

	// RegisterIntenclrFieldEndepout2EnumClear Disable
	RegisterIntenclrFieldEndepout2EnumClear RegisterIntenclrFieldEndepout2EnumType = true

	RegisterIntenclrFieldEndepout2Shift = 14
	RegisterIntenclrFieldEndepout2Mask  = 0x4000
)

// GetEndepout2 Write '1' to disable interrupt for event ENDEPOUT[2]
func (r *RegisterIntenclrType) GetEndepout2() RegisterIntenclrFieldEndepout2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEndepout2Mask) != 0
}

// SetEndepout2 Write '1' to disable interrupt for event ENDEPOUT[2]
func (r *RegisterIntenclrType) SetEndepout2(value RegisterIntenclrFieldEndepout2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEndepout2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEndepout2Mask)
	}
}

type RegisterIntenclrFieldEndepout3EnumType bool

const (
	// RegisterIntenclrFieldEndepout3EnumDisabled Read: Disabled
	RegisterIntenclrFieldEndepout3EnumDisabled RegisterIntenclrFieldEndepout3EnumType = false

	// RegisterIntenclrFieldEndepout3EnumEnabled Read: Enabled
	RegisterIntenclrFieldEndepout3EnumEnabled RegisterIntenclrFieldEndepout3EnumType = true

	// RegisterIntenclrFieldEndepout3EnumClear Disable
	RegisterIntenclrFieldEndepout3EnumClear RegisterIntenclrFieldEndepout3EnumType = true

	RegisterIntenclrFieldEndepout3Shift = 15
	RegisterIntenclrFieldEndepout3Mask  = 0x8000
)

// GetEndepout3 Write '1' to disable interrupt for event ENDEPOUT[3]
func (r *RegisterIntenclrType) GetEndepout3() RegisterIntenclrFieldEndepout3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEndepout3Mask) != 0
}

// SetEndepout3 Write '1' to disable interrupt for event ENDEPOUT[3]
func (r *RegisterIntenclrType) SetEndepout3(value RegisterIntenclrFieldEndepout3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEndepout3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEndepout3Mask)
	}
}

type RegisterIntenclrFieldEndepout4EnumType bool

const (
	// RegisterIntenclrFieldEndepout4EnumDisabled Read: Disabled
	RegisterIntenclrFieldEndepout4EnumDisabled RegisterIntenclrFieldEndepout4EnumType = false

	// RegisterIntenclrFieldEndepout4EnumEnabled Read: Enabled
	RegisterIntenclrFieldEndepout4EnumEnabled RegisterIntenclrFieldEndepout4EnumType = true

	// RegisterIntenclrFieldEndepout4EnumClear Disable
	RegisterIntenclrFieldEndepout4EnumClear RegisterIntenclrFieldEndepout4EnumType = true

	RegisterIntenclrFieldEndepout4Shift = 16
	RegisterIntenclrFieldEndepout4Mask  = 0x10000
)

// GetEndepout4 Write '1' to disable interrupt for event ENDEPOUT[4]
func (r *RegisterIntenclrType) GetEndepout4() RegisterIntenclrFieldEndepout4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEndepout4Mask) != 0
}

// SetEndepout4 Write '1' to disable interrupt for event ENDEPOUT[4]
func (r *RegisterIntenclrType) SetEndepout4(value RegisterIntenclrFieldEndepout4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEndepout4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEndepout4Mask)
	}
}

type RegisterIntenclrFieldEndepout5EnumType bool

const (
	// RegisterIntenclrFieldEndepout5EnumDisabled Read: Disabled
	RegisterIntenclrFieldEndepout5EnumDisabled RegisterIntenclrFieldEndepout5EnumType = false

	// RegisterIntenclrFieldEndepout5EnumEnabled Read: Enabled
	RegisterIntenclrFieldEndepout5EnumEnabled RegisterIntenclrFieldEndepout5EnumType = true

	// RegisterIntenclrFieldEndepout5EnumClear Disable
	RegisterIntenclrFieldEndepout5EnumClear RegisterIntenclrFieldEndepout5EnumType = true

	RegisterIntenclrFieldEndepout5Shift = 17
	RegisterIntenclrFieldEndepout5Mask  = 0x20000
)

// GetEndepout5 Write '1' to disable interrupt for event ENDEPOUT[5]
func (r *RegisterIntenclrType) GetEndepout5() RegisterIntenclrFieldEndepout5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEndepout5Mask) != 0
}

// SetEndepout5 Write '1' to disable interrupt for event ENDEPOUT[5]
func (r *RegisterIntenclrType) SetEndepout5(value RegisterIntenclrFieldEndepout5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEndepout5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEndepout5Mask)
	}
}

type RegisterIntenclrFieldEndepout6EnumType bool

const (
	// RegisterIntenclrFieldEndepout6EnumDisabled Read: Disabled
	RegisterIntenclrFieldEndepout6EnumDisabled RegisterIntenclrFieldEndepout6EnumType = false

	// RegisterIntenclrFieldEndepout6EnumEnabled Read: Enabled
	RegisterIntenclrFieldEndepout6EnumEnabled RegisterIntenclrFieldEndepout6EnumType = true

	// RegisterIntenclrFieldEndepout6EnumClear Disable
	RegisterIntenclrFieldEndepout6EnumClear RegisterIntenclrFieldEndepout6EnumType = true

	RegisterIntenclrFieldEndepout6Shift = 18
	RegisterIntenclrFieldEndepout6Mask  = 0x40000
)

// GetEndepout6 Write '1' to disable interrupt for event ENDEPOUT[6]
func (r *RegisterIntenclrType) GetEndepout6() RegisterIntenclrFieldEndepout6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEndepout6Mask) != 0
}

// SetEndepout6 Write '1' to disable interrupt for event ENDEPOUT[6]
func (r *RegisterIntenclrType) SetEndepout6(value RegisterIntenclrFieldEndepout6EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEndepout6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEndepout6Mask)
	}
}

type RegisterIntenclrFieldEndepout7EnumType bool

const (
	// RegisterIntenclrFieldEndepout7EnumDisabled Read: Disabled
	RegisterIntenclrFieldEndepout7EnumDisabled RegisterIntenclrFieldEndepout7EnumType = false

	// RegisterIntenclrFieldEndepout7EnumEnabled Read: Enabled
	RegisterIntenclrFieldEndepout7EnumEnabled RegisterIntenclrFieldEndepout7EnumType = true

	// RegisterIntenclrFieldEndepout7EnumClear Disable
	RegisterIntenclrFieldEndepout7EnumClear RegisterIntenclrFieldEndepout7EnumType = true

	RegisterIntenclrFieldEndepout7Shift = 19
	RegisterIntenclrFieldEndepout7Mask  = 0x80000
)

// GetEndepout7 Write '1' to disable interrupt for event ENDEPOUT[7]
func (r *RegisterIntenclrType) GetEndepout7() RegisterIntenclrFieldEndepout7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEndepout7Mask) != 0
}

// SetEndepout7 Write '1' to disable interrupt for event ENDEPOUT[7]
func (r *RegisterIntenclrType) SetEndepout7(value RegisterIntenclrFieldEndepout7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEndepout7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEndepout7Mask)
	}
}

type RegisterIntenclrFieldEndisooutEnumType bool

const (
	// RegisterIntenclrFieldEndisooutEnumDisabled Read: Disabled
	RegisterIntenclrFieldEndisooutEnumDisabled RegisterIntenclrFieldEndisooutEnumType = false

	// RegisterIntenclrFieldEndisooutEnumEnabled Read: Enabled
	RegisterIntenclrFieldEndisooutEnumEnabled RegisterIntenclrFieldEndisooutEnumType = true

	// RegisterIntenclrFieldEndisooutEnumClear Disable
	RegisterIntenclrFieldEndisooutEnumClear RegisterIntenclrFieldEndisooutEnumType = true

	RegisterIntenclrFieldEndisooutShift = 20
	RegisterIntenclrFieldEndisooutMask  = 0x100000
)

// GetEndisoout Write '1' to disable interrupt for event ENDISOOUT
func (r *RegisterIntenclrType) GetEndisoout() RegisterIntenclrFieldEndisooutEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEndisooutMask) != 0
}

// SetEndisoout Write '1' to disable interrupt for event ENDISOOUT
func (r *RegisterIntenclrType) SetEndisoout(value RegisterIntenclrFieldEndisooutEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEndisooutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEndisooutMask)
	}
}

type RegisterIntenclrFieldSofEnumType bool

const (
	// RegisterIntenclrFieldSofEnumDisabled Read: Disabled
	RegisterIntenclrFieldSofEnumDisabled RegisterIntenclrFieldSofEnumType = false

	// RegisterIntenclrFieldSofEnumEnabled Read: Enabled
	RegisterIntenclrFieldSofEnumEnabled RegisterIntenclrFieldSofEnumType = true

	// RegisterIntenclrFieldSofEnumClear Disable
	RegisterIntenclrFieldSofEnumClear RegisterIntenclrFieldSofEnumType = true

	RegisterIntenclrFieldSofShift = 21
	RegisterIntenclrFieldSofMask  = 0x200000
)

// GetSof Write '1' to disable interrupt for event SOF
func (r *RegisterIntenclrType) GetSof() RegisterIntenclrFieldSofEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldSofMask) != 0
}

// SetSof Write '1' to disable interrupt for event SOF
func (r *RegisterIntenclrType) SetSof(value RegisterIntenclrFieldSofEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldSofMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldSofMask)
	}
}

type RegisterIntenclrFieldUsbeventEnumType bool

const (
	// RegisterIntenclrFieldUsbeventEnumDisabled Read: Disabled
	RegisterIntenclrFieldUsbeventEnumDisabled RegisterIntenclrFieldUsbeventEnumType = false

	// RegisterIntenclrFieldUsbeventEnumEnabled Read: Enabled
	RegisterIntenclrFieldUsbeventEnumEnabled RegisterIntenclrFieldUsbeventEnumType = true

	// RegisterIntenclrFieldUsbeventEnumClear Disable
	RegisterIntenclrFieldUsbeventEnumClear RegisterIntenclrFieldUsbeventEnumType = true

	RegisterIntenclrFieldUsbeventShift = 22
	RegisterIntenclrFieldUsbeventMask  = 0x400000
)

// GetUsbevent Write '1' to disable interrupt for event USBEVENT
func (r *RegisterIntenclrType) GetUsbevent() RegisterIntenclrFieldUsbeventEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldUsbeventMask) != 0
}

// SetUsbevent Write '1' to disable interrupt for event USBEVENT
func (r *RegisterIntenclrType) SetUsbevent(value RegisterIntenclrFieldUsbeventEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldUsbeventMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldUsbeventMask)
	}
}

type RegisterIntenclrFieldEp0setupEnumType bool

const (
	// RegisterIntenclrFieldEp0setupEnumDisabled Read: Disabled
	RegisterIntenclrFieldEp0setupEnumDisabled RegisterIntenclrFieldEp0setupEnumType = false

	// RegisterIntenclrFieldEp0setupEnumEnabled Read: Enabled
	RegisterIntenclrFieldEp0setupEnumEnabled RegisterIntenclrFieldEp0setupEnumType = true

	// RegisterIntenclrFieldEp0setupEnumClear Disable
	RegisterIntenclrFieldEp0setupEnumClear RegisterIntenclrFieldEp0setupEnumType = true

	RegisterIntenclrFieldEp0setupShift = 23
	RegisterIntenclrFieldEp0setupMask  = 0x800000
)

// GetEp0setup Write '1' to disable interrupt for event EP0SETUP
func (r *RegisterIntenclrType) GetEp0setup() RegisterIntenclrFieldEp0setupEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEp0setupMask) != 0
}

// SetEp0setup Write '1' to disable interrupt for event EP0SETUP
func (r *RegisterIntenclrType) SetEp0setup(value RegisterIntenclrFieldEp0setupEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEp0setupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEp0setupMask)
	}
}

type RegisterIntenclrFieldEpdataEnumType bool

const (
	// RegisterIntenclrFieldEpdataEnumDisabled Read: Disabled
	RegisterIntenclrFieldEpdataEnumDisabled RegisterIntenclrFieldEpdataEnumType = false

	// RegisterIntenclrFieldEpdataEnumEnabled Read: Enabled
	RegisterIntenclrFieldEpdataEnumEnabled RegisterIntenclrFieldEpdataEnumType = true

	// RegisterIntenclrFieldEpdataEnumClear Disable
	RegisterIntenclrFieldEpdataEnumClear RegisterIntenclrFieldEpdataEnumType = true

	RegisterIntenclrFieldEpdataShift = 24
	RegisterIntenclrFieldEpdataMask  = 0x1000000
)

// GetEpdata Write '1' to disable interrupt for event EPDATA
func (r *RegisterIntenclrType) GetEpdata() RegisterIntenclrFieldEpdataEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEpdataMask) != 0
}

// SetEpdata Write '1' to disable interrupt for event EPDATA
func (r *RegisterIntenclrType) SetEpdata(value RegisterIntenclrFieldEpdataEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEpdataMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEpdataMask)
	}
}

// RegisterEventcauseType Details on what caused the USBEVENT event
type RegisterEventcauseType uint32

func (r *RegisterEventcauseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventcauseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventcauseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventcauseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventcauseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventcauseFieldIsooutcrcEnumType bool

const (
	// RegisterEventcauseFieldIsooutcrcEnumNotdetected No error detected
	RegisterEventcauseFieldIsooutcrcEnumNotdetected RegisterEventcauseFieldIsooutcrcEnumType = false

	// RegisterEventcauseFieldIsooutcrcEnumDetected Error detected
	RegisterEventcauseFieldIsooutcrcEnumDetected RegisterEventcauseFieldIsooutcrcEnumType = true

	RegisterEventcauseFieldIsooutcrcShift = 0
	RegisterEventcauseFieldIsooutcrcMask  = 0x1
)

// GetIsooutcrc CRC error was detected on isochronous OUT endpoint 8. Write '1' to clear.
func (r *RegisterEventcauseType) GetIsooutcrc() RegisterEventcauseFieldIsooutcrcEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventcauseFieldIsooutcrcMask) != 0
}

// SetIsooutcrc CRC error was detected on isochronous OUT endpoint 8. Write '1' to clear.
func (r *RegisterEventcauseType) SetIsooutcrc(value RegisterEventcauseFieldIsooutcrcEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventcauseFieldIsooutcrcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventcauseFieldIsooutcrcMask)
	}
}

type RegisterEventcauseFieldSuspendEnumType bool

const (
	// RegisterEventcauseFieldSuspendEnumNotdetected Suspend not detected
	RegisterEventcauseFieldSuspendEnumNotdetected RegisterEventcauseFieldSuspendEnumType = false

	// RegisterEventcauseFieldSuspendEnumDetected Suspend detected
	RegisterEventcauseFieldSuspendEnumDetected RegisterEventcauseFieldSuspendEnumType = true

	RegisterEventcauseFieldSuspendShift = 8
	RegisterEventcauseFieldSuspendMask  = 0x100
)

// GetSuspend Signals that USB lines have been idle long enough for the device to enter suspend. Write '1' to clear.
func (r *RegisterEventcauseType) GetSuspend() RegisterEventcauseFieldSuspendEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventcauseFieldSuspendMask) != 0
}

// SetSuspend Signals that USB lines have been idle long enough for the device to enter suspend. Write '1' to clear.
func (r *RegisterEventcauseType) SetSuspend(value RegisterEventcauseFieldSuspendEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventcauseFieldSuspendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventcauseFieldSuspendMask)
	}
}

type RegisterEventcauseFieldResumeEnumType bool

const (
	// RegisterEventcauseFieldResumeEnumNotdetected Resume not detected
	RegisterEventcauseFieldResumeEnumNotdetected RegisterEventcauseFieldResumeEnumType = false

	// RegisterEventcauseFieldResumeEnumDetected Resume detected
	RegisterEventcauseFieldResumeEnumDetected RegisterEventcauseFieldResumeEnumType = true

	RegisterEventcauseFieldResumeShift = 9
	RegisterEventcauseFieldResumeMask  = 0x200
)

// GetResume Signals that a RESUME condition (K state or activity restart) has been detected on USB lines. Write '1' to clear.
func (r *RegisterEventcauseType) GetResume() RegisterEventcauseFieldResumeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventcauseFieldResumeMask) != 0
}

// SetResume Signals that a RESUME condition (K state or activity restart) has been detected on USB lines. Write '1' to clear.
func (r *RegisterEventcauseType) SetResume(value RegisterEventcauseFieldResumeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventcauseFieldResumeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventcauseFieldResumeMask)
	}
}

type RegisterEventcauseFieldUsbwuallowedEnumType bool

const (
	// RegisterEventcauseFieldUsbwuallowedEnumNotallowed Wake up not allowed
	RegisterEventcauseFieldUsbwuallowedEnumNotallowed RegisterEventcauseFieldUsbwuallowedEnumType = false

	// RegisterEventcauseFieldUsbwuallowedEnumAllowed Wake up allowed
	RegisterEventcauseFieldUsbwuallowedEnumAllowed RegisterEventcauseFieldUsbwuallowedEnumType = true

	RegisterEventcauseFieldUsbwuallowedShift = 10
	RegisterEventcauseFieldUsbwuallowedMask  = 0x400
)

// GetUsbwuallowed USB MAC has been woken up and operational. Write '1' to clear.
func (r *RegisterEventcauseType) GetUsbwuallowed() RegisterEventcauseFieldUsbwuallowedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventcauseFieldUsbwuallowedMask) != 0
}

// SetUsbwuallowed USB MAC has been woken up and operational. Write '1' to clear.
func (r *RegisterEventcauseType) SetUsbwuallowed(value RegisterEventcauseFieldUsbwuallowedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventcauseFieldUsbwuallowedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventcauseFieldUsbwuallowedMask)
	}
}

type RegisterEventcauseFieldReadyEnumType bool

const (
	// RegisterEventcauseFieldReadyEnumNotdetected USBEVENT was not issued due to USBD peripheral ready
	RegisterEventcauseFieldReadyEnumNotdetected RegisterEventcauseFieldReadyEnumType = false

	// RegisterEventcauseFieldReadyEnumReady USBD peripheral is ready
	RegisterEventcauseFieldReadyEnumReady RegisterEventcauseFieldReadyEnumType = true

	RegisterEventcauseFieldReadyShift = 11
	RegisterEventcauseFieldReadyMask  = 0x800
)

// GetReady USB device is ready for normal operation. Write '1' to clear.
func (r *RegisterEventcauseType) GetReady() RegisterEventcauseFieldReadyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventcauseFieldReadyMask) != 0
}

// SetReady USB device is ready for normal operation. Write '1' to clear.
func (r *RegisterEventcauseType) SetReady(value RegisterEventcauseFieldReadyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventcauseFieldReadyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventcauseFieldReadyMask)
	}
}

// RegisterEpstatusType Provides information on which endpoint's EasyDMA registers have been captured
type RegisterEpstatusType uint32

func (r *RegisterEpstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEpstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEpstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEpstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEpstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEpstatusFieldEpin0EnumType bool

const (
	// RegisterEpstatusFieldEpin0EnumNodata EasyDMA registers have not been captured for this endpoint
	RegisterEpstatusFieldEpin0EnumNodata RegisterEpstatusFieldEpin0EnumType = false

	// RegisterEpstatusFieldEpin0EnumDatadone EasyDMA registers have been captured for this endpoint
	RegisterEpstatusFieldEpin0EnumDatadone RegisterEpstatusFieldEpin0EnumType = true

	RegisterEpstatusFieldEpin0Shift = 0
	RegisterEpstatusFieldEpin0Mask  = 0x1
)

// GetEpin0 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) GetEpin0() RegisterEpstatusFieldEpin0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusFieldEpin0Mask) != 0
}

// SetEpin0 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) SetEpin0(value RegisterEpstatusFieldEpin0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusFieldEpin0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusFieldEpin0Mask)
	}
}

type RegisterEpstatusFieldEpin1EnumType bool

const (
	// RegisterEpstatusFieldEpin1EnumNodata EasyDMA registers have not been captured for this endpoint
	RegisterEpstatusFieldEpin1EnumNodata RegisterEpstatusFieldEpin1EnumType = false

	// RegisterEpstatusFieldEpin1EnumDatadone EasyDMA registers have been captured for this endpoint
	RegisterEpstatusFieldEpin1EnumDatadone RegisterEpstatusFieldEpin1EnumType = true

	RegisterEpstatusFieldEpin1Shift = 1
	RegisterEpstatusFieldEpin1Mask  = 0x2
)

// GetEpin1 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) GetEpin1() RegisterEpstatusFieldEpin1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusFieldEpin1Mask) != 0
}

// SetEpin1 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) SetEpin1(value RegisterEpstatusFieldEpin1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusFieldEpin1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusFieldEpin1Mask)
	}
}

type RegisterEpstatusFieldEpin2EnumType bool

const (
	// RegisterEpstatusFieldEpin2EnumNodata EasyDMA registers have not been captured for this endpoint
	RegisterEpstatusFieldEpin2EnumNodata RegisterEpstatusFieldEpin2EnumType = false

	// RegisterEpstatusFieldEpin2EnumDatadone EasyDMA registers have been captured for this endpoint
	RegisterEpstatusFieldEpin2EnumDatadone RegisterEpstatusFieldEpin2EnumType = true

	RegisterEpstatusFieldEpin2Shift = 2
	RegisterEpstatusFieldEpin2Mask  = 0x4
)

// GetEpin2 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) GetEpin2() RegisterEpstatusFieldEpin2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusFieldEpin2Mask) != 0
}

// SetEpin2 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) SetEpin2(value RegisterEpstatusFieldEpin2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusFieldEpin2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusFieldEpin2Mask)
	}
}

type RegisterEpstatusFieldEpin3EnumType bool

const (
	// RegisterEpstatusFieldEpin3EnumNodata EasyDMA registers have not been captured for this endpoint
	RegisterEpstatusFieldEpin3EnumNodata RegisterEpstatusFieldEpin3EnumType = false

	// RegisterEpstatusFieldEpin3EnumDatadone EasyDMA registers have been captured for this endpoint
	RegisterEpstatusFieldEpin3EnumDatadone RegisterEpstatusFieldEpin3EnumType = true

	RegisterEpstatusFieldEpin3Shift = 3
	RegisterEpstatusFieldEpin3Mask  = 0x8
)

// GetEpin3 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) GetEpin3() RegisterEpstatusFieldEpin3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusFieldEpin3Mask) != 0
}

// SetEpin3 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) SetEpin3(value RegisterEpstatusFieldEpin3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusFieldEpin3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusFieldEpin3Mask)
	}
}

type RegisterEpstatusFieldEpin4EnumType bool

const (
	// RegisterEpstatusFieldEpin4EnumNodata EasyDMA registers have not been captured for this endpoint
	RegisterEpstatusFieldEpin4EnumNodata RegisterEpstatusFieldEpin4EnumType = false

	// RegisterEpstatusFieldEpin4EnumDatadone EasyDMA registers have been captured for this endpoint
	RegisterEpstatusFieldEpin4EnumDatadone RegisterEpstatusFieldEpin4EnumType = true

	RegisterEpstatusFieldEpin4Shift = 4
	RegisterEpstatusFieldEpin4Mask  = 0x10
)

// GetEpin4 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) GetEpin4() RegisterEpstatusFieldEpin4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusFieldEpin4Mask) != 0
}

// SetEpin4 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) SetEpin4(value RegisterEpstatusFieldEpin4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusFieldEpin4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusFieldEpin4Mask)
	}
}

type RegisterEpstatusFieldEpin5EnumType bool

const (
	// RegisterEpstatusFieldEpin5EnumNodata EasyDMA registers have not been captured for this endpoint
	RegisterEpstatusFieldEpin5EnumNodata RegisterEpstatusFieldEpin5EnumType = false

	// RegisterEpstatusFieldEpin5EnumDatadone EasyDMA registers have been captured for this endpoint
	RegisterEpstatusFieldEpin5EnumDatadone RegisterEpstatusFieldEpin5EnumType = true

	RegisterEpstatusFieldEpin5Shift = 5
	RegisterEpstatusFieldEpin5Mask  = 0x20
)

// GetEpin5 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) GetEpin5() RegisterEpstatusFieldEpin5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusFieldEpin5Mask) != 0
}

// SetEpin5 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) SetEpin5(value RegisterEpstatusFieldEpin5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusFieldEpin5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusFieldEpin5Mask)
	}
}

type RegisterEpstatusFieldEpin6EnumType bool

const (
	// RegisterEpstatusFieldEpin6EnumNodata EasyDMA registers have not been captured for this endpoint
	RegisterEpstatusFieldEpin6EnumNodata RegisterEpstatusFieldEpin6EnumType = false

	// RegisterEpstatusFieldEpin6EnumDatadone EasyDMA registers have been captured for this endpoint
	RegisterEpstatusFieldEpin6EnumDatadone RegisterEpstatusFieldEpin6EnumType = true

	RegisterEpstatusFieldEpin6Shift = 6
	RegisterEpstatusFieldEpin6Mask  = 0x40
)

// GetEpin6 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) GetEpin6() RegisterEpstatusFieldEpin6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusFieldEpin6Mask) != 0
}

// SetEpin6 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) SetEpin6(value RegisterEpstatusFieldEpin6EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusFieldEpin6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusFieldEpin6Mask)
	}
}

type RegisterEpstatusFieldEpin7EnumType bool

const (
	// RegisterEpstatusFieldEpin7EnumNodata EasyDMA registers have not been captured for this endpoint
	RegisterEpstatusFieldEpin7EnumNodata RegisterEpstatusFieldEpin7EnumType = false

	// RegisterEpstatusFieldEpin7EnumDatadone EasyDMA registers have been captured for this endpoint
	RegisterEpstatusFieldEpin7EnumDatadone RegisterEpstatusFieldEpin7EnumType = true

	RegisterEpstatusFieldEpin7Shift = 7
	RegisterEpstatusFieldEpin7Mask  = 0x80
)

// GetEpin7 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) GetEpin7() RegisterEpstatusFieldEpin7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusFieldEpin7Mask) != 0
}

// SetEpin7 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) SetEpin7(value RegisterEpstatusFieldEpin7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusFieldEpin7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusFieldEpin7Mask)
	}
}

type RegisterEpstatusFieldEpin8EnumType bool

const (
	// RegisterEpstatusFieldEpin8EnumNodata EasyDMA registers have not been captured for this endpoint
	RegisterEpstatusFieldEpin8EnumNodata RegisterEpstatusFieldEpin8EnumType = false

	// RegisterEpstatusFieldEpin8EnumDatadone EasyDMA registers have been captured for this endpoint
	RegisterEpstatusFieldEpin8EnumDatadone RegisterEpstatusFieldEpin8EnumType = true

	RegisterEpstatusFieldEpin8Shift = 8
	RegisterEpstatusFieldEpin8Mask  = 0x100
)

// GetEpin8 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) GetEpin8() RegisterEpstatusFieldEpin8EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusFieldEpin8Mask) != 0
}

// SetEpin8 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) SetEpin8(value RegisterEpstatusFieldEpin8EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusFieldEpin8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusFieldEpin8Mask)
	}
}

type RegisterEpstatusFieldEpout0EnumType bool

const (
	// RegisterEpstatusFieldEpout0EnumNodata EasyDMA registers have not been captured for this endpoint
	RegisterEpstatusFieldEpout0EnumNodata RegisterEpstatusFieldEpout0EnumType = false

	// RegisterEpstatusFieldEpout0EnumDatadone EasyDMA registers have been captured for this endpoint
	RegisterEpstatusFieldEpout0EnumDatadone RegisterEpstatusFieldEpout0EnumType = true

	RegisterEpstatusFieldEpout0Shift = 16
	RegisterEpstatusFieldEpout0Mask  = 0x10000
)

// GetEpout0 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) GetEpout0() RegisterEpstatusFieldEpout0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusFieldEpout0Mask) != 0
}

// SetEpout0 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) SetEpout0(value RegisterEpstatusFieldEpout0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusFieldEpout0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusFieldEpout0Mask)
	}
}

type RegisterEpstatusFieldEpout1EnumType bool

const (
	// RegisterEpstatusFieldEpout1EnumNodata EasyDMA registers have not been captured for this endpoint
	RegisterEpstatusFieldEpout1EnumNodata RegisterEpstatusFieldEpout1EnumType = false

	// RegisterEpstatusFieldEpout1EnumDatadone EasyDMA registers have been captured for this endpoint
	RegisterEpstatusFieldEpout1EnumDatadone RegisterEpstatusFieldEpout1EnumType = true

	RegisterEpstatusFieldEpout1Shift = 17
	RegisterEpstatusFieldEpout1Mask  = 0x20000
)

// GetEpout1 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) GetEpout1() RegisterEpstatusFieldEpout1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusFieldEpout1Mask) != 0
}

// SetEpout1 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) SetEpout1(value RegisterEpstatusFieldEpout1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusFieldEpout1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusFieldEpout1Mask)
	}
}

type RegisterEpstatusFieldEpout2EnumType bool

const (
	// RegisterEpstatusFieldEpout2EnumNodata EasyDMA registers have not been captured for this endpoint
	RegisterEpstatusFieldEpout2EnumNodata RegisterEpstatusFieldEpout2EnumType = false

	// RegisterEpstatusFieldEpout2EnumDatadone EasyDMA registers have been captured for this endpoint
	RegisterEpstatusFieldEpout2EnumDatadone RegisterEpstatusFieldEpout2EnumType = true

	RegisterEpstatusFieldEpout2Shift = 18
	RegisterEpstatusFieldEpout2Mask  = 0x40000
)

// GetEpout2 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) GetEpout2() RegisterEpstatusFieldEpout2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusFieldEpout2Mask) != 0
}

// SetEpout2 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) SetEpout2(value RegisterEpstatusFieldEpout2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusFieldEpout2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusFieldEpout2Mask)
	}
}

type RegisterEpstatusFieldEpout3EnumType bool

const (
	// RegisterEpstatusFieldEpout3EnumNodata EasyDMA registers have not been captured for this endpoint
	RegisterEpstatusFieldEpout3EnumNodata RegisterEpstatusFieldEpout3EnumType = false

	// RegisterEpstatusFieldEpout3EnumDatadone EasyDMA registers have been captured for this endpoint
	RegisterEpstatusFieldEpout3EnumDatadone RegisterEpstatusFieldEpout3EnumType = true

	RegisterEpstatusFieldEpout3Shift = 19
	RegisterEpstatusFieldEpout3Mask  = 0x80000
)

// GetEpout3 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) GetEpout3() RegisterEpstatusFieldEpout3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusFieldEpout3Mask) != 0
}

// SetEpout3 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) SetEpout3(value RegisterEpstatusFieldEpout3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusFieldEpout3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusFieldEpout3Mask)
	}
}

type RegisterEpstatusFieldEpout4EnumType bool

const (
	// RegisterEpstatusFieldEpout4EnumNodata EasyDMA registers have not been captured for this endpoint
	RegisterEpstatusFieldEpout4EnumNodata RegisterEpstatusFieldEpout4EnumType = false

	// RegisterEpstatusFieldEpout4EnumDatadone EasyDMA registers have been captured for this endpoint
	RegisterEpstatusFieldEpout4EnumDatadone RegisterEpstatusFieldEpout4EnumType = true

	RegisterEpstatusFieldEpout4Shift = 20
	RegisterEpstatusFieldEpout4Mask  = 0x100000
)

// GetEpout4 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) GetEpout4() RegisterEpstatusFieldEpout4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusFieldEpout4Mask) != 0
}

// SetEpout4 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) SetEpout4(value RegisterEpstatusFieldEpout4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusFieldEpout4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusFieldEpout4Mask)
	}
}

type RegisterEpstatusFieldEpout5EnumType bool

const (
	// RegisterEpstatusFieldEpout5EnumNodata EasyDMA registers have not been captured for this endpoint
	RegisterEpstatusFieldEpout5EnumNodata RegisterEpstatusFieldEpout5EnumType = false

	// RegisterEpstatusFieldEpout5EnumDatadone EasyDMA registers have been captured for this endpoint
	RegisterEpstatusFieldEpout5EnumDatadone RegisterEpstatusFieldEpout5EnumType = true

	RegisterEpstatusFieldEpout5Shift = 21
	RegisterEpstatusFieldEpout5Mask  = 0x200000
)

// GetEpout5 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) GetEpout5() RegisterEpstatusFieldEpout5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusFieldEpout5Mask) != 0
}

// SetEpout5 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) SetEpout5(value RegisterEpstatusFieldEpout5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusFieldEpout5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusFieldEpout5Mask)
	}
}

type RegisterEpstatusFieldEpout6EnumType bool

const (
	// RegisterEpstatusFieldEpout6EnumNodata EasyDMA registers have not been captured for this endpoint
	RegisterEpstatusFieldEpout6EnumNodata RegisterEpstatusFieldEpout6EnumType = false

	// RegisterEpstatusFieldEpout6EnumDatadone EasyDMA registers have been captured for this endpoint
	RegisterEpstatusFieldEpout6EnumDatadone RegisterEpstatusFieldEpout6EnumType = true

	RegisterEpstatusFieldEpout6Shift = 22
	RegisterEpstatusFieldEpout6Mask  = 0x400000
)

// GetEpout6 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) GetEpout6() RegisterEpstatusFieldEpout6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusFieldEpout6Mask) != 0
}

// SetEpout6 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) SetEpout6(value RegisterEpstatusFieldEpout6EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusFieldEpout6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusFieldEpout6Mask)
	}
}

type RegisterEpstatusFieldEpout7EnumType bool

const (
	// RegisterEpstatusFieldEpout7EnumNodata EasyDMA registers have not been captured for this endpoint
	RegisterEpstatusFieldEpout7EnumNodata RegisterEpstatusFieldEpout7EnumType = false

	// RegisterEpstatusFieldEpout7EnumDatadone EasyDMA registers have been captured for this endpoint
	RegisterEpstatusFieldEpout7EnumDatadone RegisterEpstatusFieldEpout7EnumType = true

	RegisterEpstatusFieldEpout7Shift = 23
	RegisterEpstatusFieldEpout7Mask  = 0x800000
)

// GetEpout7 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) GetEpout7() RegisterEpstatusFieldEpout7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusFieldEpout7Mask) != 0
}

// SetEpout7 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) SetEpout7(value RegisterEpstatusFieldEpout7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusFieldEpout7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusFieldEpout7Mask)
	}
}

type RegisterEpstatusFieldEpout8EnumType bool

const (
	// RegisterEpstatusFieldEpout8EnumNodata EasyDMA registers have not been captured for this endpoint
	RegisterEpstatusFieldEpout8EnumNodata RegisterEpstatusFieldEpout8EnumType = false

	// RegisterEpstatusFieldEpout8EnumDatadone EasyDMA registers have been captured for this endpoint
	RegisterEpstatusFieldEpout8EnumDatadone RegisterEpstatusFieldEpout8EnumType = true

	RegisterEpstatusFieldEpout8Shift = 24
	RegisterEpstatusFieldEpout8Mask  = 0x1000000
)

// GetEpout8 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) GetEpout8() RegisterEpstatusFieldEpout8EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpstatusFieldEpout8Mask) != 0
}

// SetEpout8 Captured state of endpoint's EasyDMA registers. Write '1' to clear.
func (r *RegisterEpstatusType) SetEpout8(value RegisterEpstatusFieldEpout8EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstatusFieldEpout8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstatusFieldEpout8Mask)
	}
}

// RegisterEpdatastatusType Provides information on which endpoint(s) an acknowledged data transfer has occurred (EPDATA event)
type RegisterEpdatastatusType uint32

func (r *RegisterEpdatastatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEpdatastatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEpdatastatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEpdatastatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEpdatastatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEpdatastatusFieldEpin1EnumType bool

const (
	// RegisterEpdatastatusFieldEpin1EnumNotdone No acknowledged data transfer on this endpoint
	RegisterEpdatastatusFieldEpin1EnumNotdone RegisterEpdatastatusFieldEpin1EnumType = false

	// RegisterEpdatastatusFieldEpin1EnumDatadone Acknowledged data transfer on this endpoint has occurred
	RegisterEpdatastatusFieldEpin1EnumDatadone RegisterEpdatastatusFieldEpin1EnumType = true

	RegisterEpdatastatusFieldEpin1Shift = 1
	RegisterEpdatastatusFieldEpin1Mask  = 0x2
)

// GetEpin1 Acknowledged data transfer on this IN endpoint. Write '1' to clear.
func (r *RegisterEpdatastatusType) GetEpin1() RegisterEpdatastatusFieldEpin1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpdatastatusFieldEpin1Mask) != 0
}

// SetEpin1 Acknowledged data transfer on this IN endpoint. Write '1' to clear.
func (r *RegisterEpdatastatusType) SetEpin1(value RegisterEpdatastatusFieldEpin1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpdatastatusFieldEpin1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpdatastatusFieldEpin1Mask)
	}
}

type RegisterEpdatastatusFieldEpin2EnumType bool

const (
	// RegisterEpdatastatusFieldEpin2EnumNotdone No acknowledged data transfer on this endpoint
	RegisterEpdatastatusFieldEpin2EnumNotdone RegisterEpdatastatusFieldEpin2EnumType = false

	// RegisterEpdatastatusFieldEpin2EnumDatadone Acknowledged data transfer on this endpoint has occurred
	RegisterEpdatastatusFieldEpin2EnumDatadone RegisterEpdatastatusFieldEpin2EnumType = true

	RegisterEpdatastatusFieldEpin2Shift = 2
	RegisterEpdatastatusFieldEpin2Mask  = 0x4
)

// GetEpin2 Acknowledged data transfer on this IN endpoint. Write '1' to clear.
func (r *RegisterEpdatastatusType) GetEpin2() RegisterEpdatastatusFieldEpin2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpdatastatusFieldEpin2Mask) != 0
}

// SetEpin2 Acknowledged data transfer on this IN endpoint. Write '1' to clear.
func (r *RegisterEpdatastatusType) SetEpin2(value RegisterEpdatastatusFieldEpin2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpdatastatusFieldEpin2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpdatastatusFieldEpin2Mask)
	}
}

type RegisterEpdatastatusFieldEpin3EnumType bool

const (
	// RegisterEpdatastatusFieldEpin3EnumNotdone No acknowledged data transfer on this endpoint
	RegisterEpdatastatusFieldEpin3EnumNotdone RegisterEpdatastatusFieldEpin3EnumType = false

	// RegisterEpdatastatusFieldEpin3EnumDatadone Acknowledged data transfer on this endpoint has occurred
	RegisterEpdatastatusFieldEpin3EnumDatadone RegisterEpdatastatusFieldEpin3EnumType = true

	RegisterEpdatastatusFieldEpin3Shift = 3
	RegisterEpdatastatusFieldEpin3Mask  = 0x8
)

// GetEpin3 Acknowledged data transfer on this IN endpoint. Write '1' to clear.
func (r *RegisterEpdatastatusType) GetEpin3() RegisterEpdatastatusFieldEpin3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpdatastatusFieldEpin3Mask) != 0
}

// SetEpin3 Acknowledged data transfer on this IN endpoint. Write '1' to clear.
func (r *RegisterEpdatastatusType) SetEpin3(value RegisterEpdatastatusFieldEpin3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpdatastatusFieldEpin3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpdatastatusFieldEpin3Mask)
	}
}

type RegisterEpdatastatusFieldEpin4EnumType bool

const (
	// RegisterEpdatastatusFieldEpin4EnumNotdone No acknowledged data transfer on this endpoint
	RegisterEpdatastatusFieldEpin4EnumNotdone RegisterEpdatastatusFieldEpin4EnumType = false

	// RegisterEpdatastatusFieldEpin4EnumDatadone Acknowledged data transfer on this endpoint has occurred
	RegisterEpdatastatusFieldEpin4EnumDatadone RegisterEpdatastatusFieldEpin4EnumType = true

	RegisterEpdatastatusFieldEpin4Shift = 4
	RegisterEpdatastatusFieldEpin4Mask  = 0x10
)

// GetEpin4 Acknowledged data transfer on this IN endpoint. Write '1' to clear.
func (r *RegisterEpdatastatusType) GetEpin4() RegisterEpdatastatusFieldEpin4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpdatastatusFieldEpin4Mask) != 0
}

// SetEpin4 Acknowledged data transfer on this IN endpoint. Write '1' to clear.
func (r *RegisterEpdatastatusType) SetEpin4(value RegisterEpdatastatusFieldEpin4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpdatastatusFieldEpin4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpdatastatusFieldEpin4Mask)
	}
}

type RegisterEpdatastatusFieldEpin5EnumType bool

const (
	// RegisterEpdatastatusFieldEpin5EnumNotdone No acknowledged data transfer on this endpoint
	RegisterEpdatastatusFieldEpin5EnumNotdone RegisterEpdatastatusFieldEpin5EnumType = false

	// RegisterEpdatastatusFieldEpin5EnumDatadone Acknowledged data transfer on this endpoint has occurred
	RegisterEpdatastatusFieldEpin5EnumDatadone RegisterEpdatastatusFieldEpin5EnumType = true

	RegisterEpdatastatusFieldEpin5Shift = 5
	RegisterEpdatastatusFieldEpin5Mask  = 0x20
)

// GetEpin5 Acknowledged data transfer on this IN endpoint. Write '1' to clear.
func (r *RegisterEpdatastatusType) GetEpin5() RegisterEpdatastatusFieldEpin5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpdatastatusFieldEpin5Mask) != 0
}

// SetEpin5 Acknowledged data transfer on this IN endpoint. Write '1' to clear.
func (r *RegisterEpdatastatusType) SetEpin5(value RegisterEpdatastatusFieldEpin5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpdatastatusFieldEpin5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpdatastatusFieldEpin5Mask)
	}
}

type RegisterEpdatastatusFieldEpin6EnumType bool

const (
	// RegisterEpdatastatusFieldEpin6EnumNotdone No acknowledged data transfer on this endpoint
	RegisterEpdatastatusFieldEpin6EnumNotdone RegisterEpdatastatusFieldEpin6EnumType = false

	// RegisterEpdatastatusFieldEpin6EnumDatadone Acknowledged data transfer on this endpoint has occurred
	RegisterEpdatastatusFieldEpin6EnumDatadone RegisterEpdatastatusFieldEpin6EnumType = true

	RegisterEpdatastatusFieldEpin6Shift = 6
	RegisterEpdatastatusFieldEpin6Mask  = 0x40
)

// GetEpin6 Acknowledged data transfer on this IN endpoint. Write '1' to clear.
func (r *RegisterEpdatastatusType) GetEpin6() RegisterEpdatastatusFieldEpin6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpdatastatusFieldEpin6Mask) != 0
}

// SetEpin6 Acknowledged data transfer on this IN endpoint. Write '1' to clear.
func (r *RegisterEpdatastatusType) SetEpin6(value RegisterEpdatastatusFieldEpin6EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpdatastatusFieldEpin6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpdatastatusFieldEpin6Mask)
	}
}

type RegisterEpdatastatusFieldEpin7EnumType bool

const (
	// RegisterEpdatastatusFieldEpin7EnumNotdone No acknowledged data transfer on this endpoint
	RegisterEpdatastatusFieldEpin7EnumNotdone RegisterEpdatastatusFieldEpin7EnumType = false

	// RegisterEpdatastatusFieldEpin7EnumDatadone Acknowledged data transfer on this endpoint has occurred
	RegisterEpdatastatusFieldEpin7EnumDatadone RegisterEpdatastatusFieldEpin7EnumType = true

	RegisterEpdatastatusFieldEpin7Shift = 7
	RegisterEpdatastatusFieldEpin7Mask  = 0x80
)

// GetEpin7 Acknowledged data transfer on this IN endpoint. Write '1' to clear.
func (r *RegisterEpdatastatusType) GetEpin7() RegisterEpdatastatusFieldEpin7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpdatastatusFieldEpin7Mask) != 0
}

// SetEpin7 Acknowledged data transfer on this IN endpoint. Write '1' to clear.
func (r *RegisterEpdatastatusType) SetEpin7(value RegisterEpdatastatusFieldEpin7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpdatastatusFieldEpin7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpdatastatusFieldEpin7Mask)
	}
}

type RegisterEpdatastatusFieldEpout1EnumType bool

const (
	// RegisterEpdatastatusFieldEpout1EnumNotstarted No acknowledged data transfer on this endpoint
	RegisterEpdatastatusFieldEpout1EnumNotstarted RegisterEpdatastatusFieldEpout1EnumType = false

	// RegisterEpdatastatusFieldEpout1EnumStarted Acknowledged data transfer on this endpoint has occurred
	RegisterEpdatastatusFieldEpout1EnumStarted RegisterEpdatastatusFieldEpout1EnumType = true

	RegisterEpdatastatusFieldEpout1Shift = 17
	RegisterEpdatastatusFieldEpout1Mask  = 0x20000
)

// GetEpout1 Acknowledged data transfer on this OUT endpoint. Write '1' to clear.
func (r *RegisterEpdatastatusType) GetEpout1() RegisterEpdatastatusFieldEpout1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpdatastatusFieldEpout1Mask) != 0
}

// SetEpout1 Acknowledged data transfer on this OUT endpoint. Write '1' to clear.
func (r *RegisterEpdatastatusType) SetEpout1(value RegisterEpdatastatusFieldEpout1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpdatastatusFieldEpout1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpdatastatusFieldEpout1Mask)
	}
}

type RegisterEpdatastatusFieldEpout2EnumType bool

const (
	// RegisterEpdatastatusFieldEpout2EnumNotstarted No acknowledged data transfer on this endpoint
	RegisterEpdatastatusFieldEpout2EnumNotstarted RegisterEpdatastatusFieldEpout2EnumType = false

	// RegisterEpdatastatusFieldEpout2EnumStarted Acknowledged data transfer on this endpoint has occurred
	RegisterEpdatastatusFieldEpout2EnumStarted RegisterEpdatastatusFieldEpout2EnumType = true

	RegisterEpdatastatusFieldEpout2Shift = 18
	RegisterEpdatastatusFieldEpout2Mask  = 0x40000
)

// GetEpout2 Acknowledged data transfer on this OUT endpoint. Write '1' to clear.
func (r *RegisterEpdatastatusType) GetEpout2() RegisterEpdatastatusFieldEpout2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpdatastatusFieldEpout2Mask) != 0
}

// SetEpout2 Acknowledged data transfer on this OUT endpoint. Write '1' to clear.
func (r *RegisterEpdatastatusType) SetEpout2(value RegisterEpdatastatusFieldEpout2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpdatastatusFieldEpout2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpdatastatusFieldEpout2Mask)
	}
}

type RegisterEpdatastatusFieldEpout3EnumType bool

const (
	// RegisterEpdatastatusFieldEpout3EnumNotstarted No acknowledged data transfer on this endpoint
	RegisterEpdatastatusFieldEpout3EnumNotstarted RegisterEpdatastatusFieldEpout3EnumType = false

	// RegisterEpdatastatusFieldEpout3EnumStarted Acknowledged data transfer on this endpoint has occurred
	RegisterEpdatastatusFieldEpout3EnumStarted RegisterEpdatastatusFieldEpout3EnumType = true

	RegisterEpdatastatusFieldEpout3Shift = 19
	RegisterEpdatastatusFieldEpout3Mask  = 0x80000
)

// GetEpout3 Acknowledged data transfer on this OUT endpoint. Write '1' to clear.
func (r *RegisterEpdatastatusType) GetEpout3() RegisterEpdatastatusFieldEpout3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpdatastatusFieldEpout3Mask) != 0
}

// SetEpout3 Acknowledged data transfer on this OUT endpoint. Write '1' to clear.
func (r *RegisterEpdatastatusType) SetEpout3(value RegisterEpdatastatusFieldEpout3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpdatastatusFieldEpout3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpdatastatusFieldEpout3Mask)
	}
}

type RegisterEpdatastatusFieldEpout4EnumType bool

const (
	// RegisterEpdatastatusFieldEpout4EnumNotstarted No acknowledged data transfer on this endpoint
	RegisterEpdatastatusFieldEpout4EnumNotstarted RegisterEpdatastatusFieldEpout4EnumType = false

	// RegisterEpdatastatusFieldEpout4EnumStarted Acknowledged data transfer on this endpoint has occurred
	RegisterEpdatastatusFieldEpout4EnumStarted RegisterEpdatastatusFieldEpout4EnumType = true

	RegisterEpdatastatusFieldEpout4Shift = 20
	RegisterEpdatastatusFieldEpout4Mask  = 0x100000
)

// GetEpout4 Acknowledged data transfer on this OUT endpoint. Write '1' to clear.
func (r *RegisterEpdatastatusType) GetEpout4() RegisterEpdatastatusFieldEpout4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpdatastatusFieldEpout4Mask) != 0
}

// SetEpout4 Acknowledged data transfer on this OUT endpoint. Write '1' to clear.
func (r *RegisterEpdatastatusType) SetEpout4(value RegisterEpdatastatusFieldEpout4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpdatastatusFieldEpout4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpdatastatusFieldEpout4Mask)
	}
}

type RegisterEpdatastatusFieldEpout5EnumType bool

const (
	// RegisterEpdatastatusFieldEpout5EnumNotstarted No acknowledged data transfer on this endpoint
	RegisterEpdatastatusFieldEpout5EnumNotstarted RegisterEpdatastatusFieldEpout5EnumType = false

	// RegisterEpdatastatusFieldEpout5EnumStarted Acknowledged data transfer on this endpoint has occurred
	RegisterEpdatastatusFieldEpout5EnumStarted RegisterEpdatastatusFieldEpout5EnumType = true

	RegisterEpdatastatusFieldEpout5Shift = 21
	RegisterEpdatastatusFieldEpout5Mask  = 0x200000
)

// GetEpout5 Acknowledged data transfer on this OUT endpoint. Write '1' to clear.
func (r *RegisterEpdatastatusType) GetEpout5() RegisterEpdatastatusFieldEpout5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpdatastatusFieldEpout5Mask) != 0
}

// SetEpout5 Acknowledged data transfer on this OUT endpoint. Write '1' to clear.
func (r *RegisterEpdatastatusType) SetEpout5(value RegisterEpdatastatusFieldEpout5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpdatastatusFieldEpout5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpdatastatusFieldEpout5Mask)
	}
}

type RegisterEpdatastatusFieldEpout6EnumType bool

const (
	// RegisterEpdatastatusFieldEpout6EnumNotstarted No acknowledged data transfer on this endpoint
	RegisterEpdatastatusFieldEpout6EnumNotstarted RegisterEpdatastatusFieldEpout6EnumType = false

	// RegisterEpdatastatusFieldEpout6EnumStarted Acknowledged data transfer on this endpoint has occurred
	RegisterEpdatastatusFieldEpout6EnumStarted RegisterEpdatastatusFieldEpout6EnumType = true

	RegisterEpdatastatusFieldEpout6Shift = 22
	RegisterEpdatastatusFieldEpout6Mask  = 0x400000
)

// GetEpout6 Acknowledged data transfer on this OUT endpoint. Write '1' to clear.
func (r *RegisterEpdatastatusType) GetEpout6() RegisterEpdatastatusFieldEpout6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpdatastatusFieldEpout6Mask) != 0
}

// SetEpout6 Acknowledged data transfer on this OUT endpoint. Write '1' to clear.
func (r *RegisterEpdatastatusType) SetEpout6(value RegisterEpdatastatusFieldEpout6EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpdatastatusFieldEpout6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpdatastatusFieldEpout6Mask)
	}
}

type RegisterEpdatastatusFieldEpout7EnumType bool

const (
	// RegisterEpdatastatusFieldEpout7EnumNotstarted No acknowledged data transfer on this endpoint
	RegisterEpdatastatusFieldEpout7EnumNotstarted RegisterEpdatastatusFieldEpout7EnumType = false

	// RegisterEpdatastatusFieldEpout7EnumStarted Acknowledged data transfer on this endpoint has occurred
	RegisterEpdatastatusFieldEpout7EnumStarted RegisterEpdatastatusFieldEpout7EnumType = true

	RegisterEpdatastatusFieldEpout7Shift = 23
	RegisterEpdatastatusFieldEpout7Mask  = 0x800000
)

// GetEpout7 Acknowledged data transfer on this OUT endpoint. Write '1' to clear.
func (r *RegisterEpdatastatusType) GetEpout7() RegisterEpdatastatusFieldEpout7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpdatastatusFieldEpout7Mask) != 0
}

// SetEpout7 Acknowledged data transfer on this OUT endpoint. Write '1' to clear.
func (r *RegisterEpdatastatusType) SetEpout7(value RegisterEpdatastatusFieldEpout7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpdatastatusFieldEpout7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpdatastatusFieldEpout7Mask)
	}
}

// RegisterUsbaddrType Device USB address
type RegisterUsbaddrType uint32

func (r *RegisterUsbaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsbaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsbaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsbaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsbaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsbaddrFieldAddrShift = 0
	RegisterUsbaddrFieldAddrMask  = 0x7f
)

// GetAddr Device USB address
func (r *RegisterUsbaddrType) GetAddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUsbaddrFieldAddrMask) >> RegisterUsbaddrFieldAddrShift)
}

// RegisterBmrequesttypeType SETUP data, byte 0, bmRequestType
type RegisterBmrequesttypeType uint32

func (r *RegisterBmrequesttypeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBmrequesttypeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBmrequesttypeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBmrequesttypeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBmrequesttypeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterBmrequesttypeFieldRecipientEnumType uint8

const (
	// RegisterBmrequesttypeFieldRecipientEnumDevice Device
	RegisterBmrequesttypeFieldRecipientEnumDevice RegisterBmrequesttypeFieldRecipientEnumType = 0x0

	// RegisterBmrequesttypeFieldRecipientEnumInterface Interface
	RegisterBmrequesttypeFieldRecipientEnumInterface RegisterBmrequesttypeFieldRecipientEnumType = 0x1

	// RegisterBmrequesttypeFieldRecipientEnumEndpoint Endpoint
	RegisterBmrequesttypeFieldRecipientEnumEndpoint RegisterBmrequesttypeFieldRecipientEnumType = 0x2

	// RegisterBmrequesttypeFieldRecipientEnumOther Other
	RegisterBmrequesttypeFieldRecipientEnumOther RegisterBmrequesttypeFieldRecipientEnumType = 0x3

	RegisterBmrequesttypeFieldRecipientShift = 0
	RegisterBmrequesttypeFieldRecipientMask  = 0x1f
)

// GetRecipient Data transfer type
func (r *RegisterBmrequesttypeType) GetRecipient() RegisterBmrequesttypeFieldRecipientEnumType {
	return RegisterBmrequesttypeFieldRecipientEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterBmrequesttypeFieldRecipientMask) >> RegisterBmrequesttypeFieldRecipientShift)
}

type RegisterBmrequesttypeFieldTypeEnumType uint8

const (
	// RegisterBmrequesttypeFieldTypeEnumStandard Standard
	RegisterBmrequesttypeFieldTypeEnumStandard RegisterBmrequesttypeFieldTypeEnumType = 0x0

	// RegisterBmrequesttypeFieldTypeEnumClass Class
	RegisterBmrequesttypeFieldTypeEnumClass RegisterBmrequesttypeFieldTypeEnumType = 0x1

	// RegisterBmrequesttypeFieldTypeEnumVendor Vendor
	RegisterBmrequesttypeFieldTypeEnumVendor RegisterBmrequesttypeFieldTypeEnumType = 0x2

	RegisterBmrequesttypeFieldTypeShift = 5
	RegisterBmrequesttypeFieldTypeMask  = 0x60
)

// GetType Data transfer type
func (r *RegisterBmrequesttypeType) GetType() RegisterBmrequesttypeFieldTypeEnumType {
	return RegisterBmrequesttypeFieldTypeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterBmrequesttypeFieldTypeMask) >> RegisterBmrequesttypeFieldTypeShift)
}

type RegisterBmrequesttypeFieldDirectionEnumType bool

const (
	// RegisterBmrequesttypeFieldDirectionEnumHosttodevice Host-to-device
	RegisterBmrequesttypeFieldDirectionEnumHosttodevice RegisterBmrequesttypeFieldDirectionEnumType = false

	// RegisterBmrequesttypeFieldDirectionEnumDevicetohost Device-to-host
	RegisterBmrequesttypeFieldDirectionEnumDevicetohost RegisterBmrequesttypeFieldDirectionEnumType = true

	RegisterBmrequesttypeFieldDirectionShift = 7
	RegisterBmrequesttypeFieldDirectionMask  = 0x80
)

// GetDirection Data transfer direction
func (r *RegisterBmrequesttypeType) GetDirection() RegisterBmrequesttypeFieldDirectionEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBmrequesttypeFieldDirectionMask) != 0
}

// RegisterBrequestType SETUP data, byte 1, bRequest
type RegisterBrequestType uint32

func (r *RegisterBrequestType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBrequestType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBrequestType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBrequestType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBrequestType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterBrequestFieldBrequestEnumType uint8

const (
	// RegisterBrequestFieldBrequestEnumStd_get_status Standard request GET_STATUS
	RegisterBrequestFieldBrequestEnumStd_get_status RegisterBrequestFieldBrequestEnumType = 0x0

	// RegisterBrequestFieldBrequestEnumStd_clear_feature Standard request CLEAR_FEATURE
	RegisterBrequestFieldBrequestEnumStd_clear_feature RegisterBrequestFieldBrequestEnumType = 0x1

	// RegisterBrequestFieldBrequestEnumStd_set_feature Standard request SET_FEATURE
	RegisterBrequestFieldBrequestEnumStd_set_feature RegisterBrequestFieldBrequestEnumType = 0x3

	// RegisterBrequestFieldBrequestEnumStd_set_address Standard request SET_ADDRESS
	RegisterBrequestFieldBrequestEnumStd_set_address RegisterBrequestFieldBrequestEnumType = 0x5

	// RegisterBrequestFieldBrequestEnumStd_get_descriptor Standard request GET_DESCRIPTOR
	RegisterBrequestFieldBrequestEnumStd_get_descriptor RegisterBrequestFieldBrequestEnumType = 0x6

	// RegisterBrequestFieldBrequestEnumStd_set_descriptor Standard request SET_DESCRIPTOR
	RegisterBrequestFieldBrequestEnumStd_set_descriptor RegisterBrequestFieldBrequestEnumType = 0x7

	// RegisterBrequestFieldBrequestEnumStd_get_configuration Standard request GET_CONFIGURATION
	RegisterBrequestFieldBrequestEnumStd_get_configuration RegisterBrequestFieldBrequestEnumType = 0x8

	// RegisterBrequestFieldBrequestEnumStd_set_configuration Standard request SET_CONFIGURATION
	RegisterBrequestFieldBrequestEnumStd_set_configuration RegisterBrequestFieldBrequestEnumType = 0x9

	// RegisterBrequestFieldBrequestEnumStd_get_interface Standard request GET_INTERFACE
	RegisterBrequestFieldBrequestEnumStd_get_interface RegisterBrequestFieldBrequestEnumType = 0xa

	// RegisterBrequestFieldBrequestEnumStd_set_interface Standard request SET_INTERFACE
	RegisterBrequestFieldBrequestEnumStd_set_interface RegisterBrequestFieldBrequestEnumType = 0xb

	// RegisterBrequestFieldBrequestEnumStd_synch_frame Standard request SYNCH_FRAME
	RegisterBrequestFieldBrequestEnumStd_synch_frame RegisterBrequestFieldBrequestEnumType = 0xc

	RegisterBrequestFieldBrequestShift = 0
	RegisterBrequestFieldBrequestMask  = 0xff
)

// GetBrequest SETUP data, byte 1, bRequest. Values provided for standard requests only, user must implement class and vendor values.
func (r *RegisterBrequestType) GetBrequest() RegisterBrequestFieldBrequestEnumType {
	return RegisterBrequestFieldBrequestEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterBrequestFieldBrequestMask) >> RegisterBrequestFieldBrequestShift)
}

// RegisterWvaluelType SETUP data, byte 2, LSB of wValue
type RegisterWvaluelType uint32

func (r *RegisterWvaluelType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWvaluelType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWvaluelType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWvaluelType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWvaluelType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWvaluelFieldWvaluelShift = 0
	RegisterWvaluelFieldWvaluelMask  = 0xff
)

// GetWvaluel SETUP data, byte 2, LSB of wValue
func (r *RegisterWvaluelType) GetWvaluel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWvaluelFieldWvaluelMask) >> RegisterWvaluelFieldWvaluelShift)
}

// RegisterWvaluehType SETUP data, byte 3, MSB of wValue
type RegisterWvaluehType uint32

func (r *RegisterWvaluehType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWvaluehType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWvaluehType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWvaluehType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWvaluehType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWvaluehFieldWvaluehShift = 0
	RegisterWvaluehFieldWvaluehMask  = 0xff
)

// GetWvalueh SETUP data, byte 3, MSB of wValue
func (r *RegisterWvaluehType) GetWvalueh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWvaluehFieldWvaluehMask) >> RegisterWvaluehFieldWvaluehShift)
}

// RegisterWindexlType SETUP data, byte 4, LSB of wIndex
type RegisterWindexlType uint32

func (r *RegisterWindexlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWindexlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWindexlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWindexlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWindexlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWindexlFieldWindexlShift = 0
	RegisterWindexlFieldWindexlMask  = 0xff
)

// GetWindexl SETUP data, byte 4, LSB of wIndex
func (r *RegisterWindexlType) GetWindexl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWindexlFieldWindexlMask) >> RegisterWindexlFieldWindexlShift)
}

// RegisterWindexhType SETUP data, byte 5, MSB of wIndex
type RegisterWindexhType uint32

func (r *RegisterWindexhType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWindexhType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWindexhType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWindexhType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWindexhType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWindexhFieldWindexhShift = 0
	RegisterWindexhFieldWindexhMask  = 0xff
)

// GetWindexh SETUP data, byte 5, MSB of wIndex
func (r *RegisterWindexhType) GetWindexh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWindexhFieldWindexhMask) >> RegisterWindexhFieldWindexhShift)
}

// RegisterWlengthlType SETUP data, byte 6, LSB of wLength
type RegisterWlengthlType uint32

func (r *RegisterWlengthlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWlengthlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWlengthlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWlengthlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWlengthlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWlengthlFieldWlengthlShift = 0
	RegisterWlengthlFieldWlengthlMask  = 0xff
)

// GetWlengthl SETUP data, byte 6, LSB of wLength
func (r *RegisterWlengthlType) GetWlengthl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWlengthlFieldWlengthlMask) >> RegisterWlengthlFieldWlengthlShift)
}

// RegisterWlengthhType SETUP data, byte 7, MSB of wLength
type RegisterWlengthhType uint32

func (r *RegisterWlengthhType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWlengthhType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWlengthhType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWlengthhType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWlengthhType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWlengthhFieldWlengthhShift = 0
	RegisterWlengthhFieldWlengthhMask  = 0xff
)

// GetWlengthh SETUP data, byte 7, MSB of wLength
func (r *RegisterWlengthhType) GetWlengthh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWlengthhFieldWlengthhMask) >> RegisterWlengthhFieldWlengthhShift)
}

// RegisterEnableType Enable USB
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

type RegisterEnableFieldEnableEnumType bool

const (
	// RegisterEnableFieldEnableEnumDisabled USB peripheral is disabled
	RegisterEnableFieldEnableEnumDisabled RegisterEnableFieldEnableEnumType = false

	// RegisterEnableFieldEnableEnumEnabled USB peripheral is enabled
	RegisterEnableFieldEnableEnumEnabled RegisterEnableFieldEnableEnumType = true

	RegisterEnableFieldEnableShift = 0
	RegisterEnableFieldEnableMask  = 0x1
)

// GetEnable Enable USB
func (r *RegisterEnableType) GetEnable() RegisterEnableFieldEnableEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnableFieldEnableMask) != 0
}

// SetEnable Enable USB
func (r *RegisterEnableType) SetEnable(value RegisterEnableFieldEnableEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEnableFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEnableFieldEnableMask)
	}
}

// RegisterUsbpullupType Control of the USB pull-up
type RegisterUsbpullupType uint32

func (r *RegisterUsbpullupType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsbpullupType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsbpullupType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsbpullupType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsbpullupType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterUsbpullupFieldConnectEnumType bool

const (
	// RegisterUsbpullupFieldConnectEnumDisabled Pull-up is disconnected
	RegisterUsbpullupFieldConnectEnumDisabled RegisterUsbpullupFieldConnectEnumType = false

	// RegisterUsbpullupFieldConnectEnumEnabled Pull-up is connected to D+
	RegisterUsbpullupFieldConnectEnumEnabled RegisterUsbpullupFieldConnectEnumType = true

	RegisterUsbpullupFieldConnectShift = 0
	RegisterUsbpullupFieldConnectMask  = 0x1
)

// GetConnect Control of the USB pull-up on the D+ line
func (r *RegisterUsbpullupType) GetConnect() RegisterUsbpullupFieldConnectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbpullupFieldConnectMask) != 0
}

// SetConnect Control of the USB pull-up on the D+ line
func (r *RegisterUsbpullupType) SetConnect(value RegisterUsbpullupFieldConnectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbpullupFieldConnectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbpullupFieldConnectMask)
	}
}

// RegisterDpdmvalueType State D+ and D- lines will be forced into by the DPDMDRIVE task. The DPDMNODRIVE task reverts the control of the lines to MAC IP (no forcing).
type RegisterDpdmvalueType uint32

func (r *RegisterDpdmvalueType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDpdmvalueType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDpdmvalueType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDpdmvalueType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDpdmvalueType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterDpdmvalueFieldStateEnumType uint8

const (
	// RegisterDpdmvalueFieldStateEnumResume D+ forced low, D- forced high (K state) for a timing preset in hardware (50 us or 5 ms, depending on bus state)
	RegisterDpdmvalueFieldStateEnumResume RegisterDpdmvalueFieldStateEnumType = 0x1

	// RegisterDpdmvalueFieldStateEnumJ D+ forced high, D- forced low (J state)
	RegisterDpdmvalueFieldStateEnumJ RegisterDpdmvalueFieldStateEnumType = 0x2

	// RegisterDpdmvalueFieldStateEnumK D+ forced low, D- forced high (K state)
	RegisterDpdmvalueFieldStateEnumK RegisterDpdmvalueFieldStateEnumType = 0x4

	RegisterDpdmvalueFieldStateShift = 0
	RegisterDpdmvalueFieldStateMask  = 0x1f
)

// GetState State D+ and D- lines will be forced into by the DPDMDRIVE task
func (r *RegisterDpdmvalueType) GetState() RegisterDpdmvalueFieldStateEnumType {
	return RegisterDpdmvalueFieldStateEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterDpdmvalueFieldStateMask) >> RegisterDpdmvalueFieldStateShift)
}

// SetState State D+ and D- lines will be forced into by the DPDMDRIVE task
func (r *RegisterDpdmvalueType) SetState(value RegisterDpdmvalueFieldStateEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDpdmvalueFieldStateMask)|(uint32(value)<<RegisterDpdmvalueFieldStateShift))
}

// RegisterDtoggleType Data toggle control and status
type RegisterDtoggleType uint32

func (r *RegisterDtoggleType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDtoggleType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDtoggleType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDtoggleType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDtoggleType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDtoggleFieldEpShift = 0
	RegisterDtoggleFieldEpMask  = 0x7
)

// GetEp Select bulk endpoint number
func (r *RegisterDtoggleType) GetEp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDtoggleFieldEpMask) >> RegisterDtoggleFieldEpShift)
}

// SetEp Select bulk endpoint number
func (r *RegisterDtoggleType) SetEp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDtoggleFieldEpMask)|(uint32(value)<<RegisterDtoggleFieldEpShift))
}

type RegisterDtoggleFieldIoEnumType bool

const (
	// RegisterDtoggleFieldIoEnumOut Selects OUT endpoint
	RegisterDtoggleFieldIoEnumOut RegisterDtoggleFieldIoEnumType = false

	// RegisterDtoggleFieldIoEnumIn Selects IN endpoint
	RegisterDtoggleFieldIoEnumIn RegisterDtoggleFieldIoEnumType = true

	RegisterDtoggleFieldIoShift = 7
	RegisterDtoggleFieldIoMask  = 0x80
)

// GetIo Selects IN or OUT endpoint
func (r *RegisterDtoggleType) GetIo() RegisterDtoggleFieldIoEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDtoggleFieldIoMask) != 0
}

// SetIo Selects IN or OUT endpoint
func (r *RegisterDtoggleType) SetIo(value RegisterDtoggleFieldIoEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDtoggleFieldIoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDtoggleFieldIoMask)
	}
}

type RegisterDtoggleFieldValueEnumType uint8

const (
	// RegisterDtoggleFieldValueEnumNop No action on data toggle when writing the register with this value
	RegisterDtoggleFieldValueEnumNop RegisterDtoggleFieldValueEnumType = 0x0

	// RegisterDtoggleFieldValueEnumData0 Data toggle is DATA0 on endpoint set by EP and IO
	RegisterDtoggleFieldValueEnumData0 RegisterDtoggleFieldValueEnumType = 0x1

	// RegisterDtoggleFieldValueEnumData1 Data toggle is DATA1 on endpoint set by EP and IO
	RegisterDtoggleFieldValueEnumData1 RegisterDtoggleFieldValueEnumType = 0x2

	RegisterDtoggleFieldValueShift = 8
	RegisterDtoggleFieldValueMask  = 0x300
)

// GetValue Data toggle value
func (r *RegisterDtoggleType) GetValue() RegisterDtoggleFieldValueEnumType {
	return RegisterDtoggleFieldValueEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterDtoggleFieldValueMask) >> RegisterDtoggleFieldValueShift)
}

// SetValue Data toggle value
func (r *RegisterDtoggleType) SetValue(value RegisterDtoggleFieldValueEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDtoggleFieldValueMask)|(uint32(value)<<RegisterDtoggleFieldValueShift))
}

// RegisterEpinenType Endpoint IN enable
type RegisterEpinenType uint32

func (r *RegisterEpinenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEpinenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEpinenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEpinenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEpinenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEpinenFieldIn0EnumType bool

const (
	// RegisterEpinenFieldIn0EnumDisable Disable endpoint IN 0 (no response to IN tokens)
	RegisterEpinenFieldIn0EnumDisable RegisterEpinenFieldIn0EnumType = false

	// RegisterEpinenFieldIn0EnumEnable Enable endpoint IN 0 (response to IN tokens)
	RegisterEpinenFieldIn0EnumEnable RegisterEpinenFieldIn0EnumType = true

	RegisterEpinenFieldIn0Shift = 0
	RegisterEpinenFieldIn0Mask  = 0x1
)

// GetIn0 Enable IN endpoint 0
func (r *RegisterEpinenType) GetIn0() RegisterEpinenFieldIn0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpinenFieldIn0Mask) != 0
}

// SetIn0 Enable IN endpoint 0
func (r *RegisterEpinenType) SetIn0(value RegisterEpinenFieldIn0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpinenFieldIn0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpinenFieldIn0Mask)
	}
}

type RegisterEpinenFieldIn1EnumType bool

const (
	// RegisterEpinenFieldIn1EnumDisable Disable endpoint IN 1 (no response to IN tokens)
	RegisterEpinenFieldIn1EnumDisable RegisterEpinenFieldIn1EnumType = false

	// RegisterEpinenFieldIn1EnumEnable Enable endpoint IN 1 (response to IN tokens)
	RegisterEpinenFieldIn1EnumEnable RegisterEpinenFieldIn1EnumType = true

	RegisterEpinenFieldIn1Shift = 1
	RegisterEpinenFieldIn1Mask  = 0x2
)

// GetIn1 Enable IN endpoint 1
func (r *RegisterEpinenType) GetIn1() RegisterEpinenFieldIn1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpinenFieldIn1Mask) != 0
}

// SetIn1 Enable IN endpoint 1
func (r *RegisterEpinenType) SetIn1(value RegisterEpinenFieldIn1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpinenFieldIn1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpinenFieldIn1Mask)
	}
}

type RegisterEpinenFieldIn2EnumType bool

const (
	// RegisterEpinenFieldIn2EnumDisable Disable endpoint IN 2 (no response to IN tokens)
	RegisterEpinenFieldIn2EnumDisable RegisterEpinenFieldIn2EnumType = false

	// RegisterEpinenFieldIn2EnumEnable Enable endpoint IN 2 (response to IN tokens)
	RegisterEpinenFieldIn2EnumEnable RegisterEpinenFieldIn2EnumType = true

	RegisterEpinenFieldIn2Shift = 2
	RegisterEpinenFieldIn2Mask  = 0x4
)

// GetIn2 Enable IN endpoint 2
func (r *RegisterEpinenType) GetIn2() RegisterEpinenFieldIn2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpinenFieldIn2Mask) != 0
}

// SetIn2 Enable IN endpoint 2
func (r *RegisterEpinenType) SetIn2(value RegisterEpinenFieldIn2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpinenFieldIn2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpinenFieldIn2Mask)
	}
}

type RegisterEpinenFieldIn3EnumType bool

const (
	// RegisterEpinenFieldIn3EnumDisable Disable endpoint IN 3 (no response to IN tokens)
	RegisterEpinenFieldIn3EnumDisable RegisterEpinenFieldIn3EnumType = false

	// RegisterEpinenFieldIn3EnumEnable Enable endpoint IN 3 (response to IN tokens)
	RegisterEpinenFieldIn3EnumEnable RegisterEpinenFieldIn3EnumType = true

	RegisterEpinenFieldIn3Shift = 3
	RegisterEpinenFieldIn3Mask  = 0x8
)

// GetIn3 Enable IN endpoint 3
func (r *RegisterEpinenType) GetIn3() RegisterEpinenFieldIn3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpinenFieldIn3Mask) != 0
}

// SetIn3 Enable IN endpoint 3
func (r *RegisterEpinenType) SetIn3(value RegisterEpinenFieldIn3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpinenFieldIn3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpinenFieldIn3Mask)
	}
}

type RegisterEpinenFieldIn4EnumType bool

const (
	// RegisterEpinenFieldIn4EnumDisable Disable endpoint IN 4 (no response to IN tokens)
	RegisterEpinenFieldIn4EnumDisable RegisterEpinenFieldIn4EnumType = false

	// RegisterEpinenFieldIn4EnumEnable Enable endpoint IN 4 (response to IN tokens)
	RegisterEpinenFieldIn4EnumEnable RegisterEpinenFieldIn4EnumType = true

	RegisterEpinenFieldIn4Shift = 4
	RegisterEpinenFieldIn4Mask  = 0x10
)

// GetIn4 Enable IN endpoint 4
func (r *RegisterEpinenType) GetIn4() RegisterEpinenFieldIn4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpinenFieldIn4Mask) != 0
}

// SetIn4 Enable IN endpoint 4
func (r *RegisterEpinenType) SetIn4(value RegisterEpinenFieldIn4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpinenFieldIn4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpinenFieldIn4Mask)
	}
}

type RegisterEpinenFieldIn5EnumType bool

const (
	// RegisterEpinenFieldIn5EnumDisable Disable endpoint IN 5 (no response to IN tokens)
	RegisterEpinenFieldIn5EnumDisable RegisterEpinenFieldIn5EnumType = false

	// RegisterEpinenFieldIn5EnumEnable Enable endpoint IN 5 (response to IN tokens)
	RegisterEpinenFieldIn5EnumEnable RegisterEpinenFieldIn5EnumType = true

	RegisterEpinenFieldIn5Shift = 5
	RegisterEpinenFieldIn5Mask  = 0x20
)

// GetIn5 Enable IN endpoint 5
func (r *RegisterEpinenType) GetIn5() RegisterEpinenFieldIn5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpinenFieldIn5Mask) != 0
}

// SetIn5 Enable IN endpoint 5
func (r *RegisterEpinenType) SetIn5(value RegisterEpinenFieldIn5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpinenFieldIn5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpinenFieldIn5Mask)
	}
}

type RegisterEpinenFieldIn6EnumType bool

const (
	// RegisterEpinenFieldIn6EnumDisable Disable endpoint IN 6 (no response to IN tokens)
	RegisterEpinenFieldIn6EnumDisable RegisterEpinenFieldIn6EnumType = false

	// RegisterEpinenFieldIn6EnumEnable Enable endpoint IN 6 (response to IN tokens)
	RegisterEpinenFieldIn6EnumEnable RegisterEpinenFieldIn6EnumType = true

	RegisterEpinenFieldIn6Shift = 6
	RegisterEpinenFieldIn6Mask  = 0x40
)

// GetIn6 Enable IN endpoint 6
func (r *RegisterEpinenType) GetIn6() RegisterEpinenFieldIn6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpinenFieldIn6Mask) != 0
}

// SetIn6 Enable IN endpoint 6
func (r *RegisterEpinenType) SetIn6(value RegisterEpinenFieldIn6EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpinenFieldIn6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpinenFieldIn6Mask)
	}
}

type RegisterEpinenFieldIn7EnumType bool

const (
	// RegisterEpinenFieldIn7EnumDisable Disable endpoint IN 7 (no response to IN tokens)
	RegisterEpinenFieldIn7EnumDisable RegisterEpinenFieldIn7EnumType = false

	// RegisterEpinenFieldIn7EnumEnable Enable endpoint IN 7 (response to IN tokens)
	RegisterEpinenFieldIn7EnumEnable RegisterEpinenFieldIn7EnumType = true

	RegisterEpinenFieldIn7Shift = 7
	RegisterEpinenFieldIn7Mask  = 0x80
)

// GetIn7 Enable IN endpoint 7
func (r *RegisterEpinenType) GetIn7() RegisterEpinenFieldIn7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpinenFieldIn7Mask) != 0
}

// SetIn7 Enable IN endpoint 7
func (r *RegisterEpinenType) SetIn7(value RegisterEpinenFieldIn7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpinenFieldIn7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpinenFieldIn7Mask)
	}
}

type RegisterEpinenFieldIsoinEnumType bool

const (
	// RegisterEpinenFieldIsoinEnumDisable Disable ISO IN endpoint 8
	RegisterEpinenFieldIsoinEnumDisable RegisterEpinenFieldIsoinEnumType = false

	// RegisterEpinenFieldIsoinEnumEnable Enable ISO IN endpoint 8
	RegisterEpinenFieldIsoinEnumEnable RegisterEpinenFieldIsoinEnumType = true

	RegisterEpinenFieldIsoinShift = 8
	RegisterEpinenFieldIsoinMask  = 0x100
)

// GetIsoin Enable ISO IN endpoint
func (r *RegisterEpinenType) GetIsoin() RegisterEpinenFieldIsoinEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpinenFieldIsoinMask) != 0
}

// SetIsoin Enable ISO IN endpoint
func (r *RegisterEpinenType) SetIsoin(value RegisterEpinenFieldIsoinEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpinenFieldIsoinMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpinenFieldIsoinMask)
	}
}

// RegisterEpoutenType Endpoint OUT enable
type RegisterEpoutenType uint32

func (r *RegisterEpoutenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEpoutenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEpoutenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEpoutenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEpoutenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEpoutenFieldOut0EnumType bool

const (
	// RegisterEpoutenFieldOut0EnumDisable Disable endpoint OUT 0 (no response to OUT tokens)
	RegisterEpoutenFieldOut0EnumDisable RegisterEpoutenFieldOut0EnumType = false

	// RegisterEpoutenFieldOut0EnumEnable Enable endpoint OUT 0 (response to OUT tokens)
	RegisterEpoutenFieldOut0EnumEnable RegisterEpoutenFieldOut0EnumType = true

	RegisterEpoutenFieldOut0Shift = 0
	RegisterEpoutenFieldOut0Mask  = 0x1
)

// GetOut0 Enable OUT endpoint 0
func (r *RegisterEpoutenType) GetOut0() RegisterEpoutenFieldOut0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpoutenFieldOut0Mask) != 0
}

// SetOut0 Enable OUT endpoint 0
func (r *RegisterEpoutenType) SetOut0(value RegisterEpoutenFieldOut0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpoutenFieldOut0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpoutenFieldOut0Mask)
	}
}

type RegisterEpoutenFieldOut1EnumType bool

const (
	// RegisterEpoutenFieldOut1EnumDisable Disable endpoint OUT 1 (no response to OUT tokens)
	RegisterEpoutenFieldOut1EnumDisable RegisterEpoutenFieldOut1EnumType = false

	// RegisterEpoutenFieldOut1EnumEnable Enable endpoint OUT 1 (response to OUT tokens)
	RegisterEpoutenFieldOut1EnumEnable RegisterEpoutenFieldOut1EnumType = true

	RegisterEpoutenFieldOut1Shift = 1
	RegisterEpoutenFieldOut1Mask  = 0x2
)

// GetOut1 Enable OUT endpoint 1
func (r *RegisterEpoutenType) GetOut1() RegisterEpoutenFieldOut1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpoutenFieldOut1Mask) != 0
}

// SetOut1 Enable OUT endpoint 1
func (r *RegisterEpoutenType) SetOut1(value RegisterEpoutenFieldOut1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpoutenFieldOut1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpoutenFieldOut1Mask)
	}
}

type RegisterEpoutenFieldOut2EnumType bool

const (
	// RegisterEpoutenFieldOut2EnumDisable Disable endpoint OUT 2 (no response to OUT tokens)
	RegisterEpoutenFieldOut2EnumDisable RegisterEpoutenFieldOut2EnumType = false

	// RegisterEpoutenFieldOut2EnumEnable Enable endpoint OUT 2 (response to OUT tokens)
	RegisterEpoutenFieldOut2EnumEnable RegisterEpoutenFieldOut2EnumType = true

	RegisterEpoutenFieldOut2Shift = 2
	RegisterEpoutenFieldOut2Mask  = 0x4
)

// GetOut2 Enable OUT endpoint 2
func (r *RegisterEpoutenType) GetOut2() RegisterEpoutenFieldOut2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpoutenFieldOut2Mask) != 0
}

// SetOut2 Enable OUT endpoint 2
func (r *RegisterEpoutenType) SetOut2(value RegisterEpoutenFieldOut2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpoutenFieldOut2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpoutenFieldOut2Mask)
	}
}

type RegisterEpoutenFieldOut3EnumType bool

const (
	// RegisterEpoutenFieldOut3EnumDisable Disable endpoint OUT 3 (no response to OUT tokens)
	RegisterEpoutenFieldOut3EnumDisable RegisterEpoutenFieldOut3EnumType = false

	// RegisterEpoutenFieldOut3EnumEnable Enable endpoint OUT 3 (response to OUT tokens)
	RegisterEpoutenFieldOut3EnumEnable RegisterEpoutenFieldOut3EnumType = true

	RegisterEpoutenFieldOut3Shift = 3
	RegisterEpoutenFieldOut3Mask  = 0x8
)

// GetOut3 Enable OUT endpoint 3
func (r *RegisterEpoutenType) GetOut3() RegisterEpoutenFieldOut3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpoutenFieldOut3Mask) != 0
}

// SetOut3 Enable OUT endpoint 3
func (r *RegisterEpoutenType) SetOut3(value RegisterEpoutenFieldOut3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpoutenFieldOut3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpoutenFieldOut3Mask)
	}
}

type RegisterEpoutenFieldOut4EnumType bool

const (
	// RegisterEpoutenFieldOut4EnumDisable Disable endpoint OUT 4 (no response to OUT tokens)
	RegisterEpoutenFieldOut4EnumDisable RegisterEpoutenFieldOut4EnumType = false

	// RegisterEpoutenFieldOut4EnumEnable Enable endpoint OUT 4 (response to OUT tokens)
	RegisterEpoutenFieldOut4EnumEnable RegisterEpoutenFieldOut4EnumType = true

	RegisterEpoutenFieldOut4Shift = 4
	RegisterEpoutenFieldOut4Mask  = 0x10
)

// GetOut4 Enable OUT endpoint 4
func (r *RegisterEpoutenType) GetOut4() RegisterEpoutenFieldOut4EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpoutenFieldOut4Mask) != 0
}

// SetOut4 Enable OUT endpoint 4
func (r *RegisterEpoutenType) SetOut4(value RegisterEpoutenFieldOut4EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpoutenFieldOut4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpoutenFieldOut4Mask)
	}
}

type RegisterEpoutenFieldOut5EnumType bool

const (
	// RegisterEpoutenFieldOut5EnumDisable Disable endpoint OUT 5 (no response to OUT tokens)
	RegisterEpoutenFieldOut5EnumDisable RegisterEpoutenFieldOut5EnumType = false

	// RegisterEpoutenFieldOut5EnumEnable Enable endpoint OUT 5 (response to OUT tokens)
	RegisterEpoutenFieldOut5EnumEnable RegisterEpoutenFieldOut5EnumType = true

	RegisterEpoutenFieldOut5Shift = 5
	RegisterEpoutenFieldOut5Mask  = 0x20
)

// GetOut5 Enable OUT endpoint 5
func (r *RegisterEpoutenType) GetOut5() RegisterEpoutenFieldOut5EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpoutenFieldOut5Mask) != 0
}

// SetOut5 Enable OUT endpoint 5
func (r *RegisterEpoutenType) SetOut5(value RegisterEpoutenFieldOut5EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpoutenFieldOut5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpoutenFieldOut5Mask)
	}
}

type RegisterEpoutenFieldOut6EnumType bool

const (
	// RegisterEpoutenFieldOut6EnumDisable Disable endpoint OUT 6 (no response to OUT tokens)
	RegisterEpoutenFieldOut6EnumDisable RegisterEpoutenFieldOut6EnumType = false

	// RegisterEpoutenFieldOut6EnumEnable Enable endpoint OUT 6 (response to OUT tokens)
	RegisterEpoutenFieldOut6EnumEnable RegisterEpoutenFieldOut6EnumType = true

	RegisterEpoutenFieldOut6Shift = 6
	RegisterEpoutenFieldOut6Mask  = 0x40
)

// GetOut6 Enable OUT endpoint 6
func (r *RegisterEpoutenType) GetOut6() RegisterEpoutenFieldOut6EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpoutenFieldOut6Mask) != 0
}

// SetOut6 Enable OUT endpoint 6
func (r *RegisterEpoutenType) SetOut6(value RegisterEpoutenFieldOut6EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpoutenFieldOut6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpoutenFieldOut6Mask)
	}
}

type RegisterEpoutenFieldOut7EnumType bool

const (
	// RegisterEpoutenFieldOut7EnumDisable Disable endpoint OUT 7 (no response to OUT tokens)
	RegisterEpoutenFieldOut7EnumDisable RegisterEpoutenFieldOut7EnumType = false

	// RegisterEpoutenFieldOut7EnumEnable Enable endpoint OUT 7 (response to OUT tokens)
	RegisterEpoutenFieldOut7EnumEnable RegisterEpoutenFieldOut7EnumType = true

	RegisterEpoutenFieldOut7Shift = 7
	RegisterEpoutenFieldOut7Mask  = 0x80
)

// GetOut7 Enable OUT endpoint 7
func (r *RegisterEpoutenType) GetOut7() RegisterEpoutenFieldOut7EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpoutenFieldOut7Mask) != 0
}

// SetOut7 Enable OUT endpoint 7
func (r *RegisterEpoutenType) SetOut7(value RegisterEpoutenFieldOut7EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpoutenFieldOut7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpoutenFieldOut7Mask)
	}
}

type RegisterEpoutenFieldIsooutEnumType bool

const (
	// RegisterEpoutenFieldIsooutEnumDisable Disable ISO OUT endpoint 8
	RegisterEpoutenFieldIsooutEnumDisable RegisterEpoutenFieldIsooutEnumType = false

	// RegisterEpoutenFieldIsooutEnumEnable Enable ISO OUT endpoint 8
	RegisterEpoutenFieldIsooutEnumEnable RegisterEpoutenFieldIsooutEnumType = true

	RegisterEpoutenFieldIsooutShift = 8
	RegisterEpoutenFieldIsooutMask  = 0x100
)

// GetIsoout Enable ISO OUT endpoint 8
func (r *RegisterEpoutenType) GetIsoout() RegisterEpoutenFieldIsooutEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEpoutenFieldIsooutMask) != 0
}

// SetIsoout Enable ISO OUT endpoint 8
func (r *RegisterEpoutenType) SetIsoout(value RegisterEpoutenFieldIsooutEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpoutenFieldIsooutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpoutenFieldIsooutMask)
	}
}

// RegisterEpstallType STALL endpoints
type RegisterEpstallType uint32

func (r *RegisterEpstallType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEpstallType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEpstallType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEpstallType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEpstallType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEpstallFieldEpShift = 0
	RegisterEpstallFieldEpMask  = 0x7
)

// SetEp Select endpoint number
func (r *RegisterEpstallType) SetEp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEpstallFieldEpMask)|(uint32(value)<<RegisterEpstallFieldEpShift))
}

type RegisterEpstallFieldIoEnumType bool

const (
	// RegisterEpstallFieldIoEnumOut Selects OUT endpoint
	RegisterEpstallFieldIoEnumOut RegisterEpstallFieldIoEnumType = false

	// RegisterEpstallFieldIoEnumIn Selects IN endpoint
	RegisterEpstallFieldIoEnumIn RegisterEpstallFieldIoEnumType = true

	RegisterEpstallFieldIoShift = 7
	RegisterEpstallFieldIoMask  = 0x80
)

// SetIo Selects IN or OUT endpoint
func (r *RegisterEpstallType) SetIo(value RegisterEpstallFieldIoEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstallFieldIoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstallFieldIoMask)
	}
}

type RegisterEpstallFieldStallEnumType bool

const (
	// RegisterEpstallFieldStallEnumUnstall Don't stall selected endpoint
	RegisterEpstallFieldStallEnumUnstall RegisterEpstallFieldStallEnumType = false

	// RegisterEpstallFieldStallEnumStall Stall selected endpoint
	RegisterEpstallFieldStallEnumStall RegisterEpstallFieldStallEnumType = true

	RegisterEpstallFieldStallShift = 8
	RegisterEpstallFieldStallMask  = 0x100
)

// SetStall Stall selected endpoint
func (r *RegisterEpstallType) SetStall(value RegisterEpstallFieldStallEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEpstallFieldStallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEpstallFieldStallMask)
	}
}

// RegisterIsosplitType Controls the split of ISO buffers
type RegisterIsosplitType uint32

func (r *RegisterIsosplitType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIsosplitType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIsosplitType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIsosplitType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIsosplitType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIsosplitFieldSplitEnumType uint16

const (
	// RegisterIsosplitFieldSplitEnumOnedir Full buffer dedicated to either ISO IN or OUT
	RegisterIsosplitFieldSplitEnumOnedir RegisterIsosplitFieldSplitEnumType = 0x0

	// RegisterIsosplitFieldSplitEnumHalfin Lower half for IN, upper half for OUT
	RegisterIsosplitFieldSplitEnumHalfin RegisterIsosplitFieldSplitEnumType = 0x80

	RegisterIsosplitFieldSplitShift = 0
	RegisterIsosplitFieldSplitMask  = 0xffff
)

// GetSplit Controls the split of ISO buffers
func (r *RegisterIsosplitType) GetSplit() RegisterIsosplitFieldSplitEnumType {
	return RegisterIsosplitFieldSplitEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIsosplitFieldSplitMask) >> RegisterIsosplitFieldSplitShift)
}

// SetSplit Controls the split of ISO buffers
func (r *RegisterIsosplitType) SetSplit(value RegisterIsosplitFieldSplitEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIsosplitFieldSplitMask)|(uint32(value)<<RegisterIsosplitFieldSplitShift))
}

// RegisterFramecntrType Returns the current value of the start of frame counter
type RegisterFramecntrType uint32

func (r *RegisterFramecntrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFramecntrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFramecntrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFramecntrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFramecntrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFramecntrFieldFramecntrShift = 0
	RegisterFramecntrFieldFramecntrMask  = 0x7ff
)

// GetFramecntr Returns the current value of the start of frame counter
func (r *RegisterFramecntrType) GetFramecntr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFramecntrFieldFramecntrMask) >> RegisterFramecntrFieldFramecntrShift)
}

// RegisterLowpowerType Controls USBD peripheral low power mode during USB suspend
type RegisterLowpowerType uint32

func (r *RegisterLowpowerType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLowpowerType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLowpowerType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLowpowerType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLowpowerType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterLowpowerFieldLowpowerEnumType bool

const (
	// RegisterLowpowerFieldLowpowerEnumForcenormal Software must write this value to exit low power mode and before performing a remote wake-up
	RegisterLowpowerFieldLowpowerEnumForcenormal RegisterLowpowerFieldLowpowerEnumType = false

	// RegisterLowpowerFieldLowpowerEnumLowpower Software must write this value to enter low power mode after DMA and software have finished interacting with the USB peripheral
	RegisterLowpowerFieldLowpowerEnumLowpower RegisterLowpowerFieldLowpowerEnumType = true

	RegisterLowpowerFieldLowpowerShift = 0
	RegisterLowpowerFieldLowpowerMask  = 0x1
)

// GetLowpower Controls USBD peripheral low-power mode during USB suspend
func (r *RegisterLowpowerType) GetLowpower() RegisterLowpowerFieldLowpowerEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpowerFieldLowpowerMask) != 0
}

// SetLowpower Controls USBD peripheral low-power mode during USB suspend
func (r *RegisterLowpowerType) SetLowpower(value RegisterLowpowerFieldLowpowerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpowerFieldLowpowerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpowerFieldLowpowerMask)
	}
}

// RegisterIsoinconfigType Controls the response of the ISO IN endpoint to an IN token when no data is ready to be sent
type RegisterIsoinconfigType uint32

func (r *RegisterIsoinconfigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIsoinconfigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIsoinconfigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIsoinconfigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIsoinconfigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIsoinconfigFieldResponseEnumType bool

const (
	// RegisterIsoinconfigFieldResponseEnumNoresp Endpoint does not respond in that case
	RegisterIsoinconfigFieldResponseEnumNoresp RegisterIsoinconfigFieldResponseEnumType = false

	// RegisterIsoinconfigFieldResponseEnumZerodata Endpoint responds with a zero-length data packet in that case
	RegisterIsoinconfigFieldResponseEnumZerodata RegisterIsoinconfigFieldResponseEnumType = true

	RegisterIsoinconfigFieldResponseShift = 0
	RegisterIsoinconfigFieldResponseMask  = 0x1
)

// GetResponse Controls the response of the ISO IN endpoint to an IN token when no data is ready to be sent
func (r *RegisterIsoinconfigType) GetResponse() RegisterIsoinconfigFieldResponseEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsoinconfigFieldResponseMask) != 0
}

// SetResponse Controls the response of the ISO IN endpoint to an IN token when no data is ready to be sent
func (r *RegisterIsoinconfigType) SetResponse(value RegisterIsoinconfigFieldResponseEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIsoinconfigFieldResponseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIsoinconfigFieldResponseMask)
	}
}

// RegisterEpinType Description collection: IN endpoint halted status. Can be used as is as response to a GetStatus() request to endpoint.
type RegisterEpinType uint32

func (r *RegisterEpinType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEpinType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEpinType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEpinType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEpinType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEpinFieldGetstatusEnumType uint16

const (
	// RegisterEpinFieldGetstatusEnumNothalted Endpoint is not halted
	RegisterEpinFieldGetstatusEnumNothalted RegisterEpinFieldGetstatusEnumType = 0x0

	// RegisterEpinFieldGetstatusEnumHalted Endpoint is halted
	RegisterEpinFieldGetstatusEnumHalted RegisterEpinFieldGetstatusEnumType = 0x1

	RegisterEpinFieldGetstatusShift = 0
	RegisterEpinFieldGetstatusMask  = 0xffff
)

// GetGetstatus IN endpoint halted status. Can be used as is as response to a GetStatus() request to endpoint.
func (r *RegisterEpinType) GetGetstatus() RegisterEpinFieldGetstatusEnumType {
	return RegisterEpinFieldGetstatusEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEpinFieldGetstatusMask) >> RegisterEpinFieldGetstatusShift)
}

// RegisterHaltedepoutType Description collection: OUT endpoint halted status. Can be used as is as response to a GetStatus() request to endpoint.
type RegisterHaltedepoutType uint32

func (r *RegisterHaltedepoutType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHaltedepoutType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHaltedepoutType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHaltedepoutType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHaltedepoutType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterHaltedepoutFieldGetstatusEnumType uint16

const (
	// RegisterHaltedepoutFieldGetstatusEnumNothalted Endpoint is not halted
	RegisterHaltedepoutFieldGetstatusEnumNothalted RegisterHaltedepoutFieldGetstatusEnumType = 0x0

	// RegisterHaltedepoutFieldGetstatusEnumHalted Endpoint is halted
	RegisterHaltedepoutFieldGetstatusEnumHalted RegisterHaltedepoutFieldGetstatusEnumType = 0x1

	RegisterHaltedepoutFieldGetstatusShift = 0
	RegisterHaltedepoutFieldGetstatusMask  = 0xffff
)

// GetGetstatus OUT endpoint halted status. Can be used as is as response to a GetStatus() request to endpoint.
func (r *RegisterHaltedepoutType) GetGetstatus() RegisterHaltedepoutFieldGetstatusEnumType {
	return RegisterHaltedepoutFieldGetstatusEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterHaltedepoutFieldGetstatusMask) >> RegisterHaltedepoutFieldGetstatusShift)
}

// RegisterSizeepoutType Description collection: Number of bytes received last in the data stage of this OUT endpoint
type RegisterSizeepoutType uint32

func (r *RegisterSizeepoutType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSizeepoutType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSizeepoutType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSizeepoutType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSizeepoutType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSizeepoutFieldSizeShift = 0
	RegisterSizeepoutFieldSizeMask  = 0x7f
)

// GetSize Number of bytes received last in the data stage of this OUT endpoint
func (r *RegisterSizeepoutType) GetSize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSizeepoutFieldSizeMask) >> RegisterSizeepoutFieldSizeShift)
}

// SetSize Number of bytes received last in the data stage of this OUT endpoint
func (r *RegisterSizeepoutType) SetSize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSizeepoutFieldSizeMask)|(uint32(value)<<RegisterSizeepoutFieldSizeShift))
}

// RegisterIsooutType Number of bytes received last on this ISO OUT data endpoint
type RegisterIsooutType uint32

func (r *RegisterIsooutType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIsooutType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIsooutType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIsooutType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIsooutType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIsooutFieldSizeShift = 0
	RegisterIsooutFieldSizeMask  = 0x3ff
)

// GetSize Number of bytes received last on this ISO OUT data endpoint
func (r *RegisterIsooutType) GetSize() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIsooutFieldSizeMask) >> RegisterIsooutFieldSizeShift)
}

type RegisterIsooutFieldZeroEnumType bool

const (
	// RegisterIsooutFieldZeroEnumNormal No zero-length data received, use value in SIZE
	RegisterIsooutFieldZeroEnumNormal RegisterIsooutFieldZeroEnumType = false

	// RegisterIsooutFieldZeroEnumZerodata Zero-length data received, ignore value in SIZE
	RegisterIsooutFieldZeroEnumZerodata RegisterIsooutFieldZeroEnumType = true

	RegisterIsooutFieldZeroShift = 16
	RegisterIsooutFieldZeroMask  = 0x10000
)

// GetZero Zero-length data packet received
func (r *RegisterIsooutType) GetZero() RegisterIsooutFieldZeroEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsooutFieldZeroMask) != 0
}

// RegisterPtrType Description cluster: Data pointer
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

// RegisterEpinmaxcntType Description cluster: Maximum number of bytes to transfer
type RegisterEpinmaxcntType uint32

func (r *RegisterEpinmaxcntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEpinmaxcntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEpinmaxcntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEpinmaxcntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEpinmaxcntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEpinmaxcntFieldMaxcntShift = 0
	RegisterEpinmaxcntFieldMaxcntMask  = 0x7f
)

// GetMaxcnt Maximum number of bytes to transfer
func (r *RegisterEpinmaxcntType) GetMaxcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEpinmaxcntFieldMaxcntMask) >> RegisterEpinmaxcntFieldMaxcntShift)
}

// SetMaxcnt Maximum number of bytes to transfer
func (r *RegisterEpinmaxcntType) SetMaxcnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEpinmaxcntFieldMaxcntMask)|(uint32(value)<<RegisterEpinmaxcntFieldMaxcntShift))
}

// RegisterEpinamountType Description cluster: Number of bytes transferred in the last transaction
type RegisterEpinamountType uint32

func (r *RegisterEpinamountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEpinamountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEpinamountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEpinamountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEpinamountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEpinamountFieldAmountShift = 0
	RegisterEpinamountFieldAmountMask  = 0x7f
)

// GetAmount Number of bytes transferred in the last transaction
func (r *RegisterEpinamountType) GetAmount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEpinamountFieldAmountMask) >> RegisterEpinamountFieldAmountShift)
}

// RegisterIsoinmaxcntType Maximum number of bytes to transfer
type RegisterIsoinmaxcntType uint32

func (r *RegisterIsoinmaxcntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIsoinmaxcntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIsoinmaxcntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIsoinmaxcntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIsoinmaxcntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIsoinmaxcntFieldMaxcntShift = 0
	RegisterIsoinmaxcntFieldMaxcntMask  = 0x3ff
)

// GetMaxcnt Maximum number of bytes to transfer
func (r *RegisterIsoinmaxcntType) GetMaxcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIsoinmaxcntFieldMaxcntMask) >> RegisterIsoinmaxcntFieldMaxcntShift)
}

// SetMaxcnt Maximum number of bytes to transfer
func (r *RegisterIsoinmaxcntType) SetMaxcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIsoinmaxcntFieldMaxcntMask)|(uint32(value)<<RegisterIsoinmaxcntFieldMaxcntShift))
}

// RegisterIsoinamountType Number of bytes transferred in the last transaction
type RegisterIsoinamountType uint32

func (r *RegisterIsoinamountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIsoinamountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIsoinamountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIsoinamountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIsoinamountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIsoinamountFieldAmountShift = 0
	RegisterIsoinamountFieldAmountMask  = 0x3ff
)

// GetAmount Number of bytes transferred in the last transaction
func (r *RegisterIsoinamountType) GetAmount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIsoinamountFieldAmountMask) >> RegisterIsoinamountFieldAmountShift)
}

// RegisterEpoutmaxcntType Description cluster: Maximum number of bytes to transfer
type RegisterEpoutmaxcntType uint32

func (r *RegisterEpoutmaxcntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEpoutmaxcntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEpoutmaxcntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEpoutmaxcntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEpoutmaxcntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEpoutmaxcntFieldMaxcntShift = 0
	RegisterEpoutmaxcntFieldMaxcntMask  = 0x7f
)

// GetMaxcnt Maximum number of bytes to transfer
func (r *RegisterEpoutmaxcntType) GetMaxcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEpoutmaxcntFieldMaxcntMask) >> RegisterEpoutmaxcntFieldMaxcntShift)
}

// SetMaxcnt Maximum number of bytes to transfer
func (r *RegisterEpoutmaxcntType) SetMaxcnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEpoutmaxcntFieldMaxcntMask)|(uint32(value)<<RegisterEpoutmaxcntFieldMaxcntShift))
}

// RegisterEpoutamountType Description cluster: Number of bytes transferred in the last transaction
type RegisterEpoutamountType uint32

func (r *RegisterEpoutamountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEpoutamountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEpoutamountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEpoutamountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEpoutamountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEpoutamountFieldAmountShift = 0
	RegisterEpoutamountFieldAmountMask  = 0x7f
)

// GetAmount Number of bytes transferred in the last transaction
func (r *RegisterEpoutamountType) GetAmount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEpoutamountFieldAmountMask) >> RegisterEpoutamountFieldAmountShift)
}

// RegisterIsooutmaxcntType Maximum number of bytes to transfer
type RegisterIsooutmaxcntType uint32

func (r *RegisterIsooutmaxcntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIsooutmaxcntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIsooutmaxcntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIsooutmaxcntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIsooutmaxcntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIsooutmaxcntFieldMaxcntShift = 0
	RegisterIsooutmaxcntFieldMaxcntMask  = 0x3ff
)

// GetMaxcnt Maximum number of bytes to transfer
func (r *RegisterIsooutmaxcntType) GetMaxcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIsooutmaxcntFieldMaxcntMask) >> RegisterIsooutmaxcntFieldMaxcntShift)
}

// SetMaxcnt Maximum number of bytes to transfer
func (r *RegisterIsooutmaxcntType) SetMaxcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIsooutmaxcntFieldMaxcntMask)|(uint32(value)<<RegisterIsooutmaxcntFieldMaxcntShift))
}

// RegisterIsooutamountType Number of bytes transferred in the last transaction
type RegisterIsooutamountType uint32

func (r *RegisterIsooutamountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIsooutamountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIsooutamountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIsooutamountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIsooutamountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIsooutamountFieldAmountShift = 0
	RegisterIsooutamountFieldAmountMask  = 0x3ff
)

// GetAmount Number of bytes transferred in the last transaction
func (r *RegisterIsooutamountType) GetAmount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIsooutamountFieldAmountMask) >> RegisterIsooutamountFieldAmountShift)
}
