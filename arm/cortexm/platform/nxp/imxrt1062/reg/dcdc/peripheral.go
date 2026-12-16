//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package dcdc

import (
	"unsafe"
	"volatile"
)

var (
	Dcdc = (*_dcdc)(unsafe.Pointer(uintptr(0x40080000)))
)

type _dcdc struct {
	Reg0 RegisterReg0Type
	Reg1 RegisterReg1Type
	Reg2 RegisterReg2Type
	Reg3 RegisterReg3Type
}

// RegisterReg0Type DCDC Register 0
type RegisterReg0Type uint32

func (r *RegisterReg0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterReg0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterReg0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterReg0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterReg0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterReg0FieldPwdzcdShift = 0
	RegisterReg0FieldPwdzcdMask  = 0x1
)

// GetPwdzcd power down the zero cross detection function for discontinuous conductor mode
func (r *RegisterReg0Type) GetPwdzcd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg0FieldPwdzcdMask) != 0
}

// SetPwdzcd power down the zero cross detection function for discontinuous conductor mode
func (r *RegisterReg0Type) SetPwdzcd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg0FieldPwdzcdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg0FieldPwdzcdMask)
	}
}

const (
	RegisterReg0FieldDisableautoclkswitchShift = 1
	RegisterReg0FieldDisableautoclkswitchMask  = 0x2
)

// GetDisableautoclkswitch Disable automatic clock switch from internal osc to xtal clock.
func (r *RegisterReg0Type) GetDisableautoclkswitch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg0FieldDisableautoclkswitchMask) != 0
}

// SetDisableautoclkswitch Disable automatic clock switch from internal osc to xtal clock.
func (r *RegisterReg0Type) SetDisableautoclkswitch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg0FieldDisableautoclkswitchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg0FieldDisableautoclkswitchMask)
	}
}

const (
	RegisterReg0FieldSelclkShift = 2
	RegisterReg0FieldSelclkMask  = 0x4
)

// GetSelclk select 24 MHz Crystal clock for DCDC, when dcdc_disable_auto_clk_switch is set.
func (r *RegisterReg0Type) GetSelclk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg0FieldSelclkMask) != 0
}

// SetSelclk select 24 MHz Crystal clock for DCDC, when dcdc_disable_auto_clk_switch is set.
func (r *RegisterReg0Type) SetSelclk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg0FieldSelclkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg0FieldSelclkMask)
	}
}

const (
	RegisterReg0FieldPwdoscintShift = 3
	RegisterReg0FieldPwdoscintMask  = 0x8
)

// GetPwdoscint Power down internal osc. Only set this bit, when 24 MHz crystal osc is available
func (r *RegisterReg0Type) GetPwdoscint() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg0FieldPwdoscintMask) != 0
}

// SetPwdoscint Power down internal osc. Only set this bit, when 24 MHz crystal osc is available
func (r *RegisterReg0Type) SetPwdoscint(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg0FieldPwdoscintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg0FieldPwdoscintMask)
	}
}

const (
	RegisterReg0FieldPwdcursnscmpShift = 4
	RegisterReg0FieldPwdcursnscmpMask  = 0x10
)

// GetPwdcursnscmp The power down signal of the current detector.
func (r *RegisterReg0Type) GetPwdcursnscmp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg0FieldPwdcursnscmpMask) != 0
}

// SetPwdcursnscmp The power down signal of the current detector.
func (r *RegisterReg0Type) SetPwdcursnscmp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg0FieldPwdcursnscmpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg0FieldPwdcursnscmpMask)
	}
}

const (
	RegisterReg0FieldCursnsthrshShift = 5
	RegisterReg0FieldCursnsthrshMask  = 0xe0
)

// GetCursnsthrsh Set the threshold of current detector, if the peak current of the inductor exceeds the threshold, the current detector will assert
func (r *RegisterReg0Type) GetCursnsthrsh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterReg0FieldCursnsthrshMask) >> RegisterReg0FieldCursnsthrshShift)
}

// SetCursnsthrsh Set the threshold of current detector, if the peak current of the inductor exceeds the threshold, the current detector will assert
func (r *RegisterReg0Type) SetCursnsthrsh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg0FieldCursnsthrshMask)|(uint32(value)<<RegisterReg0FieldCursnsthrshShift))
}

const (
	RegisterReg0FieldPwdovercurdetShift = 8
	RegisterReg0FieldPwdovercurdetMask  = 0x100
)

// GetPwdovercurdet power down overcurrent detection comparator
func (r *RegisterReg0Type) GetPwdovercurdet() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg0FieldPwdovercurdetMask) != 0
}

// SetPwdovercurdet power down overcurrent detection comparator
func (r *RegisterReg0Type) SetPwdovercurdet(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg0FieldPwdovercurdetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg0FieldPwdovercurdetMask)
	}
}

const (
	RegisterReg0FieldOvercurtrigadjShift = 9
	RegisterReg0FieldOvercurtrigadjMask  = 0x600
)

// GetOvercurtrigadj The threshold of over current detection in run mode and power save mode: run mode power save mode 0x0 1 A 0
func (r *RegisterReg0Type) GetOvercurtrigadj() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterReg0FieldOvercurtrigadjMask) >> RegisterReg0FieldOvercurtrigadjShift)
}

// SetOvercurtrigadj The threshold of over current detection in run mode and power save mode: run mode power save mode 0x0 1 A 0
func (r *RegisterReg0Type) SetOvercurtrigadj(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg0FieldOvercurtrigadjMask)|(uint32(value)<<RegisterReg0FieldOvercurtrigadjShift))
}

const (
	RegisterReg0FieldPwdcmpbattdetShift = 11
	RegisterReg0FieldPwdcmpbattdetMask  = 0x800
)

// GetPwdcmpbattdet set to "1" to power down the low voltage detection comparator
func (r *RegisterReg0Type) GetPwdcmpbattdet() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg0FieldPwdcmpbattdetMask) != 0
}

// SetPwdcmpbattdet set to "1" to power down the low voltage detection comparator
func (r *RegisterReg0Type) SetPwdcmpbattdet(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg0FieldPwdcmpbattdetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg0FieldPwdcmpbattdetMask)
	}
}

const (
	RegisterReg0FieldAdjposlimitbuckShift = 12
	RegisterReg0FieldAdjposlimitbuckMask  = 0xf000
)

// GetAdjposlimitbuck adjust value to poslimit_buck register
func (r *RegisterReg0Type) GetAdjposlimitbuck() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterReg0FieldAdjposlimitbuckMask) >> RegisterReg0FieldAdjposlimitbuckShift)
}

// SetAdjposlimitbuck adjust value to poslimit_buck register
func (r *RegisterReg0Type) SetAdjposlimitbuck(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg0FieldAdjposlimitbuckMask)|(uint32(value)<<RegisterReg0FieldAdjposlimitbuckShift))
}

const (
	RegisterReg0FieldEnlpoverloadsnsShift = 16
	RegisterReg0FieldEnlpoverloadsnsMask  = 0x10000
)

// GetEnlpoverloadsns enable the overload detection in power save mode, if current is larger than the overloading threshold (typical value is 50 mA), DCDC will switch to the run mode automatically
func (r *RegisterReg0Type) GetEnlpoverloadsns() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg0FieldEnlpoverloadsnsMask) != 0
}

// SetEnlpoverloadsns enable the overload detection in power save mode, if current is larger than the overloading threshold (typical value is 50 mA), DCDC will switch to the run mode automatically
func (r *RegisterReg0Type) SetEnlpoverloadsns(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg0FieldEnlpoverloadsnsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg0FieldEnlpoverloadsnsMask)
	}
}

const (
	RegisterReg0FieldPwdhighvoltdetShift = 17
	RegisterReg0FieldPwdhighvoltdetMask  = 0x20000
)

// GetPwdhighvoltdet power down overvoltage detection comparator
func (r *RegisterReg0Type) GetPwdhighvoltdet() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg0FieldPwdhighvoltdetMask) != 0
}

// SetPwdhighvoltdet power down overvoltage detection comparator
func (r *RegisterReg0Type) SetPwdhighvoltdet(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg0FieldPwdhighvoltdetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg0FieldPwdhighvoltdetMask)
	}
}

const (
	RegisterReg0FieldLpoverloadthrshShift = 18
	RegisterReg0FieldLpoverloadthrshMask  = 0xc0000
)

// GetLpoverloadthrsh the threshold of the counting number of charging times during the period that lp_overload_freq_sel sets in power save mode
func (r *RegisterReg0Type) GetLpoverloadthrsh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterReg0FieldLpoverloadthrshMask) >> RegisterReg0FieldLpoverloadthrshShift)
}

// SetLpoverloadthrsh the threshold of the counting number of charging times during the period that lp_overload_freq_sel sets in power save mode
func (r *RegisterReg0Type) SetLpoverloadthrsh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg0FieldLpoverloadthrshMask)|(uint32(value)<<RegisterReg0FieldLpoverloadthrshShift))
}

const (
	RegisterReg0FieldLpoverloadfreqselShift = 20
	RegisterReg0FieldLpoverloadfreqselMask  = 0x100000
)

// GetLpoverloadfreqsel the period of counting the charging times in power save mode 0: eight 32k cycle 1: sixteen 32k cycle
func (r *RegisterReg0Type) GetLpoverloadfreqsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg0FieldLpoverloadfreqselMask) != 0
}

// SetLpoverloadfreqsel the period of counting the charging times in power save mode 0: eight 32k cycle 1: sixteen 32k cycle
func (r *RegisterReg0Type) SetLpoverloadfreqsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg0FieldLpoverloadfreqselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg0FieldLpoverloadfreqselMask)
	}
}

const (
	RegisterReg0FieldLphighhysShift = 21
	RegisterReg0FieldLphighhysMask  = 0x200000
)

// GetLphighhys Adjust hysteretic value in low power from 12.5mV to 25mV
func (r *RegisterReg0Type) GetLphighhys() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg0FieldLphighhysMask) != 0
}

// SetLphighhys Adjust hysteretic value in low power from 12.5mV to 25mV
func (r *RegisterReg0Type) SetLphighhys(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg0FieldLphighhysMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg0FieldLphighhysMask)
	}
}

const (
	RegisterReg0FieldPwdcmpoffsetShift = 26
	RegisterReg0FieldPwdcmpoffsetMask  = 0x4000000
)

// GetPwdcmpoffset power down output range comparator
func (r *RegisterReg0Type) GetPwdcmpoffset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg0FieldPwdcmpoffsetMask) != 0
}

// SetPwdcmpoffset power down output range comparator
func (r *RegisterReg0Type) SetPwdcmpoffset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg0FieldPwdcmpoffsetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg0FieldPwdcmpoffsetMask)
	}
}

const (
	RegisterReg0FieldXtalokdisableShift = 27
	RegisterReg0FieldXtalokdisableMask  = 0x8000000
)

// GetXtalokdisable 1'b1: Disable xtalok detection circuit 1'b0: Enable xtalok detection circuit
func (r *RegisterReg0Type) GetXtalokdisable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg0FieldXtalokdisableMask) != 0
}

// SetXtalokdisable 1'b1: Disable xtalok detection circuit 1'b0: Enable xtalok detection circuit
func (r *RegisterReg0Type) SetXtalokdisable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg0FieldXtalokdisableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg0FieldXtalokdisableMask)
	}
}

const (
	RegisterReg0FieldCurrentalertresetShift = 28
	RegisterReg0FieldCurrentalertresetMask  = 0x10000000
)

// GetCurrentalertreset reset current alert signal
func (r *RegisterReg0Type) GetCurrentalertreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg0FieldCurrentalertresetMask) != 0
}

// SetCurrentalertreset reset current alert signal
func (r *RegisterReg0Type) SetCurrentalertreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg0FieldCurrentalertresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg0FieldCurrentalertresetMask)
	}
}

const (
	RegisterReg0FieldXtal24mokShift = 29
	RegisterReg0FieldXtal24mokMask  = 0x20000000
)

// GetXtal24mok set to 1 to switch internal ring osc to xtal 24M
func (r *RegisterReg0Type) GetXtal24mok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg0FieldXtal24mokMask) != 0
}

// SetXtal24mok set to 1 to switch internal ring osc to xtal 24M
func (r *RegisterReg0Type) SetXtal24mok(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg0FieldXtal24mokMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg0FieldXtal24mokMask)
	}
}

const (
	RegisterReg0FieldStsdcokShift = 31
	RegisterReg0FieldStsdcokMask  = 0x80000000
)

// GetStsdcok Status register to indicate DCDC status. 1'b1: DCDC already settled 1'b0: DCDC is settling
func (r *RegisterReg0Type) GetStsdcok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg0FieldStsdcokMask) != 0
}

// RegisterReg1Type DCDC Register 1
type RegisterReg1Type uint32

func (r *RegisterReg1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterReg1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterReg1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterReg1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterReg1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterReg1FieldRegfbkselShift = 7
	RegisterReg1FieldRegfbkselMask  = 0x180
)

// GetRegfbksel select the feedback point of the internal regulator
func (r *RegisterReg1Type) GetRegfbksel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterReg1FieldRegfbkselMask) >> RegisterReg1FieldRegfbkselShift)
}

// SetRegfbksel select the feedback point of the internal regulator
func (r *RegisterReg1Type) SetRegfbksel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg1FieldRegfbkselMask)|(uint32(value)<<RegisterReg1FieldRegfbkselShift))
}

const (
	RegisterReg1FieldRegrloadswShift = 9
	RegisterReg1FieldRegrloadswMask  = 0x200
)

// GetRegrloadsw control the load resistor of the internal regulator of DCDC, the load resistor is connected as default "1", and need set to "0" to disconnect the load resistor
func (r *RegisterReg1Type) GetRegrloadsw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1FieldRegrloadswMask) != 0
}

// SetRegrloadsw control the load resistor of the internal regulator of DCDC, the load resistor is connected as default "1", and need set to "0" to disconnect the load resistor
func (r *RegisterReg1Type) SetRegrloadsw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg1FieldRegrloadswMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg1FieldRegrloadswMask)
	}
}

const (
	RegisterReg1FieldLpcmpisrcselShift = 12
	RegisterReg1FieldLpcmpisrcselMask  = 0x3000
)

// GetLpcmpisrcsel set the current bias of low power comparator 0x0: 50 nA 0x1: 100 nA 0x2: 200 nA 0x3: 400 nA
func (r *RegisterReg1Type) GetLpcmpisrcsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterReg1FieldLpcmpisrcselMask) >> RegisterReg1FieldLpcmpisrcselShift)
}

// SetLpcmpisrcsel set the current bias of low power comparator 0x0: 50 nA 0x1: 100 nA 0x2: 200 nA 0x3: 400 nA
func (r *RegisterReg1Type) SetLpcmpisrcsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg1FieldLpcmpisrcselMask)|(uint32(value)<<RegisterReg1FieldLpcmpisrcselShift))
}

const (
	RegisterReg1FieldLoopctrlhstthreshShift = 21
	RegisterReg1FieldLoopctrlhstthreshMask  = 0x200000
)

// GetLoopctrlhstthresh increase the threshold detection for common mode analog comparator
func (r *RegisterReg1Type) GetLoopctrlhstthresh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1FieldLoopctrlhstthreshMask) != 0
}

// SetLoopctrlhstthresh increase the threshold detection for common mode analog comparator
func (r *RegisterReg1Type) SetLoopctrlhstthresh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg1FieldLoopctrlhstthreshMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg1FieldLoopctrlhstthreshMask)
	}
}

const (
	RegisterReg1FieldLoopctrlenhystShift = 23
	RegisterReg1FieldLoopctrlenhystMask  = 0x800000
)

// GetLoopctrlenhyst Enable hysteresis in switching converter common mode analog comparators
func (r *RegisterReg1Type) GetLoopctrlenhyst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg1FieldLoopctrlenhystMask) != 0
}

// SetLoopctrlenhyst Enable hysteresis in switching converter common mode analog comparators
func (r *RegisterReg1Type) SetLoopctrlenhyst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg1FieldLoopctrlenhystMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg1FieldLoopctrlenhystMask)
	}
}

const (
	RegisterReg1FieldVbgtrimShift = 24
	RegisterReg1FieldVbgtrimMask  = 0x1f000000
)

// GetVbgtrim trim bandgap voltage
func (r *RegisterReg1Type) GetVbgtrim() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterReg1FieldVbgtrimMask) >> RegisterReg1FieldVbgtrimShift)
}

// SetVbgtrim trim bandgap voltage
func (r *RegisterReg1Type) SetVbgtrim(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg1FieldVbgtrimMask)|(uint32(value)<<RegisterReg1FieldVbgtrimShift))
}

// RegisterReg2Type DCDC Register 2
type RegisterReg2Type uint32

func (r *RegisterReg2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterReg2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterReg2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterReg2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterReg2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterReg2FieldLoopctrldccShift = 0
	RegisterReg2FieldLoopctrldccMask  = 0x3
)

// GetLoopctrldcc Ratio of integral control parameter to proportional control parameter in the switching DC-DC converter, and can be used to optimize efficiency and loop response
func (r *RegisterReg2Type) GetLoopctrldcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterReg2FieldLoopctrldccMask) >> RegisterReg2FieldLoopctrldccShift)
}

// SetLoopctrldcc Ratio of integral control parameter to proportional control parameter in the switching DC-DC converter, and can be used to optimize efficiency and loop response
func (r *RegisterReg2Type) SetLoopctrldcc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg2FieldLoopctrldccMask)|(uint32(value)<<RegisterReg2FieldLoopctrldccShift))
}

const (
	RegisterReg2FieldLoopctrldcrShift = 2
	RegisterReg2FieldLoopctrldcrMask  = 0x3c
)

// GetLoopctrldcr Magnitude of proportional control parameter in the switching DC-DC converter control loop.
func (r *RegisterReg2Type) GetLoopctrldcr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterReg2FieldLoopctrldcrMask) >> RegisterReg2FieldLoopctrldcrShift)
}

// SetLoopctrldcr Magnitude of proportional control parameter in the switching DC-DC converter control loop.
func (r *RegisterReg2Type) SetLoopctrldcr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg2FieldLoopctrldcrMask)|(uint32(value)<<RegisterReg2FieldLoopctrldcrShift))
}

const (
	RegisterReg2FieldLoopctrldcffShift = 6
	RegisterReg2FieldLoopctrldcffMask  = 0x1c0
)

// GetLoopctrldcff Two's complement feed forward step in duty cycle in the switching DC-DC converter
func (r *RegisterReg2Type) GetLoopctrldcff() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterReg2FieldLoopctrldcffMask) >> RegisterReg2FieldLoopctrldcffShift)
}

// SetLoopctrldcff Two's complement feed forward step in duty cycle in the switching DC-DC converter
func (r *RegisterReg2Type) SetLoopctrldcff(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg2FieldLoopctrldcffMask)|(uint32(value)<<RegisterReg2FieldLoopctrldcffShift))
}

const (
	RegisterReg2FieldLoopctrlenrcscaleShift = 9
	RegisterReg2FieldLoopctrlenrcscaleMask  = 0xe00
)

// GetLoopctrlenrcscale Enable analog circuit of DC-DC converter to respond faster under transient load conditions.
func (r *RegisterReg2Type) GetLoopctrlenrcscale() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterReg2FieldLoopctrlenrcscaleMask) >> RegisterReg2FieldLoopctrlenrcscaleShift)
}

// SetLoopctrlenrcscale Enable analog circuit of DC-DC converter to respond faster under transient load conditions.
func (r *RegisterReg2Type) SetLoopctrlenrcscale(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg2FieldLoopctrlenrcscaleMask)|(uint32(value)<<RegisterReg2FieldLoopctrlenrcscaleShift))
}

const (
	RegisterReg2FieldLoopctrlrcscalethrshShift = 12
	RegisterReg2FieldLoopctrlrcscalethrshMask  = 0x1000
)

// GetLoopctrlrcscalethrsh Increase the threshold detection for RC scale circuit.
func (r *RegisterReg2Type) GetLoopctrlrcscalethrsh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg2FieldLoopctrlrcscalethrshMask) != 0
}

// SetLoopctrlrcscalethrsh Increase the threshold detection for RC scale circuit.
func (r *RegisterReg2Type) SetLoopctrlrcscalethrsh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg2FieldLoopctrlrcscalethrshMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg2FieldLoopctrlrcscalethrshMask)
	}
}

const (
	RegisterReg2FieldLoopctrlhystsignShift = 13
	RegisterReg2FieldLoopctrlhystsignMask  = 0x2000
)

// GetLoopctrlhystsign Invert the sign of the hysteresis in DC-DC analog comparators.
func (r *RegisterReg2Type) GetLoopctrlhystsign() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg2FieldLoopctrlhystsignMask) != 0
}

// SetLoopctrlhystsign Invert the sign of the hysteresis in DC-DC analog comparators.
func (r *RegisterReg2Type) SetLoopctrlhystsign(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg2FieldLoopctrlhystsignMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg2FieldLoopctrlhystsignMask)
	}
}

const (
	RegisterReg2FieldDisablepulseskipShift = 27
	RegisterReg2FieldDisablepulseskipMask  = 0x8000000
)

// GetDisablepulseskip Set to "0" : stop charging if the duty cycle is lower than what set by dcdc_neglimit_in
func (r *RegisterReg2Type) GetDisablepulseskip() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg2FieldDisablepulseskipMask) != 0
}

// SetDisablepulseskip Set to "0" : stop charging if the duty cycle is lower than what set by dcdc_neglimit_in
func (r *RegisterReg2Type) SetDisablepulseskip(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg2FieldDisablepulseskipMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg2FieldDisablepulseskipMask)
	}
}

const (
	RegisterReg2FieldDcmsetctrlShift = 28
	RegisterReg2FieldDcmsetctrlMask  = 0x10000000
)

// GetDcmsetctrl Set high to improve the transition from heavy load to light load
func (r *RegisterReg2Type) GetDcmsetctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg2FieldDcmsetctrlMask) != 0
}

// SetDcmsetctrl Set high to improve the transition from heavy load to light load
func (r *RegisterReg2Type) SetDcmsetctrl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg2FieldDcmsetctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg2FieldDcmsetctrlMask)
	}
}

// RegisterReg3Type DCDC Register 3
type RegisterReg3Type uint32

func (r *RegisterReg3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterReg3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterReg3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterReg3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterReg3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterReg3FieldTrgShift = 0
	RegisterReg3FieldTrgMask  = 0x1f
)

// GetTrg Target value of VDD_SOC, 25 mV each step 0x0: 0.8V 0xE: 1.15V 0x1F:1.575V
func (r *RegisterReg3Type) GetTrg() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterReg3FieldTrgMask) >> RegisterReg3FieldTrgShift)
}

// SetTrg Target value of VDD_SOC, 25 mV each step 0x0: 0.8V 0xE: 1.15V 0x1F:1.575V
func (r *RegisterReg3Type) SetTrg(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg3FieldTrgMask)|(uint32(value)<<RegisterReg3FieldTrgShift))
}

const (
	RegisterReg3FieldTargetlpShift = 8
	RegisterReg3FieldTargetlpMask  = 0x700
)

// GetTargetlp Target value of standby (low power) mode 0x0: 0
func (r *RegisterReg3Type) GetTargetlp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterReg3FieldTargetlpMask) >> RegisterReg3FieldTargetlpShift)
}

// SetTargetlp Target value of standby (low power) mode 0x0: 0
func (r *RegisterReg3Type) SetTargetlp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterReg3FieldTargetlpMask)|(uint32(value)<<RegisterReg3FieldTargetlpShift))
}

const (
	RegisterReg3FieldMinpwrdchalfclkShift = 24
	RegisterReg3FieldMinpwrdchalfclkMask  = 0x1000000
)

// GetMinpwrdchalfclk Set DCDC clock to half freqeuncy for continuous mode
func (r *RegisterReg3Type) GetMinpwrdchalfclk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg3FieldMinpwrdchalfclkMask) != 0
}

// SetMinpwrdchalfclk Set DCDC clock to half freqeuncy for continuous mode
func (r *RegisterReg3Type) SetMinpwrdchalfclk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg3FieldMinpwrdchalfclkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg3FieldMinpwrdchalfclkMask)
	}
}

const (
	RegisterReg3FieldMiscdelaytimingShift = 27
	RegisterReg3FieldMiscdelaytimingMask  = 0x8000000
)

// GetMiscdelaytiming Ajust delay to reduce ground noise
func (r *RegisterReg3Type) GetMiscdelaytiming() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg3FieldMiscdelaytimingMask) != 0
}

// SetMiscdelaytiming Ajust delay to reduce ground noise
func (r *RegisterReg3Type) SetMiscdelaytiming(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg3FieldMiscdelaytimingMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg3FieldMiscdelaytimingMask)
	}
}

const (
	RegisterReg3FieldMiscdisablefetlogicShift = 28
	RegisterReg3FieldMiscdisablefetlogicMask  = 0x10000000
)

// GetMiscdisablefetlogic Reserved
func (r *RegisterReg3Type) GetMiscdisablefetlogic() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg3FieldMiscdisablefetlogicMask) != 0
}

// SetMiscdisablefetlogic Reserved
func (r *RegisterReg3Type) SetMiscdisablefetlogic(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg3FieldMiscdisablefetlogicMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg3FieldMiscdisablefetlogicMask)
	}
}

const (
	RegisterReg3FieldDisablestepShift = 30
	RegisterReg3FieldDisablestepMask  = 0x40000000
)

// GetDisablestep Disable stepping for the output VDD_SOC of DCDC
func (r *RegisterReg3Type) GetDisablestep() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReg3FieldDisablestepMask) != 0
}

// SetDisablestep Disable stepping for the output VDD_SOC of DCDC
func (r *RegisterReg3Type) SetDisablestep(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterReg3FieldDisablestepMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterReg3FieldDisablestepMask)
	}
}
