//go:build xtensa && lx6 && atomics && (esp32 || esp32qemu)

package rtc_cntl

import (
	"unsafe"
	"volatile"
)

var (
	RtcCntl = (*_rtcCntl)(unsafe.Pointer(uintptr(0x3ff48000)))
)

type _rtcCntl struct {
	Options0         RegisterOptions0Type
	Slptimer0        RegisterSlptimer0Type
	Slptimer1        RegisterSlptimer1Type
	Timeupdate       RegisterTimeupdateType
	Time0            RegisterTime0Type
	Time1            RegisterTime1Type
	State0           RegisterState0Type
	Timer1           RegisterTimer1Type
	Timer2           RegisterTimer2Type
	Timer3           RegisterTimer3Type
	Timer4           RegisterTimer4Type
	Timer5           RegisterTimer5Type
	Anaconf          RegisterAnaconfType
	Resetstate       RegisterResetstateType
	Wakeupstate      RegisterWakeupstateType
	Intena           RegisterIntenaType
	Intraw           RegisterIntrawType
	Intst            RegisterIntstType
	Intclr           RegisterIntclrType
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
	Testmux          RegisterTestmuxType
	Swcpustall       RegisterSwcpustallType
	Store4           RegisterStore4Type
	Store5           RegisterStore5Type
	Store6           RegisterStore6Type
	Store7           RegisterStore7Type
	Lowpowerst       RegisterLowpowerstType
	Diag1            RegisterDiag1Type
	Holdforce        RegisterHoldforceType
	Extwakeup1       RegisterExtwakeup1Type
	Extwakeup1status RegisterExtwakeup1statusType
	Brownout         RegisterBrownoutType
	_                [100]byte
	Date             RegisterDateType
}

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

// GetSwstallappcpuc0 {reg_sw_stall_appcpu_c1[5:0] reg_sw_stall_appcpu_c0[1:0]} == 0x86 will stall APP CPU
func (r *RegisterOptions0Type) GetSwstallappcpuc0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldSwstallappcpuc0Mask) >> RegisterOptions0FieldSwstallappcpuc0Shift)
}

// SetSwstallappcpuc0 {reg_sw_stall_appcpu_c1[5:0] reg_sw_stall_appcpu_c0[1:0]} == 0x86 will stall APP CPU
func (r *RegisterOptions0Type) SetSwstallappcpuc0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldSwstallappcpuc0Mask)|(uint32(value)<<RegisterOptions0FieldSwstallappcpuc0Shift))
}

const (
	RegisterOptions0FieldSwstallprocpuc0Shift = 2
	RegisterOptions0FieldSwstallprocpuc0Mask  = 0xc
)

// GetSwstallprocpuc0 {reg_sw_stall_procpu_c1[5:0] reg_sw_stall_procpu_c0[1:0]} == 0x86 will stall PRO CPU
func (r *RegisterOptions0Type) GetSwstallprocpuc0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldSwstallprocpuc0Mask) >> RegisterOptions0FieldSwstallprocpuc0Shift)
}

// SetSwstallprocpuc0 {reg_sw_stall_procpu_c1[5:0] reg_sw_stall_procpu_c0[1:0]} == 0x86 will stall PRO CPU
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
	RegisterOptions0FieldBiassleepfolw8mShift = 14
	RegisterOptions0FieldBiassleepfolw8mMask  = 0x4000
)

// GetBiassleepfolw8m BIAS_SLEEP follow CK8M
func (r *RegisterOptions0Type) GetBiassleepfolw8m() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldBiassleepfolw8mMask) != 0
}

// SetBiassleepfolw8m BIAS_SLEEP follow CK8M
func (r *RegisterOptions0Type) SetBiassleepfolw8m(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOptions0FieldBiassleepfolw8mMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldBiassleepfolw8mMask)
	}
}

const (
	RegisterOptions0FieldBiasforcesleepShift = 15
	RegisterOptions0FieldBiasforcesleepMask  = 0x8000
)

// GetBiasforcesleep BIAS_SLEEP force sleep
func (r *RegisterOptions0Type) GetBiasforcesleep() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldBiasforcesleepMask) != 0
}

// SetBiasforcesleep BIAS_SLEEP force sleep
func (r *RegisterOptions0Type) SetBiasforcesleep(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOptions0FieldBiasforcesleepMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldBiasforcesleepMask)
	}
}

const (
	RegisterOptions0FieldBiasforcenosleepShift = 16
	RegisterOptions0FieldBiasforcenosleepMask  = 0x10000
)

// GetBiasforcenosleep BIAS_SLEEP force no sleep
func (r *RegisterOptions0Type) GetBiasforcenosleep() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldBiasforcenosleepMask) != 0
}

// SetBiasforcenosleep BIAS_SLEEP force no sleep
func (r *RegisterOptions0Type) SetBiasforcenosleep(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOptions0FieldBiasforcenosleepMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldBiasforcenosleepMask)
	}
}

const (
	RegisterOptions0FieldBiasi2cfolw8mShift = 17
	RegisterOptions0FieldBiasi2cfolw8mMask  = 0x20000
)

// GetBiasi2cfolw8m BIAS_I2C follow CK8M
func (r *RegisterOptions0Type) GetBiasi2cfolw8m() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldBiasi2cfolw8mMask) != 0
}

// SetBiasi2cfolw8m BIAS_I2C follow CK8M
func (r *RegisterOptions0Type) SetBiasi2cfolw8m(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOptions0FieldBiasi2cfolw8mMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldBiasi2cfolw8mMask)
	}
}

const (
	RegisterOptions0FieldBiasi2cforcepdShift = 18
	RegisterOptions0FieldBiasi2cforcepdMask  = 0x40000
)

// GetBiasi2cforcepd BIAS_I2C force power down
func (r *RegisterOptions0Type) GetBiasi2cforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldBiasi2cforcepdMask) != 0
}

// SetBiasi2cforcepd BIAS_I2C force power down
func (r *RegisterOptions0Type) SetBiasi2cforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOptions0FieldBiasi2cforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldBiasi2cforcepdMask)
	}
}

const (
	RegisterOptions0FieldBiasi2cforcepuShift = 19
	RegisterOptions0FieldBiasi2cforcepuMask  = 0x80000
)

// GetBiasi2cforcepu BIAS_I2C force power up
func (r *RegisterOptions0Type) GetBiasi2cforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldBiasi2cforcepuMask) != 0
}

// SetBiasi2cforcepu BIAS_I2C force power up
func (r *RegisterOptions0Type) SetBiasi2cforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOptions0FieldBiasi2cforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldBiasi2cforcepuMask)
	}
}

const (
	RegisterOptions0FieldBiascorefolw8mShift = 20
	RegisterOptions0FieldBiascorefolw8mMask  = 0x100000
)

// GetBiascorefolw8m BIAS_CORE follow CK8M
func (r *RegisterOptions0Type) GetBiascorefolw8m() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldBiascorefolw8mMask) != 0
}

// SetBiascorefolw8m BIAS_CORE follow CK8M
func (r *RegisterOptions0Type) SetBiascorefolw8m(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOptions0FieldBiascorefolw8mMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldBiascorefolw8mMask)
	}
}

const (
	RegisterOptions0FieldBiascoreforcepdShift = 21
	RegisterOptions0FieldBiascoreforcepdMask  = 0x200000
)

// GetBiascoreforcepd BIAS_CORE force power down
func (r *RegisterOptions0Type) GetBiascoreforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldBiascoreforcepdMask) != 0
}

// SetBiascoreforcepd BIAS_CORE force power down
func (r *RegisterOptions0Type) SetBiascoreforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOptions0FieldBiascoreforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldBiascoreforcepdMask)
	}
}

const (
	RegisterOptions0FieldBiascoreforcepuShift = 22
	RegisterOptions0FieldBiascoreforcepuMask  = 0x400000
)

// GetBiascoreforcepu BIAS_CORE force power up
func (r *RegisterOptions0Type) GetBiascoreforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOptions0FieldBiascoreforcepuMask) != 0
}

// SetBiascoreforcepu BIAS_CORE force power up
func (r *RegisterOptions0Type) SetBiascoreforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOptions0FieldBiascoreforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOptions0FieldBiascoreforcepuMask)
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

// GetMaintimeralarmen timer alarm enable bit
func (r *RegisterSlptimer1Type) GetMaintimeralarmen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlptimer1FieldMaintimeralarmenMask) != 0
}

// SetMaintimeralarmen timer alarm enable bit
func (r *RegisterSlptimer1Type) SetMaintimeralarmen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlptimer1FieldMaintimeralarmenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlptimer1FieldMaintimeralarmenMask)
	}
}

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
	RegisterTimeupdateFieldTimevalidShift = 30
	RegisterTimeupdateFieldTimevalidMask  = 0x40000000
)

// GetTimevalid To indicate the register is updated
func (r *RegisterTimeupdateType) GetTimevalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimeupdateFieldTimevalidMask) != 0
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

type RegisterTime0Type uint32

func (r *RegisterTime0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTime0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTime0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTime0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTime0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTime0FieldTimeloShift = 0
	RegisterTime0FieldTimeloMask  = 0xffffffff
)

// GetTimelo RTC timer low 32 bits
func (r *RegisterTime0Type) GetTimelo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTime0FieldTimeloMask) >> RegisterTime0FieldTimeloShift)
}

type RegisterTime1Type uint32

func (r *RegisterTime1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTime1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTime1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTime1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTime1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTime1FieldTimehiShift = 0
	RegisterTime1FieldTimehiMask  = 0xffff
)

// GetTimehi RTC timer high 16 bits
func (r *RegisterTime1Type) GetTimehi() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTime1FieldTimehiMask) >> RegisterTime1FieldTimehiShift)
}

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
	RegisterState0FieldTouchwakeupforceenShift = 20
	RegisterState0FieldTouchwakeupforceenMask  = 0x100000
)

// GetTouchwakeupforceen touch controller force wake up
func (r *RegisterState0Type) GetTouchwakeupforceen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterState0FieldTouchwakeupforceenMask) != 0
}

// SetTouchwakeupforceen touch controller force wake up
func (r *RegisterState0Type) SetTouchwakeupforceen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterState0FieldTouchwakeupforceenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterState0FieldTouchwakeupforceenMask)
	}
}

const (
	RegisterState0FieldUlpcpwakeupforceenShift = 21
	RegisterState0FieldUlpcpwakeupforceenMask  = 0x200000
)

// GetUlpcpwakeupforceen ULP-coprocessor force wake up
func (r *RegisterState0Type) GetUlpcpwakeupforceen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterState0FieldUlpcpwakeupforceenMask) != 0
}

// SetUlpcpwakeupforceen ULP-coprocessor force wake up
func (r *RegisterState0Type) SetUlpcpwakeupforceen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterState0FieldUlpcpwakeupforceenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterState0FieldUlpcpwakeupforceenMask)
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
	RegisterState0FieldTouchslptimerenShift = 23
	RegisterState0FieldTouchslptimerenMask  = 0x800000
)

// GetTouchslptimeren touch timer enable bit
func (r *RegisterState0Type) GetTouchslptimeren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterState0FieldTouchslptimerenMask) != 0
}

// SetTouchslptimeren touch timer enable bit
func (r *RegisterState0Type) SetTouchslptimeren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterState0FieldTouchslptimerenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterState0FieldTouchslptimerenMask)
	}
}

const (
	RegisterState0FieldUlpcpslptimerenShift = 24
	RegisterState0FieldUlpcpslptimerenMask  = 0x1000000
)

// GetUlpcpslptimeren ULP-coprocessor timer enable bit
func (r *RegisterState0Type) GetUlpcpslptimeren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterState0FieldUlpcpslptimerenMask) != 0
}

// SetUlpcpslptimeren ULP-coprocessor timer enable bit
func (r *RegisterState0Type) SetUlpcpslptimeren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterState0FieldUlpcpslptimerenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterState0FieldUlpcpslptimerenMask)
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

// GetSlpwakeup sleep wakeup bit
func (r *RegisterState0Type) GetSlpwakeup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterState0FieldSlpwakeupMask) != 0
}

// SetSlpwakeup sleep wakeup bit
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

// GetSlpreject sleep reject bit
func (r *RegisterState0Type) GetSlpreject() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterState0FieldSlprejectMask) != 0
}

// SetSlpreject sleep reject bit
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
	RegisterTimer5FieldUlpcpsubtimerpredivShift = 0
	RegisterTimer5FieldUlpcpsubtimerpredivMask  = 0xff
)

func (r *RegisterTimer5Type) GetUlpcpsubtimerprediv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimer5FieldUlpcpsubtimerpredivMask) >> RegisterTimer5FieldUlpcpsubtimerpredivShift)
}

func (r *RegisterTimer5Type) SetUlpcpsubtimerprediv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimer5FieldUlpcpsubtimerpredivMask)|(uint32(value)<<RegisterTimer5FieldUlpcpsubtimerpredivShift))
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

// GetPvtmonpu 1: PVTMON power up otherwise power down
func (r *RegisterAnaconfType) GetPvtmonpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldPvtmonpuMask) != 0
}

// SetPvtmonpu 1: PVTMON power up otherwise power down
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

// GetTxrfi2cpu 1: TXRF_I2C power up otherwise power down
func (r *RegisterAnaconfType) GetTxrfi2cpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldTxrfi2cpuMask) != 0
}

// SetTxrfi2cpu 1: TXRF_I2C power up otherwise power down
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

// GetRfrxpbuspu 1: RFRX_PBUS power up otherwise power down
func (r *RegisterAnaconfType) GetRfrxpbuspu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldRfrxpbuspuMask) != 0
}

// SetRfrxpbuspu 1: RFRX_PBUS power up otherwise power down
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

// GetCkgeni2cpu 1: CKGEN_I2C power up otherwise power down
func (r *RegisterAnaconfType) GetCkgeni2cpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldCkgeni2cpuMask) != 0
}

// SetCkgeni2cpu 1: CKGEN_I2C power up otherwise power down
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

// GetPlli2cpu 1: PLL_I2C power up otherwise power down
func (r *RegisterAnaconfType) GetPlli2cpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAnaconfFieldPlli2cpuMask) != 0
}

// SetPlli2cpu 1: PLL_I2C power up otherwise power down
func (r *RegisterAnaconfType) SetPlli2cpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAnaconfFieldPlli2cpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAnaconfFieldPlli2cpuMask)
	}
}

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
	RegisterWakeupstateFieldWakeupcauseShift = 0
	RegisterWakeupstateFieldWakeupcauseMask  = 0x7ff
)

// GetWakeupcause wakeup cause
func (r *RegisterWakeupstateType) GetWakeupcause() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterWakeupstateFieldWakeupcauseMask) >> RegisterWakeupstateFieldWakeupcauseShift)
}

const (
	RegisterWakeupstateFieldWakeupenaShift = 11
	RegisterWakeupstateFieldWakeupenaMask  = 0x3ff800
)

// GetWakeupena wakeup enable bitmap
func (r *RegisterWakeupstateType) GetWakeupena() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterWakeupstateFieldWakeupenaMask) >> RegisterWakeupstateFieldWakeupenaShift)
}

// SetWakeupena wakeup enable bitmap
func (r *RegisterWakeupstateType) SetWakeupena(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWakeupstateFieldWakeupenaMask)|(uint32(value)<<RegisterWakeupstateFieldWakeupenaShift))
}

const (
	RegisterWakeupstateFieldGpiowakeupfilterShift = 22
	RegisterWakeupstateFieldGpiowakeupfilterMask  = 0x400000
)

// GetGpiowakeupfilter enable filter for gpio wakeup event
func (r *RegisterWakeupstateType) GetGpiowakeupfilter() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeupstateFieldGpiowakeupfilterMask) != 0
}

// SetGpiowakeupfilter enable filter for gpio wakeup event
func (r *RegisterWakeupstateType) SetGpiowakeupfilter(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeupstateFieldGpiowakeupfilterMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeupstateFieldGpiowakeupfilterMask)
	}
}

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
	RegisterIntenaFieldSlpwakeupintenaShift = 0
	RegisterIntenaFieldSlpwakeupintenaMask  = 0x1
)

// GetSlpwakeupintena enable sleep wakeup interrupt
func (r *RegisterIntenaType) GetSlpwakeupintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldSlpwakeupintenaMask) != 0
}

// SetSlpwakeupintena enable sleep wakeup interrupt
func (r *RegisterIntenaType) SetSlpwakeupintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldSlpwakeupintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldSlpwakeupintenaMask)
	}
}

const (
	RegisterIntenaFieldSlprejectintenaShift = 1
	RegisterIntenaFieldSlprejectintenaMask  = 0x2
)

// GetSlprejectintena enable sleep reject interrupt
func (r *RegisterIntenaType) GetSlprejectintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldSlprejectintenaMask) != 0
}

// SetSlprejectintena enable sleep reject interrupt
func (r *RegisterIntenaType) SetSlprejectintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldSlprejectintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldSlprejectintenaMask)
	}
}

const (
	RegisterIntenaFieldSdioidleintenaShift = 2
	RegisterIntenaFieldSdioidleintenaMask  = 0x4
)

// GetSdioidleintena enable SDIO idle interrupt
func (r *RegisterIntenaType) GetSdioidleintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldSdioidleintenaMask) != 0
}

// SetSdioidleintena enable SDIO idle interrupt
func (r *RegisterIntenaType) SetSdioidleintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldSdioidleintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldSdioidleintenaMask)
	}
}

const (
	RegisterIntenaFieldWdtintenaShift = 3
	RegisterIntenaFieldWdtintenaMask  = 0x8
)

// GetWdtintena enable RTC WDT interrupt
func (r *RegisterIntenaType) GetWdtintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldWdtintenaMask) != 0
}

// SetWdtintena enable RTC WDT interrupt
func (r *RegisterIntenaType) SetWdtintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldWdtintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldWdtintenaMask)
	}
}

const (
	RegisterIntenaFieldTimevalidintenaShift = 4
	RegisterIntenaFieldTimevalidintenaMask  = 0x10
)

// GetTimevalidintena enable RTC time valid interrupt
func (r *RegisterIntenaType) GetTimevalidintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTimevalidintenaMask) != 0
}

// SetTimevalidintena enable RTC time valid interrupt
func (r *RegisterIntenaType) SetTimevalidintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTimevalidintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTimevalidintenaMask)
	}
}

const (
	RegisterIntenaFieldUlpcpintenaShift = 5
	RegisterIntenaFieldUlpcpintenaMask  = 0x20
)

// GetUlpcpintena enable ULP-coprocessor interrupt
func (r *RegisterIntenaType) GetUlpcpintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldUlpcpintenaMask) != 0
}

// SetUlpcpintena enable ULP-coprocessor interrupt
func (r *RegisterIntenaType) SetUlpcpintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldUlpcpintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldUlpcpintenaMask)
	}
}

const (
	RegisterIntenaFieldTouchintenaShift = 6
	RegisterIntenaFieldTouchintenaMask  = 0x40
)

// GetTouchintena enable touch interrupt
func (r *RegisterIntenaType) GetTouchintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTouchintenaMask) != 0
}

// SetTouchintena enable touch interrupt
func (r *RegisterIntenaType) SetTouchintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTouchintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTouchintenaMask)
	}
}

const (
	RegisterIntenaFieldBrownoutintenaShift = 7
	RegisterIntenaFieldBrownoutintenaMask  = 0x80
)

// GetBrownoutintena enable brown out interrupt
func (r *RegisterIntenaType) GetBrownoutintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldBrownoutintenaMask) != 0
}

// SetBrownoutintena enable brown out interrupt
func (r *RegisterIntenaType) SetBrownoutintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldBrownoutintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldBrownoutintenaMask)
	}
}

const (
	RegisterIntenaFieldMaintimerintenaShift = 8
	RegisterIntenaFieldMaintimerintenaMask  = 0x100
)

// GetMaintimerintena enable RTC main timer interrupt
func (r *RegisterIntenaType) GetMaintimerintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldMaintimerintenaMask) != 0
}

// SetMaintimerintena enable RTC main timer interrupt
func (r *RegisterIntenaType) SetMaintimerintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldMaintimerintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldMaintimerintenaMask)
	}
}

type RegisterIntrawType uint32

func (r *RegisterIntrawType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrawType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntrawType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntrawType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntrawType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrawFieldSlpwakeupintrawShift = 0
	RegisterIntrawFieldSlpwakeupintrawMask  = 0x1
)

// GetSlpwakeupintraw sleep wakeup interrupt raw
func (r *RegisterIntrawType) GetSlpwakeupintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldSlpwakeupintrawMask) != 0
}

const (
	RegisterIntrawFieldSlprejectintrawShift = 1
	RegisterIntrawFieldSlprejectintrawMask  = 0x2
)

// GetSlprejectintraw sleep reject interrupt raw
func (r *RegisterIntrawType) GetSlprejectintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldSlprejectintrawMask) != 0
}

const (
	RegisterIntrawFieldSdioidleintrawShift = 2
	RegisterIntrawFieldSdioidleintrawMask  = 0x4
)

// GetSdioidleintraw SDIO idle interrupt raw
func (r *RegisterIntrawType) GetSdioidleintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldSdioidleintrawMask) != 0
}

const (
	RegisterIntrawFieldWdtintrawShift = 3
	RegisterIntrawFieldWdtintrawMask  = 0x8
)

// GetWdtintraw RTC WDT interrupt raw
func (r *RegisterIntrawType) GetWdtintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldWdtintrawMask) != 0
}

const (
	RegisterIntrawFieldTimevalidintrawShift = 4
	RegisterIntrawFieldTimevalidintrawMask  = 0x10
)

// GetTimevalidintraw RTC time valid interrupt raw
func (r *RegisterIntrawType) GetTimevalidintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTimevalidintrawMask) != 0
}

const (
	RegisterIntrawFieldUlpcpintrawShift = 5
	RegisterIntrawFieldUlpcpintrawMask  = 0x20
)

// GetUlpcpintraw ULP-coprocessor interrupt raw
func (r *RegisterIntrawType) GetUlpcpintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldUlpcpintrawMask) != 0
}

const (
	RegisterIntrawFieldTouchintrawShift = 6
	RegisterIntrawFieldTouchintrawMask  = 0x40
)

// GetTouchintraw touch interrupt raw
func (r *RegisterIntrawType) GetTouchintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTouchintrawMask) != 0
}

const (
	RegisterIntrawFieldBrownoutintrawShift = 7
	RegisterIntrawFieldBrownoutintrawMask  = 0x80
)

// GetBrownoutintraw brown out interrupt raw
func (r *RegisterIntrawType) GetBrownoutintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldBrownoutintrawMask) != 0
}

const (
	RegisterIntrawFieldMaintimerintrawShift = 8
	RegisterIntrawFieldMaintimerintrawMask  = 0x100
)

// GetMaintimerintraw RTC main timer interrupt raw
func (r *RegisterIntrawType) GetMaintimerintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldMaintimerintrawMask) != 0
}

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
	RegisterIntstFieldSlpwakeupintstShift = 0
	RegisterIntstFieldSlpwakeupintstMask  = 0x1
)

// GetSlpwakeupintst sleep wakeup interrupt state
func (r *RegisterIntstType) GetSlpwakeupintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldSlpwakeupintstMask) != 0
}

const (
	RegisterIntstFieldSlprejectintstShift = 1
	RegisterIntstFieldSlprejectintstMask  = 0x2
)

// GetSlprejectintst sleep reject interrupt state
func (r *RegisterIntstType) GetSlprejectintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldSlprejectintstMask) != 0
}

const (
	RegisterIntstFieldSdioidleintstShift = 2
	RegisterIntstFieldSdioidleintstMask  = 0x4
)

// GetSdioidleintst SDIO idle interrupt state
func (r *RegisterIntstType) GetSdioidleintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldSdioidleintstMask) != 0
}

const (
	RegisterIntstFieldWdtintstShift = 3
	RegisterIntstFieldWdtintstMask  = 0x8
)

// GetWdtintst RTC WDT interrupt state
func (r *RegisterIntstType) GetWdtintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldWdtintstMask) != 0
}

const (
	RegisterIntstFieldTimevalidintstShift = 4
	RegisterIntstFieldTimevalidintstMask  = 0x10
)

// GetTimevalidintst RTC time valid interrupt state
func (r *RegisterIntstType) GetTimevalidintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTimevalidintstMask) != 0
}

const (
	RegisterIntstFieldSarintstShift = 5
	RegisterIntstFieldSarintstMask  = 0x20
)

// GetSarintst ULP-coprocessor interrupt state
func (r *RegisterIntstType) GetSarintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldSarintstMask) != 0
}

const (
	RegisterIntstFieldTouchintstShift = 6
	RegisterIntstFieldTouchintstMask  = 0x40
)

// GetTouchintst touch interrupt state
func (r *RegisterIntstType) GetTouchintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTouchintstMask) != 0
}

const (
	RegisterIntstFieldBrownoutintstShift = 7
	RegisterIntstFieldBrownoutintstMask  = 0x80
)

// GetBrownoutintst brown out interrupt state
func (r *RegisterIntstType) GetBrownoutintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldBrownoutintstMask) != 0
}

const (
	RegisterIntstFieldMaintimerintstShift = 8
	RegisterIntstFieldMaintimerintstMask  = 0x100
)

// GetMaintimerintst RTC main timer interrupt state
func (r *RegisterIntstType) GetMaintimerintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldMaintimerintstMask) != 0
}

type RegisterIntclrType uint32

func (r *RegisterIntclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntclrFieldSlpwakeupintclrShift = 0
	RegisterIntclrFieldSlpwakeupintclrMask  = 0x1
)

// SetSlpwakeupintclr Clear sleep wakeup interrupt state
func (r *RegisterIntclrType) SetSlpwakeupintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldSlpwakeupintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldSlpwakeupintclrMask)
	}
}

const (
	RegisterIntclrFieldSlprejectintclrShift = 1
	RegisterIntclrFieldSlprejectintclrMask  = 0x2
)

// SetSlprejectintclr Clear sleep reject interrupt state
func (r *RegisterIntclrType) SetSlprejectintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldSlprejectintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldSlprejectintclrMask)
	}
}

const (
	RegisterIntclrFieldSdioidleintclrShift = 2
	RegisterIntclrFieldSdioidleintclrMask  = 0x4
)

// SetSdioidleintclr Clear SDIO idle interrupt state
func (r *RegisterIntclrType) SetSdioidleintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldSdioidleintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldSdioidleintclrMask)
	}
}

const (
	RegisterIntclrFieldWdtintclrShift = 3
	RegisterIntclrFieldWdtintclrMask  = 0x8
)

// SetWdtintclr Clear RTC WDT interrupt state
func (r *RegisterIntclrType) SetWdtintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldWdtintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldWdtintclrMask)
	}
}

const (
	RegisterIntclrFieldTimevalidintclrShift = 4
	RegisterIntclrFieldTimevalidintclrMask  = 0x10
)

// SetTimevalidintclr Clear RTC time valid interrupt state
func (r *RegisterIntclrType) SetTimevalidintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTimevalidintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTimevalidintclrMask)
	}
}

const (
	RegisterIntclrFieldSarintclrShift = 5
	RegisterIntclrFieldSarintclrMask  = 0x20
)

// SetSarintclr Clear ULP-coprocessor interrupt state
func (r *RegisterIntclrType) SetSarintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldSarintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldSarintclrMask)
	}
}

const (
	RegisterIntclrFieldTouchintclrShift = 6
	RegisterIntclrFieldTouchintclrMask  = 0x40
)

// SetTouchintclr Clear touch interrupt state
func (r *RegisterIntclrType) SetTouchintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTouchintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTouchintclrMask)
	}
}

const (
	RegisterIntclrFieldBrownoutintclrShift = 7
	RegisterIntclrFieldBrownoutintclrMask  = 0x80
)

// SetBrownoutintclr Clear brown out interrupt state
func (r *RegisterIntclrType) SetBrownoutintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldBrownoutintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldBrownoutintclrMask)
	}
}

const (
	RegisterIntclrFieldMaintimerintclrShift = 8
	RegisterIntclrFieldMaintimerintclrMask  = 0x100
)

// SetMaintimerintclr Clear RTC main timer interrupt state
func (r *RegisterIntclrType) SetMaintimerintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldMaintimerintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldMaintimerintclrMask)
	}
}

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

// GetScratch0 32-bit general purpose retention register
func (r *RegisterStore0Type) GetScratch0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStore0FieldScratch0Mask) >> RegisterStore0FieldScratch0Shift)
}

// SetScratch0 32-bit general purpose retention register
func (r *RegisterStore0Type) SetScratch0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStore0FieldScratch0Mask)|(uint32(value)<<RegisterStore0FieldScratch0Shift))
}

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

// GetScratch1 32-bit general purpose retention register
func (r *RegisterStore1Type) GetScratch1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStore1FieldScratch1Mask) >> RegisterStore1FieldScratch1Shift)
}

// SetScratch1 32-bit general purpose retention register
func (r *RegisterStore1Type) SetScratch1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStore1FieldScratch1Mask)|(uint32(value)<<RegisterStore1FieldScratch1Shift))
}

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

// GetScratch2 32-bit general purpose retention register
func (r *RegisterStore2Type) GetScratch2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStore2FieldScratch2Mask) >> RegisterStore2FieldScratch2Shift)
}

// SetScratch2 32-bit general purpose retention register
func (r *RegisterStore2Type) SetScratch2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStore2FieldScratch2Mask)|(uint32(value)<<RegisterStore2FieldScratch2Shift))
}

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

// GetScratch3 32-bit general purpose retention register
func (r *RegisterStore3Type) GetScratch3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStore3FieldScratch3Mask) >> RegisterStore3FieldScratch3Shift)
}

// SetScratch3 32-bit general purpose retention register
func (r *RegisterStore3Type) SetScratch3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStore3FieldScratch3Mask)|(uint32(value)<<RegisterStore3FieldScratch3Shift))
}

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
	RegisterExtxtlconfFieldXtlextctrlvShift = 30
	RegisterExtxtlconfFieldXtlextctrlvMask  = 0x40000000
)

// GetXtlextctrlv 0: power down XTAL at high level 1: power down XTAL at low level
func (r *RegisterExtxtlconfType) GetXtlextctrlv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldXtlextctrlvMask) != 0
}

// SetXtlextctrlv 0: power down XTAL at high level 1: power down XTAL at low level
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

// GetXtlextctren enable control XTAL by external pads
func (r *RegisterExtxtlconfType) GetXtlextctren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtxtlconfFieldXtlextctrenMask) != 0
}

// SetXtlextctren enable control XTAL by external pads
func (r *RegisterExtxtlconfType) SetXtlextctren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtxtlconfFieldXtlextctrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtxtlconfFieldXtlextctrenMask)
	}
}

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
	RegisterExtwakeupconfFieldExtwakeup0lvShift = 30
	RegisterExtwakeupconfFieldExtwakeup0lvMask  = 0x40000000
)

// GetExtwakeup0lv 0: external wakeup at low level 1: external wakeup at high level
func (r *RegisterExtwakeupconfType) GetExtwakeup0lv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtwakeupconfFieldExtwakeup0lvMask) != 0
}

// SetExtwakeup0lv 0: external wakeup at low level 1: external wakeup at high level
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

// GetExtwakeup1lv 0: external wakeup at low level 1: external wakeup at high level
func (r *RegisterExtwakeupconfType) GetExtwakeup1lv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtwakeupconfFieldExtwakeup1lvMask) != 0
}

// SetExtwakeup1lv 0: external wakeup at low level 1: external wakeup at high level
func (r *RegisterExtwakeupconfType) SetExtwakeup1lv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtwakeupconfFieldExtwakeup1lvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtwakeupconfFieldExtwakeup1lvMask)
	}
}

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
	RegisterSlprejectconfFieldGpiorejectenShift = 24
	RegisterSlprejectconfFieldGpiorejectenMask  = 0x1000000
)

// GetGpiorejecten enable GPIO reject
func (r *RegisterSlprejectconfType) GetGpiorejecten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlprejectconfFieldGpiorejectenMask) != 0
}

// SetGpiorejecten enable GPIO reject
func (r *RegisterSlprejectconfType) SetGpiorejecten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlprejectconfFieldGpiorejectenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlprejectconfFieldGpiorejectenMask)
	}
}

const (
	RegisterSlprejectconfFieldSdiorejectenShift = 25
	RegisterSlprejectconfFieldSdiorejectenMask  = 0x2000000
)

// GetSdiorejecten enable SDIO reject
func (r *RegisterSlprejectconfType) GetSdiorejecten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlprejectconfFieldSdiorejectenMask) != 0
}

// SetSdiorejecten enable SDIO reject
func (r *RegisterSlprejectconfType) SetSdiorejecten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlprejectconfFieldSdiorejectenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlprejectconfFieldSdiorejectenMask)
	}
}

const (
	RegisterSlprejectconfFieldLightslprejectenShift = 26
	RegisterSlprejectconfFieldLightslprejectenMask  = 0x4000000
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
	RegisterSlprejectconfFieldDeepslprejectenShift = 27
	RegisterSlprejectconfFieldDeepslprejectenMask  = 0x8000000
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

const (
	RegisterSlprejectconfFieldRejectcauseShift = 28
	RegisterSlprejectconfFieldRejectcauseMask  = 0xf0000000
)

// GetRejectcause sleep reject cause
func (r *RegisterSlprejectconfType) GetRejectcause() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSlprejectconfFieldRejectcauseMask) >> RegisterSlprejectconfFieldRejectcauseShift)
}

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

// GetCpuperiodsel CPU period sel
func (r *RegisterCpuperiodconfType) GetCpuperiodsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuperiodconfFieldCpuperiodselMask) >> RegisterCpuperiodconfFieldCpuperiodselShift)
}

// SetCpuperiodsel CPU period sel
func (r *RegisterCpuperiodconfType) SetCpuperiodsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuperiodconfFieldCpuperiodselMask)|(uint32(value)<<RegisterCpuperiodconfFieldCpuperiodselShift))
}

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

func (r *RegisterSdioactconfType) GetSdioactdnum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSdioactconfFieldSdioactdnumMask) >> RegisterSdioactconfFieldSdioactdnumShift)
}

func (r *RegisterSdioactconfType) SetSdioactdnum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdioactconfFieldSdioactdnumMask)|(uint32(value)<<RegisterSdioactconfFieldSdioactdnumShift))
}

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

type RegisterClkconfFieldCk8m_divEnumType uint8

const (
	// RegisterClkconfFieldCk8mdivEnumDiv128 DIV128
	RegisterClkconfFieldCk8mdivEnumDiv128 RegisterClkconfFieldCk8m_divEnumType = 0x0

	// RegisterClkconfFieldCk8mdivEnumDiv256 DIV256
	RegisterClkconfFieldCk8mdivEnumDiv256 RegisterClkconfFieldCk8m_divEnumType = 0x1

	// RegisterClkconfFieldCk8mdivEnumDiv512 DIV512
	RegisterClkconfFieldCk8mdivEnumDiv512 RegisterClkconfFieldCk8m_divEnumType = 0x2

	// RegisterClkconfFieldCk8mdivEnumDiv1024 DIV1024
	RegisterClkconfFieldCk8mdivEnumDiv1024 RegisterClkconfFieldCk8m_divEnumType = 0x3

	RegisterClkconfFieldCk8mdivShift = 4
	RegisterClkconfFieldCk8mdivMask  = 0x30
)

// GetCk8mdiv CK8M_D256_OUT divider. 00: div128 01: div256 10: div512 11: div1024.
func (r *RegisterClkconfType) GetCk8mdiv() RegisterClkconfFieldCk8m_divEnumType {
	return RegisterClkconfFieldCk8m_divEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldCk8mdivMask) >> RegisterClkconfFieldCk8mdivShift)
}

// SetCk8mdiv CK8M_D256_OUT divider. 00: div128 01: div256 10: div512 11: div1024.
func (r *RegisterClkconfType) SetCk8mdiv(value RegisterClkconfFieldCk8m_divEnumType) {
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

type RegisterClkconfFieldEnb_ck8m_divEnumType bool

const (
	// RegisterClkconfFieldEnbck8mdivEnumCk8m_div_256 CK8M_DIV_256
	RegisterClkconfFieldEnbck8mdivEnumCk8m_div_256 RegisterClkconfFieldEnb_ck8m_divEnumType = false

	// RegisterClkconfFieldEnbck8mdivEnumCk8m CK8M
	RegisterClkconfFieldEnbck8mdivEnumCk8m RegisterClkconfFieldEnb_ck8m_divEnumType = true

	RegisterClkconfFieldEnbck8mdivShift = 7
	RegisterClkconfFieldEnbck8mdivMask  = 0x80
)

// GetEnbck8mdiv 1: CK8M_D256_OUT is actually CK8M 0: CK8M_D256_OUT is CK8M divided by 256
func (r *RegisterClkconfType) GetEnbck8mdiv() RegisterClkconfFieldEnb_ck8m_divEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldEnbck8mdivMask) != 0
}

// SetEnbck8mdiv 1: CK8M_D256_OUT is actually CK8M 0: CK8M_D256_OUT is CK8M divided by 256
func (r *RegisterClkconfType) SetEnbck8mdiv(value RegisterClkconfFieldEnb_ck8m_divEnumType) {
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
	RegisterClkconfFieldCk8mdfreqforceShift = 11
	RegisterClkconfFieldCk8mdfreqforceMask  = 0x800
)

func (r *RegisterClkconfType) GetCk8mdfreqforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldCk8mdfreqforceMask) != 0
}

func (r *RegisterClkconfType) SetCk8mdfreqforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkconfFieldCk8mdfreqforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldCk8mdfreqforceMask)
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

type RegisterClkconfFieldSoc_clk_selEnumType uint8

const (
	// RegisterClkconfFieldSocclkselEnumXtal XTAL
	RegisterClkconfFieldSocclkselEnumXtal RegisterClkconfFieldSoc_clk_selEnumType = 0x0

	// RegisterClkconfFieldSocclkselEnumPll PLL
	RegisterClkconfFieldSocclkselEnumPll RegisterClkconfFieldSoc_clk_selEnumType = 0x1

	// RegisterClkconfFieldSocclkselEnumCk8m CK8M
	RegisterClkconfFieldSocclkselEnumCk8m RegisterClkconfFieldSoc_clk_selEnumType = 0x2

	// RegisterClkconfFieldSocclkselEnumApll APLL
	RegisterClkconfFieldSocclkselEnumApll RegisterClkconfFieldSoc_clk_selEnumType = 0x3

	RegisterClkconfFieldSocclkselShift = 27
	RegisterClkconfFieldSocclkselMask  = 0x18000000
)

// GetSocclksel SOC clock sel. 0: XTAL 1: PLL 2: CK8M 3: APLL
func (r *RegisterClkconfType) GetSocclksel() RegisterClkconfFieldSoc_clk_selEnumType {
	return RegisterClkconfFieldSoc_clk_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldSocclkselMask) >> RegisterClkconfFieldSocclkselShift)
}

// SetSocclksel SOC clock sel. 0: XTAL 1: PLL 2: CK8M 3: APLL
func (r *RegisterClkconfType) SetSocclksel(value RegisterClkconfFieldSoc_clk_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldSocclkselMask)|(uint32(value)<<RegisterClkconfFieldSocclkselShift))
}

type RegisterClkconfFieldFast_clk_rtc_selEnumType bool

const (
	// RegisterClkconfFieldFastclkrtcselEnumXtal_div_4 XTAL_DIV_4
	RegisterClkconfFieldFastclkrtcselEnumXtal_div_4 RegisterClkconfFieldFast_clk_rtc_selEnumType = false

	// RegisterClkconfFieldFastclkrtcselEnumCk8m CK8M
	RegisterClkconfFieldFastclkrtcselEnumCk8m RegisterClkconfFieldFast_clk_rtc_selEnumType = true

	RegisterClkconfFieldFastclkrtcselShift = 29
	RegisterClkconfFieldFastclkrtcselMask  = 0x20000000
)

// GetFastclkrtcsel fast_clk_rtc sel. 0: XTAL div 4 1: CK8M
func (r *RegisterClkconfType) GetFastclkrtcsel() RegisterClkconfFieldFast_clk_rtc_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldFastclkrtcselMask) != 0
}

// SetFastclkrtcsel fast_clk_rtc sel. 0: XTAL div 4 1: CK8M
func (r *RegisterClkconfType) SetFastclkrtcsel(value RegisterClkconfFieldFast_clk_rtc_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkconfFieldFastclkrtcselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldFastclkrtcselMask)
	}
}

type RegisterClkconfFieldAna_clk_rtc_selEnumType uint8

const (
	// RegisterClkconfFieldAnaclkrtcselEnumSlow_ck SLOW_CK
	RegisterClkconfFieldAnaclkrtcselEnumSlow_ck RegisterClkconfFieldAna_clk_rtc_selEnumType = 0x0

	// RegisterClkconfFieldAnaclkrtcselEnumCk_xtal_32k CK_XTAL_32K
	RegisterClkconfFieldAnaclkrtcselEnumCk_xtal_32k RegisterClkconfFieldAna_clk_rtc_selEnumType = 0x1

	// RegisterClkconfFieldAnaclkrtcselEnumCk8m_d256_out CK8M_D256_OUT
	RegisterClkconfFieldAnaclkrtcselEnumCk8m_d256_out RegisterClkconfFieldAna_clk_rtc_selEnumType = 0x2

	RegisterClkconfFieldAnaclkrtcselShift = 30
	RegisterClkconfFieldAnaclkrtcselMask  = 0xc0000000
)

// GetAnaclkrtcsel slow_clk_rtc sel. 0: SLOW_CK 1: CK_XTAL_32K 2: CK8M_D256_OUT
func (r *RegisterClkconfType) GetAnaclkrtcsel() RegisterClkconfFieldAna_clk_rtc_selEnumType {
	return RegisterClkconfFieldAna_clk_rtc_selEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterClkconfFieldAnaclkrtcselMask) >> RegisterClkconfFieldAnaclkrtcselShift)
}

// SetAnaclkrtcsel slow_clk_rtc sel. 0: SLOW_CK 1: CK_XTAL_32K 2: CK8M_D256_OUT
func (r *RegisterClkconfType) SetAnaclkrtcsel(value RegisterClkconfFieldAna_clk_rtc_selEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkconfFieldAnaclkrtcselMask)|(uint32(value)<<RegisterClkconfFieldAnaclkrtcselShift))
}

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
	RegisterSdioconfFieldSdiopdenShift = 21
	RegisterSdioconfFieldSdiopdenMask  = 0x200000
)

// GetSdiopden power down SDIO_REG in sleep. Only active when reg_sdio_force = 0
func (r *RegisterSdioconfType) GetSdiopden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdioconfFieldSdiopdenMask) != 0
}

// SetSdiopden power down SDIO_REG in sleep. Only active when reg_sdio_force = 0
func (r *RegisterSdioconfType) SetSdiopden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSdioconfFieldSdiopdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSdioconfFieldSdiopdenMask)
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

// GetXpdsdio SW option for XPD_SDIO_REG. Only active when reg_sdio_force = 1
func (r *RegisterSdioconfType) GetXpdsdio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdioconfFieldXpdsdioMask) != 0
}

// SetXpdsdio SW option for XPD_SDIO_REG. Only active when reg_sdio_force = 1
func (r *RegisterSdioconfType) SetXpdsdio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSdioconfFieldXpdsdioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSdioconfFieldXpdsdioMask)
	}
}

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
	RegisterBiasconfFieldDbgattenShift = 24
	RegisterBiasconfFieldDbgattenMask  = 0x3000000
)

// GetDbgatten DBG_ATTEN
func (r *RegisterBiasconfType) GetDbgatten() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBiasconfFieldDbgattenMask) >> RegisterBiasconfFieldDbgattenShift)
}

// SetDbgatten DBG_ATTEN
func (r *RegisterBiasconfType) SetDbgatten(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBiasconfFieldDbgattenMask)|(uint32(value)<<RegisterBiasconfFieldDbgattenShift))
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

// GetRstbiasi2c RST_BIAS_I2C
func (r *RegisterBiasconfType) GetRstbiasi2c() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBiasconfFieldRstbiasi2cMask) != 0
}

// SetRstbiasi2c RST_BIAS_I2C
func (r *RegisterBiasconfType) SetRstbiasi2c(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBiasconfFieldRstbiasi2cMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBiasconfFieldRstbiasi2cMask)
	}
}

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
	RegisterRegFieldSckdcapforceShift = 7
	RegisterRegFieldSckdcapforceMask  = 0x80
)

// GetSckdcapforce N/A
func (r *RegisterRegType) GetSckdcapforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegFieldSckdcapforceMask) != 0
}

// SetSckdcapforce N/A
func (r *RegisterRegType) SetSckdcapforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegFieldSckdcapforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegFieldSckdcapforceMask)
	}
}

const (
	RegisterRegFieldDigdbiasslpShift = 8
	RegisterRegFieldDigdbiasslpMask  = 0x700
)

// GetDigdbiasslp DIG_REG_DBIAS during sleep
func (r *RegisterRegType) GetDigdbiasslp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRegFieldDigdbiasslpMask) >> RegisterRegFieldDigdbiasslpShift)
}

// SetDigdbiasslp DIG_REG_DBIAS during sleep
func (r *RegisterRegType) SetDigdbiasslp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegFieldDigdbiasslpMask)|(uint32(value)<<RegisterRegFieldDigdbiasslpShift))
}

const (
	RegisterRegFieldDigdbiaswakShift = 11
	RegisterRegFieldDigdbiaswakMask  = 0x3800
)

// GetDigdbiaswak DIG_REG_DBIAS during wakeup
func (r *RegisterRegType) GetDigdbiaswak() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRegFieldDigdbiaswakMask) >> RegisterRegFieldDigdbiaswakShift)
}

// SetDigdbiaswak DIG_REG_DBIAS during wakeup
func (r *RegisterRegType) SetDigdbiaswak(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegFieldDigdbiaswakMask)|(uint32(value)<<RegisterRegFieldDigdbiaswakShift))
}

const (
	RegisterRegFieldSckdcapShift = 14
	RegisterRegFieldSckdcapMask  = 0x3fc000
)

// GetSckdcap SCK_DCAP
func (r *RegisterRegType) GetSckdcap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRegFieldSckdcapMask) >> RegisterRegFieldSckdcapShift)
}

// SetSckdcap SCK_DCAP
func (r *RegisterRegType) SetSckdcap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegFieldSckdcapMask)|(uint32(value)<<RegisterRegFieldSckdcapShift))
}

const (
	RegisterRegFieldDbiasslpShift = 22
	RegisterRegFieldDbiasslpMask  = 0x1c00000
)

// GetDbiasslp RTC_DBIAS during sleep
func (r *RegisterRegType) GetDbiasslp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRegFieldDbiasslpMask) >> RegisterRegFieldDbiasslpShift)
}

// SetDbiasslp RTC_DBIAS during sleep
func (r *RegisterRegType) SetDbiasslp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegFieldDbiasslpMask)|(uint32(value)<<RegisterRegFieldDbiasslpShift))
}

const (
	RegisterRegFieldDbiaswakShift = 25
	RegisterRegFieldDbiaswakMask  = 0xe000000
)

// GetDbiaswak RTC_DBIAS during wakeup
func (r *RegisterRegType) GetDbiaswak() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRegFieldDbiaswakMask) >> RegisterRegFieldDbiaswakShift)
}

// SetDbiaswak RTC_DBIAS during wakeup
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
	RegisterRegFieldForcepdShift = 30
	RegisterRegFieldForcepdMask  = 0x40000000
)

// GetForcepd RTC_REG force power down (for RTC_REG power down means decrease the voltage to 0.8v or lower )
func (r *RegisterRegType) GetForcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegFieldForcepdMask) != 0
}

// SetForcepd RTC_REG force power down (for RTC_REG power down means decrease the voltage to 0.8v or lower )
func (r *RegisterRegType) SetForcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegFieldForcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegFieldForcepdMask)
	}
}

const (
	RegisterRegFieldForcepuShift = 31
	RegisterRegFieldForcepuMask  = 0x80000000
)

// GetForcepu RTC_REG force power up
func (r *RegisterRegType) GetForcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegFieldForcepuMask) != 0
}

// SetForcepu RTC_REG force power up
func (r *RegisterRegType) SetForcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegFieldForcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegFieldForcepuMask)
	}
}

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

// GetFastmemfolwcpu 1: Fast RTC memory PD following CPU 0: fast RTC memory PD following RTC state machine
func (r *RegisterPwcType) GetFastmemfolwcpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldFastmemfolwcpuMask) != 0
}

// SetFastmemfolwcpu 1: Fast RTC memory PD following CPU 0: fast RTC memory PD following RTC state machine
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

// GetSlowmemfolwcpu 1: RTC memory PD following CPU 0: RTC memory PD following RTC state machine
func (r *RegisterPwcType) GetSlowmemfolwcpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldSlowmemfolwcpuMask) != 0
}

// SetSlowmemfolwcpu 1: RTC memory PD following CPU 0: RTC memory PD following RTC state machine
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
	RegisterPwcFieldFastmemforcepdShift = 12
	RegisterPwcFieldFastmemforcepdMask  = 0x1000
)

// GetFastmemforcepd Fast RTC memory force power down
func (r *RegisterPwcType) GetFastmemforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldFastmemforcepdMask) != 0
}

// SetFastmemforcepd Fast RTC memory force power down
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

// GetFastmemforcepu Fast RTC memory force power up
func (r *RegisterPwcType) GetFastmemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldFastmemforcepuMask) != 0
}

// SetFastmemforcepu Fast RTC memory force power up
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

// GetFastmempden enable power down fast RTC memory in sleep
func (r *RegisterPwcType) GetFastmempden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldFastmempdenMask) != 0
}

// SetFastmempden enable power down fast RTC memory in sleep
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

// GetSlowmemforcepd RTC memory force power down
func (r *RegisterPwcType) GetSlowmemforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldSlowmemforcepdMask) != 0
}

// SetSlowmemforcepd RTC memory force power down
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

// GetSlowmemforcepu RTC memory force power up
func (r *RegisterPwcType) GetSlowmemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldSlowmemforcepuMask) != 0
}

// SetSlowmemforcepu RTC memory force power up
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

// GetSlowmempden enable power down RTC memory in sleep
func (r *RegisterPwcType) GetSlowmempden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwcFieldSlowmempdenMask) != 0
}

// SetSlowmempden enable power down RTC memory in sleep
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

// GetDgwrappden enable power down digital core in sleep
func (r *RegisterDigpwcType) GetDgwrappden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDigpwcFieldDgwrappdenMask) != 0
}

// SetDgwrappden enable power down digital core in sleep
func (r *RegisterDigpwcType) SetDgwrappden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDigpwcFieldDgwrappdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDigpwcFieldDgwrappdenMask)
	}
}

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
	RegisterWdtconfig0FieldWdtpauseinslpShift = 7
	RegisterWdtconfig0FieldWdtpauseinslpMask  = 0x80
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
	RegisterWdtconfig0FieldWdtappcpuresetenShift = 8
	RegisterWdtconfig0FieldWdtappcpuresetenMask  = 0x100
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
	RegisterWdtconfig0FieldWdtprocpuresetenShift = 9
	RegisterWdtconfig0FieldWdtprocpuresetenMask  = 0x200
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
	RegisterWdtconfig0FieldWdtflashbootmodenShift = 10
	RegisterWdtconfig0FieldWdtflashbootmodenMask  = 0x400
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
	RegisterWdtconfig0FieldWdtsysresetlengthShift = 11
	RegisterWdtconfig0FieldWdtsysresetlengthMask  = 0x3800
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
	RegisterWdtconfig0FieldWdtcpuresetlengthShift = 14
	RegisterWdtconfig0FieldWdtcpuresetlengthMask  = 0x1c000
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
	RegisterWdtconfig0FieldWdtlevelintenShift = 17
	RegisterWdtconfig0FieldWdtlevelintenMask  = 0x20000
)

// GetWdtlevelinten N/A
func (r *RegisterWdtconfig0Type) GetWdtlevelinten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtlevelintenMask) != 0
}

// SetWdtlevelinten N/A
func (r *RegisterWdtconfig0Type) SetWdtlevelinten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdtconfig0FieldWdtlevelintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtlevelintenMask)
	}
}

const (
	RegisterWdtconfig0FieldWdtedgeintenShift = 18
	RegisterWdtconfig0FieldWdtedgeintenMask  = 0x40000
)

// GetWdtedgeinten N/A
func (r *RegisterWdtconfig0Type) GetWdtedgeinten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtedgeintenMask) != 0
}

// SetWdtedgeinten N/A
func (r *RegisterWdtconfig0Type) SetWdtedgeinten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdtconfig0FieldWdtedgeintenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtedgeintenMask)
	}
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

// GetWdten enable RTC WDT
func (r *RegisterWdtconfig0Type) GetWdten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig0FieldWdtenMask) != 0
}

// SetWdten enable RTC WDT
func (r *RegisterWdtconfig0Type) SetWdten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdtconfig0FieldWdtenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig0FieldWdtenMask)
	}
}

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

func (r *RegisterWdtconfig1Type) GetWdtstg0hold() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig1FieldWdtstg0holdMask) >> RegisterWdtconfig1FieldWdtstg0holdShift)
}

func (r *RegisterWdtconfig1Type) SetWdtstg0hold(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig1FieldWdtstg0holdMask)|(uint32(value)<<RegisterWdtconfig1FieldWdtstg0holdShift))
}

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

func (r *RegisterWdtconfig2Type) GetWdtstg1hold() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig2FieldWdtstg1holdMask) >> RegisterWdtconfig2FieldWdtstg1holdShift)
}

func (r *RegisterWdtconfig2Type) SetWdtstg1hold(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig2FieldWdtstg1holdMask)|(uint32(value)<<RegisterWdtconfig2FieldWdtstg1holdShift))
}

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

func (r *RegisterWdtconfig3Type) GetWdtstg2hold() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig3FieldWdtstg2holdMask) >> RegisterWdtconfig3FieldWdtstg2holdShift)
}

func (r *RegisterWdtconfig3Type) SetWdtstg2hold(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig3FieldWdtstg2holdMask)|(uint32(value)<<RegisterWdtconfig3FieldWdtstg2holdShift))
}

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

func (r *RegisterWdtconfig4Type) GetWdtstg3hold() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtconfig4FieldWdtstg3holdMask) >> RegisterWdtconfig4FieldWdtstg3holdShift)
}

func (r *RegisterWdtconfig4Type) SetWdtstg3hold(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtconfig4FieldWdtstg3holdMask)|(uint32(value)<<RegisterWdtconfig4FieldWdtstg3holdShift))
}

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

func (r *RegisterWdtfeedType) SetWdtfeed(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWdtfeedFieldWdtfeedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWdtfeedFieldWdtfeedMask)
	}
}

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

func (r *RegisterWdtwprotectType) GetWdtwkey() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWdtwprotectFieldWdtwkeyMask) >> RegisterWdtwprotectFieldWdtwkeyShift)
}

func (r *RegisterWdtwprotectType) SetWdtwkey(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdtwprotectFieldWdtwkeyMask)|(uint32(value)<<RegisterWdtwprotectFieldWdtwkeyShift))
}

type RegisterTestmuxType uint32

func (r *RegisterTestmuxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTestmuxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTestmuxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTestmuxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTestmuxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTestmuxFieldEntrtcShift = 29
	RegisterTestmuxFieldEntrtcMask  = 0x20000000
)

// GetEntrtc ENT_RTC
func (r *RegisterTestmuxType) GetEntrtc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTestmuxFieldEntrtcMask) != 0
}

// SetEntrtc ENT_RTC
func (r *RegisterTestmuxType) SetEntrtc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTestmuxFieldEntrtcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTestmuxFieldEntrtcMask)
	}
}

const (
	RegisterTestmuxFieldDtestrtcShift = 30
	RegisterTestmuxFieldDtestrtcMask  = 0xc0000000
)

// GetDtestrtc DTEST_RTC
func (r *RegisterTestmuxType) GetDtestrtc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTestmuxFieldDtestrtcMask) >> RegisterTestmuxFieldDtestrtcShift)
}

// SetDtestrtc DTEST_RTC
func (r *RegisterTestmuxType) SetDtestrtc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTestmuxFieldDtestrtcMask)|(uint32(value)<<RegisterTestmuxFieldDtestrtcShift))
}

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

// GetSwstallprocpuc1 {reg_sw_stall_procpu_c1[5:0] reg_sw_stall_procpu_c0[1:0]} == 0x86 will stall PRO CPU
func (r *RegisterSwcpustallType) GetSwstallprocpuc1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSwcpustallFieldSwstallprocpuc1Mask) >> RegisterSwcpustallFieldSwstallprocpuc1Shift)
}

// SetSwstallprocpuc1 {reg_sw_stall_procpu_c1[5:0] reg_sw_stall_procpu_c0[1:0]} == 0x86 will stall PRO CPU
func (r *RegisterSwcpustallType) SetSwstallprocpuc1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwcpustallFieldSwstallprocpuc1Mask)|(uint32(value)<<RegisterSwcpustallFieldSwstallprocpuc1Shift))
}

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

// GetScratch4 32-bit general purpose retention register
func (r *RegisterStore4Type) GetScratch4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStore4FieldScratch4Mask) >> RegisterStore4FieldScratch4Shift)
}

// SetScratch4 32-bit general purpose retention register
func (r *RegisterStore4Type) SetScratch4(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStore4FieldScratch4Mask)|(uint32(value)<<RegisterStore4FieldScratch4Shift))
}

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

// GetScratch5 32-bit general purpose retention register
func (r *RegisterStore5Type) GetScratch5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStore5FieldScratch5Mask) >> RegisterStore5FieldScratch5Shift)
}

// SetScratch5 32-bit general purpose retention register
func (r *RegisterStore5Type) SetScratch5(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStore5FieldScratch5Mask)|(uint32(value)<<RegisterStore5FieldScratch5Shift))
}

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

// GetScratch6 32-bit general purpose retention register
func (r *RegisterStore6Type) GetScratch6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStore6FieldScratch6Mask) >> RegisterStore6FieldScratch6Shift)
}

// SetScratch6 32-bit general purpose retention register
func (r *RegisterStore6Type) SetScratch6(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStore6FieldScratch6Mask)|(uint32(value)<<RegisterStore6FieldScratch6Shift))
}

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

// GetScratch7 32-bit general purpose retention register
func (r *RegisterStore7Type) GetScratch7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStore7FieldScratch7Mask) >> RegisterStore7FieldScratch7Shift)
}

// SetScratch7 32-bit general purpose retention register
func (r *RegisterStore7Type) SetScratch7(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStore7FieldScratch7Mask)|(uint32(value)<<RegisterStore7FieldScratch7Shift))
}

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
	RegisterLowpowerstFieldLowpowerdiag0Shift = 0
	RegisterLowpowerstFieldLowpowerdiag0Mask  = 0xffffffff
)

func (r *RegisterLowpowerstType) GetLowpowerdiag0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterLowpowerstFieldLowpowerdiag0Mask) >> RegisterLowpowerstFieldLowpowerdiag0Shift)
}

const (
	RegisterLowpowerstFieldRdyforwakeupShift = 19
	RegisterLowpowerstFieldRdyforwakeupMask  = 0x80000
)

// GetRdyforwakeup 1 if RTC controller is ready to execute WAKE instruction, 0 otherwise
func (r *RegisterLowpowerstType) GetRdyforwakeup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpowerstFieldRdyforwakeupMask) != 0
}

type RegisterDiag1Type uint32

func (r *RegisterDiag1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDiag1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDiag1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDiag1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDiag1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDiag1FieldLowpowerdiag1Shift = 0
	RegisterDiag1FieldLowpowerdiag1Mask  = 0xffffffff
)

func (r *RegisterDiag1Type) GetLowpowerdiag1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDiag1FieldLowpowerdiag1Mask) >> RegisterDiag1FieldLowpowerdiag1Shift)
}

type RegisterHoldforceType uint32

func (r *RegisterHoldforceType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHoldforceType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHoldforceType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHoldforceType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHoldforceType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHoldforceFieldAdc1holdforceShift = 0
	RegisterHoldforceFieldAdc1holdforceMask  = 0x1
)

func (r *RegisterHoldforceType) GetAdc1holdforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHoldforceFieldAdc1holdforceMask) != 0
}

func (r *RegisterHoldforceType) SetAdc1holdforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHoldforceFieldAdc1holdforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHoldforceFieldAdc1holdforceMask)
	}
}

const (
	RegisterHoldforceFieldAdc2holdforceShift = 1
	RegisterHoldforceFieldAdc2holdforceMask  = 0x2
)

func (r *RegisterHoldforceType) GetAdc2holdforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHoldforceFieldAdc2holdforceMask) != 0
}

func (r *RegisterHoldforceType) SetAdc2holdforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHoldforceFieldAdc2holdforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHoldforceFieldAdc2holdforceMask)
	}
}

const (
	RegisterHoldforceFieldPdac1holdforceShift = 2
	RegisterHoldforceFieldPdac1holdforceMask  = 0x4
)

func (r *RegisterHoldforceType) GetPdac1holdforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHoldforceFieldPdac1holdforceMask) != 0
}

func (r *RegisterHoldforceType) SetPdac1holdforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHoldforceFieldPdac1holdforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHoldforceFieldPdac1holdforceMask)
	}
}

const (
	RegisterHoldforceFieldPdac2holdforceShift = 3
	RegisterHoldforceFieldPdac2holdforceMask  = 0x8
)

func (r *RegisterHoldforceType) GetPdac2holdforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHoldforceFieldPdac2holdforceMask) != 0
}

func (r *RegisterHoldforceType) SetPdac2holdforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHoldforceFieldPdac2holdforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHoldforceFieldPdac2holdforceMask)
	}
}

const (
	RegisterHoldforceFieldSense1holdforceShift = 4
	RegisterHoldforceFieldSense1holdforceMask  = 0x10
)

func (r *RegisterHoldforceType) GetSense1holdforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHoldforceFieldSense1holdforceMask) != 0
}

func (r *RegisterHoldforceType) SetSense1holdforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHoldforceFieldSense1holdforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHoldforceFieldSense1holdforceMask)
	}
}

const (
	RegisterHoldforceFieldSense2holdforceShift = 5
	RegisterHoldforceFieldSense2holdforceMask  = 0x20
)

func (r *RegisterHoldforceType) GetSense2holdforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHoldforceFieldSense2holdforceMask) != 0
}

func (r *RegisterHoldforceType) SetSense2holdforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHoldforceFieldSense2holdforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHoldforceFieldSense2holdforceMask)
	}
}

const (
	RegisterHoldforceFieldSense3holdforceShift = 6
	RegisterHoldforceFieldSense3holdforceMask  = 0x40
)

func (r *RegisterHoldforceType) GetSense3holdforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHoldforceFieldSense3holdforceMask) != 0
}

func (r *RegisterHoldforceType) SetSense3holdforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHoldforceFieldSense3holdforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHoldforceFieldSense3holdforceMask)
	}
}

const (
	RegisterHoldforceFieldSense4holdforceShift = 7
	RegisterHoldforceFieldSense4holdforceMask  = 0x80
)

func (r *RegisterHoldforceType) GetSense4holdforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHoldforceFieldSense4holdforceMask) != 0
}

func (r *RegisterHoldforceType) SetSense4holdforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHoldforceFieldSense4holdforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHoldforceFieldSense4holdforceMask)
	}
}

const (
	RegisterHoldforceFieldTouchpad0holdforceShift = 8
	RegisterHoldforceFieldTouchpad0holdforceMask  = 0x100
)

func (r *RegisterHoldforceType) GetTouchpad0holdforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHoldforceFieldTouchpad0holdforceMask) != 0
}

func (r *RegisterHoldforceType) SetTouchpad0holdforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHoldforceFieldTouchpad0holdforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHoldforceFieldTouchpad0holdforceMask)
	}
}

const (
	RegisterHoldforceFieldTouchpad1holdforceShift = 9
	RegisterHoldforceFieldTouchpad1holdforceMask  = 0x200
)

func (r *RegisterHoldforceType) GetTouchpad1holdforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHoldforceFieldTouchpad1holdforceMask) != 0
}

func (r *RegisterHoldforceType) SetTouchpad1holdforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHoldforceFieldTouchpad1holdforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHoldforceFieldTouchpad1holdforceMask)
	}
}

const (
	RegisterHoldforceFieldTouchpad2holdforceShift = 10
	RegisterHoldforceFieldTouchpad2holdforceMask  = 0x400
)

func (r *RegisterHoldforceType) GetTouchpad2holdforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHoldforceFieldTouchpad2holdforceMask) != 0
}

func (r *RegisterHoldforceType) SetTouchpad2holdforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHoldforceFieldTouchpad2holdforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHoldforceFieldTouchpad2holdforceMask)
	}
}

const (
	RegisterHoldforceFieldTouchpad3holdforceShift = 11
	RegisterHoldforceFieldTouchpad3holdforceMask  = 0x800
)

func (r *RegisterHoldforceType) GetTouchpad3holdforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHoldforceFieldTouchpad3holdforceMask) != 0
}

func (r *RegisterHoldforceType) SetTouchpad3holdforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHoldforceFieldTouchpad3holdforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHoldforceFieldTouchpad3holdforceMask)
	}
}

const (
	RegisterHoldforceFieldTouchpad4holdforceShift = 12
	RegisterHoldforceFieldTouchpad4holdforceMask  = 0x1000
)

func (r *RegisterHoldforceType) GetTouchpad4holdforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHoldforceFieldTouchpad4holdforceMask) != 0
}

func (r *RegisterHoldforceType) SetTouchpad4holdforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHoldforceFieldTouchpad4holdforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHoldforceFieldTouchpad4holdforceMask)
	}
}

const (
	RegisterHoldforceFieldTouchpad5holdforceShift = 13
	RegisterHoldforceFieldTouchpad5holdforceMask  = 0x2000
)

func (r *RegisterHoldforceType) GetTouchpad5holdforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHoldforceFieldTouchpad5holdforceMask) != 0
}

func (r *RegisterHoldforceType) SetTouchpad5holdforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHoldforceFieldTouchpad5holdforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHoldforceFieldTouchpad5holdforceMask)
	}
}

const (
	RegisterHoldforceFieldTouchpad6holdforceShift = 14
	RegisterHoldforceFieldTouchpad6holdforceMask  = 0x4000
)

func (r *RegisterHoldforceType) GetTouchpad6holdforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHoldforceFieldTouchpad6holdforceMask) != 0
}

func (r *RegisterHoldforceType) SetTouchpad6holdforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHoldforceFieldTouchpad6holdforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHoldforceFieldTouchpad6holdforceMask)
	}
}

const (
	RegisterHoldforceFieldTouchpad7holdforceShift = 15
	RegisterHoldforceFieldTouchpad7holdforceMask  = 0x8000
)

func (r *RegisterHoldforceType) GetTouchpad7holdforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHoldforceFieldTouchpad7holdforceMask) != 0
}

func (r *RegisterHoldforceType) SetTouchpad7holdforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHoldforceFieldTouchpad7holdforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHoldforceFieldTouchpad7holdforceMask)
	}
}

const (
	RegisterHoldforceFieldX32pholdforceShift = 16
	RegisterHoldforceFieldX32pholdforceMask  = 0x10000
)

func (r *RegisterHoldforceType) GetX32pholdforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHoldforceFieldX32pholdforceMask) != 0
}

func (r *RegisterHoldforceType) SetX32pholdforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHoldforceFieldX32pholdforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHoldforceFieldX32pholdforceMask)
	}
}

const (
	RegisterHoldforceFieldX32nholdforceShift = 17
	RegisterHoldforceFieldX32nholdforceMask  = 0x20000
)

func (r *RegisterHoldforceType) GetX32nholdforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHoldforceFieldX32nholdforceMask) != 0
}

func (r *RegisterHoldforceType) SetX32nholdforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHoldforceFieldX32nholdforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHoldforceFieldX32nholdforceMask)
	}
}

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
	RegisterExtwakeup1FieldSelMask  = 0x3ffff
)

// GetSel Bitmap to select RTC pads for ext wakeup1
func (r *RegisterExtwakeup1Type) GetSel() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterExtwakeup1FieldSelMask) >> RegisterExtwakeup1FieldSelShift)
}

// SetSel Bitmap to select RTC pads for ext wakeup1
func (r *RegisterExtwakeup1Type) SetSel(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterExtwakeup1FieldSelMask)|(uint32(value)<<RegisterExtwakeup1FieldSelShift))
}

const (
	RegisterExtwakeup1FieldStatusclrShift = 18
	RegisterExtwakeup1FieldStatusclrMask  = 0x40000
)

// SetStatusclr clear ext wakeup1 status
func (r *RegisterExtwakeup1Type) SetStatusclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtwakeup1FieldStatusclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtwakeup1FieldStatusclrMask)
	}
}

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
	RegisterExtwakeup1statusFieldExtwakeup1statusMask  = 0x3ffff
)

// GetExtwakeup1status ext wakeup1 status
func (r *RegisterExtwakeup1statusType) GetExtwakeup1status() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterExtwakeup1statusFieldExtwakeup1statusMask) >> RegisterExtwakeup1statusFieldExtwakeup1statusShift)
}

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
	RegisterBrownoutFieldRtcmempidconfShift = 0
	RegisterBrownoutFieldRtcmempidconfMask  = 0xff
)

func (r *RegisterBrownoutType) GetRtcmempidconf() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldRtcmempidconfMask) >> RegisterBrownoutFieldRtcmempidconfShift)
}

func (r *RegisterBrownoutType) SetRtcmempidconf(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBrownoutFieldRtcmempidconfMask)|(uint32(value)<<RegisterBrownoutFieldRtcmempidconfShift))
}

const (
	RegisterBrownoutFieldRtcmemcrcstartShift = 8
	RegisterBrownoutFieldRtcmemcrcstartMask  = 0x100
)

func (r *RegisterBrownoutType) GetRtcmemcrcstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldRtcmemcrcstartMask) != 0
}

func (r *RegisterBrownoutType) SetRtcmemcrcstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBrownoutFieldRtcmemcrcstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBrownoutFieldRtcmemcrcstartMask)
	}
}

const (
	RegisterBrownoutFieldRtcmemcrcaddrShift = 9
	RegisterBrownoutFieldRtcmemcrcaddrMask  = 0xffe00
)

func (r *RegisterBrownoutType) GetRtcmemcrcaddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldRtcmemcrcaddrMask) >> RegisterBrownoutFieldRtcmemcrcaddrShift)
}

func (r *RegisterBrownoutType) SetRtcmemcrcaddr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBrownoutFieldRtcmemcrcaddrMask)|(uint32(value)<<RegisterBrownoutFieldRtcmemcrcaddrShift))
}

const (
	RegisterBrownoutFieldCloseflashenaShift = 14
	RegisterBrownoutFieldCloseflashenaMask  = 0x4000
)

// GetCloseflashena enable close flash when brown out happens
func (r *RegisterBrownoutType) GetCloseflashena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldCloseflashenaMask) != 0
}

// SetCloseflashena enable close flash when brown out happens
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

// GetPdrfena enable power down RF when brown out happens
func (r *RegisterBrownoutType) GetPdrfena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldPdrfenaMask) != 0
}

// SetPdrfena enable power down RF when brown out happens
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

// GetRstwait brown out reset wait cycles
func (r *RegisterBrownoutType) GetRstwait() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldRstwaitMask) >> RegisterBrownoutFieldRstwaitShift)
}

// SetRstwait brown out reset wait cycles
func (r *RegisterBrownoutType) SetRstwait(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBrownoutFieldRstwaitMask)|(uint32(value)<<RegisterBrownoutFieldRstwaitShift))
}

const (
	RegisterBrownoutFieldRtcmemcrclenShift = 20
	RegisterBrownoutFieldRtcmemcrclenMask  = 0x7ff00000
)

func (r *RegisterBrownoutType) GetRtcmemcrclen() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldRtcmemcrclenMask) >> RegisterBrownoutFieldRtcmemcrclenShift)
}

func (r *RegisterBrownoutType) SetRtcmemcrclen(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBrownoutFieldRtcmemcrclenMask)|(uint32(value)<<RegisterBrownoutFieldRtcmemcrclenShift))
}

const (
	RegisterBrownoutFieldRstenaShift = 26
	RegisterBrownoutFieldRstenaMask  = 0x4000000
)

// GetRstena enable brown out reset
func (r *RegisterBrownoutType) GetRstena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldRstenaMask) != 0
}

// SetRstena enable brown out reset
func (r *RegisterBrownoutType) SetRstena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBrownoutFieldRstenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBrownoutFieldRstenaMask)
	}
}

const (
	RegisterBrownoutFieldDbrownoutthresShift = 27
	RegisterBrownoutFieldDbrownoutthresMask  = 0x38000000
)

// GetDbrownoutthres brown out threshold
func (r *RegisterBrownoutType) GetDbrownoutthres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldDbrownoutthresMask) >> RegisterBrownoutFieldDbrownoutthresShift)
}

// SetDbrownoutthres brown out threshold
func (r *RegisterBrownoutType) SetDbrownoutthres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBrownoutFieldDbrownoutthresMask)|(uint32(value)<<RegisterBrownoutFieldDbrownoutthresShift))
}

const (
	RegisterBrownoutFieldEnaShift = 30
	RegisterBrownoutFieldEnaMask  = 0x40000000
)

// GetEna enable brown out
func (r *RegisterBrownoutType) GetEna() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldEnaMask) != 0
}

// SetEna enable brown out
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

// GetDet brown out detect
func (r *RegisterBrownoutType) GetDet() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldDetMask) != 0
}

const (
	RegisterBrownoutFieldRtcmemcrcfinishShift = 31
	RegisterBrownoutFieldRtcmemcrcfinishMask  = 0x80000000
)

func (r *RegisterBrownoutType) GetRtcmemcrcfinish() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBrownoutFieldRtcmemcrcfinishMask) != 0
}

func (r *RegisterBrownoutType) SetRtcmemcrcfinish(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBrownoutFieldRtcmemcrcfinishMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBrownoutFieldRtcmemcrcfinishMask)
	}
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
