//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && rp2040

package vreg_and_chip_reset

import (
	"unsafe"
	"volatile"
)

var (
	VregAndChipReset = (*_vregAndChipReset)(unsafe.Pointer(uintptr(0x40064000)))
)

type _vregAndChipReset struct {
	Vreg      RegisterVregType
	Bod       RegisterBodType
	Chipreset RegisterChipresetType
}

// RegisterVregType Voltage regulator control and status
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
	RegisterVregFieldEnShift = 0
	RegisterVregFieldEnMask  = 0x1
)

// GetEn enable 0=not enabled, 1=enabled
func (r *RegisterVregType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVregFieldEnMask) != 0
}

// SetEn enable 0=not enabled, 1=enabled
func (r *RegisterVregType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVregFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVregFieldEnMask)
	}
}

const (
	RegisterVregFieldHizShift = 1
	RegisterVregFieldHizMask  = 0x2
)

// GetHiz high impedance mode select 0=not in high impedance mode, 1=in high impedance mode
func (r *RegisterVregType) GetHiz() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVregFieldHizMask) != 0
}

// SetHiz high impedance mode select 0=not in high impedance mode, 1=in high impedance mode
func (r *RegisterVregType) SetHiz(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVregFieldHizMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVregFieldHizMask)
	}
}

const (
	RegisterVregFieldVselShift = 4
	RegisterVregFieldVselMask  = 0xf0
)

// GetVsel output voltage select 0000 to 0101 - 0.80V 0110 - 0.85V 0111 - 0.90V 1000 - 0.95V 1001 - 1.00V 1010 - 1.05V 1011 - 1.10V (default) 1100 - 1.15V 1101 - 1.20V 1110 - 1.25V 1111 - 1.30V
func (r *RegisterVregType) GetVsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterVregFieldVselMask) >> RegisterVregFieldVselShift)
}

// SetVsel output voltage select 0000 to 0101 - 0.80V 0110 - 0.85V 0111 - 0.90V 1000 - 0.95V 1001 - 1.00V 1010 - 1.05V 1011 - 1.10V (default) 1100 - 1.15V 1101 - 1.20V 1110 - 1.25V 1111 - 1.30V
func (r *RegisterVregType) SetVsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterVregFieldVselMask)|(uint32(value)<<RegisterVregFieldVselShift))
}

const (
	RegisterVregFieldRokShift = 12
	RegisterVregFieldRokMask  = 0x1000
)

// GetRok regulation status 0=not in regulation, 1=in regulation
func (r *RegisterVregType) GetRok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVregFieldRokMask) != 0
}

// RegisterBodType brown-out detection control
type RegisterBodType uint32

func (r *RegisterBodType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBodType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBodType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBodType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBodType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBodFieldEnShift = 0
	RegisterBodFieldEnMask  = 0x1
)

// GetEn enable 0=not enabled, 1=enabled
func (r *RegisterBodType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBodFieldEnMask) != 0
}

// SetEn enable 0=not enabled, 1=enabled
func (r *RegisterBodType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBodFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBodFieldEnMask)
	}
}

const (
	RegisterBodFieldVselShift = 4
	RegisterBodFieldVselMask  = 0xf0
)

// GetVsel threshold select 0000 - 0.473V 0001 - 0.516V 0010 - 0.559V 0011 - 0.602V 0100 - 0.645V 0101 - 0.688V 0110 - 0.731V 0111 - 0.774V 1000 - 0.817V 1001 - 0.860V (default) 1010 - 0.903V 1011 - 0.946V 1100 - 0.989V 1101 - 1.032V 1110 - 1.075V 1111 - 1.118V
func (r *RegisterBodType) GetVsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBodFieldVselMask) >> RegisterBodFieldVselShift)
}

// SetVsel threshold select 0000 - 0.473V 0001 - 0.516V 0010 - 0.559V 0011 - 0.602V 0100 - 0.645V 0101 - 0.688V 0110 - 0.731V 0111 - 0.774V 1000 - 0.817V 1001 - 0.860V (default) 1010 - 0.903V 1011 - 0.946V 1100 - 0.989V 1101 - 1.032V 1110 - 1.075V 1111 - 1.118V
func (r *RegisterBodType) SetVsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBodFieldVselMask)|(uint32(value)<<RegisterBodFieldVselShift))
}

// RegisterChipresetType Chip reset control and status
type RegisterChipresetType uint32

func (r *RegisterChipresetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChipresetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterChipresetType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterChipresetType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterChipresetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChipresetFieldHadporShift = 8
	RegisterChipresetFieldHadporMask  = 0x100
)

// GetHadpor Last reset was from the power-on reset or brown-out detection blocks
func (r *RegisterChipresetType) GetHadpor() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChipresetFieldHadporMask) != 0
}

const (
	RegisterChipresetFieldHadrunShift = 16
	RegisterChipresetFieldHadrunMask  = 0x10000
)

// GetHadrun Last reset was from the RUN pin
func (r *RegisterChipresetType) GetHadrun() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChipresetFieldHadrunMask) != 0
}

const (
	RegisterChipresetFieldHadpsmrestartShift = 20
	RegisterChipresetFieldHadpsmrestartMask  = 0x100000
)

// GetHadpsmrestart Last reset was from the debug port
func (r *RegisterChipresetType) GetHadpsmrestart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChipresetFieldHadpsmrestartMask) != 0
}

const (
	RegisterChipresetFieldPsmrestartflagShift = 24
	RegisterChipresetFieldPsmrestartflagMask  = 0x1000000
)

// GetPsmrestartflag This is set by psm_restart from the debugger. Its purpose is to branch bootcode to a safe mode when the debugger has issued a psm_restart in order to recover from a boot lock-up. In the safe mode the debugger can repair the boot code, clear this flag then reboot the processor.
func (r *RegisterChipresetType) GetPsmrestartflag() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChipresetFieldPsmrestartflagMask) != 0
}

// ClearPsmrestartflag This is set by psm_restart from the debugger. Its purpose is to branch bootcode to a safe mode when the debugger has issued a psm_restart in order to recover from a boot lock-up. In the safe mode the debugger can repair the boot code, clear this flag then reboot the processor.
//
// ClearPsmrestartflag clears the field, leaving the other action fields of the register as they are.
func (r *RegisterChipresetType) ClearPsmrestartflag() {
	volatile.StoreUint32((*uint32)(r), RegisterChipresetFieldPsmrestartflagMask)
}
