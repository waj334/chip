//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package supc

import (
	"unsafe"
	"volatile"
)

var (
	Supc = (*_supc)(unsafe.Pointer(uintptr(0x40001800)))
)

type _supc struct {
	Intenclr RegisterIntenclrType
	Intenset RegisterIntensetType
	Intflag  RegisterIntflagType
	Status   RegisterStatusType
	Bod33    RegisterBod33Type
	_        [4]byte
	Vreg     RegisterVregType
	Vref     RegisterVrefType
	Bbps     RegisterBbpsType
	Bkout    RegisterBkoutType
	Bkin     RegisterBkinType
}

// RegisterIntenclrType Interrupt Enable Clear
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

const (
	RegisterIntenclrFieldBod33rdyShift = 0
	RegisterIntenclrFieldBod33rdyMask  = 0x1
)

// GetBod33rdy BOD33 Ready
func (r *RegisterIntenclrType) GetBod33rdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldBod33rdyMask) != 0
}

// SetBod33rdy BOD33 Ready
func (r *RegisterIntenclrType) SetBod33rdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldBod33rdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldBod33rdyMask)
	}
}

const (
	RegisterIntenclrFieldBod33detShift = 1
	RegisterIntenclrFieldBod33detMask  = 0x2
)

// GetBod33det BOD33 Detection
func (r *RegisterIntenclrType) GetBod33det() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldBod33detMask) != 0
}

// SetBod33det BOD33 Detection
func (r *RegisterIntenclrType) SetBod33det(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldBod33detMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldBod33detMask)
	}
}

const (
	RegisterIntenclrFieldB33srdyShift = 2
	RegisterIntenclrFieldB33srdyMask  = 0x4
)

// GetB33srdy BOD33 Synchronization Ready
func (r *RegisterIntenclrType) GetB33srdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldB33srdyMask) != 0
}

// SetB33srdy BOD33 Synchronization Ready
func (r *RegisterIntenclrType) SetB33srdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldB33srdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldB33srdyMask)
	}
}

const (
	RegisterIntenclrFieldVregrdyShift = 8
	RegisterIntenclrFieldVregrdyMask  = 0x100
)

// GetVregrdy Voltage Regulator Ready
func (r *RegisterIntenclrType) GetVregrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldVregrdyMask) != 0
}

// SetVregrdy Voltage Regulator Ready
func (r *RegisterIntenclrType) SetVregrdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldVregrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldVregrdyMask)
	}
}

const (
	RegisterIntenclrFieldVcorerdyShift = 10
	RegisterIntenclrFieldVcorerdyMask  = 0x400
)

// GetVcorerdy VDDCORE Ready
func (r *RegisterIntenclrType) GetVcorerdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldVcorerdyMask) != 0
}

// SetVcorerdy VDDCORE Ready
func (r *RegisterIntenclrType) SetVcorerdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenclrFieldVcorerdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenclrFieldVcorerdyMask)
	}
}

// RegisterIntensetType Interrupt Enable Set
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

const (
	RegisterIntensetFieldBod33rdyShift = 0
	RegisterIntensetFieldBod33rdyMask  = 0x1
)

// GetBod33rdy BOD33 Ready
func (r *RegisterIntensetType) GetBod33rdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldBod33rdyMask) != 0
}

// SetBod33rdy BOD33 Ready
func (r *RegisterIntensetType) SetBod33rdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldBod33rdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldBod33rdyMask)
	}
}

const (
	RegisterIntensetFieldBod33detShift = 1
	RegisterIntensetFieldBod33detMask  = 0x2
)

// GetBod33det BOD33 Detection
func (r *RegisterIntensetType) GetBod33det() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldBod33detMask) != 0
}

// SetBod33det BOD33 Detection
func (r *RegisterIntensetType) SetBod33det(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldBod33detMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldBod33detMask)
	}
}

const (
	RegisterIntensetFieldB33srdyShift = 2
	RegisterIntensetFieldB33srdyMask  = 0x4
)

// GetB33srdy BOD33 Synchronization Ready
func (r *RegisterIntensetType) GetB33srdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldB33srdyMask) != 0
}

// SetB33srdy BOD33 Synchronization Ready
func (r *RegisterIntensetType) SetB33srdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldB33srdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldB33srdyMask)
	}
}

const (
	RegisterIntensetFieldVregrdyShift = 8
	RegisterIntensetFieldVregrdyMask  = 0x100
)

// GetVregrdy Voltage Regulator Ready
func (r *RegisterIntensetType) GetVregrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldVregrdyMask) != 0
}

// SetVregrdy Voltage Regulator Ready
func (r *RegisterIntensetType) SetVregrdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldVregrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldVregrdyMask)
	}
}

const (
	RegisterIntensetFieldVcorerdyShift = 10
	RegisterIntensetFieldVcorerdyMask  = 0x400
)

// GetVcorerdy VDDCORE Ready
func (r *RegisterIntensetType) GetVcorerdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldVcorerdyMask) != 0
}

// SetVcorerdy VDDCORE Ready
func (r *RegisterIntensetType) SetVcorerdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntensetFieldVcorerdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntensetFieldVcorerdyMask)
	}
}

// RegisterIntflagType Interrupt Flag Status and Clear
type RegisterIntflagType uint32

func (r *RegisterIntflagType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntflagType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntflagType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntflagType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntflagType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntflagFieldBod33rdyShift = 0
	RegisterIntflagFieldBod33rdyMask  = 0x1
)

// GetBod33rdy BOD33 Ready
func (r *RegisterIntflagType) GetBod33rdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldBod33rdyMask) != 0
}

// SetBod33rdy BOD33 Ready
func (r *RegisterIntflagType) SetBod33rdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldBod33rdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldBod33rdyMask)
	}
}

const (
	RegisterIntflagFieldBod33detShift = 1
	RegisterIntflagFieldBod33detMask  = 0x2
)

// GetBod33det BOD33 Detection
func (r *RegisterIntflagType) GetBod33det() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldBod33detMask) != 0
}

// SetBod33det BOD33 Detection
func (r *RegisterIntflagType) SetBod33det(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldBod33detMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldBod33detMask)
	}
}

const (
	RegisterIntflagFieldB33srdyShift = 2
	RegisterIntflagFieldB33srdyMask  = 0x4
)

// GetB33srdy BOD33 Synchronization Ready
func (r *RegisterIntflagType) GetB33srdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldB33srdyMask) != 0
}

// SetB33srdy BOD33 Synchronization Ready
func (r *RegisterIntflagType) SetB33srdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldB33srdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldB33srdyMask)
	}
}

const (
	RegisterIntflagFieldVregrdyShift = 8
	RegisterIntflagFieldVregrdyMask  = 0x100
)

// GetVregrdy Voltage Regulator Ready
func (r *RegisterIntflagType) GetVregrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldVregrdyMask) != 0
}

// SetVregrdy Voltage Regulator Ready
func (r *RegisterIntflagType) SetVregrdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldVregrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldVregrdyMask)
	}
}

const (
	RegisterIntflagFieldVcorerdyShift = 10
	RegisterIntflagFieldVcorerdyMask  = 0x400
)

// GetVcorerdy VDDCORE Ready
func (r *RegisterIntflagType) GetVcorerdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldVcorerdyMask) != 0
}

// SetVcorerdy VDDCORE Ready
func (r *RegisterIntflagType) SetVcorerdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntflagFieldVcorerdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntflagFieldVcorerdyMask)
	}
}

// RegisterStatusType Power and Clocks Status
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
	RegisterStatusFieldBod33rdyShift = 0
	RegisterStatusFieldBod33rdyMask  = 0x1
)

// GetBod33rdy BOD33 Ready
func (r *RegisterStatusType) GetBod33rdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldBod33rdyMask) != 0
}

const (
	RegisterStatusFieldBod33detShift = 1
	RegisterStatusFieldBod33detMask  = 0x2
)

// GetBod33det BOD33 Detection
func (r *RegisterStatusType) GetBod33det() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldBod33detMask) != 0
}

const (
	RegisterStatusFieldB33srdyShift = 2
	RegisterStatusFieldB33srdyMask  = 0x4
)

// GetB33srdy BOD33 Synchronization Ready
func (r *RegisterStatusType) GetB33srdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldB33srdyMask) != 0
}

const (
	RegisterStatusFieldVregrdyShift = 8
	RegisterStatusFieldVregrdyMask  = 0x100
)

// GetVregrdy Voltage Regulator Ready
func (r *RegisterStatusType) GetVregrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldVregrdyMask) != 0
}

const (
	RegisterStatusFieldVcorerdyShift = 10
	RegisterStatusFieldVcorerdyMask  = 0x400
)

// GetVcorerdy VDDCORE Ready
func (r *RegisterStatusType) GetVcorerdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldVcorerdyMask) != 0
}

// RegisterBod33Type BOD33 Control
type RegisterBod33Type uint32

func (r *RegisterBod33Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBod33Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBod33Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBod33Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBod33Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBod33FieldEnableShift = 1
	RegisterBod33FieldEnableMask  = 0x2
)

// GetEnable Enable
func (r *RegisterBod33Type) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBod33FieldEnableMask) != 0
}

// SetEnable Enable
func (r *RegisterBod33Type) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBod33FieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBod33FieldEnableMask)
	}
}

type RegisterBod33FieldActionEnumType uint8

const (
	// RegisterBod33FieldActionEnumNone No action
	RegisterBod33FieldActionEnumNone RegisterBod33FieldActionEnumType = 0x0

	// RegisterBod33FieldActionEnumReset The BOD33 generates a reset
	RegisterBod33FieldActionEnumReset RegisterBod33FieldActionEnumType = 0x1

	// RegisterBod33FieldActionEnumInt The BOD33 generates an interrupt
	RegisterBod33FieldActionEnumInt RegisterBod33FieldActionEnumType = 0x2

	// RegisterBod33FieldActionEnumBkup The BOD33 puts the device in backup sleep mode
	RegisterBod33FieldActionEnumBkup RegisterBod33FieldActionEnumType = 0x3

	RegisterBod33FieldActionShift = 2
	RegisterBod33FieldActionMask  = 0xc
)

// GetAction Action when Threshold Crossed
func (r *RegisterBod33Type) GetAction() RegisterBod33FieldActionEnumType {
	return RegisterBod33FieldActionEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterBod33FieldActionMask) >> RegisterBod33FieldActionShift)
}

// SetAction Action when Threshold Crossed
func (r *RegisterBod33Type) SetAction(value RegisterBod33FieldActionEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBod33FieldActionMask)|(uint32(value)<<RegisterBod33FieldActionShift))
}

const (
	RegisterBod33FieldStdbycfgShift = 4
	RegisterBod33FieldStdbycfgMask  = 0x10
)

// GetStdbycfg Configuration in Standby mode
func (r *RegisterBod33Type) GetStdbycfg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBod33FieldStdbycfgMask) != 0
}

// SetStdbycfg Configuration in Standby mode
func (r *RegisterBod33Type) SetStdbycfg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBod33FieldStdbycfgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBod33FieldStdbycfgMask)
	}
}

const (
	RegisterBod33FieldRunstdbyShift = 5
	RegisterBod33FieldRunstdbyMask  = 0x20
)

// GetRunstdby Run in Standby mode
func (r *RegisterBod33Type) GetRunstdby() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBod33FieldRunstdbyMask) != 0
}

// SetRunstdby Run in Standby mode
func (r *RegisterBod33Type) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBod33FieldRunstdbyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBod33FieldRunstdbyMask)
	}
}

const (
	RegisterBod33FieldRunhibShift = 6
	RegisterBod33FieldRunhibMask  = 0x40
)

// GetRunhib Run in Hibernate mode
func (r *RegisterBod33Type) GetRunhib() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBod33FieldRunhibMask) != 0
}

// SetRunhib Run in Hibernate mode
func (r *RegisterBod33Type) SetRunhib(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBod33FieldRunhibMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBod33FieldRunhibMask)
	}
}

const (
	RegisterBod33FieldRunbkupShift = 7
	RegisterBod33FieldRunbkupMask  = 0x80
)

// GetRunbkup Run in Backup mode
func (r *RegisterBod33Type) GetRunbkup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBod33FieldRunbkupMask) != 0
}

// SetRunbkup Run in Backup mode
func (r *RegisterBod33Type) SetRunbkup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBod33FieldRunbkupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBod33FieldRunbkupMask)
	}
}

const (
	RegisterBod33FieldHystShift = 8
	RegisterBod33FieldHystMask  = 0xf00
)

// GetHyst Hysteresis value
func (r *RegisterBod33Type) GetHyst() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBod33FieldHystMask) >> RegisterBod33FieldHystShift)
}

// SetHyst Hysteresis value
func (r *RegisterBod33Type) SetHyst(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBod33FieldHystMask)|(uint32(value)<<RegisterBod33FieldHystShift))
}

type RegisterBod33FieldPselEnumType uint8

const (
	// RegisterBod33FieldPselEnumNodiv Not divided
	RegisterBod33FieldPselEnumNodiv RegisterBod33FieldPselEnumType = 0x0

	// RegisterBod33FieldPselEnumDiv4 Divide clock by 4
	RegisterBod33FieldPselEnumDiv4 RegisterBod33FieldPselEnumType = 0x1

	// RegisterBod33FieldPselEnumDiv8 Divide clock by 8
	RegisterBod33FieldPselEnumDiv8 RegisterBod33FieldPselEnumType = 0x2

	// RegisterBod33FieldPselEnumDiv16 Divide clock by 16
	RegisterBod33FieldPselEnumDiv16 RegisterBod33FieldPselEnumType = 0x3

	// RegisterBod33FieldPselEnumDiv32 Divide clock by 32
	RegisterBod33FieldPselEnumDiv32 RegisterBod33FieldPselEnumType = 0x4

	// RegisterBod33FieldPselEnumDiv64 Divide clock by 64
	RegisterBod33FieldPselEnumDiv64 RegisterBod33FieldPselEnumType = 0x5

	// RegisterBod33FieldPselEnumDiv128 Divide clock by 128
	RegisterBod33FieldPselEnumDiv128 RegisterBod33FieldPselEnumType = 0x6

	// RegisterBod33FieldPselEnumDiv256 Divide clock by 256
	RegisterBod33FieldPselEnumDiv256 RegisterBod33FieldPselEnumType = 0x7

	RegisterBod33FieldPselShift = 12
	RegisterBod33FieldPselMask  = 0x7000
)

// GetPsel Prescaler Select
func (r *RegisterBod33Type) GetPsel() RegisterBod33FieldPselEnumType {
	return RegisterBod33FieldPselEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterBod33FieldPselMask) >> RegisterBod33FieldPselShift)
}

// SetPsel Prescaler Select
func (r *RegisterBod33Type) SetPsel(value RegisterBod33FieldPselEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBod33FieldPselMask)|(uint32(value)<<RegisterBod33FieldPselShift))
}

const (
	RegisterBod33FieldLevelShift = 16
	RegisterBod33FieldLevelMask  = 0xff0000
)

// GetLevel Threshold Level for VDD
func (r *RegisterBod33Type) GetLevel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBod33FieldLevelMask) >> RegisterBod33FieldLevelShift)
}

// SetLevel Threshold Level for VDD
func (r *RegisterBod33Type) SetLevel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBod33FieldLevelMask)|(uint32(value)<<RegisterBod33FieldLevelShift))
}

const (
	RegisterBod33FieldVbatlevelShift = 24
	RegisterBod33FieldVbatlevelMask  = 0xff000000
)

// GetVbatlevel Threshold Level in battery backup sleep mode for VBAT
func (r *RegisterBod33Type) GetVbatlevel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBod33FieldVbatlevelMask) >> RegisterBod33FieldVbatlevelShift)
}

// SetVbatlevel Threshold Level in battery backup sleep mode for VBAT
func (r *RegisterBod33Type) SetVbatlevel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBod33FieldVbatlevelMask)|(uint32(value)<<RegisterBod33FieldVbatlevelShift))
}

// RegisterVregType VREG Control
type RegisterVregType uint32

func (r *RegisterVregType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterVregType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterVregType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterVregType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterVregType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterVregFieldEnableShift = 1
	RegisterVregFieldEnableMask  = 0x2
)

// GetEnable Enable
func (r *RegisterVregType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVregFieldEnableMask) != 0
}

// SetEnable Enable
func (r *RegisterVregType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVregFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVregFieldEnableMask)
	}
}

type RegisterVregFieldSelEnumType bool

const (
	// RegisterVregFieldSelEnumLdo LDO selection
	RegisterVregFieldSelEnumLdo RegisterVregFieldSelEnumType = false

	// RegisterVregFieldSelEnumBuck Buck selection
	RegisterVregFieldSelEnumBuck RegisterVregFieldSelEnumType = true

	RegisterVregFieldSelShift = 2
	RegisterVregFieldSelMask  = 0x4
)

// GetSel Voltage Regulator Selection
func (r *RegisterVregType) GetSel() RegisterVregFieldSelEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVregFieldSelMask) != 0
}

// SetSel Voltage Regulator Selection
func (r *RegisterVregType) SetSel(value RegisterVregFieldSelEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVregFieldSelMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVregFieldSelMask)
	}
}

const (
	RegisterVregFieldRunbkupShift = 7
	RegisterVregFieldRunbkupMask  = 0x80
)

// GetRunbkup Run in Backup mode
func (r *RegisterVregType) GetRunbkup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVregFieldRunbkupMask) != 0
}

// SetRunbkup Run in Backup mode
func (r *RegisterVregType) SetRunbkup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVregFieldRunbkupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVregFieldRunbkupMask)
	}
}

const (
	RegisterVregFieldVsenShift = 16
	RegisterVregFieldVsenMask  = 0x10000
)

// GetVsen Voltage Scaling Enable
func (r *RegisterVregType) GetVsen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVregFieldVsenMask) != 0
}

// SetVsen Voltage Scaling Enable
func (r *RegisterVregType) SetVsen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVregFieldVsenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVregFieldVsenMask)
	}
}

const (
	RegisterVregFieldVsperShift = 24
	RegisterVregFieldVsperMask  = 0x7000000
)

// GetVsper Voltage Scaling Period
func (r *RegisterVregType) GetVsper() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterVregFieldVsperMask) >> RegisterVregFieldVsperShift)
}

// SetVsper Voltage Scaling Period
func (r *RegisterVregType) SetVsper(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterVregFieldVsperMask)|(uint32(value)<<RegisterVregFieldVsperShift))
}

// RegisterVrefType VREF Control
type RegisterVrefType uint32

func (r *RegisterVrefType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterVrefType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterVrefType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterVrefType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterVrefType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterVrefFieldTsenShift = 1
	RegisterVrefFieldTsenMask  = 0x2
)

// GetTsen Temperature Sensor Output Enable
func (r *RegisterVrefType) GetTsen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVrefFieldTsenMask) != 0
}

// SetTsen Temperature Sensor Output Enable
func (r *RegisterVrefType) SetTsen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVrefFieldTsenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVrefFieldTsenMask)
	}
}

const (
	RegisterVrefFieldVrefoeShift = 2
	RegisterVrefFieldVrefoeMask  = 0x4
)

// GetVrefoe Voltage Reference Output Enable
func (r *RegisterVrefType) GetVrefoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVrefFieldVrefoeMask) != 0
}

// SetVrefoe Voltage Reference Output Enable
func (r *RegisterVrefType) SetVrefoe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVrefFieldVrefoeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVrefFieldVrefoeMask)
	}
}

const (
	RegisterVrefFieldTsselShift = 3
	RegisterVrefFieldTsselMask  = 0x8
)

// GetTssel Temperature Sensor Selection
func (r *RegisterVrefType) GetTssel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVrefFieldTsselMask) != 0
}

// SetTssel Temperature Sensor Selection
func (r *RegisterVrefType) SetTssel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVrefFieldTsselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVrefFieldTsselMask)
	}
}

const (
	RegisterVrefFieldRunstdbyShift = 6
	RegisterVrefFieldRunstdbyMask  = 0x40
)

// GetRunstdby Run during Standby
func (r *RegisterVrefType) GetRunstdby() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVrefFieldRunstdbyMask) != 0
}

// SetRunstdby Run during Standby
func (r *RegisterVrefType) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVrefFieldRunstdbyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVrefFieldRunstdbyMask)
	}
}

const (
	RegisterVrefFieldOndemandShift = 7
	RegisterVrefFieldOndemandMask  = 0x80
)

// GetOndemand On Demand Contrl
func (r *RegisterVrefType) GetOndemand() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVrefFieldOndemandMask) != 0
}

// SetOndemand On Demand Contrl
func (r *RegisterVrefType) SetOndemand(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVrefFieldOndemandMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVrefFieldOndemandMask)
	}
}

type RegisterVrefFieldSelEnumType uint8

const (
	// RegisterVrefFieldSelEnumV_1v0 1.0V voltage reference typical value
	RegisterVrefFieldSelEnumV_1v0 RegisterVrefFieldSelEnumType = 0x0

	// RegisterVrefFieldSelEnumV_1v1 1.1V voltage reference typical value
	RegisterVrefFieldSelEnumV_1v1 RegisterVrefFieldSelEnumType = 0x1

	// RegisterVrefFieldSelEnumV_1v2 1.2V voltage reference typical value
	RegisterVrefFieldSelEnumV_1v2 RegisterVrefFieldSelEnumType = 0x2

	// RegisterVrefFieldSelEnumV_1v25 1.25V voltage reference typical value
	RegisterVrefFieldSelEnumV_1v25 RegisterVrefFieldSelEnumType = 0x3

	// RegisterVrefFieldSelEnumV_2v0 2.0V voltage reference typical value
	RegisterVrefFieldSelEnumV_2v0 RegisterVrefFieldSelEnumType = 0x4

	// RegisterVrefFieldSelEnumV_2v2 2.2V voltage reference typical value
	RegisterVrefFieldSelEnumV_2v2 RegisterVrefFieldSelEnumType = 0x5

	// RegisterVrefFieldSelEnumV_2v4 2.4V voltage reference typical value
	RegisterVrefFieldSelEnumV_2v4 RegisterVrefFieldSelEnumType = 0x6

	// RegisterVrefFieldSelEnumV_2v5 2.5V voltage reference typical value
	RegisterVrefFieldSelEnumV_2v5 RegisterVrefFieldSelEnumType = 0x7

	RegisterVrefFieldSelShift = 16
	RegisterVrefFieldSelMask  = 0xf0000
)

// GetSel Voltage Reference Selection
func (r *RegisterVrefType) GetSel() RegisterVrefFieldSelEnumType {
	return RegisterVrefFieldSelEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterVrefFieldSelMask) >> RegisterVrefFieldSelShift)
}

// SetSel Voltage Reference Selection
func (r *RegisterVrefType) SetSel(value RegisterVrefFieldSelEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterVrefFieldSelMask)|(uint32(value)<<RegisterVrefFieldSelShift))
}

// RegisterBbpsType Battery Backup Power Switch
type RegisterBbpsType uint32

func (r *RegisterBbpsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBbpsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBbpsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBbpsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBbpsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterBbpsFieldConfEnumType bool

const (
	// RegisterBbpsFieldConfEnumBod33 The power switch is handled by the BOD33
	RegisterBbpsFieldConfEnumBod33 RegisterBbpsFieldConfEnumType = false

	// RegisterBbpsFieldConfEnumForced In Backup Domain, the backup domain is always supplied by battery backup power
	RegisterBbpsFieldConfEnumForced RegisterBbpsFieldConfEnumType = true

	RegisterBbpsFieldConfShift = 0
	RegisterBbpsFieldConfMask  = 0x1
)

// GetConf Battery Backup Configuration
func (r *RegisterBbpsType) GetConf() RegisterBbpsFieldConfEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBbpsFieldConfMask) != 0
}

// SetConf Battery Backup Configuration
func (r *RegisterBbpsType) SetConf(value RegisterBbpsFieldConfEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBbpsFieldConfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBbpsFieldConfMask)
	}
}

const (
	RegisterBbpsFieldWakeenShift = 2
	RegisterBbpsFieldWakeenMask  = 0x4
)

// GetWakeen Wake Enable
func (r *RegisterBbpsType) GetWakeen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBbpsFieldWakeenMask) != 0
}

// SetWakeen Wake Enable
func (r *RegisterBbpsType) SetWakeen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBbpsFieldWakeenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBbpsFieldWakeenMask)
	}
}

// RegisterBkoutType Backup Output Control
type RegisterBkoutType uint32

func (r *RegisterBkoutType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBkoutType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBkoutType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBkoutType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBkoutType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBkoutFieldEnout0Shift = 0
	RegisterBkoutFieldEnout0Mask  = 0x1
)

// GetEnout0 Enable OUT0
func (r *RegisterBkoutType) GetEnout0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBkoutFieldEnout0Mask) != 0
}

// SetEnout0 Enable OUT0
func (r *RegisterBkoutType) SetEnout0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBkoutFieldEnout0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBkoutFieldEnout0Mask)
	}
}

const (
	RegisterBkoutFieldEnout1Shift = 1
	RegisterBkoutFieldEnout1Mask  = 0x2
)

// GetEnout1 Enable OUT1
func (r *RegisterBkoutType) GetEnout1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBkoutFieldEnout1Mask) != 0
}

// SetEnout1 Enable OUT1
func (r *RegisterBkoutType) SetEnout1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBkoutFieldEnout1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBkoutFieldEnout1Mask)
	}
}

const (
	RegisterBkoutFieldClrout0Shift = 8
	RegisterBkoutFieldClrout0Mask  = 0x100
)

// GetClrout0 Clear OUT0
func (r *RegisterBkoutType) GetClrout0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBkoutFieldClrout0Mask) != 0
}

// SetClrout0 Clear OUT0
func (r *RegisterBkoutType) SetClrout0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBkoutFieldClrout0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBkoutFieldClrout0Mask)
	}
}

const (
	RegisterBkoutFieldClrout1Shift = 9
	RegisterBkoutFieldClrout1Mask  = 0x200
)

// GetClrout1 Clear OUT1
func (r *RegisterBkoutType) GetClrout1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBkoutFieldClrout1Mask) != 0
}

// SetClrout1 Clear OUT1
func (r *RegisterBkoutType) SetClrout1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBkoutFieldClrout1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBkoutFieldClrout1Mask)
	}
}

const (
	RegisterBkoutFieldSetout0Shift = 16
	RegisterBkoutFieldSetout0Mask  = 0x10000
)

// GetSetout0 Set OUT0
func (r *RegisterBkoutType) GetSetout0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBkoutFieldSetout0Mask) != 0
}

// SetSetout0 Set OUT0
func (r *RegisterBkoutType) SetSetout0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBkoutFieldSetout0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBkoutFieldSetout0Mask)
	}
}

const (
	RegisterBkoutFieldSetout1Shift = 17
	RegisterBkoutFieldSetout1Mask  = 0x20000
)

// GetSetout1 Set OUT1
func (r *RegisterBkoutType) GetSetout1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBkoutFieldSetout1Mask) != 0
}

// SetSetout1 Set OUT1
func (r *RegisterBkoutType) SetSetout1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBkoutFieldSetout1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBkoutFieldSetout1Mask)
	}
}

const (
	RegisterBkoutFieldRtctglout0Shift = 24
	RegisterBkoutFieldRtctglout0Mask  = 0x1000000
)

// GetRtctglout0 RTC Toggle OUT0
func (r *RegisterBkoutType) GetRtctglout0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBkoutFieldRtctglout0Mask) != 0
}

// SetRtctglout0 RTC Toggle OUT0
func (r *RegisterBkoutType) SetRtctglout0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBkoutFieldRtctglout0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBkoutFieldRtctglout0Mask)
	}
}

const (
	RegisterBkoutFieldRtctglout1Shift = 25
	RegisterBkoutFieldRtctglout1Mask  = 0x2000000
)

// GetRtctglout1 RTC Toggle OUT1
func (r *RegisterBkoutType) GetRtctglout1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBkoutFieldRtctglout1Mask) != 0
}

// SetRtctglout1 RTC Toggle OUT1
func (r *RegisterBkoutType) SetRtctglout1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBkoutFieldRtctglout1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBkoutFieldRtctglout1Mask)
	}
}

// RegisterBkinType Backup Input Control
type RegisterBkinType uint32

func (r *RegisterBkinType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBkinType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBkinType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBkinType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBkinType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBkinFieldBkin0Shift = 0
	RegisterBkinFieldBkin0Mask  = 0x1
)

// GetBkin0 Backup Input 0
func (r *RegisterBkinType) GetBkin0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBkinFieldBkin0Mask) != 0
}

const (
	RegisterBkinFieldBkin1Shift = 1
	RegisterBkinFieldBkin1Mask  = 0x2
)

// GetBkin1 Backup Input 1
func (r *RegisterBkinType) GetBkin1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBkinFieldBkin1Mask) != 0
}
