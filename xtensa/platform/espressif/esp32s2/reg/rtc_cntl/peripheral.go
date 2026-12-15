//go:build xtensa && lx7 && esp32s2

package rtc_cntl

import (
	"unsafe"
	"volatile"
)

var (
	RtcCntl = (*_rtcCntl)(unsafe.Pointer(uintptr(0x3f408000)))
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
	Reg              RegisterRegType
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
	Options1         RegisterOptions1Type
	Slpwakeupcause   RegisterSlpwakeupcauseType
	Ulpcptimer1      RegisterUlpcptimer1Type
	_                [4]byte
	Date             RegisterDateType
}

// RegisterOptions0Type Sets the power options of crystal and PLL clocks, and initiates reset by software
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

// GetSwstallappcpuc0 {reg_sw_stall_appcpu_c1[5:0] , reg_sw_stall_appcpu_c0[1:0]} == 0x86 will stall APP CPU
func (r *RegisterOptions0Type) GetSwstallappcpuc0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldSwstallappcpuc0Mask) >> RegisterOptions0FieldSwstallappcpuc0Shift)
}

// SetSwstallappcpuc0 {reg_sw_stall_appcpu_c1[5:0] , reg_sw_stall_appcpu_c0[1:0]} == 0x86 will stall APP CPU
func (r *RegisterOptions0Type) SetSwstallappcpuc0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldSwstallappcpuc0Mask)|(uint32(value)<<RegisterOptions0FieldSwstallappcpuc0Shift))
}

const (
	RegisterOptions0FieldSwstallprocpuc0Shift = 2
	RegisterOptions0FieldSwstallprocpuc0Mask  = 0xc
)

// GetSwstallprocpuc0 When RTC_CNTL_REG_SW_STALL_PROCPU_C1 is configured to 0x21, setting this bit to 0x2 stalls the CPU by SW.
func (r *RegisterOptions0Type) GetSwstallprocpuc0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldSwstallprocpuc0Mask) >> RegisterOptions0FieldSwstallprocpuc0Shift)
}

// SetSwstallprocpuc0 When RTC_CNTL_REG_SW_STALL_PROCPU_C1 is configured to 0x21, setting this bit to 0x2 stalls the CPU by SW.
func (r *RegisterOptions0Type) SetSwstallprocpuc0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldSwstallprocpuc0Mask)|(uint32(value)<<RegisterOptions0FieldSwstallprocpuc0Shift))
}

const (
	RegisterOptions0FieldSwappcpurstShift = 4
	RegisterOptions0FieldSwappcpurstMask  = 0x10
)

// SetSwappcpurst APP CPU SW reset. (Note, we don’t have APP CPU for ESP32-S2)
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

// SetSwprocpurst Set this bit to reset the CPU by SW.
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

// GetBbi2cforcepd Set this bit to FPD BB_I2C.
func (r *RegisterOptions0Type) GetBbi2cforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldBbi2cforcepdMask) != 0
}

// SetBbi2cforcepd Set this bit to FPD BB_I2C.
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

// GetBbi2cforcepu Set this bit to FPU BB_I2C.
func (r *RegisterOptions0Type) GetBbi2cforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldBbi2cforcepuMask) != 0
}

// SetBbi2cforcepu Set this bit to FPU BB_I2C.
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

// GetBbplli2cforcepd Set this bit to FPD BB_PLL _I2C.
func (r *RegisterOptions0Type) GetBbplli2cforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldBbplli2cforcepdMask) != 0
}

// SetBbplli2cforcepd Set this bit to FPD BB_PLL _I2C.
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

// GetBbplli2cforcepu Set this bit to FPU BB_PLL _I2C.
func (r *RegisterOptions0Type) GetBbplli2cforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldBbplli2cforcepuMask) != 0
}

// SetBbplli2cforcepu Set this bit to FPU BB_PLL _I2C.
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

// GetBbpllforcepd Set this bit to FPD BB_PLL.
func (r *RegisterOptions0Type) GetBbpllforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldBbpllforcepdMask) != 0
}

// SetBbpllforcepd Set this bit to FPD BB_PLL.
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

// GetBbpllforcepu Set this bit to FPU BB_PLL.
func (r *RegisterOptions0Type) GetBbpllforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldBbpllforcepuMask) != 0
}

// SetBbpllforcepu Set this bit to FPU BB_PLL.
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

// GetXtlforcepd Set this bit to FPD the crystal oscillator.
func (r *RegisterOptions0Type) GetXtlforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldXtlforcepdMask) != 0
}

// SetXtlforcepd Set this bit to FPD the crystal oscillator.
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

// GetXtlforcepu Set this bit to FPU the crystal oscillator.
func (r *RegisterOptions0Type) GetXtlforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldXtlforcepuMask) != 0
}

// SetXtlforcepu Set this bit to FPU the crystal oscillator.
func (r *RegisterOptions0Type) SetXtlforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOptions0FieldXtlforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldXtlforcepuMask)
	}
}

const (
	RegisterOptions0FieldXtlforceisoShift = 23
	RegisterOptions0FieldXtlforceisoMask  = 0x800000
)

func (r *RegisterOptions0Type) GetXtlforceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldXtlforceisoMask) != 0
}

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

func (r *RegisterOptions0Type) GetPllforceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldPllforceisoMask) != 0
}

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

func (r *RegisterOptions0Type) GetAnalogforceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldAnalogforceisoMask) != 0
}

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

func (r *RegisterOptions0Type) GetXtlforcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldXtlforcenoisoMask) != 0
}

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

func (r *RegisterOptions0Type) GetPllforcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldPllforcenoisoMask) != 0
}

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

func (r *RegisterOptions0Type) GetAnalogforcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldAnalogforcenoisoMask) != 0
}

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

// GetDgwrapforcerst Set this bit to force reset the digital system in deep-sleep.
func (r *RegisterOptions0Type) GetDgwrapforcerst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldDgwrapforcerstMask) != 0
}

// SetDgwrapforcerst Set this bit to force reset the digital system in deep-sleep.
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

// GetDgwrapforcenorst Set this bit to disable force reset to digital system in deep-sleep.
func (r *RegisterOptions0Type) GetDgwrapforcenorst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldDgwrapforcenorstMask) != 0
}

// SetDgwrapforcenorst Set this bit to disable force reset to digital system in deep-sleep.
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

// SetSwsysrst Set this bit to reset the system via SW.
func (r *RegisterOptions0Type) SetSwsysrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOptions0FieldSwsysrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldSwsysrstMask)
	}
}

// RegisterSlptimer0Type RTC timer threshold register 0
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

// GetSlpvallo Sets the lower 32 bits of the trigger threshold for the RTC timer.
func (r *RegisterSlptimer0Type) GetSlpvallo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSlptimer0FieldSlpvalloMask) >> RegisterSlptimer0FieldSlpvalloShift)
}

// SetSlpvallo Sets the lower 32 bits of the trigger threshold for the RTC timer.
func (r *RegisterSlptimer0Type) SetSlpvallo(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlptimer0FieldSlpvalloMask)|(uint32(value)<<RegisterSlptimer0FieldSlpvalloShift))
}

// RegisterSlptimer1Type RTC timer threshold register 1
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

// GetSlpvalhi Sets the higher 16 bits of the trigger threshold for the RTC timer.
func (r *RegisterSlptimer1Type) GetSlpvalhi() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSlptimer1FieldSlpvalhiMask) >> RegisterSlptimer1FieldSlpvalhiShift)
}

// SetSlpvalhi Sets the higher 16 bits of the trigger threshold for the RTC timer.
func (r *RegisterSlptimer1Type) SetSlpvalhi(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlptimer1FieldSlpvalhiMask)|(uint32(value)<<RegisterSlptimer1FieldSlpvalhiShift))
}

const (
	RegisterSlptimer1FieldMaintimeralarmenShift = 16
	RegisterSlptimer1FieldMaintimeralarmenMask  = 0x10000
)

// SetMaintimeralarmen Sets this bit to enable the timer alarm.
func (r *RegisterSlptimer1Type) SetMaintimeralarmen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlptimer1FieldMaintimeralarmenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlptimer1FieldMaintimeralarmenMask)
	}
}

// RegisterTimeupdateType RTC timer update control register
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

// GetTimersysstall Selects the triggering condition for the RTC timer. See details in Table 1-2.
func (r *RegisterTimeupdateType) GetTimersysstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimeupdateFieldTimersysstallMask) != 0
}

// SetTimersysstall Selects the triggering condition for the RTC timer. See details in Table 1-2.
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

// GetTimerxtloff Selects the triggering condition for the RTC timer. See details in Table 1-2.
func (r *RegisterTimeupdateType) GetTimerxtloff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimeupdateFieldTimerxtloffMask) != 0
}

// SetTimerxtloff Selects the triggering condition for the RTC timer. See details in Table 1-2.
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

// GetTimersysrst Selects the triggering condition for the RTC timer. See details in Table 1-2.
func (r *RegisterTimeupdateType) GetTimersysrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimeupdateFieldTimersysrstMask) != 0
}

// SetTimersysrst Selects the triggering condition for the RTC timer. See details in Table 1-2.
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

// SetTimeupdate Selects the triggering condition for the RTC timer. See details in Table 1-2.
func (r *RegisterTimeupdateType) SetTimeupdate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimeupdateFieldTimeupdateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimeupdateFieldTimeupdateMask)
	}
}

// RegisterTimelow0Type Stores the lower 32 bits of RTC timer 0.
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

// GetTimervalue0low Stores the lower 32 bits of RTC timer 0.
func (r *RegisterTimelow0Type) GetTimervalue0low() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTimelow0FieldTimervalue0lowMask) >> RegisterTimelow0FieldTimervalue0lowShift)
}

// RegisterTimehigh0Type Stores the higher 16 bits of RTC timer 0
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

// GetTimervalue0high Stores the higher 16 bits of RTC timer 0.
func (r *RegisterTimehigh0Type) GetTimervalue0high() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimehigh0FieldTimervalue0highMask) >> RegisterTimehigh0FieldTimervalue0highShift)
}

// RegisterState0Type Configures the sleep / reject / wakeup state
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

// SetSwcpuint Sends a SW RTC interrupt to CPU.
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

// SetSlprejectcauseclr Clears the RTC reject-to-sleep cause.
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

// GetApb2rtcbridgesel 1: APB to RTC using bridge 0: APB to RTC using sync
func (r *RegisterState0Type) GetApb2rtcbridgesel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterState0FieldApb2rtcbridgeselMask) != 0
}

// SetApb2rtcbridgesel 1: APB to RTC using bridge 0: APB to RTC using sync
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

// GetSdioactiveind Indicates the SDIO is active.
func (r *RegisterState0Type) GetSdioactiveind() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterState0FieldSdioactiveindMask) != 0
}

const (
	RegisterState0FieldSlpwakeupShift = 29
	RegisterState0FieldSlpwakeupMask  = 0x20000000
)

// GetSlpwakeup Sleep wakeup bit.
func (r *RegisterState0Type) GetSlpwakeup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterState0FieldSlpwakeupMask) != 0
}

// SetSlpwakeup Sleep wakeup bit.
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

// GetSlpreject Sleep reject bit.
func (r *RegisterState0Type) GetSlpreject() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterState0FieldSlprejectMask) != 0
}

// SetSlpreject Sleep reject bit.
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

// GetSleepen Sends the chip to sleep.
func (r *RegisterState0Type) GetSleepen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterState0FieldSleepenMask) != 0
}

// SetSleepen Sends the chip to sleep.
func (r *RegisterState0Type) SetSleepen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterState0FieldSleepenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterState0FieldSleepenMask)
	}
}

// RegisterTimer1Type Configures CPU stall options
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

// GetCpustallen Enables CPU stalling.
func (r *RegisterTimer1Type) GetCpustallen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer1FieldCpustallenMask) != 0
}

// SetCpustallen Enables CPU stalling.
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

// GetCpustallwait Sets the CPU stall waiting cycle (using the RTC fast clock).
func (r *RegisterTimer1Type) GetCpustallwait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer1FieldCpustallwaitMask) >> RegisterTimer1FieldCpustallwaitShift)
}

// SetCpustallwait Sets the CPU stall waiting cycle (using the RTC fast clock).
func (r *RegisterTimer1Type) SetCpustallwait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer1FieldCpustallwaitMask)|(uint32(value)<<RegisterTimer1FieldCpustallwaitShift))
}

const (
	RegisterTimer1FieldCk8mwaitShift = 6
	RegisterTimer1FieldCk8mwaitMask  = 0x3fc0
)

// GetCk8mwait Sets the 8 MHz clock waiting (using the RTC slow clock).
func (r *RegisterTimer1Type) GetCk8mwait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer1FieldCk8mwaitMask) >> RegisterTimer1FieldCk8mwaitShift)
}

// SetCk8mwait Sets the 8 MHz clock waiting (using the RTC slow clock).
func (r *RegisterTimer1Type) SetCk8mwait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer1FieldCk8mwaitMask)|(uint32(value)<<RegisterTimer1FieldCk8mwaitShift))
}

const (
	RegisterTimer1FieldXtlbufwaitShift = 14
	RegisterTimer1FieldXtlbufwaitMask  = 0xffc000
)

// GetXtlbufwait Sets the XTAL waiting cycle (using the RTC slow clock).
func (r *RegisterTimer1Type) GetXtlbufwait() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer1FieldXtlbufwaitMask) >> RegisterTimer1FieldXtlbufwaitShift)
}

// SetXtlbufwait Sets the XTAL waiting cycle (using the RTC slow clock).
func (r *RegisterTimer1Type) SetXtlbufwait(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer1FieldXtlbufwaitMask)|(uint32(value)<<RegisterTimer1FieldXtlbufwaitShift))
}

const (
	RegisterTimer1FieldPllbufwaitShift = 24
	RegisterTimer1FieldPllbufwaitMask  = 0xff000000
)

// GetPllbufwait Sets the PLL waiting cycle (using the RTC slow clock).
func (r *RegisterTimer1Type) GetPllbufwait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer1FieldPllbufwaitMask) >> RegisterTimer1FieldPllbufwaitShift)
}

// SetPllbufwait Sets the PLL waiting cycle (using the RTC slow clock).
func (r *RegisterTimer1Type) SetPllbufwait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer1FieldPllbufwaitMask)|(uint32(value)<<RegisterTimer1FieldPllbufwaitShift))
}

// RegisterTimer2Type Configures RTC slow clock and touch controller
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

// GetUlpcptouchstartwait Sets the waiting cycle (using the RTC slow clock) before the ULP co-processor / touch controller start to work.
func (r *RegisterTimer2Type) GetUlpcptouchstartwait() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer2FieldUlpcptouchstartwaitMask) >> RegisterTimer2FieldUlpcptouchstartwaitShift)
}

// SetUlpcptouchstartwait Sets the waiting cycle (using the RTC slow clock) before the ULP co-processor / touch controller start to work.
func (r *RegisterTimer2Type) SetUlpcptouchstartwait(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer2FieldUlpcptouchstartwaitMask)|(uint32(value)<<RegisterTimer2FieldUlpcptouchstartwaitShift))
}

const (
	RegisterTimer2FieldMintimeck8moffShift = 24
	RegisterTimer2FieldMintimeck8moffMask  = 0xff000000
)

// GetMintimeck8moff Sets the minimal cycle for 8 MHz clock (using the RTC slow clock) when powered down.
func (r *RegisterTimer2Type) GetMintimeck8moff() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer2FieldMintimeck8moffMask) >> RegisterTimer2FieldMintimeck8moffShift)
}

// SetMintimeck8moff Sets the minimal cycle for 8 MHz clock (using the RTC slow clock) when powered down.
func (r *RegisterTimer2Type) SetMintimeck8moff(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer2FieldMintimeck8moffMask)|(uint32(value)<<RegisterTimer2FieldMintimeck8moffShift))
}

// RegisterTimer3Type configure some wait time for power on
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

func (r *RegisterTimer3Type) GetWifiwaittimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer3FieldWifiwaittimerMask) >> RegisterTimer3FieldWifiwaittimerShift)
}

func (r *RegisterTimer3Type) SetWifiwaittimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer3FieldWifiwaittimerMask)|(uint32(value)<<RegisterTimer3FieldWifiwaittimerShift))
}

const (
	RegisterTimer3FieldWifipoweruptimerShift = 9
	RegisterTimer3FieldWifipoweruptimerMask  = 0xfe00
)

func (r *RegisterTimer3Type) GetWifipoweruptimer() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer3FieldWifipoweruptimerMask) >> RegisterTimer3FieldWifipoweruptimerShift)
}

func (r *RegisterTimer3Type) SetWifipoweruptimer(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer3FieldWifipoweruptimerMask)|(uint32(value)<<RegisterTimer3FieldWifipoweruptimerShift))
}

const (
	RegisterTimer3FieldRomramwaittimerShift = 16
	RegisterTimer3FieldRomramwaittimerMask  = 0x1ff0000
)

func (r *RegisterTimer3Type) GetRomramwaittimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer3FieldRomramwaittimerMask) >> RegisterTimer3FieldRomramwaittimerShift)
}

func (r *RegisterTimer3Type) SetRomramwaittimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer3FieldRomramwaittimerMask)|(uint32(value)<<RegisterTimer3FieldRomramwaittimerShift))
}

const (
	RegisterTimer3FieldRomrampoweruptimerShift = 25
	RegisterTimer3FieldRomrampoweruptimerMask  = 0xfe000000
)

func (r *RegisterTimer3Type) GetRomrampoweruptimer() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer3FieldRomrampoweruptimerMask) >> RegisterTimer3FieldRomrampoweruptimerShift)
}

func (r *RegisterTimer3Type) SetRomrampoweruptimer(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer3FieldRomrampoweruptimerMask)|(uint32(value)<<RegisterTimer3FieldRomrampoweruptimerShift))
}

// RegisterTimer4Type configure some wait time for power on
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

func (r *RegisterTimer4Type) GetWaittimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer4FieldWaittimerMask) >> RegisterTimer4FieldWaittimerShift)
}

func (r *RegisterTimer4Type) SetWaittimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer4FieldWaittimerMask)|(uint32(value)<<RegisterTimer4FieldWaittimerShift))
}

const (
	RegisterTimer4FieldPoweruptimerShift = 9
	RegisterTimer4FieldPoweruptimerMask  = 0xfe00
)

func (r *RegisterTimer4Type) GetPoweruptimer() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer4FieldPoweruptimerMask) >> RegisterTimer4FieldPoweruptimerShift)
}

func (r *RegisterTimer4Type) SetPoweruptimer(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer4FieldPoweruptimerMask)|(uint32(value)<<RegisterTimer4FieldPoweruptimerShift))
}

const (
	RegisterTimer4FieldDgwrapwaittimerShift = 16
	RegisterTimer4FieldDgwrapwaittimerMask  = 0x1ff0000
)

func (r *RegisterTimer4Type) GetDgwrapwaittimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer4FieldDgwrapwaittimerMask) >> RegisterTimer4FieldDgwrapwaittimerShift)
}

func (r *RegisterTimer4Type) SetDgwrapwaittimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer4FieldDgwrapwaittimerMask)|(uint32(value)<<RegisterTimer4FieldDgwrapwaittimerShift))
}

const (
	RegisterTimer4FieldDgwrappoweruptimerShift = 25
	RegisterTimer4FieldDgwrappoweruptimerMask  = 0xfe000000
)

func (r *RegisterTimer4Type) GetDgwrappoweruptimer() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer4FieldDgwrappoweruptimerMask) >> RegisterTimer4FieldDgwrappoweruptimerShift)
}

func (r *RegisterTimer4Type) SetDgwrappoweruptimer(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer4FieldDgwrappoweruptimerMask)|(uint32(value)<<RegisterTimer4FieldDgwrappoweruptimerShift))
}

// RegisterTimer5Type Configures the minimal sleep cycles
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

// GetMinslpval Sets the minimal sleep cycles (using the RTC slow clock).
func (r *RegisterTimer5Type) GetMinslpval() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer5FieldMinslpvalMask) >> RegisterTimer5FieldMinslpvalShift)
}

// SetMinslpval Sets the minimal sleep cycles (using the RTC slow clock).
func (r *RegisterTimer5Type) SetMinslpval(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer5FieldMinslpvalMask)|(uint32(value)<<RegisterTimer5FieldMinslpvalShift))
}

const (
	RegisterTimer5FieldRtcmemwaittimerShift = 16
	RegisterTimer5FieldRtcmemwaittimerMask  = 0x1ff0000
)

func (r *RegisterTimer5Type) GetRtcmemwaittimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer5FieldRtcmemwaittimerMask) >> RegisterTimer5FieldRtcmemwaittimerShift)
}

func (r *RegisterTimer5Type) SetRtcmemwaittimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer5FieldRtcmemwaittimerMask)|(uint32(value)<<RegisterTimer5FieldRtcmemwaittimerShift))
}

const (
	RegisterTimer5FieldRtcmempoweruptimerShift = 25
	RegisterTimer5FieldRtcmempoweruptimerMask  = 0xfe000000
)

func (r *RegisterTimer5Type) GetRtcmempoweruptimer() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer5FieldRtcmempoweruptimerMask) >> RegisterTimer5FieldRtcmempoweruptimerShift)
}

func (r *RegisterTimer5Type) SetRtcmempoweruptimer(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer5FieldRtcmempoweruptimerMask)|(uint32(value)<<RegisterTimer5FieldRtcmempoweruptimerShift))
}

// RegisterTimer6Type Configure minimal sleep cycles register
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
	RegisterTimer6FieldDgdcdcwaittimerShift = 16
	RegisterTimer6FieldDgdcdcwaittimerMask  = 0x1ff0000
)

func (r *RegisterTimer6Type) GetDgdcdcwaittimer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimer6FieldDgdcdcwaittimerMask) >> RegisterTimer6FieldDgdcdcwaittimerShift)
}

func (r *RegisterTimer6Type) SetDgdcdcwaittimer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer6FieldDgdcdcwaittimerMask)|(uint32(value)<<RegisterTimer6FieldDgdcdcwaittimerShift))
}

const (
	RegisterTimer6FieldDgdcdcpoweruptimerShift = 25
	RegisterTimer6FieldDgdcdcpoweruptimerMask  = 0xfe000000
)

func (r *RegisterTimer6Type) GetDgdcdcpoweruptimer() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer6FieldDgdcdcpoweruptimerMask) >> RegisterTimer6FieldDgdcdcpoweruptimerShift)
}

func (r *RegisterTimer6Type) SetDgdcdcpoweruptimer(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer6FieldDgdcdcpoweruptimerMask)|(uint32(value)<<RegisterTimer6FieldDgdcdcpoweruptimerShift))
}

// RegisterAnaconfType Configures the power options for I2C and PLLA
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

// GetI2cresetporforcepd SLEEP_I2CPOR force pd
func (r *RegisterAnaconfType) GetI2cresetporforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldI2cresetporforcepdMask) != 0
}

// SetI2cresetporforcepd SLEEP_I2CPOR force pd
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

// GetI2cresetporforcepu SLEEP_I2CPOR force pu
func (r *RegisterAnaconfType) GetI2cresetporforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldI2cresetporforcepuMask) != 0
}

// SetI2cresetporforcepu SLEEP_I2CPOR force pu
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

// GetGlitchrsten Set this bit to enable a reset when the system detects a glitch.
func (r *RegisterAnaconfType) GetGlitchrsten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldGlitchrstenMask) != 0
}

// SetGlitchrsten Set this bit to enable a reset when the system detects a glitch.
func (r *RegisterAnaconfType) SetGlitchrsten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAnaconfFieldGlitchrstenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAnaconfFieldGlitchrstenMask)
	}
}

const (
	RegisterAnaconfFieldSari2cforcepdShift = 21
	RegisterAnaconfFieldSari2cforcepdMask  = 0x200000
)

// GetSari2cforcepd Sets this bit to FPD the SAR_I2C.
func (r *RegisterAnaconfType) GetSari2cforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldSari2cforcepdMask) != 0
}

// SetSari2cforcepd Sets this bit to FPD the SAR_I2C.
func (r *RegisterAnaconfType) SetSari2cforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAnaconfFieldSari2cforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAnaconfFieldSari2cforcepdMask)
	}
}

const (
	RegisterAnaconfFieldSari2cforcepuShift = 22
	RegisterAnaconfFieldSari2cforcepuMask  = 0x400000
)

// GetSari2cforcepu Sets this bit to FPU the SAR_I2C.
func (r *RegisterAnaconfType) GetSari2cforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldSari2cforcepuMask) != 0
}

// SetSari2cforcepu Sets this bit to FPU the SAR_I2C.
func (r *RegisterAnaconfType) SetSari2cforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAnaconfFieldSari2cforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAnaconfFieldSari2cforcepuMask)
	}
}

const (
	RegisterAnaconfFieldPllaforcepdShift = 23
	RegisterAnaconfFieldPllaforcepdMask  = 0x800000
)

// GetPllaforcepd Sets this bit to FPD the PLLA.
func (r *RegisterAnaconfType) GetPllaforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldPllaforcepdMask) != 0
}

// SetPllaforcepd Sets this bit to FPD the PLLA.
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

// GetPllaforcepu Sets this bit to FPU the PLLA.
func (r *RegisterAnaconfType) GetPllaforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldPllaforcepuMask) != 0
}

// SetPllaforcepu Sets this bit to FPU the PLLA.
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

// GetPvtmonpu 1: PVTMON power up , otherwise power down
func (r *RegisterAnaconfType) GetPvtmonpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldPvtmonpuMask) != 0
}

// SetPvtmonpu 1: PVTMON power up , otherwise power down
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

// GetTxrfi2cpu 1: TXRF_I2C power up , otherwise power down
func (r *RegisterAnaconfType) GetTxrfi2cpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldTxrfi2cpuMask) != 0
}

// SetTxrfi2cpu 1: TXRF_I2C power up , otherwise power down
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

// GetRfrxpbuspu 1: RFRX_PBUS power up , otherwise power down
func (r *RegisterAnaconfType) GetRfrxpbuspu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldRfrxpbuspuMask) != 0
}

// SetRfrxpbuspu 1: RFRX_PBUS power up , otherwise power down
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

// GetCkgeni2cpu 1: CKGEN_I2C power up , otherwise power down
func (r *RegisterAnaconfType) GetCkgeni2cpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldCkgeni2cpuMask) != 0
}

// SetCkgeni2cpu 1: CKGEN_I2C power up , otherwise power down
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

// GetPlli2cpu 1. PLL_I2C power up ,otherwise power down
func (r *RegisterAnaconfType) GetPlli2cpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldPlli2cpuMask) != 0
}

// SetPlli2cpu 1. PLL_I2C power up ,otherwise power down
func (r *RegisterAnaconfType) SetPlli2cpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAnaconfFieldPlli2cpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAnaconfFieldPlli2cpuMask)
	}
}

// RegisterResetstateType Indicates the CPU reset source. For more information about the reset cause, please refer to Table \ref{table:resetreasons} in Chapter \ref{module:ResetandClock} \textit{\nameref{module:ResetandClock}}.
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

// GetResetcauseprocpu Stores the CPU reset cause.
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

// GetProcpustatvectorsel Selects the CPU state vector.
func (r *RegisterResetstateType) GetProcpustatvectorsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetstateFieldProcpustatvectorselMask) != 0
}

// SetProcpustatvectorsel Selects the CPU state vector.
func (r *RegisterResetstateType) SetProcpustatvectorsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetstateFieldProcpustatvectorselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetstateFieldProcpustatvectorselMask)
	}
}

// RegisterWakeupstateType Wakeup bitmap enabling register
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

// GetWakeupena Enables the wakeup bitmap.
func (r *RegisterWakeupstateType) GetWakeupena() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWakeupstateFieldWakeupenaMask) >> RegisterWakeupstateFieldWakeupenaShift)
}

// SetWakeupena Enables the wakeup bitmap.
func (r *RegisterWakeupstateType) SetWakeupena(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWakeupstateFieldWakeupenaMask)|(uint32(value)<<RegisterWakeupstateFieldWakeupenaShift))
}

// RegisterIntenartcType RTC interrupt enabling register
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

// GetSlpwakeupintena Enables interruption when the chip wakes up from sleep.
func (r *RegisterIntenartcType) GetSlpwakeupintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldSlpwakeupintenaMask) != 0
}

// SetSlpwakeupintena Enables interruption when the chip wakes up from sleep.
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

// GetSlprejectintena Enables interruption when the chip rejects to go to sleep.
func (r *RegisterIntenartcType) GetSlprejectintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldSlprejectintenaMask) != 0
}

// SetSlprejectintena Enables interruption when the chip rejects to go to sleep.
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

// GetSdioidleintena Enables interruption when the SDIO idles.
func (r *RegisterIntenartcType) GetSdioidleintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldSdioidleintenaMask) != 0
}

// SetSdioidleintena Enables interruption when the SDIO idles.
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

// GetWdtintena Enables the RTC watchdog interrupt.
func (r *RegisterIntenartcType) GetWdtintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldWdtintenaMask) != 0
}

// SetWdtintena Enables the RTC watchdog interrupt.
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

// GetTouchscandoneintena Enables interruption upon the completion of a touch scanning.
func (r *RegisterIntenartcType) GetTouchscandoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldTouchscandoneintenaMask) != 0
}

// SetTouchscandoneintena Enables interruption upon the completion of a touch scanning.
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

// GetUlpcpintena Enables the ULP co-processor interrupt.
func (r *RegisterIntenartcType) GetUlpcpintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldUlpcpintenaMask) != 0
}

// SetUlpcpintena Enables the ULP co-processor interrupt.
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

// GetTouchdoneintena Enables interruption upon the completion of a single touch.
func (r *RegisterIntenartcType) GetTouchdoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldTouchdoneintenaMask) != 0
}

// SetTouchdoneintena Enables interruption upon the completion of a single touch.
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

// GetTouchactiveintena Enables interruption when a touch is detected.
func (r *RegisterIntenartcType) GetTouchactiveintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldTouchactiveintenaMask) != 0
}

// SetTouchactiveintena Enables interruption when a touch is detected.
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

// GetTouchinactiveintena Enables interruption when a touch is released.
func (r *RegisterIntenartcType) GetTouchinactiveintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldTouchinactiveintenaMask) != 0
}

// SetTouchinactiveintena Enables interruption when a touch is released.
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

// GetBrownoutintena Enables the brown out interrupt.
func (r *RegisterIntenartcType) GetBrownoutintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldBrownoutintenaMask) != 0
}

// SetBrownoutintena Enables the brown out interrupt.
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

// GetMaintimerintena Enables the RTC main timer interrupt.
func (r *RegisterIntenartcType) GetMaintimerintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldMaintimerintenaMask) != 0
}

// SetMaintimerintena Enables the RTC main timer interrupt.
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

// GetSaradc1intena Enables the SAR ADC 1 interrupt.
func (r *RegisterIntenartcType) GetSaradc1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldSaradc1intenaMask) != 0
}

// SetSaradc1intena Enables the SAR ADC 1 interrupt.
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

// GetTsensintena Enables the touch sensor interrupt.
func (r *RegisterIntenartcType) GetTsensintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldTsensintenaMask) != 0
}

// SetTsensintena Enables the touch sensor interrupt.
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

// GetCocpuintena Enables the ULP-RISCV interrupt.
func (r *RegisterIntenartcType) GetCocpuintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldCocpuintenaMask) != 0
}

// SetCocpuintena Enables the ULP-RISCV interrupt.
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

// GetSaradc2intena Enables the SAR ADC 2 interrupt.
func (r *RegisterIntenartcType) GetSaradc2intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldSaradc2intenaMask) != 0
}

// SetSaradc2intena Enables the SAR ADC 2 interrupt.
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

// GetSwdintena Enables the super watchdog interrupt.
func (r *RegisterIntenartcType) GetSwdintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldSwdintenaMask) != 0
}

// SetSwdintena Enables the super watchdog interrupt.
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

// GetXtal32kdeadintena Enables interruption when the 32 kHz crystal is dead.
func (r *RegisterIntenartcType) GetXtal32kdeadintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldXtal32kdeadintenaMask) != 0
}

// SetXtal32kdeadintena Enables interruption when the 32 kHz crystal is dead.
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

// GetCocputrapintena Enables interruption when the ULP-RISCV is trapped.
func (r *RegisterIntenartcType) GetCocputrapintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldCocputrapintenaMask) != 0
}

// SetCocputrapintena Enables interruption when the ULP-RISCV is trapped.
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

// GetTouchtimeoutintena Enables interruption when touch sensor times out.
func (r *RegisterIntenartcType) GetTouchtimeoutintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldTouchtimeoutintenaMask) != 0
}

// SetTouchtimeoutintena Enables interruption when touch sensor times out.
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

// GetGlitchdetintena Enables interruption when a glitch is detected.
func (r *RegisterIntenartcType) GetGlitchdetintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenartcFieldGlitchdetintenaMask) != 0
}

// SetGlitchdetintena Enables interruption when a glitch is detected.
func (r *RegisterIntenartcType) SetGlitchdetintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenartcFieldGlitchdetintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenartcFieldGlitchdetintenaMask)
	}
}

// RegisterIntrawrtcType RTC interrupt raw register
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

// GetSlpwakeupintraw Stores the raw interrupt triggered when the chip wakes up from sleep.
func (r *RegisterIntrawrtcType) GetSlpwakeupintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldSlpwakeupintrawMask) != 0
}

const (
	RegisterIntrawrtcFieldSlprejectintrawShift = 1
	RegisterIntrawrtcFieldSlprejectintrawMask  = 0x2
)

// GetSlprejectintraw Stores the raw interrupt triggered when the chip rejects to go to sleep.
func (r *RegisterIntrawrtcType) GetSlprejectintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldSlprejectintrawMask) != 0
}

const (
	RegisterIntrawrtcFieldSdioidleintrawShift = 2
	RegisterIntrawrtcFieldSdioidleintrawMask  = 0x4
)

// GetSdioidleintraw Stores the raw interrupt triggered when the SDIO idles.
func (r *RegisterIntrawrtcType) GetSdioidleintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldSdioidleintrawMask) != 0
}

const (
	RegisterIntrawrtcFieldWdtintrawShift = 3
	RegisterIntrawrtcFieldWdtintrawMask  = 0x8
)

// GetWdtintraw Stores the raw RTC watchdog interrupt.
func (r *RegisterIntrawrtcType) GetWdtintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldWdtintrawMask) != 0
}

const (
	RegisterIntrawrtcFieldTouchscandoneintrawShift = 4
	RegisterIntrawrtcFieldTouchscandoneintrawMask  = 0x10
)

// GetTouchscandoneintraw Stores the raw interrupt triggered upon the completion of a touch scanning.
func (r *RegisterIntrawrtcType) GetTouchscandoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldTouchscandoneintrawMask) != 0
}

const (
	RegisterIntrawrtcFieldUlpcpintrawShift = 5
	RegisterIntrawrtcFieldUlpcpintrawMask  = 0x20
)

// GetUlpcpintraw Stores the raw ULP co-processor interrupt.
func (r *RegisterIntrawrtcType) GetUlpcpintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldUlpcpintrawMask) != 0
}

const (
	RegisterIntrawrtcFieldTouchdoneintrawShift = 6
	RegisterIntrawrtcFieldTouchdoneintrawMask  = 0x40
)

// GetTouchdoneintraw Stores the raw interrupt triggered upon the completion of a single touch.
func (r *RegisterIntrawrtcType) GetTouchdoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldTouchdoneintrawMask) != 0
}

const (
	RegisterIntrawrtcFieldTouchactiveintrawShift = 7
	RegisterIntrawrtcFieldTouchactiveintrawMask  = 0x80
)

// GetTouchactiveintraw Stores the raw interrupt triggered when a touch is detected.
func (r *RegisterIntrawrtcType) GetTouchactiveintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldTouchactiveintrawMask) != 0
}

const (
	RegisterIntrawrtcFieldTouchinactiveintrawShift = 8
	RegisterIntrawrtcFieldTouchinactiveintrawMask  = 0x100
)

// GetTouchinactiveintraw Stores the raw interrupt triggered when a touch is released.
func (r *RegisterIntrawrtcType) GetTouchinactiveintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldTouchinactiveintrawMask) != 0
}

const (
	RegisterIntrawrtcFieldBrownoutintrawShift = 9
	RegisterIntrawrtcFieldBrownoutintrawMask  = 0x200
)

// GetBrownoutintraw Stores the raw brown out interrupt.
func (r *RegisterIntrawrtcType) GetBrownoutintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldBrownoutintrawMask) != 0
}

const (
	RegisterIntrawrtcFieldMaintimerintrawShift = 10
	RegisterIntrawrtcFieldMaintimerintrawMask  = 0x400
)

// GetMaintimerintraw Stores the raw RTC main timer interrupt.
func (r *RegisterIntrawrtcType) GetMaintimerintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldMaintimerintrawMask) != 0
}

const (
	RegisterIntrawrtcFieldSaradc1intrawShift = 11
	RegisterIntrawrtcFieldSaradc1intrawMask  = 0x800
)

// GetSaradc1intraw Stores the raw SAR ADC 1 interrupt.
func (r *RegisterIntrawrtcType) GetSaradc1intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldSaradc1intrawMask) != 0
}

const (
	RegisterIntrawrtcFieldTsensintrawShift = 12
	RegisterIntrawrtcFieldTsensintrawMask  = 0x1000
)

// GetTsensintraw Stores the raw touch sensor interrupt.
func (r *RegisterIntrawrtcType) GetTsensintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldTsensintrawMask) != 0
}

const (
	RegisterIntrawrtcFieldCocpuintrawShift = 13
	RegisterIntrawrtcFieldCocpuintrawMask  = 0x2000
)

// GetCocpuintraw Stores the raw ULP-RISCV interrupt.
func (r *RegisterIntrawrtcType) GetCocpuintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldCocpuintrawMask) != 0
}

const (
	RegisterIntrawrtcFieldSaradc2intrawShift = 14
	RegisterIntrawrtcFieldSaradc2intrawMask  = 0x4000
)

// GetSaradc2intraw Stores the raw SAR ADC 2 interrupt.
func (r *RegisterIntrawrtcType) GetSaradc2intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldSaradc2intrawMask) != 0
}

const (
	RegisterIntrawrtcFieldSwdintrawShift = 15
	RegisterIntrawrtcFieldSwdintrawMask  = 0x8000
)

// GetSwdintraw Stores the raw super watchdog interrupt.
func (r *RegisterIntrawrtcType) GetSwdintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldSwdintrawMask) != 0
}

const (
	RegisterIntrawrtcFieldXtal32kdeadintrawShift = 16
	RegisterIntrawrtcFieldXtal32kdeadintrawMask  = 0x10000
)

// GetXtal32kdeadintraw Stores the raw interrupt triggered when the 32 kHz crystal is dead.
func (r *RegisterIntrawrtcType) GetXtal32kdeadintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldXtal32kdeadintrawMask) != 0
}

const (
	RegisterIntrawrtcFieldCocputrapintrawShift = 17
	RegisterIntrawrtcFieldCocputrapintrawMask  = 0x20000
)

// GetCocputrapintraw Stores the raw interrupt triggered when the ULP-RISCV is trapped.
func (r *RegisterIntrawrtcType) GetCocputrapintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldCocputrapintrawMask) != 0
}

const (
	RegisterIntrawrtcFieldTouchtimeoutintrawShift = 18
	RegisterIntrawrtcFieldTouchtimeoutintrawMask  = 0x40000
)

// GetTouchtimeoutintraw Stores the raw interrupt triggered when touch sensor times out.
func (r *RegisterIntrawrtcType) GetTouchtimeoutintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldTouchtimeoutintrawMask) != 0
}

const (
	RegisterIntrawrtcFieldGlitchdetintrawShift = 19
	RegisterIntrawrtcFieldGlitchdetintrawMask  = 0x80000
)

// GetGlitchdetintraw Stores the raw interrupt triggered when a glitch is detected.
func (r *RegisterIntrawrtcType) GetGlitchdetintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawrtcFieldGlitchdetintrawMask) != 0
}

// RegisterIntstrtcType RTC interrupt state register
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

// GetSlpwakeupintst Stores the status of the interrupt triggered when the chip wakes up from sleep.
func (r *RegisterIntstrtcType) GetSlpwakeupintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldSlpwakeupintstMask) != 0
}

const (
	RegisterIntstrtcFieldSlprejectintstShift = 1
	RegisterIntstrtcFieldSlprejectintstMask  = 0x2
)

// GetSlprejectintst Stores the status of the interrupt triggered when the chip rejects to go to sleep.
func (r *RegisterIntstrtcType) GetSlprejectintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldSlprejectintstMask) != 0
}

const (
	RegisterIntstrtcFieldSdioidleintstShift = 2
	RegisterIntstrtcFieldSdioidleintstMask  = 0x4
)

// GetSdioidleintst Stores the status of the interrupt triggered when the SDIO idles.
func (r *RegisterIntstrtcType) GetSdioidleintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldSdioidleintstMask) != 0
}

const (
	RegisterIntstrtcFieldWdtintstShift = 3
	RegisterIntstrtcFieldWdtintstMask  = 0x8
)

// GetWdtintst Stores the status of the RTC watchdog interrupt.
func (r *RegisterIntstrtcType) GetWdtintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldWdtintstMask) != 0
}

const (
	RegisterIntstrtcFieldTouchscandoneintstShift = 4
	RegisterIntstrtcFieldTouchscandoneintstMask  = 0x10
)

// GetTouchscandoneintst Stores the status of the interrupt triggered upon the completion of a touch scanning.
func (r *RegisterIntstrtcType) GetTouchscandoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldTouchscandoneintstMask) != 0
}

const (
	RegisterIntstrtcFieldUlpcpintstShift = 5
	RegisterIntstrtcFieldUlpcpintstMask  = 0x20
)

// GetUlpcpintst Stores the status of the ULP co-processor interrupt.
func (r *RegisterIntstrtcType) GetUlpcpintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldUlpcpintstMask) != 0
}

const (
	RegisterIntstrtcFieldTouchdoneintstShift = 6
	RegisterIntstrtcFieldTouchdoneintstMask  = 0x40
)

// GetTouchdoneintst Stores the status of the interrupt triggered upon the completion of a single touch.
func (r *RegisterIntstrtcType) GetTouchdoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldTouchdoneintstMask) != 0
}

const (
	RegisterIntstrtcFieldTouchactiveintstShift = 7
	RegisterIntstrtcFieldTouchactiveintstMask  = 0x80
)

// GetTouchactiveintst Stores the status of the interrupt triggered when a touch is detected.
func (r *RegisterIntstrtcType) GetTouchactiveintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldTouchactiveintstMask) != 0
}

const (
	RegisterIntstrtcFieldTouchinactiveintstShift = 8
	RegisterIntstrtcFieldTouchinactiveintstMask  = 0x100
)

// GetTouchinactiveintst Stores the status of the interrupt triggered when a touch is released.
func (r *RegisterIntstrtcType) GetTouchinactiveintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldTouchinactiveintstMask) != 0
}

const (
	RegisterIntstrtcFieldBrownoutintstShift = 9
	RegisterIntstrtcFieldBrownoutintstMask  = 0x200
)

// GetBrownoutintst Stores the status of the brown out interrupt.
func (r *RegisterIntstrtcType) GetBrownoutintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldBrownoutintstMask) != 0
}

const (
	RegisterIntstrtcFieldMaintimerintstShift = 10
	RegisterIntstrtcFieldMaintimerintstMask  = 0x400
)

// GetMaintimerintst Stores the status of the RTC main timer interrupt.
func (r *RegisterIntstrtcType) GetMaintimerintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldMaintimerintstMask) != 0
}

const (
	RegisterIntstrtcFieldSaradc1intstShift = 11
	RegisterIntstrtcFieldSaradc1intstMask  = 0x800
)

// GetSaradc1intst Stores the status of the SAR ADC 1 interrupt.
func (r *RegisterIntstrtcType) GetSaradc1intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldSaradc1intstMask) != 0
}

const (
	RegisterIntstrtcFieldTsensintstShift = 12
	RegisterIntstrtcFieldTsensintstMask  = 0x1000
)

// GetTsensintst Stores the status of the touch sensor interrupt.
func (r *RegisterIntstrtcType) GetTsensintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldTsensintstMask) != 0
}

const (
	RegisterIntstrtcFieldCocpuintstShift = 13
	RegisterIntstrtcFieldCocpuintstMask  = 0x2000
)

// GetCocpuintst Stores the status of the ULP-RISCV interrupt.
func (r *RegisterIntstrtcType) GetCocpuintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldCocpuintstMask) != 0
}

const (
	RegisterIntstrtcFieldSaradc2intstShift = 14
	RegisterIntstrtcFieldSaradc2intstMask  = 0x4000
)

// GetSaradc2intst Stores the status of the SAR ADC 2 interrupt.
func (r *RegisterIntstrtcType) GetSaradc2intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldSaradc2intstMask) != 0
}

const (
	RegisterIntstrtcFieldSwdintstShift = 15
	RegisterIntstrtcFieldSwdintstMask  = 0x8000
)

// GetSwdintst Stores the status of the super watchdog interrupt.
func (r *RegisterIntstrtcType) GetSwdintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldSwdintstMask) != 0
}

const (
	RegisterIntstrtcFieldXtal32kdeadintstShift = 16
	RegisterIntstrtcFieldXtal32kdeadintstMask  = 0x10000
)

// GetXtal32kdeadintst Stores the status of the interrupt triggered when the 32 kHz crystal is dead.
func (r *RegisterIntstrtcType) GetXtal32kdeadintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldXtal32kdeadintstMask) != 0
}

const (
	RegisterIntstrtcFieldCocputrapintstShift = 17
	RegisterIntstrtcFieldCocputrapintstMask  = 0x20000
)

// GetCocputrapintst Stores the status of the interrupt triggered when the ULP-RISCV is trapped.
func (r *RegisterIntstrtcType) GetCocputrapintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldCocputrapintstMask) != 0
}

const (
	RegisterIntstrtcFieldTouchtimeoutintstShift = 18
	RegisterIntstrtcFieldTouchtimeoutintstMask  = 0x40000
)

// GetTouchtimeoutintst Stores the status of the interrupt triggered when touch sensor times out.
func (r *RegisterIntstrtcType) GetTouchtimeoutintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldTouchtimeoutintstMask) != 0
}

const (
	RegisterIntstrtcFieldGlitchdetintstShift = 19
	RegisterIntstrtcFieldGlitchdetintstMask  = 0x80000
)

// GetGlitchdetintst Stores the status of the interrupt triggered when a glitch is detected.
func (r *RegisterIntstrtcType) GetGlitchdetintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstrtcFieldGlitchdetintstMask) != 0
}

// RegisterIntclrrtcType RTC interrupt clear register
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

// SetSlpwakeupintclr Clears the interrupt triggered when the chip wakes up from sleep.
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

// SetSlprejectintclr Clears the interrupt triggered when the chip rejects to go to sleep.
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

// SetSdioidleintclr Clears the interrupt triggered when the SDIO idles.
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

// SetWdtintclr Enables the RTC watchdog interrupt.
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

// SetTouchscandoneintclr Clears the interrupt triggered upon the completion of a touch scanning.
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

// SetUlpcpintclr Enables the ULP co-processor interrupt.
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

// SetTouchdoneintclr Clears the interrupt triggered upon the completion of a single touch.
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

// SetTouchactiveintclr Clears the interrupt triggered when a touch is detected.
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

// SetTouchinactiveintclr Clears the interrupt triggered when a touch is released.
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

// SetBrownoutintclr Clears the brown out interrupt.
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

// SetMaintimerintclr Clears the RTC main timer interrupt.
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

// SetSaradc1intclr Clears the SAR ADC 1 interrupt.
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

// SetTsensintclr Clears the touch sensor interrupt.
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

// SetCocpuintclr Clears the ULP-RISCV interrupt.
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

// SetSaradc2intclr Clears the SAR ADC 2 interrupt.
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

// SetSwdintclr Clears the super watchdog interrupt.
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

// SetXtal32kdeadintclr Clears the interrupt triggered when the 32 kHz crystal is dead.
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

// SetCocputrapintclr Clears the interrupt triggered when the ULP-RISCV is trapped.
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

// SetTouchtimeoutintclr Clears the interrupt triggered when touch sensor times out.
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

// SetGlitchdetintclr Clears the interrupt triggered when a glitch is detected.
func (r *RegisterIntclrrtcType) SetGlitchdetintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrrtcFieldGlitchdetintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrrtcFieldGlitchdetintclrMask)
	}
}

// RegisterStore0Type Reservation register 0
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

// GetScratch0 Reservation register 0
func (r *RegisterStore0Type) GetScratch0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStore0FieldScratch0Mask) >> RegisterStore0FieldScratch0Shift)
}

// SetScratch0 Reservation register 0
func (r *RegisterStore0Type) SetScratch0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStore0FieldScratch0Mask)|(uint32(value)<<RegisterStore0FieldScratch0Shift))
}

// RegisterStore1Type Reservation register 1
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

// GetScratch1 Reservation register 1
func (r *RegisterStore1Type) GetScratch1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStore1FieldScratch1Mask) >> RegisterStore1FieldScratch1Shift)
}

// SetScratch1 Reservation register 1
func (r *RegisterStore1Type) SetScratch1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStore1FieldScratch1Mask)|(uint32(value)<<RegisterStore1FieldScratch1Shift))
}

// RegisterStore2Type Reservation register 2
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

// GetScratch2 Reservation register 2
func (r *RegisterStore2Type) GetScratch2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStore2FieldScratch2Mask) >> RegisterStore2FieldScratch2Shift)
}

// SetScratch2 Reservation register 2
func (r *RegisterStore2Type) SetScratch2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStore2FieldScratch2Mask)|(uint32(value)<<RegisterStore2FieldScratch2Shift))
}

// RegisterStore3Type Reservation register 3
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

// GetScratch3 Reservation register 3
func (r *RegisterStore3Type) GetScratch3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStore3FieldScratch3Mask) >> RegisterStore3FieldScratch3Shift)
}

// SetScratch3 Reservation register 3
func (r *RegisterStore3Type) SetScratch3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStore3FieldScratch3Mask)|(uint32(value)<<RegisterStore3FieldScratch3Shift))
}

// RegisterExtxtlconfType 32 kHz crystal oscillator configuration register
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

// GetXtal32kwdten Set this bit to enable the 32 kHz crystal watchdog.
func (r *RegisterExtxtlconfType) GetXtal32kwdten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldXtal32kwdtenMask) != 0
}

// SetXtal32kwdten Set this bit to enable the 32 kHz crystal watchdog.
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

// GetXtal32kwdtclkfo Set this bit to FPU the 32 kHz crystal watchdog clock.
func (r *RegisterExtxtlconfType) GetXtal32kwdtclkfo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldXtal32kwdtclkfoMask) != 0
}

// SetXtal32kwdtclkfo Set this bit to FPU the 32 kHz crystal watchdog clock.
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

// GetXtal32kwdtreset Set this bit to reset the 32 kHz crystal watchdog by SW.
func (r *RegisterExtxtlconfType) GetXtal32kwdtreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldXtal32kwdtresetMask) != 0
}

// SetXtal32kwdtreset Set this bit to reset the 32 kHz crystal watchdog by SW.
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

// GetXtal32kextclkfo Set this bit to FPU the external clock of 32 kHz crystal.
func (r *RegisterExtxtlconfType) GetXtal32kextclkfo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldXtal32kextclkfoMask) != 0
}

// SetXtal32kextclkfo Set this bit to FPU the external clock of 32 kHz crystal.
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

// GetXtal32kautobackup Set this bit to switch to the backup clock when the 32 kHz crystal is dead.
func (r *RegisterExtxtlconfType) GetXtal32kautobackup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldXtal32kautobackupMask) != 0
}

// SetXtal32kautobackup Set this bit to switch to the backup clock when the 32 kHz crystal is dead.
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

// GetXtal32kautorestart Set this bit to restart the 32 kHz crystal automatically when the 32 kHz crystal is dead.
func (r *RegisterExtxtlconfType) GetXtal32kautorestart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldXtal32kautorestartMask) != 0
}

// SetXtal32kautorestart Set this bit to restart the 32 kHz crystal automatically when the 32 kHz crystal is dead.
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

// GetXtal32kautoreturn Set this bit to switch back to 32 kHz crystal when the 32 kHz crystal is restarted.
func (r *RegisterExtxtlconfType) GetXtal32kautoreturn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldXtal32kautoreturnMask) != 0
}

// SetXtal32kautoreturn Set this bit to switch back to 32 kHz crystal when the 32 kHz crystal is restarted.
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

// GetXtal32kxpdforce Set 1 to allow the software to FPD the 32 kHz crystal. Set 0 to allow the FSM to FPD the 32 kHz crystal. (R/W)
func (r *RegisterExtxtlconfType) GetXtal32kxpdforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldXtal32kxpdforceMask) != 0
}

// SetXtal32kxpdforce Set 1 to allow the software to FPD the 32 kHz crystal. Set 0 to allow the FSM to FPD the 32 kHz crystal. (R/W)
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

// GetEnckinitxtal32k Applies an internal clock to help the 32 kHz crystal to start.
func (r *RegisterExtxtlconfType) GetEnckinitxtal32k() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldEnckinitxtal32kMask) != 0
}

// SetEnckinitxtal32k Applies an internal clock to help the 32 kHz crystal to start.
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

// GetWdtstate Stores the status of the 32 kHz watchdog.
func (r *RegisterExtxtlconfType) GetWdtstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldWdtstateMask) >> RegisterExtxtlconfFieldWdtstateShift)
}

const (
	RegisterExtxtlconfFieldXtal32kgpioselShift = 23
	RegisterExtxtlconfFieldXtal32kgpioselMask  = 0x800000
)

// GetXtal32kgpiosel Selects the 32 kHz crystal clock. 0: selects the external 32 kHz clock. 1: selects clock from the RTC GPIO X32P_C.
func (r *RegisterExtxtlconfType) GetXtal32kgpiosel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldXtal32kgpioselMask) != 0
}

// SetXtal32kgpiosel Selects the 32 kHz crystal clock. 0: selects the external 32 kHz clock. 1: selects clock from the RTC GPIO X32P_C.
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

// GetXtlextctrlv 0: powers down XTAL at high level 1: powers down XTAL at low level
func (r *RegisterExtxtlconfType) GetXtlextctrlv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldXtlextctrlvMask) != 0
}

// SetXtlextctrlv 0: powers down XTAL at high level 1: powers down XTAL at low level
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

// GetXtlextctren Enables the GPIO to power down the crystal oscillator.
func (r *RegisterExtxtlconfType) GetXtlextctren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldXtlextctrenMask) != 0
}

// SetXtlextctren Enables the GPIO to power down the crystal oscillator.
func (r *RegisterExtxtlconfType) SetXtlextctren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtxtlconfFieldXtlextctrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtxtlconfFieldXtlextctrenMask)
	}
}

// RegisterExtwakeupconfType GPIO wakeup configuration register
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

// GetGpiowakeupfilter Set this bit to enable the GPIO wakeup event filter.
func (r *RegisterExtwakeupconfType) GetGpiowakeupfilter() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtwakeupconfFieldGpiowakeupfilterMask) != 0
}

// SetGpiowakeupfilter Set this bit to enable the GPIO wakeup event filter.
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

// GetExtwakeup0lv 0: external wakeup 0 at low level 1: external wakeup 0 at high level
func (r *RegisterExtwakeupconfType) GetExtwakeup0lv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtwakeupconfFieldExtwakeup0lvMask) != 0
}

// SetExtwakeup0lv 0: external wakeup 0 at low level 1: external wakeup 0 at high level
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

// GetExtwakeup1lv 0: external wakeup 1 at low level 1: external wakeup 1 at high level
func (r *RegisterExtwakeupconfType) GetExtwakeup1lv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtwakeupconfFieldExtwakeup1lvMask) != 0
}

// SetExtwakeup1lv 0: external wakeup 1 at low level 1: external wakeup 1 at high level
func (r *RegisterExtwakeupconfType) SetExtwakeup1lv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtwakeupconfFieldExtwakeup1lvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtwakeupconfFieldExtwakeup1lvMask)
	}
}

// RegisterSlprejectconfType Configures sleep / reject options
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
	RegisterSlprejectconfFieldSleeprejectenaShift = 13
	RegisterSlprejectconfFieldSleeprejectenaMask  = 0x3fffe000
)

// GetSleeprejectena Set this bit to enable reject-to-sleep.
func (r *RegisterSlprejectconfType) GetSleeprejectena() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSlprejectconfFieldSleeprejectenaMask) >> RegisterSlprejectconfFieldSleeprejectenaShift)
}

// SetSleeprejectena Set this bit to enable reject-to-sleep.
func (r *RegisterSlprejectconfType) SetSleeprejectena(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlprejectconfFieldSleeprejectenaMask)|(uint32(value)<<RegisterSlprejectconfFieldSleeprejectenaShift))
}

const (
	RegisterSlprejectconfFieldLightslprejectenShift = 30
	RegisterSlprejectconfFieldLightslprejectenMask  = 0x40000000
)

// GetLightslprejecten Set this bit to enable reject-to-light-sleep.
func (r *RegisterSlprejectconfType) GetLightslprejecten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlprejectconfFieldLightslprejectenMask) != 0
}

// SetLightslprejecten Set this bit to enable reject-to-light-sleep.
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

// GetDeepslprejecten Set this bit to enable reject-to-deep-sleep.
func (r *RegisterSlprejectconfType) GetDeepslprejecten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlprejectconfFieldDeepslprejectenMask) != 0
}

// SetDeepslprejecten Set this bit to enable reject-to-deep-sleep.
func (r *RegisterSlprejectconfType) SetDeepslprejecten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlprejectconfFieldDeepslprejectenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlprejectconfFieldDeepslprejectenMask)
	}
}

// RegisterCpuperiodconfType CPU sel option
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

func (r *RegisterCpuperiodconfType) GetCpuperiodsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuperiodconfFieldCpuperiodselMask) >> RegisterCpuperiodconfFieldCpuperiodselShift)
}

func (r *RegisterCpuperiodconfType) SetCpuperiodsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuperiodconfFieldCpuperiodselMask)|(uint32(value)<<RegisterCpuperiodconfFieldCpuperiodselShift))
}

// RegisterSdioactconfType configure sdio active register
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

// GetSdioactdnum configure sdio act dnum
func (r *RegisterSdioactconfType) GetSdioactdnum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSdioactconfFieldSdioactdnumMask) >> RegisterSdioactconfFieldSdioactdnumShift)
}

// SetSdioactdnum configure sdio act dnum
func (r *RegisterSdioactconfType) SetSdioactdnum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdioactconfFieldSdioactdnumMask)|(uint32(value)<<RegisterSdioactconfFieldSdioactdnumShift))
}

// RegisterClkconfType RTC clock configuration register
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
	RegisterClkconfFieldCk8mdivselvldShift = 3
	RegisterClkconfFieldCk8mdivselvldMask  = 0x8
)

// GetCk8mdivselvld Synchronizes the reg_ck8m_div_sel. Not that you have to invalidate the bus before switching clock, and validate the new clock.
func (r *RegisterClkconfType) GetCk8mdivselvld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldCk8mdivselvldMask) != 0
}

// SetCk8mdivselvld Synchronizes the reg_ck8m_div_sel. Not that you have to invalidate the bus before switching clock, and validate the new clock.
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

// GetCk8mdiv Set the CK8M_D256_OUT divider. 00: divided by 128 01: divided by 256 10: divided by 512 11: divided by 1024.
func (r *RegisterClkconfType) GetCk8mdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldCk8mdivMask) >> RegisterClkconfFieldCk8mdivShift)
}

// SetCk8mdiv Set the CK8M_D256_OUT divider. 00: divided by 128 01: divided by 256 10: divided by 512 11: divided by 1024.
func (r *RegisterClkconfType) SetCk8mdiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldCk8mdivMask)|(uint32(value)<<RegisterClkconfFieldCk8mdivShift))
}

const (
	RegisterClkconfFieldEnbck8mShift = 6
	RegisterClkconfFieldEnbck8mMask  = 0x40
)

// GetEnbck8m Set this bit to disable CK8M and CK8M_D256_OUT.
func (r *RegisterClkconfType) GetEnbck8m() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldEnbck8mMask) != 0
}

// SetEnbck8m Set this bit to disable CK8M and CK8M_D256_OUT.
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

// GetEnbck8mdiv Selects the CK8M_D256_OUT. 1: CK8M 0: CK8M divided by 256.
func (r *RegisterClkconfType) GetEnbck8mdiv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldEnbck8mdivMask) != 0
}

// SetEnbck8mdiv Selects the CK8M_D256_OUT. 1: CK8M 0: CK8M divided by 256.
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

// GetDigxtal32ken Set this bit to enable CK_XTAL_32K clock for the digital core.
func (r *RegisterClkconfType) GetDigxtal32ken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldDigxtal32kenMask) != 0
}

// SetDigxtal32ken Set this bit to enable CK_XTAL_32K clock for the digital core.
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

// GetDigclk8md256en Set this bit to enable CK8M_D256_OUT clock for the digital core.
func (r *RegisterClkconfType) GetDigclk8md256en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldDigclk8md256enMask) != 0
}

// SetDigclk8md256en Set this bit to enable CK8M_D256_OUT clock for the digital core.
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

// GetDigclk8men Set this bit to enable 8 MHz clock for the digital core.
func (r *RegisterClkconfType) GetDigclk8men() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldDigclk8menMask) != 0
}

// SetDigclk8men Set this bit to enable 8 MHz clock for the digital core.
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

// GetCk8mdivsel Stores the 8 MHz divider, which is reg_ck8m_div_sel + 1
func (r *RegisterClkconfType) GetCk8mdivsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldCk8mdivselMask) >> RegisterClkconfFieldCk8mdivselShift)
}

// SetCk8mdivsel Stores the 8 MHz divider, which is reg_ck8m_div_sel + 1
func (r *RegisterClkconfType) SetCk8mdivsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldCk8mdivselMask)|(uint32(value)<<RegisterClkconfFieldCk8mdivselShift))
}

const (
	RegisterClkconfFieldXtalforcenogatingShift = 15
	RegisterClkconfFieldXtalforcenogatingMask  = 0x8000
)

// GetXtalforcenogating Set this bit to force no gating to crystal during sleep
func (r *RegisterClkconfType) GetXtalforcenogating() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldXtalforcenogatingMask) != 0
}

// SetXtalforcenogating Set this bit to force no gating to crystal during sleep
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

// GetCk8mforcenogating Set this bit to disable force gating to 8 MHz crystal during sleep.
func (r *RegisterClkconfType) GetCk8mforcenogating() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldCk8mforcenogatingMask) != 0
}

// SetCk8mforcenogating Set this bit to disable force gating to 8 MHz crystal during sleep.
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

// GetCk8mforcepd Set this bit to FPD the 8 MHz clock.
func (r *RegisterClkconfType) GetCk8mforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldCk8mforcepdMask) != 0
}

// SetCk8mforcepd Set this bit to FPD the 8 MHz clock.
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

// GetCk8mforcepu Set this bit to FPU the 8 MHz clock.
func (r *RegisterClkconfType) GetCk8mforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldCk8mforcepuMask) != 0
}

// SetCk8mforcepu Set this bit to FPU the 8 MHz clock.
func (r *RegisterClkconfType) SetCk8mforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkconfFieldCk8mforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldCk8mforcepuMask)
	}
}

const (
	RegisterClkconfFieldFastclkrtcselShift = 29
	RegisterClkconfFieldFastclkrtcselMask  = 0x20000000
)

// GetFastclkrtcsel Set this bit to select the RTC fast clock. 0: XTAL div 4, 1: CK8M.
func (r *RegisterClkconfType) GetFastclkrtcsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldFastclkrtcselMask) != 0
}

// SetFastclkrtcsel Set this bit to select the RTC fast clock. 0: XTAL div 4, 1: CK8M.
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

// GetAnaclkrtcsel Set this bit to select the RTC slow clock. 0: 90K rtc_clk 1: 32k XTAL 2: 8md256.
func (r *RegisterClkconfType) GetAnaclkrtcsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldAnaclkrtcselMask) >> RegisterClkconfFieldAnaclkrtcselShift)
}

// SetAnaclkrtcsel Set this bit to select the RTC slow clock. 0: 90K rtc_clk 1: 32k XTAL 2: 8md256.
func (r *RegisterClkconfType) SetAnaclkrtcsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldAnaclkrtcselMask)|(uint32(value)<<RegisterClkconfFieldAnaclkrtcselShift))
}

// RegisterSlowclkconfType RTC slow clock configuration register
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

// GetAnaclkdivvld Synchronizes the reg_rtc_ana_clk_div bus. Note that you have to invalidate the bus before switching clock, and validate the new clock.
func (r *RegisterSlowclkconfType) GetAnaclkdivvld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlowclkconfFieldAnaclkdivvldMask) != 0
}

// SetAnaclkdivvld Synchronizes the reg_rtc_ana_clk_div bus. Note that you have to invalidate the bus before switching clock, and validate the new clock.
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

// GetAnaclkdiv Set the rtc_clk divider.
func (r *RegisterSlowclkconfType) GetAnaclkdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSlowclkconfFieldAnaclkdivMask) >> RegisterSlowclkconfFieldAnaclkdivShift)
}

// SetAnaclkdiv Set the rtc_clk divider.
func (r *RegisterSlowclkconfType) SetAnaclkdiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlowclkconfFieldAnaclkdivMask)|(uint32(value)<<RegisterSlowclkconfFieldAnaclkdivShift))
}

const (
	RegisterSlowclkconfFieldSlowclknextedgeShift = 31
	RegisterSlowclkconfFieldSlowclknextedgeMask  = 0x80000000
)

func (r *RegisterSlowclkconfType) GetSlowclknextedge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlowclkconfFieldSlowclknextedgeMask) != 0
}

func (r *RegisterSlowclkconfType) SetSlowclknextedge(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlowclkconfFieldSlowclknextedgeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlowclkconfFieldSlowclknextedgeMask)
	}
}

// RegisterSdioconfType configure vddsdio register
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

// GetSdiodthdrv Tieh = 1 mode drive ability. Initially set to 0 to limit charge current set to 3 after several us.
func (r *RegisterSdioconfType) GetSdiodthdrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdioconfFieldSdiodthdrvMask) >> RegisterSdioconfFieldSdiodthdrvShift)
}

// SetSdiodthdrv Tieh = 1 mode drive ability. Initially set to 0 to limit charge current set to 3 after several us.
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

// GetSdioiniti add resistor from ldo output to ground. 0: no res 1: 6k 2: 4k 3: 2k
func (r *RegisterSdioconfType) GetSdioiniti() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdioconfFieldSdioinitiMask) >> RegisterSdioconfFieldSdioinitiShift)
}

// SetSdioiniti add resistor from ldo output to ground. 0: no res 1: 6k 2: 4k 3: 2k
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

// GetSdioforce 1: use SW option to control SDIO_REG 0: use state machine
func (r *RegisterSdioconfType) GetSdioforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdioconfFieldSdioforceMask) != 0
}

// SetSdioforce 1: use SW option to control SDIO_REG 0: use state machine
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

// GetXpdsdio SW option for XPD_VOOSDIO. Only active when reg_sdio_force = 1
func (r *RegisterSdioconfType) GetXpdsdio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdioconfFieldXpdsdioMask) != 0
}

// SetXpdsdio SW option for XPD_VOOSDIO. Only active when reg_sdio_force = 1
func (r *RegisterSdioconfType) SetXpdsdio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSdioconfFieldXpdsdioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSdioconfFieldXpdsdioMask)
	}
}

// RegisterBiasconfType configure power register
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

// GetBiasbufidle open bias buf when system in active
func (r *RegisterBiasconfType) GetBiasbufidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBiasconfFieldBiasbufidleMask) != 0
}

// SetBiasbufidle open bias buf when system in active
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

// GetBiasbufwake open bias buf when rtc in wakeup
func (r *RegisterBiasconfType) GetBiasbufwake() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBiasconfFieldBiasbufwakeMask) != 0
}

// SetBiasbufwake open bias buf when rtc in wakeup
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

// GetBiasbufdeepslp open bias buf when rtc in deep sleep
func (r *RegisterBiasconfType) GetBiasbufdeepslp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBiasconfFieldBiasbufdeepslpMask) != 0
}

// SetBiasbufdeepslp open bias buf when rtc in deep sleep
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

// GetBiasbufmonitor open bias buf when rtc in monitor state
func (r *RegisterBiasconfType) GetBiasbufmonitor() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBiasconfFieldBiasbufmonitorMask) != 0
}

// SetBiasbufmonitor open bias buf when rtc in monitor state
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
	RegisterBiasconfFieldEnbsckxtalShift = 26
	RegisterBiasconfFieldEnbsckxtalMask  = 0x4000000
)

// GetEnbsckxtal ENB_SCK_XTAL
func (r *RegisterBiasconfType) GetEnbsckxtal() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBiasconfFieldEnbsckxtalMask) != 0
}

// SetEnbsckxtal ENB_SCK_XTAL
func (r *RegisterBiasconfType) SetEnbsckxtal(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBiasconfFieldEnbsckxtalMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBiasconfFieldEnbsckxtalMask)
	}
}

const (
	RegisterBiasconfFieldIncheartbeatrefreshShift = 27
	RegisterBiasconfFieldIncheartbeatrefreshMask  = 0x8000000
)

// GetIncheartbeatrefresh INC_HEARTBEAT_REFRESH
func (r *RegisterBiasconfType) GetIncheartbeatrefresh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBiasconfFieldIncheartbeatrefreshMask) != 0
}

// SetIncheartbeatrefresh INC_HEARTBEAT_REFRESH
func (r *RegisterBiasconfType) SetIncheartbeatrefresh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBiasconfFieldIncheartbeatrefreshMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBiasconfFieldIncheartbeatrefreshMask)
	}
}

const (
	RegisterBiasconfFieldDecheartbeatperiodShift = 28
	RegisterBiasconfFieldDecheartbeatperiodMask  = 0x10000000
)

// GetDecheartbeatperiod DEC_HEARTBEAT_PERIOD
func (r *RegisterBiasconfType) GetDecheartbeatperiod() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBiasconfFieldDecheartbeatperiodMask) != 0
}

// SetDecheartbeatperiod DEC_HEARTBEAT_PERIOD
func (r *RegisterBiasconfType) SetDecheartbeatperiod(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBiasconfFieldDecheartbeatperiodMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBiasconfFieldDecheartbeatperiodMask)
	}
}

const (
	RegisterBiasconfFieldIncheartbeatperiodShift = 29
	RegisterBiasconfFieldIncheartbeatperiodMask  = 0x20000000
)

// GetIncheartbeatperiod INC_HEARTBEAT_PERIOD
func (r *RegisterBiasconfType) GetIncheartbeatperiod() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBiasconfFieldIncheartbeatperiodMask) != 0
}

// SetIncheartbeatperiod INC_HEARTBEAT_PERIOD
func (r *RegisterBiasconfType) SetIncheartbeatperiod(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBiasconfFieldIncheartbeatperiodMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBiasconfFieldIncheartbeatperiodMask)
	}
}

const (
	RegisterBiasconfFieldDecheartbeatwidthShift = 30
	RegisterBiasconfFieldDecheartbeatwidthMask  = 0x40000000
)

// GetDecheartbeatwidth DEC_HEARTBEAT_WIDTH
func (r *RegisterBiasconfType) GetDecheartbeatwidth() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBiasconfFieldDecheartbeatwidthMask) != 0
}

// SetDecheartbeatwidth DEC_HEARTBEAT_WIDTH
func (r *RegisterBiasconfType) SetDecheartbeatwidth(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBiasconfFieldDecheartbeatwidthMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBiasconfFieldDecheartbeatwidthMask)
	}
}

const (
	RegisterBiasconfFieldRstbiasi2cShift = 31
	RegisterBiasconfFieldRstbiasi2cMask  = 0x80000000
)

func (r *RegisterBiasconfType) GetRstbiasi2c() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBiasconfFieldRstbiasi2cMask) != 0
}

func (r *RegisterBiasconfType) SetRstbiasi2c(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBiasconfFieldRstbiasi2cMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBiasconfFieldRstbiasi2cMask)
	}
}

// RegisterRegType RTC/DIG regulator configuration register
type RegisterRegType uint32

func (r *RegisterRegType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegFieldDigregdbiasslpShift = 8
	RegisterRegFieldDigregdbiasslpMask  = 0x700
)

// GetDigregdbiasslp Configures the regulation factor for the digital system voltage regulator when the CPU is in sleep status.
func (r *RegisterRegType) GetDigregdbiasslp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRegFieldDigregdbiasslpMask) >> RegisterRegFieldDigregdbiasslpShift)
}

// SetDigregdbiasslp Configures the regulation factor for the digital system voltage regulator when the CPU is in sleep status.
func (r *RegisterRegType) SetDigregdbiasslp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegFieldDigregdbiasslpMask)|(uint32(value)<<RegisterRegFieldDigregdbiasslpShift))
}

const (
	RegisterRegFieldDigregdbiaswakShift = 11
	RegisterRegFieldDigregdbiaswakMask  = 0x3800
)

// GetDigregdbiaswak Configures the regulation factor for the digital system voltage regulator when the CPU is in active status.
func (r *RegisterRegType) GetDigregdbiaswak() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRegFieldDigregdbiaswakMask) >> RegisterRegFieldDigregdbiaswakShift)
}

// SetDigregdbiaswak Configures the regulation factor for the digital system voltage regulator when the CPU is in active status.
func (r *RegisterRegType) SetDigregdbiaswak(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegFieldDigregdbiaswakMask)|(uint32(value)<<RegisterRegFieldDigregdbiaswakShift))
}

const (
	RegisterRegFieldSckdcapShift = 14
	RegisterRegFieldSckdcapMask  = 0x3fc000
)

// GetSckdcap Configures the frequency of the RTC clocks.
func (r *RegisterRegType) GetSckdcap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRegFieldSckdcapMask) >> RegisterRegFieldSckdcapShift)
}

// SetSckdcap Configures the frequency of the RTC clocks.
func (r *RegisterRegType) SetSckdcap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegFieldSckdcapMask)|(uint32(value)<<RegisterRegFieldSckdcapShift))
}

const (
	RegisterRegFieldDbiasslpShift = 22
	RegisterRegFieldDbiasslpMask  = 0x1c00000
)

// GetDbiasslp Configures the regulation factor for the low-power voltage regulator when the CPU is in sleep status.
func (r *RegisterRegType) GetDbiasslp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRegFieldDbiasslpMask) >> RegisterRegFieldDbiasslpShift)
}

// SetDbiasslp Configures the regulation factor for the low-power voltage regulator when the CPU is in sleep status.
func (r *RegisterRegType) SetDbiasslp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegFieldDbiasslpMask)|(uint32(value)<<RegisterRegFieldDbiasslpShift))
}

const (
	RegisterRegFieldDbiaswakShift = 25
	RegisterRegFieldDbiaswakMask  = 0xe000000
)

// GetDbiaswak Configures the regulation factor for the low-power voltage regulator when the CPU is in active status.
func (r *RegisterRegType) GetDbiaswak() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRegFieldDbiaswakMask) >> RegisterRegFieldDbiaswakShift)
}

// SetDbiaswak Configures the regulation factor for the low-power voltage regulator when the CPU is in active status.
func (r *RegisterRegType) SetDbiaswak(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegFieldDbiaswakMask)|(uint32(value)<<RegisterRegFieldDbiaswakShift))
}

const (
	RegisterRegFieldDboostforcepdShift = 28
	RegisterRegFieldDboostforcepdMask  = 0x10000000
)

// GetDboostforcepd RTC_DBOOST force power down
func (r *RegisterRegType) GetDboostforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegFieldDboostforcepdMask) != 0
}

// SetDboostforcepd RTC_DBOOST force power down
func (r *RegisterRegType) SetDboostforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegFieldDboostforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegFieldDboostforcepdMask)
	}
}

const (
	RegisterRegFieldDboostforcepuShift = 29
	RegisterRegFieldDboostforcepuMask  = 0x20000000
)

// GetDboostforcepu RTC_DBOOST force power up
func (r *RegisterRegType) GetDboostforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegFieldDboostforcepuMask) != 0
}

// SetDboostforcepu RTC_DBOOST force power up
func (r *RegisterRegType) SetDboostforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegFieldDboostforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegFieldDboostforcepuMask)
	}
}

const (
	RegisterRegFieldRegulatorforcepdShift = 30
	RegisterRegFieldRegulatorforcepdMask  = 0x40000000
)

// GetRegulatorforcepd Set this bit to FPD the RTC_REG, which means decreasing its voltage to 0.8 V or lower.
func (r *RegisterRegType) GetRegulatorforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegFieldRegulatorforcepdMask) != 0
}

// SetRegulatorforcepd Set this bit to FPD the RTC_REG, which means decreasing its voltage to 0.8 V or lower.
func (r *RegisterRegType) SetRegulatorforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegFieldRegulatorforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegFieldRegulatorforcepdMask)
	}
}

const (
	RegisterRegFieldRegulatorforcepuShift = 31
	RegisterRegFieldRegulatorforcepuMask  = 0x80000000
)

// GetRegulatorforcepu Set this bit to FPU the RTC_REG.
func (r *RegisterRegType) GetRegulatorforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegFieldRegulatorforcepuMask) != 0
}

// SetRegulatorforcepu Set this bit to FPU the RTC_REG.
func (r *RegisterRegType) SetRegulatorforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegFieldRegulatorforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegFieldRegulatorforcepuMask)
	}
}

// RegisterPwcType RTC power configuraiton register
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

// GetFastmemforcenoiso Set this bit to disable the force isolation to the RTC fast memory.
func (r *RegisterPwcType) GetFastmemforcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldFastmemforcenoisoMask) != 0
}

// SetFastmemforcenoiso Set this bit to disable the force isolation to the RTC fast memory.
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

// GetFastmemforceiso Set this bit to force isolate the RTC fast memory.
func (r *RegisterPwcType) GetFastmemforceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldFastmemforceisoMask) != 0
}

// SetFastmemforceiso Set this bit to force isolate the RTC fast memory.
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

// GetSlowmemforcenoiso Set this bit to disable the force isolation to the RTC slow memory.
func (r *RegisterPwcType) GetSlowmemforcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldSlowmemforcenoisoMask) != 0
}

// SetSlowmemforcenoiso Set this bit to disable the force isolation to the RTC slow memory.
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

// GetSlowmemforceiso Set this bit to force isolate the RTC slow memory.
func (r *RegisterPwcType) GetSlowmemforceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldSlowmemforceisoMask) != 0
}

// SetSlowmemforceiso Set this bit to force isolate the RTC slow memory.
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

// GetForceiso Set this bit to force isolate the RTC peripherals.
func (r *RegisterPwcType) GetForceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldForceisoMask) != 0
}

// SetForceiso Set this bit to force isolate the RTC peripherals.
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

// GetForcenoiso Set this bit to disable the force isolation to the RTC peripherals.
func (r *RegisterPwcType) GetForcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldForcenoisoMask) != 0
}

// SetForcenoiso Set this bit to disable the force isolation to the RTC peripherals.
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

// GetFastmemfolwcpu Set 1 to FPD the RTC fast memory when the CPU is powered down. Set 0 to FPD the RTC fast memory when the RTC main state machine is powered down.
func (r *RegisterPwcType) GetFastmemfolwcpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldFastmemfolwcpuMask) != 0
}

// SetFastmemfolwcpu Set 1 to FPD the RTC fast memory when the CPU is powered down. Set 0 to FPD the RTC fast memory when the RTC main state machine is powered down.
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

// GetFastmemforcelpd Set this bit to force not retain the RTC fast memory.
func (r *RegisterPwcType) GetFastmemforcelpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldFastmemforcelpdMask) != 0
}

// SetFastmemforcelpd Set this bit to force not retain the RTC fast memory.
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

// GetFastmemforcelpu Set this bit to force retain the RTC fast memory.
func (r *RegisterPwcType) GetFastmemforcelpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldFastmemforcelpuMask) != 0
}

// SetFastmemforcelpu Set this bit to force retain the RTC fast memory.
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

// GetSlowmemfolwcpu Set 1 to FPD the RTC slow memory when the CPU is powered down. Set 0 to FPD the RTC slow memory when the RTC main state machine is powered down.
func (r *RegisterPwcType) GetSlowmemfolwcpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldSlowmemfolwcpuMask) != 0
}

// SetSlowmemfolwcpu Set 1 to FPD the RTC slow memory when the CPU is powered down. Set 0 to FPD the RTC slow memory when the RTC main state machine is powered down.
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

// GetSlowmemforcelpd Set this bit to force not retain the RTC slow memory.
func (r *RegisterPwcType) GetSlowmemforcelpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldSlowmemforcelpdMask) != 0
}

// SetSlowmemforcelpd Set this bit to force not retain the RTC slow memory.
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

// GetSlowmemforcelpu Set this bit to force retain the RTC slow memory.
func (r *RegisterPwcType) GetSlowmemforcelpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldSlowmemforcelpuMask) != 0
}

// SetSlowmemforcelpu Set this bit to force retain the RTC slow memory.
func (r *RegisterPwcType) SetSlowmemforcelpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwcFieldSlowmemforcelpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwcFieldSlowmemforcelpuMask)
	}
}

const (
	RegisterPwcFieldFastmemforcepdShift = 12
	RegisterPwcFieldFastmemforcepdMask  = 0x1000
)

// GetFastmemforcepd Set this bit to FPD the RTC fast memory.
func (r *RegisterPwcType) GetFastmemforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldFastmemforcepdMask) != 0
}

// SetFastmemforcepd Set this bit to FPD the RTC fast memory.
func (r *RegisterPwcType) SetFastmemforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwcFieldFastmemforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwcFieldFastmemforcepdMask)
	}
}

const (
	RegisterPwcFieldFastmemforcepuShift = 13
	RegisterPwcFieldFastmemforcepuMask  = 0x2000
)

// GetFastmemforcepu Set this bit to FPU the RTC fast memory.
func (r *RegisterPwcType) GetFastmemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldFastmemforcepuMask) != 0
}

// SetFastmemforcepu Set this bit to FPU the RTC fast memory.
func (r *RegisterPwcType) SetFastmemforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwcFieldFastmemforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwcFieldFastmemforcepuMask)
	}
}

const (
	RegisterPwcFieldFastmempdenShift = 14
	RegisterPwcFieldFastmempdenMask  = 0x4000
)

// GetFastmempden Set this bit to enable PD for the RTC fast memory in sleep.
func (r *RegisterPwcType) GetFastmempden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldFastmempdenMask) != 0
}

// SetFastmempden Set this bit to enable PD for the RTC fast memory in sleep.
func (r *RegisterPwcType) SetFastmempden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwcFieldFastmempdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwcFieldFastmempdenMask)
	}
}

const (
	RegisterPwcFieldSlowmemforcepdShift = 15
	RegisterPwcFieldSlowmemforcepdMask  = 0x8000
)

// GetSlowmemforcepd Set this bit to FPD the RTC slow memory.
func (r *RegisterPwcType) GetSlowmemforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldSlowmemforcepdMask) != 0
}

// SetSlowmemforcepd Set this bit to FPD the RTC slow memory.
func (r *RegisterPwcType) SetSlowmemforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwcFieldSlowmemforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwcFieldSlowmemforcepdMask)
	}
}

const (
	RegisterPwcFieldSlowmemforcepuShift = 16
	RegisterPwcFieldSlowmemforcepuMask  = 0x10000
)

// GetSlowmemforcepu Set this bit to FPU the RTC slow memory.
func (r *RegisterPwcType) GetSlowmemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldSlowmemforcepuMask) != 0
}

// SetSlowmemforcepu Set this bit to FPU the RTC slow memory.
func (r *RegisterPwcType) SetSlowmemforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwcFieldSlowmemforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwcFieldSlowmemforcepuMask)
	}
}

const (
	RegisterPwcFieldSlowmempdenShift = 17
	RegisterPwcFieldSlowmempdenMask  = 0x20000
)

// GetSlowmempden Set this bit to enable PD for the RTC slow memory in sleep.
func (r *RegisterPwcType) GetSlowmempden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldSlowmempdenMask) != 0
}

// SetSlowmempden Set this bit to enable PD for the RTC slow memory in sleep.
func (r *RegisterPwcType) SetSlowmempden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwcFieldSlowmempdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwcFieldSlowmempdenMask)
	}
}

const (
	RegisterPwcFieldForcepdShift = 18
	RegisterPwcFieldForcepdMask  = 0x40000
)

// GetForcepd Set this bit to FPD the RTC peripherals.
func (r *RegisterPwcType) GetForcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldForcepdMask) != 0
}

// SetForcepd Set this bit to FPD the RTC peripherals.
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

// GetForcepu Set this bit to FPU the RTC peripherals.
func (r *RegisterPwcType) GetForcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldForcepuMask) != 0
}

// SetForcepu Set this bit to FPU the RTC peripherals.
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

// GetPden Set this bit to enable PD for the RTC peripherals in sleep.
func (r *RegisterPwcType) GetPden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldPdenMask) != 0
}

// SetPden Set this bit to enable PD for the RTC peripherals in sleep.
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

// GetPadforcehold Set this bit the force hold the RTC GPIOs.
func (r *RegisterPwcType) GetPadforcehold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldPadforceholdMask) != 0
}

// SetPadforcehold Set this bit the force hold the RTC GPIOs.
func (r *RegisterPwcType) SetPadforcehold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwcFieldPadforceholdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwcFieldPadforceholdMask)
	}
}

// RegisterDigpwcType Digital system power configuraiton register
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

// GetLslpmemforcepd Set this bit to FPD the memories in the digital system in sleep.
func (r *RegisterDigpwcType) GetLslpmemforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldLslpmemforcepdMask) != 0
}

// SetLslpmemforcepd Set this bit to FPD the memories in the digital system in sleep.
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

// GetLslpmemforcepu Set this bit to FPU the memories in the digital system.
func (r *RegisterDigpwcType) GetLslpmemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldLslpmemforcepuMask) != 0
}

// SetLslpmemforcepu Set this bit to FPU the memories in the digital system.
func (r *RegisterDigpwcType) SetLslpmemforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldLslpmemforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldLslpmemforcepuMask)
	}
}

const (
	RegisterDigpwcFieldRom0forcepdShift = 5
	RegisterDigpwcFieldRom0forcepdMask  = 0x20
)

// GetRom0forcepd ROM force power down
func (r *RegisterDigpwcType) GetRom0forcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldRom0forcepdMask) != 0
}

// SetRom0forcepd ROM force power down
func (r *RegisterDigpwcType) SetRom0forcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldRom0forcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldRom0forcepdMask)
	}
}

const (
	RegisterDigpwcFieldRom0forcepuShift = 6
	RegisterDigpwcFieldRom0forcepuMask  = 0x40
)

// GetRom0forcepu ROM force power up
func (r *RegisterDigpwcType) GetRom0forcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldRom0forcepuMask) != 0
}

// SetRom0forcepu ROM force power up
func (r *RegisterDigpwcType) SetRom0forcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldRom0forcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldRom0forcepuMask)
	}
}

const (
	RegisterDigpwcFieldInterram0forcepdShift = 7
	RegisterDigpwcFieldInterram0forcepdMask  = 0x80
)

// GetInterram0forcepd internal SRAM 0 force power down
func (r *RegisterDigpwcType) GetInterram0forcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldInterram0forcepdMask) != 0
}

// SetInterram0forcepd internal SRAM 0 force power down
func (r *RegisterDigpwcType) SetInterram0forcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldInterram0forcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldInterram0forcepdMask)
	}
}

const (
	RegisterDigpwcFieldInterram0forcepuShift = 8
	RegisterDigpwcFieldInterram0forcepuMask  = 0x100
)

// GetInterram0forcepu internal SRAM 0 force power up
func (r *RegisterDigpwcType) GetInterram0forcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldInterram0forcepuMask) != 0
}

// SetInterram0forcepu internal SRAM 0 force power up
func (r *RegisterDigpwcType) SetInterram0forcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldInterram0forcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldInterram0forcepuMask)
	}
}

const (
	RegisterDigpwcFieldInterram1forcepdShift = 9
	RegisterDigpwcFieldInterram1forcepdMask  = 0x200
)

// GetInterram1forcepd internal SRAM 1 force power down
func (r *RegisterDigpwcType) GetInterram1forcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldInterram1forcepdMask) != 0
}

// SetInterram1forcepd internal SRAM 1 force power down
func (r *RegisterDigpwcType) SetInterram1forcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldInterram1forcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldInterram1forcepdMask)
	}
}

const (
	RegisterDigpwcFieldInterram1forcepuShift = 10
	RegisterDigpwcFieldInterram1forcepuMask  = 0x400
)

// GetInterram1forcepu internal SRAM 1 force power up
func (r *RegisterDigpwcType) GetInterram1forcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldInterram1forcepuMask) != 0
}

// SetInterram1forcepu internal SRAM 1 force power up
func (r *RegisterDigpwcType) SetInterram1forcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldInterram1forcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldInterram1forcepuMask)
	}
}

const (
	RegisterDigpwcFieldInterram2forcepdShift = 11
	RegisterDigpwcFieldInterram2forcepdMask  = 0x800
)

// GetInterram2forcepd internal SRAM 2 force power down
func (r *RegisterDigpwcType) GetInterram2forcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldInterram2forcepdMask) != 0
}

// SetInterram2forcepd internal SRAM 2 force power down
func (r *RegisterDigpwcType) SetInterram2forcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldInterram2forcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldInterram2forcepdMask)
	}
}

const (
	RegisterDigpwcFieldInterram2forcepuShift = 12
	RegisterDigpwcFieldInterram2forcepuMask  = 0x1000
)

// GetInterram2forcepu internal SRAM 2 force power up
func (r *RegisterDigpwcType) GetInterram2forcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldInterram2forcepuMask) != 0
}

// SetInterram2forcepu internal SRAM 2 force power up
func (r *RegisterDigpwcType) SetInterram2forcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldInterram2forcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldInterram2forcepuMask)
	}
}

const (
	RegisterDigpwcFieldInterram3forcepdShift = 13
	RegisterDigpwcFieldInterram3forcepdMask  = 0x2000
)

// GetInterram3forcepd internal SRAM 3 force power down
func (r *RegisterDigpwcType) GetInterram3forcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldInterram3forcepdMask) != 0
}

// SetInterram3forcepd internal SRAM 3 force power down
func (r *RegisterDigpwcType) SetInterram3forcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldInterram3forcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldInterram3forcepdMask)
	}
}

const (
	RegisterDigpwcFieldInterram3forcepuShift = 14
	RegisterDigpwcFieldInterram3forcepuMask  = 0x4000
)

// GetInterram3forcepu internal SRAM 3 force power up
func (r *RegisterDigpwcType) GetInterram3forcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldInterram3forcepuMask) != 0
}

// SetInterram3forcepu internal SRAM 3 force power up
func (r *RegisterDigpwcType) SetInterram3forcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldInterram3forcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldInterram3forcepuMask)
	}
}

const (
	RegisterDigpwcFieldInterram4forcepdShift = 15
	RegisterDigpwcFieldInterram4forcepdMask  = 0x8000
)

// GetInterram4forcepd internal SRAM 4 force power down
func (r *RegisterDigpwcType) GetInterram4forcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldInterram4forcepdMask) != 0
}

// SetInterram4forcepd internal SRAM 4 force power down
func (r *RegisterDigpwcType) SetInterram4forcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldInterram4forcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldInterram4forcepdMask)
	}
}

const (
	RegisterDigpwcFieldInterram4forcepuShift = 16
	RegisterDigpwcFieldInterram4forcepuMask  = 0x10000
)

// GetInterram4forcepu internal SRAM 4 force power up
func (r *RegisterDigpwcType) GetInterram4forcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldInterram4forcepuMask) != 0
}

// SetInterram4forcepu internal SRAM 4 force power up
func (r *RegisterDigpwcType) SetInterram4forcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldInterram4forcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldInterram4forcepuMask)
	}
}

const (
	RegisterDigpwcFieldWififorcepdShift = 17
	RegisterDigpwcFieldWififorcepdMask  = 0x20000
)

// GetWififorcepd Set this bit to FPD the Wi-Fi circuit.
func (r *RegisterDigpwcType) GetWififorcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldWififorcepdMask) != 0
}

// SetWififorcepd Set this bit to FPD the Wi-Fi circuit.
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

// GetWififorcepu Set this bit to FPU the Wi-Fi circuit.
func (r *RegisterDigpwcType) GetWififorcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldWififorcepuMask) != 0
}

// SetWififorcepu Set this bit to FPU the Wi-Fi circuit.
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

// GetDgwrapforcepd Set this bit to FPD the digital system.
func (r *RegisterDigpwcType) GetDgwrapforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldDgwrapforcepdMask) != 0
}

// SetDgwrapforcepd Set this bit to FPD the digital system.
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

// GetDgwrapforcepu Set this bit to FPD the DC-DC convertor in the digital system.
func (r *RegisterDigpwcType) GetDgwrapforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldDgwrapforcepuMask) != 0
}

// SetDgwrapforcepu Set this bit to FPD the DC-DC convertor in the digital system.
func (r *RegisterDigpwcType) SetDgwrapforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldDgwrapforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldDgwrapforcepuMask)
	}
}

const (
	RegisterDigpwcFieldDgdcdcforcepdShift = 21
	RegisterDigpwcFieldDgdcdcforcepdMask  = 0x200000
)

// GetDgdcdcforcepd Set this bit to FPD the DC-DC convertor in the digital system.
func (r *RegisterDigpwcType) GetDgdcdcforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldDgdcdcforcepdMask) != 0
}

// SetDgdcdcforcepd Set this bit to FPD the DC-DC convertor in the digital system.
func (r *RegisterDigpwcType) SetDgdcdcforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldDgdcdcforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldDgdcdcforcepdMask)
	}
}

const (
	RegisterDigpwcFieldDgdcdcforcepuShift = 22
	RegisterDigpwcFieldDgdcdcforcepuMask  = 0x400000
)

// GetDgdcdcforcepu Set this bit to FPU the DC-DC convertor in the digital system.
func (r *RegisterDigpwcType) GetDgdcdcforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldDgdcdcforcepuMask) != 0
}

// SetDgdcdcforcepu Set this bit to FPU the DC-DC convertor in the digital system.
func (r *RegisterDigpwcType) SetDgdcdcforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldDgdcdcforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldDgdcdcforcepuMask)
	}
}

const (
	RegisterDigpwcFieldDgdcdcpdenShift = 23
	RegisterDigpwcFieldDgdcdcpdenMask  = 0x800000
)

// GetDgdcdcpden Set this bit to enable PD for the DC-DC convertor in the digital system.
func (r *RegisterDigpwcType) GetDgdcdcpden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldDgdcdcpdenMask) != 0
}

// SetDgdcdcpden Set this bit to enable PD for the DC-DC convertor in the digital system.
func (r *RegisterDigpwcType) SetDgdcdcpden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldDgdcdcpdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldDgdcdcpdenMask)
	}
}

const (
	RegisterDigpwcFieldRom0pdenShift = 24
	RegisterDigpwcFieldRom0pdenMask  = 0x1000000
)

// GetRom0pden enable power down ROM in sleep
func (r *RegisterDigpwcType) GetRom0pden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldRom0pdenMask) != 0
}

// SetRom0pden enable power down ROM in sleep
func (r *RegisterDigpwcType) SetRom0pden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldRom0pdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldRom0pdenMask)
	}
}

const (
	RegisterDigpwcFieldInterram0pdenShift = 25
	RegisterDigpwcFieldInterram0pdenMask  = 0x2000000
)

// GetInterram0pden enable power down internal SRAM 0 in sleep
func (r *RegisterDigpwcType) GetInterram0pden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldInterram0pdenMask) != 0
}

// SetInterram0pden enable power down internal SRAM 0 in sleep
func (r *RegisterDigpwcType) SetInterram0pden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldInterram0pdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldInterram0pdenMask)
	}
}

const (
	RegisterDigpwcFieldInterram1pdenShift = 26
	RegisterDigpwcFieldInterram1pdenMask  = 0x4000000
)

// GetInterram1pden enable power down internal SRAM 1 in sleep
func (r *RegisterDigpwcType) GetInterram1pden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldInterram1pdenMask) != 0
}

// SetInterram1pden enable power down internal SRAM 1 in sleep
func (r *RegisterDigpwcType) SetInterram1pden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldInterram1pdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldInterram1pdenMask)
	}
}

const (
	RegisterDigpwcFieldInterram2pdenShift = 27
	RegisterDigpwcFieldInterram2pdenMask  = 0x8000000
)

// GetInterram2pden enable power down internal SRAM 2 in sleep
func (r *RegisterDigpwcType) GetInterram2pden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldInterram2pdenMask) != 0
}

// SetInterram2pden enable power down internal SRAM 2 in sleep
func (r *RegisterDigpwcType) SetInterram2pden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldInterram2pdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldInterram2pdenMask)
	}
}

const (
	RegisterDigpwcFieldInterram3pdenShift = 28
	RegisterDigpwcFieldInterram3pdenMask  = 0x10000000
)

// GetInterram3pden enable power down internal SRAM 3 in sleep
func (r *RegisterDigpwcType) GetInterram3pden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldInterram3pdenMask) != 0
}

// SetInterram3pden enable power down internal SRAM 3 in sleep
func (r *RegisterDigpwcType) SetInterram3pden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldInterram3pdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldInterram3pdenMask)
	}
}

const (
	RegisterDigpwcFieldInterram4pdenShift = 29
	RegisterDigpwcFieldInterram4pdenMask  = 0x20000000
)

// GetInterram4pden enable power down internal SRAM 4 in sleep
func (r *RegisterDigpwcType) GetInterram4pden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldInterram4pdenMask) != 0
}

// SetInterram4pden enable power down internal SRAM 4 in sleep
func (r *RegisterDigpwcType) SetInterram4pden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldInterram4pdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldInterram4pdenMask)
	}
}

const (
	RegisterDigpwcFieldWifipdenShift = 30
	RegisterDigpwcFieldWifipdenMask  = 0x40000000
)

// GetWifipden Set this bit to enable PD for the Wi-Fi circuit in sleep.
func (r *RegisterDigpwcType) GetWifipden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldWifipdenMask) != 0
}

// SetWifipden Set this bit to enable PD for the Wi-Fi circuit in sleep.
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

// GetDgwrappden Set this bit to enable PD for the digital system in sleep.
func (r *RegisterDigpwcType) GetDgwrappden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldDgwrappdenMask) != 0
}

// SetDgwrappden Set this bit to enable PD for the digital system in sleep.
func (r *RegisterDigpwcType) SetDgwrappden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldDgwrappdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldDgwrappdenMask)
	}
}

// RegisterDigisoType Digital system ISO configuration register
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

func (r *RegisterDigisoType) GetForceoff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldForceoffMask) != 0
}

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

func (r *RegisterDigisoType) GetForceon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldForceonMask) != 0
}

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

// GetDgpadautohold Indicates the auto-hold status of the digital GPIOs.
func (r *RegisterDigisoType) GetDgpadautohold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldDgpadautoholdMask) != 0
}

const (
	RegisterDigisoFieldClrdgpadautoholdShift = 10
	RegisterDigisoFieldClrdgpadautoholdMask  = 0x400
)

// SetClrdgpadautohold Se this bit to clear the auto-hold enabler for the digital GPIOs.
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

// GetDgpadautoholden Se this bit to allow the digital GPIOs to enter the autohold status.
func (r *RegisterDigisoType) GetDgpadautoholden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldDgpadautoholdenMask) != 0
}

// SetDgpadautoholden Se this bit to allow the digital GPIOs to enter the autohold status.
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

// GetDgpadforcenoiso Set this bit to disable the force isolation to the digital GPIOs.
func (r *RegisterDigisoType) GetDgpadforcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldDgpadforcenoisoMask) != 0
}

// SetDgpadforcenoiso Set this bit to disable the force isolation to the digital GPIOs.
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

// GetDgpadforceiso Set this bit to force isolate the digital GPIOs.
func (r *RegisterDigisoType) GetDgpadforceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldDgpadforceisoMask) != 0
}

// SetDgpadforceiso Set this bit to force isolate the digital GPIOs.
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

// GetDgpadforceunhold Set this bit the force unhold the digital GPIOs.
func (r *RegisterDigisoType) GetDgpadforceunhold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldDgpadforceunholdMask) != 0
}

// SetDgpadforceunhold Set this bit the force unhold the digital GPIOs.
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

// GetDgpadforcehold Set this bit the force hold the digital GPIOs.
func (r *RegisterDigisoType) GetDgpadforcehold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldDgpadforceholdMask) != 0
}

// SetDgpadforcehold Set this bit the force hold the digital GPIOs.
func (r *RegisterDigisoType) SetDgpadforcehold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldDgpadforceholdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldDgpadforceholdMask)
	}
}

const (
	RegisterDigisoFieldRom0forceisoShift = 16
	RegisterDigisoFieldRom0forceisoMask  = 0x10000
)

// GetRom0forceiso ROM force ISO
func (r *RegisterDigisoType) GetRom0forceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldRom0forceisoMask) != 0
}

// SetRom0forceiso ROM force ISO
func (r *RegisterDigisoType) SetRom0forceiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldRom0forceisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldRom0forceisoMask)
	}
}

const (
	RegisterDigisoFieldRom0forcenoisoShift = 17
	RegisterDigisoFieldRom0forcenoisoMask  = 0x20000
)

// GetRom0forcenoiso ROM force no ISO
func (r *RegisterDigisoType) GetRom0forcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldRom0forcenoisoMask) != 0
}

// SetRom0forcenoiso ROM force no ISO
func (r *RegisterDigisoType) SetRom0forcenoiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldRom0forcenoisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldRom0forcenoisoMask)
	}
}

const (
	RegisterDigisoFieldInterram0forceisoShift = 18
	RegisterDigisoFieldInterram0forceisoMask  = 0x40000
)

// GetInterram0forceiso internal SRAM 0 force ISO
func (r *RegisterDigisoType) GetInterram0forceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldInterram0forceisoMask) != 0
}

// SetInterram0forceiso internal SRAM 0 force ISO
func (r *RegisterDigisoType) SetInterram0forceiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldInterram0forceisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldInterram0forceisoMask)
	}
}

const (
	RegisterDigisoFieldInterram0forcenoisoShift = 19
	RegisterDigisoFieldInterram0forcenoisoMask  = 0x80000
)

// GetInterram0forcenoiso internal SRAM 0 force no ISO
func (r *RegisterDigisoType) GetInterram0forcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldInterram0forcenoisoMask) != 0
}

// SetInterram0forcenoiso internal SRAM 0 force no ISO
func (r *RegisterDigisoType) SetInterram0forcenoiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldInterram0forcenoisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldInterram0forcenoisoMask)
	}
}

const (
	RegisterDigisoFieldInterram1forceisoShift = 20
	RegisterDigisoFieldInterram1forceisoMask  = 0x100000
)

// GetInterram1forceiso internal SRAM 1 force ISO
func (r *RegisterDigisoType) GetInterram1forceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldInterram1forceisoMask) != 0
}

// SetInterram1forceiso internal SRAM 1 force ISO
func (r *RegisterDigisoType) SetInterram1forceiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldInterram1forceisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldInterram1forceisoMask)
	}
}

const (
	RegisterDigisoFieldInterram1forcenoisoShift = 21
	RegisterDigisoFieldInterram1forcenoisoMask  = 0x200000
)

// GetInterram1forcenoiso internal SRAM 1 force no ISO
func (r *RegisterDigisoType) GetInterram1forcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldInterram1forcenoisoMask) != 0
}

// SetInterram1forcenoiso internal SRAM 1 force no ISO
func (r *RegisterDigisoType) SetInterram1forcenoiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldInterram1forcenoisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldInterram1forcenoisoMask)
	}
}

const (
	RegisterDigisoFieldInterram2forceisoShift = 22
	RegisterDigisoFieldInterram2forceisoMask  = 0x400000
)

// GetInterram2forceiso internal SRAM 2 force ISO
func (r *RegisterDigisoType) GetInterram2forceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldInterram2forceisoMask) != 0
}

// SetInterram2forceiso internal SRAM 2 force ISO
func (r *RegisterDigisoType) SetInterram2forceiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldInterram2forceisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldInterram2forceisoMask)
	}
}

const (
	RegisterDigisoFieldInterram2forcenoisoShift = 23
	RegisterDigisoFieldInterram2forcenoisoMask  = 0x800000
)

// GetInterram2forcenoiso internal SRAM 2 force no ISO
func (r *RegisterDigisoType) GetInterram2forcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldInterram2forcenoisoMask) != 0
}

// SetInterram2forcenoiso internal SRAM 2 force no ISO
func (r *RegisterDigisoType) SetInterram2forcenoiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldInterram2forcenoisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldInterram2forcenoisoMask)
	}
}

const (
	RegisterDigisoFieldInterram3forceisoShift = 24
	RegisterDigisoFieldInterram3forceisoMask  = 0x1000000
)

// GetInterram3forceiso internal SRAM 3 force ISO
func (r *RegisterDigisoType) GetInterram3forceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldInterram3forceisoMask) != 0
}

// SetInterram3forceiso internal SRAM 3 force ISO
func (r *RegisterDigisoType) SetInterram3forceiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldInterram3forceisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldInterram3forceisoMask)
	}
}

const (
	RegisterDigisoFieldInterram3forcenoisoShift = 25
	RegisterDigisoFieldInterram3forcenoisoMask  = 0x2000000
)

// GetInterram3forcenoiso internal SRAM 3 force no ISO
func (r *RegisterDigisoType) GetInterram3forcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldInterram3forcenoisoMask) != 0
}

// SetInterram3forcenoiso internal SRAM 3 force no ISO
func (r *RegisterDigisoType) SetInterram3forcenoiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldInterram3forcenoisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldInterram3forcenoisoMask)
	}
}

const (
	RegisterDigisoFieldInterram4forceisoShift = 26
	RegisterDigisoFieldInterram4forceisoMask  = 0x4000000
)

// GetInterram4forceiso internal SRAM 4 force ISO
func (r *RegisterDigisoType) GetInterram4forceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldInterram4forceisoMask) != 0
}

// SetInterram4forceiso internal SRAM 4 force ISO
func (r *RegisterDigisoType) SetInterram4forceiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldInterram4forceisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldInterram4forceisoMask)
	}
}

const (
	RegisterDigisoFieldInterram4forcenoisoShift = 27
	RegisterDigisoFieldInterram4forcenoisoMask  = 0x8000000
)

// GetInterram4forcenoiso internal SRAM 4 force no ISO
func (r *RegisterDigisoType) GetInterram4forcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldInterram4forcenoisoMask) != 0
}

// SetInterram4forcenoiso internal SRAM 4 force no ISO
func (r *RegisterDigisoType) SetInterram4forcenoiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldInterram4forcenoisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldInterram4forcenoisoMask)
	}
}

const (
	RegisterDigisoFieldWififorceisoShift = 28
	RegisterDigisoFieldWififorceisoMask  = 0x10000000
)

// GetWififorceiso Set this bit to force isolate the Wi-Fi circuits.
func (r *RegisterDigisoType) GetWififorceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldWififorceisoMask) != 0
}

// SetWififorceiso Set this bit to force isolate the Wi-Fi circuits.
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

// GetWififorcenoiso Set this bit to disable the force isolation to the Wi-Fi circuits.
func (r *RegisterDigisoType) GetWififorcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldWififorcenoisoMask) != 0
}

// SetWififorcenoiso Set this bit to disable the force isolation to the Wi-Fi circuits.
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

// GetDgwrapforceiso Set this bit to force isolate the digital system.
func (r *RegisterDigisoType) GetDgwrapforceiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldDgwrapforceisoMask) != 0
}

// SetDgwrapforceiso Set this bit to force isolate the digital system.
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

// GetDgwrapforcenoiso Set this bit to disable the force isolation to the digital system.
func (r *RegisterDigisoType) GetDgwrapforcenoiso() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigisoFieldDgwrapforcenoisoMask) != 0
}

// SetDgwrapforcenoiso Set this bit to disable the force isolation to the digital system.
func (r *RegisterDigisoType) SetDgwrapforcenoiso(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigisoFieldDgwrapforcenoisoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigisoFieldDgwrapforcenoisoMask)
	}
}

// RegisterWdtconfig0Type RTC watchdog configuration register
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

// GetWdtpauseinslp Set this bit to pause the watchdog in sleep.
func (r *RegisterWdtconfig0Type) GetWdtpauseinslp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtpauseinslpMask) != 0
}

// SetWdtpauseinslp Set this bit to pause the watchdog in sleep.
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

// GetWdtprocpureseten Set this bit to allow the watchdog to be able to reset CPU.
func (r *RegisterWdtconfig0Type) GetWdtprocpureseten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtprocpuresetenMask) != 0
}

// SetWdtprocpureseten Set this bit to allow the watchdog to be able to reset CPU.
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

// GetWdtflashbootmoden Set this bit to enable watchdog when the chip boots from flash.
func (r *RegisterWdtconfig0Type) GetWdtflashbootmoden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtflashbootmodenMask) != 0
}

// SetWdtflashbootmoden Set this bit to enable watchdog when the chip boots from flash.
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

// GetWdtsysresetlength Sets the length of the system reset counter.
func (r *RegisterWdtconfig0Type) GetWdtsysresetlength() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtsysresetlengthMask) >> RegisterWdtconfig0FieldWdtsysresetlengthShift)
}

// SetWdtsysresetlength Sets the length of the system reset counter.
func (r *RegisterWdtconfig0Type) SetWdtsysresetlength(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtsysresetlengthMask)|(uint32(value)<<RegisterWdtconfig0FieldWdtsysresetlengthShift))
}

const (
	RegisterWdtconfig0FieldWdtcpuresetlengthShift = 16
	RegisterWdtconfig0FieldWdtcpuresetlengthMask  = 0x70000
)

// GetWdtcpuresetlength Sets the length of the CPU reset counter.
func (r *RegisterWdtconfig0Type) GetWdtcpuresetlength() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtcpuresetlengthMask) >> RegisterWdtconfig0FieldWdtcpuresetlengthShift)
}

// SetWdtcpuresetlength Sets the length of the CPU reset counter.
func (r *RegisterWdtconfig0Type) SetWdtcpuresetlength(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtcpuresetlengthMask)|(uint32(value)<<RegisterWdtconfig0FieldWdtcpuresetlengthShift))
}

const (
	RegisterWdtconfig0FieldWdtstg3Shift = 19
	RegisterWdtconfig0FieldWdtstg3Mask  = 0x380000
)

// GetWdtstg3 1: enable at the interrupt stage 2: enable at the CPU stage 3: enable at the system stage 4: enable at the system and RTC stage.
func (r *RegisterWdtconfig0Type) GetWdtstg3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtstg3Mask) >> RegisterWdtconfig0FieldWdtstg3Shift)
}

// SetWdtstg3 1: enable at the interrupt stage 2: enable at the CPU stage 3: enable at the system stage 4: enable at the system and RTC stage.
func (r *RegisterWdtconfig0Type) SetWdtstg3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtstg3Mask)|(uint32(value)<<RegisterWdtconfig0FieldWdtstg3Shift))
}

const (
	RegisterWdtconfig0FieldWdtstg2Shift = 22
	RegisterWdtconfig0FieldWdtstg2Mask  = 0x1c00000
)

// GetWdtstg2 1: enable at the interrupt stage 2: enable at the CPU stage 3: enable at the system stage 4: enable at the system and RTC stage.
func (r *RegisterWdtconfig0Type) GetWdtstg2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtstg2Mask) >> RegisterWdtconfig0FieldWdtstg2Shift)
}

// SetWdtstg2 1: enable at the interrupt stage 2: enable at the CPU stage 3: enable at the system stage 4: enable at the system and RTC stage.
func (r *RegisterWdtconfig0Type) SetWdtstg2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtstg2Mask)|(uint32(value)<<RegisterWdtconfig0FieldWdtstg2Shift))
}

const (
	RegisterWdtconfig0FieldWdtstg1Shift = 25
	RegisterWdtconfig0FieldWdtstg1Mask  = 0xe000000
)

// GetWdtstg1 1: enable at the interrupt stage 2: enable at the CPU stage 3: enable at the system stage 4: enable at the system and RTC stage.
func (r *RegisterWdtconfig0Type) GetWdtstg1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtstg1Mask) >> RegisterWdtconfig0FieldWdtstg1Shift)
}

// SetWdtstg1 1: enable at the interrupt stage 2: enable at the CPU stage 3: enable at the system stage 4: enable at the system and RTC stage.
func (r *RegisterWdtconfig0Type) SetWdtstg1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtstg1Mask)|(uint32(value)<<RegisterWdtconfig0FieldWdtstg1Shift))
}

const (
	RegisterWdtconfig0FieldWdtstg0Shift = 28
	RegisterWdtconfig0FieldWdtstg0Mask  = 0x70000000
)

// GetWdtstg0 1: enable at the interrupt stage 2: enable at the CPU stage 3: enable at the system stage 4: enable at the system and RTC stage.
func (r *RegisterWdtconfig0Type) GetWdtstg0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtstg0Mask) >> RegisterWdtconfig0FieldWdtstg0Shift)
}

// SetWdtstg0 1: enable at the interrupt stage 2: enable at the CPU stage 3: enable at the system stage 4: enable at the system and RTC stage.
func (r *RegisterWdtconfig0Type) SetWdtstg0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtstg0Mask)|(uint32(value)<<RegisterWdtconfig0FieldWdtstg0Shift))
}

const (
	RegisterWdtconfig0FieldWdtenShift = 31
	RegisterWdtconfig0FieldWdtenMask  = 0x80000000
)

// GetWdten Set this bit to enable the RTC watchdog.
func (r *RegisterWdtconfig0Type) GetWdten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtenMask) != 0
}

// SetWdten Set this bit to enable the RTC watchdog.
func (r *RegisterWdtconfig0Type) SetWdten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdtconfig0FieldWdtenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtenMask)
	}
}

// RegisterWdtconfig1Type Configures the hold time of RTC watchdog at level 1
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

// GetWdtstg0hold Configures the hold time of RTC watchdog at level 1.
func (r *RegisterWdtconfig1Type) GetWdtstg0hold() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig1FieldWdtstg0holdMask) >> RegisterWdtconfig1FieldWdtstg0holdShift)
}

// SetWdtstg0hold Configures the hold time of RTC watchdog at level 1.
func (r *RegisterWdtconfig1Type) SetWdtstg0hold(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig1FieldWdtstg0holdMask)|(uint32(value)<<RegisterWdtconfig1FieldWdtstg0holdShift))
}

// RegisterWdtconfig2Type Configures the hold time of RTC watchdog at level 2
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

// GetWdtstg1hold Configures the hold time of RTC watchdog at level 2.
func (r *RegisterWdtconfig2Type) GetWdtstg1hold() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig2FieldWdtstg1holdMask) >> RegisterWdtconfig2FieldWdtstg1holdShift)
}

// SetWdtstg1hold Configures the hold time of RTC watchdog at level 2.
func (r *RegisterWdtconfig2Type) SetWdtstg1hold(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig2FieldWdtstg1holdMask)|(uint32(value)<<RegisterWdtconfig2FieldWdtstg1holdShift))
}

// RegisterWdtconfig3Type Configures the hold time of RTC watchdog at level 3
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

// GetWdtstg2hold Configures the hold time of RTC watchdog at level 3.
func (r *RegisterWdtconfig3Type) GetWdtstg2hold() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig3FieldWdtstg2holdMask) >> RegisterWdtconfig3FieldWdtstg2holdShift)
}

// SetWdtstg2hold Configures the hold time of RTC watchdog at level 3.
func (r *RegisterWdtconfig3Type) SetWdtstg2hold(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig3FieldWdtstg2holdMask)|(uint32(value)<<RegisterWdtconfig3FieldWdtstg2holdShift))
}

// RegisterWdtconfig4Type Configures the hold time of RTC watchdog at level 4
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

// GetWdtstg3hold Configures the hold time of RTC watchdog at level 4.
func (r *RegisterWdtconfig4Type) GetWdtstg3hold() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig4FieldWdtstg3holdMask) >> RegisterWdtconfig4FieldWdtstg3holdShift)
}

// SetWdtstg3hold Configures the hold time of RTC watchdog at level 4.
func (r *RegisterWdtconfig4Type) SetWdtstg3hold(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig4FieldWdtstg3holdMask)|(uint32(value)<<RegisterWdtconfig4FieldWdtstg3holdShift))
}

// RegisterWdtfeedType RTC watchdog SW feed configuration register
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

// SetWdtfeed Set 1 to feed the RTC watchdog.
func (r *RegisterWdtfeedType) SetWdtfeed(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdtfeedFieldWdtfeedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdtfeedFieldWdtfeedMask)
	}
}

// RegisterWdtwprotectType RTC watchdog write protection configuration register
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

// GetWdtwkey Sets the write protection key of the watchdog.
func (r *RegisterWdtwprotectType) GetWdtwkey() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtwprotectFieldWdtwkeyMask) >> RegisterWdtwprotectFieldWdtwkeyShift)
}

// SetWdtwkey Sets the write protection key of the watchdog.
func (r *RegisterWdtwprotectType) SetWdtwkey(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtwprotectFieldWdtwkeyMask)|(uint32(value)<<RegisterWdtwprotectFieldWdtwkeyShift))
}

// RegisterSwdconfType Super watchdog configuration register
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

// GetSwdresetflag Indicates the super watchdog reset flag.
func (r *RegisterSwdconfType) GetSwdresetflag() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwdconfFieldSwdresetflagMask) != 0
}

const (
	RegisterSwdconfFieldSwdfeedintShift = 1
	RegisterSwdconfFieldSwdfeedintMask  = 0x2
)

// GetSwdfeedint Receiving this interrupt leads to feeding the super watchdog via SW.
func (r *RegisterSwdconfType) GetSwdfeedint() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwdconfFieldSwdfeedintMask) != 0
}

const (
	RegisterSwdconfFieldSwdsignalwidthShift = 18
	RegisterSwdconfFieldSwdsignalwidthMask  = 0xffc0000
)

// GetSwdsignalwidth Adjusts the signal width sent to the super watchdog.
func (r *RegisterSwdconfType) GetSwdsignalwidth() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSwdconfFieldSwdsignalwidthMask) >> RegisterSwdconfFieldSwdsignalwidthShift)
}

// SetSwdsignalwidth Adjusts the signal width sent to the super watchdog.
func (r *RegisterSwdconfType) SetSwdsignalwidth(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwdconfFieldSwdsignalwidthMask)|(uint32(value)<<RegisterSwdconfFieldSwdsignalwidthShift))
}

const (
	RegisterSwdconfFieldSwdrstflagclrShift = 28
	RegisterSwdconfFieldSwdrstflagclrMask  = 0x10000000
)

// SetSwdrstflagclr Set to reset the super watchdog reset flag.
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

// SetSwdfeed Set to feed the super watchdog via SW.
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

// GetSwddisable Set this bit to disable super watchdog.
func (r *RegisterSwdconfType) GetSwddisable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwdconfFieldSwddisableMask) != 0
}

// SetSwddisable Set this bit to disable super watchdog.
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

// GetSwdautofeeden Set this bit to enable automatic watchdog feeding upon interrupts.
func (r *RegisterSwdconfType) GetSwdautofeeden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSwdconfFieldSwdautofeedenMask) != 0
}

// SetSwdautofeeden Set this bit to enable automatic watchdog feeding upon interrupts.
func (r *RegisterSwdconfType) SetSwdautofeeden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSwdconfFieldSwdautofeedenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSwdconfFieldSwdautofeedenMask)
	}
}

// RegisterSwdwprotectType Super watchdog write protection configuration register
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

// GetSwdwkey Sets the write protection key of the super watchdog.
func (r *RegisterSwdwprotectType) GetSwdwkey() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSwdwprotectFieldSwdwkeyMask) >> RegisterSwdwprotectFieldSwdwkeyShift)
}

// SetSwdwkey Sets the write protection key of the super watchdog.
func (r *RegisterSwdwprotectType) SetSwdwkey(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwdwprotectFieldSwdwkeyMask)|(uint32(value)<<RegisterSwdwprotectFieldSwdwkeyShift))
}

// RegisterSwcpustallType CPU stall configuration register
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

// GetSwstallappcpuc1 {reg_sw_stall_appcpu_c1[5:0] reg_sw_stall_appcpu_c0[1:0]} == 0x86 will stall APP CPU
func (r *RegisterSwcpustallType) GetSwstallappcpuc1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSwcpustallFieldSwstallappcpuc1Mask) >> RegisterSwcpustallFieldSwstallappcpuc1Shift)
}

// SetSwstallappcpuc1 {reg_sw_stall_appcpu_c1[5:0] reg_sw_stall_appcpu_c0[1:0]} == 0x86 will stall APP CPU
func (r *RegisterSwcpustallType) SetSwstallappcpuc1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwcpustallFieldSwstallappcpuc1Mask)|(uint32(value)<<RegisterSwcpustallFieldSwstallappcpuc1Shift))
}

const (
	RegisterSwcpustallFieldSwstallprocpuc1Shift = 26
	RegisterSwcpustallFieldSwstallprocpuc1Mask  = 0xfc000000
)

// GetSwstallprocpuc1 Set this bit to allow the SW to be able to send the CPU into stalling.
func (r *RegisterSwcpustallType) GetSwstallprocpuc1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSwcpustallFieldSwstallprocpuc1Mask) >> RegisterSwcpustallFieldSwstallprocpuc1Shift)
}

// SetSwstallprocpuc1 Set this bit to allow the SW to be able to send the CPU into stalling.
func (r *RegisterSwcpustallType) SetSwstallprocpuc1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwcpustallFieldSwstallprocpuc1Mask)|(uint32(value)<<RegisterSwcpustallFieldSwstallprocpuc1Shift))
}

// RegisterStore4Type Reservation register 4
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

// GetScratch4 Reservation register 4.
func (r *RegisterStore4Type) GetScratch4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStore4FieldScratch4Mask) >> RegisterStore4FieldScratch4Shift)
}

// SetScratch4 Reservation register 4.
func (r *RegisterStore4Type) SetScratch4(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStore4FieldScratch4Mask)|(uint32(value)<<RegisterStore4FieldScratch4Shift))
}

// RegisterStore5Type Reservation register 5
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

// GetScratch5 Reservation register 5.
func (r *RegisterStore5Type) GetScratch5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStore5FieldScratch5Mask) >> RegisterStore5FieldScratch5Shift)
}

// SetScratch5 Reservation register 5.
func (r *RegisterStore5Type) SetScratch5(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStore5FieldScratch5Mask)|(uint32(value)<<RegisterStore5FieldScratch5Shift))
}

// RegisterStore6Type Reservation register 6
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

// GetScratch6 Reservation register 6.
func (r *RegisterStore6Type) GetScratch6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStore6FieldScratch6Mask) >> RegisterStore6FieldScratch6Shift)
}

// SetScratch6 Reservation register 6.
func (r *RegisterStore6Type) SetScratch6(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStore6FieldScratch6Mask)|(uint32(value)<<RegisterStore6FieldScratch6Shift))
}

// RegisterStore7Type Reservation register 7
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

// GetScratch7 Reservation register 7.
func (r *RegisterStore7Type) GetScratch7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStore7FieldScratch7Mask) >> RegisterStore7FieldScratch7Shift)
}

// SetScratch7 Reservation register 7.
func (r *RegisterStore7Type) SetScratch7(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStore7FieldScratch7Mask)|(uint32(value)<<RegisterStore7FieldScratch7Shift))
}

// RegisterLowpowerstType RTC main state machine status register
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

// GetRdyforwakeup Indicates the RTC is ready to be triggered by any wakeup source.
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

// RegisterDiag0Type debug register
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

// RegisterPadholdType Configures the hold options for RTC GPIOs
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

// GetTouchpad0hold Sets the touch GPIO 0 to hold.
func (r *RegisterPadholdType) GetTouchpad0hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldTouchpad0holdMask) != 0
}

// SetTouchpad0hold Sets the touch GPIO 0 to hold.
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

// GetTouchpad1hold Sets the touch GPIO 1 to hold.
func (r *RegisterPadholdType) GetTouchpad1hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldTouchpad1holdMask) != 0
}

// SetTouchpad1hold Sets the touch GPIO 1 to hold.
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

// GetTouchpad2hold Sets the touch GPIO 2 to hold.
func (r *RegisterPadholdType) GetTouchpad2hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldTouchpad2holdMask) != 0
}

// SetTouchpad2hold Sets the touch GPIO 2 to hold.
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

// GetTouchpad3hold Sets the touch GPIO 3 to hold.
func (r *RegisterPadholdType) GetTouchpad3hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldTouchpad3holdMask) != 0
}

// SetTouchpad3hold Sets the touch GPIO 3 to hold.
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

// GetTouchpad4hold Sets the touch GPIO 4 to hold.
func (r *RegisterPadholdType) GetTouchpad4hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldTouchpad4holdMask) != 0
}

// SetTouchpad4hold Sets the touch GPIO 4 to hold.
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

// GetTouchpad5hold Sets the touch GPIO 5 to hold.
func (r *RegisterPadholdType) GetTouchpad5hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldTouchpad5holdMask) != 0
}

// SetTouchpad5hold Sets the touch GPIO 5 to hold.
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

// GetTouchpad6hold Sets the touch GPIO 6 to hold.
func (r *RegisterPadholdType) GetTouchpad6hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldTouchpad6holdMask) != 0
}

// SetTouchpad6hold Sets the touch GPIO 6 to hold.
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

// GetTouchpad7hold Sets the touch GPIO 7 to hold.
func (r *RegisterPadholdType) GetTouchpad7hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldTouchpad7holdMask) != 0
}

// SetTouchpad7hold Sets the touch GPIO 7 to hold.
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

// GetTouchpad8hold Sets the touch GPIO 8 to hold.
func (r *RegisterPadholdType) GetTouchpad8hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldTouchpad8holdMask) != 0
}

// SetTouchpad8hold Sets the touch GPIO 8 to hold.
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

// GetTouchpad9hold Sets the touch GPIO 9 to hold.
func (r *RegisterPadholdType) GetTouchpad9hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldTouchpad9holdMask) != 0
}

// SetTouchpad9hold Sets the touch GPIO 9 to hold.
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

// GetTouchpad10hold Sets the touch GPIO 10 to hold.
func (r *RegisterPadholdType) GetTouchpad10hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldTouchpad10holdMask) != 0
}

// SetTouchpad10hold Sets the touch GPIO 10 to hold.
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

// GetTouchpad11hold Sets the touch GPIO 11 to hold.
func (r *RegisterPadholdType) GetTouchpad11hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldTouchpad11holdMask) != 0
}

// SetTouchpad11hold Sets the touch GPIO 11 to hold.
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

// GetTouchpad12hold Sets the touch GPIO 12 to hold.
func (r *RegisterPadholdType) GetTouchpad12hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldTouchpad12holdMask) != 0
}

// SetTouchpad12hold Sets the touch GPIO 12 to hold.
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

// GetTouchpad13hold Sets the touch GPIO 13 to hold.
func (r *RegisterPadholdType) GetTouchpad13hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldTouchpad13holdMask) != 0
}

// SetTouchpad13hold Sets the touch GPIO 13 to hold.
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

// GetTouchpad14hold Sets the touch GPIO 14 to hold.
func (r *RegisterPadholdType) GetTouchpad14hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldTouchpad14holdMask) != 0
}

// SetTouchpad14hold Sets the touch GPIO 14 to hold.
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

// GetX32phold Sets the x32p to hold.
func (r *RegisterPadholdType) GetX32phold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldX32pholdMask) != 0
}

// SetX32phold Sets the x32p to hold.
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

// GetX32nhold Sets the x32n to hold.
func (r *RegisterPadholdType) GetX32nhold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldX32nholdMask) != 0
}

// SetX32nhold Sets the x32n to hold.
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

// GetPdac1hold Sets the pdac1 to hold.
func (r *RegisterPadholdType) GetPdac1hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldPdac1holdMask) != 0
}

// SetPdac1hold Sets the pdac1 to hold.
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

// GetPdac2hold Sets the pdac2 to hold.
func (r *RegisterPadholdType) GetPdac2hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldPdac2holdMask) != 0
}

// SetPdac2hold Sets the pdac2 to hold.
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

// GetPad19hold Sets the RTG GPIO 19 to hold.
func (r *RegisterPadholdType) GetPad19hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldPad19holdMask) != 0
}

// SetPad19hold Sets the RTG GPIO 19 to hold.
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

// GetPad20hold Sets the RTG GPIO 20 to hold.
func (r *RegisterPadholdType) GetPad20hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldPad20holdMask) != 0
}

// SetPad20hold Sets the RTG GPIO 20 to hold.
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

// GetPad21hold Sets the RTG GPIO 21 to hold.
func (r *RegisterPadholdType) GetPad21hold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadholdFieldPad21holdMask) != 0
}

// SetPad21hold Sets the RTG GPIO 21 to hold.
func (r *RegisterPadholdType) SetPad21hold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadholdFieldPad21holdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadholdFieldPad21holdMask)
	}
}

// RegisterDigpadholdType Configures the hold option for digital GPIOs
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

// GetDigpadhold Set GPIO 21 to GPIO 45 to hold. (See bitmap to locate any GPIO).
func (r *RegisterDigpadholdType) GetDigpadhold() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDigpadholdFieldDigpadholdMask) >> RegisterDigpadholdFieldDigpadholdShift)
}

// SetDigpadhold Set GPIO 21 to GPIO 45 to hold. (See bitmap to locate any GPIO).
func (r *RegisterDigpadholdType) SetDigpadhold(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDigpadholdFieldDigpadholdMask)|(uint32(value)<<RegisterDigpadholdFieldDigpadholdShift))
}

// RegisterExtwakeup1Type EXT1 wakeup configuration register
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
	RegisterExtwakeup1FieldSelShift = 0
	RegisterExtwakeup1FieldSelMask  = 0x3fffff
)

// GetSel Selects a RTC GPIO to be the EXT1 wakeup source.
func (r *RegisterExtwakeup1Type) GetSel() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterExtwakeup1FieldSelMask) >> RegisterExtwakeup1FieldSelShift)
}

// SetSel Selects a RTC GPIO to be the EXT1 wakeup source.
func (r *RegisterExtwakeup1Type) SetSel(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExtwakeup1FieldSelMask)|(uint32(value)<<RegisterExtwakeup1FieldSelShift))
}

const (
	RegisterExtwakeup1FieldStatusclrShift = 22
	RegisterExtwakeup1FieldStatusclrMask  = 0x400000
)

// SetStatusclr Clears the EXT1 wakeup status.
func (r *RegisterExtwakeup1Type) SetStatusclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtwakeup1FieldStatusclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtwakeup1FieldStatusclrMask)
	}
}

// RegisterExtwakeup1statusType EXT1 wakeup source register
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

// GetExtwakeup1status Indicates the EXT1 wakeup status.
func (r *RegisterExtwakeup1statusType) GetExtwakeup1status() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterExtwakeup1statusFieldExtwakeup1statusMask) >> RegisterExtwakeup1statusFieldExtwakeup1statusShift)
}

// RegisterBrownoutType Brownout configuration register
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
	RegisterBrownoutFieldBrownout2enaShift = 0
	RegisterBrownoutFieldBrownout2enaMask  = 0x1
)

// GetBrownout2ena Enables the brown_out2 to initiate a chip reset.
func (r *RegisterBrownoutType) GetBrownout2ena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldBrownout2enaMask) != 0
}

// SetBrownout2ena Enables the brown_out2 to initiate a chip reset.
func (r *RegisterBrownoutType) SetBrownout2ena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBrownoutFieldBrownout2enaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBrownoutFieldBrownout2enaMask)
	}
}

const (
	RegisterBrownoutFieldIntwaitShift = 4
	RegisterBrownoutFieldIntwaitMask  = 0x3ff0
)

// GetIntwait Configures the waiting cycle before sending an interrupt.
func (r *RegisterBrownoutType) GetIntwait() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldIntwaitMask) >> RegisterBrownoutFieldIntwaitShift)
}

// SetIntwait Configures the waiting cycle before sending an interrupt.
func (r *RegisterBrownoutType) SetIntwait(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBrownoutFieldIntwaitMask)|(uint32(value)<<RegisterBrownoutFieldIntwaitShift))
}

const (
	RegisterBrownoutFieldCloseflashenaShift = 14
	RegisterBrownoutFieldCloseflashenaMask  = 0x4000
)

// GetCloseflashena Set this bit to enable PD the flash when a brown-out happens.
func (r *RegisterBrownoutType) GetCloseflashena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldCloseflashenaMask) != 0
}

// SetCloseflashena Set this bit to enable PD the flash when a brown-out happens.
func (r *RegisterBrownoutType) SetCloseflashena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBrownoutFieldCloseflashenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBrownoutFieldCloseflashenaMask)
	}
}

const (
	RegisterBrownoutFieldPdrfenaShift = 15
	RegisterBrownoutFieldPdrfenaMask  = 0x8000
)

// GetPdrfena Set this bit to enable PD the RF circuits when a brown-out happens.
func (r *RegisterBrownoutType) GetPdrfena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldPdrfenaMask) != 0
}

// SetPdrfena Set this bit to enable PD the RF circuits when a brown-out happens.
func (r *RegisterBrownoutType) SetPdrfena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBrownoutFieldPdrfenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBrownoutFieldPdrfenaMask)
	}
}

const (
	RegisterBrownoutFieldRstwaitShift = 16
	RegisterBrownoutFieldRstwaitMask  = 0x3ff0000
)

// GetRstwait Configures the waiting cycle before the reset after a brown-out.
func (r *RegisterBrownoutType) GetRstwait() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldRstwaitMask) >> RegisterBrownoutFieldRstwaitShift)
}

// SetRstwait Configures the waiting cycle before the reset after a brown-out.
func (r *RegisterBrownoutType) SetRstwait(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBrownoutFieldRstwaitMask)|(uint32(value)<<RegisterBrownoutFieldRstwaitShift))
}

const (
	RegisterBrownoutFieldRstenaShift = 26
	RegisterBrownoutFieldRstenaMask  = 0x4000000
)

// GetRstena Enables to reset brown-out.
func (r *RegisterBrownoutType) GetRstena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldRstenaMask) != 0
}

// SetRstena Enables to reset brown-out.
func (r *RegisterBrownoutType) SetRstena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBrownoutFieldRstenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBrownoutFieldRstenaMask)
	}
}

const (
	RegisterBrownoutFieldRstselShift = 27
	RegisterBrownoutFieldRstselMask  = 0x8000000
)

// GetRstsel Selects the reset type when a brown-out happens. 1: chip reset 0: system reset.
func (r *RegisterBrownoutType) GetRstsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldRstselMask) != 0
}

// SetRstsel Selects the reset type when a brown-out happens. 1: chip reset 0: system reset.
func (r *RegisterBrownoutType) SetRstsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBrownoutFieldRstselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBrownoutFieldRstselMask)
	}
}

const (
	RegisterBrownoutFieldCntclrShift = 29
	RegisterBrownoutFieldCntclrMask  = 0x20000000
)

// SetCntclr Clears the brown-out counter.
func (r *RegisterBrownoutType) SetCntclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBrownoutFieldCntclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBrownoutFieldCntclrMask)
	}
}

const (
	RegisterBrownoutFieldEnaShift = 30
	RegisterBrownoutFieldEnaMask  = 0x40000000
)

// GetEna Set this bit to enable brown-out detection.
func (r *RegisterBrownoutType) GetEna() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldEnaMask) != 0
}

// SetEna Set this bit to enable brown-out detection.
func (r *RegisterBrownoutType) SetEna(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBrownoutFieldEnaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBrownoutFieldEnaMask)
	}
}

const (
	RegisterBrownoutFieldDetShift = 31
	RegisterBrownoutFieldDetMask  = 0x80000000
)

// GetDet Indicates the status of the brown-out signal.
func (r *RegisterBrownoutType) GetDet() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldDetMask) != 0
}

// RegisterTimelow1Type Stores the lower 32 bits of RTC timer 1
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

// GetTimervalue1low Stores the lower 32 bits of RTC timer 1.
func (r *RegisterTimelow1Type) GetTimervalue1low() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTimelow1FieldTimervalue1lowMask) >> RegisterTimelow1FieldTimervalue1lowShift)
}

// RegisterTimehigh1Type Stores the higher 16 bits of RTC timer 1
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

// GetTimervalue1high Stores the higher 16 bits of RTC timer.
func (r *RegisterTimehigh1Type) GetTimervalue1high() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimehigh1FieldTimervalue1highMask) >> RegisterTimehigh1FieldTimervalue1highShift)
}

// RegisterXtal32kclkfactorType Configures the divider factor for the backup clock of 32 kHz crystal oscillator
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

// GetXtal32kclkfactor Configures the divider factor for the 32 kHz crystal oscillator.
func (r *RegisterXtal32kclkfactorType) GetXtal32kclkfactor() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kclkfactorFieldXtal32kclkfactorMask) >> RegisterXtal32kclkfactorFieldXtal32kclkfactorShift)
}

// SetXtal32kclkfactor Configures the divider factor for the 32 kHz crystal oscillator.
func (r *RegisterXtal32kclkfactorType) SetXtal32kclkfactor(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kclkfactorFieldXtal32kclkfactorMask)|(uint32(value)<<RegisterXtal32kclkfactorFieldXtal32kclkfactorShift))
}

// RegisterXtal32kconfType 32 kHz crystal oscillator configuration register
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

// GetXtal32kreturnwait Defines the waiting cycles before returning to the normal 32 kHz crystal oscillator.
func (r *RegisterXtal32kconfType) GetXtal32kreturnwait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kconfFieldXtal32kreturnwaitMask) >> RegisterXtal32kconfFieldXtal32kreturnwaitShift)
}

// SetXtal32kreturnwait Defines the waiting cycles before returning to the normal 32 kHz crystal oscillator.
func (r *RegisterXtal32kconfType) SetXtal32kreturnwait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kconfFieldXtal32kreturnwaitMask)|(uint32(value)<<RegisterXtal32kconfFieldXtal32kreturnwaitShift))
}

const (
	RegisterXtal32kconfFieldXtal32krestartwaitShift = 4
	RegisterXtal32kconfFieldXtal32krestartwaitMask  = 0xffff0
)

// GetXtal32krestartwait Defines the maximum waiting cycle before restarting the 32 kHz crystal oscillator.
func (r *RegisterXtal32kconfType) GetXtal32krestartwait() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kconfFieldXtal32krestartwaitMask) >> RegisterXtal32kconfFieldXtal32krestartwaitShift)
}

// SetXtal32krestartwait Defines the maximum waiting cycle before restarting the 32 kHz crystal oscillator.
func (r *RegisterXtal32kconfType) SetXtal32krestartwait(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kconfFieldXtal32krestartwaitMask)|(uint32(value)<<RegisterXtal32kconfFieldXtal32krestartwaitShift))
}

const (
	RegisterXtal32kconfFieldXtal32kwdttimeoutShift = 20
	RegisterXtal32kconfFieldXtal32kwdttimeoutMask  = 0xff00000
)

// GetXtal32kwdttimeout Defines the maximum waiting period for clock detection. If no clock is detected after this period, the 32 kHz crystal oscillator can be regarded as dead.
func (r *RegisterXtal32kconfType) GetXtal32kwdttimeout() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kconfFieldXtal32kwdttimeoutMask) >> RegisterXtal32kconfFieldXtal32kwdttimeoutShift)
}

// SetXtal32kwdttimeout Defines the maximum waiting period for clock detection. If no clock is detected after this period, the 32 kHz crystal oscillator can be regarded as dead.
func (r *RegisterXtal32kconfType) SetXtal32kwdttimeout(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kconfFieldXtal32kwdttimeoutMask)|(uint32(value)<<RegisterXtal32kconfFieldXtal32kwdttimeoutShift))
}

const (
	RegisterXtal32kconfFieldXtal32kstablethresShift = 28
	RegisterXtal32kconfFieldXtal32kstablethresMask  = 0xf0000000
)

// GetXtal32kstablethres Defines the maximum allowed restarting period, within which the 32 kHz crystal oscillator can be regarded as stable.
func (r *RegisterXtal32kconfType) GetXtal32kstablethres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterXtal32kconfFieldXtal32kstablethresMask) >> RegisterXtal32kconfFieldXtal32kstablethresShift)
}

// SetXtal32kstablethres Defines the maximum allowed restarting period, within which the 32 kHz crystal oscillator can be regarded as stable.
func (r *RegisterXtal32kconfType) SetXtal32kstablethres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterXtal32kconfFieldXtal32kstablethresMask)|(uint32(value)<<RegisterXtal32kconfFieldXtal32kstablethresShift))
}

// RegisterUlpcptimerType Configure coprocessor timer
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

// GetUlpcppcinit ULP coprocessor PC initial address
func (r *RegisterUlpcptimerType) GetUlpcppcinit() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterUlpcptimerFieldUlpcppcinitMask) >> RegisterUlpcptimerFieldUlpcppcinitShift)
}

// SetUlpcppcinit ULP coprocessor PC initial address
func (r *RegisterUlpcptimerType) SetUlpcppcinit(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUlpcptimerFieldUlpcppcinitMask)|(uint32(value)<<RegisterUlpcptimerFieldUlpcppcinitShift))
}

const (
	RegisterUlpcptimerFieldUlpcpgpiowakeupenaShift = 29
	RegisterUlpcptimerFieldUlpcpgpiowakeupenaMask  = 0x20000000
)

// GetUlpcpgpiowakeupena Enable the option of ULP coprocessor woken up by RTC GPIO
func (r *RegisterUlpcptimerType) GetUlpcpgpiowakeupena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUlpcptimerFieldUlpcpgpiowakeupenaMask) != 0
}

// SetUlpcpgpiowakeupena Enable the option of ULP coprocessor woken up by RTC GPIO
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

// SetUlpcpgpiowakeupclr Disable the option of ULP coprocessor woken up by RTC GPIO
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

// GetUlpcpslptimeren ULP coprocessor timer enable bit. 0: Disable hardware Timer. 1: Enable hardware timer
func (r *RegisterUlpcptimerType) GetUlpcpslptimeren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUlpcptimerFieldUlpcpslptimerenMask) != 0
}

// SetUlpcpslptimeren ULP coprocessor timer enable bit. 0: Disable hardware Timer. 1: Enable hardware timer
func (r *RegisterUlpcptimerType) SetUlpcpslptimeren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUlpcptimerFieldUlpcpslptimerenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUlpcptimerFieldUlpcpslptimerenMask)
	}
}

// RegisterUlpcpctrlType ULP-FSM configuration register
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

func (r *RegisterUlpcpctrlType) GetUlpcpmemaddrinit() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterUlpcpctrlFieldUlpcpmemaddrinitMask) >> RegisterUlpcpctrlFieldUlpcpmemaddrinitShift)
}

func (r *RegisterUlpcpctrlType) SetUlpcpmemaddrinit(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUlpcpctrlFieldUlpcpmemaddrinitMask)|(uint32(value)<<RegisterUlpcpctrlFieldUlpcpmemaddrinitShift))
}

const (
	RegisterUlpcpctrlFieldUlpcpmemaddrsizeShift = 11
	RegisterUlpcpctrlFieldUlpcpmemaddrsizeMask  = 0x3ff800
)

func (r *RegisterUlpcpctrlType) GetUlpcpmemaddrsize() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterUlpcpctrlFieldUlpcpmemaddrsizeMask) >> RegisterUlpcpctrlFieldUlpcpmemaddrsizeShift)
}

func (r *RegisterUlpcpctrlType) SetUlpcpmemaddrsize(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUlpcpctrlFieldUlpcpmemaddrsizeMask)|(uint32(value)<<RegisterUlpcpctrlFieldUlpcpmemaddrsizeShift))
}

const (
	RegisterUlpcpctrlFieldUlpcpmemoffsetclrShift = 22
	RegisterUlpcpctrlFieldUlpcpmemoffsetclrMask  = 0x400000
)

func (r *RegisterUlpcpctrlType) SetUlpcpmemoffsetclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUlpcpctrlFieldUlpcpmemoffsetclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUlpcpctrlFieldUlpcpmemoffsetclrMask)
	}
}

const (
	RegisterUlpcpctrlFieldUlpcpclkfoShift = 28
	RegisterUlpcpctrlFieldUlpcpclkfoMask  = 0x10000000
)

// GetUlpcpclkfo ULP-FSM clock force on
func (r *RegisterUlpcpctrlType) GetUlpcpclkfo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUlpcpctrlFieldUlpcpclkfoMask) != 0
}

// SetUlpcpclkfo ULP-FSM clock force on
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

// GetUlpcpreset ULP-FSM clock software reset
func (r *RegisterUlpcpctrlType) GetUlpcpreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUlpcpctrlFieldUlpcpresetMask) != 0
}

// SetUlpcpreset ULP-FSM clock software reset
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

// GetUlpcpforcestarttop Write 1 to start ULP-FSM by software
func (r *RegisterUlpcpctrlType) GetUlpcpforcestarttop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUlpcpctrlFieldUlpcpforcestarttopMask) != 0
}

// SetUlpcpforcestarttop Write 1 to start ULP-FSM by software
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

// GetUlpcpstarttop Write 1 to start ULP-FSM
func (r *RegisterUlpcpctrlType) GetUlpcpstarttop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUlpcpctrlFieldUlpcpstarttopMask) != 0
}

// SetUlpcpstarttop Write 1 to start ULP-FSM
func (r *RegisterUlpcpctrlType) SetUlpcpstarttop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUlpcpctrlFieldUlpcpstarttopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUlpcpctrlFieldUlpcpstarttopMask)
	}
}

// RegisterCocpuctrlType ULP-RISCV configuration register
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

// GetCocpuclkfo ULP-RISCV clock force on
func (r *RegisterCocpuctrlType) GetCocpuclkfo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCocpuctrlFieldCocpuclkfoMask) != 0
}

// SetCocpuclkfo ULP-RISCV clock force on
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

// GetCocpustart2resetdis Time from ULP-RISCV startup to pull down reset
func (r *RegisterCocpuctrlType) GetCocpustart2resetdis() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCocpuctrlFieldCocpustart2resetdisMask) >> RegisterCocpuctrlFieldCocpustart2resetdisShift)
}

// SetCocpustart2resetdis Time from ULP-RISCV startup to pull down reset
func (r *RegisterCocpuctrlType) SetCocpustart2resetdis(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCocpuctrlFieldCocpustart2resetdisMask)|(uint32(value)<<RegisterCocpuctrlFieldCocpustart2resetdisShift))
}

const (
	RegisterCocpuctrlFieldCocpustart2intrenShift = 7
	RegisterCocpuctrlFieldCocpustart2intrenMask  = 0x1f80
)

// GetCocpustart2intren Time from ULP-RISCV startup to send out RISCV_START_INT interrupt
func (r *RegisterCocpuctrlType) GetCocpustart2intren() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCocpuctrlFieldCocpustart2intrenMask) >> RegisterCocpuctrlFieldCocpustart2intrenShift)
}

// SetCocpustart2intren Time from ULP-RISCV startup to send out RISCV_START_INT interrupt
func (r *RegisterCocpuctrlType) SetCocpustart2intren(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCocpuctrlFieldCocpustart2intrenMask)|(uint32(value)<<RegisterCocpuctrlFieldCocpustart2intrenShift))
}

const (
	RegisterCocpuctrlFieldCocpushutShift = 13
	RegisterCocpuctrlFieldCocpushutMask  = 0x2000
)

// GetCocpushut Shut down ULP-RISCV
func (r *RegisterCocpuctrlType) GetCocpushut() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCocpuctrlFieldCocpushutMask) != 0
}

// SetCocpushut Shut down ULP-RISCV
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

// GetCocpushut2clkdis Time from shut down ULP-RISCV to disable clock
func (r *RegisterCocpuctrlType) GetCocpushut2clkdis() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCocpuctrlFieldCocpushut2clkdisMask) >> RegisterCocpuctrlFieldCocpushut2clkdisShift)
}

// SetCocpushut2clkdis Time from shut down ULP-RISCV to disable clock
func (r *RegisterCocpuctrlType) SetCocpushut2clkdis(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCocpuctrlFieldCocpushut2clkdisMask)|(uint32(value)<<RegisterCocpuctrlFieldCocpushut2clkdisShift))
}

const (
	RegisterCocpuctrlFieldCocpushutresetenShift = 22
	RegisterCocpuctrlFieldCocpushutresetenMask  = 0x400000
)

// GetCocpushutreseten This bit is used to reset ULP-RISCV
func (r *RegisterCocpuctrlType) GetCocpushutreseten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCocpuctrlFieldCocpushutresetenMask) != 0
}

// SetCocpushutreseten This bit is used to reset ULP-RISCV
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

// GetCocpusel 0: select ULP-RISCV. 1: select ULP-FSM
func (r *RegisterCocpuctrlType) GetCocpusel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCocpuctrlFieldCocpuselMask) != 0
}

// SetCocpusel 0: select ULP-RISCV. 1: select ULP-FSM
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

// GetCocpudoneforce 0: select ULP-FSM DONE signal. 1: select ULP-RISCV DONE signal
func (r *RegisterCocpuctrlType) GetCocpudoneforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCocpuctrlFieldCocpudoneforceMask) != 0
}

// SetCocpudoneforce 0: select ULP-FSM DONE signal. 1: select ULP-RISCV DONE signal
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

// GetCocpudone DONE signal. Write 1 to this bit, ULP-RISCV will go to HALT and the timer starts counting
func (r *RegisterCocpuctrlType) GetCocpudone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCocpuctrlFieldCocpudoneMask) != 0
}

// SetCocpudone DONE signal. Write 1 to this bit, ULP-RISCV will go to HALT and the timer starts counting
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

// SetCocpuswinttrigger Trigger ULP-RISCV register interrupt
func (r *RegisterCocpuctrlType) SetCocpuswinttrigger(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCocpuctrlFieldCocpuswinttriggerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCocpuctrlFieldCocpuswinttriggerMask)
	}
}

// RegisterTouchctrl1Type Touch control register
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

// GetTouchsleepcycles Set sleep cycles for touch timer.
func (r *RegisterTouchctrl1Type) GetTouchsleepcycles() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl1FieldTouchsleepcyclesMask) >> RegisterTouchctrl1FieldTouchsleepcyclesShift)
}

// SetTouchsleepcycles Set sleep cycles for touch timer.
func (r *RegisterTouchctrl1Type) SetTouchsleepcycles(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchctrl1FieldTouchsleepcyclesMask)|(uint32(value)<<RegisterTouchctrl1FieldTouchsleepcyclesShift))
}

const (
	RegisterTouchctrl1FieldTouchmeasnumShift = 16
	RegisterTouchctrl1FieldTouchmeasnumMask  = 0xffff0000
)

// GetTouchmeasnum Configure measurement length (in 8 MHz), i.e., charge/discharge times.
func (r *RegisterTouchctrl1Type) GetTouchmeasnum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl1FieldTouchmeasnumMask) >> RegisterTouchctrl1FieldTouchmeasnumShift)
}

// SetTouchmeasnum Configure measurement length (in 8 MHz), i.e., charge/discharge times.
func (r *RegisterTouchctrl1Type) SetTouchmeasnum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchctrl1FieldTouchmeasnumMask)|(uint32(value)<<RegisterTouchctrl1FieldTouchmeasnumShift))
}

// RegisterTouchctrl2Type Touch control register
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

// GetTouchdrange TOUCH attenuation.
func (r *RegisterTouchctrl2Type) GetTouchdrange() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl2FieldTouchdrangeMask) >> RegisterTouchctrl2FieldTouchdrangeShift)
}

// SetTouchdrange TOUCH attenuation.
func (r *RegisterTouchctrl2Type) SetTouchdrange(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchctrl2FieldTouchdrangeMask)|(uint32(value)<<RegisterTouchctrl2FieldTouchdrangeShift))
}

const (
	RegisterTouchctrl2FieldTouchdreflShift = 4
	RegisterTouchctrl2FieldTouchdreflMask  = 0x30
)

// GetTouchdrefl TOUCH reference voltage low. 0: 0.5 V 1: 0.6 V 2: 0.7 V 3: 0.8 V.
func (r *RegisterTouchctrl2Type) GetTouchdrefl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl2FieldTouchdreflMask) >> RegisterTouchctrl2FieldTouchdreflShift)
}

// SetTouchdrefl TOUCH reference voltage low. 0: 0.5 V 1: 0.6 V 2: 0.7 V 3: 0.8 V.
func (r *RegisterTouchctrl2Type) SetTouchdrefl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchctrl2FieldTouchdreflMask)|(uint32(value)<<RegisterTouchctrl2FieldTouchdreflShift))
}

const (
	RegisterTouchctrl2FieldTouchdrefhShift = 6
	RegisterTouchctrl2FieldTouchdrefhMask  = 0xc0
)

// GetTouchdrefh TOUCH reference voltage high. 0: 2.4 V 1: 2.5 V 2: 2.6 V 3: 2.7 V.
func (r *RegisterTouchctrl2Type) GetTouchdrefh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl2FieldTouchdrefhMask) >> RegisterTouchctrl2FieldTouchdrefhShift)
}

// SetTouchdrefh TOUCH reference voltage high. 0: 2.4 V 1: 2.5 V 2: 2.6 V 3: 2.7 V.
func (r *RegisterTouchctrl2Type) SetTouchdrefh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchctrl2FieldTouchdrefhMask)|(uint32(value)<<RegisterTouchctrl2FieldTouchdrefhShift))
}

const (
	RegisterTouchctrl2FieldTouchxpdbiasShift = 8
	RegisterTouchctrl2FieldTouchxpdbiasMask  = 0x100
)

// GetTouchxpdbias TOUCH BIAS power switch.
func (r *RegisterTouchctrl2Type) GetTouchxpdbias() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl2FieldTouchxpdbiasMask) != 0
}

// SetTouchxpdbias TOUCH BIAS power switch.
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

// GetTouchrefc Touch pad 0 reference capacitance.
func (r *RegisterTouchctrl2Type) GetTouchrefc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl2FieldTouchrefcMask) >> RegisterTouchctrl2FieldTouchrefcShift)
}

// SetTouchrefc Touch pad 0 reference capacitance.
func (r *RegisterTouchctrl2Type) SetTouchrefc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchctrl2FieldTouchrefcMask)|(uint32(value)<<RegisterTouchctrl2FieldTouchrefcShift))
}

const (
	RegisterTouchctrl2FieldTouchdbiasShift = 12
	RegisterTouchctrl2FieldTouchdbiasMask  = 0x1000
)

// GetTouchdbias 0: Use bandgap bias. 1: Use self bias.
func (r *RegisterTouchctrl2Type) GetTouchdbias() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl2FieldTouchdbiasMask) != 0
}

// SetTouchdbias 0: Use bandgap bias. 1: Use self bias.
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

// GetTouchslptimeren Touch timer enable bit.
func (r *RegisterTouchctrl2Type) GetTouchslptimeren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl2FieldTouchslptimerenMask) != 0
}

// SetTouchslptimeren Touch timer enable bit.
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

// GetTouchstartfsmen 0: TOUCH_START and TOUCH_XPD are controlled by soft- ware. 1: TOUCH_START and TOUCH_XPD are controlled by the Touch FSM.
func (r *RegisterTouchctrl2Type) GetTouchstartfsmen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl2FieldTouchstartfsmenMask) != 0
}

// SetTouchstartfsmen 0: TOUCH_START and TOUCH_XPD are controlled by soft- ware. 1: TOUCH_START and TOUCH_XPD are controlled by the Touch FSM.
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

// GetTouchstarten 1: Start the Touch FSM, only valid when RTC_CNTL_TOUCH_START_FORCE = 1.
func (r *RegisterTouchctrl2Type) GetTouchstarten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl2FieldTouchstartenMask) != 0
}

// SetTouchstarten 1: Start the Touch FSM, only valid when RTC_CNTL_TOUCH_START_FORCE = 1.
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

// GetTouchstartforce 0: Start the Touch FSM by timer. 1: Start Touch FSM by software.
func (r *RegisterTouchctrl2Type) GetTouchstartforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl2FieldTouchstartforceMask) != 0
}

// SetTouchstartforce 0: Start the Touch FSM by timer. 1: Start Touch FSM by software.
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

// GetTouchxpdwait The waiting cycles (in 8MHz) between TOUCH_START and TOUCH_XPD.
func (r *RegisterTouchctrl2Type) GetTouchxpdwait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl2FieldTouchxpdwaitMask) >> RegisterTouchctrl2FieldTouchxpdwaitShift)
}

// SetTouchxpdwait The waiting cycles (in 8MHz) between TOUCH_START and TOUCH_XPD.
func (r *RegisterTouchctrl2Type) SetTouchxpdwait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchctrl2FieldTouchxpdwaitMask)|(uint32(value)<<RegisterTouchctrl2FieldTouchxpdwaitShift))
}

const (
	RegisterTouchctrl2FieldTouchslpcycdivShift = 25
	RegisterTouchctrl2FieldTouchslpcycdivMask  = 0x6000000
)

// GetTouchslpcycdiv When a touch pad is active, sleep cycle could be divided by this number.
func (r *RegisterTouchctrl2Type) GetTouchslpcycdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl2FieldTouchslpcycdivMask) >> RegisterTouchctrl2FieldTouchslpcycdivShift)
}

// SetTouchslpcycdiv When a touch pad is active, sleep cycle could be divided by this number.
func (r *RegisterTouchctrl2Type) SetTouchslpcycdiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchctrl2FieldTouchslpcycdivMask)|(uint32(value)<<RegisterTouchctrl2FieldTouchslpcycdivShift))
}

const (
	RegisterTouchctrl2FieldTouchtimerforcedoneShift = 27
	RegisterTouchctrl2FieldTouchtimerforcedoneMask  = 0x18000000
)

// GetTouchtimerforcedone Force touch timer done.
func (r *RegisterTouchctrl2Type) GetTouchtimerforcedone() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl2FieldTouchtimerforcedoneMask) >> RegisterTouchctrl2FieldTouchtimerforcedoneShift)
}

// SetTouchtimerforcedone Force touch timer done.
func (r *RegisterTouchctrl2Type) SetTouchtimerforcedone(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchctrl2FieldTouchtimerforcedoneMask)|(uint32(value)<<RegisterTouchctrl2FieldTouchtimerforcedoneShift))
}

const (
	RegisterTouchctrl2FieldTouchresetShift = 29
	RegisterTouchctrl2FieldTouchresetMask  = 0x20000000
)

// GetTouchreset Reset TOUCH FSM via software.
func (r *RegisterTouchctrl2Type) GetTouchreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl2FieldTouchresetMask) != 0
}

// SetTouchreset Reset TOUCH FSM via software.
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

// GetTouchclkfo Touch clock force on.
func (r *RegisterTouchctrl2Type) GetTouchclkfo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl2FieldTouchclkfoMask) != 0
}

// SetTouchclkfo Touch clock force on.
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

// GetTouchclkgateen Touch clock enable bit.
func (r *RegisterTouchctrl2Type) GetTouchclkgateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchctrl2FieldTouchclkgateenMask) != 0
}

// SetTouchclkgateen Touch clock enable bit.
func (r *RegisterTouchctrl2Type) SetTouchclkgateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchctrl2FieldTouchclkgateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchctrl2FieldTouchclkgateenMask)
	}
}

// RegisterTouchscanctrlType Configure touch scan settings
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

// GetTouchdenoiseres Denoise resolution. 0: 12-bit; 1: 10-bit; 2: 8-bit; 3: 4-bit.
func (r *RegisterTouchscanctrlType) GetTouchdenoiseres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchscanctrlFieldTouchdenoiseresMask) >> RegisterTouchscanctrlFieldTouchdenoiseresShift)
}

// SetTouchdenoiseres Denoise resolution. 0: 12-bit; 1: 10-bit; 2: 8-bit; 3: 4-bit.
func (r *RegisterTouchscanctrlType) SetTouchdenoiseres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchscanctrlFieldTouchdenoiseresMask)|(uint32(value)<<RegisterTouchscanctrlFieldTouchdenoiseresShift))
}

const (
	RegisterTouchscanctrlFieldTouchdenoiseenShift = 2
	RegisterTouchscanctrlFieldTouchdenoiseenMask  = 0x4
)

// GetTouchdenoiseen Touch pad 0 will be used to denoise.
func (r *RegisterTouchscanctrlType) GetTouchdenoiseen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchscanctrlFieldTouchdenoiseenMask) != 0
}

// SetTouchdenoiseen Touch pad 0 will be used to denoise.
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

// GetTouchinactiveconnection Inactive touch pads connect to 0: HighZ, 1: GND.
func (r *RegisterTouchscanctrlType) GetTouchinactiveconnection() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchscanctrlFieldTouchinactiveconnectionMask) != 0
}

// SetTouchinactiveconnection Inactive touch pads connect to 0: HighZ, 1: GND.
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

// GetTouchshieldpaden Touch pad 14 will be used as shield_pad.
func (r *RegisterTouchscanctrlType) GetTouchshieldpaden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchscanctrlFieldTouchshieldpadenMask) != 0
}

// SetTouchshieldpaden Touch pad 14 will be used as shield_pad.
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

// GetTouchscanpadmap Pad enable map for touch scan mode.
func (r *RegisterTouchscanctrlType) GetTouchscanpadmap() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTouchscanctrlFieldTouchscanpadmapMask) >> RegisterTouchscanctrlFieldTouchscanpadmapShift)
}

// SetTouchscanpadmap Pad enable map for touch scan mode.
func (r *RegisterTouchscanctrlType) SetTouchscanpadmap(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchscanctrlFieldTouchscanpadmapMask)|(uint32(value)<<RegisterTouchscanctrlFieldTouchscanpadmapShift))
}

const (
	RegisterTouchscanctrlFieldTouchbufdrvShift = 25
	RegisterTouchscanctrlFieldTouchbufdrvMask  = 0xe000000
)

// GetTouchbufdrv Touch 14 buffer driver strength.
func (r *RegisterTouchscanctrlType) GetTouchbufdrv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchscanctrlFieldTouchbufdrvMask) >> RegisterTouchscanctrlFieldTouchbufdrvShift)
}

// SetTouchbufdrv Touch 14 buffer driver strength.
func (r *RegisterTouchscanctrlType) SetTouchbufdrv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchscanctrlFieldTouchbufdrvMask)|(uint32(value)<<RegisterTouchscanctrlFieldTouchbufdrvShift))
}

const (
	RegisterTouchscanctrlFieldTouchoutringShift = 28
	RegisterTouchscanctrlFieldTouchoutringMask  = 0xf0000000
)

// GetTouchoutring Select out one pad as guard_ring.
func (r *RegisterTouchscanctrlType) GetTouchoutring() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchscanctrlFieldTouchoutringMask) >> RegisterTouchscanctrlFieldTouchoutringShift)
}

// SetTouchoutring Select out one pad as guard_ring.
func (r *RegisterTouchscanctrlType) SetTouchoutring(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchscanctrlFieldTouchoutringMask)|(uint32(value)<<RegisterTouchscanctrlFieldTouchoutringShift))
}

// RegisterTouchslpthresType Configure the settings of touch sleep pad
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

// GetTouchslpth Set the threshold for touch sleep pad.
func (r *RegisterTouchslpthresType) GetTouchslpth() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTouchslpthresFieldTouchslpthMask) >> RegisterTouchslpthresFieldTouchslpthShift)
}

// SetTouchslpth Set the threshold for touch sleep pad.
func (r *RegisterTouchslpthresType) SetTouchslpth(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchslpthresFieldTouchslpthMask)|(uint32(value)<<RegisterTouchslpthresFieldTouchslpthShift))
}

const (
	RegisterTouchslpthresFieldTouchslpapproachenShift = 26
	RegisterTouchslpthresFieldTouchslpapproachenMask  = 0x4000000
)

// GetTouchslpapproachen Enable the proximity mode of touch sleep pad.
func (r *RegisterTouchslpthresType) GetTouchslpapproachen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchslpthresFieldTouchslpapproachenMask) != 0
}

// SetTouchslpapproachen Enable the proximity mode of touch sleep pad.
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

// GetTouchslppad Select sleep pad.
func (r *RegisterTouchslpthresType) GetTouchslppad() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchslpthresFieldTouchslppadMask) >> RegisterTouchslpthresFieldTouchslppadShift)
}

// SetTouchslppad Select sleep pad.
func (r *RegisterTouchslpthresType) SetTouchslppad(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchslpthresFieldTouchslppadMask)|(uint32(value)<<RegisterTouchslpthresFieldTouchslppadShift))
}

// RegisterTouchapproachType Configure touch approach settings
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

// SetTouchslpchannelclr Clear touch sleep channel.
func (r *RegisterTouchapproachType) SetTouchslpchannelclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchapproachFieldTouchslpchannelclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchapproachFieldTouchslpchannelclrMask)
	}
}

const (
	RegisterTouchapproachFieldMeastimeShift = 24
	RegisterTouchapproachFieldMeastimeMask  = 0xff000000
)

// GetMeastime Set the total measurement times for the pads in proximity mode. Range: 0 – 255.
func (r *RegisterTouchapproachType) GetMeastime() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchapproachFieldMeastimeMask) >> RegisterTouchapproachFieldMeastimeShift)
}

// SetMeastime Set the total measurement times for the pads in proximity mode. Range: 0 – 255.
func (r *RegisterTouchapproachType) SetMeastime(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchapproachFieldMeastimeMask)|(uint32(value)<<RegisterTouchapproachFieldMeastimeShift))
}

// RegisterTouchfilterctrlType Configure touch filter settings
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
	RegisterTouchfilterctrlFieldTouchsmoothlvlShift = 9
	RegisterTouchfilterctrlFieldTouchsmoothlvlMask  = 0x600
)

// GetTouchsmoothlvl 0: Raw data. 1: IIR1/2. 2: IIR1/4. 3: IIR1/8.
func (r *RegisterTouchfilterctrlType) GetTouchsmoothlvl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchfilterctrlFieldTouchsmoothlvlMask) >> RegisterTouchfilterctrlFieldTouchsmoothlvlShift)
}

// SetTouchsmoothlvl 0: Raw data. 1: IIR1/2. 2: IIR1/4. 3: IIR1/8.
func (r *RegisterTouchfilterctrlType) SetTouchsmoothlvl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchfilterctrlFieldTouchsmoothlvlMask)|(uint32(value)<<RegisterTouchfilterctrlFieldTouchsmoothlvlShift))
}

const (
	RegisterTouchfilterctrlFieldTouchjitterstepShift = 11
	RegisterTouchfilterctrlFieldTouchjitterstepMask  = 0x7800
)

// GetTouchjitterstep Touch jitter step. Range: 0 – 15.
func (r *RegisterTouchfilterctrlType) GetTouchjitterstep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchfilterctrlFieldTouchjitterstepMask) >> RegisterTouchfilterctrlFieldTouchjitterstepShift)
}

// SetTouchjitterstep Touch jitter step. Range: 0 – 15.
func (r *RegisterTouchfilterctrlType) SetTouchjitterstep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchfilterctrlFieldTouchjitterstepMask)|(uint32(value)<<RegisterTouchfilterctrlFieldTouchjitterstepShift))
}

const (
	RegisterTouchfilterctrlFieldTouchnegnoiselimitShift = 15
	RegisterTouchfilterctrlFieldTouchnegnoiselimitMask  = 0x78000
)

// GetTouchnegnoiselimit Negative threshold counter limit.
func (r *RegisterTouchfilterctrlType) GetTouchnegnoiselimit() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchfilterctrlFieldTouchnegnoiselimitMask) >> RegisterTouchfilterctrlFieldTouchnegnoiselimitShift)
}

// SetTouchnegnoiselimit Negative threshold counter limit.
func (r *RegisterTouchfilterctrlType) SetTouchnegnoiselimit(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchfilterctrlFieldTouchnegnoiselimitMask)|(uint32(value)<<RegisterTouchfilterctrlFieldTouchnegnoiselimitShift))
}

const (
	RegisterTouchfilterctrlFieldTouchnegnoisethresShift = 19
	RegisterTouchfilterctrlFieldTouchnegnoisethresMask  = 0x180000
)

// GetTouchnegnoisethres Negative noise threshold.
func (r *RegisterTouchfilterctrlType) GetTouchnegnoisethres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchfilterctrlFieldTouchnegnoisethresMask) >> RegisterTouchfilterctrlFieldTouchnegnoisethresShift)
}

// SetTouchnegnoisethres Negative noise threshold.
func (r *RegisterTouchfilterctrlType) SetTouchnegnoisethres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchfilterctrlFieldTouchnegnoisethresMask)|(uint32(value)<<RegisterTouchfilterctrlFieldTouchnegnoisethresShift))
}

const (
	RegisterTouchfilterctrlFieldTouchnoisethresShift = 21
	RegisterTouchfilterctrlFieldTouchnoisethresMask  = 0x600000
)

// GetTouchnoisethres Active noise threshold.
func (r *RegisterTouchfilterctrlType) GetTouchnoisethres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchfilterctrlFieldTouchnoisethresMask) >> RegisterTouchfilterctrlFieldTouchnoisethresShift)
}

// SetTouchnoisethres Active noise threshold.
func (r *RegisterTouchfilterctrlType) SetTouchnoisethres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchfilterctrlFieldTouchnoisethresMask)|(uint32(value)<<RegisterTouchfilterctrlFieldTouchnoisethresShift))
}

const (
	RegisterTouchfilterctrlFieldTouchhysteresisShift = 23
	RegisterTouchfilterctrlFieldTouchhysteresisMask  = 0x1800000
)

// GetTouchhysteresis Touch hysteresis.
func (r *RegisterTouchfilterctrlType) GetTouchhysteresis() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchfilterctrlFieldTouchhysteresisMask) >> RegisterTouchfilterctrlFieldTouchhysteresisShift)
}

// SetTouchhysteresis Touch hysteresis.
func (r *RegisterTouchfilterctrlType) SetTouchhysteresis(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchfilterctrlFieldTouchhysteresisMask)|(uint32(value)<<RegisterTouchfilterctrlFieldTouchhysteresisShift))
}

const (
	RegisterTouchfilterctrlFieldTouchdebounceShift = 25
	RegisterTouchfilterctrlFieldTouchdebounceMask  = 0xe000000
)

// GetTouchdebounce Debounce counter.
func (r *RegisterTouchfilterctrlType) GetTouchdebounce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchfilterctrlFieldTouchdebounceMask) >> RegisterTouchfilterctrlFieldTouchdebounceShift)
}

// SetTouchdebounce Debounce counter.
func (r *RegisterTouchfilterctrlType) SetTouchdebounce(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchfilterctrlFieldTouchdebounceMask)|(uint32(value)<<RegisterTouchfilterctrlFieldTouchdebounceShift))
}

const (
	RegisterTouchfilterctrlFieldTouchfiltermodeShift = 28
	RegisterTouchfilterctrlFieldTouchfiltermodeMask  = 0x70000000
)

// GetTouchfiltermode Set filter mode. 0: IIR 1/2; 1: IIR 1/4; 2: IIR 1/8; 3: IIR 1/16; 4: IIR 1/32; 5: IIR 1/64; 6: IIR 1/128; 7: Jitter.
func (r *RegisterTouchfilterctrlType) GetTouchfiltermode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTouchfilterctrlFieldTouchfiltermodeMask) >> RegisterTouchfilterctrlFieldTouchfiltermodeShift)
}

// SetTouchfiltermode Set filter mode. 0: IIR 1/2; 1: IIR 1/4; 2: IIR 1/8; 3: IIR 1/16; 4: IIR 1/32; 5: IIR 1/64; 6: IIR 1/128; 7: Jitter.
func (r *RegisterTouchfilterctrlType) SetTouchfiltermode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchfilterctrlFieldTouchfiltermodeMask)|(uint32(value)<<RegisterTouchfilterctrlFieldTouchfiltermodeShift))
}

const (
	RegisterTouchfilterctrlFieldTouchfilterenShift = 31
	RegisterTouchfilterctrlFieldTouchfilterenMask  = 0x80000000
)

// GetTouchfilteren Enable touch filter.
func (r *RegisterTouchfilterctrlType) GetTouchfilteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchfilterctrlFieldTouchfilterenMask) != 0
}

// SetTouchfilteren Enable touch filter.
func (r *RegisterTouchfilterctrlType) SetTouchfilteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchfilterctrlFieldTouchfilterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchfilterctrlFieldTouchfilterenMask)
	}
}

// RegisterUsbconfType configure usb control register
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

func (r *RegisterUsbconfType) GetUsbvrefh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldUsbvrefhMask) >> RegisterUsbconfFieldUsbvrefhShift)
}

func (r *RegisterUsbconfType) SetUsbvrefh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUsbconfFieldUsbvrefhMask)|(uint32(value)<<RegisterUsbconfFieldUsbvrefhShift))
}

const (
	RegisterUsbconfFieldUsbvreflShift = 2
	RegisterUsbconfFieldUsbvreflMask  = 0xc
)

func (r *RegisterUsbconfType) GetUsbvrefl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldUsbvreflMask) >> RegisterUsbconfFieldUsbvreflShift)
}

func (r *RegisterUsbconfType) SetUsbvrefl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUsbconfFieldUsbvreflMask)|(uint32(value)<<RegisterUsbconfFieldUsbvreflShift))
}

const (
	RegisterUsbconfFieldUsbvrefoverrideShift = 4
	RegisterUsbconfFieldUsbvrefoverrideMask  = 0x10
)

func (r *RegisterUsbconfType) GetUsbvrefoverride() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldUsbvrefoverrideMask) != 0
}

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

func (r *RegisterUsbconfType) GetUsbpadpulloverride() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldUsbpadpulloverrideMask) != 0
}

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

func (r *RegisterUsbconfType) GetUsbdppullup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldUsbdppullupMask) != 0
}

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

func (r *RegisterUsbconfType) GetUsbdppulldown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldUsbdppulldownMask) != 0
}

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

func (r *RegisterUsbconfType) GetUsbdmpullup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldUsbdmpullupMask) != 0
}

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

func (r *RegisterUsbconfType) GetUsbdmpulldown() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldUsbdmpulldownMask) != 0
}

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

func (r *RegisterUsbconfType) GetUsbpullupvalue() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldUsbpullupvalueMask) != 0
}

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

func (r *RegisterUsbconfType) GetUsbpadenableoverride() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldUsbpadenableoverrideMask) != 0
}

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

func (r *RegisterUsbconfType) GetUsbpadenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldUsbpadenableMask) != 0
}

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

func (r *RegisterUsbconfType) GetUsbtxm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldUsbtxmMask) != 0
}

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

func (r *RegisterUsbconfType) GetUsbtxp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldUsbtxpMask) != 0
}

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

func (r *RegisterUsbconfType) GetUsbtxen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldUsbtxenMask) != 0
}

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

func (r *RegisterUsbconfType) GetUsbtxenoverride() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldUsbtxenoverrideMask) != 0
}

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

func (r *RegisterUsbconfType) GetUsbresetdisable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldUsbresetdisableMask) != 0
}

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

func (r *RegisterUsbconfType) GetIomuxresetdisable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbconfFieldIomuxresetdisableMask) != 0
}

func (r *RegisterUsbconfType) SetIomuxresetdisable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbconfFieldIomuxresetdisableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbconfFieldIomuxresetdisableMask)
	}
}

// RegisterTouchtimeoutctrlType Configure touch timeout settings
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

// GetTouchtimeoutnum Set touch timeout threshold.
func (r *RegisterTouchtimeoutctrlType) GetTouchtimeoutnum() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTouchtimeoutctrlFieldTouchtimeoutnumMask) >> RegisterTouchtimeoutctrlFieldTouchtimeoutnumShift)
}

// SetTouchtimeoutnum Set touch timeout threshold.
func (r *RegisterTouchtimeoutctrlType) SetTouchtimeoutnum(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTouchtimeoutctrlFieldTouchtimeoutnumMask)|(uint32(value)<<RegisterTouchtimeoutctrlFieldTouchtimeoutnumShift))
}

const (
	RegisterTouchtimeoutctrlFieldTouchtimeoutenShift = 22
	RegisterTouchtimeoutctrlFieldTouchtimeoutenMask  = 0x400000
)

// GetTouchtimeouten Enable touch timeout.
func (r *RegisterTouchtimeoutctrlType) GetTouchtimeouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTouchtimeoutctrlFieldTouchtimeoutenMask) != 0
}

// SetTouchtimeouten Enable touch timeout.
func (r *RegisterTouchtimeoutctrlType) SetTouchtimeouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTouchtimeoutctrlFieldTouchtimeoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTouchtimeoutctrlFieldTouchtimeoutenMask)
	}
}

// RegisterSlprejectcauseType Stores the reject-to-sleep cause.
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
	RegisterSlprejectcauseFieldRejectcauseMask  = 0x1ffff
)

// GetRejectcause Stores the reject-to-sleep cause.
func (r *RegisterSlprejectcauseType) GetRejectcause() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSlprejectcauseFieldRejectcauseMask) >> RegisterSlprejectcauseFieldRejectcauseShift)
}

// RegisterOptions1Type RTC option register
type RegisterOptions1Type uint32

func (r *RegisterOptions1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOptions1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOptions1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOptions1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOptions1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOptions1FieldForcedownloadbootShift = 0
	RegisterOptions1FieldForcedownloadbootMask  = 0x1
)

// GetForcedownloadboot Set this bit to force the chip to boot from the download mode.
func (r *RegisterOptions1Type) GetForcedownloadboot() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions1FieldForcedownloadbootMask) != 0
}

// SetForcedownloadboot Set this bit to force the chip to boot from the download mode.
func (r *RegisterOptions1Type) SetForcedownloadboot(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOptions1FieldForcedownloadbootMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOptions1FieldForcedownloadbootMask)
	}
}

// RegisterSlpwakeupcauseType Stores the sleep-to-wakeup cause.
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

// GetWakeupcause Stores the wakeup cause.
func (r *RegisterSlpwakeupcauseType) GetWakeupcause() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSlpwakeupcauseFieldWakeupcauseMask) >> RegisterSlpwakeupcauseFieldWakeupcauseShift)
}

// RegisterUlpcptimer1Type Configure sleep cycle of the timer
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

// GetUlpcptimerslpcycle Set sleep cycles for ULP coprocessor timer
func (r *RegisterUlpcptimer1Type) GetUlpcptimerslpcycle() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterUlpcptimer1FieldUlpcptimerslpcycleMask) >> RegisterUlpcptimer1FieldUlpcptimerslpcycleShift)
}

// SetUlpcptimerslpcycle Set sleep cycles for ULP coprocessor timer
func (r *RegisterUlpcptimer1Type) SetUlpcptimerslpcycle(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUlpcptimer1FieldUlpcptimerslpcycleMask)|(uint32(value)<<RegisterUlpcptimer1FieldUlpcptimerslpcycleShift))
}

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
	RegisterDateFieldCntldateShift = 0
	RegisterDateFieldCntldateMask  = 0xfffffff
)

func (r *RegisterDateType) GetCntldate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldCntldateMask) >> RegisterDateFieldCntldateShift)
}

func (r *RegisterDateType) SetCntldate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldCntldateMask)|(uint32(value)<<RegisterDateFieldCntldateShift))
}
