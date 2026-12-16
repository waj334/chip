//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package ccm_analog

import (
	"unsafe"
	"volatile"
)

var (
	CcmAnalog = (*_ccmAnalog)(unsafe.Pointer(uintptr(0x400d8000)))
)

type _ccmAnalog struct {
	Pllarm        RegisterPllarmType
	Pllarmset     RegisterPllarmsetType
	Pllarmclr     RegisterPllarmclrType
	Pllarmtog     RegisterPllarmtogType
	Pllusb1       RegisterPllusb1Type
	Pllusb1set    RegisterPllusb1setType
	Pllusb1clr    RegisterPllusb1clrType
	Pllusb1tog    RegisterPllusb1togType
	Pllusb2       RegisterPllusb2Type
	Pllusb2set    RegisterPllusb2setType
	Pllusb2clr    RegisterPllusb2clrType
	Pllusb2tog    RegisterPllusb2togType
	Pllsys        RegisterPllsysType
	Pllsysset     RegisterPllsyssetType
	Pllsysclr     RegisterPllsysclrType
	Pllsystog     RegisterPllsystogType
	Pllsysss      RegisterPllsysssType
	_             [12]byte
	Pllsysnum     RegisterPllsysnumType
	_             [12]byte
	Pllsysdenom   RegisterPllsysdenomType
	_             [12]byte
	Pllaudio      RegisterPllaudioType
	Pllaudioset   RegisterPllaudiosetType
	Pllaudioclr   RegisterPllaudioclrType
	Pllaudiotog   RegisterPllaudiotogType
	Pllaudionum   RegisterPllaudionumType
	_             [12]byte
	Pllaudiodenom RegisterPllaudiodenomType
	_             [12]byte
	Pllvideo      RegisterPllvideoType
	Pllvideoset   RegisterPllvideosetType
	Pllvideoclr   RegisterPllvideoclrType
	Pllvideotog   RegisterPllvideotogType
	Pllvideonum   RegisterPllvideonumType
	_             [12]byte
	Pllvideodenom RegisterPllvideodenomType
	_             [28]byte
	Pllenet       RegisterPllenetType
	Pllenetset    RegisterPllenetsetType
	Pllenetclr    RegisterPllenetclrType
	Pllenettog    RegisterPllenettogType
	Pfd480        RegisterPfd480Type
	Pfd480set     RegisterPfd480setType
	Pfd480clr     RegisterPfd480clrType
	Pfd480tog     RegisterPfd480togType
	Pfd528        RegisterPfd528Type
	Pfd528set     RegisterPfd528setType
	Pfd528clr     RegisterPfd528clrType
	Pfd528tog     RegisterPfd528togType
	_             [64]byte
	Misc0         RegisterMisc0Type
	Misc0set      RegisterMisc0setType
	Misc0clr      RegisterMisc0clrType
	Misc0tog      RegisterMisc0togType
	Misc1         RegisterMisc1Type
	Misc1set      RegisterMisc1setType
	Misc1clr      RegisterMisc1clrType
	Misc1tog      RegisterMisc1togType
	Misc2         RegisterMisc2Type
	Misc2set      RegisterMisc2setType
	Misc2clr      RegisterMisc2clrType
	Misc2tog      RegisterMisc2togType
}

// RegisterPllarmType Analog ARM PLL control Register
type RegisterPllarmType uint32

func (r *RegisterPllarmType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllarmType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllarmType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllarmType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllarmType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllarmFieldDivselectShift = 0
	RegisterPllarmFieldDivselectMask  = 0x7f
)

// GetDivselect This field controls the PLL loop divider
func (r *RegisterPllarmType) GetDivselect() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPllarmFieldDivselectMask) >> RegisterPllarmFieldDivselectShift)
}

// SetDivselect This field controls the PLL loop divider
func (r *RegisterPllarmType) SetDivselect(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllarmFieldDivselectMask)|(uint32(value)<<RegisterPllarmFieldDivselectShift))
}

const (
	RegisterPllarmFieldPowerdownShift = 12
	RegisterPllarmFieldPowerdownMask  = 0x1000
)

// GetPowerdown Powers down the PLL.
func (r *RegisterPllarmType) GetPowerdown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllarmFieldPowerdownMask) != 0
}

// SetPowerdown Powers down the PLL.
func (r *RegisterPllarmType) SetPowerdown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllarmFieldPowerdownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllarmFieldPowerdownMask)
	}
}

const (
	RegisterPllarmFieldEnableShift = 13
	RegisterPllarmFieldEnableMask  = 0x2000
)

// GetEnable Enable the clock output.
func (r *RegisterPllarmType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllarmFieldEnableMask) != 0
}

// SetEnable Enable the clock output.
func (r *RegisterPllarmType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllarmFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllarmFieldEnableMask)
	}
}

type RegisterPllarmFieldBypass_clk_srcEnumType uint8

const (
	// RegisterPllarmFieldBypassclksrcEnumRef_clk_24m Select the 24MHz oscillator as source.
	RegisterPllarmFieldBypassclksrcEnumRef_clk_24m RegisterPllarmFieldBypass_clk_srcEnumType = 0x0

	// RegisterPllarmFieldBypassclksrcEnumClk1 Select the CLK1_N / CLK1_P as source.
	RegisterPllarmFieldBypassclksrcEnumClk1 RegisterPllarmFieldBypass_clk_srcEnumType = 0x1

	RegisterPllarmFieldBypassclksrcShift = 14
	RegisterPllarmFieldBypassclksrcMask  = 0xc000
)

// GetBypassclksrc Determines the bypass source
func (r *RegisterPllarmType) GetBypassclksrc() RegisterPllarmFieldBypass_clk_srcEnumType {
	return RegisterPllarmFieldBypass_clk_srcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllarmFieldBypassclksrcMask) >> RegisterPllarmFieldBypassclksrcShift)
}

// SetBypassclksrc Determines the bypass source
func (r *RegisterPllarmType) SetBypassclksrc(value RegisterPllarmFieldBypass_clk_srcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllarmFieldBypassclksrcMask)|(uint32(value)<<RegisterPllarmFieldBypassclksrcShift))
}

const (
	RegisterPllarmFieldBypassShift = 16
	RegisterPllarmFieldBypassMask  = 0x10000
)

// GetBypass Bypass the PLL.
func (r *RegisterPllarmType) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllarmFieldBypassMask) != 0
}

// SetBypass Bypass the PLL.
func (r *RegisterPllarmType) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllarmFieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllarmFieldBypassMask)
	}
}

const (
	RegisterPllarmFieldPllselShift = 19
	RegisterPllarmFieldPllselMask  = 0x80000
)

// GetPllsel Reserved
func (r *RegisterPllarmType) GetPllsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllarmFieldPllselMask) != 0
}

// SetPllsel Reserved
func (r *RegisterPllarmType) SetPllsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllarmFieldPllselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllarmFieldPllselMask)
	}
}

const (
	RegisterPllarmFieldLockShift = 31
	RegisterPllarmFieldLockMask  = 0x80000000
)

// GetLock 1 - PLL is currently locked. 0 - PLL is not currently locked.
func (r *RegisterPllarmType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllarmFieldLockMask) != 0
}

// RegisterPllarmsetType Analog ARM PLL control Register
type RegisterPllarmsetType uint32

func (r *RegisterPllarmsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllarmsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllarmsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllarmsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllarmsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllarmsetFieldDivselectShift = 0
	RegisterPllarmsetFieldDivselectMask  = 0x7f
)

// GetDivselect This field controls the PLL loop divider
func (r *RegisterPllarmsetType) GetDivselect() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPllarmsetFieldDivselectMask) >> RegisterPllarmsetFieldDivselectShift)
}

// SetDivselect This field controls the PLL loop divider
func (r *RegisterPllarmsetType) SetDivselect(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllarmsetFieldDivselectMask)|(uint32(value)<<RegisterPllarmsetFieldDivselectShift))
}

const (
	RegisterPllarmsetFieldPowerdownShift = 12
	RegisterPllarmsetFieldPowerdownMask  = 0x1000
)

// GetPowerdown Powers down the PLL.
func (r *RegisterPllarmsetType) GetPowerdown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllarmsetFieldPowerdownMask) != 0
}

// SetPowerdown Powers down the PLL.
func (r *RegisterPllarmsetType) SetPowerdown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllarmsetFieldPowerdownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllarmsetFieldPowerdownMask)
	}
}

const (
	RegisterPllarmsetFieldEnableShift = 13
	RegisterPllarmsetFieldEnableMask  = 0x2000
)

// GetEnable Enable the clock output.
func (r *RegisterPllarmsetType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllarmsetFieldEnableMask) != 0
}

// SetEnable Enable the clock output.
func (r *RegisterPllarmsetType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllarmsetFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllarmsetFieldEnableMask)
	}
}

type RegisterPllarmsetFieldBypass_clk_srcEnumType uint8

const (
	// RegisterPllarmsetFieldBypassclksrcEnumRef_clk_24m Select the 24MHz oscillator as source.
	RegisterPllarmsetFieldBypassclksrcEnumRef_clk_24m RegisterPllarmsetFieldBypass_clk_srcEnumType = 0x0

	// RegisterPllarmsetFieldBypassclksrcEnumClk1 Select the CLK1_N / CLK1_P as source.
	RegisterPllarmsetFieldBypassclksrcEnumClk1 RegisterPllarmsetFieldBypass_clk_srcEnumType = 0x1

	RegisterPllarmsetFieldBypassclksrcShift = 14
	RegisterPllarmsetFieldBypassclksrcMask  = 0xc000
)

// GetBypassclksrc Determines the bypass source
func (r *RegisterPllarmsetType) GetBypassclksrc() RegisterPllarmsetFieldBypass_clk_srcEnumType {
	return RegisterPllarmsetFieldBypass_clk_srcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllarmsetFieldBypassclksrcMask) >> RegisterPllarmsetFieldBypassclksrcShift)
}

// SetBypassclksrc Determines the bypass source
func (r *RegisterPllarmsetType) SetBypassclksrc(value RegisterPllarmsetFieldBypass_clk_srcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllarmsetFieldBypassclksrcMask)|(uint32(value)<<RegisterPllarmsetFieldBypassclksrcShift))
}

const (
	RegisterPllarmsetFieldBypassShift = 16
	RegisterPllarmsetFieldBypassMask  = 0x10000
)

// GetBypass Bypass the PLL.
func (r *RegisterPllarmsetType) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllarmsetFieldBypassMask) != 0
}

// SetBypass Bypass the PLL.
func (r *RegisterPllarmsetType) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllarmsetFieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllarmsetFieldBypassMask)
	}
}

const (
	RegisterPllarmsetFieldPllselShift = 19
	RegisterPllarmsetFieldPllselMask  = 0x80000
)

// GetPllsel Reserved
func (r *RegisterPllarmsetType) GetPllsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllarmsetFieldPllselMask) != 0
}

// SetPllsel Reserved
func (r *RegisterPllarmsetType) SetPllsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllarmsetFieldPllselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllarmsetFieldPllselMask)
	}
}

const (
	RegisterPllarmsetFieldLockShift = 31
	RegisterPllarmsetFieldLockMask  = 0x80000000
)

// GetLock 1 - PLL is currently locked. 0 - PLL is not currently locked.
func (r *RegisterPllarmsetType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllarmsetFieldLockMask) != 0
}

// RegisterPllarmclrType Analog ARM PLL control Register
type RegisterPllarmclrType uint32

func (r *RegisterPllarmclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllarmclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllarmclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllarmclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllarmclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllarmclrFieldDivselectShift = 0
	RegisterPllarmclrFieldDivselectMask  = 0x7f
)

// GetDivselect This field controls the PLL loop divider
func (r *RegisterPllarmclrType) GetDivselect() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPllarmclrFieldDivselectMask) >> RegisterPllarmclrFieldDivselectShift)
}

// SetDivselect This field controls the PLL loop divider
func (r *RegisterPllarmclrType) SetDivselect(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllarmclrFieldDivselectMask)|(uint32(value)<<RegisterPllarmclrFieldDivselectShift))
}

const (
	RegisterPllarmclrFieldPowerdownShift = 12
	RegisterPllarmclrFieldPowerdownMask  = 0x1000
)

// GetPowerdown Powers down the PLL.
func (r *RegisterPllarmclrType) GetPowerdown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllarmclrFieldPowerdownMask) != 0
}

// SetPowerdown Powers down the PLL.
func (r *RegisterPllarmclrType) SetPowerdown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllarmclrFieldPowerdownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllarmclrFieldPowerdownMask)
	}
}

const (
	RegisterPllarmclrFieldEnableShift = 13
	RegisterPllarmclrFieldEnableMask  = 0x2000
)

// GetEnable Enable the clock output.
func (r *RegisterPllarmclrType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllarmclrFieldEnableMask) != 0
}

// SetEnable Enable the clock output.
func (r *RegisterPllarmclrType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllarmclrFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllarmclrFieldEnableMask)
	}
}

type RegisterPllarmclrFieldBypass_clk_srcEnumType uint8

const (
	// RegisterPllarmclrFieldBypassclksrcEnumRef_clk_24m Select the 24MHz oscillator as source.
	RegisterPllarmclrFieldBypassclksrcEnumRef_clk_24m RegisterPllarmclrFieldBypass_clk_srcEnumType = 0x0

	// RegisterPllarmclrFieldBypassclksrcEnumClk1 Select the CLK1_N / CLK1_P as source.
	RegisterPllarmclrFieldBypassclksrcEnumClk1 RegisterPllarmclrFieldBypass_clk_srcEnumType = 0x1

	RegisterPllarmclrFieldBypassclksrcShift = 14
	RegisterPllarmclrFieldBypassclksrcMask  = 0xc000
)

// GetBypassclksrc Determines the bypass source
func (r *RegisterPllarmclrType) GetBypassclksrc() RegisterPllarmclrFieldBypass_clk_srcEnumType {
	return RegisterPllarmclrFieldBypass_clk_srcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllarmclrFieldBypassclksrcMask) >> RegisterPllarmclrFieldBypassclksrcShift)
}

// SetBypassclksrc Determines the bypass source
func (r *RegisterPllarmclrType) SetBypassclksrc(value RegisterPllarmclrFieldBypass_clk_srcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllarmclrFieldBypassclksrcMask)|(uint32(value)<<RegisterPllarmclrFieldBypassclksrcShift))
}

const (
	RegisterPllarmclrFieldBypassShift = 16
	RegisterPllarmclrFieldBypassMask  = 0x10000
)

// GetBypass Bypass the PLL.
func (r *RegisterPllarmclrType) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllarmclrFieldBypassMask) != 0
}

// SetBypass Bypass the PLL.
func (r *RegisterPllarmclrType) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllarmclrFieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllarmclrFieldBypassMask)
	}
}

const (
	RegisterPllarmclrFieldPllselShift = 19
	RegisterPllarmclrFieldPllselMask  = 0x80000
)

// GetPllsel Reserved
func (r *RegisterPllarmclrType) GetPllsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllarmclrFieldPllselMask) != 0
}

// SetPllsel Reserved
func (r *RegisterPllarmclrType) SetPllsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllarmclrFieldPllselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllarmclrFieldPllselMask)
	}
}

const (
	RegisterPllarmclrFieldLockShift = 31
	RegisterPllarmclrFieldLockMask  = 0x80000000
)

// GetLock 1 - PLL is currently locked. 0 - PLL is not currently locked.
func (r *RegisterPllarmclrType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllarmclrFieldLockMask) != 0
}

// RegisterPllarmtogType Analog ARM PLL control Register
type RegisterPllarmtogType uint32

func (r *RegisterPllarmtogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllarmtogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllarmtogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllarmtogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllarmtogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllarmtogFieldDivselectShift = 0
	RegisterPllarmtogFieldDivselectMask  = 0x7f
)

// GetDivselect This field controls the PLL loop divider
func (r *RegisterPllarmtogType) GetDivselect() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPllarmtogFieldDivselectMask) >> RegisterPllarmtogFieldDivselectShift)
}

// SetDivselect This field controls the PLL loop divider
func (r *RegisterPllarmtogType) SetDivselect(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllarmtogFieldDivselectMask)|(uint32(value)<<RegisterPllarmtogFieldDivselectShift))
}

const (
	RegisterPllarmtogFieldPowerdownShift = 12
	RegisterPllarmtogFieldPowerdownMask  = 0x1000
)

// GetPowerdown Powers down the PLL.
func (r *RegisterPllarmtogType) GetPowerdown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllarmtogFieldPowerdownMask) != 0
}

// SetPowerdown Powers down the PLL.
func (r *RegisterPllarmtogType) SetPowerdown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllarmtogFieldPowerdownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllarmtogFieldPowerdownMask)
	}
}

const (
	RegisterPllarmtogFieldEnableShift = 13
	RegisterPllarmtogFieldEnableMask  = 0x2000
)

// GetEnable Enable the clock output.
func (r *RegisterPllarmtogType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllarmtogFieldEnableMask) != 0
}

// SetEnable Enable the clock output.
func (r *RegisterPllarmtogType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllarmtogFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllarmtogFieldEnableMask)
	}
}

type RegisterPllarmtogFieldBypass_clk_srcEnumType uint8

const (
	// RegisterPllarmtogFieldBypassclksrcEnumRef_clk_24m Select the 24MHz oscillator as source.
	RegisterPllarmtogFieldBypassclksrcEnumRef_clk_24m RegisterPllarmtogFieldBypass_clk_srcEnumType = 0x0

	// RegisterPllarmtogFieldBypassclksrcEnumClk1 Select the CLK1_N / CLK1_P as source.
	RegisterPllarmtogFieldBypassclksrcEnumClk1 RegisterPllarmtogFieldBypass_clk_srcEnumType = 0x1

	RegisterPllarmtogFieldBypassclksrcShift = 14
	RegisterPllarmtogFieldBypassclksrcMask  = 0xc000
)

// GetBypassclksrc Determines the bypass source
func (r *RegisterPllarmtogType) GetBypassclksrc() RegisterPllarmtogFieldBypass_clk_srcEnumType {
	return RegisterPllarmtogFieldBypass_clk_srcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllarmtogFieldBypassclksrcMask) >> RegisterPllarmtogFieldBypassclksrcShift)
}

// SetBypassclksrc Determines the bypass source
func (r *RegisterPllarmtogType) SetBypassclksrc(value RegisterPllarmtogFieldBypass_clk_srcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllarmtogFieldBypassclksrcMask)|(uint32(value)<<RegisterPllarmtogFieldBypassclksrcShift))
}

const (
	RegisterPllarmtogFieldBypassShift = 16
	RegisterPllarmtogFieldBypassMask  = 0x10000
)

// GetBypass Bypass the PLL.
func (r *RegisterPllarmtogType) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllarmtogFieldBypassMask) != 0
}

// SetBypass Bypass the PLL.
func (r *RegisterPllarmtogType) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllarmtogFieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllarmtogFieldBypassMask)
	}
}

const (
	RegisterPllarmtogFieldPllselShift = 19
	RegisterPllarmtogFieldPllselMask  = 0x80000
)

// GetPllsel Reserved
func (r *RegisterPllarmtogType) GetPllsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllarmtogFieldPllselMask) != 0
}

// SetPllsel Reserved
func (r *RegisterPllarmtogType) SetPllsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllarmtogFieldPllselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllarmtogFieldPllselMask)
	}
}

const (
	RegisterPllarmtogFieldLockShift = 31
	RegisterPllarmtogFieldLockMask  = 0x80000000
)

// GetLock 1 - PLL is currently locked. 0 - PLL is not currently locked.
func (r *RegisterPllarmtogType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllarmtogFieldLockMask) != 0
}

// RegisterPllusb1Type Analog USB1 480MHz PLL Control Register
type RegisterPllusb1Type uint32

func (r *RegisterPllusb1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllusb1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllusb1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllusb1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllusb1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllusb1FieldDivselectShift = 1
	RegisterPllusb1FieldDivselectMask  = 0x2
)

// GetDivselect This field controls the PLL loop divider. 0 - Fout=Fref*20; 1 - Fout=Fref*22.
func (r *RegisterPllusb1Type) GetDivselect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb1FieldDivselectMask) != 0
}

// SetDivselect This field controls the PLL loop divider. 0 - Fout=Fref*20; 1 - Fout=Fref*22.
func (r *RegisterPllusb1Type) SetDivselect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb1FieldDivselectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb1FieldDivselectMask)
	}
}

type RegisterPllusb1FieldEn_usb_clksEnumType bool

const (
	// RegisterPllusb1FieldEnusbclksEnumEn_usb_clks_0 PLL outputs for USBPHYn off.
	RegisterPllusb1FieldEnusbclksEnumEn_usb_clks_0 RegisterPllusb1FieldEn_usb_clksEnumType = false

	// RegisterPllusb1FieldEnusbclksEnumEn_usb_clks_1 PLL outputs for USBPHYn on.
	RegisterPllusb1FieldEnusbclksEnumEn_usb_clks_1 RegisterPllusb1FieldEn_usb_clksEnumType = true

	RegisterPllusb1FieldEnusbclksShift = 6
	RegisterPllusb1FieldEnusbclksMask  = 0x40
)

// GetEnusbclks Powers the 9-phase PLL outputs for USBPHYn
func (r *RegisterPllusb1Type) GetEnusbclks() RegisterPllusb1FieldEn_usb_clksEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb1FieldEnusbclksMask) != 0
}

// SetEnusbclks Powers the 9-phase PLL outputs for USBPHYn
func (r *RegisterPllusb1Type) SetEnusbclks(value RegisterPllusb1FieldEn_usb_clksEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb1FieldEnusbclksMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb1FieldEnusbclksMask)
	}
}

const (
	RegisterPllusb1FieldPowerShift = 12
	RegisterPllusb1FieldPowerMask  = 0x1000
)

// GetPower Powers up the PLL. This bit will be set automatically when USBPHY0 remote wakeup event happens.
func (r *RegisterPllusb1Type) GetPower() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb1FieldPowerMask) != 0
}

// SetPower Powers up the PLL. This bit will be set automatically when USBPHY0 remote wakeup event happens.
func (r *RegisterPllusb1Type) SetPower(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb1FieldPowerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb1FieldPowerMask)
	}
}

const (
	RegisterPllusb1FieldEnableShift = 13
	RegisterPllusb1FieldEnableMask  = 0x2000
)

// GetEnable Enable the PLL clock output.
func (r *RegisterPllusb1Type) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb1FieldEnableMask) != 0
}

// SetEnable Enable the PLL clock output.
func (r *RegisterPllusb1Type) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb1FieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb1FieldEnableMask)
	}
}

type RegisterPllusb1FieldBypass_clk_srcEnumType uint8

const (
	// RegisterPllusb1FieldBypassclksrcEnumRef_clk_24m Select the 24MHz oscillator as source.
	RegisterPllusb1FieldBypassclksrcEnumRef_clk_24m RegisterPllusb1FieldBypass_clk_srcEnumType = 0x0

	// RegisterPllusb1FieldBypassclksrcEnumClk1 Select the CLK1_N / CLK1_P as source.
	RegisterPllusb1FieldBypassclksrcEnumClk1 RegisterPllusb1FieldBypass_clk_srcEnumType = 0x1

	RegisterPllusb1FieldBypassclksrcShift = 14
	RegisterPllusb1FieldBypassclksrcMask  = 0xc000
)

// GetBypassclksrc Determines the bypass source.
func (r *RegisterPllusb1Type) GetBypassclksrc() RegisterPllusb1FieldBypass_clk_srcEnumType {
	return RegisterPllusb1FieldBypass_clk_srcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllusb1FieldBypassclksrcMask) >> RegisterPllusb1FieldBypassclksrcShift)
}

// SetBypassclksrc Determines the bypass source.
func (r *RegisterPllusb1Type) SetBypassclksrc(value RegisterPllusb1FieldBypass_clk_srcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllusb1FieldBypassclksrcMask)|(uint32(value)<<RegisterPllusb1FieldBypassclksrcShift))
}

const (
	RegisterPllusb1FieldBypassShift = 16
	RegisterPllusb1FieldBypassMask  = 0x10000
)

// GetBypass Bypass the PLL.
func (r *RegisterPllusb1Type) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb1FieldBypassMask) != 0
}

// SetBypass Bypass the PLL.
func (r *RegisterPllusb1Type) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb1FieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb1FieldBypassMask)
	}
}

const (
	RegisterPllusb1FieldLockShift = 31
	RegisterPllusb1FieldLockMask  = 0x80000000
)

// GetLock 1 - PLL is currently locked. 0 - PLL is not currently locked.
func (r *RegisterPllusb1Type) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb1FieldLockMask) != 0
}

// RegisterPllusb1setType Analog USB1 480MHz PLL Control Register
type RegisterPllusb1setType uint32

func (r *RegisterPllusb1setType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllusb1setType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllusb1setType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllusb1setType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllusb1setType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllusb1setFieldDivselectShift = 1
	RegisterPllusb1setFieldDivselectMask  = 0x2
)

// GetDivselect This field controls the PLL loop divider. 0 - Fout=Fref*20; 1 - Fout=Fref*22.
func (r *RegisterPllusb1setType) GetDivselect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb1setFieldDivselectMask) != 0
}

// SetDivselect This field controls the PLL loop divider. 0 - Fout=Fref*20; 1 - Fout=Fref*22.
func (r *RegisterPllusb1setType) SetDivselect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb1setFieldDivselectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb1setFieldDivselectMask)
	}
}

type RegisterPllusb1setFieldEn_usb_clksEnumType bool

const (
	// RegisterPllusb1setFieldEnusbclksEnumEn_usb_clks_0 PLL outputs for USBPHYn off.
	RegisterPllusb1setFieldEnusbclksEnumEn_usb_clks_0 RegisterPllusb1setFieldEn_usb_clksEnumType = false

	// RegisterPllusb1setFieldEnusbclksEnumEn_usb_clks_1 PLL outputs for USBPHYn on.
	RegisterPllusb1setFieldEnusbclksEnumEn_usb_clks_1 RegisterPllusb1setFieldEn_usb_clksEnumType = true

	RegisterPllusb1setFieldEnusbclksShift = 6
	RegisterPllusb1setFieldEnusbclksMask  = 0x40
)

// GetEnusbclks Powers the 9-phase PLL outputs for USBPHYn
func (r *RegisterPllusb1setType) GetEnusbclks() RegisterPllusb1setFieldEn_usb_clksEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb1setFieldEnusbclksMask) != 0
}

// SetEnusbclks Powers the 9-phase PLL outputs for USBPHYn
func (r *RegisterPllusb1setType) SetEnusbclks(value RegisterPllusb1setFieldEn_usb_clksEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb1setFieldEnusbclksMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb1setFieldEnusbclksMask)
	}
}

const (
	RegisterPllusb1setFieldPowerShift = 12
	RegisterPllusb1setFieldPowerMask  = 0x1000
)

// GetPower Powers up the PLL. This bit will be set automatically when USBPHY0 remote wakeup event happens.
func (r *RegisterPllusb1setType) GetPower() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb1setFieldPowerMask) != 0
}

// SetPower Powers up the PLL. This bit will be set automatically when USBPHY0 remote wakeup event happens.
func (r *RegisterPllusb1setType) SetPower(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb1setFieldPowerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb1setFieldPowerMask)
	}
}

const (
	RegisterPllusb1setFieldEnableShift = 13
	RegisterPllusb1setFieldEnableMask  = 0x2000
)

// GetEnable Enable the PLL clock output.
func (r *RegisterPllusb1setType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb1setFieldEnableMask) != 0
}

// SetEnable Enable the PLL clock output.
func (r *RegisterPllusb1setType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb1setFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb1setFieldEnableMask)
	}
}

type RegisterPllusb1setFieldBypass_clk_srcEnumType uint8

const (
	// RegisterPllusb1setFieldBypassclksrcEnumRef_clk_24m Select the 24MHz oscillator as source.
	RegisterPllusb1setFieldBypassclksrcEnumRef_clk_24m RegisterPllusb1setFieldBypass_clk_srcEnumType = 0x0

	// RegisterPllusb1setFieldBypassclksrcEnumClk1 Select the CLK1_N / CLK1_P as source.
	RegisterPllusb1setFieldBypassclksrcEnumClk1 RegisterPllusb1setFieldBypass_clk_srcEnumType = 0x1

	RegisterPllusb1setFieldBypassclksrcShift = 14
	RegisterPllusb1setFieldBypassclksrcMask  = 0xc000
)

// GetBypassclksrc Determines the bypass source.
func (r *RegisterPllusb1setType) GetBypassclksrc() RegisterPllusb1setFieldBypass_clk_srcEnumType {
	return RegisterPllusb1setFieldBypass_clk_srcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllusb1setFieldBypassclksrcMask) >> RegisterPllusb1setFieldBypassclksrcShift)
}

// SetBypassclksrc Determines the bypass source.
func (r *RegisterPllusb1setType) SetBypassclksrc(value RegisterPllusb1setFieldBypass_clk_srcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllusb1setFieldBypassclksrcMask)|(uint32(value)<<RegisterPllusb1setFieldBypassclksrcShift))
}

const (
	RegisterPllusb1setFieldBypassShift = 16
	RegisterPllusb1setFieldBypassMask  = 0x10000
)

// GetBypass Bypass the PLL.
func (r *RegisterPllusb1setType) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb1setFieldBypassMask) != 0
}

// SetBypass Bypass the PLL.
func (r *RegisterPllusb1setType) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb1setFieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb1setFieldBypassMask)
	}
}

const (
	RegisterPllusb1setFieldLockShift = 31
	RegisterPllusb1setFieldLockMask  = 0x80000000
)

// GetLock 1 - PLL is currently locked. 0 - PLL is not currently locked.
func (r *RegisterPllusb1setType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb1setFieldLockMask) != 0
}

// RegisterPllusb1clrType Analog USB1 480MHz PLL Control Register
type RegisterPllusb1clrType uint32

func (r *RegisterPllusb1clrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllusb1clrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllusb1clrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllusb1clrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllusb1clrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllusb1clrFieldDivselectShift = 1
	RegisterPllusb1clrFieldDivselectMask  = 0x2
)

// GetDivselect This field controls the PLL loop divider. 0 - Fout=Fref*20; 1 - Fout=Fref*22.
func (r *RegisterPllusb1clrType) GetDivselect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb1clrFieldDivselectMask) != 0
}

// SetDivselect This field controls the PLL loop divider. 0 - Fout=Fref*20; 1 - Fout=Fref*22.
func (r *RegisterPllusb1clrType) SetDivselect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb1clrFieldDivselectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb1clrFieldDivselectMask)
	}
}

type RegisterPllusb1clrFieldEn_usb_clksEnumType bool

const (
	// RegisterPllusb1clrFieldEnusbclksEnumEn_usb_clks_0 PLL outputs for USBPHYn off.
	RegisterPllusb1clrFieldEnusbclksEnumEn_usb_clks_0 RegisterPllusb1clrFieldEn_usb_clksEnumType = false

	// RegisterPllusb1clrFieldEnusbclksEnumEn_usb_clks_1 PLL outputs for USBPHYn on.
	RegisterPllusb1clrFieldEnusbclksEnumEn_usb_clks_1 RegisterPllusb1clrFieldEn_usb_clksEnumType = true

	RegisterPllusb1clrFieldEnusbclksShift = 6
	RegisterPllusb1clrFieldEnusbclksMask  = 0x40
)

// GetEnusbclks Powers the 9-phase PLL outputs for USBPHYn
func (r *RegisterPllusb1clrType) GetEnusbclks() RegisterPllusb1clrFieldEn_usb_clksEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb1clrFieldEnusbclksMask) != 0
}

// SetEnusbclks Powers the 9-phase PLL outputs for USBPHYn
func (r *RegisterPllusb1clrType) SetEnusbclks(value RegisterPllusb1clrFieldEn_usb_clksEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb1clrFieldEnusbclksMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb1clrFieldEnusbclksMask)
	}
}

const (
	RegisterPllusb1clrFieldPowerShift = 12
	RegisterPllusb1clrFieldPowerMask  = 0x1000
)

// GetPower Powers up the PLL. This bit will be set automatically when USBPHY0 remote wakeup event happens.
func (r *RegisterPllusb1clrType) GetPower() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb1clrFieldPowerMask) != 0
}

// SetPower Powers up the PLL. This bit will be set automatically when USBPHY0 remote wakeup event happens.
func (r *RegisterPllusb1clrType) SetPower(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb1clrFieldPowerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb1clrFieldPowerMask)
	}
}

const (
	RegisterPllusb1clrFieldEnableShift = 13
	RegisterPllusb1clrFieldEnableMask  = 0x2000
)

// GetEnable Enable the PLL clock output.
func (r *RegisterPllusb1clrType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb1clrFieldEnableMask) != 0
}

// SetEnable Enable the PLL clock output.
func (r *RegisterPllusb1clrType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb1clrFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb1clrFieldEnableMask)
	}
}

type RegisterPllusb1clrFieldBypass_clk_srcEnumType uint8

const (
	// RegisterPllusb1clrFieldBypassclksrcEnumRef_clk_24m Select the 24MHz oscillator as source.
	RegisterPllusb1clrFieldBypassclksrcEnumRef_clk_24m RegisterPllusb1clrFieldBypass_clk_srcEnumType = 0x0

	// RegisterPllusb1clrFieldBypassclksrcEnumClk1 Select the CLK1_N / CLK1_P as source.
	RegisterPllusb1clrFieldBypassclksrcEnumClk1 RegisterPllusb1clrFieldBypass_clk_srcEnumType = 0x1

	RegisterPllusb1clrFieldBypassclksrcShift = 14
	RegisterPllusb1clrFieldBypassclksrcMask  = 0xc000
)

// GetBypassclksrc Determines the bypass source.
func (r *RegisterPllusb1clrType) GetBypassclksrc() RegisterPllusb1clrFieldBypass_clk_srcEnumType {
	return RegisterPllusb1clrFieldBypass_clk_srcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllusb1clrFieldBypassclksrcMask) >> RegisterPllusb1clrFieldBypassclksrcShift)
}

// SetBypassclksrc Determines the bypass source.
func (r *RegisterPllusb1clrType) SetBypassclksrc(value RegisterPllusb1clrFieldBypass_clk_srcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllusb1clrFieldBypassclksrcMask)|(uint32(value)<<RegisterPllusb1clrFieldBypassclksrcShift))
}

const (
	RegisterPllusb1clrFieldBypassShift = 16
	RegisterPllusb1clrFieldBypassMask  = 0x10000
)

// GetBypass Bypass the PLL.
func (r *RegisterPllusb1clrType) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb1clrFieldBypassMask) != 0
}

// SetBypass Bypass the PLL.
func (r *RegisterPllusb1clrType) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb1clrFieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb1clrFieldBypassMask)
	}
}

const (
	RegisterPllusb1clrFieldLockShift = 31
	RegisterPllusb1clrFieldLockMask  = 0x80000000
)

// GetLock 1 - PLL is currently locked. 0 - PLL is not currently locked.
func (r *RegisterPllusb1clrType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb1clrFieldLockMask) != 0
}

// RegisterPllusb1togType Analog USB1 480MHz PLL Control Register
type RegisterPllusb1togType uint32

func (r *RegisterPllusb1togType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllusb1togType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllusb1togType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllusb1togType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllusb1togType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllusb1togFieldDivselectShift = 1
	RegisterPllusb1togFieldDivselectMask  = 0x2
)

// GetDivselect This field controls the PLL loop divider. 0 - Fout=Fref*20; 1 - Fout=Fref*22.
func (r *RegisterPllusb1togType) GetDivselect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb1togFieldDivselectMask) != 0
}

// SetDivselect This field controls the PLL loop divider. 0 - Fout=Fref*20; 1 - Fout=Fref*22.
func (r *RegisterPllusb1togType) SetDivselect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb1togFieldDivselectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb1togFieldDivselectMask)
	}
}

type RegisterPllusb1togFieldEn_usb_clksEnumType bool

const (
	// RegisterPllusb1togFieldEnusbclksEnumEn_usb_clks_0 PLL outputs for USBPHYn off.
	RegisterPllusb1togFieldEnusbclksEnumEn_usb_clks_0 RegisterPllusb1togFieldEn_usb_clksEnumType = false

	// RegisterPllusb1togFieldEnusbclksEnumEn_usb_clks_1 PLL outputs for USBPHYn on.
	RegisterPllusb1togFieldEnusbclksEnumEn_usb_clks_1 RegisterPllusb1togFieldEn_usb_clksEnumType = true

	RegisterPllusb1togFieldEnusbclksShift = 6
	RegisterPllusb1togFieldEnusbclksMask  = 0x40
)

// GetEnusbclks Powers the 9-phase PLL outputs for USBPHYn
func (r *RegisterPllusb1togType) GetEnusbclks() RegisterPllusb1togFieldEn_usb_clksEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb1togFieldEnusbclksMask) != 0
}

// SetEnusbclks Powers the 9-phase PLL outputs for USBPHYn
func (r *RegisterPllusb1togType) SetEnusbclks(value RegisterPllusb1togFieldEn_usb_clksEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb1togFieldEnusbclksMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb1togFieldEnusbclksMask)
	}
}

const (
	RegisterPllusb1togFieldPowerShift = 12
	RegisterPllusb1togFieldPowerMask  = 0x1000
)

// GetPower Powers up the PLL. This bit will be set automatically when USBPHY0 remote wakeup event happens.
func (r *RegisterPllusb1togType) GetPower() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb1togFieldPowerMask) != 0
}

// SetPower Powers up the PLL. This bit will be set automatically when USBPHY0 remote wakeup event happens.
func (r *RegisterPllusb1togType) SetPower(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb1togFieldPowerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb1togFieldPowerMask)
	}
}

const (
	RegisterPllusb1togFieldEnableShift = 13
	RegisterPllusb1togFieldEnableMask  = 0x2000
)

// GetEnable Enable the PLL clock output.
func (r *RegisterPllusb1togType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb1togFieldEnableMask) != 0
}

// SetEnable Enable the PLL clock output.
func (r *RegisterPllusb1togType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb1togFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb1togFieldEnableMask)
	}
}

type RegisterPllusb1togFieldBypass_clk_srcEnumType uint8

const (
	// RegisterPllusb1togFieldBypassclksrcEnumRef_clk_24m Select the 24MHz oscillator as source.
	RegisterPllusb1togFieldBypassclksrcEnumRef_clk_24m RegisterPllusb1togFieldBypass_clk_srcEnumType = 0x0

	// RegisterPllusb1togFieldBypassclksrcEnumClk1 Select the CLK1_N / CLK1_P as source.
	RegisterPllusb1togFieldBypassclksrcEnumClk1 RegisterPllusb1togFieldBypass_clk_srcEnumType = 0x1

	RegisterPllusb1togFieldBypassclksrcShift = 14
	RegisterPllusb1togFieldBypassclksrcMask  = 0xc000
)

// GetBypassclksrc Determines the bypass source.
func (r *RegisterPllusb1togType) GetBypassclksrc() RegisterPllusb1togFieldBypass_clk_srcEnumType {
	return RegisterPllusb1togFieldBypass_clk_srcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllusb1togFieldBypassclksrcMask) >> RegisterPllusb1togFieldBypassclksrcShift)
}

// SetBypassclksrc Determines the bypass source.
func (r *RegisterPllusb1togType) SetBypassclksrc(value RegisterPllusb1togFieldBypass_clk_srcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllusb1togFieldBypassclksrcMask)|(uint32(value)<<RegisterPllusb1togFieldBypassclksrcShift))
}

const (
	RegisterPllusb1togFieldBypassShift = 16
	RegisterPllusb1togFieldBypassMask  = 0x10000
)

// GetBypass Bypass the PLL.
func (r *RegisterPllusb1togType) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb1togFieldBypassMask) != 0
}

// SetBypass Bypass the PLL.
func (r *RegisterPllusb1togType) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb1togFieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb1togFieldBypassMask)
	}
}

const (
	RegisterPllusb1togFieldLockShift = 31
	RegisterPllusb1togFieldLockMask  = 0x80000000
)

// GetLock 1 - PLL is currently locked. 0 - PLL is not currently locked.
func (r *RegisterPllusb1togType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb1togFieldLockMask) != 0
}

// RegisterPllusb2Type Analog USB2 480MHz PLL Control Register
type RegisterPllusb2Type uint32

func (r *RegisterPllusb2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllusb2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllusb2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllusb2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllusb2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllusb2FieldDivselectShift = 1
	RegisterPllusb2FieldDivselectMask  = 0x2
)

// GetDivselect This field controls the PLL loop divider. 0 - Fout=Fref*20; 1 - Fout=Fref*22.
func (r *RegisterPllusb2Type) GetDivselect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb2FieldDivselectMask) != 0
}

// SetDivselect This field controls the PLL loop divider. 0 - Fout=Fref*20; 1 - Fout=Fref*22.
func (r *RegisterPllusb2Type) SetDivselect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb2FieldDivselectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb2FieldDivselectMask)
	}
}

const (
	RegisterPllusb2FieldEnusbclksShift = 6
	RegisterPllusb2FieldEnusbclksMask  = 0x40
)

// GetEnusbclks 0: 8-phase PLL outputs for USBPHY1 are powered down
func (r *RegisterPllusb2Type) GetEnusbclks() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb2FieldEnusbclksMask) != 0
}

// SetEnusbclks 0: 8-phase PLL outputs for USBPHY1 are powered down
func (r *RegisterPllusb2Type) SetEnusbclks(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb2FieldEnusbclksMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb2FieldEnusbclksMask)
	}
}

const (
	RegisterPllusb2FieldPowerShift = 12
	RegisterPllusb2FieldPowerMask  = 0x1000
)

// GetPower Powers up the PLL. This bit will be set automatically when USBPHY1 remote wakeup event happens.
func (r *RegisterPllusb2Type) GetPower() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb2FieldPowerMask) != 0
}

// SetPower Powers up the PLL. This bit will be set automatically when USBPHY1 remote wakeup event happens.
func (r *RegisterPllusb2Type) SetPower(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb2FieldPowerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb2FieldPowerMask)
	}
}

const (
	RegisterPllusb2FieldEnableShift = 13
	RegisterPllusb2FieldEnableMask  = 0x2000
)

// GetEnable Enable the PLL clock output.
func (r *RegisterPllusb2Type) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb2FieldEnableMask) != 0
}

// SetEnable Enable the PLL clock output.
func (r *RegisterPllusb2Type) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb2FieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb2FieldEnableMask)
	}
}

type RegisterPllusb2FieldBypass_clk_srcEnumType uint8

const (
	// RegisterPllusb2FieldBypassclksrcEnumRef_clk_24m Select the 24MHz oscillator as source.
	RegisterPllusb2FieldBypassclksrcEnumRef_clk_24m RegisterPllusb2FieldBypass_clk_srcEnumType = 0x0

	// RegisterPllusb2FieldBypassclksrcEnumClk1 Select the CLK1_N / CLK1_P as source.
	RegisterPllusb2FieldBypassclksrcEnumClk1 RegisterPllusb2FieldBypass_clk_srcEnumType = 0x1

	RegisterPllusb2FieldBypassclksrcShift = 14
	RegisterPllusb2FieldBypassclksrcMask  = 0xc000
)

// GetBypassclksrc Determines the bypass source.
func (r *RegisterPllusb2Type) GetBypassclksrc() RegisterPllusb2FieldBypass_clk_srcEnumType {
	return RegisterPllusb2FieldBypass_clk_srcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllusb2FieldBypassclksrcMask) >> RegisterPllusb2FieldBypassclksrcShift)
}

// SetBypassclksrc Determines the bypass source.
func (r *RegisterPllusb2Type) SetBypassclksrc(value RegisterPllusb2FieldBypass_clk_srcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllusb2FieldBypassclksrcMask)|(uint32(value)<<RegisterPllusb2FieldBypassclksrcShift))
}

const (
	RegisterPllusb2FieldBypassShift = 16
	RegisterPllusb2FieldBypassMask  = 0x10000
)

// GetBypass Bypass the PLL.
func (r *RegisterPllusb2Type) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb2FieldBypassMask) != 0
}

// SetBypass Bypass the PLL.
func (r *RegisterPllusb2Type) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb2FieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb2FieldBypassMask)
	}
}

const (
	RegisterPllusb2FieldLockShift = 31
	RegisterPllusb2FieldLockMask  = 0x80000000
)

// GetLock 1 - PLL is currently locked. 0 - PLL is not currently locked.
func (r *RegisterPllusb2Type) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb2FieldLockMask) != 0
}

// RegisterPllusb2setType Analog USB2 480MHz PLL Control Register
type RegisterPllusb2setType uint32

func (r *RegisterPllusb2setType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllusb2setType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllusb2setType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllusb2setType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllusb2setType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllusb2setFieldDivselectShift = 1
	RegisterPllusb2setFieldDivselectMask  = 0x2
)

// GetDivselect This field controls the PLL loop divider. 0 - Fout=Fref*20; 1 - Fout=Fref*22.
func (r *RegisterPllusb2setType) GetDivselect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb2setFieldDivselectMask) != 0
}

// SetDivselect This field controls the PLL loop divider. 0 - Fout=Fref*20; 1 - Fout=Fref*22.
func (r *RegisterPllusb2setType) SetDivselect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb2setFieldDivselectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb2setFieldDivselectMask)
	}
}

const (
	RegisterPllusb2setFieldEnusbclksShift = 6
	RegisterPllusb2setFieldEnusbclksMask  = 0x40
)

// GetEnusbclks 0: 8-phase PLL outputs for USBPHY1 are powered down
func (r *RegisterPllusb2setType) GetEnusbclks() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb2setFieldEnusbclksMask) != 0
}

// SetEnusbclks 0: 8-phase PLL outputs for USBPHY1 are powered down
func (r *RegisterPllusb2setType) SetEnusbclks(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb2setFieldEnusbclksMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb2setFieldEnusbclksMask)
	}
}

const (
	RegisterPllusb2setFieldPowerShift = 12
	RegisterPllusb2setFieldPowerMask  = 0x1000
)

// GetPower Powers up the PLL. This bit will be set automatically when USBPHY1 remote wakeup event happens.
func (r *RegisterPllusb2setType) GetPower() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb2setFieldPowerMask) != 0
}

// SetPower Powers up the PLL. This bit will be set automatically when USBPHY1 remote wakeup event happens.
func (r *RegisterPllusb2setType) SetPower(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb2setFieldPowerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb2setFieldPowerMask)
	}
}

const (
	RegisterPllusb2setFieldEnableShift = 13
	RegisterPllusb2setFieldEnableMask  = 0x2000
)

// GetEnable Enable the PLL clock output.
func (r *RegisterPllusb2setType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb2setFieldEnableMask) != 0
}

// SetEnable Enable the PLL clock output.
func (r *RegisterPllusb2setType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb2setFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb2setFieldEnableMask)
	}
}

type RegisterPllusb2setFieldBypass_clk_srcEnumType uint8

const (
	// RegisterPllusb2setFieldBypassclksrcEnumRef_clk_24m Select the 24MHz oscillator as source.
	RegisterPllusb2setFieldBypassclksrcEnumRef_clk_24m RegisterPllusb2setFieldBypass_clk_srcEnumType = 0x0

	// RegisterPllusb2setFieldBypassclksrcEnumClk1 Select the CLK1_N / CLK1_P as source.
	RegisterPllusb2setFieldBypassclksrcEnumClk1 RegisterPllusb2setFieldBypass_clk_srcEnumType = 0x1

	RegisterPllusb2setFieldBypassclksrcShift = 14
	RegisterPllusb2setFieldBypassclksrcMask  = 0xc000
)

// GetBypassclksrc Determines the bypass source.
func (r *RegisterPllusb2setType) GetBypassclksrc() RegisterPllusb2setFieldBypass_clk_srcEnumType {
	return RegisterPllusb2setFieldBypass_clk_srcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllusb2setFieldBypassclksrcMask) >> RegisterPllusb2setFieldBypassclksrcShift)
}

// SetBypassclksrc Determines the bypass source.
func (r *RegisterPllusb2setType) SetBypassclksrc(value RegisterPllusb2setFieldBypass_clk_srcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllusb2setFieldBypassclksrcMask)|(uint32(value)<<RegisterPllusb2setFieldBypassclksrcShift))
}

const (
	RegisterPllusb2setFieldBypassShift = 16
	RegisterPllusb2setFieldBypassMask  = 0x10000
)

// GetBypass Bypass the PLL.
func (r *RegisterPllusb2setType) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb2setFieldBypassMask) != 0
}

// SetBypass Bypass the PLL.
func (r *RegisterPllusb2setType) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb2setFieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb2setFieldBypassMask)
	}
}

const (
	RegisterPllusb2setFieldLockShift = 31
	RegisterPllusb2setFieldLockMask  = 0x80000000
)

// GetLock 1 - PLL is currently locked. 0 - PLL is not currently locked.
func (r *RegisterPllusb2setType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb2setFieldLockMask) != 0
}

// RegisterPllusb2clrType Analog USB2 480MHz PLL Control Register
type RegisterPllusb2clrType uint32

func (r *RegisterPllusb2clrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllusb2clrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllusb2clrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllusb2clrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllusb2clrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllusb2clrFieldDivselectShift = 1
	RegisterPllusb2clrFieldDivselectMask  = 0x2
)

// GetDivselect This field controls the PLL loop divider. 0 - Fout=Fref*20; 1 - Fout=Fref*22.
func (r *RegisterPllusb2clrType) GetDivselect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb2clrFieldDivselectMask) != 0
}

// SetDivselect This field controls the PLL loop divider. 0 - Fout=Fref*20; 1 - Fout=Fref*22.
func (r *RegisterPllusb2clrType) SetDivselect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb2clrFieldDivselectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb2clrFieldDivselectMask)
	}
}

const (
	RegisterPllusb2clrFieldEnusbclksShift = 6
	RegisterPllusb2clrFieldEnusbclksMask  = 0x40
)

// GetEnusbclks 0: 8-phase PLL outputs for USBPHY1 are powered down
func (r *RegisterPllusb2clrType) GetEnusbclks() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb2clrFieldEnusbclksMask) != 0
}

// SetEnusbclks 0: 8-phase PLL outputs for USBPHY1 are powered down
func (r *RegisterPllusb2clrType) SetEnusbclks(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb2clrFieldEnusbclksMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb2clrFieldEnusbclksMask)
	}
}

const (
	RegisterPllusb2clrFieldPowerShift = 12
	RegisterPllusb2clrFieldPowerMask  = 0x1000
)

// GetPower Powers up the PLL. This bit will be set automatically when USBPHY1 remote wakeup event happens.
func (r *RegisterPllusb2clrType) GetPower() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb2clrFieldPowerMask) != 0
}

// SetPower Powers up the PLL. This bit will be set automatically when USBPHY1 remote wakeup event happens.
func (r *RegisterPllusb2clrType) SetPower(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb2clrFieldPowerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb2clrFieldPowerMask)
	}
}

const (
	RegisterPllusb2clrFieldEnableShift = 13
	RegisterPllusb2clrFieldEnableMask  = 0x2000
)

// GetEnable Enable the PLL clock output.
func (r *RegisterPllusb2clrType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb2clrFieldEnableMask) != 0
}

// SetEnable Enable the PLL clock output.
func (r *RegisterPllusb2clrType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb2clrFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb2clrFieldEnableMask)
	}
}

type RegisterPllusb2clrFieldBypass_clk_srcEnumType uint8

const (
	// RegisterPllusb2clrFieldBypassclksrcEnumRef_clk_24m Select the 24MHz oscillator as source.
	RegisterPllusb2clrFieldBypassclksrcEnumRef_clk_24m RegisterPllusb2clrFieldBypass_clk_srcEnumType = 0x0

	// RegisterPllusb2clrFieldBypassclksrcEnumClk1 Select the CLK1_N / CLK1_P as source.
	RegisterPllusb2clrFieldBypassclksrcEnumClk1 RegisterPllusb2clrFieldBypass_clk_srcEnumType = 0x1

	RegisterPllusb2clrFieldBypassclksrcShift = 14
	RegisterPllusb2clrFieldBypassclksrcMask  = 0xc000
)

// GetBypassclksrc Determines the bypass source.
func (r *RegisterPllusb2clrType) GetBypassclksrc() RegisterPllusb2clrFieldBypass_clk_srcEnumType {
	return RegisterPllusb2clrFieldBypass_clk_srcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllusb2clrFieldBypassclksrcMask) >> RegisterPllusb2clrFieldBypassclksrcShift)
}

// SetBypassclksrc Determines the bypass source.
func (r *RegisterPllusb2clrType) SetBypassclksrc(value RegisterPllusb2clrFieldBypass_clk_srcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllusb2clrFieldBypassclksrcMask)|(uint32(value)<<RegisterPllusb2clrFieldBypassclksrcShift))
}

const (
	RegisterPllusb2clrFieldBypassShift = 16
	RegisterPllusb2clrFieldBypassMask  = 0x10000
)

// GetBypass Bypass the PLL.
func (r *RegisterPllusb2clrType) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb2clrFieldBypassMask) != 0
}

// SetBypass Bypass the PLL.
func (r *RegisterPllusb2clrType) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb2clrFieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb2clrFieldBypassMask)
	}
}

const (
	RegisterPllusb2clrFieldLockShift = 31
	RegisterPllusb2clrFieldLockMask  = 0x80000000
)

// GetLock 1 - PLL is currently locked. 0 - PLL is not currently locked.
func (r *RegisterPllusb2clrType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb2clrFieldLockMask) != 0
}

// RegisterPllusb2togType Analog USB2 480MHz PLL Control Register
type RegisterPllusb2togType uint32

func (r *RegisterPllusb2togType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllusb2togType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllusb2togType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllusb2togType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllusb2togType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllusb2togFieldDivselectShift = 1
	RegisterPllusb2togFieldDivselectMask  = 0x2
)

// GetDivselect This field controls the PLL loop divider. 0 - Fout=Fref*20; 1 - Fout=Fref*22.
func (r *RegisterPllusb2togType) GetDivselect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb2togFieldDivselectMask) != 0
}

// SetDivselect This field controls the PLL loop divider. 0 - Fout=Fref*20; 1 - Fout=Fref*22.
func (r *RegisterPllusb2togType) SetDivselect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb2togFieldDivselectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb2togFieldDivselectMask)
	}
}

const (
	RegisterPllusb2togFieldEnusbclksShift = 6
	RegisterPllusb2togFieldEnusbclksMask  = 0x40
)

// GetEnusbclks 0: 8-phase PLL outputs for USBPHY1 are powered down
func (r *RegisterPllusb2togType) GetEnusbclks() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb2togFieldEnusbclksMask) != 0
}

// SetEnusbclks 0: 8-phase PLL outputs for USBPHY1 are powered down
func (r *RegisterPllusb2togType) SetEnusbclks(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb2togFieldEnusbclksMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb2togFieldEnusbclksMask)
	}
}

const (
	RegisterPllusb2togFieldPowerShift = 12
	RegisterPllusb2togFieldPowerMask  = 0x1000
)

// GetPower Powers up the PLL. This bit will be set automatically when USBPHY1 remote wakeup event happens.
func (r *RegisterPllusb2togType) GetPower() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb2togFieldPowerMask) != 0
}

// SetPower Powers up the PLL. This bit will be set automatically when USBPHY1 remote wakeup event happens.
func (r *RegisterPllusb2togType) SetPower(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb2togFieldPowerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb2togFieldPowerMask)
	}
}

const (
	RegisterPllusb2togFieldEnableShift = 13
	RegisterPllusb2togFieldEnableMask  = 0x2000
)

// GetEnable Enable the PLL clock output.
func (r *RegisterPllusb2togType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb2togFieldEnableMask) != 0
}

// SetEnable Enable the PLL clock output.
func (r *RegisterPllusb2togType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb2togFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb2togFieldEnableMask)
	}
}

type RegisterPllusb2togFieldBypass_clk_srcEnumType uint8

const (
	// RegisterPllusb2togFieldBypassclksrcEnumRef_clk_24m Select the 24MHz oscillator as source.
	RegisterPllusb2togFieldBypassclksrcEnumRef_clk_24m RegisterPllusb2togFieldBypass_clk_srcEnumType = 0x0

	// RegisterPllusb2togFieldBypassclksrcEnumClk1 Select the CLK1_N / CLK1_P as source.
	RegisterPllusb2togFieldBypassclksrcEnumClk1 RegisterPllusb2togFieldBypass_clk_srcEnumType = 0x1

	RegisterPllusb2togFieldBypassclksrcShift = 14
	RegisterPllusb2togFieldBypassclksrcMask  = 0xc000
)

// GetBypassclksrc Determines the bypass source.
func (r *RegisterPllusb2togType) GetBypassclksrc() RegisterPllusb2togFieldBypass_clk_srcEnumType {
	return RegisterPllusb2togFieldBypass_clk_srcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllusb2togFieldBypassclksrcMask) >> RegisterPllusb2togFieldBypassclksrcShift)
}

// SetBypassclksrc Determines the bypass source.
func (r *RegisterPllusb2togType) SetBypassclksrc(value RegisterPllusb2togFieldBypass_clk_srcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllusb2togFieldBypassclksrcMask)|(uint32(value)<<RegisterPllusb2togFieldBypassclksrcShift))
}

const (
	RegisterPllusb2togFieldBypassShift = 16
	RegisterPllusb2togFieldBypassMask  = 0x10000
)

// GetBypass Bypass the PLL.
func (r *RegisterPllusb2togType) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb2togFieldBypassMask) != 0
}

// SetBypass Bypass the PLL.
func (r *RegisterPllusb2togType) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusb2togFieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusb2togFieldBypassMask)
	}
}

const (
	RegisterPllusb2togFieldLockShift = 31
	RegisterPllusb2togFieldLockMask  = 0x80000000
)

// GetLock 1 - PLL is currently locked. 0 - PLL is not currently locked.
func (r *RegisterPllusb2togType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusb2togFieldLockMask) != 0
}

// RegisterPllsysType Analog System PLL Control Register
type RegisterPllsysType uint32

func (r *RegisterPllsysType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllsysType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllsysType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllsysType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllsysType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllsysFieldDivselectShift = 0
	RegisterPllsysFieldDivselectMask  = 0x1
)

// GetDivselect This field controls the PLL loop divider. 0 - Fout=Fref*20; 1 - Fout=Fref*22.
func (r *RegisterPllsysType) GetDivselect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllsysFieldDivselectMask) != 0
}

// SetDivselect This field controls the PLL loop divider. 0 - Fout=Fref*20; 1 - Fout=Fref*22.
func (r *RegisterPllsysType) SetDivselect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllsysFieldDivselectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllsysFieldDivselectMask)
	}
}

const (
	RegisterPllsysFieldPowerdownShift = 12
	RegisterPllsysFieldPowerdownMask  = 0x1000
)

// GetPowerdown Powers down the PLL.
func (r *RegisterPllsysType) GetPowerdown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllsysFieldPowerdownMask) != 0
}

// SetPowerdown Powers down the PLL.
func (r *RegisterPllsysType) SetPowerdown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllsysFieldPowerdownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllsysFieldPowerdownMask)
	}
}

const (
	RegisterPllsysFieldEnableShift = 13
	RegisterPllsysFieldEnableMask  = 0x2000
)

// GetEnable Enable PLL output
func (r *RegisterPllsysType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllsysFieldEnableMask) != 0
}

// SetEnable Enable PLL output
func (r *RegisterPllsysType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllsysFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllsysFieldEnableMask)
	}
}

type RegisterPllsysFieldBypass_clk_srcEnumType uint8

const (
	// RegisterPllsysFieldBypassclksrcEnumRef_clk_24m Select the 24MHz oscillator as source.
	RegisterPllsysFieldBypassclksrcEnumRef_clk_24m RegisterPllsysFieldBypass_clk_srcEnumType = 0x0

	// RegisterPllsysFieldBypassclksrcEnumClk1 Select the CLK1_N / CLK1_P as source.
	RegisterPllsysFieldBypassclksrcEnumClk1 RegisterPllsysFieldBypass_clk_srcEnumType = 0x1

	RegisterPllsysFieldBypassclksrcShift = 14
	RegisterPllsysFieldBypassclksrcMask  = 0xc000
)

// GetBypassclksrc Determines the bypass source.
func (r *RegisterPllsysType) GetBypassclksrc() RegisterPllsysFieldBypass_clk_srcEnumType {
	return RegisterPllsysFieldBypass_clk_srcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllsysFieldBypassclksrcMask) >> RegisterPllsysFieldBypassclksrcShift)
}

// SetBypassclksrc Determines the bypass source.
func (r *RegisterPllsysType) SetBypassclksrc(value RegisterPllsysFieldBypass_clk_srcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllsysFieldBypassclksrcMask)|(uint32(value)<<RegisterPllsysFieldBypassclksrcShift))
}

const (
	RegisterPllsysFieldBypassShift = 16
	RegisterPllsysFieldBypassMask  = 0x10000
)

// GetBypass Bypass the PLL.
func (r *RegisterPllsysType) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllsysFieldBypassMask) != 0
}

// SetBypass Bypass the PLL.
func (r *RegisterPllsysType) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllsysFieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllsysFieldBypassMask)
	}
}

const (
	RegisterPllsysFieldLockShift = 31
	RegisterPllsysFieldLockMask  = 0x80000000
)

// GetLock 1 - PLL is currently locked; 0 - PLL is not currently locked.
func (r *RegisterPllsysType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllsysFieldLockMask) != 0
}

// RegisterPllsyssetType Analog System PLL Control Register
type RegisterPllsyssetType uint32

func (r *RegisterPllsyssetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllsyssetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllsyssetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllsyssetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllsyssetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllsyssetFieldDivselectShift = 0
	RegisterPllsyssetFieldDivselectMask  = 0x1
)

// GetDivselect This field controls the PLL loop divider. 0 - Fout=Fref*20; 1 - Fout=Fref*22.
func (r *RegisterPllsyssetType) GetDivselect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllsyssetFieldDivselectMask) != 0
}

// SetDivselect This field controls the PLL loop divider. 0 - Fout=Fref*20; 1 - Fout=Fref*22.
func (r *RegisterPllsyssetType) SetDivselect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllsyssetFieldDivselectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllsyssetFieldDivselectMask)
	}
}

const (
	RegisterPllsyssetFieldPowerdownShift = 12
	RegisterPllsyssetFieldPowerdownMask  = 0x1000
)

// GetPowerdown Powers down the PLL.
func (r *RegisterPllsyssetType) GetPowerdown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllsyssetFieldPowerdownMask) != 0
}

// SetPowerdown Powers down the PLL.
func (r *RegisterPllsyssetType) SetPowerdown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllsyssetFieldPowerdownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllsyssetFieldPowerdownMask)
	}
}

const (
	RegisterPllsyssetFieldEnableShift = 13
	RegisterPllsyssetFieldEnableMask  = 0x2000
)

// GetEnable Enable PLL output
func (r *RegisterPllsyssetType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllsyssetFieldEnableMask) != 0
}

// SetEnable Enable PLL output
func (r *RegisterPllsyssetType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllsyssetFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllsyssetFieldEnableMask)
	}
}

type RegisterPllsyssetFieldBypass_clk_srcEnumType uint8

const (
	// RegisterPllsyssetFieldBypassclksrcEnumRef_clk_24m Select the 24MHz oscillator as source.
	RegisterPllsyssetFieldBypassclksrcEnumRef_clk_24m RegisterPllsyssetFieldBypass_clk_srcEnumType = 0x0

	// RegisterPllsyssetFieldBypassclksrcEnumClk1 Select the CLK1_N / CLK1_P as source.
	RegisterPllsyssetFieldBypassclksrcEnumClk1 RegisterPllsyssetFieldBypass_clk_srcEnumType = 0x1

	RegisterPllsyssetFieldBypassclksrcShift = 14
	RegisterPllsyssetFieldBypassclksrcMask  = 0xc000
)

// GetBypassclksrc Determines the bypass source.
func (r *RegisterPllsyssetType) GetBypassclksrc() RegisterPllsyssetFieldBypass_clk_srcEnumType {
	return RegisterPllsyssetFieldBypass_clk_srcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllsyssetFieldBypassclksrcMask) >> RegisterPllsyssetFieldBypassclksrcShift)
}

// SetBypassclksrc Determines the bypass source.
func (r *RegisterPllsyssetType) SetBypassclksrc(value RegisterPllsyssetFieldBypass_clk_srcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllsyssetFieldBypassclksrcMask)|(uint32(value)<<RegisterPllsyssetFieldBypassclksrcShift))
}

const (
	RegisterPllsyssetFieldBypassShift = 16
	RegisterPllsyssetFieldBypassMask  = 0x10000
)

// GetBypass Bypass the PLL.
func (r *RegisterPllsyssetType) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllsyssetFieldBypassMask) != 0
}

// SetBypass Bypass the PLL.
func (r *RegisterPllsyssetType) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllsyssetFieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllsyssetFieldBypassMask)
	}
}

const (
	RegisterPllsyssetFieldLockShift = 31
	RegisterPllsyssetFieldLockMask  = 0x80000000
)

// GetLock 1 - PLL is currently locked; 0 - PLL is not currently locked.
func (r *RegisterPllsyssetType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllsyssetFieldLockMask) != 0
}

// RegisterPllsysclrType Analog System PLL Control Register
type RegisterPllsysclrType uint32

func (r *RegisterPllsysclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllsysclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllsysclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllsysclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllsysclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllsysclrFieldDivselectShift = 0
	RegisterPllsysclrFieldDivselectMask  = 0x1
)

// GetDivselect This field controls the PLL loop divider. 0 - Fout=Fref*20; 1 - Fout=Fref*22.
func (r *RegisterPllsysclrType) GetDivselect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllsysclrFieldDivselectMask) != 0
}

// SetDivselect This field controls the PLL loop divider. 0 - Fout=Fref*20; 1 - Fout=Fref*22.
func (r *RegisterPllsysclrType) SetDivselect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllsysclrFieldDivselectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllsysclrFieldDivselectMask)
	}
}

const (
	RegisterPllsysclrFieldPowerdownShift = 12
	RegisterPllsysclrFieldPowerdownMask  = 0x1000
)

// GetPowerdown Powers down the PLL.
func (r *RegisterPllsysclrType) GetPowerdown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllsysclrFieldPowerdownMask) != 0
}

// SetPowerdown Powers down the PLL.
func (r *RegisterPllsysclrType) SetPowerdown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllsysclrFieldPowerdownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllsysclrFieldPowerdownMask)
	}
}

const (
	RegisterPllsysclrFieldEnableShift = 13
	RegisterPllsysclrFieldEnableMask  = 0x2000
)

// GetEnable Enable PLL output
func (r *RegisterPllsysclrType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllsysclrFieldEnableMask) != 0
}

// SetEnable Enable PLL output
func (r *RegisterPllsysclrType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllsysclrFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllsysclrFieldEnableMask)
	}
}

type RegisterPllsysclrFieldBypass_clk_srcEnumType uint8

const (
	// RegisterPllsysclrFieldBypassclksrcEnumRef_clk_24m Select the 24MHz oscillator as source.
	RegisterPllsysclrFieldBypassclksrcEnumRef_clk_24m RegisterPllsysclrFieldBypass_clk_srcEnumType = 0x0

	// RegisterPllsysclrFieldBypassclksrcEnumClk1 Select the CLK1_N / CLK1_P as source.
	RegisterPllsysclrFieldBypassclksrcEnumClk1 RegisterPllsysclrFieldBypass_clk_srcEnumType = 0x1

	RegisterPllsysclrFieldBypassclksrcShift = 14
	RegisterPllsysclrFieldBypassclksrcMask  = 0xc000
)

// GetBypassclksrc Determines the bypass source.
func (r *RegisterPllsysclrType) GetBypassclksrc() RegisterPllsysclrFieldBypass_clk_srcEnumType {
	return RegisterPllsysclrFieldBypass_clk_srcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllsysclrFieldBypassclksrcMask) >> RegisterPllsysclrFieldBypassclksrcShift)
}

// SetBypassclksrc Determines the bypass source.
func (r *RegisterPllsysclrType) SetBypassclksrc(value RegisterPllsysclrFieldBypass_clk_srcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllsysclrFieldBypassclksrcMask)|(uint32(value)<<RegisterPllsysclrFieldBypassclksrcShift))
}

const (
	RegisterPllsysclrFieldBypassShift = 16
	RegisterPllsysclrFieldBypassMask  = 0x10000
)

// GetBypass Bypass the PLL.
func (r *RegisterPllsysclrType) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllsysclrFieldBypassMask) != 0
}

// SetBypass Bypass the PLL.
func (r *RegisterPllsysclrType) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllsysclrFieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllsysclrFieldBypassMask)
	}
}

const (
	RegisterPllsysclrFieldLockShift = 31
	RegisterPllsysclrFieldLockMask  = 0x80000000
)

// GetLock 1 - PLL is currently locked; 0 - PLL is not currently locked.
func (r *RegisterPllsysclrType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllsysclrFieldLockMask) != 0
}

// RegisterPllsystogType Analog System PLL Control Register
type RegisterPllsystogType uint32

func (r *RegisterPllsystogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllsystogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllsystogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllsystogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllsystogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllsystogFieldDivselectShift = 0
	RegisterPllsystogFieldDivselectMask  = 0x1
)

// GetDivselect This field controls the PLL loop divider. 0 - Fout=Fref*20; 1 - Fout=Fref*22.
func (r *RegisterPllsystogType) GetDivselect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllsystogFieldDivselectMask) != 0
}

// SetDivselect This field controls the PLL loop divider. 0 - Fout=Fref*20; 1 - Fout=Fref*22.
func (r *RegisterPllsystogType) SetDivselect(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllsystogFieldDivselectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllsystogFieldDivselectMask)
	}
}

const (
	RegisterPllsystogFieldPowerdownShift = 12
	RegisterPllsystogFieldPowerdownMask  = 0x1000
)

// GetPowerdown Powers down the PLL.
func (r *RegisterPllsystogType) GetPowerdown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllsystogFieldPowerdownMask) != 0
}

// SetPowerdown Powers down the PLL.
func (r *RegisterPllsystogType) SetPowerdown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllsystogFieldPowerdownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllsystogFieldPowerdownMask)
	}
}

const (
	RegisterPllsystogFieldEnableShift = 13
	RegisterPllsystogFieldEnableMask  = 0x2000
)

// GetEnable Enable PLL output
func (r *RegisterPllsystogType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllsystogFieldEnableMask) != 0
}

// SetEnable Enable PLL output
func (r *RegisterPllsystogType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllsystogFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllsystogFieldEnableMask)
	}
}

type RegisterPllsystogFieldBypass_clk_srcEnumType uint8

const (
	// RegisterPllsystogFieldBypassclksrcEnumRef_clk_24m Select the 24MHz oscillator as source.
	RegisterPllsystogFieldBypassclksrcEnumRef_clk_24m RegisterPllsystogFieldBypass_clk_srcEnumType = 0x0

	// RegisterPllsystogFieldBypassclksrcEnumClk1 Select the CLK1_N / CLK1_P as source.
	RegisterPllsystogFieldBypassclksrcEnumClk1 RegisterPllsystogFieldBypass_clk_srcEnumType = 0x1

	RegisterPllsystogFieldBypassclksrcShift = 14
	RegisterPllsystogFieldBypassclksrcMask  = 0xc000
)

// GetBypassclksrc Determines the bypass source.
func (r *RegisterPllsystogType) GetBypassclksrc() RegisterPllsystogFieldBypass_clk_srcEnumType {
	return RegisterPllsystogFieldBypass_clk_srcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllsystogFieldBypassclksrcMask) >> RegisterPllsystogFieldBypassclksrcShift)
}

// SetBypassclksrc Determines the bypass source.
func (r *RegisterPllsystogType) SetBypassclksrc(value RegisterPllsystogFieldBypass_clk_srcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllsystogFieldBypassclksrcMask)|(uint32(value)<<RegisterPllsystogFieldBypassclksrcShift))
}

const (
	RegisterPllsystogFieldBypassShift = 16
	RegisterPllsystogFieldBypassMask  = 0x10000
)

// GetBypass Bypass the PLL.
func (r *RegisterPllsystogType) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllsystogFieldBypassMask) != 0
}

// SetBypass Bypass the PLL.
func (r *RegisterPllsystogType) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllsystogFieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllsystogFieldBypassMask)
	}
}

const (
	RegisterPllsystogFieldLockShift = 31
	RegisterPllsystogFieldLockMask  = 0x80000000
)

// GetLock 1 - PLL is currently locked; 0 - PLL is not currently locked.
func (r *RegisterPllsystogType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllsystogFieldLockMask) != 0
}

// RegisterPllsysssType 528MHz System PLL Spread Spectrum Register
type RegisterPllsysssType uint32

func (r *RegisterPllsysssType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllsysssType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllsysssType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllsysssType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllsysssType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllsysssFieldStepShift = 0
	RegisterPllsysssFieldStepMask  = 0x7fff
)

// GetStep Frequency change step = step/CCM_ANALOG_PLL_SYS_DENOM[B]*24MHz.
func (r *RegisterPllsysssType) GetStep() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPllsysssFieldStepMask) >> RegisterPllsysssFieldStepShift)
}

// SetStep Frequency change step = step/CCM_ANALOG_PLL_SYS_DENOM[B]*24MHz.
func (r *RegisterPllsysssType) SetStep(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllsysssFieldStepMask)|(uint32(value)<<RegisterPllsysssFieldStepShift))
}

type RegisterPllsysssFieldEnableEnumType bool

const (
	// RegisterPllsysssFieldEnableEnumEnable_0 Spread spectrum modulation disabled
	RegisterPllsysssFieldEnableEnumEnable_0 RegisterPllsysssFieldEnableEnumType = false

	// RegisterPllsysssFieldEnableEnumEnable_1 Soread spectrum modulation enabled
	RegisterPllsysssFieldEnableEnumEnable_1 RegisterPllsysssFieldEnableEnumType = true

	RegisterPllsysssFieldEnableShift = 15
	RegisterPllsysssFieldEnableMask  = 0x8000
)

// GetEnable Enable bit
func (r *RegisterPllsysssType) GetEnable() RegisterPllsysssFieldEnableEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllsysssFieldEnableMask) != 0
}

// SetEnable Enable bit
func (r *RegisterPllsysssType) SetEnable(value RegisterPllsysssFieldEnableEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllsysssFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllsysssFieldEnableMask)
	}
}

const (
	RegisterPllsysssFieldStopShift = 16
	RegisterPllsysssFieldStopMask  = 0xffff0000
)

// GetStop Frequency change = stop/CCM_ANALOG_PLL_SYS_DENOM[B]*24MHz.
func (r *RegisterPllsysssType) GetStop() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPllsysssFieldStopMask) >> RegisterPllsysssFieldStopShift)
}

// SetStop Frequency change = stop/CCM_ANALOG_PLL_SYS_DENOM[B]*24MHz.
func (r *RegisterPllsysssType) SetStop(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllsysssFieldStopMask)|(uint32(value)<<RegisterPllsysssFieldStopShift))
}

// RegisterPllsysnumType Numerator of 528MHz System PLL Fractional Loop Divider Register
type RegisterPllsysnumType uint32

func (r *RegisterPllsysnumType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllsysnumType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllsysnumType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllsysnumType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllsysnumType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllsysnumFieldAShift = 0
	RegisterPllsysnumFieldAMask  = 0x3fffffff
)

// GetA 30 bit numerator (A) of fractional loop divider (signed integer).
func (r *RegisterPllsysnumType) GetA() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPllsysnumFieldAMask) >> RegisterPllsysnumFieldAShift)
}

// SetA 30 bit numerator (A) of fractional loop divider (signed integer).
func (r *RegisterPllsysnumType) SetA(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllsysnumFieldAMask)|(uint32(value)<<RegisterPllsysnumFieldAShift))
}

// RegisterPllsysdenomType Denominator of 528MHz System PLL Fractional Loop Divider Register
type RegisterPllsysdenomType uint32

func (r *RegisterPllsysdenomType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllsysdenomType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllsysdenomType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllsysdenomType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllsysdenomType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllsysdenomFieldBShift = 0
	RegisterPllsysdenomFieldBMask  = 0x3fffffff
)

// GetB 30 bit Denominator (B) of fractional loop divider (unsigned integer).
func (r *RegisterPllsysdenomType) GetB() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPllsysdenomFieldBMask) >> RegisterPllsysdenomFieldBShift)
}

// SetB 30 bit Denominator (B) of fractional loop divider (unsigned integer).
func (r *RegisterPllsysdenomType) SetB(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllsysdenomFieldBMask)|(uint32(value)<<RegisterPllsysdenomFieldBShift))
}

// RegisterPllaudioType Analog Audio PLL control Register
type RegisterPllaudioType uint32

func (r *RegisterPllaudioType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllaudioType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllaudioType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllaudioType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllaudioType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllaudioFieldDivselectShift = 0
	RegisterPllaudioFieldDivselectMask  = 0x7f
)

// GetDivselect This field controls the PLL loop divider. Valid range for DIV_SELECT divider value: 27~54.
func (r *RegisterPllaudioType) GetDivselect() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPllaudioFieldDivselectMask) >> RegisterPllaudioFieldDivselectShift)
}

// SetDivselect This field controls the PLL loop divider. Valid range for DIV_SELECT divider value: 27~54.
func (r *RegisterPllaudioType) SetDivselect(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllaudioFieldDivselectMask)|(uint32(value)<<RegisterPllaudioFieldDivselectShift))
}

const (
	RegisterPllaudioFieldPowerdownShift = 12
	RegisterPllaudioFieldPowerdownMask  = 0x1000
)

// GetPowerdown Powers down the PLL.
func (r *RegisterPllaudioType) GetPowerdown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllaudioFieldPowerdownMask) != 0
}

// SetPowerdown Powers down the PLL.
func (r *RegisterPllaudioType) SetPowerdown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllaudioFieldPowerdownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllaudioFieldPowerdownMask)
	}
}

const (
	RegisterPllaudioFieldEnableShift = 13
	RegisterPllaudioFieldEnableMask  = 0x2000
)

// GetEnable Enable PLL output
func (r *RegisterPllaudioType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllaudioFieldEnableMask) != 0
}

// SetEnable Enable PLL output
func (r *RegisterPllaudioType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllaudioFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllaudioFieldEnableMask)
	}
}

type RegisterPllaudioFieldBypass_clk_srcEnumType uint8

const (
	// RegisterPllaudioFieldBypassclksrcEnumRef_clk_24m Select the 24MHz oscillator as source.
	RegisterPllaudioFieldBypassclksrcEnumRef_clk_24m RegisterPllaudioFieldBypass_clk_srcEnumType = 0x0

	// RegisterPllaudioFieldBypassclksrcEnumClk1 Select the CLK1_N / CLK1_P as source.
	RegisterPllaudioFieldBypassclksrcEnumClk1 RegisterPllaudioFieldBypass_clk_srcEnumType = 0x1

	RegisterPllaudioFieldBypassclksrcShift = 14
	RegisterPllaudioFieldBypassclksrcMask  = 0xc000
)

// GetBypassclksrc Determines the bypass source.
func (r *RegisterPllaudioType) GetBypassclksrc() RegisterPllaudioFieldBypass_clk_srcEnumType {
	return RegisterPllaudioFieldBypass_clk_srcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllaudioFieldBypassclksrcMask) >> RegisterPllaudioFieldBypassclksrcShift)
}

// SetBypassclksrc Determines the bypass source.
func (r *RegisterPllaudioType) SetBypassclksrc(value RegisterPllaudioFieldBypass_clk_srcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllaudioFieldBypassclksrcMask)|(uint32(value)<<RegisterPllaudioFieldBypassclksrcShift))
}

const (
	RegisterPllaudioFieldBypassShift = 16
	RegisterPllaudioFieldBypassMask  = 0x10000
)

// GetBypass Bypass the PLL.
func (r *RegisterPllaudioType) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllaudioFieldBypassMask) != 0
}

// SetBypass Bypass the PLL.
func (r *RegisterPllaudioType) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllaudioFieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllaudioFieldBypassMask)
	}
}

type RegisterPllaudioFieldPost_div_selectEnumType uint8

const (
	// RegisterPllaudioFieldPostdivselectEnumPost_div_select_0 Divide by 4.
	RegisterPllaudioFieldPostdivselectEnumPost_div_select_0 RegisterPllaudioFieldPost_div_selectEnumType = 0x0

	// RegisterPllaudioFieldPostdivselectEnumPost_div_select_1 Divide by 2.
	RegisterPllaudioFieldPostdivselectEnumPost_div_select_1 RegisterPllaudioFieldPost_div_selectEnumType = 0x1

	// RegisterPllaudioFieldPostdivselectEnumPost_div_select_2 Divide by 1.
	RegisterPllaudioFieldPostdivselectEnumPost_div_select_2 RegisterPllaudioFieldPost_div_selectEnumType = 0x2

	RegisterPllaudioFieldPostdivselectShift = 19
	RegisterPllaudioFieldPostdivselectMask  = 0x180000
)

// GetPostdivselect These bits implement a divider after the PLL, but before the enable and bypass mux.
func (r *RegisterPllaudioType) GetPostdivselect() RegisterPllaudioFieldPost_div_selectEnumType {
	return RegisterPllaudioFieldPost_div_selectEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllaudioFieldPostdivselectMask) >> RegisterPllaudioFieldPostdivselectShift)
}

// SetPostdivselect These bits implement a divider after the PLL, but before the enable and bypass mux.
func (r *RegisterPllaudioType) SetPostdivselect(value RegisterPllaudioFieldPost_div_selectEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllaudioFieldPostdivselectMask)|(uint32(value)<<RegisterPllaudioFieldPostdivselectShift))
}

const (
	RegisterPllaudioFieldLockShift = 31
	RegisterPllaudioFieldLockMask  = 0x80000000
)

// GetLock 1 - PLL is currently locked. 0 - PLL is not currently locked.
func (r *RegisterPllaudioType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllaudioFieldLockMask) != 0
}

// RegisterPllaudiosetType Analog Audio PLL control Register
type RegisterPllaudiosetType uint32

func (r *RegisterPllaudiosetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllaudiosetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllaudiosetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllaudiosetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllaudiosetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllaudiosetFieldDivselectShift = 0
	RegisterPllaudiosetFieldDivselectMask  = 0x7f
)

// GetDivselect This field controls the PLL loop divider. Valid range for DIV_SELECT divider value: 27~54.
func (r *RegisterPllaudiosetType) GetDivselect() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPllaudiosetFieldDivselectMask) >> RegisterPllaudiosetFieldDivselectShift)
}

// SetDivselect This field controls the PLL loop divider. Valid range for DIV_SELECT divider value: 27~54.
func (r *RegisterPllaudiosetType) SetDivselect(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllaudiosetFieldDivselectMask)|(uint32(value)<<RegisterPllaudiosetFieldDivselectShift))
}

const (
	RegisterPllaudiosetFieldPowerdownShift = 12
	RegisterPllaudiosetFieldPowerdownMask  = 0x1000
)

// GetPowerdown Powers down the PLL.
func (r *RegisterPllaudiosetType) GetPowerdown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllaudiosetFieldPowerdownMask) != 0
}

// SetPowerdown Powers down the PLL.
func (r *RegisterPllaudiosetType) SetPowerdown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllaudiosetFieldPowerdownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllaudiosetFieldPowerdownMask)
	}
}

const (
	RegisterPllaudiosetFieldEnableShift = 13
	RegisterPllaudiosetFieldEnableMask  = 0x2000
)

// GetEnable Enable PLL output
func (r *RegisterPllaudiosetType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllaudiosetFieldEnableMask) != 0
}

// SetEnable Enable PLL output
func (r *RegisterPllaudiosetType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllaudiosetFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllaudiosetFieldEnableMask)
	}
}

type RegisterPllaudiosetFieldBypass_clk_srcEnumType uint8

const (
	// RegisterPllaudiosetFieldBypassclksrcEnumRef_clk_24m Select the 24MHz oscillator as source.
	RegisterPllaudiosetFieldBypassclksrcEnumRef_clk_24m RegisterPllaudiosetFieldBypass_clk_srcEnumType = 0x0

	// RegisterPllaudiosetFieldBypassclksrcEnumClk1 Select the CLK1_N / CLK1_P as source.
	RegisterPllaudiosetFieldBypassclksrcEnumClk1 RegisterPllaudiosetFieldBypass_clk_srcEnumType = 0x1

	RegisterPllaudiosetFieldBypassclksrcShift = 14
	RegisterPllaudiosetFieldBypassclksrcMask  = 0xc000
)

// GetBypassclksrc Determines the bypass source.
func (r *RegisterPllaudiosetType) GetBypassclksrc() RegisterPllaudiosetFieldBypass_clk_srcEnumType {
	return RegisterPllaudiosetFieldBypass_clk_srcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllaudiosetFieldBypassclksrcMask) >> RegisterPllaudiosetFieldBypassclksrcShift)
}

// SetBypassclksrc Determines the bypass source.
func (r *RegisterPllaudiosetType) SetBypassclksrc(value RegisterPllaudiosetFieldBypass_clk_srcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllaudiosetFieldBypassclksrcMask)|(uint32(value)<<RegisterPllaudiosetFieldBypassclksrcShift))
}

const (
	RegisterPllaudiosetFieldBypassShift = 16
	RegisterPllaudiosetFieldBypassMask  = 0x10000
)

// GetBypass Bypass the PLL.
func (r *RegisterPllaudiosetType) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllaudiosetFieldBypassMask) != 0
}

// SetBypass Bypass the PLL.
func (r *RegisterPllaudiosetType) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllaudiosetFieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllaudiosetFieldBypassMask)
	}
}

type RegisterPllaudiosetFieldPost_div_selectEnumType uint8

const (
	// RegisterPllaudiosetFieldPostdivselectEnumPost_div_select_0 Divide by 4.
	RegisterPllaudiosetFieldPostdivselectEnumPost_div_select_0 RegisterPllaudiosetFieldPost_div_selectEnumType = 0x0

	// RegisterPllaudiosetFieldPostdivselectEnumPost_div_select_1 Divide by 2.
	RegisterPllaudiosetFieldPostdivselectEnumPost_div_select_1 RegisterPllaudiosetFieldPost_div_selectEnumType = 0x1

	// RegisterPllaudiosetFieldPostdivselectEnumPost_div_select_2 Divide by 1.
	RegisterPllaudiosetFieldPostdivselectEnumPost_div_select_2 RegisterPllaudiosetFieldPost_div_selectEnumType = 0x2

	RegisterPllaudiosetFieldPostdivselectShift = 19
	RegisterPllaudiosetFieldPostdivselectMask  = 0x180000
)

// GetPostdivselect These bits implement a divider after the PLL, but before the enable and bypass mux.
func (r *RegisterPllaudiosetType) GetPostdivselect() RegisterPllaudiosetFieldPost_div_selectEnumType {
	return RegisterPllaudiosetFieldPost_div_selectEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllaudiosetFieldPostdivselectMask) >> RegisterPllaudiosetFieldPostdivselectShift)
}

// SetPostdivselect These bits implement a divider after the PLL, but before the enable and bypass mux.
func (r *RegisterPllaudiosetType) SetPostdivselect(value RegisterPllaudiosetFieldPost_div_selectEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllaudiosetFieldPostdivselectMask)|(uint32(value)<<RegisterPllaudiosetFieldPostdivselectShift))
}

const (
	RegisterPllaudiosetFieldLockShift = 31
	RegisterPllaudiosetFieldLockMask  = 0x80000000
)

// GetLock 1 - PLL is currently locked. 0 - PLL is not currently locked.
func (r *RegisterPllaudiosetType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllaudiosetFieldLockMask) != 0
}

// RegisterPllaudioclrType Analog Audio PLL control Register
type RegisterPllaudioclrType uint32

func (r *RegisterPllaudioclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllaudioclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllaudioclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllaudioclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllaudioclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllaudioclrFieldDivselectShift = 0
	RegisterPllaudioclrFieldDivselectMask  = 0x7f
)

// GetDivselect This field controls the PLL loop divider. Valid range for DIV_SELECT divider value: 27~54.
func (r *RegisterPllaudioclrType) GetDivselect() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPllaudioclrFieldDivselectMask) >> RegisterPllaudioclrFieldDivselectShift)
}

// SetDivselect This field controls the PLL loop divider. Valid range for DIV_SELECT divider value: 27~54.
func (r *RegisterPllaudioclrType) SetDivselect(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllaudioclrFieldDivselectMask)|(uint32(value)<<RegisterPllaudioclrFieldDivselectShift))
}

const (
	RegisterPllaudioclrFieldPowerdownShift = 12
	RegisterPllaudioclrFieldPowerdownMask  = 0x1000
)

// GetPowerdown Powers down the PLL.
func (r *RegisterPllaudioclrType) GetPowerdown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllaudioclrFieldPowerdownMask) != 0
}

// SetPowerdown Powers down the PLL.
func (r *RegisterPllaudioclrType) SetPowerdown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllaudioclrFieldPowerdownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllaudioclrFieldPowerdownMask)
	}
}

const (
	RegisterPllaudioclrFieldEnableShift = 13
	RegisterPllaudioclrFieldEnableMask  = 0x2000
)

// GetEnable Enable PLL output
func (r *RegisterPllaudioclrType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllaudioclrFieldEnableMask) != 0
}

// SetEnable Enable PLL output
func (r *RegisterPllaudioclrType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllaudioclrFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllaudioclrFieldEnableMask)
	}
}

type RegisterPllaudioclrFieldBypass_clk_srcEnumType uint8

const (
	// RegisterPllaudioclrFieldBypassclksrcEnumRef_clk_24m Select the 24MHz oscillator as source.
	RegisterPllaudioclrFieldBypassclksrcEnumRef_clk_24m RegisterPllaudioclrFieldBypass_clk_srcEnumType = 0x0

	// RegisterPllaudioclrFieldBypassclksrcEnumClk1 Select the CLK1_N / CLK1_P as source.
	RegisterPllaudioclrFieldBypassclksrcEnumClk1 RegisterPllaudioclrFieldBypass_clk_srcEnumType = 0x1

	RegisterPllaudioclrFieldBypassclksrcShift = 14
	RegisterPllaudioclrFieldBypassclksrcMask  = 0xc000
)

// GetBypassclksrc Determines the bypass source.
func (r *RegisterPllaudioclrType) GetBypassclksrc() RegisterPllaudioclrFieldBypass_clk_srcEnumType {
	return RegisterPllaudioclrFieldBypass_clk_srcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllaudioclrFieldBypassclksrcMask) >> RegisterPllaudioclrFieldBypassclksrcShift)
}

// SetBypassclksrc Determines the bypass source.
func (r *RegisterPllaudioclrType) SetBypassclksrc(value RegisterPllaudioclrFieldBypass_clk_srcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllaudioclrFieldBypassclksrcMask)|(uint32(value)<<RegisterPllaudioclrFieldBypassclksrcShift))
}

const (
	RegisterPllaudioclrFieldBypassShift = 16
	RegisterPllaudioclrFieldBypassMask  = 0x10000
)

// GetBypass Bypass the PLL.
func (r *RegisterPllaudioclrType) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllaudioclrFieldBypassMask) != 0
}

// SetBypass Bypass the PLL.
func (r *RegisterPllaudioclrType) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllaudioclrFieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllaudioclrFieldBypassMask)
	}
}

type RegisterPllaudioclrFieldPost_div_selectEnumType uint8

const (
	// RegisterPllaudioclrFieldPostdivselectEnumPost_div_select_0 Divide by 4.
	RegisterPllaudioclrFieldPostdivselectEnumPost_div_select_0 RegisterPllaudioclrFieldPost_div_selectEnumType = 0x0

	// RegisterPllaudioclrFieldPostdivselectEnumPost_div_select_1 Divide by 2.
	RegisterPllaudioclrFieldPostdivselectEnumPost_div_select_1 RegisterPllaudioclrFieldPost_div_selectEnumType = 0x1

	// RegisterPllaudioclrFieldPostdivselectEnumPost_div_select_2 Divide by 1.
	RegisterPllaudioclrFieldPostdivselectEnumPost_div_select_2 RegisterPllaudioclrFieldPost_div_selectEnumType = 0x2

	RegisterPllaudioclrFieldPostdivselectShift = 19
	RegisterPllaudioclrFieldPostdivselectMask  = 0x180000
)

// GetPostdivselect These bits implement a divider after the PLL, but before the enable and bypass mux.
func (r *RegisterPllaudioclrType) GetPostdivselect() RegisterPllaudioclrFieldPost_div_selectEnumType {
	return RegisterPllaudioclrFieldPost_div_selectEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllaudioclrFieldPostdivselectMask) >> RegisterPllaudioclrFieldPostdivselectShift)
}

// SetPostdivselect These bits implement a divider after the PLL, but before the enable and bypass mux.
func (r *RegisterPllaudioclrType) SetPostdivselect(value RegisterPllaudioclrFieldPost_div_selectEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllaudioclrFieldPostdivselectMask)|(uint32(value)<<RegisterPllaudioclrFieldPostdivselectShift))
}

const (
	RegisterPllaudioclrFieldLockShift = 31
	RegisterPllaudioclrFieldLockMask  = 0x80000000
)

// GetLock 1 - PLL is currently locked. 0 - PLL is not currently locked.
func (r *RegisterPllaudioclrType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllaudioclrFieldLockMask) != 0
}

// RegisterPllaudiotogType Analog Audio PLL control Register
type RegisterPllaudiotogType uint32

func (r *RegisterPllaudiotogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllaudiotogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllaudiotogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllaudiotogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllaudiotogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllaudiotogFieldDivselectShift = 0
	RegisterPllaudiotogFieldDivselectMask  = 0x7f
)

// GetDivselect This field controls the PLL loop divider. Valid range for DIV_SELECT divider value: 27~54.
func (r *RegisterPllaudiotogType) GetDivselect() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPllaudiotogFieldDivselectMask) >> RegisterPllaudiotogFieldDivselectShift)
}

// SetDivselect This field controls the PLL loop divider. Valid range for DIV_SELECT divider value: 27~54.
func (r *RegisterPllaudiotogType) SetDivselect(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllaudiotogFieldDivselectMask)|(uint32(value)<<RegisterPllaudiotogFieldDivselectShift))
}

const (
	RegisterPllaudiotogFieldPowerdownShift = 12
	RegisterPllaudiotogFieldPowerdownMask  = 0x1000
)

// GetPowerdown Powers down the PLL.
func (r *RegisterPllaudiotogType) GetPowerdown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllaudiotogFieldPowerdownMask) != 0
}

// SetPowerdown Powers down the PLL.
func (r *RegisterPllaudiotogType) SetPowerdown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllaudiotogFieldPowerdownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllaudiotogFieldPowerdownMask)
	}
}

const (
	RegisterPllaudiotogFieldEnableShift = 13
	RegisterPllaudiotogFieldEnableMask  = 0x2000
)

// GetEnable Enable PLL output
func (r *RegisterPllaudiotogType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllaudiotogFieldEnableMask) != 0
}

// SetEnable Enable PLL output
func (r *RegisterPllaudiotogType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllaudiotogFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllaudiotogFieldEnableMask)
	}
}

type RegisterPllaudiotogFieldBypass_clk_srcEnumType uint8

const (
	// RegisterPllaudiotogFieldBypassclksrcEnumRef_clk_24m Select the 24MHz oscillator as source.
	RegisterPllaudiotogFieldBypassclksrcEnumRef_clk_24m RegisterPllaudiotogFieldBypass_clk_srcEnumType = 0x0

	// RegisterPllaudiotogFieldBypassclksrcEnumClk1 Select the CLK1_N / CLK1_P as source.
	RegisterPllaudiotogFieldBypassclksrcEnumClk1 RegisterPllaudiotogFieldBypass_clk_srcEnumType = 0x1

	RegisterPllaudiotogFieldBypassclksrcShift = 14
	RegisterPllaudiotogFieldBypassclksrcMask  = 0xc000
)

// GetBypassclksrc Determines the bypass source.
func (r *RegisterPllaudiotogType) GetBypassclksrc() RegisterPllaudiotogFieldBypass_clk_srcEnumType {
	return RegisterPllaudiotogFieldBypass_clk_srcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllaudiotogFieldBypassclksrcMask) >> RegisterPllaudiotogFieldBypassclksrcShift)
}

// SetBypassclksrc Determines the bypass source.
func (r *RegisterPllaudiotogType) SetBypassclksrc(value RegisterPllaudiotogFieldBypass_clk_srcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllaudiotogFieldBypassclksrcMask)|(uint32(value)<<RegisterPllaudiotogFieldBypassclksrcShift))
}

const (
	RegisterPllaudiotogFieldBypassShift = 16
	RegisterPllaudiotogFieldBypassMask  = 0x10000
)

// GetBypass Bypass the PLL.
func (r *RegisterPllaudiotogType) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllaudiotogFieldBypassMask) != 0
}

// SetBypass Bypass the PLL.
func (r *RegisterPllaudiotogType) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllaudiotogFieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllaudiotogFieldBypassMask)
	}
}

type RegisterPllaudiotogFieldPost_div_selectEnumType uint8

const (
	// RegisterPllaudiotogFieldPostdivselectEnumPost_div_select_0 Divide by 4.
	RegisterPllaudiotogFieldPostdivselectEnumPost_div_select_0 RegisterPllaudiotogFieldPost_div_selectEnumType = 0x0

	// RegisterPllaudiotogFieldPostdivselectEnumPost_div_select_1 Divide by 2.
	RegisterPllaudiotogFieldPostdivselectEnumPost_div_select_1 RegisterPllaudiotogFieldPost_div_selectEnumType = 0x1

	// RegisterPllaudiotogFieldPostdivselectEnumPost_div_select_2 Divide by 1.
	RegisterPllaudiotogFieldPostdivselectEnumPost_div_select_2 RegisterPllaudiotogFieldPost_div_selectEnumType = 0x2

	RegisterPllaudiotogFieldPostdivselectShift = 19
	RegisterPllaudiotogFieldPostdivselectMask  = 0x180000
)

// GetPostdivselect These bits implement a divider after the PLL, but before the enable and bypass mux.
func (r *RegisterPllaudiotogType) GetPostdivselect() RegisterPllaudiotogFieldPost_div_selectEnumType {
	return RegisterPllaudiotogFieldPost_div_selectEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllaudiotogFieldPostdivselectMask) >> RegisterPllaudiotogFieldPostdivselectShift)
}

// SetPostdivselect These bits implement a divider after the PLL, but before the enable and bypass mux.
func (r *RegisterPllaudiotogType) SetPostdivselect(value RegisterPllaudiotogFieldPost_div_selectEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllaudiotogFieldPostdivselectMask)|(uint32(value)<<RegisterPllaudiotogFieldPostdivselectShift))
}

const (
	RegisterPllaudiotogFieldLockShift = 31
	RegisterPllaudiotogFieldLockMask  = 0x80000000
)

// GetLock 1 - PLL is currently locked. 0 - PLL is not currently locked.
func (r *RegisterPllaudiotogType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllaudiotogFieldLockMask) != 0
}

// RegisterPllaudionumType Numerator of Audio PLL Fractional Loop Divider Register
type RegisterPllaudionumType uint32

func (r *RegisterPllaudionumType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllaudionumType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllaudionumType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllaudionumType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllaudionumType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllaudionumFieldAShift = 0
	RegisterPllaudionumFieldAMask  = 0x3fffffff
)

// GetA 30 bit numerator of fractional loop divider.
func (r *RegisterPllaudionumType) GetA() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPllaudionumFieldAMask) >> RegisterPllaudionumFieldAShift)
}

// SetA 30 bit numerator of fractional loop divider.
func (r *RegisterPllaudionumType) SetA(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllaudionumFieldAMask)|(uint32(value)<<RegisterPllaudionumFieldAShift))
}

// RegisterPllaudiodenomType Denominator of Audio PLL Fractional Loop Divider Register
type RegisterPllaudiodenomType uint32

func (r *RegisterPllaudiodenomType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllaudiodenomType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllaudiodenomType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllaudiodenomType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllaudiodenomType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllaudiodenomFieldBShift = 0
	RegisterPllaudiodenomFieldBMask  = 0x3fffffff
)

// GetB 30 bit Denominator of fractional loop divider.
func (r *RegisterPllaudiodenomType) GetB() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPllaudiodenomFieldBMask) >> RegisterPllaudiodenomFieldBShift)
}

// SetB 30 bit Denominator of fractional loop divider.
func (r *RegisterPllaudiodenomType) SetB(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllaudiodenomFieldBMask)|(uint32(value)<<RegisterPllaudiodenomFieldBShift))
}

// RegisterPllvideoType Analog Video PLL control Register
type RegisterPllvideoType uint32

func (r *RegisterPllvideoType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllvideoType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllvideoType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllvideoType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllvideoType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllvideoFieldDivselectShift = 0
	RegisterPllvideoFieldDivselectMask  = 0x7f
)

// GetDivselect This field controls the PLL loop divider. Valid range for DIV_SELECT divider value: 27~54.
func (r *RegisterPllvideoType) GetDivselect() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPllvideoFieldDivselectMask) >> RegisterPllvideoFieldDivselectShift)
}

// SetDivselect This field controls the PLL loop divider. Valid range for DIV_SELECT divider value: 27~54.
func (r *RegisterPllvideoType) SetDivselect(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllvideoFieldDivselectMask)|(uint32(value)<<RegisterPllvideoFieldDivselectShift))
}

const (
	RegisterPllvideoFieldPowerdownShift = 12
	RegisterPllvideoFieldPowerdownMask  = 0x1000
)

// GetPowerdown Powers down the PLL.
func (r *RegisterPllvideoType) GetPowerdown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllvideoFieldPowerdownMask) != 0
}

// SetPowerdown Powers down the PLL.
func (r *RegisterPllvideoType) SetPowerdown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllvideoFieldPowerdownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllvideoFieldPowerdownMask)
	}
}

const (
	RegisterPllvideoFieldEnableShift = 13
	RegisterPllvideoFieldEnableMask  = 0x2000
)

// GetEnable Enalbe PLL output
func (r *RegisterPllvideoType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllvideoFieldEnableMask) != 0
}

// SetEnable Enalbe PLL output
func (r *RegisterPllvideoType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllvideoFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllvideoFieldEnableMask)
	}
}

type RegisterPllvideoFieldBypass_clk_srcEnumType uint8

const (
	// RegisterPllvideoFieldBypassclksrcEnumRef_clk_24m Select the 24MHz oscillator as source.
	RegisterPllvideoFieldBypassclksrcEnumRef_clk_24m RegisterPllvideoFieldBypass_clk_srcEnumType = 0x0

	// RegisterPllvideoFieldBypassclksrcEnumClk1 Select the CLK1_N / CLK1_P as source.
	RegisterPllvideoFieldBypassclksrcEnumClk1 RegisterPllvideoFieldBypass_clk_srcEnumType = 0x1

	RegisterPllvideoFieldBypassclksrcShift = 14
	RegisterPllvideoFieldBypassclksrcMask  = 0xc000
)

// GetBypassclksrc Determines the bypass source.
func (r *RegisterPllvideoType) GetBypassclksrc() RegisterPllvideoFieldBypass_clk_srcEnumType {
	return RegisterPllvideoFieldBypass_clk_srcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllvideoFieldBypassclksrcMask) >> RegisterPllvideoFieldBypassclksrcShift)
}

// SetBypassclksrc Determines the bypass source.
func (r *RegisterPllvideoType) SetBypassclksrc(value RegisterPllvideoFieldBypass_clk_srcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllvideoFieldBypassclksrcMask)|(uint32(value)<<RegisterPllvideoFieldBypassclksrcShift))
}

const (
	RegisterPllvideoFieldBypassShift = 16
	RegisterPllvideoFieldBypassMask  = 0x10000
)

// GetBypass Bypass the PLL.
func (r *RegisterPllvideoType) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllvideoFieldBypassMask) != 0
}

// SetBypass Bypass the PLL.
func (r *RegisterPllvideoType) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllvideoFieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllvideoFieldBypassMask)
	}
}

type RegisterPllvideoFieldPost_div_selectEnumType uint8

const (
	// RegisterPllvideoFieldPostdivselectEnumPost_div_select_0 Divide by 4.
	RegisterPllvideoFieldPostdivselectEnumPost_div_select_0 RegisterPllvideoFieldPost_div_selectEnumType = 0x0

	// RegisterPllvideoFieldPostdivselectEnumPost_div_select_1 Divide by 2.
	RegisterPllvideoFieldPostdivselectEnumPost_div_select_1 RegisterPllvideoFieldPost_div_selectEnumType = 0x1

	// RegisterPllvideoFieldPostdivselectEnumPost_div_select_2 Divide by 1.
	RegisterPllvideoFieldPostdivselectEnumPost_div_select_2 RegisterPllvideoFieldPost_div_selectEnumType = 0x2

	RegisterPllvideoFieldPostdivselectShift = 19
	RegisterPllvideoFieldPostdivselectMask  = 0x180000
)

// GetPostdivselect These bits implement a divider after the PLL, but before the enable and bypass mux.
func (r *RegisterPllvideoType) GetPostdivselect() RegisterPllvideoFieldPost_div_selectEnumType {
	return RegisterPllvideoFieldPost_div_selectEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllvideoFieldPostdivselectMask) >> RegisterPllvideoFieldPostdivselectShift)
}

// SetPostdivselect These bits implement a divider after the PLL, but before the enable and bypass mux.
func (r *RegisterPllvideoType) SetPostdivselect(value RegisterPllvideoFieldPost_div_selectEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllvideoFieldPostdivselectMask)|(uint32(value)<<RegisterPllvideoFieldPostdivselectShift))
}

const (
	RegisterPllvideoFieldLockShift = 31
	RegisterPllvideoFieldLockMask  = 0x80000000
)

// GetLock 1 - PLL is currently locked; 0 - PLL is not currently locked.
func (r *RegisterPllvideoType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllvideoFieldLockMask) != 0
}

// RegisterPllvideosetType Analog Video PLL control Register
type RegisterPllvideosetType uint32

func (r *RegisterPllvideosetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllvideosetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllvideosetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllvideosetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllvideosetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllvideosetFieldDivselectShift = 0
	RegisterPllvideosetFieldDivselectMask  = 0x7f
)

// GetDivselect This field controls the PLL loop divider. Valid range for DIV_SELECT divider value: 27~54.
func (r *RegisterPllvideosetType) GetDivselect() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPllvideosetFieldDivselectMask) >> RegisterPllvideosetFieldDivselectShift)
}

// SetDivselect This field controls the PLL loop divider. Valid range for DIV_SELECT divider value: 27~54.
func (r *RegisterPllvideosetType) SetDivselect(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllvideosetFieldDivselectMask)|(uint32(value)<<RegisterPllvideosetFieldDivselectShift))
}

const (
	RegisterPllvideosetFieldPowerdownShift = 12
	RegisterPllvideosetFieldPowerdownMask  = 0x1000
)

// GetPowerdown Powers down the PLL.
func (r *RegisterPllvideosetType) GetPowerdown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllvideosetFieldPowerdownMask) != 0
}

// SetPowerdown Powers down the PLL.
func (r *RegisterPllvideosetType) SetPowerdown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllvideosetFieldPowerdownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllvideosetFieldPowerdownMask)
	}
}

const (
	RegisterPllvideosetFieldEnableShift = 13
	RegisterPllvideosetFieldEnableMask  = 0x2000
)

// GetEnable Enalbe PLL output
func (r *RegisterPllvideosetType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllvideosetFieldEnableMask) != 0
}

// SetEnable Enalbe PLL output
func (r *RegisterPllvideosetType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllvideosetFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllvideosetFieldEnableMask)
	}
}

type RegisterPllvideosetFieldBypass_clk_srcEnumType uint8

const (
	// RegisterPllvideosetFieldBypassclksrcEnumRef_clk_24m Select the 24MHz oscillator as source.
	RegisterPllvideosetFieldBypassclksrcEnumRef_clk_24m RegisterPllvideosetFieldBypass_clk_srcEnumType = 0x0

	// RegisterPllvideosetFieldBypassclksrcEnumClk1 Select the CLK1_N / CLK1_P as source.
	RegisterPllvideosetFieldBypassclksrcEnumClk1 RegisterPllvideosetFieldBypass_clk_srcEnumType = 0x1

	RegisterPllvideosetFieldBypassclksrcShift = 14
	RegisterPllvideosetFieldBypassclksrcMask  = 0xc000
)

// GetBypassclksrc Determines the bypass source.
func (r *RegisterPllvideosetType) GetBypassclksrc() RegisterPllvideosetFieldBypass_clk_srcEnumType {
	return RegisterPllvideosetFieldBypass_clk_srcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllvideosetFieldBypassclksrcMask) >> RegisterPllvideosetFieldBypassclksrcShift)
}

// SetBypassclksrc Determines the bypass source.
func (r *RegisterPllvideosetType) SetBypassclksrc(value RegisterPllvideosetFieldBypass_clk_srcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllvideosetFieldBypassclksrcMask)|(uint32(value)<<RegisterPllvideosetFieldBypassclksrcShift))
}

const (
	RegisterPllvideosetFieldBypassShift = 16
	RegisterPllvideosetFieldBypassMask  = 0x10000
)

// GetBypass Bypass the PLL.
func (r *RegisterPllvideosetType) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllvideosetFieldBypassMask) != 0
}

// SetBypass Bypass the PLL.
func (r *RegisterPllvideosetType) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllvideosetFieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllvideosetFieldBypassMask)
	}
}

type RegisterPllvideosetFieldPost_div_selectEnumType uint8

const (
	// RegisterPllvideosetFieldPostdivselectEnumPost_div_select_0 Divide by 4.
	RegisterPllvideosetFieldPostdivselectEnumPost_div_select_0 RegisterPllvideosetFieldPost_div_selectEnumType = 0x0

	// RegisterPllvideosetFieldPostdivselectEnumPost_div_select_1 Divide by 2.
	RegisterPllvideosetFieldPostdivselectEnumPost_div_select_1 RegisterPllvideosetFieldPost_div_selectEnumType = 0x1

	// RegisterPllvideosetFieldPostdivselectEnumPost_div_select_2 Divide by 1.
	RegisterPllvideosetFieldPostdivselectEnumPost_div_select_2 RegisterPllvideosetFieldPost_div_selectEnumType = 0x2

	RegisterPllvideosetFieldPostdivselectShift = 19
	RegisterPllvideosetFieldPostdivselectMask  = 0x180000
)

// GetPostdivselect These bits implement a divider after the PLL, but before the enable and bypass mux.
func (r *RegisterPllvideosetType) GetPostdivselect() RegisterPllvideosetFieldPost_div_selectEnumType {
	return RegisterPllvideosetFieldPost_div_selectEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllvideosetFieldPostdivselectMask) >> RegisterPllvideosetFieldPostdivselectShift)
}

// SetPostdivselect These bits implement a divider after the PLL, but before the enable and bypass mux.
func (r *RegisterPllvideosetType) SetPostdivselect(value RegisterPllvideosetFieldPost_div_selectEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllvideosetFieldPostdivselectMask)|(uint32(value)<<RegisterPllvideosetFieldPostdivselectShift))
}

const (
	RegisterPllvideosetFieldLockShift = 31
	RegisterPllvideosetFieldLockMask  = 0x80000000
)

// GetLock 1 - PLL is currently locked; 0 - PLL is not currently locked.
func (r *RegisterPllvideosetType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllvideosetFieldLockMask) != 0
}

// RegisterPllvideoclrType Analog Video PLL control Register
type RegisterPllvideoclrType uint32

func (r *RegisterPllvideoclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllvideoclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllvideoclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllvideoclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllvideoclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllvideoclrFieldDivselectShift = 0
	RegisterPllvideoclrFieldDivselectMask  = 0x7f
)

// GetDivselect This field controls the PLL loop divider. Valid range for DIV_SELECT divider value: 27~54.
func (r *RegisterPllvideoclrType) GetDivselect() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPllvideoclrFieldDivselectMask) >> RegisterPllvideoclrFieldDivselectShift)
}

// SetDivselect This field controls the PLL loop divider. Valid range for DIV_SELECT divider value: 27~54.
func (r *RegisterPllvideoclrType) SetDivselect(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllvideoclrFieldDivselectMask)|(uint32(value)<<RegisterPllvideoclrFieldDivselectShift))
}

const (
	RegisterPllvideoclrFieldPowerdownShift = 12
	RegisterPllvideoclrFieldPowerdownMask  = 0x1000
)

// GetPowerdown Powers down the PLL.
func (r *RegisterPllvideoclrType) GetPowerdown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllvideoclrFieldPowerdownMask) != 0
}

// SetPowerdown Powers down the PLL.
func (r *RegisterPllvideoclrType) SetPowerdown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllvideoclrFieldPowerdownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllvideoclrFieldPowerdownMask)
	}
}

const (
	RegisterPllvideoclrFieldEnableShift = 13
	RegisterPllvideoclrFieldEnableMask  = 0x2000
)

// GetEnable Enalbe PLL output
func (r *RegisterPllvideoclrType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllvideoclrFieldEnableMask) != 0
}

// SetEnable Enalbe PLL output
func (r *RegisterPllvideoclrType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllvideoclrFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllvideoclrFieldEnableMask)
	}
}

type RegisterPllvideoclrFieldBypass_clk_srcEnumType uint8

const (
	// RegisterPllvideoclrFieldBypassclksrcEnumRef_clk_24m Select the 24MHz oscillator as source.
	RegisterPllvideoclrFieldBypassclksrcEnumRef_clk_24m RegisterPllvideoclrFieldBypass_clk_srcEnumType = 0x0

	// RegisterPllvideoclrFieldBypassclksrcEnumClk1 Select the CLK1_N / CLK1_P as source.
	RegisterPllvideoclrFieldBypassclksrcEnumClk1 RegisterPllvideoclrFieldBypass_clk_srcEnumType = 0x1

	RegisterPllvideoclrFieldBypassclksrcShift = 14
	RegisterPllvideoclrFieldBypassclksrcMask  = 0xc000
)

// GetBypassclksrc Determines the bypass source.
func (r *RegisterPllvideoclrType) GetBypassclksrc() RegisterPllvideoclrFieldBypass_clk_srcEnumType {
	return RegisterPllvideoclrFieldBypass_clk_srcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllvideoclrFieldBypassclksrcMask) >> RegisterPllvideoclrFieldBypassclksrcShift)
}

// SetBypassclksrc Determines the bypass source.
func (r *RegisterPllvideoclrType) SetBypassclksrc(value RegisterPllvideoclrFieldBypass_clk_srcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllvideoclrFieldBypassclksrcMask)|(uint32(value)<<RegisterPllvideoclrFieldBypassclksrcShift))
}

const (
	RegisterPllvideoclrFieldBypassShift = 16
	RegisterPllvideoclrFieldBypassMask  = 0x10000
)

// GetBypass Bypass the PLL.
func (r *RegisterPllvideoclrType) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllvideoclrFieldBypassMask) != 0
}

// SetBypass Bypass the PLL.
func (r *RegisterPllvideoclrType) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllvideoclrFieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllvideoclrFieldBypassMask)
	}
}

type RegisterPllvideoclrFieldPost_div_selectEnumType uint8

const (
	// RegisterPllvideoclrFieldPostdivselectEnumPost_div_select_0 Divide by 4.
	RegisterPllvideoclrFieldPostdivselectEnumPost_div_select_0 RegisterPllvideoclrFieldPost_div_selectEnumType = 0x0

	// RegisterPllvideoclrFieldPostdivselectEnumPost_div_select_1 Divide by 2.
	RegisterPllvideoclrFieldPostdivselectEnumPost_div_select_1 RegisterPllvideoclrFieldPost_div_selectEnumType = 0x1

	// RegisterPllvideoclrFieldPostdivselectEnumPost_div_select_2 Divide by 1.
	RegisterPllvideoclrFieldPostdivselectEnumPost_div_select_2 RegisterPllvideoclrFieldPost_div_selectEnumType = 0x2

	RegisterPllvideoclrFieldPostdivselectShift = 19
	RegisterPllvideoclrFieldPostdivselectMask  = 0x180000
)

// GetPostdivselect These bits implement a divider after the PLL, but before the enable and bypass mux.
func (r *RegisterPllvideoclrType) GetPostdivselect() RegisterPllvideoclrFieldPost_div_selectEnumType {
	return RegisterPllvideoclrFieldPost_div_selectEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllvideoclrFieldPostdivselectMask) >> RegisterPllvideoclrFieldPostdivselectShift)
}

// SetPostdivselect These bits implement a divider after the PLL, but before the enable and bypass mux.
func (r *RegisterPllvideoclrType) SetPostdivselect(value RegisterPllvideoclrFieldPost_div_selectEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllvideoclrFieldPostdivselectMask)|(uint32(value)<<RegisterPllvideoclrFieldPostdivselectShift))
}

const (
	RegisterPllvideoclrFieldLockShift = 31
	RegisterPllvideoclrFieldLockMask  = 0x80000000
)

// GetLock 1 - PLL is currently locked; 0 - PLL is not currently locked.
func (r *RegisterPllvideoclrType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllvideoclrFieldLockMask) != 0
}

// RegisterPllvideotogType Analog Video PLL control Register
type RegisterPllvideotogType uint32

func (r *RegisterPllvideotogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllvideotogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllvideotogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllvideotogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllvideotogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllvideotogFieldDivselectShift = 0
	RegisterPllvideotogFieldDivselectMask  = 0x7f
)

// GetDivselect This field controls the PLL loop divider. Valid range for DIV_SELECT divider value: 27~54.
func (r *RegisterPllvideotogType) GetDivselect() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPllvideotogFieldDivselectMask) >> RegisterPllvideotogFieldDivselectShift)
}

// SetDivselect This field controls the PLL loop divider. Valid range for DIV_SELECT divider value: 27~54.
func (r *RegisterPllvideotogType) SetDivselect(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllvideotogFieldDivselectMask)|(uint32(value)<<RegisterPllvideotogFieldDivselectShift))
}

const (
	RegisterPllvideotogFieldPowerdownShift = 12
	RegisterPllvideotogFieldPowerdownMask  = 0x1000
)

// GetPowerdown Powers down the PLL.
func (r *RegisterPllvideotogType) GetPowerdown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllvideotogFieldPowerdownMask) != 0
}

// SetPowerdown Powers down the PLL.
func (r *RegisterPllvideotogType) SetPowerdown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllvideotogFieldPowerdownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllvideotogFieldPowerdownMask)
	}
}

const (
	RegisterPllvideotogFieldEnableShift = 13
	RegisterPllvideotogFieldEnableMask  = 0x2000
)

// GetEnable Enalbe PLL output
func (r *RegisterPllvideotogType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllvideotogFieldEnableMask) != 0
}

// SetEnable Enalbe PLL output
func (r *RegisterPllvideotogType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllvideotogFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllvideotogFieldEnableMask)
	}
}

type RegisterPllvideotogFieldBypass_clk_srcEnumType uint8

const (
	// RegisterPllvideotogFieldBypassclksrcEnumRef_clk_24m Select the 24MHz oscillator as source.
	RegisterPllvideotogFieldBypassclksrcEnumRef_clk_24m RegisterPllvideotogFieldBypass_clk_srcEnumType = 0x0

	// RegisterPllvideotogFieldBypassclksrcEnumClk1 Select the CLK1_N / CLK1_P as source.
	RegisterPllvideotogFieldBypassclksrcEnumClk1 RegisterPllvideotogFieldBypass_clk_srcEnumType = 0x1

	RegisterPllvideotogFieldBypassclksrcShift = 14
	RegisterPllvideotogFieldBypassclksrcMask  = 0xc000
)

// GetBypassclksrc Determines the bypass source.
func (r *RegisterPllvideotogType) GetBypassclksrc() RegisterPllvideotogFieldBypass_clk_srcEnumType {
	return RegisterPllvideotogFieldBypass_clk_srcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllvideotogFieldBypassclksrcMask) >> RegisterPllvideotogFieldBypassclksrcShift)
}

// SetBypassclksrc Determines the bypass source.
func (r *RegisterPllvideotogType) SetBypassclksrc(value RegisterPllvideotogFieldBypass_clk_srcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllvideotogFieldBypassclksrcMask)|(uint32(value)<<RegisterPllvideotogFieldBypassclksrcShift))
}

const (
	RegisterPllvideotogFieldBypassShift = 16
	RegisterPllvideotogFieldBypassMask  = 0x10000
)

// GetBypass Bypass the PLL.
func (r *RegisterPllvideotogType) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllvideotogFieldBypassMask) != 0
}

// SetBypass Bypass the PLL.
func (r *RegisterPllvideotogType) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllvideotogFieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllvideotogFieldBypassMask)
	}
}

type RegisterPllvideotogFieldPost_div_selectEnumType uint8

const (
	// RegisterPllvideotogFieldPostdivselectEnumPost_div_select_0 Divide by 4.
	RegisterPllvideotogFieldPostdivselectEnumPost_div_select_0 RegisterPllvideotogFieldPost_div_selectEnumType = 0x0

	// RegisterPllvideotogFieldPostdivselectEnumPost_div_select_1 Divide by 2.
	RegisterPllvideotogFieldPostdivselectEnumPost_div_select_1 RegisterPllvideotogFieldPost_div_selectEnumType = 0x1

	// RegisterPllvideotogFieldPostdivselectEnumPost_div_select_2 Divide by 1.
	RegisterPllvideotogFieldPostdivselectEnumPost_div_select_2 RegisterPllvideotogFieldPost_div_selectEnumType = 0x2

	RegisterPllvideotogFieldPostdivselectShift = 19
	RegisterPllvideotogFieldPostdivselectMask  = 0x180000
)

// GetPostdivselect These bits implement a divider after the PLL, but before the enable and bypass mux.
func (r *RegisterPllvideotogType) GetPostdivselect() RegisterPllvideotogFieldPost_div_selectEnumType {
	return RegisterPllvideotogFieldPost_div_selectEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllvideotogFieldPostdivselectMask) >> RegisterPllvideotogFieldPostdivselectShift)
}

// SetPostdivselect These bits implement a divider after the PLL, but before the enable and bypass mux.
func (r *RegisterPllvideotogType) SetPostdivselect(value RegisterPllvideotogFieldPost_div_selectEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllvideotogFieldPostdivselectMask)|(uint32(value)<<RegisterPllvideotogFieldPostdivselectShift))
}

const (
	RegisterPllvideotogFieldLockShift = 31
	RegisterPllvideotogFieldLockMask  = 0x80000000
)

// GetLock 1 - PLL is currently locked; 0 - PLL is not currently locked.
func (r *RegisterPllvideotogType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllvideotogFieldLockMask) != 0
}

// RegisterPllvideonumType Numerator of Video PLL Fractional Loop Divider Register
type RegisterPllvideonumType uint32

func (r *RegisterPllvideonumType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllvideonumType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllvideonumType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllvideonumType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllvideonumType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllvideonumFieldAShift = 0
	RegisterPllvideonumFieldAMask  = 0x3fffffff
)

// GetA 30 bit numerator of fractional loop divider(Signed number), absolute value should be less than denominator
func (r *RegisterPllvideonumType) GetA() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPllvideonumFieldAMask) >> RegisterPllvideonumFieldAShift)
}

// SetA 30 bit numerator of fractional loop divider(Signed number), absolute value should be less than denominator
func (r *RegisterPllvideonumType) SetA(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllvideonumFieldAMask)|(uint32(value)<<RegisterPllvideonumFieldAShift))
}

// RegisterPllvideodenomType Denominator of Video PLL Fractional Loop Divider Register
type RegisterPllvideodenomType uint32

func (r *RegisterPllvideodenomType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllvideodenomType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllvideodenomType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllvideodenomType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllvideodenomType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllvideodenomFieldBShift = 0
	RegisterPllvideodenomFieldBMask  = 0x3fffffff
)

// GetB 30 bit Denominator of fractional loop divider.
func (r *RegisterPllvideodenomType) GetB() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPllvideodenomFieldBMask) >> RegisterPllvideodenomFieldBShift)
}

// SetB 30 bit Denominator of fractional loop divider.
func (r *RegisterPllvideodenomType) SetB(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllvideodenomFieldBMask)|(uint32(value)<<RegisterPllvideodenomFieldBShift))
}

// RegisterPllenetType Analog ENET PLL Control Register
type RegisterPllenetType uint32

func (r *RegisterPllenetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllenetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllenetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllenetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllenetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllenetFieldDivselectShift = 0
	RegisterPllenetFieldDivselectMask  = 0x3
)

// GetDivselect Controls the frequency of the ethernet reference clock
func (r *RegisterPllenetType) GetDivselect() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPllenetFieldDivselectMask) >> RegisterPllenetFieldDivselectShift)
}

// SetDivselect Controls the frequency of the ethernet reference clock
func (r *RegisterPllenetType) SetDivselect(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllenetFieldDivselectMask)|(uint32(value)<<RegisterPllenetFieldDivselectShift))
}

type RegisterPllenetFieldEnet2_div_selectEnumType uint8

const (
	// RegisterPllenetFieldEnet2divselectEnumEnet2_div_select_0 25MHz
	RegisterPllenetFieldEnet2divselectEnumEnet2_div_select_0 RegisterPllenetFieldEnet2_div_selectEnumType = 0x0

	// RegisterPllenetFieldEnet2divselectEnumEnet2_div_select_1 50MHz
	RegisterPllenetFieldEnet2divselectEnumEnet2_div_select_1 RegisterPllenetFieldEnet2_div_selectEnumType = 0x1

	// RegisterPllenetFieldEnet2divselectEnumEnet2_div_select_2 100MHz (not 50% duty cycle)
	RegisterPllenetFieldEnet2divselectEnumEnet2_div_select_2 RegisterPllenetFieldEnet2_div_selectEnumType = 0x2

	// RegisterPllenetFieldEnet2divselectEnumEnet2_div_select_3 125MHz
	RegisterPllenetFieldEnet2divselectEnumEnet2_div_select_3 RegisterPllenetFieldEnet2_div_selectEnumType = 0x3

	RegisterPllenetFieldEnet2divselectShift = 2
	RegisterPllenetFieldEnet2divselectMask  = 0xc
)

// GetEnet2divselect Controls the frequency of the ENET2 reference clock.
func (r *RegisterPllenetType) GetEnet2divselect() RegisterPllenetFieldEnet2_div_selectEnumType {
	return RegisterPllenetFieldEnet2_div_selectEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllenetFieldEnet2divselectMask) >> RegisterPllenetFieldEnet2divselectShift)
}

// SetEnet2divselect Controls the frequency of the ENET2 reference clock.
func (r *RegisterPllenetType) SetEnet2divselect(value RegisterPllenetFieldEnet2_div_selectEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllenetFieldEnet2divselectMask)|(uint32(value)<<RegisterPllenetFieldEnet2divselectShift))
}

const (
	RegisterPllenetFieldPowerdownShift = 12
	RegisterPllenetFieldPowerdownMask  = 0x1000
)

// GetPowerdown Powers down the PLL.
func (r *RegisterPllenetType) GetPowerdown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllenetFieldPowerdownMask) != 0
}

// SetPowerdown Powers down the PLL.
func (r *RegisterPllenetType) SetPowerdown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllenetFieldPowerdownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllenetFieldPowerdownMask)
	}
}

const (
	RegisterPllenetFieldEnableShift = 13
	RegisterPllenetFieldEnableMask  = 0x2000
)

// GetEnable Enable the PLL providing the ENET reference clock.
func (r *RegisterPllenetType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllenetFieldEnableMask) != 0
}

// SetEnable Enable the PLL providing the ENET reference clock.
func (r *RegisterPllenetType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllenetFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllenetFieldEnableMask)
	}
}

type RegisterPllenetFieldBypass_clk_srcEnumType uint8

const (
	// RegisterPllenetFieldBypassclksrcEnumRef_clk_24m Select the 24MHz oscillator as source.
	RegisterPllenetFieldBypassclksrcEnumRef_clk_24m RegisterPllenetFieldBypass_clk_srcEnumType = 0x0

	// RegisterPllenetFieldBypassclksrcEnumClk1 Select the CLK1_N / CLK1_P as source.
	RegisterPllenetFieldBypassclksrcEnumClk1 RegisterPllenetFieldBypass_clk_srcEnumType = 0x1

	RegisterPllenetFieldBypassclksrcShift = 14
	RegisterPllenetFieldBypassclksrcMask  = 0xc000
)

// GetBypassclksrc Determines the bypass source.
func (r *RegisterPllenetType) GetBypassclksrc() RegisterPllenetFieldBypass_clk_srcEnumType {
	return RegisterPllenetFieldBypass_clk_srcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllenetFieldBypassclksrcMask) >> RegisterPllenetFieldBypassclksrcShift)
}

// SetBypassclksrc Determines the bypass source.
func (r *RegisterPllenetType) SetBypassclksrc(value RegisterPllenetFieldBypass_clk_srcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllenetFieldBypassclksrcMask)|(uint32(value)<<RegisterPllenetFieldBypassclksrcShift))
}

const (
	RegisterPllenetFieldBypassShift = 16
	RegisterPllenetFieldBypassMask  = 0x10000
)

// GetBypass Bypass the PLL.
func (r *RegisterPllenetType) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllenetFieldBypassMask) != 0
}

// SetBypass Bypass the PLL.
func (r *RegisterPllenetType) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllenetFieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllenetFieldBypassMask)
	}
}

const (
	RegisterPllenetFieldEnet2refenShift = 20
	RegisterPllenetFieldEnet2refenMask  = 0x100000
)

// GetEnet2refen Enable the PLL providing the ENET2 reference clock
func (r *RegisterPllenetType) GetEnet2refen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllenetFieldEnet2refenMask) != 0
}

// SetEnet2refen Enable the PLL providing the ENET2 reference clock
func (r *RegisterPllenetType) SetEnet2refen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllenetFieldEnet2refenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllenetFieldEnet2refenMask)
	}
}

const (
	RegisterPllenetFieldEnet25mrefenShift = 21
	RegisterPllenetFieldEnet25mrefenMask  = 0x200000
)

// GetEnet25mrefen Enable the PLL providing ENET 25 MHz reference clock
func (r *RegisterPllenetType) GetEnet25mrefen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllenetFieldEnet25mrefenMask) != 0
}

// SetEnet25mrefen Enable the PLL providing ENET 25 MHz reference clock
func (r *RegisterPllenetType) SetEnet25mrefen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllenetFieldEnet25mrefenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllenetFieldEnet25mrefenMask)
	}
}

const (
	RegisterPllenetFieldLockShift = 31
	RegisterPllenetFieldLockMask  = 0x80000000
)

// GetLock 1 - PLL is currently locked; 0 - PLL is not currently locked.
func (r *RegisterPllenetType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllenetFieldLockMask) != 0
}

// RegisterPllenetsetType Analog ENET PLL Control Register
type RegisterPllenetsetType uint32

func (r *RegisterPllenetsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllenetsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllenetsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllenetsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllenetsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllenetsetFieldDivselectShift = 0
	RegisterPllenetsetFieldDivselectMask  = 0x3
)

// GetDivselect Controls the frequency of the ethernet reference clock
func (r *RegisterPllenetsetType) GetDivselect() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPllenetsetFieldDivselectMask) >> RegisterPllenetsetFieldDivselectShift)
}

// SetDivselect Controls the frequency of the ethernet reference clock
func (r *RegisterPllenetsetType) SetDivselect(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllenetsetFieldDivselectMask)|(uint32(value)<<RegisterPllenetsetFieldDivselectShift))
}

type RegisterPllenetsetFieldEnet2_div_selectEnumType uint8

const (
	// RegisterPllenetsetFieldEnet2divselectEnumEnet2_div_select_0 25MHz
	RegisterPllenetsetFieldEnet2divselectEnumEnet2_div_select_0 RegisterPllenetsetFieldEnet2_div_selectEnumType = 0x0

	// RegisterPllenetsetFieldEnet2divselectEnumEnet2_div_select_1 50MHz
	RegisterPllenetsetFieldEnet2divselectEnumEnet2_div_select_1 RegisterPllenetsetFieldEnet2_div_selectEnumType = 0x1

	// RegisterPllenetsetFieldEnet2divselectEnumEnet2_div_select_2 100MHz (not 50% duty cycle)
	RegisterPllenetsetFieldEnet2divselectEnumEnet2_div_select_2 RegisterPllenetsetFieldEnet2_div_selectEnumType = 0x2

	// RegisterPllenetsetFieldEnet2divselectEnumEnet2_div_select_3 125MHz
	RegisterPllenetsetFieldEnet2divselectEnumEnet2_div_select_3 RegisterPllenetsetFieldEnet2_div_selectEnumType = 0x3

	RegisterPllenetsetFieldEnet2divselectShift = 2
	RegisterPllenetsetFieldEnet2divselectMask  = 0xc
)

// GetEnet2divselect Controls the frequency of the ENET2 reference clock.
func (r *RegisterPllenetsetType) GetEnet2divselect() RegisterPllenetsetFieldEnet2_div_selectEnumType {
	return RegisterPllenetsetFieldEnet2_div_selectEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllenetsetFieldEnet2divselectMask) >> RegisterPllenetsetFieldEnet2divselectShift)
}

// SetEnet2divselect Controls the frequency of the ENET2 reference clock.
func (r *RegisterPllenetsetType) SetEnet2divselect(value RegisterPllenetsetFieldEnet2_div_selectEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllenetsetFieldEnet2divselectMask)|(uint32(value)<<RegisterPllenetsetFieldEnet2divselectShift))
}

const (
	RegisterPllenetsetFieldPowerdownShift = 12
	RegisterPllenetsetFieldPowerdownMask  = 0x1000
)

// GetPowerdown Powers down the PLL.
func (r *RegisterPllenetsetType) GetPowerdown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllenetsetFieldPowerdownMask) != 0
}

// SetPowerdown Powers down the PLL.
func (r *RegisterPllenetsetType) SetPowerdown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllenetsetFieldPowerdownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllenetsetFieldPowerdownMask)
	}
}

const (
	RegisterPllenetsetFieldEnableShift = 13
	RegisterPllenetsetFieldEnableMask  = 0x2000
)

// GetEnable Enable the PLL providing the ENET reference clock.
func (r *RegisterPllenetsetType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllenetsetFieldEnableMask) != 0
}

// SetEnable Enable the PLL providing the ENET reference clock.
func (r *RegisterPllenetsetType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllenetsetFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllenetsetFieldEnableMask)
	}
}

type RegisterPllenetsetFieldBypass_clk_srcEnumType uint8

const (
	// RegisterPllenetsetFieldBypassclksrcEnumRef_clk_24m Select the 24MHz oscillator as source.
	RegisterPllenetsetFieldBypassclksrcEnumRef_clk_24m RegisterPllenetsetFieldBypass_clk_srcEnumType = 0x0

	// RegisterPllenetsetFieldBypassclksrcEnumClk1 Select the CLK1_N / CLK1_P as source.
	RegisterPllenetsetFieldBypassclksrcEnumClk1 RegisterPllenetsetFieldBypass_clk_srcEnumType = 0x1

	RegisterPllenetsetFieldBypassclksrcShift = 14
	RegisterPllenetsetFieldBypassclksrcMask  = 0xc000
)

// GetBypassclksrc Determines the bypass source.
func (r *RegisterPllenetsetType) GetBypassclksrc() RegisterPllenetsetFieldBypass_clk_srcEnumType {
	return RegisterPllenetsetFieldBypass_clk_srcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllenetsetFieldBypassclksrcMask) >> RegisterPllenetsetFieldBypassclksrcShift)
}

// SetBypassclksrc Determines the bypass source.
func (r *RegisterPllenetsetType) SetBypassclksrc(value RegisterPllenetsetFieldBypass_clk_srcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllenetsetFieldBypassclksrcMask)|(uint32(value)<<RegisterPllenetsetFieldBypassclksrcShift))
}

const (
	RegisterPllenetsetFieldBypassShift = 16
	RegisterPllenetsetFieldBypassMask  = 0x10000
)

// GetBypass Bypass the PLL.
func (r *RegisterPllenetsetType) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllenetsetFieldBypassMask) != 0
}

// SetBypass Bypass the PLL.
func (r *RegisterPllenetsetType) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllenetsetFieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllenetsetFieldBypassMask)
	}
}

const (
	RegisterPllenetsetFieldEnet2refenShift = 20
	RegisterPllenetsetFieldEnet2refenMask  = 0x100000
)

// GetEnet2refen Enable the PLL providing the ENET2 reference clock
func (r *RegisterPllenetsetType) GetEnet2refen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllenetsetFieldEnet2refenMask) != 0
}

// SetEnet2refen Enable the PLL providing the ENET2 reference clock
func (r *RegisterPllenetsetType) SetEnet2refen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllenetsetFieldEnet2refenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllenetsetFieldEnet2refenMask)
	}
}

const (
	RegisterPllenetsetFieldEnet25mrefenShift = 21
	RegisterPllenetsetFieldEnet25mrefenMask  = 0x200000
)

// GetEnet25mrefen Enable the PLL providing ENET 25 MHz reference clock
func (r *RegisterPllenetsetType) GetEnet25mrefen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllenetsetFieldEnet25mrefenMask) != 0
}

// SetEnet25mrefen Enable the PLL providing ENET 25 MHz reference clock
func (r *RegisterPllenetsetType) SetEnet25mrefen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllenetsetFieldEnet25mrefenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllenetsetFieldEnet25mrefenMask)
	}
}

const (
	RegisterPllenetsetFieldLockShift = 31
	RegisterPllenetsetFieldLockMask  = 0x80000000
)

// GetLock 1 - PLL is currently locked; 0 - PLL is not currently locked.
func (r *RegisterPllenetsetType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllenetsetFieldLockMask) != 0
}

// RegisterPllenetclrType Analog ENET PLL Control Register
type RegisterPllenetclrType uint32

func (r *RegisterPllenetclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllenetclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllenetclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllenetclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllenetclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllenetclrFieldDivselectShift = 0
	RegisterPllenetclrFieldDivselectMask  = 0x3
)

// GetDivselect Controls the frequency of the ethernet reference clock
func (r *RegisterPllenetclrType) GetDivselect() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPllenetclrFieldDivselectMask) >> RegisterPllenetclrFieldDivselectShift)
}

// SetDivselect Controls the frequency of the ethernet reference clock
func (r *RegisterPllenetclrType) SetDivselect(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllenetclrFieldDivselectMask)|(uint32(value)<<RegisterPllenetclrFieldDivselectShift))
}

type RegisterPllenetclrFieldEnet2_div_selectEnumType uint8

const (
	// RegisterPllenetclrFieldEnet2divselectEnumEnet2_div_select_0 25MHz
	RegisterPllenetclrFieldEnet2divselectEnumEnet2_div_select_0 RegisterPllenetclrFieldEnet2_div_selectEnumType = 0x0

	// RegisterPllenetclrFieldEnet2divselectEnumEnet2_div_select_1 50MHz
	RegisterPllenetclrFieldEnet2divselectEnumEnet2_div_select_1 RegisterPllenetclrFieldEnet2_div_selectEnumType = 0x1

	// RegisterPllenetclrFieldEnet2divselectEnumEnet2_div_select_2 100MHz (not 50% duty cycle)
	RegisterPllenetclrFieldEnet2divselectEnumEnet2_div_select_2 RegisterPllenetclrFieldEnet2_div_selectEnumType = 0x2

	// RegisterPllenetclrFieldEnet2divselectEnumEnet2_div_select_3 125MHz
	RegisterPllenetclrFieldEnet2divselectEnumEnet2_div_select_3 RegisterPllenetclrFieldEnet2_div_selectEnumType = 0x3

	RegisterPllenetclrFieldEnet2divselectShift = 2
	RegisterPllenetclrFieldEnet2divselectMask  = 0xc
)

// GetEnet2divselect Controls the frequency of the ENET2 reference clock.
func (r *RegisterPllenetclrType) GetEnet2divselect() RegisterPllenetclrFieldEnet2_div_selectEnumType {
	return RegisterPllenetclrFieldEnet2_div_selectEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllenetclrFieldEnet2divselectMask) >> RegisterPllenetclrFieldEnet2divselectShift)
}

// SetEnet2divselect Controls the frequency of the ENET2 reference clock.
func (r *RegisterPllenetclrType) SetEnet2divselect(value RegisterPllenetclrFieldEnet2_div_selectEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllenetclrFieldEnet2divselectMask)|(uint32(value)<<RegisterPllenetclrFieldEnet2divselectShift))
}

const (
	RegisterPllenetclrFieldPowerdownShift = 12
	RegisterPllenetclrFieldPowerdownMask  = 0x1000
)

// GetPowerdown Powers down the PLL.
func (r *RegisterPllenetclrType) GetPowerdown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllenetclrFieldPowerdownMask) != 0
}

// SetPowerdown Powers down the PLL.
func (r *RegisterPllenetclrType) SetPowerdown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllenetclrFieldPowerdownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllenetclrFieldPowerdownMask)
	}
}

const (
	RegisterPllenetclrFieldEnableShift = 13
	RegisterPllenetclrFieldEnableMask  = 0x2000
)

// GetEnable Enable the PLL providing the ENET reference clock.
func (r *RegisterPllenetclrType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllenetclrFieldEnableMask) != 0
}

// SetEnable Enable the PLL providing the ENET reference clock.
func (r *RegisterPllenetclrType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllenetclrFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllenetclrFieldEnableMask)
	}
}

type RegisterPllenetclrFieldBypass_clk_srcEnumType uint8

const (
	// RegisterPllenetclrFieldBypassclksrcEnumRef_clk_24m Select the 24MHz oscillator as source.
	RegisterPllenetclrFieldBypassclksrcEnumRef_clk_24m RegisterPllenetclrFieldBypass_clk_srcEnumType = 0x0

	// RegisterPllenetclrFieldBypassclksrcEnumClk1 Select the CLK1_N / CLK1_P as source.
	RegisterPllenetclrFieldBypassclksrcEnumClk1 RegisterPllenetclrFieldBypass_clk_srcEnumType = 0x1

	RegisterPllenetclrFieldBypassclksrcShift = 14
	RegisterPllenetclrFieldBypassclksrcMask  = 0xc000
)

// GetBypassclksrc Determines the bypass source.
func (r *RegisterPllenetclrType) GetBypassclksrc() RegisterPllenetclrFieldBypass_clk_srcEnumType {
	return RegisterPllenetclrFieldBypass_clk_srcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllenetclrFieldBypassclksrcMask) >> RegisterPllenetclrFieldBypassclksrcShift)
}

// SetBypassclksrc Determines the bypass source.
func (r *RegisterPllenetclrType) SetBypassclksrc(value RegisterPllenetclrFieldBypass_clk_srcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllenetclrFieldBypassclksrcMask)|(uint32(value)<<RegisterPllenetclrFieldBypassclksrcShift))
}

const (
	RegisterPllenetclrFieldBypassShift = 16
	RegisterPllenetclrFieldBypassMask  = 0x10000
)

// GetBypass Bypass the PLL.
func (r *RegisterPllenetclrType) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllenetclrFieldBypassMask) != 0
}

// SetBypass Bypass the PLL.
func (r *RegisterPllenetclrType) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllenetclrFieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllenetclrFieldBypassMask)
	}
}

const (
	RegisterPllenetclrFieldEnet2refenShift = 20
	RegisterPllenetclrFieldEnet2refenMask  = 0x100000
)

// GetEnet2refen Enable the PLL providing the ENET2 reference clock
func (r *RegisterPllenetclrType) GetEnet2refen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllenetclrFieldEnet2refenMask) != 0
}

// SetEnet2refen Enable the PLL providing the ENET2 reference clock
func (r *RegisterPllenetclrType) SetEnet2refen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllenetclrFieldEnet2refenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllenetclrFieldEnet2refenMask)
	}
}

const (
	RegisterPllenetclrFieldEnet25mrefenShift = 21
	RegisterPllenetclrFieldEnet25mrefenMask  = 0x200000
)

// GetEnet25mrefen Enable the PLL providing ENET 25 MHz reference clock
func (r *RegisterPllenetclrType) GetEnet25mrefen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllenetclrFieldEnet25mrefenMask) != 0
}

// SetEnet25mrefen Enable the PLL providing ENET 25 MHz reference clock
func (r *RegisterPllenetclrType) SetEnet25mrefen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllenetclrFieldEnet25mrefenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllenetclrFieldEnet25mrefenMask)
	}
}

const (
	RegisterPllenetclrFieldLockShift = 31
	RegisterPllenetclrFieldLockMask  = 0x80000000
)

// GetLock 1 - PLL is currently locked; 0 - PLL is not currently locked.
func (r *RegisterPllenetclrType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllenetclrFieldLockMask) != 0
}

// RegisterPllenettogType Analog ENET PLL Control Register
type RegisterPllenettogType uint32

func (r *RegisterPllenettogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllenettogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllenettogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllenettogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllenettogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllenettogFieldDivselectShift = 0
	RegisterPllenettogFieldDivselectMask  = 0x3
)

// GetDivselect Controls the frequency of the ethernet reference clock
func (r *RegisterPllenettogType) GetDivselect() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPllenettogFieldDivselectMask) >> RegisterPllenettogFieldDivselectShift)
}

// SetDivselect Controls the frequency of the ethernet reference clock
func (r *RegisterPllenettogType) SetDivselect(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllenettogFieldDivselectMask)|(uint32(value)<<RegisterPllenettogFieldDivselectShift))
}

type RegisterPllenettogFieldEnet2_div_selectEnumType uint8

const (
	// RegisterPllenettogFieldEnet2divselectEnumEnet2_div_select_0 25MHz
	RegisterPllenettogFieldEnet2divselectEnumEnet2_div_select_0 RegisterPllenettogFieldEnet2_div_selectEnumType = 0x0

	// RegisterPllenettogFieldEnet2divselectEnumEnet2_div_select_1 50MHz
	RegisterPllenettogFieldEnet2divselectEnumEnet2_div_select_1 RegisterPllenettogFieldEnet2_div_selectEnumType = 0x1

	// RegisterPllenettogFieldEnet2divselectEnumEnet2_div_select_2 100MHz (not 50% duty cycle)
	RegisterPllenettogFieldEnet2divselectEnumEnet2_div_select_2 RegisterPllenettogFieldEnet2_div_selectEnumType = 0x2

	// RegisterPllenettogFieldEnet2divselectEnumEnet2_div_select_3 125MHz
	RegisterPllenettogFieldEnet2divselectEnumEnet2_div_select_3 RegisterPllenettogFieldEnet2_div_selectEnumType = 0x3

	RegisterPllenettogFieldEnet2divselectShift = 2
	RegisterPllenettogFieldEnet2divselectMask  = 0xc
)

// GetEnet2divselect Controls the frequency of the ENET2 reference clock.
func (r *RegisterPllenettogType) GetEnet2divselect() RegisterPllenettogFieldEnet2_div_selectEnumType {
	return RegisterPllenettogFieldEnet2_div_selectEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllenettogFieldEnet2divselectMask) >> RegisterPllenettogFieldEnet2divselectShift)
}

// SetEnet2divselect Controls the frequency of the ENET2 reference clock.
func (r *RegisterPllenettogType) SetEnet2divselect(value RegisterPllenettogFieldEnet2_div_selectEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllenettogFieldEnet2divselectMask)|(uint32(value)<<RegisterPllenettogFieldEnet2divselectShift))
}

const (
	RegisterPllenettogFieldPowerdownShift = 12
	RegisterPllenettogFieldPowerdownMask  = 0x1000
)

// GetPowerdown Powers down the PLL.
func (r *RegisterPllenettogType) GetPowerdown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllenettogFieldPowerdownMask) != 0
}

// SetPowerdown Powers down the PLL.
func (r *RegisterPllenettogType) SetPowerdown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllenettogFieldPowerdownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllenettogFieldPowerdownMask)
	}
}

const (
	RegisterPllenettogFieldEnableShift = 13
	RegisterPllenettogFieldEnableMask  = 0x2000
)

// GetEnable Enable the PLL providing the ENET reference clock.
func (r *RegisterPllenettogType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllenettogFieldEnableMask) != 0
}

// SetEnable Enable the PLL providing the ENET reference clock.
func (r *RegisterPllenettogType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllenettogFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllenettogFieldEnableMask)
	}
}

type RegisterPllenettogFieldBypass_clk_srcEnumType uint8

const (
	// RegisterPllenettogFieldBypassclksrcEnumRef_clk_24m Select the 24MHz oscillator as source.
	RegisterPllenettogFieldBypassclksrcEnumRef_clk_24m RegisterPllenettogFieldBypass_clk_srcEnumType = 0x0

	// RegisterPllenettogFieldBypassclksrcEnumClk1 Select the CLK1_N / CLK1_P as source.
	RegisterPllenettogFieldBypassclksrcEnumClk1 RegisterPllenettogFieldBypass_clk_srcEnumType = 0x1

	RegisterPllenettogFieldBypassclksrcShift = 14
	RegisterPllenettogFieldBypassclksrcMask  = 0xc000
)

// GetBypassclksrc Determines the bypass source.
func (r *RegisterPllenettogType) GetBypassclksrc() RegisterPllenettogFieldBypass_clk_srcEnumType {
	return RegisterPllenettogFieldBypass_clk_srcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPllenettogFieldBypassclksrcMask) >> RegisterPllenettogFieldBypassclksrcShift)
}

// SetBypassclksrc Determines the bypass source.
func (r *RegisterPllenettogType) SetBypassclksrc(value RegisterPllenettogFieldBypass_clk_srcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPllenettogFieldBypassclksrcMask)|(uint32(value)<<RegisterPllenettogFieldBypassclksrcShift))
}

const (
	RegisterPllenettogFieldBypassShift = 16
	RegisterPllenettogFieldBypassMask  = 0x10000
)

// GetBypass Bypass the PLL.
func (r *RegisterPllenettogType) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllenettogFieldBypassMask) != 0
}

// SetBypass Bypass the PLL.
func (r *RegisterPllenettogType) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllenettogFieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllenettogFieldBypassMask)
	}
}

const (
	RegisterPllenettogFieldEnet2refenShift = 20
	RegisterPllenettogFieldEnet2refenMask  = 0x100000
)

// GetEnet2refen Enable the PLL providing the ENET2 reference clock
func (r *RegisterPllenettogType) GetEnet2refen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllenettogFieldEnet2refenMask) != 0
}

// SetEnet2refen Enable the PLL providing the ENET2 reference clock
func (r *RegisterPllenettogType) SetEnet2refen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllenettogFieldEnet2refenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllenettogFieldEnet2refenMask)
	}
}

const (
	RegisterPllenettogFieldEnet25mrefenShift = 21
	RegisterPllenettogFieldEnet25mrefenMask  = 0x200000
)

// GetEnet25mrefen Enable the PLL providing ENET 25 MHz reference clock
func (r *RegisterPllenettogType) GetEnet25mrefen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllenettogFieldEnet25mrefenMask) != 0
}

// SetEnet25mrefen Enable the PLL providing ENET 25 MHz reference clock
func (r *RegisterPllenettogType) SetEnet25mrefen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllenettogFieldEnet25mrefenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllenettogFieldEnet25mrefenMask)
	}
}

const (
	RegisterPllenettogFieldLockShift = 31
	RegisterPllenettogFieldLockMask  = 0x80000000
)

// GetLock 1 - PLL is currently locked; 0 - PLL is not currently locked.
func (r *RegisterPllenettogType) GetLock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllenettogFieldLockMask) != 0
}

// RegisterPfd480Type 480MHz Clock (PLL3) Phase Fractional Divider Control Register
type RegisterPfd480Type uint32

func (r *RegisterPfd480Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPfd480Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPfd480Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPfd480Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPfd480Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPfd480FieldPfd0fracShift = 0
	RegisterPfd480FieldPfd0fracMask  = 0x3f
)

// GetPfd0frac This field controls the fractional divide value
func (r *RegisterPfd480Type) GetPfd0frac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPfd480FieldPfd0fracMask) >> RegisterPfd480FieldPfd0fracShift)
}

// SetPfd0frac This field controls the fractional divide value
func (r *RegisterPfd480Type) SetPfd0frac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPfd480FieldPfd0fracMask)|(uint32(value)<<RegisterPfd480FieldPfd0fracShift))
}

const (
	RegisterPfd480FieldPfd0stableShift = 6
	RegisterPfd480FieldPfd0stableMask  = 0x40
)

// GetPfd0stable This read-only bitfield is for DIAGNOSTIC PURPOSES ONLY since the fractional divider should become stable quickly enough that this field will never need to be used by either device driver or application code
func (r *RegisterPfd480Type) GetPfd0stable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd480FieldPfd0stableMask) != 0
}

const (
	RegisterPfd480FieldPfd0clkgateShift = 7
	RegisterPfd480FieldPfd0clkgateMask  = 0x80
)

// GetPfd0clkgate If set to 1, the IO fractional divider clock (reference ref_pfd0) is off (power savings)
func (r *RegisterPfd480Type) GetPfd0clkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd480FieldPfd0clkgateMask) != 0
}

// SetPfd0clkgate If set to 1, the IO fractional divider clock (reference ref_pfd0) is off (power savings)
func (r *RegisterPfd480Type) SetPfd0clkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPfd480FieldPfd0clkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPfd480FieldPfd0clkgateMask)
	}
}

const (
	RegisterPfd480FieldPfd1fracShift = 8
	RegisterPfd480FieldPfd1fracMask  = 0x3f00
)

// GetPfd1frac This field controls the fractional divide value
func (r *RegisterPfd480Type) GetPfd1frac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPfd480FieldPfd1fracMask) >> RegisterPfd480FieldPfd1fracShift)
}

// SetPfd1frac This field controls the fractional divide value
func (r *RegisterPfd480Type) SetPfd1frac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPfd480FieldPfd1fracMask)|(uint32(value)<<RegisterPfd480FieldPfd1fracShift))
}

const (
	RegisterPfd480FieldPfd1stableShift = 14
	RegisterPfd480FieldPfd1stableMask  = 0x4000
)

// GetPfd1stable This read-only bitfield is for DIAGNOSTIC PURPOSES ONLY since the fractional divider should become stable quickly enough that this field will never need to be used by either device driver or application code
func (r *RegisterPfd480Type) GetPfd1stable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd480FieldPfd1stableMask) != 0
}

const (
	RegisterPfd480FieldPfd1clkgateShift = 15
	RegisterPfd480FieldPfd1clkgateMask  = 0x8000
)

// GetPfd1clkgate IO Clock Gate
func (r *RegisterPfd480Type) GetPfd1clkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd480FieldPfd1clkgateMask) != 0
}

// SetPfd1clkgate IO Clock Gate
func (r *RegisterPfd480Type) SetPfd1clkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPfd480FieldPfd1clkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPfd480FieldPfd1clkgateMask)
	}
}

const (
	RegisterPfd480FieldPfd2fracShift = 16
	RegisterPfd480FieldPfd2fracMask  = 0x3f0000
)

// GetPfd2frac This field controls the fractional divide value
func (r *RegisterPfd480Type) GetPfd2frac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPfd480FieldPfd2fracMask) >> RegisterPfd480FieldPfd2fracShift)
}

// SetPfd2frac This field controls the fractional divide value
func (r *RegisterPfd480Type) SetPfd2frac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPfd480FieldPfd2fracMask)|(uint32(value)<<RegisterPfd480FieldPfd2fracShift))
}

const (
	RegisterPfd480FieldPfd2stableShift = 22
	RegisterPfd480FieldPfd2stableMask  = 0x400000
)

// GetPfd2stable This read-only bitfield is for DIAGNOSTIC PURPOSES ONLY since the fractional divider should become stable quickly enough that this field will never need to be used by either device driver or application code
func (r *RegisterPfd480Type) GetPfd2stable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd480FieldPfd2stableMask) != 0
}

const (
	RegisterPfd480FieldPfd2clkgateShift = 23
	RegisterPfd480FieldPfd2clkgateMask  = 0x800000
)

// GetPfd2clkgate IO Clock Gate
func (r *RegisterPfd480Type) GetPfd2clkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd480FieldPfd2clkgateMask) != 0
}

// SetPfd2clkgate IO Clock Gate
func (r *RegisterPfd480Type) SetPfd2clkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPfd480FieldPfd2clkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPfd480FieldPfd2clkgateMask)
	}
}

const (
	RegisterPfd480FieldPfd3fracShift = 24
	RegisterPfd480FieldPfd3fracMask  = 0x3f000000
)

// GetPfd3frac This field controls the fractional divide value
func (r *RegisterPfd480Type) GetPfd3frac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPfd480FieldPfd3fracMask) >> RegisterPfd480FieldPfd3fracShift)
}

// SetPfd3frac This field controls the fractional divide value
func (r *RegisterPfd480Type) SetPfd3frac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPfd480FieldPfd3fracMask)|(uint32(value)<<RegisterPfd480FieldPfd3fracShift))
}

const (
	RegisterPfd480FieldPfd3stableShift = 30
	RegisterPfd480FieldPfd3stableMask  = 0x40000000
)

// GetPfd3stable This read-only bitfield is for DIAGNOSTIC PURPOSES ONLY since the fractional divider should become stable quickly enough that this field will never need to be used by either device driver or application code
func (r *RegisterPfd480Type) GetPfd3stable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd480FieldPfd3stableMask) != 0
}

const (
	RegisterPfd480FieldPfd3clkgateShift = 31
	RegisterPfd480FieldPfd3clkgateMask  = 0x80000000
)

// GetPfd3clkgate IO Clock Gate
func (r *RegisterPfd480Type) GetPfd3clkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd480FieldPfd3clkgateMask) != 0
}

// SetPfd3clkgate IO Clock Gate
func (r *RegisterPfd480Type) SetPfd3clkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPfd480FieldPfd3clkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPfd480FieldPfd3clkgateMask)
	}
}

// RegisterPfd480setType 480MHz Clock (PLL3) Phase Fractional Divider Control Register
type RegisterPfd480setType uint32

func (r *RegisterPfd480setType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPfd480setType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPfd480setType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPfd480setType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPfd480setType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPfd480setFieldPfd0fracShift = 0
	RegisterPfd480setFieldPfd0fracMask  = 0x3f
)

// GetPfd0frac This field controls the fractional divide value
func (r *RegisterPfd480setType) GetPfd0frac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPfd480setFieldPfd0fracMask) >> RegisterPfd480setFieldPfd0fracShift)
}

// SetPfd0frac This field controls the fractional divide value
func (r *RegisterPfd480setType) SetPfd0frac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPfd480setFieldPfd0fracMask)|(uint32(value)<<RegisterPfd480setFieldPfd0fracShift))
}

const (
	RegisterPfd480setFieldPfd0stableShift = 6
	RegisterPfd480setFieldPfd0stableMask  = 0x40
)

// GetPfd0stable This read-only bitfield is for DIAGNOSTIC PURPOSES ONLY since the fractional divider should become stable quickly enough that this field will never need to be used by either device driver or application code
func (r *RegisterPfd480setType) GetPfd0stable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd480setFieldPfd0stableMask) != 0
}

const (
	RegisterPfd480setFieldPfd0clkgateShift = 7
	RegisterPfd480setFieldPfd0clkgateMask  = 0x80
)

// GetPfd0clkgate If set to 1, the IO fractional divider clock (reference ref_pfd0) is off (power savings)
func (r *RegisterPfd480setType) GetPfd0clkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd480setFieldPfd0clkgateMask) != 0
}

// SetPfd0clkgate If set to 1, the IO fractional divider clock (reference ref_pfd0) is off (power savings)
func (r *RegisterPfd480setType) SetPfd0clkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPfd480setFieldPfd0clkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPfd480setFieldPfd0clkgateMask)
	}
}

const (
	RegisterPfd480setFieldPfd1fracShift = 8
	RegisterPfd480setFieldPfd1fracMask  = 0x3f00
)

// GetPfd1frac This field controls the fractional divide value
func (r *RegisterPfd480setType) GetPfd1frac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPfd480setFieldPfd1fracMask) >> RegisterPfd480setFieldPfd1fracShift)
}

// SetPfd1frac This field controls the fractional divide value
func (r *RegisterPfd480setType) SetPfd1frac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPfd480setFieldPfd1fracMask)|(uint32(value)<<RegisterPfd480setFieldPfd1fracShift))
}

const (
	RegisterPfd480setFieldPfd1stableShift = 14
	RegisterPfd480setFieldPfd1stableMask  = 0x4000
)

// GetPfd1stable This read-only bitfield is for DIAGNOSTIC PURPOSES ONLY since the fractional divider should become stable quickly enough that this field will never need to be used by either device driver or application code
func (r *RegisterPfd480setType) GetPfd1stable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd480setFieldPfd1stableMask) != 0
}

const (
	RegisterPfd480setFieldPfd1clkgateShift = 15
	RegisterPfd480setFieldPfd1clkgateMask  = 0x8000
)

// GetPfd1clkgate IO Clock Gate
func (r *RegisterPfd480setType) GetPfd1clkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd480setFieldPfd1clkgateMask) != 0
}

// SetPfd1clkgate IO Clock Gate
func (r *RegisterPfd480setType) SetPfd1clkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPfd480setFieldPfd1clkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPfd480setFieldPfd1clkgateMask)
	}
}

const (
	RegisterPfd480setFieldPfd2fracShift = 16
	RegisterPfd480setFieldPfd2fracMask  = 0x3f0000
)

// GetPfd2frac This field controls the fractional divide value
func (r *RegisterPfd480setType) GetPfd2frac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPfd480setFieldPfd2fracMask) >> RegisterPfd480setFieldPfd2fracShift)
}

// SetPfd2frac This field controls the fractional divide value
func (r *RegisterPfd480setType) SetPfd2frac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPfd480setFieldPfd2fracMask)|(uint32(value)<<RegisterPfd480setFieldPfd2fracShift))
}

const (
	RegisterPfd480setFieldPfd2stableShift = 22
	RegisterPfd480setFieldPfd2stableMask  = 0x400000
)

// GetPfd2stable This read-only bitfield is for DIAGNOSTIC PURPOSES ONLY since the fractional divider should become stable quickly enough that this field will never need to be used by either device driver or application code
func (r *RegisterPfd480setType) GetPfd2stable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd480setFieldPfd2stableMask) != 0
}

const (
	RegisterPfd480setFieldPfd2clkgateShift = 23
	RegisterPfd480setFieldPfd2clkgateMask  = 0x800000
)

// GetPfd2clkgate IO Clock Gate
func (r *RegisterPfd480setType) GetPfd2clkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd480setFieldPfd2clkgateMask) != 0
}

// SetPfd2clkgate IO Clock Gate
func (r *RegisterPfd480setType) SetPfd2clkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPfd480setFieldPfd2clkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPfd480setFieldPfd2clkgateMask)
	}
}

const (
	RegisterPfd480setFieldPfd3fracShift = 24
	RegisterPfd480setFieldPfd3fracMask  = 0x3f000000
)

// GetPfd3frac This field controls the fractional divide value
func (r *RegisterPfd480setType) GetPfd3frac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPfd480setFieldPfd3fracMask) >> RegisterPfd480setFieldPfd3fracShift)
}

// SetPfd3frac This field controls the fractional divide value
func (r *RegisterPfd480setType) SetPfd3frac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPfd480setFieldPfd3fracMask)|(uint32(value)<<RegisterPfd480setFieldPfd3fracShift))
}

const (
	RegisterPfd480setFieldPfd3stableShift = 30
	RegisterPfd480setFieldPfd3stableMask  = 0x40000000
)

// GetPfd3stable This read-only bitfield is for DIAGNOSTIC PURPOSES ONLY since the fractional divider should become stable quickly enough that this field will never need to be used by either device driver or application code
func (r *RegisterPfd480setType) GetPfd3stable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd480setFieldPfd3stableMask) != 0
}

const (
	RegisterPfd480setFieldPfd3clkgateShift = 31
	RegisterPfd480setFieldPfd3clkgateMask  = 0x80000000
)

// GetPfd3clkgate IO Clock Gate
func (r *RegisterPfd480setType) GetPfd3clkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd480setFieldPfd3clkgateMask) != 0
}

// SetPfd3clkgate IO Clock Gate
func (r *RegisterPfd480setType) SetPfd3clkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPfd480setFieldPfd3clkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPfd480setFieldPfd3clkgateMask)
	}
}

// RegisterPfd480clrType 480MHz Clock (PLL3) Phase Fractional Divider Control Register
type RegisterPfd480clrType uint32

func (r *RegisterPfd480clrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPfd480clrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPfd480clrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPfd480clrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPfd480clrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPfd480clrFieldPfd0fracShift = 0
	RegisterPfd480clrFieldPfd0fracMask  = 0x3f
)

// GetPfd0frac This field controls the fractional divide value
func (r *RegisterPfd480clrType) GetPfd0frac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPfd480clrFieldPfd0fracMask) >> RegisterPfd480clrFieldPfd0fracShift)
}

// SetPfd0frac This field controls the fractional divide value
func (r *RegisterPfd480clrType) SetPfd0frac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPfd480clrFieldPfd0fracMask)|(uint32(value)<<RegisterPfd480clrFieldPfd0fracShift))
}

const (
	RegisterPfd480clrFieldPfd0stableShift = 6
	RegisterPfd480clrFieldPfd0stableMask  = 0x40
)

// GetPfd0stable This read-only bitfield is for DIAGNOSTIC PURPOSES ONLY since the fractional divider should become stable quickly enough that this field will never need to be used by either device driver or application code
func (r *RegisterPfd480clrType) GetPfd0stable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd480clrFieldPfd0stableMask) != 0
}

const (
	RegisterPfd480clrFieldPfd0clkgateShift = 7
	RegisterPfd480clrFieldPfd0clkgateMask  = 0x80
)

// GetPfd0clkgate If set to 1, the IO fractional divider clock (reference ref_pfd0) is off (power savings)
func (r *RegisterPfd480clrType) GetPfd0clkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd480clrFieldPfd0clkgateMask) != 0
}

// SetPfd0clkgate If set to 1, the IO fractional divider clock (reference ref_pfd0) is off (power savings)
func (r *RegisterPfd480clrType) SetPfd0clkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPfd480clrFieldPfd0clkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPfd480clrFieldPfd0clkgateMask)
	}
}

const (
	RegisterPfd480clrFieldPfd1fracShift = 8
	RegisterPfd480clrFieldPfd1fracMask  = 0x3f00
)

// GetPfd1frac This field controls the fractional divide value
func (r *RegisterPfd480clrType) GetPfd1frac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPfd480clrFieldPfd1fracMask) >> RegisterPfd480clrFieldPfd1fracShift)
}

// SetPfd1frac This field controls the fractional divide value
func (r *RegisterPfd480clrType) SetPfd1frac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPfd480clrFieldPfd1fracMask)|(uint32(value)<<RegisterPfd480clrFieldPfd1fracShift))
}

const (
	RegisterPfd480clrFieldPfd1stableShift = 14
	RegisterPfd480clrFieldPfd1stableMask  = 0x4000
)

// GetPfd1stable This read-only bitfield is for DIAGNOSTIC PURPOSES ONLY since the fractional divider should become stable quickly enough that this field will never need to be used by either device driver or application code
func (r *RegisterPfd480clrType) GetPfd1stable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd480clrFieldPfd1stableMask) != 0
}

const (
	RegisterPfd480clrFieldPfd1clkgateShift = 15
	RegisterPfd480clrFieldPfd1clkgateMask  = 0x8000
)

// GetPfd1clkgate IO Clock Gate
func (r *RegisterPfd480clrType) GetPfd1clkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd480clrFieldPfd1clkgateMask) != 0
}

// SetPfd1clkgate IO Clock Gate
func (r *RegisterPfd480clrType) SetPfd1clkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPfd480clrFieldPfd1clkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPfd480clrFieldPfd1clkgateMask)
	}
}

const (
	RegisterPfd480clrFieldPfd2fracShift = 16
	RegisterPfd480clrFieldPfd2fracMask  = 0x3f0000
)

// GetPfd2frac This field controls the fractional divide value
func (r *RegisterPfd480clrType) GetPfd2frac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPfd480clrFieldPfd2fracMask) >> RegisterPfd480clrFieldPfd2fracShift)
}

// SetPfd2frac This field controls the fractional divide value
func (r *RegisterPfd480clrType) SetPfd2frac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPfd480clrFieldPfd2fracMask)|(uint32(value)<<RegisterPfd480clrFieldPfd2fracShift))
}

const (
	RegisterPfd480clrFieldPfd2stableShift = 22
	RegisterPfd480clrFieldPfd2stableMask  = 0x400000
)

// GetPfd2stable This read-only bitfield is for DIAGNOSTIC PURPOSES ONLY since the fractional divider should become stable quickly enough that this field will never need to be used by either device driver or application code
func (r *RegisterPfd480clrType) GetPfd2stable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd480clrFieldPfd2stableMask) != 0
}

const (
	RegisterPfd480clrFieldPfd2clkgateShift = 23
	RegisterPfd480clrFieldPfd2clkgateMask  = 0x800000
)

// GetPfd2clkgate IO Clock Gate
func (r *RegisterPfd480clrType) GetPfd2clkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd480clrFieldPfd2clkgateMask) != 0
}

// SetPfd2clkgate IO Clock Gate
func (r *RegisterPfd480clrType) SetPfd2clkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPfd480clrFieldPfd2clkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPfd480clrFieldPfd2clkgateMask)
	}
}

const (
	RegisterPfd480clrFieldPfd3fracShift = 24
	RegisterPfd480clrFieldPfd3fracMask  = 0x3f000000
)

// GetPfd3frac This field controls the fractional divide value
func (r *RegisterPfd480clrType) GetPfd3frac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPfd480clrFieldPfd3fracMask) >> RegisterPfd480clrFieldPfd3fracShift)
}

// SetPfd3frac This field controls the fractional divide value
func (r *RegisterPfd480clrType) SetPfd3frac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPfd480clrFieldPfd3fracMask)|(uint32(value)<<RegisterPfd480clrFieldPfd3fracShift))
}

const (
	RegisterPfd480clrFieldPfd3stableShift = 30
	RegisterPfd480clrFieldPfd3stableMask  = 0x40000000
)

// GetPfd3stable This read-only bitfield is for DIAGNOSTIC PURPOSES ONLY since the fractional divider should become stable quickly enough that this field will never need to be used by either device driver or application code
func (r *RegisterPfd480clrType) GetPfd3stable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd480clrFieldPfd3stableMask) != 0
}

const (
	RegisterPfd480clrFieldPfd3clkgateShift = 31
	RegisterPfd480clrFieldPfd3clkgateMask  = 0x80000000
)

// GetPfd3clkgate IO Clock Gate
func (r *RegisterPfd480clrType) GetPfd3clkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd480clrFieldPfd3clkgateMask) != 0
}

// SetPfd3clkgate IO Clock Gate
func (r *RegisterPfd480clrType) SetPfd3clkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPfd480clrFieldPfd3clkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPfd480clrFieldPfd3clkgateMask)
	}
}

// RegisterPfd480togType 480MHz Clock (PLL3) Phase Fractional Divider Control Register
type RegisterPfd480togType uint32

func (r *RegisterPfd480togType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPfd480togType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPfd480togType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPfd480togType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPfd480togType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPfd480togFieldPfd0fracShift = 0
	RegisterPfd480togFieldPfd0fracMask  = 0x3f
)

// GetPfd0frac This field controls the fractional divide value
func (r *RegisterPfd480togType) GetPfd0frac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPfd480togFieldPfd0fracMask) >> RegisterPfd480togFieldPfd0fracShift)
}

// SetPfd0frac This field controls the fractional divide value
func (r *RegisterPfd480togType) SetPfd0frac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPfd480togFieldPfd0fracMask)|(uint32(value)<<RegisterPfd480togFieldPfd0fracShift))
}

const (
	RegisterPfd480togFieldPfd0stableShift = 6
	RegisterPfd480togFieldPfd0stableMask  = 0x40
)

// GetPfd0stable This read-only bitfield is for DIAGNOSTIC PURPOSES ONLY since the fractional divider should become stable quickly enough that this field will never need to be used by either device driver or application code
func (r *RegisterPfd480togType) GetPfd0stable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd480togFieldPfd0stableMask) != 0
}

const (
	RegisterPfd480togFieldPfd0clkgateShift = 7
	RegisterPfd480togFieldPfd0clkgateMask  = 0x80
)

// GetPfd0clkgate If set to 1, the IO fractional divider clock (reference ref_pfd0) is off (power savings)
func (r *RegisterPfd480togType) GetPfd0clkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd480togFieldPfd0clkgateMask) != 0
}

// SetPfd0clkgate If set to 1, the IO fractional divider clock (reference ref_pfd0) is off (power savings)
func (r *RegisterPfd480togType) SetPfd0clkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPfd480togFieldPfd0clkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPfd480togFieldPfd0clkgateMask)
	}
}

const (
	RegisterPfd480togFieldPfd1fracShift = 8
	RegisterPfd480togFieldPfd1fracMask  = 0x3f00
)

// GetPfd1frac This field controls the fractional divide value
func (r *RegisterPfd480togType) GetPfd1frac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPfd480togFieldPfd1fracMask) >> RegisterPfd480togFieldPfd1fracShift)
}

// SetPfd1frac This field controls the fractional divide value
func (r *RegisterPfd480togType) SetPfd1frac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPfd480togFieldPfd1fracMask)|(uint32(value)<<RegisterPfd480togFieldPfd1fracShift))
}

const (
	RegisterPfd480togFieldPfd1stableShift = 14
	RegisterPfd480togFieldPfd1stableMask  = 0x4000
)

// GetPfd1stable This read-only bitfield is for DIAGNOSTIC PURPOSES ONLY since the fractional divider should become stable quickly enough that this field will never need to be used by either device driver or application code
func (r *RegisterPfd480togType) GetPfd1stable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd480togFieldPfd1stableMask) != 0
}

const (
	RegisterPfd480togFieldPfd1clkgateShift = 15
	RegisterPfd480togFieldPfd1clkgateMask  = 0x8000
)

// GetPfd1clkgate IO Clock Gate
func (r *RegisterPfd480togType) GetPfd1clkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd480togFieldPfd1clkgateMask) != 0
}

// SetPfd1clkgate IO Clock Gate
func (r *RegisterPfd480togType) SetPfd1clkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPfd480togFieldPfd1clkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPfd480togFieldPfd1clkgateMask)
	}
}

const (
	RegisterPfd480togFieldPfd2fracShift = 16
	RegisterPfd480togFieldPfd2fracMask  = 0x3f0000
)

// GetPfd2frac This field controls the fractional divide value
func (r *RegisterPfd480togType) GetPfd2frac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPfd480togFieldPfd2fracMask) >> RegisterPfd480togFieldPfd2fracShift)
}

// SetPfd2frac This field controls the fractional divide value
func (r *RegisterPfd480togType) SetPfd2frac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPfd480togFieldPfd2fracMask)|(uint32(value)<<RegisterPfd480togFieldPfd2fracShift))
}

const (
	RegisterPfd480togFieldPfd2stableShift = 22
	RegisterPfd480togFieldPfd2stableMask  = 0x400000
)

// GetPfd2stable This read-only bitfield is for DIAGNOSTIC PURPOSES ONLY since the fractional divider should become stable quickly enough that this field will never need to be used by either device driver or application code
func (r *RegisterPfd480togType) GetPfd2stable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd480togFieldPfd2stableMask) != 0
}

const (
	RegisterPfd480togFieldPfd2clkgateShift = 23
	RegisterPfd480togFieldPfd2clkgateMask  = 0x800000
)

// GetPfd2clkgate IO Clock Gate
func (r *RegisterPfd480togType) GetPfd2clkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd480togFieldPfd2clkgateMask) != 0
}

// SetPfd2clkgate IO Clock Gate
func (r *RegisterPfd480togType) SetPfd2clkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPfd480togFieldPfd2clkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPfd480togFieldPfd2clkgateMask)
	}
}

const (
	RegisterPfd480togFieldPfd3fracShift = 24
	RegisterPfd480togFieldPfd3fracMask  = 0x3f000000
)

// GetPfd3frac This field controls the fractional divide value
func (r *RegisterPfd480togType) GetPfd3frac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPfd480togFieldPfd3fracMask) >> RegisterPfd480togFieldPfd3fracShift)
}

// SetPfd3frac This field controls the fractional divide value
func (r *RegisterPfd480togType) SetPfd3frac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPfd480togFieldPfd3fracMask)|(uint32(value)<<RegisterPfd480togFieldPfd3fracShift))
}

const (
	RegisterPfd480togFieldPfd3stableShift = 30
	RegisterPfd480togFieldPfd3stableMask  = 0x40000000
)

// GetPfd3stable This read-only bitfield is for DIAGNOSTIC PURPOSES ONLY since the fractional divider should become stable quickly enough that this field will never need to be used by either device driver or application code
func (r *RegisterPfd480togType) GetPfd3stable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd480togFieldPfd3stableMask) != 0
}

const (
	RegisterPfd480togFieldPfd3clkgateShift = 31
	RegisterPfd480togFieldPfd3clkgateMask  = 0x80000000
)

// GetPfd3clkgate IO Clock Gate
func (r *RegisterPfd480togType) GetPfd3clkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd480togFieldPfd3clkgateMask) != 0
}

// SetPfd3clkgate IO Clock Gate
func (r *RegisterPfd480togType) SetPfd3clkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPfd480togFieldPfd3clkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPfd480togFieldPfd3clkgateMask)
	}
}

// RegisterPfd528Type 528MHz Clock (PLL2) Phase Fractional Divider Control Register
type RegisterPfd528Type uint32

func (r *RegisterPfd528Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPfd528Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPfd528Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPfd528Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPfd528Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPfd528FieldPfd0fracShift = 0
	RegisterPfd528FieldPfd0fracMask  = 0x3f
)

// GetPfd0frac This field controls the fractional divide value
func (r *RegisterPfd528Type) GetPfd0frac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPfd528FieldPfd0fracMask) >> RegisterPfd528FieldPfd0fracShift)
}

// SetPfd0frac This field controls the fractional divide value
func (r *RegisterPfd528Type) SetPfd0frac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPfd528FieldPfd0fracMask)|(uint32(value)<<RegisterPfd528FieldPfd0fracShift))
}

const (
	RegisterPfd528FieldPfd0stableShift = 6
	RegisterPfd528FieldPfd0stableMask  = 0x40
)

// GetPfd0stable This read-only bitfield is for DIAGNOSTIC PURPOSES ONLY since the fractional divider should become stable quickly enough that this field will never need to be used by either device driver or application code
func (r *RegisterPfd528Type) GetPfd0stable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd528FieldPfd0stableMask) != 0
}

const (
	RegisterPfd528FieldPfd0clkgateShift = 7
	RegisterPfd528FieldPfd0clkgateMask  = 0x80
)

// GetPfd0clkgate If set to 1, the IO fractional divider clock (reference ref_pfd0) is off (power savings)
func (r *RegisterPfd528Type) GetPfd0clkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd528FieldPfd0clkgateMask) != 0
}

// SetPfd0clkgate If set to 1, the IO fractional divider clock (reference ref_pfd0) is off (power savings)
func (r *RegisterPfd528Type) SetPfd0clkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPfd528FieldPfd0clkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPfd528FieldPfd0clkgateMask)
	}
}

const (
	RegisterPfd528FieldPfd1fracShift = 8
	RegisterPfd528FieldPfd1fracMask  = 0x3f00
)

// GetPfd1frac This field controls the fractional divide value
func (r *RegisterPfd528Type) GetPfd1frac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPfd528FieldPfd1fracMask) >> RegisterPfd528FieldPfd1fracShift)
}

// SetPfd1frac This field controls the fractional divide value
func (r *RegisterPfd528Type) SetPfd1frac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPfd528FieldPfd1fracMask)|(uint32(value)<<RegisterPfd528FieldPfd1fracShift))
}

const (
	RegisterPfd528FieldPfd1stableShift = 14
	RegisterPfd528FieldPfd1stableMask  = 0x4000
)

// GetPfd1stable This read-only bitfield is for DIAGNOSTIC PURPOSES ONLY since the fractional divider should become stable quickly enough that this field will never need to be used by either device driver or application code
func (r *RegisterPfd528Type) GetPfd1stable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd528FieldPfd1stableMask) != 0
}

const (
	RegisterPfd528FieldPfd1clkgateShift = 15
	RegisterPfd528FieldPfd1clkgateMask  = 0x8000
)

// GetPfd1clkgate IO Clock Gate
func (r *RegisterPfd528Type) GetPfd1clkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd528FieldPfd1clkgateMask) != 0
}

// SetPfd1clkgate IO Clock Gate
func (r *RegisterPfd528Type) SetPfd1clkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPfd528FieldPfd1clkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPfd528FieldPfd1clkgateMask)
	}
}

const (
	RegisterPfd528FieldPfd2fracShift = 16
	RegisterPfd528FieldPfd2fracMask  = 0x3f0000
)

// GetPfd2frac This field controls the fractional divide value
func (r *RegisterPfd528Type) GetPfd2frac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPfd528FieldPfd2fracMask) >> RegisterPfd528FieldPfd2fracShift)
}

// SetPfd2frac This field controls the fractional divide value
func (r *RegisterPfd528Type) SetPfd2frac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPfd528FieldPfd2fracMask)|(uint32(value)<<RegisterPfd528FieldPfd2fracShift))
}

const (
	RegisterPfd528FieldPfd2stableShift = 22
	RegisterPfd528FieldPfd2stableMask  = 0x400000
)

// GetPfd2stable This read-only bitfield is for DIAGNOSTIC PURPOSES ONLY since the fractional divider should become stable quickly enough that this field will never need to be used by either device driver or application code
func (r *RegisterPfd528Type) GetPfd2stable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd528FieldPfd2stableMask) != 0
}

const (
	RegisterPfd528FieldPfd2clkgateShift = 23
	RegisterPfd528FieldPfd2clkgateMask  = 0x800000
)

// GetPfd2clkgate IO Clock Gate
func (r *RegisterPfd528Type) GetPfd2clkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd528FieldPfd2clkgateMask) != 0
}

// SetPfd2clkgate IO Clock Gate
func (r *RegisterPfd528Type) SetPfd2clkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPfd528FieldPfd2clkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPfd528FieldPfd2clkgateMask)
	}
}

const (
	RegisterPfd528FieldPfd3fracShift = 24
	RegisterPfd528FieldPfd3fracMask  = 0x3f000000
)

// GetPfd3frac This field controls the fractional divide value
func (r *RegisterPfd528Type) GetPfd3frac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPfd528FieldPfd3fracMask) >> RegisterPfd528FieldPfd3fracShift)
}

// SetPfd3frac This field controls the fractional divide value
func (r *RegisterPfd528Type) SetPfd3frac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPfd528FieldPfd3fracMask)|(uint32(value)<<RegisterPfd528FieldPfd3fracShift))
}

const (
	RegisterPfd528FieldPfd3stableShift = 30
	RegisterPfd528FieldPfd3stableMask  = 0x40000000
)

// GetPfd3stable This read-only bitfield is for DIAGNOSTIC PURPOSES ONLY since the fractional divider should become stable quickly enough that this field will never need to be used by either device driver or application code
func (r *RegisterPfd528Type) GetPfd3stable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd528FieldPfd3stableMask) != 0
}

const (
	RegisterPfd528FieldPfd3clkgateShift = 31
	RegisterPfd528FieldPfd3clkgateMask  = 0x80000000
)

// GetPfd3clkgate IO Clock Gate
func (r *RegisterPfd528Type) GetPfd3clkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd528FieldPfd3clkgateMask) != 0
}

// SetPfd3clkgate IO Clock Gate
func (r *RegisterPfd528Type) SetPfd3clkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPfd528FieldPfd3clkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPfd528FieldPfd3clkgateMask)
	}
}

// RegisterPfd528setType 528MHz Clock (PLL2) Phase Fractional Divider Control Register
type RegisterPfd528setType uint32

func (r *RegisterPfd528setType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPfd528setType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPfd528setType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPfd528setType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPfd528setType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPfd528setFieldPfd0fracShift = 0
	RegisterPfd528setFieldPfd0fracMask  = 0x3f
)

// GetPfd0frac This field controls the fractional divide value
func (r *RegisterPfd528setType) GetPfd0frac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPfd528setFieldPfd0fracMask) >> RegisterPfd528setFieldPfd0fracShift)
}

// SetPfd0frac This field controls the fractional divide value
func (r *RegisterPfd528setType) SetPfd0frac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPfd528setFieldPfd0fracMask)|(uint32(value)<<RegisterPfd528setFieldPfd0fracShift))
}

const (
	RegisterPfd528setFieldPfd0stableShift = 6
	RegisterPfd528setFieldPfd0stableMask  = 0x40
)

// GetPfd0stable This read-only bitfield is for DIAGNOSTIC PURPOSES ONLY since the fractional divider should become stable quickly enough that this field will never need to be used by either device driver or application code
func (r *RegisterPfd528setType) GetPfd0stable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd528setFieldPfd0stableMask) != 0
}

const (
	RegisterPfd528setFieldPfd0clkgateShift = 7
	RegisterPfd528setFieldPfd0clkgateMask  = 0x80
)

// GetPfd0clkgate If set to 1, the IO fractional divider clock (reference ref_pfd0) is off (power savings)
func (r *RegisterPfd528setType) GetPfd0clkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd528setFieldPfd0clkgateMask) != 0
}

// SetPfd0clkgate If set to 1, the IO fractional divider clock (reference ref_pfd0) is off (power savings)
func (r *RegisterPfd528setType) SetPfd0clkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPfd528setFieldPfd0clkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPfd528setFieldPfd0clkgateMask)
	}
}

const (
	RegisterPfd528setFieldPfd1fracShift = 8
	RegisterPfd528setFieldPfd1fracMask  = 0x3f00
)

// GetPfd1frac This field controls the fractional divide value
func (r *RegisterPfd528setType) GetPfd1frac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPfd528setFieldPfd1fracMask) >> RegisterPfd528setFieldPfd1fracShift)
}

// SetPfd1frac This field controls the fractional divide value
func (r *RegisterPfd528setType) SetPfd1frac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPfd528setFieldPfd1fracMask)|(uint32(value)<<RegisterPfd528setFieldPfd1fracShift))
}

const (
	RegisterPfd528setFieldPfd1stableShift = 14
	RegisterPfd528setFieldPfd1stableMask  = 0x4000
)

// GetPfd1stable This read-only bitfield is for DIAGNOSTIC PURPOSES ONLY since the fractional divider should become stable quickly enough that this field will never need to be used by either device driver or application code
func (r *RegisterPfd528setType) GetPfd1stable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd528setFieldPfd1stableMask) != 0
}

const (
	RegisterPfd528setFieldPfd1clkgateShift = 15
	RegisterPfd528setFieldPfd1clkgateMask  = 0x8000
)

// GetPfd1clkgate IO Clock Gate
func (r *RegisterPfd528setType) GetPfd1clkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd528setFieldPfd1clkgateMask) != 0
}

// SetPfd1clkgate IO Clock Gate
func (r *RegisterPfd528setType) SetPfd1clkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPfd528setFieldPfd1clkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPfd528setFieldPfd1clkgateMask)
	}
}

const (
	RegisterPfd528setFieldPfd2fracShift = 16
	RegisterPfd528setFieldPfd2fracMask  = 0x3f0000
)

// GetPfd2frac This field controls the fractional divide value
func (r *RegisterPfd528setType) GetPfd2frac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPfd528setFieldPfd2fracMask) >> RegisterPfd528setFieldPfd2fracShift)
}

// SetPfd2frac This field controls the fractional divide value
func (r *RegisterPfd528setType) SetPfd2frac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPfd528setFieldPfd2fracMask)|(uint32(value)<<RegisterPfd528setFieldPfd2fracShift))
}

const (
	RegisterPfd528setFieldPfd2stableShift = 22
	RegisterPfd528setFieldPfd2stableMask  = 0x400000
)

// GetPfd2stable This read-only bitfield is for DIAGNOSTIC PURPOSES ONLY since the fractional divider should become stable quickly enough that this field will never need to be used by either device driver or application code
func (r *RegisterPfd528setType) GetPfd2stable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd528setFieldPfd2stableMask) != 0
}

const (
	RegisterPfd528setFieldPfd2clkgateShift = 23
	RegisterPfd528setFieldPfd2clkgateMask  = 0x800000
)

// GetPfd2clkgate IO Clock Gate
func (r *RegisterPfd528setType) GetPfd2clkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd528setFieldPfd2clkgateMask) != 0
}

// SetPfd2clkgate IO Clock Gate
func (r *RegisterPfd528setType) SetPfd2clkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPfd528setFieldPfd2clkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPfd528setFieldPfd2clkgateMask)
	}
}

const (
	RegisterPfd528setFieldPfd3fracShift = 24
	RegisterPfd528setFieldPfd3fracMask  = 0x3f000000
)

// GetPfd3frac This field controls the fractional divide value
func (r *RegisterPfd528setType) GetPfd3frac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPfd528setFieldPfd3fracMask) >> RegisterPfd528setFieldPfd3fracShift)
}

// SetPfd3frac This field controls the fractional divide value
func (r *RegisterPfd528setType) SetPfd3frac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPfd528setFieldPfd3fracMask)|(uint32(value)<<RegisterPfd528setFieldPfd3fracShift))
}

const (
	RegisterPfd528setFieldPfd3stableShift = 30
	RegisterPfd528setFieldPfd3stableMask  = 0x40000000
)

// GetPfd3stable This read-only bitfield is for DIAGNOSTIC PURPOSES ONLY since the fractional divider should become stable quickly enough that this field will never need to be used by either device driver or application code
func (r *RegisterPfd528setType) GetPfd3stable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd528setFieldPfd3stableMask) != 0
}

const (
	RegisterPfd528setFieldPfd3clkgateShift = 31
	RegisterPfd528setFieldPfd3clkgateMask  = 0x80000000
)

// GetPfd3clkgate IO Clock Gate
func (r *RegisterPfd528setType) GetPfd3clkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd528setFieldPfd3clkgateMask) != 0
}

// SetPfd3clkgate IO Clock Gate
func (r *RegisterPfd528setType) SetPfd3clkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPfd528setFieldPfd3clkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPfd528setFieldPfd3clkgateMask)
	}
}

// RegisterPfd528clrType 528MHz Clock (PLL2) Phase Fractional Divider Control Register
type RegisterPfd528clrType uint32

func (r *RegisterPfd528clrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPfd528clrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPfd528clrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPfd528clrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPfd528clrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPfd528clrFieldPfd0fracShift = 0
	RegisterPfd528clrFieldPfd0fracMask  = 0x3f
)

// GetPfd0frac This field controls the fractional divide value
func (r *RegisterPfd528clrType) GetPfd0frac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPfd528clrFieldPfd0fracMask) >> RegisterPfd528clrFieldPfd0fracShift)
}

// SetPfd0frac This field controls the fractional divide value
func (r *RegisterPfd528clrType) SetPfd0frac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPfd528clrFieldPfd0fracMask)|(uint32(value)<<RegisterPfd528clrFieldPfd0fracShift))
}

const (
	RegisterPfd528clrFieldPfd0stableShift = 6
	RegisterPfd528clrFieldPfd0stableMask  = 0x40
)

// GetPfd0stable This read-only bitfield is for DIAGNOSTIC PURPOSES ONLY since the fractional divider should become stable quickly enough that this field will never need to be used by either device driver or application code
func (r *RegisterPfd528clrType) GetPfd0stable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd528clrFieldPfd0stableMask) != 0
}

const (
	RegisterPfd528clrFieldPfd0clkgateShift = 7
	RegisterPfd528clrFieldPfd0clkgateMask  = 0x80
)

// GetPfd0clkgate If set to 1, the IO fractional divider clock (reference ref_pfd0) is off (power savings)
func (r *RegisterPfd528clrType) GetPfd0clkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd528clrFieldPfd0clkgateMask) != 0
}

// SetPfd0clkgate If set to 1, the IO fractional divider clock (reference ref_pfd0) is off (power savings)
func (r *RegisterPfd528clrType) SetPfd0clkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPfd528clrFieldPfd0clkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPfd528clrFieldPfd0clkgateMask)
	}
}

const (
	RegisterPfd528clrFieldPfd1fracShift = 8
	RegisterPfd528clrFieldPfd1fracMask  = 0x3f00
)

// GetPfd1frac This field controls the fractional divide value
func (r *RegisterPfd528clrType) GetPfd1frac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPfd528clrFieldPfd1fracMask) >> RegisterPfd528clrFieldPfd1fracShift)
}

// SetPfd1frac This field controls the fractional divide value
func (r *RegisterPfd528clrType) SetPfd1frac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPfd528clrFieldPfd1fracMask)|(uint32(value)<<RegisterPfd528clrFieldPfd1fracShift))
}

const (
	RegisterPfd528clrFieldPfd1stableShift = 14
	RegisterPfd528clrFieldPfd1stableMask  = 0x4000
)

// GetPfd1stable This read-only bitfield is for DIAGNOSTIC PURPOSES ONLY since the fractional divider should become stable quickly enough that this field will never need to be used by either device driver or application code
func (r *RegisterPfd528clrType) GetPfd1stable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd528clrFieldPfd1stableMask) != 0
}

const (
	RegisterPfd528clrFieldPfd1clkgateShift = 15
	RegisterPfd528clrFieldPfd1clkgateMask  = 0x8000
)

// GetPfd1clkgate IO Clock Gate
func (r *RegisterPfd528clrType) GetPfd1clkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd528clrFieldPfd1clkgateMask) != 0
}

// SetPfd1clkgate IO Clock Gate
func (r *RegisterPfd528clrType) SetPfd1clkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPfd528clrFieldPfd1clkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPfd528clrFieldPfd1clkgateMask)
	}
}

const (
	RegisterPfd528clrFieldPfd2fracShift = 16
	RegisterPfd528clrFieldPfd2fracMask  = 0x3f0000
)

// GetPfd2frac This field controls the fractional divide value
func (r *RegisterPfd528clrType) GetPfd2frac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPfd528clrFieldPfd2fracMask) >> RegisterPfd528clrFieldPfd2fracShift)
}

// SetPfd2frac This field controls the fractional divide value
func (r *RegisterPfd528clrType) SetPfd2frac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPfd528clrFieldPfd2fracMask)|(uint32(value)<<RegisterPfd528clrFieldPfd2fracShift))
}

const (
	RegisterPfd528clrFieldPfd2stableShift = 22
	RegisterPfd528clrFieldPfd2stableMask  = 0x400000
)

// GetPfd2stable This read-only bitfield is for DIAGNOSTIC PURPOSES ONLY since the fractional divider should become stable quickly enough that this field will never need to be used by either device driver or application code
func (r *RegisterPfd528clrType) GetPfd2stable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd528clrFieldPfd2stableMask) != 0
}

const (
	RegisterPfd528clrFieldPfd2clkgateShift = 23
	RegisterPfd528clrFieldPfd2clkgateMask  = 0x800000
)

// GetPfd2clkgate IO Clock Gate
func (r *RegisterPfd528clrType) GetPfd2clkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd528clrFieldPfd2clkgateMask) != 0
}

// SetPfd2clkgate IO Clock Gate
func (r *RegisterPfd528clrType) SetPfd2clkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPfd528clrFieldPfd2clkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPfd528clrFieldPfd2clkgateMask)
	}
}

const (
	RegisterPfd528clrFieldPfd3fracShift = 24
	RegisterPfd528clrFieldPfd3fracMask  = 0x3f000000
)

// GetPfd3frac This field controls the fractional divide value
func (r *RegisterPfd528clrType) GetPfd3frac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPfd528clrFieldPfd3fracMask) >> RegisterPfd528clrFieldPfd3fracShift)
}

// SetPfd3frac This field controls the fractional divide value
func (r *RegisterPfd528clrType) SetPfd3frac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPfd528clrFieldPfd3fracMask)|(uint32(value)<<RegisterPfd528clrFieldPfd3fracShift))
}

const (
	RegisterPfd528clrFieldPfd3stableShift = 30
	RegisterPfd528clrFieldPfd3stableMask  = 0x40000000
)

// GetPfd3stable This read-only bitfield is for DIAGNOSTIC PURPOSES ONLY since the fractional divider should become stable quickly enough that this field will never need to be used by either device driver or application code
func (r *RegisterPfd528clrType) GetPfd3stable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd528clrFieldPfd3stableMask) != 0
}

const (
	RegisterPfd528clrFieldPfd3clkgateShift = 31
	RegisterPfd528clrFieldPfd3clkgateMask  = 0x80000000
)

// GetPfd3clkgate IO Clock Gate
func (r *RegisterPfd528clrType) GetPfd3clkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd528clrFieldPfd3clkgateMask) != 0
}

// SetPfd3clkgate IO Clock Gate
func (r *RegisterPfd528clrType) SetPfd3clkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPfd528clrFieldPfd3clkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPfd528clrFieldPfd3clkgateMask)
	}
}

// RegisterPfd528togType 528MHz Clock (PLL2) Phase Fractional Divider Control Register
type RegisterPfd528togType uint32

func (r *RegisterPfd528togType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPfd528togType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPfd528togType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPfd528togType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPfd528togType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPfd528togFieldPfd0fracShift = 0
	RegisterPfd528togFieldPfd0fracMask  = 0x3f
)

// GetPfd0frac This field controls the fractional divide value
func (r *RegisterPfd528togType) GetPfd0frac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPfd528togFieldPfd0fracMask) >> RegisterPfd528togFieldPfd0fracShift)
}

// SetPfd0frac This field controls the fractional divide value
func (r *RegisterPfd528togType) SetPfd0frac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPfd528togFieldPfd0fracMask)|(uint32(value)<<RegisterPfd528togFieldPfd0fracShift))
}

const (
	RegisterPfd528togFieldPfd0stableShift = 6
	RegisterPfd528togFieldPfd0stableMask  = 0x40
)

// GetPfd0stable This read-only bitfield is for DIAGNOSTIC PURPOSES ONLY since the fractional divider should become stable quickly enough that this field will never need to be used by either device driver or application code
func (r *RegisterPfd528togType) GetPfd0stable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd528togFieldPfd0stableMask) != 0
}

const (
	RegisterPfd528togFieldPfd0clkgateShift = 7
	RegisterPfd528togFieldPfd0clkgateMask  = 0x80
)

// GetPfd0clkgate If set to 1, the IO fractional divider clock (reference ref_pfd0) is off (power savings)
func (r *RegisterPfd528togType) GetPfd0clkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd528togFieldPfd0clkgateMask) != 0
}

// SetPfd0clkgate If set to 1, the IO fractional divider clock (reference ref_pfd0) is off (power savings)
func (r *RegisterPfd528togType) SetPfd0clkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPfd528togFieldPfd0clkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPfd528togFieldPfd0clkgateMask)
	}
}

const (
	RegisterPfd528togFieldPfd1fracShift = 8
	RegisterPfd528togFieldPfd1fracMask  = 0x3f00
)

// GetPfd1frac This field controls the fractional divide value
func (r *RegisterPfd528togType) GetPfd1frac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPfd528togFieldPfd1fracMask) >> RegisterPfd528togFieldPfd1fracShift)
}

// SetPfd1frac This field controls the fractional divide value
func (r *RegisterPfd528togType) SetPfd1frac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPfd528togFieldPfd1fracMask)|(uint32(value)<<RegisterPfd528togFieldPfd1fracShift))
}

const (
	RegisterPfd528togFieldPfd1stableShift = 14
	RegisterPfd528togFieldPfd1stableMask  = 0x4000
)

// GetPfd1stable This read-only bitfield is for DIAGNOSTIC PURPOSES ONLY since the fractional divider should become stable quickly enough that this field will never need to be used by either device driver or application code
func (r *RegisterPfd528togType) GetPfd1stable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd528togFieldPfd1stableMask) != 0
}

const (
	RegisterPfd528togFieldPfd1clkgateShift = 15
	RegisterPfd528togFieldPfd1clkgateMask  = 0x8000
)

// GetPfd1clkgate IO Clock Gate
func (r *RegisterPfd528togType) GetPfd1clkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd528togFieldPfd1clkgateMask) != 0
}

// SetPfd1clkgate IO Clock Gate
func (r *RegisterPfd528togType) SetPfd1clkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPfd528togFieldPfd1clkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPfd528togFieldPfd1clkgateMask)
	}
}

const (
	RegisterPfd528togFieldPfd2fracShift = 16
	RegisterPfd528togFieldPfd2fracMask  = 0x3f0000
)

// GetPfd2frac This field controls the fractional divide value
func (r *RegisterPfd528togType) GetPfd2frac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPfd528togFieldPfd2fracMask) >> RegisterPfd528togFieldPfd2fracShift)
}

// SetPfd2frac This field controls the fractional divide value
func (r *RegisterPfd528togType) SetPfd2frac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPfd528togFieldPfd2fracMask)|(uint32(value)<<RegisterPfd528togFieldPfd2fracShift))
}

const (
	RegisterPfd528togFieldPfd2stableShift = 22
	RegisterPfd528togFieldPfd2stableMask  = 0x400000
)

// GetPfd2stable This read-only bitfield is for DIAGNOSTIC PURPOSES ONLY since the fractional divider should become stable quickly enough that this field will never need to be used by either device driver or application code
func (r *RegisterPfd528togType) GetPfd2stable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd528togFieldPfd2stableMask) != 0
}

const (
	RegisterPfd528togFieldPfd2clkgateShift = 23
	RegisterPfd528togFieldPfd2clkgateMask  = 0x800000
)

// GetPfd2clkgate IO Clock Gate
func (r *RegisterPfd528togType) GetPfd2clkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd528togFieldPfd2clkgateMask) != 0
}

// SetPfd2clkgate IO Clock Gate
func (r *RegisterPfd528togType) SetPfd2clkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPfd528togFieldPfd2clkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPfd528togFieldPfd2clkgateMask)
	}
}

const (
	RegisterPfd528togFieldPfd3fracShift = 24
	RegisterPfd528togFieldPfd3fracMask  = 0x3f000000
)

// GetPfd3frac This field controls the fractional divide value
func (r *RegisterPfd528togType) GetPfd3frac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPfd528togFieldPfd3fracMask) >> RegisterPfd528togFieldPfd3fracShift)
}

// SetPfd3frac This field controls the fractional divide value
func (r *RegisterPfd528togType) SetPfd3frac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPfd528togFieldPfd3fracMask)|(uint32(value)<<RegisterPfd528togFieldPfd3fracShift))
}

const (
	RegisterPfd528togFieldPfd3stableShift = 30
	RegisterPfd528togFieldPfd3stableMask  = 0x40000000
)

// GetPfd3stable This read-only bitfield is for DIAGNOSTIC PURPOSES ONLY since the fractional divider should become stable quickly enough that this field will never need to be used by either device driver or application code
func (r *RegisterPfd528togType) GetPfd3stable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd528togFieldPfd3stableMask) != 0
}

const (
	RegisterPfd528togFieldPfd3clkgateShift = 31
	RegisterPfd528togFieldPfd3clkgateMask  = 0x80000000
)

// GetPfd3clkgate IO Clock Gate
func (r *RegisterPfd528togType) GetPfd3clkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPfd528togFieldPfd3clkgateMask) != 0
}

// SetPfd3clkgate IO Clock Gate
func (r *RegisterPfd528togType) SetPfd3clkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPfd528togFieldPfd3clkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPfd528togFieldPfd3clkgateMask)
	}
}

// RegisterMisc0Type Miscellaneous Register 0
type RegisterMisc0Type uint32

func (r *RegisterMisc0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMisc0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMisc0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMisc0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMisc0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMisc0FieldReftoppwdShift = 0
	RegisterMisc0FieldReftoppwdMask  = 0x1
)

// GetReftoppwd Control bit to power-down the analog bandgap reference circuitry
func (r *RegisterMisc0Type) GetReftoppwd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldReftoppwdMask) != 0
}

// SetReftoppwd Control bit to power-down the analog bandgap reference circuitry
func (r *RegisterMisc0Type) SetReftoppwd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0FieldReftoppwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldReftoppwdMask)
	}
}

type RegisterMisc0FieldReftop_selfbiasoffEnumType bool

const (
	// RegisterMisc0FieldReftopselfbiasoffEnumReftop_selfbiasoff_0 Uses coarse bias currents for startup
	RegisterMisc0FieldReftopselfbiasoffEnumReftop_selfbiasoff_0 RegisterMisc0FieldReftop_selfbiasoffEnumType = false

	// RegisterMisc0FieldReftopselfbiasoffEnumReftop_selfbiasoff_1 Uses bandgap-based bias currents for best performance.
	RegisterMisc0FieldReftopselfbiasoffEnumReftop_selfbiasoff_1 RegisterMisc0FieldReftop_selfbiasoffEnumType = true

	RegisterMisc0FieldReftopselfbiasoffShift = 3
	RegisterMisc0FieldReftopselfbiasoffMask  = 0x8
)

// GetReftopselfbiasoff Control bit to disable the self-bias circuit in the analog bandgap
func (r *RegisterMisc0Type) GetReftopselfbiasoff() RegisterMisc0FieldReftop_selfbiasoffEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldReftopselfbiasoffMask) != 0
}

// SetReftopselfbiasoff Control bit to disable the self-bias circuit in the analog bandgap
func (r *RegisterMisc0Type) SetReftopselfbiasoff(value RegisterMisc0FieldReftop_selfbiasoffEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0FieldReftopselfbiasoffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldReftopselfbiasoffMask)
	}
}

type RegisterMisc0FieldReftop_vbgadjEnumType uint8

const (
	// RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_0 Nominal VBG
	RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_0 RegisterMisc0FieldReftop_vbgadjEnumType = 0x0

	// RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_1 VBG+0.78%
	RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_1 RegisterMisc0FieldReftop_vbgadjEnumType = 0x1

	// RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_2 VBG+1.56%
	RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_2 RegisterMisc0FieldReftop_vbgadjEnumType = 0x2

	// RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_3 VBG+2.34%
	RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_3 RegisterMisc0FieldReftop_vbgadjEnumType = 0x3

	// RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_4 VBG-0.78%
	RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_4 RegisterMisc0FieldReftop_vbgadjEnumType = 0x4

	// RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_5 VBG-1.56%
	RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_5 RegisterMisc0FieldReftop_vbgadjEnumType = 0x5

	// RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_6 VBG-2.34%
	RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_6 RegisterMisc0FieldReftop_vbgadjEnumType = 0x6

	// RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_7 VBG-3.12%
	RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_7 RegisterMisc0FieldReftop_vbgadjEnumType = 0x7

	RegisterMisc0FieldReftopvbgadjShift = 4
	RegisterMisc0FieldReftopvbgadjMask  = 0x70
)

// GetReftopvbgadj Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc0Type) GetReftopvbgadj() RegisterMisc0FieldReftop_vbgadjEnumType {
	return RegisterMisc0FieldReftop_vbgadjEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldReftopvbgadjMask) >> RegisterMisc0FieldReftopvbgadjShift)
}

// SetReftopvbgadj Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc0Type) SetReftopvbgadj(value RegisterMisc0FieldReftop_vbgadjEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldReftopvbgadjMask)|(uint32(value)<<RegisterMisc0FieldReftopvbgadjShift))
}

const (
	RegisterMisc0FieldReftopvbgupShift = 7
	RegisterMisc0FieldReftopvbgupMask  = 0x80
)

// GetReftopvbgup Status bit that signals the analog bandgap voltage is up and stable
func (r *RegisterMisc0Type) GetReftopvbgup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldReftopvbgupMask) != 0
}

// SetReftopvbgup Status bit that signals the analog bandgap voltage is up and stable
func (r *RegisterMisc0Type) SetReftopvbgup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0FieldReftopvbgupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldReftopvbgupMask)
	}
}

type RegisterMisc0FieldStop_mode_configEnumType uint8

const (
	// RegisterMisc0FieldStopmodeconfigEnumStop_mode_config_0 All analog except RTC powered down on stop mode assertion.
	RegisterMisc0FieldStopmodeconfigEnumStop_mode_config_0 RegisterMisc0FieldStop_mode_configEnumType = 0x0

	// RegisterMisc0FieldStopmodeconfigEnumStop_mode_config_1 Beside RTC, analog bandgap, 1p1 and 2p5 regulators are also on.
	RegisterMisc0FieldStopmodeconfigEnumStop_mode_config_1 RegisterMisc0FieldStop_mode_configEnumType = 0x1

	// RegisterMisc0FieldStopmodeconfigEnumStop_mode_config_2 Beside RTC, 1p1 and 2p5 regulators are also on, low-power bandgap is selected so that the normal analog bandgap together with the rest analog is powered down.
	RegisterMisc0FieldStopmodeconfigEnumStop_mode_config_2 RegisterMisc0FieldStop_mode_configEnumType = 0x2

	// RegisterMisc0FieldStopmodeconfigEnumStop_mode_config_3 Beside RTC, low-power bandgap is selected and the rest analog is powered down.
	RegisterMisc0FieldStopmodeconfigEnumStop_mode_config_3 RegisterMisc0FieldStop_mode_configEnumType = 0x3

	RegisterMisc0FieldStopmodeconfigShift = 10
	RegisterMisc0FieldStopmodeconfigMask  = 0xc00
)

// GetStopmodeconfig Configure the analog behavior in stop mode.
func (r *RegisterMisc0Type) GetStopmodeconfig() RegisterMisc0FieldStop_mode_configEnumType {
	return RegisterMisc0FieldStop_mode_configEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldStopmodeconfigMask) >> RegisterMisc0FieldStopmodeconfigShift)
}

// SetStopmodeconfig Configure the analog behavior in stop mode.
func (r *RegisterMisc0Type) SetStopmodeconfig(value RegisterMisc0FieldStop_mode_configEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldStopmodeconfigMask)|(uint32(value)<<RegisterMisc0FieldStopmodeconfigShift))
}

type RegisterMisc0FieldDiscon_high_snvsEnumType bool

const (
	// RegisterMisc0FieldDisconhighsnvsEnumDiscon_high_snvs_0 Turn on the switch
	RegisterMisc0FieldDisconhighsnvsEnumDiscon_high_snvs_0 RegisterMisc0FieldDiscon_high_snvsEnumType = false

	// RegisterMisc0FieldDisconhighsnvsEnumDiscon_high_snvs_1 Turn off the switch
	RegisterMisc0FieldDisconhighsnvsEnumDiscon_high_snvs_1 RegisterMisc0FieldDiscon_high_snvsEnumType = true

	RegisterMisc0FieldDisconhighsnvsShift = 12
	RegisterMisc0FieldDisconhighsnvsMask  = 0x1000
)

// GetDisconhighsnvs This bit controls a switch from VDD_HIGH_IN to VDD_SNVS_IN.
func (r *RegisterMisc0Type) GetDisconhighsnvs() RegisterMisc0FieldDiscon_high_snvsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldDisconhighsnvsMask) != 0
}

// SetDisconhighsnvs This bit controls a switch from VDD_HIGH_IN to VDD_SNVS_IN.
func (r *RegisterMisc0Type) SetDisconhighsnvs(value RegisterMisc0FieldDiscon_high_snvsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0FieldDisconhighsnvsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldDisconhighsnvsMask)
	}
}

type RegisterMisc0FieldOsc_iEnumType uint8

const (
	// RegisterMisc0FieldOsciEnumNominal Nominal
	RegisterMisc0FieldOsciEnumNominal RegisterMisc0FieldOsc_iEnumType = 0x0

	// RegisterMisc0FieldOsciEnumMinus_12_5_percent Decrease current by 12.5%
	RegisterMisc0FieldOsciEnumMinus_12_5_percent RegisterMisc0FieldOsc_iEnumType = 0x1

	// RegisterMisc0FieldOsciEnumMinus_25_percent Decrease current by 25.0%
	RegisterMisc0FieldOsciEnumMinus_25_percent RegisterMisc0FieldOsc_iEnumType = 0x2

	// RegisterMisc0FieldOsciEnumMinus_37_5_percent Decrease current by 37.5%
	RegisterMisc0FieldOsciEnumMinus_37_5_percent RegisterMisc0FieldOsc_iEnumType = 0x3

	RegisterMisc0FieldOsciShift = 13
	RegisterMisc0FieldOsciMask  = 0x6000
)

// GetOsci This field determines the bias current in the 24MHz oscillator
func (r *RegisterMisc0Type) GetOsci() RegisterMisc0FieldOsc_iEnumType {
	return RegisterMisc0FieldOsc_iEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldOsciMask) >> RegisterMisc0FieldOsciShift)
}

// SetOsci This field determines the bias current in the 24MHz oscillator
func (r *RegisterMisc0Type) SetOsci(value RegisterMisc0FieldOsc_iEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldOsciMask)|(uint32(value)<<RegisterMisc0FieldOsciShift))
}

const (
	RegisterMisc0FieldOscxtalokShift = 15
	RegisterMisc0FieldOscxtalokMask  = 0x8000
)

// GetOscxtalok Status bit that signals that the output of the 24-MHz crystal oscillator is stable
func (r *RegisterMisc0Type) GetOscxtalok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldOscxtalokMask) != 0
}

const (
	RegisterMisc0FieldOscxtalokenShift = 16
	RegisterMisc0FieldOscxtalokenMask  = 0x10000
)

// GetOscxtaloken This bit enables the detector that signals when the 24MHz crystal oscillator is stable
func (r *RegisterMisc0Type) GetOscxtaloken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldOscxtalokenMask) != 0
}

// SetOscxtaloken This bit enables the detector that signals when the 24MHz crystal oscillator is stable
func (r *RegisterMisc0Type) SetOscxtaloken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0FieldOscxtalokenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldOscxtalokenMask)
	}
}

type RegisterMisc0FieldClkgate_ctrlEnumType bool

const (
	// RegisterMisc0FieldClkgatectrlEnumAllow_auto_gate Allow the logic to automatically gate the clock when the XTAL is powered down.
	RegisterMisc0FieldClkgatectrlEnumAllow_auto_gate RegisterMisc0FieldClkgate_ctrlEnumType = false

	// RegisterMisc0FieldClkgatectrlEnumNo_auto_gate Prevent the logic from ever gating off the clock.
	RegisterMisc0FieldClkgatectrlEnumNo_auto_gate RegisterMisc0FieldClkgate_ctrlEnumType = true

	RegisterMisc0FieldClkgatectrlShift = 25
	RegisterMisc0FieldClkgatectrlMask  = 0x2000000
)

// GetClkgatectrl This bit allows disabling the clock gate (always ungated) for the xtal 24MHz clock that clocks the digital logic in the analog block
func (r *RegisterMisc0Type) GetClkgatectrl() RegisterMisc0FieldClkgate_ctrlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldClkgatectrlMask) != 0
}

// SetClkgatectrl This bit allows disabling the clock gate (always ungated) for the xtal 24MHz clock that clocks the digital logic in the analog block
func (r *RegisterMisc0Type) SetClkgatectrl(value RegisterMisc0FieldClkgate_ctrlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0FieldClkgatectrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldClkgatectrlMask)
	}
}

type RegisterMisc0FieldClkgate_delayEnumType uint8

const (
	// RegisterMisc0FieldClkgatedelayEnumClkgate_delay_0 0.5ms
	RegisterMisc0FieldClkgatedelayEnumClkgate_delay_0 RegisterMisc0FieldClkgate_delayEnumType = 0x0

	// RegisterMisc0FieldClkgatedelayEnumClkgate_delay_1 1.0ms
	RegisterMisc0FieldClkgatedelayEnumClkgate_delay_1 RegisterMisc0FieldClkgate_delayEnumType = 0x1

	// RegisterMisc0FieldClkgatedelayEnumClkgate_delay_2 2.0ms
	RegisterMisc0FieldClkgatedelayEnumClkgate_delay_2 RegisterMisc0FieldClkgate_delayEnumType = 0x2

	// RegisterMisc0FieldClkgatedelayEnumClkgate_delay_3 3.0ms
	RegisterMisc0FieldClkgatedelayEnumClkgate_delay_3 RegisterMisc0FieldClkgate_delayEnumType = 0x3

	// RegisterMisc0FieldClkgatedelayEnumClkgate_delay_4 4.0ms
	RegisterMisc0FieldClkgatedelayEnumClkgate_delay_4 RegisterMisc0FieldClkgate_delayEnumType = 0x4

	// RegisterMisc0FieldClkgatedelayEnumClkgate_delay_5 5.0ms
	RegisterMisc0FieldClkgatedelayEnumClkgate_delay_5 RegisterMisc0FieldClkgate_delayEnumType = 0x5

	// RegisterMisc0FieldClkgatedelayEnumClkgate_delay_6 6.0ms
	RegisterMisc0FieldClkgatedelayEnumClkgate_delay_6 RegisterMisc0FieldClkgate_delayEnumType = 0x6

	// RegisterMisc0FieldClkgatedelayEnumClkgate_delay_7 7.0ms
	RegisterMisc0FieldClkgatedelayEnumClkgate_delay_7 RegisterMisc0FieldClkgate_delayEnumType = 0x7

	RegisterMisc0FieldClkgatedelayShift = 26
	RegisterMisc0FieldClkgatedelayMask  = 0x1c000000
)

// GetClkgatedelay This field specifies the delay between powering up the XTAL 24MHz clock and releasing the clock to the digital logic inside the analog block
func (r *RegisterMisc0Type) GetClkgatedelay() RegisterMisc0FieldClkgate_delayEnumType {
	return RegisterMisc0FieldClkgate_delayEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldClkgatedelayMask) >> RegisterMisc0FieldClkgatedelayShift)
}

// SetClkgatedelay This field specifies the delay between powering up the XTAL 24MHz clock and releasing the clock to the digital logic inside the analog block
func (r *RegisterMisc0Type) SetClkgatedelay(value RegisterMisc0FieldClkgate_delayEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldClkgatedelayMask)|(uint32(value)<<RegisterMisc0FieldClkgatedelayShift))
}

type RegisterMisc0FieldRtc_xtal_sourceEnumType bool

const (
	// RegisterMisc0FieldRtcxtalsourceEnumRtc_xtal_source_0 Internal ring oscillator
	RegisterMisc0FieldRtcxtalsourceEnumRtc_xtal_source_0 RegisterMisc0FieldRtc_xtal_sourceEnumType = false

	// RegisterMisc0FieldRtcxtalsourceEnumRtc_xtal_source_1 RTC_XTAL
	RegisterMisc0FieldRtcxtalsourceEnumRtc_xtal_source_1 RegisterMisc0FieldRtc_xtal_sourceEnumType = true

	RegisterMisc0FieldRtcxtalsourceShift = 29
	RegisterMisc0FieldRtcxtalsourceMask  = 0x20000000
)

// GetRtcxtalsource This field indicates which chip source is being used for the rtc clock
func (r *RegisterMisc0Type) GetRtcxtalsource() RegisterMisc0FieldRtc_xtal_sourceEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldRtcxtalsourceMask) != 0
}

// SetRtcxtalsource This field indicates which chip source is being used for the rtc clock
func (r *RegisterMisc0Type) SetRtcxtalsource(value RegisterMisc0FieldRtc_xtal_sourceEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0FieldRtcxtalsourceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldRtcxtalsourceMask)
	}
}

const (
	RegisterMisc0FieldXtal24mpwdShift = 30
	RegisterMisc0FieldXtal24mpwdMask  = 0x40000000
)

// GetXtal24mpwd This field powers down the 24M crystal oscillator if set true
func (r *RegisterMisc0Type) GetXtal24mpwd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldXtal24mpwdMask) != 0
}

// SetXtal24mpwd This field powers down the 24M crystal oscillator if set true
func (r *RegisterMisc0Type) SetXtal24mpwd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0FieldXtal24mpwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldXtal24mpwdMask)
	}
}

// RegisterMisc0setType Miscellaneous Register 0
type RegisterMisc0setType uint32

func (r *RegisterMisc0setType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMisc0setType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMisc0setType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMisc0setType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMisc0setType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMisc0setFieldReftoppwdShift = 0
	RegisterMisc0setFieldReftoppwdMask  = 0x1
)

// GetReftoppwd Control bit to power-down the analog bandgap reference circuitry
func (r *RegisterMisc0setType) GetReftoppwd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldReftoppwdMask) != 0
}

// SetReftoppwd Control bit to power-down the analog bandgap reference circuitry
func (r *RegisterMisc0setType) SetReftoppwd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0setFieldReftoppwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldReftoppwdMask)
	}
}

type RegisterMisc0setFieldReftop_selfbiasoffEnumType bool

const (
	// RegisterMisc0setFieldReftopselfbiasoffEnumReftop_selfbiasoff_0 Uses coarse bias currents for startup
	RegisterMisc0setFieldReftopselfbiasoffEnumReftop_selfbiasoff_0 RegisterMisc0setFieldReftop_selfbiasoffEnumType = false

	// RegisterMisc0setFieldReftopselfbiasoffEnumReftop_selfbiasoff_1 Uses bandgap-based bias currents for best performance.
	RegisterMisc0setFieldReftopselfbiasoffEnumReftop_selfbiasoff_1 RegisterMisc0setFieldReftop_selfbiasoffEnumType = true

	RegisterMisc0setFieldReftopselfbiasoffShift = 3
	RegisterMisc0setFieldReftopselfbiasoffMask  = 0x8
)

// GetReftopselfbiasoff Control bit to disable the self-bias circuit in the analog bandgap
func (r *RegisterMisc0setType) GetReftopselfbiasoff() RegisterMisc0setFieldReftop_selfbiasoffEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldReftopselfbiasoffMask) != 0
}

// SetReftopselfbiasoff Control bit to disable the self-bias circuit in the analog bandgap
func (r *RegisterMisc0setType) SetReftopselfbiasoff(value RegisterMisc0setFieldReftop_selfbiasoffEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0setFieldReftopselfbiasoffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldReftopselfbiasoffMask)
	}
}

type RegisterMisc0setFieldReftop_vbgadjEnumType uint8

const (
	// RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_0 Nominal VBG
	RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_0 RegisterMisc0setFieldReftop_vbgadjEnumType = 0x0

	// RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_1 VBG+0.78%
	RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_1 RegisterMisc0setFieldReftop_vbgadjEnumType = 0x1

	// RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_2 VBG+1.56%
	RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_2 RegisterMisc0setFieldReftop_vbgadjEnumType = 0x2

	// RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_3 VBG+2.34%
	RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_3 RegisterMisc0setFieldReftop_vbgadjEnumType = 0x3

	// RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_4 VBG-0.78%
	RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_4 RegisterMisc0setFieldReftop_vbgadjEnumType = 0x4

	// RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_5 VBG-1.56%
	RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_5 RegisterMisc0setFieldReftop_vbgadjEnumType = 0x5

	// RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_6 VBG-2.34%
	RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_6 RegisterMisc0setFieldReftop_vbgadjEnumType = 0x6

	// RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_7 VBG-3.12%
	RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_7 RegisterMisc0setFieldReftop_vbgadjEnumType = 0x7

	RegisterMisc0setFieldReftopvbgadjShift = 4
	RegisterMisc0setFieldReftopvbgadjMask  = 0x70
)

// GetReftopvbgadj Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc0setType) GetReftopvbgadj() RegisterMisc0setFieldReftop_vbgadjEnumType {
	return RegisterMisc0setFieldReftop_vbgadjEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldReftopvbgadjMask) >> RegisterMisc0setFieldReftopvbgadjShift)
}

// SetReftopvbgadj Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc0setType) SetReftopvbgadj(value RegisterMisc0setFieldReftop_vbgadjEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldReftopvbgadjMask)|(uint32(value)<<RegisterMisc0setFieldReftopvbgadjShift))
}

const (
	RegisterMisc0setFieldReftopvbgupShift = 7
	RegisterMisc0setFieldReftopvbgupMask  = 0x80
)

// GetReftopvbgup Status bit that signals the analog bandgap voltage is up and stable
func (r *RegisterMisc0setType) GetReftopvbgup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldReftopvbgupMask) != 0
}

// SetReftopvbgup Status bit that signals the analog bandgap voltage is up and stable
func (r *RegisterMisc0setType) SetReftopvbgup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0setFieldReftopvbgupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldReftopvbgupMask)
	}
}

type RegisterMisc0setFieldStop_mode_configEnumType uint8

const (
	// RegisterMisc0setFieldStopmodeconfigEnumStop_mode_config_0 All analog except RTC powered down on stop mode assertion.
	RegisterMisc0setFieldStopmodeconfigEnumStop_mode_config_0 RegisterMisc0setFieldStop_mode_configEnumType = 0x0

	// RegisterMisc0setFieldStopmodeconfigEnumStop_mode_config_1 Beside RTC, analog bandgap, 1p1 and 2p5 regulators are also on.
	RegisterMisc0setFieldStopmodeconfigEnumStop_mode_config_1 RegisterMisc0setFieldStop_mode_configEnumType = 0x1

	// RegisterMisc0setFieldStopmodeconfigEnumStop_mode_config_2 Beside RTC, 1p1 and 2p5 regulators are also on, low-power bandgap is selected so that the normal analog bandgap together with the rest analog is powered down.
	RegisterMisc0setFieldStopmodeconfigEnumStop_mode_config_2 RegisterMisc0setFieldStop_mode_configEnumType = 0x2

	// RegisterMisc0setFieldStopmodeconfigEnumStop_mode_config_3 Beside RTC, low-power bandgap is selected and the rest analog is powered down.
	RegisterMisc0setFieldStopmodeconfigEnumStop_mode_config_3 RegisterMisc0setFieldStop_mode_configEnumType = 0x3

	RegisterMisc0setFieldStopmodeconfigShift = 10
	RegisterMisc0setFieldStopmodeconfigMask  = 0xc00
)

// GetStopmodeconfig Configure the analog behavior in stop mode.
func (r *RegisterMisc0setType) GetStopmodeconfig() RegisterMisc0setFieldStop_mode_configEnumType {
	return RegisterMisc0setFieldStop_mode_configEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldStopmodeconfigMask) >> RegisterMisc0setFieldStopmodeconfigShift)
}

// SetStopmodeconfig Configure the analog behavior in stop mode.
func (r *RegisterMisc0setType) SetStopmodeconfig(value RegisterMisc0setFieldStop_mode_configEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldStopmodeconfigMask)|(uint32(value)<<RegisterMisc0setFieldStopmodeconfigShift))
}

type RegisterMisc0setFieldDiscon_high_snvsEnumType bool

const (
	// RegisterMisc0setFieldDisconhighsnvsEnumDiscon_high_snvs_0 Turn on the switch
	RegisterMisc0setFieldDisconhighsnvsEnumDiscon_high_snvs_0 RegisterMisc0setFieldDiscon_high_snvsEnumType = false

	// RegisterMisc0setFieldDisconhighsnvsEnumDiscon_high_snvs_1 Turn off the switch
	RegisterMisc0setFieldDisconhighsnvsEnumDiscon_high_snvs_1 RegisterMisc0setFieldDiscon_high_snvsEnumType = true

	RegisterMisc0setFieldDisconhighsnvsShift = 12
	RegisterMisc0setFieldDisconhighsnvsMask  = 0x1000
)

// GetDisconhighsnvs This bit controls a switch from VDD_HIGH_IN to VDD_SNVS_IN.
func (r *RegisterMisc0setType) GetDisconhighsnvs() RegisterMisc0setFieldDiscon_high_snvsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldDisconhighsnvsMask) != 0
}

// SetDisconhighsnvs This bit controls a switch from VDD_HIGH_IN to VDD_SNVS_IN.
func (r *RegisterMisc0setType) SetDisconhighsnvs(value RegisterMisc0setFieldDiscon_high_snvsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0setFieldDisconhighsnvsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldDisconhighsnvsMask)
	}
}

type RegisterMisc0setFieldOsc_iEnumType uint8

const (
	// RegisterMisc0setFieldOsciEnumNominal Nominal
	RegisterMisc0setFieldOsciEnumNominal RegisterMisc0setFieldOsc_iEnumType = 0x0

	// RegisterMisc0setFieldOsciEnumMinus_12_5_percent Decrease current by 12.5%
	RegisterMisc0setFieldOsciEnumMinus_12_5_percent RegisterMisc0setFieldOsc_iEnumType = 0x1

	// RegisterMisc0setFieldOsciEnumMinus_25_percent Decrease current by 25.0%
	RegisterMisc0setFieldOsciEnumMinus_25_percent RegisterMisc0setFieldOsc_iEnumType = 0x2

	// RegisterMisc0setFieldOsciEnumMinus_37_5_percent Decrease current by 37.5%
	RegisterMisc0setFieldOsciEnumMinus_37_5_percent RegisterMisc0setFieldOsc_iEnumType = 0x3

	RegisterMisc0setFieldOsciShift = 13
	RegisterMisc0setFieldOsciMask  = 0x6000
)

// GetOsci This field determines the bias current in the 24MHz oscillator
func (r *RegisterMisc0setType) GetOsci() RegisterMisc0setFieldOsc_iEnumType {
	return RegisterMisc0setFieldOsc_iEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldOsciMask) >> RegisterMisc0setFieldOsciShift)
}

// SetOsci This field determines the bias current in the 24MHz oscillator
func (r *RegisterMisc0setType) SetOsci(value RegisterMisc0setFieldOsc_iEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldOsciMask)|(uint32(value)<<RegisterMisc0setFieldOsciShift))
}

const (
	RegisterMisc0setFieldOscxtalokShift = 15
	RegisterMisc0setFieldOscxtalokMask  = 0x8000
)

// GetOscxtalok Status bit that signals that the output of the 24-MHz crystal oscillator is stable
func (r *RegisterMisc0setType) GetOscxtalok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldOscxtalokMask) != 0
}

const (
	RegisterMisc0setFieldOscxtalokenShift = 16
	RegisterMisc0setFieldOscxtalokenMask  = 0x10000
)

// GetOscxtaloken This bit enables the detector that signals when the 24MHz crystal oscillator is stable
func (r *RegisterMisc0setType) GetOscxtaloken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldOscxtalokenMask) != 0
}

// SetOscxtaloken This bit enables the detector that signals when the 24MHz crystal oscillator is stable
func (r *RegisterMisc0setType) SetOscxtaloken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0setFieldOscxtalokenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldOscxtalokenMask)
	}
}

type RegisterMisc0setFieldClkgate_ctrlEnumType bool

const (
	// RegisterMisc0setFieldClkgatectrlEnumAllow_auto_gate Allow the logic to automatically gate the clock when the XTAL is powered down.
	RegisterMisc0setFieldClkgatectrlEnumAllow_auto_gate RegisterMisc0setFieldClkgate_ctrlEnumType = false

	// RegisterMisc0setFieldClkgatectrlEnumNo_auto_gate Prevent the logic from ever gating off the clock.
	RegisterMisc0setFieldClkgatectrlEnumNo_auto_gate RegisterMisc0setFieldClkgate_ctrlEnumType = true

	RegisterMisc0setFieldClkgatectrlShift = 25
	RegisterMisc0setFieldClkgatectrlMask  = 0x2000000
)

// GetClkgatectrl This bit allows disabling the clock gate (always ungated) for the xtal 24MHz clock that clocks the digital logic in the analog block
func (r *RegisterMisc0setType) GetClkgatectrl() RegisterMisc0setFieldClkgate_ctrlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldClkgatectrlMask) != 0
}

// SetClkgatectrl This bit allows disabling the clock gate (always ungated) for the xtal 24MHz clock that clocks the digital logic in the analog block
func (r *RegisterMisc0setType) SetClkgatectrl(value RegisterMisc0setFieldClkgate_ctrlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0setFieldClkgatectrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldClkgatectrlMask)
	}
}

type RegisterMisc0setFieldClkgate_delayEnumType uint8

const (
	// RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_0 0.5ms
	RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_0 RegisterMisc0setFieldClkgate_delayEnumType = 0x0

	// RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_1 1.0ms
	RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_1 RegisterMisc0setFieldClkgate_delayEnumType = 0x1

	// RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_2 2.0ms
	RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_2 RegisterMisc0setFieldClkgate_delayEnumType = 0x2

	// RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_3 3.0ms
	RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_3 RegisterMisc0setFieldClkgate_delayEnumType = 0x3

	// RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_4 4.0ms
	RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_4 RegisterMisc0setFieldClkgate_delayEnumType = 0x4

	// RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_5 5.0ms
	RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_5 RegisterMisc0setFieldClkgate_delayEnumType = 0x5

	// RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_6 6.0ms
	RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_6 RegisterMisc0setFieldClkgate_delayEnumType = 0x6

	// RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_7 7.0ms
	RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_7 RegisterMisc0setFieldClkgate_delayEnumType = 0x7

	RegisterMisc0setFieldClkgatedelayShift = 26
	RegisterMisc0setFieldClkgatedelayMask  = 0x1c000000
)

// GetClkgatedelay This field specifies the delay between powering up the XTAL 24MHz clock and releasing the clock to the digital logic inside the analog block
func (r *RegisterMisc0setType) GetClkgatedelay() RegisterMisc0setFieldClkgate_delayEnumType {
	return RegisterMisc0setFieldClkgate_delayEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldClkgatedelayMask) >> RegisterMisc0setFieldClkgatedelayShift)
}

// SetClkgatedelay This field specifies the delay between powering up the XTAL 24MHz clock and releasing the clock to the digital logic inside the analog block
func (r *RegisterMisc0setType) SetClkgatedelay(value RegisterMisc0setFieldClkgate_delayEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldClkgatedelayMask)|(uint32(value)<<RegisterMisc0setFieldClkgatedelayShift))
}

type RegisterMisc0setFieldRtc_xtal_sourceEnumType bool

const (
	// RegisterMisc0setFieldRtcxtalsourceEnumRtc_xtal_source_0 Internal ring oscillator
	RegisterMisc0setFieldRtcxtalsourceEnumRtc_xtal_source_0 RegisterMisc0setFieldRtc_xtal_sourceEnumType = false

	// RegisterMisc0setFieldRtcxtalsourceEnumRtc_xtal_source_1 RTC_XTAL
	RegisterMisc0setFieldRtcxtalsourceEnumRtc_xtal_source_1 RegisterMisc0setFieldRtc_xtal_sourceEnumType = true

	RegisterMisc0setFieldRtcxtalsourceShift = 29
	RegisterMisc0setFieldRtcxtalsourceMask  = 0x20000000
)

// GetRtcxtalsource This field indicates which chip source is being used for the rtc clock
func (r *RegisterMisc0setType) GetRtcxtalsource() RegisterMisc0setFieldRtc_xtal_sourceEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldRtcxtalsourceMask) != 0
}

// SetRtcxtalsource This field indicates which chip source is being used for the rtc clock
func (r *RegisterMisc0setType) SetRtcxtalsource(value RegisterMisc0setFieldRtc_xtal_sourceEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0setFieldRtcxtalsourceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldRtcxtalsourceMask)
	}
}

const (
	RegisterMisc0setFieldXtal24mpwdShift = 30
	RegisterMisc0setFieldXtal24mpwdMask  = 0x40000000
)

// GetXtal24mpwd This field powers down the 24M crystal oscillator if set true
func (r *RegisterMisc0setType) GetXtal24mpwd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldXtal24mpwdMask) != 0
}

// SetXtal24mpwd This field powers down the 24M crystal oscillator if set true
func (r *RegisterMisc0setType) SetXtal24mpwd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0setFieldXtal24mpwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldXtal24mpwdMask)
	}
}

// RegisterMisc0clrType Miscellaneous Register 0
type RegisterMisc0clrType uint32

func (r *RegisterMisc0clrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMisc0clrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMisc0clrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMisc0clrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMisc0clrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMisc0clrFieldReftoppwdShift = 0
	RegisterMisc0clrFieldReftoppwdMask  = 0x1
)

// GetReftoppwd Control bit to power-down the analog bandgap reference circuitry
func (r *RegisterMisc0clrType) GetReftoppwd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldReftoppwdMask) != 0
}

// SetReftoppwd Control bit to power-down the analog bandgap reference circuitry
func (r *RegisterMisc0clrType) SetReftoppwd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0clrFieldReftoppwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldReftoppwdMask)
	}
}

type RegisterMisc0clrFieldReftop_selfbiasoffEnumType bool

const (
	// RegisterMisc0clrFieldReftopselfbiasoffEnumReftop_selfbiasoff_0 Uses coarse bias currents for startup
	RegisterMisc0clrFieldReftopselfbiasoffEnumReftop_selfbiasoff_0 RegisterMisc0clrFieldReftop_selfbiasoffEnumType = false

	// RegisterMisc0clrFieldReftopselfbiasoffEnumReftop_selfbiasoff_1 Uses bandgap-based bias currents for best performance.
	RegisterMisc0clrFieldReftopselfbiasoffEnumReftop_selfbiasoff_1 RegisterMisc0clrFieldReftop_selfbiasoffEnumType = true

	RegisterMisc0clrFieldReftopselfbiasoffShift = 3
	RegisterMisc0clrFieldReftopselfbiasoffMask  = 0x8
)

// GetReftopselfbiasoff Control bit to disable the self-bias circuit in the analog bandgap
func (r *RegisterMisc0clrType) GetReftopselfbiasoff() RegisterMisc0clrFieldReftop_selfbiasoffEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldReftopselfbiasoffMask) != 0
}

// SetReftopselfbiasoff Control bit to disable the self-bias circuit in the analog bandgap
func (r *RegisterMisc0clrType) SetReftopselfbiasoff(value RegisterMisc0clrFieldReftop_selfbiasoffEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0clrFieldReftopselfbiasoffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldReftopselfbiasoffMask)
	}
}

type RegisterMisc0clrFieldReftop_vbgadjEnumType uint8

const (
	// RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_0 Nominal VBG
	RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_0 RegisterMisc0clrFieldReftop_vbgadjEnumType = 0x0

	// RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_1 VBG+0.78%
	RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_1 RegisterMisc0clrFieldReftop_vbgadjEnumType = 0x1

	// RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_2 VBG+1.56%
	RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_2 RegisterMisc0clrFieldReftop_vbgadjEnumType = 0x2

	// RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_3 VBG+2.34%
	RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_3 RegisterMisc0clrFieldReftop_vbgadjEnumType = 0x3

	// RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_4 VBG-0.78%
	RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_4 RegisterMisc0clrFieldReftop_vbgadjEnumType = 0x4

	// RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_5 VBG-1.56%
	RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_5 RegisterMisc0clrFieldReftop_vbgadjEnumType = 0x5

	// RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_6 VBG-2.34%
	RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_6 RegisterMisc0clrFieldReftop_vbgadjEnumType = 0x6

	// RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_7 VBG-3.12%
	RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_7 RegisterMisc0clrFieldReftop_vbgadjEnumType = 0x7

	RegisterMisc0clrFieldReftopvbgadjShift = 4
	RegisterMisc0clrFieldReftopvbgadjMask  = 0x70
)

// GetReftopvbgadj Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc0clrType) GetReftopvbgadj() RegisterMisc0clrFieldReftop_vbgadjEnumType {
	return RegisterMisc0clrFieldReftop_vbgadjEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldReftopvbgadjMask) >> RegisterMisc0clrFieldReftopvbgadjShift)
}

// SetReftopvbgadj Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc0clrType) SetReftopvbgadj(value RegisterMisc0clrFieldReftop_vbgadjEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldReftopvbgadjMask)|(uint32(value)<<RegisterMisc0clrFieldReftopvbgadjShift))
}

const (
	RegisterMisc0clrFieldReftopvbgupShift = 7
	RegisterMisc0clrFieldReftopvbgupMask  = 0x80
)

// GetReftopvbgup Status bit that signals the analog bandgap voltage is up and stable
func (r *RegisterMisc0clrType) GetReftopvbgup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldReftopvbgupMask) != 0
}

// SetReftopvbgup Status bit that signals the analog bandgap voltage is up and stable
func (r *RegisterMisc0clrType) SetReftopvbgup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0clrFieldReftopvbgupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldReftopvbgupMask)
	}
}

type RegisterMisc0clrFieldStop_mode_configEnumType uint8

const (
	// RegisterMisc0clrFieldStopmodeconfigEnumStop_mode_config_0 All analog except RTC powered down on stop mode assertion.
	RegisterMisc0clrFieldStopmodeconfigEnumStop_mode_config_0 RegisterMisc0clrFieldStop_mode_configEnumType = 0x0

	// RegisterMisc0clrFieldStopmodeconfigEnumStop_mode_config_1 Beside RTC, analog bandgap, 1p1 and 2p5 regulators are also on.
	RegisterMisc0clrFieldStopmodeconfigEnumStop_mode_config_1 RegisterMisc0clrFieldStop_mode_configEnumType = 0x1

	// RegisterMisc0clrFieldStopmodeconfigEnumStop_mode_config_2 Beside RTC, 1p1 and 2p5 regulators are also on, low-power bandgap is selected so that the normal analog bandgap together with the rest analog is powered down.
	RegisterMisc0clrFieldStopmodeconfigEnumStop_mode_config_2 RegisterMisc0clrFieldStop_mode_configEnumType = 0x2

	// RegisterMisc0clrFieldStopmodeconfigEnumStop_mode_config_3 Beside RTC, low-power bandgap is selected and the rest analog is powered down.
	RegisterMisc0clrFieldStopmodeconfigEnumStop_mode_config_3 RegisterMisc0clrFieldStop_mode_configEnumType = 0x3

	RegisterMisc0clrFieldStopmodeconfigShift = 10
	RegisterMisc0clrFieldStopmodeconfigMask  = 0xc00
)

// GetStopmodeconfig Configure the analog behavior in stop mode.
func (r *RegisterMisc0clrType) GetStopmodeconfig() RegisterMisc0clrFieldStop_mode_configEnumType {
	return RegisterMisc0clrFieldStop_mode_configEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldStopmodeconfigMask) >> RegisterMisc0clrFieldStopmodeconfigShift)
}

// SetStopmodeconfig Configure the analog behavior in stop mode.
func (r *RegisterMisc0clrType) SetStopmodeconfig(value RegisterMisc0clrFieldStop_mode_configEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldStopmodeconfigMask)|(uint32(value)<<RegisterMisc0clrFieldStopmodeconfigShift))
}

type RegisterMisc0clrFieldDiscon_high_snvsEnumType bool

const (
	// RegisterMisc0clrFieldDisconhighsnvsEnumDiscon_high_snvs_0 Turn on the switch
	RegisterMisc0clrFieldDisconhighsnvsEnumDiscon_high_snvs_0 RegisterMisc0clrFieldDiscon_high_snvsEnumType = false

	// RegisterMisc0clrFieldDisconhighsnvsEnumDiscon_high_snvs_1 Turn off the switch
	RegisterMisc0clrFieldDisconhighsnvsEnumDiscon_high_snvs_1 RegisterMisc0clrFieldDiscon_high_snvsEnumType = true

	RegisterMisc0clrFieldDisconhighsnvsShift = 12
	RegisterMisc0clrFieldDisconhighsnvsMask  = 0x1000
)

// GetDisconhighsnvs This bit controls a switch from VDD_HIGH_IN to VDD_SNVS_IN.
func (r *RegisterMisc0clrType) GetDisconhighsnvs() RegisterMisc0clrFieldDiscon_high_snvsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldDisconhighsnvsMask) != 0
}

// SetDisconhighsnvs This bit controls a switch from VDD_HIGH_IN to VDD_SNVS_IN.
func (r *RegisterMisc0clrType) SetDisconhighsnvs(value RegisterMisc0clrFieldDiscon_high_snvsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0clrFieldDisconhighsnvsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldDisconhighsnvsMask)
	}
}

type RegisterMisc0clrFieldOsc_iEnumType uint8

const (
	// RegisterMisc0clrFieldOsciEnumNominal Nominal
	RegisterMisc0clrFieldOsciEnumNominal RegisterMisc0clrFieldOsc_iEnumType = 0x0

	// RegisterMisc0clrFieldOsciEnumMinus_12_5_percent Decrease current by 12.5%
	RegisterMisc0clrFieldOsciEnumMinus_12_5_percent RegisterMisc0clrFieldOsc_iEnumType = 0x1

	// RegisterMisc0clrFieldOsciEnumMinus_25_percent Decrease current by 25.0%
	RegisterMisc0clrFieldOsciEnumMinus_25_percent RegisterMisc0clrFieldOsc_iEnumType = 0x2

	// RegisterMisc0clrFieldOsciEnumMinus_37_5_percent Decrease current by 37.5%
	RegisterMisc0clrFieldOsciEnumMinus_37_5_percent RegisterMisc0clrFieldOsc_iEnumType = 0x3

	RegisterMisc0clrFieldOsciShift = 13
	RegisterMisc0clrFieldOsciMask  = 0x6000
)

// GetOsci This field determines the bias current in the 24MHz oscillator
func (r *RegisterMisc0clrType) GetOsci() RegisterMisc0clrFieldOsc_iEnumType {
	return RegisterMisc0clrFieldOsc_iEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldOsciMask) >> RegisterMisc0clrFieldOsciShift)
}

// SetOsci This field determines the bias current in the 24MHz oscillator
func (r *RegisterMisc0clrType) SetOsci(value RegisterMisc0clrFieldOsc_iEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldOsciMask)|(uint32(value)<<RegisterMisc0clrFieldOsciShift))
}

const (
	RegisterMisc0clrFieldOscxtalokShift = 15
	RegisterMisc0clrFieldOscxtalokMask  = 0x8000
)

// GetOscxtalok Status bit that signals that the output of the 24-MHz crystal oscillator is stable
func (r *RegisterMisc0clrType) GetOscxtalok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldOscxtalokMask) != 0
}

const (
	RegisterMisc0clrFieldOscxtalokenShift = 16
	RegisterMisc0clrFieldOscxtalokenMask  = 0x10000
)

// GetOscxtaloken This bit enables the detector that signals when the 24MHz crystal oscillator is stable
func (r *RegisterMisc0clrType) GetOscxtaloken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldOscxtalokenMask) != 0
}

// SetOscxtaloken This bit enables the detector that signals when the 24MHz crystal oscillator is stable
func (r *RegisterMisc0clrType) SetOscxtaloken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0clrFieldOscxtalokenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldOscxtalokenMask)
	}
}

type RegisterMisc0clrFieldClkgate_ctrlEnumType bool

const (
	// RegisterMisc0clrFieldClkgatectrlEnumAllow_auto_gate Allow the logic to automatically gate the clock when the XTAL is powered down.
	RegisterMisc0clrFieldClkgatectrlEnumAllow_auto_gate RegisterMisc0clrFieldClkgate_ctrlEnumType = false

	// RegisterMisc0clrFieldClkgatectrlEnumNo_auto_gate Prevent the logic from ever gating off the clock.
	RegisterMisc0clrFieldClkgatectrlEnumNo_auto_gate RegisterMisc0clrFieldClkgate_ctrlEnumType = true

	RegisterMisc0clrFieldClkgatectrlShift = 25
	RegisterMisc0clrFieldClkgatectrlMask  = 0x2000000
)

// GetClkgatectrl This bit allows disabling the clock gate (always ungated) for the xtal 24MHz clock that clocks the digital logic in the analog block
func (r *RegisterMisc0clrType) GetClkgatectrl() RegisterMisc0clrFieldClkgate_ctrlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldClkgatectrlMask) != 0
}

// SetClkgatectrl This bit allows disabling the clock gate (always ungated) for the xtal 24MHz clock that clocks the digital logic in the analog block
func (r *RegisterMisc0clrType) SetClkgatectrl(value RegisterMisc0clrFieldClkgate_ctrlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0clrFieldClkgatectrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldClkgatectrlMask)
	}
}

type RegisterMisc0clrFieldClkgate_delayEnumType uint8

const (
	// RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_0 0.5ms
	RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_0 RegisterMisc0clrFieldClkgate_delayEnumType = 0x0

	// RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_1 1.0ms
	RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_1 RegisterMisc0clrFieldClkgate_delayEnumType = 0x1

	// RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_2 2.0ms
	RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_2 RegisterMisc0clrFieldClkgate_delayEnumType = 0x2

	// RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_3 3.0ms
	RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_3 RegisterMisc0clrFieldClkgate_delayEnumType = 0x3

	// RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_4 4.0ms
	RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_4 RegisterMisc0clrFieldClkgate_delayEnumType = 0x4

	// RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_5 5.0ms
	RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_5 RegisterMisc0clrFieldClkgate_delayEnumType = 0x5

	// RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_6 6.0ms
	RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_6 RegisterMisc0clrFieldClkgate_delayEnumType = 0x6

	// RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_7 7.0ms
	RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_7 RegisterMisc0clrFieldClkgate_delayEnumType = 0x7

	RegisterMisc0clrFieldClkgatedelayShift = 26
	RegisterMisc0clrFieldClkgatedelayMask  = 0x1c000000
)

// GetClkgatedelay This field specifies the delay between powering up the XTAL 24MHz clock and releasing the clock to the digital logic inside the analog block
func (r *RegisterMisc0clrType) GetClkgatedelay() RegisterMisc0clrFieldClkgate_delayEnumType {
	return RegisterMisc0clrFieldClkgate_delayEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldClkgatedelayMask) >> RegisterMisc0clrFieldClkgatedelayShift)
}

// SetClkgatedelay This field specifies the delay between powering up the XTAL 24MHz clock and releasing the clock to the digital logic inside the analog block
func (r *RegisterMisc0clrType) SetClkgatedelay(value RegisterMisc0clrFieldClkgate_delayEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldClkgatedelayMask)|(uint32(value)<<RegisterMisc0clrFieldClkgatedelayShift))
}

type RegisterMisc0clrFieldRtc_xtal_sourceEnumType bool

const (
	// RegisterMisc0clrFieldRtcxtalsourceEnumRtc_xtal_source_0 Internal ring oscillator
	RegisterMisc0clrFieldRtcxtalsourceEnumRtc_xtal_source_0 RegisterMisc0clrFieldRtc_xtal_sourceEnumType = false

	// RegisterMisc0clrFieldRtcxtalsourceEnumRtc_xtal_source_1 RTC_XTAL
	RegisterMisc0clrFieldRtcxtalsourceEnumRtc_xtal_source_1 RegisterMisc0clrFieldRtc_xtal_sourceEnumType = true

	RegisterMisc0clrFieldRtcxtalsourceShift = 29
	RegisterMisc0clrFieldRtcxtalsourceMask  = 0x20000000
)

// GetRtcxtalsource This field indicates which chip source is being used for the rtc clock
func (r *RegisterMisc0clrType) GetRtcxtalsource() RegisterMisc0clrFieldRtc_xtal_sourceEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldRtcxtalsourceMask) != 0
}

// SetRtcxtalsource This field indicates which chip source is being used for the rtc clock
func (r *RegisterMisc0clrType) SetRtcxtalsource(value RegisterMisc0clrFieldRtc_xtal_sourceEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0clrFieldRtcxtalsourceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldRtcxtalsourceMask)
	}
}

const (
	RegisterMisc0clrFieldXtal24mpwdShift = 30
	RegisterMisc0clrFieldXtal24mpwdMask  = 0x40000000
)

// GetXtal24mpwd This field powers down the 24M crystal oscillator if set true
func (r *RegisterMisc0clrType) GetXtal24mpwd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldXtal24mpwdMask) != 0
}

// SetXtal24mpwd This field powers down the 24M crystal oscillator if set true
func (r *RegisterMisc0clrType) SetXtal24mpwd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0clrFieldXtal24mpwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldXtal24mpwdMask)
	}
}

// RegisterMisc0togType Miscellaneous Register 0
type RegisterMisc0togType uint32

func (r *RegisterMisc0togType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMisc0togType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMisc0togType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMisc0togType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMisc0togType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMisc0togFieldReftoppwdShift = 0
	RegisterMisc0togFieldReftoppwdMask  = 0x1
)

// GetReftoppwd Control bit to power-down the analog bandgap reference circuitry
func (r *RegisterMisc0togType) GetReftoppwd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldReftoppwdMask) != 0
}

// SetReftoppwd Control bit to power-down the analog bandgap reference circuitry
func (r *RegisterMisc0togType) SetReftoppwd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0togFieldReftoppwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldReftoppwdMask)
	}
}

type RegisterMisc0togFieldReftop_selfbiasoffEnumType bool

const (
	// RegisterMisc0togFieldReftopselfbiasoffEnumReftop_selfbiasoff_0 Uses coarse bias currents for startup
	RegisterMisc0togFieldReftopselfbiasoffEnumReftop_selfbiasoff_0 RegisterMisc0togFieldReftop_selfbiasoffEnumType = false

	// RegisterMisc0togFieldReftopselfbiasoffEnumReftop_selfbiasoff_1 Uses bandgap-based bias currents for best performance.
	RegisterMisc0togFieldReftopselfbiasoffEnumReftop_selfbiasoff_1 RegisterMisc0togFieldReftop_selfbiasoffEnumType = true

	RegisterMisc0togFieldReftopselfbiasoffShift = 3
	RegisterMisc0togFieldReftopselfbiasoffMask  = 0x8
)

// GetReftopselfbiasoff Control bit to disable the self-bias circuit in the analog bandgap
func (r *RegisterMisc0togType) GetReftopselfbiasoff() RegisterMisc0togFieldReftop_selfbiasoffEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldReftopselfbiasoffMask) != 0
}

// SetReftopselfbiasoff Control bit to disable the self-bias circuit in the analog bandgap
func (r *RegisterMisc0togType) SetReftopselfbiasoff(value RegisterMisc0togFieldReftop_selfbiasoffEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0togFieldReftopselfbiasoffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldReftopselfbiasoffMask)
	}
}

type RegisterMisc0togFieldReftop_vbgadjEnumType uint8

const (
	// RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_0 Nominal VBG
	RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_0 RegisterMisc0togFieldReftop_vbgadjEnumType = 0x0

	// RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_1 VBG+0.78%
	RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_1 RegisterMisc0togFieldReftop_vbgadjEnumType = 0x1

	// RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_2 VBG+1.56%
	RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_2 RegisterMisc0togFieldReftop_vbgadjEnumType = 0x2

	// RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_3 VBG+2.34%
	RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_3 RegisterMisc0togFieldReftop_vbgadjEnumType = 0x3

	// RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_4 VBG-0.78%
	RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_4 RegisterMisc0togFieldReftop_vbgadjEnumType = 0x4

	// RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_5 VBG-1.56%
	RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_5 RegisterMisc0togFieldReftop_vbgadjEnumType = 0x5

	// RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_6 VBG-2.34%
	RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_6 RegisterMisc0togFieldReftop_vbgadjEnumType = 0x6

	// RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_7 VBG-3.12%
	RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_7 RegisterMisc0togFieldReftop_vbgadjEnumType = 0x7

	RegisterMisc0togFieldReftopvbgadjShift = 4
	RegisterMisc0togFieldReftopvbgadjMask  = 0x70
)

// GetReftopvbgadj Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc0togType) GetReftopvbgadj() RegisterMisc0togFieldReftop_vbgadjEnumType {
	return RegisterMisc0togFieldReftop_vbgadjEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldReftopvbgadjMask) >> RegisterMisc0togFieldReftopvbgadjShift)
}

// SetReftopvbgadj Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc0togType) SetReftopvbgadj(value RegisterMisc0togFieldReftop_vbgadjEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldReftopvbgadjMask)|(uint32(value)<<RegisterMisc0togFieldReftopvbgadjShift))
}

const (
	RegisterMisc0togFieldReftopvbgupShift = 7
	RegisterMisc0togFieldReftopvbgupMask  = 0x80
)

// GetReftopvbgup Status bit that signals the analog bandgap voltage is up and stable
func (r *RegisterMisc0togType) GetReftopvbgup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldReftopvbgupMask) != 0
}

// SetReftopvbgup Status bit that signals the analog bandgap voltage is up and stable
func (r *RegisterMisc0togType) SetReftopvbgup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0togFieldReftopvbgupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldReftopvbgupMask)
	}
}

type RegisterMisc0togFieldStop_mode_configEnumType uint8

const (
	// RegisterMisc0togFieldStopmodeconfigEnumStop_mode_config_0 All analog except RTC powered down on stop mode assertion.
	RegisterMisc0togFieldStopmodeconfigEnumStop_mode_config_0 RegisterMisc0togFieldStop_mode_configEnumType = 0x0

	// RegisterMisc0togFieldStopmodeconfigEnumStop_mode_config_1 Beside RTC, analog bandgap, 1p1 and 2p5 regulators are also on.
	RegisterMisc0togFieldStopmodeconfigEnumStop_mode_config_1 RegisterMisc0togFieldStop_mode_configEnumType = 0x1

	// RegisterMisc0togFieldStopmodeconfigEnumStop_mode_config_2 Beside RTC, 1p1 and 2p5 regulators are also on, low-power bandgap is selected so that the normal analog bandgap together with the rest analog is powered down.
	RegisterMisc0togFieldStopmodeconfigEnumStop_mode_config_2 RegisterMisc0togFieldStop_mode_configEnumType = 0x2

	// RegisterMisc0togFieldStopmodeconfigEnumStop_mode_config_3 Beside RTC, low-power bandgap is selected and the rest analog is powered down.
	RegisterMisc0togFieldStopmodeconfigEnumStop_mode_config_3 RegisterMisc0togFieldStop_mode_configEnumType = 0x3

	RegisterMisc0togFieldStopmodeconfigShift = 10
	RegisterMisc0togFieldStopmodeconfigMask  = 0xc00
)

// GetStopmodeconfig Configure the analog behavior in stop mode.
func (r *RegisterMisc0togType) GetStopmodeconfig() RegisterMisc0togFieldStop_mode_configEnumType {
	return RegisterMisc0togFieldStop_mode_configEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldStopmodeconfigMask) >> RegisterMisc0togFieldStopmodeconfigShift)
}

// SetStopmodeconfig Configure the analog behavior in stop mode.
func (r *RegisterMisc0togType) SetStopmodeconfig(value RegisterMisc0togFieldStop_mode_configEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldStopmodeconfigMask)|(uint32(value)<<RegisterMisc0togFieldStopmodeconfigShift))
}

type RegisterMisc0togFieldDiscon_high_snvsEnumType bool

const (
	// RegisterMisc0togFieldDisconhighsnvsEnumDiscon_high_snvs_0 Turn on the switch
	RegisterMisc0togFieldDisconhighsnvsEnumDiscon_high_snvs_0 RegisterMisc0togFieldDiscon_high_snvsEnumType = false

	// RegisterMisc0togFieldDisconhighsnvsEnumDiscon_high_snvs_1 Turn off the switch
	RegisterMisc0togFieldDisconhighsnvsEnumDiscon_high_snvs_1 RegisterMisc0togFieldDiscon_high_snvsEnumType = true

	RegisterMisc0togFieldDisconhighsnvsShift = 12
	RegisterMisc0togFieldDisconhighsnvsMask  = 0x1000
)

// GetDisconhighsnvs This bit controls a switch from VDD_HIGH_IN to VDD_SNVS_IN.
func (r *RegisterMisc0togType) GetDisconhighsnvs() RegisterMisc0togFieldDiscon_high_snvsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldDisconhighsnvsMask) != 0
}

// SetDisconhighsnvs This bit controls a switch from VDD_HIGH_IN to VDD_SNVS_IN.
func (r *RegisterMisc0togType) SetDisconhighsnvs(value RegisterMisc0togFieldDiscon_high_snvsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0togFieldDisconhighsnvsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldDisconhighsnvsMask)
	}
}

type RegisterMisc0togFieldOsc_iEnumType uint8

const (
	// RegisterMisc0togFieldOsciEnumNominal Nominal
	RegisterMisc0togFieldOsciEnumNominal RegisterMisc0togFieldOsc_iEnumType = 0x0

	// RegisterMisc0togFieldOsciEnumMinus_12_5_percent Decrease current by 12.5%
	RegisterMisc0togFieldOsciEnumMinus_12_5_percent RegisterMisc0togFieldOsc_iEnumType = 0x1

	// RegisterMisc0togFieldOsciEnumMinus_25_percent Decrease current by 25.0%
	RegisterMisc0togFieldOsciEnumMinus_25_percent RegisterMisc0togFieldOsc_iEnumType = 0x2

	// RegisterMisc0togFieldOsciEnumMinus_37_5_percent Decrease current by 37.5%
	RegisterMisc0togFieldOsciEnumMinus_37_5_percent RegisterMisc0togFieldOsc_iEnumType = 0x3

	RegisterMisc0togFieldOsciShift = 13
	RegisterMisc0togFieldOsciMask  = 0x6000
)

// GetOsci This field determines the bias current in the 24MHz oscillator
func (r *RegisterMisc0togType) GetOsci() RegisterMisc0togFieldOsc_iEnumType {
	return RegisterMisc0togFieldOsc_iEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldOsciMask) >> RegisterMisc0togFieldOsciShift)
}

// SetOsci This field determines the bias current in the 24MHz oscillator
func (r *RegisterMisc0togType) SetOsci(value RegisterMisc0togFieldOsc_iEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldOsciMask)|(uint32(value)<<RegisterMisc0togFieldOsciShift))
}

const (
	RegisterMisc0togFieldOscxtalokShift = 15
	RegisterMisc0togFieldOscxtalokMask  = 0x8000
)

// GetOscxtalok Status bit that signals that the output of the 24-MHz crystal oscillator is stable
func (r *RegisterMisc0togType) GetOscxtalok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldOscxtalokMask) != 0
}

const (
	RegisterMisc0togFieldOscxtalokenShift = 16
	RegisterMisc0togFieldOscxtalokenMask  = 0x10000
)

// GetOscxtaloken This bit enables the detector that signals when the 24MHz crystal oscillator is stable
func (r *RegisterMisc0togType) GetOscxtaloken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldOscxtalokenMask) != 0
}

// SetOscxtaloken This bit enables the detector that signals when the 24MHz crystal oscillator is stable
func (r *RegisterMisc0togType) SetOscxtaloken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0togFieldOscxtalokenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldOscxtalokenMask)
	}
}

type RegisterMisc0togFieldClkgate_ctrlEnumType bool

const (
	// RegisterMisc0togFieldClkgatectrlEnumAllow_auto_gate Allow the logic to automatically gate the clock when the XTAL is powered down.
	RegisterMisc0togFieldClkgatectrlEnumAllow_auto_gate RegisterMisc0togFieldClkgate_ctrlEnumType = false

	// RegisterMisc0togFieldClkgatectrlEnumNo_auto_gate Prevent the logic from ever gating off the clock.
	RegisterMisc0togFieldClkgatectrlEnumNo_auto_gate RegisterMisc0togFieldClkgate_ctrlEnumType = true

	RegisterMisc0togFieldClkgatectrlShift = 25
	RegisterMisc0togFieldClkgatectrlMask  = 0x2000000
)

// GetClkgatectrl This bit allows disabling the clock gate (always ungated) for the xtal 24MHz clock that clocks the digital logic in the analog block
func (r *RegisterMisc0togType) GetClkgatectrl() RegisterMisc0togFieldClkgate_ctrlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldClkgatectrlMask) != 0
}

// SetClkgatectrl This bit allows disabling the clock gate (always ungated) for the xtal 24MHz clock that clocks the digital logic in the analog block
func (r *RegisterMisc0togType) SetClkgatectrl(value RegisterMisc0togFieldClkgate_ctrlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0togFieldClkgatectrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldClkgatectrlMask)
	}
}

type RegisterMisc0togFieldClkgate_delayEnumType uint8

const (
	// RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_0 0.5ms
	RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_0 RegisterMisc0togFieldClkgate_delayEnumType = 0x0

	// RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_1 1.0ms
	RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_1 RegisterMisc0togFieldClkgate_delayEnumType = 0x1

	// RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_2 2.0ms
	RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_2 RegisterMisc0togFieldClkgate_delayEnumType = 0x2

	// RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_3 3.0ms
	RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_3 RegisterMisc0togFieldClkgate_delayEnumType = 0x3

	// RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_4 4.0ms
	RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_4 RegisterMisc0togFieldClkgate_delayEnumType = 0x4

	// RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_5 5.0ms
	RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_5 RegisterMisc0togFieldClkgate_delayEnumType = 0x5

	// RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_6 6.0ms
	RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_6 RegisterMisc0togFieldClkgate_delayEnumType = 0x6

	// RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_7 7.0ms
	RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_7 RegisterMisc0togFieldClkgate_delayEnumType = 0x7

	RegisterMisc0togFieldClkgatedelayShift = 26
	RegisterMisc0togFieldClkgatedelayMask  = 0x1c000000
)

// GetClkgatedelay This field specifies the delay between powering up the XTAL 24MHz clock and releasing the clock to the digital logic inside the analog block
func (r *RegisterMisc0togType) GetClkgatedelay() RegisterMisc0togFieldClkgate_delayEnumType {
	return RegisterMisc0togFieldClkgate_delayEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldClkgatedelayMask) >> RegisterMisc0togFieldClkgatedelayShift)
}

// SetClkgatedelay This field specifies the delay between powering up the XTAL 24MHz clock and releasing the clock to the digital logic inside the analog block
func (r *RegisterMisc0togType) SetClkgatedelay(value RegisterMisc0togFieldClkgate_delayEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldClkgatedelayMask)|(uint32(value)<<RegisterMisc0togFieldClkgatedelayShift))
}

type RegisterMisc0togFieldRtc_xtal_sourceEnumType bool

const (
	// RegisterMisc0togFieldRtcxtalsourceEnumRtc_xtal_source_0 Internal ring oscillator
	RegisterMisc0togFieldRtcxtalsourceEnumRtc_xtal_source_0 RegisterMisc0togFieldRtc_xtal_sourceEnumType = false

	// RegisterMisc0togFieldRtcxtalsourceEnumRtc_xtal_source_1 RTC_XTAL
	RegisterMisc0togFieldRtcxtalsourceEnumRtc_xtal_source_1 RegisterMisc0togFieldRtc_xtal_sourceEnumType = true

	RegisterMisc0togFieldRtcxtalsourceShift = 29
	RegisterMisc0togFieldRtcxtalsourceMask  = 0x20000000
)

// GetRtcxtalsource This field indicates which chip source is being used for the rtc clock
func (r *RegisterMisc0togType) GetRtcxtalsource() RegisterMisc0togFieldRtc_xtal_sourceEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldRtcxtalsourceMask) != 0
}

// SetRtcxtalsource This field indicates which chip source is being used for the rtc clock
func (r *RegisterMisc0togType) SetRtcxtalsource(value RegisterMisc0togFieldRtc_xtal_sourceEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0togFieldRtcxtalsourceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldRtcxtalsourceMask)
	}
}

const (
	RegisterMisc0togFieldXtal24mpwdShift = 30
	RegisterMisc0togFieldXtal24mpwdMask  = 0x40000000
)

// GetXtal24mpwd This field powers down the 24M crystal oscillator if set true
func (r *RegisterMisc0togType) GetXtal24mpwd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldXtal24mpwdMask) != 0
}

// SetXtal24mpwd This field powers down the 24M crystal oscillator if set true
func (r *RegisterMisc0togType) SetXtal24mpwd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0togFieldXtal24mpwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldXtal24mpwdMask)
	}
}

// RegisterMisc1Type Miscellaneous Register 1
type RegisterMisc1Type uint32

func (r *RegisterMisc1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMisc1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterMisc1Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3141f)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterMisc1Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3141f)&^mask)
}

func (r *RegisterMisc1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMisc1FieldLvds1_clk_selEnumType uint8

const (
	// RegisterMisc1FieldLvds1clkselEnumArm_pll Arm PLL
	RegisterMisc1FieldLvds1clkselEnumArm_pll RegisterMisc1FieldLvds1_clk_selEnumType = 0x0

	// RegisterMisc1FieldLvds1clkselEnumSys_pll System PLL
	RegisterMisc1FieldLvds1clkselEnumSys_pll RegisterMisc1FieldLvds1_clk_selEnumType = 0x1

	// RegisterMisc1FieldLvds1clkselEnumPfd4 ref_pfd4_clk == pll2_pfd0_clk
	RegisterMisc1FieldLvds1clkselEnumPfd4 RegisterMisc1FieldLvds1_clk_selEnumType = 0x2

	// RegisterMisc1FieldLvds1clkselEnumPfd5 ref_pfd5_clk == pll2_pfd1_clk
	RegisterMisc1FieldLvds1clkselEnumPfd5 RegisterMisc1FieldLvds1_clk_selEnumType = 0x3

	// RegisterMisc1FieldLvds1clkselEnumPfd6 ref_pfd6_clk == pll2_pfd2_clk
	RegisterMisc1FieldLvds1clkselEnumPfd6 RegisterMisc1FieldLvds1_clk_selEnumType = 0x4

	// RegisterMisc1FieldLvds1clkselEnumPfd7 ref_pfd7_clk == pll2_pfd3_clk
	RegisterMisc1FieldLvds1clkselEnumPfd7 RegisterMisc1FieldLvds1_clk_selEnumType = 0x5

	// RegisterMisc1FieldLvds1clkselEnumAudio_pll Audio PLL
	RegisterMisc1FieldLvds1clkselEnumAudio_pll RegisterMisc1FieldLvds1_clk_selEnumType = 0x6

	// RegisterMisc1FieldLvds1clkselEnumVideo_pll Video PLL
	RegisterMisc1FieldLvds1clkselEnumVideo_pll RegisterMisc1FieldLvds1_clk_selEnumType = 0x7

	// RegisterMisc1FieldLvds1clkselEnumEthernet_ref ethernet ref clock (ENET_PLL)
	RegisterMisc1FieldLvds1clkselEnumEthernet_ref RegisterMisc1FieldLvds1_clk_selEnumType = 0x9

	// RegisterMisc1FieldLvds1clkselEnumUsb1_pll USB1 PLL clock
	RegisterMisc1FieldLvds1clkselEnumUsb1_pll RegisterMisc1FieldLvds1_clk_selEnumType = 0xc

	// RegisterMisc1FieldLvds1clkselEnumUsb2_pll USB2 PLL clock
	RegisterMisc1FieldLvds1clkselEnumUsb2_pll RegisterMisc1FieldLvds1_clk_selEnumType = 0xd

	// RegisterMisc1FieldLvds1clkselEnumPfd0 ref_pfd0_clk == pll3_pfd0_clk
	RegisterMisc1FieldLvds1clkselEnumPfd0 RegisterMisc1FieldLvds1_clk_selEnumType = 0xe

	// RegisterMisc1FieldLvds1clkselEnumPfd1 ref_pfd1_clk == pll3_pfd1_clk
	RegisterMisc1FieldLvds1clkselEnumPfd1 RegisterMisc1FieldLvds1_clk_selEnumType = 0xf

	// RegisterMisc1FieldLvds1clkselEnumPfd2 ref_pfd2_clk == pll3_pfd2_clk
	RegisterMisc1FieldLvds1clkselEnumPfd2 RegisterMisc1FieldLvds1_clk_selEnumType = 0x10

	// RegisterMisc1FieldLvds1clkselEnumPfd3 ref_pfd3_clk == pll3_pfd3_clk
	RegisterMisc1FieldLvds1clkselEnumPfd3 RegisterMisc1FieldLvds1_clk_selEnumType = 0x11

	// RegisterMisc1FieldLvds1clkselEnumXtal xtal (24M)
	RegisterMisc1FieldLvds1clkselEnumXtal RegisterMisc1FieldLvds1_clk_selEnumType = 0x12

	RegisterMisc1FieldLvds1clkselShift = 0
	RegisterMisc1FieldLvds1clkselMask  = 0x1f
)

// GetLvds1clksel This field selects the clk to be routed to anaclk1/1b.
func (r *RegisterMisc1Type) GetLvds1clksel() RegisterMisc1FieldLvds1_clk_selEnumType {
	return RegisterMisc1FieldLvds1_clk_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc1FieldLvds1clkselMask) >> RegisterMisc1FieldLvds1clkselShift)
}

// SetLvds1clksel This field selects the clk to be routed to anaclk1/1b.
func (r *RegisterMisc1Type) SetLvds1clksel(value RegisterMisc1FieldLvds1_clk_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x31400)|(uint32(value)<<RegisterMisc1FieldLvds1clkselShift))
}

const (
	RegisterMisc1FieldLvdsclk1obenShift = 10
	RegisterMisc1FieldLvdsclk1obenMask  = 0x400
)

// GetLvdsclk1oben This enables the LVDS output buffer for anaclk1/1b
func (r *RegisterMisc1Type) GetLvdsclk1oben() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1FieldLvdsclk1obenMask) != 0
}

// SetLvdsclk1oben This enables the LVDS output buffer for anaclk1/1b
func (r *RegisterMisc1Type) SetLvdsclk1oben(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3101f)|RegisterMisc1FieldLvdsclk1obenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3101f)&^RegisterMisc1FieldLvdsclk1obenMask)
	}
}

const (
	RegisterMisc1FieldLvdsclk1ibenShift = 12
	RegisterMisc1FieldLvdsclk1ibenMask  = 0x1000
)

// GetLvdsclk1iben This enables the LVDS input buffer for anaclk1/1b
func (r *RegisterMisc1Type) GetLvdsclk1iben() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1FieldLvdsclk1ibenMask) != 0
}

// SetLvdsclk1iben This enables the LVDS input buffer for anaclk1/1b
func (r *RegisterMisc1Type) SetLvdsclk1iben(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3041f)|RegisterMisc1FieldLvdsclk1ibenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3041f)&^RegisterMisc1FieldLvdsclk1ibenMask)
	}
}

const (
	RegisterMisc1FieldPfd480autogateenShift = 16
	RegisterMisc1FieldPfd480autogateenMask  = 0x10000
)

// GetPfd480autogateen This enables a feature that will clkgate (reset) all PFD_480 clocks anytime the USB1_PLL_480 is unlocked or powered off
func (r *RegisterMisc1Type) GetPfd480autogateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1FieldPfd480autogateenMask) != 0
}

// SetPfd480autogateen This enables a feature that will clkgate (reset) all PFD_480 clocks anytime the USB1_PLL_480 is unlocked or powered off
func (r *RegisterMisc1Type) SetPfd480autogateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2141f)|RegisterMisc1FieldPfd480autogateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2141f)&^RegisterMisc1FieldPfd480autogateenMask)
	}
}

const (
	RegisterMisc1FieldPfd528autogateenShift = 17
	RegisterMisc1FieldPfd528autogateenMask  = 0x20000
)

// GetPfd528autogateen This enables a feature that will clkgate (reset) all PFD_528 clocks anytime the PLL_528 is unlocked or powered off
func (r *RegisterMisc1Type) GetPfd528autogateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1FieldPfd528autogateenMask) != 0
}

// SetPfd528autogateen This enables a feature that will clkgate (reset) all PFD_528 clocks anytime the PLL_528 is unlocked or powered off
func (r *RegisterMisc1Type) SetPfd528autogateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1141f)|RegisterMisc1FieldPfd528autogateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1141f)&^RegisterMisc1FieldPfd528autogateenMask)
	}
}

const (
	RegisterMisc1FieldIrqtemppanicShift = 27
	RegisterMisc1FieldIrqtemppanicMask  = 0x8000000
)

// GetIrqtemppanic This status bit is set to one when the temperature sensor panic interrupt asserts for a panic high temperature
func (r *RegisterMisc1Type) GetIrqtemppanic() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1FieldIrqtemppanicMask) != 0
}

// ClearIrqtemppanic This status bit is set to one when the temperature sensor panic interrupt asserts for a panic high temperature
//
// ClearIrqtemppanic clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1Type) ClearIrqtemppanic() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3141f)|RegisterMisc1FieldIrqtemppanicMask)
}

const (
	RegisterMisc1FieldIrqtemplowShift = 28
	RegisterMisc1FieldIrqtemplowMask  = 0x10000000
)

// GetIrqtemplow This status bit is set to one when the temperature sensor low interrupt asserts for low temperature
func (r *RegisterMisc1Type) GetIrqtemplow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1FieldIrqtemplowMask) != 0
}

// ClearIrqtemplow This status bit is set to one when the temperature sensor low interrupt asserts for low temperature
//
// ClearIrqtemplow clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1Type) ClearIrqtemplow() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3141f)|RegisterMisc1FieldIrqtemplowMask)
}

const (
	RegisterMisc1FieldIrqtemphighShift = 29
	RegisterMisc1FieldIrqtemphighMask  = 0x20000000
)

// GetIrqtemphigh This status bit is set to one when the temperature sensor high interrupt asserts for high temperature
func (r *RegisterMisc1Type) GetIrqtemphigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1FieldIrqtemphighMask) != 0
}

// ClearIrqtemphigh This status bit is set to one when the temperature sensor high interrupt asserts for high temperature
//
// ClearIrqtemphigh clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1Type) ClearIrqtemphigh() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3141f)|RegisterMisc1FieldIrqtemphighMask)
}

const (
	RegisterMisc1FieldIrqanaboShift = 30
	RegisterMisc1FieldIrqanaboMask  = 0x40000000
)

// GetIrqanabo This status bit is set to one when when any of the analog regulator brownout interrupts assert
func (r *RegisterMisc1Type) GetIrqanabo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1FieldIrqanaboMask) != 0
}

// ClearIrqanabo This status bit is set to one when when any of the analog regulator brownout interrupts assert
//
// ClearIrqanabo clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1Type) ClearIrqanabo() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3141f)|RegisterMisc1FieldIrqanaboMask)
}

const (
	RegisterMisc1FieldIrqdigboShift = 31
	RegisterMisc1FieldIrqdigboMask  = 0x80000000
)

// GetIrqdigbo This status bit is set to one when when any of the digital regulator brownout interrupts assert
func (r *RegisterMisc1Type) GetIrqdigbo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1FieldIrqdigboMask) != 0
}

// ClearIrqdigbo This status bit is set to one when when any of the digital regulator brownout interrupts assert
//
// ClearIrqdigbo clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1Type) ClearIrqdigbo() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3141f)|RegisterMisc1FieldIrqdigboMask)
}

// RegisterMisc1setType Miscellaneous Register 1
type RegisterMisc1setType uint32

func (r *RegisterMisc1setType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMisc1setType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterMisc1setType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3141f)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterMisc1setType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3141f)&^mask)
}

func (r *RegisterMisc1setType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMisc1setFieldLvds1_clk_selEnumType uint8

const (
	// RegisterMisc1setFieldLvds1clkselEnumArm_pll Arm PLL
	RegisterMisc1setFieldLvds1clkselEnumArm_pll RegisterMisc1setFieldLvds1_clk_selEnumType = 0x0

	// RegisterMisc1setFieldLvds1clkselEnumSys_pll System PLL
	RegisterMisc1setFieldLvds1clkselEnumSys_pll RegisterMisc1setFieldLvds1_clk_selEnumType = 0x1

	// RegisterMisc1setFieldLvds1clkselEnumPfd4 ref_pfd4_clk == pll2_pfd0_clk
	RegisterMisc1setFieldLvds1clkselEnumPfd4 RegisterMisc1setFieldLvds1_clk_selEnumType = 0x2

	// RegisterMisc1setFieldLvds1clkselEnumPfd5 ref_pfd5_clk == pll2_pfd1_clk
	RegisterMisc1setFieldLvds1clkselEnumPfd5 RegisterMisc1setFieldLvds1_clk_selEnumType = 0x3

	// RegisterMisc1setFieldLvds1clkselEnumPfd6 ref_pfd6_clk == pll2_pfd2_clk
	RegisterMisc1setFieldLvds1clkselEnumPfd6 RegisterMisc1setFieldLvds1_clk_selEnumType = 0x4

	// RegisterMisc1setFieldLvds1clkselEnumPfd7 ref_pfd7_clk == pll2_pfd3_clk
	RegisterMisc1setFieldLvds1clkselEnumPfd7 RegisterMisc1setFieldLvds1_clk_selEnumType = 0x5

	// RegisterMisc1setFieldLvds1clkselEnumAudio_pll Audio PLL
	RegisterMisc1setFieldLvds1clkselEnumAudio_pll RegisterMisc1setFieldLvds1_clk_selEnumType = 0x6

	// RegisterMisc1setFieldLvds1clkselEnumVideo_pll Video PLL
	RegisterMisc1setFieldLvds1clkselEnumVideo_pll RegisterMisc1setFieldLvds1_clk_selEnumType = 0x7

	// RegisterMisc1setFieldLvds1clkselEnumEthernet_ref ethernet ref clock (ENET_PLL)
	RegisterMisc1setFieldLvds1clkselEnumEthernet_ref RegisterMisc1setFieldLvds1_clk_selEnumType = 0x9

	// RegisterMisc1setFieldLvds1clkselEnumUsb1_pll USB1 PLL clock
	RegisterMisc1setFieldLvds1clkselEnumUsb1_pll RegisterMisc1setFieldLvds1_clk_selEnumType = 0xc

	// RegisterMisc1setFieldLvds1clkselEnumUsb2_pll USB2 PLL clock
	RegisterMisc1setFieldLvds1clkselEnumUsb2_pll RegisterMisc1setFieldLvds1_clk_selEnumType = 0xd

	// RegisterMisc1setFieldLvds1clkselEnumPfd0 ref_pfd0_clk == pll3_pfd0_clk
	RegisterMisc1setFieldLvds1clkselEnumPfd0 RegisterMisc1setFieldLvds1_clk_selEnumType = 0xe

	// RegisterMisc1setFieldLvds1clkselEnumPfd1 ref_pfd1_clk == pll3_pfd1_clk
	RegisterMisc1setFieldLvds1clkselEnumPfd1 RegisterMisc1setFieldLvds1_clk_selEnumType = 0xf

	// RegisterMisc1setFieldLvds1clkselEnumPfd2 ref_pfd2_clk == pll3_pfd2_clk
	RegisterMisc1setFieldLvds1clkselEnumPfd2 RegisterMisc1setFieldLvds1_clk_selEnumType = 0x10

	// RegisterMisc1setFieldLvds1clkselEnumPfd3 ref_pfd3_clk == pll3_pfd3_clk
	RegisterMisc1setFieldLvds1clkselEnumPfd3 RegisterMisc1setFieldLvds1_clk_selEnumType = 0x11

	// RegisterMisc1setFieldLvds1clkselEnumXtal xtal (24M)
	RegisterMisc1setFieldLvds1clkselEnumXtal RegisterMisc1setFieldLvds1_clk_selEnumType = 0x12

	RegisterMisc1setFieldLvds1clkselShift = 0
	RegisterMisc1setFieldLvds1clkselMask  = 0x1f
)

// GetLvds1clksel This field selects the clk to be routed to anaclk1/1b.
func (r *RegisterMisc1setType) GetLvds1clksel() RegisterMisc1setFieldLvds1_clk_selEnumType {
	return RegisterMisc1setFieldLvds1_clk_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc1setFieldLvds1clkselMask) >> RegisterMisc1setFieldLvds1clkselShift)
}

// SetLvds1clksel This field selects the clk to be routed to anaclk1/1b.
func (r *RegisterMisc1setType) SetLvds1clksel(value RegisterMisc1setFieldLvds1_clk_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x31400)|(uint32(value)<<RegisterMisc1setFieldLvds1clkselShift))
}

const (
	RegisterMisc1setFieldLvdsclk1obenShift = 10
	RegisterMisc1setFieldLvdsclk1obenMask  = 0x400
)

// GetLvdsclk1oben This enables the LVDS output buffer for anaclk1/1b
func (r *RegisterMisc1setType) GetLvdsclk1oben() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1setFieldLvdsclk1obenMask) != 0
}

// SetLvdsclk1oben This enables the LVDS output buffer for anaclk1/1b
func (r *RegisterMisc1setType) SetLvdsclk1oben(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3101f)|RegisterMisc1setFieldLvdsclk1obenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3101f)&^RegisterMisc1setFieldLvdsclk1obenMask)
	}
}

const (
	RegisterMisc1setFieldLvdsclk1ibenShift = 12
	RegisterMisc1setFieldLvdsclk1ibenMask  = 0x1000
)

// GetLvdsclk1iben This enables the LVDS input buffer for anaclk1/1b
func (r *RegisterMisc1setType) GetLvdsclk1iben() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1setFieldLvdsclk1ibenMask) != 0
}

// SetLvdsclk1iben This enables the LVDS input buffer for anaclk1/1b
func (r *RegisterMisc1setType) SetLvdsclk1iben(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3041f)|RegisterMisc1setFieldLvdsclk1ibenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3041f)&^RegisterMisc1setFieldLvdsclk1ibenMask)
	}
}

const (
	RegisterMisc1setFieldPfd480autogateenShift = 16
	RegisterMisc1setFieldPfd480autogateenMask  = 0x10000
)

// GetPfd480autogateen This enables a feature that will clkgate (reset) all PFD_480 clocks anytime the USB1_PLL_480 is unlocked or powered off
func (r *RegisterMisc1setType) GetPfd480autogateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1setFieldPfd480autogateenMask) != 0
}

// SetPfd480autogateen This enables a feature that will clkgate (reset) all PFD_480 clocks anytime the USB1_PLL_480 is unlocked or powered off
func (r *RegisterMisc1setType) SetPfd480autogateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2141f)|RegisterMisc1setFieldPfd480autogateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2141f)&^RegisterMisc1setFieldPfd480autogateenMask)
	}
}

const (
	RegisterMisc1setFieldPfd528autogateenShift = 17
	RegisterMisc1setFieldPfd528autogateenMask  = 0x20000
)

// GetPfd528autogateen This enables a feature that will clkgate (reset) all PFD_528 clocks anytime the PLL_528 is unlocked or powered off
func (r *RegisterMisc1setType) GetPfd528autogateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1setFieldPfd528autogateenMask) != 0
}

// SetPfd528autogateen This enables a feature that will clkgate (reset) all PFD_528 clocks anytime the PLL_528 is unlocked or powered off
func (r *RegisterMisc1setType) SetPfd528autogateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1141f)|RegisterMisc1setFieldPfd528autogateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1141f)&^RegisterMisc1setFieldPfd528autogateenMask)
	}
}

const (
	RegisterMisc1setFieldIrqtemppanicShift = 27
	RegisterMisc1setFieldIrqtemppanicMask  = 0x8000000
)

// GetIrqtemppanic This status bit is set to one when the temperature sensor panic interrupt asserts for a panic high temperature
func (r *RegisterMisc1setType) GetIrqtemppanic() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1setFieldIrqtemppanicMask) != 0
}

// ClearIrqtemppanic This status bit is set to one when the temperature sensor panic interrupt asserts for a panic high temperature
//
// ClearIrqtemppanic clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1setType) ClearIrqtemppanic() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3141f)|RegisterMisc1setFieldIrqtemppanicMask)
}

const (
	RegisterMisc1setFieldIrqtemplowShift = 28
	RegisterMisc1setFieldIrqtemplowMask  = 0x10000000
)

// GetIrqtemplow This status bit is set to one when the temperature sensor low interrupt asserts for low temperature
func (r *RegisterMisc1setType) GetIrqtemplow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1setFieldIrqtemplowMask) != 0
}

// ClearIrqtemplow This status bit is set to one when the temperature sensor low interrupt asserts for low temperature
//
// ClearIrqtemplow clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1setType) ClearIrqtemplow() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3141f)|RegisterMisc1setFieldIrqtemplowMask)
}

const (
	RegisterMisc1setFieldIrqtemphighShift = 29
	RegisterMisc1setFieldIrqtemphighMask  = 0x20000000
)

// GetIrqtemphigh This status bit is set to one when the temperature sensor high interrupt asserts for high temperature
func (r *RegisterMisc1setType) GetIrqtemphigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1setFieldIrqtemphighMask) != 0
}

// ClearIrqtemphigh This status bit is set to one when the temperature sensor high interrupt asserts for high temperature
//
// ClearIrqtemphigh clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1setType) ClearIrqtemphigh() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3141f)|RegisterMisc1setFieldIrqtemphighMask)
}

const (
	RegisterMisc1setFieldIrqanaboShift = 30
	RegisterMisc1setFieldIrqanaboMask  = 0x40000000
)

// GetIrqanabo This status bit is set to one when when any of the analog regulator brownout interrupts assert
func (r *RegisterMisc1setType) GetIrqanabo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1setFieldIrqanaboMask) != 0
}

// ClearIrqanabo This status bit is set to one when when any of the analog regulator brownout interrupts assert
//
// ClearIrqanabo clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1setType) ClearIrqanabo() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3141f)|RegisterMisc1setFieldIrqanaboMask)
}

const (
	RegisterMisc1setFieldIrqdigboShift = 31
	RegisterMisc1setFieldIrqdigboMask  = 0x80000000
)

// GetIrqdigbo This status bit is set to one when when any of the digital regulator brownout interrupts assert
func (r *RegisterMisc1setType) GetIrqdigbo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1setFieldIrqdigboMask) != 0
}

// ClearIrqdigbo This status bit is set to one when when any of the digital regulator brownout interrupts assert
//
// ClearIrqdigbo clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1setType) ClearIrqdigbo() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3141f)|RegisterMisc1setFieldIrqdigboMask)
}

// RegisterMisc1clrType Miscellaneous Register 1
type RegisterMisc1clrType uint32

func (r *RegisterMisc1clrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMisc1clrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterMisc1clrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3141f)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterMisc1clrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3141f)&^mask)
}

func (r *RegisterMisc1clrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMisc1clrFieldLvds1_clk_selEnumType uint8

const (
	// RegisterMisc1clrFieldLvds1clkselEnumArm_pll Arm PLL
	RegisterMisc1clrFieldLvds1clkselEnumArm_pll RegisterMisc1clrFieldLvds1_clk_selEnumType = 0x0

	// RegisterMisc1clrFieldLvds1clkselEnumSys_pll System PLL
	RegisterMisc1clrFieldLvds1clkselEnumSys_pll RegisterMisc1clrFieldLvds1_clk_selEnumType = 0x1

	// RegisterMisc1clrFieldLvds1clkselEnumPfd4 ref_pfd4_clk == pll2_pfd0_clk
	RegisterMisc1clrFieldLvds1clkselEnumPfd4 RegisterMisc1clrFieldLvds1_clk_selEnumType = 0x2

	// RegisterMisc1clrFieldLvds1clkselEnumPfd5 ref_pfd5_clk == pll2_pfd1_clk
	RegisterMisc1clrFieldLvds1clkselEnumPfd5 RegisterMisc1clrFieldLvds1_clk_selEnumType = 0x3

	// RegisterMisc1clrFieldLvds1clkselEnumPfd6 ref_pfd6_clk == pll2_pfd2_clk
	RegisterMisc1clrFieldLvds1clkselEnumPfd6 RegisterMisc1clrFieldLvds1_clk_selEnumType = 0x4

	// RegisterMisc1clrFieldLvds1clkselEnumPfd7 ref_pfd7_clk == pll2_pfd3_clk
	RegisterMisc1clrFieldLvds1clkselEnumPfd7 RegisterMisc1clrFieldLvds1_clk_selEnumType = 0x5

	// RegisterMisc1clrFieldLvds1clkselEnumAudio_pll Audio PLL
	RegisterMisc1clrFieldLvds1clkselEnumAudio_pll RegisterMisc1clrFieldLvds1_clk_selEnumType = 0x6

	// RegisterMisc1clrFieldLvds1clkselEnumVideo_pll Video PLL
	RegisterMisc1clrFieldLvds1clkselEnumVideo_pll RegisterMisc1clrFieldLvds1_clk_selEnumType = 0x7

	// RegisterMisc1clrFieldLvds1clkselEnumEthernet_ref ethernet ref clock (ENET_PLL)
	RegisterMisc1clrFieldLvds1clkselEnumEthernet_ref RegisterMisc1clrFieldLvds1_clk_selEnumType = 0x9

	// RegisterMisc1clrFieldLvds1clkselEnumUsb1_pll USB1 PLL clock
	RegisterMisc1clrFieldLvds1clkselEnumUsb1_pll RegisterMisc1clrFieldLvds1_clk_selEnumType = 0xc

	// RegisterMisc1clrFieldLvds1clkselEnumUsb2_pll USB2 PLL clock
	RegisterMisc1clrFieldLvds1clkselEnumUsb2_pll RegisterMisc1clrFieldLvds1_clk_selEnumType = 0xd

	// RegisterMisc1clrFieldLvds1clkselEnumPfd0 ref_pfd0_clk == pll3_pfd0_clk
	RegisterMisc1clrFieldLvds1clkselEnumPfd0 RegisterMisc1clrFieldLvds1_clk_selEnumType = 0xe

	// RegisterMisc1clrFieldLvds1clkselEnumPfd1 ref_pfd1_clk == pll3_pfd1_clk
	RegisterMisc1clrFieldLvds1clkselEnumPfd1 RegisterMisc1clrFieldLvds1_clk_selEnumType = 0xf

	// RegisterMisc1clrFieldLvds1clkselEnumPfd2 ref_pfd2_clk == pll3_pfd2_clk
	RegisterMisc1clrFieldLvds1clkselEnumPfd2 RegisterMisc1clrFieldLvds1_clk_selEnumType = 0x10

	// RegisterMisc1clrFieldLvds1clkselEnumPfd3 ref_pfd3_clk == pll3_pfd3_clk
	RegisterMisc1clrFieldLvds1clkselEnumPfd3 RegisterMisc1clrFieldLvds1_clk_selEnumType = 0x11

	// RegisterMisc1clrFieldLvds1clkselEnumXtal xtal (24M)
	RegisterMisc1clrFieldLvds1clkselEnumXtal RegisterMisc1clrFieldLvds1_clk_selEnumType = 0x12

	RegisterMisc1clrFieldLvds1clkselShift = 0
	RegisterMisc1clrFieldLvds1clkselMask  = 0x1f
)

// GetLvds1clksel This field selects the clk to be routed to anaclk1/1b.
func (r *RegisterMisc1clrType) GetLvds1clksel() RegisterMisc1clrFieldLvds1_clk_selEnumType {
	return RegisterMisc1clrFieldLvds1_clk_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc1clrFieldLvds1clkselMask) >> RegisterMisc1clrFieldLvds1clkselShift)
}

// SetLvds1clksel This field selects the clk to be routed to anaclk1/1b.
func (r *RegisterMisc1clrType) SetLvds1clksel(value RegisterMisc1clrFieldLvds1_clk_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x31400)|(uint32(value)<<RegisterMisc1clrFieldLvds1clkselShift))
}

const (
	RegisterMisc1clrFieldLvdsclk1obenShift = 10
	RegisterMisc1clrFieldLvdsclk1obenMask  = 0x400
)

// GetLvdsclk1oben This enables the LVDS output buffer for anaclk1/1b
func (r *RegisterMisc1clrType) GetLvdsclk1oben() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1clrFieldLvdsclk1obenMask) != 0
}

// SetLvdsclk1oben This enables the LVDS output buffer for anaclk1/1b
func (r *RegisterMisc1clrType) SetLvdsclk1oben(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3101f)|RegisterMisc1clrFieldLvdsclk1obenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3101f)&^RegisterMisc1clrFieldLvdsclk1obenMask)
	}
}

const (
	RegisterMisc1clrFieldLvdsclk1ibenShift = 12
	RegisterMisc1clrFieldLvdsclk1ibenMask  = 0x1000
)

// GetLvdsclk1iben This enables the LVDS input buffer for anaclk1/1b
func (r *RegisterMisc1clrType) GetLvdsclk1iben() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1clrFieldLvdsclk1ibenMask) != 0
}

// SetLvdsclk1iben This enables the LVDS input buffer for anaclk1/1b
func (r *RegisterMisc1clrType) SetLvdsclk1iben(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3041f)|RegisterMisc1clrFieldLvdsclk1ibenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3041f)&^RegisterMisc1clrFieldLvdsclk1ibenMask)
	}
}

const (
	RegisterMisc1clrFieldPfd480autogateenShift = 16
	RegisterMisc1clrFieldPfd480autogateenMask  = 0x10000
)

// GetPfd480autogateen This enables a feature that will clkgate (reset) all PFD_480 clocks anytime the USB1_PLL_480 is unlocked or powered off
func (r *RegisterMisc1clrType) GetPfd480autogateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1clrFieldPfd480autogateenMask) != 0
}

// SetPfd480autogateen This enables a feature that will clkgate (reset) all PFD_480 clocks anytime the USB1_PLL_480 is unlocked or powered off
func (r *RegisterMisc1clrType) SetPfd480autogateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2141f)|RegisterMisc1clrFieldPfd480autogateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2141f)&^RegisterMisc1clrFieldPfd480autogateenMask)
	}
}

const (
	RegisterMisc1clrFieldPfd528autogateenShift = 17
	RegisterMisc1clrFieldPfd528autogateenMask  = 0x20000
)

// GetPfd528autogateen This enables a feature that will clkgate (reset) all PFD_528 clocks anytime the PLL_528 is unlocked or powered off
func (r *RegisterMisc1clrType) GetPfd528autogateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1clrFieldPfd528autogateenMask) != 0
}

// SetPfd528autogateen This enables a feature that will clkgate (reset) all PFD_528 clocks anytime the PLL_528 is unlocked or powered off
func (r *RegisterMisc1clrType) SetPfd528autogateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1141f)|RegisterMisc1clrFieldPfd528autogateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1141f)&^RegisterMisc1clrFieldPfd528autogateenMask)
	}
}

const (
	RegisterMisc1clrFieldIrqtemppanicShift = 27
	RegisterMisc1clrFieldIrqtemppanicMask  = 0x8000000
)

// GetIrqtemppanic This status bit is set to one when the temperature sensor panic interrupt asserts for a panic high temperature
func (r *RegisterMisc1clrType) GetIrqtemppanic() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1clrFieldIrqtemppanicMask) != 0
}

// ClearIrqtemppanic This status bit is set to one when the temperature sensor panic interrupt asserts for a panic high temperature
//
// ClearIrqtemppanic clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1clrType) ClearIrqtemppanic() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3141f)|RegisterMisc1clrFieldIrqtemppanicMask)
}

const (
	RegisterMisc1clrFieldIrqtemplowShift = 28
	RegisterMisc1clrFieldIrqtemplowMask  = 0x10000000
)

// GetIrqtemplow This status bit is set to one when the temperature sensor low interrupt asserts for low temperature
func (r *RegisterMisc1clrType) GetIrqtemplow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1clrFieldIrqtemplowMask) != 0
}

// ClearIrqtemplow This status bit is set to one when the temperature sensor low interrupt asserts for low temperature
//
// ClearIrqtemplow clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1clrType) ClearIrqtemplow() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3141f)|RegisterMisc1clrFieldIrqtemplowMask)
}

const (
	RegisterMisc1clrFieldIrqtemphighShift = 29
	RegisterMisc1clrFieldIrqtemphighMask  = 0x20000000
)

// GetIrqtemphigh This status bit is set to one when the temperature sensor high interrupt asserts for high temperature
func (r *RegisterMisc1clrType) GetIrqtemphigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1clrFieldIrqtemphighMask) != 0
}

// ClearIrqtemphigh This status bit is set to one when the temperature sensor high interrupt asserts for high temperature
//
// ClearIrqtemphigh clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1clrType) ClearIrqtemphigh() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3141f)|RegisterMisc1clrFieldIrqtemphighMask)
}

const (
	RegisterMisc1clrFieldIrqanaboShift = 30
	RegisterMisc1clrFieldIrqanaboMask  = 0x40000000
)

// GetIrqanabo This status bit is set to one when when any of the analog regulator brownout interrupts assert
func (r *RegisterMisc1clrType) GetIrqanabo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1clrFieldIrqanaboMask) != 0
}

// ClearIrqanabo This status bit is set to one when when any of the analog regulator brownout interrupts assert
//
// ClearIrqanabo clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1clrType) ClearIrqanabo() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3141f)|RegisterMisc1clrFieldIrqanaboMask)
}

const (
	RegisterMisc1clrFieldIrqdigboShift = 31
	RegisterMisc1clrFieldIrqdigboMask  = 0x80000000
)

// GetIrqdigbo This status bit is set to one when when any of the digital regulator brownout interrupts assert
func (r *RegisterMisc1clrType) GetIrqdigbo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1clrFieldIrqdigboMask) != 0
}

// ClearIrqdigbo This status bit is set to one when when any of the digital regulator brownout interrupts assert
//
// ClearIrqdigbo clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1clrType) ClearIrqdigbo() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3141f)|RegisterMisc1clrFieldIrqdigboMask)
}

// RegisterMisc1togType Miscellaneous Register 1
type RegisterMisc1togType uint32

func (r *RegisterMisc1togType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMisc1togType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterMisc1togType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3141f)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterMisc1togType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3141f)&^mask)
}

func (r *RegisterMisc1togType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMisc1togFieldLvds1_clk_selEnumType uint8

const (
	// RegisterMisc1togFieldLvds1clkselEnumArm_pll Arm PLL
	RegisterMisc1togFieldLvds1clkselEnumArm_pll RegisterMisc1togFieldLvds1_clk_selEnumType = 0x0

	// RegisterMisc1togFieldLvds1clkselEnumSys_pll System PLL
	RegisterMisc1togFieldLvds1clkselEnumSys_pll RegisterMisc1togFieldLvds1_clk_selEnumType = 0x1

	// RegisterMisc1togFieldLvds1clkselEnumPfd4 ref_pfd4_clk == pll2_pfd0_clk
	RegisterMisc1togFieldLvds1clkselEnumPfd4 RegisterMisc1togFieldLvds1_clk_selEnumType = 0x2

	// RegisterMisc1togFieldLvds1clkselEnumPfd5 ref_pfd5_clk == pll2_pfd1_clk
	RegisterMisc1togFieldLvds1clkselEnumPfd5 RegisterMisc1togFieldLvds1_clk_selEnumType = 0x3

	// RegisterMisc1togFieldLvds1clkselEnumPfd6 ref_pfd6_clk == pll2_pfd2_clk
	RegisterMisc1togFieldLvds1clkselEnumPfd6 RegisterMisc1togFieldLvds1_clk_selEnumType = 0x4

	// RegisterMisc1togFieldLvds1clkselEnumPfd7 ref_pfd7_clk == pll2_pfd3_clk
	RegisterMisc1togFieldLvds1clkselEnumPfd7 RegisterMisc1togFieldLvds1_clk_selEnumType = 0x5

	// RegisterMisc1togFieldLvds1clkselEnumAudio_pll Audio PLL
	RegisterMisc1togFieldLvds1clkselEnumAudio_pll RegisterMisc1togFieldLvds1_clk_selEnumType = 0x6

	// RegisterMisc1togFieldLvds1clkselEnumVideo_pll Video PLL
	RegisterMisc1togFieldLvds1clkselEnumVideo_pll RegisterMisc1togFieldLvds1_clk_selEnumType = 0x7

	// RegisterMisc1togFieldLvds1clkselEnumEthernet_ref ethernet ref clock (ENET_PLL)
	RegisterMisc1togFieldLvds1clkselEnumEthernet_ref RegisterMisc1togFieldLvds1_clk_selEnumType = 0x9

	// RegisterMisc1togFieldLvds1clkselEnumUsb1_pll USB1 PLL clock
	RegisterMisc1togFieldLvds1clkselEnumUsb1_pll RegisterMisc1togFieldLvds1_clk_selEnumType = 0xc

	// RegisterMisc1togFieldLvds1clkselEnumUsb2_pll USB2 PLL clock
	RegisterMisc1togFieldLvds1clkselEnumUsb2_pll RegisterMisc1togFieldLvds1_clk_selEnumType = 0xd

	// RegisterMisc1togFieldLvds1clkselEnumPfd0 ref_pfd0_clk == pll3_pfd0_clk
	RegisterMisc1togFieldLvds1clkselEnumPfd0 RegisterMisc1togFieldLvds1_clk_selEnumType = 0xe

	// RegisterMisc1togFieldLvds1clkselEnumPfd1 ref_pfd1_clk == pll3_pfd1_clk
	RegisterMisc1togFieldLvds1clkselEnumPfd1 RegisterMisc1togFieldLvds1_clk_selEnumType = 0xf

	// RegisterMisc1togFieldLvds1clkselEnumPfd2 ref_pfd2_clk == pll3_pfd2_clk
	RegisterMisc1togFieldLvds1clkselEnumPfd2 RegisterMisc1togFieldLvds1_clk_selEnumType = 0x10

	// RegisterMisc1togFieldLvds1clkselEnumPfd3 ref_pfd3_clk == pll3_pfd3_clk
	RegisterMisc1togFieldLvds1clkselEnumPfd3 RegisterMisc1togFieldLvds1_clk_selEnumType = 0x11

	// RegisterMisc1togFieldLvds1clkselEnumXtal xtal (24M)
	RegisterMisc1togFieldLvds1clkselEnumXtal RegisterMisc1togFieldLvds1_clk_selEnumType = 0x12

	RegisterMisc1togFieldLvds1clkselShift = 0
	RegisterMisc1togFieldLvds1clkselMask  = 0x1f
)

// GetLvds1clksel This field selects the clk to be routed to anaclk1/1b.
func (r *RegisterMisc1togType) GetLvds1clksel() RegisterMisc1togFieldLvds1_clk_selEnumType {
	return RegisterMisc1togFieldLvds1_clk_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc1togFieldLvds1clkselMask) >> RegisterMisc1togFieldLvds1clkselShift)
}

// SetLvds1clksel This field selects the clk to be routed to anaclk1/1b.
func (r *RegisterMisc1togType) SetLvds1clksel(value RegisterMisc1togFieldLvds1_clk_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x31400)|(uint32(value)<<RegisterMisc1togFieldLvds1clkselShift))
}

const (
	RegisterMisc1togFieldLvdsclk1obenShift = 10
	RegisterMisc1togFieldLvdsclk1obenMask  = 0x400
)

// GetLvdsclk1oben This enables the LVDS output buffer for anaclk1/1b
func (r *RegisterMisc1togType) GetLvdsclk1oben() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1togFieldLvdsclk1obenMask) != 0
}

// SetLvdsclk1oben This enables the LVDS output buffer for anaclk1/1b
func (r *RegisterMisc1togType) SetLvdsclk1oben(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3101f)|RegisterMisc1togFieldLvdsclk1obenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3101f)&^RegisterMisc1togFieldLvdsclk1obenMask)
	}
}

const (
	RegisterMisc1togFieldLvdsclk1ibenShift = 12
	RegisterMisc1togFieldLvdsclk1ibenMask  = 0x1000
)

// GetLvdsclk1iben This enables the LVDS input buffer for anaclk1/1b
func (r *RegisterMisc1togType) GetLvdsclk1iben() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1togFieldLvdsclk1ibenMask) != 0
}

// SetLvdsclk1iben This enables the LVDS input buffer for anaclk1/1b
func (r *RegisterMisc1togType) SetLvdsclk1iben(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3041f)|RegisterMisc1togFieldLvdsclk1ibenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3041f)&^RegisterMisc1togFieldLvdsclk1ibenMask)
	}
}

const (
	RegisterMisc1togFieldPfd480autogateenShift = 16
	RegisterMisc1togFieldPfd480autogateenMask  = 0x10000
)

// GetPfd480autogateen This enables a feature that will clkgate (reset) all PFD_480 clocks anytime the USB1_PLL_480 is unlocked or powered off
func (r *RegisterMisc1togType) GetPfd480autogateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1togFieldPfd480autogateenMask) != 0
}

// SetPfd480autogateen This enables a feature that will clkgate (reset) all PFD_480 clocks anytime the USB1_PLL_480 is unlocked or powered off
func (r *RegisterMisc1togType) SetPfd480autogateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2141f)|RegisterMisc1togFieldPfd480autogateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2141f)&^RegisterMisc1togFieldPfd480autogateenMask)
	}
}

const (
	RegisterMisc1togFieldPfd528autogateenShift = 17
	RegisterMisc1togFieldPfd528autogateenMask  = 0x20000
)

// GetPfd528autogateen This enables a feature that will clkgate (reset) all PFD_528 clocks anytime the PLL_528 is unlocked or powered off
func (r *RegisterMisc1togType) GetPfd528autogateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1togFieldPfd528autogateenMask) != 0
}

// SetPfd528autogateen This enables a feature that will clkgate (reset) all PFD_528 clocks anytime the PLL_528 is unlocked or powered off
func (r *RegisterMisc1togType) SetPfd528autogateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1141f)|RegisterMisc1togFieldPfd528autogateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1141f)&^RegisterMisc1togFieldPfd528autogateenMask)
	}
}

const (
	RegisterMisc1togFieldIrqtemppanicShift = 27
	RegisterMisc1togFieldIrqtemppanicMask  = 0x8000000
)

// GetIrqtemppanic This status bit is set to one when the temperature sensor panic interrupt asserts for a panic high temperature
func (r *RegisterMisc1togType) GetIrqtemppanic() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1togFieldIrqtemppanicMask) != 0
}

// ClearIrqtemppanic This status bit is set to one when the temperature sensor panic interrupt asserts for a panic high temperature
//
// ClearIrqtemppanic clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1togType) ClearIrqtemppanic() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3141f)|RegisterMisc1togFieldIrqtemppanicMask)
}

const (
	RegisterMisc1togFieldIrqtemplowShift = 28
	RegisterMisc1togFieldIrqtemplowMask  = 0x10000000
)

// GetIrqtemplow This status bit is set to one when the temperature sensor low interrupt asserts for low temperature
func (r *RegisterMisc1togType) GetIrqtemplow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1togFieldIrqtemplowMask) != 0
}

// ClearIrqtemplow This status bit is set to one when the temperature sensor low interrupt asserts for low temperature
//
// ClearIrqtemplow clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1togType) ClearIrqtemplow() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3141f)|RegisterMisc1togFieldIrqtemplowMask)
}

const (
	RegisterMisc1togFieldIrqtemphighShift = 29
	RegisterMisc1togFieldIrqtemphighMask  = 0x20000000
)

// GetIrqtemphigh This status bit is set to one when the temperature sensor high interrupt asserts for high temperature
func (r *RegisterMisc1togType) GetIrqtemphigh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1togFieldIrqtemphighMask) != 0
}

// ClearIrqtemphigh This status bit is set to one when the temperature sensor high interrupt asserts for high temperature
//
// ClearIrqtemphigh clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1togType) ClearIrqtemphigh() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3141f)|RegisterMisc1togFieldIrqtemphighMask)
}

const (
	RegisterMisc1togFieldIrqanaboShift = 30
	RegisterMisc1togFieldIrqanaboMask  = 0x40000000
)

// GetIrqanabo This status bit is set to one when when any of the analog regulator brownout interrupts assert
func (r *RegisterMisc1togType) GetIrqanabo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1togFieldIrqanaboMask) != 0
}

// ClearIrqanabo This status bit is set to one when when any of the analog regulator brownout interrupts assert
//
// ClearIrqanabo clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1togType) ClearIrqanabo() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3141f)|RegisterMisc1togFieldIrqanaboMask)
}

const (
	RegisterMisc1togFieldIrqdigboShift = 31
	RegisterMisc1togFieldIrqdigboMask  = 0x80000000
)

// GetIrqdigbo This status bit is set to one when when any of the digital regulator brownout interrupts assert
func (r *RegisterMisc1togType) GetIrqdigbo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc1togFieldIrqdigboMask) != 0
}

// ClearIrqdigbo This status bit is set to one when when any of the digital regulator brownout interrupts assert
//
// ClearIrqdigbo clears the field, leaving the other action fields of the register as they are.
func (r *RegisterMisc1togType) ClearIrqdigbo() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3141f)|RegisterMisc1togFieldIrqdigboMask)
}

// RegisterMisc2Type Miscellaneous Register 2
type RegisterMisc2Type uint32

func (r *RegisterMisc2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMisc2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMisc2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMisc2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMisc2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMisc2FieldReg0_bo_offsetEnumType uint8

const (
	// RegisterMisc2FieldReg0booffsetEnumReg0_bo_offset_4 Brownout offset = 0.100V
	RegisterMisc2FieldReg0booffsetEnumReg0_bo_offset_4 RegisterMisc2FieldReg0_bo_offsetEnumType = 0x4

	// RegisterMisc2FieldReg0booffsetEnumReg0_bo_offset_7 Brownout offset = 0.175V
	RegisterMisc2FieldReg0booffsetEnumReg0_bo_offset_7 RegisterMisc2FieldReg0_bo_offsetEnumType = 0x7

	RegisterMisc2FieldReg0booffsetShift = 0
	RegisterMisc2FieldReg0booffsetMask  = 0x7
)

// GetReg0booffset This field defines the brown out voltage offset for the CORE power domain
func (r *RegisterMisc2Type) GetReg0booffset() RegisterMisc2FieldReg0_bo_offsetEnumType {
	return RegisterMisc2FieldReg0_bo_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldReg0booffsetMask) >> RegisterMisc2FieldReg0booffsetShift)
}

type RegisterMisc2FieldReg0_bo_statusEnumType bool

const (
	// RegisterMisc2FieldReg0bostatusEnumReg0_bo_status_1 Brownout, supply is below target minus brownout offset.
	RegisterMisc2FieldReg0bostatusEnumReg0_bo_status_1 RegisterMisc2FieldReg0_bo_statusEnumType = true

	RegisterMisc2FieldReg0bostatusShift = 3
	RegisterMisc2FieldReg0bostatusMask  = 0x8
)

// GetReg0bostatus Reg0 brownout status bit.Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2Type) GetReg0bostatus() RegisterMisc2FieldReg0_bo_statusEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldReg0bostatusMask) != 0
}

const (
	RegisterMisc2FieldReg0enableboShift = 5
	RegisterMisc2FieldReg0enableboMask  = 0x20
)

// GetReg0enablebo Enables the brownout detection.Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2Type) GetReg0enablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldReg0enableboMask) != 0
}

// SetReg0enablebo Enables the brownout detection.Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2Type) SetReg0enablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2FieldReg0enableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2FieldReg0enableboMask)
	}
}

const (
	RegisterMisc2FieldReg0okShift = 6
	RegisterMisc2FieldReg0okMask  = 0x40
)

// GetReg0ok ARM supply Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2Type) GetReg0ok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldReg0okMask) != 0
}

type RegisterMisc2FieldPll3_disableEnumType bool

const (
	// RegisterMisc2FieldPll3disableEnumPll3_disable_0 PLL3 is being used by peripherals and is enabled when SoC is not in any low power mode
	RegisterMisc2FieldPll3disableEnumPll3_disable_0 RegisterMisc2FieldPll3_disableEnumType = false

	// RegisterMisc2FieldPll3disableEnumPll3_disable_1 PLL3 can be disabled when the SoC is not in any low power mode
	RegisterMisc2FieldPll3disableEnumPll3_disable_1 RegisterMisc2FieldPll3_disableEnumType = true

	RegisterMisc2FieldPll3disableShift = 7
	RegisterMisc2FieldPll3disableMask  = 0x80
)

// GetPll3disable When USB is in low power suspend mode this Control bit is used to indicate if other system peripherals require the USB PLL3 clock when the SoC is not in low power mode
func (r *RegisterMisc2Type) GetPll3disable() RegisterMisc2FieldPll3_disableEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldPll3disableMask) != 0
}

// SetPll3disable When USB is in low power suspend mode this Control bit is used to indicate if other system peripherals require the USB PLL3 clock when the SoC is not in low power mode
func (r *RegisterMisc2Type) SetPll3disable(value RegisterMisc2FieldPll3_disableEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2FieldPll3disableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2FieldPll3disableMask)
	}
}

type RegisterMisc2FieldReg1_bo_offsetEnumType uint8

const (
	// RegisterMisc2FieldReg1booffsetEnumReg1_bo_offset_4 Brownout offset = 0.100V
	RegisterMisc2FieldReg1booffsetEnumReg1_bo_offset_4 RegisterMisc2FieldReg1_bo_offsetEnumType = 0x4

	// RegisterMisc2FieldReg1booffsetEnumReg1_bo_offset_7 Brownout offset = 0.175V
	RegisterMisc2FieldReg1booffsetEnumReg1_bo_offset_7 RegisterMisc2FieldReg1_bo_offsetEnumType = 0x7

	RegisterMisc2FieldReg1booffsetShift = 8
	RegisterMisc2FieldReg1booffsetMask  = 0x700
)

// GetReg1booffset This field defines the brown out voltage offset for the xPU power domain
func (r *RegisterMisc2Type) GetReg1booffset() RegisterMisc2FieldReg1_bo_offsetEnumType {
	return RegisterMisc2FieldReg1_bo_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldReg1booffsetMask) >> RegisterMisc2FieldReg1booffsetShift)
}

type RegisterMisc2FieldReg1_bo_statusEnumType bool

const (
	// RegisterMisc2FieldReg1bostatusEnumReg1_bo_status_1 Brownout, supply is below target minus brownout offset.
	RegisterMisc2FieldReg1bostatusEnumReg1_bo_status_1 RegisterMisc2FieldReg1_bo_statusEnumType = true

	RegisterMisc2FieldReg1bostatusShift = 11
	RegisterMisc2FieldReg1bostatusMask  = 0x800
)

// GetReg1bostatus Reg1 brownout status bit. Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2Type) GetReg1bostatus() RegisterMisc2FieldReg1_bo_statusEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldReg1bostatusMask) != 0
}

const (
	RegisterMisc2FieldReg1enableboShift = 13
	RegisterMisc2FieldReg1enableboMask  = 0x2000
)

// GetReg1enablebo Enables the brownout detection.Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2Type) GetReg1enablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldReg1enableboMask) != 0
}

// SetReg1enablebo Enables the brownout detection.Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2Type) SetReg1enablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2FieldReg1enableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2FieldReg1enableboMask)
	}
}

const (
	RegisterMisc2FieldReg1okShift = 14
	RegisterMisc2FieldReg1okMask  = 0x4000
)

// GetReg1ok GPU/VPU supply Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2Type) GetReg1ok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldReg1okMask) != 0
}

type RegisterMisc2FieldAudio_div_lsbEnumType bool

const (
	// RegisterMisc2FieldAudiodivlsbEnumAudio_div_lsb_0 divide by 1 (Default)
	RegisterMisc2FieldAudiodivlsbEnumAudio_div_lsb_0 RegisterMisc2FieldAudio_div_lsbEnumType = false

	// RegisterMisc2FieldAudiodivlsbEnumAudio_div_lsb_1 divide by 2
	RegisterMisc2FieldAudiodivlsbEnumAudio_div_lsb_1 RegisterMisc2FieldAudio_div_lsbEnumType = true

	RegisterMisc2FieldAudiodivlsbShift = 15
	RegisterMisc2FieldAudiodivlsbMask  = 0x8000
)

// GetAudiodivlsb LSB of Post-divider for Audio PLL
func (r *RegisterMisc2Type) GetAudiodivlsb() RegisterMisc2FieldAudio_div_lsbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldAudiodivlsbMask) != 0
}

// SetAudiodivlsb LSB of Post-divider for Audio PLL
func (r *RegisterMisc2Type) SetAudiodivlsb(value RegisterMisc2FieldAudio_div_lsbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2FieldAudiodivlsbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2FieldAudiodivlsbMask)
	}
}

type RegisterMisc2FieldReg2_bo_offsetEnumType uint8

const (
	// RegisterMisc2FieldReg2booffsetEnumReg2_bo_offset_4 Brownout offset = 0.100V
	RegisterMisc2FieldReg2booffsetEnumReg2_bo_offset_4 RegisterMisc2FieldReg2_bo_offsetEnumType = 0x4

	// RegisterMisc2FieldReg2booffsetEnumReg2_bo_offset_7 Brownout offset = 0.175V
	RegisterMisc2FieldReg2booffsetEnumReg2_bo_offset_7 RegisterMisc2FieldReg2_bo_offsetEnumType = 0x7

	RegisterMisc2FieldReg2booffsetShift = 16
	RegisterMisc2FieldReg2booffsetMask  = 0x70000
)

// GetReg2booffset This field defines the brown out voltage offset for the xPU power domain
func (r *RegisterMisc2Type) GetReg2booffset() RegisterMisc2FieldReg2_bo_offsetEnumType {
	return RegisterMisc2FieldReg2_bo_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldReg2booffsetMask) >> RegisterMisc2FieldReg2booffsetShift)
}

const (
	RegisterMisc2FieldReg2bostatusShift = 19
	RegisterMisc2FieldReg2bostatusMask  = 0x80000
)

// GetReg2bostatus Reg2 brownout status bit.Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2Type) GetReg2bostatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldReg2bostatusMask) != 0
}

const (
	RegisterMisc2FieldReg2enableboShift = 21
	RegisterMisc2FieldReg2enableboMask  = 0x200000
)

// GetReg2enablebo Enables the brownout detection.Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2Type) GetReg2enablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldReg2enableboMask) != 0
}

// SetReg2enablebo Enables the brownout detection.Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2Type) SetReg2enablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2FieldReg2enableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2FieldReg2enableboMask)
	}
}

const (
	RegisterMisc2FieldReg2okShift = 22
	RegisterMisc2FieldReg2okMask  = 0x400000
)

// GetReg2ok Signals that the voltage is above the brownout level for the SOC supply
func (r *RegisterMisc2Type) GetReg2ok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldReg2okMask) != 0
}

type RegisterMisc2FieldAudio_div_msbEnumType bool

const (
	// RegisterMisc2FieldAudiodivmsbEnumAudio_div_msb_0 divide by 1 (Default)
	RegisterMisc2FieldAudiodivmsbEnumAudio_div_msb_0 RegisterMisc2FieldAudio_div_msbEnumType = false

	// RegisterMisc2FieldAudiodivmsbEnumAudio_div_msb_1 divide by 2
	RegisterMisc2FieldAudiodivmsbEnumAudio_div_msb_1 RegisterMisc2FieldAudio_div_msbEnumType = true

	RegisterMisc2FieldAudiodivmsbShift = 23
	RegisterMisc2FieldAudiodivmsbMask  = 0x800000
)

// GetAudiodivmsb MSB of Post-divider for Audio PLL
func (r *RegisterMisc2Type) GetAudiodivmsb() RegisterMisc2FieldAudio_div_msbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldAudiodivmsbMask) != 0
}

// SetAudiodivmsb MSB of Post-divider for Audio PLL
func (r *RegisterMisc2Type) SetAudiodivmsb(value RegisterMisc2FieldAudio_div_msbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2FieldAudiodivmsbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2FieldAudiodivmsbMask)
	}
}

type RegisterMisc2FieldReg0_step_timeEnumType uint8

const (
	// RegisterMisc2FieldReg0steptimeEnum64_clocks 64
	RegisterMisc2FieldReg0steptimeEnum64_clocks RegisterMisc2FieldReg0_step_timeEnumType = 0x0

	// RegisterMisc2FieldReg0steptimeEnum128_clocks 128
	RegisterMisc2FieldReg0steptimeEnum128_clocks RegisterMisc2FieldReg0_step_timeEnumType = 0x1

	// RegisterMisc2FieldReg0steptimeEnum256_clocks 256
	RegisterMisc2FieldReg0steptimeEnum256_clocks RegisterMisc2FieldReg0_step_timeEnumType = 0x2

	// RegisterMisc2FieldReg0steptimeEnum512_clocks 512
	RegisterMisc2FieldReg0steptimeEnum512_clocks RegisterMisc2FieldReg0_step_timeEnumType = 0x3

	RegisterMisc2FieldReg0steptimeShift = 24
	RegisterMisc2FieldReg0steptimeMask  = 0x3000000
)

// GetReg0steptime Number of clock periods (24MHz clock).Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2Type) GetReg0steptime() RegisterMisc2FieldReg0_step_timeEnumType {
	return RegisterMisc2FieldReg0_step_timeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldReg0steptimeMask) >> RegisterMisc2FieldReg0steptimeShift)
}

// SetReg0steptime Number of clock periods (24MHz clock).Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2Type) SetReg0steptime(value RegisterMisc2FieldReg0_step_timeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc2FieldReg0steptimeMask)|(uint32(value)<<RegisterMisc2FieldReg0steptimeShift))
}

type RegisterMisc2FieldReg1_step_timeEnumType uint8

const (
	// RegisterMisc2FieldReg1steptimeEnum64_clocks 64
	RegisterMisc2FieldReg1steptimeEnum64_clocks RegisterMisc2FieldReg1_step_timeEnumType = 0x0

	// RegisterMisc2FieldReg1steptimeEnum128_clocks 128
	RegisterMisc2FieldReg1steptimeEnum128_clocks RegisterMisc2FieldReg1_step_timeEnumType = 0x1

	// RegisterMisc2FieldReg1steptimeEnum256_clocks 256
	RegisterMisc2FieldReg1steptimeEnum256_clocks RegisterMisc2FieldReg1_step_timeEnumType = 0x2

	// RegisterMisc2FieldReg1steptimeEnum512_clocks 512
	RegisterMisc2FieldReg1steptimeEnum512_clocks RegisterMisc2FieldReg1_step_timeEnumType = 0x3

	RegisterMisc2FieldReg1steptimeShift = 26
	RegisterMisc2FieldReg1steptimeMask  = 0xc000000
)

// GetReg1steptime Number of clock periods (24MHz clock).Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2Type) GetReg1steptime() RegisterMisc2FieldReg1_step_timeEnumType {
	return RegisterMisc2FieldReg1_step_timeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldReg1steptimeMask) >> RegisterMisc2FieldReg1steptimeShift)
}

// SetReg1steptime Number of clock periods (24MHz clock).Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2Type) SetReg1steptime(value RegisterMisc2FieldReg1_step_timeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc2FieldReg1steptimeMask)|(uint32(value)<<RegisterMisc2FieldReg1steptimeShift))
}

type RegisterMisc2FieldReg2_step_timeEnumType uint8

const (
	// RegisterMisc2FieldReg2steptimeEnum64_clocks 64
	RegisterMisc2FieldReg2steptimeEnum64_clocks RegisterMisc2FieldReg2_step_timeEnumType = 0x0

	// RegisterMisc2FieldReg2steptimeEnum128_clocks 128
	RegisterMisc2FieldReg2steptimeEnum128_clocks RegisterMisc2FieldReg2_step_timeEnumType = 0x1

	// RegisterMisc2FieldReg2steptimeEnum256_clocks 256
	RegisterMisc2FieldReg2steptimeEnum256_clocks RegisterMisc2FieldReg2_step_timeEnumType = 0x2

	// RegisterMisc2FieldReg2steptimeEnum512_clocks 512
	RegisterMisc2FieldReg2steptimeEnum512_clocks RegisterMisc2FieldReg2_step_timeEnumType = 0x3

	RegisterMisc2FieldReg2steptimeShift = 28
	RegisterMisc2FieldReg2steptimeMask  = 0x30000000
)

// GetReg2steptime Number of clock periods (24MHz clock).Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2Type) GetReg2steptime() RegisterMisc2FieldReg2_step_timeEnumType {
	return RegisterMisc2FieldReg2_step_timeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldReg2steptimeMask) >> RegisterMisc2FieldReg2steptimeShift)
}

// SetReg2steptime Number of clock periods (24MHz clock).Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2Type) SetReg2steptime(value RegisterMisc2FieldReg2_step_timeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc2FieldReg2steptimeMask)|(uint32(value)<<RegisterMisc2FieldReg2steptimeShift))
}

type RegisterMisc2FieldVideo_divEnumType uint8

const (
	// RegisterMisc2FieldVideodivEnumVideo_div_0 divide by 1 (Default)
	RegisterMisc2FieldVideodivEnumVideo_div_0 RegisterMisc2FieldVideo_divEnumType = 0x0

	// RegisterMisc2FieldVideodivEnumVideo_div_1 divide by 2
	RegisterMisc2FieldVideodivEnumVideo_div_1 RegisterMisc2FieldVideo_divEnumType = 0x1

	// RegisterMisc2FieldVideodivEnumVideo_div_2 divide by 1
	RegisterMisc2FieldVideodivEnumVideo_div_2 RegisterMisc2FieldVideo_divEnumType = 0x2

	// RegisterMisc2FieldVideodivEnumVideo_div_3 divide by 4
	RegisterMisc2FieldVideodivEnumVideo_div_3 RegisterMisc2FieldVideo_divEnumType = 0x3

	RegisterMisc2FieldVideodivShift = 30
	RegisterMisc2FieldVideodivMask  = 0xc0000000
)

// GetVideodiv Post-divider for video
func (r *RegisterMisc2Type) GetVideodiv() RegisterMisc2FieldVideo_divEnumType {
	return RegisterMisc2FieldVideo_divEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2FieldVideodivMask) >> RegisterMisc2FieldVideodivShift)
}

// SetVideodiv Post-divider for video
func (r *RegisterMisc2Type) SetVideodiv(value RegisterMisc2FieldVideo_divEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc2FieldVideodivMask)|(uint32(value)<<RegisterMisc2FieldVideodivShift))
}

// RegisterMisc2setType Miscellaneous Register 2
type RegisterMisc2setType uint32

func (r *RegisterMisc2setType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMisc2setType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMisc2setType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMisc2setType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMisc2setType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMisc2setFieldReg0_bo_offsetEnumType uint8

const (
	// RegisterMisc2setFieldReg0booffsetEnumReg0_bo_offset_4 Brownout offset = 0.100V
	RegisterMisc2setFieldReg0booffsetEnumReg0_bo_offset_4 RegisterMisc2setFieldReg0_bo_offsetEnumType = 0x4

	// RegisterMisc2setFieldReg0booffsetEnumReg0_bo_offset_7 Brownout offset = 0.175V
	RegisterMisc2setFieldReg0booffsetEnumReg0_bo_offset_7 RegisterMisc2setFieldReg0_bo_offsetEnumType = 0x7

	RegisterMisc2setFieldReg0booffsetShift = 0
	RegisterMisc2setFieldReg0booffsetMask  = 0x7
)

// GetReg0booffset This field defines the brown out voltage offset for the CORE power domain
func (r *RegisterMisc2setType) GetReg0booffset() RegisterMisc2setFieldReg0_bo_offsetEnumType {
	return RegisterMisc2setFieldReg0_bo_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldReg0booffsetMask) >> RegisterMisc2setFieldReg0booffsetShift)
}

type RegisterMisc2setFieldReg0_bo_statusEnumType bool

const (
	// RegisterMisc2setFieldReg0bostatusEnumReg0_bo_status_1 Brownout, supply is below target minus brownout offset.
	RegisterMisc2setFieldReg0bostatusEnumReg0_bo_status_1 RegisterMisc2setFieldReg0_bo_statusEnumType = true

	RegisterMisc2setFieldReg0bostatusShift = 3
	RegisterMisc2setFieldReg0bostatusMask  = 0x8
)

// GetReg0bostatus Reg0 brownout status bit.Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2setType) GetReg0bostatus() RegisterMisc2setFieldReg0_bo_statusEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldReg0bostatusMask) != 0
}

const (
	RegisterMisc2setFieldReg0enableboShift = 5
	RegisterMisc2setFieldReg0enableboMask  = 0x20
)

// GetReg0enablebo Enables the brownout detection.Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2setType) GetReg0enablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldReg0enableboMask) != 0
}

// SetReg0enablebo Enables the brownout detection.Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2setType) SetReg0enablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2setFieldReg0enableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2setFieldReg0enableboMask)
	}
}

const (
	RegisterMisc2setFieldReg0okShift = 6
	RegisterMisc2setFieldReg0okMask  = 0x40
)

// GetReg0ok ARM supply Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2setType) GetReg0ok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldReg0okMask) != 0
}

type RegisterMisc2setFieldPll3_disableEnumType bool

const (
	// RegisterMisc2setFieldPll3disableEnumPll3_disable_0 PLL3 is being used by peripherals and is enabled when SoC is not in any low power mode
	RegisterMisc2setFieldPll3disableEnumPll3_disable_0 RegisterMisc2setFieldPll3_disableEnumType = false

	// RegisterMisc2setFieldPll3disableEnumPll3_disable_1 PLL3 can be disabled when the SoC is not in any low power mode
	RegisterMisc2setFieldPll3disableEnumPll3_disable_1 RegisterMisc2setFieldPll3_disableEnumType = true

	RegisterMisc2setFieldPll3disableShift = 7
	RegisterMisc2setFieldPll3disableMask  = 0x80
)

// GetPll3disable When USB is in low power suspend mode this Control bit is used to indicate if other system peripherals require the USB PLL3 clock when the SoC is not in low power mode
func (r *RegisterMisc2setType) GetPll3disable() RegisterMisc2setFieldPll3_disableEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldPll3disableMask) != 0
}

// SetPll3disable When USB is in low power suspend mode this Control bit is used to indicate if other system peripherals require the USB PLL3 clock when the SoC is not in low power mode
func (r *RegisterMisc2setType) SetPll3disable(value RegisterMisc2setFieldPll3_disableEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2setFieldPll3disableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2setFieldPll3disableMask)
	}
}

type RegisterMisc2setFieldReg1_bo_offsetEnumType uint8

const (
	// RegisterMisc2setFieldReg1booffsetEnumReg1_bo_offset_4 Brownout offset = 0.100V
	RegisterMisc2setFieldReg1booffsetEnumReg1_bo_offset_4 RegisterMisc2setFieldReg1_bo_offsetEnumType = 0x4

	// RegisterMisc2setFieldReg1booffsetEnumReg1_bo_offset_7 Brownout offset = 0.175V
	RegisterMisc2setFieldReg1booffsetEnumReg1_bo_offset_7 RegisterMisc2setFieldReg1_bo_offsetEnumType = 0x7

	RegisterMisc2setFieldReg1booffsetShift = 8
	RegisterMisc2setFieldReg1booffsetMask  = 0x700
)

// GetReg1booffset This field defines the brown out voltage offset for the xPU power domain
func (r *RegisterMisc2setType) GetReg1booffset() RegisterMisc2setFieldReg1_bo_offsetEnumType {
	return RegisterMisc2setFieldReg1_bo_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldReg1booffsetMask) >> RegisterMisc2setFieldReg1booffsetShift)
}

type RegisterMisc2setFieldReg1_bo_statusEnumType bool

const (
	// RegisterMisc2setFieldReg1bostatusEnumReg1_bo_status_1 Brownout, supply is below target minus brownout offset.
	RegisterMisc2setFieldReg1bostatusEnumReg1_bo_status_1 RegisterMisc2setFieldReg1_bo_statusEnumType = true

	RegisterMisc2setFieldReg1bostatusShift = 11
	RegisterMisc2setFieldReg1bostatusMask  = 0x800
)

// GetReg1bostatus Reg1 brownout status bit. Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2setType) GetReg1bostatus() RegisterMisc2setFieldReg1_bo_statusEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldReg1bostatusMask) != 0
}

const (
	RegisterMisc2setFieldReg1enableboShift = 13
	RegisterMisc2setFieldReg1enableboMask  = 0x2000
)

// GetReg1enablebo Enables the brownout detection.Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2setType) GetReg1enablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldReg1enableboMask) != 0
}

// SetReg1enablebo Enables the brownout detection.Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2setType) SetReg1enablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2setFieldReg1enableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2setFieldReg1enableboMask)
	}
}

const (
	RegisterMisc2setFieldReg1okShift = 14
	RegisterMisc2setFieldReg1okMask  = 0x4000
)

// GetReg1ok GPU/VPU supply Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2setType) GetReg1ok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldReg1okMask) != 0
}

type RegisterMisc2setFieldAudio_div_lsbEnumType bool

const (
	// RegisterMisc2setFieldAudiodivlsbEnumAudio_div_lsb_0 divide by 1 (Default)
	RegisterMisc2setFieldAudiodivlsbEnumAudio_div_lsb_0 RegisterMisc2setFieldAudio_div_lsbEnumType = false

	// RegisterMisc2setFieldAudiodivlsbEnumAudio_div_lsb_1 divide by 2
	RegisterMisc2setFieldAudiodivlsbEnumAudio_div_lsb_1 RegisterMisc2setFieldAudio_div_lsbEnumType = true

	RegisterMisc2setFieldAudiodivlsbShift = 15
	RegisterMisc2setFieldAudiodivlsbMask  = 0x8000
)

// GetAudiodivlsb LSB of Post-divider for Audio PLL
func (r *RegisterMisc2setType) GetAudiodivlsb() RegisterMisc2setFieldAudio_div_lsbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldAudiodivlsbMask) != 0
}

// SetAudiodivlsb LSB of Post-divider for Audio PLL
func (r *RegisterMisc2setType) SetAudiodivlsb(value RegisterMisc2setFieldAudio_div_lsbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2setFieldAudiodivlsbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2setFieldAudiodivlsbMask)
	}
}

type RegisterMisc2setFieldReg2_bo_offsetEnumType uint8

const (
	// RegisterMisc2setFieldReg2booffsetEnumReg2_bo_offset_4 Brownout offset = 0.100V
	RegisterMisc2setFieldReg2booffsetEnumReg2_bo_offset_4 RegisterMisc2setFieldReg2_bo_offsetEnumType = 0x4

	// RegisterMisc2setFieldReg2booffsetEnumReg2_bo_offset_7 Brownout offset = 0.175V
	RegisterMisc2setFieldReg2booffsetEnumReg2_bo_offset_7 RegisterMisc2setFieldReg2_bo_offsetEnumType = 0x7

	RegisterMisc2setFieldReg2booffsetShift = 16
	RegisterMisc2setFieldReg2booffsetMask  = 0x70000
)

// GetReg2booffset This field defines the brown out voltage offset for the xPU power domain
func (r *RegisterMisc2setType) GetReg2booffset() RegisterMisc2setFieldReg2_bo_offsetEnumType {
	return RegisterMisc2setFieldReg2_bo_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldReg2booffsetMask) >> RegisterMisc2setFieldReg2booffsetShift)
}

const (
	RegisterMisc2setFieldReg2bostatusShift = 19
	RegisterMisc2setFieldReg2bostatusMask  = 0x80000
)

// GetReg2bostatus Reg2 brownout status bit.Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2setType) GetReg2bostatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldReg2bostatusMask) != 0
}

const (
	RegisterMisc2setFieldReg2enableboShift = 21
	RegisterMisc2setFieldReg2enableboMask  = 0x200000
)

// GetReg2enablebo Enables the brownout detection.Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2setType) GetReg2enablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldReg2enableboMask) != 0
}

// SetReg2enablebo Enables the brownout detection.Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2setType) SetReg2enablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2setFieldReg2enableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2setFieldReg2enableboMask)
	}
}

const (
	RegisterMisc2setFieldReg2okShift = 22
	RegisterMisc2setFieldReg2okMask  = 0x400000
)

// GetReg2ok Signals that the voltage is above the brownout level for the SOC supply
func (r *RegisterMisc2setType) GetReg2ok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldReg2okMask) != 0
}

type RegisterMisc2setFieldAudio_div_msbEnumType bool

const (
	// RegisterMisc2setFieldAudiodivmsbEnumAudio_div_msb_0 divide by 1 (Default)
	RegisterMisc2setFieldAudiodivmsbEnumAudio_div_msb_0 RegisterMisc2setFieldAudio_div_msbEnumType = false

	// RegisterMisc2setFieldAudiodivmsbEnumAudio_div_msb_1 divide by 2
	RegisterMisc2setFieldAudiodivmsbEnumAudio_div_msb_1 RegisterMisc2setFieldAudio_div_msbEnumType = true

	RegisterMisc2setFieldAudiodivmsbShift = 23
	RegisterMisc2setFieldAudiodivmsbMask  = 0x800000
)

// GetAudiodivmsb MSB of Post-divider for Audio PLL
func (r *RegisterMisc2setType) GetAudiodivmsb() RegisterMisc2setFieldAudio_div_msbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldAudiodivmsbMask) != 0
}

// SetAudiodivmsb MSB of Post-divider for Audio PLL
func (r *RegisterMisc2setType) SetAudiodivmsb(value RegisterMisc2setFieldAudio_div_msbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2setFieldAudiodivmsbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2setFieldAudiodivmsbMask)
	}
}

type RegisterMisc2setFieldReg0_step_timeEnumType uint8

const (
	// RegisterMisc2setFieldReg0steptimeEnum64_clocks 64
	RegisterMisc2setFieldReg0steptimeEnum64_clocks RegisterMisc2setFieldReg0_step_timeEnumType = 0x0

	// RegisterMisc2setFieldReg0steptimeEnum128_clocks 128
	RegisterMisc2setFieldReg0steptimeEnum128_clocks RegisterMisc2setFieldReg0_step_timeEnumType = 0x1

	// RegisterMisc2setFieldReg0steptimeEnum256_clocks 256
	RegisterMisc2setFieldReg0steptimeEnum256_clocks RegisterMisc2setFieldReg0_step_timeEnumType = 0x2

	// RegisterMisc2setFieldReg0steptimeEnum512_clocks 512
	RegisterMisc2setFieldReg0steptimeEnum512_clocks RegisterMisc2setFieldReg0_step_timeEnumType = 0x3

	RegisterMisc2setFieldReg0steptimeShift = 24
	RegisterMisc2setFieldReg0steptimeMask  = 0x3000000
)

// GetReg0steptime Number of clock periods (24MHz clock).Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2setType) GetReg0steptime() RegisterMisc2setFieldReg0_step_timeEnumType {
	return RegisterMisc2setFieldReg0_step_timeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldReg0steptimeMask) >> RegisterMisc2setFieldReg0steptimeShift)
}

// SetReg0steptime Number of clock periods (24MHz clock).Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2setType) SetReg0steptime(value RegisterMisc2setFieldReg0_step_timeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc2setFieldReg0steptimeMask)|(uint32(value)<<RegisterMisc2setFieldReg0steptimeShift))
}

type RegisterMisc2setFieldReg1_step_timeEnumType uint8

const (
	// RegisterMisc2setFieldReg1steptimeEnum64_clocks 64
	RegisterMisc2setFieldReg1steptimeEnum64_clocks RegisterMisc2setFieldReg1_step_timeEnumType = 0x0

	// RegisterMisc2setFieldReg1steptimeEnum128_clocks 128
	RegisterMisc2setFieldReg1steptimeEnum128_clocks RegisterMisc2setFieldReg1_step_timeEnumType = 0x1

	// RegisterMisc2setFieldReg1steptimeEnum256_clocks 256
	RegisterMisc2setFieldReg1steptimeEnum256_clocks RegisterMisc2setFieldReg1_step_timeEnumType = 0x2

	// RegisterMisc2setFieldReg1steptimeEnum512_clocks 512
	RegisterMisc2setFieldReg1steptimeEnum512_clocks RegisterMisc2setFieldReg1_step_timeEnumType = 0x3

	RegisterMisc2setFieldReg1steptimeShift = 26
	RegisterMisc2setFieldReg1steptimeMask  = 0xc000000
)

// GetReg1steptime Number of clock periods (24MHz clock).Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2setType) GetReg1steptime() RegisterMisc2setFieldReg1_step_timeEnumType {
	return RegisterMisc2setFieldReg1_step_timeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldReg1steptimeMask) >> RegisterMisc2setFieldReg1steptimeShift)
}

// SetReg1steptime Number of clock periods (24MHz clock).Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2setType) SetReg1steptime(value RegisterMisc2setFieldReg1_step_timeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc2setFieldReg1steptimeMask)|(uint32(value)<<RegisterMisc2setFieldReg1steptimeShift))
}

type RegisterMisc2setFieldReg2_step_timeEnumType uint8

const (
	// RegisterMisc2setFieldReg2steptimeEnum64_clocks 64
	RegisterMisc2setFieldReg2steptimeEnum64_clocks RegisterMisc2setFieldReg2_step_timeEnumType = 0x0

	// RegisterMisc2setFieldReg2steptimeEnum128_clocks 128
	RegisterMisc2setFieldReg2steptimeEnum128_clocks RegisterMisc2setFieldReg2_step_timeEnumType = 0x1

	// RegisterMisc2setFieldReg2steptimeEnum256_clocks 256
	RegisterMisc2setFieldReg2steptimeEnum256_clocks RegisterMisc2setFieldReg2_step_timeEnumType = 0x2

	// RegisterMisc2setFieldReg2steptimeEnum512_clocks 512
	RegisterMisc2setFieldReg2steptimeEnum512_clocks RegisterMisc2setFieldReg2_step_timeEnumType = 0x3

	RegisterMisc2setFieldReg2steptimeShift = 28
	RegisterMisc2setFieldReg2steptimeMask  = 0x30000000
)

// GetReg2steptime Number of clock periods (24MHz clock).Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2setType) GetReg2steptime() RegisterMisc2setFieldReg2_step_timeEnumType {
	return RegisterMisc2setFieldReg2_step_timeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldReg2steptimeMask) >> RegisterMisc2setFieldReg2steptimeShift)
}

// SetReg2steptime Number of clock periods (24MHz clock).Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2setType) SetReg2steptime(value RegisterMisc2setFieldReg2_step_timeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc2setFieldReg2steptimeMask)|(uint32(value)<<RegisterMisc2setFieldReg2steptimeShift))
}

type RegisterMisc2setFieldVideo_divEnumType uint8

const (
	// RegisterMisc2setFieldVideodivEnumVideo_div_0 divide by 1 (Default)
	RegisterMisc2setFieldVideodivEnumVideo_div_0 RegisterMisc2setFieldVideo_divEnumType = 0x0

	// RegisterMisc2setFieldVideodivEnumVideo_div_1 divide by 2
	RegisterMisc2setFieldVideodivEnumVideo_div_1 RegisterMisc2setFieldVideo_divEnumType = 0x1

	// RegisterMisc2setFieldVideodivEnumVideo_div_2 divide by 1
	RegisterMisc2setFieldVideodivEnumVideo_div_2 RegisterMisc2setFieldVideo_divEnumType = 0x2

	// RegisterMisc2setFieldVideodivEnumVideo_div_3 divide by 4
	RegisterMisc2setFieldVideodivEnumVideo_div_3 RegisterMisc2setFieldVideo_divEnumType = 0x3

	RegisterMisc2setFieldVideodivShift = 30
	RegisterMisc2setFieldVideodivMask  = 0xc0000000
)

// GetVideodiv Post-divider for video
func (r *RegisterMisc2setType) GetVideodiv() RegisterMisc2setFieldVideo_divEnumType {
	return RegisterMisc2setFieldVideo_divEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2setFieldVideodivMask) >> RegisterMisc2setFieldVideodivShift)
}

// SetVideodiv Post-divider for video
func (r *RegisterMisc2setType) SetVideodiv(value RegisterMisc2setFieldVideo_divEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc2setFieldVideodivMask)|(uint32(value)<<RegisterMisc2setFieldVideodivShift))
}

// RegisterMisc2clrType Miscellaneous Register 2
type RegisterMisc2clrType uint32

func (r *RegisterMisc2clrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMisc2clrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMisc2clrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMisc2clrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMisc2clrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMisc2clrFieldReg0_bo_offsetEnumType uint8

const (
	// RegisterMisc2clrFieldReg0booffsetEnumReg0_bo_offset_4 Brownout offset = 0.100V
	RegisterMisc2clrFieldReg0booffsetEnumReg0_bo_offset_4 RegisterMisc2clrFieldReg0_bo_offsetEnumType = 0x4

	// RegisterMisc2clrFieldReg0booffsetEnumReg0_bo_offset_7 Brownout offset = 0.175V
	RegisterMisc2clrFieldReg0booffsetEnumReg0_bo_offset_7 RegisterMisc2clrFieldReg0_bo_offsetEnumType = 0x7

	RegisterMisc2clrFieldReg0booffsetShift = 0
	RegisterMisc2clrFieldReg0booffsetMask  = 0x7
)

// GetReg0booffset This field defines the brown out voltage offset for the CORE power domain
func (r *RegisterMisc2clrType) GetReg0booffset() RegisterMisc2clrFieldReg0_bo_offsetEnumType {
	return RegisterMisc2clrFieldReg0_bo_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldReg0booffsetMask) >> RegisterMisc2clrFieldReg0booffsetShift)
}

type RegisterMisc2clrFieldReg0_bo_statusEnumType bool

const (
	// RegisterMisc2clrFieldReg0bostatusEnumReg0_bo_status_1 Brownout, supply is below target minus brownout offset.
	RegisterMisc2clrFieldReg0bostatusEnumReg0_bo_status_1 RegisterMisc2clrFieldReg0_bo_statusEnumType = true

	RegisterMisc2clrFieldReg0bostatusShift = 3
	RegisterMisc2clrFieldReg0bostatusMask  = 0x8
)

// GetReg0bostatus Reg0 brownout status bit.Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2clrType) GetReg0bostatus() RegisterMisc2clrFieldReg0_bo_statusEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldReg0bostatusMask) != 0
}

const (
	RegisterMisc2clrFieldReg0enableboShift = 5
	RegisterMisc2clrFieldReg0enableboMask  = 0x20
)

// GetReg0enablebo Enables the brownout detection.Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2clrType) GetReg0enablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldReg0enableboMask) != 0
}

// SetReg0enablebo Enables the brownout detection.Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2clrType) SetReg0enablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2clrFieldReg0enableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2clrFieldReg0enableboMask)
	}
}

const (
	RegisterMisc2clrFieldReg0okShift = 6
	RegisterMisc2clrFieldReg0okMask  = 0x40
)

// GetReg0ok ARM supply Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2clrType) GetReg0ok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldReg0okMask) != 0
}

type RegisterMisc2clrFieldPll3_disableEnumType bool

const (
	// RegisterMisc2clrFieldPll3disableEnumPll3_disable_0 PLL3 is being used by peripherals and is enabled when SoC is not in any low power mode
	RegisterMisc2clrFieldPll3disableEnumPll3_disable_0 RegisterMisc2clrFieldPll3_disableEnumType = false

	// RegisterMisc2clrFieldPll3disableEnumPll3_disable_1 PLL3 can be disabled when the SoC is not in any low power mode
	RegisterMisc2clrFieldPll3disableEnumPll3_disable_1 RegisterMisc2clrFieldPll3_disableEnumType = true

	RegisterMisc2clrFieldPll3disableShift = 7
	RegisterMisc2clrFieldPll3disableMask  = 0x80
)

// GetPll3disable When USB is in low power suspend mode this Control bit is used to indicate if other system peripherals require the USB PLL3 clock when the SoC is not in low power mode
func (r *RegisterMisc2clrType) GetPll3disable() RegisterMisc2clrFieldPll3_disableEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldPll3disableMask) != 0
}

// SetPll3disable When USB is in low power suspend mode this Control bit is used to indicate if other system peripherals require the USB PLL3 clock when the SoC is not in low power mode
func (r *RegisterMisc2clrType) SetPll3disable(value RegisterMisc2clrFieldPll3_disableEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2clrFieldPll3disableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2clrFieldPll3disableMask)
	}
}

type RegisterMisc2clrFieldReg1_bo_offsetEnumType uint8

const (
	// RegisterMisc2clrFieldReg1booffsetEnumReg1_bo_offset_4 Brownout offset = 0.100V
	RegisterMisc2clrFieldReg1booffsetEnumReg1_bo_offset_4 RegisterMisc2clrFieldReg1_bo_offsetEnumType = 0x4

	// RegisterMisc2clrFieldReg1booffsetEnumReg1_bo_offset_7 Brownout offset = 0.175V
	RegisterMisc2clrFieldReg1booffsetEnumReg1_bo_offset_7 RegisterMisc2clrFieldReg1_bo_offsetEnumType = 0x7

	RegisterMisc2clrFieldReg1booffsetShift = 8
	RegisterMisc2clrFieldReg1booffsetMask  = 0x700
)

// GetReg1booffset This field defines the brown out voltage offset for the xPU power domain
func (r *RegisterMisc2clrType) GetReg1booffset() RegisterMisc2clrFieldReg1_bo_offsetEnumType {
	return RegisterMisc2clrFieldReg1_bo_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldReg1booffsetMask) >> RegisterMisc2clrFieldReg1booffsetShift)
}

type RegisterMisc2clrFieldReg1_bo_statusEnumType bool

const (
	// RegisterMisc2clrFieldReg1bostatusEnumReg1_bo_status_1 Brownout, supply is below target minus brownout offset.
	RegisterMisc2clrFieldReg1bostatusEnumReg1_bo_status_1 RegisterMisc2clrFieldReg1_bo_statusEnumType = true

	RegisterMisc2clrFieldReg1bostatusShift = 11
	RegisterMisc2clrFieldReg1bostatusMask  = 0x800
)

// GetReg1bostatus Reg1 brownout status bit. Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2clrType) GetReg1bostatus() RegisterMisc2clrFieldReg1_bo_statusEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldReg1bostatusMask) != 0
}

const (
	RegisterMisc2clrFieldReg1enableboShift = 13
	RegisterMisc2clrFieldReg1enableboMask  = 0x2000
)

// GetReg1enablebo Enables the brownout detection.Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2clrType) GetReg1enablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldReg1enableboMask) != 0
}

// SetReg1enablebo Enables the brownout detection.Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2clrType) SetReg1enablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2clrFieldReg1enableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2clrFieldReg1enableboMask)
	}
}

const (
	RegisterMisc2clrFieldReg1okShift = 14
	RegisterMisc2clrFieldReg1okMask  = 0x4000
)

// GetReg1ok GPU/VPU supply Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2clrType) GetReg1ok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldReg1okMask) != 0
}

type RegisterMisc2clrFieldAudio_div_lsbEnumType bool

const (
	// RegisterMisc2clrFieldAudiodivlsbEnumAudio_div_lsb_0 divide by 1 (Default)
	RegisterMisc2clrFieldAudiodivlsbEnumAudio_div_lsb_0 RegisterMisc2clrFieldAudio_div_lsbEnumType = false

	// RegisterMisc2clrFieldAudiodivlsbEnumAudio_div_lsb_1 divide by 2
	RegisterMisc2clrFieldAudiodivlsbEnumAudio_div_lsb_1 RegisterMisc2clrFieldAudio_div_lsbEnumType = true

	RegisterMisc2clrFieldAudiodivlsbShift = 15
	RegisterMisc2clrFieldAudiodivlsbMask  = 0x8000
)

// GetAudiodivlsb LSB of Post-divider for Audio PLL
func (r *RegisterMisc2clrType) GetAudiodivlsb() RegisterMisc2clrFieldAudio_div_lsbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldAudiodivlsbMask) != 0
}

// SetAudiodivlsb LSB of Post-divider for Audio PLL
func (r *RegisterMisc2clrType) SetAudiodivlsb(value RegisterMisc2clrFieldAudio_div_lsbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2clrFieldAudiodivlsbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2clrFieldAudiodivlsbMask)
	}
}

type RegisterMisc2clrFieldReg2_bo_offsetEnumType uint8

const (
	// RegisterMisc2clrFieldReg2booffsetEnumReg2_bo_offset_4 Brownout offset = 0.100V
	RegisterMisc2clrFieldReg2booffsetEnumReg2_bo_offset_4 RegisterMisc2clrFieldReg2_bo_offsetEnumType = 0x4

	// RegisterMisc2clrFieldReg2booffsetEnumReg2_bo_offset_7 Brownout offset = 0.175V
	RegisterMisc2clrFieldReg2booffsetEnumReg2_bo_offset_7 RegisterMisc2clrFieldReg2_bo_offsetEnumType = 0x7

	RegisterMisc2clrFieldReg2booffsetShift = 16
	RegisterMisc2clrFieldReg2booffsetMask  = 0x70000
)

// GetReg2booffset This field defines the brown out voltage offset for the xPU power domain
func (r *RegisterMisc2clrType) GetReg2booffset() RegisterMisc2clrFieldReg2_bo_offsetEnumType {
	return RegisterMisc2clrFieldReg2_bo_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldReg2booffsetMask) >> RegisterMisc2clrFieldReg2booffsetShift)
}

const (
	RegisterMisc2clrFieldReg2bostatusShift = 19
	RegisterMisc2clrFieldReg2bostatusMask  = 0x80000
)

// GetReg2bostatus Reg2 brownout status bit.Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2clrType) GetReg2bostatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldReg2bostatusMask) != 0
}

const (
	RegisterMisc2clrFieldReg2enableboShift = 21
	RegisterMisc2clrFieldReg2enableboMask  = 0x200000
)

// GetReg2enablebo Enables the brownout detection.Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2clrType) GetReg2enablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldReg2enableboMask) != 0
}

// SetReg2enablebo Enables the brownout detection.Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2clrType) SetReg2enablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2clrFieldReg2enableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2clrFieldReg2enableboMask)
	}
}

const (
	RegisterMisc2clrFieldReg2okShift = 22
	RegisterMisc2clrFieldReg2okMask  = 0x400000
)

// GetReg2ok Signals that the voltage is above the brownout level for the SOC supply
func (r *RegisterMisc2clrType) GetReg2ok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldReg2okMask) != 0
}

type RegisterMisc2clrFieldAudio_div_msbEnumType bool

const (
	// RegisterMisc2clrFieldAudiodivmsbEnumAudio_div_msb_0 divide by 1 (Default)
	RegisterMisc2clrFieldAudiodivmsbEnumAudio_div_msb_0 RegisterMisc2clrFieldAudio_div_msbEnumType = false

	// RegisterMisc2clrFieldAudiodivmsbEnumAudio_div_msb_1 divide by 2
	RegisterMisc2clrFieldAudiodivmsbEnumAudio_div_msb_1 RegisterMisc2clrFieldAudio_div_msbEnumType = true

	RegisterMisc2clrFieldAudiodivmsbShift = 23
	RegisterMisc2clrFieldAudiodivmsbMask  = 0x800000
)

// GetAudiodivmsb MSB of Post-divider for Audio PLL
func (r *RegisterMisc2clrType) GetAudiodivmsb() RegisterMisc2clrFieldAudio_div_msbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldAudiodivmsbMask) != 0
}

// SetAudiodivmsb MSB of Post-divider for Audio PLL
func (r *RegisterMisc2clrType) SetAudiodivmsb(value RegisterMisc2clrFieldAudio_div_msbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2clrFieldAudiodivmsbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2clrFieldAudiodivmsbMask)
	}
}

type RegisterMisc2clrFieldReg0_step_timeEnumType uint8

const (
	// RegisterMisc2clrFieldReg0steptimeEnum64_clocks 64
	RegisterMisc2clrFieldReg0steptimeEnum64_clocks RegisterMisc2clrFieldReg0_step_timeEnumType = 0x0

	// RegisterMisc2clrFieldReg0steptimeEnum128_clocks 128
	RegisterMisc2clrFieldReg0steptimeEnum128_clocks RegisterMisc2clrFieldReg0_step_timeEnumType = 0x1

	// RegisterMisc2clrFieldReg0steptimeEnum256_clocks 256
	RegisterMisc2clrFieldReg0steptimeEnum256_clocks RegisterMisc2clrFieldReg0_step_timeEnumType = 0x2

	// RegisterMisc2clrFieldReg0steptimeEnum512_clocks 512
	RegisterMisc2clrFieldReg0steptimeEnum512_clocks RegisterMisc2clrFieldReg0_step_timeEnumType = 0x3

	RegisterMisc2clrFieldReg0steptimeShift = 24
	RegisterMisc2clrFieldReg0steptimeMask  = 0x3000000
)

// GetReg0steptime Number of clock periods (24MHz clock).Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2clrType) GetReg0steptime() RegisterMisc2clrFieldReg0_step_timeEnumType {
	return RegisterMisc2clrFieldReg0_step_timeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldReg0steptimeMask) >> RegisterMisc2clrFieldReg0steptimeShift)
}

// SetReg0steptime Number of clock periods (24MHz clock).Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2clrType) SetReg0steptime(value RegisterMisc2clrFieldReg0_step_timeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc2clrFieldReg0steptimeMask)|(uint32(value)<<RegisterMisc2clrFieldReg0steptimeShift))
}

type RegisterMisc2clrFieldReg1_step_timeEnumType uint8

const (
	// RegisterMisc2clrFieldReg1steptimeEnum64_clocks 64
	RegisterMisc2clrFieldReg1steptimeEnum64_clocks RegisterMisc2clrFieldReg1_step_timeEnumType = 0x0

	// RegisterMisc2clrFieldReg1steptimeEnum128_clocks 128
	RegisterMisc2clrFieldReg1steptimeEnum128_clocks RegisterMisc2clrFieldReg1_step_timeEnumType = 0x1

	// RegisterMisc2clrFieldReg1steptimeEnum256_clocks 256
	RegisterMisc2clrFieldReg1steptimeEnum256_clocks RegisterMisc2clrFieldReg1_step_timeEnumType = 0x2

	// RegisterMisc2clrFieldReg1steptimeEnum512_clocks 512
	RegisterMisc2clrFieldReg1steptimeEnum512_clocks RegisterMisc2clrFieldReg1_step_timeEnumType = 0x3

	RegisterMisc2clrFieldReg1steptimeShift = 26
	RegisterMisc2clrFieldReg1steptimeMask  = 0xc000000
)

// GetReg1steptime Number of clock periods (24MHz clock).Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2clrType) GetReg1steptime() RegisterMisc2clrFieldReg1_step_timeEnumType {
	return RegisterMisc2clrFieldReg1_step_timeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldReg1steptimeMask) >> RegisterMisc2clrFieldReg1steptimeShift)
}

// SetReg1steptime Number of clock periods (24MHz clock).Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2clrType) SetReg1steptime(value RegisterMisc2clrFieldReg1_step_timeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc2clrFieldReg1steptimeMask)|(uint32(value)<<RegisterMisc2clrFieldReg1steptimeShift))
}

type RegisterMisc2clrFieldReg2_step_timeEnumType uint8

const (
	// RegisterMisc2clrFieldReg2steptimeEnum64_clocks 64
	RegisterMisc2clrFieldReg2steptimeEnum64_clocks RegisterMisc2clrFieldReg2_step_timeEnumType = 0x0

	// RegisterMisc2clrFieldReg2steptimeEnum128_clocks 128
	RegisterMisc2clrFieldReg2steptimeEnum128_clocks RegisterMisc2clrFieldReg2_step_timeEnumType = 0x1

	// RegisterMisc2clrFieldReg2steptimeEnum256_clocks 256
	RegisterMisc2clrFieldReg2steptimeEnum256_clocks RegisterMisc2clrFieldReg2_step_timeEnumType = 0x2

	// RegisterMisc2clrFieldReg2steptimeEnum512_clocks 512
	RegisterMisc2clrFieldReg2steptimeEnum512_clocks RegisterMisc2clrFieldReg2_step_timeEnumType = 0x3

	RegisterMisc2clrFieldReg2steptimeShift = 28
	RegisterMisc2clrFieldReg2steptimeMask  = 0x30000000
)

// GetReg2steptime Number of clock periods (24MHz clock).Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2clrType) GetReg2steptime() RegisterMisc2clrFieldReg2_step_timeEnumType {
	return RegisterMisc2clrFieldReg2_step_timeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldReg2steptimeMask) >> RegisterMisc2clrFieldReg2steptimeShift)
}

// SetReg2steptime Number of clock periods (24MHz clock).Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2clrType) SetReg2steptime(value RegisterMisc2clrFieldReg2_step_timeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc2clrFieldReg2steptimeMask)|(uint32(value)<<RegisterMisc2clrFieldReg2steptimeShift))
}

type RegisterMisc2clrFieldVideo_divEnumType uint8

const (
	// RegisterMisc2clrFieldVideodivEnumVideo_div_0 divide by 1 (Default)
	RegisterMisc2clrFieldVideodivEnumVideo_div_0 RegisterMisc2clrFieldVideo_divEnumType = 0x0

	// RegisterMisc2clrFieldVideodivEnumVideo_div_1 divide by 2
	RegisterMisc2clrFieldVideodivEnumVideo_div_1 RegisterMisc2clrFieldVideo_divEnumType = 0x1

	// RegisterMisc2clrFieldVideodivEnumVideo_div_2 divide by 1
	RegisterMisc2clrFieldVideodivEnumVideo_div_2 RegisterMisc2clrFieldVideo_divEnumType = 0x2

	// RegisterMisc2clrFieldVideodivEnumVideo_div_3 divide by 4
	RegisterMisc2clrFieldVideodivEnumVideo_div_3 RegisterMisc2clrFieldVideo_divEnumType = 0x3

	RegisterMisc2clrFieldVideodivShift = 30
	RegisterMisc2clrFieldVideodivMask  = 0xc0000000
)

// GetVideodiv Post-divider for video
func (r *RegisterMisc2clrType) GetVideodiv() RegisterMisc2clrFieldVideo_divEnumType {
	return RegisterMisc2clrFieldVideo_divEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2clrFieldVideodivMask) >> RegisterMisc2clrFieldVideodivShift)
}

// SetVideodiv Post-divider for video
func (r *RegisterMisc2clrType) SetVideodiv(value RegisterMisc2clrFieldVideo_divEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc2clrFieldVideodivMask)|(uint32(value)<<RegisterMisc2clrFieldVideodivShift))
}

// RegisterMisc2togType Miscellaneous Register 2
type RegisterMisc2togType uint32

func (r *RegisterMisc2togType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMisc2togType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMisc2togType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMisc2togType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMisc2togType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterMisc2togFieldReg0_bo_offsetEnumType uint8

const (
	// RegisterMisc2togFieldReg0booffsetEnumReg0_bo_offset_4 Brownout offset = 0.100V
	RegisterMisc2togFieldReg0booffsetEnumReg0_bo_offset_4 RegisterMisc2togFieldReg0_bo_offsetEnumType = 0x4

	// RegisterMisc2togFieldReg0booffsetEnumReg0_bo_offset_7 Brownout offset = 0.175V
	RegisterMisc2togFieldReg0booffsetEnumReg0_bo_offset_7 RegisterMisc2togFieldReg0_bo_offsetEnumType = 0x7

	RegisterMisc2togFieldReg0booffsetShift = 0
	RegisterMisc2togFieldReg0booffsetMask  = 0x7
)

// GetReg0booffset This field defines the brown out voltage offset for the CORE power domain
func (r *RegisterMisc2togType) GetReg0booffset() RegisterMisc2togFieldReg0_bo_offsetEnumType {
	return RegisterMisc2togFieldReg0_bo_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldReg0booffsetMask) >> RegisterMisc2togFieldReg0booffsetShift)
}

type RegisterMisc2togFieldReg0_bo_statusEnumType bool

const (
	// RegisterMisc2togFieldReg0bostatusEnumReg0_bo_status_1 Brownout, supply is below target minus brownout offset.
	RegisterMisc2togFieldReg0bostatusEnumReg0_bo_status_1 RegisterMisc2togFieldReg0_bo_statusEnumType = true

	RegisterMisc2togFieldReg0bostatusShift = 3
	RegisterMisc2togFieldReg0bostatusMask  = 0x8
)

// GetReg0bostatus Reg0 brownout status bit.Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2togType) GetReg0bostatus() RegisterMisc2togFieldReg0_bo_statusEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldReg0bostatusMask) != 0
}

const (
	RegisterMisc2togFieldReg0enableboShift = 5
	RegisterMisc2togFieldReg0enableboMask  = 0x20
)

// GetReg0enablebo Enables the brownout detection.Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2togType) GetReg0enablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldReg0enableboMask) != 0
}

// SetReg0enablebo Enables the brownout detection.Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2togType) SetReg0enablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2togFieldReg0enableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2togFieldReg0enableboMask)
	}
}

const (
	RegisterMisc2togFieldReg0okShift = 6
	RegisterMisc2togFieldReg0okMask  = 0x40
)

// GetReg0ok ARM supply Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2togType) GetReg0ok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldReg0okMask) != 0
}

type RegisterMisc2togFieldPll3_disableEnumType bool

const (
	// RegisterMisc2togFieldPll3disableEnumPll3_disable_0 PLL3 is being used by peripherals and is enabled when SoC is not in any low power mode
	RegisterMisc2togFieldPll3disableEnumPll3_disable_0 RegisterMisc2togFieldPll3_disableEnumType = false

	// RegisterMisc2togFieldPll3disableEnumPll3_disable_1 PLL3 can be disabled when the SoC is not in any low power mode
	RegisterMisc2togFieldPll3disableEnumPll3_disable_1 RegisterMisc2togFieldPll3_disableEnumType = true

	RegisterMisc2togFieldPll3disableShift = 7
	RegisterMisc2togFieldPll3disableMask  = 0x80
)

// GetPll3disable When USB is in low power suspend mode this Control bit is used to indicate if other system peripherals require the USB PLL3 clock when the SoC is not in low power mode
func (r *RegisterMisc2togType) GetPll3disable() RegisterMisc2togFieldPll3_disableEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldPll3disableMask) != 0
}

// SetPll3disable When USB is in low power suspend mode this Control bit is used to indicate if other system peripherals require the USB PLL3 clock when the SoC is not in low power mode
func (r *RegisterMisc2togType) SetPll3disable(value RegisterMisc2togFieldPll3_disableEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2togFieldPll3disableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2togFieldPll3disableMask)
	}
}

type RegisterMisc2togFieldReg1_bo_offsetEnumType uint8

const (
	// RegisterMisc2togFieldReg1booffsetEnumReg1_bo_offset_4 Brownout offset = 0.100V
	RegisterMisc2togFieldReg1booffsetEnumReg1_bo_offset_4 RegisterMisc2togFieldReg1_bo_offsetEnumType = 0x4

	// RegisterMisc2togFieldReg1booffsetEnumReg1_bo_offset_7 Brownout offset = 0.175V
	RegisterMisc2togFieldReg1booffsetEnumReg1_bo_offset_7 RegisterMisc2togFieldReg1_bo_offsetEnumType = 0x7

	RegisterMisc2togFieldReg1booffsetShift = 8
	RegisterMisc2togFieldReg1booffsetMask  = 0x700
)

// GetReg1booffset This field defines the brown out voltage offset for the xPU power domain
func (r *RegisterMisc2togType) GetReg1booffset() RegisterMisc2togFieldReg1_bo_offsetEnumType {
	return RegisterMisc2togFieldReg1_bo_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldReg1booffsetMask) >> RegisterMisc2togFieldReg1booffsetShift)
}

type RegisterMisc2togFieldReg1_bo_statusEnumType bool

const (
	// RegisterMisc2togFieldReg1bostatusEnumReg1_bo_status_1 Brownout, supply is below target minus brownout offset.
	RegisterMisc2togFieldReg1bostatusEnumReg1_bo_status_1 RegisterMisc2togFieldReg1_bo_statusEnumType = true

	RegisterMisc2togFieldReg1bostatusShift = 11
	RegisterMisc2togFieldReg1bostatusMask  = 0x800
)

// GetReg1bostatus Reg1 brownout status bit. Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2togType) GetReg1bostatus() RegisterMisc2togFieldReg1_bo_statusEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldReg1bostatusMask) != 0
}

const (
	RegisterMisc2togFieldReg1enableboShift = 13
	RegisterMisc2togFieldReg1enableboMask  = 0x2000
)

// GetReg1enablebo Enables the brownout detection.Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2togType) GetReg1enablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldReg1enableboMask) != 0
}

// SetReg1enablebo Enables the brownout detection.Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2togType) SetReg1enablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2togFieldReg1enableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2togFieldReg1enableboMask)
	}
}

const (
	RegisterMisc2togFieldReg1okShift = 14
	RegisterMisc2togFieldReg1okMask  = 0x4000
)

// GetReg1ok GPU/VPU supply Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2togType) GetReg1ok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldReg1okMask) != 0
}

type RegisterMisc2togFieldAudio_div_lsbEnumType bool

const (
	// RegisterMisc2togFieldAudiodivlsbEnumAudio_div_lsb_0 divide by 1 (Default)
	RegisterMisc2togFieldAudiodivlsbEnumAudio_div_lsb_0 RegisterMisc2togFieldAudio_div_lsbEnumType = false

	// RegisterMisc2togFieldAudiodivlsbEnumAudio_div_lsb_1 divide by 2
	RegisterMisc2togFieldAudiodivlsbEnumAudio_div_lsb_1 RegisterMisc2togFieldAudio_div_lsbEnumType = true

	RegisterMisc2togFieldAudiodivlsbShift = 15
	RegisterMisc2togFieldAudiodivlsbMask  = 0x8000
)

// GetAudiodivlsb LSB of Post-divider for Audio PLL
func (r *RegisterMisc2togType) GetAudiodivlsb() RegisterMisc2togFieldAudio_div_lsbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldAudiodivlsbMask) != 0
}

// SetAudiodivlsb LSB of Post-divider for Audio PLL
func (r *RegisterMisc2togType) SetAudiodivlsb(value RegisterMisc2togFieldAudio_div_lsbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2togFieldAudiodivlsbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2togFieldAudiodivlsbMask)
	}
}

type RegisterMisc2togFieldReg2_bo_offsetEnumType uint8

const (
	// RegisterMisc2togFieldReg2booffsetEnumReg2_bo_offset_4 Brownout offset = 0.100V
	RegisterMisc2togFieldReg2booffsetEnumReg2_bo_offset_4 RegisterMisc2togFieldReg2_bo_offsetEnumType = 0x4

	// RegisterMisc2togFieldReg2booffsetEnumReg2_bo_offset_7 Brownout offset = 0.175V
	RegisterMisc2togFieldReg2booffsetEnumReg2_bo_offset_7 RegisterMisc2togFieldReg2_bo_offsetEnumType = 0x7

	RegisterMisc2togFieldReg2booffsetShift = 16
	RegisterMisc2togFieldReg2booffsetMask  = 0x70000
)

// GetReg2booffset This field defines the brown out voltage offset for the xPU power domain
func (r *RegisterMisc2togType) GetReg2booffset() RegisterMisc2togFieldReg2_bo_offsetEnumType {
	return RegisterMisc2togFieldReg2_bo_offsetEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldReg2booffsetMask) >> RegisterMisc2togFieldReg2booffsetShift)
}

const (
	RegisterMisc2togFieldReg2bostatusShift = 19
	RegisterMisc2togFieldReg2bostatusMask  = 0x80000
)

// GetReg2bostatus Reg2 brownout status bit.Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2togType) GetReg2bostatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldReg2bostatusMask) != 0
}

const (
	RegisterMisc2togFieldReg2enableboShift = 21
	RegisterMisc2togFieldReg2enableboMask  = 0x200000
)

// GetReg2enablebo Enables the brownout detection.Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2togType) GetReg2enablebo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldReg2enableboMask) != 0
}

// SetReg2enablebo Enables the brownout detection.Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2togType) SetReg2enablebo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2togFieldReg2enableboMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2togFieldReg2enableboMask)
	}
}

const (
	RegisterMisc2togFieldReg2okShift = 22
	RegisterMisc2togFieldReg2okMask  = 0x400000
)

// GetReg2ok Signals that the voltage is above the brownout level for the SOC supply
func (r *RegisterMisc2togType) GetReg2ok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldReg2okMask) != 0
}

type RegisterMisc2togFieldAudio_div_msbEnumType bool

const (
	// RegisterMisc2togFieldAudiodivmsbEnumAudio_div_msb_0 divide by 1 (Default)
	RegisterMisc2togFieldAudiodivmsbEnumAudio_div_msb_0 RegisterMisc2togFieldAudio_div_msbEnumType = false

	// RegisterMisc2togFieldAudiodivmsbEnumAudio_div_msb_1 divide by 2
	RegisterMisc2togFieldAudiodivmsbEnumAudio_div_msb_1 RegisterMisc2togFieldAudio_div_msbEnumType = true

	RegisterMisc2togFieldAudiodivmsbShift = 23
	RegisterMisc2togFieldAudiodivmsbMask  = 0x800000
)

// GetAudiodivmsb MSB of Post-divider for Audio PLL
func (r *RegisterMisc2togType) GetAudiodivmsb() RegisterMisc2togFieldAudio_div_msbEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldAudiodivmsbMask) != 0
}

// SetAudiodivmsb MSB of Post-divider for Audio PLL
func (r *RegisterMisc2togType) SetAudiodivmsb(value RegisterMisc2togFieldAudio_div_msbEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc2togFieldAudiodivmsbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc2togFieldAudiodivmsbMask)
	}
}

type RegisterMisc2togFieldReg0_step_timeEnumType uint8

const (
	// RegisterMisc2togFieldReg0steptimeEnum64_clocks 64
	RegisterMisc2togFieldReg0steptimeEnum64_clocks RegisterMisc2togFieldReg0_step_timeEnumType = 0x0

	// RegisterMisc2togFieldReg0steptimeEnum128_clocks 128
	RegisterMisc2togFieldReg0steptimeEnum128_clocks RegisterMisc2togFieldReg0_step_timeEnumType = 0x1

	// RegisterMisc2togFieldReg0steptimeEnum256_clocks 256
	RegisterMisc2togFieldReg0steptimeEnum256_clocks RegisterMisc2togFieldReg0_step_timeEnumType = 0x2

	// RegisterMisc2togFieldReg0steptimeEnum512_clocks 512
	RegisterMisc2togFieldReg0steptimeEnum512_clocks RegisterMisc2togFieldReg0_step_timeEnumType = 0x3

	RegisterMisc2togFieldReg0steptimeShift = 24
	RegisterMisc2togFieldReg0steptimeMask  = 0x3000000
)

// GetReg0steptime Number of clock periods (24MHz clock).Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2togType) GetReg0steptime() RegisterMisc2togFieldReg0_step_timeEnumType {
	return RegisterMisc2togFieldReg0_step_timeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldReg0steptimeMask) >> RegisterMisc2togFieldReg0steptimeShift)
}

// SetReg0steptime Number of clock periods (24MHz clock).Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2togType) SetReg0steptime(value RegisterMisc2togFieldReg0_step_timeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc2togFieldReg0steptimeMask)|(uint32(value)<<RegisterMisc2togFieldReg0steptimeShift))
}

type RegisterMisc2togFieldReg1_step_timeEnumType uint8

const (
	// RegisterMisc2togFieldReg1steptimeEnum64_clocks 64
	RegisterMisc2togFieldReg1steptimeEnum64_clocks RegisterMisc2togFieldReg1_step_timeEnumType = 0x0

	// RegisterMisc2togFieldReg1steptimeEnum128_clocks 128
	RegisterMisc2togFieldReg1steptimeEnum128_clocks RegisterMisc2togFieldReg1_step_timeEnumType = 0x1

	// RegisterMisc2togFieldReg1steptimeEnum256_clocks 256
	RegisterMisc2togFieldReg1steptimeEnum256_clocks RegisterMisc2togFieldReg1_step_timeEnumType = 0x2

	// RegisterMisc2togFieldReg1steptimeEnum512_clocks 512
	RegisterMisc2togFieldReg1steptimeEnum512_clocks RegisterMisc2togFieldReg1_step_timeEnumType = 0x3

	RegisterMisc2togFieldReg1steptimeShift = 26
	RegisterMisc2togFieldReg1steptimeMask  = 0xc000000
)

// GetReg1steptime Number of clock periods (24MHz clock).Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2togType) GetReg1steptime() RegisterMisc2togFieldReg1_step_timeEnumType {
	return RegisterMisc2togFieldReg1_step_timeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldReg1steptimeMask) >> RegisterMisc2togFieldReg1steptimeShift)
}

// SetReg1steptime Number of clock periods (24MHz clock).Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2togType) SetReg1steptime(value RegisterMisc2togFieldReg1_step_timeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc2togFieldReg1steptimeMask)|(uint32(value)<<RegisterMisc2togFieldReg1steptimeShift))
}

type RegisterMisc2togFieldReg2_step_timeEnumType uint8

const (
	// RegisterMisc2togFieldReg2steptimeEnum64_clocks 64
	RegisterMisc2togFieldReg2steptimeEnum64_clocks RegisterMisc2togFieldReg2_step_timeEnumType = 0x0

	// RegisterMisc2togFieldReg2steptimeEnum128_clocks 128
	RegisterMisc2togFieldReg2steptimeEnum128_clocks RegisterMisc2togFieldReg2_step_timeEnumType = 0x1

	// RegisterMisc2togFieldReg2steptimeEnum256_clocks 256
	RegisterMisc2togFieldReg2steptimeEnum256_clocks RegisterMisc2togFieldReg2_step_timeEnumType = 0x2

	// RegisterMisc2togFieldReg2steptimeEnum512_clocks 512
	RegisterMisc2togFieldReg2steptimeEnum512_clocks RegisterMisc2togFieldReg2_step_timeEnumType = 0x3

	RegisterMisc2togFieldReg2steptimeShift = 28
	RegisterMisc2togFieldReg2steptimeMask  = 0x30000000
)

// GetReg2steptime Number of clock periods (24MHz clock).Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2togType) GetReg2steptime() RegisterMisc2togFieldReg2_step_timeEnumType {
	return RegisterMisc2togFieldReg2_step_timeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldReg2steptimeMask) >> RegisterMisc2togFieldReg2steptimeShift)
}

// SetReg2steptime Number of clock periods (24MHz clock).Not related to CCM. See Power Management Unit (PMU)
func (r *RegisterMisc2togType) SetReg2steptime(value RegisterMisc2togFieldReg2_step_timeEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc2togFieldReg2steptimeMask)|(uint32(value)<<RegisterMisc2togFieldReg2steptimeShift))
}

type RegisterMisc2togFieldVideo_divEnumType uint8

const (
	// RegisterMisc2togFieldVideodivEnumVideo_div_0 divide by 1 (Default)
	RegisterMisc2togFieldVideodivEnumVideo_div_0 RegisterMisc2togFieldVideo_divEnumType = 0x0

	// RegisterMisc2togFieldVideodivEnumVideo_div_1 divide by 2
	RegisterMisc2togFieldVideodivEnumVideo_div_1 RegisterMisc2togFieldVideo_divEnumType = 0x1

	// RegisterMisc2togFieldVideodivEnumVideo_div_2 divide by 1
	RegisterMisc2togFieldVideodivEnumVideo_div_2 RegisterMisc2togFieldVideo_divEnumType = 0x2

	// RegisterMisc2togFieldVideodivEnumVideo_div_3 divide by 4
	RegisterMisc2togFieldVideodivEnumVideo_div_3 RegisterMisc2togFieldVideo_divEnumType = 0x3

	RegisterMisc2togFieldVideodivShift = 30
	RegisterMisc2togFieldVideodivMask  = 0xc0000000
)

// GetVideodiv Post-divider for video
func (r *RegisterMisc2togType) GetVideodiv() RegisterMisc2togFieldVideo_divEnumType {
	return RegisterMisc2togFieldVideo_divEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc2togFieldVideodivMask) >> RegisterMisc2togFieldVideodivShift)
}

// SetVideodiv Post-divider for video
func (r *RegisterMisc2togType) SetVideodiv(value RegisterMisc2togFieldVideo_divEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc2togFieldVideodivMask)|(uint32(value)<<RegisterMisc2togFieldVideodivShift))
}
