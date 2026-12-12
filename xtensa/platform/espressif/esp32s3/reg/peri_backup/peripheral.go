//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package peri_backup

import (
	"unsafe"
	"volatile"
)

var (
	PeriBackup = (*_periBackup)(unsafe.Pointer(uintptr(0x6002a000)))
)

type _periBackup struct {
	Config  RegisterConfigType
	Apbaddr RegisterApbaddrType
	Memaddr RegisterMemaddrType
	Regmap0 RegisterRegmap0Type
	Regmap1 RegisterRegmap1Type
	Regmap2 RegisterRegmap2Type
	Regmap3 RegisterRegmap3Type
	Intraw  RegisterIntrawType
	Intst   RegisterIntstType
	Intena  RegisterIntenaType
	Intclr  RegisterIntclrType
	_       [208]byte
	Date    RegisterDateType
}

// RegisterConfigType x
type RegisterConfigType uint32

func (r *RegisterConfigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterConfigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterConfigType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdffffff8)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterConfigType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdffffff8)&^mask)
}

func (r *RegisterConfigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterConfigFieldFlowerrShift = 0
	RegisterConfigFieldFlowerrMask  = 0x7
)

// GetFlowerr x
func (r *RegisterConfigType) GetFlowerr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldFlowerrMask) >> RegisterConfigFieldFlowerrShift)
}

const (
	RegisterConfigFieldAddrmapmodeShift = 3
	RegisterConfigFieldAddrmapmodeMask  = 0x8
)

// GetAddrmapmode x
func (r *RegisterConfigType) GetAddrmapmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldAddrmapmodeMask) != 0
}

// SetAddrmapmode x
func (r *RegisterConfigType) SetAddrmapmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdffffff0)|RegisterConfigFieldAddrmapmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdffffff0)&^RegisterConfigFieldAddrmapmodeMask)
	}
}

const (
	RegisterConfigFieldBurstlimitShift = 4
	RegisterConfigFieldBurstlimitMask  = 0x1f0
)

// GetBurstlimit x
func (r *RegisterConfigType) GetBurstlimit() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldBurstlimitMask) >> RegisterConfigFieldBurstlimitShift)
}

// SetBurstlimit x
func (r *RegisterConfigType) SetBurstlimit(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdffffe08)|(uint32(value)<<RegisterConfigFieldBurstlimitShift))
}

const (
	RegisterConfigFieldToutthresShift = 9
	RegisterConfigFieldToutthresMask  = 0x7fe00
)

// GetToutthres x
func (r *RegisterConfigType) GetToutthres() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldToutthresMask) >> RegisterConfigFieldToutthresShift)
}

// SetToutthres x
func (r *RegisterConfigType) SetToutthres(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdff801f8)|(uint32(value)<<RegisterConfigFieldToutthresShift))
}

const (
	RegisterConfigFieldSizeShift = 19
	RegisterConfigFieldSizeMask  = 0x1ff80000
)

// GetSize x
func (r *RegisterConfigType) GetSize() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldSizeMask) >> RegisterConfigFieldSizeShift)
}

// SetSize x
func (r *RegisterConfigType) SetSize(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xc007fff8)|(uint32(value)<<RegisterConfigFieldSizeShift))
}

const (
	RegisterConfigFieldStartShift = 29
	RegisterConfigFieldStartMask  = 0x20000000
)

// SetStart x
//
// SetStart sets the field, leaving the other action fields of the register as they are.
func (r *RegisterConfigType) SetStart() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xdffffff8)|RegisterConfigFieldStartMask)
}

const (
	RegisterConfigFieldTomemShift = 30
	RegisterConfigFieldTomemMask  = 0x40000000
)

// GetTomem x
func (r *RegisterConfigType) GetTomem() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldTomemMask) != 0
}

// SetTomem x
func (r *RegisterConfigType) SetTomem(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x9ffffff8)|RegisterConfigFieldTomemMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x9ffffff8)&^RegisterConfigFieldTomemMask)
	}
}

const (
	RegisterConfigFieldEnaShift = 31
	RegisterConfigFieldEnaMask  = 0x80000000
)

// GetEna x
func (r *RegisterConfigType) GetEna() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldEnaMask) != 0
}

// SetEna x
func (r *RegisterConfigType) SetEna(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x5ffffff8)|RegisterConfigFieldEnaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x5ffffff8)&^RegisterConfigFieldEnaMask)
	}
}

// RegisterApbaddrType x
type RegisterApbaddrType uint32

func (r *RegisterApbaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApbaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApbaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApbaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApbaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApbaddrFieldApbstartaddrShift = 0
	RegisterApbaddrFieldApbstartaddrMask  = 0xffffffff
)

// GetApbstartaddr x
func (r *RegisterApbaddrType) GetApbstartaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterApbaddrFieldApbstartaddrMask) >> RegisterApbaddrFieldApbstartaddrShift)
}

// SetApbstartaddr x
func (r *RegisterApbaddrType) SetApbstartaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApbaddrFieldApbstartaddrMask)|(uint32(value)<<RegisterApbaddrFieldApbstartaddrShift))
}

// RegisterMemaddrType x
type RegisterMemaddrType uint32

func (r *RegisterMemaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMemaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMemaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMemaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMemaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMemaddrFieldMemstartaddrShift = 0
	RegisterMemaddrFieldMemstartaddrMask  = 0xffffffff
)

// GetMemstartaddr x
func (r *RegisterMemaddrType) GetMemstartaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMemaddrFieldMemstartaddrMask) >> RegisterMemaddrFieldMemstartaddrShift)
}

// SetMemstartaddr x
func (r *RegisterMemaddrType) SetMemstartaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMemaddrFieldMemstartaddrMask)|(uint32(value)<<RegisterMemaddrFieldMemstartaddrShift))
}

// RegisterRegmap0Type x
type RegisterRegmap0Type uint32

func (r *RegisterRegmap0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegmap0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegmap0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegmap0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegmap0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegmap0FieldMap0Shift = 0
	RegisterRegmap0FieldMap0Mask  = 0xffffffff
)

// GetMap0 x
func (r *RegisterRegmap0Type) GetMap0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegmap0FieldMap0Mask) >> RegisterRegmap0FieldMap0Shift)
}

// SetMap0 x
func (r *RegisterRegmap0Type) SetMap0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegmap0FieldMap0Mask)|(uint32(value)<<RegisterRegmap0FieldMap0Shift))
}

// RegisterRegmap1Type x
type RegisterRegmap1Type uint32

func (r *RegisterRegmap1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegmap1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegmap1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegmap1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegmap1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegmap1FieldMap1Shift = 0
	RegisterRegmap1FieldMap1Mask  = 0xffffffff
)

// GetMap1 x
func (r *RegisterRegmap1Type) GetMap1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegmap1FieldMap1Mask) >> RegisterRegmap1FieldMap1Shift)
}

// SetMap1 x
func (r *RegisterRegmap1Type) SetMap1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegmap1FieldMap1Mask)|(uint32(value)<<RegisterRegmap1FieldMap1Shift))
}

// RegisterRegmap2Type x
type RegisterRegmap2Type uint32

func (r *RegisterRegmap2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegmap2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegmap2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegmap2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegmap2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegmap2FieldMap2Shift = 0
	RegisterRegmap2FieldMap2Mask  = 0xffffffff
)

// GetMap2 x
func (r *RegisterRegmap2Type) GetMap2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegmap2FieldMap2Mask) >> RegisterRegmap2FieldMap2Shift)
}

// SetMap2 x
func (r *RegisterRegmap2Type) SetMap2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegmap2FieldMap2Mask)|(uint32(value)<<RegisterRegmap2FieldMap2Shift))
}

// RegisterRegmap3Type x
type RegisterRegmap3Type uint32

func (r *RegisterRegmap3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegmap3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegmap3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegmap3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegmap3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegmap3FieldMap3Shift = 0
	RegisterRegmap3FieldMap3Mask  = 0xffffffff
)

// GetMap3 x
func (r *RegisterRegmap3Type) GetMap3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegmap3FieldMap3Mask) >> RegisterRegmap3FieldMap3Shift)
}

// SetMap3 x
func (r *RegisterRegmap3Type) SetMap3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegmap3FieldMap3Mask)|(uint32(value)<<RegisterRegmap3FieldMap3Shift))
}

// RegisterIntrawType x
type RegisterIntrawType uint32

func (r *RegisterIntrawType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrawType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntrawType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntrawType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntrawType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrawFieldDoneintrawShift = 0
	RegisterIntrawFieldDoneintrawMask  = 0x1
)

// GetDoneintraw x
func (r *RegisterIntrawType) GetDoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDoneintrawMask) != 0
}

// ClearDoneintraw x
//
// ClearDoneintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearDoneintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldDoneintrawMask)
}

const (
	RegisterIntrawFieldErrintrawShift = 1
	RegisterIntrawFieldErrintrawMask  = 0x2
)

// GetErrintraw x
func (r *RegisterIntrawType) GetErrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldErrintrawMask) != 0
}

// ClearErrintraw x
//
// ClearErrintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearErrintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldErrintrawMask)
}

// RegisterIntstType x
type RegisterIntstType uint32

func (r *RegisterIntstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntstFieldDoneintstShift = 0
	RegisterIntstFieldDoneintstMask  = 0x1
)

// GetDoneintst x
func (r *RegisterIntstType) GetDoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDoneintstMask) != 0
}

const (
	RegisterIntstFieldErrintstShift = 1
	RegisterIntstFieldErrintstMask  = 0x2
)

// GetErrintst x
func (r *RegisterIntstType) GetErrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldErrintstMask) != 0
}

// RegisterIntenaType x
type RegisterIntenaType uint32

func (r *RegisterIntenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntenaFieldDoneintenaShift = 0
	RegisterIntenaFieldDoneintenaMask  = 0x1
)

// GetDoneintena x
func (r *RegisterIntenaType) GetDoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDoneintenaMask) != 0
}

// SetDoneintena x
func (r *RegisterIntenaType) SetDoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDoneintenaMask)
	}
}

const (
	RegisterIntenaFieldErrintenaShift = 1
	RegisterIntenaFieldErrintenaMask  = 0x2
)

// GetErrintena x
func (r *RegisterIntenaType) GetErrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldErrintenaMask) != 0
}

// SetErrintena x
func (r *RegisterIntenaType) SetErrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldErrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldErrintenaMask)
	}
}

// RegisterIntclrType x
type RegisterIntclrType uint32

func (r *RegisterIntclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntclrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntclrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntclrFieldDoneintclrShift = 0
	RegisterIntclrFieldDoneintclrMask  = 0x1
)

// ClearDoneintclr x
//
// ClearDoneintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearDoneintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldDoneintclrMask)
}

const (
	RegisterIntclrFieldErrintclrShift = 1
	RegisterIntclrFieldErrintclrMask  = 0x2
)

// ClearErrintclr x
//
// ClearErrintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearErrintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldErrintclrMask)
}

// RegisterDateType x
type RegisterDateType uint32

func (r *RegisterDateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDateFieldDateShift = 0
	RegisterDateFieldDateMask  = 0xfffffff
)

// GetDate x
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate x
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}

const (
	RegisterDateFieldClkenShift = 31
	RegisterDateFieldClkenMask  = 0x80000000
)

// GetClken register file clk gating
func (r *RegisterDateType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldClkenMask) != 0
}

// SetClken register file clk gating
func (r *RegisterDateType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDateFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldClkenMask)
	}
}
