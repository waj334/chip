//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package ecb

import (
	"unsafe"
	"volatile"
)

var (
	Ecb = (*_ecb)(unsafe.Pointer(uintptr(0x4000e000)))
)

type _ecb struct {
	Tasksstartecb  RegisterTasksstartecbType
	Tasksstopecb   RegisterTasksstopecbType
	_              [248]byte
	Eventsendecb   RegisterEventsendecbType
	Eventserrorecb RegisterEventserrorecbType
	_              [508]byte
	Intenset       RegisterIntensetType
	Intenclr       RegisterIntenclrType
	_              [504]byte
	Ecbdataptr     RegisterEcbdataptrType
}

// RegisterTasksstartecbType Start ECB block encrypt
type RegisterTasksstartecbType uint32

func (r *RegisterTasksstartecbType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksstartecbType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksstartecbType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksstartecbType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksstartecbType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksstartecbFieldTasks_startecbEnumType bool

const (
	// RegisterTasksstartecbFieldTasksstartecbEnumTrigger Trigger task
	RegisterTasksstartecbFieldTasksstartecbEnumTrigger RegisterTasksstartecbFieldTasks_startecbEnumType = true

	RegisterTasksstartecbFieldTasksstartecbShift = 0
	RegisterTasksstartecbFieldTasksstartecbMask  = 0x1
)

// SetTasksstartecb Start ECB block encrypt
func (r *RegisterTasksstartecbType) SetTasksstartecb(value RegisterTasksstartecbFieldTasks_startecbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstartecbFieldTasksstartecbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstartecbFieldTasksstartecbMask)
	}
}

// RegisterTasksstopecbType Abort a possible executing ECB operation
type RegisterTasksstopecbType uint32

func (r *RegisterTasksstopecbType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTasksstopecbType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTasksstopecbType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTasksstopecbType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTasksstopecbType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTasksstopecbFieldTasks_stopecbEnumType bool

const (
	// RegisterTasksstopecbFieldTasksstopecbEnumTrigger Trigger task
	RegisterTasksstopecbFieldTasksstopecbEnumTrigger RegisterTasksstopecbFieldTasks_stopecbEnumType = true

	RegisterTasksstopecbFieldTasksstopecbShift = 0
	RegisterTasksstopecbFieldTasksstopecbMask  = 0x1
)

// SetTasksstopecb Abort a possible executing ECB operation
func (r *RegisterTasksstopecbType) SetTasksstopecb(value RegisterTasksstopecbFieldTasks_stopecbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTasksstopecbFieldTasksstopecbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTasksstopecbFieldTasksstopecbMask)
	}
}

// RegisterEventsendecbType ECB block encrypt complete
type RegisterEventsendecbType uint32

func (r *RegisterEventsendecbType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventsendecbType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventsendecbType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventsendecbType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventsendecbType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventsendecbFieldEvents_endecbEnumType bool

const (
	// RegisterEventsendecbFieldEventsendecbEnumNotgenerated Event not generated
	RegisterEventsendecbFieldEventsendecbEnumNotgenerated RegisterEventsendecbFieldEvents_endecbEnumType = false

	// RegisterEventsendecbFieldEventsendecbEnumGenerated Event generated
	RegisterEventsendecbFieldEventsendecbEnumGenerated RegisterEventsendecbFieldEvents_endecbEnumType = true

	RegisterEventsendecbFieldEventsendecbShift = 0
	RegisterEventsendecbFieldEventsendecbMask  = 0x1
)

// GetEventsendecb ECB block encrypt complete
func (r *RegisterEventsendecbType) GetEventsendecb() RegisterEventsendecbFieldEvents_endecbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventsendecbFieldEventsendecbMask) != 0
}

// SetEventsendecb ECB block encrypt complete
func (r *RegisterEventsendecbType) SetEventsendecb(value RegisterEventsendecbFieldEvents_endecbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventsendecbFieldEventsendecbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventsendecbFieldEventsendecbMask)
	}
}

// RegisterEventserrorecbType ECB block encrypt aborted because of a STOPECB task or due to an error
type RegisterEventserrorecbType uint32

func (r *RegisterEventserrorecbType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEventserrorecbType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEventserrorecbType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEventserrorecbType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEventserrorecbType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEventserrorecbFieldEvents_errorecbEnumType bool

const (
	// RegisterEventserrorecbFieldEventserrorecbEnumNotgenerated Event not generated
	RegisterEventserrorecbFieldEventserrorecbEnumNotgenerated RegisterEventserrorecbFieldEvents_errorecbEnumType = false

	// RegisterEventserrorecbFieldEventserrorecbEnumGenerated Event generated
	RegisterEventserrorecbFieldEventserrorecbEnumGenerated RegisterEventserrorecbFieldEvents_errorecbEnumType = true

	RegisterEventserrorecbFieldEventserrorecbShift = 0
	RegisterEventserrorecbFieldEventserrorecbMask  = 0x1
)

// GetEventserrorecb ECB block encrypt aborted because of a STOPECB task or due to an error
func (r *RegisterEventserrorecbType) GetEventserrorecb() RegisterEventserrorecbFieldEvents_errorecbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEventserrorecbFieldEventserrorecbMask) != 0
}

// SetEventserrorecb ECB block encrypt aborted because of a STOPECB task or due to an error
func (r *RegisterEventserrorecbType) SetEventserrorecb(value RegisterEventserrorecbFieldEvents_errorecbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEventserrorecbFieldEventserrorecbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEventserrorecbFieldEventserrorecbMask)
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

type RegisterIntensetFieldEndecbEnumType bool

const (
	// RegisterIntensetFieldEndecbEnumDisabled Read: Disabled
	RegisterIntensetFieldEndecbEnumDisabled RegisterIntensetFieldEndecbEnumType = false

	// RegisterIntensetFieldEndecbEnumEnabled Read: Enabled
	RegisterIntensetFieldEndecbEnumEnabled RegisterIntensetFieldEndecbEnumType = true

	// RegisterIntensetFieldEndecbEnumSet Enable
	RegisterIntensetFieldEndecbEnumSet RegisterIntensetFieldEndecbEnumType = true

	RegisterIntensetFieldEndecbShift = 0
	RegisterIntensetFieldEndecbMask  = 0x1
)

// GetEndecb Write '1' to enable interrupt for event ENDECB
func (r *RegisterIntensetType) GetEndecb() RegisterIntensetFieldEndecbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldEndecbMask) != 0
}

// SetEndecb Write '1' to enable interrupt for event ENDECB
//
// SetEndecb sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetEndecb() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldEndecbMask)
}

type RegisterIntensetFieldErrorecbEnumType bool

const (
	// RegisterIntensetFieldErrorecbEnumDisabled Read: Disabled
	RegisterIntensetFieldErrorecbEnumDisabled RegisterIntensetFieldErrorecbEnumType = false

	// RegisterIntensetFieldErrorecbEnumEnabled Read: Enabled
	RegisterIntensetFieldErrorecbEnumEnabled RegisterIntensetFieldErrorecbEnumType = true

	// RegisterIntensetFieldErrorecbEnumSet Enable
	RegisterIntensetFieldErrorecbEnumSet RegisterIntensetFieldErrorecbEnumType = true

	RegisterIntensetFieldErrorecbShift = 1
	RegisterIntensetFieldErrorecbMask  = 0x2
)

// GetErrorecb Write '1' to enable interrupt for event ERRORECB
func (r *RegisterIntensetType) GetErrorecb() RegisterIntensetFieldErrorecbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldErrorecbMask) != 0
}

// SetErrorecb Write '1' to enable interrupt for event ERRORECB
//
// SetErrorecb sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetErrorecb() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldErrorecbMask)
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

type RegisterIntenclrFieldEndecbEnumType bool

const (
	// RegisterIntenclrFieldEndecbEnumDisabled Read: Disabled
	RegisterIntenclrFieldEndecbEnumDisabled RegisterIntenclrFieldEndecbEnumType = false

	// RegisterIntenclrFieldEndecbEnumEnabled Read: Enabled
	RegisterIntenclrFieldEndecbEnumEnabled RegisterIntenclrFieldEndecbEnumType = true

	// RegisterIntenclrFieldEndecbEnumClear Disable
	RegisterIntenclrFieldEndecbEnumClear RegisterIntenclrFieldEndecbEnumType = true

	RegisterIntenclrFieldEndecbShift = 0
	RegisterIntenclrFieldEndecbMask  = 0x1
)

// GetEndecb Write '1' to disable interrupt for event ENDECB
func (r *RegisterIntenclrType) GetEndecb() RegisterIntenclrFieldEndecbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldEndecbMask) != 0
}

// ClearEndecb Write '1' to disable interrupt for event ENDECB
//
// ClearEndecb clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearEndecb() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldEndecbMask)
}

type RegisterIntenclrFieldErrorecbEnumType bool

const (
	// RegisterIntenclrFieldErrorecbEnumDisabled Read: Disabled
	RegisterIntenclrFieldErrorecbEnumDisabled RegisterIntenclrFieldErrorecbEnumType = false

	// RegisterIntenclrFieldErrorecbEnumEnabled Read: Enabled
	RegisterIntenclrFieldErrorecbEnumEnabled RegisterIntenclrFieldErrorecbEnumType = true

	// RegisterIntenclrFieldErrorecbEnumClear Disable
	RegisterIntenclrFieldErrorecbEnumClear RegisterIntenclrFieldErrorecbEnumType = true

	RegisterIntenclrFieldErrorecbShift = 1
	RegisterIntenclrFieldErrorecbMask  = 0x2
)

// GetErrorecb Write '1' to disable interrupt for event ERRORECB
func (r *RegisterIntenclrType) GetErrorecb() RegisterIntenclrFieldErrorecbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldErrorecbMask) != 0
}

// ClearErrorecb Write '1' to disable interrupt for event ERRORECB
//
// ClearErrorecb clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearErrorecb() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldErrorecbMask)
}

// RegisterEcbdataptrType ECB block encrypt memory pointers
type RegisterEcbdataptrType uint32

func (r *RegisterEcbdataptrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEcbdataptrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEcbdataptrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEcbdataptrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEcbdataptrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEcbdataptrFieldEcbdataptrShift = 0
	RegisterEcbdataptrFieldEcbdataptrMask  = 0xffffffff
)

// GetEcbdataptr Pointer to the ECB data structure (see Table 1 ECB data structure overview)
func (r *RegisterEcbdataptrType) GetEcbdataptr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterEcbdataptrFieldEcbdataptrMask) >> RegisterEcbdataptrFieldEcbdataptrShift)
}

// SetEcbdataptr Pointer to the ECB data structure (see Table 1 ECB data structure overview)
func (r *RegisterEcbdataptrType) SetEcbdataptr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEcbdataptrFieldEcbdataptrMask)|(uint32(value)<<RegisterEcbdataptrFieldEcbdataptrShift))
}
