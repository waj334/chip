//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package ramecc

import (
	"unsafe"
	"volatile"
)

var (
	Ramecc = (*_ramecc)(unsafe.Pointer(uintptr(0x41020000)))
)

type _ramecc struct {
	Intenclr RegisterIntenclrType
	Intenset RegisterIntensetType
	Intflag  RegisterIntflagType
	Status   RegisterStatusType
	Erraddr  RegisterErraddrType
	_        [7]byte
	Dbgctrl  RegisterDbgctrlType
}

// RegisterIntenclrType Interrupt Enable Clear
type RegisterIntenclrType uint8

func (r *RegisterIntenclrType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterIntenclrType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntenclrType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntenclrType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterIntenclrType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterIntenclrFieldSingleeShift = 0
	RegisterIntenclrFieldSingleeMask  = 0x1
)

// GetSinglee Single Bit ECC Error Interrupt Enable Clear
func (r *RegisterIntenclrType) GetSinglee() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldSingleeMask) != 0
}

// ClearSinglee Single Bit ECC Error Interrupt Enable Clear
//
// ClearSinglee clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearSinglee() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldSingleeMask)
}

const (
	RegisterIntenclrFieldDualeShift = 1
	RegisterIntenclrFieldDualeMask  = 0x2
)

// GetDuale Dual Bit ECC Error Interrupt Enable Clear
func (r *RegisterIntenclrType) GetDuale() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldDualeMask) != 0
}

// ClearDuale Dual Bit ECC Error Interrupt Enable Clear
//
// ClearDuale clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearDuale() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldDualeMask)
}

// RegisterIntensetType Interrupt Enable Set
type RegisterIntensetType uint8

func (r *RegisterIntensetType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterIntensetType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntensetType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntensetType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterIntensetType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterIntensetFieldSingleeShift = 0
	RegisterIntensetFieldSingleeMask  = 0x1
)

// GetSinglee Single Bit ECC Error Interrupt Enable Set
func (r *RegisterIntensetType) GetSinglee() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldSingleeMask) != 0
}

// SetSinglee Single Bit ECC Error Interrupt Enable Set
//
// SetSinglee sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetSinglee() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldSingleeMask)
}

const (
	RegisterIntensetFieldDualeShift = 1
	RegisterIntensetFieldDualeMask  = 0x2
)

// GetDuale Dual Bit ECC Error Interrupt Enable Set
func (r *RegisterIntensetType) GetDuale() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldDualeMask) != 0
}

// SetDuale Dual Bit ECC Error Interrupt Enable Set
//
// SetDuale sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetDuale() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldDualeMask)
}

// RegisterIntflagType Interrupt Flag
type RegisterIntflagType uint8

func (r *RegisterIntflagType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterIntflagType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntflagType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntflagType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterIntflagType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterIntflagFieldSingleeShift = 0
	RegisterIntflagFieldSingleeMask  = 0x1
)

// GetSinglee Single Bit ECC Error Interrupt
func (r *RegisterIntflagType) GetSinglee() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldSingleeMask) != 0
}

// ClearSinglee Single Bit ECC Error Interrupt
//
// ClearSinglee clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearSinglee() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldSingleeMask)
}

const (
	RegisterIntflagFieldDualeShift = 1
	RegisterIntflagFieldDualeMask  = 0x2
)

// GetDuale Dual Bit ECC Error Interrupt
func (r *RegisterIntflagType) GetDuale() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldDualeMask) != 0
}

// ClearDuale Dual Bit ECC Error Interrupt
//
// ClearDuale clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearDuale() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldDualeMask)
}

// RegisterStatusType Status
type RegisterStatusType uint8

func (r *RegisterStatusType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterStatusType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterStatusType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterStatusType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterStatusType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterStatusFieldEccdisShift = 0
	RegisterStatusFieldEccdisMask  = 0x1
)

// GetEccdis ECC Disable
func (r *RegisterStatusType) GetEccdis() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusFieldEccdisMask) != 0
}

// RegisterErraddrType Error Address
type RegisterErraddrType uint32

func (r *RegisterErraddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterErraddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterErraddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterErraddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterErraddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterErraddrFieldErraddrShift = 0
	RegisterErraddrFieldErraddrMask  = 0x1ffff
)

// GetErraddr Error Address
func (r *RegisterErraddrType) GetErraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterErraddrFieldErraddrMask) >> RegisterErraddrFieldErraddrShift)
}

// RegisterDbgctrlType Debug Control
type RegisterDbgctrlType uint8

func (r *RegisterDbgctrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterDbgctrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterDbgctrlType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterDbgctrlType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterDbgctrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterDbgctrlFieldEccdisShift = 0
	RegisterDbgctrlFieldEccdisMask  = 0x1
)

// GetEccdis ECC Disable
func (r *RegisterDbgctrlType) GetEccdis() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDbgctrlFieldEccdisMask) != 0
}

// SetEccdis ECC Disable
func (r *RegisterDbgctrlType) SetEccdis(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDbgctrlFieldEccdisMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDbgctrlFieldEccdisMask)
	}
}

const (
	RegisterDbgctrlFieldEccelogShift = 1
	RegisterDbgctrlFieldEccelogMask  = 0x2
)

// GetEccelog ECC Error Log
func (r *RegisterDbgctrlType) GetEccelog() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDbgctrlFieldEccelogMask) != 0
}

// SetEccelog ECC Error Log
func (r *RegisterDbgctrlType) SetEccelog(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDbgctrlFieldEccelogMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDbgctrlFieldEccelogMask)
	}
}
