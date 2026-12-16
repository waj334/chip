//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package enc1

import (
	"unsafe"
	"volatile"
)

var (
	Enc1 = (*_enc1)(unsafe.Pointer(uintptr(0x403c8000)))
	Enc2 = (*_enc1)(unsafe.Pointer(uintptr(0x403cc000)))
	Enc3 = (*_enc1)(unsafe.Pointer(uintptr(0x403d0000)))
	Enc4 = (*_enc1)(unsafe.Pointer(uintptr(0x403d4000)))
)

type _enc1 struct {
	Ctrl  RegisterCtrlType
	Filt  RegisterFiltType
	Wtr   RegisterWtrType
	Posd  RegisterPosdType
	Posdh RegisterPosdhType
	Rev   RegisterRevType
	Revh  RegisterRevhType
	Upos  RegisterUposType
	Lpos  RegisterLposType
	Uposh RegisterUposhType
	Lposh RegisterLposhType
	Uinit RegisterUinitType
	Linit RegisterLinitType
	Imr   RegisterImrType
	Tst   RegisterTstType
	Ctrl2 RegisterCtrl2Type
	Umod  RegisterUmodType
	Lmod  RegisterLmodType
	Ucomp RegisterUcompType
	Lcomp RegisterLcompType
}

// RegisterCtrlType Control Register
type RegisterCtrlType uint16

func (r *RegisterCtrlType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCtrlType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCtrlType) StoreBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x7eed)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrlType) ClearBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x7eed)&^mask)
}

func (r *RegisterCtrlType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterCtrlFieldCmpieEnumType bool

const (
	// RegisterCtrlFieldCmpieEnumCmpie_0 Compare interrupt is disabled
	RegisterCtrlFieldCmpieEnumCmpie_0 RegisterCtrlFieldCmpieEnumType = false

	// RegisterCtrlFieldCmpieEnumCmpie_1 Compare interrupt is enabled
	RegisterCtrlFieldCmpieEnumCmpie_1 RegisterCtrlFieldCmpieEnumType = true

	RegisterCtrlFieldCmpieShift = 0
	RegisterCtrlFieldCmpieMask  = 0x1
)

// GetCmpie Compare Interrupt Enable
func (r *RegisterCtrlType) GetCmpie() RegisterCtrlFieldCmpieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlFieldCmpieMask) != 0
}

// SetCmpie Compare Interrupt Enable
func (r *RegisterCtrlType) SetCmpie(value RegisterCtrlFieldCmpieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x7eec)|RegisterCtrlFieldCmpieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x7eec)&^RegisterCtrlFieldCmpieMask)
	}
}

type RegisterCtrlFieldCmpirqEnumType bool

const (
	// RegisterCtrlFieldCmpirqEnumCmpirq_0 No match has occurred
	RegisterCtrlFieldCmpirqEnumCmpirq_0 RegisterCtrlFieldCmpirqEnumType = false

	// RegisterCtrlFieldCmpirqEnumCmpirq_1 COMP match has occurred
	RegisterCtrlFieldCmpirqEnumCmpirq_1 RegisterCtrlFieldCmpirqEnumType = true

	RegisterCtrlFieldCmpirqShift = 1
	RegisterCtrlFieldCmpirqMask  = 0x2
)

// GetCmpirq Compare Interrupt Request
func (r *RegisterCtrlType) GetCmpirq() RegisterCtrlFieldCmpirqEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlFieldCmpirqMask) != 0
}

// ClearCmpirq Compare Interrupt Request
//
// ClearCmpirq clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlType) ClearCmpirq() {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x7eed)|RegisterCtrlFieldCmpirqMask)
}

type RegisterCtrlFieldWdeEnumType bool

const (
	// RegisterCtrlFieldWdeEnumWde_0 Watchdog timer is disabled
	RegisterCtrlFieldWdeEnumWde_0 RegisterCtrlFieldWdeEnumType = false

	// RegisterCtrlFieldWdeEnumWde_1 Watchdog timer is enabled
	RegisterCtrlFieldWdeEnumWde_1 RegisterCtrlFieldWdeEnumType = true

	RegisterCtrlFieldWdeShift = 2
	RegisterCtrlFieldWdeMask  = 0x4
)

// GetWde Watchdog Enable
func (r *RegisterCtrlType) GetWde() RegisterCtrlFieldWdeEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlFieldWdeMask) != 0
}

// SetWde Watchdog Enable
func (r *RegisterCtrlType) SetWde(value RegisterCtrlFieldWdeEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x7ee9)|RegisterCtrlFieldWdeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x7ee9)&^RegisterCtrlFieldWdeMask)
	}
}

type RegisterCtrlFieldDieEnumType bool

const (
	// RegisterCtrlFieldDieEnumDie_0 Watchdog timer interrupt is disabled
	RegisterCtrlFieldDieEnumDie_0 RegisterCtrlFieldDieEnumType = false

	// RegisterCtrlFieldDieEnumDie_1 Watchdog timer interrupt is enabled
	RegisterCtrlFieldDieEnumDie_1 RegisterCtrlFieldDieEnumType = true

	RegisterCtrlFieldDieShift = 3
	RegisterCtrlFieldDieMask  = 0x8
)

// GetDie Watchdog Timeout Interrupt Enable
func (r *RegisterCtrlType) GetDie() RegisterCtrlFieldDieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlFieldDieMask) != 0
}

// SetDie Watchdog Timeout Interrupt Enable
func (r *RegisterCtrlType) SetDie(value RegisterCtrlFieldDieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x7ee5)|RegisterCtrlFieldDieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x7ee5)&^RegisterCtrlFieldDieMask)
	}
}

type RegisterCtrlFieldDirqEnumType bool

const (
	// RegisterCtrlFieldDirqEnumDirq_0 No interrupt has occurred
	RegisterCtrlFieldDirqEnumDirq_0 RegisterCtrlFieldDirqEnumType = false

	// RegisterCtrlFieldDirqEnumDirq_1 Watchdog timeout interrupt has occurred
	RegisterCtrlFieldDirqEnumDirq_1 RegisterCtrlFieldDirqEnumType = true

	RegisterCtrlFieldDirqShift = 4
	RegisterCtrlFieldDirqMask  = 0x10
)

// GetDirq Watchdog Timeout Interrupt Request
func (r *RegisterCtrlType) GetDirq() RegisterCtrlFieldDirqEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlFieldDirqMask) != 0
}

// ClearDirq Watchdog Timeout Interrupt Request
//
// ClearDirq clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlType) ClearDirq() {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x7eed)|RegisterCtrlFieldDirqMask)
}

type RegisterCtrlFieldXneEnumType bool

const (
	// RegisterCtrlFieldXneEnumXne_0 Use positive transition edge of INDEX pulse
	RegisterCtrlFieldXneEnumXne_0 RegisterCtrlFieldXneEnumType = false

	// RegisterCtrlFieldXneEnumXne_1 Use negative transition edge of INDEX pulse
	RegisterCtrlFieldXneEnumXne_1 RegisterCtrlFieldXneEnumType = true

	RegisterCtrlFieldXneShift = 5
	RegisterCtrlFieldXneMask  = 0x20
)

// GetXne Use Negative Edge of INDEX Pulse
func (r *RegisterCtrlType) GetXne() RegisterCtrlFieldXneEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlFieldXneMask) != 0
}

// SetXne Use Negative Edge of INDEX Pulse
func (r *RegisterCtrlType) SetXne(value RegisterCtrlFieldXneEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x7ecd)|RegisterCtrlFieldXneMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x7ecd)&^RegisterCtrlFieldXneMask)
	}
}

type RegisterCtrlFieldXipEnumType bool

const (
	// RegisterCtrlFieldXipEnumXip_0 No action
	RegisterCtrlFieldXipEnumXip_0 RegisterCtrlFieldXipEnumType = false

	// RegisterCtrlFieldXipEnumXip_1 INDEX pulse initializes the position counter
	RegisterCtrlFieldXipEnumXip_1 RegisterCtrlFieldXipEnumType = true

	RegisterCtrlFieldXipShift = 6
	RegisterCtrlFieldXipMask  = 0x40
)

// GetXip INDEX Triggered Initialization of Position Counters UPOS and LPOS
func (r *RegisterCtrlType) GetXip() RegisterCtrlFieldXipEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlFieldXipMask) != 0
}

// SetXip INDEX Triggered Initialization of Position Counters UPOS and LPOS
func (r *RegisterCtrlType) SetXip(value RegisterCtrlFieldXipEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x7ead)|RegisterCtrlFieldXipMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x7ead)&^RegisterCtrlFieldXipMask)
	}
}

type RegisterCtrlFieldXieEnumType bool

const (
	// RegisterCtrlFieldXieEnumXie_0 INDEX pulse interrupt is disabled
	RegisterCtrlFieldXieEnumXie_0 RegisterCtrlFieldXieEnumType = false

	// RegisterCtrlFieldXieEnumXie_1 INDEX pulse interrupt is enabled
	RegisterCtrlFieldXieEnumXie_1 RegisterCtrlFieldXieEnumType = true

	RegisterCtrlFieldXieShift = 7
	RegisterCtrlFieldXieMask  = 0x80
)

// GetXie INDEX Pulse Interrupt Enable
func (r *RegisterCtrlType) GetXie() RegisterCtrlFieldXieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlFieldXieMask) != 0
}

// SetXie INDEX Pulse Interrupt Enable
func (r *RegisterCtrlType) SetXie(value RegisterCtrlFieldXieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x7e6d)|RegisterCtrlFieldXieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x7e6d)&^RegisterCtrlFieldXieMask)
	}
}

type RegisterCtrlFieldXirqEnumType bool

const (
	// RegisterCtrlFieldXirqEnumXirq_0 No interrupt has occurred
	RegisterCtrlFieldXirqEnumXirq_0 RegisterCtrlFieldXirqEnumType = false

	// RegisterCtrlFieldXirqEnumXirq_1 INDEX pulse interrupt has occurred
	RegisterCtrlFieldXirqEnumXirq_1 RegisterCtrlFieldXirqEnumType = true

	RegisterCtrlFieldXirqShift = 8
	RegisterCtrlFieldXirqMask  = 0x100
)

// GetXirq INDEX Pulse Interrupt Request
func (r *RegisterCtrlType) GetXirq() RegisterCtrlFieldXirqEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlFieldXirqMask) != 0
}

// ClearXirq INDEX Pulse Interrupt Request
//
// ClearXirq clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlType) ClearXirq() {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x7eed)|RegisterCtrlFieldXirqMask)
}

type RegisterCtrlFieldPh1EnumType bool

const (
	// RegisterCtrlFieldPh1EnumPh1_0 Use standard quadrature decoder where PHASEA and PHASEB represent a two phase quadrature signal.
	RegisterCtrlFieldPh1EnumPh1_0 RegisterCtrlFieldPh1EnumType = false

	// RegisterCtrlFieldPh1EnumPh1_1 Bypass the quadrature decoder. A positive transition of the PHASEA input generates a count signal. The PHASEB input and the REV bit control the counter direction. If CTRL[REV] = 0, PHASEB = 0, then count up If CTRL[REV] = 0, PHASEB = 1, then count down If CTRL[REV] = 1, PHASEB = 0, then count down If CTRL[REV] = 1, PHASEB = 1, then count up
	RegisterCtrlFieldPh1EnumPh1_1 RegisterCtrlFieldPh1EnumType = true

	RegisterCtrlFieldPh1Shift = 9
	RegisterCtrlFieldPh1Mask  = 0x200
)

// GetPh1 Enable Signal Phase Count Mode
func (r *RegisterCtrlType) GetPh1() RegisterCtrlFieldPh1EnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlFieldPh1Mask) != 0
}

// SetPh1 Enable Signal Phase Count Mode
func (r *RegisterCtrlType) SetPh1(value RegisterCtrlFieldPh1EnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x7ced)|RegisterCtrlFieldPh1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x7ced)&^RegisterCtrlFieldPh1Mask)
	}
}

type RegisterCtrlFieldRevEnumType bool

const (
	// RegisterCtrlFieldRevEnumRev_0 Count normally
	RegisterCtrlFieldRevEnumRev_0 RegisterCtrlFieldRevEnumType = false

	// RegisterCtrlFieldRevEnumRev_1 Count in the reverse direction
	RegisterCtrlFieldRevEnumRev_1 RegisterCtrlFieldRevEnumType = true

	RegisterCtrlFieldRevShift = 10
	RegisterCtrlFieldRevMask  = 0x400
)

// GetRev Enable Reverse Direction Counting
func (r *RegisterCtrlType) GetRev() RegisterCtrlFieldRevEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlFieldRevMask) != 0
}

// SetRev Enable Reverse Direction Counting
func (r *RegisterCtrlType) SetRev(value RegisterCtrlFieldRevEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x7aed)|RegisterCtrlFieldRevMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x7aed)&^RegisterCtrlFieldRevMask)
	}
}

type RegisterCtrlFieldSwipEnumType bool

const (
	// RegisterCtrlFieldSwipEnumSwip_0 No action
	RegisterCtrlFieldSwipEnumSwip_0 RegisterCtrlFieldSwipEnumType = false

	// RegisterCtrlFieldSwipEnumSwip_1 Initialize position counter
	RegisterCtrlFieldSwipEnumSwip_1 RegisterCtrlFieldSwipEnumType = true

	RegisterCtrlFieldSwipShift = 11
	RegisterCtrlFieldSwipMask  = 0x800
)

// GetSwip Software Triggered Initialization of Position Counters UPOS and LPOS
func (r *RegisterCtrlType) GetSwip() RegisterCtrlFieldSwipEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlFieldSwipMask) != 0
}

// SetSwip Software Triggered Initialization of Position Counters UPOS and LPOS
func (r *RegisterCtrlType) SetSwip(value RegisterCtrlFieldSwipEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x76ed)|RegisterCtrlFieldSwipMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x76ed)&^RegisterCtrlFieldSwipMask)
	}
}

type RegisterCtrlFieldHneEnumType bool

const (
	// RegisterCtrlFieldHneEnumHne_0 Use positive going edge-to-trigger initialization of position counters UPOS and LPOS
	RegisterCtrlFieldHneEnumHne_0 RegisterCtrlFieldHneEnumType = false

	// RegisterCtrlFieldHneEnumHne_1 Use negative going edge-to-trigger initialization of position counters UPOS and LPOS
	RegisterCtrlFieldHneEnumHne_1 RegisterCtrlFieldHneEnumType = true

	RegisterCtrlFieldHneShift = 12
	RegisterCtrlFieldHneMask  = 0x1000
)

// GetHne Use Negative Edge of HOME Input
func (r *RegisterCtrlType) GetHne() RegisterCtrlFieldHneEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlFieldHneMask) != 0
}

// SetHne Use Negative Edge of HOME Input
func (r *RegisterCtrlType) SetHne(value RegisterCtrlFieldHneEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x6eed)|RegisterCtrlFieldHneMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x6eed)&^RegisterCtrlFieldHneMask)
	}
}

type RegisterCtrlFieldHipEnumType bool

const (
	// RegisterCtrlFieldHipEnumHip_0 No action
	RegisterCtrlFieldHipEnumHip_0 RegisterCtrlFieldHipEnumType = false

	// RegisterCtrlFieldHipEnumHip_1 HOME signal initializes the position counter
	RegisterCtrlFieldHipEnumHip_1 RegisterCtrlFieldHipEnumType = true

	RegisterCtrlFieldHipShift = 13
	RegisterCtrlFieldHipMask  = 0x2000
)

// GetHip Enable HOME to Initialize Position Counters UPOS and LPOS
func (r *RegisterCtrlType) GetHip() RegisterCtrlFieldHipEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlFieldHipMask) != 0
}

// SetHip Enable HOME to Initialize Position Counters UPOS and LPOS
func (r *RegisterCtrlType) SetHip(value RegisterCtrlFieldHipEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x5eed)|RegisterCtrlFieldHipMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x5eed)&^RegisterCtrlFieldHipMask)
	}
}

type RegisterCtrlFieldHieEnumType bool

const (
	// RegisterCtrlFieldHieEnumHie_0 Disable HOME interrupts
	RegisterCtrlFieldHieEnumHie_0 RegisterCtrlFieldHieEnumType = false

	// RegisterCtrlFieldHieEnumHie_1 Enable HOME interrupts
	RegisterCtrlFieldHieEnumHie_1 RegisterCtrlFieldHieEnumType = true

	RegisterCtrlFieldHieShift = 14
	RegisterCtrlFieldHieMask  = 0x4000
)

// GetHie HOME Interrupt Enable
func (r *RegisterCtrlType) GetHie() RegisterCtrlFieldHieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlFieldHieMask) != 0
}

// SetHie HOME Interrupt Enable
func (r *RegisterCtrlType) SetHie(value RegisterCtrlFieldHieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x3eed)|RegisterCtrlFieldHieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x3eed)&^RegisterCtrlFieldHieMask)
	}
}

type RegisterCtrlFieldHirqEnumType bool

const (
	// RegisterCtrlFieldHirqEnumHirq_0 No interrupt
	RegisterCtrlFieldHirqEnumHirq_0 RegisterCtrlFieldHirqEnumType = false

	// RegisterCtrlFieldHirqEnumHirq_1 HOME signal transition interrupt request
	RegisterCtrlFieldHirqEnumHirq_1 RegisterCtrlFieldHirqEnumType = true

	RegisterCtrlFieldHirqShift = 15
	RegisterCtrlFieldHirqMask  = 0x8000
)

// GetHirq HOME Signal Transition Interrupt Request
func (r *RegisterCtrlType) GetHirq() RegisterCtrlFieldHirqEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlFieldHirqMask) != 0
}

// ClearHirq HOME Signal Transition Interrupt Request
//
// ClearHirq clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlType) ClearHirq() {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x7eed)|RegisterCtrlFieldHirqMask)
}

// RegisterFiltType Input Filter Register
type RegisterFiltType uint16

func (r *RegisterFiltType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterFiltType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterFiltType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterFiltType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterFiltType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterFiltFieldFiltperShift = 0
	RegisterFiltFieldFiltperMask  = 0xff
)

// GetFiltper Input Filter Sample Period
func (r *RegisterFiltType) GetFiltper() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterFiltFieldFiltperMask) >> RegisterFiltFieldFiltperShift)
}

// SetFiltper Input Filter Sample Period
func (r *RegisterFiltType) SetFiltper(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterFiltFieldFiltperMask)|(uint16(value)<<RegisterFiltFieldFiltperShift))
}

const (
	RegisterFiltFieldFiltcntShift = 8
	RegisterFiltFieldFiltcntMask  = 0x700
)

// GetFiltcnt Input Filter Sample Count
func (r *RegisterFiltType) GetFiltcnt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterFiltFieldFiltcntMask) >> RegisterFiltFieldFiltcntShift)
}

// SetFiltcnt Input Filter Sample Count
func (r *RegisterFiltType) SetFiltcnt(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterFiltFieldFiltcntMask)|(uint16(value)<<RegisterFiltFieldFiltcntShift))
}

// RegisterWtrType Watchdog Timeout Register
type RegisterWtrType uint16

func (r *RegisterWtrType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterWtrType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterWtrType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterWtrType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterWtrType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterWtrFieldWdogShift = 0
	RegisterWtrFieldWdogMask  = 0xffff
)

// GetWdog WDOG[15:0] is a binary representation of the number of clock cycles plus one that the watchdog timer counts before timing out and optionally generating an interrupt
func (r *RegisterWtrType) GetWdog() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterWtrFieldWdogMask) >> RegisterWtrFieldWdogShift)
}

// SetWdog WDOG[15:0] is a binary representation of the number of clock cycles plus one that the watchdog timer counts before timing out and optionally generating an interrupt
func (r *RegisterWtrType) SetWdog(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterWtrFieldWdogMask)|(uint16(value)<<RegisterWtrFieldWdogShift))
}

// RegisterPosdType Position Difference Counter Register
type RegisterPosdType uint16

func (r *RegisterPosdType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterPosdType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterPosdType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterPosdType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterPosdType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterPosdFieldPosdShift = 0
	RegisterPosdFieldPosdMask  = 0xffff
)

// GetPosd This read/write register contains the position change in value occurring between each read of the position register
func (r *RegisterPosdType) GetPosd() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterPosdFieldPosdMask) >> RegisterPosdFieldPosdShift)
}

// SetPosd This read/write register contains the position change in value occurring between each read of the position register
func (r *RegisterPosdType) SetPosd(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterPosdFieldPosdMask)|(uint16(value)<<RegisterPosdFieldPosdShift))
}

// RegisterPosdhType Position Difference Hold Register
type RegisterPosdhType uint16

func (r *RegisterPosdhType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterPosdhType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterPosdhType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterPosdhType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterPosdhType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterPosdhFieldPosdhShift = 0
	RegisterPosdhFieldPosdhMask  = 0xffff
)

// GetPosdh This read-only register contains a snapshot of the value of the POSD register
func (r *RegisterPosdhType) GetPosdh() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterPosdhFieldPosdhMask) >> RegisterPosdhFieldPosdhShift)
}

// RegisterRevType Revolution Counter Register
type RegisterRevType uint16

func (r *RegisterRevType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterRevType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterRevType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterRevType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterRevType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterRevFieldRevShift = 0
	RegisterRevFieldRevMask  = 0xffff
)

// GetRev This read/write register contains the current value of the revolution counter.
func (r *RegisterRevType) GetRev() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterRevFieldRevMask) >> RegisterRevFieldRevShift)
}

// SetRev This read/write register contains the current value of the revolution counter.
func (r *RegisterRevType) SetRev(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterRevFieldRevMask)|(uint16(value)<<RegisterRevFieldRevShift))
}

// RegisterRevhType Revolution Hold Register
type RegisterRevhType uint16

func (r *RegisterRevhType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterRevhType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterRevhType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterRevhType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterRevhType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterRevhFieldRevhShift = 0
	RegisterRevhFieldRevhMask  = 0xffff
)

// GetRevh This read-only register contains a snapshot of the value of the REV register.
func (r *RegisterRevhType) GetRevh() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterRevhFieldRevhMask) >> RegisterRevhFieldRevhShift)
}

// RegisterUposType Upper Position Counter Register
type RegisterUposType uint16

func (r *RegisterUposType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterUposType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterUposType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterUposType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterUposType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterUposFieldPosShift = 0
	RegisterUposFieldPosMask  = 0xffff
)

// GetPos This read/write register contains the upper (most significant) half of the position counter
func (r *RegisterUposType) GetPos() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterUposFieldPosMask) >> RegisterUposFieldPosShift)
}

// SetPos This read/write register contains the upper (most significant) half of the position counter
func (r *RegisterUposType) SetPos(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterUposFieldPosMask)|(uint16(value)<<RegisterUposFieldPosShift))
}

// RegisterLposType Lower Position Counter Register
type RegisterLposType uint16

func (r *RegisterLposType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterLposType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterLposType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterLposType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterLposType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterLposFieldPosShift = 0
	RegisterLposFieldPosMask  = 0xffff
)

// GetPos This read/write register contains the lower (least significant) half of the position counter
func (r *RegisterLposType) GetPos() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterLposFieldPosMask) >> RegisterLposFieldPosShift)
}

// SetPos This read/write register contains the lower (least significant) half of the position counter
func (r *RegisterLposType) SetPos(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterLposFieldPosMask)|(uint16(value)<<RegisterLposFieldPosShift))
}

// RegisterUposhType Upper Position Hold Register
type RegisterUposhType uint16

func (r *RegisterUposhType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterUposhType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterUposhType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterUposhType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterUposhType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterUposhFieldPoshShift = 0
	RegisterUposhFieldPoshMask  = 0xffff
)

// GetPosh This read-only register contains a snapshot of the UPOS register.
func (r *RegisterUposhType) GetPosh() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterUposhFieldPoshMask) >> RegisterUposhFieldPoshShift)
}

// RegisterLposhType Lower Position Hold Register
type RegisterLposhType uint16

func (r *RegisterLposhType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterLposhType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterLposhType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterLposhType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterLposhType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterLposhFieldPoshShift = 0
	RegisterLposhFieldPoshMask  = 0xffff
)

// GetPosh This read-only register contains a snapshot of the LPOS register.
func (r *RegisterLposhType) GetPosh() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterLposhFieldPoshMask) >> RegisterLposhFieldPoshShift)
}

// RegisterUinitType Upper Initialization Register
type RegisterUinitType uint16

func (r *RegisterUinitType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterUinitType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterUinitType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterUinitType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterUinitType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterUinitFieldInitShift = 0
	RegisterUinitFieldInitMask  = 0xffff
)

// GetInit This read/write register contains the value to be used to initialize the upper half of the position counter (UPOS)
func (r *RegisterUinitType) GetInit() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterUinitFieldInitMask) >> RegisterUinitFieldInitShift)
}

// SetInit This read/write register contains the value to be used to initialize the upper half of the position counter (UPOS)
func (r *RegisterUinitType) SetInit(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterUinitFieldInitMask)|(uint16(value)<<RegisterUinitFieldInitShift))
}

// RegisterLinitType Lower Initialization Register
type RegisterLinitType uint16

func (r *RegisterLinitType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterLinitType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterLinitType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterLinitType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterLinitType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterLinitFieldInitShift = 0
	RegisterLinitFieldInitMask  = 0xffff
)

// GetInit This read/write register contains the value to be used to initialize the lower half of the position counter (LPOS)
func (r *RegisterLinitType) GetInit() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterLinitFieldInitMask) >> RegisterLinitFieldInitShift)
}

// SetInit This read/write register contains the value to be used to initialize the lower half of the position counter (LPOS)
func (r *RegisterLinitType) SetInit(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterLinitFieldInitMask)|(uint16(value)<<RegisterLinitFieldInitShift))
}

// RegisterImrType Input Monitor Register
type RegisterImrType uint16

func (r *RegisterImrType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterImrType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterImrType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterImrType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterImrType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterImrFieldHomeShift = 0
	RegisterImrFieldHomeMask  = 0x1
)

// GetHome This is the raw HOME input.
func (r *RegisterImrType) GetHome() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterImrFieldHomeMask) != 0
}

const (
	RegisterImrFieldIndexShift = 1
	RegisterImrFieldIndexMask  = 0x2
)

// GetIndex This is the raw INDEX input.
func (r *RegisterImrType) GetIndex() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterImrFieldIndexMask) != 0
}

const (
	RegisterImrFieldPhbShift = 2
	RegisterImrFieldPhbMask  = 0x4
)

// GetPhb This is the raw PHASEB input.
func (r *RegisterImrType) GetPhb() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterImrFieldPhbMask) != 0
}

const (
	RegisterImrFieldPhaShift = 3
	RegisterImrFieldPhaMask  = 0x8
)

// GetPha This is the raw PHASEA input.
func (r *RegisterImrType) GetPha() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterImrFieldPhaMask) != 0
}

const (
	RegisterImrFieldFhomShift = 4
	RegisterImrFieldFhomMask  = 0x10
)

// GetFhom This is the filtered version of HOME input.
func (r *RegisterImrType) GetFhom() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterImrFieldFhomMask) != 0
}

const (
	RegisterImrFieldFindShift = 5
	RegisterImrFieldFindMask  = 0x20
)

// GetFind This is the filtered version of INDEX input.
func (r *RegisterImrType) GetFind() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterImrFieldFindMask) != 0
}

const (
	RegisterImrFieldFphbShift = 6
	RegisterImrFieldFphbMask  = 0x40
)

// GetFphb This is the filtered version of PHASEB input.
func (r *RegisterImrType) GetFphb() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterImrFieldFphbMask) != 0
}

const (
	RegisterImrFieldFphaShift = 7
	RegisterImrFieldFphaMask  = 0x80
)

// GetFpha This is the filtered version of PHASEA input.
func (r *RegisterImrType) GetFpha() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterImrFieldFphaMask) != 0
}

// RegisterTstType Test Register
type RegisterTstType uint16

func (r *RegisterTstType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterTstType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterTstType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterTstType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterTstType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterTstFieldTestcountShift = 0
	RegisterTstFieldTestcountMask  = 0xff
)

// GetTestcount These bits hold the number of quadrature advances to generate.
func (r *RegisterTstType) GetTestcount() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterTstFieldTestcountMask) >> RegisterTstFieldTestcountShift)
}

// SetTestcount These bits hold the number of quadrature advances to generate.
func (r *RegisterTstType) SetTestcount(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterTstFieldTestcountMask)|(uint16(value)<<RegisterTstFieldTestcountShift))
}

const (
	RegisterTstFieldTestperiodShift = 8
	RegisterTstFieldTestperiodMask  = 0x1f00
)

// GetTestperiod These bits hold the period of quadrature phase in IPBus clock cycles.
func (r *RegisterTstType) GetTestperiod() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterTstFieldTestperiodMask) >> RegisterTstFieldTestperiodShift)
}

// SetTestperiod These bits hold the period of quadrature phase in IPBus clock cycles.
func (r *RegisterTstType) SetTestperiod(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterTstFieldTestperiodMask)|(uint16(value)<<RegisterTstFieldTestperiodShift))
}

type RegisterTstFieldQdnEnumType bool

const (
	// RegisterTstFieldQdnEnumQdn_0 Leaves quadrature decoder signal in a positive direction
	RegisterTstFieldQdnEnumQdn_0 RegisterTstFieldQdnEnumType = false

	// RegisterTstFieldQdnEnumQdn_1 Generates a negative quadrature decoder signal
	RegisterTstFieldQdnEnumQdn_1 RegisterTstFieldQdnEnumType = true

	RegisterTstFieldQdnShift = 13
	RegisterTstFieldQdnMask  = 0x2000
)

// GetQdn Quadrature Decoder Negative Signal
func (r *RegisterTstType) GetQdn() RegisterTstFieldQdnEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterTstFieldQdnMask) != 0
}

// SetQdn Quadrature Decoder Negative Signal
func (r *RegisterTstType) SetQdn(value RegisterTstFieldQdnEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterTstFieldQdnMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterTstFieldQdnMask)
	}
}

type RegisterTstFieldTceEnumType bool

const (
	// RegisterTstFieldTceEnumTce_0 Test count is not enabled
	RegisterTstFieldTceEnumTce_0 RegisterTstFieldTceEnumType = false

	// RegisterTstFieldTceEnumTce_1 Test count is enabled
	RegisterTstFieldTceEnumTce_1 RegisterTstFieldTceEnumType = true

	RegisterTstFieldTceShift = 14
	RegisterTstFieldTceMask  = 0x4000
)

// GetTce Test Counter Enable
func (r *RegisterTstType) GetTce() RegisterTstFieldTceEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterTstFieldTceMask) != 0
}

// SetTce Test Counter Enable
func (r *RegisterTstType) SetTce(value RegisterTstFieldTceEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterTstFieldTceMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterTstFieldTceMask)
	}
}

type RegisterTstFieldTenEnumType bool

const (
	// RegisterTstFieldTenEnumTen_0 Test module is not enabled
	RegisterTstFieldTenEnumTen_0 RegisterTstFieldTenEnumType = false

	// RegisterTstFieldTenEnumTen_1 Test module is enabled
	RegisterTstFieldTenEnumTen_1 RegisterTstFieldTenEnumType = true

	RegisterTstFieldTenShift = 15
	RegisterTstFieldTenMask  = 0x8000
)

// GetTen Test Mode Enable
func (r *RegisterTstType) GetTen() RegisterTstFieldTenEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterTstFieldTenMask) != 0
}

// SetTen Test Mode Enable
func (r *RegisterTstType) SetTen(value RegisterTstFieldTenEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterTstFieldTenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterTstFieldTenMask)
	}
}

// RegisterCtrl2Type Control 2 Register
type RegisterCtrl2Type uint16

func (r *RegisterCtrl2Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCtrl2Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCtrl2Type) StoreBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x757)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrl2Type) ClearBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x757)&^mask)
}

func (r *RegisterCtrl2Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterCtrl2FieldUpdhldEnumType bool

const (
	// RegisterCtrl2FieldUpdhldEnumUpdhld_0 Disable updates of hold registers on rising edge of TRIGGER
	RegisterCtrl2FieldUpdhldEnumUpdhld_0 RegisterCtrl2FieldUpdhldEnumType = false

	// RegisterCtrl2FieldUpdhldEnumUpdhld_1 Enable updates of hold registers on rising edge of TRIGGER
	RegisterCtrl2FieldUpdhldEnumUpdhld_1 RegisterCtrl2FieldUpdhldEnumType = true

	RegisterCtrl2FieldUpdhldShift = 0
	RegisterCtrl2FieldUpdhldMask  = 0x1
)

// GetUpdhld Update Hold Registers
func (r *RegisterCtrl2Type) GetUpdhld() RegisterCtrl2FieldUpdhldEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl2FieldUpdhldMask) != 0
}

// SetUpdhld Update Hold Registers
func (r *RegisterCtrl2Type) SetUpdhld(value RegisterCtrl2FieldUpdhldEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x756)|RegisterCtrl2FieldUpdhldMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x756)&^RegisterCtrl2FieldUpdhldMask)
	}
}

type RegisterCtrl2FieldUpdposEnumType bool

const (
	// RegisterCtrl2FieldUpdposEnumUpdpos_0 No action for POSD, REV, UPOS and LPOS on rising edge of TRIGGER
	RegisterCtrl2FieldUpdposEnumUpdpos_0 RegisterCtrl2FieldUpdposEnumType = false

	// RegisterCtrl2FieldUpdposEnumUpdpos_1 Clear POSD, REV, UPOS and LPOS on rising edge of TRIGGER
	RegisterCtrl2FieldUpdposEnumUpdpos_1 RegisterCtrl2FieldUpdposEnumType = true

	RegisterCtrl2FieldUpdposShift = 1
	RegisterCtrl2FieldUpdposMask  = 0x2
)

// GetUpdpos Update Position Registers
func (r *RegisterCtrl2Type) GetUpdpos() RegisterCtrl2FieldUpdposEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl2FieldUpdposMask) != 0
}

// SetUpdpos Update Position Registers
func (r *RegisterCtrl2Type) SetUpdpos(value RegisterCtrl2FieldUpdposEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x755)|RegisterCtrl2FieldUpdposMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x755)&^RegisterCtrl2FieldUpdposMask)
	}
}

type RegisterCtrl2FieldModEnumType bool

const (
	// RegisterCtrl2FieldModEnumMod_0 Disable modulo counting
	RegisterCtrl2FieldModEnumMod_0 RegisterCtrl2FieldModEnumType = false

	// RegisterCtrl2FieldModEnumMod_1 Enable modulo counting
	RegisterCtrl2FieldModEnumMod_1 RegisterCtrl2FieldModEnumType = true

	RegisterCtrl2FieldModShift = 2
	RegisterCtrl2FieldModMask  = 0x4
)

// GetMod Enable Modulo Counting
func (r *RegisterCtrl2Type) GetMod() RegisterCtrl2FieldModEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl2FieldModMask) != 0
}

// SetMod Enable Modulo Counting
func (r *RegisterCtrl2Type) SetMod(value RegisterCtrl2FieldModEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x753)|RegisterCtrl2FieldModMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x753)&^RegisterCtrl2FieldModMask)
	}
}

type RegisterCtrl2FieldDirEnumType bool

const (
	// RegisterCtrl2FieldDirEnumDir_0 Last count was in the down direction
	RegisterCtrl2FieldDirEnumDir_0 RegisterCtrl2FieldDirEnumType = false

	// RegisterCtrl2FieldDirEnumDir_1 Last count was in the up direction
	RegisterCtrl2FieldDirEnumDir_1 RegisterCtrl2FieldDirEnumType = true

	RegisterCtrl2FieldDirShift = 3
	RegisterCtrl2FieldDirMask  = 0x8
)

// GetDir Count Direction Flag
func (r *RegisterCtrl2Type) GetDir() RegisterCtrl2FieldDirEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl2FieldDirMask) != 0
}

type RegisterCtrl2FieldRuieEnumType bool

const (
	// RegisterCtrl2FieldRuieEnumRuie_0 Roll-under interrupt is disabled
	RegisterCtrl2FieldRuieEnumRuie_0 RegisterCtrl2FieldRuieEnumType = false

	// RegisterCtrl2FieldRuieEnumRuie_1 Roll-under interrupt is enabled
	RegisterCtrl2FieldRuieEnumRuie_1 RegisterCtrl2FieldRuieEnumType = true

	RegisterCtrl2FieldRuieShift = 4
	RegisterCtrl2FieldRuieMask  = 0x10
)

// GetRuie Roll-under Interrupt Enable
func (r *RegisterCtrl2Type) GetRuie() RegisterCtrl2FieldRuieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl2FieldRuieMask) != 0
}

// SetRuie Roll-under Interrupt Enable
func (r *RegisterCtrl2Type) SetRuie(value RegisterCtrl2FieldRuieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x747)|RegisterCtrl2FieldRuieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x747)&^RegisterCtrl2FieldRuieMask)
	}
}

type RegisterCtrl2FieldRuirqEnumType bool

const (
	// RegisterCtrl2FieldRuirqEnumRuirq_0 No roll-under has occurred
	RegisterCtrl2FieldRuirqEnumRuirq_0 RegisterCtrl2FieldRuirqEnumType = false

	// RegisterCtrl2FieldRuirqEnumRuirq_1 Roll-under has occurred
	RegisterCtrl2FieldRuirqEnumRuirq_1 RegisterCtrl2FieldRuirqEnumType = true

	RegisterCtrl2FieldRuirqShift = 5
	RegisterCtrl2FieldRuirqMask  = 0x20
)

// GetRuirq Roll-under Interrupt Request
func (r *RegisterCtrl2Type) GetRuirq() RegisterCtrl2FieldRuirqEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl2FieldRuirqMask) != 0
}

// ClearRuirq Roll-under Interrupt Request
//
// ClearRuirq clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrl2Type) ClearRuirq() {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x757)|RegisterCtrl2FieldRuirqMask)
}

type RegisterCtrl2FieldRoieEnumType bool

const (
	// RegisterCtrl2FieldRoieEnumRoie_0 Roll-over interrupt is disabled
	RegisterCtrl2FieldRoieEnumRoie_0 RegisterCtrl2FieldRoieEnumType = false

	// RegisterCtrl2FieldRoieEnumRoie_1 Roll-over interrupt is enabled
	RegisterCtrl2FieldRoieEnumRoie_1 RegisterCtrl2FieldRoieEnumType = true

	RegisterCtrl2FieldRoieShift = 6
	RegisterCtrl2FieldRoieMask  = 0x40
)

// GetRoie Roll-over Interrupt Enable
func (r *RegisterCtrl2Type) GetRoie() RegisterCtrl2FieldRoieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl2FieldRoieMask) != 0
}

// SetRoie Roll-over Interrupt Enable
func (r *RegisterCtrl2Type) SetRoie(value RegisterCtrl2FieldRoieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x717)|RegisterCtrl2FieldRoieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x717)&^RegisterCtrl2FieldRoieMask)
	}
}

type RegisterCtrl2FieldRoirqEnumType bool

const (
	// RegisterCtrl2FieldRoirqEnumRoirq_0 No roll-over has occurred
	RegisterCtrl2FieldRoirqEnumRoirq_0 RegisterCtrl2FieldRoirqEnumType = false

	// RegisterCtrl2FieldRoirqEnumRoirq_1 Roll-over has occurred
	RegisterCtrl2FieldRoirqEnumRoirq_1 RegisterCtrl2FieldRoirqEnumType = true

	RegisterCtrl2FieldRoirqShift = 7
	RegisterCtrl2FieldRoirqMask  = 0x80
)

// GetRoirq Roll-over Interrupt Request
func (r *RegisterCtrl2Type) GetRoirq() RegisterCtrl2FieldRoirqEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl2FieldRoirqMask) != 0
}

// ClearRoirq Roll-over Interrupt Request
//
// ClearRoirq clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrl2Type) ClearRoirq() {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x757)|RegisterCtrl2FieldRoirqMask)
}

type RegisterCtrl2FieldRevmodEnumType bool

const (
	// RegisterCtrl2FieldRevmodEnumRevmod_0 Use INDEX pulse to increment/decrement revolution counter (REV).
	RegisterCtrl2FieldRevmodEnumRevmod_0 RegisterCtrl2FieldRevmodEnumType = false

	// RegisterCtrl2FieldRevmodEnumRevmod_1 Use modulus counting roll-over/under to increment/decrement revolution counter (REV).
	RegisterCtrl2FieldRevmodEnumRevmod_1 RegisterCtrl2FieldRevmodEnumType = true

	RegisterCtrl2FieldRevmodShift = 8
	RegisterCtrl2FieldRevmodMask  = 0x100
)

// GetRevmod Revolution Counter Modulus Enable
func (r *RegisterCtrl2Type) GetRevmod() RegisterCtrl2FieldRevmodEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl2FieldRevmodMask) != 0
}

// SetRevmod Revolution Counter Modulus Enable
func (r *RegisterCtrl2Type) SetRevmod(value RegisterCtrl2FieldRevmodEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x657)|RegisterCtrl2FieldRevmodMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x657)&^RegisterCtrl2FieldRevmodMask)
	}
}

type RegisterCtrl2FieldOutctlEnumType bool

const (
	// RegisterCtrl2FieldOutctlEnumOutctl_0 POSMATCH pulses when a match occurs between the position counters (POS) and the compare value (COMP).
	RegisterCtrl2FieldOutctlEnumOutctl_0 RegisterCtrl2FieldOutctlEnumType = false

	// RegisterCtrl2FieldOutctlEnumOutctl_1 POSMATCH pulses when the UPOS, LPOS, REV, or POSD registers are read.
	RegisterCtrl2FieldOutctlEnumOutctl_1 RegisterCtrl2FieldOutctlEnumType = true

	RegisterCtrl2FieldOutctlShift = 9
	RegisterCtrl2FieldOutctlMask  = 0x200
)

// GetOutctl Output Control
func (r *RegisterCtrl2Type) GetOutctl() RegisterCtrl2FieldOutctlEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl2FieldOutctlMask) != 0
}

// SetOutctl Output Control
func (r *RegisterCtrl2Type) SetOutctl(value RegisterCtrl2FieldOutctlEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x557)|RegisterCtrl2FieldOutctlMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x557)&^RegisterCtrl2FieldOutctlMask)
	}
}

type RegisterCtrl2FieldSabieEnumType bool

const (
	// RegisterCtrl2FieldSabieEnumSabie_0 Simultaneous PHASEA and PHASEB change interrupt disabled.
	RegisterCtrl2FieldSabieEnumSabie_0 RegisterCtrl2FieldSabieEnumType = false

	// RegisterCtrl2FieldSabieEnumSabie_1 Simultaneous PHASEA and PHASEB change interrupt enabled.
	RegisterCtrl2FieldSabieEnumSabie_1 RegisterCtrl2FieldSabieEnumType = true

	RegisterCtrl2FieldSabieShift = 10
	RegisterCtrl2FieldSabieMask  = 0x400
)

// GetSabie Simultaneous PHASEA and PHASEB Change Interrupt Enable
func (r *RegisterCtrl2Type) GetSabie() RegisterCtrl2FieldSabieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl2FieldSabieMask) != 0
}

// SetSabie Simultaneous PHASEA and PHASEB Change Interrupt Enable
func (r *RegisterCtrl2Type) SetSabie(value RegisterCtrl2FieldSabieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x357)|RegisterCtrl2FieldSabieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x357)&^RegisterCtrl2FieldSabieMask)
	}
}

type RegisterCtrl2FieldSabirqEnumType bool

const (
	// RegisterCtrl2FieldSabirqEnumSabirq_0 No simultaneous change of PHASEA and PHASEB has occurred.
	RegisterCtrl2FieldSabirqEnumSabirq_0 RegisterCtrl2FieldSabirqEnumType = false

	// RegisterCtrl2FieldSabirqEnumSabirq_1 A simultaneous change of PHASEA and PHASEB has occurred.
	RegisterCtrl2FieldSabirqEnumSabirq_1 RegisterCtrl2FieldSabirqEnumType = true

	RegisterCtrl2FieldSabirqShift = 11
	RegisterCtrl2FieldSabirqMask  = 0x800
)

// GetSabirq Simultaneous PHASEA and PHASEB Change Interrupt Request
func (r *RegisterCtrl2Type) GetSabirq() RegisterCtrl2FieldSabirqEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrl2FieldSabirqMask) != 0
}

// ClearSabirq Simultaneous PHASEA and PHASEB Change Interrupt Request
//
// ClearSabirq clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrl2Type) ClearSabirq() {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x757)|RegisterCtrl2FieldSabirqMask)
}

// RegisterUmodType Upper Modulus Register
type RegisterUmodType uint16

func (r *RegisterUmodType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterUmodType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterUmodType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterUmodType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterUmodType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterUmodFieldModShift = 0
	RegisterUmodFieldModMask  = 0xffff
)

// GetMod This read/write register contains the upper (most significant) half of the modulus register
func (r *RegisterUmodType) GetMod() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterUmodFieldModMask) >> RegisterUmodFieldModShift)
}

// SetMod This read/write register contains the upper (most significant) half of the modulus register
func (r *RegisterUmodType) SetMod(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterUmodFieldModMask)|(uint16(value)<<RegisterUmodFieldModShift))
}

// RegisterLmodType Lower Modulus Register
type RegisterLmodType uint16

func (r *RegisterLmodType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterLmodType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterLmodType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterLmodType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterLmodType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterLmodFieldModShift = 0
	RegisterLmodFieldModMask  = 0xffff
)

// GetMod This read/write register contains the lower (least significant) half of the modulus register
func (r *RegisterLmodType) GetMod() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterLmodFieldModMask) >> RegisterLmodFieldModShift)
}

// SetMod This read/write register contains the lower (least significant) half of the modulus register
func (r *RegisterLmodType) SetMod(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterLmodFieldModMask)|(uint16(value)<<RegisterLmodFieldModShift))
}

// RegisterUcompType Upper Position Compare Register
type RegisterUcompType uint16

func (r *RegisterUcompType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterUcompType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterUcompType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterUcompType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterUcompType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterUcompFieldCompShift = 0
	RegisterUcompFieldCompMask  = 0xffff
)

// GetComp This read/write register contains the upper (most significant) half of the position compare register
func (r *RegisterUcompType) GetComp() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterUcompFieldCompMask) >> RegisterUcompFieldCompShift)
}

// SetComp This read/write register contains the upper (most significant) half of the position compare register
func (r *RegisterUcompType) SetComp(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterUcompFieldCompMask)|(uint16(value)<<RegisterUcompFieldCompShift))
}

// RegisterLcompType Lower Position Compare Register
type RegisterLcompType uint16

func (r *RegisterLcompType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterLcompType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterLcompType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterLcompType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterLcompType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterLcompFieldCompShift = 0
	RegisterLcompFieldCompMask  = 0xffff
)

// GetComp This read/write register contains the lower (least significant) half of the position compare register
func (r *RegisterLcompType) GetComp() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterLcompFieldCompMask) >> RegisterLcompFieldCompShift)
}

// SetComp This read/write register contains the lower (least significant) half of the position compare register
func (r *RegisterLcompType) SetComp(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterLcompFieldCompMask)|(uint16(value)<<RegisterLcompFieldCompShift))
}
