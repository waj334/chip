//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package count8

import (
	"unsafe"
	"volatile"
)

var (
	Count80 = (*_count8)(unsafe.Pointer(uintptr(0x40003800)))
	Count81 = (*_count8)(unsafe.Pointer(uintptr(0x40003c00)))
	Count82 = (*_count8)(unsafe.Pointer(uintptr(0x4101a000)))
	Count83 = (*_count8)(unsafe.Pointer(uintptr(0x4101c000)))
	Count84 = (*_count8)(unsafe.Pointer(uintptr(0x42001400)))
	Count85 = (*_count8)(unsafe.Pointer(uintptr(0x42001800)))
	Count86 = (*_count8)(unsafe.Pointer(uintptr(0x43001400)))
	Count87 = (*_count8)(unsafe.Pointer(uintptr(0x43001800)))

	Instances = [8]*_count8{
		Count80,
		Count81,
		Count82,
		Count83,
		Count84,
		Count85,
		Count86,
		Count87,
	}
)

type _count8 struct {
	Ctrla    RegisterCtrlaType
	Ctrlbclr RegisterCtrlbclrType
	Ctrlbset RegisterCtrlbsetType
	Evctrl   RegisterEvctrlType
	Intenclr RegisterIntenclrType
	Intenset RegisterIntensetType
	Intflag  RegisterIntflagType
	Status   RegisterStatusType
	Wave     RegisterWaveType
	Drvctrl  RegisterDrvctrlType
	_        [1]byte
	Dbgctrl  RegisterDbgctrlType
	Syncbusy RegisterSyncbusyType
	Count    RegisterCountType
	_        [6]byte
	Per      RegisterPerType
	Cc       [2]RegisterCcType
	_        [17]byte
	Perbuf   RegisterPerbufType
	Ccbuf    [2]RegisterCcbufType
}

// RegisterCtrlaType Control A
type RegisterCtrlaType uint32

func (r *RegisterCtrlaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrlaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCtrlaType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1b330ffe)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrlaType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1b330ffe)&^mask)
}

func (r *RegisterCtrlaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrlaFieldSwrstShift = 0
	RegisterCtrlaFieldSwrstMask  = 0x1
)

// GetSwrst Software Reset
func (r *RegisterCtrlaType) GetSwrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldSwrstMask) != 0
}

// SetSwrst Software Reset
//
// SetSwrst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlaType) SetSwrst() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1b330ffe)|RegisterCtrlaFieldSwrstMask)
}

const (
	RegisterCtrlaFieldEnableShift = 1
	RegisterCtrlaFieldEnableMask  = 0x2
)

// GetEnable Enable
func (r *RegisterCtrlaType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldEnableMask) != 0
}

// SetEnable Enable
func (r *RegisterCtrlaType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1b330ffc)|RegisterCtrlaFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1b330ffc)&^RegisterCtrlaFieldEnableMask)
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

// GetMode Timer Counter Mode
func (r *RegisterCtrlaType) GetMode() RegisterCtrlaFieldModeEnumType {
	return RegisterCtrlaFieldModeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldModeMask) >> RegisterCtrlaFieldModeShift)
}

// SetMode Timer Counter Mode
func (r *RegisterCtrlaType) SetMode(value RegisterCtrlaFieldModeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1b330ff2)|(uint32(value)<<RegisterCtrlaFieldModeShift))
}

type RegisterCtrlaFieldPrescsyncEnumType uint8

const (
	// RegisterCtrlaFieldPrescsyncEnumGclk Reload or reset the counter on next generic clock
	RegisterCtrlaFieldPrescsyncEnumGclk RegisterCtrlaFieldPrescsyncEnumType = 0x0

	// RegisterCtrlaFieldPrescsyncEnumPresc Reload or reset the counter on next prescaler clock
	RegisterCtrlaFieldPrescsyncEnumPresc RegisterCtrlaFieldPrescsyncEnumType = 0x1

	// RegisterCtrlaFieldPrescsyncEnumResync Reload or reset the counter on next generic clock and reset the prescaler counter
	RegisterCtrlaFieldPrescsyncEnumResync RegisterCtrlaFieldPrescsyncEnumType = 0x2

	RegisterCtrlaFieldPrescsyncShift = 4
	RegisterCtrlaFieldPrescsyncMask  = 0x30
)

// GetPrescsync Prescaler and Counter Synchronization
func (r *RegisterCtrlaType) GetPrescsync() RegisterCtrlaFieldPrescsyncEnumType {
	return RegisterCtrlaFieldPrescsyncEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldPrescsyncMask) >> RegisterCtrlaFieldPrescsyncShift)
}

// SetPrescsync Prescaler and Counter Synchronization
func (r *RegisterCtrlaType) SetPrescsync(value RegisterCtrlaFieldPrescsyncEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1b330fce)|(uint32(value)<<RegisterCtrlaFieldPrescsyncShift))
}

const (
	RegisterCtrlaFieldRunstdbyShift = 6
	RegisterCtrlaFieldRunstdbyMask  = 0x40
)

// GetRunstdby Run during Standby
func (r *RegisterCtrlaType) GetRunstdby() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldRunstdbyMask) != 0
}

// SetRunstdby Run during Standby
func (r *RegisterCtrlaType) SetRunstdby(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1b330fbe)|RegisterCtrlaFieldRunstdbyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1b330fbe)&^RegisterCtrlaFieldRunstdbyMask)
	}
}

const (
	RegisterCtrlaFieldOndemandShift = 7
	RegisterCtrlaFieldOndemandMask  = 0x80
)

// GetOndemand Clock On Demand
func (r *RegisterCtrlaType) GetOndemand() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldOndemandMask) != 0
}

// SetOndemand Clock On Demand
func (r *RegisterCtrlaType) SetOndemand(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1b330f7e)|RegisterCtrlaFieldOndemandMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1b330f7e)&^RegisterCtrlaFieldOndemandMask)
	}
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
	return RegisterCtrlaFieldPrescalerEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldPrescalerMask) >> RegisterCtrlaFieldPrescalerShift)
}

// SetPrescaler Prescaler
func (r *RegisterCtrlaType) SetPrescaler(value RegisterCtrlaFieldPrescalerEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1b3308fe)|(uint32(value)<<RegisterCtrlaFieldPrescalerShift))
}

const (
	RegisterCtrlaFieldAlockShift = 11
	RegisterCtrlaFieldAlockMask  = 0x800
)

// GetAlock Auto Lock
func (r *RegisterCtrlaType) GetAlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldAlockMask) != 0
}

// SetAlock Auto Lock
func (r *RegisterCtrlaType) SetAlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1b3307fe)|RegisterCtrlaFieldAlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1b3307fe)&^RegisterCtrlaFieldAlockMask)
	}
}

const (
	RegisterCtrlaFieldCapten0Shift = 16
	RegisterCtrlaFieldCapten0Mask  = 0x10000
)

// GetCapten0 Capture Channel 0 Enable
func (r *RegisterCtrlaType) GetCapten0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldCapten0Mask) != 0
}

// SetCapten0 Capture Channel 0 Enable
func (r *RegisterCtrlaType) SetCapten0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1b320ffe)|RegisterCtrlaFieldCapten0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1b320ffe)&^RegisterCtrlaFieldCapten0Mask)
	}
}

const (
	RegisterCtrlaFieldCapten1Shift = 17
	RegisterCtrlaFieldCapten1Mask  = 0x20000
)

// GetCapten1 Capture Channel 1 Enable
func (r *RegisterCtrlaType) GetCapten1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldCapten1Mask) != 0
}

// SetCapten1 Capture Channel 1 Enable
func (r *RegisterCtrlaType) SetCapten1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1b310ffe)|RegisterCtrlaFieldCapten1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1b310ffe)&^RegisterCtrlaFieldCapten1Mask)
	}
}

const (
	RegisterCtrlaFieldCopen0Shift = 20
	RegisterCtrlaFieldCopen0Mask  = 0x100000
)

// GetCopen0 Capture On Pin 0 Enable
func (r *RegisterCtrlaType) GetCopen0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldCopen0Mask) != 0
}

// SetCopen0 Capture On Pin 0 Enable
func (r *RegisterCtrlaType) SetCopen0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1b230ffe)|RegisterCtrlaFieldCopen0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1b230ffe)&^RegisterCtrlaFieldCopen0Mask)
	}
}

const (
	RegisterCtrlaFieldCopen1Shift = 21
	RegisterCtrlaFieldCopen1Mask  = 0x200000
)

// GetCopen1 Capture On Pin 1 Enable
func (r *RegisterCtrlaType) GetCopen1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldCopen1Mask) != 0
}

// SetCopen1 Capture On Pin 1 Enable
func (r *RegisterCtrlaType) SetCopen1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1b130ffe)|RegisterCtrlaFieldCopen1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1b130ffe)&^RegisterCtrlaFieldCopen1Mask)
	}
}

type RegisterCtrlaFieldCaptmode0EnumType uint8

const (
	// RegisterCtrlaFieldCaptmode0EnumDefault Default capture
	RegisterCtrlaFieldCaptmode0EnumDefault RegisterCtrlaFieldCaptmode0EnumType = 0x0

	// RegisterCtrlaFieldCaptmode0EnumCaptmin Minimum capture
	RegisterCtrlaFieldCaptmode0EnumCaptmin RegisterCtrlaFieldCaptmode0EnumType = 0x1

	// RegisterCtrlaFieldCaptmode0EnumCaptmax Maximum capture
	RegisterCtrlaFieldCaptmode0EnumCaptmax RegisterCtrlaFieldCaptmode0EnumType = 0x2

	RegisterCtrlaFieldCaptmode0Shift = 24
	RegisterCtrlaFieldCaptmode0Mask  = 0x3000000
)

// GetCaptmode0 Capture Mode Channel 0
func (r *RegisterCtrlaType) GetCaptmode0() RegisterCtrlaFieldCaptmode0EnumType {
	return RegisterCtrlaFieldCaptmode0EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldCaptmode0Mask) >> RegisterCtrlaFieldCaptmode0Shift)
}

// SetCaptmode0 Capture Mode Channel 0
func (r *RegisterCtrlaType) SetCaptmode0(value RegisterCtrlaFieldCaptmode0EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x18330ffe)|(uint32(value)<<RegisterCtrlaFieldCaptmode0Shift))
}

type RegisterCtrlaFieldCaptmode1EnumType uint8

const (
	// RegisterCtrlaFieldCaptmode1EnumDefault Default capture
	RegisterCtrlaFieldCaptmode1EnumDefault RegisterCtrlaFieldCaptmode1EnumType = 0x0

	// RegisterCtrlaFieldCaptmode1EnumCaptmin Minimum capture
	RegisterCtrlaFieldCaptmode1EnumCaptmin RegisterCtrlaFieldCaptmode1EnumType = 0x1

	// RegisterCtrlaFieldCaptmode1EnumCaptmax Maximum capture
	RegisterCtrlaFieldCaptmode1EnumCaptmax RegisterCtrlaFieldCaptmode1EnumType = 0x2

	RegisterCtrlaFieldCaptmode1Shift = 27
	RegisterCtrlaFieldCaptmode1Mask  = 0x18000000
)

// GetCaptmode1 Capture mode Channel 1
func (r *RegisterCtrlaType) GetCaptmode1() RegisterCtrlaFieldCaptmode1EnumType {
	return RegisterCtrlaFieldCaptmode1EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlaFieldCaptmode1Mask) >> RegisterCtrlaFieldCaptmode1Shift)
}

// SetCaptmode1 Capture mode Channel 1
func (r *RegisterCtrlaType) SetCaptmode1(value RegisterCtrlaFieldCaptmode1EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3330ffe)|(uint32(value)<<RegisterCtrlaFieldCaptmode1Shift))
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
	RegisterCtrlbclrFieldLupdShift = 1
	RegisterCtrlbclrFieldLupdMask  = 0x2
)

// GetLupd Lock Update
func (r *RegisterCtrlbclrType) GetLupd() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbclrFieldLupdMask) != 0
}

// ClearLupd Lock Update
//
// ClearLupd clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlbclrType) ClearLupd() {
	volatile.StoreUint8((*uint8)(r), RegisterCtrlbclrFieldLupdMask)
}

const (
	RegisterCtrlbclrFieldOneshotShift = 2
	RegisterCtrlbclrFieldOneshotMask  = 0x4
)

// GetOneshot One-Shot on Counter
func (r *RegisterCtrlbclrType) GetOneshot() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbclrFieldOneshotMask) != 0
}

// ClearOneshot One-Shot on Counter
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

	// RegisterCtrlbclrFieldCmdEnumUpdate Force update of double-buffered register
	RegisterCtrlbclrFieldCmdEnumUpdate RegisterCtrlbclrFieldCmdEnumType = 0x3

	// RegisterCtrlbclrFieldCmdEnumReadsync Force a read synchronization of COUNT
	RegisterCtrlbclrFieldCmdEnumReadsync RegisterCtrlbclrFieldCmdEnumType = 0x4

	// RegisterCtrlbclrFieldCmdEnumDmaos One-shot DMA trigger
	RegisterCtrlbclrFieldCmdEnumDmaos RegisterCtrlbclrFieldCmdEnumType = 0x5

	RegisterCtrlbclrFieldCmdShift = 5
	RegisterCtrlbclrFieldCmdMask  = 0xe0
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
	RegisterCtrlbsetFieldLupdShift = 1
	RegisterCtrlbsetFieldLupdMask  = 0x2
)

// GetLupd Lock Update
func (r *RegisterCtrlbsetType) GetLupd() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbsetFieldLupdMask) != 0
}

// SetLupd Lock Update
//
// SetLupd sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlbsetType) SetLupd() {
	volatile.StoreUint8((*uint8)(r), RegisterCtrlbsetFieldLupdMask)
}

const (
	RegisterCtrlbsetFieldOneshotShift = 2
	RegisterCtrlbsetFieldOneshotMask  = 0x4
)

// GetOneshot One-Shot on Counter
func (r *RegisterCtrlbsetType) GetOneshot() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlbsetFieldOneshotMask) != 0
}

// SetOneshot One-Shot on Counter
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

	// RegisterCtrlbsetFieldCmdEnumUpdate Force update of double-buffered register
	RegisterCtrlbsetFieldCmdEnumUpdate RegisterCtrlbsetFieldCmdEnumType = 0x3

	// RegisterCtrlbsetFieldCmdEnumReadsync Force a read synchronization of COUNT
	RegisterCtrlbsetFieldCmdEnumReadsync RegisterCtrlbsetFieldCmdEnumType = 0x4

	// RegisterCtrlbsetFieldCmdEnumDmaos One-shot DMA trigger
	RegisterCtrlbsetFieldCmdEnumDmaos RegisterCtrlbsetFieldCmdEnumType = 0x5

	RegisterCtrlbsetFieldCmdShift = 5
	RegisterCtrlbsetFieldCmdMask  = 0xe0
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

	// RegisterEvctrlFieldEvactEnumStamp Time stamp capture
	RegisterEvctrlFieldEvactEnumStamp RegisterEvctrlFieldEvactEnumType = 0x4

	// RegisterEvctrlFieldEvactEnumPpw Period catured in CC0, pulse width in CC1
	RegisterEvctrlFieldEvactEnumPpw RegisterEvctrlFieldEvactEnumType = 0x5

	// RegisterEvctrlFieldEvactEnumPwp Period catured in CC1, pulse width in CC0
	RegisterEvctrlFieldEvactEnumPwp RegisterEvctrlFieldEvactEnumType = 0x6

	// RegisterEvctrlFieldEvactEnumPw Pulse width capture
	RegisterEvctrlFieldEvactEnumPw RegisterEvctrlFieldEvactEnumType = 0x7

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

// GetTcinv TC Event Input Polarity
func (r *RegisterEvctrlType) GetTcinv() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldTcinvMask) != 0
}

// SetTcinv TC Event Input Polarity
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

// GetTcei TC Event Enable
func (r *RegisterEvctrlType) GetTcei() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldTceiMask) != 0
}

// SetTcei TC Event Enable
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

// GetOvfeo Event Output Enable
func (r *RegisterEvctrlType) GetOvfeo() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldOvfeoMask) != 0
}

// SetOvfeo Event Output Enable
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

// GetMceo0 MC Event Output Enable 0
func (r *RegisterEvctrlType) GetMceo0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldMceo0Mask) != 0
}

// SetMceo0 MC Event Output Enable 0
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

// GetMceo1 MC Event Output Enable 1
func (r *RegisterEvctrlType) GetMceo1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterEvctrlFieldMceo1Mask) != 0
}

// SetMceo1 MC Event Output Enable 1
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

// GetOvf OVF Interrupt Disable
func (r *RegisterIntenclrType) GetOvf() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldOvfMask) != 0
}

// ClearOvf OVF Interrupt Disable
//
// ClearOvf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearOvf() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldOvfMask)
}

const (
	RegisterIntenclrFieldErrShift = 1
	RegisterIntenclrFieldErrMask  = 0x2
)

// GetErr ERR Interrupt Disable
func (r *RegisterIntenclrType) GetErr() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldErrMask) != 0
}

// ClearErr ERR Interrupt Disable
//
// ClearErr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearErr() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldErrMask)
}

const (
	RegisterIntenclrFieldMc0Shift = 4
	RegisterIntenclrFieldMc0Mask  = 0x10
)

// GetMc0 MC Interrupt Disable 0
func (r *RegisterIntenclrType) GetMc0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldMc0Mask) != 0
}

// ClearMc0 MC Interrupt Disable 0
//
// ClearMc0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearMc0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldMc0Mask)
}

const (
	RegisterIntenclrFieldMc1Shift = 5
	RegisterIntenclrFieldMc1Mask  = 0x20
)

// GetMc1 MC Interrupt Disable 1
func (r *RegisterIntenclrType) GetMc1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldMc1Mask) != 0
}

// ClearMc1 MC Interrupt Disable 1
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

// GetOvf OVF Interrupt Enable
func (r *RegisterIntensetType) GetOvf() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldOvfMask) != 0
}

// SetOvf OVF Interrupt Enable
//
// SetOvf sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetOvf() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldOvfMask)
}

const (
	RegisterIntensetFieldErrShift = 1
	RegisterIntensetFieldErrMask  = 0x2
)

// GetErr ERR Interrupt Enable
func (r *RegisterIntensetType) GetErr() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldErrMask) != 0
}

// SetErr ERR Interrupt Enable
//
// SetErr sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetErr() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldErrMask)
}

const (
	RegisterIntensetFieldMc0Shift = 4
	RegisterIntensetFieldMc0Mask  = 0x10
)

// GetMc0 MC Interrupt Enable 0
func (r *RegisterIntensetType) GetMc0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldMc0Mask) != 0
}

// SetMc0 MC Interrupt Enable 0
//
// SetMc0 sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetMc0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldMc0Mask)
}

const (
	RegisterIntensetFieldMc1Shift = 5
	RegisterIntensetFieldMc1Mask  = 0x20
)

// GetMc1 MC Interrupt Enable 1
func (r *RegisterIntensetType) GetMc1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldMc1Mask) != 0
}

// SetMc1 MC Interrupt Enable 1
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

// GetOvf OVF Interrupt Flag
func (r *RegisterIntflagType) GetOvf() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldOvfMask) != 0
}

// ClearOvf OVF Interrupt Flag
//
// ClearOvf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearOvf() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldOvfMask)
}

const (
	RegisterIntflagFieldErrShift = 1
	RegisterIntflagFieldErrMask  = 0x2
)

// GetErr ERR Interrupt Flag
func (r *RegisterIntflagType) GetErr() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldErrMask) != 0
}

// ClearErr ERR Interrupt Flag
//
// ClearErr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearErr() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldErrMask)
}

const (
	RegisterIntflagFieldMc0Shift = 4
	RegisterIntflagFieldMc0Mask  = 0x10
)

// GetMc0 MC Interrupt Flag 0
func (r *RegisterIntflagType) GetMc0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldMc0Mask) != 0
}

// ClearMc0 MC Interrupt Flag 0
//
// ClearMc0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearMc0() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldMc0Mask)
}

const (
	RegisterIntflagFieldMc1Shift = 5
	RegisterIntflagFieldMc1Mask  = 0x20
)

// GetMc1 MC Interrupt Flag 1
func (r *RegisterIntflagType) GetMc1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldMc1Mask) != 0
}

// ClearMc1 MC Interrupt Flag 1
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

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterStatusType) StoreBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterStatusType) ClearBits(mask uint8) {
	volatile.StoreUint8((*uint8)(r), 0)
}

func (r *RegisterStatusType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterStatusFieldStopShift = 0
	RegisterStatusFieldStopMask  = 0x1
)

// GetStop Stop Status Flag
func (r *RegisterStatusType) GetStop() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusFieldStopMask) != 0
}

const (
	RegisterStatusFieldSlaveShift = 1
	RegisterStatusFieldSlaveMask  = 0x2
)

// GetSlave Slave Status Flag
func (r *RegisterStatusType) GetSlave() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusFieldSlaveMask) != 0
}

const (
	RegisterStatusFieldPerbufvShift = 3
	RegisterStatusFieldPerbufvMask  = 0x8
)

// GetPerbufv Synchronization Busy Status
func (r *RegisterStatusType) GetPerbufv() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusFieldPerbufvMask) != 0
}

// ClearPerbufv Synchronization Busy Status
//
// ClearPerbufv clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearPerbufv() {
	volatile.StoreUint8((*uint8)(r), RegisterStatusFieldPerbufvMask)
}

const (
	RegisterStatusFieldCcbufv0Shift = 4
	RegisterStatusFieldCcbufv0Mask  = 0x10
)

// GetCcbufv0 Compare channel buffer 0 valid
func (r *RegisterStatusType) GetCcbufv0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusFieldCcbufv0Mask) != 0
}

// ClearCcbufv0 Compare channel buffer 0 valid
//
// ClearCcbufv0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearCcbufv0() {
	volatile.StoreUint8((*uint8)(r), RegisterStatusFieldCcbufv0Mask)
}

const (
	RegisterStatusFieldCcbufv1Shift = 5
	RegisterStatusFieldCcbufv1Mask  = 0x20
)

// GetCcbufv1 Compare channel buffer 1 valid
func (r *RegisterStatusType) GetCcbufv1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterStatusFieldCcbufv1Mask) != 0
}

// ClearCcbufv1 Compare channel buffer 1 valid
//
// ClearCcbufv1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStatusType) ClearCcbufv1() {
	volatile.StoreUint8((*uint8)(r), RegisterStatusFieldCcbufv1Mask)
}

// RegisterWaveType Waveform Generation Control
type RegisterWaveType uint8

func (r *RegisterWaveType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterWaveType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterWaveType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterWaveType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterWaveType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterWaveFieldWavegenEnumType uint8

const (
	// RegisterWaveFieldWavegenEnumNfrq Normal frequency
	RegisterWaveFieldWavegenEnumNfrq RegisterWaveFieldWavegenEnumType = 0x0

	// RegisterWaveFieldWavegenEnumMfrq Match frequency
	RegisterWaveFieldWavegenEnumMfrq RegisterWaveFieldWavegenEnumType = 0x1

	// RegisterWaveFieldWavegenEnumNpwm Normal PWM
	RegisterWaveFieldWavegenEnumNpwm RegisterWaveFieldWavegenEnumType = 0x2

	// RegisterWaveFieldWavegenEnumMpwm Match PWM
	RegisterWaveFieldWavegenEnumMpwm RegisterWaveFieldWavegenEnumType = 0x3

	RegisterWaveFieldWavegenShift = 0
	RegisterWaveFieldWavegenMask  = 0x3
)

// GetWavegen Waveform Generation Mode
func (r *RegisterWaveType) GetWavegen() RegisterWaveFieldWavegenEnumType {
	return RegisterWaveFieldWavegenEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterWaveFieldWavegenMask) >> RegisterWaveFieldWavegenShift)
}

// SetWavegen Waveform Generation Mode
func (r *RegisterWaveType) SetWavegen(value RegisterWaveFieldWavegenEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterWaveFieldWavegenMask)|(uint8(value)<<RegisterWaveFieldWavegenShift))
}

// RegisterDrvctrlType Control C
type RegisterDrvctrlType uint8

func (r *RegisterDrvctrlType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterDrvctrlType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterDrvctrlType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterDrvctrlType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterDrvctrlType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterDrvctrlFieldInven0Shift = 0
	RegisterDrvctrlFieldInven0Mask  = 0x1
)

// GetInven0 Output Waveform Invert Enable 0
func (r *RegisterDrvctrlType) GetInven0() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDrvctrlFieldInven0Mask) != 0
}

// SetInven0 Output Waveform Invert Enable 0
func (r *RegisterDrvctrlType) SetInven0(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDrvctrlFieldInven0Mask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDrvctrlFieldInven0Mask)
	}
}

const (
	RegisterDrvctrlFieldInven1Shift = 1
	RegisterDrvctrlFieldInven1Mask  = 0x2
)

// GetInven1 Output Waveform Invert Enable 1
func (r *RegisterDrvctrlType) GetInven1() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDrvctrlFieldInven1Mask) != 0
}

// SetInven1 Output Waveform Invert Enable 1
func (r *RegisterDrvctrlType) SetInven1(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDrvctrlFieldInven1Mask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDrvctrlFieldInven1Mask)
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

// GetDbgrun Run During Debug
func (r *RegisterDbgctrlType) GetDbgrun() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterDbgctrlFieldDbgrunMask) != 0
}

// SetDbgrun Run During Debug
func (r *RegisterDbgctrlType) SetDbgrun(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterDbgctrlFieldDbgrunMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterDbgctrlFieldDbgrunMask)
	}
}

// RegisterSyncbusyType Synchronization Status
type RegisterSyncbusyType uint32

func (r *RegisterSyncbusyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSyncbusyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSyncbusyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSyncbusyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSyncbusyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSyncbusyFieldSwrstShift = 0
	RegisterSyncbusyFieldSwrstMask  = 0x1
)

// GetSwrst swrst
func (r *RegisterSyncbusyType) GetSwrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldSwrstMask) != 0
}

const (
	RegisterSyncbusyFieldEnableShift = 1
	RegisterSyncbusyFieldEnableMask  = 0x2
)

// GetEnable enable
func (r *RegisterSyncbusyType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldEnableMask) != 0
}

const (
	RegisterSyncbusyFieldCtrlbShift = 2
	RegisterSyncbusyFieldCtrlbMask  = 0x4
)

// GetCtrlb CTRLB
func (r *RegisterSyncbusyType) GetCtrlb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldCtrlbMask) != 0
}

const (
	RegisterSyncbusyFieldStatusShift = 3
	RegisterSyncbusyFieldStatusMask  = 0x8
)

// GetStatus STATUS
func (r *RegisterSyncbusyType) GetStatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldStatusMask) != 0
}

const (
	RegisterSyncbusyFieldCountShift = 4
	RegisterSyncbusyFieldCountMask  = 0x10
)

// GetCount Counter
func (r *RegisterSyncbusyType) GetCount() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldCountMask) != 0
}

const (
	RegisterSyncbusyFieldPerShift = 5
	RegisterSyncbusyFieldPerMask  = 0x20
)

// GetPer Period
func (r *RegisterSyncbusyType) GetPer() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldPerMask) != 0
}

const (
	RegisterSyncbusyFieldCc0Shift = 6
	RegisterSyncbusyFieldCc0Mask  = 0x40
)

// GetCc0 Compare Channel 0
func (r *RegisterSyncbusyType) GetCc0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldCc0Mask) != 0
}

const (
	RegisterSyncbusyFieldCc1Shift = 7
	RegisterSyncbusyFieldCc1Mask  = 0x80
)

// GetCc1 Compare Channel 1
func (r *RegisterSyncbusyType) GetCc1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyncbusyFieldCc1Mask) != 0
}

// RegisterCountType COUNT8 Count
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

// RegisterPerType COUNT8 Period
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

// RegisterCcType COUNT8 Compare and Capture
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

// GetCc Counter/Compare Value
func (r *RegisterCcType) GetCc() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterCcFieldCcMask) >> RegisterCcFieldCcShift)
}

// SetCc Counter/Compare Value
func (r *RegisterCcType) SetCc(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterCcFieldCcMask)|(uint8(value)<<RegisterCcFieldCcShift))
}

// RegisterPerbufType COUNT8 Period Buffer
type RegisterPerbufType uint8

func (r *RegisterPerbufType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterPerbufType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterPerbufType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterPerbufType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterPerbufType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterPerbufFieldPerbufShift = 0
	RegisterPerbufFieldPerbufMask  = 0xff
)

// GetPerbuf Period Buffer Value
func (r *RegisterPerbufType) GetPerbuf() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterPerbufFieldPerbufMask) >> RegisterPerbufFieldPerbufShift)
}

// SetPerbuf Period Buffer Value
func (r *RegisterPerbufType) SetPerbuf(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterPerbufFieldPerbufMask)|(uint8(value)<<RegisterPerbufFieldPerbufShift))
}

// RegisterCcbufType COUNT8 Compare and Capture Buffer
type RegisterCcbufType uint8

func (r *RegisterCcbufType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterCcbufType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterCcbufType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterCcbufType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterCcbufType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterCcbufFieldCcbufShift = 0
	RegisterCcbufFieldCcbufMask  = 0xff
)

// GetCcbuf Counter/Compare Buffer Value
func (r *RegisterCcbufType) GetCcbuf() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterCcbufFieldCcbufMask) >> RegisterCcbufFieldCcbufShift)
}

// SetCcbuf Counter/Compare Buffer Value
func (r *RegisterCcbufType) SetCcbuf(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterCcbufFieldCcbufMask)|(uint8(value)<<RegisterCcbufFieldCcbufShift))
}
