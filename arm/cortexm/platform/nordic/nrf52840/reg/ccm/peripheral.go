//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package ccm

import (
	"unsafe"
	"volatile"
)

var (
	Ccm = (*_ccm)(unsafe.Pointer(uintptr(0x4000f000)))
)

type _ccm struct {
	Tasksksgen        RegisterTasksksgenType
	Taskscrypt        RegisterTaskscryptType
	Tasksstop         RegisterTasksstopType
	Tasksrateoverride RegisterTasksrateoverrideType
	_                 [240]byte
	Eventsendksgen    RegisterEventsendksgenType
	Eventsendcrypt    RegisterEventsendcryptType
	Eventserror       RegisterEventserrorType
	_                 [244]byte
	Shorts            RegisterShortsType
	_                 [256]byte
	Intenset          RegisterIntensetType
	Intenclr          RegisterIntenclrType
	_                 [244]byte
	Micstatus         RegisterMicstatusType
	_                 [252]byte
	Enable            RegisterEnableType
	Mode              RegisterModeType
	Cnfptr            RegisterCnfptrType
	Inptr             RegisterInptrType
	Outptr            RegisterOutptrType
	Scratchptr        RegisterScratchptrType
	Maxpacketsize     RegisterMaxpacketsizeType
	Rateoverride      RegisterRateoverrideType
}

// RegisterTasksksgenType Start generation of keystream. This operation will stop by itself when completed.
type RegisterTasksksgenType uint32

func (r *RegisterTasksksgenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksksgenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksksgenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksksgenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksksgenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksksgenFieldTasks_ksgenEnumType bool

const (
	// RegisterTasksksgenFieldTasksksgenEnumTrigger Trigger task
	RegisterTasksksgenFieldTasksksgenEnumTrigger RegisterTasksksgenFieldTasks_ksgenEnumType = true

	RegisterTasksksgenFieldTasksksgenShift = 0
	RegisterTasksksgenFieldTasksksgenMask  = 0x1
)

// SetTasksksgen Start generation of keystream. This operation will stop by itself when completed.
func (r *RegisterTasksksgenType) SetTasksksgen(value RegisterTasksksgenFieldTasks_ksgenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksksgenFieldTasksksgenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksksgenFieldTasksksgenMask)
	}
}

// RegisterTaskscryptType Start encryption/decryption. This operation will stop by itself when completed.
type RegisterTaskscryptType uint32

func (r *RegisterTaskscryptType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTaskscryptType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTaskscryptType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTaskscryptType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTaskscryptType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTaskscryptFieldTasks_cryptEnumType bool

const (
	// RegisterTaskscryptFieldTaskscryptEnumTrigger Trigger task
	RegisterTaskscryptFieldTaskscryptEnumTrigger RegisterTaskscryptFieldTasks_cryptEnumType = true

	RegisterTaskscryptFieldTaskscryptShift = 0
	RegisterTaskscryptFieldTaskscryptMask  = 0x1
)

// SetTaskscrypt Start encryption/decryption. This operation will stop by itself when completed.
func (r *RegisterTaskscryptType) SetTaskscrypt(value RegisterTaskscryptFieldTasks_cryptEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTaskscryptFieldTaskscryptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTaskscryptFieldTaskscryptMask)
	}
}

// RegisterTasksstopType Stop encryption/decryption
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

// SetTasksstop Stop encryption/decryption
func (r *RegisterTasksstopType) SetTasksstop(value RegisterTasksstopFieldTasks_stopEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstopFieldTasksstopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstopFieldTasksstopMask)
	}
}

// RegisterTasksrateoverrideType Override DATARATE setting in MODE register with the contents of the RATEOVERRIDE register for any ongoing encryption/decryption
type RegisterTasksrateoverrideType uint32

func (r *RegisterTasksrateoverrideType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksrateoverrideType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksrateoverrideType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksrateoverrideType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksrateoverrideType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksrateoverrideFieldTasks_rateoverrideEnumType bool

const (
	// RegisterTasksrateoverrideFieldTasksrateoverrideEnumTrigger Trigger task
	RegisterTasksrateoverrideFieldTasksrateoverrideEnumTrigger RegisterTasksrateoverrideFieldTasks_rateoverrideEnumType = true

	RegisterTasksrateoverrideFieldTasksrateoverrideShift = 0
	RegisterTasksrateoverrideFieldTasksrateoverrideMask  = 0x1
)

// SetTasksrateoverride Override DATARATE setting in MODE register with the contents of the RATEOVERRIDE register for any ongoing encryption/decryption
func (r *RegisterTasksrateoverrideType) SetTasksrateoverride(value RegisterTasksrateoverrideFieldTasks_rateoverrideEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksrateoverrideFieldTasksrateoverrideMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksrateoverrideFieldTasksrateoverrideMask)
	}
}

// RegisterEventsendksgenType Keystream generation complete
type RegisterEventsendksgenType uint32

func (r *RegisterEventsendksgenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsendksgenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsendksgenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsendksgenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsendksgenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsendksgenFieldEvents_endksgenEnumType bool

const (
	// RegisterEventsendksgenFieldEventsendksgenEnumNotgenerated Event not generated
	RegisterEventsendksgenFieldEventsendksgenEnumNotgenerated RegisterEventsendksgenFieldEvents_endksgenEnumType = false

	// RegisterEventsendksgenFieldEventsendksgenEnumGenerated Event generated
	RegisterEventsendksgenFieldEventsendksgenEnumGenerated RegisterEventsendksgenFieldEvents_endksgenEnumType = true

	RegisterEventsendksgenFieldEventsendksgenShift = 0
	RegisterEventsendksgenFieldEventsendksgenMask  = 0x1
)

// GetEventsendksgen Keystream generation complete
func (r *RegisterEventsendksgenType) GetEventsendksgen() RegisterEventsendksgenFieldEvents_endksgenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsendksgenFieldEventsendksgenMask) != 0
}

// SetEventsendksgen Keystream generation complete
func (r *RegisterEventsendksgenType) SetEventsendksgen(value RegisterEventsendksgenFieldEvents_endksgenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsendksgenFieldEventsendksgenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsendksgenFieldEventsendksgenMask)
	}
}

// RegisterEventsendcryptType Encrypt/decrypt complete
type RegisterEventsendcryptType uint32

func (r *RegisterEventsendcryptType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsendcryptType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsendcryptType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsendcryptType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsendcryptType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsendcryptFieldEvents_endcryptEnumType bool

const (
	// RegisterEventsendcryptFieldEventsendcryptEnumNotgenerated Event not generated
	RegisterEventsendcryptFieldEventsendcryptEnumNotgenerated RegisterEventsendcryptFieldEvents_endcryptEnumType = false

	// RegisterEventsendcryptFieldEventsendcryptEnumGenerated Event generated
	RegisterEventsendcryptFieldEventsendcryptEnumGenerated RegisterEventsendcryptFieldEvents_endcryptEnumType = true

	RegisterEventsendcryptFieldEventsendcryptShift = 0
	RegisterEventsendcryptFieldEventsendcryptMask  = 0x1
)

// GetEventsendcrypt Encrypt/decrypt complete
func (r *RegisterEventsendcryptType) GetEventsendcrypt() RegisterEventsendcryptFieldEvents_endcryptEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsendcryptFieldEventsendcryptMask) != 0
}

// SetEventsendcrypt Encrypt/decrypt complete
func (r *RegisterEventsendcryptType) SetEventsendcrypt(value RegisterEventsendcryptFieldEvents_endcryptEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsendcryptFieldEventsendcryptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsendcryptFieldEventsendcryptMask)
	}
}

// RegisterEventserrorType Deprecated register - CCM error event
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

// GetEventserror Deprecated field - CCM error event
func (r *RegisterEventserrorType) GetEventserror() RegisterEventserrorFieldEvents_errorEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventserrorFieldEventserrorMask) != 0
}

// SetEventserror Deprecated field - CCM error event
func (r *RegisterEventserrorType) SetEventserror(value RegisterEventserrorFieldEvents_errorEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventserrorFieldEventserrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventserrorFieldEventserrorMask)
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

type RegisterShortsFieldEndksgen_cryptEnumType bool

const (
	// RegisterShortsFieldEndksgencryptEnumDisabled Disable shortcut
	RegisterShortsFieldEndksgencryptEnumDisabled RegisterShortsFieldEndksgen_cryptEnumType = false

	// RegisterShortsFieldEndksgencryptEnumEnabled Enable shortcut
	RegisterShortsFieldEndksgencryptEnumEnabled RegisterShortsFieldEndksgen_cryptEnumType = true

	RegisterShortsFieldEndksgencryptShift = 0
	RegisterShortsFieldEndksgencryptMask  = 0x1
)

// GetEndksgencrypt Shortcut between event ENDKSGEN and task CRYPT
func (r *RegisterShortsType) GetEndksgencrypt() RegisterShortsFieldEndksgen_cryptEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShortsFieldEndksgencryptMask) != 0
}

// SetEndksgencrypt Shortcut between event ENDKSGEN and task CRYPT
func (r *RegisterShortsType) SetEndksgencrypt(value RegisterShortsFieldEndksgen_cryptEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShortsFieldEndksgencryptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShortsFieldEndksgencryptMask)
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

type RegisterIntensetFieldEndksgenEnumType bool

const (
	// RegisterIntensetFieldEndksgenEnumDisabled Read: Disabled
	RegisterIntensetFieldEndksgenEnumDisabled RegisterIntensetFieldEndksgenEnumType = false

	// RegisterIntensetFieldEndksgenEnumEnabled Read: Enabled
	RegisterIntensetFieldEndksgenEnumEnabled RegisterIntensetFieldEndksgenEnumType = true

	// RegisterIntensetFieldEndksgenEnumSet Enable
	RegisterIntensetFieldEndksgenEnumSet RegisterIntensetFieldEndksgenEnumType = true

	RegisterIntensetFieldEndksgenShift = 0
	RegisterIntensetFieldEndksgenMask  = 0x1
)

// GetEndksgen Write '1' to enable interrupt for event ENDKSGEN
func (r *RegisterIntensetType) GetEndksgen() RegisterIntensetFieldEndksgenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEndksgenMask) != 0
}

// SetEndksgen Write '1' to enable interrupt for event ENDKSGEN
func (r *RegisterIntensetType) SetEndksgen(value RegisterIntensetFieldEndksgenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEndksgenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEndksgenMask)
	}
}

type RegisterIntensetFieldEndcryptEnumType bool

const (
	// RegisterIntensetFieldEndcryptEnumDisabled Read: Disabled
	RegisterIntensetFieldEndcryptEnumDisabled RegisterIntensetFieldEndcryptEnumType = false

	// RegisterIntensetFieldEndcryptEnumEnabled Read: Enabled
	RegisterIntensetFieldEndcryptEnumEnabled RegisterIntensetFieldEndcryptEnumType = true

	// RegisterIntensetFieldEndcryptEnumSet Enable
	RegisterIntensetFieldEndcryptEnumSet RegisterIntensetFieldEndcryptEnumType = true

	RegisterIntensetFieldEndcryptShift = 1
	RegisterIntensetFieldEndcryptMask  = 0x2
)

// GetEndcrypt Write '1' to enable interrupt for event ENDCRYPT
func (r *RegisterIntensetType) GetEndcrypt() RegisterIntensetFieldEndcryptEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEndcryptMask) != 0
}

// SetEndcrypt Write '1' to enable interrupt for event ENDCRYPT
func (r *RegisterIntensetType) SetEndcrypt(value RegisterIntensetFieldEndcryptEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldEndcryptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldEndcryptMask)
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

	RegisterIntensetFieldErrorShift = 2
	RegisterIntensetFieldErrorMask  = 0x4
)

// GetError Deprecated intsetfield - Write '1' to enable interrupt for event ERROR
func (r *RegisterIntensetType) GetError() RegisterIntensetFieldErrorEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldErrorMask) != 0
}

// SetError Deprecated intsetfield - Write '1' to enable interrupt for event ERROR
func (r *RegisterIntensetType) SetError(value RegisterIntensetFieldErrorEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldErrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldErrorMask)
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

type RegisterIntenclrFieldEndksgenEnumType bool

const (
	// RegisterIntenclrFieldEndksgenEnumDisabled Read: Disabled
	RegisterIntenclrFieldEndksgenEnumDisabled RegisterIntenclrFieldEndksgenEnumType = false

	// RegisterIntenclrFieldEndksgenEnumEnabled Read: Enabled
	RegisterIntenclrFieldEndksgenEnumEnabled RegisterIntenclrFieldEndksgenEnumType = true

	// RegisterIntenclrFieldEndksgenEnumClear Disable
	RegisterIntenclrFieldEndksgenEnumClear RegisterIntenclrFieldEndksgenEnumType = true

	RegisterIntenclrFieldEndksgenShift = 0
	RegisterIntenclrFieldEndksgenMask  = 0x1
)

// GetEndksgen Write '1' to disable interrupt for event ENDKSGEN
func (r *RegisterIntenclrType) GetEndksgen() RegisterIntenclrFieldEndksgenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEndksgenMask) != 0
}

// SetEndksgen Write '1' to disable interrupt for event ENDKSGEN
func (r *RegisterIntenclrType) SetEndksgen(value RegisterIntenclrFieldEndksgenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEndksgenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEndksgenMask)
	}
}

type RegisterIntenclrFieldEndcryptEnumType bool

const (
	// RegisterIntenclrFieldEndcryptEnumDisabled Read: Disabled
	RegisterIntenclrFieldEndcryptEnumDisabled RegisterIntenclrFieldEndcryptEnumType = false

	// RegisterIntenclrFieldEndcryptEnumEnabled Read: Enabled
	RegisterIntenclrFieldEndcryptEnumEnabled RegisterIntenclrFieldEndcryptEnumType = true

	// RegisterIntenclrFieldEndcryptEnumClear Disable
	RegisterIntenclrFieldEndcryptEnumClear RegisterIntenclrFieldEndcryptEnumType = true

	RegisterIntenclrFieldEndcryptShift = 1
	RegisterIntenclrFieldEndcryptMask  = 0x2
)

// GetEndcrypt Write '1' to disable interrupt for event ENDCRYPT
func (r *RegisterIntenclrType) GetEndcrypt() RegisterIntenclrFieldEndcryptEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEndcryptMask) != 0
}

// SetEndcrypt Write '1' to disable interrupt for event ENDCRYPT
func (r *RegisterIntenclrType) SetEndcrypt(value RegisterIntenclrFieldEndcryptEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldEndcryptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldEndcryptMask)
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

	RegisterIntenclrFieldErrorShift = 2
	RegisterIntenclrFieldErrorMask  = 0x4
)

// GetError Deprecated intclrfield - Write '1' to disable interrupt for event ERROR
func (r *RegisterIntenclrType) GetError() RegisterIntenclrFieldErrorEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldErrorMask) != 0
}

// SetError Deprecated intclrfield - Write '1' to disable interrupt for event ERROR
func (r *RegisterIntenclrType) SetError(value RegisterIntenclrFieldErrorEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldErrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldErrorMask)
	}
}

// RegisterMicstatusType MIC check result
type RegisterMicstatusType uint32

func (r *RegisterMicstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMicstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMicstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMicstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMicstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMicstatusFieldMicstatusEnumType bool

const (
	// RegisterMicstatusFieldMicstatusEnumCheckfailed MIC check failed
	RegisterMicstatusFieldMicstatusEnumCheckfailed RegisterMicstatusFieldMicstatusEnumType = false

	// RegisterMicstatusFieldMicstatusEnumCheckpassed MIC check passed
	RegisterMicstatusFieldMicstatusEnumCheckpassed RegisterMicstatusFieldMicstatusEnumType = true

	RegisterMicstatusFieldMicstatusShift = 0
	RegisterMicstatusFieldMicstatusMask  = 0x1
)

// GetMicstatus The result of the MIC check performed during the previous decryption operation
func (r *RegisterMicstatusType) GetMicstatus() RegisterMicstatusFieldMicstatusEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMicstatusFieldMicstatusMask) != 0
}

// RegisterEnableType Enable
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
	RegisterEnableFieldEnableEnumEnabled RegisterEnableFieldEnableEnumType = 0x2

	RegisterEnableFieldEnableShift = 0
	RegisterEnableFieldEnableMask  = 0x3
)

// GetEnable Enable or disable CCM
func (r *RegisterEnableType) GetEnable() RegisterEnableFieldEnableEnumType {
	return RegisterEnableFieldEnableEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEnableFieldEnableMask) >> RegisterEnableFieldEnableShift)
}

// SetEnable Enable or disable CCM
func (r *RegisterEnableType) SetEnable(value RegisterEnableFieldEnableEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnableFieldEnableMask)|(uint32(value)<<RegisterEnableFieldEnableShift))
}

// RegisterModeType Operation mode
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

type RegisterModeFieldModeEnumType bool

const (
	// RegisterModeFieldModeEnumEncryption AES CCM packet encryption mode
	RegisterModeFieldModeEnumEncryption RegisterModeFieldModeEnumType = false

	// RegisterModeFieldModeEnumDecryption AES CCM packet decryption mode
	RegisterModeFieldModeEnumDecryption RegisterModeFieldModeEnumType = true

	RegisterModeFieldModeShift = 0
	RegisterModeFieldModeMask  = 0x1
)

// GetMode The mode of operation to be used. The settings in this register apply whenever either the KSGEN or CRYPT tasks are triggered.
func (r *RegisterModeType) GetMode() RegisterModeFieldModeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterModeFieldModeMask) != 0
}

// SetMode The mode of operation to be used. The settings in this register apply whenever either the KSGEN or CRYPT tasks are triggered.
func (r *RegisterModeType) SetMode(value RegisterModeFieldModeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterModeFieldModeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterModeFieldModeMask)
	}
}

type RegisterModeFieldDatarateEnumType uint8

const (
	// RegisterModeFieldDatarateEnum1mbit 1 Mbps
	RegisterModeFieldDatarateEnum1mbit RegisterModeFieldDatarateEnumType = 0x0

	// RegisterModeFieldDatarateEnum2mbit 2 Mbps
	RegisterModeFieldDatarateEnum2mbit RegisterModeFieldDatarateEnumType = 0x1

	// RegisterModeFieldDatarateEnum125kbps 125 Kbps
	RegisterModeFieldDatarateEnum125kbps RegisterModeFieldDatarateEnumType = 0x2

	// RegisterModeFieldDatarateEnum500kbps 500 Kbps
	RegisterModeFieldDatarateEnum500kbps RegisterModeFieldDatarateEnumType = 0x3

	RegisterModeFieldDatarateShift = 16
	RegisterModeFieldDatarateMask  = 0x30000
)

// GetDatarate Radio data rate that the CCM shall run synchronous with
func (r *RegisterModeType) GetDatarate() RegisterModeFieldDatarateEnumType {
	return RegisterModeFieldDatarateEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterModeFieldDatarateMask) >> RegisterModeFieldDatarateShift)
}

// SetDatarate Radio data rate that the CCM shall run synchronous with
func (r *RegisterModeType) SetDatarate(value RegisterModeFieldDatarateEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterModeFieldDatarateMask)|(uint32(value)<<RegisterModeFieldDatarateShift))
}

type RegisterModeFieldLengthEnumType bool

const (
	// RegisterModeFieldLengthEnumDefault Default length. Effective length of LENGTH field in encrypted/decrypted packet is 5 bits. A keystream for packet payloads up to 27 bytes will be generated.
	RegisterModeFieldLengthEnumDefault RegisterModeFieldLengthEnumType = false

	// RegisterModeFieldLengthEnumExtended Extended length. Effective length of LENGTH field in encrypted/decrypted packet is 8 bits. A keystream for packet payloads up to MAXPACKETSIZE bytes will be generated.
	RegisterModeFieldLengthEnumExtended RegisterModeFieldLengthEnumType = true

	RegisterModeFieldLengthShift = 24
	RegisterModeFieldLengthMask  = 0x1000000
)

// GetLength Packet length configuration
func (r *RegisterModeType) GetLength() RegisterModeFieldLengthEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterModeFieldLengthMask) != 0
}

// SetLength Packet length configuration
func (r *RegisterModeType) SetLength(value RegisterModeFieldLengthEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterModeFieldLengthMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterModeFieldLengthMask)
	}
}

// RegisterCnfptrType Pointer to data structure holding AES key and NONCE vector
type RegisterCnfptrType uint32

func (r *RegisterCnfptrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCnfptrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCnfptrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCnfptrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCnfptrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCnfptrFieldCnfptrShift = 0
	RegisterCnfptrFieldCnfptrMask  = 0xffffffff
)

// GetCnfptr Pointer to the data structure holding the AES key and the CCM NONCE vector (see Table 1 CCM data structure overview)
func (r *RegisterCnfptrType) GetCnfptr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCnfptrFieldCnfptrMask) >> RegisterCnfptrFieldCnfptrShift)
}

// SetCnfptr Pointer to the data structure holding the AES key and the CCM NONCE vector (see Table 1 CCM data structure overview)
func (r *RegisterCnfptrType) SetCnfptr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCnfptrFieldCnfptrMask)|(uint32(value)<<RegisterCnfptrFieldCnfptrShift))
}

// RegisterInptrType Input pointer
type RegisterInptrType uint32

func (r *RegisterInptrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInptrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInptrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInptrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInptrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInptrFieldInptrShift = 0
	RegisterInptrFieldInptrMask  = 0xffffffff
)

// GetInptr Input pointer
func (r *RegisterInptrType) GetInptr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInptrFieldInptrMask) >> RegisterInptrFieldInptrShift)
}

// SetInptr Input pointer
func (r *RegisterInptrType) SetInptr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInptrFieldInptrMask)|(uint32(value)<<RegisterInptrFieldInptrShift))
}

// RegisterOutptrType Output pointer
type RegisterOutptrType uint32

func (r *RegisterOutptrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutptrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutptrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutptrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutptrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutptrFieldOutptrShift = 0
	RegisterOutptrFieldOutptrMask  = 0xffffffff
)

// GetOutptr Output pointer
func (r *RegisterOutptrType) GetOutptr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutptrFieldOutptrMask) >> RegisterOutptrFieldOutptrShift)
}

// SetOutptr Output pointer
func (r *RegisterOutptrType) SetOutptr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutptrFieldOutptrMask)|(uint32(value)<<RegisterOutptrFieldOutptrShift))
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

// GetScratchptr Pointer to a scratch data area used for temporary storage during keystream generation, MIC generation and encryption/decryption.
func (r *RegisterScratchptrType) GetScratchptr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterScratchptrFieldScratchptrMask) >> RegisterScratchptrFieldScratchptrShift)
}

// SetScratchptr Pointer to a scratch data area used for temporary storage during keystream generation, MIC generation and encryption/decryption.
func (r *RegisterScratchptrType) SetScratchptr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScratchptrFieldScratchptrMask)|(uint32(value)<<RegisterScratchptrFieldScratchptrShift))
}

// RegisterMaxpacketsizeType Length of keystream generated when MODE.LENGTH = Extended.
type RegisterMaxpacketsizeType uint32

func (r *RegisterMaxpacketsizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMaxpacketsizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMaxpacketsizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMaxpacketsizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMaxpacketsizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMaxpacketsizeFieldMaxpacketsizeShift = 0
	RegisterMaxpacketsizeFieldMaxpacketsizeMask  = 0xff
)

// GetMaxpacketsize Length of keystream generated when MODE.LENGTH = Extended. This value must be greater or equal to the subsequent packet payload to be encrypted/decrypted.
func (r *RegisterMaxpacketsizeType) GetMaxpacketsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMaxpacketsizeFieldMaxpacketsizeMask) >> RegisterMaxpacketsizeFieldMaxpacketsizeShift)
}

// SetMaxpacketsize Length of keystream generated when MODE.LENGTH = Extended. This value must be greater or equal to the subsequent packet payload to be encrypted/decrypted.
func (r *RegisterMaxpacketsizeType) SetMaxpacketsize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMaxpacketsizeFieldMaxpacketsizeMask)|(uint32(value)<<RegisterMaxpacketsizeFieldMaxpacketsizeShift))
}

// RegisterRateoverrideType Data rate override setting.
type RegisterRateoverrideType uint32

func (r *RegisterRateoverrideType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRateoverrideType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRateoverrideType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRateoverrideType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRateoverrideType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRateoverrideFieldRateoverrideEnumType uint8

const (
	// RegisterRateoverrideFieldRateoverrideEnum1mbit 1 Mbps
	RegisterRateoverrideFieldRateoverrideEnum1mbit RegisterRateoverrideFieldRateoverrideEnumType = 0x0

	// RegisterRateoverrideFieldRateoverrideEnum2mbit 2 Mbps
	RegisterRateoverrideFieldRateoverrideEnum2mbit RegisterRateoverrideFieldRateoverrideEnumType = 0x1

	// RegisterRateoverrideFieldRateoverrideEnum125kbps 125 Kbps
	RegisterRateoverrideFieldRateoverrideEnum125kbps RegisterRateoverrideFieldRateoverrideEnumType = 0x2

	// RegisterRateoverrideFieldRateoverrideEnum500kbps 500 Kbps
	RegisterRateoverrideFieldRateoverrideEnum500kbps RegisterRateoverrideFieldRateoverrideEnumType = 0x3

	RegisterRateoverrideFieldRateoverrideShift = 0
	RegisterRateoverrideFieldRateoverrideMask  = 0x3
)

// GetRateoverride Data rate override setting.
func (r *RegisterRateoverrideType) GetRateoverride() RegisterRateoverrideFieldRateoverrideEnumType {
	return RegisterRateoverrideFieldRateoverrideEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRateoverrideFieldRateoverrideMask) >> RegisterRateoverrideFieldRateoverrideShift)
}

// SetRateoverride Data rate override setting.
func (r *RegisterRateoverrideType) SetRateoverride(value RegisterRateoverrideFieldRateoverrideEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRateoverrideFieldRateoverrideMask)|(uint32(value)<<RegisterRateoverrideFieldRateoverrideShift))
}
