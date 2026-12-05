//go:build arm && cortexm && cortexm33 && armv8m_main && thumb && rp2350

package pads_bank0

import (
	"unsafe"
	"volatile"
)

var (
	PadsBank0 = (*_padsBank0)(unsafe.Pointer(uintptr(0x40038000)))
)

type _padsBank0 struct {
	Voltageselect RegisterVoltageselectType
	Gpio0         RegisterGpio0Type
	Gpio1         RegisterGpio1Type
	Gpio2         RegisterGpio2Type
	Gpio3         RegisterGpio3Type
	Gpio4         RegisterGpio4Type
	Gpio5         RegisterGpio5Type
	Gpio6         RegisterGpio6Type
	Gpio7         RegisterGpio7Type
	Gpio8         RegisterGpio8Type
	Gpio9         RegisterGpio9Type
	Gpio10        RegisterGpio10Type
	Gpio11        RegisterGpio11Type
	Gpio12        RegisterGpio12Type
	Gpio13        RegisterGpio13Type
	Gpio14        RegisterGpio14Type
	Gpio15        RegisterGpio15Type
	Gpio16        RegisterGpio16Type
	Gpio17        RegisterGpio17Type
	Gpio18        RegisterGpio18Type
	Gpio19        RegisterGpio19Type
	Gpio20        RegisterGpio20Type
	Gpio21        RegisterGpio21Type
	Gpio22        RegisterGpio22Type
	Gpio23        RegisterGpio23Type
	Gpio24        RegisterGpio24Type
	Gpio25        RegisterGpio25Type
	Gpio26        RegisterGpio26Type
	Gpio27        RegisterGpio27Type
	Gpio28        RegisterGpio28Type
	Gpio29        RegisterGpio29Type
	Gpio30        RegisterGpio30Type
	Gpio31        RegisterGpio31Type
	Gpio32        RegisterGpio32Type
	Gpio33        RegisterGpio33Type
	Gpio34        RegisterGpio34Type
	Gpio35        RegisterGpio35Type
	Gpio36        RegisterGpio36Type
	Gpio37        RegisterGpio37Type
	Gpio38        RegisterGpio38Type
	Gpio39        RegisterGpio39Type
	Gpio40        RegisterGpio40Type
	Gpio41        RegisterGpio41Type
	Gpio42        RegisterGpio42Type
	Gpio43        RegisterGpio43Type
	Gpio44        RegisterGpio44Type
	Gpio45        RegisterGpio45Type
	Gpio46        RegisterGpio46Type
	Gpio47        RegisterGpio47Type
	Swclk         RegisterSwclkType
	Swd           RegisterSwdType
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

type RegisterGpio0Type uint32

func (r *RegisterGpio0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio0FieldSlewfastShift = 0
	RegisterGpio0FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio0Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio0FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio0Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio0FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio0FieldSlewfastMask)
	}
}

const (
	RegisterGpio0FieldSchmittShift = 1
	RegisterGpio0FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio0Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio0FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio0Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio0FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio0FieldSchmittMask)
	}
}

const (
	RegisterGpio0FieldPdeShift = 2
	RegisterGpio0FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio0Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio0FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio0Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio0FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio0FieldPdeMask)
	}
}

const (
	RegisterGpio0FieldPueShift = 3
	RegisterGpio0FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio0Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio0FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio0Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio0FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio0FieldPueMask)
	}
}

type RegisterGpio0FieldDriveEnumType uint8

const (
	RegisterGpio0FieldDriveEnum2ma  RegisterGpio0FieldDriveEnumType = 0x0
	RegisterGpio0FieldDriveEnum4ma  RegisterGpio0FieldDriveEnumType = 0x1
	RegisterGpio0FieldDriveEnum8ma  RegisterGpio0FieldDriveEnumType = 0x2
	RegisterGpio0FieldDriveEnum12ma RegisterGpio0FieldDriveEnumType = 0x3

	RegisterGpio0FieldDriveShift = 4
	RegisterGpio0FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio0Type) GetDrive() RegisterGpio0FieldDriveEnumType {
	return RegisterGpio0FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio0FieldDriveMask) >> RegisterGpio0FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio0Type) SetDrive(value RegisterGpio0FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio0FieldDriveMask)|(uint32(value)<<RegisterGpio0FieldDriveShift))
}

const (
	RegisterGpio0FieldIeShift = 6
	RegisterGpio0FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio0Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio0FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio0Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio0FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio0FieldIeMask)
	}
}

const (
	RegisterGpio0FieldOdShift = 7
	RegisterGpio0FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio0Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio0FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio0Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio0FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio0FieldOdMask)
	}
}

const (
	RegisterGpio0FieldIsoShift = 8
	RegisterGpio0FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio0Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio0FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio0Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio0FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio0FieldIsoMask)
	}
}

type RegisterGpio1Type uint32

func (r *RegisterGpio1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio1FieldSlewfastShift = 0
	RegisterGpio1FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio1Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio1FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio1Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio1FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio1FieldSlewfastMask)
	}
}

const (
	RegisterGpio1FieldSchmittShift = 1
	RegisterGpio1FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio1Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio1FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio1Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio1FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio1FieldSchmittMask)
	}
}

const (
	RegisterGpio1FieldPdeShift = 2
	RegisterGpio1FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio1Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio1FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio1Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio1FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio1FieldPdeMask)
	}
}

const (
	RegisterGpio1FieldPueShift = 3
	RegisterGpio1FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio1Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio1FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio1Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio1FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio1FieldPueMask)
	}
}

type RegisterGpio1FieldDriveEnumType uint8

const (
	RegisterGpio1FieldDriveEnum2ma  RegisterGpio1FieldDriveEnumType = 0x0
	RegisterGpio1FieldDriveEnum4ma  RegisterGpio1FieldDriveEnumType = 0x1
	RegisterGpio1FieldDriveEnum8ma  RegisterGpio1FieldDriveEnumType = 0x2
	RegisterGpio1FieldDriveEnum12ma RegisterGpio1FieldDriveEnumType = 0x3

	RegisterGpio1FieldDriveShift = 4
	RegisterGpio1FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio1Type) GetDrive() RegisterGpio1FieldDriveEnumType {
	return RegisterGpio1FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio1FieldDriveMask) >> RegisterGpio1FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio1Type) SetDrive(value RegisterGpio1FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio1FieldDriveMask)|(uint32(value)<<RegisterGpio1FieldDriveShift))
}

const (
	RegisterGpio1FieldIeShift = 6
	RegisterGpio1FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio1Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio1FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio1Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio1FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio1FieldIeMask)
	}
}

const (
	RegisterGpio1FieldOdShift = 7
	RegisterGpio1FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio1Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio1FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio1Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio1FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio1FieldOdMask)
	}
}

const (
	RegisterGpio1FieldIsoShift = 8
	RegisterGpio1FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio1Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio1FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio1Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio1FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio1FieldIsoMask)
	}
}

type RegisterGpio2Type uint32

func (r *RegisterGpio2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio2FieldSlewfastShift = 0
	RegisterGpio2FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio2Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio2FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio2Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio2FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio2FieldSlewfastMask)
	}
}

const (
	RegisterGpio2FieldSchmittShift = 1
	RegisterGpio2FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio2Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio2FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio2Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio2FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio2FieldSchmittMask)
	}
}

const (
	RegisterGpio2FieldPdeShift = 2
	RegisterGpio2FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio2Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio2FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio2Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio2FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio2FieldPdeMask)
	}
}

const (
	RegisterGpio2FieldPueShift = 3
	RegisterGpio2FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio2Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio2FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio2Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio2FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio2FieldPueMask)
	}
}

type RegisterGpio2FieldDriveEnumType uint8

const (
	RegisterGpio2FieldDriveEnum2ma  RegisterGpio2FieldDriveEnumType = 0x0
	RegisterGpio2FieldDriveEnum4ma  RegisterGpio2FieldDriveEnumType = 0x1
	RegisterGpio2FieldDriveEnum8ma  RegisterGpio2FieldDriveEnumType = 0x2
	RegisterGpio2FieldDriveEnum12ma RegisterGpio2FieldDriveEnumType = 0x3

	RegisterGpio2FieldDriveShift = 4
	RegisterGpio2FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio2Type) GetDrive() RegisterGpio2FieldDriveEnumType {
	return RegisterGpio2FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio2FieldDriveMask) >> RegisterGpio2FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio2Type) SetDrive(value RegisterGpio2FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio2FieldDriveMask)|(uint32(value)<<RegisterGpio2FieldDriveShift))
}

const (
	RegisterGpio2FieldIeShift = 6
	RegisterGpio2FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio2Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio2FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio2Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio2FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio2FieldIeMask)
	}
}

const (
	RegisterGpio2FieldOdShift = 7
	RegisterGpio2FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio2Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio2FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio2Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio2FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio2FieldOdMask)
	}
}

const (
	RegisterGpio2FieldIsoShift = 8
	RegisterGpio2FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio2Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio2FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio2Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio2FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio2FieldIsoMask)
	}
}

type RegisterGpio3Type uint32

func (r *RegisterGpio3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio3FieldSlewfastShift = 0
	RegisterGpio3FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio3Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio3FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio3Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio3FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio3FieldSlewfastMask)
	}
}

const (
	RegisterGpio3FieldSchmittShift = 1
	RegisterGpio3FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio3Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio3FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio3Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio3FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio3FieldSchmittMask)
	}
}

const (
	RegisterGpio3FieldPdeShift = 2
	RegisterGpio3FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio3Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio3FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio3Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio3FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio3FieldPdeMask)
	}
}

const (
	RegisterGpio3FieldPueShift = 3
	RegisterGpio3FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio3Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio3FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio3Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio3FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio3FieldPueMask)
	}
}

type RegisterGpio3FieldDriveEnumType uint8

const (
	RegisterGpio3FieldDriveEnum2ma  RegisterGpio3FieldDriveEnumType = 0x0
	RegisterGpio3FieldDriveEnum4ma  RegisterGpio3FieldDriveEnumType = 0x1
	RegisterGpio3FieldDriveEnum8ma  RegisterGpio3FieldDriveEnumType = 0x2
	RegisterGpio3FieldDriveEnum12ma RegisterGpio3FieldDriveEnumType = 0x3

	RegisterGpio3FieldDriveShift = 4
	RegisterGpio3FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio3Type) GetDrive() RegisterGpio3FieldDriveEnumType {
	return RegisterGpio3FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio3FieldDriveMask) >> RegisterGpio3FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio3Type) SetDrive(value RegisterGpio3FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio3FieldDriveMask)|(uint32(value)<<RegisterGpio3FieldDriveShift))
}

const (
	RegisterGpio3FieldIeShift = 6
	RegisterGpio3FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio3Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio3FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio3Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio3FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio3FieldIeMask)
	}
}

const (
	RegisterGpio3FieldOdShift = 7
	RegisterGpio3FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio3Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio3FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio3Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio3FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio3FieldOdMask)
	}
}

const (
	RegisterGpio3FieldIsoShift = 8
	RegisterGpio3FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio3Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio3FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio3Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio3FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio3FieldIsoMask)
	}
}

type RegisterGpio4Type uint32

func (r *RegisterGpio4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio4FieldSlewfastShift = 0
	RegisterGpio4FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio4Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio4FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio4Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio4FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio4FieldSlewfastMask)
	}
}

const (
	RegisterGpio4FieldSchmittShift = 1
	RegisterGpio4FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio4Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio4FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio4Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio4FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio4FieldSchmittMask)
	}
}

const (
	RegisterGpio4FieldPdeShift = 2
	RegisterGpio4FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio4Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio4FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio4Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio4FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio4FieldPdeMask)
	}
}

const (
	RegisterGpio4FieldPueShift = 3
	RegisterGpio4FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio4Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio4FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio4Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio4FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio4FieldPueMask)
	}
}

type RegisterGpio4FieldDriveEnumType uint8

const (
	RegisterGpio4FieldDriveEnum2ma  RegisterGpio4FieldDriveEnumType = 0x0
	RegisterGpio4FieldDriveEnum4ma  RegisterGpio4FieldDriveEnumType = 0x1
	RegisterGpio4FieldDriveEnum8ma  RegisterGpio4FieldDriveEnumType = 0x2
	RegisterGpio4FieldDriveEnum12ma RegisterGpio4FieldDriveEnumType = 0x3

	RegisterGpio4FieldDriveShift = 4
	RegisterGpio4FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio4Type) GetDrive() RegisterGpio4FieldDriveEnumType {
	return RegisterGpio4FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio4FieldDriveMask) >> RegisterGpio4FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio4Type) SetDrive(value RegisterGpio4FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio4FieldDriveMask)|(uint32(value)<<RegisterGpio4FieldDriveShift))
}

const (
	RegisterGpio4FieldIeShift = 6
	RegisterGpio4FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio4Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio4FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio4Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio4FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio4FieldIeMask)
	}
}

const (
	RegisterGpio4FieldOdShift = 7
	RegisterGpio4FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio4Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio4FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio4Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio4FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio4FieldOdMask)
	}
}

const (
	RegisterGpio4FieldIsoShift = 8
	RegisterGpio4FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio4Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio4FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio4Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio4FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio4FieldIsoMask)
	}
}

type RegisterGpio5Type uint32

func (r *RegisterGpio5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio5FieldSlewfastShift = 0
	RegisterGpio5FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio5Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio5FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio5Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio5FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio5FieldSlewfastMask)
	}
}

const (
	RegisterGpio5FieldSchmittShift = 1
	RegisterGpio5FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio5Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio5FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio5Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio5FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio5FieldSchmittMask)
	}
}

const (
	RegisterGpio5FieldPdeShift = 2
	RegisterGpio5FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio5Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio5FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio5Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio5FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio5FieldPdeMask)
	}
}

const (
	RegisterGpio5FieldPueShift = 3
	RegisterGpio5FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio5Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio5FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio5Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio5FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio5FieldPueMask)
	}
}

type RegisterGpio5FieldDriveEnumType uint8

const (
	RegisterGpio5FieldDriveEnum2ma  RegisterGpio5FieldDriveEnumType = 0x0
	RegisterGpio5FieldDriveEnum4ma  RegisterGpio5FieldDriveEnumType = 0x1
	RegisterGpio5FieldDriveEnum8ma  RegisterGpio5FieldDriveEnumType = 0x2
	RegisterGpio5FieldDriveEnum12ma RegisterGpio5FieldDriveEnumType = 0x3

	RegisterGpio5FieldDriveShift = 4
	RegisterGpio5FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio5Type) GetDrive() RegisterGpio5FieldDriveEnumType {
	return RegisterGpio5FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio5FieldDriveMask) >> RegisterGpio5FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio5Type) SetDrive(value RegisterGpio5FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio5FieldDriveMask)|(uint32(value)<<RegisterGpio5FieldDriveShift))
}

const (
	RegisterGpio5FieldIeShift = 6
	RegisterGpio5FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio5Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio5FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio5Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio5FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio5FieldIeMask)
	}
}

const (
	RegisterGpio5FieldOdShift = 7
	RegisterGpio5FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio5Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio5FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio5Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio5FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio5FieldOdMask)
	}
}

const (
	RegisterGpio5FieldIsoShift = 8
	RegisterGpio5FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio5Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio5FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio5Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio5FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio5FieldIsoMask)
	}
}

type RegisterGpio6Type uint32

func (r *RegisterGpio6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio6FieldSlewfastShift = 0
	RegisterGpio6FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio6Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio6FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio6Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio6FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio6FieldSlewfastMask)
	}
}

const (
	RegisterGpio6FieldSchmittShift = 1
	RegisterGpio6FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio6Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio6FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio6Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio6FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio6FieldSchmittMask)
	}
}

const (
	RegisterGpio6FieldPdeShift = 2
	RegisterGpio6FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio6Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio6FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio6Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio6FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio6FieldPdeMask)
	}
}

const (
	RegisterGpio6FieldPueShift = 3
	RegisterGpio6FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio6Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio6FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio6Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio6FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio6FieldPueMask)
	}
}

type RegisterGpio6FieldDriveEnumType uint8

const (
	RegisterGpio6FieldDriveEnum2ma  RegisterGpio6FieldDriveEnumType = 0x0
	RegisterGpio6FieldDriveEnum4ma  RegisterGpio6FieldDriveEnumType = 0x1
	RegisterGpio6FieldDriveEnum8ma  RegisterGpio6FieldDriveEnumType = 0x2
	RegisterGpio6FieldDriveEnum12ma RegisterGpio6FieldDriveEnumType = 0x3

	RegisterGpio6FieldDriveShift = 4
	RegisterGpio6FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio6Type) GetDrive() RegisterGpio6FieldDriveEnumType {
	return RegisterGpio6FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio6FieldDriveMask) >> RegisterGpio6FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio6Type) SetDrive(value RegisterGpio6FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio6FieldDriveMask)|(uint32(value)<<RegisterGpio6FieldDriveShift))
}

const (
	RegisterGpio6FieldIeShift = 6
	RegisterGpio6FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio6Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio6FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio6Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio6FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio6FieldIeMask)
	}
}

const (
	RegisterGpio6FieldOdShift = 7
	RegisterGpio6FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio6Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio6FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio6Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio6FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio6FieldOdMask)
	}
}

const (
	RegisterGpio6FieldIsoShift = 8
	RegisterGpio6FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio6Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio6FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio6Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio6FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio6FieldIsoMask)
	}
}

type RegisterGpio7Type uint32

func (r *RegisterGpio7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio7FieldSlewfastShift = 0
	RegisterGpio7FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio7Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio7FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio7Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio7FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio7FieldSlewfastMask)
	}
}

const (
	RegisterGpio7FieldSchmittShift = 1
	RegisterGpio7FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio7Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio7FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio7Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio7FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio7FieldSchmittMask)
	}
}

const (
	RegisterGpio7FieldPdeShift = 2
	RegisterGpio7FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio7Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio7FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio7Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio7FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio7FieldPdeMask)
	}
}

const (
	RegisterGpio7FieldPueShift = 3
	RegisterGpio7FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio7Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio7FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio7Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio7FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio7FieldPueMask)
	}
}

type RegisterGpio7FieldDriveEnumType uint8

const (
	RegisterGpio7FieldDriveEnum2ma  RegisterGpio7FieldDriveEnumType = 0x0
	RegisterGpio7FieldDriveEnum4ma  RegisterGpio7FieldDriveEnumType = 0x1
	RegisterGpio7FieldDriveEnum8ma  RegisterGpio7FieldDriveEnumType = 0x2
	RegisterGpio7FieldDriveEnum12ma RegisterGpio7FieldDriveEnumType = 0x3

	RegisterGpio7FieldDriveShift = 4
	RegisterGpio7FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio7Type) GetDrive() RegisterGpio7FieldDriveEnumType {
	return RegisterGpio7FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio7FieldDriveMask) >> RegisterGpio7FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio7Type) SetDrive(value RegisterGpio7FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio7FieldDriveMask)|(uint32(value)<<RegisterGpio7FieldDriveShift))
}

const (
	RegisterGpio7FieldIeShift = 6
	RegisterGpio7FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio7Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio7FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio7Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio7FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio7FieldIeMask)
	}
}

const (
	RegisterGpio7FieldOdShift = 7
	RegisterGpio7FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio7Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio7FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio7Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio7FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio7FieldOdMask)
	}
}

const (
	RegisterGpio7FieldIsoShift = 8
	RegisterGpio7FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio7Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio7FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio7Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio7FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio7FieldIsoMask)
	}
}

type RegisterGpio8Type uint32

func (r *RegisterGpio8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio8FieldSlewfastShift = 0
	RegisterGpio8FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio8Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio8FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio8Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio8FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio8FieldSlewfastMask)
	}
}

const (
	RegisterGpio8FieldSchmittShift = 1
	RegisterGpio8FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio8Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio8FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio8Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio8FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio8FieldSchmittMask)
	}
}

const (
	RegisterGpio8FieldPdeShift = 2
	RegisterGpio8FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio8Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio8FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio8Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio8FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio8FieldPdeMask)
	}
}

const (
	RegisterGpio8FieldPueShift = 3
	RegisterGpio8FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio8Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio8FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio8Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio8FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio8FieldPueMask)
	}
}

type RegisterGpio8FieldDriveEnumType uint8

const (
	RegisterGpio8FieldDriveEnum2ma  RegisterGpio8FieldDriveEnumType = 0x0
	RegisterGpio8FieldDriveEnum4ma  RegisterGpio8FieldDriveEnumType = 0x1
	RegisterGpio8FieldDriveEnum8ma  RegisterGpio8FieldDriveEnumType = 0x2
	RegisterGpio8FieldDriveEnum12ma RegisterGpio8FieldDriveEnumType = 0x3

	RegisterGpio8FieldDriveShift = 4
	RegisterGpio8FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio8Type) GetDrive() RegisterGpio8FieldDriveEnumType {
	return RegisterGpio8FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio8FieldDriveMask) >> RegisterGpio8FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio8Type) SetDrive(value RegisterGpio8FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio8FieldDriveMask)|(uint32(value)<<RegisterGpio8FieldDriveShift))
}

const (
	RegisterGpio8FieldIeShift = 6
	RegisterGpio8FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio8Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio8FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio8Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio8FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio8FieldIeMask)
	}
}

const (
	RegisterGpio8FieldOdShift = 7
	RegisterGpio8FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio8Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio8FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio8Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio8FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio8FieldOdMask)
	}
}

const (
	RegisterGpio8FieldIsoShift = 8
	RegisterGpio8FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio8Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio8FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio8Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio8FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio8FieldIsoMask)
	}
}

type RegisterGpio9Type uint32

func (r *RegisterGpio9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio9FieldSlewfastShift = 0
	RegisterGpio9FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio9Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio9FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio9Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio9FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio9FieldSlewfastMask)
	}
}

const (
	RegisterGpio9FieldSchmittShift = 1
	RegisterGpio9FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio9Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio9FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio9Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio9FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio9FieldSchmittMask)
	}
}

const (
	RegisterGpio9FieldPdeShift = 2
	RegisterGpio9FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio9Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio9FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio9Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio9FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio9FieldPdeMask)
	}
}

const (
	RegisterGpio9FieldPueShift = 3
	RegisterGpio9FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio9Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio9FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio9Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio9FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio9FieldPueMask)
	}
}

type RegisterGpio9FieldDriveEnumType uint8

const (
	RegisterGpio9FieldDriveEnum2ma  RegisterGpio9FieldDriveEnumType = 0x0
	RegisterGpio9FieldDriveEnum4ma  RegisterGpio9FieldDriveEnumType = 0x1
	RegisterGpio9FieldDriveEnum8ma  RegisterGpio9FieldDriveEnumType = 0x2
	RegisterGpio9FieldDriveEnum12ma RegisterGpio9FieldDriveEnumType = 0x3

	RegisterGpio9FieldDriveShift = 4
	RegisterGpio9FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio9Type) GetDrive() RegisterGpio9FieldDriveEnumType {
	return RegisterGpio9FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio9FieldDriveMask) >> RegisterGpio9FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio9Type) SetDrive(value RegisterGpio9FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio9FieldDriveMask)|(uint32(value)<<RegisterGpio9FieldDriveShift))
}

const (
	RegisterGpio9FieldIeShift = 6
	RegisterGpio9FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio9Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio9FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio9Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio9FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio9FieldIeMask)
	}
}

const (
	RegisterGpio9FieldOdShift = 7
	RegisterGpio9FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio9Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio9FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio9Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio9FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio9FieldOdMask)
	}
}

const (
	RegisterGpio9FieldIsoShift = 8
	RegisterGpio9FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio9Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio9FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio9Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio9FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio9FieldIsoMask)
	}
}

type RegisterGpio10Type uint32

func (r *RegisterGpio10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio10FieldSlewfastShift = 0
	RegisterGpio10FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio10Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio10FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio10Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio10FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio10FieldSlewfastMask)
	}
}

const (
	RegisterGpio10FieldSchmittShift = 1
	RegisterGpio10FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio10Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio10FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio10Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio10FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio10FieldSchmittMask)
	}
}

const (
	RegisterGpio10FieldPdeShift = 2
	RegisterGpio10FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio10Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio10FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio10Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio10FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio10FieldPdeMask)
	}
}

const (
	RegisterGpio10FieldPueShift = 3
	RegisterGpio10FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio10Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio10FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio10Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio10FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio10FieldPueMask)
	}
}

type RegisterGpio10FieldDriveEnumType uint8

const (
	RegisterGpio10FieldDriveEnum2ma  RegisterGpio10FieldDriveEnumType = 0x0
	RegisterGpio10FieldDriveEnum4ma  RegisterGpio10FieldDriveEnumType = 0x1
	RegisterGpio10FieldDriveEnum8ma  RegisterGpio10FieldDriveEnumType = 0x2
	RegisterGpio10FieldDriveEnum12ma RegisterGpio10FieldDriveEnumType = 0x3

	RegisterGpio10FieldDriveShift = 4
	RegisterGpio10FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio10Type) GetDrive() RegisterGpio10FieldDriveEnumType {
	return RegisterGpio10FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio10FieldDriveMask) >> RegisterGpio10FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio10Type) SetDrive(value RegisterGpio10FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio10FieldDriveMask)|(uint32(value)<<RegisterGpio10FieldDriveShift))
}

const (
	RegisterGpio10FieldIeShift = 6
	RegisterGpio10FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio10Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio10FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio10Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio10FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio10FieldIeMask)
	}
}

const (
	RegisterGpio10FieldOdShift = 7
	RegisterGpio10FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio10Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio10FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio10Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio10FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio10FieldOdMask)
	}
}

const (
	RegisterGpio10FieldIsoShift = 8
	RegisterGpio10FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio10Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio10FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio10Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio10FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio10FieldIsoMask)
	}
}

type RegisterGpio11Type uint32

func (r *RegisterGpio11Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio11Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio11Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio11Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio11Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio11FieldSlewfastShift = 0
	RegisterGpio11FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio11Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio11FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio11Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio11FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio11FieldSlewfastMask)
	}
}

const (
	RegisterGpio11FieldSchmittShift = 1
	RegisterGpio11FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio11Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio11FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio11Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio11FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio11FieldSchmittMask)
	}
}

const (
	RegisterGpio11FieldPdeShift = 2
	RegisterGpio11FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio11Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio11FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio11Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio11FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio11FieldPdeMask)
	}
}

const (
	RegisterGpio11FieldPueShift = 3
	RegisterGpio11FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio11Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio11FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio11Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio11FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio11FieldPueMask)
	}
}

type RegisterGpio11FieldDriveEnumType uint8

const (
	RegisterGpio11FieldDriveEnum2ma  RegisterGpio11FieldDriveEnumType = 0x0
	RegisterGpio11FieldDriveEnum4ma  RegisterGpio11FieldDriveEnumType = 0x1
	RegisterGpio11FieldDriveEnum8ma  RegisterGpio11FieldDriveEnumType = 0x2
	RegisterGpio11FieldDriveEnum12ma RegisterGpio11FieldDriveEnumType = 0x3

	RegisterGpio11FieldDriveShift = 4
	RegisterGpio11FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio11Type) GetDrive() RegisterGpio11FieldDriveEnumType {
	return RegisterGpio11FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio11FieldDriveMask) >> RegisterGpio11FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio11Type) SetDrive(value RegisterGpio11FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio11FieldDriveMask)|(uint32(value)<<RegisterGpio11FieldDriveShift))
}

const (
	RegisterGpio11FieldIeShift = 6
	RegisterGpio11FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio11Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio11FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio11Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio11FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio11FieldIeMask)
	}
}

const (
	RegisterGpio11FieldOdShift = 7
	RegisterGpio11FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio11Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio11FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio11Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio11FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio11FieldOdMask)
	}
}

const (
	RegisterGpio11FieldIsoShift = 8
	RegisterGpio11FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio11Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio11FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio11Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio11FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio11FieldIsoMask)
	}
}

type RegisterGpio12Type uint32

func (r *RegisterGpio12Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio12Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio12Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio12Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio12Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio12FieldSlewfastShift = 0
	RegisterGpio12FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio12Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio12FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio12Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio12FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio12FieldSlewfastMask)
	}
}

const (
	RegisterGpio12FieldSchmittShift = 1
	RegisterGpio12FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio12Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio12FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio12Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio12FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio12FieldSchmittMask)
	}
}

const (
	RegisterGpio12FieldPdeShift = 2
	RegisterGpio12FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio12Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio12FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio12Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio12FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio12FieldPdeMask)
	}
}

const (
	RegisterGpio12FieldPueShift = 3
	RegisterGpio12FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio12Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio12FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio12Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio12FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio12FieldPueMask)
	}
}

type RegisterGpio12FieldDriveEnumType uint8

const (
	RegisterGpio12FieldDriveEnum2ma  RegisterGpio12FieldDriveEnumType = 0x0
	RegisterGpio12FieldDriveEnum4ma  RegisterGpio12FieldDriveEnumType = 0x1
	RegisterGpio12FieldDriveEnum8ma  RegisterGpio12FieldDriveEnumType = 0x2
	RegisterGpio12FieldDriveEnum12ma RegisterGpio12FieldDriveEnumType = 0x3

	RegisterGpio12FieldDriveShift = 4
	RegisterGpio12FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio12Type) GetDrive() RegisterGpio12FieldDriveEnumType {
	return RegisterGpio12FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio12FieldDriveMask) >> RegisterGpio12FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio12Type) SetDrive(value RegisterGpio12FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio12FieldDriveMask)|(uint32(value)<<RegisterGpio12FieldDriveShift))
}

const (
	RegisterGpio12FieldIeShift = 6
	RegisterGpio12FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio12Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio12FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio12Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio12FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio12FieldIeMask)
	}
}

const (
	RegisterGpio12FieldOdShift = 7
	RegisterGpio12FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio12Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio12FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio12Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio12FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio12FieldOdMask)
	}
}

const (
	RegisterGpio12FieldIsoShift = 8
	RegisterGpio12FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio12Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio12FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio12Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio12FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio12FieldIsoMask)
	}
}

type RegisterGpio13Type uint32

func (r *RegisterGpio13Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio13Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio13Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio13Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio13Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio13FieldSlewfastShift = 0
	RegisterGpio13FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio13Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio13FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio13Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio13FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio13FieldSlewfastMask)
	}
}

const (
	RegisterGpio13FieldSchmittShift = 1
	RegisterGpio13FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio13Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio13FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio13Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio13FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio13FieldSchmittMask)
	}
}

const (
	RegisterGpio13FieldPdeShift = 2
	RegisterGpio13FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio13Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio13FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio13Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio13FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio13FieldPdeMask)
	}
}

const (
	RegisterGpio13FieldPueShift = 3
	RegisterGpio13FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio13Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio13FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio13Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio13FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio13FieldPueMask)
	}
}

type RegisterGpio13FieldDriveEnumType uint8

const (
	RegisterGpio13FieldDriveEnum2ma  RegisterGpio13FieldDriveEnumType = 0x0
	RegisterGpio13FieldDriveEnum4ma  RegisterGpio13FieldDriveEnumType = 0x1
	RegisterGpio13FieldDriveEnum8ma  RegisterGpio13FieldDriveEnumType = 0x2
	RegisterGpio13FieldDriveEnum12ma RegisterGpio13FieldDriveEnumType = 0x3

	RegisterGpio13FieldDriveShift = 4
	RegisterGpio13FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio13Type) GetDrive() RegisterGpio13FieldDriveEnumType {
	return RegisterGpio13FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio13FieldDriveMask) >> RegisterGpio13FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio13Type) SetDrive(value RegisterGpio13FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio13FieldDriveMask)|(uint32(value)<<RegisterGpio13FieldDriveShift))
}

const (
	RegisterGpio13FieldIeShift = 6
	RegisterGpio13FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio13Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio13FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio13Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio13FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio13FieldIeMask)
	}
}

const (
	RegisterGpio13FieldOdShift = 7
	RegisterGpio13FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio13Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio13FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio13Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio13FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio13FieldOdMask)
	}
}

const (
	RegisterGpio13FieldIsoShift = 8
	RegisterGpio13FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio13Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio13FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio13Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio13FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio13FieldIsoMask)
	}
}

type RegisterGpio14Type uint32

func (r *RegisterGpio14Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio14Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio14Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio14Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio14Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio14FieldSlewfastShift = 0
	RegisterGpio14FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio14Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio14FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio14Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio14FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio14FieldSlewfastMask)
	}
}

const (
	RegisterGpio14FieldSchmittShift = 1
	RegisterGpio14FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio14Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio14FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio14Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio14FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio14FieldSchmittMask)
	}
}

const (
	RegisterGpio14FieldPdeShift = 2
	RegisterGpio14FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio14Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio14FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio14Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio14FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio14FieldPdeMask)
	}
}

const (
	RegisterGpio14FieldPueShift = 3
	RegisterGpio14FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio14Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio14FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio14Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio14FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio14FieldPueMask)
	}
}

type RegisterGpio14FieldDriveEnumType uint8

const (
	RegisterGpio14FieldDriveEnum2ma  RegisterGpio14FieldDriveEnumType = 0x0
	RegisterGpio14FieldDriveEnum4ma  RegisterGpio14FieldDriveEnumType = 0x1
	RegisterGpio14FieldDriveEnum8ma  RegisterGpio14FieldDriveEnumType = 0x2
	RegisterGpio14FieldDriveEnum12ma RegisterGpio14FieldDriveEnumType = 0x3

	RegisterGpio14FieldDriveShift = 4
	RegisterGpio14FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio14Type) GetDrive() RegisterGpio14FieldDriveEnumType {
	return RegisterGpio14FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio14FieldDriveMask) >> RegisterGpio14FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio14Type) SetDrive(value RegisterGpio14FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio14FieldDriveMask)|(uint32(value)<<RegisterGpio14FieldDriveShift))
}

const (
	RegisterGpio14FieldIeShift = 6
	RegisterGpio14FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio14Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio14FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio14Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio14FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio14FieldIeMask)
	}
}

const (
	RegisterGpio14FieldOdShift = 7
	RegisterGpio14FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio14Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio14FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio14Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio14FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio14FieldOdMask)
	}
}

const (
	RegisterGpio14FieldIsoShift = 8
	RegisterGpio14FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio14Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio14FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio14Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio14FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio14FieldIsoMask)
	}
}

type RegisterGpio15Type uint32

func (r *RegisterGpio15Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio15Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio15Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio15Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio15Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio15FieldSlewfastShift = 0
	RegisterGpio15FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio15Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio15FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio15Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio15FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio15FieldSlewfastMask)
	}
}

const (
	RegisterGpio15FieldSchmittShift = 1
	RegisterGpio15FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio15Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio15FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio15Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio15FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio15FieldSchmittMask)
	}
}

const (
	RegisterGpio15FieldPdeShift = 2
	RegisterGpio15FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio15Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio15FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio15Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio15FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio15FieldPdeMask)
	}
}

const (
	RegisterGpio15FieldPueShift = 3
	RegisterGpio15FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio15Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio15FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio15Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio15FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio15FieldPueMask)
	}
}

type RegisterGpio15FieldDriveEnumType uint8

const (
	RegisterGpio15FieldDriveEnum2ma  RegisterGpio15FieldDriveEnumType = 0x0
	RegisterGpio15FieldDriveEnum4ma  RegisterGpio15FieldDriveEnumType = 0x1
	RegisterGpio15FieldDriveEnum8ma  RegisterGpio15FieldDriveEnumType = 0x2
	RegisterGpio15FieldDriveEnum12ma RegisterGpio15FieldDriveEnumType = 0x3

	RegisterGpio15FieldDriveShift = 4
	RegisterGpio15FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio15Type) GetDrive() RegisterGpio15FieldDriveEnumType {
	return RegisterGpio15FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio15FieldDriveMask) >> RegisterGpio15FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio15Type) SetDrive(value RegisterGpio15FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio15FieldDriveMask)|(uint32(value)<<RegisterGpio15FieldDriveShift))
}

const (
	RegisterGpio15FieldIeShift = 6
	RegisterGpio15FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio15Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio15FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio15Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio15FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio15FieldIeMask)
	}
}

const (
	RegisterGpio15FieldOdShift = 7
	RegisterGpio15FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio15Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio15FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio15Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio15FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio15FieldOdMask)
	}
}

const (
	RegisterGpio15FieldIsoShift = 8
	RegisterGpio15FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio15Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio15FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio15Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio15FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio15FieldIsoMask)
	}
}

type RegisterGpio16Type uint32

func (r *RegisterGpio16Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio16Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio16Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio16Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio16Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio16FieldSlewfastShift = 0
	RegisterGpio16FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio16Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio16FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio16Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio16FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio16FieldSlewfastMask)
	}
}

const (
	RegisterGpio16FieldSchmittShift = 1
	RegisterGpio16FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio16Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio16FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio16Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio16FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio16FieldSchmittMask)
	}
}

const (
	RegisterGpio16FieldPdeShift = 2
	RegisterGpio16FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio16Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio16FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio16Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio16FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio16FieldPdeMask)
	}
}

const (
	RegisterGpio16FieldPueShift = 3
	RegisterGpio16FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio16Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio16FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio16Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio16FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio16FieldPueMask)
	}
}

type RegisterGpio16FieldDriveEnumType uint8

const (
	RegisterGpio16FieldDriveEnum2ma  RegisterGpio16FieldDriveEnumType = 0x0
	RegisterGpio16FieldDriveEnum4ma  RegisterGpio16FieldDriveEnumType = 0x1
	RegisterGpio16FieldDriveEnum8ma  RegisterGpio16FieldDriveEnumType = 0x2
	RegisterGpio16FieldDriveEnum12ma RegisterGpio16FieldDriveEnumType = 0x3

	RegisterGpio16FieldDriveShift = 4
	RegisterGpio16FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio16Type) GetDrive() RegisterGpio16FieldDriveEnumType {
	return RegisterGpio16FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio16FieldDriveMask) >> RegisterGpio16FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio16Type) SetDrive(value RegisterGpio16FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio16FieldDriveMask)|(uint32(value)<<RegisterGpio16FieldDriveShift))
}

const (
	RegisterGpio16FieldIeShift = 6
	RegisterGpio16FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio16Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio16FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio16Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio16FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio16FieldIeMask)
	}
}

const (
	RegisterGpio16FieldOdShift = 7
	RegisterGpio16FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio16Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio16FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio16Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio16FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio16FieldOdMask)
	}
}

const (
	RegisterGpio16FieldIsoShift = 8
	RegisterGpio16FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio16Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio16FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio16Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio16FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio16FieldIsoMask)
	}
}

type RegisterGpio17Type uint32

func (r *RegisterGpio17Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio17Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio17Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio17Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio17Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio17FieldSlewfastShift = 0
	RegisterGpio17FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio17Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio17FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio17Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio17FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio17FieldSlewfastMask)
	}
}

const (
	RegisterGpio17FieldSchmittShift = 1
	RegisterGpio17FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio17Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio17FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio17Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio17FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio17FieldSchmittMask)
	}
}

const (
	RegisterGpio17FieldPdeShift = 2
	RegisterGpio17FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio17Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio17FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio17Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio17FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio17FieldPdeMask)
	}
}

const (
	RegisterGpio17FieldPueShift = 3
	RegisterGpio17FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio17Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio17FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio17Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio17FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio17FieldPueMask)
	}
}

type RegisterGpio17FieldDriveEnumType uint8

const (
	RegisterGpio17FieldDriveEnum2ma  RegisterGpio17FieldDriveEnumType = 0x0
	RegisterGpio17FieldDriveEnum4ma  RegisterGpio17FieldDriveEnumType = 0x1
	RegisterGpio17FieldDriveEnum8ma  RegisterGpio17FieldDriveEnumType = 0x2
	RegisterGpio17FieldDriveEnum12ma RegisterGpio17FieldDriveEnumType = 0x3

	RegisterGpio17FieldDriveShift = 4
	RegisterGpio17FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio17Type) GetDrive() RegisterGpio17FieldDriveEnumType {
	return RegisterGpio17FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio17FieldDriveMask) >> RegisterGpio17FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio17Type) SetDrive(value RegisterGpio17FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio17FieldDriveMask)|(uint32(value)<<RegisterGpio17FieldDriveShift))
}

const (
	RegisterGpio17FieldIeShift = 6
	RegisterGpio17FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio17Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio17FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio17Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio17FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio17FieldIeMask)
	}
}

const (
	RegisterGpio17FieldOdShift = 7
	RegisterGpio17FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio17Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio17FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio17Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio17FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio17FieldOdMask)
	}
}

const (
	RegisterGpio17FieldIsoShift = 8
	RegisterGpio17FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio17Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio17FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio17Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio17FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio17FieldIsoMask)
	}
}

type RegisterGpio18Type uint32

func (r *RegisterGpio18Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio18Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio18Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio18Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio18Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio18FieldSlewfastShift = 0
	RegisterGpio18FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio18Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio18FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio18Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio18FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio18FieldSlewfastMask)
	}
}

const (
	RegisterGpio18FieldSchmittShift = 1
	RegisterGpio18FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio18Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio18FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio18Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio18FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio18FieldSchmittMask)
	}
}

const (
	RegisterGpio18FieldPdeShift = 2
	RegisterGpio18FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio18Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio18FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio18Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio18FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio18FieldPdeMask)
	}
}

const (
	RegisterGpio18FieldPueShift = 3
	RegisterGpio18FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio18Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio18FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio18Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio18FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio18FieldPueMask)
	}
}

type RegisterGpio18FieldDriveEnumType uint8

const (
	RegisterGpio18FieldDriveEnum2ma  RegisterGpio18FieldDriveEnumType = 0x0
	RegisterGpio18FieldDriveEnum4ma  RegisterGpio18FieldDriveEnumType = 0x1
	RegisterGpio18FieldDriveEnum8ma  RegisterGpio18FieldDriveEnumType = 0x2
	RegisterGpio18FieldDriveEnum12ma RegisterGpio18FieldDriveEnumType = 0x3

	RegisterGpio18FieldDriveShift = 4
	RegisterGpio18FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio18Type) GetDrive() RegisterGpio18FieldDriveEnumType {
	return RegisterGpio18FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio18FieldDriveMask) >> RegisterGpio18FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio18Type) SetDrive(value RegisterGpio18FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio18FieldDriveMask)|(uint32(value)<<RegisterGpio18FieldDriveShift))
}

const (
	RegisterGpio18FieldIeShift = 6
	RegisterGpio18FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio18Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio18FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio18Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio18FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio18FieldIeMask)
	}
}

const (
	RegisterGpio18FieldOdShift = 7
	RegisterGpio18FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio18Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio18FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio18Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio18FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio18FieldOdMask)
	}
}

const (
	RegisterGpio18FieldIsoShift = 8
	RegisterGpio18FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio18Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio18FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio18Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio18FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio18FieldIsoMask)
	}
}

type RegisterGpio19Type uint32

func (r *RegisterGpio19Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio19Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio19Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio19Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio19Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio19FieldSlewfastShift = 0
	RegisterGpio19FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio19Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio19FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio19Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio19FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio19FieldSlewfastMask)
	}
}

const (
	RegisterGpio19FieldSchmittShift = 1
	RegisterGpio19FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio19Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio19FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio19Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio19FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio19FieldSchmittMask)
	}
}

const (
	RegisterGpio19FieldPdeShift = 2
	RegisterGpio19FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio19Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio19FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio19Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio19FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio19FieldPdeMask)
	}
}

const (
	RegisterGpio19FieldPueShift = 3
	RegisterGpio19FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio19Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio19FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio19Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio19FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio19FieldPueMask)
	}
}

type RegisterGpio19FieldDriveEnumType uint8

const (
	RegisterGpio19FieldDriveEnum2ma  RegisterGpio19FieldDriveEnumType = 0x0
	RegisterGpio19FieldDriveEnum4ma  RegisterGpio19FieldDriveEnumType = 0x1
	RegisterGpio19FieldDriveEnum8ma  RegisterGpio19FieldDriveEnumType = 0x2
	RegisterGpio19FieldDriveEnum12ma RegisterGpio19FieldDriveEnumType = 0x3

	RegisterGpio19FieldDriveShift = 4
	RegisterGpio19FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio19Type) GetDrive() RegisterGpio19FieldDriveEnumType {
	return RegisterGpio19FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio19FieldDriveMask) >> RegisterGpio19FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio19Type) SetDrive(value RegisterGpio19FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio19FieldDriveMask)|(uint32(value)<<RegisterGpio19FieldDriveShift))
}

const (
	RegisterGpio19FieldIeShift = 6
	RegisterGpio19FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio19Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio19FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio19Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio19FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio19FieldIeMask)
	}
}

const (
	RegisterGpio19FieldOdShift = 7
	RegisterGpio19FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio19Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio19FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio19Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio19FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio19FieldOdMask)
	}
}

const (
	RegisterGpio19FieldIsoShift = 8
	RegisterGpio19FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio19Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio19FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio19Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio19FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio19FieldIsoMask)
	}
}

type RegisterGpio20Type uint32

func (r *RegisterGpio20Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio20Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio20Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio20Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio20Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio20FieldSlewfastShift = 0
	RegisterGpio20FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio20Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio20FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio20Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio20FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio20FieldSlewfastMask)
	}
}

const (
	RegisterGpio20FieldSchmittShift = 1
	RegisterGpio20FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio20Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio20FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio20Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio20FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio20FieldSchmittMask)
	}
}

const (
	RegisterGpio20FieldPdeShift = 2
	RegisterGpio20FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio20Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio20FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio20Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio20FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio20FieldPdeMask)
	}
}

const (
	RegisterGpio20FieldPueShift = 3
	RegisterGpio20FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio20Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio20FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio20Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio20FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio20FieldPueMask)
	}
}

type RegisterGpio20FieldDriveEnumType uint8

const (
	RegisterGpio20FieldDriveEnum2ma  RegisterGpio20FieldDriveEnumType = 0x0
	RegisterGpio20FieldDriveEnum4ma  RegisterGpio20FieldDriveEnumType = 0x1
	RegisterGpio20FieldDriveEnum8ma  RegisterGpio20FieldDriveEnumType = 0x2
	RegisterGpio20FieldDriveEnum12ma RegisterGpio20FieldDriveEnumType = 0x3

	RegisterGpio20FieldDriveShift = 4
	RegisterGpio20FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio20Type) GetDrive() RegisterGpio20FieldDriveEnumType {
	return RegisterGpio20FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio20FieldDriveMask) >> RegisterGpio20FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio20Type) SetDrive(value RegisterGpio20FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio20FieldDriveMask)|(uint32(value)<<RegisterGpio20FieldDriveShift))
}

const (
	RegisterGpio20FieldIeShift = 6
	RegisterGpio20FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio20Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio20FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio20Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio20FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio20FieldIeMask)
	}
}

const (
	RegisterGpio20FieldOdShift = 7
	RegisterGpio20FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio20Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio20FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio20Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio20FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio20FieldOdMask)
	}
}

const (
	RegisterGpio20FieldIsoShift = 8
	RegisterGpio20FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio20Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio20FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio20Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio20FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio20FieldIsoMask)
	}
}

type RegisterGpio21Type uint32

func (r *RegisterGpio21Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio21Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio21Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio21Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio21Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio21FieldSlewfastShift = 0
	RegisterGpio21FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio21Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio21FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio21Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio21FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio21FieldSlewfastMask)
	}
}

const (
	RegisterGpio21FieldSchmittShift = 1
	RegisterGpio21FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio21Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio21FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio21Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio21FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio21FieldSchmittMask)
	}
}

const (
	RegisterGpio21FieldPdeShift = 2
	RegisterGpio21FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio21Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio21FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio21Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio21FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio21FieldPdeMask)
	}
}

const (
	RegisterGpio21FieldPueShift = 3
	RegisterGpio21FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio21Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio21FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio21Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio21FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio21FieldPueMask)
	}
}

type RegisterGpio21FieldDriveEnumType uint8

const (
	RegisterGpio21FieldDriveEnum2ma  RegisterGpio21FieldDriveEnumType = 0x0
	RegisterGpio21FieldDriveEnum4ma  RegisterGpio21FieldDriveEnumType = 0x1
	RegisterGpio21FieldDriveEnum8ma  RegisterGpio21FieldDriveEnumType = 0x2
	RegisterGpio21FieldDriveEnum12ma RegisterGpio21FieldDriveEnumType = 0x3

	RegisterGpio21FieldDriveShift = 4
	RegisterGpio21FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio21Type) GetDrive() RegisterGpio21FieldDriveEnumType {
	return RegisterGpio21FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio21FieldDriveMask) >> RegisterGpio21FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio21Type) SetDrive(value RegisterGpio21FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio21FieldDriveMask)|(uint32(value)<<RegisterGpio21FieldDriveShift))
}

const (
	RegisterGpio21FieldIeShift = 6
	RegisterGpio21FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio21Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio21FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio21Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio21FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio21FieldIeMask)
	}
}

const (
	RegisterGpio21FieldOdShift = 7
	RegisterGpio21FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio21Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio21FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio21Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio21FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio21FieldOdMask)
	}
}

const (
	RegisterGpio21FieldIsoShift = 8
	RegisterGpio21FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio21Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio21FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio21Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio21FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio21FieldIsoMask)
	}
}

type RegisterGpio22Type uint32

func (r *RegisterGpio22Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio22Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio22Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio22Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio22Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio22FieldSlewfastShift = 0
	RegisterGpio22FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio22Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio22FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio22Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio22FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio22FieldSlewfastMask)
	}
}

const (
	RegisterGpio22FieldSchmittShift = 1
	RegisterGpio22FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio22Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio22FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio22Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio22FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio22FieldSchmittMask)
	}
}

const (
	RegisterGpio22FieldPdeShift = 2
	RegisterGpio22FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio22Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio22FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio22Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio22FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio22FieldPdeMask)
	}
}

const (
	RegisterGpio22FieldPueShift = 3
	RegisterGpio22FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio22Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio22FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio22Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio22FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio22FieldPueMask)
	}
}

type RegisterGpio22FieldDriveEnumType uint8

const (
	RegisterGpio22FieldDriveEnum2ma  RegisterGpio22FieldDriveEnumType = 0x0
	RegisterGpio22FieldDriveEnum4ma  RegisterGpio22FieldDriveEnumType = 0x1
	RegisterGpio22FieldDriveEnum8ma  RegisterGpio22FieldDriveEnumType = 0x2
	RegisterGpio22FieldDriveEnum12ma RegisterGpio22FieldDriveEnumType = 0x3

	RegisterGpio22FieldDriveShift = 4
	RegisterGpio22FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio22Type) GetDrive() RegisterGpio22FieldDriveEnumType {
	return RegisterGpio22FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio22FieldDriveMask) >> RegisterGpio22FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio22Type) SetDrive(value RegisterGpio22FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio22FieldDriveMask)|(uint32(value)<<RegisterGpio22FieldDriveShift))
}

const (
	RegisterGpio22FieldIeShift = 6
	RegisterGpio22FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio22Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio22FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio22Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio22FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio22FieldIeMask)
	}
}

const (
	RegisterGpio22FieldOdShift = 7
	RegisterGpio22FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio22Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio22FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio22Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio22FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio22FieldOdMask)
	}
}

const (
	RegisterGpio22FieldIsoShift = 8
	RegisterGpio22FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio22Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio22FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio22Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio22FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio22FieldIsoMask)
	}
}

type RegisterGpio23Type uint32

func (r *RegisterGpio23Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio23Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio23Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio23Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio23Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio23FieldSlewfastShift = 0
	RegisterGpio23FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio23Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio23FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio23Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio23FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio23FieldSlewfastMask)
	}
}

const (
	RegisterGpio23FieldSchmittShift = 1
	RegisterGpio23FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio23Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio23FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio23Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio23FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio23FieldSchmittMask)
	}
}

const (
	RegisterGpio23FieldPdeShift = 2
	RegisterGpio23FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio23Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio23FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio23Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio23FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio23FieldPdeMask)
	}
}

const (
	RegisterGpio23FieldPueShift = 3
	RegisterGpio23FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio23Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio23FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio23Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio23FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio23FieldPueMask)
	}
}

type RegisterGpio23FieldDriveEnumType uint8

const (
	RegisterGpio23FieldDriveEnum2ma  RegisterGpio23FieldDriveEnumType = 0x0
	RegisterGpio23FieldDriveEnum4ma  RegisterGpio23FieldDriveEnumType = 0x1
	RegisterGpio23FieldDriveEnum8ma  RegisterGpio23FieldDriveEnumType = 0x2
	RegisterGpio23FieldDriveEnum12ma RegisterGpio23FieldDriveEnumType = 0x3

	RegisterGpio23FieldDriveShift = 4
	RegisterGpio23FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio23Type) GetDrive() RegisterGpio23FieldDriveEnumType {
	return RegisterGpio23FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio23FieldDriveMask) >> RegisterGpio23FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio23Type) SetDrive(value RegisterGpio23FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio23FieldDriveMask)|(uint32(value)<<RegisterGpio23FieldDriveShift))
}

const (
	RegisterGpio23FieldIeShift = 6
	RegisterGpio23FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio23Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio23FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio23Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio23FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio23FieldIeMask)
	}
}

const (
	RegisterGpio23FieldOdShift = 7
	RegisterGpio23FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio23Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio23FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio23Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio23FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio23FieldOdMask)
	}
}

const (
	RegisterGpio23FieldIsoShift = 8
	RegisterGpio23FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio23Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio23FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio23Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio23FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio23FieldIsoMask)
	}
}

type RegisterGpio24Type uint32

func (r *RegisterGpio24Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio24Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio24Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio24Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio24Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio24FieldSlewfastShift = 0
	RegisterGpio24FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio24Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio24FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio24Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio24FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio24FieldSlewfastMask)
	}
}

const (
	RegisterGpio24FieldSchmittShift = 1
	RegisterGpio24FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio24Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio24FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio24Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio24FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio24FieldSchmittMask)
	}
}

const (
	RegisterGpio24FieldPdeShift = 2
	RegisterGpio24FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio24Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio24FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio24Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio24FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio24FieldPdeMask)
	}
}

const (
	RegisterGpio24FieldPueShift = 3
	RegisterGpio24FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio24Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio24FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio24Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio24FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio24FieldPueMask)
	}
}

type RegisterGpio24FieldDriveEnumType uint8

const (
	RegisterGpio24FieldDriveEnum2ma  RegisterGpio24FieldDriveEnumType = 0x0
	RegisterGpio24FieldDriveEnum4ma  RegisterGpio24FieldDriveEnumType = 0x1
	RegisterGpio24FieldDriveEnum8ma  RegisterGpio24FieldDriveEnumType = 0x2
	RegisterGpio24FieldDriveEnum12ma RegisterGpio24FieldDriveEnumType = 0x3

	RegisterGpio24FieldDriveShift = 4
	RegisterGpio24FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio24Type) GetDrive() RegisterGpio24FieldDriveEnumType {
	return RegisterGpio24FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio24FieldDriveMask) >> RegisterGpio24FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio24Type) SetDrive(value RegisterGpio24FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio24FieldDriveMask)|(uint32(value)<<RegisterGpio24FieldDriveShift))
}

const (
	RegisterGpio24FieldIeShift = 6
	RegisterGpio24FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio24Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio24FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio24Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio24FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio24FieldIeMask)
	}
}

const (
	RegisterGpio24FieldOdShift = 7
	RegisterGpio24FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio24Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio24FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio24Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio24FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio24FieldOdMask)
	}
}

const (
	RegisterGpio24FieldIsoShift = 8
	RegisterGpio24FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio24Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio24FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio24Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio24FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio24FieldIsoMask)
	}
}

type RegisterGpio25Type uint32

func (r *RegisterGpio25Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio25Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio25Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio25Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio25Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio25FieldSlewfastShift = 0
	RegisterGpio25FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio25Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio25FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio25Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio25FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio25FieldSlewfastMask)
	}
}

const (
	RegisterGpio25FieldSchmittShift = 1
	RegisterGpio25FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio25Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio25FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio25Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio25FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio25FieldSchmittMask)
	}
}

const (
	RegisterGpio25FieldPdeShift = 2
	RegisterGpio25FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio25Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio25FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio25Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio25FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio25FieldPdeMask)
	}
}

const (
	RegisterGpio25FieldPueShift = 3
	RegisterGpio25FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio25Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio25FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio25Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio25FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio25FieldPueMask)
	}
}

type RegisterGpio25FieldDriveEnumType uint8

const (
	RegisterGpio25FieldDriveEnum2ma  RegisterGpio25FieldDriveEnumType = 0x0
	RegisterGpio25FieldDriveEnum4ma  RegisterGpio25FieldDriveEnumType = 0x1
	RegisterGpio25FieldDriveEnum8ma  RegisterGpio25FieldDriveEnumType = 0x2
	RegisterGpio25FieldDriveEnum12ma RegisterGpio25FieldDriveEnumType = 0x3

	RegisterGpio25FieldDriveShift = 4
	RegisterGpio25FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio25Type) GetDrive() RegisterGpio25FieldDriveEnumType {
	return RegisterGpio25FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio25FieldDriveMask) >> RegisterGpio25FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio25Type) SetDrive(value RegisterGpio25FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio25FieldDriveMask)|(uint32(value)<<RegisterGpio25FieldDriveShift))
}

const (
	RegisterGpio25FieldIeShift = 6
	RegisterGpio25FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio25Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio25FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio25Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio25FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio25FieldIeMask)
	}
}

const (
	RegisterGpio25FieldOdShift = 7
	RegisterGpio25FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio25Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio25FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio25Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio25FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio25FieldOdMask)
	}
}

const (
	RegisterGpio25FieldIsoShift = 8
	RegisterGpio25FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio25Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio25FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio25Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio25FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio25FieldIsoMask)
	}
}

type RegisterGpio26Type uint32

func (r *RegisterGpio26Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio26Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio26Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio26Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio26Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio26FieldSlewfastShift = 0
	RegisterGpio26FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio26Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio26FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio26Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio26FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio26FieldSlewfastMask)
	}
}

const (
	RegisterGpio26FieldSchmittShift = 1
	RegisterGpio26FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio26Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio26FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio26Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio26FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio26FieldSchmittMask)
	}
}

const (
	RegisterGpio26FieldPdeShift = 2
	RegisterGpio26FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio26Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio26FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio26Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio26FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio26FieldPdeMask)
	}
}

const (
	RegisterGpio26FieldPueShift = 3
	RegisterGpio26FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio26Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio26FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio26Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio26FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio26FieldPueMask)
	}
}

type RegisterGpio26FieldDriveEnumType uint8

const (
	RegisterGpio26FieldDriveEnum2ma  RegisterGpio26FieldDriveEnumType = 0x0
	RegisterGpio26FieldDriveEnum4ma  RegisterGpio26FieldDriveEnumType = 0x1
	RegisterGpio26FieldDriveEnum8ma  RegisterGpio26FieldDriveEnumType = 0x2
	RegisterGpio26FieldDriveEnum12ma RegisterGpio26FieldDriveEnumType = 0x3

	RegisterGpio26FieldDriveShift = 4
	RegisterGpio26FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio26Type) GetDrive() RegisterGpio26FieldDriveEnumType {
	return RegisterGpio26FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio26FieldDriveMask) >> RegisterGpio26FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio26Type) SetDrive(value RegisterGpio26FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio26FieldDriveMask)|(uint32(value)<<RegisterGpio26FieldDriveShift))
}

const (
	RegisterGpio26FieldIeShift = 6
	RegisterGpio26FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio26Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio26FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio26Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio26FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio26FieldIeMask)
	}
}

const (
	RegisterGpio26FieldOdShift = 7
	RegisterGpio26FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio26Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio26FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio26Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio26FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio26FieldOdMask)
	}
}

const (
	RegisterGpio26FieldIsoShift = 8
	RegisterGpio26FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio26Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio26FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio26Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio26FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio26FieldIsoMask)
	}
}

type RegisterGpio27Type uint32

func (r *RegisterGpio27Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio27Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio27Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio27Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio27Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio27FieldSlewfastShift = 0
	RegisterGpio27FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio27Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio27FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio27Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio27FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio27FieldSlewfastMask)
	}
}

const (
	RegisterGpio27FieldSchmittShift = 1
	RegisterGpio27FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio27Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio27FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio27Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio27FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio27FieldSchmittMask)
	}
}

const (
	RegisterGpio27FieldPdeShift = 2
	RegisterGpio27FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio27Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio27FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio27Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio27FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio27FieldPdeMask)
	}
}

const (
	RegisterGpio27FieldPueShift = 3
	RegisterGpio27FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio27Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio27FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio27Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio27FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio27FieldPueMask)
	}
}

type RegisterGpio27FieldDriveEnumType uint8

const (
	RegisterGpio27FieldDriveEnum2ma  RegisterGpio27FieldDriveEnumType = 0x0
	RegisterGpio27FieldDriveEnum4ma  RegisterGpio27FieldDriveEnumType = 0x1
	RegisterGpio27FieldDriveEnum8ma  RegisterGpio27FieldDriveEnumType = 0x2
	RegisterGpio27FieldDriveEnum12ma RegisterGpio27FieldDriveEnumType = 0x3

	RegisterGpio27FieldDriveShift = 4
	RegisterGpio27FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio27Type) GetDrive() RegisterGpio27FieldDriveEnumType {
	return RegisterGpio27FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio27FieldDriveMask) >> RegisterGpio27FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio27Type) SetDrive(value RegisterGpio27FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio27FieldDriveMask)|(uint32(value)<<RegisterGpio27FieldDriveShift))
}

const (
	RegisterGpio27FieldIeShift = 6
	RegisterGpio27FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio27Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio27FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio27Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio27FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio27FieldIeMask)
	}
}

const (
	RegisterGpio27FieldOdShift = 7
	RegisterGpio27FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio27Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio27FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio27Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio27FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio27FieldOdMask)
	}
}

const (
	RegisterGpio27FieldIsoShift = 8
	RegisterGpio27FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio27Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio27FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio27Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio27FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio27FieldIsoMask)
	}
}

type RegisterGpio28Type uint32

func (r *RegisterGpio28Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio28Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio28Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio28Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio28Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio28FieldSlewfastShift = 0
	RegisterGpio28FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio28Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio28FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio28Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio28FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio28FieldSlewfastMask)
	}
}

const (
	RegisterGpio28FieldSchmittShift = 1
	RegisterGpio28FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio28Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio28FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio28Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio28FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio28FieldSchmittMask)
	}
}

const (
	RegisterGpio28FieldPdeShift = 2
	RegisterGpio28FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio28Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio28FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio28Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio28FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio28FieldPdeMask)
	}
}

const (
	RegisterGpio28FieldPueShift = 3
	RegisterGpio28FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio28Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio28FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio28Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio28FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio28FieldPueMask)
	}
}

type RegisterGpio28FieldDriveEnumType uint8

const (
	RegisterGpio28FieldDriveEnum2ma  RegisterGpio28FieldDriveEnumType = 0x0
	RegisterGpio28FieldDriveEnum4ma  RegisterGpio28FieldDriveEnumType = 0x1
	RegisterGpio28FieldDriveEnum8ma  RegisterGpio28FieldDriveEnumType = 0x2
	RegisterGpio28FieldDriveEnum12ma RegisterGpio28FieldDriveEnumType = 0x3

	RegisterGpio28FieldDriveShift = 4
	RegisterGpio28FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio28Type) GetDrive() RegisterGpio28FieldDriveEnumType {
	return RegisterGpio28FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio28FieldDriveMask) >> RegisterGpio28FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio28Type) SetDrive(value RegisterGpio28FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio28FieldDriveMask)|(uint32(value)<<RegisterGpio28FieldDriveShift))
}

const (
	RegisterGpio28FieldIeShift = 6
	RegisterGpio28FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio28Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio28FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio28Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio28FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio28FieldIeMask)
	}
}

const (
	RegisterGpio28FieldOdShift = 7
	RegisterGpio28FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio28Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio28FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio28Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio28FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio28FieldOdMask)
	}
}

const (
	RegisterGpio28FieldIsoShift = 8
	RegisterGpio28FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio28Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio28FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio28Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio28FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio28FieldIsoMask)
	}
}

type RegisterGpio29Type uint32

func (r *RegisterGpio29Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio29Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio29Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio29Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio29Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio29FieldSlewfastShift = 0
	RegisterGpio29FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio29Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio29FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio29Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio29FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio29FieldSlewfastMask)
	}
}

const (
	RegisterGpio29FieldSchmittShift = 1
	RegisterGpio29FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio29Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio29FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio29Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio29FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio29FieldSchmittMask)
	}
}

const (
	RegisterGpio29FieldPdeShift = 2
	RegisterGpio29FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio29Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio29FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio29Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio29FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio29FieldPdeMask)
	}
}

const (
	RegisterGpio29FieldPueShift = 3
	RegisterGpio29FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio29Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio29FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio29Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio29FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio29FieldPueMask)
	}
}

type RegisterGpio29FieldDriveEnumType uint8

const (
	RegisterGpio29FieldDriveEnum2ma  RegisterGpio29FieldDriveEnumType = 0x0
	RegisterGpio29FieldDriveEnum4ma  RegisterGpio29FieldDriveEnumType = 0x1
	RegisterGpio29FieldDriveEnum8ma  RegisterGpio29FieldDriveEnumType = 0x2
	RegisterGpio29FieldDriveEnum12ma RegisterGpio29FieldDriveEnumType = 0x3

	RegisterGpio29FieldDriveShift = 4
	RegisterGpio29FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio29Type) GetDrive() RegisterGpio29FieldDriveEnumType {
	return RegisterGpio29FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio29FieldDriveMask) >> RegisterGpio29FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio29Type) SetDrive(value RegisterGpio29FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio29FieldDriveMask)|(uint32(value)<<RegisterGpio29FieldDriveShift))
}

const (
	RegisterGpio29FieldIeShift = 6
	RegisterGpio29FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio29Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio29FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio29Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio29FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio29FieldIeMask)
	}
}

const (
	RegisterGpio29FieldOdShift = 7
	RegisterGpio29FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio29Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio29FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio29Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio29FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio29FieldOdMask)
	}
}

const (
	RegisterGpio29FieldIsoShift = 8
	RegisterGpio29FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio29Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio29FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio29Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio29FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio29FieldIsoMask)
	}
}

type RegisterGpio30Type uint32

func (r *RegisterGpio30Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio30Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio30Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio30Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio30Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio30FieldSlewfastShift = 0
	RegisterGpio30FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio30Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio30FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio30Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio30FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio30FieldSlewfastMask)
	}
}

const (
	RegisterGpio30FieldSchmittShift = 1
	RegisterGpio30FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio30Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio30FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio30Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio30FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio30FieldSchmittMask)
	}
}

const (
	RegisterGpio30FieldPdeShift = 2
	RegisterGpio30FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio30Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio30FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio30Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio30FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio30FieldPdeMask)
	}
}

const (
	RegisterGpio30FieldPueShift = 3
	RegisterGpio30FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio30Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio30FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio30Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio30FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio30FieldPueMask)
	}
}

type RegisterGpio30FieldDriveEnumType uint8

const (
	RegisterGpio30FieldDriveEnum2ma  RegisterGpio30FieldDriveEnumType = 0x0
	RegisterGpio30FieldDriveEnum4ma  RegisterGpio30FieldDriveEnumType = 0x1
	RegisterGpio30FieldDriveEnum8ma  RegisterGpio30FieldDriveEnumType = 0x2
	RegisterGpio30FieldDriveEnum12ma RegisterGpio30FieldDriveEnumType = 0x3

	RegisterGpio30FieldDriveShift = 4
	RegisterGpio30FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio30Type) GetDrive() RegisterGpio30FieldDriveEnumType {
	return RegisterGpio30FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio30FieldDriveMask) >> RegisterGpio30FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio30Type) SetDrive(value RegisterGpio30FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio30FieldDriveMask)|(uint32(value)<<RegisterGpio30FieldDriveShift))
}

const (
	RegisterGpio30FieldIeShift = 6
	RegisterGpio30FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio30Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio30FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio30Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio30FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio30FieldIeMask)
	}
}

const (
	RegisterGpio30FieldOdShift = 7
	RegisterGpio30FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio30Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio30FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio30Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio30FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio30FieldOdMask)
	}
}

const (
	RegisterGpio30FieldIsoShift = 8
	RegisterGpio30FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio30Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio30FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio30Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio30FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio30FieldIsoMask)
	}
}

type RegisterGpio31Type uint32

func (r *RegisterGpio31Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio31Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio31Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio31Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio31Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio31FieldSlewfastShift = 0
	RegisterGpio31FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio31Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio31FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio31Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio31FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio31FieldSlewfastMask)
	}
}

const (
	RegisterGpio31FieldSchmittShift = 1
	RegisterGpio31FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio31Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio31FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio31Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio31FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio31FieldSchmittMask)
	}
}

const (
	RegisterGpio31FieldPdeShift = 2
	RegisterGpio31FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio31Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio31FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio31Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio31FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio31FieldPdeMask)
	}
}

const (
	RegisterGpio31FieldPueShift = 3
	RegisterGpio31FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio31Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio31FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio31Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio31FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio31FieldPueMask)
	}
}

type RegisterGpio31FieldDriveEnumType uint8

const (
	RegisterGpio31FieldDriveEnum2ma  RegisterGpio31FieldDriveEnumType = 0x0
	RegisterGpio31FieldDriveEnum4ma  RegisterGpio31FieldDriveEnumType = 0x1
	RegisterGpio31FieldDriveEnum8ma  RegisterGpio31FieldDriveEnumType = 0x2
	RegisterGpio31FieldDriveEnum12ma RegisterGpio31FieldDriveEnumType = 0x3

	RegisterGpio31FieldDriveShift = 4
	RegisterGpio31FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio31Type) GetDrive() RegisterGpio31FieldDriveEnumType {
	return RegisterGpio31FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio31FieldDriveMask) >> RegisterGpio31FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio31Type) SetDrive(value RegisterGpio31FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio31FieldDriveMask)|(uint32(value)<<RegisterGpio31FieldDriveShift))
}

const (
	RegisterGpio31FieldIeShift = 6
	RegisterGpio31FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio31Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio31FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio31Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio31FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio31FieldIeMask)
	}
}

const (
	RegisterGpio31FieldOdShift = 7
	RegisterGpio31FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio31Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio31FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio31Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio31FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio31FieldOdMask)
	}
}

const (
	RegisterGpio31FieldIsoShift = 8
	RegisterGpio31FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio31Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio31FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio31Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio31FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio31FieldIsoMask)
	}
}

type RegisterGpio32Type uint32

func (r *RegisterGpio32Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio32Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio32Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio32Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio32Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio32FieldSlewfastShift = 0
	RegisterGpio32FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio32Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio32FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio32Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio32FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio32FieldSlewfastMask)
	}
}

const (
	RegisterGpio32FieldSchmittShift = 1
	RegisterGpio32FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio32Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio32FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio32Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio32FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio32FieldSchmittMask)
	}
}

const (
	RegisterGpio32FieldPdeShift = 2
	RegisterGpio32FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio32Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio32FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio32Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio32FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio32FieldPdeMask)
	}
}

const (
	RegisterGpio32FieldPueShift = 3
	RegisterGpio32FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio32Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio32FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio32Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio32FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio32FieldPueMask)
	}
}

type RegisterGpio32FieldDriveEnumType uint8

const (
	RegisterGpio32FieldDriveEnum2ma  RegisterGpio32FieldDriveEnumType = 0x0
	RegisterGpio32FieldDriveEnum4ma  RegisterGpio32FieldDriveEnumType = 0x1
	RegisterGpio32FieldDriveEnum8ma  RegisterGpio32FieldDriveEnumType = 0x2
	RegisterGpio32FieldDriveEnum12ma RegisterGpio32FieldDriveEnumType = 0x3

	RegisterGpio32FieldDriveShift = 4
	RegisterGpio32FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio32Type) GetDrive() RegisterGpio32FieldDriveEnumType {
	return RegisterGpio32FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio32FieldDriveMask) >> RegisterGpio32FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio32Type) SetDrive(value RegisterGpio32FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio32FieldDriveMask)|(uint32(value)<<RegisterGpio32FieldDriveShift))
}

const (
	RegisterGpio32FieldIeShift = 6
	RegisterGpio32FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio32Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio32FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio32Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio32FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio32FieldIeMask)
	}
}

const (
	RegisterGpio32FieldOdShift = 7
	RegisterGpio32FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio32Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio32FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio32Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio32FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio32FieldOdMask)
	}
}

const (
	RegisterGpio32FieldIsoShift = 8
	RegisterGpio32FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio32Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio32FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio32Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio32FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio32FieldIsoMask)
	}
}

type RegisterGpio33Type uint32

func (r *RegisterGpio33Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio33Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio33Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio33Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio33Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio33FieldSlewfastShift = 0
	RegisterGpio33FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio33Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio33FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio33Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio33FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio33FieldSlewfastMask)
	}
}

const (
	RegisterGpio33FieldSchmittShift = 1
	RegisterGpio33FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio33Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio33FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio33Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio33FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio33FieldSchmittMask)
	}
}

const (
	RegisterGpio33FieldPdeShift = 2
	RegisterGpio33FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio33Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio33FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio33Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio33FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio33FieldPdeMask)
	}
}

const (
	RegisterGpio33FieldPueShift = 3
	RegisterGpio33FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio33Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio33FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio33Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio33FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio33FieldPueMask)
	}
}

type RegisterGpio33FieldDriveEnumType uint8

const (
	RegisterGpio33FieldDriveEnum2ma  RegisterGpio33FieldDriveEnumType = 0x0
	RegisterGpio33FieldDriveEnum4ma  RegisterGpio33FieldDriveEnumType = 0x1
	RegisterGpio33FieldDriveEnum8ma  RegisterGpio33FieldDriveEnumType = 0x2
	RegisterGpio33FieldDriveEnum12ma RegisterGpio33FieldDriveEnumType = 0x3

	RegisterGpio33FieldDriveShift = 4
	RegisterGpio33FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio33Type) GetDrive() RegisterGpio33FieldDriveEnumType {
	return RegisterGpio33FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio33FieldDriveMask) >> RegisterGpio33FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio33Type) SetDrive(value RegisterGpio33FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio33FieldDriveMask)|(uint32(value)<<RegisterGpio33FieldDriveShift))
}

const (
	RegisterGpio33FieldIeShift = 6
	RegisterGpio33FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio33Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio33FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio33Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio33FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio33FieldIeMask)
	}
}

const (
	RegisterGpio33FieldOdShift = 7
	RegisterGpio33FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio33Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio33FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio33Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio33FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio33FieldOdMask)
	}
}

const (
	RegisterGpio33FieldIsoShift = 8
	RegisterGpio33FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio33Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio33FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio33Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio33FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio33FieldIsoMask)
	}
}

type RegisterGpio34Type uint32

func (r *RegisterGpio34Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio34Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio34Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio34Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio34Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio34FieldSlewfastShift = 0
	RegisterGpio34FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio34Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio34FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio34Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio34FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio34FieldSlewfastMask)
	}
}

const (
	RegisterGpio34FieldSchmittShift = 1
	RegisterGpio34FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio34Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio34FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio34Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio34FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio34FieldSchmittMask)
	}
}

const (
	RegisterGpio34FieldPdeShift = 2
	RegisterGpio34FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio34Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio34FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio34Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio34FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio34FieldPdeMask)
	}
}

const (
	RegisterGpio34FieldPueShift = 3
	RegisterGpio34FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio34Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio34FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio34Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio34FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio34FieldPueMask)
	}
}

type RegisterGpio34FieldDriveEnumType uint8

const (
	RegisterGpio34FieldDriveEnum2ma  RegisterGpio34FieldDriveEnumType = 0x0
	RegisterGpio34FieldDriveEnum4ma  RegisterGpio34FieldDriveEnumType = 0x1
	RegisterGpio34FieldDriveEnum8ma  RegisterGpio34FieldDriveEnumType = 0x2
	RegisterGpio34FieldDriveEnum12ma RegisterGpio34FieldDriveEnumType = 0x3

	RegisterGpio34FieldDriveShift = 4
	RegisterGpio34FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio34Type) GetDrive() RegisterGpio34FieldDriveEnumType {
	return RegisterGpio34FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio34FieldDriveMask) >> RegisterGpio34FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio34Type) SetDrive(value RegisterGpio34FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio34FieldDriveMask)|(uint32(value)<<RegisterGpio34FieldDriveShift))
}

const (
	RegisterGpio34FieldIeShift = 6
	RegisterGpio34FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio34Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio34FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio34Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio34FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio34FieldIeMask)
	}
}

const (
	RegisterGpio34FieldOdShift = 7
	RegisterGpio34FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio34Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio34FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio34Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio34FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio34FieldOdMask)
	}
}

const (
	RegisterGpio34FieldIsoShift = 8
	RegisterGpio34FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio34Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio34FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio34Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio34FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio34FieldIsoMask)
	}
}

type RegisterGpio35Type uint32

func (r *RegisterGpio35Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio35Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio35Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio35Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio35Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio35FieldSlewfastShift = 0
	RegisterGpio35FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio35Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio35FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio35Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio35FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio35FieldSlewfastMask)
	}
}

const (
	RegisterGpio35FieldSchmittShift = 1
	RegisterGpio35FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio35Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio35FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio35Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio35FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio35FieldSchmittMask)
	}
}

const (
	RegisterGpio35FieldPdeShift = 2
	RegisterGpio35FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio35Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio35FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio35Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio35FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio35FieldPdeMask)
	}
}

const (
	RegisterGpio35FieldPueShift = 3
	RegisterGpio35FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio35Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio35FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio35Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio35FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio35FieldPueMask)
	}
}

type RegisterGpio35FieldDriveEnumType uint8

const (
	RegisterGpio35FieldDriveEnum2ma  RegisterGpio35FieldDriveEnumType = 0x0
	RegisterGpio35FieldDriveEnum4ma  RegisterGpio35FieldDriveEnumType = 0x1
	RegisterGpio35FieldDriveEnum8ma  RegisterGpio35FieldDriveEnumType = 0x2
	RegisterGpio35FieldDriveEnum12ma RegisterGpio35FieldDriveEnumType = 0x3

	RegisterGpio35FieldDriveShift = 4
	RegisterGpio35FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio35Type) GetDrive() RegisterGpio35FieldDriveEnumType {
	return RegisterGpio35FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio35FieldDriveMask) >> RegisterGpio35FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio35Type) SetDrive(value RegisterGpio35FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio35FieldDriveMask)|(uint32(value)<<RegisterGpio35FieldDriveShift))
}

const (
	RegisterGpio35FieldIeShift = 6
	RegisterGpio35FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio35Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio35FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio35Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio35FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio35FieldIeMask)
	}
}

const (
	RegisterGpio35FieldOdShift = 7
	RegisterGpio35FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio35Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio35FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio35Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio35FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio35FieldOdMask)
	}
}

const (
	RegisterGpio35FieldIsoShift = 8
	RegisterGpio35FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio35Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio35FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio35Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio35FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio35FieldIsoMask)
	}
}

type RegisterGpio36Type uint32

func (r *RegisterGpio36Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio36Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio36Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio36Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio36Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio36FieldSlewfastShift = 0
	RegisterGpio36FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio36Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio36FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio36Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio36FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio36FieldSlewfastMask)
	}
}

const (
	RegisterGpio36FieldSchmittShift = 1
	RegisterGpio36FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio36Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio36FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio36Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio36FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio36FieldSchmittMask)
	}
}

const (
	RegisterGpio36FieldPdeShift = 2
	RegisterGpio36FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio36Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio36FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio36Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio36FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio36FieldPdeMask)
	}
}

const (
	RegisterGpio36FieldPueShift = 3
	RegisterGpio36FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio36Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio36FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio36Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio36FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio36FieldPueMask)
	}
}

type RegisterGpio36FieldDriveEnumType uint8

const (
	RegisterGpio36FieldDriveEnum2ma  RegisterGpio36FieldDriveEnumType = 0x0
	RegisterGpio36FieldDriveEnum4ma  RegisterGpio36FieldDriveEnumType = 0x1
	RegisterGpio36FieldDriveEnum8ma  RegisterGpio36FieldDriveEnumType = 0x2
	RegisterGpio36FieldDriveEnum12ma RegisterGpio36FieldDriveEnumType = 0x3

	RegisterGpio36FieldDriveShift = 4
	RegisterGpio36FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio36Type) GetDrive() RegisterGpio36FieldDriveEnumType {
	return RegisterGpio36FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio36FieldDriveMask) >> RegisterGpio36FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio36Type) SetDrive(value RegisterGpio36FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio36FieldDriveMask)|(uint32(value)<<RegisterGpio36FieldDriveShift))
}

const (
	RegisterGpio36FieldIeShift = 6
	RegisterGpio36FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio36Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio36FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio36Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio36FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio36FieldIeMask)
	}
}

const (
	RegisterGpio36FieldOdShift = 7
	RegisterGpio36FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio36Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio36FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio36Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio36FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio36FieldOdMask)
	}
}

const (
	RegisterGpio36FieldIsoShift = 8
	RegisterGpio36FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio36Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio36FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio36Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio36FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio36FieldIsoMask)
	}
}

type RegisterGpio37Type uint32

func (r *RegisterGpio37Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio37Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio37Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio37Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio37Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio37FieldSlewfastShift = 0
	RegisterGpio37FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio37Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio37FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio37Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio37FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio37FieldSlewfastMask)
	}
}

const (
	RegisterGpio37FieldSchmittShift = 1
	RegisterGpio37FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio37Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio37FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio37Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio37FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio37FieldSchmittMask)
	}
}

const (
	RegisterGpio37FieldPdeShift = 2
	RegisterGpio37FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio37Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio37FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio37Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio37FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio37FieldPdeMask)
	}
}

const (
	RegisterGpio37FieldPueShift = 3
	RegisterGpio37FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio37Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio37FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio37Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio37FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio37FieldPueMask)
	}
}

type RegisterGpio37FieldDriveEnumType uint8

const (
	RegisterGpio37FieldDriveEnum2ma  RegisterGpio37FieldDriveEnumType = 0x0
	RegisterGpio37FieldDriveEnum4ma  RegisterGpio37FieldDriveEnumType = 0x1
	RegisterGpio37FieldDriveEnum8ma  RegisterGpio37FieldDriveEnumType = 0x2
	RegisterGpio37FieldDriveEnum12ma RegisterGpio37FieldDriveEnumType = 0x3

	RegisterGpio37FieldDriveShift = 4
	RegisterGpio37FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio37Type) GetDrive() RegisterGpio37FieldDriveEnumType {
	return RegisterGpio37FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio37FieldDriveMask) >> RegisterGpio37FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio37Type) SetDrive(value RegisterGpio37FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio37FieldDriveMask)|(uint32(value)<<RegisterGpio37FieldDriveShift))
}

const (
	RegisterGpio37FieldIeShift = 6
	RegisterGpio37FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio37Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio37FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio37Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio37FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio37FieldIeMask)
	}
}

const (
	RegisterGpio37FieldOdShift = 7
	RegisterGpio37FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio37Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio37FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio37Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio37FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio37FieldOdMask)
	}
}

const (
	RegisterGpio37FieldIsoShift = 8
	RegisterGpio37FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio37Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio37FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio37Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio37FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio37FieldIsoMask)
	}
}

type RegisterGpio38Type uint32

func (r *RegisterGpio38Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio38Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio38Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio38Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio38Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio38FieldSlewfastShift = 0
	RegisterGpio38FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio38Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio38FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio38Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio38FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio38FieldSlewfastMask)
	}
}

const (
	RegisterGpio38FieldSchmittShift = 1
	RegisterGpio38FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio38Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio38FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio38Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio38FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio38FieldSchmittMask)
	}
}

const (
	RegisterGpio38FieldPdeShift = 2
	RegisterGpio38FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio38Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio38FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio38Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio38FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio38FieldPdeMask)
	}
}

const (
	RegisterGpio38FieldPueShift = 3
	RegisterGpio38FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio38Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio38FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio38Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio38FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio38FieldPueMask)
	}
}

type RegisterGpio38FieldDriveEnumType uint8

const (
	RegisterGpio38FieldDriveEnum2ma  RegisterGpio38FieldDriveEnumType = 0x0
	RegisterGpio38FieldDriveEnum4ma  RegisterGpio38FieldDriveEnumType = 0x1
	RegisterGpio38FieldDriveEnum8ma  RegisterGpio38FieldDriveEnumType = 0x2
	RegisterGpio38FieldDriveEnum12ma RegisterGpio38FieldDriveEnumType = 0x3

	RegisterGpio38FieldDriveShift = 4
	RegisterGpio38FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio38Type) GetDrive() RegisterGpio38FieldDriveEnumType {
	return RegisterGpio38FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio38FieldDriveMask) >> RegisterGpio38FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio38Type) SetDrive(value RegisterGpio38FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio38FieldDriveMask)|(uint32(value)<<RegisterGpio38FieldDriveShift))
}

const (
	RegisterGpio38FieldIeShift = 6
	RegisterGpio38FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio38Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio38FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio38Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio38FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio38FieldIeMask)
	}
}

const (
	RegisterGpio38FieldOdShift = 7
	RegisterGpio38FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio38Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio38FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio38Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio38FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio38FieldOdMask)
	}
}

const (
	RegisterGpio38FieldIsoShift = 8
	RegisterGpio38FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio38Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio38FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio38Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio38FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio38FieldIsoMask)
	}
}

type RegisterGpio39Type uint32

func (r *RegisterGpio39Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio39Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio39Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio39Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio39Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio39FieldSlewfastShift = 0
	RegisterGpio39FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio39Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio39FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio39Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio39FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio39FieldSlewfastMask)
	}
}

const (
	RegisterGpio39FieldSchmittShift = 1
	RegisterGpio39FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio39Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio39FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio39Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio39FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio39FieldSchmittMask)
	}
}

const (
	RegisterGpio39FieldPdeShift = 2
	RegisterGpio39FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio39Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio39FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio39Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio39FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio39FieldPdeMask)
	}
}

const (
	RegisterGpio39FieldPueShift = 3
	RegisterGpio39FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio39Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio39FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio39Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio39FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio39FieldPueMask)
	}
}

type RegisterGpio39FieldDriveEnumType uint8

const (
	RegisterGpio39FieldDriveEnum2ma  RegisterGpio39FieldDriveEnumType = 0x0
	RegisterGpio39FieldDriveEnum4ma  RegisterGpio39FieldDriveEnumType = 0x1
	RegisterGpio39FieldDriveEnum8ma  RegisterGpio39FieldDriveEnumType = 0x2
	RegisterGpio39FieldDriveEnum12ma RegisterGpio39FieldDriveEnumType = 0x3

	RegisterGpio39FieldDriveShift = 4
	RegisterGpio39FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio39Type) GetDrive() RegisterGpio39FieldDriveEnumType {
	return RegisterGpio39FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio39FieldDriveMask) >> RegisterGpio39FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio39Type) SetDrive(value RegisterGpio39FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio39FieldDriveMask)|(uint32(value)<<RegisterGpio39FieldDriveShift))
}

const (
	RegisterGpio39FieldIeShift = 6
	RegisterGpio39FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio39Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio39FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio39Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio39FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio39FieldIeMask)
	}
}

const (
	RegisterGpio39FieldOdShift = 7
	RegisterGpio39FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio39Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio39FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio39Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio39FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio39FieldOdMask)
	}
}

const (
	RegisterGpio39FieldIsoShift = 8
	RegisterGpio39FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio39Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio39FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio39Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio39FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio39FieldIsoMask)
	}
}

type RegisterGpio40Type uint32

func (r *RegisterGpio40Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio40Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio40Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio40Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio40Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio40FieldSlewfastShift = 0
	RegisterGpio40FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio40Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio40FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio40Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio40FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio40FieldSlewfastMask)
	}
}

const (
	RegisterGpio40FieldSchmittShift = 1
	RegisterGpio40FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio40Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio40FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio40Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio40FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio40FieldSchmittMask)
	}
}

const (
	RegisterGpio40FieldPdeShift = 2
	RegisterGpio40FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio40Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio40FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio40Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio40FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio40FieldPdeMask)
	}
}

const (
	RegisterGpio40FieldPueShift = 3
	RegisterGpio40FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio40Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio40FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio40Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio40FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio40FieldPueMask)
	}
}

type RegisterGpio40FieldDriveEnumType uint8

const (
	RegisterGpio40FieldDriveEnum2ma  RegisterGpio40FieldDriveEnumType = 0x0
	RegisterGpio40FieldDriveEnum4ma  RegisterGpio40FieldDriveEnumType = 0x1
	RegisterGpio40FieldDriveEnum8ma  RegisterGpio40FieldDriveEnumType = 0x2
	RegisterGpio40FieldDriveEnum12ma RegisterGpio40FieldDriveEnumType = 0x3

	RegisterGpio40FieldDriveShift = 4
	RegisterGpio40FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio40Type) GetDrive() RegisterGpio40FieldDriveEnumType {
	return RegisterGpio40FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio40FieldDriveMask) >> RegisterGpio40FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio40Type) SetDrive(value RegisterGpio40FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio40FieldDriveMask)|(uint32(value)<<RegisterGpio40FieldDriveShift))
}

const (
	RegisterGpio40FieldIeShift = 6
	RegisterGpio40FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio40Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio40FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio40Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio40FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio40FieldIeMask)
	}
}

const (
	RegisterGpio40FieldOdShift = 7
	RegisterGpio40FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio40Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio40FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio40Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio40FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio40FieldOdMask)
	}
}

const (
	RegisterGpio40FieldIsoShift = 8
	RegisterGpio40FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio40Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio40FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio40Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio40FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio40FieldIsoMask)
	}
}

type RegisterGpio41Type uint32

func (r *RegisterGpio41Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio41Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio41Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio41Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio41Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio41FieldSlewfastShift = 0
	RegisterGpio41FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio41Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio41FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio41Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio41FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio41FieldSlewfastMask)
	}
}

const (
	RegisterGpio41FieldSchmittShift = 1
	RegisterGpio41FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio41Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio41FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio41Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio41FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio41FieldSchmittMask)
	}
}

const (
	RegisterGpio41FieldPdeShift = 2
	RegisterGpio41FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio41Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio41FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio41Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio41FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio41FieldPdeMask)
	}
}

const (
	RegisterGpio41FieldPueShift = 3
	RegisterGpio41FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio41Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio41FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio41Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio41FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio41FieldPueMask)
	}
}

type RegisterGpio41FieldDriveEnumType uint8

const (
	RegisterGpio41FieldDriveEnum2ma  RegisterGpio41FieldDriveEnumType = 0x0
	RegisterGpio41FieldDriveEnum4ma  RegisterGpio41FieldDriveEnumType = 0x1
	RegisterGpio41FieldDriveEnum8ma  RegisterGpio41FieldDriveEnumType = 0x2
	RegisterGpio41FieldDriveEnum12ma RegisterGpio41FieldDriveEnumType = 0x3

	RegisterGpio41FieldDriveShift = 4
	RegisterGpio41FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio41Type) GetDrive() RegisterGpio41FieldDriveEnumType {
	return RegisterGpio41FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio41FieldDriveMask) >> RegisterGpio41FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio41Type) SetDrive(value RegisterGpio41FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio41FieldDriveMask)|(uint32(value)<<RegisterGpio41FieldDriveShift))
}

const (
	RegisterGpio41FieldIeShift = 6
	RegisterGpio41FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio41Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio41FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio41Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio41FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio41FieldIeMask)
	}
}

const (
	RegisterGpio41FieldOdShift = 7
	RegisterGpio41FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio41Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio41FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio41Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio41FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio41FieldOdMask)
	}
}

const (
	RegisterGpio41FieldIsoShift = 8
	RegisterGpio41FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio41Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio41FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio41Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio41FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio41FieldIsoMask)
	}
}

type RegisterGpio42Type uint32

func (r *RegisterGpio42Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio42Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio42Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio42Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio42Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio42FieldSlewfastShift = 0
	RegisterGpio42FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio42Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio42FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio42Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio42FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio42FieldSlewfastMask)
	}
}

const (
	RegisterGpio42FieldSchmittShift = 1
	RegisterGpio42FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio42Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio42FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio42Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio42FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio42FieldSchmittMask)
	}
}

const (
	RegisterGpio42FieldPdeShift = 2
	RegisterGpio42FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio42Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio42FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio42Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio42FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio42FieldPdeMask)
	}
}

const (
	RegisterGpio42FieldPueShift = 3
	RegisterGpio42FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio42Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio42FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio42Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio42FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio42FieldPueMask)
	}
}

type RegisterGpio42FieldDriveEnumType uint8

const (
	RegisterGpio42FieldDriveEnum2ma  RegisterGpio42FieldDriveEnumType = 0x0
	RegisterGpio42FieldDriveEnum4ma  RegisterGpio42FieldDriveEnumType = 0x1
	RegisterGpio42FieldDriveEnum8ma  RegisterGpio42FieldDriveEnumType = 0x2
	RegisterGpio42FieldDriveEnum12ma RegisterGpio42FieldDriveEnumType = 0x3

	RegisterGpio42FieldDriveShift = 4
	RegisterGpio42FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio42Type) GetDrive() RegisterGpio42FieldDriveEnumType {
	return RegisterGpio42FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio42FieldDriveMask) >> RegisterGpio42FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio42Type) SetDrive(value RegisterGpio42FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio42FieldDriveMask)|(uint32(value)<<RegisterGpio42FieldDriveShift))
}

const (
	RegisterGpio42FieldIeShift = 6
	RegisterGpio42FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio42Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio42FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio42Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio42FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio42FieldIeMask)
	}
}

const (
	RegisterGpio42FieldOdShift = 7
	RegisterGpio42FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio42Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio42FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio42Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio42FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio42FieldOdMask)
	}
}

const (
	RegisterGpio42FieldIsoShift = 8
	RegisterGpio42FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio42Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio42FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio42Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio42FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio42FieldIsoMask)
	}
}

type RegisterGpio43Type uint32

func (r *RegisterGpio43Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio43Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio43Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio43Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio43Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio43FieldSlewfastShift = 0
	RegisterGpio43FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio43Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio43FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio43Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio43FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio43FieldSlewfastMask)
	}
}

const (
	RegisterGpio43FieldSchmittShift = 1
	RegisterGpio43FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio43Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio43FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio43Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio43FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio43FieldSchmittMask)
	}
}

const (
	RegisterGpio43FieldPdeShift = 2
	RegisterGpio43FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio43Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio43FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio43Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio43FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio43FieldPdeMask)
	}
}

const (
	RegisterGpio43FieldPueShift = 3
	RegisterGpio43FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio43Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio43FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio43Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio43FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio43FieldPueMask)
	}
}

type RegisterGpio43FieldDriveEnumType uint8

const (
	RegisterGpio43FieldDriveEnum2ma  RegisterGpio43FieldDriveEnumType = 0x0
	RegisterGpio43FieldDriveEnum4ma  RegisterGpio43FieldDriveEnumType = 0x1
	RegisterGpio43FieldDriveEnum8ma  RegisterGpio43FieldDriveEnumType = 0x2
	RegisterGpio43FieldDriveEnum12ma RegisterGpio43FieldDriveEnumType = 0x3

	RegisterGpio43FieldDriveShift = 4
	RegisterGpio43FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio43Type) GetDrive() RegisterGpio43FieldDriveEnumType {
	return RegisterGpio43FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio43FieldDriveMask) >> RegisterGpio43FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio43Type) SetDrive(value RegisterGpio43FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio43FieldDriveMask)|(uint32(value)<<RegisterGpio43FieldDriveShift))
}

const (
	RegisterGpio43FieldIeShift = 6
	RegisterGpio43FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio43Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio43FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio43Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio43FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio43FieldIeMask)
	}
}

const (
	RegisterGpio43FieldOdShift = 7
	RegisterGpio43FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio43Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio43FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio43Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio43FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio43FieldOdMask)
	}
}

const (
	RegisterGpio43FieldIsoShift = 8
	RegisterGpio43FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio43Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio43FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio43Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio43FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio43FieldIsoMask)
	}
}

type RegisterGpio44Type uint32

func (r *RegisterGpio44Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio44Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio44Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio44Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio44Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio44FieldSlewfastShift = 0
	RegisterGpio44FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio44Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio44FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio44Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio44FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio44FieldSlewfastMask)
	}
}

const (
	RegisterGpio44FieldSchmittShift = 1
	RegisterGpio44FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio44Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio44FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio44Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio44FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio44FieldSchmittMask)
	}
}

const (
	RegisterGpio44FieldPdeShift = 2
	RegisterGpio44FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio44Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio44FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio44Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio44FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio44FieldPdeMask)
	}
}

const (
	RegisterGpio44FieldPueShift = 3
	RegisterGpio44FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio44Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio44FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio44Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio44FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio44FieldPueMask)
	}
}

type RegisterGpio44FieldDriveEnumType uint8

const (
	RegisterGpio44FieldDriveEnum2ma  RegisterGpio44FieldDriveEnumType = 0x0
	RegisterGpio44FieldDriveEnum4ma  RegisterGpio44FieldDriveEnumType = 0x1
	RegisterGpio44FieldDriveEnum8ma  RegisterGpio44FieldDriveEnumType = 0x2
	RegisterGpio44FieldDriveEnum12ma RegisterGpio44FieldDriveEnumType = 0x3

	RegisterGpio44FieldDriveShift = 4
	RegisterGpio44FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio44Type) GetDrive() RegisterGpio44FieldDriveEnumType {
	return RegisterGpio44FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio44FieldDriveMask) >> RegisterGpio44FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio44Type) SetDrive(value RegisterGpio44FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio44FieldDriveMask)|(uint32(value)<<RegisterGpio44FieldDriveShift))
}

const (
	RegisterGpio44FieldIeShift = 6
	RegisterGpio44FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio44Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio44FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio44Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio44FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio44FieldIeMask)
	}
}

const (
	RegisterGpio44FieldOdShift = 7
	RegisterGpio44FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio44Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio44FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio44Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio44FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio44FieldOdMask)
	}
}

const (
	RegisterGpio44FieldIsoShift = 8
	RegisterGpio44FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio44Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio44FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio44Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio44FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio44FieldIsoMask)
	}
}

type RegisterGpio45Type uint32

func (r *RegisterGpio45Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio45Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio45Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio45Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio45Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio45FieldSlewfastShift = 0
	RegisterGpio45FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio45Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio45FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio45Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio45FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio45FieldSlewfastMask)
	}
}

const (
	RegisterGpio45FieldSchmittShift = 1
	RegisterGpio45FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio45Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio45FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio45Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio45FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio45FieldSchmittMask)
	}
}

const (
	RegisterGpio45FieldPdeShift = 2
	RegisterGpio45FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio45Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio45FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio45Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio45FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio45FieldPdeMask)
	}
}

const (
	RegisterGpio45FieldPueShift = 3
	RegisterGpio45FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio45Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio45FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio45Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio45FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio45FieldPueMask)
	}
}

type RegisterGpio45FieldDriveEnumType uint8

const (
	RegisterGpio45FieldDriveEnum2ma  RegisterGpio45FieldDriveEnumType = 0x0
	RegisterGpio45FieldDriveEnum4ma  RegisterGpio45FieldDriveEnumType = 0x1
	RegisterGpio45FieldDriveEnum8ma  RegisterGpio45FieldDriveEnumType = 0x2
	RegisterGpio45FieldDriveEnum12ma RegisterGpio45FieldDriveEnumType = 0x3

	RegisterGpio45FieldDriveShift = 4
	RegisterGpio45FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio45Type) GetDrive() RegisterGpio45FieldDriveEnumType {
	return RegisterGpio45FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio45FieldDriveMask) >> RegisterGpio45FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio45Type) SetDrive(value RegisterGpio45FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio45FieldDriveMask)|(uint32(value)<<RegisterGpio45FieldDriveShift))
}

const (
	RegisterGpio45FieldIeShift = 6
	RegisterGpio45FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio45Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio45FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio45Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio45FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio45FieldIeMask)
	}
}

const (
	RegisterGpio45FieldOdShift = 7
	RegisterGpio45FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio45Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio45FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio45Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio45FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio45FieldOdMask)
	}
}

const (
	RegisterGpio45FieldIsoShift = 8
	RegisterGpio45FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio45Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio45FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio45Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio45FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio45FieldIsoMask)
	}
}

type RegisterGpio46Type uint32

func (r *RegisterGpio46Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio46Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio46Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio46Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio46Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio46FieldSlewfastShift = 0
	RegisterGpio46FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio46Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio46FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio46Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio46FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio46FieldSlewfastMask)
	}
}

const (
	RegisterGpio46FieldSchmittShift = 1
	RegisterGpio46FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio46Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio46FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio46Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio46FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio46FieldSchmittMask)
	}
}

const (
	RegisterGpio46FieldPdeShift = 2
	RegisterGpio46FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio46Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio46FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio46Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio46FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio46FieldPdeMask)
	}
}

const (
	RegisterGpio46FieldPueShift = 3
	RegisterGpio46FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio46Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio46FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio46Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio46FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio46FieldPueMask)
	}
}

type RegisterGpio46FieldDriveEnumType uint8

const (
	RegisterGpio46FieldDriveEnum2ma  RegisterGpio46FieldDriveEnumType = 0x0
	RegisterGpio46FieldDriveEnum4ma  RegisterGpio46FieldDriveEnumType = 0x1
	RegisterGpio46FieldDriveEnum8ma  RegisterGpio46FieldDriveEnumType = 0x2
	RegisterGpio46FieldDriveEnum12ma RegisterGpio46FieldDriveEnumType = 0x3

	RegisterGpio46FieldDriveShift = 4
	RegisterGpio46FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio46Type) GetDrive() RegisterGpio46FieldDriveEnumType {
	return RegisterGpio46FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio46FieldDriveMask) >> RegisterGpio46FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio46Type) SetDrive(value RegisterGpio46FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio46FieldDriveMask)|(uint32(value)<<RegisterGpio46FieldDriveShift))
}

const (
	RegisterGpio46FieldIeShift = 6
	RegisterGpio46FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio46Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio46FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio46Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio46FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio46FieldIeMask)
	}
}

const (
	RegisterGpio46FieldOdShift = 7
	RegisterGpio46FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio46Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio46FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio46Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio46FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio46FieldOdMask)
	}
}

const (
	RegisterGpio46FieldIsoShift = 8
	RegisterGpio46FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio46Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio46FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio46Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio46FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio46FieldIsoMask)
	}
}

type RegisterGpio47Type uint32

func (r *RegisterGpio47Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpio47Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpio47Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpio47Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpio47Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpio47FieldSlewfastShift = 0
	RegisterGpio47FieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio47Type) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio47FieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterGpio47Type) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio47FieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio47FieldSlewfastMask)
	}
}

const (
	RegisterGpio47FieldSchmittShift = 1
	RegisterGpio47FieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterGpio47Type) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio47FieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterGpio47Type) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio47FieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio47FieldSchmittMask)
	}
}

const (
	RegisterGpio47FieldPdeShift = 2
	RegisterGpio47FieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterGpio47Type) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio47FieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterGpio47Type) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio47FieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio47FieldPdeMask)
	}
}

const (
	RegisterGpio47FieldPueShift = 3
	RegisterGpio47FieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterGpio47Type) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio47FieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterGpio47Type) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio47FieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio47FieldPueMask)
	}
}

type RegisterGpio47FieldDriveEnumType uint8

const (
	RegisterGpio47FieldDriveEnum2ma  RegisterGpio47FieldDriveEnumType = 0x0
	RegisterGpio47FieldDriveEnum4ma  RegisterGpio47FieldDriveEnumType = 0x1
	RegisterGpio47FieldDriveEnum8ma  RegisterGpio47FieldDriveEnumType = 0x2
	RegisterGpio47FieldDriveEnum12ma RegisterGpio47FieldDriveEnumType = 0x3

	RegisterGpio47FieldDriveShift = 4
	RegisterGpio47FieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterGpio47Type) GetDrive() RegisterGpio47FieldDriveEnumType {
	return RegisterGpio47FieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterGpio47FieldDriveMask) >> RegisterGpio47FieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterGpio47Type) SetDrive(value RegisterGpio47FieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpio47FieldDriveMask)|(uint32(value)<<RegisterGpio47FieldDriveShift))
}

const (
	RegisterGpio47FieldIeShift = 6
	RegisterGpio47FieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterGpio47Type) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio47FieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterGpio47Type) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio47FieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio47FieldIeMask)
	}
}

const (
	RegisterGpio47FieldOdShift = 7
	RegisterGpio47FieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio47Type) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio47FieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterGpio47Type) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio47FieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio47FieldOdMask)
	}
}

const (
	RegisterGpio47FieldIsoShift = 8
	RegisterGpio47FieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio47Type) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpio47FieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterGpio47Type) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpio47FieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpio47FieldIsoMask)
	}
}

type RegisterSwclkType uint32

func (r *RegisterSwclkType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwclkType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwclkType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwclkType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwclkType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSwclkFieldSlewfastShift = 0
	RegisterSwclkFieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterSwclkType) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwclkFieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterSwclkType) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwclkFieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwclkFieldSlewfastMask)
	}
}

const (
	RegisterSwclkFieldSchmittShift = 1
	RegisterSwclkFieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterSwclkType) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwclkFieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterSwclkType) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwclkFieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwclkFieldSchmittMask)
	}
}

const (
	RegisterSwclkFieldPdeShift = 2
	RegisterSwclkFieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterSwclkType) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwclkFieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterSwclkType) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwclkFieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwclkFieldPdeMask)
	}
}

const (
	RegisterSwclkFieldPueShift = 3
	RegisterSwclkFieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterSwclkType) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwclkFieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterSwclkType) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwclkFieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwclkFieldPueMask)
	}
}

type RegisterSwclkFieldDriveEnumType uint8

const (
	RegisterSwclkFieldDriveEnum2ma  RegisterSwclkFieldDriveEnumType = 0x0
	RegisterSwclkFieldDriveEnum4ma  RegisterSwclkFieldDriveEnumType = 0x1
	RegisterSwclkFieldDriveEnum8ma  RegisterSwclkFieldDriveEnumType = 0x2
	RegisterSwclkFieldDriveEnum12ma RegisterSwclkFieldDriveEnumType = 0x3

	RegisterSwclkFieldDriveShift = 4
	RegisterSwclkFieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterSwclkType) GetDrive() RegisterSwclkFieldDriveEnumType {
	return RegisterSwclkFieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwclkFieldDriveMask) >> RegisterSwclkFieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterSwclkType) SetDrive(value RegisterSwclkFieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwclkFieldDriveMask)|(uint32(value)<<RegisterSwclkFieldDriveShift))
}

const (
	RegisterSwclkFieldIeShift = 6
	RegisterSwclkFieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterSwclkType) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwclkFieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterSwclkType) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwclkFieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwclkFieldIeMask)
	}
}

const (
	RegisterSwclkFieldOdShift = 7
	RegisterSwclkFieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterSwclkType) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwclkFieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterSwclkType) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwclkFieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwclkFieldOdMask)
	}
}

const (
	RegisterSwclkFieldIsoShift = 8
	RegisterSwclkFieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterSwclkType) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwclkFieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterSwclkType) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwclkFieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwclkFieldIsoMask)
	}
}

type RegisterSwdType uint32

func (r *RegisterSwdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSwdFieldSlewfastShift = 0
	RegisterSwdFieldSlewfastMask  = 0x1
)

// GetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterSwdType) GetSlewfast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwdFieldSlewfastMask) != 0
}

// SetSlewfast Slew rate control. 1 = Fast, 0 = Slow
func (r *RegisterSwdType) SetSlewfast(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwdFieldSlewfastMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwdFieldSlewfastMask)
	}
}

const (
	RegisterSwdFieldSchmittShift = 1
	RegisterSwdFieldSchmittMask  = 0x2
)

// GetSchmitt Enable schmitt trigger
func (r *RegisterSwdType) GetSchmitt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwdFieldSchmittMask) != 0
}

// SetSchmitt Enable schmitt trigger
func (r *RegisterSwdType) SetSchmitt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwdFieldSchmittMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwdFieldSchmittMask)
	}
}

const (
	RegisterSwdFieldPdeShift = 2
	RegisterSwdFieldPdeMask  = 0x4
)

// GetPde Pull down enable
func (r *RegisterSwdType) GetPde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwdFieldPdeMask) != 0
}

// SetPde Pull down enable
func (r *RegisterSwdType) SetPde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwdFieldPdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwdFieldPdeMask)
	}
}

const (
	RegisterSwdFieldPueShift = 3
	RegisterSwdFieldPueMask  = 0x8
)

// GetPue Pull up enable
func (r *RegisterSwdType) GetPue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwdFieldPueMask) != 0
}

// SetPue Pull up enable
func (r *RegisterSwdType) SetPue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwdFieldPueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwdFieldPueMask)
	}
}

type RegisterSwdFieldDriveEnumType uint8

const (
	RegisterSwdFieldDriveEnum2ma  RegisterSwdFieldDriveEnumType = 0x0
	RegisterSwdFieldDriveEnum4ma  RegisterSwdFieldDriveEnumType = 0x1
	RegisterSwdFieldDriveEnum8ma  RegisterSwdFieldDriveEnumType = 0x2
	RegisterSwdFieldDriveEnum12ma RegisterSwdFieldDriveEnumType = 0x3

	RegisterSwdFieldDriveShift = 4
	RegisterSwdFieldDriveMask  = 0x30
)

// GetDrive Drive strength.
func (r *RegisterSwdType) GetDrive() RegisterSwdFieldDriveEnumType {
	return RegisterSwdFieldDriveEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwdFieldDriveMask) >> RegisterSwdFieldDriveShift)
}

// SetDrive Drive strength.
func (r *RegisterSwdType) SetDrive(value RegisterSwdFieldDriveEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwdFieldDriveMask)|(uint32(value)<<RegisterSwdFieldDriveShift))
}

const (
	RegisterSwdFieldIeShift = 6
	RegisterSwdFieldIeMask  = 0x40
)

// GetIe Input enable
func (r *RegisterSwdType) GetIe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwdFieldIeMask) != 0
}

// SetIe Input enable
func (r *RegisterSwdType) SetIe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwdFieldIeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwdFieldIeMask)
	}
}

const (
	RegisterSwdFieldOdShift = 7
	RegisterSwdFieldOdMask  = 0x80
)

// GetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterSwdType) GetOd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwdFieldOdMask) != 0
}

// SetOd Output disable. Has priority over output enable from peripherals
func (r *RegisterSwdType) SetOd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwdFieldOdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwdFieldOdMask)
	}
}

const (
	RegisterSwdFieldIsoShift = 8
	RegisterSwdFieldIsoMask  = 0x100
)

// GetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterSwdType) GetIso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwdFieldIsoMask) != 0
}

// SetIso Pad isolation control. Remove this once the pad is configured by software.
func (r *RegisterSwdType) SetIso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwdFieldIsoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwdFieldIsoMask)
	}
}
