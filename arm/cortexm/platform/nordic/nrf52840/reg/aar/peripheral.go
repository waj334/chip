//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package aar

import (
	"unsafe"
	"volatile"
)

var (
	Aar = (*_aar)(unsafe.Pointer(uintptr(0x4000f000)))
)

type _aar struct {
	Tasksstart        RegisterTasksstartType
	_                 [4]byte
	Tasksstop         RegisterTasksstopType
	_                 [244]byte
	Eventsend         RegisterEventsendType
	Eventsresolved    RegisterEventsresolvedType
	Eventsnotresolved RegisterEventsnotresolvedType
	_                 [504]byte
	Intenset          RegisterIntensetType
	Intenclr          RegisterIntenclrType
	_                 [244]byte
	Status            RegisterStatusType
	_                 [252]byte
	Enable            RegisterEnableType
	Nirk              RegisterNirkType
	Irkptr            RegisterIrkptrType
	_                 [4]byte
	Addrptr           RegisterAddrptrType
	Scratchptr        RegisterScratchptrType
}

// RegisterTasksstartType Start resolving addresses based on IRKs specified in the IRK data structure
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

// SetTasksstart Start resolving addresses based on IRKs specified in the IRK data structure
func (r *RegisterTasksstartType) SetTasksstart(value RegisterTasksstartFieldTasks_startEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstartFieldTasksstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstartFieldTasksstartMask)
	}
}

// RegisterTasksstopType Stop resolving addresses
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

// SetTasksstop Stop resolving addresses
func (r *RegisterTasksstopType) SetTasksstop(value RegisterTasksstopFieldTasks_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstopFieldTasksstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstopFieldTasksstopMask)
	}
}

// RegisterEventsendType Address resolution procedure complete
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

// GetEventsend Address resolution procedure complete
func (r *RegisterEventsendType) GetEventsend() RegisterEventsendFieldEvents_endEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsendFieldEventsendMask) != 0
}

// SetEventsend Address resolution procedure complete
func (r *RegisterEventsendType) SetEventsend(value RegisterEventsendFieldEvents_endEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsendFieldEventsendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsendFieldEventsendMask)
	}
}

// RegisterEventsresolvedType Address resolved
type RegisterEventsresolvedType uint32

func (r *RegisterEventsresolvedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsresolvedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsresolvedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsresolvedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsresolvedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsresolvedFieldEvents_resolvedEnumType bool

const (
	// RegisterEventsresolvedFieldEventsresolvedEnumNotgenerated Event not generated
	RegisterEventsresolvedFieldEventsresolvedEnumNotgenerated RegisterEventsresolvedFieldEvents_resolvedEnumType = false

	// RegisterEventsresolvedFieldEventsresolvedEnumGenerated Event generated
	RegisterEventsresolvedFieldEventsresolvedEnumGenerated RegisterEventsresolvedFieldEvents_resolvedEnumType = true

	RegisterEventsresolvedFieldEventsresolvedShift = 0
	RegisterEventsresolvedFieldEventsresolvedMask  = 0x1
)

// GetEventsresolved Address resolved
func (r *RegisterEventsresolvedType) GetEventsresolved() RegisterEventsresolvedFieldEvents_resolvedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsresolvedFieldEventsresolvedMask) != 0
}

// SetEventsresolved Address resolved
func (r *RegisterEventsresolvedType) SetEventsresolved(value RegisterEventsresolvedFieldEvents_resolvedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsresolvedFieldEventsresolvedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsresolvedFieldEventsresolvedMask)
	}
}

// RegisterEventsnotresolvedType Address not resolved
type RegisterEventsnotresolvedType uint32

func (r *RegisterEventsnotresolvedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsnotresolvedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsnotresolvedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsnotresolvedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsnotresolvedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsnotresolvedFieldEvents_notresolvedEnumType bool

const (
	// RegisterEventsnotresolvedFieldEventsnotresolvedEnumNotgenerated Event not generated
	RegisterEventsnotresolvedFieldEventsnotresolvedEnumNotgenerated RegisterEventsnotresolvedFieldEvents_notresolvedEnumType = false

	// RegisterEventsnotresolvedFieldEventsnotresolvedEnumGenerated Event generated
	RegisterEventsnotresolvedFieldEventsnotresolvedEnumGenerated RegisterEventsnotresolvedFieldEvents_notresolvedEnumType = true

	RegisterEventsnotresolvedFieldEventsnotresolvedShift = 0
	RegisterEventsnotresolvedFieldEventsnotresolvedMask  = 0x1
)

// GetEventsnotresolved Address not resolved
func (r *RegisterEventsnotresolvedType) GetEventsnotresolved() RegisterEventsnotresolvedFieldEvents_notresolvedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsnotresolvedFieldEventsnotresolvedMask) != 0
}

// SetEventsnotresolved Address not resolved
func (r *RegisterEventsnotresolvedType) SetEventsnotresolved(value RegisterEventsnotresolvedFieldEvents_notresolvedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsnotresolvedFieldEventsnotresolvedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsnotresolvedFieldEventsnotresolvedMask)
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

type RegisterIntensetFieldEndEnumType bool

const (
	// RegisterIntensetFieldEndEnumDisabled Read: Disabled
	RegisterIntensetFieldEndEnumDisabled RegisterIntensetFieldEndEnumType = false

	// RegisterIntensetFieldEndEnumEnabled Read: Enabled
	RegisterIntensetFieldEndEnumEnabled RegisterIntensetFieldEndEnumType = true

	// RegisterIntensetFieldEndEnumSet Enable
	RegisterIntensetFieldEndEnumSet RegisterIntensetFieldEndEnumType = true

	RegisterIntensetFieldEndShift = 0
	RegisterIntensetFieldEndMask  = 0x1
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

type RegisterIntensetFieldResolvedEnumType bool

const (
	// RegisterIntensetFieldResolvedEnumDisabled Read: Disabled
	RegisterIntensetFieldResolvedEnumDisabled RegisterIntensetFieldResolvedEnumType = false

	// RegisterIntensetFieldResolvedEnumEnabled Read: Enabled
	RegisterIntensetFieldResolvedEnumEnabled RegisterIntensetFieldResolvedEnumType = true

	// RegisterIntensetFieldResolvedEnumSet Enable
	RegisterIntensetFieldResolvedEnumSet RegisterIntensetFieldResolvedEnumType = true

	RegisterIntensetFieldResolvedShift = 1
	RegisterIntensetFieldResolvedMask  = 0x2
)

// GetResolved Write '1' to enable interrupt for event RESOLVED
func (r *RegisterIntensetType) GetResolved() RegisterIntensetFieldResolvedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldResolvedMask) != 0
}

// SetResolved Write '1' to enable interrupt for event RESOLVED
func (r *RegisterIntensetType) SetResolved(value RegisterIntensetFieldResolvedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldResolvedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldResolvedMask)
	}
}

type RegisterIntensetFieldNotresolvedEnumType bool

const (
	// RegisterIntensetFieldNotresolvedEnumDisabled Read: Disabled
	RegisterIntensetFieldNotresolvedEnumDisabled RegisterIntensetFieldNotresolvedEnumType = false

	// RegisterIntensetFieldNotresolvedEnumEnabled Read: Enabled
	RegisterIntensetFieldNotresolvedEnumEnabled RegisterIntensetFieldNotresolvedEnumType = true

	// RegisterIntensetFieldNotresolvedEnumSet Enable
	RegisterIntensetFieldNotresolvedEnumSet RegisterIntensetFieldNotresolvedEnumType = true

	RegisterIntensetFieldNotresolvedShift = 2
	RegisterIntensetFieldNotresolvedMask  = 0x4
)

// GetNotresolved Write '1' to enable interrupt for event NOTRESOLVED
func (r *RegisterIntensetType) GetNotresolved() RegisterIntensetFieldNotresolvedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldNotresolvedMask) != 0
}

// SetNotresolved Write '1' to enable interrupt for event NOTRESOLVED
func (r *RegisterIntensetType) SetNotresolved(value RegisterIntensetFieldNotresolvedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldNotresolvedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldNotresolvedMask)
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

type RegisterIntenclrFieldEndEnumType bool

const (
	// RegisterIntenclrFieldEndEnumDisabled Read: Disabled
	RegisterIntenclrFieldEndEnumDisabled RegisterIntenclrFieldEndEnumType = false

	// RegisterIntenclrFieldEndEnumEnabled Read: Enabled
	RegisterIntenclrFieldEndEnumEnabled RegisterIntenclrFieldEndEnumType = true

	// RegisterIntenclrFieldEndEnumClear Disable
	RegisterIntenclrFieldEndEnumClear RegisterIntenclrFieldEndEnumType = true

	RegisterIntenclrFieldEndShift = 0
	RegisterIntenclrFieldEndMask  = 0x1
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

type RegisterIntenclrFieldResolvedEnumType bool

const (
	// RegisterIntenclrFieldResolvedEnumDisabled Read: Disabled
	RegisterIntenclrFieldResolvedEnumDisabled RegisterIntenclrFieldResolvedEnumType = false

	// RegisterIntenclrFieldResolvedEnumEnabled Read: Enabled
	RegisterIntenclrFieldResolvedEnumEnabled RegisterIntenclrFieldResolvedEnumType = true

	// RegisterIntenclrFieldResolvedEnumClear Disable
	RegisterIntenclrFieldResolvedEnumClear RegisterIntenclrFieldResolvedEnumType = true

	RegisterIntenclrFieldResolvedShift = 1
	RegisterIntenclrFieldResolvedMask  = 0x2
)

// GetResolved Write '1' to disable interrupt for event RESOLVED
func (r *RegisterIntenclrType) GetResolved() RegisterIntenclrFieldResolvedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldResolvedMask) != 0
}

// SetResolved Write '1' to disable interrupt for event RESOLVED
func (r *RegisterIntenclrType) SetResolved(value RegisterIntenclrFieldResolvedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldResolvedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldResolvedMask)
	}
}

type RegisterIntenclrFieldNotresolvedEnumType bool

const (
	// RegisterIntenclrFieldNotresolvedEnumDisabled Read: Disabled
	RegisterIntenclrFieldNotresolvedEnumDisabled RegisterIntenclrFieldNotresolvedEnumType = false

	// RegisterIntenclrFieldNotresolvedEnumEnabled Read: Enabled
	RegisterIntenclrFieldNotresolvedEnumEnabled RegisterIntenclrFieldNotresolvedEnumType = true

	// RegisterIntenclrFieldNotresolvedEnumClear Disable
	RegisterIntenclrFieldNotresolvedEnumClear RegisterIntenclrFieldNotresolvedEnumType = true

	RegisterIntenclrFieldNotresolvedShift = 2
	RegisterIntenclrFieldNotresolvedMask  = 0x4
)

// GetNotresolved Write '1' to disable interrupt for event NOTRESOLVED
func (r *RegisterIntenclrType) GetNotresolved() RegisterIntenclrFieldNotresolvedEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldNotresolvedMask) != 0
}

// SetNotresolved Write '1' to disable interrupt for event NOTRESOLVED
func (r *RegisterIntenclrType) SetNotresolved(value RegisterIntenclrFieldNotresolvedEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldNotresolvedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldNotresolvedMask)
	}
}

// RegisterStatusType Resolution status
type RegisterStatusType uint32

func (r *RegisterStatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatusFieldStatusShift = 0
	RegisterStatusFieldStatusMask  = 0xf
)

// GetStatus The IRK that was used last time an address was resolved
func (r *RegisterStatusType) GetStatus() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldStatusMask) >> RegisterStatusFieldStatusShift)
}

// RegisterEnableType Enable AAR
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
	// RegisterEnableFieldEnableEnumDisabled Disable
	RegisterEnableFieldEnableEnumDisabled RegisterEnableFieldEnableEnumType = 0x0

	// RegisterEnableFieldEnableEnumEnabled Enable
	RegisterEnableFieldEnableEnumEnabled RegisterEnableFieldEnableEnumType = 0x3

	RegisterEnableFieldEnableShift = 0
	RegisterEnableFieldEnableMask  = 0x3
)

// GetEnable Enable or disable AAR
func (r *RegisterEnableType) GetEnable() RegisterEnableFieldEnableEnumType {
	return RegisterEnableFieldEnableEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEnableFieldEnableMask) >> RegisterEnableFieldEnableShift)
}

// SetEnable Enable or disable AAR
func (r *RegisterEnableType) SetEnable(value RegisterEnableFieldEnableEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnableFieldEnableMask)|(uint32(value)<<RegisterEnableFieldEnableShift))
}

// RegisterNirkType Number of IRKs
type RegisterNirkType uint32

func (r *RegisterNirkType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNirkType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNirkType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNirkType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNirkType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNirkFieldNirkShift = 0
	RegisterNirkFieldNirkMask  = 0x1f
)

// GetNirk Number of Identity Root Keys available in the IRK data structure
func (r *RegisterNirkType) GetNirk() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNirkFieldNirkMask) >> RegisterNirkFieldNirkShift)
}

// SetNirk Number of Identity Root Keys available in the IRK data structure
func (r *RegisterNirkType) SetNirk(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNirkFieldNirkMask)|(uint32(value)<<RegisterNirkFieldNirkShift))
}

// RegisterIrkptrType Pointer to IRK data structure
type RegisterIrkptrType uint32

func (r *RegisterIrkptrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIrkptrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIrkptrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIrkptrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIrkptrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIrkptrFieldIrkptrShift = 0
	RegisterIrkptrFieldIrkptrMask  = 0xffffffff
)

// GetIrkptr Pointer to the IRK data structure
func (r *RegisterIrkptrType) GetIrkptr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIrkptrFieldIrkptrMask) >> RegisterIrkptrFieldIrkptrShift)
}

// SetIrkptr Pointer to the IRK data structure
func (r *RegisterIrkptrType) SetIrkptr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIrkptrFieldIrkptrMask)|(uint32(value)<<RegisterIrkptrFieldIrkptrShift))
}

// RegisterAddrptrType Pointer to the resolvable address
type RegisterAddrptrType uint32

func (r *RegisterAddrptrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAddrptrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAddrptrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAddrptrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAddrptrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAddrptrFieldAddrptrShift = 0
	RegisterAddrptrFieldAddrptrMask  = 0xffffffff
)

// GetAddrptr Pointer to the resolvable address (6-bytes)
func (r *RegisterAddrptrType) GetAddrptr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAddrptrFieldAddrptrMask) >> RegisterAddrptrFieldAddrptrShift)
}

// SetAddrptr Pointer to the resolvable address (6-bytes)
func (r *RegisterAddrptrType) SetAddrptr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddrptrFieldAddrptrMask)|(uint32(value)<<RegisterAddrptrFieldAddrptrShift))
}

// RegisterScratchptrType Pointer to data area used for temporary storage
type RegisterScratchptrType uint32

func (r *RegisterScratchptrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScratchptrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScratchptrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScratchptrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScratchptrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScratchptrFieldScratchptrShift = 0
	RegisterScratchptrFieldScratchptrMask  = 0xffffffff
)

// GetScratchptr Pointer to a scratch data area used for temporary storage during resolution. A space of minimum 3 bytes must be reserved.
func (r *RegisterScratchptrType) GetScratchptr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterScratchptrFieldScratchptrMask) >> RegisterScratchptrFieldScratchptrShift)
}

// SetScratchptr Pointer to a scratch data area used for temporary storage during resolution. A space of minimum 3 bytes must be reserved.
func (r *RegisterScratchptrType) SetScratchptr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScratchptrFieldScratchptrMask)|(uint32(value)<<RegisterScratchptrFieldScratchptrShift))
}
