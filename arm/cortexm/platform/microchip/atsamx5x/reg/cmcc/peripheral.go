//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package cmcc

import (
	"unsafe"
	"volatile"
)

var (
	Cmcc = (*_cmcc)(unsafe.Pointer(uintptr(0x41006000)))
)

type _cmcc struct {
	Type   RegisterTypeType
	Cfg    RegisterCfgType
	Ctrl   RegisterCtrlType
	Sr     RegisterSrType
	Lckway RegisterLckwayType
	_      [12]byte
	Maint0 RegisterMaint0Type
	Maint1 RegisterMaint1Type
	Mcfg   RegisterMcfgType
	Men    RegisterMenType
	Mctrl  RegisterMctrlType
	Msr    RegisterMsrType
}

// RegisterTypeType Cache Type Register
type RegisterTypeType uint32

func (r *RegisterTypeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTypeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTypeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTypeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTypeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTypeFieldGclkShift = 1
	RegisterTypeFieldGclkMask  = 0x2
)

// GetGclk dynamic Clock Gating supported
func (r *RegisterTypeType) GetGclk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTypeFieldGclkMask) != 0
}

const (
	RegisterTypeFieldRrpShift = 4
	RegisterTypeFieldRrpMask  = 0x10
)

// GetRrp Round Robin Policy supported
func (r *RegisterTypeType) GetRrp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTypeFieldRrpMask) != 0
}

type RegisterTypeFieldWaynumEnumType uint8

const (
	// RegisterTypeFieldWaynumEnumDmapped Direct Mapped Cache
	RegisterTypeFieldWaynumEnumDmapped RegisterTypeFieldWaynumEnumType = 0x0

	// RegisterTypeFieldWaynumEnumArch2way 2-WAY set associative
	RegisterTypeFieldWaynumEnumArch2way RegisterTypeFieldWaynumEnumType = 0x1

	// RegisterTypeFieldWaynumEnumArch4way 4-WAY set associative
	RegisterTypeFieldWaynumEnumArch4way RegisterTypeFieldWaynumEnumType = 0x2

	RegisterTypeFieldWaynumShift = 5
	RegisterTypeFieldWaynumMask  = 0x60
)

// GetWaynum Number of Way
func (r *RegisterTypeType) GetWaynum() RegisterTypeFieldWaynumEnumType {
	return RegisterTypeFieldWaynumEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTypeFieldWaynumMask) >> RegisterTypeFieldWaynumShift)
}

const (
	RegisterTypeFieldLckdownShift = 7
	RegisterTypeFieldLckdownMask  = 0x80
)

// GetLckdown Lock Down supported
func (r *RegisterTypeType) GetLckdown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTypeFieldLckdownMask) != 0
}

type RegisterTypeFieldCsizeEnumType uint8

const (
	// RegisterTypeFieldCsizeEnumCsize_1kb Cache Size is 1 KB
	RegisterTypeFieldCsizeEnumCsize_1kb RegisterTypeFieldCsizeEnumType = 0x0

	// RegisterTypeFieldCsizeEnumCsize_2kb Cache Size is 2 KB
	RegisterTypeFieldCsizeEnumCsize_2kb RegisterTypeFieldCsizeEnumType = 0x1

	// RegisterTypeFieldCsizeEnumCsize_4kb Cache Size is 4 KB
	RegisterTypeFieldCsizeEnumCsize_4kb RegisterTypeFieldCsizeEnumType = 0x2

	// RegisterTypeFieldCsizeEnumCsize_8kb Cache Size is 8 KB
	RegisterTypeFieldCsizeEnumCsize_8kb RegisterTypeFieldCsizeEnumType = 0x3

	// RegisterTypeFieldCsizeEnumCsize_16kb Cache Size is 16 KB
	RegisterTypeFieldCsizeEnumCsize_16kb RegisterTypeFieldCsizeEnumType = 0x4

	// RegisterTypeFieldCsizeEnumCsize_32kb Cache Size is 32 KB
	RegisterTypeFieldCsizeEnumCsize_32kb RegisterTypeFieldCsizeEnumType = 0x5

	// RegisterTypeFieldCsizeEnumCsize_64kb Cache Size is 64 KB
	RegisterTypeFieldCsizeEnumCsize_64kb RegisterTypeFieldCsizeEnumType = 0x6

	RegisterTypeFieldCsizeShift = 8
	RegisterTypeFieldCsizeMask  = 0x700
)

// GetCsize Cache Size
func (r *RegisterTypeType) GetCsize() RegisterTypeFieldCsizeEnumType {
	return RegisterTypeFieldCsizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTypeFieldCsizeMask) >> RegisterTypeFieldCsizeShift)
}

type RegisterTypeFieldClsizeEnumType uint8

const (
	// RegisterTypeFieldClsizeEnumClsize_4b Cache Line Size is 4 bytes
	RegisterTypeFieldClsizeEnumClsize_4b RegisterTypeFieldClsizeEnumType = 0x0

	// RegisterTypeFieldClsizeEnumClsize_8b Cache Line Size is 8 bytes
	RegisterTypeFieldClsizeEnumClsize_8b RegisterTypeFieldClsizeEnumType = 0x1

	// RegisterTypeFieldClsizeEnumClsize_16b Cache Line Size is 16 bytes
	RegisterTypeFieldClsizeEnumClsize_16b RegisterTypeFieldClsizeEnumType = 0x2

	// RegisterTypeFieldClsizeEnumClsize_32b Cache Line Size is 32 bytes
	RegisterTypeFieldClsizeEnumClsize_32b RegisterTypeFieldClsizeEnumType = 0x3

	// RegisterTypeFieldClsizeEnumClsize_64b Cache Line Size is 64 bytes
	RegisterTypeFieldClsizeEnumClsize_64b RegisterTypeFieldClsizeEnumType = 0x4

	// RegisterTypeFieldClsizeEnumClsize_128b Cache Line Size is 128 bytes
	RegisterTypeFieldClsizeEnumClsize_128b RegisterTypeFieldClsizeEnumType = 0x5

	RegisterTypeFieldClsizeShift = 11
	RegisterTypeFieldClsizeMask  = 0x3800
)

// GetClsize Cache Line Size
func (r *RegisterTypeType) GetClsize() RegisterTypeFieldClsizeEnumType {
	return RegisterTypeFieldClsizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTypeFieldClsizeMask) >> RegisterTypeFieldClsizeShift)
}

// RegisterCfgType Cache Configuration Register
type RegisterCfgType uint32

func (r *RegisterCfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCfgFieldIcdisShift = 1
	RegisterCfgFieldIcdisMask  = 0x2
)

// GetIcdis Instruction Cache Disable
func (r *RegisterCfgType) GetIcdis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgFieldIcdisMask) != 0
}

// SetIcdis Instruction Cache Disable
func (r *RegisterCfgType) SetIcdis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgFieldIcdisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgFieldIcdisMask)
	}
}

const (
	RegisterCfgFieldDcdisShift = 2
	RegisterCfgFieldDcdisMask  = 0x4
)

// GetDcdis Data Cache Disable
func (r *RegisterCfgType) GetDcdis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgFieldDcdisMask) != 0
}

// SetDcdis Data Cache Disable
func (r *RegisterCfgType) SetDcdis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCfgFieldDcdisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCfgFieldDcdisMask)
	}
}

type RegisterCfgFieldCsizeswEnumType uint8

const (
	// RegisterCfgFieldCsizeswEnumConf_csize_1kb The Cache Size is configured to 1KB
	RegisterCfgFieldCsizeswEnumConf_csize_1kb RegisterCfgFieldCsizeswEnumType = 0x0

	// RegisterCfgFieldCsizeswEnumConf_csize_2kb The Cache Size is configured to 2KB
	RegisterCfgFieldCsizeswEnumConf_csize_2kb RegisterCfgFieldCsizeswEnumType = 0x1

	// RegisterCfgFieldCsizeswEnumConf_csize_4kb The Cache Size is configured to 4KB
	RegisterCfgFieldCsizeswEnumConf_csize_4kb RegisterCfgFieldCsizeswEnumType = 0x2

	// RegisterCfgFieldCsizeswEnumConf_csize_8kb The Cache Size is configured to 8KB
	RegisterCfgFieldCsizeswEnumConf_csize_8kb RegisterCfgFieldCsizeswEnumType = 0x3

	// RegisterCfgFieldCsizeswEnumConf_csize_16kb The Cache Size is configured to 16KB
	RegisterCfgFieldCsizeswEnumConf_csize_16kb RegisterCfgFieldCsizeswEnumType = 0x4

	// RegisterCfgFieldCsizeswEnumConf_csize_32kb The Cache Size is configured to 32KB
	RegisterCfgFieldCsizeswEnumConf_csize_32kb RegisterCfgFieldCsizeswEnumType = 0x5

	// RegisterCfgFieldCsizeswEnumConf_csize_64kb The Cache Size is configured to 64KB
	RegisterCfgFieldCsizeswEnumConf_csize_64kb RegisterCfgFieldCsizeswEnumType = 0x6

	RegisterCfgFieldCsizeswShift = 4
	RegisterCfgFieldCsizeswMask  = 0x70
)

// GetCsizesw Cache size configured by software
func (r *RegisterCfgType) GetCsizesw() RegisterCfgFieldCsizeswEnumType {
	return RegisterCfgFieldCsizeswEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterCfgFieldCsizeswMask) >> RegisterCfgFieldCsizeswShift)
}

// SetCsizesw Cache size configured by software
func (r *RegisterCfgType) SetCsizesw(value RegisterCfgFieldCsizeswEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCfgFieldCsizeswMask)|(uint32(value)<<RegisterCfgFieldCsizeswShift))
}

// RegisterCtrlType Cache Control Register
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
	RegisterCtrlFieldCenShift = 0
	RegisterCtrlFieldCenMask  = 0x1
)

// SetCen Cache Controller Enable
func (r *RegisterCtrlType) SetCen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldCenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldCenMask)
	}
}

// RegisterSrType Cache Status Register
type RegisterSrType uint32

func (r *RegisterSrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSrFieldCstsShift = 0
	RegisterSrFieldCstsMask  = 0x1
)

// GetCsts Cache Controller Status
func (r *RegisterSrType) GetCsts() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrFieldCstsMask) != 0
}

// RegisterLckwayType Cache Lock per Way Register
type RegisterLckwayType uint32

func (r *RegisterLckwayType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLckwayType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLckwayType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLckwayType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLckwayType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLckwayFieldLckwayShift = 0
	RegisterLckwayFieldLckwayMask  = 0xf
)

// GetLckway Lockdown way Register
func (r *RegisterLckwayType) GetLckway() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLckwayFieldLckwayMask) >> RegisterLckwayFieldLckwayShift)
}

// SetLckway Lockdown way Register
func (r *RegisterLckwayType) SetLckway(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLckwayFieldLckwayMask)|(uint32(value)<<RegisterLckwayFieldLckwayShift))
}

// RegisterMaint0Type Cache Maintenance Register 0
type RegisterMaint0Type uint32

func (r *RegisterMaint0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMaint0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMaint0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMaint0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMaint0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMaint0FieldInvallShift = 0
	RegisterMaint0FieldInvallMask  = 0x1
)

// SetInvall Cache Controller invalidate All
func (r *RegisterMaint0Type) SetInvall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMaint0FieldInvallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMaint0FieldInvallMask)
	}
}

// RegisterMaint1Type Cache Maintenance Register 1
type RegisterMaint1Type uint32

func (r *RegisterMaint1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMaint1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMaint1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMaint1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMaint1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMaint1FieldIndexShift = 4
	RegisterMaint1FieldIndexMask  = 0xff0
)

// SetIndex Invalidate Index
func (r *RegisterMaint1Type) SetIndex(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMaint1FieldIndexMask)|(uint32(value)<<RegisterMaint1FieldIndexShift))
}

type RegisterMaint1FieldWayEnumType uint8

const (
	// RegisterMaint1FieldWayEnumWay0 Way 0 is selection for index invalidation
	RegisterMaint1FieldWayEnumWay0 RegisterMaint1FieldWayEnumType = 0x0

	// RegisterMaint1FieldWayEnumWay1 Way 1 is selection for index invalidation
	RegisterMaint1FieldWayEnumWay1 RegisterMaint1FieldWayEnumType = 0x1

	// RegisterMaint1FieldWayEnumWay2 Way 2 is selection for index invalidation
	RegisterMaint1FieldWayEnumWay2 RegisterMaint1FieldWayEnumType = 0x2

	// RegisterMaint1FieldWayEnumWay3 Way 3 is selection for index invalidation
	RegisterMaint1FieldWayEnumWay3 RegisterMaint1FieldWayEnumType = 0x3

	RegisterMaint1FieldWayShift = 28
	RegisterMaint1FieldWayMask  = 0xf0000000
)

// SetWay Invalidate Way
func (r *RegisterMaint1Type) SetWay(value RegisterMaint1FieldWayEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMaint1FieldWayMask)|(uint32(value)<<RegisterMaint1FieldWayShift))
}

// RegisterMcfgType Cache Monitor Configuration Register
type RegisterMcfgType uint32

func (r *RegisterMcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMcfgFieldModeEnumType uint8

const (
	// RegisterMcfgFieldModeEnumCycle_count Cycle counter
	RegisterMcfgFieldModeEnumCycle_count RegisterMcfgFieldModeEnumType = 0x0

	// RegisterMcfgFieldModeEnumIhit_count Instruction hit counter
	RegisterMcfgFieldModeEnumIhit_count RegisterMcfgFieldModeEnumType = 0x1

	// RegisterMcfgFieldModeEnumDhit_count Data hit counter
	RegisterMcfgFieldModeEnumDhit_count RegisterMcfgFieldModeEnumType = 0x2

	RegisterMcfgFieldModeShift = 0
	RegisterMcfgFieldModeMask  = 0x3
)

// GetMode Cache Controller Monitor Counter Mode
func (r *RegisterMcfgType) GetMode() RegisterMcfgFieldModeEnumType {
	return RegisterMcfgFieldModeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMcfgFieldModeMask) >> RegisterMcfgFieldModeShift)
}

// SetMode Cache Controller Monitor Counter Mode
func (r *RegisterMcfgType) SetMode(value RegisterMcfgFieldModeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMcfgFieldModeMask)|(uint32(value)<<RegisterMcfgFieldModeShift))
}

// RegisterMenType Cache Monitor Enable Register
type RegisterMenType uint32

func (r *RegisterMenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMenFieldMenableShift = 0
	RegisterMenFieldMenableMask  = 0x1
)

// GetMenable Cache Controller Monitor Enable
func (r *RegisterMenType) GetMenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMenFieldMenableMask) != 0
}

// SetMenable Cache Controller Monitor Enable
func (r *RegisterMenType) SetMenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMenFieldMenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMenFieldMenableMask)
	}
}

// RegisterMctrlType Cache Monitor Control Register
type RegisterMctrlType uint32

func (r *RegisterMctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterMctrlType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterMctrlType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterMctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMctrlFieldSwrstShift = 0
	RegisterMctrlFieldSwrstMask  = 0x1
)

// SetSwrst Cache Controller Software Reset
//
// SetSwrst sets the field, leaving the other action fields of the register as they are.
func (r *RegisterMctrlType) SetSwrst() {
	volatile.StoreUint32((*uint32)(r), RegisterMctrlFieldSwrstMask)
}

// RegisterMsrType Cache Monitor Status Register
type RegisterMsrType uint32

func (r *RegisterMsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMsrFieldEventcntShift = 0
	RegisterMsrFieldEventcntMask  = 0xffffffff
)

// GetEventcnt Monitor Event Counter
func (r *RegisterMsrType) GetEventcnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMsrFieldEventcntMask) >> RegisterMsrFieldEventcntShift)
}
