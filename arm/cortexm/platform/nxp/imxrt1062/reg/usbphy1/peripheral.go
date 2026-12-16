//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package usbphy1

import (
	"unsafe"
	"volatile"
)

var (
	Usbphy1 = (*_usbphy1)(unsafe.Pointer(uintptr(0x400d9000)))
	Usbphy2 = (*_usbphy1)(unsafe.Pointer(uintptr(0x400da000)))

	Instances = [2]*_usbphy1{
		Usbphy1,
		Usbphy2,
	}
)

type _usbphy1 struct {
	Pwd          RegisterPwdType
	Pwdset       RegisterPwdsetType
	Pwdclr       RegisterPwdclrType
	Pwdtog       RegisterPwdtogType
	Tx           RegisterTxType
	Txset        RegisterTxsetType
	Txclr        RegisterTxclrType
	Txtog        RegisterTxtogType
	Rx           RegisterRxType
	Rxset        RegisterRxsetType
	Rxclr        RegisterRxclrType
	Rxtog        RegisterRxtogType
	Ctrl         RegisterCtrlType
	Ctrlset      RegisterCtrlsetType
	Ctrlclr      RegisterCtrlclrType
	Ctrltog      RegisterCtrltogType
	Status       RegisterStatusType
	_            [12]byte
	Debug        RegisterDebugType
	Debugset     RegisterDebugsetType
	Debugclr     RegisterDebugclrType
	Debugtog     RegisterDebugtogType
	Debug0status RegisterDebug0statusType
	_            [12]byte
	Debug1       RegisterDebug1Type
	Debug1set    RegisterDebug1setType
	Debug1clr    RegisterDebug1clrType
	Debug1tog    RegisterDebug1togType
	Version      RegisterVersionType
}

// RegisterPwdType USB PHY Power-Down Register
type RegisterPwdType uint32

func (r *RegisterPwdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPwdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPwdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPwdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPwdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPwdFieldRsvd0Shift = 0
	RegisterPwdFieldRsvd0Mask  = 0x3ff
)

// GetRsvd0 Reserved.
func (r *RegisterPwdType) GetRsvd0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPwdFieldRsvd0Mask) >> RegisterPwdFieldRsvd0Shift)
}

const (
	RegisterPwdFieldTxpwdfsShift = 10
	RegisterPwdFieldTxpwdfsMask  = 0x400
)

// GetTxpwdfs 0 = Normal operation
func (r *RegisterPwdType) GetTxpwdfs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwdFieldTxpwdfsMask) != 0
}

// SetTxpwdfs 0 = Normal operation
func (r *RegisterPwdType) SetTxpwdfs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwdFieldTxpwdfsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwdFieldTxpwdfsMask)
	}
}

const (
	RegisterPwdFieldTxpwdibiasShift = 11
	RegisterPwdFieldTxpwdibiasMask  = 0x800
)

// GetTxpwdibias 0 = Normal operation
func (r *RegisterPwdType) GetTxpwdibias() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwdFieldTxpwdibiasMask) != 0
}

// SetTxpwdibias 0 = Normal operation
func (r *RegisterPwdType) SetTxpwdibias(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwdFieldTxpwdibiasMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwdFieldTxpwdibiasMask)
	}
}

const (
	RegisterPwdFieldTxpwdv2iShift = 12
	RegisterPwdFieldTxpwdv2iMask  = 0x1000
)

// GetTxpwdv2i 0 = Normal operation
func (r *RegisterPwdType) GetTxpwdv2i() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwdFieldTxpwdv2iMask) != 0
}

// SetTxpwdv2i 0 = Normal operation
func (r *RegisterPwdType) SetTxpwdv2i(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwdFieldTxpwdv2iMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwdFieldTxpwdv2iMask)
	}
}

const (
	RegisterPwdFieldRsvd1Shift = 13
	RegisterPwdFieldRsvd1Mask  = 0x1e000
)

// GetRsvd1 Reserved.
func (r *RegisterPwdType) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPwdFieldRsvd1Mask) >> RegisterPwdFieldRsvd1Shift)
}

const (
	RegisterPwdFieldRxpwdenvShift = 17
	RegisterPwdFieldRxpwdenvMask  = 0x20000
)

// GetRxpwdenv 0 = Normal operation
func (r *RegisterPwdType) GetRxpwdenv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwdFieldRxpwdenvMask) != 0
}

// SetRxpwdenv 0 = Normal operation
func (r *RegisterPwdType) SetRxpwdenv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwdFieldRxpwdenvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwdFieldRxpwdenvMask)
	}
}

const (
	RegisterPwdFieldRxpwd1pt1Shift = 18
	RegisterPwdFieldRxpwd1pt1Mask  = 0x40000
)

// GetRxpwd1pt1 0 = Normal operation
func (r *RegisterPwdType) GetRxpwd1pt1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwdFieldRxpwd1pt1Mask) != 0
}

// SetRxpwd1pt1 0 = Normal operation
func (r *RegisterPwdType) SetRxpwd1pt1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwdFieldRxpwd1pt1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwdFieldRxpwd1pt1Mask)
	}
}

const (
	RegisterPwdFieldRxpwddiffShift = 19
	RegisterPwdFieldRxpwddiffMask  = 0x80000
)

// GetRxpwddiff 0 = Normal operation
func (r *RegisterPwdType) GetRxpwddiff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwdFieldRxpwddiffMask) != 0
}

// SetRxpwddiff 0 = Normal operation
func (r *RegisterPwdType) SetRxpwddiff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwdFieldRxpwddiffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwdFieldRxpwddiffMask)
	}
}

const (
	RegisterPwdFieldRxpwdrxShift = 20
	RegisterPwdFieldRxpwdrxMask  = 0x100000
)

// GetRxpwdrx 0 = Normal operation
func (r *RegisterPwdType) GetRxpwdrx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwdFieldRxpwdrxMask) != 0
}

// SetRxpwdrx 0 = Normal operation
func (r *RegisterPwdType) SetRxpwdrx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwdFieldRxpwdrxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwdFieldRxpwdrxMask)
	}
}

const (
	RegisterPwdFieldRsvd2Shift = 21
	RegisterPwdFieldRsvd2Mask  = 0xffe00000
)

// GetRsvd2 Reserved.
func (r *RegisterPwdType) GetRsvd2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPwdFieldRsvd2Mask) >> RegisterPwdFieldRsvd2Shift)
}

// RegisterPwdsetType USB PHY Power-Down Register
type RegisterPwdsetType uint32

func (r *RegisterPwdsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPwdsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPwdsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPwdsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPwdsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPwdsetFieldRsvd0Shift = 0
	RegisterPwdsetFieldRsvd0Mask  = 0x3ff
)

// GetRsvd0 Reserved.
func (r *RegisterPwdsetType) GetRsvd0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPwdsetFieldRsvd0Mask) >> RegisterPwdsetFieldRsvd0Shift)
}

const (
	RegisterPwdsetFieldTxpwdfsShift = 10
	RegisterPwdsetFieldTxpwdfsMask  = 0x400
)

// GetTxpwdfs 0 = Normal operation
func (r *RegisterPwdsetType) GetTxpwdfs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwdsetFieldTxpwdfsMask) != 0
}

// SetTxpwdfs 0 = Normal operation
func (r *RegisterPwdsetType) SetTxpwdfs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwdsetFieldTxpwdfsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwdsetFieldTxpwdfsMask)
	}
}

const (
	RegisterPwdsetFieldTxpwdibiasShift = 11
	RegisterPwdsetFieldTxpwdibiasMask  = 0x800
)

// GetTxpwdibias 0 = Normal operation
func (r *RegisterPwdsetType) GetTxpwdibias() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwdsetFieldTxpwdibiasMask) != 0
}

// SetTxpwdibias 0 = Normal operation
func (r *RegisterPwdsetType) SetTxpwdibias(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwdsetFieldTxpwdibiasMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwdsetFieldTxpwdibiasMask)
	}
}

const (
	RegisterPwdsetFieldTxpwdv2iShift = 12
	RegisterPwdsetFieldTxpwdv2iMask  = 0x1000
)

// GetTxpwdv2i 0 = Normal operation
func (r *RegisterPwdsetType) GetTxpwdv2i() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwdsetFieldTxpwdv2iMask) != 0
}

// SetTxpwdv2i 0 = Normal operation
func (r *RegisterPwdsetType) SetTxpwdv2i(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwdsetFieldTxpwdv2iMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwdsetFieldTxpwdv2iMask)
	}
}

const (
	RegisterPwdsetFieldRsvd1Shift = 13
	RegisterPwdsetFieldRsvd1Mask  = 0x1e000
)

// GetRsvd1 Reserved.
func (r *RegisterPwdsetType) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPwdsetFieldRsvd1Mask) >> RegisterPwdsetFieldRsvd1Shift)
}

const (
	RegisterPwdsetFieldRxpwdenvShift = 17
	RegisterPwdsetFieldRxpwdenvMask  = 0x20000
)

// GetRxpwdenv 0 = Normal operation
func (r *RegisterPwdsetType) GetRxpwdenv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwdsetFieldRxpwdenvMask) != 0
}

// SetRxpwdenv 0 = Normal operation
func (r *RegisterPwdsetType) SetRxpwdenv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwdsetFieldRxpwdenvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwdsetFieldRxpwdenvMask)
	}
}

const (
	RegisterPwdsetFieldRxpwd1pt1Shift = 18
	RegisterPwdsetFieldRxpwd1pt1Mask  = 0x40000
)

// GetRxpwd1pt1 0 = Normal operation
func (r *RegisterPwdsetType) GetRxpwd1pt1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwdsetFieldRxpwd1pt1Mask) != 0
}

// SetRxpwd1pt1 0 = Normal operation
func (r *RegisterPwdsetType) SetRxpwd1pt1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwdsetFieldRxpwd1pt1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwdsetFieldRxpwd1pt1Mask)
	}
}

const (
	RegisterPwdsetFieldRxpwddiffShift = 19
	RegisterPwdsetFieldRxpwddiffMask  = 0x80000
)

// GetRxpwddiff 0 = Normal operation
func (r *RegisterPwdsetType) GetRxpwddiff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwdsetFieldRxpwddiffMask) != 0
}

// SetRxpwddiff 0 = Normal operation
func (r *RegisterPwdsetType) SetRxpwddiff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwdsetFieldRxpwddiffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwdsetFieldRxpwddiffMask)
	}
}

const (
	RegisterPwdsetFieldRxpwdrxShift = 20
	RegisterPwdsetFieldRxpwdrxMask  = 0x100000
)

// GetRxpwdrx 0 = Normal operation
func (r *RegisterPwdsetType) GetRxpwdrx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwdsetFieldRxpwdrxMask) != 0
}

// SetRxpwdrx 0 = Normal operation
func (r *RegisterPwdsetType) SetRxpwdrx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwdsetFieldRxpwdrxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwdsetFieldRxpwdrxMask)
	}
}

const (
	RegisterPwdsetFieldRsvd2Shift = 21
	RegisterPwdsetFieldRsvd2Mask  = 0xffe00000
)

// GetRsvd2 Reserved.
func (r *RegisterPwdsetType) GetRsvd2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPwdsetFieldRsvd2Mask) >> RegisterPwdsetFieldRsvd2Shift)
}

// RegisterPwdclrType USB PHY Power-Down Register
type RegisterPwdclrType uint32

func (r *RegisterPwdclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPwdclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPwdclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPwdclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPwdclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPwdclrFieldRsvd0Shift = 0
	RegisterPwdclrFieldRsvd0Mask  = 0x3ff
)

// GetRsvd0 Reserved.
func (r *RegisterPwdclrType) GetRsvd0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPwdclrFieldRsvd0Mask) >> RegisterPwdclrFieldRsvd0Shift)
}

const (
	RegisterPwdclrFieldTxpwdfsShift = 10
	RegisterPwdclrFieldTxpwdfsMask  = 0x400
)

// GetTxpwdfs 0 = Normal operation
func (r *RegisterPwdclrType) GetTxpwdfs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwdclrFieldTxpwdfsMask) != 0
}

// SetTxpwdfs 0 = Normal operation
func (r *RegisterPwdclrType) SetTxpwdfs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwdclrFieldTxpwdfsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwdclrFieldTxpwdfsMask)
	}
}

const (
	RegisterPwdclrFieldTxpwdibiasShift = 11
	RegisterPwdclrFieldTxpwdibiasMask  = 0x800
)

// GetTxpwdibias 0 = Normal operation
func (r *RegisterPwdclrType) GetTxpwdibias() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwdclrFieldTxpwdibiasMask) != 0
}

// SetTxpwdibias 0 = Normal operation
func (r *RegisterPwdclrType) SetTxpwdibias(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwdclrFieldTxpwdibiasMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwdclrFieldTxpwdibiasMask)
	}
}

const (
	RegisterPwdclrFieldTxpwdv2iShift = 12
	RegisterPwdclrFieldTxpwdv2iMask  = 0x1000
)

// GetTxpwdv2i 0 = Normal operation
func (r *RegisterPwdclrType) GetTxpwdv2i() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwdclrFieldTxpwdv2iMask) != 0
}

// SetTxpwdv2i 0 = Normal operation
func (r *RegisterPwdclrType) SetTxpwdv2i(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwdclrFieldTxpwdv2iMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwdclrFieldTxpwdv2iMask)
	}
}

const (
	RegisterPwdclrFieldRsvd1Shift = 13
	RegisterPwdclrFieldRsvd1Mask  = 0x1e000
)

// GetRsvd1 Reserved.
func (r *RegisterPwdclrType) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPwdclrFieldRsvd1Mask) >> RegisterPwdclrFieldRsvd1Shift)
}

const (
	RegisterPwdclrFieldRxpwdenvShift = 17
	RegisterPwdclrFieldRxpwdenvMask  = 0x20000
)

// GetRxpwdenv 0 = Normal operation
func (r *RegisterPwdclrType) GetRxpwdenv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwdclrFieldRxpwdenvMask) != 0
}

// SetRxpwdenv 0 = Normal operation
func (r *RegisterPwdclrType) SetRxpwdenv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwdclrFieldRxpwdenvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwdclrFieldRxpwdenvMask)
	}
}

const (
	RegisterPwdclrFieldRxpwd1pt1Shift = 18
	RegisterPwdclrFieldRxpwd1pt1Mask  = 0x40000
)

// GetRxpwd1pt1 0 = Normal operation
func (r *RegisterPwdclrType) GetRxpwd1pt1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwdclrFieldRxpwd1pt1Mask) != 0
}

// SetRxpwd1pt1 0 = Normal operation
func (r *RegisterPwdclrType) SetRxpwd1pt1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwdclrFieldRxpwd1pt1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwdclrFieldRxpwd1pt1Mask)
	}
}

const (
	RegisterPwdclrFieldRxpwddiffShift = 19
	RegisterPwdclrFieldRxpwddiffMask  = 0x80000
)

// GetRxpwddiff 0 = Normal operation
func (r *RegisterPwdclrType) GetRxpwddiff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwdclrFieldRxpwddiffMask) != 0
}

// SetRxpwddiff 0 = Normal operation
func (r *RegisterPwdclrType) SetRxpwddiff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwdclrFieldRxpwddiffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwdclrFieldRxpwddiffMask)
	}
}

const (
	RegisterPwdclrFieldRxpwdrxShift = 20
	RegisterPwdclrFieldRxpwdrxMask  = 0x100000
)

// GetRxpwdrx 0 = Normal operation
func (r *RegisterPwdclrType) GetRxpwdrx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwdclrFieldRxpwdrxMask) != 0
}

// SetRxpwdrx 0 = Normal operation
func (r *RegisterPwdclrType) SetRxpwdrx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwdclrFieldRxpwdrxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwdclrFieldRxpwdrxMask)
	}
}

const (
	RegisterPwdclrFieldRsvd2Shift = 21
	RegisterPwdclrFieldRsvd2Mask  = 0xffe00000
)

// GetRsvd2 Reserved.
func (r *RegisterPwdclrType) GetRsvd2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPwdclrFieldRsvd2Mask) >> RegisterPwdclrFieldRsvd2Shift)
}

// RegisterPwdtogType USB PHY Power-Down Register
type RegisterPwdtogType uint32

func (r *RegisterPwdtogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPwdtogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPwdtogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPwdtogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPwdtogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPwdtogFieldRsvd0Shift = 0
	RegisterPwdtogFieldRsvd0Mask  = 0x3ff
)

// GetRsvd0 Reserved.
func (r *RegisterPwdtogType) GetRsvd0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPwdtogFieldRsvd0Mask) >> RegisterPwdtogFieldRsvd0Shift)
}

const (
	RegisterPwdtogFieldTxpwdfsShift = 10
	RegisterPwdtogFieldTxpwdfsMask  = 0x400
)

// GetTxpwdfs 0 = Normal operation
func (r *RegisterPwdtogType) GetTxpwdfs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwdtogFieldTxpwdfsMask) != 0
}

// SetTxpwdfs 0 = Normal operation
func (r *RegisterPwdtogType) SetTxpwdfs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwdtogFieldTxpwdfsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwdtogFieldTxpwdfsMask)
	}
}

const (
	RegisterPwdtogFieldTxpwdibiasShift = 11
	RegisterPwdtogFieldTxpwdibiasMask  = 0x800
)

// GetTxpwdibias 0 = Normal operation
func (r *RegisterPwdtogType) GetTxpwdibias() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwdtogFieldTxpwdibiasMask) != 0
}

// SetTxpwdibias 0 = Normal operation
func (r *RegisterPwdtogType) SetTxpwdibias(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwdtogFieldTxpwdibiasMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwdtogFieldTxpwdibiasMask)
	}
}

const (
	RegisterPwdtogFieldTxpwdv2iShift = 12
	RegisterPwdtogFieldTxpwdv2iMask  = 0x1000
)

// GetTxpwdv2i 0 = Normal operation
func (r *RegisterPwdtogType) GetTxpwdv2i() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwdtogFieldTxpwdv2iMask) != 0
}

// SetTxpwdv2i 0 = Normal operation
func (r *RegisterPwdtogType) SetTxpwdv2i(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwdtogFieldTxpwdv2iMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwdtogFieldTxpwdv2iMask)
	}
}

const (
	RegisterPwdtogFieldRsvd1Shift = 13
	RegisterPwdtogFieldRsvd1Mask  = 0x1e000
)

// GetRsvd1 Reserved.
func (r *RegisterPwdtogType) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPwdtogFieldRsvd1Mask) >> RegisterPwdtogFieldRsvd1Shift)
}

const (
	RegisterPwdtogFieldRxpwdenvShift = 17
	RegisterPwdtogFieldRxpwdenvMask  = 0x20000
)

// GetRxpwdenv 0 = Normal operation
func (r *RegisterPwdtogType) GetRxpwdenv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwdtogFieldRxpwdenvMask) != 0
}

// SetRxpwdenv 0 = Normal operation
func (r *RegisterPwdtogType) SetRxpwdenv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwdtogFieldRxpwdenvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwdtogFieldRxpwdenvMask)
	}
}

const (
	RegisterPwdtogFieldRxpwd1pt1Shift = 18
	RegisterPwdtogFieldRxpwd1pt1Mask  = 0x40000
)

// GetRxpwd1pt1 0 = Normal operation
func (r *RegisterPwdtogType) GetRxpwd1pt1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwdtogFieldRxpwd1pt1Mask) != 0
}

// SetRxpwd1pt1 0 = Normal operation
func (r *RegisterPwdtogType) SetRxpwd1pt1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwdtogFieldRxpwd1pt1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwdtogFieldRxpwd1pt1Mask)
	}
}

const (
	RegisterPwdtogFieldRxpwddiffShift = 19
	RegisterPwdtogFieldRxpwddiffMask  = 0x80000
)

// GetRxpwddiff 0 = Normal operation
func (r *RegisterPwdtogType) GetRxpwddiff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwdtogFieldRxpwddiffMask) != 0
}

// SetRxpwddiff 0 = Normal operation
func (r *RegisterPwdtogType) SetRxpwddiff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwdtogFieldRxpwddiffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwdtogFieldRxpwddiffMask)
	}
}

const (
	RegisterPwdtogFieldRxpwdrxShift = 20
	RegisterPwdtogFieldRxpwdrxMask  = 0x100000
)

// GetRxpwdrx 0 = Normal operation
func (r *RegisterPwdtogType) GetRxpwdrx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwdtogFieldRxpwdrxMask) != 0
}

// SetRxpwdrx 0 = Normal operation
func (r *RegisterPwdtogType) SetRxpwdrx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwdtogFieldRxpwdrxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwdtogFieldRxpwdrxMask)
	}
}

const (
	RegisterPwdtogFieldRsvd2Shift = 21
	RegisterPwdtogFieldRsvd2Mask  = 0xffe00000
)

// GetRsvd2 Reserved.
func (r *RegisterPwdtogType) GetRsvd2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPwdtogFieldRsvd2Mask) >> RegisterPwdtogFieldRsvd2Shift)
}

// RegisterTxType USB PHY Transmitter Control Register
type RegisterTxType uint32

func (r *RegisterTxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxFieldDcalShift = 0
	RegisterTxFieldDcalMask  = 0xf
)

// GetDcal Resistor Trimming Code: 0000 = 0.16% 0111 = Nominal 1111 = +25%
func (r *RegisterTxType) GetDcal() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxFieldDcalMask) >> RegisterTxFieldDcalShift)
}

// SetDcal Resistor Trimming Code: 0000 = 0.16% 0111 = Nominal 1111 = +25%
func (r *RegisterTxType) SetDcal(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxFieldDcalMask)|(uint32(value)<<RegisterTxFieldDcalShift))
}

const (
	RegisterTxFieldRsvd0Shift = 4
	RegisterTxFieldRsvd0Mask  = 0xf0
)

// GetRsvd0 Reserved. Note: This bit should remain clear.
func (r *RegisterTxType) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxFieldRsvd0Mask) >> RegisterTxFieldRsvd0Shift)
}

// SetRsvd0 Reserved. Note: This bit should remain clear.
func (r *RegisterTxType) SetRsvd0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxFieldRsvd0Mask)|(uint32(value)<<RegisterTxFieldRsvd0Shift))
}

const (
	RegisterTxFieldTxcal45dnShift = 8
	RegisterTxFieldTxcal45dnMask  = 0xf00
)

// GetTxcal45dn Decode to select a 45-Ohm resistance to the USB_DN output pin
func (r *RegisterTxType) GetTxcal45dn() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxFieldTxcal45dnMask) >> RegisterTxFieldTxcal45dnShift)
}

// SetTxcal45dn Decode to select a 45-Ohm resistance to the USB_DN output pin
func (r *RegisterTxType) SetTxcal45dn(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxFieldTxcal45dnMask)|(uint32(value)<<RegisterTxFieldTxcal45dnShift))
}

const (
	RegisterTxFieldRsvd1Shift = 12
	RegisterTxFieldRsvd1Mask  = 0xf000
)

// GetRsvd1 Reserved. Note: This bit should remain clear.
func (r *RegisterTxType) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxFieldRsvd1Mask) >> RegisterTxFieldRsvd1Shift)
}

// SetRsvd1 Reserved. Note: This bit should remain clear.
func (r *RegisterTxType) SetRsvd1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxFieldRsvd1Mask)|(uint32(value)<<RegisterTxFieldRsvd1Shift))
}

const (
	RegisterTxFieldTxcal45dpShift = 16
	RegisterTxFieldTxcal45dpMask  = 0xf0000
)

// GetTxcal45dp Decode to select a 45-Ohm resistance to the USB_DP output pin
func (r *RegisterTxType) GetTxcal45dp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxFieldTxcal45dpMask) >> RegisterTxFieldTxcal45dpShift)
}

// SetTxcal45dp Decode to select a 45-Ohm resistance to the USB_DP output pin
func (r *RegisterTxType) SetTxcal45dp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxFieldTxcal45dpMask)|(uint32(value)<<RegisterTxFieldTxcal45dpShift))
}

const (
	RegisterTxFieldRsvd2Shift = 20
	RegisterTxFieldRsvd2Mask  = 0x3f00000
)

// GetRsvd2 Reserved.
func (r *RegisterTxType) GetRsvd2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxFieldRsvd2Mask) >> RegisterTxFieldRsvd2Shift)
}

const (
	RegisterTxFieldUsbphytxedgectrlShift = 26
	RegisterTxFieldUsbphytxedgectrlMask  = 0x1c000000
)

// GetUsbphytxedgectrl Controls the edge-rate of the current sensing transistors used in HS transmit
func (r *RegisterTxType) GetUsbphytxedgectrl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxFieldUsbphytxedgectrlMask) >> RegisterTxFieldUsbphytxedgectrlShift)
}

// SetUsbphytxedgectrl Controls the edge-rate of the current sensing transistors used in HS transmit
func (r *RegisterTxType) SetUsbphytxedgectrl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxFieldUsbphytxedgectrlMask)|(uint32(value)<<RegisterTxFieldUsbphytxedgectrlShift))
}

const (
	RegisterTxFieldRsvd5Shift = 29
	RegisterTxFieldRsvd5Mask  = 0xe0000000
)

// GetRsvd5 Reserved.
func (r *RegisterTxType) GetRsvd5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxFieldRsvd5Mask) >> RegisterTxFieldRsvd5Shift)
}

// RegisterTxsetType USB PHY Transmitter Control Register
type RegisterTxsetType uint32

func (r *RegisterTxsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxsetFieldDcalShift = 0
	RegisterTxsetFieldDcalMask  = 0xf
)

// GetDcal Resistor Trimming Code: 0000 = 0.16% 0111 = Nominal 1111 = +25%
func (r *RegisterTxsetType) GetDcal() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxsetFieldDcalMask) >> RegisterTxsetFieldDcalShift)
}

// SetDcal Resistor Trimming Code: 0000 = 0.16% 0111 = Nominal 1111 = +25%
func (r *RegisterTxsetType) SetDcal(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxsetFieldDcalMask)|(uint32(value)<<RegisterTxsetFieldDcalShift))
}

const (
	RegisterTxsetFieldRsvd0Shift = 4
	RegisterTxsetFieldRsvd0Mask  = 0xf0
)

// GetRsvd0 Reserved. Note: This bit should remain clear.
func (r *RegisterTxsetType) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxsetFieldRsvd0Mask) >> RegisterTxsetFieldRsvd0Shift)
}

// SetRsvd0 Reserved. Note: This bit should remain clear.
func (r *RegisterTxsetType) SetRsvd0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxsetFieldRsvd0Mask)|(uint32(value)<<RegisterTxsetFieldRsvd0Shift))
}

const (
	RegisterTxsetFieldTxcal45dnShift = 8
	RegisterTxsetFieldTxcal45dnMask  = 0xf00
)

// GetTxcal45dn Decode to select a 45-Ohm resistance to the USB_DN output pin
func (r *RegisterTxsetType) GetTxcal45dn() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxsetFieldTxcal45dnMask) >> RegisterTxsetFieldTxcal45dnShift)
}

// SetTxcal45dn Decode to select a 45-Ohm resistance to the USB_DN output pin
func (r *RegisterTxsetType) SetTxcal45dn(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxsetFieldTxcal45dnMask)|(uint32(value)<<RegisterTxsetFieldTxcal45dnShift))
}

const (
	RegisterTxsetFieldRsvd1Shift = 12
	RegisterTxsetFieldRsvd1Mask  = 0xf000
)

// GetRsvd1 Reserved. Note: This bit should remain clear.
func (r *RegisterTxsetType) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxsetFieldRsvd1Mask) >> RegisterTxsetFieldRsvd1Shift)
}

// SetRsvd1 Reserved. Note: This bit should remain clear.
func (r *RegisterTxsetType) SetRsvd1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxsetFieldRsvd1Mask)|(uint32(value)<<RegisterTxsetFieldRsvd1Shift))
}

const (
	RegisterTxsetFieldTxcal45dpShift = 16
	RegisterTxsetFieldTxcal45dpMask  = 0xf0000
)

// GetTxcal45dp Decode to select a 45-Ohm resistance to the USB_DP output pin
func (r *RegisterTxsetType) GetTxcal45dp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxsetFieldTxcal45dpMask) >> RegisterTxsetFieldTxcal45dpShift)
}

// SetTxcal45dp Decode to select a 45-Ohm resistance to the USB_DP output pin
func (r *RegisterTxsetType) SetTxcal45dp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxsetFieldTxcal45dpMask)|(uint32(value)<<RegisterTxsetFieldTxcal45dpShift))
}

const (
	RegisterTxsetFieldRsvd2Shift = 20
	RegisterTxsetFieldRsvd2Mask  = 0x3f00000
)

// GetRsvd2 Reserved.
func (r *RegisterTxsetType) GetRsvd2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxsetFieldRsvd2Mask) >> RegisterTxsetFieldRsvd2Shift)
}

const (
	RegisterTxsetFieldUsbphytxedgectrlShift = 26
	RegisterTxsetFieldUsbphytxedgectrlMask  = 0x1c000000
)

// GetUsbphytxedgectrl Controls the edge-rate of the current sensing transistors used in HS transmit
func (r *RegisterTxsetType) GetUsbphytxedgectrl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxsetFieldUsbphytxedgectrlMask) >> RegisterTxsetFieldUsbphytxedgectrlShift)
}

// SetUsbphytxedgectrl Controls the edge-rate of the current sensing transistors used in HS transmit
func (r *RegisterTxsetType) SetUsbphytxedgectrl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxsetFieldUsbphytxedgectrlMask)|(uint32(value)<<RegisterTxsetFieldUsbphytxedgectrlShift))
}

const (
	RegisterTxsetFieldRsvd5Shift = 29
	RegisterTxsetFieldRsvd5Mask  = 0xe0000000
)

// GetRsvd5 Reserved.
func (r *RegisterTxsetType) GetRsvd5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxsetFieldRsvd5Mask) >> RegisterTxsetFieldRsvd5Shift)
}

// RegisterTxclrType USB PHY Transmitter Control Register
type RegisterTxclrType uint32

func (r *RegisterTxclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxclrFieldDcalShift = 0
	RegisterTxclrFieldDcalMask  = 0xf
)

// GetDcal Resistor Trimming Code: 0000 = 0.16% 0111 = Nominal 1111 = +25%
func (r *RegisterTxclrType) GetDcal() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxclrFieldDcalMask) >> RegisterTxclrFieldDcalShift)
}

// SetDcal Resistor Trimming Code: 0000 = 0.16% 0111 = Nominal 1111 = +25%
func (r *RegisterTxclrType) SetDcal(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxclrFieldDcalMask)|(uint32(value)<<RegisterTxclrFieldDcalShift))
}

const (
	RegisterTxclrFieldRsvd0Shift = 4
	RegisterTxclrFieldRsvd0Mask  = 0xf0
)

// GetRsvd0 Reserved. Note: This bit should remain clear.
func (r *RegisterTxclrType) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxclrFieldRsvd0Mask) >> RegisterTxclrFieldRsvd0Shift)
}

// SetRsvd0 Reserved. Note: This bit should remain clear.
func (r *RegisterTxclrType) SetRsvd0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxclrFieldRsvd0Mask)|(uint32(value)<<RegisterTxclrFieldRsvd0Shift))
}

const (
	RegisterTxclrFieldTxcal45dnShift = 8
	RegisterTxclrFieldTxcal45dnMask  = 0xf00
)

// GetTxcal45dn Decode to select a 45-Ohm resistance to the USB_DN output pin
func (r *RegisterTxclrType) GetTxcal45dn() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxclrFieldTxcal45dnMask) >> RegisterTxclrFieldTxcal45dnShift)
}

// SetTxcal45dn Decode to select a 45-Ohm resistance to the USB_DN output pin
func (r *RegisterTxclrType) SetTxcal45dn(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxclrFieldTxcal45dnMask)|(uint32(value)<<RegisterTxclrFieldTxcal45dnShift))
}

const (
	RegisterTxclrFieldRsvd1Shift = 12
	RegisterTxclrFieldRsvd1Mask  = 0xf000
)

// GetRsvd1 Reserved. Note: This bit should remain clear.
func (r *RegisterTxclrType) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxclrFieldRsvd1Mask) >> RegisterTxclrFieldRsvd1Shift)
}

// SetRsvd1 Reserved. Note: This bit should remain clear.
func (r *RegisterTxclrType) SetRsvd1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxclrFieldRsvd1Mask)|(uint32(value)<<RegisterTxclrFieldRsvd1Shift))
}

const (
	RegisterTxclrFieldTxcal45dpShift = 16
	RegisterTxclrFieldTxcal45dpMask  = 0xf0000
)

// GetTxcal45dp Decode to select a 45-Ohm resistance to the USB_DP output pin
func (r *RegisterTxclrType) GetTxcal45dp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxclrFieldTxcal45dpMask) >> RegisterTxclrFieldTxcal45dpShift)
}

// SetTxcal45dp Decode to select a 45-Ohm resistance to the USB_DP output pin
func (r *RegisterTxclrType) SetTxcal45dp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxclrFieldTxcal45dpMask)|(uint32(value)<<RegisterTxclrFieldTxcal45dpShift))
}

const (
	RegisterTxclrFieldRsvd2Shift = 20
	RegisterTxclrFieldRsvd2Mask  = 0x3f00000
)

// GetRsvd2 Reserved.
func (r *RegisterTxclrType) GetRsvd2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxclrFieldRsvd2Mask) >> RegisterTxclrFieldRsvd2Shift)
}

const (
	RegisterTxclrFieldUsbphytxedgectrlShift = 26
	RegisterTxclrFieldUsbphytxedgectrlMask  = 0x1c000000
)

// GetUsbphytxedgectrl Controls the edge-rate of the current sensing transistors used in HS transmit
func (r *RegisterTxclrType) GetUsbphytxedgectrl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxclrFieldUsbphytxedgectrlMask) >> RegisterTxclrFieldUsbphytxedgectrlShift)
}

// SetUsbphytxedgectrl Controls the edge-rate of the current sensing transistors used in HS transmit
func (r *RegisterTxclrType) SetUsbphytxedgectrl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxclrFieldUsbphytxedgectrlMask)|(uint32(value)<<RegisterTxclrFieldUsbphytxedgectrlShift))
}

const (
	RegisterTxclrFieldRsvd5Shift = 29
	RegisterTxclrFieldRsvd5Mask  = 0xe0000000
)

// GetRsvd5 Reserved.
func (r *RegisterTxclrType) GetRsvd5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxclrFieldRsvd5Mask) >> RegisterTxclrFieldRsvd5Shift)
}

// RegisterTxtogType USB PHY Transmitter Control Register
type RegisterTxtogType uint32

func (r *RegisterTxtogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxtogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxtogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxtogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxtogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxtogFieldDcalShift = 0
	RegisterTxtogFieldDcalMask  = 0xf
)

// GetDcal Resistor Trimming Code: 0000 = 0.16% 0111 = Nominal 1111 = +25%
func (r *RegisterTxtogType) GetDcal() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxtogFieldDcalMask) >> RegisterTxtogFieldDcalShift)
}

// SetDcal Resistor Trimming Code: 0000 = 0.16% 0111 = Nominal 1111 = +25%
func (r *RegisterTxtogType) SetDcal(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxtogFieldDcalMask)|(uint32(value)<<RegisterTxtogFieldDcalShift))
}

const (
	RegisterTxtogFieldRsvd0Shift = 4
	RegisterTxtogFieldRsvd0Mask  = 0xf0
)

// GetRsvd0 Reserved. Note: This bit should remain clear.
func (r *RegisterTxtogType) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxtogFieldRsvd0Mask) >> RegisterTxtogFieldRsvd0Shift)
}

// SetRsvd0 Reserved. Note: This bit should remain clear.
func (r *RegisterTxtogType) SetRsvd0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxtogFieldRsvd0Mask)|(uint32(value)<<RegisterTxtogFieldRsvd0Shift))
}

const (
	RegisterTxtogFieldTxcal45dnShift = 8
	RegisterTxtogFieldTxcal45dnMask  = 0xf00
)

// GetTxcal45dn Decode to select a 45-Ohm resistance to the USB_DN output pin
func (r *RegisterTxtogType) GetTxcal45dn() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxtogFieldTxcal45dnMask) >> RegisterTxtogFieldTxcal45dnShift)
}

// SetTxcal45dn Decode to select a 45-Ohm resistance to the USB_DN output pin
func (r *RegisterTxtogType) SetTxcal45dn(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxtogFieldTxcal45dnMask)|(uint32(value)<<RegisterTxtogFieldTxcal45dnShift))
}

const (
	RegisterTxtogFieldRsvd1Shift = 12
	RegisterTxtogFieldRsvd1Mask  = 0xf000
)

// GetRsvd1 Reserved. Note: This bit should remain clear.
func (r *RegisterTxtogType) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxtogFieldRsvd1Mask) >> RegisterTxtogFieldRsvd1Shift)
}

// SetRsvd1 Reserved. Note: This bit should remain clear.
func (r *RegisterTxtogType) SetRsvd1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxtogFieldRsvd1Mask)|(uint32(value)<<RegisterTxtogFieldRsvd1Shift))
}

const (
	RegisterTxtogFieldTxcal45dpShift = 16
	RegisterTxtogFieldTxcal45dpMask  = 0xf0000
)

// GetTxcal45dp Decode to select a 45-Ohm resistance to the USB_DP output pin
func (r *RegisterTxtogType) GetTxcal45dp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxtogFieldTxcal45dpMask) >> RegisterTxtogFieldTxcal45dpShift)
}

// SetTxcal45dp Decode to select a 45-Ohm resistance to the USB_DP output pin
func (r *RegisterTxtogType) SetTxcal45dp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxtogFieldTxcal45dpMask)|(uint32(value)<<RegisterTxtogFieldTxcal45dpShift))
}

const (
	RegisterTxtogFieldRsvd2Shift = 20
	RegisterTxtogFieldRsvd2Mask  = 0x3f00000
)

// GetRsvd2 Reserved.
func (r *RegisterTxtogType) GetRsvd2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxtogFieldRsvd2Mask) >> RegisterTxtogFieldRsvd2Shift)
}

const (
	RegisterTxtogFieldUsbphytxedgectrlShift = 26
	RegisterTxtogFieldUsbphytxedgectrlMask  = 0x1c000000
)

// GetUsbphytxedgectrl Controls the edge-rate of the current sensing transistors used in HS transmit
func (r *RegisterTxtogType) GetUsbphytxedgectrl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxtogFieldUsbphytxedgectrlMask) >> RegisterTxtogFieldUsbphytxedgectrlShift)
}

// SetUsbphytxedgectrl Controls the edge-rate of the current sensing transistors used in HS transmit
func (r *RegisterTxtogType) SetUsbphytxedgectrl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxtogFieldUsbphytxedgectrlMask)|(uint32(value)<<RegisterTxtogFieldUsbphytxedgectrlShift))
}

const (
	RegisterTxtogFieldRsvd5Shift = 29
	RegisterTxtogFieldRsvd5Mask  = 0xe0000000
)

// GetRsvd5 Reserved.
func (r *RegisterTxtogType) GetRsvd5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxtogFieldRsvd5Mask) >> RegisterTxtogFieldRsvd5Shift)
}

// RegisterRxType USB PHY Receiver Control Register
type RegisterRxType uint32

func (r *RegisterRxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxFieldEnvadjShift = 0
	RegisterRxFieldEnvadjMask  = 0x7
)

// GetEnvadj The ENVADJ field adjusts the trip point for the envelope detector
func (r *RegisterRxType) GetEnvadj() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxFieldEnvadjMask) >> RegisterRxFieldEnvadjShift)
}

// SetEnvadj The ENVADJ field adjusts the trip point for the envelope detector
func (r *RegisterRxType) SetEnvadj(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxFieldEnvadjMask)|(uint32(value)<<RegisterRxFieldEnvadjShift))
}

const (
	RegisterRxFieldRsvd0Shift = 3
	RegisterRxFieldRsvd0Mask  = 0x8
)

// GetRsvd0 Reserved.
func (r *RegisterRxType) GetRsvd0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxFieldRsvd0Mask) != 0
}

const (
	RegisterRxFieldDisconadjShift = 4
	RegisterRxFieldDisconadjMask  = 0x70
)

// GetDisconadj The DISCONADJ field adjusts the trip point for the disconnect detector: 000 = Trip-Level Voltage is 0
func (r *RegisterRxType) GetDisconadj() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxFieldDisconadjMask) >> RegisterRxFieldDisconadjShift)
}

// SetDisconadj The DISCONADJ field adjusts the trip point for the disconnect detector: 000 = Trip-Level Voltage is 0
func (r *RegisterRxType) SetDisconadj(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxFieldDisconadjMask)|(uint32(value)<<RegisterRxFieldDisconadjShift))
}

const (
	RegisterRxFieldRsvd1Shift = 7
	RegisterRxFieldRsvd1Mask  = 0x3fff80
)

// GetRsvd1 Reserved.
func (r *RegisterRxType) GetRsvd1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRxFieldRsvd1Mask) >> RegisterRxFieldRsvd1Shift)
}

const (
	RegisterRxFieldRxdbypassShift = 22
	RegisterRxFieldRxdbypassMask  = 0x400000
)

// GetRxdbypass 0 = Normal operation
func (r *RegisterRxType) GetRxdbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxFieldRxdbypassMask) != 0
}

// SetRxdbypass 0 = Normal operation
func (r *RegisterRxType) SetRxdbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxFieldRxdbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxFieldRxdbypassMask)
	}
}

const (
	RegisterRxFieldRsvd2Shift = 23
	RegisterRxFieldRsvd2Mask  = 0xff800000
)

// GetRsvd2 Reserved.
func (r *RegisterRxType) GetRsvd2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRxFieldRsvd2Mask) >> RegisterRxFieldRsvd2Shift)
}

// RegisterRxsetType USB PHY Receiver Control Register
type RegisterRxsetType uint32

func (r *RegisterRxsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxsetFieldEnvadjShift = 0
	RegisterRxsetFieldEnvadjMask  = 0x7
)

// GetEnvadj The ENVADJ field adjusts the trip point for the envelope detector
func (r *RegisterRxsetType) GetEnvadj() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxsetFieldEnvadjMask) >> RegisterRxsetFieldEnvadjShift)
}

// SetEnvadj The ENVADJ field adjusts the trip point for the envelope detector
func (r *RegisterRxsetType) SetEnvadj(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxsetFieldEnvadjMask)|(uint32(value)<<RegisterRxsetFieldEnvadjShift))
}

const (
	RegisterRxsetFieldRsvd0Shift = 3
	RegisterRxsetFieldRsvd0Mask  = 0x8
)

// GetRsvd0 Reserved.
func (r *RegisterRxsetType) GetRsvd0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxsetFieldRsvd0Mask) != 0
}

const (
	RegisterRxsetFieldDisconadjShift = 4
	RegisterRxsetFieldDisconadjMask  = 0x70
)

// GetDisconadj The DISCONADJ field adjusts the trip point for the disconnect detector: 000 = Trip-Level Voltage is 0
func (r *RegisterRxsetType) GetDisconadj() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxsetFieldDisconadjMask) >> RegisterRxsetFieldDisconadjShift)
}

// SetDisconadj The DISCONADJ field adjusts the trip point for the disconnect detector: 000 = Trip-Level Voltage is 0
func (r *RegisterRxsetType) SetDisconadj(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxsetFieldDisconadjMask)|(uint32(value)<<RegisterRxsetFieldDisconadjShift))
}

const (
	RegisterRxsetFieldRsvd1Shift = 7
	RegisterRxsetFieldRsvd1Mask  = 0x3fff80
)

// GetRsvd1 Reserved.
func (r *RegisterRxsetType) GetRsvd1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRxsetFieldRsvd1Mask) >> RegisterRxsetFieldRsvd1Shift)
}

const (
	RegisterRxsetFieldRxdbypassShift = 22
	RegisterRxsetFieldRxdbypassMask  = 0x400000
)

// GetRxdbypass 0 = Normal operation
func (r *RegisterRxsetType) GetRxdbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxsetFieldRxdbypassMask) != 0
}

// SetRxdbypass 0 = Normal operation
func (r *RegisterRxsetType) SetRxdbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxsetFieldRxdbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxsetFieldRxdbypassMask)
	}
}

const (
	RegisterRxsetFieldRsvd2Shift = 23
	RegisterRxsetFieldRsvd2Mask  = 0xff800000
)

// GetRsvd2 Reserved.
func (r *RegisterRxsetType) GetRsvd2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRxsetFieldRsvd2Mask) >> RegisterRxsetFieldRsvd2Shift)
}

// RegisterRxclrType USB PHY Receiver Control Register
type RegisterRxclrType uint32

func (r *RegisterRxclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxclrFieldEnvadjShift = 0
	RegisterRxclrFieldEnvadjMask  = 0x7
)

// GetEnvadj The ENVADJ field adjusts the trip point for the envelope detector
func (r *RegisterRxclrType) GetEnvadj() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxclrFieldEnvadjMask) >> RegisterRxclrFieldEnvadjShift)
}

// SetEnvadj The ENVADJ field adjusts the trip point for the envelope detector
func (r *RegisterRxclrType) SetEnvadj(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxclrFieldEnvadjMask)|(uint32(value)<<RegisterRxclrFieldEnvadjShift))
}

const (
	RegisterRxclrFieldRsvd0Shift = 3
	RegisterRxclrFieldRsvd0Mask  = 0x8
)

// GetRsvd0 Reserved.
func (r *RegisterRxclrType) GetRsvd0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxclrFieldRsvd0Mask) != 0
}

const (
	RegisterRxclrFieldDisconadjShift = 4
	RegisterRxclrFieldDisconadjMask  = 0x70
)

// GetDisconadj The DISCONADJ field adjusts the trip point for the disconnect detector: 000 = Trip-Level Voltage is 0
func (r *RegisterRxclrType) GetDisconadj() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxclrFieldDisconadjMask) >> RegisterRxclrFieldDisconadjShift)
}

// SetDisconadj The DISCONADJ field adjusts the trip point for the disconnect detector: 000 = Trip-Level Voltage is 0
func (r *RegisterRxclrType) SetDisconadj(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxclrFieldDisconadjMask)|(uint32(value)<<RegisterRxclrFieldDisconadjShift))
}

const (
	RegisterRxclrFieldRsvd1Shift = 7
	RegisterRxclrFieldRsvd1Mask  = 0x3fff80
)

// GetRsvd1 Reserved.
func (r *RegisterRxclrType) GetRsvd1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRxclrFieldRsvd1Mask) >> RegisterRxclrFieldRsvd1Shift)
}

const (
	RegisterRxclrFieldRxdbypassShift = 22
	RegisterRxclrFieldRxdbypassMask  = 0x400000
)

// GetRxdbypass 0 = Normal operation
func (r *RegisterRxclrType) GetRxdbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxclrFieldRxdbypassMask) != 0
}

// SetRxdbypass 0 = Normal operation
func (r *RegisterRxclrType) SetRxdbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxclrFieldRxdbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxclrFieldRxdbypassMask)
	}
}

const (
	RegisterRxclrFieldRsvd2Shift = 23
	RegisterRxclrFieldRsvd2Mask  = 0xff800000
)

// GetRsvd2 Reserved.
func (r *RegisterRxclrType) GetRsvd2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRxclrFieldRsvd2Mask) >> RegisterRxclrFieldRsvd2Shift)
}

// RegisterRxtogType USB PHY Receiver Control Register
type RegisterRxtogType uint32

func (r *RegisterRxtogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxtogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxtogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxtogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxtogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxtogFieldEnvadjShift = 0
	RegisterRxtogFieldEnvadjMask  = 0x7
)

// GetEnvadj The ENVADJ field adjusts the trip point for the envelope detector
func (r *RegisterRxtogType) GetEnvadj() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxtogFieldEnvadjMask) >> RegisterRxtogFieldEnvadjShift)
}

// SetEnvadj The ENVADJ field adjusts the trip point for the envelope detector
func (r *RegisterRxtogType) SetEnvadj(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxtogFieldEnvadjMask)|(uint32(value)<<RegisterRxtogFieldEnvadjShift))
}

const (
	RegisterRxtogFieldRsvd0Shift = 3
	RegisterRxtogFieldRsvd0Mask  = 0x8
)

// GetRsvd0 Reserved.
func (r *RegisterRxtogType) GetRsvd0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxtogFieldRsvd0Mask) != 0
}

const (
	RegisterRxtogFieldDisconadjShift = 4
	RegisterRxtogFieldDisconadjMask  = 0x70
)

// GetDisconadj The DISCONADJ field adjusts the trip point for the disconnect detector: 000 = Trip-Level Voltage is 0
func (r *RegisterRxtogType) GetDisconadj() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxtogFieldDisconadjMask) >> RegisterRxtogFieldDisconadjShift)
}

// SetDisconadj The DISCONADJ field adjusts the trip point for the disconnect detector: 000 = Trip-Level Voltage is 0
func (r *RegisterRxtogType) SetDisconadj(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxtogFieldDisconadjMask)|(uint32(value)<<RegisterRxtogFieldDisconadjShift))
}

const (
	RegisterRxtogFieldRsvd1Shift = 7
	RegisterRxtogFieldRsvd1Mask  = 0x3fff80
)

// GetRsvd1 Reserved.
func (r *RegisterRxtogType) GetRsvd1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRxtogFieldRsvd1Mask) >> RegisterRxtogFieldRsvd1Shift)
}

const (
	RegisterRxtogFieldRxdbypassShift = 22
	RegisterRxtogFieldRxdbypassMask  = 0x400000
)

// GetRxdbypass 0 = Normal operation
func (r *RegisterRxtogType) GetRxdbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxtogFieldRxdbypassMask) != 0
}

// SetRxdbypass 0 = Normal operation
func (r *RegisterRxtogType) SetRxdbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxtogFieldRxdbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxtogFieldRxdbypassMask)
	}
}

const (
	RegisterRxtogFieldRsvd2Shift = 23
	RegisterRxtogFieldRsvd2Mask  = 0xff800000
)

// GetRsvd2 Reserved.
func (r *RegisterRxtogType) GetRsvd2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRxtogFieldRsvd2Mask) >> RegisterRxtogFieldRsvd2Shift)
}

// RegisterCtrlType USB PHY General Control Register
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
	RegisterCtrlFieldEnotgidchgirqShift = 0
	RegisterCtrlFieldEnotgidchgirqMask  = 0x1
)

// GetEnotgidchgirq Enable OTG_ID_CHG_IRQ.
func (r *RegisterCtrlType) GetEnotgidchgirq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldEnotgidchgirqMask) != 0
}

// SetEnotgidchgirq Enable OTG_ID_CHG_IRQ.
func (r *RegisterCtrlType) SetEnotgidchgirq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldEnotgidchgirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldEnotgidchgirqMask)
	}
}

const (
	RegisterCtrlFieldEnhostdiscondetectShift = 1
	RegisterCtrlFieldEnhostdiscondetectMask  = 0x2
)

// GetEnhostdiscondetect For host mode, enables high-speed disconnect detector
func (r *RegisterCtrlType) GetEnhostdiscondetect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldEnhostdiscondetectMask) != 0
}

// SetEnhostdiscondetect For host mode, enables high-speed disconnect detector
func (r *RegisterCtrlType) SetEnhostdiscondetect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldEnhostdiscondetectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldEnhostdiscondetectMask)
	}
}

const (
	RegisterCtrlFieldEnirqhostdisconShift = 2
	RegisterCtrlFieldEnirqhostdisconMask  = 0x4
)

// GetEnirqhostdiscon Enables interrupt for detection of disconnection to Device when in high-speed host mode
func (r *RegisterCtrlType) GetEnirqhostdiscon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldEnirqhostdisconMask) != 0
}

// SetEnirqhostdiscon Enables interrupt for detection of disconnection to Device when in high-speed host mode
func (r *RegisterCtrlType) SetEnirqhostdiscon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldEnirqhostdisconMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldEnirqhostdisconMask)
	}
}

const (
	RegisterCtrlFieldHostdiscondetectirqShift = 3
	RegisterCtrlFieldHostdiscondetectirqMask  = 0x8
)

// GetHostdiscondetectirq Indicates that the device has disconnected in high-speed mode
func (r *RegisterCtrlType) GetHostdiscondetectirq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldHostdiscondetectirqMask) != 0
}

// SetHostdiscondetectirq Indicates that the device has disconnected in high-speed mode
func (r *RegisterCtrlType) SetHostdiscondetectirq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldHostdiscondetectirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldHostdiscondetectirqMask)
	}
}

const (
	RegisterCtrlFieldEndevplugindetectShift = 4
	RegisterCtrlFieldEndevplugindetectMask  = 0x10
)

// GetEndevplugindetect For device mode, enables 200-KOhm pullups for detecting connectivity to the host.
func (r *RegisterCtrlType) GetEndevplugindetect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldEndevplugindetectMask) != 0
}

// SetEndevplugindetect For device mode, enables 200-KOhm pullups for detecting connectivity to the host.
func (r *RegisterCtrlType) SetEndevplugindetect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldEndevplugindetectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldEndevplugindetectMask)
	}
}

const (
	RegisterCtrlFieldDevpluginpolarityShift = 5
	RegisterCtrlFieldDevpluginpolarityMask  = 0x20
)

// GetDevpluginpolarity For device mode, if this bit is cleared to 0, then it trips the interrupt if the device is plugged in
func (r *RegisterCtrlType) GetDevpluginpolarity() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldDevpluginpolarityMask) != 0
}

// SetDevpluginpolarity For device mode, if this bit is cleared to 0, then it trips the interrupt if the device is plugged in
func (r *RegisterCtrlType) SetDevpluginpolarity(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldDevpluginpolarityMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldDevpluginpolarityMask)
	}
}

const (
	RegisterCtrlFieldOtgidchgirqShift = 6
	RegisterCtrlFieldOtgidchgirqMask  = 0x40
)

// GetOtgidchgirq OTG ID change interrupt. Indicates the value of ID pin changed.
func (r *RegisterCtrlType) GetOtgidchgirq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldOtgidchgirqMask) != 0
}

// SetOtgidchgirq OTG ID change interrupt. Indicates the value of ID pin changed.
func (r *RegisterCtrlType) SetOtgidchgirq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldOtgidchgirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldOtgidchgirqMask)
	}
}

const (
	RegisterCtrlFieldEnotgiddetectShift = 7
	RegisterCtrlFieldEnotgiddetectMask  = 0x80
)

// GetEnotgiddetect Enables circuit to detect resistance of MiniAB ID pin.
func (r *RegisterCtrlType) GetEnotgiddetect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldEnotgiddetectMask) != 0
}

// SetEnotgiddetect Enables circuit to detect resistance of MiniAB ID pin.
func (r *RegisterCtrlType) SetEnotgiddetect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldEnotgiddetectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldEnotgiddetectMask)
	}
}

const (
	RegisterCtrlFieldResumeirqstickyShift = 8
	RegisterCtrlFieldResumeirqstickyMask  = 0x100
)

// GetResumeirqsticky Set to 1 will make RESUME_IRQ bit a sticky bit until software clear it
func (r *RegisterCtrlType) GetResumeirqsticky() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldResumeirqstickyMask) != 0
}

// SetResumeirqsticky Set to 1 will make RESUME_IRQ bit a sticky bit until software clear it
func (r *RegisterCtrlType) SetResumeirqsticky(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldResumeirqstickyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldResumeirqstickyMask)
	}
}

const (
	RegisterCtrlFieldEnirqresumedetectShift = 9
	RegisterCtrlFieldEnirqresumedetectMask  = 0x200
)

// GetEnirqresumedetect Enables interrupt for detection of a non-J state on the USB line
func (r *RegisterCtrlType) GetEnirqresumedetect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldEnirqresumedetectMask) != 0
}

// SetEnirqresumedetect Enables interrupt for detection of a non-J state on the USB line
func (r *RegisterCtrlType) SetEnirqresumedetect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldEnirqresumedetectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldEnirqresumedetectMask)
	}
}

const (
	RegisterCtrlFieldResumeirqShift = 10
	RegisterCtrlFieldResumeirqMask  = 0x400
)

// GetResumeirq Indicates that the host is sending a wake-up after suspend
func (r *RegisterCtrlType) GetResumeirq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldResumeirqMask) != 0
}

// SetResumeirq Indicates that the host is sending a wake-up after suspend
func (r *RegisterCtrlType) SetResumeirq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldResumeirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldResumeirqMask)
	}
}

const (
	RegisterCtrlFieldEnirqdevpluginShift = 11
	RegisterCtrlFieldEnirqdevpluginMask  = 0x800
)

// GetEnirqdevplugin Enables interrupt for the detection of connectivity to the USB line.
func (r *RegisterCtrlType) GetEnirqdevplugin() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldEnirqdevpluginMask) != 0
}

// SetEnirqdevplugin Enables interrupt for the detection of connectivity to the USB line.
func (r *RegisterCtrlType) SetEnirqdevplugin(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldEnirqdevpluginMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldEnirqdevpluginMask)
	}
}

const (
	RegisterCtrlFieldDevpluginirqShift = 12
	RegisterCtrlFieldDevpluginirqMask  = 0x1000
)

// GetDevpluginirq Indicates that the device is connected
func (r *RegisterCtrlType) GetDevpluginirq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldDevpluginirqMask) != 0
}

// SetDevpluginirq Indicates that the device is connected
func (r *RegisterCtrlType) SetDevpluginirq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldDevpluginirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldDevpluginirqMask)
	}
}

const (
	RegisterCtrlFieldDataonlradcShift = 13
	RegisterCtrlFieldDataonlradcMask  = 0x2000
)

// GetDataonlradc Enables the LRADC to monitor USB_DP and USB_DM. This is for use in non-USB modes only.
func (r *RegisterCtrlType) GetDataonlradc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldDataonlradcMask) != 0
}

// SetDataonlradc Enables the LRADC to monitor USB_DP and USB_DM. This is for use in non-USB modes only.
func (r *RegisterCtrlType) SetDataonlradc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldDataonlradcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldDataonlradcMask)
	}
}

const (
	RegisterCtrlFieldEnutmilevel2Shift = 14
	RegisterCtrlFieldEnutmilevel2Mask  = 0x4000
)

// GetEnutmilevel2 Enables UTMI+ Level2. This should be enabled if needs to support LS device
func (r *RegisterCtrlType) GetEnutmilevel2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldEnutmilevel2Mask) != 0
}

// SetEnutmilevel2 Enables UTMI+ Level2. This should be enabled if needs to support LS device
func (r *RegisterCtrlType) SetEnutmilevel2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldEnutmilevel2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldEnutmilevel2Mask)
	}
}

const (
	RegisterCtrlFieldEnutmilevel3Shift = 15
	RegisterCtrlFieldEnutmilevel3Mask  = 0x8000
)

// GetEnutmilevel3 Enables UTMI+ Level3
func (r *RegisterCtrlType) GetEnutmilevel3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldEnutmilevel3Mask) != 0
}

// SetEnutmilevel3 Enables UTMI+ Level3
func (r *RegisterCtrlType) SetEnutmilevel3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldEnutmilevel3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldEnutmilevel3Mask)
	}
}

const (
	RegisterCtrlFieldEnirqwakeupShift = 16
	RegisterCtrlFieldEnirqwakeupMask  = 0x10000
)

// GetEnirqwakeup Enables interrupt for the wakeup events.
func (r *RegisterCtrlType) GetEnirqwakeup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldEnirqwakeupMask) != 0
}

// SetEnirqwakeup Enables interrupt for the wakeup events.
func (r *RegisterCtrlType) SetEnirqwakeup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldEnirqwakeupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldEnirqwakeupMask)
	}
}

const (
	RegisterCtrlFieldWakeupirqShift = 17
	RegisterCtrlFieldWakeupirqMask  = 0x20000
)

// GetWakeupirq Indicates that there is a wakeup event
func (r *RegisterCtrlType) GetWakeupirq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldWakeupirqMask) != 0
}

// SetWakeupirq Indicates that there is a wakeup event
func (r *RegisterCtrlType) SetWakeupirq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldWakeupirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldWakeupirqMask)
	}
}

const (
	RegisterCtrlFieldEnautopwronpllShift = 18
	RegisterCtrlFieldEnautopwronpllMask  = 0x40000
)

// GetEnautopwronpll Enables the feature to auto-enable the POWER bit of HW_CLKCTRL_PLLxCTRL0 if there is wakeup event if USB is suspended
func (r *RegisterCtrlType) GetEnautopwronpll() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldEnautopwronpllMask) != 0
}

// SetEnautopwronpll Enables the feature to auto-enable the POWER bit of HW_CLKCTRL_PLLxCTRL0 if there is wakeup event if USB is suspended
func (r *RegisterCtrlType) SetEnautopwronpll(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldEnautopwronpllMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldEnautopwronpllMask)
	}
}

const (
	RegisterCtrlFieldEnautoclrclkgateShift = 19
	RegisterCtrlFieldEnautoclrclkgateMask  = 0x80000
)

// GetEnautoclrclkgate Enables the feature to auto-clear the CLKGATE bit if there is wakeup event while USB is suspended
func (r *RegisterCtrlType) GetEnautoclrclkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldEnautoclrclkgateMask) != 0
}

// SetEnautoclrclkgate Enables the feature to auto-clear the CLKGATE bit if there is wakeup event while USB is suspended
func (r *RegisterCtrlType) SetEnautoclrclkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldEnautoclrclkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldEnautoclrclkgateMask)
	}
}

const (
	RegisterCtrlFieldEnautoclrphypwdShift = 20
	RegisterCtrlFieldEnautoclrphypwdMask  = 0x100000
)

// GetEnautoclrphypwd Enables the feature to auto-clear the PWD register bits in USBPHYx_PWD if there is wakeup event while USB is suspended
func (r *RegisterCtrlType) GetEnautoclrphypwd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldEnautoclrphypwdMask) != 0
}

// SetEnautoclrphypwd Enables the feature to auto-clear the PWD register bits in USBPHYx_PWD if there is wakeup event while USB is suspended
func (r *RegisterCtrlType) SetEnautoclrphypwd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldEnautoclrphypwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldEnautoclrphypwdMask)
	}
}

const (
	RegisterCtrlFieldEndpdmchgwkupShift = 21
	RegisterCtrlFieldEndpdmchgwkupMask  = 0x200000
)

// GetEndpdmchgwkup Enables the feature to wakeup USB if DP/DM is toggled when USB is suspended
func (r *RegisterCtrlType) GetEndpdmchgwkup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldEndpdmchgwkupMask) != 0
}

// SetEndpdmchgwkup Enables the feature to wakeup USB if DP/DM is toggled when USB is suspended
func (r *RegisterCtrlType) SetEndpdmchgwkup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldEndpdmchgwkupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldEndpdmchgwkupMask)
	}
}

const (
	RegisterCtrlFieldEnidchgwkupShift = 22
	RegisterCtrlFieldEnidchgwkupMask  = 0x400000
)

// GetEnidchgwkup Enables the feature to wakeup USB if ID is toggled when USB is suspended.
func (r *RegisterCtrlType) GetEnidchgwkup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldEnidchgwkupMask) != 0
}

// SetEnidchgwkup Enables the feature to wakeup USB if ID is toggled when USB is suspended.
func (r *RegisterCtrlType) SetEnidchgwkup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldEnidchgwkupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldEnidchgwkupMask)
	}
}

const (
	RegisterCtrlFieldEnvbuschgwkupShift = 23
	RegisterCtrlFieldEnvbuschgwkupMask  = 0x800000
)

// GetEnvbuschgwkup Enables the feature to wakeup USB if VBUS is toggled when USB is suspended.
func (r *RegisterCtrlType) GetEnvbuschgwkup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldEnvbuschgwkupMask) != 0
}

// SetEnvbuschgwkup Enables the feature to wakeup USB if VBUS is toggled when USB is suspended.
func (r *RegisterCtrlType) SetEnvbuschgwkup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldEnvbuschgwkupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldEnvbuschgwkupMask)
	}
}

const (
	RegisterCtrlFieldFsdllrstenShift = 24
	RegisterCtrlFieldFsdllrstenMask  = 0x1000000
)

// GetFsdllrsten Enables the feature to reset the FSDLL lock detection logic at the end of each TX packet.
func (r *RegisterCtrlType) GetFsdllrsten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldFsdllrstenMask) != 0
}

// SetFsdllrsten Enables the feature to reset the FSDLL lock detection logic at the end of each TX packet.
func (r *RegisterCtrlType) SetFsdllrsten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldFsdllrstenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldFsdllrstenMask)
	}
}

const (
	RegisterCtrlFieldRsvd1Shift = 25
	RegisterCtrlFieldRsvd1Mask  = 0x6000000
)

// GetRsvd1 Reserved.
func (r *RegisterCtrlType) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldRsvd1Mask) >> RegisterCtrlFieldRsvd1Shift)
}

const (
	RegisterCtrlFieldOtgidvalueShift = 27
	RegisterCtrlFieldOtgidvalueMask  = 0x8000000
)

// GetOtgidvalue Almost same as OTGID_STATUS in USBPHYx_STATUS Register
func (r *RegisterCtrlType) GetOtgidvalue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldOtgidvalueMask) != 0
}

const (
	RegisterCtrlFieldHostforcelsse0Shift = 28
	RegisterCtrlFieldHostforcelsse0Mask  = 0x10000000
)

// GetHostforcelsse0 Forces the next FS packet that is transmitted to have a EOP with LS timing
func (r *RegisterCtrlType) GetHostforcelsse0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldHostforcelsse0Mask) != 0
}

// SetHostforcelsse0 Forces the next FS packet that is transmitted to have a EOP with LS timing
func (r *RegisterCtrlType) SetHostforcelsse0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldHostforcelsse0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldHostforcelsse0Mask)
	}
}

const (
	RegisterCtrlFieldUtmisuspendmShift = 29
	RegisterCtrlFieldUtmisuspendmMask  = 0x20000000
)

// GetUtmisuspendm Used by the PHY to indicate a powered-down state
func (r *RegisterCtrlType) GetUtmisuspendm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldUtmisuspendmMask) != 0
}

const (
	RegisterCtrlFieldClkgateShift = 30
	RegisterCtrlFieldClkgateMask  = 0x40000000
)

// GetClkgate Gate UTMI Clocks
func (r *RegisterCtrlType) GetClkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldClkgateMask) != 0
}

// SetClkgate Gate UTMI Clocks
func (r *RegisterCtrlType) SetClkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldClkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldClkgateMask)
	}
}

const (
	RegisterCtrlFieldSftrstShift = 31
	RegisterCtrlFieldSftrstMask  = 0x80000000
)

// GetSftrst Writing a 1 to this bit will soft-reset the USBPHYx_PWD, USBPHYx_TX, USBPHYx_RX, and USBPHYx_CTRL registers
func (r *RegisterCtrlType) GetSftrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSftrstMask) != 0
}

// SetSftrst Writing a 1 to this bit will soft-reset the USBPHYx_PWD, USBPHYx_TX, USBPHYx_RX, and USBPHYx_CTRL registers
func (r *RegisterCtrlType) SetSftrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldSftrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSftrstMask)
	}
}

// RegisterCtrlsetType USB PHY General Control Register
type RegisterCtrlsetType uint32

func (r *RegisterCtrlsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrlsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrlsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrlsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrlsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrlsetFieldEnotgidchgirqShift = 0
	RegisterCtrlsetFieldEnotgidchgirqMask  = 0x1
)

// GetEnotgidchgirq Enable OTG_ID_CHG_IRQ.
func (r *RegisterCtrlsetType) GetEnotgidchgirq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldEnotgidchgirqMask) != 0
}

// SetEnotgidchgirq Enable OTG_ID_CHG_IRQ.
func (r *RegisterCtrlsetType) SetEnotgidchgirq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldEnotgidchgirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldEnotgidchgirqMask)
	}
}

const (
	RegisterCtrlsetFieldEnhostdiscondetectShift = 1
	RegisterCtrlsetFieldEnhostdiscondetectMask  = 0x2
)

// GetEnhostdiscondetect For host mode, enables high-speed disconnect detector
func (r *RegisterCtrlsetType) GetEnhostdiscondetect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldEnhostdiscondetectMask) != 0
}

// SetEnhostdiscondetect For host mode, enables high-speed disconnect detector
func (r *RegisterCtrlsetType) SetEnhostdiscondetect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldEnhostdiscondetectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldEnhostdiscondetectMask)
	}
}

const (
	RegisterCtrlsetFieldEnirqhostdisconShift = 2
	RegisterCtrlsetFieldEnirqhostdisconMask  = 0x4
)

// GetEnirqhostdiscon Enables interrupt for detection of disconnection to Device when in high-speed host mode
func (r *RegisterCtrlsetType) GetEnirqhostdiscon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldEnirqhostdisconMask) != 0
}

// SetEnirqhostdiscon Enables interrupt for detection of disconnection to Device when in high-speed host mode
func (r *RegisterCtrlsetType) SetEnirqhostdiscon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldEnirqhostdisconMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldEnirqhostdisconMask)
	}
}

const (
	RegisterCtrlsetFieldHostdiscondetectirqShift = 3
	RegisterCtrlsetFieldHostdiscondetectirqMask  = 0x8
)

// GetHostdiscondetectirq Indicates that the device has disconnected in high-speed mode
func (r *RegisterCtrlsetType) GetHostdiscondetectirq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldHostdiscondetectirqMask) != 0
}

// SetHostdiscondetectirq Indicates that the device has disconnected in high-speed mode
func (r *RegisterCtrlsetType) SetHostdiscondetectirq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldHostdiscondetectirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldHostdiscondetectirqMask)
	}
}

const (
	RegisterCtrlsetFieldEndevplugindetectShift = 4
	RegisterCtrlsetFieldEndevplugindetectMask  = 0x10
)

// GetEndevplugindetect For device mode, enables 200-KOhm pullups for detecting connectivity to the host.
func (r *RegisterCtrlsetType) GetEndevplugindetect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldEndevplugindetectMask) != 0
}

// SetEndevplugindetect For device mode, enables 200-KOhm pullups for detecting connectivity to the host.
func (r *RegisterCtrlsetType) SetEndevplugindetect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldEndevplugindetectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldEndevplugindetectMask)
	}
}

const (
	RegisterCtrlsetFieldDevpluginpolarityShift = 5
	RegisterCtrlsetFieldDevpluginpolarityMask  = 0x20
)

// GetDevpluginpolarity For device mode, if this bit is cleared to 0, then it trips the interrupt if the device is plugged in
func (r *RegisterCtrlsetType) GetDevpluginpolarity() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldDevpluginpolarityMask) != 0
}

// SetDevpluginpolarity For device mode, if this bit is cleared to 0, then it trips the interrupt if the device is plugged in
func (r *RegisterCtrlsetType) SetDevpluginpolarity(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldDevpluginpolarityMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldDevpluginpolarityMask)
	}
}

const (
	RegisterCtrlsetFieldOtgidchgirqShift = 6
	RegisterCtrlsetFieldOtgidchgirqMask  = 0x40
)

// GetOtgidchgirq OTG ID change interrupt. Indicates the value of ID pin changed.
func (r *RegisterCtrlsetType) GetOtgidchgirq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldOtgidchgirqMask) != 0
}

// SetOtgidchgirq OTG ID change interrupt. Indicates the value of ID pin changed.
func (r *RegisterCtrlsetType) SetOtgidchgirq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldOtgidchgirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldOtgidchgirqMask)
	}
}

const (
	RegisterCtrlsetFieldEnotgiddetectShift = 7
	RegisterCtrlsetFieldEnotgiddetectMask  = 0x80
)

// GetEnotgiddetect Enables circuit to detect resistance of MiniAB ID pin.
func (r *RegisterCtrlsetType) GetEnotgiddetect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldEnotgiddetectMask) != 0
}

// SetEnotgiddetect Enables circuit to detect resistance of MiniAB ID pin.
func (r *RegisterCtrlsetType) SetEnotgiddetect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldEnotgiddetectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldEnotgiddetectMask)
	}
}

const (
	RegisterCtrlsetFieldResumeirqstickyShift = 8
	RegisterCtrlsetFieldResumeirqstickyMask  = 0x100
)

// GetResumeirqsticky Set to 1 will make RESUME_IRQ bit a sticky bit until software clear it
func (r *RegisterCtrlsetType) GetResumeirqsticky() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldResumeirqstickyMask) != 0
}

// SetResumeirqsticky Set to 1 will make RESUME_IRQ bit a sticky bit until software clear it
func (r *RegisterCtrlsetType) SetResumeirqsticky(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldResumeirqstickyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldResumeirqstickyMask)
	}
}

const (
	RegisterCtrlsetFieldEnirqresumedetectShift = 9
	RegisterCtrlsetFieldEnirqresumedetectMask  = 0x200
)

// GetEnirqresumedetect Enables interrupt for detection of a non-J state on the USB line
func (r *RegisterCtrlsetType) GetEnirqresumedetect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldEnirqresumedetectMask) != 0
}

// SetEnirqresumedetect Enables interrupt for detection of a non-J state on the USB line
func (r *RegisterCtrlsetType) SetEnirqresumedetect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldEnirqresumedetectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldEnirqresumedetectMask)
	}
}

const (
	RegisterCtrlsetFieldResumeirqShift = 10
	RegisterCtrlsetFieldResumeirqMask  = 0x400
)

// GetResumeirq Indicates that the host is sending a wake-up after suspend
func (r *RegisterCtrlsetType) GetResumeirq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldResumeirqMask) != 0
}

// SetResumeirq Indicates that the host is sending a wake-up after suspend
func (r *RegisterCtrlsetType) SetResumeirq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldResumeirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldResumeirqMask)
	}
}

const (
	RegisterCtrlsetFieldEnirqdevpluginShift = 11
	RegisterCtrlsetFieldEnirqdevpluginMask  = 0x800
)

// GetEnirqdevplugin Enables interrupt for the detection of connectivity to the USB line.
func (r *RegisterCtrlsetType) GetEnirqdevplugin() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldEnirqdevpluginMask) != 0
}

// SetEnirqdevplugin Enables interrupt for the detection of connectivity to the USB line.
func (r *RegisterCtrlsetType) SetEnirqdevplugin(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldEnirqdevpluginMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldEnirqdevpluginMask)
	}
}

const (
	RegisterCtrlsetFieldDevpluginirqShift = 12
	RegisterCtrlsetFieldDevpluginirqMask  = 0x1000
)

// GetDevpluginirq Indicates that the device is connected
func (r *RegisterCtrlsetType) GetDevpluginirq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldDevpluginirqMask) != 0
}

// SetDevpluginirq Indicates that the device is connected
func (r *RegisterCtrlsetType) SetDevpluginirq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldDevpluginirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldDevpluginirqMask)
	}
}

const (
	RegisterCtrlsetFieldDataonlradcShift = 13
	RegisterCtrlsetFieldDataonlradcMask  = 0x2000
)

// GetDataonlradc Enables the LRADC to monitor USB_DP and USB_DM. This is for use in non-USB modes only.
func (r *RegisterCtrlsetType) GetDataonlradc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldDataonlradcMask) != 0
}

// SetDataonlradc Enables the LRADC to monitor USB_DP and USB_DM. This is for use in non-USB modes only.
func (r *RegisterCtrlsetType) SetDataonlradc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldDataonlradcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldDataonlradcMask)
	}
}

const (
	RegisterCtrlsetFieldEnutmilevel2Shift = 14
	RegisterCtrlsetFieldEnutmilevel2Mask  = 0x4000
)

// GetEnutmilevel2 Enables UTMI+ Level2. This should be enabled if needs to support LS device
func (r *RegisterCtrlsetType) GetEnutmilevel2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldEnutmilevel2Mask) != 0
}

// SetEnutmilevel2 Enables UTMI+ Level2. This should be enabled if needs to support LS device
func (r *RegisterCtrlsetType) SetEnutmilevel2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldEnutmilevel2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldEnutmilevel2Mask)
	}
}

const (
	RegisterCtrlsetFieldEnutmilevel3Shift = 15
	RegisterCtrlsetFieldEnutmilevel3Mask  = 0x8000
)

// GetEnutmilevel3 Enables UTMI+ Level3
func (r *RegisterCtrlsetType) GetEnutmilevel3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldEnutmilevel3Mask) != 0
}

// SetEnutmilevel3 Enables UTMI+ Level3
func (r *RegisterCtrlsetType) SetEnutmilevel3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldEnutmilevel3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldEnutmilevel3Mask)
	}
}

const (
	RegisterCtrlsetFieldEnirqwakeupShift = 16
	RegisterCtrlsetFieldEnirqwakeupMask  = 0x10000
)

// GetEnirqwakeup Enables interrupt for the wakeup events.
func (r *RegisterCtrlsetType) GetEnirqwakeup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldEnirqwakeupMask) != 0
}

// SetEnirqwakeup Enables interrupt for the wakeup events.
func (r *RegisterCtrlsetType) SetEnirqwakeup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldEnirqwakeupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldEnirqwakeupMask)
	}
}

const (
	RegisterCtrlsetFieldWakeupirqShift = 17
	RegisterCtrlsetFieldWakeupirqMask  = 0x20000
)

// GetWakeupirq Indicates that there is a wakeup event
func (r *RegisterCtrlsetType) GetWakeupirq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldWakeupirqMask) != 0
}

// SetWakeupirq Indicates that there is a wakeup event
func (r *RegisterCtrlsetType) SetWakeupirq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldWakeupirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldWakeupirqMask)
	}
}

const (
	RegisterCtrlsetFieldEnautopwronpllShift = 18
	RegisterCtrlsetFieldEnautopwronpllMask  = 0x40000
)

// GetEnautopwronpll Enables the feature to auto-enable the POWER bit of HW_CLKCTRL_PLLxCTRL0 if there is wakeup event if USB is suspended
func (r *RegisterCtrlsetType) GetEnautopwronpll() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldEnautopwronpllMask) != 0
}

// SetEnautopwronpll Enables the feature to auto-enable the POWER bit of HW_CLKCTRL_PLLxCTRL0 if there is wakeup event if USB is suspended
func (r *RegisterCtrlsetType) SetEnautopwronpll(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldEnautopwronpllMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldEnautopwronpllMask)
	}
}

const (
	RegisterCtrlsetFieldEnautoclrclkgateShift = 19
	RegisterCtrlsetFieldEnautoclrclkgateMask  = 0x80000
)

// GetEnautoclrclkgate Enables the feature to auto-clear the CLKGATE bit if there is wakeup event while USB is suspended
func (r *RegisterCtrlsetType) GetEnautoclrclkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldEnautoclrclkgateMask) != 0
}

// SetEnautoclrclkgate Enables the feature to auto-clear the CLKGATE bit if there is wakeup event while USB is suspended
func (r *RegisterCtrlsetType) SetEnautoclrclkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldEnautoclrclkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldEnautoclrclkgateMask)
	}
}

const (
	RegisterCtrlsetFieldEnautoclrphypwdShift = 20
	RegisterCtrlsetFieldEnautoclrphypwdMask  = 0x100000
)

// GetEnautoclrphypwd Enables the feature to auto-clear the PWD register bits in USBPHYx_PWD if there is wakeup event while USB is suspended
func (r *RegisterCtrlsetType) GetEnautoclrphypwd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldEnautoclrphypwdMask) != 0
}

// SetEnautoclrphypwd Enables the feature to auto-clear the PWD register bits in USBPHYx_PWD if there is wakeup event while USB is suspended
func (r *RegisterCtrlsetType) SetEnautoclrphypwd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldEnautoclrphypwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldEnautoclrphypwdMask)
	}
}

const (
	RegisterCtrlsetFieldEndpdmchgwkupShift = 21
	RegisterCtrlsetFieldEndpdmchgwkupMask  = 0x200000
)

// GetEndpdmchgwkup Enables the feature to wakeup USB if DP/DM is toggled when USB is suspended
func (r *RegisterCtrlsetType) GetEndpdmchgwkup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldEndpdmchgwkupMask) != 0
}

// SetEndpdmchgwkup Enables the feature to wakeup USB if DP/DM is toggled when USB is suspended
func (r *RegisterCtrlsetType) SetEndpdmchgwkup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldEndpdmchgwkupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldEndpdmchgwkupMask)
	}
}

const (
	RegisterCtrlsetFieldEnidchgwkupShift = 22
	RegisterCtrlsetFieldEnidchgwkupMask  = 0x400000
)

// GetEnidchgwkup Enables the feature to wakeup USB if ID is toggled when USB is suspended.
func (r *RegisterCtrlsetType) GetEnidchgwkup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldEnidchgwkupMask) != 0
}

// SetEnidchgwkup Enables the feature to wakeup USB if ID is toggled when USB is suspended.
func (r *RegisterCtrlsetType) SetEnidchgwkup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldEnidchgwkupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldEnidchgwkupMask)
	}
}

const (
	RegisterCtrlsetFieldEnvbuschgwkupShift = 23
	RegisterCtrlsetFieldEnvbuschgwkupMask  = 0x800000
)

// GetEnvbuschgwkup Enables the feature to wakeup USB if VBUS is toggled when USB is suspended.
func (r *RegisterCtrlsetType) GetEnvbuschgwkup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldEnvbuschgwkupMask) != 0
}

// SetEnvbuschgwkup Enables the feature to wakeup USB if VBUS is toggled when USB is suspended.
func (r *RegisterCtrlsetType) SetEnvbuschgwkup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldEnvbuschgwkupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldEnvbuschgwkupMask)
	}
}

const (
	RegisterCtrlsetFieldFsdllrstenShift = 24
	RegisterCtrlsetFieldFsdllrstenMask  = 0x1000000
)

// GetFsdllrsten Enables the feature to reset the FSDLL lock detection logic at the end of each TX packet.
func (r *RegisterCtrlsetType) GetFsdllrsten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldFsdllrstenMask) != 0
}

// SetFsdllrsten Enables the feature to reset the FSDLL lock detection logic at the end of each TX packet.
func (r *RegisterCtrlsetType) SetFsdllrsten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldFsdllrstenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldFsdllrstenMask)
	}
}

const (
	RegisterCtrlsetFieldRsvd1Shift = 25
	RegisterCtrlsetFieldRsvd1Mask  = 0x6000000
)

// GetRsvd1 Reserved.
func (r *RegisterCtrlsetType) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldRsvd1Mask) >> RegisterCtrlsetFieldRsvd1Shift)
}

const (
	RegisterCtrlsetFieldOtgidvalueShift = 27
	RegisterCtrlsetFieldOtgidvalueMask  = 0x8000000
)

// GetOtgidvalue Almost same as OTGID_STATUS in USBPHYx_STATUS Register
func (r *RegisterCtrlsetType) GetOtgidvalue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldOtgidvalueMask) != 0
}

const (
	RegisterCtrlsetFieldHostforcelsse0Shift = 28
	RegisterCtrlsetFieldHostforcelsse0Mask  = 0x10000000
)

// GetHostforcelsse0 Forces the next FS packet that is transmitted to have a EOP with LS timing
func (r *RegisterCtrlsetType) GetHostforcelsse0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldHostforcelsse0Mask) != 0
}

// SetHostforcelsse0 Forces the next FS packet that is transmitted to have a EOP with LS timing
func (r *RegisterCtrlsetType) SetHostforcelsse0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldHostforcelsse0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldHostforcelsse0Mask)
	}
}

const (
	RegisterCtrlsetFieldUtmisuspendmShift = 29
	RegisterCtrlsetFieldUtmisuspendmMask  = 0x20000000
)

// GetUtmisuspendm Used by the PHY to indicate a powered-down state
func (r *RegisterCtrlsetType) GetUtmisuspendm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldUtmisuspendmMask) != 0
}

const (
	RegisterCtrlsetFieldClkgateShift = 30
	RegisterCtrlsetFieldClkgateMask  = 0x40000000
)

// GetClkgate Gate UTMI Clocks
func (r *RegisterCtrlsetType) GetClkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldClkgateMask) != 0
}

// SetClkgate Gate UTMI Clocks
func (r *RegisterCtrlsetType) SetClkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldClkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldClkgateMask)
	}
}

const (
	RegisterCtrlsetFieldSftrstShift = 31
	RegisterCtrlsetFieldSftrstMask  = 0x80000000
)

// GetSftrst Writing a 1 to this bit will soft-reset the USBPHYx_PWD, USBPHYx_TX, USBPHYx_RX, and USBPHYx_CTRL registers
func (r *RegisterCtrlsetType) GetSftrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldSftrstMask) != 0
}

// SetSftrst Writing a 1 to this bit will soft-reset the USBPHYx_PWD, USBPHYx_TX, USBPHYx_RX, and USBPHYx_CTRL registers
func (r *RegisterCtrlsetType) SetSftrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldSftrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldSftrstMask)
	}
}

// RegisterCtrlclrType USB PHY General Control Register
type RegisterCtrlclrType uint32

func (r *RegisterCtrlclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrlclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrlclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrlclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrlclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrlclrFieldEnotgidchgirqShift = 0
	RegisterCtrlclrFieldEnotgidchgirqMask  = 0x1
)

// GetEnotgidchgirq Enable OTG_ID_CHG_IRQ.
func (r *RegisterCtrlclrType) GetEnotgidchgirq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldEnotgidchgirqMask) != 0
}

// SetEnotgidchgirq Enable OTG_ID_CHG_IRQ.
func (r *RegisterCtrlclrType) SetEnotgidchgirq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldEnotgidchgirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldEnotgidchgirqMask)
	}
}

const (
	RegisterCtrlclrFieldEnhostdiscondetectShift = 1
	RegisterCtrlclrFieldEnhostdiscondetectMask  = 0x2
)

// GetEnhostdiscondetect For host mode, enables high-speed disconnect detector
func (r *RegisterCtrlclrType) GetEnhostdiscondetect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldEnhostdiscondetectMask) != 0
}

// SetEnhostdiscondetect For host mode, enables high-speed disconnect detector
func (r *RegisterCtrlclrType) SetEnhostdiscondetect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldEnhostdiscondetectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldEnhostdiscondetectMask)
	}
}

const (
	RegisterCtrlclrFieldEnirqhostdisconShift = 2
	RegisterCtrlclrFieldEnirqhostdisconMask  = 0x4
)

// GetEnirqhostdiscon Enables interrupt for detection of disconnection to Device when in high-speed host mode
func (r *RegisterCtrlclrType) GetEnirqhostdiscon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldEnirqhostdisconMask) != 0
}

// SetEnirqhostdiscon Enables interrupt for detection of disconnection to Device when in high-speed host mode
func (r *RegisterCtrlclrType) SetEnirqhostdiscon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldEnirqhostdisconMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldEnirqhostdisconMask)
	}
}

const (
	RegisterCtrlclrFieldHostdiscondetectirqShift = 3
	RegisterCtrlclrFieldHostdiscondetectirqMask  = 0x8
)

// GetHostdiscondetectirq Indicates that the device has disconnected in high-speed mode
func (r *RegisterCtrlclrType) GetHostdiscondetectirq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldHostdiscondetectirqMask) != 0
}

// SetHostdiscondetectirq Indicates that the device has disconnected in high-speed mode
func (r *RegisterCtrlclrType) SetHostdiscondetectirq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldHostdiscondetectirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldHostdiscondetectirqMask)
	}
}

const (
	RegisterCtrlclrFieldEndevplugindetectShift = 4
	RegisterCtrlclrFieldEndevplugindetectMask  = 0x10
)

// GetEndevplugindetect For device mode, enables 200-KOhm pullups for detecting connectivity to the host.
func (r *RegisterCtrlclrType) GetEndevplugindetect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldEndevplugindetectMask) != 0
}

// SetEndevplugindetect For device mode, enables 200-KOhm pullups for detecting connectivity to the host.
func (r *RegisterCtrlclrType) SetEndevplugindetect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldEndevplugindetectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldEndevplugindetectMask)
	}
}

const (
	RegisterCtrlclrFieldDevpluginpolarityShift = 5
	RegisterCtrlclrFieldDevpluginpolarityMask  = 0x20
)

// GetDevpluginpolarity For device mode, if this bit is cleared to 0, then it trips the interrupt if the device is plugged in
func (r *RegisterCtrlclrType) GetDevpluginpolarity() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldDevpluginpolarityMask) != 0
}

// SetDevpluginpolarity For device mode, if this bit is cleared to 0, then it trips the interrupt if the device is plugged in
func (r *RegisterCtrlclrType) SetDevpluginpolarity(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldDevpluginpolarityMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldDevpluginpolarityMask)
	}
}

const (
	RegisterCtrlclrFieldOtgidchgirqShift = 6
	RegisterCtrlclrFieldOtgidchgirqMask  = 0x40
)

// GetOtgidchgirq OTG ID change interrupt. Indicates the value of ID pin changed.
func (r *RegisterCtrlclrType) GetOtgidchgirq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldOtgidchgirqMask) != 0
}

// SetOtgidchgirq OTG ID change interrupt. Indicates the value of ID pin changed.
func (r *RegisterCtrlclrType) SetOtgidchgirq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldOtgidchgirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldOtgidchgirqMask)
	}
}

const (
	RegisterCtrlclrFieldEnotgiddetectShift = 7
	RegisterCtrlclrFieldEnotgiddetectMask  = 0x80
)

// GetEnotgiddetect Enables circuit to detect resistance of MiniAB ID pin.
func (r *RegisterCtrlclrType) GetEnotgiddetect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldEnotgiddetectMask) != 0
}

// SetEnotgiddetect Enables circuit to detect resistance of MiniAB ID pin.
func (r *RegisterCtrlclrType) SetEnotgiddetect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldEnotgiddetectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldEnotgiddetectMask)
	}
}

const (
	RegisterCtrlclrFieldResumeirqstickyShift = 8
	RegisterCtrlclrFieldResumeirqstickyMask  = 0x100
)

// GetResumeirqsticky Set to 1 will make RESUME_IRQ bit a sticky bit until software clear it
func (r *RegisterCtrlclrType) GetResumeirqsticky() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldResumeirqstickyMask) != 0
}

// SetResumeirqsticky Set to 1 will make RESUME_IRQ bit a sticky bit until software clear it
func (r *RegisterCtrlclrType) SetResumeirqsticky(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldResumeirqstickyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldResumeirqstickyMask)
	}
}

const (
	RegisterCtrlclrFieldEnirqresumedetectShift = 9
	RegisterCtrlclrFieldEnirqresumedetectMask  = 0x200
)

// GetEnirqresumedetect Enables interrupt for detection of a non-J state on the USB line
func (r *RegisterCtrlclrType) GetEnirqresumedetect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldEnirqresumedetectMask) != 0
}

// SetEnirqresumedetect Enables interrupt for detection of a non-J state on the USB line
func (r *RegisterCtrlclrType) SetEnirqresumedetect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldEnirqresumedetectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldEnirqresumedetectMask)
	}
}

const (
	RegisterCtrlclrFieldResumeirqShift = 10
	RegisterCtrlclrFieldResumeirqMask  = 0x400
)

// GetResumeirq Indicates that the host is sending a wake-up after suspend
func (r *RegisterCtrlclrType) GetResumeirq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldResumeirqMask) != 0
}

// SetResumeirq Indicates that the host is sending a wake-up after suspend
func (r *RegisterCtrlclrType) SetResumeirq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldResumeirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldResumeirqMask)
	}
}

const (
	RegisterCtrlclrFieldEnirqdevpluginShift = 11
	RegisterCtrlclrFieldEnirqdevpluginMask  = 0x800
)

// GetEnirqdevplugin Enables interrupt for the detection of connectivity to the USB line.
func (r *RegisterCtrlclrType) GetEnirqdevplugin() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldEnirqdevpluginMask) != 0
}

// SetEnirqdevplugin Enables interrupt for the detection of connectivity to the USB line.
func (r *RegisterCtrlclrType) SetEnirqdevplugin(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldEnirqdevpluginMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldEnirqdevpluginMask)
	}
}

const (
	RegisterCtrlclrFieldDevpluginirqShift = 12
	RegisterCtrlclrFieldDevpluginirqMask  = 0x1000
)

// GetDevpluginirq Indicates that the device is connected
func (r *RegisterCtrlclrType) GetDevpluginirq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldDevpluginirqMask) != 0
}

// SetDevpluginirq Indicates that the device is connected
func (r *RegisterCtrlclrType) SetDevpluginirq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldDevpluginirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldDevpluginirqMask)
	}
}

const (
	RegisterCtrlclrFieldDataonlradcShift = 13
	RegisterCtrlclrFieldDataonlradcMask  = 0x2000
)

// GetDataonlradc Enables the LRADC to monitor USB_DP and USB_DM. This is for use in non-USB modes only.
func (r *RegisterCtrlclrType) GetDataonlradc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldDataonlradcMask) != 0
}

// SetDataonlradc Enables the LRADC to monitor USB_DP and USB_DM. This is for use in non-USB modes only.
func (r *RegisterCtrlclrType) SetDataonlradc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldDataonlradcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldDataonlradcMask)
	}
}

const (
	RegisterCtrlclrFieldEnutmilevel2Shift = 14
	RegisterCtrlclrFieldEnutmilevel2Mask  = 0x4000
)

// GetEnutmilevel2 Enables UTMI+ Level2. This should be enabled if needs to support LS device
func (r *RegisterCtrlclrType) GetEnutmilevel2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldEnutmilevel2Mask) != 0
}

// SetEnutmilevel2 Enables UTMI+ Level2. This should be enabled if needs to support LS device
func (r *RegisterCtrlclrType) SetEnutmilevel2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldEnutmilevel2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldEnutmilevel2Mask)
	}
}

const (
	RegisterCtrlclrFieldEnutmilevel3Shift = 15
	RegisterCtrlclrFieldEnutmilevel3Mask  = 0x8000
)

// GetEnutmilevel3 Enables UTMI+ Level3
func (r *RegisterCtrlclrType) GetEnutmilevel3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldEnutmilevel3Mask) != 0
}

// SetEnutmilevel3 Enables UTMI+ Level3
func (r *RegisterCtrlclrType) SetEnutmilevel3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldEnutmilevel3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldEnutmilevel3Mask)
	}
}

const (
	RegisterCtrlclrFieldEnirqwakeupShift = 16
	RegisterCtrlclrFieldEnirqwakeupMask  = 0x10000
)

// GetEnirqwakeup Enables interrupt for the wakeup events.
func (r *RegisterCtrlclrType) GetEnirqwakeup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldEnirqwakeupMask) != 0
}

// SetEnirqwakeup Enables interrupt for the wakeup events.
func (r *RegisterCtrlclrType) SetEnirqwakeup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldEnirqwakeupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldEnirqwakeupMask)
	}
}

const (
	RegisterCtrlclrFieldWakeupirqShift = 17
	RegisterCtrlclrFieldWakeupirqMask  = 0x20000
)

// GetWakeupirq Indicates that there is a wakeup event
func (r *RegisterCtrlclrType) GetWakeupirq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldWakeupirqMask) != 0
}

// SetWakeupirq Indicates that there is a wakeup event
func (r *RegisterCtrlclrType) SetWakeupirq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldWakeupirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldWakeupirqMask)
	}
}

const (
	RegisterCtrlclrFieldEnautopwronpllShift = 18
	RegisterCtrlclrFieldEnautopwronpllMask  = 0x40000
)

// GetEnautopwronpll Enables the feature to auto-enable the POWER bit of HW_CLKCTRL_PLLxCTRL0 if there is wakeup event if USB is suspended
func (r *RegisterCtrlclrType) GetEnautopwronpll() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldEnautopwronpllMask) != 0
}

// SetEnautopwronpll Enables the feature to auto-enable the POWER bit of HW_CLKCTRL_PLLxCTRL0 if there is wakeup event if USB is suspended
func (r *RegisterCtrlclrType) SetEnautopwronpll(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldEnautopwronpllMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldEnautopwronpllMask)
	}
}

const (
	RegisterCtrlclrFieldEnautoclrclkgateShift = 19
	RegisterCtrlclrFieldEnautoclrclkgateMask  = 0x80000
)

// GetEnautoclrclkgate Enables the feature to auto-clear the CLKGATE bit if there is wakeup event while USB is suspended
func (r *RegisterCtrlclrType) GetEnautoclrclkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldEnautoclrclkgateMask) != 0
}

// SetEnautoclrclkgate Enables the feature to auto-clear the CLKGATE bit if there is wakeup event while USB is suspended
func (r *RegisterCtrlclrType) SetEnautoclrclkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldEnautoclrclkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldEnautoclrclkgateMask)
	}
}

const (
	RegisterCtrlclrFieldEnautoclrphypwdShift = 20
	RegisterCtrlclrFieldEnautoclrphypwdMask  = 0x100000
)

// GetEnautoclrphypwd Enables the feature to auto-clear the PWD register bits in USBPHYx_PWD if there is wakeup event while USB is suspended
func (r *RegisterCtrlclrType) GetEnautoclrphypwd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldEnautoclrphypwdMask) != 0
}

// SetEnautoclrphypwd Enables the feature to auto-clear the PWD register bits in USBPHYx_PWD if there is wakeup event while USB is suspended
func (r *RegisterCtrlclrType) SetEnautoclrphypwd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldEnautoclrphypwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldEnautoclrphypwdMask)
	}
}

const (
	RegisterCtrlclrFieldEndpdmchgwkupShift = 21
	RegisterCtrlclrFieldEndpdmchgwkupMask  = 0x200000
)

// GetEndpdmchgwkup Enables the feature to wakeup USB if DP/DM is toggled when USB is suspended
func (r *RegisterCtrlclrType) GetEndpdmchgwkup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldEndpdmchgwkupMask) != 0
}

// SetEndpdmchgwkup Enables the feature to wakeup USB if DP/DM is toggled when USB is suspended
func (r *RegisterCtrlclrType) SetEndpdmchgwkup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldEndpdmchgwkupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldEndpdmchgwkupMask)
	}
}

const (
	RegisterCtrlclrFieldEnidchgwkupShift = 22
	RegisterCtrlclrFieldEnidchgwkupMask  = 0x400000
)

// GetEnidchgwkup Enables the feature to wakeup USB if ID is toggled when USB is suspended.
func (r *RegisterCtrlclrType) GetEnidchgwkup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldEnidchgwkupMask) != 0
}

// SetEnidchgwkup Enables the feature to wakeup USB if ID is toggled when USB is suspended.
func (r *RegisterCtrlclrType) SetEnidchgwkup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldEnidchgwkupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldEnidchgwkupMask)
	}
}

const (
	RegisterCtrlclrFieldEnvbuschgwkupShift = 23
	RegisterCtrlclrFieldEnvbuschgwkupMask  = 0x800000
)

// GetEnvbuschgwkup Enables the feature to wakeup USB if VBUS is toggled when USB is suspended.
func (r *RegisterCtrlclrType) GetEnvbuschgwkup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldEnvbuschgwkupMask) != 0
}

// SetEnvbuschgwkup Enables the feature to wakeup USB if VBUS is toggled when USB is suspended.
func (r *RegisterCtrlclrType) SetEnvbuschgwkup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldEnvbuschgwkupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldEnvbuschgwkupMask)
	}
}

const (
	RegisterCtrlclrFieldFsdllrstenShift = 24
	RegisterCtrlclrFieldFsdllrstenMask  = 0x1000000
)

// GetFsdllrsten Enables the feature to reset the FSDLL lock detection logic at the end of each TX packet.
func (r *RegisterCtrlclrType) GetFsdllrsten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldFsdllrstenMask) != 0
}

// SetFsdllrsten Enables the feature to reset the FSDLL lock detection logic at the end of each TX packet.
func (r *RegisterCtrlclrType) SetFsdllrsten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldFsdllrstenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldFsdllrstenMask)
	}
}

const (
	RegisterCtrlclrFieldRsvd1Shift = 25
	RegisterCtrlclrFieldRsvd1Mask  = 0x6000000
)

// GetRsvd1 Reserved.
func (r *RegisterCtrlclrType) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldRsvd1Mask) >> RegisterCtrlclrFieldRsvd1Shift)
}

const (
	RegisterCtrlclrFieldOtgidvalueShift = 27
	RegisterCtrlclrFieldOtgidvalueMask  = 0x8000000
)

// GetOtgidvalue Almost same as OTGID_STATUS in USBPHYx_STATUS Register
func (r *RegisterCtrlclrType) GetOtgidvalue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldOtgidvalueMask) != 0
}

const (
	RegisterCtrlclrFieldHostforcelsse0Shift = 28
	RegisterCtrlclrFieldHostforcelsse0Mask  = 0x10000000
)

// GetHostforcelsse0 Forces the next FS packet that is transmitted to have a EOP with LS timing
func (r *RegisterCtrlclrType) GetHostforcelsse0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldHostforcelsse0Mask) != 0
}

// SetHostforcelsse0 Forces the next FS packet that is transmitted to have a EOP with LS timing
func (r *RegisterCtrlclrType) SetHostforcelsse0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldHostforcelsse0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldHostforcelsse0Mask)
	}
}

const (
	RegisterCtrlclrFieldUtmisuspendmShift = 29
	RegisterCtrlclrFieldUtmisuspendmMask  = 0x20000000
)

// GetUtmisuspendm Used by the PHY to indicate a powered-down state
func (r *RegisterCtrlclrType) GetUtmisuspendm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldUtmisuspendmMask) != 0
}

const (
	RegisterCtrlclrFieldClkgateShift = 30
	RegisterCtrlclrFieldClkgateMask  = 0x40000000
)

// GetClkgate Gate UTMI Clocks
func (r *RegisterCtrlclrType) GetClkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldClkgateMask) != 0
}

// SetClkgate Gate UTMI Clocks
func (r *RegisterCtrlclrType) SetClkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldClkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldClkgateMask)
	}
}

const (
	RegisterCtrlclrFieldSftrstShift = 31
	RegisterCtrlclrFieldSftrstMask  = 0x80000000
)

// GetSftrst Writing a 1 to this bit will soft-reset the USBPHYx_PWD, USBPHYx_TX, USBPHYx_RX, and USBPHYx_CTRL registers
func (r *RegisterCtrlclrType) GetSftrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldSftrstMask) != 0
}

// SetSftrst Writing a 1 to this bit will soft-reset the USBPHYx_PWD, USBPHYx_TX, USBPHYx_RX, and USBPHYx_CTRL registers
func (r *RegisterCtrlclrType) SetSftrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldSftrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldSftrstMask)
	}
}

// RegisterCtrltogType USB PHY General Control Register
type RegisterCtrltogType uint32

func (r *RegisterCtrltogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrltogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrltogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrltogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrltogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrltogFieldEnotgidchgirqShift = 0
	RegisterCtrltogFieldEnotgidchgirqMask  = 0x1
)

// GetEnotgidchgirq Enable OTG_ID_CHG_IRQ.
func (r *RegisterCtrltogType) GetEnotgidchgirq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldEnotgidchgirqMask) != 0
}

// SetEnotgidchgirq Enable OTG_ID_CHG_IRQ.
func (r *RegisterCtrltogType) SetEnotgidchgirq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldEnotgidchgirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldEnotgidchgirqMask)
	}
}

const (
	RegisterCtrltogFieldEnhostdiscondetectShift = 1
	RegisterCtrltogFieldEnhostdiscondetectMask  = 0x2
)

// GetEnhostdiscondetect For host mode, enables high-speed disconnect detector
func (r *RegisterCtrltogType) GetEnhostdiscondetect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldEnhostdiscondetectMask) != 0
}

// SetEnhostdiscondetect For host mode, enables high-speed disconnect detector
func (r *RegisterCtrltogType) SetEnhostdiscondetect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldEnhostdiscondetectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldEnhostdiscondetectMask)
	}
}

const (
	RegisterCtrltogFieldEnirqhostdisconShift = 2
	RegisterCtrltogFieldEnirqhostdisconMask  = 0x4
)

// GetEnirqhostdiscon Enables interrupt for detection of disconnection to Device when in high-speed host mode
func (r *RegisterCtrltogType) GetEnirqhostdiscon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldEnirqhostdisconMask) != 0
}

// SetEnirqhostdiscon Enables interrupt for detection of disconnection to Device when in high-speed host mode
func (r *RegisterCtrltogType) SetEnirqhostdiscon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldEnirqhostdisconMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldEnirqhostdisconMask)
	}
}

const (
	RegisterCtrltogFieldHostdiscondetectirqShift = 3
	RegisterCtrltogFieldHostdiscondetectirqMask  = 0x8
)

// GetHostdiscondetectirq Indicates that the device has disconnected in high-speed mode
func (r *RegisterCtrltogType) GetHostdiscondetectirq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldHostdiscondetectirqMask) != 0
}

// SetHostdiscondetectirq Indicates that the device has disconnected in high-speed mode
func (r *RegisterCtrltogType) SetHostdiscondetectirq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldHostdiscondetectirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldHostdiscondetectirqMask)
	}
}

const (
	RegisterCtrltogFieldEndevplugindetectShift = 4
	RegisterCtrltogFieldEndevplugindetectMask  = 0x10
)

// GetEndevplugindetect For device mode, enables 200-KOhm pullups for detecting connectivity to the host.
func (r *RegisterCtrltogType) GetEndevplugindetect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldEndevplugindetectMask) != 0
}

// SetEndevplugindetect For device mode, enables 200-KOhm pullups for detecting connectivity to the host.
func (r *RegisterCtrltogType) SetEndevplugindetect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldEndevplugindetectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldEndevplugindetectMask)
	}
}

const (
	RegisterCtrltogFieldDevpluginpolarityShift = 5
	RegisterCtrltogFieldDevpluginpolarityMask  = 0x20
)

// GetDevpluginpolarity For device mode, if this bit is cleared to 0, then it trips the interrupt if the device is plugged in
func (r *RegisterCtrltogType) GetDevpluginpolarity() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldDevpluginpolarityMask) != 0
}

// SetDevpluginpolarity For device mode, if this bit is cleared to 0, then it trips the interrupt if the device is plugged in
func (r *RegisterCtrltogType) SetDevpluginpolarity(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldDevpluginpolarityMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldDevpluginpolarityMask)
	}
}

const (
	RegisterCtrltogFieldOtgidchgirqShift = 6
	RegisterCtrltogFieldOtgidchgirqMask  = 0x40
)

// GetOtgidchgirq OTG ID change interrupt. Indicates the value of ID pin changed.
func (r *RegisterCtrltogType) GetOtgidchgirq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldOtgidchgirqMask) != 0
}

// SetOtgidchgirq OTG ID change interrupt. Indicates the value of ID pin changed.
func (r *RegisterCtrltogType) SetOtgidchgirq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldOtgidchgirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldOtgidchgirqMask)
	}
}

const (
	RegisterCtrltogFieldEnotgiddetectShift = 7
	RegisterCtrltogFieldEnotgiddetectMask  = 0x80
)

// GetEnotgiddetect Enables circuit to detect resistance of MiniAB ID pin.
func (r *RegisterCtrltogType) GetEnotgiddetect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldEnotgiddetectMask) != 0
}

// SetEnotgiddetect Enables circuit to detect resistance of MiniAB ID pin.
func (r *RegisterCtrltogType) SetEnotgiddetect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldEnotgiddetectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldEnotgiddetectMask)
	}
}

const (
	RegisterCtrltogFieldResumeirqstickyShift = 8
	RegisterCtrltogFieldResumeirqstickyMask  = 0x100
)

// GetResumeirqsticky Set to 1 will make RESUME_IRQ bit a sticky bit until software clear it
func (r *RegisterCtrltogType) GetResumeirqsticky() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldResumeirqstickyMask) != 0
}

// SetResumeirqsticky Set to 1 will make RESUME_IRQ bit a sticky bit until software clear it
func (r *RegisterCtrltogType) SetResumeirqsticky(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldResumeirqstickyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldResumeirqstickyMask)
	}
}

const (
	RegisterCtrltogFieldEnirqresumedetectShift = 9
	RegisterCtrltogFieldEnirqresumedetectMask  = 0x200
)

// GetEnirqresumedetect Enables interrupt for detection of a non-J state on the USB line
func (r *RegisterCtrltogType) GetEnirqresumedetect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldEnirqresumedetectMask) != 0
}

// SetEnirqresumedetect Enables interrupt for detection of a non-J state on the USB line
func (r *RegisterCtrltogType) SetEnirqresumedetect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldEnirqresumedetectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldEnirqresumedetectMask)
	}
}

const (
	RegisterCtrltogFieldResumeirqShift = 10
	RegisterCtrltogFieldResumeirqMask  = 0x400
)

// GetResumeirq Indicates that the host is sending a wake-up after suspend
func (r *RegisterCtrltogType) GetResumeirq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldResumeirqMask) != 0
}

// SetResumeirq Indicates that the host is sending a wake-up after suspend
func (r *RegisterCtrltogType) SetResumeirq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldResumeirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldResumeirqMask)
	}
}

const (
	RegisterCtrltogFieldEnirqdevpluginShift = 11
	RegisterCtrltogFieldEnirqdevpluginMask  = 0x800
)

// GetEnirqdevplugin Enables interrupt for the detection of connectivity to the USB line.
func (r *RegisterCtrltogType) GetEnirqdevplugin() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldEnirqdevpluginMask) != 0
}

// SetEnirqdevplugin Enables interrupt for the detection of connectivity to the USB line.
func (r *RegisterCtrltogType) SetEnirqdevplugin(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldEnirqdevpluginMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldEnirqdevpluginMask)
	}
}

const (
	RegisterCtrltogFieldDevpluginirqShift = 12
	RegisterCtrltogFieldDevpluginirqMask  = 0x1000
)

// GetDevpluginirq Indicates that the device is connected
func (r *RegisterCtrltogType) GetDevpluginirq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldDevpluginirqMask) != 0
}

// SetDevpluginirq Indicates that the device is connected
func (r *RegisterCtrltogType) SetDevpluginirq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldDevpluginirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldDevpluginirqMask)
	}
}

const (
	RegisterCtrltogFieldDataonlradcShift = 13
	RegisterCtrltogFieldDataonlradcMask  = 0x2000
)

// GetDataonlradc Enables the LRADC to monitor USB_DP and USB_DM. This is for use in non-USB modes only.
func (r *RegisterCtrltogType) GetDataonlradc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldDataonlradcMask) != 0
}

// SetDataonlradc Enables the LRADC to monitor USB_DP and USB_DM. This is for use in non-USB modes only.
func (r *RegisterCtrltogType) SetDataonlradc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldDataonlradcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldDataonlradcMask)
	}
}

const (
	RegisterCtrltogFieldEnutmilevel2Shift = 14
	RegisterCtrltogFieldEnutmilevel2Mask  = 0x4000
)

// GetEnutmilevel2 Enables UTMI+ Level2. This should be enabled if needs to support LS device
func (r *RegisterCtrltogType) GetEnutmilevel2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldEnutmilevel2Mask) != 0
}

// SetEnutmilevel2 Enables UTMI+ Level2. This should be enabled if needs to support LS device
func (r *RegisterCtrltogType) SetEnutmilevel2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldEnutmilevel2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldEnutmilevel2Mask)
	}
}

const (
	RegisterCtrltogFieldEnutmilevel3Shift = 15
	RegisterCtrltogFieldEnutmilevel3Mask  = 0x8000
)

// GetEnutmilevel3 Enables UTMI+ Level3
func (r *RegisterCtrltogType) GetEnutmilevel3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldEnutmilevel3Mask) != 0
}

// SetEnutmilevel3 Enables UTMI+ Level3
func (r *RegisterCtrltogType) SetEnutmilevel3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldEnutmilevel3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldEnutmilevel3Mask)
	}
}

const (
	RegisterCtrltogFieldEnirqwakeupShift = 16
	RegisterCtrltogFieldEnirqwakeupMask  = 0x10000
)

// GetEnirqwakeup Enables interrupt for the wakeup events.
func (r *RegisterCtrltogType) GetEnirqwakeup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldEnirqwakeupMask) != 0
}

// SetEnirqwakeup Enables interrupt for the wakeup events.
func (r *RegisterCtrltogType) SetEnirqwakeup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldEnirqwakeupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldEnirqwakeupMask)
	}
}

const (
	RegisterCtrltogFieldWakeupirqShift = 17
	RegisterCtrltogFieldWakeupirqMask  = 0x20000
)

// GetWakeupirq Indicates that there is a wakeup event
func (r *RegisterCtrltogType) GetWakeupirq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldWakeupirqMask) != 0
}

// SetWakeupirq Indicates that there is a wakeup event
func (r *RegisterCtrltogType) SetWakeupirq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldWakeupirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldWakeupirqMask)
	}
}

const (
	RegisterCtrltogFieldEnautopwronpllShift = 18
	RegisterCtrltogFieldEnautopwronpllMask  = 0x40000
)

// GetEnautopwronpll Enables the feature to auto-enable the POWER bit of HW_CLKCTRL_PLLxCTRL0 if there is wakeup event if USB is suspended
func (r *RegisterCtrltogType) GetEnautopwronpll() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldEnautopwronpllMask) != 0
}

// SetEnautopwronpll Enables the feature to auto-enable the POWER bit of HW_CLKCTRL_PLLxCTRL0 if there is wakeup event if USB is suspended
func (r *RegisterCtrltogType) SetEnautopwronpll(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldEnautopwronpllMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldEnautopwronpllMask)
	}
}

const (
	RegisterCtrltogFieldEnautoclrclkgateShift = 19
	RegisterCtrltogFieldEnautoclrclkgateMask  = 0x80000
)

// GetEnautoclrclkgate Enables the feature to auto-clear the CLKGATE bit if there is wakeup event while USB is suspended
func (r *RegisterCtrltogType) GetEnautoclrclkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldEnautoclrclkgateMask) != 0
}

// SetEnautoclrclkgate Enables the feature to auto-clear the CLKGATE bit if there is wakeup event while USB is suspended
func (r *RegisterCtrltogType) SetEnautoclrclkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldEnautoclrclkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldEnautoclrclkgateMask)
	}
}

const (
	RegisterCtrltogFieldEnautoclrphypwdShift = 20
	RegisterCtrltogFieldEnautoclrphypwdMask  = 0x100000
)

// GetEnautoclrphypwd Enables the feature to auto-clear the PWD register bits in USBPHYx_PWD if there is wakeup event while USB is suspended
func (r *RegisterCtrltogType) GetEnautoclrphypwd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldEnautoclrphypwdMask) != 0
}

// SetEnautoclrphypwd Enables the feature to auto-clear the PWD register bits in USBPHYx_PWD if there is wakeup event while USB is suspended
func (r *RegisterCtrltogType) SetEnautoclrphypwd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldEnautoclrphypwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldEnautoclrphypwdMask)
	}
}

const (
	RegisterCtrltogFieldEndpdmchgwkupShift = 21
	RegisterCtrltogFieldEndpdmchgwkupMask  = 0x200000
)

// GetEndpdmchgwkup Enables the feature to wakeup USB if DP/DM is toggled when USB is suspended
func (r *RegisterCtrltogType) GetEndpdmchgwkup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldEndpdmchgwkupMask) != 0
}

// SetEndpdmchgwkup Enables the feature to wakeup USB if DP/DM is toggled when USB is suspended
func (r *RegisterCtrltogType) SetEndpdmchgwkup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldEndpdmchgwkupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldEndpdmchgwkupMask)
	}
}

const (
	RegisterCtrltogFieldEnidchgwkupShift = 22
	RegisterCtrltogFieldEnidchgwkupMask  = 0x400000
)

// GetEnidchgwkup Enables the feature to wakeup USB if ID is toggled when USB is suspended.
func (r *RegisterCtrltogType) GetEnidchgwkup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldEnidchgwkupMask) != 0
}

// SetEnidchgwkup Enables the feature to wakeup USB if ID is toggled when USB is suspended.
func (r *RegisterCtrltogType) SetEnidchgwkup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldEnidchgwkupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldEnidchgwkupMask)
	}
}

const (
	RegisterCtrltogFieldEnvbuschgwkupShift = 23
	RegisterCtrltogFieldEnvbuschgwkupMask  = 0x800000
)

// GetEnvbuschgwkup Enables the feature to wakeup USB if VBUS is toggled when USB is suspended.
func (r *RegisterCtrltogType) GetEnvbuschgwkup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldEnvbuschgwkupMask) != 0
}

// SetEnvbuschgwkup Enables the feature to wakeup USB if VBUS is toggled when USB is suspended.
func (r *RegisterCtrltogType) SetEnvbuschgwkup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldEnvbuschgwkupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldEnvbuschgwkupMask)
	}
}

const (
	RegisterCtrltogFieldFsdllrstenShift = 24
	RegisterCtrltogFieldFsdllrstenMask  = 0x1000000
)

// GetFsdllrsten Enables the feature to reset the FSDLL lock detection logic at the end of each TX packet.
func (r *RegisterCtrltogType) GetFsdllrsten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldFsdllrstenMask) != 0
}

// SetFsdllrsten Enables the feature to reset the FSDLL lock detection logic at the end of each TX packet.
func (r *RegisterCtrltogType) SetFsdllrsten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldFsdllrstenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldFsdllrstenMask)
	}
}

const (
	RegisterCtrltogFieldRsvd1Shift = 25
	RegisterCtrltogFieldRsvd1Mask  = 0x6000000
)

// GetRsvd1 Reserved.
func (r *RegisterCtrltogType) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldRsvd1Mask) >> RegisterCtrltogFieldRsvd1Shift)
}

const (
	RegisterCtrltogFieldOtgidvalueShift = 27
	RegisterCtrltogFieldOtgidvalueMask  = 0x8000000
)

// GetOtgidvalue Almost same as OTGID_STATUS in USBPHYx_STATUS Register
func (r *RegisterCtrltogType) GetOtgidvalue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldOtgidvalueMask) != 0
}

const (
	RegisterCtrltogFieldHostforcelsse0Shift = 28
	RegisterCtrltogFieldHostforcelsse0Mask  = 0x10000000
)

// GetHostforcelsse0 Forces the next FS packet that is transmitted to have a EOP with LS timing
func (r *RegisterCtrltogType) GetHostforcelsse0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldHostforcelsse0Mask) != 0
}

// SetHostforcelsse0 Forces the next FS packet that is transmitted to have a EOP with LS timing
func (r *RegisterCtrltogType) SetHostforcelsse0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldHostforcelsse0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldHostforcelsse0Mask)
	}
}

const (
	RegisterCtrltogFieldUtmisuspendmShift = 29
	RegisterCtrltogFieldUtmisuspendmMask  = 0x20000000
)

// GetUtmisuspendm Used by the PHY to indicate a powered-down state
func (r *RegisterCtrltogType) GetUtmisuspendm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldUtmisuspendmMask) != 0
}

const (
	RegisterCtrltogFieldClkgateShift = 30
	RegisterCtrltogFieldClkgateMask  = 0x40000000
)

// GetClkgate Gate UTMI Clocks
func (r *RegisterCtrltogType) GetClkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldClkgateMask) != 0
}

// SetClkgate Gate UTMI Clocks
func (r *RegisterCtrltogType) SetClkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldClkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldClkgateMask)
	}
}

const (
	RegisterCtrltogFieldSftrstShift = 31
	RegisterCtrltogFieldSftrstMask  = 0x80000000
)

// GetSftrst Writing a 1 to this bit will soft-reset the USBPHYx_PWD, USBPHYx_TX, USBPHYx_RX, and USBPHYx_CTRL registers
func (r *RegisterCtrltogType) GetSftrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldSftrstMask) != 0
}

// SetSftrst Writing a 1 to this bit will soft-reset the USBPHYx_PWD, USBPHYx_TX, USBPHYx_RX, and USBPHYx_CTRL registers
func (r *RegisterCtrltogType) SetSftrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldSftrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldSftrstMask)
	}
}

// RegisterStatusType USB PHY Status Register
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
	RegisterStatusFieldRsvd0Shift = 0
	RegisterStatusFieldRsvd0Mask  = 0x7
)

// GetRsvd0 Reserved.
func (r *RegisterStatusType) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldRsvd0Mask) >> RegisterStatusFieldRsvd0Shift)
}

const (
	RegisterStatusFieldHostdiscondetectstatusShift = 3
	RegisterStatusFieldHostdiscondetectstatusMask  = 0x8
)

// GetHostdiscondetectstatus Indicates that the device has disconnected while in high-speed host mode.
func (r *RegisterStatusType) GetHostdiscondetectstatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldHostdiscondetectstatusMask) != 0
}

const (
	RegisterStatusFieldRsvd1Shift = 4
	RegisterStatusFieldRsvd1Mask  = 0x30
)

// GetRsvd1 Reserved.
func (r *RegisterStatusType) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldRsvd1Mask) >> RegisterStatusFieldRsvd1Shift)
}

const (
	RegisterStatusFieldDevpluginstatusShift = 6
	RegisterStatusFieldDevpluginstatusMask  = 0x40
)

// GetDevpluginstatus Indicates that the device has been connected on the USB_DP and USB_DM lines.
func (r *RegisterStatusType) GetDevpluginstatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldDevpluginstatusMask) != 0
}

const (
	RegisterStatusFieldRsvd2Shift = 7
	RegisterStatusFieldRsvd2Mask  = 0x80
)

// GetRsvd2 Reserved.
func (r *RegisterStatusType) GetRsvd2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldRsvd2Mask) != 0
}

const (
	RegisterStatusFieldOtgidstatusShift = 8
	RegisterStatusFieldOtgidstatusMask  = 0x100
)

// GetOtgidstatus Indicates the results of ID pin on MiniAB plug
func (r *RegisterStatusType) GetOtgidstatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldOtgidstatusMask) != 0
}

// SetOtgidstatus Indicates the results of ID pin on MiniAB plug
func (r *RegisterStatusType) SetOtgidstatus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterStatusFieldOtgidstatusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterStatusFieldOtgidstatusMask)
	}
}

const (
	RegisterStatusFieldRsvd3Shift = 9
	RegisterStatusFieldRsvd3Mask  = 0x200
)

// GetRsvd3 Reserved.
func (r *RegisterStatusType) GetRsvd3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldRsvd3Mask) != 0
}

const (
	RegisterStatusFieldResumestatusShift = 10
	RegisterStatusFieldResumestatusMask  = 0x400
)

// GetResumestatus Indicates that the host is sending a wake-up after suspend and has triggered an interrupt.
func (r *RegisterStatusType) GetResumestatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldResumestatusMask) != 0
}

const (
	RegisterStatusFieldRsvd4Shift = 11
	RegisterStatusFieldRsvd4Mask  = 0xfffff800
)

// GetRsvd4 Reserved.
func (r *RegisterStatusType) GetRsvd4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldRsvd4Mask) >> RegisterStatusFieldRsvd4Shift)
}

// RegisterDebugType USB PHY Debug Register
type RegisterDebugType uint32

func (r *RegisterDebugType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDebugType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDebugType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDebugType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDebugType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDebugFieldOtgidpiolockShift = 0
	RegisterDebugFieldOtgidpiolockMask  = 0x1
)

// GetOtgidpiolock Once OTG ID from USBPHYx_STATUS_OTGID_STATUS, use this to hold the value
func (r *RegisterDebugType) GetOtgidpiolock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugFieldOtgidpiolockMask) != 0
}

// SetOtgidpiolock Once OTG ID from USBPHYx_STATUS_OTGID_STATUS, use this to hold the value
func (r *RegisterDebugType) SetOtgidpiolock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugFieldOtgidpiolockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugFieldOtgidpiolockMask)
	}
}

const (
	RegisterDebugFieldDebuginterfaceholdShift = 1
	RegisterDebugFieldDebuginterfaceholdMask  = 0x2
)

// GetDebuginterfacehold Use holding registers to assist in timing for external UTMI interface.
func (r *RegisterDebugType) GetDebuginterfacehold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugFieldDebuginterfaceholdMask) != 0
}

// SetDebuginterfacehold Use holding registers to assist in timing for external UTMI interface.
func (r *RegisterDebugType) SetDebuginterfacehold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugFieldDebuginterfaceholdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugFieldDebuginterfaceholdMask)
	}
}

const (
	RegisterDebugFieldHstpulldownShift = 2
	RegisterDebugFieldHstpulldownMask  = 0xc
)

// GetHstpulldown Set bit 3 to 1 to pull down 15-KOhm on USB_DP line
func (r *RegisterDebugType) GetHstpulldown() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugFieldHstpulldownMask) >> RegisterDebugFieldHstpulldownShift)
}

// SetHstpulldown Set bit 3 to 1 to pull down 15-KOhm on USB_DP line
func (r *RegisterDebugType) SetHstpulldown(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebugFieldHstpulldownMask)|(uint32(value)<<RegisterDebugFieldHstpulldownShift))
}

const (
	RegisterDebugFieldEnhstpulldownShift = 4
	RegisterDebugFieldEnhstpulldownMask  = 0x30
)

// GetEnhstpulldown Set bit 5 to 1 to override the control of the USB_DP 15-KOhm pulldown
func (r *RegisterDebugType) GetEnhstpulldown() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugFieldEnhstpulldownMask) >> RegisterDebugFieldEnhstpulldownShift)
}

// SetEnhstpulldown Set bit 5 to 1 to override the control of the USB_DP 15-KOhm pulldown
func (r *RegisterDebugType) SetEnhstpulldown(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebugFieldEnhstpulldownMask)|(uint32(value)<<RegisterDebugFieldEnhstpulldownShift))
}

const (
	RegisterDebugFieldRsvd0Shift = 6
	RegisterDebugFieldRsvd0Mask  = 0xc0
)

// GetRsvd0 Reserved.
func (r *RegisterDebugType) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugFieldRsvd0Mask) >> RegisterDebugFieldRsvd0Shift)
}

const (
	RegisterDebugFieldTx2rxcountShift = 8
	RegisterDebugFieldTx2rxcountMask  = 0xf00
)

// GetTx2rxcount Delay in between the end of transmit to the beginning of receive
func (r *RegisterDebugType) GetTx2rxcount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugFieldTx2rxcountMask) >> RegisterDebugFieldTx2rxcountShift)
}

// SetTx2rxcount Delay in between the end of transmit to the beginning of receive
func (r *RegisterDebugType) SetTx2rxcount(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebugFieldTx2rxcountMask)|(uint32(value)<<RegisterDebugFieldTx2rxcountShift))
}

const (
	RegisterDebugFieldEntx2rxcountShift = 12
	RegisterDebugFieldEntx2rxcountMask  = 0x1000
)

// GetEntx2rxcount Set this bit to allow a countdown to transition in between TX and RX.
func (r *RegisterDebugType) GetEntx2rxcount() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugFieldEntx2rxcountMask) != 0
}

// SetEntx2rxcount Set this bit to allow a countdown to transition in between TX and RX.
func (r *RegisterDebugType) SetEntx2rxcount(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugFieldEntx2rxcountMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugFieldEntx2rxcountMask)
	}
}

const (
	RegisterDebugFieldRsvd1Shift = 13
	RegisterDebugFieldRsvd1Mask  = 0xe000
)

// GetRsvd1 Reserved.
func (r *RegisterDebugType) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugFieldRsvd1Mask) >> RegisterDebugFieldRsvd1Shift)
}

const (
	RegisterDebugFieldSquelchresetcountShift = 16
	RegisterDebugFieldSquelchresetcountMask  = 0x1f0000
)

// GetSquelchresetcount Delay in between the detection of squelch to the reset of high-speed RX.
func (r *RegisterDebugType) GetSquelchresetcount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugFieldSquelchresetcountMask) >> RegisterDebugFieldSquelchresetcountShift)
}

// SetSquelchresetcount Delay in between the detection of squelch to the reset of high-speed RX.
func (r *RegisterDebugType) SetSquelchresetcount(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebugFieldSquelchresetcountMask)|(uint32(value)<<RegisterDebugFieldSquelchresetcountShift))
}

const (
	RegisterDebugFieldRsvd2Shift = 21
	RegisterDebugFieldRsvd2Mask  = 0xe00000
)

// GetRsvd2 Reserved.
func (r *RegisterDebugType) GetRsvd2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugFieldRsvd2Mask) >> RegisterDebugFieldRsvd2Shift)
}

const (
	RegisterDebugFieldEnsquelchresetShift = 24
	RegisterDebugFieldEnsquelchresetMask  = 0x1000000
)

// GetEnsquelchreset Set bit to allow squelch to reset high-speed receive.
func (r *RegisterDebugType) GetEnsquelchreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugFieldEnsquelchresetMask) != 0
}

// SetEnsquelchreset Set bit to allow squelch to reset high-speed receive.
func (r *RegisterDebugType) SetEnsquelchreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugFieldEnsquelchresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugFieldEnsquelchresetMask)
	}
}

const (
	RegisterDebugFieldSquelchresetlengthShift = 25
	RegisterDebugFieldSquelchresetlengthMask  = 0x1e000000
)

// GetSquelchresetlength Duration of RESET in terms of the number of 480-MHz cycles.
func (r *RegisterDebugType) GetSquelchresetlength() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugFieldSquelchresetlengthMask) >> RegisterDebugFieldSquelchresetlengthShift)
}

// SetSquelchresetlength Duration of RESET in terms of the number of 480-MHz cycles.
func (r *RegisterDebugType) SetSquelchresetlength(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebugFieldSquelchresetlengthMask)|(uint32(value)<<RegisterDebugFieldSquelchresetlengthShift))
}

const (
	RegisterDebugFieldHostresumedebugShift = 29
	RegisterDebugFieldHostresumedebugMask  = 0x20000000
)

// GetHostresumedebug Choose to trigger the host resume SE0 with HOST_FORCE_LS_SE0 = 0 or UTMI_SUSPEND = 1.
func (r *RegisterDebugType) GetHostresumedebug() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugFieldHostresumedebugMask) != 0
}

// SetHostresumedebug Choose to trigger the host resume SE0 with HOST_FORCE_LS_SE0 = 0 or UTMI_SUSPEND = 1.
func (r *RegisterDebugType) SetHostresumedebug(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugFieldHostresumedebugMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugFieldHostresumedebugMask)
	}
}

const (
	RegisterDebugFieldClkgateShift = 30
	RegisterDebugFieldClkgateMask  = 0x40000000
)

// GetClkgate Gate Test Clocks
func (r *RegisterDebugType) GetClkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugFieldClkgateMask) != 0
}

// SetClkgate Gate Test Clocks
func (r *RegisterDebugType) SetClkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugFieldClkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugFieldClkgateMask)
	}
}

const (
	RegisterDebugFieldRsvd3Shift = 31
	RegisterDebugFieldRsvd3Mask  = 0x80000000
)

// GetRsvd3 Reserved.
func (r *RegisterDebugType) GetRsvd3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugFieldRsvd3Mask) != 0
}

// RegisterDebugsetType USB PHY Debug Register
type RegisterDebugsetType uint32

func (r *RegisterDebugsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDebugsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDebugsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDebugsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDebugsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDebugsetFieldOtgidpiolockShift = 0
	RegisterDebugsetFieldOtgidpiolockMask  = 0x1
)

// GetOtgidpiolock Once OTG ID from USBPHYx_STATUS_OTGID_STATUS, use this to hold the value
func (r *RegisterDebugsetType) GetOtgidpiolock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugsetFieldOtgidpiolockMask) != 0
}

// SetOtgidpiolock Once OTG ID from USBPHYx_STATUS_OTGID_STATUS, use this to hold the value
func (r *RegisterDebugsetType) SetOtgidpiolock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugsetFieldOtgidpiolockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugsetFieldOtgidpiolockMask)
	}
}

const (
	RegisterDebugsetFieldDebuginterfaceholdShift = 1
	RegisterDebugsetFieldDebuginterfaceholdMask  = 0x2
)

// GetDebuginterfacehold Use holding registers to assist in timing for external UTMI interface.
func (r *RegisterDebugsetType) GetDebuginterfacehold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugsetFieldDebuginterfaceholdMask) != 0
}

// SetDebuginterfacehold Use holding registers to assist in timing for external UTMI interface.
func (r *RegisterDebugsetType) SetDebuginterfacehold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugsetFieldDebuginterfaceholdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugsetFieldDebuginterfaceholdMask)
	}
}

const (
	RegisterDebugsetFieldHstpulldownShift = 2
	RegisterDebugsetFieldHstpulldownMask  = 0xc
)

// GetHstpulldown Set bit 3 to 1 to pull down 15-KOhm on USB_DP line
func (r *RegisterDebugsetType) GetHstpulldown() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugsetFieldHstpulldownMask) >> RegisterDebugsetFieldHstpulldownShift)
}

// SetHstpulldown Set bit 3 to 1 to pull down 15-KOhm on USB_DP line
func (r *RegisterDebugsetType) SetHstpulldown(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebugsetFieldHstpulldownMask)|(uint32(value)<<RegisterDebugsetFieldHstpulldownShift))
}

const (
	RegisterDebugsetFieldEnhstpulldownShift = 4
	RegisterDebugsetFieldEnhstpulldownMask  = 0x30
)

// GetEnhstpulldown Set bit 5 to 1 to override the control of the USB_DP 15-KOhm pulldown
func (r *RegisterDebugsetType) GetEnhstpulldown() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugsetFieldEnhstpulldownMask) >> RegisterDebugsetFieldEnhstpulldownShift)
}

// SetEnhstpulldown Set bit 5 to 1 to override the control of the USB_DP 15-KOhm pulldown
func (r *RegisterDebugsetType) SetEnhstpulldown(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebugsetFieldEnhstpulldownMask)|(uint32(value)<<RegisterDebugsetFieldEnhstpulldownShift))
}

const (
	RegisterDebugsetFieldRsvd0Shift = 6
	RegisterDebugsetFieldRsvd0Mask  = 0xc0
)

// GetRsvd0 Reserved.
func (r *RegisterDebugsetType) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugsetFieldRsvd0Mask) >> RegisterDebugsetFieldRsvd0Shift)
}

const (
	RegisterDebugsetFieldTx2rxcountShift = 8
	RegisterDebugsetFieldTx2rxcountMask  = 0xf00
)

// GetTx2rxcount Delay in between the end of transmit to the beginning of receive
func (r *RegisterDebugsetType) GetTx2rxcount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugsetFieldTx2rxcountMask) >> RegisterDebugsetFieldTx2rxcountShift)
}

// SetTx2rxcount Delay in between the end of transmit to the beginning of receive
func (r *RegisterDebugsetType) SetTx2rxcount(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebugsetFieldTx2rxcountMask)|(uint32(value)<<RegisterDebugsetFieldTx2rxcountShift))
}

const (
	RegisterDebugsetFieldEntx2rxcountShift = 12
	RegisterDebugsetFieldEntx2rxcountMask  = 0x1000
)

// GetEntx2rxcount Set this bit to allow a countdown to transition in between TX and RX.
func (r *RegisterDebugsetType) GetEntx2rxcount() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugsetFieldEntx2rxcountMask) != 0
}

// SetEntx2rxcount Set this bit to allow a countdown to transition in between TX and RX.
func (r *RegisterDebugsetType) SetEntx2rxcount(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugsetFieldEntx2rxcountMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugsetFieldEntx2rxcountMask)
	}
}

const (
	RegisterDebugsetFieldRsvd1Shift = 13
	RegisterDebugsetFieldRsvd1Mask  = 0xe000
)

// GetRsvd1 Reserved.
func (r *RegisterDebugsetType) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugsetFieldRsvd1Mask) >> RegisterDebugsetFieldRsvd1Shift)
}

const (
	RegisterDebugsetFieldSquelchresetcountShift = 16
	RegisterDebugsetFieldSquelchresetcountMask  = 0x1f0000
)

// GetSquelchresetcount Delay in between the detection of squelch to the reset of high-speed RX.
func (r *RegisterDebugsetType) GetSquelchresetcount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugsetFieldSquelchresetcountMask) >> RegisterDebugsetFieldSquelchresetcountShift)
}

// SetSquelchresetcount Delay in between the detection of squelch to the reset of high-speed RX.
func (r *RegisterDebugsetType) SetSquelchresetcount(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebugsetFieldSquelchresetcountMask)|(uint32(value)<<RegisterDebugsetFieldSquelchresetcountShift))
}

const (
	RegisterDebugsetFieldRsvd2Shift = 21
	RegisterDebugsetFieldRsvd2Mask  = 0xe00000
)

// GetRsvd2 Reserved.
func (r *RegisterDebugsetType) GetRsvd2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugsetFieldRsvd2Mask) >> RegisterDebugsetFieldRsvd2Shift)
}

const (
	RegisterDebugsetFieldEnsquelchresetShift = 24
	RegisterDebugsetFieldEnsquelchresetMask  = 0x1000000
)

// GetEnsquelchreset Set bit to allow squelch to reset high-speed receive.
func (r *RegisterDebugsetType) GetEnsquelchreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugsetFieldEnsquelchresetMask) != 0
}

// SetEnsquelchreset Set bit to allow squelch to reset high-speed receive.
func (r *RegisterDebugsetType) SetEnsquelchreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugsetFieldEnsquelchresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugsetFieldEnsquelchresetMask)
	}
}

const (
	RegisterDebugsetFieldSquelchresetlengthShift = 25
	RegisterDebugsetFieldSquelchresetlengthMask  = 0x1e000000
)

// GetSquelchresetlength Duration of RESET in terms of the number of 480-MHz cycles.
func (r *RegisterDebugsetType) GetSquelchresetlength() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugsetFieldSquelchresetlengthMask) >> RegisterDebugsetFieldSquelchresetlengthShift)
}

// SetSquelchresetlength Duration of RESET in terms of the number of 480-MHz cycles.
func (r *RegisterDebugsetType) SetSquelchresetlength(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebugsetFieldSquelchresetlengthMask)|(uint32(value)<<RegisterDebugsetFieldSquelchresetlengthShift))
}

const (
	RegisterDebugsetFieldHostresumedebugShift = 29
	RegisterDebugsetFieldHostresumedebugMask  = 0x20000000
)

// GetHostresumedebug Choose to trigger the host resume SE0 with HOST_FORCE_LS_SE0 = 0 or UTMI_SUSPEND = 1.
func (r *RegisterDebugsetType) GetHostresumedebug() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugsetFieldHostresumedebugMask) != 0
}

// SetHostresumedebug Choose to trigger the host resume SE0 with HOST_FORCE_LS_SE0 = 0 or UTMI_SUSPEND = 1.
func (r *RegisterDebugsetType) SetHostresumedebug(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugsetFieldHostresumedebugMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugsetFieldHostresumedebugMask)
	}
}

const (
	RegisterDebugsetFieldClkgateShift = 30
	RegisterDebugsetFieldClkgateMask  = 0x40000000
)

// GetClkgate Gate Test Clocks
func (r *RegisterDebugsetType) GetClkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugsetFieldClkgateMask) != 0
}

// SetClkgate Gate Test Clocks
func (r *RegisterDebugsetType) SetClkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugsetFieldClkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugsetFieldClkgateMask)
	}
}

const (
	RegisterDebugsetFieldRsvd3Shift = 31
	RegisterDebugsetFieldRsvd3Mask  = 0x80000000
)

// GetRsvd3 Reserved.
func (r *RegisterDebugsetType) GetRsvd3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugsetFieldRsvd3Mask) != 0
}

// RegisterDebugclrType USB PHY Debug Register
type RegisterDebugclrType uint32

func (r *RegisterDebugclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDebugclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDebugclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDebugclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDebugclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDebugclrFieldOtgidpiolockShift = 0
	RegisterDebugclrFieldOtgidpiolockMask  = 0x1
)

// GetOtgidpiolock Once OTG ID from USBPHYx_STATUS_OTGID_STATUS, use this to hold the value
func (r *RegisterDebugclrType) GetOtgidpiolock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugclrFieldOtgidpiolockMask) != 0
}

// SetOtgidpiolock Once OTG ID from USBPHYx_STATUS_OTGID_STATUS, use this to hold the value
func (r *RegisterDebugclrType) SetOtgidpiolock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugclrFieldOtgidpiolockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugclrFieldOtgidpiolockMask)
	}
}

const (
	RegisterDebugclrFieldDebuginterfaceholdShift = 1
	RegisterDebugclrFieldDebuginterfaceholdMask  = 0x2
)

// GetDebuginterfacehold Use holding registers to assist in timing for external UTMI interface.
func (r *RegisterDebugclrType) GetDebuginterfacehold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugclrFieldDebuginterfaceholdMask) != 0
}

// SetDebuginterfacehold Use holding registers to assist in timing for external UTMI interface.
func (r *RegisterDebugclrType) SetDebuginterfacehold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugclrFieldDebuginterfaceholdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugclrFieldDebuginterfaceholdMask)
	}
}

const (
	RegisterDebugclrFieldHstpulldownShift = 2
	RegisterDebugclrFieldHstpulldownMask  = 0xc
)

// GetHstpulldown Set bit 3 to 1 to pull down 15-KOhm on USB_DP line
func (r *RegisterDebugclrType) GetHstpulldown() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugclrFieldHstpulldownMask) >> RegisterDebugclrFieldHstpulldownShift)
}

// SetHstpulldown Set bit 3 to 1 to pull down 15-KOhm on USB_DP line
func (r *RegisterDebugclrType) SetHstpulldown(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebugclrFieldHstpulldownMask)|(uint32(value)<<RegisterDebugclrFieldHstpulldownShift))
}

const (
	RegisterDebugclrFieldEnhstpulldownShift = 4
	RegisterDebugclrFieldEnhstpulldownMask  = 0x30
)

// GetEnhstpulldown Set bit 5 to 1 to override the control of the USB_DP 15-KOhm pulldown
func (r *RegisterDebugclrType) GetEnhstpulldown() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugclrFieldEnhstpulldownMask) >> RegisterDebugclrFieldEnhstpulldownShift)
}

// SetEnhstpulldown Set bit 5 to 1 to override the control of the USB_DP 15-KOhm pulldown
func (r *RegisterDebugclrType) SetEnhstpulldown(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebugclrFieldEnhstpulldownMask)|(uint32(value)<<RegisterDebugclrFieldEnhstpulldownShift))
}

const (
	RegisterDebugclrFieldRsvd0Shift = 6
	RegisterDebugclrFieldRsvd0Mask  = 0xc0
)

// GetRsvd0 Reserved.
func (r *RegisterDebugclrType) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugclrFieldRsvd0Mask) >> RegisterDebugclrFieldRsvd0Shift)
}

const (
	RegisterDebugclrFieldTx2rxcountShift = 8
	RegisterDebugclrFieldTx2rxcountMask  = 0xf00
)

// GetTx2rxcount Delay in between the end of transmit to the beginning of receive
func (r *RegisterDebugclrType) GetTx2rxcount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugclrFieldTx2rxcountMask) >> RegisterDebugclrFieldTx2rxcountShift)
}

// SetTx2rxcount Delay in between the end of transmit to the beginning of receive
func (r *RegisterDebugclrType) SetTx2rxcount(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebugclrFieldTx2rxcountMask)|(uint32(value)<<RegisterDebugclrFieldTx2rxcountShift))
}

const (
	RegisterDebugclrFieldEntx2rxcountShift = 12
	RegisterDebugclrFieldEntx2rxcountMask  = 0x1000
)

// GetEntx2rxcount Set this bit to allow a countdown to transition in between TX and RX.
func (r *RegisterDebugclrType) GetEntx2rxcount() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugclrFieldEntx2rxcountMask) != 0
}

// SetEntx2rxcount Set this bit to allow a countdown to transition in between TX and RX.
func (r *RegisterDebugclrType) SetEntx2rxcount(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugclrFieldEntx2rxcountMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugclrFieldEntx2rxcountMask)
	}
}

const (
	RegisterDebugclrFieldRsvd1Shift = 13
	RegisterDebugclrFieldRsvd1Mask  = 0xe000
)

// GetRsvd1 Reserved.
func (r *RegisterDebugclrType) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugclrFieldRsvd1Mask) >> RegisterDebugclrFieldRsvd1Shift)
}

const (
	RegisterDebugclrFieldSquelchresetcountShift = 16
	RegisterDebugclrFieldSquelchresetcountMask  = 0x1f0000
)

// GetSquelchresetcount Delay in between the detection of squelch to the reset of high-speed RX.
func (r *RegisterDebugclrType) GetSquelchresetcount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugclrFieldSquelchresetcountMask) >> RegisterDebugclrFieldSquelchresetcountShift)
}

// SetSquelchresetcount Delay in between the detection of squelch to the reset of high-speed RX.
func (r *RegisterDebugclrType) SetSquelchresetcount(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebugclrFieldSquelchresetcountMask)|(uint32(value)<<RegisterDebugclrFieldSquelchresetcountShift))
}

const (
	RegisterDebugclrFieldRsvd2Shift = 21
	RegisterDebugclrFieldRsvd2Mask  = 0xe00000
)

// GetRsvd2 Reserved.
func (r *RegisterDebugclrType) GetRsvd2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugclrFieldRsvd2Mask) >> RegisterDebugclrFieldRsvd2Shift)
}

const (
	RegisterDebugclrFieldEnsquelchresetShift = 24
	RegisterDebugclrFieldEnsquelchresetMask  = 0x1000000
)

// GetEnsquelchreset Set bit to allow squelch to reset high-speed receive.
func (r *RegisterDebugclrType) GetEnsquelchreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugclrFieldEnsquelchresetMask) != 0
}

// SetEnsquelchreset Set bit to allow squelch to reset high-speed receive.
func (r *RegisterDebugclrType) SetEnsquelchreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugclrFieldEnsquelchresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugclrFieldEnsquelchresetMask)
	}
}

const (
	RegisterDebugclrFieldSquelchresetlengthShift = 25
	RegisterDebugclrFieldSquelchresetlengthMask  = 0x1e000000
)

// GetSquelchresetlength Duration of RESET in terms of the number of 480-MHz cycles.
func (r *RegisterDebugclrType) GetSquelchresetlength() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugclrFieldSquelchresetlengthMask) >> RegisterDebugclrFieldSquelchresetlengthShift)
}

// SetSquelchresetlength Duration of RESET in terms of the number of 480-MHz cycles.
func (r *RegisterDebugclrType) SetSquelchresetlength(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebugclrFieldSquelchresetlengthMask)|(uint32(value)<<RegisterDebugclrFieldSquelchresetlengthShift))
}

const (
	RegisterDebugclrFieldHostresumedebugShift = 29
	RegisterDebugclrFieldHostresumedebugMask  = 0x20000000
)

// GetHostresumedebug Choose to trigger the host resume SE0 with HOST_FORCE_LS_SE0 = 0 or UTMI_SUSPEND = 1.
func (r *RegisterDebugclrType) GetHostresumedebug() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugclrFieldHostresumedebugMask) != 0
}

// SetHostresumedebug Choose to trigger the host resume SE0 with HOST_FORCE_LS_SE0 = 0 or UTMI_SUSPEND = 1.
func (r *RegisterDebugclrType) SetHostresumedebug(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugclrFieldHostresumedebugMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugclrFieldHostresumedebugMask)
	}
}

const (
	RegisterDebugclrFieldClkgateShift = 30
	RegisterDebugclrFieldClkgateMask  = 0x40000000
)

// GetClkgate Gate Test Clocks
func (r *RegisterDebugclrType) GetClkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugclrFieldClkgateMask) != 0
}

// SetClkgate Gate Test Clocks
func (r *RegisterDebugclrType) SetClkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugclrFieldClkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugclrFieldClkgateMask)
	}
}

const (
	RegisterDebugclrFieldRsvd3Shift = 31
	RegisterDebugclrFieldRsvd3Mask  = 0x80000000
)

// GetRsvd3 Reserved.
func (r *RegisterDebugclrType) GetRsvd3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugclrFieldRsvd3Mask) != 0
}

// RegisterDebugtogType USB PHY Debug Register
type RegisterDebugtogType uint32

func (r *RegisterDebugtogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDebugtogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDebugtogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDebugtogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDebugtogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDebugtogFieldOtgidpiolockShift = 0
	RegisterDebugtogFieldOtgidpiolockMask  = 0x1
)

// GetOtgidpiolock Once OTG ID from USBPHYx_STATUS_OTGID_STATUS, use this to hold the value
func (r *RegisterDebugtogType) GetOtgidpiolock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugtogFieldOtgidpiolockMask) != 0
}

// SetOtgidpiolock Once OTG ID from USBPHYx_STATUS_OTGID_STATUS, use this to hold the value
func (r *RegisterDebugtogType) SetOtgidpiolock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugtogFieldOtgidpiolockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugtogFieldOtgidpiolockMask)
	}
}

const (
	RegisterDebugtogFieldDebuginterfaceholdShift = 1
	RegisterDebugtogFieldDebuginterfaceholdMask  = 0x2
)

// GetDebuginterfacehold Use holding registers to assist in timing for external UTMI interface.
func (r *RegisterDebugtogType) GetDebuginterfacehold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugtogFieldDebuginterfaceholdMask) != 0
}

// SetDebuginterfacehold Use holding registers to assist in timing for external UTMI interface.
func (r *RegisterDebugtogType) SetDebuginterfacehold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugtogFieldDebuginterfaceholdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugtogFieldDebuginterfaceholdMask)
	}
}

const (
	RegisterDebugtogFieldHstpulldownShift = 2
	RegisterDebugtogFieldHstpulldownMask  = 0xc
)

// GetHstpulldown Set bit 3 to 1 to pull down 15-KOhm on USB_DP line
func (r *RegisterDebugtogType) GetHstpulldown() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugtogFieldHstpulldownMask) >> RegisterDebugtogFieldHstpulldownShift)
}

// SetHstpulldown Set bit 3 to 1 to pull down 15-KOhm on USB_DP line
func (r *RegisterDebugtogType) SetHstpulldown(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebugtogFieldHstpulldownMask)|(uint32(value)<<RegisterDebugtogFieldHstpulldownShift))
}

const (
	RegisterDebugtogFieldEnhstpulldownShift = 4
	RegisterDebugtogFieldEnhstpulldownMask  = 0x30
)

// GetEnhstpulldown Set bit 5 to 1 to override the control of the USB_DP 15-KOhm pulldown
func (r *RegisterDebugtogType) GetEnhstpulldown() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugtogFieldEnhstpulldownMask) >> RegisterDebugtogFieldEnhstpulldownShift)
}

// SetEnhstpulldown Set bit 5 to 1 to override the control of the USB_DP 15-KOhm pulldown
func (r *RegisterDebugtogType) SetEnhstpulldown(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebugtogFieldEnhstpulldownMask)|(uint32(value)<<RegisterDebugtogFieldEnhstpulldownShift))
}

const (
	RegisterDebugtogFieldRsvd0Shift = 6
	RegisterDebugtogFieldRsvd0Mask  = 0xc0
)

// GetRsvd0 Reserved.
func (r *RegisterDebugtogType) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugtogFieldRsvd0Mask) >> RegisterDebugtogFieldRsvd0Shift)
}

const (
	RegisterDebugtogFieldTx2rxcountShift = 8
	RegisterDebugtogFieldTx2rxcountMask  = 0xf00
)

// GetTx2rxcount Delay in between the end of transmit to the beginning of receive
func (r *RegisterDebugtogType) GetTx2rxcount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugtogFieldTx2rxcountMask) >> RegisterDebugtogFieldTx2rxcountShift)
}

// SetTx2rxcount Delay in between the end of transmit to the beginning of receive
func (r *RegisterDebugtogType) SetTx2rxcount(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebugtogFieldTx2rxcountMask)|(uint32(value)<<RegisterDebugtogFieldTx2rxcountShift))
}

const (
	RegisterDebugtogFieldEntx2rxcountShift = 12
	RegisterDebugtogFieldEntx2rxcountMask  = 0x1000
)

// GetEntx2rxcount Set this bit to allow a countdown to transition in between TX and RX.
func (r *RegisterDebugtogType) GetEntx2rxcount() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugtogFieldEntx2rxcountMask) != 0
}

// SetEntx2rxcount Set this bit to allow a countdown to transition in between TX and RX.
func (r *RegisterDebugtogType) SetEntx2rxcount(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugtogFieldEntx2rxcountMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugtogFieldEntx2rxcountMask)
	}
}

const (
	RegisterDebugtogFieldRsvd1Shift = 13
	RegisterDebugtogFieldRsvd1Mask  = 0xe000
)

// GetRsvd1 Reserved.
func (r *RegisterDebugtogType) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugtogFieldRsvd1Mask) >> RegisterDebugtogFieldRsvd1Shift)
}

const (
	RegisterDebugtogFieldSquelchresetcountShift = 16
	RegisterDebugtogFieldSquelchresetcountMask  = 0x1f0000
)

// GetSquelchresetcount Delay in between the detection of squelch to the reset of high-speed RX.
func (r *RegisterDebugtogType) GetSquelchresetcount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugtogFieldSquelchresetcountMask) >> RegisterDebugtogFieldSquelchresetcountShift)
}

// SetSquelchresetcount Delay in between the detection of squelch to the reset of high-speed RX.
func (r *RegisterDebugtogType) SetSquelchresetcount(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebugtogFieldSquelchresetcountMask)|(uint32(value)<<RegisterDebugtogFieldSquelchresetcountShift))
}

const (
	RegisterDebugtogFieldRsvd2Shift = 21
	RegisterDebugtogFieldRsvd2Mask  = 0xe00000
)

// GetRsvd2 Reserved.
func (r *RegisterDebugtogType) GetRsvd2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugtogFieldRsvd2Mask) >> RegisterDebugtogFieldRsvd2Shift)
}

const (
	RegisterDebugtogFieldEnsquelchresetShift = 24
	RegisterDebugtogFieldEnsquelchresetMask  = 0x1000000
)

// GetEnsquelchreset Set bit to allow squelch to reset high-speed receive.
func (r *RegisterDebugtogType) GetEnsquelchreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugtogFieldEnsquelchresetMask) != 0
}

// SetEnsquelchreset Set bit to allow squelch to reset high-speed receive.
func (r *RegisterDebugtogType) SetEnsquelchreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugtogFieldEnsquelchresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugtogFieldEnsquelchresetMask)
	}
}

const (
	RegisterDebugtogFieldSquelchresetlengthShift = 25
	RegisterDebugtogFieldSquelchresetlengthMask  = 0x1e000000
)

// GetSquelchresetlength Duration of RESET in terms of the number of 480-MHz cycles.
func (r *RegisterDebugtogType) GetSquelchresetlength() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebugtogFieldSquelchresetlengthMask) >> RegisterDebugtogFieldSquelchresetlengthShift)
}

// SetSquelchresetlength Duration of RESET in terms of the number of 480-MHz cycles.
func (r *RegisterDebugtogType) SetSquelchresetlength(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebugtogFieldSquelchresetlengthMask)|(uint32(value)<<RegisterDebugtogFieldSquelchresetlengthShift))
}

const (
	RegisterDebugtogFieldHostresumedebugShift = 29
	RegisterDebugtogFieldHostresumedebugMask  = 0x20000000
)

// GetHostresumedebug Choose to trigger the host resume SE0 with HOST_FORCE_LS_SE0 = 0 or UTMI_SUSPEND = 1.
func (r *RegisterDebugtogType) GetHostresumedebug() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugtogFieldHostresumedebugMask) != 0
}

// SetHostresumedebug Choose to trigger the host resume SE0 with HOST_FORCE_LS_SE0 = 0 or UTMI_SUSPEND = 1.
func (r *RegisterDebugtogType) SetHostresumedebug(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugtogFieldHostresumedebugMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugtogFieldHostresumedebugMask)
	}
}

const (
	RegisterDebugtogFieldClkgateShift = 30
	RegisterDebugtogFieldClkgateMask  = 0x40000000
)

// GetClkgate Gate Test Clocks
func (r *RegisterDebugtogType) GetClkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugtogFieldClkgateMask) != 0
}

// SetClkgate Gate Test Clocks
func (r *RegisterDebugtogType) SetClkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugtogFieldClkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugtogFieldClkgateMask)
	}
}

const (
	RegisterDebugtogFieldRsvd3Shift = 31
	RegisterDebugtogFieldRsvd3Mask  = 0x80000000
)

// GetRsvd3 Reserved.
func (r *RegisterDebugtogType) GetRsvd3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugtogFieldRsvd3Mask) != 0
}

// RegisterDebug0statusType UTMI Debug Status Register 0
type RegisterDebug0statusType uint32

func (r *RegisterDebug0statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDebug0statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDebug0statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDebug0statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDebug0statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDebug0statusFieldLoopbackfailcountShift = 0
	RegisterDebug0statusFieldLoopbackfailcountMask  = 0xffff
)

// GetLoopbackfailcount Running count of the failed pseudo-random generator loopback
func (r *RegisterDebug0statusType) GetLoopbackfailcount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDebug0statusFieldLoopbackfailcountMask) >> RegisterDebug0statusFieldLoopbackfailcountShift)
}

const (
	RegisterDebug0statusFieldUtmirxerrorfailcountShift = 16
	RegisterDebug0statusFieldUtmirxerrorfailcountMask  = 0x3ff0000
)

// GetUtmirxerrorfailcount Running count of the UTMI_RXERROR.
func (r *RegisterDebug0statusType) GetUtmirxerrorfailcount() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDebug0statusFieldUtmirxerrorfailcountMask) >> RegisterDebug0statusFieldUtmirxerrorfailcountShift)
}

const (
	RegisterDebug0statusFieldSquelchcountShift = 26
	RegisterDebug0statusFieldSquelchcountMask  = 0xfc000000
)

// GetSquelchcount Running count of the squelch reset instead of normal end for HS RX.
func (r *RegisterDebug0statusType) GetSquelchcount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebug0statusFieldSquelchcountMask) >> RegisterDebug0statusFieldSquelchcountShift)
}

// RegisterDebug1Type UTMI Debug Status Register 1
type RegisterDebug1Type uint32

func (r *RegisterDebug1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDebug1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDebug1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDebug1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDebug1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDebug1FieldRsvd0Shift = 0
	RegisterDebug1FieldRsvd0Mask  = 0x1fff
)

// GetRsvd0 Reserved. Note: This bit should remain clear.
func (r *RegisterDebug1Type) GetRsvd0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDebug1FieldRsvd0Mask) >> RegisterDebug1FieldRsvd0Shift)
}

// SetRsvd0 Reserved. Note: This bit should remain clear.
func (r *RegisterDebug1Type) SetRsvd0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebug1FieldRsvd0Mask)|(uint32(value)<<RegisterDebug1FieldRsvd0Shift))
}

const (
	RegisterDebug1FieldEntailadjvdShift = 13
	RegisterDebug1FieldEntailadjvdMask  = 0x6000
)

// GetEntailadjvd Delay increment of the rise of squelch: 00 = Delay is nominal 01 = Delay is +20% 10 = Delay is -20% 11 = Delay is -40%
func (r *RegisterDebug1Type) GetEntailadjvd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebug1FieldEntailadjvdMask) >> RegisterDebug1FieldEntailadjvdShift)
}

// SetEntailadjvd Delay increment of the rise of squelch: 00 = Delay is nominal 01 = Delay is +20% 10 = Delay is -20% 11 = Delay is -40%
func (r *RegisterDebug1Type) SetEntailadjvd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebug1FieldEntailadjvdMask)|(uint32(value)<<RegisterDebug1FieldEntailadjvdShift))
}

const (
	RegisterDebug1FieldRsvd1Shift = 15
	RegisterDebug1FieldRsvd1Mask  = 0xffff8000
)

// GetRsvd1 Reserved.
func (r *RegisterDebug1Type) GetRsvd1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDebug1FieldRsvd1Mask) >> RegisterDebug1FieldRsvd1Shift)
}

// RegisterDebug1setType UTMI Debug Status Register 1
type RegisterDebug1setType uint32

func (r *RegisterDebug1setType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDebug1setType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDebug1setType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDebug1setType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDebug1setType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDebug1setFieldRsvd0Shift = 0
	RegisterDebug1setFieldRsvd0Mask  = 0x1fff
)

// GetRsvd0 Reserved. Note: This bit should remain clear.
func (r *RegisterDebug1setType) GetRsvd0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDebug1setFieldRsvd0Mask) >> RegisterDebug1setFieldRsvd0Shift)
}

// SetRsvd0 Reserved. Note: This bit should remain clear.
func (r *RegisterDebug1setType) SetRsvd0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebug1setFieldRsvd0Mask)|(uint32(value)<<RegisterDebug1setFieldRsvd0Shift))
}

const (
	RegisterDebug1setFieldEntailadjvdShift = 13
	RegisterDebug1setFieldEntailadjvdMask  = 0x6000
)

// GetEntailadjvd Delay increment of the rise of squelch: 00 = Delay is nominal 01 = Delay is +20% 10 = Delay is -20% 11 = Delay is -40%
func (r *RegisterDebug1setType) GetEntailadjvd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebug1setFieldEntailadjvdMask) >> RegisterDebug1setFieldEntailadjvdShift)
}

// SetEntailadjvd Delay increment of the rise of squelch: 00 = Delay is nominal 01 = Delay is +20% 10 = Delay is -20% 11 = Delay is -40%
func (r *RegisterDebug1setType) SetEntailadjvd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebug1setFieldEntailadjvdMask)|(uint32(value)<<RegisterDebug1setFieldEntailadjvdShift))
}

const (
	RegisterDebug1setFieldRsvd1Shift = 15
	RegisterDebug1setFieldRsvd1Mask  = 0xffff8000
)

// GetRsvd1 Reserved.
func (r *RegisterDebug1setType) GetRsvd1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDebug1setFieldRsvd1Mask) >> RegisterDebug1setFieldRsvd1Shift)
}

// RegisterDebug1clrType UTMI Debug Status Register 1
type RegisterDebug1clrType uint32

func (r *RegisterDebug1clrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDebug1clrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDebug1clrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDebug1clrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDebug1clrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDebug1clrFieldRsvd0Shift = 0
	RegisterDebug1clrFieldRsvd0Mask  = 0x1fff
)

// GetRsvd0 Reserved. Note: This bit should remain clear.
func (r *RegisterDebug1clrType) GetRsvd0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDebug1clrFieldRsvd0Mask) >> RegisterDebug1clrFieldRsvd0Shift)
}

// SetRsvd0 Reserved. Note: This bit should remain clear.
func (r *RegisterDebug1clrType) SetRsvd0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebug1clrFieldRsvd0Mask)|(uint32(value)<<RegisterDebug1clrFieldRsvd0Shift))
}

const (
	RegisterDebug1clrFieldEntailadjvdShift = 13
	RegisterDebug1clrFieldEntailadjvdMask  = 0x6000
)

// GetEntailadjvd Delay increment of the rise of squelch: 00 = Delay is nominal 01 = Delay is +20% 10 = Delay is -20% 11 = Delay is -40%
func (r *RegisterDebug1clrType) GetEntailadjvd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebug1clrFieldEntailadjvdMask) >> RegisterDebug1clrFieldEntailadjvdShift)
}

// SetEntailadjvd Delay increment of the rise of squelch: 00 = Delay is nominal 01 = Delay is +20% 10 = Delay is -20% 11 = Delay is -40%
func (r *RegisterDebug1clrType) SetEntailadjvd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebug1clrFieldEntailadjvdMask)|(uint32(value)<<RegisterDebug1clrFieldEntailadjvdShift))
}

const (
	RegisterDebug1clrFieldRsvd1Shift = 15
	RegisterDebug1clrFieldRsvd1Mask  = 0xffff8000
)

// GetRsvd1 Reserved.
func (r *RegisterDebug1clrType) GetRsvd1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDebug1clrFieldRsvd1Mask) >> RegisterDebug1clrFieldRsvd1Shift)
}

// RegisterDebug1togType UTMI Debug Status Register 1
type RegisterDebug1togType uint32

func (r *RegisterDebug1togType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDebug1togType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDebug1togType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDebug1togType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDebug1togType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDebug1togFieldRsvd0Shift = 0
	RegisterDebug1togFieldRsvd0Mask  = 0x1fff
)

// GetRsvd0 Reserved. Note: This bit should remain clear.
func (r *RegisterDebug1togType) GetRsvd0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDebug1togFieldRsvd0Mask) >> RegisterDebug1togFieldRsvd0Shift)
}

// SetRsvd0 Reserved. Note: This bit should remain clear.
func (r *RegisterDebug1togType) SetRsvd0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebug1togFieldRsvd0Mask)|(uint32(value)<<RegisterDebug1togFieldRsvd0Shift))
}

const (
	RegisterDebug1togFieldEntailadjvdShift = 13
	RegisterDebug1togFieldEntailadjvdMask  = 0x6000
)

// GetEntailadjvd Delay increment of the rise of squelch: 00 = Delay is nominal 01 = Delay is +20% 10 = Delay is -20% 11 = Delay is -40%
func (r *RegisterDebug1togType) GetEntailadjvd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDebug1togFieldEntailadjvdMask) >> RegisterDebug1togFieldEntailadjvdShift)
}

// SetEntailadjvd Delay increment of the rise of squelch: 00 = Delay is nominal 01 = Delay is +20% 10 = Delay is -20% 11 = Delay is -40%
func (r *RegisterDebug1togType) SetEntailadjvd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDebug1togFieldEntailadjvdMask)|(uint32(value)<<RegisterDebug1togFieldEntailadjvdShift))
}

const (
	RegisterDebug1togFieldRsvd1Shift = 15
	RegisterDebug1togFieldRsvd1Mask  = 0xffff8000
)

// GetRsvd1 Reserved.
func (r *RegisterDebug1togType) GetRsvd1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDebug1togFieldRsvd1Mask) >> RegisterDebug1togFieldRsvd1Shift)
}

// RegisterVersionType UTMI RTL Version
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

// GetStep Fixed read-only value reflecting the stepping of the RTL version.
func (r *RegisterVersionType) GetStep() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterVersionFieldStepMask) >> RegisterVersionFieldStepShift)
}

const (
	RegisterVersionFieldMinorShift = 16
	RegisterVersionFieldMinorMask  = 0xff0000
)

// GetMinor Fixed read-only value reflecting the MINOR field of the RTL version.
func (r *RegisterVersionType) GetMinor() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterVersionFieldMinorMask) >> RegisterVersionFieldMinorShift)
}

const (
	RegisterVersionFieldMajorShift = 24
	RegisterVersionFieldMajorMask  = 0xff000000
)

// GetMajor Fixed read-only value reflecting the MAJOR field of the RTL version.
func (r *RegisterVersionType) GetMajor() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterVersionFieldMajorMask) >> RegisterVersionFieldMajorShift)
}
