//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package dcp

import (
	"unsafe"
	"volatile"
)

var (
	Dcp = (*_dcp)(unsafe.Pointer(uintptr(0x402fc000)))
)

type _dcp struct {
	Ctrl           RegisterCtrlType
	Ctrlset        RegisterCtrlsetType
	Ctrlclr        RegisterCtrlclrType
	Ctrltog        RegisterCtrltogType
	Stat           RegisterStatType
	Statset        RegisterStatsetType
	Statclr        RegisterStatclrType
	Stattog        RegisterStattogType
	Channelctrl    RegisterChannelctrlType
	Channelctrlset RegisterChannelctrlsetType
	Channelctrlclr RegisterChannelctrlclrType
	Channelctrltog RegisterChannelctrltogType
	Capability0    RegisterCapability0Type
	_              [12]byte
	Capability1    RegisterCapability1Type
	_              [12]byte
	Context        RegisterContextType
	_              [12]byte
	Key            RegisterKeyType
	_              [12]byte
	Keydata        RegisterKeydataType
	_              [12]byte
	Packet0        RegisterPacket0Type
	_              [12]byte
	Packet1        RegisterPacket1Type
	_              [12]byte
	Packet2        RegisterPacket2Type
	_              [12]byte
	Packet3        RegisterPacket3Type
	_              [12]byte
	Packet4        RegisterPacket4Type
	_              [12]byte
	Packet5        RegisterPacket5Type
	_              [12]byte
	Packet6        RegisterPacket6Type
	_              [28]byte
	Ch0cmdptr      RegisterCh0cmdptrType
	_              [12]byte
	Ch0sema        RegisterCh0semaType
	_              [12]byte
	Ch0stat        RegisterCh0statType
	Ch0statset     RegisterCh0statsetType
	Ch0statclr     RegisterCh0statclrType
	Ch0stattog     RegisterCh0stattogType
	Ch0opts        RegisterCh0optsType
	Ch0optsset     RegisterCh0optssetType
	Ch0optsclr     RegisterCh0optsclrType
	Ch0optstog     RegisterCh0optstogType
	Ch1cmdptr      RegisterCh1cmdptrType
	_              [12]byte
	Ch1sema        RegisterCh1semaType
	_              [12]byte
	Ch1stat        RegisterCh1statType
	Ch1statset     RegisterCh1statsetType
	Ch1statclr     RegisterCh1statclrType
	Ch1stattog     RegisterCh1stattogType
	Ch1opts        RegisterCh1optsType
	Ch1optsset     RegisterCh1optssetType
	Ch1optsclr     RegisterCh1optsclrType
	Ch1optstog     RegisterCh1optstogType
	Ch2cmdptr      RegisterCh2cmdptrType
	_              [12]byte
	Ch2sema        RegisterCh2semaType
	_              [12]byte
	Ch2stat        RegisterCh2statType
	Ch2statset     RegisterCh2statsetType
	Ch2statclr     RegisterCh2statclrType
	Ch2stattog     RegisterCh2stattogType
	Ch2opts        RegisterCh2optsType
	Ch2optsset     RegisterCh2optssetType
	Ch2optsclr     RegisterCh2optsclrType
	Ch2optstog     RegisterCh2optstogType
	Ch3cmdptr      RegisterCh3cmdptrType
	_              [12]byte
	Ch3sema        RegisterCh3semaType
	_              [12]byte
	Ch3stat        RegisterCh3statType
	Ch3statset     RegisterCh3statsetType
	Ch3statclr     RegisterCh3statclrType
	Ch3stattog     RegisterCh3stattogType
	Ch3opts        RegisterCh3optsType
	Ch3optsset     RegisterCh3optssetType
	Ch3optsclr     RegisterCh3optsclrType
	Ch3optstog     RegisterCh3optstogType
	_              [512]byte
	Dbgselect      RegisterDbgselectType
	_              [12]byte
	Dbgdata        RegisterDbgdataType
	_              [12]byte
	Pagetable      RegisterPagetableType
	_              [12]byte
	Version        RegisterVersionType
}

// RegisterCtrlType DCP control register 0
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

type RegisterCtrlFieldChannel_interrupt_enableEnumType uint8

const (
	// RegisterCtrlFieldChannelinterruptenableEnumCh0 CH0
	RegisterCtrlFieldChannelinterruptenableEnumCh0 RegisterCtrlFieldChannel_interrupt_enableEnumType = 0x1

	// RegisterCtrlFieldChannelinterruptenableEnumCh1 CH1
	RegisterCtrlFieldChannelinterruptenableEnumCh1 RegisterCtrlFieldChannel_interrupt_enableEnumType = 0x2

	// RegisterCtrlFieldChannelinterruptenableEnumCh2 CH2
	RegisterCtrlFieldChannelinterruptenableEnumCh2 RegisterCtrlFieldChannel_interrupt_enableEnumType = 0x4

	// RegisterCtrlFieldChannelinterruptenableEnumCh3 CH3
	RegisterCtrlFieldChannelinterruptenableEnumCh3 RegisterCtrlFieldChannel_interrupt_enableEnumType = 0x8

	RegisterCtrlFieldChannelinterruptenableShift = 0
	RegisterCtrlFieldChannelinterruptenableMask  = 0xff
)

// GetChannelinterruptenable Per-channel interrupt enable bit
func (r *RegisterCtrlType) GetChannelinterruptenable() RegisterCtrlFieldChannel_interrupt_enableEnumType {
	return RegisterCtrlFieldChannel_interrupt_enableEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldChannelinterruptenableMask) >> RegisterCtrlFieldChannelinterruptenableShift)
}

// SetChannelinterruptenable Per-channel interrupt enable bit
func (r *RegisterCtrlType) SetChannelinterruptenable(value RegisterCtrlFieldChannel_interrupt_enableEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldChannelinterruptenableMask)|(uint32(value)<<RegisterCtrlFieldChannelinterruptenableShift))
}

const (
	RegisterCtrlFieldEnablecontextswitchingShift = 21
	RegisterCtrlFieldEnablecontextswitchingMask  = 0x200000
)

// GetEnablecontextswitching Enable automatic context switching for the channels
func (r *RegisterCtrlType) GetEnablecontextswitching() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldEnablecontextswitchingMask) != 0
}

// SetEnablecontextswitching Enable automatic context switching for the channels
func (r *RegisterCtrlType) SetEnablecontextswitching(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldEnablecontextswitchingMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldEnablecontextswitchingMask)
	}
}

const (
	RegisterCtrlFieldEnablecontextcachingShift = 22
	RegisterCtrlFieldEnablecontextcachingMask  = 0x400000
)

// GetEnablecontextcaching The software must set this bit to enable the caching of contexts between the operations
func (r *RegisterCtrlType) GetEnablecontextcaching() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldEnablecontextcachingMask) != 0
}

// SetEnablecontextcaching The software must set this bit to enable the caching of contexts between the operations
func (r *RegisterCtrlType) SetEnablecontextcaching(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldEnablecontextcachingMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldEnablecontextcachingMask)
	}
}

const (
	RegisterCtrlFieldGatherresidualwritesShift = 23
	RegisterCtrlFieldGatherresidualwritesMask  = 0x800000
)

// GetGatherresidualwrites The software must set this bit to enable the ragged writes to the unaligned buffers to be gathered between multiple write operations
func (r *RegisterCtrlType) GetGatherresidualwrites() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldGatherresidualwritesMask) != 0
}

// SetGatherresidualwrites The software must set this bit to enable the ragged writes to the unaligned buffers to be gathered between multiple write operations
func (r *RegisterCtrlType) SetGatherresidualwrites(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldGatherresidualwritesMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldGatherresidualwritesMask)
	}
}

type RegisterCtrlFieldPresent_shaEnumType bool

const (
	// RegisterCtrlFieldPresentshaEnumAbsent Absent
	RegisterCtrlFieldPresentshaEnumAbsent RegisterCtrlFieldPresent_shaEnumType = false

	// RegisterCtrlFieldPresentshaEnumPresent Present
	RegisterCtrlFieldPresentshaEnumPresent RegisterCtrlFieldPresent_shaEnumType = true

	RegisterCtrlFieldPresentshaShift = 28
	RegisterCtrlFieldPresentshaMask  = 0x10000000
)

// GetPresentsha Indicates whether the SHA1/SHA2 functions are present.
func (r *RegisterCtrlType) GetPresentsha() RegisterCtrlFieldPresent_shaEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldPresentshaMask) != 0
}

type RegisterCtrlFieldPresent_cryptoEnumType bool

const (
	// RegisterCtrlFieldPresentcryptoEnumAbsent Absent
	RegisterCtrlFieldPresentcryptoEnumAbsent RegisterCtrlFieldPresent_cryptoEnumType = false

	// RegisterCtrlFieldPresentcryptoEnumPresent Present
	RegisterCtrlFieldPresentcryptoEnumPresent RegisterCtrlFieldPresent_cryptoEnumType = true

	RegisterCtrlFieldPresentcryptoShift = 29
	RegisterCtrlFieldPresentcryptoMask  = 0x20000000
)

// GetPresentcrypto Indicates whether the crypto (cipher/hash) functions are present.
func (r *RegisterCtrlType) GetPresentcrypto() RegisterCtrlFieldPresent_cryptoEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldPresentcryptoMask) != 0
}

const (
	RegisterCtrlFieldClkgateShift = 30
	RegisterCtrlFieldClkgateMask  = 0x40000000
)

// GetClkgate This bit must be set to zero for a normal operation
func (r *RegisterCtrlType) GetClkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldClkgateMask) != 0
}

// SetClkgate This bit must be set to zero for a normal operation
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

// GetSftrst Set this bit to zero to enable a normal DCP operation
func (r *RegisterCtrlType) GetSftrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSftrstMask) != 0
}

// SetSftrst Set this bit to zero to enable a normal DCP operation
func (r *RegisterCtrlType) SetSftrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldSftrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSftrstMask)
	}
}

// RegisterCtrlsetType DCP control register 0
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

type RegisterCtrlsetFieldChannel_interrupt_enableEnumType uint8

const (
	// RegisterCtrlsetFieldChannelinterruptenableEnumCh0 CH0
	RegisterCtrlsetFieldChannelinterruptenableEnumCh0 RegisterCtrlsetFieldChannel_interrupt_enableEnumType = 0x1

	// RegisterCtrlsetFieldChannelinterruptenableEnumCh1 CH1
	RegisterCtrlsetFieldChannelinterruptenableEnumCh1 RegisterCtrlsetFieldChannel_interrupt_enableEnumType = 0x2

	// RegisterCtrlsetFieldChannelinterruptenableEnumCh2 CH2
	RegisterCtrlsetFieldChannelinterruptenableEnumCh2 RegisterCtrlsetFieldChannel_interrupt_enableEnumType = 0x4

	// RegisterCtrlsetFieldChannelinterruptenableEnumCh3 CH3
	RegisterCtrlsetFieldChannelinterruptenableEnumCh3 RegisterCtrlsetFieldChannel_interrupt_enableEnumType = 0x8

	RegisterCtrlsetFieldChannelinterruptenableShift = 0
	RegisterCtrlsetFieldChannelinterruptenableMask  = 0xff
)

// GetChannelinterruptenable Per-channel interrupt enable bit
func (r *RegisterCtrlsetType) GetChannelinterruptenable() RegisterCtrlsetFieldChannel_interrupt_enableEnumType {
	return RegisterCtrlsetFieldChannel_interrupt_enableEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldChannelinterruptenableMask) >> RegisterCtrlsetFieldChannelinterruptenableShift)
}

// SetChannelinterruptenable Per-channel interrupt enable bit
func (r *RegisterCtrlsetType) SetChannelinterruptenable(value RegisterCtrlsetFieldChannel_interrupt_enableEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldChannelinterruptenableMask)|(uint32(value)<<RegisterCtrlsetFieldChannelinterruptenableShift))
}

const (
	RegisterCtrlsetFieldEnablecontextswitchingShift = 21
	RegisterCtrlsetFieldEnablecontextswitchingMask  = 0x200000
)

// GetEnablecontextswitching Enable automatic context switching for the channels
func (r *RegisterCtrlsetType) GetEnablecontextswitching() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldEnablecontextswitchingMask) != 0
}

// SetEnablecontextswitching Enable automatic context switching for the channels
func (r *RegisterCtrlsetType) SetEnablecontextswitching(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldEnablecontextswitchingMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldEnablecontextswitchingMask)
	}
}

const (
	RegisterCtrlsetFieldEnablecontextcachingShift = 22
	RegisterCtrlsetFieldEnablecontextcachingMask  = 0x400000
)

// GetEnablecontextcaching The software must set this bit to enable the caching of contexts between the operations
func (r *RegisterCtrlsetType) GetEnablecontextcaching() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldEnablecontextcachingMask) != 0
}

// SetEnablecontextcaching The software must set this bit to enable the caching of contexts between the operations
func (r *RegisterCtrlsetType) SetEnablecontextcaching(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldEnablecontextcachingMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldEnablecontextcachingMask)
	}
}

const (
	RegisterCtrlsetFieldGatherresidualwritesShift = 23
	RegisterCtrlsetFieldGatherresidualwritesMask  = 0x800000
)

// GetGatherresidualwrites The software must set this bit to enable the ragged writes to the unaligned buffers to be gathered between multiple write operations
func (r *RegisterCtrlsetType) GetGatherresidualwrites() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldGatherresidualwritesMask) != 0
}

// SetGatherresidualwrites The software must set this bit to enable the ragged writes to the unaligned buffers to be gathered between multiple write operations
func (r *RegisterCtrlsetType) SetGatherresidualwrites(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldGatherresidualwritesMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldGatherresidualwritesMask)
	}
}

type RegisterCtrlsetFieldPresent_shaEnumType bool

const (
	// RegisterCtrlsetFieldPresentshaEnumAbsent Absent
	RegisterCtrlsetFieldPresentshaEnumAbsent RegisterCtrlsetFieldPresent_shaEnumType = false

	// RegisterCtrlsetFieldPresentshaEnumPresent Present
	RegisterCtrlsetFieldPresentshaEnumPresent RegisterCtrlsetFieldPresent_shaEnumType = true

	RegisterCtrlsetFieldPresentshaShift = 28
	RegisterCtrlsetFieldPresentshaMask  = 0x10000000
)

// GetPresentsha Indicates whether the SHA1/SHA2 functions are present.
func (r *RegisterCtrlsetType) GetPresentsha() RegisterCtrlsetFieldPresent_shaEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldPresentshaMask) != 0
}

type RegisterCtrlsetFieldPresent_cryptoEnumType bool

const (
	// RegisterCtrlsetFieldPresentcryptoEnumAbsent Absent
	RegisterCtrlsetFieldPresentcryptoEnumAbsent RegisterCtrlsetFieldPresent_cryptoEnumType = false

	// RegisterCtrlsetFieldPresentcryptoEnumPresent Present
	RegisterCtrlsetFieldPresentcryptoEnumPresent RegisterCtrlsetFieldPresent_cryptoEnumType = true

	RegisterCtrlsetFieldPresentcryptoShift = 29
	RegisterCtrlsetFieldPresentcryptoMask  = 0x20000000
)

// GetPresentcrypto Indicates whether the crypto (cipher/hash) functions are present.
func (r *RegisterCtrlsetType) GetPresentcrypto() RegisterCtrlsetFieldPresent_cryptoEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldPresentcryptoMask) != 0
}

const (
	RegisterCtrlsetFieldClkgateShift = 30
	RegisterCtrlsetFieldClkgateMask  = 0x40000000
)

// GetClkgate This bit must be set to zero for a normal operation
func (r *RegisterCtrlsetType) GetClkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldClkgateMask) != 0
}

// SetClkgate This bit must be set to zero for a normal operation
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

// GetSftrst Set this bit to zero to enable a normal DCP operation
func (r *RegisterCtrlsetType) GetSftrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlsetFieldSftrstMask) != 0
}

// SetSftrst Set this bit to zero to enable a normal DCP operation
func (r *RegisterCtrlsetType) SetSftrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlsetFieldSftrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlsetFieldSftrstMask)
	}
}

// RegisterCtrlclrType DCP control register 0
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

type RegisterCtrlclrFieldChannel_interrupt_enableEnumType uint8

const (
	// RegisterCtrlclrFieldChannelinterruptenableEnumCh0 CH0
	RegisterCtrlclrFieldChannelinterruptenableEnumCh0 RegisterCtrlclrFieldChannel_interrupt_enableEnumType = 0x1

	// RegisterCtrlclrFieldChannelinterruptenableEnumCh1 CH1
	RegisterCtrlclrFieldChannelinterruptenableEnumCh1 RegisterCtrlclrFieldChannel_interrupt_enableEnumType = 0x2

	// RegisterCtrlclrFieldChannelinterruptenableEnumCh2 CH2
	RegisterCtrlclrFieldChannelinterruptenableEnumCh2 RegisterCtrlclrFieldChannel_interrupt_enableEnumType = 0x4

	// RegisterCtrlclrFieldChannelinterruptenableEnumCh3 CH3
	RegisterCtrlclrFieldChannelinterruptenableEnumCh3 RegisterCtrlclrFieldChannel_interrupt_enableEnumType = 0x8

	RegisterCtrlclrFieldChannelinterruptenableShift = 0
	RegisterCtrlclrFieldChannelinterruptenableMask  = 0xff
)

// GetChannelinterruptenable Per-channel interrupt enable bit
func (r *RegisterCtrlclrType) GetChannelinterruptenable() RegisterCtrlclrFieldChannel_interrupt_enableEnumType {
	return RegisterCtrlclrFieldChannel_interrupt_enableEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldChannelinterruptenableMask) >> RegisterCtrlclrFieldChannelinterruptenableShift)
}

// SetChannelinterruptenable Per-channel interrupt enable bit
func (r *RegisterCtrlclrType) SetChannelinterruptenable(value RegisterCtrlclrFieldChannel_interrupt_enableEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldChannelinterruptenableMask)|(uint32(value)<<RegisterCtrlclrFieldChannelinterruptenableShift))
}

const (
	RegisterCtrlclrFieldEnablecontextswitchingShift = 21
	RegisterCtrlclrFieldEnablecontextswitchingMask  = 0x200000
)

// GetEnablecontextswitching Enable automatic context switching for the channels
func (r *RegisterCtrlclrType) GetEnablecontextswitching() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldEnablecontextswitchingMask) != 0
}

// SetEnablecontextswitching Enable automatic context switching for the channels
func (r *RegisterCtrlclrType) SetEnablecontextswitching(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldEnablecontextswitchingMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldEnablecontextswitchingMask)
	}
}

const (
	RegisterCtrlclrFieldEnablecontextcachingShift = 22
	RegisterCtrlclrFieldEnablecontextcachingMask  = 0x400000
)

// GetEnablecontextcaching The software must set this bit to enable the caching of contexts between the operations
func (r *RegisterCtrlclrType) GetEnablecontextcaching() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldEnablecontextcachingMask) != 0
}

// SetEnablecontextcaching The software must set this bit to enable the caching of contexts between the operations
func (r *RegisterCtrlclrType) SetEnablecontextcaching(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldEnablecontextcachingMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldEnablecontextcachingMask)
	}
}

const (
	RegisterCtrlclrFieldGatherresidualwritesShift = 23
	RegisterCtrlclrFieldGatherresidualwritesMask  = 0x800000
)

// GetGatherresidualwrites The software must set this bit to enable the ragged writes to the unaligned buffers to be gathered between multiple write operations
func (r *RegisterCtrlclrType) GetGatherresidualwrites() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldGatherresidualwritesMask) != 0
}

// SetGatherresidualwrites The software must set this bit to enable the ragged writes to the unaligned buffers to be gathered between multiple write operations
func (r *RegisterCtrlclrType) SetGatherresidualwrites(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldGatherresidualwritesMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldGatherresidualwritesMask)
	}
}

type RegisterCtrlclrFieldPresent_shaEnumType bool

const (
	// RegisterCtrlclrFieldPresentshaEnumAbsent Absent
	RegisterCtrlclrFieldPresentshaEnumAbsent RegisterCtrlclrFieldPresent_shaEnumType = false

	// RegisterCtrlclrFieldPresentshaEnumPresent Present
	RegisterCtrlclrFieldPresentshaEnumPresent RegisterCtrlclrFieldPresent_shaEnumType = true

	RegisterCtrlclrFieldPresentshaShift = 28
	RegisterCtrlclrFieldPresentshaMask  = 0x10000000
)

// GetPresentsha Indicates whether the SHA1/SHA2 functions are present.
func (r *RegisterCtrlclrType) GetPresentsha() RegisterCtrlclrFieldPresent_shaEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldPresentshaMask) != 0
}

type RegisterCtrlclrFieldPresent_cryptoEnumType bool

const (
	// RegisterCtrlclrFieldPresentcryptoEnumAbsent Absent
	RegisterCtrlclrFieldPresentcryptoEnumAbsent RegisterCtrlclrFieldPresent_cryptoEnumType = false

	// RegisterCtrlclrFieldPresentcryptoEnumPresent Present
	RegisterCtrlclrFieldPresentcryptoEnumPresent RegisterCtrlclrFieldPresent_cryptoEnumType = true

	RegisterCtrlclrFieldPresentcryptoShift = 29
	RegisterCtrlclrFieldPresentcryptoMask  = 0x20000000
)

// GetPresentcrypto Indicates whether the crypto (cipher/hash) functions are present.
func (r *RegisterCtrlclrType) GetPresentcrypto() RegisterCtrlclrFieldPresent_cryptoEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldPresentcryptoMask) != 0
}

const (
	RegisterCtrlclrFieldClkgateShift = 30
	RegisterCtrlclrFieldClkgateMask  = 0x40000000
)

// GetClkgate This bit must be set to zero for a normal operation
func (r *RegisterCtrlclrType) GetClkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldClkgateMask) != 0
}

// SetClkgate This bit must be set to zero for a normal operation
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

// GetSftrst Set this bit to zero to enable a normal DCP operation
func (r *RegisterCtrlclrType) GetSftrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlclrFieldSftrstMask) != 0
}

// SetSftrst Set this bit to zero to enable a normal DCP operation
func (r *RegisterCtrlclrType) SetSftrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlclrFieldSftrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlclrFieldSftrstMask)
	}
}

// RegisterCtrltogType DCP control register 0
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

type RegisterCtrltogFieldChannel_interrupt_enableEnumType uint8

const (
	// RegisterCtrltogFieldChannelinterruptenableEnumCh0 CH0
	RegisterCtrltogFieldChannelinterruptenableEnumCh0 RegisterCtrltogFieldChannel_interrupt_enableEnumType = 0x1

	// RegisterCtrltogFieldChannelinterruptenableEnumCh1 CH1
	RegisterCtrltogFieldChannelinterruptenableEnumCh1 RegisterCtrltogFieldChannel_interrupt_enableEnumType = 0x2

	// RegisterCtrltogFieldChannelinterruptenableEnumCh2 CH2
	RegisterCtrltogFieldChannelinterruptenableEnumCh2 RegisterCtrltogFieldChannel_interrupt_enableEnumType = 0x4

	// RegisterCtrltogFieldChannelinterruptenableEnumCh3 CH3
	RegisterCtrltogFieldChannelinterruptenableEnumCh3 RegisterCtrltogFieldChannel_interrupt_enableEnumType = 0x8

	RegisterCtrltogFieldChannelinterruptenableShift = 0
	RegisterCtrltogFieldChannelinterruptenableMask  = 0xff
)

// GetChannelinterruptenable Per-channel interrupt enable bit
func (r *RegisterCtrltogType) GetChannelinterruptenable() RegisterCtrltogFieldChannel_interrupt_enableEnumType {
	return RegisterCtrltogFieldChannel_interrupt_enableEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldChannelinterruptenableMask) >> RegisterCtrltogFieldChannelinterruptenableShift)
}

// SetChannelinterruptenable Per-channel interrupt enable bit
func (r *RegisterCtrltogType) SetChannelinterruptenable(value RegisterCtrltogFieldChannel_interrupt_enableEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldChannelinterruptenableMask)|(uint32(value)<<RegisterCtrltogFieldChannelinterruptenableShift))
}

const (
	RegisterCtrltogFieldEnablecontextswitchingShift = 21
	RegisterCtrltogFieldEnablecontextswitchingMask  = 0x200000
)

// GetEnablecontextswitching Enable automatic context switching for the channels
func (r *RegisterCtrltogType) GetEnablecontextswitching() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldEnablecontextswitchingMask) != 0
}

// SetEnablecontextswitching Enable automatic context switching for the channels
func (r *RegisterCtrltogType) SetEnablecontextswitching(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldEnablecontextswitchingMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldEnablecontextswitchingMask)
	}
}

const (
	RegisterCtrltogFieldEnablecontextcachingShift = 22
	RegisterCtrltogFieldEnablecontextcachingMask  = 0x400000
)

// GetEnablecontextcaching The software must set this bit to enable the caching of contexts between the operations
func (r *RegisterCtrltogType) GetEnablecontextcaching() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldEnablecontextcachingMask) != 0
}

// SetEnablecontextcaching The software must set this bit to enable the caching of contexts between the operations
func (r *RegisterCtrltogType) SetEnablecontextcaching(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldEnablecontextcachingMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldEnablecontextcachingMask)
	}
}

const (
	RegisterCtrltogFieldGatherresidualwritesShift = 23
	RegisterCtrltogFieldGatherresidualwritesMask  = 0x800000
)

// GetGatherresidualwrites The software must set this bit to enable the ragged writes to the unaligned buffers to be gathered between multiple write operations
func (r *RegisterCtrltogType) GetGatherresidualwrites() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldGatherresidualwritesMask) != 0
}

// SetGatherresidualwrites The software must set this bit to enable the ragged writes to the unaligned buffers to be gathered between multiple write operations
func (r *RegisterCtrltogType) SetGatherresidualwrites(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldGatherresidualwritesMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldGatherresidualwritesMask)
	}
}

type RegisterCtrltogFieldPresent_shaEnumType bool

const (
	// RegisterCtrltogFieldPresentshaEnumAbsent Absent
	RegisterCtrltogFieldPresentshaEnumAbsent RegisterCtrltogFieldPresent_shaEnumType = false

	// RegisterCtrltogFieldPresentshaEnumPresent Present
	RegisterCtrltogFieldPresentshaEnumPresent RegisterCtrltogFieldPresent_shaEnumType = true

	RegisterCtrltogFieldPresentshaShift = 28
	RegisterCtrltogFieldPresentshaMask  = 0x10000000
)

// GetPresentsha Indicates whether the SHA1/SHA2 functions are present.
func (r *RegisterCtrltogType) GetPresentsha() RegisterCtrltogFieldPresent_shaEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldPresentshaMask) != 0
}

type RegisterCtrltogFieldPresent_cryptoEnumType bool

const (
	// RegisterCtrltogFieldPresentcryptoEnumAbsent Absent
	RegisterCtrltogFieldPresentcryptoEnumAbsent RegisterCtrltogFieldPresent_cryptoEnumType = false

	// RegisterCtrltogFieldPresentcryptoEnumPresent Present
	RegisterCtrltogFieldPresentcryptoEnumPresent RegisterCtrltogFieldPresent_cryptoEnumType = true

	RegisterCtrltogFieldPresentcryptoShift = 29
	RegisterCtrltogFieldPresentcryptoMask  = 0x20000000
)

// GetPresentcrypto Indicates whether the crypto (cipher/hash) functions are present.
func (r *RegisterCtrltogType) GetPresentcrypto() RegisterCtrltogFieldPresent_cryptoEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldPresentcryptoMask) != 0
}

const (
	RegisterCtrltogFieldClkgateShift = 30
	RegisterCtrltogFieldClkgateMask  = 0x40000000
)

// GetClkgate This bit must be set to zero for a normal operation
func (r *RegisterCtrltogType) GetClkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldClkgateMask) != 0
}

// SetClkgate This bit must be set to zero for a normal operation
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

// GetSftrst Set this bit to zero to enable a normal DCP operation
func (r *RegisterCtrltogType) GetSftrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrltogFieldSftrstMask) != 0
}

// SetSftrst Set this bit to zero to enable a normal DCP operation
func (r *RegisterCtrltogType) SetSftrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrltogFieldSftrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrltogFieldSftrstMask)
	}
}

// RegisterStatType DCP status register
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
	RegisterStatFieldIrqMask  = 0xf
)

// GetIrq Indicates which channels have pending interrupt requests
func (r *RegisterStatType) GetIrq() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldIrqMask) >> RegisterStatFieldIrqShift)
}

// SetIrq Indicates which channels have pending interrupt requests
func (r *RegisterStatType) SetIrq(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStatFieldIrqMask)|(uint32(value)<<RegisterStatFieldIrqShift))
}

type RegisterStatFieldReady_channelsEnumType uint8

const (
	// RegisterStatFieldReadychannelsEnumCh0 CH0
	RegisterStatFieldReadychannelsEnumCh0 RegisterStatFieldReady_channelsEnumType = 0x1

	// RegisterStatFieldReadychannelsEnumCh1 CH1
	RegisterStatFieldReadychannelsEnumCh1 RegisterStatFieldReady_channelsEnumType = 0x2

	// RegisterStatFieldReadychannelsEnumCh2 CH2
	RegisterStatFieldReadychannelsEnumCh2 RegisterStatFieldReady_channelsEnumType = 0x4

	// RegisterStatFieldReadychannelsEnumCh3 CH3
	RegisterStatFieldReadychannelsEnumCh3 RegisterStatFieldReady_channelsEnumType = 0x8

	RegisterStatFieldReadychannelsShift = 16
	RegisterStatFieldReadychannelsMask  = 0xff0000
)

// GetReadychannels Indicates which channels are ready to proceed with a transfer (the active channel is also included)
func (r *RegisterStatType) GetReadychannels() RegisterStatFieldReady_channelsEnumType {
	return RegisterStatFieldReady_channelsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldReadychannelsMask) >> RegisterStatFieldReadychannelsShift)
}

type RegisterStatFieldCur_channelEnumType uint8

const (
	// RegisterStatFieldCurchannelEnumNone None
	RegisterStatFieldCurchannelEnumNone RegisterStatFieldCur_channelEnumType = 0x0

	// RegisterStatFieldCurchannelEnumCh0 CH0
	RegisterStatFieldCurchannelEnumCh0 RegisterStatFieldCur_channelEnumType = 0x1

	// RegisterStatFieldCurchannelEnumCh1 CH1
	RegisterStatFieldCurchannelEnumCh1 RegisterStatFieldCur_channelEnumType = 0x2

	// RegisterStatFieldCurchannelEnumCh2 CH2
	RegisterStatFieldCurchannelEnumCh2 RegisterStatFieldCur_channelEnumType = 0x3

	// RegisterStatFieldCurchannelEnumCh3 CH3
	RegisterStatFieldCurchannelEnumCh3 RegisterStatFieldCur_channelEnumType = 0x4

	RegisterStatFieldCurchannelShift = 24
	RegisterStatFieldCurchannelMask  = 0xf000000
)

// GetCurchannel Current (active) channel (encoded)
func (r *RegisterStatType) GetCurchannel() RegisterStatFieldCur_channelEnumType {
	return RegisterStatFieldCur_channelEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldCurchannelMask) >> RegisterStatFieldCurchannelShift)
}

const (
	RegisterStatFieldOtpkeyreadyShift = 28
	RegisterStatFieldOtpkeyreadyMask  = 0x10000000
)

// GetOtpkeyready When set, it indicates that the OTP key is shifted from the fuse block and is ready for use.
func (r *RegisterStatType) GetOtpkeyready() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatFieldOtpkeyreadyMask) != 0
}

// RegisterStatsetType DCP status register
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
	RegisterStatsetFieldIrqMask  = 0xf
)

// GetIrq Indicates which channels have pending interrupt requests
func (r *RegisterStatsetType) GetIrq() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatsetFieldIrqMask) >> RegisterStatsetFieldIrqShift)
}

// SetIrq Indicates which channels have pending interrupt requests
func (r *RegisterStatsetType) SetIrq(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStatsetFieldIrqMask)|(uint32(value)<<RegisterStatsetFieldIrqShift))
}

type RegisterStatsetFieldReady_channelsEnumType uint8

const (
	// RegisterStatsetFieldReadychannelsEnumCh0 CH0
	RegisterStatsetFieldReadychannelsEnumCh0 RegisterStatsetFieldReady_channelsEnumType = 0x1

	// RegisterStatsetFieldReadychannelsEnumCh1 CH1
	RegisterStatsetFieldReadychannelsEnumCh1 RegisterStatsetFieldReady_channelsEnumType = 0x2

	// RegisterStatsetFieldReadychannelsEnumCh2 CH2
	RegisterStatsetFieldReadychannelsEnumCh2 RegisterStatsetFieldReady_channelsEnumType = 0x4

	// RegisterStatsetFieldReadychannelsEnumCh3 CH3
	RegisterStatsetFieldReadychannelsEnumCh3 RegisterStatsetFieldReady_channelsEnumType = 0x8

	RegisterStatsetFieldReadychannelsShift = 16
	RegisterStatsetFieldReadychannelsMask  = 0xff0000
)

// GetReadychannels Indicates which channels are ready to proceed with a transfer (the active channel is also included)
func (r *RegisterStatsetType) GetReadychannels() RegisterStatsetFieldReady_channelsEnumType {
	return RegisterStatsetFieldReady_channelsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterStatsetFieldReadychannelsMask) >> RegisterStatsetFieldReadychannelsShift)
}

type RegisterStatsetFieldCur_channelEnumType uint8

const (
	// RegisterStatsetFieldCurchannelEnumNone None
	RegisterStatsetFieldCurchannelEnumNone RegisterStatsetFieldCur_channelEnumType = 0x0

	// RegisterStatsetFieldCurchannelEnumCh0 CH0
	RegisterStatsetFieldCurchannelEnumCh0 RegisterStatsetFieldCur_channelEnumType = 0x1

	// RegisterStatsetFieldCurchannelEnumCh1 CH1
	RegisterStatsetFieldCurchannelEnumCh1 RegisterStatsetFieldCur_channelEnumType = 0x2

	// RegisterStatsetFieldCurchannelEnumCh2 CH2
	RegisterStatsetFieldCurchannelEnumCh2 RegisterStatsetFieldCur_channelEnumType = 0x3

	// RegisterStatsetFieldCurchannelEnumCh3 CH3
	RegisterStatsetFieldCurchannelEnumCh3 RegisterStatsetFieldCur_channelEnumType = 0x4

	RegisterStatsetFieldCurchannelShift = 24
	RegisterStatsetFieldCurchannelMask  = 0xf000000
)

// GetCurchannel Current (active) channel (encoded)
func (r *RegisterStatsetType) GetCurchannel() RegisterStatsetFieldCur_channelEnumType {
	return RegisterStatsetFieldCur_channelEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterStatsetFieldCurchannelMask) >> RegisterStatsetFieldCurchannelShift)
}

const (
	RegisterStatsetFieldOtpkeyreadyShift = 28
	RegisterStatsetFieldOtpkeyreadyMask  = 0x10000000
)

// GetOtpkeyready When set, it indicates that the OTP key is shifted from the fuse block and is ready for use.
func (r *RegisterStatsetType) GetOtpkeyready() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatsetFieldOtpkeyreadyMask) != 0
}

// RegisterStatclrType DCP status register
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
	RegisterStatclrFieldIrqMask  = 0xf
)

// GetIrq Indicates which channels have pending interrupt requests
func (r *RegisterStatclrType) GetIrq() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatclrFieldIrqMask) >> RegisterStatclrFieldIrqShift)
}

// SetIrq Indicates which channels have pending interrupt requests
func (r *RegisterStatclrType) SetIrq(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStatclrFieldIrqMask)|(uint32(value)<<RegisterStatclrFieldIrqShift))
}

type RegisterStatclrFieldReady_channelsEnumType uint8

const (
	// RegisterStatclrFieldReadychannelsEnumCh0 CH0
	RegisterStatclrFieldReadychannelsEnumCh0 RegisterStatclrFieldReady_channelsEnumType = 0x1

	// RegisterStatclrFieldReadychannelsEnumCh1 CH1
	RegisterStatclrFieldReadychannelsEnumCh1 RegisterStatclrFieldReady_channelsEnumType = 0x2

	// RegisterStatclrFieldReadychannelsEnumCh2 CH2
	RegisterStatclrFieldReadychannelsEnumCh2 RegisterStatclrFieldReady_channelsEnumType = 0x4

	// RegisterStatclrFieldReadychannelsEnumCh3 CH3
	RegisterStatclrFieldReadychannelsEnumCh3 RegisterStatclrFieldReady_channelsEnumType = 0x8

	RegisterStatclrFieldReadychannelsShift = 16
	RegisterStatclrFieldReadychannelsMask  = 0xff0000
)

// GetReadychannels Indicates which channels are ready to proceed with a transfer (the active channel is also included)
func (r *RegisterStatclrType) GetReadychannels() RegisterStatclrFieldReady_channelsEnumType {
	return RegisterStatclrFieldReady_channelsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterStatclrFieldReadychannelsMask) >> RegisterStatclrFieldReadychannelsShift)
}

type RegisterStatclrFieldCur_channelEnumType uint8

const (
	// RegisterStatclrFieldCurchannelEnumNone None
	RegisterStatclrFieldCurchannelEnumNone RegisterStatclrFieldCur_channelEnumType = 0x0

	// RegisterStatclrFieldCurchannelEnumCh0 CH0
	RegisterStatclrFieldCurchannelEnumCh0 RegisterStatclrFieldCur_channelEnumType = 0x1

	// RegisterStatclrFieldCurchannelEnumCh1 CH1
	RegisterStatclrFieldCurchannelEnumCh1 RegisterStatclrFieldCur_channelEnumType = 0x2

	// RegisterStatclrFieldCurchannelEnumCh2 CH2
	RegisterStatclrFieldCurchannelEnumCh2 RegisterStatclrFieldCur_channelEnumType = 0x3

	// RegisterStatclrFieldCurchannelEnumCh3 CH3
	RegisterStatclrFieldCurchannelEnumCh3 RegisterStatclrFieldCur_channelEnumType = 0x4

	RegisterStatclrFieldCurchannelShift = 24
	RegisterStatclrFieldCurchannelMask  = 0xf000000
)

// GetCurchannel Current (active) channel (encoded)
func (r *RegisterStatclrType) GetCurchannel() RegisterStatclrFieldCur_channelEnumType {
	return RegisterStatclrFieldCur_channelEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterStatclrFieldCurchannelMask) >> RegisterStatclrFieldCurchannelShift)
}

const (
	RegisterStatclrFieldOtpkeyreadyShift = 28
	RegisterStatclrFieldOtpkeyreadyMask  = 0x10000000
)

// GetOtpkeyready When set, it indicates that the OTP key is shifted from the fuse block and is ready for use.
func (r *RegisterStatclrType) GetOtpkeyready() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatclrFieldOtpkeyreadyMask) != 0
}

// RegisterStattogType DCP status register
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
	RegisterStattogFieldIrqMask  = 0xf
)

// GetIrq Indicates which channels have pending interrupt requests
func (r *RegisterStattogType) GetIrq() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStattogFieldIrqMask) >> RegisterStattogFieldIrqShift)
}

// SetIrq Indicates which channels have pending interrupt requests
func (r *RegisterStattogType) SetIrq(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStattogFieldIrqMask)|(uint32(value)<<RegisterStattogFieldIrqShift))
}

type RegisterStattogFieldReady_channelsEnumType uint8

const (
	// RegisterStattogFieldReadychannelsEnumCh0 CH0
	RegisterStattogFieldReadychannelsEnumCh0 RegisterStattogFieldReady_channelsEnumType = 0x1

	// RegisterStattogFieldReadychannelsEnumCh1 CH1
	RegisterStattogFieldReadychannelsEnumCh1 RegisterStattogFieldReady_channelsEnumType = 0x2

	// RegisterStattogFieldReadychannelsEnumCh2 CH2
	RegisterStattogFieldReadychannelsEnumCh2 RegisterStattogFieldReady_channelsEnumType = 0x4

	// RegisterStattogFieldReadychannelsEnumCh3 CH3
	RegisterStattogFieldReadychannelsEnumCh3 RegisterStattogFieldReady_channelsEnumType = 0x8

	RegisterStattogFieldReadychannelsShift = 16
	RegisterStattogFieldReadychannelsMask  = 0xff0000
)

// GetReadychannels Indicates which channels are ready to proceed with a transfer (the active channel is also included)
func (r *RegisterStattogType) GetReadychannels() RegisterStattogFieldReady_channelsEnumType {
	return RegisterStattogFieldReady_channelsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterStattogFieldReadychannelsMask) >> RegisterStattogFieldReadychannelsShift)
}

type RegisterStattogFieldCur_channelEnumType uint8

const (
	// RegisterStattogFieldCurchannelEnumNone None
	RegisterStattogFieldCurchannelEnumNone RegisterStattogFieldCur_channelEnumType = 0x0

	// RegisterStattogFieldCurchannelEnumCh0 CH0
	RegisterStattogFieldCurchannelEnumCh0 RegisterStattogFieldCur_channelEnumType = 0x1

	// RegisterStattogFieldCurchannelEnumCh1 CH1
	RegisterStattogFieldCurchannelEnumCh1 RegisterStattogFieldCur_channelEnumType = 0x2

	// RegisterStattogFieldCurchannelEnumCh2 CH2
	RegisterStattogFieldCurchannelEnumCh2 RegisterStattogFieldCur_channelEnumType = 0x3

	// RegisterStattogFieldCurchannelEnumCh3 CH3
	RegisterStattogFieldCurchannelEnumCh3 RegisterStattogFieldCur_channelEnumType = 0x4

	RegisterStattogFieldCurchannelShift = 24
	RegisterStattogFieldCurchannelMask  = 0xf000000
)

// GetCurchannel Current (active) channel (encoded)
func (r *RegisterStattogType) GetCurchannel() RegisterStattogFieldCur_channelEnumType {
	return RegisterStattogFieldCur_channelEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterStattogFieldCurchannelMask) >> RegisterStattogFieldCurchannelShift)
}

const (
	RegisterStattogFieldOtpkeyreadyShift = 28
	RegisterStattogFieldOtpkeyreadyMask  = 0x10000000
)

// GetOtpkeyready When set, it indicates that the OTP key is shifted from the fuse block and is ready for use.
func (r *RegisterStattogType) GetOtpkeyready() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStattogFieldOtpkeyreadyMask) != 0
}

// RegisterChannelctrlType DCP channel control register
type RegisterChannelctrlType uint32

func (r *RegisterChannelctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChannelctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChannelctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChannelctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChannelctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterChannelctrlFieldEnable_channelEnumType uint8

const (
	// RegisterChannelctrlFieldEnablechannelEnumCh0 CH0
	RegisterChannelctrlFieldEnablechannelEnumCh0 RegisterChannelctrlFieldEnable_channelEnumType = 0x1

	// RegisterChannelctrlFieldEnablechannelEnumCh1 CH1
	RegisterChannelctrlFieldEnablechannelEnumCh1 RegisterChannelctrlFieldEnable_channelEnumType = 0x2

	// RegisterChannelctrlFieldEnablechannelEnumCh2 CH2
	RegisterChannelctrlFieldEnablechannelEnumCh2 RegisterChannelctrlFieldEnable_channelEnumType = 0x4

	// RegisterChannelctrlFieldEnablechannelEnumCh3 CH3
	RegisterChannelctrlFieldEnablechannelEnumCh3 RegisterChannelctrlFieldEnable_channelEnumType = 0x8

	RegisterChannelctrlFieldEnablechannelShift = 0
	RegisterChannelctrlFieldEnablechannelMask  = 0xff
)

// GetEnablechannel Setting a bit in this field enables the DMA channel associated with it
func (r *RegisterChannelctrlType) GetEnablechannel() RegisterChannelctrlFieldEnable_channelEnumType {
	return RegisterChannelctrlFieldEnable_channelEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterChannelctrlFieldEnablechannelMask) >> RegisterChannelctrlFieldEnablechannelShift)
}

// SetEnablechannel Setting a bit in this field enables the DMA channel associated with it
func (r *RegisterChannelctrlType) SetEnablechannel(value RegisterChannelctrlFieldEnable_channelEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChannelctrlFieldEnablechannelMask)|(uint32(value)<<RegisterChannelctrlFieldEnablechannelShift))
}

type RegisterChannelctrlFieldHigh_priority_channelEnumType uint8

const (
	// RegisterChannelctrlFieldHighprioritychannelEnumCh0 CH0
	RegisterChannelctrlFieldHighprioritychannelEnumCh0 RegisterChannelctrlFieldHigh_priority_channelEnumType = 0x1

	// RegisterChannelctrlFieldHighprioritychannelEnumCh1 CH1
	RegisterChannelctrlFieldHighprioritychannelEnumCh1 RegisterChannelctrlFieldHigh_priority_channelEnumType = 0x2

	// RegisterChannelctrlFieldHighprioritychannelEnumCh2 CH2
	RegisterChannelctrlFieldHighprioritychannelEnumCh2 RegisterChannelctrlFieldHigh_priority_channelEnumType = 0x4

	// RegisterChannelctrlFieldHighprioritychannelEnumCh3 CH3
	RegisterChannelctrlFieldHighprioritychannelEnumCh3 RegisterChannelctrlFieldHigh_priority_channelEnumType = 0x8

	RegisterChannelctrlFieldHighprioritychannelShift = 8
	RegisterChannelctrlFieldHighprioritychannelMask  = 0xff00
)

// GetHighprioritychannel Setting a bit in this field causes the corresponding channel to have high-priority arbitration
func (r *RegisterChannelctrlType) GetHighprioritychannel() RegisterChannelctrlFieldHigh_priority_channelEnumType {
	return RegisterChannelctrlFieldHigh_priority_channelEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterChannelctrlFieldHighprioritychannelMask) >> RegisterChannelctrlFieldHighprioritychannelShift)
}

// SetHighprioritychannel Setting a bit in this field causes the corresponding channel to have high-priority arbitration
func (r *RegisterChannelctrlType) SetHighprioritychannel(value RegisterChannelctrlFieldHigh_priority_channelEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChannelctrlFieldHighprioritychannelMask)|(uint32(value)<<RegisterChannelctrlFieldHighprioritychannelShift))
}

const (
	RegisterChannelctrlFieldCh0irqmergedShift = 16
	RegisterChannelctrlFieldCh0irqmergedMask  = 0x10000
)

// GetCh0irqmerged Indicates that the interrupt for channel 0 must be merged with the other interrupts on the shared dcp_irq interrupt
func (r *RegisterChannelctrlType) GetCh0irqmerged() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChannelctrlFieldCh0irqmergedMask) != 0
}

// SetCh0irqmerged Indicates that the interrupt for channel 0 must be merged with the other interrupts on the shared dcp_irq interrupt
func (r *RegisterChannelctrlType) SetCh0irqmerged(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChannelctrlFieldCh0irqmergedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChannelctrlFieldCh0irqmergedMask)
	}
}

// RegisterChannelctrlsetType DCP channel control register
type RegisterChannelctrlsetType uint32

func (r *RegisterChannelctrlsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChannelctrlsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChannelctrlsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChannelctrlsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChannelctrlsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterChannelctrlsetFieldEnable_channelEnumType uint8

const (
	// RegisterChannelctrlsetFieldEnablechannelEnumCh0 CH0
	RegisterChannelctrlsetFieldEnablechannelEnumCh0 RegisterChannelctrlsetFieldEnable_channelEnumType = 0x1

	// RegisterChannelctrlsetFieldEnablechannelEnumCh1 CH1
	RegisterChannelctrlsetFieldEnablechannelEnumCh1 RegisterChannelctrlsetFieldEnable_channelEnumType = 0x2

	// RegisterChannelctrlsetFieldEnablechannelEnumCh2 CH2
	RegisterChannelctrlsetFieldEnablechannelEnumCh2 RegisterChannelctrlsetFieldEnable_channelEnumType = 0x4

	// RegisterChannelctrlsetFieldEnablechannelEnumCh3 CH3
	RegisterChannelctrlsetFieldEnablechannelEnumCh3 RegisterChannelctrlsetFieldEnable_channelEnumType = 0x8

	RegisterChannelctrlsetFieldEnablechannelShift = 0
	RegisterChannelctrlsetFieldEnablechannelMask  = 0xff
)

// GetEnablechannel Setting a bit in this field enables the DMA channel associated with it
func (r *RegisterChannelctrlsetType) GetEnablechannel() RegisterChannelctrlsetFieldEnable_channelEnumType {
	return RegisterChannelctrlsetFieldEnable_channelEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterChannelctrlsetFieldEnablechannelMask) >> RegisterChannelctrlsetFieldEnablechannelShift)
}

// SetEnablechannel Setting a bit in this field enables the DMA channel associated with it
func (r *RegisterChannelctrlsetType) SetEnablechannel(value RegisterChannelctrlsetFieldEnable_channelEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChannelctrlsetFieldEnablechannelMask)|(uint32(value)<<RegisterChannelctrlsetFieldEnablechannelShift))
}

type RegisterChannelctrlsetFieldHigh_priority_channelEnumType uint8

const (
	// RegisterChannelctrlsetFieldHighprioritychannelEnumCh0 CH0
	RegisterChannelctrlsetFieldHighprioritychannelEnumCh0 RegisterChannelctrlsetFieldHigh_priority_channelEnumType = 0x1

	// RegisterChannelctrlsetFieldHighprioritychannelEnumCh1 CH1
	RegisterChannelctrlsetFieldHighprioritychannelEnumCh1 RegisterChannelctrlsetFieldHigh_priority_channelEnumType = 0x2

	// RegisterChannelctrlsetFieldHighprioritychannelEnumCh2 CH2
	RegisterChannelctrlsetFieldHighprioritychannelEnumCh2 RegisterChannelctrlsetFieldHigh_priority_channelEnumType = 0x4

	// RegisterChannelctrlsetFieldHighprioritychannelEnumCh3 CH3
	RegisterChannelctrlsetFieldHighprioritychannelEnumCh3 RegisterChannelctrlsetFieldHigh_priority_channelEnumType = 0x8

	RegisterChannelctrlsetFieldHighprioritychannelShift = 8
	RegisterChannelctrlsetFieldHighprioritychannelMask  = 0xff00
)

// GetHighprioritychannel Setting a bit in this field causes the corresponding channel to have high-priority arbitration
func (r *RegisterChannelctrlsetType) GetHighprioritychannel() RegisterChannelctrlsetFieldHigh_priority_channelEnumType {
	return RegisterChannelctrlsetFieldHigh_priority_channelEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterChannelctrlsetFieldHighprioritychannelMask) >> RegisterChannelctrlsetFieldHighprioritychannelShift)
}

// SetHighprioritychannel Setting a bit in this field causes the corresponding channel to have high-priority arbitration
func (r *RegisterChannelctrlsetType) SetHighprioritychannel(value RegisterChannelctrlsetFieldHigh_priority_channelEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChannelctrlsetFieldHighprioritychannelMask)|(uint32(value)<<RegisterChannelctrlsetFieldHighprioritychannelShift))
}

const (
	RegisterChannelctrlsetFieldCh0irqmergedShift = 16
	RegisterChannelctrlsetFieldCh0irqmergedMask  = 0x10000
)

// GetCh0irqmerged Indicates that the interrupt for channel 0 must be merged with the other interrupts on the shared dcp_irq interrupt
func (r *RegisterChannelctrlsetType) GetCh0irqmerged() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChannelctrlsetFieldCh0irqmergedMask) != 0
}

// SetCh0irqmerged Indicates that the interrupt for channel 0 must be merged with the other interrupts on the shared dcp_irq interrupt
func (r *RegisterChannelctrlsetType) SetCh0irqmerged(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChannelctrlsetFieldCh0irqmergedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChannelctrlsetFieldCh0irqmergedMask)
	}
}

// RegisterChannelctrlclrType DCP channel control register
type RegisterChannelctrlclrType uint32

func (r *RegisterChannelctrlclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChannelctrlclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChannelctrlclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChannelctrlclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChannelctrlclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterChannelctrlclrFieldEnable_channelEnumType uint8

const (
	// RegisterChannelctrlclrFieldEnablechannelEnumCh0 CH0
	RegisterChannelctrlclrFieldEnablechannelEnumCh0 RegisterChannelctrlclrFieldEnable_channelEnumType = 0x1

	// RegisterChannelctrlclrFieldEnablechannelEnumCh1 CH1
	RegisterChannelctrlclrFieldEnablechannelEnumCh1 RegisterChannelctrlclrFieldEnable_channelEnumType = 0x2

	// RegisterChannelctrlclrFieldEnablechannelEnumCh2 CH2
	RegisterChannelctrlclrFieldEnablechannelEnumCh2 RegisterChannelctrlclrFieldEnable_channelEnumType = 0x4

	// RegisterChannelctrlclrFieldEnablechannelEnumCh3 CH3
	RegisterChannelctrlclrFieldEnablechannelEnumCh3 RegisterChannelctrlclrFieldEnable_channelEnumType = 0x8

	RegisterChannelctrlclrFieldEnablechannelShift = 0
	RegisterChannelctrlclrFieldEnablechannelMask  = 0xff
)

// GetEnablechannel Setting a bit in this field enables the DMA channel associated with it
func (r *RegisterChannelctrlclrType) GetEnablechannel() RegisterChannelctrlclrFieldEnable_channelEnumType {
	return RegisterChannelctrlclrFieldEnable_channelEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterChannelctrlclrFieldEnablechannelMask) >> RegisterChannelctrlclrFieldEnablechannelShift)
}

// SetEnablechannel Setting a bit in this field enables the DMA channel associated with it
func (r *RegisterChannelctrlclrType) SetEnablechannel(value RegisterChannelctrlclrFieldEnable_channelEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChannelctrlclrFieldEnablechannelMask)|(uint32(value)<<RegisterChannelctrlclrFieldEnablechannelShift))
}

type RegisterChannelctrlclrFieldHigh_priority_channelEnumType uint8

const (
	// RegisterChannelctrlclrFieldHighprioritychannelEnumCh0 CH0
	RegisterChannelctrlclrFieldHighprioritychannelEnumCh0 RegisterChannelctrlclrFieldHigh_priority_channelEnumType = 0x1

	// RegisterChannelctrlclrFieldHighprioritychannelEnumCh1 CH1
	RegisterChannelctrlclrFieldHighprioritychannelEnumCh1 RegisterChannelctrlclrFieldHigh_priority_channelEnumType = 0x2

	// RegisterChannelctrlclrFieldHighprioritychannelEnumCh2 CH2
	RegisterChannelctrlclrFieldHighprioritychannelEnumCh2 RegisterChannelctrlclrFieldHigh_priority_channelEnumType = 0x4

	// RegisterChannelctrlclrFieldHighprioritychannelEnumCh3 CH3
	RegisterChannelctrlclrFieldHighprioritychannelEnumCh3 RegisterChannelctrlclrFieldHigh_priority_channelEnumType = 0x8

	RegisterChannelctrlclrFieldHighprioritychannelShift = 8
	RegisterChannelctrlclrFieldHighprioritychannelMask  = 0xff00
)

// GetHighprioritychannel Setting a bit in this field causes the corresponding channel to have high-priority arbitration
func (r *RegisterChannelctrlclrType) GetHighprioritychannel() RegisterChannelctrlclrFieldHigh_priority_channelEnumType {
	return RegisterChannelctrlclrFieldHigh_priority_channelEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterChannelctrlclrFieldHighprioritychannelMask) >> RegisterChannelctrlclrFieldHighprioritychannelShift)
}

// SetHighprioritychannel Setting a bit in this field causes the corresponding channel to have high-priority arbitration
func (r *RegisterChannelctrlclrType) SetHighprioritychannel(value RegisterChannelctrlclrFieldHigh_priority_channelEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChannelctrlclrFieldHighprioritychannelMask)|(uint32(value)<<RegisterChannelctrlclrFieldHighprioritychannelShift))
}

const (
	RegisterChannelctrlclrFieldCh0irqmergedShift = 16
	RegisterChannelctrlclrFieldCh0irqmergedMask  = 0x10000
)

// GetCh0irqmerged Indicates that the interrupt for channel 0 must be merged with the other interrupts on the shared dcp_irq interrupt
func (r *RegisterChannelctrlclrType) GetCh0irqmerged() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChannelctrlclrFieldCh0irqmergedMask) != 0
}

// SetCh0irqmerged Indicates that the interrupt for channel 0 must be merged with the other interrupts on the shared dcp_irq interrupt
func (r *RegisterChannelctrlclrType) SetCh0irqmerged(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChannelctrlclrFieldCh0irqmergedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChannelctrlclrFieldCh0irqmergedMask)
	}
}

// RegisterChannelctrltogType DCP channel control register
type RegisterChannelctrltogType uint32

func (r *RegisterChannelctrltogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChannelctrltogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChannelctrltogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChannelctrltogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChannelctrltogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterChannelctrltogFieldEnable_channelEnumType uint8

const (
	// RegisterChannelctrltogFieldEnablechannelEnumCh0 CH0
	RegisterChannelctrltogFieldEnablechannelEnumCh0 RegisterChannelctrltogFieldEnable_channelEnumType = 0x1

	// RegisterChannelctrltogFieldEnablechannelEnumCh1 CH1
	RegisterChannelctrltogFieldEnablechannelEnumCh1 RegisterChannelctrltogFieldEnable_channelEnumType = 0x2

	// RegisterChannelctrltogFieldEnablechannelEnumCh2 CH2
	RegisterChannelctrltogFieldEnablechannelEnumCh2 RegisterChannelctrltogFieldEnable_channelEnumType = 0x4

	// RegisterChannelctrltogFieldEnablechannelEnumCh3 CH3
	RegisterChannelctrltogFieldEnablechannelEnumCh3 RegisterChannelctrltogFieldEnable_channelEnumType = 0x8

	RegisterChannelctrltogFieldEnablechannelShift = 0
	RegisterChannelctrltogFieldEnablechannelMask  = 0xff
)

// GetEnablechannel Setting a bit in this field enables the DMA channel associated with it
func (r *RegisterChannelctrltogType) GetEnablechannel() RegisterChannelctrltogFieldEnable_channelEnumType {
	return RegisterChannelctrltogFieldEnable_channelEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterChannelctrltogFieldEnablechannelMask) >> RegisterChannelctrltogFieldEnablechannelShift)
}

// SetEnablechannel Setting a bit in this field enables the DMA channel associated with it
func (r *RegisterChannelctrltogType) SetEnablechannel(value RegisterChannelctrltogFieldEnable_channelEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChannelctrltogFieldEnablechannelMask)|(uint32(value)<<RegisterChannelctrltogFieldEnablechannelShift))
}

type RegisterChannelctrltogFieldHigh_priority_channelEnumType uint8

const (
	// RegisterChannelctrltogFieldHighprioritychannelEnumCh0 CH0
	RegisterChannelctrltogFieldHighprioritychannelEnumCh0 RegisterChannelctrltogFieldHigh_priority_channelEnumType = 0x1

	// RegisterChannelctrltogFieldHighprioritychannelEnumCh1 CH1
	RegisterChannelctrltogFieldHighprioritychannelEnumCh1 RegisterChannelctrltogFieldHigh_priority_channelEnumType = 0x2

	// RegisterChannelctrltogFieldHighprioritychannelEnumCh2 CH2
	RegisterChannelctrltogFieldHighprioritychannelEnumCh2 RegisterChannelctrltogFieldHigh_priority_channelEnumType = 0x4

	// RegisterChannelctrltogFieldHighprioritychannelEnumCh3 CH3
	RegisterChannelctrltogFieldHighprioritychannelEnumCh3 RegisterChannelctrltogFieldHigh_priority_channelEnumType = 0x8

	RegisterChannelctrltogFieldHighprioritychannelShift = 8
	RegisterChannelctrltogFieldHighprioritychannelMask  = 0xff00
)

// GetHighprioritychannel Setting a bit in this field causes the corresponding channel to have high-priority arbitration
func (r *RegisterChannelctrltogType) GetHighprioritychannel() RegisterChannelctrltogFieldHigh_priority_channelEnumType {
	return RegisterChannelctrltogFieldHigh_priority_channelEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterChannelctrltogFieldHighprioritychannelMask) >> RegisterChannelctrltogFieldHighprioritychannelShift)
}

// SetHighprioritychannel Setting a bit in this field causes the corresponding channel to have high-priority arbitration
func (r *RegisterChannelctrltogType) SetHighprioritychannel(value RegisterChannelctrltogFieldHigh_priority_channelEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChannelctrltogFieldHighprioritychannelMask)|(uint32(value)<<RegisterChannelctrltogFieldHighprioritychannelShift))
}

const (
	RegisterChannelctrltogFieldCh0irqmergedShift = 16
	RegisterChannelctrltogFieldCh0irqmergedMask  = 0x10000
)

// GetCh0irqmerged Indicates that the interrupt for channel 0 must be merged with the other interrupts on the shared dcp_irq interrupt
func (r *RegisterChannelctrltogType) GetCh0irqmerged() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChannelctrltogFieldCh0irqmergedMask) != 0
}

// SetCh0irqmerged Indicates that the interrupt for channel 0 must be merged with the other interrupts on the shared dcp_irq interrupt
func (r *RegisterChannelctrltogType) SetCh0irqmerged(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChannelctrltogFieldCh0irqmergedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChannelctrltogFieldCh0irqmergedMask)
	}
}

// RegisterCapability0Type DCP capability 0 register
type RegisterCapability0Type uint32

func (r *RegisterCapability0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCapability0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCapability0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCapability0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCapability0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCapability0FieldNumkeysShift = 0
	RegisterCapability0FieldNumkeysMask  = 0xff
)

// GetNumkeys Encoded value indicating the number of key-storage locations implemented in the design
func (r *RegisterCapability0Type) GetNumkeys() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCapability0FieldNumkeysMask) >> RegisterCapability0FieldNumkeysShift)
}

const (
	RegisterCapability0FieldNumchannelsShift = 8
	RegisterCapability0FieldNumchannelsMask  = 0xf00
)

// GetNumchannels Encoded value indicating the number of channels implemented in the design
func (r *RegisterCapability0Type) GetNumchannels() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCapability0FieldNumchannelsMask) >> RegisterCapability0FieldNumchannelsShift)
}

const (
	RegisterCapability0FieldDisableuniquekeyShift = 29
	RegisterCapability0FieldDisableuniquekeyMask  = 0x20000000
)

// GetDisableuniquekey Write to a 1 to disable the per-device unique key
func (r *RegisterCapability0Type) GetDisableuniquekey() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCapability0FieldDisableuniquekeyMask) != 0
}

// SetDisableuniquekey Write to a 1 to disable the per-device unique key
func (r *RegisterCapability0Type) SetDisableuniquekey(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCapability0FieldDisableuniquekeyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCapability0FieldDisableuniquekeyMask)
	}
}

const (
	RegisterCapability0FieldDisabledecryptShift = 31
	RegisterCapability0FieldDisabledecryptMask  = 0x80000000
)

// GetDisabledecrypt Write to 1 to disable the decryption
func (r *RegisterCapability0Type) GetDisabledecrypt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCapability0FieldDisabledecryptMask) != 0
}

// SetDisabledecrypt Write to 1 to disable the decryption
func (r *RegisterCapability0Type) SetDisabledecrypt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCapability0FieldDisabledecryptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCapability0FieldDisabledecryptMask)
	}
}

// RegisterCapability1Type DCP capability 1 register
type RegisterCapability1Type uint32

func (r *RegisterCapability1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCapability1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCapability1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCapability1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCapability1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterCapability1FieldCipher_algorithmsEnumType uint16

const (
	// RegisterCapability1FieldCipheralgorithmsEnumAes128 AES128
	RegisterCapability1FieldCipheralgorithmsEnumAes128 RegisterCapability1FieldCipher_algorithmsEnumType = 0x1

	RegisterCapability1FieldCipheralgorithmsShift = 0
	RegisterCapability1FieldCipheralgorithmsMask  = 0xffff
)

// GetCipheralgorithms One-hot field indicating which cipher algorithms are available
func (r *RegisterCapability1Type) GetCipheralgorithms() RegisterCapability1FieldCipher_algorithmsEnumType {
	return RegisterCapability1FieldCipher_algorithmsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCapability1FieldCipheralgorithmsMask) >> RegisterCapability1FieldCipheralgorithmsShift)
}

type RegisterCapability1FieldHash_algorithmsEnumType uint16

const (
	// RegisterCapability1FieldHashalgorithmsEnumSha1 SHA1
	RegisterCapability1FieldHashalgorithmsEnumSha1 RegisterCapability1FieldHash_algorithmsEnumType = 0x1

	// RegisterCapability1FieldHashalgorithmsEnumCrc32 CRC32
	RegisterCapability1FieldHashalgorithmsEnumCrc32 RegisterCapability1FieldHash_algorithmsEnumType = 0x2

	// RegisterCapability1FieldHashalgorithmsEnumSha256 SHA256
	RegisterCapability1FieldHashalgorithmsEnumSha256 RegisterCapability1FieldHash_algorithmsEnumType = 0x4

	RegisterCapability1FieldHashalgorithmsShift = 16
	RegisterCapability1FieldHashalgorithmsMask  = 0xffff0000
)

// GetHashalgorithms One-hot field indicating which hashing features are implemented in the hardware
func (r *RegisterCapability1Type) GetHashalgorithms() RegisterCapability1FieldHash_algorithmsEnumType {
	return RegisterCapability1FieldHash_algorithmsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCapability1FieldHashalgorithmsMask) >> RegisterCapability1FieldHashalgorithmsShift)
}

// RegisterContextType DCP context buffer pointer
type RegisterContextType uint32

func (r *RegisterContextType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterContextType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterContextType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterContextType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterContextType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterContextFieldAddrShift = 0
	RegisterContextFieldAddrMask  = 0xffffffff
)

// GetAddr Context pointer address
func (r *RegisterContextType) GetAddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterContextFieldAddrMask) >> RegisterContextFieldAddrShift)
}

// SetAddr Context pointer address
func (r *RegisterContextType) SetAddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterContextFieldAddrMask)|(uint32(value)<<RegisterContextFieldAddrShift))
}

// RegisterKeyType DCP key index
type RegisterKeyType uint32

func (r *RegisterKeyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKeyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKeyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKeyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKeyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKeyFieldSubwordShift = 0
	RegisterKeyFieldSubwordMask  = 0x3
)

// GetSubword Key subword pointer
func (r *RegisterKeyType) GetSubword() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKeyFieldSubwordMask) >> RegisterKeyFieldSubwordShift)
}

// SetSubword Key subword pointer
func (r *RegisterKeyType) SetSubword(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterKeyFieldSubwordMask)|(uint32(value)<<RegisterKeyFieldSubwordShift))
}

const (
	RegisterKeyFieldIndexShift = 4
	RegisterKeyFieldIndexMask  = 0x30
)

// GetIndex Key index pointer. The valid indices are 0-[number_keys].
func (r *RegisterKeyType) GetIndex() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKeyFieldIndexMask) >> RegisterKeyFieldIndexShift)
}

// SetIndex Key index pointer. The valid indices are 0-[number_keys].
func (r *RegisterKeyType) SetIndex(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterKeyFieldIndexMask)|(uint32(value)<<RegisterKeyFieldIndexShift))
}

// RegisterKeydataType DCP key data
type RegisterKeydataType uint32

func (r *RegisterKeydataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKeydataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKeydataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKeydataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKeydataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKeydataFieldDataShift = 0
	RegisterKeydataFieldDataMask  = 0xffffffff
)

// GetData Word 0 data for the key. This is the least-significant word.
func (r *RegisterKeydataType) GetData() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterKeydataFieldDataMask) >> RegisterKeydataFieldDataShift)
}

// SetData Word 0 data for the key. This is the least-significant word.
func (r *RegisterKeydataType) SetData(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterKeydataFieldDataMask)|(uint32(value)<<RegisterKeydataFieldDataShift))
}

// RegisterPacket0Type DCP work packet 0 status register
type RegisterPacket0Type uint32

func (r *RegisterPacket0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPacket0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPacket0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPacket0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPacket0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPacket0FieldAddrShift = 0
	RegisterPacket0FieldAddrMask  = 0xffffffff
)

// GetAddr Next pointer register
func (r *RegisterPacket0Type) GetAddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPacket0FieldAddrMask) >> RegisterPacket0FieldAddrShift)
}

// RegisterPacket1Type DCP work packet 1 status register
type RegisterPacket1Type uint32

func (r *RegisterPacket1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPacket1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPacket1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPacket1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPacket1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPacket1FieldInterruptShift = 0
	RegisterPacket1FieldInterruptMask  = 0x1
)

// GetInterrupt Reflects whether the channel must issue an interrupt upon the completion of the packet.
func (r *RegisterPacket1Type) GetInterrupt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPacket1FieldInterruptMask) != 0
}

const (
	RegisterPacket1FieldDecrsemaphoreShift = 1
	RegisterPacket1FieldDecrsemaphoreMask  = 0x2
)

// GetDecrsemaphore Reflects whether the channel's semaphore must be decremented at the end of the current operation
func (r *RegisterPacket1Type) GetDecrsemaphore() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPacket1FieldDecrsemaphoreMask) != 0
}

const (
	RegisterPacket1FieldChainShift = 2
	RegisterPacket1FieldChainMask  = 0x4
)

// GetChain Reflects whether the next command pointer register must be loaded into the channel's current descriptor pointer
func (r *RegisterPacket1Type) GetChain() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPacket1FieldChainMask) != 0
}

const (
	RegisterPacket1FieldChaincontiguousShift = 3
	RegisterPacket1FieldChaincontiguousMask  = 0x8
)

// GetChaincontiguous Reflects whether the next packet's address is located following this packet's payload.
func (r *RegisterPacket1Type) GetChaincontiguous() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPacket1FieldChaincontiguousMask) != 0
}

const (
	RegisterPacket1FieldEnablememcopyShift = 4
	RegisterPacket1FieldEnablememcopyMask  = 0x10
)

// GetEnablememcopy Reflects whether the selected hashing function should be enabled for this operation.
func (r *RegisterPacket1Type) GetEnablememcopy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPacket1FieldEnablememcopyMask) != 0
}

const (
	RegisterPacket1FieldEnablecipherShift = 5
	RegisterPacket1FieldEnablecipherMask  = 0x20
)

// GetEnablecipher Reflects whether the selected cipher function must be enabled for this operation.
func (r *RegisterPacket1Type) GetEnablecipher() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPacket1FieldEnablecipherMask) != 0
}

const (
	RegisterPacket1FieldEnablehashShift = 6
	RegisterPacket1FieldEnablehashMask  = 0x40
)

// GetEnablehash Reflects whether the selected hashing function must be enabled for this operation.
func (r *RegisterPacket1Type) GetEnablehash() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPacket1FieldEnablehashMask) != 0
}

const (
	RegisterPacket1FieldEnableblitShift = 7
	RegisterPacket1FieldEnableblitMask  = 0x80
)

// GetEnableblit Reflects whether the DCP must perform a blit operation
func (r *RegisterPacket1Type) GetEnableblit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPacket1FieldEnableblitMask) != 0
}

type RegisterPacket1FieldCipher_encryptEnumType bool

const (
	// RegisterPacket1FieldCipherencryptEnumDecrypt DECRYPT
	RegisterPacket1FieldCipherencryptEnumDecrypt RegisterPacket1FieldCipher_encryptEnumType = false

	// RegisterPacket1FieldCipherencryptEnumEncrypt ENCRYPT
	RegisterPacket1FieldCipherencryptEnumEncrypt RegisterPacket1FieldCipher_encryptEnumType = true

	RegisterPacket1FieldCipherencryptShift = 8
	RegisterPacket1FieldCipherencryptMask  = 0x100
)

// GetCipherencrypt When the cipher block is enabled, this bit indicates whether the operation is encryption or decryption
func (r *RegisterPacket1Type) GetCipherencrypt() RegisterPacket1FieldCipher_encryptEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPacket1FieldCipherencryptMask) != 0
}

const (
	RegisterPacket1FieldCipherinitShift = 9
	RegisterPacket1FieldCipherinitMask  = 0x200
)

// GetCipherinit Reflects whether the cipher block must load the initialization vector from the payload for this operation
func (r *RegisterPacket1Type) GetCipherinit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPacket1FieldCipherinitMask) != 0
}

const (
	RegisterPacket1FieldOtpkeyShift = 10
	RegisterPacket1FieldOtpkeyMask  = 0x400
)

// GetOtpkey Reflects whether a hardware-based key must be used
func (r *RegisterPacket1Type) GetOtpkey() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPacket1FieldOtpkeyMask) != 0
}

const (
	RegisterPacket1FieldPayloadkeyShift = 11
	RegisterPacket1FieldPayloadkeyMask  = 0x800
)

// GetPayloadkey When set, it indicates the payload contains the key
func (r *RegisterPacket1Type) GetPayloadkey() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPacket1FieldPayloadkeyMask) != 0
}

const (
	RegisterPacket1FieldHashinitShift = 12
	RegisterPacket1FieldHashinitMask  = 0x1000
)

// GetHashinit Reflects whether the current hashing block is the initial block in the hashing operation, so the hash registers must be initialized before the operation
func (r *RegisterPacket1Type) GetHashinit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPacket1FieldHashinitMask) != 0
}

const (
	RegisterPacket1FieldHashtermShift = 13
	RegisterPacket1FieldHashtermMask  = 0x2000
)

// GetHashterm Reflects whether the current hashing block is the final block in the hashing operation, so the hash padding must be applied by the hardware
func (r *RegisterPacket1Type) GetHashterm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPacket1FieldHashtermMask) != 0
}

const (
	RegisterPacket1FieldCheckhashShift = 14
	RegisterPacket1FieldCheckhashMask  = 0x4000
)

// GetCheckhash Reflects whether the calculated hash value must be compared to the hash provided in the payload.
func (r *RegisterPacket1Type) GetCheckhash() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPacket1FieldCheckhashMask) != 0
}

type RegisterPacket1FieldHash_outputEnumType bool

const (
	// RegisterPacket1FieldHashoutputEnumInput INPUT
	RegisterPacket1FieldHashoutputEnumInput RegisterPacket1FieldHash_outputEnumType = false

	// RegisterPacket1FieldHashoutputEnumOutput OUTPUT
	RegisterPacket1FieldHashoutputEnumOutput RegisterPacket1FieldHash_outputEnumType = true

	RegisterPacket1FieldHashoutputShift = 15
	RegisterPacket1FieldHashoutputMask  = 0x8000
)

// GetHashoutput When the hashing is enabled, this bit controls whether the input or output data is hashed.
func (r *RegisterPacket1Type) GetHashoutput() RegisterPacket1FieldHash_outputEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPacket1FieldHashoutputMask) != 0
}

const (
	RegisterPacket1FieldConstantfillShift = 16
	RegisterPacket1FieldConstantfillMask  = 0x10000
)

// GetConstantfill When this bit is set (MEMCOPY and BLIT modes only), the DCP simply fills the destination buffer with the value found in the source address field
func (r *RegisterPacket1Type) GetConstantfill() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPacket1FieldConstantfillMask) != 0
}

const (
	RegisterPacket1FieldTestsemairqShift = 17
	RegisterPacket1FieldTestsemairqMask  = 0x20000
)

// GetTestsemairq This bit is used to test the channel semaphore transition to 0. FOR TEST USE ONLY!
func (r *RegisterPacket1Type) GetTestsemairq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPacket1FieldTestsemairqMask) != 0
}

const (
	RegisterPacket1FieldKeybyteswapShift = 18
	RegisterPacket1FieldKeybyteswapMask  = 0x40000
)

// GetKeybyteswap Reflects whether the DCP engine swaps the key bytes (big-endian key).
func (r *RegisterPacket1Type) GetKeybyteswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPacket1FieldKeybyteswapMask) != 0
}

const (
	RegisterPacket1FieldKeywordswapShift = 19
	RegisterPacket1FieldKeywordswapMask  = 0x80000
)

// GetKeywordswap Reflects whether the DCP engine swaps the key words (big-endian key).
func (r *RegisterPacket1Type) GetKeywordswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPacket1FieldKeywordswapMask) != 0
}

const (
	RegisterPacket1FieldInputbyteswapShift = 20
	RegisterPacket1FieldInputbyteswapMask  = 0x100000
)

// GetInputbyteswap Reflects whether the DCP engine byteswaps the input data (big-endian data).
func (r *RegisterPacket1Type) GetInputbyteswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPacket1FieldInputbyteswapMask) != 0
}

const (
	RegisterPacket1FieldInputwordswapShift = 21
	RegisterPacket1FieldInputwordswapMask  = 0x200000
)

// GetInputwordswap Reflects whether the DCP engine wordswaps the input data (big-endian data).
func (r *RegisterPacket1Type) GetInputwordswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPacket1FieldInputwordswapMask) != 0
}

const (
	RegisterPacket1FieldOutputbyteswapShift = 22
	RegisterPacket1FieldOutputbyteswapMask  = 0x400000
)

// GetOutputbyteswap Reflects whether the DCP engine byteswaps the output data (big-endian data).
func (r *RegisterPacket1Type) GetOutputbyteswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPacket1FieldOutputbyteswapMask) != 0
}

const (
	RegisterPacket1FieldOutputwordswapShift = 23
	RegisterPacket1FieldOutputwordswapMask  = 0x800000
)

// GetOutputwordswap Reflects whether the DCP engine wordswaps the output data (big-endian data).
func (r *RegisterPacket1Type) GetOutputwordswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPacket1FieldOutputwordswapMask) != 0
}

const (
	RegisterPacket1FieldTagShift = 24
	RegisterPacket1FieldTagMask  = 0xff000000
)

// GetTag Packet Tag
func (r *RegisterPacket1Type) GetTag() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPacket1FieldTagMask) >> RegisterPacket1FieldTagShift)
}

// RegisterPacket2Type DCP work packet 2 status register
type RegisterPacket2Type uint32

func (r *RegisterPacket2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPacket2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPacket2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPacket2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPacket2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPacket2FieldCipher_selectEnumType uint8

const (
	// RegisterPacket2FieldCipherselectEnumAes128 AES128
	RegisterPacket2FieldCipherselectEnumAes128 RegisterPacket2FieldCipher_selectEnumType = 0x0

	RegisterPacket2FieldCipherselectShift = 0
	RegisterPacket2FieldCipherselectMask  = 0xf
)

// GetCipherselect Cipher selection field
func (r *RegisterPacket2Type) GetCipherselect() RegisterPacket2FieldCipher_selectEnumType {
	return RegisterPacket2FieldCipher_selectEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPacket2FieldCipherselectMask) >> RegisterPacket2FieldCipherselectShift)
}

type RegisterPacket2FieldCipher_modeEnumType uint8

const (
	// RegisterPacket2FieldCiphermodeEnumEcb ECB
	RegisterPacket2FieldCiphermodeEnumEcb RegisterPacket2FieldCipher_modeEnumType = 0x0

	// RegisterPacket2FieldCiphermodeEnumCbc CBC
	RegisterPacket2FieldCiphermodeEnumCbc RegisterPacket2FieldCipher_modeEnumType = 0x1

	RegisterPacket2FieldCiphermodeShift = 4
	RegisterPacket2FieldCiphermodeMask  = 0xf0
)

// GetCiphermode Cipher mode selection field. Reflects the mode of operation for the cipher operations.
func (r *RegisterPacket2Type) GetCiphermode() RegisterPacket2FieldCipher_modeEnumType {
	return RegisterPacket2FieldCipher_modeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPacket2FieldCiphermodeMask) >> RegisterPacket2FieldCiphermodeShift)
}

type RegisterPacket2FieldKey_selectEnumType uint8

const (
	// RegisterPacket2FieldKeyselectEnumKey0 KEY0
	RegisterPacket2FieldKeyselectEnumKey0 RegisterPacket2FieldKey_selectEnumType = 0x0

	// RegisterPacket2FieldKeyselectEnumKey1 KEY1
	RegisterPacket2FieldKeyselectEnumKey1 RegisterPacket2FieldKey_selectEnumType = 0x1

	// RegisterPacket2FieldKeyselectEnumKey2 KEY2
	RegisterPacket2FieldKeyselectEnumKey2 RegisterPacket2FieldKey_selectEnumType = 0x2

	// RegisterPacket2FieldKeyselectEnumKey3 KEY3
	RegisterPacket2FieldKeyselectEnumKey3 RegisterPacket2FieldKey_selectEnumType = 0x3

	// RegisterPacket2FieldKeyselectEnumUnique_key UNIQUE_KEY
	RegisterPacket2FieldKeyselectEnumUnique_key RegisterPacket2FieldKey_selectEnumType = 0xfe

	// RegisterPacket2FieldKeyselectEnumOtp_key OTP_KEY
	RegisterPacket2FieldKeyselectEnumOtp_key RegisterPacket2FieldKey_selectEnumType = 0xff

	RegisterPacket2FieldKeyselectShift = 8
	RegisterPacket2FieldKeyselectMask  = 0xff00
)

// GetKeyselect Key selection field
func (r *RegisterPacket2Type) GetKeyselect() RegisterPacket2FieldKey_selectEnumType {
	return RegisterPacket2FieldKey_selectEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPacket2FieldKeyselectMask) >> RegisterPacket2FieldKeyselectShift)
}

type RegisterPacket2FieldHash_selectEnumType uint8

const (
	// RegisterPacket2FieldHashselectEnumSha1 SHA1
	RegisterPacket2FieldHashselectEnumSha1 RegisterPacket2FieldHash_selectEnumType = 0x0

	// RegisterPacket2FieldHashselectEnumCrc32 CRC32
	RegisterPacket2FieldHashselectEnumCrc32 RegisterPacket2FieldHash_selectEnumType = 0x1

	// RegisterPacket2FieldHashselectEnumSha256 SHA256
	RegisterPacket2FieldHashselectEnumSha256 RegisterPacket2FieldHash_selectEnumType = 0x2

	RegisterPacket2FieldHashselectShift = 16
	RegisterPacket2FieldHashselectMask  = 0xf0000
)

// GetHashselect Hash Selection Field
func (r *RegisterPacket2Type) GetHashselect() RegisterPacket2FieldHash_selectEnumType {
	return RegisterPacket2FieldHash_selectEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPacket2FieldHashselectMask) >> RegisterPacket2FieldHashselectShift)
}

const (
	RegisterPacket2FieldCiphercfgShift = 24
	RegisterPacket2FieldCiphercfgMask  = 0xff000000
)

// GetCiphercfg Cipher configuration bits. Optional configuration bits are required for the ciphers.
func (r *RegisterPacket2Type) GetCiphercfg() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPacket2FieldCiphercfgMask) >> RegisterPacket2FieldCiphercfgShift)
}

// RegisterPacket3Type DCP work packet 3 status register
type RegisterPacket3Type uint32

func (r *RegisterPacket3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPacket3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPacket3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPacket3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPacket3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPacket3FieldAddrShift = 0
	RegisterPacket3FieldAddrMask  = 0xffffffff
)

// GetAddr Source buffer address pointer
func (r *RegisterPacket3Type) GetAddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPacket3FieldAddrMask) >> RegisterPacket3FieldAddrShift)
}

// RegisterPacket4Type DCP work packet 4 status register
type RegisterPacket4Type uint32

func (r *RegisterPacket4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPacket4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPacket4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPacket4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPacket4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPacket4FieldAddrShift = 0
	RegisterPacket4FieldAddrMask  = 0xffffffff
)

// GetAddr Destination buffer address pointer
func (r *RegisterPacket4Type) GetAddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPacket4FieldAddrMask) >> RegisterPacket4FieldAddrShift)
}

// RegisterPacket5Type DCP work packet 5 status register
type RegisterPacket5Type uint32

func (r *RegisterPacket5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPacket5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPacket5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPacket5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPacket5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPacket5FieldCountShift = 0
	RegisterPacket5FieldCountMask  = 0xffffffff
)

// GetCount Byte count register. This value is the working value and updates as the operation proceeds.
func (r *RegisterPacket5Type) GetCount() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPacket5FieldCountMask) >> RegisterPacket5FieldCountShift)
}

// RegisterPacket6Type DCP work packet 6 status register
type RegisterPacket6Type uint32

func (r *RegisterPacket6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPacket6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPacket6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPacket6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPacket6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPacket6FieldAddrShift = 0
	RegisterPacket6FieldAddrMask  = 0xffffffff
)

// GetAddr This regiser reflects the payload pointer for the current control packet.
func (r *RegisterPacket6Type) GetAddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPacket6FieldAddrMask) >> RegisterPacket6FieldAddrShift)
}

// RegisterCh0cmdptrType DCP channel 0 command pointer address register
type RegisterCh0cmdptrType uint32

func (r *RegisterCh0cmdptrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0cmdptrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh0cmdptrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh0cmdptrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh0cmdptrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0cmdptrFieldAddrShift = 0
	RegisterCh0cmdptrFieldAddrMask  = 0xffffffff
)

// GetAddr Pointer to the descriptor structure to be processed for channel 0.
func (r *RegisterCh0cmdptrType) GetAddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh0cmdptrFieldAddrMask) >> RegisterCh0cmdptrFieldAddrShift)
}

// SetAddr Pointer to the descriptor structure to be processed for channel 0.
func (r *RegisterCh0cmdptrType) SetAddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0cmdptrFieldAddrMask)|(uint32(value)<<RegisterCh0cmdptrFieldAddrShift))
}

// RegisterCh0semaType DCP channel 0 semaphore register
type RegisterCh0semaType uint32

func (r *RegisterCh0semaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0semaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh0semaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh0semaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh0semaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0semaFieldIncrementShift = 0
	RegisterCh0semaFieldIncrementMask  = 0xff
)

// GetIncrement The value written to this field is added to the semaphore count in an atomic way such that the simultaneous software adds and DCP hardware substracts happening on the same clock are protected
func (r *RegisterCh0semaType) GetIncrement() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh0semaFieldIncrementMask) >> RegisterCh0semaFieldIncrementShift)
}

// SetIncrement The value written to this field is added to the semaphore count in an atomic way such that the simultaneous software adds and DCP hardware substracts happening on the same clock are protected
func (r *RegisterCh0semaType) SetIncrement(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0semaFieldIncrementMask)|(uint32(value)<<RegisterCh0semaFieldIncrementShift))
}

const (
	RegisterCh0semaFieldValueShift = 16
	RegisterCh0semaFieldValueMask  = 0xff0000
)

// GetValue This read-only field shows the current (instantaneous) value of the semaphore counter.
func (r *RegisterCh0semaType) GetValue() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh0semaFieldValueMask) >> RegisterCh0semaFieldValueShift)
}

// RegisterCh0statType DCP channel 0 status register
type RegisterCh0statType uint32

func (r *RegisterCh0statType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0statType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh0statType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh0statType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh0statType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0statFieldHashmismatchShift = 1
	RegisterCh0statFieldHashmismatchMask  = 0x2
)

// GetHashmismatch This bit indicates that a hashing check operation mismatched for the control packets that enable the HASH_CHECK bit
func (r *RegisterCh0statType) GetHashmismatch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0statFieldHashmismatchMask) != 0
}

// SetHashmismatch This bit indicates that a hashing check operation mismatched for the control packets that enable the HASH_CHECK bit
func (r *RegisterCh0statType) SetHashmismatch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0statFieldHashmismatchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0statFieldHashmismatchMask)
	}
}

const (
	RegisterCh0statFieldErrorsetupShift = 2
	RegisterCh0statFieldErrorsetupMask  = 0x4
)

// GetErrorsetup This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)
func (r *RegisterCh0statType) GetErrorsetup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0statFieldErrorsetupMask) != 0
}

// SetErrorsetup This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)
func (r *RegisterCh0statType) SetErrorsetup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0statFieldErrorsetupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0statFieldErrorsetupMask)
	}
}

const (
	RegisterCh0statFieldErrorpacketShift = 3
	RegisterCh0statFieldErrorpacketMask  = 0x8
)

// GetErrorpacket This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet payload
func (r *RegisterCh0statType) GetErrorpacket() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0statFieldErrorpacketMask) != 0
}

// SetErrorpacket This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet payload
func (r *RegisterCh0statType) SetErrorpacket(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0statFieldErrorpacketMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0statFieldErrorpacketMask)
	}
}

const (
	RegisterCh0statFieldErrorsrcShift = 4
	RegisterCh0statFieldErrorsrcMask  = 0x10
)

// GetErrorsrc This bit indicates that a bus error occurred when reading from the source buffer
func (r *RegisterCh0statType) GetErrorsrc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0statFieldErrorsrcMask) != 0
}

// SetErrorsrc This bit indicates that a bus error occurred when reading from the source buffer
func (r *RegisterCh0statType) SetErrorsrc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0statFieldErrorsrcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0statFieldErrorsrcMask)
	}
}

const (
	RegisterCh0statFieldErrordstShift = 5
	RegisterCh0statFieldErrordstMask  = 0x20
)

// GetErrordst This bit indicates that a bus error occurred when storing to the destination buffer
func (r *RegisterCh0statType) GetErrordst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0statFieldErrordstMask) != 0
}

// SetErrordst This bit indicates that a bus error occurred when storing to the destination buffer
func (r *RegisterCh0statType) SetErrordst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0statFieldErrordstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0statFieldErrordstMask)
	}
}

const (
	RegisterCh0statFieldErrorpagefaultShift = 6
	RegisterCh0statFieldErrorpagefaultMask  = 0x40
)

// GetErrorpagefault This bit indicates that a page fault occurred while converting a virtual address to a physical address
func (r *RegisterCh0statType) GetErrorpagefault() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0statFieldErrorpagefaultMask) != 0
}

// SetErrorpagefault This bit indicates that a page fault occurred while converting a virtual address to a physical address
func (r *RegisterCh0statType) SetErrorpagefault(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0statFieldErrorpagefaultMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0statFieldErrorpagefaultMask)
	}
}

type RegisterCh0statFieldError_codeEnumType uint8

const (
	// RegisterCh0statFieldErrorcodeEnumNext_chain_is_0 Error signalled because the next pointer is 0x00000000
	RegisterCh0statFieldErrorcodeEnumNext_chain_is_0 RegisterCh0statFieldError_codeEnumType = 0x1

	// RegisterCh0statFieldErrorcodeEnumNo_chain Error signalled because the semaphore is non-zero and neither chain bit is set
	RegisterCh0statFieldErrorcodeEnumNo_chain RegisterCh0statFieldError_codeEnumType = 0x2

	// RegisterCh0statFieldErrorcodeEnumContext_error Error signalled because an error is reported reading/writing the context buffer
	RegisterCh0statFieldErrorcodeEnumContext_error RegisterCh0statFieldError_codeEnumType = 0x3

	// RegisterCh0statFieldErrorcodeEnumPayload_error Error signalled because an error is reported reading/writing the payload
	RegisterCh0statFieldErrorcodeEnumPayload_error RegisterCh0statFieldError_codeEnumType = 0x4

	// RegisterCh0statFieldErrorcodeEnumInvalid_mode Error signalled because the control packet specifies an invalid mode select (for instance, blit + hash)
	RegisterCh0statFieldErrorcodeEnumInvalid_mode RegisterCh0statFieldError_codeEnumType = 0x5

	RegisterCh0statFieldErrorcodeShift = 16
	RegisterCh0statFieldErrorcodeMask  = 0xff0000
)

// GetErrorcode Indicates the additional error codes for some of the error conditions
func (r *RegisterCh0statType) GetErrorcode() RegisterCh0statFieldError_codeEnumType {
	return RegisterCh0statFieldError_codeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh0statFieldErrorcodeMask) >> RegisterCh0statFieldErrorcodeShift)
}

// SetErrorcode Indicates the additional error codes for some of the error conditions
func (r *RegisterCh0statType) SetErrorcode(value RegisterCh0statFieldError_codeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0statFieldErrorcodeMask)|(uint32(value)<<RegisterCh0statFieldErrorcodeShift))
}

const (
	RegisterCh0statFieldTagShift = 24
	RegisterCh0statFieldTagMask  = 0xff000000
)

// GetTag Indicates the tag from the last completed packet in the command structure
func (r *RegisterCh0statType) GetTag() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh0statFieldTagMask) >> RegisterCh0statFieldTagShift)
}

// RegisterCh0statsetType DCP channel 0 status register
type RegisterCh0statsetType uint32

func (r *RegisterCh0statsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0statsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh0statsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh0statsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh0statsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0statsetFieldHashmismatchShift = 1
	RegisterCh0statsetFieldHashmismatchMask  = 0x2
)

// GetHashmismatch This bit indicates that a hashing check operation mismatched for the control packets that enable the HASH_CHECK bit
func (r *RegisterCh0statsetType) GetHashmismatch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0statsetFieldHashmismatchMask) != 0
}

// SetHashmismatch This bit indicates that a hashing check operation mismatched for the control packets that enable the HASH_CHECK bit
func (r *RegisterCh0statsetType) SetHashmismatch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0statsetFieldHashmismatchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0statsetFieldHashmismatchMask)
	}
}

const (
	RegisterCh0statsetFieldErrorsetupShift = 2
	RegisterCh0statsetFieldErrorsetupMask  = 0x4
)

// GetErrorsetup This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)
func (r *RegisterCh0statsetType) GetErrorsetup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0statsetFieldErrorsetupMask) != 0
}

// SetErrorsetup This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)
func (r *RegisterCh0statsetType) SetErrorsetup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0statsetFieldErrorsetupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0statsetFieldErrorsetupMask)
	}
}

const (
	RegisterCh0statsetFieldErrorpacketShift = 3
	RegisterCh0statsetFieldErrorpacketMask  = 0x8
)

// GetErrorpacket This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet payload
func (r *RegisterCh0statsetType) GetErrorpacket() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0statsetFieldErrorpacketMask) != 0
}

// SetErrorpacket This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet payload
func (r *RegisterCh0statsetType) SetErrorpacket(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0statsetFieldErrorpacketMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0statsetFieldErrorpacketMask)
	}
}

const (
	RegisterCh0statsetFieldErrorsrcShift = 4
	RegisterCh0statsetFieldErrorsrcMask  = 0x10
)

// GetErrorsrc This bit indicates that a bus error occurred when reading from the source buffer
func (r *RegisterCh0statsetType) GetErrorsrc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0statsetFieldErrorsrcMask) != 0
}

// SetErrorsrc This bit indicates that a bus error occurred when reading from the source buffer
func (r *RegisterCh0statsetType) SetErrorsrc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0statsetFieldErrorsrcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0statsetFieldErrorsrcMask)
	}
}

const (
	RegisterCh0statsetFieldErrordstShift = 5
	RegisterCh0statsetFieldErrordstMask  = 0x20
)

// GetErrordst This bit indicates that a bus error occurred when storing to the destination buffer
func (r *RegisterCh0statsetType) GetErrordst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0statsetFieldErrordstMask) != 0
}

// SetErrordst This bit indicates that a bus error occurred when storing to the destination buffer
func (r *RegisterCh0statsetType) SetErrordst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0statsetFieldErrordstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0statsetFieldErrordstMask)
	}
}

const (
	RegisterCh0statsetFieldErrorpagefaultShift = 6
	RegisterCh0statsetFieldErrorpagefaultMask  = 0x40
)

// GetErrorpagefault This bit indicates that a page fault occurred while converting a virtual address to a physical address
func (r *RegisterCh0statsetType) GetErrorpagefault() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0statsetFieldErrorpagefaultMask) != 0
}

// SetErrorpagefault This bit indicates that a page fault occurred while converting a virtual address to a physical address
func (r *RegisterCh0statsetType) SetErrorpagefault(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0statsetFieldErrorpagefaultMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0statsetFieldErrorpagefaultMask)
	}
}

type RegisterCh0statsetFieldError_codeEnumType uint8

const (
	// RegisterCh0statsetFieldErrorcodeEnumNext_chain_is_0 Error signalled because the next pointer is 0x00000000
	RegisterCh0statsetFieldErrorcodeEnumNext_chain_is_0 RegisterCh0statsetFieldError_codeEnumType = 0x1

	// RegisterCh0statsetFieldErrorcodeEnumNo_chain Error signalled because the semaphore is non-zero and neither chain bit is set
	RegisterCh0statsetFieldErrorcodeEnumNo_chain RegisterCh0statsetFieldError_codeEnumType = 0x2

	// RegisterCh0statsetFieldErrorcodeEnumContext_error Error signalled because an error is reported reading/writing the context buffer
	RegisterCh0statsetFieldErrorcodeEnumContext_error RegisterCh0statsetFieldError_codeEnumType = 0x3

	// RegisterCh0statsetFieldErrorcodeEnumPayload_error Error signalled because an error is reported reading/writing the payload
	RegisterCh0statsetFieldErrorcodeEnumPayload_error RegisterCh0statsetFieldError_codeEnumType = 0x4

	// RegisterCh0statsetFieldErrorcodeEnumInvalid_mode Error signalled because the control packet specifies an invalid mode select (for instance, blit + hash)
	RegisterCh0statsetFieldErrorcodeEnumInvalid_mode RegisterCh0statsetFieldError_codeEnumType = 0x5

	RegisterCh0statsetFieldErrorcodeShift = 16
	RegisterCh0statsetFieldErrorcodeMask  = 0xff0000
)

// GetErrorcode Indicates the additional error codes for some of the error conditions
func (r *RegisterCh0statsetType) GetErrorcode() RegisterCh0statsetFieldError_codeEnumType {
	return RegisterCh0statsetFieldError_codeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh0statsetFieldErrorcodeMask) >> RegisterCh0statsetFieldErrorcodeShift)
}

// SetErrorcode Indicates the additional error codes for some of the error conditions
func (r *RegisterCh0statsetType) SetErrorcode(value RegisterCh0statsetFieldError_codeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0statsetFieldErrorcodeMask)|(uint32(value)<<RegisterCh0statsetFieldErrorcodeShift))
}

const (
	RegisterCh0statsetFieldTagShift = 24
	RegisterCh0statsetFieldTagMask  = 0xff000000
)

// GetTag Indicates the tag from the last completed packet in the command structure
func (r *RegisterCh0statsetType) GetTag() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh0statsetFieldTagMask) >> RegisterCh0statsetFieldTagShift)
}

// RegisterCh0statclrType DCP channel 0 status register
type RegisterCh0statclrType uint32

func (r *RegisterCh0statclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0statclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh0statclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh0statclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh0statclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0statclrFieldHashmismatchShift = 1
	RegisterCh0statclrFieldHashmismatchMask  = 0x2
)

// GetHashmismatch This bit indicates that a hashing check operation mismatched for the control packets that enable the HASH_CHECK bit
func (r *RegisterCh0statclrType) GetHashmismatch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0statclrFieldHashmismatchMask) != 0
}

// SetHashmismatch This bit indicates that a hashing check operation mismatched for the control packets that enable the HASH_CHECK bit
func (r *RegisterCh0statclrType) SetHashmismatch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0statclrFieldHashmismatchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0statclrFieldHashmismatchMask)
	}
}

const (
	RegisterCh0statclrFieldErrorsetupShift = 2
	RegisterCh0statclrFieldErrorsetupMask  = 0x4
)

// GetErrorsetup This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)
func (r *RegisterCh0statclrType) GetErrorsetup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0statclrFieldErrorsetupMask) != 0
}

// SetErrorsetup This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)
func (r *RegisterCh0statclrType) SetErrorsetup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0statclrFieldErrorsetupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0statclrFieldErrorsetupMask)
	}
}

const (
	RegisterCh0statclrFieldErrorpacketShift = 3
	RegisterCh0statclrFieldErrorpacketMask  = 0x8
)

// GetErrorpacket This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet payload
func (r *RegisterCh0statclrType) GetErrorpacket() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0statclrFieldErrorpacketMask) != 0
}

// SetErrorpacket This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet payload
func (r *RegisterCh0statclrType) SetErrorpacket(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0statclrFieldErrorpacketMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0statclrFieldErrorpacketMask)
	}
}

const (
	RegisterCh0statclrFieldErrorsrcShift = 4
	RegisterCh0statclrFieldErrorsrcMask  = 0x10
)

// GetErrorsrc This bit indicates that a bus error occurred when reading from the source buffer
func (r *RegisterCh0statclrType) GetErrorsrc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0statclrFieldErrorsrcMask) != 0
}

// SetErrorsrc This bit indicates that a bus error occurred when reading from the source buffer
func (r *RegisterCh0statclrType) SetErrorsrc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0statclrFieldErrorsrcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0statclrFieldErrorsrcMask)
	}
}

const (
	RegisterCh0statclrFieldErrordstShift = 5
	RegisterCh0statclrFieldErrordstMask  = 0x20
)

// GetErrordst This bit indicates that a bus error occurred when storing to the destination buffer
func (r *RegisterCh0statclrType) GetErrordst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0statclrFieldErrordstMask) != 0
}

// SetErrordst This bit indicates that a bus error occurred when storing to the destination buffer
func (r *RegisterCh0statclrType) SetErrordst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0statclrFieldErrordstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0statclrFieldErrordstMask)
	}
}

const (
	RegisterCh0statclrFieldErrorpagefaultShift = 6
	RegisterCh0statclrFieldErrorpagefaultMask  = 0x40
)

// GetErrorpagefault This bit indicates that a page fault occurred while converting a virtual address to a physical address
func (r *RegisterCh0statclrType) GetErrorpagefault() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0statclrFieldErrorpagefaultMask) != 0
}

// SetErrorpagefault This bit indicates that a page fault occurred while converting a virtual address to a physical address
func (r *RegisterCh0statclrType) SetErrorpagefault(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0statclrFieldErrorpagefaultMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0statclrFieldErrorpagefaultMask)
	}
}

type RegisterCh0statclrFieldError_codeEnumType uint8

const (
	// RegisterCh0statclrFieldErrorcodeEnumNext_chain_is_0 Error signalled because the next pointer is 0x00000000
	RegisterCh0statclrFieldErrorcodeEnumNext_chain_is_0 RegisterCh0statclrFieldError_codeEnumType = 0x1

	// RegisterCh0statclrFieldErrorcodeEnumNo_chain Error signalled because the semaphore is non-zero and neither chain bit is set
	RegisterCh0statclrFieldErrorcodeEnumNo_chain RegisterCh0statclrFieldError_codeEnumType = 0x2

	// RegisterCh0statclrFieldErrorcodeEnumContext_error Error signalled because an error is reported reading/writing the context buffer
	RegisterCh0statclrFieldErrorcodeEnumContext_error RegisterCh0statclrFieldError_codeEnumType = 0x3

	// RegisterCh0statclrFieldErrorcodeEnumPayload_error Error signalled because an error is reported reading/writing the payload
	RegisterCh0statclrFieldErrorcodeEnumPayload_error RegisterCh0statclrFieldError_codeEnumType = 0x4

	// RegisterCh0statclrFieldErrorcodeEnumInvalid_mode Error signalled because the control packet specifies an invalid mode select (for instance, blit + hash)
	RegisterCh0statclrFieldErrorcodeEnumInvalid_mode RegisterCh0statclrFieldError_codeEnumType = 0x5

	RegisterCh0statclrFieldErrorcodeShift = 16
	RegisterCh0statclrFieldErrorcodeMask  = 0xff0000
)

// GetErrorcode Indicates the additional error codes for some of the error conditions
func (r *RegisterCh0statclrType) GetErrorcode() RegisterCh0statclrFieldError_codeEnumType {
	return RegisterCh0statclrFieldError_codeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh0statclrFieldErrorcodeMask) >> RegisterCh0statclrFieldErrorcodeShift)
}

// SetErrorcode Indicates the additional error codes for some of the error conditions
func (r *RegisterCh0statclrType) SetErrorcode(value RegisterCh0statclrFieldError_codeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0statclrFieldErrorcodeMask)|(uint32(value)<<RegisterCh0statclrFieldErrorcodeShift))
}

const (
	RegisterCh0statclrFieldTagShift = 24
	RegisterCh0statclrFieldTagMask  = 0xff000000
)

// GetTag Indicates the tag from the last completed packet in the command structure
func (r *RegisterCh0statclrType) GetTag() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh0statclrFieldTagMask) >> RegisterCh0statclrFieldTagShift)
}

// RegisterCh0stattogType DCP channel 0 status register
type RegisterCh0stattogType uint32

func (r *RegisterCh0stattogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0stattogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh0stattogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh0stattogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh0stattogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0stattogFieldHashmismatchShift = 1
	RegisterCh0stattogFieldHashmismatchMask  = 0x2
)

// GetHashmismatch This bit indicates that a hashing check operation mismatched for the control packets that enable the HASH_CHECK bit
func (r *RegisterCh0stattogType) GetHashmismatch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0stattogFieldHashmismatchMask) != 0
}

// SetHashmismatch This bit indicates that a hashing check operation mismatched for the control packets that enable the HASH_CHECK bit
func (r *RegisterCh0stattogType) SetHashmismatch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0stattogFieldHashmismatchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0stattogFieldHashmismatchMask)
	}
}

const (
	RegisterCh0stattogFieldErrorsetupShift = 2
	RegisterCh0stattogFieldErrorsetupMask  = 0x4
)

// GetErrorsetup This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)
func (r *RegisterCh0stattogType) GetErrorsetup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0stattogFieldErrorsetupMask) != 0
}

// SetErrorsetup This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)
func (r *RegisterCh0stattogType) SetErrorsetup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0stattogFieldErrorsetupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0stattogFieldErrorsetupMask)
	}
}

const (
	RegisterCh0stattogFieldErrorpacketShift = 3
	RegisterCh0stattogFieldErrorpacketMask  = 0x8
)

// GetErrorpacket This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet payload
func (r *RegisterCh0stattogType) GetErrorpacket() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0stattogFieldErrorpacketMask) != 0
}

// SetErrorpacket This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet payload
func (r *RegisterCh0stattogType) SetErrorpacket(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0stattogFieldErrorpacketMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0stattogFieldErrorpacketMask)
	}
}

const (
	RegisterCh0stattogFieldErrorsrcShift = 4
	RegisterCh0stattogFieldErrorsrcMask  = 0x10
)

// GetErrorsrc This bit indicates that a bus error occurred when reading from the source buffer
func (r *RegisterCh0stattogType) GetErrorsrc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0stattogFieldErrorsrcMask) != 0
}

// SetErrorsrc This bit indicates that a bus error occurred when reading from the source buffer
func (r *RegisterCh0stattogType) SetErrorsrc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0stattogFieldErrorsrcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0stattogFieldErrorsrcMask)
	}
}

const (
	RegisterCh0stattogFieldErrordstShift = 5
	RegisterCh0stattogFieldErrordstMask  = 0x20
)

// GetErrordst This bit indicates that a bus error occurred when storing to the destination buffer
func (r *RegisterCh0stattogType) GetErrordst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0stattogFieldErrordstMask) != 0
}

// SetErrordst This bit indicates that a bus error occurred when storing to the destination buffer
func (r *RegisterCh0stattogType) SetErrordst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0stattogFieldErrordstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0stattogFieldErrordstMask)
	}
}

const (
	RegisterCh0stattogFieldErrorpagefaultShift = 6
	RegisterCh0stattogFieldErrorpagefaultMask  = 0x40
)

// GetErrorpagefault This bit indicates that a page fault occurred while converting a virtual address to a physical address
func (r *RegisterCh0stattogType) GetErrorpagefault() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh0stattogFieldErrorpagefaultMask) != 0
}

// SetErrorpagefault This bit indicates that a page fault occurred while converting a virtual address to a physical address
func (r *RegisterCh0stattogType) SetErrorpagefault(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh0stattogFieldErrorpagefaultMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh0stattogFieldErrorpagefaultMask)
	}
}

type RegisterCh0stattogFieldError_codeEnumType uint8

const (
	// RegisterCh0stattogFieldErrorcodeEnumNext_chain_is_0 Error signalled because the next pointer is 0x00000000
	RegisterCh0stattogFieldErrorcodeEnumNext_chain_is_0 RegisterCh0stattogFieldError_codeEnumType = 0x1

	// RegisterCh0stattogFieldErrorcodeEnumNo_chain Error signalled because the semaphore is non-zero and neither chain bit is set
	RegisterCh0stattogFieldErrorcodeEnumNo_chain RegisterCh0stattogFieldError_codeEnumType = 0x2

	// RegisterCh0stattogFieldErrorcodeEnumContext_error Error signalled because an error is reported reading/writing the context buffer
	RegisterCh0stattogFieldErrorcodeEnumContext_error RegisterCh0stattogFieldError_codeEnumType = 0x3

	// RegisterCh0stattogFieldErrorcodeEnumPayload_error Error signalled because an error is reported reading/writing the payload
	RegisterCh0stattogFieldErrorcodeEnumPayload_error RegisterCh0stattogFieldError_codeEnumType = 0x4

	// RegisterCh0stattogFieldErrorcodeEnumInvalid_mode Error signalled because the control packet specifies an invalid mode select (for instance, blit + hash)
	RegisterCh0stattogFieldErrorcodeEnumInvalid_mode RegisterCh0stattogFieldError_codeEnumType = 0x5

	RegisterCh0stattogFieldErrorcodeShift = 16
	RegisterCh0stattogFieldErrorcodeMask  = 0xff0000
)

// GetErrorcode Indicates the additional error codes for some of the error conditions
func (r *RegisterCh0stattogType) GetErrorcode() RegisterCh0stattogFieldError_codeEnumType {
	return RegisterCh0stattogFieldError_codeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh0stattogFieldErrorcodeMask) >> RegisterCh0stattogFieldErrorcodeShift)
}

// SetErrorcode Indicates the additional error codes for some of the error conditions
func (r *RegisterCh0stattogType) SetErrorcode(value RegisterCh0stattogFieldError_codeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0stattogFieldErrorcodeMask)|(uint32(value)<<RegisterCh0stattogFieldErrorcodeShift))
}

const (
	RegisterCh0stattogFieldTagShift = 24
	RegisterCh0stattogFieldTagMask  = 0xff000000
)

// GetTag Indicates the tag from the last completed packet in the command structure
func (r *RegisterCh0stattogType) GetTag() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh0stattogFieldTagMask) >> RegisterCh0stattogFieldTagShift)
}

// RegisterCh0optsType DCP channel 0 options register
type RegisterCh0optsType uint32

func (r *RegisterCh0optsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0optsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh0optsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh0optsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh0optsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0optsFieldRecoverytimerShift = 0
	RegisterCh0optsFieldRecoverytimerMask  = 0xffff
)

// GetRecoverytimer This field indicates the recovery time for the channel
func (r *RegisterCh0optsType) GetRecoverytimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh0optsFieldRecoverytimerMask) >> RegisterCh0optsFieldRecoverytimerShift)
}

// SetRecoverytimer This field indicates the recovery time for the channel
func (r *RegisterCh0optsType) SetRecoverytimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0optsFieldRecoverytimerMask)|(uint32(value)<<RegisterCh0optsFieldRecoverytimerShift))
}

// RegisterCh0optssetType DCP channel 0 options register
type RegisterCh0optssetType uint32

func (r *RegisterCh0optssetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0optssetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh0optssetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh0optssetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh0optssetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0optssetFieldRecoverytimerShift = 0
	RegisterCh0optssetFieldRecoverytimerMask  = 0xffff
)

// GetRecoverytimer This field indicates the recovery time for the channel
func (r *RegisterCh0optssetType) GetRecoverytimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh0optssetFieldRecoverytimerMask) >> RegisterCh0optssetFieldRecoverytimerShift)
}

// SetRecoverytimer This field indicates the recovery time for the channel
func (r *RegisterCh0optssetType) SetRecoverytimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0optssetFieldRecoverytimerMask)|(uint32(value)<<RegisterCh0optssetFieldRecoverytimerShift))
}

// RegisterCh0optsclrType DCP channel 0 options register
type RegisterCh0optsclrType uint32

func (r *RegisterCh0optsclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0optsclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh0optsclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh0optsclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh0optsclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0optsclrFieldRecoverytimerShift = 0
	RegisterCh0optsclrFieldRecoverytimerMask  = 0xffff
)

// GetRecoverytimer This field indicates the recovery time for the channel
func (r *RegisterCh0optsclrType) GetRecoverytimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh0optsclrFieldRecoverytimerMask) >> RegisterCh0optsclrFieldRecoverytimerShift)
}

// SetRecoverytimer This field indicates the recovery time for the channel
func (r *RegisterCh0optsclrType) SetRecoverytimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0optsclrFieldRecoverytimerMask)|(uint32(value)<<RegisterCh0optsclrFieldRecoverytimerShift))
}

// RegisterCh0optstogType DCP channel 0 options register
type RegisterCh0optstogType uint32

func (r *RegisterCh0optstogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh0optstogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh0optstogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh0optstogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh0optstogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh0optstogFieldRecoverytimerShift = 0
	RegisterCh0optstogFieldRecoverytimerMask  = 0xffff
)

// GetRecoverytimer This field indicates the recovery time for the channel
func (r *RegisterCh0optstogType) GetRecoverytimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh0optstogFieldRecoverytimerMask) >> RegisterCh0optstogFieldRecoverytimerShift)
}

// SetRecoverytimer This field indicates the recovery time for the channel
func (r *RegisterCh0optstogType) SetRecoverytimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh0optstogFieldRecoverytimerMask)|(uint32(value)<<RegisterCh0optstogFieldRecoverytimerShift))
}

// RegisterCh1cmdptrType DCP channel 1 command pointer address register
type RegisterCh1cmdptrType uint32

func (r *RegisterCh1cmdptrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1cmdptrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh1cmdptrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh1cmdptrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh1cmdptrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1cmdptrFieldAddrShift = 0
	RegisterCh1cmdptrFieldAddrMask  = 0xffffffff
)

// GetAddr Pointer to the descriptor structure to be processed for channel 1.
func (r *RegisterCh1cmdptrType) GetAddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh1cmdptrFieldAddrMask) >> RegisterCh1cmdptrFieldAddrShift)
}

// SetAddr Pointer to the descriptor structure to be processed for channel 1.
func (r *RegisterCh1cmdptrType) SetAddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1cmdptrFieldAddrMask)|(uint32(value)<<RegisterCh1cmdptrFieldAddrShift))
}

// RegisterCh1semaType DCP channel 1 semaphore register
type RegisterCh1semaType uint32

func (r *RegisterCh1semaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1semaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh1semaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh1semaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh1semaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1semaFieldIncrementShift = 0
	RegisterCh1semaFieldIncrementMask  = 0xff
)

// GetIncrement The value written to this field is added to the semaphore count in an atomic way, such that the simultaneous software adds and the DCP hardware substracts happening on the same clock are protected
func (r *RegisterCh1semaType) GetIncrement() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh1semaFieldIncrementMask) >> RegisterCh1semaFieldIncrementShift)
}

// SetIncrement The value written to this field is added to the semaphore count in an atomic way, such that the simultaneous software adds and the DCP hardware substracts happening on the same clock are protected
func (r *RegisterCh1semaType) SetIncrement(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1semaFieldIncrementMask)|(uint32(value)<<RegisterCh1semaFieldIncrementShift))
}

const (
	RegisterCh1semaFieldValueShift = 16
	RegisterCh1semaFieldValueMask  = 0xff0000
)

// GetValue This read-only field shows the current (instantaneous) value of the semaphore counter.
func (r *RegisterCh1semaType) GetValue() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh1semaFieldValueMask) >> RegisterCh1semaFieldValueShift)
}

// RegisterCh1statType DCP channel 1 status register
type RegisterCh1statType uint32

func (r *RegisterCh1statType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1statType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh1statType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh1statType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh1statType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1statFieldHashmismatchShift = 1
	RegisterCh1statFieldHashmismatchMask  = 0x2
)

// GetHashmismatch This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit
func (r *RegisterCh1statType) GetHashmismatch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1statFieldHashmismatchMask) != 0
}

// SetHashmismatch This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit
func (r *RegisterCh1statType) SetHashmismatch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1statFieldHashmismatchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1statFieldHashmismatchMask)
	}
}

const (
	RegisterCh1statFieldErrorsetupShift = 2
	RegisterCh1statFieldErrorsetupMask  = 0x4
)

// GetErrorsetup This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)
func (r *RegisterCh1statType) GetErrorsetup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1statFieldErrorsetupMask) != 0
}

// SetErrorsetup This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)
func (r *RegisterCh1statType) SetErrorsetup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1statFieldErrorsetupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1statFieldErrorsetupMask)
	}
}

const (
	RegisterCh1statFieldErrorpacketShift = 3
	RegisterCh1statFieldErrorpacketMask  = 0x8
)

// GetErrorpacket This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet paylaod
func (r *RegisterCh1statType) GetErrorpacket() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1statFieldErrorpacketMask) != 0
}

// SetErrorpacket This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet paylaod
func (r *RegisterCh1statType) SetErrorpacket(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1statFieldErrorpacketMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1statFieldErrorpacketMask)
	}
}

const (
	RegisterCh1statFieldErrorsrcShift = 4
	RegisterCh1statFieldErrorsrcMask  = 0x10
)

// GetErrorsrc This bit indicates that a bus error occurred when reading from the source buffer
func (r *RegisterCh1statType) GetErrorsrc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1statFieldErrorsrcMask) != 0
}

// SetErrorsrc This bit indicates that a bus error occurred when reading from the source buffer
func (r *RegisterCh1statType) SetErrorsrc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1statFieldErrorsrcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1statFieldErrorsrcMask)
	}
}

const (
	RegisterCh1statFieldErrordstShift = 5
	RegisterCh1statFieldErrordstMask  = 0x20
)

// GetErrordst This bit indicates that a bus error occurred when storing to the destination buffer
func (r *RegisterCh1statType) GetErrordst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1statFieldErrordstMask) != 0
}

// SetErrordst This bit indicates that a bus error occurred when storing to the destination buffer
func (r *RegisterCh1statType) SetErrordst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1statFieldErrordstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1statFieldErrordstMask)
	}
}

const (
	RegisterCh1statFieldErrorpagefaultShift = 6
	RegisterCh1statFieldErrorpagefaultMask  = 0x40
)

// GetErrorpagefault This bit indicates that a page fault occurred while converting a virtual address to a physical address
func (r *RegisterCh1statType) GetErrorpagefault() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1statFieldErrorpagefaultMask) != 0
}

// SetErrorpagefault This bit indicates that a page fault occurred while converting a virtual address to a physical address
func (r *RegisterCh1statType) SetErrorpagefault(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1statFieldErrorpagefaultMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1statFieldErrorpagefaultMask)
	}
}

type RegisterCh1statFieldError_codeEnumType uint8

const (
	// RegisterCh1statFieldErrorcodeEnumNext_chain_is_0 Error is signalled because the next pointer is 0x00000000.
	RegisterCh1statFieldErrorcodeEnumNext_chain_is_0 RegisterCh1statFieldError_codeEnumType = 0x1

	// RegisterCh1statFieldErrorcodeEnumNo_chain Error is signalled because the semaphore is of a non-zero value and neither of the chain bits is set.
	RegisterCh1statFieldErrorcodeEnumNo_chain RegisterCh1statFieldError_codeEnumType = 0x2

	// RegisterCh1statFieldErrorcodeEnumContext_error Error is signalled because an error was reported when reading/writing the context buffer.
	RegisterCh1statFieldErrorcodeEnumContext_error RegisterCh1statFieldError_codeEnumType = 0x3

	// RegisterCh1statFieldErrorcodeEnumPayload_error Error is signalled because an error was reported when reading/writing the payload.
	RegisterCh1statFieldErrorcodeEnumPayload_error RegisterCh1statFieldError_codeEnumType = 0x4

	// RegisterCh1statFieldErrorcodeEnumInvalid_mode Error is signalled because the control packet specifies an invalid mode select (for example, blit + hash).
	RegisterCh1statFieldErrorcodeEnumInvalid_mode RegisterCh1statFieldError_codeEnumType = 0x5

	RegisterCh1statFieldErrorcodeShift = 16
	RegisterCh1statFieldErrorcodeMask  = 0xff0000
)

// GetErrorcode Indicates the additional error codes for some of the error conditions.
func (r *RegisterCh1statType) GetErrorcode() RegisterCh1statFieldError_codeEnumType {
	return RegisterCh1statFieldError_codeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh1statFieldErrorcodeMask) >> RegisterCh1statFieldErrorcodeShift)
}

// SetErrorcode Indicates the additional error codes for some of the error conditions.
func (r *RegisterCh1statType) SetErrorcode(value RegisterCh1statFieldError_codeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1statFieldErrorcodeMask)|(uint32(value)<<RegisterCh1statFieldErrorcodeShift))
}

const (
	RegisterCh1statFieldTagShift = 24
	RegisterCh1statFieldTagMask  = 0xff000000
)

// GetTag Indicates the tag from the last completed packet in the command structure.
func (r *RegisterCh1statType) GetTag() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh1statFieldTagMask) >> RegisterCh1statFieldTagShift)
}

// RegisterCh1statsetType DCP channel 1 status register
type RegisterCh1statsetType uint32

func (r *RegisterCh1statsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1statsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh1statsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh1statsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh1statsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1statsetFieldHashmismatchShift = 1
	RegisterCh1statsetFieldHashmismatchMask  = 0x2
)

// GetHashmismatch This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit
func (r *RegisterCh1statsetType) GetHashmismatch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1statsetFieldHashmismatchMask) != 0
}

// SetHashmismatch This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit
func (r *RegisterCh1statsetType) SetHashmismatch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1statsetFieldHashmismatchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1statsetFieldHashmismatchMask)
	}
}

const (
	RegisterCh1statsetFieldErrorsetupShift = 2
	RegisterCh1statsetFieldErrorsetupMask  = 0x4
)

// GetErrorsetup This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)
func (r *RegisterCh1statsetType) GetErrorsetup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1statsetFieldErrorsetupMask) != 0
}

// SetErrorsetup This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)
func (r *RegisterCh1statsetType) SetErrorsetup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1statsetFieldErrorsetupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1statsetFieldErrorsetupMask)
	}
}

const (
	RegisterCh1statsetFieldErrorpacketShift = 3
	RegisterCh1statsetFieldErrorpacketMask  = 0x8
)

// GetErrorpacket This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet paylaod
func (r *RegisterCh1statsetType) GetErrorpacket() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1statsetFieldErrorpacketMask) != 0
}

// SetErrorpacket This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet paylaod
func (r *RegisterCh1statsetType) SetErrorpacket(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1statsetFieldErrorpacketMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1statsetFieldErrorpacketMask)
	}
}

const (
	RegisterCh1statsetFieldErrorsrcShift = 4
	RegisterCh1statsetFieldErrorsrcMask  = 0x10
)

// GetErrorsrc This bit indicates that a bus error occurred when reading from the source buffer
func (r *RegisterCh1statsetType) GetErrorsrc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1statsetFieldErrorsrcMask) != 0
}

// SetErrorsrc This bit indicates that a bus error occurred when reading from the source buffer
func (r *RegisterCh1statsetType) SetErrorsrc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1statsetFieldErrorsrcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1statsetFieldErrorsrcMask)
	}
}

const (
	RegisterCh1statsetFieldErrordstShift = 5
	RegisterCh1statsetFieldErrordstMask  = 0x20
)

// GetErrordst This bit indicates that a bus error occurred when storing to the destination buffer
func (r *RegisterCh1statsetType) GetErrordst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1statsetFieldErrordstMask) != 0
}

// SetErrordst This bit indicates that a bus error occurred when storing to the destination buffer
func (r *RegisterCh1statsetType) SetErrordst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1statsetFieldErrordstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1statsetFieldErrordstMask)
	}
}

const (
	RegisterCh1statsetFieldErrorpagefaultShift = 6
	RegisterCh1statsetFieldErrorpagefaultMask  = 0x40
)

// GetErrorpagefault This bit indicates that a page fault occurred while converting a virtual address to a physical address
func (r *RegisterCh1statsetType) GetErrorpagefault() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1statsetFieldErrorpagefaultMask) != 0
}

// SetErrorpagefault This bit indicates that a page fault occurred while converting a virtual address to a physical address
func (r *RegisterCh1statsetType) SetErrorpagefault(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1statsetFieldErrorpagefaultMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1statsetFieldErrorpagefaultMask)
	}
}

type RegisterCh1statsetFieldError_codeEnumType uint8

const (
	// RegisterCh1statsetFieldErrorcodeEnumNext_chain_is_0 Error is signalled because the next pointer is 0x00000000.
	RegisterCh1statsetFieldErrorcodeEnumNext_chain_is_0 RegisterCh1statsetFieldError_codeEnumType = 0x1

	// RegisterCh1statsetFieldErrorcodeEnumNo_chain Error is signalled because the semaphore is of a non-zero value and neither of the chain bits is set.
	RegisterCh1statsetFieldErrorcodeEnumNo_chain RegisterCh1statsetFieldError_codeEnumType = 0x2

	// RegisterCh1statsetFieldErrorcodeEnumContext_error Error is signalled because an error was reported when reading/writing the context buffer.
	RegisterCh1statsetFieldErrorcodeEnumContext_error RegisterCh1statsetFieldError_codeEnumType = 0x3

	// RegisterCh1statsetFieldErrorcodeEnumPayload_error Error is signalled because an error was reported when reading/writing the payload.
	RegisterCh1statsetFieldErrorcodeEnumPayload_error RegisterCh1statsetFieldError_codeEnumType = 0x4

	// RegisterCh1statsetFieldErrorcodeEnumInvalid_mode Error is signalled because the control packet specifies an invalid mode select (for example, blit + hash).
	RegisterCh1statsetFieldErrorcodeEnumInvalid_mode RegisterCh1statsetFieldError_codeEnumType = 0x5

	RegisterCh1statsetFieldErrorcodeShift = 16
	RegisterCh1statsetFieldErrorcodeMask  = 0xff0000
)

// GetErrorcode Indicates the additional error codes for some of the error conditions.
func (r *RegisterCh1statsetType) GetErrorcode() RegisterCh1statsetFieldError_codeEnumType {
	return RegisterCh1statsetFieldError_codeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh1statsetFieldErrorcodeMask) >> RegisterCh1statsetFieldErrorcodeShift)
}

// SetErrorcode Indicates the additional error codes for some of the error conditions.
func (r *RegisterCh1statsetType) SetErrorcode(value RegisterCh1statsetFieldError_codeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1statsetFieldErrorcodeMask)|(uint32(value)<<RegisterCh1statsetFieldErrorcodeShift))
}

const (
	RegisterCh1statsetFieldTagShift = 24
	RegisterCh1statsetFieldTagMask  = 0xff000000
)

// GetTag Indicates the tag from the last completed packet in the command structure.
func (r *RegisterCh1statsetType) GetTag() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh1statsetFieldTagMask) >> RegisterCh1statsetFieldTagShift)
}

// RegisterCh1statclrType DCP channel 1 status register
type RegisterCh1statclrType uint32

func (r *RegisterCh1statclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1statclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh1statclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh1statclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh1statclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1statclrFieldHashmismatchShift = 1
	RegisterCh1statclrFieldHashmismatchMask  = 0x2
)

// GetHashmismatch This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit
func (r *RegisterCh1statclrType) GetHashmismatch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1statclrFieldHashmismatchMask) != 0
}

// SetHashmismatch This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit
func (r *RegisterCh1statclrType) SetHashmismatch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1statclrFieldHashmismatchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1statclrFieldHashmismatchMask)
	}
}

const (
	RegisterCh1statclrFieldErrorsetupShift = 2
	RegisterCh1statclrFieldErrorsetupMask  = 0x4
)

// GetErrorsetup This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)
func (r *RegisterCh1statclrType) GetErrorsetup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1statclrFieldErrorsetupMask) != 0
}

// SetErrorsetup This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)
func (r *RegisterCh1statclrType) SetErrorsetup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1statclrFieldErrorsetupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1statclrFieldErrorsetupMask)
	}
}

const (
	RegisterCh1statclrFieldErrorpacketShift = 3
	RegisterCh1statclrFieldErrorpacketMask  = 0x8
)

// GetErrorpacket This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet paylaod
func (r *RegisterCh1statclrType) GetErrorpacket() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1statclrFieldErrorpacketMask) != 0
}

// SetErrorpacket This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet paylaod
func (r *RegisterCh1statclrType) SetErrorpacket(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1statclrFieldErrorpacketMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1statclrFieldErrorpacketMask)
	}
}

const (
	RegisterCh1statclrFieldErrorsrcShift = 4
	RegisterCh1statclrFieldErrorsrcMask  = 0x10
)

// GetErrorsrc This bit indicates that a bus error occurred when reading from the source buffer
func (r *RegisterCh1statclrType) GetErrorsrc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1statclrFieldErrorsrcMask) != 0
}

// SetErrorsrc This bit indicates that a bus error occurred when reading from the source buffer
func (r *RegisterCh1statclrType) SetErrorsrc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1statclrFieldErrorsrcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1statclrFieldErrorsrcMask)
	}
}

const (
	RegisterCh1statclrFieldErrordstShift = 5
	RegisterCh1statclrFieldErrordstMask  = 0x20
)

// GetErrordst This bit indicates that a bus error occurred when storing to the destination buffer
func (r *RegisterCh1statclrType) GetErrordst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1statclrFieldErrordstMask) != 0
}

// SetErrordst This bit indicates that a bus error occurred when storing to the destination buffer
func (r *RegisterCh1statclrType) SetErrordst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1statclrFieldErrordstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1statclrFieldErrordstMask)
	}
}

const (
	RegisterCh1statclrFieldErrorpagefaultShift = 6
	RegisterCh1statclrFieldErrorpagefaultMask  = 0x40
)

// GetErrorpagefault This bit indicates that a page fault occurred while converting a virtual address to a physical address
func (r *RegisterCh1statclrType) GetErrorpagefault() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1statclrFieldErrorpagefaultMask) != 0
}

// SetErrorpagefault This bit indicates that a page fault occurred while converting a virtual address to a physical address
func (r *RegisterCh1statclrType) SetErrorpagefault(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1statclrFieldErrorpagefaultMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1statclrFieldErrorpagefaultMask)
	}
}

type RegisterCh1statclrFieldError_codeEnumType uint8

const (
	// RegisterCh1statclrFieldErrorcodeEnumNext_chain_is_0 Error is signalled because the next pointer is 0x00000000.
	RegisterCh1statclrFieldErrorcodeEnumNext_chain_is_0 RegisterCh1statclrFieldError_codeEnumType = 0x1

	// RegisterCh1statclrFieldErrorcodeEnumNo_chain Error is signalled because the semaphore is of a non-zero value and neither of the chain bits is set.
	RegisterCh1statclrFieldErrorcodeEnumNo_chain RegisterCh1statclrFieldError_codeEnumType = 0x2

	// RegisterCh1statclrFieldErrorcodeEnumContext_error Error is signalled because an error was reported when reading/writing the context buffer.
	RegisterCh1statclrFieldErrorcodeEnumContext_error RegisterCh1statclrFieldError_codeEnumType = 0x3

	// RegisterCh1statclrFieldErrorcodeEnumPayload_error Error is signalled because an error was reported when reading/writing the payload.
	RegisterCh1statclrFieldErrorcodeEnumPayload_error RegisterCh1statclrFieldError_codeEnumType = 0x4

	// RegisterCh1statclrFieldErrorcodeEnumInvalid_mode Error is signalled because the control packet specifies an invalid mode select (for example, blit + hash).
	RegisterCh1statclrFieldErrorcodeEnumInvalid_mode RegisterCh1statclrFieldError_codeEnumType = 0x5

	RegisterCh1statclrFieldErrorcodeShift = 16
	RegisterCh1statclrFieldErrorcodeMask  = 0xff0000
)

// GetErrorcode Indicates the additional error codes for some of the error conditions.
func (r *RegisterCh1statclrType) GetErrorcode() RegisterCh1statclrFieldError_codeEnumType {
	return RegisterCh1statclrFieldError_codeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh1statclrFieldErrorcodeMask) >> RegisterCh1statclrFieldErrorcodeShift)
}

// SetErrorcode Indicates the additional error codes for some of the error conditions.
func (r *RegisterCh1statclrType) SetErrorcode(value RegisterCh1statclrFieldError_codeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1statclrFieldErrorcodeMask)|(uint32(value)<<RegisterCh1statclrFieldErrorcodeShift))
}

const (
	RegisterCh1statclrFieldTagShift = 24
	RegisterCh1statclrFieldTagMask  = 0xff000000
)

// GetTag Indicates the tag from the last completed packet in the command structure.
func (r *RegisterCh1statclrType) GetTag() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh1statclrFieldTagMask) >> RegisterCh1statclrFieldTagShift)
}

// RegisterCh1stattogType DCP channel 1 status register
type RegisterCh1stattogType uint32

func (r *RegisterCh1stattogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1stattogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh1stattogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh1stattogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh1stattogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1stattogFieldHashmismatchShift = 1
	RegisterCh1stattogFieldHashmismatchMask  = 0x2
)

// GetHashmismatch This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit
func (r *RegisterCh1stattogType) GetHashmismatch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1stattogFieldHashmismatchMask) != 0
}

// SetHashmismatch This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit
func (r *RegisterCh1stattogType) SetHashmismatch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1stattogFieldHashmismatchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1stattogFieldHashmismatchMask)
	}
}

const (
	RegisterCh1stattogFieldErrorsetupShift = 2
	RegisterCh1stattogFieldErrorsetupMask  = 0x4
)

// GetErrorsetup This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)
func (r *RegisterCh1stattogType) GetErrorsetup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1stattogFieldErrorsetupMask) != 0
}

// SetErrorsetup This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)
func (r *RegisterCh1stattogType) SetErrorsetup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1stattogFieldErrorsetupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1stattogFieldErrorsetupMask)
	}
}

const (
	RegisterCh1stattogFieldErrorpacketShift = 3
	RegisterCh1stattogFieldErrorpacketMask  = 0x8
)

// GetErrorpacket This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet paylaod
func (r *RegisterCh1stattogType) GetErrorpacket() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1stattogFieldErrorpacketMask) != 0
}

// SetErrorpacket This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet paylaod
func (r *RegisterCh1stattogType) SetErrorpacket(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1stattogFieldErrorpacketMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1stattogFieldErrorpacketMask)
	}
}

const (
	RegisterCh1stattogFieldErrorsrcShift = 4
	RegisterCh1stattogFieldErrorsrcMask  = 0x10
)

// GetErrorsrc This bit indicates that a bus error occurred when reading from the source buffer
func (r *RegisterCh1stattogType) GetErrorsrc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1stattogFieldErrorsrcMask) != 0
}

// SetErrorsrc This bit indicates that a bus error occurred when reading from the source buffer
func (r *RegisterCh1stattogType) SetErrorsrc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1stattogFieldErrorsrcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1stattogFieldErrorsrcMask)
	}
}

const (
	RegisterCh1stattogFieldErrordstShift = 5
	RegisterCh1stattogFieldErrordstMask  = 0x20
)

// GetErrordst This bit indicates that a bus error occurred when storing to the destination buffer
func (r *RegisterCh1stattogType) GetErrordst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1stattogFieldErrordstMask) != 0
}

// SetErrordst This bit indicates that a bus error occurred when storing to the destination buffer
func (r *RegisterCh1stattogType) SetErrordst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1stattogFieldErrordstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1stattogFieldErrordstMask)
	}
}

const (
	RegisterCh1stattogFieldErrorpagefaultShift = 6
	RegisterCh1stattogFieldErrorpagefaultMask  = 0x40
)

// GetErrorpagefault This bit indicates that a page fault occurred while converting a virtual address to a physical address
func (r *RegisterCh1stattogType) GetErrorpagefault() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh1stattogFieldErrorpagefaultMask) != 0
}

// SetErrorpagefault This bit indicates that a page fault occurred while converting a virtual address to a physical address
func (r *RegisterCh1stattogType) SetErrorpagefault(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh1stattogFieldErrorpagefaultMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh1stattogFieldErrorpagefaultMask)
	}
}

type RegisterCh1stattogFieldError_codeEnumType uint8

const (
	// RegisterCh1stattogFieldErrorcodeEnumNext_chain_is_0 Error is signalled because the next pointer is 0x00000000.
	RegisterCh1stattogFieldErrorcodeEnumNext_chain_is_0 RegisterCh1stattogFieldError_codeEnumType = 0x1

	// RegisterCh1stattogFieldErrorcodeEnumNo_chain Error is signalled because the semaphore is of a non-zero value and neither of the chain bits is set.
	RegisterCh1stattogFieldErrorcodeEnumNo_chain RegisterCh1stattogFieldError_codeEnumType = 0x2

	// RegisterCh1stattogFieldErrorcodeEnumContext_error Error is signalled because an error was reported when reading/writing the context buffer.
	RegisterCh1stattogFieldErrorcodeEnumContext_error RegisterCh1stattogFieldError_codeEnumType = 0x3

	// RegisterCh1stattogFieldErrorcodeEnumPayload_error Error is signalled because an error was reported when reading/writing the payload.
	RegisterCh1stattogFieldErrorcodeEnumPayload_error RegisterCh1stattogFieldError_codeEnumType = 0x4

	// RegisterCh1stattogFieldErrorcodeEnumInvalid_mode Error is signalled because the control packet specifies an invalid mode select (for example, blit + hash).
	RegisterCh1stattogFieldErrorcodeEnumInvalid_mode RegisterCh1stattogFieldError_codeEnumType = 0x5

	RegisterCh1stattogFieldErrorcodeShift = 16
	RegisterCh1stattogFieldErrorcodeMask  = 0xff0000
)

// GetErrorcode Indicates the additional error codes for some of the error conditions.
func (r *RegisterCh1stattogType) GetErrorcode() RegisterCh1stattogFieldError_codeEnumType {
	return RegisterCh1stattogFieldError_codeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh1stattogFieldErrorcodeMask) >> RegisterCh1stattogFieldErrorcodeShift)
}

// SetErrorcode Indicates the additional error codes for some of the error conditions.
func (r *RegisterCh1stattogType) SetErrorcode(value RegisterCh1stattogFieldError_codeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1stattogFieldErrorcodeMask)|(uint32(value)<<RegisterCh1stattogFieldErrorcodeShift))
}

const (
	RegisterCh1stattogFieldTagShift = 24
	RegisterCh1stattogFieldTagMask  = 0xff000000
)

// GetTag Indicates the tag from the last completed packet in the command structure.
func (r *RegisterCh1stattogType) GetTag() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh1stattogFieldTagMask) >> RegisterCh1stattogFieldTagShift)
}

// RegisterCh1optsType DCP channel 1 options register
type RegisterCh1optsType uint32

func (r *RegisterCh1optsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1optsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh1optsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh1optsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh1optsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1optsFieldRecoverytimerShift = 0
	RegisterCh1optsFieldRecoverytimerMask  = 0xffff
)

// GetRecoverytimer This field indicates the recovery time for the channel
func (r *RegisterCh1optsType) GetRecoverytimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh1optsFieldRecoverytimerMask) >> RegisterCh1optsFieldRecoverytimerShift)
}

// SetRecoverytimer This field indicates the recovery time for the channel
func (r *RegisterCh1optsType) SetRecoverytimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1optsFieldRecoverytimerMask)|(uint32(value)<<RegisterCh1optsFieldRecoverytimerShift))
}

// RegisterCh1optssetType DCP channel 1 options register
type RegisterCh1optssetType uint32

func (r *RegisterCh1optssetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1optssetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh1optssetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh1optssetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh1optssetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1optssetFieldRecoverytimerShift = 0
	RegisterCh1optssetFieldRecoverytimerMask  = 0xffff
)

// GetRecoverytimer This field indicates the recovery time for the channel
func (r *RegisterCh1optssetType) GetRecoverytimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh1optssetFieldRecoverytimerMask) >> RegisterCh1optssetFieldRecoverytimerShift)
}

// SetRecoverytimer This field indicates the recovery time for the channel
func (r *RegisterCh1optssetType) SetRecoverytimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1optssetFieldRecoverytimerMask)|(uint32(value)<<RegisterCh1optssetFieldRecoverytimerShift))
}

// RegisterCh1optsclrType DCP channel 1 options register
type RegisterCh1optsclrType uint32

func (r *RegisterCh1optsclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1optsclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh1optsclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh1optsclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh1optsclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1optsclrFieldRecoverytimerShift = 0
	RegisterCh1optsclrFieldRecoverytimerMask  = 0xffff
)

// GetRecoverytimer This field indicates the recovery time for the channel
func (r *RegisterCh1optsclrType) GetRecoverytimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh1optsclrFieldRecoverytimerMask) >> RegisterCh1optsclrFieldRecoverytimerShift)
}

// SetRecoverytimer This field indicates the recovery time for the channel
func (r *RegisterCh1optsclrType) SetRecoverytimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1optsclrFieldRecoverytimerMask)|(uint32(value)<<RegisterCh1optsclrFieldRecoverytimerShift))
}

// RegisterCh1optstogType DCP channel 1 options register
type RegisterCh1optstogType uint32

func (r *RegisterCh1optstogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh1optstogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh1optstogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh1optstogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh1optstogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh1optstogFieldRecoverytimerShift = 0
	RegisterCh1optstogFieldRecoverytimerMask  = 0xffff
)

// GetRecoverytimer This field indicates the recovery time for the channel
func (r *RegisterCh1optstogType) GetRecoverytimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh1optstogFieldRecoverytimerMask) >> RegisterCh1optstogFieldRecoverytimerShift)
}

// SetRecoverytimer This field indicates the recovery time for the channel
func (r *RegisterCh1optstogType) SetRecoverytimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh1optstogFieldRecoverytimerMask)|(uint32(value)<<RegisterCh1optstogFieldRecoverytimerShift))
}

// RegisterCh2cmdptrType DCP channel 2 command pointer address register
type RegisterCh2cmdptrType uint32

func (r *RegisterCh2cmdptrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2cmdptrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh2cmdptrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh2cmdptrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh2cmdptrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2cmdptrFieldAddrShift = 0
	RegisterCh2cmdptrFieldAddrMask  = 0xffffffff
)

// GetAddr Pointer to the descriptor structure to be processed for channel 2.
func (r *RegisterCh2cmdptrType) GetAddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh2cmdptrFieldAddrMask) >> RegisterCh2cmdptrFieldAddrShift)
}

// SetAddr Pointer to the descriptor structure to be processed for channel 2.
func (r *RegisterCh2cmdptrType) SetAddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2cmdptrFieldAddrMask)|(uint32(value)<<RegisterCh2cmdptrFieldAddrShift))
}

// RegisterCh2semaType DCP channel 2 semaphore register
type RegisterCh2semaType uint32

func (r *RegisterCh2semaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2semaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh2semaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh2semaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh2semaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2semaFieldIncrementShift = 0
	RegisterCh2semaFieldIncrementMask  = 0xff
)

// GetIncrement The value written to this field is added to the semaphore count in an atomic way, such that the simultaneous software adds and DCP hardware substracts happening on the same clock are protected
func (r *RegisterCh2semaType) GetIncrement() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh2semaFieldIncrementMask) >> RegisterCh2semaFieldIncrementShift)
}

// SetIncrement The value written to this field is added to the semaphore count in an atomic way, such that the simultaneous software adds and DCP hardware substracts happening on the same clock are protected
func (r *RegisterCh2semaType) SetIncrement(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2semaFieldIncrementMask)|(uint32(value)<<RegisterCh2semaFieldIncrementShift))
}

const (
	RegisterCh2semaFieldValueShift = 16
	RegisterCh2semaFieldValueMask  = 0xff0000
)

// GetValue This read-only field shows the current (instantaneous) value of the semaphore counter.
func (r *RegisterCh2semaType) GetValue() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh2semaFieldValueMask) >> RegisterCh2semaFieldValueShift)
}

// RegisterCh2statType DCP channel 2 status register
type RegisterCh2statType uint32

func (r *RegisterCh2statType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2statType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh2statType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh2statType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh2statType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2statFieldHashmismatchShift = 1
	RegisterCh2statFieldHashmismatchMask  = 0x2
)

// GetHashmismatch This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit
func (r *RegisterCh2statType) GetHashmismatch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2statFieldHashmismatchMask) != 0
}

// SetHashmismatch This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit
func (r *RegisterCh2statType) SetHashmismatch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2statFieldHashmismatchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2statFieldHashmismatchMask)
	}
}

const (
	RegisterCh2statFieldErrorsetupShift = 2
	RegisterCh2statFieldErrorsetupMask  = 0x4
)

// GetErrorsetup This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)
func (r *RegisterCh2statType) GetErrorsetup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2statFieldErrorsetupMask) != 0
}

// SetErrorsetup This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)
func (r *RegisterCh2statType) SetErrorsetup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2statFieldErrorsetupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2statFieldErrorsetupMask)
	}
}

const (
	RegisterCh2statFieldErrorpacketShift = 3
	RegisterCh2statFieldErrorpacketMask  = 0x8
)

// GetErrorpacket This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet paylaod
func (r *RegisterCh2statType) GetErrorpacket() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2statFieldErrorpacketMask) != 0
}

// SetErrorpacket This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet paylaod
func (r *RegisterCh2statType) SetErrorpacket(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2statFieldErrorpacketMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2statFieldErrorpacketMask)
	}
}

const (
	RegisterCh2statFieldErrorsrcShift = 4
	RegisterCh2statFieldErrorsrcMask  = 0x10
)

// GetErrorsrc This bit indicates that a bus error occurred when reading from the source buffer
func (r *RegisterCh2statType) GetErrorsrc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2statFieldErrorsrcMask) != 0
}

// SetErrorsrc This bit indicates that a bus error occurred when reading from the source buffer
func (r *RegisterCh2statType) SetErrorsrc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2statFieldErrorsrcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2statFieldErrorsrcMask)
	}
}

const (
	RegisterCh2statFieldErrordstShift = 5
	RegisterCh2statFieldErrordstMask  = 0x20
)

// GetErrordst This bit indicates that a bus error occurred when storing to the destination buffer
func (r *RegisterCh2statType) GetErrordst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2statFieldErrordstMask) != 0
}

// SetErrordst This bit indicates that a bus error occurred when storing to the destination buffer
func (r *RegisterCh2statType) SetErrordst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2statFieldErrordstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2statFieldErrordstMask)
	}
}

const (
	RegisterCh2statFieldErrorpagefaultShift = 6
	RegisterCh2statFieldErrorpagefaultMask  = 0x40
)

// GetErrorpagefault This bit indicates that a page fault occurred while converting a virtual address to a physical address
func (r *RegisterCh2statType) GetErrorpagefault() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2statFieldErrorpagefaultMask) != 0
}

// SetErrorpagefault This bit indicates that a page fault occurred while converting a virtual address to a physical address
func (r *RegisterCh2statType) SetErrorpagefault(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2statFieldErrorpagefaultMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2statFieldErrorpagefaultMask)
	}
}

type RegisterCh2statFieldError_codeEnumType uint8

const (
	// RegisterCh2statFieldErrorcodeEnumNext_chain_is_0 Error is signalled because the next pointer is 0x00000000.
	RegisterCh2statFieldErrorcodeEnumNext_chain_is_0 RegisterCh2statFieldError_codeEnumType = 0x1

	// RegisterCh2statFieldErrorcodeEnumNo_chain Error is signalled because the semaphore is of a non-zero value and neither of the chain bits is set.
	RegisterCh2statFieldErrorcodeEnumNo_chain RegisterCh2statFieldError_codeEnumType = 0x2

	// RegisterCh2statFieldErrorcodeEnumContext_error Error is signalled because an error was reported while reading/writing the context buffer.
	RegisterCh2statFieldErrorcodeEnumContext_error RegisterCh2statFieldError_codeEnumType = 0x3

	// RegisterCh2statFieldErrorcodeEnumPayload_error Error is signalled because an error was reported while reading/writing the payload.
	RegisterCh2statFieldErrorcodeEnumPayload_error RegisterCh2statFieldError_codeEnumType = 0x4

	// RegisterCh2statFieldErrorcodeEnumInvalid_mode Error is signalled because the control packet specifies an invalid mode select (for instance, blit + hash).
	RegisterCh2statFieldErrorcodeEnumInvalid_mode RegisterCh2statFieldError_codeEnumType = 0x5

	RegisterCh2statFieldErrorcodeShift = 16
	RegisterCh2statFieldErrorcodeMask  = 0xff0000
)

// GetErrorcode Indicates additional error codes for some of the error conditions.
func (r *RegisterCh2statType) GetErrorcode() RegisterCh2statFieldError_codeEnumType {
	return RegisterCh2statFieldError_codeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh2statFieldErrorcodeMask) >> RegisterCh2statFieldErrorcodeShift)
}

// SetErrorcode Indicates additional error codes for some of the error conditions.
func (r *RegisterCh2statType) SetErrorcode(value RegisterCh2statFieldError_codeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2statFieldErrorcodeMask)|(uint32(value)<<RegisterCh2statFieldErrorcodeShift))
}

const (
	RegisterCh2statFieldTagShift = 24
	RegisterCh2statFieldTagMask  = 0xff000000
)

// GetTag Indicates the tag from the last completed packet in the command structure.
func (r *RegisterCh2statType) GetTag() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh2statFieldTagMask) >> RegisterCh2statFieldTagShift)
}

// RegisterCh2statsetType DCP channel 2 status register
type RegisterCh2statsetType uint32

func (r *RegisterCh2statsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2statsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh2statsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh2statsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh2statsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2statsetFieldHashmismatchShift = 1
	RegisterCh2statsetFieldHashmismatchMask  = 0x2
)

// GetHashmismatch This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit
func (r *RegisterCh2statsetType) GetHashmismatch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2statsetFieldHashmismatchMask) != 0
}

// SetHashmismatch This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit
func (r *RegisterCh2statsetType) SetHashmismatch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2statsetFieldHashmismatchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2statsetFieldHashmismatchMask)
	}
}

const (
	RegisterCh2statsetFieldErrorsetupShift = 2
	RegisterCh2statsetFieldErrorsetupMask  = 0x4
)

// GetErrorsetup This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)
func (r *RegisterCh2statsetType) GetErrorsetup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2statsetFieldErrorsetupMask) != 0
}

// SetErrorsetup This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)
func (r *RegisterCh2statsetType) SetErrorsetup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2statsetFieldErrorsetupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2statsetFieldErrorsetupMask)
	}
}

const (
	RegisterCh2statsetFieldErrorpacketShift = 3
	RegisterCh2statsetFieldErrorpacketMask  = 0x8
)

// GetErrorpacket This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet paylaod
func (r *RegisterCh2statsetType) GetErrorpacket() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2statsetFieldErrorpacketMask) != 0
}

// SetErrorpacket This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet paylaod
func (r *RegisterCh2statsetType) SetErrorpacket(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2statsetFieldErrorpacketMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2statsetFieldErrorpacketMask)
	}
}

const (
	RegisterCh2statsetFieldErrorsrcShift = 4
	RegisterCh2statsetFieldErrorsrcMask  = 0x10
)

// GetErrorsrc This bit indicates that a bus error occurred when reading from the source buffer
func (r *RegisterCh2statsetType) GetErrorsrc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2statsetFieldErrorsrcMask) != 0
}

// SetErrorsrc This bit indicates that a bus error occurred when reading from the source buffer
func (r *RegisterCh2statsetType) SetErrorsrc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2statsetFieldErrorsrcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2statsetFieldErrorsrcMask)
	}
}

const (
	RegisterCh2statsetFieldErrordstShift = 5
	RegisterCh2statsetFieldErrordstMask  = 0x20
)

// GetErrordst This bit indicates that a bus error occurred when storing to the destination buffer
func (r *RegisterCh2statsetType) GetErrordst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2statsetFieldErrordstMask) != 0
}

// SetErrordst This bit indicates that a bus error occurred when storing to the destination buffer
func (r *RegisterCh2statsetType) SetErrordst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2statsetFieldErrordstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2statsetFieldErrordstMask)
	}
}

const (
	RegisterCh2statsetFieldErrorpagefaultShift = 6
	RegisterCh2statsetFieldErrorpagefaultMask  = 0x40
)

// GetErrorpagefault This bit indicates that a page fault occurred while converting a virtual address to a physical address
func (r *RegisterCh2statsetType) GetErrorpagefault() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2statsetFieldErrorpagefaultMask) != 0
}

// SetErrorpagefault This bit indicates that a page fault occurred while converting a virtual address to a physical address
func (r *RegisterCh2statsetType) SetErrorpagefault(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2statsetFieldErrorpagefaultMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2statsetFieldErrorpagefaultMask)
	}
}

type RegisterCh2statsetFieldError_codeEnumType uint8

const (
	// RegisterCh2statsetFieldErrorcodeEnumNext_chain_is_0 Error is signalled because the next pointer is 0x00000000.
	RegisterCh2statsetFieldErrorcodeEnumNext_chain_is_0 RegisterCh2statsetFieldError_codeEnumType = 0x1

	// RegisterCh2statsetFieldErrorcodeEnumNo_chain Error is signalled because the semaphore is of a non-zero value and neither of the chain bits is set.
	RegisterCh2statsetFieldErrorcodeEnumNo_chain RegisterCh2statsetFieldError_codeEnumType = 0x2

	// RegisterCh2statsetFieldErrorcodeEnumContext_error Error is signalled because an error was reported while reading/writing the context buffer.
	RegisterCh2statsetFieldErrorcodeEnumContext_error RegisterCh2statsetFieldError_codeEnumType = 0x3

	// RegisterCh2statsetFieldErrorcodeEnumPayload_error Error is signalled because an error was reported while reading/writing the payload.
	RegisterCh2statsetFieldErrorcodeEnumPayload_error RegisterCh2statsetFieldError_codeEnumType = 0x4

	// RegisterCh2statsetFieldErrorcodeEnumInvalid_mode Error is signalled because the control packet specifies an invalid mode select (for instance, blit + hash).
	RegisterCh2statsetFieldErrorcodeEnumInvalid_mode RegisterCh2statsetFieldError_codeEnumType = 0x5

	RegisterCh2statsetFieldErrorcodeShift = 16
	RegisterCh2statsetFieldErrorcodeMask  = 0xff0000
)

// GetErrorcode Indicates additional error codes for some of the error conditions.
func (r *RegisterCh2statsetType) GetErrorcode() RegisterCh2statsetFieldError_codeEnumType {
	return RegisterCh2statsetFieldError_codeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh2statsetFieldErrorcodeMask) >> RegisterCh2statsetFieldErrorcodeShift)
}

// SetErrorcode Indicates additional error codes for some of the error conditions.
func (r *RegisterCh2statsetType) SetErrorcode(value RegisterCh2statsetFieldError_codeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2statsetFieldErrorcodeMask)|(uint32(value)<<RegisterCh2statsetFieldErrorcodeShift))
}

const (
	RegisterCh2statsetFieldTagShift = 24
	RegisterCh2statsetFieldTagMask  = 0xff000000
)

// GetTag Indicates the tag from the last completed packet in the command structure.
func (r *RegisterCh2statsetType) GetTag() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh2statsetFieldTagMask) >> RegisterCh2statsetFieldTagShift)
}

// RegisterCh2statclrType DCP channel 2 status register
type RegisterCh2statclrType uint32

func (r *RegisterCh2statclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2statclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh2statclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh2statclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh2statclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2statclrFieldHashmismatchShift = 1
	RegisterCh2statclrFieldHashmismatchMask  = 0x2
)

// GetHashmismatch This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit
func (r *RegisterCh2statclrType) GetHashmismatch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2statclrFieldHashmismatchMask) != 0
}

// SetHashmismatch This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit
func (r *RegisterCh2statclrType) SetHashmismatch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2statclrFieldHashmismatchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2statclrFieldHashmismatchMask)
	}
}

const (
	RegisterCh2statclrFieldErrorsetupShift = 2
	RegisterCh2statclrFieldErrorsetupMask  = 0x4
)

// GetErrorsetup This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)
func (r *RegisterCh2statclrType) GetErrorsetup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2statclrFieldErrorsetupMask) != 0
}

// SetErrorsetup This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)
func (r *RegisterCh2statclrType) SetErrorsetup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2statclrFieldErrorsetupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2statclrFieldErrorsetupMask)
	}
}

const (
	RegisterCh2statclrFieldErrorpacketShift = 3
	RegisterCh2statclrFieldErrorpacketMask  = 0x8
)

// GetErrorpacket This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet paylaod
func (r *RegisterCh2statclrType) GetErrorpacket() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2statclrFieldErrorpacketMask) != 0
}

// SetErrorpacket This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet paylaod
func (r *RegisterCh2statclrType) SetErrorpacket(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2statclrFieldErrorpacketMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2statclrFieldErrorpacketMask)
	}
}

const (
	RegisterCh2statclrFieldErrorsrcShift = 4
	RegisterCh2statclrFieldErrorsrcMask  = 0x10
)

// GetErrorsrc This bit indicates that a bus error occurred when reading from the source buffer
func (r *RegisterCh2statclrType) GetErrorsrc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2statclrFieldErrorsrcMask) != 0
}

// SetErrorsrc This bit indicates that a bus error occurred when reading from the source buffer
func (r *RegisterCh2statclrType) SetErrorsrc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2statclrFieldErrorsrcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2statclrFieldErrorsrcMask)
	}
}

const (
	RegisterCh2statclrFieldErrordstShift = 5
	RegisterCh2statclrFieldErrordstMask  = 0x20
)

// GetErrordst This bit indicates that a bus error occurred when storing to the destination buffer
func (r *RegisterCh2statclrType) GetErrordst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2statclrFieldErrordstMask) != 0
}

// SetErrordst This bit indicates that a bus error occurred when storing to the destination buffer
func (r *RegisterCh2statclrType) SetErrordst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2statclrFieldErrordstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2statclrFieldErrordstMask)
	}
}

const (
	RegisterCh2statclrFieldErrorpagefaultShift = 6
	RegisterCh2statclrFieldErrorpagefaultMask  = 0x40
)

// GetErrorpagefault This bit indicates that a page fault occurred while converting a virtual address to a physical address
func (r *RegisterCh2statclrType) GetErrorpagefault() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2statclrFieldErrorpagefaultMask) != 0
}

// SetErrorpagefault This bit indicates that a page fault occurred while converting a virtual address to a physical address
func (r *RegisterCh2statclrType) SetErrorpagefault(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2statclrFieldErrorpagefaultMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2statclrFieldErrorpagefaultMask)
	}
}

type RegisterCh2statclrFieldError_codeEnumType uint8

const (
	// RegisterCh2statclrFieldErrorcodeEnumNext_chain_is_0 Error is signalled because the next pointer is 0x00000000.
	RegisterCh2statclrFieldErrorcodeEnumNext_chain_is_0 RegisterCh2statclrFieldError_codeEnumType = 0x1

	// RegisterCh2statclrFieldErrorcodeEnumNo_chain Error is signalled because the semaphore is of a non-zero value and neither of the chain bits is set.
	RegisterCh2statclrFieldErrorcodeEnumNo_chain RegisterCh2statclrFieldError_codeEnumType = 0x2

	// RegisterCh2statclrFieldErrorcodeEnumContext_error Error is signalled because an error was reported while reading/writing the context buffer.
	RegisterCh2statclrFieldErrorcodeEnumContext_error RegisterCh2statclrFieldError_codeEnumType = 0x3

	// RegisterCh2statclrFieldErrorcodeEnumPayload_error Error is signalled because an error was reported while reading/writing the payload.
	RegisterCh2statclrFieldErrorcodeEnumPayload_error RegisterCh2statclrFieldError_codeEnumType = 0x4

	// RegisterCh2statclrFieldErrorcodeEnumInvalid_mode Error is signalled because the control packet specifies an invalid mode select (for instance, blit + hash).
	RegisterCh2statclrFieldErrorcodeEnumInvalid_mode RegisterCh2statclrFieldError_codeEnumType = 0x5

	RegisterCh2statclrFieldErrorcodeShift = 16
	RegisterCh2statclrFieldErrorcodeMask  = 0xff0000
)

// GetErrorcode Indicates additional error codes for some of the error conditions.
func (r *RegisterCh2statclrType) GetErrorcode() RegisterCh2statclrFieldError_codeEnumType {
	return RegisterCh2statclrFieldError_codeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh2statclrFieldErrorcodeMask) >> RegisterCh2statclrFieldErrorcodeShift)
}

// SetErrorcode Indicates additional error codes for some of the error conditions.
func (r *RegisterCh2statclrType) SetErrorcode(value RegisterCh2statclrFieldError_codeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2statclrFieldErrorcodeMask)|(uint32(value)<<RegisterCh2statclrFieldErrorcodeShift))
}

const (
	RegisterCh2statclrFieldTagShift = 24
	RegisterCh2statclrFieldTagMask  = 0xff000000
)

// GetTag Indicates the tag from the last completed packet in the command structure.
func (r *RegisterCh2statclrType) GetTag() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh2statclrFieldTagMask) >> RegisterCh2statclrFieldTagShift)
}

// RegisterCh2stattogType DCP channel 2 status register
type RegisterCh2stattogType uint32

func (r *RegisterCh2stattogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2stattogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh2stattogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh2stattogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh2stattogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2stattogFieldHashmismatchShift = 1
	RegisterCh2stattogFieldHashmismatchMask  = 0x2
)

// GetHashmismatch This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit
func (r *RegisterCh2stattogType) GetHashmismatch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2stattogFieldHashmismatchMask) != 0
}

// SetHashmismatch This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit
func (r *RegisterCh2stattogType) SetHashmismatch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2stattogFieldHashmismatchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2stattogFieldHashmismatchMask)
	}
}

const (
	RegisterCh2stattogFieldErrorsetupShift = 2
	RegisterCh2stattogFieldErrorsetupMask  = 0x4
)

// GetErrorsetup This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)
func (r *RegisterCh2stattogType) GetErrorsetup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2stattogFieldErrorsetupMask) != 0
}

// SetErrorsetup This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)
func (r *RegisterCh2stattogType) SetErrorsetup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2stattogFieldErrorsetupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2stattogFieldErrorsetupMask)
	}
}

const (
	RegisterCh2stattogFieldErrorpacketShift = 3
	RegisterCh2stattogFieldErrorpacketMask  = 0x8
)

// GetErrorpacket This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet paylaod
func (r *RegisterCh2stattogType) GetErrorpacket() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2stattogFieldErrorpacketMask) != 0
}

// SetErrorpacket This bit indicates that a bus error occurred when reading the packet or payload, or when writing the status back to the packet paylaod
func (r *RegisterCh2stattogType) SetErrorpacket(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2stattogFieldErrorpacketMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2stattogFieldErrorpacketMask)
	}
}

const (
	RegisterCh2stattogFieldErrorsrcShift = 4
	RegisterCh2stattogFieldErrorsrcMask  = 0x10
)

// GetErrorsrc This bit indicates that a bus error occurred when reading from the source buffer
func (r *RegisterCh2stattogType) GetErrorsrc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2stattogFieldErrorsrcMask) != 0
}

// SetErrorsrc This bit indicates that a bus error occurred when reading from the source buffer
func (r *RegisterCh2stattogType) SetErrorsrc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2stattogFieldErrorsrcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2stattogFieldErrorsrcMask)
	}
}

const (
	RegisterCh2stattogFieldErrordstShift = 5
	RegisterCh2stattogFieldErrordstMask  = 0x20
)

// GetErrordst This bit indicates that a bus error occurred when storing to the destination buffer
func (r *RegisterCh2stattogType) GetErrordst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2stattogFieldErrordstMask) != 0
}

// SetErrordst This bit indicates that a bus error occurred when storing to the destination buffer
func (r *RegisterCh2stattogType) SetErrordst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2stattogFieldErrordstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2stattogFieldErrordstMask)
	}
}

const (
	RegisterCh2stattogFieldErrorpagefaultShift = 6
	RegisterCh2stattogFieldErrorpagefaultMask  = 0x40
)

// GetErrorpagefault This bit indicates that a page fault occurred while converting a virtual address to a physical address
func (r *RegisterCh2stattogType) GetErrorpagefault() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh2stattogFieldErrorpagefaultMask) != 0
}

// SetErrorpagefault This bit indicates that a page fault occurred while converting a virtual address to a physical address
func (r *RegisterCh2stattogType) SetErrorpagefault(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh2stattogFieldErrorpagefaultMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh2stattogFieldErrorpagefaultMask)
	}
}

type RegisterCh2stattogFieldError_codeEnumType uint8

const (
	// RegisterCh2stattogFieldErrorcodeEnumNext_chain_is_0 Error is signalled because the next pointer is 0x00000000.
	RegisterCh2stattogFieldErrorcodeEnumNext_chain_is_0 RegisterCh2stattogFieldError_codeEnumType = 0x1

	// RegisterCh2stattogFieldErrorcodeEnumNo_chain Error is signalled because the semaphore is of a non-zero value and neither of the chain bits is set.
	RegisterCh2stattogFieldErrorcodeEnumNo_chain RegisterCh2stattogFieldError_codeEnumType = 0x2

	// RegisterCh2stattogFieldErrorcodeEnumContext_error Error is signalled because an error was reported while reading/writing the context buffer.
	RegisterCh2stattogFieldErrorcodeEnumContext_error RegisterCh2stattogFieldError_codeEnumType = 0x3

	// RegisterCh2stattogFieldErrorcodeEnumPayload_error Error is signalled because an error was reported while reading/writing the payload.
	RegisterCh2stattogFieldErrorcodeEnumPayload_error RegisterCh2stattogFieldError_codeEnumType = 0x4

	// RegisterCh2stattogFieldErrorcodeEnumInvalid_mode Error is signalled because the control packet specifies an invalid mode select (for instance, blit + hash).
	RegisterCh2stattogFieldErrorcodeEnumInvalid_mode RegisterCh2stattogFieldError_codeEnumType = 0x5

	RegisterCh2stattogFieldErrorcodeShift = 16
	RegisterCh2stattogFieldErrorcodeMask  = 0xff0000
)

// GetErrorcode Indicates additional error codes for some of the error conditions.
func (r *RegisterCh2stattogType) GetErrorcode() RegisterCh2stattogFieldError_codeEnumType {
	return RegisterCh2stattogFieldError_codeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh2stattogFieldErrorcodeMask) >> RegisterCh2stattogFieldErrorcodeShift)
}

// SetErrorcode Indicates additional error codes for some of the error conditions.
func (r *RegisterCh2stattogType) SetErrorcode(value RegisterCh2stattogFieldError_codeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2stattogFieldErrorcodeMask)|(uint32(value)<<RegisterCh2stattogFieldErrorcodeShift))
}

const (
	RegisterCh2stattogFieldTagShift = 24
	RegisterCh2stattogFieldTagMask  = 0xff000000
)

// GetTag Indicates the tag from the last completed packet in the command structure.
func (r *RegisterCh2stattogType) GetTag() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh2stattogFieldTagMask) >> RegisterCh2stattogFieldTagShift)
}

// RegisterCh2optsType DCP channel 2 options register
type RegisterCh2optsType uint32

func (r *RegisterCh2optsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2optsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh2optsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh2optsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh2optsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2optsFieldRecoverytimerShift = 0
	RegisterCh2optsFieldRecoverytimerMask  = 0xffff
)

// GetRecoverytimer This field indicates the recovery time for the channel
func (r *RegisterCh2optsType) GetRecoverytimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh2optsFieldRecoverytimerMask) >> RegisterCh2optsFieldRecoverytimerShift)
}

// SetRecoverytimer This field indicates the recovery time for the channel
func (r *RegisterCh2optsType) SetRecoverytimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2optsFieldRecoverytimerMask)|(uint32(value)<<RegisterCh2optsFieldRecoverytimerShift))
}

// RegisterCh2optssetType DCP channel 2 options register
type RegisterCh2optssetType uint32

func (r *RegisterCh2optssetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2optssetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh2optssetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh2optssetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh2optssetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2optssetFieldRecoverytimerShift = 0
	RegisterCh2optssetFieldRecoverytimerMask  = 0xffff
)

// GetRecoverytimer This field indicates the recovery time for the channel
func (r *RegisterCh2optssetType) GetRecoverytimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh2optssetFieldRecoverytimerMask) >> RegisterCh2optssetFieldRecoverytimerShift)
}

// SetRecoverytimer This field indicates the recovery time for the channel
func (r *RegisterCh2optssetType) SetRecoverytimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2optssetFieldRecoverytimerMask)|(uint32(value)<<RegisterCh2optssetFieldRecoverytimerShift))
}

// RegisterCh2optsclrType DCP channel 2 options register
type RegisterCh2optsclrType uint32

func (r *RegisterCh2optsclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2optsclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh2optsclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh2optsclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh2optsclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2optsclrFieldRecoverytimerShift = 0
	RegisterCh2optsclrFieldRecoverytimerMask  = 0xffff
)

// GetRecoverytimer This field indicates the recovery time for the channel
func (r *RegisterCh2optsclrType) GetRecoverytimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh2optsclrFieldRecoverytimerMask) >> RegisterCh2optsclrFieldRecoverytimerShift)
}

// SetRecoverytimer This field indicates the recovery time for the channel
func (r *RegisterCh2optsclrType) SetRecoverytimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2optsclrFieldRecoverytimerMask)|(uint32(value)<<RegisterCh2optsclrFieldRecoverytimerShift))
}

// RegisterCh2optstogType DCP channel 2 options register
type RegisterCh2optstogType uint32

func (r *RegisterCh2optstogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh2optstogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh2optstogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh2optstogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh2optstogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh2optstogFieldRecoverytimerShift = 0
	RegisterCh2optstogFieldRecoverytimerMask  = 0xffff
)

// GetRecoverytimer This field indicates the recovery time for the channel
func (r *RegisterCh2optstogType) GetRecoverytimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh2optstogFieldRecoverytimerMask) >> RegisterCh2optstogFieldRecoverytimerShift)
}

// SetRecoverytimer This field indicates the recovery time for the channel
func (r *RegisterCh2optstogType) SetRecoverytimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh2optstogFieldRecoverytimerMask)|(uint32(value)<<RegisterCh2optstogFieldRecoverytimerShift))
}

// RegisterCh3cmdptrType DCP channel 3 command pointer address register
type RegisterCh3cmdptrType uint32

func (r *RegisterCh3cmdptrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3cmdptrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh3cmdptrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh3cmdptrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh3cmdptrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3cmdptrFieldAddrShift = 0
	RegisterCh3cmdptrFieldAddrMask  = 0xffffffff
)

// GetAddr Pointer to the descriptor structure to be processed for channel 3.
func (r *RegisterCh3cmdptrType) GetAddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCh3cmdptrFieldAddrMask) >> RegisterCh3cmdptrFieldAddrShift)
}

// SetAddr Pointer to the descriptor structure to be processed for channel 3.
func (r *RegisterCh3cmdptrType) SetAddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3cmdptrFieldAddrMask)|(uint32(value)<<RegisterCh3cmdptrFieldAddrShift))
}

// RegisterCh3semaType DCP channel 3 semaphore register
type RegisterCh3semaType uint32

func (r *RegisterCh3semaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3semaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh3semaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh3semaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh3semaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3semaFieldIncrementShift = 0
	RegisterCh3semaFieldIncrementMask  = 0xff
)

// GetIncrement The value written to this field is added to the semaphore count in an atomic way, such that the simultaneous software adds and DCP hardware substracts happening on the same clock are protected
func (r *RegisterCh3semaType) GetIncrement() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh3semaFieldIncrementMask) >> RegisterCh3semaFieldIncrementShift)
}

// SetIncrement The value written to this field is added to the semaphore count in an atomic way, such that the simultaneous software adds and DCP hardware substracts happening on the same clock are protected
func (r *RegisterCh3semaType) SetIncrement(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3semaFieldIncrementMask)|(uint32(value)<<RegisterCh3semaFieldIncrementShift))
}

const (
	RegisterCh3semaFieldValueShift = 16
	RegisterCh3semaFieldValueMask  = 0xff0000
)

// GetValue This read-only field shows the current (instantaneous) value of the semaphore counter.
func (r *RegisterCh3semaType) GetValue() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh3semaFieldValueMask) >> RegisterCh3semaFieldValueShift)
}

// RegisterCh3statType DCP channel 3 status register
type RegisterCh3statType uint32

func (r *RegisterCh3statType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3statType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh3statType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh3statType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh3statType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3statFieldHashmismatchShift = 1
	RegisterCh3statFieldHashmismatchMask  = 0x2
)

// GetHashmismatch This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit
func (r *RegisterCh3statType) GetHashmismatch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3statFieldHashmismatchMask) != 0
}

// SetHashmismatch This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit
func (r *RegisterCh3statType) SetHashmismatch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3statFieldHashmismatchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3statFieldHashmismatchMask)
	}
}

const (
	RegisterCh3statFieldErrorsetupShift = 2
	RegisterCh3statFieldErrorsetupMask  = 0x4
)

// GetErrorsetup This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)
func (r *RegisterCh3statType) GetErrorsetup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3statFieldErrorsetupMask) != 0
}

// SetErrorsetup This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)
func (r *RegisterCh3statType) SetErrorsetup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3statFieldErrorsetupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3statFieldErrorsetupMask)
	}
}

const (
	RegisterCh3statFieldErrorpacketShift = 3
	RegisterCh3statFieldErrorpacketMask  = 0x8
)

// GetErrorpacket This bit indicates that a bus error occurred when reading the packet or payload or when writing the status back to the packet paylaod
func (r *RegisterCh3statType) GetErrorpacket() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3statFieldErrorpacketMask) != 0
}

// SetErrorpacket This bit indicates that a bus error occurred when reading the packet or payload or when writing the status back to the packet paylaod
func (r *RegisterCh3statType) SetErrorpacket(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3statFieldErrorpacketMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3statFieldErrorpacketMask)
	}
}

const (
	RegisterCh3statFieldErrorsrcShift = 4
	RegisterCh3statFieldErrorsrcMask  = 0x10
)

// GetErrorsrc This bit indicates that a bus error occurred when reading from the source buffer
func (r *RegisterCh3statType) GetErrorsrc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3statFieldErrorsrcMask) != 0
}

// SetErrorsrc This bit indicates that a bus error occurred when reading from the source buffer
func (r *RegisterCh3statType) SetErrorsrc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3statFieldErrorsrcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3statFieldErrorsrcMask)
	}
}

const (
	RegisterCh3statFieldErrordstShift = 5
	RegisterCh3statFieldErrordstMask  = 0x20
)

// GetErrordst This bit indicates that a bus error occurred when storing to the destination buffer
func (r *RegisterCh3statType) GetErrordst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3statFieldErrordstMask) != 0
}

// SetErrordst This bit indicates that a bus error occurred when storing to the destination buffer
func (r *RegisterCh3statType) SetErrordst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3statFieldErrordstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3statFieldErrordstMask)
	}
}

const (
	RegisterCh3statFieldErrorpagefaultShift = 6
	RegisterCh3statFieldErrorpagefaultMask  = 0x40
)

// GetErrorpagefault This bit indicates that a page fault occurred while converting a virtual address to a physical address
func (r *RegisterCh3statType) GetErrorpagefault() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3statFieldErrorpagefaultMask) != 0
}

// SetErrorpagefault This bit indicates that a page fault occurred while converting a virtual address to a physical address
func (r *RegisterCh3statType) SetErrorpagefault(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3statFieldErrorpagefaultMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3statFieldErrorpagefaultMask)
	}
}

type RegisterCh3statFieldError_codeEnumType uint8

const (
	// RegisterCh3statFieldErrorcodeEnumNext_chain_is_0 Error is signalled because the next pointer is 0x00000000.
	RegisterCh3statFieldErrorcodeEnumNext_chain_is_0 RegisterCh3statFieldError_codeEnumType = 0x1

	// RegisterCh3statFieldErrorcodeEnumNo_chain Error is signalled because the semaphore is of a non-zero value and neither of the chain bits is set.
	RegisterCh3statFieldErrorcodeEnumNo_chain RegisterCh3statFieldError_codeEnumType = 0x2

	// RegisterCh3statFieldErrorcodeEnumContext_error Error is signalled because an error was reported while reading/writing the context buffer.
	RegisterCh3statFieldErrorcodeEnumContext_error RegisterCh3statFieldError_codeEnumType = 0x3

	// RegisterCh3statFieldErrorcodeEnumPayload_error Error is signalled because an error was reported while reading/writing the payload.
	RegisterCh3statFieldErrorcodeEnumPayload_error RegisterCh3statFieldError_codeEnumType = 0x4

	// RegisterCh3statFieldErrorcodeEnumInvalid_mode Error is signalled because the control packet specifies an invalid mode select (for example, blit + hash).
	RegisterCh3statFieldErrorcodeEnumInvalid_mode RegisterCh3statFieldError_codeEnumType = 0x5

	RegisterCh3statFieldErrorcodeShift = 16
	RegisterCh3statFieldErrorcodeMask  = 0xff0000
)

// GetErrorcode Indicates additional error codes for some of the error conditions.
func (r *RegisterCh3statType) GetErrorcode() RegisterCh3statFieldError_codeEnumType {
	return RegisterCh3statFieldError_codeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh3statFieldErrorcodeMask) >> RegisterCh3statFieldErrorcodeShift)
}

// SetErrorcode Indicates additional error codes for some of the error conditions.
func (r *RegisterCh3statType) SetErrorcode(value RegisterCh3statFieldError_codeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3statFieldErrorcodeMask)|(uint32(value)<<RegisterCh3statFieldErrorcodeShift))
}

const (
	RegisterCh3statFieldTagShift = 24
	RegisterCh3statFieldTagMask  = 0xff000000
)

// GetTag Indicates the tag from the last completed packet in the command structure.
func (r *RegisterCh3statType) GetTag() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh3statFieldTagMask) >> RegisterCh3statFieldTagShift)
}

// RegisterCh3statsetType DCP channel 3 status register
type RegisterCh3statsetType uint32

func (r *RegisterCh3statsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3statsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh3statsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh3statsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh3statsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3statsetFieldHashmismatchShift = 1
	RegisterCh3statsetFieldHashmismatchMask  = 0x2
)

// GetHashmismatch This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit
func (r *RegisterCh3statsetType) GetHashmismatch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3statsetFieldHashmismatchMask) != 0
}

// SetHashmismatch This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit
func (r *RegisterCh3statsetType) SetHashmismatch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3statsetFieldHashmismatchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3statsetFieldHashmismatchMask)
	}
}

const (
	RegisterCh3statsetFieldErrorsetupShift = 2
	RegisterCh3statsetFieldErrorsetupMask  = 0x4
)

// GetErrorsetup This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)
func (r *RegisterCh3statsetType) GetErrorsetup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3statsetFieldErrorsetupMask) != 0
}

// SetErrorsetup This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)
func (r *RegisterCh3statsetType) SetErrorsetup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3statsetFieldErrorsetupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3statsetFieldErrorsetupMask)
	}
}

const (
	RegisterCh3statsetFieldErrorpacketShift = 3
	RegisterCh3statsetFieldErrorpacketMask  = 0x8
)

// GetErrorpacket This bit indicates that a bus error occurred when reading the packet or payload or when writing the status back to the packet paylaod
func (r *RegisterCh3statsetType) GetErrorpacket() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3statsetFieldErrorpacketMask) != 0
}

// SetErrorpacket This bit indicates that a bus error occurred when reading the packet or payload or when writing the status back to the packet paylaod
func (r *RegisterCh3statsetType) SetErrorpacket(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3statsetFieldErrorpacketMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3statsetFieldErrorpacketMask)
	}
}

const (
	RegisterCh3statsetFieldErrorsrcShift = 4
	RegisterCh3statsetFieldErrorsrcMask  = 0x10
)

// GetErrorsrc This bit indicates that a bus error occurred when reading from the source buffer
func (r *RegisterCh3statsetType) GetErrorsrc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3statsetFieldErrorsrcMask) != 0
}

// SetErrorsrc This bit indicates that a bus error occurred when reading from the source buffer
func (r *RegisterCh3statsetType) SetErrorsrc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3statsetFieldErrorsrcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3statsetFieldErrorsrcMask)
	}
}

const (
	RegisterCh3statsetFieldErrordstShift = 5
	RegisterCh3statsetFieldErrordstMask  = 0x20
)

// GetErrordst This bit indicates that a bus error occurred when storing to the destination buffer
func (r *RegisterCh3statsetType) GetErrordst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3statsetFieldErrordstMask) != 0
}

// SetErrordst This bit indicates that a bus error occurred when storing to the destination buffer
func (r *RegisterCh3statsetType) SetErrordst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3statsetFieldErrordstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3statsetFieldErrordstMask)
	}
}

const (
	RegisterCh3statsetFieldErrorpagefaultShift = 6
	RegisterCh3statsetFieldErrorpagefaultMask  = 0x40
)

// GetErrorpagefault This bit indicates that a page fault occurred while converting a virtual address to a physical address
func (r *RegisterCh3statsetType) GetErrorpagefault() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3statsetFieldErrorpagefaultMask) != 0
}

// SetErrorpagefault This bit indicates that a page fault occurred while converting a virtual address to a physical address
func (r *RegisterCh3statsetType) SetErrorpagefault(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3statsetFieldErrorpagefaultMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3statsetFieldErrorpagefaultMask)
	}
}

type RegisterCh3statsetFieldError_codeEnumType uint8

const (
	// RegisterCh3statsetFieldErrorcodeEnumNext_chain_is_0 Error is signalled because the next pointer is 0x00000000.
	RegisterCh3statsetFieldErrorcodeEnumNext_chain_is_0 RegisterCh3statsetFieldError_codeEnumType = 0x1

	// RegisterCh3statsetFieldErrorcodeEnumNo_chain Error is signalled because the semaphore is of a non-zero value and neither of the chain bits is set.
	RegisterCh3statsetFieldErrorcodeEnumNo_chain RegisterCh3statsetFieldError_codeEnumType = 0x2

	// RegisterCh3statsetFieldErrorcodeEnumContext_error Error is signalled because an error was reported while reading/writing the context buffer.
	RegisterCh3statsetFieldErrorcodeEnumContext_error RegisterCh3statsetFieldError_codeEnumType = 0x3

	// RegisterCh3statsetFieldErrorcodeEnumPayload_error Error is signalled because an error was reported while reading/writing the payload.
	RegisterCh3statsetFieldErrorcodeEnumPayload_error RegisterCh3statsetFieldError_codeEnumType = 0x4

	// RegisterCh3statsetFieldErrorcodeEnumInvalid_mode Error is signalled because the control packet specifies an invalid mode select (for example, blit + hash).
	RegisterCh3statsetFieldErrorcodeEnumInvalid_mode RegisterCh3statsetFieldError_codeEnumType = 0x5

	RegisterCh3statsetFieldErrorcodeShift = 16
	RegisterCh3statsetFieldErrorcodeMask  = 0xff0000
)

// GetErrorcode Indicates additional error codes for some of the error conditions.
func (r *RegisterCh3statsetType) GetErrorcode() RegisterCh3statsetFieldError_codeEnumType {
	return RegisterCh3statsetFieldError_codeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh3statsetFieldErrorcodeMask) >> RegisterCh3statsetFieldErrorcodeShift)
}

// SetErrorcode Indicates additional error codes for some of the error conditions.
func (r *RegisterCh3statsetType) SetErrorcode(value RegisterCh3statsetFieldError_codeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3statsetFieldErrorcodeMask)|(uint32(value)<<RegisterCh3statsetFieldErrorcodeShift))
}

const (
	RegisterCh3statsetFieldTagShift = 24
	RegisterCh3statsetFieldTagMask  = 0xff000000
)

// GetTag Indicates the tag from the last completed packet in the command structure.
func (r *RegisterCh3statsetType) GetTag() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh3statsetFieldTagMask) >> RegisterCh3statsetFieldTagShift)
}

// RegisterCh3statclrType DCP channel 3 status register
type RegisterCh3statclrType uint32

func (r *RegisterCh3statclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3statclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh3statclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh3statclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh3statclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3statclrFieldHashmismatchShift = 1
	RegisterCh3statclrFieldHashmismatchMask  = 0x2
)

// GetHashmismatch This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit
func (r *RegisterCh3statclrType) GetHashmismatch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3statclrFieldHashmismatchMask) != 0
}

// SetHashmismatch This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit
func (r *RegisterCh3statclrType) SetHashmismatch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3statclrFieldHashmismatchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3statclrFieldHashmismatchMask)
	}
}

const (
	RegisterCh3statclrFieldErrorsetupShift = 2
	RegisterCh3statclrFieldErrorsetupMask  = 0x4
)

// GetErrorsetup This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)
func (r *RegisterCh3statclrType) GetErrorsetup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3statclrFieldErrorsetupMask) != 0
}

// SetErrorsetup This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)
func (r *RegisterCh3statclrType) SetErrorsetup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3statclrFieldErrorsetupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3statclrFieldErrorsetupMask)
	}
}

const (
	RegisterCh3statclrFieldErrorpacketShift = 3
	RegisterCh3statclrFieldErrorpacketMask  = 0x8
)

// GetErrorpacket This bit indicates that a bus error occurred when reading the packet or payload or when writing the status back to the packet paylaod
func (r *RegisterCh3statclrType) GetErrorpacket() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3statclrFieldErrorpacketMask) != 0
}

// SetErrorpacket This bit indicates that a bus error occurred when reading the packet or payload or when writing the status back to the packet paylaod
func (r *RegisterCh3statclrType) SetErrorpacket(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3statclrFieldErrorpacketMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3statclrFieldErrorpacketMask)
	}
}

const (
	RegisterCh3statclrFieldErrorsrcShift = 4
	RegisterCh3statclrFieldErrorsrcMask  = 0x10
)

// GetErrorsrc This bit indicates that a bus error occurred when reading from the source buffer
func (r *RegisterCh3statclrType) GetErrorsrc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3statclrFieldErrorsrcMask) != 0
}

// SetErrorsrc This bit indicates that a bus error occurred when reading from the source buffer
func (r *RegisterCh3statclrType) SetErrorsrc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3statclrFieldErrorsrcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3statclrFieldErrorsrcMask)
	}
}

const (
	RegisterCh3statclrFieldErrordstShift = 5
	RegisterCh3statclrFieldErrordstMask  = 0x20
)

// GetErrordst This bit indicates that a bus error occurred when storing to the destination buffer
func (r *RegisterCh3statclrType) GetErrordst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3statclrFieldErrordstMask) != 0
}

// SetErrordst This bit indicates that a bus error occurred when storing to the destination buffer
func (r *RegisterCh3statclrType) SetErrordst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3statclrFieldErrordstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3statclrFieldErrordstMask)
	}
}

const (
	RegisterCh3statclrFieldErrorpagefaultShift = 6
	RegisterCh3statclrFieldErrorpagefaultMask  = 0x40
)

// GetErrorpagefault This bit indicates that a page fault occurred while converting a virtual address to a physical address
func (r *RegisterCh3statclrType) GetErrorpagefault() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3statclrFieldErrorpagefaultMask) != 0
}

// SetErrorpagefault This bit indicates that a page fault occurred while converting a virtual address to a physical address
func (r *RegisterCh3statclrType) SetErrorpagefault(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3statclrFieldErrorpagefaultMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3statclrFieldErrorpagefaultMask)
	}
}

type RegisterCh3statclrFieldError_codeEnumType uint8

const (
	// RegisterCh3statclrFieldErrorcodeEnumNext_chain_is_0 Error is signalled because the next pointer is 0x00000000.
	RegisterCh3statclrFieldErrorcodeEnumNext_chain_is_0 RegisterCh3statclrFieldError_codeEnumType = 0x1

	// RegisterCh3statclrFieldErrorcodeEnumNo_chain Error is signalled because the semaphore is of a non-zero value and neither of the chain bits is set.
	RegisterCh3statclrFieldErrorcodeEnumNo_chain RegisterCh3statclrFieldError_codeEnumType = 0x2

	// RegisterCh3statclrFieldErrorcodeEnumContext_error Error is signalled because an error was reported while reading/writing the context buffer.
	RegisterCh3statclrFieldErrorcodeEnumContext_error RegisterCh3statclrFieldError_codeEnumType = 0x3

	// RegisterCh3statclrFieldErrorcodeEnumPayload_error Error is signalled because an error was reported while reading/writing the payload.
	RegisterCh3statclrFieldErrorcodeEnumPayload_error RegisterCh3statclrFieldError_codeEnumType = 0x4

	// RegisterCh3statclrFieldErrorcodeEnumInvalid_mode Error is signalled because the control packet specifies an invalid mode select (for example, blit + hash).
	RegisterCh3statclrFieldErrorcodeEnumInvalid_mode RegisterCh3statclrFieldError_codeEnumType = 0x5

	RegisterCh3statclrFieldErrorcodeShift = 16
	RegisterCh3statclrFieldErrorcodeMask  = 0xff0000
)

// GetErrorcode Indicates additional error codes for some of the error conditions.
func (r *RegisterCh3statclrType) GetErrorcode() RegisterCh3statclrFieldError_codeEnumType {
	return RegisterCh3statclrFieldError_codeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh3statclrFieldErrorcodeMask) >> RegisterCh3statclrFieldErrorcodeShift)
}

// SetErrorcode Indicates additional error codes for some of the error conditions.
func (r *RegisterCh3statclrType) SetErrorcode(value RegisterCh3statclrFieldError_codeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3statclrFieldErrorcodeMask)|(uint32(value)<<RegisterCh3statclrFieldErrorcodeShift))
}

const (
	RegisterCh3statclrFieldTagShift = 24
	RegisterCh3statclrFieldTagMask  = 0xff000000
)

// GetTag Indicates the tag from the last completed packet in the command structure.
func (r *RegisterCh3statclrType) GetTag() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh3statclrFieldTagMask) >> RegisterCh3statclrFieldTagShift)
}

// RegisterCh3stattogType DCP channel 3 status register
type RegisterCh3stattogType uint32

func (r *RegisterCh3stattogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3stattogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh3stattogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh3stattogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh3stattogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3stattogFieldHashmismatchShift = 1
	RegisterCh3stattogFieldHashmismatchMask  = 0x2
)

// GetHashmismatch This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit
func (r *RegisterCh3stattogType) GetHashmismatch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3stattogFieldHashmismatchMask) != 0
}

// SetHashmismatch This bit indicates that a hashing check operation is mismatched for the control packets that enable the HASH_CHECK bit
func (r *RegisterCh3stattogType) SetHashmismatch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3stattogFieldHashmismatchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3stattogFieldHashmismatchMask)
	}
}

const (
	RegisterCh3stattogFieldErrorsetupShift = 2
	RegisterCh3stattogFieldErrorsetupMask  = 0x4
)

// GetErrorsetup This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)
func (r *RegisterCh3stattogType) GetErrorsetup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3stattogFieldErrorsetupMask) != 0
}

// SetErrorsetup This bit indicates that the hardware detected an invalid programming configuration (such as a buffer length that is not a multiple of the natural data size for the operation)
func (r *RegisterCh3stattogType) SetErrorsetup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3stattogFieldErrorsetupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3stattogFieldErrorsetupMask)
	}
}

const (
	RegisterCh3stattogFieldErrorpacketShift = 3
	RegisterCh3stattogFieldErrorpacketMask  = 0x8
)

// GetErrorpacket This bit indicates that a bus error occurred when reading the packet or payload or when writing the status back to the packet paylaod
func (r *RegisterCh3stattogType) GetErrorpacket() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3stattogFieldErrorpacketMask) != 0
}

// SetErrorpacket This bit indicates that a bus error occurred when reading the packet or payload or when writing the status back to the packet paylaod
func (r *RegisterCh3stattogType) SetErrorpacket(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3stattogFieldErrorpacketMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3stattogFieldErrorpacketMask)
	}
}

const (
	RegisterCh3stattogFieldErrorsrcShift = 4
	RegisterCh3stattogFieldErrorsrcMask  = 0x10
)

// GetErrorsrc This bit indicates that a bus error occurred when reading from the source buffer
func (r *RegisterCh3stattogType) GetErrorsrc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3stattogFieldErrorsrcMask) != 0
}

// SetErrorsrc This bit indicates that a bus error occurred when reading from the source buffer
func (r *RegisterCh3stattogType) SetErrorsrc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3stattogFieldErrorsrcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3stattogFieldErrorsrcMask)
	}
}

const (
	RegisterCh3stattogFieldErrordstShift = 5
	RegisterCh3stattogFieldErrordstMask  = 0x20
)

// GetErrordst This bit indicates that a bus error occurred when storing to the destination buffer
func (r *RegisterCh3stattogType) GetErrordst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3stattogFieldErrordstMask) != 0
}

// SetErrordst This bit indicates that a bus error occurred when storing to the destination buffer
func (r *RegisterCh3stattogType) SetErrordst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3stattogFieldErrordstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3stattogFieldErrordstMask)
	}
}

const (
	RegisterCh3stattogFieldErrorpagefaultShift = 6
	RegisterCh3stattogFieldErrorpagefaultMask  = 0x40
)

// GetErrorpagefault This bit indicates that a page fault occurred while converting a virtual address to a physical address
func (r *RegisterCh3stattogType) GetErrorpagefault() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCh3stattogFieldErrorpagefaultMask) != 0
}

// SetErrorpagefault This bit indicates that a page fault occurred while converting a virtual address to a physical address
func (r *RegisterCh3stattogType) SetErrorpagefault(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCh3stattogFieldErrorpagefaultMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCh3stattogFieldErrorpagefaultMask)
	}
}

type RegisterCh3stattogFieldError_codeEnumType uint8

const (
	// RegisterCh3stattogFieldErrorcodeEnumNext_chain_is_0 Error is signalled because the next pointer is 0x00000000.
	RegisterCh3stattogFieldErrorcodeEnumNext_chain_is_0 RegisterCh3stattogFieldError_codeEnumType = 0x1

	// RegisterCh3stattogFieldErrorcodeEnumNo_chain Error is signalled because the semaphore is of a non-zero value and neither of the chain bits is set.
	RegisterCh3stattogFieldErrorcodeEnumNo_chain RegisterCh3stattogFieldError_codeEnumType = 0x2

	// RegisterCh3stattogFieldErrorcodeEnumContext_error Error is signalled because an error was reported while reading/writing the context buffer.
	RegisterCh3stattogFieldErrorcodeEnumContext_error RegisterCh3stattogFieldError_codeEnumType = 0x3

	// RegisterCh3stattogFieldErrorcodeEnumPayload_error Error is signalled because an error was reported while reading/writing the payload.
	RegisterCh3stattogFieldErrorcodeEnumPayload_error RegisterCh3stattogFieldError_codeEnumType = 0x4

	// RegisterCh3stattogFieldErrorcodeEnumInvalid_mode Error is signalled because the control packet specifies an invalid mode select (for example, blit + hash).
	RegisterCh3stattogFieldErrorcodeEnumInvalid_mode RegisterCh3stattogFieldError_codeEnumType = 0x5

	RegisterCh3stattogFieldErrorcodeShift = 16
	RegisterCh3stattogFieldErrorcodeMask  = 0xff0000
)

// GetErrorcode Indicates additional error codes for some of the error conditions.
func (r *RegisterCh3stattogType) GetErrorcode() RegisterCh3stattogFieldError_codeEnumType {
	return RegisterCh3stattogFieldError_codeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCh3stattogFieldErrorcodeMask) >> RegisterCh3stattogFieldErrorcodeShift)
}

// SetErrorcode Indicates additional error codes for some of the error conditions.
func (r *RegisterCh3stattogType) SetErrorcode(value RegisterCh3stattogFieldError_codeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3stattogFieldErrorcodeMask)|(uint32(value)<<RegisterCh3stattogFieldErrorcodeShift))
}

const (
	RegisterCh3stattogFieldTagShift = 24
	RegisterCh3stattogFieldTagMask  = 0xff000000
)

// GetTag Indicates the tag from the last completed packet in the command structure.
func (r *RegisterCh3stattogType) GetTag() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCh3stattogFieldTagMask) >> RegisterCh3stattogFieldTagShift)
}

// RegisterCh3optsType DCP channel 3 options register
type RegisterCh3optsType uint32

func (r *RegisterCh3optsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3optsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh3optsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh3optsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh3optsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3optsFieldRecoverytimerShift = 0
	RegisterCh3optsFieldRecoverytimerMask  = 0xffff
)

// GetRecoverytimer This field indicates the recovery time for the channel
func (r *RegisterCh3optsType) GetRecoverytimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh3optsFieldRecoverytimerMask) >> RegisterCh3optsFieldRecoverytimerShift)
}

// SetRecoverytimer This field indicates the recovery time for the channel
func (r *RegisterCh3optsType) SetRecoverytimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3optsFieldRecoverytimerMask)|(uint32(value)<<RegisterCh3optsFieldRecoverytimerShift))
}

// RegisterCh3optssetType DCP channel 3 options register
type RegisterCh3optssetType uint32

func (r *RegisterCh3optssetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3optssetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh3optssetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh3optssetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh3optssetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3optssetFieldRecoverytimerShift = 0
	RegisterCh3optssetFieldRecoverytimerMask  = 0xffff
)

// GetRecoverytimer This field indicates the recovery time for the channel
func (r *RegisterCh3optssetType) GetRecoverytimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh3optssetFieldRecoverytimerMask) >> RegisterCh3optssetFieldRecoverytimerShift)
}

// SetRecoverytimer This field indicates the recovery time for the channel
func (r *RegisterCh3optssetType) SetRecoverytimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3optssetFieldRecoverytimerMask)|(uint32(value)<<RegisterCh3optssetFieldRecoverytimerShift))
}

// RegisterCh3optsclrType DCP channel 3 options register
type RegisterCh3optsclrType uint32

func (r *RegisterCh3optsclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3optsclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh3optsclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh3optsclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh3optsclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3optsclrFieldRecoverytimerShift = 0
	RegisterCh3optsclrFieldRecoverytimerMask  = 0xffff
)

// GetRecoverytimer This field indicates the recovery time for the channel
func (r *RegisterCh3optsclrType) GetRecoverytimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh3optsclrFieldRecoverytimerMask) >> RegisterCh3optsclrFieldRecoverytimerShift)
}

// SetRecoverytimer This field indicates the recovery time for the channel
func (r *RegisterCh3optsclrType) SetRecoverytimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3optsclrFieldRecoverytimerMask)|(uint32(value)<<RegisterCh3optsclrFieldRecoverytimerShift))
}

// RegisterCh3optstogType DCP channel 3 options register
type RegisterCh3optstogType uint32

func (r *RegisterCh3optstogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCh3optstogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCh3optstogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCh3optstogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCh3optstogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCh3optstogFieldRecoverytimerShift = 0
	RegisterCh3optstogFieldRecoverytimerMask  = 0xffff
)

// GetRecoverytimer This field indicates the recovery time for the channel
func (r *RegisterCh3optstogType) GetRecoverytimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCh3optstogFieldRecoverytimerMask) >> RegisterCh3optstogFieldRecoverytimerShift)
}

// SetRecoverytimer This field indicates the recovery time for the channel
func (r *RegisterCh3optstogType) SetRecoverytimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCh3optstogFieldRecoverytimerMask)|(uint32(value)<<RegisterCh3optstogFieldRecoverytimerShift))
}

// RegisterDbgselectType DCP debug select register
type RegisterDbgselectType uint32

func (r *RegisterDbgselectType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbgselectType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbgselectType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbgselectType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbgselectType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterDbgselectFieldIndexEnumType uint8

const (
	// RegisterDbgselectFieldIndexEnumControl CONTROL
	RegisterDbgselectFieldIndexEnumControl RegisterDbgselectFieldIndexEnumType = 0x1

	// RegisterDbgselectFieldIndexEnumOtpkey0 OTPKEY0
	RegisterDbgselectFieldIndexEnumOtpkey0 RegisterDbgselectFieldIndexEnumType = 0x10

	// RegisterDbgselectFieldIndexEnumOtpkey1 OTPKEY1
	RegisterDbgselectFieldIndexEnumOtpkey1 RegisterDbgselectFieldIndexEnumType = 0x11

	// RegisterDbgselectFieldIndexEnumOtpkey2 OTPKEY2
	RegisterDbgselectFieldIndexEnumOtpkey2 RegisterDbgselectFieldIndexEnumType = 0x12

	// RegisterDbgselectFieldIndexEnumOtpkey3 OTPKEY3
	RegisterDbgselectFieldIndexEnumOtpkey3 RegisterDbgselectFieldIndexEnumType = 0x13

	RegisterDbgselectFieldIndexShift = 0
	RegisterDbgselectFieldIndexMask  = 0xff
)

// GetIndex Selects a value to read via the debug data register.
func (r *RegisterDbgselectType) GetIndex() RegisterDbgselectFieldIndexEnumType {
	return RegisterDbgselectFieldIndexEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterDbgselectFieldIndexMask) >> RegisterDbgselectFieldIndexShift)
}

// SetIndex Selects a value to read via the debug data register.
func (r *RegisterDbgselectType) SetIndex(value RegisterDbgselectFieldIndexEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbgselectFieldIndexMask)|(uint32(value)<<RegisterDbgselectFieldIndexShift))
}

// RegisterDbgdataType DCP debug data register
type RegisterDbgdataType uint32

func (r *RegisterDbgdataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbgdataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbgdataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbgdataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbgdataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbgdataFieldDataShift = 0
	RegisterDbgdataFieldDataMask  = 0xffffffff
)

// GetData Debug data
func (r *RegisterDbgdataType) GetData() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDbgdataFieldDataMask) >> RegisterDbgdataFieldDataShift)
}

// RegisterPagetableType DCP page table register
type RegisterPagetableType uint32

func (r *RegisterPagetableType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPagetableType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPagetableType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPagetableType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPagetableType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPagetableFieldEnableShift = 0
	RegisterPagetableFieldEnableMask  = 0x1
)

// GetEnable Page table enable control
func (r *RegisterPagetableType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPagetableFieldEnableMask) != 0
}

// SetEnable Page table enable control
func (r *RegisterPagetableType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPagetableFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPagetableFieldEnableMask)
	}
}

const (
	RegisterPagetableFieldFlushShift = 1
	RegisterPagetableFieldFlushMask  = 0x2
)

// GetFlush Page table flush control. To flush the TLB, write this bit to 1 and then back to 0.
func (r *RegisterPagetableType) GetFlush() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPagetableFieldFlushMask) != 0
}

// SetFlush Page table flush control. To flush the TLB, write this bit to 1 and then back to 0.
func (r *RegisterPagetableType) SetFlush(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPagetableFieldFlushMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPagetableFieldFlushMask)
	}
}

const (
	RegisterPagetableFieldBaseShift = 2
	RegisterPagetableFieldBaseMask  = 0xfffffffc
)

// GetBase Page table base address
func (r *RegisterPagetableType) GetBase() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPagetableFieldBaseMask) >> RegisterPagetableFieldBaseShift)
}

// SetBase Page table base address
func (r *RegisterPagetableType) SetBase(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPagetableFieldBaseMask)|(uint32(value)<<RegisterPagetableFieldBaseShift))
}

// RegisterVersionType DCP version register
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

// GetStep Fixed read-only value reflecting the stepping of the version of the design implementation.
func (r *RegisterVersionType) GetStep() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterVersionFieldStepMask) >> RegisterVersionFieldStepShift)
}

const (
	RegisterVersionFieldMinorShift = 16
	RegisterVersionFieldMinorMask  = 0xff0000
)

// GetMinor Fixed read-only value reflecting the MINOR version of the design implementation.
func (r *RegisterVersionType) GetMinor() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterVersionFieldMinorMask) >> RegisterVersionFieldMinorShift)
}

const (
	RegisterVersionFieldMajorShift = 24
	RegisterVersionFieldMajorMask  = 0xff000000
)

// GetMajor Fixed read-only value reflecting the MAJOR version of the design implementation.
func (r *RegisterVersionType) GetMajor() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterVersionFieldMajorMask) >> RegisterVersionFieldMajorShift)
}
