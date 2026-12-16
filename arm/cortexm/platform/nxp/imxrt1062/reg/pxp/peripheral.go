//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package pxp

import (
	"unsafe"
	"volatile"
)

var (
	Pxp = (*_pxp)(unsafe.Pointer(uintptr(0x402b4000)))
)

type _pxp struct {
	Ctrl           RegisterCtrlType
	Ctrlset        RegisterCtrlsetType
	Ctrlclr        RegisterCtrlclrType
	Ctrltog        RegisterCtrltogType
	Stat           RegisterStatType
	Statset        RegisterStatsetType
	Statclr        RegisterStatclrType
	Stattog        RegisterStattogType
	Outctrl        RegisterOutctrlType
	Outctrlset     RegisterOutctrlsetType
	Outctrlclr     RegisterOutctrlclrType
	Outctrltog     RegisterOutctrltogType
	Outbuf         RegisterOutbufType
	_              [12]byte
	Outbuf2        RegisterOutbuf2Type
	_              [12]byte
	Outpitch       RegisterOutpitchType
	_              [12]byte
	Outlrc         RegisterOutlrcType
	_              [12]byte
	Outpsulc       RegisterOutpsulcType
	_              [12]byte
	Outpslrc       RegisterOutpslrcType
	_              [12]byte
	Outasulc       RegisterOutasulcType
	_              [12]byte
	Outaslrc       RegisterOutaslrcType
	_              [12]byte
	Psctrl         RegisterPsctrlType
	Psctrlset      RegisterPsctrlsetType
	Psctrlclr      RegisterPsctrlclrType
	Psctrltog      RegisterPsctrltogType
	Psbuf          RegisterPsbufType
	_              [12]byte
	Psubuf         RegisterPsubufType
	_              [12]byte
	Psvbuf         RegisterPsvbufType
	_              [12]byte
	Pspitch        RegisterPspitchType
	_              [12]byte
	Psbackground   RegisterPsbackgroundType
	_              [12]byte
	Psscale        RegisterPsscaleType
	_              [12]byte
	Psoffset       RegisterPsoffsetType
	_              [12]byte
	Psclrkeylow    RegisterPsclrkeylowType
	_              [12]byte
	Psclrkeyhigh   RegisterPsclrkeyhighType
	_              [12]byte
	Asctrl         RegisterAsctrlType
	_              [12]byte
	Asbuf          RegisterAsbufType
	_              [12]byte
	Aspitch        RegisterAspitchType
	_              [12]byte
	Asclrkeylow    RegisterAsclrkeylowType
	_              [12]byte
	Asclrkeyhigh   RegisterAsclrkeyhighType
	_              [12]byte
	Csc1coef0      RegisterCsc1coef0Type
	_              [12]byte
	Csc1coef1      RegisterCsc1coef1Type
	_              [12]byte
	Csc1coef2      RegisterCsc1coef2Type
	_              [348]byte
	Power          RegisterPowerType
	_              [220]byte
	Next           RegisterNextType
	_              [60]byte
	Porterduffctrl RegisterPorterduffctrlType
}

// RegisterCtrlType Control Register 0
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
	RegisterCtrlFieldEnableShift = 0
	RegisterCtrlFieldEnableMask  = 0x1
)

// GetEnable Enables PXP operation with specified parameters
func (r *RegisterCtrlType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldEnableMask) != 0
}

// SetEnable Enables PXP operation with specified parameters
func (r *RegisterCtrlType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldEnableMask)
	}
}

const (
	RegisterCtrlFieldIrqenableShift = 1
	RegisterCtrlFieldIrqenableMask  = 0x2
)

// GetIrqenable Interrupt enable
func (r *RegisterCtrlType) GetIrqenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldIrqenableMask) != 0
}

// SetIrqenable Interrupt enable
func (r *RegisterCtrlType) SetIrqenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldIrqenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldIrqenableMask)
	}
}

const (
	RegisterCtrlFieldNextirqenableShift = 2
	RegisterCtrlFieldNextirqenableMask  = 0x4
)

// GetNextirqenable Next command interrupt enable
func (r *RegisterCtrlType) GetNextirqenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldNextirqenableMask) != 0
}

// SetNextirqenable Next command interrupt enable
func (r *RegisterCtrlType) SetNextirqenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldNextirqenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldNextirqenableMask)
	}
}

const (
	RegisterCtrlFieldEnablelcdhandshakeShift = 4
	RegisterCtrlFieldEnablelcdhandshakeMask  = 0x10
)

// GetEnablelcdhandshake Enable handshake with LCD controller
func (r *RegisterCtrlType) GetEnablelcdhandshake() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldEnablelcdhandshakeMask) != 0
}

// SetEnablelcdhandshake Enable handshake with LCD controller
func (r *RegisterCtrlType) SetEnablelcdhandshake(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldEnablelcdhandshakeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldEnablelcdhandshakeMask)
	}
}

const (
	RegisterCtrlFieldRsvd0Shift = 5
	RegisterCtrlFieldRsvd0Mask  = 0xe0
)

// GetRsvd0 Reserved, always set to zero.
func (r *RegisterCtrlType) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldRsvd0Mask) >> RegisterCtrlFieldRsvd0Shift)
}

type RegisterCtrlFieldRotateEnumType uint8

const (
	// RegisterCtrlFieldRotateEnumRot_0 ROT_0
	RegisterCtrlFieldRotateEnumRot_0 RegisterCtrlFieldRotateEnumType = 0x0

	// RegisterCtrlFieldRotateEnumRot_90 ROT_90
	RegisterCtrlFieldRotateEnumRot_90 RegisterCtrlFieldRotateEnumType = 0x1

	// RegisterCtrlFieldRotateEnumRot_180 ROT_180
	RegisterCtrlFieldRotateEnumRot_180 RegisterCtrlFieldRotateEnumType = 0x2

	// RegisterCtrlFieldRotateEnumRot_270 ROT_270
	RegisterCtrlFieldRotateEnumRot_270 RegisterCtrlFieldRotateEnumType = 0x3

	RegisterCtrlFieldRotateShift = 8
	RegisterCtrlFieldRotateMask  = 0x300
)

// GetRotate Indicates the clockwise rotation to be applied at the output buffer
func (r *RegisterCtrlType) GetRotate() RegisterCtrlFieldRotateEnumType {
	return RegisterCtrlFieldRotateEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldRotateMask) >> RegisterCtrlFieldRotateShift)
}

// SetRotate Indicates the clockwise rotation to be applied at the output buffer
func (r *RegisterCtrlType) SetRotate(value RegisterCtrlFieldRotateEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldRotateMask)|(uint32(value)<<RegisterCtrlFieldRotateShift))
}

const (
	RegisterCtrlFieldHflipShift = 10
	RegisterCtrlFieldHflipMask  = 0x400
)

// GetHflip Indicates that the output buffer should be flipped horizontally (effect applied before rotation).
func (r *RegisterCtrlType) GetHflip() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldHflipMask) != 0
}

// SetHflip Indicates that the output buffer should be flipped horizontally (effect applied before rotation).
func (r *RegisterCtrlType) SetHflip(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldHflipMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldHflipMask)
	}
}

const (
	RegisterCtrlFieldVflipShift = 11
	RegisterCtrlFieldVflipMask  = 0x800
)

// GetVflip Indicates that the output buffer should be flipped vertically (effect applied before rotation).
func (r *RegisterCtrlType) GetVflip() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldVflipMask) != 0
}

// SetVflip Indicates that the output buffer should be flipped vertically (effect applied before rotation).
func (r *RegisterCtrlType) SetVflip(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldVflipMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldVflipMask)
	}
}

const (
	RegisterCtrlFieldRsvd1Shift = 12
	RegisterCtrlFieldRsvd1Mask  = 0x3ff000
)

// GetRsvd1 Reserved, always set to zero.
func (r *RegisterCtrlType) GetRsvd1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldRsvd1Mask) >> RegisterCtrlFieldRsvd1Shift)
}

const (
	RegisterCtrlFieldRotposShift = 22
	RegisterCtrlFieldRotposMask  = 0x400000
)

// GetRotpos This bit controls where rotation will occur in the PXP datapath
func (r *RegisterCtrlType) GetRotpos() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldRotposMask) != 0
}

// SetRotpos This bit controls where rotation will occur in the PXP datapath
func (r *RegisterCtrlType) SetRotpos(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldRotposMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldRotposMask)
	}
}

type RegisterCtrlFieldBlock_sizeEnumType bool

const (
	// RegisterCtrlFieldBlocksizeEnum8x8 Process 8x8 pixel blocks.
	RegisterCtrlFieldBlocksizeEnum8x8 RegisterCtrlFieldBlock_sizeEnumType = false

	// RegisterCtrlFieldBlocksizeEnum16x16 Process 16x16 pixel blocks.
	RegisterCtrlFieldBlocksizeEnum16x16 RegisterCtrlFieldBlock_sizeEnumType = true

	RegisterCtrlFieldBlocksizeShift = 23
	RegisterCtrlFieldBlocksizeMask  = 0x800000
)

// GetBlocksize Select the block size to process.
func (r *RegisterCtrlType) GetBlocksize() RegisterCtrlFieldBlock_sizeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldBlocksizeMask) != 0
}

// SetBlocksize Select the block size to process.
func (r *RegisterCtrlType) SetBlocksize(value RegisterCtrlFieldBlock_sizeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldBlocksizeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldBlocksizeMask)
	}
}

const (
	RegisterCtrlFieldRsvd3Shift = 24
	RegisterCtrlFieldRsvd3Mask  = 0xf000000
)

// GetRsvd3 Reserved, always set to zero.
func (r *RegisterCtrlType) GetRsvd3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldRsvd3Mask) >> RegisterCtrlFieldRsvd3Shift)
}

const (
	RegisterCtrlFieldEnrepeatShift = 28
	RegisterCtrlFieldEnrepeatMask  = 0x10000000
)

// GetEnrepeat Enable the PXP to run continuously
func (r *RegisterCtrlType) GetEnrepeat() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldEnrepeatMask) != 0
}

// SetEnrepeat Enable the PXP to run continuously
func (r *RegisterCtrlType) SetEnrepeat(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldEnrepeatMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldEnrepeatMask)
	}
}

const (
	RegisterCtrlFieldRsvd4Shift = 29
	RegisterCtrlFieldRsvd4Mask  = 0x20000000
)

// GetRsvd4 Reserved, always set to zero.
func (r *RegisterCtrlType) GetRsvd4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldRsvd4Mask) != 0
}

const (
	RegisterCtrlFieldClkgateShift = 30
	RegisterCtrlFieldClkgateMask  = 0x40000000
)

// GetClkgate This bit must be set to zero for normal operation
func (r *RegisterCtrlType) GetClkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldClkgateMask) != 0
}

// SetClkgate This bit must be set to zero for normal operation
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

// GetSftrst Set this bit to zero to enable normal PXP operation
func (r *RegisterCtrlType) GetSftrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSftrstMask) != 0
}

// SetSftrst Set this bit to zero to enable normal PXP operation
func (r *RegisterCtrlType) SetSftrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldSftrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSftrstMask)
	}
}

// RegisterCtrlsetType Control Register 0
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
	RegisterCtrlsetFieldEnableShift = 0
	RegisterCtrlsetFieldEnableMask  = 0x1
)

// GetEnable Enables PXP operation with specified parameters
func (r *RegisterCtrlsetType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldEnableMask) != 0
}

// SetEnable Enables PXP operation with specified parameters
func (r *RegisterCtrlsetType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldEnableMask)
	}
}

const (
	RegisterCtrlsetFieldIrqenableShift = 1
	RegisterCtrlsetFieldIrqenableMask  = 0x2
)

// GetIrqenable Interrupt enable
func (r *RegisterCtrlsetType) GetIrqenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldIrqenableMask) != 0
}

// SetIrqenable Interrupt enable
func (r *RegisterCtrlsetType) SetIrqenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldIrqenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldIrqenableMask)
	}
}

const (
	RegisterCtrlsetFieldNextirqenableShift = 2
	RegisterCtrlsetFieldNextirqenableMask  = 0x4
)

// GetNextirqenable Next command interrupt enable
func (r *RegisterCtrlsetType) GetNextirqenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldNextirqenableMask) != 0
}

// SetNextirqenable Next command interrupt enable
func (r *RegisterCtrlsetType) SetNextirqenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldNextirqenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldNextirqenableMask)
	}
}

const (
	RegisterCtrlsetFieldEnablelcdhandshakeShift = 4
	RegisterCtrlsetFieldEnablelcdhandshakeMask  = 0x10
)

// GetEnablelcdhandshake Enable handshake with LCD controller
func (r *RegisterCtrlsetType) GetEnablelcdhandshake() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldEnablelcdhandshakeMask) != 0
}

// SetEnablelcdhandshake Enable handshake with LCD controller
func (r *RegisterCtrlsetType) SetEnablelcdhandshake(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldEnablelcdhandshakeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldEnablelcdhandshakeMask)
	}
}

const (
	RegisterCtrlsetFieldRsvd0Shift = 5
	RegisterCtrlsetFieldRsvd0Mask  = 0xe0
)

// GetRsvd0 Reserved, always set to zero.
func (r *RegisterCtrlsetType) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldRsvd0Mask) >> RegisterCtrlsetFieldRsvd0Shift)
}

type RegisterCtrlsetFieldRotateEnumType uint8

const (
	// RegisterCtrlsetFieldRotateEnumRot_0 ROT_0
	RegisterCtrlsetFieldRotateEnumRot_0 RegisterCtrlsetFieldRotateEnumType = 0x0

	// RegisterCtrlsetFieldRotateEnumRot_90 ROT_90
	RegisterCtrlsetFieldRotateEnumRot_90 RegisterCtrlsetFieldRotateEnumType = 0x1

	// RegisterCtrlsetFieldRotateEnumRot_180 ROT_180
	RegisterCtrlsetFieldRotateEnumRot_180 RegisterCtrlsetFieldRotateEnumType = 0x2

	// RegisterCtrlsetFieldRotateEnumRot_270 ROT_270
	RegisterCtrlsetFieldRotateEnumRot_270 RegisterCtrlsetFieldRotateEnumType = 0x3

	RegisterCtrlsetFieldRotateShift = 8
	RegisterCtrlsetFieldRotateMask  = 0x300
)

// GetRotate Indicates the clockwise rotation to be applied at the output buffer
func (r *RegisterCtrlsetType) GetRotate() RegisterCtrlsetFieldRotateEnumType {
	return RegisterCtrlsetFieldRotateEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldRotateMask) >> RegisterCtrlsetFieldRotateShift)
}

// SetRotate Indicates the clockwise rotation to be applied at the output buffer
func (r *RegisterCtrlsetType) SetRotate(value RegisterCtrlsetFieldRotateEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldRotateMask)|(uint32(value)<<RegisterCtrlsetFieldRotateShift))
}

const (
	RegisterCtrlsetFieldHflipShift = 10
	RegisterCtrlsetFieldHflipMask  = 0x400
)

// GetHflip Indicates that the output buffer should be flipped horizontally (effect applied before rotation).
func (r *RegisterCtrlsetType) GetHflip() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldHflipMask) != 0
}

// SetHflip Indicates that the output buffer should be flipped horizontally (effect applied before rotation).
func (r *RegisterCtrlsetType) SetHflip(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldHflipMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldHflipMask)
	}
}

const (
	RegisterCtrlsetFieldVflipShift = 11
	RegisterCtrlsetFieldVflipMask  = 0x800
)

// GetVflip Indicates that the output buffer should be flipped vertically (effect applied before rotation).
func (r *RegisterCtrlsetType) GetVflip() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldVflipMask) != 0
}

// SetVflip Indicates that the output buffer should be flipped vertically (effect applied before rotation).
func (r *RegisterCtrlsetType) SetVflip(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldVflipMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldVflipMask)
	}
}

const (
	RegisterCtrlsetFieldRsvd1Shift = 12
	RegisterCtrlsetFieldRsvd1Mask  = 0x3ff000
)

// GetRsvd1 Reserved, always set to zero.
func (r *RegisterCtrlsetType) GetRsvd1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldRsvd1Mask) >> RegisterCtrlsetFieldRsvd1Shift)
}

const (
	RegisterCtrlsetFieldRotposShift = 22
	RegisterCtrlsetFieldRotposMask  = 0x400000
)

// GetRotpos This bit controls where rotation will occur in the PXP datapath
func (r *RegisterCtrlsetType) GetRotpos() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldRotposMask) != 0
}

// SetRotpos This bit controls where rotation will occur in the PXP datapath
func (r *RegisterCtrlsetType) SetRotpos(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldRotposMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldRotposMask)
	}
}

type RegisterCtrlsetFieldBlock_sizeEnumType bool

const (
	// RegisterCtrlsetFieldBlocksizeEnum8x8 Process 8x8 pixel blocks.
	RegisterCtrlsetFieldBlocksizeEnum8x8 RegisterCtrlsetFieldBlock_sizeEnumType = false

	// RegisterCtrlsetFieldBlocksizeEnum16x16 Process 16x16 pixel blocks.
	RegisterCtrlsetFieldBlocksizeEnum16x16 RegisterCtrlsetFieldBlock_sizeEnumType = true

	RegisterCtrlsetFieldBlocksizeShift = 23
	RegisterCtrlsetFieldBlocksizeMask  = 0x800000
)

// GetBlocksize Select the block size to process.
func (r *RegisterCtrlsetType) GetBlocksize() RegisterCtrlsetFieldBlock_sizeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldBlocksizeMask) != 0
}

// SetBlocksize Select the block size to process.
func (r *RegisterCtrlsetType) SetBlocksize(value RegisterCtrlsetFieldBlock_sizeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldBlocksizeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldBlocksizeMask)
	}
}

const (
	RegisterCtrlsetFieldRsvd3Shift = 24
	RegisterCtrlsetFieldRsvd3Mask  = 0xf000000
)

// GetRsvd3 Reserved, always set to zero.
func (r *RegisterCtrlsetType) GetRsvd3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldRsvd3Mask) >> RegisterCtrlsetFieldRsvd3Shift)
}

const (
	RegisterCtrlsetFieldEnrepeatShift = 28
	RegisterCtrlsetFieldEnrepeatMask  = 0x10000000
)

// GetEnrepeat Enable the PXP to run continuously
func (r *RegisterCtrlsetType) GetEnrepeat() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldEnrepeatMask) != 0
}

// SetEnrepeat Enable the PXP to run continuously
func (r *RegisterCtrlsetType) SetEnrepeat(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldEnrepeatMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldEnrepeatMask)
	}
}

const (
	RegisterCtrlsetFieldRsvd4Shift = 29
	RegisterCtrlsetFieldRsvd4Mask  = 0x20000000
)

// GetRsvd4 Reserved, always set to zero.
func (r *RegisterCtrlsetType) GetRsvd4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldRsvd4Mask) != 0
}

const (
	RegisterCtrlsetFieldClkgateShift = 30
	RegisterCtrlsetFieldClkgateMask  = 0x40000000
)

// GetClkgate This bit must be set to zero for normal operation
func (r *RegisterCtrlsetType) GetClkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldClkgateMask) != 0
}

// SetClkgate This bit must be set to zero for normal operation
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

// GetSftrst Set this bit to zero to enable normal PXP operation
func (r *RegisterCtrlsetType) GetSftrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldSftrstMask) != 0
}

// SetSftrst Set this bit to zero to enable normal PXP operation
func (r *RegisterCtrlsetType) SetSftrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldSftrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldSftrstMask)
	}
}

// RegisterCtrlclrType Control Register 0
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
	RegisterCtrlclrFieldEnableShift = 0
	RegisterCtrlclrFieldEnableMask  = 0x1
)

// GetEnable Enables PXP operation with specified parameters
func (r *RegisterCtrlclrType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldEnableMask) != 0
}

// SetEnable Enables PXP operation with specified parameters
func (r *RegisterCtrlclrType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldEnableMask)
	}
}

const (
	RegisterCtrlclrFieldIrqenableShift = 1
	RegisterCtrlclrFieldIrqenableMask  = 0x2
)

// GetIrqenable Interrupt enable
func (r *RegisterCtrlclrType) GetIrqenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldIrqenableMask) != 0
}

// SetIrqenable Interrupt enable
func (r *RegisterCtrlclrType) SetIrqenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldIrqenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldIrqenableMask)
	}
}

const (
	RegisterCtrlclrFieldNextirqenableShift = 2
	RegisterCtrlclrFieldNextirqenableMask  = 0x4
)

// GetNextirqenable Next command interrupt enable
func (r *RegisterCtrlclrType) GetNextirqenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldNextirqenableMask) != 0
}

// SetNextirqenable Next command interrupt enable
func (r *RegisterCtrlclrType) SetNextirqenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldNextirqenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldNextirqenableMask)
	}
}

const (
	RegisterCtrlclrFieldEnablelcdhandshakeShift = 4
	RegisterCtrlclrFieldEnablelcdhandshakeMask  = 0x10
)

// GetEnablelcdhandshake Enable handshake with LCD controller
func (r *RegisterCtrlclrType) GetEnablelcdhandshake() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldEnablelcdhandshakeMask) != 0
}

// SetEnablelcdhandshake Enable handshake with LCD controller
func (r *RegisterCtrlclrType) SetEnablelcdhandshake(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldEnablelcdhandshakeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldEnablelcdhandshakeMask)
	}
}

const (
	RegisterCtrlclrFieldRsvd0Shift = 5
	RegisterCtrlclrFieldRsvd0Mask  = 0xe0
)

// GetRsvd0 Reserved, always set to zero.
func (r *RegisterCtrlclrType) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldRsvd0Mask) >> RegisterCtrlclrFieldRsvd0Shift)
}

type RegisterCtrlclrFieldRotateEnumType uint8

const (
	// RegisterCtrlclrFieldRotateEnumRot_0 ROT_0
	RegisterCtrlclrFieldRotateEnumRot_0 RegisterCtrlclrFieldRotateEnumType = 0x0

	// RegisterCtrlclrFieldRotateEnumRot_90 ROT_90
	RegisterCtrlclrFieldRotateEnumRot_90 RegisterCtrlclrFieldRotateEnumType = 0x1

	// RegisterCtrlclrFieldRotateEnumRot_180 ROT_180
	RegisterCtrlclrFieldRotateEnumRot_180 RegisterCtrlclrFieldRotateEnumType = 0x2

	// RegisterCtrlclrFieldRotateEnumRot_270 ROT_270
	RegisterCtrlclrFieldRotateEnumRot_270 RegisterCtrlclrFieldRotateEnumType = 0x3

	RegisterCtrlclrFieldRotateShift = 8
	RegisterCtrlclrFieldRotateMask  = 0x300
)

// GetRotate Indicates the clockwise rotation to be applied at the output buffer
func (r *RegisterCtrlclrType) GetRotate() RegisterCtrlclrFieldRotateEnumType {
	return RegisterCtrlclrFieldRotateEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldRotateMask) >> RegisterCtrlclrFieldRotateShift)
}

// SetRotate Indicates the clockwise rotation to be applied at the output buffer
func (r *RegisterCtrlclrType) SetRotate(value RegisterCtrlclrFieldRotateEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldRotateMask)|(uint32(value)<<RegisterCtrlclrFieldRotateShift))
}

const (
	RegisterCtrlclrFieldHflipShift = 10
	RegisterCtrlclrFieldHflipMask  = 0x400
)

// GetHflip Indicates that the output buffer should be flipped horizontally (effect applied before rotation).
func (r *RegisterCtrlclrType) GetHflip() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldHflipMask) != 0
}

// SetHflip Indicates that the output buffer should be flipped horizontally (effect applied before rotation).
func (r *RegisterCtrlclrType) SetHflip(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldHflipMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldHflipMask)
	}
}

const (
	RegisterCtrlclrFieldVflipShift = 11
	RegisterCtrlclrFieldVflipMask  = 0x800
)

// GetVflip Indicates that the output buffer should be flipped vertically (effect applied before rotation).
func (r *RegisterCtrlclrType) GetVflip() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldVflipMask) != 0
}

// SetVflip Indicates that the output buffer should be flipped vertically (effect applied before rotation).
func (r *RegisterCtrlclrType) SetVflip(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldVflipMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldVflipMask)
	}
}

const (
	RegisterCtrlclrFieldRsvd1Shift = 12
	RegisterCtrlclrFieldRsvd1Mask  = 0x3ff000
)

// GetRsvd1 Reserved, always set to zero.
func (r *RegisterCtrlclrType) GetRsvd1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldRsvd1Mask) >> RegisterCtrlclrFieldRsvd1Shift)
}

const (
	RegisterCtrlclrFieldRotposShift = 22
	RegisterCtrlclrFieldRotposMask  = 0x400000
)

// GetRotpos This bit controls where rotation will occur in the PXP datapath
func (r *RegisterCtrlclrType) GetRotpos() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldRotposMask) != 0
}

// SetRotpos This bit controls where rotation will occur in the PXP datapath
func (r *RegisterCtrlclrType) SetRotpos(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldRotposMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldRotposMask)
	}
}

type RegisterCtrlclrFieldBlock_sizeEnumType bool

const (
	// RegisterCtrlclrFieldBlocksizeEnum8x8 Process 8x8 pixel blocks.
	RegisterCtrlclrFieldBlocksizeEnum8x8 RegisterCtrlclrFieldBlock_sizeEnumType = false

	// RegisterCtrlclrFieldBlocksizeEnum16x16 Process 16x16 pixel blocks.
	RegisterCtrlclrFieldBlocksizeEnum16x16 RegisterCtrlclrFieldBlock_sizeEnumType = true

	RegisterCtrlclrFieldBlocksizeShift = 23
	RegisterCtrlclrFieldBlocksizeMask  = 0x800000
)

// GetBlocksize Select the block size to process.
func (r *RegisterCtrlclrType) GetBlocksize() RegisterCtrlclrFieldBlock_sizeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldBlocksizeMask) != 0
}

// SetBlocksize Select the block size to process.
func (r *RegisterCtrlclrType) SetBlocksize(value RegisterCtrlclrFieldBlock_sizeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldBlocksizeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldBlocksizeMask)
	}
}

const (
	RegisterCtrlclrFieldRsvd3Shift = 24
	RegisterCtrlclrFieldRsvd3Mask  = 0xf000000
)

// GetRsvd3 Reserved, always set to zero.
func (r *RegisterCtrlclrType) GetRsvd3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldRsvd3Mask) >> RegisterCtrlclrFieldRsvd3Shift)
}

const (
	RegisterCtrlclrFieldEnrepeatShift = 28
	RegisterCtrlclrFieldEnrepeatMask  = 0x10000000
)

// GetEnrepeat Enable the PXP to run continuously
func (r *RegisterCtrlclrType) GetEnrepeat() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldEnrepeatMask) != 0
}

// SetEnrepeat Enable the PXP to run continuously
func (r *RegisterCtrlclrType) SetEnrepeat(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldEnrepeatMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldEnrepeatMask)
	}
}

const (
	RegisterCtrlclrFieldRsvd4Shift = 29
	RegisterCtrlclrFieldRsvd4Mask  = 0x20000000
)

// GetRsvd4 Reserved, always set to zero.
func (r *RegisterCtrlclrType) GetRsvd4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldRsvd4Mask) != 0
}

const (
	RegisterCtrlclrFieldClkgateShift = 30
	RegisterCtrlclrFieldClkgateMask  = 0x40000000
)

// GetClkgate This bit must be set to zero for normal operation
func (r *RegisterCtrlclrType) GetClkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldClkgateMask) != 0
}

// SetClkgate This bit must be set to zero for normal operation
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

// GetSftrst Set this bit to zero to enable normal PXP operation
func (r *RegisterCtrlclrType) GetSftrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldSftrstMask) != 0
}

// SetSftrst Set this bit to zero to enable normal PXP operation
func (r *RegisterCtrlclrType) SetSftrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldSftrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldSftrstMask)
	}
}

// RegisterCtrltogType Control Register 0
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
	RegisterCtrltogFieldEnableShift = 0
	RegisterCtrltogFieldEnableMask  = 0x1
)

// GetEnable Enables PXP operation with specified parameters
func (r *RegisterCtrltogType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldEnableMask) != 0
}

// SetEnable Enables PXP operation with specified parameters
func (r *RegisterCtrltogType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldEnableMask)
	}
}

const (
	RegisterCtrltogFieldIrqenableShift = 1
	RegisterCtrltogFieldIrqenableMask  = 0x2
)

// GetIrqenable Interrupt enable
func (r *RegisterCtrltogType) GetIrqenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldIrqenableMask) != 0
}

// SetIrqenable Interrupt enable
func (r *RegisterCtrltogType) SetIrqenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldIrqenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldIrqenableMask)
	}
}

const (
	RegisterCtrltogFieldNextirqenableShift = 2
	RegisterCtrltogFieldNextirqenableMask  = 0x4
)

// GetNextirqenable Next command interrupt enable
func (r *RegisterCtrltogType) GetNextirqenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldNextirqenableMask) != 0
}

// SetNextirqenable Next command interrupt enable
func (r *RegisterCtrltogType) SetNextirqenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldNextirqenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldNextirqenableMask)
	}
}

const (
	RegisterCtrltogFieldEnablelcdhandshakeShift = 4
	RegisterCtrltogFieldEnablelcdhandshakeMask  = 0x10
)

// GetEnablelcdhandshake Enable handshake with LCD controller
func (r *RegisterCtrltogType) GetEnablelcdhandshake() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldEnablelcdhandshakeMask) != 0
}

// SetEnablelcdhandshake Enable handshake with LCD controller
func (r *RegisterCtrltogType) SetEnablelcdhandshake(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldEnablelcdhandshakeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldEnablelcdhandshakeMask)
	}
}

const (
	RegisterCtrltogFieldRsvd0Shift = 5
	RegisterCtrltogFieldRsvd0Mask  = 0xe0
)

// GetRsvd0 Reserved, always set to zero.
func (r *RegisterCtrltogType) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldRsvd0Mask) >> RegisterCtrltogFieldRsvd0Shift)
}

type RegisterCtrltogFieldRotateEnumType uint8

const (
	// RegisterCtrltogFieldRotateEnumRot_0 ROT_0
	RegisterCtrltogFieldRotateEnumRot_0 RegisterCtrltogFieldRotateEnumType = 0x0

	// RegisterCtrltogFieldRotateEnumRot_90 ROT_90
	RegisterCtrltogFieldRotateEnumRot_90 RegisterCtrltogFieldRotateEnumType = 0x1

	// RegisterCtrltogFieldRotateEnumRot_180 ROT_180
	RegisterCtrltogFieldRotateEnumRot_180 RegisterCtrltogFieldRotateEnumType = 0x2

	// RegisterCtrltogFieldRotateEnumRot_270 ROT_270
	RegisterCtrltogFieldRotateEnumRot_270 RegisterCtrltogFieldRotateEnumType = 0x3

	RegisterCtrltogFieldRotateShift = 8
	RegisterCtrltogFieldRotateMask  = 0x300
)

// GetRotate Indicates the clockwise rotation to be applied at the output buffer
func (r *RegisterCtrltogType) GetRotate() RegisterCtrltogFieldRotateEnumType {
	return RegisterCtrltogFieldRotateEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldRotateMask) >> RegisterCtrltogFieldRotateShift)
}

// SetRotate Indicates the clockwise rotation to be applied at the output buffer
func (r *RegisterCtrltogType) SetRotate(value RegisterCtrltogFieldRotateEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldRotateMask)|(uint32(value)<<RegisterCtrltogFieldRotateShift))
}

const (
	RegisterCtrltogFieldHflipShift = 10
	RegisterCtrltogFieldHflipMask  = 0x400
)

// GetHflip Indicates that the output buffer should be flipped horizontally (effect applied before rotation).
func (r *RegisterCtrltogType) GetHflip() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldHflipMask) != 0
}

// SetHflip Indicates that the output buffer should be flipped horizontally (effect applied before rotation).
func (r *RegisterCtrltogType) SetHflip(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldHflipMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldHflipMask)
	}
}

const (
	RegisterCtrltogFieldVflipShift = 11
	RegisterCtrltogFieldVflipMask  = 0x800
)

// GetVflip Indicates that the output buffer should be flipped vertically (effect applied before rotation).
func (r *RegisterCtrltogType) GetVflip() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldVflipMask) != 0
}

// SetVflip Indicates that the output buffer should be flipped vertically (effect applied before rotation).
func (r *RegisterCtrltogType) SetVflip(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldVflipMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldVflipMask)
	}
}

const (
	RegisterCtrltogFieldRsvd1Shift = 12
	RegisterCtrltogFieldRsvd1Mask  = 0x3ff000
)

// GetRsvd1 Reserved, always set to zero.
func (r *RegisterCtrltogType) GetRsvd1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldRsvd1Mask) >> RegisterCtrltogFieldRsvd1Shift)
}

const (
	RegisterCtrltogFieldRotposShift = 22
	RegisterCtrltogFieldRotposMask  = 0x400000
)

// GetRotpos This bit controls where rotation will occur in the PXP datapath
func (r *RegisterCtrltogType) GetRotpos() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldRotposMask) != 0
}

// SetRotpos This bit controls where rotation will occur in the PXP datapath
func (r *RegisterCtrltogType) SetRotpos(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldRotposMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldRotposMask)
	}
}

type RegisterCtrltogFieldBlock_sizeEnumType bool

const (
	// RegisterCtrltogFieldBlocksizeEnum8x8 Process 8x8 pixel blocks.
	RegisterCtrltogFieldBlocksizeEnum8x8 RegisterCtrltogFieldBlock_sizeEnumType = false

	// RegisterCtrltogFieldBlocksizeEnum16x16 Process 16x16 pixel blocks.
	RegisterCtrltogFieldBlocksizeEnum16x16 RegisterCtrltogFieldBlock_sizeEnumType = true

	RegisterCtrltogFieldBlocksizeShift = 23
	RegisterCtrltogFieldBlocksizeMask  = 0x800000
)

// GetBlocksize Select the block size to process.
func (r *RegisterCtrltogType) GetBlocksize() RegisterCtrltogFieldBlock_sizeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldBlocksizeMask) != 0
}

// SetBlocksize Select the block size to process.
func (r *RegisterCtrltogType) SetBlocksize(value RegisterCtrltogFieldBlock_sizeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldBlocksizeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldBlocksizeMask)
	}
}

const (
	RegisterCtrltogFieldRsvd3Shift = 24
	RegisterCtrltogFieldRsvd3Mask  = 0xf000000
)

// GetRsvd3 Reserved, always set to zero.
func (r *RegisterCtrltogType) GetRsvd3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldRsvd3Mask) >> RegisterCtrltogFieldRsvd3Shift)
}

const (
	RegisterCtrltogFieldEnrepeatShift = 28
	RegisterCtrltogFieldEnrepeatMask  = 0x10000000
)

// GetEnrepeat Enable the PXP to run continuously
func (r *RegisterCtrltogType) GetEnrepeat() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldEnrepeatMask) != 0
}

// SetEnrepeat Enable the PXP to run continuously
func (r *RegisterCtrltogType) SetEnrepeat(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldEnrepeatMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldEnrepeatMask)
	}
}

const (
	RegisterCtrltogFieldRsvd4Shift = 29
	RegisterCtrltogFieldRsvd4Mask  = 0x20000000
)

// GetRsvd4 Reserved, always set to zero.
func (r *RegisterCtrltogType) GetRsvd4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldRsvd4Mask) != 0
}

const (
	RegisterCtrltogFieldClkgateShift = 30
	RegisterCtrltogFieldClkgateMask  = 0x40000000
)

// GetClkgate This bit must be set to zero for normal operation
func (r *RegisterCtrltogType) GetClkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldClkgateMask) != 0
}

// SetClkgate This bit must be set to zero for normal operation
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

// GetSftrst Set this bit to zero to enable normal PXP operation
func (r *RegisterCtrltogType) GetSftrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldSftrstMask) != 0
}

// SetSftrst Set this bit to zero to enable normal PXP operation
func (r *RegisterCtrltogType) SetSftrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldSftrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldSftrstMask)
	}
}

// RegisterStatType Status Register
type RegisterStatType uint32

func (r *RegisterStatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStatType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStatType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatFieldIrqShift = 0
	RegisterStatFieldIrqMask  = 0x1
)

// GetIrq Indicates current PXP interrupt status
func (r *RegisterStatType) GetIrq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldIrqMask) != 0
}

// SetIrq Indicates current PXP interrupt status
func (r *RegisterStatType) SetIrq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterStatFieldIrqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterStatFieldIrqMask)
	}
}

const (
	RegisterStatFieldAxiwriteerrorShift = 1
	RegisterStatFieldAxiwriteerrorMask  = 0x2
)

// GetAxiwriteerror Indicates PXP encountered an AXI write error and processing has been terminated.
func (r *RegisterStatType) GetAxiwriteerror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldAxiwriteerrorMask) != 0
}

// SetAxiwriteerror Indicates PXP encountered an AXI write error and processing has been terminated.
func (r *RegisterStatType) SetAxiwriteerror(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterStatFieldAxiwriteerrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterStatFieldAxiwriteerrorMask)
	}
}

const (
	RegisterStatFieldAxireaderrorShift = 2
	RegisterStatFieldAxireaderrorMask  = 0x4
)

// GetAxireaderror Indicates PXP encountered an AXI read error and processing has been terminated.
func (r *RegisterStatType) GetAxireaderror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldAxireaderrorMask) != 0
}

// SetAxireaderror Indicates PXP encountered an AXI read error and processing has been terminated.
func (r *RegisterStatType) SetAxireaderror(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterStatFieldAxireaderrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterStatFieldAxireaderrorMask)
	}
}

const (
	RegisterStatFieldNextirqShift = 3
	RegisterStatFieldNextirqMask  = 0x8
)

// GetNextirq Indicates that a command issued with the "Next Command" functionality has been issued and that a new command may be initiated with a write to the PXP_NEXT register
func (r *RegisterStatType) GetNextirq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldNextirqMask) != 0
}

// SetNextirq Indicates that a command issued with the "Next Command" functionality has been issued and that a new command may be initiated with a write to the PXP_NEXT register
func (r *RegisterStatType) SetNextirq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterStatFieldNextirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterStatFieldNextirqMask)
	}
}

const (
	RegisterStatFieldAxierroridShift = 4
	RegisterStatFieldAxierroridMask  = 0xf0
)

// GetAxierrorid Indicates the AXI ID of the failing bus operation.
func (r *RegisterStatType) GetAxierrorid() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldAxierroridMask) >> RegisterStatFieldAxierroridShift)
}

const (
	RegisterStatFieldLutdmaloaddoneirqShift = 8
	RegisterStatFieldLutdmaloaddoneirqMask  = 0x100
)

// GetLutdmaloaddoneirq Indicates that the LUT DMA transfer has completed.
func (r *RegisterStatType) GetLutdmaloaddoneirq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldLutdmaloaddoneirqMask) != 0
}

// SetLutdmaloaddoneirq Indicates that the LUT DMA transfer has completed.
func (r *RegisterStatType) SetLutdmaloaddoneirq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterStatFieldLutdmaloaddoneirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterStatFieldLutdmaloaddoneirqMask)
	}
}

const (
	RegisterStatFieldRsvd2Shift = 9
	RegisterStatFieldRsvd2Mask  = 0xfe00
)

// GetRsvd2 Reserved, always set to zero.
func (r *RegisterStatType) GetRsvd2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldRsvd2Mask) >> RegisterStatFieldRsvd2Shift)
}

const (
	RegisterStatFieldBlockyShift = 16
	RegisterStatFieldBlockyMask  = 0xff0000
)

// GetBlocky Indicates the X coordinate of the block currently being rendered.
func (r *RegisterStatType) GetBlocky() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldBlockyMask) >> RegisterStatFieldBlockyShift)
}

const (
	RegisterStatFieldBlockxShift = 24
	RegisterStatFieldBlockxMask  = 0xff000000
)

// GetBlockx Indicates the X coordinate of the block currently being rendered.
func (r *RegisterStatType) GetBlockx() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldBlockxMask) >> RegisterStatFieldBlockxShift)
}

// RegisterStatsetType Status Register
type RegisterStatsetType uint32

func (r *RegisterStatsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStatsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStatsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStatsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatsetFieldIrqShift = 0
	RegisterStatsetFieldIrqMask  = 0x1
)

// GetIrq Indicates current PXP interrupt status
func (r *RegisterStatsetType) GetIrq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatsetFieldIrqMask) != 0
}

// SetIrq Indicates current PXP interrupt status
func (r *RegisterStatsetType) SetIrq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterStatsetFieldIrqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterStatsetFieldIrqMask)
	}
}

const (
	RegisterStatsetFieldAxiwriteerrorShift = 1
	RegisterStatsetFieldAxiwriteerrorMask  = 0x2
)

// GetAxiwriteerror Indicates PXP encountered an AXI write error and processing has been terminated.
func (r *RegisterStatsetType) GetAxiwriteerror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatsetFieldAxiwriteerrorMask) != 0
}

// SetAxiwriteerror Indicates PXP encountered an AXI write error and processing has been terminated.
func (r *RegisterStatsetType) SetAxiwriteerror(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterStatsetFieldAxiwriteerrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterStatsetFieldAxiwriteerrorMask)
	}
}

const (
	RegisterStatsetFieldAxireaderrorShift = 2
	RegisterStatsetFieldAxireaderrorMask  = 0x4
)

// GetAxireaderror Indicates PXP encountered an AXI read error and processing has been terminated.
func (r *RegisterStatsetType) GetAxireaderror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatsetFieldAxireaderrorMask) != 0
}

// SetAxireaderror Indicates PXP encountered an AXI read error and processing has been terminated.
func (r *RegisterStatsetType) SetAxireaderror(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterStatsetFieldAxireaderrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterStatsetFieldAxireaderrorMask)
	}
}

const (
	RegisterStatsetFieldNextirqShift = 3
	RegisterStatsetFieldNextirqMask  = 0x8
)

// GetNextirq Indicates that a command issued with the "Next Command" functionality has been issued and that a new command may be initiated with a write to the PXP_NEXT register
func (r *RegisterStatsetType) GetNextirq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatsetFieldNextirqMask) != 0
}

// SetNextirq Indicates that a command issued with the "Next Command" functionality has been issued and that a new command may be initiated with a write to the PXP_NEXT register
func (r *RegisterStatsetType) SetNextirq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterStatsetFieldNextirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterStatsetFieldNextirqMask)
	}
}

const (
	RegisterStatsetFieldAxierroridShift = 4
	RegisterStatsetFieldAxierroridMask  = 0xf0
)

// GetAxierrorid Indicates the AXI ID of the failing bus operation.
func (r *RegisterStatsetType) GetAxierrorid() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatsetFieldAxierroridMask) >> RegisterStatsetFieldAxierroridShift)
}

const (
	RegisterStatsetFieldLutdmaloaddoneirqShift = 8
	RegisterStatsetFieldLutdmaloaddoneirqMask  = 0x100
)

// GetLutdmaloaddoneirq Indicates that the LUT DMA transfer has completed.
func (r *RegisterStatsetType) GetLutdmaloaddoneirq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatsetFieldLutdmaloaddoneirqMask) != 0
}

// SetLutdmaloaddoneirq Indicates that the LUT DMA transfer has completed.
func (r *RegisterStatsetType) SetLutdmaloaddoneirq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterStatsetFieldLutdmaloaddoneirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterStatsetFieldLutdmaloaddoneirqMask)
	}
}

const (
	RegisterStatsetFieldRsvd2Shift = 9
	RegisterStatsetFieldRsvd2Mask  = 0xfe00
)

// GetRsvd2 Reserved, always set to zero.
func (r *RegisterStatsetType) GetRsvd2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatsetFieldRsvd2Mask) >> RegisterStatsetFieldRsvd2Shift)
}

const (
	RegisterStatsetFieldBlockyShift = 16
	RegisterStatsetFieldBlockyMask  = 0xff0000
)

// GetBlocky Indicates the X coordinate of the block currently being rendered.
func (r *RegisterStatsetType) GetBlocky() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatsetFieldBlockyMask) >> RegisterStatsetFieldBlockyShift)
}

const (
	RegisterStatsetFieldBlockxShift = 24
	RegisterStatsetFieldBlockxMask  = 0xff000000
)

// GetBlockx Indicates the X coordinate of the block currently being rendered.
func (r *RegisterStatsetType) GetBlockx() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatsetFieldBlockxMask) >> RegisterStatsetFieldBlockxShift)
}

// RegisterStatclrType Status Register
type RegisterStatclrType uint32

func (r *RegisterStatclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStatclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStatclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStatclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatclrFieldIrqShift = 0
	RegisterStatclrFieldIrqMask  = 0x1
)

// GetIrq Indicates current PXP interrupt status
func (r *RegisterStatclrType) GetIrq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatclrFieldIrqMask) != 0
}

// SetIrq Indicates current PXP interrupt status
func (r *RegisterStatclrType) SetIrq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterStatclrFieldIrqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterStatclrFieldIrqMask)
	}
}

const (
	RegisterStatclrFieldAxiwriteerrorShift = 1
	RegisterStatclrFieldAxiwriteerrorMask  = 0x2
)

// GetAxiwriteerror Indicates PXP encountered an AXI write error and processing has been terminated.
func (r *RegisterStatclrType) GetAxiwriteerror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatclrFieldAxiwriteerrorMask) != 0
}

// SetAxiwriteerror Indicates PXP encountered an AXI write error and processing has been terminated.
func (r *RegisterStatclrType) SetAxiwriteerror(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterStatclrFieldAxiwriteerrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterStatclrFieldAxiwriteerrorMask)
	}
}

const (
	RegisterStatclrFieldAxireaderrorShift = 2
	RegisterStatclrFieldAxireaderrorMask  = 0x4
)

// GetAxireaderror Indicates PXP encountered an AXI read error and processing has been terminated.
func (r *RegisterStatclrType) GetAxireaderror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatclrFieldAxireaderrorMask) != 0
}

// SetAxireaderror Indicates PXP encountered an AXI read error and processing has been terminated.
func (r *RegisterStatclrType) SetAxireaderror(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterStatclrFieldAxireaderrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterStatclrFieldAxireaderrorMask)
	}
}

const (
	RegisterStatclrFieldNextirqShift = 3
	RegisterStatclrFieldNextirqMask  = 0x8
)

// GetNextirq Indicates that a command issued with the "Next Command" functionality has been issued and that a new command may be initiated with a write to the PXP_NEXT register
func (r *RegisterStatclrType) GetNextirq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatclrFieldNextirqMask) != 0
}

// SetNextirq Indicates that a command issued with the "Next Command" functionality has been issued and that a new command may be initiated with a write to the PXP_NEXT register
func (r *RegisterStatclrType) SetNextirq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterStatclrFieldNextirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterStatclrFieldNextirqMask)
	}
}

const (
	RegisterStatclrFieldAxierroridShift = 4
	RegisterStatclrFieldAxierroridMask  = 0xf0
)

// GetAxierrorid Indicates the AXI ID of the failing bus operation.
func (r *RegisterStatclrType) GetAxierrorid() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatclrFieldAxierroridMask) >> RegisterStatclrFieldAxierroridShift)
}

const (
	RegisterStatclrFieldLutdmaloaddoneirqShift = 8
	RegisterStatclrFieldLutdmaloaddoneirqMask  = 0x100
)

// GetLutdmaloaddoneirq Indicates that the LUT DMA transfer has completed.
func (r *RegisterStatclrType) GetLutdmaloaddoneirq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatclrFieldLutdmaloaddoneirqMask) != 0
}

// SetLutdmaloaddoneirq Indicates that the LUT DMA transfer has completed.
func (r *RegisterStatclrType) SetLutdmaloaddoneirq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterStatclrFieldLutdmaloaddoneirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterStatclrFieldLutdmaloaddoneirqMask)
	}
}

const (
	RegisterStatclrFieldRsvd2Shift = 9
	RegisterStatclrFieldRsvd2Mask  = 0xfe00
)

// GetRsvd2 Reserved, always set to zero.
func (r *RegisterStatclrType) GetRsvd2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatclrFieldRsvd2Mask) >> RegisterStatclrFieldRsvd2Shift)
}

const (
	RegisterStatclrFieldBlockyShift = 16
	RegisterStatclrFieldBlockyMask  = 0xff0000
)

// GetBlocky Indicates the X coordinate of the block currently being rendered.
func (r *RegisterStatclrType) GetBlocky() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatclrFieldBlockyMask) >> RegisterStatclrFieldBlockyShift)
}

const (
	RegisterStatclrFieldBlockxShift = 24
	RegisterStatclrFieldBlockxMask  = 0xff000000
)

// GetBlockx Indicates the X coordinate of the block currently being rendered.
func (r *RegisterStatclrType) GetBlockx() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatclrFieldBlockxMask) >> RegisterStatclrFieldBlockxShift)
}

// RegisterStattogType Status Register
type RegisterStattogType uint32

func (r *RegisterStattogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStattogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStattogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStattogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStattogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStattogFieldIrqShift = 0
	RegisterStattogFieldIrqMask  = 0x1
)

// GetIrq Indicates current PXP interrupt status
func (r *RegisterStattogType) GetIrq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStattogFieldIrqMask) != 0
}

// SetIrq Indicates current PXP interrupt status
func (r *RegisterStattogType) SetIrq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterStattogFieldIrqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterStattogFieldIrqMask)
	}
}

const (
	RegisterStattogFieldAxiwriteerrorShift = 1
	RegisterStattogFieldAxiwriteerrorMask  = 0x2
)

// GetAxiwriteerror Indicates PXP encountered an AXI write error and processing has been terminated.
func (r *RegisterStattogType) GetAxiwriteerror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStattogFieldAxiwriteerrorMask) != 0
}

// SetAxiwriteerror Indicates PXP encountered an AXI write error and processing has been terminated.
func (r *RegisterStattogType) SetAxiwriteerror(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterStattogFieldAxiwriteerrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterStattogFieldAxiwriteerrorMask)
	}
}

const (
	RegisterStattogFieldAxireaderrorShift = 2
	RegisterStattogFieldAxireaderrorMask  = 0x4
)

// GetAxireaderror Indicates PXP encountered an AXI read error and processing has been terminated.
func (r *RegisterStattogType) GetAxireaderror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStattogFieldAxireaderrorMask) != 0
}

// SetAxireaderror Indicates PXP encountered an AXI read error and processing has been terminated.
func (r *RegisterStattogType) SetAxireaderror(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterStattogFieldAxireaderrorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterStattogFieldAxireaderrorMask)
	}
}

const (
	RegisterStattogFieldNextirqShift = 3
	RegisterStattogFieldNextirqMask  = 0x8
)

// GetNextirq Indicates that a command issued with the "Next Command" functionality has been issued and that a new command may be initiated with a write to the PXP_NEXT register
func (r *RegisterStattogType) GetNextirq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStattogFieldNextirqMask) != 0
}

// SetNextirq Indicates that a command issued with the "Next Command" functionality has been issued and that a new command may be initiated with a write to the PXP_NEXT register
func (r *RegisterStattogType) SetNextirq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterStattogFieldNextirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterStattogFieldNextirqMask)
	}
}

const (
	RegisterStattogFieldAxierroridShift = 4
	RegisterStattogFieldAxierroridMask  = 0xf0
)

// GetAxierrorid Indicates the AXI ID of the failing bus operation.
func (r *RegisterStattogType) GetAxierrorid() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStattogFieldAxierroridMask) >> RegisterStattogFieldAxierroridShift)
}

const (
	RegisterStattogFieldLutdmaloaddoneirqShift = 8
	RegisterStattogFieldLutdmaloaddoneirqMask  = 0x100
)

// GetLutdmaloaddoneirq Indicates that the LUT DMA transfer has completed.
func (r *RegisterStattogType) GetLutdmaloaddoneirq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStattogFieldLutdmaloaddoneirqMask) != 0
}

// SetLutdmaloaddoneirq Indicates that the LUT DMA transfer has completed.
func (r *RegisterStattogType) SetLutdmaloaddoneirq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterStattogFieldLutdmaloaddoneirqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterStattogFieldLutdmaloaddoneirqMask)
	}
}

const (
	RegisterStattogFieldRsvd2Shift = 9
	RegisterStattogFieldRsvd2Mask  = 0xfe00
)

// GetRsvd2 Reserved, always set to zero.
func (r *RegisterStattogType) GetRsvd2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStattogFieldRsvd2Mask) >> RegisterStattogFieldRsvd2Shift)
}

const (
	RegisterStattogFieldBlockyShift = 16
	RegisterStattogFieldBlockyMask  = 0xff0000
)

// GetBlocky Indicates the X coordinate of the block currently being rendered.
func (r *RegisterStattogType) GetBlocky() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStattogFieldBlockyMask) >> RegisterStattogFieldBlockyShift)
}

const (
	RegisterStattogFieldBlockxShift = 24
	RegisterStattogFieldBlockxMask  = 0xff000000
)

// GetBlockx Indicates the X coordinate of the block currently being rendered.
func (r *RegisterStattogType) GetBlockx() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStattogFieldBlockxMask) >> RegisterStattogFieldBlockxShift)
}

// RegisterOutctrlType Output Buffer Control Register
type RegisterOutctrlType uint32

func (r *RegisterOutctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterOutctrlFieldFormatEnumType uint8

const (
	// RegisterOutctrlFieldFormatEnumArgb8888 32-bit pixels
	RegisterOutctrlFieldFormatEnumArgb8888 RegisterOutctrlFieldFormatEnumType = 0x0

	// RegisterOutctrlFieldFormatEnumRgb888 32-bit pixels (unpacked 24-bit pixel in 32 bit DWORD.)
	RegisterOutctrlFieldFormatEnumRgb888 RegisterOutctrlFieldFormatEnumType = 0x4

	// RegisterOutctrlFieldFormatEnumRgb888p 24-bit pixels (packed 24-bit format)
	RegisterOutctrlFieldFormatEnumRgb888p RegisterOutctrlFieldFormatEnumType = 0x5

	// RegisterOutctrlFieldFormatEnumArgb1555 16-bit pixels
	RegisterOutctrlFieldFormatEnumArgb1555 RegisterOutctrlFieldFormatEnumType = 0x8

	// RegisterOutctrlFieldFormatEnumArgb4444 16-bit pixels
	RegisterOutctrlFieldFormatEnumArgb4444 RegisterOutctrlFieldFormatEnumType = 0x9

	// RegisterOutctrlFieldFormatEnumRgb555 16-bit pixels
	RegisterOutctrlFieldFormatEnumRgb555 RegisterOutctrlFieldFormatEnumType = 0xc

	// RegisterOutctrlFieldFormatEnumRgb444 16-bit pixels
	RegisterOutctrlFieldFormatEnumRgb444 RegisterOutctrlFieldFormatEnumType = 0xd

	// RegisterOutctrlFieldFormatEnumRgb565 16-bit pixels
	RegisterOutctrlFieldFormatEnumRgb565 RegisterOutctrlFieldFormatEnumType = 0xe

	// RegisterOutctrlFieldFormatEnumYuv1p444 32-bit pixels (1-plane XYUV unpacked)
	RegisterOutctrlFieldFormatEnumYuv1p444 RegisterOutctrlFieldFormatEnumType = 0x10

	// RegisterOutctrlFieldFormatEnumUyvy1p422 16-bit pixels (1-plane U0,Y0,V0,Y1 interleaved bytes)
	RegisterOutctrlFieldFormatEnumUyvy1p422 RegisterOutctrlFieldFormatEnumType = 0x12

	// RegisterOutctrlFieldFormatEnumVyuy1p422 16-bit pixels (1-plane V0,Y0,U0,Y1 interleaved bytes)
	RegisterOutctrlFieldFormatEnumVyuy1p422 RegisterOutctrlFieldFormatEnumType = 0x13

	// RegisterOutctrlFieldFormatEnumY8 8-bit monochrome pixels (1-plane Y luma output)
	RegisterOutctrlFieldFormatEnumY8 RegisterOutctrlFieldFormatEnumType = 0x14

	// RegisterOutctrlFieldFormatEnumY4 4-bit monochrome pixels (1-plane Y luma, 4 bit truncation)
	RegisterOutctrlFieldFormatEnumY4 RegisterOutctrlFieldFormatEnumType = 0x15

	// RegisterOutctrlFieldFormatEnumYuv2p422 16-bit pixels (2-plane UV interleaved bytes)
	RegisterOutctrlFieldFormatEnumYuv2p422 RegisterOutctrlFieldFormatEnumType = 0x18

	// RegisterOutctrlFieldFormatEnumYuv2p420 16-bit pixels (2-plane UV)
	RegisterOutctrlFieldFormatEnumYuv2p420 RegisterOutctrlFieldFormatEnumType = 0x19

	// RegisterOutctrlFieldFormatEnumYvu2p422 16-bit pixels (2-plane VU interleaved bytes)
	RegisterOutctrlFieldFormatEnumYvu2p422 RegisterOutctrlFieldFormatEnumType = 0x1a

	// RegisterOutctrlFieldFormatEnumYvu2p420 16-bit pixels (2-plane VU)
	RegisterOutctrlFieldFormatEnumYvu2p420 RegisterOutctrlFieldFormatEnumType = 0x1b

	RegisterOutctrlFieldFormatShift = 0
	RegisterOutctrlFieldFormatMask  = 0x1f
)

// GetFormat Output framebuffer format
func (r *RegisterOutctrlType) GetFormat() RegisterOutctrlFieldFormatEnumType {
	return RegisterOutctrlFieldFormatEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterOutctrlFieldFormatMask) >> RegisterOutctrlFieldFormatShift)
}

// SetFormat Output framebuffer format
func (r *RegisterOutctrlType) SetFormat(value RegisterOutctrlFieldFormatEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutctrlFieldFormatMask)|(uint32(value)<<RegisterOutctrlFieldFormatShift))
}

const (
	RegisterOutctrlFieldRsvd0Shift = 5
	RegisterOutctrlFieldRsvd0Mask  = 0xe0
)

// GetRsvd0 Reserved, always set to zero.
func (r *RegisterOutctrlType) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutctrlFieldRsvd0Mask) >> RegisterOutctrlFieldRsvd0Shift)
}

type RegisterOutctrlFieldInterlaced_outputEnumType uint8

const (
	// RegisterOutctrlFieldInterlacedoutputEnumProgressive All data written in progressive format to the OUTBUF Pointer.
	RegisterOutctrlFieldInterlacedoutputEnumProgressive RegisterOutctrlFieldInterlaced_outputEnumType = 0x0

	// RegisterOutctrlFieldInterlacedoutputEnumField0 Interlaced output: only data for field 0 is written to the OUTBUF Pointer.
	RegisterOutctrlFieldInterlacedoutputEnumField0 RegisterOutctrlFieldInterlaced_outputEnumType = 0x1

	// RegisterOutctrlFieldInterlacedoutputEnumField1 Interlaced output: only data for field 1 is written to the OUTBUF2 Pointer.
	RegisterOutctrlFieldInterlacedoutputEnumField1 RegisterOutctrlFieldInterlaced_outputEnumType = 0x2

	// RegisterOutctrlFieldInterlacedoutputEnumInterlaced Interlaced output: data for field 0 is written to OUTBUF and data for field 1 is written to OUTBUF2.
	RegisterOutctrlFieldInterlacedoutputEnumInterlaced RegisterOutctrlFieldInterlaced_outputEnumType = 0x3

	RegisterOutctrlFieldInterlacedoutputShift = 8
	RegisterOutctrlFieldInterlacedoutputMask  = 0x300
)

// GetInterlacedoutput Determines how the PXP writes it's output data
func (r *RegisterOutctrlType) GetInterlacedoutput() RegisterOutctrlFieldInterlaced_outputEnumType {
	return RegisterOutctrlFieldInterlaced_outputEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterOutctrlFieldInterlacedoutputMask) >> RegisterOutctrlFieldInterlacedoutputShift)
}

// SetInterlacedoutput Determines how the PXP writes it's output data
func (r *RegisterOutctrlType) SetInterlacedoutput(value RegisterOutctrlFieldInterlaced_outputEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutctrlFieldInterlacedoutputMask)|(uint32(value)<<RegisterOutctrlFieldInterlacedoutputShift))
}

const (
	RegisterOutctrlFieldRsvd1Shift = 10
	RegisterOutctrlFieldRsvd1Mask  = 0x7ffc00
)

// GetRsvd1 Reserved, always set to zero.
func (r *RegisterOutctrlType) GetRsvd1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOutctrlFieldRsvd1Mask) >> RegisterOutctrlFieldRsvd1Shift)
}

const (
	RegisterOutctrlFieldAlphaoutputShift = 23
	RegisterOutctrlFieldAlphaoutputMask  = 0x800000
)

// GetAlphaoutput Indicates that alpha component in output buffer pixels should be overwritten by PXP_OUT_CTRL[ALPHA]
func (r *RegisterOutctrlType) GetAlphaoutput() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutctrlFieldAlphaoutputMask) != 0
}

// SetAlphaoutput Indicates that alpha component in output buffer pixels should be overwritten by PXP_OUT_CTRL[ALPHA]
func (r *RegisterOutctrlType) SetAlphaoutput(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutctrlFieldAlphaoutputMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutctrlFieldAlphaoutputMask)
	}
}

const (
	RegisterOutctrlFieldAlphaShift = 24
	RegisterOutctrlFieldAlphaMask  = 0xff000000
)

// GetAlpha When generating an output buffer with an alpha component, the value in this field will be used when enabled to override the alpha passed through the pixel data pipeline
func (r *RegisterOutctrlType) GetAlpha() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutctrlFieldAlphaMask) >> RegisterOutctrlFieldAlphaShift)
}

// SetAlpha When generating an output buffer with an alpha component, the value in this field will be used when enabled to override the alpha passed through the pixel data pipeline
func (r *RegisterOutctrlType) SetAlpha(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutctrlFieldAlphaMask)|(uint32(value)<<RegisterOutctrlFieldAlphaShift))
}

// RegisterOutctrlsetType Output Buffer Control Register
type RegisterOutctrlsetType uint32

func (r *RegisterOutctrlsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutctrlsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutctrlsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutctrlsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutctrlsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterOutctrlsetFieldFormatEnumType uint8

const (
	// RegisterOutctrlsetFieldFormatEnumArgb8888 32-bit pixels
	RegisterOutctrlsetFieldFormatEnumArgb8888 RegisterOutctrlsetFieldFormatEnumType = 0x0

	// RegisterOutctrlsetFieldFormatEnumRgb888 32-bit pixels (unpacked 24-bit pixel in 32 bit DWORD.)
	RegisterOutctrlsetFieldFormatEnumRgb888 RegisterOutctrlsetFieldFormatEnumType = 0x4

	// RegisterOutctrlsetFieldFormatEnumRgb888p 24-bit pixels (packed 24-bit format)
	RegisterOutctrlsetFieldFormatEnumRgb888p RegisterOutctrlsetFieldFormatEnumType = 0x5

	// RegisterOutctrlsetFieldFormatEnumArgb1555 16-bit pixels
	RegisterOutctrlsetFieldFormatEnumArgb1555 RegisterOutctrlsetFieldFormatEnumType = 0x8

	// RegisterOutctrlsetFieldFormatEnumArgb4444 16-bit pixels
	RegisterOutctrlsetFieldFormatEnumArgb4444 RegisterOutctrlsetFieldFormatEnumType = 0x9

	// RegisterOutctrlsetFieldFormatEnumRgb555 16-bit pixels
	RegisterOutctrlsetFieldFormatEnumRgb555 RegisterOutctrlsetFieldFormatEnumType = 0xc

	// RegisterOutctrlsetFieldFormatEnumRgb444 16-bit pixels
	RegisterOutctrlsetFieldFormatEnumRgb444 RegisterOutctrlsetFieldFormatEnumType = 0xd

	// RegisterOutctrlsetFieldFormatEnumRgb565 16-bit pixels
	RegisterOutctrlsetFieldFormatEnumRgb565 RegisterOutctrlsetFieldFormatEnumType = 0xe

	// RegisterOutctrlsetFieldFormatEnumYuv1p444 32-bit pixels (1-plane XYUV unpacked)
	RegisterOutctrlsetFieldFormatEnumYuv1p444 RegisterOutctrlsetFieldFormatEnumType = 0x10

	// RegisterOutctrlsetFieldFormatEnumUyvy1p422 16-bit pixels (1-plane U0,Y0,V0,Y1 interleaved bytes)
	RegisterOutctrlsetFieldFormatEnumUyvy1p422 RegisterOutctrlsetFieldFormatEnumType = 0x12

	// RegisterOutctrlsetFieldFormatEnumVyuy1p422 16-bit pixels (1-plane V0,Y0,U0,Y1 interleaved bytes)
	RegisterOutctrlsetFieldFormatEnumVyuy1p422 RegisterOutctrlsetFieldFormatEnumType = 0x13

	// RegisterOutctrlsetFieldFormatEnumY8 8-bit monochrome pixels (1-plane Y luma output)
	RegisterOutctrlsetFieldFormatEnumY8 RegisterOutctrlsetFieldFormatEnumType = 0x14

	// RegisterOutctrlsetFieldFormatEnumY4 4-bit monochrome pixels (1-plane Y luma, 4 bit truncation)
	RegisterOutctrlsetFieldFormatEnumY4 RegisterOutctrlsetFieldFormatEnumType = 0x15

	// RegisterOutctrlsetFieldFormatEnumYuv2p422 16-bit pixels (2-plane UV interleaved bytes)
	RegisterOutctrlsetFieldFormatEnumYuv2p422 RegisterOutctrlsetFieldFormatEnumType = 0x18

	// RegisterOutctrlsetFieldFormatEnumYuv2p420 16-bit pixels (2-plane UV)
	RegisterOutctrlsetFieldFormatEnumYuv2p420 RegisterOutctrlsetFieldFormatEnumType = 0x19

	// RegisterOutctrlsetFieldFormatEnumYvu2p422 16-bit pixels (2-plane VU interleaved bytes)
	RegisterOutctrlsetFieldFormatEnumYvu2p422 RegisterOutctrlsetFieldFormatEnumType = 0x1a

	// RegisterOutctrlsetFieldFormatEnumYvu2p420 16-bit pixels (2-plane VU)
	RegisterOutctrlsetFieldFormatEnumYvu2p420 RegisterOutctrlsetFieldFormatEnumType = 0x1b

	RegisterOutctrlsetFieldFormatShift = 0
	RegisterOutctrlsetFieldFormatMask  = 0x1f
)

// GetFormat Output framebuffer format
func (r *RegisterOutctrlsetType) GetFormat() RegisterOutctrlsetFieldFormatEnumType {
	return RegisterOutctrlsetFieldFormatEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterOutctrlsetFieldFormatMask) >> RegisterOutctrlsetFieldFormatShift)
}

// SetFormat Output framebuffer format
func (r *RegisterOutctrlsetType) SetFormat(value RegisterOutctrlsetFieldFormatEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutctrlsetFieldFormatMask)|(uint32(value)<<RegisterOutctrlsetFieldFormatShift))
}

const (
	RegisterOutctrlsetFieldRsvd0Shift = 5
	RegisterOutctrlsetFieldRsvd0Mask  = 0xe0
)

// GetRsvd0 Reserved, always set to zero.
func (r *RegisterOutctrlsetType) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutctrlsetFieldRsvd0Mask) >> RegisterOutctrlsetFieldRsvd0Shift)
}

type RegisterOutctrlsetFieldInterlaced_outputEnumType uint8

const (
	// RegisterOutctrlsetFieldInterlacedoutputEnumProgressive All data written in progressive format to the OUTBUF Pointer.
	RegisterOutctrlsetFieldInterlacedoutputEnumProgressive RegisterOutctrlsetFieldInterlaced_outputEnumType = 0x0

	// RegisterOutctrlsetFieldInterlacedoutputEnumField0 Interlaced output: only data for field 0 is written to the OUTBUF Pointer.
	RegisterOutctrlsetFieldInterlacedoutputEnumField0 RegisterOutctrlsetFieldInterlaced_outputEnumType = 0x1

	// RegisterOutctrlsetFieldInterlacedoutputEnumField1 Interlaced output: only data for field 1 is written to the OUTBUF2 Pointer.
	RegisterOutctrlsetFieldInterlacedoutputEnumField1 RegisterOutctrlsetFieldInterlaced_outputEnumType = 0x2

	// RegisterOutctrlsetFieldInterlacedoutputEnumInterlaced Interlaced output: data for field 0 is written to OUTBUF and data for field 1 is written to OUTBUF2.
	RegisterOutctrlsetFieldInterlacedoutputEnumInterlaced RegisterOutctrlsetFieldInterlaced_outputEnumType = 0x3

	RegisterOutctrlsetFieldInterlacedoutputShift = 8
	RegisterOutctrlsetFieldInterlacedoutputMask  = 0x300
)

// GetInterlacedoutput Determines how the PXP writes it's output data
func (r *RegisterOutctrlsetType) GetInterlacedoutput() RegisterOutctrlsetFieldInterlaced_outputEnumType {
	return RegisterOutctrlsetFieldInterlaced_outputEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterOutctrlsetFieldInterlacedoutputMask) >> RegisterOutctrlsetFieldInterlacedoutputShift)
}

// SetInterlacedoutput Determines how the PXP writes it's output data
func (r *RegisterOutctrlsetType) SetInterlacedoutput(value RegisterOutctrlsetFieldInterlaced_outputEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutctrlsetFieldInterlacedoutputMask)|(uint32(value)<<RegisterOutctrlsetFieldInterlacedoutputShift))
}

const (
	RegisterOutctrlsetFieldRsvd1Shift = 10
	RegisterOutctrlsetFieldRsvd1Mask  = 0x7ffc00
)

// GetRsvd1 Reserved, always set to zero.
func (r *RegisterOutctrlsetType) GetRsvd1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOutctrlsetFieldRsvd1Mask) >> RegisterOutctrlsetFieldRsvd1Shift)
}

const (
	RegisterOutctrlsetFieldAlphaoutputShift = 23
	RegisterOutctrlsetFieldAlphaoutputMask  = 0x800000
)

// GetAlphaoutput Indicates that alpha component in output buffer pixels should be overwritten by PXP_OUT_CTRL[ALPHA]
func (r *RegisterOutctrlsetType) GetAlphaoutput() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutctrlsetFieldAlphaoutputMask) != 0
}

// SetAlphaoutput Indicates that alpha component in output buffer pixels should be overwritten by PXP_OUT_CTRL[ALPHA]
func (r *RegisterOutctrlsetType) SetAlphaoutput(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutctrlsetFieldAlphaoutputMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutctrlsetFieldAlphaoutputMask)
	}
}

const (
	RegisterOutctrlsetFieldAlphaShift = 24
	RegisterOutctrlsetFieldAlphaMask  = 0xff000000
)

// GetAlpha When generating an output buffer with an alpha component, the value in this field will be used when enabled to override the alpha passed through the pixel data pipeline
func (r *RegisterOutctrlsetType) GetAlpha() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutctrlsetFieldAlphaMask) >> RegisterOutctrlsetFieldAlphaShift)
}

// SetAlpha When generating an output buffer with an alpha component, the value in this field will be used when enabled to override the alpha passed through the pixel data pipeline
func (r *RegisterOutctrlsetType) SetAlpha(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutctrlsetFieldAlphaMask)|(uint32(value)<<RegisterOutctrlsetFieldAlphaShift))
}

// RegisterOutctrlclrType Output Buffer Control Register
type RegisterOutctrlclrType uint32

func (r *RegisterOutctrlclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutctrlclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutctrlclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutctrlclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutctrlclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterOutctrlclrFieldFormatEnumType uint8

const (
	// RegisterOutctrlclrFieldFormatEnumArgb8888 32-bit pixels
	RegisterOutctrlclrFieldFormatEnumArgb8888 RegisterOutctrlclrFieldFormatEnumType = 0x0

	// RegisterOutctrlclrFieldFormatEnumRgb888 32-bit pixels (unpacked 24-bit pixel in 32 bit DWORD.)
	RegisterOutctrlclrFieldFormatEnumRgb888 RegisterOutctrlclrFieldFormatEnumType = 0x4

	// RegisterOutctrlclrFieldFormatEnumRgb888p 24-bit pixels (packed 24-bit format)
	RegisterOutctrlclrFieldFormatEnumRgb888p RegisterOutctrlclrFieldFormatEnumType = 0x5

	// RegisterOutctrlclrFieldFormatEnumArgb1555 16-bit pixels
	RegisterOutctrlclrFieldFormatEnumArgb1555 RegisterOutctrlclrFieldFormatEnumType = 0x8

	// RegisterOutctrlclrFieldFormatEnumArgb4444 16-bit pixels
	RegisterOutctrlclrFieldFormatEnumArgb4444 RegisterOutctrlclrFieldFormatEnumType = 0x9

	// RegisterOutctrlclrFieldFormatEnumRgb555 16-bit pixels
	RegisterOutctrlclrFieldFormatEnumRgb555 RegisterOutctrlclrFieldFormatEnumType = 0xc

	// RegisterOutctrlclrFieldFormatEnumRgb444 16-bit pixels
	RegisterOutctrlclrFieldFormatEnumRgb444 RegisterOutctrlclrFieldFormatEnumType = 0xd

	// RegisterOutctrlclrFieldFormatEnumRgb565 16-bit pixels
	RegisterOutctrlclrFieldFormatEnumRgb565 RegisterOutctrlclrFieldFormatEnumType = 0xe

	// RegisterOutctrlclrFieldFormatEnumYuv1p444 32-bit pixels (1-plane XYUV unpacked)
	RegisterOutctrlclrFieldFormatEnumYuv1p444 RegisterOutctrlclrFieldFormatEnumType = 0x10

	// RegisterOutctrlclrFieldFormatEnumUyvy1p422 16-bit pixels (1-plane U0,Y0,V0,Y1 interleaved bytes)
	RegisterOutctrlclrFieldFormatEnumUyvy1p422 RegisterOutctrlclrFieldFormatEnumType = 0x12

	// RegisterOutctrlclrFieldFormatEnumVyuy1p422 16-bit pixels (1-plane V0,Y0,U0,Y1 interleaved bytes)
	RegisterOutctrlclrFieldFormatEnumVyuy1p422 RegisterOutctrlclrFieldFormatEnumType = 0x13

	// RegisterOutctrlclrFieldFormatEnumY8 8-bit monochrome pixels (1-plane Y luma output)
	RegisterOutctrlclrFieldFormatEnumY8 RegisterOutctrlclrFieldFormatEnumType = 0x14

	// RegisterOutctrlclrFieldFormatEnumY4 4-bit monochrome pixels (1-plane Y luma, 4 bit truncation)
	RegisterOutctrlclrFieldFormatEnumY4 RegisterOutctrlclrFieldFormatEnumType = 0x15

	// RegisterOutctrlclrFieldFormatEnumYuv2p422 16-bit pixels (2-plane UV interleaved bytes)
	RegisterOutctrlclrFieldFormatEnumYuv2p422 RegisterOutctrlclrFieldFormatEnumType = 0x18

	// RegisterOutctrlclrFieldFormatEnumYuv2p420 16-bit pixels (2-plane UV)
	RegisterOutctrlclrFieldFormatEnumYuv2p420 RegisterOutctrlclrFieldFormatEnumType = 0x19

	// RegisterOutctrlclrFieldFormatEnumYvu2p422 16-bit pixels (2-plane VU interleaved bytes)
	RegisterOutctrlclrFieldFormatEnumYvu2p422 RegisterOutctrlclrFieldFormatEnumType = 0x1a

	// RegisterOutctrlclrFieldFormatEnumYvu2p420 16-bit pixels (2-plane VU)
	RegisterOutctrlclrFieldFormatEnumYvu2p420 RegisterOutctrlclrFieldFormatEnumType = 0x1b

	RegisterOutctrlclrFieldFormatShift = 0
	RegisterOutctrlclrFieldFormatMask  = 0x1f
)

// GetFormat Output framebuffer format
func (r *RegisterOutctrlclrType) GetFormat() RegisterOutctrlclrFieldFormatEnumType {
	return RegisterOutctrlclrFieldFormatEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterOutctrlclrFieldFormatMask) >> RegisterOutctrlclrFieldFormatShift)
}

// SetFormat Output framebuffer format
func (r *RegisterOutctrlclrType) SetFormat(value RegisterOutctrlclrFieldFormatEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutctrlclrFieldFormatMask)|(uint32(value)<<RegisterOutctrlclrFieldFormatShift))
}

const (
	RegisterOutctrlclrFieldRsvd0Shift = 5
	RegisterOutctrlclrFieldRsvd0Mask  = 0xe0
)

// GetRsvd0 Reserved, always set to zero.
func (r *RegisterOutctrlclrType) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutctrlclrFieldRsvd0Mask) >> RegisterOutctrlclrFieldRsvd0Shift)
}

type RegisterOutctrlclrFieldInterlaced_outputEnumType uint8

const (
	// RegisterOutctrlclrFieldInterlacedoutputEnumProgressive All data written in progressive format to the OUTBUF Pointer.
	RegisterOutctrlclrFieldInterlacedoutputEnumProgressive RegisterOutctrlclrFieldInterlaced_outputEnumType = 0x0

	// RegisterOutctrlclrFieldInterlacedoutputEnumField0 Interlaced output: only data for field 0 is written to the OUTBUF Pointer.
	RegisterOutctrlclrFieldInterlacedoutputEnumField0 RegisterOutctrlclrFieldInterlaced_outputEnumType = 0x1

	// RegisterOutctrlclrFieldInterlacedoutputEnumField1 Interlaced output: only data for field 1 is written to the OUTBUF2 Pointer.
	RegisterOutctrlclrFieldInterlacedoutputEnumField1 RegisterOutctrlclrFieldInterlaced_outputEnumType = 0x2

	// RegisterOutctrlclrFieldInterlacedoutputEnumInterlaced Interlaced output: data for field 0 is written to OUTBUF and data for field 1 is written to OUTBUF2.
	RegisterOutctrlclrFieldInterlacedoutputEnumInterlaced RegisterOutctrlclrFieldInterlaced_outputEnumType = 0x3

	RegisterOutctrlclrFieldInterlacedoutputShift = 8
	RegisterOutctrlclrFieldInterlacedoutputMask  = 0x300
)

// GetInterlacedoutput Determines how the PXP writes it's output data
func (r *RegisterOutctrlclrType) GetInterlacedoutput() RegisterOutctrlclrFieldInterlaced_outputEnumType {
	return RegisterOutctrlclrFieldInterlaced_outputEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterOutctrlclrFieldInterlacedoutputMask) >> RegisterOutctrlclrFieldInterlacedoutputShift)
}

// SetInterlacedoutput Determines how the PXP writes it's output data
func (r *RegisterOutctrlclrType) SetInterlacedoutput(value RegisterOutctrlclrFieldInterlaced_outputEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutctrlclrFieldInterlacedoutputMask)|(uint32(value)<<RegisterOutctrlclrFieldInterlacedoutputShift))
}

const (
	RegisterOutctrlclrFieldRsvd1Shift = 10
	RegisterOutctrlclrFieldRsvd1Mask  = 0x7ffc00
)

// GetRsvd1 Reserved, always set to zero.
func (r *RegisterOutctrlclrType) GetRsvd1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOutctrlclrFieldRsvd1Mask) >> RegisterOutctrlclrFieldRsvd1Shift)
}

const (
	RegisterOutctrlclrFieldAlphaoutputShift = 23
	RegisterOutctrlclrFieldAlphaoutputMask  = 0x800000
)

// GetAlphaoutput Indicates that alpha component in output buffer pixels should be overwritten by PXP_OUT_CTRL[ALPHA]
func (r *RegisterOutctrlclrType) GetAlphaoutput() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutctrlclrFieldAlphaoutputMask) != 0
}

// SetAlphaoutput Indicates that alpha component in output buffer pixels should be overwritten by PXP_OUT_CTRL[ALPHA]
func (r *RegisterOutctrlclrType) SetAlphaoutput(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutctrlclrFieldAlphaoutputMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutctrlclrFieldAlphaoutputMask)
	}
}

const (
	RegisterOutctrlclrFieldAlphaShift = 24
	RegisterOutctrlclrFieldAlphaMask  = 0xff000000
)

// GetAlpha When generating an output buffer with an alpha component, the value in this field will be used when enabled to override the alpha passed through the pixel data pipeline
func (r *RegisterOutctrlclrType) GetAlpha() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutctrlclrFieldAlphaMask) >> RegisterOutctrlclrFieldAlphaShift)
}

// SetAlpha When generating an output buffer with an alpha component, the value in this field will be used when enabled to override the alpha passed through the pixel data pipeline
func (r *RegisterOutctrlclrType) SetAlpha(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutctrlclrFieldAlphaMask)|(uint32(value)<<RegisterOutctrlclrFieldAlphaShift))
}

// RegisterOutctrltogType Output Buffer Control Register
type RegisterOutctrltogType uint32

func (r *RegisterOutctrltogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutctrltogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutctrltogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutctrltogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutctrltogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterOutctrltogFieldFormatEnumType uint8

const (
	// RegisterOutctrltogFieldFormatEnumArgb8888 32-bit pixels
	RegisterOutctrltogFieldFormatEnumArgb8888 RegisterOutctrltogFieldFormatEnumType = 0x0

	// RegisterOutctrltogFieldFormatEnumRgb888 32-bit pixels (unpacked 24-bit pixel in 32 bit DWORD.)
	RegisterOutctrltogFieldFormatEnumRgb888 RegisterOutctrltogFieldFormatEnumType = 0x4

	// RegisterOutctrltogFieldFormatEnumRgb888p 24-bit pixels (packed 24-bit format)
	RegisterOutctrltogFieldFormatEnumRgb888p RegisterOutctrltogFieldFormatEnumType = 0x5

	// RegisterOutctrltogFieldFormatEnumArgb1555 16-bit pixels
	RegisterOutctrltogFieldFormatEnumArgb1555 RegisterOutctrltogFieldFormatEnumType = 0x8

	// RegisterOutctrltogFieldFormatEnumArgb4444 16-bit pixels
	RegisterOutctrltogFieldFormatEnumArgb4444 RegisterOutctrltogFieldFormatEnumType = 0x9

	// RegisterOutctrltogFieldFormatEnumRgb555 16-bit pixels
	RegisterOutctrltogFieldFormatEnumRgb555 RegisterOutctrltogFieldFormatEnumType = 0xc

	// RegisterOutctrltogFieldFormatEnumRgb444 16-bit pixels
	RegisterOutctrltogFieldFormatEnumRgb444 RegisterOutctrltogFieldFormatEnumType = 0xd

	// RegisterOutctrltogFieldFormatEnumRgb565 16-bit pixels
	RegisterOutctrltogFieldFormatEnumRgb565 RegisterOutctrltogFieldFormatEnumType = 0xe

	// RegisterOutctrltogFieldFormatEnumYuv1p444 32-bit pixels (1-plane XYUV unpacked)
	RegisterOutctrltogFieldFormatEnumYuv1p444 RegisterOutctrltogFieldFormatEnumType = 0x10

	// RegisterOutctrltogFieldFormatEnumUyvy1p422 16-bit pixels (1-plane U0,Y0,V0,Y1 interleaved bytes)
	RegisterOutctrltogFieldFormatEnumUyvy1p422 RegisterOutctrltogFieldFormatEnumType = 0x12

	// RegisterOutctrltogFieldFormatEnumVyuy1p422 16-bit pixels (1-plane V0,Y0,U0,Y1 interleaved bytes)
	RegisterOutctrltogFieldFormatEnumVyuy1p422 RegisterOutctrltogFieldFormatEnumType = 0x13

	// RegisterOutctrltogFieldFormatEnumY8 8-bit monochrome pixels (1-plane Y luma output)
	RegisterOutctrltogFieldFormatEnumY8 RegisterOutctrltogFieldFormatEnumType = 0x14

	// RegisterOutctrltogFieldFormatEnumY4 4-bit monochrome pixels (1-plane Y luma, 4 bit truncation)
	RegisterOutctrltogFieldFormatEnumY4 RegisterOutctrltogFieldFormatEnumType = 0x15

	// RegisterOutctrltogFieldFormatEnumYuv2p422 16-bit pixels (2-plane UV interleaved bytes)
	RegisterOutctrltogFieldFormatEnumYuv2p422 RegisterOutctrltogFieldFormatEnumType = 0x18

	// RegisterOutctrltogFieldFormatEnumYuv2p420 16-bit pixels (2-plane UV)
	RegisterOutctrltogFieldFormatEnumYuv2p420 RegisterOutctrltogFieldFormatEnumType = 0x19

	// RegisterOutctrltogFieldFormatEnumYvu2p422 16-bit pixels (2-plane VU interleaved bytes)
	RegisterOutctrltogFieldFormatEnumYvu2p422 RegisterOutctrltogFieldFormatEnumType = 0x1a

	// RegisterOutctrltogFieldFormatEnumYvu2p420 16-bit pixels (2-plane VU)
	RegisterOutctrltogFieldFormatEnumYvu2p420 RegisterOutctrltogFieldFormatEnumType = 0x1b

	RegisterOutctrltogFieldFormatShift = 0
	RegisterOutctrltogFieldFormatMask  = 0x1f
)

// GetFormat Output framebuffer format
func (r *RegisterOutctrltogType) GetFormat() RegisterOutctrltogFieldFormatEnumType {
	return RegisterOutctrltogFieldFormatEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterOutctrltogFieldFormatMask) >> RegisterOutctrltogFieldFormatShift)
}

// SetFormat Output framebuffer format
func (r *RegisterOutctrltogType) SetFormat(value RegisterOutctrltogFieldFormatEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutctrltogFieldFormatMask)|(uint32(value)<<RegisterOutctrltogFieldFormatShift))
}

const (
	RegisterOutctrltogFieldRsvd0Shift = 5
	RegisterOutctrltogFieldRsvd0Mask  = 0xe0
)

// GetRsvd0 Reserved, always set to zero.
func (r *RegisterOutctrltogType) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutctrltogFieldRsvd0Mask) >> RegisterOutctrltogFieldRsvd0Shift)
}

type RegisterOutctrltogFieldInterlaced_outputEnumType uint8

const (
	// RegisterOutctrltogFieldInterlacedoutputEnumProgressive All data written in progressive format to the OUTBUF Pointer.
	RegisterOutctrltogFieldInterlacedoutputEnumProgressive RegisterOutctrltogFieldInterlaced_outputEnumType = 0x0

	// RegisterOutctrltogFieldInterlacedoutputEnumField0 Interlaced output: only data for field 0 is written to the OUTBUF Pointer.
	RegisterOutctrltogFieldInterlacedoutputEnumField0 RegisterOutctrltogFieldInterlaced_outputEnumType = 0x1

	// RegisterOutctrltogFieldInterlacedoutputEnumField1 Interlaced output: only data for field 1 is written to the OUTBUF2 Pointer.
	RegisterOutctrltogFieldInterlacedoutputEnumField1 RegisterOutctrltogFieldInterlaced_outputEnumType = 0x2

	// RegisterOutctrltogFieldInterlacedoutputEnumInterlaced Interlaced output: data for field 0 is written to OUTBUF and data for field 1 is written to OUTBUF2.
	RegisterOutctrltogFieldInterlacedoutputEnumInterlaced RegisterOutctrltogFieldInterlaced_outputEnumType = 0x3

	RegisterOutctrltogFieldInterlacedoutputShift = 8
	RegisterOutctrltogFieldInterlacedoutputMask  = 0x300
)

// GetInterlacedoutput Determines how the PXP writes it's output data
func (r *RegisterOutctrltogType) GetInterlacedoutput() RegisterOutctrltogFieldInterlaced_outputEnumType {
	return RegisterOutctrltogFieldInterlaced_outputEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterOutctrltogFieldInterlacedoutputMask) >> RegisterOutctrltogFieldInterlacedoutputShift)
}

// SetInterlacedoutput Determines how the PXP writes it's output data
func (r *RegisterOutctrltogType) SetInterlacedoutput(value RegisterOutctrltogFieldInterlaced_outputEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutctrltogFieldInterlacedoutputMask)|(uint32(value)<<RegisterOutctrltogFieldInterlacedoutputShift))
}

const (
	RegisterOutctrltogFieldRsvd1Shift = 10
	RegisterOutctrltogFieldRsvd1Mask  = 0x7ffc00
)

// GetRsvd1 Reserved, always set to zero.
func (r *RegisterOutctrltogType) GetRsvd1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOutctrltogFieldRsvd1Mask) >> RegisterOutctrltogFieldRsvd1Shift)
}

const (
	RegisterOutctrltogFieldAlphaoutputShift = 23
	RegisterOutctrltogFieldAlphaoutputMask  = 0x800000
)

// GetAlphaoutput Indicates that alpha component in output buffer pixels should be overwritten by PXP_OUT_CTRL[ALPHA]
func (r *RegisterOutctrltogType) GetAlphaoutput() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutctrltogFieldAlphaoutputMask) != 0
}

// SetAlphaoutput Indicates that alpha component in output buffer pixels should be overwritten by PXP_OUT_CTRL[ALPHA]
func (r *RegisterOutctrltogType) SetAlphaoutput(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutctrltogFieldAlphaoutputMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutctrltogFieldAlphaoutputMask)
	}
}

const (
	RegisterOutctrltogFieldAlphaShift = 24
	RegisterOutctrltogFieldAlphaMask  = 0xff000000
)

// GetAlpha When generating an output buffer with an alpha component, the value in this field will be used when enabled to override the alpha passed through the pixel data pipeline
func (r *RegisterOutctrltogType) GetAlpha() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutctrltogFieldAlphaMask) >> RegisterOutctrltogFieldAlphaShift)
}

// SetAlpha When generating an output buffer with an alpha component, the value in this field will be used when enabled to override the alpha passed through the pixel data pipeline
func (r *RegisterOutctrltogType) SetAlpha(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutctrltogFieldAlphaMask)|(uint32(value)<<RegisterOutctrltogFieldAlphaShift))
}

// RegisterOutbufType Output Frame Buffer Pointer
type RegisterOutbufType uint32

func (r *RegisterOutbufType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutbufType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutbufType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutbufType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutbufType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutbufFieldAddrShift = 0
	RegisterOutbufFieldAddrMask  = 0xffffffff
)

// GetAddr Current address pointer for the output frame buffer
func (r *RegisterOutbufType) GetAddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutbufFieldAddrMask) >> RegisterOutbufFieldAddrShift)
}

// SetAddr Current address pointer for the output frame buffer
func (r *RegisterOutbufType) SetAddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutbufFieldAddrMask)|(uint32(value)<<RegisterOutbufFieldAddrShift))
}

// RegisterOutbuf2Type Output Frame Buffer Pointer #2
type RegisterOutbuf2Type uint32

func (r *RegisterOutbuf2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutbuf2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutbuf2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutbuf2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutbuf2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutbuf2FieldAddrShift = 0
	RegisterOutbuf2FieldAddrMask  = 0xffffffff
)

// GetAddr Current address pointer for the output frame buffer
func (r *RegisterOutbuf2Type) GetAddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutbuf2FieldAddrMask) >> RegisterOutbuf2FieldAddrShift)
}

// SetAddr Current address pointer for the output frame buffer
func (r *RegisterOutbuf2Type) SetAddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutbuf2FieldAddrMask)|(uint32(value)<<RegisterOutbuf2FieldAddrShift))
}

// RegisterOutpitchType Output Buffer Pitch
type RegisterOutpitchType uint32

func (r *RegisterOutpitchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutpitchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutpitchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutpitchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutpitchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutpitchFieldPitchShift = 0
	RegisterOutpitchFieldPitchMask  = 0xffff
)

// GetPitch Indicates the number of bytes in memory between two vertically adjacent pixels.
func (r *RegisterOutpitchType) GetPitch() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOutpitchFieldPitchMask) >> RegisterOutpitchFieldPitchShift)
}

// SetPitch Indicates the number of bytes in memory between two vertically adjacent pixels.
func (r *RegisterOutpitchType) SetPitch(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutpitchFieldPitchMask)|(uint32(value)<<RegisterOutpitchFieldPitchShift))
}

const (
	RegisterOutpitchFieldRsvdShift = 16
	RegisterOutpitchFieldRsvdMask  = 0xffff0000
)

// GetRsvd Reserved, always set to zero.
func (r *RegisterOutpitchType) GetRsvd() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOutpitchFieldRsvdMask) >> RegisterOutpitchFieldRsvdShift)
}

// RegisterOutlrcType Output Surface Lower Right Coordinate
type RegisterOutlrcType uint32

func (r *RegisterOutlrcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutlrcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutlrcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutlrcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutlrcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutlrcFieldYShift = 0
	RegisterOutlrcFieldYMask  = 0x3fff
)

// GetY Indicates the number of vertical PIXELS in the output surface (non-rotated)
func (r *RegisterOutlrcType) GetY() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOutlrcFieldYMask) >> RegisterOutlrcFieldYShift)
}

// SetY Indicates the number of vertical PIXELS in the output surface (non-rotated)
func (r *RegisterOutlrcType) SetY(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutlrcFieldYMask)|(uint32(value)<<RegisterOutlrcFieldYShift))
}

const (
	RegisterOutlrcFieldRsvd0Shift = 14
	RegisterOutlrcFieldRsvd0Mask  = 0xc000
)

// GetRsvd0 Reserved, always set to zero.
func (r *RegisterOutlrcType) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutlrcFieldRsvd0Mask) >> RegisterOutlrcFieldRsvd0Shift)
}

const (
	RegisterOutlrcFieldXShift = 16
	RegisterOutlrcFieldXMask  = 0x3fff0000
)

// GetX Indicates number of horizontal PIXELS in the output surface (non-rotated)
func (r *RegisterOutlrcType) GetX() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOutlrcFieldXMask) >> RegisterOutlrcFieldXShift)
}

// SetX Indicates number of horizontal PIXELS in the output surface (non-rotated)
func (r *RegisterOutlrcType) SetX(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutlrcFieldXMask)|(uint32(value)<<RegisterOutlrcFieldXShift))
}

const (
	RegisterOutlrcFieldRsvd1Shift = 30
	RegisterOutlrcFieldRsvd1Mask  = 0xc0000000
)

// GetRsvd1 Reserved, always set to zero.
func (r *RegisterOutlrcType) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutlrcFieldRsvd1Mask) >> RegisterOutlrcFieldRsvd1Shift)
}

// RegisterOutpsulcType Processed Surface Upper Left Coordinate
type RegisterOutpsulcType uint32

func (r *RegisterOutpsulcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutpsulcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutpsulcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutpsulcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutpsulcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutpsulcFieldYShift = 0
	RegisterOutpsulcFieldYMask  = 0x3fff
)

// GetY This field indicates the upper left Y-coordinate (in pixels) of the processed surface in the output buffer
func (r *RegisterOutpsulcType) GetY() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOutpsulcFieldYMask) >> RegisterOutpsulcFieldYShift)
}

// SetY This field indicates the upper left Y-coordinate (in pixels) of the processed surface in the output buffer
func (r *RegisterOutpsulcType) SetY(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutpsulcFieldYMask)|(uint32(value)<<RegisterOutpsulcFieldYShift))
}

const (
	RegisterOutpsulcFieldRsvd0Shift = 14
	RegisterOutpsulcFieldRsvd0Mask  = 0xc000
)

// GetRsvd0 Reserved, always set to zero.
func (r *RegisterOutpsulcType) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutpsulcFieldRsvd0Mask) >> RegisterOutpsulcFieldRsvd0Shift)
}

const (
	RegisterOutpsulcFieldXShift = 16
	RegisterOutpsulcFieldXMask  = 0x3fff0000
)

// GetX This field indicates the upper left X-coordinate (in pixels) of the processed surface (PS) in the output buffer
func (r *RegisterOutpsulcType) GetX() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOutpsulcFieldXMask) >> RegisterOutpsulcFieldXShift)
}

// SetX This field indicates the upper left X-coordinate (in pixels) of the processed surface (PS) in the output buffer
func (r *RegisterOutpsulcType) SetX(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutpsulcFieldXMask)|(uint32(value)<<RegisterOutpsulcFieldXShift))
}

const (
	RegisterOutpsulcFieldRsvd1Shift = 30
	RegisterOutpsulcFieldRsvd1Mask  = 0xc0000000
)

// GetRsvd1 Reserved, always set to zero.
func (r *RegisterOutpsulcType) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutpsulcFieldRsvd1Mask) >> RegisterOutpsulcFieldRsvd1Shift)
}

// RegisterOutpslrcType Processed Surface Lower Right Coordinate
type RegisterOutpslrcType uint32

func (r *RegisterOutpslrcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutpslrcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutpslrcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutpslrcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutpslrcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutpslrcFieldYShift = 0
	RegisterOutpslrcFieldYMask  = 0x3fff
)

// GetY This field indicates the lower right Y-coordinate (in pixels) of the processed surface in the output frame buffer
func (r *RegisterOutpslrcType) GetY() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOutpslrcFieldYMask) >> RegisterOutpslrcFieldYShift)
}

// SetY This field indicates the lower right Y-coordinate (in pixels) of the processed surface in the output frame buffer
func (r *RegisterOutpslrcType) SetY(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutpslrcFieldYMask)|(uint32(value)<<RegisterOutpslrcFieldYShift))
}

const (
	RegisterOutpslrcFieldRsvd0Shift = 14
	RegisterOutpslrcFieldRsvd0Mask  = 0xc000
)

// GetRsvd0 Reserved, always set to zero.
func (r *RegisterOutpslrcType) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutpslrcFieldRsvd0Mask) >> RegisterOutpslrcFieldRsvd0Shift)
}

const (
	RegisterOutpslrcFieldXShift = 16
	RegisterOutpslrcFieldXMask  = 0x3fff0000
)

// GetX This field indicates the lower right X-coordinate (in pixels) of the processed surface (PS) in the output frame buffer
func (r *RegisterOutpslrcType) GetX() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOutpslrcFieldXMask) >> RegisterOutpslrcFieldXShift)
}

// SetX This field indicates the lower right X-coordinate (in pixels) of the processed surface (PS) in the output frame buffer
func (r *RegisterOutpslrcType) SetX(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutpslrcFieldXMask)|(uint32(value)<<RegisterOutpslrcFieldXShift))
}

const (
	RegisterOutpslrcFieldRsvd1Shift = 30
	RegisterOutpslrcFieldRsvd1Mask  = 0xc0000000
)

// GetRsvd1 Reserved, always set to zero.
func (r *RegisterOutpslrcType) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutpslrcFieldRsvd1Mask) >> RegisterOutpslrcFieldRsvd1Shift)
}

// RegisterOutasulcType Alpha Surface Upper Left Coordinate
type RegisterOutasulcType uint32

func (r *RegisterOutasulcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutasulcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutasulcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutasulcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutasulcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutasulcFieldYShift = 0
	RegisterOutasulcFieldYMask  = 0x3fff
)

// GetY This field indicates the upper left Y-coordinate (in pixels) of the alpha surface in the output frame buffer
func (r *RegisterOutasulcType) GetY() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOutasulcFieldYMask) >> RegisterOutasulcFieldYShift)
}

// SetY This field indicates the upper left Y-coordinate (in pixels) of the alpha surface in the output frame buffer
func (r *RegisterOutasulcType) SetY(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutasulcFieldYMask)|(uint32(value)<<RegisterOutasulcFieldYShift))
}

const (
	RegisterOutasulcFieldRsvd0Shift = 14
	RegisterOutasulcFieldRsvd0Mask  = 0xc000
)

// GetRsvd0 Reserved, always set to zero.
func (r *RegisterOutasulcType) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutasulcFieldRsvd0Mask) >> RegisterOutasulcFieldRsvd0Shift)
}

const (
	RegisterOutasulcFieldXShift = 16
	RegisterOutasulcFieldXMask  = 0x3fff0000
)

// GetX This field indicates the upper left X-coordinate (in pixels) of the alpha surface (AS) in the output frame buffer
func (r *RegisterOutasulcType) GetX() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOutasulcFieldXMask) >> RegisterOutasulcFieldXShift)
}

// SetX This field indicates the upper left X-coordinate (in pixels) of the alpha surface (AS) in the output frame buffer
func (r *RegisterOutasulcType) SetX(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutasulcFieldXMask)|(uint32(value)<<RegisterOutasulcFieldXShift))
}

const (
	RegisterOutasulcFieldRsvd1Shift = 30
	RegisterOutasulcFieldRsvd1Mask  = 0xc0000000
)

// GetRsvd1 Reserved, always set to zero.
func (r *RegisterOutasulcType) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutasulcFieldRsvd1Mask) >> RegisterOutasulcFieldRsvd1Shift)
}

// RegisterOutaslrcType Alpha Surface Lower Right Coordinate
type RegisterOutaslrcType uint32

func (r *RegisterOutaslrcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutaslrcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutaslrcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutaslrcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutaslrcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutaslrcFieldYShift = 0
	RegisterOutaslrcFieldYMask  = 0x3fff
)

// GetY This field indicates the lower right Y-coordinate (in pixels) of the alpha surface in the output frame buffer
func (r *RegisterOutaslrcType) GetY() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOutaslrcFieldYMask) >> RegisterOutaslrcFieldYShift)
}

// SetY This field indicates the lower right Y-coordinate (in pixels) of the alpha surface in the output frame buffer
func (r *RegisterOutaslrcType) SetY(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutaslrcFieldYMask)|(uint32(value)<<RegisterOutaslrcFieldYShift))
}

const (
	RegisterOutaslrcFieldRsvd0Shift = 14
	RegisterOutaslrcFieldRsvd0Mask  = 0xc000
)

// GetRsvd0 Reserved, always set to zero.
func (r *RegisterOutaslrcType) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutaslrcFieldRsvd0Mask) >> RegisterOutaslrcFieldRsvd0Shift)
}

const (
	RegisterOutaslrcFieldXShift = 16
	RegisterOutaslrcFieldXMask  = 0x3fff0000
)

// GetX This field indicates the lower right X-coordinate (in pixels) of the alpha surface (AS) in the output frame buffer
func (r *RegisterOutaslrcType) GetX() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOutaslrcFieldXMask) >> RegisterOutaslrcFieldXShift)
}

// SetX This field indicates the lower right X-coordinate (in pixels) of the alpha surface (AS) in the output frame buffer
func (r *RegisterOutaslrcType) SetX(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutaslrcFieldXMask)|(uint32(value)<<RegisterOutaslrcFieldXShift))
}

const (
	RegisterOutaslrcFieldRsvd1Shift = 30
	RegisterOutaslrcFieldRsvd1Mask  = 0xc0000000
)

// GetRsvd1 Reserved, always set to zero.
func (r *RegisterOutaslrcType) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutaslrcFieldRsvd1Mask) >> RegisterOutaslrcFieldRsvd1Shift)
}

// RegisterPsctrlType Processed Surface (PS) Control Register
type RegisterPsctrlType uint32

func (r *RegisterPsctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPsctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPsctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPsctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPsctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPsctrlFieldFormatEnumType uint8

const (
	// RegisterPsctrlFieldFormatEnumRgb888 32-bit pixels (unpacked 24-bit format)
	RegisterPsctrlFieldFormatEnumRgb888 RegisterPsctrlFieldFormatEnumType = 0x4

	// RegisterPsctrlFieldFormatEnumRgb555 16-bit pixels
	RegisterPsctrlFieldFormatEnumRgb555 RegisterPsctrlFieldFormatEnumType = 0xc

	// RegisterPsctrlFieldFormatEnumRgb444 16-bit pixels
	RegisterPsctrlFieldFormatEnumRgb444 RegisterPsctrlFieldFormatEnumType = 0xd

	// RegisterPsctrlFieldFormatEnumRgb565 16-bit pixels
	RegisterPsctrlFieldFormatEnumRgb565 RegisterPsctrlFieldFormatEnumType = 0xe

	// RegisterPsctrlFieldFormatEnumYuv1p444 32-bit pixels (1-plane XYUV unpacked)
	RegisterPsctrlFieldFormatEnumYuv1p444 RegisterPsctrlFieldFormatEnumType = 0x10

	// RegisterPsctrlFieldFormatEnumUyvy1p422 16-bit pixels (1-plane U0,Y0,V0,Y1 interleaved bytes)
	RegisterPsctrlFieldFormatEnumUyvy1p422 RegisterPsctrlFieldFormatEnumType = 0x12

	// RegisterPsctrlFieldFormatEnumVyuy1p422 16-bit pixels (1-plane V0,Y0,U0,Y1 interleaved bytes)
	RegisterPsctrlFieldFormatEnumVyuy1p422 RegisterPsctrlFieldFormatEnumType = 0x13

	// RegisterPsctrlFieldFormatEnumY8 8-bit monochrome pixels (1-plane Y luma output)
	RegisterPsctrlFieldFormatEnumY8 RegisterPsctrlFieldFormatEnumType = 0x14

	// RegisterPsctrlFieldFormatEnumY4 4-bit monochrome pixels (1-plane Y luma, 4 bit truncation)
	RegisterPsctrlFieldFormatEnumY4 RegisterPsctrlFieldFormatEnumType = 0x15

	// RegisterPsctrlFieldFormatEnumYuv2p422 16-bit pixels (2-plane UV interleaved bytes)
	RegisterPsctrlFieldFormatEnumYuv2p422 RegisterPsctrlFieldFormatEnumType = 0x18

	// RegisterPsctrlFieldFormatEnumYuv2p420 16-bit pixels (2-plane UV)
	RegisterPsctrlFieldFormatEnumYuv2p420 RegisterPsctrlFieldFormatEnumType = 0x19

	// RegisterPsctrlFieldFormatEnumYvu2p422 16-bit pixels (2-plane VU interleaved bytes)
	RegisterPsctrlFieldFormatEnumYvu2p422 RegisterPsctrlFieldFormatEnumType = 0x1a

	// RegisterPsctrlFieldFormatEnumYvu2p420 16-bit pixels (2-plane VU)
	RegisterPsctrlFieldFormatEnumYvu2p420 RegisterPsctrlFieldFormatEnumType = 0x1b

	// RegisterPsctrlFieldFormatEnumYuv422 16-bit pixels (3-plane format)
	RegisterPsctrlFieldFormatEnumYuv422 RegisterPsctrlFieldFormatEnumType = 0x1e

	// RegisterPsctrlFieldFormatEnumYuv420 16-bit pixels (3-plane format)
	RegisterPsctrlFieldFormatEnumYuv420 RegisterPsctrlFieldFormatEnumType = 0x1f

	RegisterPsctrlFieldFormatShift = 0
	RegisterPsctrlFieldFormatMask  = 0x1f
)

// GetFormat PS buffer format. To select between YUV and YCbCr formats, see bit 31 of the CSC1_COEF0 register.
func (r *RegisterPsctrlType) GetFormat() RegisterPsctrlFieldFormatEnumType {
	return RegisterPsctrlFieldFormatEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPsctrlFieldFormatMask) >> RegisterPsctrlFieldFormatShift)
}

// SetFormat PS buffer format. To select between YUV and YCbCr formats, see bit 31 of the CSC1_COEF0 register.
func (r *RegisterPsctrlType) SetFormat(value RegisterPsctrlFieldFormatEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPsctrlFieldFormatMask)|(uint32(value)<<RegisterPsctrlFieldFormatShift))
}

const (
	RegisterPsctrlFieldWbswapShift = 5
	RegisterPsctrlFieldWbswapMask  = 0x20
)

// GetWbswap Swap bytes in words. For each 16 bit word, the two bytes will be swapped.
func (r *RegisterPsctrlType) GetWbswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsctrlFieldWbswapMask) != 0
}

// SetWbswap Swap bytes in words. For each 16 bit word, the two bytes will be swapped.
func (r *RegisterPsctrlType) SetWbswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPsctrlFieldWbswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPsctrlFieldWbswapMask)
	}
}

const (
	RegisterPsctrlFieldRsvd0Shift = 6
	RegisterPsctrlFieldRsvd0Mask  = 0xc0
)

// GetRsvd0 Reserved, always set to zero.
func (r *RegisterPsctrlType) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPsctrlFieldRsvd0Mask) >> RegisterPsctrlFieldRsvd0Shift)
}

type RegisterPsctrlFieldDecyEnumType uint8

const (
	// RegisterPsctrlFieldDecyEnumDisable Disable pre-decimation filter.
	RegisterPsctrlFieldDecyEnumDisable RegisterPsctrlFieldDecyEnumType = 0x0

	// RegisterPsctrlFieldDecyEnumDecy2 Decimate PS by 2.
	RegisterPsctrlFieldDecyEnumDecy2 RegisterPsctrlFieldDecyEnumType = 0x1

	// RegisterPsctrlFieldDecyEnumDecy4 Decimate PS by 4.
	RegisterPsctrlFieldDecyEnumDecy4 RegisterPsctrlFieldDecyEnumType = 0x2

	// RegisterPsctrlFieldDecyEnumDecy8 Decimate PS by 8.
	RegisterPsctrlFieldDecyEnumDecy8 RegisterPsctrlFieldDecyEnumType = 0x3

	RegisterPsctrlFieldDecyShift = 8
	RegisterPsctrlFieldDecyMask  = 0x300
)

// GetDecy Verticle pre decimation filter control.
func (r *RegisterPsctrlType) GetDecy() RegisterPsctrlFieldDecyEnumType {
	return RegisterPsctrlFieldDecyEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPsctrlFieldDecyMask) >> RegisterPsctrlFieldDecyShift)
}

// SetDecy Verticle pre decimation filter control.
func (r *RegisterPsctrlType) SetDecy(value RegisterPsctrlFieldDecyEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPsctrlFieldDecyMask)|(uint32(value)<<RegisterPsctrlFieldDecyShift))
}

type RegisterPsctrlFieldDecxEnumType uint8

const (
	// RegisterPsctrlFieldDecxEnumDisable Disable pre-decimation filter.
	RegisterPsctrlFieldDecxEnumDisable RegisterPsctrlFieldDecxEnumType = 0x0

	// RegisterPsctrlFieldDecxEnumDecx2 Decimate PS by 2.
	RegisterPsctrlFieldDecxEnumDecx2 RegisterPsctrlFieldDecxEnumType = 0x1

	// RegisterPsctrlFieldDecxEnumDecx4 Decimate PS by 4.
	RegisterPsctrlFieldDecxEnumDecx4 RegisterPsctrlFieldDecxEnumType = 0x2

	// RegisterPsctrlFieldDecxEnumDecx8 Decimate PS by 8.
	RegisterPsctrlFieldDecxEnumDecx8 RegisterPsctrlFieldDecxEnumType = 0x3

	RegisterPsctrlFieldDecxShift = 10
	RegisterPsctrlFieldDecxMask  = 0xc00
)

// GetDecx Horizontal pre decimation filter control.
func (r *RegisterPsctrlType) GetDecx() RegisterPsctrlFieldDecxEnumType {
	return RegisterPsctrlFieldDecxEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPsctrlFieldDecxMask) >> RegisterPsctrlFieldDecxShift)
}

// SetDecx Horizontal pre decimation filter control.
func (r *RegisterPsctrlType) SetDecx(value RegisterPsctrlFieldDecxEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPsctrlFieldDecxMask)|(uint32(value)<<RegisterPsctrlFieldDecxShift))
}

const (
	RegisterPsctrlFieldRsvd1Shift = 12
	RegisterPsctrlFieldRsvd1Mask  = 0xfffff000
)

// GetRsvd1 Reserved, always set to zero.
func (r *RegisterPsctrlType) GetRsvd1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPsctrlFieldRsvd1Mask) >> RegisterPsctrlFieldRsvd1Shift)
}

// RegisterPsctrlsetType Processed Surface (PS) Control Register
type RegisterPsctrlsetType uint32

func (r *RegisterPsctrlsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPsctrlsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPsctrlsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPsctrlsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPsctrlsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPsctrlsetFieldFormatEnumType uint8

const (
	// RegisterPsctrlsetFieldFormatEnumRgb888 32-bit pixels (unpacked 24-bit format)
	RegisterPsctrlsetFieldFormatEnumRgb888 RegisterPsctrlsetFieldFormatEnumType = 0x4

	// RegisterPsctrlsetFieldFormatEnumRgb555 16-bit pixels
	RegisterPsctrlsetFieldFormatEnumRgb555 RegisterPsctrlsetFieldFormatEnumType = 0xc

	// RegisterPsctrlsetFieldFormatEnumRgb444 16-bit pixels
	RegisterPsctrlsetFieldFormatEnumRgb444 RegisterPsctrlsetFieldFormatEnumType = 0xd

	// RegisterPsctrlsetFieldFormatEnumRgb565 16-bit pixels
	RegisterPsctrlsetFieldFormatEnumRgb565 RegisterPsctrlsetFieldFormatEnumType = 0xe

	// RegisterPsctrlsetFieldFormatEnumYuv1p444 32-bit pixels (1-plane XYUV unpacked)
	RegisterPsctrlsetFieldFormatEnumYuv1p444 RegisterPsctrlsetFieldFormatEnumType = 0x10

	// RegisterPsctrlsetFieldFormatEnumUyvy1p422 16-bit pixels (1-plane U0,Y0,V0,Y1 interleaved bytes)
	RegisterPsctrlsetFieldFormatEnumUyvy1p422 RegisterPsctrlsetFieldFormatEnumType = 0x12

	// RegisterPsctrlsetFieldFormatEnumVyuy1p422 16-bit pixels (1-plane V0,Y0,U0,Y1 interleaved bytes)
	RegisterPsctrlsetFieldFormatEnumVyuy1p422 RegisterPsctrlsetFieldFormatEnumType = 0x13

	// RegisterPsctrlsetFieldFormatEnumY8 8-bit monochrome pixels (1-plane Y luma output)
	RegisterPsctrlsetFieldFormatEnumY8 RegisterPsctrlsetFieldFormatEnumType = 0x14

	// RegisterPsctrlsetFieldFormatEnumY4 4-bit monochrome pixels (1-plane Y luma, 4 bit truncation)
	RegisterPsctrlsetFieldFormatEnumY4 RegisterPsctrlsetFieldFormatEnumType = 0x15

	// RegisterPsctrlsetFieldFormatEnumYuv2p422 16-bit pixels (2-plane UV interleaved bytes)
	RegisterPsctrlsetFieldFormatEnumYuv2p422 RegisterPsctrlsetFieldFormatEnumType = 0x18

	// RegisterPsctrlsetFieldFormatEnumYuv2p420 16-bit pixels (2-plane UV)
	RegisterPsctrlsetFieldFormatEnumYuv2p420 RegisterPsctrlsetFieldFormatEnumType = 0x19

	// RegisterPsctrlsetFieldFormatEnumYvu2p422 16-bit pixels (2-plane VU interleaved bytes)
	RegisterPsctrlsetFieldFormatEnumYvu2p422 RegisterPsctrlsetFieldFormatEnumType = 0x1a

	// RegisterPsctrlsetFieldFormatEnumYvu2p420 16-bit pixels (2-plane VU)
	RegisterPsctrlsetFieldFormatEnumYvu2p420 RegisterPsctrlsetFieldFormatEnumType = 0x1b

	// RegisterPsctrlsetFieldFormatEnumYuv422 16-bit pixels (3-plane format)
	RegisterPsctrlsetFieldFormatEnumYuv422 RegisterPsctrlsetFieldFormatEnumType = 0x1e

	// RegisterPsctrlsetFieldFormatEnumYuv420 16-bit pixels (3-plane format)
	RegisterPsctrlsetFieldFormatEnumYuv420 RegisterPsctrlsetFieldFormatEnumType = 0x1f

	RegisterPsctrlsetFieldFormatShift = 0
	RegisterPsctrlsetFieldFormatMask  = 0x1f
)

// GetFormat PS buffer format. To select between YUV and YCbCr formats, see bit 31 of the CSC1_COEF0 register.
func (r *RegisterPsctrlsetType) GetFormat() RegisterPsctrlsetFieldFormatEnumType {
	return RegisterPsctrlsetFieldFormatEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPsctrlsetFieldFormatMask) >> RegisterPsctrlsetFieldFormatShift)
}

// SetFormat PS buffer format. To select between YUV and YCbCr formats, see bit 31 of the CSC1_COEF0 register.
func (r *RegisterPsctrlsetType) SetFormat(value RegisterPsctrlsetFieldFormatEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPsctrlsetFieldFormatMask)|(uint32(value)<<RegisterPsctrlsetFieldFormatShift))
}

const (
	RegisterPsctrlsetFieldWbswapShift = 5
	RegisterPsctrlsetFieldWbswapMask  = 0x20
)

// GetWbswap Swap bytes in words. For each 16 bit word, the two bytes will be swapped.
func (r *RegisterPsctrlsetType) GetWbswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsctrlsetFieldWbswapMask) != 0
}

// SetWbswap Swap bytes in words. For each 16 bit word, the two bytes will be swapped.
func (r *RegisterPsctrlsetType) SetWbswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPsctrlsetFieldWbswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPsctrlsetFieldWbswapMask)
	}
}

const (
	RegisterPsctrlsetFieldRsvd0Shift = 6
	RegisterPsctrlsetFieldRsvd0Mask  = 0xc0
)

// GetRsvd0 Reserved, always set to zero.
func (r *RegisterPsctrlsetType) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPsctrlsetFieldRsvd0Mask) >> RegisterPsctrlsetFieldRsvd0Shift)
}

type RegisterPsctrlsetFieldDecyEnumType uint8

const (
	// RegisterPsctrlsetFieldDecyEnumDisable Disable pre-decimation filter.
	RegisterPsctrlsetFieldDecyEnumDisable RegisterPsctrlsetFieldDecyEnumType = 0x0

	// RegisterPsctrlsetFieldDecyEnumDecy2 Decimate PS by 2.
	RegisterPsctrlsetFieldDecyEnumDecy2 RegisterPsctrlsetFieldDecyEnumType = 0x1

	// RegisterPsctrlsetFieldDecyEnumDecy4 Decimate PS by 4.
	RegisterPsctrlsetFieldDecyEnumDecy4 RegisterPsctrlsetFieldDecyEnumType = 0x2

	// RegisterPsctrlsetFieldDecyEnumDecy8 Decimate PS by 8.
	RegisterPsctrlsetFieldDecyEnumDecy8 RegisterPsctrlsetFieldDecyEnumType = 0x3

	RegisterPsctrlsetFieldDecyShift = 8
	RegisterPsctrlsetFieldDecyMask  = 0x300
)

// GetDecy Verticle pre decimation filter control.
func (r *RegisterPsctrlsetType) GetDecy() RegisterPsctrlsetFieldDecyEnumType {
	return RegisterPsctrlsetFieldDecyEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPsctrlsetFieldDecyMask) >> RegisterPsctrlsetFieldDecyShift)
}

// SetDecy Verticle pre decimation filter control.
func (r *RegisterPsctrlsetType) SetDecy(value RegisterPsctrlsetFieldDecyEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPsctrlsetFieldDecyMask)|(uint32(value)<<RegisterPsctrlsetFieldDecyShift))
}

type RegisterPsctrlsetFieldDecxEnumType uint8

const (
	// RegisterPsctrlsetFieldDecxEnumDisable Disable pre-decimation filter.
	RegisterPsctrlsetFieldDecxEnumDisable RegisterPsctrlsetFieldDecxEnumType = 0x0

	// RegisterPsctrlsetFieldDecxEnumDecx2 Decimate PS by 2.
	RegisterPsctrlsetFieldDecxEnumDecx2 RegisterPsctrlsetFieldDecxEnumType = 0x1

	// RegisterPsctrlsetFieldDecxEnumDecx4 Decimate PS by 4.
	RegisterPsctrlsetFieldDecxEnumDecx4 RegisterPsctrlsetFieldDecxEnumType = 0x2

	// RegisterPsctrlsetFieldDecxEnumDecx8 Decimate PS by 8.
	RegisterPsctrlsetFieldDecxEnumDecx8 RegisterPsctrlsetFieldDecxEnumType = 0x3

	RegisterPsctrlsetFieldDecxShift = 10
	RegisterPsctrlsetFieldDecxMask  = 0xc00
)

// GetDecx Horizontal pre decimation filter control.
func (r *RegisterPsctrlsetType) GetDecx() RegisterPsctrlsetFieldDecxEnumType {
	return RegisterPsctrlsetFieldDecxEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPsctrlsetFieldDecxMask) >> RegisterPsctrlsetFieldDecxShift)
}

// SetDecx Horizontal pre decimation filter control.
func (r *RegisterPsctrlsetType) SetDecx(value RegisterPsctrlsetFieldDecxEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPsctrlsetFieldDecxMask)|(uint32(value)<<RegisterPsctrlsetFieldDecxShift))
}

const (
	RegisterPsctrlsetFieldRsvd1Shift = 12
	RegisterPsctrlsetFieldRsvd1Mask  = 0xfffff000
)

// GetRsvd1 Reserved, always set to zero.
func (r *RegisterPsctrlsetType) GetRsvd1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPsctrlsetFieldRsvd1Mask) >> RegisterPsctrlsetFieldRsvd1Shift)
}

// RegisterPsctrlclrType Processed Surface (PS) Control Register
type RegisterPsctrlclrType uint32

func (r *RegisterPsctrlclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPsctrlclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPsctrlclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPsctrlclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPsctrlclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPsctrlclrFieldFormatEnumType uint8

const (
	// RegisterPsctrlclrFieldFormatEnumRgb888 32-bit pixels (unpacked 24-bit format)
	RegisterPsctrlclrFieldFormatEnumRgb888 RegisterPsctrlclrFieldFormatEnumType = 0x4

	// RegisterPsctrlclrFieldFormatEnumRgb555 16-bit pixels
	RegisterPsctrlclrFieldFormatEnumRgb555 RegisterPsctrlclrFieldFormatEnumType = 0xc

	// RegisterPsctrlclrFieldFormatEnumRgb444 16-bit pixels
	RegisterPsctrlclrFieldFormatEnumRgb444 RegisterPsctrlclrFieldFormatEnumType = 0xd

	// RegisterPsctrlclrFieldFormatEnumRgb565 16-bit pixels
	RegisterPsctrlclrFieldFormatEnumRgb565 RegisterPsctrlclrFieldFormatEnumType = 0xe

	// RegisterPsctrlclrFieldFormatEnumYuv1p444 32-bit pixels (1-plane XYUV unpacked)
	RegisterPsctrlclrFieldFormatEnumYuv1p444 RegisterPsctrlclrFieldFormatEnumType = 0x10

	// RegisterPsctrlclrFieldFormatEnumUyvy1p422 16-bit pixels (1-plane U0,Y0,V0,Y1 interleaved bytes)
	RegisterPsctrlclrFieldFormatEnumUyvy1p422 RegisterPsctrlclrFieldFormatEnumType = 0x12

	// RegisterPsctrlclrFieldFormatEnumVyuy1p422 16-bit pixels (1-plane V0,Y0,U0,Y1 interleaved bytes)
	RegisterPsctrlclrFieldFormatEnumVyuy1p422 RegisterPsctrlclrFieldFormatEnumType = 0x13

	// RegisterPsctrlclrFieldFormatEnumY8 8-bit monochrome pixels (1-plane Y luma output)
	RegisterPsctrlclrFieldFormatEnumY8 RegisterPsctrlclrFieldFormatEnumType = 0x14

	// RegisterPsctrlclrFieldFormatEnumY4 4-bit monochrome pixels (1-plane Y luma, 4 bit truncation)
	RegisterPsctrlclrFieldFormatEnumY4 RegisterPsctrlclrFieldFormatEnumType = 0x15

	// RegisterPsctrlclrFieldFormatEnumYuv2p422 16-bit pixels (2-plane UV interleaved bytes)
	RegisterPsctrlclrFieldFormatEnumYuv2p422 RegisterPsctrlclrFieldFormatEnumType = 0x18

	// RegisterPsctrlclrFieldFormatEnumYuv2p420 16-bit pixels (2-plane UV)
	RegisterPsctrlclrFieldFormatEnumYuv2p420 RegisterPsctrlclrFieldFormatEnumType = 0x19

	// RegisterPsctrlclrFieldFormatEnumYvu2p422 16-bit pixels (2-plane VU interleaved bytes)
	RegisterPsctrlclrFieldFormatEnumYvu2p422 RegisterPsctrlclrFieldFormatEnumType = 0x1a

	// RegisterPsctrlclrFieldFormatEnumYvu2p420 16-bit pixels (2-plane VU)
	RegisterPsctrlclrFieldFormatEnumYvu2p420 RegisterPsctrlclrFieldFormatEnumType = 0x1b

	// RegisterPsctrlclrFieldFormatEnumYuv422 16-bit pixels (3-plane format)
	RegisterPsctrlclrFieldFormatEnumYuv422 RegisterPsctrlclrFieldFormatEnumType = 0x1e

	// RegisterPsctrlclrFieldFormatEnumYuv420 16-bit pixels (3-plane format)
	RegisterPsctrlclrFieldFormatEnumYuv420 RegisterPsctrlclrFieldFormatEnumType = 0x1f

	RegisterPsctrlclrFieldFormatShift = 0
	RegisterPsctrlclrFieldFormatMask  = 0x1f
)

// GetFormat PS buffer format. To select between YUV and YCbCr formats, see bit 31 of the CSC1_COEF0 register.
func (r *RegisterPsctrlclrType) GetFormat() RegisterPsctrlclrFieldFormatEnumType {
	return RegisterPsctrlclrFieldFormatEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPsctrlclrFieldFormatMask) >> RegisterPsctrlclrFieldFormatShift)
}

// SetFormat PS buffer format. To select between YUV and YCbCr formats, see bit 31 of the CSC1_COEF0 register.
func (r *RegisterPsctrlclrType) SetFormat(value RegisterPsctrlclrFieldFormatEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPsctrlclrFieldFormatMask)|(uint32(value)<<RegisterPsctrlclrFieldFormatShift))
}

const (
	RegisterPsctrlclrFieldWbswapShift = 5
	RegisterPsctrlclrFieldWbswapMask  = 0x20
)

// GetWbswap Swap bytes in words. For each 16 bit word, the two bytes will be swapped.
func (r *RegisterPsctrlclrType) GetWbswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsctrlclrFieldWbswapMask) != 0
}

// SetWbswap Swap bytes in words. For each 16 bit word, the two bytes will be swapped.
func (r *RegisterPsctrlclrType) SetWbswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPsctrlclrFieldWbswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPsctrlclrFieldWbswapMask)
	}
}

const (
	RegisterPsctrlclrFieldRsvd0Shift = 6
	RegisterPsctrlclrFieldRsvd0Mask  = 0xc0
)

// GetRsvd0 Reserved, always set to zero.
func (r *RegisterPsctrlclrType) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPsctrlclrFieldRsvd0Mask) >> RegisterPsctrlclrFieldRsvd0Shift)
}

type RegisterPsctrlclrFieldDecyEnumType uint8

const (
	// RegisterPsctrlclrFieldDecyEnumDisable Disable pre-decimation filter.
	RegisterPsctrlclrFieldDecyEnumDisable RegisterPsctrlclrFieldDecyEnumType = 0x0

	// RegisterPsctrlclrFieldDecyEnumDecy2 Decimate PS by 2.
	RegisterPsctrlclrFieldDecyEnumDecy2 RegisterPsctrlclrFieldDecyEnumType = 0x1

	// RegisterPsctrlclrFieldDecyEnumDecy4 Decimate PS by 4.
	RegisterPsctrlclrFieldDecyEnumDecy4 RegisterPsctrlclrFieldDecyEnumType = 0x2

	// RegisterPsctrlclrFieldDecyEnumDecy8 Decimate PS by 8.
	RegisterPsctrlclrFieldDecyEnumDecy8 RegisterPsctrlclrFieldDecyEnumType = 0x3

	RegisterPsctrlclrFieldDecyShift = 8
	RegisterPsctrlclrFieldDecyMask  = 0x300
)

// GetDecy Verticle pre decimation filter control.
func (r *RegisterPsctrlclrType) GetDecy() RegisterPsctrlclrFieldDecyEnumType {
	return RegisterPsctrlclrFieldDecyEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPsctrlclrFieldDecyMask) >> RegisterPsctrlclrFieldDecyShift)
}

// SetDecy Verticle pre decimation filter control.
func (r *RegisterPsctrlclrType) SetDecy(value RegisterPsctrlclrFieldDecyEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPsctrlclrFieldDecyMask)|(uint32(value)<<RegisterPsctrlclrFieldDecyShift))
}

type RegisterPsctrlclrFieldDecxEnumType uint8

const (
	// RegisterPsctrlclrFieldDecxEnumDisable Disable pre-decimation filter.
	RegisterPsctrlclrFieldDecxEnumDisable RegisterPsctrlclrFieldDecxEnumType = 0x0

	// RegisterPsctrlclrFieldDecxEnumDecx2 Decimate PS by 2.
	RegisterPsctrlclrFieldDecxEnumDecx2 RegisterPsctrlclrFieldDecxEnumType = 0x1

	// RegisterPsctrlclrFieldDecxEnumDecx4 Decimate PS by 4.
	RegisterPsctrlclrFieldDecxEnumDecx4 RegisterPsctrlclrFieldDecxEnumType = 0x2

	// RegisterPsctrlclrFieldDecxEnumDecx8 Decimate PS by 8.
	RegisterPsctrlclrFieldDecxEnumDecx8 RegisterPsctrlclrFieldDecxEnumType = 0x3

	RegisterPsctrlclrFieldDecxShift = 10
	RegisterPsctrlclrFieldDecxMask  = 0xc00
)

// GetDecx Horizontal pre decimation filter control.
func (r *RegisterPsctrlclrType) GetDecx() RegisterPsctrlclrFieldDecxEnumType {
	return RegisterPsctrlclrFieldDecxEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPsctrlclrFieldDecxMask) >> RegisterPsctrlclrFieldDecxShift)
}

// SetDecx Horizontal pre decimation filter control.
func (r *RegisterPsctrlclrType) SetDecx(value RegisterPsctrlclrFieldDecxEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPsctrlclrFieldDecxMask)|(uint32(value)<<RegisterPsctrlclrFieldDecxShift))
}

const (
	RegisterPsctrlclrFieldRsvd1Shift = 12
	RegisterPsctrlclrFieldRsvd1Mask  = 0xfffff000
)

// GetRsvd1 Reserved, always set to zero.
func (r *RegisterPsctrlclrType) GetRsvd1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPsctrlclrFieldRsvd1Mask) >> RegisterPsctrlclrFieldRsvd1Shift)
}

// RegisterPsctrltogType Processed Surface (PS) Control Register
type RegisterPsctrltogType uint32

func (r *RegisterPsctrltogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPsctrltogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPsctrltogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPsctrltogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPsctrltogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPsctrltogFieldFormatEnumType uint8

const (
	// RegisterPsctrltogFieldFormatEnumRgb888 32-bit pixels (unpacked 24-bit format)
	RegisterPsctrltogFieldFormatEnumRgb888 RegisterPsctrltogFieldFormatEnumType = 0x4

	// RegisterPsctrltogFieldFormatEnumRgb555 16-bit pixels
	RegisterPsctrltogFieldFormatEnumRgb555 RegisterPsctrltogFieldFormatEnumType = 0xc

	// RegisterPsctrltogFieldFormatEnumRgb444 16-bit pixels
	RegisterPsctrltogFieldFormatEnumRgb444 RegisterPsctrltogFieldFormatEnumType = 0xd

	// RegisterPsctrltogFieldFormatEnumRgb565 16-bit pixels
	RegisterPsctrltogFieldFormatEnumRgb565 RegisterPsctrltogFieldFormatEnumType = 0xe

	// RegisterPsctrltogFieldFormatEnumYuv1p444 32-bit pixels (1-plane XYUV unpacked)
	RegisterPsctrltogFieldFormatEnumYuv1p444 RegisterPsctrltogFieldFormatEnumType = 0x10

	// RegisterPsctrltogFieldFormatEnumUyvy1p422 16-bit pixels (1-plane U0,Y0,V0,Y1 interleaved bytes)
	RegisterPsctrltogFieldFormatEnumUyvy1p422 RegisterPsctrltogFieldFormatEnumType = 0x12

	// RegisterPsctrltogFieldFormatEnumVyuy1p422 16-bit pixels (1-plane V0,Y0,U0,Y1 interleaved bytes)
	RegisterPsctrltogFieldFormatEnumVyuy1p422 RegisterPsctrltogFieldFormatEnumType = 0x13

	// RegisterPsctrltogFieldFormatEnumY8 8-bit monochrome pixels (1-plane Y luma output)
	RegisterPsctrltogFieldFormatEnumY8 RegisterPsctrltogFieldFormatEnumType = 0x14

	// RegisterPsctrltogFieldFormatEnumY4 4-bit monochrome pixels (1-plane Y luma, 4 bit truncation)
	RegisterPsctrltogFieldFormatEnumY4 RegisterPsctrltogFieldFormatEnumType = 0x15

	// RegisterPsctrltogFieldFormatEnumYuv2p422 16-bit pixels (2-plane UV interleaved bytes)
	RegisterPsctrltogFieldFormatEnumYuv2p422 RegisterPsctrltogFieldFormatEnumType = 0x18

	// RegisterPsctrltogFieldFormatEnumYuv2p420 16-bit pixels (2-plane UV)
	RegisterPsctrltogFieldFormatEnumYuv2p420 RegisterPsctrltogFieldFormatEnumType = 0x19

	// RegisterPsctrltogFieldFormatEnumYvu2p422 16-bit pixels (2-plane VU interleaved bytes)
	RegisterPsctrltogFieldFormatEnumYvu2p422 RegisterPsctrltogFieldFormatEnumType = 0x1a

	// RegisterPsctrltogFieldFormatEnumYvu2p420 16-bit pixels (2-plane VU)
	RegisterPsctrltogFieldFormatEnumYvu2p420 RegisterPsctrltogFieldFormatEnumType = 0x1b

	// RegisterPsctrltogFieldFormatEnumYuv422 16-bit pixels (3-plane format)
	RegisterPsctrltogFieldFormatEnumYuv422 RegisterPsctrltogFieldFormatEnumType = 0x1e

	// RegisterPsctrltogFieldFormatEnumYuv420 16-bit pixels (3-plane format)
	RegisterPsctrltogFieldFormatEnumYuv420 RegisterPsctrltogFieldFormatEnumType = 0x1f

	RegisterPsctrltogFieldFormatShift = 0
	RegisterPsctrltogFieldFormatMask  = 0x1f
)

// GetFormat PS buffer format. To select between YUV and YCbCr formats, see bit 31 of the CSC1_COEF0 register.
func (r *RegisterPsctrltogType) GetFormat() RegisterPsctrltogFieldFormatEnumType {
	return RegisterPsctrltogFieldFormatEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPsctrltogFieldFormatMask) >> RegisterPsctrltogFieldFormatShift)
}

// SetFormat PS buffer format. To select between YUV and YCbCr formats, see bit 31 of the CSC1_COEF0 register.
func (r *RegisterPsctrltogType) SetFormat(value RegisterPsctrltogFieldFormatEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPsctrltogFieldFormatMask)|(uint32(value)<<RegisterPsctrltogFieldFormatShift))
}

const (
	RegisterPsctrltogFieldWbswapShift = 5
	RegisterPsctrltogFieldWbswapMask  = 0x20
)

// GetWbswap Swap bytes in words. For each 16 bit word, the two bytes will be swapped.
func (r *RegisterPsctrltogType) GetWbswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsctrltogFieldWbswapMask) != 0
}

// SetWbswap Swap bytes in words. For each 16 bit word, the two bytes will be swapped.
func (r *RegisterPsctrltogType) SetWbswap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPsctrltogFieldWbswapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPsctrltogFieldWbswapMask)
	}
}

const (
	RegisterPsctrltogFieldRsvd0Shift = 6
	RegisterPsctrltogFieldRsvd0Mask  = 0xc0
)

// GetRsvd0 Reserved, always set to zero.
func (r *RegisterPsctrltogType) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPsctrltogFieldRsvd0Mask) >> RegisterPsctrltogFieldRsvd0Shift)
}

type RegisterPsctrltogFieldDecyEnumType uint8

const (
	// RegisterPsctrltogFieldDecyEnumDisable Disable pre-decimation filter.
	RegisterPsctrltogFieldDecyEnumDisable RegisterPsctrltogFieldDecyEnumType = 0x0

	// RegisterPsctrltogFieldDecyEnumDecy2 Decimate PS by 2.
	RegisterPsctrltogFieldDecyEnumDecy2 RegisterPsctrltogFieldDecyEnumType = 0x1

	// RegisterPsctrltogFieldDecyEnumDecy4 Decimate PS by 4.
	RegisterPsctrltogFieldDecyEnumDecy4 RegisterPsctrltogFieldDecyEnumType = 0x2

	// RegisterPsctrltogFieldDecyEnumDecy8 Decimate PS by 8.
	RegisterPsctrltogFieldDecyEnumDecy8 RegisterPsctrltogFieldDecyEnumType = 0x3

	RegisterPsctrltogFieldDecyShift = 8
	RegisterPsctrltogFieldDecyMask  = 0x300
)

// GetDecy Verticle pre decimation filter control.
func (r *RegisterPsctrltogType) GetDecy() RegisterPsctrltogFieldDecyEnumType {
	return RegisterPsctrltogFieldDecyEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPsctrltogFieldDecyMask) >> RegisterPsctrltogFieldDecyShift)
}

// SetDecy Verticle pre decimation filter control.
func (r *RegisterPsctrltogType) SetDecy(value RegisterPsctrltogFieldDecyEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPsctrltogFieldDecyMask)|(uint32(value)<<RegisterPsctrltogFieldDecyShift))
}

type RegisterPsctrltogFieldDecxEnumType uint8

const (
	// RegisterPsctrltogFieldDecxEnumDisable Disable pre-decimation filter.
	RegisterPsctrltogFieldDecxEnumDisable RegisterPsctrltogFieldDecxEnumType = 0x0

	// RegisterPsctrltogFieldDecxEnumDecx2 Decimate PS by 2.
	RegisterPsctrltogFieldDecxEnumDecx2 RegisterPsctrltogFieldDecxEnumType = 0x1

	// RegisterPsctrltogFieldDecxEnumDecx4 Decimate PS by 4.
	RegisterPsctrltogFieldDecxEnumDecx4 RegisterPsctrltogFieldDecxEnumType = 0x2

	// RegisterPsctrltogFieldDecxEnumDecx8 Decimate PS by 8.
	RegisterPsctrltogFieldDecxEnumDecx8 RegisterPsctrltogFieldDecxEnumType = 0x3

	RegisterPsctrltogFieldDecxShift = 10
	RegisterPsctrltogFieldDecxMask  = 0xc00
)

// GetDecx Horizontal pre decimation filter control.
func (r *RegisterPsctrltogType) GetDecx() RegisterPsctrltogFieldDecxEnumType {
	return RegisterPsctrltogFieldDecxEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPsctrltogFieldDecxMask) >> RegisterPsctrltogFieldDecxShift)
}

// SetDecx Horizontal pre decimation filter control.
func (r *RegisterPsctrltogType) SetDecx(value RegisterPsctrltogFieldDecxEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPsctrltogFieldDecxMask)|(uint32(value)<<RegisterPsctrltogFieldDecxShift))
}

const (
	RegisterPsctrltogFieldRsvd1Shift = 12
	RegisterPsctrltogFieldRsvd1Mask  = 0xfffff000
)

// GetRsvd1 Reserved, always set to zero.
func (r *RegisterPsctrltogType) GetRsvd1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPsctrltogFieldRsvd1Mask) >> RegisterPsctrltogFieldRsvd1Shift)
}

// RegisterPsbufType PS Input Buffer Address
type RegisterPsbufType uint32

func (r *RegisterPsbufType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPsbufType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPsbufType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPsbufType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPsbufType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPsbufFieldAddrShift = 0
	RegisterPsbufFieldAddrMask  = 0xffffffff
)

// GetAddr Address pointer for the PS RGB or Y (luma) input buffer.
func (r *RegisterPsbufType) GetAddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPsbufFieldAddrMask) >> RegisterPsbufFieldAddrShift)
}

// SetAddr Address pointer for the PS RGB or Y (luma) input buffer.
func (r *RegisterPsbufType) SetAddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPsbufFieldAddrMask)|(uint32(value)<<RegisterPsbufFieldAddrShift))
}

// RegisterPsubufType PS U/Cb or 2 Plane UV Input Buffer Address
type RegisterPsubufType uint32

func (r *RegisterPsubufType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPsubufType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPsubufType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPsubufType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPsubufType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPsubufFieldAddrShift = 0
	RegisterPsubufFieldAddrMask  = 0xffffffff
)

// GetAddr Address pointer for the PS U/Cb or 2 plane UV Chroma input buffer.
func (r *RegisterPsubufType) GetAddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPsubufFieldAddrMask) >> RegisterPsubufFieldAddrShift)
}

// SetAddr Address pointer for the PS U/Cb or 2 plane UV Chroma input buffer.
func (r *RegisterPsubufType) SetAddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPsubufFieldAddrMask)|(uint32(value)<<RegisterPsubufFieldAddrShift))
}

// RegisterPsvbufType PS V/Cr Input Buffer Address
type RegisterPsvbufType uint32

func (r *RegisterPsvbufType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPsvbufType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPsvbufType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPsvbufType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPsvbufType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPsvbufFieldAddrShift = 0
	RegisterPsvbufFieldAddrMask  = 0xffffffff
)

// GetAddr Address pointer for the PS V/Cr Chroma input buffer.
func (r *RegisterPsvbufType) GetAddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPsvbufFieldAddrMask) >> RegisterPsvbufFieldAddrShift)
}

// SetAddr Address pointer for the PS V/Cr Chroma input buffer.
func (r *RegisterPsvbufType) SetAddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPsvbufFieldAddrMask)|(uint32(value)<<RegisterPsvbufFieldAddrShift))
}

// RegisterPspitchType Processed Surface Pitch
type RegisterPspitchType uint32

func (r *RegisterPspitchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPspitchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPspitchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPspitchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPspitchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPspitchFieldPitchShift = 0
	RegisterPspitchFieldPitchMask  = 0xffff
)

// GetPitch Indicates the number of bytes in memory between two vertically adjacent pixels.
func (r *RegisterPspitchType) GetPitch() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPspitchFieldPitchMask) >> RegisterPspitchFieldPitchShift)
}

// SetPitch Indicates the number of bytes in memory between two vertically adjacent pixels.
func (r *RegisterPspitchType) SetPitch(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPspitchFieldPitchMask)|(uint32(value)<<RegisterPspitchFieldPitchShift))
}

const (
	RegisterPspitchFieldRsvdShift = 16
	RegisterPspitchFieldRsvdMask  = 0xffff0000
)

// GetRsvd Reserved, always set to zero.
func (r *RegisterPspitchType) GetRsvd() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPspitchFieldRsvdMask) >> RegisterPspitchFieldRsvdShift)
}

// RegisterPsbackgroundType PS Background Color
type RegisterPsbackgroundType uint32

func (r *RegisterPsbackgroundType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPsbackgroundType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPsbackgroundType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPsbackgroundType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPsbackgroundType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPsbackgroundFieldColorShift = 0
	RegisterPsbackgroundFieldColorMask  = 0xffffff
)

// GetColor Background color (in 24bpp format) for any pixels not within the buffer range specified by the PS ULC/LRC
func (r *RegisterPsbackgroundType) GetColor() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPsbackgroundFieldColorMask) >> RegisterPsbackgroundFieldColorShift)
}

// SetColor Background color (in 24bpp format) for any pixels not within the buffer range specified by the PS ULC/LRC
func (r *RegisterPsbackgroundType) SetColor(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPsbackgroundFieldColorMask)|(uint32(value)<<RegisterPsbackgroundFieldColorShift))
}

const (
	RegisterPsbackgroundFieldRsvdShift = 24
	RegisterPsbackgroundFieldRsvdMask  = 0xff000000
)

// GetRsvd Reserved, always set to zero.
func (r *RegisterPsbackgroundType) GetRsvd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPsbackgroundFieldRsvdMask) >> RegisterPsbackgroundFieldRsvdShift)
}

// RegisterPsscaleType PS Scale Factor Register
type RegisterPsscaleType uint32

func (r *RegisterPsscaleType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPsscaleType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPsscaleType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPsscaleType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPsscaleType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPsscaleFieldXscaleShift = 0
	RegisterPsscaleFieldXscaleMask  = 0x7fff
)

// GetXscale This is a two bit integer and 12 bit fractional representation (##
func (r *RegisterPsscaleType) GetXscale() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPsscaleFieldXscaleMask) >> RegisterPsscaleFieldXscaleShift)
}

// SetXscale This is a two bit integer and 12 bit fractional representation (##
func (r *RegisterPsscaleType) SetXscale(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPsscaleFieldXscaleMask)|(uint32(value)<<RegisterPsscaleFieldXscaleShift))
}

const (
	RegisterPsscaleFieldRsvd1Shift = 15
	RegisterPsscaleFieldRsvd1Mask  = 0x8000
)

// GetRsvd1 Reserved, always set to zero.
func (r *RegisterPsscaleType) GetRsvd1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsscaleFieldRsvd1Mask) != 0
}

const (
	RegisterPsscaleFieldYscaleShift = 16
	RegisterPsscaleFieldYscaleMask  = 0x7fff0000
)

// GetYscale This is a two bit integer and 12 bit fractional representation (##
func (r *RegisterPsscaleType) GetYscale() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPsscaleFieldYscaleMask) >> RegisterPsscaleFieldYscaleShift)
}

// SetYscale This is a two bit integer and 12 bit fractional representation (##
func (r *RegisterPsscaleType) SetYscale(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPsscaleFieldYscaleMask)|(uint32(value)<<RegisterPsscaleFieldYscaleShift))
}

const (
	RegisterPsscaleFieldRsvd2Shift = 31
	RegisterPsscaleFieldRsvd2Mask  = 0x80000000
)

// GetRsvd2 Reserved, always set to zero.
func (r *RegisterPsscaleType) GetRsvd2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsscaleFieldRsvd2Mask) != 0
}

// RegisterPsoffsetType PS Scale Offset Register
type RegisterPsoffsetType uint32

func (r *RegisterPsoffsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPsoffsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPsoffsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPsoffsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPsoffsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPsoffsetFieldXoffsetShift = 0
	RegisterPsoffsetFieldXoffsetMask  = 0xfff
)

// GetXoffset This is a 12 bit fractional representation (0
func (r *RegisterPsoffsetType) GetXoffset() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPsoffsetFieldXoffsetMask) >> RegisterPsoffsetFieldXoffsetShift)
}

// SetXoffset This is a 12 bit fractional representation (0
func (r *RegisterPsoffsetType) SetXoffset(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPsoffsetFieldXoffsetMask)|(uint32(value)<<RegisterPsoffsetFieldXoffsetShift))
}

const (
	RegisterPsoffsetFieldRsvd1Shift = 12
	RegisterPsoffsetFieldRsvd1Mask  = 0xf000
)

// GetRsvd1 Reserved, always set to zero.
func (r *RegisterPsoffsetType) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPsoffsetFieldRsvd1Mask) >> RegisterPsoffsetFieldRsvd1Shift)
}

const (
	RegisterPsoffsetFieldYoffsetShift = 16
	RegisterPsoffsetFieldYoffsetMask  = 0xfff0000
)

// GetYoffset This is a 12 bit fractional representation (0
func (r *RegisterPsoffsetType) GetYoffset() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPsoffsetFieldYoffsetMask) >> RegisterPsoffsetFieldYoffsetShift)
}

// SetYoffset This is a 12 bit fractional representation (0
func (r *RegisterPsoffsetType) SetYoffset(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPsoffsetFieldYoffsetMask)|(uint32(value)<<RegisterPsoffsetFieldYoffsetShift))
}

const (
	RegisterPsoffsetFieldRsvd2Shift = 28
	RegisterPsoffsetFieldRsvd2Mask  = 0xf0000000
)

// GetRsvd2 Reserved, always set to zero.
func (r *RegisterPsoffsetType) GetRsvd2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPsoffsetFieldRsvd2Mask) >> RegisterPsoffsetFieldRsvd2Shift)
}

// RegisterPsclrkeylowType PS Color Key Low
type RegisterPsclrkeylowType uint32

func (r *RegisterPsclrkeylowType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPsclrkeylowType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPsclrkeylowType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPsclrkeylowType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPsclrkeylowType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPsclrkeylowFieldPixelShift = 0
	RegisterPsclrkeylowFieldPixelMask  = 0xffffff
)

// GetPixel Low range of color key applied to PS buffer
func (r *RegisterPsclrkeylowType) GetPixel() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPsclrkeylowFieldPixelMask) >> RegisterPsclrkeylowFieldPixelShift)
}

// SetPixel Low range of color key applied to PS buffer
func (r *RegisterPsclrkeylowType) SetPixel(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPsclrkeylowFieldPixelMask)|(uint32(value)<<RegisterPsclrkeylowFieldPixelShift))
}

const (
	RegisterPsclrkeylowFieldRsvd1Shift = 24
	RegisterPsclrkeylowFieldRsvd1Mask  = 0xff000000
)

// GetRsvd1 Reserved, always set to zero.
func (r *RegisterPsclrkeylowType) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPsclrkeylowFieldRsvd1Mask) >> RegisterPsclrkeylowFieldRsvd1Shift)
}

// RegisterPsclrkeyhighType PS Color Key High
type RegisterPsclrkeyhighType uint32

func (r *RegisterPsclrkeyhighType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPsclrkeyhighType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPsclrkeyhighType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPsclrkeyhighType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPsclrkeyhighType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPsclrkeyhighFieldPixelShift = 0
	RegisterPsclrkeyhighFieldPixelMask  = 0xffffff
)

// GetPixel High range of color key applied to PS buffer
func (r *RegisterPsclrkeyhighType) GetPixel() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPsclrkeyhighFieldPixelMask) >> RegisterPsclrkeyhighFieldPixelShift)
}

// SetPixel High range of color key applied to PS buffer
func (r *RegisterPsclrkeyhighType) SetPixel(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPsclrkeyhighFieldPixelMask)|(uint32(value)<<RegisterPsclrkeyhighFieldPixelShift))
}

const (
	RegisterPsclrkeyhighFieldRsvd1Shift = 24
	RegisterPsclrkeyhighFieldRsvd1Mask  = 0xff000000
)

// GetRsvd1 Reserved, always set to zero.
func (r *RegisterPsclrkeyhighType) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPsclrkeyhighFieldRsvd1Mask) >> RegisterPsclrkeyhighFieldRsvd1Shift)
}

// RegisterAsctrlType Alpha Surface Control
type RegisterAsctrlType uint32

func (r *RegisterAsctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAsctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAsctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAsctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAsctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAsctrlFieldRsvd0Shift = 0
	RegisterAsctrlFieldRsvd0Mask  = 0x1
)

// GetRsvd0 Reserved, always set to zero.
func (r *RegisterAsctrlType) GetRsvd0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAsctrlFieldRsvd0Mask) != 0
}

type RegisterAsctrlFieldAlpha_ctrlEnumType uint8

const (
	// RegisterAsctrlFieldAlphactrlEnumEmbedded Indicates that the AS pixel alpha value will be used to blend the AS with PS. The ALPHA field is ignored.
	RegisterAsctrlFieldAlphactrlEnumEmbedded RegisterAsctrlFieldAlpha_ctrlEnumType = 0x0

	// RegisterAsctrlFieldAlphactrlEnumOverride Indicates that the value in the ALPHA field should be used instead of the alpha values present in the input pixels.
	RegisterAsctrlFieldAlphactrlEnumOverride RegisterAsctrlFieldAlpha_ctrlEnumType = 0x1

	// RegisterAsctrlFieldAlphactrlEnumMultiply Indicates that the value in the ALPHA field should be used to scale all pixel alpha values. Each pixel alpha is multiplied by the value in the ALPHA field.
	RegisterAsctrlFieldAlphactrlEnumMultiply RegisterAsctrlFieldAlpha_ctrlEnumType = 0x2

	// RegisterAsctrlFieldAlphactrlEnumRops Enable ROPs. The ROP field indicates an operation to be performed on the alpha surface and PS pixels.
	RegisterAsctrlFieldAlphactrlEnumRops RegisterAsctrlFieldAlpha_ctrlEnumType = 0x3

	RegisterAsctrlFieldAlphactrlShift = 1
	RegisterAsctrlFieldAlphactrlMask  = 0x6
)

// GetAlphactrl Determines how the alpha value is constructed for this alpha surface
func (r *RegisterAsctrlType) GetAlphactrl() RegisterAsctrlFieldAlpha_ctrlEnumType {
	return RegisterAsctrlFieldAlpha_ctrlEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterAsctrlFieldAlphactrlMask) >> RegisterAsctrlFieldAlphactrlShift)
}

// SetAlphactrl Determines how the alpha value is constructed for this alpha surface
func (r *RegisterAsctrlType) SetAlphactrl(value RegisterAsctrlFieldAlpha_ctrlEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAsctrlFieldAlphactrlMask)|(uint32(value)<<RegisterAsctrlFieldAlphactrlShift))
}

const (
	RegisterAsctrlFieldEnablecolorkeyShift = 3
	RegisterAsctrlFieldEnablecolorkeyMask  = 0x8
)

// GetEnablecolorkey Indicates that colorkey functionality is enabled for this alpha surface
func (r *RegisterAsctrlType) GetEnablecolorkey() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAsctrlFieldEnablecolorkeyMask) != 0
}

// SetEnablecolorkey Indicates that colorkey functionality is enabled for this alpha surface
func (r *RegisterAsctrlType) SetEnablecolorkey(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAsctrlFieldEnablecolorkeyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAsctrlFieldEnablecolorkeyMask)
	}
}

type RegisterAsctrlFieldFormatEnumType uint8

const (
	// RegisterAsctrlFieldFormatEnumArgb8888 32-bit pixels with alpha
	RegisterAsctrlFieldFormatEnumArgb8888 RegisterAsctrlFieldFormatEnumType = 0x0

	// RegisterAsctrlFieldFormatEnumRgb888 32-bit pixels without alpha (unpacked 24-bit format)
	RegisterAsctrlFieldFormatEnumRgb888 RegisterAsctrlFieldFormatEnumType = 0x4

	// RegisterAsctrlFieldFormatEnumArgb1555 16-bit pixels with alpha
	RegisterAsctrlFieldFormatEnumArgb1555 RegisterAsctrlFieldFormatEnumType = 0x8

	// RegisterAsctrlFieldFormatEnumArgb4444 16-bit pixels with alpha
	RegisterAsctrlFieldFormatEnumArgb4444 RegisterAsctrlFieldFormatEnumType = 0x9

	// RegisterAsctrlFieldFormatEnumRgb555 16-bit pixels without alpha
	RegisterAsctrlFieldFormatEnumRgb555 RegisterAsctrlFieldFormatEnumType = 0xc

	// RegisterAsctrlFieldFormatEnumRgb444 16-bit pixels without alpha
	RegisterAsctrlFieldFormatEnumRgb444 RegisterAsctrlFieldFormatEnumType = 0xd

	// RegisterAsctrlFieldFormatEnumRgb565 16-bit pixels without alpha
	RegisterAsctrlFieldFormatEnumRgb565 RegisterAsctrlFieldFormatEnumType = 0xe

	RegisterAsctrlFieldFormatShift = 4
	RegisterAsctrlFieldFormatMask  = 0xf0
)

// GetFormat Indicates the input buffer format for AS.
func (r *RegisterAsctrlType) GetFormat() RegisterAsctrlFieldFormatEnumType {
	return RegisterAsctrlFieldFormatEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterAsctrlFieldFormatMask) >> RegisterAsctrlFieldFormatShift)
}

// SetFormat Indicates the input buffer format for AS.
func (r *RegisterAsctrlType) SetFormat(value RegisterAsctrlFieldFormatEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAsctrlFieldFormatMask)|(uint32(value)<<RegisterAsctrlFieldFormatShift))
}

const (
	RegisterAsctrlFieldAlphaShift = 8
	RegisterAsctrlFieldAlphaMask  = 0xff00
)

// GetAlpha Alpha modifier used when the ALPHA_MULTIPLY or ALPHA_OVERRIDE values are programmed in PXP_AS_CTRL[ALPHA_CTRL]
func (r *RegisterAsctrlType) GetAlpha() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAsctrlFieldAlphaMask) >> RegisterAsctrlFieldAlphaShift)
}

// SetAlpha Alpha modifier used when the ALPHA_MULTIPLY or ALPHA_OVERRIDE values are programmed in PXP_AS_CTRL[ALPHA_CTRL]
func (r *RegisterAsctrlType) SetAlpha(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAsctrlFieldAlphaMask)|(uint32(value)<<RegisterAsctrlFieldAlphaShift))
}

type RegisterAsctrlFieldRopEnumType uint8

const (
	// RegisterAsctrlFieldRopEnumMaskas AS AND PS
	RegisterAsctrlFieldRopEnumMaskas RegisterAsctrlFieldRopEnumType = 0x0

	// RegisterAsctrlFieldRopEnumMasknotas nAS AND PS
	RegisterAsctrlFieldRopEnumMasknotas RegisterAsctrlFieldRopEnumType = 0x1

	// RegisterAsctrlFieldRopEnumMaskasnot AS AND nPS
	RegisterAsctrlFieldRopEnumMaskasnot RegisterAsctrlFieldRopEnumType = 0x2

	// RegisterAsctrlFieldRopEnumMergeas AS OR PS
	RegisterAsctrlFieldRopEnumMergeas RegisterAsctrlFieldRopEnumType = 0x3

	// RegisterAsctrlFieldRopEnumMergenotas nAS OR PS
	RegisterAsctrlFieldRopEnumMergenotas RegisterAsctrlFieldRopEnumType = 0x4

	// RegisterAsctrlFieldRopEnumMergeasnot AS OR nPS
	RegisterAsctrlFieldRopEnumMergeasnot RegisterAsctrlFieldRopEnumType = 0x5

	// RegisterAsctrlFieldRopEnumNotcopyas nAS
	RegisterAsctrlFieldRopEnumNotcopyas RegisterAsctrlFieldRopEnumType = 0x6

	// RegisterAsctrlFieldRopEnumNot nPS
	RegisterAsctrlFieldRopEnumNot RegisterAsctrlFieldRopEnumType = 0x7

	// RegisterAsctrlFieldRopEnumNotmaskas AS NAND PS
	RegisterAsctrlFieldRopEnumNotmaskas RegisterAsctrlFieldRopEnumType = 0x8

	// RegisterAsctrlFieldRopEnumNotmergeas AS NOR PS
	RegisterAsctrlFieldRopEnumNotmergeas RegisterAsctrlFieldRopEnumType = 0x9

	// RegisterAsctrlFieldRopEnumXoras AS XOR PS
	RegisterAsctrlFieldRopEnumXoras RegisterAsctrlFieldRopEnumType = 0xa

	// RegisterAsctrlFieldRopEnumNotxoras AS XNOR PS
	RegisterAsctrlFieldRopEnumNotxoras RegisterAsctrlFieldRopEnumType = 0xb

	RegisterAsctrlFieldRopShift = 16
	RegisterAsctrlFieldRopMask  = 0xf0000
)

// GetRop Indicates a raster operation to perform when enabled
func (r *RegisterAsctrlType) GetRop() RegisterAsctrlFieldRopEnumType {
	return RegisterAsctrlFieldRopEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterAsctrlFieldRopMask) >> RegisterAsctrlFieldRopShift)
}

// SetRop Indicates a raster operation to perform when enabled
func (r *RegisterAsctrlType) SetRop(value RegisterAsctrlFieldRopEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAsctrlFieldRopMask)|(uint32(value)<<RegisterAsctrlFieldRopShift))
}

const (
	RegisterAsctrlFieldAlphainvertShift = 20
	RegisterAsctrlFieldAlphainvertMask  = 0x100000
)

// GetAlphainvert Setting this bit to logic 0 will not alter the alpha value
func (r *RegisterAsctrlType) GetAlphainvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAsctrlFieldAlphainvertMask) != 0
}

// SetAlphainvert Setting this bit to logic 0 will not alter the alpha value
func (r *RegisterAsctrlType) SetAlphainvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAsctrlFieldAlphainvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAsctrlFieldAlphainvertMask)
	}
}

const (
	RegisterAsctrlFieldRsvd1Shift = 21
	RegisterAsctrlFieldRsvd1Mask  = 0xffe00000
)

// GetRsvd1 Reserved, always set to zero.
func (r *RegisterAsctrlType) GetRsvd1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAsctrlFieldRsvd1Mask) >> RegisterAsctrlFieldRsvd1Shift)
}

// RegisterAsbufType Alpha Surface Buffer Pointer
type RegisterAsbufType uint32

func (r *RegisterAsbufType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAsbufType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAsbufType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAsbufType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAsbufType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAsbufFieldAddrShift = 0
	RegisterAsbufFieldAddrMask  = 0xffffffff
)

// GetAddr Address pointer for the alpha surface 0 buffer.
func (r *RegisterAsbufType) GetAddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAsbufFieldAddrMask) >> RegisterAsbufFieldAddrShift)
}

// SetAddr Address pointer for the alpha surface 0 buffer.
func (r *RegisterAsbufType) SetAddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAsbufFieldAddrMask)|(uint32(value)<<RegisterAsbufFieldAddrShift))
}

// RegisterAspitchType Alpha Surface Pitch
type RegisterAspitchType uint32

func (r *RegisterAspitchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAspitchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAspitchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAspitchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAspitchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAspitchFieldPitchShift = 0
	RegisterAspitchFieldPitchMask  = 0xffff
)

// GetPitch Indicates the number of bytes in memory between two vertically adjacent pixels.
func (r *RegisterAspitchType) GetPitch() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAspitchFieldPitchMask) >> RegisterAspitchFieldPitchShift)
}

// SetPitch Indicates the number of bytes in memory between two vertically adjacent pixels.
func (r *RegisterAspitchType) SetPitch(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAspitchFieldPitchMask)|(uint32(value)<<RegisterAspitchFieldPitchShift))
}

const (
	RegisterAspitchFieldRsvdShift = 16
	RegisterAspitchFieldRsvdMask  = 0xffff0000
)

// GetRsvd Reserved, always set to zero.
func (r *RegisterAspitchType) GetRsvd() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAspitchFieldRsvdMask) >> RegisterAspitchFieldRsvdShift)
}

// RegisterAsclrkeylowType Overlay Color Key Low
type RegisterAsclrkeylowType uint32

func (r *RegisterAsclrkeylowType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAsclrkeylowType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAsclrkeylowType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAsclrkeylowType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAsclrkeylowType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAsclrkeylowFieldPixelShift = 0
	RegisterAsclrkeylowFieldPixelMask  = 0xffffff
)

// GetPixel Low range of RGB color key applied to AS buffer. Each overlay has an independent colorkey enable.
func (r *RegisterAsclrkeylowType) GetPixel() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAsclrkeylowFieldPixelMask) >> RegisterAsclrkeylowFieldPixelShift)
}

// SetPixel Low range of RGB color key applied to AS buffer. Each overlay has an independent colorkey enable.
func (r *RegisterAsclrkeylowType) SetPixel(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAsclrkeylowFieldPixelMask)|(uint32(value)<<RegisterAsclrkeylowFieldPixelShift))
}

const (
	RegisterAsclrkeylowFieldRsvd1Shift = 24
	RegisterAsclrkeylowFieldRsvd1Mask  = 0xff000000
)

// GetRsvd1 Reserved, always set to zero.
func (r *RegisterAsclrkeylowType) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAsclrkeylowFieldRsvd1Mask) >> RegisterAsclrkeylowFieldRsvd1Shift)
}

// RegisterAsclrkeyhighType Overlay Color Key High
type RegisterAsclrkeyhighType uint32

func (r *RegisterAsclrkeyhighType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAsclrkeyhighType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAsclrkeyhighType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAsclrkeyhighType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAsclrkeyhighType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAsclrkeyhighFieldPixelShift = 0
	RegisterAsclrkeyhighFieldPixelMask  = 0xffffff
)

// GetPixel High range of RGB color key applied to AS buffer. Each overlay has an independent colorkey enable.
func (r *RegisterAsclrkeyhighType) GetPixel() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAsclrkeyhighFieldPixelMask) >> RegisterAsclrkeyhighFieldPixelShift)
}

// SetPixel High range of RGB color key applied to AS buffer. Each overlay has an independent colorkey enable.
func (r *RegisterAsclrkeyhighType) SetPixel(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAsclrkeyhighFieldPixelMask)|(uint32(value)<<RegisterAsclrkeyhighFieldPixelShift))
}

const (
	RegisterAsclrkeyhighFieldRsvd1Shift = 24
	RegisterAsclrkeyhighFieldRsvd1Mask  = 0xff000000
)

// GetRsvd1 Reserved, always set to zero.
func (r *RegisterAsclrkeyhighType) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAsclrkeyhighFieldRsvd1Mask) >> RegisterAsclrkeyhighFieldRsvd1Shift)
}

// RegisterCsc1coef0Type Color Space Conversion Coefficient Register 0
type RegisterCsc1coef0Type uint32

func (r *RegisterCsc1coef0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCsc1coef0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCsc1coef0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCsc1coef0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCsc1coef0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCsc1coef0FieldYoffsetShift = 0
	RegisterCsc1coef0FieldYoffsetMask  = 0x1ff
)

// GetYoffset Two's compliment amplitude offset implicit in the Y data
func (r *RegisterCsc1coef0Type) GetYoffset() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCsc1coef0FieldYoffsetMask) >> RegisterCsc1coef0FieldYoffsetShift)
}

// SetYoffset Two's compliment amplitude offset implicit in the Y data
func (r *RegisterCsc1coef0Type) SetYoffset(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsc1coef0FieldYoffsetMask)|(uint32(value)<<RegisterCsc1coef0FieldYoffsetShift))
}

const (
	RegisterCsc1coef0FieldUvoffsetShift = 9
	RegisterCsc1coef0FieldUvoffsetMask  = 0x3fe00
)

// GetUvoffset Two's compliment phase offset implicit for CbCr data
func (r *RegisterCsc1coef0Type) GetUvoffset() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCsc1coef0FieldUvoffsetMask) >> RegisterCsc1coef0FieldUvoffsetShift)
}

// SetUvoffset Two's compliment phase offset implicit for CbCr data
func (r *RegisterCsc1coef0Type) SetUvoffset(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsc1coef0FieldUvoffsetMask)|(uint32(value)<<RegisterCsc1coef0FieldUvoffsetShift))
}

const (
	RegisterCsc1coef0FieldC0Shift = 18
	RegisterCsc1coef0FieldC0Mask  = 0x1ffc0000
)

// GetC0 Two's compliment Y multiplier coefficient. YUV=0x100 (1.000) YCbCr=0x12A (1.164)
func (r *RegisterCsc1coef0Type) GetC0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCsc1coef0FieldC0Mask) >> RegisterCsc1coef0FieldC0Shift)
}

// SetC0 Two's compliment Y multiplier coefficient. YUV=0x100 (1.000) YCbCr=0x12A (1.164)
func (r *RegisterCsc1coef0Type) SetC0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsc1coef0FieldC0Mask)|(uint32(value)<<RegisterCsc1coef0FieldC0Shift))
}

const (
	RegisterCsc1coef0FieldRsvd1Shift = 29
	RegisterCsc1coef0FieldRsvd1Mask  = 0x20000000
)

// GetRsvd1 Reserved, always set to zero.
func (r *RegisterCsc1coef0Type) GetRsvd1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsc1coef0FieldRsvd1Mask) != 0
}

const (
	RegisterCsc1coef0FieldBypassShift = 30
	RegisterCsc1coef0FieldBypassMask  = 0x40000000
)

// GetBypass Bypass the CSC unit in the scaling engine
func (r *RegisterCsc1coef0Type) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsc1coef0FieldBypassMask) != 0
}

// SetBypass Bypass the CSC unit in the scaling engine
func (r *RegisterCsc1coef0Type) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsc1coef0FieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsc1coef0FieldBypassMask)
	}
}

const (
	RegisterCsc1coef0FieldYcbcrmodeShift = 31
	RegisterCsc1coef0FieldYcbcrmodeMask  = 0x80000000
)

// GetYcbcrmode Set to 1 when performing YCbCr conversion to RGB
func (r *RegisterCsc1coef0Type) GetYcbcrmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCsc1coef0FieldYcbcrmodeMask) != 0
}

// SetYcbcrmode Set to 1 when performing YCbCr conversion to RGB
func (r *RegisterCsc1coef0Type) SetYcbcrmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCsc1coef0FieldYcbcrmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCsc1coef0FieldYcbcrmodeMask)
	}
}

// RegisterCsc1coef1Type Color Space Conversion Coefficient Register 1
type RegisterCsc1coef1Type uint32

func (r *RegisterCsc1coef1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCsc1coef1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCsc1coef1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCsc1coef1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCsc1coef1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCsc1coef1FieldC4Shift = 0
	RegisterCsc1coef1FieldC4Mask  = 0x7ff
)

// GetC4 Two's compliment Blue U/Cb multiplier coefficient. YUV=0x208 (2.032) YCbCr=0x204 (2.017)
func (r *RegisterCsc1coef1Type) GetC4() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCsc1coef1FieldC4Mask) >> RegisterCsc1coef1FieldC4Shift)
}

// SetC4 Two's compliment Blue U/Cb multiplier coefficient. YUV=0x208 (2.032) YCbCr=0x204 (2.017)
func (r *RegisterCsc1coef1Type) SetC4(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsc1coef1FieldC4Mask)|(uint32(value)<<RegisterCsc1coef1FieldC4Shift))
}

const (
	RegisterCsc1coef1FieldRsvd0Shift = 11
	RegisterCsc1coef1FieldRsvd0Mask  = 0xf800
)

// GetRsvd0 Reserved, always set to zero.
func (r *RegisterCsc1coef1Type) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCsc1coef1FieldRsvd0Mask) >> RegisterCsc1coef1FieldRsvd0Shift)
}

const (
	RegisterCsc1coef1FieldC1Shift = 16
	RegisterCsc1coef1FieldC1Mask  = 0x7ff0000
)

// GetC1 Two's compliment Red V/Cr multiplier coefficient. YUV=0x123 (1.140) YCbCr=0x198 (1.596)
func (r *RegisterCsc1coef1Type) GetC1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCsc1coef1FieldC1Mask) >> RegisterCsc1coef1FieldC1Shift)
}

// SetC1 Two's compliment Red V/Cr multiplier coefficient. YUV=0x123 (1.140) YCbCr=0x198 (1.596)
func (r *RegisterCsc1coef1Type) SetC1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsc1coef1FieldC1Mask)|(uint32(value)<<RegisterCsc1coef1FieldC1Shift))
}

const (
	RegisterCsc1coef1FieldRsvd1Shift = 27
	RegisterCsc1coef1FieldRsvd1Mask  = 0xf8000000
)

// GetRsvd1 Reserved, always set to zero.
func (r *RegisterCsc1coef1Type) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCsc1coef1FieldRsvd1Mask) >> RegisterCsc1coef1FieldRsvd1Shift)
}

// RegisterCsc1coef2Type Color Space Conversion Coefficient Register 2
type RegisterCsc1coef2Type uint32

func (r *RegisterCsc1coef2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCsc1coef2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCsc1coef2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCsc1coef2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCsc1coef2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCsc1coef2FieldC3Shift = 0
	RegisterCsc1coef2FieldC3Mask  = 0x7ff
)

// GetC3 Two's complement Green U/Cb multiplier coefficient. YUV=0x79C (-0.394) YCbCr=0x79C (-0.392)
func (r *RegisterCsc1coef2Type) GetC3() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCsc1coef2FieldC3Mask) >> RegisterCsc1coef2FieldC3Shift)
}

// SetC3 Two's complement Green U/Cb multiplier coefficient. YUV=0x79C (-0.394) YCbCr=0x79C (-0.392)
func (r *RegisterCsc1coef2Type) SetC3(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsc1coef2FieldC3Mask)|(uint32(value)<<RegisterCsc1coef2FieldC3Shift))
}

const (
	RegisterCsc1coef2FieldRsvd0Shift = 11
	RegisterCsc1coef2FieldRsvd0Mask  = 0xf800
)

// GetRsvd0 Reserved, always set to zero.
func (r *RegisterCsc1coef2Type) GetRsvd0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCsc1coef2FieldRsvd0Mask) >> RegisterCsc1coef2FieldRsvd0Shift)
}

const (
	RegisterCsc1coef2FieldC2Shift = 16
	RegisterCsc1coef2FieldC2Mask  = 0x7ff0000
)

// GetC2 Two's complement Green V/Cr multiplier coefficient. YUV=0x76B (-0.581) YCbCr=0x730 (-0.813)
func (r *RegisterCsc1coef2Type) GetC2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCsc1coef2FieldC2Mask) >> RegisterCsc1coef2FieldC2Shift)
}

// SetC2 Two's complement Green V/Cr multiplier coefficient. YUV=0x76B (-0.581) YCbCr=0x730 (-0.813)
func (r *RegisterCsc1coef2Type) SetC2(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCsc1coef2FieldC2Mask)|(uint32(value)<<RegisterCsc1coef2FieldC2Shift))
}

const (
	RegisterCsc1coef2FieldRsvd1Shift = 27
	RegisterCsc1coef2FieldRsvd1Mask  = 0xf8000000
)

// GetRsvd1 Reserved, always set to zero.
func (r *RegisterCsc1coef2Type) GetRsvd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCsc1coef2FieldRsvd1Mask) >> RegisterCsc1coef2FieldRsvd1Shift)
}

// RegisterPowerType PXP Power Control Register
type RegisterPowerType uint32

func (r *RegisterPowerType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPowerType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPowerType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPowerType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPowerType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPowerFieldRot_mem_lp_stateEnumType uint8

const (
	// RegisterPowerFieldRotmemlpstateEnumNone Memory is not in low power state.
	RegisterPowerFieldRotmemlpstateEnumNone RegisterPowerFieldRot_mem_lp_stateEnumType = 0x0

	// RegisterPowerFieldRotmemlpstateEnumLs Light Sleep Mode. Low leakage mode, maintain memory contents.
	RegisterPowerFieldRotmemlpstateEnumLs RegisterPowerFieldRot_mem_lp_stateEnumType = 0x1

	// RegisterPowerFieldRotmemlpstateEnumDs Deep Sleep Mode. Low leakage mode, maintain memory contents.
	RegisterPowerFieldRotmemlpstateEnumDs RegisterPowerFieldRot_mem_lp_stateEnumType = 0x2

	// RegisterPowerFieldRotmemlpstateEnumSd Shut Down Mode. Shut Down periphery and core, no memory retention.
	RegisterPowerFieldRotmemlpstateEnumSd RegisterPowerFieldRot_mem_lp_stateEnumType = 0x4

	RegisterPowerFieldRotmemlpstateShift = 9
	RegisterPowerFieldRotmemlpstateMask  = 0xe00
)

// GetRotmemlpstate Select the low power state of the ROT memory.
func (r *RegisterPowerType) GetRotmemlpstate() RegisterPowerFieldRot_mem_lp_stateEnumType {
	return RegisterPowerFieldRot_mem_lp_stateEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldRotmemlpstateMask) >> RegisterPowerFieldRotmemlpstateShift)
}

// SetRotmemlpstate Select the low power state of the ROT memory.
func (r *RegisterPowerType) SetRotmemlpstate(value RegisterPowerFieldRot_mem_lp_stateEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldRotmemlpstateMask)|(uint32(value)<<RegisterPowerFieldRotmemlpstateShift))
}

const (
	RegisterPowerFieldCtrlShift = 12
	RegisterPowerFieldCtrlMask  = 0xfffff000
)

// GetCtrl Power control for the PXP.
func (r *RegisterPowerType) GetCtrl() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPowerFieldCtrlMask) >> RegisterPowerFieldCtrlShift)
}

// SetCtrl Power control for the PXP.
func (r *RegisterPowerType) SetCtrl(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPowerFieldCtrlMask)|(uint32(value)<<RegisterPowerFieldCtrlShift))
}

// RegisterNextType Next Frame Pointer
type RegisterNextType uint32

func (r *RegisterNextType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNextType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNextType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNextType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNextType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNextFieldEnabledShift = 0
	RegisterNextFieldEnabledMask  = 0x1
)

// GetEnabled Indicates that the "next frame" functionality has been enabled
func (r *RegisterNextType) GetEnabled() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNextFieldEnabledMask) != 0
}

const (
	RegisterNextFieldRsvdShift = 1
	RegisterNextFieldRsvdMask  = 0x2
)

// GetRsvd Reserved, always set to zero.
func (r *RegisterNextType) GetRsvd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNextFieldRsvdMask) != 0
}

const (
	RegisterNextFieldPointerShift = 2
	RegisterNextFieldPointerMask  = 0xfffffffc
)

// GetPointer A pointer to a data structure containing register values to be used when processing the next frame
func (r *RegisterNextType) GetPointer() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterNextFieldPointerMask) >> RegisterNextFieldPointerShift)
}

// SetPointer A pointer to a data structure containing register values to be used when processing the next frame
func (r *RegisterNextType) SetPointer(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNextFieldPointerMask)|(uint32(value)<<RegisterNextFieldPointerShift))
}

// RegisterPorterduffctrlType PXP Alpha Engine A Control Register.
type RegisterPorterduffctrlType uint32

func (r *RegisterPorterduffctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPorterduffctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPorterduffctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPorterduffctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPorterduffctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPorterduffctrlFieldPoterduffenableShift = 0
	RegisterPorterduffctrlFieldPoterduffenableMask  = 0x1
)

// GetPoterduffenable poter_duff enable
func (r *RegisterPorterduffctrlType) GetPoterduffenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPorterduffctrlFieldPoterduffenableMask) != 0
}

// SetPoterduffenable poter_duff enable
func (r *RegisterPorterduffctrlType) SetPoterduffenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPorterduffctrlFieldPoterduffenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPorterduffctrlFieldPoterduffenableMask)
	}
}

const (
	RegisterPorterduffctrlFieldS0s1factormodeShift = 1
	RegisterPorterduffctrlFieldS0s1factormodeMask  = 0x6
)

// GetS0s1factormode s0 to s1 factor mode
func (r *RegisterPorterduffctrlType) GetS0s1factormode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPorterduffctrlFieldS0s1factormodeMask) >> RegisterPorterduffctrlFieldS0s1factormodeShift)
}

// SetS0s1factormode s0 to s1 factor mode
func (r *RegisterPorterduffctrlType) SetS0s1factormode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPorterduffctrlFieldS0s1factormodeMask)|(uint32(value)<<RegisterPorterduffctrlFieldS0s1factormodeShift))
}

const (
	RegisterPorterduffctrlFieldS0globalalphamodeShift = 3
	RegisterPorterduffctrlFieldS0globalalphamodeMask  = 0x18
)

// GetS0globalalphamode s0 global alpha mode
func (r *RegisterPorterduffctrlType) GetS0globalalphamode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPorterduffctrlFieldS0globalalphamodeMask) >> RegisterPorterduffctrlFieldS0globalalphamodeShift)
}

// SetS0globalalphamode s0 global alpha mode
func (r *RegisterPorterduffctrlType) SetS0globalalphamode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPorterduffctrlFieldS0globalalphamodeMask)|(uint32(value)<<RegisterPorterduffctrlFieldS0globalalphamodeShift))
}

const (
	RegisterPorterduffctrlFieldS0alphamodeShift = 5
	RegisterPorterduffctrlFieldS0alphamodeMask  = 0x20
)

// GetS0alphamode s0 alpha mode
func (r *RegisterPorterduffctrlType) GetS0alphamode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPorterduffctrlFieldS0alphamodeMask) != 0
}

// SetS0alphamode s0 alpha mode
func (r *RegisterPorterduffctrlType) SetS0alphamode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPorterduffctrlFieldS0alphamodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPorterduffctrlFieldS0alphamodeMask)
	}
}

const (
	RegisterPorterduffctrlFieldS0colormodeShift = 6
	RegisterPorterduffctrlFieldS0colormodeMask  = 0x40
)

// GetS0colormode s0 color mode
func (r *RegisterPorterduffctrlType) GetS0colormode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPorterduffctrlFieldS0colormodeMask) != 0
}

// SetS0colormode s0 color mode
func (r *RegisterPorterduffctrlType) SetS0colormode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPorterduffctrlFieldS0colormodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPorterduffctrlFieldS0colormodeMask)
	}
}

const (
	RegisterPorterduffctrlFieldS1s0factormodeShift = 8
	RegisterPorterduffctrlFieldS1s0factormodeMask  = 0x300
)

// GetS1s0factormode s1 to s0 factor mode
func (r *RegisterPorterduffctrlType) GetS1s0factormode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPorterduffctrlFieldS1s0factormodeMask) >> RegisterPorterduffctrlFieldS1s0factormodeShift)
}

// SetS1s0factormode s1 to s0 factor mode
func (r *RegisterPorterduffctrlType) SetS1s0factormode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPorterduffctrlFieldS1s0factormodeMask)|(uint32(value)<<RegisterPorterduffctrlFieldS1s0factormodeShift))
}

const (
	RegisterPorterduffctrlFieldS1globalalphamodeShift = 10
	RegisterPorterduffctrlFieldS1globalalphamodeMask  = 0xc00
)

// GetS1globalalphamode s1 global alpha mode
func (r *RegisterPorterduffctrlType) GetS1globalalphamode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPorterduffctrlFieldS1globalalphamodeMask) >> RegisterPorterduffctrlFieldS1globalalphamodeShift)
}

// SetS1globalalphamode s1 global alpha mode
func (r *RegisterPorterduffctrlType) SetS1globalalphamode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPorterduffctrlFieldS1globalalphamodeMask)|(uint32(value)<<RegisterPorterduffctrlFieldS1globalalphamodeShift))
}

const (
	RegisterPorterduffctrlFieldS1alphamodeShift = 12
	RegisterPorterduffctrlFieldS1alphamodeMask  = 0x1000
)

// GetS1alphamode s1 alpha mode
func (r *RegisterPorterduffctrlType) GetS1alphamode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPorterduffctrlFieldS1alphamodeMask) != 0
}

// SetS1alphamode s1 alpha mode
func (r *RegisterPorterduffctrlType) SetS1alphamode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPorterduffctrlFieldS1alphamodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPorterduffctrlFieldS1alphamodeMask)
	}
}

const (
	RegisterPorterduffctrlFieldS1colormodeShift = 13
	RegisterPorterduffctrlFieldS1colormodeMask  = 0x2000
)

// GetS1colormode s1 color mode
func (r *RegisterPorterduffctrlType) GetS1colormode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPorterduffctrlFieldS1colormodeMask) != 0
}

// SetS1colormode s1 color mode
func (r *RegisterPorterduffctrlType) SetS1colormode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPorterduffctrlFieldS1colormodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPorterduffctrlFieldS1colormodeMask)
	}
}

const (
	RegisterPorterduffctrlFieldS0globalalphaShift = 16
	RegisterPorterduffctrlFieldS0globalalphaMask  = 0xff0000
)

// GetS0globalalpha s0 global alpha
func (r *RegisterPorterduffctrlType) GetS0globalalpha() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPorterduffctrlFieldS0globalalphaMask) >> RegisterPorterduffctrlFieldS0globalalphaShift)
}

// SetS0globalalpha s0 global alpha
func (r *RegisterPorterduffctrlType) SetS0globalalpha(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPorterduffctrlFieldS0globalalphaMask)|(uint32(value)<<RegisterPorterduffctrlFieldS0globalalphaShift))
}

const (
	RegisterPorterduffctrlFieldS1globalalphaShift = 24
	RegisterPorterduffctrlFieldS1globalalphaMask  = 0xff000000
)

// GetS1globalalpha s1 global alpha
func (r *RegisterPorterduffctrlType) GetS1globalalpha() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPorterduffctrlFieldS1globalalphaMask) >> RegisterPorterduffctrlFieldS1globalalphaShift)
}

// SetS1globalalpha s1 global alpha
func (r *RegisterPorterduffctrlType) SetS1globalalpha(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPorterduffctrlFieldS1globalalphaMask)|(uint32(value)<<RegisterPorterduffctrlFieldS1globalalphaShift))
}
