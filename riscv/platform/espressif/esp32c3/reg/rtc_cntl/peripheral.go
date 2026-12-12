//go:build riscv && rv32 && rv32imc && esp32c3

package rtc_cntl

import (
	"unsafe"
	"volatile"
)

var (
	RtcCntl = (*_rtcCntl)(unsafe.Pointer(uintptr(0x60008000)))
)

type _rtcCntl struct {
	Options0         RegisterOptions0Type
	Slptimer0        RegisterSlptimer0Type
	Slptimer1        RegisterSlptimer1Type
	Timeupdate       RegisterTimeupdateType
	Timelow0         RegisterTimelow0Type
	Timehigh0        RegisterTimehigh0Type
	State0           RegisterState0Type
	Timer1           RegisterTimer1Type
	Timer2           RegisterTimer2Type
	Timer3           RegisterTimer3Type
	Timer4           RegisterTimer4Type
	Timer5           RegisterTimer5Type
	Timer6           RegisterTimer6Type
	Anaconf          RegisterAnaconfType
	Resetstate       RegisterResetstateType
	Wakeupstate      RegisterWakeupstateType
	Intenartc        RegisterIntenartcType
	Intrawrtc        RegisterIntrawrtcType
	Intstrtc         RegisterIntstrtcType
	Intclrrtc        RegisterIntclrrtcType
	Store0           RegisterStore0Type
	Store1           RegisterStore1Type
	Store2           RegisterStore2Type
	Store3           RegisterStore3Type
	Extxtlconf       RegisterExtxtlconfType
	Extwakeupconf    RegisterExtwakeupconfType
	Slprejectconf    RegisterSlprejectconfType
	Cpuperiodconf    RegisterCpuperiodconfType
	Clkconf          RegisterClkconfType
	Slowclkconf      RegisterSlowclkconfType
	Sdioconf         RegisterSdioconfType
	Biasconf         RegisterBiasconfType
	Rtccntl          RegisterRtccntlType
	Pwc              RegisterPwcType
	Digpwc           RegisterDigpwcType
	Digiso           RegisterDigisoType
	Wdtconfig0       RegisterWdtconfig0Type
	Wdtconfig1       RegisterWdtconfig1Type
	Wdtconfig2       RegisterWdtconfig2Type
	Wdtconfig3       RegisterWdtconfig3Type
	Wdtconfig4       RegisterWdtconfig4Type
	Wdtfeed          RegisterWdtfeedType
	Wdtwprotect      RegisterWdtwprotectType
	Swdconf          RegisterSwdconfType
	Swdwprotect      RegisterSwdwprotectType
	Swcpustall       RegisterSwcpustallType
	Store4           RegisterStore4Type
	Store5           RegisterStore5Type
	Store6           RegisterStore6Type
	Store7           RegisterStore7Type
	Lowpowerst       RegisterLowpowerstType
	Diag0            RegisterDiag0Type
	Padhold          RegisterPadholdType
	Digpadhold       RegisterDigpadholdType
	Brownout         RegisterBrownoutType
	Timelow1         RegisterTimelow1Type
	Timehigh1        RegisterTimehigh1Type
	Xtal32kclkfactor RegisterXtal32kclkfactorType
	Xtal32kconf      RegisterXtal32kconfType
	Usbconf          RegisterUsbconfType
	Slprejectcause   RegisterSlprejectcauseType
	Option1          RegisterOption1Type
	Slpwakeupcause   RegisterSlpwakeupcauseType
	Ulpcptimer1      RegisterUlpcptimer1Type
	Intenartcw1ts    RegisterIntenartcw1tsType
	Intenartcw1tc    RegisterIntenartcw1tcType
	Retentionctrl    RegisterRetentionctrlType
	Fibsel           RegisterFibselType
	Gpiowakeup       RegisterGpiowakeupType
	Dbgsel           RegisterDbgselType
	Dbgmap           RegisterDbgmapType
	Sensorctrl       RegisterSensorctrlType
	Dbgsarsel        RegisterDbgsarselType
	Pgctrl           RegisterPgctrlType
	_                [212]byte
	Date             RegisterDateType
}

// RegisterOptions0Type rtc configure register
type RegisterOptions0Type uint32

func (r *RegisterOptions0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOptions0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOptions0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOptions0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOptions0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOptions0FieldSwstallappcpuc0Shift = 0
	RegisterOptions0FieldSwstallappcpuc0Mask  = 0x3
)

// GetSwstallappcpuc0 {reg_sw_stall_appcpu_c1[5:0], reg_sw_stall_appcpu_c0[1:0]} == 0x86 will stall APP CPU
func (r *RegisterOptions0Type) GetSwstallappcpuc0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldSwstallappcpuc0Mask) >> RegisterOptions0FieldSwstallappcpuc0Shift)
}

// SetSwstallappcpuc0 {reg_sw_stall_appcpu_c1[5:0], reg_sw_stall_appcpu_c0[1:0]} == 0x86 will stall APP CPU
func (r *RegisterOptions0Type) SetSwstallappcpuc0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldSwstallappcpuc0Mask)|(uint32(value)<<RegisterOptions0FieldSwstallappcpuc0Shift))
}

const (
	RegisterOptions0FieldSwstallprocpuc0Shift = 2
	RegisterOptions0FieldSwstallprocpuc0Mask  = 0xc
)

// GetSwstallprocpuc0 {reg_sw_stall_procpu_c1[5:0], reg_sw_stall_procpu_c0[1:0]} == 0x86 will stall PRO CPU
func (r *RegisterOptions0Type) GetSwstallprocpuc0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldSwstallprocpuc0Mask) >> RegisterOptions0FieldSwstallprocpuc0Shift)
}

// SetSwstallprocpuc0 {reg_sw_stall_procpu_c1[5:0], reg_sw_stall_procpu_c0[1:0]} == 0x86 will stall PRO CPU
func (r *RegisterOptions0Type) SetSwstallprocpuc0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldSwstallprocpuc0Mask)|(uint32(value)<<RegisterOptions0FieldSwstallprocpuc0Shift))
}

const (
	RegisterOptions0FieldSwappcpurstShift = 4
	RegisterOptions0FieldSwappcpurstMask  = 0x10
)

// SetSwappcpurst APP CPU SW reset
func (r *RegisterOptions0Type) SetSwappcpurst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOptions0FieldSwappcpurstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldSwappcpurstMask)
	}
}

const (
	RegisterOptions0FieldSwprocpurstShift = 5
	RegisterOptions0FieldSwprocpurstMask  = 0x20
)

// SetSwprocpurst PRO CPU SW reset
func (r *RegisterOptions0Type) SetSwprocpurst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOptions0FieldSwprocpurstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldSwprocpurstMask)
	}
}

const (
	RegisterOptions0FieldBbi2cforcepdShift = 6
	RegisterOptions0FieldBbi2cforcepdMask  = 0x40
)

// GetBbi2cforcepd BB_I2C force power down
func (r *RegisterOptions0Type) GetBbi2cforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldBbi2cforcepdMask) != 0
}

// SetBbi2cforcepd BB_I2C force power down
func (r *RegisterOptions0Type) SetBbi2cforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOptions0FieldBbi2cforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldBbi2cforcepdMask)
	}
}

const (
	RegisterOptions0FieldBbi2cforcepuShift = 7
	RegisterOptions0FieldBbi2cforcepuMask  = 0x80
)

// GetBbi2cforcepu BB_I2C force power up
func (r *RegisterOptions0Type) GetBbi2cforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldBbi2cforcepuMask) != 0
}

// SetBbi2cforcepu BB_I2C force power up
func (r *RegisterOptions0Type) SetBbi2cforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOptions0FieldBbi2cforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldBbi2cforcepuMask)
	}
}

const (
	RegisterOptions0FieldBbplli2cforcepdShift = 8
	RegisterOptions0FieldBbplli2cforcepdMask  = 0x100
)

// GetBbplli2cforcepd BB_PLL _I2C force power down
func (r *RegisterOptions0Type) GetBbplli2cforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldBbplli2cforcepdMask) != 0
}

// SetBbplli2cforcepd BB_PLL _I2C force power down
func (r *RegisterOptions0Type) SetBbplli2cforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOptions0FieldBbplli2cforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldBbplli2cforcepdMask)
	}
}

const (
	RegisterOptions0FieldBbplli2cforcepuShift = 9
	RegisterOptions0FieldBbplli2cforcepuMask  = 0x200
)

// GetBbplli2cforcepu BB_PLL_I2C force power up
func (r *RegisterOptions0Type) GetBbplli2cforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldBbplli2cforcepuMask) != 0
}

// SetBbplli2cforcepu BB_PLL_I2C force power up
func (r *RegisterOptions0Type) SetBbplli2cforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOptions0FieldBbplli2cforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldBbplli2cforcepuMask)
	}
}

const (
	RegisterOptions0FieldBbpllforcepdShift = 10
	RegisterOptions0FieldBbpllforcepdMask  = 0x400
)

// GetBbpllforcepd BB_PLL force power down
func (r *RegisterOptions0Type) GetBbpllforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldBbpllforcepdMask) != 0
}

// SetBbpllforcepd BB_PLL force power down
func (r *RegisterOptions0Type) SetBbpllforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOptions0FieldBbpllforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldBbpllforcepdMask)
	}
}

const (
	RegisterOptions0FieldBbpllforcepuShift = 11
	RegisterOptions0FieldBbpllforcepuMask  = 0x800
)

// GetBbpllforcepu BB_PLL force power up
func (r *RegisterOptions0Type) GetBbpllforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldBbpllforcepuMask) != 0
}

// SetBbpllforcepu BB_PLL force power up
func (r *RegisterOptions0Type) SetBbpllforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOptions0FieldBbpllforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldBbpllforcepuMask)
	}
}

const (
	RegisterOptions0FieldXtlforcepdShift = 12
	RegisterOptions0FieldXtlforcepdMask  = 0x1000
)

// GetXtlforcepd crystall force power down
func (r *RegisterOptions0Type) GetXtlforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldXtlforcepdMask) != 0
}

// SetXtlforcepd crystall force power down
func (r *RegisterOptions0Type) SetXtlforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOptions0FieldXtlforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldXtlforcepdMask)
	}
}

const (
	RegisterOptions0FieldXtlforcepuShift = 13
	RegisterOptions0FieldXtlforcepuMask  = 0x2000
)

// GetXtlforcepu crystall force power up
func (r *RegisterOptions0Type) GetXtlforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldXtlforcepuMask) != 0
}

// SetXtlforcepu crystall force power up
func (r *RegisterOptions0Type) SetXtlforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOptions0FieldXtlforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldXtlforcepuMask)
	}
}

const (
	RegisterOptions0FieldXtlenwaitShift = 14
	RegisterOptions0FieldXtlenwaitMask  = 0x3c000
)

// GetXtlenwait wait bias_sleep and current source wakeup
func (r *RegisterOptions0Type) GetXtlenwait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldXtlenwaitMask) >> RegisterOptions0FieldXtlenwaitShift)
}

// SetXtlenwait wait bias_sleep and current source wakeup
func (r *RegisterOptions0Type) SetXtlenwait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldXtlenwaitMask)|(uint32(value)<<RegisterOptions0FieldXtlenwaitShift))
}

const (
	RegisterOptions0FieldXtlextctrselShift = 20
	RegisterOptions0FieldXtlextctrselMask  = 0x700000
)

// GetXtlextctrsel analog configure
func (r *RegisterOptions0Type) GetXtlextctrsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldXtlextctrselMask) >> RegisterOptions0FieldXtlextctrselShift)
}

// SetXtlextctrsel analog configure
func (r *RegisterOptions0Type) SetXtlextctrsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldXtlextctrselMask)|(uint32(value)<<RegisterOptions0FieldXtlextctrselShift))
}

const (
	RegisterOptions0FieldXtlforceisoShift = 23
	RegisterOptions0FieldXtlforceisoMask  = 0x800000
)

// GetXtlforceiso analog configure
func (r *RegisterOptions0Type) GetXtlforceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldXtlforceisoMask) != 0
}

// SetXtlforceiso analog configure
func (r *RegisterOptions0Type) SetXtlforceiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOptions0FieldXtlforceisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldXtlforceisoMask)
	}
}

const (
	RegisterOptions0FieldPllforceisoShift = 24
	RegisterOptions0FieldPllforceisoMask  = 0x1000000
)

// GetPllforceiso analog configure
func (r *RegisterOptions0Type) GetPllforceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldPllforceisoMask) != 0
}

// SetPllforceiso analog configure
func (r *RegisterOptions0Type) SetPllforceiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOptions0FieldPllforceisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldPllforceisoMask)
	}
}

const (
	RegisterOptions0FieldAnalogforceisoShift = 25
	RegisterOptions0FieldAnalogforceisoMask  = 0x2000000
)

// GetAnalogforceiso analog configure
func (r *RegisterOptions0Type) GetAnalogforceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldAnalogforceisoMask) != 0
}

// SetAnalogforceiso analog configure
func (r *RegisterOptions0Type) SetAnalogforceiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOptions0FieldAnalogforceisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldAnalogforceisoMask)
	}
}

const (
	RegisterOptions0FieldXtlforcenoisoShift = 26
	RegisterOptions0FieldXtlforcenoisoMask  = 0x4000000
)

// GetXtlforcenoiso analog configure
func (r *RegisterOptions0Type) GetXtlforcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldXtlforcenoisoMask) != 0
}

// SetXtlforcenoiso analog configure
func (r *RegisterOptions0Type) SetXtlforcenoiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOptions0FieldXtlforcenoisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldXtlforcenoisoMask)
	}
}

const (
	RegisterOptions0FieldPllforcenoisoShift = 27
	RegisterOptions0FieldPllforcenoisoMask  = 0x8000000
)

// GetPllforcenoiso analog configure
func (r *RegisterOptions0Type) GetPllforcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldPllforcenoisoMask) != 0
}

// SetPllforcenoiso analog configure
func (r *RegisterOptions0Type) SetPllforcenoiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOptions0FieldPllforcenoisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldPllforcenoisoMask)
	}
}

const (
	RegisterOptions0FieldAnalogforcenoisoShift = 28
	RegisterOptions0FieldAnalogforcenoisoMask  = 0x10000000
)

// GetAnalogforcenoiso analog configure
func (r *RegisterOptions0Type) GetAnalogforcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldAnalogforcenoisoMask) != 0
}

// SetAnalogforcenoiso analog configure
func (r *RegisterOptions0Type) SetAnalogforcenoiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOptions0FieldAnalogforcenoisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldAnalogforcenoisoMask)
	}
}

const (
	RegisterOptions0FieldDgwrapforcerstShift = 29
	RegisterOptions0FieldDgwrapforcerstMask  = 0x20000000
)

// GetDgwrapforcerst digital wrap force reset in deep sleep
func (r *RegisterOptions0Type) GetDgwrapforcerst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldDgwrapforcerstMask) != 0
}

// SetDgwrapforcerst digital wrap force reset in deep sleep
func (r *RegisterOptions0Type) SetDgwrapforcerst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOptions0FieldDgwrapforcerstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldDgwrapforcerstMask)
	}
}

const (
	RegisterOptions0FieldDgwrapforcenorstShift = 30
	RegisterOptions0FieldDgwrapforcenorstMask  = 0x40000000
)

// GetDgwrapforcenorst digital core force no reset in deep sleep
func (r *RegisterOptions0Type) GetDgwrapforcenorst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldDgwrapforcenorstMask) != 0
}

// SetDgwrapforcenorst digital core force no reset in deep sleep
func (r *RegisterOptions0Type) SetDgwrapforcenorst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOptions0FieldDgwrapforcenorstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldDgwrapforcenorstMask)
	}
}

const (
	RegisterOptions0FieldSwsysrstShift = 31
	RegisterOptions0FieldSwsysrstMask  = 0x80000000
)

// SetSwsysrst SW system reset
func (r *RegisterOptions0Type) SetSwsysrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOptions0FieldSwsysrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldSwsysrstMask)
	}
}

// RegisterSlptimer0Type rtc configure register
type RegisterSlptimer0Type uint32

func (r *RegisterSlptimer0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSlptimer0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSlptimer0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSlptimer0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSlptimer0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSlptimer0FieldSlpvalloShift = 0
	RegisterSlptimer0FieldSlpvalloMask  = 0xffffffff
)

// GetSlpvallo configure the sleep time
func (r *RegisterSlptimer0Type) GetSlpvallo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSlptimer0FieldSlpvalloMask) >> RegisterSlptimer0FieldSlpvalloShift)
}

// SetSlpvallo configure the sleep time
func (r *RegisterSlptimer0Type) SetSlpvallo(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlptimer0FieldSlpvalloMask)|(uint32(value)<<RegisterSlptimer0FieldSlpvalloShift))
}

// RegisterSlptimer1Type rtc configure register
type RegisterSlptimer1Type uint32

func (r *RegisterSlptimer1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSlptimer1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSlptimer1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSlptimer1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSlptimer1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSlptimer1FieldSlpvalhiShift = 0
	RegisterSlptimer1FieldSlpvalhiMask  = 0xffff
)

// GetSlpvalhi RTC sleep timer high 16 bits
func (r *RegisterSlptimer1Type) GetSlpvalhi() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSlptimer1FieldSlpvalhiMask) >> RegisterSlptimer1FieldSlpvalhiShift)
}

// SetSlpvalhi RTC sleep timer high 16 bits
func (r *RegisterSlptimer1Type) SetSlpvalhi(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlptimer1FieldSlpvalhiMask)|(uint32(value)<<RegisterSlptimer1FieldSlpvalhiShift))
}

const (
	RegisterSlptimer1FieldMaintimeralarmenShift = 16
	RegisterSlptimer1FieldMaintimeralarmenMask  = 0x10000
)

// SetMaintimeralarmen timer alarm enable bit
func (r *RegisterSlptimer1Type) SetMaintimeralarmen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlptimer1FieldMaintimeralarmenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlptimer1FieldMaintimeralarmenMask)
	}
}

// RegisterTimeupdateType rtc configure register
type RegisterTimeupdateType uint32

func (r *RegisterTimeupdateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimeupdateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimeupdateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimeupdateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimeupdateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimeupdateFieldTimersysstallShift = 27
	RegisterTimeupdateFieldTimersysstallMask  = 0x8000000
)

// GetTimersysstall Enable to record system stall time
func (r *RegisterTimeupdateType) GetTimersysstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimeupdateFieldTimersysstallMask) != 0
}

// SetTimersysstall Enable to record system stall time
func (r *RegisterTimeupdateType) SetTimersysstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimeupdateFieldTimersysstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimeupdateFieldTimersysstallMask)
	}
}

const (
	RegisterTimeupdateFieldTimerxtloffShift = 28
	RegisterTimeupdateFieldTimerxtloffMask  = 0x10000000
)

// GetTimerxtloff Enable to record 40M XTAL OFF time
func (r *RegisterTimeupdateType) GetTimerxtloff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimeupdateFieldTimerxtloffMask) != 0
}

// SetTimerxtloff Enable to record 40M XTAL OFF time
func (r *RegisterTimeupdateType) SetTimerxtloff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimeupdateFieldTimerxtloffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimeupdateFieldTimerxtloffMask)
	}
}

const (
	RegisterTimeupdateFieldTimersysrstShift = 29
	RegisterTimeupdateFieldTimersysrstMask  = 0x20000000
)

// GetTimersysrst enable to record system reset time
func (r *RegisterTimeupdateType) GetTimersysrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimeupdateFieldTimersysrstMask) != 0
}

// SetTimersysrst enable to record system reset time
func (r *RegisterTimeupdateType) SetTimersysrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimeupdateFieldTimersysrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimeupdateFieldTimersysrstMask)
	}
}

const (
	RegisterTimeupdateFieldTimeupdateShift = 31
	RegisterTimeupdateFieldTimeupdateMask  = 0x80000000
)

// SetTimeupdate Set 1: to update register with RTC timer
func (r *RegisterTimeupdateType) SetTimeupdate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimeupdateFieldTimeupdateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimeupdateFieldTimeupdateMask)
	}
}

// RegisterTimelow0Type rtc configure register
type RegisterTimelow0Type uint32

func (r *RegisterTimelow0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimelow0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimelow0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimelow0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimelow0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimelow0FieldTimervalue0lowShift = 0
	RegisterTimelow0FieldTimervalue0lowMask  = 0xffffffff
)

// GetTimervalue0low RTC timer low 32 bits
func (r *RegisterTimelow0Type) GetTimervalue0low() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTimelow0FieldTimervalue0lowMask) >> RegisterTimelow0FieldTimervalue0lowShift)
}

// RegisterTimehigh0Type rtc configure register
type RegisterTimehigh0Type uint32

func (r *RegisterTimehigh0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimehigh0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimehigh0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimehigh0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimehigh0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimehigh0FieldTimervalue0highShift = 0
	RegisterTimehigh0FieldTimervalue0highMask  = 0xffff
)

// GetTimervalue0high RTC timer high 16 bits
func (r *RegisterTimehigh0Type) GetTimervalue0high() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimehigh0FieldTimervalue0highMask) >> RegisterTimehigh0FieldTimervalue0highShift)
}

// RegisterState0Type rtc configure register
type RegisterState0Type uint32

func (r *RegisterState0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterState0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterState0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterState0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterState0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterState0FieldSwcpuintShift = 0
	RegisterState0FieldSwcpuintMask  = 0x1
)

// SetSwcpuint rtc software interrupt to main cpu
func (r *RegisterState0Type) SetSwcpuint(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterState0FieldSwcpuintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterState0FieldSwcpuintMask)
	}
}

const (
	RegisterState0FieldSlprejectcauseclrShift = 1
	RegisterState0FieldSlprejectcauseclrMask  = 0x2
)

// SetSlprejectcauseclr clear rtc sleep reject cause
func (r *RegisterState0Type) SetSlprejectcauseclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterState0FieldSlprejectcauseclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterState0FieldSlprejectcauseclrMask)
	}
}

const (
	RegisterState0FieldApb2rtcbridgeselShift = 22
	RegisterState0FieldApb2rtcbridgeselMask  = 0x400000
)

// GetApb2rtcbridgesel 1: APB to RTC using bridge
func (r *RegisterState0Type) GetApb2rtcbridgesel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterState0FieldApb2rtcbridgeselMask) != 0
}

// SetApb2rtcbridgesel 1: APB to RTC using bridge
func (r *RegisterState0Type) SetApb2rtcbridgesel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterState0FieldApb2rtcbridgeselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterState0FieldApb2rtcbridgeselMask)
	}
}

const (
	RegisterState0FieldSdioactiveindShift = 28
	RegisterState0FieldSdioactiveindMask  = 0x10000000
)

// GetSdioactiveind SDIO active indication
func (r *RegisterState0Type) GetSdioactiveind() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterState0FieldSdioactiveindMask) != 0
}

const (
	RegisterState0FieldSlpwakeupShift = 29
	RegisterState0FieldSlpwakeupMask  = 0x20000000
)

// GetSlpwakeup leep wakeup bit
func (r *RegisterState0Type) GetSlpwakeup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterState0FieldSlpwakeupMask) != 0
}

// SetSlpwakeup leep wakeup bit
func (r *RegisterState0Type) SetSlpwakeup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterState0FieldSlpwakeupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterState0FieldSlpwakeupMask)
	}
}

const (
	RegisterState0FieldSlprejectShift = 30
	RegisterState0FieldSlprejectMask  = 0x40000000
)

// GetSlpreject leep reject bit
func (r *RegisterState0Type) GetSlpreject() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterState0FieldSlprejectMask) != 0
}

// SetSlpreject leep reject bit
func (r *RegisterState0Type) SetSlpreject(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterState0FieldSlprejectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterState0FieldSlprejectMask)
	}
}

const (
	RegisterState0FieldSleepenShift = 31
	RegisterState0FieldSleepenMask  = 0x80000000
)

// GetSleepen sleep enable bit
func (r *RegisterState0Type) GetSleepen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterState0FieldSleepenMask) != 0
}

// SetSleepen sleep enable bit
func (r *RegisterState0Type) SetSleepen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterState0FieldSleepenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterState0FieldSleepenMask)
	}
}

// RegisterTimer1Type rtc configure register
type RegisterTimer1Type uint32

func (r *RegisterTimer1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimer1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimer1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimer1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer1FieldCpustallenShift = 0
	RegisterTimer1FieldCpustallenMask  = 0x1
)

// GetCpustallen CPU stall enable bit
func (r *RegisterTimer1Type) GetCpustallen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer1FieldCpustallenMask) != 0
}

// SetCpustallen CPU stall enable bit
func (r *RegisterTimer1Type) SetCpustallen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimer1FieldCpustallenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimer1FieldCpustallenMask)
	}
}

const (
	RegisterTimer1FieldCpustallwaitShift = 1
	RegisterTimer1FieldCpustallwaitMask  = 0x3e
)

// GetCpustallwait CPU stall wait cycles in fast_clk_rtc
func (r *RegisterTimer1Type) GetCpustallwait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer1FieldCpustallwaitMask) >> RegisterTimer1FieldCpustallwaitShift)
}

// SetCpustallwait CPU stall wait cycles in fast_clk_rtc
func (r *RegisterTimer1Type) SetCpustallwait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer1FieldCpustallwaitMask)|(uint32(value)<<RegisterTimer1FieldCpustallwaitShift))
}

const (
	RegisterTimer1FieldCk8mwaitShift = 6
	RegisterTimer1FieldCk8mwaitMask  = 0x3fc0
)

// GetCk8mwait CK8M wait cycles in slow_clk_rtc
func (r *RegisterTimer1Type) GetCk8mwait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer1FieldCk8mwaitMask) >> RegisterTimer1FieldCk8mwaitShift)
}

// SetCk8mwait CK8M wait cycles in slow_clk_rtc
func (r *RegisterTimer1Type) SetCk8mwait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer1FieldCk8mwaitMask)|(uint32(value)<<RegisterTimer1FieldCk8mwaitShift))
}

const (
	RegisterTimer1FieldXtlbufwaitShift = 14
	RegisterTimer1FieldXtlbufwaitMask  = 0xffc000
)

// GetXtlbufwait XTAL wait cycles in slow_clk_rtc
func (r *RegisterTimer1Type) GetXtlbufwait() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer1FieldXtlbufwaitMask) >> RegisterTimer1FieldXtlbufwaitShift)
}

// SetXtlbufwait XTAL wait cycles in slow_clk_rtc
func (r *RegisterTimer1Type) SetXtlbufwait(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer1FieldXtlbufwaitMask)|(uint32(value)<<RegisterTimer1FieldXtlbufwaitShift))
}

const (
	RegisterTimer1FieldPllbufwaitShift = 24
	RegisterTimer1FieldPllbufwaitMask  = 0xff000000
)

// GetPllbufwait PLL wait cycles in slow_clk_rtc
func (r *RegisterTimer1Type) GetPllbufwait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer1FieldPllbufwaitMask) >> RegisterTimer1FieldPllbufwaitShift)
}

// SetPllbufwait PLL wait cycles in slow_clk_rtc
func (r *RegisterTimer1Type) SetPllbufwait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer1FieldPllbufwaitMask)|(uint32(value)<<RegisterTimer1FieldPllbufwaitShift))
}

// RegisterTimer2Type rtc configure register
type RegisterTimer2Type uint32

func (r *RegisterTimer2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimer2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimer2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimer2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer2FieldMintimeck8moffShift = 24
	RegisterTimer2FieldMintimeck8moffMask  = 0xff000000
)

// GetMintimeck8moff minimal cycles in slow_clk_rtc for CK8M in power down state
func (r *RegisterTimer2Type) GetMintimeck8moff() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer2FieldMintimeck8moffMask) >> RegisterTimer2FieldMintimeck8moffShift)
}

// SetMintimeck8moff minimal cycles in slow_clk_rtc for CK8M in power down state
func (r *RegisterTimer2Type) SetMintimeck8moff(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer2FieldMintimeck8moffMask)|(uint32(value)<<RegisterTimer2FieldMintimeck8moffShift))
}

// RegisterTimer3Type rtc configure register
type RegisterTimer3Type uint32

func (r *RegisterTimer3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimer3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimer3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimer3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer3FieldWifiwaittimerShift = 0
	RegisterTimer3FieldWifiwaittimerMask  = 0x1ff
)

// GetWifiwaittimer wifi power domain wakeup time
func (r *RegisterTimer3Type) GetWifiwaittimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer3FieldWifiwaittimerMask) >> RegisterTimer3FieldWifiwaittimerShift)
}

// SetWifiwaittimer wifi power domain wakeup time
func (r *RegisterTimer3Type) SetWifiwaittimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer3FieldWifiwaittimerMask)|(uint32(value)<<RegisterTimer3FieldWifiwaittimerShift))
}

const (
	RegisterTimer3FieldWifipoweruptimerShift = 9
	RegisterTimer3FieldWifipoweruptimerMask  = 0xfe00
)

// GetWifipoweruptimer wifi power domain power on time
func (r *RegisterTimer3Type) GetWifipoweruptimer() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer3FieldWifipoweruptimerMask) >> RegisterTimer3FieldWifipoweruptimerShift)
}

// SetWifipoweruptimer wifi power domain power on time
func (r *RegisterTimer3Type) SetWifipoweruptimer(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer3FieldWifipoweruptimerMask)|(uint32(value)<<RegisterTimer3FieldWifipoweruptimerShift))
}

const (
	RegisterTimer3FieldBtwaittimerShift = 16
	RegisterTimer3FieldBtwaittimerMask  = 0x1ff0000
)

// GetBtwaittimer bt power domain wakeup time
func (r *RegisterTimer3Type) GetBtwaittimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer3FieldBtwaittimerMask) >> RegisterTimer3FieldBtwaittimerShift)
}

// SetBtwaittimer bt power domain wakeup time
func (r *RegisterTimer3Type) SetBtwaittimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer3FieldBtwaittimerMask)|(uint32(value)<<RegisterTimer3FieldBtwaittimerShift))
}

const (
	RegisterTimer3FieldBtpoweruptimerShift = 25
	RegisterTimer3FieldBtpoweruptimerMask  = 0xfe000000
)

// GetBtpoweruptimer bt power domain power on time
func (r *RegisterTimer3Type) GetBtpoweruptimer() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer3FieldBtpoweruptimerMask) >> RegisterTimer3FieldBtpoweruptimerShift)
}

// SetBtpoweruptimer bt power domain power on time
func (r *RegisterTimer3Type) SetBtpoweruptimer(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer3FieldBtpoweruptimerMask)|(uint32(value)<<RegisterTimer3FieldBtpoweruptimerShift))
}

// RegisterTimer4Type rtc configure register
type RegisterTimer4Type uint32

func (r *RegisterTimer4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimer4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimer4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimer4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer4FieldCputopwaittimerShift = 0
	RegisterTimer4FieldCputopwaittimerMask  = 0x1ff
)

// GetCputopwaittimer cpu top power domain wakeup time
func (r *RegisterTimer4Type) GetCputopwaittimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer4FieldCputopwaittimerMask) >> RegisterTimer4FieldCputopwaittimerShift)
}

// SetCputopwaittimer cpu top power domain wakeup time
func (r *RegisterTimer4Type) SetCputopwaittimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer4FieldCputopwaittimerMask)|(uint32(value)<<RegisterTimer4FieldCputopwaittimerShift))
}

const (
	RegisterTimer4FieldCputoppoweruptimerShift = 9
	RegisterTimer4FieldCputoppoweruptimerMask  = 0xfe00
)

// GetCputoppoweruptimer cpu top power domain power on time
func (r *RegisterTimer4Type) GetCputoppoweruptimer() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer4FieldCputoppoweruptimerMask) >> RegisterTimer4FieldCputoppoweruptimerShift)
}

// SetCputoppoweruptimer cpu top power domain power on time
func (r *RegisterTimer4Type) SetCputoppoweruptimer(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer4FieldCputoppoweruptimerMask)|(uint32(value)<<RegisterTimer4FieldCputoppoweruptimerShift))
}

const (
	RegisterTimer4FieldDgwrapwaittimerShift = 16
	RegisterTimer4FieldDgwrapwaittimerMask  = 0x1ff0000
)

// GetDgwrapwaittimer digital wrap power domain wakeup time
func (r *RegisterTimer4Type) GetDgwrapwaittimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer4FieldDgwrapwaittimerMask) >> RegisterTimer4FieldDgwrapwaittimerShift)
}

// SetDgwrapwaittimer digital wrap power domain wakeup time
func (r *RegisterTimer4Type) SetDgwrapwaittimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer4FieldDgwrapwaittimerMask)|(uint32(value)<<RegisterTimer4FieldDgwrapwaittimerShift))
}

const (
	RegisterTimer4FieldDgwrappoweruptimerShift = 25
	RegisterTimer4FieldDgwrappoweruptimerMask  = 0xfe000000
)

// GetDgwrappoweruptimer digital wrap power domain power on time
func (r *RegisterTimer4Type) GetDgwrappoweruptimer() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer4FieldDgwrappoweruptimerMask) >> RegisterTimer4FieldDgwrappoweruptimerShift)
}

// SetDgwrappoweruptimer digital wrap power domain power on time
func (r *RegisterTimer4Type) SetDgwrappoweruptimer(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer4FieldDgwrappoweruptimerMask)|(uint32(value)<<RegisterTimer4FieldDgwrappoweruptimerShift))
}

// RegisterTimer5Type rtc configure register
type RegisterTimer5Type uint32

func (r *RegisterTimer5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimer5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimer5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimer5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer5FieldMinslpvalShift = 8
	RegisterTimer5FieldMinslpvalMask  = 0xff00
)

// GetMinslpval minimal sleep cycles in slow_clk_rtc
func (r *RegisterTimer5Type) GetMinslpval() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer5FieldMinslpvalMask) >> RegisterTimer5FieldMinslpvalShift)
}

// SetMinslpval minimal sleep cycles in slow_clk_rtc
func (r *RegisterTimer5Type) SetMinslpval(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer5FieldMinslpvalMask)|(uint32(value)<<RegisterTimer5FieldMinslpvalShift))
}

// RegisterTimer6Type rtc configure register
type RegisterTimer6Type uint32

func (r *RegisterTimer6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimer6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimer6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimer6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer6FieldDgperiwaittimerShift = 16
	RegisterTimer6FieldDgperiwaittimerMask  = 0x1ff0000
)

// GetDgperiwaittimer digital peri power domain wakeup time
func (r *RegisterTimer6Type) GetDgperiwaittimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer6FieldDgperiwaittimerMask) >> RegisterTimer6FieldDgperiwaittimerShift)
}

// SetDgperiwaittimer digital peri power domain wakeup time
func (r *RegisterTimer6Type) SetDgperiwaittimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer6FieldDgperiwaittimerMask)|(uint32(value)<<RegisterTimer6FieldDgperiwaittimerShift))
}

const (
	RegisterTimer6FieldDgperipoweruptimerShift = 25
	RegisterTimer6FieldDgperipoweruptimerMask  = 0xfe000000
)

// GetDgperipoweruptimer digital peri power domain power on time
func (r *RegisterTimer6Type) GetDgperipoweruptimer() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer6FieldDgperipoweruptimerMask) >> RegisterTimer6FieldDgperipoweruptimerShift)
}

// SetDgperipoweruptimer digital peri power domain power on time
func (r *RegisterTimer6Type) SetDgperipoweruptimer(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer6FieldDgperipoweruptimerMask)|(uint32(value)<<RegisterTimer6FieldDgperipoweruptimerShift))
}

// RegisterAnaconfType rtc configure register
type RegisterAnaconfType uint32

func (r *RegisterAnaconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAnaconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAnaconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAnaconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAnaconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAnaconfFieldResetporforcepdShift = 18
	RegisterAnaconfFieldResetporforcepdMask  = 0x40000
)

// GetResetporforcepd force no bypass i2c power on reset
func (r *RegisterAnaconfType) GetResetporforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldResetporforcepdMask) != 0
}

// SetResetporforcepd force no bypass i2c power on reset
func (r *RegisterAnaconfType) SetResetporforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAnaconfFieldResetporforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAnaconfFieldResetporforcepdMask)
	}
}

const (
	RegisterAnaconfFieldResetporforcepuShift = 19
	RegisterAnaconfFieldResetporforcepuMask  = 0x80000
)

// GetResetporforcepu force bypass i2c power on reset
func (r *RegisterAnaconfType) GetResetporforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldResetporforcepuMask) != 0
}

// SetResetporforcepu force bypass i2c power on reset
func (r *RegisterAnaconfType) SetResetporforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAnaconfFieldResetporforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAnaconfFieldResetporforcepuMask)
	}
}

const (
	RegisterAnaconfFieldGlitchrstenShift = 20
	RegisterAnaconfFieldGlitchrstenMask  = 0x100000
)

// GetGlitchrsten enable glitch reset
func (r *RegisterAnaconfType) GetGlitchrsten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldGlitchrstenMask) != 0
}

// SetGlitchrsten enable glitch reset
func (r *RegisterAnaconfType) SetGlitchrsten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAnaconfFieldGlitchrstenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAnaconfFieldGlitchrstenMask)
	}
}

const (
	RegisterAnaconfFieldSari2cpuShift = 22
	RegisterAnaconfFieldSari2cpuMask  = 0x400000
)

// GetSari2cpu PLLA force power up
func (r *RegisterAnaconfType) GetSari2cpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldSari2cpuMask) != 0
}

// SetSari2cpu PLLA force power up
func (r *RegisterAnaconfType) SetSari2cpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAnaconfFieldSari2cpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAnaconfFieldSari2cpuMask)
	}
}

const (
	RegisterAnaconfFieldPllaforcepdShift = 23
	RegisterAnaconfFieldPllaforcepdMask  = 0x800000
)

// GetPllaforcepd PLLA force power down
func (r *RegisterAnaconfType) GetPllaforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldPllaforcepdMask) != 0
}

// SetPllaforcepd PLLA force power down
func (r *RegisterAnaconfType) SetPllaforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAnaconfFieldPllaforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAnaconfFieldPllaforcepdMask)
	}
}

const (
	RegisterAnaconfFieldPllaforcepuShift = 24
	RegisterAnaconfFieldPllaforcepuMask  = 0x1000000
)

// GetPllaforcepu PLLA force power up
func (r *RegisterAnaconfType) GetPllaforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldPllaforcepuMask) != 0
}

// SetPllaforcepu PLLA force power up
func (r *RegisterAnaconfType) SetPllaforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAnaconfFieldPllaforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAnaconfFieldPllaforcepuMask)
	}
}

const (
	RegisterAnaconfFieldBbpllcalslpstartShift = 25
	RegisterAnaconfFieldBbpllcalslpstartMask  = 0x2000000
)

// GetBbpllcalslpstart start BBPLL calibration during sleep
func (r *RegisterAnaconfType) GetBbpllcalslpstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldBbpllcalslpstartMask) != 0
}

// SetBbpllcalslpstart start BBPLL calibration during sleep
func (r *RegisterAnaconfType) SetBbpllcalslpstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAnaconfFieldBbpllcalslpstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAnaconfFieldBbpllcalslpstartMask)
	}
}

const (
	RegisterAnaconfFieldPvtmonpuShift = 26
	RegisterAnaconfFieldPvtmonpuMask  = 0x4000000
)

// GetPvtmonpu 1: PVTMON power up
func (r *RegisterAnaconfType) GetPvtmonpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldPvtmonpuMask) != 0
}

// SetPvtmonpu 1: PVTMON power up
func (r *RegisterAnaconfType) SetPvtmonpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAnaconfFieldPvtmonpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAnaconfFieldPvtmonpuMask)
	}
}

const (
	RegisterAnaconfFieldTxrfi2cpuShift = 27
	RegisterAnaconfFieldTxrfi2cpuMask  = 0x8000000
)

// GetTxrfi2cpu 1: TXRF_I2C power up
func (r *RegisterAnaconfType) GetTxrfi2cpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldTxrfi2cpuMask) != 0
}

// SetTxrfi2cpu 1: TXRF_I2C power up
func (r *RegisterAnaconfType) SetTxrfi2cpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAnaconfFieldTxrfi2cpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAnaconfFieldTxrfi2cpuMask)
	}
}

const (
	RegisterAnaconfFieldRfrxpbuspuShift = 28
	RegisterAnaconfFieldRfrxpbuspuMask  = 0x10000000
)

// GetRfrxpbuspu 1: RFRX_PBUS power up
func (r *RegisterAnaconfType) GetRfrxpbuspu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldRfrxpbuspuMask) != 0
}

// SetRfrxpbuspu 1: RFRX_PBUS power up
func (r *RegisterAnaconfType) SetRfrxpbuspu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAnaconfFieldRfrxpbuspuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAnaconfFieldRfrxpbuspuMask)
	}
}

const (
	RegisterAnaconfFieldCkgeni2cpuShift = 30
	RegisterAnaconfFieldCkgeni2cpuMask  = 0x40000000
)

// GetCkgeni2cpu 1: CKGEN_I2C power up
func (r *RegisterAnaconfType) GetCkgeni2cpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldCkgeni2cpuMask) != 0
}

// SetCkgeni2cpu 1: CKGEN_I2C power up
func (r *RegisterAnaconfType) SetCkgeni2cpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAnaconfFieldCkgeni2cpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAnaconfFieldCkgeni2cpuMask)
	}
}

const (
	RegisterAnaconfFieldPlli2cpuShift = 31
	RegisterAnaconfFieldPlli2cpuMask  = 0x80000000
)

// GetPlli2cpu power up pll i2c
func (r *RegisterAnaconfType) GetPlli2cpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldPlli2cpuMask) != 0
}

// SetPlli2cpu power up pll i2c
func (r *RegisterAnaconfType) SetPlli2cpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAnaconfFieldPlli2cpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAnaconfFieldPlli2cpuMask)
	}
}

// RegisterResetstateType rtc configure register
type RegisterResetstateType uint32

func (r *RegisterResetstateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterResetstateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterResetstateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterResetstateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterResetstateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterResetstateFieldResetcauseprocpuShift = 0
	RegisterResetstateFieldResetcauseprocpuMask  = 0x3f
)

// GetResetcauseprocpu reset cause of PRO CPU
func (r *RegisterResetstateType) GetResetcauseprocpu() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterResetstateFieldResetcauseprocpuMask) >> RegisterResetstateFieldResetcauseprocpuShift)
}

const (
	RegisterResetstateFieldResetcauseappcpuShift = 6
	RegisterResetstateFieldResetcauseappcpuMask  = 0xfc0
)

// GetResetcauseappcpu reset cause of APP CPU
func (r *RegisterResetstateType) GetResetcauseappcpu() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterResetstateFieldResetcauseappcpuMask) >> RegisterResetstateFieldResetcauseappcpuShift)
}

const (
	RegisterResetstateFieldStatvectorselappcpuShift = 12
	RegisterResetstateFieldStatvectorselappcpuMask  = 0x1000
)

// GetStatvectorselappcpu APP CPU state vector sel
func (r *RegisterResetstateType) GetStatvectorselappcpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetstateFieldStatvectorselappcpuMask) != 0
}

// SetStatvectorselappcpu APP CPU state vector sel
func (r *RegisterResetstateType) SetStatvectorselappcpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetstateFieldStatvectorselappcpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetstateFieldStatvectorselappcpuMask)
	}
}

const (
	RegisterResetstateFieldStatvectorselprocpuShift = 13
	RegisterResetstateFieldStatvectorselprocpuMask  = 0x2000
)

// GetStatvectorselprocpu PRO CPU state vector sel
func (r *RegisterResetstateType) GetStatvectorselprocpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetstateFieldStatvectorselprocpuMask) != 0
}

// SetStatvectorselprocpu PRO CPU state vector sel
func (r *RegisterResetstateType) SetStatvectorselprocpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetstateFieldStatvectorselprocpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetstateFieldStatvectorselprocpuMask)
	}
}

const (
	RegisterResetstateFieldAllresetflagprocpuShift = 14
	RegisterResetstateFieldAllresetflagprocpuMask  = 0x4000
)

// GetAllresetflagprocpu PRO CPU reset_flag
func (r *RegisterResetstateType) GetAllresetflagprocpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetstateFieldAllresetflagprocpuMask) != 0
}

const (
	RegisterResetstateFieldAllresetflagappcpuShift = 15
	RegisterResetstateFieldAllresetflagappcpuMask  = 0x8000
)

// GetAllresetflagappcpu APP CPU reset flag
func (r *RegisterResetstateType) GetAllresetflagappcpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetstateFieldAllresetflagappcpuMask) != 0
}

const (
	RegisterResetstateFieldAllresetflagclrprocpuShift = 16
	RegisterResetstateFieldAllresetflagclrprocpuMask  = 0x10000
)

// SetAllresetflagclrprocpu clear PRO CPU reset_flag
func (r *RegisterResetstateType) SetAllresetflagclrprocpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetstateFieldAllresetflagclrprocpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetstateFieldAllresetflagclrprocpuMask)
	}
}

const (
	RegisterResetstateFieldAllresetflagclrappcpuShift = 17
	RegisterResetstateFieldAllresetflagclrappcpuMask  = 0x20000
)

// SetAllresetflagclrappcpu clear APP CPU reset flag
func (r *RegisterResetstateType) SetAllresetflagclrappcpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetstateFieldAllresetflagclrappcpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetstateFieldAllresetflagclrappcpuMask)
	}
}

const (
	RegisterResetstateFieldOcdhaltonresetappcpuShift = 18
	RegisterResetstateFieldOcdhaltonresetappcpuMask  = 0x40000
)

// GetOcdhaltonresetappcpu APPCPU OcdHaltOnReset
func (r *RegisterResetstateType) GetOcdhaltonresetappcpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetstateFieldOcdhaltonresetappcpuMask) != 0
}

// SetOcdhaltonresetappcpu APPCPU OcdHaltOnReset
func (r *RegisterResetstateType) SetOcdhaltonresetappcpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetstateFieldOcdhaltonresetappcpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetstateFieldOcdhaltonresetappcpuMask)
	}
}

const (
	RegisterResetstateFieldOcdhaltonresetprocpuShift = 19
	RegisterResetstateFieldOcdhaltonresetprocpuMask  = 0x80000
)

// GetOcdhaltonresetprocpu PROCPU OcdHaltOnReset
func (r *RegisterResetstateType) GetOcdhaltonresetprocpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetstateFieldOcdhaltonresetprocpuMask) != 0
}

// SetOcdhaltonresetprocpu PROCPU OcdHaltOnReset
func (r *RegisterResetstateType) SetOcdhaltonresetprocpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetstateFieldOcdhaltonresetprocpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetstateFieldOcdhaltonresetprocpuMask)
	}
}

const (
	RegisterResetstateFieldJtagresetflagprocpuShift = 20
	RegisterResetstateFieldJtagresetflagprocpuMask  = 0x100000
)

// GetJtagresetflagprocpu configure jtag reset configure
func (r *RegisterResetstateType) GetJtagresetflagprocpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetstateFieldJtagresetflagprocpuMask) != 0
}

const (
	RegisterResetstateFieldJtagresetflagappcpuShift = 21
	RegisterResetstateFieldJtagresetflagappcpuMask  = 0x200000
)

// GetJtagresetflagappcpu configure jtag reset configure
func (r *RegisterResetstateType) GetJtagresetflagappcpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetstateFieldJtagresetflagappcpuMask) != 0
}

const (
	RegisterResetstateFieldJtagresetflagclrprocpuShift = 22
	RegisterResetstateFieldJtagresetflagclrprocpuMask  = 0x400000
)

// SetJtagresetflagclrprocpu configure jtag reset configure
func (r *RegisterResetstateType) SetJtagresetflagclrprocpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetstateFieldJtagresetflagclrprocpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetstateFieldJtagresetflagclrprocpuMask)
	}
}

const (
	RegisterResetstateFieldJtagresetflagclrappcpuShift = 23
	RegisterResetstateFieldJtagresetflagclrappcpuMask  = 0x800000
)

// SetJtagresetflagclrappcpu configure jtag reset configure
func (r *RegisterResetstateType) SetJtagresetflagclrappcpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetstateFieldJtagresetflagclrappcpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetstateFieldJtagresetflagclrappcpuMask)
	}
}

const (
	RegisterResetstateFieldDresetmaskappcpuShift = 24
	RegisterResetstateFieldDresetmaskappcpuMask  = 0x1000000
)

// GetDresetmaskappcpu configure dreset configure
func (r *RegisterResetstateType) GetDresetmaskappcpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetstateFieldDresetmaskappcpuMask) != 0
}

// SetDresetmaskappcpu configure dreset configure
func (r *RegisterResetstateType) SetDresetmaskappcpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetstateFieldDresetmaskappcpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetstateFieldDresetmaskappcpuMask)
	}
}

const (
	RegisterResetstateFieldDresetmaskprocpuShift = 25
	RegisterResetstateFieldDresetmaskprocpuMask  = 0x2000000
)

// GetDresetmaskprocpu configure dreset configure
func (r *RegisterResetstateType) GetDresetmaskprocpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetstateFieldDresetmaskprocpuMask) != 0
}

// SetDresetmaskprocpu configure dreset configure
func (r *RegisterResetstateType) SetDresetmaskprocpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetstateFieldDresetmaskprocpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetstateFieldDresetmaskprocpuMask)
	}
}

// RegisterWakeupstateType rtc configure register
type RegisterWakeupstateType uint32

func (r *RegisterWakeupstateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWakeupstateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWakeupstateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWakeupstateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWakeupstateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWakeupstateFieldWakeupenaShift = 15
	RegisterWakeupstateFieldWakeupenaMask  = 0xffff8000
)

// GetWakeupena wakeup enable bitmap
func (r *RegisterWakeupstateType) GetWakeupena() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWakeupstateFieldWakeupenaMask) >> RegisterWakeupstateFieldWakeupenaShift)
}

// SetWakeupena wakeup enable bitmap
func (r *RegisterWakeupstateType) SetWakeupena(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWakeupstateFieldWakeupenaMask)|(uint32(value)<<RegisterWakeupstateFieldWakeupenaShift))
}

// RegisterIntenartcType rtc configure register
type RegisterIntenartcType uint32

func (r *RegisterIntenartcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenartcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntenartcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntenartcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntenartcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntenartcFieldSlpwakeupintenaShift = 0
	RegisterIntenartcFieldSlpwakeupintenaMask  = 0x1
)

// GetSlpwakeupintena enable sleep wakeup interrupt
func (r *RegisterIntenartcType) GetSlpwakeupintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldSlpwakeupintenaMask) != 0
}

// SetSlpwakeupintena enable sleep wakeup interrupt
func (r *RegisterIntenartcType) SetSlpwakeupintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcFieldSlpwakeupintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcFieldSlpwakeupintenaMask)
	}
}

const (
	RegisterIntenartcFieldSlprejectintenaShift = 1
	RegisterIntenartcFieldSlprejectintenaMask  = 0x2
)

// GetSlprejectintena enable sleep reject interrupt
func (r *RegisterIntenartcType) GetSlprejectintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldSlprejectintenaMask) != 0
}

// SetSlprejectintena enable sleep reject interrupt
func (r *RegisterIntenartcType) SetSlprejectintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcFieldSlprejectintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcFieldSlprejectintenaMask)
	}
}

const (
	RegisterIntenartcFieldWdtintenaShift = 3
	RegisterIntenartcFieldWdtintenaMask  = 0x8
)

// GetWdtintena enable RTC WDT interrupt
func (r *RegisterIntenartcType) GetWdtintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldWdtintenaMask) != 0
}

// SetWdtintena enable RTC WDT interrupt
func (r *RegisterIntenartcType) SetWdtintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcFieldWdtintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcFieldWdtintenaMask)
	}
}

const (
	RegisterIntenartcFieldBrownoutintenaShift = 9
	RegisterIntenartcFieldBrownoutintenaMask  = 0x200
)

// GetBrownoutintena enable brown out interrupt
func (r *RegisterIntenartcType) GetBrownoutintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldBrownoutintenaMask) != 0
}

// SetBrownoutintena enable brown out interrupt
func (r *RegisterIntenartcType) SetBrownoutintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcFieldBrownoutintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcFieldBrownoutintenaMask)
	}
}

const (
	RegisterIntenartcFieldMaintimerintenaShift = 10
	RegisterIntenartcFieldMaintimerintenaMask  = 0x400
)

// GetMaintimerintena enable RTC main timer interrupt
func (r *RegisterIntenartcType) GetMaintimerintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldMaintimerintenaMask) != 0
}

// SetMaintimerintena enable RTC main timer interrupt
func (r *RegisterIntenartcType) SetMaintimerintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcFieldMaintimerintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcFieldMaintimerintenaMask)
	}
}

const (
	RegisterIntenartcFieldSwdintenaShift = 15
	RegisterIntenartcFieldSwdintenaMask  = 0x8000
)

// GetSwdintena enable super watch dog interrupt
func (r *RegisterIntenartcType) GetSwdintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldSwdintenaMask) != 0
}

// SetSwdintena enable super watch dog interrupt
func (r *RegisterIntenartcType) SetSwdintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcFieldSwdintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcFieldSwdintenaMask)
	}
}

const (
	RegisterIntenartcFieldXtal32kdeadintenaShift = 16
	RegisterIntenartcFieldXtal32kdeadintenaMask  = 0x10000
)

// GetXtal32kdeadintena enable xtal32k_dead interrupt
func (r *RegisterIntenartcType) GetXtal32kdeadintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldXtal32kdeadintenaMask) != 0
}

// SetXtal32kdeadintena enable xtal32k_dead interrupt
func (r *RegisterIntenartcType) SetXtal32kdeadintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcFieldXtal32kdeadintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcFieldXtal32kdeadintenaMask)
	}
}

const (
	RegisterIntenartcFieldGlitchdetintenaShift = 19
	RegisterIntenartcFieldGlitchdetintenaMask  = 0x80000
)

// GetGlitchdetintena enbale gitch det interrupt
func (r *RegisterIntenartcType) GetGlitchdetintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldGlitchdetintenaMask) != 0
}

// SetGlitchdetintena enbale gitch det interrupt
func (r *RegisterIntenartcType) SetGlitchdetintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcFieldGlitchdetintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcFieldGlitchdetintenaMask)
	}
}

const (
	RegisterIntenartcFieldBbpllcalintenaShift = 20
	RegisterIntenartcFieldBbpllcalintenaMask  = 0x100000
)

// GetBbpllcalintena enbale bbpll cal end interrupt
func (r *RegisterIntenartcType) GetBbpllcalintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldBbpllcalintenaMask) != 0
}

// SetBbpllcalintena enbale bbpll cal end interrupt
func (r *RegisterIntenartcType) SetBbpllcalintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcFieldBbpllcalintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcFieldBbpllcalintenaMask)
	}
}

// RegisterIntrawrtcType rtc configure register
type RegisterIntrawrtcType uint32

func (r *RegisterIntrawrtcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrawrtcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntrawrtcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntrawrtcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntrawrtcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrawrtcFieldSlpwakeupintrawShift = 0
	RegisterIntrawrtcFieldSlpwakeupintrawMask  = 0x1
)

// GetSlpwakeupintraw sleep wakeup interrupt raw
func (r *RegisterIntrawrtcType) GetSlpwakeupintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldSlpwakeupintrawMask) != 0
}

const (
	RegisterIntrawrtcFieldSlprejectintrawShift = 1
	RegisterIntrawrtcFieldSlprejectintrawMask  = 0x2
)

// GetSlprejectintraw sleep reject interrupt raw
func (r *RegisterIntrawrtcType) GetSlprejectintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldSlprejectintrawMask) != 0
}

const (
	RegisterIntrawrtcFieldWdtintrawShift = 3
	RegisterIntrawrtcFieldWdtintrawMask  = 0x8
)

// GetWdtintraw RTC WDT interrupt raw
func (r *RegisterIntrawrtcType) GetWdtintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldWdtintrawMask) != 0
}

const (
	RegisterIntrawrtcFieldBrownoutintrawShift = 9
	RegisterIntrawrtcFieldBrownoutintrawMask  = 0x200
)

// GetBrownoutintraw brown out interrupt raw
func (r *RegisterIntrawrtcType) GetBrownoutintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldBrownoutintrawMask) != 0
}

const (
	RegisterIntrawrtcFieldMaintimerintrawShift = 10
	RegisterIntrawrtcFieldMaintimerintrawMask  = 0x400
)

// GetMaintimerintraw RTC main timer interrupt raw
func (r *RegisterIntrawrtcType) GetMaintimerintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldMaintimerintrawMask) != 0
}

const (
	RegisterIntrawrtcFieldSwdintrawShift = 15
	RegisterIntrawrtcFieldSwdintrawMask  = 0x8000
)

// GetSwdintraw super watch dog interrupt raw
func (r *RegisterIntrawrtcType) GetSwdintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldSwdintrawMask) != 0
}

const (
	RegisterIntrawrtcFieldXtal32kdeadintrawShift = 16
	RegisterIntrawrtcFieldXtal32kdeadintrawMask  = 0x10000
)

// GetXtal32kdeadintraw xtal32k dead detection interrupt raw
func (r *RegisterIntrawrtcType) GetXtal32kdeadintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldXtal32kdeadintrawMask) != 0
}

const (
	RegisterIntrawrtcFieldGlitchdetintrawShift = 19
	RegisterIntrawrtcFieldGlitchdetintrawMask  = 0x80000
)

// GetGlitchdetintraw glitch_det_interrupt_raw
func (r *RegisterIntrawrtcType) GetGlitchdetintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldGlitchdetintrawMask) != 0
}

const (
	RegisterIntrawrtcFieldBbpllcalintrawShift = 20
	RegisterIntrawrtcFieldBbpllcalintrawMask  = 0x100000
)

// GetBbpllcalintraw bbpll cal end interrupt state
func (r *RegisterIntrawrtcType) GetBbpllcalintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldBbpllcalintrawMask) != 0
}

// RegisterIntstrtcType rtc configure register
type RegisterIntstrtcType uint32

func (r *RegisterIntstrtcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntstrtcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntstrtcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntstrtcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntstrtcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntstrtcFieldSlpwakeupintstShift = 0
	RegisterIntstrtcFieldSlpwakeupintstMask  = 0x1
)

// GetSlpwakeupintst sleep wakeup interrupt state
func (r *RegisterIntstrtcType) GetSlpwakeupintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldSlpwakeupintstMask) != 0
}

const (
	RegisterIntstrtcFieldSlprejectintstShift = 1
	RegisterIntstrtcFieldSlprejectintstMask  = 0x2
)

// GetSlprejectintst sleep reject interrupt state
func (r *RegisterIntstrtcType) GetSlprejectintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldSlprejectintstMask) != 0
}

const (
	RegisterIntstrtcFieldWdtintstShift = 3
	RegisterIntstrtcFieldWdtintstMask  = 0x8
)

// GetWdtintst RTC WDT interrupt state
func (r *RegisterIntstrtcType) GetWdtintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldWdtintstMask) != 0
}

const (
	RegisterIntstrtcFieldBrownoutintstShift = 9
	RegisterIntstrtcFieldBrownoutintstMask  = 0x200
)

// GetBrownoutintst brown out interrupt state
func (r *RegisterIntstrtcType) GetBrownoutintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldBrownoutintstMask) != 0
}

const (
	RegisterIntstrtcFieldMaintimerintstShift = 10
	RegisterIntstrtcFieldMaintimerintstMask  = 0x400
)

// GetMaintimerintst RTC main timer interrupt state
func (r *RegisterIntstrtcType) GetMaintimerintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldMaintimerintstMask) != 0
}

const (
	RegisterIntstrtcFieldSwdintstShift = 15
	RegisterIntstrtcFieldSwdintstMask  = 0x8000
)

// GetSwdintst super watch dog interrupt state
func (r *RegisterIntstrtcType) GetSwdintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldSwdintstMask) != 0
}

const (
	RegisterIntstrtcFieldXtal32kdeadintstShift = 16
	RegisterIntstrtcFieldXtal32kdeadintstMask  = 0x10000
)

// GetXtal32kdeadintst xtal32k dead detection interrupt state
func (r *RegisterIntstrtcType) GetXtal32kdeadintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldXtal32kdeadintstMask) != 0
}

const (
	RegisterIntstrtcFieldGlitchdetintstShift = 19
	RegisterIntstrtcFieldGlitchdetintstMask  = 0x80000
)

// GetGlitchdetintst glitch_det_interrupt state
func (r *RegisterIntstrtcType) GetGlitchdetintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldGlitchdetintstMask) != 0
}

const (
	RegisterIntstrtcFieldBbpllcalintstShift = 20
	RegisterIntstrtcFieldBbpllcalintstMask  = 0x100000
)

// GetBbpllcalintst bbpll cal end interrupt state
func (r *RegisterIntstrtcType) GetBbpllcalintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldBbpllcalintstMask) != 0
}

// RegisterIntclrrtcType rtc configure register
type RegisterIntclrrtcType uint32

func (r *RegisterIntclrrtcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntclrrtcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntclrrtcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntclrrtcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntclrrtcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntclrrtcFieldSlpwakeupintclrShift = 0
	RegisterIntclrrtcFieldSlpwakeupintclrMask  = 0x1
)

// SetSlpwakeupintclr Clear sleep wakeup interrupt state
func (r *RegisterIntclrrtcType) SetSlpwakeupintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrrtcFieldSlpwakeupintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrrtcFieldSlpwakeupintclrMask)
	}
}

const (
	RegisterIntclrrtcFieldSlprejectintclrShift = 1
	RegisterIntclrrtcFieldSlprejectintclrMask  = 0x2
)

// SetSlprejectintclr Clear sleep reject interrupt state
func (r *RegisterIntclrrtcType) SetSlprejectintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrrtcFieldSlprejectintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrrtcFieldSlprejectintclrMask)
	}
}

const (
	RegisterIntclrrtcFieldWdtintclrShift = 3
	RegisterIntclrrtcFieldWdtintclrMask  = 0x8
)

// SetWdtintclr Clear RTC WDT interrupt state
func (r *RegisterIntclrrtcType) SetWdtintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrrtcFieldWdtintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrrtcFieldWdtintclrMask)
	}
}

const (
	RegisterIntclrrtcFieldBrownoutintclrShift = 9
	RegisterIntclrrtcFieldBrownoutintclrMask  = 0x200
)

// SetBrownoutintclr Clear brown out interrupt state
func (r *RegisterIntclrrtcType) SetBrownoutintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrrtcFieldBrownoutintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrrtcFieldBrownoutintclrMask)
	}
}

const (
	RegisterIntclrrtcFieldMaintimerintclrShift = 10
	RegisterIntclrrtcFieldMaintimerintclrMask  = 0x400
)

// SetMaintimerintclr Clear RTC main timer interrupt state
func (r *RegisterIntclrrtcType) SetMaintimerintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrrtcFieldMaintimerintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrrtcFieldMaintimerintclrMask)
	}
}

const (
	RegisterIntclrrtcFieldSwdintclrShift = 15
	RegisterIntclrrtcFieldSwdintclrMask  = 0x8000
)

// SetSwdintclr Clear super watch dog interrupt state
func (r *RegisterIntclrrtcType) SetSwdintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrrtcFieldSwdintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrrtcFieldSwdintclrMask)
	}
}

const (
	RegisterIntclrrtcFieldXtal32kdeadintclrShift = 16
	RegisterIntclrrtcFieldXtal32kdeadintclrMask  = 0x10000
)

// SetXtal32kdeadintclr Clear RTC WDT interrupt state
func (r *RegisterIntclrrtcType) SetXtal32kdeadintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrrtcFieldXtal32kdeadintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrrtcFieldXtal32kdeadintclrMask)
	}
}

const (
	RegisterIntclrrtcFieldGlitchdetintclrShift = 19
	RegisterIntclrrtcFieldGlitchdetintclrMask  = 0x80000
)

// SetGlitchdetintclr Clear glitch det interrupt state
func (r *RegisterIntclrrtcType) SetGlitchdetintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrrtcFieldGlitchdetintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrrtcFieldGlitchdetintclrMask)
	}
}

const (
	RegisterIntclrrtcFieldBbpllcalintclrShift = 20
	RegisterIntclrrtcFieldBbpllcalintclrMask  = 0x100000
)

// SetBbpllcalintclr clear bbpll cal end interrupt state
func (r *RegisterIntclrrtcType) SetBbpllcalintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrrtcFieldBbpllcalintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrrtcFieldBbpllcalintclrMask)
	}
}

// RegisterStore0Type rtc configure register
type RegisterStore0Type uint32

func (r *RegisterStore0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStore0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStore0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStore0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStore0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStore0FieldScratch0Shift = 0
	RegisterStore0FieldScratch0Mask  = 0xffffffff
)

// GetScratch0 reserved register
func (r *RegisterStore0Type) GetScratch0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStore0FieldScratch0Mask) >> RegisterStore0FieldScratch0Shift)
}

// SetScratch0 reserved register
func (r *RegisterStore0Type) SetScratch0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStore0FieldScratch0Mask)|(uint32(value)<<RegisterStore0FieldScratch0Shift))
}

// RegisterStore1Type rtc configure register
type RegisterStore1Type uint32

func (r *RegisterStore1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStore1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStore1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStore1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStore1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStore1FieldScratch1Shift = 0
	RegisterStore1FieldScratch1Mask  = 0xffffffff
)

// GetScratch1 reserved register
func (r *RegisterStore1Type) GetScratch1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStore1FieldScratch1Mask) >> RegisterStore1FieldScratch1Shift)
}

// SetScratch1 reserved register
func (r *RegisterStore1Type) SetScratch1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStore1FieldScratch1Mask)|(uint32(value)<<RegisterStore1FieldScratch1Shift))
}

// RegisterStore2Type rtc configure register
type RegisterStore2Type uint32

func (r *RegisterStore2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStore2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStore2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStore2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStore2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStore2FieldScratch2Shift = 0
	RegisterStore2FieldScratch2Mask  = 0xffffffff
)

// GetScratch2 reserved register
func (r *RegisterStore2Type) GetScratch2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStore2FieldScratch2Mask) >> RegisterStore2FieldScratch2Shift)
}

// SetScratch2 reserved register
func (r *RegisterStore2Type) SetScratch2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStore2FieldScratch2Mask)|(uint32(value)<<RegisterStore2FieldScratch2Shift))
}

// RegisterStore3Type rtc configure register
type RegisterStore3Type uint32

func (r *RegisterStore3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStore3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStore3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStore3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStore3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStore3FieldScratch3Shift = 0
	RegisterStore3FieldScratch3Mask  = 0xffffffff
)

// GetScratch3 reserved register
func (r *RegisterStore3Type) GetScratch3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStore3FieldScratch3Mask) >> RegisterStore3FieldScratch3Shift)
}

// SetScratch3 reserved register
func (r *RegisterStore3Type) SetScratch3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStore3FieldScratch3Mask)|(uint32(value)<<RegisterStore3FieldScratch3Shift))
}

// RegisterExtxtlconfType rtc configure register
type RegisterExtxtlconfType uint32

func (r *RegisterExtxtlconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterExtxtlconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterExtxtlconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterExtxtlconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterExtxtlconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterExtxtlconfFieldXtal32kwdtenShift = 0
	RegisterExtxtlconfFieldXtal32kwdtenMask  = 0x1
)

// GetXtal32kwdten xtal 32k watch dog enable
func (r *RegisterExtxtlconfType) GetXtal32kwdten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldXtal32kwdtenMask) != 0
}

// SetXtal32kwdten xtal 32k watch dog enable
func (r *RegisterExtxtlconfType) SetXtal32kwdten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtxtlconfFieldXtal32kwdtenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtxtlconfFieldXtal32kwdtenMask)
	}
}

const (
	RegisterExtxtlconfFieldXtal32kwdtclkfoShift = 1
	RegisterExtxtlconfFieldXtal32kwdtclkfoMask  = 0x2
)

// GetXtal32kwdtclkfo xtal 32k watch dog clock force on
func (r *RegisterExtxtlconfType) GetXtal32kwdtclkfo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldXtal32kwdtclkfoMask) != 0
}

// SetXtal32kwdtclkfo xtal 32k watch dog clock force on
func (r *RegisterExtxtlconfType) SetXtal32kwdtclkfo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtxtlconfFieldXtal32kwdtclkfoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtxtlconfFieldXtal32kwdtclkfoMask)
	}
}

const (
	RegisterExtxtlconfFieldXtal32kwdtresetShift = 2
	RegisterExtxtlconfFieldXtal32kwdtresetMask  = 0x4
)

// GetXtal32kwdtreset xtal 32k watch dog sw reset
func (r *RegisterExtxtlconfType) GetXtal32kwdtreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldXtal32kwdtresetMask) != 0
}

// SetXtal32kwdtreset xtal 32k watch dog sw reset
func (r *RegisterExtxtlconfType) SetXtal32kwdtreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtxtlconfFieldXtal32kwdtresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtxtlconfFieldXtal32kwdtresetMask)
	}
}

const (
	RegisterExtxtlconfFieldXtal32kextclkfoShift = 3
	RegisterExtxtlconfFieldXtal32kextclkfoMask  = 0x8
)

// GetXtal32kextclkfo xtal 32k external xtal clock force on
func (r *RegisterExtxtlconfType) GetXtal32kextclkfo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldXtal32kextclkfoMask) != 0
}

// SetXtal32kextclkfo xtal 32k external xtal clock force on
func (r *RegisterExtxtlconfType) SetXtal32kextclkfo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtxtlconfFieldXtal32kextclkfoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtxtlconfFieldXtal32kextclkfoMask)
	}
}

const (
	RegisterExtxtlconfFieldXtal32kautobackupShift = 4
	RegisterExtxtlconfFieldXtal32kautobackupMask  = 0x10
)

// GetXtal32kautobackup xtal 32k switch to back up clock when xtal is dead
func (r *RegisterExtxtlconfType) GetXtal32kautobackup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldXtal32kautobackupMask) != 0
}

// SetXtal32kautobackup xtal 32k switch to back up clock when xtal is dead
func (r *RegisterExtxtlconfType) SetXtal32kautobackup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtxtlconfFieldXtal32kautobackupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtxtlconfFieldXtal32kautobackupMask)
	}
}

const (
	RegisterExtxtlconfFieldXtal32kautorestartShift = 5
	RegisterExtxtlconfFieldXtal32kautorestartMask  = 0x20
)

// GetXtal32kautorestart xtal 32k restart xtal when xtal is dead
func (r *RegisterExtxtlconfType) GetXtal32kautorestart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldXtal32kautorestartMask) != 0
}

// SetXtal32kautorestart xtal 32k restart xtal when xtal is dead
func (r *RegisterExtxtlconfType) SetXtal32kautorestart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtxtlconfFieldXtal32kautorestartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtxtlconfFieldXtal32kautorestartMask)
	}
}

const (
	RegisterExtxtlconfFieldXtal32kautoreturnShift = 6
	RegisterExtxtlconfFieldXtal32kautoreturnMask  = 0x40
)

// GetXtal32kautoreturn xtal 32k switch back xtal when xtal is restarted
func (r *RegisterExtxtlconfType) GetXtal32kautoreturn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldXtal32kautoreturnMask) != 0
}

// SetXtal32kautoreturn xtal 32k switch back xtal when xtal is restarted
func (r *RegisterExtxtlconfType) SetXtal32kautoreturn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtxtlconfFieldXtal32kautoreturnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtxtlconfFieldXtal32kautoreturnMask)
	}
}

const (
	RegisterExtxtlconfFieldXtal32kxpdforceShift = 7
	RegisterExtxtlconfFieldXtal32kxpdforceMask  = 0x80
)

// GetXtal32kxpdforce Xtal 32k xpd control by sw or fsm
func (r *RegisterExtxtlconfType) GetXtal32kxpdforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldXtal32kxpdforceMask) != 0
}

// SetXtal32kxpdforce Xtal 32k xpd control by sw or fsm
func (r *RegisterExtxtlconfType) SetXtal32kxpdforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtxtlconfFieldXtal32kxpdforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtxtlconfFieldXtal32kxpdforceMask)
	}
}

const (
	RegisterExtxtlconfFieldEnckinitxtal32kShift = 8
	RegisterExtxtlconfFieldEnckinitxtal32kMask  = 0x100
)

// GetEnckinitxtal32k apply an internal clock to help xtal 32k to start
func (r *RegisterExtxtlconfType) GetEnckinitxtal32k() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldEnckinitxtal32kMask) != 0
}

// SetEnckinitxtal32k apply an internal clock to help xtal 32k to start
func (r *RegisterExtxtlconfType) SetEnckinitxtal32k(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtxtlconfFieldEnckinitxtal32kMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtxtlconfFieldEnckinitxtal32kMask)
	}
}

const (
	RegisterExtxtlconfFieldDbufxtal32kShift = 9
	RegisterExtxtlconfFieldDbufxtal32kMask  = 0x200
)

// GetDbufxtal32k 0: single-end buffer 1: differential buffer
func (r *RegisterExtxtlconfType) GetDbufxtal32k() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldDbufxtal32kMask) != 0
}

// SetDbufxtal32k 0: single-end buffer 1: differential buffer
func (r *RegisterExtxtlconfType) SetDbufxtal32k(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtxtlconfFieldDbufxtal32kMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtxtlconfFieldDbufxtal32kMask)
	}
}

const (
	RegisterExtxtlconfFieldDgmxtal32kShift = 10
	RegisterExtxtlconfFieldDgmxtal32kMask  = 0x1c00
)

// GetDgmxtal32k xtal_32k gm control
func (r *RegisterExtxtlconfType) GetDgmxtal32k() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldDgmxtal32kMask) >> RegisterExtxtlconfFieldDgmxtal32kShift)
}

// SetDgmxtal32k xtal_32k gm control
func (r *RegisterExtxtlconfType) SetDgmxtal32k(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExtxtlconfFieldDgmxtal32kMask)|(uint32(value)<<RegisterExtxtlconfFieldDgmxtal32kShift))
}

const (
	RegisterExtxtlconfFieldDresxtal32kShift = 13
	RegisterExtxtlconfFieldDresxtal32kMask  = 0xe000
)

// GetDresxtal32k DRES_XTAL_32K
func (r *RegisterExtxtlconfType) GetDresxtal32k() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldDresxtal32kMask) >> RegisterExtxtlconfFieldDresxtal32kShift)
}

// SetDresxtal32k DRES_XTAL_32K
func (r *RegisterExtxtlconfType) SetDresxtal32k(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExtxtlconfFieldDresxtal32kMask)|(uint32(value)<<RegisterExtxtlconfFieldDresxtal32kShift))
}

const (
	RegisterExtxtlconfFieldXpdxtal32kShift = 16
	RegisterExtxtlconfFieldXpdxtal32kMask  = 0x10000
)

// GetXpdxtal32k XPD_XTAL_32K
func (r *RegisterExtxtlconfType) GetXpdxtal32k() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldXpdxtal32kMask) != 0
}

// SetXpdxtal32k XPD_XTAL_32K
func (r *RegisterExtxtlconfType) SetXpdxtal32k(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtxtlconfFieldXpdxtal32kMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtxtlconfFieldXpdxtal32kMask)
	}
}

const (
	RegisterExtxtlconfFieldDacxtal32kShift = 17
	RegisterExtxtlconfFieldDacxtal32kMask  = 0xe0000
)

// GetDacxtal32k DAC_XTAL_32K
func (r *RegisterExtxtlconfType) GetDacxtal32k() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldDacxtal32kMask) >> RegisterExtxtlconfFieldDacxtal32kShift)
}

// SetDacxtal32k DAC_XTAL_32K
func (r *RegisterExtxtlconfType) SetDacxtal32k(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExtxtlconfFieldDacxtal32kMask)|(uint32(value)<<RegisterExtxtlconfFieldDacxtal32kShift))
}

const (
	RegisterExtxtlconfFieldWdtstateShift = 20
	RegisterExtxtlconfFieldWdtstateMask  = 0x700000
)

// GetWdtstate state of 32k_wdt
func (r *RegisterExtxtlconfType) GetWdtstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldWdtstateMask) >> RegisterExtxtlconfFieldWdtstateShift)
}

const (
	RegisterExtxtlconfFieldXtal32kgpioselShift = 23
	RegisterExtxtlconfFieldXtal32kgpioselMask  = 0x800000
)

// GetXtal32kgpiosel XTAL_32K sel. 0: external XTAL_32K
func (r *RegisterExtxtlconfType) GetXtal32kgpiosel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldXtal32kgpioselMask) != 0
}

// SetXtal32kgpiosel XTAL_32K sel. 0: external XTAL_32K
func (r *RegisterExtxtlconfType) SetXtal32kgpiosel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtxtlconfFieldXtal32kgpioselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtxtlconfFieldXtal32kgpioselMask)
	}
}

const (
	RegisterExtxtlconfFieldXtlextctrlvShift = 30
	RegisterExtxtlconfFieldXtlextctrlvMask  = 0x40000000
)

// GetXtlextctrlv 0: power down XTAL at high level
func (r *RegisterExtxtlconfType) GetXtlextctrlv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldXtlextctrlvMask) != 0
}

// SetXtlextctrlv 0: power down XTAL at high level
func (r *RegisterExtxtlconfType) SetXtlextctrlv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtxtlconfFieldXtlextctrlvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtxtlconfFieldXtlextctrlvMask)
	}
}

const (
	RegisterExtxtlconfFieldXtlextctrenShift = 31
	RegisterExtxtlconfFieldXtlextctrenMask  = 0x80000000
)

// GetXtlextctren enable gpio configure xtal power on
func (r *RegisterExtxtlconfType) GetXtlextctren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldXtlextctrenMask) != 0
}

// SetXtlextctren enable gpio configure xtal power on
func (r *RegisterExtxtlconfType) SetXtlextctren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtxtlconfFieldXtlextctrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtxtlconfFieldXtlextctrenMask)
	}
}

// RegisterExtwakeupconfType rtc configure register
type RegisterExtwakeupconfType uint32

func (r *RegisterExtwakeupconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterExtwakeupconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterExtwakeupconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterExtwakeupconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterExtwakeupconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterExtwakeupconfFieldGpiowakeupfilterShift = 31
	RegisterExtwakeupconfFieldGpiowakeupfilterMask  = 0x80000000
)

// GetGpiowakeupfilter enable filter for gpio wakeup event
func (r *RegisterExtwakeupconfType) GetGpiowakeupfilter() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtwakeupconfFieldGpiowakeupfilterMask) != 0
}

// SetGpiowakeupfilter enable filter for gpio wakeup event
func (r *RegisterExtwakeupconfType) SetGpiowakeupfilter(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtwakeupconfFieldGpiowakeupfilterMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtwakeupconfFieldGpiowakeupfilterMask)
	}
}

// RegisterSlprejectconfType rtc configure register
type RegisterSlprejectconfType uint32

func (r *RegisterSlprejectconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSlprejectconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSlprejectconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSlprejectconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSlprejectconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSlprejectconfFieldSleeprejectenaShift = 12
	RegisterSlprejectconfFieldSleeprejectenaMask  = 0x3ffff000
)

// GetSleeprejectena sleep reject enable
func (r *RegisterSlprejectconfType) GetSleeprejectena() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSlprejectconfFieldSleeprejectenaMask) >> RegisterSlprejectconfFieldSleeprejectenaShift)
}

// SetSleeprejectena sleep reject enable
func (r *RegisterSlprejectconfType) SetSleeprejectena(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlprejectconfFieldSleeprejectenaMask)|(uint32(value)<<RegisterSlprejectconfFieldSleeprejectenaShift))
}

const (
	RegisterSlprejectconfFieldLightslprejectenShift = 30
	RegisterSlprejectconfFieldLightslprejectenMask  = 0x40000000
)

// GetLightslprejecten enable reject for light sleep
func (r *RegisterSlprejectconfType) GetLightslprejecten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlprejectconfFieldLightslprejectenMask) != 0
}

// SetLightslprejecten enable reject for light sleep
func (r *RegisterSlprejectconfType) SetLightslprejecten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlprejectconfFieldLightslprejectenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlprejectconfFieldLightslprejectenMask)
	}
}

const (
	RegisterSlprejectconfFieldDeepslprejectenShift = 31
	RegisterSlprejectconfFieldDeepslprejectenMask  = 0x80000000
)

// GetDeepslprejecten enable reject for deep sleep
func (r *RegisterSlprejectconfType) GetDeepslprejecten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlprejectconfFieldDeepslprejectenMask) != 0
}

// SetDeepslprejecten enable reject for deep sleep
func (r *RegisterSlprejectconfType) SetDeepslprejecten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlprejectconfFieldDeepslprejectenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlprejectconfFieldDeepslprejectenMask)
	}
}

// RegisterCpuperiodconfType rtc configure register
type RegisterCpuperiodconfType uint32

func (r *RegisterCpuperiodconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuperiodconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuperiodconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuperiodconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuperiodconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuperiodconfFieldCpuselconfShift = 29
	RegisterCpuperiodconfFieldCpuselconfMask  = 0x20000000
)

// GetCpuselconf CPU sel option
func (r *RegisterCpuperiodconfType) GetCpuselconf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuperiodconfFieldCpuselconfMask) != 0
}

// SetCpuselconf CPU sel option
func (r *RegisterCpuperiodconfType) SetCpuselconf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpuperiodconfFieldCpuselconfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpuperiodconfFieldCpuselconfMask)
	}
}

const (
	RegisterCpuperiodconfFieldCpuperiodselShift = 30
	RegisterCpuperiodconfFieldCpuperiodselMask  = 0xc0000000
)

// GetCpuperiodsel CPU clk sel option
func (r *RegisterCpuperiodconfType) GetCpuperiodsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuperiodconfFieldCpuperiodselMask) >> RegisterCpuperiodconfFieldCpuperiodselShift)
}

// SetCpuperiodsel CPU clk sel option
func (r *RegisterCpuperiodconfType) SetCpuperiodsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuperiodconfFieldCpuperiodselMask)|(uint32(value)<<RegisterCpuperiodconfFieldCpuperiodselShift))
}

// RegisterClkconfType rtc configure register
type RegisterClkconfType uint32

func (r *RegisterClkconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkconfFieldEfuseclkforcegatingShift = 1
	RegisterClkconfFieldEfuseclkforcegatingMask  = 0x2
)

// GetEfuseclkforcegating efuse_clk_force_gating
func (r *RegisterClkconfType) GetEfuseclkforcegating() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldEfuseclkforcegatingMask) != 0
}

// SetEfuseclkforcegating efuse_clk_force_gating
func (r *RegisterClkconfType) SetEfuseclkforcegating(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkconfFieldEfuseclkforcegatingMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldEfuseclkforcegatingMask)
	}
}

const (
	RegisterClkconfFieldEfuseclkforcenogatingShift = 2
	RegisterClkconfFieldEfuseclkforcenogatingMask  = 0x4
)

// GetEfuseclkforcenogating efuse_clk_force_nogating
func (r *RegisterClkconfType) GetEfuseclkforcenogating() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldEfuseclkforcenogatingMask) != 0
}

// SetEfuseclkforcenogating efuse_clk_force_nogating
func (r *RegisterClkconfType) SetEfuseclkforcenogating(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkconfFieldEfuseclkforcenogatingMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldEfuseclkforcenogatingMask)
	}
}

const (
	RegisterClkconfFieldCk8mdivselvldShift = 3
	RegisterClkconfFieldCk8mdivselvldMask  = 0x8
)

// GetCk8mdivselvld used to sync reg_ck8m_div_sel bus. Clear vld before set reg_ck8m_div_sel
func (r *RegisterClkconfType) GetCk8mdivselvld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldCk8mdivselvldMask) != 0
}

// SetCk8mdivselvld used to sync reg_ck8m_div_sel bus. Clear vld before set reg_ck8m_div_sel
func (r *RegisterClkconfType) SetCk8mdivselvld(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkconfFieldCk8mdivselvldMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldCk8mdivselvldMask)
	}
}

const (
	RegisterClkconfFieldCk8mdivShift = 4
	RegisterClkconfFieldCk8mdivMask  = 0x30
)

// GetCk8mdiv CK8M_D256_OUT divider. 00: div128
func (r *RegisterClkconfType) GetCk8mdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldCk8mdivMask) >> RegisterClkconfFieldCk8mdivShift)
}

// SetCk8mdiv CK8M_D256_OUT divider. 00: div128
func (r *RegisterClkconfType) SetCk8mdiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldCk8mdivMask)|(uint32(value)<<RegisterClkconfFieldCk8mdivShift))
}

const (
	RegisterClkconfFieldEnbck8mShift = 6
	RegisterClkconfFieldEnbck8mMask  = 0x40
)

// GetEnbck8m disable CK8M and CK8M_D256_OUT
func (r *RegisterClkconfType) GetEnbck8m() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldEnbck8mMask) != 0
}

// SetEnbck8m disable CK8M and CK8M_D256_OUT
func (r *RegisterClkconfType) SetEnbck8m(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkconfFieldEnbck8mMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldEnbck8mMask)
	}
}

const (
	RegisterClkconfFieldEnbck8mdivShift = 7
	RegisterClkconfFieldEnbck8mdivMask  = 0x80
)

// GetEnbck8mdiv 1: CK8M_D256_OUT is actually CK8M
func (r *RegisterClkconfType) GetEnbck8mdiv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldEnbck8mdivMask) != 0
}

// SetEnbck8mdiv 1: CK8M_D256_OUT is actually CK8M
func (r *RegisterClkconfType) SetEnbck8mdiv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkconfFieldEnbck8mdivMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldEnbck8mdivMask)
	}
}

const (
	RegisterClkconfFieldDigxtal32kenShift = 8
	RegisterClkconfFieldDigxtal32kenMask  = 0x100
)

// GetDigxtal32ken enable CK_XTAL_32K for digital core (no relationship with RTC core)
func (r *RegisterClkconfType) GetDigxtal32ken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldDigxtal32kenMask) != 0
}

// SetDigxtal32ken enable CK_XTAL_32K for digital core (no relationship with RTC core)
func (r *RegisterClkconfType) SetDigxtal32ken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkconfFieldDigxtal32kenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldDigxtal32kenMask)
	}
}

const (
	RegisterClkconfFieldDigclk8md256enShift = 9
	RegisterClkconfFieldDigclk8md256enMask  = 0x200
)

// GetDigclk8md256en enable CK8M_D256_OUT for digital core (no relationship with RTC core)
func (r *RegisterClkconfType) GetDigclk8md256en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldDigclk8md256enMask) != 0
}

// SetDigclk8md256en enable CK8M_D256_OUT for digital core (no relationship with RTC core)
func (r *RegisterClkconfType) SetDigclk8md256en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkconfFieldDigclk8md256enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldDigclk8md256enMask)
	}
}

const (
	RegisterClkconfFieldDigclk8menShift = 10
	RegisterClkconfFieldDigclk8menMask  = 0x400
)

// GetDigclk8men enable CK8M for digital core (no relationship with RTC core)
func (r *RegisterClkconfType) GetDigclk8men() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldDigclk8menMask) != 0
}

// SetDigclk8men enable CK8M for digital core (no relationship with RTC core)
func (r *RegisterClkconfType) SetDigclk8men(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkconfFieldDigclk8menMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldDigclk8menMask)
	}
}

const (
	RegisterClkconfFieldCk8mdivselShift = 12
	RegisterClkconfFieldCk8mdivselMask  = 0x7000
)

// GetCk8mdivsel divider = reg_ck8m_div_sel + 1
func (r *RegisterClkconfType) GetCk8mdivsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldCk8mdivselMask) >> RegisterClkconfFieldCk8mdivselShift)
}

// SetCk8mdivsel divider = reg_ck8m_div_sel + 1
func (r *RegisterClkconfType) SetCk8mdivsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldCk8mdivselMask)|(uint32(value)<<RegisterClkconfFieldCk8mdivselShift))
}

const (
	RegisterClkconfFieldXtalforcenogatingShift = 15
	RegisterClkconfFieldXtalforcenogatingMask  = 0x8000
)

// GetXtalforcenogating XTAL force no gating during sleep
func (r *RegisterClkconfType) GetXtalforcenogating() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldXtalforcenogatingMask) != 0
}

// SetXtalforcenogating XTAL force no gating during sleep
func (r *RegisterClkconfType) SetXtalforcenogating(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkconfFieldXtalforcenogatingMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldXtalforcenogatingMask)
	}
}

const (
	RegisterClkconfFieldCk8mforcenogatingShift = 16
	RegisterClkconfFieldCk8mforcenogatingMask  = 0x10000
)

// GetCk8mforcenogating CK8M force no gating during sleep
func (r *RegisterClkconfType) GetCk8mforcenogating() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldCk8mforcenogatingMask) != 0
}

// SetCk8mforcenogating CK8M force no gating during sleep
func (r *RegisterClkconfType) SetCk8mforcenogating(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkconfFieldCk8mforcenogatingMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldCk8mforcenogatingMask)
	}
}

const (
	RegisterClkconfFieldCk8mdfreqShift = 17
	RegisterClkconfFieldCk8mdfreqMask  = 0x1fe0000
)

// GetCk8mdfreq CK8M_DFREQ
func (r *RegisterClkconfType) GetCk8mdfreq() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldCk8mdfreqMask) >> RegisterClkconfFieldCk8mdfreqShift)
}

// SetCk8mdfreq CK8M_DFREQ
func (r *RegisterClkconfType) SetCk8mdfreq(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldCk8mdfreqMask)|(uint32(value)<<RegisterClkconfFieldCk8mdfreqShift))
}

const (
	RegisterClkconfFieldCk8mforcepdShift = 25
	RegisterClkconfFieldCk8mforcepdMask  = 0x2000000
)

// GetCk8mforcepd CK8M force power down
func (r *RegisterClkconfType) GetCk8mforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldCk8mforcepdMask) != 0
}

// SetCk8mforcepd CK8M force power down
func (r *RegisterClkconfType) SetCk8mforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkconfFieldCk8mforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldCk8mforcepdMask)
	}
}

const (
	RegisterClkconfFieldCk8mforcepuShift = 26
	RegisterClkconfFieldCk8mforcepuMask  = 0x4000000
)

// GetCk8mforcepu CK8M force power up
func (r *RegisterClkconfType) GetCk8mforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldCk8mforcepuMask) != 0
}

// SetCk8mforcepu CK8M force power up
func (r *RegisterClkconfType) SetCk8mforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkconfFieldCk8mforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldCk8mforcepuMask)
	}
}

const (
	RegisterClkconfFieldXtalglobalforcegatingShift = 27
	RegisterClkconfFieldXtalglobalforcegatingMask  = 0x8000000
)

// GetXtalglobalforcegating force enable xtal clk gating
func (r *RegisterClkconfType) GetXtalglobalforcegating() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldXtalglobalforcegatingMask) != 0
}

// SetXtalglobalforcegating force enable xtal clk gating
func (r *RegisterClkconfType) SetXtalglobalforcegating(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkconfFieldXtalglobalforcegatingMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldXtalglobalforcegatingMask)
	}
}

const (
	RegisterClkconfFieldXtalglobalforcenogatingShift = 28
	RegisterClkconfFieldXtalglobalforcenogatingMask  = 0x10000000
)

// GetXtalglobalforcenogating force bypass xtal clk gating
func (r *RegisterClkconfType) GetXtalglobalforcenogating() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldXtalglobalforcenogatingMask) != 0
}

// SetXtalglobalforcenogating force bypass xtal clk gating
func (r *RegisterClkconfType) SetXtalglobalforcenogating(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkconfFieldXtalglobalforcenogatingMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldXtalglobalforcenogatingMask)
	}
}

const (
	RegisterClkconfFieldFastclkrtcselShift = 29
	RegisterClkconfFieldFastclkrtcselMask  = 0x20000000
)

// GetFastclkrtcsel fast_clk_rtc sel. 0: XTAL div 4
func (r *RegisterClkconfType) GetFastclkrtcsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldFastclkrtcselMask) != 0
}

// SetFastclkrtcsel fast_clk_rtc sel. 0: XTAL div 4
func (r *RegisterClkconfType) SetFastclkrtcsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkconfFieldFastclkrtcselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldFastclkrtcselMask)
	}
}

const (
	RegisterClkconfFieldAnaclkrtcselShift = 30
	RegisterClkconfFieldAnaclkrtcselMask  = 0xc0000000
)

// GetAnaclkrtcsel slelect rtc slow clk
func (r *RegisterClkconfType) GetAnaclkrtcsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldAnaclkrtcselMask) >> RegisterClkconfFieldAnaclkrtcselShift)
}

// SetAnaclkrtcsel slelect rtc slow clk
func (r *RegisterClkconfType) SetAnaclkrtcsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldAnaclkrtcselMask)|(uint32(value)<<RegisterClkconfFieldAnaclkrtcselShift))
}

// RegisterSlowclkconfType rtc configure register
type RegisterSlowclkconfType uint32

func (r *RegisterSlowclkconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSlowclkconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSlowclkconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSlowclkconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSlowclkconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSlowclkconfFieldAnaclkdivvldShift = 22
	RegisterSlowclkconfFieldAnaclkdivvldMask  = 0x400000
)

// GetAnaclkdivvld used to sync div bus. clear vld before set reg_rtc_ana_clk_div
func (r *RegisterSlowclkconfType) GetAnaclkdivvld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlowclkconfFieldAnaclkdivvldMask) != 0
}

// SetAnaclkdivvld used to sync div bus. clear vld before set reg_rtc_ana_clk_div
func (r *RegisterSlowclkconfType) SetAnaclkdivvld(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlowclkconfFieldAnaclkdivvldMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlowclkconfFieldAnaclkdivvldMask)
	}
}

const (
	RegisterSlowclkconfFieldAnaclkdivShift = 23
	RegisterSlowclkconfFieldAnaclkdivMask  = 0x7f800000
)

// GetAnaclkdiv the clk divider num of RTC_CLK
func (r *RegisterSlowclkconfType) GetAnaclkdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSlowclkconfFieldAnaclkdivMask) >> RegisterSlowclkconfFieldAnaclkdivShift)
}

// SetAnaclkdiv the clk divider num of RTC_CLK
func (r *RegisterSlowclkconfType) SetAnaclkdiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlowclkconfFieldAnaclkdivMask)|(uint32(value)<<RegisterSlowclkconfFieldAnaclkdivShift))
}

const (
	RegisterSlowclkconfFieldSlowclknextedgeShift = 31
	RegisterSlowclkconfFieldSlowclknextedgeMask  = 0x80000000
)

// GetSlowclknextedge flag rtc_slow_clk_next_edge
func (r *RegisterSlowclkconfType) GetSlowclknextedge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlowclkconfFieldSlowclknextedgeMask) != 0
}

// SetSlowclknextedge flag rtc_slow_clk_next_edge
func (r *RegisterSlowclkconfType) SetSlowclknextedge(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlowclkconfFieldSlowclknextedgeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlowclkconfFieldSlowclknextedgeMask)
	}
}

// RegisterSdioconfType rtc configure register
type RegisterSdioconfType uint32

func (r *RegisterSdioconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSdioconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSdioconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSdioconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSdioconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSdioconfFieldSdiotimertargetShift = 0
	RegisterSdioconfFieldSdiotimertargetMask  = 0xff
)

// GetSdiotimertarget timer count to apply reg_sdio_dcap after sdio power on
func (r *RegisterSdioconfType) GetSdiotimertarget() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdioconfFieldSdiotimertargetMask) >> RegisterSdioconfFieldSdiotimertargetShift)
}

// SetSdiotimertarget timer count to apply reg_sdio_dcap after sdio power on
func (r *RegisterSdioconfType) SetSdiotimertarget(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdioconfFieldSdiotimertargetMask)|(uint32(value)<<RegisterSdioconfFieldSdiotimertargetShift))
}

const (
	RegisterSdioconfFieldSdiodthdrvShift = 9
	RegisterSdioconfFieldSdiodthdrvMask  = 0x600
)

// GetSdiodthdrv Tieh = 1 mode drive ability. Initially set to 0 to limit charge current
func (r *RegisterSdioconfType) GetSdiodthdrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdioconfFieldSdiodthdrvMask) >> RegisterSdioconfFieldSdiodthdrvShift)
}

// SetSdiodthdrv Tieh = 1 mode drive ability. Initially set to 0 to limit charge current
func (r *RegisterSdioconfType) SetSdiodthdrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdioconfFieldSdiodthdrvMask)|(uint32(value)<<RegisterSdioconfFieldSdiodthdrvShift))
}

const (
	RegisterSdioconfFieldSdiodcapShift = 11
	RegisterSdioconfFieldSdiodcapMask  = 0x1800
)

// GetSdiodcap ability to prevent LDO from overshoot
func (r *RegisterSdioconfType) GetSdiodcap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdioconfFieldSdiodcapMask) >> RegisterSdioconfFieldSdiodcapShift)
}

// SetSdiodcap ability to prevent LDO from overshoot
func (r *RegisterSdioconfType) SetSdiodcap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdioconfFieldSdiodcapMask)|(uint32(value)<<RegisterSdioconfFieldSdiodcapShift))
}

const (
	RegisterSdioconfFieldSdioinitiShift = 13
	RegisterSdioconfFieldSdioinitiMask  = 0x6000
)

// GetSdioiniti add resistor from ldo output to ground. 0: no res
func (r *RegisterSdioconfType) GetSdioiniti() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdioconfFieldSdioinitiMask) >> RegisterSdioconfFieldSdioinitiShift)
}

// SetSdioiniti add resistor from ldo output to ground. 0: no res
func (r *RegisterSdioconfType) SetSdioiniti(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdioconfFieldSdioinitiMask)|(uint32(value)<<RegisterSdioconfFieldSdioinitiShift))
}

const (
	RegisterSdioconfFieldSdioeninitiShift = 15
	RegisterSdioconfFieldSdioeninitiMask  = 0x8000
)

// GetSdioeniniti 0 to set init[1:0]=0
func (r *RegisterSdioconfType) GetSdioeniniti() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdioconfFieldSdioeninitiMask) != 0
}

// SetSdioeniniti 0 to set init[1:0]=0
func (r *RegisterSdioconfType) SetSdioeniniti(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSdioconfFieldSdioeninitiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSdioconfFieldSdioeninitiMask)
	}
}

const (
	RegisterSdioconfFieldSdiodcurlimShift = 16
	RegisterSdioconfFieldSdiodcurlimMask  = 0x70000
)

// GetSdiodcurlim tune current limit threshold when tieh = 0. About 800mA/(8+d)
func (r *RegisterSdioconfType) GetSdiodcurlim() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdioconfFieldSdiodcurlimMask) >> RegisterSdioconfFieldSdiodcurlimShift)
}

// SetSdiodcurlim tune current limit threshold when tieh = 0. About 800mA/(8+d)
func (r *RegisterSdioconfType) SetSdiodcurlim(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdioconfFieldSdiodcurlimMask)|(uint32(value)<<RegisterSdioconfFieldSdiodcurlimShift))
}

const (
	RegisterSdioconfFieldSdiomodecurlimShift = 19
	RegisterSdioconfFieldSdiomodecurlimMask  = 0x80000
)

// GetSdiomodecurlim select current limit mode
func (r *RegisterSdioconfType) GetSdiomodecurlim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdioconfFieldSdiomodecurlimMask) != 0
}

// SetSdiomodecurlim select current limit mode
func (r *RegisterSdioconfType) SetSdiomodecurlim(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSdioconfFieldSdiomodecurlimMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSdioconfFieldSdiomodecurlimMask)
	}
}

const (
	RegisterSdioconfFieldSdioencurlimShift = 20
	RegisterSdioconfFieldSdioencurlimMask  = 0x100000
)

// GetSdioencurlim enable current limit
func (r *RegisterSdioconfType) GetSdioencurlim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdioconfFieldSdioencurlimMask) != 0
}

// SetSdioencurlim enable current limit
func (r *RegisterSdioconfType) SetSdioencurlim(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSdioconfFieldSdioencurlimMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSdioconfFieldSdioencurlimMask)
	}
}

const (
	RegisterSdioconfFieldSdioregpdenShift = 21
	RegisterSdioconfFieldSdioregpdenMask  = 0x200000
)

// GetSdioregpden power down SDIO_REG in sleep. Only active when reg_sdio_force = 0
func (r *RegisterSdioconfType) GetSdioregpden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdioconfFieldSdioregpdenMask) != 0
}

// SetSdioregpden power down SDIO_REG in sleep. Only active when reg_sdio_force = 0
func (r *RegisterSdioconfType) SetSdioregpden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSdioconfFieldSdioregpdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSdioconfFieldSdioregpdenMask)
	}
}

const (
	RegisterSdioconfFieldSdioforceShift = 22
	RegisterSdioconfFieldSdioforceMask  = 0x400000
)

// GetSdioforce 1: use SW option to control SDIO_REG
func (r *RegisterSdioconfType) GetSdioforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdioconfFieldSdioforceMask) != 0
}

// SetSdioforce 1: use SW option to control SDIO_REG
func (r *RegisterSdioconfType) SetSdioforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSdioconfFieldSdioforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSdioconfFieldSdioforceMask)
	}
}

const (
	RegisterSdioconfFieldSdiotiehShift = 23
	RegisterSdioconfFieldSdiotiehMask  = 0x800000
)

// GetSdiotieh SW option for SDIO_TIEH. Only active when reg_sdio_force = 1
func (r *RegisterSdioconfType) GetSdiotieh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdioconfFieldSdiotiehMask) != 0
}

// SetSdiotieh SW option for SDIO_TIEH. Only active when reg_sdio_force = 1
func (r *RegisterSdioconfType) SetSdiotieh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSdioconfFieldSdiotiehMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSdioconfFieldSdiotiehMask)
	}
}

const (
	RegisterSdioconfField1p8readyShift = 24
	RegisterSdioconfField1p8readyMask  = 0x1000000
)

// GetN1p8ready read only register for REG1P8_READY
func (r *RegisterSdioconfType) GetN1p8ready() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdioconfField1p8readyMask) != 0
}

const (
	RegisterSdioconfFieldDreflsdioShift = 25
	RegisterSdioconfFieldDreflsdioMask  = 0x6000000
)

// GetDreflsdio SW option for DREFL_SDIO. Only active when reg_sdio_force = 1
func (r *RegisterSdioconfType) GetDreflsdio() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdioconfFieldDreflsdioMask) >> RegisterSdioconfFieldDreflsdioShift)
}

// SetDreflsdio SW option for DREFL_SDIO. Only active when reg_sdio_force = 1
func (r *RegisterSdioconfType) SetDreflsdio(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdioconfFieldDreflsdioMask)|(uint32(value)<<RegisterSdioconfFieldDreflsdioShift))
}

const (
	RegisterSdioconfFieldDrefmsdioShift = 27
	RegisterSdioconfFieldDrefmsdioMask  = 0x18000000
)

// GetDrefmsdio SW option for DREFM_SDIO. Only active when reg_sdio_force = 1
func (r *RegisterSdioconfType) GetDrefmsdio() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdioconfFieldDrefmsdioMask) >> RegisterSdioconfFieldDrefmsdioShift)
}

// SetDrefmsdio SW option for DREFM_SDIO. Only active when reg_sdio_force = 1
func (r *RegisterSdioconfType) SetDrefmsdio(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdioconfFieldDrefmsdioMask)|(uint32(value)<<RegisterSdioconfFieldDrefmsdioShift))
}

const (
	RegisterSdioconfFieldDrefhsdioShift = 29
	RegisterSdioconfFieldDrefhsdioMask  = 0x60000000
)

// GetDrefhsdio SW option for DREFH_SDIO. Only active when reg_sdio_force = 1
func (r *RegisterSdioconfType) GetDrefhsdio() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdioconfFieldDrefhsdioMask) >> RegisterSdioconfFieldDrefhsdioShift)
}

// SetDrefhsdio SW option for DREFH_SDIO. Only active when reg_sdio_force = 1
func (r *RegisterSdioconfType) SetDrefhsdio(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdioconfFieldDrefhsdioMask)|(uint32(value)<<RegisterSdioconfFieldDrefhsdioShift))
}

const (
	RegisterSdioconfFieldXpdsdioShift = 31
	RegisterSdioconfFieldXpdsdioMask  = 0x80000000
)

func (r *RegisterSdioconfType) GetXpdsdio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdioconfFieldXpdsdioMask) != 0
}

func (r *RegisterSdioconfType) SetXpdsdio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSdioconfFieldXpdsdioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSdioconfFieldXpdsdioMask)
	}
}

// RegisterBiasconfType rtc configure register
type RegisterBiasconfType uint32

func (r *RegisterBiasconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBiasconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBiasconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBiasconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBiasconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBiasconfFieldDgvdddrvbslpShift = 0
	RegisterBiasconfFieldDgvdddrvbslpMask  = 0xff
)

func (r *RegisterBiasconfType) GetDgvdddrvbslp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBiasconfFieldDgvdddrvbslpMask) >> RegisterBiasconfFieldDgvdddrvbslpShift)
}

func (r *RegisterBiasconfType) SetDgvdddrvbslp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBiasconfFieldDgvdddrvbslpMask)|(uint32(value)<<RegisterBiasconfFieldDgvdddrvbslpShift))
}

const (
	RegisterBiasconfFieldDgvdddrvbslpenShift = 8
	RegisterBiasconfFieldDgvdddrvbslpenMask  = 0x100
)

func (r *RegisterBiasconfType) GetDgvdddrvbslpen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBiasconfFieldDgvdddrvbslpenMask) != 0
}

func (r *RegisterBiasconfType) SetDgvdddrvbslpen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBiasconfFieldDgvdddrvbslpenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBiasconfFieldDgvdddrvbslpenMask)
	}
}

const (
	RegisterBiasconfFieldBiasbufidleShift = 10
	RegisterBiasconfFieldBiasbufidleMask  = 0x400
)

// GetBiasbufidle bias buf when rtc in normal work state
func (r *RegisterBiasconfType) GetBiasbufidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBiasconfFieldBiasbufidleMask) != 0
}

// SetBiasbufidle bias buf when rtc in normal work state
func (r *RegisterBiasconfType) SetBiasbufidle(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBiasconfFieldBiasbufidleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBiasconfFieldBiasbufidleMask)
	}
}

const (
	RegisterBiasconfFieldBiasbufwakeShift = 11
	RegisterBiasconfFieldBiasbufwakeMask  = 0x800
)

// GetBiasbufwake bias buf when rtc in wakeup state
func (r *RegisterBiasconfType) GetBiasbufwake() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBiasconfFieldBiasbufwakeMask) != 0
}

// SetBiasbufwake bias buf when rtc in wakeup state
func (r *RegisterBiasconfType) SetBiasbufwake(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBiasconfFieldBiasbufwakeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBiasconfFieldBiasbufwakeMask)
	}
}

const (
	RegisterBiasconfFieldBiasbufdeepslpShift = 12
	RegisterBiasconfFieldBiasbufdeepslpMask  = 0x1000
)

// GetBiasbufdeepslp bias buf when rtc in sleep state
func (r *RegisterBiasconfType) GetBiasbufdeepslp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBiasconfFieldBiasbufdeepslpMask) != 0
}

// SetBiasbufdeepslp bias buf when rtc in sleep state
func (r *RegisterBiasconfType) SetBiasbufdeepslp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBiasconfFieldBiasbufdeepslpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBiasconfFieldBiasbufdeepslpMask)
	}
}

const (
	RegisterBiasconfFieldBiasbufmonitorShift = 13
	RegisterBiasconfFieldBiasbufmonitorMask  = 0x2000
)

// GetBiasbufmonitor bias buf when rtc in monitor state
func (r *RegisterBiasconfType) GetBiasbufmonitor() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBiasconfFieldBiasbufmonitorMask) != 0
}

// SetBiasbufmonitor bias buf when rtc in monitor state
func (r *RegisterBiasconfType) SetBiasbufmonitor(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBiasconfFieldBiasbufmonitorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBiasconfFieldBiasbufmonitorMask)
	}
}

const (
	RegisterBiasconfFieldPdcurdeepslpShift = 14
	RegisterBiasconfFieldPdcurdeepslpMask  = 0x4000
)

// GetPdcurdeepslp xpd cur when rtc in sleep_state
func (r *RegisterBiasconfType) GetPdcurdeepslp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBiasconfFieldPdcurdeepslpMask) != 0
}

// SetPdcurdeepslp xpd cur when rtc in sleep_state
func (r *RegisterBiasconfType) SetPdcurdeepslp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBiasconfFieldPdcurdeepslpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBiasconfFieldPdcurdeepslpMask)
	}
}

const (
	RegisterBiasconfFieldPdcurmonitorShift = 15
	RegisterBiasconfFieldPdcurmonitorMask  = 0x8000
)

// GetPdcurmonitor xpd cur when rtc in monitor state
func (r *RegisterBiasconfType) GetPdcurmonitor() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBiasconfFieldPdcurmonitorMask) != 0
}

// SetPdcurmonitor xpd cur when rtc in monitor state
func (r *RegisterBiasconfType) SetPdcurmonitor(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBiasconfFieldPdcurmonitorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBiasconfFieldPdcurmonitorMask)
	}
}

const (
	RegisterBiasconfFieldBiassleepdeepslpShift = 16
	RegisterBiasconfFieldBiassleepdeepslpMask  = 0x10000
)

// GetBiassleepdeepslp bias_sleep when rtc in sleep_state
func (r *RegisterBiasconfType) GetBiassleepdeepslp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBiasconfFieldBiassleepdeepslpMask) != 0
}

// SetBiassleepdeepslp bias_sleep when rtc in sleep_state
func (r *RegisterBiasconfType) SetBiassleepdeepslp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBiasconfFieldBiassleepdeepslpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBiasconfFieldBiassleepdeepslpMask)
	}
}

const (
	RegisterBiasconfFieldBiassleepmonitorShift = 17
	RegisterBiasconfFieldBiassleepmonitorMask  = 0x20000
)

// GetBiassleepmonitor bias_sleep when rtc in monitor state
func (r *RegisterBiasconfType) GetBiassleepmonitor() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBiasconfFieldBiassleepmonitorMask) != 0
}

// SetBiassleepmonitor bias_sleep when rtc in monitor state
func (r *RegisterBiasconfType) SetBiassleepmonitor(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBiasconfFieldBiassleepmonitorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBiasconfFieldBiassleepmonitorMask)
	}
}

const (
	RegisterBiasconfFieldDbgattendeepslpShift = 18
	RegisterBiasconfFieldDbgattendeepslpMask  = 0x3c0000
)

// GetDbgattendeepslp DBG_ATTEN when rtc in sleep state
func (r *RegisterBiasconfType) GetDbgattendeepslp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBiasconfFieldDbgattendeepslpMask) >> RegisterBiasconfFieldDbgattendeepslpShift)
}

// SetDbgattendeepslp DBG_ATTEN when rtc in sleep state
func (r *RegisterBiasconfType) SetDbgattendeepslp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBiasconfFieldDbgattendeepslpMask)|(uint32(value)<<RegisterBiasconfFieldDbgattendeepslpShift))
}

const (
	RegisterBiasconfFieldDbgattenmonitorShift = 22
	RegisterBiasconfFieldDbgattenmonitorMask  = 0x3c00000
)

// GetDbgattenmonitor DBG_ATTEN when rtc in monitor state
func (r *RegisterBiasconfType) GetDbgattenmonitor() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBiasconfFieldDbgattenmonitorMask) >> RegisterBiasconfFieldDbgattenmonitorShift)
}

// SetDbgattenmonitor DBG_ATTEN when rtc in monitor state
func (r *RegisterBiasconfType) SetDbgattenmonitor(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBiasconfFieldDbgattenmonitorMask)|(uint32(value)<<RegisterBiasconfFieldDbgattenmonitorShift))
}

// RegisterRtccntlType rtc configure register
type RegisterRtccntlType uint32

func (r *RegisterRtccntlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRtccntlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRtccntlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRtccntlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRtccntlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRtccntlFieldDigregcalenShift = 7
	RegisterRtccntlFieldDigregcalenMask  = 0x80
)

// GetDigregcalen software enable digital regulator cali
func (r *RegisterRtccntlType) GetDigregcalen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtccntlFieldDigregcalenMask) != 0
}

// SetDigregcalen software enable digital regulator cali
func (r *RegisterRtccntlType) SetDigregcalen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtccntlFieldDigregcalenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtccntlFieldDigregcalenMask)
	}
}

const (
	RegisterRtccntlFieldSckdcapShift = 14
	RegisterRtccntlFieldSckdcapMask  = 0x3fc000
)

// GetSckdcap SCK_DCAP
func (r *RegisterRtccntlType) GetSckdcap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtccntlFieldSckdcapMask) >> RegisterRtccntlFieldSckdcapShift)
}

// SetSckdcap SCK_DCAP
func (r *RegisterRtccntlType) SetSckdcap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtccntlFieldSckdcapMask)|(uint32(value)<<RegisterRtccntlFieldSckdcapShift))
}

const (
	RegisterRtccntlFieldDboostforcepdShift = 28
	RegisterRtccntlFieldDboostforcepdMask  = 0x10000000
)

// GetDboostforcepd RTC_DBOOST force power down
func (r *RegisterRtccntlType) GetDboostforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtccntlFieldDboostforcepdMask) != 0
}

// SetDboostforcepd RTC_DBOOST force power down
func (r *RegisterRtccntlType) SetDboostforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtccntlFieldDboostforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtccntlFieldDboostforcepdMask)
	}
}

const (
	RegisterRtccntlFieldDboostforcepuShift = 29
	RegisterRtccntlFieldDboostforcepuMask  = 0x20000000
)

// GetDboostforcepu RTC_DBOOST force power up
func (r *RegisterRtccntlType) GetDboostforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtccntlFieldDboostforcepuMask) != 0
}

// SetDboostforcepu RTC_DBOOST force power up
func (r *RegisterRtccntlType) SetDboostforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtccntlFieldDboostforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtccntlFieldDboostforcepuMask)
	}
}

const (
	RegisterRtccntlFieldRegulatorforcepdShift = 30
	RegisterRtccntlFieldRegulatorforcepdMask  = 0x40000000
)

// GetRegulatorforcepd RTC_REG force power down (for RTC_REG power down means decrease the voltage to 0.8v or lower )
func (r *RegisterRtccntlType) GetRegulatorforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtccntlFieldRegulatorforcepdMask) != 0
}

// SetRegulatorforcepd RTC_REG force power down (for RTC_REG power down means decrease the voltage to 0.8v or lower )
func (r *RegisterRtccntlType) SetRegulatorforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtccntlFieldRegulatorforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtccntlFieldRegulatorforcepdMask)
	}
}

const (
	RegisterRtccntlFieldRegulatorforcepuShift = 31
	RegisterRtccntlFieldRegulatorforcepuMask  = 0x80000000
)

// GetRegulatorforcepu RTC_REG force power up
func (r *RegisterRtccntlType) GetRegulatorforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtccntlFieldRegulatorforcepuMask) != 0
}

// SetRegulatorforcepu RTC_REG force power up
func (r *RegisterRtccntlType) SetRegulatorforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtccntlFieldRegulatorforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtccntlFieldRegulatorforcepuMask)
	}
}

// RegisterPwcType rtc configure register
type RegisterPwcType uint32

func (r *RegisterPwcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPwcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPwcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPwcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPwcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPwcFieldPadforceholdShift = 21
	RegisterPwcFieldPadforceholdMask  = 0x200000
)

// GetPadforcehold rtc pad force hold
func (r *RegisterPwcType) GetPadforcehold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldPadforceholdMask) != 0
}

// SetPadforcehold rtc pad force hold
func (r *RegisterPwcType) SetPadforcehold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwcFieldPadforceholdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwcFieldPadforceholdMask)
	}
}

// RegisterDigpwcType rtc configure register
type RegisterDigpwcType uint32

func (r *RegisterDigpwcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDigpwcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDigpwcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDigpwcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDigpwcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDigpwcFieldVddspipwrdrvShift = 0
	RegisterDigpwcFieldVddspipwrdrvMask  = 0x3
)

// GetVddspipwrdrv vdd_spi drv's software value
func (r *RegisterDigpwcType) GetVddspipwrdrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldVddspipwrdrvMask) >> RegisterDigpwcFieldVddspipwrdrvShift)
}

// SetVddspipwrdrv vdd_spi drv's software value
func (r *RegisterDigpwcType) SetVddspipwrdrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldVddspipwrdrvMask)|(uint32(value)<<RegisterDigpwcFieldVddspipwrdrvShift))
}

const (
	RegisterDigpwcFieldVddspipwrforceShift = 2
	RegisterDigpwcFieldVddspipwrforceMask  = 0x4
)

// GetVddspipwrforce vdd_spi drv use software value
func (r *RegisterDigpwcType) GetVddspipwrforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldVddspipwrforceMask) != 0
}

// SetVddspipwrforce vdd_spi drv use software value
func (r *RegisterDigpwcType) SetVddspipwrforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldVddspipwrforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldVddspipwrforceMask)
	}
}

const (
	RegisterDigpwcFieldLslpmemforcepdShift = 3
	RegisterDigpwcFieldLslpmemforcepdMask  = 0x8
)

// GetLslpmemforcepd memories in digital core force PD in sleep
func (r *RegisterDigpwcType) GetLslpmemforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldLslpmemforcepdMask) != 0
}

// SetLslpmemforcepd memories in digital core force PD in sleep
func (r *RegisterDigpwcType) SetLslpmemforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldLslpmemforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldLslpmemforcepdMask)
	}
}

const (
	RegisterDigpwcFieldLslpmemforcepuShift = 4
	RegisterDigpwcFieldLslpmemforcepuMask  = 0x10
)

// GetLslpmemforcepu memories in digital core force PU in sleep
func (r *RegisterDigpwcType) GetLslpmemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldLslpmemforcepuMask) != 0
}

// SetLslpmemforcepu memories in digital core force PU in sleep
func (r *RegisterDigpwcType) SetLslpmemforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldLslpmemforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldLslpmemforcepuMask)
	}
}

const (
	RegisterDigpwcFieldBtforcepdShift = 11
	RegisterDigpwcFieldBtforcepdMask  = 0x800
)

// GetBtforcepd bt force power down
func (r *RegisterDigpwcType) GetBtforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldBtforcepdMask) != 0
}

// SetBtforcepd bt force power down
func (r *RegisterDigpwcType) SetBtforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldBtforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldBtforcepdMask)
	}
}

const (
	RegisterDigpwcFieldBtforcepuShift = 12
	RegisterDigpwcFieldBtforcepuMask  = 0x1000
)

// GetBtforcepu bt force power up
func (r *RegisterDigpwcType) GetBtforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldBtforcepuMask) != 0
}

// SetBtforcepu bt force power up
func (r *RegisterDigpwcType) SetBtforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldBtforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldBtforcepuMask)
	}
}

const (
	RegisterDigpwcFieldDgperiforcepdShift = 13
	RegisterDigpwcFieldDgperiforcepdMask  = 0x2000
)

// GetDgperiforcepd digital peri force power down
func (r *RegisterDigpwcType) GetDgperiforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldDgperiforcepdMask) != 0
}

// SetDgperiforcepd digital peri force power down
func (r *RegisterDigpwcType) SetDgperiforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldDgperiforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldDgperiforcepdMask)
	}
}

const (
	RegisterDigpwcFieldDgperiforcepuShift = 14
	RegisterDigpwcFieldDgperiforcepuMask  = 0x4000
)

// GetDgperiforcepu digital peri force power up
func (r *RegisterDigpwcType) GetDgperiforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldDgperiforcepuMask) != 0
}

// SetDgperiforcepu digital peri force power up
func (r *RegisterDigpwcType) SetDgperiforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldDgperiforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldDgperiforcepuMask)
	}
}

const (
	RegisterDigpwcFieldFastmemforcelpdShift = 15
	RegisterDigpwcFieldFastmemforcelpdMask  = 0x8000
)

// GetFastmemforcelpd fastmemory retention mode in sleep
func (r *RegisterDigpwcType) GetFastmemforcelpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldFastmemforcelpdMask) != 0
}

// SetFastmemforcelpd fastmemory retention mode in sleep
func (r *RegisterDigpwcType) SetFastmemforcelpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldFastmemforcelpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldFastmemforcelpdMask)
	}
}

const (
	RegisterDigpwcFieldFastmemforcelpuShift = 16
	RegisterDigpwcFieldFastmemforcelpuMask  = 0x10000
)

// GetFastmemforcelpu fastmemory donlt entry retention mode in sleep
func (r *RegisterDigpwcType) GetFastmemforcelpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldFastmemforcelpuMask) != 0
}

// SetFastmemforcelpu fastmemory donlt entry retention mode in sleep
func (r *RegisterDigpwcType) SetFastmemforcelpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldFastmemforcelpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldFastmemforcelpuMask)
	}
}

const (
	RegisterDigpwcFieldWififorcepdShift = 17
	RegisterDigpwcFieldWififorcepdMask  = 0x20000
)

// GetWififorcepd wifi force power down
func (r *RegisterDigpwcType) GetWififorcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldWififorcepdMask) != 0
}

// SetWififorcepd wifi force power down
func (r *RegisterDigpwcType) SetWififorcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldWififorcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldWififorcepdMask)
	}
}

const (
	RegisterDigpwcFieldWififorcepuShift = 18
	RegisterDigpwcFieldWififorcepuMask  = 0x40000
)

// GetWififorcepu wifi force power up
func (r *RegisterDigpwcType) GetWififorcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldWififorcepuMask) != 0
}

// SetWififorcepu wifi force power up
func (r *RegisterDigpwcType) SetWififorcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldWififorcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldWififorcepuMask)
	}
}

const (
	RegisterDigpwcFieldDgwrapforcepdShift = 19
	RegisterDigpwcFieldDgwrapforcepdMask  = 0x80000
)

// GetDgwrapforcepd digital core force power down
func (r *RegisterDigpwcType) GetDgwrapforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldDgwrapforcepdMask) != 0
}

// SetDgwrapforcepd digital core force power down
func (r *RegisterDigpwcType) SetDgwrapforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldDgwrapforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldDgwrapforcepdMask)
	}
}

const (
	RegisterDigpwcFieldDgwrapforcepuShift = 20
	RegisterDigpwcFieldDgwrapforcepuMask  = 0x100000
)

// GetDgwrapforcepu digital core force power up
func (r *RegisterDigpwcType) GetDgwrapforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldDgwrapforcepuMask) != 0
}

// SetDgwrapforcepu digital core force power up
func (r *RegisterDigpwcType) SetDgwrapforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldDgwrapforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldDgwrapforcepuMask)
	}
}

const (
	RegisterDigpwcFieldCputopforcepdShift = 21
	RegisterDigpwcFieldCputopforcepdMask  = 0x200000
)

// GetCputopforcepd cpu core force power down
func (r *RegisterDigpwcType) GetCputopforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldCputopforcepdMask) != 0
}

// SetCputopforcepd cpu core force power down
func (r *RegisterDigpwcType) SetCputopforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldCputopforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldCputopforcepdMask)
	}
}

const (
	RegisterDigpwcFieldCputopforcepuShift = 22
	RegisterDigpwcFieldCputopforcepuMask  = 0x400000
)

// GetCputopforcepu cpu force power up
func (r *RegisterDigpwcType) GetCputopforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldCputopforcepuMask) != 0
}

// SetCputopforcepu cpu force power up
func (r *RegisterDigpwcType) SetCputopforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldCputopforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldCputopforcepuMask)
	}
}

const (
	RegisterDigpwcFieldBtpdenShift = 27
	RegisterDigpwcFieldBtpdenMask  = 0x8000000
)

// GetBtpden enable power down bt in sleep
func (r *RegisterDigpwcType) GetBtpden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldBtpdenMask) != 0
}

// SetBtpden enable power down bt in sleep
func (r *RegisterDigpwcType) SetBtpden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldBtpdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldBtpdenMask)
	}
}

const (
	RegisterDigpwcFieldDgperipdenShift = 28
	RegisterDigpwcFieldDgperipdenMask  = 0x10000000
)

// GetDgperipden enable power down digital peri in sleep
func (r *RegisterDigpwcType) GetDgperipden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldDgperipdenMask) != 0
}

// SetDgperipden enable power down digital peri in sleep
func (r *RegisterDigpwcType) SetDgperipden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldDgperipdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldDgperipdenMask)
	}
}

const (
	RegisterDigpwcFieldCputoppdenShift = 29
	RegisterDigpwcFieldCputoppdenMask  = 0x20000000
)

// GetCputoppden enable power down cpu in sleep
func (r *RegisterDigpwcType) GetCputoppden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldCputoppdenMask) != 0
}

// SetCputoppden enable power down cpu in sleep
func (r *RegisterDigpwcType) SetCputoppden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldCputoppdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldCputoppdenMask)
	}
}

const (
	RegisterDigpwcFieldWifipdenShift = 30
	RegisterDigpwcFieldWifipdenMask  = 0x40000000
)

// GetWifipden enable power down wifi in sleep
func (r *RegisterDigpwcType) GetWifipden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldWifipdenMask) != 0
}

// SetWifipden enable power down wifi in sleep
func (r *RegisterDigpwcType) SetWifipden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldWifipdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldWifipdenMask)
	}
}

const (
	RegisterDigpwcFieldDgwrappdenShift = 31
	RegisterDigpwcFieldDgwrappdenMask  = 0x80000000
)

// GetDgwrappden enable power down digital wrap in sleep
func (r *RegisterDigpwcType) GetDgwrappden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldDgwrappdenMask) != 0
}

// SetDgwrappden enable power down digital wrap in sleep
func (r *RegisterDigpwcType) SetDgwrappden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldDgwrappdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldDgwrappdenMask)
	}
}

// RegisterDigisoType rtc configure register
type RegisterDigisoType uint32

func (r *RegisterDigisoType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDigisoType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDigisoType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDigisoType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDigisoType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDigisoFieldForceoffShift = 7
	RegisterDigisoFieldForceoffMask  = 0x80
)

// GetForceoff DIG_ISO force off
func (r *RegisterDigisoType) GetForceoff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldForceoffMask) != 0
}

// SetForceoff DIG_ISO force off
func (r *RegisterDigisoType) SetForceoff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldForceoffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldForceoffMask)
	}
}

const (
	RegisterDigisoFieldForceonShift = 8
	RegisterDigisoFieldForceonMask  = 0x100
)

// GetForceon DIG_ISO force on
func (r *RegisterDigisoType) GetForceon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldForceonMask) != 0
}

// SetForceon DIG_ISO force on
func (r *RegisterDigisoType) SetForceon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldForceonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldForceonMask)
	}
}

const (
	RegisterDigisoFieldDgpadautoholdShift = 9
	RegisterDigisoFieldDgpadautoholdMask  = 0x200
)

// GetDgpadautohold read only register to indicate digital pad auto-hold status
func (r *RegisterDigisoType) GetDgpadautohold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldDgpadautoholdMask) != 0
}

const (
	RegisterDigisoFieldClrdgpadautoholdShift = 10
	RegisterDigisoFieldClrdgpadautoholdMask  = 0x400
)

// SetClrdgpadautohold wtite only register to clear digital pad auto-hold
func (r *RegisterDigisoType) SetClrdgpadautohold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldClrdgpadautoholdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldClrdgpadautoholdMask)
	}
}

const (
	RegisterDigisoFieldDgpadautoholdenShift = 11
	RegisterDigisoFieldDgpadautoholdenMask  = 0x800
)

// GetDgpadautoholden digital pad enable auto-hold
func (r *RegisterDigisoType) GetDgpadautoholden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldDgpadautoholdenMask) != 0
}

// SetDgpadautoholden digital pad enable auto-hold
func (r *RegisterDigisoType) SetDgpadautoholden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldDgpadautoholdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldDgpadautoholdenMask)
	}
}

const (
	RegisterDigisoFieldDgpadforcenoisoShift = 12
	RegisterDigisoFieldDgpadforcenoisoMask  = 0x1000
)

// GetDgpadforcenoiso digital pad force no ISO
func (r *RegisterDigisoType) GetDgpadforcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldDgpadforcenoisoMask) != 0
}

// SetDgpadforcenoiso digital pad force no ISO
func (r *RegisterDigisoType) SetDgpadforcenoiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldDgpadforcenoisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldDgpadforcenoisoMask)
	}
}

const (
	RegisterDigisoFieldDgpadforceisoShift = 13
	RegisterDigisoFieldDgpadforceisoMask  = 0x2000
)

// GetDgpadforceiso digital pad force ISO
func (r *RegisterDigisoType) GetDgpadforceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldDgpadforceisoMask) != 0
}

// SetDgpadforceiso digital pad force ISO
func (r *RegisterDigisoType) SetDgpadforceiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldDgpadforceisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldDgpadforceisoMask)
	}
}

const (
	RegisterDigisoFieldDgpadforceunholdShift = 14
	RegisterDigisoFieldDgpadforceunholdMask  = 0x4000
)

// GetDgpadforceunhold digital pad force un-hold
func (r *RegisterDigisoType) GetDgpadforceunhold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldDgpadforceunholdMask) != 0
}

// SetDgpadforceunhold digital pad force un-hold
func (r *RegisterDigisoType) SetDgpadforceunhold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldDgpadforceunholdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldDgpadforceunholdMask)
	}
}

const (
	RegisterDigisoFieldDgpadforceholdShift = 15
	RegisterDigisoFieldDgpadforceholdMask  = 0x8000
)

// GetDgpadforcehold digital pad force hold
func (r *RegisterDigisoType) GetDgpadforcehold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldDgpadforceholdMask) != 0
}

// SetDgpadforcehold digital pad force hold
func (r *RegisterDigisoType) SetDgpadforcehold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldDgpadforceholdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldDgpadforceholdMask)
	}
}

const (
	RegisterDigisoFieldBtforceisoShift = 22
	RegisterDigisoFieldBtforceisoMask  = 0x400000
)

// GetBtforceiso bt force ISO
func (r *RegisterDigisoType) GetBtforceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldBtforceisoMask) != 0
}

// SetBtforceiso bt force ISO
func (r *RegisterDigisoType) SetBtforceiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldBtforceisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldBtforceisoMask)
	}
}

const (
	RegisterDigisoFieldBtforcenoisoShift = 23
	RegisterDigisoFieldBtforcenoisoMask  = 0x800000
)

// GetBtforcenoiso bt force no ISO
func (r *RegisterDigisoType) GetBtforcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldBtforcenoisoMask) != 0
}

// SetBtforcenoiso bt force no ISO
func (r *RegisterDigisoType) SetBtforcenoiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldBtforcenoisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldBtforcenoisoMask)
	}
}

const (
	RegisterDigisoFieldDgperiforceisoShift = 24
	RegisterDigisoFieldDgperiforceisoMask  = 0x1000000
)

// GetDgperiforceiso Digital peri force ISO
func (r *RegisterDigisoType) GetDgperiforceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldDgperiforceisoMask) != 0
}

// SetDgperiforceiso Digital peri force ISO
func (r *RegisterDigisoType) SetDgperiforceiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldDgperiforceisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldDgperiforceisoMask)
	}
}

const (
	RegisterDigisoFieldDgperiforcenoisoShift = 25
	RegisterDigisoFieldDgperiforcenoisoMask  = 0x2000000
)

// GetDgperiforcenoiso digital peri force no ISO
func (r *RegisterDigisoType) GetDgperiforcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldDgperiforcenoisoMask) != 0
}

// SetDgperiforcenoiso digital peri force no ISO
func (r *RegisterDigisoType) SetDgperiforcenoiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldDgperiforcenoisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldDgperiforcenoisoMask)
	}
}

const (
	RegisterDigisoFieldCputopforceisoShift = 26
	RegisterDigisoFieldCputopforceisoMask  = 0x4000000
)

// GetCputopforceiso cpu force ISO
func (r *RegisterDigisoType) GetCputopforceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldCputopforceisoMask) != 0
}

// SetCputopforceiso cpu force ISO
func (r *RegisterDigisoType) SetCputopforceiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldCputopforceisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldCputopforceisoMask)
	}
}

const (
	RegisterDigisoFieldCputopforcenoisoShift = 27
	RegisterDigisoFieldCputopforcenoisoMask  = 0x8000000
)

// GetCputopforcenoiso cpu force no ISO
func (r *RegisterDigisoType) GetCputopforcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldCputopforcenoisoMask) != 0
}

// SetCputopforcenoiso cpu force no ISO
func (r *RegisterDigisoType) SetCputopforcenoiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldCputopforcenoisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldCputopforcenoisoMask)
	}
}

const (
	RegisterDigisoFieldWififorceisoShift = 28
	RegisterDigisoFieldWififorceisoMask  = 0x10000000
)

// GetWififorceiso wifi force ISO
func (r *RegisterDigisoType) GetWififorceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldWififorceisoMask) != 0
}

// SetWififorceiso wifi force ISO
func (r *RegisterDigisoType) SetWififorceiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldWififorceisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldWififorceisoMask)
	}
}

const (
	RegisterDigisoFieldWififorcenoisoShift = 29
	RegisterDigisoFieldWififorcenoisoMask  = 0x20000000
)

// GetWififorcenoiso wifi force no ISO
func (r *RegisterDigisoType) GetWififorcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldWififorcenoisoMask) != 0
}

// SetWififorcenoiso wifi force no ISO
func (r *RegisterDigisoType) SetWififorcenoiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldWififorcenoisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldWififorcenoisoMask)
	}
}

const (
	RegisterDigisoFieldDgwrapforceisoShift = 30
	RegisterDigisoFieldDgwrapforceisoMask  = 0x40000000
)

// GetDgwrapforceiso digital core force ISO
func (r *RegisterDigisoType) GetDgwrapforceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldDgwrapforceisoMask) != 0
}

// SetDgwrapforceiso digital core force ISO
func (r *RegisterDigisoType) SetDgwrapforceiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldDgwrapforceisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldDgwrapforceisoMask)
	}
}

const (
	RegisterDigisoFieldDgwrapforcenoisoShift = 31
	RegisterDigisoFieldDgwrapforcenoisoMask  = 0x80000000
)

// GetDgwrapforcenoiso digital core force no ISO
func (r *RegisterDigisoType) GetDgwrapforcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldDgwrapforcenoisoMask) != 0
}

// SetDgwrapforcenoiso digital core force no ISO
func (r *RegisterDigisoType) SetDgwrapforcenoiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldDgwrapforcenoisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldDgwrapforcenoisoMask)
	}
}

// RegisterWdtconfig0Type rtc configure register
type RegisterWdtconfig0Type uint32

func (r *RegisterWdtconfig0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWdtconfig0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWdtconfig0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWdtconfig0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWdtconfig0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWdtconfig0FieldWdtchipresetwidthShift = 0
	RegisterWdtconfig0FieldWdtchipresetwidthMask  = 0xff
)

// GetWdtchipresetwidth chip reset siginal pulse width
func (r *RegisterWdtconfig0Type) GetWdtchipresetwidth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtchipresetwidthMask) >> RegisterWdtconfig0FieldWdtchipresetwidthShift)
}

// SetWdtchipresetwidth chip reset siginal pulse width
func (r *RegisterWdtconfig0Type) SetWdtchipresetwidth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtchipresetwidthMask)|(uint32(value)<<RegisterWdtconfig0FieldWdtchipresetwidthShift))
}

const (
	RegisterWdtconfig0FieldWdtchipresetenShift = 8
	RegisterWdtconfig0FieldWdtchipresetenMask  = 0x100
)

// GetWdtchipreseten wdt reset whole chip enable
func (r *RegisterWdtconfig0Type) GetWdtchipreseten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtchipresetenMask) != 0
}

// SetWdtchipreseten wdt reset whole chip enable
func (r *RegisterWdtconfig0Type) SetWdtchipreseten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdtconfig0FieldWdtchipresetenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtchipresetenMask)
	}
}

const (
	RegisterWdtconfig0FieldWdtpauseinslpShift = 9
	RegisterWdtconfig0FieldWdtpauseinslpMask  = 0x200
)

// GetWdtpauseinslp pause WDT in sleep
func (r *RegisterWdtconfig0Type) GetWdtpauseinslp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtpauseinslpMask) != 0
}

// SetWdtpauseinslp pause WDT in sleep
func (r *RegisterWdtconfig0Type) SetWdtpauseinslp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdtconfig0FieldWdtpauseinslpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtpauseinslpMask)
	}
}

const (
	RegisterWdtconfig0FieldWdtappcpuresetenShift = 10
	RegisterWdtconfig0FieldWdtappcpuresetenMask  = 0x400
)

// GetWdtappcpureseten enable WDT reset APP CPU
func (r *RegisterWdtconfig0Type) GetWdtappcpureseten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtappcpuresetenMask) != 0
}

// SetWdtappcpureseten enable WDT reset APP CPU
func (r *RegisterWdtconfig0Type) SetWdtappcpureseten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdtconfig0FieldWdtappcpuresetenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtappcpuresetenMask)
	}
}

const (
	RegisterWdtconfig0FieldWdtprocpuresetenShift = 11
	RegisterWdtconfig0FieldWdtprocpuresetenMask  = 0x800
)

// GetWdtprocpureseten enable WDT reset PRO CPU
func (r *RegisterWdtconfig0Type) GetWdtprocpureseten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtprocpuresetenMask) != 0
}

// SetWdtprocpureseten enable WDT reset PRO CPU
func (r *RegisterWdtconfig0Type) SetWdtprocpureseten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdtconfig0FieldWdtprocpuresetenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtprocpuresetenMask)
	}
}

const (
	RegisterWdtconfig0FieldWdtflashbootmodenShift = 12
	RegisterWdtconfig0FieldWdtflashbootmodenMask  = 0x1000
)

// GetWdtflashbootmoden enable WDT in flash boot
func (r *RegisterWdtconfig0Type) GetWdtflashbootmoden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtflashbootmodenMask) != 0
}

// SetWdtflashbootmoden enable WDT in flash boot
func (r *RegisterWdtconfig0Type) SetWdtflashbootmoden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdtconfig0FieldWdtflashbootmodenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtflashbootmodenMask)
	}
}

const (
	RegisterWdtconfig0FieldWdtsysresetlengthShift = 13
	RegisterWdtconfig0FieldWdtsysresetlengthMask  = 0xe000
)

// GetWdtsysresetlength system reset counter length
func (r *RegisterWdtconfig0Type) GetWdtsysresetlength() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtsysresetlengthMask) >> RegisterWdtconfig0FieldWdtsysresetlengthShift)
}

// SetWdtsysresetlength system reset counter length
func (r *RegisterWdtconfig0Type) SetWdtsysresetlength(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtsysresetlengthMask)|(uint32(value)<<RegisterWdtconfig0FieldWdtsysresetlengthShift))
}

const (
	RegisterWdtconfig0FieldWdtcpuresetlengthShift = 16
	RegisterWdtconfig0FieldWdtcpuresetlengthMask  = 0x70000
)

// GetWdtcpuresetlength CPU reset counter length
func (r *RegisterWdtconfig0Type) GetWdtcpuresetlength() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtcpuresetlengthMask) >> RegisterWdtconfig0FieldWdtcpuresetlengthShift)
}

// SetWdtcpuresetlength CPU reset counter length
func (r *RegisterWdtconfig0Type) SetWdtcpuresetlength(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtcpuresetlengthMask)|(uint32(value)<<RegisterWdtconfig0FieldWdtcpuresetlengthShift))
}

const (
	RegisterWdtconfig0FieldWdtstg3Shift = 19
	RegisterWdtconfig0FieldWdtstg3Mask  = 0x380000
)

// GetWdtstg3 1: interrupt stage en
func (r *RegisterWdtconfig0Type) GetWdtstg3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtstg3Mask) >> RegisterWdtconfig0FieldWdtstg3Shift)
}

// SetWdtstg3 1: interrupt stage en
func (r *RegisterWdtconfig0Type) SetWdtstg3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtstg3Mask)|(uint32(value)<<RegisterWdtconfig0FieldWdtstg3Shift))
}

const (
	RegisterWdtconfig0FieldWdtstg2Shift = 22
	RegisterWdtconfig0FieldWdtstg2Mask  = 0x1c00000
)

// GetWdtstg2 1: interrupt stage en
func (r *RegisterWdtconfig0Type) GetWdtstg2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtstg2Mask) >> RegisterWdtconfig0FieldWdtstg2Shift)
}

// SetWdtstg2 1: interrupt stage en
func (r *RegisterWdtconfig0Type) SetWdtstg2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtstg2Mask)|(uint32(value)<<RegisterWdtconfig0FieldWdtstg2Shift))
}

const (
	RegisterWdtconfig0FieldWdtstg1Shift = 25
	RegisterWdtconfig0FieldWdtstg1Mask  = 0xe000000
)

// GetWdtstg1 1: interrupt stage en
func (r *RegisterWdtconfig0Type) GetWdtstg1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtstg1Mask) >> RegisterWdtconfig0FieldWdtstg1Shift)
}

// SetWdtstg1 1: interrupt stage en
func (r *RegisterWdtconfig0Type) SetWdtstg1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtstg1Mask)|(uint32(value)<<RegisterWdtconfig0FieldWdtstg1Shift))
}

const (
	RegisterWdtconfig0FieldWdtstg0Shift = 28
	RegisterWdtconfig0FieldWdtstg0Mask  = 0x70000000
)

// GetWdtstg0 1: interrupt stage en
func (r *RegisterWdtconfig0Type) GetWdtstg0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtstg0Mask) >> RegisterWdtconfig0FieldWdtstg0Shift)
}

// SetWdtstg0 1: interrupt stage en
func (r *RegisterWdtconfig0Type) SetWdtstg0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtstg0Mask)|(uint32(value)<<RegisterWdtconfig0FieldWdtstg0Shift))
}

const (
	RegisterWdtconfig0FieldWdtenShift = 31
	RegisterWdtconfig0FieldWdtenMask  = 0x80000000
)

// GetWdten enable rtc wdt
func (r *RegisterWdtconfig0Type) GetWdten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtenMask) != 0
}

// SetWdten enable rtc wdt
func (r *RegisterWdtconfig0Type) SetWdten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdtconfig0FieldWdtenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtenMask)
	}
}

// RegisterWdtconfig1Type rtc configure register
type RegisterWdtconfig1Type uint32

func (r *RegisterWdtconfig1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWdtconfig1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWdtconfig1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWdtconfig1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWdtconfig1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWdtconfig1FieldWdtstg0holdShift = 0
	RegisterWdtconfig1FieldWdtstg0holdMask  = 0xffffffff
)

// GetWdtstg0hold the hold time of stage0
func (r *RegisterWdtconfig1Type) GetWdtstg0hold() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig1FieldWdtstg0holdMask) >> RegisterWdtconfig1FieldWdtstg0holdShift)
}

// SetWdtstg0hold the hold time of stage0
func (r *RegisterWdtconfig1Type) SetWdtstg0hold(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig1FieldWdtstg0holdMask)|(uint32(value)<<RegisterWdtconfig1FieldWdtstg0holdShift))
}

// RegisterWdtconfig2Type rtc configure register
type RegisterWdtconfig2Type uint32

func (r *RegisterWdtconfig2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWdtconfig2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWdtconfig2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWdtconfig2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWdtconfig2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWdtconfig2FieldWdtstg1holdShift = 0
	RegisterWdtconfig2FieldWdtstg1holdMask  = 0xffffffff
)

// GetWdtstg1hold the hold time of stage1
func (r *RegisterWdtconfig2Type) GetWdtstg1hold() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig2FieldWdtstg1holdMask) >> RegisterWdtconfig2FieldWdtstg1holdShift)
}

// SetWdtstg1hold the hold time of stage1
func (r *RegisterWdtconfig2Type) SetWdtstg1hold(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig2FieldWdtstg1holdMask)|(uint32(value)<<RegisterWdtconfig2FieldWdtstg1holdShift))
}

// RegisterWdtconfig3Type rtc configure register
type RegisterWdtconfig3Type uint32

func (r *RegisterWdtconfig3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWdtconfig3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWdtconfig3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWdtconfig3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWdtconfig3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWdtconfig3FieldWdtstg2holdShift = 0
	RegisterWdtconfig3FieldWdtstg2holdMask  = 0xffffffff
)

// GetWdtstg2hold the hold time of stage2
func (r *RegisterWdtconfig3Type) GetWdtstg2hold() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig3FieldWdtstg2holdMask) >> RegisterWdtconfig3FieldWdtstg2holdShift)
}

// SetWdtstg2hold the hold time of stage2
func (r *RegisterWdtconfig3Type) SetWdtstg2hold(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig3FieldWdtstg2holdMask)|(uint32(value)<<RegisterWdtconfig3FieldWdtstg2holdShift))
}

// RegisterWdtconfig4Type rtc configure register
type RegisterWdtconfig4Type uint32

func (r *RegisterWdtconfig4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWdtconfig4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWdtconfig4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWdtconfig4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWdtconfig4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWdtconfig4FieldWdtstg3holdShift = 0
	RegisterWdtconfig4FieldWdtstg3holdMask  = 0xffffffff
)

// GetWdtstg3hold the hold time of stage3
func (r *RegisterWdtconfig4Type) GetWdtstg3hold() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig4FieldWdtstg3holdMask) >> RegisterWdtconfig4FieldWdtstg3holdShift)
}

// SetWdtstg3hold the hold time of stage3
func (r *RegisterWdtconfig4Type) SetWdtstg3hold(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig4FieldWdtstg3holdMask)|(uint32(value)<<RegisterWdtconfig4FieldWdtstg3holdShift))
}

// RegisterWdtfeedType rtc configure register
type RegisterWdtfeedType uint32

func (r *RegisterWdtfeedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWdtfeedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWdtfeedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWdtfeedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWdtfeedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWdtfeedFieldWdtfeedShift = 31
	RegisterWdtfeedFieldWdtfeedMask  = 0x80000000
)

// SetWdtfeed sw feed rtc wdt
func (r *RegisterWdtfeedType) SetWdtfeed(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdtfeedFieldWdtfeedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdtfeedFieldWdtfeedMask)
	}
}

// RegisterWdtwprotectType rtc configure register
type RegisterWdtwprotectType uint32

func (r *RegisterWdtwprotectType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWdtwprotectType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWdtwprotectType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWdtwprotectType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWdtwprotectType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWdtwprotectFieldWdtwkeyShift = 0
	RegisterWdtwprotectFieldWdtwkeyMask  = 0xffffffff
)

// GetWdtwkey the key of rtc wdt
func (r *RegisterWdtwprotectType) GetWdtwkey() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtwprotectFieldWdtwkeyMask) >> RegisterWdtwprotectFieldWdtwkeyShift)
}

// SetWdtwkey the key of rtc wdt
func (r *RegisterWdtwprotectType) SetWdtwkey(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtwprotectFieldWdtwkeyMask)|(uint32(value)<<RegisterWdtwprotectFieldWdtwkeyShift))
}

// RegisterSwdconfType rtc configure register
type RegisterSwdconfType uint32

func (r *RegisterSwdconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwdconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwdconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwdconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwdconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSwdconfFieldSwdresetflagShift = 0
	RegisterSwdconfFieldSwdresetflagMask  = 0x1
)

// GetSwdresetflag swd reset flag
func (r *RegisterSwdconfType) GetSwdresetflag() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwdconfFieldSwdresetflagMask) != 0
}

const (
	RegisterSwdconfFieldSwdfeedintShift = 1
	RegisterSwdconfFieldSwdfeedintMask  = 0x2
)

// GetSwdfeedint swd interrupt for feeding
func (r *RegisterSwdconfType) GetSwdfeedint() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwdconfFieldSwdfeedintMask) != 0
}

const (
	RegisterSwdconfFieldSwdbypassrstShift = 17
	RegisterSwdconfFieldSwdbypassrstMask  = 0x20000
)

// GetSwdbypassrst Bypass swd rst
func (r *RegisterSwdconfType) GetSwdbypassrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwdconfFieldSwdbypassrstMask) != 0
}

// SetSwdbypassrst Bypass swd rst
func (r *RegisterSwdconfType) SetSwdbypassrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwdconfFieldSwdbypassrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwdconfFieldSwdbypassrstMask)
	}
}

const (
	RegisterSwdconfFieldSwdsignalwidthShift = 18
	RegisterSwdconfFieldSwdsignalwidthMask  = 0xffc0000
)

// GetSwdsignalwidth adjust signal width send to swd
func (r *RegisterSwdconfType) GetSwdsignalwidth() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSwdconfFieldSwdsignalwidthMask) >> RegisterSwdconfFieldSwdsignalwidthShift)
}

// SetSwdsignalwidth adjust signal width send to swd
func (r *RegisterSwdconfType) SetSwdsignalwidth(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwdconfFieldSwdsignalwidthMask)|(uint32(value)<<RegisterSwdconfFieldSwdsignalwidthShift))
}

const (
	RegisterSwdconfFieldSwdrstflagclrShift = 28
	RegisterSwdconfFieldSwdrstflagclrMask  = 0x10000000
)

// SetSwdrstflagclr reset swd reset flag
func (r *RegisterSwdconfType) SetSwdrstflagclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwdconfFieldSwdrstflagclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwdconfFieldSwdrstflagclrMask)
	}
}

const (
	RegisterSwdconfFieldSwdfeedShift = 29
	RegisterSwdconfFieldSwdfeedMask  = 0x20000000
)

// SetSwdfeed Sw feed swd
func (r *RegisterSwdconfType) SetSwdfeed(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwdconfFieldSwdfeedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwdconfFieldSwdfeedMask)
	}
}

const (
	RegisterSwdconfFieldSwddisableShift = 30
	RegisterSwdconfFieldSwddisableMask  = 0x40000000
)

// GetSwddisable disabel SWD
func (r *RegisterSwdconfType) GetSwddisable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwdconfFieldSwddisableMask) != 0
}

// SetSwddisable disabel SWD
func (r *RegisterSwdconfType) SetSwddisable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwdconfFieldSwddisableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwdconfFieldSwddisableMask)
	}
}

const (
	RegisterSwdconfFieldSwdautofeedenShift = 31
	RegisterSwdconfFieldSwdautofeedenMask  = 0x80000000
)

// GetSwdautofeeden automatically feed swd when int comes
func (r *RegisterSwdconfType) GetSwdautofeeden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwdconfFieldSwdautofeedenMask) != 0
}

// SetSwdautofeeden automatically feed swd when int comes
func (r *RegisterSwdconfType) SetSwdautofeeden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwdconfFieldSwdautofeedenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwdconfFieldSwdautofeedenMask)
	}
}

// RegisterSwdwprotectType rtc configure register
type RegisterSwdwprotectType uint32

func (r *RegisterSwdwprotectType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwdwprotectType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwdwprotectType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwdwprotectType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwdwprotectType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSwdwprotectFieldSwdwkeyShift = 0
	RegisterSwdwprotectFieldSwdwkeyMask  = 0xffffffff
)

// GetSwdwkey the key of super wdt
func (r *RegisterSwdwprotectType) GetSwdwkey() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSwdwprotectFieldSwdwkeyMask) >> RegisterSwdwprotectFieldSwdwkeyShift)
}

// SetSwdwkey the key of super wdt
func (r *RegisterSwdwprotectType) SetSwdwkey(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwdwprotectFieldSwdwkeyMask)|(uint32(value)<<RegisterSwdwprotectFieldSwdwkeyShift))
}

// RegisterSwcpustallType rtc configure register
type RegisterSwcpustallType uint32

func (r *RegisterSwcpustallType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwcpustallType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwcpustallType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwcpustallType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwcpustallType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSwcpustallFieldSwstallappcpuc1Shift = 20
	RegisterSwcpustallFieldSwstallappcpuc1Mask  = 0x3f00000
)

// GetSwstallappcpuc1 {reg_sw_stall_appcpu_c1[5:0]
func (r *RegisterSwcpustallType) GetSwstallappcpuc1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSwcpustallFieldSwstallappcpuc1Mask) >> RegisterSwcpustallFieldSwstallappcpuc1Shift)
}

// SetSwstallappcpuc1 {reg_sw_stall_appcpu_c1[5:0]
func (r *RegisterSwcpustallType) SetSwstallappcpuc1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwcpustallFieldSwstallappcpuc1Mask)|(uint32(value)<<RegisterSwcpustallFieldSwstallappcpuc1Shift))
}

const (
	RegisterSwcpustallFieldSwstallprocpuc1Shift = 26
	RegisterSwcpustallFieldSwstallprocpuc1Mask  = 0xfc000000
)

// GetSwstallprocpuc1 stall cpu by software
func (r *RegisterSwcpustallType) GetSwstallprocpuc1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSwcpustallFieldSwstallprocpuc1Mask) >> RegisterSwcpustallFieldSwstallprocpuc1Shift)
}

// SetSwstallprocpuc1 stall cpu by software
func (r *RegisterSwcpustallType) SetSwstallprocpuc1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwcpustallFieldSwstallprocpuc1Mask)|(uint32(value)<<RegisterSwcpustallFieldSwstallprocpuc1Shift))
}

// RegisterStore4Type rtc configure register
type RegisterStore4Type uint32

func (r *RegisterStore4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStore4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStore4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStore4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStore4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStore4FieldScratch4Shift = 0
	RegisterStore4FieldScratch4Mask  = 0xffffffff
)

// GetScratch4 reserved register
func (r *RegisterStore4Type) GetScratch4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStore4FieldScratch4Mask) >> RegisterStore4FieldScratch4Shift)
}

// SetScratch4 reserved register
func (r *RegisterStore4Type) SetScratch4(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStore4FieldScratch4Mask)|(uint32(value)<<RegisterStore4FieldScratch4Shift))
}

// RegisterStore5Type rtc configure register
type RegisterStore5Type uint32

func (r *RegisterStore5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStore5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStore5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStore5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStore5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStore5FieldScratch5Shift = 0
	RegisterStore5FieldScratch5Mask  = 0xffffffff
)

// GetScratch5 reserved register
func (r *RegisterStore5Type) GetScratch5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStore5FieldScratch5Mask) >> RegisterStore5FieldScratch5Shift)
}

// SetScratch5 reserved register
func (r *RegisterStore5Type) SetScratch5(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStore5FieldScratch5Mask)|(uint32(value)<<RegisterStore5FieldScratch5Shift))
}

// RegisterStore6Type rtc configure register
type RegisterStore6Type uint32

func (r *RegisterStore6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStore6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStore6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStore6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStore6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStore6FieldScratch6Shift = 0
	RegisterStore6FieldScratch6Mask  = 0xffffffff
)

// GetScratch6 reserved register
func (r *RegisterStore6Type) GetScratch6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStore6FieldScratch6Mask) >> RegisterStore6FieldScratch6Shift)
}

// SetScratch6 reserved register
func (r *RegisterStore6Type) SetScratch6(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStore6FieldScratch6Mask)|(uint32(value)<<RegisterStore6FieldScratch6Shift))
}

// RegisterStore7Type rtc configure register
type RegisterStore7Type uint32

func (r *RegisterStore7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStore7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStore7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStore7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStore7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStore7FieldScratch7Shift = 0
	RegisterStore7FieldScratch7Mask  = 0xffffffff
)

// GetScratch7 reserved register
func (r *RegisterStore7Type) GetScratch7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStore7FieldScratch7Mask) >> RegisterStore7FieldScratch7Shift)
}

// SetScratch7 reserved register
func (r *RegisterStore7Type) SetScratch7(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStore7FieldScratch7Mask)|(uint32(value)<<RegisterStore7FieldScratch7Shift))
}

// RegisterLowpowerstType rtc configure register
type RegisterLowpowerstType uint32

func (r *RegisterLowpowerstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLowpowerstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLowpowerstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLowpowerstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLowpowerstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLowpowerstFieldXpdrom0Shift = 0
	RegisterLowpowerstFieldXpdrom0Mask  = 0x1
)

// GetXpdrom0 rom0 power down
func (r *RegisterLowpowerstType) GetXpdrom0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpowerstFieldXpdrom0Mask) != 0
}

const (
	RegisterLowpowerstFieldXpddigdcdcShift = 2
	RegisterLowpowerstFieldXpddigdcdcMask  = 0x4
)

// GetXpddigdcdc External DCDC power down
func (r *RegisterLowpowerstType) GetXpddigdcdc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpowerstFieldXpddigdcdcMask) != 0
}

const (
	RegisterLowpowerstFieldPeriisoShift = 3
	RegisterLowpowerstFieldPeriisoMask  = 0x8
)

// GetPeriiso rtc peripheral iso
func (r *RegisterLowpowerstType) GetPeriiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpowerstFieldPeriisoMask) != 0
}

const (
	RegisterLowpowerstFieldXpdrtcperiShift = 4
	RegisterLowpowerstFieldXpdrtcperiMask  = 0x10
)

// GetXpdrtcperi rtc peripheral power down
func (r *RegisterLowpowerstType) GetXpdrtcperi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpowerstFieldXpdrtcperiMask) != 0
}

const (
	RegisterLowpowerstFieldWifiisoShift = 5
	RegisterLowpowerstFieldWifiisoMask  = 0x20
)

// GetWifiiso wifi iso
func (r *RegisterLowpowerstType) GetWifiiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpowerstFieldWifiisoMask) != 0
}

const (
	RegisterLowpowerstFieldXpdwifiShift = 6
	RegisterLowpowerstFieldXpdwifiMask  = 0x40
)

// GetXpdwifi wifi wrap power down
func (r *RegisterLowpowerstType) GetXpdwifi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpowerstFieldXpdwifiMask) != 0
}

const (
	RegisterLowpowerstFieldDigisoShift = 7
	RegisterLowpowerstFieldDigisoMask  = 0x80
)

// GetDigiso digital wrap iso
func (r *RegisterLowpowerstType) GetDigiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpowerstFieldDigisoMask) != 0
}

const (
	RegisterLowpowerstFieldXpddigShift = 8
	RegisterLowpowerstFieldXpddigMask  = 0x100
)

// GetXpddig digital wrap power down
func (r *RegisterLowpowerstType) GetXpddig() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpowerstFieldXpddigMask) != 0
}

const (
	RegisterLowpowerstFieldTouchstatestartShift = 9
	RegisterLowpowerstFieldTouchstatestartMask  = 0x200
)

// GetTouchstatestart touch should start to work
func (r *RegisterLowpowerstType) GetTouchstatestart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpowerstFieldTouchstatestartMask) != 0
}

const (
	RegisterLowpowerstFieldTouchstateswitchShift = 10
	RegisterLowpowerstFieldTouchstateswitchMask  = 0x400
)

// GetTouchstateswitch touch is about to working. Switch rtc main state
func (r *RegisterLowpowerstType) GetTouchstateswitch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpowerstFieldTouchstateswitchMask) != 0
}

const (
	RegisterLowpowerstFieldTouchstateslpShift = 11
	RegisterLowpowerstFieldTouchstateslpMask  = 0x800
)

// GetTouchstateslp touch is in sleep state
func (r *RegisterLowpowerstType) GetTouchstateslp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpowerstFieldTouchstateslpMask) != 0
}

const (
	RegisterLowpowerstFieldTouchstatedoneShift = 12
	RegisterLowpowerstFieldTouchstatedoneMask  = 0x1000
)

// GetTouchstatedone touch is done
func (r *RegisterLowpowerstType) GetTouchstatedone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpowerstFieldTouchstatedoneMask) != 0
}

const (
	RegisterLowpowerstFieldCocpustatestartShift = 13
	RegisterLowpowerstFieldCocpustatestartMask  = 0x2000
)

// GetCocpustatestart ulp/cocpu should start to work
func (r *RegisterLowpowerstType) GetCocpustatestart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpowerstFieldCocpustatestartMask) != 0
}

const (
	RegisterLowpowerstFieldCocpustateswitchShift = 14
	RegisterLowpowerstFieldCocpustateswitchMask  = 0x4000
)

// GetCocpustateswitch ulp/cocpu is about to working. Switch rtc main state
func (r *RegisterLowpowerstType) GetCocpustateswitch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpowerstFieldCocpustateswitchMask) != 0
}

const (
	RegisterLowpowerstFieldCocpustateslpShift = 15
	RegisterLowpowerstFieldCocpustateslpMask  = 0x8000
)

// GetCocpustateslp ulp/cocpu is in sleep state
func (r *RegisterLowpowerstType) GetCocpustateslp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpowerstFieldCocpustateslpMask) != 0
}

const (
	RegisterLowpowerstFieldCocpustatedoneShift = 16
	RegisterLowpowerstFieldCocpustatedoneMask  = 0x10000
)

// GetCocpustatedone ulp/cocpu is done
func (r *RegisterLowpowerstType) GetCocpustatedone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpowerstFieldCocpustatedoneMask) != 0
}

const (
	RegisterLowpowerstFieldMainstatextalisoShift = 17
	RegisterLowpowerstFieldMainstatextalisoMask  = 0x20000
)

// GetMainstatextaliso no use any more
func (r *RegisterLowpowerstType) GetMainstatextaliso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpowerstFieldMainstatextalisoMask) != 0
}

const (
	RegisterLowpowerstFieldMainstatepllonShift = 18
	RegisterLowpowerstFieldMainstatepllonMask  = 0x40000
)

// GetMainstatepllon rtc main state machine is in states that pll should be running
func (r *RegisterLowpowerstType) GetMainstatepllon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpowerstFieldMainstatepllonMask) != 0
}

const (
	RegisterLowpowerstFieldRdyforwakeupShift = 19
	RegisterLowpowerstFieldRdyforwakeupMask  = 0x80000
)

// GetRdyforwakeup rtc is ready to receive wake up trigger from wake up source
func (r *RegisterLowpowerstType) GetRdyforwakeup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpowerstFieldRdyforwakeupMask) != 0
}

const (
	RegisterLowpowerstFieldMainstatewaitendShift = 20
	RegisterLowpowerstFieldMainstatewaitendMask  = 0x100000
)

// GetMainstatewaitend rtc main state machine has been waited for some cycles
func (r *RegisterLowpowerstType) GetMainstatewaitend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpowerstFieldMainstatewaitendMask) != 0
}

const (
	RegisterLowpowerstFieldInwakeupstateShift = 21
	RegisterLowpowerstFieldInwakeupstateMask  = 0x200000
)

// GetInwakeupstate rtc main state machine is in the states of wakeup process
func (r *RegisterLowpowerstType) GetInwakeupstate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpowerstFieldInwakeupstateMask) != 0
}

const (
	RegisterLowpowerstFieldInlowpowerstateShift = 22
	RegisterLowpowerstFieldInlowpowerstateMask  = 0x400000
)

// GetInlowpowerstate rtc main state machine is in the states of low power
func (r *RegisterLowpowerstType) GetInlowpowerstate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpowerstFieldInlowpowerstateMask) != 0
}

const (
	RegisterLowpowerstFieldMainstateinwait8mShift = 23
	RegisterLowpowerstFieldMainstateinwait8mMask  = 0x800000
)

// GetMainstateinwait8m rtc main state machine is in wait 8m state
func (r *RegisterLowpowerstType) GetMainstateinwait8m() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpowerstFieldMainstateinwait8mMask) != 0
}

const (
	RegisterLowpowerstFieldMainstateinwaitpllShift = 24
	RegisterLowpowerstFieldMainstateinwaitpllMask  = 0x1000000
)

// GetMainstateinwaitpll rtc main state machine is in wait pll state
func (r *RegisterLowpowerstType) GetMainstateinwaitpll() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpowerstFieldMainstateinwaitpllMask) != 0
}

const (
	RegisterLowpowerstFieldMainstateinwaitxtlShift = 25
	RegisterLowpowerstFieldMainstateinwaitxtlMask  = 0x2000000
)

// GetMainstateinwaitxtl rtc main state machine is in wait xtal state
func (r *RegisterLowpowerstType) GetMainstateinwaitxtl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpowerstFieldMainstateinwaitxtlMask) != 0
}

const (
	RegisterLowpowerstFieldMainstateinslpShift = 26
	RegisterLowpowerstFieldMainstateinslpMask  = 0x4000000
)

// GetMainstateinslp rtc main state machine is in sleep state
func (r *RegisterLowpowerstType) GetMainstateinslp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpowerstFieldMainstateinslpMask) != 0
}

const (
	RegisterLowpowerstFieldMainstateinidleShift = 27
	RegisterLowpowerstFieldMainstateinidleMask  = 0x8000000
)

// GetMainstateinidle rtc main state machine is in idle state
func (r *RegisterLowpowerstType) GetMainstateinidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpowerstFieldMainstateinidleMask) != 0
}

const (
	RegisterLowpowerstFieldMainstateShift = 28
	RegisterLowpowerstFieldMainstateMask  = 0xf0000000
)

// GetMainstate rtc main state machine status
func (r *RegisterLowpowerstType) GetMainstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLowpowerstFieldMainstateMask) >> RegisterLowpowerstFieldMainstateShift)
}

// RegisterDiag0Type rtc configure register
type RegisterDiag0Type uint32

func (r *RegisterDiag0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiag0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiag0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiag0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiag0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiag0FieldLowpowerdiag1Shift = 0
	RegisterDiag0FieldLowpowerdiag1Mask  = 0xffffffff
)

func (r *RegisterDiag0Type) GetLowpowerdiag1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDiag0FieldLowpowerdiag1Mask) >> RegisterDiag0FieldLowpowerdiag1Shift)
}

// RegisterPadholdType rtc configure register
type RegisterPadholdType uint32

func (r *RegisterPadholdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPadholdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPadholdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPadholdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPadholdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPadholdFieldGpiopin0holdShift = 0
	RegisterPadholdFieldGpiopin0holdMask  = 0x1
)

// GetGpiopin0hold the hold configure of rtc gpio0
func (r *RegisterPadholdType) GetGpiopin0hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldGpiopin0holdMask) != 0
}

// SetGpiopin0hold the hold configure of rtc gpio0
func (r *RegisterPadholdType) SetGpiopin0hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadholdFieldGpiopin0holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadholdFieldGpiopin0holdMask)
	}
}

const (
	RegisterPadholdFieldGpiopin1holdShift = 1
	RegisterPadholdFieldGpiopin1holdMask  = 0x2
)

// GetGpiopin1hold the hold configure of rtc gpio1
func (r *RegisterPadholdType) GetGpiopin1hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldGpiopin1holdMask) != 0
}

// SetGpiopin1hold the hold configure of rtc gpio1
func (r *RegisterPadholdType) SetGpiopin1hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadholdFieldGpiopin1holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadholdFieldGpiopin1holdMask)
	}
}

const (
	RegisterPadholdFieldGpiopin2holdShift = 2
	RegisterPadholdFieldGpiopin2holdMask  = 0x4
)

// GetGpiopin2hold the hold configure of rtc gpio2
func (r *RegisterPadholdType) GetGpiopin2hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldGpiopin2holdMask) != 0
}

// SetGpiopin2hold the hold configure of rtc gpio2
func (r *RegisterPadholdType) SetGpiopin2hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadholdFieldGpiopin2holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadholdFieldGpiopin2holdMask)
	}
}

const (
	RegisterPadholdFieldGpiopin3holdShift = 3
	RegisterPadholdFieldGpiopin3holdMask  = 0x8
)

// GetGpiopin3hold the hold configure of rtc gpio3
func (r *RegisterPadholdType) GetGpiopin3hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldGpiopin3holdMask) != 0
}

// SetGpiopin3hold the hold configure of rtc gpio3
func (r *RegisterPadholdType) SetGpiopin3hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadholdFieldGpiopin3holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadholdFieldGpiopin3holdMask)
	}
}

const (
	RegisterPadholdFieldGpiopin4holdShift = 4
	RegisterPadholdFieldGpiopin4holdMask  = 0x10
)

// GetGpiopin4hold the hold configure of rtc gpio4
func (r *RegisterPadholdType) GetGpiopin4hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldGpiopin4holdMask) != 0
}

// SetGpiopin4hold the hold configure of rtc gpio4
func (r *RegisterPadholdType) SetGpiopin4hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadholdFieldGpiopin4holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadholdFieldGpiopin4holdMask)
	}
}

const (
	RegisterPadholdFieldGpiopin5holdShift = 5
	RegisterPadholdFieldGpiopin5holdMask  = 0x20
)

// GetGpiopin5hold the hold configure of rtc gpio5
func (r *RegisterPadholdType) GetGpiopin5hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldGpiopin5holdMask) != 0
}

// SetGpiopin5hold the hold configure of rtc gpio5
func (r *RegisterPadholdType) SetGpiopin5hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadholdFieldGpiopin5holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadholdFieldGpiopin5holdMask)
	}
}

// RegisterDigpadholdType rtc configure register
type RegisterDigpadholdType uint32

func (r *RegisterDigpadholdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDigpadholdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDigpadholdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDigpadholdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDigpadholdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDigpadholdFieldDigpadholdShift = 0
	RegisterDigpadholdFieldDigpadholdMask  = 0xffffffff
)

// GetDigpadhold the configure of digital pad
func (r *RegisterDigpadholdType) GetDigpadhold() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDigpadholdFieldDigpadholdMask) >> RegisterDigpadholdFieldDigpadholdShift)
}

// SetDigpadhold the configure of digital pad
func (r *RegisterDigpadholdType) SetDigpadhold(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDigpadholdFieldDigpadholdMask)|(uint32(value)<<RegisterDigpadholdFieldDigpadholdShift))
}

// RegisterBrownoutType rtc configure register
type RegisterBrownoutType uint32

func (r *RegisterBrownoutType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBrownoutType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBrownoutType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBrownoutType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBrownoutType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBrownoutFieldBrownoutintwaitShift = 4
	RegisterBrownoutFieldBrownoutintwaitMask  = 0x3ff0
)

// GetBrownoutintwait brown out interrupt wait cycles
func (r *RegisterBrownoutType) GetBrownoutintwait() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldBrownoutintwaitMask) >> RegisterBrownoutFieldBrownoutintwaitShift)
}

// SetBrownoutintwait brown out interrupt wait cycles
func (r *RegisterBrownoutType) SetBrownoutintwait(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBrownoutFieldBrownoutintwaitMask)|(uint32(value)<<RegisterBrownoutFieldBrownoutintwaitShift))
}

const (
	RegisterBrownoutFieldBrownoutcloseflashenaShift = 14
	RegisterBrownoutFieldBrownoutcloseflashenaMask  = 0x4000
)

// GetBrownoutcloseflashena enable close flash when brown out happens
func (r *RegisterBrownoutType) GetBrownoutcloseflashena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldBrownoutcloseflashenaMask) != 0
}

// SetBrownoutcloseflashena enable close flash when brown out happens
func (r *RegisterBrownoutType) SetBrownoutcloseflashena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBrownoutFieldBrownoutcloseflashenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBrownoutFieldBrownoutcloseflashenaMask)
	}
}

const (
	RegisterBrownoutFieldBrownoutpdrfenaShift = 15
	RegisterBrownoutFieldBrownoutpdrfenaMask  = 0x8000
)

// GetBrownoutpdrfena enable power down RF when brown out happens
func (r *RegisterBrownoutType) GetBrownoutpdrfena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldBrownoutpdrfenaMask) != 0
}

// SetBrownoutpdrfena enable power down RF when brown out happens
func (r *RegisterBrownoutType) SetBrownoutpdrfena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBrownoutFieldBrownoutpdrfenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBrownoutFieldBrownoutpdrfenaMask)
	}
}

const (
	RegisterBrownoutFieldBrownoutrstwaitShift = 16
	RegisterBrownoutFieldBrownoutrstwaitMask  = 0x3ff0000
)

// GetBrownoutrstwait brown out reset wait cycles
func (r *RegisterBrownoutType) GetBrownoutrstwait() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldBrownoutrstwaitMask) >> RegisterBrownoutFieldBrownoutrstwaitShift)
}

// SetBrownoutrstwait brown out reset wait cycles
func (r *RegisterBrownoutType) SetBrownoutrstwait(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBrownoutFieldBrownoutrstwaitMask)|(uint32(value)<<RegisterBrownoutFieldBrownoutrstwaitShift))
}

const (
	RegisterBrownoutFieldBrownoutrstenaShift = 26
	RegisterBrownoutFieldBrownoutrstenaMask  = 0x4000000
)

// GetBrownoutrstena enable brown out reset
func (r *RegisterBrownoutType) GetBrownoutrstena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldBrownoutrstenaMask) != 0
}

// SetBrownoutrstena enable brown out reset
func (r *RegisterBrownoutType) SetBrownoutrstena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBrownoutFieldBrownoutrstenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBrownoutFieldBrownoutrstenaMask)
	}
}

const (
	RegisterBrownoutFieldBrownoutrstselShift = 27
	RegisterBrownoutFieldBrownoutrstselMask  = 0x8000000
)

// GetBrownoutrstsel 1: 4-pos reset
func (r *RegisterBrownoutType) GetBrownoutrstsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldBrownoutrstselMask) != 0
}

// SetBrownoutrstsel 1: 4-pos reset
func (r *RegisterBrownoutType) SetBrownoutrstsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBrownoutFieldBrownoutrstselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBrownoutFieldBrownoutrstselMask)
	}
}

const (
	RegisterBrownoutFieldBrownoutanarstenShift = 28
	RegisterBrownoutFieldBrownoutanarstenMask  = 0x10000000
)

// GetBrownoutanarsten brown_out origin reset enable
func (r *RegisterBrownoutType) GetBrownoutanarsten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldBrownoutanarstenMask) != 0
}

// SetBrownoutanarsten brown_out origin reset enable
func (r *RegisterBrownoutType) SetBrownoutanarsten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBrownoutFieldBrownoutanarstenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBrownoutFieldBrownoutanarstenMask)
	}
}

const (
	RegisterBrownoutFieldBrownoutcntclrShift = 29
	RegisterBrownoutFieldBrownoutcntclrMask  = 0x20000000
)

// SetBrownoutcntclr clear brown out counter
func (r *RegisterBrownoutType) SetBrownoutcntclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBrownoutFieldBrownoutcntclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBrownoutFieldBrownoutcntclrMask)
	}
}

const (
	RegisterBrownoutFieldBrownoutenaShift = 30
	RegisterBrownoutFieldBrownoutenaMask  = 0x40000000
)

// GetBrownoutena enable brown out
func (r *RegisterBrownoutType) GetBrownoutena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldBrownoutenaMask) != 0
}

// SetBrownoutena enable brown out
func (r *RegisterBrownoutType) SetBrownoutena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBrownoutFieldBrownoutenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBrownoutFieldBrownoutenaMask)
	}
}

const (
	RegisterBrownoutFieldDetShift = 31
	RegisterBrownoutFieldDetMask  = 0x80000000
)

// GetDet the flag of brown det from analog
func (r *RegisterBrownoutType) GetDet() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldDetMask) != 0
}

// RegisterTimelow1Type rtc configure register
type RegisterTimelow1Type uint32

func (r *RegisterTimelow1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimelow1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimelow1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimelow1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimelow1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimelow1FieldTimervalue1lowShift = 0
	RegisterTimelow1FieldTimervalue1lowMask  = 0xffffffff
)

// GetTimervalue1low RTC timer low 32 bits
func (r *RegisterTimelow1Type) GetTimervalue1low() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTimelow1FieldTimervalue1lowMask) >> RegisterTimelow1FieldTimervalue1lowShift)
}

// RegisterTimehigh1Type rtc configure register
type RegisterTimehigh1Type uint32

func (r *RegisterTimehigh1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimehigh1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimehigh1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimehigh1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimehigh1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimehigh1FieldTimervalue1highShift = 0
	RegisterTimehigh1FieldTimervalue1highMask  = 0xffff
)

// GetTimervalue1high RTC timer high 16 bits
func (r *RegisterTimehigh1Type) GetTimervalue1high() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimehigh1FieldTimervalue1highMask) >> RegisterTimehigh1FieldTimervalue1highShift)
}

// RegisterXtal32kclkfactorType rtc configure register
type RegisterXtal32kclkfactorType uint32

func (r *RegisterXtal32kclkfactorType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterXtal32kclkfactorType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterXtal32kclkfactorType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterXtal32kclkfactorType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterXtal32kclkfactorType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterXtal32kclkfactorFieldXtal32kclkfactorShift = 0
	RegisterXtal32kclkfactorFieldXtal32kclkfactorMask  = 0xffffffff
)

// GetXtal32kclkfactor xtal 32k watch dog backup clock factor
func (r *RegisterXtal32kclkfactorType) GetXtal32kclkfactor() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kclkfactorFieldXtal32kclkfactorMask) >> RegisterXtal32kclkfactorFieldXtal32kclkfactorShift)
}

// SetXtal32kclkfactor xtal 32k watch dog backup clock factor
func (r *RegisterXtal32kclkfactorType) SetXtal32kclkfactor(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kclkfactorFieldXtal32kclkfactorMask)|(uint32(value)<<RegisterXtal32kclkfactorFieldXtal32kclkfactorShift))
}

// RegisterXtal32kconfType rtc configure register
type RegisterXtal32kconfType uint32

func (r *RegisterXtal32kconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterXtal32kconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterXtal32kconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterXtal32kconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterXtal32kconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterXtal32kconfFieldXtal32kreturnwaitShift = 0
	RegisterXtal32kconfFieldXtal32kreturnwaitMask  = 0xf
)

// GetXtal32kreturnwait cycles to wait to return noral xtal 32k
func (r *RegisterXtal32kconfType) GetXtal32kreturnwait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kconfFieldXtal32kreturnwaitMask) >> RegisterXtal32kconfFieldXtal32kreturnwaitShift)
}

// SetXtal32kreturnwait cycles to wait to return noral xtal 32k
func (r *RegisterXtal32kconfType) SetXtal32kreturnwait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kconfFieldXtal32kreturnwaitMask)|(uint32(value)<<RegisterXtal32kconfFieldXtal32kreturnwaitShift))
}

const (
	RegisterXtal32kconfFieldXtal32krestartwaitShift = 4
	RegisterXtal32kconfFieldXtal32krestartwaitMask  = 0xffff0
)

// GetXtal32krestartwait cycles to wait to repower on xtal 32k
func (r *RegisterXtal32kconfType) GetXtal32krestartwait() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kconfFieldXtal32krestartwaitMask) >> RegisterXtal32kconfFieldXtal32krestartwaitShift)
}

// SetXtal32krestartwait cycles to wait to repower on xtal 32k
func (r *RegisterXtal32kconfType) SetXtal32krestartwait(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kconfFieldXtal32krestartwaitMask)|(uint32(value)<<RegisterXtal32kconfFieldXtal32krestartwaitShift))
}

const (
	RegisterXtal32kconfFieldXtal32kwdttimeoutShift = 20
	RegisterXtal32kconfFieldXtal32kwdttimeoutMask  = 0xff00000
)

// GetXtal32kwdttimeout If no clock detected for this amount of time
func (r *RegisterXtal32kconfType) GetXtal32kwdttimeout() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kconfFieldXtal32kwdttimeoutMask) >> RegisterXtal32kconfFieldXtal32kwdttimeoutShift)
}

// SetXtal32kwdttimeout If no clock detected for this amount of time
func (r *RegisterXtal32kconfType) SetXtal32kwdttimeout(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kconfFieldXtal32kwdttimeoutMask)|(uint32(value)<<RegisterXtal32kconfFieldXtal32kwdttimeoutShift))
}

const (
	RegisterXtal32kconfFieldXtal32kstablethresShift = 28
	RegisterXtal32kconfFieldXtal32kstablethresMask  = 0xf0000000
)

// GetXtal32kstablethres if restarted xtal32k period is smaller than this
func (r *RegisterXtal32kconfType) GetXtal32kstablethres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kconfFieldXtal32kstablethresMask) >> RegisterXtal32kconfFieldXtal32kstablethresShift)
}

// SetXtal32kstablethres if restarted xtal32k period is smaller than this
func (r *RegisterXtal32kconfType) SetXtal32kstablethres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kconfFieldXtal32kstablethresMask)|(uint32(value)<<RegisterXtal32kconfFieldXtal32kstablethresShift))
}

// RegisterUsbconfType rtc configure register
type RegisterUsbconfType uint32

func (r *RegisterUsbconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsbconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsbconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsbconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsbconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsbconfFieldIomuxresetdisableShift = 18
	RegisterUsbconfFieldIomuxresetdisableMask  = 0x40000
)

// GetIomuxresetdisable disable io_mux reset
func (r *RegisterUsbconfType) GetIomuxresetdisable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldIomuxresetdisableMask) != 0
}

// SetIomuxresetdisable disable io_mux reset
func (r *RegisterUsbconfType) SetIomuxresetdisable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbconfFieldIomuxresetdisableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbconfFieldIomuxresetdisableMask)
	}
}

// RegisterSlprejectcauseType RTC_CNTL_RTC_SLP_REJECT_CAUSE_REG
type RegisterSlprejectcauseType uint32

func (r *RegisterSlprejectcauseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSlprejectcauseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSlprejectcauseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSlprejectcauseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSlprejectcauseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSlprejectcauseFieldRejectcauseShift = 0
	RegisterSlprejectcauseFieldRejectcauseMask  = 0x3ffff
)

// GetRejectcause sleep reject cause
func (r *RegisterSlprejectcauseType) GetRejectcause() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSlprejectcauseFieldRejectcauseMask) >> RegisterSlprejectcauseFieldRejectcauseShift)
}

// RegisterOption1Type rtc configure register
type RegisterOption1Type uint32

func (r *RegisterOption1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOption1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOption1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOption1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOption1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOption1FieldForcedownloadbootShift = 0
	RegisterOption1FieldForcedownloadbootMask  = 0x1
)

// GetForcedownloadboot force chip entry download mode
func (r *RegisterOption1Type) GetForcedownloadboot() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOption1FieldForcedownloadbootMask) != 0
}

// SetForcedownloadboot force chip entry download mode
func (r *RegisterOption1Type) SetForcedownloadboot(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOption1FieldForcedownloadbootMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOption1FieldForcedownloadbootMask)
	}
}

// RegisterSlpwakeupcauseType RTC_CNTL_RTC_SLP_WAKEUP_CAUSE_REG
type RegisterSlpwakeupcauseType uint32

func (r *RegisterSlpwakeupcauseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSlpwakeupcauseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSlpwakeupcauseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSlpwakeupcauseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSlpwakeupcauseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSlpwakeupcauseFieldWakeupcauseShift = 0
	RegisterSlpwakeupcauseFieldWakeupcauseMask  = 0x1ffff
)

// GetWakeupcause sleep wakeup cause
func (r *RegisterSlpwakeupcauseType) GetWakeupcause() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSlpwakeupcauseFieldWakeupcauseMask) >> RegisterSlpwakeupcauseFieldWakeupcauseShift)
}

// RegisterUlpcptimer1Type rtc configure register
type RegisterUlpcptimer1Type uint32

func (r *RegisterUlpcptimer1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUlpcptimer1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUlpcptimer1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUlpcptimer1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUlpcptimer1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUlpcptimer1FieldUlpcptimerslpcycleShift = 8
	RegisterUlpcptimer1FieldUlpcptimerslpcycleMask  = 0xffffff00
)

// GetUlpcptimerslpcycle sleep cycles for ULP-coprocessor timer
func (r *RegisterUlpcptimer1Type) GetUlpcptimerslpcycle() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterUlpcptimer1FieldUlpcptimerslpcycleMask) >> RegisterUlpcptimer1FieldUlpcptimerslpcycleShift)
}

// SetUlpcptimerslpcycle sleep cycles for ULP-coprocessor timer
func (r *RegisterUlpcptimer1Type) SetUlpcptimerslpcycle(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUlpcptimer1FieldUlpcptimerslpcycleMask)|(uint32(value)<<RegisterUlpcptimer1FieldUlpcptimerslpcycleShift))
}

// RegisterIntenartcw1tsType rtc configure register
type RegisterIntenartcw1tsType uint32

func (r *RegisterIntenartcw1tsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenartcw1tsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntenartcw1tsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntenartcw1tsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntenartcw1tsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntenartcw1tsFieldSlpwakeupintenaw1tsShift = 0
	RegisterIntenartcw1tsFieldSlpwakeupintenaw1tsMask  = 0x1
)

// SetSlpwakeupintenaw1ts enable sleep wakeup interrupt
func (r *RegisterIntenartcw1tsType) SetSlpwakeupintenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tsFieldSlpwakeupintenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tsFieldSlpwakeupintenaw1tsMask)
	}
}

const (
	RegisterIntenartcw1tsFieldSlprejectintenaw1tsShift = 1
	RegisterIntenartcw1tsFieldSlprejectintenaw1tsMask  = 0x2
)

// SetSlprejectintenaw1ts enable sleep reject interrupt
func (r *RegisterIntenartcw1tsType) SetSlprejectintenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tsFieldSlprejectintenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tsFieldSlprejectintenaw1tsMask)
	}
}

const (
	RegisterIntenartcw1tsFieldWdtintenaw1tsShift = 3
	RegisterIntenartcw1tsFieldWdtintenaw1tsMask  = 0x8
)

// SetWdtintenaw1ts enable RTC WDT interrupt
func (r *RegisterIntenartcw1tsType) SetWdtintenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tsFieldWdtintenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tsFieldWdtintenaw1tsMask)
	}
}

const (
	RegisterIntenartcw1tsFieldBrownoutintenaw1tsShift = 9
	RegisterIntenartcw1tsFieldBrownoutintenaw1tsMask  = 0x200
)

// SetBrownoutintenaw1ts enable brown out interrupt
func (r *RegisterIntenartcw1tsType) SetBrownoutintenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tsFieldBrownoutintenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tsFieldBrownoutintenaw1tsMask)
	}
}

const (
	RegisterIntenartcw1tsFieldMaintimerintenaw1tsShift = 10
	RegisterIntenartcw1tsFieldMaintimerintenaw1tsMask  = 0x400
)

// SetMaintimerintenaw1ts enable RTC main timer interrupt
func (r *RegisterIntenartcw1tsType) SetMaintimerintenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tsFieldMaintimerintenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tsFieldMaintimerintenaw1tsMask)
	}
}

const (
	RegisterIntenartcw1tsFieldSwdintenaw1tsShift = 15
	RegisterIntenartcw1tsFieldSwdintenaw1tsMask  = 0x8000
)

// SetSwdintenaw1ts enable super watch dog interrupt
func (r *RegisterIntenartcw1tsType) SetSwdintenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tsFieldSwdintenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tsFieldSwdintenaw1tsMask)
	}
}

const (
	RegisterIntenartcw1tsFieldXtal32kdeadintenaw1tsShift = 16
	RegisterIntenartcw1tsFieldXtal32kdeadintenaw1tsMask  = 0x10000
)

// SetXtal32kdeadintenaw1ts enable xtal32k_dead interrupt
func (r *RegisterIntenartcw1tsType) SetXtal32kdeadintenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tsFieldXtal32kdeadintenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tsFieldXtal32kdeadintenaw1tsMask)
	}
}

const (
	RegisterIntenartcw1tsFieldGlitchdetintenaw1tsShift = 19
	RegisterIntenartcw1tsFieldGlitchdetintenaw1tsMask  = 0x80000
)

// SetGlitchdetintenaw1ts enbale gitch det interrupt
func (r *RegisterIntenartcw1tsType) SetGlitchdetintenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tsFieldGlitchdetintenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tsFieldGlitchdetintenaw1tsMask)
	}
}

const (
	RegisterIntenartcw1tsFieldBbpllcalintenaw1tsShift = 20
	RegisterIntenartcw1tsFieldBbpllcalintenaw1tsMask  = 0x100000
)

// SetBbpllcalintenaw1ts enbale bbpll cal interrupt
func (r *RegisterIntenartcw1tsType) SetBbpllcalintenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tsFieldBbpllcalintenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tsFieldBbpllcalintenaw1tsMask)
	}
}

// RegisterIntenartcw1tcType rtc configure register
type RegisterIntenartcw1tcType uint32

func (r *RegisterIntenartcw1tcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenartcw1tcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntenartcw1tcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntenartcw1tcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntenartcw1tcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntenartcw1tcFieldSlpwakeupintenaw1tcShift = 0
	RegisterIntenartcw1tcFieldSlpwakeupintenaw1tcMask  = 0x1
)

// SetSlpwakeupintenaw1tc clear sleep wakeup interrupt enable
func (r *RegisterIntenartcw1tcType) SetSlpwakeupintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tcFieldSlpwakeupintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tcFieldSlpwakeupintenaw1tcMask)
	}
}

const (
	RegisterIntenartcw1tcFieldSlprejectintenaw1tcShift = 1
	RegisterIntenartcw1tcFieldSlprejectintenaw1tcMask  = 0x2
)

// SetSlprejectintenaw1tc clear sleep reject interrupt enable
func (r *RegisterIntenartcw1tcType) SetSlprejectintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tcFieldSlprejectintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tcFieldSlprejectintenaw1tcMask)
	}
}

const (
	RegisterIntenartcw1tcFieldWdtintenaw1tcShift = 3
	RegisterIntenartcw1tcFieldWdtintenaw1tcMask  = 0x8
)

// SetWdtintenaw1tc clear RTC WDT interrupt enable
func (r *RegisterIntenartcw1tcType) SetWdtintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tcFieldWdtintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tcFieldWdtintenaw1tcMask)
	}
}

const (
	RegisterIntenartcw1tcFieldBrownoutintenaw1tcShift = 9
	RegisterIntenartcw1tcFieldBrownoutintenaw1tcMask  = 0x200
)

// SetBrownoutintenaw1tc clear brown out interrupt enable
func (r *RegisterIntenartcw1tcType) SetBrownoutintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tcFieldBrownoutintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tcFieldBrownoutintenaw1tcMask)
	}
}

const (
	RegisterIntenartcw1tcFieldMaintimerintenaw1tcShift = 10
	RegisterIntenartcw1tcFieldMaintimerintenaw1tcMask  = 0x400
)

// SetMaintimerintenaw1tc Clear RTC main timer interrupt enable
func (r *RegisterIntenartcw1tcType) SetMaintimerintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tcFieldMaintimerintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tcFieldMaintimerintenaw1tcMask)
	}
}

const (
	RegisterIntenartcw1tcFieldSwdintenaw1tcShift = 15
	RegisterIntenartcw1tcFieldSwdintenaw1tcMask  = 0x8000
)

// SetSwdintenaw1tc clear super watch dog interrupt enable
func (r *RegisterIntenartcw1tcType) SetSwdintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tcFieldSwdintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tcFieldSwdintenaw1tcMask)
	}
}

const (
	RegisterIntenartcw1tcFieldXtal32kdeadintenaw1tcShift = 16
	RegisterIntenartcw1tcFieldXtal32kdeadintenaw1tcMask  = 0x10000
)

// SetXtal32kdeadintenaw1tc clear xtal32k_dead interrupt enable
func (r *RegisterIntenartcw1tcType) SetXtal32kdeadintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tcFieldXtal32kdeadintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tcFieldXtal32kdeadintenaw1tcMask)
	}
}

const (
	RegisterIntenartcw1tcFieldGlitchdetintenaw1tcShift = 19
	RegisterIntenartcw1tcFieldGlitchdetintenaw1tcMask  = 0x80000
)

// SetGlitchdetintenaw1tc clear gitch det interrupt enable
func (r *RegisterIntenartcw1tcType) SetGlitchdetintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tcFieldGlitchdetintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tcFieldGlitchdetintenaw1tcMask)
	}
}

const (
	RegisterIntenartcw1tcFieldBbpllcalintenaw1tcShift = 20
	RegisterIntenartcw1tcFieldBbpllcalintenaw1tcMask  = 0x100000
)

// SetBbpllcalintenaw1tc clear bbpll cal interrupt enable
func (r *RegisterIntenartcw1tcType) SetBbpllcalintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tcFieldBbpllcalintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tcFieldBbpllcalintenaw1tcMask)
	}
}

// RegisterRetentionctrlType rtc configure register
type RegisterRetentionctrlType uint32

func (r *RegisterRetentionctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRetentionctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRetentionctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRetentionctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRetentionctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRetentionctrlFieldRetentionclkselShift = 18
	RegisterRetentionctrlFieldRetentionclkselMask  = 0x40000
)

// GetRetentionclksel Retention clk sel
func (r *RegisterRetentionctrlType) GetRetentionclksel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRetentionctrlFieldRetentionclkselMask) != 0
}

// SetRetentionclksel Retention clk sel
func (r *RegisterRetentionctrlType) SetRetentionclksel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRetentionctrlFieldRetentionclkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRetentionctrlFieldRetentionclkselMask)
	}
}

const (
	RegisterRetentionctrlFieldRetentiondonewaitShift = 19
	RegisterRetentionctrlFieldRetentiondonewaitMask  = 0x380000
)

// GetRetentiondonewait Retention done wait time
func (r *RegisterRetentionctrlType) GetRetentiondonewait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRetentionctrlFieldRetentiondonewaitMask) >> RegisterRetentionctrlFieldRetentiondonewaitShift)
}

// SetRetentiondonewait Retention done wait time
func (r *RegisterRetentionctrlType) SetRetentiondonewait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRetentionctrlFieldRetentiondonewaitMask)|(uint32(value)<<RegisterRetentionctrlFieldRetentiondonewaitShift))
}

const (
	RegisterRetentionctrlFieldRetentionclkoffwaitShift = 22
	RegisterRetentionctrlFieldRetentionclkoffwaitMask  = 0x3c00000
)

// GetRetentionclkoffwait Retention clkoff wait time
func (r *RegisterRetentionctrlType) GetRetentionclkoffwait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRetentionctrlFieldRetentionclkoffwaitMask) >> RegisterRetentionctrlFieldRetentionclkoffwaitShift)
}

// SetRetentionclkoffwait Retention clkoff wait time
func (r *RegisterRetentionctrlType) SetRetentionclkoffwait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRetentionctrlFieldRetentionclkoffwaitMask)|(uint32(value)<<RegisterRetentionctrlFieldRetentionclkoffwaitShift))
}

const (
	RegisterRetentionctrlFieldRetentionenShift = 26
	RegisterRetentionctrlFieldRetentionenMask  = 0x4000000
)

// GetRetentionen enable cpu retention when light sleep
func (r *RegisterRetentionctrlType) GetRetentionen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRetentionctrlFieldRetentionenMask) != 0
}

// SetRetentionen enable cpu retention when light sleep
func (r *RegisterRetentionctrlType) SetRetentionen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRetentionctrlFieldRetentionenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRetentionctrlFieldRetentionenMask)
	}
}

const (
	RegisterRetentionctrlFieldRetentionwaitShift = 27
	RegisterRetentionctrlFieldRetentionwaitMask  = 0xf8000000
)

// GetRetentionwait wait cycles for rention operation
func (r *RegisterRetentionctrlType) GetRetentionwait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRetentionctrlFieldRetentionwaitMask) >> RegisterRetentionctrlFieldRetentionwaitShift)
}

// SetRetentionwait wait cycles for rention operation
func (r *RegisterRetentionctrlType) SetRetentionwait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRetentionctrlFieldRetentionwaitMask)|(uint32(value)<<RegisterRetentionctrlFieldRetentionwaitShift))
}

// RegisterFibselType rtc configure register
type RegisterFibselType uint32

func (r *RegisterFibselType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFibselType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFibselType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFibselType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFibselType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFibselFieldFibselShift = 0
	RegisterFibselFieldFibselMask  = 0x7
)

// GetFibsel select use analog fib signal
func (r *RegisterFibselType) GetFibsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFibselFieldFibselMask) >> RegisterFibselFieldFibselShift)
}

// SetFibsel select use analog fib signal
func (r *RegisterFibselType) SetFibsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFibselFieldFibselMask)|(uint32(value)<<RegisterFibselFieldFibselShift))
}

// RegisterGpiowakeupType rtc configure register
type RegisterGpiowakeupType uint32

func (r *RegisterGpiowakeupType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpiowakeupType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpiowakeupType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpiowakeupType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpiowakeupType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpiowakeupFieldGpiowakeupstatusShift = 0
	RegisterGpiowakeupFieldGpiowakeupstatusMask  = 0x3f
)

// GetGpiowakeupstatus rtc gpio wakeup flag
func (r *RegisterGpiowakeupType) GetGpiowakeupstatus() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpiowakeupFieldGpiowakeupstatusMask) >> RegisterGpiowakeupFieldGpiowakeupstatusShift)
}

const (
	RegisterGpiowakeupFieldGpiowakeupstatusclrShift = 6
	RegisterGpiowakeupFieldGpiowakeupstatusclrMask  = 0x40
)

// GetGpiowakeupstatusclr clear rtc gpio wakeup flag
func (r *RegisterGpiowakeupType) GetGpiowakeupstatusclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpiowakeupFieldGpiowakeupstatusclrMask) != 0
}

// SetGpiowakeupstatusclr clear rtc gpio wakeup flag
func (r *RegisterGpiowakeupType) SetGpiowakeupstatusclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiowakeupFieldGpiowakeupstatusclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiowakeupFieldGpiowakeupstatusclrMask)
	}
}

const (
	RegisterGpiowakeupFieldGpiopinclkgateShift = 7
	RegisterGpiowakeupFieldGpiopinclkgateMask  = 0x80
)

// GetGpiopinclkgate enable rtc io clk gate
func (r *RegisterGpiowakeupType) GetGpiopinclkgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpiowakeupFieldGpiopinclkgateMask) != 0
}

// SetGpiopinclkgate enable rtc io clk gate
func (r *RegisterGpiowakeupType) SetGpiopinclkgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiowakeupFieldGpiopinclkgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiowakeupFieldGpiopinclkgateMask)
	}
}

const (
	RegisterGpiowakeupFieldGpiopin5inttypeShift = 8
	RegisterGpiowakeupFieldGpiopin5inttypeMask  = 0x700
)

// GetGpiopin5inttype configure gpio wakeup type
func (r *RegisterGpiowakeupType) GetGpiopin5inttype() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpiowakeupFieldGpiopin5inttypeMask) >> RegisterGpiowakeupFieldGpiopin5inttypeShift)
}

// SetGpiopin5inttype configure gpio wakeup type
func (r *RegisterGpiowakeupType) SetGpiopin5inttype(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiowakeupFieldGpiopin5inttypeMask)|(uint32(value)<<RegisterGpiowakeupFieldGpiopin5inttypeShift))
}

const (
	RegisterGpiowakeupFieldGpiopin4inttypeShift = 11
	RegisterGpiowakeupFieldGpiopin4inttypeMask  = 0x3800
)

// GetGpiopin4inttype configure gpio wakeup type
func (r *RegisterGpiowakeupType) GetGpiopin4inttype() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpiowakeupFieldGpiopin4inttypeMask) >> RegisterGpiowakeupFieldGpiopin4inttypeShift)
}

// SetGpiopin4inttype configure gpio wakeup type
func (r *RegisterGpiowakeupType) SetGpiopin4inttype(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiowakeupFieldGpiopin4inttypeMask)|(uint32(value)<<RegisterGpiowakeupFieldGpiopin4inttypeShift))
}

const (
	RegisterGpiowakeupFieldGpiopin3inttypeShift = 14
	RegisterGpiowakeupFieldGpiopin3inttypeMask  = 0x1c000
)

// GetGpiopin3inttype configure gpio wakeup type
func (r *RegisterGpiowakeupType) GetGpiopin3inttype() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpiowakeupFieldGpiopin3inttypeMask) >> RegisterGpiowakeupFieldGpiopin3inttypeShift)
}

// SetGpiopin3inttype configure gpio wakeup type
func (r *RegisterGpiowakeupType) SetGpiopin3inttype(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiowakeupFieldGpiopin3inttypeMask)|(uint32(value)<<RegisterGpiowakeupFieldGpiopin3inttypeShift))
}

const (
	RegisterGpiowakeupFieldGpiopin2inttypeShift = 17
	RegisterGpiowakeupFieldGpiopin2inttypeMask  = 0xe0000
)

// GetGpiopin2inttype configure gpio wakeup type
func (r *RegisterGpiowakeupType) GetGpiopin2inttype() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpiowakeupFieldGpiopin2inttypeMask) >> RegisterGpiowakeupFieldGpiopin2inttypeShift)
}

// SetGpiopin2inttype configure gpio wakeup type
func (r *RegisterGpiowakeupType) SetGpiopin2inttype(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiowakeupFieldGpiopin2inttypeMask)|(uint32(value)<<RegisterGpiowakeupFieldGpiopin2inttypeShift))
}

const (
	RegisterGpiowakeupFieldGpiopin1inttypeShift = 20
	RegisterGpiowakeupFieldGpiopin1inttypeMask  = 0x700000
)

// GetGpiopin1inttype configure gpio wakeup type
func (r *RegisterGpiowakeupType) GetGpiopin1inttype() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpiowakeupFieldGpiopin1inttypeMask) >> RegisterGpiowakeupFieldGpiopin1inttypeShift)
}

// SetGpiopin1inttype configure gpio wakeup type
func (r *RegisterGpiowakeupType) SetGpiopin1inttype(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiowakeupFieldGpiopin1inttypeMask)|(uint32(value)<<RegisterGpiowakeupFieldGpiopin1inttypeShift))
}

const (
	RegisterGpiowakeupFieldGpiopin0inttypeShift = 23
	RegisterGpiowakeupFieldGpiopin0inttypeMask  = 0x3800000
)

// GetGpiopin0inttype configure gpio wakeup type
func (r *RegisterGpiowakeupType) GetGpiopin0inttype() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpiowakeupFieldGpiopin0inttypeMask) >> RegisterGpiowakeupFieldGpiopin0inttypeShift)
}

// SetGpiopin0inttype configure gpio wakeup type
func (r *RegisterGpiowakeupType) SetGpiopin0inttype(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiowakeupFieldGpiopin0inttypeMask)|(uint32(value)<<RegisterGpiowakeupFieldGpiopin0inttypeShift))
}

const (
	RegisterGpiowakeupFieldGpiopin5wakeupenableShift = 26
	RegisterGpiowakeupFieldGpiopin5wakeupenableMask  = 0x4000000
)

// GetGpiopin5wakeupenable enable wakeup from rtc gpio5
func (r *RegisterGpiowakeupType) GetGpiopin5wakeupenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpiowakeupFieldGpiopin5wakeupenableMask) != 0
}

// SetGpiopin5wakeupenable enable wakeup from rtc gpio5
func (r *RegisterGpiowakeupType) SetGpiopin5wakeupenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiowakeupFieldGpiopin5wakeupenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiowakeupFieldGpiopin5wakeupenableMask)
	}
}

const (
	RegisterGpiowakeupFieldGpiopin4wakeupenableShift = 27
	RegisterGpiowakeupFieldGpiopin4wakeupenableMask  = 0x8000000
)

// GetGpiopin4wakeupenable enable wakeup from rtc gpio4
func (r *RegisterGpiowakeupType) GetGpiopin4wakeupenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpiowakeupFieldGpiopin4wakeupenableMask) != 0
}

// SetGpiopin4wakeupenable enable wakeup from rtc gpio4
func (r *RegisterGpiowakeupType) SetGpiopin4wakeupenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiowakeupFieldGpiopin4wakeupenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiowakeupFieldGpiopin4wakeupenableMask)
	}
}

const (
	RegisterGpiowakeupFieldGpiopin3wakeupenableShift = 28
	RegisterGpiowakeupFieldGpiopin3wakeupenableMask  = 0x10000000
)

// GetGpiopin3wakeupenable enable wakeup from rtc gpio3
func (r *RegisterGpiowakeupType) GetGpiopin3wakeupenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpiowakeupFieldGpiopin3wakeupenableMask) != 0
}

// SetGpiopin3wakeupenable enable wakeup from rtc gpio3
func (r *RegisterGpiowakeupType) SetGpiopin3wakeupenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiowakeupFieldGpiopin3wakeupenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiowakeupFieldGpiopin3wakeupenableMask)
	}
}

const (
	RegisterGpiowakeupFieldGpiopin2wakeupenableShift = 29
	RegisterGpiowakeupFieldGpiopin2wakeupenableMask  = 0x20000000
)

// GetGpiopin2wakeupenable enable wakeup from rtc gpio2
func (r *RegisterGpiowakeupType) GetGpiopin2wakeupenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpiowakeupFieldGpiopin2wakeupenableMask) != 0
}

// SetGpiopin2wakeupenable enable wakeup from rtc gpio2
func (r *RegisterGpiowakeupType) SetGpiopin2wakeupenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiowakeupFieldGpiopin2wakeupenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiowakeupFieldGpiopin2wakeupenableMask)
	}
}

const (
	RegisterGpiowakeupFieldGpiopin1wakeupenableShift = 30
	RegisterGpiowakeupFieldGpiopin1wakeupenableMask  = 0x40000000
)

// GetGpiopin1wakeupenable enable wakeup from rtc gpio1
func (r *RegisterGpiowakeupType) GetGpiopin1wakeupenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpiowakeupFieldGpiopin1wakeupenableMask) != 0
}

// SetGpiopin1wakeupenable enable wakeup from rtc gpio1
func (r *RegisterGpiowakeupType) SetGpiopin1wakeupenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiowakeupFieldGpiopin1wakeupenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiowakeupFieldGpiopin1wakeupenableMask)
	}
}

const (
	RegisterGpiowakeupFieldGpiopin0wakeupenableShift = 31
	RegisterGpiowakeupFieldGpiopin0wakeupenableMask  = 0x80000000
)

// GetGpiopin0wakeupenable enable wakeup from rtc gpio0
func (r *RegisterGpiowakeupType) GetGpiopin0wakeupenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpiowakeupFieldGpiopin0wakeupenableMask) != 0
}

// SetGpiopin0wakeupenable enable wakeup from rtc gpio0
func (r *RegisterGpiowakeupType) SetGpiopin0wakeupenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiowakeupFieldGpiopin0wakeupenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiowakeupFieldGpiopin0wakeupenableMask)
	}
}

// RegisterDbgselType rtc configure register
type RegisterDbgselType uint32

func (r *RegisterDbgselType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbgselType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbgselType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbgselType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbgselType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbgselFieldDebug12mnogatingShift = 1
	RegisterDbgselFieldDebug12mnogatingMask  = 0x2
)

// GetDebug12mnogating use for debug
func (r *RegisterDbgselType) GetDebug12mnogating() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbgselFieldDebug12mnogatingMask) != 0
}

// SetDebug12mnogating use for debug
func (r *RegisterDbgselType) SetDebug12mnogating(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDbgselFieldDebug12mnogatingMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDbgselFieldDebug12mnogatingMask)
	}
}

const (
	RegisterDbgselFieldDebugbitselShift = 2
	RegisterDbgselFieldDebugbitselMask  = 0x7c
)

// GetDebugbitsel use for debug
func (r *RegisterDbgselType) GetDebugbitsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbgselFieldDebugbitselMask) >> RegisterDbgselFieldDebugbitselShift)
}

// SetDebugbitsel use for debug
func (r *RegisterDbgselType) SetDebugbitsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbgselFieldDebugbitselMask)|(uint32(value)<<RegisterDbgselFieldDebugbitselShift))
}

const (
	RegisterDbgselFieldDebugsel0Shift = 7
	RegisterDbgselFieldDebugsel0Mask  = 0xf80
)

// GetDebugsel0 use for debug
func (r *RegisterDbgselType) GetDebugsel0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbgselFieldDebugsel0Mask) >> RegisterDbgselFieldDebugsel0Shift)
}

// SetDebugsel0 use for debug
func (r *RegisterDbgselType) SetDebugsel0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbgselFieldDebugsel0Mask)|(uint32(value)<<RegisterDbgselFieldDebugsel0Shift))
}

const (
	RegisterDbgselFieldDebugsel1Shift = 12
	RegisterDbgselFieldDebugsel1Mask  = 0x1f000
)

// GetDebugsel1 use for debug
func (r *RegisterDbgselType) GetDebugsel1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbgselFieldDebugsel1Mask) >> RegisterDbgselFieldDebugsel1Shift)
}

// SetDebugsel1 use for debug
func (r *RegisterDbgselType) SetDebugsel1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbgselFieldDebugsel1Mask)|(uint32(value)<<RegisterDbgselFieldDebugsel1Shift))
}

const (
	RegisterDbgselFieldDebugsel2Shift = 17
	RegisterDbgselFieldDebugsel2Mask  = 0x3e0000
)

// GetDebugsel2 use for debug
func (r *RegisterDbgselType) GetDebugsel2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbgselFieldDebugsel2Mask) >> RegisterDbgselFieldDebugsel2Shift)
}

// SetDebugsel2 use for debug
func (r *RegisterDbgselType) SetDebugsel2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbgselFieldDebugsel2Mask)|(uint32(value)<<RegisterDbgselFieldDebugsel2Shift))
}

const (
	RegisterDbgselFieldDebugsel3Shift = 22
	RegisterDbgselFieldDebugsel3Mask  = 0x7c00000
)

// GetDebugsel3 use for debug
func (r *RegisterDbgselType) GetDebugsel3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbgselFieldDebugsel3Mask) >> RegisterDbgselFieldDebugsel3Shift)
}

// SetDebugsel3 use for debug
func (r *RegisterDbgselType) SetDebugsel3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbgselFieldDebugsel3Mask)|(uint32(value)<<RegisterDbgselFieldDebugsel3Shift))
}

const (
	RegisterDbgselFieldDebugsel4Shift = 27
	RegisterDbgselFieldDebugsel4Mask  = 0xf8000000
)

// GetDebugsel4 use for debug
func (r *RegisterDbgselType) GetDebugsel4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbgselFieldDebugsel4Mask) >> RegisterDbgselFieldDebugsel4Shift)
}

// SetDebugsel4 use for debug
func (r *RegisterDbgselType) SetDebugsel4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbgselFieldDebugsel4Mask)|(uint32(value)<<RegisterDbgselFieldDebugsel4Shift))
}

// RegisterDbgmapType rtc configure register
type RegisterDbgmapType uint32

func (r *RegisterDbgmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbgmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbgmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbgmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbgmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbgmapFieldGpiopin5muxselShift = 2
	RegisterDbgmapFieldGpiopin5muxselMask  = 0x4
)

// GetGpiopin5muxsel use for debug
func (r *RegisterDbgmapType) GetGpiopin5muxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbgmapFieldGpiopin5muxselMask) != 0
}

// SetGpiopin5muxsel use for debug
func (r *RegisterDbgmapType) SetGpiopin5muxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDbgmapFieldGpiopin5muxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDbgmapFieldGpiopin5muxselMask)
	}
}

const (
	RegisterDbgmapFieldGpiopin4muxselShift = 3
	RegisterDbgmapFieldGpiopin4muxselMask  = 0x8
)

// GetGpiopin4muxsel use for debug
func (r *RegisterDbgmapType) GetGpiopin4muxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbgmapFieldGpiopin4muxselMask) != 0
}

// SetGpiopin4muxsel use for debug
func (r *RegisterDbgmapType) SetGpiopin4muxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDbgmapFieldGpiopin4muxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDbgmapFieldGpiopin4muxselMask)
	}
}

const (
	RegisterDbgmapFieldGpiopin3muxselShift = 4
	RegisterDbgmapFieldGpiopin3muxselMask  = 0x10
)

// GetGpiopin3muxsel use for debug
func (r *RegisterDbgmapType) GetGpiopin3muxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbgmapFieldGpiopin3muxselMask) != 0
}

// SetGpiopin3muxsel use for debug
func (r *RegisterDbgmapType) SetGpiopin3muxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDbgmapFieldGpiopin3muxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDbgmapFieldGpiopin3muxselMask)
	}
}

const (
	RegisterDbgmapFieldGpiopin2muxselShift = 5
	RegisterDbgmapFieldGpiopin2muxselMask  = 0x20
)

// GetGpiopin2muxsel use for debug
func (r *RegisterDbgmapType) GetGpiopin2muxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbgmapFieldGpiopin2muxselMask) != 0
}

// SetGpiopin2muxsel use for debug
func (r *RegisterDbgmapType) SetGpiopin2muxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDbgmapFieldGpiopin2muxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDbgmapFieldGpiopin2muxselMask)
	}
}

const (
	RegisterDbgmapFieldGpiopin1muxselShift = 6
	RegisterDbgmapFieldGpiopin1muxselMask  = 0x40
)

// GetGpiopin1muxsel use for debug
func (r *RegisterDbgmapType) GetGpiopin1muxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbgmapFieldGpiopin1muxselMask) != 0
}

// SetGpiopin1muxsel use for debug
func (r *RegisterDbgmapType) SetGpiopin1muxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDbgmapFieldGpiopin1muxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDbgmapFieldGpiopin1muxselMask)
	}
}

const (
	RegisterDbgmapFieldGpiopin0muxselShift = 7
	RegisterDbgmapFieldGpiopin0muxselMask  = 0x80
)

// GetGpiopin0muxsel use for debug
func (r *RegisterDbgmapType) GetGpiopin0muxsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbgmapFieldGpiopin0muxselMask) != 0
}

// SetGpiopin0muxsel use for debug
func (r *RegisterDbgmapType) SetGpiopin0muxsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDbgmapFieldGpiopin0muxselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDbgmapFieldGpiopin0muxselMask)
	}
}

const (
	RegisterDbgmapFieldGpiopin5funselShift = 8
	RegisterDbgmapFieldGpiopin5funselMask  = 0xf00
)

// GetGpiopin5funsel use for debug
func (r *RegisterDbgmapType) GetGpiopin5funsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbgmapFieldGpiopin5funselMask) >> RegisterDbgmapFieldGpiopin5funselShift)
}

// SetGpiopin5funsel use for debug
func (r *RegisterDbgmapType) SetGpiopin5funsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbgmapFieldGpiopin5funselMask)|(uint32(value)<<RegisterDbgmapFieldGpiopin5funselShift))
}

const (
	RegisterDbgmapFieldGpiopin4funselShift = 12
	RegisterDbgmapFieldGpiopin4funselMask  = 0xf000
)

// GetGpiopin4funsel use for debug
func (r *RegisterDbgmapType) GetGpiopin4funsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbgmapFieldGpiopin4funselMask) >> RegisterDbgmapFieldGpiopin4funselShift)
}

// SetGpiopin4funsel use for debug
func (r *RegisterDbgmapType) SetGpiopin4funsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbgmapFieldGpiopin4funselMask)|(uint32(value)<<RegisterDbgmapFieldGpiopin4funselShift))
}

const (
	RegisterDbgmapFieldGpiopin3funselShift = 16
	RegisterDbgmapFieldGpiopin3funselMask  = 0xf0000
)

// GetGpiopin3funsel use for debug
func (r *RegisterDbgmapType) GetGpiopin3funsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbgmapFieldGpiopin3funselMask) >> RegisterDbgmapFieldGpiopin3funselShift)
}

// SetGpiopin3funsel use for debug
func (r *RegisterDbgmapType) SetGpiopin3funsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbgmapFieldGpiopin3funselMask)|(uint32(value)<<RegisterDbgmapFieldGpiopin3funselShift))
}

const (
	RegisterDbgmapFieldGpiopin2funselShift = 20
	RegisterDbgmapFieldGpiopin2funselMask  = 0xf00000
)

// GetGpiopin2funsel use for debug
func (r *RegisterDbgmapType) GetGpiopin2funsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbgmapFieldGpiopin2funselMask) >> RegisterDbgmapFieldGpiopin2funselShift)
}

// SetGpiopin2funsel use for debug
func (r *RegisterDbgmapType) SetGpiopin2funsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbgmapFieldGpiopin2funselMask)|(uint32(value)<<RegisterDbgmapFieldGpiopin2funselShift))
}

const (
	RegisterDbgmapFieldGpiopin1funselShift = 24
	RegisterDbgmapFieldGpiopin1funselMask  = 0xf000000
)

// GetGpiopin1funsel use for debug
func (r *RegisterDbgmapType) GetGpiopin1funsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbgmapFieldGpiopin1funselMask) >> RegisterDbgmapFieldGpiopin1funselShift)
}

// SetGpiopin1funsel use for debug
func (r *RegisterDbgmapType) SetGpiopin1funsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbgmapFieldGpiopin1funselMask)|(uint32(value)<<RegisterDbgmapFieldGpiopin1funselShift))
}

const (
	RegisterDbgmapFieldGpiopin0funselShift = 28
	RegisterDbgmapFieldGpiopin0funselMask  = 0xf0000000
)

// GetGpiopin0funsel use for debug
func (r *RegisterDbgmapType) GetGpiopin0funsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbgmapFieldGpiopin0funselMask) >> RegisterDbgmapFieldGpiopin0funselShift)
}

// SetGpiopin0funsel use for debug
func (r *RegisterDbgmapType) SetGpiopin0funsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbgmapFieldGpiopin0funselMask)|(uint32(value)<<RegisterDbgmapFieldGpiopin0funselShift))
}

// RegisterSensorctrlType rtc configure register
type RegisterSensorctrlType uint32

func (r *RegisterSensorctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSensorctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSensorctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSensorctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSensorctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSensorctrlFieldSar2pwdetcctShift = 27
	RegisterSensorctrlFieldSar2pwdetcctMask  = 0x38000000
)

// GetSar2pwdetcct reg_sar2_pwdet_cct
func (r *RegisterSensorctrlType) GetSar2pwdetcct() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSensorctrlFieldSar2pwdetcctMask) >> RegisterSensorctrlFieldSar2pwdetcctShift)
}

// SetSar2pwdetcct reg_sar2_pwdet_cct
func (r *RegisterSensorctrlType) SetSar2pwdetcct(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSensorctrlFieldSar2pwdetcctMask)|(uint32(value)<<RegisterSensorctrlFieldSar2pwdetcctShift))
}

const (
	RegisterSensorctrlFieldForcexpdsarShift = 30
	RegisterSensorctrlFieldForcexpdsarMask  = 0xc0000000
)

// GetForcexpdsar force power up SAR
func (r *RegisterSensorctrlType) GetForcexpdsar() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSensorctrlFieldForcexpdsarMask) >> RegisterSensorctrlFieldForcexpdsarShift)
}

// SetForcexpdsar force power up SAR
func (r *RegisterSensorctrlType) SetForcexpdsar(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSensorctrlFieldForcexpdsarMask)|(uint32(value)<<RegisterSensorctrlFieldForcexpdsarShift))
}

// RegisterDbgsarselType rtc configure register
type RegisterDbgsarselType uint32

func (r *RegisterDbgsarselType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbgsarselType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbgsarselType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbgsarselType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbgsarselType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbgsarselFieldSardebugselShift = 27
	RegisterDbgsarselFieldSardebugselMask  = 0xf8000000
)

// GetSardebugsel use for debug
func (r *RegisterDbgsarselType) GetSardebugsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbgsarselFieldSardebugselMask) >> RegisterDbgsarselFieldSardebugselShift)
}

// SetSardebugsel use for debug
func (r *RegisterDbgsarselType) SetSardebugsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbgsarselFieldSardebugselMask)|(uint32(value)<<RegisterDbgsarselFieldSardebugselShift))
}

// RegisterPgctrlType rtc configure register
type RegisterPgctrlType uint32

func (r *RegisterPgctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPgctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPgctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPgctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPgctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPgctrlFieldPowerglitchdsenseShift = 26
	RegisterPgctrlFieldPowerglitchdsenseMask  = 0xc000000
)

// GetPowerglitchdsense power glitch desense
func (r *RegisterPgctrlType) GetPowerglitchdsense() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPgctrlFieldPowerglitchdsenseMask) >> RegisterPgctrlFieldPowerglitchdsenseShift)
}

// SetPowerglitchdsense power glitch desense
func (r *RegisterPgctrlType) SetPowerglitchdsense(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPgctrlFieldPowerglitchdsenseMask)|(uint32(value)<<RegisterPgctrlFieldPowerglitchdsenseShift))
}

const (
	RegisterPgctrlFieldPowerglitchforcepdShift = 28
	RegisterPgctrlFieldPowerglitchforcepdMask  = 0x10000000
)

// GetPowerglitchforcepd force disable power glitch
func (r *RegisterPgctrlType) GetPowerglitchforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPgctrlFieldPowerglitchforcepdMask) != 0
}

// SetPowerglitchforcepd force disable power glitch
func (r *RegisterPgctrlType) SetPowerglitchforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPgctrlFieldPowerglitchforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPgctrlFieldPowerglitchforcepdMask)
	}
}

const (
	RegisterPgctrlFieldPowerglitchforcepuShift = 29
	RegisterPgctrlFieldPowerglitchforcepuMask  = 0x20000000
)

// GetPowerglitchforcepu force enable power glitch
func (r *RegisterPgctrlType) GetPowerglitchforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPgctrlFieldPowerglitchforcepuMask) != 0
}

// SetPowerglitchforcepu force enable power glitch
func (r *RegisterPgctrlType) SetPowerglitchforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPgctrlFieldPowerglitchforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPgctrlFieldPowerglitchforcepuMask)
	}
}

const (
	RegisterPgctrlFieldPowerglitchefuseselShift = 30
	RegisterPgctrlFieldPowerglitchefuseselMask  = 0x40000000
)

// GetPowerglitchefusesel use efuse value control power glitch enable
func (r *RegisterPgctrlType) GetPowerglitchefusesel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPgctrlFieldPowerglitchefuseselMask) != 0
}

// SetPowerglitchefusesel use efuse value control power glitch enable
func (r *RegisterPgctrlType) SetPowerglitchefusesel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPgctrlFieldPowerglitchefuseselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPgctrlFieldPowerglitchefuseselMask)
	}
}

const (
	RegisterPgctrlFieldPowerglitchenShift = 31
	RegisterPgctrlFieldPowerglitchenMask  = 0x80000000
)

// GetPowerglitchen enable power glitch
func (r *RegisterPgctrlType) GetPowerglitchen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPgctrlFieldPowerglitchenMask) != 0
}

// SetPowerglitchen enable power glitch
func (r *RegisterPgctrlType) SetPowerglitchen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPgctrlFieldPowerglitchenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPgctrlFieldPowerglitchenMask)
	}
}

// RegisterDateType rtc configure register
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

// GetDate verision
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate verision
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
