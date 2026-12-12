//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package port

import (
	"unsafe"
	"volatile"
)

var (
	Port = (*_port)(unsafe.Pointer(uintptr(0x41008000)))
)

type _port struct {
	Group [4]_regsPort
}

type _regsPort struct {
	Dir      RegisterDirType
	Dirclr   RegisterDirclrType
	Dirset   RegisterDirsetType
	Dirtgl   RegisterDirtglType
	Out      RegisterOutType
	Outclr   RegisterOutclrType
	Outset   RegisterOutsetType
	Outtgl   RegisterOuttglType
	In       RegisterInType
	Ctrl     RegisterCtrlType
	Wrconfig RegisterWrconfigType
	Evctrl   RegisterEvctrlType
	Pmux     [16]RegisterPmuxType
	Pincfg   [32]RegisterPincfgType
	_        [32]byte
}

// RegisterDirType Data Direction
type RegisterDirType uint32

func (r *RegisterDirType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDirType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDirType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDirType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDirType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDirFieldDirShift = 0
	RegisterDirFieldDirMask  = 0xffffffff
)

// GetDir Port Data Direction
func (r *RegisterDirType) GetDir() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDirFieldDirMask) >> RegisterDirFieldDirShift)
}

// SetDir Port Data Direction
func (r *RegisterDirType) SetDir(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDirFieldDirMask)|(uint32(value)<<RegisterDirFieldDirShift))
}

// RegisterDirclrType Data Direction Clear
type RegisterDirclrType uint32

func (r *RegisterDirclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDirclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterDirclrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterDirclrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterDirclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDirclrFieldDirclrShift = 0
	RegisterDirclrFieldDirclrMask  = 0xffffffff
)

// GetDirclr Port Data Direction Clear
func (r *RegisterDirclrType) GetDirclr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDirclrFieldDirclrMask) >> RegisterDirclrFieldDirclrShift)
}

// ClearDirclr Port Data Direction Clear
//
// ClearDirclr clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterDirclrType) ClearDirclr(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterDirclrFieldDirclrShift) & RegisterDirclrFieldDirclrMask))
}

// RegisterDirsetType Data Direction Set
type RegisterDirsetType uint32

func (r *RegisterDirsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDirsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterDirsetType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterDirsetType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterDirsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDirsetFieldDirsetShift = 0
	RegisterDirsetFieldDirsetMask  = 0xffffffff
)

// GetDirset Port Data Direction Set
func (r *RegisterDirsetType) GetDirset() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDirsetFieldDirsetMask) >> RegisterDirsetFieldDirsetShift)
}

// SetDirset Port Data Direction Set
//
// SetDirset sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterDirsetType) SetDirset(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterDirsetFieldDirsetShift) & RegisterDirsetFieldDirsetMask))
}

// RegisterDirtglType Data Direction Toggle
type RegisterDirtglType uint32

func (r *RegisterDirtglType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDirtglType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterDirtglType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterDirtglType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterDirtglType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDirtglFieldDirtglShift = 0
	RegisterDirtglFieldDirtglMask  = 0xffffffff
)

// GetDirtgl Port Data Direction Toggle
func (r *RegisterDirtglType) GetDirtgl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDirtglFieldDirtglMask) >> RegisterDirtglFieldDirtglShift)
}

// ToggleDirtgl Port Data Direction Toggle
//
// ToggleDirtgl toggles the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterDirtglType) ToggleDirtgl(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterDirtglFieldDirtglShift) & RegisterDirtglFieldDirtglMask))
}

// RegisterOutType Data Output Value
type RegisterOutType uint32

func (r *RegisterOutType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutFieldOutShift = 0
	RegisterOutFieldOutMask  = 0xffffffff
)

// GetOut PORT Data Output Value
func (r *RegisterOutType) GetOut() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldOutMask) >> RegisterOutFieldOutShift)
}

// SetOut PORT Data Output Value
func (r *RegisterOutType) SetOut(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldOutMask)|(uint32(value)<<RegisterOutFieldOutShift))
}

// RegisterOutclrType Data Output Value Clear
type RegisterOutclrType uint32

func (r *RegisterOutclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterOutclrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterOutclrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterOutclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutclrFieldOutclrShift = 0
	RegisterOutclrFieldOutclrMask  = 0xffffffff
)

// GetOutclr PORT Data Output Value Clear
func (r *RegisterOutclrType) GetOutclr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutclrFieldOutclrMask) >> RegisterOutclrFieldOutclrShift)
}

// ClearOutclr PORT Data Output Value Clear
//
// ClearOutclr clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterOutclrType) ClearOutclr(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterOutclrFieldOutclrShift) & RegisterOutclrFieldOutclrMask))
}

// RegisterOutsetType Data Output Value Set
type RegisterOutsetType uint32

func (r *RegisterOutsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterOutsetType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterOutsetType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterOutsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutsetFieldOutsetShift = 0
	RegisterOutsetFieldOutsetMask  = 0xffffffff
)

// GetOutset PORT Data Output Value Set
func (r *RegisterOutsetType) GetOutset() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutsetFieldOutsetMask) >> RegisterOutsetFieldOutsetShift)
}

// SetOutset PORT Data Output Value Set
//
// SetOutset sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterOutsetType) SetOutset(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterOutsetFieldOutsetShift) & RegisterOutsetFieldOutsetMask))
}

// RegisterOuttglType Data Output Value Toggle
type RegisterOuttglType uint32

func (r *RegisterOuttglType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOuttglType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterOuttglType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterOuttglType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterOuttglType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOuttglFieldOuttglShift = 0
	RegisterOuttglFieldOuttglMask  = 0xffffffff
)

// GetOuttgl PORT Data Output Value Toggle
func (r *RegisterOuttglType) GetOuttgl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOuttglFieldOuttglMask) >> RegisterOuttglFieldOuttglShift)
}

// ToggleOuttgl PORT Data Output Value Toggle
//
// ToggleOuttgl toggles the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterOuttglType) ToggleOuttgl(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterOuttglFieldOuttglShift) & RegisterOuttglFieldOuttglMask))
}

// RegisterInType Data Input Value
type RegisterInType uint32

func (r *RegisterInType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInFieldInShift = 0
	RegisterInFieldInMask  = 0xffffffff
)

// GetIn PORT Data Input Value
func (r *RegisterInType) GetIn() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInFieldInMask) >> RegisterInFieldInShift)
}

// RegisterCtrlType Control
type RegisterCtrlType uint32

func (r *RegisterCtrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrlFieldSamplingShift = 0
	RegisterCtrlFieldSamplingMask  = 0xffffffff
)

// GetSampling Input Sampling Mode
func (r *RegisterCtrlType) GetSampling() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSamplingMask) >> RegisterCtrlFieldSamplingShift)
}

// SetSampling Input Sampling Mode
func (r *RegisterCtrlType) SetSampling(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSamplingMask)|(uint32(value)<<RegisterCtrlFieldSamplingShift))
}

// RegisterWrconfigType Write Configuration
type RegisterWrconfigType uint32

func (r *RegisterWrconfigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWrconfigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWrconfigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWrconfigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWrconfigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWrconfigFieldPinmaskShift = 0
	RegisterWrconfigFieldPinmaskMask  = 0xffff
)

// SetPinmask Pin Mask for Multiple Pin Configuration
func (r *RegisterWrconfigType) SetPinmask(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWrconfigFieldPinmaskMask)|(uint32(value)<<RegisterWrconfigFieldPinmaskShift))
}

const (
	RegisterWrconfigFieldPmuxenShift = 16
	RegisterWrconfigFieldPmuxenMask  = 0x10000
)

// SetPmuxen Peripheral Multiplexer Enable
func (r *RegisterWrconfigType) SetPmuxen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWrconfigFieldPmuxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWrconfigFieldPmuxenMask)
	}
}

const (
	RegisterWrconfigFieldInenShift = 17
	RegisterWrconfigFieldInenMask  = 0x20000
)

// SetInen Input Enable
func (r *RegisterWrconfigType) SetInen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWrconfigFieldInenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWrconfigFieldInenMask)
	}
}

const (
	RegisterWrconfigFieldPullenShift = 18
	RegisterWrconfigFieldPullenMask  = 0x40000
)

// SetPullen Pull Enable
func (r *RegisterWrconfigType) SetPullen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWrconfigFieldPullenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWrconfigFieldPullenMask)
	}
}

const (
	RegisterWrconfigFieldDrvstrShift = 22
	RegisterWrconfigFieldDrvstrMask  = 0x400000
)

// SetDrvstr Output Driver Strength Selection
func (r *RegisterWrconfigType) SetDrvstr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWrconfigFieldDrvstrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWrconfigFieldDrvstrMask)
	}
}

const (
	RegisterWrconfigFieldPmuxShift = 24
	RegisterWrconfigFieldPmuxMask  = 0xf000000
)

// SetPmux Peripheral Multiplexing
func (r *RegisterWrconfigType) SetPmux(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWrconfigFieldPmuxMask)|(uint32(value)<<RegisterWrconfigFieldPmuxShift))
}

const (
	RegisterWrconfigFieldWrpmuxShift = 28
	RegisterWrconfigFieldWrpmuxMask  = 0x10000000
)

// SetWrpmux Write PMUX
func (r *RegisterWrconfigType) SetWrpmux(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWrconfigFieldWrpmuxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWrconfigFieldWrpmuxMask)
	}
}

const (
	RegisterWrconfigFieldWrpincfgShift = 30
	RegisterWrconfigFieldWrpincfgMask  = 0x40000000
)

// SetWrpincfg Write PINCFG
func (r *RegisterWrconfigType) SetWrpincfg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWrconfigFieldWrpincfgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWrconfigFieldWrpincfgMask)
	}
}

const (
	RegisterWrconfigFieldHwselShift = 31
	RegisterWrconfigFieldHwselMask  = 0x80000000
)

// SetHwsel Half-Word Select
func (r *RegisterWrconfigType) SetHwsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWrconfigFieldHwselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWrconfigFieldHwselMask)
	}
}

// RegisterEvctrlType Event Input Control
type RegisterEvctrlType uint32

func (r *RegisterEvctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEvctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEvctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEvctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEvctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEvctrlFieldPid0Shift = 0
	RegisterEvctrlFieldPid0Mask  = 0x1f
)

// GetPid0 PORT Event Pin Identifier 0
func (r *RegisterEvctrlType) GetPid0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldPid0Mask) >> RegisterEvctrlFieldPid0Shift)
}

// SetPid0 PORT Event Pin Identifier 0
func (r *RegisterEvctrlType) SetPid0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldPid0Mask)|(uint32(value)<<RegisterEvctrlFieldPid0Shift))
}

type RegisterEvctrlFieldEvact0EnumType uint8

const (
	// RegisterEvctrlFieldEvact0EnumOut Event output to pin
	RegisterEvctrlFieldEvact0EnumOut RegisterEvctrlFieldEvact0EnumType = 0x0

	// RegisterEvctrlFieldEvact0EnumSet Set output register of pin on event
	RegisterEvctrlFieldEvact0EnumSet RegisterEvctrlFieldEvact0EnumType = 0x1

	// RegisterEvctrlFieldEvact0EnumClr Clear output register of pin on event
	RegisterEvctrlFieldEvact0EnumClr RegisterEvctrlFieldEvact0EnumType = 0x2

	// RegisterEvctrlFieldEvact0EnumTgl Toggle output register of pin on event
	RegisterEvctrlFieldEvact0EnumTgl RegisterEvctrlFieldEvact0EnumType = 0x3

	RegisterEvctrlFieldEvact0Shift = 5
	RegisterEvctrlFieldEvact0Mask  = 0x60
)

// GetEvact0 PORT Event Action 0
func (r *RegisterEvctrlType) GetEvact0() RegisterEvctrlFieldEvact0EnumType {
	return RegisterEvctrlFieldEvact0EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldEvact0Mask) >> RegisterEvctrlFieldEvact0Shift)
}

// SetEvact0 PORT Event Action 0
func (r *RegisterEvctrlType) SetEvact0(value RegisterEvctrlFieldEvact0EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldEvact0Mask)|(uint32(value)<<RegisterEvctrlFieldEvact0Shift))
}

const (
	RegisterEvctrlFieldPortei0Shift = 7
	RegisterEvctrlFieldPortei0Mask  = 0x80
)

// GetPortei0 PORT Event Input Enable 0
func (r *RegisterEvctrlType) GetPortei0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldPortei0Mask) != 0
}

// SetPortei0 PORT Event Input Enable 0
func (r *RegisterEvctrlType) SetPortei0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldPortei0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldPortei0Mask)
	}
}

const (
	RegisterEvctrlFieldPid1Shift = 8
	RegisterEvctrlFieldPid1Mask  = 0x1f00
)

// GetPid1 PORT Event Pin Identifier 1
func (r *RegisterEvctrlType) GetPid1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldPid1Mask) >> RegisterEvctrlFieldPid1Shift)
}

// SetPid1 PORT Event Pin Identifier 1
func (r *RegisterEvctrlType) SetPid1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldPid1Mask)|(uint32(value)<<RegisterEvctrlFieldPid1Shift))
}

const (
	RegisterEvctrlFieldEvact1Shift = 13
	RegisterEvctrlFieldEvact1Mask  = 0x6000
)

// GetEvact1 PORT Event Action 1
func (r *RegisterEvctrlType) GetEvact1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldEvact1Mask) >> RegisterEvctrlFieldEvact1Shift)
}

// SetEvact1 PORT Event Action 1
func (r *RegisterEvctrlType) SetEvact1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldEvact1Mask)|(uint32(value)<<RegisterEvctrlFieldEvact1Shift))
}

const (
	RegisterEvctrlFieldPortei1Shift = 15
	RegisterEvctrlFieldPortei1Mask  = 0x8000
)

// GetPortei1 PORT Event Input Enable 1
func (r *RegisterEvctrlType) GetPortei1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldPortei1Mask) != 0
}

// SetPortei1 PORT Event Input Enable 1
func (r *RegisterEvctrlType) SetPortei1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldPortei1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldPortei1Mask)
	}
}

const (
	RegisterEvctrlFieldPid2Shift = 16
	RegisterEvctrlFieldPid2Mask  = 0x1f0000
)

// GetPid2 PORT Event Pin Identifier 2
func (r *RegisterEvctrlType) GetPid2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldPid2Mask) >> RegisterEvctrlFieldPid2Shift)
}

// SetPid2 PORT Event Pin Identifier 2
func (r *RegisterEvctrlType) SetPid2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldPid2Mask)|(uint32(value)<<RegisterEvctrlFieldPid2Shift))
}

const (
	RegisterEvctrlFieldEvact2Shift = 21
	RegisterEvctrlFieldEvact2Mask  = 0x600000
)

// GetEvact2 PORT Event Action 2
func (r *RegisterEvctrlType) GetEvact2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldEvact2Mask) >> RegisterEvctrlFieldEvact2Shift)
}

// SetEvact2 PORT Event Action 2
func (r *RegisterEvctrlType) SetEvact2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldEvact2Mask)|(uint32(value)<<RegisterEvctrlFieldEvact2Shift))
}

const (
	RegisterEvctrlFieldPortei2Shift = 23
	RegisterEvctrlFieldPortei2Mask  = 0x800000
)

// GetPortei2 PORT Event Input Enable 2
func (r *RegisterEvctrlType) GetPortei2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldPortei2Mask) != 0
}

// SetPortei2 PORT Event Input Enable 2
func (r *RegisterEvctrlType) SetPortei2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldPortei2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldPortei2Mask)
	}
}

const (
	RegisterEvctrlFieldPid3Shift = 24
	RegisterEvctrlFieldPid3Mask  = 0x1f000000
)

// GetPid3 PORT Event Pin Identifier 3
func (r *RegisterEvctrlType) GetPid3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldPid3Mask) >> RegisterEvctrlFieldPid3Shift)
}

// SetPid3 PORT Event Pin Identifier 3
func (r *RegisterEvctrlType) SetPid3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldPid3Mask)|(uint32(value)<<RegisterEvctrlFieldPid3Shift))
}

const (
	RegisterEvctrlFieldEvact3Shift = 29
	RegisterEvctrlFieldEvact3Mask  = 0x60000000
)

// GetEvact3 PORT Event Action 3
func (r *RegisterEvctrlType) GetEvact3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldEvact3Mask) >> RegisterEvctrlFieldEvact3Shift)
}

// SetEvact3 PORT Event Action 3
func (r *RegisterEvctrlType) SetEvact3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldEvact3Mask)|(uint32(value)<<RegisterEvctrlFieldEvact3Shift))
}

const (
	RegisterEvctrlFieldPortei3Shift = 31
	RegisterEvctrlFieldPortei3Mask  = 0x80000000
)

// GetPortei3 PORT Event Input Enable 3
func (r *RegisterEvctrlType) GetPortei3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEvctrlFieldPortei3Mask) != 0
}

// SetPortei3 PORT Event Input Enable 3
func (r *RegisterEvctrlType) SetPortei3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEvctrlFieldPortei3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEvctrlFieldPortei3Mask)
	}
}

// RegisterPmuxType Peripheral Multiplexing
type RegisterPmuxType uint8

func (r *RegisterPmuxType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterPmuxType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterPmuxType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterPmuxType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterPmuxType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterPmuxFieldPmuxeShift = 0
	RegisterPmuxFieldPmuxeMask  = 0xf
)

// GetPmuxe Peripheral Multiplexing for Even-Numbered Pin
func (r *RegisterPmuxType) GetPmuxe() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterPmuxFieldPmuxeMask) >> RegisterPmuxFieldPmuxeShift)
}

// SetPmuxe Peripheral Multiplexing for Even-Numbered Pin
func (r *RegisterPmuxType) SetPmuxe(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterPmuxFieldPmuxeMask)|(uint8(value)<<RegisterPmuxFieldPmuxeShift))
}

const (
	RegisterPmuxFieldPmuxoShift = 4
	RegisterPmuxFieldPmuxoMask  = 0xf0
)

// GetPmuxo Peripheral Multiplexing for Odd-Numbered Pin
func (r *RegisterPmuxType) GetPmuxo() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterPmuxFieldPmuxoMask) >> RegisterPmuxFieldPmuxoShift)
}

// SetPmuxo Peripheral Multiplexing for Odd-Numbered Pin
func (r *RegisterPmuxType) SetPmuxo(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterPmuxFieldPmuxoMask)|(uint8(value)<<RegisterPmuxFieldPmuxoShift))
}

// RegisterPincfgType Pin Configuration
type RegisterPincfgType uint8

func (r *RegisterPincfgType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterPincfgType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterPincfgType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterPincfgType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterPincfgType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterPincfgFieldPmuxenShift = 0
	RegisterPincfgFieldPmuxenMask  = 0x1
)

// GetPmuxen Peripheral Multiplexer Enable
func (r *RegisterPincfgType) GetPmuxen() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterPincfgFieldPmuxenMask) != 0
}

// SetPmuxen Peripheral Multiplexer Enable
func (r *RegisterPincfgType) SetPmuxen(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterPincfgFieldPmuxenMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterPincfgFieldPmuxenMask)
	}
}

const (
	RegisterPincfgFieldInenShift = 1
	RegisterPincfgFieldInenMask  = 0x2
)

// GetInen Input Enable
func (r *RegisterPincfgType) GetInen() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterPincfgFieldInenMask) != 0
}

// SetInen Input Enable
func (r *RegisterPincfgType) SetInen(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterPincfgFieldInenMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterPincfgFieldInenMask)
	}
}

const (
	RegisterPincfgFieldPullenShift = 2
	RegisterPincfgFieldPullenMask  = 0x4
)

// GetPullen Pull Enable
func (r *RegisterPincfgType) GetPullen() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterPincfgFieldPullenMask) != 0
}

// SetPullen Pull Enable
func (r *RegisterPincfgType) SetPullen(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterPincfgFieldPullenMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterPincfgFieldPullenMask)
	}
}

const (
	RegisterPincfgFieldDrvstrShift = 6
	RegisterPincfgFieldDrvstrMask  = 0x40
)

// GetDrvstr Output Driver Strength Selection
func (r *RegisterPincfgType) GetDrvstr() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterPincfgFieldDrvstrMask) != 0
}

// SetDrvstr Output Driver Strength Selection
func (r *RegisterPincfgType) SetDrvstr(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterPincfgFieldDrvstrMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterPincfgFieldDrvstrMask)
	}
}
