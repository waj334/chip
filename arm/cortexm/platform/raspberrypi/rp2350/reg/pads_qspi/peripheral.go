//go:build arm && cortexm && cortexm33 && armv8m_main && thumb && rp2350

package pads_qspi

import (
	"unsafe"
	"volatile"
)

var (
	PadsQspi = (*_padsQspi)(unsafe.Pointer(uintptr(0x40040000)))
)

type _padsQspi struct {
	Voltageselect RegisterVoltageselectType
	Gpioqspisclk  RegisterGpioqspisclkType
	Gpioqspisd0   RegisterGpioqspisd0Type
	Gpioqspisd1   RegisterGpioqspisd1Type
	Gpioqspisd2   RegisterGpioqspisd2Type
	Gpioqspisd3   RegisterGpioqspisd3Type
	Gpioqspiss    RegisterGpioqspissType
}

// RegisterVoltageselectType Voltage select. Per bank control
type RegisterVoltageselectType uint32

func (r *RegisterVoltageselectType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterVoltageselectType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterVoltageselectType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterVoltageselectType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterVoltageselectType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterVoltageselectFieldVoltage_selectEnumType bool

const (
	// RegisterVoltageselectFieldVoltageselectEnum3v3 Set voltage to 3.3V (DVDD >= 2V5)
	RegisterVoltageselectFieldVoltageselectEnum3v3 RegisterVoltageselectFieldVoltage_selectEnumType = false

	// RegisterVoltageselectFieldVoltageselectEnum1v8 Set voltage to 1.8V (DVDD <= 1V8)
	RegisterVoltageselectFieldVoltageselectEnum1v8 RegisterVoltageselectFieldVoltage_selectEnumType = true

	RegisterVoltageselectFieldVoltageselectShift = 0
	RegisterVoltageselectFieldVoltageselectMask  = 0x1
)

func (r *RegisterVoltageselectType) GetVoltageselect() RegisterVoltageselectFieldVoltage_selectEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVoltageselectFieldVoltageselectMask) != 0
}

func (r *RegisterVoltageselectType) SetVoltageselect(value RegisterVoltageselectFieldVoltage_selectEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVoltageselectFieldVoltageselectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVoltageselectFieldVoltageselectMask)
	}
}

type RegisterGpioqspisclkType uint32

func (r *RegisterGpioqspisclkType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpioqspisclkType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpioqspisclkType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpioqspisclkType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpioqspisclkType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpioqspisclkFieldSlewfastShift = 0
	RegisterGpioqspisclkFieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpioqspisclkType) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisclkFieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpioqspisclkType) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisclkFieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisclkFieldSlewfastMask)
	}
}

const (
	RegisterGpioqspisclkFieldSchmittShift = 1
	RegisterGpioqspisclkFieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpioqspisclkType) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisclkFieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpioqspisclkType) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisclkFieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisclkFieldSchmittMask)
	}
}

const (
	RegisterGpioqspisclkFieldPdeShift = 2
	RegisterGpioqspisclkFieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpioqspisclkType) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisclkFieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpioqspisclkType) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisclkFieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisclkFieldPdeMask)
	}
}

const (
	RegisterGpioqspisclkFieldPueShift = 3
	RegisterGpioqspisclkFieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpioqspisclkType) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisclkFieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpioqspisclkType) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisclkFieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisclkFieldPueMask)
	}
}

type RegisterGpioqspisclkFieldDriveEnumType uint8

const (
	RegisterGpioqspisclkFieldDriveEnum2ma  RegisterGpioqspisclkFieldDriveEnumType = 0x0
	RegisterGpioqspisclkFieldDriveEnum4ma  RegisterGpioqspisclkFieldDriveEnumType = 0x1
	RegisterGpioqspisclkFieldDriveEnum8ma  RegisterGpioqspisclkFieldDriveEnumType = 0x2
	RegisterGpioqspisclkFieldDriveEnum12ma RegisterGpioqspisclkFieldDriveEnumType = 0x3

	RegisterGpioqspisclkFieldDriveShift = 4
	RegisterGpioqspisclkFieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpioqspisclkType) GetDrive() RegisterGpioqspisclkFieldDriveEnumType {
	return RegisterGpioqspisclkFieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisclkFieldDriveMask) >> RegisterGpioqspisclkFieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpioqspisclkType) SetDrive(value RegisterGpioqspisclkFieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisclkFieldDriveMask)|(uint32(value)<<RegisterGpioqspisclkFieldDriveShift))
}

const (
	RegisterGpioqspisclkFieldIeShift = 6
	RegisterGpioqspisclkFieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpioqspisclkType) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisclkFieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpioqspisclkType) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisclkFieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisclkFieldIeMask)
	}
}

const (
	RegisterGpioqspisclkFieldOdShift = 7
	RegisterGpioqspisclkFieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpioqspisclkType) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisclkFieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpioqspisclkType) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisclkFieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisclkFieldOdMask)
	}
}

const (
	RegisterGpioqspisclkFieldIsoShift = 8
	RegisterGpioqspisclkFieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpioqspisclkType) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisclkFieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpioqspisclkType) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisclkFieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisclkFieldIsoMask)
	}
}

type RegisterGpioqspisd0Type uint32

func (r *RegisterGpioqspisd0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpioqspisd0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpioqspisd0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpioqspisd0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpioqspisd0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpioqspisd0FieldSlewfastShift = 0
	RegisterGpioqspisd0FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpioqspisd0Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd0FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpioqspisd0Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisd0FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd0FieldSlewfastMask)
	}
}

const (
	RegisterGpioqspisd0FieldSchmittShift = 1
	RegisterGpioqspisd0FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpioqspisd0Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd0FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpioqspisd0Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisd0FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd0FieldSchmittMask)
	}
}

const (
	RegisterGpioqspisd0FieldPdeShift = 2
	RegisterGpioqspisd0FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpioqspisd0Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd0FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpioqspisd0Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisd0FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd0FieldPdeMask)
	}
}

const (
	RegisterGpioqspisd0FieldPueShift = 3
	RegisterGpioqspisd0FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpioqspisd0Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd0FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpioqspisd0Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisd0FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd0FieldPueMask)
	}
}

type RegisterGpioqspisd0FieldDriveEnumType uint8

const (
	RegisterGpioqspisd0FieldDriveEnum2ma  RegisterGpioqspisd0FieldDriveEnumType = 0x0
	RegisterGpioqspisd0FieldDriveEnum4ma  RegisterGpioqspisd0FieldDriveEnumType = 0x1
	RegisterGpioqspisd0FieldDriveEnum8ma  RegisterGpioqspisd0FieldDriveEnumType = 0x2
	RegisterGpioqspisd0FieldDriveEnum12ma RegisterGpioqspisd0FieldDriveEnumType = 0x3

	RegisterGpioqspisd0FieldDriveShift = 4
	RegisterGpioqspisd0FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpioqspisd0Type) GetDrive() RegisterGpioqspisd0FieldDriveEnumType {
	return RegisterGpioqspisd0FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd0FieldDriveMask) >> RegisterGpioqspisd0FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpioqspisd0Type) SetDrive(value RegisterGpioqspisd0FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd0FieldDriveMask)|(uint32(value)<<RegisterGpioqspisd0FieldDriveShift))
}

const (
	RegisterGpioqspisd0FieldIeShift = 6
	RegisterGpioqspisd0FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpioqspisd0Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd0FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpioqspisd0Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisd0FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd0FieldIeMask)
	}
}

const (
	RegisterGpioqspisd0FieldOdShift = 7
	RegisterGpioqspisd0FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpioqspisd0Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd0FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpioqspisd0Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisd0FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd0FieldOdMask)
	}
}

const (
	RegisterGpioqspisd0FieldIsoShift = 8
	RegisterGpioqspisd0FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpioqspisd0Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd0FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpioqspisd0Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisd0FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd0FieldIsoMask)
	}
}

type RegisterGpioqspisd1Type uint32

func (r *RegisterGpioqspisd1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpioqspisd1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpioqspisd1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpioqspisd1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpioqspisd1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpioqspisd1FieldSlewfastShift = 0
	RegisterGpioqspisd1FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpioqspisd1Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd1FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpioqspisd1Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisd1FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd1FieldSlewfastMask)
	}
}

const (
	RegisterGpioqspisd1FieldSchmittShift = 1
	RegisterGpioqspisd1FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpioqspisd1Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd1FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpioqspisd1Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisd1FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd1FieldSchmittMask)
	}
}

const (
	RegisterGpioqspisd1FieldPdeShift = 2
	RegisterGpioqspisd1FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpioqspisd1Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd1FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpioqspisd1Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisd1FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd1FieldPdeMask)
	}
}

const (
	RegisterGpioqspisd1FieldPueShift = 3
	RegisterGpioqspisd1FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpioqspisd1Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd1FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpioqspisd1Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisd1FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd1FieldPueMask)
	}
}

type RegisterGpioqspisd1FieldDriveEnumType uint8

const (
	RegisterGpioqspisd1FieldDriveEnum2ma  RegisterGpioqspisd1FieldDriveEnumType = 0x0
	RegisterGpioqspisd1FieldDriveEnum4ma  RegisterGpioqspisd1FieldDriveEnumType = 0x1
	RegisterGpioqspisd1FieldDriveEnum8ma  RegisterGpioqspisd1FieldDriveEnumType = 0x2
	RegisterGpioqspisd1FieldDriveEnum12ma RegisterGpioqspisd1FieldDriveEnumType = 0x3

	RegisterGpioqspisd1FieldDriveShift = 4
	RegisterGpioqspisd1FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpioqspisd1Type) GetDrive() RegisterGpioqspisd1FieldDriveEnumType {
	return RegisterGpioqspisd1FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd1FieldDriveMask) >> RegisterGpioqspisd1FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpioqspisd1Type) SetDrive(value RegisterGpioqspisd1FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd1FieldDriveMask)|(uint32(value)<<RegisterGpioqspisd1FieldDriveShift))
}

const (
	RegisterGpioqspisd1FieldIeShift = 6
	RegisterGpioqspisd1FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpioqspisd1Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd1FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpioqspisd1Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisd1FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd1FieldIeMask)
	}
}

const (
	RegisterGpioqspisd1FieldOdShift = 7
	RegisterGpioqspisd1FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpioqspisd1Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd1FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpioqspisd1Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisd1FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd1FieldOdMask)
	}
}

const (
	RegisterGpioqspisd1FieldIsoShift = 8
	RegisterGpioqspisd1FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpioqspisd1Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd1FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpioqspisd1Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisd1FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd1FieldIsoMask)
	}
}

type RegisterGpioqspisd2Type uint32

func (r *RegisterGpioqspisd2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpioqspisd2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpioqspisd2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpioqspisd2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpioqspisd2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpioqspisd2FieldSlewfastShift = 0
	RegisterGpioqspisd2FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpioqspisd2Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd2FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpioqspisd2Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisd2FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd2FieldSlewfastMask)
	}
}

const (
	RegisterGpioqspisd2FieldSchmittShift = 1
	RegisterGpioqspisd2FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpioqspisd2Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd2FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpioqspisd2Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisd2FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd2FieldSchmittMask)
	}
}

const (
	RegisterGpioqspisd2FieldPdeShift = 2
	RegisterGpioqspisd2FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpioqspisd2Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd2FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpioqspisd2Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisd2FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd2FieldPdeMask)
	}
}

const (
	RegisterGpioqspisd2FieldPueShift = 3
	RegisterGpioqspisd2FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpioqspisd2Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd2FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpioqspisd2Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisd2FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd2FieldPueMask)
	}
}

type RegisterGpioqspisd2FieldDriveEnumType uint8

const (
	RegisterGpioqspisd2FieldDriveEnum2ma  RegisterGpioqspisd2FieldDriveEnumType = 0x0
	RegisterGpioqspisd2FieldDriveEnum4ma  RegisterGpioqspisd2FieldDriveEnumType = 0x1
	RegisterGpioqspisd2FieldDriveEnum8ma  RegisterGpioqspisd2FieldDriveEnumType = 0x2
	RegisterGpioqspisd2FieldDriveEnum12ma RegisterGpioqspisd2FieldDriveEnumType = 0x3

	RegisterGpioqspisd2FieldDriveShift = 4
	RegisterGpioqspisd2FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpioqspisd2Type) GetDrive() RegisterGpioqspisd2FieldDriveEnumType {
	return RegisterGpioqspisd2FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd2FieldDriveMask) >> RegisterGpioqspisd2FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpioqspisd2Type) SetDrive(value RegisterGpioqspisd2FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd2FieldDriveMask)|(uint32(value)<<RegisterGpioqspisd2FieldDriveShift))
}

const (
	RegisterGpioqspisd2FieldIeShift = 6
	RegisterGpioqspisd2FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpioqspisd2Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd2FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpioqspisd2Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisd2FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd2FieldIeMask)
	}
}

const (
	RegisterGpioqspisd2FieldOdShift = 7
	RegisterGpioqspisd2FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpioqspisd2Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd2FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpioqspisd2Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisd2FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd2FieldOdMask)
	}
}

const (
	RegisterGpioqspisd2FieldIsoShift = 8
	RegisterGpioqspisd2FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpioqspisd2Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd2FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpioqspisd2Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisd2FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd2FieldIsoMask)
	}
}

type RegisterGpioqspisd3Type uint32

func (r *RegisterGpioqspisd3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpioqspisd3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpioqspisd3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpioqspisd3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpioqspisd3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpioqspisd3FieldSlewfastShift = 0
	RegisterGpioqspisd3FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpioqspisd3Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd3FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpioqspisd3Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisd3FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd3FieldSlewfastMask)
	}
}

const (
	RegisterGpioqspisd3FieldSchmittShift = 1
	RegisterGpioqspisd3FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpioqspisd3Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd3FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpioqspisd3Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisd3FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd3FieldSchmittMask)
	}
}

const (
	RegisterGpioqspisd3FieldPdeShift = 2
	RegisterGpioqspisd3FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpioqspisd3Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd3FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpioqspisd3Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisd3FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd3FieldPdeMask)
	}
}

const (
	RegisterGpioqspisd3FieldPueShift = 3
	RegisterGpioqspisd3FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpioqspisd3Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd3FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpioqspisd3Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisd3FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd3FieldPueMask)
	}
}

type RegisterGpioqspisd3FieldDriveEnumType uint8

const (
	RegisterGpioqspisd3FieldDriveEnum2ma  RegisterGpioqspisd3FieldDriveEnumType = 0x0
	RegisterGpioqspisd3FieldDriveEnum4ma  RegisterGpioqspisd3FieldDriveEnumType = 0x1
	RegisterGpioqspisd3FieldDriveEnum8ma  RegisterGpioqspisd3FieldDriveEnumType = 0x2
	RegisterGpioqspisd3FieldDriveEnum12ma RegisterGpioqspisd3FieldDriveEnumType = 0x3

	RegisterGpioqspisd3FieldDriveShift = 4
	RegisterGpioqspisd3FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpioqspisd3Type) GetDrive() RegisterGpioqspisd3FieldDriveEnumType {
	return RegisterGpioqspisd3FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd3FieldDriveMask) >> RegisterGpioqspisd3FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpioqspisd3Type) SetDrive(value RegisterGpioqspisd3FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd3FieldDriveMask)|(uint32(value)<<RegisterGpioqspisd3FieldDriveShift))
}

const (
	RegisterGpioqspisd3FieldIeShift = 6
	RegisterGpioqspisd3FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpioqspisd3Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd3FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpioqspisd3Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisd3FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd3FieldIeMask)
	}
}

const (
	RegisterGpioqspisd3FieldOdShift = 7
	RegisterGpioqspisd3FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpioqspisd3Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd3FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpioqspisd3Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisd3FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd3FieldOdMask)
	}
}

const (
	RegisterGpioqspisd3FieldIsoShift = 8
	RegisterGpioqspisd3FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpioqspisd3Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspisd3FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpioqspisd3Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspisd3FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspisd3FieldIsoMask)
	}
}

type RegisterGpioqspissType uint32

func (r *RegisterGpioqspissType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpioqspissType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpioqspissType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpioqspissType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpioqspissType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpioqspissFieldSlewfastShift = 0
	RegisterGpioqspissFieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpioqspissType) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspissFieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpioqspissType) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspissFieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspissFieldSlewfastMask)
	}
}

const (
	RegisterGpioqspissFieldSchmittShift = 1
	RegisterGpioqspissFieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpioqspissType) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspissFieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpioqspissType) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspissFieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspissFieldSchmittMask)
	}
}

const (
	RegisterGpioqspissFieldPdeShift = 2
	RegisterGpioqspissFieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpioqspissType) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspissFieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpioqspissType) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspissFieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspissFieldPdeMask)
	}
}

const (
	RegisterGpioqspissFieldPueShift = 3
	RegisterGpioqspissFieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpioqspissType) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspissFieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpioqspissType) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspissFieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspissFieldPueMask)
	}
}

type RegisterGpioqspissFieldDriveEnumType uint8

const (
	RegisterGpioqspissFieldDriveEnum2ma  RegisterGpioqspissFieldDriveEnumType = 0x0
	RegisterGpioqspissFieldDriveEnum4ma  RegisterGpioqspissFieldDriveEnumType = 0x1
	RegisterGpioqspissFieldDriveEnum8ma  RegisterGpioqspissFieldDriveEnumType = 0x2
	RegisterGpioqspissFieldDriveEnum12ma RegisterGpioqspissFieldDriveEnumType = 0x3

	RegisterGpioqspissFieldDriveShift = 4
	RegisterGpioqspissFieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpioqspissType) GetDrive() RegisterGpioqspissFieldDriveEnumType {
	return RegisterGpioqspissFieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspissFieldDriveMask) >> RegisterGpioqspissFieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpioqspissType) SetDrive(value RegisterGpioqspissFieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspissFieldDriveMask)|(uint32(value)<<RegisterGpioqspissFieldDriveShift))
}

const (
	RegisterGpioqspissFieldIeShift = 6
	RegisterGpioqspissFieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpioqspissType) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspissFieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpioqspissType) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspissFieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspissFieldIeMask)
	}
}

const (
	RegisterGpioqspissFieldOdShift = 7
	RegisterGpioqspissFieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpioqspissType) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspissFieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpioqspissType) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspissFieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspissFieldOdMask)
	}
}

const (
	RegisterGpioqspissFieldIsoShift = 8
	RegisterGpioqspissFieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpioqspissType) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpioqspissFieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpioqspissType) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpioqspissFieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpioqspissFieldIsoMask)
	}
}
