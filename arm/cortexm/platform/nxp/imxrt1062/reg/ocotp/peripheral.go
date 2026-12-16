//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package ocotp

import (
	"unsafe"
	"volatile"
)

var (
	Ocotp = (*_ocotp)(unsafe.Pointer(uintptr(0x401f4000)))
)

type _ocotp struct {
	Ctrl         RegisterCtrlType
	Ctrlset      RegisterCtrlsetType
	Ctrlclr      RegisterCtrlclrType
	Ctrltog      RegisterCtrltogType
	Timing       RegisterTimingType
	_            [12]byte
	Data         RegisterDataType
	_            [12]byte
	Readctrl     RegisterReadctrlType
	_            [12]byte
	Readfusedata RegisterReadfusedataType
	_            [12]byte
	Swsticky     RegisterSwstickyType
	_            [12]byte
	Scs          RegisterScsType
	Scsset       RegisterScssetType
	Scsclr       RegisterScsclrType
	Scstog       RegisterScstogType
	Crcaddr      RegisterCrcaddrType
	_            [12]byte
	Crcvalue     RegisterCrcvalueType
	_            [12]byte
	Version      RegisterVersionType
	_            [108]byte
	Timing2      RegisterTiming2Type
	_            [764]byte
	Lock         RegisterLockType
	_            [12]byte
	Cfg0         RegisterCfg0Type
	_            [12]byte
	Cfg1         RegisterCfg1Type
	_            [12]byte
	Cfg2         RegisterCfg2Type
	_            [12]byte
	Cfg3         RegisterCfg3Type
	_            [12]byte
	Cfg4         RegisterCfg4Type
	_            [12]byte
	Cfg5         RegisterCfg5Type
	_            [12]byte
	Cfg6         RegisterCfg6Type
	_            [12]byte
	Mem0         RegisterMem0Type
	_            [12]byte
	Mem1         RegisterMem1Type
	_            [12]byte
	Mem2         RegisterMem2Type
	_            [12]byte
	Mem3         RegisterMem3Type
	_            [12]byte
	Mem4         RegisterMem4Type
	_            [12]byte
	Ana0         RegisterAna0Type
	_            [12]byte
	Ana1         RegisterAna1Type
	_            [12]byte
	Ana2         RegisterAna2Type
	_            [12]byte
	Otpmk0       RegisterOtpmk0Type
	_            [12]byte
	Otpmk1       RegisterOtpmk1Type
	_            [12]byte
	Otpmk2       RegisterOtpmk2Type
	_            [12]byte
	Otpmk3       RegisterOtpmk3Type
	_            [12]byte
	Otpmk4       RegisterOtpmk4Type
	_            [12]byte
	Otpmk5       RegisterOtpmk5Type
	_            [12]byte
	Otpmk6       RegisterOtpmk6Type
	_            [12]byte
	Otpmk7       RegisterOtpmk7Type
	_            [12]byte
	Srk0         RegisterSrk0Type
	_            [12]byte
	Srk1         RegisterSrk1Type
	_            [12]byte
	Srk2         RegisterSrk2Type
	_            [12]byte
	Srk3         RegisterSrk3Type
	_            [12]byte
	Srk4         RegisterSrk4Type
	_            [12]byte
	Srk5         RegisterSrk5Type
	_            [12]byte
	Srk6         RegisterSrk6Type
	_            [12]byte
	Srk7         RegisterSrk7Type
	_            [12]byte
	Sjcresp0     RegisterSjcresp0Type
	_            [12]byte
	Sjcresp1     RegisterSjcresp1Type
	_            [12]byte
	Mac0         RegisterMac0Type
	_            [12]byte
	Mac1         RegisterMac1Type
	_            [12]byte
	Mac2         RegisterMac2Type
	_            [12]byte
	Otpmkcrc32   RegisterOtpmkcrc32Type
	_            [12]byte
	Gp1          RegisterGp1Type
	_            [12]byte
	Gp2          RegisterGp2Type
	_            [12]byte
	Swgp1        RegisterSwgp1Type
	_            [12]byte
	Swgp20       RegisterSwgp20Type
	_            [12]byte
	Swgp21       RegisterSwgp21Type
	_            [12]byte
	Swgp22       RegisterSwgp22Type
	_            [12]byte
	Swgp23       RegisterSwgp23Type
	_            [12]byte
	Miscconf0    RegisterMiscconf0Type
	_            [12]byte
	Miscconf1    RegisterMiscconf1Type
	_            [12]byte
	Srkrevoke    RegisterSrkrevokeType
	_            [268]byte
	Rompatch0    RegisterRompatch0Type
	_            [12]byte
	Rompatch1    RegisterRompatch1Type
	_            [12]byte
	Rompatch2    RegisterRompatch2Type
	_            [12]byte
	Rompatch3    RegisterRompatch3Type
	_            [12]byte
	Rompatch4    RegisterRompatch4Type
	_            [12]byte
	Rompatch5    RegisterRompatch5Type
	_            [12]byte
	Rompatch6    RegisterRompatch6Type
	_            [12]byte
	Rompatch7    RegisterRompatch7Type
	_            [12]byte
	Gp30         RegisterGp30Type
	_            [12]byte
	Gp31         RegisterGp31Type
	_            [12]byte
	Gp32         RegisterGp32Type
	_            [12]byte
	Gp33         RegisterGp33Type
	_            [12]byte
	Gp40         RegisterGp40Type
	_            [12]byte
	Gp41         RegisterGp41Type
	_            [12]byte
	Gp42         RegisterGp42Type
	_            [12]byte
	Gp43         RegisterGp43Type
}

// RegisterCtrlType OTP Controller Control Register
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
	RegisterCtrlFieldAddrShift = 0
	RegisterCtrlFieldAddrMask  = 0x3f
)

// GetAddr ADDR
func (r *RegisterCtrlType) GetAddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldAddrMask) >> RegisterCtrlFieldAddrShift)
}

// SetAddr ADDR
func (r *RegisterCtrlType) SetAddr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldAddrMask)|(uint32(value)<<RegisterCtrlFieldAddrShift))
}

const (
	RegisterCtrlFieldRsvd0Shift = 6
	RegisterCtrlFieldRsvd0Mask  = 0xc0
)

// GetRsvd0 RSVD0
func (r *RegisterCtrlType) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldRsvd0Mask) >> RegisterCtrlFieldRsvd0Shift)
}

const (
	RegisterCtrlFieldBusyShift = 8
	RegisterCtrlFieldBusyMask  = 0x100
)

// GetBusy BUSY
func (r *RegisterCtrlType) GetBusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldBusyMask) != 0
}

const (
	RegisterCtrlFieldErrorShift = 9
	RegisterCtrlFieldErrorMask  = 0x200
)

// GetError ERROR
func (r *RegisterCtrlType) GetError() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldErrorMask) != 0
}

// SetError ERROR
func (r *RegisterCtrlType) SetError(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldErrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldErrorMask)
	}
}

const (
	RegisterCtrlFieldReloadshadowsShift = 10
	RegisterCtrlFieldReloadshadowsMask  = 0x400
)

// GetReloadshadows RELOAD_SHADOWS
func (r *RegisterCtrlType) GetReloadshadows() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldReloadshadowsMask) != 0
}

// SetReloadshadows RELOAD_SHADOWS
func (r *RegisterCtrlType) SetReloadshadows(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldReloadshadowsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldReloadshadowsMask)
	}
}

const (
	RegisterCtrlFieldCrctestShift = 11
	RegisterCtrlFieldCrctestMask  = 0x800
)

// GetCrctest CRC_TEST
func (r *RegisterCtrlType) GetCrctest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCrctestMask) != 0
}

// SetCrctest CRC_TEST
func (r *RegisterCtrlType) SetCrctest(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldCrctestMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldCrctestMask)
	}
}

const (
	RegisterCtrlFieldCrcfailShift = 12
	RegisterCtrlFieldCrcfailMask  = 0x1000
)

// GetCrcfail CRC_FAIL
func (r *RegisterCtrlType) GetCrcfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCrcfailMask) != 0
}

// SetCrcfail CRC_FAIL
func (r *RegisterCtrlType) SetCrcfail(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldCrcfailMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldCrcfailMask)
	}
}

const (
	RegisterCtrlFieldRsvd1Shift = 13
	RegisterCtrlFieldRsvd1Mask  = 0xe000
)

// GetRsvd1 RSVD1
func (r *RegisterCtrlType) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldRsvd1Mask) >> RegisterCtrlFieldRsvd1Shift)
}

type RegisterCtrlFieldWr_unlockEnumType uint16

const (
	// RegisterCtrlFieldWrunlockEnumKey Key needed to unlock HW_OCOTP_DATA register.
	RegisterCtrlFieldWrunlockEnumKey RegisterCtrlFieldWr_unlockEnumType = 0x3e77

	RegisterCtrlFieldWrunlockShift = 16
	RegisterCtrlFieldWrunlockMask  = 0xffff0000
)

// GetWrunlock WR_UNLOCK
func (r *RegisterCtrlType) GetWrunlock() RegisterCtrlFieldWr_unlockEnumType {
	return RegisterCtrlFieldWr_unlockEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldWrunlockMask) >> RegisterCtrlFieldWrunlockShift)
}

// SetWrunlock WR_UNLOCK
func (r *RegisterCtrlType) SetWrunlock(value RegisterCtrlFieldWr_unlockEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldWrunlockMask)|(uint32(value)<<RegisterCtrlFieldWrunlockShift))
}

// RegisterCtrlsetType OTP Controller Control Register
type RegisterCtrlsetType uint32

func (r *RegisterCtrlsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrlsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCtrlsetType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrlsetType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterCtrlsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrlsetFieldAddrShift = 0
	RegisterCtrlsetFieldAddrMask  = 0x3f
)

// GetAddr ADDR
func (r *RegisterCtrlsetType) GetAddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldAddrMask) >> RegisterCtrlsetFieldAddrShift)
}

// SetAddr ADDR
//
// SetAddr sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCtrlsetType) SetAddr(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterCtrlsetFieldAddrShift) & RegisterCtrlsetFieldAddrMask))
}

const (
	RegisterCtrlsetFieldRsvd0Shift = 6
	RegisterCtrlsetFieldRsvd0Mask  = 0xc0
)

// GetRsvd0 RSVD0
func (r *RegisterCtrlsetType) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldRsvd0Mask) >> RegisterCtrlsetFieldRsvd0Shift)
}

const (
	RegisterCtrlsetFieldBusyShift = 8
	RegisterCtrlsetFieldBusyMask  = 0x100
)

// GetBusy BUSY
func (r *RegisterCtrlsetType) GetBusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldBusyMask) != 0
}

const (
	RegisterCtrlsetFieldErrorShift = 9
	RegisterCtrlsetFieldErrorMask  = 0x200
)

// GetError ERROR
func (r *RegisterCtrlsetType) GetError() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldErrorMask) != 0
}

// SetError ERROR
//
// SetError sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlsetType) SetError() {
	volatile.StoreUint32((*uint32)(r), RegisterCtrlsetFieldErrorMask)
}

const (
	RegisterCtrlsetFieldReloadshadowsShift = 10
	RegisterCtrlsetFieldReloadshadowsMask  = 0x400
)

// GetReloadshadows RELOAD_SHADOWS
func (r *RegisterCtrlsetType) GetReloadshadows() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldReloadshadowsMask) != 0
}

// SetReloadshadows RELOAD_SHADOWS
//
// SetReloadshadows sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlsetType) SetReloadshadows() {
	volatile.StoreUint32((*uint32)(r), RegisterCtrlsetFieldReloadshadowsMask)
}

const (
	RegisterCtrlsetFieldCrctestShift = 11
	RegisterCtrlsetFieldCrctestMask  = 0x800
)

// GetCrctest CRC_TEST
func (r *RegisterCtrlsetType) GetCrctest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldCrctestMask) != 0
}

// SetCrctest CRC_TEST
//
// SetCrctest sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlsetType) SetCrctest() {
	volatile.StoreUint32((*uint32)(r), RegisterCtrlsetFieldCrctestMask)
}

const (
	RegisterCtrlsetFieldCrcfailShift = 12
	RegisterCtrlsetFieldCrcfailMask  = 0x1000
)

// GetCrcfail CRC_FAIL
func (r *RegisterCtrlsetType) GetCrcfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldCrcfailMask) != 0
}

// SetCrcfail CRC_FAIL
//
// SetCrcfail sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlsetType) SetCrcfail() {
	volatile.StoreUint32((*uint32)(r), RegisterCtrlsetFieldCrcfailMask)
}

const (
	RegisterCtrlsetFieldRsvd1Shift = 13
	RegisterCtrlsetFieldRsvd1Mask  = 0xe000
)

// GetRsvd1 RSVD1
func (r *RegisterCtrlsetType) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldRsvd1Mask) >> RegisterCtrlsetFieldRsvd1Shift)
}

const (
	RegisterCtrlsetFieldWrunlockShift = 16
	RegisterCtrlsetFieldWrunlockMask  = 0xffff0000
)

// GetWrunlock WR_UNLOCK
func (r *RegisterCtrlsetType) GetWrunlock() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldWrunlockMask) >> RegisterCtrlsetFieldWrunlockShift)
}

// SetWrunlock WR_UNLOCK
//
// SetWrunlock sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCtrlsetType) SetWrunlock(bits uint16) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterCtrlsetFieldWrunlockShift) & RegisterCtrlsetFieldWrunlockMask))
}

// RegisterCtrlclrType OTP Controller Control Register
type RegisterCtrlclrType uint32

func (r *RegisterCtrlclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrlclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCtrlclrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrlclrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterCtrlclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrlclrFieldAddrShift = 0
	RegisterCtrlclrFieldAddrMask  = 0x3f
)

// GetAddr ADDR
func (r *RegisterCtrlclrType) GetAddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldAddrMask) >> RegisterCtrlclrFieldAddrShift)
}

// ClearAddr ADDR
//
// ClearAddr clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCtrlclrType) ClearAddr(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterCtrlclrFieldAddrShift) & RegisterCtrlclrFieldAddrMask))
}

const (
	RegisterCtrlclrFieldRsvd0Shift = 6
	RegisterCtrlclrFieldRsvd0Mask  = 0xc0
)

// GetRsvd0 RSVD0
func (r *RegisterCtrlclrType) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldRsvd0Mask) >> RegisterCtrlclrFieldRsvd0Shift)
}

const (
	RegisterCtrlclrFieldBusyShift = 8
	RegisterCtrlclrFieldBusyMask  = 0x100
)

// GetBusy BUSY
func (r *RegisterCtrlclrType) GetBusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldBusyMask) != 0
}

const (
	RegisterCtrlclrFieldErrorShift = 9
	RegisterCtrlclrFieldErrorMask  = 0x200
)

// GetError ERROR
func (r *RegisterCtrlclrType) GetError() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldErrorMask) != 0
}

// ClearError ERROR
//
// ClearError clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlclrType) ClearError() {
	volatile.StoreUint32((*uint32)(r), RegisterCtrlclrFieldErrorMask)
}

const (
	RegisterCtrlclrFieldReloadshadowsShift = 10
	RegisterCtrlclrFieldReloadshadowsMask  = 0x400
)

// GetReloadshadows RELOAD_SHADOWS
func (r *RegisterCtrlclrType) GetReloadshadows() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldReloadshadowsMask) != 0
}

// ClearReloadshadows RELOAD_SHADOWS
//
// ClearReloadshadows clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlclrType) ClearReloadshadows() {
	volatile.StoreUint32((*uint32)(r), RegisterCtrlclrFieldReloadshadowsMask)
}

const (
	RegisterCtrlclrFieldCrctestShift = 11
	RegisterCtrlclrFieldCrctestMask  = 0x800
)

// GetCrctest CRC_TEST
func (r *RegisterCtrlclrType) GetCrctest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldCrctestMask) != 0
}

// ClearCrctest CRC_TEST
//
// ClearCrctest clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlclrType) ClearCrctest() {
	volatile.StoreUint32((*uint32)(r), RegisterCtrlclrFieldCrctestMask)
}

const (
	RegisterCtrlclrFieldCrcfailShift = 12
	RegisterCtrlclrFieldCrcfailMask  = 0x1000
)

// GetCrcfail CRC_FAIL
func (r *RegisterCtrlclrType) GetCrcfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldCrcfailMask) != 0
}

// ClearCrcfail CRC_FAIL
//
// ClearCrcfail clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrlclrType) ClearCrcfail() {
	volatile.StoreUint32((*uint32)(r), RegisterCtrlclrFieldCrcfailMask)
}

const (
	RegisterCtrlclrFieldRsvd1Shift = 13
	RegisterCtrlclrFieldRsvd1Mask  = 0xe000
)

// GetRsvd1 RSVD1
func (r *RegisterCtrlclrType) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldRsvd1Mask) >> RegisterCtrlclrFieldRsvd1Shift)
}

const (
	RegisterCtrlclrFieldWrunlockShift = 16
	RegisterCtrlclrFieldWrunlockMask  = 0xffff0000
)

// GetWrunlock WR_UNLOCK
func (r *RegisterCtrlclrType) GetWrunlock() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldWrunlockMask) >> RegisterCtrlclrFieldWrunlockShift)
}

// ClearWrunlock WR_UNLOCK
//
// ClearWrunlock clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCtrlclrType) ClearWrunlock(bits uint16) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterCtrlclrFieldWrunlockShift) & RegisterCtrlclrFieldWrunlockMask))
}

// RegisterCtrltogType OTP Controller Control Register
type RegisterCtrltogType uint32

func (r *RegisterCtrltogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrltogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCtrltogType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCtrltogType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterCtrltogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrltogFieldAddrShift = 0
	RegisterCtrltogFieldAddrMask  = 0x3f
)

// GetAddr ADDR
func (r *RegisterCtrltogType) GetAddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldAddrMask) >> RegisterCtrltogFieldAddrShift)
}

// ToggleAddr ADDR
//
// ToggleAddr toggles the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCtrltogType) ToggleAddr(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterCtrltogFieldAddrShift) & RegisterCtrltogFieldAddrMask))
}

const (
	RegisterCtrltogFieldRsvd0Shift = 6
	RegisterCtrltogFieldRsvd0Mask  = 0xc0
)

// GetRsvd0 RSVD0
func (r *RegisterCtrltogType) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldRsvd0Mask) >> RegisterCtrltogFieldRsvd0Shift)
}

const (
	RegisterCtrltogFieldBusyShift = 8
	RegisterCtrltogFieldBusyMask  = 0x100
)

// GetBusy BUSY
func (r *RegisterCtrltogType) GetBusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldBusyMask) != 0
}

const (
	RegisterCtrltogFieldErrorShift = 9
	RegisterCtrltogFieldErrorMask  = 0x200
)

// GetError ERROR
func (r *RegisterCtrltogType) GetError() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldErrorMask) != 0
}

// ToggleError ERROR
//
// ToggleError toggles the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrltogType) ToggleError() {
	volatile.StoreUint32((*uint32)(r), RegisterCtrltogFieldErrorMask)
}

const (
	RegisterCtrltogFieldReloadshadowsShift = 10
	RegisterCtrltogFieldReloadshadowsMask  = 0x400
)

// GetReloadshadows RELOAD_SHADOWS
func (r *RegisterCtrltogType) GetReloadshadows() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldReloadshadowsMask) != 0
}

// ToggleReloadshadows RELOAD_SHADOWS
//
// ToggleReloadshadows toggles the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrltogType) ToggleReloadshadows() {
	volatile.StoreUint32((*uint32)(r), RegisterCtrltogFieldReloadshadowsMask)
}

const (
	RegisterCtrltogFieldCrctestShift = 11
	RegisterCtrltogFieldCrctestMask  = 0x800
)

// GetCrctest CRC_TEST
func (r *RegisterCtrltogType) GetCrctest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldCrctestMask) != 0
}

// ToggleCrctest CRC_TEST
//
// ToggleCrctest toggles the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrltogType) ToggleCrctest() {
	volatile.StoreUint32((*uint32)(r), RegisterCtrltogFieldCrctestMask)
}

const (
	RegisterCtrltogFieldCrcfailShift = 12
	RegisterCtrltogFieldCrcfailMask  = 0x1000
)

// GetCrcfail CRC_FAIL
func (r *RegisterCtrltogType) GetCrcfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldCrcfailMask) != 0
}

// ToggleCrcfail CRC_FAIL
//
// ToggleCrcfail toggles the field, leaving the other action fields of the register as they are.
func (r *RegisterCtrltogType) ToggleCrcfail() {
	volatile.StoreUint32((*uint32)(r), RegisterCtrltogFieldCrcfailMask)
}

const (
	RegisterCtrltogFieldRsvd1Shift = 13
	RegisterCtrltogFieldRsvd1Mask  = 0xe000
)

// GetRsvd1 RSVD1
func (r *RegisterCtrltogType) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldRsvd1Mask) >> RegisterCtrltogFieldRsvd1Shift)
}

const (
	RegisterCtrltogFieldWrunlockShift = 16
	RegisterCtrltogFieldWrunlockMask  = 0xffff0000
)

// GetWrunlock WR_UNLOCK
func (r *RegisterCtrltogType) GetWrunlock() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldWrunlockMask) >> RegisterCtrltogFieldWrunlockShift)
}

// ToggleWrunlock WR_UNLOCK
//
// ToggleWrunlock toggles the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCtrltogType) ToggleWrunlock(bits uint16) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterCtrltogFieldWrunlockShift) & RegisterCtrltogFieldWrunlockMask))
}

// RegisterTimingType OTP Controller Timing Register
type RegisterTimingType uint32

func (r *RegisterTimingType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimingType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimingType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimingType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimingType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimingFieldStrobeprogShift = 0
	RegisterTimingFieldStrobeprogMask  = 0xfff
)

// GetStrobeprog STROBE_PROG
func (r *RegisterTimingType) GetStrobeprog() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldStrobeprogMask) >> RegisterTimingFieldStrobeprogShift)
}

// SetStrobeprog STROBE_PROG
func (r *RegisterTimingType) SetStrobeprog(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimingFieldStrobeprogMask)|(uint32(value)<<RegisterTimingFieldStrobeprogShift))
}

const (
	RegisterTimingFieldRelaxShift = 12
	RegisterTimingFieldRelaxMask  = 0xf000
)

// GetRelax RELAX
func (r *RegisterTimingType) GetRelax() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldRelaxMask) >> RegisterTimingFieldRelaxShift)
}

// SetRelax RELAX
func (r *RegisterTimingType) SetRelax(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimingFieldRelaxMask)|(uint32(value)<<RegisterTimingFieldRelaxShift))
}

const (
	RegisterTimingFieldStrobereadShift = 16
	RegisterTimingFieldStrobereadMask  = 0x3f0000
)

// GetStroberead STROBE_READ
func (r *RegisterTimingType) GetStroberead() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldStrobereadMask) >> RegisterTimingFieldStrobereadShift)
}

// SetStroberead STROBE_READ
func (r *RegisterTimingType) SetStroberead(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimingFieldStrobereadMask)|(uint32(value)<<RegisterTimingFieldStrobereadShift))
}

const (
	RegisterTimingFieldWaitShift = 22
	RegisterTimingFieldWaitMask  = 0xfc00000
)

// GetWait WAIT
func (r *RegisterTimingType) GetWait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldWaitMask) >> RegisterTimingFieldWaitShift)
}

// SetWait WAIT
func (r *RegisterTimingType) SetWait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimingFieldWaitMask)|(uint32(value)<<RegisterTimingFieldWaitShift))
}

const (
	RegisterTimingFieldRsrvd0Shift = 28
	RegisterTimingFieldRsrvd0Mask  = 0xf0000000
)

// GetRsrvd0 RSRVD0
func (r *RegisterTimingType) GetRsrvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimingFieldRsrvd0Mask) >> RegisterTimingFieldRsrvd0Shift)
}

// RegisterDataType OTP Controller Write Data Register
type RegisterDataType uint32

func (r *RegisterDataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDataFieldDataShift = 0
	RegisterDataFieldDataMask  = 0xffffffff
)

// GetData DATA
func (r *RegisterDataType) GetData() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDataFieldDataMask) >> RegisterDataFieldDataShift)
}

// SetData DATA
func (r *RegisterDataType) SetData(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDataFieldDataMask)|(uint32(value)<<RegisterDataFieldDataShift))
}

// RegisterReadctrlType OTP Controller Write Data Register
type RegisterReadctrlType uint32

func (r *RegisterReadctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterReadctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterReadctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterReadctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterReadctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterReadctrlFieldReadfuseShift = 0
	RegisterReadctrlFieldReadfuseMask  = 0x1
)

// GetReadfuse READ_FUSE
func (r *RegisterReadctrlType) GetReadfuse() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReadctrlFieldReadfuseMask) != 0
}

// SetReadfuse READ_FUSE
func (r *RegisterReadctrlType) SetReadfuse(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReadctrlFieldReadfuseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReadctrlFieldReadfuseMask)
	}
}

const (
	RegisterReadctrlFieldRsvd0Shift = 1
	RegisterReadctrlFieldRsvd0Mask  = 0xfffffffe
)

// GetRsvd0 RSVD0
func (r *RegisterReadctrlType) GetRsvd0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterReadctrlFieldRsvd0Mask) >> RegisterReadctrlFieldRsvd0Shift)
}

// RegisterReadfusedataType OTP Controller Read Data Register
type RegisterReadfusedataType uint32

func (r *RegisterReadfusedataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterReadfusedataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterReadfusedataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterReadfusedataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterReadfusedataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterReadfusedataFieldDataShift = 0
	RegisterReadfusedataFieldDataMask  = 0xffffffff
)

// GetData DATA
func (r *RegisterReadfusedataType) GetData() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterReadfusedataFieldDataMask) >> RegisterReadfusedataFieldDataShift)
}

// SetData DATA
func (r *RegisterReadfusedataType) SetData(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReadfusedataFieldDataMask)|(uint32(value)<<RegisterReadfusedataFieldDataShift))
}

// RegisterSwstickyType Sticky bit Register
type RegisterSwstickyType uint32

func (r *RegisterSwstickyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwstickyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwstickyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwstickyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwstickyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSwstickyFieldBlockdtcpkeyShift = 0
	RegisterSwstickyFieldBlockdtcpkeyMask  = 0x1
)

// GetBlockdtcpkey BLOCK_DTCP_KEY
func (r *RegisterSwstickyType) GetBlockdtcpkey() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwstickyFieldBlockdtcpkeyMask) != 0
}

// SetBlockdtcpkey BLOCK_DTCP_KEY
func (r *RegisterSwstickyType) SetBlockdtcpkey(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwstickyFieldBlockdtcpkeyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwstickyFieldBlockdtcpkeyMask)
	}
}

const (
	RegisterSwstickyFieldSrkrevokelockShift = 1
	RegisterSwstickyFieldSrkrevokelockMask  = 0x2
)

// GetSrkrevokelock SRK_REVOKE_LOCK
func (r *RegisterSwstickyType) GetSrkrevokelock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwstickyFieldSrkrevokelockMask) != 0
}

// SetSrkrevokelock SRK_REVOKE_LOCK
func (r *RegisterSwstickyType) SetSrkrevokelock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwstickyFieldSrkrevokelockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwstickyFieldSrkrevokelockMask)
	}
}

const (
	RegisterSwstickyFieldFieldreturnlockShift = 2
	RegisterSwstickyFieldFieldreturnlockMask  = 0x4
)

// GetFieldreturnlock FIELD_RETURN_LOCK
func (r *RegisterSwstickyType) GetFieldreturnlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwstickyFieldFieldreturnlockMask) != 0
}

// SetFieldreturnlock FIELD_RETURN_LOCK
func (r *RegisterSwstickyType) SetFieldreturnlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwstickyFieldFieldreturnlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwstickyFieldFieldreturnlockMask)
	}
}

const (
	RegisterSwstickyFieldBlockrompartShift = 3
	RegisterSwstickyFieldBlockrompartMask  = 0x8
)

// GetBlockrompart BLOCK_ROM_PART
func (r *RegisterSwstickyType) GetBlockrompart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwstickyFieldBlockrompartMask) != 0
}

// SetBlockrompart BLOCK_ROM_PART
func (r *RegisterSwstickyType) SetBlockrompart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwstickyFieldBlockrompartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwstickyFieldBlockrompartMask)
	}
}

const (
	RegisterSwstickyFieldJtagblockreleaseShift = 4
	RegisterSwstickyFieldJtagblockreleaseMask  = 0x10
)

// GetJtagblockrelease JTAG_BLOCK_RELEASE
func (r *RegisterSwstickyType) GetJtagblockrelease() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwstickyFieldJtagblockreleaseMask) != 0
}

// SetJtagblockrelease JTAG_BLOCK_RELEASE
func (r *RegisterSwstickyType) SetJtagblockrelease(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwstickyFieldJtagblockreleaseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwstickyFieldJtagblockreleaseMask)
	}
}

const (
	RegisterSwstickyFieldRsvd0Shift = 5
	RegisterSwstickyFieldRsvd0Mask  = 0xffffffe0
)

// GetRsvd0 RSVD0
func (r *RegisterSwstickyType) GetRsvd0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSwstickyFieldRsvd0Mask) >> RegisterSwstickyFieldRsvd0Shift)
}

// RegisterScsType Software Controllable Signals Register
type RegisterScsType uint32

func (r *RegisterScsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScsFieldHabjdeShift = 0
	RegisterScsFieldHabjdeMask  = 0x1
)

// GetHabjde HAB_JDE
func (r *RegisterScsType) GetHabjde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScsFieldHabjdeMask) != 0
}

// SetHabjde HAB_JDE
func (r *RegisterScsType) SetHabjde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScsFieldHabjdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScsFieldHabjdeMask)
	}
}

const (
	RegisterScsFieldSpareShift = 1
	RegisterScsFieldSpareMask  = 0x7ffffffe
)

// GetSpare SPARE
func (r *RegisterScsType) GetSpare() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterScsFieldSpareMask) >> RegisterScsFieldSpareShift)
}

// SetSpare SPARE
func (r *RegisterScsType) SetSpare(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScsFieldSpareMask)|(uint32(value)<<RegisterScsFieldSpareShift))
}

const (
	RegisterScsFieldLockShift = 31
	RegisterScsFieldLockMask  = 0x80000000
)

// GetLock LOCK
func (r *RegisterScsType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScsFieldLockMask) != 0
}

// SetLock LOCK
func (r *RegisterScsType) SetLock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScsFieldLockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScsFieldLockMask)
	}
}

// RegisterScssetType Software Controllable Signals Register
type RegisterScssetType uint32

func (r *RegisterScssetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScssetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterScssetType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterScssetType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterScssetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScssetFieldHabjdeShift = 0
	RegisterScssetFieldHabjdeMask  = 0x1
)

// GetHabjde HAB_JDE
func (r *RegisterScssetType) GetHabjde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScssetFieldHabjdeMask) != 0
}

// SetHabjde HAB_JDE
//
// SetHabjde sets the field, leaving the other action fields of the register as they are.
func (r *RegisterScssetType) SetHabjde() {
	volatile.StoreUint32((*uint32)(r), RegisterScssetFieldHabjdeMask)
}

const (
	RegisterScssetFieldSpareShift = 1
	RegisterScssetFieldSpareMask  = 0x7ffffffe
)

// GetSpare SPARE
func (r *RegisterScssetType) GetSpare() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterScssetFieldSpareMask) >> RegisterScssetFieldSpareShift)
}

// SetSpare SPARE
//
// SetSpare sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterScssetType) SetSpare(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterScssetFieldSpareShift) & RegisterScssetFieldSpareMask))
}

const (
	RegisterScssetFieldLockShift = 31
	RegisterScssetFieldLockMask  = 0x80000000
)

// GetLock LOCK
func (r *RegisterScssetType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScssetFieldLockMask) != 0
}

// SetLock LOCK
//
// SetLock sets the field, leaving the other action fields of the register as they are.
func (r *RegisterScssetType) SetLock() {
	volatile.StoreUint32((*uint32)(r), RegisterScssetFieldLockMask)
}

// RegisterScsclrType Software Controllable Signals Register
type RegisterScsclrType uint32

func (r *RegisterScsclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScsclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterScsclrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterScsclrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterScsclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScsclrFieldHabjdeShift = 0
	RegisterScsclrFieldHabjdeMask  = 0x1
)

// GetHabjde HAB_JDE
func (r *RegisterScsclrType) GetHabjde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScsclrFieldHabjdeMask) != 0
}

// ClearHabjde HAB_JDE
//
// ClearHabjde clears the field, leaving the other action fields of the register as they are.
func (r *RegisterScsclrType) ClearHabjde() {
	volatile.StoreUint32((*uint32)(r), RegisterScsclrFieldHabjdeMask)
}

const (
	RegisterScsclrFieldSpareShift = 1
	RegisterScsclrFieldSpareMask  = 0x7ffffffe
)

// GetSpare SPARE
func (r *RegisterScsclrType) GetSpare() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterScsclrFieldSpareMask) >> RegisterScsclrFieldSpareShift)
}

// ClearSpare SPARE
//
// ClearSpare clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterScsclrType) ClearSpare(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterScsclrFieldSpareShift) & RegisterScsclrFieldSpareMask))
}

const (
	RegisterScsclrFieldLockShift = 31
	RegisterScsclrFieldLockMask  = 0x80000000
)

// GetLock LOCK
func (r *RegisterScsclrType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScsclrFieldLockMask) != 0
}

// ClearLock LOCK
//
// ClearLock clears the field, leaving the other action fields of the register as they are.
func (r *RegisterScsclrType) ClearLock() {
	volatile.StoreUint32((*uint32)(r), RegisterScsclrFieldLockMask)
}

// RegisterScstogType Software Controllable Signals Register
type RegisterScstogType uint32

func (r *RegisterScstogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScstogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterScstogType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterScstogType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterScstogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScstogFieldHabjdeShift = 0
	RegisterScstogFieldHabjdeMask  = 0x1
)

// GetHabjde HAB_JDE
func (r *RegisterScstogType) GetHabjde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScstogFieldHabjdeMask) != 0
}

// ToggleHabjde HAB_JDE
//
// ToggleHabjde toggles the field, leaving the other action fields of the register as they are.
func (r *RegisterScstogType) ToggleHabjde() {
	volatile.StoreUint32((*uint32)(r), RegisterScstogFieldHabjdeMask)
}

const (
	RegisterScstogFieldSpareShift = 1
	RegisterScstogFieldSpareMask  = 0x7ffffffe
)

// GetSpare SPARE
func (r *RegisterScstogType) GetSpare() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterScstogFieldSpareMask) >> RegisterScstogFieldSpareShift)
}

// ToggleSpare SPARE
//
// ToggleSpare toggles the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterScstogType) ToggleSpare(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterScstogFieldSpareShift) & RegisterScstogFieldSpareMask))
}

const (
	RegisterScstogFieldLockShift = 31
	RegisterScstogFieldLockMask  = 0x80000000
)

// GetLock LOCK
func (r *RegisterScstogType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScstogFieldLockMask) != 0
}

// ToggleLock LOCK
//
// ToggleLock toggles the field, leaving the other action fields of the register as they are.
func (r *RegisterScstogType) ToggleLock() {
	volatile.StoreUint32((*uint32)(r), RegisterScstogFieldLockMask)
}

// RegisterCrcaddrType OTP Controller CRC test address
type RegisterCrcaddrType uint32

func (r *RegisterCrcaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrcaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrcaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrcaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrcaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCrcaddrFieldDatastartaddrShift = 0
	RegisterCrcaddrFieldDatastartaddrMask  = 0xff
)

// GetDatastartaddr DATA_START_ADDR
func (r *RegisterCrcaddrType) GetDatastartaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCrcaddrFieldDatastartaddrMask) >> RegisterCrcaddrFieldDatastartaddrShift)
}

// SetDatastartaddr DATA_START_ADDR
func (r *RegisterCrcaddrType) SetDatastartaddr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCrcaddrFieldDatastartaddrMask)|(uint32(value)<<RegisterCrcaddrFieldDatastartaddrShift))
}

const (
	RegisterCrcaddrFieldDataendaddrShift = 8
	RegisterCrcaddrFieldDataendaddrMask  = 0xff00
)

// GetDataendaddr DATA_END_ADDR
func (r *RegisterCrcaddrType) GetDataendaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCrcaddrFieldDataendaddrMask) >> RegisterCrcaddrFieldDataendaddrShift)
}

// SetDataendaddr DATA_END_ADDR
func (r *RegisterCrcaddrType) SetDataendaddr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCrcaddrFieldDataendaddrMask)|(uint32(value)<<RegisterCrcaddrFieldDataendaddrShift))
}

const (
	RegisterCrcaddrFieldCrcaddrShift = 16
	RegisterCrcaddrFieldCrcaddrMask  = 0xff0000
)

// GetCrcaddr CRC_ADDR
func (r *RegisterCrcaddrType) GetCrcaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCrcaddrFieldCrcaddrMask) >> RegisterCrcaddrFieldCrcaddrShift)
}

// SetCrcaddr CRC_ADDR
func (r *RegisterCrcaddrType) SetCrcaddr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCrcaddrFieldCrcaddrMask)|(uint32(value)<<RegisterCrcaddrFieldCrcaddrShift))
}

const (
	RegisterCrcaddrFieldOtpmkcrcShift = 24
	RegisterCrcaddrFieldOtpmkcrcMask  = 0x1000000
)

// GetOtpmkcrc OTPMK_CRC
func (r *RegisterCrcaddrType) GetOtpmkcrc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCrcaddrFieldOtpmkcrcMask) != 0
}

// SetOtpmkcrc OTPMK_CRC
func (r *RegisterCrcaddrType) SetOtpmkcrc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCrcaddrFieldOtpmkcrcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCrcaddrFieldOtpmkcrcMask)
	}
}

const (
	RegisterCrcaddrFieldRsvd0Shift = 25
	RegisterCrcaddrFieldRsvd0Mask  = 0xfe000000
)

// GetRsvd0 RSVD0
func (r *RegisterCrcaddrType) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCrcaddrFieldRsvd0Mask) >> RegisterCrcaddrFieldRsvd0Shift)
}

// RegisterCrcvalueType OTP Controller CRC Value Register
type RegisterCrcvalueType uint32

func (r *RegisterCrcvalueType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrcvalueType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrcvalueType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrcvalueType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrcvalueType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCrcvalueFieldDataShift = 0
	RegisterCrcvalueFieldDataMask  = 0xffffffff
)

// GetData DATA
func (r *RegisterCrcvalueType) GetData() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCrcvalueFieldDataMask) >> RegisterCrcvalueFieldDataShift)
}

// SetData DATA
func (r *RegisterCrcvalueType) SetData(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCrcvalueFieldDataMask)|(uint32(value)<<RegisterCrcvalueFieldDataShift))
}

// RegisterVersionType OTP Controller Version Register
type RegisterVersionType uint32

func (r *RegisterVersionType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterVersionType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterVersionType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterVersionType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterVersionType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterVersionFieldStepShift = 0
	RegisterVersionFieldStepMask  = 0xffff
)

// GetStep STEP
func (r *RegisterVersionType) GetStep() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterVersionFieldStepMask) >> RegisterVersionFieldStepShift)
}

const (
	RegisterVersionFieldMinorShift = 16
	RegisterVersionFieldMinorMask  = 0xff0000
)

// GetMinor MINOR
func (r *RegisterVersionType) GetMinor() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterVersionFieldMinorMask) >> RegisterVersionFieldMinorShift)
}

const (
	RegisterVersionFieldMajorShift = 24
	RegisterVersionFieldMajorMask  = 0xff000000
)

// GetMajor MAJOR
func (r *RegisterVersionType) GetMajor() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterVersionFieldMajorMask) >> RegisterVersionFieldMajorShift)
}

// RegisterTiming2Type OTP Controller Timing Register
type RegisterTiming2Type uint32

func (r *RegisterTiming2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTiming2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTiming2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTiming2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTiming2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTiming2FieldRelaxprogShift = 0
	RegisterTiming2FieldRelaxprogMask  = 0xfff
)

// GetRelaxprog RELAX_PROG
func (r *RegisterTiming2Type) GetRelaxprog() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTiming2FieldRelaxprogMask) >> RegisterTiming2FieldRelaxprogShift)
}

// SetRelaxprog RELAX_PROG
func (r *RegisterTiming2Type) SetRelaxprog(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTiming2FieldRelaxprogMask)|(uint32(value)<<RegisterTiming2FieldRelaxprogShift))
}

const (
	RegisterTiming2FieldRsrvd0Shift = 12
	RegisterTiming2FieldRsrvd0Mask  = 0xf000
)

// GetRsrvd0 RSRVD0
func (r *RegisterTiming2Type) GetRsrvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTiming2FieldRsrvd0Mask) >> RegisterTiming2FieldRsrvd0Shift)
}

const (
	RegisterTiming2FieldRelaxreadShift = 16
	RegisterTiming2FieldRelaxreadMask  = 0x3f0000
)

// GetRelaxread RELAX_READ
func (r *RegisterTiming2Type) GetRelaxread() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTiming2FieldRelaxreadMask) >> RegisterTiming2FieldRelaxreadShift)
}

// SetRelaxread RELAX_READ
func (r *RegisterTiming2Type) SetRelaxread(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTiming2FieldRelaxreadMask)|(uint32(value)<<RegisterTiming2FieldRelaxreadShift))
}

const (
	RegisterTiming2FieldRsrvd1Shift = 22
	RegisterTiming2FieldRsrvd1Mask  = 0xffc00000
)

// GetRsrvd1 RSRVD0
func (r *RegisterTiming2Type) GetRsrvd1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTiming2FieldRsrvd1Mask) >> RegisterTiming2FieldRsrvd1Shift)
}

// RegisterLockType Value of OTP Bank0 Word0 (Lock controls)
type RegisterLockType uint32

func (r *RegisterLockType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLockType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLockType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLockType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLockType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLockFieldTesterShift = 0
	RegisterLockFieldTesterMask  = 0x3
)

// GetTester TESTER
func (r *RegisterLockType) GetTester() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLockFieldTesterMask) >> RegisterLockFieldTesterShift)
}

const (
	RegisterLockFieldBootcfgShift = 2
	RegisterLockFieldBootcfgMask  = 0xc
)

// GetBootcfg BOOT_CFG
func (r *RegisterLockType) GetBootcfg() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLockFieldBootcfgMask) >> RegisterLockFieldBootcfgShift)
}

const (
	RegisterLockFieldMemtrimShift = 4
	RegisterLockFieldMemtrimMask  = 0x30
)

// GetMemtrim MEM_TRIM
func (r *RegisterLockType) GetMemtrim() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLockFieldMemtrimMask) >> RegisterLockFieldMemtrimShift)
}

const (
	RegisterLockFieldSjcrespShift = 6
	RegisterLockFieldSjcrespMask  = 0x40
)

// GetSjcresp SJC_RESP
func (r *RegisterLockType) GetSjcresp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLockFieldSjcrespMask) != 0
}

const (
	RegisterLockFieldGp4rlockShift = 7
	RegisterLockFieldGp4rlockMask  = 0x80
)

// GetGp4rlock GP4_RLOCK
func (r *RegisterLockType) GetGp4rlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLockFieldGp4rlockMask) != 0
}

const (
	RegisterLockFieldMacaddrShift = 8
	RegisterLockFieldMacaddrMask  = 0x300
)

// GetMacaddr MAC_ADDR
func (r *RegisterLockType) GetMacaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLockFieldMacaddrMask) >> RegisterLockFieldMacaddrShift)
}

const (
	RegisterLockFieldGp1Shift = 10
	RegisterLockFieldGp1Mask  = 0xc00
)

// GetGp1 GP1
func (r *RegisterLockType) GetGp1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLockFieldGp1Mask) >> RegisterLockFieldGp1Shift)
}

const (
	RegisterLockFieldGp2Shift = 12
	RegisterLockFieldGp2Mask  = 0x3000
)

// GetGp2 GP2
func (r *RegisterLockType) GetGp2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLockFieldGp2Mask) >> RegisterLockFieldGp2Shift)
}

const (
	RegisterLockFieldRompatchShift = 15
	RegisterLockFieldRompatchMask  = 0x8000
)

// GetRompatch ROM_PATCH
func (r *RegisterLockType) GetRompatch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLockFieldRompatchMask) != 0
}

const (
	RegisterLockFieldSwgp1Shift = 16
	RegisterLockFieldSwgp1Mask  = 0x10000
)

// GetSwgp1 SW_GP1
func (r *RegisterLockType) GetSwgp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLockFieldSwgp1Mask) != 0
}

const (
	RegisterLockFieldOtpmkShift = 17
	RegisterLockFieldOtpmkMask  = 0x20000
)

// GetOtpmk OTPMK
func (r *RegisterLockType) GetOtpmk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLockFieldOtpmkMask) != 0
}

const (
	RegisterLockFieldAnalogShift = 18
	RegisterLockFieldAnalogMask  = 0xc0000
)

// GetAnalog ANALOG
func (r *RegisterLockType) GetAnalog() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLockFieldAnalogMask) >> RegisterLockFieldAnalogShift)
}

const (
	RegisterLockFieldOtpmkcrcShift = 20
	RegisterLockFieldOtpmkcrcMask  = 0x100000
)

// GetOtpmkcrc OTPMK_CRC
func (r *RegisterLockType) GetOtpmkcrc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLockFieldOtpmkcrcMask) != 0
}

const (
	RegisterLockFieldSwgp2lockShift = 21
	RegisterLockFieldSwgp2lockMask  = 0x200000
)

// GetSwgp2lock SW_GP2_LOCK
func (r *RegisterLockType) GetSwgp2lock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLockFieldSwgp2lockMask) != 0
}

const (
	RegisterLockFieldMiscconfShift = 22
	RegisterLockFieldMiscconfMask  = 0x400000
)

// GetMiscconf MISC_CONF
func (r *RegisterLockType) GetMiscconf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLockFieldMiscconfMask) != 0
}

const (
	RegisterLockFieldSwgp2rlockShift = 23
	RegisterLockFieldSwgp2rlockMask  = 0x800000
)

// GetSwgp2rlock SW_GP2_RLOCK
func (r *RegisterLockType) GetSwgp2rlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLockFieldSwgp2rlockMask) != 0
}

const (
	RegisterLockFieldGp4Shift = 24
	RegisterLockFieldGp4Mask  = 0x3000000
)

// GetGp4 GP4
func (r *RegisterLockType) GetGp4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLockFieldGp4Mask) >> RegisterLockFieldGp4Shift)
}

const (
	RegisterLockFieldGp3Shift = 26
	RegisterLockFieldGp3Mask  = 0xc000000
)

// GetGp3 GP3
func (r *RegisterLockType) GetGp3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLockFieldGp3Mask) >> RegisterLockFieldGp3Shift)
}

const (
	RegisterLockFieldFieldreturnShift = 28
	RegisterLockFieldFieldreturnMask  = 0xf0000000
)

// GetFieldreturn FIELD_RETURN
func (r *RegisterLockType) GetFieldreturn() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLockFieldFieldreturnMask) >> RegisterLockFieldFieldreturnShift)
}

// SetFieldreturn FIELD_RETURN
func (r *RegisterLockType) SetFieldreturn(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLockFieldFieldreturnMask)|(uint32(value)<<RegisterLockFieldFieldreturnShift))
}

// RegisterCfg0Type Value of OTP Bank0 Word1 (Configuration and Manufacturing Info.)
type RegisterCfg0Type uint32

func (r *RegisterCfg0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCfg0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCfg0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCfg0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCfg0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCfg0FieldBitsShift = 0
	RegisterCfg0FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterCfg0Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCfg0FieldBitsMask) >> RegisterCfg0FieldBitsShift)
}

// SetBits BITS
func (r *RegisterCfg0Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCfg0FieldBitsMask)|(uint32(value)<<RegisterCfg0FieldBitsShift))
}

// RegisterCfg1Type Value of OTP Bank0 Word2 (Configuration and Manufacturing Info.)
type RegisterCfg1Type uint32

func (r *RegisterCfg1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCfg1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCfg1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCfg1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCfg1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCfg1FieldBitsShift = 0
	RegisterCfg1FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterCfg1Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCfg1FieldBitsMask) >> RegisterCfg1FieldBitsShift)
}

// SetBits BITS
func (r *RegisterCfg1Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCfg1FieldBitsMask)|(uint32(value)<<RegisterCfg1FieldBitsShift))
}

// RegisterCfg2Type Value of OTP Bank0 Word3 (Configuration and Manufacturing Info.)
type RegisterCfg2Type uint32

func (r *RegisterCfg2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCfg2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCfg2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCfg2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCfg2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCfg2FieldBitsShift = 0
	RegisterCfg2FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterCfg2Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCfg2FieldBitsMask) >> RegisterCfg2FieldBitsShift)
}

// SetBits BITS
func (r *RegisterCfg2Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCfg2FieldBitsMask)|(uint32(value)<<RegisterCfg2FieldBitsShift))
}

// RegisterCfg3Type Value of OTP Bank0 Word4 (Configuration and Manufacturing Info.)
type RegisterCfg3Type uint32

func (r *RegisterCfg3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCfg3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCfg3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCfg3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCfg3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCfg3FieldBitsShift = 0
	RegisterCfg3FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterCfg3Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCfg3FieldBitsMask) >> RegisterCfg3FieldBitsShift)
}

// SetBits BITS
func (r *RegisterCfg3Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCfg3FieldBitsMask)|(uint32(value)<<RegisterCfg3FieldBitsShift))
}

// RegisterCfg4Type Value of OTP Bank0 Word5 (Configuration and Manufacturing Info.)
type RegisterCfg4Type uint32

func (r *RegisterCfg4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCfg4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCfg4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCfg4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCfg4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCfg4FieldBitsShift = 0
	RegisterCfg4FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterCfg4Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCfg4FieldBitsMask) >> RegisterCfg4FieldBitsShift)
}

// SetBits BITS
func (r *RegisterCfg4Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCfg4FieldBitsMask)|(uint32(value)<<RegisterCfg4FieldBitsShift))
}

// RegisterCfg5Type Value of OTP Bank0 Word6 (Configuration and Manufacturing Info.)
type RegisterCfg5Type uint32

func (r *RegisterCfg5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCfg5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCfg5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCfg5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCfg5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCfg5FieldBitsShift = 0
	RegisterCfg5FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterCfg5Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCfg5FieldBitsMask) >> RegisterCfg5FieldBitsShift)
}

// SetBits BITS
func (r *RegisterCfg5Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCfg5FieldBitsMask)|(uint32(value)<<RegisterCfg5FieldBitsShift))
}

// RegisterCfg6Type Value of OTP Bank0 Word7 (Configuration and Manufacturing Info.)
type RegisterCfg6Type uint32

func (r *RegisterCfg6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCfg6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCfg6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCfg6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCfg6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCfg6FieldBitsShift = 0
	RegisterCfg6FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterCfg6Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCfg6FieldBitsMask) >> RegisterCfg6FieldBitsShift)
}

// SetBits BITS
func (r *RegisterCfg6Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCfg6FieldBitsMask)|(uint32(value)<<RegisterCfg6FieldBitsShift))
}

// RegisterMem0Type Value of OTP Bank1 Word0 (Memory Related Info.)
type RegisterMem0Type uint32

func (r *RegisterMem0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMem0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMem0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMem0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMem0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMem0FieldBitsShift = 0
	RegisterMem0FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterMem0Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMem0FieldBitsMask) >> RegisterMem0FieldBitsShift)
}

// SetBits BITS
func (r *RegisterMem0Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMem0FieldBitsMask)|(uint32(value)<<RegisterMem0FieldBitsShift))
}

// RegisterMem1Type Value of OTP Bank1 Word1 (Memory Related Info.)
type RegisterMem1Type uint32

func (r *RegisterMem1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMem1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMem1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMem1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMem1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMem1FieldBitsShift = 0
	RegisterMem1FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterMem1Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMem1FieldBitsMask) >> RegisterMem1FieldBitsShift)
}

// SetBits BITS
func (r *RegisterMem1Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMem1FieldBitsMask)|(uint32(value)<<RegisterMem1FieldBitsShift))
}

// RegisterMem2Type Value of OTP Bank1 Word2 (Memory Related Info.)
type RegisterMem2Type uint32

func (r *RegisterMem2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMem2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMem2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMem2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMem2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMem2FieldBitsShift = 0
	RegisterMem2FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterMem2Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMem2FieldBitsMask) >> RegisterMem2FieldBitsShift)
}

// SetBits BITS
func (r *RegisterMem2Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMem2FieldBitsMask)|(uint32(value)<<RegisterMem2FieldBitsShift))
}

// RegisterMem3Type Value of OTP Bank1 Word3 (Memory Related Info.)
type RegisterMem3Type uint32

func (r *RegisterMem3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMem3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMem3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMem3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMem3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMem3FieldBitsShift = 0
	RegisterMem3FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterMem3Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMem3FieldBitsMask) >> RegisterMem3FieldBitsShift)
}

// SetBits BITS
func (r *RegisterMem3Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMem3FieldBitsMask)|(uint32(value)<<RegisterMem3FieldBitsShift))
}

// RegisterMem4Type Value of OTP Bank1 Word4 (Memory Related Info.)
type RegisterMem4Type uint32

func (r *RegisterMem4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMem4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMem4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMem4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMem4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMem4FieldBitsShift = 0
	RegisterMem4FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterMem4Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMem4FieldBitsMask) >> RegisterMem4FieldBitsShift)
}

// SetBits BITS
func (r *RegisterMem4Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMem4FieldBitsMask)|(uint32(value)<<RegisterMem4FieldBitsShift))
}

// RegisterAna0Type Value of OTP Bank1 Word5 (Memory Related Info.)
type RegisterAna0Type uint32

func (r *RegisterAna0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAna0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAna0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAna0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAna0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAna0FieldBitsShift = 0
	RegisterAna0FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterAna0Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAna0FieldBitsMask) >> RegisterAna0FieldBitsShift)
}

// SetBits BITS
func (r *RegisterAna0Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAna0FieldBitsMask)|(uint32(value)<<RegisterAna0FieldBitsShift))
}

// RegisterAna1Type Value of OTP Bank1 Word6 (General Purpose Customer Defined Info.)
type RegisterAna1Type uint32

func (r *RegisterAna1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAna1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAna1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAna1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAna1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAna1FieldBitsShift = 0
	RegisterAna1FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterAna1Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAna1FieldBitsMask) >> RegisterAna1FieldBitsShift)
}

// SetBits BITS
func (r *RegisterAna1Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAna1FieldBitsMask)|(uint32(value)<<RegisterAna1FieldBitsShift))
}

// RegisterAna2Type Value of OTP Bank1 Word7 (General Purpose Customer Defined Info.)
type RegisterAna2Type uint32

func (r *RegisterAna2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAna2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAna2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAna2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAna2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAna2FieldBitsShift = 0
	RegisterAna2FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterAna2Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAna2FieldBitsMask) >> RegisterAna2FieldBitsShift)
}

// SetBits BITS
func (r *RegisterAna2Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAna2FieldBitsMask)|(uint32(value)<<RegisterAna2FieldBitsShift))
}

// RegisterOtpmk0Type Value of OTP Bank2 Word0 (OTPMK Key)
type RegisterOtpmk0Type uint32

func (r *RegisterOtpmk0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOtpmk0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOtpmk0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOtpmk0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOtpmk0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOtpmk0FieldBitsShift = 0
	RegisterOtpmk0FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterOtpmk0Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOtpmk0FieldBitsMask) >> RegisterOtpmk0FieldBitsShift)
}

// SetBits BITS
func (r *RegisterOtpmk0Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOtpmk0FieldBitsMask)|(uint32(value)<<RegisterOtpmk0FieldBitsShift))
}

// RegisterOtpmk1Type Value of OTP Bank2 Word1 (OTPMK Key)
type RegisterOtpmk1Type uint32

func (r *RegisterOtpmk1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOtpmk1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOtpmk1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOtpmk1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOtpmk1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOtpmk1FieldBitsShift = 0
	RegisterOtpmk1FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterOtpmk1Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOtpmk1FieldBitsMask) >> RegisterOtpmk1FieldBitsShift)
}

// SetBits BITS
func (r *RegisterOtpmk1Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOtpmk1FieldBitsMask)|(uint32(value)<<RegisterOtpmk1FieldBitsShift))
}

// RegisterOtpmk2Type Value of OTP Bank2 Word2 (OTPMK Key)
type RegisterOtpmk2Type uint32

func (r *RegisterOtpmk2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOtpmk2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOtpmk2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOtpmk2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOtpmk2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOtpmk2FieldBitsShift = 0
	RegisterOtpmk2FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterOtpmk2Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOtpmk2FieldBitsMask) >> RegisterOtpmk2FieldBitsShift)
}

// SetBits BITS
func (r *RegisterOtpmk2Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOtpmk2FieldBitsMask)|(uint32(value)<<RegisterOtpmk2FieldBitsShift))
}

// RegisterOtpmk3Type Value of OTP Bank2 Word3 (OTPMK Key)
type RegisterOtpmk3Type uint32

func (r *RegisterOtpmk3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOtpmk3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOtpmk3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOtpmk3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOtpmk3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOtpmk3FieldBitsShift = 0
	RegisterOtpmk3FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterOtpmk3Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOtpmk3FieldBitsMask) >> RegisterOtpmk3FieldBitsShift)
}

// SetBits BITS
func (r *RegisterOtpmk3Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOtpmk3FieldBitsMask)|(uint32(value)<<RegisterOtpmk3FieldBitsShift))
}

// RegisterOtpmk4Type Value of OTP Bank2 Word4 (OTPMK Key)
type RegisterOtpmk4Type uint32

func (r *RegisterOtpmk4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOtpmk4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOtpmk4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOtpmk4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOtpmk4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOtpmk4FieldBitsShift = 0
	RegisterOtpmk4FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterOtpmk4Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOtpmk4FieldBitsMask) >> RegisterOtpmk4FieldBitsShift)
}

// SetBits BITS
func (r *RegisterOtpmk4Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOtpmk4FieldBitsMask)|(uint32(value)<<RegisterOtpmk4FieldBitsShift))
}

// RegisterOtpmk5Type Value of OTP Bank2 Word5 (OTPMK Key)
type RegisterOtpmk5Type uint32

func (r *RegisterOtpmk5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOtpmk5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOtpmk5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOtpmk5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOtpmk5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOtpmk5FieldBitsShift = 0
	RegisterOtpmk5FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterOtpmk5Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOtpmk5FieldBitsMask) >> RegisterOtpmk5FieldBitsShift)
}

// SetBits BITS
func (r *RegisterOtpmk5Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOtpmk5FieldBitsMask)|(uint32(value)<<RegisterOtpmk5FieldBitsShift))
}

// RegisterOtpmk6Type Value of OTP Bank2 Word6 (OTPMK Key)
type RegisterOtpmk6Type uint32

func (r *RegisterOtpmk6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOtpmk6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOtpmk6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOtpmk6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOtpmk6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOtpmk6FieldBitsShift = 0
	RegisterOtpmk6FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterOtpmk6Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOtpmk6FieldBitsMask) >> RegisterOtpmk6FieldBitsShift)
}

// SetBits BITS
func (r *RegisterOtpmk6Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOtpmk6FieldBitsMask)|(uint32(value)<<RegisterOtpmk6FieldBitsShift))
}

// RegisterOtpmk7Type Value of OTP Bank2 Word7 (OTPMK Key)
type RegisterOtpmk7Type uint32

func (r *RegisterOtpmk7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOtpmk7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOtpmk7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOtpmk7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOtpmk7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOtpmk7FieldBitsShift = 0
	RegisterOtpmk7FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterOtpmk7Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOtpmk7FieldBitsMask) >> RegisterOtpmk7FieldBitsShift)
}

// SetBits BITS
func (r *RegisterOtpmk7Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOtpmk7FieldBitsMask)|(uint32(value)<<RegisterOtpmk7FieldBitsShift))
}

// RegisterSrk0Type Shadow Register for OTP Bank3 Word0 (SRK Hash)
type RegisterSrk0Type uint32

func (r *RegisterSrk0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSrk0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSrk0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSrk0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSrk0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSrk0FieldBitsShift = 0
	RegisterSrk0FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterSrk0Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSrk0FieldBitsMask) >> RegisterSrk0FieldBitsShift)
}

// SetBits BITS
func (r *RegisterSrk0Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSrk0FieldBitsMask)|(uint32(value)<<RegisterSrk0FieldBitsShift))
}

// RegisterSrk1Type Shadow Register for OTP Bank3 Word1 (SRK Hash)
type RegisterSrk1Type uint32

func (r *RegisterSrk1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSrk1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSrk1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSrk1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSrk1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSrk1FieldBitsShift = 0
	RegisterSrk1FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterSrk1Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSrk1FieldBitsMask) >> RegisterSrk1FieldBitsShift)
}

// SetBits BITS
func (r *RegisterSrk1Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSrk1FieldBitsMask)|(uint32(value)<<RegisterSrk1FieldBitsShift))
}

// RegisterSrk2Type Shadow Register for OTP Bank3 Word2 (SRK Hash)
type RegisterSrk2Type uint32

func (r *RegisterSrk2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSrk2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSrk2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSrk2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSrk2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSrk2FieldBitsShift = 0
	RegisterSrk2FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterSrk2Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSrk2FieldBitsMask) >> RegisterSrk2FieldBitsShift)
}

// SetBits BITS
func (r *RegisterSrk2Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSrk2FieldBitsMask)|(uint32(value)<<RegisterSrk2FieldBitsShift))
}

// RegisterSrk3Type Shadow Register for OTP Bank3 Word3 (SRK Hash)
type RegisterSrk3Type uint32

func (r *RegisterSrk3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSrk3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSrk3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSrk3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSrk3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSrk3FieldBitsShift = 0
	RegisterSrk3FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterSrk3Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSrk3FieldBitsMask) >> RegisterSrk3FieldBitsShift)
}

// SetBits BITS
func (r *RegisterSrk3Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSrk3FieldBitsMask)|(uint32(value)<<RegisterSrk3FieldBitsShift))
}

// RegisterSrk4Type Shadow Register for OTP Bank3 Word4 (SRK Hash)
type RegisterSrk4Type uint32

func (r *RegisterSrk4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSrk4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSrk4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSrk4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSrk4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSrk4FieldBitsShift = 0
	RegisterSrk4FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterSrk4Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSrk4FieldBitsMask) >> RegisterSrk4FieldBitsShift)
}

// SetBits BITS
func (r *RegisterSrk4Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSrk4FieldBitsMask)|(uint32(value)<<RegisterSrk4FieldBitsShift))
}

// RegisterSrk5Type Shadow Register for OTP Bank3 Word5 (SRK Hash)
type RegisterSrk5Type uint32

func (r *RegisterSrk5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSrk5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSrk5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSrk5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSrk5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSrk5FieldBitsShift = 0
	RegisterSrk5FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterSrk5Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSrk5FieldBitsMask) >> RegisterSrk5FieldBitsShift)
}

// SetBits BITS
func (r *RegisterSrk5Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSrk5FieldBitsMask)|(uint32(value)<<RegisterSrk5FieldBitsShift))
}

// RegisterSrk6Type Shadow Register for OTP Bank3 Word6 (SRK Hash)
type RegisterSrk6Type uint32

func (r *RegisterSrk6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSrk6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSrk6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSrk6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSrk6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSrk6FieldBitsShift = 0
	RegisterSrk6FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterSrk6Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSrk6FieldBitsMask) >> RegisterSrk6FieldBitsShift)
}

// SetBits BITS
func (r *RegisterSrk6Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSrk6FieldBitsMask)|(uint32(value)<<RegisterSrk6FieldBitsShift))
}

// RegisterSrk7Type Shadow Register for OTP Bank3 Word7 (SRK Hash)
type RegisterSrk7Type uint32

func (r *RegisterSrk7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSrk7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSrk7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSrk7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSrk7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSrk7FieldBitsShift = 0
	RegisterSrk7FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterSrk7Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSrk7FieldBitsMask) >> RegisterSrk7FieldBitsShift)
}

// SetBits BITS
func (r *RegisterSrk7Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSrk7FieldBitsMask)|(uint32(value)<<RegisterSrk7FieldBitsShift))
}

// RegisterSjcresp0Type Value of OTP Bank4 Word0 (Secure JTAG Response Field)
type RegisterSjcresp0Type uint32

func (r *RegisterSjcresp0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSjcresp0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSjcresp0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSjcresp0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSjcresp0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSjcresp0FieldBitsShift = 0
	RegisterSjcresp0FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterSjcresp0Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSjcresp0FieldBitsMask) >> RegisterSjcresp0FieldBitsShift)
}

// SetBits BITS
func (r *RegisterSjcresp0Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSjcresp0FieldBitsMask)|(uint32(value)<<RegisterSjcresp0FieldBitsShift))
}

// RegisterSjcresp1Type Value of OTP Bank4 Word1 (Secure JTAG Response Field)
type RegisterSjcresp1Type uint32

func (r *RegisterSjcresp1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSjcresp1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSjcresp1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSjcresp1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSjcresp1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSjcresp1FieldBitsShift = 0
	RegisterSjcresp1FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterSjcresp1Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSjcresp1FieldBitsMask) >> RegisterSjcresp1FieldBitsShift)
}

// SetBits BITS
func (r *RegisterSjcresp1Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSjcresp1FieldBitsMask)|(uint32(value)<<RegisterSjcresp1FieldBitsShift))
}

// RegisterMac0Type Value of OTP Bank4 Word2 (MAC Address)
type RegisterMac0Type uint32

func (r *RegisterMac0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMac0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMac0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMac0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMac0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMac0FieldBitsShift = 0
	RegisterMac0FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterMac0Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMac0FieldBitsMask) >> RegisterMac0FieldBitsShift)
}

// SetBits BITS
func (r *RegisterMac0Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMac0FieldBitsMask)|(uint32(value)<<RegisterMac0FieldBitsShift))
}

// RegisterMac1Type Value of OTP Bank4 Word3 (MAC Address)
type RegisterMac1Type uint32

func (r *RegisterMac1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMac1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMac1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMac1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMac1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMac1FieldBitsShift = 0
	RegisterMac1FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterMac1Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMac1FieldBitsMask) >> RegisterMac1FieldBitsShift)
}

// SetBits BITS
func (r *RegisterMac1Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMac1FieldBitsMask)|(uint32(value)<<RegisterMac1FieldBitsShift))
}

// RegisterMac2Type Value of OTP Bank4 Word4 (MAC2 Address)
type RegisterMac2Type uint32

func (r *RegisterMac2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMac2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMac2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMac2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMac2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMac2FieldBitsShift = 0
	RegisterMac2FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterMac2Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMac2FieldBitsMask) >> RegisterMac2FieldBitsShift)
}

// SetBits BITS
func (r *RegisterMac2Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMac2FieldBitsMask)|(uint32(value)<<RegisterMac2FieldBitsShift))
}

// RegisterOtpmkcrc32Type Value of OTP Bank4 Word5 (CRC Key)
type RegisterOtpmkcrc32Type uint32

func (r *RegisterOtpmkcrc32Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOtpmkcrc32Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOtpmkcrc32Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOtpmkcrc32Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOtpmkcrc32Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOtpmkcrc32FieldBitsShift = 0
	RegisterOtpmkcrc32FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterOtpmkcrc32Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOtpmkcrc32FieldBitsMask) >> RegisterOtpmkcrc32FieldBitsShift)
}

// SetBits BITS
func (r *RegisterOtpmkcrc32Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOtpmkcrc32FieldBitsMask)|(uint32(value)<<RegisterOtpmkcrc32FieldBitsShift))
}

// RegisterGp1Type Value of OTP Bank4 Word6 (General Purpose Customer Defined Info)
type RegisterGp1Type uint32

func (r *RegisterGp1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGp1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGp1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGp1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGp1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGp1FieldBitsShift = 0
	RegisterGp1FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterGp1Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGp1FieldBitsMask) >> RegisterGp1FieldBitsShift)
}

// SetBits BITS
func (r *RegisterGp1Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGp1FieldBitsMask)|(uint32(value)<<RegisterGp1FieldBitsShift))
}

// RegisterGp2Type Value of OTP Bank4 Word7 (General Purpose Customer Defined Info)
type RegisterGp2Type uint32

func (r *RegisterGp2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGp2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGp2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGp2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGp2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGp2FieldBitsShift = 0
	RegisterGp2FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterGp2Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGp2FieldBitsMask) >> RegisterGp2FieldBitsShift)
}

// SetBits BITS
func (r *RegisterGp2Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGp2FieldBitsMask)|(uint32(value)<<RegisterGp2FieldBitsShift))
}

// RegisterSwgp1Type Value of OTP Bank5 Word0 (SW GP1)
type RegisterSwgp1Type uint32

func (r *RegisterSwgp1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwgp1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwgp1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwgp1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwgp1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSwgp1FieldBitsShift = 0
	RegisterSwgp1FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterSwgp1Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSwgp1FieldBitsMask) >> RegisterSwgp1FieldBitsShift)
}

// SetBits BITS
func (r *RegisterSwgp1Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwgp1FieldBitsMask)|(uint32(value)<<RegisterSwgp1FieldBitsShift))
}

// RegisterSwgp20Type Value of OTP Bank5 Word1 (SW GP2)
type RegisterSwgp20Type uint32

func (r *RegisterSwgp20Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwgp20Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwgp20Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwgp20Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwgp20Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSwgp20FieldBitsShift = 0
	RegisterSwgp20FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterSwgp20Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSwgp20FieldBitsMask) >> RegisterSwgp20FieldBitsShift)
}

// SetBits BITS
func (r *RegisterSwgp20Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwgp20FieldBitsMask)|(uint32(value)<<RegisterSwgp20FieldBitsShift))
}

// RegisterSwgp21Type Value of OTP Bank5 Word2 (SW GP2)
type RegisterSwgp21Type uint32

func (r *RegisterSwgp21Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwgp21Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwgp21Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwgp21Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwgp21Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSwgp21FieldBitsShift = 0
	RegisterSwgp21FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterSwgp21Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSwgp21FieldBitsMask) >> RegisterSwgp21FieldBitsShift)
}

// SetBits BITS
func (r *RegisterSwgp21Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwgp21FieldBitsMask)|(uint32(value)<<RegisterSwgp21FieldBitsShift))
}

// RegisterSwgp22Type Value of OTP Bank5 Word3 (SW GP2)
type RegisterSwgp22Type uint32

func (r *RegisterSwgp22Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwgp22Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwgp22Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwgp22Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwgp22Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSwgp22FieldBitsShift = 0
	RegisterSwgp22FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterSwgp22Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSwgp22FieldBitsMask) >> RegisterSwgp22FieldBitsShift)
}

// SetBits BITS
func (r *RegisterSwgp22Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwgp22FieldBitsMask)|(uint32(value)<<RegisterSwgp22FieldBitsShift))
}

// RegisterSwgp23Type Value of OTP Bank5 Word4 (SW GP2)
type RegisterSwgp23Type uint32

func (r *RegisterSwgp23Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwgp23Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwgp23Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwgp23Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwgp23Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSwgp23FieldBitsShift = 0
	RegisterSwgp23FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterSwgp23Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSwgp23FieldBitsMask) >> RegisterSwgp23FieldBitsShift)
}

// SetBits BITS
func (r *RegisterSwgp23Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwgp23FieldBitsMask)|(uint32(value)<<RegisterSwgp23FieldBitsShift))
}

// RegisterMiscconf0Type Value of OTP Bank5 Word5 (Misc Conf)
type RegisterMiscconf0Type uint32

func (r *RegisterMiscconf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMiscconf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMiscconf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMiscconf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMiscconf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMiscconf0FieldBitsShift = 0
	RegisterMiscconf0FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterMiscconf0Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMiscconf0FieldBitsMask) >> RegisterMiscconf0FieldBitsShift)
}

// SetBits BITS
func (r *RegisterMiscconf0Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMiscconf0FieldBitsMask)|(uint32(value)<<RegisterMiscconf0FieldBitsShift))
}

// RegisterMiscconf1Type Value of OTP Bank5 Word6 (Misc Conf)
type RegisterMiscconf1Type uint32

func (r *RegisterMiscconf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMiscconf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMiscconf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMiscconf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMiscconf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMiscconf1FieldBitsShift = 0
	RegisterMiscconf1FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterMiscconf1Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMiscconf1FieldBitsMask) >> RegisterMiscconf1FieldBitsShift)
}

// SetBits BITS
func (r *RegisterMiscconf1Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMiscconf1FieldBitsMask)|(uint32(value)<<RegisterMiscconf1FieldBitsShift))
}

// RegisterSrkrevokeType Value of OTP Bank5 Word7 (SRK Revoke)
type RegisterSrkrevokeType uint32

func (r *RegisterSrkrevokeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSrkrevokeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSrkrevokeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSrkrevokeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSrkrevokeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSrkrevokeFieldBitsShift = 0
	RegisterSrkrevokeFieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterSrkrevokeType) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSrkrevokeFieldBitsMask) >> RegisterSrkrevokeFieldBitsShift)
}

// SetBits BITS
func (r *RegisterSrkrevokeType) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSrkrevokeFieldBitsMask)|(uint32(value)<<RegisterSrkrevokeFieldBitsShift))
}

// RegisterRompatch0Type Value of OTP Bank6 Word0 (ROM Patch)
type RegisterRompatch0Type uint32

func (r *RegisterRompatch0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRompatch0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRompatch0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRompatch0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRompatch0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRompatch0FieldBitsShift = 0
	RegisterRompatch0FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterRompatch0Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRompatch0FieldBitsMask) >> RegisterRompatch0FieldBitsShift)
}

// SetBits BITS
func (r *RegisterRompatch0Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRompatch0FieldBitsMask)|(uint32(value)<<RegisterRompatch0FieldBitsShift))
}

// RegisterRompatch1Type Value of OTP Bank6 Word1 (ROM Patch)
type RegisterRompatch1Type uint32

func (r *RegisterRompatch1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRompatch1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRompatch1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRompatch1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRompatch1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRompatch1FieldBitsShift = 0
	RegisterRompatch1FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterRompatch1Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRompatch1FieldBitsMask) >> RegisterRompatch1FieldBitsShift)
}

// SetBits BITS
func (r *RegisterRompatch1Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRompatch1FieldBitsMask)|(uint32(value)<<RegisterRompatch1FieldBitsShift))
}

// RegisterRompatch2Type Value of OTP Bank6 Word2 (ROM Patch)
type RegisterRompatch2Type uint32

func (r *RegisterRompatch2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRompatch2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRompatch2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRompatch2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRompatch2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRompatch2FieldBitsShift = 0
	RegisterRompatch2FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterRompatch2Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRompatch2FieldBitsMask) >> RegisterRompatch2FieldBitsShift)
}

// SetBits BITS
func (r *RegisterRompatch2Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRompatch2FieldBitsMask)|(uint32(value)<<RegisterRompatch2FieldBitsShift))
}

// RegisterRompatch3Type Value of OTP Bank6 Word3 (ROM Patch)
type RegisterRompatch3Type uint32

func (r *RegisterRompatch3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRompatch3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRompatch3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRompatch3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRompatch3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRompatch3FieldBitsShift = 0
	RegisterRompatch3FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterRompatch3Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRompatch3FieldBitsMask) >> RegisterRompatch3FieldBitsShift)
}

// SetBits BITS
func (r *RegisterRompatch3Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRompatch3FieldBitsMask)|(uint32(value)<<RegisterRompatch3FieldBitsShift))
}

// RegisterRompatch4Type Value of OTP Bank6 Word4 (ROM Patch)
type RegisterRompatch4Type uint32

func (r *RegisterRompatch4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRompatch4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRompatch4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRompatch4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRompatch4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRompatch4FieldBitsShift = 0
	RegisterRompatch4FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterRompatch4Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRompatch4FieldBitsMask) >> RegisterRompatch4FieldBitsShift)
}

// SetBits BITS
func (r *RegisterRompatch4Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRompatch4FieldBitsMask)|(uint32(value)<<RegisterRompatch4FieldBitsShift))
}

// RegisterRompatch5Type Value of OTP Bank6 Word5 (ROM Patch)
type RegisterRompatch5Type uint32

func (r *RegisterRompatch5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRompatch5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRompatch5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRompatch5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRompatch5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRompatch5FieldBitsShift = 0
	RegisterRompatch5FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterRompatch5Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRompatch5FieldBitsMask) >> RegisterRompatch5FieldBitsShift)
}

// SetBits BITS
func (r *RegisterRompatch5Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRompatch5FieldBitsMask)|(uint32(value)<<RegisterRompatch5FieldBitsShift))
}

// RegisterRompatch6Type Value of OTP Bank6 Word6 (ROM Patch)
type RegisterRompatch6Type uint32

func (r *RegisterRompatch6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRompatch6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRompatch6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRompatch6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRompatch6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRompatch6FieldBitsShift = 0
	RegisterRompatch6FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterRompatch6Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRompatch6FieldBitsMask) >> RegisterRompatch6FieldBitsShift)
}

// SetBits BITS
func (r *RegisterRompatch6Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRompatch6FieldBitsMask)|(uint32(value)<<RegisterRompatch6FieldBitsShift))
}

// RegisterRompatch7Type Value of OTP Bank6 Word7 (ROM Patch)
type RegisterRompatch7Type uint32

func (r *RegisterRompatch7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRompatch7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRompatch7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRompatch7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRompatch7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRompatch7FieldBitsShift = 0
	RegisterRompatch7FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterRompatch7Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRompatch7FieldBitsMask) >> RegisterRompatch7FieldBitsShift)
}

// SetBits BITS
func (r *RegisterRompatch7Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRompatch7FieldBitsMask)|(uint32(value)<<RegisterRompatch7FieldBitsShift))
}

// RegisterGp30Type Value of OTP Bank7 Word0 (GP3)
type RegisterGp30Type uint32

func (r *RegisterGp30Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGp30Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGp30Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGp30Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGp30Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGp30FieldBitsShift = 0
	RegisterGp30FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterGp30Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGp30FieldBitsMask) >> RegisterGp30FieldBitsShift)
}

// SetBits BITS
func (r *RegisterGp30Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGp30FieldBitsMask)|(uint32(value)<<RegisterGp30FieldBitsShift))
}

// RegisterGp31Type Value of OTP Bank7 Word1 (GP3)
type RegisterGp31Type uint32

func (r *RegisterGp31Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGp31Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGp31Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGp31Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGp31Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGp31FieldBitsShift = 0
	RegisterGp31FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterGp31Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGp31FieldBitsMask) >> RegisterGp31FieldBitsShift)
}

// SetBits BITS
func (r *RegisterGp31Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGp31FieldBitsMask)|(uint32(value)<<RegisterGp31FieldBitsShift))
}

// RegisterGp32Type Value of OTP Bank7 Word2 (GP3)
type RegisterGp32Type uint32

func (r *RegisterGp32Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGp32Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGp32Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGp32Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGp32Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGp32FieldBitsShift = 0
	RegisterGp32FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterGp32Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGp32FieldBitsMask) >> RegisterGp32FieldBitsShift)
}

// SetBits BITS
func (r *RegisterGp32Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGp32FieldBitsMask)|(uint32(value)<<RegisterGp32FieldBitsShift))
}

// RegisterGp33Type Value of OTP Bank7 Word3 (GP3)
type RegisterGp33Type uint32

func (r *RegisterGp33Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGp33Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGp33Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGp33Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGp33Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGp33FieldBitsShift = 0
	RegisterGp33FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterGp33Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGp33FieldBitsMask) >> RegisterGp33FieldBitsShift)
}

// SetBits BITS
func (r *RegisterGp33Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGp33FieldBitsMask)|(uint32(value)<<RegisterGp33FieldBitsShift))
}

// RegisterGp40Type Value of OTP Bank7 Word4 (GP4)
type RegisterGp40Type uint32

func (r *RegisterGp40Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGp40Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGp40Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGp40Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGp40Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGp40FieldBitsShift = 0
	RegisterGp40FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterGp40Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGp40FieldBitsMask) >> RegisterGp40FieldBitsShift)
}

// SetBits BITS
func (r *RegisterGp40Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGp40FieldBitsMask)|(uint32(value)<<RegisterGp40FieldBitsShift))
}

// RegisterGp41Type Value of OTP Bank7 Word5 (GP4)
type RegisterGp41Type uint32

func (r *RegisterGp41Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGp41Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGp41Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGp41Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGp41Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGp41FieldBitsShift = 0
	RegisterGp41FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterGp41Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGp41FieldBitsMask) >> RegisterGp41FieldBitsShift)
}

// SetBits BITS
func (r *RegisterGp41Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGp41FieldBitsMask)|(uint32(value)<<RegisterGp41FieldBitsShift))
}

// RegisterGp42Type Value of OTP Bank7 Word6 (GP4)
type RegisterGp42Type uint32

func (r *RegisterGp42Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGp42Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGp42Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGp42Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGp42Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGp42FieldBitsShift = 0
	RegisterGp42FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterGp42Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGp42FieldBitsMask) >> RegisterGp42FieldBitsShift)
}

// SetBits BITS
func (r *RegisterGp42Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGp42FieldBitsMask)|(uint32(value)<<RegisterGp42FieldBitsShift))
}

// RegisterGp43Type Value of OTP Bank7 Word7 (GP4)
type RegisterGp43Type uint32

func (r *RegisterGp43Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGp43Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGp43Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGp43Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGp43Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGp43FieldBitsShift = 0
	RegisterGp43FieldBitsMask  = 0xffffffff
)

// GetBits BITS
func (r *RegisterGp43Type) GetBits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGp43FieldBitsMask) >> RegisterGp43FieldBitsShift)
}

// SetBits BITS
func (r *RegisterGp43Type) SetBits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGp43FieldBitsMask)|(uint32(value)<<RegisterGp43FieldBitsShift))
}
