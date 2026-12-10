//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package apb_saradc

import (
	"unsafe"
	"volatile"
)

var (
	ApbSaradc = (*_apbSaradc)(unsafe.Pointer(uintptr(0x60040000)))
)

type _apbSaradc struct {
	Ctrl                 RegisterCtrlType
	Ctrl2                RegisterCtrl2Type
	Filterctrl1          RegisterFilterctrl1Type
	Fsmwait              RegisterFsmwaitType
	Sar1status           RegisterSar1statusType
	Sar2status           RegisterSar2statusType
	Sar1patttab1         RegisterSar1patttab1Type
	Sar1patttab2         RegisterSar1patttab2Type
	Sar1patttab3         RegisterSar1patttab3Type
	Sar1patttab4         RegisterSar1patttab4Type
	Sar2patttab1         RegisterSar2patttab1Type
	Sar2patttab2         RegisterSar2patttab2Type
	Sar2patttab3         RegisterSar2patttab3Type
	Sar2patttab4         RegisterSar2patttab4Type
	Arbctrl              RegisterArbctrlType
	Filterctrl0          RegisterFilterctrl0Type
	Apbsaradc1datastatus RegisterApbsaradc1datastatusType
	Thres0ctrl           RegisterThres0ctrlType
	Thres1ctrl           RegisterThres1ctrlType
	_                    [12]byte
	Thresctrl            RegisterThresctrlType
	Intena               RegisterIntenaType
	Intraw               RegisterIntrawType
	Intst                RegisterIntstType
	Intclr               RegisterIntclrType
	Dmaconf              RegisterDmaconfType
	Clkmconf             RegisterClkmconfType
	_                    [4]byte
	Apbsaradc2datastatus RegisterApbsaradc2datastatusType
	_                    [896]byte
	Apbctrldate          RegisterApbctrldateType
}

// RegisterCtrlType configure apb saradc controller
type RegisterCtrlType uint32

func (r *RegisterCtrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrlFieldSaradcstartforceShift = 0
	RegisterCtrlFieldSaradcstartforceMask  = 0x1
)

// GetSaradcstartforce enable start saradc by sw
func (r *RegisterCtrlType) GetSaradcstartforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSaradcstartforceMask) != 0
}

// SetSaradcstartforce enable start saradc by sw
func (r *RegisterCtrlType) SetSaradcstartforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldSaradcstartforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSaradcstartforceMask)
	}
}

const (
	RegisterCtrlFieldSaradcstartShift = 1
	RegisterCtrlFieldSaradcstartMask  = 0x2
)

// GetSaradcstart start saradc by sw
func (r *RegisterCtrlType) GetSaradcstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSaradcstartMask) != 0
}

// SetSaradcstart start saradc by sw
func (r *RegisterCtrlType) SetSaradcstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldSaradcstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSaradcstartMask)
	}
}

const (
	RegisterCtrlFieldSaradcworkmodeShift = 3
	RegisterCtrlFieldSaradcworkmodeMask  = 0x18
)

// GetSaradcworkmode 0: single mode, 1: double mode, 2: alternate mode
func (r *RegisterCtrlType) GetSaradcworkmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSaradcworkmodeMask) >> RegisterCtrlFieldSaradcworkmodeShift)
}

// SetSaradcworkmode 0: single mode, 1: double mode, 2: alternate mode
func (r *RegisterCtrlType) SetSaradcworkmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSaradcworkmodeMask)|(uint32(value)<<RegisterCtrlFieldSaradcworkmodeShift))
}

const (
	RegisterCtrlFieldSaradcsarselShift = 5
	RegisterCtrlFieldSaradcsarselMask  = 0x20
)

// GetSaradcsarsel 0: SAR1, 1: SAR2, only work for single SAR mode
func (r *RegisterCtrlType) GetSaradcsarsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSaradcsarselMask) != 0
}

// SetSaradcsarsel 0: SAR1, 1: SAR2, only work for single SAR mode
func (r *RegisterCtrlType) SetSaradcsarsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldSaradcsarselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSaradcsarselMask)
	}
}

const (
	RegisterCtrlFieldSaradcsarclkgatedShift = 6
	RegisterCtrlFieldSaradcsarclkgatedMask  = 0x40
)

// GetSaradcsarclkgated enable SAR CLK gate when saradc idle
func (r *RegisterCtrlType) GetSaradcsarclkgated() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSaradcsarclkgatedMask) != 0
}

// SetSaradcsarclkgated enable SAR CLK gate when saradc idle
func (r *RegisterCtrlType) SetSaradcsarclkgated(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldSaradcsarclkgatedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSaradcsarclkgatedMask)
	}
}

const (
	RegisterCtrlFieldSaradcsarclkdivShift = 7
	RegisterCtrlFieldSaradcsarclkdivMask  = 0x7f80
)

// GetSaradcsarclkdiv SAR clock divider
func (r *RegisterCtrlType) GetSaradcsarclkdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSaradcsarclkdivMask) >> RegisterCtrlFieldSaradcsarclkdivShift)
}

// SetSaradcsarclkdiv SAR clock divider
func (r *RegisterCtrlType) SetSaradcsarclkdiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSaradcsarclkdivMask)|(uint32(value)<<RegisterCtrlFieldSaradcsarclkdivShift))
}

const (
	RegisterCtrlFieldSaradcsar1pattlenShift = 15
	RegisterCtrlFieldSaradcsar1pattlenMask  = 0x78000
)

// GetSaradcsar1pattlen 0 ~ 15 means length 1 ~ 16
func (r *RegisterCtrlType) GetSaradcsar1pattlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSaradcsar1pattlenMask) >> RegisterCtrlFieldSaradcsar1pattlenShift)
}

// SetSaradcsar1pattlen 0 ~ 15 means length 1 ~ 16
func (r *RegisterCtrlType) SetSaradcsar1pattlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSaradcsar1pattlenMask)|(uint32(value)<<RegisterCtrlFieldSaradcsar1pattlenShift))
}

const (
	RegisterCtrlFieldSaradcsar2pattlenShift = 19
	RegisterCtrlFieldSaradcsar2pattlenMask  = 0x780000
)

// GetSaradcsar2pattlen 0 ~ 15 means length 1 ~ 16
func (r *RegisterCtrlType) GetSaradcsar2pattlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSaradcsar2pattlenMask) >> RegisterCtrlFieldSaradcsar2pattlenShift)
}

// SetSaradcsar2pattlen 0 ~ 15 means length 1 ~ 16
func (r *RegisterCtrlType) SetSaradcsar2pattlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSaradcsar2pattlenMask)|(uint32(value)<<RegisterCtrlFieldSaradcsar2pattlenShift))
}

const (
	RegisterCtrlFieldSaradcsar1pattpclearShift = 23
	RegisterCtrlFieldSaradcsar1pattpclearMask  = 0x800000
)

// GetSaradcsar1pattpclear clear the pointer of pattern table for DIG ADC1 CTRL
func (r *RegisterCtrlType) GetSaradcsar1pattpclear() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSaradcsar1pattpclearMask) != 0
}

// SetSaradcsar1pattpclear clear the pointer of pattern table for DIG ADC1 CTRL
func (r *RegisterCtrlType) SetSaradcsar1pattpclear(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldSaradcsar1pattpclearMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSaradcsar1pattpclearMask)
	}
}

const (
	RegisterCtrlFieldSaradcsar2pattpclearShift = 24
	RegisterCtrlFieldSaradcsar2pattpclearMask  = 0x1000000
)

// GetSaradcsar2pattpclear clear the pointer of pattern table for DIG ADC2 CTRL
func (r *RegisterCtrlType) GetSaradcsar2pattpclear() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSaradcsar2pattpclearMask) != 0
}

// SetSaradcsar2pattpclear clear the pointer of pattern table for DIG ADC2 CTRL
func (r *RegisterCtrlType) SetSaradcsar2pattpclear(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldSaradcsar2pattpclearMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSaradcsar2pattpclearMask)
	}
}

const (
	RegisterCtrlFieldSaradcdatasarselShift = 25
	RegisterCtrlFieldSaradcdatasarselMask  = 0x2000000
)

// GetSaradcdatasarsel 1: sar_sel will be coded by the MSB of the 16-bit output data, in this case the resolution should not be larger than 11 bits.
func (r *RegisterCtrlType) GetSaradcdatasarsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSaradcdatasarselMask) != 0
}

// SetSaradcdatasarsel 1: sar_sel will be coded by the MSB of the 16-bit output data, in this case the resolution should not be larger than 11 bits.
func (r *RegisterCtrlType) SetSaradcdatasarsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldSaradcdatasarselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSaradcdatasarselMask)
	}
}

const (
	RegisterCtrlFieldSaradcdatatoi2sShift = 26
	RegisterCtrlFieldSaradcdatatoi2sMask  = 0x4000000
)

// GetSaradcdatatoi2s 1: I2S input data is from SAR ADC (for DMA), 0: I2S input data is from GPIO matrix
func (r *RegisterCtrlType) GetSaradcdatatoi2s() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSaradcdatatoi2sMask) != 0
}

// SetSaradcdatatoi2s 1: I2S input data is from SAR ADC (for DMA), 0: I2S input data is from GPIO matrix
func (r *RegisterCtrlType) SetSaradcdatatoi2s(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldSaradcdatatoi2sMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSaradcdatatoi2sMask)
	}
}

const (
	RegisterCtrlFieldSaradcxpdsarforceShift = 27
	RegisterCtrlFieldSaradcxpdsarforceMask  = 0x18000000
)

// GetSaradcxpdsarforce force option to xpd sar blocks
func (r *RegisterCtrlType) GetSaradcxpdsarforce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSaradcxpdsarforceMask) >> RegisterCtrlFieldSaradcxpdsarforceShift)
}

// SetSaradcxpdsarforce force option to xpd sar blocks
func (r *RegisterCtrlType) SetSaradcxpdsarforce(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSaradcxpdsarforceMask)|(uint32(value)<<RegisterCtrlFieldSaradcxpdsarforceShift))
}

const (
	RegisterCtrlFieldSaradcwaitarbcycleShift = 30
	RegisterCtrlFieldSaradcwaitarbcycleMask  = 0xc0000000
)

// GetSaradcwaitarbcycle wait arbit signal stable after sar_done
func (r *RegisterCtrlType) GetSaradcwaitarbcycle() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSaradcwaitarbcycleMask) >> RegisterCtrlFieldSaradcwaitarbcycleShift)
}

// SetSaradcwaitarbcycle wait arbit signal stable after sar_done
func (r *RegisterCtrlType) SetSaradcwaitarbcycle(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSaradcwaitarbcycleMask)|(uint32(value)<<RegisterCtrlFieldSaradcwaitarbcycleShift))
}

// RegisterCtrl2Type configure apb saradc controller
type RegisterCtrl2Type uint32

func (r *RegisterCtrl2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrl2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrl2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrl2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrl2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrl2FieldSaradcmeasnumlimitShift = 0
	RegisterCtrl2FieldSaradcmeasnumlimitMask  = 0x1
)

// GetSaradcmeasnumlimit enable apb saradc limit the sample num
func (r *RegisterCtrl2Type) GetSaradcmeasnumlimit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldSaradcmeasnumlimitMask) != 0
}

// SetSaradcmeasnumlimit enable apb saradc limit the sample num
func (r *RegisterCtrl2Type) SetSaradcmeasnumlimit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl2FieldSaradcmeasnumlimitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldSaradcmeasnumlimitMask)
	}
}

const (
	RegisterCtrl2FieldSaradcmaxmeasnumShift = 1
	RegisterCtrl2FieldSaradcmaxmeasnumMask  = 0x1fe
)

// GetSaradcmaxmeasnum max conversion number
func (r *RegisterCtrl2Type) GetSaradcmaxmeasnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldSaradcmaxmeasnumMask) >> RegisterCtrl2FieldSaradcmaxmeasnumShift)
}

// SetSaradcmaxmeasnum max conversion number
func (r *RegisterCtrl2Type) SetSaradcmaxmeasnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldSaradcmaxmeasnumMask)|(uint32(value)<<RegisterCtrl2FieldSaradcmaxmeasnumShift))
}

const (
	RegisterCtrl2FieldSaradcsar1invShift = 9
	RegisterCtrl2FieldSaradcsar1invMask  = 0x200
)

// GetSaradcsar1inv 1: data to DIG ADC1 CTRL is inverted, otherwise not
func (r *RegisterCtrl2Type) GetSaradcsar1inv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldSaradcsar1invMask) != 0
}

// SetSaradcsar1inv 1: data to DIG ADC1 CTRL is inverted, otherwise not
func (r *RegisterCtrl2Type) SetSaradcsar1inv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl2FieldSaradcsar1invMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldSaradcsar1invMask)
	}
}

const (
	RegisterCtrl2FieldSaradcsar2invShift = 10
	RegisterCtrl2FieldSaradcsar2invMask  = 0x400
)

// GetSaradcsar2inv 1: data to DIG ADC2 CTRL is inverted, otherwise not
func (r *RegisterCtrl2Type) GetSaradcsar2inv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldSaradcsar2invMask) != 0
}

// SetSaradcsar2inv 1: data to DIG ADC2 CTRL is inverted, otherwise not
func (r *RegisterCtrl2Type) SetSaradcsar2inv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl2FieldSaradcsar2invMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldSaradcsar2invMask)
	}
}

const (
	RegisterCtrl2FieldSaradctimerselShift = 11
	RegisterCtrl2FieldSaradctimerselMask  = 0x800
)

// GetSaradctimersel 1: select saradc timer 0: i2s_ws trigger
func (r *RegisterCtrl2Type) GetSaradctimersel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldSaradctimerselMask) != 0
}

// SetSaradctimersel 1: select saradc timer 0: i2s_ws trigger
func (r *RegisterCtrl2Type) SetSaradctimersel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl2FieldSaradctimerselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldSaradctimerselMask)
	}
}

const (
	RegisterCtrl2FieldSaradctimertargetShift = 12
	RegisterCtrl2FieldSaradctimertargetMask  = 0xfff000
)

// GetSaradctimertarget to set saradc timer target
func (r *RegisterCtrl2Type) GetSaradctimertarget() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldSaradctimertargetMask) >> RegisterCtrl2FieldSaradctimertargetShift)
}

// SetSaradctimertarget to set saradc timer target
func (r *RegisterCtrl2Type) SetSaradctimertarget(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldSaradctimertargetMask)|(uint32(value)<<RegisterCtrl2FieldSaradctimertargetShift))
}

const (
	RegisterCtrl2FieldSaradctimerenShift = 24
	RegisterCtrl2FieldSaradctimerenMask  = 0x1000000
)

// GetSaradctimeren to enable saradc timer trigger
func (r *RegisterCtrl2Type) GetSaradctimeren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldSaradctimerenMask) != 0
}

// SetSaradctimeren to enable saradc timer trigger
func (r *RegisterCtrl2Type) SetSaradctimeren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl2FieldSaradctimerenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldSaradctimerenMask)
	}
}

// RegisterFilterctrl1Type configure saradc filter
type RegisterFilterctrl1Type uint32

func (r *RegisterFilterctrl1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFilterctrl1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFilterctrl1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFilterctrl1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFilterctrl1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFilterctrl1FieldFilterfactor1Shift = 26
	RegisterFilterctrl1FieldFilterfactor1Mask  = 0x1c000000
)

// GetFilterfactor1 apb saradc factor1
func (r *RegisterFilterctrl1Type) GetFilterfactor1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFilterctrl1FieldFilterfactor1Mask) >> RegisterFilterctrl1FieldFilterfactor1Shift)
}

// SetFilterfactor1 apb saradc factor1
func (r *RegisterFilterctrl1Type) SetFilterfactor1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFilterctrl1FieldFilterfactor1Mask)|(uint32(value)<<RegisterFilterctrl1FieldFilterfactor1Shift))
}

const (
	RegisterFilterctrl1FieldFilterfactor0Shift = 29
	RegisterFilterctrl1FieldFilterfactor0Mask  = 0xe0000000
)

// GetFilterfactor0 apb saradc factor0
func (r *RegisterFilterctrl1Type) GetFilterfactor0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFilterctrl1FieldFilterfactor0Mask) >> RegisterFilterctrl1FieldFilterfactor0Shift)
}

// SetFilterfactor0 apb saradc factor0
func (r *RegisterFilterctrl1Type) SetFilterfactor0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFilterctrl1FieldFilterfactor0Mask)|(uint32(value)<<RegisterFilterctrl1FieldFilterfactor0Shift))
}

// RegisterFsmwaitType configure apb saradc fsm
type RegisterFsmwaitType uint32

func (r *RegisterFsmwaitType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFsmwaitType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFsmwaitType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFsmwaitType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFsmwaitType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFsmwaitFieldSaradcxpdwaitShift = 0
	RegisterFsmwaitFieldSaradcxpdwaitMask  = 0xff
)

// GetSaradcxpdwait the cycle which saradc controller in xpd state
func (r *RegisterFsmwaitType) GetSaradcxpdwait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFsmwaitFieldSaradcxpdwaitMask) >> RegisterFsmwaitFieldSaradcxpdwaitShift)
}

// SetSaradcxpdwait the cycle which saradc controller in xpd state
func (r *RegisterFsmwaitType) SetSaradcxpdwait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFsmwaitFieldSaradcxpdwaitMask)|(uint32(value)<<RegisterFsmwaitFieldSaradcxpdwaitShift))
}

const (
	RegisterFsmwaitFieldSaradcrstbwaitShift = 8
	RegisterFsmwaitFieldSaradcrstbwaitMask  = 0xff00
)

// GetSaradcrstbwait the cycle which saradc controller in rst state
func (r *RegisterFsmwaitType) GetSaradcrstbwait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFsmwaitFieldSaradcrstbwaitMask) >> RegisterFsmwaitFieldSaradcrstbwaitShift)
}

// SetSaradcrstbwait the cycle which saradc controller in rst state
func (r *RegisterFsmwaitType) SetSaradcrstbwait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFsmwaitFieldSaradcrstbwaitMask)|(uint32(value)<<RegisterFsmwaitFieldSaradcrstbwaitShift))
}

const (
	RegisterFsmwaitFieldSaradcstandbywaitShift = 16
	RegisterFsmwaitFieldSaradcstandbywaitMask  = 0xff0000
)

// GetSaradcstandbywait the cycle which saradc controller in standby state
func (r *RegisterFsmwaitType) GetSaradcstandbywait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFsmwaitFieldSaradcstandbywaitMask) >> RegisterFsmwaitFieldSaradcstandbywaitShift)
}

// SetSaradcstandbywait the cycle which saradc controller in standby state
func (r *RegisterFsmwaitType) SetSaradcstandbywait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFsmwaitFieldSaradcstandbywaitMask)|(uint32(value)<<RegisterFsmwaitFieldSaradcstandbywaitShift))
}

// RegisterSar1statusType saradc1 status for debug
type RegisterSar1statusType uint32

func (r *RegisterSar1statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSar1statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSar1statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSar1statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSar1statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSar1statusFieldSaradcsar1statusShift = 0
	RegisterSar1statusFieldSaradcsar1statusMask  = 0xffffffff
)

// GetSaradcsar1status saradc1 status
func (r *RegisterSar1statusType) GetSaradcsar1status() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSar1statusFieldSaradcsar1statusMask) >> RegisterSar1statusFieldSaradcsar1statusShift)
}

// RegisterSar2statusType saradc2 status for debug
type RegisterSar2statusType uint32

func (r *RegisterSar2statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSar2statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSar2statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSar2statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSar2statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSar2statusFieldSaradcsar2statusShift = 0
	RegisterSar2statusFieldSaradcsar2statusMask  = 0xffffffff
)

// GetSaradcsar2status saradc2 status
func (r *RegisterSar2statusType) GetSaradcsar2status() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSar2statusFieldSaradcsar2statusMask) >> RegisterSar2statusFieldSaradcsar2statusShift)
}

// RegisterSar1patttab1Type configure apb saradc pattern table
type RegisterSar1patttab1Type uint32

func (r *RegisterSar1patttab1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSar1patttab1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSar1patttab1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSar1patttab1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSar1patttab1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSar1patttab1FieldSaradcsar1patttab1Shift = 0
	RegisterSar1patttab1FieldSaradcsar1patttab1Mask  = 0xffffff
)

// GetSaradcsar1patttab1 item 0 ~ 3 for pattern table 1 (each item 6bit)
func (r *RegisterSar1patttab1Type) GetSaradcsar1patttab1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSar1patttab1FieldSaradcsar1patttab1Mask) >> RegisterSar1patttab1FieldSaradcsar1patttab1Shift)
}

// SetSaradcsar1patttab1 item 0 ~ 3 for pattern table 1 (each item 6bit)
func (r *RegisterSar1patttab1Type) SetSaradcsar1patttab1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSar1patttab1FieldSaradcsar1patttab1Mask)|(uint32(value)<<RegisterSar1patttab1FieldSaradcsar1patttab1Shift))
}

// RegisterSar1patttab2Type configure apb saradc pattern table
type RegisterSar1patttab2Type uint32

func (r *RegisterSar1patttab2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSar1patttab2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSar1patttab2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSar1patttab2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSar1patttab2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSar1patttab2FieldSaradcsar1patttab2Shift = 0
	RegisterSar1patttab2FieldSaradcsar1patttab2Mask  = 0xffffff
)

// GetSaradcsar1patttab2 Item 4 ~ 7 for pattern table 1 (each item 6bit)
func (r *RegisterSar1patttab2Type) GetSaradcsar1patttab2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSar1patttab2FieldSaradcsar1patttab2Mask) >> RegisterSar1patttab2FieldSaradcsar1patttab2Shift)
}

// SetSaradcsar1patttab2 Item 4 ~ 7 for pattern table 1 (each item 6bit)
func (r *RegisterSar1patttab2Type) SetSaradcsar1patttab2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSar1patttab2FieldSaradcsar1patttab2Mask)|(uint32(value)<<RegisterSar1patttab2FieldSaradcsar1patttab2Shift))
}

// RegisterSar1patttab3Type configure apb saradc pattern table
type RegisterSar1patttab3Type uint32

func (r *RegisterSar1patttab3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSar1patttab3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSar1patttab3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSar1patttab3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSar1patttab3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSar1patttab3FieldSaradcsar1patttab3Shift = 0
	RegisterSar1patttab3FieldSaradcsar1patttab3Mask  = 0xffffff
)

// GetSaradcsar1patttab3 Item 8 ~ 11 for pattern table 1 (each item 6bit)
func (r *RegisterSar1patttab3Type) GetSaradcsar1patttab3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSar1patttab3FieldSaradcsar1patttab3Mask) >> RegisterSar1patttab3FieldSaradcsar1patttab3Shift)
}

// SetSaradcsar1patttab3 Item 8 ~ 11 for pattern table 1 (each item 6bit)
func (r *RegisterSar1patttab3Type) SetSaradcsar1patttab3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSar1patttab3FieldSaradcsar1patttab3Mask)|(uint32(value)<<RegisterSar1patttab3FieldSaradcsar1patttab3Shift))
}

// RegisterSar1patttab4Type configure apb saradc pattern table
type RegisterSar1patttab4Type uint32

func (r *RegisterSar1patttab4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSar1patttab4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSar1patttab4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSar1patttab4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSar1patttab4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSar1patttab4FieldSaradcsar1patttab4Shift = 0
	RegisterSar1patttab4FieldSaradcsar1patttab4Mask  = 0xffffff
)

// GetSaradcsar1patttab4 Item 12 ~ 15 for pattern table 1 (each item 6bit)
func (r *RegisterSar1patttab4Type) GetSaradcsar1patttab4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSar1patttab4FieldSaradcsar1patttab4Mask) >> RegisterSar1patttab4FieldSaradcsar1patttab4Shift)
}

// SetSaradcsar1patttab4 Item 12 ~ 15 for pattern table 1 (each item 6bit)
func (r *RegisterSar1patttab4Type) SetSaradcsar1patttab4(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSar1patttab4FieldSaradcsar1patttab4Mask)|(uint32(value)<<RegisterSar1patttab4FieldSaradcsar1patttab4Shift))
}

// RegisterSar2patttab1Type configure apb saradc pattern table
type RegisterSar2patttab1Type uint32

func (r *RegisterSar2patttab1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSar2patttab1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSar2patttab1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSar2patttab1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSar2patttab1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSar2patttab1FieldSaradcsar2patttab1Shift = 0
	RegisterSar2patttab1FieldSaradcsar2patttab1Mask  = 0xffffff
)

// GetSaradcsar2patttab1 item 0 ~ 3 for pattern table 2 (each item 6bit)
func (r *RegisterSar2patttab1Type) GetSaradcsar2patttab1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSar2patttab1FieldSaradcsar2patttab1Mask) >> RegisterSar2patttab1FieldSaradcsar2patttab1Shift)
}

// SetSaradcsar2patttab1 item 0 ~ 3 for pattern table 2 (each item 6bit)
func (r *RegisterSar2patttab1Type) SetSaradcsar2patttab1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSar2patttab1FieldSaradcsar2patttab1Mask)|(uint32(value)<<RegisterSar2patttab1FieldSaradcsar2patttab1Shift))
}

// RegisterSar2patttab2Type configure apb saradc pattern table
type RegisterSar2patttab2Type uint32

func (r *RegisterSar2patttab2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSar2patttab2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSar2patttab2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSar2patttab2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSar2patttab2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSar2patttab2FieldSaradcsar2patttab2Shift = 0
	RegisterSar2patttab2FieldSaradcsar2patttab2Mask  = 0xffffff
)

// GetSaradcsar2patttab2 Item 4 ~ 7 for pattern table 2 (each item 6bit)
func (r *RegisterSar2patttab2Type) GetSaradcsar2patttab2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSar2patttab2FieldSaradcsar2patttab2Mask) >> RegisterSar2patttab2FieldSaradcsar2patttab2Shift)
}

// SetSaradcsar2patttab2 Item 4 ~ 7 for pattern table 2 (each item 6bit)
func (r *RegisterSar2patttab2Type) SetSaradcsar2patttab2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSar2patttab2FieldSaradcsar2patttab2Mask)|(uint32(value)<<RegisterSar2patttab2FieldSaradcsar2patttab2Shift))
}

// RegisterSar2patttab3Type configure apb saradc pattern table
type RegisterSar2patttab3Type uint32

func (r *RegisterSar2patttab3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSar2patttab3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSar2patttab3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSar2patttab3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSar2patttab3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSar2patttab3FieldSaradcsar2patttab3Shift = 0
	RegisterSar2patttab3FieldSaradcsar2patttab3Mask  = 0xffffff
)

// GetSaradcsar2patttab3 Item 8 ~ 11 for pattern table 2 (each item 6bit)
func (r *RegisterSar2patttab3Type) GetSaradcsar2patttab3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSar2patttab3FieldSaradcsar2patttab3Mask) >> RegisterSar2patttab3FieldSaradcsar2patttab3Shift)
}

// SetSaradcsar2patttab3 Item 8 ~ 11 for pattern table 2 (each item 6bit)
func (r *RegisterSar2patttab3Type) SetSaradcsar2patttab3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSar2patttab3FieldSaradcsar2patttab3Mask)|(uint32(value)<<RegisterSar2patttab3FieldSaradcsar2patttab3Shift))
}

// RegisterSar2patttab4Type configure apb saradc pattern table
type RegisterSar2patttab4Type uint32

func (r *RegisterSar2patttab4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSar2patttab4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSar2patttab4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSar2patttab4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSar2patttab4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSar2patttab4FieldSaradcsar2patttab4Shift = 0
	RegisterSar2patttab4FieldSaradcsar2patttab4Mask  = 0xffffff
)

// GetSaradcsar2patttab4 Item 12 ~ 15 for pattern table 2 (each item 6bit)
func (r *RegisterSar2patttab4Type) GetSaradcsar2patttab4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSar2patttab4FieldSaradcsar2patttab4Mask) >> RegisterSar2patttab4FieldSaradcsar2patttab4Shift)
}

// SetSaradcsar2patttab4 Item 12 ~ 15 for pattern table 2 (each item 6bit)
func (r *RegisterSar2patttab4Type) SetSaradcsar2patttab4(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSar2patttab4FieldSaradcsar2patttab4Mask)|(uint32(value)<<RegisterSar2patttab4FieldSaradcsar2patttab4Shift))
}

// RegisterArbctrlType configure apb saradc arbit
type RegisterArbctrlType uint32

func (r *RegisterArbctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterArbctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterArbctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterArbctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterArbctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterArbctrlFieldAdcarbapbforceShift = 2
	RegisterArbctrlFieldAdcarbapbforceMask  = 0x4
)

// GetAdcarbapbforce adc2 arbiter force to enableapb controller
func (r *RegisterArbctrlType) GetAdcarbapbforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterArbctrlFieldAdcarbapbforceMask) != 0
}

// SetAdcarbapbforce adc2 arbiter force to enableapb controller
func (r *RegisterArbctrlType) SetAdcarbapbforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterArbctrlFieldAdcarbapbforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterArbctrlFieldAdcarbapbforceMask)
	}
}

const (
	RegisterArbctrlFieldAdcarbrtcforceShift = 3
	RegisterArbctrlFieldAdcarbrtcforceMask  = 0x8
)

// GetAdcarbrtcforce adc2 arbiter force to enable rtc controller
func (r *RegisterArbctrlType) GetAdcarbrtcforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterArbctrlFieldAdcarbrtcforceMask) != 0
}

// SetAdcarbrtcforce adc2 arbiter force to enable rtc controller
func (r *RegisterArbctrlType) SetAdcarbrtcforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterArbctrlFieldAdcarbrtcforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterArbctrlFieldAdcarbrtcforceMask)
	}
}

const (
	RegisterArbctrlFieldAdcarbwififorceShift = 4
	RegisterArbctrlFieldAdcarbwififorceMask  = 0x10
)

// GetAdcarbwififorce adc2 arbiter force to enable wifi controller
func (r *RegisterArbctrlType) GetAdcarbwififorce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterArbctrlFieldAdcarbwififorceMask) != 0
}

// SetAdcarbwififorce adc2 arbiter force to enable wifi controller
func (r *RegisterArbctrlType) SetAdcarbwififorce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterArbctrlFieldAdcarbwififorceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterArbctrlFieldAdcarbwififorceMask)
	}
}

const (
	RegisterArbctrlFieldAdcarbgrantforceShift = 5
	RegisterArbctrlFieldAdcarbgrantforceMask  = 0x20
)

// GetAdcarbgrantforce adc2 arbiter force grant
func (r *RegisterArbctrlType) GetAdcarbgrantforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterArbctrlFieldAdcarbgrantforceMask) != 0
}

// SetAdcarbgrantforce adc2 arbiter force grant
func (r *RegisterArbctrlType) SetAdcarbgrantforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterArbctrlFieldAdcarbgrantforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterArbctrlFieldAdcarbgrantforceMask)
	}
}

const (
	RegisterArbctrlFieldAdcarbapbpriorityShift = 6
	RegisterArbctrlFieldAdcarbapbpriorityMask  = 0xc0
)

// GetAdcarbapbpriority Set adc2 arbiterapb priority
func (r *RegisterArbctrlType) GetAdcarbapbpriority() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterArbctrlFieldAdcarbapbpriorityMask) >> RegisterArbctrlFieldAdcarbapbpriorityShift)
}

// SetAdcarbapbpriority Set adc2 arbiterapb priority
func (r *RegisterArbctrlType) SetAdcarbapbpriority(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterArbctrlFieldAdcarbapbpriorityMask)|(uint32(value)<<RegisterArbctrlFieldAdcarbapbpriorityShift))
}

const (
	RegisterArbctrlFieldAdcarbrtcpriorityShift = 8
	RegisterArbctrlFieldAdcarbrtcpriorityMask  = 0x300
)

// GetAdcarbrtcpriority Set adc2 arbiter rtc priority
func (r *RegisterArbctrlType) GetAdcarbrtcpriority() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterArbctrlFieldAdcarbrtcpriorityMask) >> RegisterArbctrlFieldAdcarbrtcpriorityShift)
}

// SetAdcarbrtcpriority Set adc2 arbiter rtc priority
func (r *RegisterArbctrlType) SetAdcarbrtcpriority(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterArbctrlFieldAdcarbrtcpriorityMask)|(uint32(value)<<RegisterArbctrlFieldAdcarbrtcpriorityShift))
}

const (
	RegisterArbctrlFieldAdcarbwifipriorityShift = 10
	RegisterArbctrlFieldAdcarbwifipriorityMask  = 0xc00
)

// GetAdcarbwifipriority Set adc2 arbiter wifi priority
func (r *RegisterArbctrlType) GetAdcarbwifipriority() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterArbctrlFieldAdcarbwifipriorityMask) >> RegisterArbctrlFieldAdcarbwifipriorityShift)
}

// SetAdcarbwifipriority Set adc2 arbiter wifi priority
func (r *RegisterArbctrlType) SetAdcarbwifipriority(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterArbctrlFieldAdcarbwifipriorityMask)|(uint32(value)<<RegisterArbctrlFieldAdcarbwifipriorityShift))
}

const (
	RegisterArbctrlFieldAdcarbfixpriorityShift = 12
	RegisterArbctrlFieldAdcarbfixpriorityMask  = 0x1000
)

// GetAdcarbfixpriority adc2 arbiter uses fixed priority
func (r *RegisterArbctrlType) GetAdcarbfixpriority() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterArbctrlFieldAdcarbfixpriorityMask) != 0
}

// SetAdcarbfixpriority adc2 arbiter uses fixed priority
func (r *RegisterArbctrlType) SetAdcarbfixpriority(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterArbctrlFieldAdcarbfixpriorityMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterArbctrlFieldAdcarbfixpriorityMask)
	}
}

// RegisterFilterctrl0Type configure apb saradc arbit
type RegisterFilterctrl0Type uint32

func (r *RegisterFilterctrl0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFilterctrl0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFilterctrl0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFilterctrl0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFilterctrl0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFilterctrl0FieldFilterchannel1Shift = 14
	RegisterFilterctrl0FieldFilterchannel1Mask  = 0x7c000
)

// GetFilterchannel1 configure the filter1 channel
func (r *RegisterFilterctrl0Type) GetFilterchannel1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFilterctrl0FieldFilterchannel1Mask) >> RegisterFilterctrl0FieldFilterchannel1Shift)
}

// SetFilterchannel1 configure the filter1 channel
func (r *RegisterFilterctrl0Type) SetFilterchannel1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFilterctrl0FieldFilterchannel1Mask)|(uint32(value)<<RegisterFilterctrl0FieldFilterchannel1Shift))
}

const (
	RegisterFilterctrl0FieldFilterchannel0Shift = 19
	RegisterFilterctrl0FieldFilterchannel0Mask  = 0xf80000
)

// GetFilterchannel0 configure the filter0 channel
func (r *RegisterFilterctrl0Type) GetFilterchannel0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFilterctrl0FieldFilterchannel0Mask) >> RegisterFilterctrl0FieldFilterchannel0Shift)
}

// SetFilterchannel0 configure the filter0 channel
func (r *RegisterFilterctrl0Type) SetFilterchannel0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFilterctrl0FieldFilterchannel0Mask)|(uint32(value)<<RegisterFilterctrl0FieldFilterchannel0Shift))
}

const (
	RegisterFilterctrl0FieldFilterresetShift = 31
	RegisterFilterctrl0FieldFilterresetMask  = 0x80000000
)

// GetFilterreset enable apb_adc1_filter
func (r *RegisterFilterctrl0Type) GetFilterreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFilterctrl0FieldFilterresetMask) != 0
}

// SetFilterreset enable apb_adc1_filter
func (r *RegisterFilterctrl0Type) SetFilterreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFilterctrl0FieldFilterresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFilterctrl0FieldFilterresetMask)
	}
}

// RegisterApbsaradc1datastatusType get apb saradc sample data
type RegisterApbsaradc1datastatusType uint32

func (r *RegisterApbsaradc1datastatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApbsaradc1datastatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApbsaradc1datastatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApbsaradc1datastatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApbsaradc1datastatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApbsaradc1datastatusFieldApbsaradc1dataShift = 0
	RegisterApbsaradc1datastatusFieldApbsaradc1dataMask  = 0x1ffff
)

// GetApbsaradc1data apbsaradc sample data
func (r *RegisterApbsaradc1datastatusType) GetApbsaradc1data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterApbsaradc1datastatusFieldApbsaradc1dataMask) >> RegisterApbsaradc1datastatusFieldApbsaradc1dataShift)
}

// RegisterThres0ctrlType configure apb saradc thres monitor
type RegisterThres0ctrlType uint32

func (r *RegisterThres0ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterThres0ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterThres0ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterThres0ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterThres0ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterThres0ctrlFieldThres0channelShift = 0
	RegisterThres0ctrlFieldThres0channelMask  = 0x1f
)

// GetThres0channel configure which channel thres0 monitor
func (r *RegisterThres0ctrlType) GetThres0channel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterThres0ctrlFieldThres0channelMask) >> RegisterThres0ctrlFieldThres0channelShift)
}

// SetThres0channel configure which channel thres0 monitor
func (r *RegisterThres0ctrlType) SetThres0channel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterThres0ctrlFieldThres0channelMask)|(uint32(value)<<RegisterThres0ctrlFieldThres0channelShift))
}

const (
	RegisterThres0ctrlFieldThres0highShift = 5
	RegisterThres0ctrlFieldThres0highMask  = 0x3ffe0
)

// GetThres0high thres0 monitor high thres
func (r *RegisterThres0ctrlType) GetThres0high() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterThres0ctrlFieldThres0highMask) >> RegisterThres0ctrlFieldThres0highShift)
}

// SetThres0high thres0 monitor high thres
func (r *RegisterThres0ctrlType) SetThres0high(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterThres0ctrlFieldThres0highMask)|(uint32(value)<<RegisterThres0ctrlFieldThres0highShift))
}

const (
	RegisterThres0ctrlFieldThres0lowShift = 18
	RegisterThres0ctrlFieldThres0lowMask  = 0x7ffc0000
)

// GetThres0low thres0 monitor low thres
func (r *RegisterThres0ctrlType) GetThres0low() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterThres0ctrlFieldThres0lowMask) >> RegisterThres0ctrlFieldThres0lowShift)
}

// SetThres0low thres0 monitor low thres
func (r *RegisterThres0ctrlType) SetThres0low(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterThres0ctrlFieldThres0lowMask)|(uint32(value)<<RegisterThres0ctrlFieldThres0lowShift))
}

// RegisterThres1ctrlType configure apb saradc thres monitor
type RegisterThres1ctrlType uint32

func (r *RegisterThres1ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterThres1ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterThres1ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterThres1ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterThres1ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterThres1ctrlFieldThres1channelShift = 0
	RegisterThres1ctrlFieldThres1channelMask  = 0x1f
)

// GetThres1channel configure which channel thres0 monitor
func (r *RegisterThres1ctrlType) GetThres1channel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterThres1ctrlFieldThres1channelMask) >> RegisterThres1ctrlFieldThres1channelShift)
}

// SetThres1channel configure which channel thres0 monitor
func (r *RegisterThres1ctrlType) SetThres1channel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterThres1ctrlFieldThres1channelMask)|(uint32(value)<<RegisterThres1ctrlFieldThres1channelShift))
}

const (
	RegisterThres1ctrlFieldThres1highShift = 5
	RegisterThres1ctrlFieldThres1highMask  = 0x3ffe0
)

// GetThres1high thres1 monitor high thres
func (r *RegisterThres1ctrlType) GetThres1high() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterThres1ctrlFieldThres1highMask) >> RegisterThres1ctrlFieldThres1highShift)
}

// SetThres1high thres1 monitor high thres
func (r *RegisterThres1ctrlType) SetThres1high(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterThres1ctrlFieldThres1highMask)|(uint32(value)<<RegisterThres1ctrlFieldThres1highShift))
}

const (
	RegisterThres1ctrlFieldThres1lowShift = 18
	RegisterThres1ctrlFieldThres1lowMask  = 0x7ffc0000
)

// GetThres1low thres1 monitor low thres
func (r *RegisterThres1ctrlType) GetThres1low() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterThres1ctrlFieldThres1lowMask) >> RegisterThres1ctrlFieldThres1lowShift)
}

// SetThres1low thres1 monitor low thres
func (r *RegisterThres1ctrlType) SetThres1low(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterThres1ctrlFieldThres1lowMask)|(uint32(value)<<RegisterThres1ctrlFieldThres1lowShift))
}

// RegisterThresctrlType configure thres monitor enable
type RegisterThresctrlType uint32

func (r *RegisterThresctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterThresctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterThresctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterThresctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterThresctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterThresctrlFieldThresallenShift = 27
	RegisterThresctrlFieldThresallenMask  = 0x8000000
)

// GetThresallen enable thres0 to monitor all channel
func (r *RegisterThresctrlType) GetThresallen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterThresctrlFieldThresallenMask) != 0
}

// SetThresallen enable thres0 to monitor all channel
func (r *RegisterThresctrlType) SetThresallen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterThresctrlFieldThresallenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterThresctrlFieldThresallenMask)
	}
}

const (
	RegisterThresctrlFieldThres3enShift = 28
	RegisterThresctrlFieldThres3enMask  = 0x10000000
)

// GetThres3en no public
func (r *RegisterThresctrlType) GetThres3en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterThresctrlFieldThres3enMask) != 0
}

// SetThres3en no public
func (r *RegisterThresctrlType) SetThres3en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterThresctrlFieldThres3enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterThresctrlFieldThres3enMask)
	}
}

const (
	RegisterThresctrlFieldThres2enShift = 29
	RegisterThresctrlFieldThres2enMask  = 0x20000000
)

// GetThres2en no public
func (r *RegisterThresctrlType) GetThres2en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterThresctrlFieldThres2enMask) != 0
}

// SetThres2en no public
func (r *RegisterThresctrlType) SetThres2en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterThresctrlFieldThres2enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterThresctrlFieldThres2enMask)
	}
}

const (
	RegisterThresctrlFieldThres1enShift = 30
	RegisterThresctrlFieldThres1enMask  = 0x40000000
)

// GetThres1en enable thres1
func (r *RegisterThresctrlType) GetThres1en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterThresctrlFieldThres1enMask) != 0
}

// SetThres1en enable thres1
func (r *RegisterThresctrlType) SetThres1en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterThresctrlFieldThres1enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterThresctrlFieldThres1enMask)
	}
}

const (
	RegisterThresctrlFieldThres0enShift = 31
	RegisterThresctrlFieldThres0enMask  = 0x80000000
)

// GetThres0en enable thres0
func (r *RegisterThresctrlType) GetThres0en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterThresctrlFieldThres0enMask) != 0
}

// SetThres0en enable thres0
func (r *RegisterThresctrlType) SetThres0en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterThresctrlFieldThres0enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterThresctrlFieldThres0enMask)
	}
}

// RegisterIntenaType enable interrupt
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
	RegisterIntenaFieldThres1lowintenaShift = 26
	RegisterIntenaFieldThres1lowintenaMask  = 0x4000000
)

// GetThres1lowintena interrupt of thres1 low
func (r *RegisterIntenaType) GetThres1lowintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldThres1lowintenaMask) != 0
}

// SetThres1lowintena interrupt of thres1 low
func (r *RegisterIntenaType) SetThres1lowintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldThres1lowintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldThres1lowintenaMask)
	}
}

const (
	RegisterIntenaFieldThres0lowintenaShift = 27
	RegisterIntenaFieldThres0lowintenaMask  = 0x8000000
)

// GetThres0lowintena interrupt of thres0 low
func (r *RegisterIntenaType) GetThres0lowintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldThres0lowintenaMask) != 0
}

// SetThres0lowintena interrupt of thres0 low
func (r *RegisterIntenaType) SetThres0lowintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldThres0lowintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldThres0lowintenaMask)
	}
}

const (
	RegisterIntenaFieldThres1highintenaShift = 28
	RegisterIntenaFieldThres1highintenaMask  = 0x10000000
)

// GetThres1highintena interrupt of thres1 high
func (r *RegisterIntenaType) GetThres1highintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldThres1highintenaMask) != 0
}

// SetThres1highintena interrupt of thres1 high
func (r *RegisterIntenaType) SetThres1highintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldThres1highintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldThres1highintenaMask)
	}
}

const (
	RegisterIntenaFieldThres0highintenaShift = 29
	RegisterIntenaFieldThres0highintenaMask  = 0x20000000
)

// GetThres0highintena interrupt of thres0 high
func (r *RegisterIntenaType) GetThres0highintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldThres0highintenaMask) != 0
}

// SetThres0highintena interrupt of thres0 high
func (r *RegisterIntenaType) SetThres0highintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldThres0highintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldThres0highintenaMask)
	}
}

const (
	RegisterIntenaFieldApbsaradc2doneintenaShift = 30
	RegisterIntenaFieldApbsaradc2doneintenaMask  = 0x40000000
)

// GetApbsaradc2doneintena interrupt of sar2 done
func (r *RegisterIntenaType) GetApbsaradc2doneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldApbsaradc2doneintenaMask) != 0
}

// SetApbsaradc2doneintena interrupt of sar2 done
func (r *RegisterIntenaType) SetApbsaradc2doneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldApbsaradc2doneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldApbsaradc2doneintenaMask)
	}
}

const (
	RegisterIntenaFieldApbsaradc1doneintenaShift = 31
	RegisterIntenaFieldApbsaradc1doneintenaMask  = 0x80000000
)

// GetApbsaradc1doneintena interrupt of sar1 done
func (r *RegisterIntenaType) GetApbsaradc1doneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldApbsaradc1doneintenaMask) != 0
}

// SetApbsaradc1doneintena interrupt of sar1 done
func (r *RegisterIntenaType) SetApbsaradc1doneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldApbsaradc1doneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldApbsaradc1doneintenaMask)
	}
}

// RegisterIntrawType raw of interrupt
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
	RegisterIntrawFieldThres1lowintrawShift = 26
	RegisterIntrawFieldThres1lowintrawMask  = 0x4000000
)

// GetThres1lowintraw interrupt of thres1 low
func (r *RegisterIntrawType) GetThres1lowintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldThres1lowintrawMask) != 0
}

const (
	RegisterIntrawFieldThres0lowintrawShift = 27
	RegisterIntrawFieldThres0lowintrawMask  = 0x8000000
)

// GetThres0lowintraw interrupt of thres0 low
func (r *RegisterIntrawType) GetThres0lowintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldThres0lowintrawMask) != 0
}

const (
	RegisterIntrawFieldThres1highintrawShift = 28
	RegisterIntrawFieldThres1highintrawMask  = 0x10000000
)

// GetThres1highintraw interrupt of thres1 high
func (r *RegisterIntrawType) GetThres1highintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldThres1highintrawMask) != 0
}

const (
	RegisterIntrawFieldThres0highintrawShift = 29
	RegisterIntrawFieldThres0highintrawMask  = 0x20000000
)

// GetThres0highintraw interrupt of thres0 high
func (r *RegisterIntrawType) GetThres0highintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldThres0highintrawMask) != 0
}

const (
	RegisterIntrawFieldApbsaradc2doneintrawShift = 30
	RegisterIntrawFieldApbsaradc2doneintrawMask  = 0x40000000
)

// GetApbsaradc2doneintraw interrupt of sar2 done
func (r *RegisterIntrawType) GetApbsaradc2doneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldApbsaradc2doneintrawMask) != 0
}

const (
	RegisterIntrawFieldApbsaradc1doneintrawShift = 31
	RegisterIntrawFieldApbsaradc1doneintrawMask  = 0x80000000
)

// GetApbsaradc1doneintraw interrupt of sar1 done
func (r *RegisterIntrawType) GetApbsaradc1doneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldApbsaradc1doneintrawMask) != 0
}

// RegisterIntstType state of interrupt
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
	RegisterIntstFieldThres1lowintstShift = 26
	RegisterIntstFieldThres1lowintstMask  = 0x4000000
)

// GetThres1lowintst interrupt of thres1 low
func (r *RegisterIntstType) GetThres1lowintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldThres1lowintstMask) != 0
}

const (
	RegisterIntstFieldThres0lowintstShift = 27
	RegisterIntstFieldThres0lowintstMask  = 0x8000000
)

// GetThres0lowintst interrupt of thres0 low
func (r *RegisterIntstType) GetThres0lowintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldThres0lowintstMask) != 0
}

const (
	RegisterIntstFieldThres1highintstShift = 28
	RegisterIntstFieldThres1highintstMask  = 0x10000000
)

// GetThres1highintst interrupt of thres1 high
func (r *RegisterIntstType) GetThres1highintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldThres1highintstMask) != 0
}

const (
	RegisterIntstFieldThres0highintstShift = 29
	RegisterIntstFieldThres0highintstMask  = 0x20000000
)

// GetThres0highintst interrupt of thres0 high
func (r *RegisterIntstType) GetThres0highintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldThres0highintstMask) != 0
}

const (
	RegisterIntstFieldApbsaradc2doneintstShift = 30
	RegisterIntstFieldApbsaradc2doneintstMask  = 0x40000000
)

// GetApbsaradc2doneintst interrupt of sar2 done
func (r *RegisterIntstType) GetApbsaradc2doneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldApbsaradc2doneintstMask) != 0
}

const (
	RegisterIntstFieldApbsaradc1doneintstShift = 31
	RegisterIntstFieldApbsaradc1doneintstMask  = 0x80000000
)

// GetApbsaradc1doneintst interrupt of sar1 done
func (r *RegisterIntstType) GetApbsaradc1doneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldApbsaradc1doneintstMask) != 0
}

// RegisterIntclrType clear interrupt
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
	RegisterIntclrFieldThres1lowintclrShift = 26
	RegisterIntclrFieldThres1lowintclrMask  = 0x4000000
)

// SetThres1lowintclr interrupt of thres1 low
func (r *RegisterIntclrType) SetThres1lowintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldThres1lowintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldThres1lowintclrMask)
	}
}

const (
	RegisterIntclrFieldThres0lowintclrShift = 27
	RegisterIntclrFieldThres0lowintclrMask  = 0x8000000
)

// SetThres0lowintclr interrupt of thres0 low
func (r *RegisterIntclrType) SetThres0lowintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldThres0lowintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldThres0lowintclrMask)
	}
}

const (
	RegisterIntclrFieldThres1highintclrShift = 28
	RegisterIntclrFieldThres1highintclrMask  = 0x10000000
)

// SetThres1highintclr interrupt of thres1 high
func (r *RegisterIntclrType) SetThres1highintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldThres1highintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldThres1highintclrMask)
	}
}

const (
	RegisterIntclrFieldThres0highintclrShift = 29
	RegisterIntclrFieldThres0highintclrMask  = 0x20000000
)

// SetThres0highintclr interrupt of thres0 high
func (r *RegisterIntclrType) SetThres0highintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldThres0highintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldThres0highintclrMask)
	}
}

const (
	RegisterIntclrFieldApbsaradc2doneintclrShift = 30
	RegisterIntclrFieldApbsaradc2doneintclrMask  = 0x40000000
)

// SetApbsaradc2doneintclr interrupt of sar2 done
func (r *RegisterIntclrType) SetApbsaradc2doneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldApbsaradc2doneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldApbsaradc2doneintclrMask)
	}
}

const (
	RegisterIntclrFieldApbsaradc1doneintclrShift = 31
	RegisterIntclrFieldApbsaradc1doneintclrMask  = 0x80000000
)

// SetApbsaradc1doneintclr interrupt of sar1 done
func (r *RegisterIntclrType) SetApbsaradc1doneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldApbsaradc1doneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldApbsaradc1doneintclrMask)
	}
}

// RegisterDmaconfType configure apb saradc dma
type RegisterDmaconfType uint32

func (r *RegisterDmaconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaconfFieldApbadceofnumShift = 0
	RegisterDmaconfFieldApbadceofnumMask  = 0xffff
)

// GetApbadceofnum the dma_in_suc_eof gen when sample cnt = spi_eof_num
func (r *RegisterDmaconfType) GetApbadceofnum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldApbadceofnumMask) >> RegisterDmaconfFieldApbadceofnumShift)
}

// SetApbadceofnum the dma_in_suc_eof gen when sample cnt = spi_eof_num
func (r *RegisterDmaconfType) SetApbadceofnum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldApbadceofnumMask)|(uint32(value)<<RegisterDmaconfFieldApbadceofnumShift))
}

const (
	RegisterDmaconfFieldApbadcresetfsmShift = 30
	RegisterDmaconfFieldApbadcresetfsmMask  = 0x40000000
)

// GetApbadcresetfsm reset_apb_adc_state
func (r *RegisterDmaconfType) GetApbadcresetfsm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldApbadcresetfsmMask) != 0
}

// SetApbadcresetfsm reset_apb_adc_state
func (r *RegisterDmaconfType) SetApbadcresetfsm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaconfFieldApbadcresetfsmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldApbadcresetfsmMask)
	}
}

const (
	RegisterDmaconfFieldApbadctransShift = 31
	RegisterDmaconfFieldApbadctransMask  = 0x80000000
)

// GetApbadctrans enable apb_adc use spi_dma
func (r *RegisterDmaconfType) GetApbadctrans() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldApbadctransMask) != 0
}

// SetApbadctrans enable apb_adc use spi_dma
func (r *RegisterDmaconfType) SetApbadctrans(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaconfFieldApbadctransMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldApbadctransMask)
	}
}

// RegisterClkmconfType configure apb saradc clock
type RegisterClkmconfType uint32

func (r *RegisterClkmconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkmconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkmconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkmconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkmconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkmconfFieldClkmdivnumShift = 0
	RegisterClkmconfFieldClkmdivnumMask  = 0xff
)

// GetClkmdivnum Integral clock divider value
func (r *RegisterClkmconfType) GetClkmdivnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkmconfFieldClkmdivnumMask) >> RegisterClkmconfFieldClkmdivnumShift)
}

// SetClkmdivnum Integral clock divider value
func (r *RegisterClkmconfType) SetClkmdivnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkmconfFieldClkmdivnumMask)|(uint32(value)<<RegisterClkmconfFieldClkmdivnumShift))
}

const (
	RegisterClkmconfFieldClkmdivbShift = 8
	RegisterClkmconfFieldClkmdivbMask  = 0x3f00
)

// GetClkmdivb Fractional clock divider numerator value
func (r *RegisterClkmconfType) GetClkmdivb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkmconfFieldClkmdivbMask) >> RegisterClkmconfFieldClkmdivbShift)
}

// SetClkmdivb Fractional clock divider numerator value
func (r *RegisterClkmconfType) SetClkmdivb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkmconfFieldClkmdivbMask)|(uint32(value)<<RegisterClkmconfFieldClkmdivbShift))
}

const (
	RegisterClkmconfFieldClkmdivaShift = 14
	RegisterClkmconfFieldClkmdivaMask  = 0xfc000
)

// GetClkmdiva Fractional clock divider denominator value
func (r *RegisterClkmconfType) GetClkmdiva() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkmconfFieldClkmdivaMask) >> RegisterClkmconfFieldClkmdivaShift)
}

// SetClkmdiva Fractional clock divider denominator value
func (r *RegisterClkmconfType) SetClkmdiva(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkmconfFieldClkmdivaMask)|(uint32(value)<<RegisterClkmconfFieldClkmdivaShift))
}

const (
	RegisterClkmconfFieldClkenShift = 20
	RegisterClkmconfFieldClkenMask  = 0x100000
)

// GetClken no public
func (r *RegisterClkmconfType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkmconfFieldClkenMask) != 0
}

// SetClken no public
func (r *RegisterClkmconfType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkmconfFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkmconfFieldClkenMask)
	}
}

const (
	RegisterClkmconfFieldClkselShift = 21
	RegisterClkmconfFieldClkselMask  = 0x600000
)

// GetClksel Set this bit to enable clk_apll
func (r *RegisterClkmconfType) GetClksel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkmconfFieldClkselMask) >> RegisterClkmconfFieldClkselShift)
}

// SetClksel Set this bit to enable clk_apll
func (r *RegisterClkmconfType) SetClksel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkmconfFieldClkselMask)|(uint32(value)<<RegisterClkmconfFieldClkselShift))
}

// RegisterApbsaradc2datastatusType get apb saradc2 sample data
type RegisterApbsaradc2datastatusType uint32

func (r *RegisterApbsaradc2datastatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApbsaradc2datastatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApbsaradc2datastatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApbsaradc2datastatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApbsaradc2datastatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApbsaradc2datastatusFieldApbsaradc2dataShift = 0
	RegisterApbsaradc2datastatusFieldApbsaradc2dataMask  = 0x1ffff
)

// GetApbsaradc2data apb saradc2 sample data
func (r *RegisterApbsaradc2datastatusType) GetApbsaradc2data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterApbsaradc2datastatusFieldApbsaradc2dataMask) >> RegisterApbsaradc2datastatusFieldApbsaradc2dataShift)
}

// RegisterApbctrldateType version
type RegisterApbctrldateType uint32

func (r *RegisterApbctrldateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApbctrldateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApbctrldateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApbctrldateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApbctrldateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApbctrldateFieldApbctrldateShift = 0
	RegisterApbctrldateFieldApbctrldateMask  = 0xffffffff
)

// GetApbctrldate version
func (r *RegisterApbctrldateType) GetApbctrldate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterApbctrldateFieldApbctrldateMask) >> RegisterApbctrldateFieldApbctrldateShift)
}

// SetApbctrldate version
func (r *RegisterApbctrldateType) SetApbctrldate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApbctrldateFieldApbctrldateMask)|(uint32(value)<<RegisterApbctrldateFieldApbctrldateShift))
}
