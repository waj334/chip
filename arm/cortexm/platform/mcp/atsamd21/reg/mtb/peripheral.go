//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && (atsamd21j18a || atsamd21e15a || atsamd21e15b || atsamd21e15bu || atsamd21e15cu || atsamd21e15l || atsamd21e16a || atsamd21e16b || atsamd21e16bu || atsamd21e16cu || atsamd21e16l || atsamd21e17a || atsamd21e17d || atsamd21e17du || atsamd21e17l || atsamd21e18a || atsamd21g15a || atsamd21g15b || atsamd21g15l || atsamd21g16a || atsamd21g16b || atsamd21g16l || atsamd21g17a || atsamd21g17au || atsamd21g17d || atsamd21g17l || atsamd21g18a || atsamd21g18au || atsamd21j15a || atsamd21j15b || atsamd21j16a || atsamd21j16b || atsamd21j17a || atsamd21j17d)

package mtb

import (
	"unsafe"
	"volatile"
)

var (
	Mtb = (*_mtb)(unsafe.Pointer(uintptr(0x41006000)))
)

type _mtb struct {
	Position   RegisterPositionType
	Master     RegisterMasterType
	Flow       RegisterFlowType
	Base       RegisterBaseType
	_          [3824]byte
	Itctrl     RegisterItctrlType
	_          [156]byte
	Claimset   RegisterClaimsetType
	Claimclr   RegisterClaimclrType
	_          [8]byte
	Lockaccess RegisterLockaccessType
	Lockstatus RegisterLockstatusType
	Authstatus RegisterAuthstatusType
	Devarch    RegisterDevarchType
	_          [8]byte
	Devid      RegisterDevidType
	Devtype    RegisterDevtypeType
	Pid4       RegisterPid4Type
	Pid5       RegisterPid5Type
	Pid6       RegisterPid6Type
	Pid7       RegisterPid7Type
	Pid0       RegisterPid0Type
	Pid1       RegisterPid1Type
	Pid2       RegisterPid2Type
	Pid3       RegisterPid3Type
	Cid0       RegisterCid0Type
	Cid1       RegisterCid1Type
	Cid2       RegisterCid2Type
	Cid3       RegisterCid3Type
}

// RegisterPositionType MTB Position
type RegisterPositionType uint32

func (r *RegisterPositionType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPositionType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPositionType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPositionType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPositionType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPositionFieldWrapShift = 2
	RegisterPositionFieldWrapMask  = 0x4
)

// GetWrap Pointer Value Wraps
func (r *RegisterPositionType) GetWrap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPositionFieldWrapMask) != 0
}

// SetWrap Pointer Value Wraps
func (r *RegisterPositionType) SetWrap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPositionFieldWrapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPositionFieldWrapMask)
	}
}

const (
	RegisterPositionFieldPointerShift = 3
	RegisterPositionFieldPointerMask  = 0xfffffff8
)

// GetPointer Trace Packet Location Pointer
func (r *RegisterPositionType) GetPointer() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPositionFieldPointerMask) >> RegisterPositionFieldPointerShift)
}

// SetPointer Trace Packet Location Pointer
func (r *RegisterPositionType) SetPointer(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPositionFieldPointerMask)|(uint32(value)<<RegisterPositionFieldPointerShift))
}

// RegisterMasterType MTB Master
type RegisterMasterType uint32

func (r *RegisterMasterType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMasterType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMasterType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMasterType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMasterType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMasterFieldMaskShift = 0
	RegisterMasterFieldMaskMask  = 0x1f
)

// GetMask Maximum Value of the Trace Buffer in SRAM
func (r *RegisterMasterType) GetMask() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMasterFieldMaskMask) >> RegisterMasterFieldMaskShift)
}

// SetMask Maximum Value of the Trace Buffer in SRAM
func (r *RegisterMasterType) SetMask(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMasterFieldMaskMask)|(uint32(value)<<RegisterMasterFieldMaskShift))
}

const (
	RegisterMasterFieldTstartenShift = 5
	RegisterMasterFieldTstartenMask  = 0x20
)

// GetTstarten Trace Start Input Enable
func (r *RegisterMasterType) GetTstarten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMasterFieldTstartenMask) != 0
}

// SetTstarten Trace Start Input Enable
func (r *RegisterMasterType) SetTstarten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMasterFieldTstartenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMasterFieldTstartenMask)
	}
}

const (
	RegisterMasterFieldTstopenShift = 6
	RegisterMasterFieldTstopenMask  = 0x40
)

// GetTstopen Trace Stop Input Enable
func (r *RegisterMasterType) GetTstopen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMasterFieldTstopenMask) != 0
}

// SetTstopen Trace Stop Input Enable
func (r *RegisterMasterType) SetTstopen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMasterFieldTstopenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMasterFieldTstopenMask)
	}
}

const (
	RegisterMasterFieldSfrwprivShift = 7
	RegisterMasterFieldSfrwprivMask  = 0x80
)

// GetSfrwpriv Special Function Register Write Privilege
func (r *RegisterMasterType) GetSfrwpriv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMasterFieldSfrwprivMask) != 0
}

// SetSfrwpriv Special Function Register Write Privilege
func (r *RegisterMasterType) SetSfrwpriv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMasterFieldSfrwprivMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMasterFieldSfrwprivMask)
	}
}

const (
	RegisterMasterFieldRamprivShift = 8
	RegisterMasterFieldRamprivMask  = 0x100
)

// GetRampriv SRAM Privilege
func (r *RegisterMasterType) GetRampriv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMasterFieldRamprivMask) != 0
}

// SetRampriv SRAM Privilege
func (r *RegisterMasterType) SetRampriv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMasterFieldRamprivMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMasterFieldRamprivMask)
	}
}

const (
	RegisterMasterFieldHaltreqShift = 9
	RegisterMasterFieldHaltreqMask  = 0x200
)

// GetHaltreq Halt Request
func (r *RegisterMasterType) GetHaltreq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMasterFieldHaltreqMask) != 0
}

// SetHaltreq Halt Request
func (r *RegisterMasterType) SetHaltreq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMasterFieldHaltreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMasterFieldHaltreqMask)
	}
}

const (
	RegisterMasterFieldEnShift = 31
	RegisterMasterFieldEnMask  = 0x80000000
)

// GetEn Main Trace Enable
func (r *RegisterMasterType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMasterFieldEnMask) != 0
}

// SetEn Main Trace Enable
func (r *RegisterMasterType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMasterFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMasterFieldEnMask)
	}
}

// RegisterFlowType MTB Flow
type RegisterFlowType uint32

func (r *RegisterFlowType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFlowType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFlowType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFlowType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFlowType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFlowFieldAutostopShift = 0
	RegisterFlowFieldAutostopMask  = 0x1
)

// GetAutostop Auto Stop Tracing
func (r *RegisterFlowType) GetAutostop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFlowFieldAutostopMask) != 0
}

// SetAutostop Auto Stop Tracing
func (r *RegisterFlowType) SetAutostop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFlowFieldAutostopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFlowFieldAutostopMask)
	}
}

const (
	RegisterFlowFieldAutohaltShift = 1
	RegisterFlowFieldAutohaltMask  = 0x2
)

// GetAutohalt Auto Halt Request
func (r *RegisterFlowType) GetAutohalt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFlowFieldAutohaltMask) != 0
}

// SetAutohalt Auto Halt Request
func (r *RegisterFlowType) SetAutohalt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFlowFieldAutohaltMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFlowFieldAutohaltMask)
	}
}

const (
	RegisterFlowFieldWatermarkShift = 3
	RegisterFlowFieldWatermarkMask  = 0xfffffff8
)

// GetWatermark Watermark value
func (r *RegisterFlowType) GetWatermark() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterFlowFieldWatermarkMask) >> RegisterFlowFieldWatermarkShift)
}

// SetWatermark Watermark value
func (r *RegisterFlowType) SetWatermark(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlowFieldWatermarkMask)|(uint32(value)<<RegisterFlowFieldWatermarkShift))
}

// RegisterBaseType MTB Base
type RegisterBaseType uint32

func (r *RegisterBaseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBaseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBaseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBaseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBaseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterItctrlType MTB Integration Mode Control
type RegisterItctrlType uint32

func (r *RegisterItctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterClaimsetType MTB Claim Set
type RegisterClaimsetType uint32

func (r *RegisterClaimsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClaimsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClaimsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClaimsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClaimsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterClaimclrType MTB Claim Clear
type RegisterClaimclrType uint32

func (r *RegisterClaimclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClaimclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClaimclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClaimclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClaimclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterLockaccessType MTB Lock Access
type RegisterLockaccessType uint32

func (r *RegisterLockaccessType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLockaccessType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLockaccessType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLockaccessType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLockaccessType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterLockstatusType MTB Lock Status
type RegisterLockstatusType uint32

func (r *RegisterLockstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLockstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLockstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLockstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLockstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterAuthstatusType MTB Authentication Status
type RegisterAuthstatusType uint32

func (r *RegisterAuthstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAuthstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAuthstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAuthstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAuthstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterDevarchType MTB Device Architecture
type RegisterDevarchType uint32

func (r *RegisterDevarchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDevarchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDevarchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDevarchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDevarchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterDevidType MTB Device Configuration
type RegisterDevidType uint32

func (r *RegisterDevidType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDevidType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDevidType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDevidType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDevidType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterDevtypeType MTB Device Type
type RegisterDevtypeType uint32

func (r *RegisterDevtypeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDevtypeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDevtypeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDevtypeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDevtypeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterPid4Type CoreSight
type RegisterPid4Type uint32

func (r *RegisterPid4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPid4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPid4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPid4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPid4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterPid5Type CoreSight
type RegisterPid5Type uint32

func (r *RegisterPid5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPid5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPid5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPid5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPid5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterPid6Type CoreSight
type RegisterPid6Type uint32

func (r *RegisterPid6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPid6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPid6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPid6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPid6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterPid7Type CoreSight
type RegisterPid7Type uint32

func (r *RegisterPid7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPid7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPid7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPid7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPid7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterPid0Type CoreSight
type RegisterPid0Type uint32

func (r *RegisterPid0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPid0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPid0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPid0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPid0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterPid1Type CoreSight
type RegisterPid1Type uint32

func (r *RegisterPid1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPid1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPid1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPid1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPid1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterPid2Type CoreSight
type RegisterPid2Type uint32

func (r *RegisterPid2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPid2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPid2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPid2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPid2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterPid3Type CoreSight
type RegisterPid3Type uint32

func (r *RegisterPid3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPid3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPid3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPid3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPid3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterCid0Type CoreSight
type RegisterCid0Type uint32

func (r *RegisterCid0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCid0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCid0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCid0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCid0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterCid1Type CoreSight
type RegisterCid1Type uint32

func (r *RegisterCid1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCid1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCid1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCid1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCid1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterCid2Type CoreSight
type RegisterCid2Type uint32

func (r *RegisterCid2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCid2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCid2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCid2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCid2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterCid3Type CoreSight
type RegisterCid3Type uint32

func (r *RegisterCid3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCid3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCid3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCid3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCid3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}
