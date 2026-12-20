//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package oscctrl

import (
	"runtime"
	"unsafe"
	"volatile"
)

var (
	Oscctrl = (*_oscctrl)(unsafe.Pointer(uintptr(0x40001000)))
)

type _oscctrl struct {
	Evctrl    RegisterEvctrlType
	_         [3]byte
	Intenclr  RegisterIntenclrType
	Intenset  RegisterIntensetType
	Intflag   RegisterIntflagType
	Status    RegisterStatusType
	Xoscctrl  [2]RegisterXoscctrlType
	Dfllctrla RegisterDfllctrlaType
	_         [3]byte
	Dfllctrlb RegisterDfllctrlbType
	_         [3]byte
	Dfllval   RegisterDfllvalType
	Dfllmul   RegisterDfllmulType
	Dfllsync  RegisterDfllsyncType
	_         [3]byte
	Dpll      [2]_subDpll
}

type _subDpll struct {
	Dpllctrla    RegisterDpllctrlaType
	_            [3]byte
	Dpllratio    RegisterDpllratioType
	Dpllctrlb    RegisterDpllctrlbType
	Dpllsyncbusy RegisterDpllsyncbusyType
	Dpllstatus   RegisterDpllstatusType
}

// RegisterEvctrlType Event Control
type RegisterEvctrlType uint8

func (r *RegisterEvctrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterEvctrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterEvctrlType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterEvctrlType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterEvctrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterEvctrlFieldCfdeo0Shift = 0
	RegisterEvctrlFieldCfdeo0Mask  = 0x1
)

// GetCfdeo0 Clock 0 Failure Detector Event Output Enable
func (r *RegisterEvctrlType) GetCfdeo0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEvctrlFieldCfdeo0Mask) != 0
}

// SetCfdeo0 Clock 0 Failure Detector Event Output Enable
func (r *RegisterEvctrlType) SetCfdeo0(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterEvctrlFieldCfdeo0Mask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterEvctrlFieldCfdeo0Mask)
	}
}

const (
	RegisterEvctrlFieldCfdeo1Shift = 1
	RegisterEvctrlFieldCfdeo1Mask  = 0x2
)

// GetCfdeo1 Clock 1 Failure Detector Event Output Enable
func (r *RegisterEvctrlType) GetCfdeo1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterEvctrlFieldCfdeo1Mask) != 0
}

// SetCfdeo1 Clock 1 Failure Detector Event Output Enable
func (r *RegisterEvctrlType) SetCfdeo1(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterEvctrlFieldCfdeo1Mask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterEvctrlFieldCfdeo1Mask)
	}
}

// RegisterIntenclrType Interrupt Enable Clear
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

const (
	RegisterIntenclrFieldXoscrdy0Shift = 0
	RegisterIntenclrFieldXoscrdy0Mask  = 0x1
)

// GetXoscrdy0 XOSC 0 Ready Interrupt Enable
func (r *RegisterIntenclrType) GetXoscrdy0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldXoscrdy0Mask) != 0
}

// ClearXoscrdy0 XOSC 0 Ready Interrupt Enable
//
// ClearXoscrdy0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearXoscrdy0() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldXoscrdy0Mask)
}

const (
	RegisterIntenclrFieldXoscrdy1Shift = 1
	RegisterIntenclrFieldXoscrdy1Mask  = 0x2
)

// GetXoscrdy1 XOSC 1 Ready Interrupt Enable
func (r *RegisterIntenclrType) GetXoscrdy1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldXoscrdy1Mask) != 0
}

// ClearXoscrdy1 XOSC 1 Ready Interrupt Enable
//
// ClearXoscrdy1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearXoscrdy1() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldXoscrdy1Mask)
}

const (
	RegisterIntenclrFieldXoscfail0Shift = 2
	RegisterIntenclrFieldXoscfail0Mask  = 0x4
)

// GetXoscfail0 XOSC 0 Clock Failure Detector Interrupt Enable
func (r *RegisterIntenclrType) GetXoscfail0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldXoscfail0Mask) != 0
}

// ClearXoscfail0 XOSC 0 Clock Failure Detector Interrupt Enable
//
// ClearXoscfail0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearXoscfail0() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldXoscfail0Mask)
}

const (
	RegisterIntenclrFieldXoscfail1Shift = 3
	RegisterIntenclrFieldXoscfail1Mask  = 0x8
)

// GetXoscfail1 XOSC 1 Clock Failure Detector Interrupt Enable
func (r *RegisterIntenclrType) GetXoscfail1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldXoscfail1Mask) != 0
}

// ClearXoscfail1 XOSC 1 Clock Failure Detector Interrupt Enable
//
// ClearXoscfail1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearXoscfail1() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldXoscfail1Mask)
}

const (
	RegisterIntenclrFieldDfllrdyShift = 8
	RegisterIntenclrFieldDfllrdyMask  = 0x100
)

// GetDfllrdy DFLL Ready Interrupt Enable
func (r *RegisterIntenclrType) GetDfllrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldDfllrdyMask) != 0
}

// ClearDfllrdy DFLL Ready Interrupt Enable
//
// ClearDfllrdy clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearDfllrdy() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldDfllrdyMask)
}

const (
	RegisterIntenclrFieldDflloobShift = 9
	RegisterIntenclrFieldDflloobMask  = 0x200
)

// GetDflloob DFLL Out Of Bounds Interrupt Enable
func (r *RegisterIntenclrType) GetDflloob() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldDflloobMask) != 0
}

// ClearDflloob DFLL Out Of Bounds Interrupt Enable
//
// ClearDflloob clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearDflloob() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldDflloobMask)
}

const (
	RegisterIntenclrFieldDflllckfShift = 10
	RegisterIntenclrFieldDflllckfMask  = 0x400
)

// GetDflllckf DFLL Lock Fine Interrupt Enable
func (r *RegisterIntenclrType) GetDflllckf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldDflllckfMask) != 0
}

// ClearDflllckf DFLL Lock Fine Interrupt Enable
//
// ClearDflllckf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearDflllckf() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldDflllckfMask)
}

const (
	RegisterIntenclrFieldDflllckcShift = 11
	RegisterIntenclrFieldDflllckcMask  = 0x800
)

// GetDflllckc DFLL Lock Coarse Interrupt Enable
func (r *RegisterIntenclrType) GetDflllckc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldDflllckcMask) != 0
}

// ClearDflllckc DFLL Lock Coarse Interrupt Enable
//
// ClearDflllckc clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearDflllckc() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldDflllckcMask)
}

const (
	RegisterIntenclrFieldDfllrcsShift = 12
	RegisterIntenclrFieldDfllrcsMask  = 0x1000
)

// GetDfllrcs DFLL Reference Clock Stopped Interrupt Enable
func (r *RegisterIntenclrType) GetDfllrcs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldDfllrcsMask) != 0
}

// ClearDfllrcs DFLL Reference Clock Stopped Interrupt Enable
//
// ClearDfllrcs clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearDfllrcs() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldDfllrcsMask)
}

const (
	RegisterIntenclrFieldDpll0lckrShift = 16
	RegisterIntenclrFieldDpll0lckrMask  = 0x10000
)

// GetDpll0lckr DPLL0 Lock Rise Interrupt Enable
func (r *RegisterIntenclrType) GetDpll0lckr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldDpll0lckrMask) != 0
}

// ClearDpll0lckr DPLL0 Lock Rise Interrupt Enable
//
// ClearDpll0lckr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearDpll0lckr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldDpll0lckrMask)
}

const (
	RegisterIntenclrFieldDpll0lckfShift = 17
	RegisterIntenclrFieldDpll0lckfMask  = 0x20000
)

// GetDpll0lckf DPLL0 Lock Fall Interrupt Enable
func (r *RegisterIntenclrType) GetDpll0lckf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldDpll0lckfMask) != 0
}

// ClearDpll0lckf DPLL0 Lock Fall Interrupt Enable
//
// ClearDpll0lckf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearDpll0lckf() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldDpll0lckfMask)
}

const (
	RegisterIntenclrFieldDpll0ltoShift = 18
	RegisterIntenclrFieldDpll0ltoMask  = 0x40000
)

// GetDpll0lto DPLL0 Lock Timeout Interrupt Enable
func (r *RegisterIntenclrType) GetDpll0lto() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldDpll0ltoMask) != 0
}

// ClearDpll0lto DPLL0 Lock Timeout Interrupt Enable
//
// ClearDpll0lto clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearDpll0lto() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldDpll0ltoMask)
}

const (
	RegisterIntenclrFieldDpll0ldrtoShift = 19
	RegisterIntenclrFieldDpll0ldrtoMask  = 0x80000
)

// GetDpll0ldrto DPLL0 Loop Divider Ratio Update Complete Interrupt Enable
func (r *RegisterIntenclrType) GetDpll0ldrto() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldDpll0ldrtoMask) != 0
}

// ClearDpll0ldrto DPLL0 Loop Divider Ratio Update Complete Interrupt Enable
//
// ClearDpll0ldrto clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearDpll0ldrto() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldDpll0ldrtoMask)
}

const (
	RegisterIntenclrFieldDpll1lckrShift = 24
	RegisterIntenclrFieldDpll1lckrMask  = 0x1000000
)

// GetDpll1lckr DPLL1 Lock Rise Interrupt Enable
func (r *RegisterIntenclrType) GetDpll1lckr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldDpll1lckrMask) != 0
}

// ClearDpll1lckr DPLL1 Lock Rise Interrupt Enable
//
// ClearDpll1lckr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearDpll1lckr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldDpll1lckrMask)
}

const (
	RegisterIntenclrFieldDpll1lckfShift = 25
	RegisterIntenclrFieldDpll1lckfMask  = 0x2000000
)

// GetDpll1lckf DPLL1 Lock Fall Interrupt Enable
func (r *RegisterIntenclrType) GetDpll1lckf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldDpll1lckfMask) != 0
}

// ClearDpll1lckf DPLL1 Lock Fall Interrupt Enable
//
// ClearDpll1lckf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearDpll1lckf() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldDpll1lckfMask)
}

const (
	RegisterIntenclrFieldDpll1ltoShift = 26
	RegisterIntenclrFieldDpll1ltoMask  = 0x4000000
)

// GetDpll1lto DPLL1 Lock Timeout Interrupt Enable
func (r *RegisterIntenclrType) GetDpll1lto() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldDpll1ltoMask) != 0
}

// ClearDpll1lto DPLL1 Lock Timeout Interrupt Enable
//
// ClearDpll1lto clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearDpll1lto() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldDpll1ltoMask)
}

const (
	RegisterIntenclrFieldDpll1ldrtoShift = 27
	RegisterIntenclrFieldDpll1ldrtoMask  = 0x8000000
)

// GetDpll1ldrto DPLL1 Loop Divider Ratio Update Complete Interrupt Enable
func (r *RegisterIntenclrType) GetDpll1ldrto() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenclrFieldDpll1ldrtoMask) != 0
}

// ClearDpll1ldrto DPLL1 Loop Divider Ratio Update Complete Interrupt Enable
//
// ClearDpll1ldrto clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearDpll1ldrto() {
	volatile.StoreUint32((*uint32)(r), RegisterIntenclrFieldDpll1ldrtoMask)
}

// RegisterIntensetType Interrupt Enable Set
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

const (
	RegisterIntensetFieldXoscrdy0Shift = 0
	RegisterIntensetFieldXoscrdy0Mask  = 0x1
)

// GetXoscrdy0 XOSC 0 Ready Interrupt Enable
func (r *RegisterIntensetType) GetXoscrdy0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldXoscrdy0Mask) != 0
}

// SetXoscrdy0 XOSC 0 Ready Interrupt Enable
//
// SetXoscrdy0 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetXoscrdy0() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldXoscrdy0Mask)
}

const (
	RegisterIntensetFieldXoscrdy1Shift = 1
	RegisterIntensetFieldXoscrdy1Mask  = 0x2
)

// GetXoscrdy1 XOSC 1 Ready Interrupt Enable
func (r *RegisterIntensetType) GetXoscrdy1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldXoscrdy1Mask) != 0
}

// SetXoscrdy1 XOSC 1 Ready Interrupt Enable
//
// SetXoscrdy1 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetXoscrdy1() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldXoscrdy1Mask)
}

const (
	RegisterIntensetFieldXoscfail0Shift = 2
	RegisterIntensetFieldXoscfail0Mask  = 0x4
)

// GetXoscfail0 XOSC 0 Clock Failure Detector Interrupt Enable
func (r *RegisterIntensetType) GetXoscfail0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldXoscfail0Mask) != 0
}

// SetXoscfail0 XOSC 0 Clock Failure Detector Interrupt Enable
//
// SetXoscfail0 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetXoscfail0() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldXoscfail0Mask)
}

const (
	RegisterIntensetFieldXoscfail1Shift = 3
	RegisterIntensetFieldXoscfail1Mask  = 0x8
)

// GetXoscfail1 XOSC 1 Clock Failure Detector Interrupt Enable
func (r *RegisterIntensetType) GetXoscfail1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldXoscfail1Mask) != 0
}

// SetXoscfail1 XOSC 1 Clock Failure Detector Interrupt Enable
//
// SetXoscfail1 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetXoscfail1() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldXoscfail1Mask)
}

const (
	RegisterIntensetFieldDfllrdyShift = 8
	RegisterIntensetFieldDfllrdyMask  = 0x100
)

// GetDfllrdy DFLL Ready Interrupt Enable
func (r *RegisterIntensetType) GetDfllrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldDfllrdyMask) != 0
}

// SetDfllrdy DFLL Ready Interrupt Enable
//
// SetDfllrdy sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetDfllrdy() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldDfllrdyMask)
}

const (
	RegisterIntensetFieldDflloobShift = 9
	RegisterIntensetFieldDflloobMask  = 0x200
)

// GetDflloob DFLL Out Of Bounds Interrupt Enable
func (r *RegisterIntensetType) GetDflloob() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldDflloobMask) != 0
}

// SetDflloob DFLL Out Of Bounds Interrupt Enable
//
// SetDflloob sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetDflloob() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldDflloobMask)
}

const (
	RegisterIntensetFieldDflllckfShift = 10
	RegisterIntensetFieldDflllckfMask  = 0x400
)

// GetDflllckf DFLL Lock Fine Interrupt Enable
func (r *RegisterIntensetType) GetDflllckf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldDflllckfMask) != 0
}

// SetDflllckf DFLL Lock Fine Interrupt Enable
//
// SetDflllckf sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetDflllckf() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldDflllckfMask)
}

const (
	RegisterIntensetFieldDflllckcShift = 11
	RegisterIntensetFieldDflllckcMask  = 0x800
)

// GetDflllckc DFLL Lock Coarse Interrupt Enable
func (r *RegisterIntensetType) GetDflllckc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldDflllckcMask) != 0
}

// SetDflllckc DFLL Lock Coarse Interrupt Enable
//
// SetDflllckc sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetDflllckc() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldDflllckcMask)
}

const (
	RegisterIntensetFieldDfllrcsShift = 12
	RegisterIntensetFieldDfllrcsMask  = 0x1000
)

// GetDfllrcs DFLL Reference Clock Stopped Interrupt Enable
func (r *RegisterIntensetType) GetDfllrcs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldDfllrcsMask) != 0
}

// SetDfllrcs DFLL Reference Clock Stopped Interrupt Enable
//
// SetDfllrcs sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetDfllrcs() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldDfllrcsMask)
}

const (
	RegisterIntensetFieldDpll0lckrShift = 16
	RegisterIntensetFieldDpll0lckrMask  = 0x10000
)

// GetDpll0lckr DPLL0 Lock Rise Interrupt Enable
func (r *RegisterIntensetType) GetDpll0lckr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldDpll0lckrMask) != 0
}

// SetDpll0lckr DPLL0 Lock Rise Interrupt Enable
//
// SetDpll0lckr sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetDpll0lckr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldDpll0lckrMask)
}

const (
	RegisterIntensetFieldDpll0lckfShift = 17
	RegisterIntensetFieldDpll0lckfMask  = 0x20000
)

// GetDpll0lckf DPLL0 Lock Fall Interrupt Enable
func (r *RegisterIntensetType) GetDpll0lckf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldDpll0lckfMask) != 0
}

// SetDpll0lckf DPLL0 Lock Fall Interrupt Enable
//
// SetDpll0lckf sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetDpll0lckf() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldDpll0lckfMask)
}

const (
	RegisterIntensetFieldDpll0ltoShift = 18
	RegisterIntensetFieldDpll0ltoMask  = 0x40000
)

// GetDpll0lto DPLL0 Lock Timeout Interrupt Enable
func (r *RegisterIntensetType) GetDpll0lto() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldDpll0ltoMask) != 0
}

// SetDpll0lto DPLL0 Lock Timeout Interrupt Enable
//
// SetDpll0lto sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetDpll0lto() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldDpll0ltoMask)
}

const (
	RegisterIntensetFieldDpll0ldrtoShift = 19
	RegisterIntensetFieldDpll0ldrtoMask  = 0x80000
)

// GetDpll0ldrto DPLL0 Loop Divider Ratio Update Complete Interrupt Enable
func (r *RegisterIntensetType) GetDpll0ldrto() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldDpll0ldrtoMask) != 0
}

// SetDpll0ldrto DPLL0 Loop Divider Ratio Update Complete Interrupt Enable
//
// SetDpll0ldrto sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetDpll0ldrto() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldDpll0ldrtoMask)
}

const (
	RegisterIntensetFieldDpll1lckrShift = 24
	RegisterIntensetFieldDpll1lckrMask  = 0x1000000
)

// GetDpll1lckr DPLL1 Lock Rise Interrupt Enable
func (r *RegisterIntensetType) GetDpll1lckr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldDpll1lckrMask) != 0
}

// SetDpll1lckr DPLL1 Lock Rise Interrupt Enable
//
// SetDpll1lckr sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetDpll1lckr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldDpll1lckrMask)
}

const (
	RegisterIntensetFieldDpll1lckfShift = 25
	RegisterIntensetFieldDpll1lckfMask  = 0x2000000
)

// GetDpll1lckf DPLL1 Lock Fall Interrupt Enable
func (r *RegisterIntensetType) GetDpll1lckf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldDpll1lckfMask) != 0
}

// SetDpll1lckf DPLL1 Lock Fall Interrupt Enable
//
// SetDpll1lckf sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetDpll1lckf() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldDpll1lckfMask)
}

const (
	RegisterIntensetFieldDpll1ltoShift = 26
	RegisterIntensetFieldDpll1ltoMask  = 0x4000000
)

// GetDpll1lto DPLL1 Lock Timeout Interrupt Enable
func (r *RegisterIntensetType) GetDpll1lto() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldDpll1ltoMask) != 0
}

// SetDpll1lto DPLL1 Lock Timeout Interrupt Enable
//
// SetDpll1lto sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetDpll1lto() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldDpll1ltoMask)
}

const (
	RegisterIntensetFieldDpll1ldrtoShift = 27
	RegisterIntensetFieldDpll1ldrtoMask  = 0x8000000
)

// GetDpll1ldrto DPLL1 Loop Divider Ratio Update Complete Interrupt Enable
func (r *RegisterIntensetType) GetDpll1ldrto() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntensetFieldDpll1ldrtoMask) != 0
}

// SetDpll1ldrto DPLL1 Loop Divider Ratio Update Complete Interrupt Enable
//
// SetDpll1ldrto sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetDpll1ldrto() {
	volatile.StoreUint32((*uint32)(r), RegisterIntensetFieldDpll1ldrtoMask)
}

// RegisterIntflagType Interrupt Flag Status and Clear
type RegisterIntflagType uint32

func (r *RegisterIntflagType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntflagType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntflagType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntflagType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntflagType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntflagFieldXoscrdy0Shift = 0
	RegisterIntflagFieldXoscrdy0Mask  = 0x1
)

// GetXoscrdy0 XOSC 0 Ready
func (r *RegisterIntflagType) GetXoscrdy0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldXoscrdy0Mask) != 0
}

// ClearXoscrdy0 XOSC 0 Ready
//
// ClearXoscrdy0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearXoscrdy0() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldXoscrdy0Mask)
}

const (
	RegisterIntflagFieldXoscrdy1Shift = 1
	RegisterIntflagFieldXoscrdy1Mask  = 0x2
)

// GetXoscrdy1 XOSC 1 Ready
func (r *RegisterIntflagType) GetXoscrdy1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldXoscrdy1Mask) != 0
}

// ClearXoscrdy1 XOSC 1 Ready
//
// ClearXoscrdy1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearXoscrdy1() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldXoscrdy1Mask)
}

const (
	RegisterIntflagFieldXoscfail0Shift = 2
	RegisterIntflagFieldXoscfail0Mask  = 0x4
)

// GetXoscfail0 XOSC 0 Clock Failure Detector
func (r *RegisterIntflagType) GetXoscfail0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldXoscfail0Mask) != 0
}

// ClearXoscfail0 XOSC 0 Clock Failure Detector
//
// ClearXoscfail0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearXoscfail0() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldXoscfail0Mask)
}

const (
	RegisterIntflagFieldXoscfail1Shift = 3
	RegisterIntflagFieldXoscfail1Mask  = 0x8
)

// GetXoscfail1 XOSC 1 Clock Failure Detector
func (r *RegisterIntflagType) GetXoscfail1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldXoscfail1Mask) != 0
}

// ClearXoscfail1 XOSC 1 Clock Failure Detector
//
// ClearXoscfail1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearXoscfail1() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldXoscfail1Mask)
}

const (
	RegisterIntflagFieldDfllrdyShift = 8
	RegisterIntflagFieldDfllrdyMask  = 0x100
)

// GetDfllrdy DFLL Ready
func (r *RegisterIntflagType) GetDfllrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldDfllrdyMask) != 0
}

// ClearDfllrdy DFLL Ready
//
// ClearDfllrdy clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearDfllrdy() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldDfllrdyMask)
}

const (
	RegisterIntflagFieldDflloobShift = 9
	RegisterIntflagFieldDflloobMask  = 0x200
)

// GetDflloob DFLL Out Of Bounds
func (r *RegisterIntflagType) GetDflloob() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldDflloobMask) != 0
}

// ClearDflloob DFLL Out Of Bounds
//
// ClearDflloob clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearDflloob() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldDflloobMask)
}

const (
	RegisterIntflagFieldDflllckfShift = 10
	RegisterIntflagFieldDflllckfMask  = 0x400
)

// GetDflllckf DFLL Lock Fine
func (r *RegisterIntflagType) GetDflllckf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldDflllckfMask) != 0
}

// ClearDflllckf DFLL Lock Fine
//
// ClearDflllckf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearDflllckf() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldDflllckfMask)
}

const (
	RegisterIntflagFieldDflllckcShift = 11
	RegisterIntflagFieldDflllckcMask  = 0x800
)

// GetDflllckc DFLL Lock Coarse
func (r *RegisterIntflagType) GetDflllckc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldDflllckcMask) != 0
}

// ClearDflllckc DFLL Lock Coarse
//
// ClearDflllckc clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearDflllckc() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldDflllckcMask)
}

const (
	RegisterIntflagFieldDfllrcsShift = 12
	RegisterIntflagFieldDfllrcsMask  = 0x1000
)

// GetDfllrcs DFLL Reference Clock Stopped
func (r *RegisterIntflagType) GetDfllrcs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldDfllrcsMask) != 0
}

// ClearDfllrcs DFLL Reference Clock Stopped
//
// ClearDfllrcs clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearDfllrcs() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldDfllrcsMask)
}

const (
	RegisterIntflagFieldDpll0lckrShift = 16
	RegisterIntflagFieldDpll0lckrMask  = 0x10000
)

// GetDpll0lckr DPLL0 Lock Rise
func (r *RegisterIntflagType) GetDpll0lckr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldDpll0lckrMask) != 0
}

// ClearDpll0lckr DPLL0 Lock Rise
//
// ClearDpll0lckr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearDpll0lckr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldDpll0lckrMask)
}

const (
	RegisterIntflagFieldDpll0lckfShift = 17
	RegisterIntflagFieldDpll0lckfMask  = 0x20000
)

// GetDpll0lckf DPLL0 Lock Fall
func (r *RegisterIntflagType) GetDpll0lckf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldDpll0lckfMask) != 0
}

// ClearDpll0lckf DPLL0 Lock Fall
//
// ClearDpll0lckf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearDpll0lckf() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldDpll0lckfMask)
}

const (
	RegisterIntflagFieldDpll0ltoShift = 18
	RegisterIntflagFieldDpll0ltoMask  = 0x40000
)

// GetDpll0lto DPLL0 Lock Timeout
func (r *RegisterIntflagType) GetDpll0lto() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldDpll0ltoMask) != 0
}

// ClearDpll0lto DPLL0 Lock Timeout
//
// ClearDpll0lto clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearDpll0lto() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldDpll0ltoMask)
}

const (
	RegisterIntflagFieldDpll0ldrtoShift = 19
	RegisterIntflagFieldDpll0ldrtoMask  = 0x80000
)

// GetDpll0ldrto DPLL0 Loop Divider Ratio Update Complete
func (r *RegisterIntflagType) GetDpll0ldrto() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldDpll0ldrtoMask) != 0
}

// ClearDpll0ldrto DPLL0 Loop Divider Ratio Update Complete
//
// ClearDpll0ldrto clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearDpll0ldrto() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldDpll0ldrtoMask)
}

const (
	RegisterIntflagFieldDpll1lckrShift = 24
	RegisterIntflagFieldDpll1lckrMask  = 0x1000000
)

// GetDpll1lckr DPLL1 Lock Rise
func (r *RegisterIntflagType) GetDpll1lckr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldDpll1lckrMask) != 0
}

// ClearDpll1lckr DPLL1 Lock Rise
//
// ClearDpll1lckr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearDpll1lckr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldDpll1lckrMask)
}

const (
	RegisterIntflagFieldDpll1lckfShift = 25
	RegisterIntflagFieldDpll1lckfMask  = 0x2000000
)

// GetDpll1lckf DPLL1 Lock Fall
func (r *RegisterIntflagType) GetDpll1lckf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldDpll1lckfMask) != 0
}

// ClearDpll1lckf DPLL1 Lock Fall
//
// ClearDpll1lckf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearDpll1lckf() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldDpll1lckfMask)
}

const (
	RegisterIntflagFieldDpll1ltoShift = 26
	RegisterIntflagFieldDpll1ltoMask  = 0x4000000
)

// GetDpll1lto DPLL1 Lock Timeout
func (r *RegisterIntflagType) GetDpll1lto() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldDpll1ltoMask) != 0
}

// ClearDpll1lto DPLL1 Lock Timeout
//
// ClearDpll1lto clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearDpll1lto() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldDpll1ltoMask)
}

const (
	RegisterIntflagFieldDpll1ldrtoShift = 27
	RegisterIntflagFieldDpll1ldrtoMask  = 0x8000000
)

// GetDpll1ldrto DPLL1 Loop Divider Ratio Update Complete
func (r *RegisterIntflagType) GetDpll1ldrto() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntflagFieldDpll1ldrtoMask) != 0
}

// ClearDpll1ldrto DPLL1 Loop Divider Ratio Update Complete
//
// ClearDpll1ldrto clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearDpll1ldrto() {
	volatile.StoreUint32((*uint32)(r), RegisterIntflagFieldDpll1ldrtoMask)
}

// RegisterStatusType Status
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
	RegisterStatusFieldXoscrdy0Shift = 0
	RegisterStatusFieldXoscrdy0Mask  = 0x1
)

// GetXoscrdy0 XOSC 0 Ready
func (r *RegisterStatusType) GetXoscrdy0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldXoscrdy0Mask) != 0
}

const (
	RegisterStatusFieldXoscrdy1Shift = 1
	RegisterStatusFieldXoscrdy1Mask  = 0x2
)

// GetXoscrdy1 XOSC 1 Ready
func (r *RegisterStatusType) GetXoscrdy1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldXoscrdy1Mask) != 0
}

const (
	RegisterStatusFieldXoscfail0Shift = 2
	RegisterStatusFieldXoscfail0Mask  = 0x4
)

// GetXoscfail0 XOSC 0 Clock Failure Detector
func (r *RegisterStatusType) GetXoscfail0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldXoscfail0Mask) != 0
}

const (
	RegisterStatusFieldXoscfail1Shift = 3
	RegisterStatusFieldXoscfail1Mask  = 0x8
)

// GetXoscfail1 XOSC 1 Clock Failure Detector
func (r *RegisterStatusType) GetXoscfail1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldXoscfail1Mask) != 0
}

const (
	RegisterStatusFieldXosccksw0Shift = 4
	RegisterStatusFieldXosccksw0Mask  = 0x10
)

// GetXosccksw0 XOSC 0 Clock Switch
func (r *RegisterStatusType) GetXosccksw0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldXosccksw0Mask) != 0
}

const (
	RegisterStatusFieldXosccksw1Shift = 5
	RegisterStatusFieldXosccksw1Mask  = 0x20
)

// GetXosccksw1 XOSC 1 Clock Switch
func (r *RegisterStatusType) GetXosccksw1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldXosccksw1Mask) != 0
}

const (
	RegisterStatusFieldDfllrdyShift = 8
	RegisterStatusFieldDfllrdyMask  = 0x100
)

// GetDfllrdy DFLL Ready
func (r *RegisterStatusType) GetDfllrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldDfllrdyMask) != 0
}

const (
	RegisterStatusFieldDflloobShift = 9
	RegisterStatusFieldDflloobMask  = 0x200
)

// GetDflloob DFLL Out Of Bounds
func (r *RegisterStatusType) GetDflloob() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldDflloobMask) != 0
}

const (
	RegisterStatusFieldDflllckfShift = 10
	RegisterStatusFieldDflllckfMask  = 0x400
)

// GetDflllckf DFLL Lock Fine
func (r *RegisterStatusType) GetDflllckf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldDflllckfMask) != 0
}

const (
	RegisterStatusFieldDflllckcShift = 11
	RegisterStatusFieldDflllckcMask  = 0x800
)

// GetDflllckc DFLL Lock Coarse
func (r *RegisterStatusType) GetDflllckc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldDflllckcMask) != 0
}

const (
	RegisterStatusFieldDfllrcsShift = 12
	RegisterStatusFieldDfllrcsMask  = 0x1000
)

// GetDfllrcs DFLL Reference Clock Stopped
func (r *RegisterStatusType) GetDfllrcs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldDfllrcsMask) != 0
}

const (
	RegisterStatusFieldDpll0lckrShift = 16
	RegisterStatusFieldDpll0lckrMask  = 0x10000
)

// GetDpll0lckr DPLL0 Lock Rise
func (r *RegisterStatusType) GetDpll0lckr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldDpll0lckrMask) != 0
}

const (
	RegisterStatusFieldDpll0lckfShift = 17
	RegisterStatusFieldDpll0lckfMask  = 0x20000
)

// GetDpll0lckf DPLL0 Lock Fall
func (r *RegisterStatusType) GetDpll0lckf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldDpll0lckfMask) != 0
}

const (
	RegisterStatusFieldDpll0toShift = 18
	RegisterStatusFieldDpll0toMask  = 0x40000
)

// GetDpll0to DPLL0 Timeout
func (r *RegisterStatusType) GetDpll0to() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldDpll0toMask) != 0
}

const (
	RegisterStatusFieldDpll0ldrtoShift = 19
	RegisterStatusFieldDpll0ldrtoMask  = 0x80000
)

// GetDpll0ldrto DPLL0 Loop Divider Ratio Update Complete
func (r *RegisterStatusType) GetDpll0ldrto() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldDpll0ldrtoMask) != 0
}

const (
	RegisterStatusFieldDpll1lckrShift = 24
	RegisterStatusFieldDpll1lckrMask  = 0x1000000
)

// GetDpll1lckr DPLL1 Lock Rise
func (r *RegisterStatusType) GetDpll1lckr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldDpll1lckrMask) != 0
}

const (
	RegisterStatusFieldDpll1lckfShift = 25
	RegisterStatusFieldDpll1lckfMask  = 0x2000000
)

// GetDpll1lckf DPLL1 Lock Fall
func (r *RegisterStatusType) GetDpll1lckf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldDpll1lckfMask) != 0
}

const (
	RegisterStatusFieldDpll1toShift = 26
	RegisterStatusFieldDpll1toMask  = 0x4000000
)

// GetDpll1to DPLL1 Timeout
func (r *RegisterStatusType) GetDpll1to() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldDpll1toMask) != 0
}

const (
	RegisterStatusFieldDpll1ldrtoShift = 27
	RegisterStatusFieldDpll1ldrtoMask  = 0x8000000
)

// GetDpll1ldrto DPLL1 Loop Divider Ratio Update Complete
func (r *RegisterStatusType) GetDpll1ldrto() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldDpll1ldrtoMask) != 0
}

// RegisterXoscctrlType External Multipurpose Crystal Oscillator Control
type RegisterXoscctrlType uint32

func (r *RegisterXoscctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterXoscctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterXoscctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterXoscctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterXoscctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterXoscctrlFieldEnableShift = 1
	RegisterXoscctrlFieldEnableMask  = 0x2
)

// GetEnable Oscillator Enable
func (r *RegisterXoscctrlType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXoscctrlFieldEnableMask) != 0
}

// SetEnable Oscillator Enable
func (r *RegisterXoscctrlType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXoscctrlFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXoscctrlFieldEnableMask)
	}
}

const (
	RegisterXoscctrlFieldXtalenShift = 2
	RegisterXoscctrlFieldXtalenMask  = 0x4
)

// GetXtalen Crystal Oscillator Enable
func (r *RegisterXoscctrlType) GetXtalen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXoscctrlFieldXtalenMask) != 0
}

// SetXtalen Crystal Oscillator Enable
func (r *RegisterXoscctrlType) SetXtalen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXoscctrlFieldXtalenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXoscctrlFieldXtalenMask)
	}
}

const (
	RegisterXoscctrlFieldRunstdbyShift = 6
	RegisterXoscctrlFieldRunstdbyMask  = 0x40
)

// GetRunstdby Run in Standby
func (r *RegisterXoscctrlType) GetRunstdby() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXoscctrlFieldRunstdbyMask) != 0
}

// SetRunstdby Run in Standby
func (r *RegisterXoscctrlType) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXoscctrlFieldRunstdbyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXoscctrlFieldRunstdbyMask)
	}
}

const (
	RegisterXoscctrlFieldOndemandShift = 7
	RegisterXoscctrlFieldOndemandMask  = 0x80
)

// GetOndemand On Demand Control
func (r *RegisterXoscctrlType) GetOndemand() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXoscctrlFieldOndemandMask) != 0
}

// SetOndemand On Demand Control
func (r *RegisterXoscctrlType) SetOndemand(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXoscctrlFieldOndemandMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXoscctrlFieldOndemandMask)
	}
}

const (
	RegisterXoscctrlFieldLowbufgainShift = 8
	RegisterXoscctrlFieldLowbufgainMask  = 0x100
)

// GetLowbufgain Low Buffer Gain Enable
func (r *RegisterXoscctrlType) GetLowbufgain() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXoscctrlFieldLowbufgainMask) != 0
}

// SetLowbufgain Low Buffer Gain Enable
func (r *RegisterXoscctrlType) SetLowbufgain(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXoscctrlFieldLowbufgainMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXoscctrlFieldLowbufgainMask)
	}
}

const (
	RegisterXoscctrlFieldIptatShift = 9
	RegisterXoscctrlFieldIptatMask  = 0x600
)

// GetIptat Oscillator Current Reference
func (r *RegisterXoscctrlType) GetIptat() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterXoscctrlFieldIptatMask) >> RegisterXoscctrlFieldIptatShift)
}

// SetIptat Oscillator Current Reference
func (r *RegisterXoscctrlType) SetIptat(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXoscctrlFieldIptatMask)|(uint32(value)<<RegisterXoscctrlFieldIptatShift))
}

const (
	RegisterXoscctrlFieldImultShift = 11
	RegisterXoscctrlFieldImultMask  = 0x7800
)

// GetImult Oscillator Current Multiplier
func (r *RegisterXoscctrlType) GetImult() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterXoscctrlFieldImultMask) >> RegisterXoscctrlFieldImultShift)
}

// SetImult Oscillator Current Multiplier
func (r *RegisterXoscctrlType) SetImult(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXoscctrlFieldImultMask)|(uint32(value)<<RegisterXoscctrlFieldImultShift))
}

const (
	RegisterXoscctrlFieldEnalcShift = 15
	RegisterXoscctrlFieldEnalcMask  = 0x8000
)

// GetEnalc Automatic Loop Control Enable
func (r *RegisterXoscctrlType) GetEnalc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXoscctrlFieldEnalcMask) != 0
}

// SetEnalc Automatic Loop Control Enable
func (r *RegisterXoscctrlType) SetEnalc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXoscctrlFieldEnalcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXoscctrlFieldEnalcMask)
	}
}

const (
	RegisterXoscctrlFieldCfdenShift = 16
	RegisterXoscctrlFieldCfdenMask  = 0x10000
)

// GetCfden Clock Failure Detector Enable
func (r *RegisterXoscctrlType) GetCfden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXoscctrlFieldCfdenMask) != 0
}

// SetCfden Clock Failure Detector Enable
func (r *RegisterXoscctrlType) SetCfden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXoscctrlFieldCfdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXoscctrlFieldCfdenMask)
	}
}

const (
	RegisterXoscctrlFieldSwbenShift = 17
	RegisterXoscctrlFieldSwbenMask  = 0x20000
)

// GetSwben Xosc Clock Switch Enable
func (r *RegisterXoscctrlType) GetSwben() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXoscctrlFieldSwbenMask) != 0
}

// SetSwben Xosc Clock Switch Enable
func (r *RegisterXoscctrlType) SetSwben(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXoscctrlFieldSwbenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXoscctrlFieldSwbenMask)
	}
}

type RegisterXoscctrlFieldStartupEnumType uint8

const (
	// RegisterXoscctrlFieldStartupEnumCycle1 31 us
	RegisterXoscctrlFieldStartupEnumCycle1 RegisterXoscctrlFieldStartupEnumType = 0x0

	// RegisterXoscctrlFieldStartupEnumCycle2 61 us
	RegisterXoscctrlFieldStartupEnumCycle2 RegisterXoscctrlFieldStartupEnumType = 0x1

	// RegisterXoscctrlFieldStartupEnumCycle4 122 us
	RegisterXoscctrlFieldStartupEnumCycle4 RegisterXoscctrlFieldStartupEnumType = 0x2

	// RegisterXoscctrlFieldStartupEnumCycle8 244 us
	RegisterXoscctrlFieldStartupEnumCycle8 RegisterXoscctrlFieldStartupEnumType = 0x3

	// RegisterXoscctrlFieldStartupEnumCycle16 488 us
	RegisterXoscctrlFieldStartupEnumCycle16 RegisterXoscctrlFieldStartupEnumType = 0x4

	// RegisterXoscctrlFieldStartupEnumCycle32 977 us
	RegisterXoscctrlFieldStartupEnumCycle32 RegisterXoscctrlFieldStartupEnumType = 0x5

	// RegisterXoscctrlFieldStartupEnumCycle64 1953 us
	RegisterXoscctrlFieldStartupEnumCycle64 RegisterXoscctrlFieldStartupEnumType = 0x6

	// RegisterXoscctrlFieldStartupEnumCycle128 3906 us
	RegisterXoscctrlFieldStartupEnumCycle128 RegisterXoscctrlFieldStartupEnumType = 0x7

	// RegisterXoscctrlFieldStartupEnumCycle256 7813 us
	RegisterXoscctrlFieldStartupEnumCycle256 RegisterXoscctrlFieldStartupEnumType = 0x8

	// RegisterXoscctrlFieldStartupEnumCycle512 15625 us
	RegisterXoscctrlFieldStartupEnumCycle512 RegisterXoscctrlFieldStartupEnumType = 0x9

	// RegisterXoscctrlFieldStartupEnumCycle1024 31250 us
	RegisterXoscctrlFieldStartupEnumCycle1024 RegisterXoscctrlFieldStartupEnumType = 0xa

	// RegisterXoscctrlFieldStartupEnumCycle2048 62500 us
	RegisterXoscctrlFieldStartupEnumCycle2048 RegisterXoscctrlFieldStartupEnumType = 0xb

	// RegisterXoscctrlFieldStartupEnumCycle4096 125000 us
	RegisterXoscctrlFieldStartupEnumCycle4096 RegisterXoscctrlFieldStartupEnumType = 0xc

	// RegisterXoscctrlFieldStartupEnumCycle8192 250000 us
	RegisterXoscctrlFieldStartupEnumCycle8192 RegisterXoscctrlFieldStartupEnumType = 0xd

	// RegisterXoscctrlFieldStartupEnumCycle16384 500000 us
	RegisterXoscctrlFieldStartupEnumCycle16384 RegisterXoscctrlFieldStartupEnumType = 0xe

	// RegisterXoscctrlFieldStartupEnumCycle32768 1000000 us
	RegisterXoscctrlFieldStartupEnumCycle32768 RegisterXoscctrlFieldStartupEnumType = 0xf

	RegisterXoscctrlFieldStartupShift = 20
	RegisterXoscctrlFieldStartupMask  = 0xf00000
)

// GetStartup Start-Up Time
func (r *RegisterXoscctrlType) GetStartup() RegisterXoscctrlFieldStartupEnumType {
	return RegisterXoscctrlFieldStartupEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterXoscctrlFieldStartupMask) >> RegisterXoscctrlFieldStartupShift)
}

// SetStartup Start-Up Time
func (r *RegisterXoscctrlType) SetStartup(value RegisterXoscctrlFieldStartupEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXoscctrlFieldStartupMask)|(uint32(value)<<RegisterXoscctrlFieldStartupShift))
}

type RegisterXoscctrlFieldCfdprescEnumType uint8

const (
	// RegisterXoscctrlFieldCfdprescEnumDiv1 48 MHz
	RegisterXoscctrlFieldCfdprescEnumDiv1 RegisterXoscctrlFieldCfdprescEnumType = 0x0

	// RegisterXoscctrlFieldCfdprescEnumDiv2 24 MHz
	RegisterXoscctrlFieldCfdprescEnumDiv2 RegisterXoscctrlFieldCfdprescEnumType = 0x1

	// RegisterXoscctrlFieldCfdprescEnumDiv4 12 MHz
	RegisterXoscctrlFieldCfdprescEnumDiv4 RegisterXoscctrlFieldCfdprescEnumType = 0x2

	// RegisterXoscctrlFieldCfdprescEnumDiv8 6 MHz
	RegisterXoscctrlFieldCfdprescEnumDiv8 RegisterXoscctrlFieldCfdprescEnumType = 0x3

	// RegisterXoscctrlFieldCfdprescEnumDiv16 3 MHz
	RegisterXoscctrlFieldCfdprescEnumDiv16 RegisterXoscctrlFieldCfdprescEnumType = 0x4

	// RegisterXoscctrlFieldCfdprescEnumDiv32 1.5 MHz
	RegisterXoscctrlFieldCfdprescEnumDiv32 RegisterXoscctrlFieldCfdprescEnumType = 0x5

	// RegisterXoscctrlFieldCfdprescEnumDiv64 0.75 MHz
	RegisterXoscctrlFieldCfdprescEnumDiv64 RegisterXoscctrlFieldCfdprescEnumType = 0x6

	// RegisterXoscctrlFieldCfdprescEnumDiv128 0.3125 MHz
	RegisterXoscctrlFieldCfdprescEnumDiv128 RegisterXoscctrlFieldCfdprescEnumType = 0x7

	RegisterXoscctrlFieldCfdprescShift = 24
	RegisterXoscctrlFieldCfdprescMask  = 0xf000000
)

// GetCfdpresc Clock Failure Detector Prescaler
func (r *RegisterXoscctrlType) GetCfdpresc() RegisterXoscctrlFieldCfdprescEnumType {
	return RegisterXoscctrlFieldCfdprescEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterXoscctrlFieldCfdprescMask) >> RegisterXoscctrlFieldCfdprescShift)
}

// SetCfdpresc Clock Failure Detector Prescaler
func (r *RegisterXoscctrlType) SetCfdpresc(value RegisterXoscctrlFieldCfdprescEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXoscctrlFieldCfdprescMask)|(uint32(value)<<RegisterXoscctrlFieldCfdprescShift))
}

// RegisterDfllctrlaType DFLL48M Control A
type RegisterDfllctrlaType uint8

func (r *RegisterDfllctrlaType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterDfllctrlaType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterDfllctrlaType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterDfllctrlaType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterDfllctrlaType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterDfllctrlaFieldEnableShift = 1
	RegisterDfllctrlaFieldEnableMask  = 0x2
)

// GetEnable DFLL Enable
func (r *RegisterDfllctrlaType) GetEnable() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDfllctrlaFieldEnableMask) != 0
}

// SetEnable DFLL Enable
func (r *RegisterDfllctrlaType) SetEnable(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDfllctrlaFieldEnableMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDfllctrlaFieldEnableMask)
	}
}

const (
	RegisterDfllctrlaFieldRunstdbyShift = 6
	RegisterDfllctrlaFieldRunstdbyMask  = 0x40
)

// GetRunstdby Run in Standby
func (r *RegisterDfllctrlaType) GetRunstdby() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDfllctrlaFieldRunstdbyMask) != 0
}

// SetRunstdby Run in Standby
func (r *RegisterDfllctrlaType) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDfllctrlaFieldRunstdbyMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDfllctrlaFieldRunstdbyMask)
	}
}

const (
	RegisterDfllctrlaFieldOndemandShift = 7
	RegisterDfllctrlaFieldOndemandMask  = 0x80
)

// GetOndemand On Demand Control
func (r *RegisterDfllctrlaType) GetOndemand() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDfllctrlaFieldOndemandMask) != 0
}

// SetOndemand On Demand Control
func (r *RegisterDfllctrlaType) SetOndemand(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDfllctrlaFieldOndemandMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDfllctrlaFieldOndemandMask)
	}
}

// RegisterDfllctrlbType DFLL48M Control B
type RegisterDfllctrlbType uint8

func (r *RegisterDfllctrlbType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterDfllctrlbType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterDfllctrlbType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterDfllctrlbType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterDfllctrlbType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterDfllctrlbFieldModeShift = 0
	RegisterDfllctrlbFieldModeMask  = 0x1
)

// GetMode Operating Mode Selection
func (r *RegisterDfllctrlbType) GetMode() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDfllctrlbFieldModeMask) != 0
}

// SetMode Operating Mode Selection
func (r *RegisterDfllctrlbType) SetMode(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDfllctrlbFieldModeMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDfllctrlbFieldModeMask)
	}
}

const (
	RegisterDfllctrlbFieldStableShift = 1
	RegisterDfllctrlbFieldStableMask  = 0x2
)

// GetStable Stable DFLL Frequency
func (r *RegisterDfllctrlbType) GetStable() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDfllctrlbFieldStableMask) != 0
}

// SetStable Stable DFLL Frequency
func (r *RegisterDfllctrlbType) SetStable(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDfllctrlbFieldStableMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDfllctrlbFieldStableMask)
	}
}

const (
	RegisterDfllctrlbFieldLlawShift = 2
	RegisterDfllctrlbFieldLlawMask  = 0x4
)

// GetLlaw Lose Lock After Wake
func (r *RegisterDfllctrlbType) GetLlaw() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDfllctrlbFieldLlawMask) != 0
}

// SetLlaw Lose Lock After Wake
func (r *RegisterDfllctrlbType) SetLlaw(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDfllctrlbFieldLlawMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDfllctrlbFieldLlawMask)
	}
}

const (
	RegisterDfllctrlbFieldUsbcrmShift = 3
	RegisterDfllctrlbFieldUsbcrmMask  = 0x8
)

// GetUsbcrm USB Clock Recovery Mode
func (r *RegisterDfllctrlbType) GetUsbcrm() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDfllctrlbFieldUsbcrmMask) != 0
}

// SetUsbcrm USB Clock Recovery Mode
func (r *RegisterDfllctrlbType) SetUsbcrm(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDfllctrlbFieldUsbcrmMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDfllctrlbFieldUsbcrmMask)
	}
}

const (
	RegisterDfllctrlbFieldCcdisShift = 4
	RegisterDfllctrlbFieldCcdisMask  = 0x10
)

// GetCcdis Chill Cycle Disable
func (r *RegisterDfllctrlbType) GetCcdis() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDfllctrlbFieldCcdisMask) != 0
}

// SetCcdis Chill Cycle Disable
func (r *RegisterDfllctrlbType) SetCcdis(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDfllctrlbFieldCcdisMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDfllctrlbFieldCcdisMask)
	}
}

const (
	RegisterDfllctrlbFieldQldisShift = 5
	RegisterDfllctrlbFieldQldisMask  = 0x20
)

// GetQldis Quick Lock Disable
func (r *RegisterDfllctrlbType) GetQldis() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDfllctrlbFieldQldisMask) != 0
}

// SetQldis Quick Lock Disable
func (r *RegisterDfllctrlbType) SetQldis(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDfllctrlbFieldQldisMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDfllctrlbFieldQldisMask)
	}
}

const (
	RegisterDfllctrlbFieldBplckcShift = 6
	RegisterDfllctrlbFieldBplckcMask  = 0x40
)

// GetBplckc Bypass Coarse Lock
func (r *RegisterDfllctrlbType) GetBplckc() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDfllctrlbFieldBplckcMask) != 0
}

// SetBplckc Bypass Coarse Lock
func (r *RegisterDfllctrlbType) SetBplckc(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDfllctrlbFieldBplckcMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDfllctrlbFieldBplckcMask)
	}
}

const (
	RegisterDfllctrlbFieldWaitlockShift = 7
	RegisterDfllctrlbFieldWaitlockMask  = 0x80
)

// GetWaitlock Wait Lock
func (r *RegisterDfllctrlbType) GetWaitlock() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDfllctrlbFieldWaitlockMask) != 0
}

// SetWaitlock Wait Lock
func (r *RegisterDfllctrlbType) SetWaitlock(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDfllctrlbFieldWaitlockMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDfllctrlbFieldWaitlockMask)
	}
}

// RegisterDfllvalType DFLL48M Value
type RegisterDfllvalType uint32

func (r *RegisterDfllvalType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDfllvalType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDfllvalType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDfllvalType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDfllvalType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDfllvalFieldFineShift = 0
	RegisterDfllvalFieldFineMask  = 0xff
)

// GetFine Fine Value
func (r *RegisterDfllvalType) GetFine() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDfllvalFieldFineMask) >> RegisterDfllvalFieldFineShift)
}

// SetFine Fine Value
func (r *RegisterDfllvalType) SetFine(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDfllvalFieldFineMask)|(uint32(value)<<RegisterDfllvalFieldFineShift))
}

const (
	RegisterDfllvalFieldCoarseShift = 10
	RegisterDfllvalFieldCoarseMask  = 0xfc00
)

// GetCoarse Coarse Value
func (r *RegisterDfllvalType) GetCoarse() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDfllvalFieldCoarseMask) >> RegisterDfllvalFieldCoarseShift)
}

// SetCoarse Coarse Value
func (r *RegisterDfllvalType) SetCoarse(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDfllvalFieldCoarseMask)|(uint32(value)<<RegisterDfllvalFieldCoarseShift))
}

const (
	RegisterDfllvalFieldDiffShift = 16
	RegisterDfllvalFieldDiffMask  = 0xffff0000
)

// GetDiff Multiplication Ratio Difference
func (r *RegisterDfllvalType) GetDiff() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDfllvalFieldDiffMask) >> RegisterDfllvalFieldDiffShift)
}

// SetDiff Multiplication Ratio Difference
func (r *RegisterDfllvalType) SetDiff(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDfllvalFieldDiffMask)|(uint32(value)<<RegisterDfllvalFieldDiffShift))
}

// RegisterDfllmulType DFLL48M Multiplier
type RegisterDfllmulType uint32

func (r *RegisterDfllmulType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDfllmulType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDfllmulType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDfllmulType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDfllmulType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDfllmulFieldMulShift = 0
	RegisterDfllmulFieldMulMask  = 0xffff
)

// GetMul DFLL Multiply Factor
func (r *RegisterDfllmulType) GetMul() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDfllmulFieldMulMask) >> RegisterDfllmulFieldMulShift)
}

// SetMul DFLL Multiply Factor
func (r *RegisterDfllmulType) SetMul(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDfllmulFieldMulMask)|(uint32(value)<<RegisterDfllmulFieldMulShift))
}

const (
	RegisterDfllmulFieldFstepShift = 16
	RegisterDfllmulFieldFstepMask  = 0xff0000
)

// GetFstep Fine Maximum Step
func (r *RegisterDfllmulType) GetFstep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDfllmulFieldFstepMask) >> RegisterDfllmulFieldFstepShift)
}

// SetFstep Fine Maximum Step
func (r *RegisterDfllmulType) SetFstep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDfllmulFieldFstepMask)|(uint32(value)<<RegisterDfllmulFieldFstepShift))
}

const (
	RegisterDfllmulFieldCstepShift = 26
	RegisterDfllmulFieldCstepMask  = 0xfc000000
)

// GetCstep Coarse Maximum Step
func (r *RegisterDfllmulType) GetCstep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDfllmulFieldCstepMask) >> RegisterDfllmulFieldCstepShift)
}

// SetCstep Coarse Maximum Step
func (r *RegisterDfllmulType) SetCstep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDfllmulFieldCstepMask)|(uint32(value)<<RegisterDfllmulFieldCstepShift))
}

// RegisterDfllsyncType DFLL48M Synchronization
type RegisterDfllsyncType uint8

func (r *RegisterDfllsyncType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterDfllsyncType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterDfllsyncType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterDfllsyncType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterDfllsyncType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterDfllsyncFieldEnableShift = 1
	RegisterDfllsyncFieldEnableMask  = 0x2
)

// GetEnable ENABLE Synchronization Busy
func (r *RegisterDfllsyncType) GetEnable() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDfllsyncFieldEnableMask) != 0
}

// SetEnable ENABLE Synchronization Busy
func (r *RegisterDfllsyncType) SetEnable(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDfllsyncFieldEnableMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDfllsyncFieldEnableMask)
	}
}

const (
	RegisterDfllsyncFieldDfllctrlbShift = 2
	RegisterDfllsyncFieldDfllctrlbMask  = 0x4
)

// GetDfllctrlb DFLLCTRLB Synchronization Busy
func (r *RegisterDfllsyncType) GetDfllctrlb() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDfllsyncFieldDfllctrlbMask) != 0
}

// SetDfllctrlb DFLLCTRLB Synchronization Busy
func (r *RegisterDfllsyncType) SetDfllctrlb(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDfllsyncFieldDfllctrlbMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDfllsyncFieldDfllctrlbMask)
	}
}

const (
	RegisterDfllsyncFieldDfllvalShift = 3
	RegisterDfllsyncFieldDfllvalMask  = 0x8
)

// GetDfllval DFLLVAL Synchronization Busy
func (r *RegisterDfllsyncType) GetDfllval() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDfllsyncFieldDfllvalMask) != 0
}

// SetDfllval DFLLVAL Synchronization Busy
func (r *RegisterDfllsyncType) SetDfllval(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDfllsyncFieldDfllvalMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDfllsyncFieldDfllvalMask)
	}
}

const (
	RegisterDfllsyncFieldDfllmulShift = 4
	RegisterDfllsyncFieldDfllmulMask  = 0x10
)

// GetDfllmul DFLLMUL Synchronization Busy
func (r *RegisterDfllsyncType) GetDfllmul() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDfllsyncFieldDfllmulMask) != 0
}

// SetDfllmul DFLLMUL Synchronization Busy
func (r *RegisterDfllsyncType) SetDfllmul(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDfllsyncFieldDfllmulMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDfllsyncFieldDfllmulMask)
	}
}

// RegisterDpllctrlaType DPLL Control A
type RegisterDpllctrlaType uint8

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterDpllctrlaType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterDpllctrlaType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits sets the bits in mask and waits for the write to complete.
func (r *RegisterDpllctrlaType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
	r.WaitWrite()
}

// ClearBits clears the bits in mask and waits for the write to complete.
func (r *RegisterDpllctrlaType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
	r.WaitWrite()
}

func (r *RegisterDpllctrlaType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterDpllctrlaFieldEnableShift = 1
	RegisterDpllctrlaFieldEnableMask  = 0x2
)

// GetEnable DPLL Enable
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterDpllctrlaType) GetEnable() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDpllctrlaFieldEnableMask) != 0
}

// SetEnable DPLL Enable
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterDpllctrlaType) SetEnable(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDpllctrlaFieldEnableMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDpllctrlaFieldEnableMask)
	}
	r.WaitWrite()
}

const (
	RegisterDpllctrlaFieldRunstdbyShift = 6
	RegisterDpllctrlaFieldRunstdbyMask  = 0x40
)

// GetRunstdby Run in Standby
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterDpllctrlaType) GetRunstdby() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDpllctrlaFieldRunstdbyMask) != 0
}

// SetRunstdby Run in Standby
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterDpllctrlaType) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDpllctrlaFieldRunstdbyMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDpllctrlaFieldRunstdbyMask)
	}
	r.WaitWrite()
}

const (
	RegisterDpllctrlaFieldOndemandShift = 7
	RegisterDpllctrlaFieldOndemandMask  = 0x80
)

// GetOndemand On Demand Control
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterDpllctrlaType) GetOndemand() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDpllctrlaFieldOndemandMask) != 0
}

// SetOndemand On Demand Control
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterDpllctrlaType) SetOndemand(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDpllctrlaFieldOndemandMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDpllctrlaFieldOndemandMask)
	}
	r.WaitWrite()
}

// RegisterDpllctrlaValue is a whole value of the DPLLCTRLA register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterDpllctrlaValue uint8

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterDpllctrlaType) LoadValue() RegisterDpllctrlaValue {
	return RegisterDpllctrlaValue(volatile.LoadUint8((*uint8)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterDpllctrlaType) StoreValue(v RegisterDpllctrlaValue) {
	volatile.StoreUint8((*uint8)(r), uint8(v))
	r.WaitWrite()
}

// GetEnable returns the ENABLE field of v.
func (v RegisterDpllctrlaValue) GetEnable() bool {
	return v&RegisterDpllctrlaFieldEnableMask != 0
}

// WithEnable returns v with the ENABLE field set to value.
func (v RegisterDpllctrlaValue) WithEnable(value bool) RegisterDpllctrlaValue {
	if value {
		return v | RegisterDpllctrlaFieldEnableMask
	}
	return v &^ RegisterDpllctrlaFieldEnableMask
}

// GetRunstdby returns the RUNSTDBY field of v.
func (v RegisterDpllctrlaValue) GetRunstdby() bool {
	return v&RegisterDpllctrlaFieldRunstdbyMask != 0
}

// WithRunstdby returns v with the RUNSTDBY field set to value.
func (v RegisterDpllctrlaValue) WithRunstdby(value bool) RegisterDpllctrlaValue {
	if value {
		return v | RegisterDpllctrlaFieldRunstdbyMask
	}
	return v &^ RegisterDpllctrlaFieldRunstdbyMask
}

// GetOndemand returns the ONDEMAND field of v.
func (v RegisterDpllctrlaValue) GetOndemand() bool {
	return v&RegisterDpllctrlaFieldOndemandMask != 0
}

// WithOndemand returns v with the ONDEMAND field set to value.
func (v RegisterDpllctrlaValue) WithOndemand(value bool) RegisterDpllctrlaValue {
	if value {
		return v | RegisterDpllctrlaFieldOndemandMask
	}
	return v &^ RegisterDpllctrlaFieldOndemandMask
}

// WriteComplete reports whether the last write to the register has
// completed: DPLLSYNCBUSY.ENABLE is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterDpllctrlaType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 12)))&0x2 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (DPLLSYNCBUSY.ENABLE is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterDpllctrlaType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 12)))&0x2 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterDpllctrlaType) StoreAndWait(value uint8) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterDpllratioType DPLL Ratio Control
type RegisterDpllratioType uint32

// Load reads the register. A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterDpllratioType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

// Store writes value without waiting for the write to complete: see
// StoreAndWait.
func (r *RegisterDpllratioType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits sets the bits in mask and waits for the write to complete.
func (r *RegisterDpllratioType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
	r.WaitWrite()
}

// ClearBits clears the bits in mask and waits for the write to complete.
func (r *RegisterDpllratioType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
	r.WaitWrite()
}

func (r *RegisterDpllratioType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDpllratioFieldLdrShift = 0
	RegisterDpllratioFieldLdrMask  = 0x1fff
)

// GetLdr Loop Divider Ratio
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterDpllratioType) GetLdr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDpllratioFieldLdrMask) >> RegisterDpllratioFieldLdrShift)
}

// SetLdr Loop Divider Ratio
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterDpllratioType) SetLdr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDpllratioFieldLdrMask)|(uint32(value)<<RegisterDpllratioFieldLdrShift))
	r.WaitWrite()
}

const (
	RegisterDpllratioFieldLdrfracShift = 16
	RegisterDpllratioFieldLdrfracMask  = 0x1f0000
)

// GetLdrfrac Loop Divider Ratio Fractional Part
//
// A read may be stale while a write is in progress (see WriteComplete).
func (r *RegisterDpllratioType) GetLdrfrac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDpllratioFieldLdrfracMask) >> RegisterDpllratioFieldLdrfracShift)
}

// SetLdrfrac Loop Divider Ratio Fractional Part
//
// The setter waits for the write to complete (see WaitWrite).
func (r *RegisterDpllratioType) SetLdrfrac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDpllratioFieldLdrfracMask)|(uint32(value)<<RegisterDpllratioFieldLdrfracShift))
	r.WaitWrite()
}

// RegisterDpllratioValue is a whole value of the DPLLRATIO register, built with the With
// methods and written with StoreValue. Build values in it rather than
// in a variable of the register type: the register's setters wait on its
// write-synchronization flag, which only the register itself has.
type RegisterDpllratioValue uint32

// LoadValue reads the register. A read may be stale while a write is in
// progress (see WriteComplete).
func (r *RegisterDpllratioType) LoadValue() RegisterDpllratioValue {
	return RegisterDpllratioValue(volatile.LoadUint32((*uint32)(r)))
}

// StoreValue writes v to the register in one store and waits for the
// write to complete (see WaitWrite).
func (r *RegisterDpllratioType) StoreValue(v RegisterDpllratioValue) {
	volatile.StoreUint32((*uint32)(r), uint32(v))
	r.WaitWrite()
}

// GetLdr returns the LDR field of v.
func (v RegisterDpllratioValue) GetLdr() uint16 {
	return uint16((v & RegisterDpllratioFieldLdrMask) >> RegisterDpllratioFieldLdrShift)
}

// WithLdr returns v with the LDR field set to value.
func (v RegisterDpllratioValue) WithLdr(value uint16) RegisterDpllratioValue {
	return (v &^ RegisterDpllratioFieldLdrMask) | ((RegisterDpllratioValue(value) << RegisterDpllratioFieldLdrShift) & RegisterDpllratioFieldLdrMask)
}

// GetLdrfrac returns the LDRFRAC field of v.
func (v RegisterDpllratioValue) GetLdrfrac() uint8 {
	return uint8((v & RegisterDpllratioFieldLdrfracMask) >> RegisterDpllratioFieldLdrfracShift)
}

// WithLdrfrac returns v with the LDRFRAC field set to value.
func (v RegisterDpllratioValue) WithLdrfrac(value uint8) RegisterDpllratioValue {
	return (v &^ RegisterDpllratioFieldLdrfracMask) | ((RegisterDpllratioValue(value) << RegisterDpllratioFieldLdrfracShift) & RegisterDpllratioFieldLdrfracMask)
}

// WriteComplete reports whether the last write to the register has
// completed: DPLLSYNCBUSY.DPLLRATIO is clear. Until then the register must not be written
// again, and a read may return a stale value.
func (r *RegisterDpllratioType) WriteComplete() bool {
	return volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 8)))&0x4 == 0
}

// WaitWrite waits, yielding, until the last write to the register has
// completed (DPLLSYNCBUSY.DPLLRATIO is clear). It does not time out: the peripheral's
// clock must be running.
func (r *RegisterDpllratioType) WaitWrite() {
	for !(volatile.LoadUint32((*uint32)(unsafe.Add(unsafe.Pointer(r), 8)))&0x4 == 0) {
		runtime.Gosched()
	}
}

// StoreAndWait stores value, then waits for the write to complete (see
// WaitWrite).
func (r *RegisterDpllratioType) StoreAndWait(value uint32) {
	r.Store(value)
	r.WaitWrite()
}

// RegisterDpllctrlbType DPLL Control B
type RegisterDpllctrlbType uint32

func (r *RegisterDpllctrlbType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDpllctrlbType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDpllctrlbType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDpllctrlbType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDpllctrlbType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterDpllctrlbFieldFilterEnumType uint8

const (
	// RegisterDpllctrlbFieldFilterEnumFilter1 Bandwidth = 92.7Khz and Damping Factor = 0.76
	RegisterDpllctrlbFieldFilterEnumFilter1 RegisterDpllctrlbFieldFilterEnumType = 0x0

	// RegisterDpllctrlbFieldFilterEnumFilter2 Bandwidth = 131Khz and Damping Factor = 1.08
	RegisterDpllctrlbFieldFilterEnumFilter2 RegisterDpllctrlbFieldFilterEnumType = 0x1

	// RegisterDpllctrlbFieldFilterEnumFilter3 Bandwidth = 46.4Khz and Damping Factor = 0.38
	RegisterDpllctrlbFieldFilterEnumFilter3 RegisterDpllctrlbFieldFilterEnumType = 0x2

	// RegisterDpllctrlbFieldFilterEnumFilter4 Bandwidth = 65.6Khz and Damping Factor = 0.54
	RegisterDpllctrlbFieldFilterEnumFilter4 RegisterDpllctrlbFieldFilterEnumType = 0x3

	// RegisterDpllctrlbFieldFilterEnumFilter5 Bandwidth = 131Khz and Damping Factor = 0.56
	RegisterDpllctrlbFieldFilterEnumFilter5 RegisterDpllctrlbFieldFilterEnumType = 0x4

	// RegisterDpllctrlbFieldFilterEnumFilter6 Bandwidth = 185Khz and Damping Factor = 0.79
	RegisterDpllctrlbFieldFilterEnumFilter6 RegisterDpllctrlbFieldFilterEnumType = 0x5

	// RegisterDpllctrlbFieldFilterEnumFilter7 Bandwidth = 65.6Khz and Damping Factor = 0.28
	RegisterDpllctrlbFieldFilterEnumFilter7 RegisterDpllctrlbFieldFilterEnumType = 0x6

	// RegisterDpllctrlbFieldFilterEnumFilter8 Bandwidth = 92.7Khz and Damping Factor = 0.39
	RegisterDpllctrlbFieldFilterEnumFilter8 RegisterDpllctrlbFieldFilterEnumType = 0x7

	// RegisterDpllctrlbFieldFilterEnumFilter9 Bandwidth = 46.4Khz and Damping Factor = 1.49
	RegisterDpllctrlbFieldFilterEnumFilter9 RegisterDpllctrlbFieldFilterEnumType = 0x8

	// RegisterDpllctrlbFieldFilterEnumFilter10 Bandwidth = 65.6Khz and Damping Factor = 2.11
	RegisterDpllctrlbFieldFilterEnumFilter10 RegisterDpllctrlbFieldFilterEnumType = 0x9

	// RegisterDpllctrlbFieldFilterEnumFilter11 Bandwidth = 23.2Khz and Damping Factor = 0.75
	RegisterDpllctrlbFieldFilterEnumFilter11 RegisterDpllctrlbFieldFilterEnumType = 0xa

	// RegisterDpllctrlbFieldFilterEnumFilter12 Bandwidth = 32.8Khz and Damping Factor = 1.06
	RegisterDpllctrlbFieldFilterEnumFilter12 RegisterDpllctrlbFieldFilterEnumType = 0xb

	// RegisterDpllctrlbFieldFilterEnumFilter13 Bandwidth = 65.6Khz and Damping Factor = 1.07
	RegisterDpllctrlbFieldFilterEnumFilter13 RegisterDpllctrlbFieldFilterEnumType = 0xc

	// RegisterDpllctrlbFieldFilterEnumFilter14 Bandwidth = 92.7Khz and Damping Factor = 1.51
	RegisterDpllctrlbFieldFilterEnumFilter14 RegisterDpllctrlbFieldFilterEnumType = 0xd

	// RegisterDpllctrlbFieldFilterEnumFilter15 Bandwidth = 32.8Khz and Damping Factor = 0.53
	RegisterDpllctrlbFieldFilterEnumFilter15 RegisterDpllctrlbFieldFilterEnumType = 0xe

	// RegisterDpllctrlbFieldFilterEnumFilter16 Bandwidth = 46.4Khz and Damping Factor = 0.75
	RegisterDpllctrlbFieldFilterEnumFilter16 RegisterDpllctrlbFieldFilterEnumType = 0xf

	RegisterDpllctrlbFieldFilterShift = 0
	RegisterDpllctrlbFieldFilterMask  = 0xf
)

// GetFilter Proportional Integral Filter Selection
func (r *RegisterDpllctrlbType) GetFilter() RegisterDpllctrlbFieldFilterEnumType {
	return RegisterDpllctrlbFieldFilterEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterDpllctrlbFieldFilterMask) >> RegisterDpllctrlbFieldFilterShift)
}

// SetFilter Proportional Integral Filter Selection
func (r *RegisterDpllctrlbType) SetFilter(value RegisterDpllctrlbFieldFilterEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDpllctrlbFieldFilterMask)|(uint32(value)<<RegisterDpllctrlbFieldFilterShift))
}

const (
	RegisterDpllctrlbFieldWufShift = 4
	RegisterDpllctrlbFieldWufMask  = 0x10
)

// GetWuf Wake Up Fast
func (r *RegisterDpllctrlbType) GetWuf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDpllctrlbFieldWufMask) != 0
}

// SetWuf Wake Up Fast
func (r *RegisterDpllctrlbType) SetWuf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDpllctrlbFieldWufMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDpllctrlbFieldWufMask)
	}
}

type RegisterDpllctrlbFieldRefclkEnumType uint8

const (
	// RegisterDpllctrlbFieldRefclkEnumGclk Dedicated GCLK clock reference
	RegisterDpllctrlbFieldRefclkEnumGclk RegisterDpllctrlbFieldRefclkEnumType = 0x0

	// RegisterDpllctrlbFieldRefclkEnumXosc32 XOSC32K clock reference
	RegisterDpllctrlbFieldRefclkEnumXosc32 RegisterDpllctrlbFieldRefclkEnumType = 0x1

	// RegisterDpllctrlbFieldRefclkEnumXosc0 XOSC0 clock reference
	RegisterDpllctrlbFieldRefclkEnumXosc0 RegisterDpllctrlbFieldRefclkEnumType = 0x2

	// RegisterDpllctrlbFieldRefclkEnumXosc1 XOSC1 clock reference
	RegisterDpllctrlbFieldRefclkEnumXosc1 RegisterDpllctrlbFieldRefclkEnumType = 0x3

	RegisterDpllctrlbFieldRefclkShift = 5
	RegisterDpllctrlbFieldRefclkMask  = 0xe0
)

// GetRefclk Reference Clock Selection
func (r *RegisterDpllctrlbType) GetRefclk() RegisterDpllctrlbFieldRefclkEnumType {
	return RegisterDpllctrlbFieldRefclkEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterDpllctrlbFieldRefclkMask) >> RegisterDpllctrlbFieldRefclkShift)
}

// SetRefclk Reference Clock Selection
func (r *RegisterDpllctrlbType) SetRefclk(value RegisterDpllctrlbFieldRefclkEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDpllctrlbFieldRefclkMask)|(uint32(value)<<RegisterDpllctrlbFieldRefclkShift))
}

type RegisterDpllctrlbFieldLtimeEnumType uint8

const (
	// RegisterDpllctrlbFieldLtimeEnumDefault No time-out. Automatic lock
	RegisterDpllctrlbFieldLtimeEnumDefault RegisterDpllctrlbFieldLtimeEnumType = 0x0

	// RegisterDpllctrlbFieldLtimeEnumV_800us Time-out if no lock within 800us
	RegisterDpllctrlbFieldLtimeEnumV_800us RegisterDpllctrlbFieldLtimeEnumType = 0x4

	// RegisterDpllctrlbFieldLtimeEnumV_900us Time-out if no lock within 900us
	RegisterDpllctrlbFieldLtimeEnumV_900us RegisterDpllctrlbFieldLtimeEnumType = 0x5

	// RegisterDpllctrlbFieldLtimeEnumV_1ms Time-out if no lock within 1ms
	RegisterDpllctrlbFieldLtimeEnumV_1ms RegisterDpllctrlbFieldLtimeEnumType = 0x6

	// RegisterDpllctrlbFieldLtimeEnumV_1p1ms Time-out if no lock within 1.1ms
	RegisterDpllctrlbFieldLtimeEnumV_1p1ms RegisterDpllctrlbFieldLtimeEnumType = 0x7

	RegisterDpllctrlbFieldLtimeShift = 8
	RegisterDpllctrlbFieldLtimeMask  = 0x700
)

// GetLtime Lock Time
func (r *RegisterDpllctrlbType) GetLtime() RegisterDpllctrlbFieldLtimeEnumType {
	return RegisterDpllctrlbFieldLtimeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterDpllctrlbFieldLtimeMask) >> RegisterDpllctrlbFieldLtimeShift)
}

// SetLtime Lock Time
func (r *RegisterDpllctrlbType) SetLtime(value RegisterDpllctrlbFieldLtimeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDpllctrlbFieldLtimeMask)|(uint32(value)<<RegisterDpllctrlbFieldLtimeShift))
}

const (
	RegisterDpllctrlbFieldLbypassShift = 11
	RegisterDpllctrlbFieldLbypassMask  = 0x800
)

// GetLbypass Lock Bypass
func (r *RegisterDpllctrlbType) GetLbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDpllctrlbFieldLbypassMask) != 0
}

// SetLbypass Lock Bypass
func (r *RegisterDpllctrlbType) SetLbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDpllctrlbFieldLbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDpllctrlbFieldLbypassMask)
	}
}

type RegisterDpllctrlbFieldDcofilterEnumType uint8

const (
	// RegisterDpllctrlbFieldDcofilterEnumFilter1 Capacitor(pF) = 0.5 and Bandwidth Fn (MHz) = 3.21
	RegisterDpllctrlbFieldDcofilterEnumFilter1 RegisterDpllctrlbFieldDcofilterEnumType = 0x0

	// RegisterDpllctrlbFieldDcofilterEnumFilter2 Capacitor(pF) = 1 and Bandwidth Fn (MHz) = 1.6
	RegisterDpllctrlbFieldDcofilterEnumFilter2 RegisterDpllctrlbFieldDcofilterEnumType = 0x1

	// RegisterDpllctrlbFieldDcofilterEnumFilter3 Capacitor(pF) = 1.5 and Bandwidth Fn (MHz) = 1.1
	RegisterDpllctrlbFieldDcofilterEnumFilter3 RegisterDpllctrlbFieldDcofilterEnumType = 0x2

	// RegisterDpllctrlbFieldDcofilterEnumFilter4 Capacitor(pF) = 2 and Bandwidth Fn (MHz) = 0.8
	RegisterDpllctrlbFieldDcofilterEnumFilter4 RegisterDpllctrlbFieldDcofilterEnumType = 0x3

	// RegisterDpllctrlbFieldDcofilterEnumFilter5 Capacitor(pF) = 2.5 and Bandwidth Fn (MHz) = 0.64
	RegisterDpllctrlbFieldDcofilterEnumFilter5 RegisterDpllctrlbFieldDcofilterEnumType = 0x4

	// RegisterDpllctrlbFieldDcofilterEnumFilter6 Capacitor(pF) = 3 and Bandwidth Fn (MHz) = 0.55
	RegisterDpllctrlbFieldDcofilterEnumFilter6 RegisterDpllctrlbFieldDcofilterEnumType = 0x5

	// RegisterDpllctrlbFieldDcofilterEnumFilter7 Capacitor(pF) = 3.5 and Bandwidth Fn (MHz) = 0.45
	RegisterDpllctrlbFieldDcofilterEnumFilter7 RegisterDpllctrlbFieldDcofilterEnumType = 0x6

	// RegisterDpllctrlbFieldDcofilterEnumFilter8 Capacitor(pF) = 4 and Bandwidth Fn (MHz) = 0.4
	RegisterDpllctrlbFieldDcofilterEnumFilter8 RegisterDpllctrlbFieldDcofilterEnumType = 0x7

	RegisterDpllctrlbFieldDcofilterShift = 12
	RegisterDpllctrlbFieldDcofilterMask  = 0x7000
)

// GetDcofilter Sigma-Delta DCO Filter Selection
func (r *RegisterDpllctrlbType) GetDcofilter() RegisterDpllctrlbFieldDcofilterEnumType {
	return RegisterDpllctrlbFieldDcofilterEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterDpllctrlbFieldDcofilterMask) >> RegisterDpllctrlbFieldDcofilterShift)
}

// SetDcofilter Sigma-Delta DCO Filter Selection
func (r *RegisterDpllctrlbType) SetDcofilter(value RegisterDpllctrlbFieldDcofilterEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDpllctrlbFieldDcofilterMask)|(uint32(value)<<RegisterDpllctrlbFieldDcofilterShift))
}

const (
	RegisterDpllctrlbFieldDcoenShift = 15
	RegisterDpllctrlbFieldDcoenMask  = 0x8000
)

// GetDcoen DCO Filter Enable
func (r *RegisterDpllctrlbType) GetDcoen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDpllctrlbFieldDcoenMask) != 0
}

// SetDcoen DCO Filter Enable
func (r *RegisterDpllctrlbType) SetDcoen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDpllctrlbFieldDcoenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDpllctrlbFieldDcoenMask)
	}
}

const (
	RegisterDpllctrlbFieldDivShift = 16
	RegisterDpllctrlbFieldDivMask  = 0x7ff0000
)

// GetDiv Clock Divider
func (r *RegisterDpllctrlbType) GetDiv() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDpllctrlbFieldDivMask) >> RegisterDpllctrlbFieldDivShift)
}

// SetDiv Clock Divider
func (r *RegisterDpllctrlbType) SetDiv(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDpllctrlbFieldDivMask)|(uint32(value)<<RegisterDpllctrlbFieldDivShift))
}

// RegisterDpllsyncbusyType DPLL Synchronization Busy
type RegisterDpllsyncbusyType uint32

func (r *RegisterDpllsyncbusyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDpllsyncbusyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDpllsyncbusyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDpllsyncbusyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDpllsyncbusyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDpllsyncbusyFieldEnableShift = 1
	RegisterDpllsyncbusyFieldEnableMask  = 0x2
)

// GetEnable DPLL Enable Synchronization Status
func (r *RegisterDpllsyncbusyType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDpllsyncbusyFieldEnableMask) != 0
}

const (
	RegisterDpllsyncbusyFieldDpllratioShift = 2
	RegisterDpllsyncbusyFieldDpllratioMask  = 0x4
)

// GetDpllratio DPLL Loop Divider Ratio Synchronization Status
func (r *RegisterDpllsyncbusyType) GetDpllratio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDpllsyncbusyFieldDpllratioMask) != 0
}

// RegisterDpllstatusType DPLL Status
type RegisterDpllstatusType uint32

func (r *RegisterDpllstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDpllstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDpllstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDpllstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDpllstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDpllstatusFieldLockShift = 0
	RegisterDpllstatusFieldLockMask  = 0x1
)

// GetLock DPLL Lock Status
func (r *RegisterDpllstatusType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDpllstatusFieldLockMask) != 0
}

const (
	RegisterDpllstatusFieldClkrdyShift = 1
	RegisterDpllstatusFieldClkrdyMask  = 0x2
)

// GetClkrdy DPLL Clock Ready
func (r *RegisterDpllstatusType) GetClkrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDpllstatusFieldClkrdyMask) != 0
}
