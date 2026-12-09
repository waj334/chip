//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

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
	Sdioactconf      RegisterSdioactconfType
	Clkconf          RegisterClkconfType
	Slowclkconf      RegisterSlowclkconfType
	Sdioconf         RegisterSdioconfType
	Biasconf         RegisterBiasconfType
	Rtc              RegisterRtcType
	Pwc              RegisterPwcType
	Regulatordrvctrl RegisterRegulatordrvctrlType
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
	Extwakeup1       RegisterExtwakeup1Type
	Extwakeup1status RegisterExtwakeup1statusType
	Brownout         RegisterBrownoutType
	Timelow1         RegisterTimelow1Type
	Timehigh1        RegisterTimehigh1Type
	Xtal32kclkfactor RegisterXtal32kclkfactorType
	Xtal32kconf      RegisterXtal32kconfType
	Ulpcptimer       RegisterUlpcptimerType
	Ulpcpctrl        RegisterUlpcpctrlType
	Cocpuctrl        RegisterCocpuctrlType
	Touchctrl1       RegisterTouchctrl1Type
	Touchctrl2       RegisterTouchctrl2Type
	Touchscanctrl    RegisterTouchscanctrlType
	Touchslpthres    RegisterTouchslpthresType
	Touchapproach    RegisterTouchapproachType
	Touchfilterctrl  RegisterTouchfilterctrlType
	Usbconf          RegisterUsbconfType
	Touchtimeoutctrl RegisterTouchtimeoutctrlType
	Slprejectcause   RegisterSlprejectcauseType
	Option1          RegisterOption1Type
	Slpwakeupcause   RegisterSlpwakeupcauseType
	Ulpcptimer1      RegisterUlpcptimer1Type
	Intenartcw1ts    RegisterIntenartcw1tsType
	Intenartcw1tc    RegisterIntenartcw1tcType
	Retentionctrl    RegisterRetentionctrlType
	Pgctrl           RegisterPgctrlType
	Fibsel           RegisterFibselType
	Touchdac         RegisterTouchdacType
	Touchdac1        RegisterTouchdac1Type
	Cocpudisable     RegisterCocpudisableType
	_                [164]byte
	Date             RegisterDateType
}

// RegisterOptions0Type RTC common configure register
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
	RegisterOptions0FieldXtlforceisoShift = 23
	RegisterOptions0FieldXtlforceisoMask  = 0x800000
)

// GetXtlforceiso No public
func (r *RegisterOptions0Type) GetXtlforceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldXtlforceisoMask) != 0
}

// SetXtlforceiso No public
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

// GetPllforceiso No public
func (r *RegisterOptions0Type) GetPllforceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldPllforceisoMask) != 0
}

// SetPllforceiso No public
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

// GetAnalogforceiso No public
func (r *RegisterOptions0Type) GetAnalogforceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldAnalogforceisoMask) != 0
}

// SetAnalogforceiso No public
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

// GetXtlforcenoiso No public
func (r *RegisterOptions0Type) GetXtlforcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldXtlforcenoisoMask) != 0
}

// SetXtlforcenoiso No public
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

// GetPllforcenoiso No public
func (r *RegisterOptions0Type) GetPllforcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldPllforcenoisoMask) != 0
}

// SetPllforcenoiso No public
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

// GetAnalogforcenoiso No public
func (r *RegisterOptions0Type) GetAnalogforcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldAnalogforcenoisoMask) != 0
}

// SetAnalogforcenoiso No public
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

// RegisterSlptimer0Type configure min sleep time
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

// GetSlpvallo RTC sleep timer low 32 bits
func (r *RegisterSlptimer0Type) GetSlpvallo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSlptimer0FieldSlpvalloMask) >> RegisterSlptimer0FieldSlpvalloShift)
}

// SetSlpvallo RTC sleep timer low 32 bits
func (r *RegisterSlptimer0Type) SetSlpvallo(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlptimer0FieldSlpvalloMask)|(uint32(value)<<RegisterSlptimer0FieldSlpvalloShift))
}

// RegisterSlptimer1Type configure sleep time hi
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

// RegisterTimeupdateType update rtc main timer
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

// RegisterTimelow0Type read rtc_main timer low bits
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

// RegisterTimehigh0Type read rtc_main timer high bits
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

// RegisterState0Type configure chip sleep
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

// GetApb2rtcbridgesel 1: APB to RTC using bridge, 0: APB to RTC using sync
func (r *RegisterState0Type) GetApb2rtcbridgesel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterState0FieldApb2rtcbridgeselMask) != 0
}

// SetApb2rtcbridgesel 1: APB to RTC using bridge, 0: APB to RTC using sync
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

// RegisterTimer1Type rtc state wait time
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

// RegisterTimer2Type rtc monitor state delay time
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
	RegisterTimer2FieldUlpcptouchstartwaitShift = 15
	RegisterTimer2FieldUlpcptouchstartwaitMask  = 0xff8000
)

// GetUlpcptouchstartwait wait cycles in slow_clk_rtc before ULP-coprocessor / touch controller start to work
func (r *RegisterTimer2Type) GetUlpcptouchstartwait() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer2FieldUlpcptouchstartwaitMask) >> RegisterTimer2FieldUlpcptouchstartwaitShift)
}

// SetUlpcptouchstartwait wait cycles in slow_clk_rtc before ULP-coprocessor / touch controller start to work
func (r *RegisterTimer2Type) SetUlpcptouchstartwait(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer2FieldUlpcptouchstartwaitMask)|(uint32(value)<<RegisterTimer2FieldUlpcptouchstartwaitShift))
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

// RegisterTimer3Type No public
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

// GetWifiwaittimer No public
func (r *RegisterTimer3Type) GetWifiwaittimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer3FieldWifiwaittimerMask) >> RegisterTimer3FieldWifiwaittimerShift)
}

// SetWifiwaittimer No public
func (r *RegisterTimer3Type) SetWifiwaittimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer3FieldWifiwaittimerMask)|(uint32(value)<<RegisterTimer3FieldWifiwaittimerShift))
}

const (
	RegisterTimer3FieldWifipoweruptimerShift = 9
	RegisterTimer3FieldWifipoweruptimerMask  = 0xfe00
)

// GetWifipoweruptimer No public
func (r *RegisterTimer3Type) GetWifipoweruptimer() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer3FieldWifipoweruptimerMask) >> RegisterTimer3FieldWifipoweruptimerShift)
}

// SetWifipoweruptimer No public
func (r *RegisterTimer3Type) SetWifipoweruptimer(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer3FieldWifipoweruptimerMask)|(uint32(value)<<RegisterTimer3FieldWifipoweruptimerShift))
}

const (
	RegisterTimer3FieldBtwaittimerShift = 16
	RegisterTimer3FieldBtwaittimerMask  = 0x1ff0000
)

// GetBtwaittimer No public
func (r *RegisterTimer3Type) GetBtwaittimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer3FieldBtwaittimerMask) >> RegisterTimer3FieldBtwaittimerShift)
}

// SetBtwaittimer No public
func (r *RegisterTimer3Type) SetBtwaittimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer3FieldBtwaittimerMask)|(uint32(value)<<RegisterTimer3FieldBtwaittimerShift))
}

const (
	RegisterTimer3FieldBtpoweruptimerShift = 25
	RegisterTimer3FieldBtpoweruptimerMask  = 0xfe000000
)

// GetBtpoweruptimer No public
func (r *RegisterTimer3Type) GetBtpoweruptimer() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer3FieldBtpoweruptimerMask) >> RegisterTimer3FieldBtpoweruptimerShift)
}

// SetBtpoweruptimer No public
func (r *RegisterTimer3Type) SetBtpoweruptimer(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer3FieldBtpoweruptimerMask)|(uint32(value)<<RegisterTimer3FieldBtpoweruptimerShift))
}

// RegisterTimer4Type No public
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
	RegisterTimer4FieldWaittimerShift = 0
	RegisterTimer4FieldWaittimerMask  = 0x1ff
)

// GetWaittimer No public
func (r *RegisterTimer4Type) GetWaittimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer4FieldWaittimerMask) >> RegisterTimer4FieldWaittimerShift)
}

// SetWaittimer No public
func (r *RegisterTimer4Type) SetWaittimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer4FieldWaittimerMask)|(uint32(value)<<RegisterTimer4FieldWaittimerShift))
}

const (
	RegisterTimer4FieldPoweruptimerShift = 9
	RegisterTimer4FieldPoweruptimerMask  = 0xfe00
)

// GetPoweruptimer No public
func (r *RegisterTimer4Type) GetPoweruptimer() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer4FieldPoweruptimerMask) >> RegisterTimer4FieldPoweruptimerShift)
}

// SetPoweruptimer No public
func (r *RegisterTimer4Type) SetPoweruptimer(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer4FieldPoweruptimerMask)|(uint32(value)<<RegisterTimer4FieldPoweruptimerShift))
}

const (
	RegisterTimer4FieldDgwrapwaittimerShift = 16
	RegisterTimer4FieldDgwrapwaittimerMask  = 0x1ff0000
)

// GetDgwrapwaittimer No public
func (r *RegisterTimer4Type) GetDgwrapwaittimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer4FieldDgwrapwaittimerMask) >> RegisterTimer4FieldDgwrapwaittimerShift)
}

// SetDgwrapwaittimer No public
func (r *RegisterTimer4Type) SetDgwrapwaittimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer4FieldDgwrapwaittimerMask)|(uint32(value)<<RegisterTimer4FieldDgwrapwaittimerShift))
}

const (
	RegisterTimer4FieldDgwrappoweruptimerShift = 25
	RegisterTimer4FieldDgwrappoweruptimerMask  = 0xfe000000
)

// GetDgwrappoweruptimer No public
func (r *RegisterTimer4Type) GetDgwrappoweruptimer() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer4FieldDgwrappoweruptimerMask) >> RegisterTimer4FieldDgwrappoweruptimerShift)
}

// SetDgwrappoweruptimer No public
func (r *RegisterTimer4Type) SetDgwrappoweruptimer(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer4FieldDgwrappoweruptimerMask)|(uint32(value)<<RegisterTimer4FieldDgwrappoweruptimerShift))
}

// RegisterTimer5Type configure min sleep time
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

// RegisterTimer6Type No public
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
	RegisterTimer6FieldCputopwaittimerShift = 0
	RegisterTimer6FieldCputopwaittimerMask  = 0x1ff
)

// GetCputopwaittimer No public
func (r *RegisterTimer6Type) GetCputopwaittimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer6FieldCputopwaittimerMask) >> RegisterTimer6FieldCputopwaittimerShift)
}

// SetCputopwaittimer No public
func (r *RegisterTimer6Type) SetCputopwaittimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer6FieldCputopwaittimerMask)|(uint32(value)<<RegisterTimer6FieldCputopwaittimerShift))
}

const (
	RegisterTimer6FieldCputoppoweruptimerShift = 9
	RegisterTimer6FieldCputoppoweruptimerMask  = 0xfe00
)

// GetCputoppoweruptimer No public
func (r *RegisterTimer6Type) GetCputoppoweruptimer() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer6FieldCputoppoweruptimerMask) >> RegisterTimer6FieldCputoppoweruptimerShift)
}

// SetCputoppoweruptimer No public
func (r *RegisterTimer6Type) SetCputoppoweruptimer(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer6FieldCputoppoweruptimerMask)|(uint32(value)<<RegisterTimer6FieldCputoppoweruptimerShift))
}

const (
	RegisterTimer6FieldDgperiwaittimerShift = 16
	RegisterTimer6FieldDgperiwaittimerMask  = 0x1ff0000
)

// GetDgperiwaittimer No public
func (r *RegisterTimer6Type) GetDgperiwaittimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer6FieldDgperiwaittimerMask) >> RegisterTimer6FieldDgperiwaittimerShift)
}

// SetDgperiwaittimer No public
func (r *RegisterTimer6Type) SetDgperiwaittimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer6FieldDgperiwaittimerMask)|(uint32(value)<<RegisterTimer6FieldDgperiwaittimerShift))
}

const (
	RegisterTimer6FieldDgperipoweruptimerShift = 25
	RegisterTimer6FieldDgperipoweruptimerMask  = 0xfe000000
)

// GetDgperipoweruptimer No public
func (r *RegisterTimer6Type) GetDgperipoweruptimer() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer6FieldDgperipoweruptimerMask) >> RegisterTimer6FieldDgperipoweruptimerShift)
}

// SetDgperipoweruptimer No public
func (r *RegisterTimer6Type) SetDgperipoweruptimer(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer6FieldDgperipoweruptimerMask)|(uint32(value)<<RegisterTimer6FieldDgperipoweruptimerShift))
}

// RegisterAnaconfType analog configure register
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
	RegisterAnaconfFieldI2cresetporforcepdShift = 18
	RegisterAnaconfFieldI2cresetporforcepdMask  = 0x40000
)

// GetI2cresetporforcepd force down I2C_RESET_POR
func (r *RegisterAnaconfType) GetI2cresetporforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldI2cresetporforcepdMask) != 0
}

// SetI2cresetporforcepd force down I2C_RESET_POR
func (r *RegisterAnaconfType) SetI2cresetporforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAnaconfFieldI2cresetporforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAnaconfFieldI2cresetporforcepdMask)
	}
}

const (
	RegisterAnaconfFieldI2cresetporforcepuShift = 19
	RegisterAnaconfFieldI2cresetporforcepuMask  = 0x80000
)

// GetI2cresetporforcepu force on I2C_RESET_POR
func (r *RegisterAnaconfType) GetI2cresetporforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldI2cresetporforcepuMask) != 0
}

// SetI2cresetporforcepu force on I2C_RESET_POR
func (r *RegisterAnaconfType) SetI2cresetporforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAnaconfFieldI2cresetporforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAnaconfFieldI2cresetporforcepuMask)
	}
}

const (
	RegisterAnaconfFieldGlitchrstenShift = 20
	RegisterAnaconfFieldGlitchrstenMask  = 0x100000
)

// GetGlitchrsten enable clk glitch
func (r *RegisterAnaconfType) GetGlitchrsten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldGlitchrstenMask) != 0
}

// SetGlitchrsten enable clk glitch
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
	RegisterAnaconfFieldAnalogtopisosleepShift = 23
	RegisterAnaconfFieldAnalogtopisosleepMask  = 0x800000
)

// GetAnalogtopisosleep PLLA force power down
func (r *RegisterAnaconfType) GetAnalogtopisosleep() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldAnalogtopisosleepMask) != 0
}

// SetAnalogtopisosleep PLLA force power down
func (r *RegisterAnaconfType) SetAnalogtopisosleep(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAnaconfFieldAnalogtopisosleepMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAnaconfFieldAnalogtopisosleepMask)
	}
}

const (
	RegisterAnaconfFieldAnalogtopisomonitorShift = 24
	RegisterAnaconfFieldAnalogtopisomonitorMask  = 0x1000000
)

// GetAnalogtopisomonitor PLLA force power up
func (r *RegisterAnaconfType) GetAnalogtopisomonitor() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldAnalogtopisomonitorMask) != 0
}

// SetAnalogtopisomonitor PLLA force power up
func (r *RegisterAnaconfType) SetAnalogtopisomonitor(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAnaconfFieldAnalogtopisomonitorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAnaconfFieldAnalogtopisomonitorMask)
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

// GetPvtmonpu 1: PVTMON power up, otherwise power down
func (r *RegisterAnaconfType) GetPvtmonpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldPvtmonpuMask) != 0
}

// SetPvtmonpu 1: PVTMON power up, otherwise power down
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

// GetTxrfi2cpu 1: TXRF_I2C power up, otherwise power down
func (r *RegisterAnaconfType) GetTxrfi2cpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldTxrfi2cpuMask) != 0
}

// SetTxrfi2cpu 1: TXRF_I2C power up, otherwise power down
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

// GetRfrxpbuspu 1: RFRX_PBUS power up, otherwise power down
func (r *RegisterAnaconfType) GetRfrxpbuspu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldRfrxpbuspuMask) != 0
}

// SetRfrxpbuspu 1: RFRX_PBUS power up, otherwise power down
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

// GetCkgeni2cpu 1: CKGEN_I2C power up, otherwise power down
func (r *RegisterAnaconfType) GetCkgeni2cpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldCkgeni2cpuMask) != 0
}

// SetCkgeni2cpu 1: CKGEN_I2C power up, otherwise power down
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

// GetPlli2cpu power on pll i2c
func (r *RegisterAnaconfType) GetPlli2cpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldPlli2cpuMask) != 0
}

// SetPlli2cpu power on pll i2c
func (r *RegisterAnaconfType) SetPlli2cpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAnaconfFieldPlli2cpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAnaconfFieldPlli2cpuMask)
	}
}

// RegisterResetstateType get reset state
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
	RegisterResetstateFieldAppcpustatvectorselShift = 12
	RegisterResetstateFieldAppcpustatvectorselMask  = 0x1000
)

// GetAppcpustatvectorsel APP CPU state vector sel
func (r *RegisterResetstateType) GetAppcpustatvectorsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetstateFieldAppcpustatvectorselMask) != 0
}

// SetAppcpustatvectorsel APP CPU state vector sel
func (r *RegisterResetstateType) SetAppcpustatvectorsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetstateFieldAppcpustatvectorselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetstateFieldAppcpustatvectorselMask)
	}
}

const (
	RegisterResetstateFieldProcpustatvectorselShift = 13
	RegisterResetstateFieldProcpustatvectorselMask  = 0x2000
)

// GetProcpustatvectorsel PRO CPU state vector sel
func (r *RegisterResetstateType) GetProcpustatvectorsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetstateFieldProcpustatvectorselMask) != 0
}

// SetProcpustatvectorsel PRO CPU state vector sel
func (r *RegisterResetstateType) SetProcpustatvectorsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetstateFieldProcpustatvectorselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetstateFieldProcpustatvectorselMask)
	}
}

const (
	RegisterResetstateFieldResetflagprocpuShift = 14
	RegisterResetstateFieldResetflagprocpuMask  = 0x4000
)

// GetResetflagprocpu PRO CPU reset_flag
func (r *RegisterResetstateType) GetResetflagprocpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetstateFieldResetflagprocpuMask) != 0
}

const (
	RegisterResetstateFieldResetflagappcpuShift = 15
	RegisterResetstateFieldResetflagappcpuMask  = 0x8000
)

// GetResetflagappcpu APP CPU reset flag
func (r *RegisterResetstateType) GetResetflagappcpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetstateFieldResetflagappcpuMask) != 0
}

const (
	RegisterResetstateFieldResetflagprocpuclrShift = 16
	RegisterResetstateFieldResetflagprocpuclrMask  = 0x10000
)

// SetResetflagprocpuclr clear PRO CPU reset_flag
func (r *RegisterResetstateType) SetResetflagprocpuclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetstateFieldResetflagprocpuclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetstateFieldResetflagprocpuclrMask)
	}
}

const (
	RegisterResetstateFieldResetflagappcpuclrShift = 17
	RegisterResetstateFieldResetflagappcpuclrMask  = 0x20000
)

// SetResetflagappcpuclr clear APP CPU reset flag
func (r *RegisterResetstateType) SetResetflagappcpuclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetstateFieldResetflagappcpuclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetstateFieldResetflagappcpuclrMask)
	}
}

const (
	RegisterResetstateFieldAppcpuocdhaltonresetShift = 18
	RegisterResetstateFieldAppcpuocdhaltonresetMask  = 0x40000
)

// GetAppcpuocdhaltonreset APPCPU OcdHaltOnReset
func (r *RegisterResetstateType) GetAppcpuocdhaltonreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetstateFieldAppcpuocdhaltonresetMask) != 0
}

// SetAppcpuocdhaltonreset APPCPU OcdHaltOnReset
func (r *RegisterResetstateType) SetAppcpuocdhaltonreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetstateFieldAppcpuocdhaltonresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetstateFieldAppcpuocdhaltonresetMask)
	}
}

const (
	RegisterResetstateFieldProcpuocdhaltonresetShift = 19
	RegisterResetstateFieldProcpuocdhaltonresetMask  = 0x80000
)

// GetProcpuocdhaltonreset PROCPU OcdHaltOnReset
func (r *RegisterResetstateType) GetProcpuocdhaltonreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetstateFieldProcpuocdhaltonresetMask) != 0
}

// SetProcpuocdhaltonreset PROCPU OcdHaltOnReset
func (r *RegisterResetstateType) SetProcpuocdhaltonreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetstateFieldProcpuocdhaltonresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetstateFieldProcpuocdhaltonresetMask)
	}
}

const (
	RegisterResetstateFieldResetflagjtagprocpuShift = 20
	RegisterResetstateFieldResetflagjtagprocpuMask  = 0x100000
)

// GetResetflagjtagprocpu jtag reset flag
func (r *RegisterResetstateType) GetResetflagjtagprocpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetstateFieldResetflagjtagprocpuMask) != 0
}

const (
	RegisterResetstateFieldResetflagjtagappcpuShift = 21
	RegisterResetstateFieldResetflagjtagappcpuMask  = 0x200000
)

// GetResetflagjtagappcpu jtag reset flag
func (r *RegisterResetstateType) GetResetflagjtagappcpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetstateFieldResetflagjtagappcpuMask) != 0
}

const (
	RegisterResetstateFieldResetflagjtagprocpuclrShift = 22
	RegisterResetstateFieldResetflagjtagprocpuclrMask  = 0x400000
)

// SetResetflagjtagprocpuclr clear jtag reset flag
func (r *RegisterResetstateType) SetResetflagjtagprocpuclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetstateFieldResetflagjtagprocpuclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetstateFieldResetflagjtagprocpuclrMask)
	}
}

const (
	RegisterResetstateFieldResetflagjtagappcpuclrShift = 23
	RegisterResetstateFieldResetflagjtagappcpuclrMask  = 0x800000
)

// SetResetflagjtagappcpuclr clear jtag reset flag
func (r *RegisterResetstateType) SetResetflagjtagappcpuclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetstateFieldResetflagjtagappcpuclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetstateFieldResetflagjtagappcpuclrMask)
	}
}

const (
	RegisterResetstateFieldAppdresetmaskShift = 24
	RegisterResetstateFieldAppdresetmaskMask  = 0x1000000
)

// GetAppdresetmask bypass cpu1 dreset
func (r *RegisterResetstateType) GetAppdresetmask() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetstateFieldAppdresetmaskMask) != 0
}

// SetAppdresetmask bypass cpu1 dreset
func (r *RegisterResetstateType) SetAppdresetmask(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetstateFieldAppdresetmaskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetstateFieldAppdresetmaskMask)
	}
}

const (
	RegisterResetstateFieldProdresetmaskShift = 25
	RegisterResetstateFieldProdresetmaskMask  = 0x2000000
)

// GetProdresetmask bypass cpu0 dreset
func (r *RegisterResetstateType) GetProdresetmask() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetstateFieldProdresetmaskMask) != 0
}

// SetProdresetmask bypass cpu0 dreset
func (r *RegisterResetstateType) SetProdresetmask(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetstateFieldProdresetmaskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetstateFieldProdresetmaskMask)
	}
}

// RegisterWakeupstateType configure wakeup state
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

// RegisterIntenartcType configure rtc interrupt register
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
	RegisterIntenartcFieldSdioidleintenaShift = 2
	RegisterIntenartcFieldSdioidleintenaMask  = 0x4
)

// GetSdioidleintena enable SDIO idle interrupt
func (r *RegisterIntenartcType) GetSdioidleintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldSdioidleintenaMask) != 0
}

// SetSdioidleintena enable SDIO idle interrupt
func (r *RegisterIntenartcType) SetSdioidleintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcFieldSdioidleintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcFieldSdioidleintenaMask)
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
	RegisterIntenartcFieldTouchscandoneintenaShift = 4
	RegisterIntenartcFieldTouchscandoneintenaMask  = 0x10
)

// GetTouchscandoneintena enable touch scan done interrupt
func (r *RegisterIntenartcType) GetTouchscandoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldTouchscandoneintenaMask) != 0
}

// SetTouchscandoneintena enable touch scan done interrupt
func (r *RegisterIntenartcType) SetTouchscandoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcFieldTouchscandoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcFieldTouchscandoneintenaMask)
	}
}

const (
	RegisterIntenartcFieldUlpcpintenaShift = 5
	RegisterIntenartcFieldUlpcpintenaMask  = 0x20
)

// GetUlpcpintena enable ULP-coprocessor interrupt
func (r *RegisterIntenartcType) GetUlpcpintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldUlpcpintenaMask) != 0
}

// SetUlpcpintena enable ULP-coprocessor interrupt
func (r *RegisterIntenartcType) SetUlpcpintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcFieldUlpcpintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcFieldUlpcpintenaMask)
	}
}

const (
	RegisterIntenartcFieldTouchdoneintenaShift = 6
	RegisterIntenartcFieldTouchdoneintenaMask  = 0x40
)

// GetTouchdoneintena enable touch done interrupt
func (r *RegisterIntenartcType) GetTouchdoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldTouchdoneintenaMask) != 0
}

// SetTouchdoneintena enable touch done interrupt
func (r *RegisterIntenartcType) SetTouchdoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcFieldTouchdoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcFieldTouchdoneintenaMask)
	}
}

const (
	RegisterIntenartcFieldTouchactiveintenaShift = 7
	RegisterIntenartcFieldTouchactiveintenaMask  = 0x80
)

// GetTouchactiveintena enable touch active interrupt
func (r *RegisterIntenartcType) GetTouchactiveintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldTouchactiveintenaMask) != 0
}

// SetTouchactiveintena enable touch active interrupt
func (r *RegisterIntenartcType) SetTouchactiveintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcFieldTouchactiveintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcFieldTouchactiveintenaMask)
	}
}

const (
	RegisterIntenartcFieldTouchinactiveintenaShift = 8
	RegisterIntenartcFieldTouchinactiveintenaMask  = 0x100
)

// GetTouchinactiveintena enable touch inactive interrupt
func (r *RegisterIntenartcType) GetTouchinactiveintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldTouchinactiveintenaMask) != 0
}

// SetTouchinactiveintena enable touch inactive interrupt
func (r *RegisterIntenartcType) SetTouchinactiveintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcFieldTouchinactiveintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcFieldTouchinactiveintenaMask)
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
	RegisterIntenartcFieldSaradc1intenaShift = 11
	RegisterIntenartcFieldSaradc1intenaMask  = 0x800
)

// GetSaradc1intena enable saradc1 interrupt
func (r *RegisterIntenartcType) GetSaradc1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldSaradc1intenaMask) != 0
}

// SetSaradc1intena enable saradc1 interrupt
func (r *RegisterIntenartcType) SetSaradc1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcFieldSaradc1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcFieldSaradc1intenaMask)
	}
}

const (
	RegisterIntenartcFieldTsensintenaShift = 12
	RegisterIntenartcFieldTsensintenaMask  = 0x1000
)

// GetTsensintena enable tsens interrupt
func (r *RegisterIntenartcType) GetTsensintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldTsensintenaMask) != 0
}

// SetTsensintena enable tsens interrupt
func (r *RegisterIntenartcType) SetTsensintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcFieldTsensintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcFieldTsensintenaMask)
	}
}

const (
	RegisterIntenartcFieldCocpuintenaShift = 13
	RegisterIntenartcFieldCocpuintenaMask  = 0x2000
)

// GetCocpuintena enable riscV cocpu interrupt
func (r *RegisterIntenartcType) GetCocpuintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldCocpuintenaMask) != 0
}

// SetCocpuintena enable riscV cocpu interrupt
func (r *RegisterIntenartcType) SetCocpuintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcFieldCocpuintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcFieldCocpuintenaMask)
	}
}

const (
	RegisterIntenartcFieldSaradc2intenaShift = 14
	RegisterIntenartcFieldSaradc2intenaMask  = 0x4000
)

// GetSaradc2intena enable saradc2 interrupt
func (r *RegisterIntenartcType) GetSaradc2intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldSaradc2intenaMask) != 0
}

// SetSaradc2intena enable saradc2 interrupt
func (r *RegisterIntenartcType) SetSaradc2intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcFieldSaradc2intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcFieldSaradc2intenaMask)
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
	RegisterIntenartcFieldCocputrapintenaShift = 17
	RegisterIntenartcFieldCocputrapintenaMask  = 0x20000
)

// GetCocputrapintena enable cocpu trap interrupt
func (r *RegisterIntenartcType) GetCocputrapintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldCocputrapintenaMask) != 0
}

// SetCocputrapintena enable cocpu trap interrupt
func (r *RegisterIntenartcType) SetCocputrapintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcFieldCocputrapintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcFieldCocputrapintenaMask)
	}
}

const (
	RegisterIntenartcFieldTouchtimeoutintenaShift = 18
	RegisterIntenartcFieldTouchtimeoutintenaMask  = 0x40000
)

// GetTouchtimeoutintena enable touch timeout interrupt
func (r *RegisterIntenartcType) GetTouchtimeoutintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldTouchtimeoutintenaMask) != 0
}

// SetTouchtimeoutintena enable touch timeout interrupt
func (r *RegisterIntenartcType) SetTouchtimeoutintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcFieldTouchtimeoutintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcFieldTouchtimeoutintenaMask)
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
	RegisterIntenartcFieldTouchapproachloopdoneintenaShift = 20
	RegisterIntenartcFieldTouchapproachloopdoneintenaMask  = 0x100000
)

// GetTouchapproachloopdoneintena touch approach mode loop interrupt
func (r *RegisterIntenartcType) GetTouchapproachloopdoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldTouchapproachloopdoneintenaMask) != 0
}

// SetTouchapproachloopdoneintena touch approach mode loop interrupt
func (r *RegisterIntenartcType) SetTouchapproachloopdoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcFieldTouchapproachloopdoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcFieldTouchapproachloopdoneintenaMask)
	}
}

// RegisterIntrawrtcType rtc interrupt register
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
	RegisterIntrawrtcFieldSdioidleintrawShift = 2
	RegisterIntrawrtcFieldSdioidleintrawMask  = 0x4
)

// GetSdioidleintraw SDIO idle interrupt raw
func (r *RegisterIntrawrtcType) GetSdioidleintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldSdioidleintrawMask) != 0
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
	RegisterIntrawrtcFieldTouchscandoneintrawShift = 4
	RegisterIntrawrtcFieldTouchscandoneintrawMask  = 0x10
)

// GetTouchscandoneintraw enable touch scan done interrupt raw
func (r *RegisterIntrawrtcType) GetTouchscandoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldTouchscandoneintrawMask) != 0
}

const (
	RegisterIntrawrtcFieldUlpcpintrawShift = 5
	RegisterIntrawrtcFieldUlpcpintrawMask  = 0x20
)

// GetUlpcpintraw ULP-coprocessor interrupt raw
func (r *RegisterIntrawrtcType) GetUlpcpintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldUlpcpintrawMask) != 0
}

const (
	RegisterIntrawrtcFieldTouchdoneintrawShift = 6
	RegisterIntrawrtcFieldTouchdoneintrawMask  = 0x40
)

// GetTouchdoneintraw touch interrupt raw
func (r *RegisterIntrawrtcType) GetTouchdoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldTouchdoneintrawMask) != 0
}

const (
	RegisterIntrawrtcFieldTouchactiveintrawShift = 7
	RegisterIntrawrtcFieldTouchactiveintrawMask  = 0x80
)

// GetTouchactiveintraw touch active interrupt raw
func (r *RegisterIntrawrtcType) GetTouchactiveintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldTouchactiveintrawMask) != 0
}

const (
	RegisterIntrawrtcFieldTouchinactiveintrawShift = 8
	RegisterIntrawrtcFieldTouchinactiveintrawMask  = 0x100
)

// GetTouchinactiveintraw touch inactive interrupt raw
func (r *RegisterIntrawrtcType) GetTouchinactiveintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldTouchinactiveintrawMask) != 0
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
	RegisterIntrawrtcFieldSaradc1intrawShift = 11
	RegisterIntrawrtcFieldSaradc1intrawMask  = 0x800
)

// GetSaradc1intraw saradc1 interrupt raw
func (r *RegisterIntrawrtcType) GetSaradc1intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldSaradc1intrawMask) != 0
}

const (
	RegisterIntrawrtcFieldTsensintrawShift = 12
	RegisterIntrawrtcFieldTsensintrawMask  = 0x1000
)

// GetTsensintraw tsens interrupt raw
func (r *RegisterIntrawrtcType) GetTsensintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldTsensintrawMask) != 0
}

const (
	RegisterIntrawrtcFieldCocpuintrawShift = 13
	RegisterIntrawrtcFieldCocpuintrawMask  = 0x2000
)

// GetCocpuintraw riscV cocpu interrupt raw
func (r *RegisterIntrawrtcType) GetCocpuintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldCocpuintrawMask) != 0
}

const (
	RegisterIntrawrtcFieldSaradc2intrawShift = 14
	RegisterIntrawrtcFieldSaradc2intrawMask  = 0x4000
)

// GetSaradc2intraw saradc2 interrupt raw
func (r *RegisterIntrawrtcType) GetSaradc2intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldSaradc2intrawMask) != 0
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
	RegisterIntrawrtcFieldCocputrapintrawShift = 17
	RegisterIntrawrtcFieldCocputrapintrawMask  = 0x20000
)

// GetCocputrapintraw cocpu trap interrupt raw
func (r *RegisterIntrawrtcType) GetCocputrapintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldCocputrapintrawMask) != 0
}

const (
	RegisterIntrawrtcFieldTouchtimeoutintrawShift = 18
	RegisterIntrawrtcFieldTouchtimeoutintrawMask  = 0x40000
)

// GetTouchtimeoutintraw touch timeout interrupt raw
func (r *RegisterIntrawrtcType) GetTouchtimeoutintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldTouchtimeoutintrawMask) != 0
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
	RegisterIntrawrtcFieldTouchapproachloopdoneintrawShift = 20
	RegisterIntrawrtcFieldTouchapproachloopdoneintrawMask  = 0x100000
)

// GetTouchapproachloopdoneintraw touch approach mode loop interrupt raw
func (r *RegisterIntrawrtcType) GetTouchapproachloopdoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldTouchapproachloopdoneintrawMask) != 0
}

// SetTouchapproachloopdoneintraw touch approach mode loop interrupt raw
func (r *RegisterIntrawrtcType) SetTouchapproachloopdoneintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawrtcFieldTouchapproachloopdoneintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawrtcFieldTouchapproachloopdoneintrawMask)
	}
}

// RegisterIntstrtcType rtc interrupt register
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
	RegisterIntstrtcFieldSdioidleintstShift = 2
	RegisterIntstrtcFieldSdioidleintstMask  = 0x4
)

// GetSdioidleintst SDIO idle interrupt state
func (r *RegisterIntstrtcType) GetSdioidleintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldSdioidleintstMask) != 0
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
	RegisterIntstrtcFieldTouchscandoneintstShift = 4
	RegisterIntstrtcFieldTouchscandoneintstMask  = 0x10
)

// GetTouchscandoneintst enable touch scan done interrupt raw
func (r *RegisterIntstrtcType) GetTouchscandoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldTouchscandoneintstMask) != 0
}

const (
	RegisterIntstrtcFieldUlpcpintstShift = 5
	RegisterIntstrtcFieldUlpcpintstMask  = 0x20
)

// GetUlpcpintst ULP-coprocessor interrupt state
func (r *RegisterIntstrtcType) GetUlpcpintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldUlpcpintstMask) != 0
}

const (
	RegisterIntstrtcFieldTouchdoneintstShift = 6
	RegisterIntstrtcFieldTouchdoneintstMask  = 0x40
)

// GetTouchdoneintst touch done interrupt state
func (r *RegisterIntstrtcType) GetTouchdoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldTouchdoneintstMask) != 0
}

const (
	RegisterIntstrtcFieldTouchactiveintstShift = 7
	RegisterIntstrtcFieldTouchactiveintstMask  = 0x80
)

// GetTouchactiveintst touch active interrupt state
func (r *RegisterIntstrtcType) GetTouchactiveintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldTouchactiveintstMask) != 0
}

const (
	RegisterIntstrtcFieldTouchinactiveintstShift = 8
	RegisterIntstrtcFieldTouchinactiveintstMask  = 0x100
)

// GetTouchinactiveintst touch inactive interrupt state
func (r *RegisterIntstrtcType) GetTouchinactiveintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldTouchinactiveintstMask) != 0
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
	RegisterIntstrtcFieldSaradc1intstShift = 11
	RegisterIntstrtcFieldSaradc1intstMask  = 0x800
)

// GetSaradc1intst saradc1 interrupt state
func (r *RegisterIntstrtcType) GetSaradc1intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldSaradc1intstMask) != 0
}

const (
	RegisterIntstrtcFieldTsensintstShift = 12
	RegisterIntstrtcFieldTsensintstMask  = 0x1000
)

// GetTsensintst tsens interrupt state
func (r *RegisterIntstrtcType) GetTsensintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldTsensintstMask) != 0
}

const (
	RegisterIntstrtcFieldCocpuintstShift = 13
	RegisterIntstrtcFieldCocpuintstMask  = 0x2000
)

// GetCocpuintst riscV cocpu interrupt state
func (r *RegisterIntstrtcType) GetCocpuintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldCocpuintstMask) != 0
}

const (
	RegisterIntstrtcFieldSaradc2intstShift = 14
	RegisterIntstrtcFieldSaradc2intstMask  = 0x4000
)

// GetSaradc2intst saradc2 interrupt state
func (r *RegisterIntstrtcType) GetSaradc2intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldSaradc2intstMask) != 0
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
	RegisterIntstrtcFieldCocputrapintstShift = 17
	RegisterIntstrtcFieldCocputrapintstMask  = 0x20000
)

// GetCocputrapintst cocpu trap interrupt state
func (r *RegisterIntstrtcType) GetCocputrapintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldCocputrapintstMask) != 0
}

const (
	RegisterIntstrtcFieldTouchtimeoutintstShift = 18
	RegisterIntstrtcFieldTouchtimeoutintstMask  = 0x40000
)

// GetTouchtimeoutintst Touch timeout interrupt state
func (r *RegisterIntstrtcType) GetTouchtimeoutintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldTouchtimeoutintstMask) != 0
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
	RegisterIntstrtcFieldTouchapproachloopdoneintstShift = 20
	RegisterIntstrtcFieldTouchapproachloopdoneintstMask  = 0x100000
)

// GetTouchapproachloopdoneintst touch approach mode loop interrupt state
func (r *RegisterIntstrtcType) GetTouchapproachloopdoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldTouchapproachloopdoneintstMask) != 0
}

// RegisterIntclrrtcType rtc interrupt register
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
	RegisterIntclrrtcFieldSdioidleintclrShift = 2
	RegisterIntclrrtcFieldSdioidleintclrMask  = 0x4
)

// SetSdioidleintclr Clear SDIO idle interrupt state
func (r *RegisterIntclrrtcType) SetSdioidleintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrrtcFieldSdioidleintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrrtcFieldSdioidleintclrMask)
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
	RegisterIntclrrtcFieldTouchscandoneintclrShift = 4
	RegisterIntclrrtcFieldTouchscandoneintclrMask  = 0x10
)

// SetTouchscandoneintclr clear touch scan done interrupt raw
func (r *RegisterIntclrrtcType) SetTouchscandoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrrtcFieldTouchscandoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrrtcFieldTouchscandoneintclrMask)
	}
}

const (
	RegisterIntclrrtcFieldUlpcpintclrShift = 5
	RegisterIntclrrtcFieldUlpcpintclrMask  = 0x20
)

// SetUlpcpintclr Clear ULP-coprocessor interrupt state
func (r *RegisterIntclrrtcType) SetUlpcpintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrrtcFieldUlpcpintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrrtcFieldUlpcpintclrMask)
	}
}

const (
	RegisterIntclrrtcFieldTouchdoneintclrShift = 6
	RegisterIntclrrtcFieldTouchdoneintclrMask  = 0x40
)

// SetTouchdoneintclr Clear touch done interrupt state
func (r *RegisterIntclrrtcType) SetTouchdoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrrtcFieldTouchdoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrrtcFieldTouchdoneintclrMask)
	}
}

const (
	RegisterIntclrrtcFieldTouchactiveintclrShift = 7
	RegisterIntclrrtcFieldTouchactiveintclrMask  = 0x80
)

// SetTouchactiveintclr Clear touch active interrupt state
func (r *RegisterIntclrrtcType) SetTouchactiveintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrrtcFieldTouchactiveintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrrtcFieldTouchactiveintclrMask)
	}
}

const (
	RegisterIntclrrtcFieldTouchinactiveintclrShift = 8
	RegisterIntclrrtcFieldTouchinactiveintclrMask  = 0x100
)

// SetTouchinactiveintclr Clear touch inactive interrupt state
func (r *RegisterIntclrrtcType) SetTouchinactiveintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrrtcFieldTouchinactiveintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrrtcFieldTouchinactiveintclrMask)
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
	RegisterIntclrrtcFieldSaradc1intclrShift = 11
	RegisterIntclrrtcFieldSaradc1intclrMask  = 0x800
)

// SetSaradc1intclr Clear saradc1 interrupt state
func (r *RegisterIntclrrtcType) SetSaradc1intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrrtcFieldSaradc1intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrrtcFieldSaradc1intclrMask)
	}
}

const (
	RegisterIntclrrtcFieldTsensintclrShift = 12
	RegisterIntclrrtcFieldTsensintclrMask  = 0x1000
)

// SetTsensintclr Clear tsens interrupt state
func (r *RegisterIntclrrtcType) SetTsensintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrrtcFieldTsensintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrrtcFieldTsensintclrMask)
	}
}

const (
	RegisterIntclrrtcFieldCocpuintclrShift = 13
	RegisterIntclrrtcFieldCocpuintclrMask  = 0x2000
)

// SetCocpuintclr Clear riscV cocpu interrupt state
func (r *RegisterIntclrrtcType) SetCocpuintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrrtcFieldCocpuintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrrtcFieldCocpuintclrMask)
	}
}

const (
	RegisterIntclrrtcFieldSaradc2intclrShift = 14
	RegisterIntclrrtcFieldSaradc2intclrMask  = 0x4000
)

// SetSaradc2intclr Clear saradc2 interrupt state
func (r *RegisterIntclrrtcType) SetSaradc2intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrrtcFieldSaradc2intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrrtcFieldSaradc2intclrMask)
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
	RegisterIntclrrtcFieldCocputrapintclrShift = 17
	RegisterIntclrrtcFieldCocputrapintclrMask  = 0x20000
)

// SetCocputrapintclr Clear cocpu trap interrupt state
func (r *RegisterIntclrrtcType) SetCocputrapintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrrtcFieldCocputrapintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrrtcFieldCocputrapintclrMask)
	}
}

const (
	RegisterIntclrrtcFieldTouchtimeoutintclrShift = 18
	RegisterIntclrrtcFieldTouchtimeoutintclrMask  = 0x40000
)

// SetTouchtimeoutintclr Clear touch timeout interrupt state
func (r *RegisterIntclrrtcType) SetTouchtimeoutintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrrtcFieldTouchtimeoutintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrrtcFieldTouchtimeoutintclrMask)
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
	RegisterIntclrrtcFieldTouchapproachloopdoneintclrShift = 20
	RegisterIntclrrtcFieldTouchapproachloopdoneintclrMask  = 0x100000
)

// SetTouchapproachloopdoneintclr cleartouch approach mode loop interrupt state
func (r *RegisterIntclrrtcType) SetTouchapproachloopdoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrrtcFieldTouchapproachloopdoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrrtcFieldTouchapproachloopdoneintclrMask)
	}
}

// RegisterStore0Type Reserved register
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

// GetScratch0 Reserved register
func (r *RegisterStore0Type) GetScratch0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStore0FieldScratch0Mask) >> RegisterStore0FieldScratch0Shift)
}

// SetScratch0 Reserved register
func (r *RegisterStore0Type) SetScratch0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStore0FieldScratch0Mask)|(uint32(value)<<RegisterStore0FieldScratch0Shift))
}

// RegisterStore1Type Reserved register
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

// GetScratch1 Reserved register
func (r *RegisterStore1Type) GetScratch1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStore1FieldScratch1Mask) >> RegisterStore1FieldScratch1Shift)
}

// SetScratch1 Reserved register
func (r *RegisterStore1Type) SetScratch1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStore1FieldScratch1Mask)|(uint32(value)<<RegisterStore1FieldScratch1Shift))
}

// RegisterStore2Type Reserved register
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

// GetScratch2 Reserved register
func (r *RegisterStore2Type) GetScratch2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStore2FieldScratch2Mask) >> RegisterStore2FieldScratch2Shift)
}

// SetScratch2 Reserved register
func (r *RegisterStore2Type) SetScratch2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStore2FieldScratch2Mask)|(uint32(value)<<RegisterStore2FieldScratch2Shift))
}

// RegisterStore3Type Reserved register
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

// GetScratch3 Reserved register
func (r *RegisterStore3Type) GetScratch3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStore3FieldScratch3Mask) >> RegisterStore3FieldScratch3Shift)
}

// SetScratch3 Reserved register
func (r *RegisterStore3Type) SetScratch3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStore3FieldScratch3Mask)|(uint32(value)<<RegisterStore3FieldScratch3Shift))
}

// RegisterExtxtlconfType Reserved register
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

// GetXtal32kgpiosel XTAL_32K sel. 0: external XTAL_32K, 1: CLK from RTC pad X32P_C
func (r *RegisterExtxtlconfType) GetXtal32kgpiosel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldXtal32kgpioselMask) != 0
}

// SetXtal32kgpiosel XTAL_32K sel. 0: external XTAL_32K, 1: CLK from RTC pad X32P_C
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

// GetXtlextctrlv 0: power down XTAL at high level, 1: power down XTAL at low level
func (r *RegisterExtxtlconfType) GetXtlextctrlv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldXtlextctrlvMask) != 0
}

// SetXtlextctrlv 0: power down XTAL at high level, 1: power down XTAL at low level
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

// GetXtlextctren Reserved register
func (r *RegisterExtxtlconfType) GetXtlextctren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldXtlextctrenMask) != 0
}

// SetXtlextctren Reserved register
func (r *RegisterExtxtlconfType) SetXtlextctren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtxtlconfFieldXtlextctrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtxtlconfFieldXtlextctrenMask)
	}
}

// RegisterExtwakeupconfType ext wakeup configure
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
	RegisterExtwakeupconfFieldGpiowakeupfilterShift = 29
	RegisterExtwakeupconfFieldGpiowakeupfilterMask  = 0x20000000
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

const (
	RegisterExtwakeupconfFieldExtwakeup0lvShift = 30
	RegisterExtwakeupconfFieldExtwakeup0lvMask  = 0x40000000
)

// GetExtwakeup0lv 0: external wakeup at low level, 1: external wakeup at high level
func (r *RegisterExtwakeupconfType) GetExtwakeup0lv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtwakeupconfFieldExtwakeup0lvMask) != 0
}

// SetExtwakeup0lv 0: external wakeup at low level, 1: external wakeup at high level
func (r *RegisterExtwakeupconfType) SetExtwakeup0lv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtwakeupconfFieldExtwakeup0lvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtwakeupconfFieldExtwakeup0lvMask)
	}
}

const (
	RegisterExtwakeupconfFieldExtwakeup1lvShift = 31
	RegisterExtwakeupconfFieldExtwakeup1lvMask  = 0x80000000
)

// GetExtwakeup1lv 0: external wakeup at low level, 1: external wakeup at high level
func (r *RegisterExtwakeupconfType) GetExtwakeup1lv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtwakeupconfFieldExtwakeup1lvMask) != 0
}

// SetExtwakeup1lv 0: external wakeup at low level, 1: external wakeup at high level
func (r *RegisterExtwakeupconfType) SetExtwakeup1lv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtwakeupconfFieldExtwakeup1lvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtwakeupconfFieldExtwakeup1lvMask)
	}
}

// RegisterSlprejectconfType reject sleep register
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

// RegisterCpuperiodconfType conigure cpu freq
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

// GetCpuperiodsel conigure cpu freq
func (r *RegisterCpuperiodconfType) GetCpuperiodsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuperiodconfFieldCpuperiodselMask) >> RegisterCpuperiodconfFieldCpuperiodselShift)
}

// SetCpuperiodsel conigure cpu freq
func (r *RegisterCpuperiodconfType) SetCpuperiodsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuperiodconfFieldCpuperiodselMask)|(uint32(value)<<RegisterCpuperiodconfFieldCpuperiodselShift))
}

// RegisterSdioactconfType No public
type RegisterSdioactconfType uint32

func (r *RegisterSdioactconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSdioactconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSdioactconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSdioactconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSdioactconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSdioactconfFieldSdioactdnumShift = 22
	RegisterSdioactconfFieldSdioactdnumMask  = 0xffc00000
)

// GetSdioactdnum No public
func (r *RegisterSdioactconfType) GetSdioactdnum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSdioactconfFieldSdioactdnumMask) >> RegisterSdioactconfFieldSdioactdnumShift)
}

// SetSdioactdnum No public
func (r *RegisterSdioactconfType) SetSdioactdnum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdioactconfFieldSdioactdnumMask)|(uint32(value)<<RegisterSdioactconfFieldSdioactdnumShift))
}

// RegisterClkconfType configure clock register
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

// GetEfuseclkforcegating force efuse clk gating
func (r *RegisterClkconfType) GetEfuseclkforcegating() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldEfuseclkforcegatingMask) != 0
}

// SetEfuseclkforcegating force efuse clk gating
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

// GetEfuseclkforcenogating force efuse clk nogating
func (r *RegisterClkconfType) GetEfuseclkforcenogating() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldEfuseclkforcenogatingMask) != 0
}

// SetEfuseclkforcenogating force efuse clk nogating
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

// GetCk8mdivselvld used to sync reg_ck8m_div_sel bus. Clear vld before set reg_ck8m_div_sel, then set vld to actually switch the clk
func (r *RegisterClkconfType) GetCk8mdivselvld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldCk8mdivselvldMask) != 0
}

// SetCk8mdivselvld used to sync reg_ck8m_div_sel bus. Clear vld before set reg_ck8m_div_sel, then set vld to actually switch the clk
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

// GetCk8mdiv CK8M_D256_OUT divider. 00: div128, 01: div256, 10: div512, 11: div1024.
func (r *RegisterClkconfType) GetCk8mdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldCk8mdivMask) >> RegisterClkconfFieldCk8mdivShift)
}

// SetCk8mdiv CK8M_D256_OUT divider. 00: div128, 01: div256, 10: div512, 11: div1024.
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

// GetEnbck8mdiv 1: CK8M_D256_OUT is actually CK8M, 0: CK8M_D256_OUT is CK8M divided by 256
func (r *RegisterClkconfType) GetEnbck8mdiv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldEnbck8mdivMask) != 0
}

// SetEnbck8mdiv 1: CK8M_D256_OUT is actually CK8M, 0: CK8M_D256_OUT is CK8M divided by 256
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

// GetXtalglobalforcegating force global xtal gating
func (r *RegisterClkconfType) GetXtalglobalforcegating() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldXtalglobalforcegatingMask) != 0
}

// SetXtalglobalforcegating force global xtal gating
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

// GetXtalglobalforcenogating force global xtal no gating
func (r *RegisterClkconfType) GetXtalglobalforcenogating() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldXtalglobalforcenogatingMask) != 0
}

// SetXtalglobalforcenogating force global xtal no gating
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

// GetFastclkrtcsel fast_clk_rtc sel. 0: XTAL div 4, 1: CK8M
func (r *RegisterClkconfType) GetFastclkrtcsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldFastclkrtcselMask) != 0
}

// SetFastclkrtcsel fast_clk_rtc sel. 0: XTAL div 4, 1: CK8M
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

// GetAnaclkrtcsel select slow clock
func (r *RegisterClkconfType) GetAnaclkrtcsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldAnaclkrtcselMask) >> RegisterClkconfFieldAnaclkrtcselShift)
}

// SetAnaclkrtcsel select slow clock
func (r *RegisterClkconfType) SetAnaclkrtcsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldAnaclkrtcselMask)|(uint32(value)<<RegisterClkconfFieldAnaclkrtcselShift))
}

// RegisterSlowclkconfType configure slow clk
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

// GetAnaclkdivvld used to sync div bus. clear vld before set reg_rtc_ana_clk_div, then set vld to actually switch the clk
func (r *RegisterSlowclkconfType) GetAnaclkdivvld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlowclkconfFieldAnaclkdivvldMask) != 0
}

// SetAnaclkdivvld used to sync div bus. clear vld before set reg_rtc_ana_clk_div, then set vld to actually switch the clk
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

// GetAnaclkdiv rtc clk div
func (r *RegisterSlowclkconfType) GetAnaclkdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSlowclkconfFieldAnaclkdivMask) >> RegisterSlowclkconfFieldAnaclkdivShift)
}

// SetAnaclkdiv rtc clk div
func (r *RegisterSlowclkconfType) SetAnaclkdiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlowclkconfFieldAnaclkdivMask)|(uint32(value)<<RegisterSlowclkconfFieldAnaclkdivShift))
}

const (
	RegisterSlowclkconfFieldSlowclknextedgeShift = 31
	RegisterSlowclkconfFieldSlowclknextedgeMask  = 0x80000000
)

// GetSlowclknextedge No public
func (r *RegisterSlowclkconfType) GetSlowclknextedge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlowclkconfFieldSlowclknextedgeMask) != 0
}

// SetSlowclknextedge No public
func (r *RegisterSlowclkconfType) SetSlowclknextedge(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlowclkconfFieldSlowclknextedgeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlowclkconfFieldSlowclknextedgeMask)
	}
}

// RegisterSdioconfType configure flash power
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

// GetSdiodthdrv Tieh = 1 mode drive ability. Initially set to 0 to limit charge current, set to 3 after several us.
func (r *RegisterSdioconfType) GetSdiodthdrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdioconfFieldSdiodthdrvMask) >> RegisterSdioconfFieldSdiodthdrvShift)
}

// SetSdiodthdrv Tieh = 1 mode drive ability. Initially set to 0 to limit charge current, set to 3 after several us.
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

// GetSdioiniti add resistor from ldo output to ground. 0: no res, 1: 6k,2:4k,3:2k
func (r *RegisterSdioconfType) GetSdioiniti() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdioconfFieldSdioinitiMask) >> RegisterSdioconfFieldSdioinitiShift)
}

// SetSdioiniti add resistor from ldo output to ground. 0: no res, 1: 6k,2:4k,3:2k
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

// GetSdioforce 1: use SW option to control SDIO_REG, 0: use state machine
func (r *RegisterSdioconfType) GetSdioforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdioconfFieldSdioforceMask) != 0
}

// SetSdioforce 1: use SW option to control SDIO_REG, 0: use state machine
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
	RegisterSdioconfFieldReg1p8readyShift = 24
	RegisterSdioconfFieldReg1p8readyMask  = 0x1000000
)

// GetReg1p8ready read only register for REG1P8_READY
func (r *RegisterSdioconfType) GetReg1p8ready() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdioconfFieldReg1p8readyMask) != 0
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

// GetXpdsdio power on flash regulator
func (r *RegisterSdioconfType) GetXpdsdio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdioconfFieldXpdsdioMask) != 0
}

// SetXpdsdio power on flash regulator
func (r *RegisterSdioconfType) SetXpdsdio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSdioconfFieldXpdsdioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSdioconfFieldXpdsdioMask)
	}
}

// RegisterBiasconfType No public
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
	RegisterBiasconfFieldBiasbufidleShift = 10
	RegisterBiasconfFieldBiasbufidleMask  = 0x400
)

// GetBiasbufidle No public
func (r *RegisterBiasconfType) GetBiasbufidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBiasconfFieldBiasbufidleMask) != 0
}

// SetBiasbufidle No public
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

// GetBiasbufwake No public
func (r *RegisterBiasconfType) GetBiasbufwake() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBiasconfFieldBiasbufwakeMask) != 0
}

// SetBiasbufwake No public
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

// GetBiasbufdeepslp No public
func (r *RegisterBiasconfType) GetBiasbufdeepslp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBiasconfFieldBiasbufdeepslpMask) != 0
}

// SetBiasbufdeepslp No public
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

// GetBiasbufmonitor No public
func (r *RegisterBiasconfType) GetBiasbufmonitor() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBiasconfFieldBiasbufmonitorMask) != 0
}

// SetBiasbufmonitor No public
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

const (
	RegisterBiasconfFieldDbgattenwakeupShift = 26
	RegisterBiasconfFieldDbgattenwakeupMask  = 0x3c000000
)

// GetDbgattenwakeup No public
func (r *RegisterBiasconfType) GetDbgattenwakeup() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBiasconfFieldDbgattenwakeupMask) >> RegisterBiasconfFieldDbgattenwakeupShift)
}

// SetDbgattenwakeup No public
func (r *RegisterBiasconfType) SetDbgattenwakeup(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBiasconfFieldDbgattenwakeupMask)|(uint32(value)<<RegisterBiasconfFieldDbgattenwakeupShift))
}

// RegisterRtcType configure rtc regulator
type RegisterRtcType uint32

func (r *RegisterRtcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRtcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRtcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRtcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRtcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRtcFieldDigregcalenShift = 7
	RegisterRtcFieldDigregcalenMask  = 0x80
)

// GetDigregcalen enable dig regulator cali
func (r *RegisterRtcType) GetDigregcalen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcFieldDigregcalenMask) != 0
}

// SetDigregcalen enable dig regulator cali
func (r *RegisterRtcType) SetDigregcalen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtcFieldDigregcalenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtcFieldDigregcalenMask)
	}
}

const (
	RegisterRtcFieldSckdcapShift = 14
	RegisterRtcFieldSckdcapMask  = 0x3fc000
)

// GetSckdcap SCK_DCAP
func (r *RegisterRtcType) GetSckdcap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtcFieldSckdcapMask) >> RegisterRtcFieldSckdcapShift)
}

// SetSckdcap SCK_DCAP
func (r *RegisterRtcType) SetSckdcap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcFieldSckdcapMask)|(uint32(value)<<RegisterRtcFieldSckdcapShift))
}

const (
	RegisterRtcFieldDboostforcepdShift = 28
	RegisterRtcFieldDboostforcepdMask  = 0x10000000
)

// GetDboostforcepd RTC_DBOOST force power down
func (r *RegisterRtcType) GetDboostforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcFieldDboostforcepdMask) != 0
}

// SetDboostforcepd RTC_DBOOST force power down
func (r *RegisterRtcType) SetDboostforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtcFieldDboostforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtcFieldDboostforcepdMask)
	}
}

const (
	RegisterRtcFieldDboostforcepuShift = 29
	RegisterRtcFieldDboostforcepuMask  = 0x20000000
)

// GetDboostforcepu RTC_DBOOST force power up
func (r *RegisterRtcType) GetDboostforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcFieldDboostforcepuMask) != 0
}

// SetDboostforcepu RTC_DBOOST force power up
func (r *RegisterRtcType) SetDboostforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtcFieldDboostforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtcFieldDboostforcepuMask)
	}
}

const (
	RegisterRtcFieldRegulatorforcepdShift = 30
	RegisterRtcFieldRegulatorforcepdMask  = 0x40000000
)

// GetRegulatorforcepd RTC_REG force power down (for RTC_REG power down means decrease the voltage to 0.8v or lower )
func (r *RegisterRtcType) GetRegulatorforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcFieldRegulatorforcepdMask) != 0
}

// SetRegulatorforcepd RTC_REG force power down (for RTC_REG power down means decrease the voltage to 0.8v or lower )
func (r *RegisterRtcType) SetRegulatorforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtcFieldRegulatorforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtcFieldRegulatorforcepdMask)
	}
}

const (
	RegisterRtcFieldRegulatorforcepuShift = 31
	RegisterRtcFieldRegulatorforcepuMask  = 0x80000000
)

// GetRegulatorforcepu RTC_REG force power on (for RTC_REG power down means decrease the voltage to 0.8v or lower )
func (r *RegisterRtcType) GetRegulatorforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcFieldRegulatorforcepuMask) != 0
}

// SetRegulatorforcepu RTC_REG force power on (for RTC_REG power down means decrease the voltage to 0.8v or lower )
func (r *RegisterRtcType) SetRegulatorforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtcFieldRegulatorforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtcFieldRegulatorforcepuMask)
	}
}

// RegisterPwcType configure rtc power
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
	RegisterPwcFieldFastmemforcenoisoShift = 0
	RegisterPwcFieldFastmemforcenoisoMask  = 0x1
)

// GetFastmemforcenoiso Fast RTC memory force no ISO
func (r *RegisterPwcType) GetFastmemforcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldFastmemforcenoisoMask) != 0
}

// SetFastmemforcenoiso Fast RTC memory force no ISO
func (r *RegisterPwcType) SetFastmemforcenoiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwcFieldFastmemforcenoisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwcFieldFastmemforcenoisoMask)
	}
}

const (
	RegisterPwcFieldFastmemforceisoShift = 1
	RegisterPwcFieldFastmemforceisoMask  = 0x2
)

// GetFastmemforceiso Fast RTC memory force ISO
func (r *RegisterPwcType) GetFastmemforceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldFastmemforceisoMask) != 0
}

// SetFastmemforceiso Fast RTC memory force ISO
func (r *RegisterPwcType) SetFastmemforceiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwcFieldFastmemforceisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwcFieldFastmemforceisoMask)
	}
}

const (
	RegisterPwcFieldSlowmemforcenoisoShift = 2
	RegisterPwcFieldSlowmemforcenoisoMask  = 0x4
)

// GetSlowmemforcenoiso RTC memory force no ISO
func (r *RegisterPwcType) GetSlowmemforcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldSlowmemforcenoisoMask) != 0
}

// SetSlowmemforcenoiso RTC memory force no ISO
func (r *RegisterPwcType) SetSlowmemforcenoiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwcFieldSlowmemforcenoisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwcFieldSlowmemforcenoisoMask)
	}
}

const (
	RegisterPwcFieldSlowmemforceisoShift = 3
	RegisterPwcFieldSlowmemforceisoMask  = 0x8
)

// GetSlowmemforceiso RTC memory force ISO
func (r *RegisterPwcType) GetSlowmemforceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldSlowmemforceisoMask) != 0
}

// SetSlowmemforceiso RTC memory force ISO
func (r *RegisterPwcType) SetSlowmemforceiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwcFieldSlowmemforceisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwcFieldSlowmemforceisoMask)
	}
}

const (
	RegisterPwcFieldForceisoShift = 4
	RegisterPwcFieldForceisoMask  = 0x10
)

// GetForceiso rtc_peri force ISO
func (r *RegisterPwcType) GetForceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldForceisoMask) != 0
}

// SetForceiso rtc_peri force ISO
func (r *RegisterPwcType) SetForceiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwcFieldForceisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwcFieldForceisoMask)
	}
}

const (
	RegisterPwcFieldForcenoisoShift = 5
	RegisterPwcFieldForcenoisoMask  = 0x20
)

// GetForcenoiso rtc_peri force no ISO
func (r *RegisterPwcType) GetForcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldForcenoisoMask) != 0
}

// SetForcenoiso rtc_peri force no ISO
func (r *RegisterPwcType) SetForcenoiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwcFieldForcenoisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwcFieldForcenoisoMask)
	}
}

const (
	RegisterPwcFieldFastmemfolwcpuShift = 6
	RegisterPwcFieldFastmemfolwcpuMask  = 0x40
)

// GetFastmemfolwcpu 1: Fast RTC memory PD following CPU, 0: fast RTC memory PD following RTC state machine
func (r *RegisterPwcType) GetFastmemfolwcpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldFastmemfolwcpuMask) != 0
}

// SetFastmemfolwcpu 1: Fast RTC memory PD following CPU, 0: fast RTC memory PD following RTC state machine
func (r *RegisterPwcType) SetFastmemfolwcpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwcFieldFastmemfolwcpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwcFieldFastmemfolwcpuMask)
	}
}

const (
	RegisterPwcFieldFastmemforcelpdShift = 7
	RegisterPwcFieldFastmemforcelpdMask  = 0x80
)

// GetFastmemforcelpd Fast RTC memory force PD
func (r *RegisterPwcType) GetFastmemforcelpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldFastmemforcelpdMask) != 0
}

// SetFastmemforcelpd Fast RTC memory force PD
func (r *RegisterPwcType) SetFastmemforcelpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwcFieldFastmemforcelpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwcFieldFastmemforcelpdMask)
	}
}

const (
	RegisterPwcFieldFastmemforcelpuShift = 8
	RegisterPwcFieldFastmemforcelpuMask  = 0x100
)

// GetFastmemforcelpu Fast RTC memory force no PD
func (r *RegisterPwcType) GetFastmemforcelpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldFastmemforcelpuMask) != 0
}

// SetFastmemforcelpu Fast RTC memory force no PD
func (r *RegisterPwcType) SetFastmemforcelpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwcFieldFastmemforcelpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwcFieldFastmemforcelpuMask)
	}
}

const (
	RegisterPwcFieldSlowmemfolwcpuShift = 9
	RegisterPwcFieldSlowmemfolwcpuMask  = 0x200
)

// GetSlowmemfolwcpu 1: RTC memory PD following CPU, 0: RTC memory PD following RTC state machine
func (r *RegisterPwcType) GetSlowmemfolwcpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldSlowmemfolwcpuMask) != 0
}

// SetSlowmemfolwcpu 1: RTC memory PD following CPU, 0: RTC memory PD following RTC state machine
func (r *RegisterPwcType) SetSlowmemfolwcpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwcFieldSlowmemfolwcpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwcFieldSlowmemfolwcpuMask)
	}
}

const (
	RegisterPwcFieldSlowmemforcelpdShift = 10
	RegisterPwcFieldSlowmemforcelpdMask  = 0x400
)

// GetSlowmemforcelpd RTC memory force PD
func (r *RegisterPwcType) GetSlowmemforcelpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldSlowmemforcelpdMask) != 0
}

// SetSlowmemforcelpd RTC memory force PD
func (r *RegisterPwcType) SetSlowmemforcelpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwcFieldSlowmemforcelpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwcFieldSlowmemforcelpdMask)
	}
}

const (
	RegisterPwcFieldSlowmemforcelpuShift = 11
	RegisterPwcFieldSlowmemforcelpuMask  = 0x800
)

// GetSlowmemforcelpu RTC memory force no PD
func (r *RegisterPwcType) GetSlowmemforcelpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldSlowmemforcelpuMask) != 0
}

// SetSlowmemforcelpu RTC memory force no PD
func (r *RegisterPwcType) SetSlowmemforcelpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwcFieldSlowmemforcelpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwcFieldSlowmemforcelpuMask)
	}
}

const (
	RegisterPwcFieldForcepdShift = 18
	RegisterPwcFieldForcepdMask  = 0x40000
)

// GetForcepd rtc_peri force power down
func (r *RegisterPwcType) GetForcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldForcepdMask) != 0
}

// SetForcepd rtc_peri force power down
func (r *RegisterPwcType) SetForcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwcFieldForcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwcFieldForcepdMask)
	}
}

const (
	RegisterPwcFieldForcepuShift = 19
	RegisterPwcFieldForcepuMask  = 0x80000
)

// GetForcepu rtc_peri force power up
func (r *RegisterPwcType) GetForcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldForcepuMask) != 0
}

// SetForcepu rtc_peri force power up
func (r *RegisterPwcType) SetForcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwcFieldForcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwcFieldForcepuMask)
	}
}

const (
	RegisterPwcFieldPdenShift = 20
	RegisterPwcFieldPdenMask  = 0x100000
)

// GetPden enable power down rtc_peri in sleep
func (r *RegisterPwcType) GetPden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldPdenMask) != 0
}

// SetPden enable power down rtc_peri in sleep
func (r *RegisterPwcType) SetPden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwcFieldPdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwcFieldPdenMask)
	}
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

// RegisterRegulatordrvctrlType No public
type RegisterRegulatordrvctrlType uint32

func (r *RegisterRegulatordrvctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegulatordrvctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegulatordrvctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegulatordrvctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegulatordrvctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegulatordrvctrlFieldRegulatordrvbmonitorShift = 0
	RegisterRegulatordrvctrlFieldRegulatordrvbmonitorMask  = 0x3f
)

// GetRegulatordrvbmonitor No public
func (r *RegisterRegulatordrvctrlType) GetRegulatordrvbmonitor() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRegulatordrvctrlFieldRegulatordrvbmonitorMask) >> RegisterRegulatordrvctrlFieldRegulatordrvbmonitorShift)
}

// SetRegulatordrvbmonitor No public
func (r *RegisterRegulatordrvctrlType) SetRegulatordrvbmonitor(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegulatordrvctrlFieldRegulatordrvbmonitorMask)|(uint32(value)<<RegisterRegulatordrvctrlFieldRegulatordrvbmonitorShift))
}

const (
	RegisterRegulatordrvctrlFieldRegulatordrvbslpShift = 6
	RegisterRegulatordrvctrlFieldRegulatordrvbslpMask  = 0xfc0
)

// GetRegulatordrvbslp No public
func (r *RegisterRegulatordrvctrlType) GetRegulatordrvbslp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRegulatordrvctrlFieldRegulatordrvbslpMask) >> RegisterRegulatordrvctrlFieldRegulatordrvbslpShift)
}

// SetRegulatordrvbslp No public
func (r *RegisterRegulatordrvctrlType) SetRegulatordrvbslp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegulatordrvctrlFieldRegulatordrvbslpMask)|(uint32(value)<<RegisterRegulatordrvctrlFieldRegulatordrvbslpShift))
}

const (
	RegisterRegulatordrvctrlFieldDgvdddrvbslpShift = 12
	RegisterRegulatordrvctrlFieldDgvdddrvbslpMask  = 0xff000
)

// GetDgvdddrvbslp No public
func (r *RegisterRegulatordrvctrlType) GetDgvdddrvbslp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRegulatordrvctrlFieldDgvdddrvbslpMask) >> RegisterRegulatordrvctrlFieldDgvdddrvbslpShift)
}

// SetDgvdddrvbslp No public
func (r *RegisterRegulatordrvctrlType) SetDgvdddrvbslp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegulatordrvctrlFieldDgvdddrvbslpMask)|(uint32(value)<<RegisterRegulatordrvctrlFieldDgvdddrvbslpShift))
}

const (
	RegisterRegulatordrvctrlFieldDgvdddrvbmonitorShift = 20
	RegisterRegulatordrvctrlFieldDgvdddrvbmonitorMask  = 0xff00000
)

// GetDgvdddrvbmonitor No public
func (r *RegisterRegulatordrvctrlType) GetDgvdddrvbmonitor() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRegulatordrvctrlFieldDgvdddrvbmonitorMask) >> RegisterRegulatordrvctrlFieldDgvdddrvbmonitorShift)
}

// SetDgvdddrvbmonitor No public
func (r *RegisterRegulatordrvctrlType) SetDgvdddrvbmonitor(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegulatordrvctrlFieldDgvdddrvbmonitorMask)|(uint32(value)<<RegisterRegulatordrvctrlFieldDgvdddrvbmonitorShift))
}

// RegisterDigpwcType configure digital power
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

// GetLslpmemforcepu memories in digital core force no PD in sleep
func (r *RegisterDigpwcType) GetLslpmemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldLslpmemforcepuMask) != 0
}

// SetLslpmemforcepu memories in digital core force no PD in sleep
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

// GetBtforcepd internal SRAM 2 force power down
func (r *RegisterDigpwcType) GetBtforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldBtforcepdMask) != 0
}

// SetBtforcepd internal SRAM 2 force power down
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

// GetBtforcepu internal SRAM 2 force power up
func (r *RegisterDigpwcType) GetBtforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldBtforcepuMask) != 0
}

// SetBtforcepu internal SRAM 2 force power up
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

// GetDgperiforcepd internal SRAM 3 force power down
func (r *RegisterDigpwcType) GetDgperiforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldDgperiforcepdMask) != 0
}

// SetDgperiforcepd internal SRAM 3 force power down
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

// GetDgperiforcepu internal SRAM 3 force power up
func (r *RegisterDigpwcType) GetDgperiforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldDgperiforcepuMask) != 0
}

// SetDgperiforcepu internal SRAM 3 force power up
func (r *RegisterDigpwcType) SetDgperiforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldDgperiforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldDgperiforcepuMask)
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

// GetCputopforcepd digital dcdc force power down
func (r *RegisterDigpwcType) GetCputopforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldCputopforcepdMask) != 0
}

// SetCputopforcepd digital dcdc force power down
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

// GetCputopforcepu digital dcdc force power up
func (r *RegisterDigpwcType) GetCputopforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldCputopforcepuMask) != 0
}

// SetCputopforcepu digital dcdc force power up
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

// GetBtpden enable power down internal SRAM 2 in sleep
func (r *RegisterDigpwcType) GetBtpden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldBtpdenMask) != 0
}

// SetBtpden enable power down internal SRAM 2 in sleep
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

// GetDgperipden enable power down internal SRAM 3 in sleep
func (r *RegisterDigpwcType) GetDgperipden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldDgperipdenMask) != 0
}

// SetDgperipden enable power down internal SRAM 3 in sleep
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

// GetCputoppden enable power down internal SRAM 4 in sleep
func (r *RegisterDigpwcType) GetCputoppden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldCputoppdenMask) != 0
}

// SetCputoppden enable power down internal SRAM 4 in sleep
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

// GetDgwrappden enable power down all digital logic
func (r *RegisterDigpwcType) GetDgwrappden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldDgwrappdenMask) != 0
}

// SetDgwrappden enable power down all digital logic
func (r *RegisterDigpwcType) SetDgwrappden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldDgwrappdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldDgwrappdenMask)
	}
}

// RegisterDigisoType congigure digital power isolation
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

// GetForceoff No public
func (r *RegisterDigisoType) GetForceoff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldForceoffMask) != 0
}

// SetForceoff No public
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

// GetForceon No public
func (r *RegisterDigisoType) GetForceon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldForceonMask) != 0
}

// SetForceon No public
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

// GetBtforceiso internal SRAM 2 force ISO
func (r *RegisterDigisoType) GetBtforceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldBtforceisoMask) != 0
}

// SetBtforceiso internal SRAM 2 force ISO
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

// GetBtforcenoiso internal SRAM 2 force no ISO
func (r *RegisterDigisoType) GetBtforcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldBtforcenoisoMask) != 0
}

// SetBtforcenoiso internal SRAM 2 force no ISO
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

// GetDgperiforceiso internal SRAM 3 force ISO
func (r *RegisterDigisoType) GetDgperiforceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldDgperiforceisoMask) != 0
}

// SetDgperiforceiso internal SRAM 3 force ISO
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

// GetDgperiforcenoiso internal SRAM 3 force no ISO
func (r *RegisterDigisoType) GetDgperiforcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldDgperiforcenoisoMask) != 0
}

// SetDgperiforcenoiso internal SRAM 3 force no ISO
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

// GetCputopforceiso internal SRAM 4 force ISO
func (r *RegisterDigisoType) GetCputopforceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldCputopforceisoMask) != 0
}

// SetCputopforceiso internal SRAM 4 force ISO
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

// GetCputopforcenoiso internal SRAM 4 force no ISO
func (r *RegisterDigisoType) GetCputopforcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldCputopforcenoisoMask) != 0
}

// SetCputopforcenoiso internal SRAM 4 force no ISO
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

// GetDgwrapforcenoiso digita core force no ISO
func (r *RegisterDigisoType) GetDgwrapforcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldDgwrapforcenoisoMask) != 0
}

// SetDgwrapforcenoiso digita core force no ISO
func (r *RegisterDigisoType) SetDgwrapforcenoiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldDgwrapforcenoisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldDgwrapforcenoisoMask)
	}
}

// RegisterWdtconfig0Type configure rtc watch dog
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

// GetWdtstg3 1: interrupt stage en 2: CPU reset stage en 3: system reset stage en 4: RTC reset stage en
func (r *RegisterWdtconfig0Type) GetWdtstg3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtstg3Mask) >> RegisterWdtconfig0FieldWdtstg3Shift)
}

// SetWdtstg3 1: interrupt stage en 2: CPU reset stage en 3: system reset stage en 4: RTC reset stage en
func (r *RegisterWdtconfig0Type) SetWdtstg3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtstg3Mask)|(uint32(value)<<RegisterWdtconfig0FieldWdtstg3Shift))
}

const (
	RegisterWdtconfig0FieldWdtstg2Shift = 22
	RegisterWdtconfig0FieldWdtstg2Mask  = 0x1c00000
)

// GetWdtstg2 1: interrupt stage en 2: CPU reset stage en 3: system reset stage en 4: RTC reset stage en
func (r *RegisterWdtconfig0Type) GetWdtstg2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtstg2Mask) >> RegisterWdtconfig0FieldWdtstg2Shift)
}

// SetWdtstg2 1: interrupt stage en 2: CPU reset stage en 3: system reset stage en 4: RTC reset stage en
func (r *RegisterWdtconfig0Type) SetWdtstg2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtstg2Mask)|(uint32(value)<<RegisterWdtconfig0FieldWdtstg2Shift))
}

const (
	RegisterWdtconfig0FieldWdtstg1Shift = 25
	RegisterWdtconfig0FieldWdtstg1Mask  = 0xe000000
)

// GetWdtstg1 1: interrupt stage en 2: CPU reset stage en 3: system reset stage en 4: RTC reset stage en
func (r *RegisterWdtconfig0Type) GetWdtstg1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtstg1Mask) >> RegisterWdtconfig0FieldWdtstg1Shift)
}

// SetWdtstg1 1: interrupt stage en 2: CPU reset stage en 3: system reset stage en 4: RTC reset stage en
func (r *RegisterWdtconfig0Type) SetWdtstg1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtstg1Mask)|(uint32(value)<<RegisterWdtconfig0FieldWdtstg1Shift))
}

const (
	RegisterWdtconfig0FieldWdtstg0Shift = 28
	RegisterWdtconfig0FieldWdtstg0Mask  = 0x70000000
)

// GetWdtstg0 1: interrupt stage en 2: CPU reset stage en 3: system reset stage en 4: RTC reset stage en
func (r *RegisterWdtconfig0Type) GetWdtstg0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtstg0Mask) >> RegisterWdtconfig0FieldWdtstg0Shift)
}

// SetWdtstg0 1: interrupt stage en 2: CPU reset stage en 3: system reset stage en 4: RTC reset stage en
func (r *RegisterWdtconfig0Type) SetWdtstg0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtstg0Mask)|(uint32(value)<<RegisterWdtconfig0FieldWdtstg0Shift))
}

const (
	RegisterWdtconfig0FieldWdtenShift = 31
	RegisterWdtconfig0FieldWdtenMask  = 0x80000000
)

// GetWdten enable rtc watch dog
func (r *RegisterWdtconfig0Type) GetWdten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtenMask) != 0
}

// SetWdten enable rtc watch dog
func (r *RegisterWdtconfig0Type) SetWdten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdtconfig0FieldWdtenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtenMask)
	}
}

// RegisterWdtconfig1Type stage0 hold time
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

// GetWdtstg0hold stage0 hold time
func (r *RegisterWdtconfig1Type) GetWdtstg0hold() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig1FieldWdtstg0holdMask) >> RegisterWdtconfig1FieldWdtstg0holdShift)
}

// SetWdtstg0hold stage0 hold time
func (r *RegisterWdtconfig1Type) SetWdtstg0hold(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig1FieldWdtstg0holdMask)|(uint32(value)<<RegisterWdtconfig1FieldWdtstg0holdShift))
}

// RegisterWdtconfig2Type stage1 hold time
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

// GetWdtstg1hold stage1 hold time
func (r *RegisterWdtconfig2Type) GetWdtstg1hold() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig2FieldWdtstg1holdMask) >> RegisterWdtconfig2FieldWdtstg1holdShift)
}

// SetWdtstg1hold stage1 hold time
func (r *RegisterWdtconfig2Type) SetWdtstg1hold(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig2FieldWdtstg1holdMask)|(uint32(value)<<RegisterWdtconfig2FieldWdtstg1holdShift))
}

// RegisterWdtconfig3Type stage2 hold time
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

// GetWdtstg2hold stage2 hold time
func (r *RegisterWdtconfig3Type) GetWdtstg2hold() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig3FieldWdtstg2holdMask) >> RegisterWdtconfig3FieldWdtstg2holdShift)
}

// SetWdtstg2hold stage2 hold time
func (r *RegisterWdtconfig3Type) SetWdtstg2hold(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig3FieldWdtstg2holdMask)|(uint32(value)<<RegisterWdtconfig3FieldWdtstg2holdShift))
}

// RegisterWdtconfig4Type stage3 hold time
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

// GetWdtstg3hold stage3 hold time
func (r *RegisterWdtconfig4Type) GetWdtstg3hold() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig4FieldWdtstg3holdMask) >> RegisterWdtconfig4FieldWdtstg3holdShift)
}

// SetWdtstg3hold stage3 hold time
func (r *RegisterWdtconfig4Type) SetWdtstg3hold(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig4FieldWdtstg3holdMask)|(uint32(value)<<RegisterWdtconfig4FieldWdtstg3holdShift))
}

// RegisterWdtfeedType rtc wdt feed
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

// SetWdtfeed rtc wdt feed
func (r *RegisterWdtfeedType) SetWdtfeed(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdtfeedFieldWdtfeedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdtfeedFieldWdtfeedMask)
	}
}

// RegisterWdtwprotectType configure rtc watch dog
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

// GetWdtwkey rtc watch dog key
func (r *RegisterWdtwprotectType) GetWdtwkey() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtwprotectFieldWdtwkeyMask) >> RegisterWdtwprotectFieldWdtwkeyShift)
}

// SetWdtwkey rtc watch dog key
func (r *RegisterWdtwprotectType) SetWdtwkey(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtwprotectFieldWdtwkeyMask)|(uint32(value)<<RegisterWdtwprotectFieldWdtwkeyShift))
}

// RegisterSwdconfType congfigure super watch dog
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

// GetSwdbypassrst bypass super watch dog reset
func (r *RegisterSwdconfType) GetSwdbypassrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwdconfFieldSwdbypassrstMask) != 0
}

// SetSwdbypassrst bypass super watch dog reset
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

// RegisterSwdwprotectType super watch dog key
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

// GetSwdwkey super watch dog key
func (r *RegisterSwdwprotectType) GetSwdwkey() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSwdwprotectFieldSwdwkeyMask) >> RegisterSwdwprotectFieldSwdwkeyShift)
}

// SetSwdwkey super watch dog key
func (r *RegisterSwdwprotectType) SetSwdwkey(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwdwprotectFieldSwdwkeyMask)|(uint32(value)<<RegisterSwdwprotectFieldSwdwkeyShift))
}

// RegisterSwcpustallType configure cpu stall by sw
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

// GetSwstallappcpuc1 {reg_sw_stall_appcpu_c1[5:0], reg_sw_stall_appcpu_c0[1:0]} == 0x86 will stall APP CPU
func (r *RegisterSwcpustallType) GetSwstallappcpuc1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSwcpustallFieldSwstallappcpuc1Mask) >> RegisterSwcpustallFieldSwstallappcpuc1Shift)
}

// SetSwstallappcpuc1 {reg_sw_stall_appcpu_c1[5:0], reg_sw_stall_appcpu_c0[1:0]} == 0x86 will stall APP CPU
func (r *RegisterSwcpustallType) SetSwstallappcpuc1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwcpustallFieldSwstallappcpuc1Mask)|(uint32(value)<<RegisterSwcpustallFieldSwstallappcpuc1Shift))
}

const (
	RegisterSwcpustallFieldSwstallprocpuc1Shift = 26
	RegisterSwcpustallFieldSwstallprocpuc1Mask  = 0xfc000000
)

// GetSwstallprocpuc1 {reg_sw_stall_appcpu_c1[5:0], reg_sw_stall_appcpu_c0[1:0]} == 0x86 will stall APP CPU
func (r *RegisterSwcpustallType) GetSwstallprocpuc1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSwcpustallFieldSwstallprocpuc1Mask) >> RegisterSwcpustallFieldSwstallprocpuc1Shift)
}

// SetSwstallprocpuc1 {reg_sw_stall_appcpu_c1[5:0], reg_sw_stall_appcpu_c0[1:0]} == 0x86 will stall APP CPU
func (r *RegisterSwcpustallType) SetSwstallprocpuc1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwcpustallFieldSwstallprocpuc1Mask)|(uint32(value)<<RegisterSwcpustallFieldSwstallprocpuc1Shift))
}

// RegisterStore4Type reserved register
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

// RegisterStore5Type reserved register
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

// RegisterStore6Type reserved register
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

// RegisterStore7Type reserved register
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

// RegisterLowpowerstType reserved register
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

// RegisterDiag0Type No public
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

// GetLowpowerdiag1 No public
func (r *RegisterDiag0Type) GetLowpowerdiag1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDiag0FieldLowpowerdiag1Mask) >> RegisterDiag0FieldLowpowerdiag1Shift)
}

// RegisterPadholdType rtc pad hold configure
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
	RegisterPadholdFieldTouchpad0holdShift = 0
	RegisterPadholdFieldTouchpad0holdMask  = 0x1
)

// GetTouchpad0hold hold rtc pad0
func (r *RegisterPadholdType) GetTouchpad0hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldTouchpad0holdMask) != 0
}

// SetTouchpad0hold hold rtc pad0
func (r *RegisterPadholdType) SetTouchpad0hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadholdFieldTouchpad0holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadholdFieldTouchpad0holdMask)
	}
}

const (
	RegisterPadholdFieldTouchpad1holdShift = 1
	RegisterPadholdFieldTouchpad1holdMask  = 0x2
)

// GetTouchpad1hold hold rtc pad-1
func (r *RegisterPadholdType) GetTouchpad1hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldTouchpad1holdMask) != 0
}

// SetTouchpad1hold hold rtc pad-1
func (r *RegisterPadholdType) SetTouchpad1hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadholdFieldTouchpad1holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadholdFieldTouchpad1holdMask)
	}
}

const (
	RegisterPadholdFieldTouchpad2holdShift = 2
	RegisterPadholdFieldTouchpad2holdMask  = 0x4
)

// GetTouchpad2hold hold rtc pad-2
func (r *RegisterPadholdType) GetTouchpad2hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldTouchpad2holdMask) != 0
}

// SetTouchpad2hold hold rtc pad-2
func (r *RegisterPadholdType) SetTouchpad2hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadholdFieldTouchpad2holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadholdFieldTouchpad2holdMask)
	}
}

const (
	RegisterPadholdFieldTouchpad3holdShift = 3
	RegisterPadholdFieldTouchpad3holdMask  = 0x8
)

// GetTouchpad3hold hold rtc pad-3
func (r *RegisterPadholdType) GetTouchpad3hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldTouchpad3holdMask) != 0
}

// SetTouchpad3hold hold rtc pad-3
func (r *RegisterPadholdType) SetTouchpad3hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadholdFieldTouchpad3holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadholdFieldTouchpad3holdMask)
	}
}

const (
	RegisterPadholdFieldTouchpad4holdShift = 4
	RegisterPadholdFieldTouchpad4holdMask  = 0x10
)

// GetTouchpad4hold hold rtc pad-4
func (r *RegisterPadholdType) GetTouchpad4hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldTouchpad4holdMask) != 0
}

// SetTouchpad4hold hold rtc pad-4
func (r *RegisterPadholdType) SetTouchpad4hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadholdFieldTouchpad4holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadholdFieldTouchpad4holdMask)
	}
}

const (
	RegisterPadholdFieldTouchpad5holdShift = 5
	RegisterPadholdFieldTouchpad5holdMask  = 0x20
)

// GetTouchpad5hold hold rtc pad-5
func (r *RegisterPadholdType) GetTouchpad5hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldTouchpad5holdMask) != 0
}

// SetTouchpad5hold hold rtc pad-5
func (r *RegisterPadholdType) SetTouchpad5hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadholdFieldTouchpad5holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadholdFieldTouchpad5holdMask)
	}
}

const (
	RegisterPadholdFieldTouchpad6holdShift = 6
	RegisterPadholdFieldTouchpad6holdMask  = 0x40
)

// GetTouchpad6hold hold rtc pad-6
func (r *RegisterPadholdType) GetTouchpad6hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldTouchpad6holdMask) != 0
}

// SetTouchpad6hold hold rtc pad-6
func (r *RegisterPadholdType) SetTouchpad6hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadholdFieldTouchpad6holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadholdFieldTouchpad6holdMask)
	}
}

const (
	RegisterPadholdFieldTouchpad7holdShift = 7
	RegisterPadholdFieldTouchpad7holdMask  = 0x80
)

// GetTouchpad7hold hold rtc pad-7
func (r *RegisterPadholdType) GetTouchpad7hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldTouchpad7holdMask) != 0
}

// SetTouchpad7hold hold rtc pad-7
func (r *RegisterPadholdType) SetTouchpad7hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadholdFieldTouchpad7holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadholdFieldTouchpad7holdMask)
	}
}

const (
	RegisterPadholdFieldTouchpad8holdShift = 8
	RegisterPadholdFieldTouchpad8holdMask  = 0x100
)

// GetTouchpad8hold hold rtc pad-8
func (r *RegisterPadholdType) GetTouchpad8hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldTouchpad8holdMask) != 0
}

// SetTouchpad8hold hold rtc pad-8
func (r *RegisterPadholdType) SetTouchpad8hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadholdFieldTouchpad8holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadholdFieldTouchpad8holdMask)
	}
}

const (
	RegisterPadholdFieldTouchpad9holdShift = 9
	RegisterPadholdFieldTouchpad9holdMask  = 0x200
)

// GetTouchpad9hold hold rtc pad-9
func (r *RegisterPadholdType) GetTouchpad9hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldTouchpad9holdMask) != 0
}

// SetTouchpad9hold hold rtc pad-9
func (r *RegisterPadholdType) SetTouchpad9hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadholdFieldTouchpad9holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadholdFieldTouchpad9holdMask)
	}
}

const (
	RegisterPadholdFieldTouchpad10holdShift = 10
	RegisterPadholdFieldTouchpad10holdMask  = 0x400
)

// GetTouchpad10hold hold rtc pad-10
func (r *RegisterPadholdType) GetTouchpad10hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldTouchpad10holdMask) != 0
}

// SetTouchpad10hold hold rtc pad-10
func (r *RegisterPadholdType) SetTouchpad10hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadholdFieldTouchpad10holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadholdFieldTouchpad10holdMask)
	}
}

const (
	RegisterPadholdFieldTouchpad11holdShift = 11
	RegisterPadholdFieldTouchpad11holdMask  = 0x800
)

// GetTouchpad11hold hold rtc pad-11
func (r *RegisterPadholdType) GetTouchpad11hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldTouchpad11holdMask) != 0
}

// SetTouchpad11hold hold rtc pad-11
func (r *RegisterPadholdType) SetTouchpad11hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadholdFieldTouchpad11holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadholdFieldTouchpad11holdMask)
	}
}

const (
	RegisterPadholdFieldTouchpad12holdShift = 12
	RegisterPadholdFieldTouchpad12holdMask  = 0x1000
)

// GetTouchpad12hold hold rtc pad-12
func (r *RegisterPadholdType) GetTouchpad12hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldTouchpad12holdMask) != 0
}

// SetTouchpad12hold hold rtc pad-12
func (r *RegisterPadholdType) SetTouchpad12hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadholdFieldTouchpad12holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadholdFieldTouchpad12holdMask)
	}
}

const (
	RegisterPadholdFieldTouchpad13holdShift = 13
	RegisterPadholdFieldTouchpad13holdMask  = 0x2000
)

// GetTouchpad13hold hold rtc pad-13
func (r *RegisterPadholdType) GetTouchpad13hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldTouchpad13holdMask) != 0
}

// SetTouchpad13hold hold rtc pad-13
func (r *RegisterPadholdType) SetTouchpad13hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadholdFieldTouchpad13holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadholdFieldTouchpad13holdMask)
	}
}

const (
	RegisterPadholdFieldTouchpad14holdShift = 14
	RegisterPadholdFieldTouchpad14holdMask  = 0x4000
)

// GetTouchpad14hold hold rtc pad-14
func (r *RegisterPadholdType) GetTouchpad14hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldTouchpad14holdMask) != 0
}

// SetTouchpad14hold hold rtc pad-14
func (r *RegisterPadholdType) SetTouchpad14hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadholdFieldTouchpad14holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadholdFieldTouchpad14holdMask)
	}
}

const (
	RegisterPadholdFieldX32pholdShift = 15
	RegisterPadholdFieldX32pholdMask  = 0x8000
)

// GetX32phold hold rtc pad-15
func (r *RegisterPadholdType) GetX32phold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldX32pholdMask) != 0
}

// SetX32phold hold rtc pad-15
func (r *RegisterPadholdType) SetX32phold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadholdFieldX32pholdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadholdFieldX32pholdMask)
	}
}

const (
	RegisterPadholdFieldX32nholdShift = 16
	RegisterPadholdFieldX32nholdMask  = 0x10000
)

// GetX32nhold hold rtc pad-16
func (r *RegisterPadholdType) GetX32nhold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldX32nholdMask) != 0
}

// SetX32nhold hold rtc pad-16
func (r *RegisterPadholdType) SetX32nhold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadholdFieldX32nholdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadholdFieldX32nholdMask)
	}
}

const (
	RegisterPadholdFieldPdac1holdShift = 17
	RegisterPadholdFieldPdac1holdMask  = 0x20000
)

// GetPdac1hold hold rtc pad-17
func (r *RegisterPadholdType) GetPdac1hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldPdac1holdMask) != 0
}

// SetPdac1hold hold rtc pad-17
func (r *RegisterPadholdType) SetPdac1hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadholdFieldPdac1holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadholdFieldPdac1holdMask)
	}
}

const (
	RegisterPadholdFieldPdac2holdShift = 18
	RegisterPadholdFieldPdac2holdMask  = 0x40000
)

// GetPdac2hold hold rtc pad-18
func (r *RegisterPadholdType) GetPdac2hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldPdac2holdMask) != 0
}

// SetPdac2hold hold rtc pad-18
func (r *RegisterPadholdType) SetPdac2hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadholdFieldPdac2holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadholdFieldPdac2holdMask)
	}
}

const (
	RegisterPadholdFieldPad19holdShift = 19
	RegisterPadholdFieldPad19holdMask  = 0x80000
)

// GetPad19hold hold rtc pad-19
func (r *RegisterPadholdType) GetPad19hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldPad19holdMask) != 0
}

// SetPad19hold hold rtc pad-19
func (r *RegisterPadholdType) SetPad19hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadholdFieldPad19holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadholdFieldPad19holdMask)
	}
}

const (
	RegisterPadholdFieldPad20holdShift = 20
	RegisterPadholdFieldPad20holdMask  = 0x100000
)

// GetPad20hold hold rtc pad-20
func (r *RegisterPadholdType) GetPad20hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldPad20holdMask) != 0
}

// SetPad20hold hold rtc pad-20
func (r *RegisterPadholdType) SetPad20hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadholdFieldPad20holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadholdFieldPad20holdMask)
	}
}

const (
	RegisterPadholdFieldPad21holdShift = 21
	RegisterPadholdFieldPad21holdMask  = 0x200000
)

// GetPad21hold hold rtc pad-21
func (r *RegisterPadholdType) GetPad21hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldPad21holdMask) != 0
}

// SetPad21hold hold rtc pad-21
func (r *RegisterPadholdType) SetPad21hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadholdFieldPad21holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadholdFieldPad21holdMask)
	}
}

// RegisterDigpadholdType configure digtal pad hold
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

// GetDigpadhold configure digtal pad hold
func (r *RegisterDigpadholdType) GetDigpadhold() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDigpadholdFieldDigpadholdMask) >> RegisterDigpadholdFieldDigpadholdShift)
}

// SetDigpadhold configure digtal pad hold
func (r *RegisterDigpadholdType) SetDigpadhold(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDigpadholdFieldDigpadholdMask)|(uint32(value)<<RegisterDigpadholdFieldDigpadholdShift))
}

// RegisterExtwakeup1Type configure ext1 wakeup
type RegisterExtwakeup1Type uint32

func (r *RegisterExtwakeup1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterExtwakeup1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterExtwakeup1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterExtwakeup1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterExtwakeup1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterExtwakeup1FieldExtwakeup1selShift = 0
	RegisterExtwakeup1FieldExtwakeup1selMask  = 0x3fffff
)

// GetExtwakeup1sel Bitmap to select RTC pads for ext wakeup1
func (r *RegisterExtwakeup1Type) GetExtwakeup1sel() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterExtwakeup1FieldExtwakeup1selMask) >> RegisterExtwakeup1FieldExtwakeup1selShift)
}

// SetExtwakeup1sel Bitmap to select RTC pads for ext wakeup1
func (r *RegisterExtwakeup1Type) SetExtwakeup1sel(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExtwakeup1FieldExtwakeup1selMask)|(uint32(value)<<RegisterExtwakeup1FieldExtwakeup1selShift))
}

const (
	RegisterExtwakeup1FieldExtwakeup1statusclrShift = 22
	RegisterExtwakeup1FieldExtwakeup1statusclrMask  = 0x400000
)

// SetExtwakeup1statusclr clear ext wakeup1 status
func (r *RegisterExtwakeup1Type) SetExtwakeup1statusclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtwakeup1FieldExtwakeup1statusclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtwakeup1FieldExtwakeup1statusclrMask)
	}
}

// RegisterExtwakeup1statusType check ext wakeup1 status
type RegisterExtwakeup1statusType uint32

func (r *RegisterExtwakeup1statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterExtwakeup1statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterExtwakeup1statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterExtwakeup1statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterExtwakeup1statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterExtwakeup1statusFieldExtwakeup1statusShift = 0
	RegisterExtwakeup1statusFieldExtwakeup1statusMask  = 0x3fffff
)

// GetExtwakeup1status ext wakeup1 status
func (r *RegisterExtwakeup1statusType) GetExtwakeup1status() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterExtwakeup1statusFieldExtwakeup1statusMask) >> RegisterExtwakeup1statusFieldExtwakeup1statusShift)
}

// RegisterBrownoutType congfigure brownout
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

// GetBrownoutrstsel 1: 4-pos reset, 0: sys_reset
func (r *RegisterBrownoutType) GetBrownoutrstsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldBrownoutrstselMask) != 0
}

// SetBrownoutrstsel 1: 4-pos reset, 0: sys_reset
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

// GetBrownoutanarsten enable brown out reset en
func (r *RegisterBrownoutType) GetBrownoutanarsten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldBrownoutanarstenMask) != 0
}

// SetBrownoutanarsten enable brown out reset en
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

// GetDet get brown out detect
func (r *RegisterBrownoutType) GetDet() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldDetMask) != 0
}

// RegisterTimelow1Type RTC timer low 32 bits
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

// RegisterTimehigh1Type RTC timer high 16 bits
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

// RegisterXtal32kclkfactorType xtal 32k watch dog backup clock factor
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

// RegisterXtal32kconfType configure xtal32k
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

// GetXtal32kwdttimeout If no clock detected for this amount of time 32k is regarded as dead
func (r *RegisterXtal32kconfType) GetXtal32kwdttimeout() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kconfFieldXtal32kwdttimeoutMask) >> RegisterXtal32kconfFieldXtal32kwdttimeoutShift)
}

// SetXtal32kwdttimeout If no clock detected for this amount of time 32k is regarded as dead
func (r *RegisterXtal32kconfType) SetXtal32kwdttimeout(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kconfFieldXtal32kwdttimeoutMask)|(uint32(value)<<RegisterXtal32kconfFieldXtal32kwdttimeoutShift))
}

const (
	RegisterXtal32kconfFieldXtal32kstablethresShift = 28
	RegisterXtal32kconfFieldXtal32kstablethresMask  = 0xf0000000
)

// GetXtal32kstablethres if restarted xtal32k period is smaller than this, it is regarded as stable
func (r *RegisterXtal32kconfType) GetXtal32kstablethres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kconfFieldXtal32kstablethresMask) >> RegisterXtal32kconfFieldXtal32kstablethresShift)
}

// SetXtal32kstablethres if restarted xtal32k period is smaller than this, it is regarded as stable
func (r *RegisterXtal32kconfType) SetXtal32kstablethres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kconfFieldXtal32kstablethresMask)|(uint32(value)<<RegisterXtal32kconfFieldXtal32kstablethresShift))
}

// RegisterUlpcptimerType configure ulp
type RegisterUlpcptimerType uint32

func (r *RegisterUlpcptimerType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUlpcptimerType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUlpcptimerType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUlpcptimerType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUlpcptimerType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUlpcptimerFieldUlpcppcinitShift = 0
	RegisterUlpcptimerFieldUlpcppcinitMask  = 0x7ff
)

// GetUlpcppcinit ULP-coprocessor PC initial address
func (r *RegisterUlpcptimerType) GetUlpcppcinit() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterUlpcptimerFieldUlpcppcinitMask) >> RegisterUlpcptimerFieldUlpcppcinitShift)
}

// SetUlpcppcinit ULP-coprocessor PC initial address
func (r *RegisterUlpcptimerType) SetUlpcppcinit(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUlpcptimerFieldUlpcppcinitMask)|(uint32(value)<<RegisterUlpcptimerFieldUlpcppcinitShift))
}

const (
	RegisterUlpcptimerFieldUlpcpgpiowakeupenaShift = 29
	RegisterUlpcptimerFieldUlpcpgpiowakeupenaMask  = 0x20000000
)

// GetUlpcpgpiowakeupena ULP-coprocessor wakeup by GPIO enable
func (r *RegisterUlpcptimerType) GetUlpcpgpiowakeupena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUlpcptimerFieldUlpcpgpiowakeupenaMask) != 0
}

// SetUlpcpgpiowakeupena ULP-coprocessor wakeup by GPIO enable
func (r *RegisterUlpcptimerType) SetUlpcpgpiowakeupena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUlpcptimerFieldUlpcpgpiowakeupenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUlpcptimerFieldUlpcpgpiowakeupenaMask)
	}
}

const (
	RegisterUlpcptimerFieldUlpcpgpiowakeupclrShift = 30
	RegisterUlpcptimerFieldUlpcpgpiowakeupclrMask  = 0x40000000
)

// SetUlpcpgpiowakeupclr ULP-coprocessor wakeup by GPIO state clear
func (r *RegisterUlpcptimerType) SetUlpcpgpiowakeupclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUlpcptimerFieldUlpcpgpiowakeupclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUlpcptimerFieldUlpcpgpiowakeupclrMask)
	}
}

const (
	RegisterUlpcptimerFieldUlpcpslptimerenShift = 31
	RegisterUlpcptimerFieldUlpcpslptimerenMask  = 0x80000000
)

// GetUlpcpslptimeren ULP-coprocessor timer enable bit
func (r *RegisterUlpcptimerType) GetUlpcpslptimeren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUlpcptimerFieldUlpcpslptimerenMask) != 0
}

// SetUlpcpslptimeren ULP-coprocessor timer enable bit
func (r *RegisterUlpcptimerType) SetUlpcpslptimeren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUlpcptimerFieldUlpcpslptimerenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUlpcptimerFieldUlpcpslptimerenMask)
	}
}

// RegisterUlpcpctrlType configure ulp
type RegisterUlpcpctrlType uint32

func (r *RegisterUlpcpctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUlpcpctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUlpcpctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUlpcpctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUlpcpctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUlpcpctrlFieldUlpcpmemaddrinitShift = 0
	RegisterUlpcpctrlFieldUlpcpmemaddrinitMask  = 0x7ff
)

// GetUlpcpmemaddrinit No public
func (r *RegisterUlpcpctrlType) GetUlpcpmemaddrinit() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterUlpcpctrlFieldUlpcpmemaddrinitMask) >> RegisterUlpcpctrlFieldUlpcpmemaddrinitShift)
}

// SetUlpcpmemaddrinit No public
func (r *RegisterUlpcpctrlType) SetUlpcpmemaddrinit(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUlpcpctrlFieldUlpcpmemaddrinitMask)|(uint32(value)<<RegisterUlpcpctrlFieldUlpcpmemaddrinitShift))
}

const (
	RegisterUlpcpctrlFieldUlpcpmemaddrsizeShift = 11
	RegisterUlpcpctrlFieldUlpcpmemaddrsizeMask  = 0x3ff800
)

// GetUlpcpmemaddrsize No public
func (r *RegisterUlpcpctrlType) GetUlpcpmemaddrsize() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterUlpcpctrlFieldUlpcpmemaddrsizeMask) >> RegisterUlpcpctrlFieldUlpcpmemaddrsizeShift)
}

// SetUlpcpmemaddrsize No public
func (r *RegisterUlpcpctrlType) SetUlpcpmemaddrsize(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUlpcpctrlFieldUlpcpmemaddrsizeMask)|(uint32(value)<<RegisterUlpcpctrlFieldUlpcpmemaddrsizeShift))
}

const (
	RegisterUlpcpctrlFieldUlpcpmemoffstclrShift = 22
	RegisterUlpcpctrlFieldUlpcpmemoffstclrMask  = 0x400000
)

// SetUlpcpmemoffstclr No public
func (r *RegisterUlpcpctrlType) SetUlpcpmemoffstclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUlpcpctrlFieldUlpcpmemoffstclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUlpcpctrlFieldUlpcpmemoffstclrMask)
	}
}

const (
	RegisterUlpcpctrlFieldUlpcpclkfoShift = 28
	RegisterUlpcpctrlFieldUlpcpclkfoMask  = 0x10000000
)

// GetUlpcpclkfo ulp coprocessor clk force on
func (r *RegisterUlpcpctrlType) GetUlpcpclkfo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUlpcpctrlFieldUlpcpclkfoMask) != 0
}

// SetUlpcpclkfo ulp coprocessor clk force on
func (r *RegisterUlpcpctrlType) SetUlpcpclkfo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUlpcpctrlFieldUlpcpclkfoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUlpcpctrlFieldUlpcpclkfoMask)
	}
}

const (
	RegisterUlpcpctrlFieldUlpcpresetShift = 29
	RegisterUlpcpctrlFieldUlpcpresetMask  = 0x20000000
)

// GetUlpcpreset ulp coprocessor clk software reset
func (r *RegisterUlpcpctrlType) GetUlpcpreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUlpcpctrlFieldUlpcpresetMask) != 0
}

// SetUlpcpreset ulp coprocessor clk software reset
func (r *RegisterUlpcpctrlType) SetUlpcpreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUlpcpctrlFieldUlpcpresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUlpcpctrlFieldUlpcpresetMask)
	}
}

const (
	RegisterUlpcpctrlFieldUlpcpforcestarttopShift = 30
	RegisterUlpcpctrlFieldUlpcpforcestarttopMask  = 0x40000000
)

// GetUlpcpforcestarttop 1: ULP-coprocessor is started by SW
func (r *RegisterUlpcpctrlType) GetUlpcpforcestarttop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUlpcpctrlFieldUlpcpforcestarttopMask) != 0
}

// SetUlpcpforcestarttop 1: ULP-coprocessor is started by SW
func (r *RegisterUlpcpctrlType) SetUlpcpforcestarttop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUlpcpctrlFieldUlpcpforcestarttopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUlpcpctrlFieldUlpcpforcestarttopMask)
	}
}

const (
	RegisterUlpcpctrlFieldUlpcpstarttopShift = 31
	RegisterUlpcpctrlFieldUlpcpstarttopMask  = 0x80000000
)

// GetUlpcpstarttop Write 1 to start ULP-coprocessor
func (r *RegisterUlpcpctrlType) GetUlpcpstarttop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUlpcpctrlFieldUlpcpstarttopMask) != 0
}

// SetUlpcpstarttop Write 1 to start ULP-coprocessor
func (r *RegisterUlpcpctrlType) SetUlpcpstarttop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUlpcpctrlFieldUlpcpstarttopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUlpcpctrlFieldUlpcpstarttopMask)
	}
}

// RegisterCocpuctrlType configure ulp-riscv
type RegisterCocpuctrlType uint32

func (r *RegisterCocpuctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCocpuctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCocpuctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCocpuctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCocpuctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCocpuctrlFieldCocpuclkfoShift = 0
	RegisterCocpuctrlFieldCocpuclkfoMask  = 0x1
)

// GetCocpuclkfo cocpu clk force on
func (r *RegisterCocpuctrlType) GetCocpuclkfo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCocpuctrlFieldCocpuclkfoMask) != 0
}

// SetCocpuclkfo cocpu clk force on
func (r *RegisterCocpuctrlType) SetCocpuclkfo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCocpuctrlFieldCocpuclkfoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCocpuctrlFieldCocpuclkfoMask)
	}
}

const (
	RegisterCocpuctrlFieldCocpustart2resetdisShift = 1
	RegisterCocpuctrlFieldCocpustart2resetdisMask  = 0x7e
)

// GetCocpustart2resetdis time from start cocpu to pull down reset
func (r *RegisterCocpuctrlType) GetCocpustart2resetdis() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCocpuctrlFieldCocpustart2resetdisMask) >> RegisterCocpuctrlFieldCocpustart2resetdisShift)
}

// SetCocpustart2resetdis time from start cocpu to pull down reset
func (r *RegisterCocpuctrlType) SetCocpustart2resetdis(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCocpuctrlFieldCocpustart2resetdisMask)|(uint32(value)<<RegisterCocpuctrlFieldCocpustart2resetdisShift))
}

const (
	RegisterCocpuctrlFieldCocpustart2intrenShift = 7
	RegisterCocpuctrlFieldCocpustart2intrenMask  = 0x1f80
)

// GetCocpustart2intren time from start cocpu to give start interrupt
func (r *RegisterCocpuctrlType) GetCocpustart2intren() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCocpuctrlFieldCocpustart2intrenMask) >> RegisterCocpuctrlFieldCocpustart2intrenShift)
}

// SetCocpustart2intren time from start cocpu to give start interrupt
func (r *RegisterCocpuctrlType) SetCocpustart2intren(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCocpuctrlFieldCocpustart2intrenMask)|(uint32(value)<<RegisterCocpuctrlFieldCocpustart2intrenShift))
}

const (
	RegisterCocpuctrlFieldCocpushutShift = 13
	RegisterCocpuctrlFieldCocpushutMask  = 0x2000
)

// GetCocpushut to shut cocpu
func (r *RegisterCocpuctrlType) GetCocpushut() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCocpuctrlFieldCocpushutMask) != 0
}

// SetCocpushut to shut cocpu
func (r *RegisterCocpuctrlType) SetCocpushut(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCocpuctrlFieldCocpushutMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCocpuctrlFieldCocpushutMask)
	}
}

const (
	RegisterCocpuctrlFieldCocpushut2clkdisShift = 14
	RegisterCocpuctrlFieldCocpushut2clkdisMask  = 0x3fc000
)

// GetCocpushut2clkdis time from shut cocpu to disable clk
func (r *RegisterCocpuctrlType) GetCocpushut2clkdis() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCocpuctrlFieldCocpushut2clkdisMask) >> RegisterCocpuctrlFieldCocpushut2clkdisShift)
}

// SetCocpushut2clkdis time from shut cocpu to disable clk
func (r *RegisterCocpuctrlType) SetCocpushut2clkdis(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCocpuctrlFieldCocpushut2clkdisMask)|(uint32(value)<<RegisterCocpuctrlFieldCocpushut2clkdisShift))
}

const (
	RegisterCocpuctrlFieldCocpushutresetenShift = 22
	RegisterCocpuctrlFieldCocpushutresetenMask  = 0x400000
)

// GetCocpushutreseten to reset cocpu
func (r *RegisterCocpuctrlType) GetCocpushutreseten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCocpuctrlFieldCocpushutresetenMask) != 0
}

// SetCocpushutreseten to reset cocpu
func (r *RegisterCocpuctrlType) SetCocpushutreseten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCocpuctrlFieldCocpushutresetenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCocpuctrlFieldCocpushutresetenMask)
	}
}

const (
	RegisterCocpuctrlFieldCocpuselShift = 23
	RegisterCocpuctrlFieldCocpuselMask  = 0x800000
)

// GetCocpusel 1: old ULP 0: new riscV
func (r *RegisterCocpuctrlType) GetCocpusel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCocpuctrlFieldCocpuselMask) != 0
}

// SetCocpusel 1: old ULP 0: new riscV
func (r *RegisterCocpuctrlType) SetCocpusel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCocpuctrlFieldCocpuselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCocpuctrlFieldCocpuselMask)
	}
}

const (
	RegisterCocpuctrlFieldCocpudoneforceShift = 24
	RegisterCocpuctrlFieldCocpudoneforceMask  = 0x1000000
)

// GetCocpudoneforce 1: select riscv done 0: select ulp done
func (r *RegisterCocpuctrlType) GetCocpudoneforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCocpuctrlFieldCocpudoneforceMask) != 0
}

// SetCocpudoneforce 1: select riscv done 0: select ulp done
func (r *RegisterCocpuctrlType) SetCocpudoneforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCocpuctrlFieldCocpudoneforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCocpuctrlFieldCocpudoneforceMask)
	}
}

const (
	RegisterCocpuctrlFieldCocpudoneShift = 25
	RegisterCocpuctrlFieldCocpudoneMask  = 0x2000000
)

// GetCocpudone done signal used by riscv to control timer.
func (r *RegisterCocpuctrlType) GetCocpudone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCocpuctrlFieldCocpudoneMask) != 0
}

// SetCocpudone done signal used by riscv to control timer.
func (r *RegisterCocpuctrlType) SetCocpudone(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCocpuctrlFieldCocpudoneMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCocpuctrlFieldCocpudoneMask)
	}
}

const (
	RegisterCocpuctrlFieldCocpuswinttriggerShift = 26
	RegisterCocpuctrlFieldCocpuswinttriggerMask  = 0x4000000
)

// SetCocpuswinttrigger trigger cocpu register interrupt
func (r *RegisterCocpuctrlType) SetCocpuswinttrigger(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCocpuctrlFieldCocpuswinttriggerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCocpuctrlFieldCocpuswinttriggerMask)
	}
}

const (
	RegisterCocpuctrlFieldCocpuclkgateenShift = 27
	RegisterCocpuctrlFieldCocpuclkgateenMask  = 0x8000000
)

// GetCocpuclkgateen open ulp-riscv clk gate
func (r *RegisterCocpuctrlType) GetCocpuclkgateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCocpuctrlFieldCocpuclkgateenMask) != 0
}

// SetCocpuclkgateen open ulp-riscv clk gate
func (r *RegisterCocpuctrlType) SetCocpuclkgateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCocpuctrlFieldCocpuclkgateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCocpuctrlFieldCocpuclkgateenMask)
	}
}

// RegisterTouchctrl1Type configure touch controller
type RegisterTouchctrl1Type uint32

func (r *RegisterTouchctrl1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTouchctrl1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTouchctrl1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTouchctrl1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTouchctrl1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTouchctrl1FieldTouchsleepcyclesShift = 0
	RegisterTouchctrl1FieldTouchsleepcyclesMask  = 0xffff
)

// GetTouchsleepcycles sleep cycles for timer
func (r *RegisterTouchctrl1Type) GetTouchsleepcycles() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl1FieldTouchsleepcyclesMask) >> RegisterTouchctrl1FieldTouchsleepcyclesShift)
}

// SetTouchsleepcycles sleep cycles for timer
func (r *RegisterTouchctrl1Type) SetTouchsleepcycles(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchctrl1FieldTouchsleepcyclesMask)|(uint32(value)<<RegisterTouchctrl1FieldTouchsleepcyclesShift))
}

const (
	RegisterTouchctrl1FieldTouchmeasnumShift = 16
	RegisterTouchctrl1FieldTouchmeasnumMask  = 0xffff0000
)

// GetTouchmeasnum the meas length (in 8MHz)
func (r *RegisterTouchctrl1Type) GetTouchmeasnum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl1FieldTouchmeasnumMask) >> RegisterTouchctrl1FieldTouchmeasnumShift)
}

// SetTouchmeasnum the meas length (in 8MHz)
func (r *RegisterTouchctrl1Type) SetTouchmeasnum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchctrl1FieldTouchmeasnumMask)|(uint32(value)<<RegisterTouchctrl1FieldTouchmeasnumShift))
}

// RegisterTouchctrl2Type configure touch controller
type RegisterTouchctrl2Type uint32

func (r *RegisterTouchctrl2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTouchctrl2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTouchctrl2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTouchctrl2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTouchctrl2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTouchctrl2FieldTouchdrangeShift = 2
	RegisterTouchctrl2FieldTouchdrangeMask  = 0xc
)

// GetTouchdrange TOUCH_DRANGE
func (r *RegisterTouchctrl2Type) GetTouchdrange() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl2FieldTouchdrangeMask) >> RegisterTouchctrl2FieldTouchdrangeShift)
}

// SetTouchdrange TOUCH_DRANGE
func (r *RegisterTouchctrl2Type) SetTouchdrange(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchctrl2FieldTouchdrangeMask)|(uint32(value)<<RegisterTouchctrl2FieldTouchdrangeShift))
}

const (
	RegisterTouchctrl2FieldTouchdreflShift = 4
	RegisterTouchctrl2FieldTouchdreflMask  = 0x30
)

// GetTouchdrefl TOUCH_DREFL
func (r *RegisterTouchctrl2Type) GetTouchdrefl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl2FieldTouchdreflMask) >> RegisterTouchctrl2FieldTouchdreflShift)
}

// SetTouchdrefl TOUCH_DREFL
func (r *RegisterTouchctrl2Type) SetTouchdrefl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchctrl2FieldTouchdreflMask)|(uint32(value)<<RegisterTouchctrl2FieldTouchdreflShift))
}

const (
	RegisterTouchctrl2FieldTouchdrefhShift = 6
	RegisterTouchctrl2FieldTouchdrefhMask  = 0xc0
)

// GetTouchdrefh TOUCH_DREFH
func (r *RegisterTouchctrl2Type) GetTouchdrefh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl2FieldTouchdrefhMask) >> RegisterTouchctrl2FieldTouchdrefhShift)
}

// SetTouchdrefh TOUCH_DREFH
func (r *RegisterTouchctrl2Type) SetTouchdrefh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchctrl2FieldTouchdrefhMask)|(uint32(value)<<RegisterTouchctrl2FieldTouchdrefhShift))
}

const (
	RegisterTouchctrl2FieldTouchxpdbiasShift = 8
	RegisterTouchctrl2FieldTouchxpdbiasMask  = 0x100
)

// GetTouchxpdbias TOUCH_XPD_BIAS
func (r *RegisterTouchctrl2Type) GetTouchxpdbias() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl2FieldTouchxpdbiasMask) != 0
}

// SetTouchxpdbias TOUCH_XPD_BIAS
func (r *RegisterTouchctrl2Type) SetTouchxpdbias(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchctrl2FieldTouchxpdbiasMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchctrl2FieldTouchxpdbiasMask)
	}
}

const (
	RegisterTouchctrl2FieldTouchrefcShift = 9
	RegisterTouchctrl2FieldTouchrefcMask  = 0xe00
)

// GetTouchrefc TOUCH pad0 reference cap
func (r *RegisterTouchctrl2Type) GetTouchrefc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl2FieldTouchrefcMask) >> RegisterTouchctrl2FieldTouchrefcShift)
}

// SetTouchrefc TOUCH pad0 reference cap
func (r *RegisterTouchctrl2Type) SetTouchrefc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchctrl2FieldTouchrefcMask)|(uint32(value)<<RegisterTouchctrl2FieldTouchrefcShift))
}

const (
	RegisterTouchctrl2FieldTouchdbiasShift = 12
	RegisterTouchctrl2FieldTouchdbiasMask  = 0x1000
)

// GetTouchdbias 1:use self bias 0:use bandgap bias
func (r *RegisterTouchctrl2Type) GetTouchdbias() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl2FieldTouchdbiasMask) != 0
}

// SetTouchdbias 1:use self bias 0:use bandgap bias
func (r *RegisterTouchctrl2Type) SetTouchdbias(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchctrl2FieldTouchdbiasMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchctrl2FieldTouchdbiasMask)
	}
}

const (
	RegisterTouchctrl2FieldTouchslptimerenShift = 13
	RegisterTouchctrl2FieldTouchslptimerenMask  = 0x2000
)

// GetTouchslptimeren touch timer enable bit
func (r *RegisterTouchctrl2Type) GetTouchslptimeren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl2FieldTouchslptimerenMask) != 0
}

// SetTouchslptimeren touch timer enable bit
func (r *RegisterTouchctrl2Type) SetTouchslptimeren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchctrl2FieldTouchslptimerenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchctrl2FieldTouchslptimerenMask)
	}
}

const (
	RegisterTouchctrl2FieldTouchstartfsmenShift = 14
	RegisterTouchctrl2FieldTouchstartfsmenMask  = 0x4000
)

// GetTouchstartfsmen 1: TOUCH_START & TOUCH_XPD is controlled by touch fsm
func (r *RegisterTouchctrl2Type) GetTouchstartfsmen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl2FieldTouchstartfsmenMask) != 0
}

// SetTouchstartfsmen 1: TOUCH_START & TOUCH_XPD is controlled by touch fsm
func (r *RegisterTouchctrl2Type) SetTouchstartfsmen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchctrl2FieldTouchstartfsmenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchctrl2FieldTouchstartfsmenMask)
	}
}

const (
	RegisterTouchctrl2FieldTouchstartenShift = 15
	RegisterTouchctrl2FieldTouchstartenMask  = 0x8000
)

// GetTouchstarten 1: start touch fsm
func (r *RegisterTouchctrl2Type) GetTouchstarten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl2FieldTouchstartenMask) != 0
}

// SetTouchstarten 1: start touch fsm
func (r *RegisterTouchctrl2Type) SetTouchstarten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchctrl2FieldTouchstartenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchctrl2FieldTouchstartenMask)
	}
}

const (
	RegisterTouchctrl2FieldTouchstartforceShift = 16
	RegisterTouchctrl2FieldTouchstartforceMask  = 0x10000
)

// GetTouchstartforce 1: to start touch fsm by SW
func (r *RegisterTouchctrl2Type) GetTouchstartforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl2FieldTouchstartforceMask) != 0
}

// SetTouchstartforce 1: to start touch fsm by SW
func (r *RegisterTouchctrl2Type) SetTouchstartforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchctrl2FieldTouchstartforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchctrl2FieldTouchstartforceMask)
	}
}

const (
	RegisterTouchctrl2FieldTouchxpdwaitShift = 17
	RegisterTouchctrl2FieldTouchxpdwaitMask  = 0x1fe0000
)

// GetTouchxpdwait the waiting cycles (in 8MHz) between TOUCH_START and TOUCH_XPD
func (r *RegisterTouchctrl2Type) GetTouchxpdwait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl2FieldTouchxpdwaitMask) >> RegisterTouchctrl2FieldTouchxpdwaitShift)
}

// SetTouchxpdwait the waiting cycles (in 8MHz) between TOUCH_START and TOUCH_XPD
func (r *RegisterTouchctrl2Type) SetTouchxpdwait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchctrl2FieldTouchxpdwaitMask)|(uint32(value)<<RegisterTouchctrl2FieldTouchxpdwaitShift))
}

const (
	RegisterTouchctrl2FieldTouchslpcycdivShift = 25
	RegisterTouchctrl2FieldTouchslpcycdivMask  = 0x6000000
)

// GetTouchslpcycdiv when a touch pad is active sleep cycle could be divided by this number
func (r *RegisterTouchctrl2Type) GetTouchslpcycdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl2FieldTouchslpcycdivMask) >> RegisterTouchctrl2FieldTouchslpcycdivShift)
}

// SetTouchslpcycdiv when a touch pad is active sleep cycle could be divided by this number
func (r *RegisterTouchctrl2Type) SetTouchslpcycdiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchctrl2FieldTouchslpcycdivMask)|(uint32(value)<<RegisterTouchctrl2FieldTouchslpcycdivShift))
}

const (
	RegisterTouchctrl2FieldTouchtimerforcedoneShift = 27
	RegisterTouchctrl2FieldTouchtimerforcedoneMask  = 0x18000000
)

// GetTouchtimerforcedone force touch timer done
func (r *RegisterTouchctrl2Type) GetTouchtimerforcedone() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl2FieldTouchtimerforcedoneMask) >> RegisterTouchctrl2FieldTouchtimerforcedoneShift)
}

// SetTouchtimerforcedone force touch timer done
func (r *RegisterTouchctrl2Type) SetTouchtimerforcedone(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchctrl2FieldTouchtimerforcedoneMask)|(uint32(value)<<RegisterTouchctrl2FieldTouchtimerforcedoneShift))
}

const (
	RegisterTouchctrl2FieldTouchresetShift = 29
	RegisterTouchctrl2FieldTouchresetMask  = 0x20000000
)

// GetTouchreset reset upgrade touch
func (r *RegisterTouchctrl2Type) GetTouchreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl2FieldTouchresetMask) != 0
}

// SetTouchreset reset upgrade touch
func (r *RegisterTouchctrl2Type) SetTouchreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchctrl2FieldTouchresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchctrl2FieldTouchresetMask)
	}
}

const (
	RegisterTouchctrl2FieldTouchclkfoShift = 30
	RegisterTouchctrl2FieldTouchclkfoMask  = 0x40000000
)

// GetTouchclkfo touch clock force on
func (r *RegisterTouchctrl2Type) GetTouchclkfo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl2FieldTouchclkfoMask) != 0
}

// SetTouchclkfo touch clock force on
func (r *RegisterTouchctrl2Type) SetTouchclkfo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchctrl2FieldTouchclkfoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchctrl2FieldTouchclkfoMask)
	}
}

const (
	RegisterTouchctrl2FieldTouchclkgateenShift = 31
	RegisterTouchctrl2FieldTouchclkgateenMask  = 0x80000000
)

// GetTouchclkgateen touch clock enable
func (r *RegisterTouchctrl2Type) GetTouchclkgateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl2FieldTouchclkgateenMask) != 0
}

// SetTouchclkgateen touch clock enable
func (r *RegisterTouchctrl2Type) SetTouchclkgateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchctrl2FieldTouchclkgateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchctrl2FieldTouchclkgateenMask)
	}
}

// RegisterTouchscanctrlType configure touch controller
type RegisterTouchscanctrlType uint32

func (r *RegisterTouchscanctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTouchscanctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTouchscanctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTouchscanctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTouchscanctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTouchscanctrlFieldTouchdenoiseresShift = 0
	RegisterTouchscanctrlFieldTouchdenoiseresMask  = 0x3
)

// GetTouchdenoiseres De-noise resolution: 12/10/8/4 bit
func (r *RegisterTouchscanctrlType) GetTouchdenoiseres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchscanctrlFieldTouchdenoiseresMask) >> RegisterTouchscanctrlFieldTouchdenoiseresShift)
}

// SetTouchdenoiseres De-noise resolution: 12/10/8/4 bit
func (r *RegisterTouchscanctrlType) SetTouchdenoiseres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchscanctrlFieldTouchdenoiseresMask)|(uint32(value)<<RegisterTouchscanctrlFieldTouchdenoiseresShift))
}

const (
	RegisterTouchscanctrlFieldTouchdenoiseenShift = 2
	RegisterTouchscanctrlFieldTouchdenoiseenMask  = 0x4
)

// GetTouchdenoiseen touch pad0 will be used to de-noise
func (r *RegisterTouchscanctrlType) GetTouchdenoiseen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchscanctrlFieldTouchdenoiseenMask) != 0
}

// SetTouchdenoiseen touch pad0 will be used to de-noise
func (r *RegisterTouchscanctrlType) SetTouchdenoiseen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchscanctrlFieldTouchdenoiseenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchscanctrlFieldTouchdenoiseenMask)
	}
}

const (
	RegisterTouchscanctrlFieldTouchinactiveconnectionShift = 8
	RegisterTouchscanctrlFieldTouchinactiveconnectionMask  = 0x100
)

// GetTouchinactiveconnection inactive touch pads connect to 1: gnd 0: HighZ
func (r *RegisterTouchscanctrlType) GetTouchinactiveconnection() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchscanctrlFieldTouchinactiveconnectionMask) != 0
}

// SetTouchinactiveconnection inactive touch pads connect to 1: gnd 0: HighZ
func (r *RegisterTouchscanctrlType) SetTouchinactiveconnection(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchscanctrlFieldTouchinactiveconnectionMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchscanctrlFieldTouchinactiveconnectionMask)
	}
}

const (
	RegisterTouchscanctrlFieldTouchshieldpadenShift = 9
	RegisterTouchscanctrlFieldTouchshieldpadenMask  = 0x200
)

// GetTouchshieldpaden touch pad14 will be used as shield
func (r *RegisterTouchscanctrlType) GetTouchshieldpaden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchscanctrlFieldTouchshieldpadenMask) != 0
}

// SetTouchshieldpaden touch pad14 will be used as shield
func (r *RegisterTouchscanctrlType) SetTouchshieldpaden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchscanctrlFieldTouchshieldpadenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchscanctrlFieldTouchshieldpadenMask)
	}
}

const (
	RegisterTouchscanctrlFieldTouchscanpadmapShift = 10
	RegisterTouchscanctrlFieldTouchscanpadmapMask  = 0x1fffc00
)

// GetTouchscanpadmap touch scan mode pad enable map
func (r *RegisterTouchscanctrlType) GetTouchscanpadmap() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTouchscanctrlFieldTouchscanpadmapMask) >> RegisterTouchscanctrlFieldTouchscanpadmapShift)
}

// SetTouchscanpadmap touch scan mode pad enable map
func (r *RegisterTouchscanctrlType) SetTouchscanpadmap(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchscanctrlFieldTouchscanpadmapMask)|(uint32(value)<<RegisterTouchscanctrlFieldTouchscanpadmapShift))
}

const (
	RegisterTouchscanctrlFieldTouchbufdrvShift = 25
	RegisterTouchscanctrlFieldTouchbufdrvMask  = 0xe000000
)

// GetTouchbufdrv touch7 buffer driver strength
func (r *RegisterTouchscanctrlType) GetTouchbufdrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchscanctrlFieldTouchbufdrvMask) >> RegisterTouchscanctrlFieldTouchbufdrvShift)
}

// SetTouchbufdrv touch7 buffer driver strength
func (r *RegisterTouchscanctrlType) SetTouchbufdrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchscanctrlFieldTouchbufdrvMask)|(uint32(value)<<RegisterTouchscanctrlFieldTouchbufdrvShift))
}

const (
	RegisterTouchscanctrlFieldTouchoutringShift = 28
	RegisterTouchscanctrlFieldTouchoutringMask  = 0xf0000000
)

// GetTouchoutring select out ring pad
func (r *RegisterTouchscanctrlType) GetTouchoutring() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchscanctrlFieldTouchoutringMask) >> RegisterTouchscanctrlFieldTouchoutringShift)
}

// SetTouchoutring select out ring pad
func (r *RegisterTouchscanctrlType) SetTouchoutring(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchscanctrlFieldTouchoutringMask)|(uint32(value)<<RegisterTouchscanctrlFieldTouchoutringShift))
}

// RegisterTouchslpthresType configure touch controller
type RegisterTouchslpthresType uint32

func (r *RegisterTouchslpthresType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTouchslpthresType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTouchslpthresType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTouchslpthresType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTouchslpthresType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTouchslpthresFieldTouchslpthShift = 0
	RegisterTouchslpthresFieldTouchslpthMask  = 0x3fffff
)

// GetTouchslpth the threshold for sleep touch pad
func (r *RegisterTouchslpthresType) GetTouchslpth() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTouchslpthresFieldTouchslpthMask) >> RegisterTouchslpthresFieldTouchslpthShift)
}

// SetTouchslpth the threshold for sleep touch pad
func (r *RegisterTouchslpthresType) SetTouchslpth(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchslpthresFieldTouchslpthMask)|(uint32(value)<<RegisterTouchslpthresFieldTouchslpthShift))
}

const (
	RegisterTouchslpthresFieldTouchslpapproachenShift = 26
	RegisterTouchslpthresFieldTouchslpapproachenMask  = 0x4000000
)

// GetTouchslpapproachen sleep pad approach function enable
func (r *RegisterTouchslpthresType) GetTouchslpapproachen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchslpthresFieldTouchslpapproachenMask) != 0
}

// SetTouchslpapproachen sleep pad approach function enable
func (r *RegisterTouchslpthresType) SetTouchslpapproachen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchslpthresFieldTouchslpapproachenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchslpthresFieldTouchslpapproachenMask)
	}
}

const (
	RegisterTouchslpthresFieldTouchslppadShift = 27
	RegisterTouchslpthresFieldTouchslppadMask  = 0xf8000000
)

// GetTouchslppad configure which pad as slp pad
func (r *RegisterTouchslpthresType) GetTouchslppad() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchslpthresFieldTouchslppadMask) >> RegisterTouchslpthresFieldTouchslppadShift)
}

// SetTouchslppad configure which pad as slp pad
func (r *RegisterTouchslpthresType) SetTouchslppad(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchslpthresFieldTouchslppadMask)|(uint32(value)<<RegisterTouchslpthresFieldTouchslppadShift))
}

// RegisterTouchapproachType configure touch controller
type RegisterTouchapproachType uint32

func (r *RegisterTouchapproachType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTouchapproachType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTouchapproachType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTouchapproachType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTouchapproachType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTouchapproachFieldTouchslpchannelclrShift = 23
	RegisterTouchapproachFieldTouchslpchannelclrMask  = 0x800000
)

// SetTouchslpchannelclr clear touch slp channel
func (r *RegisterTouchapproachType) SetTouchslpchannelclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchapproachFieldTouchslpchannelclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchapproachFieldTouchslpchannelclrMask)
	}
}

const (
	RegisterTouchapproachFieldTouchapproachmeastimeShift = 24
	RegisterTouchapproachFieldTouchapproachmeastimeMask  = 0xff000000
)

// GetTouchapproachmeastime approach pads total meas times
func (r *RegisterTouchapproachType) GetTouchapproachmeastime() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchapproachFieldTouchapproachmeastimeMask) >> RegisterTouchapproachFieldTouchapproachmeastimeShift)
}

// SetTouchapproachmeastime approach pads total meas times
func (r *RegisterTouchapproachType) SetTouchapproachmeastime(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchapproachFieldTouchapproachmeastimeMask)|(uint32(value)<<RegisterTouchapproachFieldTouchapproachmeastimeShift))
}

// RegisterTouchfilterctrlType configure touch controller
type RegisterTouchfilterctrlType uint32

func (r *RegisterTouchfilterctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTouchfilterctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTouchfilterctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTouchfilterctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTouchfilterctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTouchfilterctrlFieldTouchbypassnegnoisethresShift = 7
	RegisterTouchfilterctrlFieldTouchbypassnegnoisethresMask  = 0x80
)

// GetTouchbypassnegnoisethres bypass neg noise thres
func (r *RegisterTouchfilterctrlType) GetTouchbypassnegnoisethres() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchfilterctrlFieldTouchbypassnegnoisethresMask) != 0
}

// SetTouchbypassnegnoisethres bypass neg noise thres
func (r *RegisterTouchfilterctrlType) SetTouchbypassnegnoisethres(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchfilterctrlFieldTouchbypassnegnoisethresMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchfilterctrlFieldTouchbypassnegnoisethresMask)
	}
}

const (
	RegisterTouchfilterctrlFieldTouchbypassnoisethresShift = 8
	RegisterTouchfilterctrlFieldTouchbypassnoisethresMask  = 0x100
)

// GetTouchbypassnoisethres bypaas noise thres
func (r *RegisterTouchfilterctrlType) GetTouchbypassnoisethres() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchfilterctrlFieldTouchbypassnoisethresMask) != 0
}

// SetTouchbypassnoisethres bypaas noise thres
func (r *RegisterTouchfilterctrlType) SetTouchbypassnoisethres(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchfilterctrlFieldTouchbypassnoisethresMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchfilterctrlFieldTouchbypassnoisethresMask)
	}
}

const (
	RegisterTouchfilterctrlFieldTouchsmoothlvlShift = 9
	RegisterTouchfilterctrlFieldTouchsmoothlvlMask  = 0x600
)

// GetTouchsmoothlvl smooth filter factor
func (r *RegisterTouchfilterctrlType) GetTouchsmoothlvl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchfilterctrlFieldTouchsmoothlvlMask) >> RegisterTouchfilterctrlFieldTouchsmoothlvlShift)
}

// SetTouchsmoothlvl smooth filter factor
func (r *RegisterTouchfilterctrlType) SetTouchsmoothlvl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchfilterctrlFieldTouchsmoothlvlMask)|(uint32(value)<<RegisterTouchfilterctrlFieldTouchsmoothlvlShift))
}

const (
	RegisterTouchfilterctrlFieldTouchjitterstepShift = 11
	RegisterTouchfilterctrlFieldTouchjitterstepMask  = 0x7800
)

// GetTouchjitterstep touch jitter step
func (r *RegisterTouchfilterctrlType) GetTouchjitterstep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchfilterctrlFieldTouchjitterstepMask) >> RegisterTouchfilterctrlFieldTouchjitterstepShift)
}

// SetTouchjitterstep touch jitter step
func (r *RegisterTouchfilterctrlType) SetTouchjitterstep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchfilterctrlFieldTouchjitterstepMask)|(uint32(value)<<RegisterTouchfilterctrlFieldTouchjitterstepShift))
}

const (
	RegisterTouchfilterctrlFieldTouchnegnoiselimitShift = 15
	RegisterTouchfilterctrlFieldTouchnegnoiselimitMask  = 0x78000
)

// GetTouchnegnoiselimit negative threshold counter limit
func (r *RegisterTouchfilterctrlType) GetTouchnegnoiselimit() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchfilterctrlFieldTouchnegnoiselimitMask) >> RegisterTouchfilterctrlFieldTouchnegnoiselimitShift)
}

// SetTouchnegnoiselimit negative threshold counter limit
func (r *RegisterTouchfilterctrlType) SetTouchnegnoiselimit(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchfilterctrlFieldTouchnegnoiselimitMask)|(uint32(value)<<RegisterTouchfilterctrlFieldTouchnegnoiselimitShift))
}

const (
	RegisterTouchfilterctrlFieldTouchnegnoisethresShift = 19
	RegisterTouchfilterctrlFieldTouchnegnoisethresMask  = 0x180000
)

// GetTouchnegnoisethres neg noise thres
func (r *RegisterTouchfilterctrlType) GetTouchnegnoisethres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchfilterctrlFieldTouchnegnoisethresMask) >> RegisterTouchfilterctrlFieldTouchnegnoisethresShift)
}

// SetTouchnegnoisethres neg noise thres
func (r *RegisterTouchfilterctrlType) SetTouchnegnoisethres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchfilterctrlFieldTouchnegnoisethresMask)|(uint32(value)<<RegisterTouchfilterctrlFieldTouchnegnoisethresShift))
}

const (
	RegisterTouchfilterctrlFieldTouchnoisethresShift = 21
	RegisterTouchfilterctrlFieldTouchnoisethresMask  = 0x600000
)

// GetTouchnoisethres noise thres
func (r *RegisterTouchfilterctrlType) GetTouchnoisethres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchfilterctrlFieldTouchnoisethresMask) >> RegisterTouchfilterctrlFieldTouchnoisethresShift)
}

// SetTouchnoisethres noise thres
func (r *RegisterTouchfilterctrlType) SetTouchnoisethres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchfilterctrlFieldTouchnoisethresMask)|(uint32(value)<<RegisterTouchfilterctrlFieldTouchnoisethresShift))
}

const (
	RegisterTouchfilterctrlFieldTouchhysteresisShift = 23
	RegisterTouchfilterctrlFieldTouchhysteresisMask  = 0x1800000
)

// GetTouchhysteresis hysteresis
func (r *RegisterTouchfilterctrlType) GetTouchhysteresis() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchfilterctrlFieldTouchhysteresisMask) >> RegisterTouchfilterctrlFieldTouchhysteresisShift)
}

// SetTouchhysteresis hysteresis
func (r *RegisterTouchfilterctrlType) SetTouchhysteresis(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchfilterctrlFieldTouchhysteresisMask)|(uint32(value)<<RegisterTouchfilterctrlFieldTouchhysteresisShift))
}

const (
	RegisterTouchfilterctrlFieldTouchdebounceShift = 25
	RegisterTouchfilterctrlFieldTouchdebounceMask  = 0xe000000
)

// GetTouchdebounce debounce counter
func (r *RegisterTouchfilterctrlType) GetTouchdebounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchfilterctrlFieldTouchdebounceMask) >> RegisterTouchfilterctrlFieldTouchdebounceShift)
}

// SetTouchdebounce debounce counter
func (r *RegisterTouchfilterctrlType) SetTouchdebounce(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchfilterctrlFieldTouchdebounceMask)|(uint32(value)<<RegisterTouchfilterctrlFieldTouchdebounceShift))
}

const (
	RegisterTouchfilterctrlFieldTouchfiltermodeShift = 28
	RegisterTouchfilterctrlFieldTouchfiltermodeMask  = 0x70000000
)

// GetTouchfiltermode 0: IIR ? 1: IIR ? 2: IIR 1/8 3: Jitter
func (r *RegisterTouchfilterctrlType) GetTouchfiltermode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchfilterctrlFieldTouchfiltermodeMask) >> RegisterTouchfilterctrlFieldTouchfiltermodeShift)
}

// SetTouchfiltermode 0: IIR ? 1: IIR ? 2: IIR 1/8 3: Jitter
func (r *RegisterTouchfilterctrlType) SetTouchfiltermode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchfilterctrlFieldTouchfiltermodeMask)|(uint32(value)<<RegisterTouchfilterctrlFieldTouchfiltermodeShift))
}

const (
	RegisterTouchfilterctrlFieldTouchfilterenShift = 31
	RegisterTouchfilterctrlFieldTouchfilterenMask  = 0x80000000
)

// GetTouchfilteren touch filter enable
func (r *RegisterTouchfilterctrlType) GetTouchfilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchfilterctrlFieldTouchfilterenMask) != 0
}

// SetTouchfilteren touch filter enable
func (r *RegisterTouchfilterctrlType) SetTouchfilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchfilterctrlFieldTouchfilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchfilterctrlFieldTouchfilterenMask)
	}
}

// RegisterUsbconfType usb configure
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
	RegisterUsbconfFieldUsbvrefhShift = 0
	RegisterUsbconfFieldUsbvrefhMask  = 0x3
)

// GetUsbvrefh reg_usb_vrefh
func (r *RegisterUsbconfType) GetUsbvrefh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldUsbvrefhMask) >> RegisterUsbconfFieldUsbvrefhShift)
}

// SetUsbvrefh reg_usb_vrefh
func (r *RegisterUsbconfType) SetUsbvrefh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUsbconfFieldUsbvrefhMask)|(uint32(value)<<RegisterUsbconfFieldUsbvrefhShift))
}

const (
	RegisterUsbconfFieldUsbvreflShift = 2
	RegisterUsbconfFieldUsbvreflMask  = 0xc
)

// GetUsbvrefl reg_usb_vrefl
func (r *RegisterUsbconfType) GetUsbvrefl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldUsbvreflMask) >> RegisterUsbconfFieldUsbvreflShift)
}

// SetUsbvrefl reg_usb_vrefl
func (r *RegisterUsbconfType) SetUsbvrefl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUsbconfFieldUsbvreflMask)|(uint32(value)<<RegisterUsbconfFieldUsbvreflShift))
}

const (
	RegisterUsbconfFieldUsbvrefoverrideShift = 4
	RegisterUsbconfFieldUsbvrefoverrideMask  = 0x10
)

// GetUsbvrefoverride reg_usb_vref_override
func (r *RegisterUsbconfType) GetUsbvrefoverride() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldUsbvrefoverrideMask) != 0
}

// SetUsbvrefoverride reg_usb_vref_override
func (r *RegisterUsbconfType) SetUsbvrefoverride(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbconfFieldUsbvrefoverrideMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbconfFieldUsbvrefoverrideMask)
	}
}

const (
	RegisterUsbconfFieldUsbpadpulloverrideShift = 5
	RegisterUsbconfFieldUsbpadpulloverrideMask  = 0x20
)

// GetUsbpadpulloverride reg_usb_pad_pull_override
func (r *RegisterUsbconfType) GetUsbpadpulloverride() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldUsbpadpulloverrideMask) != 0
}

// SetUsbpadpulloverride reg_usb_pad_pull_override
func (r *RegisterUsbconfType) SetUsbpadpulloverride(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbconfFieldUsbpadpulloverrideMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbconfFieldUsbpadpulloverrideMask)
	}
}

const (
	RegisterUsbconfFieldUsbdppullupShift = 6
	RegisterUsbconfFieldUsbdppullupMask  = 0x40
)

// GetUsbdppullup reg_usb_dp_pullup
func (r *RegisterUsbconfType) GetUsbdppullup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldUsbdppullupMask) != 0
}

// SetUsbdppullup reg_usb_dp_pullup
func (r *RegisterUsbconfType) SetUsbdppullup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbconfFieldUsbdppullupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbconfFieldUsbdppullupMask)
	}
}

const (
	RegisterUsbconfFieldUsbdppulldownShift = 7
	RegisterUsbconfFieldUsbdppulldownMask  = 0x80
)

// GetUsbdppulldown reg_usb_dp_pulldown
func (r *RegisterUsbconfType) GetUsbdppulldown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldUsbdppulldownMask) != 0
}

// SetUsbdppulldown reg_usb_dp_pulldown
func (r *RegisterUsbconfType) SetUsbdppulldown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbconfFieldUsbdppulldownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbconfFieldUsbdppulldownMask)
	}
}

const (
	RegisterUsbconfFieldUsbdmpullupShift = 8
	RegisterUsbconfFieldUsbdmpullupMask  = 0x100
)

// GetUsbdmpullup reg_usb_dm_pullup
func (r *RegisterUsbconfType) GetUsbdmpullup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldUsbdmpullupMask) != 0
}

// SetUsbdmpullup reg_usb_dm_pullup
func (r *RegisterUsbconfType) SetUsbdmpullup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbconfFieldUsbdmpullupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbconfFieldUsbdmpullupMask)
	}
}

const (
	RegisterUsbconfFieldUsbdmpulldownShift = 9
	RegisterUsbconfFieldUsbdmpulldownMask  = 0x200
)

// GetUsbdmpulldown reg_usb_dm_pulldown
func (r *RegisterUsbconfType) GetUsbdmpulldown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldUsbdmpulldownMask) != 0
}

// SetUsbdmpulldown reg_usb_dm_pulldown
func (r *RegisterUsbconfType) SetUsbdmpulldown(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbconfFieldUsbdmpulldownMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbconfFieldUsbdmpulldownMask)
	}
}

const (
	RegisterUsbconfFieldUsbpullupvalueShift = 10
	RegisterUsbconfFieldUsbpullupvalueMask  = 0x400
)

// GetUsbpullupvalue reg_usb_pullup_value
func (r *RegisterUsbconfType) GetUsbpullupvalue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldUsbpullupvalueMask) != 0
}

// SetUsbpullupvalue reg_usb_pullup_value
func (r *RegisterUsbconfType) SetUsbpullupvalue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbconfFieldUsbpullupvalueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbconfFieldUsbpullupvalueMask)
	}
}

const (
	RegisterUsbconfFieldUsbpadenableoverrideShift = 11
	RegisterUsbconfFieldUsbpadenableoverrideMask  = 0x800
)

// GetUsbpadenableoverride reg_usb_pad_enable_override
func (r *RegisterUsbconfType) GetUsbpadenableoverride() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldUsbpadenableoverrideMask) != 0
}

// SetUsbpadenableoverride reg_usb_pad_enable_override
func (r *RegisterUsbconfType) SetUsbpadenableoverride(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbconfFieldUsbpadenableoverrideMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbconfFieldUsbpadenableoverrideMask)
	}
}

const (
	RegisterUsbconfFieldUsbpadenableShift = 12
	RegisterUsbconfFieldUsbpadenableMask  = 0x1000
)

// GetUsbpadenable reg_usb_pad_enable
func (r *RegisterUsbconfType) GetUsbpadenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldUsbpadenableMask) != 0
}

// SetUsbpadenable reg_usb_pad_enable
func (r *RegisterUsbconfType) SetUsbpadenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbconfFieldUsbpadenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbconfFieldUsbpadenableMask)
	}
}

const (
	RegisterUsbconfFieldUsbtxmShift = 13
	RegisterUsbconfFieldUsbtxmMask  = 0x2000
)

// GetUsbtxm reg_usb_txm
func (r *RegisterUsbconfType) GetUsbtxm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldUsbtxmMask) != 0
}

// SetUsbtxm reg_usb_txm
func (r *RegisterUsbconfType) SetUsbtxm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbconfFieldUsbtxmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbconfFieldUsbtxmMask)
	}
}

const (
	RegisterUsbconfFieldUsbtxpShift = 14
	RegisterUsbconfFieldUsbtxpMask  = 0x4000
)

// GetUsbtxp reg_usb_txp
func (r *RegisterUsbconfType) GetUsbtxp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldUsbtxpMask) != 0
}

// SetUsbtxp reg_usb_txp
func (r *RegisterUsbconfType) SetUsbtxp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbconfFieldUsbtxpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbconfFieldUsbtxpMask)
	}
}

const (
	RegisterUsbconfFieldUsbtxenShift = 15
	RegisterUsbconfFieldUsbtxenMask  = 0x8000
)

// GetUsbtxen reg_usb_tx_en
func (r *RegisterUsbconfType) GetUsbtxen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldUsbtxenMask) != 0
}

// SetUsbtxen reg_usb_tx_en
func (r *RegisterUsbconfType) SetUsbtxen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbconfFieldUsbtxenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbconfFieldUsbtxenMask)
	}
}

const (
	RegisterUsbconfFieldUsbtxenoverrideShift = 16
	RegisterUsbconfFieldUsbtxenoverrideMask  = 0x10000
)

// GetUsbtxenoverride reg_usb_tx_en_override
func (r *RegisterUsbconfType) GetUsbtxenoverride() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldUsbtxenoverrideMask) != 0
}

// SetUsbtxenoverride reg_usb_tx_en_override
func (r *RegisterUsbconfType) SetUsbtxenoverride(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbconfFieldUsbtxenoverrideMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbconfFieldUsbtxenoverrideMask)
	}
}

const (
	RegisterUsbconfFieldUsbresetdisableShift = 17
	RegisterUsbconfFieldUsbresetdisableMask  = 0x20000
)

// GetUsbresetdisable reg_usb_reset_disable
func (r *RegisterUsbconfType) GetUsbresetdisable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldUsbresetdisableMask) != 0
}

// SetUsbresetdisable reg_usb_reset_disable
func (r *RegisterUsbconfType) SetUsbresetdisable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbconfFieldUsbresetdisableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbconfFieldUsbresetdisableMask)
	}
}

const (
	RegisterUsbconfFieldIomuxresetdisableShift = 18
	RegisterUsbconfFieldIomuxresetdisableMask  = 0x40000
)

// GetIomuxresetdisable reg_io_mux_reset_disable
func (r *RegisterUsbconfType) GetIomuxresetdisable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldIomuxresetdisableMask) != 0
}

// SetIomuxresetdisable reg_io_mux_reset_disable
func (r *RegisterUsbconfType) SetIomuxresetdisable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbconfFieldIomuxresetdisableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbconfFieldIomuxresetdisableMask)
	}
}

const (
	RegisterUsbconfFieldSwusbphyselShift = 19
	RegisterUsbconfFieldSwusbphyselMask  = 0x80000
)

// GetSwusbphysel reg_sw_usb_phy_sel
func (r *RegisterUsbconfType) GetSwusbphysel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldSwusbphyselMask) != 0
}

// SetSwusbphysel reg_sw_usb_phy_sel
func (r *RegisterUsbconfType) SetSwusbphysel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbconfFieldSwusbphyselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbconfFieldSwusbphyselMask)
	}
}

const (
	RegisterUsbconfFieldSwhwusbphyselShift = 20
	RegisterUsbconfFieldSwhwusbphyselMask  = 0x100000
)

// GetSwhwusbphysel reg_sw_hw_usb_phy_sel
func (r *RegisterUsbconfType) GetSwhwusbphysel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldSwhwusbphyselMask) != 0
}

// SetSwhwusbphysel reg_sw_hw_usb_phy_sel
func (r *RegisterUsbconfType) SetSwhwusbphysel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbconfFieldSwhwusbphyselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbconfFieldSwhwusbphyselMask)
	}
}

// RegisterTouchtimeoutctrlType configure touch controller
type RegisterTouchtimeoutctrlType uint32

func (r *RegisterTouchtimeoutctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTouchtimeoutctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTouchtimeoutctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTouchtimeoutctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTouchtimeoutctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTouchtimeoutctrlFieldTouchtimeoutnumShift = 0
	RegisterTouchtimeoutctrlFieldTouchtimeoutnumMask  = 0x3fffff
)

// GetTouchtimeoutnum configure touch timerout time
func (r *RegisterTouchtimeoutctrlType) GetTouchtimeoutnum() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTouchtimeoutctrlFieldTouchtimeoutnumMask) >> RegisterTouchtimeoutctrlFieldTouchtimeoutnumShift)
}

// SetTouchtimeoutnum configure touch timerout time
func (r *RegisterTouchtimeoutctrlType) SetTouchtimeoutnum(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchtimeoutctrlFieldTouchtimeoutnumMask)|(uint32(value)<<RegisterTouchtimeoutctrlFieldTouchtimeoutnumShift))
}

const (
	RegisterTouchtimeoutctrlFieldTouchtimeoutenShift = 22
	RegisterTouchtimeoutctrlFieldTouchtimeoutenMask  = 0x400000
)

// GetTouchtimeouten enable touch timerout
func (r *RegisterTouchtimeoutctrlType) GetTouchtimeouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchtimeoutctrlFieldTouchtimeoutenMask) != 0
}

// SetTouchtimeouten enable touch timerout
func (r *RegisterTouchtimeoutctrlType) SetTouchtimeouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchtimeoutctrlFieldTouchtimeoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchtimeoutctrlFieldTouchtimeoutenMask)
	}
}

// RegisterSlprejectcauseType get reject casue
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

// RegisterOption1Type rtc common configure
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

// GetForcedownloadboot force chip entry download boot by sw
func (r *RegisterOption1Type) GetForcedownloadboot() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOption1FieldForcedownloadbootMask) != 0
}

// SetForcedownloadboot force chip entry download boot by sw
func (r *RegisterOption1Type) SetForcedownloadboot(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOption1FieldForcedownloadbootMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOption1FieldForcedownloadbootMask)
	}
}

// RegisterSlpwakeupcauseType get wakeup cause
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

// RegisterUlpcptimer1Type configure ulp sleep time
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

// RegisterIntenartcw1tsType oneset rtc interrupt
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
	RegisterIntenartcw1tsFieldSdioidleintenaw1tsShift = 2
	RegisterIntenartcw1tsFieldSdioidleintenaw1tsMask  = 0x4
)

// SetSdioidleintenaw1ts enable SDIO idle interrupt
func (r *RegisterIntenartcw1tsType) SetSdioidleintenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tsFieldSdioidleintenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tsFieldSdioidleintenaw1tsMask)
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
	RegisterIntenartcw1tsFieldTouchscandoneintenaw1tsShift = 4
	RegisterIntenartcw1tsFieldTouchscandoneintenaw1tsMask  = 0x10
)

// SetTouchscandoneintenaw1ts enable touch scan done interrupt
func (r *RegisterIntenartcw1tsType) SetTouchscandoneintenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tsFieldTouchscandoneintenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tsFieldTouchscandoneintenaw1tsMask)
	}
}

const (
	RegisterIntenartcw1tsFieldUlpcpintenaw1tsShift = 5
	RegisterIntenartcw1tsFieldUlpcpintenaw1tsMask  = 0x20
)

// SetUlpcpintenaw1ts enable ULP-coprocessor interrupt
func (r *RegisterIntenartcw1tsType) SetUlpcpintenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tsFieldUlpcpintenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tsFieldUlpcpintenaw1tsMask)
	}
}

const (
	RegisterIntenartcw1tsFieldTouchdoneintenaw1tsShift = 6
	RegisterIntenartcw1tsFieldTouchdoneintenaw1tsMask  = 0x40
)

// SetTouchdoneintenaw1ts enable touch done interrupt
func (r *RegisterIntenartcw1tsType) SetTouchdoneintenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tsFieldTouchdoneintenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tsFieldTouchdoneintenaw1tsMask)
	}
}

const (
	RegisterIntenartcw1tsFieldTouchactiveintenaw1tsShift = 7
	RegisterIntenartcw1tsFieldTouchactiveintenaw1tsMask  = 0x80
)

// SetTouchactiveintenaw1ts enable touch active interrupt
func (r *RegisterIntenartcw1tsType) SetTouchactiveintenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tsFieldTouchactiveintenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tsFieldTouchactiveintenaw1tsMask)
	}
}

const (
	RegisterIntenartcw1tsFieldTouchinactiveintenaw1tsShift = 8
	RegisterIntenartcw1tsFieldTouchinactiveintenaw1tsMask  = 0x100
)

// SetTouchinactiveintenaw1ts enable touch inactive interrupt
func (r *RegisterIntenartcw1tsType) SetTouchinactiveintenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tsFieldTouchinactiveintenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tsFieldTouchinactiveintenaw1tsMask)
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
	RegisterIntenartcw1tsFieldSaradc1intenaw1tsShift = 11
	RegisterIntenartcw1tsFieldSaradc1intenaw1tsMask  = 0x800
)

// SetSaradc1intenaw1ts enable saradc1 interrupt
func (r *RegisterIntenartcw1tsType) SetSaradc1intenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tsFieldSaradc1intenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tsFieldSaradc1intenaw1tsMask)
	}
}

const (
	RegisterIntenartcw1tsFieldTsensintenaw1tsShift = 12
	RegisterIntenartcw1tsFieldTsensintenaw1tsMask  = 0x1000
)

// SetTsensintenaw1ts enable tsens interrupt
func (r *RegisterIntenartcw1tsType) SetTsensintenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tsFieldTsensintenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tsFieldTsensintenaw1tsMask)
	}
}

const (
	RegisterIntenartcw1tsFieldCocpuintenaw1tsShift = 13
	RegisterIntenartcw1tsFieldCocpuintenaw1tsMask  = 0x2000
)

// SetCocpuintenaw1ts enable riscV cocpu interrupt
func (r *RegisterIntenartcw1tsType) SetCocpuintenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tsFieldCocpuintenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tsFieldCocpuintenaw1tsMask)
	}
}

const (
	RegisterIntenartcw1tsFieldSaradc2intenaw1tsShift = 14
	RegisterIntenartcw1tsFieldSaradc2intenaw1tsMask  = 0x4000
)

// SetSaradc2intenaw1ts enable saradc2 interrupt
func (r *RegisterIntenartcw1tsType) SetSaradc2intenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tsFieldSaradc2intenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tsFieldSaradc2intenaw1tsMask)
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
	RegisterIntenartcw1tsFieldCocputrapintenaw1tsShift = 17
	RegisterIntenartcw1tsFieldCocputrapintenaw1tsMask  = 0x20000
)

// SetCocputrapintenaw1ts enable cocpu trap interrupt
func (r *RegisterIntenartcw1tsType) SetCocputrapintenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tsFieldCocputrapintenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tsFieldCocputrapintenaw1tsMask)
	}
}

const (
	RegisterIntenartcw1tsFieldTouchtimeoutintenaw1tsShift = 18
	RegisterIntenartcw1tsFieldTouchtimeoutintenaw1tsMask  = 0x40000
)

// SetTouchtimeoutintenaw1ts enable touch timeout interrupt
func (r *RegisterIntenartcw1tsType) SetTouchtimeoutintenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tsFieldTouchtimeoutintenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tsFieldTouchtimeoutintenaw1tsMask)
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
	RegisterIntenartcw1tsFieldTouchapproachloopdoneintenaw1tsShift = 20
	RegisterIntenartcw1tsFieldTouchapproachloopdoneintenaw1tsMask  = 0x100000
)

// SetTouchapproachloopdoneintenaw1ts enbale touch approach_loop done interrupt
func (r *RegisterIntenartcw1tsType) SetTouchapproachloopdoneintenaw1ts(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tsFieldTouchapproachloopdoneintenaw1tsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tsFieldTouchapproachloopdoneintenaw1tsMask)
	}
}

// RegisterIntenartcw1tcType oneset clr rtc interrupt enable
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

// SetSlpwakeupintenaw1tc enable sleep wakeup interrupt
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

// SetSlprejectintenaw1tc enable sleep reject interrupt
func (r *RegisterIntenartcw1tcType) SetSlprejectintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tcFieldSlprejectintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tcFieldSlprejectintenaw1tcMask)
	}
}

const (
	RegisterIntenartcw1tcFieldSdioidleintenaw1tcShift = 2
	RegisterIntenartcw1tcFieldSdioidleintenaw1tcMask  = 0x4
)

// SetSdioidleintenaw1tc enable SDIO idle interrupt
func (r *RegisterIntenartcw1tcType) SetSdioidleintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tcFieldSdioidleintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tcFieldSdioidleintenaw1tcMask)
	}
}

const (
	RegisterIntenartcw1tcFieldWdtintenaw1tcShift = 3
	RegisterIntenartcw1tcFieldWdtintenaw1tcMask  = 0x8
)

// SetWdtintenaw1tc enable RTC WDT interrupt
func (r *RegisterIntenartcw1tcType) SetWdtintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tcFieldWdtintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tcFieldWdtintenaw1tcMask)
	}
}

const (
	RegisterIntenartcw1tcFieldTouchscandoneintenaw1tcShift = 4
	RegisterIntenartcw1tcFieldTouchscandoneintenaw1tcMask  = 0x10
)

// SetTouchscandoneintenaw1tc enable touch scan done interrupt
func (r *RegisterIntenartcw1tcType) SetTouchscandoneintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tcFieldTouchscandoneintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tcFieldTouchscandoneintenaw1tcMask)
	}
}

const (
	RegisterIntenartcw1tcFieldUlpcpintenaw1tcShift = 5
	RegisterIntenartcw1tcFieldUlpcpintenaw1tcMask  = 0x20
)

// SetUlpcpintenaw1tc enable ULP-coprocessor interrupt
func (r *RegisterIntenartcw1tcType) SetUlpcpintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tcFieldUlpcpintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tcFieldUlpcpintenaw1tcMask)
	}
}

const (
	RegisterIntenartcw1tcFieldTouchdoneintenaw1tcShift = 6
	RegisterIntenartcw1tcFieldTouchdoneintenaw1tcMask  = 0x40
)

// SetTouchdoneintenaw1tc enable touch done interrupt
func (r *RegisterIntenartcw1tcType) SetTouchdoneintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tcFieldTouchdoneintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tcFieldTouchdoneintenaw1tcMask)
	}
}

const (
	RegisterIntenartcw1tcFieldTouchactiveintenaw1tcShift = 7
	RegisterIntenartcw1tcFieldTouchactiveintenaw1tcMask  = 0x80
)

// SetTouchactiveintenaw1tc enable touch active interrupt
func (r *RegisterIntenartcw1tcType) SetTouchactiveintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tcFieldTouchactiveintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tcFieldTouchactiveintenaw1tcMask)
	}
}

const (
	RegisterIntenartcw1tcFieldTouchinactiveintenaw1tcShift = 8
	RegisterIntenartcw1tcFieldTouchinactiveintenaw1tcMask  = 0x100
)

// SetTouchinactiveintenaw1tc enable touch inactive interrupt
func (r *RegisterIntenartcw1tcType) SetTouchinactiveintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tcFieldTouchinactiveintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tcFieldTouchinactiveintenaw1tcMask)
	}
}

const (
	RegisterIntenartcw1tcFieldBrownoutintenaw1tcShift = 9
	RegisterIntenartcw1tcFieldBrownoutintenaw1tcMask  = 0x200
)

// SetBrownoutintenaw1tc enable brown out interrupt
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

// SetMaintimerintenaw1tc enable RTC main timer interrupt
func (r *RegisterIntenartcw1tcType) SetMaintimerintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tcFieldMaintimerintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tcFieldMaintimerintenaw1tcMask)
	}
}

const (
	RegisterIntenartcw1tcFieldSaradc1intenaw1tcShift = 11
	RegisterIntenartcw1tcFieldSaradc1intenaw1tcMask  = 0x800
)

// SetSaradc1intenaw1tc enable saradc1 interrupt
func (r *RegisterIntenartcw1tcType) SetSaradc1intenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tcFieldSaradc1intenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tcFieldSaradc1intenaw1tcMask)
	}
}

const (
	RegisterIntenartcw1tcFieldTsensintenaw1tcShift = 12
	RegisterIntenartcw1tcFieldTsensintenaw1tcMask  = 0x1000
)

// SetTsensintenaw1tc enable tsens interrupt
func (r *RegisterIntenartcw1tcType) SetTsensintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tcFieldTsensintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tcFieldTsensintenaw1tcMask)
	}
}

const (
	RegisterIntenartcw1tcFieldCocpuintenaw1tcShift = 13
	RegisterIntenartcw1tcFieldCocpuintenaw1tcMask  = 0x2000
)

// SetCocpuintenaw1tc enable riscV cocpu interrupt
func (r *RegisterIntenartcw1tcType) SetCocpuintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tcFieldCocpuintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tcFieldCocpuintenaw1tcMask)
	}
}

const (
	RegisterIntenartcw1tcFieldSaradc2intenaw1tcShift = 14
	RegisterIntenartcw1tcFieldSaradc2intenaw1tcMask  = 0x4000
)

// SetSaradc2intenaw1tc enable saradc2 interrupt
func (r *RegisterIntenartcw1tcType) SetSaradc2intenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tcFieldSaradc2intenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tcFieldSaradc2intenaw1tcMask)
	}
}

const (
	RegisterIntenartcw1tcFieldSwdintenaw1tcShift = 15
	RegisterIntenartcw1tcFieldSwdintenaw1tcMask  = 0x8000
)

// SetSwdintenaw1tc enable super watch dog interrupt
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

// SetXtal32kdeadintenaw1tc enable xtal32k_dead interrupt
func (r *RegisterIntenartcw1tcType) SetXtal32kdeadintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tcFieldXtal32kdeadintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tcFieldXtal32kdeadintenaw1tcMask)
	}
}

const (
	RegisterIntenartcw1tcFieldCocputrapintenaw1tcShift = 17
	RegisterIntenartcw1tcFieldCocputrapintenaw1tcMask  = 0x20000
)

// SetCocputrapintenaw1tc enable cocpu trap interrupt
func (r *RegisterIntenartcw1tcType) SetCocputrapintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tcFieldCocputrapintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tcFieldCocputrapintenaw1tcMask)
	}
}

const (
	RegisterIntenartcw1tcFieldTouchtimeoutintenaw1tcShift = 18
	RegisterIntenartcw1tcFieldTouchtimeoutintenaw1tcMask  = 0x40000
)

// SetTouchtimeoutintenaw1tc enable touch timeout interrupt
func (r *RegisterIntenartcw1tcType) SetTouchtimeoutintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tcFieldTouchtimeoutintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tcFieldTouchtimeoutintenaw1tcMask)
	}
}

const (
	RegisterIntenartcw1tcFieldGlitchdetintenaw1tcShift = 19
	RegisterIntenartcw1tcFieldGlitchdetintenaw1tcMask  = 0x80000
)

// SetGlitchdetintenaw1tc enbale gitch det interrupt
func (r *RegisterIntenartcw1tcType) SetGlitchdetintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tcFieldGlitchdetintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tcFieldGlitchdetintenaw1tcMask)
	}
}

const (
	RegisterIntenartcw1tcFieldTouchapproachloopdoneintenaw1tcShift = 20
	RegisterIntenartcw1tcFieldTouchapproachloopdoneintenaw1tcMask  = 0x100000
)

// SetTouchapproachloopdoneintenaw1tc enbale touch approach_loop done interrupt
func (r *RegisterIntenartcw1tcType) SetTouchapproachloopdoneintenaw1tc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcw1tcFieldTouchapproachloopdoneintenaw1tcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcw1tcFieldTouchapproachloopdoneintenaw1tcMask)
	}
}

// RegisterRetentionctrlType configure retention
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
	RegisterRetentionctrlFieldRetentiontagmodeShift = 10
	RegisterRetentionctrlFieldRetentiontagmodeMask  = 0x3c00
)

// GetRetentiontagmode No public
func (r *RegisterRetentionctrlType) GetRetentiontagmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRetentionctrlFieldRetentiontagmodeMask) >> RegisterRetentionctrlFieldRetentiontagmodeShift)
}

// SetRetentiontagmode No public
func (r *RegisterRetentionctrlType) SetRetentiontagmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRetentionctrlFieldRetentiontagmodeMask)|(uint32(value)<<RegisterRetentionctrlFieldRetentiontagmodeShift))
}

const (
	RegisterRetentionctrlFieldRetentiontargetShift = 14
	RegisterRetentionctrlFieldRetentiontargetMask  = 0xc000
)

// GetRetentiontarget congfigure retention target cpu and/or tag
func (r *RegisterRetentionctrlType) GetRetentiontarget() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRetentionctrlFieldRetentiontargetMask) >> RegisterRetentionctrlFieldRetentiontargetShift)
}

// SetRetentiontarget congfigure retention target cpu and/or tag
func (r *RegisterRetentionctrlType) SetRetentiontarget(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRetentionctrlFieldRetentiontargetMask)|(uint32(value)<<RegisterRetentionctrlFieldRetentiontargetShift))
}

const (
	RegisterRetentionctrlFieldRetentionclkselShift = 16
	RegisterRetentionctrlFieldRetentionclkselMask  = 0x10000
)

// GetRetentionclksel No public
func (r *RegisterRetentionctrlType) GetRetentionclksel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRetentionctrlFieldRetentionclkselMask) != 0
}

// SetRetentionclksel No public
func (r *RegisterRetentionctrlType) SetRetentionclksel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRetentionctrlFieldRetentionclkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRetentionctrlFieldRetentionclkselMask)
	}
}

const (
	RegisterRetentionctrlFieldRetentiondonewaitShift = 17
	RegisterRetentionctrlFieldRetentiondonewaitMask  = 0xe0000
)

// GetRetentiondonewait wait retention done cycle
func (r *RegisterRetentionctrlType) GetRetentiondonewait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRetentionctrlFieldRetentiondonewaitMask) >> RegisterRetentionctrlFieldRetentiondonewaitShift)
}

// SetRetentiondonewait wait retention done cycle
func (r *RegisterRetentionctrlType) SetRetentiondonewait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRetentionctrlFieldRetentiondonewaitMask)|(uint32(value)<<RegisterRetentionctrlFieldRetentiondonewaitShift))
}

const (
	RegisterRetentionctrlFieldRetentionclkoffwaitShift = 20
	RegisterRetentionctrlFieldRetentionclkoffwaitMask  = 0xf00000
)

// GetRetentionclkoffwait wait clk off cycle
func (r *RegisterRetentionctrlType) GetRetentionclkoffwait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRetentionctrlFieldRetentionclkoffwaitMask) >> RegisterRetentionctrlFieldRetentionclkoffwaitShift)
}

// SetRetentionclkoffwait wait clk off cycle
func (r *RegisterRetentionctrlType) SetRetentionclkoffwait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRetentionctrlFieldRetentionclkoffwaitMask)|(uint32(value)<<RegisterRetentionctrlFieldRetentionclkoffwaitShift))
}

const (
	RegisterRetentionctrlFieldRetentionenShift = 24
	RegisterRetentionctrlFieldRetentionenMask  = 0x1000000
)

// GetRetentionen enable retention
func (r *RegisterRetentionctrlType) GetRetentionen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRetentionctrlFieldRetentionenMask) != 0
}

// SetRetentionen enable retention
func (r *RegisterRetentionctrlType) SetRetentionen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRetentionctrlFieldRetentionenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRetentionctrlFieldRetentionenMask)
	}
}

const (
	RegisterRetentionctrlFieldRetentionwaitShift = 25
	RegisterRetentionctrlFieldRetentionwaitMask  = 0xfe000000
)

// GetRetentionwait wait cycles for rention operation
func (r *RegisterRetentionctrlType) GetRetentionwait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRetentionctrlFieldRetentionwaitMask) >> RegisterRetentionctrlFieldRetentionwaitShift)
}

// SetRetentionwait wait cycles for rention operation
func (r *RegisterRetentionctrlType) SetRetentionwait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRetentionctrlFieldRetentionwaitMask)|(uint32(value)<<RegisterRetentionctrlFieldRetentionwaitShift))
}

// RegisterPgctrlType configure power glitch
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

// GetPowerglitchdsense GLITCH_DSENSE
func (r *RegisterPgctrlType) GetPowerglitchdsense() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPgctrlFieldPowerglitchdsenseMask) >> RegisterPgctrlFieldPowerglitchdsenseShift)
}

// SetPowerglitchdsense GLITCH_DSENSE
func (r *RegisterPgctrlType) SetPowerglitchdsense(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPgctrlFieldPowerglitchdsenseMask)|(uint32(value)<<RegisterPgctrlFieldPowerglitchdsenseShift))
}

const (
	RegisterPgctrlFieldPowerglitchforcepdShift = 28
	RegisterPgctrlFieldPowerglitchforcepdMask  = 0x10000000
)

// GetPowerglitchforcepd force power glitch disable
func (r *RegisterPgctrlType) GetPowerglitchforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPgctrlFieldPowerglitchforcepdMask) != 0
}

// SetPowerglitchforcepd force power glitch disable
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

// GetPowerglitchforcepu force power glitch enable
func (r *RegisterPgctrlType) GetPowerglitchforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPgctrlFieldPowerglitchforcepuMask) != 0
}

// SetPowerglitchforcepu force power glitch enable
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

// GetPowerglitchefusesel select use analog fib signal
func (r *RegisterPgctrlType) GetPowerglitchefusesel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPgctrlFieldPowerglitchefuseselMask) != 0
}

// SetPowerglitchefusesel select use analog fib signal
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

// RegisterFibselType No public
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

// GetFibsel No public
func (r *RegisterFibselType) GetFibsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFibselFieldFibselMask) >> RegisterFibselFieldFibselShift)
}

// SetFibsel No public
func (r *RegisterFibselType) SetFibsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFibselFieldFibselMask)|(uint32(value)<<RegisterFibselFieldFibselShift))
}

// RegisterTouchdacType configure touch dac
type RegisterTouchdacType uint32

func (r *RegisterTouchdacType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTouchdacType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTouchdacType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTouchdacType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTouchdacType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTouchdacFieldTouchpad9dacShift = 2
	RegisterTouchdacFieldTouchpad9dacMask  = 0x1c
)

// GetTouchpad9dac configure touch pad dac9
func (r *RegisterTouchdacType) GetTouchpad9dac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchdacFieldTouchpad9dacMask) >> RegisterTouchdacFieldTouchpad9dacShift)
}

// SetTouchpad9dac configure touch pad dac9
func (r *RegisterTouchdacType) SetTouchpad9dac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchdacFieldTouchpad9dacMask)|(uint32(value)<<RegisterTouchdacFieldTouchpad9dacShift))
}

const (
	RegisterTouchdacFieldTouchpad8dacShift = 5
	RegisterTouchdacFieldTouchpad8dacMask  = 0xe0
)

// GetTouchpad8dac configure touch pad dac8
func (r *RegisterTouchdacType) GetTouchpad8dac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchdacFieldTouchpad8dacMask) >> RegisterTouchdacFieldTouchpad8dacShift)
}

// SetTouchpad8dac configure touch pad dac8
func (r *RegisterTouchdacType) SetTouchpad8dac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchdacFieldTouchpad8dacMask)|(uint32(value)<<RegisterTouchdacFieldTouchpad8dacShift))
}

const (
	RegisterTouchdacFieldTouchpad7dacShift = 8
	RegisterTouchdacFieldTouchpad7dacMask  = 0x700
)

// GetTouchpad7dac configure touch pad dac7
func (r *RegisterTouchdacType) GetTouchpad7dac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchdacFieldTouchpad7dacMask) >> RegisterTouchdacFieldTouchpad7dacShift)
}

// SetTouchpad7dac configure touch pad dac7
func (r *RegisterTouchdacType) SetTouchpad7dac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchdacFieldTouchpad7dacMask)|(uint32(value)<<RegisterTouchdacFieldTouchpad7dacShift))
}

const (
	RegisterTouchdacFieldTouchpad6dacShift = 11
	RegisterTouchdacFieldTouchpad6dacMask  = 0x3800
)

// GetTouchpad6dac configure touch pad dac6
func (r *RegisterTouchdacType) GetTouchpad6dac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchdacFieldTouchpad6dacMask) >> RegisterTouchdacFieldTouchpad6dacShift)
}

// SetTouchpad6dac configure touch pad dac6
func (r *RegisterTouchdacType) SetTouchpad6dac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchdacFieldTouchpad6dacMask)|(uint32(value)<<RegisterTouchdacFieldTouchpad6dacShift))
}

const (
	RegisterTouchdacFieldTouchpad5dacShift = 14
	RegisterTouchdacFieldTouchpad5dacMask  = 0x1c000
)

// GetTouchpad5dac configure touch pad dac5
func (r *RegisterTouchdacType) GetTouchpad5dac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchdacFieldTouchpad5dacMask) >> RegisterTouchdacFieldTouchpad5dacShift)
}

// SetTouchpad5dac configure touch pad dac5
func (r *RegisterTouchdacType) SetTouchpad5dac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchdacFieldTouchpad5dacMask)|(uint32(value)<<RegisterTouchdacFieldTouchpad5dacShift))
}

const (
	RegisterTouchdacFieldTouchpad4dacShift = 17
	RegisterTouchdacFieldTouchpad4dacMask  = 0xe0000
)

// GetTouchpad4dac configure touch pad dac4
func (r *RegisterTouchdacType) GetTouchpad4dac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchdacFieldTouchpad4dacMask) >> RegisterTouchdacFieldTouchpad4dacShift)
}

// SetTouchpad4dac configure touch pad dac4
func (r *RegisterTouchdacType) SetTouchpad4dac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchdacFieldTouchpad4dacMask)|(uint32(value)<<RegisterTouchdacFieldTouchpad4dacShift))
}

const (
	RegisterTouchdacFieldTouchpad3dacShift = 20
	RegisterTouchdacFieldTouchpad3dacMask  = 0x700000
)

// GetTouchpad3dac configure touch pad dac3
func (r *RegisterTouchdacType) GetTouchpad3dac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchdacFieldTouchpad3dacMask) >> RegisterTouchdacFieldTouchpad3dacShift)
}

// SetTouchpad3dac configure touch pad dac3
func (r *RegisterTouchdacType) SetTouchpad3dac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchdacFieldTouchpad3dacMask)|(uint32(value)<<RegisterTouchdacFieldTouchpad3dacShift))
}

const (
	RegisterTouchdacFieldTouchpad2dacShift = 23
	RegisterTouchdacFieldTouchpad2dacMask  = 0x3800000
)

// GetTouchpad2dac configure touch pad dac2
func (r *RegisterTouchdacType) GetTouchpad2dac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchdacFieldTouchpad2dacMask) >> RegisterTouchdacFieldTouchpad2dacShift)
}

// SetTouchpad2dac configure touch pad dac2
func (r *RegisterTouchdacType) SetTouchpad2dac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchdacFieldTouchpad2dacMask)|(uint32(value)<<RegisterTouchdacFieldTouchpad2dacShift))
}

const (
	RegisterTouchdacFieldTouchpad1dacShift = 26
	RegisterTouchdacFieldTouchpad1dacMask  = 0x1c000000
)

// GetTouchpad1dac configure touch pad dac1
func (r *RegisterTouchdacType) GetTouchpad1dac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchdacFieldTouchpad1dacMask) >> RegisterTouchdacFieldTouchpad1dacShift)
}

// SetTouchpad1dac configure touch pad dac1
func (r *RegisterTouchdacType) SetTouchpad1dac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchdacFieldTouchpad1dacMask)|(uint32(value)<<RegisterTouchdacFieldTouchpad1dacShift))
}

const (
	RegisterTouchdacFieldTouchpad0dacShift = 29
	RegisterTouchdacFieldTouchpad0dacMask  = 0xe0000000
)

// GetTouchpad0dac configure touch pad dac0
func (r *RegisterTouchdacType) GetTouchpad0dac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchdacFieldTouchpad0dacMask) >> RegisterTouchdacFieldTouchpad0dacShift)
}

// SetTouchpad0dac configure touch pad dac0
func (r *RegisterTouchdacType) SetTouchpad0dac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchdacFieldTouchpad0dacMask)|(uint32(value)<<RegisterTouchdacFieldTouchpad0dacShift))
}

// RegisterTouchdac1Type configure touch dac
type RegisterTouchdac1Type uint32

func (r *RegisterTouchdac1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTouchdac1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTouchdac1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTouchdac1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTouchdac1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTouchdac1FieldTouchpad14dacShift = 17
	RegisterTouchdac1FieldTouchpad14dacMask  = 0xe0000
)

// GetTouchpad14dac configure touch pad dac14
func (r *RegisterTouchdac1Type) GetTouchpad14dac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchdac1FieldTouchpad14dacMask) >> RegisterTouchdac1FieldTouchpad14dacShift)
}

// SetTouchpad14dac configure touch pad dac14
func (r *RegisterTouchdac1Type) SetTouchpad14dac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchdac1FieldTouchpad14dacMask)|(uint32(value)<<RegisterTouchdac1FieldTouchpad14dacShift))
}

const (
	RegisterTouchdac1FieldTouchpad13dacShift = 20
	RegisterTouchdac1FieldTouchpad13dacMask  = 0x700000
)

// GetTouchpad13dac configure touch pad dac13
func (r *RegisterTouchdac1Type) GetTouchpad13dac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchdac1FieldTouchpad13dacMask) >> RegisterTouchdac1FieldTouchpad13dacShift)
}

// SetTouchpad13dac configure touch pad dac13
func (r *RegisterTouchdac1Type) SetTouchpad13dac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchdac1FieldTouchpad13dacMask)|(uint32(value)<<RegisterTouchdac1FieldTouchpad13dacShift))
}

const (
	RegisterTouchdac1FieldTouchpad12dacShift = 23
	RegisterTouchdac1FieldTouchpad12dacMask  = 0x3800000
)

// GetTouchpad12dac configure touch pad dac12
func (r *RegisterTouchdac1Type) GetTouchpad12dac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchdac1FieldTouchpad12dacMask) >> RegisterTouchdac1FieldTouchpad12dacShift)
}

// SetTouchpad12dac configure touch pad dac12
func (r *RegisterTouchdac1Type) SetTouchpad12dac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchdac1FieldTouchpad12dacMask)|(uint32(value)<<RegisterTouchdac1FieldTouchpad12dacShift))
}

const (
	RegisterTouchdac1FieldTouchpad11dacShift = 26
	RegisterTouchdac1FieldTouchpad11dacMask  = 0x1c000000
)

// GetTouchpad11dac configure touch pad dac11
func (r *RegisterTouchdac1Type) GetTouchpad11dac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchdac1FieldTouchpad11dacMask) >> RegisterTouchdac1FieldTouchpad11dacShift)
}

// SetTouchpad11dac configure touch pad dac11
func (r *RegisterTouchdac1Type) SetTouchpad11dac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchdac1FieldTouchpad11dacMask)|(uint32(value)<<RegisterTouchdac1FieldTouchpad11dacShift))
}

const (
	RegisterTouchdac1FieldTouchpad10dacShift = 29
	RegisterTouchdac1FieldTouchpad10dacMask  = 0xe0000000
)

// GetTouchpad10dac configure touch pad dac10
func (r *RegisterTouchdac1Type) GetTouchpad10dac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchdac1FieldTouchpad10dacMask) >> RegisterTouchdac1FieldTouchpad10dacShift)
}

// SetTouchpad10dac configure touch pad dac10
func (r *RegisterTouchdac1Type) SetTouchpad10dac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchdac1FieldTouchpad10dacMask)|(uint32(value)<<RegisterTouchdac1FieldTouchpad10dacShift))
}

// RegisterCocpudisableType configure ulp diable
type RegisterCocpudisableType uint32

func (r *RegisterCocpudisableType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCocpudisableType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCocpudisableType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCocpudisableType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCocpudisableType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCocpudisableFieldDisablertccpuShift = 31
	RegisterCocpudisableFieldDisablertccpuMask  = 0x80000000
)

// GetDisablertccpu configure ulp diable
func (r *RegisterCocpudisableType) GetDisablertccpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCocpudisableFieldDisablertccpuMask) != 0
}

// SetDisablertccpu configure ulp diable
func (r *RegisterCocpudisableType) SetDisablertccpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCocpudisableFieldDisablertccpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCocpudisableFieldDisablertccpuMask)
	}
}

// RegisterDateType version register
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

// GetDate version register
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate version register
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
