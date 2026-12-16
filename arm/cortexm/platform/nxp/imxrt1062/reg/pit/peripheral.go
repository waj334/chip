//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package pit

import (
	"unsafe"
	"volatile"
)

var (
	Pit = (*_pit)(unsafe.Pointer(uintptr(0x40084000)))
)

type _pit struct {
	Mcr     RegisterMcrType
	_       [220]byte
	Ltmr64h RegisterLtmr64hType
	Ltmr64l RegisterLtmr64lType
	_       [24]byte
	Timer   [4]_subTimer
}

type _subTimer struct {
	Ldval RegisterLdvalType
	Cval  RegisterCvalType
	Tctrl RegisterTctrlType
	Tflg  RegisterTflgType
}

// RegisterMcrType PIT Module Control Register
type RegisterMcrType uint32

func (r *RegisterMcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMcrFieldFrzEnumType bool

const (
	// RegisterMcrFieldFrzEnumFrz_0 Timers continue to run in Debug mode.
	RegisterMcrFieldFrzEnumFrz_0 RegisterMcrFieldFrzEnumType = false

	// RegisterMcrFieldFrzEnumFrz_1 Timers are stopped in Debug mode.
	RegisterMcrFieldFrzEnumFrz_1 RegisterMcrFieldFrzEnumType = true

	RegisterMcrFieldFrzShift = 0
	RegisterMcrFieldFrzMask  = 0x1
)

// GetFrz Freeze
func (r *RegisterMcrType) GetFrz() RegisterMcrFieldFrzEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldFrzMask) != 0
}

// SetFrz Freeze
func (r *RegisterMcrType) SetFrz(value RegisterMcrFieldFrzEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcrFieldFrzMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldFrzMask)
	}
}

type RegisterMcrFieldMdisEnumType bool

const (
	// RegisterMcrFieldMdisEnumMdis_0 Clock for standard PIT timers is enabled.
	RegisterMcrFieldMdisEnumMdis_0 RegisterMcrFieldMdisEnumType = false

	// RegisterMcrFieldMdisEnumMdis_1 Clock for standard PIT timers is disabled.
	RegisterMcrFieldMdisEnumMdis_1 RegisterMcrFieldMdisEnumType = true

	RegisterMcrFieldMdisShift = 1
	RegisterMcrFieldMdisMask  = 0x2
)

// GetMdis Module Disable - (PIT section)
func (r *RegisterMcrType) GetMdis() RegisterMcrFieldMdisEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldMdisMask) != 0
}

// SetMdis Module Disable - (PIT section)
func (r *RegisterMcrType) SetMdis(value RegisterMcrFieldMdisEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcrFieldMdisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldMdisMask)
	}
}

// RegisterLtmr64hType PIT Upper Lifetime Timer Register
type RegisterLtmr64hType uint32

func (r *RegisterLtmr64hType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLtmr64hType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLtmr64hType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLtmr64hType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLtmr64hType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLtmr64hFieldLthShift = 0
	RegisterLtmr64hFieldLthMask  = 0xffffffff
)

// GetLth Life Timer value
func (r *RegisterLtmr64hType) GetLth() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLtmr64hFieldLthMask) >> RegisterLtmr64hFieldLthShift)
}

// RegisterLtmr64lType PIT Lower Lifetime Timer Register
type RegisterLtmr64lType uint32

func (r *RegisterLtmr64lType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLtmr64lType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLtmr64lType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLtmr64lType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLtmr64lType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLtmr64lFieldLtlShift = 0
	RegisterLtmr64lFieldLtlMask  = 0xffffffff
)

// GetLtl Life Timer value
func (r *RegisterLtmr64lType) GetLtl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLtmr64lFieldLtlMask) >> RegisterLtmr64lFieldLtlShift)
}

// RegisterLdvalType Timer Load Value Register
type RegisterLdvalType uint32

func (r *RegisterLdvalType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLdvalType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLdvalType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLdvalType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLdvalType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLdvalFieldTsvShift = 0
	RegisterLdvalFieldTsvMask  = 0xffffffff
)

// GetTsv Timer Start Value
func (r *RegisterLdvalType) GetTsv() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLdvalFieldTsvMask) >> RegisterLdvalFieldTsvShift)
}

// SetTsv Timer Start Value
func (r *RegisterLdvalType) SetTsv(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLdvalFieldTsvMask)|(uint32(value)<<RegisterLdvalFieldTsvShift))
}

// RegisterCvalType Current Timer Value Register
type RegisterCvalType uint32

func (r *RegisterCvalType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCvalType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCvalType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCvalType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCvalType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCvalFieldTvlShift = 0
	RegisterCvalFieldTvlMask  = 0xffffffff
)

// GetTvl Current Timer Value
func (r *RegisterCvalType) GetTvl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCvalFieldTvlMask) >> RegisterCvalFieldTvlShift)
}

// RegisterTctrlType Timer Control Register
type RegisterTctrlType uint32

func (r *RegisterTctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTctrlFieldTenEnumType bool

const (
	// RegisterTctrlFieldTenEnumTen_0 Timer n is disabled.
	RegisterTctrlFieldTenEnumTen_0 RegisterTctrlFieldTenEnumType = false

	// RegisterTctrlFieldTenEnumTen_1 Timer n is enabled.
	RegisterTctrlFieldTenEnumTen_1 RegisterTctrlFieldTenEnumType = true

	RegisterTctrlFieldTenShift = 0
	RegisterTctrlFieldTenMask  = 0x1
)

// GetTen Timer Enable
func (r *RegisterTctrlType) GetTen() RegisterTctrlFieldTenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTctrlFieldTenMask) != 0
}

// SetTen Timer Enable
func (r *RegisterTctrlType) SetTen(value RegisterTctrlFieldTenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTctrlFieldTenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTctrlFieldTenMask)
	}
}

type RegisterTctrlFieldTieEnumType bool

const (
	// RegisterTctrlFieldTieEnumTie_0 Interrupt requests from Timer n are disabled.
	RegisterTctrlFieldTieEnumTie_0 RegisterTctrlFieldTieEnumType = false

	// RegisterTctrlFieldTieEnumTie_1 Interrupt will be requested whenever TIF is set.
	RegisterTctrlFieldTieEnumTie_1 RegisterTctrlFieldTieEnumType = true

	RegisterTctrlFieldTieShift = 1
	RegisterTctrlFieldTieMask  = 0x2
)

// GetTie Timer Interrupt Enable
func (r *RegisterTctrlType) GetTie() RegisterTctrlFieldTieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTctrlFieldTieMask) != 0
}

// SetTie Timer Interrupt Enable
func (r *RegisterTctrlType) SetTie(value RegisterTctrlFieldTieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTctrlFieldTieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTctrlFieldTieMask)
	}
}

type RegisterTctrlFieldChnEnumType bool

const (
	// RegisterTctrlFieldChnEnumChn_0 Timer is not chained.
	RegisterTctrlFieldChnEnumChn_0 RegisterTctrlFieldChnEnumType = false

	// RegisterTctrlFieldChnEnumChn_1 Timer is chained to previous timer. For example, for Channel 2, if this field is set, Timer 2 is chained to Timer 1.
	RegisterTctrlFieldChnEnumChn_1 RegisterTctrlFieldChnEnumType = true

	RegisterTctrlFieldChnShift = 2
	RegisterTctrlFieldChnMask  = 0x4
)

// GetChn Chain Mode
func (r *RegisterTctrlType) GetChn() RegisterTctrlFieldChnEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTctrlFieldChnMask) != 0
}

// SetChn Chain Mode
func (r *RegisterTctrlType) SetChn(value RegisterTctrlFieldChnEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTctrlFieldChnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTctrlFieldChnMask)
	}
}

// RegisterTflgType Timer Flag Register
type RegisterTflgType uint32

func (r *RegisterTflgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTflgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterTflgType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterTflgType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterTflgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterTflgFieldTifEnumType bool

const (
	// RegisterTflgFieldTifEnumTif_0 Timeout has not yet occurred.
	RegisterTflgFieldTifEnumTif_0 RegisterTflgFieldTifEnumType = false

	// RegisterTflgFieldTifEnumTif_1 Timeout has occurred.
	RegisterTflgFieldTifEnumTif_1 RegisterTflgFieldTifEnumType = true

	RegisterTflgFieldTifShift = 0
	RegisterTflgFieldTifMask  = 0x1
)

// GetTif Timer Interrupt Flag
func (r *RegisterTflgType) GetTif() RegisterTflgFieldTifEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTflgFieldTifMask) != 0
}

// ClearTif Timer Interrupt Flag
//
// ClearTif clears the field, leaving the other action fields of the register as they are.
func (r *RegisterTflgType) ClearTif() {
	volatile.StoreUint32((*uint32)(r), RegisterTflgFieldTifMask)
}
