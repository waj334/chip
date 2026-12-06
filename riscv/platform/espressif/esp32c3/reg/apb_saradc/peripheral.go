//go:build riscv && rv32 && rv32imc && esp32c3

package apb_saradc

import (
	"unsafe"
	"volatile"
)

var (
	ApbSaradc = (*_apbSaradc)(unsafe.Pointer(uintptr(0x60040000)))
)

type _apbSaradc struct {
	Ctrl           RegisterCtrlType
	Ctrl2          RegisterCtrl2Type
	Filterctrl1    RegisterFilterctrl1Type
	Fsmwait        RegisterFsmwaitType
	Sar1status     RegisterSar1statusType
	Sar2status     RegisterSar2statusType
	Sarpatttab1    RegisterSarpatttab1Type
	Sarpatttab2    RegisterSarpatttab2Type
	Onetimesample  RegisterOnetimesampleType
	Arbctrl        RegisterArbctrlType
	Filterctrl0    RegisterFilterctrl0Type
	Sar1datastatus RegisterSar1datastatusType
	Sar2datastatus RegisterSar2datastatusType
	Thres0ctrl     RegisterThres0ctrlType
	Thres1ctrl     RegisterThres1ctrlType
	Thresctrl      RegisterThresctrlType
	Intena         RegisterIntenaType
	Intraw         RegisterIntrawType
	Intst          RegisterIntstType
	Intclr         RegisterIntclrType
	Dmaconf        RegisterDmaconfType
	Clkmconf       RegisterClkmconfType
	Apbtsensctrl   RegisterApbtsensctrlType
	Tsensctrl2     RegisterTsensctrl2Type
	Cali           RegisterCaliType
	_              [920]byte
	Ctrldate       RegisterCtrldateType
}

// RegisterCtrlType digital saradc configure register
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

// GetSaradcstartforce select software enable saradc sample
func (r *RegisterCtrlType) GetSaradcstartforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSaradcstartforceMask) != 0
}

// SetSaradcstartforce select software enable saradc sample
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

// GetSaradcstart software enable saradc sample
func (r *RegisterCtrlType) GetSaradcstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSaradcstartMask) != 0
}

// SetSaradcstart software enable saradc sample
func (r *RegisterCtrlType) SetSaradcstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldSaradcstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSaradcstartMask)
	}
}

const (
	RegisterCtrlFieldSaradcsarclkgatedShift = 6
	RegisterCtrlFieldSaradcsarclkgatedMask  = 0x40
)

// GetSaradcsarclkgated SAR clock gated
func (r *RegisterCtrlType) GetSaradcsarclkgated() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSaradcsarclkgatedMask) != 0
}

// SetSaradcsarclkgated SAR clock gated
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
	RegisterCtrlFieldSaradcsarpattlenShift = 15
	RegisterCtrlFieldSaradcsarpattlenMask  = 0x38000
)

// GetSaradcsarpattlen 0 ~ 15 means length 1 ~ 16
func (r *RegisterCtrlType) GetSaradcsarpattlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSaradcsarpattlenMask) >> RegisterCtrlFieldSaradcsarpattlenShift)
}

// SetSaradcsarpattlen 0 ~ 15 means length 1 ~ 16
func (r *RegisterCtrlType) SetSaradcsarpattlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSaradcsarpattlenMask)|(uint32(value)<<RegisterCtrlFieldSaradcsarpattlenShift))
}

const (
	RegisterCtrlFieldSaradcsarpattpclearShift = 23
	RegisterCtrlFieldSaradcsarpattpclearMask  = 0x800000
)

// GetSaradcsarpattpclear clear the pointer of pattern table for DIG ADC1 CTRL
func (r *RegisterCtrlType) GetSaradcsarpattpclear() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSaradcsarpattpclearMask) != 0
}

// SetSaradcsarpattpclear clear the pointer of pattern table for DIG ADC1 CTRL
func (r *RegisterCtrlType) SetSaradcsarpattpclear(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldSaradcsarpattpclearMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSaradcsarpattpclearMask)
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

// RegisterCtrl2Type digital saradc configure register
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

// GetSaradcmeasnumlimit enable max meas num
func (r *RegisterCtrl2Type) GetSaradcmeasnumlimit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldSaradcmeasnumlimitMask) != 0
}

// SetSaradcmeasnumlimit enable max meas num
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

// RegisterFilterctrl1Type digital saradc configure register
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
	RegisterFilterctrl1FieldApbsaradcfilterfactor1Shift = 26
	RegisterFilterctrl1FieldApbsaradcfilterfactor1Mask  = 0x1c000000
)

// GetApbsaradcfilterfactor1 Factor of saradc filter1
func (r *RegisterFilterctrl1Type) GetApbsaradcfilterfactor1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFilterctrl1FieldApbsaradcfilterfactor1Mask) >> RegisterFilterctrl1FieldApbsaradcfilterfactor1Shift)
}

// SetApbsaradcfilterfactor1 Factor of saradc filter1
func (r *RegisterFilterctrl1Type) SetApbsaradcfilterfactor1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFilterctrl1FieldApbsaradcfilterfactor1Mask)|(uint32(value)<<RegisterFilterctrl1FieldApbsaradcfilterfactor1Shift))
}

const (
	RegisterFilterctrl1FieldApbsaradcfilterfactor0Shift = 29
	RegisterFilterctrl1FieldApbsaradcfilterfactor0Mask  = 0xe0000000
)

// GetApbsaradcfilterfactor0 Factor of saradc filter0
func (r *RegisterFilterctrl1Type) GetApbsaradcfilterfactor0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFilterctrl1FieldApbsaradcfilterfactor0Mask) >> RegisterFilterctrl1FieldApbsaradcfilterfactor0Shift)
}

// SetApbsaradcfilterfactor0 Factor of saradc filter0
func (r *RegisterFilterctrl1Type) SetApbsaradcfilterfactor0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFilterctrl1FieldApbsaradcfilterfactor0Mask)|(uint32(value)<<RegisterFilterctrl1FieldApbsaradcfilterfactor0Shift))
}

// RegisterFsmwaitType digital saradc configure register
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

// GetSaradcxpdwait saradc_xpd_wait
func (r *RegisterFsmwaitType) GetSaradcxpdwait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFsmwaitFieldSaradcxpdwaitMask) >> RegisterFsmwaitFieldSaradcxpdwaitShift)
}

// SetSaradcxpdwait saradc_xpd_wait
func (r *RegisterFsmwaitType) SetSaradcxpdwait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFsmwaitFieldSaradcxpdwaitMask)|(uint32(value)<<RegisterFsmwaitFieldSaradcxpdwaitShift))
}

const (
	RegisterFsmwaitFieldSaradcrstbwaitShift = 8
	RegisterFsmwaitFieldSaradcrstbwaitMask  = 0xff00
)

// GetSaradcrstbwait saradc_rstb_wait
func (r *RegisterFsmwaitType) GetSaradcrstbwait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFsmwaitFieldSaradcrstbwaitMask) >> RegisterFsmwaitFieldSaradcrstbwaitShift)
}

// SetSaradcrstbwait saradc_rstb_wait
func (r *RegisterFsmwaitType) SetSaradcrstbwait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFsmwaitFieldSaradcrstbwaitMask)|(uint32(value)<<RegisterFsmwaitFieldSaradcrstbwaitShift))
}

const (
	RegisterFsmwaitFieldSaradcstandbywaitShift = 16
	RegisterFsmwaitFieldSaradcstandbywaitMask  = 0xff0000
)

// GetSaradcstandbywait saradc_standby_wait
func (r *RegisterFsmwaitType) GetSaradcstandbywait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFsmwaitFieldSaradcstandbywaitMask) >> RegisterFsmwaitFieldSaradcstandbywaitShift)
}

// SetSaradcstandbywait saradc_standby_wait
func (r *RegisterFsmwaitType) SetSaradcstandbywait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFsmwaitFieldSaradcstandbywaitMask)|(uint32(value)<<RegisterFsmwaitFieldSaradcstandbywaitShift))
}

// RegisterSar1statusType digital saradc configure register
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

// GetSaradcsar1status saradc1 status about data and channel
func (r *RegisterSar1statusType) GetSaradcsar1status() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSar1statusFieldSaradcsar1statusMask) >> RegisterSar1statusFieldSaradcsar1statusShift)
}

// RegisterSar2statusType digital saradc configure register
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

// GetSaradcsar2status saradc2 status about data and channel
func (r *RegisterSar2statusType) GetSaradcsar2status() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSar2statusFieldSaradcsar2statusMask) >> RegisterSar2statusFieldSaradcsar2statusShift)
}

// RegisterSarpatttab1Type digital saradc configure register
type RegisterSarpatttab1Type uint32

func (r *RegisterSarpatttab1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarpatttab1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarpatttab1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarpatttab1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarpatttab1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarpatttab1FieldSaradcsarpatttab1Shift = 0
	RegisterSarpatttab1FieldSaradcsarpatttab1Mask  = 0xffffff
)

// GetSaradcsarpatttab1 item 0 ~ 3 for pattern table 1 (each item one byte)
func (r *RegisterSarpatttab1Type) GetSaradcsarpatttab1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSarpatttab1FieldSaradcsarpatttab1Mask) >> RegisterSarpatttab1FieldSaradcsarpatttab1Shift)
}

// SetSaradcsarpatttab1 item 0 ~ 3 for pattern table 1 (each item one byte)
func (r *RegisterSarpatttab1Type) SetSaradcsarpatttab1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarpatttab1FieldSaradcsarpatttab1Mask)|(uint32(value)<<RegisterSarpatttab1FieldSaradcsarpatttab1Shift))
}

// RegisterSarpatttab2Type digital saradc configure register
type RegisterSarpatttab2Type uint32

func (r *RegisterSarpatttab2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSarpatttab2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSarpatttab2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSarpatttab2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSarpatttab2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSarpatttab2FieldSaradcsarpatttab2Shift = 0
	RegisterSarpatttab2FieldSaradcsarpatttab2Mask  = 0xffffff
)

// GetSaradcsarpatttab2 Item 4 ~ 7 for pattern table 1 (each item one byte)
func (r *RegisterSarpatttab2Type) GetSaradcsarpatttab2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSarpatttab2FieldSaradcsarpatttab2Mask) >> RegisterSarpatttab2FieldSaradcsarpatttab2Shift)
}

// SetSaradcsarpatttab2 Item 4 ~ 7 for pattern table 1 (each item one byte)
func (r *RegisterSarpatttab2Type) SetSaradcsarpatttab2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSarpatttab2FieldSaradcsarpatttab2Mask)|(uint32(value)<<RegisterSarpatttab2FieldSaradcsarpatttab2Shift))
}

// RegisterOnetimesampleType digital saradc configure register
type RegisterOnetimesampleType uint32

func (r *RegisterOnetimesampleType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOnetimesampleType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOnetimesampleType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOnetimesampleType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOnetimesampleType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOnetimesampleFieldSaradconetimeattenShift = 23
	RegisterOnetimesampleFieldSaradconetimeattenMask  = 0x1800000
)

// GetSaradconetimeatten configure onetime atten
func (r *RegisterOnetimesampleType) GetSaradconetimeatten() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOnetimesampleFieldSaradconetimeattenMask) >> RegisterOnetimesampleFieldSaradconetimeattenShift)
}

// SetSaradconetimeatten configure onetime atten
func (r *RegisterOnetimesampleType) SetSaradconetimeatten(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOnetimesampleFieldSaradconetimeattenMask)|(uint32(value)<<RegisterOnetimesampleFieldSaradconetimeattenShift))
}

const (
	RegisterOnetimesampleFieldSaradconetimechannelShift = 25
	RegisterOnetimesampleFieldSaradconetimechannelMask  = 0x1e000000
)

// GetSaradconetimechannel configure onetime channel
func (r *RegisterOnetimesampleType) GetSaradconetimechannel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOnetimesampleFieldSaradconetimechannelMask) >> RegisterOnetimesampleFieldSaradconetimechannelShift)
}

// SetSaradconetimechannel configure onetime channel
func (r *RegisterOnetimesampleType) SetSaradconetimechannel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOnetimesampleFieldSaradconetimechannelMask)|(uint32(value)<<RegisterOnetimesampleFieldSaradconetimechannelShift))
}

const (
	RegisterOnetimesampleFieldSaradconetimestartShift = 29
	RegisterOnetimesampleFieldSaradconetimestartMask  = 0x20000000
)

// GetSaradconetimestart trigger adc onetime sample
func (r *RegisterOnetimesampleType) GetSaradconetimestart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOnetimesampleFieldSaradconetimestartMask) != 0
}

// SetSaradconetimestart trigger adc onetime sample
func (r *RegisterOnetimesampleType) SetSaradconetimestart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOnetimesampleFieldSaradconetimestartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOnetimesampleFieldSaradconetimestartMask)
	}
}

const (
	RegisterOnetimesampleFieldSaradc2onetimesampleShift = 30
	RegisterOnetimesampleFieldSaradc2onetimesampleMask  = 0x40000000
)

// GetSaradc2onetimesample enable adc2 onetime sample
func (r *RegisterOnetimesampleType) GetSaradc2onetimesample() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOnetimesampleFieldSaradc2onetimesampleMask) != 0
}

// SetSaradc2onetimesample enable adc2 onetime sample
func (r *RegisterOnetimesampleType) SetSaradc2onetimesample(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOnetimesampleFieldSaradc2onetimesampleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOnetimesampleFieldSaradc2onetimesampleMask)
	}
}

const (
	RegisterOnetimesampleFieldSaradc1onetimesampleShift = 31
	RegisterOnetimesampleFieldSaradc1onetimesampleMask  = 0x80000000
)

// GetSaradc1onetimesample enable adc1 onetime sample
func (r *RegisterOnetimesampleType) GetSaradc1onetimesample() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOnetimesampleFieldSaradc1onetimesampleMask) != 0
}

// SetSaradc1onetimesample enable adc1 onetime sample
func (r *RegisterOnetimesampleType) SetSaradc1onetimesample(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOnetimesampleFieldSaradc1onetimesampleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOnetimesampleFieldSaradc1onetimesampleMask)
	}
}

// RegisterArbctrlType digital saradc configure register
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

// RegisterFilterctrl0Type digital saradc configure register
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
	RegisterFilterctrl0FieldApbsaradcfilterchannel1Shift = 18
	RegisterFilterctrl0FieldApbsaradcfilterchannel1Mask  = 0x3c0000
)

// GetApbsaradcfilterchannel1 configure filter1 to adc channel
func (r *RegisterFilterctrl0Type) GetApbsaradcfilterchannel1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFilterctrl0FieldApbsaradcfilterchannel1Mask) >> RegisterFilterctrl0FieldApbsaradcfilterchannel1Shift)
}

// SetApbsaradcfilterchannel1 configure filter1 to adc channel
func (r *RegisterFilterctrl0Type) SetApbsaradcfilterchannel1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFilterctrl0FieldApbsaradcfilterchannel1Mask)|(uint32(value)<<RegisterFilterctrl0FieldApbsaradcfilterchannel1Shift))
}

const (
	RegisterFilterctrl0FieldApbsaradcfilterchannel0Shift = 22
	RegisterFilterctrl0FieldApbsaradcfilterchannel0Mask  = 0x3c00000
)

// GetApbsaradcfilterchannel0 configure filter0 to adc channel
func (r *RegisterFilterctrl0Type) GetApbsaradcfilterchannel0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFilterctrl0FieldApbsaradcfilterchannel0Mask) >> RegisterFilterctrl0FieldApbsaradcfilterchannel0Shift)
}

// SetApbsaradcfilterchannel0 configure filter0 to adc channel
func (r *RegisterFilterctrl0Type) SetApbsaradcfilterchannel0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFilterctrl0FieldApbsaradcfilterchannel0Mask)|(uint32(value)<<RegisterFilterctrl0FieldApbsaradcfilterchannel0Shift))
}

const (
	RegisterFilterctrl0FieldApbsaradcfilterresetShift = 31
	RegisterFilterctrl0FieldApbsaradcfilterresetMask  = 0x80000000
)

// GetApbsaradcfilterreset enable apb_adc1_filter
func (r *RegisterFilterctrl0Type) GetApbsaradcfilterreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFilterctrl0FieldApbsaradcfilterresetMask) != 0
}

// SetApbsaradcfilterreset enable apb_adc1_filter
func (r *RegisterFilterctrl0Type) SetApbsaradcfilterreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFilterctrl0FieldApbsaradcfilterresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFilterctrl0FieldApbsaradcfilterresetMask)
	}
}

// RegisterSar1datastatusType digital saradc configure register
type RegisterSar1datastatusType uint32

func (r *RegisterSar1datastatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSar1datastatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSar1datastatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSar1datastatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSar1datastatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSar1datastatusFieldApbsaradc1dataShift = 0
	RegisterSar1datastatusFieldApbsaradc1dataMask  = 0x1ffff
)

// GetApbsaradc1data saradc1 data
func (r *RegisterSar1datastatusType) GetApbsaradc1data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSar1datastatusFieldApbsaradc1dataMask) >> RegisterSar1datastatusFieldApbsaradc1dataShift)
}

// RegisterSar2datastatusType digital saradc configure register
type RegisterSar2datastatusType uint32

func (r *RegisterSar2datastatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSar2datastatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSar2datastatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSar2datastatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSar2datastatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSar2datastatusFieldApbsaradc2dataShift = 0
	RegisterSar2datastatusFieldApbsaradc2dataMask  = 0x1ffff
)

// GetApbsaradc2data saradc2 data
func (r *RegisterSar2datastatusType) GetApbsaradc2data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSar2datastatusFieldApbsaradc2dataMask) >> RegisterSar2datastatusFieldApbsaradc2dataShift)
}

// RegisterThres0ctrlType digital saradc configure register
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
	RegisterThres0ctrlFieldApbsaradcthres0channelShift = 0
	RegisterThres0ctrlFieldApbsaradcthres0channelMask  = 0xf
)

// GetApbsaradcthres0channel configure thres0 to adc channel
func (r *RegisterThres0ctrlType) GetApbsaradcthres0channel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterThres0ctrlFieldApbsaradcthres0channelMask) >> RegisterThres0ctrlFieldApbsaradcthres0channelShift)
}

// SetApbsaradcthres0channel configure thres0 to adc channel
func (r *RegisterThres0ctrlType) SetApbsaradcthres0channel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterThres0ctrlFieldApbsaradcthres0channelMask)|(uint32(value)<<RegisterThres0ctrlFieldApbsaradcthres0channelShift))
}

const (
	RegisterThres0ctrlFieldApbsaradcthres0highShift = 5
	RegisterThres0ctrlFieldApbsaradcthres0highMask  = 0x3ffe0
)

// GetApbsaradcthres0high saradc thres0 monitor thres
func (r *RegisterThres0ctrlType) GetApbsaradcthres0high() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterThres0ctrlFieldApbsaradcthres0highMask) >> RegisterThres0ctrlFieldApbsaradcthres0highShift)
}

// SetApbsaradcthres0high saradc thres0 monitor thres
func (r *RegisterThres0ctrlType) SetApbsaradcthres0high(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterThres0ctrlFieldApbsaradcthres0highMask)|(uint32(value)<<RegisterThres0ctrlFieldApbsaradcthres0highShift))
}

const (
	RegisterThres0ctrlFieldApbsaradcthres0lowShift = 18
	RegisterThres0ctrlFieldApbsaradcthres0lowMask  = 0x7ffc0000
)

// GetApbsaradcthres0low saradc thres0 monitor thres
func (r *RegisterThres0ctrlType) GetApbsaradcthres0low() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterThres0ctrlFieldApbsaradcthres0lowMask) >> RegisterThres0ctrlFieldApbsaradcthres0lowShift)
}

// SetApbsaradcthres0low saradc thres0 monitor thres
func (r *RegisterThres0ctrlType) SetApbsaradcthres0low(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterThres0ctrlFieldApbsaradcthres0lowMask)|(uint32(value)<<RegisterThres0ctrlFieldApbsaradcthres0lowShift))
}

// RegisterThres1ctrlType digital saradc configure register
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
	RegisterThres1ctrlFieldApbsaradcthres1channelShift = 0
	RegisterThres1ctrlFieldApbsaradcthres1channelMask  = 0xf
)

// GetApbsaradcthres1channel configure thres1 to adc channel
func (r *RegisterThres1ctrlType) GetApbsaradcthres1channel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterThres1ctrlFieldApbsaradcthres1channelMask) >> RegisterThres1ctrlFieldApbsaradcthres1channelShift)
}

// SetApbsaradcthres1channel configure thres1 to adc channel
func (r *RegisterThres1ctrlType) SetApbsaradcthres1channel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterThres1ctrlFieldApbsaradcthres1channelMask)|(uint32(value)<<RegisterThres1ctrlFieldApbsaradcthres1channelShift))
}

const (
	RegisterThres1ctrlFieldApbsaradcthres1highShift = 5
	RegisterThres1ctrlFieldApbsaradcthres1highMask  = 0x3ffe0
)

// GetApbsaradcthres1high saradc thres1 monitor thres
func (r *RegisterThres1ctrlType) GetApbsaradcthres1high() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterThres1ctrlFieldApbsaradcthres1highMask) >> RegisterThres1ctrlFieldApbsaradcthres1highShift)
}

// SetApbsaradcthres1high saradc thres1 monitor thres
func (r *RegisterThres1ctrlType) SetApbsaradcthres1high(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterThres1ctrlFieldApbsaradcthres1highMask)|(uint32(value)<<RegisterThres1ctrlFieldApbsaradcthres1highShift))
}

const (
	RegisterThres1ctrlFieldApbsaradcthres1lowShift = 18
	RegisterThres1ctrlFieldApbsaradcthres1lowMask  = 0x7ffc0000
)

// GetApbsaradcthres1low saradc thres1 monitor thres
func (r *RegisterThres1ctrlType) GetApbsaradcthres1low() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterThres1ctrlFieldApbsaradcthres1lowMask) >> RegisterThres1ctrlFieldApbsaradcthres1lowShift)
}

// SetApbsaradcthres1low saradc thres1 monitor thres
func (r *RegisterThres1ctrlType) SetApbsaradcthres1low(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterThres1ctrlFieldApbsaradcthres1lowMask)|(uint32(value)<<RegisterThres1ctrlFieldApbsaradcthres1lowShift))
}

// RegisterThresctrlType digital saradc configure register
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
	RegisterThresctrlFieldApbsaradcthresallenShift = 27
	RegisterThresctrlFieldApbsaradcthresallenMask  = 0x8000000
)

// GetApbsaradcthresallen enable thres to all channel
func (r *RegisterThresctrlType) GetApbsaradcthresallen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterThresctrlFieldApbsaradcthresallenMask) != 0
}

// SetApbsaradcthresallen enable thres to all channel
func (r *RegisterThresctrlType) SetApbsaradcthresallen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterThresctrlFieldApbsaradcthresallenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterThresctrlFieldApbsaradcthresallenMask)
	}
}

const (
	RegisterThresctrlFieldApbsaradcthres1enShift = 30
	RegisterThresctrlFieldApbsaradcthres1enMask  = 0x40000000
)

// GetApbsaradcthres1en enable thres1
func (r *RegisterThresctrlType) GetApbsaradcthres1en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterThresctrlFieldApbsaradcthres1enMask) != 0
}

// SetApbsaradcthres1en enable thres1
func (r *RegisterThresctrlType) SetApbsaradcthres1en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterThresctrlFieldApbsaradcthres1enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterThresctrlFieldApbsaradcthres1enMask)
	}
}

const (
	RegisterThresctrlFieldApbsaradcthres0enShift = 31
	RegisterThresctrlFieldApbsaradcthres0enMask  = 0x80000000
)

// GetApbsaradcthres0en enable thres0
func (r *RegisterThresctrlType) GetApbsaradcthres0en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterThresctrlFieldApbsaradcthres0enMask) != 0
}

// SetApbsaradcthres0en enable thres0
func (r *RegisterThresctrlType) SetApbsaradcthres0en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterThresctrlFieldApbsaradcthres0enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterThresctrlFieldApbsaradcthres0enMask)
	}
}

// RegisterIntenaType digital saradc int register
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
	RegisterIntenaFieldApbsaradcthres1lowintenaShift = 26
	RegisterIntenaFieldApbsaradcthres1lowintenaMask  = 0x4000000
)

// GetApbsaradcthres1lowintena saradc thres1 low interrupt enable
func (r *RegisterIntenaType) GetApbsaradcthres1lowintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldApbsaradcthres1lowintenaMask) != 0
}

// SetApbsaradcthres1lowintena saradc thres1 low interrupt enable
func (r *RegisterIntenaType) SetApbsaradcthres1lowintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldApbsaradcthres1lowintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldApbsaradcthres1lowintenaMask)
	}
}

const (
	RegisterIntenaFieldApbsaradcthres0lowintenaShift = 27
	RegisterIntenaFieldApbsaradcthres0lowintenaMask  = 0x8000000
)

// GetApbsaradcthres0lowintena saradc thres0 low interrupt enable
func (r *RegisterIntenaType) GetApbsaradcthres0lowintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldApbsaradcthres0lowintenaMask) != 0
}

// SetApbsaradcthres0lowintena saradc thres0 low interrupt enable
func (r *RegisterIntenaType) SetApbsaradcthres0lowintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldApbsaradcthres0lowintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldApbsaradcthres0lowintenaMask)
	}
}

const (
	RegisterIntenaFieldApbsaradcthres1highintenaShift = 28
	RegisterIntenaFieldApbsaradcthres1highintenaMask  = 0x10000000
)

// GetApbsaradcthres1highintena saradc thres1 high interrupt enable
func (r *RegisterIntenaType) GetApbsaradcthres1highintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldApbsaradcthres1highintenaMask) != 0
}

// SetApbsaradcthres1highintena saradc thres1 high interrupt enable
func (r *RegisterIntenaType) SetApbsaradcthres1highintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldApbsaradcthres1highintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldApbsaradcthres1highintenaMask)
	}
}

const (
	RegisterIntenaFieldApbsaradcthres0highintenaShift = 29
	RegisterIntenaFieldApbsaradcthres0highintenaMask  = 0x20000000
)

// GetApbsaradcthres0highintena saradc thres0 high interrupt enable
func (r *RegisterIntenaType) GetApbsaradcthres0highintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldApbsaradcthres0highintenaMask) != 0
}

// SetApbsaradcthres0highintena saradc thres0 high interrupt enable
func (r *RegisterIntenaType) SetApbsaradcthres0highintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldApbsaradcthres0highintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldApbsaradcthres0highintenaMask)
	}
}

const (
	RegisterIntenaFieldApbsaradc2doneintenaShift = 30
	RegisterIntenaFieldApbsaradc2doneintenaMask  = 0x40000000
)

// GetApbsaradc2doneintena saradc2 done interrupt enable
func (r *RegisterIntenaType) GetApbsaradc2doneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldApbsaradc2doneintenaMask) != 0
}

// SetApbsaradc2doneintena saradc2 done interrupt enable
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

// GetApbsaradc1doneintena saradc1 done interrupt enable
func (r *RegisterIntenaType) GetApbsaradc1doneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldApbsaradc1doneintenaMask) != 0
}

// SetApbsaradc1doneintena saradc1 done interrupt enable
func (r *RegisterIntenaType) SetApbsaradc1doneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldApbsaradc1doneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldApbsaradc1doneintenaMask)
	}
}

// RegisterIntrawType digital saradc int register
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
	RegisterIntrawFieldApbsaradcthres1lowintrawShift = 26
	RegisterIntrawFieldApbsaradcthres1lowintrawMask  = 0x4000000
)

// GetApbsaradcthres1lowintraw saradc thres1 low interrupt raw
func (r *RegisterIntrawType) GetApbsaradcthres1lowintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldApbsaradcthres1lowintrawMask) != 0
}

const (
	RegisterIntrawFieldApbsaradcthres0lowintrawShift = 27
	RegisterIntrawFieldApbsaradcthres0lowintrawMask  = 0x8000000
)

// GetApbsaradcthres0lowintraw saradc thres0 low interrupt raw
func (r *RegisterIntrawType) GetApbsaradcthres0lowintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldApbsaradcthres0lowintrawMask) != 0
}

const (
	RegisterIntrawFieldApbsaradcthres1highintrawShift = 28
	RegisterIntrawFieldApbsaradcthres1highintrawMask  = 0x10000000
)

// GetApbsaradcthres1highintraw saradc thres1 high interrupt raw
func (r *RegisterIntrawType) GetApbsaradcthres1highintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldApbsaradcthres1highintrawMask) != 0
}

const (
	RegisterIntrawFieldApbsaradcthres0highintrawShift = 29
	RegisterIntrawFieldApbsaradcthres0highintrawMask  = 0x20000000
)

// GetApbsaradcthres0highintraw saradc thres0 high interrupt raw
func (r *RegisterIntrawType) GetApbsaradcthres0highintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldApbsaradcthres0highintrawMask) != 0
}

const (
	RegisterIntrawFieldApbsaradc2doneintrawShift = 30
	RegisterIntrawFieldApbsaradc2doneintrawMask  = 0x40000000
)

// GetApbsaradc2doneintraw saradc2 done interrupt raw
func (r *RegisterIntrawType) GetApbsaradc2doneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldApbsaradc2doneintrawMask) != 0
}

const (
	RegisterIntrawFieldApbsaradc1doneintrawShift = 31
	RegisterIntrawFieldApbsaradc1doneintrawMask  = 0x80000000
)

// GetApbsaradc1doneintraw saradc1 done interrupt raw
func (r *RegisterIntrawType) GetApbsaradc1doneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldApbsaradc1doneintrawMask) != 0
}

// RegisterIntstType digital saradc int register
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
	RegisterIntstFieldApbsaradcthres1lowintstShift = 26
	RegisterIntstFieldApbsaradcthres1lowintstMask  = 0x4000000
)

// GetApbsaradcthres1lowintst saradc thres1 low interrupt state
func (r *RegisterIntstType) GetApbsaradcthres1lowintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldApbsaradcthres1lowintstMask) != 0
}

const (
	RegisterIntstFieldApbsaradcthres0lowintstShift = 27
	RegisterIntstFieldApbsaradcthres0lowintstMask  = 0x8000000
)

// GetApbsaradcthres0lowintst saradc thres0 low interrupt state
func (r *RegisterIntstType) GetApbsaradcthres0lowintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldApbsaradcthres0lowintstMask) != 0
}

const (
	RegisterIntstFieldApbsaradcthres1highintstShift = 28
	RegisterIntstFieldApbsaradcthres1highintstMask  = 0x10000000
)

// GetApbsaradcthres1highintst saradc thres1 high interrupt state
func (r *RegisterIntstType) GetApbsaradcthres1highintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldApbsaradcthres1highintstMask) != 0
}

const (
	RegisterIntstFieldApbsaradcthres0highintstShift = 29
	RegisterIntstFieldApbsaradcthres0highintstMask  = 0x20000000
)

// GetApbsaradcthres0highintst saradc thres0 high interrupt state
func (r *RegisterIntstType) GetApbsaradcthres0highintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldApbsaradcthres0highintstMask) != 0
}

const (
	RegisterIntstFieldApbsaradc2doneintstShift = 30
	RegisterIntstFieldApbsaradc2doneintstMask  = 0x40000000
)

// GetApbsaradc2doneintst saradc2 done interrupt state
func (r *RegisterIntstType) GetApbsaradc2doneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldApbsaradc2doneintstMask) != 0
}

const (
	RegisterIntstFieldApbsaradc1doneintstShift = 31
	RegisterIntstFieldApbsaradc1doneintstMask  = 0x80000000
)

// GetApbsaradc1doneintst saradc1 done interrupt state
func (r *RegisterIntstType) GetApbsaradc1doneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldApbsaradc1doneintstMask) != 0
}

// RegisterIntclrType digital saradc int register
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
	RegisterIntclrFieldApbsaradcthres1lowintclrShift = 26
	RegisterIntclrFieldApbsaradcthres1lowintclrMask  = 0x4000000
)

// SetApbsaradcthres1lowintclr saradc thres1 low interrupt clear
func (r *RegisterIntclrType) SetApbsaradcthres1lowintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldApbsaradcthres1lowintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldApbsaradcthres1lowintclrMask)
	}
}

const (
	RegisterIntclrFieldApbsaradcthres0lowintclrShift = 27
	RegisterIntclrFieldApbsaradcthres0lowintclrMask  = 0x8000000
)

// SetApbsaradcthres0lowintclr saradc thres0 low interrupt clear
func (r *RegisterIntclrType) SetApbsaradcthres0lowintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldApbsaradcthres0lowintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldApbsaradcthres0lowintclrMask)
	}
}

const (
	RegisterIntclrFieldApbsaradcthres1highintclrShift = 28
	RegisterIntclrFieldApbsaradcthres1highintclrMask  = 0x10000000
)

// SetApbsaradcthres1highintclr saradc thres1 high interrupt clear
func (r *RegisterIntclrType) SetApbsaradcthres1highintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldApbsaradcthres1highintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldApbsaradcthres1highintclrMask)
	}
}

const (
	RegisterIntclrFieldApbsaradcthres0highintclrShift = 29
	RegisterIntclrFieldApbsaradcthres0highintclrMask  = 0x20000000
)

// SetApbsaradcthres0highintclr saradc thres0 high interrupt clear
func (r *RegisterIntclrType) SetApbsaradcthres0highintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldApbsaradcthres0highintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldApbsaradcthres0highintclrMask)
	}
}

const (
	RegisterIntclrFieldApbsaradc2doneintclrShift = 30
	RegisterIntclrFieldApbsaradc2doneintclrMask  = 0x40000000
)

// SetApbsaradc2doneintclr saradc2 done interrupt clear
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

// SetApbsaradc1doneintclr saradc1 done interrupt clear
func (r *RegisterIntclrType) SetApbsaradc1doneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldApbsaradc1doneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldApbsaradc1doneintclrMask)
	}
}

// RegisterDmaconfType digital saradc configure register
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

// RegisterClkmconfType digital saradc configure register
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

// GetClkmdivnum Integral I2S clock divider value
func (r *RegisterClkmconfType) GetClkmdivnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkmconfFieldClkmdivnumMask) >> RegisterClkmconfFieldClkmdivnumShift)
}

// SetClkmdivnum Integral I2S clock divider value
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

// GetClken reg clk en
func (r *RegisterClkmconfType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkmconfFieldClkenMask) != 0
}

// SetClken reg clk en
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

// RegisterApbtsensctrlType digital tsens configure register
type RegisterApbtsensctrlType uint32

func (r *RegisterApbtsensctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApbtsensctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApbtsensctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApbtsensctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApbtsensctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApbtsensctrlFieldTsensoutShift = 0
	RegisterApbtsensctrlFieldTsensoutMask  = 0xff
)

// GetTsensout temperature sensor data out
func (r *RegisterApbtsensctrlType) GetTsensout() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApbtsensctrlFieldTsensoutMask) >> RegisterApbtsensctrlFieldTsensoutShift)
}

const (
	RegisterApbtsensctrlFieldTsensininvShift = 13
	RegisterApbtsensctrlFieldTsensininvMask  = 0x2000
)

// GetTsensininv invert temperature sensor data
func (r *RegisterApbtsensctrlType) GetTsensininv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbtsensctrlFieldTsensininvMask) != 0
}

// SetTsensininv invert temperature sensor data
func (r *RegisterApbtsensctrlType) SetTsensininv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbtsensctrlFieldTsensininvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbtsensctrlFieldTsensininvMask)
	}
}

const (
	RegisterApbtsensctrlFieldTsensclkdivShift = 14
	RegisterApbtsensctrlFieldTsensclkdivMask  = 0x3fc000
)

// GetTsensclkdiv temperature sensor clock divider
func (r *RegisterApbtsensctrlType) GetTsensclkdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApbtsensctrlFieldTsensclkdivMask) >> RegisterApbtsensctrlFieldTsensclkdivShift)
}

// SetTsensclkdiv temperature sensor clock divider
func (r *RegisterApbtsensctrlType) SetTsensclkdiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApbtsensctrlFieldTsensclkdivMask)|(uint32(value)<<RegisterApbtsensctrlFieldTsensclkdivShift))
}

const (
	RegisterApbtsensctrlFieldTsenspuShift = 22
	RegisterApbtsensctrlFieldTsenspuMask  = 0x400000
)

// GetTsenspu temperature sensor power up
func (r *RegisterApbtsensctrlType) GetTsenspu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbtsensctrlFieldTsenspuMask) != 0
}

// SetTsenspu temperature sensor power up
func (r *RegisterApbtsensctrlType) SetTsenspu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbtsensctrlFieldTsenspuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbtsensctrlFieldTsenspuMask)
	}
}

// RegisterTsensctrl2Type digital tsens configure register
type RegisterTsensctrl2Type uint32

func (r *RegisterTsensctrl2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTsensctrl2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTsensctrl2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTsensctrl2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTsensctrl2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTsensctrl2FieldTsensxpdwaitShift = 0
	RegisterTsensctrl2FieldTsensxpdwaitMask  = 0xfff
)

// GetTsensxpdwait the time that power up tsens need wait
func (r *RegisterTsensctrl2Type) GetTsensxpdwait() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTsensctrl2FieldTsensxpdwaitMask) >> RegisterTsensctrl2FieldTsensxpdwaitShift)
}

// SetTsensxpdwait the time that power up tsens need wait
func (r *RegisterTsensctrl2Type) SetTsensxpdwait(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTsensctrl2FieldTsensxpdwaitMask)|(uint32(value)<<RegisterTsensctrl2FieldTsensxpdwaitShift))
}

const (
	RegisterTsensctrl2FieldTsensxpdforceShift = 12
	RegisterTsensctrl2FieldTsensxpdforceMask  = 0x3000
)

// GetTsensxpdforce force power up tsens
func (r *RegisterTsensctrl2Type) GetTsensxpdforce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTsensctrl2FieldTsensxpdforceMask) >> RegisterTsensctrl2FieldTsensxpdforceShift)
}

// SetTsensxpdforce force power up tsens
func (r *RegisterTsensctrl2Type) SetTsensxpdforce(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTsensctrl2FieldTsensxpdforceMask)|(uint32(value)<<RegisterTsensctrl2FieldTsensxpdforceShift))
}

const (
	RegisterTsensctrl2FieldTsensclkinvShift = 14
	RegisterTsensctrl2FieldTsensclkinvMask  = 0x4000
)

// GetTsensclkinv inv tsens clk
func (r *RegisterTsensctrl2Type) GetTsensclkinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTsensctrl2FieldTsensclkinvMask) != 0
}

// SetTsensclkinv inv tsens clk
func (r *RegisterTsensctrl2Type) SetTsensclkinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTsensctrl2FieldTsensclkinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTsensctrl2FieldTsensclkinvMask)
	}
}

const (
	RegisterTsensctrl2FieldTsensclkselShift = 15
	RegisterTsensctrl2FieldTsensclkselMask  = 0x8000
)

// GetTsensclksel tsens clk select
func (r *RegisterTsensctrl2Type) GetTsensclksel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTsensctrl2FieldTsensclkselMask) != 0
}

// SetTsensclksel tsens clk select
func (r *RegisterTsensctrl2Type) SetTsensclksel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTsensctrl2FieldTsensclkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTsensctrl2FieldTsensclkselMask)
	}
}

// RegisterCaliType digital saradc configure register
type RegisterCaliType uint32

func (r *RegisterCaliType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCaliType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCaliType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCaliType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCaliType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCaliFieldApbsaradccalicfgShift = 0
	RegisterCaliFieldApbsaradccalicfgMask  = 0x1ffff
)

// GetApbsaradccalicfg saradc cali factor
func (r *RegisterCaliType) GetApbsaradccalicfg() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCaliFieldApbsaradccalicfgMask) >> RegisterCaliFieldApbsaradccalicfgShift)
}

// SetApbsaradccalicfg saradc cali factor
func (r *RegisterCaliType) SetApbsaradccalicfg(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCaliFieldApbsaradccalicfgMask)|(uint32(value)<<RegisterCaliFieldApbsaradccalicfgShift))
}

// RegisterCtrldateType version
type RegisterCtrldateType uint32

func (r *RegisterCtrldateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrldateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrldateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrldateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrldateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrldateFieldDateShift = 0
	RegisterCtrldateFieldDateMask  = 0xffffffff
)

// GetDate version
func (r *RegisterCtrldateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCtrldateFieldDateMask) >> RegisterCtrldateFieldDateShift)
}

// SetDate version
func (r *RegisterCtrldateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrldateFieldDateMask)|(uint32(value)<<RegisterCtrldateFieldDateShift))
}
