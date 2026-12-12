//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (atsame54p20a || atsamd51g18a || atsamd51g19a || atsamd51j18a || atsamd51j19a || atsamd51j20a || atsamd51n19a || atsamd51n20a || atsamd51p19a || atsamd51p20a || atsame51g18a || atsame51g19a || atsame51j18a || atsame51j19a || atsame51j20a || atsame51n19a || atsame51n20a || atsame53j18a || atsame53j19a || atsame53j20a || atsame53n19a || atsame53n20a || atsame54n19a || atsame54n20a || atsame54p19a)

package pm

import (
	"unsafe"
	"volatile"
)

var (
	Pm = (*_pm)(unsafe.Pointer(uintptr(0x40000400)))
)

type _pm struct {
	Ctrla    RegisterCtrlaType
	Sleepcfg RegisterSleepcfgType
	_        [2]byte
	Intenclr RegisterIntenclrType
	Intenset RegisterIntensetType
	Intflag  RegisterIntflagType
	_        [1]byte
	Stdbycfg RegisterStdbycfgType
	Hibcfg   RegisterHibcfgType
	Bkupcfg  RegisterBkupcfgType
	_        [7]byte
	Pwsakdly RegisterPwsakdlyType
}

// RegisterCtrlaType Control A
type RegisterCtrlaType uint8

func (r *RegisterCtrlaType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterCtrlaType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterCtrlaType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterCtrlaType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterCtrlaType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterCtrlaFieldIoretShift = 2
	RegisterCtrlaFieldIoretMask  = 0x4
)

// GetIoret I/O Retention
func (r *RegisterCtrlaType) GetIoret() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterCtrlaFieldIoretMask) != 0
}

// SetIoret I/O Retention
func (r *RegisterCtrlaType) SetIoret(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterCtrlaFieldIoretMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterCtrlaFieldIoretMask)
	}
}

// RegisterSleepcfgType Sleep Configuration
type RegisterSleepcfgType uint8

func (r *RegisterSleepcfgType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterSleepcfgType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterSleepcfgType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterSleepcfgType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterSleepcfgType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterSleepcfgFieldSleepmodeEnumType uint8

const (
	// RegisterSleepcfgFieldSleepmodeEnumIdle CPU, AHBx, and APBx clocks are OFF
	RegisterSleepcfgFieldSleepmodeEnumIdle RegisterSleepcfgFieldSleepmodeEnumType = 0x2

	// RegisterSleepcfgFieldSleepmodeEnumStandby All Clocks are OFF
	RegisterSleepcfgFieldSleepmodeEnumStandby RegisterSleepcfgFieldSleepmodeEnumType = 0x4

	// RegisterSleepcfgFieldSleepmodeEnumHibernate Backup domain is ON as well as some PDRAMs
	RegisterSleepcfgFieldSleepmodeEnumHibernate RegisterSleepcfgFieldSleepmodeEnumType = 0x5

	// RegisterSleepcfgFieldSleepmodeEnumBackup Only Backup domain is powered ON
	RegisterSleepcfgFieldSleepmodeEnumBackup RegisterSleepcfgFieldSleepmodeEnumType = 0x6

	// RegisterSleepcfgFieldSleepmodeEnumOff All power domains are powered OFF
	RegisterSleepcfgFieldSleepmodeEnumOff RegisterSleepcfgFieldSleepmodeEnumType = 0x7

	RegisterSleepcfgFieldSleepmodeShift = 0
	RegisterSleepcfgFieldSleepmodeMask  = 0x7
)

// GetSleepmode Sleep Mode
func (r *RegisterSleepcfgType) GetSleepmode() RegisterSleepcfgFieldSleepmodeEnumType {
	return RegisterSleepcfgFieldSleepmodeEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterSleepcfgFieldSleepmodeMask) >> RegisterSleepcfgFieldSleepmodeShift)
}

// SetSleepmode Sleep Mode
func (r *RegisterSleepcfgType) SetSleepmode(value RegisterSleepcfgFieldSleepmodeEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterSleepcfgFieldSleepmodeMask)|(uint8(value)<<RegisterSleepcfgFieldSleepmodeShift))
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
	RegisterIntenclrFieldSleeprdyShift = 0
	RegisterIntenclrFieldSleeprdyMask  = 0x1
)

// GetSleeprdy Sleep Mode Entry Ready Enable
func (r *RegisterIntenclrType) GetSleeprdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntenclrFieldSleeprdyMask) != 0
}

// ClearSleeprdy Sleep Mode Entry Ready Enable
//
// ClearSleeprdy clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntenclrType) ClearSleeprdy() {
	volatile.StoreUint8((*uint8)(r), RegisterIntenclrFieldSleeprdyMask)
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
	RegisterIntensetFieldSleeprdyShift = 0
	RegisterIntensetFieldSleeprdyMask  = 0x1
)

// GetSleeprdy Sleep Mode Entry Ready Enable
func (r *RegisterIntensetType) GetSleeprdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntensetFieldSleeprdyMask) != 0
}

// SetSleeprdy Sleep Mode Entry Ready Enable
//
// SetSleeprdy sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIntensetType) SetSleeprdy() {
	volatile.StoreUint8((*uint8)(r), RegisterIntensetFieldSleeprdyMask)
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
	RegisterIntflagFieldSleeprdyShift = 0
	RegisterIntflagFieldSleeprdyMask  = 0x1
)

// GetSleeprdy Sleep Mode Entry Ready
func (r *RegisterIntflagType) GetSleeprdy() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterIntflagFieldSleeprdyMask) != 0
}

// ClearSleeprdy Sleep Mode Entry Ready
//
// ClearSleeprdy clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntflagType) ClearSleeprdy() {
	volatile.StoreUint8((*uint8)(r), RegisterIntflagFieldSleeprdyMask)
}

// RegisterStdbycfgType Standby Configuration
type RegisterStdbycfgType uint8

func (r *RegisterStdbycfgType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterStdbycfgType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterStdbycfgType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterStdbycfgType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterStdbycfgType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterStdbycfgFieldRamcfgEnumType uint8

const (
	// RegisterStdbycfgFieldRamcfgEnumRet All the system RAM is retained
	RegisterStdbycfgFieldRamcfgEnumRet RegisterStdbycfgFieldRamcfgEnumType = 0x0

	// RegisterStdbycfgFieldRamcfgEnumPartial Only the first 32Kbytes of the system RAM is retained
	RegisterStdbycfgFieldRamcfgEnumPartial RegisterStdbycfgFieldRamcfgEnumType = 0x1

	// RegisterStdbycfgFieldRamcfgEnumOff All the system RAM is turned OFF
	RegisterStdbycfgFieldRamcfgEnumOff RegisterStdbycfgFieldRamcfgEnumType = 0x2

	RegisterStdbycfgFieldRamcfgShift = 0
	RegisterStdbycfgFieldRamcfgMask  = 0x3
)

// GetRamcfg Ram Configuration
func (r *RegisterStdbycfgType) GetRamcfg() RegisterStdbycfgFieldRamcfgEnumType {
	return RegisterStdbycfgFieldRamcfgEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterStdbycfgFieldRamcfgMask) >> RegisterStdbycfgFieldRamcfgShift)
}

// SetRamcfg Ram Configuration
func (r *RegisterStdbycfgType) SetRamcfg(value RegisterStdbycfgFieldRamcfgEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterStdbycfgFieldRamcfgMask)|(uint8(value)<<RegisterStdbycfgFieldRamcfgShift))
}

type RegisterStdbycfgFieldFastwkupEnumType uint8

const (
	// RegisterStdbycfgFieldFastwkupEnumNo Fast Wakeup is disabled
	RegisterStdbycfgFieldFastwkupEnumNo RegisterStdbycfgFieldFastwkupEnumType = 0x0

	// RegisterStdbycfgFieldFastwkupEnumNvm Fast Wakeup is enabled on NVM
	RegisterStdbycfgFieldFastwkupEnumNvm RegisterStdbycfgFieldFastwkupEnumType = 0x1

	// RegisterStdbycfgFieldFastwkupEnumMainvreg Fast Wakeup is enabled on the main voltage regulator (MAINVREG)
	RegisterStdbycfgFieldFastwkupEnumMainvreg RegisterStdbycfgFieldFastwkupEnumType = 0x2

	// RegisterStdbycfgFieldFastwkupEnumBoth Fast Wakeup is enabled on both NVM and MAINVREG
	RegisterStdbycfgFieldFastwkupEnumBoth RegisterStdbycfgFieldFastwkupEnumType = 0x3

	RegisterStdbycfgFieldFastwkupShift = 4
	RegisterStdbycfgFieldFastwkupMask  = 0x30
)

// GetFastwkup Fast Wakeup
func (r *RegisterStdbycfgType) GetFastwkup() RegisterStdbycfgFieldFastwkupEnumType {
	return RegisterStdbycfgFieldFastwkupEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterStdbycfgFieldFastwkupMask) >> RegisterStdbycfgFieldFastwkupShift)
}

// SetFastwkup Fast Wakeup
func (r *RegisterStdbycfgType) SetFastwkup(value RegisterStdbycfgFieldFastwkupEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterStdbycfgFieldFastwkupMask)|(uint8(value)<<RegisterStdbycfgFieldFastwkupShift))
}

// RegisterHibcfgType Hibernate Configuration
type RegisterHibcfgType uint8

func (r *RegisterHibcfgType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterHibcfgType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterHibcfgType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterHibcfgType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterHibcfgType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterHibcfgFieldRamcfgEnumType uint8

const (
	// RegisterHibcfgFieldRamcfgEnumRet All the system RAM is retained
	RegisterHibcfgFieldRamcfgEnumRet RegisterHibcfgFieldRamcfgEnumType = 0x0

	// RegisterHibcfgFieldRamcfgEnumPartial Only the first 32Kbytes of the system RAM is retained
	RegisterHibcfgFieldRamcfgEnumPartial RegisterHibcfgFieldRamcfgEnumType = 0x1

	// RegisterHibcfgFieldRamcfgEnumOff All the system RAM is turned OFF
	RegisterHibcfgFieldRamcfgEnumOff RegisterHibcfgFieldRamcfgEnumType = 0x2

	RegisterHibcfgFieldRamcfgShift = 0
	RegisterHibcfgFieldRamcfgMask  = 0x3
)

// GetRamcfg Ram Configuration
func (r *RegisterHibcfgType) GetRamcfg() RegisterHibcfgFieldRamcfgEnumType {
	return RegisterHibcfgFieldRamcfgEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterHibcfgFieldRamcfgMask) >> RegisterHibcfgFieldRamcfgShift)
}

// SetRamcfg Ram Configuration
func (r *RegisterHibcfgType) SetRamcfg(value RegisterHibcfgFieldRamcfgEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterHibcfgFieldRamcfgMask)|(uint8(value)<<RegisterHibcfgFieldRamcfgShift))
}

type RegisterHibcfgFieldBramcfgEnumType uint8

const (
	// RegisterHibcfgFieldBramcfgEnumRet All the backup RAM is retained
	RegisterHibcfgFieldBramcfgEnumRet RegisterHibcfgFieldBramcfgEnumType = 0x0

	// RegisterHibcfgFieldBramcfgEnumPartial Only the first 4Kbytes of the backup RAM is retained
	RegisterHibcfgFieldBramcfgEnumPartial RegisterHibcfgFieldBramcfgEnumType = 0x1

	// RegisterHibcfgFieldBramcfgEnumOff All the backup RAM is turned OFF
	RegisterHibcfgFieldBramcfgEnumOff RegisterHibcfgFieldBramcfgEnumType = 0x2

	RegisterHibcfgFieldBramcfgShift = 2
	RegisterHibcfgFieldBramcfgMask  = 0xc
)

// GetBramcfg Backup Ram Configuration
func (r *RegisterHibcfgType) GetBramcfg() RegisterHibcfgFieldBramcfgEnumType {
	return RegisterHibcfgFieldBramcfgEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterHibcfgFieldBramcfgMask) >> RegisterHibcfgFieldBramcfgShift)
}

// SetBramcfg Backup Ram Configuration
func (r *RegisterHibcfgType) SetBramcfg(value RegisterHibcfgFieldBramcfgEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterHibcfgFieldBramcfgMask)|(uint8(value)<<RegisterHibcfgFieldBramcfgShift))
}

// RegisterBkupcfgType Backup Configuration
type RegisterBkupcfgType uint8

func (r *RegisterBkupcfgType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterBkupcfgType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterBkupcfgType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterBkupcfgType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterBkupcfgType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

type RegisterBkupcfgFieldBramcfgEnumType uint8

const (
	// RegisterBkupcfgFieldBramcfgEnumRet All the backup RAM is retained
	RegisterBkupcfgFieldBramcfgEnumRet RegisterBkupcfgFieldBramcfgEnumType = 0x0

	// RegisterBkupcfgFieldBramcfgEnumPartial Only the first 4Kbytes of the backup RAM is retained
	RegisterBkupcfgFieldBramcfgEnumPartial RegisterBkupcfgFieldBramcfgEnumType = 0x1

	// RegisterBkupcfgFieldBramcfgEnumOff All the backup RAM is turned OFF
	RegisterBkupcfgFieldBramcfgEnumOff RegisterBkupcfgFieldBramcfgEnumType = 0x2

	RegisterBkupcfgFieldBramcfgShift = 0
	RegisterBkupcfgFieldBramcfgMask  = 0x3
)

// GetBramcfg Ram Configuration
func (r *RegisterBkupcfgType) GetBramcfg() RegisterBkupcfgFieldBramcfgEnumType {
	return RegisterBkupcfgFieldBramcfgEnumType((volatile.LoadUint8((*uint8)(r)) & RegisterBkupcfgFieldBramcfgMask) >> RegisterBkupcfgFieldBramcfgShift)
}

// SetBramcfg Ram Configuration
func (r *RegisterBkupcfgType) SetBramcfg(value RegisterBkupcfgFieldBramcfgEnumType) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterBkupcfgFieldBramcfgMask)|(uint8(value)<<RegisterBkupcfgFieldBramcfgShift))
}

// RegisterPwsakdlyType Power Switch Acknowledge Delay
type RegisterPwsakdlyType uint8

func (r *RegisterPwsakdlyType) Load() uint8 {
	return volatile.LoadUint8((*uint8)(r))
}

func (r *RegisterPwsakdlyType) Store(value uint8) {
	volatile.StoreUint8((*uint8)(r), value)
}

func (r *RegisterPwsakdlyType) StoreBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value|mask)
}

func (r *RegisterPwsakdlyType) ClearBits(mask uint8) {
	value := volatile.LoadUint8((*uint8)(r))
	volatile.StoreUint8((*uint8)(r), value&^mask)
}

func (r *RegisterPwsakdlyType) HasBits(mask uint8) bool {
	value := volatile.LoadUint8((*uint8)(r))
	return value&mask != 0
}

const (
	RegisterPwsakdlyFieldDlyvalShift = 0
	RegisterPwsakdlyFieldDlyvalMask  = 0x7f
)

// GetDlyval Delay Value
func (r *RegisterPwsakdlyType) GetDlyval() uint8 {
	return uint8((volatile.LoadUint8((*uint8)(r)) & RegisterPwsakdlyFieldDlyvalMask) >> RegisterPwsakdlyFieldDlyvalShift)
}

// SetDlyval Delay Value
func (r *RegisterPwsakdlyType) SetDlyval(value uint8) {
	volatile.StoreUint8((*uint8)(r), (volatile.LoadUint8((*uint8)(r))&^RegisterPwsakdlyFieldDlyvalMask)|(uint8(value)<<RegisterPwsakdlyFieldDlyvalShift))
}

const (
	RegisterPwsakdlyFieldIgnackShift = 7
	RegisterPwsakdlyFieldIgnackMask  = 0x80
)

// GetIgnack Ignore Acknowledge
func (r *RegisterPwsakdlyType) GetIgnack() bool {
	return (volatile.LoadUint8((*uint8)(r)) & RegisterPwsakdlyFieldIgnackMask) != 0
}

// SetIgnack Ignore Acknowledge
func (r *RegisterPwsakdlyType) SetIgnack(value bool) {
	if value {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))|RegisterPwsakdlyFieldIgnackMask)
	} else {
		volatile.StoreUint8((*uint8)(r), volatile.LoadUint8((*uint8)(r))&^RegisterPwsakdlyFieldIgnackMask)
	}
}
