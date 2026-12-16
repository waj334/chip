//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package iomuxc_snvs_gpr

import (
	"unsafe"
	"volatile"
)

var (
	IomuxcSnvsGpr = (*_iomuxcSnvsGpr)(unsafe.Pointer(uintptr(0x400a4000)))
)

type _iomuxcSnvsGpr struct {
	Gpr0 RegisterGpr0Type
	Gpr1 RegisterGpr1Type
	Gpr2 RegisterGpr2Type
	Gpr3 RegisterGpr3Type
}

// RegisterGpr0Type GPR0 General Purpose Register
type RegisterGpr0Type uint32

func (r *RegisterGpr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterGpr1Type GPR1 General Purpose Register
type RegisterGpr1Type uint32

func (r *RegisterGpr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterGpr2Type GPR2 General Purpose Register
type RegisterGpr2Type uint32

func (r *RegisterGpr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterGpr3Type GPR3 General Purpose Register
type RegisterGpr3Type uint32

func (r *RegisterGpr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpr3FieldLpsrmodeenableShift = 0
	RegisterGpr3FieldLpsrmodeenableMask  = 0x1
)

// GetLpsrmodeenable Set to enable LPSR mode.
func (r *RegisterGpr3Type) GetLpsrmodeenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr3FieldLpsrmodeenableMask) != 0
}

// SetLpsrmodeenable Set to enable LPSR mode.
func (r *RegisterGpr3Type) SetLpsrmodeenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr3FieldLpsrmodeenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr3FieldLpsrmodeenableMask)
	}
}

const (
	RegisterGpr3FieldDcdcstatuscaptclrShift = 1
	RegisterGpr3FieldDcdcstatuscaptclrMask  = 0x2
)

// GetDcdcstatuscaptclr DCDC captured status clear
func (r *RegisterGpr3Type) GetDcdcstatuscaptclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr3FieldDcdcstatuscaptclrMask) != 0
}

// SetDcdcstatuscaptclr DCDC captured status clear
func (r *RegisterGpr3Type) SetDcdcstatuscaptclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpr3FieldDcdcstatuscaptclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpr3FieldDcdcstatuscaptclrMask)
	}
}

const (
	RegisterGpr3FieldPorpulltypeShift = 2
	RegisterGpr3FieldPorpulltypeMask  = 0xc
)

// GetPorpulltype POR_B pad control
func (r *RegisterGpr3Type) GetPorpulltype() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpr3FieldPorpulltypeMask) >> RegisterGpr3FieldPorpulltypeShift)
}

// SetPorpulltype POR_B pad control
func (r *RegisterGpr3Type) SetPorpulltype(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpr3FieldPorpulltypeMask)|(uint32(value)<<RegisterGpr3FieldPorpulltypeShift))
}

const (
	RegisterGpr3FieldDcdcinlowvolShift = 16
	RegisterGpr3FieldDcdcinlowvolMask  = 0x10000
)

// GetDcdcinlowvol DCDC_IN low voltage detect.
func (r *RegisterGpr3Type) GetDcdcinlowvol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr3FieldDcdcinlowvolMask) != 0
}

const (
	RegisterGpr3FieldDcdcovercurShift = 17
	RegisterGpr3FieldDcdcovercurMask  = 0x20000
)

// GetDcdcovercur DCDC output over current alert
func (r *RegisterGpr3Type) GetDcdcovercur() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr3FieldDcdcovercurMask) != 0
}

const (
	RegisterGpr3FieldDcdcovervolShift = 18
	RegisterGpr3FieldDcdcovervolMask  = 0x40000
)

// GetDcdcovervol DCDC output over voltage alert
func (r *RegisterGpr3Type) GetDcdcovervol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr3FieldDcdcovervolMask) != 0
}

const (
	RegisterGpr3FieldDcdcstsdcokShift = 19
	RegisterGpr3FieldDcdcstsdcokMask  = 0x80000
)

// GetDcdcstsdcok DCDC status OK
func (r *RegisterGpr3Type) GetDcdcstsdcok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpr3FieldDcdcstsdcokMask) != 0
}
