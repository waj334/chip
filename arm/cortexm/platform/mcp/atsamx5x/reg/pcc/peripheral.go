//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package pcc

import (
	"unsafe"
	"volatile"
)

var (
	Pcc = (*_pcc)(unsafe.Pointer(uintptr(0x43002c00)))
)

type _pcc struct {
	Mr   RegisterMrType
	Ier  RegisterIerType
	Idr  RegisterIdrType
	Imr  RegisterImrType
	Isr  RegisterIsrType
	Rhr  RegisterRhrType
	_    [200]byte
	Wpmr RegisterWpmrType
	Wpsr RegisterWpsrType
}

// RegisterMrType Mode Register
type RegisterMrType uint32

func (r *RegisterMrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMrFieldPcenShift = 0
	RegisterMrFieldPcenMask  = 0x1
)

// GetPcen Parallel Capture Enable
func (r *RegisterMrType) GetPcen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMrFieldPcenMask) != 0
}

// SetPcen Parallel Capture Enable
func (r *RegisterMrType) SetPcen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMrFieldPcenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMrFieldPcenMask)
	}
}

const (
	RegisterMrFieldDsizeShift = 4
	RegisterMrFieldDsizeMask  = 0x30
)

// GetDsize Data size
func (r *RegisterMrType) GetDsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMrFieldDsizeMask) >> RegisterMrFieldDsizeShift)
}

// SetDsize Data size
func (r *RegisterMrType) SetDsize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMrFieldDsizeMask)|(uint32(value)<<RegisterMrFieldDsizeShift))
}

const (
	RegisterMrFieldScaleShift = 8
	RegisterMrFieldScaleMask  = 0x100
)

// GetScale Scale data
func (r *RegisterMrType) GetScale() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMrFieldScaleMask) != 0
}

// SetScale Scale data
func (r *RegisterMrType) SetScale(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMrFieldScaleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMrFieldScaleMask)
	}
}

const (
	RegisterMrFieldAlwysShift = 9
	RegisterMrFieldAlwysMask  = 0x200
)

// GetAlwys Always Sampling
func (r *RegisterMrType) GetAlwys() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMrFieldAlwysMask) != 0
}

// SetAlwys Always Sampling
func (r *RegisterMrType) SetAlwys(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMrFieldAlwysMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMrFieldAlwysMask)
	}
}

const (
	RegisterMrFieldHalfsShift = 10
	RegisterMrFieldHalfsMask  = 0x400
)

// GetHalfs Half Sampling
func (r *RegisterMrType) GetHalfs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMrFieldHalfsMask) != 0
}

// SetHalfs Half Sampling
func (r *RegisterMrType) SetHalfs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMrFieldHalfsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMrFieldHalfsMask)
	}
}

const (
	RegisterMrFieldFrstsShift = 11
	RegisterMrFieldFrstsMask  = 0x800
)

// GetFrsts First sample
func (r *RegisterMrType) GetFrsts() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMrFieldFrstsMask) != 0
}

// SetFrsts First sample
func (r *RegisterMrType) SetFrsts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMrFieldFrstsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMrFieldFrstsMask)
	}
}

const (
	RegisterMrFieldIsizeShift = 16
	RegisterMrFieldIsizeMask  = 0x70000
)

// GetIsize Input Data Size
func (r *RegisterMrType) GetIsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMrFieldIsizeMask) >> RegisterMrFieldIsizeShift)
}

// SetIsize Input Data Size
func (r *RegisterMrType) SetIsize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMrFieldIsizeMask)|(uint32(value)<<RegisterMrFieldIsizeShift))
}

const (
	RegisterMrFieldCidShift = 30
	RegisterMrFieldCidMask  = 0xc0000000
)

// GetCid Clear If Disabled
func (r *RegisterMrType) GetCid() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMrFieldCidMask) >> RegisterMrFieldCidShift)
}

// SetCid Clear If Disabled
func (r *RegisterMrType) SetCid(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMrFieldCidMask)|(uint32(value)<<RegisterMrFieldCidShift))
}

// RegisterIerType Interrupt Enable Register
type RegisterIerType uint32

func (r *RegisterIerType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIerType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIerType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIerType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIerType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIerFieldDrdyShift = 0
	RegisterIerFieldDrdyMask  = 0x1
)

// SetDrdy Data Ready Interrupt Enable
func (r *RegisterIerType) SetDrdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldDrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldDrdyMask)
	}
}

const (
	RegisterIerFieldOvreShift = 1
	RegisterIerFieldOvreMask  = 0x2
)

// SetOvre Overrun Error Interrupt Enable
func (r *RegisterIerType) SetOvre(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIerFieldOvreMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIerFieldOvreMask)
	}
}

// RegisterIdrType Interrupt Disable Register
type RegisterIdrType uint32

func (r *RegisterIdrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIdrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIdrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIdrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIdrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIdrFieldDrdyShift = 0
	RegisterIdrFieldDrdyMask  = 0x1
)

// SetDrdy Data Ready Interrupt Disable
func (r *RegisterIdrType) SetDrdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdrFieldDrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldDrdyMask)
	}
}

const (
	RegisterIdrFieldOvreShift = 1
	RegisterIdrFieldOvreMask  = 0x2
)

// SetOvre Overrun Error Interrupt Disable
func (r *RegisterIdrType) SetOvre(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIdrFieldOvreMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIdrFieldOvreMask)
	}
}

// RegisterImrType Interrupt Mask Register
type RegisterImrType uint32

func (r *RegisterImrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterImrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterImrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterImrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterImrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterImrFieldDrdyShift = 0
	RegisterImrFieldDrdyMask  = 0x1
)

// GetDrdy Data Ready Interrupt Mask
func (r *RegisterImrType) GetDrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldDrdyMask) != 0
}

const (
	RegisterImrFieldOvreShift = 1
	RegisterImrFieldOvreMask  = 0x2
)

// GetOvre Overrun Error Interrupt Mask
func (r *RegisterImrType) GetOvre() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImrFieldOvreMask) != 0
}

// RegisterIsrType Interrupt Status Register
type RegisterIsrType uint32

func (r *RegisterIsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIsrFieldDrdyShift = 0
	RegisterIsrFieldDrdyMask  = 0x1
)

// GetDrdy Data Ready Interrupt Status
func (r *RegisterIsrType) GetDrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldDrdyMask) != 0
}

const (
	RegisterIsrFieldOvreShift = 1
	RegisterIsrFieldOvreMask  = 0x2
)

// GetOvre Overrun Error Interrupt Status
func (r *RegisterIsrType) GetOvre() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIsrFieldOvreMask) != 0
}

// RegisterRhrType Reception Holding Register
type RegisterRhrType uint32

func (r *RegisterRhrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRhrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRhrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRhrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRhrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRhrFieldRdataShift = 0
	RegisterRhrFieldRdataMask  = 0xffffffff
)

// GetRdata Reception Data
func (r *RegisterRhrType) GetRdata() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRhrFieldRdataMask) >> RegisterRhrFieldRdataShift)
}

// RegisterWpmrType Write Protection Mode Register
type RegisterWpmrType uint32

func (r *RegisterWpmrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWpmrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWpmrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWpmrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWpmrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWpmrFieldWpenShift = 0
	RegisterWpmrFieldWpenMask  = 0x1
)

// GetWpen Write Protection Enable
func (r *RegisterWpmrType) GetWpen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWpmrFieldWpenMask) != 0
}

// SetWpen Write Protection Enable
func (r *RegisterWpmrType) SetWpen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWpmrFieldWpenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWpmrFieldWpenMask)
	}
}

const (
	RegisterWpmrFieldWpkeyShift = 8
	RegisterWpmrFieldWpkeyMask  = 0xffffff00
)

// GetWpkey Write Protection Key
func (r *RegisterWpmrType) GetWpkey() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWpmrFieldWpkeyMask) >> RegisterWpmrFieldWpkeyShift)
}

// SetWpkey Write Protection Key
func (r *RegisterWpmrType) SetWpkey(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWpmrFieldWpkeyMask)|(uint32(value)<<RegisterWpmrFieldWpkeyShift))
}

// RegisterWpsrType Write Protection Status Register
type RegisterWpsrType uint32

func (r *RegisterWpsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWpsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWpsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWpsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWpsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWpsrFieldWpvsShift = 0
	RegisterWpsrFieldWpvsMask  = 0x1
)

// GetWpvs Write Protection Violation Source
func (r *RegisterWpsrType) GetWpvs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWpsrFieldWpvsMask) != 0
}

const (
	RegisterWpsrFieldWpvsrcShift = 8
	RegisterWpsrFieldWpvsrcMask  = 0xffff00
)

// GetWpvsrc Write Protection Violation Status
func (r *RegisterWpsrType) GetWpvsrc() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterWpsrFieldWpvsrcMask) >> RegisterWpsrFieldWpvsrcShift)
}
