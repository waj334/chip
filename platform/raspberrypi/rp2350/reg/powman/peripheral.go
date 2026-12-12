//go:build rp2350 || rp2350_riscv

package powman

import (
	"unsafe"
	"volatile"
)

var (
	Powman = (*_powman)(unsafe.Pointer(uintptr(0x40100000)))
)

type _powman struct {
	Badpasswd        RegisterBadpasswdType
	Vregctrl         RegisterVregctrlType
	Vregsts          RegisterVregstsType
	Vreg             RegisterVregType
	Vreglpentry      RegisterVreglpentryType
	Vreglpexit       RegisterVreglpexitType
	Bodctrl          RegisterBodctrlType
	Bod              RegisterBodType
	Bodlpentry       RegisterBodlpentryType
	Bodlpexit        RegisterBodlpexitType
	Lposc            RegisterLposcType
	Chipreset        RegisterChipresetType
	Wdsel            RegisterWdselType
	Seqcfg           RegisterSeqcfgType
	State            RegisterStateType
	Powfastdiv       RegisterPowfastdivType
	Powdelay         RegisterPowdelayType
	Extctrl0         RegisterExtctrl0Type
	Extctrl1         RegisterExtctrl1Type
	Exttimeref       RegisterExttimerefType
	Lposcfreqkhzint  RegisterLposcfreqkhzintType
	Lposcfreqkhzfrac RegisterLposcfreqkhzfracType
	Xoscfreqkhzint   RegisterXoscfreqkhzintType
	Xoscfreqkhzfrac  RegisterXoscfreqkhzfracType
	Settime63to48    RegisterSettime63to48Type
	Settime47to32    RegisterSettime47to32Type
	Settime31to16    RegisterSettime31to16Type
	Settime15to0     RegisterSettime15to0Type
	Readtimeupper    RegisterReadtimeupperType
	Readtimelower    RegisterReadtimelowerType
	Alarmtime63to48  RegisterAlarmtime63to48Type
	Alarmtime47to32  RegisterAlarmtime47to32Type
	Alarmtime31to16  RegisterAlarmtime31to16Type
	Alarmtime15to0   RegisterAlarmtime15to0Type
	Timer            RegisterTimerType
	Pwrup0           RegisterPwrup0Type
	Pwrup1           RegisterPwrup1Type
	Pwrup2           RegisterPwrup2Type
	Pwrup3           RegisterPwrup3Type
	Currentpwrupreq  RegisterCurrentpwrupreqType
	Lastswcorepwrup  RegisterLastswcorepwrupType
	Dbgpwrcfg        RegisterDbgpwrcfgType
	Bootdis          RegisterBootdisType
	Dbgconfig        RegisterDbgconfigType
	Scratch0         RegisterScratch0Type
	Scratch1         RegisterScratch1Type
	Scratch2         RegisterScratch2Type
	Scratch3         RegisterScratch3Type
	Scratch4         RegisterScratch4Type
	Scratch5         RegisterScratch5Type
	Scratch6         RegisterScratch6Type
	Scratch7         RegisterScratch7Type
	Boot0            RegisterBoot0Type
	Boot1            RegisterBoot1Type
	Boot2            RegisterBoot2Type
	Boot3            RegisterBoot3Type
	Intr             RegisterIntrType
	Inte             RegisterInteType
	Intf             RegisterIntfType
	Ints             RegisterIntsType
}

// RegisterBadpasswdType Indicates a bad password has been used
type RegisterBadpasswdType uint32

func (r *RegisterBadpasswdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBadpasswdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterBadpasswdType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterBadpasswdType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterBadpasswdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBadpasswdFieldBadpasswdShift = 0
	RegisterBadpasswdFieldBadpasswdMask  = 0x1
)

func (r *RegisterBadpasswdType) GetBadpasswd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBadpasswdFieldBadpasswdMask) != 0
}

// ClearBadpasswd clears the field, leaving the other action fields of the register as they are.
func (r *RegisterBadpasswdType) ClearBadpasswd() {
	volatile.StoreUint32((*uint32)(r), RegisterBadpasswdFieldBadpasswdMask)
}

// RegisterVregctrlType Voltage Regulator Control
type RegisterVregctrlType uint32

func (r *RegisterVregctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterVregctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterVregctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterVregctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterVregctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterVregctrlFieldHtthShift = 4
	RegisterVregctrlFieldHtthMask  = 0x70
)

// GetHtth high temperature protection threshold regulator power transistors are disabled when junction temperature exceeds threshold 000 - 100C 001 - 105C 010 - 110C 011 - 115C 100 - 120C 101 - 125C 110 - 135C 111 - 150C
func (r *RegisterVregctrlType) GetHtth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterVregctrlFieldHtthMask) >> RegisterVregctrlFieldHtthShift)
}

// SetHtth high temperature protection threshold regulator power transistors are disabled when junction temperature exceeds threshold 000 - 100C 001 - 105C 010 - 110C 011 - 115C 100 - 120C 101 - 125C 110 - 135C 111 - 150C
func (r *RegisterVregctrlType) SetHtth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterVregctrlFieldHtthMask)|(uint32(value)<<RegisterVregctrlFieldHtthShift))
}

const (
	RegisterVregctrlFieldDisablevoltagelimitShift = 8
	RegisterVregctrlFieldDisablevoltagelimitMask  = 0x100
)

// GetDisablevoltagelimit 0=not disabled, 1=enabled
func (r *RegisterVregctrlType) GetDisablevoltagelimit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVregctrlFieldDisablevoltagelimitMask) != 0
}

// SetDisablevoltagelimit 0=not disabled, 1=enabled
func (r *RegisterVregctrlType) SetDisablevoltagelimit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVregctrlFieldDisablevoltagelimitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVregctrlFieldDisablevoltagelimitMask)
	}
}

const (
	RegisterVregctrlFieldIsolateShift = 12
	RegisterVregctrlFieldIsolateMask  = 0x1000
)

// GetIsolate isolates the VREG control interface 0 - not isolated (default) 1 - isolated
func (r *RegisterVregctrlType) GetIsolate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVregctrlFieldIsolateMask) != 0
}

// SetIsolate isolates the VREG control interface 0 - not isolated (default) 1 - isolated
func (r *RegisterVregctrlType) SetIsolate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVregctrlFieldIsolateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVregctrlFieldIsolateMask)
	}
}

const (
	RegisterVregctrlFieldUnlockShift = 13
	RegisterVregctrlFieldUnlockMask  = 0x2000
)

// GetUnlock unlocks the VREG control interface after power up 0 - Locked (default) 1 - Unlocked It cannot be relocked when it is unlocked.
func (r *RegisterVregctrlType) GetUnlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVregctrlFieldUnlockMask) != 0
}

// SetUnlock unlocks the VREG control interface after power up 0 - Locked (default) 1 - Unlocked It cannot be relocked when it is unlocked.
func (r *RegisterVregctrlType) SetUnlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVregctrlFieldUnlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVregctrlFieldUnlockMask)
	}
}

const (
	RegisterVregctrlFieldRstnShift = 15
	RegisterVregctrlFieldRstnMask  = 0x8000
)

// GetRstn returns the regulator to its startup settings 0 - reset 1 - not reset (default)
func (r *RegisterVregctrlType) GetRstn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVregctrlFieldRstnMask) != 0
}

// SetRstn returns the regulator to its startup settings 0 - reset 1 - not reset (default)
func (r *RegisterVregctrlType) SetRstn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVregctrlFieldRstnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVregctrlFieldRstnMask)
	}
}

// RegisterVregstsType Voltage Regulator Status
type RegisterVregstsType uint32

func (r *RegisterVregstsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterVregstsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterVregstsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterVregstsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterVregstsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterVregstsFieldStartupShift = 0
	RegisterVregstsFieldStartupMask  = 0x1
)

// GetStartup startup status 0=startup complete, 1=starting up
func (r *RegisterVregstsType) GetStartup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVregstsFieldStartupMask) != 0
}

const (
	RegisterVregstsFieldVoutokShift = 4
	RegisterVregstsFieldVoutokMask  = 0x10
)

// GetVoutok output regulation status 0=not in regulation, 1=in regulation
func (r *RegisterVregstsType) GetVoutok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVregstsFieldVoutokMask) != 0
}

// RegisterVregType Voltage Regulator Settings
type RegisterVregType uint32

func (r *RegisterVregType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterVregType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterVregType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterVregType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterVregType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterVregFieldHizShift = 1
	RegisterVregFieldHizMask  = 0x2
)

// GetHiz high impedance mode select 0=not in high impedance mode, 1=in high impedance mode
func (r *RegisterVregType) GetHiz() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVregFieldHizMask) != 0
}

// SetHiz high impedance mode select 0=not in high impedance mode, 1=in high impedance mode
func (r *RegisterVregType) SetHiz(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVregFieldHizMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVregFieldHizMask)
	}
}

const (
	RegisterVregFieldVselShift = 4
	RegisterVregFieldVselMask  = 0x1f0
)

// GetVsel output voltage select the regulator output voltage is limited to 1.3V unless the voltage limit is disabled using the disable_voltage_limit field in the vreg_ctrl register 00000 - 0.55V 00001 - 0.60V 00010 - 0.65V 00011 - 0.70V 00100 - 0.75V 00101 - 0.80V 00110 - 0.85V 00111 - 0.90V 01000 - 0.95V 01001 - 1.00V 01010 - 1.05V 01011 - 1.10V (default) 01100 - 1.15V 01101 - 1.20V 01110 - 1.25V 01111 - 1.30V 10000 - 1.35V 10001 - 1.40V 10010 - 1.50V 10011 - 1.60V 10100 - 1.65V 10101 - 1.70V 10110 - 1.80V 10111 - 1.90V 11000 - 2.00V 11001 - 2.35V 11010 - 2.50V 11011 - 2.65V 11100 - 2.80V 11101 - 3.00V 11110 - 3.15V 11111 - 3.30V
func (r *RegisterVregType) GetVsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterVregFieldVselMask) >> RegisterVregFieldVselShift)
}

// SetVsel output voltage select the regulator output voltage is limited to 1.3V unless the voltage limit is disabled using the disable_voltage_limit field in the vreg_ctrl register 00000 - 0.55V 00001 - 0.60V 00010 - 0.65V 00011 - 0.70V 00100 - 0.75V 00101 - 0.80V 00110 - 0.85V 00111 - 0.90V 01000 - 0.95V 01001 - 1.00V 01010 - 1.05V 01011 - 1.10V (default) 01100 - 1.15V 01101 - 1.20V 01110 - 1.25V 01111 - 1.30V 10000 - 1.35V 10001 - 1.40V 10010 - 1.50V 10011 - 1.60V 10100 - 1.65V 10101 - 1.70V 10110 - 1.80V 10111 - 1.90V 11000 - 2.00V 11001 - 2.35V 11010 - 2.50V 11011 - 2.65V 11100 - 2.80V 11101 - 3.00V 11110 - 3.15V 11111 - 3.30V
func (r *RegisterVregType) SetVsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterVregFieldVselMask)|(uint32(value)<<RegisterVregFieldVselShift))
}

const (
	RegisterVregFieldUpdateinprogressShift = 15
	RegisterVregFieldUpdateinprogressMask  = 0x8000
)

// GetUpdateinprogress regulator state is being updated writes to the vreg register will be ignored when this field is set
func (r *RegisterVregType) GetUpdateinprogress() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVregFieldUpdateinprogressMask) != 0
}

// RegisterVreglpentryType Voltage Regulator Low Power Entry Settings
type RegisterVreglpentryType uint32

func (r *RegisterVreglpentryType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterVreglpentryType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterVreglpentryType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterVreglpentryType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterVreglpentryType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterVreglpentryFieldHizShift = 1
	RegisterVreglpentryFieldHizMask  = 0x2
)

// GetHiz high impedance mode select 0=not in high impedance mode, 1=in high impedance mode
func (r *RegisterVreglpentryType) GetHiz() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVreglpentryFieldHizMask) != 0
}

// SetHiz high impedance mode select 0=not in high impedance mode, 1=in high impedance mode
func (r *RegisterVreglpentryType) SetHiz(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVreglpentryFieldHizMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVreglpentryFieldHizMask)
	}
}

const (
	RegisterVreglpentryFieldModeShift = 2
	RegisterVreglpentryFieldModeMask  = 0x4
)

// GetMode selects either normal (switching) mode or low power (linear) mode low power mode can only be selected for output voltages up to 1.3V 0 = normal mode (switching) 1 = low power mode (linear)
func (r *RegisterVreglpentryType) GetMode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVreglpentryFieldModeMask) != 0
}

// SetMode selects either normal (switching) mode or low power (linear) mode low power mode can only be selected for output voltages up to 1.3V 0 = normal mode (switching) 1 = low power mode (linear)
func (r *RegisterVreglpentryType) SetMode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVreglpentryFieldModeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVreglpentryFieldModeMask)
	}
}

const (
	RegisterVreglpentryFieldVselShift = 4
	RegisterVreglpentryFieldVselMask  = 0x1f0
)

// GetVsel output voltage select the regulator output voltage is limited to 1.3V unless the voltage limit is disabled using the disable_voltage_limit field in the vreg_ctrl register 00000 - 0.55V 00001 - 0.60V 00010 - 0.65V 00011 - 0.70V 00100 - 0.75V 00101 - 0.80V 00110 - 0.85V 00111 - 0.90V 01000 - 0.95V 01001 - 1.00V 01010 - 1.05V 01011 - 1.10V (default) 01100 - 1.15V 01101 - 1.20V 01110 - 1.25V 01111 - 1.30V 10000 - 1.35V 10001 - 1.40V 10010 - 1.50V 10011 - 1.60V 10100 - 1.65V 10101 - 1.70V 10110 - 1.80V 10111 - 1.90V 11000 - 2.00V 11001 - 2.35V 11010 - 2.50V 11011 - 2.65V 11100 - 2.80V 11101 - 3.00V 11110 - 3.15V 11111 - 3.30V
func (r *RegisterVreglpentryType) GetVsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterVreglpentryFieldVselMask) >> RegisterVreglpentryFieldVselShift)
}

// SetVsel output voltage select the regulator output voltage is limited to 1.3V unless the voltage limit is disabled using the disable_voltage_limit field in the vreg_ctrl register 00000 - 0.55V 00001 - 0.60V 00010 - 0.65V 00011 - 0.70V 00100 - 0.75V 00101 - 0.80V 00110 - 0.85V 00111 - 0.90V 01000 - 0.95V 01001 - 1.00V 01010 - 1.05V 01011 - 1.10V (default) 01100 - 1.15V 01101 - 1.20V 01110 - 1.25V 01111 - 1.30V 10000 - 1.35V 10001 - 1.40V 10010 - 1.50V 10011 - 1.60V 10100 - 1.65V 10101 - 1.70V 10110 - 1.80V 10111 - 1.90V 11000 - 2.00V 11001 - 2.35V 11010 - 2.50V 11011 - 2.65V 11100 - 2.80V 11101 - 3.00V 11110 - 3.15V 11111 - 3.30V
func (r *RegisterVreglpentryType) SetVsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterVreglpentryFieldVselMask)|(uint32(value)<<RegisterVreglpentryFieldVselShift))
}

// RegisterVreglpexitType Voltage Regulator Low Power Exit Settings
type RegisterVreglpexitType uint32

func (r *RegisterVreglpexitType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterVreglpexitType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterVreglpexitType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterVreglpexitType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterVreglpexitType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterVreglpexitFieldHizShift = 1
	RegisterVreglpexitFieldHizMask  = 0x2
)

// GetHiz high impedance mode select 0=not in high impedance mode, 1=in high impedance mode
func (r *RegisterVreglpexitType) GetHiz() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVreglpexitFieldHizMask) != 0
}

// SetHiz high impedance mode select 0=not in high impedance mode, 1=in high impedance mode
func (r *RegisterVreglpexitType) SetHiz(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVreglpexitFieldHizMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVreglpexitFieldHizMask)
	}
}

const (
	RegisterVreglpexitFieldModeShift = 2
	RegisterVreglpexitFieldModeMask  = 0x4
)

// GetMode selects either normal (switching) mode or low power (linear) mode low power mode can only be selected for output voltages up to 1.3V 0 = normal mode (switching) 1 = low power mode (linear)
func (r *RegisterVreglpexitType) GetMode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterVreglpexitFieldModeMask) != 0
}

// SetMode selects either normal (switching) mode or low power (linear) mode low power mode can only be selected for output voltages up to 1.3V 0 = normal mode (switching) 1 = low power mode (linear)
func (r *RegisterVreglpexitType) SetMode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterVreglpexitFieldModeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterVreglpexitFieldModeMask)
	}
}

const (
	RegisterVreglpexitFieldVselShift = 4
	RegisterVreglpexitFieldVselMask  = 0x1f0
)

// GetVsel output voltage select the regulator output voltage is limited to 1.3V unless the voltage limit is disabled using the disable_voltage_limit field in the vreg_ctrl register 00000 - 0.55V 00001 - 0.60V 00010 - 0.65V 00011 - 0.70V 00100 - 0.75V 00101 - 0.80V 00110 - 0.85V 00111 - 0.90V 01000 - 0.95V 01001 - 1.00V 01010 - 1.05V 01011 - 1.10V (default) 01100 - 1.15V 01101 - 1.20V 01110 - 1.25V 01111 - 1.30V 10000 - 1.35V 10001 - 1.40V 10010 - 1.50V 10011 - 1.60V 10100 - 1.65V 10101 - 1.70V 10110 - 1.80V 10111 - 1.90V 11000 - 2.00V 11001 - 2.35V 11010 - 2.50V 11011 - 2.65V 11100 - 2.80V 11101 - 3.00V 11110 - 3.15V 11111 - 3.30V
func (r *RegisterVreglpexitType) GetVsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterVreglpexitFieldVselMask) >> RegisterVreglpexitFieldVselShift)
}

// SetVsel output voltage select the regulator output voltage is limited to 1.3V unless the voltage limit is disabled using the disable_voltage_limit field in the vreg_ctrl register 00000 - 0.55V 00001 - 0.60V 00010 - 0.65V 00011 - 0.70V 00100 - 0.75V 00101 - 0.80V 00110 - 0.85V 00111 - 0.90V 01000 - 0.95V 01001 - 1.00V 01010 - 1.05V 01011 - 1.10V (default) 01100 - 1.15V 01101 - 1.20V 01110 - 1.25V 01111 - 1.30V 10000 - 1.35V 10001 - 1.40V 10010 - 1.50V 10011 - 1.60V 10100 - 1.65V 10101 - 1.70V 10110 - 1.80V 10111 - 1.90V 11000 - 2.00V 11001 - 2.35V 11010 - 2.50V 11011 - 2.65V 11100 - 2.80V 11101 - 3.00V 11110 - 3.15V 11111 - 3.30V
func (r *RegisterVreglpexitType) SetVsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterVreglpexitFieldVselMask)|(uint32(value)<<RegisterVreglpexitFieldVselShift))
}

// RegisterBodctrlType Brown-out Detection Control
type RegisterBodctrlType uint32

func (r *RegisterBodctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBodctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBodctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBodctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBodctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBodctrlFieldIsolateShift = 12
	RegisterBodctrlFieldIsolateMask  = 0x1000
)

// GetIsolate isolates the brown-out detection control interface 0 - not isolated (default) 1 - isolated
func (r *RegisterBodctrlType) GetIsolate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBodctrlFieldIsolateMask) != 0
}

// SetIsolate isolates the brown-out detection control interface 0 - not isolated (default) 1 - isolated
func (r *RegisterBodctrlType) SetIsolate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBodctrlFieldIsolateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBodctrlFieldIsolateMask)
	}
}

// RegisterBodType Brown-out Detection Settings
type RegisterBodType uint32

func (r *RegisterBodType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBodType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBodType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBodType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBodType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBodFieldEnShift = 0
	RegisterBodFieldEnMask  = 0x1
)

// GetEn enable brown-out detection 0=not enabled, 1=enabled
func (r *RegisterBodType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBodFieldEnMask) != 0
}

// SetEn enable brown-out detection 0=not enabled, 1=enabled
func (r *RegisterBodType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBodFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBodFieldEnMask)
	}
}

const (
	RegisterBodFieldVselShift = 4
	RegisterBodFieldVselMask  = 0x1f0
)

// GetVsel threshold select 00000 - 0.473V 00001 - 0.516V 00010 - 0.559V 00011 - 0.602V 00100 - 0.645VS 00101 - 0.688V 00110 - 0.731V 00111 - 0.774V 01000 - 0.817V 01001 - 0.860V (default) 01010 - 0.903V 01011 - 0.946V 01100 - 0.989V 01101 - 1.032V 01110 - 1.075V 01111 - 1.118V 10000 - 1.161 10001 - 1.204V
func (r *RegisterBodType) GetVsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBodFieldVselMask) >> RegisterBodFieldVselShift)
}

// SetVsel threshold select 00000 - 0.473V 00001 - 0.516V 00010 - 0.559V 00011 - 0.602V 00100 - 0.645VS 00101 - 0.688V 00110 - 0.731V 00111 - 0.774V 01000 - 0.817V 01001 - 0.860V (default) 01010 - 0.903V 01011 - 0.946V 01100 - 0.989V 01101 - 1.032V 01110 - 1.075V 01111 - 1.118V 10000 - 1.161 10001 - 1.204V
func (r *RegisterBodType) SetVsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBodFieldVselMask)|(uint32(value)<<RegisterBodFieldVselShift))
}

// RegisterBodlpentryType Brown-out Detection Low Power Entry Settings
type RegisterBodlpentryType uint32

func (r *RegisterBodlpentryType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBodlpentryType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBodlpentryType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBodlpentryType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBodlpentryType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBodlpentryFieldEnShift = 0
	RegisterBodlpentryFieldEnMask  = 0x1
)

// GetEn enable brown-out detection 0=not enabled, 1=enabled
func (r *RegisterBodlpentryType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBodlpentryFieldEnMask) != 0
}

// SetEn enable brown-out detection 0=not enabled, 1=enabled
func (r *RegisterBodlpentryType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBodlpentryFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBodlpentryFieldEnMask)
	}
}

const (
	RegisterBodlpentryFieldVselShift = 4
	RegisterBodlpentryFieldVselMask  = 0x1f0
)

// GetVsel threshold select 00000 - 0.473V 00001 - 0.516V 00010 - 0.559V 00011 - 0.602V 00100 - 0.645VS 00101 - 0.688V 00110 - 0.731V 00111 - 0.774V 01000 - 0.817V 01001 - 0.860V (default) 01010 - 0.903V 01011 - 0.946V 01100 - 0.989V 01101 - 1.032V 01110 - 1.075V 01111 - 1.118V 10000 - 1.161 10001 - 1.204V
func (r *RegisterBodlpentryType) GetVsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBodlpentryFieldVselMask) >> RegisterBodlpentryFieldVselShift)
}

// SetVsel threshold select 00000 - 0.473V 00001 - 0.516V 00010 - 0.559V 00011 - 0.602V 00100 - 0.645VS 00101 - 0.688V 00110 - 0.731V 00111 - 0.774V 01000 - 0.817V 01001 - 0.860V (default) 01010 - 0.903V 01011 - 0.946V 01100 - 0.989V 01101 - 1.032V 01110 - 1.075V 01111 - 1.118V 10000 - 1.161 10001 - 1.204V
func (r *RegisterBodlpentryType) SetVsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBodlpentryFieldVselMask)|(uint32(value)<<RegisterBodlpentryFieldVselShift))
}

// RegisterBodlpexitType Brown-out Detection Low Power Exit Settings
type RegisterBodlpexitType uint32

func (r *RegisterBodlpexitType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBodlpexitType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBodlpexitType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBodlpexitType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBodlpexitType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBodlpexitFieldEnShift = 0
	RegisterBodlpexitFieldEnMask  = 0x1
)

// GetEn enable brown-out detection 0=not enabled, 1=enabled
func (r *RegisterBodlpexitType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBodlpexitFieldEnMask) != 0
}

// SetEn enable brown-out detection 0=not enabled, 1=enabled
func (r *RegisterBodlpexitType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBodlpexitFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBodlpexitFieldEnMask)
	}
}

const (
	RegisterBodlpexitFieldVselShift = 4
	RegisterBodlpexitFieldVselMask  = 0x1f0
)

// GetVsel threshold select 00000 - 0.473V 00001 - 0.516V 00010 - 0.559V 00011 - 0.602V 00100 - 0.645VS 00101 - 0.688V 00110 - 0.731V 00111 - 0.774V 01000 - 0.817V 01001 - 0.860V (default) 01010 - 0.903V 01011 - 0.946V 01100 - 0.989V 01101 - 1.032V 01110 - 1.075V 01111 - 1.118V 10000 - 1.161 10001 - 1.204V
func (r *RegisterBodlpexitType) GetVsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBodlpexitFieldVselMask) >> RegisterBodlpexitFieldVselShift)
}

// SetVsel threshold select 00000 - 0.473V 00001 - 0.516V 00010 - 0.559V 00011 - 0.602V 00100 - 0.645VS 00101 - 0.688V 00110 - 0.731V 00111 - 0.774V 01000 - 0.817V 01001 - 0.860V (default) 01010 - 0.903V 01011 - 0.946V 01100 - 0.989V 01101 - 1.032V 01110 - 1.075V 01111 - 1.118V 10000 - 1.161 10001 - 1.204V
func (r *RegisterBodlpexitType) SetVsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBodlpexitFieldVselMask)|(uint32(value)<<RegisterBodlpexitFieldVselShift))
}

// RegisterLposcType Low power oscillator control register.
type RegisterLposcType uint32

func (r *RegisterLposcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLposcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLposcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLposcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLposcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLposcFieldModeShift = 0
	RegisterLposcFieldModeMask  = 0x3
)

// GetMode This feature has been removed
func (r *RegisterLposcType) GetMode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLposcFieldModeMask) >> RegisterLposcFieldModeShift)
}

// SetMode This feature has been removed
func (r *RegisterLposcType) SetMode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLposcFieldModeMask)|(uint32(value)<<RegisterLposcFieldModeShift))
}

const (
	RegisterLposcFieldTrimShift = 4
	RegisterLposcFieldTrimMask  = 0x3f0
)

// GetTrim Frequency trim - the trim step is typically 1% of the reset frequency, but can be up to 3%
func (r *RegisterLposcType) GetTrim() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLposcFieldTrimMask) >> RegisterLposcFieldTrimShift)
}

// SetTrim Frequency trim - the trim step is typically 1% of the reset frequency, but can be up to 3%
func (r *RegisterLposcType) SetTrim(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLposcFieldTrimMask)|(uint32(value)<<RegisterLposcFieldTrimShift))
}

// RegisterChipresetType Chip reset control and status
type RegisterChipresetType uint32

func (r *RegisterChipresetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChipresetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterChipresetType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterChipresetType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1)&^mask)
}

func (r *RegisterChipresetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChipresetFieldDoubletapShift = 0
	RegisterChipresetFieldDoubletapMask  = 0x1
)

// GetDoubletap This flag is set by double-tapping RUN. It tells bootcode to go into the bootloader.
func (r *RegisterChipresetType) GetDoubletap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChipresetFieldDoubletapMask) != 0
}

// SetDoubletap This flag is set by double-tapping RUN. It tells bootcode to go into the bootloader.
func (r *RegisterChipresetType) SetDoubletap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), RegisterChipresetFieldDoubletapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), 0)
	}
}

const (
	RegisterChipresetFieldRescueflagShift = 4
	RegisterChipresetFieldRescueflagMask  = 0x10
)

// GetRescueflag This is set by a rescue reset from the RP-AP. Its purpose is to halt before the bootrom before booting from flash in order to recover from a boot lock-up. The debugger can then attach once the bootrom has been halted and flash some working code that does not lock up.
func (r *RegisterChipresetType) GetRescueflag() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChipresetFieldRescueflagMask) != 0
}

// ClearRescueflag This is set by a rescue reset from the RP-AP. Its purpose is to halt before the bootrom before booting from flash in order to recover from a boot lock-up. The debugger can then attach once the bootrom has been halted and flash some working code that does not lock up.
//
// ClearRescueflag clears the field, leaving the other action fields of the register as they are.
func (r *RegisterChipresetType) ClearRescueflag() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1)|RegisterChipresetFieldRescueflagMask)
}

const (
	RegisterChipresetFieldHadporShift = 16
	RegisterChipresetFieldHadporMask  = 0x10000
)

// GetHadpor Last reset was from the power-on reset This resets: double_tap flag yes DP yes RPAP yes rescue_flag yes timer yes powman yes swcore yes psm yes then starts the power sequencer
func (r *RegisterChipresetType) GetHadpor() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChipresetFieldHadporMask) != 0
}

const (
	RegisterChipresetFieldHadborShift = 17
	RegisterChipresetFieldHadborMask  = 0x20000
)

// GetHadbor Last reset was from the brown-out detection block This resets: double_tap flag yes DP yes RPAP yes rescue_flag yes timer yes powman yes swcore yes psm yes then starts the power sequencer
func (r *RegisterChipresetType) GetHadbor() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChipresetFieldHadborMask) != 0
}

const (
	RegisterChipresetFieldHadrunlowShift = 18
	RegisterChipresetFieldHadrunlowMask  = 0x40000
)

// GetHadrunlow Last reset was from the RUN pin This resets: double_tap flag no DP yes RPAP yes rescue_flag yes timer yes powman yes swcore yes psm yes then starts the power sequencer
func (r *RegisterChipresetType) GetHadrunlow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChipresetFieldHadrunlowMask) != 0
}

const (
	RegisterChipresetFieldHaddpresetreqShift = 19
	RegisterChipresetFieldHaddpresetreqMask  = 0x80000
)

// GetHaddpresetreq Last reset was an reset request from the arm debugger This resets: double_tap flag no DP no RPAP no rescue_flag yes timer yes powman yes swcore yes psm yes then starts the power sequencer
func (r *RegisterChipresetType) GetHaddpresetreq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChipresetFieldHaddpresetreqMask) != 0
}

const (
	RegisterChipresetFieldHadrescueShift = 21
	RegisterChipresetFieldHadrescueMask  = 0x200000
)

// GetHadrescue Last reset was a rescue reset from the debugger This resets: double_tap flag no DP no RPAP no rescue_flag no, it sets this flag timer yes powman yes swcore yes psm yes then starts the power sequencer
func (r *RegisterChipresetType) GetHadrescue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChipresetFieldHadrescueMask) != 0
}

const (
	RegisterChipresetFieldHadwatchdogresetpowmanasyncShift = 22
	RegisterChipresetFieldHadwatchdogresetpowmanasyncMask  = 0x400000
)

// GetHadwatchdogresetpowmanasync Last reset was a watchdog timeout which was configured to reset the power manager asynchronously This resets: double_tap flag no DP no RPAP no rescue_flag no timer yes powman yes swcore yes psm yes then starts the power sequencer
func (r *RegisterChipresetType) GetHadwatchdogresetpowmanasync() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChipresetFieldHadwatchdogresetpowmanasyncMask) != 0
}

const (
	RegisterChipresetFieldHadwatchdogresetpowmanShift = 23
	RegisterChipresetFieldHadwatchdogresetpowmanMask  = 0x800000
)

// GetHadwatchdogresetpowman Last reset was a watchdog timeout which was configured to reset the power manager This resets: double_tap flag no DP no RPAP no rescue_flag no timer yes powman yes swcore yes psm yes then starts the power sequencer
func (r *RegisterChipresetType) GetHadwatchdogresetpowman() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChipresetFieldHadwatchdogresetpowmanMask) != 0
}

const (
	RegisterChipresetFieldHadwatchdogresetswcoreShift = 24
	RegisterChipresetFieldHadwatchdogresetswcoreMask  = 0x1000000
)

// GetHadwatchdogresetswcore Last reset was a watchdog timeout which was configured to reset the switched-core This resets: double_tap flag no DP no RPAP no rescue_flag no timer no powman no swcore yes psm yes then starts the power sequencer
func (r *RegisterChipresetType) GetHadwatchdogresetswcore() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChipresetFieldHadwatchdogresetswcoreMask) != 0
}

const (
	RegisterChipresetFieldHadswcorepdShift = 25
	RegisterChipresetFieldHadswcorepdMask  = 0x2000000
)

// GetHadswcorepd Last reset was a switched core powerdown This resets: double_tap flag no DP no RPAP no rescue_flag no timer no powman no swcore yes psm yes then starts the power sequencer
func (r *RegisterChipresetType) GetHadswcorepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChipresetFieldHadswcorepdMask) != 0
}

const (
	RegisterChipresetFieldHadglitchdetectShift = 26
	RegisterChipresetFieldHadglitchdetectMask  = 0x4000000
)

// GetHadglitchdetect Last reset was due to a power supply glitch This resets: double_tap flag no DP no RPAP no rescue_flag no timer no powman no swcore no psm yes and does not change the power state
func (r *RegisterChipresetType) GetHadglitchdetect() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChipresetFieldHadglitchdetectMask) != 0
}

const (
	RegisterChipresetFieldHadhzdsysresetreqShift = 27
	RegisterChipresetFieldHadhzdsysresetreqMask  = 0x8000000
)

// GetHadhzdsysresetreq Last reset was a system reset from the hazard debugger This resets: double_tap flag no DP no RPAP no rescue_flag no timer no powman no swcore no psm yes and does not change the power state
func (r *RegisterChipresetType) GetHadhzdsysresetreq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChipresetFieldHadhzdsysresetreqMask) != 0
}

const (
	RegisterChipresetFieldHadwatchdogresetpsmShift = 28
	RegisterChipresetFieldHadwatchdogresetpsmMask  = 0x10000000
)

// GetHadwatchdogresetpsm Last reset was a watchdog timeout which was configured to reset the power-on state machine This resets: double_tap flag no DP no RPAP no rescue_flag no timer no powman no swcore no psm yes and does not change the power state
func (r *RegisterChipresetType) GetHadwatchdogresetpsm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChipresetFieldHadwatchdogresetpsmMask) != 0
}

// RegisterWdselType Allows a watchdog reset to reset the internal state of powman in addition to the power-on state machine (PSM). Note that powman ignores watchdog resets that do not select at least the CLOCKS stage or earlier stages in the PSM. If using these bits, it's recommended to set PSM_WDSEL to all-ones in addition to the desired bits in this register. Failing to select CLOCKS or earlier will result in the POWMAN_WDSEL register having no effect.
type RegisterWdselType uint32

func (r *RegisterWdselType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWdselType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWdselType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWdselType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWdselType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWdselFieldResetpowmanasyncShift = 0
	RegisterWdselFieldResetpowmanasyncMask  = 0x1
)

// GetResetpowmanasync If set to 1, a watchdog reset will restore powman defaults, reset the timer, reset the switched core domain and run the full power-on state machine (PSM) sequence This does not rely on clk_ref running
func (r *RegisterWdselType) GetResetpowmanasync() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldResetpowmanasyncMask) != 0
}

// SetResetpowmanasync If set to 1, a watchdog reset will restore powman defaults, reset the timer, reset the switched core domain and run the full power-on state machine (PSM) sequence This does not rely on clk_ref running
func (r *RegisterWdselType) SetResetpowmanasync(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldResetpowmanasyncMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldResetpowmanasyncMask)
	}
}

const (
	RegisterWdselFieldResetpowmanShift = 4
	RegisterWdselFieldResetpowmanMask  = 0x10
)

// GetResetpowman If set to 1, a watchdog reset will restore powman defaults, reset the timer, reset the switched core power domain and run the full power-on state machine (PSM) sequence This relies on clk_ref running. Use reset_powman_async if that may not be true
func (r *RegisterWdselType) GetResetpowman() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldResetpowmanMask) != 0
}

// SetResetpowman If set to 1, a watchdog reset will restore powman defaults, reset the timer, reset the switched core power domain and run the full power-on state machine (PSM) sequence This relies on clk_ref running. Use reset_powman_async if that may not be true
func (r *RegisterWdselType) SetResetpowman(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldResetpowmanMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldResetpowmanMask)
	}
}

const (
	RegisterWdselFieldResetswcoreShift = 8
	RegisterWdselFieldResetswcoreMask  = 0x100
)

// GetResetswcore If set to 1, a watchdog reset will reset the switched core power domain and run the full power-on state machine (PSM) sequence From a user perspective it is the same as setting PSM_WDSEL_PROC_COLD From a hardware debug perspective it has the same effect as a power-on reset for the switched core power domain
func (r *RegisterWdselType) GetResetswcore() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldResetswcoreMask) != 0
}

// SetResetswcore If set to 1, a watchdog reset will reset the switched core power domain and run the full power-on state machine (PSM) sequence From a user perspective it is the same as setting PSM_WDSEL_PROC_COLD From a hardware debug perspective it has the same effect as a power-on reset for the switched core power domain
func (r *RegisterWdselType) SetResetswcore(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldResetswcoreMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldResetswcoreMask)
	}
}

const (
	RegisterWdselFieldResetpsmShift = 12
	RegisterWdselFieldResetpsmMask  = 0x1000
)

// GetResetpsm If set to 1, a watchdog reset will run the full power-on state machine (PSM) sequence From a user perspective it is the same as setting PSM_WDSEL_PROC_COLD From a hardware debug perspective it has the same effect as a reset from a glitch detector
func (r *RegisterWdselType) GetResetpsm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdselFieldResetpsmMask) != 0
}

// SetResetpsm If set to 1, a watchdog reset will run the full power-on state machine (PSM) sequence From a user perspective it is the same as setting PSM_WDSEL_PROC_COLD From a hardware debug perspective it has the same effect as a reset from a glitch detector
func (r *RegisterWdselType) SetResetpsm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdselFieldResetpsmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdselFieldResetpsmMask)
	}
}

// RegisterSeqcfgType For configuration of the power sequencer Writes are ignored while POWMAN_STATE_CHANGING=1
type RegisterSeqcfgType uint32

func (r *RegisterSeqcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSeqcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSeqcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSeqcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSeqcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSeqcfgFieldHwpwrupsram1Shift = 0
	RegisterSeqcfgFieldHwpwrupsram1Mask  = 0x1
)

// GetHwpwrupsram1 Specifies the power state of SRAM1 when powering up swcore from a low power state (P1.xxx) to a high power state (P0.0xx). 0=power-up 1=no change
func (r *RegisterSeqcfgType) GetHwpwrupsram1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSeqcfgFieldHwpwrupsram1Mask) != 0
}

// SetHwpwrupsram1 Specifies the power state of SRAM1 when powering up swcore from a low power state (P1.xxx) to a high power state (P0.0xx). 0=power-up 1=no change
func (r *RegisterSeqcfgType) SetHwpwrupsram1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSeqcfgFieldHwpwrupsram1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSeqcfgFieldHwpwrupsram1Mask)
	}
}

const (
	RegisterSeqcfgFieldHwpwrupsram0Shift = 1
	RegisterSeqcfgFieldHwpwrupsram0Mask  = 0x2
)

// GetHwpwrupsram0 Specifies the power state of SRAM0 when powering up swcore from a low power state (P1.xxx) to a high power state (P0.0xx). 0=power-up 1=no change
func (r *RegisterSeqcfgType) GetHwpwrupsram0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSeqcfgFieldHwpwrupsram0Mask) != 0
}

// SetHwpwrupsram0 Specifies the power state of SRAM0 when powering up swcore from a low power state (P1.xxx) to a high power state (P0.0xx). 0=power-up 1=no change
func (r *RegisterSeqcfgType) SetHwpwrupsram0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSeqcfgFieldHwpwrupsram0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSeqcfgFieldHwpwrupsram0Mask)
	}
}

const (
	RegisterSeqcfgFieldUsevreglpShift = 4
	RegisterSeqcfgFieldUsevreglpMask  = 0x10
)

// GetUsevreglp Set to 0 to prevent automatic switching to vreg low power mode when switched-core is powered down This setting takes effect when the swcore is next powered down
func (r *RegisterSeqcfgType) GetUsevreglp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSeqcfgFieldUsevreglpMask) != 0
}

// SetUsevreglp Set to 0 to prevent automatic switching to vreg low power mode when switched-core is powered down This setting takes effect when the swcore is next powered down
func (r *RegisterSeqcfgType) SetUsevreglp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSeqcfgFieldUsevreglpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSeqcfgFieldUsevreglpMask)
	}
}

const (
	RegisterSeqcfgFieldUsevreghpShift = 5
	RegisterSeqcfgFieldUsevreghpMask  = 0x20
)

// GetUsevreghp Set to 0 to prevent automatic switching to vreg high power mode when switched-core is powered up This setting takes effect when the swcore is next powered up
func (r *RegisterSeqcfgType) GetUsevreghp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSeqcfgFieldUsevreghpMask) != 0
}

// SetUsevreghp Set to 0 to prevent automatic switching to vreg high power mode when switched-core is powered up This setting takes effect when the swcore is next powered up
func (r *RegisterSeqcfgType) SetUsevreghp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSeqcfgFieldUsevreghpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSeqcfgFieldUsevreghpMask)
	}
}

const (
	RegisterSeqcfgFieldUsebodlpShift = 6
	RegisterSeqcfgFieldUsebodlpMask  = 0x40
)

// GetUsebodlp Set to 0 to prevent automatic switching to bod low power mode when switched-core is powered down This setting takes effect when the swcore is next powered down
func (r *RegisterSeqcfgType) GetUsebodlp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSeqcfgFieldUsebodlpMask) != 0
}

// SetUsebodlp Set to 0 to prevent automatic switching to bod low power mode when switched-core is powered down This setting takes effect when the swcore is next powered down
func (r *RegisterSeqcfgType) SetUsebodlp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSeqcfgFieldUsebodlpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSeqcfgFieldUsebodlpMask)
	}
}

const (
	RegisterSeqcfgFieldUsebodhpShift = 7
	RegisterSeqcfgFieldUsebodhpMask  = 0x80
)

// GetUsebodhp Set to 0 to prevent automatic switching to bod high power mode when switched-core is powered up This setting takes effect when the swcore is next powered up
func (r *RegisterSeqcfgType) GetUsebodhp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSeqcfgFieldUsebodhpMask) != 0
}

// SetUsebodhp Set to 0 to prevent automatic switching to bod high power mode when switched-core is powered up This setting takes effect when the swcore is next powered up
func (r *RegisterSeqcfgType) SetUsebodhp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSeqcfgFieldUsebodhpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSeqcfgFieldUsebodhpMask)
	}
}

const (
	RegisterSeqcfgFieldRunlposcinlpShift = 8
	RegisterSeqcfgFieldRunlposcinlpMask  = 0x100
)

// GetRunlposcinlp Set to 0 to stop the low power osc when the switched-core is powered down, which is unwise if using it to clock the timer This setting takes effect when the swcore is next powered down
func (r *RegisterSeqcfgType) GetRunlposcinlp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSeqcfgFieldRunlposcinlpMask) != 0
}

// SetRunlposcinlp Set to 0 to stop the low power osc when the switched-core is powered down, which is unwise if using it to clock the timer This setting takes effect when the swcore is next powered down
func (r *RegisterSeqcfgType) SetRunlposcinlp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSeqcfgFieldRunlposcinlpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSeqcfgFieldRunlposcinlpMask)
	}
}

const (
	RegisterSeqcfgFieldUsefastpowckShift = 12
	RegisterSeqcfgFieldUsefastpowckMask  = 0x1000
)

// GetUsefastpowck selects the reference clock (clk_ref) as the source of the POWMAN clock when switched-core is powered. The POWMAN clock always switches to the slow clock (lposc) when switched-core is powered down because the fast clock stops running. 0 always run the POWMAN clock from the slow clock (lposc) 1 run the POWMAN clock from the fast clock when available This setting takes effect when a power up sequence is next run
func (r *RegisterSeqcfgType) GetUsefastpowck() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSeqcfgFieldUsefastpowckMask) != 0
}

// SetUsefastpowck selects the reference clock (clk_ref) as the source of the POWMAN clock when switched-core is powered. The POWMAN clock always switches to the slow clock (lposc) when switched-core is powered down because the fast clock stops running. 0 always run the POWMAN clock from the slow clock (lposc) 1 run the POWMAN clock from the fast clock when available This setting takes effect when a power up sequence is next run
func (r *RegisterSeqcfgType) SetUsefastpowck(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSeqcfgFieldUsefastpowckMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSeqcfgFieldUsefastpowckMask)
	}
}

const (
	RegisterSeqcfgFieldUsingvreglpShift = 16
	RegisterSeqcfgFieldUsingvreglpMask  = 0x10000
)

// GetUsingvreglp Indicates the voltage regulator (VREG) mode 0 = VREG high power mode which is the default 1 = VREG low power mode
func (r *RegisterSeqcfgType) GetUsingvreglp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSeqcfgFieldUsingvreglpMask) != 0
}

const (
	RegisterSeqcfgFieldUsingbodlpShift = 17
	RegisterSeqcfgFieldUsingbodlpMask  = 0x20000
)

// GetUsingbodlp Indicates the brown-out detector (BOD) mode 0 = BOD high power mode which is the default 1 = BOD low power mode
func (r *RegisterSeqcfgType) GetUsingbodlp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSeqcfgFieldUsingbodlpMask) != 0
}

const (
	RegisterSeqcfgFieldUsingfastpowckShift = 20
	RegisterSeqcfgFieldUsingfastpowckMask  = 0x100000
)

// GetUsingfastpowck 0 indicates the POWMAN clock is running from the low power oscillator (32kHz) 1 indicates the POWMAN clock is running from the reference clock (2-50MHz)
func (r *RegisterSeqcfgType) GetUsingfastpowck() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSeqcfgFieldUsingfastpowckMask) != 0
}

// RegisterStateType This register controls the power state of the 4 power domains. The current power state is indicated in POWMAN_STATE_CURRENT which is read-only. To change the state, write to POWMAN_STATE_REQ. The coding of POWMAN_STATE_CURRENT & POWMAN_STATE_REQ corresponds to the power states defined in the datasheet: bit 3 = SWCORE bit 2 = XIP cache bit 1 = SRAM0 bit 0 = SRAM1 0 = powered up 1 = powered down When POWMAN_STATE_REQ is written, the POWMAN_STATE_WAITING flag is set while the Power Manager determines what is required. If an invalid transition is requested the Power Manager will still register the request in POWMAN_STATE_REQ but will also set the POWMAN_BAD_REQ flag. It will then implement the power-up requests and ignore the power down requests. To do nothing would risk entering an unrecoverable lock-up state. Invalid requests are: any combination of power up and power down requests any request that results in swcore being powered and xip unpowered If the request is to power down the switched-core domain then POWMAN_STATE_WAITING stays active until the processors halt. During this time the POWMAN_STATE_REQ field can be re-written to change or cancel the request. When the power state transition begins the POWMAN_STATE_WAITING_flag is cleared, the POWMAN_STATE_CHANGING flag is set and POWMAN register writes are ignored until the transition completes.
type RegisterStateType uint32

func (r *RegisterStateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterStateType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf0)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterStateType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf0)&^mask)
}

func (r *RegisterStateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStateFieldCurrentShift = 0
	RegisterStateFieldCurrentMask  = 0xf
)

// GetCurrent Indicates the current power state
func (r *RegisterStateType) GetCurrent() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStateFieldCurrentMask) >> RegisterStateFieldCurrentShift)
}

const (
	RegisterStateFieldReqShift = 4
	RegisterStateFieldReqMask  = 0xf0
)

// GetReq This is written by software or hardware to request a new power state
func (r *RegisterStateType) GetReq() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStateFieldReqMask) >> RegisterStateFieldReqShift)
}

// SetReq This is written by software or hardware to request a new power state
func (r *RegisterStateType) SetReq(value uint8) {
	volatile.StoreUint32((*uint32)(r), (uint32(value) << RegisterStateFieldReqShift))
}

const (
	RegisterStateFieldReqignoredShift = 8
	RegisterStateFieldReqignoredMask  = 0x100
)

// GetReqignored Indicates that a software state change request was ignored because it clashed with an ongoing hardware or debugger request
func (r *RegisterStateType) GetReqignored() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStateFieldReqignoredMask) != 0
}

// ClearReqignored Indicates that a software state change request was ignored because it clashed with an ongoing hardware or debugger request
//
// ClearReqignored clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStateType) ClearReqignored() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf0)|RegisterStateFieldReqignoredMask)
}

const (
	RegisterStateFieldPwrupwhilewaitingShift = 9
	RegisterStateFieldPwrupwhilewaitingMask  = 0x200
)

// GetPwrupwhilewaiting Indicates that a power state change request was ignored because of a pending power state change request
func (r *RegisterStateType) GetPwrupwhilewaiting() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStateFieldPwrupwhilewaitingMask) != 0
}

// ClearPwrupwhilewaiting Indicates that a power state change request was ignored because of a pending power state change request
//
// ClearPwrupwhilewaiting clears the field, leaving the other action fields of the register as they are.
func (r *RegisterStateType) ClearPwrupwhilewaiting() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf0)|RegisterStateFieldPwrupwhilewaitingMask)
}

const (
	RegisterStateFieldBadswreqShift = 10
	RegisterStateFieldBadswreqMask  = 0x400
)

// GetBadswreq Invalid software initiated state request ignored
func (r *RegisterStateType) GetBadswreq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStateFieldBadswreqMask) != 0
}

const (
	RegisterStateFieldBadhwreqShift = 11
	RegisterStateFieldBadhwreqMask  = 0x800
)

// GetBadhwreq Invalid hardware initiated state request, power up requests actioned, power down requests ignored
func (r *RegisterStateType) GetBadhwreq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStateFieldBadhwreqMask) != 0
}

const (
	RegisterStateFieldWaitingShift = 12
	RegisterStateFieldWaitingMask  = 0x1000
)

// GetWaiting Indicates the power manager has received a state change request and is waiting for other actions to complete before executing it
func (r *RegisterStateType) GetWaiting() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStateFieldWaitingMask) != 0
}

const (
	RegisterStateFieldChangingShift = 13
	RegisterStateFieldChangingMask  = 0x2000
)

// GetChanging Indicates a power state change is in progress
func (r *RegisterStateType) GetChanging() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStateFieldChangingMask) != 0
}

type RegisterPowfastdivType uint32

func (r *RegisterPowfastdivType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPowfastdivType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPowfastdivType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPowfastdivType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPowfastdivType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPowfastdivFieldPowfastdivShift = 0
	RegisterPowfastdivFieldPowfastdivMask  = 0x7ff
)

// GetPowfastdiv divides the POWMAN clock to provide a tick for the delay module and state machines when clk_pow is running from the slow clock it is not divided when clk_pow is running from the fast clock it is divided by tick_div
func (r *RegisterPowfastdivType) GetPowfastdiv() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPowfastdivFieldPowfastdivMask) >> RegisterPowfastdivFieldPowfastdivShift)
}

// SetPowfastdiv divides the POWMAN clock to provide a tick for the delay module and state machines when clk_pow is running from the slow clock it is not divided when clk_pow is running from the fast clock it is divided by tick_div
func (r *RegisterPowfastdivType) SetPowfastdiv(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPowfastdivFieldPowfastdivMask)|(uint32(value)<<RegisterPowfastdivFieldPowfastdivShift))
}

// RegisterPowdelayType power state machine delays
type RegisterPowdelayType uint32

func (r *RegisterPowdelayType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPowdelayType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPowdelayType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPowdelayType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPowdelayType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPowdelayFieldSwcorestepShift = 0
	RegisterPowdelayFieldSwcorestepMask  = 0xf
)

// GetSwcorestep timing between the swcore power state machine steps measured in units of the lposc period, 0 gives a delay of 1 unit
func (r *RegisterPowdelayType) GetSwcorestep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPowdelayFieldSwcorestepMask) >> RegisterPowdelayFieldSwcorestepShift)
}

// SetSwcorestep timing between the swcore power state machine steps measured in units of the lposc period, 0 gives a delay of 1 unit
func (r *RegisterPowdelayType) SetSwcorestep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPowdelayFieldSwcorestepMask)|(uint32(value)<<RegisterPowdelayFieldSwcorestepShift))
}

const (
	RegisterPowdelayFieldXipstepShift = 4
	RegisterPowdelayFieldXipstepMask  = 0xf0
)

// GetXipstep timing between the xip power state machine steps measured in units of the lposc period, 0 gives a delay of 1 unit
func (r *RegisterPowdelayType) GetXipstep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPowdelayFieldXipstepMask) >> RegisterPowdelayFieldXipstepShift)
}

// SetXipstep timing between the xip power state machine steps measured in units of the lposc period, 0 gives a delay of 1 unit
func (r *RegisterPowdelayType) SetXipstep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPowdelayFieldXipstepMask)|(uint32(value)<<RegisterPowdelayFieldXipstepShift))
}

const (
	RegisterPowdelayFieldSramstepShift = 8
	RegisterPowdelayFieldSramstepMask  = 0xff00
)

// GetSramstep timing between the sram0 and sram1 power state machine steps measured in units of the powman tick period (>=1us), 0 gives a delay of 1 unit
func (r *RegisterPowdelayType) GetSramstep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPowdelayFieldSramstepMask) >> RegisterPowdelayFieldSramstepShift)
}

// SetSramstep timing between the sram0 and sram1 power state machine steps measured in units of the powman tick period (>=1us), 0 gives a delay of 1 unit
func (r *RegisterPowdelayType) SetSramstep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPowdelayFieldSramstepMask)|(uint32(value)<<RegisterPowdelayFieldSramstepShift))
}

// RegisterExtctrl0Type Configures a gpio as a power mode aware control output
type RegisterExtctrl0Type uint32

func (r *RegisterExtctrl0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterExtctrl0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterExtctrl0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterExtctrl0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterExtctrl0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterExtctrl0FieldGpioselectShift = 0
	RegisterExtctrl0FieldGpioselectMask  = 0x3f
)

// GetGpioselect selects from gpio 0->30 set to 31 to disable this feature
func (r *RegisterExtctrl0Type) GetGpioselect() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExtctrl0FieldGpioselectMask) >> RegisterExtctrl0FieldGpioselectShift)
}

// SetGpioselect selects from gpio 0->30 set to 31 to disable this feature
func (r *RegisterExtctrl0Type) SetGpioselect(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExtctrl0FieldGpioselectMask)|(uint32(value)<<RegisterExtctrl0FieldGpioselectShift))
}

const (
	RegisterExtctrl0FieldInitShift = 8
	RegisterExtctrl0FieldInitMask  = 0x100
)

func (r *RegisterExtctrl0Type) GetInit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtctrl0FieldInitMask) != 0
}

func (r *RegisterExtctrl0Type) SetInit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtctrl0FieldInitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtctrl0FieldInitMask)
	}
}

const (
	RegisterExtctrl0FieldInitstateShift = 12
	RegisterExtctrl0FieldInitstateMask  = 0x1000
)

func (r *RegisterExtctrl0Type) GetInitstate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtctrl0FieldInitstateMask) != 0
}

func (r *RegisterExtctrl0Type) SetInitstate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtctrl0FieldInitstateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtctrl0FieldInitstateMask)
	}
}

const (
	RegisterExtctrl0FieldLpentrystateShift = 13
	RegisterExtctrl0FieldLpentrystateMask  = 0x2000
)

// GetLpentrystate output level when entering the low power state
func (r *RegisterExtctrl0Type) GetLpentrystate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtctrl0FieldLpentrystateMask) != 0
}

// SetLpentrystate output level when entering the low power state
func (r *RegisterExtctrl0Type) SetLpentrystate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtctrl0FieldLpentrystateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtctrl0FieldLpentrystateMask)
	}
}

const (
	RegisterExtctrl0FieldLpexitstateShift = 14
	RegisterExtctrl0FieldLpexitstateMask  = 0x4000
)

// GetLpexitstate output level when exiting the low power state
func (r *RegisterExtctrl0Type) GetLpexitstate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtctrl0FieldLpexitstateMask) != 0
}

// SetLpexitstate output level when exiting the low power state
func (r *RegisterExtctrl0Type) SetLpexitstate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtctrl0FieldLpexitstateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtctrl0FieldLpexitstateMask)
	}
}

// RegisterExtctrl1Type Configures a gpio as a power mode aware control output
type RegisterExtctrl1Type uint32

func (r *RegisterExtctrl1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterExtctrl1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterExtctrl1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterExtctrl1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterExtctrl1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterExtctrl1FieldGpioselectShift = 0
	RegisterExtctrl1FieldGpioselectMask  = 0x3f
)

// GetGpioselect selects from gpio 0->30 set to 31 to disable this feature
func (r *RegisterExtctrl1Type) GetGpioselect() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExtctrl1FieldGpioselectMask) >> RegisterExtctrl1FieldGpioselectShift)
}

// SetGpioselect selects from gpio 0->30 set to 31 to disable this feature
func (r *RegisterExtctrl1Type) SetGpioselect(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExtctrl1FieldGpioselectMask)|(uint32(value)<<RegisterExtctrl1FieldGpioselectShift))
}

const (
	RegisterExtctrl1FieldInitShift = 8
	RegisterExtctrl1FieldInitMask  = 0x100
)

func (r *RegisterExtctrl1Type) GetInit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtctrl1FieldInitMask) != 0
}

func (r *RegisterExtctrl1Type) SetInit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtctrl1FieldInitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtctrl1FieldInitMask)
	}
}

const (
	RegisterExtctrl1FieldInitstateShift = 12
	RegisterExtctrl1FieldInitstateMask  = 0x1000
)

func (r *RegisterExtctrl1Type) GetInitstate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtctrl1FieldInitstateMask) != 0
}

func (r *RegisterExtctrl1Type) SetInitstate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtctrl1FieldInitstateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtctrl1FieldInitstateMask)
	}
}

const (
	RegisterExtctrl1FieldLpentrystateShift = 13
	RegisterExtctrl1FieldLpentrystateMask  = 0x2000
)

// GetLpentrystate output level when entering the low power state
func (r *RegisterExtctrl1Type) GetLpentrystate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtctrl1FieldLpentrystateMask) != 0
}

// SetLpentrystate output level when entering the low power state
func (r *RegisterExtctrl1Type) SetLpentrystate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtctrl1FieldLpentrystateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtctrl1FieldLpentrystateMask)
	}
}

const (
	RegisterExtctrl1FieldLpexitstateShift = 14
	RegisterExtctrl1FieldLpexitstateMask  = 0x4000
)

// GetLpexitstate output level when exiting the low power state
func (r *RegisterExtctrl1Type) GetLpexitstate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtctrl1FieldLpexitstateMask) != 0
}

// SetLpexitstate output level when exiting the low power state
func (r *RegisterExtctrl1Type) SetLpexitstate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtctrl1FieldLpexitstateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtctrl1FieldLpexitstateMask)
	}
}

// RegisterExttimerefType Select a GPIO to use as a time reference, the source can be used to drive the low power clock at 32kHz, or to provide a 1ms tick to the timer, or provide a 1Hz tick to the timer. The tick selection is controlled by the POWMAN_TIMER register.
type RegisterExttimerefType uint32

func (r *RegisterExttimerefType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterExttimerefType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterExttimerefType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterExttimerefType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterExttimerefType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterExttimerefFieldSource_selEnumType uint8

const (
	RegisterExttimerefFieldSourceselEnumGpio12 RegisterExttimerefFieldSource_selEnumType = 0x0
	RegisterExttimerefFieldSourceselEnumGpio20 RegisterExttimerefFieldSource_selEnumType = 0x1
	RegisterExttimerefFieldSourceselEnumGpio14 RegisterExttimerefFieldSource_selEnumType = 0x2
	RegisterExttimerefFieldSourceselEnumGpio22 RegisterExttimerefFieldSource_selEnumType = 0x3

	RegisterExttimerefFieldSourceselShift = 0
	RegisterExttimerefFieldSourceselMask  = 0x3
)

func (r *RegisterExttimerefType) GetSourcesel() RegisterExttimerefFieldSource_selEnumType {
	return RegisterExttimerefFieldSource_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterExttimerefFieldSourceselMask) >> RegisterExttimerefFieldSourceselShift)
}

func (r *RegisterExttimerefType) SetSourcesel(value RegisterExttimerefFieldSource_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExttimerefFieldSourceselMask)|(uint32(value)<<RegisterExttimerefFieldSourceselShift))
}

const (
	RegisterExttimerefFieldDrivelpckShift = 4
	RegisterExttimerefFieldDrivelpckMask  = 0x10
)

// GetDrivelpck Use the selected GPIO to drive the 32kHz low power clock, in place of LPOSC. This field must only be written when POWMAN_TIMER_RUN=0
func (r *RegisterExttimerefType) GetDrivelpck() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExttimerefFieldDrivelpckMask) != 0
}

// SetDrivelpck Use the selected GPIO to drive the 32kHz low power clock, in place of LPOSC. This field must only be written when POWMAN_TIMER_RUN=0
func (r *RegisterExttimerefType) SetDrivelpck(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExttimerefFieldDrivelpckMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExttimerefFieldDrivelpckMask)
	}
}

// RegisterLposcfreqkhzintType Informs the AON Timer of the integer component of the clock frequency when running off the LPOSC.
type RegisterLposcfreqkhzintType uint32

func (r *RegisterLposcfreqkhzintType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLposcfreqkhzintType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLposcfreqkhzintType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLposcfreqkhzintType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLposcfreqkhzintType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLposcfreqkhzintFieldLposcfreqkhzintShift = 0
	RegisterLposcfreqkhzintFieldLposcfreqkhzintMask  = 0x3f
)

// GetLposcfreqkhzint Integer component of the LPOSC or GPIO clock source frequency in kHz. Default = 32 This field must only be written when POWMAN_TIMER_RUN=0 or POWMAN_TIMER_USING_XOSC=1
func (r *RegisterLposcfreqkhzintType) GetLposcfreqkhzint() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLposcfreqkhzintFieldLposcfreqkhzintMask) >> RegisterLposcfreqkhzintFieldLposcfreqkhzintShift)
}

// SetLposcfreqkhzint Integer component of the LPOSC or GPIO clock source frequency in kHz. Default = 32 This field must only be written when POWMAN_TIMER_RUN=0 or POWMAN_TIMER_USING_XOSC=1
func (r *RegisterLposcfreqkhzintType) SetLposcfreqkhzint(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLposcfreqkhzintFieldLposcfreqkhzintMask)|(uint32(value)<<RegisterLposcfreqkhzintFieldLposcfreqkhzintShift))
}

// RegisterLposcfreqkhzfracType Informs the AON Timer of the fractional component of the clock frequency when running off the LPOSC.
type RegisterLposcfreqkhzfracType uint32

func (r *RegisterLposcfreqkhzfracType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLposcfreqkhzfracType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLposcfreqkhzfracType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLposcfreqkhzfracType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLposcfreqkhzfracType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLposcfreqkhzfracFieldLposcfreqkhzfracShift = 0
	RegisterLposcfreqkhzfracFieldLposcfreqkhzfracMask  = 0xffff
)

// GetLposcfreqkhzfrac Fractional component of the LPOSC or GPIO clock source frequency in kHz. Default = 0.768 This field must only be written when POWMAN_TIMER_RUN=0 or POWMAN_TIMER_USING_XOSC=1
func (r *RegisterLposcfreqkhzfracType) GetLposcfreqkhzfrac() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLposcfreqkhzfracFieldLposcfreqkhzfracMask) >> RegisterLposcfreqkhzfracFieldLposcfreqkhzfracShift)
}

// SetLposcfreqkhzfrac Fractional component of the LPOSC or GPIO clock source frequency in kHz. Default = 0.768 This field must only be written when POWMAN_TIMER_RUN=0 or POWMAN_TIMER_USING_XOSC=1
func (r *RegisterLposcfreqkhzfracType) SetLposcfreqkhzfrac(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLposcfreqkhzfracFieldLposcfreqkhzfracMask)|(uint32(value)<<RegisterLposcfreqkhzfracFieldLposcfreqkhzfracShift))
}

// RegisterXoscfreqkhzintType Informs the AON Timer of the integer component of the clock frequency when running off the XOSC.
type RegisterXoscfreqkhzintType uint32

func (r *RegisterXoscfreqkhzintType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterXoscfreqkhzintType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterXoscfreqkhzintType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterXoscfreqkhzintType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterXoscfreqkhzintType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterXoscfreqkhzintFieldXoscfreqkhzintShift = 0
	RegisterXoscfreqkhzintFieldXoscfreqkhzintMask  = 0xffff
)

// GetXoscfreqkhzint Integer component of the XOSC frequency in kHz. Default = 12000 Must be >1 This field must only be written when POWMAN_TIMER_RUN=0 or POWMAN_TIMER_USING_XOSC=0
func (r *RegisterXoscfreqkhzintType) GetXoscfreqkhzint() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterXoscfreqkhzintFieldXoscfreqkhzintMask) >> RegisterXoscfreqkhzintFieldXoscfreqkhzintShift)
}

// SetXoscfreqkhzint Integer component of the XOSC frequency in kHz. Default = 12000 Must be >1 This field must only be written when POWMAN_TIMER_RUN=0 or POWMAN_TIMER_USING_XOSC=0
func (r *RegisterXoscfreqkhzintType) SetXoscfreqkhzint(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXoscfreqkhzintFieldXoscfreqkhzintMask)|(uint32(value)<<RegisterXoscfreqkhzintFieldXoscfreqkhzintShift))
}

// RegisterXoscfreqkhzfracType Informs the AON Timer of the fractional component of the clock frequency when running off the XOSC.
type RegisterXoscfreqkhzfracType uint32

func (r *RegisterXoscfreqkhzfracType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterXoscfreqkhzfracType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterXoscfreqkhzfracType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterXoscfreqkhzfracType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterXoscfreqkhzfracType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterXoscfreqkhzfracFieldXoscfreqkhzfracShift = 0
	RegisterXoscfreqkhzfracFieldXoscfreqkhzfracMask  = 0xffff
)

// GetXoscfreqkhzfrac Fractional component of the XOSC frequency in kHz. This field must only be written when POWMAN_TIMER_RUN=0 or POWMAN_TIMER_USING_XOSC=0
func (r *RegisterXoscfreqkhzfracType) GetXoscfreqkhzfrac() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterXoscfreqkhzfracFieldXoscfreqkhzfracMask) >> RegisterXoscfreqkhzfracFieldXoscfreqkhzfracShift)
}

// SetXoscfreqkhzfrac Fractional component of the XOSC frequency in kHz. This field must only be written when POWMAN_TIMER_RUN=0 or POWMAN_TIMER_USING_XOSC=0
func (r *RegisterXoscfreqkhzfracType) SetXoscfreqkhzfrac(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXoscfreqkhzfracFieldXoscfreqkhzfracMask)|(uint32(value)<<RegisterXoscfreqkhzfracFieldXoscfreqkhzfracShift))
}

type RegisterSettime63to48Type uint32

func (r *RegisterSettime63to48Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSettime63to48Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSettime63to48Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSettime63to48Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSettime63to48Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSettime63to48FieldSettime63to48Shift = 0
	RegisterSettime63to48FieldSettime63to48Mask  = 0xffff
)

// GetSettime63to48 For setting the time, do not use for reading the time, use POWMAN_READ_TIME_UPPER and POWMAN_READ_TIME_LOWER. This field must only be written when POWMAN_TIMER_RUN=0
func (r *RegisterSettime63to48Type) GetSettime63to48() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSettime63to48FieldSettime63to48Mask) >> RegisterSettime63to48FieldSettime63to48Shift)
}

// SetSettime63to48 For setting the time, do not use for reading the time, use POWMAN_READ_TIME_UPPER and POWMAN_READ_TIME_LOWER. This field must only be written when POWMAN_TIMER_RUN=0
func (r *RegisterSettime63to48Type) SetSettime63to48(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSettime63to48FieldSettime63to48Mask)|(uint32(value)<<RegisterSettime63to48FieldSettime63to48Shift))
}

type RegisterSettime47to32Type uint32

func (r *RegisterSettime47to32Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSettime47to32Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSettime47to32Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSettime47to32Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSettime47to32Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSettime47to32FieldSettime47to32Shift = 0
	RegisterSettime47to32FieldSettime47to32Mask  = 0xffff
)

// GetSettime47to32 For setting the time, do not use for reading the time, use POWMAN_READ_TIME_UPPER and POWMAN_READ_TIME_LOWER. This field must only be written when POWMAN_TIMER_RUN=0
func (r *RegisterSettime47to32Type) GetSettime47to32() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSettime47to32FieldSettime47to32Mask) >> RegisterSettime47to32FieldSettime47to32Shift)
}

// SetSettime47to32 For setting the time, do not use for reading the time, use POWMAN_READ_TIME_UPPER and POWMAN_READ_TIME_LOWER. This field must only be written when POWMAN_TIMER_RUN=0
func (r *RegisterSettime47to32Type) SetSettime47to32(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSettime47to32FieldSettime47to32Mask)|(uint32(value)<<RegisterSettime47to32FieldSettime47to32Shift))
}

type RegisterSettime31to16Type uint32

func (r *RegisterSettime31to16Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSettime31to16Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSettime31to16Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSettime31to16Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSettime31to16Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSettime31to16FieldSettime31to16Shift = 0
	RegisterSettime31to16FieldSettime31to16Mask  = 0xffff
)

// GetSettime31to16 For setting the time, do not use for reading the time, use POWMAN_READ_TIME_UPPER and POWMAN_READ_TIME_LOWER. This field must only be written when POWMAN_TIMER_RUN=0
func (r *RegisterSettime31to16Type) GetSettime31to16() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSettime31to16FieldSettime31to16Mask) >> RegisterSettime31to16FieldSettime31to16Shift)
}

// SetSettime31to16 For setting the time, do not use for reading the time, use POWMAN_READ_TIME_UPPER and POWMAN_READ_TIME_LOWER. This field must only be written when POWMAN_TIMER_RUN=0
func (r *RegisterSettime31to16Type) SetSettime31to16(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSettime31to16FieldSettime31to16Mask)|(uint32(value)<<RegisterSettime31to16FieldSettime31to16Shift))
}

type RegisterSettime15to0Type uint32

func (r *RegisterSettime15to0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSettime15to0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSettime15to0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSettime15to0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSettime15to0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSettime15to0FieldSettime15to0Shift = 0
	RegisterSettime15to0FieldSettime15to0Mask  = 0xffff
)

// GetSettime15to0 For setting the time, do not use for reading the time, use POWMAN_READ_TIME_UPPER and POWMAN_READ_TIME_LOWER. This field must only be written when POWMAN_TIMER_RUN=0
func (r *RegisterSettime15to0Type) GetSettime15to0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSettime15to0FieldSettime15to0Mask) >> RegisterSettime15to0FieldSettime15to0Shift)
}

// SetSettime15to0 For setting the time, do not use for reading the time, use POWMAN_READ_TIME_UPPER and POWMAN_READ_TIME_LOWER. This field must only be written when POWMAN_TIMER_RUN=0
func (r *RegisterSettime15to0Type) SetSettime15to0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSettime15to0FieldSettime15to0Mask)|(uint32(value)<<RegisterSettime15to0FieldSettime15to0Shift))
}

type RegisterReadtimeupperType uint32

func (r *RegisterReadtimeupperType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterReadtimeupperType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterReadtimeupperType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterReadtimeupperType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterReadtimeupperType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterReadtimeupperFieldReadtimeupperShift = 0
	RegisterReadtimeupperFieldReadtimeupperMask  = 0xffffffff
)

// GetReadtimeupper For reading bits 63:32 of the timer. When reading all 64 bits it is possible for the LOWER count to rollover during the read. It is recommended to read UPPER, then LOWER, then re-read UPPER and, if it has changed, re-read LOWER.
func (r *RegisterReadtimeupperType) GetReadtimeupper() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterReadtimeupperFieldReadtimeupperMask) >> RegisterReadtimeupperFieldReadtimeupperShift)
}

type RegisterReadtimelowerType uint32

func (r *RegisterReadtimelowerType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterReadtimelowerType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterReadtimelowerType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterReadtimelowerType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterReadtimelowerType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterReadtimelowerFieldReadtimelowerShift = 0
	RegisterReadtimelowerFieldReadtimelowerMask  = 0xffffffff
)

// GetReadtimelower For reading bits 31:0 of the timer.
func (r *RegisterReadtimelowerType) GetReadtimelower() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterReadtimelowerFieldReadtimelowerMask) >> RegisterReadtimelowerFieldReadtimelowerShift)
}

type RegisterAlarmtime63to48Type uint32

func (r *RegisterAlarmtime63to48Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAlarmtime63to48Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAlarmtime63to48Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAlarmtime63to48Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAlarmtime63to48Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAlarmtime63to48FieldAlarmtime63to48Shift = 0
	RegisterAlarmtime63to48FieldAlarmtime63to48Mask  = 0xffff
)

// GetAlarmtime63to48 This field must only be written when POWMAN_ALARM_ENAB=0
func (r *RegisterAlarmtime63to48Type) GetAlarmtime63to48() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAlarmtime63to48FieldAlarmtime63to48Mask) >> RegisterAlarmtime63to48FieldAlarmtime63to48Shift)
}

// SetAlarmtime63to48 This field must only be written when POWMAN_ALARM_ENAB=0
func (r *RegisterAlarmtime63to48Type) SetAlarmtime63to48(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAlarmtime63to48FieldAlarmtime63to48Mask)|(uint32(value)<<RegisterAlarmtime63to48FieldAlarmtime63to48Shift))
}

type RegisterAlarmtime47to32Type uint32

func (r *RegisterAlarmtime47to32Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAlarmtime47to32Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAlarmtime47to32Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAlarmtime47to32Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAlarmtime47to32Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAlarmtime47to32FieldAlarmtime47to32Shift = 0
	RegisterAlarmtime47to32FieldAlarmtime47to32Mask  = 0xffff
)

// GetAlarmtime47to32 This field must only be written when POWMAN_ALARM_ENAB=0
func (r *RegisterAlarmtime47to32Type) GetAlarmtime47to32() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAlarmtime47to32FieldAlarmtime47to32Mask) >> RegisterAlarmtime47to32FieldAlarmtime47to32Shift)
}

// SetAlarmtime47to32 This field must only be written when POWMAN_ALARM_ENAB=0
func (r *RegisterAlarmtime47to32Type) SetAlarmtime47to32(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAlarmtime47to32FieldAlarmtime47to32Mask)|(uint32(value)<<RegisterAlarmtime47to32FieldAlarmtime47to32Shift))
}

type RegisterAlarmtime31to16Type uint32

func (r *RegisterAlarmtime31to16Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAlarmtime31to16Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAlarmtime31to16Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAlarmtime31to16Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAlarmtime31to16Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAlarmtime31to16FieldAlarmtime31to16Shift = 0
	RegisterAlarmtime31to16FieldAlarmtime31to16Mask  = 0xffff
)

// GetAlarmtime31to16 This field must only be written when POWMAN_ALARM_ENAB=0
func (r *RegisterAlarmtime31to16Type) GetAlarmtime31to16() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAlarmtime31to16FieldAlarmtime31to16Mask) >> RegisterAlarmtime31to16FieldAlarmtime31to16Shift)
}

// SetAlarmtime31to16 This field must only be written when POWMAN_ALARM_ENAB=0
func (r *RegisterAlarmtime31to16Type) SetAlarmtime31to16(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAlarmtime31to16FieldAlarmtime31to16Mask)|(uint32(value)<<RegisterAlarmtime31to16FieldAlarmtime31to16Shift))
}

type RegisterAlarmtime15to0Type uint32

func (r *RegisterAlarmtime15to0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAlarmtime15to0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAlarmtime15to0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAlarmtime15to0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAlarmtime15to0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAlarmtime15to0FieldAlarmtime15to0Shift = 0
	RegisterAlarmtime15to0FieldAlarmtime15to0Mask  = 0xffff
)

// GetAlarmtime15to0 This field must only be written when POWMAN_ALARM_ENAB=0
func (r *RegisterAlarmtime15to0Type) GetAlarmtime15to0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAlarmtime15to0FieldAlarmtime15to0Mask) >> RegisterAlarmtime15to0FieldAlarmtime15to0Shift)
}

// SetAlarmtime15to0 This field must only be written when POWMAN_ALARM_ENAB=0
func (r *RegisterAlarmtime15to0Type) SetAlarmtime15to0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAlarmtime15to0FieldAlarmtime15to0Mask)|(uint32(value)<<RegisterAlarmtime15to0FieldAlarmtime15to0Shift))
}

type RegisterTimerType uint32

func (r *RegisterTimerType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimerType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterTimerType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2033)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterTimerType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2033)&^mask)
}

func (r *RegisterTimerType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimerFieldNonsecwriteShift = 0
	RegisterTimerFieldNonsecwriteMask  = 0x1
)

// GetNonsecwrite Control whether Non-secure software can write to the timer registers. All other registers are hardwired to be inaccessible to Non-secure.
func (r *RegisterTimerType) GetNonsecwrite() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimerFieldNonsecwriteMask) != 0
}

// SetNonsecwrite Control whether Non-secure software can write to the timer registers. All other registers are hardwired to be inaccessible to Non-secure.
func (r *RegisterTimerType) SetNonsecwrite(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2032)|RegisterTimerFieldNonsecwriteMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2032)&^RegisterTimerFieldNonsecwriteMask)
	}
}

const (
	RegisterTimerFieldRunShift = 1
	RegisterTimerFieldRunMask  = 0x2
)

// GetRun Timer enable. Setting this bit loads the timer with the values within the SET_TIME registers, and causes the timer to begin counting up. Clearing this bit stops the timer from counting. Before enabling the timer, set the POWMAN_LPOSC_FREQ* and POWMAN_XOSC_FREQ* registers to configure the count rate, and initialise the current time by writing to SET_TIME_63TO48 through SET_TIME_15TO0. You must not write to the SET_TIME_x registers when the timer is running. Once configured, start the timer by setting POWMAN_TIMER_RUN=1. This will start the timer running from the LPOSC. When the XOSC is available switch the reference clock to XOSC then select it as the timer clock by setting POWMAN_TIMER_USE_XOSC=1
func (r *RegisterTimerType) GetRun() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimerFieldRunMask) != 0
}

// SetRun Timer enable. Setting this bit loads the timer with the values within the SET_TIME registers, and causes the timer to begin counting up. Clearing this bit stops the timer from counting. Before enabling the timer, set the POWMAN_LPOSC_FREQ* and POWMAN_XOSC_FREQ* registers to configure the count rate, and initialise the current time by writing to SET_TIME_63TO48 through SET_TIME_15TO0. You must not write to the SET_TIME_x registers when the timer is running. Once configured, start the timer by setting POWMAN_TIMER_RUN=1. This will start the timer running from the LPOSC. When the XOSC is available switch the reference clock to XOSC then select it as the timer clock by setting POWMAN_TIMER_USE_XOSC=1
func (r *RegisterTimerType) SetRun(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2031)|RegisterTimerFieldRunMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2031)&^RegisterTimerFieldRunMask)
	}
}

const (
	RegisterTimerFieldClearShift = 2
	RegisterTimerFieldClearMask  = 0x4
)

// GetClear Clears the timer, does not disable the timer and does not affect the alarm. This control can be written at any time.
func (r *RegisterTimerType) GetClear() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimerFieldClearMask) != 0
}

// SetClear Clears the timer, does not disable the timer and does not affect the alarm. This control can be written at any time.
//
// SetClear sets the field, leaving the other action fields of the register as they are.
func (r *RegisterTimerType) SetClear() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2033)|RegisterTimerFieldClearMask)
}

const (
	RegisterTimerFieldAlarmenabShift = 4
	RegisterTimerFieldAlarmenabMask  = 0x10
)

// GetAlarmenab Enables the alarm. The alarm must be disabled while writing the alarm time.
func (r *RegisterTimerType) GetAlarmenab() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimerFieldAlarmenabMask) != 0
}

// SetAlarmenab Enables the alarm. The alarm must be disabled while writing the alarm time.
func (r *RegisterTimerType) SetAlarmenab(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2023)|RegisterTimerFieldAlarmenabMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2023)&^RegisterTimerFieldAlarmenabMask)
	}
}

const (
	RegisterTimerFieldPwruponalarmShift = 5
	RegisterTimerFieldPwruponalarmMask  = 0x20
)

// GetPwruponalarm Alarm wakes the chip from low power mode
func (r *RegisterTimerType) GetPwruponalarm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimerFieldPwruponalarmMask) != 0
}

// SetPwruponalarm Alarm wakes the chip from low power mode
func (r *RegisterTimerType) SetPwruponalarm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2013)|RegisterTimerFieldPwruponalarmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2013)&^RegisterTimerFieldPwruponalarmMask)
	}
}

const (
	RegisterTimerFieldAlarmShift = 6
	RegisterTimerFieldAlarmMask  = 0x40
)

// GetAlarm Alarm has fired. Write to 1 to clear the alarm.
func (r *RegisterTimerType) GetAlarm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimerFieldAlarmMask) != 0
}

// ClearAlarm Alarm has fired. Write to 1 to clear the alarm.
//
// ClearAlarm clears the field, leaving the other action fields of the register as they are.
func (r *RegisterTimerType) ClearAlarm() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2033)|RegisterTimerFieldAlarmMask)
}

const (
	RegisterTimerFieldUselposcShift = 8
	RegisterTimerFieldUselposcMask  = 0x100
)

// GetUselposc Switch to lposc as the source of the 1kHz timer tick
func (r *RegisterTimerType) GetUselposc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimerFieldUselposcMask) != 0
}

// SetUselposc Switch to lposc as the source of the 1kHz timer tick
//
// SetUselposc sets the field, leaving the other action fields of the register as they are.
func (r *RegisterTimerType) SetUselposc() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2033)|RegisterTimerFieldUselposcMask)
}

const (
	RegisterTimerFieldUsexoscShift = 9
	RegisterTimerFieldUsexoscMask  = 0x200
)

// GetUsexosc switch to xosc as the source of the 1kHz timer tick
func (r *RegisterTimerType) GetUsexosc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimerFieldUsexoscMask) != 0
}

// SetUsexosc switch to xosc as the source of the 1kHz timer tick
//
// SetUsexosc sets the field, leaving the other action fields of the register as they are.
func (r *RegisterTimerType) SetUsexosc() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2033)|RegisterTimerFieldUsexoscMask)
}

const (
	RegisterTimerFieldUsegpio1khzShift = 10
	RegisterTimerFieldUsegpio1khzMask  = 0x400
)

// GetUsegpio1khz switch to gpio as the source of the 1kHz timer tick
func (r *RegisterTimerType) GetUsegpio1khz() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimerFieldUsegpio1khzMask) != 0
}

// SetUsegpio1khz switch to gpio as the source of the 1kHz timer tick
//
// SetUsegpio1khz sets the field, leaving the other action fields of the register as they are.
func (r *RegisterTimerType) SetUsegpio1khz() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2033)|RegisterTimerFieldUsegpio1khzMask)
}

const (
	RegisterTimerFieldUsegpio1hzShift = 13
	RegisterTimerFieldUsegpio1hzMask  = 0x2000
)

// GetUsegpio1hz Selects the gpio source as the reference for the sec counter. The msec counter will continue to use the lposc or xosc reference.
func (r *RegisterTimerType) GetUsegpio1hz() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimerFieldUsegpio1hzMask) != 0
}

// SetUsegpio1hz Selects the gpio source as the reference for the sec counter. The msec counter will continue to use the lposc or xosc reference.
func (r *RegisterTimerType) SetUsegpio1hz(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33)|RegisterTimerFieldUsegpio1hzMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x33)&^RegisterTimerFieldUsegpio1hzMask)
	}
}

const (
	RegisterTimerFieldUsingxoscShift = 16
	RegisterTimerFieldUsingxoscMask  = 0x10000
)

// GetUsingxosc Timer is running from xosc
func (r *RegisterTimerType) GetUsingxosc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimerFieldUsingxoscMask) != 0
}

const (
	RegisterTimerFieldUsinglposcShift = 17
	RegisterTimerFieldUsinglposcMask  = 0x20000
)

// GetUsinglposc Timer is running from lposc
func (r *RegisterTimerType) GetUsinglposc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimerFieldUsinglposcMask) != 0
}

const (
	RegisterTimerFieldUsinggpio1khzShift = 18
	RegisterTimerFieldUsinggpio1khzMask  = 0x40000
)

// GetUsinggpio1khz Timer is running from a 1khz gpio source
func (r *RegisterTimerType) GetUsinggpio1khz() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimerFieldUsinggpio1khzMask) != 0
}

const (
	RegisterTimerFieldUsinggpio1hzShift = 19
	RegisterTimerFieldUsinggpio1hzMask  = 0x80000
)

// GetUsinggpio1hz Timer is synchronised to a 1hz gpio source
func (r *RegisterTimerType) GetUsinggpio1hz() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimerFieldUsinggpio1hzMask) != 0
}

// RegisterPwrup0Type 4 GPIO powerup events can be configured to wake the chip up from a low power state. The pwrups are level/edge sensitive and can be set to trigger on a high/rising or low/falling event The number of gpios available depends on the package option. An invalid selection will be ignored source = 0 selects gpio0 . . source = 47 selects gpio47 source = 48 selects qspi_ss source = 49 selects qspi_sd0 source = 50 selects qspi_sd1 source = 51 selects qspi_sd2 source = 52 selects qspi_sd3 source = 53 selects qspi_sclk level = 0 triggers the pwrup when the source is low level = 1 triggers the pwrup when the source is high
type RegisterPwrup0Type uint32

func (r *RegisterPwrup0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPwrup0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterPwrup0Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1ff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterPwrup0Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1ff)&^mask)
}

func (r *RegisterPwrup0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPwrup0FieldSourceShift = 0
	RegisterPwrup0FieldSourceMask  = 0x3f
)

func (r *RegisterPwrup0Type) GetSource() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPwrup0FieldSourceMask) >> RegisterPwrup0FieldSourceShift)
}

func (r *RegisterPwrup0Type) SetSource(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1c0)|(uint32(value)<<RegisterPwrup0FieldSourceShift))
}

const (
	RegisterPwrup0FieldEnableShift = 6
	RegisterPwrup0FieldEnableMask  = 0x40
)

// GetEnable Set to 1 to enable the wakeup source. Set to 0 to disable the wakeup source and clear a pending wakeup event. If using edge detect a latched edge needs to be cleared by writing 1 to the status register also.
func (r *RegisterPwrup0Type) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwrup0FieldEnableMask) != 0
}

// SetEnable Set to 1 to enable the wakeup source. Set to 0 to disable the wakeup source and clear a pending wakeup event. If using edge detect a latched edge needs to be cleared by writing 1 to the status register also.
func (r *RegisterPwrup0Type) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1bf)|RegisterPwrup0FieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1bf)&^RegisterPwrup0FieldEnableMask)
	}
}

type RegisterPwrup0FieldDirectionEnumType bool

const (
	RegisterPwrup0FieldDirectionEnumLow_falling RegisterPwrup0FieldDirectionEnumType = false
	RegisterPwrup0FieldDirectionEnumHigh_rising RegisterPwrup0FieldDirectionEnumType = true

	RegisterPwrup0FieldDirectionShift = 7
	RegisterPwrup0FieldDirectionMask  = 0x80
)

func (r *RegisterPwrup0Type) GetDirection() RegisterPwrup0FieldDirectionEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwrup0FieldDirectionMask) != 0
}

func (r *RegisterPwrup0Type) SetDirection(value RegisterPwrup0FieldDirectionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x17f)|RegisterPwrup0FieldDirectionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x17f)&^RegisterPwrup0FieldDirectionMask)
	}
}

type RegisterPwrup0FieldModeEnumType bool

const (
	RegisterPwrup0FieldModeEnumLevel RegisterPwrup0FieldModeEnumType = false
	RegisterPwrup0FieldModeEnumEdge  RegisterPwrup0FieldModeEnumType = true

	RegisterPwrup0FieldModeShift = 8
	RegisterPwrup0FieldModeMask  = 0x100
)

// GetMode Edge or level detect. Edge will detect a 0 to 1 transition (or 1 to 0 transition). Level will detect a 1 or 0. Both types of event get latched into the current_pwrup_req register.
func (r *RegisterPwrup0Type) GetMode() RegisterPwrup0FieldModeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwrup0FieldModeMask) != 0
}

// SetMode Edge or level detect. Edge will detect a 0 to 1 transition (or 1 to 0 transition). Level will detect a 1 or 0. Both types of event get latched into the current_pwrup_req register.
func (r *RegisterPwrup0Type) SetMode(value RegisterPwrup0FieldModeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xff)|RegisterPwrup0FieldModeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xff)&^RegisterPwrup0FieldModeMask)
	}
}

const (
	RegisterPwrup0FieldStatusShift = 9
	RegisterPwrup0FieldStatusMask  = 0x200
)

// GetStatus Status of gpio wakeup. Write to 1 to clear a latched edge detect.
func (r *RegisterPwrup0Type) GetStatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwrup0FieldStatusMask) != 0
}

// ClearStatus Status of gpio wakeup. Write to 1 to clear a latched edge detect.
//
// ClearStatus clears the field, leaving the other action fields of the register as they are.
func (r *RegisterPwrup0Type) ClearStatus() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1ff)|RegisterPwrup0FieldStatusMask)
}

const (
	RegisterPwrup0FieldRawstatusShift = 10
	RegisterPwrup0FieldRawstatusMask  = 0x400
)

// GetRawstatus Value of selected gpio pin (only if enable == 1)
func (r *RegisterPwrup0Type) GetRawstatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwrup0FieldRawstatusMask) != 0
}

// RegisterPwrup1Type 4 GPIO powerup events can be configured to wake the chip up from a low power state. The pwrups are level/edge sensitive and can be set to trigger on a high/rising or low/falling event The number of gpios available depends on the package option. An invalid selection will be ignored source = 0 selects gpio0 . . source = 47 selects gpio47 source = 48 selects qspi_ss source = 49 selects qspi_sd0 source = 50 selects qspi_sd1 source = 51 selects qspi_sd2 source = 52 selects qspi_sd3 source = 53 selects qspi_sclk level = 0 triggers the pwrup when the source is low level = 1 triggers the pwrup when the source is high
type RegisterPwrup1Type uint32

func (r *RegisterPwrup1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPwrup1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterPwrup1Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1ff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterPwrup1Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1ff)&^mask)
}

func (r *RegisterPwrup1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPwrup1FieldSourceShift = 0
	RegisterPwrup1FieldSourceMask  = 0x3f
)

func (r *RegisterPwrup1Type) GetSource() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPwrup1FieldSourceMask) >> RegisterPwrup1FieldSourceShift)
}

func (r *RegisterPwrup1Type) SetSource(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1c0)|(uint32(value)<<RegisterPwrup1FieldSourceShift))
}

const (
	RegisterPwrup1FieldEnableShift = 6
	RegisterPwrup1FieldEnableMask  = 0x40
)

// GetEnable Set to 1 to enable the wakeup source. Set to 0 to disable the wakeup source and clear a pending wakeup event. If using edge detect a latched edge needs to be cleared by writing 1 to the status register also.
func (r *RegisterPwrup1Type) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwrup1FieldEnableMask) != 0
}

// SetEnable Set to 1 to enable the wakeup source. Set to 0 to disable the wakeup source and clear a pending wakeup event. If using edge detect a latched edge needs to be cleared by writing 1 to the status register also.
func (r *RegisterPwrup1Type) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1bf)|RegisterPwrup1FieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1bf)&^RegisterPwrup1FieldEnableMask)
	}
}

type RegisterPwrup1FieldDirectionEnumType bool

const (
	RegisterPwrup1FieldDirectionEnumLow_falling RegisterPwrup1FieldDirectionEnumType = false
	RegisterPwrup1FieldDirectionEnumHigh_rising RegisterPwrup1FieldDirectionEnumType = true

	RegisterPwrup1FieldDirectionShift = 7
	RegisterPwrup1FieldDirectionMask  = 0x80
)

func (r *RegisterPwrup1Type) GetDirection() RegisterPwrup1FieldDirectionEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwrup1FieldDirectionMask) != 0
}

func (r *RegisterPwrup1Type) SetDirection(value RegisterPwrup1FieldDirectionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x17f)|RegisterPwrup1FieldDirectionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x17f)&^RegisterPwrup1FieldDirectionMask)
	}
}

type RegisterPwrup1FieldModeEnumType bool

const (
	RegisterPwrup1FieldModeEnumLevel RegisterPwrup1FieldModeEnumType = false
	RegisterPwrup1FieldModeEnumEdge  RegisterPwrup1FieldModeEnumType = true

	RegisterPwrup1FieldModeShift = 8
	RegisterPwrup1FieldModeMask  = 0x100
)

// GetMode Edge or level detect. Edge will detect a 0 to 1 transition (or 1 to 0 transition). Level will detect a 1 or 0. Both types of event get latched into the current_pwrup_req register.
func (r *RegisterPwrup1Type) GetMode() RegisterPwrup1FieldModeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwrup1FieldModeMask) != 0
}

// SetMode Edge or level detect. Edge will detect a 0 to 1 transition (or 1 to 0 transition). Level will detect a 1 or 0. Both types of event get latched into the current_pwrup_req register.
func (r *RegisterPwrup1Type) SetMode(value RegisterPwrup1FieldModeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xff)|RegisterPwrup1FieldModeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xff)&^RegisterPwrup1FieldModeMask)
	}
}

const (
	RegisterPwrup1FieldStatusShift = 9
	RegisterPwrup1FieldStatusMask  = 0x200
)

// GetStatus Status of gpio wakeup. Write to 1 to clear a latched edge detect.
func (r *RegisterPwrup1Type) GetStatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwrup1FieldStatusMask) != 0
}

// ClearStatus Status of gpio wakeup. Write to 1 to clear a latched edge detect.
//
// ClearStatus clears the field, leaving the other action fields of the register as they are.
func (r *RegisterPwrup1Type) ClearStatus() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1ff)|RegisterPwrup1FieldStatusMask)
}

const (
	RegisterPwrup1FieldRawstatusShift = 10
	RegisterPwrup1FieldRawstatusMask  = 0x400
)

// GetRawstatus Value of selected gpio pin (only if enable == 1)
func (r *RegisterPwrup1Type) GetRawstatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwrup1FieldRawstatusMask) != 0
}

// RegisterPwrup2Type 4 GPIO powerup events can be configured to wake the chip up from a low power state. The pwrups are level/edge sensitive and can be set to trigger on a high/rising or low/falling event The number of gpios available depends on the package option. An invalid selection will be ignored source = 0 selects gpio0 . . source = 47 selects gpio47 source = 48 selects qspi_ss source = 49 selects qspi_sd0 source = 50 selects qspi_sd1 source = 51 selects qspi_sd2 source = 52 selects qspi_sd3 source = 53 selects qspi_sclk level = 0 triggers the pwrup when the source is low level = 1 triggers the pwrup when the source is high
type RegisterPwrup2Type uint32

func (r *RegisterPwrup2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPwrup2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterPwrup2Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1ff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterPwrup2Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1ff)&^mask)
}

func (r *RegisterPwrup2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPwrup2FieldSourceShift = 0
	RegisterPwrup2FieldSourceMask  = 0x3f
)

func (r *RegisterPwrup2Type) GetSource() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPwrup2FieldSourceMask) >> RegisterPwrup2FieldSourceShift)
}

func (r *RegisterPwrup2Type) SetSource(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1c0)|(uint32(value)<<RegisterPwrup2FieldSourceShift))
}

const (
	RegisterPwrup2FieldEnableShift = 6
	RegisterPwrup2FieldEnableMask  = 0x40
)

// GetEnable Set to 1 to enable the wakeup source. Set to 0 to disable the wakeup source and clear a pending wakeup event. If using edge detect a latched edge needs to be cleared by writing 1 to the status register also.
func (r *RegisterPwrup2Type) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwrup2FieldEnableMask) != 0
}

// SetEnable Set to 1 to enable the wakeup source. Set to 0 to disable the wakeup source and clear a pending wakeup event. If using edge detect a latched edge needs to be cleared by writing 1 to the status register also.
func (r *RegisterPwrup2Type) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1bf)|RegisterPwrup2FieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1bf)&^RegisterPwrup2FieldEnableMask)
	}
}

type RegisterPwrup2FieldDirectionEnumType bool

const (
	RegisterPwrup2FieldDirectionEnumLow_falling RegisterPwrup2FieldDirectionEnumType = false
	RegisterPwrup2FieldDirectionEnumHigh_rising RegisterPwrup2FieldDirectionEnumType = true

	RegisterPwrup2FieldDirectionShift = 7
	RegisterPwrup2FieldDirectionMask  = 0x80
)

func (r *RegisterPwrup2Type) GetDirection() RegisterPwrup2FieldDirectionEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwrup2FieldDirectionMask) != 0
}

func (r *RegisterPwrup2Type) SetDirection(value RegisterPwrup2FieldDirectionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x17f)|RegisterPwrup2FieldDirectionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x17f)&^RegisterPwrup2FieldDirectionMask)
	}
}

type RegisterPwrup2FieldModeEnumType bool

const (
	RegisterPwrup2FieldModeEnumLevel RegisterPwrup2FieldModeEnumType = false
	RegisterPwrup2FieldModeEnumEdge  RegisterPwrup2FieldModeEnumType = true

	RegisterPwrup2FieldModeShift = 8
	RegisterPwrup2FieldModeMask  = 0x100
)

// GetMode Edge or level detect. Edge will detect a 0 to 1 transition (or 1 to 0 transition). Level will detect a 1 or 0. Both types of event get latched into the current_pwrup_req register.
func (r *RegisterPwrup2Type) GetMode() RegisterPwrup2FieldModeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwrup2FieldModeMask) != 0
}

// SetMode Edge or level detect. Edge will detect a 0 to 1 transition (or 1 to 0 transition). Level will detect a 1 or 0. Both types of event get latched into the current_pwrup_req register.
func (r *RegisterPwrup2Type) SetMode(value RegisterPwrup2FieldModeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xff)|RegisterPwrup2FieldModeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xff)&^RegisterPwrup2FieldModeMask)
	}
}

const (
	RegisterPwrup2FieldStatusShift = 9
	RegisterPwrup2FieldStatusMask  = 0x200
)

// GetStatus Status of gpio wakeup. Write to 1 to clear a latched edge detect.
func (r *RegisterPwrup2Type) GetStatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwrup2FieldStatusMask) != 0
}

// ClearStatus Status of gpio wakeup. Write to 1 to clear a latched edge detect.
//
// ClearStatus clears the field, leaving the other action fields of the register as they are.
func (r *RegisterPwrup2Type) ClearStatus() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1ff)|RegisterPwrup2FieldStatusMask)
}

const (
	RegisterPwrup2FieldRawstatusShift = 10
	RegisterPwrup2FieldRawstatusMask  = 0x400
)

// GetRawstatus Value of selected gpio pin (only if enable == 1)
func (r *RegisterPwrup2Type) GetRawstatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwrup2FieldRawstatusMask) != 0
}

// RegisterPwrup3Type 4 GPIO powerup events can be configured to wake the chip up from a low power state. The pwrups are level/edge sensitive and can be set to trigger on a high/rising or low/falling event The number of gpios available depends on the package option. An invalid selection will be ignored source = 0 selects gpio0 . . source = 47 selects gpio47 source = 48 selects qspi_ss source = 49 selects qspi_sd0 source = 50 selects qspi_sd1 source = 51 selects qspi_sd2 source = 52 selects qspi_sd3 source = 53 selects qspi_sclk level = 0 triggers the pwrup when the source is low level = 1 triggers the pwrup when the source is high
type RegisterPwrup3Type uint32

func (r *RegisterPwrup3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPwrup3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterPwrup3Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1ff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterPwrup3Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1ff)&^mask)
}

func (r *RegisterPwrup3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPwrup3FieldSourceShift = 0
	RegisterPwrup3FieldSourceMask  = 0x3f
)

func (r *RegisterPwrup3Type) GetSource() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPwrup3FieldSourceMask) >> RegisterPwrup3FieldSourceShift)
}

func (r *RegisterPwrup3Type) SetSource(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1c0)|(uint32(value)<<RegisterPwrup3FieldSourceShift))
}

const (
	RegisterPwrup3FieldEnableShift = 6
	RegisterPwrup3FieldEnableMask  = 0x40
)

// GetEnable Set to 1 to enable the wakeup source. Set to 0 to disable the wakeup source and clear a pending wakeup event. If using edge detect a latched edge needs to be cleared by writing 1 to the status register also.
func (r *RegisterPwrup3Type) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwrup3FieldEnableMask) != 0
}

// SetEnable Set to 1 to enable the wakeup source. Set to 0 to disable the wakeup source and clear a pending wakeup event. If using edge detect a latched edge needs to be cleared by writing 1 to the status register also.
func (r *RegisterPwrup3Type) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1bf)|RegisterPwrup3FieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1bf)&^RegisterPwrup3FieldEnableMask)
	}
}

type RegisterPwrup3FieldDirectionEnumType bool

const (
	RegisterPwrup3FieldDirectionEnumLow_falling RegisterPwrup3FieldDirectionEnumType = false
	RegisterPwrup3FieldDirectionEnumHigh_rising RegisterPwrup3FieldDirectionEnumType = true

	RegisterPwrup3FieldDirectionShift = 7
	RegisterPwrup3FieldDirectionMask  = 0x80
)

func (r *RegisterPwrup3Type) GetDirection() RegisterPwrup3FieldDirectionEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwrup3FieldDirectionMask) != 0
}

func (r *RegisterPwrup3Type) SetDirection(value RegisterPwrup3FieldDirectionEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x17f)|RegisterPwrup3FieldDirectionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x17f)&^RegisterPwrup3FieldDirectionMask)
	}
}

type RegisterPwrup3FieldModeEnumType bool

const (
	RegisterPwrup3FieldModeEnumLevel RegisterPwrup3FieldModeEnumType = false
	RegisterPwrup3FieldModeEnumEdge  RegisterPwrup3FieldModeEnumType = true

	RegisterPwrup3FieldModeShift = 8
	RegisterPwrup3FieldModeMask  = 0x100
)

// GetMode Edge or level detect. Edge will detect a 0 to 1 transition (or 1 to 0 transition). Level will detect a 1 or 0. Both types of event get latched into the current_pwrup_req register.
func (r *RegisterPwrup3Type) GetMode() RegisterPwrup3FieldModeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwrup3FieldModeMask) != 0
}

// SetMode Edge or level detect. Edge will detect a 0 to 1 transition (or 1 to 0 transition). Level will detect a 1 or 0. Both types of event get latched into the current_pwrup_req register.
func (r *RegisterPwrup3Type) SetMode(value RegisterPwrup3FieldModeEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xff)|RegisterPwrup3FieldModeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xff)&^RegisterPwrup3FieldModeMask)
	}
}

const (
	RegisterPwrup3FieldStatusShift = 9
	RegisterPwrup3FieldStatusMask  = 0x200
)

// GetStatus Status of gpio wakeup. Write to 1 to clear a latched edge detect.
func (r *RegisterPwrup3Type) GetStatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwrup3FieldStatusMask) != 0
}

// ClearStatus Status of gpio wakeup. Write to 1 to clear a latched edge detect.
//
// ClearStatus clears the field, leaving the other action fields of the register as they are.
func (r *RegisterPwrup3Type) ClearStatus() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1ff)|RegisterPwrup3FieldStatusMask)
}

const (
	RegisterPwrup3FieldRawstatusShift = 10
	RegisterPwrup3FieldRawstatusMask  = 0x400
)

// GetRawstatus Value of selected gpio pin (only if enable == 1)
func (r *RegisterPwrup3Type) GetRawstatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwrup3FieldRawstatusMask) != 0
}

// RegisterCurrentpwrupreqType Indicates current powerup request state pwrup events can be cleared by removing the enable from the pwrup register. The alarm pwrup req can be cleared by clearing timer.alarm_enab 0 = chip reset, for the source of the last reset see POWMAN_CHIP_RESET 1 = pwrup0 2 = pwrup1 3 = pwrup2 4 = pwrup3 5 = coresight_pwrup 6 = alarm_pwrup
type RegisterCurrentpwrupreqType uint32

func (r *RegisterCurrentpwrupreqType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCurrentpwrupreqType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCurrentpwrupreqType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCurrentpwrupreqType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCurrentpwrupreqType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCurrentpwrupreqFieldCurrentpwrupreqShift = 0
	RegisterCurrentpwrupreqFieldCurrentpwrupreqMask  = 0x7f
)

func (r *RegisterCurrentpwrupreqType) GetCurrentpwrupreq() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCurrentpwrupreqFieldCurrentpwrupreqMask) >> RegisterCurrentpwrupreqFieldCurrentpwrupreqShift)
}

// RegisterLastswcorepwrupType Indicates which pwrup source triggered the last switched-core power up 0 = chip reset, for the source of the last reset see POWMAN_CHIP_RESET 1 = pwrup0 2 = pwrup1 3 = pwrup2 4 = pwrup3 5 = coresight_pwrup 6 = alarm_pwrup
type RegisterLastswcorepwrupType uint32

func (r *RegisterLastswcorepwrupType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLastswcorepwrupType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLastswcorepwrupType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLastswcorepwrupType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLastswcorepwrupType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLastswcorepwrupFieldLastswcorepwrupShift = 0
	RegisterLastswcorepwrupFieldLastswcorepwrupMask  = 0x7f
)

func (r *RegisterLastswcorepwrupType) GetLastswcorepwrup() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLastswcorepwrupFieldLastswcorepwrupMask) >> RegisterLastswcorepwrupFieldLastswcorepwrupShift)
}

type RegisterDbgpwrcfgType uint32

func (r *RegisterDbgpwrcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbgpwrcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbgpwrcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbgpwrcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbgpwrcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbgpwrcfgFieldIgnoreShift = 0
	RegisterDbgpwrcfgFieldIgnoreMask  = 0x1
)

// GetIgnore Ignore pwrup req from debugger. If pwrup req is asserted then this will prevent power down and set powerdown blocked. Set ignore to stop paying attention to pwrup_req
func (r *RegisterDbgpwrcfgType) GetIgnore() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbgpwrcfgFieldIgnoreMask) != 0
}

// SetIgnore Ignore pwrup req from debugger. If pwrup req is asserted then this will prevent power down and set powerdown blocked. Set ignore to stop paying attention to pwrup_req
func (r *RegisterDbgpwrcfgType) SetIgnore(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDbgpwrcfgFieldIgnoreMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDbgpwrcfgFieldIgnoreMask)
	}
}

// RegisterBootdisType Tell the bootrom to ignore the BOOT0..3 registers following the next PSM reset (e.g. the next core power down/up). If an early boot stage has soft-locked some OTP pages in order to protect their contents from later stages, there is a risk that Secure code running at a later stage can unlock the pages by powering the core up and down. This register can be used to ensure that the bootloader runs as normal on the next power up, preventing Secure code at a later stage from accessing OTP in its unlocked state. Should be used in conjunction with the OTP BOOTDIS register.
type RegisterBootdisType uint32

func (r *RegisterBootdisType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootdisType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterBootdisType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterBootdisType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2)&^mask)
}

func (r *RegisterBootdisType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootdisFieldNowShift = 0
	RegisterBootdisFieldNowMask  = 0x1
)

// GetNow When powman resets the PSM, the current value of BOOTDIS_NEXT is OR'd into BOOTDIS_NOW, and BOOTDIS_NEXT is cleared. The bootrom checks this flag before reading the BOOT0..3 registers. If it is set, the bootrom clears it, and ignores the BOOT registers. This prevents Secure software from diverting the boot path before a bootloader has had the chance to soft lock OTP pages containing sensitive data.
func (r *RegisterBootdisType) GetNow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBootdisFieldNowMask) != 0
}

// ClearNow When powman resets the PSM, the current value of BOOTDIS_NEXT is OR'd into BOOTDIS_NOW, and BOOTDIS_NEXT is cleared. The bootrom checks this flag before reading the BOOT0..3 registers. If it is set, the bootrom clears it, and ignores the BOOT registers. This prevents Secure software from diverting the boot path before a bootloader has had the chance to soft lock OTP pages containing sensitive data.
//
// ClearNow clears the field, leaving the other action fields of the register as they are.
func (r *RegisterBootdisType) ClearNow() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2)|RegisterBootdisFieldNowMask)
}

const (
	RegisterBootdisFieldNextShift = 1
	RegisterBootdisFieldNextMask  = 0x2
)

// GetNext This flag always ORs writes into its current contents. It can be set but not cleared by software. The BOOTDIS_NEXT bit is OR'd into the BOOTDIS_NOW bit when the core is powered down. Simultaneously, the BOOTDIS_NEXT bit is cleared. Setting this bit means that the BOOT0..3 registers will be ignored following the next reset of the PSM by powman. This flag should be set by an early boot stage that has soft-locked OTP pages, to prevent later stages from unlocking it by power cycling.
func (r *RegisterBootdisType) GetNext() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBootdisFieldNextMask) != 0
}

// SetNext This flag always ORs writes into its current contents. It can be set but not cleared by software. The BOOTDIS_NEXT bit is OR'd into the BOOTDIS_NOW bit when the core is powered down. Simultaneously, the BOOTDIS_NEXT bit is cleared. Setting this bit means that the BOOT0..3 registers will be ignored following the next reset of the PSM by powman. This flag should be set by an early boot stage that has soft-locked OTP pages, to prevent later stages from unlocking it by power cycling.
func (r *RegisterBootdisType) SetNext(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), RegisterBootdisFieldNextMask)
	} else {
		volatile.StoreUint32((*uint32)(r), 0)
	}
}

type RegisterDbgconfigType uint32

func (r *RegisterDbgconfigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbgconfigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbgconfigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbgconfigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbgconfigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbgconfigFieldDpinstidShift = 0
	RegisterDbgconfigFieldDpinstidMask  = 0xf
)

// GetDpinstid Configure DP instance ID for SWD multidrop selection. Recommend that this is NOT changed until you require debug access in multi-chip environment
func (r *RegisterDbgconfigType) GetDpinstid() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbgconfigFieldDpinstidMask) >> RegisterDbgconfigFieldDpinstidShift)
}

// SetDpinstid Configure DP instance ID for SWD multidrop selection. Recommend that this is NOT changed until you require debug access in multi-chip environment
func (r *RegisterDbgconfigType) SetDpinstid(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbgconfigFieldDpinstidMask)|(uint32(value)<<RegisterDbgconfigFieldDpinstidShift))
}

// RegisterScratch0Type Scratch register. Information persists in low power mode
type RegisterScratch0Type uint32

func (r *RegisterScratch0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScratch0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScratch0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScratch0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScratch0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScratch0FieldScratch0Shift = 0
	RegisterScratch0FieldScratch0Mask  = 0xffffffff
)

func (r *RegisterScratch0Type) GetScratch0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterScratch0FieldScratch0Mask) >> RegisterScratch0FieldScratch0Shift)
}

func (r *RegisterScratch0Type) SetScratch0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScratch0FieldScratch0Mask)|(uint32(value)<<RegisterScratch0FieldScratch0Shift))
}

// RegisterScratch1Type Scratch register. Information persists in low power mode
type RegisterScratch1Type uint32

func (r *RegisterScratch1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScratch1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScratch1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScratch1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScratch1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScratch1FieldScratch1Shift = 0
	RegisterScratch1FieldScratch1Mask  = 0xffffffff
)

func (r *RegisterScratch1Type) GetScratch1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterScratch1FieldScratch1Mask) >> RegisterScratch1FieldScratch1Shift)
}

func (r *RegisterScratch1Type) SetScratch1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScratch1FieldScratch1Mask)|(uint32(value)<<RegisterScratch1FieldScratch1Shift))
}

// RegisterScratch2Type Scratch register. Information persists in low power mode
type RegisterScratch2Type uint32

func (r *RegisterScratch2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScratch2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScratch2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScratch2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScratch2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScratch2FieldScratch2Shift = 0
	RegisterScratch2FieldScratch2Mask  = 0xffffffff
)

func (r *RegisterScratch2Type) GetScratch2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterScratch2FieldScratch2Mask) >> RegisterScratch2FieldScratch2Shift)
}

func (r *RegisterScratch2Type) SetScratch2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScratch2FieldScratch2Mask)|(uint32(value)<<RegisterScratch2FieldScratch2Shift))
}

// RegisterScratch3Type Scratch register. Information persists in low power mode
type RegisterScratch3Type uint32

func (r *RegisterScratch3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScratch3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScratch3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScratch3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScratch3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScratch3FieldScratch3Shift = 0
	RegisterScratch3FieldScratch3Mask  = 0xffffffff
)

func (r *RegisterScratch3Type) GetScratch3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterScratch3FieldScratch3Mask) >> RegisterScratch3FieldScratch3Shift)
}

func (r *RegisterScratch3Type) SetScratch3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScratch3FieldScratch3Mask)|(uint32(value)<<RegisterScratch3FieldScratch3Shift))
}

// RegisterScratch4Type Scratch register. Information persists in low power mode
type RegisterScratch4Type uint32

func (r *RegisterScratch4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScratch4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScratch4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScratch4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScratch4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScratch4FieldScratch4Shift = 0
	RegisterScratch4FieldScratch4Mask  = 0xffffffff
)

func (r *RegisterScratch4Type) GetScratch4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterScratch4FieldScratch4Mask) >> RegisterScratch4FieldScratch4Shift)
}

func (r *RegisterScratch4Type) SetScratch4(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScratch4FieldScratch4Mask)|(uint32(value)<<RegisterScratch4FieldScratch4Shift))
}

// RegisterScratch5Type Scratch register. Information persists in low power mode
type RegisterScratch5Type uint32

func (r *RegisterScratch5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScratch5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScratch5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScratch5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScratch5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScratch5FieldScratch5Shift = 0
	RegisterScratch5FieldScratch5Mask  = 0xffffffff
)

func (r *RegisterScratch5Type) GetScratch5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterScratch5FieldScratch5Mask) >> RegisterScratch5FieldScratch5Shift)
}

func (r *RegisterScratch5Type) SetScratch5(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScratch5FieldScratch5Mask)|(uint32(value)<<RegisterScratch5FieldScratch5Shift))
}

// RegisterScratch6Type Scratch register. Information persists in low power mode
type RegisterScratch6Type uint32

func (r *RegisterScratch6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScratch6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScratch6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScratch6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScratch6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScratch6FieldScratch6Shift = 0
	RegisterScratch6FieldScratch6Mask  = 0xffffffff
)

func (r *RegisterScratch6Type) GetScratch6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterScratch6FieldScratch6Mask) >> RegisterScratch6FieldScratch6Shift)
}

func (r *RegisterScratch6Type) SetScratch6(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScratch6FieldScratch6Mask)|(uint32(value)<<RegisterScratch6FieldScratch6Shift))
}

// RegisterScratch7Type Scratch register. Information persists in low power mode
type RegisterScratch7Type uint32

func (r *RegisterScratch7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScratch7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScratch7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScratch7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScratch7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScratch7FieldScratch7Shift = 0
	RegisterScratch7FieldScratch7Mask  = 0xffffffff
)

func (r *RegisterScratch7Type) GetScratch7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterScratch7FieldScratch7Mask) >> RegisterScratch7FieldScratch7Shift)
}

func (r *RegisterScratch7Type) SetScratch7(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterScratch7FieldScratch7Mask)|(uint32(value)<<RegisterScratch7FieldScratch7Shift))
}

// RegisterBoot0Type Scratch register. Information persists in low power mode
type RegisterBoot0Type uint32

func (r *RegisterBoot0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBoot0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBoot0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBoot0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBoot0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBoot0FieldBoot0Shift = 0
	RegisterBoot0FieldBoot0Mask  = 0xffffffff
)

func (r *RegisterBoot0Type) GetBoot0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBoot0FieldBoot0Mask) >> RegisterBoot0FieldBoot0Shift)
}

func (r *RegisterBoot0Type) SetBoot0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBoot0FieldBoot0Mask)|(uint32(value)<<RegisterBoot0FieldBoot0Shift))
}

// RegisterBoot1Type Scratch register. Information persists in low power mode
type RegisterBoot1Type uint32

func (r *RegisterBoot1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBoot1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBoot1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBoot1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBoot1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBoot1FieldBoot1Shift = 0
	RegisterBoot1FieldBoot1Mask  = 0xffffffff
)

func (r *RegisterBoot1Type) GetBoot1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBoot1FieldBoot1Mask) >> RegisterBoot1FieldBoot1Shift)
}

func (r *RegisterBoot1Type) SetBoot1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBoot1FieldBoot1Mask)|(uint32(value)<<RegisterBoot1FieldBoot1Shift))
}

// RegisterBoot2Type Scratch register. Information persists in low power mode
type RegisterBoot2Type uint32

func (r *RegisterBoot2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBoot2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBoot2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBoot2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBoot2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBoot2FieldBoot2Shift = 0
	RegisterBoot2FieldBoot2Mask  = 0xffffffff
)

func (r *RegisterBoot2Type) GetBoot2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBoot2FieldBoot2Mask) >> RegisterBoot2FieldBoot2Shift)
}

func (r *RegisterBoot2Type) SetBoot2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBoot2FieldBoot2Mask)|(uint32(value)<<RegisterBoot2FieldBoot2Shift))
}

// RegisterBoot3Type Scratch register. Information persists in low power mode
type RegisterBoot3Type uint32

func (r *RegisterBoot3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBoot3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBoot3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBoot3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBoot3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBoot3FieldBoot3Shift = 0
	RegisterBoot3FieldBoot3Mask  = 0xffffffff
)

func (r *RegisterBoot3Type) GetBoot3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBoot3FieldBoot3Mask) >> RegisterBoot3FieldBoot3Shift)
}

func (r *RegisterBoot3Type) SetBoot3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBoot3FieldBoot3Mask)|(uint32(value)<<RegisterBoot3FieldBoot3Shift))
}

// RegisterIntrType Raw Interrupts
type RegisterIntrType uint32

func (r *RegisterIntrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrFieldVregoutputlowShift = 0
	RegisterIntrFieldVregoutputlowMask  = 0x1
)

func (r *RegisterIntrType) GetVregoutputlow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldVregoutputlowMask) != 0
}

// ClearVregoutputlow clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrType) ClearVregoutputlow() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrFieldVregoutputlowMask)
}

const (
	RegisterIntrFieldTimerShift = 1
	RegisterIntrFieldTimerMask  = 0x2
)

func (r *RegisterIntrType) GetTimer() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldTimerMask) != 0
}

const (
	RegisterIntrFieldStatereqignoredShift = 2
	RegisterIntrFieldStatereqignoredMask  = 0x4
)

// GetStatereqignored Source is state.req_ignored
func (r *RegisterIntrType) GetStatereqignored() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldStatereqignoredMask) != 0
}

const (
	RegisterIntrFieldPwrupwhilewaitingShift = 3
	RegisterIntrFieldPwrupwhilewaitingMask  = 0x8
)

// GetPwrupwhilewaiting Source is state.pwrup_while_waiting
func (r *RegisterIntrType) GetPwrupwhilewaiting() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldPwrupwhilewaitingMask) != 0
}

// RegisterInteType Interrupt Enable
type RegisterInteType uint32

func (r *RegisterInteType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInteType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInteType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInteType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInteType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInteFieldVregoutputlowShift = 0
	RegisterInteFieldVregoutputlowMask  = 0x1
)

func (r *RegisterInteType) GetVregoutputlow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldVregoutputlowMask) != 0
}

func (r *RegisterInteType) SetVregoutputlow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldVregoutputlowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldVregoutputlowMask)
	}
}

const (
	RegisterInteFieldTimerShift = 1
	RegisterInteFieldTimerMask  = 0x2
)

func (r *RegisterInteType) GetTimer() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldTimerMask) != 0
}

func (r *RegisterInteType) SetTimer(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldTimerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldTimerMask)
	}
}

const (
	RegisterInteFieldStatereqignoredShift = 2
	RegisterInteFieldStatereqignoredMask  = 0x4
)

// GetStatereqignored Source is state.req_ignored
func (r *RegisterInteType) GetStatereqignored() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldStatereqignoredMask) != 0
}

// SetStatereqignored Source is state.req_ignored
func (r *RegisterInteType) SetStatereqignored(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldStatereqignoredMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldStatereqignoredMask)
	}
}

const (
	RegisterInteFieldPwrupwhilewaitingShift = 3
	RegisterInteFieldPwrupwhilewaitingMask  = 0x8
)

// GetPwrupwhilewaiting Source is state.pwrup_while_waiting
func (r *RegisterInteType) GetPwrupwhilewaiting() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldPwrupwhilewaitingMask) != 0
}

// SetPwrupwhilewaiting Source is state.pwrup_while_waiting
func (r *RegisterInteType) SetPwrupwhilewaiting(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldPwrupwhilewaitingMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldPwrupwhilewaitingMask)
	}
}

// RegisterIntfType Interrupt Force
type RegisterIntfType uint32

func (r *RegisterIntfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntfFieldVregoutputlowShift = 0
	RegisterIntfFieldVregoutputlowMask  = 0x1
)

func (r *RegisterIntfType) GetVregoutputlow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldVregoutputlowMask) != 0
}

func (r *RegisterIntfType) SetVregoutputlow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldVregoutputlowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldVregoutputlowMask)
	}
}

const (
	RegisterIntfFieldTimerShift = 1
	RegisterIntfFieldTimerMask  = 0x2
)

func (r *RegisterIntfType) GetTimer() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldTimerMask) != 0
}

func (r *RegisterIntfType) SetTimer(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldTimerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldTimerMask)
	}
}

const (
	RegisterIntfFieldStatereqignoredShift = 2
	RegisterIntfFieldStatereqignoredMask  = 0x4
)

// GetStatereqignored Source is state.req_ignored
func (r *RegisterIntfType) GetStatereqignored() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldStatereqignoredMask) != 0
}

// SetStatereqignored Source is state.req_ignored
func (r *RegisterIntfType) SetStatereqignored(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldStatereqignoredMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldStatereqignoredMask)
	}
}

const (
	RegisterIntfFieldPwrupwhilewaitingShift = 3
	RegisterIntfFieldPwrupwhilewaitingMask  = 0x8
)

// GetPwrupwhilewaiting Source is state.pwrup_while_waiting
func (r *RegisterIntfType) GetPwrupwhilewaiting() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldPwrupwhilewaitingMask) != 0
}

// SetPwrupwhilewaiting Source is state.pwrup_while_waiting
func (r *RegisterIntfType) SetPwrupwhilewaiting(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldPwrupwhilewaitingMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldPwrupwhilewaitingMask)
	}
}

// RegisterIntsType Interrupt status after masking & forcing
type RegisterIntsType uint32

func (r *RegisterIntsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntsFieldVregoutputlowShift = 0
	RegisterIntsFieldVregoutputlowMask  = 0x1
)

func (r *RegisterIntsType) GetVregoutputlow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldVregoutputlowMask) != 0
}

const (
	RegisterIntsFieldTimerShift = 1
	RegisterIntsFieldTimerMask  = 0x2
)

func (r *RegisterIntsType) GetTimer() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldTimerMask) != 0
}

const (
	RegisterIntsFieldStatereqignoredShift = 2
	RegisterIntsFieldStatereqignoredMask  = 0x4
)

// GetStatereqignored Source is state.req_ignored
func (r *RegisterIntsType) GetStatereqignored() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldStatereqignoredMask) != 0
}

const (
	RegisterIntsFieldPwrupwhilewaitingShift = 3
	RegisterIntsFieldPwrupwhilewaitingMask  = 0x8
)

// GetPwrupwhilewaiting Source is state.pwrup_while_waiting
func (r *RegisterIntsType) GetPwrupwhilewaiting() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldPwrupwhilewaitingMask) != 0
}
