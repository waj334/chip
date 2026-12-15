//go:build xtensa && lx7 && esp32s2

package apb_saradc

import (
	"unsafe"
	"volatile"
)

var (
	ApbSaradc = (*_apbSaradc)(unsafe.Pointer(uintptr(0x3f440000)))
)

type _apbSaradc struct {
	Ctrl         RegisterCtrlType
	Ctrl2        RegisterCtrl2Type
	Fsm          RegisterFsmType
	Fsmwait      RegisterFsmwaitType
	Sar1status   RegisterSar1statusType
	Sar2status   RegisterSar2statusType
	Sar1patttab1 RegisterSar1patttab1Type
	Sar1patttab2 RegisterSar1patttab2Type
	Sar1patttab3 RegisterSar1patttab3Type
	Sar1patttab4 RegisterSar1patttab4Type
	Sar2patttab1 RegisterSar2patttab1Type
	Sar2patttab2 RegisterSar2patttab2Type
	Sar2patttab3 RegisterSar2patttab3Type
	Sar2patttab4 RegisterSar2patttab4Type
	Arbctrl      RegisterArbctrlType
	Filterctrl   RegisterFilterctrlType
	Filterstatus RegisterFilterstatusType
	Thresctrl    RegisterThresctrlType
	Intena       RegisterIntenaType
	Intraw       RegisterIntrawType
	Intst        RegisterIntstType
	Intclr       RegisterIntclrType
	Dmaconf      RegisterDmaconfType
	Clkmconf     RegisterClkmconfType
	Apbdacctrl   RegisterApbdacctrlType
	_            [920]byte
	Apbctrldate  RegisterApbctrldateType
}

// RegisterCtrlType DIG ADC common configuration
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
	RegisterCtrlFieldStartforceShift = 0
	RegisterCtrlFieldStartforceMask  = 0x1
)

// GetStartforce 0: select FSM to start SAR ADC. 1: select software to start SAR ADC.
func (r *RegisterCtrlType) GetStartforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldStartforceMask) != 0
}

// SetStartforce 0: select FSM to start SAR ADC. 1: select software to start SAR ADC.
func (r *RegisterCtrlType) SetStartforce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldStartforceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldStartforceMask)
	}
}

const (
	RegisterCtrlFieldStartShift = 1
	RegisterCtrlFieldStartMask  = 0x2
)

// GetStart Start SAR ADC by software.
func (r *RegisterCtrlType) GetStart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldStartMask) != 0
}

// SetStart Start SAR ADC by software.
func (r *RegisterCtrlType) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldStartMask)
	}
}

const (
	RegisterCtrlFieldWorkmodeShift = 3
	RegisterCtrlFieldWorkmodeMask  = 0x18
)

// GetWorkmode 0: single-channel scan mode. 1: double-channel scan mode. 2: alternate-channel scan mode.
func (r *RegisterCtrlType) GetWorkmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldWorkmodeMask) >> RegisterCtrlFieldWorkmodeShift)
}

// SetWorkmode 0: single-channel scan mode. 1: double-channel scan mode. 2: alternate-channel scan mode.
func (r *RegisterCtrlType) SetWorkmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldWorkmodeMask)|(uint32(value)<<RegisterCtrlFieldWorkmodeShift))
}

const (
	RegisterCtrlFieldSarselShift = 5
	RegisterCtrlFieldSarselMask  = 0x20
)

// GetSarsel 0: select SAR ADC1. 1: select SAR ADC2, only work for single-channel scan mode.
func (r *RegisterCtrlType) GetSarsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSarselMask) != 0
}

// SetSarsel 0: select SAR ADC1. 1: select SAR ADC2, only work for single-channel scan mode.
func (r *RegisterCtrlType) SetSarsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldSarselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSarselMask)
	}
}

const (
	RegisterCtrlFieldSarclkgatedShift = 6
	RegisterCtrlFieldSarclkgatedMask  = 0x40
)

// GetSarclkgated SAR clock gate enable bit.
func (r *RegisterCtrlType) GetSarclkgated() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSarclkgatedMask) != 0
}

// SetSarclkgated SAR clock gate enable bit.
func (r *RegisterCtrlType) SetSarclkgated(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldSarclkgatedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSarclkgatedMask)
	}
}

const (
	RegisterCtrlFieldSarclkdivShift = 7
	RegisterCtrlFieldSarclkdivMask  = 0x7f80
)

// GetSarclkdiv SAR clock divider
func (r *RegisterCtrlType) GetSarclkdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSarclkdivMask) >> RegisterCtrlFieldSarclkdivShift)
}

// SetSarclkdiv SAR clock divider
func (r *RegisterCtrlType) SetSarclkdiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSarclkdivMask)|(uint32(value)<<RegisterCtrlFieldSarclkdivShift))
}

const (
	RegisterCtrlFieldSar1pattlenShift = 15
	RegisterCtrlFieldSar1pattlenMask  = 0x78000
)

// GetSar1pattlen 0 ~ 15 means length 1 ~ 16
func (r *RegisterCtrlType) GetSar1pattlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSar1pattlenMask) >> RegisterCtrlFieldSar1pattlenShift)
}

// SetSar1pattlen 0 ~ 15 means length 1 ~ 16
func (r *RegisterCtrlType) SetSar1pattlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSar1pattlenMask)|(uint32(value)<<RegisterCtrlFieldSar1pattlenShift))
}

const (
	RegisterCtrlFieldSar2pattlenShift = 19
	RegisterCtrlFieldSar2pattlenMask  = 0x780000
)

// GetSar2pattlen 0 ~ 15 means length 1 ~ 16
func (r *RegisterCtrlType) GetSar2pattlen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSar2pattlenMask) >> RegisterCtrlFieldSar2pattlenShift)
}

// SetSar2pattlen 0 ~ 15 means length 1 ~ 16
func (r *RegisterCtrlType) SetSar2pattlen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSar2pattlenMask)|(uint32(value)<<RegisterCtrlFieldSar2pattlenShift))
}

const (
	RegisterCtrlFieldSar1pattpclearShift = 23
	RegisterCtrlFieldSar1pattpclearMask  = 0x800000
)

// GetSar1pattpclear Clear the pointer of pattern table for DIG ADC1 CTRL.
func (r *RegisterCtrlType) GetSar1pattpclear() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSar1pattpclearMask) != 0
}

// SetSar1pattpclear Clear the pointer of pattern table for DIG ADC1 CTRL.
func (r *RegisterCtrlType) SetSar1pattpclear(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldSar1pattpclearMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSar1pattpclearMask)
	}
}

const (
	RegisterCtrlFieldSar2pattpclearShift = 24
	RegisterCtrlFieldSar2pattpclearMask  = 0x1000000
)

// GetSar2pattpclear Clear the pointer of pattern table for DIG ADC2 CTRL.
func (r *RegisterCtrlType) GetSar2pattpclear() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSar2pattpclearMask) != 0
}

// SetSar2pattpclear Clear the pointer of pattern table for DIG ADC2 CTRL.
func (r *RegisterCtrlType) SetSar2pattpclear(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldSar2pattpclearMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSar2pattpclearMask)
	}
}

const (
	RegisterCtrlFieldDatasarselShift = 25
	RegisterCtrlFieldDatasarselMask  = 0x2000000
)

// GetDatasarsel 1: sar_sel will be coded to the MSB of the 16-bit output data, in this case the resolution should not be larger than 11 bits.
func (r *RegisterCtrlType) GetDatasarsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldDatasarselMask) != 0
}

// SetDatasarsel 1: sar_sel will be coded to the MSB of the 16-bit output data, in this case the resolution should not be larger than 11 bits.
func (r *RegisterCtrlType) SetDatasarsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldDatasarselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldDatasarselMask)
	}
}

const (
	RegisterCtrlFieldDatatoi2sShift = 26
	RegisterCtrlFieldDatatoi2sMask  = 0x4000000
)

// GetDatatoi2s 1: I2S input data is from SAR ADC (for DMA), 0: I2S input data is from GPIO matrix
func (r *RegisterCtrlType) GetDatatoi2s() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldDatatoi2sMask) != 0
}

// SetDatatoi2s 1: I2S input data is from SAR ADC (for DMA), 0: I2S input data is from GPIO matrix
func (r *RegisterCtrlType) SetDatatoi2s(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldDatatoi2sMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldDatatoi2sMask)
	}
}

const (
	RegisterCtrlFieldXpdsarforceShift = 27
	RegisterCtrlFieldXpdsarforceMask  = 0x18000000
)

// GetXpdsarforce Force option to xpd sar blocks.
func (r *RegisterCtrlType) GetXpdsarforce() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldXpdsarforceMask) >> RegisterCtrlFieldXpdsarforceShift)
}

// SetXpdsarforce Force option to xpd sar blocks.
func (r *RegisterCtrlType) SetXpdsarforce(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldXpdsarforceMask)|(uint32(value)<<RegisterCtrlFieldXpdsarforceShift))
}

const (
	RegisterCtrlFieldWaitarbcycleShift = 30
	RegisterCtrlFieldWaitarbcycleMask  = 0xc0000000
)

// GetWaitarbcycle Wait arbit signal stable after sar_done.
func (r *RegisterCtrlType) GetWaitarbcycle() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldWaitarbcycleMask) >> RegisterCtrlFieldWaitarbcycleShift)
}

// SetWaitarbcycle Wait arbit signal stable after sar_done.
func (r *RegisterCtrlType) SetWaitarbcycle(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldWaitarbcycleMask)|(uint32(value)<<RegisterCtrlFieldWaitarbcycleShift))
}

// RegisterCtrl2Type DIG ADC common configuration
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
	RegisterCtrl2FieldMeasnumlimitShift = 0
	RegisterCtrl2FieldMeasnumlimitMask  = 0x1
)

// GetMeasnumlimit Enable limit times of SAR ADC sample.
func (r *RegisterCtrl2Type) GetMeasnumlimit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldMeasnumlimitMask) != 0
}

// SetMeasnumlimit Enable limit times of SAR ADC sample.
func (r *RegisterCtrl2Type) SetMeasnumlimit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl2FieldMeasnumlimitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldMeasnumlimitMask)
	}
}

const (
	RegisterCtrl2FieldMaxmeasnumShift = 1
	RegisterCtrl2FieldMaxmeasnumMask  = 0x1fe
)

// GetMaxmeasnum Set maximum conversion number.
func (r *RegisterCtrl2Type) GetMaxmeasnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldMaxmeasnumMask) >> RegisterCtrl2FieldMaxmeasnumShift)
}

// SetMaxmeasnum Set maximum conversion number.
func (r *RegisterCtrl2Type) SetMaxmeasnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldMaxmeasnumMask)|(uint32(value)<<RegisterCtrl2FieldMaxmeasnumShift))
}

const (
	RegisterCtrl2FieldSar1invShift = 9
	RegisterCtrl2FieldSar1invMask  = 0x200
)

// GetSar1inv 1: data to DIG ADC1 CTRL is inverted, otherwise not.
func (r *RegisterCtrl2Type) GetSar1inv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldSar1invMask) != 0
}

// SetSar1inv 1: data to DIG ADC1 CTRL is inverted, otherwise not.
func (r *RegisterCtrl2Type) SetSar1inv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl2FieldSar1invMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldSar1invMask)
	}
}

const (
	RegisterCtrl2FieldSar2invShift = 10
	RegisterCtrl2FieldSar2invMask  = 0x400
)

// GetSar2inv 1: data to DIG ADC2 CTRL is inverted, otherwise not.
func (r *RegisterCtrl2Type) GetSar2inv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldSar2invMask) != 0
}

// SetSar2inv 1: data to DIG ADC2 CTRL is inverted, otherwise not.
func (r *RegisterCtrl2Type) SetSar2inv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl2FieldSar2invMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldSar2invMask)
	}
}

const (
	RegisterCtrl2FieldTimerselShift = 11
	RegisterCtrl2FieldTimerselMask  = 0x800
)

// GetTimersel 1: select saradc timer 0: i2s_ws trigger
func (r *RegisterCtrl2Type) GetTimersel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldTimerselMask) != 0
}

// SetTimersel 1: select saradc timer 0: i2s_ws trigger
func (r *RegisterCtrl2Type) SetTimersel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl2FieldTimerselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldTimerselMask)
	}
}

const (
	RegisterCtrl2FieldTimertargetShift = 12
	RegisterCtrl2FieldTimertargetMask  = 0xfff000
)

// GetTimertarget Set SAR ADC timer target.
func (r *RegisterCtrl2Type) GetTimertarget() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldTimertargetMask) >> RegisterCtrl2FieldTimertargetShift)
}

// SetTimertarget Set SAR ADC timer target.
func (r *RegisterCtrl2Type) SetTimertarget(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldTimertargetMask)|(uint32(value)<<RegisterCtrl2FieldTimertargetShift))
}

const (
	RegisterCtrl2FieldTimerenShift = 24
	RegisterCtrl2FieldTimerenMask  = 0x1000000
)

// GetTimeren Enable SAR ADC timer trigger.
func (r *RegisterCtrl2Type) GetTimeren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrl2FieldTimerenMask) != 0
}

// SetTimeren Enable SAR ADC timer trigger.
func (r *RegisterCtrl2Type) SetTimeren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrl2FieldTimerenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrl2FieldTimerenMask)
	}
}

// RegisterFsmType digital adc control register
type RegisterFsmType uint32

func (r *RegisterFsmType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFsmType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFsmType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFsmType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFsmType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFsmFieldSamplenumShift = 16
	RegisterFsmFieldSamplenumMask  = 0xff0000
)

// GetSamplenum sample number
func (r *RegisterFsmType) GetSamplenum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFsmFieldSamplenumMask) >> RegisterFsmFieldSamplenumShift)
}

// SetSamplenum sample number
func (r *RegisterFsmType) SetSamplenum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFsmFieldSamplenumMask)|(uint32(value)<<RegisterFsmFieldSamplenumShift))
}

const (
	RegisterFsmFieldSamplecycleShift = 24
	RegisterFsmFieldSamplecycleMask  = 0xff000000
)

// GetSamplecycle sample cycles
func (r *RegisterFsmType) GetSamplecycle() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFsmFieldSamplecycleMask) >> RegisterFsmFieldSamplecycleShift)
}

// SetSamplecycle sample cycles
func (r *RegisterFsmType) SetSamplecycle(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFsmFieldSamplecycleMask)|(uint32(value)<<RegisterFsmFieldSamplecycleShift))
}

// RegisterFsmwaitType configure saradc fsm internal parameter base on test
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
	RegisterFsmwaitFieldXpdwaitShift = 0
	RegisterFsmwaitFieldXpdwaitMask  = 0xff
)

// GetXpdwait xpd wait
func (r *RegisterFsmwaitType) GetXpdwait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFsmwaitFieldXpdwaitMask) >> RegisterFsmwaitFieldXpdwaitShift)
}

// SetXpdwait xpd wait
func (r *RegisterFsmwaitType) SetXpdwait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFsmwaitFieldXpdwaitMask)|(uint32(value)<<RegisterFsmwaitFieldXpdwaitShift))
}

const (
	RegisterFsmwaitFieldRstbwaitShift = 8
	RegisterFsmwaitFieldRstbwaitMask  = 0xff00
)

// GetRstbwait reset time
func (r *RegisterFsmwaitType) GetRstbwait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFsmwaitFieldRstbwaitMask) >> RegisterFsmwaitFieldRstbwaitShift)
}

// SetRstbwait reset time
func (r *RegisterFsmwaitType) SetRstbwait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFsmwaitFieldRstbwaitMask)|(uint32(value)<<RegisterFsmwaitFieldRstbwaitShift))
}

const (
	RegisterFsmwaitFieldStandbywaitShift = 16
	RegisterFsmwaitFieldStandbywaitMask  = 0xff0000
)

// GetStandbywait standby wait
func (r *RegisterFsmwaitType) GetStandbywait() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFsmwaitFieldStandbywaitMask) >> RegisterFsmwaitFieldStandbywaitShift)
}

// SetStandbywait standby wait
func (r *RegisterFsmwaitType) SetStandbywait(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFsmwaitFieldStandbywaitMask)|(uint32(value)<<RegisterFsmwaitFieldStandbywaitShift))
}

// RegisterSar1statusType digital adc1 status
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
	RegisterSar1statusFieldSar1statusShift = 0
	RegisterSar1statusFieldSar1statusMask  = 0xffffffff
)

// GetSar1status digital adc1 status
func (r *RegisterSar1statusType) GetSar1status() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSar1statusFieldSar1statusMask) >> RegisterSar1statusFieldSar1statusShift)
}

// RegisterSar2statusType digital adc2 status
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
	RegisterSar2statusFieldSar2statusShift = 0
	RegisterSar2statusFieldSar2statusMask  = 0xffffffff
)

// GetSar2status digital adc2 status
func (r *RegisterSar2statusType) GetSar2status() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSar2statusFieldSar2statusMask) >> RegisterSar2statusFieldSar2statusShift)
}

// RegisterSar1patttab1Type item 0 ~ 3 for pattern table 1 (each item one byte)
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
	RegisterSar1patttab1FieldSar1patttab1Shift = 0
	RegisterSar1patttab1FieldSar1patttab1Mask  = 0xffffffff
)

// GetSar1patttab1 item 0 ~ 3 for pattern table 1 (each item one byte)
func (r *RegisterSar1patttab1Type) GetSar1patttab1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSar1patttab1FieldSar1patttab1Mask) >> RegisterSar1patttab1FieldSar1patttab1Shift)
}

// SetSar1patttab1 item 0 ~ 3 for pattern table 1 (each item one byte)
func (r *RegisterSar1patttab1Type) SetSar1patttab1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSar1patttab1FieldSar1patttab1Mask)|(uint32(value)<<RegisterSar1patttab1FieldSar1patttab1Shift))
}

// RegisterSar1patttab2Type Item 4 ~ 7 for pattern table 1 (each item one byte)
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
	RegisterSar1patttab2FieldSar1patttab2Shift = 0
	RegisterSar1patttab2FieldSar1patttab2Mask  = 0xffffffff
)

// GetSar1patttab2 Item 4 ~ 7 for pattern table 1 (each item one byte)
func (r *RegisterSar1patttab2Type) GetSar1patttab2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSar1patttab2FieldSar1patttab2Mask) >> RegisterSar1patttab2FieldSar1patttab2Shift)
}

// SetSar1patttab2 Item 4 ~ 7 for pattern table 1 (each item one byte)
func (r *RegisterSar1patttab2Type) SetSar1patttab2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSar1patttab2FieldSar1patttab2Mask)|(uint32(value)<<RegisterSar1patttab2FieldSar1patttab2Shift))
}

// RegisterSar1patttab3Type Item 8 ~ 11 for pattern table 1 (each item one byte)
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
	RegisterSar1patttab3FieldSar1patttab3Shift = 0
	RegisterSar1patttab3FieldSar1patttab3Mask  = 0xffffffff
)

// GetSar1patttab3 Item 8 ~ 11 for pattern table 1 (each item one byte)
func (r *RegisterSar1patttab3Type) GetSar1patttab3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSar1patttab3FieldSar1patttab3Mask) >> RegisterSar1patttab3FieldSar1patttab3Shift)
}

// SetSar1patttab3 Item 8 ~ 11 for pattern table 1 (each item one byte)
func (r *RegisterSar1patttab3Type) SetSar1patttab3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSar1patttab3FieldSar1patttab3Mask)|(uint32(value)<<RegisterSar1patttab3FieldSar1patttab3Shift))
}

// RegisterSar1patttab4Type Item 12 ~ 15 for pattern table 1 (each item one byte)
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
	RegisterSar1patttab4FieldSar1patttab4Shift = 0
	RegisterSar1patttab4FieldSar1patttab4Mask  = 0xffffffff
)

// GetSar1patttab4 Item 12 ~ 15 for pattern table 1 (each item one byte)
func (r *RegisterSar1patttab4Type) GetSar1patttab4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSar1patttab4FieldSar1patttab4Mask) >> RegisterSar1patttab4FieldSar1patttab4Shift)
}

// SetSar1patttab4 Item 12 ~ 15 for pattern table 1 (each item one byte)
func (r *RegisterSar1patttab4Type) SetSar1patttab4(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSar1patttab4FieldSar1patttab4Mask)|(uint32(value)<<RegisterSar1patttab4FieldSar1patttab4Shift))
}

// RegisterSar2patttab1Type item 0 ~ 3 for pattern table 2 (each item one byte)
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
	RegisterSar2patttab1FieldSar2patttab1Shift = 0
	RegisterSar2patttab1FieldSar2patttab1Mask  = 0xffffffff
)

// GetSar2patttab1 item 0 ~ 3 for pattern table 2 (each item one byte)
func (r *RegisterSar2patttab1Type) GetSar2patttab1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSar2patttab1FieldSar2patttab1Mask) >> RegisterSar2patttab1FieldSar2patttab1Shift)
}

// SetSar2patttab1 item 0 ~ 3 for pattern table 2 (each item one byte)
func (r *RegisterSar2patttab1Type) SetSar2patttab1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSar2patttab1FieldSar2patttab1Mask)|(uint32(value)<<RegisterSar2patttab1FieldSar2patttab1Shift))
}

// RegisterSar2patttab2Type Item 4 ~ 7 for pattern table 2 (each item one byte)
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
	RegisterSar2patttab2FieldSar2patttab2Shift = 0
	RegisterSar2patttab2FieldSar2patttab2Mask  = 0xffffffff
)

// GetSar2patttab2 Item 4 ~ 7 for pattern table 2 (each item one byte)
func (r *RegisterSar2patttab2Type) GetSar2patttab2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSar2patttab2FieldSar2patttab2Mask) >> RegisterSar2patttab2FieldSar2patttab2Shift)
}

// SetSar2patttab2 Item 4 ~ 7 for pattern table 2 (each item one byte)
func (r *RegisterSar2patttab2Type) SetSar2patttab2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSar2patttab2FieldSar2patttab2Mask)|(uint32(value)<<RegisterSar2patttab2FieldSar2patttab2Shift))
}

// RegisterSar2patttab3Type Item 8 ~ 11 for pattern table 2 (each item one byte)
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
	RegisterSar2patttab3FieldSar2patttab3Shift = 0
	RegisterSar2patttab3FieldSar2patttab3Mask  = 0xffffffff
)

// GetSar2patttab3 Item 8 ~ 11 for pattern table 2 (each item one byte)
func (r *RegisterSar2patttab3Type) GetSar2patttab3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSar2patttab3FieldSar2patttab3Mask) >> RegisterSar2patttab3FieldSar2patttab3Shift)
}

// SetSar2patttab3 Item 8 ~ 11 for pattern table 2 (each item one byte)
func (r *RegisterSar2patttab3Type) SetSar2patttab3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSar2patttab3FieldSar2patttab3Mask)|(uint32(value)<<RegisterSar2patttab3FieldSar2patttab3Shift))
}

// RegisterSar2patttab4Type Item 12 ~ 15 for pattern table 2 (each item one byte)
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
	RegisterSar2patttab4FieldSar2patttab4Shift = 0
	RegisterSar2patttab4FieldSar2patttab4Mask  = 0xffffffff
)

// GetSar2patttab4 Item 12 ~ 15 for pattern table 2 (each item one byte)
func (r *RegisterSar2patttab4Type) GetSar2patttab4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSar2patttab4FieldSar2patttab4Mask) >> RegisterSar2patttab4FieldSar2patttab4Shift)
}

// SetSar2patttab4 Item 12 ~ 15 for pattern table 2 (each item one byte)
func (r *RegisterSar2patttab4Type) SetSar2patttab4(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSar2patttab4FieldSar2patttab4Mask)|(uint32(value)<<RegisterSar2patttab4FieldSar2patttab4Shift))
}

// RegisterArbctrlType Configure the settings of DIG ADC2 arbiter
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

// GetAdcarbapbforce ADC2 arbiter forces to enable DIG ADC2 CTRL.
func (r *RegisterArbctrlType) GetAdcarbapbforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterArbctrlFieldAdcarbapbforceMask) != 0
}

// SetAdcarbapbforce ADC2 arbiter forces to enable DIG ADC2 CTRL.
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

// GetAdcarbrtcforce ADC2 arbiter forces to enable RTC ADC2 CTRL.
func (r *RegisterArbctrlType) GetAdcarbrtcforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterArbctrlFieldAdcarbrtcforceMask) != 0
}

// SetAdcarbrtcforce ADC2 arbiter forces to enable RTC ADC2 CTRL.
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

// GetAdcarbwififorce ADC2 arbiter forces to enable PWDET/PKDET CTRL.
func (r *RegisterArbctrlType) GetAdcarbwififorce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterArbctrlFieldAdcarbwififorceMask) != 0
}

// SetAdcarbwififorce ADC2 arbiter forces to enable PWDET/PKDET CTRL.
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

// GetAdcarbgrantforce ADC2 arbiter force grant.
func (r *RegisterArbctrlType) GetAdcarbgrantforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterArbctrlFieldAdcarbgrantforceMask) != 0
}

// SetAdcarbgrantforce ADC2 arbiter force grant.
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

// GetAdcarbapbpriority Set DIG ADC2 CTRL priority.
func (r *RegisterArbctrlType) GetAdcarbapbpriority() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterArbctrlFieldAdcarbapbpriorityMask) >> RegisterArbctrlFieldAdcarbapbpriorityShift)
}

// SetAdcarbapbpriority Set DIG ADC2 CTRL priority.
func (r *RegisterArbctrlType) SetAdcarbapbpriority(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterArbctrlFieldAdcarbapbpriorityMask)|(uint32(value)<<RegisterArbctrlFieldAdcarbapbpriorityShift))
}

const (
	RegisterArbctrlFieldAdcarbrtcpriorityShift = 8
	RegisterArbctrlFieldAdcarbrtcpriorityMask  = 0x300
)

// GetAdcarbrtcpriority Set RTC ADC2 CTRL priority.
func (r *RegisterArbctrlType) GetAdcarbrtcpriority() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterArbctrlFieldAdcarbrtcpriorityMask) >> RegisterArbctrlFieldAdcarbrtcpriorityShift)
}

// SetAdcarbrtcpriority Set RTC ADC2 CTRL priority.
func (r *RegisterArbctrlType) SetAdcarbrtcpriority(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterArbctrlFieldAdcarbrtcpriorityMask)|(uint32(value)<<RegisterArbctrlFieldAdcarbrtcpriorityShift))
}

const (
	RegisterArbctrlFieldAdcarbwifipriorityShift = 10
	RegisterArbctrlFieldAdcarbwifipriorityMask  = 0xc00
)

// GetAdcarbwifipriority Set PWDET/PKDET CTRL priority.
func (r *RegisterArbctrlType) GetAdcarbwifipriority() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterArbctrlFieldAdcarbwifipriorityMask) >> RegisterArbctrlFieldAdcarbwifipriorityShift)
}

// SetAdcarbwifipriority Set PWDET/PKDET CTRL priority.
func (r *RegisterArbctrlType) SetAdcarbwifipriority(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterArbctrlFieldAdcarbwifipriorityMask)|(uint32(value)<<RegisterArbctrlFieldAdcarbwifipriorityShift))
}

const (
	RegisterArbctrlFieldAdcarbfixpriorityShift = 12
	RegisterArbctrlFieldAdcarbfixpriorityMask  = 0x1000
)

// GetAdcarbfixpriority ADC2 arbiter uses fixed priority.
func (r *RegisterArbctrlType) GetAdcarbfixpriority() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterArbctrlFieldAdcarbfixpriorityMask) != 0
}

// SetAdcarbfixpriority ADC2 arbiter uses fixed priority.
func (r *RegisterArbctrlType) SetAdcarbfixpriority(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterArbctrlFieldAdcarbfixpriorityMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterArbctrlFieldAdcarbfixpriorityMask)
	}
}

// RegisterFilterctrlType Configure the settings of DIG ADC2 filter
type RegisterFilterctrlType uint32

func (r *RegisterFilterctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFilterctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFilterctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFilterctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFilterctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFilterctrlFieldAdc2filterresetShift = 0
	RegisterFilterctrlFieldAdc2filterresetMask  = 0x1
)

// GetAdc2filterreset Reset ADC2 filter.
func (r *RegisterFilterctrlType) GetAdc2filterreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFilterctrlFieldAdc2filterresetMask) != 0
}

// SetAdc2filterreset Reset ADC2 filter.
func (r *RegisterFilterctrlType) SetAdc2filterreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFilterctrlFieldAdc2filterresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFilterctrlFieldAdc2filterresetMask)
	}
}

const (
	RegisterFilterctrlFieldAdc1filterresetShift = 1
	RegisterFilterctrlFieldAdc1filterresetMask  = 0x2
)

// GetAdc1filterreset Reset ADC1 filter.
func (r *RegisterFilterctrlType) GetAdc1filterreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFilterctrlFieldAdc1filterresetMask) != 0
}

// SetAdc1filterreset Reset ADC1 filter.
func (r *RegisterFilterctrlType) SetAdc1filterreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFilterctrlFieldAdc1filterresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFilterctrlFieldAdc1filterresetMask)
	}
}

const (
	RegisterFilterctrlFieldAdc2filterfactorShift = 16
	RegisterFilterctrlFieldAdc2filterfactorMask  = 0x7f0000
)

// GetAdc2filterfactor Set filter factor for DIG ADC2 CRTL.
func (r *RegisterFilterctrlType) GetAdc2filterfactor() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFilterctrlFieldAdc2filterfactorMask) >> RegisterFilterctrlFieldAdc2filterfactorShift)
}

// SetAdc2filterfactor Set filter factor for DIG ADC2 CRTL.
func (r *RegisterFilterctrlType) SetAdc2filterfactor(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFilterctrlFieldAdc2filterfactorMask)|(uint32(value)<<RegisterFilterctrlFieldAdc2filterfactorShift))
}

const (
	RegisterFilterctrlFieldAdc1filterfactorShift = 23
	RegisterFilterctrlFieldAdc1filterfactorMask  = 0x3f800000
)

// GetAdc1filterfactor Set filter factor for DIG ADC1 CRTL.
func (r *RegisterFilterctrlType) GetAdc1filterfactor() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFilterctrlFieldAdc1filterfactorMask) >> RegisterFilterctrlFieldAdc1filterfactorShift)
}

// SetAdc1filterfactor Set filter factor for DIG ADC1 CRTL.
func (r *RegisterFilterctrlType) SetAdc1filterfactor(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFilterctrlFieldAdc1filterfactorMask)|(uint32(value)<<RegisterFilterctrlFieldAdc1filterfactorShift))
}

const (
	RegisterFilterctrlFieldAdc2filterenShift = 30
	RegisterFilterctrlFieldAdc2filterenMask  = 0x40000000
)

// GetAdc2filteren Enable DIG ADC2 CRTL filter.
func (r *RegisterFilterctrlType) GetAdc2filteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFilterctrlFieldAdc2filterenMask) != 0
}

// SetAdc2filteren Enable DIG ADC2 CRTL filter.
func (r *RegisterFilterctrlType) SetAdc2filteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFilterctrlFieldAdc2filterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFilterctrlFieldAdc2filterenMask)
	}
}

const (
	RegisterFilterctrlFieldAdc1filterenShift = 31
	RegisterFilterctrlFieldAdc1filterenMask  = 0x80000000
)

// GetAdc1filteren Enable DIG ADC1 CRTL filter.
func (r *RegisterFilterctrlType) GetAdc1filteren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFilterctrlFieldAdc1filterenMask) != 0
}

// SetAdc1filteren Enable DIG ADC1 CRTL filter.
func (r *RegisterFilterctrlType) SetAdc1filteren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFilterctrlFieldAdc1filterenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFilterctrlFieldAdc1filterenMask)
	}
}

// RegisterFilterstatusType Data status of DIG ADC2 filter
type RegisterFilterstatusType uint32

func (r *RegisterFilterstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFilterstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFilterstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFilterstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFilterstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFilterstatusFieldAdc2filterdataShift = 0
	RegisterFilterstatusFieldAdc2filterdataMask  = 0xffff
)

// GetAdc2filterdata ADC2 filter data.
func (r *RegisterFilterstatusType) GetAdc2filterdata() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFilterstatusFieldAdc2filterdataMask) >> RegisterFilterstatusFieldAdc2filterdataShift)
}

const (
	RegisterFilterstatusFieldAdc1filterdataShift = 16
	RegisterFilterstatusFieldAdc1filterdataMask  = 0xffff0000
)

// GetAdc1filterdata ADC1 filter data.
func (r *RegisterFilterstatusType) GetAdc1filterdata() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFilterstatusFieldAdc1filterdataMask) >> RegisterFilterstatusFieldAdc1filterdataShift)
}

// RegisterThresctrlType Configure monitor threshold for DIG ADC2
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
	RegisterThresctrlFieldClkenShift = 0
	RegisterThresctrlFieldClkenMask  = 0x1
)

// GetClken Clock gate enable.
func (r *RegisterThresctrlType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterThresctrlFieldClkenMask) != 0
}

// SetClken Clock gate enable.
func (r *RegisterThresctrlType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterThresctrlFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterThresctrlFieldClkenMask)
	}
}

const (
	RegisterThresctrlFieldAdc2thresmodeShift = 2
	RegisterThresctrlFieldAdc2thresmodeMask  = 0x4
)

// GetAdc2thresmode 1: ADC_DATA > = threshold, generate interrupt. 0: ADC_DATA < threshold, generate interrupt.
func (r *RegisterThresctrlType) GetAdc2thresmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterThresctrlFieldAdc2thresmodeMask) != 0
}

// SetAdc2thresmode 1: ADC_DATA > = threshold, generate interrupt. 0: ADC_DATA < threshold, generate interrupt.
func (r *RegisterThresctrlType) SetAdc2thresmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterThresctrlFieldAdc2thresmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterThresctrlFieldAdc2thresmodeMask)
	}
}

const (
	RegisterThresctrlFieldAdc1thresmodeShift = 3
	RegisterThresctrlFieldAdc1thresmodeMask  = 0x8
)

// GetAdc1thresmode 1: ADC_DATA > = threshold, generate interrupt. 0: ADC_DATA < threshold, generate interrupt.
func (r *RegisterThresctrlType) GetAdc1thresmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterThresctrlFieldAdc1thresmodeMask) != 0
}

// SetAdc1thresmode 1: ADC_DATA > = threshold, generate interrupt. 0: ADC_DATA < threshold, generate interrupt.
func (r *RegisterThresctrlType) SetAdc1thresmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterThresctrlFieldAdc1thresmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterThresctrlFieldAdc1thresmodeMask)
	}
}

const (
	RegisterThresctrlFieldAdc2thresShift = 4
	RegisterThresctrlFieldAdc2thresMask  = 0x1fff0
)

// GetAdc2thres ADC2 threshold.
func (r *RegisterThresctrlType) GetAdc2thres() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterThresctrlFieldAdc2thresMask) >> RegisterThresctrlFieldAdc2thresShift)
}

// SetAdc2thres ADC2 threshold.
func (r *RegisterThresctrlType) SetAdc2thres(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterThresctrlFieldAdc2thresMask)|(uint32(value)<<RegisterThresctrlFieldAdc2thresShift))
}

const (
	RegisterThresctrlFieldAdc1thresShift = 17
	RegisterThresctrlFieldAdc1thresMask  = 0x3ffe0000
)

// GetAdc1thres ADC1 threshold.
func (r *RegisterThresctrlType) GetAdc1thres() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterThresctrlFieldAdc1thresMask) >> RegisterThresctrlFieldAdc1thresShift)
}

// SetAdc1thres ADC1 threshold.
func (r *RegisterThresctrlType) SetAdc1thres(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterThresctrlFieldAdc1thresMask)|(uint32(value)<<RegisterThresctrlFieldAdc1thresShift))
}

const (
	RegisterThresctrlFieldAdc2thresenShift = 30
	RegisterThresctrlFieldAdc2thresenMask  = 0x40000000
)

// GetAdc2thresen Enable ADC2 threshold monitor.
func (r *RegisterThresctrlType) GetAdc2thresen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterThresctrlFieldAdc2thresenMask) != 0
}

// SetAdc2thresen Enable ADC2 threshold monitor.
func (r *RegisterThresctrlType) SetAdc2thresen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterThresctrlFieldAdc2thresenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterThresctrlFieldAdc2thresenMask)
	}
}

const (
	RegisterThresctrlFieldAdc1thresenShift = 31
	RegisterThresctrlFieldAdc1thresenMask  = 0x80000000
)

// GetAdc1thresen Enable ADC1 threshold monitor.
func (r *RegisterThresctrlType) GetAdc1thresen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterThresctrlFieldAdc1thresenMask) != 0
}

// SetAdc1thresen Enable ADC1 threshold monitor.
func (r *RegisterThresctrlType) SetAdc1thresen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterThresctrlFieldAdc1thresenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterThresctrlFieldAdc1thresenMask)
	}
}

// RegisterIntenaType Enable DIG ADC interrupts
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
	RegisterIntenaFieldAdc2thresintenaShift = 28
	RegisterIntenaFieldAdc2thresintenaMask  = 0x10000000
)

// GetAdc2thresintena Enable bit of APB_SARADC_ADC2_THRES_INT interrupt.
func (r *RegisterIntenaType) GetAdc2thresintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldAdc2thresintenaMask) != 0
}

// SetAdc2thresintena Enable bit of APB_SARADC_ADC2_THRES_INT interrupt.
func (r *RegisterIntenaType) SetAdc2thresintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldAdc2thresintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldAdc2thresintenaMask)
	}
}

const (
	RegisterIntenaFieldAdc1thresintenaShift = 29
	RegisterIntenaFieldAdc1thresintenaMask  = 0x20000000
)

// GetAdc1thresintena Enable bit of APB_SARADC_ADC1_THRES_INT interrupt.
func (r *RegisterIntenaType) GetAdc1thresintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldAdc1thresintenaMask) != 0
}

// SetAdc1thresintena Enable bit of APB_SARADC_ADC1_THRES_INT interrupt.
func (r *RegisterIntenaType) SetAdc1thresintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldAdc1thresintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldAdc1thresintenaMask)
	}
}

const (
	RegisterIntenaFieldAdc2doneintenaShift = 30
	RegisterIntenaFieldAdc2doneintenaMask  = 0x40000000
)

// GetAdc2doneintena Enable bit of APB_SARADC_ADC2_DONE_INT interrupt.
func (r *RegisterIntenaType) GetAdc2doneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldAdc2doneintenaMask) != 0
}

// SetAdc2doneintena Enable bit of APB_SARADC_ADC2_DONE_INT interrupt.
func (r *RegisterIntenaType) SetAdc2doneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldAdc2doneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldAdc2doneintenaMask)
	}
}

const (
	RegisterIntenaFieldAdc1doneintenaShift = 31
	RegisterIntenaFieldAdc1doneintenaMask  = 0x80000000
)

// GetAdc1doneintena Enable bit of APB_SARADC_ADC1_DONE_INT interrupt.
func (r *RegisterIntenaType) GetAdc1doneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldAdc1doneintenaMask) != 0
}

// SetAdc1doneintena Enable bit of APB_SARADC_ADC1_DONE_INT interrupt.
func (r *RegisterIntenaType) SetAdc1doneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldAdc1doneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldAdc1doneintenaMask)
	}
}

// RegisterIntrawType DIG ADC interrupt raw bits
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
	RegisterIntrawFieldAdc2thresintrawShift = 28
	RegisterIntrawFieldAdc2thresintrawMask  = 0x10000000
)

// GetAdc2thresintraw Raw bit of APB_SARADC_ADC2_THRES_INT interrupt.
func (r *RegisterIntrawType) GetAdc2thresintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldAdc2thresintrawMask) != 0
}

const (
	RegisterIntrawFieldAdc1thresintrawShift = 29
	RegisterIntrawFieldAdc1thresintrawMask  = 0x20000000
)

// GetAdc1thresintraw Raw bit of APB_SARADC_ADC1_THRES_INT interrupt.
func (r *RegisterIntrawType) GetAdc1thresintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldAdc1thresintrawMask) != 0
}

const (
	RegisterIntrawFieldAdc2doneintrawShift = 30
	RegisterIntrawFieldAdc2doneintrawMask  = 0x40000000
)

// GetAdc2doneintraw Raw bit of APB_SARADC_ADC2_DONE_INT interrupt.
func (r *RegisterIntrawType) GetAdc2doneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldAdc2doneintrawMask) != 0
}

const (
	RegisterIntrawFieldAdc1doneintrawShift = 31
	RegisterIntrawFieldAdc1doneintrawMask  = 0x80000000
)

// GetAdc1doneintraw Raw bit of APB_SARADC_ADC1_DONE_INT interrupt.
func (r *RegisterIntrawType) GetAdc1doneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldAdc1doneintrawMask) != 0
}

// RegisterIntstType DIG ADC interrupt status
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
	RegisterIntstFieldAdc2thresintstShift = 28
	RegisterIntstFieldAdc2thresintstMask  = 0x10000000
)

// GetAdc2thresintst Status of APB_SARADC_ADC2_THRES_INT interrupt.
func (r *RegisterIntstType) GetAdc2thresintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldAdc2thresintstMask) != 0
}

const (
	RegisterIntstFieldAdc1thresintstShift = 29
	RegisterIntstFieldAdc1thresintstMask  = 0x20000000
)

// GetAdc1thresintst Status of APB_SARADC_ADC1_THRES_INT interrupt.
func (r *RegisterIntstType) GetAdc1thresintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldAdc1thresintstMask) != 0
}

const (
	RegisterIntstFieldAdc2doneintstShift = 30
	RegisterIntstFieldAdc2doneintstMask  = 0x40000000
)

// GetAdc2doneintst Status of APB_SARADC_ADC2_DONE_INT interrupt.
func (r *RegisterIntstType) GetAdc2doneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldAdc2doneintstMask) != 0
}

const (
	RegisterIntstFieldAdc1doneintstShift = 31
	RegisterIntstFieldAdc1doneintstMask  = 0x80000000
)

// GetAdc1doneintst Status of APB_SARADC_ADC1_DONE_INT interrupt.
func (r *RegisterIntstType) GetAdc1doneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldAdc1doneintstMask) != 0
}

// RegisterIntclrType Clear DIG ADC interrupts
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
	RegisterIntclrFieldAdc2thresintclrShift = 28
	RegisterIntclrFieldAdc2thresintclrMask  = 0x10000000
)

// SetAdc2thresintclr Clear bit of APB_SARADC_ADC2_THRES_INT interrupt.
func (r *RegisterIntclrType) SetAdc2thresintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldAdc2thresintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldAdc2thresintclrMask)
	}
}

const (
	RegisterIntclrFieldAdc1thresintclrShift = 29
	RegisterIntclrFieldAdc1thresintclrMask  = 0x20000000
)

// SetAdc1thresintclr Clear bit of APB_SARADC_ADC1_THRES_INT interrupt.
func (r *RegisterIntclrType) SetAdc1thresintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldAdc1thresintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldAdc1thresintclrMask)
	}
}

const (
	RegisterIntclrFieldAdc2doneintclrShift = 30
	RegisterIntclrFieldAdc2doneintclrMask  = 0x40000000
)

// SetAdc2doneintclr Clear bit of APB_SARADC_ADC2_DONE_INT interrupt.
func (r *RegisterIntclrType) SetAdc2doneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldAdc2doneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldAdc2doneintclrMask)
	}
}

const (
	RegisterIntclrFieldAdc1doneintclrShift = 31
	RegisterIntclrFieldAdc1doneintclrMask  = 0x80000000
)

// SetAdc1doneintclr Clear bit of APB_SARADC_ADC1_DONE_INT interrupt.
func (r *RegisterIntclrType) SetAdc1doneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldAdc1doneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldAdc1doneintclrMask)
	}
}

// RegisterDmaconfType Configure digital ADC DMA path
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

// GetApbadceofnum Generate dma_in_suc_eof when sample cnt = spi_eof_num.
func (r *RegisterDmaconfType) GetApbadceofnum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldApbadceofnumMask) >> RegisterDmaconfFieldApbadceofnumShift)
}

// SetApbadceofnum Generate dma_in_suc_eof when sample cnt = spi_eof_num.
func (r *RegisterDmaconfType) SetApbadceofnum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldApbadceofnumMask)|(uint32(value)<<RegisterDmaconfFieldApbadceofnumShift))
}

const (
	RegisterDmaconfFieldApbadcresetfsmShift = 30
	RegisterDmaconfFieldApbadcresetfsmMask  = 0x40000000
)

// GetApbadcresetfsm Reset DIG ADC CTRL status.
func (r *RegisterDmaconfType) GetApbadcresetfsm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldApbadcresetfsmMask) != 0
}

// SetApbadcresetfsm Reset DIG ADC CTRL status.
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

// GetApbadctrans Set this bit, DIG ADC CTRL uses SPI DMA.
func (r *RegisterDmaconfType) GetApbadctrans() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaconfFieldApbadctransMask) != 0
}

// SetApbadctrans Set this bit, DIG ADC CTRL uses SPI DMA.
func (r *RegisterDmaconfType) SetApbadctrans(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaconfFieldApbadctransMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaconfFieldApbadctransMask)
	}
}

// RegisterClkmconfType Configure DIG ADC clock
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

// GetClkmdivnum Integral DIG_ADC clock divider value
func (r *RegisterClkmconfType) GetClkmdivnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkmconfFieldClkmdivnumMask) >> RegisterClkmconfFieldClkmdivnumShift)
}

// SetClkmdivnum Integral DIG_ADC clock divider value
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
	RegisterClkmconfFieldClkselShift = 21
	RegisterClkmconfFieldClkselMask  = 0x600000
)

// GetClksel 1: select APLL. 2: select APB_CLK. Other values: disable clock.
func (r *RegisterClkmconfType) GetClksel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkmconfFieldClkselMask) >> RegisterClkmconfFieldClkselShift)
}

// SetClksel 1: select APLL. 2: select APB_CLK. Other values: disable clock.
func (r *RegisterClkmconfType) SetClksel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkmconfFieldClkselMask)|(uint32(value)<<RegisterClkmconfFieldClkselShift))
}

// RegisterApbdacctrlType Configure DAC settings
type RegisterApbdacctrlType uint32

func (r *RegisterApbdacctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApbdacctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApbdacctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApbdacctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApbdacctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApbdacctrlFieldDactimertargetShift = 0
	RegisterApbdacctrlFieldDactimertargetMask  = 0xfff
)

// GetDactimertarget Set DAC timer target.
func (r *RegisterApbdacctrlType) GetDactimertarget() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterApbdacctrlFieldDactimertargetMask) >> RegisterApbdacctrlFieldDactimertargetShift)
}

// SetDactimertarget Set DAC timer target.
func (r *RegisterApbdacctrlType) SetDactimertarget(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApbdacctrlFieldDactimertargetMask)|(uint32(value)<<RegisterApbdacctrlFieldDactimertargetShift))
}

const (
	RegisterApbdacctrlFieldDactimerenShift = 12
	RegisterApbdacctrlFieldDactimerenMask  = 0x1000
)

// GetDactimeren Enable read dac data.
func (r *RegisterApbdacctrlType) GetDactimeren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbdacctrlFieldDactimerenMask) != 0
}

// SetDactimeren Enable read dac data.
func (r *RegisterApbdacctrlType) SetDactimeren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbdacctrlFieldDactimerenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbdacctrlFieldDactimerenMask)
	}
}

const (
	RegisterApbdacctrlFieldApbdacaltermodeShift = 13
	RegisterApbdacctrlFieldApbdacaltermodeMask  = 0x2000
)

// GetApbdacaltermode Enable DAC alter mode.
func (r *RegisterApbdacctrlType) GetApbdacaltermode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbdacctrlFieldApbdacaltermodeMask) != 0
}

// SetApbdacaltermode Enable DAC alter mode.
func (r *RegisterApbdacctrlType) SetApbdacaltermode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbdacctrlFieldApbdacaltermodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbdacctrlFieldApbdacaltermodeMask)
	}
}

const (
	RegisterApbdacctrlFieldApbdactransShift = 14
	RegisterApbdacctrlFieldApbdactransMask  = 0x4000
)

// GetApbdactrans Enable DMA_DAC.
func (r *RegisterApbdacctrlType) GetApbdactrans() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbdacctrlFieldApbdactransMask) != 0
}

// SetApbdactrans Enable DMA_DAC.
func (r *RegisterApbdacctrlType) SetApbdactrans(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbdacctrlFieldApbdactransMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbdacctrlFieldApbdactransMask)
	}
}

const (
	RegisterApbdacctrlFieldDacresetfifoShift = 15
	RegisterApbdacctrlFieldDacresetfifoMask  = 0x8000
)

// GetDacresetfifo Reset DIG DAC FIFO.
func (r *RegisterApbdacctrlType) GetDacresetfifo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbdacctrlFieldDacresetfifoMask) != 0
}

// SetDacresetfifo Reset DIG DAC FIFO.
func (r *RegisterApbdacctrlType) SetDacresetfifo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbdacctrlFieldDacresetfifoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbdacctrlFieldDacresetfifoMask)
	}
}

const (
	RegisterApbdacctrlFieldApbdacrstShift = 16
	RegisterApbdacctrlFieldApbdacrstMask  = 0x10000
)

// GetApbdacrst Reset DIG DAC by software.
func (r *RegisterApbdacctrlType) GetApbdacrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbdacctrlFieldApbdacrstMask) != 0
}

// SetApbdacrst Reset DIG DAC by software.
func (r *RegisterApbdacctrlType) SetApbdacrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbdacctrlFieldApbdacrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbdacctrlFieldApbdacrstMask)
	}
}

// RegisterApbctrldateType Version control register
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

// GetApbctrldate Version control register
func (r *RegisterApbctrldateType) GetApbctrldate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterApbctrldateFieldApbctrldateMask) >> RegisterApbctrldateFieldApbctrldateShift)
}

// SetApbctrldate Version control register
func (r *RegisterApbctrldateType) SetApbctrldate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApbctrldateFieldApbctrldateMask)|(uint32(value)<<RegisterApbctrldateFieldApbctrldateShift))
}
