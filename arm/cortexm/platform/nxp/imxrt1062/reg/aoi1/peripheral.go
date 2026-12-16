//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package aoi1

import (
	"unsafe"
	"volatile"
)

var (
	Aoi1 = (*_aoi1)(unsafe.Pointer(uintptr(0x403b4000)))
	Aoi2 = (*_aoi1)(unsafe.Pointer(uintptr(0x403b8000)))
)

type _aoi1 struct {
	Bfcrt010 RegisterBfcrt010Type
	Bfcrt230 RegisterBfcrt230Type
	Bfcrt011 RegisterBfcrt011Type
	Bfcrt231 RegisterBfcrt231Type
	Bfcrt012 RegisterBfcrt012Type
	Bfcrt232 RegisterBfcrt232Type
	Bfcrt013 RegisterBfcrt013Type
	Bfcrt233 RegisterBfcrt233Type
}

// RegisterBfcrt010Type Boolean Function Term 0 and 1 Configuration Register for EVENTn
type RegisterBfcrt010Type uint16

func (r *RegisterBfcrt010Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBfcrt010Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBfcrt010Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBfcrt010Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBfcrt010Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterBfcrt010FieldPt1_dcEnumType uint8

const (
	// RegisterBfcrt010FieldPt1dcEnumPt1_dc_0 Force the D input in this product term to a logical zero
	RegisterBfcrt010FieldPt1dcEnumPt1_dc_0 RegisterBfcrt010FieldPt1_dcEnumType = 0x0

	// RegisterBfcrt010FieldPt1dcEnumPt1_dc_1 Pass the D input in this product term
	RegisterBfcrt010FieldPt1dcEnumPt1_dc_1 RegisterBfcrt010FieldPt1_dcEnumType = 0x1

	// RegisterBfcrt010FieldPt1dcEnumPt1_dc_2 Complement the D input in this product term
	RegisterBfcrt010FieldPt1dcEnumPt1_dc_2 RegisterBfcrt010FieldPt1_dcEnumType = 0x2

	// RegisterBfcrt010FieldPt1dcEnumPt1_dc_3 Force the D input in this product term to a logical one
	RegisterBfcrt010FieldPt1dcEnumPt1_dc_3 RegisterBfcrt010FieldPt1_dcEnumType = 0x3

	RegisterBfcrt010FieldPt1dcShift = 0
	RegisterBfcrt010FieldPt1dcMask  = 0x3
)

// GetPt1dc Product term 1, D input configuration
func (r *RegisterBfcrt010Type) GetPt1dc() RegisterBfcrt010FieldPt1_dcEnumType {
	return RegisterBfcrt010FieldPt1_dcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt010FieldPt1dcMask) >> RegisterBfcrt010FieldPt1dcShift)
}

// SetPt1dc Product term 1, D input configuration
func (r *RegisterBfcrt010Type) SetPt1dc(value RegisterBfcrt010FieldPt1_dcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt010FieldPt1dcMask)|(uint16(value)<<RegisterBfcrt010FieldPt1dcShift))
}

type RegisterBfcrt010FieldPt1_ccEnumType uint8

const (
	// RegisterBfcrt010FieldPt1ccEnumPt1_cc_0 Force the C input in this product term to a logical zero
	RegisterBfcrt010FieldPt1ccEnumPt1_cc_0 RegisterBfcrt010FieldPt1_ccEnumType = 0x0

	// RegisterBfcrt010FieldPt1ccEnumPt1_cc_1 Pass the C input in this product term
	RegisterBfcrt010FieldPt1ccEnumPt1_cc_1 RegisterBfcrt010FieldPt1_ccEnumType = 0x1

	// RegisterBfcrt010FieldPt1ccEnumPt1_cc_2 Complement the C input in this product term
	RegisterBfcrt010FieldPt1ccEnumPt1_cc_2 RegisterBfcrt010FieldPt1_ccEnumType = 0x2

	// RegisterBfcrt010FieldPt1ccEnumPt1_cc_3 Force the C input in this product term to a logical one
	RegisterBfcrt010FieldPt1ccEnumPt1_cc_3 RegisterBfcrt010FieldPt1_ccEnumType = 0x3

	RegisterBfcrt010FieldPt1ccShift = 2
	RegisterBfcrt010FieldPt1ccMask  = 0xc
)

// GetPt1cc Product term 1, C input configuration
func (r *RegisterBfcrt010Type) GetPt1cc() RegisterBfcrt010FieldPt1_ccEnumType {
	return RegisterBfcrt010FieldPt1_ccEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt010FieldPt1ccMask) >> RegisterBfcrt010FieldPt1ccShift)
}

// SetPt1cc Product term 1, C input configuration
func (r *RegisterBfcrt010Type) SetPt1cc(value RegisterBfcrt010FieldPt1_ccEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt010FieldPt1ccMask)|(uint16(value)<<RegisterBfcrt010FieldPt1ccShift))
}

type RegisterBfcrt010FieldPt1_bcEnumType uint8

const (
	// RegisterBfcrt010FieldPt1bcEnumPt1_bc_0 Force the B input in this product term to a logical zero
	RegisterBfcrt010FieldPt1bcEnumPt1_bc_0 RegisterBfcrt010FieldPt1_bcEnumType = 0x0

	// RegisterBfcrt010FieldPt1bcEnumPt1_bc_1 Pass the B input in this product term
	RegisterBfcrt010FieldPt1bcEnumPt1_bc_1 RegisterBfcrt010FieldPt1_bcEnumType = 0x1

	// RegisterBfcrt010FieldPt1bcEnumPt1_bc_2 Complement the B input in this product term
	RegisterBfcrt010FieldPt1bcEnumPt1_bc_2 RegisterBfcrt010FieldPt1_bcEnumType = 0x2

	// RegisterBfcrt010FieldPt1bcEnumPt1_bc_3 Force the B input in this product term to a logical one
	RegisterBfcrt010FieldPt1bcEnumPt1_bc_3 RegisterBfcrt010FieldPt1_bcEnumType = 0x3

	RegisterBfcrt010FieldPt1bcShift = 4
	RegisterBfcrt010FieldPt1bcMask  = 0x30
)

// GetPt1bc Product term 1, B input configuration
func (r *RegisterBfcrt010Type) GetPt1bc() RegisterBfcrt010FieldPt1_bcEnumType {
	return RegisterBfcrt010FieldPt1_bcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt010FieldPt1bcMask) >> RegisterBfcrt010FieldPt1bcShift)
}

// SetPt1bc Product term 1, B input configuration
func (r *RegisterBfcrt010Type) SetPt1bc(value RegisterBfcrt010FieldPt1_bcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt010FieldPt1bcMask)|(uint16(value)<<RegisterBfcrt010FieldPt1bcShift))
}

type RegisterBfcrt010FieldPt1_acEnumType uint8

const (
	// RegisterBfcrt010FieldPt1acEnumPt1_ac_0 Force the A input in this product term to a logical zero
	RegisterBfcrt010FieldPt1acEnumPt1_ac_0 RegisterBfcrt010FieldPt1_acEnumType = 0x0

	// RegisterBfcrt010FieldPt1acEnumPt1_ac_1 Pass the A input in this product term
	RegisterBfcrt010FieldPt1acEnumPt1_ac_1 RegisterBfcrt010FieldPt1_acEnumType = 0x1

	// RegisterBfcrt010FieldPt1acEnumPt1_ac_2 Complement the A input in this product term
	RegisterBfcrt010FieldPt1acEnumPt1_ac_2 RegisterBfcrt010FieldPt1_acEnumType = 0x2

	// RegisterBfcrt010FieldPt1acEnumPt1_ac_3 Force the A input in this product term to a logical one
	RegisterBfcrt010FieldPt1acEnumPt1_ac_3 RegisterBfcrt010FieldPt1_acEnumType = 0x3

	RegisterBfcrt010FieldPt1acShift = 6
	RegisterBfcrt010FieldPt1acMask  = 0xc0
)

// GetPt1ac Product term 1, A input configuration
func (r *RegisterBfcrt010Type) GetPt1ac() RegisterBfcrt010FieldPt1_acEnumType {
	return RegisterBfcrt010FieldPt1_acEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt010FieldPt1acMask) >> RegisterBfcrt010FieldPt1acShift)
}

// SetPt1ac Product term 1, A input configuration
func (r *RegisterBfcrt010Type) SetPt1ac(value RegisterBfcrt010FieldPt1_acEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt010FieldPt1acMask)|(uint16(value)<<RegisterBfcrt010FieldPt1acShift))
}

type RegisterBfcrt010FieldPt0_dcEnumType uint8

const (
	// RegisterBfcrt010FieldPt0dcEnumPt0_dc_0 Force the D input in this product term to a logical zero
	RegisterBfcrt010FieldPt0dcEnumPt0_dc_0 RegisterBfcrt010FieldPt0_dcEnumType = 0x0

	// RegisterBfcrt010FieldPt0dcEnumPt0_dc_1 Pass the D input in this product term
	RegisterBfcrt010FieldPt0dcEnumPt0_dc_1 RegisterBfcrt010FieldPt0_dcEnumType = 0x1

	// RegisterBfcrt010FieldPt0dcEnumPt0_dc_2 Complement the D input in this product term
	RegisterBfcrt010FieldPt0dcEnumPt0_dc_2 RegisterBfcrt010FieldPt0_dcEnumType = 0x2

	// RegisterBfcrt010FieldPt0dcEnumPt0_dc_3 Force the D input in this product term to a logical one
	RegisterBfcrt010FieldPt0dcEnumPt0_dc_3 RegisterBfcrt010FieldPt0_dcEnumType = 0x3

	RegisterBfcrt010FieldPt0dcShift = 8
	RegisterBfcrt010FieldPt0dcMask  = 0x300
)

// GetPt0dc Product term 0, D input configuration
func (r *RegisterBfcrt010Type) GetPt0dc() RegisterBfcrt010FieldPt0_dcEnumType {
	return RegisterBfcrt010FieldPt0_dcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt010FieldPt0dcMask) >> RegisterBfcrt010FieldPt0dcShift)
}

// SetPt0dc Product term 0, D input configuration
func (r *RegisterBfcrt010Type) SetPt0dc(value RegisterBfcrt010FieldPt0_dcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt010FieldPt0dcMask)|(uint16(value)<<RegisterBfcrt010FieldPt0dcShift))
}

type RegisterBfcrt010FieldPt0_ccEnumType uint8

const (
	// RegisterBfcrt010FieldPt0ccEnumPt0_cc_0 Force the C input in this product term to a logical zero
	RegisterBfcrt010FieldPt0ccEnumPt0_cc_0 RegisterBfcrt010FieldPt0_ccEnumType = 0x0

	// RegisterBfcrt010FieldPt0ccEnumPt0_cc_1 Pass the C input in this product term
	RegisterBfcrt010FieldPt0ccEnumPt0_cc_1 RegisterBfcrt010FieldPt0_ccEnumType = 0x1

	// RegisterBfcrt010FieldPt0ccEnumPt0_cc_2 Complement the C input in this product term
	RegisterBfcrt010FieldPt0ccEnumPt0_cc_2 RegisterBfcrt010FieldPt0_ccEnumType = 0x2

	// RegisterBfcrt010FieldPt0ccEnumPt0_cc_3 Force the C input in this product term to a logical one
	RegisterBfcrt010FieldPt0ccEnumPt0_cc_3 RegisterBfcrt010FieldPt0_ccEnumType = 0x3

	RegisterBfcrt010FieldPt0ccShift = 10
	RegisterBfcrt010FieldPt0ccMask  = 0xc00
)

// GetPt0cc Product term 0, C input configuration
func (r *RegisterBfcrt010Type) GetPt0cc() RegisterBfcrt010FieldPt0_ccEnumType {
	return RegisterBfcrt010FieldPt0_ccEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt010FieldPt0ccMask) >> RegisterBfcrt010FieldPt0ccShift)
}

// SetPt0cc Product term 0, C input configuration
func (r *RegisterBfcrt010Type) SetPt0cc(value RegisterBfcrt010FieldPt0_ccEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt010FieldPt0ccMask)|(uint16(value)<<RegisterBfcrt010FieldPt0ccShift))
}

type RegisterBfcrt010FieldPt0_bcEnumType uint8

const (
	// RegisterBfcrt010FieldPt0bcEnumPt0_bc_0 Force the B input in this product term to a logical zero
	RegisterBfcrt010FieldPt0bcEnumPt0_bc_0 RegisterBfcrt010FieldPt0_bcEnumType = 0x0

	// RegisterBfcrt010FieldPt0bcEnumPt0_bc_1 Pass the B input in this product term
	RegisterBfcrt010FieldPt0bcEnumPt0_bc_1 RegisterBfcrt010FieldPt0_bcEnumType = 0x1

	// RegisterBfcrt010FieldPt0bcEnumPt0_bc_2 Complement the B input in this product term
	RegisterBfcrt010FieldPt0bcEnumPt0_bc_2 RegisterBfcrt010FieldPt0_bcEnumType = 0x2

	// RegisterBfcrt010FieldPt0bcEnumPt0_bc_3 Force the B input in this product term to a logical one
	RegisterBfcrt010FieldPt0bcEnumPt0_bc_3 RegisterBfcrt010FieldPt0_bcEnumType = 0x3

	RegisterBfcrt010FieldPt0bcShift = 12
	RegisterBfcrt010FieldPt0bcMask  = 0x3000
)

// GetPt0bc Product term 0, B input configuration
func (r *RegisterBfcrt010Type) GetPt0bc() RegisterBfcrt010FieldPt0_bcEnumType {
	return RegisterBfcrt010FieldPt0_bcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt010FieldPt0bcMask) >> RegisterBfcrt010FieldPt0bcShift)
}

// SetPt0bc Product term 0, B input configuration
func (r *RegisterBfcrt010Type) SetPt0bc(value RegisterBfcrt010FieldPt0_bcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt010FieldPt0bcMask)|(uint16(value)<<RegisterBfcrt010FieldPt0bcShift))
}

type RegisterBfcrt010FieldPt0_acEnumType uint8

const (
	// RegisterBfcrt010FieldPt0acEnumPt0_ac_0 Force the A input in this product term to a logical zero
	RegisterBfcrt010FieldPt0acEnumPt0_ac_0 RegisterBfcrt010FieldPt0_acEnumType = 0x0

	// RegisterBfcrt010FieldPt0acEnumPt0_ac_1 Pass the A input in this product term
	RegisterBfcrt010FieldPt0acEnumPt0_ac_1 RegisterBfcrt010FieldPt0_acEnumType = 0x1

	// RegisterBfcrt010FieldPt0acEnumPt0_ac_2 Complement the A input in this product term
	RegisterBfcrt010FieldPt0acEnumPt0_ac_2 RegisterBfcrt010FieldPt0_acEnumType = 0x2

	// RegisterBfcrt010FieldPt0acEnumPt0_ac_3 Force the A input in this product term to a logical one
	RegisterBfcrt010FieldPt0acEnumPt0_ac_3 RegisterBfcrt010FieldPt0_acEnumType = 0x3

	RegisterBfcrt010FieldPt0acShift = 14
	RegisterBfcrt010FieldPt0acMask  = 0xc000
)

// GetPt0ac Product term 0, A input configuration
func (r *RegisterBfcrt010Type) GetPt0ac() RegisterBfcrt010FieldPt0_acEnumType {
	return RegisterBfcrt010FieldPt0_acEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt010FieldPt0acMask) >> RegisterBfcrt010FieldPt0acShift)
}

// SetPt0ac Product term 0, A input configuration
func (r *RegisterBfcrt010Type) SetPt0ac(value RegisterBfcrt010FieldPt0_acEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt010FieldPt0acMask)|(uint16(value)<<RegisterBfcrt010FieldPt0acShift))
}

// RegisterBfcrt230Type Boolean Function Term 2 and 3 Configuration Register for EVENTn
type RegisterBfcrt230Type uint16

func (r *RegisterBfcrt230Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBfcrt230Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBfcrt230Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBfcrt230Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBfcrt230Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterBfcrt230FieldPt3_dcEnumType uint8

const (
	// RegisterBfcrt230FieldPt3dcEnumPt3_dc_0 Force the D input in this product term to a logical zero
	RegisterBfcrt230FieldPt3dcEnumPt3_dc_0 RegisterBfcrt230FieldPt3_dcEnumType = 0x0

	// RegisterBfcrt230FieldPt3dcEnumPt3_dc_1 Pass the D input in this product term
	RegisterBfcrt230FieldPt3dcEnumPt3_dc_1 RegisterBfcrt230FieldPt3_dcEnumType = 0x1

	// RegisterBfcrt230FieldPt3dcEnumPt3_dc_2 Complement the D input in this product term
	RegisterBfcrt230FieldPt3dcEnumPt3_dc_2 RegisterBfcrt230FieldPt3_dcEnumType = 0x2

	// RegisterBfcrt230FieldPt3dcEnumPt3_dc_3 Force the D input in this product term to a logical one
	RegisterBfcrt230FieldPt3dcEnumPt3_dc_3 RegisterBfcrt230FieldPt3_dcEnumType = 0x3

	RegisterBfcrt230FieldPt3dcShift = 0
	RegisterBfcrt230FieldPt3dcMask  = 0x3
)

// GetPt3dc Product term 3, D input configuration
func (r *RegisterBfcrt230Type) GetPt3dc() RegisterBfcrt230FieldPt3_dcEnumType {
	return RegisterBfcrt230FieldPt3_dcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt230FieldPt3dcMask) >> RegisterBfcrt230FieldPt3dcShift)
}

// SetPt3dc Product term 3, D input configuration
func (r *RegisterBfcrt230Type) SetPt3dc(value RegisterBfcrt230FieldPt3_dcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt230FieldPt3dcMask)|(uint16(value)<<RegisterBfcrt230FieldPt3dcShift))
}

type RegisterBfcrt230FieldPt3_ccEnumType uint8

const (
	// RegisterBfcrt230FieldPt3ccEnumPt3_cc_0 Force the C input in this product term to a logical zero
	RegisterBfcrt230FieldPt3ccEnumPt3_cc_0 RegisterBfcrt230FieldPt3_ccEnumType = 0x0

	// RegisterBfcrt230FieldPt3ccEnumPt3_cc_1 Pass the C input in this product term
	RegisterBfcrt230FieldPt3ccEnumPt3_cc_1 RegisterBfcrt230FieldPt3_ccEnumType = 0x1

	// RegisterBfcrt230FieldPt3ccEnumPt3_cc_2 Complement the C input in this product term
	RegisterBfcrt230FieldPt3ccEnumPt3_cc_2 RegisterBfcrt230FieldPt3_ccEnumType = 0x2

	// RegisterBfcrt230FieldPt3ccEnumPt3_cc_3 Force the C input in this product term to a logical one
	RegisterBfcrt230FieldPt3ccEnumPt3_cc_3 RegisterBfcrt230FieldPt3_ccEnumType = 0x3

	RegisterBfcrt230FieldPt3ccShift = 2
	RegisterBfcrt230FieldPt3ccMask  = 0xc
)

// GetPt3cc Product term 3, C input configuration
func (r *RegisterBfcrt230Type) GetPt3cc() RegisterBfcrt230FieldPt3_ccEnumType {
	return RegisterBfcrt230FieldPt3_ccEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt230FieldPt3ccMask) >> RegisterBfcrt230FieldPt3ccShift)
}

// SetPt3cc Product term 3, C input configuration
func (r *RegisterBfcrt230Type) SetPt3cc(value RegisterBfcrt230FieldPt3_ccEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt230FieldPt3ccMask)|(uint16(value)<<RegisterBfcrt230FieldPt3ccShift))
}

type RegisterBfcrt230FieldPt3_bcEnumType uint8

const (
	// RegisterBfcrt230FieldPt3bcEnumPt3_bc_0 Force the B input in this product term to a logical zero
	RegisterBfcrt230FieldPt3bcEnumPt3_bc_0 RegisterBfcrt230FieldPt3_bcEnumType = 0x0

	// RegisterBfcrt230FieldPt3bcEnumPt3_bc_1 Pass the B input in this product term
	RegisterBfcrt230FieldPt3bcEnumPt3_bc_1 RegisterBfcrt230FieldPt3_bcEnumType = 0x1

	// RegisterBfcrt230FieldPt3bcEnumPt3_bc_2 Complement the B input in this product term
	RegisterBfcrt230FieldPt3bcEnumPt3_bc_2 RegisterBfcrt230FieldPt3_bcEnumType = 0x2

	// RegisterBfcrt230FieldPt3bcEnumPt3_bc_3 Force the B input in this product term to a logical one
	RegisterBfcrt230FieldPt3bcEnumPt3_bc_3 RegisterBfcrt230FieldPt3_bcEnumType = 0x3

	RegisterBfcrt230FieldPt3bcShift = 4
	RegisterBfcrt230FieldPt3bcMask  = 0x30
)

// GetPt3bc Product term 3, B input configuration
func (r *RegisterBfcrt230Type) GetPt3bc() RegisterBfcrt230FieldPt3_bcEnumType {
	return RegisterBfcrt230FieldPt3_bcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt230FieldPt3bcMask) >> RegisterBfcrt230FieldPt3bcShift)
}

// SetPt3bc Product term 3, B input configuration
func (r *RegisterBfcrt230Type) SetPt3bc(value RegisterBfcrt230FieldPt3_bcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt230FieldPt3bcMask)|(uint16(value)<<RegisterBfcrt230FieldPt3bcShift))
}

type RegisterBfcrt230FieldPt3_acEnumType uint8

const (
	// RegisterBfcrt230FieldPt3acEnumPt3_ac_0 Force the A input in this product term to a logical zero
	RegisterBfcrt230FieldPt3acEnumPt3_ac_0 RegisterBfcrt230FieldPt3_acEnumType = 0x0

	// RegisterBfcrt230FieldPt3acEnumPt3_ac_1 Pass the A input in this product term
	RegisterBfcrt230FieldPt3acEnumPt3_ac_1 RegisterBfcrt230FieldPt3_acEnumType = 0x1

	// RegisterBfcrt230FieldPt3acEnumPt3_ac_2 Complement the A input in this product term
	RegisterBfcrt230FieldPt3acEnumPt3_ac_2 RegisterBfcrt230FieldPt3_acEnumType = 0x2

	// RegisterBfcrt230FieldPt3acEnumPt3_ac_3 Force the A input in this product term to a logical one
	RegisterBfcrt230FieldPt3acEnumPt3_ac_3 RegisterBfcrt230FieldPt3_acEnumType = 0x3

	RegisterBfcrt230FieldPt3acShift = 6
	RegisterBfcrt230FieldPt3acMask  = 0xc0
)

// GetPt3ac Product term 3, A input configuration
func (r *RegisterBfcrt230Type) GetPt3ac() RegisterBfcrt230FieldPt3_acEnumType {
	return RegisterBfcrt230FieldPt3_acEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt230FieldPt3acMask) >> RegisterBfcrt230FieldPt3acShift)
}

// SetPt3ac Product term 3, A input configuration
func (r *RegisterBfcrt230Type) SetPt3ac(value RegisterBfcrt230FieldPt3_acEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt230FieldPt3acMask)|(uint16(value)<<RegisterBfcrt230FieldPt3acShift))
}

type RegisterBfcrt230FieldPt2_dcEnumType uint8

const (
	// RegisterBfcrt230FieldPt2dcEnumPt2_dc_0 Force the D input in this product term to a logical zero
	RegisterBfcrt230FieldPt2dcEnumPt2_dc_0 RegisterBfcrt230FieldPt2_dcEnumType = 0x0

	// RegisterBfcrt230FieldPt2dcEnumPt2_dc_1 Pass the D input in this product term
	RegisterBfcrt230FieldPt2dcEnumPt2_dc_1 RegisterBfcrt230FieldPt2_dcEnumType = 0x1

	// RegisterBfcrt230FieldPt2dcEnumPt2_dc_2 Complement the D input in this product term
	RegisterBfcrt230FieldPt2dcEnumPt2_dc_2 RegisterBfcrt230FieldPt2_dcEnumType = 0x2

	// RegisterBfcrt230FieldPt2dcEnumPt2_dc_3 Force the D input in this product term to a logical one
	RegisterBfcrt230FieldPt2dcEnumPt2_dc_3 RegisterBfcrt230FieldPt2_dcEnumType = 0x3

	RegisterBfcrt230FieldPt2dcShift = 8
	RegisterBfcrt230FieldPt2dcMask  = 0x300
)

// GetPt2dc Product term 2, D input configuration
func (r *RegisterBfcrt230Type) GetPt2dc() RegisterBfcrt230FieldPt2_dcEnumType {
	return RegisterBfcrt230FieldPt2_dcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt230FieldPt2dcMask) >> RegisterBfcrt230FieldPt2dcShift)
}

// SetPt2dc Product term 2, D input configuration
func (r *RegisterBfcrt230Type) SetPt2dc(value RegisterBfcrt230FieldPt2_dcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt230FieldPt2dcMask)|(uint16(value)<<RegisterBfcrt230FieldPt2dcShift))
}

type RegisterBfcrt230FieldPt2_ccEnumType uint8

const (
	// RegisterBfcrt230FieldPt2ccEnumPt2_cc_0 Force the C input in this product term to a logical zero
	RegisterBfcrt230FieldPt2ccEnumPt2_cc_0 RegisterBfcrt230FieldPt2_ccEnumType = 0x0

	// RegisterBfcrt230FieldPt2ccEnumPt2_cc_1 Pass the C input in this product term
	RegisterBfcrt230FieldPt2ccEnumPt2_cc_1 RegisterBfcrt230FieldPt2_ccEnumType = 0x1

	// RegisterBfcrt230FieldPt2ccEnumPt2_cc_2 Complement the C input in this product term
	RegisterBfcrt230FieldPt2ccEnumPt2_cc_2 RegisterBfcrt230FieldPt2_ccEnumType = 0x2

	// RegisterBfcrt230FieldPt2ccEnumPt2_cc_3 Force the C input in this product term to a logical one
	RegisterBfcrt230FieldPt2ccEnumPt2_cc_3 RegisterBfcrt230FieldPt2_ccEnumType = 0x3

	RegisterBfcrt230FieldPt2ccShift = 10
	RegisterBfcrt230FieldPt2ccMask  = 0xc00
)

// GetPt2cc Product term 2, C input configuration
func (r *RegisterBfcrt230Type) GetPt2cc() RegisterBfcrt230FieldPt2_ccEnumType {
	return RegisterBfcrt230FieldPt2_ccEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt230FieldPt2ccMask) >> RegisterBfcrt230FieldPt2ccShift)
}

// SetPt2cc Product term 2, C input configuration
func (r *RegisterBfcrt230Type) SetPt2cc(value RegisterBfcrt230FieldPt2_ccEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt230FieldPt2ccMask)|(uint16(value)<<RegisterBfcrt230FieldPt2ccShift))
}

type RegisterBfcrt230FieldPt2_bcEnumType uint8

const (
	// RegisterBfcrt230FieldPt2bcEnumPt2_bc_0 Force the B input in this product term to a logical zero
	RegisterBfcrt230FieldPt2bcEnumPt2_bc_0 RegisterBfcrt230FieldPt2_bcEnumType = 0x0

	// RegisterBfcrt230FieldPt2bcEnumPt2_bc_1 Pass the B input in this product term
	RegisterBfcrt230FieldPt2bcEnumPt2_bc_1 RegisterBfcrt230FieldPt2_bcEnumType = 0x1

	// RegisterBfcrt230FieldPt2bcEnumPt2_bc_2 Complement the B input in this product term
	RegisterBfcrt230FieldPt2bcEnumPt2_bc_2 RegisterBfcrt230FieldPt2_bcEnumType = 0x2

	// RegisterBfcrt230FieldPt2bcEnumPt2_bc_3 Force the B input in this product term to a logical one
	RegisterBfcrt230FieldPt2bcEnumPt2_bc_3 RegisterBfcrt230FieldPt2_bcEnumType = 0x3

	RegisterBfcrt230FieldPt2bcShift = 12
	RegisterBfcrt230FieldPt2bcMask  = 0x3000
)

// GetPt2bc Product term 2, B input configuration
func (r *RegisterBfcrt230Type) GetPt2bc() RegisterBfcrt230FieldPt2_bcEnumType {
	return RegisterBfcrt230FieldPt2_bcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt230FieldPt2bcMask) >> RegisterBfcrt230FieldPt2bcShift)
}

// SetPt2bc Product term 2, B input configuration
func (r *RegisterBfcrt230Type) SetPt2bc(value RegisterBfcrt230FieldPt2_bcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt230FieldPt2bcMask)|(uint16(value)<<RegisterBfcrt230FieldPt2bcShift))
}

type RegisterBfcrt230FieldPt2_acEnumType uint8

const (
	// RegisterBfcrt230FieldPt2acEnumPt2_ac_0 Force the A input in this product term to a logical zero
	RegisterBfcrt230FieldPt2acEnumPt2_ac_0 RegisterBfcrt230FieldPt2_acEnumType = 0x0

	// RegisterBfcrt230FieldPt2acEnumPt2_ac_1 Pass the A input in this product term
	RegisterBfcrt230FieldPt2acEnumPt2_ac_1 RegisterBfcrt230FieldPt2_acEnumType = 0x1

	// RegisterBfcrt230FieldPt2acEnumPt2_ac_2 Complement the A input in this product term
	RegisterBfcrt230FieldPt2acEnumPt2_ac_2 RegisterBfcrt230FieldPt2_acEnumType = 0x2

	// RegisterBfcrt230FieldPt2acEnumPt2_ac_3 Force the A input in this product term to a logical one
	RegisterBfcrt230FieldPt2acEnumPt2_ac_3 RegisterBfcrt230FieldPt2_acEnumType = 0x3

	RegisterBfcrt230FieldPt2acShift = 14
	RegisterBfcrt230FieldPt2acMask  = 0xc000
)

// GetPt2ac Product term 2, A input configuration
func (r *RegisterBfcrt230Type) GetPt2ac() RegisterBfcrt230FieldPt2_acEnumType {
	return RegisterBfcrt230FieldPt2_acEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt230FieldPt2acMask) >> RegisterBfcrt230FieldPt2acShift)
}

// SetPt2ac Product term 2, A input configuration
func (r *RegisterBfcrt230Type) SetPt2ac(value RegisterBfcrt230FieldPt2_acEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt230FieldPt2acMask)|(uint16(value)<<RegisterBfcrt230FieldPt2acShift))
}

// RegisterBfcrt011Type Boolean Function Term 0 and 1 Configuration Register for EVENTn
type RegisterBfcrt011Type uint16

func (r *RegisterBfcrt011Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBfcrt011Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBfcrt011Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBfcrt011Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBfcrt011Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterBfcrt011FieldPt1_dcEnumType uint8

const (
	// RegisterBfcrt011FieldPt1dcEnumPt1_dc_0 Force the D input in this product term to a logical zero
	RegisterBfcrt011FieldPt1dcEnumPt1_dc_0 RegisterBfcrt011FieldPt1_dcEnumType = 0x0

	// RegisterBfcrt011FieldPt1dcEnumPt1_dc_1 Pass the D input in this product term
	RegisterBfcrt011FieldPt1dcEnumPt1_dc_1 RegisterBfcrt011FieldPt1_dcEnumType = 0x1

	// RegisterBfcrt011FieldPt1dcEnumPt1_dc_2 Complement the D input in this product term
	RegisterBfcrt011FieldPt1dcEnumPt1_dc_2 RegisterBfcrt011FieldPt1_dcEnumType = 0x2

	// RegisterBfcrt011FieldPt1dcEnumPt1_dc_3 Force the D input in this product term to a logical one
	RegisterBfcrt011FieldPt1dcEnumPt1_dc_3 RegisterBfcrt011FieldPt1_dcEnumType = 0x3

	RegisterBfcrt011FieldPt1dcShift = 0
	RegisterBfcrt011FieldPt1dcMask  = 0x3
)

// GetPt1dc Product term 1, D input configuration
func (r *RegisterBfcrt011Type) GetPt1dc() RegisterBfcrt011FieldPt1_dcEnumType {
	return RegisterBfcrt011FieldPt1_dcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt011FieldPt1dcMask) >> RegisterBfcrt011FieldPt1dcShift)
}

// SetPt1dc Product term 1, D input configuration
func (r *RegisterBfcrt011Type) SetPt1dc(value RegisterBfcrt011FieldPt1_dcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt011FieldPt1dcMask)|(uint16(value)<<RegisterBfcrt011FieldPt1dcShift))
}

type RegisterBfcrt011FieldPt1_ccEnumType uint8

const (
	// RegisterBfcrt011FieldPt1ccEnumPt1_cc_0 Force the C input in this product term to a logical zero
	RegisterBfcrt011FieldPt1ccEnumPt1_cc_0 RegisterBfcrt011FieldPt1_ccEnumType = 0x0

	// RegisterBfcrt011FieldPt1ccEnumPt1_cc_1 Pass the C input in this product term
	RegisterBfcrt011FieldPt1ccEnumPt1_cc_1 RegisterBfcrt011FieldPt1_ccEnumType = 0x1

	// RegisterBfcrt011FieldPt1ccEnumPt1_cc_2 Complement the C input in this product term
	RegisterBfcrt011FieldPt1ccEnumPt1_cc_2 RegisterBfcrt011FieldPt1_ccEnumType = 0x2

	// RegisterBfcrt011FieldPt1ccEnumPt1_cc_3 Force the C input in this product term to a logical one
	RegisterBfcrt011FieldPt1ccEnumPt1_cc_3 RegisterBfcrt011FieldPt1_ccEnumType = 0x3

	RegisterBfcrt011FieldPt1ccShift = 2
	RegisterBfcrt011FieldPt1ccMask  = 0xc
)

// GetPt1cc Product term 1, C input configuration
func (r *RegisterBfcrt011Type) GetPt1cc() RegisterBfcrt011FieldPt1_ccEnumType {
	return RegisterBfcrt011FieldPt1_ccEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt011FieldPt1ccMask) >> RegisterBfcrt011FieldPt1ccShift)
}

// SetPt1cc Product term 1, C input configuration
func (r *RegisterBfcrt011Type) SetPt1cc(value RegisterBfcrt011FieldPt1_ccEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt011FieldPt1ccMask)|(uint16(value)<<RegisterBfcrt011FieldPt1ccShift))
}

type RegisterBfcrt011FieldPt1_bcEnumType uint8

const (
	// RegisterBfcrt011FieldPt1bcEnumPt1_bc_0 Force the B input in this product term to a logical zero
	RegisterBfcrt011FieldPt1bcEnumPt1_bc_0 RegisterBfcrt011FieldPt1_bcEnumType = 0x0

	// RegisterBfcrt011FieldPt1bcEnumPt1_bc_1 Pass the B input in this product term
	RegisterBfcrt011FieldPt1bcEnumPt1_bc_1 RegisterBfcrt011FieldPt1_bcEnumType = 0x1

	// RegisterBfcrt011FieldPt1bcEnumPt1_bc_2 Complement the B input in this product term
	RegisterBfcrt011FieldPt1bcEnumPt1_bc_2 RegisterBfcrt011FieldPt1_bcEnumType = 0x2

	// RegisterBfcrt011FieldPt1bcEnumPt1_bc_3 Force the B input in this product term to a logical one
	RegisterBfcrt011FieldPt1bcEnumPt1_bc_3 RegisterBfcrt011FieldPt1_bcEnumType = 0x3

	RegisterBfcrt011FieldPt1bcShift = 4
	RegisterBfcrt011FieldPt1bcMask  = 0x30
)

// GetPt1bc Product term 1, B input configuration
func (r *RegisterBfcrt011Type) GetPt1bc() RegisterBfcrt011FieldPt1_bcEnumType {
	return RegisterBfcrt011FieldPt1_bcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt011FieldPt1bcMask) >> RegisterBfcrt011FieldPt1bcShift)
}

// SetPt1bc Product term 1, B input configuration
func (r *RegisterBfcrt011Type) SetPt1bc(value RegisterBfcrt011FieldPt1_bcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt011FieldPt1bcMask)|(uint16(value)<<RegisterBfcrt011FieldPt1bcShift))
}

type RegisterBfcrt011FieldPt1_acEnumType uint8

const (
	// RegisterBfcrt011FieldPt1acEnumPt1_ac_0 Force the A input in this product term to a logical zero
	RegisterBfcrt011FieldPt1acEnumPt1_ac_0 RegisterBfcrt011FieldPt1_acEnumType = 0x0

	// RegisterBfcrt011FieldPt1acEnumPt1_ac_1 Pass the A input in this product term
	RegisterBfcrt011FieldPt1acEnumPt1_ac_1 RegisterBfcrt011FieldPt1_acEnumType = 0x1

	// RegisterBfcrt011FieldPt1acEnumPt1_ac_2 Complement the A input in this product term
	RegisterBfcrt011FieldPt1acEnumPt1_ac_2 RegisterBfcrt011FieldPt1_acEnumType = 0x2

	// RegisterBfcrt011FieldPt1acEnumPt1_ac_3 Force the A input in this product term to a logical one
	RegisterBfcrt011FieldPt1acEnumPt1_ac_3 RegisterBfcrt011FieldPt1_acEnumType = 0x3

	RegisterBfcrt011FieldPt1acShift = 6
	RegisterBfcrt011FieldPt1acMask  = 0xc0
)

// GetPt1ac Product term 1, A input configuration
func (r *RegisterBfcrt011Type) GetPt1ac() RegisterBfcrt011FieldPt1_acEnumType {
	return RegisterBfcrt011FieldPt1_acEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt011FieldPt1acMask) >> RegisterBfcrt011FieldPt1acShift)
}

// SetPt1ac Product term 1, A input configuration
func (r *RegisterBfcrt011Type) SetPt1ac(value RegisterBfcrt011FieldPt1_acEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt011FieldPt1acMask)|(uint16(value)<<RegisterBfcrt011FieldPt1acShift))
}

type RegisterBfcrt011FieldPt0_dcEnumType uint8

const (
	// RegisterBfcrt011FieldPt0dcEnumPt0_dc_0 Force the D input in this product term to a logical zero
	RegisterBfcrt011FieldPt0dcEnumPt0_dc_0 RegisterBfcrt011FieldPt0_dcEnumType = 0x0

	// RegisterBfcrt011FieldPt0dcEnumPt0_dc_1 Pass the D input in this product term
	RegisterBfcrt011FieldPt0dcEnumPt0_dc_1 RegisterBfcrt011FieldPt0_dcEnumType = 0x1

	// RegisterBfcrt011FieldPt0dcEnumPt0_dc_2 Complement the D input in this product term
	RegisterBfcrt011FieldPt0dcEnumPt0_dc_2 RegisterBfcrt011FieldPt0_dcEnumType = 0x2

	// RegisterBfcrt011FieldPt0dcEnumPt0_dc_3 Force the D input in this product term to a logical one
	RegisterBfcrt011FieldPt0dcEnumPt0_dc_3 RegisterBfcrt011FieldPt0_dcEnumType = 0x3

	RegisterBfcrt011FieldPt0dcShift = 8
	RegisterBfcrt011FieldPt0dcMask  = 0x300
)

// GetPt0dc Product term 0, D input configuration
func (r *RegisterBfcrt011Type) GetPt0dc() RegisterBfcrt011FieldPt0_dcEnumType {
	return RegisterBfcrt011FieldPt0_dcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt011FieldPt0dcMask) >> RegisterBfcrt011FieldPt0dcShift)
}

// SetPt0dc Product term 0, D input configuration
func (r *RegisterBfcrt011Type) SetPt0dc(value RegisterBfcrt011FieldPt0_dcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt011FieldPt0dcMask)|(uint16(value)<<RegisterBfcrt011FieldPt0dcShift))
}

type RegisterBfcrt011FieldPt0_ccEnumType uint8

const (
	// RegisterBfcrt011FieldPt0ccEnumPt0_cc_0 Force the C input in this product term to a logical zero
	RegisterBfcrt011FieldPt0ccEnumPt0_cc_0 RegisterBfcrt011FieldPt0_ccEnumType = 0x0

	// RegisterBfcrt011FieldPt0ccEnumPt0_cc_1 Pass the C input in this product term
	RegisterBfcrt011FieldPt0ccEnumPt0_cc_1 RegisterBfcrt011FieldPt0_ccEnumType = 0x1

	// RegisterBfcrt011FieldPt0ccEnumPt0_cc_2 Complement the C input in this product term
	RegisterBfcrt011FieldPt0ccEnumPt0_cc_2 RegisterBfcrt011FieldPt0_ccEnumType = 0x2

	// RegisterBfcrt011FieldPt0ccEnumPt0_cc_3 Force the C input in this product term to a logical one
	RegisterBfcrt011FieldPt0ccEnumPt0_cc_3 RegisterBfcrt011FieldPt0_ccEnumType = 0x3

	RegisterBfcrt011FieldPt0ccShift = 10
	RegisterBfcrt011FieldPt0ccMask  = 0xc00
)

// GetPt0cc Product term 0, C input configuration
func (r *RegisterBfcrt011Type) GetPt0cc() RegisterBfcrt011FieldPt0_ccEnumType {
	return RegisterBfcrt011FieldPt0_ccEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt011FieldPt0ccMask) >> RegisterBfcrt011FieldPt0ccShift)
}

// SetPt0cc Product term 0, C input configuration
func (r *RegisterBfcrt011Type) SetPt0cc(value RegisterBfcrt011FieldPt0_ccEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt011FieldPt0ccMask)|(uint16(value)<<RegisterBfcrt011FieldPt0ccShift))
}

type RegisterBfcrt011FieldPt0_bcEnumType uint8

const (
	// RegisterBfcrt011FieldPt0bcEnumPt0_bc_0 Force the B input in this product term to a logical zero
	RegisterBfcrt011FieldPt0bcEnumPt0_bc_0 RegisterBfcrt011FieldPt0_bcEnumType = 0x0

	// RegisterBfcrt011FieldPt0bcEnumPt0_bc_1 Pass the B input in this product term
	RegisterBfcrt011FieldPt0bcEnumPt0_bc_1 RegisterBfcrt011FieldPt0_bcEnumType = 0x1

	// RegisterBfcrt011FieldPt0bcEnumPt0_bc_2 Complement the B input in this product term
	RegisterBfcrt011FieldPt0bcEnumPt0_bc_2 RegisterBfcrt011FieldPt0_bcEnumType = 0x2

	// RegisterBfcrt011FieldPt0bcEnumPt0_bc_3 Force the B input in this product term to a logical one
	RegisterBfcrt011FieldPt0bcEnumPt0_bc_3 RegisterBfcrt011FieldPt0_bcEnumType = 0x3

	RegisterBfcrt011FieldPt0bcShift = 12
	RegisterBfcrt011FieldPt0bcMask  = 0x3000
)

// GetPt0bc Product term 0, B input configuration
func (r *RegisterBfcrt011Type) GetPt0bc() RegisterBfcrt011FieldPt0_bcEnumType {
	return RegisterBfcrt011FieldPt0_bcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt011FieldPt0bcMask) >> RegisterBfcrt011FieldPt0bcShift)
}

// SetPt0bc Product term 0, B input configuration
func (r *RegisterBfcrt011Type) SetPt0bc(value RegisterBfcrt011FieldPt0_bcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt011FieldPt0bcMask)|(uint16(value)<<RegisterBfcrt011FieldPt0bcShift))
}

type RegisterBfcrt011FieldPt0_acEnumType uint8

const (
	// RegisterBfcrt011FieldPt0acEnumPt0_ac_0 Force the A input in this product term to a logical zero
	RegisterBfcrt011FieldPt0acEnumPt0_ac_0 RegisterBfcrt011FieldPt0_acEnumType = 0x0

	// RegisterBfcrt011FieldPt0acEnumPt0_ac_1 Pass the A input in this product term
	RegisterBfcrt011FieldPt0acEnumPt0_ac_1 RegisterBfcrt011FieldPt0_acEnumType = 0x1

	// RegisterBfcrt011FieldPt0acEnumPt0_ac_2 Complement the A input in this product term
	RegisterBfcrt011FieldPt0acEnumPt0_ac_2 RegisterBfcrt011FieldPt0_acEnumType = 0x2

	// RegisterBfcrt011FieldPt0acEnumPt0_ac_3 Force the A input in this product term to a logical one
	RegisterBfcrt011FieldPt0acEnumPt0_ac_3 RegisterBfcrt011FieldPt0_acEnumType = 0x3

	RegisterBfcrt011FieldPt0acShift = 14
	RegisterBfcrt011FieldPt0acMask  = 0xc000
)

// GetPt0ac Product term 0, A input configuration
func (r *RegisterBfcrt011Type) GetPt0ac() RegisterBfcrt011FieldPt0_acEnumType {
	return RegisterBfcrt011FieldPt0_acEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt011FieldPt0acMask) >> RegisterBfcrt011FieldPt0acShift)
}

// SetPt0ac Product term 0, A input configuration
func (r *RegisterBfcrt011Type) SetPt0ac(value RegisterBfcrt011FieldPt0_acEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt011FieldPt0acMask)|(uint16(value)<<RegisterBfcrt011FieldPt0acShift))
}

// RegisterBfcrt231Type Boolean Function Term 2 and 3 Configuration Register for EVENTn
type RegisterBfcrt231Type uint16

func (r *RegisterBfcrt231Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBfcrt231Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBfcrt231Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBfcrt231Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBfcrt231Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterBfcrt231FieldPt3_dcEnumType uint8

const (
	// RegisterBfcrt231FieldPt3dcEnumPt3_dc_0 Force the D input in this product term to a logical zero
	RegisterBfcrt231FieldPt3dcEnumPt3_dc_0 RegisterBfcrt231FieldPt3_dcEnumType = 0x0

	// RegisterBfcrt231FieldPt3dcEnumPt3_dc_1 Pass the D input in this product term
	RegisterBfcrt231FieldPt3dcEnumPt3_dc_1 RegisterBfcrt231FieldPt3_dcEnumType = 0x1

	// RegisterBfcrt231FieldPt3dcEnumPt3_dc_2 Complement the D input in this product term
	RegisterBfcrt231FieldPt3dcEnumPt3_dc_2 RegisterBfcrt231FieldPt3_dcEnumType = 0x2

	// RegisterBfcrt231FieldPt3dcEnumPt3_dc_3 Force the D input in this product term to a logical one
	RegisterBfcrt231FieldPt3dcEnumPt3_dc_3 RegisterBfcrt231FieldPt3_dcEnumType = 0x3

	RegisterBfcrt231FieldPt3dcShift = 0
	RegisterBfcrt231FieldPt3dcMask  = 0x3
)

// GetPt3dc Product term 3, D input configuration
func (r *RegisterBfcrt231Type) GetPt3dc() RegisterBfcrt231FieldPt3_dcEnumType {
	return RegisterBfcrt231FieldPt3_dcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt231FieldPt3dcMask) >> RegisterBfcrt231FieldPt3dcShift)
}

// SetPt3dc Product term 3, D input configuration
func (r *RegisterBfcrt231Type) SetPt3dc(value RegisterBfcrt231FieldPt3_dcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt231FieldPt3dcMask)|(uint16(value)<<RegisterBfcrt231FieldPt3dcShift))
}

type RegisterBfcrt231FieldPt3_ccEnumType uint8

const (
	// RegisterBfcrt231FieldPt3ccEnumPt3_cc_0 Force the C input in this product term to a logical zero
	RegisterBfcrt231FieldPt3ccEnumPt3_cc_0 RegisterBfcrt231FieldPt3_ccEnumType = 0x0

	// RegisterBfcrt231FieldPt3ccEnumPt3_cc_1 Pass the C input in this product term
	RegisterBfcrt231FieldPt3ccEnumPt3_cc_1 RegisterBfcrt231FieldPt3_ccEnumType = 0x1

	// RegisterBfcrt231FieldPt3ccEnumPt3_cc_2 Complement the C input in this product term
	RegisterBfcrt231FieldPt3ccEnumPt3_cc_2 RegisterBfcrt231FieldPt3_ccEnumType = 0x2

	// RegisterBfcrt231FieldPt3ccEnumPt3_cc_3 Force the C input in this product term to a logical one
	RegisterBfcrt231FieldPt3ccEnumPt3_cc_3 RegisterBfcrt231FieldPt3_ccEnumType = 0x3

	RegisterBfcrt231FieldPt3ccShift = 2
	RegisterBfcrt231FieldPt3ccMask  = 0xc
)

// GetPt3cc Product term 3, C input configuration
func (r *RegisterBfcrt231Type) GetPt3cc() RegisterBfcrt231FieldPt3_ccEnumType {
	return RegisterBfcrt231FieldPt3_ccEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt231FieldPt3ccMask) >> RegisterBfcrt231FieldPt3ccShift)
}

// SetPt3cc Product term 3, C input configuration
func (r *RegisterBfcrt231Type) SetPt3cc(value RegisterBfcrt231FieldPt3_ccEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt231FieldPt3ccMask)|(uint16(value)<<RegisterBfcrt231FieldPt3ccShift))
}

type RegisterBfcrt231FieldPt3_bcEnumType uint8

const (
	// RegisterBfcrt231FieldPt3bcEnumPt3_bc_0 Force the B input in this product term to a logical zero
	RegisterBfcrt231FieldPt3bcEnumPt3_bc_0 RegisterBfcrt231FieldPt3_bcEnumType = 0x0

	// RegisterBfcrt231FieldPt3bcEnumPt3_bc_1 Pass the B input in this product term
	RegisterBfcrt231FieldPt3bcEnumPt3_bc_1 RegisterBfcrt231FieldPt3_bcEnumType = 0x1

	// RegisterBfcrt231FieldPt3bcEnumPt3_bc_2 Complement the B input in this product term
	RegisterBfcrt231FieldPt3bcEnumPt3_bc_2 RegisterBfcrt231FieldPt3_bcEnumType = 0x2

	// RegisterBfcrt231FieldPt3bcEnumPt3_bc_3 Force the B input in this product term to a logical one
	RegisterBfcrt231FieldPt3bcEnumPt3_bc_3 RegisterBfcrt231FieldPt3_bcEnumType = 0x3

	RegisterBfcrt231FieldPt3bcShift = 4
	RegisterBfcrt231FieldPt3bcMask  = 0x30
)

// GetPt3bc Product term 3, B input configuration
func (r *RegisterBfcrt231Type) GetPt3bc() RegisterBfcrt231FieldPt3_bcEnumType {
	return RegisterBfcrt231FieldPt3_bcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt231FieldPt3bcMask) >> RegisterBfcrt231FieldPt3bcShift)
}

// SetPt3bc Product term 3, B input configuration
func (r *RegisterBfcrt231Type) SetPt3bc(value RegisterBfcrt231FieldPt3_bcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt231FieldPt3bcMask)|(uint16(value)<<RegisterBfcrt231FieldPt3bcShift))
}

type RegisterBfcrt231FieldPt3_acEnumType uint8

const (
	// RegisterBfcrt231FieldPt3acEnumPt3_ac_0 Force the A input in this product term to a logical zero
	RegisterBfcrt231FieldPt3acEnumPt3_ac_0 RegisterBfcrt231FieldPt3_acEnumType = 0x0

	// RegisterBfcrt231FieldPt3acEnumPt3_ac_1 Pass the A input in this product term
	RegisterBfcrt231FieldPt3acEnumPt3_ac_1 RegisterBfcrt231FieldPt3_acEnumType = 0x1

	// RegisterBfcrt231FieldPt3acEnumPt3_ac_2 Complement the A input in this product term
	RegisterBfcrt231FieldPt3acEnumPt3_ac_2 RegisterBfcrt231FieldPt3_acEnumType = 0x2

	// RegisterBfcrt231FieldPt3acEnumPt3_ac_3 Force the A input in this product term to a logical one
	RegisterBfcrt231FieldPt3acEnumPt3_ac_3 RegisterBfcrt231FieldPt3_acEnumType = 0x3

	RegisterBfcrt231FieldPt3acShift = 6
	RegisterBfcrt231FieldPt3acMask  = 0xc0
)

// GetPt3ac Product term 3, A input configuration
func (r *RegisterBfcrt231Type) GetPt3ac() RegisterBfcrt231FieldPt3_acEnumType {
	return RegisterBfcrt231FieldPt3_acEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt231FieldPt3acMask) >> RegisterBfcrt231FieldPt3acShift)
}

// SetPt3ac Product term 3, A input configuration
func (r *RegisterBfcrt231Type) SetPt3ac(value RegisterBfcrt231FieldPt3_acEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt231FieldPt3acMask)|(uint16(value)<<RegisterBfcrt231FieldPt3acShift))
}

type RegisterBfcrt231FieldPt2_dcEnumType uint8

const (
	// RegisterBfcrt231FieldPt2dcEnumPt2_dc_0 Force the D input in this product term to a logical zero
	RegisterBfcrt231FieldPt2dcEnumPt2_dc_0 RegisterBfcrt231FieldPt2_dcEnumType = 0x0

	// RegisterBfcrt231FieldPt2dcEnumPt2_dc_1 Pass the D input in this product term
	RegisterBfcrt231FieldPt2dcEnumPt2_dc_1 RegisterBfcrt231FieldPt2_dcEnumType = 0x1

	// RegisterBfcrt231FieldPt2dcEnumPt2_dc_2 Complement the D input in this product term
	RegisterBfcrt231FieldPt2dcEnumPt2_dc_2 RegisterBfcrt231FieldPt2_dcEnumType = 0x2

	// RegisterBfcrt231FieldPt2dcEnumPt2_dc_3 Force the D input in this product term to a logical one
	RegisterBfcrt231FieldPt2dcEnumPt2_dc_3 RegisterBfcrt231FieldPt2_dcEnumType = 0x3

	RegisterBfcrt231FieldPt2dcShift = 8
	RegisterBfcrt231FieldPt2dcMask  = 0x300
)

// GetPt2dc Product term 2, D input configuration
func (r *RegisterBfcrt231Type) GetPt2dc() RegisterBfcrt231FieldPt2_dcEnumType {
	return RegisterBfcrt231FieldPt2_dcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt231FieldPt2dcMask) >> RegisterBfcrt231FieldPt2dcShift)
}

// SetPt2dc Product term 2, D input configuration
func (r *RegisterBfcrt231Type) SetPt2dc(value RegisterBfcrt231FieldPt2_dcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt231FieldPt2dcMask)|(uint16(value)<<RegisterBfcrt231FieldPt2dcShift))
}

type RegisterBfcrt231FieldPt2_ccEnumType uint8

const (
	// RegisterBfcrt231FieldPt2ccEnumPt2_cc_0 Force the C input in this product term to a logical zero
	RegisterBfcrt231FieldPt2ccEnumPt2_cc_0 RegisterBfcrt231FieldPt2_ccEnumType = 0x0

	// RegisterBfcrt231FieldPt2ccEnumPt2_cc_1 Pass the C input in this product term
	RegisterBfcrt231FieldPt2ccEnumPt2_cc_1 RegisterBfcrt231FieldPt2_ccEnumType = 0x1

	// RegisterBfcrt231FieldPt2ccEnumPt2_cc_2 Complement the C input in this product term
	RegisterBfcrt231FieldPt2ccEnumPt2_cc_2 RegisterBfcrt231FieldPt2_ccEnumType = 0x2

	// RegisterBfcrt231FieldPt2ccEnumPt2_cc_3 Force the C input in this product term to a logical one
	RegisterBfcrt231FieldPt2ccEnumPt2_cc_3 RegisterBfcrt231FieldPt2_ccEnumType = 0x3

	RegisterBfcrt231FieldPt2ccShift = 10
	RegisterBfcrt231FieldPt2ccMask  = 0xc00
)

// GetPt2cc Product term 2, C input configuration
func (r *RegisterBfcrt231Type) GetPt2cc() RegisterBfcrt231FieldPt2_ccEnumType {
	return RegisterBfcrt231FieldPt2_ccEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt231FieldPt2ccMask) >> RegisterBfcrt231FieldPt2ccShift)
}

// SetPt2cc Product term 2, C input configuration
func (r *RegisterBfcrt231Type) SetPt2cc(value RegisterBfcrt231FieldPt2_ccEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt231FieldPt2ccMask)|(uint16(value)<<RegisterBfcrt231FieldPt2ccShift))
}

type RegisterBfcrt231FieldPt2_bcEnumType uint8

const (
	// RegisterBfcrt231FieldPt2bcEnumPt2_bc_0 Force the B input in this product term to a logical zero
	RegisterBfcrt231FieldPt2bcEnumPt2_bc_0 RegisterBfcrt231FieldPt2_bcEnumType = 0x0

	// RegisterBfcrt231FieldPt2bcEnumPt2_bc_1 Pass the B input in this product term
	RegisterBfcrt231FieldPt2bcEnumPt2_bc_1 RegisterBfcrt231FieldPt2_bcEnumType = 0x1

	// RegisterBfcrt231FieldPt2bcEnumPt2_bc_2 Complement the B input in this product term
	RegisterBfcrt231FieldPt2bcEnumPt2_bc_2 RegisterBfcrt231FieldPt2_bcEnumType = 0x2

	// RegisterBfcrt231FieldPt2bcEnumPt2_bc_3 Force the B input in this product term to a logical one
	RegisterBfcrt231FieldPt2bcEnumPt2_bc_3 RegisterBfcrt231FieldPt2_bcEnumType = 0x3

	RegisterBfcrt231FieldPt2bcShift = 12
	RegisterBfcrt231FieldPt2bcMask  = 0x3000
)

// GetPt2bc Product term 2, B input configuration
func (r *RegisterBfcrt231Type) GetPt2bc() RegisterBfcrt231FieldPt2_bcEnumType {
	return RegisterBfcrt231FieldPt2_bcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt231FieldPt2bcMask) >> RegisterBfcrt231FieldPt2bcShift)
}

// SetPt2bc Product term 2, B input configuration
func (r *RegisterBfcrt231Type) SetPt2bc(value RegisterBfcrt231FieldPt2_bcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt231FieldPt2bcMask)|(uint16(value)<<RegisterBfcrt231FieldPt2bcShift))
}

type RegisterBfcrt231FieldPt2_acEnumType uint8

const (
	// RegisterBfcrt231FieldPt2acEnumPt2_ac_0 Force the A input in this product term to a logical zero
	RegisterBfcrt231FieldPt2acEnumPt2_ac_0 RegisterBfcrt231FieldPt2_acEnumType = 0x0

	// RegisterBfcrt231FieldPt2acEnumPt2_ac_1 Pass the A input in this product term
	RegisterBfcrt231FieldPt2acEnumPt2_ac_1 RegisterBfcrt231FieldPt2_acEnumType = 0x1

	// RegisterBfcrt231FieldPt2acEnumPt2_ac_2 Complement the A input in this product term
	RegisterBfcrt231FieldPt2acEnumPt2_ac_2 RegisterBfcrt231FieldPt2_acEnumType = 0x2

	// RegisterBfcrt231FieldPt2acEnumPt2_ac_3 Force the A input in this product term to a logical one
	RegisterBfcrt231FieldPt2acEnumPt2_ac_3 RegisterBfcrt231FieldPt2_acEnumType = 0x3

	RegisterBfcrt231FieldPt2acShift = 14
	RegisterBfcrt231FieldPt2acMask  = 0xc000
)

// GetPt2ac Product term 2, A input configuration
func (r *RegisterBfcrt231Type) GetPt2ac() RegisterBfcrt231FieldPt2_acEnumType {
	return RegisterBfcrt231FieldPt2_acEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt231FieldPt2acMask) >> RegisterBfcrt231FieldPt2acShift)
}

// SetPt2ac Product term 2, A input configuration
func (r *RegisterBfcrt231Type) SetPt2ac(value RegisterBfcrt231FieldPt2_acEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt231FieldPt2acMask)|(uint16(value)<<RegisterBfcrt231FieldPt2acShift))
}

// RegisterBfcrt012Type Boolean Function Term 0 and 1 Configuration Register for EVENTn
type RegisterBfcrt012Type uint16

func (r *RegisterBfcrt012Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBfcrt012Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBfcrt012Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBfcrt012Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBfcrt012Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterBfcrt012FieldPt1_dcEnumType uint8

const (
	// RegisterBfcrt012FieldPt1dcEnumPt1_dc_0 Force the D input in this product term to a logical zero
	RegisterBfcrt012FieldPt1dcEnumPt1_dc_0 RegisterBfcrt012FieldPt1_dcEnumType = 0x0

	// RegisterBfcrt012FieldPt1dcEnumPt1_dc_1 Pass the D input in this product term
	RegisterBfcrt012FieldPt1dcEnumPt1_dc_1 RegisterBfcrt012FieldPt1_dcEnumType = 0x1

	// RegisterBfcrt012FieldPt1dcEnumPt1_dc_2 Complement the D input in this product term
	RegisterBfcrt012FieldPt1dcEnumPt1_dc_2 RegisterBfcrt012FieldPt1_dcEnumType = 0x2

	// RegisterBfcrt012FieldPt1dcEnumPt1_dc_3 Force the D input in this product term to a logical one
	RegisterBfcrt012FieldPt1dcEnumPt1_dc_3 RegisterBfcrt012FieldPt1_dcEnumType = 0x3

	RegisterBfcrt012FieldPt1dcShift = 0
	RegisterBfcrt012FieldPt1dcMask  = 0x3
)

// GetPt1dc Product term 1, D input configuration
func (r *RegisterBfcrt012Type) GetPt1dc() RegisterBfcrt012FieldPt1_dcEnumType {
	return RegisterBfcrt012FieldPt1_dcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt012FieldPt1dcMask) >> RegisterBfcrt012FieldPt1dcShift)
}

// SetPt1dc Product term 1, D input configuration
func (r *RegisterBfcrt012Type) SetPt1dc(value RegisterBfcrt012FieldPt1_dcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt012FieldPt1dcMask)|(uint16(value)<<RegisterBfcrt012FieldPt1dcShift))
}

type RegisterBfcrt012FieldPt1_ccEnumType uint8

const (
	// RegisterBfcrt012FieldPt1ccEnumPt1_cc_0 Force the C input in this product term to a logical zero
	RegisterBfcrt012FieldPt1ccEnumPt1_cc_0 RegisterBfcrt012FieldPt1_ccEnumType = 0x0

	// RegisterBfcrt012FieldPt1ccEnumPt1_cc_1 Pass the C input in this product term
	RegisterBfcrt012FieldPt1ccEnumPt1_cc_1 RegisterBfcrt012FieldPt1_ccEnumType = 0x1

	// RegisterBfcrt012FieldPt1ccEnumPt1_cc_2 Complement the C input in this product term
	RegisterBfcrt012FieldPt1ccEnumPt1_cc_2 RegisterBfcrt012FieldPt1_ccEnumType = 0x2

	// RegisterBfcrt012FieldPt1ccEnumPt1_cc_3 Force the C input in this product term to a logical one
	RegisterBfcrt012FieldPt1ccEnumPt1_cc_3 RegisterBfcrt012FieldPt1_ccEnumType = 0x3

	RegisterBfcrt012FieldPt1ccShift = 2
	RegisterBfcrt012FieldPt1ccMask  = 0xc
)

// GetPt1cc Product term 1, C input configuration
func (r *RegisterBfcrt012Type) GetPt1cc() RegisterBfcrt012FieldPt1_ccEnumType {
	return RegisterBfcrt012FieldPt1_ccEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt012FieldPt1ccMask) >> RegisterBfcrt012FieldPt1ccShift)
}

// SetPt1cc Product term 1, C input configuration
func (r *RegisterBfcrt012Type) SetPt1cc(value RegisterBfcrt012FieldPt1_ccEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt012FieldPt1ccMask)|(uint16(value)<<RegisterBfcrt012FieldPt1ccShift))
}

type RegisterBfcrt012FieldPt1_bcEnumType uint8

const (
	// RegisterBfcrt012FieldPt1bcEnumPt1_bc_0 Force the B input in this product term to a logical zero
	RegisterBfcrt012FieldPt1bcEnumPt1_bc_0 RegisterBfcrt012FieldPt1_bcEnumType = 0x0

	// RegisterBfcrt012FieldPt1bcEnumPt1_bc_1 Pass the B input in this product term
	RegisterBfcrt012FieldPt1bcEnumPt1_bc_1 RegisterBfcrt012FieldPt1_bcEnumType = 0x1

	// RegisterBfcrt012FieldPt1bcEnumPt1_bc_2 Complement the B input in this product term
	RegisterBfcrt012FieldPt1bcEnumPt1_bc_2 RegisterBfcrt012FieldPt1_bcEnumType = 0x2

	// RegisterBfcrt012FieldPt1bcEnumPt1_bc_3 Force the B input in this product term to a logical one
	RegisterBfcrt012FieldPt1bcEnumPt1_bc_3 RegisterBfcrt012FieldPt1_bcEnumType = 0x3

	RegisterBfcrt012FieldPt1bcShift = 4
	RegisterBfcrt012FieldPt1bcMask  = 0x30
)

// GetPt1bc Product term 1, B input configuration
func (r *RegisterBfcrt012Type) GetPt1bc() RegisterBfcrt012FieldPt1_bcEnumType {
	return RegisterBfcrt012FieldPt1_bcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt012FieldPt1bcMask) >> RegisterBfcrt012FieldPt1bcShift)
}

// SetPt1bc Product term 1, B input configuration
func (r *RegisterBfcrt012Type) SetPt1bc(value RegisterBfcrt012FieldPt1_bcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt012FieldPt1bcMask)|(uint16(value)<<RegisterBfcrt012FieldPt1bcShift))
}

type RegisterBfcrt012FieldPt1_acEnumType uint8

const (
	// RegisterBfcrt012FieldPt1acEnumPt1_ac_0 Force the A input in this product term to a logical zero
	RegisterBfcrt012FieldPt1acEnumPt1_ac_0 RegisterBfcrt012FieldPt1_acEnumType = 0x0

	// RegisterBfcrt012FieldPt1acEnumPt1_ac_1 Pass the A input in this product term
	RegisterBfcrt012FieldPt1acEnumPt1_ac_1 RegisterBfcrt012FieldPt1_acEnumType = 0x1

	// RegisterBfcrt012FieldPt1acEnumPt1_ac_2 Complement the A input in this product term
	RegisterBfcrt012FieldPt1acEnumPt1_ac_2 RegisterBfcrt012FieldPt1_acEnumType = 0x2

	// RegisterBfcrt012FieldPt1acEnumPt1_ac_3 Force the A input in this product term to a logical one
	RegisterBfcrt012FieldPt1acEnumPt1_ac_3 RegisterBfcrt012FieldPt1_acEnumType = 0x3

	RegisterBfcrt012FieldPt1acShift = 6
	RegisterBfcrt012FieldPt1acMask  = 0xc0
)

// GetPt1ac Product term 1, A input configuration
func (r *RegisterBfcrt012Type) GetPt1ac() RegisterBfcrt012FieldPt1_acEnumType {
	return RegisterBfcrt012FieldPt1_acEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt012FieldPt1acMask) >> RegisterBfcrt012FieldPt1acShift)
}

// SetPt1ac Product term 1, A input configuration
func (r *RegisterBfcrt012Type) SetPt1ac(value RegisterBfcrt012FieldPt1_acEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt012FieldPt1acMask)|(uint16(value)<<RegisterBfcrt012FieldPt1acShift))
}

type RegisterBfcrt012FieldPt0_dcEnumType uint8

const (
	// RegisterBfcrt012FieldPt0dcEnumPt0_dc_0 Force the D input in this product term to a logical zero
	RegisterBfcrt012FieldPt0dcEnumPt0_dc_0 RegisterBfcrt012FieldPt0_dcEnumType = 0x0

	// RegisterBfcrt012FieldPt0dcEnumPt0_dc_1 Pass the D input in this product term
	RegisterBfcrt012FieldPt0dcEnumPt0_dc_1 RegisterBfcrt012FieldPt0_dcEnumType = 0x1

	// RegisterBfcrt012FieldPt0dcEnumPt0_dc_2 Complement the D input in this product term
	RegisterBfcrt012FieldPt0dcEnumPt0_dc_2 RegisterBfcrt012FieldPt0_dcEnumType = 0x2

	// RegisterBfcrt012FieldPt0dcEnumPt0_dc_3 Force the D input in this product term to a logical one
	RegisterBfcrt012FieldPt0dcEnumPt0_dc_3 RegisterBfcrt012FieldPt0_dcEnumType = 0x3

	RegisterBfcrt012FieldPt0dcShift = 8
	RegisterBfcrt012FieldPt0dcMask  = 0x300
)

// GetPt0dc Product term 0, D input configuration
func (r *RegisterBfcrt012Type) GetPt0dc() RegisterBfcrt012FieldPt0_dcEnumType {
	return RegisterBfcrt012FieldPt0_dcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt012FieldPt0dcMask) >> RegisterBfcrt012FieldPt0dcShift)
}

// SetPt0dc Product term 0, D input configuration
func (r *RegisterBfcrt012Type) SetPt0dc(value RegisterBfcrt012FieldPt0_dcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt012FieldPt0dcMask)|(uint16(value)<<RegisterBfcrt012FieldPt0dcShift))
}

type RegisterBfcrt012FieldPt0_ccEnumType uint8

const (
	// RegisterBfcrt012FieldPt0ccEnumPt0_cc_0 Force the C input in this product term to a logical zero
	RegisterBfcrt012FieldPt0ccEnumPt0_cc_0 RegisterBfcrt012FieldPt0_ccEnumType = 0x0

	// RegisterBfcrt012FieldPt0ccEnumPt0_cc_1 Pass the C input in this product term
	RegisterBfcrt012FieldPt0ccEnumPt0_cc_1 RegisterBfcrt012FieldPt0_ccEnumType = 0x1

	// RegisterBfcrt012FieldPt0ccEnumPt0_cc_2 Complement the C input in this product term
	RegisterBfcrt012FieldPt0ccEnumPt0_cc_2 RegisterBfcrt012FieldPt0_ccEnumType = 0x2

	// RegisterBfcrt012FieldPt0ccEnumPt0_cc_3 Force the C input in this product term to a logical one
	RegisterBfcrt012FieldPt0ccEnumPt0_cc_3 RegisterBfcrt012FieldPt0_ccEnumType = 0x3

	RegisterBfcrt012FieldPt0ccShift = 10
	RegisterBfcrt012FieldPt0ccMask  = 0xc00
)

// GetPt0cc Product term 0, C input configuration
func (r *RegisterBfcrt012Type) GetPt0cc() RegisterBfcrt012FieldPt0_ccEnumType {
	return RegisterBfcrt012FieldPt0_ccEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt012FieldPt0ccMask) >> RegisterBfcrt012FieldPt0ccShift)
}

// SetPt0cc Product term 0, C input configuration
func (r *RegisterBfcrt012Type) SetPt0cc(value RegisterBfcrt012FieldPt0_ccEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt012FieldPt0ccMask)|(uint16(value)<<RegisterBfcrt012FieldPt0ccShift))
}

type RegisterBfcrt012FieldPt0_bcEnumType uint8

const (
	// RegisterBfcrt012FieldPt0bcEnumPt0_bc_0 Force the B input in this product term to a logical zero
	RegisterBfcrt012FieldPt0bcEnumPt0_bc_0 RegisterBfcrt012FieldPt0_bcEnumType = 0x0

	// RegisterBfcrt012FieldPt0bcEnumPt0_bc_1 Pass the B input in this product term
	RegisterBfcrt012FieldPt0bcEnumPt0_bc_1 RegisterBfcrt012FieldPt0_bcEnumType = 0x1

	// RegisterBfcrt012FieldPt0bcEnumPt0_bc_2 Complement the B input in this product term
	RegisterBfcrt012FieldPt0bcEnumPt0_bc_2 RegisterBfcrt012FieldPt0_bcEnumType = 0x2

	// RegisterBfcrt012FieldPt0bcEnumPt0_bc_3 Force the B input in this product term to a logical one
	RegisterBfcrt012FieldPt0bcEnumPt0_bc_3 RegisterBfcrt012FieldPt0_bcEnumType = 0x3

	RegisterBfcrt012FieldPt0bcShift = 12
	RegisterBfcrt012FieldPt0bcMask  = 0x3000
)

// GetPt0bc Product term 0, B input configuration
func (r *RegisterBfcrt012Type) GetPt0bc() RegisterBfcrt012FieldPt0_bcEnumType {
	return RegisterBfcrt012FieldPt0_bcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt012FieldPt0bcMask) >> RegisterBfcrt012FieldPt0bcShift)
}

// SetPt0bc Product term 0, B input configuration
func (r *RegisterBfcrt012Type) SetPt0bc(value RegisterBfcrt012FieldPt0_bcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt012FieldPt0bcMask)|(uint16(value)<<RegisterBfcrt012FieldPt0bcShift))
}

type RegisterBfcrt012FieldPt0_acEnumType uint8

const (
	// RegisterBfcrt012FieldPt0acEnumPt0_ac_0 Force the A input in this product term to a logical zero
	RegisterBfcrt012FieldPt0acEnumPt0_ac_0 RegisterBfcrt012FieldPt0_acEnumType = 0x0

	// RegisterBfcrt012FieldPt0acEnumPt0_ac_1 Pass the A input in this product term
	RegisterBfcrt012FieldPt0acEnumPt0_ac_1 RegisterBfcrt012FieldPt0_acEnumType = 0x1

	// RegisterBfcrt012FieldPt0acEnumPt0_ac_2 Complement the A input in this product term
	RegisterBfcrt012FieldPt0acEnumPt0_ac_2 RegisterBfcrt012FieldPt0_acEnumType = 0x2

	// RegisterBfcrt012FieldPt0acEnumPt0_ac_3 Force the A input in this product term to a logical one
	RegisterBfcrt012FieldPt0acEnumPt0_ac_3 RegisterBfcrt012FieldPt0_acEnumType = 0x3

	RegisterBfcrt012FieldPt0acShift = 14
	RegisterBfcrt012FieldPt0acMask  = 0xc000
)

// GetPt0ac Product term 0, A input configuration
func (r *RegisterBfcrt012Type) GetPt0ac() RegisterBfcrt012FieldPt0_acEnumType {
	return RegisterBfcrt012FieldPt0_acEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt012FieldPt0acMask) >> RegisterBfcrt012FieldPt0acShift)
}

// SetPt0ac Product term 0, A input configuration
func (r *RegisterBfcrt012Type) SetPt0ac(value RegisterBfcrt012FieldPt0_acEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt012FieldPt0acMask)|(uint16(value)<<RegisterBfcrt012FieldPt0acShift))
}

// RegisterBfcrt232Type Boolean Function Term 2 and 3 Configuration Register for EVENTn
type RegisterBfcrt232Type uint16

func (r *RegisterBfcrt232Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBfcrt232Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBfcrt232Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBfcrt232Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBfcrt232Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterBfcrt232FieldPt3_dcEnumType uint8

const (
	// RegisterBfcrt232FieldPt3dcEnumPt3_dc_0 Force the D input in this product term to a logical zero
	RegisterBfcrt232FieldPt3dcEnumPt3_dc_0 RegisterBfcrt232FieldPt3_dcEnumType = 0x0

	// RegisterBfcrt232FieldPt3dcEnumPt3_dc_1 Pass the D input in this product term
	RegisterBfcrt232FieldPt3dcEnumPt3_dc_1 RegisterBfcrt232FieldPt3_dcEnumType = 0x1

	// RegisterBfcrt232FieldPt3dcEnumPt3_dc_2 Complement the D input in this product term
	RegisterBfcrt232FieldPt3dcEnumPt3_dc_2 RegisterBfcrt232FieldPt3_dcEnumType = 0x2

	// RegisterBfcrt232FieldPt3dcEnumPt3_dc_3 Force the D input in this product term to a logical one
	RegisterBfcrt232FieldPt3dcEnumPt3_dc_3 RegisterBfcrt232FieldPt3_dcEnumType = 0x3

	RegisterBfcrt232FieldPt3dcShift = 0
	RegisterBfcrt232FieldPt3dcMask  = 0x3
)

// GetPt3dc Product term 3, D input configuration
func (r *RegisterBfcrt232Type) GetPt3dc() RegisterBfcrt232FieldPt3_dcEnumType {
	return RegisterBfcrt232FieldPt3_dcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt232FieldPt3dcMask) >> RegisterBfcrt232FieldPt3dcShift)
}

// SetPt3dc Product term 3, D input configuration
func (r *RegisterBfcrt232Type) SetPt3dc(value RegisterBfcrt232FieldPt3_dcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt232FieldPt3dcMask)|(uint16(value)<<RegisterBfcrt232FieldPt3dcShift))
}

type RegisterBfcrt232FieldPt3_ccEnumType uint8

const (
	// RegisterBfcrt232FieldPt3ccEnumPt3_cc_0 Force the C input in this product term to a logical zero
	RegisterBfcrt232FieldPt3ccEnumPt3_cc_0 RegisterBfcrt232FieldPt3_ccEnumType = 0x0

	// RegisterBfcrt232FieldPt3ccEnumPt3_cc_1 Pass the C input in this product term
	RegisterBfcrt232FieldPt3ccEnumPt3_cc_1 RegisterBfcrt232FieldPt3_ccEnumType = 0x1

	// RegisterBfcrt232FieldPt3ccEnumPt3_cc_2 Complement the C input in this product term
	RegisterBfcrt232FieldPt3ccEnumPt3_cc_2 RegisterBfcrt232FieldPt3_ccEnumType = 0x2

	// RegisterBfcrt232FieldPt3ccEnumPt3_cc_3 Force the C input in this product term to a logical one
	RegisterBfcrt232FieldPt3ccEnumPt3_cc_3 RegisterBfcrt232FieldPt3_ccEnumType = 0x3

	RegisterBfcrt232FieldPt3ccShift = 2
	RegisterBfcrt232FieldPt3ccMask  = 0xc
)

// GetPt3cc Product term 3, C input configuration
func (r *RegisterBfcrt232Type) GetPt3cc() RegisterBfcrt232FieldPt3_ccEnumType {
	return RegisterBfcrt232FieldPt3_ccEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt232FieldPt3ccMask) >> RegisterBfcrt232FieldPt3ccShift)
}

// SetPt3cc Product term 3, C input configuration
func (r *RegisterBfcrt232Type) SetPt3cc(value RegisterBfcrt232FieldPt3_ccEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt232FieldPt3ccMask)|(uint16(value)<<RegisterBfcrt232FieldPt3ccShift))
}

type RegisterBfcrt232FieldPt3_bcEnumType uint8

const (
	// RegisterBfcrt232FieldPt3bcEnumPt3_bc_0 Force the B input in this product term to a logical zero
	RegisterBfcrt232FieldPt3bcEnumPt3_bc_0 RegisterBfcrt232FieldPt3_bcEnumType = 0x0

	// RegisterBfcrt232FieldPt3bcEnumPt3_bc_1 Pass the B input in this product term
	RegisterBfcrt232FieldPt3bcEnumPt3_bc_1 RegisterBfcrt232FieldPt3_bcEnumType = 0x1

	// RegisterBfcrt232FieldPt3bcEnumPt3_bc_2 Complement the B input in this product term
	RegisterBfcrt232FieldPt3bcEnumPt3_bc_2 RegisterBfcrt232FieldPt3_bcEnumType = 0x2

	// RegisterBfcrt232FieldPt3bcEnumPt3_bc_3 Force the B input in this product term to a logical one
	RegisterBfcrt232FieldPt3bcEnumPt3_bc_3 RegisterBfcrt232FieldPt3_bcEnumType = 0x3

	RegisterBfcrt232FieldPt3bcShift = 4
	RegisterBfcrt232FieldPt3bcMask  = 0x30
)

// GetPt3bc Product term 3, B input configuration
func (r *RegisterBfcrt232Type) GetPt3bc() RegisterBfcrt232FieldPt3_bcEnumType {
	return RegisterBfcrt232FieldPt3_bcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt232FieldPt3bcMask) >> RegisterBfcrt232FieldPt3bcShift)
}

// SetPt3bc Product term 3, B input configuration
func (r *RegisterBfcrt232Type) SetPt3bc(value RegisterBfcrt232FieldPt3_bcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt232FieldPt3bcMask)|(uint16(value)<<RegisterBfcrt232FieldPt3bcShift))
}

type RegisterBfcrt232FieldPt3_acEnumType uint8

const (
	// RegisterBfcrt232FieldPt3acEnumPt3_ac_0 Force the A input in this product term to a logical zero
	RegisterBfcrt232FieldPt3acEnumPt3_ac_0 RegisterBfcrt232FieldPt3_acEnumType = 0x0

	// RegisterBfcrt232FieldPt3acEnumPt3_ac_1 Pass the A input in this product term
	RegisterBfcrt232FieldPt3acEnumPt3_ac_1 RegisterBfcrt232FieldPt3_acEnumType = 0x1

	// RegisterBfcrt232FieldPt3acEnumPt3_ac_2 Complement the A input in this product term
	RegisterBfcrt232FieldPt3acEnumPt3_ac_2 RegisterBfcrt232FieldPt3_acEnumType = 0x2

	// RegisterBfcrt232FieldPt3acEnumPt3_ac_3 Force the A input in this product term to a logical one
	RegisterBfcrt232FieldPt3acEnumPt3_ac_3 RegisterBfcrt232FieldPt3_acEnumType = 0x3

	RegisterBfcrt232FieldPt3acShift = 6
	RegisterBfcrt232FieldPt3acMask  = 0xc0
)

// GetPt3ac Product term 3, A input configuration
func (r *RegisterBfcrt232Type) GetPt3ac() RegisterBfcrt232FieldPt3_acEnumType {
	return RegisterBfcrt232FieldPt3_acEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt232FieldPt3acMask) >> RegisterBfcrt232FieldPt3acShift)
}

// SetPt3ac Product term 3, A input configuration
func (r *RegisterBfcrt232Type) SetPt3ac(value RegisterBfcrt232FieldPt3_acEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt232FieldPt3acMask)|(uint16(value)<<RegisterBfcrt232FieldPt3acShift))
}

type RegisterBfcrt232FieldPt2_dcEnumType uint8

const (
	// RegisterBfcrt232FieldPt2dcEnumPt2_dc_0 Force the D input in this product term to a logical zero
	RegisterBfcrt232FieldPt2dcEnumPt2_dc_0 RegisterBfcrt232FieldPt2_dcEnumType = 0x0

	// RegisterBfcrt232FieldPt2dcEnumPt2_dc_1 Pass the D input in this product term
	RegisterBfcrt232FieldPt2dcEnumPt2_dc_1 RegisterBfcrt232FieldPt2_dcEnumType = 0x1

	// RegisterBfcrt232FieldPt2dcEnumPt2_dc_2 Complement the D input in this product term
	RegisterBfcrt232FieldPt2dcEnumPt2_dc_2 RegisterBfcrt232FieldPt2_dcEnumType = 0x2

	// RegisterBfcrt232FieldPt2dcEnumPt2_dc_3 Force the D input in this product term to a logical one
	RegisterBfcrt232FieldPt2dcEnumPt2_dc_3 RegisterBfcrt232FieldPt2_dcEnumType = 0x3

	RegisterBfcrt232FieldPt2dcShift = 8
	RegisterBfcrt232FieldPt2dcMask  = 0x300
)

// GetPt2dc Product term 2, D input configuration
func (r *RegisterBfcrt232Type) GetPt2dc() RegisterBfcrt232FieldPt2_dcEnumType {
	return RegisterBfcrt232FieldPt2_dcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt232FieldPt2dcMask) >> RegisterBfcrt232FieldPt2dcShift)
}

// SetPt2dc Product term 2, D input configuration
func (r *RegisterBfcrt232Type) SetPt2dc(value RegisterBfcrt232FieldPt2_dcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt232FieldPt2dcMask)|(uint16(value)<<RegisterBfcrt232FieldPt2dcShift))
}

type RegisterBfcrt232FieldPt2_ccEnumType uint8

const (
	// RegisterBfcrt232FieldPt2ccEnumPt2_cc_0 Force the C input in this product term to a logical zero
	RegisterBfcrt232FieldPt2ccEnumPt2_cc_0 RegisterBfcrt232FieldPt2_ccEnumType = 0x0

	// RegisterBfcrt232FieldPt2ccEnumPt2_cc_1 Pass the C input in this product term
	RegisterBfcrt232FieldPt2ccEnumPt2_cc_1 RegisterBfcrt232FieldPt2_ccEnumType = 0x1

	// RegisterBfcrt232FieldPt2ccEnumPt2_cc_2 Complement the C input in this product term
	RegisterBfcrt232FieldPt2ccEnumPt2_cc_2 RegisterBfcrt232FieldPt2_ccEnumType = 0x2

	// RegisterBfcrt232FieldPt2ccEnumPt2_cc_3 Force the C input in this product term to a logical one
	RegisterBfcrt232FieldPt2ccEnumPt2_cc_3 RegisterBfcrt232FieldPt2_ccEnumType = 0x3

	RegisterBfcrt232FieldPt2ccShift = 10
	RegisterBfcrt232FieldPt2ccMask  = 0xc00
)

// GetPt2cc Product term 2, C input configuration
func (r *RegisterBfcrt232Type) GetPt2cc() RegisterBfcrt232FieldPt2_ccEnumType {
	return RegisterBfcrt232FieldPt2_ccEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt232FieldPt2ccMask) >> RegisterBfcrt232FieldPt2ccShift)
}

// SetPt2cc Product term 2, C input configuration
func (r *RegisterBfcrt232Type) SetPt2cc(value RegisterBfcrt232FieldPt2_ccEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt232FieldPt2ccMask)|(uint16(value)<<RegisterBfcrt232FieldPt2ccShift))
}

type RegisterBfcrt232FieldPt2_bcEnumType uint8

const (
	// RegisterBfcrt232FieldPt2bcEnumPt2_bc_0 Force the B input in this product term to a logical zero
	RegisterBfcrt232FieldPt2bcEnumPt2_bc_0 RegisterBfcrt232FieldPt2_bcEnumType = 0x0

	// RegisterBfcrt232FieldPt2bcEnumPt2_bc_1 Pass the B input in this product term
	RegisterBfcrt232FieldPt2bcEnumPt2_bc_1 RegisterBfcrt232FieldPt2_bcEnumType = 0x1

	// RegisterBfcrt232FieldPt2bcEnumPt2_bc_2 Complement the B input in this product term
	RegisterBfcrt232FieldPt2bcEnumPt2_bc_2 RegisterBfcrt232FieldPt2_bcEnumType = 0x2

	// RegisterBfcrt232FieldPt2bcEnumPt2_bc_3 Force the B input in this product term to a logical one
	RegisterBfcrt232FieldPt2bcEnumPt2_bc_3 RegisterBfcrt232FieldPt2_bcEnumType = 0x3

	RegisterBfcrt232FieldPt2bcShift = 12
	RegisterBfcrt232FieldPt2bcMask  = 0x3000
)

// GetPt2bc Product term 2, B input configuration
func (r *RegisterBfcrt232Type) GetPt2bc() RegisterBfcrt232FieldPt2_bcEnumType {
	return RegisterBfcrt232FieldPt2_bcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt232FieldPt2bcMask) >> RegisterBfcrt232FieldPt2bcShift)
}

// SetPt2bc Product term 2, B input configuration
func (r *RegisterBfcrt232Type) SetPt2bc(value RegisterBfcrt232FieldPt2_bcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt232FieldPt2bcMask)|(uint16(value)<<RegisterBfcrt232FieldPt2bcShift))
}

type RegisterBfcrt232FieldPt2_acEnumType uint8

const (
	// RegisterBfcrt232FieldPt2acEnumPt2_ac_0 Force the A input in this product term to a logical zero
	RegisterBfcrt232FieldPt2acEnumPt2_ac_0 RegisterBfcrt232FieldPt2_acEnumType = 0x0

	// RegisterBfcrt232FieldPt2acEnumPt2_ac_1 Pass the A input in this product term
	RegisterBfcrt232FieldPt2acEnumPt2_ac_1 RegisterBfcrt232FieldPt2_acEnumType = 0x1

	// RegisterBfcrt232FieldPt2acEnumPt2_ac_2 Complement the A input in this product term
	RegisterBfcrt232FieldPt2acEnumPt2_ac_2 RegisterBfcrt232FieldPt2_acEnumType = 0x2

	// RegisterBfcrt232FieldPt2acEnumPt2_ac_3 Force the A input in this product term to a logical one
	RegisterBfcrt232FieldPt2acEnumPt2_ac_3 RegisterBfcrt232FieldPt2_acEnumType = 0x3

	RegisterBfcrt232FieldPt2acShift = 14
	RegisterBfcrt232FieldPt2acMask  = 0xc000
)

// GetPt2ac Product term 2, A input configuration
func (r *RegisterBfcrt232Type) GetPt2ac() RegisterBfcrt232FieldPt2_acEnumType {
	return RegisterBfcrt232FieldPt2_acEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt232FieldPt2acMask) >> RegisterBfcrt232FieldPt2acShift)
}

// SetPt2ac Product term 2, A input configuration
func (r *RegisterBfcrt232Type) SetPt2ac(value RegisterBfcrt232FieldPt2_acEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt232FieldPt2acMask)|(uint16(value)<<RegisterBfcrt232FieldPt2acShift))
}

// RegisterBfcrt013Type Boolean Function Term 0 and 1 Configuration Register for EVENTn
type RegisterBfcrt013Type uint16

func (r *RegisterBfcrt013Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBfcrt013Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBfcrt013Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBfcrt013Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBfcrt013Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterBfcrt013FieldPt1_dcEnumType uint8

const (
	// RegisterBfcrt013FieldPt1dcEnumPt1_dc_0 Force the D input in this product term to a logical zero
	RegisterBfcrt013FieldPt1dcEnumPt1_dc_0 RegisterBfcrt013FieldPt1_dcEnumType = 0x0

	// RegisterBfcrt013FieldPt1dcEnumPt1_dc_1 Pass the D input in this product term
	RegisterBfcrt013FieldPt1dcEnumPt1_dc_1 RegisterBfcrt013FieldPt1_dcEnumType = 0x1

	// RegisterBfcrt013FieldPt1dcEnumPt1_dc_2 Complement the D input in this product term
	RegisterBfcrt013FieldPt1dcEnumPt1_dc_2 RegisterBfcrt013FieldPt1_dcEnumType = 0x2

	// RegisterBfcrt013FieldPt1dcEnumPt1_dc_3 Force the D input in this product term to a logical one
	RegisterBfcrt013FieldPt1dcEnumPt1_dc_3 RegisterBfcrt013FieldPt1_dcEnumType = 0x3

	RegisterBfcrt013FieldPt1dcShift = 0
	RegisterBfcrt013FieldPt1dcMask  = 0x3
)

// GetPt1dc Product term 1, D input configuration
func (r *RegisterBfcrt013Type) GetPt1dc() RegisterBfcrt013FieldPt1_dcEnumType {
	return RegisterBfcrt013FieldPt1_dcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt013FieldPt1dcMask) >> RegisterBfcrt013FieldPt1dcShift)
}

// SetPt1dc Product term 1, D input configuration
func (r *RegisterBfcrt013Type) SetPt1dc(value RegisterBfcrt013FieldPt1_dcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt013FieldPt1dcMask)|(uint16(value)<<RegisterBfcrt013FieldPt1dcShift))
}

type RegisterBfcrt013FieldPt1_ccEnumType uint8

const (
	// RegisterBfcrt013FieldPt1ccEnumPt1_cc_0 Force the C input in this product term to a logical zero
	RegisterBfcrt013FieldPt1ccEnumPt1_cc_0 RegisterBfcrt013FieldPt1_ccEnumType = 0x0

	// RegisterBfcrt013FieldPt1ccEnumPt1_cc_1 Pass the C input in this product term
	RegisterBfcrt013FieldPt1ccEnumPt1_cc_1 RegisterBfcrt013FieldPt1_ccEnumType = 0x1

	// RegisterBfcrt013FieldPt1ccEnumPt1_cc_2 Complement the C input in this product term
	RegisterBfcrt013FieldPt1ccEnumPt1_cc_2 RegisterBfcrt013FieldPt1_ccEnumType = 0x2

	// RegisterBfcrt013FieldPt1ccEnumPt1_cc_3 Force the C input in this product term to a logical one
	RegisterBfcrt013FieldPt1ccEnumPt1_cc_3 RegisterBfcrt013FieldPt1_ccEnumType = 0x3

	RegisterBfcrt013FieldPt1ccShift = 2
	RegisterBfcrt013FieldPt1ccMask  = 0xc
)

// GetPt1cc Product term 1, C input configuration
func (r *RegisterBfcrt013Type) GetPt1cc() RegisterBfcrt013FieldPt1_ccEnumType {
	return RegisterBfcrt013FieldPt1_ccEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt013FieldPt1ccMask) >> RegisterBfcrt013FieldPt1ccShift)
}

// SetPt1cc Product term 1, C input configuration
func (r *RegisterBfcrt013Type) SetPt1cc(value RegisterBfcrt013FieldPt1_ccEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt013FieldPt1ccMask)|(uint16(value)<<RegisterBfcrt013FieldPt1ccShift))
}

type RegisterBfcrt013FieldPt1_bcEnumType uint8

const (
	// RegisterBfcrt013FieldPt1bcEnumPt1_bc_0 Force the B input in this product term to a logical zero
	RegisterBfcrt013FieldPt1bcEnumPt1_bc_0 RegisterBfcrt013FieldPt1_bcEnumType = 0x0

	// RegisterBfcrt013FieldPt1bcEnumPt1_bc_1 Pass the B input in this product term
	RegisterBfcrt013FieldPt1bcEnumPt1_bc_1 RegisterBfcrt013FieldPt1_bcEnumType = 0x1

	// RegisterBfcrt013FieldPt1bcEnumPt1_bc_2 Complement the B input in this product term
	RegisterBfcrt013FieldPt1bcEnumPt1_bc_2 RegisterBfcrt013FieldPt1_bcEnumType = 0x2

	// RegisterBfcrt013FieldPt1bcEnumPt1_bc_3 Force the B input in this product term to a logical one
	RegisterBfcrt013FieldPt1bcEnumPt1_bc_3 RegisterBfcrt013FieldPt1_bcEnumType = 0x3

	RegisterBfcrt013FieldPt1bcShift = 4
	RegisterBfcrt013FieldPt1bcMask  = 0x30
)

// GetPt1bc Product term 1, B input configuration
func (r *RegisterBfcrt013Type) GetPt1bc() RegisterBfcrt013FieldPt1_bcEnumType {
	return RegisterBfcrt013FieldPt1_bcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt013FieldPt1bcMask) >> RegisterBfcrt013FieldPt1bcShift)
}

// SetPt1bc Product term 1, B input configuration
func (r *RegisterBfcrt013Type) SetPt1bc(value RegisterBfcrt013FieldPt1_bcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt013FieldPt1bcMask)|(uint16(value)<<RegisterBfcrt013FieldPt1bcShift))
}

type RegisterBfcrt013FieldPt1_acEnumType uint8

const (
	// RegisterBfcrt013FieldPt1acEnumPt1_ac_0 Force the A input in this product term to a logical zero
	RegisterBfcrt013FieldPt1acEnumPt1_ac_0 RegisterBfcrt013FieldPt1_acEnumType = 0x0

	// RegisterBfcrt013FieldPt1acEnumPt1_ac_1 Pass the A input in this product term
	RegisterBfcrt013FieldPt1acEnumPt1_ac_1 RegisterBfcrt013FieldPt1_acEnumType = 0x1

	// RegisterBfcrt013FieldPt1acEnumPt1_ac_2 Complement the A input in this product term
	RegisterBfcrt013FieldPt1acEnumPt1_ac_2 RegisterBfcrt013FieldPt1_acEnumType = 0x2

	// RegisterBfcrt013FieldPt1acEnumPt1_ac_3 Force the A input in this product term to a logical one
	RegisterBfcrt013FieldPt1acEnumPt1_ac_3 RegisterBfcrt013FieldPt1_acEnumType = 0x3

	RegisterBfcrt013FieldPt1acShift = 6
	RegisterBfcrt013FieldPt1acMask  = 0xc0
)

// GetPt1ac Product term 1, A input configuration
func (r *RegisterBfcrt013Type) GetPt1ac() RegisterBfcrt013FieldPt1_acEnumType {
	return RegisterBfcrt013FieldPt1_acEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt013FieldPt1acMask) >> RegisterBfcrt013FieldPt1acShift)
}

// SetPt1ac Product term 1, A input configuration
func (r *RegisterBfcrt013Type) SetPt1ac(value RegisterBfcrt013FieldPt1_acEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt013FieldPt1acMask)|(uint16(value)<<RegisterBfcrt013FieldPt1acShift))
}

type RegisterBfcrt013FieldPt0_dcEnumType uint8

const (
	// RegisterBfcrt013FieldPt0dcEnumPt0_dc_0 Force the D input in this product term to a logical zero
	RegisterBfcrt013FieldPt0dcEnumPt0_dc_0 RegisterBfcrt013FieldPt0_dcEnumType = 0x0

	// RegisterBfcrt013FieldPt0dcEnumPt0_dc_1 Pass the D input in this product term
	RegisterBfcrt013FieldPt0dcEnumPt0_dc_1 RegisterBfcrt013FieldPt0_dcEnumType = 0x1

	// RegisterBfcrt013FieldPt0dcEnumPt0_dc_2 Complement the D input in this product term
	RegisterBfcrt013FieldPt0dcEnumPt0_dc_2 RegisterBfcrt013FieldPt0_dcEnumType = 0x2

	// RegisterBfcrt013FieldPt0dcEnumPt0_dc_3 Force the D input in this product term to a logical one
	RegisterBfcrt013FieldPt0dcEnumPt0_dc_3 RegisterBfcrt013FieldPt0_dcEnumType = 0x3

	RegisterBfcrt013FieldPt0dcShift = 8
	RegisterBfcrt013FieldPt0dcMask  = 0x300
)

// GetPt0dc Product term 0, D input configuration
func (r *RegisterBfcrt013Type) GetPt0dc() RegisterBfcrt013FieldPt0_dcEnumType {
	return RegisterBfcrt013FieldPt0_dcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt013FieldPt0dcMask) >> RegisterBfcrt013FieldPt0dcShift)
}

// SetPt0dc Product term 0, D input configuration
func (r *RegisterBfcrt013Type) SetPt0dc(value RegisterBfcrt013FieldPt0_dcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt013FieldPt0dcMask)|(uint16(value)<<RegisterBfcrt013FieldPt0dcShift))
}

type RegisterBfcrt013FieldPt0_ccEnumType uint8

const (
	// RegisterBfcrt013FieldPt0ccEnumPt0_cc_0 Force the C input in this product term to a logical zero
	RegisterBfcrt013FieldPt0ccEnumPt0_cc_0 RegisterBfcrt013FieldPt0_ccEnumType = 0x0

	// RegisterBfcrt013FieldPt0ccEnumPt0_cc_1 Pass the C input in this product term
	RegisterBfcrt013FieldPt0ccEnumPt0_cc_1 RegisterBfcrt013FieldPt0_ccEnumType = 0x1

	// RegisterBfcrt013FieldPt0ccEnumPt0_cc_2 Complement the C input in this product term
	RegisterBfcrt013FieldPt0ccEnumPt0_cc_2 RegisterBfcrt013FieldPt0_ccEnumType = 0x2

	// RegisterBfcrt013FieldPt0ccEnumPt0_cc_3 Force the C input in this product term to a logical one
	RegisterBfcrt013FieldPt0ccEnumPt0_cc_3 RegisterBfcrt013FieldPt0_ccEnumType = 0x3

	RegisterBfcrt013FieldPt0ccShift = 10
	RegisterBfcrt013FieldPt0ccMask  = 0xc00
)

// GetPt0cc Product term 0, C input configuration
func (r *RegisterBfcrt013Type) GetPt0cc() RegisterBfcrt013FieldPt0_ccEnumType {
	return RegisterBfcrt013FieldPt0_ccEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt013FieldPt0ccMask) >> RegisterBfcrt013FieldPt0ccShift)
}

// SetPt0cc Product term 0, C input configuration
func (r *RegisterBfcrt013Type) SetPt0cc(value RegisterBfcrt013FieldPt0_ccEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt013FieldPt0ccMask)|(uint16(value)<<RegisterBfcrt013FieldPt0ccShift))
}

type RegisterBfcrt013FieldPt0_bcEnumType uint8

const (
	// RegisterBfcrt013FieldPt0bcEnumPt0_bc_0 Force the B input in this product term to a logical zero
	RegisterBfcrt013FieldPt0bcEnumPt0_bc_0 RegisterBfcrt013FieldPt0_bcEnumType = 0x0

	// RegisterBfcrt013FieldPt0bcEnumPt0_bc_1 Pass the B input in this product term
	RegisterBfcrt013FieldPt0bcEnumPt0_bc_1 RegisterBfcrt013FieldPt0_bcEnumType = 0x1

	// RegisterBfcrt013FieldPt0bcEnumPt0_bc_2 Complement the B input in this product term
	RegisterBfcrt013FieldPt0bcEnumPt0_bc_2 RegisterBfcrt013FieldPt0_bcEnumType = 0x2

	// RegisterBfcrt013FieldPt0bcEnumPt0_bc_3 Force the B input in this product term to a logical one
	RegisterBfcrt013FieldPt0bcEnumPt0_bc_3 RegisterBfcrt013FieldPt0_bcEnumType = 0x3

	RegisterBfcrt013FieldPt0bcShift = 12
	RegisterBfcrt013FieldPt0bcMask  = 0x3000
)

// GetPt0bc Product term 0, B input configuration
func (r *RegisterBfcrt013Type) GetPt0bc() RegisterBfcrt013FieldPt0_bcEnumType {
	return RegisterBfcrt013FieldPt0_bcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt013FieldPt0bcMask) >> RegisterBfcrt013FieldPt0bcShift)
}

// SetPt0bc Product term 0, B input configuration
func (r *RegisterBfcrt013Type) SetPt0bc(value RegisterBfcrt013FieldPt0_bcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt013FieldPt0bcMask)|(uint16(value)<<RegisterBfcrt013FieldPt0bcShift))
}

type RegisterBfcrt013FieldPt0_acEnumType uint8

const (
	// RegisterBfcrt013FieldPt0acEnumPt0_ac_0 Force the A input in this product term to a logical zero
	RegisterBfcrt013FieldPt0acEnumPt0_ac_0 RegisterBfcrt013FieldPt0_acEnumType = 0x0

	// RegisterBfcrt013FieldPt0acEnumPt0_ac_1 Pass the A input in this product term
	RegisterBfcrt013FieldPt0acEnumPt0_ac_1 RegisterBfcrt013FieldPt0_acEnumType = 0x1

	// RegisterBfcrt013FieldPt0acEnumPt0_ac_2 Complement the A input in this product term
	RegisterBfcrt013FieldPt0acEnumPt0_ac_2 RegisterBfcrt013FieldPt0_acEnumType = 0x2

	// RegisterBfcrt013FieldPt0acEnumPt0_ac_3 Force the A input in this product term to a logical one
	RegisterBfcrt013FieldPt0acEnumPt0_ac_3 RegisterBfcrt013FieldPt0_acEnumType = 0x3

	RegisterBfcrt013FieldPt0acShift = 14
	RegisterBfcrt013FieldPt0acMask  = 0xc000
)

// GetPt0ac Product term 0, A input configuration
func (r *RegisterBfcrt013Type) GetPt0ac() RegisterBfcrt013FieldPt0_acEnumType {
	return RegisterBfcrt013FieldPt0_acEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt013FieldPt0acMask) >> RegisterBfcrt013FieldPt0acShift)
}

// SetPt0ac Product term 0, A input configuration
func (r *RegisterBfcrt013Type) SetPt0ac(value RegisterBfcrt013FieldPt0_acEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt013FieldPt0acMask)|(uint16(value)<<RegisterBfcrt013FieldPt0acShift))
}

// RegisterBfcrt233Type Boolean Function Term 2 and 3 Configuration Register for EVENTn
type RegisterBfcrt233Type uint16

func (r *RegisterBfcrt233Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBfcrt233Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBfcrt233Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBfcrt233Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBfcrt233Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterBfcrt233FieldPt3_dcEnumType uint8

const (
	// RegisterBfcrt233FieldPt3dcEnumPt3_dc_0 Force the D input in this product term to a logical zero
	RegisterBfcrt233FieldPt3dcEnumPt3_dc_0 RegisterBfcrt233FieldPt3_dcEnumType = 0x0

	// RegisterBfcrt233FieldPt3dcEnumPt3_dc_1 Pass the D input in this product term
	RegisterBfcrt233FieldPt3dcEnumPt3_dc_1 RegisterBfcrt233FieldPt3_dcEnumType = 0x1

	// RegisterBfcrt233FieldPt3dcEnumPt3_dc_2 Complement the D input in this product term
	RegisterBfcrt233FieldPt3dcEnumPt3_dc_2 RegisterBfcrt233FieldPt3_dcEnumType = 0x2

	// RegisterBfcrt233FieldPt3dcEnumPt3_dc_3 Force the D input in this product term to a logical one
	RegisterBfcrt233FieldPt3dcEnumPt3_dc_3 RegisterBfcrt233FieldPt3_dcEnumType = 0x3

	RegisterBfcrt233FieldPt3dcShift = 0
	RegisterBfcrt233FieldPt3dcMask  = 0x3
)

// GetPt3dc Product term 3, D input configuration
func (r *RegisterBfcrt233Type) GetPt3dc() RegisterBfcrt233FieldPt3_dcEnumType {
	return RegisterBfcrt233FieldPt3_dcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt233FieldPt3dcMask) >> RegisterBfcrt233FieldPt3dcShift)
}

// SetPt3dc Product term 3, D input configuration
func (r *RegisterBfcrt233Type) SetPt3dc(value RegisterBfcrt233FieldPt3_dcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt233FieldPt3dcMask)|(uint16(value)<<RegisterBfcrt233FieldPt3dcShift))
}

type RegisterBfcrt233FieldPt3_ccEnumType uint8

const (
	// RegisterBfcrt233FieldPt3ccEnumPt3_cc_0 Force the C input in this product term to a logical zero
	RegisterBfcrt233FieldPt3ccEnumPt3_cc_0 RegisterBfcrt233FieldPt3_ccEnumType = 0x0

	// RegisterBfcrt233FieldPt3ccEnumPt3_cc_1 Pass the C input in this product term
	RegisterBfcrt233FieldPt3ccEnumPt3_cc_1 RegisterBfcrt233FieldPt3_ccEnumType = 0x1

	// RegisterBfcrt233FieldPt3ccEnumPt3_cc_2 Complement the C input in this product term
	RegisterBfcrt233FieldPt3ccEnumPt3_cc_2 RegisterBfcrt233FieldPt3_ccEnumType = 0x2

	// RegisterBfcrt233FieldPt3ccEnumPt3_cc_3 Force the C input in this product term to a logical one
	RegisterBfcrt233FieldPt3ccEnumPt3_cc_3 RegisterBfcrt233FieldPt3_ccEnumType = 0x3

	RegisterBfcrt233FieldPt3ccShift = 2
	RegisterBfcrt233FieldPt3ccMask  = 0xc
)

// GetPt3cc Product term 3, C input configuration
func (r *RegisterBfcrt233Type) GetPt3cc() RegisterBfcrt233FieldPt3_ccEnumType {
	return RegisterBfcrt233FieldPt3_ccEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt233FieldPt3ccMask) >> RegisterBfcrt233FieldPt3ccShift)
}

// SetPt3cc Product term 3, C input configuration
func (r *RegisterBfcrt233Type) SetPt3cc(value RegisterBfcrt233FieldPt3_ccEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt233FieldPt3ccMask)|(uint16(value)<<RegisterBfcrt233FieldPt3ccShift))
}

type RegisterBfcrt233FieldPt3_bcEnumType uint8

const (
	// RegisterBfcrt233FieldPt3bcEnumPt3_bc_0 Force the B input in this product term to a logical zero
	RegisterBfcrt233FieldPt3bcEnumPt3_bc_0 RegisterBfcrt233FieldPt3_bcEnumType = 0x0

	// RegisterBfcrt233FieldPt3bcEnumPt3_bc_1 Pass the B input in this product term
	RegisterBfcrt233FieldPt3bcEnumPt3_bc_1 RegisterBfcrt233FieldPt3_bcEnumType = 0x1

	// RegisterBfcrt233FieldPt3bcEnumPt3_bc_2 Complement the B input in this product term
	RegisterBfcrt233FieldPt3bcEnumPt3_bc_2 RegisterBfcrt233FieldPt3_bcEnumType = 0x2

	// RegisterBfcrt233FieldPt3bcEnumPt3_bc_3 Force the B input in this product term to a logical one
	RegisterBfcrt233FieldPt3bcEnumPt3_bc_3 RegisterBfcrt233FieldPt3_bcEnumType = 0x3

	RegisterBfcrt233FieldPt3bcShift = 4
	RegisterBfcrt233FieldPt3bcMask  = 0x30
)

// GetPt3bc Product term 3, B input configuration
func (r *RegisterBfcrt233Type) GetPt3bc() RegisterBfcrt233FieldPt3_bcEnumType {
	return RegisterBfcrt233FieldPt3_bcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt233FieldPt3bcMask) >> RegisterBfcrt233FieldPt3bcShift)
}

// SetPt3bc Product term 3, B input configuration
func (r *RegisterBfcrt233Type) SetPt3bc(value RegisterBfcrt233FieldPt3_bcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt233FieldPt3bcMask)|(uint16(value)<<RegisterBfcrt233FieldPt3bcShift))
}

type RegisterBfcrt233FieldPt3_acEnumType uint8

const (
	// RegisterBfcrt233FieldPt3acEnumPt3_ac_0 Force the A input in this product term to a logical zero
	RegisterBfcrt233FieldPt3acEnumPt3_ac_0 RegisterBfcrt233FieldPt3_acEnumType = 0x0

	// RegisterBfcrt233FieldPt3acEnumPt3_ac_1 Pass the A input in this product term
	RegisterBfcrt233FieldPt3acEnumPt3_ac_1 RegisterBfcrt233FieldPt3_acEnumType = 0x1

	// RegisterBfcrt233FieldPt3acEnumPt3_ac_2 Complement the A input in this product term
	RegisterBfcrt233FieldPt3acEnumPt3_ac_2 RegisterBfcrt233FieldPt3_acEnumType = 0x2

	// RegisterBfcrt233FieldPt3acEnumPt3_ac_3 Force the A input in this product term to a logical one
	RegisterBfcrt233FieldPt3acEnumPt3_ac_3 RegisterBfcrt233FieldPt3_acEnumType = 0x3

	RegisterBfcrt233FieldPt3acShift = 6
	RegisterBfcrt233FieldPt3acMask  = 0xc0
)

// GetPt3ac Product term 3, A input configuration
func (r *RegisterBfcrt233Type) GetPt3ac() RegisterBfcrt233FieldPt3_acEnumType {
	return RegisterBfcrt233FieldPt3_acEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt233FieldPt3acMask) >> RegisterBfcrt233FieldPt3acShift)
}

// SetPt3ac Product term 3, A input configuration
func (r *RegisterBfcrt233Type) SetPt3ac(value RegisterBfcrt233FieldPt3_acEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt233FieldPt3acMask)|(uint16(value)<<RegisterBfcrt233FieldPt3acShift))
}

type RegisterBfcrt233FieldPt2_dcEnumType uint8

const (
	// RegisterBfcrt233FieldPt2dcEnumPt2_dc_0 Force the D input in this product term to a logical zero
	RegisterBfcrt233FieldPt2dcEnumPt2_dc_0 RegisterBfcrt233FieldPt2_dcEnumType = 0x0

	// RegisterBfcrt233FieldPt2dcEnumPt2_dc_1 Pass the D input in this product term
	RegisterBfcrt233FieldPt2dcEnumPt2_dc_1 RegisterBfcrt233FieldPt2_dcEnumType = 0x1

	// RegisterBfcrt233FieldPt2dcEnumPt2_dc_2 Complement the D input in this product term
	RegisterBfcrt233FieldPt2dcEnumPt2_dc_2 RegisterBfcrt233FieldPt2_dcEnumType = 0x2

	// RegisterBfcrt233FieldPt2dcEnumPt2_dc_3 Force the D input in this product term to a logical one
	RegisterBfcrt233FieldPt2dcEnumPt2_dc_3 RegisterBfcrt233FieldPt2_dcEnumType = 0x3

	RegisterBfcrt233FieldPt2dcShift = 8
	RegisterBfcrt233FieldPt2dcMask  = 0x300
)

// GetPt2dc Product term 2, D input configuration
func (r *RegisterBfcrt233Type) GetPt2dc() RegisterBfcrt233FieldPt2_dcEnumType {
	return RegisterBfcrt233FieldPt2_dcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt233FieldPt2dcMask) >> RegisterBfcrt233FieldPt2dcShift)
}

// SetPt2dc Product term 2, D input configuration
func (r *RegisterBfcrt233Type) SetPt2dc(value RegisterBfcrt233FieldPt2_dcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt233FieldPt2dcMask)|(uint16(value)<<RegisterBfcrt233FieldPt2dcShift))
}

type RegisterBfcrt233FieldPt2_ccEnumType uint8

const (
	// RegisterBfcrt233FieldPt2ccEnumPt2_cc_0 Force the C input in this product term to a logical zero
	RegisterBfcrt233FieldPt2ccEnumPt2_cc_0 RegisterBfcrt233FieldPt2_ccEnumType = 0x0

	// RegisterBfcrt233FieldPt2ccEnumPt2_cc_1 Pass the C input in this product term
	RegisterBfcrt233FieldPt2ccEnumPt2_cc_1 RegisterBfcrt233FieldPt2_ccEnumType = 0x1

	// RegisterBfcrt233FieldPt2ccEnumPt2_cc_2 Complement the C input in this product term
	RegisterBfcrt233FieldPt2ccEnumPt2_cc_2 RegisterBfcrt233FieldPt2_ccEnumType = 0x2

	// RegisterBfcrt233FieldPt2ccEnumPt2_cc_3 Force the C input in this product term to a logical one
	RegisterBfcrt233FieldPt2ccEnumPt2_cc_3 RegisterBfcrt233FieldPt2_ccEnumType = 0x3

	RegisterBfcrt233FieldPt2ccShift = 10
	RegisterBfcrt233FieldPt2ccMask  = 0xc00
)

// GetPt2cc Product term 2, C input configuration
func (r *RegisterBfcrt233Type) GetPt2cc() RegisterBfcrt233FieldPt2_ccEnumType {
	return RegisterBfcrt233FieldPt2_ccEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt233FieldPt2ccMask) >> RegisterBfcrt233FieldPt2ccShift)
}

// SetPt2cc Product term 2, C input configuration
func (r *RegisterBfcrt233Type) SetPt2cc(value RegisterBfcrt233FieldPt2_ccEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt233FieldPt2ccMask)|(uint16(value)<<RegisterBfcrt233FieldPt2ccShift))
}

type RegisterBfcrt233FieldPt2_bcEnumType uint8

const (
	// RegisterBfcrt233FieldPt2bcEnumPt2_bc_0 Force the B input in this product term to a logical zero
	RegisterBfcrt233FieldPt2bcEnumPt2_bc_0 RegisterBfcrt233FieldPt2_bcEnumType = 0x0

	// RegisterBfcrt233FieldPt2bcEnumPt2_bc_1 Pass the B input in this product term
	RegisterBfcrt233FieldPt2bcEnumPt2_bc_1 RegisterBfcrt233FieldPt2_bcEnumType = 0x1

	// RegisterBfcrt233FieldPt2bcEnumPt2_bc_2 Complement the B input in this product term
	RegisterBfcrt233FieldPt2bcEnumPt2_bc_2 RegisterBfcrt233FieldPt2_bcEnumType = 0x2

	// RegisterBfcrt233FieldPt2bcEnumPt2_bc_3 Force the B input in this product term to a logical one
	RegisterBfcrt233FieldPt2bcEnumPt2_bc_3 RegisterBfcrt233FieldPt2_bcEnumType = 0x3

	RegisterBfcrt233FieldPt2bcShift = 12
	RegisterBfcrt233FieldPt2bcMask  = 0x3000
)

// GetPt2bc Product term 2, B input configuration
func (r *RegisterBfcrt233Type) GetPt2bc() RegisterBfcrt233FieldPt2_bcEnumType {
	return RegisterBfcrt233FieldPt2_bcEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt233FieldPt2bcMask) >> RegisterBfcrt233FieldPt2bcShift)
}

// SetPt2bc Product term 2, B input configuration
func (r *RegisterBfcrt233Type) SetPt2bc(value RegisterBfcrt233FieldPt2_bcEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt233FieldPt2bcMask)|(uint16(value)<<RegisterBfcrt233FieldPt2bcShift))
}

type RegisterBfcrt233FieldPt2_acEnumType uint8

const (
	// RegisterBfcrt233FieldPt2acEnumPt2_ac_0 Force the A input in this product term to a logical zero
	RegisterBfcrt233FieldPt2acEnumPt2_ac_0 RegisterBfcrt233FieldPt2_acEnumType = 0x0

	// RegisterBfcrt233FieldPt2acEnumPt2_ac_1 Pass the A input in this product term
	RegisterBfcrt233FieldPt2acEnumPt2_ac_1 RegisterBfcrt233FieldPt2_acEnumType = 0x1

	// RegisterBfcrt233FieldPt2acEnumPt2_ac_2 Complement the A input in this product term
	RegisterBfcrt233FieldPt2acEnumPt2_ac_2 RegisterBfcrt233FieldPt2_acEnumType = 0x2

	// RegisterBfcrt233FieldPt2acEnumPt2_ac_3 Force the A input in this product term to a logical one
	RegisterBfcrt233FieldPt2acEnumPt2_ac_3 RegisterBfcrt233FieldPt2_acEnumType = 0x3

	RegisterBfcrt233FieldPt2acShift = 14
	RegisterBfcrt233FieldPt2acMask  = 0xc000
)

// GetPt2ac Product term 2, A input configuration
func (r *RegisterBfcrt233Type) GetPt2ac() RegisterBfcrt233FieldPt2_acEnumType {
	return RegisterBfcrt233FieldPt2_acEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBfcrt233FieldPt2acMask) >> RegisterBfcrt233FieldPt2acShift)
}

// SetPt2ac Product term 2, A input configuration
func (r *RegisterBfcrt233Type) SetPt2ac(value RegisterBfcrt233FieldPt2_acEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterBfcrt233FieldPt2acMask)|(uint16(value)<<RegisterBfcrt233FieldPt2acShift))
}
