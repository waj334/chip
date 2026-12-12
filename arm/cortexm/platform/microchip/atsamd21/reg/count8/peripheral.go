//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && (atsamd21j18a || atsamd21e15a || atsamd21e15b || atsamd21e15bu || atsamd21e15cu || atsamd21e15l || atsamd21e16a || atsamd21e16b || atsamd21e16bu || atsamd21e16cu || atsamd21e16l || atsamd21e17a || atsamd21e17d || atsamd21e17du || atsamd21e17l || atsamd21e18a || atsamd21g15a || atsamd21g15b || atsamd21g15l || atsamd21g16a || atsamd21g16b || atsamd21g16l || atsamd21g17a || atsamd21g17au || atsamd21g17d || atsamd21g17l || atsamd21g18a || atsamd21g18au || atsamd21j15a || atsamd21j15b || atsamd21j16a || atsamd21j16b || atsamd21j17a || atsamd21j17d)

package count8

import (
	"unsafe"
	"volatile"
)

var (
	Count80 = (*_count8)(unsafe.Pointer(uintptr(0x42002c00)))
	Count81 = (*_count8)(unsafe.Pointer(uintptr(0x42003000)))
	Count82 = (*_count8)(unsafe.Pointer(uintptr(0x42003400)))
	Count83 = (*_count8)(unsafe.Pointer(uintptr(0x42003800)))
	Count84 = (*_count8)(unsafe.Pointer(uintptr(0x42003c00)))

	Instances = [5]*_count8{
		Count80,
		Count81,
		Count82,
		Count83,
		Count84,
	}
)

type _count8 struct {
	Ctrla    RegisterCtrlaType
	Readreq  RegisterReadreqType
	Ctrlbclr RegisterCtrlbclrType
	Ctrlbset RegisterCtrlbsetType
	Ctrlc    RegisterCtrlcType
	_        [1]byte
	Dbgctrl  RegisterDbgctrlType
	_        [1]byte
	Evctrl   RegisterEvctrlType
	Intenclr RegisterIntenclrType
	Intenset RegisterIntensetType
	Intflag  RegisterIntflagType
	Status   RegisterStatusType
	Count    RegisterCountType
	_        [3]byte
	Per      RegisterPerType
	_        [3]byte
	Cc       [2]RegisterCcType
}

// RegisterCtrlaType Control A
type RegisterCtrlaType uint16

func (r *RegisterCtrlaType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterCtrlaType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCtrlaType) StoreBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x3f6e)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrlaType) ClearBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x3f6e)&^mask)
}

func (r *RegisterCtrlaType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterCtrlaFieldSwrstShift = 0
	RegisterCtrlaFieldSwrstMask  = 0x1
)

// GetSwrst Software Reset
func (r *RegisterCtrlaType) GetSwrst() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldSwrstMask) != 0
}

// SetSwrst Software Reset
//
// SetSwrst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlaType) SetSwrst() {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x3f6e)|RegisterCtrlaFieldSwrstMask)
}

const (
	RegisterCtrlaFieldEnableShift = 1
	RegisterCtrlaFieldEnableMask  = 0x2
)

// GetEnable Enable
func (r *RegisterCtrlaType) GetEnable() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldEnableMask) != 0
}

// SetEnable Enable
func (r *RegisterCtrlaType) SetEnable(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x3f6c)|RegisterCtrlaFieldEnableMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x3f6c)&^RegisterCtrlaFieldEnableMask)
	}
}

type RegisterCtrlaFieldModeEnumType uint8

const (
	// RegisterCtrlaFieldModeEnumCount16 Counter in 16-bit mode
	RegisterCtrlaFieldModeEnumCount16 RegisterCtrlaFieldModeEnumType = 0x0

	// RegisterCtrlaFieldModeEnumCount8 Counter in 8-bit mode
	RegisterCtrlaFieldModeEnumCount8 RegisterCtrlaFieldModeEnumType = 0x1

	// RegisterCtrlaFieldModeEnumCount32 Counter in 32-bit mode
	RegisterCtrlaFieldModeEnumCount32 RegisterCtrlaFieldModeEnumType = 0x2

	RegisterCtrlaFieldModeShift = 2
	RegisterCtrlaFieldModeMask  = 0xc
)

// GetMode TC Mode
func (r *RegisterCtrlaType) GetMode() RegisterCtrlaFieldModeEnumType {
	return RegisterCtrlaFieldModeEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldModeMask) >> RegisterCtrlaFieldModeShift)
}

// SetMode TC Mode
func (r *RegisterCtrlaType) SetMode(value RegisterCtrlaFieldModeEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x3f62)|(uint16(value)<<RegisterCtrlaFieldModeShift))
}

type RegisterCtrlaFieldWavegenEnumType uint8

const (
	RegisterCtrlaFieldWavegenEnumNfrq RegisterCtrlaFieldWavegenEnumType = 0x0
	RegisterCtrlaFieldWavegenEnumMfrq RegisterCtrlaFieldWavegenEnumType = 0x1
	RegisterCtrlaFieldWavegenEnumNpwm RegisterCtrlaFieldWavegenEnumType = 0x2
	RegisterCtrlaFieldWavegenEnumMpwm RegisterCtrlaFieldWavegenEnumType = 0x3

	RegisterCtrlaFieldWavegenShift = 5
	RegisterCtrlaFieldWavegenMask  = 0x60
)

// GetWavegen Waveform Generation Operation
func (r *RegisterCtrlaType) GetWavegen() RegisterCtrlaFieldWavegenEnumType {
	return RegisterCtrlaFieldWavegenEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldWavegenMask) >> RegisterCtrlaFieldWavegenShift)
}

// SetWavegen Waveform Generation Operation
func (r *RegisterCtrlaType) SetWavegen(value RegisterCtrlaFieldWavegenEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x3f0e)|(uint16(value)<<RegisterCtrlaFieldWavegenShift))
}

type RegisterCtrlaFieldPrescalerEnumType uint8

const (
	// RegisterCtrlaFieldPrescalerEnumDiv1 Prescaler: GCLK_TC
	RegisterCtrlaFieldPrescalerEnumDiv1 RegisterCtrlaFieldPrescalerEnumType = 0x0

	// RegisterCtrlaFieldPrescalerEnumDiv2 Prescaler: GCLK_TC/2
	RegisterCtrlaFieldPrescalerEnumDiv2 RegisterCtrlaFieldPrescalerEnumType = 0x1

	// RegisterCtrlaFieldPrescalerEnumDiv4 Prescaler: GCLK_TC/4
	RegisterCtrlaFieldPrescalerEnumDiv4 RegisterCtrlaFieldPrescalerEnumType = 0x2

	// RegisterCtrlaFieldPrescalerEnumDiv8 Prescaler: GCLK_TC/8
	RegisterCtrlaFieldPrescalerEnumDiv8 RegisterCtrlaFieldPrescalerEnumType = 0x3

	// RegisterCtrlaFieldPrescalerEnumDiv16 Prescaler: GCLK_TC/16
	RegisterCtrlaFieldPrescalerEnumDiv16 RegisterCtrlaFieldPrescalerEnumType = 0x4

	// RegisterCtrlaFieldPrescalerEnumDiv64 Prescaler: GCLK_TC/64
	RegisterCtrlaFieldPrescalerEnumDiv64 RegisterCtrlaFieldPrescalerEnumType = 0x5

	// RegisterCtrlaFieldPrescalerEnumDiv256 Prescaler: GCLK_TC/256
	RegisterCtrlaFieldPrescalerEnumDiv256 RegisterCtrlaFieldPrescalerEnumType = 0x6

	// RegisterCtrlaFieldPrescalerEnumDiv1024 Prescaler: GCLK_TC/1024
	RegisterCtrlaFieldPrescalerEnumDiv1024 RegisterCtrlaFieldPrescalerEnumType = 0x7

	RegisterCtrlaFieldPrescalerShift = 8
	RegisterCtrlaFieldPrescalerMask  = 0x700
)

// GetPrescaler Prescaler
func (r *RegisterCtrlaType) GetPrescaler() RegisterCtrlaFieldPrescalerEnumType {
	return RegisterCtrlaFieldPrescalerEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldPrescalerMask) >> RegisterCtrlaFieldPrescalerShift)
}

// SetPrescaler Prescaler
func (r *RegisterCtrlaType) SetPrescaler(value RegisterCtrlaFieldPrescalerEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x386e)|(uint16(value)<<RegisterCtrlaFieldPrescalerShift))
}

const (
	RegisterCtrlaFieldRunstdbyShift = 11
	RegisterCtrlaFieldRunstdbyMask  = 0x800
)

// GetRunstdby Run in Standby
func (r *RegisterCtrlaType) GetRunstdby() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldRunstdbyMask) != 0
}

// SetRunstdby Run in Standby
func (r *RegisterCtrlaType) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x376e)|RegisterCtrlaFieldRunstdbyMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x376e)&^RegisterCtrlaFieldRunstdbyMask)
	}
}

type RegisterCtrlaFieldPrescsyncEnumType uint8

const (
	// RegisterCtrlaFieldPrescsyncEnumGclk Reload or reset the counter on next generic clock
	RegisterCtrlaFieldPrescsyncEnumGclk RegisterCtrlaFieldPrescsyncEnumType = 0x0

	// RegisterCtrlaFieldPrescsyncEnumPresc Reload or reset the counter on next prescaler clock
	RegisterCtrlaFieldPrescsyncEnumPresc RegisterCtrlaFieldPrescsyncEnumType = 0x1

	// RegisterCtrlaFieldPrescsyncEnumResync Reload or reset the counter on next generic clock. Reset the prescaler counter
	RegisterCtrlaFieldPrescsyncEnumResync RegisterCtrlaFieldPrescsyncEnumType = 0x2

	RegisterCtrlaFieldPrescsyncShift = 12
	RegisterCtrlaFieldPrescsyncMask  = 0x3000
)

// GetPrescsync Prescaler and Counter Synchronization
func (r *RegisterCtrlaType) GetPrescsync() RegisterCtrlaFieldPrescsyncEnumType {
	return RegisterCtrlaFieldPrescsyncEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterCtrlaFieldPrescsyncMask) >> RegisterCtrlaFieldPrescsyncShift)
}

// SetPrescsync Prescaler and Counter Synchronization
func (r *RegisterCtrlaType) SetPrescsync(value RegisterCtrlaFieldPrescsyncEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0xf6e)|(uint16(value)<<RegisterCtrlaFieldPrescsyncShift))
}

// RegisterReadreqType Read Request
type RegisterReadreqType uint16

func (r *RegisterReadreqType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterReadreqType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterReadreqType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterReadreqType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterReadreqType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterReadreqFieldAddrShift = 0
	RegisterReadreqFieldAddrMask  = 0x1f
)

// GetAddr Address
func (r *RegisterReadreqType) GetAddr() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterReadreqFieldAddrMask) >> RegisterReadreqFieldAddrShift)
}

// SetAddr Address
func (r *RegisterReadreqType) SetAddr(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterReadreqFieldAddrMask)|(uint16(value)<<RegisterReadreqFieldAddrShift))
}

const (
	RegisterReadreqFieldRcontShift = 14
	RegisterReadreqFieldRcontMask  = 0x4000
)

// GetRcont Read Continuously
func (r *RegisterReadreqType) GetRcont() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterReadreqFieldRcontMask) != 0
}

// SetRcont Read Continuously
func (r *RegisterReadreqType) SetRcont(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterReadreqFieldRcontMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterReadreqFieldRcontMask)
	}
}

const (
	RegisterReadreqFieldRreqShift = 15
	RegisterReadreqFieldRreqMask  = 0x8000
)

// GetRreq Read Request
func (r *RegisterReadreqType) GetRreq() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterReadreqFieldRreqMask) != 0
}

// SetRreq Read Request
func (r *RegisterReadreqType) SetRreq(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterReadreqFieldRreqMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterReadreqFieldRreqMask)
	}
}

// RegisterCtrlbclrType Control B Clear
type RegisterCtrlbclrType uint8

func (r *RegisterCtrlbclrType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterCtrlbclrType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCtrlbclrType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrlbclrType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterCtrlbclrType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterCtrlbclrFieldDirShift = 0
	RegisterCtrlbclrFieldDirMask  = 0x1
)

// GetDir Counter Direction
func (r *RegisterCtrlbclrType) GetDir() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbclrFieldDirMask) != 0
}

// ClearDir Counter Direction
//
// ClearDir clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlbclrType) ClearDir() {
	volatile.StoreUint8((*uint8)(r), RegisterCtrlbclrFieldDirMask)
}

const (
	RegisterCtrlbclrFieldOneshotShift = 2
	RegisterCtrlbclrFieldOneshotMask  = 0x4
)

// GetOneshot One-Shot
func (r *RegisterCtrlbclrType) GetOneshot() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbclrFieldOneshotMask) != 0
}

// ClearOneshot One-Shot
//
// ClearOneshot clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlbclrType) ClearOneshot() {
	volatile.StoreUint8((*uint8)(r), RegisterCtrlbclrFieldOneshotMask)
}

type RegisterCtrlbclrFieldCmdEnumType uint8

const (
	// RegisterCtrlbclrFieldCmdEnumNone No action
	RegisterCtrlbclrFieldCmdEnumNone RegisterCtrlbclrFieldCmdEnumType = 0x0

	// RegisterCtrlbclrFieldCmdEnumRetrigger Force a start, restart or retrigger
	RegisterCtrlbclrFieldCmdEnumRetrigger RegisterCtrlbclrFieldCmdEnumType = 0x1

	// RegisterCtrlbclrFieldCmdEnumStop Force a stop
	RegisterCtrlbclrFieldCmdEnumStop RegisterCtrlbclrFieldCmdEnumType = 0x2

	RegisterCtrlbclrFieldCmdShift = 6
	RegisterCtrlbclrFieldCmdMask  = 0xc0
)

// GetCmd Command
func (r *RegisterCtrlbclrType) GetCmd() RegisterCtrlbclrFieldCmdEnumType {
	return RegisterCtrlbclrFieldCmdEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbclrFieldCmdMask) >> RegisterCtrlbclrFieldCmdShift)
}

// ClearCmd Command
//
// ClearCmd clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCtrlbclrType) ClearCmd(bits RegisterCtrlbclrFieldCmdEnumType) {
	volatile.StoreUint8((*uint8)(r), ((uint8(bits) << RegisterCtrlbclrFieldCmdShift) & RegisterCtrlbclrFieldCmdMask))
}

// RegisterCtrlbsetType Control B Set
type RegisterCtrlbsetType uint8

func (r *RegisterCtrlbsetType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterCtrlbsetType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCtrlbsetType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrlbsetType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterCtrlbsetType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterCtrlbsetFieldDirShift = 0
	RegisterCtrlbsetFieldDirMask  = 0x1
)

// GetDir Counter Direction
func (r *RegisterCtrlbsetType) GetDir() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbsetFieldDirMask) != 0
}

// SetDir Counter Direction
//
// SetDir sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlbsetType) SetDir() {
	volatile.StoreUint8((*uint8)(r), RegisterCtrlbsetFieldDirMask)
}

const (
	RegisterCtrlbsetFieldOneshotShift = 2
	RegisterCtrlbsetFieldOneshotMask  = 0x4
)

// GetOneshot One-Shot
func (r *RegisterCtrlbsetType) GetOneshot() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbsetFieldOneshotMask) != 0
}

// SetOneshot One-Shot
//
// SetOneshot sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlbsetType) SetOneshot() {
	volatile.StoreUint8((*uint8)(r), RegisterCtrlbsetFieldOneshotMask)
}

type RegisterCtrlbsetFieldCmdEnumType uint8

const (
	// RegisterCtrlbsetFieldCmdEnumNone No action
	RegisterCtrlbsetFieldCmdEnumNone RegisterCtrlbsetFieldCmdEnumType = 0x0

	// RegisterCtrlbsetFieldCmdEnumRetrigger Force a start, restart or retrigger
	RegisterCtrlbsetFieldCmdEnumRetrigger RegisterCtrlbsetFieldCmdEnumType = 0x1

	// RegisterCtrlbsetFieldCmdEnumStop Force a stop
	RegisterCtrlbsetFieldCmdEnumStop RegisterCtrlbsetFieldCmdEnumType = 0x2

	RegisterCtrlbsetFieldCmdShift = 6
	RegisterCtrlbsetFieldCmdMask  = 0xc0
)

// GetCmd Command
func (r *RegisterCtrlbsetType) GetCmd() RegisterCtrlbsetFieldCmdEnumType {
	return RegisterCtrlbsetFieldCmdEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbsetFieldCmdMask) >> RegisterCtrlbsetFieldCmdShift)
}

// SetCmd Command
//
// SetCmd sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCtrlbsetType) SetCmd(bits RegisterCtrlbsetFieldCmdEnumType) {
	volatile.StoreUint8((*uint8)(r), ((uint8(bits) << RegisterCtrlbsetFieldCmdShift) & RegisterCtrlbsetFieldCmdMask))
}

// RegisterCtrlcType Control C
type RegisterCtrlcType uint8

func (r *RegisterCtrlcType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterCtrlcType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterCtrlcType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterCtrlcType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterCtrlcType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterCtrlcFieldInven0Shift = 0
	RegisterCtrlcFieldInven0Mask  = 0x1
)

// GetInven0 Output Waveform 0 Invert Enable
func (r *RegisterCtrlcType) GetInven0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlcFieldInven0Mask) != 0
}

// SetInven0 Output Waveform 0 Invert Enable
func (r *RegisterCtrlcType) SetInven0(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlcFieldInven0Mask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlcFieldInven0Mask)
	}
}

const (
	RegisterCtrlcFieldInven1Shift = 1
	RegisterCtrlcFieldInven1Mask  = 0x2
)

// GetInven1 Output Waveform 1 Invert Enable
func (r *RegisterCtrlcType) GetInven1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlcFieldInven1Mask) != 0
}

// SetInven1 Output Waveform 1 Invert Enable
func (r *RegisterCtrlcType) SetInven1(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlcFieldInven1Mask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlcFieldInven1Mask)
	}
}

const (
	RegisterCtrlcFieldCpten0Shift = 4
	RegisterCtrlcFieldCpten0Mask  = 0x10
)

// GetCpten0 Capture Channel 0 Enable
func (r *RegisterCtrlcType) GetCpten0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlcFieldCpten0Mask) != 0
}

// SetCpten0 Capture Channel 0 Enable
func (r *RegisterCtrlcType) SetCpten0(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlcFieldCpten0Mask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlcFieldCpten0Mask)
	}
}

const (
	RegisterCtrlcFieldCpten1Shift = 5
	RegisterCtrlcFieldCpten1Mask  = 0x20
)

// GetCpten1 Capture Channel 1 Enable
func (r *RegisterCtrlcType) GetCpten1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlcFieldCpten1Mask) != 0
}

// SetCpten1 Capture Channel 1 Enable
func (r *RegisterCtrlcType) SetCpten1(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlcFieldCpten1Mask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlcFieldCpten1Mask)
	}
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
	RegisterDbgctrlFieldDbgrunShift = 0
	RegisterDbgctrlFieldDbgrunMask  = 0x1
)

// GetDbgrun Debug Run Mode
func (r *RegisterDbgctrlType) GetDbgrun() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDbgctrlFieldDbgrunMask) != 0
}

// SetDbgrun Debug Run Mode
func (r *RegisterDbgctrlType) SetDbgrun(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDbgctrlFieldDbgrunMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDbgctrlFieldDbgrunMask)
	}
}

// RegisterEvctrlType Event Control
type RegisterEvctrlType uint16

func (r *RegisterEvctrlType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterEvctrlType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterEvctrlType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterEvctrlType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterEvctrlType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterEvctrlFieldEvactEnumType uint8

const (
	// RegisterEvctrlFieldEvactEnumOff Event action disabled
	RegisterEvctrlFieldEvactEnumOff RegisterEvctrlFieldEvactEnumType = 0x0

	// RegisterEvctrlFieldEvactEnumRetrigger Start, restart or retrigger TC on event
	RegisterEvctrlFieldEvactEnumRetrigger RegisterEvctrlFieldEvactEnumType = 0x1

	// RegisterEvctrlFieldEvactEnumCount Count on event
	RegisterEvctrlFieldEvactEnumCount RegisterEvctrlFieldEvactEnumType = 0x2

	// RegisterEvctrlFieldEvactEnumStart Start TC on event
	RegisterEvctrlFieldEvactEnumStart RegisterEvctrlFieldEvactEnumType = 0x3

	// RegisterEvctrlFieldEvactEnumPpw Period captured in CC0, pulse width in CC1
	RegisterEvctrlFieldEvactEnumPpw RegisterEvctrlFieldEvactEnumType = 0x5

	// RegisterEvctrlFieldEvactEnumPwp Period captured in CC1, pulse width in CC0
	RegisterEvctrlFieldEvactEnumPwp RegisterEvctrlFieldEvactEnumType = 0x6

	RegisterEvctrlFieldEvactShift = 0
	RegisterEvctrlFieldEvactMask  = 0x7
)

// GetEvact Event Action
func (r *RegisterEvctrlType) GetEvact() RegisterEvctrlFieldEvactEnumType {
	return RegisterEvctrlFieldEvactEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldEvactMask) >> RegisterEvctrlFieldEvactShift)
}

// SetEvact Event Action
func (r *RegisterEvctrlType) SetEvact(value RegisterEvctrlFieldEvactEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldEvactMask)|(uint16(value)<<RegisterEvctrlFieldEvactShift))
}

const (
	RegisterEvctrlFieldTcinvShift = 4
	RegisterEvctrlFieldTcinvMask  = 0x10
)

// GetTcinv TC Inverted Event Input
func (r *RegisterEvctrlType) GetTcinv() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldTcinvMask) != 0
}

// SetTcinv TC Inverted Event Input
func (r *RegisterEvctrlType) SetTcinv(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldTcinvMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldTcinvMask)
	}
}

const (
	RegisterEvctrlFieldTceiShift = 5
	RegisterEvctrlFieldTceiMask  = 0x20
)

// GetTcei TC Event Input
func (r *RegisterEvctrlType) GetTcei() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldTceiMask) != 0
}

// SetTcei TC Event Input
func (r *RegisterEvctrlType) SetTcei(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldTceiMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldTceiMask)
	}
}

const (
	RegisterEvctrlFieldOvfeoShift = 8
	RegisterEvctrlFieldOvfeoMask  = 0x100
)

// GetOvfeo Overflow/Underflow Event Output Enable
func (r *RegisterEvctrlType) GetOvfeo() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldOvfeoMask) != 0
}

// SetOvfeo Overflow/Underflow Event Output Enable
func (r *RegisterEvctrlType) SetOvfeo(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldOvfeoMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldOvfeoMask)
	}
}

const (
	RegisterEvctrlFieldMceo0Shift = 12
	RegisterEvctrlFieldMceo0Mask  = 0x1000
)

// GetMceo0 Match or Capture Channel 0 Event Output Enable
func (r *RegisterEvctrlType) GetMceo0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldMceo0Mask) != 0
}

// SetMceo0 Match or Capture Channel 0 Event Output Enable
func (r *RegisterEvctrlType) SetMceo0(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldMceo0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldMceo0Mask)
	}
}

const (
	RegisterEvctrlFieldMceo1Shift = 13
	RegisterEvctrlFieldMceo1Mask  = 0x2000
)

// GetMceo1 Match or Capture Channel 1 Event Output Enable
func (r *RegisterEvctrlType) GetMceo1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldMceo1Mask) != 0
}

// SetMceo1 Match or Capture Channel 1 Event Output Enable
func (r *RegisterEvctrlType) SetMceo1(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterEvctrlFieldMceo1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterEvctrlFieldMceo1Mask)
	}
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
	RegisterIntenclrFieldOvfShift = 0
	RegisterIntenclrFieldOvfMask  = 0x1
)

// GetOvf Overflow Interrupt Enable
func (r *RegisterIntenclrType) GetOvf() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldOvfMask) != 0
}

// ClearOvf Overflow Interrupt Enable
//
// ClearOvf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearOvf() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldOvfMask)
}

const (
	RegisterIntenclrFieldErrShift = 1
	RegisterIntenclrFieldErrMask  = 0x2
)

// GetErr Error Interrupt Enable
func (r *RegisterIntenclrType) GetErr() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldErrMask) != 0
}

// ClearErr Error Interrupt Enable
//
// ClearErr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearErr() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldErrMask)
}

const (
	RegisterIntenclrFieldSyncrdyShift = 3
	RegisterIntenclrFieldSyncrdyMask  = 0x8
)

// GetSyncrdy Synchronization Ready Interrupt Enable
func (r *RegisterIntenclrType) GetSyncrdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldSyncrdyMask) != 0
}

// ClearSyncrdy Synchronization Ready Interrupt Enable
//
// ClearSyncrdy clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearSyncrdy() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldSyncrdyMask)
}

const (
	RegisterIntenclrFieldMc0Shift = 4
	RegisterIntenclrFieldMc0Mask  = 0x10
)

// GetMc0 Match or Capture Channel 0 Interrupt Enable
func (r *RegisterIntenclrType) GetMc0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldMc0Mask) != 0
}

// ClearMc0 Match or Capture Channel 0 Interrupt Enable
//
// ClearMc0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearMc0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldMc0Mask)
}

const (
	RegisterIntenclrFieldMc1Shift = 5
	RegisterIntenclrFieldMc1Mask  = 0x20
)

// GetMc1 Match or Capture Channel 1 Interrupt Enable
func (r *RegisterIntenclrType) GetMc1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldMc1Mask) != 0
}

// ClearMc1 Match or Capture Channel 1 Interrupt Enable
//
// ClearMc1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearMc1() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldMc1Mask)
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
	RegisterIntensetFieldOvfShift = 0
	RegisterIntensetFieldOvfMask  = 0x1
)

// GetOvf Overflow Interrupt Enable
func (r *RegisterIntensetType) GetOvf() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldOvfMask) != 0
}

// SetOvf Overflow Interrupt Enable
//
// SetOvf sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetOvf() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldOvfMask)
}

const (
	RegisterIntensetFieldErrShift = 1
	RegisterIntensetFieldErrMask  = 0x2
)

// GetErr Error Interrupt Enable
func (r *RegisterIntensetType) GetErr() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldErrMask) != 0
}

// SetErr Error Interrupt Enable
//
// SetErr sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetErr() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldErrMask)
}

const (
	RegisterIntensetFieldSyncrdyShift = 3
	RegisterIntensetFieldSyncrdyMask  = 0x8
)

// GetSyncrdy Synchronization Ready Interrupt Enable
func (r *RegisterIntensetType) GetSyncrdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldSyncrdyMask) != 0
}

// SetSyncrdy Synchronization Ready Interrupt Enable
//
// SetSyncrdy sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetSyncrdy() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldSyncrdyMask)
}

const (
	RegisterIntensetFieldMc0Shift = 4
	RegisterIntensetFieldMc0Mask  = 0x10
)

// GetMc0 Match or Capture Channel 0 Interrupt Enable
func (r *RegisterIntensetType) GetMc0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldMc0Mask) != 0
}

// SetMc0 Match or Capture Channel 0 Interrupt Enable
//
// SetMc0 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetMc0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldMc0Mask)
}

const (
	RegisterIntensetFieldMc1Shift = 5
	RegisterIntensetFieldMc1Mask  = 0x20
)

// GetMc1 Match or Capture Channel 1 Interrupt Enable
func (r *RegisterIntensetType) GetMc1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldMc1Mask) != 0
}

// SetMc1 Match or Capture Channel 1 Interrupt Enable
//
// SetMc1 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetMc1() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldMc1Mask)
}

// RegisterIntflagType Interrupt Flag Status and Clear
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
	RegisterIntflagFieldOvfShift = 0
	RegisterIntflagFieldOvfMask  = 0x1
)

// GetOvf Overflow
func (r *RegisterIntflagType) GetOvf() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldOvfMask) != 0
}

// ClearOvf Overflow
//
// ClearOvf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearOvf() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldOvfMask)
}

const (
	RegisterIntflagFieldErrShift = 1
	RegisterIntflagFieldErrMask  = 0x2
)

// GetErr Error
func (r *RegisterIntflagType) GetErr() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldErrMask) != 0
}

// ClearErr Error
//
// ClearErr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearErr() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldErrMask)
}

const (
	RegisterIntflagFieldSyncrdyShift = 3
	RegisterIntflagFieldSyncrdyMask  = 0x8
)

// GetSyncrdy Synchronization Ready
func (r *RegisterIntflagType) GetSyncrdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldSyncrdyMask) != 0
}

// ClearSyncrdy Synchronization Ready
//
// ClearSyncrdy clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearSyncrdy() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldSyncrdyMask)
}

const (
	RegisterIntflagFieldMc0Shift = 4
	RegisterIntflagFieldMc0Mask  = 0x10
)

// GetMc0 Match or Capture Channel 0
func (r *RegisterIntflagType) GetMc0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldMc0Mask) != 0
}

// ClearMc0 Match or Capture Channel 0
//
// ClearMc0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearMc0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldMc0Mask)
}

const (
	RegisterIntflagFieldMc1Shift = 5
	RegisterIntflagFieldMc1Mask  = 0x20
)

// GetMc1 Match or Capture Channel 1
func (r *RegisterIntflagType) GetMc1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldMc1Mask) != 0
}

// ClearMc1 Match or Capture Channel 1
//
// ClearMc1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearMc1() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldMc1Mask)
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
	RegisterStatusFieldStopShift = 3
	RegisterStatusFieldStopMask  = 0x8
)

// GetStop Stop
func (r *RegisterStatusType) GetStop() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusFieldStopMask) != 0
}

const (
	RegisterStatusFieldSlaveShift = 4
	RegisterStatusFieldSlaveMask  = 0x10
)

// GetSlave Slave
func (r *RegisterStatusType) GetSlave() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusFieldSlaveMask) != 0
}

const (
	RegisterStatusFieldSyncbusyShift = 7
	RegisterStatusFieldSyncbusyMask  = 0x80
)

// GetSyncbusy Synchronization Busy
func (r *RegisterStatusType) GetSyncbusy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusFieldSyncbusyMask) != 0
}

// RegisterCountType COUNT8 Counter Value
type RegisterCountType uint8

func (r *RegisterCountType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterCountType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterCountType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterCountType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterCountType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterCountFieldCountShift = 0
	RegisterCountFieldCountMask  = 0xff
)

// GetCount Counter Value
func (r *RegisterCountType) GetCount() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterCountFieldCountMask) >> RegisterCountFieldCountShift)
}

// SetCount Counter Value
func (r *RegisterCountType) SetCount(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterCountFieldCountMask)|(uint8(value)<<RegisterCountFieldCountShift))
}

// RegisterPerType COUNT8 Period Value
type RegisterPerType uint8

func (r *RegisterPerType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterPerType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterPerType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterPerType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterPerType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterPerFieldPerShift = 0
	RegisterPerFieldPerMask  = 0xff
)

// GetPer Period Value
func (r *RegisterPerType) GetPer() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterPerFieldPerMask) >> RegisterPerFieldPerShift)
}

// SetPer Period Value
func (r *RegisterPerType) SetPer(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterPerFieldPerMask)|(uint8(value)<<RegisterPerFieldPerShift))
}

// RegisterCcType COUNT8 Compare/Capture
type RegisterCcType uint8

func (r *RegisterCcType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterCcType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterCcType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterCcType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterCcType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterCcFieldCcShift = 0
	RegisterCcFieldCcMask  = 0xff
)

// GetCc Compare/Capture Value
func (r *RegisterCcType) GetCc() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterCcFieldCcMask) >> RegisterCcFieldCcShift)
}

// SetCc Compare/Capture Value
func (r *RegisterCcType) SetCc(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterCcFieldCcMask)|(uint8(value)<<RegisterCcFieldCcShift))
}
