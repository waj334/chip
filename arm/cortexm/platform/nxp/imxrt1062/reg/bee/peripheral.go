//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package bee

import (
	"unsafe"
	"volatile"
)

var (
	Bee = (*_bee)(unsafe.Pointer(uintptr(0x403ec000)))
)

type _bee struct {
	Ctrl        RegisterCtrlType
	Addroffset0 RegisterAddroffset0Type
	Addroffset1 RegisterAddroffset1Type
	Aeskey0w0   RegisterAeskey0w0Type
	Aeskey0w1   RegisterAeskey0w1Type
	Aeskey0w2   RegisterAeskey0w2Type
	Aeskey0w3   RegisterAeskey0w3Type
	Status      RegisterStatusType
	Ctrnonce0w0 RegisterCtrnonce0w0Type
	Ctrnonce0w1 RegisterCtrnonce0w1Type
	Ctrnonce0w2 RegisterCtrnonce0w2Type
	Ctrnonce0w3 RegisterCtrnonce0w3Type
	Ctrnonce1w0 RegisterCtrnonce1w0Type
	Ctrnonce1w1 RegisterCtrnonce1w1Type
	Ctrnonce1w2 RegisterCtrnonce1w2Type
	Ctrnonce1w3 RegisterCtrnonce1w3Type
	Region1top  RegisterRegion1topType
	Region1bot  RegisterRegion1botType
}

// RegisterCtrlType BEE Control Register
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

type RegisterCtrlFieldBee_enableEnumType bool

const (
	// RegisterCtrlFieldBeeenableEnumBee_enable_0 Disable BEE
	RegisterCtrlFieldBeeenableEnumBee_enable_0 RegisterCtrlFieldBee_enableEnumType = false

	// RegisterCtrlFieldBeeenableEnumBee_enable_1 Enable BEE
	RegisterCtrlFieldBeeenableEnumBee_enable_1 RegisterCtrlFieldBee_enableEnumType = true

	RegisterCtrlFieldBeeenableShift = 0
	RegisterCtrlFieldBeeenableMask  = 0x1
)

// GetBeeenable BEE enable bit
func (r *RegisterCtrlType) GetBeeenable() RegisterCtrlFieldBee_enableEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldBeeenableMask) != 0
}

// SetBeeenable BEE enable bit
func (r *RegisterCtrlType) SetBeeenable(value RegisterCtrlFieldBee_enableEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldBeeenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldBeeenableMask)
	}
}

const (
	RegisterCtrlFieldCtrlclkenShift = 1
	RegisterCtrlFieldCtrlclkenMask  = 0x2
)

// GetCtrlclken Clock enable input, low inactive
func (r *RegisterCtrlType) GetCtrlclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCtrlclkenMask) != 0
}

// SetCtrlclken Clock enable input, low inactive
func (r *RegisterCtrlType) SetCtrlclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldCtrlclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldCtrlclkenMask)
	}
}

const (
	RegisterCtrlFieldCtrlsftrstnShift = 2
	RegisterCtrlFieldCtrlsftrstnMask  = 0x4
)

// GetCtrlsftrstn Soft reset input, low active
func (r *RegisterCtrlType) GetCtrlsftrstn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCtrlsftrstnMask) != 0
}

// SetCtrlsftrstn Soft reset input, low active
func (r *RegisterCtrlType) SetCtrlsftrstn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldCtrlsftrstnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldCtrlsftrstnMask)
	}
}

const (
	RegisterCtrlFieldKeyvalidShift = 4
	RegisterCtrlFieldKeyvalidMask  = 0x10
)

// GetKeyvalid AES-128 key is ready
func (r *RegisterCtrlType) GetKeyvalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldKeyvalidMask) != 0
}

// SetKeyvalid AES-128 key is ready
func (r *RegisterCtrlType) SetKeyvalid(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldKeyvalidMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldKeyvalidMask)
	}
}

type RegisterCtrlFieldKey_region_selEnumType bool

const (
	// RegisterCtrlFieldKeyregionselEnumKey_region_sel_0 Load AES key for region0
	RegisterCtrlFieldKeyregionselEnumKey_region_sel_0 RegisterCtrlFieldKey_region_selEnumType = false

	// RegisterCtrlFieldKeyregionselEnumKey_region_sel_1 Load AES key for region1
	RegisterCtrlFieldKeyregionselEnumKey_region_sel_1 RegisterCtrlFieldKey_region_selEnumType = true

	RegisterCtrlFieldKeyregionselShift = 5
	RegisterCtrlFieldKeyregionselMask  = 0x20
)

// GetKeyregionsel AES key region select
func (r *RegisterCtrlType) GetKeyregionsel() RegisterCtrlFieldKey_region_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldKeyregionselMask) != 0
}

// SetKeyregionsel AES key region select
func (r *RegisterCtrlType) SetKeyregionsel(value RegisterCtrlFieldKey_region_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldKeyregionselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldKeyregionselMask)
	}
}

const (
	RegisterCtrlFieldAcprotenShift = 6
	RegisterCtrlFieldAcprotenMask  = 0x40
)

// GetAcproten Enable access permission control When AC_PROT_EN is asserted, all encrypted regions are limited to be ARM core access only
func (r *RegisterCtrlType) GetAcproten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldAcprotenMask) != 0
}

// SetAcproten Enable access permission control When AC_PROT_EN is asserted, all encrypted regions are limited to be ARM core access only
func (r *RegisterCtrlType) SetAcproten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldAcprotenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldAcprotenMask)
	}
}

type RegisterCtrlFieldLittle_endianEnumType bool

const (
	// RegisterCtrlFieldLittleendianEnumLittle_endian_0 The input and output data of the AES core is swapped as below: {B15,B14,B13,B12,B11,B10,B9,B8, B7,B6,B5,B4,B3,B2,B1,B0} swap to {B0,B1,B2,B3,B4,B5,B6,B7, B8,B9,B10,B11,B12,B13,B14,B15}, where B0~B15 refers to Byte0 to Byte15.
	RegisterCtrlFieldLittleendianEnumLittle_endian_0 RegisterCtrlFieldLittle_endianEnumType = false

	// RegisterCtrlFieldLittleendianEnumLittle_endian_1 The input and output data of AES core is not swapped.
	RegisterCtrlFieldLittleendianEnumLittle_endian_1 RegisterCtrlFieldLittle_endianEnumType = true

	RegisterCtrlFieldLittleendianShift = 7
	RegisterCtrlFieldLittleendianMask  = 0x80
)

// GetLittleendian Endian swap control for the 16 bytes input and output data of AES core.
func (r *RegisterCtrlType) GetLittleendian() RegisterCtrlFieldLittle_endianEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldLittleendianMask) != 0
}

// SetLittleendian Endian swap control for the 16 bytes input and output data of AES core.
func (r *RegisterCtrlType) SetLittleendian(value RegisterCtrlFieldLittle_endianEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldLittleendianMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldLittleendianMask)
	}
}

const (
	RegisterCtrlFieldSecuritylevelr0Shift = 8
	RegisterCtrlFieldSecuritylevelr0Mask  = 0x300
)

// GetSecuritylevelr0 Security level of the allowed access for memory region0
func (r *RegisterCtrlType) GetSecuritylevelr0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSecuritylevelr0Mask) >> RegisterCtrlFieldSecuritylevelr0Shift)
}

// SetSecuritylevelr0 Security level of the allowed access for memory region0
func (r *RegisterCtrlType) SetSecuritylevelr0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSecuritylevelr0Mask)|(uint32(value)<<RegisterCtrlFieldSecuritylevelr0Shift))
}

type RegisterCtrlFieldCtrl_aes_mode_r0EnumType bool

const (
	// RegisterCtrlFieldCtrlaesmoder0EnumCtrl_aes_mode_r0_0 ECB
	RegisterCtrlFieldCtrlaesmoder0EnumCtrl_aes_mode_r0_0 RegisterCtrlFieldCtrl_aes_mode_r0EnumType = false

	// RegisterCtrlFieldCtrlaesmoder0EnumCtrl_aes_mode_r0_1 CTR
	RegisterCtrlFieldCtrlaesmoder0EnumCtrl_aes_mode_r0_1 RegisterCtrlFieldCtrl_aes_mode_r0EnumType = true

	RegisterCtrlFieldCtrlaesmoder0Shift = 10
	RegisterCtrlFieldCtrlaesmoder0Mask  = 0x400
)

// GetCtrlaesmoder0 AES mode of region0
func (r *RegisterCtrlType) GetCtrlaesmoder0() RegisterCtrlFieldCtrl_aes_mode_r0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCtrlaesmoder0Mask) != 0
}

// SetCtrlaesmoder0 AES mode of region0
func (r *RegisterCtrlType) SetCtrlaesmoder0(value RegisterCtrlFieldCtrl_aes_mode_r0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldCtrlaesmoder0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldCtrlaesmoder0Mask)
	}
}

const (
	RegisterCtrlFieldSecuritylevelr1Shift = 12
	RegisterCtrlFieldSecuritylevelr1Mask  = 0x3000
)

// GetSecuritylevelr1 Security level of the allowed access for memory region1
func (r *RegisterCtrlType) GetSecuritylevelr1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSecuritylevelr1Mask) >> RegisterCtrlFieldSecuritylevelr1Shift)
}

// SetSecuritylevelr1 Security level of the allowed access for memory region1
func (r *RegisterCtrlType) SetSecuritylevelr1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSecuritylevelr1Mask)|(uint32(value)<<RegisterCtrlFieldSecuritylevelr1Shift))
}

type RegisterCtrlFieldCtrl_aes_mode_r1EnumType bool

const (
	// RegisterCtrlFieldCtrlaesmoder1EnumCtrl_aes_mode_r1_0 ECB
	RegisterCtrlFieldCtrlaesmoder1EnumCtrl_aes_mode_r1_0 RegisterCtrlFieldCtrl_aes_mode_r1EnumType = false

	// RegisterCtrlFieldCtrlaesmoder1EnumCtrl_aes_mode_r1_1 CTR
	RegisterCtrlFieldCtrlaesmoder1EnumCtrl_aes_mode_r1_1 RegisterCtrlFieldCtrl_aes_mode_r1EnumType = true

	RegisterCtrlFieldCtrlaesmoder1Shift = 14
	RegisterCtrlFieldCtrlaesmoder1Mask  = 0x4000
)

// GetCtrlaesmoder1 AES mode of region1
func (r *RegisterCtrlType) GetCtrlaesmoder1() RegisterCtrlFieldCtrl_aes_mode_r1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCtrlaesmoder1Mask) != 0
}

// SetCtrlaesmoder1 AES mode of region1
func (r *RegisterCtrlType) SetCtrlaesmoder1(value RegisterCtrlFieldCtrl_aes_mode_r1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldCtrlaesmoder1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldCtrlaesmoder1Mask)
	}
}

const (
	RegisterCtrlFieldBeeenablelockShift = 16
	RegisterCtrlFieldBeeenablelockMask  = 0x10000
)

// GetBeeenablelock Lock bit for bee_enable
func (r *RegisterCtrlType) GetBeeenablelock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldBeeenablelockMask) != 0
}

// SetBeeenablelock Lock bit for bee_enable
func (r *RegisterCtrlType) SetBeeenablelock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldBeeenablelockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldBeeenablelockMask)
	}
}

const (
	RegisterCtrlFieldCtrlclkenlockShift = 17
	RegisterCtrlFieldCtrlclkenlockMask  = 0x20000
)

// GetCtrlclkenlock Lock bit for ctrl_clk_en
func (r *RegisterCtrlType) GetCtrlclkenlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCtrlclkenlockMask) != 0
}

// SetCtrlclkenlock Lock bit for ctrl_clk_en
func (r *RegisterCtrlType) SetCtrlclkenlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldCtrlclkenlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldCtrlclkenlockMask)
	}
}

const (
	RegisterCtrlFieldCtrlsftrstnlockShift = 18
	RegisterCtrlFieldCtrlsftrstnlockMask  = 0x40000
)

// GetCtrlsftrstnlock Lock bit for ctrl_sftrst
func (r *RegisterCtrlType) GetCtrlsftrstnlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCtrlsftrstnlockMask) != 0
}

// SetCtrlsftrstnlock Lock bit for ctrl_sftrst
func (r *RegisterCtrlType) SetCtrlsftrstnlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldCtrlsftrstnlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldCtrlsftrstnlockMask)
	}
}

const (
	RegisterCtrlFieldRegion1addrlockShift = 19
	RegisterCtrlFieldRegion1addrlockMask  = 0x80000
)

// GetRegion1addrlock Lock bit for region1 address boundary
func (r *RegisterCtrlType) GetRegion1addrlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldRegion1addrlockMask) != 0
}

// SetRegion1addrlock Lock bit for region1 address boundary
func (r *RegisterCtrlType) SetRegion1addrlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldRegion1addrlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldRegion1addrlockMask)
	}
}

const (
	RegisterCtrlFieldKeyvalidlockShift = 20
	RegisterCtrlFieldKeyvalidlockMask  = 0x100000
)

// GetKeyvalidlock Lock bit for key_valid
func (r *RegisterCtrlType) GetKeyvalidlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldKeyvalidlockMask) != 0
}

// SetKeyvalidlock Lock bit for key_valid
func (r *RegisterCtrlType) SetKeyvalidlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldKeyvalidlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldKeyvalidlockMask)
	}
}

const (
	RegisterCtrlFieldKeyregionsellockShift = 21
	RegisterCtrlFieldKeyregionsellockMask  = 0x200000
)

// GetKeyregionsellock Lock bit for key_region_sel
func (r *RegisterCtrlType) GetKeyregionsellock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldKeyregionsellockMask) != 0
}

// SetKeyregionsellock Lock bit for key_region_sel
func (r *RegisterCtrlType) SetKeyregionsellock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldKeyregionsellockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldKeyregionsellockMask)
	}
}

const (
	RegisterCtrlFieldAcprotenlockShift = 22
	RegisterCtrlFieldAcprotenlockMask  = 0x400000
)

// GetAcprotenlock Lock bit for ac_prot
func (r *RegisterCtrlType) GetAcprotenlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldAcprotenlockMask) != 0
}

// SetAcprotenlock Lock bit for ac_prot
func (r *RegisterCtrlType) SetAcprotenlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldAcprotenlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldAcprotenlockMask)
	}
}

const (
	RegisterCtrlFieldLittleendianlockShift = 23
	RegisterCtrlFieldLittleendianlockMask  = 0x800000
)

// GetLittleendianlock Lock bit for little_endian
func (r *RegisterCtrlType) GetLittleendianlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldLittleendianlockMask) != 0
}

// SetLittleendianlock Lock bit for little_endian
func (r *RegisterCtrlType) SetLittleendianlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldLittleendianlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldLittleendianlockMask)
	}
}

const (
	RegisterCtrlFieldSecuritylevelr0lockShift = 24
	RegisterCtrlFieldSecuritylevelr0lockMask  = 0x3000000
)

// GetSecuritylevelr0lock Lock bits for security_level_r0
func (r *RegisterCtrlType) GetSecuritylevelr0lock() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSecuritylevelr0lockMask) >> RegisterCtrlFieldSecuritylevelr0lockShift)
}

// SetSecuritylevelr0lock Lock bits for security_level_r0
func (r *RegisterCtrlType) SetSecuritylevelr0lock(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSecuritylevelr0lockMask)|(uint32(value)<<RegisterCtrlFieldSecuritylevelr0lockShift))
}

const (
	RegisterCtrlFieldCtrlaesmoder0lockShift = 26
	RegisterCtrlFieldCtrlaesmoder0lockMask  = 0x4000000
)

// GetCtrlaesmoder0lock Lock bit for region0 ctrl_aes_mode
func (r *RegisterCtrlType) GetCtrlaesmoder0lock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCtrlaesmoder0lockMask) != 0
}

// SetCtrlaesmoder0lock Lock bit for region0 ctrl_aes_mode
func (r *RegisterCtrlType) SetCtrlaesmoder0lock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldCtrlaesmoder0lockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldCtrlaesmoder0lockMask)
	}
}

const (
	RegisterCtrlFieldRegion0keylockShift = 27
	RegisterCtrlFieldRegion0keylockMask  = 0x8000000
)

// GetRegion0keylock Lock bit for region0 AES key
func (r *RegisterCtrlType) GetRegion0keylock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldRegion0keylockMask) != 0
}

// SetRegion0keylock Lock bit for region0 AES key
func (r *RegisterCtrlType) SetRegion0keylock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldRegion0keylockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldRegion0keylockMask)
	}
}

const (
	RegisterCtrlFieldSecuritylevelr1lockShift = 28
	RegisterCtrlFieldSecuritylevelr1lockMask  = 0x30000000
)

// GetSecuritylevelr1lock Lock bits for security_level_r1
func (r *RegisterCtrlType) GetSecuritylevelr1lock() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSecuritylevelr1lockMask) >> RegisterCtrlFieldSecuritylevelr1lockShift)
}

// SetSecuritylevelr1lock Lock bits for security_level_r1
func (r *RegisterCtrlType) SetSecuritylevelr1lock(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSecuritylevelr1lockMask)|(uint32(value)<<RegisterCtrlFieldSecuritylevelr1lockShift))
}

const (
	RegisterCtrlFieldCtrlaesmoder1lockShift = 30
	RegisterCtrlFieldCtrlaesmoder1lockMask  = 0x40000000
)

// GetCtrlaesmoder1lock Lock bit for region1 ctrl_aes_mode
func (r *RegisterCtrlType) GetCtrlaesmoder1lock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldCtrlaesmoder1lockMask) != 0
}

// SetCtrlaesmoder1lock Lock bit for region1 ctrl_aes_mode
func (r *RegisterCtrlType) SetCtrlaesmoder1lock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldCtrlaesmoder1lockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldCtrlaesmoder1lockMask)
	}
}

const (
	RegisterCtrlFieldRegion1keylockShift = 31
	RegisterCtrlFieldRegion1keylockMask  = 0x80000000
)

// GetRegion1keylock Lock bit for region1 AES key
func (r *RegisterCtrlType) GetRegion1keylock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldRegion1keylockMask) != 0
}

// SetRegion1keylock Lock bit for region1 AES key
func (r *RegisterCtrlType) SetRegion1keylock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldRegion1keylockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldRegion1keylockMask)
	}
}

// RegisterAddroffset0Type no description available
type RegisterAddroffset0Type uint32

func (r *RegisterAddroffset0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAddroffset0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAddroffset0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAddroffset0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAddroffset0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAddroffset0FieldAddroffset0Shift = 0
	RegisterAddroffset0FieldAddroffset0Mask  = 0xffff
)

// GetAddroffset0 Signed offset for BEE region 0
func (r *RegisterAddroffset0Type) GetAddroffset0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAddroffset0FieldAddroffset0Mask) >> RegisterAddroffset0FieldAddroffset0Shift)
}

// SetAddroffset0 Signed offset for BEE region 0
func (r *RegisterAddroffset0Type) SetAddroffset0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddroffset0FieldAddroffset0Mask)|(uint32(value)<<RegisterAddroffset0FieldAddroffset0Shift))
}

const (
	RegisterAddroffset0FieldAddroffset0lockShift = 16
	RegisterAddroffset0FieldAddroffset0lockMask  = 0xffff0000
)

// GetAddroffset0lock Lock bits for addr_offset0
func (r *RegisterAddroffset0Type) GetAddroffset0lock() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAddroffset0FieldAddroffset0lockMask) >> RegisterAddroffset0FieldAddroffset0lockShift)
}

// SetAddroffset0lock Lock bits for addr_offset0
func (r *RegisterAddroffset0Type) SetAddroffset0lock(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddroffset0FieldAddroffset0lockMask)|(uint32(value)<<RegisterAddroffset0FieldAddroffset0lockShift))
}

// RegisterAddroffset1Type no description available
type RegisterAddroffset1Type uint32

func (r *RegisterAddroffset1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAddroffset1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAddroffset1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAddroffset1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAddroffset1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAddroffset1FieldAddroffset1Shift = 0
	RegisterAddroffset1FieldAddroffset1Mask  = 0xffff
)

// GetAddroffset1 Signed offset for BEE region 1
func (r *RegisterAddroffset1Type) GetAddroffset1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAddroffset1FieldAddroffset1Mask) >> RegisterAddroffset1FieldAddroffset1Shift)
}

// SetAddroffset1 Signed offset for BEE region 1
func (r *RegisterAddroffset1Type) SetAddroffset1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddroffset1FieldAddroffset1Mask)|(uint32(value)<<RegisterAddroffset1FieldAddroffset1Shift))
}

const (
	RegisterAddroffset1FieldAddroffset1lockShift = 16
	RegisterAddroffset1FieldAddroffset1lockMask  = 0xffff0000
)

// GetAddroffset1lock Lock bits for addr_offset1
func (r *RegisterAddroffset1Type) GetAddroffset1lock() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAddroffset1FieldAddroffset1lockMask) >> RegisterAddroffset1FieldAddroffset1lockShift)
}

// SetAddroffset1lock Lock bits for addr_offset1
func (r *RegisterAddroffset1Type) SetAddroffset1lock(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAddroffset1FieldAddroffset1lockMask)|(uint32(value)<<RegisterAddroffset1FieldAddroffset1lockShift))
}

// RegisterAeskey0w0Type no description available
type RegisterAeskey0w0Type uint32

func (r *RegisterAeskey0w0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAeskey0w0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAeskey0w0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAeskey0w0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAeskey0w0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAeskey0w0FieldKey0Shift = 0
	RegisterAeskey0w0FieldKey0Mask  = 0xffffffff
)

// GetKey0 AES 128 key from software
func (r *RegisterAeskey0w0Type) GetKey0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAeskey0w0FieldKey0Mask) >> RegisterAeskey0w0FieldKey0Shift)
}

// SetKey0 AES 128 key from software
func (r *RegisterAeskey0w0Type) SetKey0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAeskey0w0FieldKey0Mask)|(uint32(value)<<RegisterAeskey0w0FieldKey0Shift))
}

// RegisterAeskey0w1Type no description available
type RegisterAeskey0w1Type uint32

func (r *RegisterAeskey0w1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAeskey0w1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAeskey0w1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAeskey0w1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAeskey0w1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAeskey0w1FieldKey1Shift = 0
	RegisterAeskey0w1FieldKey1Mask  = 0xffffffff
)

// GetKey1 AES 128 key from software
func (r *RegisterAeskey0w1Type) GetKey1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAeskey0w1FieldKey1Mask) >> RegisterAeskey0w1FieldKey1Shift)
}

// SetKey1 AES 128 key from software
func (r *RegisterAeskey0w1Type) SetKey1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAeskey0w1FieldKey1Mask)|(uint32(value)<<RegisterAeskey0w1FieldKey1Shift))
}

// RegisterAeskey0w2Type no description available
type RegisterAeskey0w2Type uint32

func (r *RegisterAeskey0w2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAeskey0w2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAeskey0w2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAeskey0w2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAeskey0w2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAeskey0w2FieldKey2Shift = 0
	RegisterAeskey0w2FieldKey2Mask  = 0xffffffff
)

// GetKey2 AES 128 key from software
func (r *RegisterAeskey0w2Type) GetKey2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAeskey0w2FieldKey2Mask) >> RegisterAeskey0w2FieldKey2Shift)
}

// SetKey2 AES 128 key from software
func (r *RegisterAeskey0w2Type) SetKey2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAeskey0w2FieldKey2Mask)|(uint32(value)<<RegisterAeskey0w2FieldKey2Shift))
}

// RegisterAeskey0w3Type no description available
type RegisterAeskey0w3Type uint32

func (r *RegisterAeskey0w3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAeskey0w3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAeskey0w3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAeskey0w3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAeskey0w3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAeskey0w3FieldKey3Shift = 0
	RegisterAeskey0w3FieldKey3Mask  = 0xffffffff
)

// GetKey3 AES 128 key from software
func (r *RegisterAeskey0w3Type) GetKey3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAeskey0w3FieldKey3Mask) >> RegisterAeskey0w3FieldKey3Shift)
}

// SetKey3 AES 128 key from software
func (r *RegisterAeskey0w3Type) SetKey3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAeskey0w3FieldKey3Mask)|(uint32(value)<<RegisterAeskey0w3FieldKey3Shift))
}

// RegisterStatusType no description available
type RegisterStatusType uint32

func (r *RegisterStatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterStatusType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterStatusType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterStatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStatusFieldIrqvecShift = 0
	RegisterStatusFieldIrqvecMask  = 0xff
)

// GetIrqvec bit 7: Protected region-3 access violation bit 6: Protected region-2 access violation bit 5: Protected region-1 access violation bit 4: Protected region-0 access violation bit 3: Region-1 read channel security violation bit 2: Read channel illegal access detected bit 1: Region-0 read channel security violation bit 0: Disable abort
func (r *RegisterStatusType) GetIrqvec() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldIrqvecMask) >> RegisterStatusFieldIrqvecShift)
}

// ClearIrqvec bit 7: Protected region-3 access violation bit 6: Protected region-2 access violation bit 5: Protected region-1 access violation bit 4: Protected region-0 access violation bit 3: Region-1 read channel security violation bit 2: Read channel illegal access detected bit 1: Region-0 read channel security violation bit 0: Disable abort
//
// ClearIrqvec clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterStatusType) ClearIrqvec(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterStatusFieldIrqvecShift) & RegisterStatusFieldIrqvecMask))
}

const (
	RegisterStatusFieldBeeidleShift = 8
	RegisterStatusFieldBeeidleMask  = 0x100
)

// GetBeeidle 1'b1: BEE is idle; 1'b0: BEE is active
func (r *RegisterStatusType) GetBeeidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldBeeidleMask) != 0
}

// RegisterCtrnonce0w0Type no description available
type RegisterCtrnonce0w0Type uint32

func (r *RegisterCtrnonce0w0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrnonce0w0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrnonce0w0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrnonce0w0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrnonce0w0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrnonce0w0FieldNonce00Shift = 0
	RegisterCtrnonce0w0FieldNonce00Mask  = 0xffffffff
)

// SetNonce00 Nonce0 from software for CTR, for region0. Nonce0={Nonce03,Nonce02,Nonce01,Nonce00}
func (r *RegisterCtrnonce0w0Type) SetNonce00(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrnonce0w0FieldNonce00Mask)|(uint32(value)<<RegisterCtrnonce0w0FieldNonce00Shift))
}

// RegisterCtrnonce0w1Type no description available
type RegisterCtrnonce0w1Type uint32

func (r *RegisterCtrnonce0w1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrnonce0w1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrnonce0w1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrnonce0w1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrnonce0w1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrnonce0w1FieldNonce01Shift = 0
	RegisterCtrnonce0w1FieldNonce01Mask  = 0xffffffff
)

// SetNonce01 Nonce0 from software for CTR, for region0. Nonce0={Nonce03,Nonce02,Nonce01,Nonce00}
func (r *RegisterCtrnonce0w1Type) SetNonce01(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrnonce0w1FieldNonce01Mask)|(uint32(value)<<RegisterCtrnonce0w1FieldNonce01Shift))
}

// RegisterCtrnonce0w2Type no description available
type RegisterCtrnonce0w2Type uint32

func (r *RegisterCtrnonce0w2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrnonce0w2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrnonce0w2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrnonce0w2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrnonce0w2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrnonce0w2FieldNonce02Shift = 0
	RegisterCtrnonce0w2FieldNonce02Mask  = 0xffffffff
)

// SetNonce02 Nonce0 from software for CTR, for region0. Nonce0={Nonce03,Nonce02,Nonce01,Nonce00}
func (r *RegisterCtrnonce0w2Type) SetNonce02(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrnonce0w2FieldNonce02Mask)|(uint32(value)<<RegisterCtrnonce0w2FieldNonce02Shift))
}

// RegisterCtrnonce0w3Type no description available
type RegisterCtrnonce0w3Type uint32

func (r *RegisterCtrnonce0w3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrnonce0w3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrnonce0w3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrnonce0w3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrnonce0w3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrnonce0w3FieldNonce03Shift = 0
	RegisterCtrnonce0w3FieldNonce03Mask  = 0xffffffff
)

// SetNonce03 Nonce0 from software for CTR, for region0. Nonce0={Nonce03,Nonce02,Nonce01,Nonce00}
func (r *RegisterCtrnonce0w3Type) SetNonce03(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrnonce0w3FieldNonce03Mask)|(uint32(value)<<RegisterCtrnonce0w3FieldNonce03Shift))
}

// RegisterCtrnonce1w0Type no description available
type RegisterCtrnonce1w0Type uint32

func (r *RegisterCtrnonce1w0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrnonce1w0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrnonce1w0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrnonce1w0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrnonce1w0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrnonce1w0FieldNonce10Shift = 0
	RegisterCtrnonce1w0FieldNonce10Mask  = 0xffffffff
)

// SetNonce10 Nonce1 from software for CTR, for region1. Nonce1={Nonce13,Nonce12,Nonce11,Nonce10}
func (r *RegisterCtrnonce1w0Type) SetNonce10(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrnonce1w0FieldNonce10Mask)|(uint32(value)<<RegisterCtrnonce1w0FieldNonce10Shift))
}

// RegisterCtrnonce1w1Type no description available
type RegisterCtrnonce1w1Type uint32

func (r *RegisterCtrnonce1w1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrnonce1w1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrnonce1w1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrnonce1w1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrnonce1w1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrnonce1w1FieldNonce11Shift = 0
	RegisterCtrnonce1w1FieldNonce11Mask  = 0xffffffff
)

// SetNonce11 Nonce1 from software for CTR, for region1. Nonce1={Nonce13,Nonce12,Nonce11,Nonce10}
func (r *RegisterCtrnonce1w1Type) SetNonce11(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrnonce1w1FieldNonce11Mask)|(uint32(value)<<RegisterCtrnonce1w1FieldNonce11Shift))
}

// RegisterCtrnonce1w2Type no description available
type RegisterCtrnonce1w2Type uint32

func (r *RegisterCtrnonce1w2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrnonce1w2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrnonce1w2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrnonce1w2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrnonce1w2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrnonce1w2FieldNonce12Shift = 0
	RegisterCtrnonce1w2FieldNonce12Mask  = 0xffffffff
)

// SetNonce12 Nonce1 from software for CTR, for region1. Nonce1={Nonce13,Nonce12,Nonce11,Nonce10}
func (r *RegisterCtrnonce1w2Type) SetNonce12(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrnonce1w2FieldNonce12Mask)|(uint32(value)<<RegisterCtrnonce1w2FieldNonce12Shift))
}

// RegisterCtrnonce1w3Type no description available
type RegisterCtrnonce1w3Type uint32

func (r *RegisterCtrnonce1w3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrnonce1w3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrnonce1w3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrnonce1w3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrnonce1w3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrnonce1w3FieldNonce13Shift = 0
	RegisterCtrnonce1w3FieldNonce13Mask  = 0xffffffff
)

// SetNonce13 Nonce1 from software for CTR, for region1. Nonce1={Nonce13,Nonce12,Nonce11,Nonce10}
func (r *RegisterCtrnonce1w3Type) SetNonce13(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrnonce1w3FieldNonce13Mask)|(uint32(value)<<RegisterCtrnonce1w3FieldNonce13Shift))
}

// RegisterRegion1topType no description available
type RegisterRegion1topType uint32

func (r *RegisterRegion1topType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegion1topType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegion1topType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegion1topType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegion1topType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegion1topFieldRegion1topShift = 0
	RegisterRegion1topFieldRegion1topMask  = 0xffffffff
)

// GetRegion1top Address upper limit of region1
func (r *RegisterRegion1topType) GetRegion1top() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegion1topFieldRegion1topMask) >> RegisterRegion1topFieldRegion1topShift)
}

// SetRegion1top Address upper limit of region1
func (r *RegisterRegion1topType) SetRegion1top(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegion1topFieldRegion1topMask)|(uint32(value)<<RegisterRegion1topFieldRegion1topShift))
}

// RegisterRegion1botType no description available
type RegisterRegion1botType uint32

func (r *RegisterRegion1botType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegion1botType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegion1botType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegion1botType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegion1botType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegion1botFieldRegion1botShift = 0
	RegisterRegion1botFieldRegion1botMask  = 0xffffffff
)

// GetRegion1bot Address lower limit of region1
func (r *RegisterRegion1botType) GetRegion1bot() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegion1botFieldRegion1botMask) >> RegisterRegion1botFieldRegion1botShift)
}

// SetRegion1bot Address lower limit of region1
func (r *RegisterRegion1botType) SetRegion1bot(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegion1botFieldRegion1botMask)|(uint32(value)<<RegisterRegion1botFieldRegion1botShift))
}
