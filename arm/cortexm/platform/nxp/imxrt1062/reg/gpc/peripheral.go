//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package gpc

import (
	"unsafe"
	"volatile"
)

var (
	Gpc = (*_gpc)(unsafe.Pointer(uintptr(0x400f4000)))
)

type _gpc struct {
	Cntr RegisterCntrType
	_    [4]byte
	Imr1 RegisterImr1Type
	Imr2 RegisterImr2Type
	Imr3 RegisterImr3Type
	Imr4 RegisterImr4Type
	Isr1 RegisterIsr1Type
	Isr2 RegisterIsr2Type
	Isr3 RegisterIsr3Type
	Isr4 RegisterIsr4Type
	_    [12]byte
	Imr5 RegisterImr5Type
	Isr5 RegisterIsr5Type
}

// RegisterCntrType GPC Interface control register
type RegisterCntrType uint32

func (r *RegisterCntrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCntrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCntrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCntrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCntrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCntrFieldMega_pdn_reqEnumType bool

const (
	// RegisterCntrFieldMegapdnreqEnumMega_pdn_req_0 No Request
	RegisterCntrFieldMegapdnreqEnumMega_pdn_req_0 RegisterCntrFieldMega_pdn_reqEnumType = false

	// RegisterCntrFieldMegapdnreqEnumMega_pdn_req_1 Request power down sequence
	RegisterCntrFieldMegapdnreqEnumMega_pdn_req_1 RegisterCntrFieldMega_pdn_reqEnumType = true

	RegisterCntrFieldMegapdnreqShift = 2
	RegisterCntrFieldMegapdnreqMask  = 0x4
)

// GetMegapdnreq MEGA domain power down request
func (r *RegisterCntrType) GetMegapdnreq() RegisterCntrFieldMega_pdn_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCntrFieldMegapdnreqMask) != 0
}

// SetMegapdnreq MEGA domain power down request
func (r *RegisterCntrType) SetMegapdnreq(value RegisterCntrFieldMega_pdn_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCntrFieldMegapdnreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCntrFieldMegapdnreqMask)
	}
}

type RegisterCntrFieldMega_pup_reqEnumType bool

const (
	// RegisterCntrFieldMegapupreqEnumMega_pup_req_0 No Request
	RegisterCntrFieldMegapupreqEnumMega_pup_req_0 RegisterCntrFieldMega_pup_reqEnumType = false

	// RegisterCntrFieldMegapupreqEnumMega_pup_req_1 Request power up sequence
	RegisterCntrFieldMegapupreqEnumMega_pup_req_1 RegisterCntrFieldMega_pup_reqEnumType = true

	RegisterCntrFieldMegapupreqShift = 3
	RegisterCntrFieldMegapupreqMask  = 0x8
)

// GetMegapupreq MEGA domain power up request
func (r *RegisterCntrType) GetMegapupreq() RegisterCntrFieldMega_pup_reqEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCntrFieldMegapupreqMask) != 0
}

// SetMegapupreq MEGA domain power up request
func (r *RegisterCntrType) SetMegapupreq(value RegisterCntrFieldMega_pup_reqEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCntrFieldMegapupreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCntrFieldMegapupreqMask)
	}
}

type RegisterCntrFieldPdram0_pgeEnumType bool

const (
	// RegisterCntrFieldPdram0pgeEnumPdram0_pge_0 FlexRAM PDRAM0 domain will keep power on even if CPU core is power down.
	RegisterCntrFieldPdram0pgeEnumPdram0_pge_0 RegisterCntrFieldPdram0_pgeEnumType = false

	// RegisterCntrFieldPdram0pgeEnumPdram0_pge_1 FlexRAM PDRAM0 domain will be power down once when CPU core is power down.
	RegisterCntrFieldPdram0pgeEnumPdram0_pge_1 RegisterCntrFieldPdram0_pgeEnumType = true

	RegisterCntrFieldPdram0pgeShift = 22
	RegisterCntrFieldPdram0pgeMask  = 0x400000
)

// GetPdram0pge FlexRAM PDRAM0 Power Gate Enable
func (r *RegisterCntrType) GetPdram0pge() RegisterCntrFieldPdram0_pgeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCntrFieldPdram0pgeMask) != 0
}

// SetPdram0pge FlexRAM PDRAM0 Power Gate Enable
func (r *RegisterCntrType) SetPdram0pge(value RegisterCntrFieldPdram0_pgeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCntrFieldPdram0pgeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCntrFieldPdram0pgeMask)
	}
}

// RegisterImr1Type IRQ masking register 1
type RegisterImr1Type uint32

func (r *RegisterImr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterImr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterImr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterImr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterImr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterImr1FieldImr1Shift = 0
	RegisterImr1FieldImr1Mask  = 0xffffffff
)

// GetImr1 IRQ[31:0] masking bits: 1-irq masked, 0-irq is not masked
func (r *RegisterImr1Type) GetImr1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterImr1FieldImr1Mask) >> RegisterImr1FieldImr1Shift)
}

// SetImr1 IRQ[31:0] masking bits: 1-irq masked, 0-irq is not masked
func (r *RegisterImr1Type) SetImr1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterImr1FieldImr1Mask)|(uint32(value)<<RegisterImr1FieldImr1Shift))
}

// RegisterImr2Type IRQ masking register 2
type RegisterImr2Type uint32

func (r *RegisterImr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterImr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterImr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterImr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterImr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterImr2FieldImr2Shift = 0
	RegisterImr2FieldImr2Mask  = 0xffffffff
)

// GetImr2 IRQ[63:32] masking bits: 1-irq masked, 0-irq is not masked
func (r *RegisterImr2Type) GetImr2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterImr2FieldImr2Mask) >> RegisterImr2FieldImr2Shift)
}

// SetImr2 IRQ[63:32] masking bits: 1-irq masked, 0-irq is not masked
func (r *RegisterImr2Type) SetImr2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterImr2FieldImr2Mask)|(uint32(value)<<RegisterImr2FieldImr2Shift))
}

// RegisterImr3Type IRQ masking register 3
type RegisterImr3Type uint32

func (r *RegisterImr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterImr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterImr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterImr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterImr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterImr3FieldImr3Shift = 0
	RegisterImr3FieldImr3Mask  = 0xffffffff
)

// GetImr3 IRQ[95:64] masking bits: 1-irq masked, 0-irq is not masked
func (r *RegisterImr3Type) GetImr3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterImr3FieldImr3Mask) >> RegisterImr3FieldImr3Shift)
}

// SetImr3 IRQ[95:64] masking bits: 1-irq masked, 0-irq is not masked
func (r *RegisterImr3Type) SetImr3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterImr3FieldImr3Mask)|(uint32(value)<<RegisterImr3FieldImr3Shift))
}

// RegisterImr4Type IRQ masking register 4
type RegisterImr4Type uint32

func (r *RegisterImr4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterImr4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterImr4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterImr4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterImr4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterImr4FieldImr4Shift = 0
	RegisterImr4FieldImr4Mask  = 0xffffffff
)

// GetImr4 IRQ[127:96] masking bits: 1-irq masked, 0-irq is not masked
func (r *RegisterImr4Type) GetImr4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterImr4FieldImr4Mask) >> RegisterImr4FieldImr4Shift)
}

// SetImr4 IRQ[127:96] masking bits: 1-irq masked, 0-irq is not masked
func (r *RegisterImr4Type) SetImr4(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterImr4FieldImr4Mask)|(uint32(value)<<RegisterImr4FieldImr4Shift))
}

// RegisterIsr1Type IRQ status resister 1
type RegisterIsr1Type uint32

func (r *RegisterIsr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIsr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIsr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIsr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIsr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIsr1FieldIsr1Shift = 0
	RegisterIsr1FieldIsr1Mask  = 0xffffffff
)

// GetIsr1 IRQ[31:0] status, read only
func (r *RegisterIsr1Type) GetIsr1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIsr1FieldIsr1Mask) >> RegisterIsr1FieldIsr1Shift)
}

// RegisterIsr2Type IRQ status resister 2
type RegisterIsr2Type uint32

func (r *RegisterIsr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIsr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIsr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIsr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIsr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIsr2FieldIsr2Shift = 0
	RegisterIsr2FieldIsr2Mask  = 0xffffffff
)

// GetIsr2 IRQ[63:32] status, read only
func (r *RegisterIsr2Type) GetIsr2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIsr2FieldIsr2Mask) >> RegisterIsr2FieldIsr2Shift)
}

// RegisterIsr3Type IRQ status resister 3
type RegisterIsr3Type uint32

func (r *RegisterIsr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIsr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIsr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIsr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIsr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIsr3FieldIsr3Shift = 0
	RegisterIsr3FieldIsr3Mask  = 0xffffffff
)

// GetIsr3 IRQ[95:64] status, read only
func (r *RegisterIsr3Type) GetIsr3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIsr3FieldIsr3Mask) >> RegisterIsr3FieldIsr3Shift)
}

// RegisterIsr4Type IRQ status resister 4
type RegisterIsr4Type uint32

func (r *RegisterIsr4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIsr4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIsr4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIsr4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIsr4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIsr4FieldIsr4Shift = 0
	RegisterIsr4FieldIsr4Mask  = 0xffffffff
)

// GetIsr4 IRQ[127:96] status, read only
func (r *RegisterIsr4Type) GetIsr4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIsr4FieldIsr4Mask) >> RegisterIsr4FieldIsr4Shift)
}

// RegisterImr5Type IRQ masking register 5
type RegisterImr5Type uint32

func (r *RegisterImr5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterImr5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterImr5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterImr5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterImr5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterImr5FieldImr5Shift = 0
	RegisterImr5FieldImr5Mask  = 0xffffffff
)

// GetImr5 IRQ[159:128] masking bits: 1-irq masked, 0-irq is not masked
func (r *RegisterImr5Type) GetImr5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterImr5FieldImr5Mask) >> RegisterImr5FieldImr5Shift)
}

// SetImr5 IRQ[159:128] masking bits: 1-irq masked, 0-irq is not masked
func (r *RegisterImr5Type) SetImr5(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterImr5FieldImr5Mask)|(uint32(value)<<RegisterImr5FieldImr5Shift))
}

// RegisterIsr5Type IRQ status resister 5
type RegisterIsr5Type uint32

func (r *RegisterIsr5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIsr5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIsr5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIsr5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIsr5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIsr5FieldIsr4Shift = 0
	RegisterIsr5FieldIsr4Mask  = 0xffffffff
)

// GetIsr4 IRQ[159:128] status, read only
func (r *RegisterIsr5Type) GetIsr4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIsr5FieldIsr4Mask) >> RegisterIsr5FieldIsr4Shift)
}
