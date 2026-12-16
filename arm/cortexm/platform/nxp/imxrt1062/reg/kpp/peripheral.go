//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package kpp

import (
	"unsafe"
	"volatile"
)

var (
	Kpp = (*_kpp)(unsafe.Pointer(uintptr(0x401fc000)))
)

type _kpp struct {
	Kpcr RegisterKpcrType
	Kpsr RegisterKpsrType
	Kddr RegisterKddrType
	Kpdr RegisterKpdrType
}

// RegisterKpcrType Keypad Control Register
type RegisterKpcrType uint16

func (r *RegisterKpcrType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKpcrType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKpcrType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKpcrType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKpcrType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterKpcrFieldKreEnumType uint8

const (
	// RegisterKpcrFieldKreEnumKre_0 Row is not included in the keypad key press detect.
	RegisterKpcrFieldKreEnumKre_0 RegisterKpcrFieldKreEnumType = 0x0

	// RegisterKpcrFieldKreEnumKre_1 Row is included in the keypad key press detect.
	RegisterKpcrFieldKreEnumKre_1 RegisterKpcrFieldKreEnumType = 0x1

	RegisterKpcrFieldKreShift = 0
	RegisterKpcrFieldKreMask  = 0xff
)

// GetKre Keypad Row Enable
func (r *RegisterKpcrType) GetKre() RegisterKpcrFieldKreEnumType {
	return RegisterKpcrFieldKreEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterKpcrFieldKreMask) >> RegisterKpcrFieldKreShift)
}

// SetKre Keypad Row Enable
func (r *RegisterKpcrType) SetKre(value RegisterKpcrFieldKreEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterKpcrFieldKreMask)|(uint16(value)<<RegisterKpcrFieldKreShift))
}

type RegisterKpcrFieldKcoEnumType uint8

const (
	// RegisterKpcrFieldKcoEnumTotem_pole Column strobe output is totem pole drive.
	RegisterKpcrFieldKcoEnumTotem_pole RegisterKpcrFieldKcoEnumType = 0x0

	// RegisterKpcrFieldKcoEnumOpen_drain Column strobe output is open drain.
	RegisterKpcrFieldKcoEnumOpen_drain RegisterKpcrFieldKcoEnumType = 0x1

	RegisterKpcrFieldKcoShift = 8
	RegisterKpcrFieldKcoMask  = 0xff00
)

// GetKco Keypad Column Strobe Open-Drain Enable
func (r *RegisterKpcrType) GetKco() RegisterKpcrFieldKcoEnumType {
	return RegisterKpcrFieldKcoEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterKpcrFieldKcoMask) >> RegisterKpcrFieldKcoShift)
}

// SetKco Keypad Column Strobe Open-Drain Enable
func (r *RegisterKpcrType) SetKco(value RegisterKpcrFieldKcoEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterKpcrFieldKcoMask)|(uint16(value)<<RegisterKpcrFieldKcoShift))
}

// RegisterKpsrType Keypad Status Register
type RegisterKpsrType uint16

func (r *RegisterKpsrType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKpsrType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterKpsrType) StoreBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x30c)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterKpsrType) ClearBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x30c)&^mask)
}

func (r *RegisterKpsrType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterKpsrFieldKpkdEnumType bool

const (
	// RegisterKpsrFieldKpkdEnumKpkd_0 No key presses detected
	RegisterKpsrFieldKpkdEnumKpkd_0 RegisterKpsrFieldKpkdEnumType = false

	// RegisterKpsrFieldKpkdEnumKpkd_1 A key has been depressed
	RegisterKpsrFieldKpkdEnumKpkd_1 RegisterKpsrFieldKpkdEnumType = true

	RegisterKpsrFieldKpkdShift = 0
	RegisterKpsrFieldKpkdMask  = 0x1
)

// GetKpkd Keypad Key Depress
func (r *RegisterKpsrType) GetKpkd() RegisterKpsrFieldKpkdEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterKpsrFieldKpkdMask) != 0
}

// ClearKpkd Keypad Key Depress
//
// ClearKpkd clears the field, leaving the other action fields of the register as they are.
func (r *RegisterKpsrType) ClearKpkd() {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x30c)|RegisterKpsrFieldKpkdMask)
}

type RegisterKpsrFieldKpkrEnumType bool

const (
	// RegisterKpsrFieldKpkrEnumKpkr_0 No key release detected
	RegisterKpsrFieldKpkrEnumKpkr_0 RegisterKpsrFieldKpkrEnumType = false

	// RegisterKpsrFieldKpkrEnumKpkr_1 All keys have been released
	RegisterKpsrFieldKpkrEnumKpkr_1 RegisterKpsrFieldKpkrEnumType = true

	RegisterKpsrFieldKpkrShift = 1
	RegisterKpsrFieldKpkrMask  = 0x2
)

// GetKpkr Keypad Key Release
func (r *RegisterKpsrType) GetKpkr() RegisterKpsrFieldKpkrEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterKpsrFieldKpkrMask) != 0
}

// ClearKpkr Keypad Key Release
//
// ClearKpkr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterKpsrType) ClearKpkr() {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x30c)|RegisterKpsrFieldKpkrMask)
}

type RegisterKpsrFieldKdscEnumType bool

const (
	// RegisterKpsrFieldKdscEnumKdsc_0 No effect
	RegisterKpsrFieldKdscEnumKdsc_0 RegisterKpsrFieldKdscEnumType = false

	// RegisterKpsrFieldKdscEnumKdsc_1 Set bits that clear the keypad depress synchronizer chain
	RegisterKpsrFieldKdscEnumKdsc_1 RegisterKpsrFieldKdscEnumType = true

	RegisterKpsrFieldKdscShift = 2
	RegisterKpsrFieldKdscMask  = 0x4
)

// GetKdsc Key Depress Synchronizer Clear
func (r *RegisterKpsrType) GetKdsc() RegisterKpsrFieldKdscEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterKpsrFieldKdscMask) != 0
}

// SetKdsc Key Depress Synchronizer Clear
func (r *RegisterKpsrType) SetKdsc(value RegisterKpsrFieldKdscEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x308)|RegisterKpsrFieldKdscMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x308)&^RegisterKpsrFieldKdscMask)
	}
}

type RegisterKpsrFieldKrssEnumType bool

const (
	// RegisterKpsrFieldKrssEnumKrss_0 No effect
	RegisterKpsrFieldKrssEnumKrss_0 RegisterKpsrFieldKrssEnumType = false

	// RegisterKpsrFieldKrssEnumKrss_1 Set bits which sets keypad release synchronizer chain
	RegisterKpsrFieldKrssEnumKrss_1 RegisterKpsrFieldKrssEnumType = true

	RegisterKpsrFieldKrssShift = 3
	RegisterKpsrFieldKrssMask  = 0x8
)

// GetKrss Key Release Synchronizer Set
func (r *RegisterKpsrType) GetKrss() RegisterKpsrFieldKrssEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterKpsrFieldKrssMask) != 0
}

// SetKrss Key Release Synchronizer Set
func (r *RegisterKpsrType) SetKrss(value RegisterKpsrFieldKrssEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x304)|RegisterKpsrFieldKrssMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x304)&^RegisterKpsrFieldKrssMask)
	}
}

type RegisterKpsrFieldKdieEnumType bool

const (
	// RegisterKpsrFieldKdieEnumKdie_0 No interrupt request is generated when KPKD is set.
	RegisterKpsrFieldKdieEnumKdie_0 RegisterKpsrFieldKdieEnumType = false

	// RegisterKpsrFieldKdieEnumKdie_1 An interrupt request is generated when KPKD is set.
	RegisterKpsrFieldKdieEnumKdie_1 RegisterKpsrFieldKdieEnumType = true

	RegisterKpsrFieldKdieShift = 8
	RegisterKpsrFieldKdieMask  = 0x100
)

// GetKdie Keypad Key Depress Interrupt Enable
func (r *RegisterKpsrType) GetKdie() RegisterKpsrFieldKdieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterKpsrFieldKdieMask) != 0
}

// SetKdie Keypad Key Depress Interrupt Enable
func (r *RegisterKpsrType) SetKdie(value RegisterKpsrFieldKdieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x20c)|RegisterKpsrFieldKdieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x20c)&^RegisterKpsrFieldKdieMask)
	}
}

type RegisterKpsrFieldKrieEnumType bool

const (
	// RegisterKpsrFieldKrieEnumKrie_0 No interrupt request is generated when KPKR is set.
	RegisterKpsrFieldKrieEnumKrie_0 RegisterKpsrFieldKrieEnumType = false

	// RegisterKpsrFieldKrieEnumKrie_1 An interrupt request is generated when KPKR is set.
	RegisterKpsrFieldKrieEnumKrie_1 RegisterKpsrFieldKrieEnumType = true

	RegisterKpsrFieldKrieShift = 9
	RegisterKpsrFieldKrieMask  = 0x200
)

// GetKrie Keypad Release Interrupt Enable
func (r *RegisterKpsrType) GetKrie() RegisterKpsrFieldKrieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterKpsrFieldKrieMask) != 0
}

// SetKrie Keypad Release Interrupt Enable
func (r *RegisterKpsrType) SetKrie(value RegisterKpsrFieldKrieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x10c)|RegisterKpsrFieldKrieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&0x10c)&^RegisterKpsrFieldKrieMask)
	}
}

// RegisterKddrType Keypad Data Direction Register
type RegisterKddrType uint16

func (r *RegisterKddrType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKddrType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKddrType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKddrType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKddrType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterKddrFieldKrddEnumType uint8

const (
	// RegisterKddrFieldKrddEnumInput ROWn pin configured as an input.
	RegisterKddrFieldKrddEnumInput RegisterKddrFieldKrddEnumType = 0x0

	// RegisterKddrFieldKrddEnumOutput ROWn pin configured as an output.
	RegisterKddrFieldKrddEnumOutput RegisterKddrFieldKrddEnumType = 0x1

	RegisterKddrFieldKrddShift = 0
	RegisterKddrFieldKrddMask  = 0xff
)

// GetKrdd Keypad Row Data Direction
func (r *RegisterKddrType) GetKrdd() RegisterKddrFieldKrddEnumType {
	return RegisterKddrFieldKrddEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterKddrFieldKrddMask) >> RegisterKddrFieldKrddShift)
}

// SetKrdd Keypad Row Data Direction
func (r *RegisterKddrType) SetKrdd(value RegisterKddrFieldKrddEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterKddrFieldKrddMask)|(uint16(value)<<RegisterKddrFieldKrddShift))
}

type RegisterKddrFieldKcddEnumType uint8

const (
	// RegisterKddrFieldKcddEnumInput COLn pin is configured as an input.
	RegisterKddrFieldKcddEnumInput RegisterKddrFieldKcddEnumType = 0x0

	// RegisterKddrFieldKcddEnumOutput COLn pin is configured as an output.
	RegisterKddrFieldKcddEnumOutput RegisterKddrFieldKcddEnumType = 0x1

	RegisterKddrFieldKcddShift = 8
	RegisterKddrFieldKcddMask  = 0xff00
)

// GetKcdd Keypad Column Data Direction Register
func (r *RegisterKddrType) GetKcdd() RegisterKddrFieldKcddEnumType {
	return RegisterKddrFieldKcddEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterKddrFieldKcddMask) >> RegisterKddrFieldKcddShift)
}

// SetKcdd Keypad Column Data Direction Register
func (r *RegisterKddrType) SetKcdd(value RegisterKddrFieldKcddEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterKddrFieldKcddMask)|(uint16(value)<<RegisterKddrFieldKcddShift))
}

// RegisterKpdrType Keypad Data Register
type RegisterKpdrType uint16

func (r *RegisterKpdrType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKpdrType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKpdrType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKpdrType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKpdrType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKpdrFieldKrdShift = 0
	RegisterKpdrFieldKrdMask  = 0xff
)

// GetKrd Keypad Row Data
func (r *RegisterKpdrType) GetKrd() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterKpdrFieldKrdMask) >> RegisterKpdrFieldKrdShift)
}

// SetKrd Keypad Row Data
func (r *RegisterKpdrType) SetKrd(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterKpdrFieldKrdMask)|(uint16(value)<<RegisterKpdrFieldKrdShift))
}

const (
	RegisterKpdrFieldKcdShift = 8
	RegisterKpdrFieldKcdMask  = 0xff00
)

// GetKcd Keypad Column Data
func (r *RegisterKpdrType) GetKcd() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterKpdrFieldKcdMask) >> RegisterKpdrFieldKcdShift)
}

// SetKcd Keypad Column Data
func (r *RegisterKpdrType) SetKcd(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterKpdrFieldKcdMask)|(uint16(value)<<RegisterKpdrFieldKcdShift))
}
