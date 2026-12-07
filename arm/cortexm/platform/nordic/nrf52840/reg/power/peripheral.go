//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package power

import (
	"unsafe"
	"volatile"
)

var (
	Power = (*_power)(unsafe.Pointer(uintptr(0x40000000)))
)

type _power struct {
	_                 [120]byte
	Tasksconstlat     RegisterTasksconstlatType
	Taskslowpwr       RegisterTaskslowpwrType
	_                 [136]byte
	Eventspofwarn     RegisterEventspofwarnType
	_                 [8]byte
	Eventssleepenter  RegisterEventssleepenterType
	Eventssleepexit   RegisterEventssleepexitType
	Eventsusbdetected RegisterEventsusbdetectedType
	Eventsusbremoved  RegisterEventsusbremovedType
	Eventsusbpwrrdy   RegisterEventsusbpwrrdyType
	_                 [476]byte
	Intenset          RegisterIntensetType
	Intenclr          RegisterIntenclrType
	_                 [244]byte
	Resetreas         RegisterResetreasType
	_                 [36]byte
	Ramstatus         RegisterRamstatusType
	_                 [12]byte
	Usbregstatus      RegisterUsbregstatusType
	_                 [196]byte
	Systemoff         RegisterSystemoffType
	_                 [12]byte
	Pofcon            RegisterPofconType
	_                 [8]byte
	Gpregret          RegisterGpregretType
	Gpregret2         RegisterGpregret2Type
	_                 [84]byte
	Dcdcen            RegisterDcdcenType
	_                 [4]byte
	Dcdcen0           RegisterDcdcen0Type
	_                 [188]byte
	Mainregstatus     RegisterMainregstatusType
	_                 [700]byte
	Ram               [9]_subRam
}

type _subRam struct {
	Power    RegisterPowerType
	Powerset RegisterPowersetType
	Powerclr RegisterPowerclrType
	_        [4]byte
}

// RegisterTasksconstlatType Enable Constant Latency mode
type RegisterTasksconstlatType uint32

func (r *RegisterTasksconstlatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksconstlatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksconstlatType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksconstlatType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksconstlatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksconstlatFieldTasks_constlatEnumType bool

const (
	// RegisterTasksconstlatFieldTasksconstlatEnumTrigger Trigger task
	RegisterTasksconstlatFieldTasksconstlatEnumTrigger RegisterTasksconstlatFieldTasks_constlatEnumType = true

	RegisterTasksconstlatFieldTasksconstlatShift = 0
	RegisterTasksconstlatFieldTasksconstlatMask  = 0x1
)

// SetTasksconstlat Enable Constant Latency mode
func (r *RegisterTasksconstlatType) SetTasksconstlat(value RegisterTasksconstlatFieldTasks_constlatEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksconstlatFieldTasksconstlatMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksconstlatFieldTasksconstlatMask)
	}
}

// RegisterTaskslowpwrType Enable Low-power mode (variable latency)
type RegisterTaskslowpwrType uint32

func (r *RegisterTaskslowpwrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTaskslowpwrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTaskslowpwrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTaskslowpwrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTaskslowpwrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTaskslowpwrFieldTasks_lowpwrEnumType bool

const (
	// RegisterTaskslowpwrFieldTaskslowpwrEnumTrigger Trigger task
	RegisterTaskslowpwrFieldTaskslowpwrEnumTrigger RegisterTaskslowpwrFieldTasks_lowpwrEnumType = true

	RegisterTaskslowpwrFieldTaskslowpwrShift = 0
	RegisterTaskslowpwrFieldTaskslowpwrMask  = 0x1
)

// SetTaskslowpwr Enable Low-power mode (variable latency)
func (r *RegisterTaskslowpwrType) SetTaskslowpwr(value RegisterTaskslowpwrFieldTasks_lowpwrEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTaskslowpwrFieldTaskslowpwrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTaskslowpwrFieldTaskslowpwrMask)
	}
}

// RegisterEventspofwarnType Power failure warning
type RegisterEventspofwarnType uint32

func (r *RegisterEventspofwarnType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventspofwarnType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventspofwarnType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventspofwarnType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventspofwarnType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventspofwarnFieldEvents_pofwarnEnumType bool

const (
	// RegisterEventspofwarnFieldEventspofwarnEnumNotgenerated Event not generated
	RegisterEventspofwarnFieldEventspofwarnEnumNotgenerated RegisterEventspofwarnFieldEvents_pofwarnEnumType = false

	// RegisterEventspofwarnFieldEventspofwarnEnumGenerated Event generated
	RegisterEventspofwarnFieldEventspofwarnEnumGenerated RegisterEventspofwarnFieldEvents_pofwarnEnumType = true

	RegisterEventspofwarnFieldEventspofwarnShift = 0
	RegisterEventspofwarnFieldEventspofwarnMask  = 0x1
)

// GetEventspofwarn Power failure warning
func (r *RegisterEventspofwarnType) GetEventspofwarn() RegisterEventspofwarnFieldEvents_pofwarnEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventspofwarnFieldEventspofwarnMask) != 0
}

// SetEventspofwarn Power failure warning
func (r *RegisterEventspofwarnType) SetEventspofwarn(value RegisterEventspofwarnFieldEvents_pofwarnEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventspofwarnFieldEventspofwarnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventspofwarnFieldEventspofwarnMask)
	}
}

// RegisterEventssleepenterType CPU entered WFI/WFE sleep
type RegisterEventssleepenterType uint32

func (r *RegisterEventssleepenterType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventssleepenterType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventssleepenterType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventssleepenterType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventssleepenterType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventssleepenterFieldEvents_sleepenterEnumType bool

const (
	// RegisterEventssleepenterFieldEventssleepenterEnumNotgenerated Event not generated
	RegisterEventssleepenterFieldEventssleepenterEnumNotgenerated RegisterEventssleepenterFieldEvents_sleepenterEnumType = false

	// RegisterEventssleepenterFieldEventssleepenterEnumGenerated Event generated
	RegisterEventssleepenterFieldEventssleepenterEnumGenerated RegisterEventssleepenterFieldEvents_sleepenterEnumType = true

	RegisterEventssleepenterFieldEventssleepenterShift = 0
	RegisterEventssleepenterFieldEventssleepenterMask  = 0x1
)

// GetEventssleepenter CPU entered WFI/WFE sleep
func (r *RegisterEventssleepenterType) GetEventssleepenter() RegisterEventssleepenterFieldEvents_sleepenterEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventssleepenterFieldEventssleepenterMask) != 0
}

// SetEventssleepenter CPU entered WFI/WFE sleep
func (r *RegisterEventssleepenterType) SetEventssleepenter(value RegisterEventssleepenterFieldEvents_sleepenterEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventssleepenterFieldEventssleepenterMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventssleepenterFieldEventssleepenterMask)
	}
}

// RegisterEventssleepexitType CPU exited WFI/WFE sleep
type RegisterEventssleepexitType uint32

func (r *RegisterEventssleepexitType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventssleepexitType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventssleepexitType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventssleepexitType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventssleepexitType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventssleepexitFieldEvents_sleepexitEnumType bool

const (
	// RegisterEventssleepexitFieldEventssleepexitEnumNotgenerated Event not generated
	RegisterEventssleepexitFieldEventssleepexitEnumNotgenerated RegisterEventssleepexitFieldEvents_sleepexitEnumType = false

	// RegisterEventssleepexitFieldEventssleepexitEnumGenerated Event generated
	RegisterEventssleepexitFieldEventssleepexitEnumGenerated RegisterEventssleepexitFieldEvents_sleepexitEnumType = true

	RegisterEventssleepexitFieldEventssleepexitShift = 0
	RegisterEventssleepexitFieldEventssleepexitMask  = 0x1
)

// GetEventssleepexit CPU exited WFI/WFE sleep
func (r *RegisterEventssleepexitType) GetEventssleepexit() RegisterEventssleepexitFieldEvents_sleepexitEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventssleepexitFieldEventssleepexitMask) != 0
}

// SetEventssleepexit CPU exited WFI/WFE sleep
func (r *RegisterEventssleepexitType) SetEventssleepexit(value RegisterEventssleepexitFieldEvents_sleepexitEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventssleepexitFieldEventssleepexitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventssleepexitFieldEventssleepexitMask)
	}
}

// RegisterEventsusbdetectedType Voltage supply detected on VBUS
type RegisterEventsusbdetectedType uint32

func (r *RegisterEventsusbdetectedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsusbdetectedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsusbdetectedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsusbdetectedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsusbdetectedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsusbdetectedFieldEvents_usbdetectedEnumType bool

const (
	// RegisterEventsusbdetectedFieldEventsusbdetectedEnumNotgenerated Event not generated
	RegisterEventsusbdetectedFieldEventsusbdetectedEnumNotgenerated RegisterEventsusbdetectedFieldEvents_usbdetectedEnumType = false

	// RegisterEventsusbdetectedFieldEventsusbdetectedEnumGenerated Event generated
	RegisterEventsusbdetectedFieldEventsusbdetectedEnumGenerated RegisterEventsusbdetectedFieldEvents_usbdetectedEnumType = true

	RegisterEventsusbdetectedFieldEventsusbdetectedShift = 0
	RegisterEventsusbdetectedFieldEventsusbdetectedMask  = 0x1
)

// GetEventsusbdetected Voltage supply detected on VBUS
func (r *RegisterEventsusbdetectedType) GetEventsusbdetected() RegisterEventsusbdetectedFieldEvents_usbdetectedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsusbdetectedFieldEventsusbdetectedMask) != 0
}

// SetEventsusbdetected Voltage supply detected on VBUS
func (r *RegisterEventsusbdetectedType) SetEventsusbdetected(value RegisterEventsusbdetectedFieldEvents_usbdetectedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsusbdetectedFieldEventsusbdetectedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsusbdetectedFieldEventsusbdetectedMask)
	}
}

// RegisterEventsusbremovedType Voltage supply removed from VBUS
type RegisterEventsusbremovedType uint32

func (r *RegisterEventsusbremovedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsusbremovedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsusbremovedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsusbremovedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsusbremovedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsusbremovedFieldEvents_usbremovedEnumType bool

const (
	// RegisterEventsusbremovedFieldEventsusbremovedEnumNotgenerated Event not generated
	RegisterEventsusbremovedFieldEventsusbremovedEnumNotgenerated RegisterEventsusbremovedFieldEvents_usbremovedEnumType = false

	// RegisterEventsusbremovedFieldEventsusbremovedEnumGenerated Event generated
	RegisterEventsusbremovedFieldEventsusbremovedEnumGenerated RegisterEventsusbremovedFieldEvents_usbremovedEnumType = true

	RegisterEventsusbremovedFieldEventsusbremovedShift = 0
	RegisterEventsusbremovedFieldEventsusbremovedMask  = 0x1
)

// GetEventsusbremoved Voltage supply removed from VBUS
func (r *RegisterEventsusbremovedType) GetEventsusbremoved() RegisterEventsusbremovedFieldEvents_usbremovedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsusbremovedFieldEventsusbremovedMask) != 0
}

// SetEventsusbremoved Voltage supply removed from VBUS
func (r *RegisterEventsusbremovedType) SetEventsusbremoved(value RegisterEventsusbremovedFieldEvents_usbremovedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsusbremovedFieldEventsusbremovedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsusbremovedFieldEventsusbremovedMask)
	}
}

// RegisterEventsusbpwrrdyType USB 3.3 V supply ready
type RegisterEventsusbpwrrdyType uint32

func (r *RegisterEventsusbpwrrdyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsusbpwrrdyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsusbpwrrdyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsusbpwrrdyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsusbpwrrdyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsusbpwrrdyFieldEvents_usbpwrrdyEnumType bool

const (
	// RegisterEventsusbpwrrdyFieldEventsusbpwrrdyEnumNotgenerated Event not generated
	RegisterEventsusbpwrrdyFieldEventsusbpwrrdyEnumNotgenerated RegisterEventsusbpwrrdyFieldEvents_usbpwrrdyEnumType = false

	// RegisterEventsusbpwrrdyFieldEventsusbpwrrdyEnumGenerated Event generated
	RegisterEventsusbpwrrdyFieldEventsusbpwrrdyEnumGenerated RegisterEventsusbpwrrdyFieldEvents_usbpwrrdyEnumType = true

	RegisterEventsusbpwrrdyFieldEventsusbpwrrdyShift = 0
	RegisterEventsusbpwrrdyFieldEventsusbpwrrdyMask  = 0x1
)

// GetEventsusbpwrrdy USB 3.3 V supply ready
func (r *RegisterEventsusbpwrrdyType) GetEventsusbpwrrdy() RegisterEventsusbpwrrdyFieldEvents_usbpwrrdyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsusbpwrrdyFieldEventsusbpwrrdyMask) != 0
}

// SetEventsusbpwrrdy USB 3.3 V supply ready
func (r *RegisterEventsusbpwrrdyType) SetEventsusbpwrrdy(value RegisterEventsusbpwrrdyFieldEvents_usbpwrrdyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsusbpwrrdyFieldEventsusbpwrrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsusbpwrrdyFieldEventsusbpwrrdyMask)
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

type RegisterIntensetFieldPofwarnEnumType bool

const (
	// RegisterIntensetFieldPofwarnEnumDisabled Read: Disabled
	RegisterIntensetFieldPofwarnEnumDisabled RegisterIntensetFieldPofwarnEnumType = false

	// RegisterIntensetFieldPofwarnEnumEnabled Read: Enabled
	RegisterIntensetFieldPofwarnEnumEnabled RegisterIntensetFieldPofwarnEnumType = true

	// RegisterIntensetFieldPofwarnEnumSet Enable
	RegisterIntensetFieldPofwarnEnumSet RegisterIntensetFieldPofwarnEnumType = true

	RegisterIntensetFieldPofwarnShift = 2
	RegisterIntensetFieldPofwarnMask  = 0x4
)

// GetPofwarn Write '1' to enable interrupt for event POFWARN
func (r *RegisterIntensetType) GetPofwarn() RegisterIntensetFieldPofwarnEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldPofwarnMask) != 0
}

// SetPofwarn Write '1' to enable interrupt for event POFWARN
func (r *RegisterIntensetType) SetPofwarn(value RegisterIntensetFieldPofwarnEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldPofwarnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldPofwarnMask)
	}
}

type RegisterIntensetFieldSleepenterEnumType bool

const (
	// RegisterIntensetFieldSleepenterEnumDisabled Read: Disabled
	RegisterIntensetFieldSleepenterEnumDisabled RegisterIntensetFieldSleepenterEnumType = false

	// RegisterIntensetFieldSleepenterEnumEnabled Read: Enabled
	RegisterIntensetFieldSleepenterEnumEnabled RegisterIntensetFieldSleepenterEnumType = true

	// RegisterIntensetFieldSleepenterEnumSet Enable
	RegisterIntensetFieldSleepenterEnumSet RegisterIntensetFieldSleepenterEnumType = true

	RegisterIntensetFieldSleepenterShift = 5
	RegisterIntensetFieldSleepenterMask  = 0x20
)

// GetSleepenter Write '1' to enable interrupt for event SLEEPENTER
func (r *RegisterIntensetType) GetSleepenter() RegisterIntensetFieldSleepenterEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldSleepenterMask) != 0
}

// SetSleepenter Write '1' to enable interrupt for event SLEEPENTER
func (r *RegisterIntensetType) SetSleepenter(value RegisterIntensetFieldSleepenterEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldSleepenterMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldSleepenterMask)
	}
}

type RegisterIntensetFieldSleepexitEnumType bool

const (
	// RegisterIntensetFieldSleepexitEnumDisabled Read: Disabled
	RegisterIntensetFieldSleepexitEnumDisabled RegisterIntensetFieldSleepexitEnumType = false

	// RegisterIntensetFieldSleepexitEnumEnabled Read: Enabled
	RegisterIntensetFieldSleepexitEnumEnabled RegisterIntensetFieldSleepexitEnumType = true

	// RegisterIntensetFieldSleepexitEnumSet Enable
	RegisterIntensetFieldSleepexitEnumSet RegisterIntensetFieldSleepexitEnumType = true

	RegisterIntensetFieldSleepexitShift = 6
	RegisterIntensetFieldSleepexitMask  = 0x40
)

// GetSleepexit Write '1' to enable interrupt for event SLEEPEXIT
func (r *RegisterIntensetType) GetSleepexit() RegisterIntensetFieldSleepexitEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldSleepexitMask) != 0
}

// SetSleepexit Write '1' to enable interrupt for event SLEEPEXIT
func (r *RegisterIntensetType) SetSleepexit(value RegisterIntensetFieldSleepexitEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldSleepexitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldSleepexitMask)
	}
}

type RegisterIntensetFieldUsbdetectedEnumType bool

const (
	// RegisterIntensetFieldUsbdetectedEnumDisabled Read: Disabled
	RegisterIntensetFieldUsbdetectedEnumDisabled RegisterIntensetFieldUsbdetectedEnumType = false

	// RegisterIntensetFieldUsbdetectedEnumEnabled Read: Enabled
	RegisterIntensetFieldUsbdetectedEnumEnabled RegisterIntensetFieldUsbdetectedEnumType = true

	// RegisterIntensetFieldUsbdetectedEnumSet Enable
	RegisterIntensetFieldUsbdetectedEnumSet RegisterIntensetFieldUsbdetectedEnumType = true

	RegisterIntensetFieldUsbdetectedShift = 7
	RegisterIntensetFieldUsbdetectedMask  = 0x80
)

// GetUsbdetected Write '1' to enable interrupt for event USBDETECTED
func (r *RegisterIntensetType) GetUsbdetected() RegisterIntensetFieldUsbdetectedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldUsbdetectedMask) != 0
}

// SetUsbdetected Write '1' to enable interrupt for event USBDETECTED
func (r *RegisterIntensetType) SetUsbdetected(value RegisterIntensetFieldUsbdetectedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldUsbdetectedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldUsbdetectedMask)
	}
}

type RegisterIntensetFieldUsbremovedEnumType bool

const (
	// RegisterIntensetFieldUsbremovedEnumDisabled Read: Disabled
	RegisterIntensetFieldUsbremovedEnumDisabled RegisterIntensetFieldUsbremovedEnumType = false

	// RegisterIntensetFieldUsbremovedEnumEnabled Read: Enabled
	RegisterIntensetFieldUsbremovedEnumEnabled RegisterIntensetFieldUsbremovedEnumType = true

	// RegisterIntensetFieldUsbremovedEnumSet Enable
	RegisterIntensetFieldUsbremovedEnumSet RegisterIntensetFieldUsbremovedEnumType = true

	RegisterIntensetFieldUsbremovedShift = 8
	RegisterIntensetFieldUsbremovedMask  = 0x100
)

// GetUsbremoved Write '1' to enable interrupt for event USBREMOVED
func (r *RegisterIntensetType) GetUsbremoved() RegisterIntensetFieldUsbremovedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldUsbremovedMask) != 0
}

// SetUsbremoved Write '1' to enable interrupt for event USBREMOVED
func (r *RegisterIntensetType) SetUsbremoved(value RegisterIntensetFieldUsbremovedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldUsbremovedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldUsbremovedMask)
	}
}

type RegisterIntensetFieldUsbpwrrdyEnumType bool

const (
	// RegisterIntensetFieldUsbpwrrdyEnumDisabled Read: Disabled
	RegisterIntensetFieldUsbpwrrdyEnumDisabled RegisterIntensetFieldUsbpwrrdyEnumType = false

	// RegisterIntensetFieldUsbpwrrdyEnumEnabled Read: Enabled
	RegisterIntensetFieldUsbpwrrdyEnumEnabled RegisterIntensetFieldUsbpwrrdyEnumType = true

	// RegisterIntensetFieldUsbpwrrdyEnumSet Enable
	RegisterIntensetFieldUsbpwrrdyEnumSet RegisterIntensetFieldUsbpwrrdyEnumType = true

	RegisterIntensetFieldUsbpwrrdyShift = 9
	RegisterIntensetFieldUsbpwrrdyMask  = 0x200
)

// GetUsbpwrrdy Write '1' to enable interrupt for event USBPWRRDY
func (r *RegisterIntensetType) GetUsbpwrrdy() RegisterIntensetFieldUsbpwrrdyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldUsbpwrrdyMask) != 0
}

// SetUsbpwrrdy Write '1' to enable interrupt for event USBPWRRDY
func (r *RegisterIntensetType) SetUsbpwrrdy(value RegisterIntensetFieldUsbpwrrdyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldUsbpwrrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldUsbpwrrdyMask)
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

type RegisterIntenclrFieldPofwarnEnumType bool

const (
	// RegisterIntenclrFieldPofwarnEnumDisabled Read: Disabled
	RegisterIntenclrFieldPofwarnEnumDisabled RegisterIntenclrFieldPofwarnEnumType = false

	// RegisterIntenclrFieldPofwarnEnumEnabled Read: Enabled
	RegisterIntenclrFieldPofwarnEnumEnabled RegisterIntenclrFieldPofwarnEnumType = true

	// RegisterIntenclrFieldPofwarnEnumClear Disable
	RegisterIntenclrFieldPofwarnEnumClear RegisterIntenclrFieldPofwarnEnumType = true

	RegisterIntenclrFieldPofwarnShift = 2
	RegisterIntenclrFieldPofwarnMask  = 0x4
)

// GetPofwarn Write '1' to disable interrupt for event POFWARN
func (r *RegisterIntenclrType) GetPofwarn() RegisterIntenclrFieldPofwarnEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldPofwarnMask) != 0
}

// SetPofwarn Write '1' to disable interrupt for event POFWARN
func (r *RegisterIntenclrType) SetPofwarn(value RegisterIntenclrFieldPofwarnEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldPofwarnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldPofwarnMask)
	}
}

type RegisterIntenclrFieldSleepenterEnumType bool

const (
	// RegisterIntenclrFieldSleepenterEnumDisabled Read: Disabled
	RegisterIntenclrFieldSleepenterEnumDisabled RegisterIntenclrFieldSleepenterEnumType = false

	// RegisterIntenclrFieldSleepenterEnumEnabled Read: Enabled
	RegisterIntenclrFieldSleepenterEnumEnabled RegisterIntenclrFieldSleepenterEnumType = true

	// RegisterIntenclrFieldSleepenterEnumClear Disable
	RegisterIntenclrFieldSleepenterEnumClear RegisterIntenclrFieldSleepenterEnumType = true

	RegisterIntenclrFieldSleepenterShift = 5
	RegisterIntenclrFieldSleepenterMask  = 0x20
)

// GetSleepenter Write '1' to disable interrupt for event SLEEPENTER
func (r *RegisterIntenclrType) GetSleepenter() RegisterIntenclrFieldSleepenterEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldSleepenterMask) != 0
}

// SetSleepenter Write '1' to disable interrupt for event SLEEPENTER
func (r *RegisterIntenclrType) SetSleepenter(value RegisterIntenclrFieldSleepenterEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldSleepenterMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldSleepenterMask)
	}
}

type RegisterIntenclrFieldSleepexitEnumType bool

const (
	// RegisterIntenclrFieldSleepexitEnumDisabled Read: Disabled
	RegisterIntenclrFieldSleepexitEnumDisabled RegisterIntenclrFieldSleepexitEnumType = false

	// RegisterIntenclrFieldSleepexitEnumEnabled Read: Enabled
	RegisterIntenclrFieldSleepexitEnumEnabled RegisterIntenclrFieldSleepexitEnumType = true

	// RegisterIntenclrFieldSleepexitEnumClear Disable
	RegisterIntenclrFieldSleepexitEnumClear RegisterIntenclrFieldSleepexitEnumType = true

	RegisterIntenclrFieldSleepexitShift = 6
	RegisterIntenclrFieldSleepexitMask  = 0x40
)

// GetSleepexit Write '1' to disable interrupt for event SLEEPEXIT
func (r *RegisterIntenclrType) GetSleepexit() RegisterIntenclrFieldSleepexitEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldSleepexitMask) != 0
}

// SetSleepexit Write '1' to disable interrupt for event SLEEPEXIT
func (r *RegisterIntenclrType) SetSleepexit(value RegisterIntenclrFieldSleepexitEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldSleepexitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldSleepexitMask)
	}
}

type RegisterIntenclrFieldUsbdetectedEnumType bool

const (
	// RegisterIntenclrFieldUsbdetectedEnumDisabled Read: Disabled
	RegisterIntenclrFieldUsbdetectedEnumDisabled RegisterIntenclrFieldUsbdetectedEnumType = false

	// RegisterIntenclrFieldUsbdetectedEnumEnabled Read: Enabled
	RegisterIntenclrFieldUsbdetectedEnumEnabled RegisterIntenclrFieldUsbdetectedEnumType = true

	// RegisterIntenclrFieldUsbdetectedEnumClear Disable
	RegisterIntenclrFieldUsbdetectedEnumClear RegisterIntenclrFieldUsbdetectedEnumType = true

	RegisterIntenclrFieldUsbdetectedShift = 7
	RegisterIntenclrFieldUsbdetectedMask  = 0x80
)

// GetUsbdetected Write '1' to disable interrupt for event USBDETECTED
func (r *RegisterIntenclrType) GetUsbdetected() RegisterIntenclrFieldUsbdetectedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldUsbdetectedMask) != 0
}

// SetUsbdetected Write '1' to disable interrupt for event USBDETECTED
func (r *RegisterIntenclrType) SetUsbdetected(value RegisterIntenclrFieldUsbdetectedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldUsbdetectedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldUsbdetectedMask)
	}
}

type RegisterIntenclrFieldUsbremovedEnumType bool

const (
	// RegisterIntenclrFieldUsbremovedEnumDisabled Read: Disabled
	RegisterIntenclrFieldUsbremovedEnumDisabled RegisterIntenclrFieldUsbremovedEnumType = false

	// RegisterIntenclrFieldUsbremovedEnumEnabled Read: Enabled
	RegisterIntenclrFieldUsbremovedEnumEnabled RegisterIntenclrFieldUsbremovedEnumType = true

	// RegisterIntenclrFieldUsbremovedEnumClear Disable
	RegisterIntenclrFieldUsbremovedEnumClear RegisterIntenclrFieldUsbremovedEnumType = true

	RegisterIntenclrFieldUsbremovedShift = 8
	RegisterIntenclrFieldUsbremovedMask  = 0x100
)

// GetUsbremoved Write '1' to disable interrupt for event USBREMOVED
func (r *RegisterIntenclrType) GetUsbremoved() RegisterIntenclrFieldUsbremovedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldUsbremovedMask) != 0
}

// SetUsbremoved Write '1' to disable interrupt for event USBREMOVED
func (r *RegisterIntenclrType) SetUsbremoved(value RegisterIntenclrFieldUsbremovedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldUsbremovedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldUsbremovedMask)
	}
}

type RegisterIntenclrFieldUsbpwrrdyEnumType bool

const (
	// RegisterIntenclrFieldUsbpwrrdyEnumDisabled Read: Disabled
	RegisterIntenclrFieldUsbpwrrdyEnumDisabled RegisterIntenclrFieldUsbpwrrdyEnumType = false

	// RegisterIntenclrFieldUsbpwrrdyEnumEnabled Read: Enabled
	RegisterIntenclrFieldUsbpwrrdyEnumEnabled RegisterIntenclrFieldUsbpwrrdyEnumType = true

	// RegisterIntenclrFieldUsbpwrrdyEnumClear Disable
	RegisterIntenclrFieldUsbpwrrdyEnumClear RegisterIntenclrFieldUsbpwrrdyEnumType = true

	RegisterIntenclrFieldUsbpwrrdyShift = 9
	RegisterIntenclrFieldUsbpwrrdyMask  = 0x200
)

// GetUsbpwrrdy Write '1' to disable interrupt for event USBPWRRDY
func (r *RegisterIntenclrType) GetUsbpwrrdy() RegisterIntenclrFieldUsbpwrrdyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldUsbpwrrdyMask) != 0
}

// SetUsbpwrrdy Write '1' to disable interrupt for event USBPWRRDY
func (r *RegisterIntenclrType) SetUsbpwrrdy(value RegisterIntenclrFieldUsbpwrrdyEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldUsbpwrrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldUsbpwrrdyMask)
	}
}

// RegisterResetreasType Reset reason
type RegisterResetreasType uint32

func (r *RegisterResetreasType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterResetreasType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterResetreasType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterResetreasType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterResetreasType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterResetreasFieldResetpinEnumType bool

const (
	// RegisterResetreasFieldResetpinEnumNotdetected Not detected
	RegisterResetreasFieldResetpinEnumNotdetected RegisterResetreasFieldResetpinEnumType = false

	// RegisterResetreasFieldResetpinEnumDetected Detected
	RegisterResetreasFieldResetpinEnumDetected RegisterResetreasFieldResetpinEnumType = true

	RegisterResetreasFieldResetpinShift = 0
	RegisterResetreasFieldResetpinMask  = 0x1
)

// GetResetpin Reset from pin-reset detected
func (r *RegisterResetreasType) GetResetpin() RegisterResetreasFieldResetpinEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetreasFieldResetpinMask) != 0
}

// SetResetpin Reset from pin-reset detected
func (r *RegisterResetreasType) SetResetpin(value RegisterResetreasFieldResetpinEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetreasFieldResetpinMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetreasFieldResetpinMask)
	}
}

type RegisterResetreasFieldDogEnumType bool

const (
	// RegisterResetreasFieldDogEnumNotdetected Not detected
	RegisterResetreasFieldDogEnumNotdetected RegisterResetreasFieldDogEnumType = false

	// RegisterResetreasFieldDogEnumDetected Detected
	RegisterResetreasFieldDogEnumDetected RegisterResetreasFieldDogEnumType = true

	RegisterResetreasFieldDogShift = 1
	RegisterResetreasFieldDogMask  = 0x2
)

// GetDog Reset from watchdog detected
func (r *RegisterResetreasType) GetDog() RegisterResetreasFieldDogEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetreasFieldDogMask) != 0
}

// SetDog Reset from watchdog detected
func (r *RegisterResetreasType) SetDog(value RegisterResetreasFieldDogEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetreasFieldDogMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetreasFieldDogMask)
	}
}

type RegisterResetreasFieldSreqEnumType bool

const (
	// RegisterResetreasFieldSreqEnumNotdetected Not detected
	RegisterResetreasFieldSreqEnumNotdetected RegisterResetreasFieldSreqEnumType = false

	// RegisterResetreasFieldSreqEnumDetected Detected
	RegisterResetreasFieldSreqEnumDetected RegisterResetreasFieldSreqEnumType = true

	RegisterResetreasFieldSreqShift = 2
	RegisterResetreasFieldSreqMask  = 0x4
)

// GetSreq Reset from soft reset detected
func (r *RegisterResetreasType) GetSreq() RegisterResetreasFieldSreqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetreasFieldSreqMask) != 0
}

// SetSreq Reset from soft reset detected
func (r *RegisterResetreasType) SetSreq(value RegisterResetreasFieldSreqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetreasFieldSreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetreasFieldSreqMask)
	}
}

type RegisterResetreasFieldLockupEnumType bool

const (
	// RegisterResetreasFieldLockupEnumNotdetected Not detected
	RegisterResetreasFieldLockupEnumNotdetected RegisterResetreasFieldLockupEnumType = false

	// RegisterResetreasFieldLockupEnumDetected Detected
	RegisterResetreasFieldLockupEnumDetected RegisterResetreasFieldLockupEnumType = true

	RegisterResetreasFieldLockupShift = 3
	RegisterResetreasFieldLockupMask  = 0x8
)

// GetLockup Reset from CPU lock-up detected
func (r *RegisterResetreasType) GetLockup() RegisterResetreasFieldLockupEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetreasFieldLockupMask) != 0
}

// SetLockup Reset from CPU lock-up detected
func (r *RegisterResetreasType) SetLockup(value RegisterResetreasFieldLockupEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetreasFieldLockupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetreasFieldLockupMask)
	}
}

type RegisterResetreasFieldOffEnumType bool

const (
	// RegisterResetreasFieldOffEnumNotdetected Not detected
	RegisterResetreasFieldOffEnumNotdetected RegisterResetreasFieldOffEnumType = false

	// RegisterResetreasFieldOffEnumDetected Detected
	RegisterResetreasFieldOffEnumDetected RegisterResetreasFieldOffEnumType = true

	RegisterResetreasFieldOffShift = 16
	RegisterResetreasFieldOffMask  = 0x10000
)

// GetOff Reset due to wake up from System OFF mode when wakeup is triggered from DETECT signal from GPIO
func (r *RegisterResetreasType) GetOff() RegisterResetreasFieldOffEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetreasFieldOffMask) != 0
}

// SetOff Reset due to wake up from System OFF mode when wakeup is triggered from DETECT signal from GPIO
func (r *RegisterResetreasType) SetOff(value RegisterResetreasFieldOffEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetreasFieldOffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetreasFieldOffMask)
	}
}

type RegisterResetreasFieldLpcompEnumType bool

const (
	// RegisterResetreasFieldLpcompEnumNotdetected Not detected
	RegisterResetreasFieldLpcompEnumNotdetected RegisterResetreasFieldLpcompEnumType = false

	// RegisterResetreasFieldLpcompEnumDetected Detected
	RegisterResetreasFieldLpcompEnumDetected RegisterResetreasFieldLpcompEnumType = true

	RegisterResetreasFieldLpcompShift = 17
	RegisterResetreasFieldLpcompMask  = 0x20000
)

// GetLpcomp Reset due to wake up from System OFF mode when wakeup is triggered from ANADETECT signal from LPCOMP
func (r *RegisterResetreasType) GetLpcomp() RegisterResetreasFieldLpcompEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetreasFieldLpcompMask) != 0
}

// SetLpcomp Reset due to wake up from System OFF mode when wakeup is triggered from ANADETECT signal from LPCOMP
func (r *RegisterResetreasType) SetLpcomp(value RegisterResetreasFieldLpcompEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetreasFieldLpcompMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetreasFieldLpcompMask)
	}
}

type RegisterResetreasFieldDifEnumType bool

const (
	// RegisterResetreasFieldDifEnumNotdetected Not detected
	RegisterResetreasFieldDifEnumNotdetected RegisterResetreasFieldDifEnumType = false

	// RegisterResetreasFieldDifEnumDetected Detected
	RegisterResetreasFieldDifEnumDetected RegisterResetreasFieldDifEnumType = true

	RegisterResetreasFieldDifShift = 18
	RegisterResetreasFieldDifMask  = 0x40000
)

// GetDif Reset due to wake up from System OFF mode when wakeup is triggered from entering into debug interface mode
func (r *RegisterResetreasType) GetDif() RegisterResetreasFieldDifEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetreasFieldDifMask) != 0
}

// SetDif Reset due to wake up from System OFF mode when wakeup is triggered from entering into debug interface mode
func (r *RegisterResetreasType) SetDif(value RegisterResetreasFieldDifEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetreasFieldDifMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetreasFieldDifMask)
	}
}

type RegisterResetreasFieldNfcEnumType bool

const (
	// RegisterResetreasFieldNfcEnumNotdetected Not detected
	RegisterResetreasFieldNfcEnumNotdetected RegisterResetreasFieldNfcEnumType = false

	// RegisterResetreasFieldNfcEnumDetected Detected
	RegisterResetreasFieldNfcEnumDetected RegisterResetreasFieldNfcEnumType = true

	RegisterResetreasFieldNfcShift = 19
	RegisterResetreasFieldNfcMask  = 0x80000
)

// GetNfc Reset due to wake up from System OFF mode by NFC field detect
func (r *RegisterResetreasType) GetNfc() RegisterResetreasFieldNfcEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetreasFieldNfcMask) != 0
}

// SetNfc Reset due to wake up from System OFF mode by NFC field detect
func (r *RegisterResetreasType) SetNfc(value RegisterResetreasFieldNfcEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetreasFieldNfcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetreasFieldNfcMask)
	}
}

type RegisterResetreasFieldVbusEnumType bool

const (
	// RegisterResetreasFieldVbusEnumNotdetected Not detected
	RegisterResetreasFieldVbusEnumNotdetected RegisterResetreasFieldVbusEnumType = false

	// RegisterResetreasFieldVbusEnumDetected Detected
	RegisterResetreasFieldVbusEnumDetected RegisterResetreasFieldVbusEnumType = true

	RegisterResetreasFieldVbusShift = 20
	RegisterResetreasFieldVbusMask  = 0x100000
)

// GetVbus Reset due to wake up from System OFF mode by VBUS rising into valid range
func (r *RegisterResetreasType) GetVbus() RegisterResetreasFieldVbusEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetreasFieldVbusMask) != 0
}

// SetVbus Reset due to wake up from System OFF mode by VBUS rising into valid range
func (r *RegisterResetreasType) SetVbus(value RegisterResetreasFieldVbusEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetreasFieldVbusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetreasFieldVbusMask)
	}
}

// RegisterRamstatusType Deprecated register - RAM status register
type RegisterRamstatusType uint32

func (r *RegisterRamstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRamstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRamstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRamstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRamstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRamstatusFieldRamblock0EnumType bool

const (
	// RegisterRamstatusFieldRamblock0EnumOff Off
	RegisterRamstatusFieldRamblock0EnumOff RegisterRamstatusFieldRamblock0EnumType = false

	// RegisterRamstatusFieldRamblock0EnumOn On
	RegisterRamstatusFieldRamblock0EnumOn RegisterRamstatusFieldRamblock0EnumType = true

	RegisterRamstatusFieldRamblock0Shift = 0
	RegisterRamstatusFieldRamblock0Mask  = 0x1
)

// GetRamblock0 RAM block 0 is on or off/powering up
func (r *RegisterRamstatusType) GetRamblock0() RegisterRamstatusFieldRamblock0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRamstatusFieldRamblock0Mask) != 0
}

type RegisterRamstatusFieldRamblock1EnumType bool

const (
	// RegisterRamstatusFieldRamblock1EnumOff Off
	RegisterRamstatusFieldRamblock1EnumOff RegisterRamstatusFieldRamblock1EnumType = false

	// RegisterRamstatusFieldRamblock1EnumOn On
	RegisterRamstatusFieldRamblock1EnumOn RegisterRamstatusFieldRamblock1EnumType = true

	RegisterRamstatusFieldRamblock1Shift = 1
	RegisterRamstatusFieldRamblock1Mask  = 0x2
)

// GetRamblock1 RAM block 1 is on or off/powering up
func (r *RegisterRamstatusType) GetRamblock1() RegisterRamstatusFieldRamblock1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRamstatusFieldRamblock1Mask) != 0
}

type RegisterRamstatusFieldRamblock2EnumType bool

const (
	// RegisterRamstatusFieldRamblock2EnumOff Off
	RegisterRamstatusFieldRamblock2EnumOff RegisterRamstatusFieldRamblock2EnumType = false

	// RegisterRamstatusFieldRamblock2EnumOn On
	RegisterRamstatusFieldRamblock2EnumOn RegisterRamstatusFieldRamblock2EnumType = true

	RegisterRamstatusFieldRamblock2Shift = 2
	RegisterRamstatusFieldRamblock2Mask  = 0x4
)

// GetRamblock2 RAM block 2 is on or off/powering up
func (r *RegisterRamstatusType) GetRamblock2() RegisterRamstatusFieldRamblock2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRamstatusFieldRamblock2Mask) != 0
}

type RegisterRamstatusFieldRamblock3EnumType bool

const (
	// RegisterRamstatusFieldRamblock3EnumOff Off
	RegisterRamstatusFieldRamblock3EnumOff RegisterRamstatusFieldRamblock3EnumType = false

	// RegisterRamstatusFieldRamblock3EnumOn On
	RegisterRamstatusFieldRamblock3EnumOn RegisterRamstatusFieldRamblock3EnumType = true

	RegisterRamstatusFieldRamblock3Shift = 3
	RegisterRamstatusFieldRamblock3Mask  = 0x8
)

// GetRamblock3 RAM block 3 is on or off/powering up
func (r *RegisterRamstatusType) GetRamblock3() RegisterRamstatusFieldRamblock3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRamstatusFieldRamblock3Mask) != 0
}

// RegisterUsbregstatusType USB supply status
type RegisterUsbregstatusType uint32

func (r *RegisterUsbregstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsbregstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsbregstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsbregstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsbregstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterUsbregstatusFieldVbusdetectEnumType bool

const (
	// RegisterUsbregstatusFieldVbusdetectEnumNovbus VBUS voltage below valid threshold
	RegisterUsbregstatusFieldVbusdetectEnumNovbus RegisterUsbregstatusFieldVbusdetectEnumType = false

	// RegisterUsbregstatusFieldVbusdetectEnumVbuspresent VBUS voltage above valid threshold
	RegisterUsbregstatusFieldVbusdetectEnumVbuspresent RegisterUsbregstatusFieldVbusdetectEnumType = true

	RegisterUsbregstatusFieldVbusdetectShift = 0
	RegisterUsbregstatusFieldVbusdetectMask  = 0x1
)

// GetVbusdetect VBUS input detection status (USBDETECTED and USBREMOVED events are derived from this information)
func (r *RegisterUsbregstatusType) GetVbusdetect() RegisterUsbregstatusFieldVbusdetectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbregstatusFieldVbusdetectMask) != 0
}

type RegisterUsbregstatusFieldOutputrdyEnumType bool

const (
	// RegisterUsbregstatusFieldOutputrdyEnumNotready USBREG output settling time not elapsed
	RegisterUsbregstatusFieldOutputrdyEnumNotready RegisterUsbregstatusFieldOutputrdyEnumType = false

	// RegisterUsbregstatusFieldOutputrdyEnumReady USBREG output settling time elapsed (same information as USBPWRRDY event)
	RegisterUsbregstatusFieldOutputrdyEnumReady RegisterUsbregstatusFieldOutputrdyEnumType = true

	RegisterUsbregstatusFieldOutputrdyShift = 1
	RegisterUsbregstatusFieldOutputrdyMask  = 0x2
)

// GetOutputrdy USB supply output settling time elapsed
func (r *RegisterUsbregstatusType) GetOutputrdy() RegisterUsbregstatusFieldOutputrdyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbregstatusFieldOutputrdyMask) != 0
}

// RegisterSystemoffType System OFF register
type RegisterSystemoffType uint32

func (r *RegisterSystemoffType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSystemoffType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSystemoffType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSystemoffType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSystemoffType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSystemoffFieldSystemoffEnumType bool

const (
	// RegisterSystemoffFieldSystemoffEnumEnter Enable System OFF mode
	RegisterSystemoffFieldSystemoffEnumEnter RegisterSystemoffFieldSystemoffEnumType = true

	RegisterSystemoffFieldSystemoffShift = 0
	RegisterSystemoffFieldSystemoffMask  = 0x1
)

// SetSystemoff Enable System OFF mode
func (r *RegisterSystemoffType) SetSystemoff(value RegisterSystemoffFieldSystemoffEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSystemoffFieldSystemoffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSystemoffFieldSystemoffMask)
	}
}

// RegisterPofconType Power-fail comparator configuration
type RegisterPofconType uint32

func (r *RegisterPofconType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPofconType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPofconType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPofconType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPofconType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPofconFieldPofEnumType bool

const (
	// RegisterPofconFieldPofEnumDisabled Disable
	RegisterPofconFieldPofEnumDisabled RegisterPofconFieldPofEnumType = false

	// RegisterPofconFieldPofEnumEnabled Enable
	RegisterPofconFieldPofEnumEnabled RegisterPofconFieldPofEnumType = true

	RegisterPofconFieldPofShift = 0
	RegisterPofconFieldPofMask  = 0x1
)

// GetPof Enable or disable power failure warning
func (r *RegisterPofconType) GetPof() RegisterPofconFieldPofEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPofconFieldPofMask) != 0
}

// SetPof Enable or disable power failure warning
func (r *RegisterPofconType) SetPof(value RegisterPofconFieldPofEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPofconFieldPofMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPofconFieldPofMask)
	}
}

type RegisterPofconFieldThresholdEnumType uint8

const (
	// RegisterPofconFieldThresholdEnumV17 Set threshold to 1.7 V
	RegisterPofconFieldThresholdEnumV17 RegisterPofconFieldThresholdEnumType = 0x4

	// RegisterPofconFieldThresholdEnumV18 Set threshold to 1.8 V
	RegisterPofconFieldThresholdEnumV18 RegisterPofconFieldThresholdEnumType = 0x5

	// RegisterPofconFieldThresholdEnumV19 Set threshold to 1.9 V
	RegisterPofconFieldThresholdEnumV19 RegisterPofconFieldThresholdEnumType = 0x6

	// RegisterPofconFieldThresholdEnumV20 Set threshold to 2.0 V
	RegisterPofconFieldThresholdEnumV20 RegisterPofconFieldThresholdEnumType = 0x7

	// RegisterPofconFieldThresholdEnumV21 Set threshold to 2.1 V
	RegisterPofconFieldThresholdEnumV21 RegisterPofconFieldThresholdEnumType = 0x8

	// RegisterPofconFieldThresholdEnumV22 Set threshold to 2.2 V
	RegisterPofconFieldThresholdEnumV22 RegisterPofconFieldThresholdEnumType = 0x9

	// RegisterPofconFieldThresholdEnumV23 Set threshold to 2.3 V
	RegisterPofconFieldThresholdEnumV23 RegisterPofconFieldThresholdEnumType = 0xa

	// RegisterPofconFieldThresholdEnumV24 Set threshold to 2.4 V
	RegisterPofconFieldThresholdEnumV24 RegisterPofconFieldThresholdEnumType = 0xb

	// RegisterPofconFieldThresholdEnumV25 Set threshold to 2.5 V
	RegisterPofconFieldThresholdEnumV25 RegisterPofconFieldThresholdEnumType = 0xc

	// RegisterPofconFieldThresholdEnumV26 Set threshold to 2.6 V
	RegisterPofconFieldThresholdEnumV26 RegisterPofconFieldThresholdEnumType = 0xd

	// RegisterPofconFieldThresholdEnumV27 Set threshold to 2.7 V
	RegisterPofconFieldThresholdEnumV27 RegisterPofconFieldThresholdEnumType = 0xe

	// RegisterPofconFieldThresholdEnumV28 Set threshold to 2.8 V
	RegisterPofconFieldThresholdEnumV28 RegisterPofconFieldThresholdEnumType = 0xf

	RegisterPofconFieldThresholdShift = 1
	RegisterPofconFieldThresholdMask  = 0x1e
)

// GetThreshold Power-fail comparator threshold setting. This setting applies both for normal voltage mode (supply connected to both VDD and VDDH) and high voltage mode (supply connected to VDDH only). Values 0-3 set threshold below 1.7 V and should not be used as brown out detection will be activated before power failure warning on such low voltages.
func (r *RegisterPofconType) GetThreshold() RegisterPofconFieldThresholdEnumType {
	return RegisterPofconFieldThresholdEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPofconFieldThresholdMask) >> RegisterPofconFieldThresholdShift)
}

// SetThreshold Power-fail comparator threshold setting. This setting applies both for normal voltage mode (supply connected to both VDD and VDDH) and high voltage mode (supply connected to VDDH only). Values 0-3 set threshold below 1.7 V and should not be used as brown out detection will be activated before power failure warning on such low voltages.
func (r *RegisterPofconType) SetThreshold(value RegisterPofconFieldThresholdEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPofconFieldThresholdMask)|(uint32(value)<<RegisterPofconFieldThresholdShift))
}

type RegisterPofconFieldThresholdvddhEnumType uint8

const (
	// RegisterPofconFieldThresholdvddhEnumV27 Set threshold to 2.7 V
	RegisterPofconFieldThresholdvddhEnumV27 RegisterPofconFieldThresholdvddhEnumType = 0x0

	// RegisterPofconFieldThresholdvddhEnumV28 Set threshold to 2.8 V
	RegisterPofconFieldThresholdvddhEnumV28 RegisterPofconFieldThresholdvddhEnumType = 0x1

	// RegisterPofconFieldThresholdvddhEnumV29 Set threshold to 2.9 V
	RegisterPofconFieldThresholdvddhEnumV29 RegisterPofconFieldThresholdvddhEnumType = 0x2

	// RegisterPofconFieldThresholdvddhEnumV30 Set threshold to 3.0 V
	RegisterPofconFieldThresholdvddhEnumV30 RegisterPofconFieldThresholdvddhEnumType = 0x3

	// RegisterPofconFieldThresholdvddhEnumV31 Set threshold to 3.1 V
	RegisterPofconFieldThresholdvddhEnumV31 RegisterPofconFieldThresholdvddhEnumType = 0x4

	// RegisterPofconFieldThresholdvddhEnumV32 Set threshold to 3.2 V
	RegisterPofconFieldThresholdvddhEnumV32 RegisterPofconFieldThresholdvddhEnumType = 0x5

	// RegisterPofconFieldThresholdvddhEnumV33 Set threshold to 3.3 V
	RegisterPofconFieldThresholdvddhEnumV33 RegisterPofconFieldThresholdvddhEnumType = 0x6

	// RegisterPofconFieldThresholdvddhEnumV34 Set threshold to 3.4 V
	RegisterPofconFieldThresholdvddhEnumV34 RegisterPofconFieldThresholdvddhEnumType = 0x7

	// RegisterPofconFieldThresholdvddhEnumV35 Set threshold to 3.5 V
	RegisterPofconFieldThresholdvddhEnumV35 RegisterPofconFieldThresholdvddhEnumType = 0x8

	// RegisterPofconFieldThresholdvddhEnumV36 Set threshold to 3.6 V
	RegisterPofconFieldThresholdvddhEnumV36 RegisterPofconFieldThresholdvddhEnumType = 0x9

	// RegisterPofconFieldThresholdvddhEnumV37 Set threshold to 3.7 V
	RegisterPofconFieldThresholdvddhEnumV37 RegisterPofconFieldThresholdvddhEnumType = 0xa

	// RegisterPofconFieldThresholdvddhEnumV38 Set threshold to 3.8 V
	RegisterPofconFieldThresholdvddhEnumV38 RegisterPofconFieldThresholdvddhEnumType = 0xb

	// RegisterPofconFieldThresholdvddhEnumV39 Set threshold to 3.9 V
	RegisterPofconFieldThresholdvddhEnumV39 RegisterPofconFieldThresholdvddhEnumType = 0xc

	// RegisterPofconFieldThresholdvddhEnumV40 Set threshold to 4.0 V
	RegisterPofconFieldThresholdvddhEnumV40 RegisterPofconFieldThresholdvddhEnumType = 0xd

	// RegisterPofconFieldThresholdvddhEnumV41 Set threshold to 4.1 V
	RegisterPofconFieldThresholdvddhEnumV41 RegisterPofconFieldThresholdvddhEnumType = 0xe

	// RegisterPofconFieldThresholdvddhEnumV42 Set threshold to 4.2 V
	RegisterPofconFieldThresholdvddhEnumV42 RegisterPofconFieldThresholdvddhEnumType = 0xf

	RegisterPofconFieldThresholdvddhShift = 8
	RegisterPofconFieldThresholdvddhMask  = 0xf00
)

// GetThresholdvddh Power-fail comparator threshold setting for high voltage mode (supply connected to VDDH only). This setting does not apply for normal voltage mode (supply connected to both VDD and VDDH).
func (r *RegisterPofconType) GetThresholdvddh() RegisterPofconFieldThresholdvddhEnumType {
	return RegisterPofconFieldThresholdvddhEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPofconFieldThresholdvddhMask) >> RegisterPofconFieldThresholdvddhShift)
}

// SetThresholdvddh Power-fail comparator threshold setting for high voltage mode (supply connected to VDDH only). This setting does not apply for normal voltage mode (supply connected to both VDD and VDDH).
func (r *RegisterPofconType) SetThresholdvddh(value RegisterPofconFieldThresholdvddhEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPofconFieldThresholdvddhMask)|(uint32(value)<<RegisterPofconFieldThresholdvddhShift))
}

// RegisterGpregretType General purpose retention register
type RegisterGpregretType uint32

func (r *RegisterGpregretType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpregretType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpregretType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpregretType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpregretType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpregretFieldGpregretShift = 0
	RegisterGpregretFieldGpregretMask  = 0xff
)

// GetGpregret General purpose retention register
func (r *RegisterGpregretType) GetGpregret() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpregretFieldGpregretMask) >> RegisterGpregretFieldGpregretShift)
}

// SetGpregret General purpose retention register
func (r *RegisterGpregretType) SetGpregret(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpregretFieldGpregretMask)|(uint32(value)<<RegisterGpregretFieldGpregretShift))
}

// RegisterGpregret2Type General purpose retention register
type RegisterGpregret2Type uint32

func (r *RegisterGpregret2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpregret2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpregret2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpregret2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpregret2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpregret2FieldGpregretShift = 0
	RegisterGpregret2FieldGpregretMask  = 0xff
)

// GetGpregret General purpose retention register
func (r *RegisterGpregret2Type) GetGpregret() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpregret2FieldGpregretMask) >> RegisterGpregret2FieldGpregretShift)
}

// SetGpregret General purpose retention register
func (r *RegisterGpregret2Type) SetGpregret(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpregret2FieldGpregretMask)|(uint32(value)<<RegisterGpregret2FieldGpregretShift))
}

// RegisterDcdcenType Enable DC/DC converter for REG1 stage
type RegisterDcdcenType uint32

func (r *RegisterDcdcenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcdcenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcdcenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcdcenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcdcenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterDcdcenFieldDcdcenEnumType bool

const (
	// RegisterDcdcenFieldDcdcenEnumDisabled Disable
	RegisterDcdcenFieldDcdcenEnumDisabled RegisterDcdcenFieldDcdcenEnumType = false

	// RegisterDcdcenFieldDcdcenEnumEnabled Enable
	RegisterDcdcenFieldDcdcenEnumEnabled RegisterDcdcenFieldDcdcenEnumType = true

	RegisterDcdcenFieldDcdcenShift = 0
	RegisterDcdcenFieldDcdcenMask  = 0x1
)

// GetDcdcen Enable DC/DC converter for REG1 stage.
func (r *RegisterDcdcenType) GetDcdcen() RegisterDcdcenFieldDcdcenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcdcenFieldDcdcenMask) != 0
}

// SetDcdcen Enable DC/DC converter for REG1 stage.
func (r *RegisterDcdcenType) SetDcdcen(value RegisterDcdcenFieldDcdcenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcdcenFieldDcdcenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcdcenFieldDcdcenMask)
	}
}

// RegisterDcdcen0Type Enable DC/DC converter for REG0 stage
type RegisterDcdcen0Type uint32

func (r *RegisterDcdcen0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcdcen0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcdcen0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcdcen0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcdcen0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterDcdcen0FieldDcdcenEnumType bool

const (
	// RegisterDcdcen0FieldDcdcenEnumDisabled Disable
	RegisterDcdcen0FieldDcdcenEnumDisabled RegisterDcdcen0FieldDcdcenEnumType = false

	// RegisterDcdcen0FieldDcdcenEnumEnabled Enable
	RegisterDcdcen0FieldDcdcenEnumEnabled RegisterDcdcen0FieldDcdcenEnumType = true

	RegisterDcdcen0FieldDcdcenShift = 0
	RegisterDcdcen0FieldDcdcenMask  = 0x1
)

// GetDcdcen Enable DC/DC converter for REG0 stage.
func (r *RegisterDcdcen0Type) GetDcdcen() RegisterDcdcen0FieldDcdcenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcdcen0FieldDcdcenMask) != 0
}

// SetDcdcen Enable DC/DC converter for REG0 stage.
func (r *RegisterDcdcen0Type) SetDcdcen(value RegisterDcdcen0FieldDcdcenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcdcen0FieldDcdcenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcdcen0FieldDcdcenMask)
	}
}

// RegisterMainregstatusType Main supply status
type RegisterMainregstatusType uint32

func (r *RegisterMainregstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMainregstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMainregstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMainregstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMainregstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMainregstatusFieldMainregstatusEnumType bool

const (
	// RegisterMainregstatusFieldMainregstatusEnumNormal Normal voltage mode. Voltage supplied on VDD.
	RegisterMainregstatusFieldMainregstatusEnumNormal RegisterMainregstatusFieldMainregstatusEnumType = false

	// RegisterMainregstatusFieldMainregstatusEnumHigh High voltage mode. Voltage supplied on VDDH.
	RegisterMainregstatusFieldMainregstatusEnumHigh RegisterMainregstatusFieldMainregstatusEnumType = true

	RegisterMainregstatusFieldMainregstatusShift = 0
	RegisterMainregstatusFieldMainregstatusMask  = 0x1
)

// GetMainregstatus Main supply status
func (r *RegisterMainregstatusType) GetMainregstatus() RegisterMainregstatusFieldMainregstatusEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMainregstatusFieldMainregstatusMask) != 0
}

// RegisterPowerType Description cluster: RAMn power control register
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

type RegisterPowerFieldS0powerEnumType bool

const (
	// RegisterPowerFieldS0powerEnumOff Off
	RegisterPowerFieldS0powerEnumOff RegisterPowerFieldS0powerEnumType = false

	// RegisterPowerFieldS0powerEnumOn On
	RegisterPowerFieldS0powerEnumOn RegisterPowerFieldS0powerEnumType = true

	RegisterPowerFieldS0powerShift = 0
	RegisterPowerFieldS0powerMask  = 0x1
)

// GetS0power Keep RAM section S0 on or off in System ON mode.
func (r *RegisterPowerType) GetS0power() RegisterPowerFieldS0powerEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldS0powerMask) != 0
}

// SetS0power Keep RAM section S0 on or off in System ON mode.
func (r *RegisterPowerType) SetS0power(value RegisterPowerFieldS0powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldS0powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldS0powerMask)
	}
}

type RegisterPowerFieldS1powerEnumType bool

const (
	// RegisterPowerFieldS1powerEnumOff Off
	RegisterPowerFieldS1powerEnumOff RegisterPowerFieldS1powerEnumType = false

	// RegisterPowerFieldS1powerEnumOn On
	RegisterPowerFieldS1powerEnumOn RegisterPowerFieldS1powerEnumType = true

	RegisterPowerFieldS1powerShift = 1
	RegisterPowerFieldS1powerMask  = 0x2
)

// GetS1power Keep RAM section S1 on or off in System ON mode.
func (r *RegisterPowerType) GetS1power() RegisterPowerFieldS1powerEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldS1powerMask) != 0
}

// SetS1power Keep RAM section S1 on or off in System ON mode.
func (r *RegisterPowerType) SetS1power(value RegisterPowerFieldS1powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldS1powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldS1powerMask)
	}
}

type RegisterPowerFieldS2powerEnumType bool

const (
	// RegisterPowerFieldS2powerEnumOff Off
	RegisterPowerFieldS2powerEnumOff RegisterPowerFieldS2powerEnumType = false

	// RegisterPowerFieldS2powerEnumOn On
	RegisterPowerFieldS2powerEnumOn RegisterPowerFieldS2powerEnumType = true

	RegisterPowerFieldS2powerShift = 2
	RegisterPowerFieldS2powerMask  = 0x4
)

// GetS2power Keep RAM section S2 on or off in System ON mode.
func (r *RegisterPowerType) GetS2power() RegisterPowerFieldS2powerEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldS2powerMask) != 0
}

// SetS2power Keep RAM section S2 on or off in System ON mode.
func (r *RegisterPowerType) SetS2power(value RegisterPowerFieldS2powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldS2powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldS2powerMask)
	}
}

type RegisterPowerFieldS3powerEnumType bool

const (
	// RegisterPowerFieldS3powerEnumOff Off
	RegisterPowerFieldS3powerEnumOff RegisterPowerFieldS3powerEnumType = false

	// RegisterPowerFieldS3powerEnumOn On
	RegisterPowerFieldS3powerEnumOn RegisterPowerFieldS3powerEnumType = true

	RegisterPowerFieldS3powerShift = 3
	RegisterPowerFieldS3powerMask  = 0x8
)

// GetS3power Keep RAM section S3 on or off in System ON mode.
func (r *RegisterPowerType) GetS3power() RegisterPowerFieldS3powerEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldS3powerMask) != 0
}

// SetS3power Keep RAM section S3 on or off in System ON mode.
func (r *RegisterPowerType) SetS3power(value RegisterPowerFieldS3powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldS3powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldS3powerMask)
	}
}

type RegisterPowerFieldS4powerEnumType bool

const (
	// RegisterPowerFieldS4powerEnumOff Off
	RegisterPowerFieldS4powerEnumOff RegisterPowerFieldS4powerEnumType = false

	// RegisterPowerFieldS4powerEnumOn On
	RegisterPowerFieldS4powerEnumOn RegisterPowerFieldS4powerEnumType = true

	RegisterPowerFieldS4powerShift = 4
	RegisterPowerFieldS4powerMask  = 0x10
)

// GetS4power Keep RAM section S4 on or off in System ON mode.
func (r *RegisterPowerType) GetS4power() RegisterPowerFieldS4powerEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldS4powerMask) != 0
}

// SetS4power Keep RAM section S4 on or off in System ON mode.
func (r *RegisterPowerType) SetS4power(value RegisterPowerFieldS4powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldS4powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldS4powerMask)
	}
}

type RegisterPowerFieldS5powerEnumType bool

const (
	// RegisterPowerFieldS5powerEnumOff Off
	RegisterPowerFieldS5powerEnumOff RegisterPowerFieldS5powerEnumType = false

	// RegisterPowerFieldS5powerEnumOn On
	RegisterPowerFieldS5powerEnumOn RegisterPowerFieldS5powerEnumType = true

	RegisterPowerFieldS5powerShift = 5
	RegisterPowerFieldS5powerMask  = 0x20
)

// GetS5power Keep RAM section S5 on or off in System ON mode.
func (r *RegisterPowerType) GetS5power() RegisterPowerFieldS5powerEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldS5powerMask) != 0
}

// SetS5power Keep RAM section S5 on or off in System ON mode.
func (r *RegisterPowerType) SetS5power(value RegisterPowerFieldS5powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldS5powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldS5powerMask)
	}
}

type RegisterPowerFieldS6powerEnumType bool

const (
	// RegisterPowerFieldS6powerEnumOff Off
	RegisterPowerFieldS6powerEnumOff RegisterPowerFieldS6powerEnumType = false

	// RegisterPowerFieldS6powerEnumOn On
	RegisterPowerFieldS6powerEnumOn RegisterPowerFieldS6powerEnumType = true

	RegisterPowerFieldS6powerShift = 6
	RegisterPowerFieldS6powerMask  = 0x40
)

// GetS6power Keep RAM section S6 on or off in System ON mode.
func (r *RegisterPowerType) GetS6power() RegisterPowerFieldS6powerEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldS6powerMask) != 0
}

// SetS6power Keep RAM section S6 on or off in System ON mode.
func (r *RegisterPowerType) SetS6power(value RegisterPowerFieldS6powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldS6powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldS6powerMask)
	}
}

type RegisterPowerFieldS7powerEnumType bool

const (
	// RegisterPowerFieldS7powerEnumOff Off
	RegisterPowerFieldS7powerEnumOff RegisterPowerFieldS7powerEnumType = false

	// RegisterPowerFieldS7powerEnumOn On
	RegisterPowerFieldS7powerEnumOn RegisterPowerFieldS7powerEnumType = true

	RegisterPowerFieldS7powerShift = 7
	RegisterPowerFieldS7powerMask  = 0x80
)

// GetS7power Keep RAM section S7 on or off in System ON mode.
func (r *RegisterPowerType) GetS7power() RegisterPowerFieldS7powerEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldS7powerMask) != 0
}

// SetS7power Keep RAM section S7 on or off in System ON mode.
func (r *RegisterPowerType) SetS7power(value RegisterPowerFieldS7powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldS7powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldS7powerMask)
	}
}

type RegisterPowerFieldS8powerEnumType bool

const (
	// RegisterPowerFieldS8powerEnumOff Off
	RegisterPowerFieldS8powerEnumOff RegisterPowerFieldS8powerEnumType = false

	// RegisterPowerFieldS8powerEnumOn On
	RegisterPowerFieldS8powerEnumOn RegisterPowerFieldS8powerEnumType = true

	RegisterPowerFieldS8powerShift = 8
	RegisterPowerFieldS8powerMask  = 0x100
)

// GetS8power Keep RAM section S8 on or off in System ON mode.
func (r *RegisterPowerType) GetS8power() RegisterPowerFieldS8powerEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldS8powerMask) != 0
}

// SetS8power Keep RAM section S8 on or off in System ON mode.
func (r *RegisterPowerType) SetS8power(value RegisterPowerFieldS8powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldS8powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldS8powerMask)
	}
}

type RegisterPowerFieldS9powerEnumType bool

const (
	// RegisterPowerFieldS9powerEnumOff Off
	RegisterPowerFieldS9powerEnumOff RegisterPowerFieldS9powerEnumType = false

	// RegisterPowerFieldS9powerEnumOn On
	RegisterPowerFieldS9powerEnumOn RegisterPowerFieldS9powerEnumType = true

	RegisterPowerFieldS9powerShift = 9
	RegisterPowerFieldS9powerMask  = 0x200
)

// GetS9power Keep RAM section S9 on or off in System ON mode.
func (r *RegisterPowerType) GetS9power() RegisterPowerFieldS9powerEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldS9powerMask) != 0
}

// SetS9power Keep RAM section S9 on or off in System ON mode.
func (r *RegisterPowerType) SetS9power(value RegisterPowerFieldS9powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldS9powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldS9powerMask)
	}
}

type RegisterPowerFieldS10powerEnumType bool

const (
	// RegisterPowerFieldS10powerEnumOff Off
	RegisterPowerFieldS10powerEnumOff RegisterPowerFieldS10powerEnumType = false

	// RegisterPowerFieldS10powerEnumOn On
	RegisterPowerFieldS10powerEnumOn RegisterPowerFieldS10powerEnumType = true

	RegisterPowerFieldS10powerShift = 10
	RegisterPowerFieldS10powerMask  = 0x400
)

// GetS10power Keep RAM section S10 on or off in System ON mode.
func (r *RegisterPowerType) GetS10power() RegisterPowerFieldS10powerEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldS10powerMask) != 0
}

// SetS10power Keep RAM section S10 on or off in System ON mode.
func (r *RegisterPowerType) SetS10power(value RegisterPowerFieldS10powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldS10powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldS10powerMask)
	}
}

type RegisterPowerFieldS11powerEnumType bool

const (
	// RegisterPowerFieldS11powerEnumOff Off
	RegisterPowerFieldS11powerEnumOff RegisterPowerFieldS11powerEnumType = false

	// RegisterPowerFieldS11powerEnumOn On
	RegisterPowerFieldS11powerEnumOn RegisterPowerFieldS11powerEnumType = true

	RegisterPowerFieldS11powerShift = 11
	RegisterPowerFieldS11powerMask  = 0x800
)

// GetS11power Keep RAM section S11 on or off in System ON mode.
func (r *RegisterPowerType) GetS11power() RegisterPowerFieldS11powerEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldS11powerMask) != 0
}

// SetS11power Keep RAM section S11 on or off in System ON mode.
func (r *RegisterPowerType) SetS11power(value RegisterPowerFieldS11powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldS11powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldS11powerMask)
	}
}

type RegisterPowerFieldS12powerEnumType bool

const (
	// RegisterPowerFieldS12powerEnumOff Off
	RegisterPowerFieldS12powerEnumOff RegisterPowerFieldS12powerEnumType = false

	// RegisterPowerFieldS12powerEnumOn On
	RegisterPowerFieldS12powerEnumOn RegisterPowerFieldS12powerEnumType = true

	RegisterPowerFieldS12powerShift = 12
	RegisterPowerFieldS12powerMask  = 0x1000
)

// GetS12power Keep RAM section S12 on or off in System ON mode.
func (r *RegisterPowerType) GetS12power() RegisterPowerFieldS12powerEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldS12powerMask) != 0
}

// SetS12power Keep RAM section S12 on or off in System ON mode.
func (r *RegisterPowerType) SetS12power(value RegisterPowerFieldS12powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldS12powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldS12powerMask)
	}
}

type RegisterPowerFieldS13powerEnumType bool

const (
	// RegisterPowerFieldS13powerEnumOff Off
	RegisterPowerFieldS13powerEnumOff RegisterPowerFieldS13powerEnumType = false

	// RegisterPowerFieldS13powerEnumOn On
	RegisterPowerFieldS13powerEnumOn RegisterPowerFieldS13powerEnumType = true

	RegisterPowerFieldS13powerShift = 13
	RegisterPowerFieldS13powerMask  = 0x2000
)

// GetS13power Keep RAM section S13 on or off in System ON mode.
func (r *RegisterPowerType) GetS13power() RegisterPowerFieldS13powerEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldS13powerMask) != 0
}

// SetS13power Keep RAM section S13 on or off in System ON mode.
func (r *RegisterPowerType) SetS13power(value RegisterPowerFieldS13powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldS13powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldS13powerMask)
	}
}

type RegisterPowerFieldS14powerEnumType bool

const (
	// RegisterPowerFieldS14powerEnumOff Off
	RegisterPowerFieldS14powerEnumOff RegisterPowerFieldS14powerEnumType = false

	// RegisterPowerFieldS14powerEnumOn On
	RegisterPowerFieldS14powerEnumOn RegisterPowerFieldS14powerEnumType = true

	RegisterPowerFieldS14powerShift = 14
	RegisterPowerFieldS14powerMask  = 0x4000
)

// GetS14power Keep RAM section S14 on or off in System ON mode.
func (r *RegisterPowerType) GetS14power() RegisterPowerFieldS14powerEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldS14powerMask) != 0
}

// SetS14power Keep RAM section S14 on or off in System ON mode.
func (r *RegisterPowerType) SetS14power(value RegisterPowerFieldS14powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldS14powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldS14powerMask)
	}
}

type RegisterPowerFieldS15powerEnumType bool

const (
	// RegisterPowerFieldS15powerEnumOff Off
	RegisterPowerFieldS15powerEnumOff RegisterPowerFieldS15powerEnumType = false

	// RegisterPowerFieldS15powerEnumOn On
	RegisterPowerFieldS15powerEnumOn RegisterPowerFieldS15powerEnumType = true

	RegisterPowerFieldS15powerShift = 15
	RegisterPowerFieldS15powerMask  = 0x8000
)

// GetS15power Keep RAM section S15 on or off in System ON mode.
func (r *RegisterPowerType) GetS15power() RegisterPowerFieldS15powerEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldS15powerMask) != 0
}

// SetS15power Keep RAM section S15 on or off in System ON mode.
func (r *RegisterPowerType) SetS15power(value RegisterPowerFieldS15powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldS15powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldS15powerMask)
	}
}

type RegisterPowerFieldS0retentionEnumType bool

const (
	// RegisterPowerFieldS0retentionEnumOff Off
	RegisterPowerFieldS0retentionEnumOff RegisterPowerFieldS0retentionEnumType = false

	// RegisterPowerFieldS0retentionEnumOn On
	RegisterPowerFieldS0retentionEnumOn RegisterPowerFieldS0retentionEnumType = true

	RegisterPowerFieldS0retentionShift = 16
	RegisterPowerFieldS0retentionMask  = 0x10000
)

// GetS0retention Keep retention on RAM section S0 when RAM section is off
func (r *RegisterPowerType) GetS0retention() RegisterPowerFieldS0retentionEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldS0retentionMask) != 0
}

// SetS0retention Keep retention on RAM section S0 when RAM section is off
func (r *RegisterPowerType) SetS0retention(value RegisterPowerFieldS0retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldS0retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldS0retentionMask)
	}
}

type RegisterPowerFieldS1retentionEnumType bool

const (
	// RegisterPowerFieldS1retentionEnumOff Off
	RegisterPowerFieldS1retentionEnumOff RegisterPowerFieldS1retentionEnumType = false

	// RegisterPowerFieldS1retentionEnumOn On
	RegisterPowerFieldS1retentionEnumOn RegisterPowerFieldS1retentionEnumType = true

	RegisterPowerFieldS1retentionShift = 17
	RegisterPowerFieldS1retentionMask  = 0x20000
)

// GetS1retention Keep retention on RAM section S1 when RAM section is off
func (r *RegisterPowerType) GetS1retention() RegisterPowerFieldS1retentionEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldS1retentionMask) != 0
}

// SetS1retention Keep retention on RAM section S1 when RAM section is off
func (r *RegisterPowerType) SetS1retention(value RegisterPowerFieldS1retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldS1retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldS1retentionMask)
	}
}

type RegisterPowerFieldS2retentionEnumType bool

const (
	// RegisterPowerFieldS2retentionEnumOff Off
	RegisterPowerFieldS2retentionEnumOff RegisterPowerFieldS2retentionEnumType = false

	// RegisterPowerFieldS2retentionEnumOn On
	RegisterPowerFieldS2retentionEnumOn RegisterPowerFieldS2retentionEnumType = true

	RegisterPowerFieldS2retentionShift = 18
	RegisterPowerFieldS2retentionMask  = 0x40000
)

// GetS2retention Keep retention on RAM section S2 when RAM section is off
func (r *RegisterPowerType) GetS2retention() RegisterPowerFieldS2retentionEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldS2retentionMask) != 0
}

// SetS2retention Keep retention on RAM section S2 when RAM section is off
func (r *RegisterPowerType) SetS2retention(value RegisterPowerFieldS2retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldS2retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldS2retentionMask)
	}
}

type RegisterPowerFieldS3retentionEnumType bool

const (
	// RegisterPowerFieldS3retentionEnumOff Off
	RegisterPowerFieldS3retentionEnumOff RegisterPowerFieldS3retentionEnumType = false

	// RegisterPowerFieldS3retentionEnumOn On
	RegisterPowerFieldS3retentionEnumOn RegisterPowerFieldS3retentionEnumType = true

	RegisterPowerFieldS3retentionShift = 19
	RegisterPowerFieldS3retentionMask  = 0x80000
)

// GetS3retention Keep retention on RAM section S3 when RAM section is off
func (r *RegisterPowerType) GetS3retention() RegisterPowerFieldS3retentionEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldS3retentionMask) != 0
}

// SetS3retention Keep retention on RAM section S3 when RAM section is off
func (r *RegisterPowerType) SetS3retention(value RegisterPowerFieldS3retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldS3retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldS3retentionMask)
	}
}

type RegisterPowerFieldS4retentionEnumType bool

const (
	// RegisterPowerFieldS4retentionEnumOff Off
	RegisterPowerFieldS4retentionEnumOff RegisterPowerFieldS4retentionEnumType = false

	// RegisterPowerFieldS4retentionEnumOn On
	RegisterPowerFieldS4retentionEnumOn RegisterPowerFieldS4retentionEnumType = true

	RegisterPowerFieldS4retentionShift = 20
	RegisterPowerFieldS4retentionMask  = 0x100000
)

// GetS4retention Keep retention on RAM section S4 when RAM section is off
func (r *RegisterPowerType) GetS4retention() RegisterPowerFieldS4retentionEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldS4retentionMask) != 0
}

// SetS4retention Keep retention on RAM section S4 when RAM section is off
func (r *RegisterPowerType) SetS4retention(value RegisterPowerFieldS4retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldS4retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldS4retentionMask)
	}
}

type RegisterPowerFieldS5retentionEnumType bool

const (
	// RegisterPowerFieldS5retentionEnumOff Off
	RegisterPowerFieldS5retentionEnumOff RegisterPowerFieldS5retentionEnumType = false

	// RegisterPowerFieldS5retentionEnumOn On
	RegisterPowerFieldS5retentionEnumOn RegisterPowerFieldS5retentionEnumType = true

	RegisterPowerFieldS5retentionShift = 21
	RegisterPowerFieldS5retentionMask  = 0x200000
)

// GetS5retention Keep retention on RAM section S5 when RAM section is off
func (r *RegisterPowerType) GetS5retention() RegisterPowerFieldS5retentionEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldS5retentionMask) != 0
}

// SetS5retention Keep retention on RAM section S5 when RAM section is off
func (r *RegisterPowerType) SetS5retention(value RegisterPowerFieldS5retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldS5retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldS5retentionMask)
	}
}

type RegisterPowerFieldS6retentionEnumType bool

const (
	// RegisterPowerFieldS6retentionEnumOff Off
	RegisterPowerFieldS6retentionEnumOff RegisterPowerFieldS6retentionEnumType = false

	// RegisterPowerFieldS6retentionEnumOn On
	RegisterPowerFieldS6retentionEnumOn RegisterPowerFieldS6retentionEnumType = true

	RegisterPowerFieldS6retentionShift = 22
	RegisterPowerFieldS6retentionMask  = 0x400000
)

// GetS6retention Keep retention on RAM section S6 when RAM section is off
func (r *RegisterPowerType) GetS6retention() RegisterPowerFieldS6retentionEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldS6retentionMask) != 0
}

// SetS6retention Keep retention on RAM section S6 when RAM section is off
func (r *RegisterPowerType) SetS6retention(value RegisterPowerFieldS6retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldS6retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldS6retentionMask)
	}
}

type RegisterPowerFieldS7retentionEnumType bool

const (
	// RegisterPowerFieldS7retentionEnumOff Off
	RegisterPowerFieldS7retentionEnumOff RegisterPowerFieldS7retentionEnumType = false

	// RegisterPowerFieldS7retentionEnumOn On
	RegisterPowerFieldS7retentionEnumOn RegisterPowerFieldS7retentionEnumType = true

	RegisterPowerFieldS7retentionShift = 23
	RegisterPowerFieldS7retentionMask  = 0x800000
)

// GetS7retention Keep retention on RAM section S7 when RAM section is off
func (r *RegisterPowerType) GetS7retention() RegisterPowerFieldS7retentionEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldS7retentionMask) != 0
}

// SetS7retention Keep retention on RAM section S7 when RAM section is off
func (r *RegisterPowerType) SetS7retention(value RegisterPowerFieldS7retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldS7retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldS7retentionMask)
	}
}

type RegisterPowerFieldS8retentionEnumType bool

const (
	// RegisterPowerFieldS8retentionEnumOff Off
	RegisterPowerFieldS8retentionEnumOff RegisterPowerFieldS8retentionEnumType = false

	// RegisterPowerFieldS8retentionEnumOn On
	RegisterPowerFieldS8retentionEnumOn RegisterPowerFieldS8retentionEnumType = true

	RegisterPowerFieldS8retentionShift = 24
	RegisterPowerFieldS8retentionMask  = 0x1000000
)

// GetS8retention Keep retention on RAM section S8 when RAM section is off
func (r *RegisterPowerType) GetS8retention() RegisterPowerFieldS8retentionEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldS8retentionMask) != 0
}

// SetS8retention Keep retention on RAM section S8 when RAM section is off
func (r *RegisterPowerType) SetS8retention(value RegisterPowerFieldS8retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldS8retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldS8retentionMask)
	}
}

type RegisterPowerFieldS9retentionEnumType bool

const (
	// RegisterPowerFieldS9retentionEnumOff Off
	RegisterPowerFieldS9retentionEnumOff RegisterPowerFieldS9retentionEnumType = false

	// RegisterPowerFieldS9retentionEnumOn On
	RegisterPowerFieldS9retentionEnumOn RegisterPowerFieldS9retentionEnumType = true

	RegisterPowerFieldS9retentionShift = 25
	RegisterPowerFieldS9retentionMask  = 0x2000000
)

// GetS9retention Keep retention on RAM section S9 when RAM section is off
func (r *RegisterPowerType) GetS9retention() RegisterPowerFieldS9retentionEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldS9retentionMask) != 0
}

// SetS9retention Keep retention on RAM section S9 when RAM section is off
func (r *RegisterPowerType) SetS9retention(value RegisterPowerFieldS9retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldS9retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldS9retentionMask)
	}
}

type RegisterPowerFieldS10retentionEnumType bool

const (
	// RegisterPowerFieldS10retentionEnumOff Off
	RegisterPowerFieldS10retentionEnumOff RegisterPowerFieldS10retentionEnumType = false

	// RegisterPowerFieldS10retentionEnumOn On
	RegisterPowerFieldS10retentionEnumOn RegisterPowerFieldS10retentionEnumType = true

	RegisterPowerFieldS10retentionShift = 26
	RegisterPowerFieldS10retentionMask  = 0x4000000
)

// GetS10retention Keep retention on RAM section S10 when RAM section is off
func (r *RegisterPowerType) GetS10retention() RegisterPowerFieldS10retentionEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldS10retentionMask) != 0
}

// SetS10retention Keep retention on RAM section S10 when RAM section is off
func (r *RegisterPowerType) SetS10retention(value RegisterPowerFieldS10retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldS10retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldS10retentionMask)
	}
}

type RegisterPowerFieldS11retentionEnumType bool

const (
	// RegisterPowerFieldS11retentionEnumOff Off
	RegisterPowerFieldS11retentionEnumOff RegisterPowerFieldS11retentionEnumType = false

	// RegisterPowerFieldS11retentionEnumOn On
	RegisterPowerFieldS11retentionEnumOn RegisterPowerFieldS11retentionEnumType = true

	RegisterPowerFieldS11retentionShift = 27
	RegisterPowerFieldS11retentionMask  = 0x8000000
)

// GetS11retention Keep retention on RAM section S11 when RAM section is off
func (r *RegisterPowerType) GetS11retention() RegisterPowerFieldS11retentionEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldS11retentionMask) != 0
}

// SetS11retention Keep retention on RAM section S11 when RAM section is off
func (r *RegisterPowerType) SetS11retention(value RegisterPowerFieldS11retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldS11retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldS11retentionMask)
	}
}

type RegisterPowerFieldS12retentionEnumType bool

const (
	// RegisterPowerFieldS12retentionEnumOff Off
	RegisterPowerFieldS12retentionEnumOff RegisterPowerFieldS12retentionEnumType = false

	// RegisterPowerFieldS12retentionEnumOn On
	RegisterPowerFieldS12retentionEnumOn RegisterPowerFieldS12retentionEnumType = true

	RegisterPowerFieldS12retentionShift = 28
	RegisterPowerFieldS12retentionMask  = 0x10000000
)

// GetS12retention Keep retention on RAM section S12 when RAM section is off
func (r *RegisterPowerType) GetS12retention() RegisterPowerFieldS12retentionEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldS12retentionMask) != 0
}

// SetS12retention Keep retention on RAM section S12 when RAM section is off
func (r *RegisterPowerType) SetS12retention(value RegisterPowerFieldS12retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldS12retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldS12retentionMask)
	}
}

type RegisterPowerFieldS13retentionEnumType bool

const (
	// RegisterPowerFieldS13retentionEnumOff Off
	RegisterPowerFieldS13retentionEnumOff RegisterPowerFieldS13retentionEnumType = false

	// RegisterPowerFieldS13retentionEnumOn On
	RegisterPowerFieldS13retentionEnumOn RegisterPowerFieldS13retentionEnumType = true

	RegisterPowerFieldS13retentionShift = 29
	RegisterPowerFieldS13retentionMask  = 0x20000000
)

// GetS13retention Keep retention on RAM section S13 when RAM section is off
func (r *RegisterPowerType) GetS13retention() RegisterPowerFieldS13retentionEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldS13retentionMask) != 0
}

// SetS13retention Keep retention on RAM section S13 when RAM section is off
func (r *RegisterPowerType) SetS13retention(value RegisterPowerFieldS13retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldS13retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldS13retentionMask)
	}
}

type RegisterPowerFieldS14retentionEnumType bool

const (
	// RegisterPowerFieldS14retentionEnumOff Off
	RegisterPowerFieldS14retentionEnumOff RegisterPowerFieldS14retentionEnumType = false

	// RegisterPowerFieldS14retentionEnumOn On
	RegisterPowerFieldS14retentionEnumOn RegisterPowerFieldS14retentionEnumType = true

	RegisterPowerFieldS14retentionShift = 30
	RegisterPowerFieldS14retentionMask  = 0x40000000
)

// GetS14retention Keep retention on RAM section S14 when RAM section is off
func (r *RegisterPowerType) GetS14retention() RegisterPowerFieldS14retentionEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldS14retentionMask) != 0
}

// SetS14retention Keep retention on RAM section S14 when RAM section is off
func (r *RegisterPowerType) SetS14retention(value RegisterPowerFieldS14retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldS14retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldS14retentionMask)
	}
}

type RegisterPowerFieldS15retentionEnumType bool

const (
	// RegisterPowerFieldS15retentionEnumOff Off
	RegisterPowerFieldS15retentionEnumOff RegisterPowerFieldS15retentionEnumType = false

	// RegisterPowerFieldS15retentionEnumOn On
	RegisterPowerFieldS15retentionEnumOn RegisterPowerFieldS15retentionEnumType = true

	RegisterPowerFieldS15retentionShift = 31
	RegisterPowerFieldS15retentionMask  = 0x80000000
)

// GetS15retention Keep retention on RAM section S15 when RAM section is off
func (r *RegisterPowerType) GetS15retention() RegisterPowerFieldS15retentionEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldS15retentionMask) != 0
}

// SetS15retention Keep retention on RAM section S15 when RAM section is off
func (r *RegisterPowerType) SetS15retention(value RegisterPowerFieldS15retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerFieldS15retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldS15retentionMask)
	}
}

// RegisterPowersetType Description cluster: RAMn power control set register
type RegisterPowersetType uint32

func (r *RegisterPowersetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPowersetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPowersetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPowersetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPowersetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPowersetFieldS0powerEnumType bool

const (
	// RegisterPowersetFieldS0powerEnumOn On
	RegisterPowersetFieldS0powerEnumOn RegisterPowersetFieldS0powerEnumType = true

	RegisterPowersetFieldS0powerShift = 0
	RegisterPowersetFieldS0powerMask  = 0x1
)

// SetS0power Keep RAM section S0 of RAMn on or off in System ON mode
func (r *RegisterPowersetType) SetS0power(value RegisterPowersetFieldS0powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowersetFieldS0powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowersetFieldS0powerMask)
	}
}

type RegisterPowersetFieldS1powerEnumType bool

const (
	// RegisterPowersetFieldS1powerEnumOn On
	RegisterPowersetFieldS1powerEnumOn RegisterPowersetFieldS1powerEnumType = true

	RegisterPowersetFieldS1powerShift = 1
	RegisterPowersetFieldS1powerMask  = 0x2
)

// SetS1power Keep RAM section S1 of RAMn on or off in System ON mode
func (r *RegisterPowersetType) SetS1power(value RegisterPowersetFieldS1powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowersetFieldS1powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowersetFieldS1powerMask)
	}
}

type RegisterPowersetFieldS2powerEnumType bool

const (
	// RegisterPowersetFieldS2powerEnumOn On
	RegisterPowersetFieldS2powerEnumOn RegisterPowersetFieldS2powerEnumType = true

	RegisterPowersetFieldS2powerShift = 2
	RegisterPowersetFieldS2powerMask  = 0x4
)

// SetS2power Keep RAM section S2 of RAMn on or off in System ON mode
func (r *RegisterPowersetType) SetS2power(value RegisterPowersetFieldS2powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowersetFieldS2powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowersetFieldS2powerMask)
	}
}

type RegisterPowersetFieldS3powerEnumType bool

const (
	// RegisterPowersetFieldS3powerEnumOn On
	RegisterPowersetFieldS3powerEnumOn RegisterPowersetFieldS3powerEnumType = true

	RegisterPowersetFieldS3powerShift = 3
	RegisterPowersetFieldS3powerMask  = 0x8
)

// SetS3power Keep RAM section S3 of RAMn on or off in System ON mode
func (r *RegisterPowersetType) SetS3power(value RegisterPowersetFieldS3powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowersetFieldS3powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowersetFieldS3powerMask)
	}
}

type RegisterPowersetFieldS4powerEnumType bool

const (
	// RegisterPowersetFieldS4powerEnumOn On
	RegisterPowersetFieldS4powerEnumOn RegisterPowersetFieldS4powerEnumType = true

	RegisterPowersetFieldS4powerShift = 4
	RegisterPowersetFieldS4powerMask  = 0x10
)

// SetS4power Keep RAM section S4 of RAMn on or off in System ON mode
func (r *RegisterPowersetType) SetS4power(value RegisterPowersetFieldS4powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowersetFieldS4powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowersetFieldS4powerMask)
	}
}

type RegisterPowersetFieldS5powerEnumType bool

const (
	// RegisterPowersetFieldS5powerEnumOn On
	RegisterPowersetFieldS5powerEnumOn RegisterPowersetFieldS5powerEnumType = true

	RegisterPowersetFieldS5powerShift = 5
	RegisterPowersetFieldS5powerMask  = 0x20
)

// SetS5power Keep RAM section S5 of RAMn on or off in System ON mode
func (r *RegisterPowersetType) SetS5power(value RegisterPowersetFieldS5powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowersetFieldS5powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowersetFieldS5powerMask)
	}
}

type RegisterPowersetFieldS6powerEnumType bool

const (
	// RegisterPowersetFieldS6powerEnumOn On
	RegisterPowersetFieldS6powerEnumOn RegisterPowersetFieldS6powerEnumType = true

	RegisterPowersetFieldS6powerShift = 6
	RegisterPowersetFieldS6powerMask  = 0x40
)

// SetS6power Keep RAM section S6 of RAMn on or off in System ON mode
func (r *RegisterPowersetType) SetS6power(value RegisterPowersetFieldS6powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowersetFieldS6powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowersetFieldS6powerMask)
	}
}

type RegisterPowersetFieldS7powerEnumType bool

const (
	// RegisterPowersetFieldS7powerEnumOn On
	RegisterPowersetFieldS7powerEnumOn RegisterPowersetFieldS7powerEnumType = true

	RegisterPowersetFieldS7powerShift = 7
	RegisterPowersetFieldS7powerMask  = 0x80
)

// SetS7power Keep RAM section S7 of RAMn on or off in System ON mode
func (r *RegisterPowersetType) SetS7power(value RegisterPowersetFieldS7powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowersetFieldS7powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowersetFieldS7powerMask)
	}
}

type RegisterPowersetFieldS8powerEnumType bool

const (
	// RegisterPowersetFieldS8powerEnumOn On
	RegisterPowersetFieldS8powerEnumOn RegisterPowersetFieldS8powerEnumType = true

	RegisterPowersetFieldS8powerShift = 8
	RegisterPowersetFieldS8powerMask  = 0x100
)

// SetS8power Keep RAM section S8 of RAMn on or off in System ON mode
func (r *RegisterPowersetType) SetS8power(value RegisterPowersetFieldS8powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowersetFieldS8powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowersetFieldS8powerMask)
	}
}

type RegisterPowersetFieldS9powerEnumType bool

const (
	// RegisterPowersetFieldS9powerEnumOn On
	RegisterPowersetFieldS9powerEnumOn RegisterPowersetFieldS9powerEnumType = true

	RegisterPowersetFieldS9powerShift = 9
	RegisterPowersetFieldS9powerMask  = 0x200
)

// SetS9power Keep RAM section S9 of RAMn on or off in System ON mode
func (r *RegisterPowersetType) SetS9power(value RegisterPowersetFieldS9powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowersetFieldS9powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowersetFieldS9powerMask)
	}
}

type RegisterPowersetFieldS10powerEnumType bool

const (
	// RegisterPowersetFieldS10powerEnumOn On
	RegisterPowersetFieldS10powerEnumOn RegisterPowersetFieldS10powerEnumType = true

	RegisterPowersetFieldS10powerShift = 10
	RegisterPowersetFieldS10powerMask  = 0x400
)

// SetS10power Keep RAM section S10 of RAMn on or off in System ON mode
func (r *RegisterPowersetType) SetS10power(value RegisterPowersetFieldS10powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowersetFieldS10powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowersetFieldS10powerMask)
	}
}

type RegisterPowersetFieldS11powerEnumType bool

const (
	// RegisterPowersetFieldS11powerEnumOn On
	RegisterPowersetFieldS11powerEnumOn RegisterPowersetFieldS11powerEnumType = true

	RegisterPowersetFieldS11powerShift = 11
	RegisterPowersetFieldS11powerMask  = 0x800
)

// SetS11power Keep RAM section S11 of RAMn on or off in System ON mode
func (r *RegisterPowersetType) SetS11power(value RegisterPowersetFieldS11powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowersetFieldS11powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowersetFieldS11powerMask)
	}
}

type RegisterPowersetFieldS12powerEnumType bool

const (
	// RegisterPowersetFieldS12powerEnumOn On
	RegisterPowersetFieldS12powerEnumOn RegisterPowersetFieldS12powerEnumType = true

	RegisterPowersetFieldS12powerShift = 12
	RegisterPowersetFieldS12powerMask  = 0x1000
)

// SetS12power Keep RAM section S12 of RAMn on or off in System ON mode
func (r *RegisterPowersetType) SetS12power(value RegisterPowersetFieldS12powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowersetFieldS12powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowersetFieldS12powerMask)
	}
}

type RegisterPowersetFieldS13powerEnumType bool

const (
	// RegisterPowersetFieldS13powerEnumOn On
	RegisterPowersetFieldS13powerEnumOn RegisterPowersetFieldS13powerEnumType = true

	RegisterPowersetFieldS13powerShift = 13
	RegisterPowersetFieldS13powerMask  = 0x2000
)

// SetS13power Keep RAM section S13 of RAMn on or off in System ON mode
func (r *RegisterPowersetType) SetS13power(value RegisterPowersetFieldS13powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowersetFieldS13powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowersetFieldS13powerMask)
	}
}

type RegisterPowersetFieldS14powerEnumType bool

const (
	// RegisterPowersetFieldS14powerEnumOn On
	RegisterPowersetFieldS14powerEnumOn RegisterPowersetFieldS14powerEnumType = true

	RegisterPowersetFieldS14powerShift = 14
	RegisterPowersetFieldS14powerMask  = 0x4000
)

// SetS14power Keep RAM section S14 of RAMn on or off in System ON mode
func (r *RegisterPowersetType) SetS14power(value RegisterPowersetFieldS14powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowersetFieldS14powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowersetFieldS14powerMask)
	}
}

type RegisterPowersetFieldS15powerEnumType bool

const (
	// RegisterPowersetFieldS15powerEnumOn On
	RegisterPowersetFieldS15powerEnumOn RegisterPowersetFieldS15powerEnumType = true

	RegisterPowersetFieldS15powerShift = 15
	RegisterPowersetFieldS15powerMask  = 0x8000
)

// SetS15power Keep RAM section S15 of RAMn on or off in System ON mode
func (r *RegisterPowersetType) SetS15power(value RegisterPowersetFieldS15powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowersetFieldS15powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowersetFieldS15powerMask)
	}
}

type RegisterPowersetFieldS0retentionEnumType bool

const (
	// RegisterPowersetFieldS0retentionEnumOn On
	RegisterPowersetFieldS0retentionEnumOn RegisterPowersetFieldS0retentionEnumType = true

	RegisterPowersetFieldS0retentionShift = 16
	RegisterPowersetFieldS0retentionMask  = 0x10000
)

// SetS0retention Keep retention on RAM section S0 when RAM section is switched off
func (r *RegisterPowersetType) SetS0retention(value RegisterPowersetFieldS0retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowersetFieldS0retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowersetFieldS0retentionMask)
	}
}

type RegisterPowersetFieldS1retentionEnumType bool

const (
	// RegisterPowersetFieldS1retentionEnumOn On
	RegisterPowersetFieldS1retentionEnumOn RegisterPowersetFieldS1retentionEnumType = true

	RegisterPowersetFieldS1retentionShift = 17
	RegisterPowersetFieldS1retentionMask  = 0x20000
)

// SetS1retention Keep retention on RAM section S1 when RAM section is switched off
func (r *RegisterPowersetType) SetS1retention(value RegisterPowersetFieldS1retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowersetFieldS1retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowersetFieldS1retentionMask)
	}
}

type RegisterPowersetFieldS2retentionEnumType bool

const (
	// RegisterPowersetFieldS2retentionEnumOn On
	RegisterPowersetFieldS2retentionEnumOn RegisterPowersetFieldS2retentionEnumType = true

	RegisterPowersetFieldS2retentionShift = 18
	RegisterPowersetFieldS2retentionMask  = 0x40000
)

// SetS2retention Keep retention on RAM section S2 when RAM section is switched off
func (r *RegisterPowersetType) SetS2retention(value RegisterPowersetFieldS2retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowersetFieldS2retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowersetFieldS2retentionMask)
	}
}

type RegisterPowersetFieldS3retentionEnumType bool

const (
	// RegisterPowersetFieldS3retentionEnumOn On
	RegisterPowersetFieldS3retentionEnumOn RegisterPowersetFieldS3retentionEnumType = true

	RegisterPowersetFieldS3retentionShift = 19
	RegisterPowersetFieldS3retentionMask  = 0x80000
)

// SetS3retention Keep retention on RAM section S3 when RAM section is switched off
func (r *RegisterPowersetType) SetS3retention(value RegisterPowersetFieldS3retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowersetFieldS3retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowersetFieldS3retentionMask)
	}
}

type RegisterPowersetFieldS4retentionEnumType bool

const (
	// RegisterPowersetFieldS4retentionEnumOn On
	RegisterPowersetFieldS4retentionEnumOn RegisterPowersetFieldS4retentionEnumType = true

	RegisterPowersetFieldS4retentionShift = 20
	RegisterPowersetFieldS4retentionMask  = 0x100000
)

// SetS4retention Keep retention on RAM section S4 when RAM section is switched off
func (r *RegisterPowersetType) SetS4retention(value RegisterPowersetFieldS4retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowersetFieldS4retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowersetFieldS4retentionMask)
	}
}

type RegisterPowersetFieldS5retentionEnumType bool

const (
	// RegisterPowersetFieldS5retentionEnumOn On
	RegisterPowersetFieldS5retentionEnumOn RegisterPowersetFieldS5retentionEnumType = true

	RegisterPowersetFieldS5retentionShift = 21
	RegisterPowersetFieldS5retentionMask  = 0x200000
)

// SetS5retention Keep retention on RAM section S5 when RAM section is switched off
func (r *RegisterPowersetType) SetS5retention(value RegisterPowersetFieldS5retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowersetFieldS5retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowersetFieldS5retentionMask)
	}
}

type RegisterPowersetFieldS6retentionEnumType bool

const (
	// RegisterPowersetFieldS6retentionEnumOn On
	RegisterPowersetFieldS6retentionEnumOn RegisterPowersetFieldS6retentionEnumType = true

	RegisterPowersetFieldS6retentionShift = 22
	RegisterPowersetFieldS6retentionMask  = 0x400000
)

// SetS6retention Keep retention on RAM section S6 when RAM section is switched off
func (r *RegisterPowersetType) SetS6retention(value RegisterPowersetFieldS6retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowersetFieldS6retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowersetFieldS6retentionMask)
	}
}

type RegisterPowersetFieldS7retentionEnumType bool

const (
	// RegisterPowersetFieldS7retentionEnumOn On
	RegisterPowersetFieldS7retentionEnumOn RegisterPowersetFieldS7retentionEnumType = true

	RegisterPowersetFieldS7retentionShift = 23
	RegisterPowersetFieldS7retentionMask  = 0x800000
)

// SetS7retention Keep retention on RAM section S7 when RAM section is switched off
func (r *RegisterPowersetType) SetS7retention(value RegisterPowersetFieldS7retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowersetFieldS7retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowersetFieldS7retentionMask)
	}
}

type RegisterPowersetFieldS8retentionEnumType bool

const (
	// RegisterPowersetFieldS8retentionEnumOn On
	RegisterPowersetFieldS8retentionEnumOn RegisterPowersetFieldS8retentionEnumType = true

	RegisterPowersetFieldS8retentionShift = 24
	RegisterPowersetFieldS8retentionMask  = 0x1000000
)

// SetS8retention Keep retention on RAM section S8 when RAM section is switched off
func (r *RegisterPowersetType) SetS8retention(value RegisterPowersetFieldS8retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowersetFieldS8retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowersetFieldS8retentionMask)
	}
}

type RegisterPowersetFieldS9retentionEnumType bool

const (
	// RegisterPowersetFieldS9retentionEnumOn On
	RegisterPowersetFieldS9retentionEnumOn RegisterPowersetFieldS9retentionEnumType = true

	RegisterPowersetFieldS9retentionShift = 25
	RegisterPowersetFieldS9retentionMask  = 0x2000000
)

// SetS9retention Keep retention on RAM section S9 when RAM section is switched off
func (r *RegisterPowersetType) SetS9retention(value RegisterPowersetFieldS9retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowersetFieldS9retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowersetFieldS9retentionMask)
	}
}

type RegisterPowersetFieldS10retentionEnumType bool

const (
	// RegisterPowersetFieldS10retentionEnumOn On
	RegisterPowersetFieldS10retentionEnumOn RegisterPowersetFieldS10retentionEnumType = true

	RegisterPowersetFieldS10retentionShift = 26
	RegisterPowersetFieldS10retentionMask  = 0x4000000
)

// SetS10retention Keep retention on RAM section S10 when RAM section is switched off
func (r *RegisterPowersetType) SetS10retention(value RegisterPowersetFieldS10retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowersetFieldS10retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowersetFieldS10retentionMask)
	}
}

type RegisterPowersetFieldS11retentionEnumType bool

const (
	// RegisterPowersetFieldS11retentionEnumOn On
	RegisterPowersetFieldS11retentionEnumOn RegisterPowersetFieldS11retentionEnumType = true

	RegisterPowersetFieldS11retentionShift = 27
	RegisterPowersetFieldS11retentionMask  = 0x8000000
)

// SetS11retention Keep retention on RAM section S11 when RAM section is switched off
func (r *RegisterPowersetType) SetS11retention(value RegisterPowersetFieldS11retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowersetFieldS11retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowersetFieldS11retentionMask)
	}
}

type RegisterPowersetFieldS12retentionEnumType bool

const (
	// RegisterPowersetFieldS12retentionEnumOn On
	RegisterPowersetFieldS12retentionEnumOn RegisterPowersetFieldS12retentionEnumType = true

	RegisterPowersetFieldS12retentionShift = 28
	RegisterPowersetFieldS12retentionMask  = 0x10000000
)

// SetS12retention Keep retention on RAM section S12 when RAM section is switched off
func (r *RegisterPowersetType) SetS12retention(value RegisterPowersetFieldS12retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowersetFieldS12retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowersetFieldS12retentionMask)
	}
}

type RegisterPowersetFieldS13retentionEnumType bool

const (
	// RegisterPowersetFieldS13retentionEnumOn On
	RegisterPowersetFieldS13retentionEnumOn RegisterPowersetFieldS13retentionEnumType = true

	RegisterPowersetFieldS13retentionShift = 29
	RegisterPowersetFieldS13retentionMask  = 0x20000000
)

// SetS13retention Keep retention on RAM section S13 when RAM section is switched off
func (r *RegisterPowersetType) SetS13retention(value RegisterPowersetFieldS13retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowersetFieldS13retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowersetFieldS13retentionMask)
	}
}

type RegisterPowersetFieldS14retentionEnumType bool

const (
	// RegisterPowersetFieldS14retentionEnumOn On
	RegisterPowersetFieldS14retentionEnumOn RegisterPowersetFieldS14retentionEnumType = true

	RegisterPowersetFieldS14retentionShift = 30
	RegisterPowersetFieldS14retentionMask  = 0x40000000
)

// SetS14retention Keep retention on RAM section S14 when RAM section is switched off
func (r *RegisterPowersetType) SetS14retention(value RegisterPowersetFieldS14retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowersetFieldS14retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowersetFieldS14retentionMask)
	}
}

type RegisterPowersetFieldS15retentionEnumType bool

const (
	// RegisterPowersetFieldS15retentionEnumOn On
	RegisterPowersetFieldS15retentionEnumOn RegisterPowersetFieldS15retentionEnumType = true

	RegisterPowersetFieldS15retentionShift = 31
	RegisterPowersetFieldS15retentionMask  = 0x80000000
)

// SetS15retention Keep retention on RAM section S15 when RAM section is switched off
func (r *RegisterPowersetType) SetS15retention(value RegisterPowersetFieldS15retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowersetFieldS15retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowersetFieldS15retentionMask)
	}
}

// RegisterPowerclrType Description cluster: RAMn power control clear register
type RegisterPowerclrType uint32

func (r *RegisterPowerclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPowerclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPowerclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPowerclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPowerclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPowerclrFieldS0powerEnumType bool

const (
	// RegisterPowerclrFieldS0powerEnumOff Off
	RegisterPowerclrFieldS0powerEnumOff RegisterPowerclrFieldS0powerEnumType = true

	RegisterPowerclrFieldS0powerShift = 0
	RegisterPowerclrFieldS0powerMask  = 0x1
)

// SetS0power Keep RAM section S0 of RAMn on or off in System ON mode
func (r *RegisterPowerclrType) SetS0power(value RegisterPowerclrFieldS0powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerclrFieldS0powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerclrFieldS0powerMask)
	}
}

type RegisterPowerclrFieldS1powerEnumType bool

const (
	// RegisterPowerclrFieldS1powerEnumOff Off
	RegisterPowerclrFieldS1powerEnumOff RegisterPowerclrFieldS1powerEnumType = true

	RegisterPowerclrFieldS1powerShift = 1
	RegisterPowerclrFieldS1powerMask  = 0x2
)

// SetS1power Keep RAM section S1 of RAMn on or off in System ON mode
func (r *RegisterPowerclrType) SetS1power(value RegisterPowerclrFieldS1powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerclrFieldS1powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerclrFieldS1powerMask)
	}
}

type RegisterPowerclrFieldS2powerEnumType bool

const (
	// RegisterPowerclrFieldS2powerEnumOff Off
	RegisterPowerclrFieldS2powerEnumOff RegisterPowerclrFieldS2powerEnumType = true

	RegisterPowerclrFieldS2powerShift = 2
	RegisterPowerclrFieldS2powerMask  = 0x4
)

// SetS2power Keep RAM section S2 of RAMn on or off in System ON mode
func (r *RegisterPowerclrType) SetS2power(value RegisterPowerclrFieldS2powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerclrFieldS2powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerclrFieldS2powerMask)
	}
}

type RegisterPowerclrFieldS3powerEnumType bool

const (
	// RegisterPowerclrFieldS3powerEnumOff Off
	RegisterPowerclrFieldS3powerEnumOff RegisterPowerclrFieldS3powerEnumType = true

	RegisterPowerclrFieldS3powerShift = 3
	RegisterPowerclrFieldS3powerMask  = 0x8
)

// SetS3power Keep RAM section S3 of RAMn on or off in System ON mode
func (r *RegisterPowerclrType) SetS3power(value RegisterPowerclrFieldS3powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerclrFieldS3powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerclrFieldS3powerMask)
	}
}

type RegisterPowerclrFieldS4powerEnumType bool

const (
	// RegisterPowerclrFieldS4powerEnumOff Off
	RegisterPowerclrFieldS4powerEnumOff RegisterPowerclrFieldS4powerEnumType = true

	RegisterPowerclrFieldS4powerShift = 4
	RegisterPowerclrFieldS4powerMask  = 0x10
)

// SetS4power Keep RAM section S4 of RAMn on or off in System ON mode
func (r *RegisterPowerclrType) SetS4power(value RegisterPowerclrFieldS4powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerclrFieldS4powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerclrFieldS4powerMask)
	}
}

type RegisterPowerclrFieldS5powerEnumType bool

const (
	// RegisterPowerclrFieldS5powerEnumOff Off
	RegisterPowerclrFieldS5powerEnumOff RegisterPowerclrFieldS5powerEnumType = true

	RegisterPowerclrFieldS5powerShift = 5
	RegisterPowerclrFieldS5powerMask  = 0x20
)

// SetS5power Keep RAM section S5 of RAMn on or off in System ON mode
func (r *RegisterPowerclrType) SetS5power(value RegisterPowerclrFieldS5powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerclrFieldS5powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerclrFieldS5powerMask)
	}
}

type RegisterPowerclrFieldS6powerEnumType bool

const (
	// RegisterPowerclrFieldS6powerEnumOff Off
	RegisterPowerclrFieldS6powerEnumOff RegisterPowerclrFieldS6powerEnumType = true

	RegisterPowerclrFieldS6powerShift = 6
	RegisterPowerclrFieldS6powerMask  = 0x40
)

// SetS6power Keep RAM section S6 of RAMn on or off in System ON mode
func (r *RegisterPowerclrType) SetS6power(value RegisterPowerclrFieldS6powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerclrFieldS6powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerclrFieldS6powerMask)
	}
}

type RegisterPowerclrFieldS7powerEnumType bool

const (
	// RegisterPowerclrFieldS7powerEnumOff Off
	RegisterPowerclrFieldS7powerEnumOff RegisterPowerclrFieldS7powerEnumType = true

	RegisterPowerclrFieldS7powerShift = 7
	RegisterPowerclrFieldS7powerMask  = 0x80
)

// SetS7power Keep RAM section S7 of RAMn on or off in System ON mode
func (r *RegisterPowerclrType) SetS7power(value RegisterPowerclrFieldS7powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerclrFieldS7powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerclrFieldS7powerMask)
	}
}

type RegisterPowerclrFieldS8powerEnumType bool

const (
	// RegisterPowerclrFieldS8powerEnumOff Off
	RegisterPowerclrFieldS8powerEnumOff RegisterPowerclrFieldS8powerEnumType = true

	RegisterPowerclrFieldS8powerShift = 8
	RegisterPowerclrFieldS8powerMask  = 0x100
)

// SetS8power Keep RAM section S8 of RAMn on or off in System ON mode
func (r *RegisterPowerclrType) SetS8power(value RegisterPowerclrFieldS8powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerclrFieldS8powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerclrFieldS8powerMask)
	}
}

type RegisterPowerclrFieldS9powerEnumType bool

const (
	// RegisterPowerclrFieldS9powerEnumOff Off
	RegisterPowerclrFieldS9powerEnumOff RegisterPowerclrFieldS9powerEnumType = true

	RegisterPowerclrFieldS9powerShift = 9
	RegisterPowerclrFieldS9powerMask  = 0x200
)

// SetS9power Keep RAM section S9 of RAMn on or off in System ON mode
func (r *RegisterPowerclrType) SetS9power(value RegisterPowerclrFieldS9powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerclrFieldS9powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerclrFieldS9powerMask)
	}
}

type RegisterPowerclrFieldS10powerEnumType bool

const (
	// RegisterPowerclrFieldS10powerEnumOff Off
	RegisterPowerclrFieldS10powerEnumOff RegisterPowerclrFieldS10powerEnumType = true

	RegisterPowerclrFieldS10powerShift = 10
	RegisterPowerclrFieldS10powerMask  = 0x400
)

// SetS10power Keep RAM section S10 of RAMn on or off in System ON mode
func (r *RegisterPowerclrType) SetS10power(value RegisterPowerclrFieldS10powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerclrFieldS10powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerclrFieldS10powerMask)
	}
}

type RegisterPowerclrFieldS11powerEnumType bool

const (
	// RegisterPowerclrFieldS11powerEnumOff Off
	RegisterPowerclrFieldS11powerEnumOff RegisterPowerclrFieldS11powerEnumType = true

	RegisterPowerclrFieldS11powerShift = 11
	RegisterPowerclrFieldS11powerMask  = 0x800
)

// SetS11power Keep RAM section S11 of RAMn on or off in System ON mode
func (r *RegisterPowerclrType) SetS11power(value RegisterPowerclrFieldS11powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerclrFieldS11powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerclrFieldS11powerMask)
	}
}

type RegisterPowerclrFieldS12powerEnumType bool

const (
	// RegisterPowerclrFieldS12powerEnumOff Off
	RegisterPowerclrFieldS12powerEnumOff RegisterPowerclrFieldS12powerEnumType = true

	RegisterPowerclrFieldS12powerShift = 12
	RegisterPowerclrFieldS12powerMask  = 0x1000
)

// SetS12power Keep RAM section S12 of RAMn on or off in System ON mode
func (r *RegisterPowerclrType) SetS12power(value RegisterPowerclrFieldS12powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerclrFieldS12powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerclrFieldS12powerMask)
	}
}

type RegisterPowerclrFieldS13powerEnumType bool

const (
	// RegisterPowerclrFieldS13powerEnumOff Off
	RegisterPowerclrFieldS13powerEnumOff RegisterPowerclrFieldS13powerEnumType = true

	RegisterPowerclrFieldS13powerShift = 13
	RegisterPowerclrFieldS13powerMask  = 0x2000
)

// SetS13power Keep RAM section S13 of RAMn on or off in System ON mode
func (r *RegisterPowerclrType) SetS13power(value RegisterPowerclrFieldS13powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerclrFieldS13powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerclrFieldS13powerMask)
	}
}

type RegisterPowerclrFieldS14powerEnumType bool

const (
	// RegisterPowerclrFieldS14powerEnumOff Off
	RegisterPowerclrFieldS14powerEnumOff RegisterPowerclrFieldS14powerEnumType = true

	RegisterPowerclrFieldS14powerShift = 14
	RegisterPowerclrFieldS14powerMask  = 0x4000
)

// SetS14power Keep RAM section S14 of RAMn on or off in System ON mode
func (r *RegisterPowerclrType) SetS14power(value RegisterPowerclrFieldS14powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerclrFieldS14powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerclrFieldS14powerMask)
	}
}

type RegisterPowerclrFieldS15powerEnumType bool

const (
	// RegisterPowerclrFieldS15powerEnumOff Off
	RegisterPowerclrFieldS15powerEnumOff RegisterPowerclrFieldS15powerEnumType = true

	RegisterPowerclrFieldS15powerShift = 15
	RegisterPowerclrFieldS15powerMask  = 0x8000
)

// SetS15power Keep RAM section S15 of RAMn on or off in System ON mode
func (r *RegisterPowerclrType) SetS15power(value RegisterPowerclrFieldS15powerEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerclrFieldS15powerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerclrFieldS15powerMask)
	}
}

type RegisterPowerclrFieldS0retentionEnumType bool

const (
	// RegisterPowerclrFieldS0retentionEnumOff Off
	RegisterPowerclrFieldS0retentionEnumOff RegisterPowerclrFieldS0retentionEnumType = true

	RegisterPowerclrFieldS0retentionShift = 16
	RegisterPowerclrFieldS0retentionMask  = 0x10000
)

// SetS0retention Keep retention on RAM section S0 when RAM section is switched off
func (r *RegisterPowerclrType) SetS0retention(value RegisterPowerclrFieldS0retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerclrFieldS0retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerclrFieldS0retentionMask)
	}
}

type RegisterPowerclrFieldS1retentionEnumType bool

const (
	// RegisterPowerclrFieldS1retentionEnumOff Off
	RegisterPowerclrFieldS1retentionEnumOff RegisterPowerclrFieldS1retentionEnumType = true

	RegisterPowerclrFieldS1retentionShift = 17
	RegisterPowerclrFieldS1retentionMask  = 0x20000
)

// SetS1retention Keep retention on RAM section S1 when RAM section is switched off
func (r *RegisterPowerclrType) SetS1retention(value RegisterPowerclrFieldS1retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerclrFieldS1retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerclrFieldS1retentionMask)
	}
}

type RegisterPowerclrFieldS2retentionEnumType bool

const (
	// RegisterPowerclrFieldS2retentionEnumOff Off
	RegisterPowerclrFieldS2retentionEnumOff RegisterPowerclrFieldS2retentionEnumType = true

	RegisterPowerclrFieldS2retentionShift = 18
	RegisterPowerclrFieldS2retentionMask  = 0x40000
)

// SetS2retention Keep retention on RAM section S2 when RAM section is switched off
func (r *RegisterPowerclrType) SetS2retention(value RegisterPowerclrFieldS2retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerclrFieldS2retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerclrFieldS2retentionMask)
	}
}

type RegisterPowerclrFieldS3retentionEnumType bool

const (
	// RegisterPowerclrFieldS3retentionEnumOff Off
	RegisterPowerclrFieldS3retentionEnumOff RegisterPowerclrFieldS3retentionEnumType = true

	RegisterPowerclrFieldS3retentionShift = 19
	RegisterPowerclrFieldS3retentionMask  = 0x80000
)

// SetS3retention Keep retention on RAM section S3 when RAM section is switched off
func (r *RegisterPowerclrType) SetS3retention(value RegisterPowerclrFieldS3retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerclrFieldS3retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerclrFieldS3retentionMask)
	}
}

type RegisterPowerclrFieldS4retentionEnumType bool

const (
	// RegisterPowerclrFieldS4retentionEnumOff Off
	RegisterPowerclrFieldS4retentionEnumOff RegisterPowerclrFieldS4retentionEnumType = true

	RegisterPowerclrFieldS4retentionShift = 20
	RegisterPowerclrFieldS4retentionMask  = 0x100000
)

// SetS4retention Keep retention on RAM section S4 when RAM section is switched off
func (r *RegisterPowerclrType) SetS4retention(value RegisterPowerclrFieldS4retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerclrFieldS4retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerclrFieldS4retentionMask)
	}
}

type RegisterPowerclrFieldS5retentionEnumType bool

const (
	// RegisterPowerclrFieldS5retentionEnumOff Off
	RegisterPowerclrFieldS5retentionEnumOff RegisterPowerclrFieldS5retentionEnumType = true

	RegisterPowerclrFieldS5retentionShift = 21
	RegisterPowerclrFieldS5retentionMask  = 0x200000
)

// SetS5retention Keep retention on RAM section S5 when RAM section is switched off
func (r *RegisterPowerclrType) SetS5retention(value RegisterPowerclrFieldS5retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerclrFieldS5retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerclrFieldS5retentionMask)
	}
}

type RegisterPowerclrFieldS6retentionEnumType bool

const (
	// RegisterPowerclrFieldS6retentionEnumOff Off
	RegisterPowerclrFieldS6retentionEnumOff RegisterPowerclrFieldS6retentionEnumType = true

	RegisterPowerclrFieldS6retentionShift = 22
	RegisterPowerclrFieldS6retentionMask  = 0x400000
)

// SetS6retention Keep retention on RAM section S6 when RAM section is switched off
func (r *RegisterPowerclrType) SetS6retention(value RegisterPowerclrFieldS6retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerclrFieldS6retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerclrFieldS6retentionMask)
	}
}

type RegisterPowerclrFieldS7retentionEnumType bool

const (
	// RegisterPowerclrFieldS7retentionEnumOff Off
	RegisterPowerclrFieldS7retentionEnumOff RegisterPowerclrFieldS7retentionEnumType = true

	RegisterPowerclrFieldS7retentionShift = 23
	RegisterPowerclrFieldS7retentionMask  = 0x800000
)

// SetS7retention Keep retention on RAM section S7 when RAM section is switched off
func (r *RegisterPowerclrType) SetS7retention(value RegisterPowerclrFieldS7retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerclrFieldS7retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerclrFieldS7retentionMask)
	}
}

type RegisterPowerclrFieldS8retentionEnumType bool

const (
	// RegisterPowerclrFieldS8retentionEnumOff Off
	RegisterPowerclrFieldS8retentionEnumOff RegisterPowerclrFieldS8retentionEnumType = true

	RegisterPowerclrFieldS8retentionShift = 24
	RegisterPowerclrFieldS8retentionMask  = 0x1000000
)

// SetS8retention Keep retention on RAM section S8 when RAM section is switched off
func (r *RegisterPowerclrType) SetS8retention(value RegisterPowerclrFieldS8retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerclrFieldS8retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerclrFieldS8retentionMask)
	}
}

type RegisterPowerclrFieldS9retentionEnumType bool

const (
	// RegisterPowerclrFieldS9retentionEnumOff Off
	RegisterPowerclrFieldS9retentionEnumOff RegisterPowerclrFieldS9retentionEnumType = true

	RegisterPowerclrFieldS9retentionShift = 25
	RegisterPowerclrFieldS9retentionMask  = 0x2000000
)

// SetS9retention Keep retention on RAM section S9 when RAM section is switched off
func (r *RegisterPowerclrType) SetS9retention(value RegisterPowerclrFieldS9retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerclrFieldS9retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerclrFieldS9retentionMask)
	}
}

type RegisterPowerclrFieldS10retentionEnumType bool

const (
	// RegisterPowerclrFieldS10retentionEnumOff Off
	RegisterPowerclrFieldS10retentionEnumOff RegisterPowerclrFieldS10retentionEnumType = true

	RegisterPowerclrFieldS10retentionShift = 26
	RegisterPowerclrFieldS10retentionMask  = 0x4000000
)

// SetS10retention Keep retention on RAM section S10 when RAM section is switched off
func (r *RegisterPowerclrType) SetS10retention(value RegisterPowerclrFieldS10retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerclrFieldS10retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerclrFieldS10retentionMask)
	}
}

type RegisterPowerclrFieldS11retentionEnumType bool

const (
	// RegisterPowerclrFieldS11retentionEnumOff Off
	RegisterPowerclrFieldS11retentionEnumOff RegisterPowerclrFieldS11retentionEnumType = true

	RegisterPowerclrFieldS11retentionShift = 27
	RegisterPowerclrFieldS11retentionMask  = 0x8000000
)

// SetS11retention Keep retention on RAM section S11 when RAM section is switched off
func (r *RegisterPowerclrType) SetS11retention(value RegisterPowerclrFieldS11retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerclrFieldS11retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerclrFieldS11retentionMask)
	}
}

type RegisterPowerclrFieldS12retentionEnumType bool

const (
	// RegisterPowerclrFieldS12retentionEnumOff Off
	RegisterPowerclrFieldS12retentionEnumOff RegisterPowerclrFieldS12retentionEnumType = true

	RegisterPowerclrFieldS12retentionShift = 28
	RegisterPowerclrFieldS12retentionMask  = 0x10000000
)

// SetS12retention Keep retention on RAM section S12 when RAM section is switched off
func (r *RegisterPowerclrType) SetS12retention(value RegisterPowerclrFieldS12retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerclrFieldS12retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerclrFieldS12retentionMask)
	}
}

type RegisterPowerclrFieldS13retentionEnumType bool

const (
	// RegisterPowerclrFieldS13retentionEnumOff Off
	RegisterPowerclrFieldS13retentionEnumOff RegisterPowerclrFieldS13retentionEnumType = true

	RegisterPowerclrFieldS13retentionShift = 29
	RegisterPowerclrFieldS13retentionMask  = 0x20000000
)

// SetS13retention Keep retention on RAM section S13 when RAM section is switched off
func (r *RegisterPowerclrType) SetS13retention(value RegisterPowerclrFieldS13retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerclrFieldS13retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerclrFieldS13retentionMask)
	}
}

type RegisterPowerclrFieldS14retentionEnumType bool

const (
	// RegisterPowerclrFieldS14retentionEnumOff Off
	RegisterPowerclrFieldS14retentionEnumOff RegisterPowerclrFieldS14retentionEnumType = true

	RegisterPowerclrFieldS14retentionShift = 30
	RegisterPowerclrFieldS14retentionMask  = 0x40000000
)

// SetS14retention Keep retention on RAM section S14 when RAM section is switched off
func (r *RegisterPowerclrType) SetS14retention(value RegisterPowerclrFieldS14retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerclrFieldS14retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerclrFieldS14retentionMask)
	}
}

type RegisterPowerclrFieldS15retentionEnumType bool

const (
	// RegisterPowerclrFieldS15retentionEnumOff Off
	RegisterPowerclrFieldS15retentionEnumOff RegisterPowerclrFieldS15retentionEnumType = true

	RegisterPowerclrFieldS15retentionShift = 31
	RegisterPowerclrFieldS15retentionMask  = 0x80000000
)

// SetS15retention Keep retention on RAM section S15 when RAM section is switched off
func (r *RegisterPowerclrType) SetS15retention(value RegisterPowerclrFieldS15retentionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowerclrFieldS15retentionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowerclrFieldS15retentionMask)
	}
}
