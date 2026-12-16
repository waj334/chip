//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package pwm1

import (
	"unsafe"
	"volatile"
)

var (
	Pwm1 = (*_pwm1)(unsafe.Pointer(uintptr(0x403dc000)))
	Pwm2 = (*_pwm1)(unsafe.Pointer(uintptr(0x403e0000)))
	Pwm3 = (*_pwm1)(unsafe.Pointer(uintptr(0x403e4000)))
	Pwm4 = (*_pwm1)(unsafe.Pointer(uintptr(0x403e8000)))

	Instances = [4]*_pwm1{
		Pwm1,
		Pwm2,
		Pwm3,
		Pwm4,
	}
)

type _pwm1 struct {
	Sm0cnt       RegisterSm0cntType
	Sm0init      RegisterSm0initType
	Sm0ctrl2     RegisterSm0ctrl2Type
	Sm0ctrl      RegisterSm0ctrlType
	_            [2]byte
	Sm0val0      RegisterSm0val0Type
	Sm0fracval1  RegisterSm0fracval1Type
	Sm0val1      RegisterSm0val1Type
	Sm0fracval2  RegisterSm0fracval2Type
	Sm0val2      RegisterSm0val2Type
	Sm0fracval3  RegisterSm0fracval3Type
	Sm0val3      RegisterSm0val3Type
	Sm0fracval4  RegisterSm0fracval4Type
	Sm0val4      RegisterSm0val4Type
	Sm0fracval5  RegisterSm0fracval5Type
	Sm0val5      RegisterSm0val5Type
	Sm0frctrl    RegisterSm0frctrlType
	Sm0octrl     RegisterSm0octrlType
	Sm0sts       RegisterSm0stsType
	Sm0inten     RegisterSm0intenType
	Sm0dmaen     RegisterSm0dmaenType
	Sm0tctrl     RegisterSm0tctrlType
	Sm0dismap0   RegisterSm0dismap0Type
	Sm0dismap1   RegisterSm0dismap1Type
	Sm0dtcnt0    RegisterSm0dtcnt0Type
	Sm0dtcnt1    RegisterSm0dtcnt1Type
	Sm0captctrla RegisterSm0captctrlaType
	Sm0captcompa RegisterSm0captcompaType
	Sm0captctrlb RegisterSm0captctrlbType
	Sm0captcompb RegisterSm0captcompbType
	Sm0captctrlx RegisterSm0captctrlxType
	Sm0captcompx RegisterSm0captcompxType
	Sm0cval0     RegisterSm0cval0Type
	Sm0cval0cyc  RegisterSm0cval0cycType
	Sm0cval1     RegisterSm0cval1Type
	Sm0cval1cyc  RegisterSm0cval1cycType
	Sm0cval2     RegisterSm0cval2Type
	Sm0cval2cyc  RegisterSm0cval2cycType
	Sm0cval3     RegisterSm0cval3Type
	Sm0cval3cyc  RegisterSm0cval3cycType
	Sm0cval4     RegisterSm0cval4Type
	Sm0cval4cyc  RegisterSm0cval4cycType
	Sm0cval5     RegisterSm0cval5Type
	Sm0cval5cyc  RegisterSm0cval5cycType
	_            [8]byte
	Sm1cnt       RegisterSm1cntType
	Sm1init      RegisterSm1initType
	Sm1ctrl2     RegisterSm1ctrl2Type
	Sm1ctrl      RegisterSm1ctrlType
	_            [2]byte
	Sm1val0      RegisterSm1val0Type
	Sm1fracval1  RegisterSm1fracval1Type
	Sm1val1      RegisterSm1val1Type
	Sm1fracval2  RegisterSm1fracval2Type
	Sm1val2      RegisterSm1val2Type
	Sm1fracval3  RegisterSm1fracval3Type
	Sm1val3      RegisterSm1val3Type
	Sm1fracval4  RegisterSm1fracval4Type
	Sm1val4      RegisterSm1val4Type
	Sm1fracval5  RegisterSm1fracval5Type
	Sm1val5      RegisterSm1val5Type
	Sm1frctrl    RegisterSm1frctrlType
	Sm1octrl     RegisterSm1octrlType
	Sm1sts       RegisterSm1stsType
	Sm1inten     RegisterSm1intenType
	Sm1dmaen     RegisterSm1dmaenType
	Sm1tctrl     RegisterSm1tctrlType
	Sm1dismap0   RegisterSm1dismap0Type
	Sm1dismap1   RegisterSm1dismap1Type
	Sm1dtcnt0    RegisterSm1dtcnt0Type
	Sm1dtcnt1    RegisterSm1dtcnt1Type
	Sm1captctrla RegisterSm1captctrlaType
	Sm1captcompa RegisterSm1captcompaType
	Sm1captctrlb RegisterSm1captctrlbType
	Sm1captcompb RegisterSm1captcompbType
	Sm1captctrlx RegisterSm1captctrlxType
	Sm1captcompx RegisterSm1captcompxType
	Sm1cval0     RegisterSm1cval0Type
	Sm1cval0cyc  RegisterSm1cval0cycType
	Sm1cval1     RegisterSm1cval1Type
	Sm1cval1cyc  RegisterSm1cval1cycType
	Sm1cval2     RegisterSm1cval2Type
	Sm1cval2cyc  RegisterSm1cval2cycType
	Sm1cval3     RegisterSm1cval3Type
	Sm1cval3cyc  RegisterSm1cval3cycType
	Sm1cval4     RegisterSm1cval4Type
	Sm1cval4cyc  RegisterSm1cval4cycType
	Sm1cval5     RegisterSm1cval5Type
	Sm1cval5cyc  RegisterSm1cval5cycType
	_            [8]byte
	Sm2cnt       RegisterSm2cntType
	Sm2init      RegisterSm2initType
	Sm2ctrl2     RegisterSm2ctrl2Type
	Sm2ctrl      RegisterSm2ctrlType
	_            [2]byte
	Sm2val0      RegisterSm2val0Type
	Sm2fracval1  RegisterSm2fracval1Type
	Sm2val1      RegisterSm2val1Type
	Sm2fracval2  RegisterSm2fracval2Type
	Sm2val2      RegisterSm2val2Type
	Sm2fracval3  RegisterSm2fracval3Type
	Sm2val3      RegisterSm2val3Type
	Sm2fracval4  RegisterSm2fracval4Type
	Sm2val4      RegisterSm2val4Type
	Sm2fracval5  RegisterSm2fracval5Type
	Sm2val5      RegisterSm2val5Type
	Sm2frctrl    RegisterSm2frctrlType
	Sm2octrl     RegisterSm2octrlType
	Sm2sts       RegisterSm2stsType
	Sm2inten     RegisterSm2intenType
	Sm2dmaen     RegisterSm2dmaenType
	Sm2tctrl     RegisterSm2tctrlType
	Sm2dismap0   RegisterSm2dismap0Type
	Sm2dismap1   RegisterSm2dismap1Type
	Sm2dtcnt0    RegisterSm2dtcnt0Type
	Sm2dtcnt1    RegisterSm2dtcnt1Type
	Sm2captctrla RegisterSm2captctrlaType
	Sm2captcompa RegisterSm2captcompaType
	Sm2captctrlb RegisterSm2captctrlbType
	Sm2captcompb RegisterSm2captcompbType
	Sm2captctrlx RegisterSm2captctrlxType
	Sm2captcompx RegisterSm2captcompxType
	Sm2cval0     RegisterSm2cval0Type
	Sm2cval0cyc  RegisterSm2cval0cycType
	Sm2cval1     RegisterSm2cval1Type
	Sm2cval1cyc  RegisterSm2cval1cycType
	Sm2cval2     RegisterSm2cval2Type
	Sm2cval2cyc  RegisterSm2cval2cycType
	Sm2cval3     RegisterSm2cval3Type
	Sm2cval3cyc  RegisterSm2cval3cycType
	Sm2cval4     RegisterSm2cval4Type
	Sm2cval4cyc  RegisterSm2cval4cycType
	Sm2cval5     RegisterSm2cval5Type
	Sm2cval5cyc  RegisterSm2cval5cycType
	_            [8]byte
	Sm3cnt       RegisterSm3cntType
	Sm3init      RegisterSm3initType
	Sm3ctrl2     RegisterSm3ctrl2Type
	Sm3ctrl      RegisterSm3ctrlType
	_            [2]byte
	Sm3val0      RegisterSm3val0Type
	Sm3fracval1  RegisterSm3fracval1Type
	Sm3val1      RegisterSm3val1Type
	Sm3fracval2  RegisterSm3fracval2Type
	Sm3val2      RegisterSm3val2Type
	Sm3fracval3  RegisterSm3fracval3Type
	Sm3val3      RegisterSm3val3Type
	Sm3fracval4  RegisterSm3fracval4Type
	Sm3val4      RegisterSm3val4Type
	Sm3fracval5  RegisterSm3fracval5Type
	Sm3val5      RegisterSm3val5Type
	Sm3frctrl    RegisterSm3frctrlType
	Sm3octrl     RegisterSm3octrlType
	Sm3sts       RegisterSm3stsType
	Sm3inten     RegisterSm3intenType
	Sm3dmaen     RegisterSm3dmaenType
	Sm3tctrl     RegisterSm3tctrlType
	Sm3dismap0   RegisterSm3dismap0Type
	Sm3dismap1   RegisterSm3dismap1Type
	Sm3dtcnt0    RegisterSm3dtcnt0Type
	Sm3dtcnt1    RegisterSm3dtcnt1Type
	Sm3captctrla RegisterSm3captctrlaType
	Sm3captcompa RegisterSm3captcompaType
	Sm3captctrlb RegisterSm3captctrlbType
	Sm3captcompb RegisterSm3captcompbType
	Sm3captctrlx RegisterSm3captctrlxType
	Sm3captcompx RegisterSm3captcompxType
	Sm3cval0     RegisterSm3cval0Type
	Sm3cval0cyc  RegisterSm3cval0cycType
	Sm3cval1     RegisterSm3cval1Type
	Sm3cval1cyc  RegisterSm3cval1cycType
	Sm3cval2     RegisterSm3cval2Type
	Sm3cval2cyc  RegisterSm3cval2cycType
	Sm3cval3     RegisterSm3cval3Type
	Sm3cval3cyc  RegisterSm3cval3cycType
	Sm3cval4     RegisterSm3cval4Type
	Sm3cval4cyc  RegisterSm3cval4cycType
	Sm3cval5     RegisterSm3cval5Type
	Sm3cval5cyc  RegisterSm3cval5cycType
	_            [8]byte
	Outen        RegisterOutenType
	Mask         RegisterMaskType
	Swcout       RegisterSwcoutType
	Dtsrcsel     RegisterDtsrcselType
	Mctrl        RegisterMctrlType
	Mctrl2       RegisterMctrl2Type
	Fctrl0       RegisterFctrl0Type
	Fsts0        RegisterFsts0Type
	Ffilt0       RegisterFfilt0Type
	Ftst0        RegisterFtst0Type
	Fctrl20      RegisterFctrl20Type
}

// RegisterSm0cntType Counter Register
type RegisterSm0cntType uint16

func (r *RegisterSm0cntType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0cntType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0cntType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0cntType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0cntType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0cntFieldCntShift = 0
	RegisterSm0cntFieldCntMask  = 0xffff
)

// GetCnt Counter Register Bits
func (r *RegisterSm0cntType) GetCnt() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm0cntFieldCntMask) >> RegisterSm0cntFieldCntShift)
}

// RegisterSm0initType Initial Count Register
type RegisterSm0initType uint16

func (r *RegisterSm0initType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0initType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0initType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0initType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0initType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0initFieldInitShift = 0
	RegisterSm0initFieldInitMask  = 0xffff
)

// GetInit Initial Count Register Bits
func (r *RegisterSm0initType) GetInit() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm0initFieldInitMask) >> RegisterSm0initFieldInitShift)
}

// SetInit Initial Count Register Bits
func (r *RegisterSm0initType) SetInit(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0initFieldInitMask)|(uint16(value)<<RegisterSm0initFieldInitShift))
}

// RegisterSm0ctrl2Type Control 2 Register
type RegisterSm0ctrl2Type uint16

func (r *RegisterSm0ctrl2Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0ctrl2Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0ctrl2Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0ctrl2Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0ctrl2Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm0ctrl2FieldClk_selEnumType uint8

const (
	// RegisterSm0ctrl2FieldClkselEnumClk_sel_0 The IPBus clock is used as the clock for the local prescaler and counter.
	RegisterSm0ctrl2FieldClkselEnumClk_sel_0 RegisterSm0ctrl2FieldClk_selEnumType = 0x0

	// RegisterSm0ctrl2FieldClkselEnumClk_sel_1 EXT_CLK is used as the clock for the local prescaler and counter.
	RegisterSm0ctrl2FieldClkselEnumClk_sel_1 RegisterSm0ctrl2FieldClk_selEnumType = 0x1

	// RegisterSm0ctrl2FieldClkselEnumClk_sel_2 Submodule 0's clock (AUX_CLK) is used as the source clock for the local prescaler and counter. This setting should not be used in submodule 0 as it will force the clock to logic 0.
	RegisterSm0ctrl2FieldClkselEnumClk_sel_2 RegisterSm0ctrl2FieldClk_selEnumType = 0x2

	RegisterSm0ctrl2FieldClkselShift = 0
	RegisterSm0ctrl2FieldClkselMask  = 0x3
)

// GetClksel Clock Source Select
func (r *RegisterSm0ctrl2Type) GetClksel() RegisterSm0ctrl2FieldClk_selEnumType {
	return RegisterSm0ctrl2FieldClk_selEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm0ctrl2FieldClkselMask) >> RegisterSm0ctrl2FieldClkselShift)
}

// SetClksel Clock Source Select
func (r *RegisterSm0ctrl2Type) SetClksel(value RegisterSm0ctrl2FieldClk_selEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0ctrl2FieldClkselMask)|(uint16(value)<<RegisterSm0ctrl2FieldClkselShift))
}

type RegisterSm0ctrl2FieldReload_selEnumType bool

const (
	// RegisterSm0ctrl2FieldReloadselEnumReload_sel_0 The local RELOAD signal is used to reload registers.
	RegisterSm0ctrl2FieldReloadselEnumReload_sel_0 RegisterSm0ctrl2FieldReload_selEnumType = false

	// RegisterSm0ctrl2FieldReloadselEnumReload_sel_1 The master RELOAD signal (from submodule 0) is used to reload registers. This setting should not be used in submodule 0 as it will force the RELOAD signal to logic 0.
	RegisterSm0ctrl2FieldReloadselEnumReload_sel_1 RegisterSm0ctrl2FieldReload_selEnumType = true

	RegisterSm0ctrl2FieldReloadselShift = 2
	RegisterSm0ctrl2FieldReloadselMask  = 0x4
)

// GetReloadsel Reload Source Select
func (r *RegisterSm0ctrl2Type) GetReloadsel() RegisterSm0ctrl2FieldReload_selEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0ctrl2FieldReloadselMask) != 0
}

// SetReloadsel Reload Source Select
func (r *RegisterSm0ctrl2Type) SetReloadsel(value RegisterSm0ctrl2FieldReload_selEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0ctrl2FieldReloadselMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0ctrl2FieldReloadselMask)
	}
}

type RegisterSm0ctrl2FieldForce_selEnumType uint8

const (
	// RegisterSm0ctrl2FieldForceselEnumForce_sel_0 The local force signal, CTRL2[FORCE], from this submodule is used to force updates.
	RegisterSm0ctrl2FieldForceselEnumForce_sel_0 RegisterSm0ctrl2FieldForce_selEnumType = 0x0

	// RegisterSm0ctrl2FieldForceselEnumForce_sel_1 The master force signal from submodule 0 is used to force updates. This setting should not be used in submodule 0 as it will hold the FORCE OUTPUT signal to logic 0.
	RegisterSm0ctrl2FieldForceselEnumForce_sel_1 RegisterSm0ctrl2FieldForce_selEnumType = 0x1

	// RegisterSm0ctrl2FieldForceselEnumForce_sel_2 The local reload signal from this submodule is used to force updates without regard to the state of LDOK.
	RegisterSm0ctrl2FieldForceselEnumForce_sel_2 RegisterSm0ctrl2FieldForce_selEnumType = 0x2

	// RegisterSm0ctrl2FieldForceselEnumForce_sel_3 The master reload signal from submodule0 is used to force updates if LDOK is set. This setting should not be used in submodule0 as it will hold the FORCE OUTPUT signal to logic 0.
	RegisterSm0ctrl2FieldForceselEnumForce_sel_3 RegisterSm0ctrl2FieldForce_selEnumType = 0x3

	// RegisterSm0ctrl2FieldForceselEnumForce_sel_4 The local sync signal from this submodule is used to force updates.
	RegisterSm0ctrl2FieldForceselEnumForce_sel_4 RegisterSm0ctrl2FieldForce_selEnumType = 0x4

	// RegisterSm0ctrl2FieldForceselEnumForce_sel_5 The master sync signal from submodule0 is used to force updates. This setting should not be used in submodule0 as it will hold the FORCE OUTPUT signal to logic 0.
	RegisterSm0ctrl2FieldForceselEnumForce_sel_5 RegisterSm0ctrl2FieldForce_selEnumType = 0x5

	// RegisterSm0ctrl2FieldForceselEnumForce_sel_6 The external force signal, EXT_FORCE, from outside the PWM module causes updates.
	RegisterSm0ctrl2FieldForceselEnumForce_sel_6 RegisterSm0ctrl2FieldForce_selEnumType = 0x6

	// RegisterSm0ctrl2FieldForceselEnumForce_sel_7 The external sync signal, EXT_SYNC, from outside the PWM module causes updates.
	RegisterSm0ctrl2FieldForceselEnumForce_sel_7 RegisterSm0ctrl2FieldForce_selEnumType = 0x7

	RegisterSm0ctrl2FieldForceselShift = 3
	RegisterSm0ctrl2FieldForceselMask  = 0x38
)

// GetForcesel This read/write bit determines the source of the FORCE OUTPUT signal for this submodule.
func (r *RegisterSm0ctrl2Type) GetForcesel() RegisterSm0ctrl2FieldForce_selEnumType {
	return RegisterSm0ctrl2FieldForce_selEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm0ctrl2FieldForceselMask) >> RegisterSm0ctrl2FieldForceselShift)
}

// SetForcesel This read/write bit determines the source of the FORCE OUTPUT signal for this submodule.
func (r *RegisterSm0ctrl2Type) SetForcesel(value RegisterSm0ctrl2FieldForce_selEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0ctrl2FieldForceselMask)|(uint16(value)<<RegisterSm0ctrl2FieldForceselShift))
}

const (
	RegisterSm0ctrl2FieldForceShift = 6
	RegisterSm0ctrl2FieldForceMask  = 0x40
)

// GetForce Force Initialization
func (r *RegisterSm0ctrl2Type) GetForce() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0ctrl2FieldForceMask) != 0
}

// SetForce Force Initialization
func (r *RegisterSm0ctrl2Type) SetForce(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0ctrl2FieldForceMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0ctrl2FieldForceMask)
	}
}

type RegisterSm0ctrl2FieldFrcenEnumType bool

const (
	// RegisterSm0ctrl2FieldFrcenEnumFrcen_0 Initialization from a FORCE_OUT is disabled.
	RegisterSm0ctrl2FieldFrcenEnumFrcen_0 RegisterSm0ctrl2FieldFrcenEnumType = false

	// RegisterSm0ctrl2FieldFrcenEnumFrcen_1 Initialization from a FORCE_OUT is enabled.
	RegisterSm0ctrl2FieldFrcenEnumFrcen_1 RegisterSm0ctrl2FieldFrcenEnumType = true

	RegisterSm0ctrl2FieldFrcenShift = 7
	RegisterSm0ctrl2FieldFrcenMask  = 0x80
)

// GetFrcen FRCEN
func (r *RegisterSm0ctrl2Type) GetFrcen() RegisterSm0ctrl2FieldFrcenEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0ctrl2FieldFrcenMask) != 0
}

// SetFrcen FRCEN
func (r *RegisterSm0ctrl2Type) SetFrcen(value RegisterSm0ctrl2FieldFrcenEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0ctrl2FieldFrcenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0ctrl2FieldFrcenMask)
	}
}

type RegisterSm0ctrl2FieldInit_selEnumType uint8

const (
	// RegisterSm0ctrl2FieldInitselEnumInit_sel_0 Local sync (PWM_X) causes initialization.
	RegisterSm0ctrl2FieldInitselEnumInit_sel_0 RegisterSm0ctrl2FieldInit_selEnumType = 0x0

	// RegisterSm0ctrl2FieldInitselEnumInit_sel_1 Master reload from submodule 0 causes initialization. This setting should not be used in submodule 0 as it will force the INIT signal to logic 0. The submodule counter will only reinitialize when a master reload occurs.
	RegisterSm0ctrl2FieldInitselEnumInit_sel_1 RegisterSm0ctrl2FieldInit_selEnumType = 0x1

	// RegisterSm0ctrl2FieldInitselEnumInit_sel_2 Master sync from submodule 0 causes initialization. This setting should not be used in submodule 0 as it will force the INIT signal to logic 0.
	RegisterSm0ctrl2FieldInitselEnumInit_sel_2 RegisterSm0ctrl2FieldInit_selEnumType = 0x2

	// RegisterSm0ctrl2FieldInitselEnumInit_sel_3 EXT_SYNC causes initialization.
	RegisterSm0ctrl2FieldInitselEnumInit_sel_3 RegisterSm0ctrl2FieldInit_selEnumType = 0x3

	RegisterSm0ctrl2FieldInitselShift = 8
	RegisterSm0ctrl2FieldInitselMask  = 0x300
)

// GetInitsel Initialization Control Select
func (r *RegisterSm0ctrl2Type) GetInitsel() RegisterSm0ctrl2FieldInit_selEnumType {
	return RegisterSm0ctrl2FieldInit_selEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm0ctrl2FieldInitselMask) >> RegisterSm0ctrl2FieldInitselShift)
}

// SetInitsel Initialization Control Select
func (r *RegisterSm0ctrl2Type) SetInitsel(value RegisterSm0ctrl2FieldInit_selEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0ctrl2FieldInitselMask)|(uint16(value)<<RegisterSm0ctrl2FieldInitselShift))
}

const (
	RegisterSm0ctrl2FieldPwmxinitShift = 10
	RegisterSm0ctrl2FieldPwmxinitMask  = 0x400
)

// GetPwmxinit PWM_X Initial Value
func (r *RegisterSm0ctrl2Type) GetPwmxinit() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0ctrl2FieldPwmxinitMask) != 0
}

// SetPwmxinit PWM_X Initial Value
func (r *RegisterSm0ctrl2Type) SetPwmxinit(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0ctrl2FieldPwmxinitMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0ctrl2FieldPwmxinitMask)
	}
}

const (
	RegisterSm0ctrl2FieldPwm45initShift = 11
	RegisterSm0ctrl2FieldPwm45initMask  = 0x800
)

// GetPwm45init PWM45 Initial Value
func (r *RegisterSm0ctrl2Type) GetPwm45init() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0ctrl2FieldPwm45initMask) != 0
}

// SetPwm45init PWM45 Initial Value
func (r *RegisterSm0ctrl2Type) SetPwm45init(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0ctrl2FieldPwm45initMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0ctrl2FieldPwm45initMask)
	}
}

const (
	RegisterSm0ctrl2FieldPwm23initShift = 12
	RegisterSm0ctrl2FieldPwm23initMask  = 0x1000
)

// GetPwm23init PWM23 Initial Value
func (r *RegisterSm0ctrl2Type) GetPwm23init() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0ctrl2FieldPwm23initMask) != 0
}

// SetPwm23init PWM23 Initial Value
func (r *RegisterSm0ctrl2Type) SetPwm23init(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0ctrl2FieldPwm23initMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0ctrl2FieldPwm23initMask)
	}
}

type RegisterSm0ctrl2FieldIndepEnumType bool

const (
	// RegisterSm0ctrl2FieldIndepEnumIndep_0 PWM_A and PWM_B form a complementary PWM pair.
	RegisterSm0ctrl2FieldIndepEnumIndep_0 RegisterSm0ctrl2FieldIndepEnumType = false

	// RegisterSm0ctrl2FieldIndepEnumIndep_1 PWM_A and PWM_B outputs are independent PWMs.
	RegisterSm0ctrl2FieldIndepEnumIndep_1 RegisterSm0ctrl2FieldIndepEnumType = true

	RegisterSm0ctrl2FieldIndepShift = 13
	RegisterSm0ctrl2FieldIndepMask  = 0x2000
)

// GetIndep Independent or Complementary Pair Operation
func (r *RegisterSm0ctrl2Type) GetIndep() RegisterSm0ctrl2FieldIndepEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0ctrl2FieldIndepMask) != 0
}

// SetIndep Independent or Complementary Pair Operation
func (r *RegisterSm0ctrl2Type) SetIndep(value RegisterSm0ctrl2FieldIndepEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0ctrl2FieldIndepMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0ctrl2FieldIndepMask)
	}
}

const (
	RegisterSm0ctrl2FieldWaitenShift = 14
	RegisterSm0ctrl2FieldWaitenMask  = 0x4000
)

// GetWaiten WAIT Enable
func (r *RegisterSm0ctrl2Type) GetWaiten() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0ctrl2FieldWaitenMask) != 0
}

// SetWaiten WAIT Enable
func (r *RegisterSm0ctrl2Type) SetWaiten(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0ctrl2FieldWaitenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0ctrl2FieldWaitenMask)
	}
}

const (
	RegisterSm0ctrl2FieldDbgenShift = 15
	RegisterSm0ctrl2FieldDbgenMask  = 0x8000
)

// GetDbgen Debug Enable
func (r *RegisterSm0ctrl2Type) GetDbgen() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0ctrl2FieldDbgenMask) != 0
}

// SetDbgen Debug Enable
func (r *RegisterSm0ctrl2Type) SetDbgen(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0ctrl2FieldDbgenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0ctrl2FieldDbgenMask)
	}
}

// RegisterSm0ctrlType Control Register
type RegisterSm0ctrlType uint16

func (r *RegisterSm0ctrlType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0ctrlType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0ctrlType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0ctrlType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0ctrlType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm0ctrlFieldDblenEnumType bool

const (
	// RegisterSm0ctrlFieldDblenEnumDblen_0 Double switching disabled.
	RegisterSm0ctrlFieldDblenEnumDblen_0 RegisterSm0ctrlFieldDblenEnumType = false

	// RegisterSm0ctrlFieldDblenEnumDblen_1 Double switching enabled.
	RegisterSm0ctrlFieldDblenEnumDblen_1 RegisterSm0ctrlFieldDblenEnumType = true

	RegisterSm0ctrlFieldDblenShift = 0
	RegisterSm0ctrlFieldDblenMask  = 0x1
)

// GetDblen Double Switching Enable
func (r *RegisterSm0ctrlType) GetDblen() RegisterSm0ctrlFieldDblenEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0ctrlFieldDblenMask) != 0
}

// SetDblen Double Switching Enable
func (r *RegisterSm0ctrlType) SetDblen(value RegisterSm0ctrlFieldDblenEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0ctrlFieldDblenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0ctrlFieldDblenMask)
	}
}

type RegisterSm0ctrlFieldDblxEnumType bool

const (
	// RegisterSm0ctrlFieldDblxEnumDblx_0 PWMX double pulse disabled.
	RegisterSm0ctrlFieldDblxEnumDblx_0 RegisterSm0ctrlFieldDblxEnumType = false

	// RegisterSm0ctrlFieldDblxEnumDblx_1 PWMX double pulse enabled.
	RegisterSm0ctrlFieldDblxEnumDblx_1 RegisterSm0ctrlFieldDblxEnumType = true

	RegisterSm0ctrlFieldDblxShift = 1
	RegisterSm0ctrlFieldDblxMask  = 0x2
)

// GetDblx PWMX Double Switching Enable
func (r *RegisterSm0ctrlType) GetDblx() RegisterSm0ctrlFieldDblxEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0ctrlFieldDblxMask) != 0
}

// SetDblx PWMX Double Switching Enable
func (r *RegisterSm0ctrlType) SetDblx(value RegisterSm0ctrlFieldDblxEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0ctrlFieldDblxMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0ctrlFieldDblxMask)
	}
}

type RegisterSm0ctrlFieldLdmodEnumType bool

const (
	// RegisterSm0ctrlFieldLdmodEnumLdmod_0 Buffered registers of this submodule are loaded and take effect at the next PWM reload if MCTRL[LDOK] is set.
	RegisterSm0ctrlFieldLdmodEnumLdmod_0 RegisterSm0ctrlFieldLdmodEnumType = false

	// RegisterSm0ctrlFieldLdmodEnumLdmod_1 Buffered registers of this submodule are loaded and take effect immediately upon MCTRL[LDOK] being set. In this case it is not necessary to set CTRL[FULL] or CTRL[HALF].
	RegisterSm0ctrlFieldLdmodEnumLdmod_1 RegisterSm0ctrlFieldLdmodEnumType = true

	RegisterSm0ctrlFieldLdmodShift = 2
	RegisterSm0ctrlFieldLdmodMask  = 0x4
)

// GetLdmod Load Mode Select
func (r *RegisterSm0ctrlType) GetLdmod() RegisterSm0ctrlFieldLdmodEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0ctrlFieldLdmodMask) != 0
}

// SetLdmod Load Mode Select
func (r *RegisterSm0ctrlType) SetLdmod(value RegisterSm0ctrlFieldLdmodEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0ctrlFieldLdmodMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0ctrlFieldLdmodMask)
	}
}

type RegisterSm0ctrlFieldSplitEnumType bool

const (
	// RegisterSm0ctrlFieldSplitEnumSplit_0 DBLPWM is not split. PWMA and PWMB each have double pulses.
	RegisterSm0ctrlFieldSplitEnumSplit_0 RegisterSm0ctrlFieldSplitEnumType = false

	// RegisterSm0ctrlFieldSplitEnumSplit_1 DBLPWM is split to PWMA and PWMB.
	RegisterSm0ctrlFieldSplitEnumSplit_1 RegisterSm0ctrlFieldSplitEnumType = true

	RegisterSm0ctrlFieldSplitShift = 3
	RegisterSm0ctrlFieldSplitMask  = 0x8
)

// GetSplit Split the DBLPWM signal to PWMA and PWMB
func (r *RegisterSm0ctrlType) GetSplit() RegisterSm0ctrlFieldSplitEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0ctrlFieldSplitMask) != 0
}

// SetSplit Split the DBLPWM signal to PWMA and PWMB
func (r *RegisterSm0ctrlType) SetSplit(value RegisterSm0ctrlFieldSplitEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0ctrlFieldSplitMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0ctrlFieldSplitMask)
	}
}

type RegisterSm0ctrlFieldPrscEnumType uint8

const (
	// RegisterSm0ctrlFieldPrscEnumPrsc_0 PWM clock frequency = fclk
	RegisterSm0ctrlFieldPrscEnumPrsc_0 RegisterSm0ctrlFieldPrscEnumType = 0x0

	// RegisterSm0ctrlFieldPrscEnumPrsc_1 PWM clock frequency = fclk/2
	RegisterSm0ctrlFieldPrscEnumPrsc_1 RegisterSm0ctrlFieldPrscEnumType = 0x1

	// RegisterSm0ctrlFieldPrscEnumPrsc_2 PWM clock frequency = fclk/4
	RegisterSm0ctrlFieldPrscEnumPrsc_2 RegisterSm0ctrlFieldPrscEnumType = 0x2

	// RegisterSm0ctrlFieldPrscEnumPrsc_3 PWM clock frequency = fclk/8
	RegisterSm0ctrlFieldPrscEnumPrsc_3 RegisterSm0ctrlFieldPrscEnumType = 0x3

	// RegisterSm0ctrlFieldPrscEnumPrsc_4 PWM clock frequency = fclk/16
	RegisterSm0ctrlFieldPrscEnumPrsc_4 RegisterSm0ctrlFieldPrscEnumType = 0x4

	// RegisterSm0ctrlFieldPrscEnumPrsc_5 PWM clock frequency = fclk/32
	RegisterSm0ctrlFieldPrscEnumPrsc_5 RegisterSm0ctrlFieldPrscEnumType = 0x5

	// RegisterSm0ctrlFieldPrscEnumPrsc_6 PWM clock frequency = fclk/64
	RegisterSm0ctrlFieldPrscEnumPrsc_6 RegisterSm0ctrlFieldPrscEnumType = 0x6

	// RegisterSm0ctrlFieldPrscEnumPrsc_7 PWM clock frequency = fclk/128
	RegisterSm0ctrlFieldPrscEnumPrsc_7 RegisterSm0ctrlFieldPrscEnumType = 0x7

	RegisterSm0ctrlFieldPrscShift = 4
	RegisterSm0ctrlFieldPrscMask  = 0x70
)

// GetPrsc Prescaler
func (r *RegisterSm0ctrlType) GetPrsc() RegisterSm0ctrlFieldPrscEnumType {
	return RegisterSm0ctrlFieldPrscEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm0ctrlFieldPrscMask) >> RegisterSm0ctrlFieldPrscShift)
}

// SetPrsc Prescaler
func (r *RegisterSm0ctrlType) SetPrsc(value RegisterSm0ctrlFieldPrscEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0ctrlFieldPrscMask)|(uint16(value)<<RegisterSm0ctrlFieldPrscShift))
}

type RegisterSm0ctrlFieldCompmodeEnumType bool

const (
	// RegisterSm0ctrlFieldCompmodeEnumCompmode_0 The VAL* registers and the PWM counter are compared using an "equal to" method. This means that PWM edges are only produced when the counter is equal to one of the VAL* register values. This implies that a PWMA output that is high at the end of a period will maintain this state until a match with VAL3 clears the output in the following period.
	RegisterSm0ctrlFieldCompmodeEnumCompmode_0 RegisterSm0ctrlFieldCompmodeEnumType = false

	// RegisterSm0ctrlFieldCompmodeEnumCompmode_1 The VAL* registers and the PWM counter are compared using an "equal to or greater than" method. This means that PWM edges are produced when the counter is equal to or greater than one of the VAL* register values. This implies that a PWMA output that is high at the end of a period could go low at the start of the next period if the starting counter value is greater than (but not necessarily equal to) the new VAL3 value.
	RegisterSm0ctrlFieldCompmodeEnumCompmode_1 RegisterSm0ctrlFieldCompmodeEnumType = true

	RegisterSm0ctrlFieldCompmodeShift = 7
	RegisterSm0ctrlFieldCompmodeMask  = 0x80
)

// GetCompmode Compare Mode
func (r *RegisterSm0ctrlType) GetCompmode() RegisterSm0ctrlFieldCompmodeEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0ctrlFieldCompmodeMask) != 0
}

// SetCompmode Compare Mode
func (r *RegisterSm0ctrlType) SetCompmode(value RegisterSm0ctrlFieldCompmodeEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0ctrlFieldCompmodeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0ctrlFieldCompmodeMask)
	}
}

const (
	RegisterSm0ctrlFieldDtShift = 8
	RegisterSm0ctrlFieldDtMask  = 0x300
)

// GetDt Deadtime
func (r *RegisterSm0ctrlType) GetDt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0ctrlFieldDtMask) >> RegisterSm0ctrlFieldDtShift)
}

type RegisterSm0ctrlFieldFullEnumType bool

const (
	// RegisterSm0ctrlFieldFullEnumFull_0 Full-cycle reloads disabled.
	RegisterSm0ctrlFieldFullEnumFull_0 RegisterSm0ctrlFieldFullEnumType = false

	// RegisterSm0ctrlFieldFullEnumFull_1 Full-cycle reloads enabled.
	RegisterSm0ctrlFieldFullEnumFull_1 RegisterSm0ctrlFieldFullEnumType = true

	RegisterSm0ctrlFieldFullShift = 10
	RegisterSm0ctrlFieldFullMask  = 0x400
)

// GetFull Full Cycle Reload
func (r *RegisterSm0ctrlType) GetFull() RegisterSm0ctrlFieldFullEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0ctrlFieldFullMask) != 0
}

// SetFull Full Cycle Reload
func (r *RegisterSm0ctrlType) SetFull(value RegisterSm0ctrlFieldFullEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0ctrlFieldFullMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0ctrlFieldFullMask)
	}
}

type RegisterSm0ctrlFieldHalfEnumType bool

const (
	// RegisterSm0ctrlFieldHalfEnumHalf_0 Half-cycle reloads disabled.
	RegisterSm0ctrlFieldHalfEnumHalf_0 RegisterSm0ctrlFieldHalfEnumType = false

	// RegisterSm0ctrlFieldHalfEnumHalf_1 Half-cycle reloads enabled.
	RegisterSm0ctrlFieldHalfEnumHalf_1 RegisterSm0ctrlFieldHalfEnumType = true

	RegisterSm0ctrlFieldHalfShift = 11
	RegisterSm0ctrlFieldHalfMask  = 0x800
)

// GetHalf Half Cycle Reload
func (r *RegisterSm0ctrlType) GetHalf() RegisterSm0ctrlFieldHalfEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0ctrlFieldHalfMask) != 0
}

// SetHalf Half Cycle Reload
func (r *RegisterSm0ctrlType) SetHalf(value RegisterSm0ctrlFieldHalfEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0ctrlFieldHalfMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0ctrlFieldHalfMask)
	}
}

type RegisterSm0ctrlFieldLdfqEnumType uint8

const (
	// RegisterSm0ctrlFieldLdfqEnumLdfq_0 Every PWM opportunity
	RegisterSm0ctrlFieldLdfqEnumLdfq_0 RegisterSm0ctrlFieldLdfqEnumType = 0x0

	// RegisterSm0ctrlFieldLdfqEnumLdfq_1 Every 2 PWM opportunities
	RegisterSm0ctrlFieldLdfqEnumLdfq_1 RegisterSm0ctrlFieldLdfqEnumType = 0x1

	// RegisterSm0ctrlFieldLdfqEnumLdfq_2 Every 3 PWM opportunities
	RegisterSm0ctrlFieldLdfqEnumLdfq_2 RegisterSm0ctrlFieldLdfqEnumType = 0x2

	// RegisterSm0ctrlFieldLdfqEnumLdfq_3 Every 4 PWM opportunities
	RegisterSm0ctrlFieldLdfqEnumLdfq_3 RegisterSm0ctrlFieldLdfqEnumType = 0x3

	// RegisterSm0ctrlFieldLdfqEnumLdfq_4 Every 5 PWM opportunities
	RegisterSm0ctrlFieldLdfqEnumLdfq_4 RegisterSm0ctrlFieldLdfqEnumType = 0x4

	// RegisterSm0ctrlFieldLdfqEnumLdfq_5 Every 6 PWM opportunities
	RegisterSm0ctrlFieldLdfqEnumLdfq_5 RegisterSm0ctrlFieldLdfqEnumType = 0x5

	// RegisterSm0ctrlFieldLdfqEnumLdfq_6 Every 7 PWM opportunities
	RegisterSm0ctrlFieldLdfqEnumLdfq_6 RegisterSm0ctrlFieldLdfqEnumType = 0x6

	// RegisterSm0ctrlFieldLdfqEnumLdfq_7 Every 8 PWM opportunities
	RegisterSm0ctrlFieldLdfqEnumLdfq_7 RegisterSm0ctrlFieldLdfqEnumType = 0x7

	// RegisterSm0ctrlFieldLdfqEnumLdfq_8 Every 9 PWM opportunities
	RegisterSm0ctrlFieldLdfqEnumLdfq_8 RegisterSm0ctrlFieldLdfqEnumType = 0x8

	// RegisterSm0ctrlFieldLdfqEnumLdfq_9 Every 10 PWM opportunities
	RegisterSm0ctrlFieldLdfqEnumLdfq_9 RegisterSm0ctrlFieldLdfqEnumType = 0x9

	// RegisterSm0ctrlFieldLdfqEnumLdfq_10 Every 11 PWM opportunities
	RegisterSm0ctrlFieldLdfqEnumLdfq_10 RegisterSm0ctrlFieldLdfqEnumType = 0xa

	// RegisterSm0ctrlFieldLdfqEnumLdfq_11 Every 12 PWM opportunities
	RegisterSm0ctrlFieldLdfqEnumLdfq_11 RegisterSm0ctrlFieldLdfqEnumType = 0xb

	// RegisterSm0ctrlFieldLdfqEnumLdfq_12 Every 13 PWM opportunities
	RegisterSm0ctrlFieldLdfqEnumLdfq_12 RegisterSm0ctrlFieldLdfqEnumType = 0xc

	// RegisterSm0ctrlFieldLdfqEnumLdfq_13 Every 14 PWM opportunities
	RegisterSm0ctrlFieldLdfqEnumLdfq_13 RegisterSm0ctrlFieldLdfqEnumType = 0xd

	// RegisterSm0ctrlFieldLdfqEnumLdfq_14 Every 15 PWM opportunities
	RegisterSm0ctrlFieldLdfqEnumLdfq_14 RegisterSm0ctrlFieldLdfqEnumType = 0xe

	// RegisterSm0ctrlFieldLdfqEnumLdfq_15 Every 16 PWM opportunities
	RegisterSm0ctrlFieldLdfqEnumLdfq_15 RegisterSm0ctrlFieldLdfqEnumType = 0xf

	RegisterSm0ctrlFieldLdfqShift = 12
	RegisterSm0ctrlFieldLdfqMask  = 0xf000
)

// GetLdfq Load Frequency
func (r *RegisterSm0ctrlType) GetLdfq() RegisterSm0ctrlFieldLdfqEnumType {
	return RegisterSm0ctrlFieldLdfqEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm0ctrlFieldLdfqMask) >> RegisterSm0ctrlFieldLdfqShift)
}

// SetLdfq Load Frequency
func (r *RegisterSm0ctrlType) SetLdfq(value RegisterSm0ctrlFieldLdfqEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0ctrlFieldLdfqMask)|(uint16(value)<<RegisterSm0ctrlFieldLdfqShift))
}

// RegisterSm0val0Type Value Register 0
type RegisterSm0val0Type uint16

func (r *RegisterSm0val0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0val0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0val0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0val0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0val0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0val0FieldVal0Shift = 0
	RegisterSm0val0FieldVal0Mask  = 0xffff
)

// GetVal0 Value Register 0
func (r *RegisterSm0val0Type) GetVal0() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm0val0FieldVal0Mask) >> RegisterSm0val0FieldVal0Shift)
}

// SetVal0 Value Register 0
func (r *RegisterSm0val0Type) SetVal0(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0val0FieldVal0Mask)|(uint16(value)<<RegisterSm0val0FieldVal0Shift))
}

// RegisterSm0fracval1Type Fractional Value Register 1
type RegisterSm0fracval1Type uint16

func (r *RegisterSm0fracval1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0fracval1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0fracval1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0fracval1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0fracval1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0fracval1FieldFracval1Shift = 11
	RegisterSm0fracval1FieldFracval1Mask  = 0xf800
)

// GetFracval1 Fractional Value 1 Register
func (r *RegisterSm0fracval1Type) GetFracval1() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0fracval1FieldFracval1Mask) >> RegisterSm0fracval1FieldFracval1Shift)
}

// SetFracval1 Fractional Value 1 Register
func (r *RegisterSm0fracval1Type) SetFracval1(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0fracval1FieldFracval1Mask)|(uint16(value)<<RegisterSm0fracval1FieldFracval1Shift))
}

// RegisterSm0val1Type Value Register 1
type RegisterSm0val1Type uint16

func (r *RegisterSm0val1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0val1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0val1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0val1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0val1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0val1FieldVal1Shift = 0
	RegisterSm0val1FieldVal1Mask  = 0xffff
)

// GetVal1 Value Register 1
func (r *RegisterSm0val1Type) GetVal1() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm0val1FieldVal1Mask) >> RegisterSm0val1FieldVal1Shift)
}

// SetVal1 Value Register 1
func (r *RegisterSm0val1Type) SetVal1(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0val1FieldVal1Mask)|(uint16(value)<<RegisterSm0val1FieldVal1Shift))
}

// RegisterSm0fracval2Type Fractional Value Register 2
type RegisterSm0fracval2Type uint16

func (r *RegisterSm0fracval2Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0fracval2Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0fracval2Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0fracval2Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0fracval2Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0fracval2FieldFracval2Shift = 11
	RegisterSm0fracval2FieldFracval2Mask  = 0xf800
)

// GetFracval2 Fractional Value 2
func (r *RegisterSm0fracval2Type) GetFracval2() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0fracval2FieldFracval2Mask) >> RegisterSm0fracval2FieldFracval2Shift)
}

// SetFracval2 Fractional Value 2
func (r *RegisterSm0fracval2Type) SetFracval2(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0fracval2FieldFracval2Mask)|(uint16(value)<<RegisterSm0fracval2FieldFracval2Shift))
}

// RegisterSm0val2Type Value Register 2
type RegisterSm0val2Type uint16

func (r *RegisterSm0val2Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0val2Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0val2Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0val2Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0val2Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0val2FieldVal2Shift = 0
	RegisterSm0val2FieldVal2Mask  = 0xffff
)

// GetVal2 Value Register 2
func (r *RegisterSm0val2Type) GetVal2() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm0val2FieldVal2Mask) >> RegisterSm0val2FieldVal2Shift)
}

// SetVal2 Value Register 2
func (r *RegisterSm0val2Type) SetVal2(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0val2FieldVal2Mask)|(uint16(value)<<RegisterSm0val2FieldVal2Shift))
}

// RegisterSm0fracval3Type Fractional Value Register 3
type RegisterSm0fracval3Type uint16

func (r *RegisterSm0fracval3Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0fracval3Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0fracval3Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0fracval3Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0fracval3Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0fracval3FieldFracval3Shift = 11
	RegisterSm0fracval3FieldFracval3Mask  = 0xf800
)

// GetFracval3 Fractional Value 3
func (r *RegisterSm0fracval3Type) GetFracval3() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0fracval3FieldFracval3Mask) >> RegisterSm0fracval3FieldFracval3Shift)
}

// SetFracval3 Fractional Value 3
func (r *RegisterSm0fracval3Type) SetFracval3(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0fracval3FieldFracval3Mask)|(uint16(value)<<RegisterSm0fracval3FieldFracval3Shift))
}

// RegisterSm0val3Type Value Register 3
type RegisterSm0val3Type uint16

func (r *RegisterSm0val3Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0val3Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0val3Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0val3Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0val3Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0val3FieldVal3Shift = 0
	RegisterSm0val3FieldVal3Mask  = 0xffff
)

// GetVal3 Value Register 3
func (r *RegisterSm0val3Type) GetVal3() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm0val3FieldVal3Mask) >> RegisterSm0val3FieldVal3Shift)
}

// SetVal3 Value Register 3
func (r *RegisterSm0val3Type) SetVal3(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0val3FieldVal3Mask)|(uint16(value)<<RegisterSm0val3FieldVal3Shift))
}

// RegisterSm0fracval4Type Fractional Value Register 4
type RegisterSm0fracval4Type uint16

func (r *RegisterSm0fracval4Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0fracval4Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0fracval4Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0fracval4Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0fracval4Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0fracval4FieldFracval4Shift = 11
	RegisterSm0fracval4FieldFracval4Mask  = 0xf800
)

// GetFracval4 Fractional Value 4
func (r *RegisterSm0fracval4Type) GetFracval4() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0fracval4FieldFracval4Mask) >> RegisterSm0fracval4FieldFracval4Shift)
}

// SetFracval4 Fractional Value 4
func (r *RegisterSm0fracval4Type) SetFracval4(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0fracval4FieldFracval4Mask)|(uint16(value)<<RegisterSm0fracval4FieldFracval4Shift))
}

// RegisterSm0val4Type Value Register 4
type RegisterSm0val4Type uint16

func (r *RegisterSm0val4Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0val4Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0val4Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0val4Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0val4Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0val4FieldVal4Shift = 0
	RegisterSm0val4FieldVal4Mask  = 0xffff
)

// GetVal4 Value Register 4
func (r *RegisterSm0val4Type) GetVal4() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm0val4FieldVal4Mask) >> RegisterSm0val4FieldVal4Shift)
}

// SetVal4 Value Register 4
func (r *RegisterSm0val4Type) SetVal4(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0val4FieldVal4Mask)|(uint16(value)<<RegisterSm0val4FieldVal4Shift))
}

// RegisterSm0fracval5Type Fractional Value Register 5
type RegisterSm0fracval5Type uint16

func (r *RegisterSm0fracval5Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0fracval5Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0fracval5Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0fracval5Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0fracval5Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0fracval5FieldFracval5Shift = 11
	RegisterSm0fracval5FieldFracval5Mask  = 0xf800
)

// GetFracval5 Fractional Value 5
func (r *RegisterSm0fracval5Type) GetFracval5() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0fracval5FieldFracval5Mask) >> RegisterSm0fracval5FieldFracval5Shift)
}

// SetFracval5 Fractional Value 5
func (r *RegisterSm0fracval5Type) SetFracval5(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0fracval5FieldFracval5Mask)|(uint16(value)<<RegisterSm0fracval5FieldFracval5Shift))
}

// RegisterSm0val5Type Value Register 5
type RegisterSm0val5Type uint16

func (r *RegisterSm0val5Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0val5Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0val5Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0val5Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0val5Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0val5FieldVal5Shift = 0
	RegisterSm0val5FieldVal5Mask  = 0xffff
)

// GetVal5 Value Register 5
func (r *RegisterSm0val5Type) GetVal5() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm0val5FieldVal5Mask) >> RegisterSm0val5FieldVal5Shift)
}

// SetVal5 Value Register 5
func (r *RegisterSm0val5Type) SetVal5(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0val5FieldVal5Mask)|(uint16(value)<<RegisterSm0val5FieldVal5Shift))
}

// RegisterSm0frctrlType Fractional Control Register
type RegisterSm0frctrlType uint16

func (r *RegisterSm0frctrlType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0frctrlType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0frctrlType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0frctrlType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0frctrlType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm0frctrlFieldFrac1_enEnumType bool

const (
	// RegisterSm0frctrlFieldFrac1enEnumFrac1_en_0 Disable fractional cycle length for the PWM period.
	RegisterSm0frctrlFieldFrac1enEnumFrac1_en_0 RegisterSm0frctrlFieldFrac1_enEnumType = false

	// RegisterSm0frctrlFieldFrac1enEnumFrac1_en_1 Enable fractional cycle length for the PWM period.
	RegisterSm0frctrlFieldFrac1enEnumFrac1_en_1 RegisterSm0frctrlFieldFrac1_enEnumType = true

	RegisterSm0frctrlFieldFrac1enShift = 1
	RegisterSm0frctrlFieldFrac1enMask  = 0x2
)

// GetFrac1en Fractional Cycle PWM Period Enable
func (r *RegisterSm0frctrlType) GetFrac1en() RegisterSm0frctrlFieldFrac1_enEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0frctrlFieldFrac1enMask) != 0
}

// SetFrac1en Fractional Cycle PWM Period Enable
func (r *RegisterSm0frctrlType) SetFrac1en(value RegisterSm0frctrlFieldFrac1_enEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0frctrlFieldFrac1enMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0frctrlFieldFrac1enMask)
	}
}

type RegisterSm0frctrlFieldFrac23_enEnumType bool

const (
	// RegisterSm0frctrlFieldFrac23enEnumFrac23_en_0 Disable fractional cycle placement for PWM_A.
	RegisterSm0frctrlFieldFrac23enEnumFrac23_en_0 RegisterSm0frctrlFieldFrac23_enEnumType = false

	// RegisterSm0frctrlFieldFrac23enEnumFrac23_en_1 Enable fractional cycle placement for PWM_A.
	RegisterSm0frctrlFieldFrac23enEnumFrac23_en_1 RegisterSm0frctrlFieldFrac23_enEnumType = true

	RegisterSm0frctrlFieldFrac23enShift = 2
	RegisterSm0frctrlFieldFrac23enMask  = 0x4
)

// GetFrac23en Fractional Cycle Placement Enable for PWM_A
func (r *RegisterSm0frctrlType) GetFrac23en() RegisterSm0frctrlFieldFrac23_enEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0frctrlFieldFrac23enMask) != 0
}

// SetFrac23en Fractional Cycle Placement Enable for PWM_A
func (r *RegisterSm0frctrlType) SetFrac23en(value RegisterSm0frctrlFieldFrac23_enEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0frctrlFieldFrac23enMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0frctrlFieldFrac23enMask)
	}
}

type RegisterSm0frctrlFieldFrac45_enEnumType bool

const (
	// RegisterSm0frctrlFieldFrac45enEnumFrac45_en_0 Disable fractional cycle placement for PWM_B.
	RegisterSm0frctrlFieldFrac45enEnumFrac45_en_0 RegisterSm0frctrlFieldFrac45_enEnumType = false

	// RegisterSm0frctrlFieldFrac45enEnumFrac45_en_1 Enable fractional cycle placement for PWM_B.
	RegisterSm0frctrlFieldFrac45enEnumFrac45_en_1 RegisterSm0frctrlFieldFrac45_enEnumType = true

	RegisterSm0frctrlFieldFrac45enShift = 4
	RegisterSm0frctrlFieldFrac45enMask  = 0x10
)

// GetFrac45en Fractional Cycle Placement Enable for PWM_B
func (r *RegisterSm0frctrlType) GetFrac45en() RegisterSm0frctrlFieldFrac45_enEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0frctrlFieldFrac45enMask) != 0
}

// SetFrac45en Fractional Cycle Placement Enable for PWM_B
func (r *RegisterSm0frctrlType) SetFrac45en(value RegisterSm0frctrlFieldFrac45_enEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0frctrlFieldFrac45enMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0frctrlFieldFrac45enMask)
	}
}

type RegisterSm0frctrlFieldFrac_puEnumType bool

const (
	// RegisterSm0frctrlFieldFracpuEnumFrac_pu_0 Turn off fractional delay logic.
	RegisterSm0frctrlFieldFracpuEnumFrac_pu_0 RegisterSm0frctrlFieldFrac_puEnumType = false

	// RegisterSm0frctrlFieldFracpuEnumFrac_pu_1 Power up fractional delay logic.
	RegisterSm0frctrlFieldFracpuEnumFrac_pu_1 RegisterSm0frctrlFieldFrac_puEnumType = true

	RegisterSm0frctrlFieldFracpuShift = 8
	RegisterSm0frctrlFieldFracpuMask  = 0x100
)

// GetFracpu Fractional Delay Circuit Power Up
func (r *RegisterSm0frctrlType) GetFracpu() RegisterSm0frctrlFieldFrac_puEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0frctrlFieldFracpuMask) != 0
}

// SetFracpu Fractional Delay Circuit Power Up
func (r *RegisterSm0frctrlType) SetFracpu(value RegisterSm0frctrlFieldFrac_puEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0frctrlFieldFracpuMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0frctrlFieldFracpuMask)
	}
}

const (
	RegisterSm0frctrlFieldTestShift = 15
	RegisterSm0frctrlFieldTestMask  = 0x8000
)

// GetTest Test Status Bit
func (r *RegisterSm0frctrlType) GetTest() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0frctrlFieldTestMask) != 0
}

// RegisterSm0octrlType Output Control Register
type RegisterSm0octrlType uint16

func (r *RegisterSm0octrlType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0octrlType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0octrlType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0octrlType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0octrlType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm0octrlFieldPwmxfsEnumType uint8

const (
	// RegisterSm0octrlFieldPwmxfsEnumPwmxfs_0 Output is forced to logic 0 state prior to consideration of output polarity control.
	RegisterSm0octrlFieldPwmxfsEnumPwmxfs_0 RegisterSm0octrlFieldPwmxfsEnumType = 0x0

	// RegisterSm0octrlFieldPwmxfsEnumPwmxfs_1 Output is forced to logic 1 state prior to consideration of output polarity control.
	RegisterSm0octrlFieldPwmxfsEnumPwmxfs_1 RegisterSm0octrlFieldPwmxfsEnumType = 0x1

	// RegisterSm0octrlFieldPwmxfsEnumPwmxfs_2 Output is tristated.
	RegisterSm0octrlFieldPwmxfsEnumPwmxfs_2 RegisterSm0octrlFieldPwmxfsEnumType = 0x2

	// RegisterSm0octrlFieldPwmxfsEnumPwmxfs_3 Output is tristated.
	RegisterSm0octrlFieldPwmxfsEnumPwmxfs_3 RegisterSm0octrlFieldPwmxfsEnumType = 0x3

	RegisterSm0octrlFieldPwmxfsShift = 0
	RegisterSm0octrlFieldPwmxfsMask  = 0x3
)

// GetPwmxfs PWM_X Fault State
func (r *RegisterSm0octrlType) GetPwmxfs() RegisterSm0octrlFieldPwmxfsEnumType {
	return RegisterSm0octrlFieldPwmxfsEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm0octrlFieldPwmxfsMask) >> RegisterSm0octrlFieldPwmxfsShift)
}

// SetPwmxfs PWM_X Fault State
func (r *RegisterSm0octrlType) SetPwmxfs(value RegisterSm0octrlFieldPwmxfsEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0octrlFieldPwmxfsMask)|(uint16(value)<<RegisterSm0octrlFieldPwmxfsShift))
}

type RegisterSm0octrlFieldPwmbfsEnumType uint8

const (
	// RegisterSm0octrlFieldPwmbfsEnumPwmbfs_0 Output is forced to logic 0 state prior to consideration of output polarity control.
	RegisterSm0octrlFieldPwmbfsEnumPwmbfs_0 RegisterSm0octrlFieldPwmbfsEnumType = 0x0

	// RegisterSm0octrlFieldPwmbfsEnumPwmbfs_1 Output is forced to logic 1 state prior to consideration of output polarity control.
	RegisterSm0octrlFieldPwmbfsEnumPwmbfs_1 RegisterSm0octrlFieldPwmbfsEnumType = 0x1

	// RegisterSm0octrlFieldPwmbfsEnumPwmbfs_2 Output is tristated.
	RegisterSm0octrlFieldPwmbfsEnumPwmbfs_2 RegisterSm0octrlFieldPwmbfsEnumType = 0x2

	// RegisterSm0octrlFieldPwmbfsEnumPwmbfs_3 Output is tristated.
	RegisterSm0octrlFieldPwmbfsEnumPwmbfs_3 RegisterSm0octrlFieldPwmbfsEnumType = 0x3

	RegisterSm0octrlFieldPwmbfsShift = 2
	RegisterSm0octrlFieldPwmbfsMask  = 0xc
)

// GetPwmbfs PWM_B Fault State
func (r *RegisterSm0octrlType) GetPwmbfs() RegisterSm0octrlFieldPwmbfsEnumType {
	return RegisterSm0octrlFieldPwmbfsEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm0octrlFieldPwmbfsMask) >> RegisterSm0octrlFieldPwmbfsShift)
}

// SetPwmbfs PWM_B Fault State
func (r *RegisterSm0octrlType) SetPwmbfs(value RegisterSm0octrlFieldPwmbfsEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0octrlFieldPwmbfsMask)|(uint16(value)<<RegisterSm0octrlFieldPwmbfsShift))
}

type RegisterSm0octrlFieldPwmafsEnumType uint8

const (
	// RegisterSm0octrlFieldPwmafsEnumPwmafs_0 Output is forced to logic 0 state prior to consideration of output polarity control.
	RegisterSm0octrlFieldPwmafsEnumPwmafs_0 RegisterSm0octrlFieldPwmafsEnumType = 0x0

	// RegisterSm0octrlFieldPwmafsEnumPwmafs_1 Output is forced to logic 1 state prior to consideration of output polarity control.
	RegisterSm0octrlFieldPwmafsEnumPwmafs_1 RegisterSm0octrlFieldPwmafsEnumType = 0x1

	// RegisterSm0octrlFieldPwmafsEnumPwmafs_2 Output is tristated.
	RegisterSm0octrlFieldPwmafsEnumPwmafs_2 RegisterSm0octrlFieldPwmafsEnumType = 0x2

	// RegisterSm0octrlFieldPwmafsEnumPwmafs_3 Output is tristated.
	RegisterSm0octrlFieldPwmafsEnumPwmafs_3 RegisterSm0octrlFieldPwmafsEnumType = 0x3

	RegisterSm0octrlFieldPwmafsShift = 4
	RegisterSm0octrlFieldPwmafsMask  = 0x30
)

// GetPwmafs PWM_A Fault State
func (r *RegisterSm0octrlType) GetPwmafs() RegisterSm0octrlFieldPwmafsEnumType {
	return RegisterSm0octrlFieldPwmafsEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm0octrlFieldPwmafsMask) >> RegisterSm0octrlFieldPwmafsShift)
}

// SetPwmafs PWM_A Fault State
func (r *RegisterSm0octrlType) SetPwmafs(value RegisterSm0octrlFieldPwmafsEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0octrlFieldPwmafsMask)|(uint16(value)<<RegisterSm0octrlFieldPwmafsShift))
}

type RegisterSm0octrlFieldPolxEnumType bool

const (
	// RegisterSm0octrlFieldPolxEnumPolx_0 PWM_X output not inverted. A high level on the PWM_X pin represents the "on" or "active" state.
	RegisterSm0octrlFieldPolxEnumPolx_0 RegisterSm0octrlFieldPolxEnumType = false

	// RegisterSm0octrlFieldPolxEnumPolx_1 PWM_X output inverted. A low level on the PWM_X pin represents the "on" or "active" state.
	RegisterSm0octrlFieldPolxEnumPolx_1 RegisterSm0octrlFieldPolxEnumType = true

	RegisterSm0octrlFieldPolxShift = 8
	RegisterSm0octrlFieldPolxMask  = 0x100
)

// GetPolx PWM_X Output Polarity
func (r *RegisterSm0octrlType) GetPolx() RegisterSm0octrlFieldPolxEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0octrlFieldPolxMask) != 0
}

// SetPolx PWM_X Output Polarity
func (r *RegisterSm0octrlType) SetPolx(value RegisterSm0octrlFieldPolxEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0octrlFieldPolxMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0octrlFieldPolxMask)
	}
}

type RegisterSm0octrlFieldPolbEnumType bool

const (
	// RegisterSm0octrlFieldPolbEnumPolb_0 PWM_B output not inverted. A high level on the PWM_B pin represents the "on" or "active" state.
	RegisterSm0octrlFieldPolbEnumPolb_0 RegisterSm0octrlFieldPolbEnumType = false

	// RegisterSm0octrlFieldPolbEnumPolb_1 PWM_B output inverted. A low level on the PWM_B pin represents the "on" or "active" state.
	RegisterSm0octrlFieldPolbEnumPolb_1 RegisterSm0octrlFieldPolbEnumType = true

	RegisterSm0octrlFieldPolbShift = 9
	RegisterSm0octrlFieldPolbMask  = 0x200
)

// GetPolb PWM_B Output Polarity
func (r *RegisterSm0octrlType) GetPolb() RegisterSm0octrlFieldPolbEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0octrlFieldPolbMask) != 0
}

// SetPolb PWM_B Output Polarity
func (r *RegisterSm0octrlType) SetPolb(value RegisterSm0octrlFieldPolbEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0octrlFieldPolbMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0octrlFieldPolbMask)
	}
}

type RegisterSm0octrlFieldPolaEnumType bool

const (
	// RegisterSm0octrlFieldPolaEnumPola_0 PWM_A output not inverted. A high level on the PWM_A pin represents the "on" or "active" state.
	RegisterSm0octrlFieldPolaEnumPola_0 RegisterSm0octrlFieldPolaEnumType = false

	// RegisterSm0octrlFieldPolaEnumPola_1 PWM_A output inverted. A low level on the PWM_A pin represents the "on" or "active" state.
	RegisterSm0octrlFieldPolaEnumPola_1 RegisterSm0octrlFieldPolaEnumType = true

	RegisterSm0octrlFieldPolaShift = 10
	RegisterSm0octrlFieldPolaMask  = 0x400
)

// GetPola PWM_A Output Polarity
func (r *RegisterSm0octrlType) GetPola() RegisterSm0octrlFieldPolaEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0octrlFieldPolaMask) != 0
}

// SetPola PWM_A Output Polarity
func (r *RegisterSm0octrlType) SetPola(value RegisterSm0octrlFieldPolaEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0octrlFieldPolaMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0octrlFieldPolaMask)
	}
}

const (
	RegisterSm0octrlFieldPwmxinShift = 13
	RegisterSm0octrlFieldPwmxinMask  = 0x2000
)

// GetPwmxin PWM_X Input
func (r *RegisterSm0octrlType) GetPwmxin() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0octrlFieldPwmxinMask) != 0
}

const (
	RegisterSm0octrlFieldPwmbinShift = 14
	RegisterSm0octrlFieldPwmbinMask  = 0x4000
)

// GetPwmbin PWM_B Input
func (r *RegisterSm0octrlType) GetPwmbin() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0octrlFieldPwmbinMask) != 0
}

const (
	RegisterSm0octrlFieldPwmainShift = 15
	RegisterSm0octrlFieldPwmainMask  = 0x8000
)

// GetPwmain PWM_A Input
func (r *RegisterSm0octrlType) GetPwmain() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0octrlFieldPwmainMask) != 0
}

// RegisterSm0stsType Status Register
type RegisterSm0stsType uint16

func (r *RegisterSm0stsType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0stsType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterSm0stsType) StoreBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterSm0stsType) ClearBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), 0)
}

func (r *RegisterSm0stsType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm0stsFieldCmpfEnumType uint8

const (
	// RegisterSm0stsFieldCmpfEnumCmpf_0 No compare event has occurred for a particular VALx value.
	RegisterSm0stsFieldCmpfEnumCmpf_0 RegisterSm0stsFieldCmpfEnumType = 0x0

	// RegisterSm0stsFieldCmpfEnumCmpf_1 A compare event has occurred for a particular VALx value.
	RegisterSm0stsFieldCmpfEnumCmpf_1 RegisterSm0stsFieldCmpfEnumType = 0x1

	RegisterSm0stsFieldCmpfShift = 0
	RegisterSm0stsFieldCmpfMask  = 0x3f
)

// GetCmpf Compare Flags
func (r *RegisterSm0stsType) GetCmpf() RegisterSm0stsFieldCmpfEnumType {
	return RegisterSm0stsFieldCmpfEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm0stsFieldCmpfMask) >> RegisterSm0stsFieldCmpfShift)
}

// ClearCmpf Compare Flags
//
// ClearCmpf clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterSm0stsType) ClearCmpf(bits RegisterSm0stsFieldCmpfEnumType) {
	volatile.StoreUint16((*uint16)(r), ((uint16(bits) << RegisterSm0stsFieldCmpfShift) & RegisterSm0stsFieldCmpfMask))
}

const (
	RegisterSm0stsFieldCfx0Shift = 6
	RegisterSm0stsFieldCfx0Mask  = 0x40
)

// GetCfx0 Capture Flag X0
func (r *RegisterSm0stsType) GetCfx0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0stsFieldCfx0Mask) != 0
}

// ClearCfx0 Capture Flag X0
//
// ClearCfx0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSm0stsType) ClearCfx0() {
	volatile.StoreUint16((*uint16)(r), RegisterSm0stsFieldCfx0Mask)
}

const (
	RegisterSm0stsFieldCfx1Shift = 7
	RegisterSm0stsFieldCfx1Mask  = 0x80
)

// GetCfx1 Capture Flag X1
func (r *RegisterSm0stsType) GetCfx1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0stsFieldCfx1Mask) != 0
}

// ClearCfx1 Capture Flag X1
//
// ClearCfx1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSm0stsType) ClearCfx1() {
	volatile.StoreUint16((*uint16)(r), RegisterSm0stsFieldCfx1Mask)
}

const (
	RegisterSm0stsFieldCfb0Shift = 8
	RegisterSm0stsFieldCfb0Mask  = 0x100
)

// GetCfb0 Capture Flag B0
func (r *RegisterSm0stsType) GetCfb0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0stsFieldCfb0Mask) != 0
}

// ClearCfb0 Capture Flag B0
//
// ClearCfb0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSm0stsType) ClearCfb0() {
	volatile.StoreUint16((*uint16)(r), RegisterSm0stsFieldCfb0Mask)
}

const (
	RegisterSm0stsFieldCfb1Shift = 9
	RegisterSm0stsFieldCfb1Mask  = 0x200
)

// GetCfb1 Capture Flag B1
func (r *RegisterSm0stsType) GetCfb1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0stsFieldCfb1Mask) != 0
}

// ClearCfb1 Capture Flag B1
//
// ClearCfb1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSm0stsType) ClearCfb1() {
	volatile.StoreUint16((*uint16)(r), RegisterSm0stsFieldCfb1Mask)
}

const (
	RegisterSm0stsFieldCfa0Shift = 10
	RegisterSm0stsFieldCfa0Mask  = 0x400
)

// GetCfa0 Capture Flag A0
func (r *RegisterSm0stsType) GetCfa0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0stsFieldCfa0Mask) != 0
}

// ClearCfa0 Capture Flag A0
//
// ClearCfa0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSm0stsType) ClearCfa0() {
	volatile.StoreUint16((*uint16)(r), RegisterSm0stsFieldCfa0Mask)
}

const (
	RegisterSm0stsFieldCfa1Shift = 11
	RegisterSm0stsFieldCfa1Mask  = 0x800
)

// GetCfa1 Capture Flag A1
func (r *RegisterSm0stsType) GetCfa1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0stsFieldCfa1Mask) != 0
}

// ClearCfa1 Capture Flag A1
//
// ClearCfa1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSm0stsType) ClearCfa1() {
	volatile.StoreUint16((*uint16)(r), RegisterSm0stsFieldCfa1Mask)
}

type RegisterSm0stsFieldRfEnumType bool

const (
	// RegisterSm0stsFieldRfEnumRf_0 No new reload cycle since last STS[RF] clearing
	RegisterSm0stsFieldRfEnumRf_0 RegisterSm0stsFieldRfEnumType = false

	// RegisterSm0stsFieldRfEnumRf_1 New reload cycle since last STS[RF] clearing
	RegisterSm0stsFieldRfEnumRf_1 RegisterSm0stsFieldRfEnumType = true

	RegisterSm0stsFieldRfShift = 12
	RegisterSm0stsFieldRfMask  = 0x1000
)

// GetRf Reload Flag
func (r *RegisterSm0stsType) GetRf() RegisterSm0stsFieldRfEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0stsFieldRfMask) != 0
}

// ClearRf Reload Flag
//
// ClearRf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSm0stsType) ClearRf() {
	volatile.StoreUint16((*uint16)(r), RegisterSm0stsFieldRfMask)
}

type RegisterSm0stsFieldRefEnumType bool

const (
	// RegisterSm0stsFieldRefEnumRef_0 No reload error occurred.
	RegisterSm0stsFieldRefEnumRef_0 RegisterSm0stsFieldRefEnumType = false

	// RegisterSm0stsFieldRefEnumRef_1 Reload signal occurred with non-coherent data and MCTRL[LDOK] = 0.
	RegisterSm0stsFieldRefEnumRef_1 RegisterSm0stsFieldRefEnumType = true

	RegisterSm0stsFieldRefShift = 13
	RegisterSm0stsFieldRefMask  = 0x2000
)

// GetRef Reload Error Flag
func (r *RegisterSm0stsType) GetRef() RegisterSm0stsFieldRefEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0stsFieldRefMask) != 0
}

// ClearRef Reload Error Flag
//
// ClearRef clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSm0stsType) ClearRef() {
	volatile.StoreUint16((*uint16)(r), RegisterSm0stsFieldRefMask)
}

type RegisterSm0stsFieldRufEnumType bool

const (
	// RegisterSm0stsFieldRufEnumRuf_0 No register update has occurred since last reload.
	RegisterSm0stsFieldRufEnumRuf_0 RegisterSm0stsFieldRufEnumType = false

	// RegisterSm0stsFieldRufEnumRuf_1 At least one of the double buffered registers has been updated since the last reload.
	RegisterSm0stsFieldRufEnumRuf_1 RegisterSm0stsFieldRufEnumType = true

	RegisterSm0stsFieldRufShift = 14
	RegisterSm0stsFieldRufMask  = 0x4000
)

// GetRuf Registers Updated Flag
func (r *RegisterSm0stsType) GetRuf() RegisterSm0stsFieldRufEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0stsFieldRufMask) != 0
}

// RegisterSm0intenType Interrupt Enable Register
type RegisterSm0intenType uint16

func (r *RegisterSm0intenType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0intenType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0intenType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0intenType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0intenType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm0intenFieldCmpieEnumType uint8

const (
	// RegisterSm0intenFieldCmpieEnumCmpie_0 The corresponding STS[CMPF] bit will not cause an interrupt request.
	RegisterSm0intenFieldCmpieEnumCmpie_0 RegisterSm0intenFieldCmpieEnumType = 0x0

	// RegisterSm0intenFieldCmpieEnumCmpie_1 The corresponding STS[CMPF] bit will cause an interrupt request.
	RegisterSm0intenFieldCmpieEnumCmpie_1 RegisterSm0intenFieldCmpieEnumType = 0x1

	RegisterSm0intenFieldCmpieShift = 0
	RegisterSm0intenFieldCmpieMask  = 0x3f
)

// GetCmpie Compare Interrupt Enables
func (r *RegisterSm0intenType) GetCmpie() RegisterSm0intenFieldCmpieEnumType {
	return RegisterSm0intenFieldCmpieEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm0intenFieldCmpieMask) >> RegisterSm0intenFieldCmpieShift)
}

// SetCmpie Compare Interrupt Enables
func (r *RegisterSm0intenType) SetCmpie(value RegisterSm0intenFieldCmpieEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0intenFieldCmpieMask)|(uint16(value)<<RegisterSm0intenFieldCmpieShift))
}

type RegisterSm0intenFieldCx0ieEnumType bool

const (
	// RegisterSm0intenFieldCx0ieEnumCx0ie_0 Interrupt request disabled for STS[CFX0].
	RegisterSm0intenFieldCx0ieEnumCx0ie_0 RegisterSm0intenFieldCx0ieEnumType = false

	// RegisterSm0intenFieldCx0ieEnumCx0ie_1 Interrupt request enabled for STS[CFX0].
	RegisterSm0intenFieldCx0ieEnumCx0ie_1 RegisterSm0intenFieldCx0ieEnumType = true

	RegisterSm0intenFieldCx0ieShift = 6
	RegisterSm0intenFieldCx0ieMask  = 0x40
)

// GetCx0ie Capture X 0 Interrupt Enable
func (r *RegisterSm0intenType) GetCx0ie() RegisterSm0intenFieldCx0ieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0intenFieldCx0ieMask) != 0
}

// SetCx0ie Capture X 0 Interrupt Enable
func (r *RegisterSm0intenType) SetCx0ie(value RegisterSm0intenFieldCx0ieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0intenFieldCx0ieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0intenFieldCx0ieMask)
	}
}

type RegisterSm0intenFieldCx1ieEnumType bool

const (
	// RegisterSm0intenFieldCx1ieEnumCx1ie_0 Interrupt request disabled for STS[CFX1].
	RegisterSm0intenFieldCx1ieEnumCx1ie_0 RegisterSm0intenFieldCx1ieEnumType = false

	// RegisterSm0intenFieldCx1ieEnumCx1ie_1 Interrupt request enabled for STS[CFX1].
	RegisterSm0intenFieldCx1ieEnumCx1ie_1 RegisterSm0intenFieldCx1ieEnumType = true

	RegisterSm0intenFieldCx1ieShift = 7
	RegisterSm0intenFieldCx1ieMask  = 0x80
)

// GetCx1ie Capture X 1 Interrupt Enable
func (r *RegisterSm0intenType) GetCx1ie() RegisterSm0intenFieldCx1ieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0intenFieldCx1ieMask) != 0
}

// SetCx1ie Capture X 1 Interrupt Enable
func (r *RegisterSm0intenType) SetCx1ie(value RegisterSm0intenFieldCx1ieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0intenFieldCx1ieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0intenFieldCx1ieMask)
	}
}

type RegisterSm0intenFieldCb0ieEnumType bool

const (
	// RegisterSm0intenFieldCb0ieEnumCb0ie_0 Interrupt request disabled for STS[CFB0].
	RegisterSm0intenFieldCb0ieEnumCb0ie_0 RegisterSm0intenFieldCb0ieEnumType = false

	// RegisterSm0intenFieldCb0ieEnumCb0ie_1 Interrupt request enabled for STS[CFB0].
	RegisterSm0intenFieldCb0ieEnumCb0ie_1 RegisterSm0intenFieldCb0ieEnumType = true

	RegisterSm0intenFieldCb0ieShift = 8
	RegisterSm0intenFieldCb0ieMask  = 0x100
)

// GetCb0ie Capture B 0 Interrupt Enable
func (r *RegisterSm0intenType) GetCb0ie() RegisterSm0intenFieldCb0ieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0intenFieldCb0ieMask) != 0
}

// SetCb0ie Capture B 0 Interrupt Enable
func (r *RegisterSm0intenType) SetCb0ie(value RegisterSm0intenFieldCb0ieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0intenFieldCb0ieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0intenFieldCb0ieMask)
	}
}

type RegisterSm0intenFieldCb1ieEnumType bool

const (
	// RegisterSm0intenFieldCb1ieEnumCb1ie_0 Interrupt request disabled for STS[CFB1].
	RegisterSm0intenFieldCb1ieEnumCb1ie_0 RegisterSm0intenFieldCb1ieEnumType = false

	// RegisterSm0intenFieldCb1ieEnumCb1ie_1 Interrupt request enabled for STS[CFB1].
	RegisterSm0intenFieldCb1ieEnumCb1ie_1 RegisterSm0intenFieldCb1ieEnumType = true

	RegisterSm0intenFieldCb1ieShift = 9
	RegisterSm0intenFieldCb1ieMask  = 0x200
)

// GetCb1ie Capture B 1 Interrupt Enable
func (r *RegisterSm0intenType) GetCb1ie() RegisterSm0intenFieldCb1ieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0intenFieldCb1ieMask) != 0
}

// SetCb1ie Capture B 1 Interrupt Enable
func (r *RegisterSm0intenType) SetCb1ie(value RegisterSm0intenFieldCb1ieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0intenFieldCb1ieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0intenFieldCb1ieMask)
	}
}

type RegisterSm0intenFieldCa0ieEnumType bool

const (
	// RegisterSm0intenFieldCa0ieEnumCa0ie_0 Interrupt request disabled for STS[CFA0].
	RegisterSm0intenFieldCa0ieEnumCa0ie_0 RegisterSm0intenFieldCa0ieEnumType = false

	// RegisterSm0intenFieldCa0ieEnumCa0ie_1 Interrupt request enabled for STS[CFA0].
	RegisterSm0intenFieldCa0ieEnumCa0ie_1 RegisterSm0intenFieldCa0ieEnumType = true

	RegisterSm0intenFieldCa0ieShift = 10
	RegisterSm0intenFieldCa0ieMask  = 0x400
)

// GetCa0ie Capture A 0 Interrupt Enable
func (r *RegisterSm0intenType) GetCa0ie() RegisterSm0intenFieldCa0ieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0intenFieldCa0ieMask) != 0
}

// SetCa0ie Capture A 0 Interrupt Enable
func (r *RegisterSm0intenType) SetCa0ie(value RegisterSm0intenFieldCa0ieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0intenFieldCa0ieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0intenFieldCa0ieMask)
	}
}

type RegisterSm0intenFieldCa1ieEnumType bool

const (
	// RegisterSm0intenFieldCa1ieEnumCa1ie_0 Interrupt request disabled for STS[CFA1].
	RegisterSm0intenFieldCa1ieEnumCa1ie_0 RegisterSm0intenFieldCa1ieEnumType = false

	// RegisterSm0intenFieldCa1ieEnumCa1ie_1 Interrupt request enabled for STS[CFA1].
	RegisterSm0intenFieldCa1ieEnumCa1ie_1 RegisterSm0intenFieldCa1ieEnumType = true

	RegisterSm0intenFieldCa1ieShift = 11
	RegisterSm0intenFieldCa1ieMask  = 0x800
)

// GetCa1ie Capture A 1 Interrupt Enable
func (r *RegisterSm0intenType) GetCa1ie() RegisterSm0intenFieldCa1ieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0intenFieldCa1ieMask) != 0
}

// SetCa1ie Capture A 1 Interrupt Enable
func (r *RegisterSm0intenType) SetCa1ie(value RegisterSm0intenFieldCa1ieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0intenFieldCa1ieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0intenFieldCa1ieMask)
	}
}

type RegisterSm0intenFieldRieEnumType bool

const (
	// RegisterSm0intenFieldRieEnumRie_0 STS[RF] CPU interrupt requests disabled
	RegisterSm0intenFieldRieEnumRie_0 RegisterSm0intenFieldRieEnumType = false

	// RegisterSm0intenFieldRieEnumRie_1 STS[RF] CPU interrupt requests enabled
	RegisterSm0intenFieldRieEnumRie_1 RegisterSm0intenFieldRieEnumType = true

	RegisterSm0intenFieldRieShift = 12
	RegisterSm0intenFieldRieMask  = 0x1000
)

// GetRie Reload Interrupt Enable
func (r *RegisterSm0intenType) GetRie() RegisterSm0intenFieldRieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0intenFieldRieMask) != 0
}

// SetRie Reload Interrupt Enable
func (r *RegisterSm0intenType) SetRie(value RegisterSm0intenFieldRieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0intenFieldRieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0intenFieldRieMask)
	}
}

type RegisterSm0intenFieldReieEnumType bool

const (
	// RegisterSm0intenFieldReieEnumReie_0 STS[REF] CPU interrupt requests disabled
	RegisterSm0intenFieldReieEnumReie_0 RegisterSm0intenFieldReieEnumType = false

	// RegisterSm0intenFieldReieEnumReie_1 STS[REF] CPU interrupt requests enabled
	RegisterSm0intenFieldReieEnumReie_1 RegisterSm0intenFieldReieEnumType = true

	RegisterSm0intenFieldReieShift = 13
	RegisterSm0intenFieldReieMask  = 0x2000
)

// GetReie Reload Error Interrupt Enable
func (r *RegisterSm0intenType) GetReie() RegisterSm0intenFieldReieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0intenFieldReieMask) != 0
}

// SetReie Reload Error Interrupt Enable
func (r *RegisterSm0intenType) SetReie(value RegisterSm0intenFieldReieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0intenFieldReieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0intenFieldReieMask)
	}
}

// RegisterSm0dmaenType DMA Enable Register
type RegisterSm0dmaenType uint16

func (r *RegisterSm0dmaenType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0dmaenType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0dmaenType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0dmaenType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0dmaenType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0dmaenFieldCx0deShift = 0
	RegisterSm0dmaenFieldCx0deMask  = 0x1
)

// GetCx0de Capture X0 FIFO DMA Enable
func (r *RegisterSm0dmaenType) GetCx0de() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0dmaenFieldCx0deMask) != 0
}

// SetCx0de Capture X0 FIFO DMA Enable
func (r *RegisterSm0dmaenType) SetCx0de(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0dmaenFieldCx0deMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0dmaenFieldCx0deMask)
	}
}

const (
	RegisterSm0dmaenFieldCx1deShift = 1
	RegisterSm0dmaenFieldCx1deMask  = 0x2
)

// GetCx1de Capture X1 FIFO DMA Enable
func (r *RegisterSm0dmaenType) GetCx1de() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0dmaenFieldCx1deMask) != 0
}

// SetCx1de Capture X1 FIFO DMA Enable
func (r *RegisterSm0dmaenType) SetCx1de(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0dmaenFieldCx1deMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0dmaenFieldCx1deMask)
	}
}

const (
	RegisterSm0dmaenFieldCb0deShift = 2
	RegisterSm0dmaenFieldCb0deMask  = 0x4
)

// GetCb0de Capture B0 FIFO DMA Enable
func (r *RegisterSm0dmaenType) GetCb0de() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0dmaenFieldCb0deMask) != 0
}

// SetCb0de Capture B0 FIFO DMA Enable
func (r *RegisterSm0dmaenType) SetCb0de(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0dmaenFieldCb0deMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0dmaenFieldCb0deMask)
	}
}

const (
	RegisterSm0dmaenFieldCb1deShift = 3
	RegisterSm0dmaenFieldCb1deMask  = 0x8
)

// GetCb1de Capture B1 FIFO DMA Enable
func (r *RegisterSm0dmaenType) GetCb1de() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0dmaenFieldCb1deMask) != 0
}

// SetCb1de Capture B1 FIFO DMA Enable
func (r *RegisterSm0dmaenType) SetCb1de(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0dmaenFieldCb1deMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0dmaenFieldCb1deMask)
	}
}

const (
	RegisterSm0dmaenFieldCa0deShift = 4
	RegisterSm0dmaenFieldCa0deMask  = 0x10
)

// GetCa0de Capture A0 FIFO DMA Enable
func (r *RegisterSm0dmaenType) GetCa0de() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0dmaenFieldCa0deMask) != 0
}

// SetCa0de Capture A0 FIFO DMA Enable
func (r *RegisterSm0dmaenType) SetCa0de(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0dmaenFieldCa0deMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0dmaenFieldCa0deMask)
	}
}

const (
	RegisterSm0dmaenFieldCa1deShift = 5
	RegisterSm0dmaenFieldCa1deMask  = 0x20
)

// GetCa1de Capture A1 FIFO DMA Enable
func (r *RegisterSm0dmaenType) GetCa1de() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0dmaenFieldCa1deMask) != 0
}

// SetCa1de Capture A1 FIFO DMA Enable
func (r *RegisterSm0dmaenType) SetCa1de(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0dmaenFieldCa1deMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0dmaenFieldCa1deMask)
	}
}

type RegisterSm0dmaenFieldCaptdeEnumType uint8

const (
	// RegisterSm0dmaenFieldCaptdeEnumCaptde_0 Read DMA requests disabled.
	RegisterSm0dmaenFieldCaptdeEnumCaptde_0 RegisterSm0dmaenFieldCaptdeEnumType = 0x0

	// RegisterSm0dmaenFieldCaptdeEnumCaptde_1 Exceeding a FIFO watermark sets the DMA read request. This requires at least one of DMAEN[CA1DE], DMAEN[CA0DE], DMAEN[CB1DE], DMAEN[CB0DE], DMAEN[CX1DE], or DMAEN[CX0DE] to also be set in order to determine to which watermark(s) the DMA request is sensitive.
	RegisterSm0dmaenFieldCaptdeEnumCaptde_1 RegisterSm0dmaenFieldCaptdeEnumType = 0x1

	// RegisterSm0dmaenFieldCaptdeEnumCaptde_2 A local sync (VAL1 matches counter) sets the read DMA request.
	RegisterSm0dmaenFieldCaptdeEnumCaptde_2 RegisterSm0dmaenFieldCaptdeEnumType = 0x2

	// RegisterSm0dmaenFieldCaptdeEnumCaptde_3 A local reload (STS[RF] being set) sets the read DMA request.
	RegisterSm0dmaenFieldCaptdeEnumCaptde_3 RegisterSm0dmaenFieldCaptdeEnumType = 0x3

	RegisterSm0dmaenFieldCaptdeShift = 6
	RegisterSm0dmaenFieldCaptdeMask  = 0xc0
)

// GetCaptde Capture DMA Enable Source Select
func (r *RegisterSm0dmaenType) GetCaptde() RegisterSm0dmaenFieldCaptdeEnumType {
	return RegisterSm0dmaenFieldCaptdeEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm0dmaenFieldCaptdeMask) >> RegisterSm0dmaenFieldCaptdeShift)
}

// SetCaptde Capture DMA Enable Source Select
func (r *RegisterSm0dmaenType) SetCaptde(value RegisterSm0dmaenFieldCaptdeEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0dmaenFieldCaptdeMask)|(uint16(value)<<RegisterSm0dmaenFieldCaptdeShift))
}

type RegisterSm0dmaenFieldFandEnumType bool

const (
	// RegisterSm0dmaenFieldFandEnumFand_0 Selected FIFO watermarks are OR'ed together.
	RegisterSm0dmaenFieldFandEnumFand_0 RegisterSm0dmaenFieldFandEnumType = false

	// RegisterSm0dmaenFieldFandEnumFand_1 Selected FIFO watermarks are AND'ed together.
	RegisterSm0dmaenFieldFandEnumFand_1 RegisterSm0dmaenFieldFandEnumType = true

	RegisterSm0dmaenFieldFandShift = 8
	RegisterSm0dmaenFieldFandMask  = 0x100
)

// GetFand FIFO Watermark AND Control
func (r *RegisterSm0dmaenType) GetFand() RegisterSm0dmaenFieldFandEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0dmaenFieldFandMask) != 0
}

// SetFand FIFO Watermark AND Control
func (r *RegisterSm0dmaenType) SetFand(value RegisterSm0dmaenFieldFandEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0dmaenFieldFandMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0dmaenFieldFandMask)
	}
}

type RegisterSm0dmaenFieldValdeEnumType bool

const (
	// RegisterSm0dmaenFieldValdeEnumValde_0 DMA write requests disabled
	RegisterSm0dmaenFieldValdeEnumValde_0 RegisterSm0dmaenFieldValdeEnumType = false

	// RegisterSm0dmaenFieldValdeEnumValde_1 DMA write requests for the VALx and FRACVALx registers enabled
	RegisterSm0dmaenFieldValdeEnumValde_1 RegisterSm0dmaenFieldValdeEnumType = true

	RegisterSm0dmaenFieldValdeShift = 9
	RegisterSm0dmaenFieldValdeMask  = 0x200
)

// GetValde Value Registers DMA Enable
func (r *RegisterSm0dmaenType) GetValde() RegisterSm0dmaenFieldValdeEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0dmaenFieldValdeMask) != 0
}

// SetValde Value Registers DMA Enable
func (r *RegisterSm0dmaenType) SetValde(value RegisterSm0dmaenFieldValdeEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0dmaenFieldValdeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0dmaenFieldValdeMask)
	}
}

// RegisterSm0tctrlType Output Trigger Control Register
type RegisterSm0tctrlType uint16

func (r *RegisterSm0tctrlType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0tctrlType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0tctrlType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0tctrlType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0tctrlType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm0tctrlFieldOut_trig_enEnumType uint8

const (
	// RegisterSm0tctrlFieldOuttrigenEnumOut_trig_en_0 PWM_OUT_TRIGx will not set when the counter value matches the VALx value.
	RegisterSm0tctrlFieldOuttrigenEnumOut_trig_en_0 RegisterSm0tctrlFieldOut_trig_enEnumType = 0x0

	// RegisterSm0tctrlFieldOuttrigenEnumOut_trig_en_1 PWM_OUT_TRIGx will set when the counter value matches the VALx value.
	RegisterSm0tctrlFieldOuttrigenEnumOut_trig_en_1 RegisterSm0tctrlFieldOut_trig_enEnumType = 0x1

	RegisterSm0tctrlFieldOuttrigenShift = 0
	RegisterSm0tctrlFieldOuttrigenMask  = 0x3f
)

// GetOuttrigen Output Trigger Enables
func (r *RegisterSm0tctrlType) GetOuttrigen() RegisterSm0tctrlFieldOut_trig_enEnumType {
	return RegisterSm0tctrlFieldOut_trig_enEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm0tctrlFieldOuttrigenMask) >> RegisterSm0tctrlFieldOuttrigenShift)
}

// SetOuttrigen Output Trigger Enables
func (r *RegisterSm0tctrlType) SetOuttrigen(value RegisterSm0tctrlFieldOut_trig_enEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0tctrlFieldOuttrigenMask)|(uint16(value)<<RegisterSm0tctrlFieldOuttrigenShift))
}

type RegisterSm0tctrlFieldTrgfrqEnumType bool

const (
	// RegisterSm0tctrlFieldTrgfrqEnumTrgfrq_0 Trigger outputs are generated during every PWM period even if the PWM is not reloaded every period due to CTRL[LDFQ] being non-zero.
	RegisterSm0tctrlFieldTrgfrqEnumTrgfrq_0 RegisterSm0tctrlFieldTrgfrqEnumType = false

	// RegisterSm0tctrlFieldTrgfrqEnumTrgfrq_1 Trigger outputs are generated only during the final PWM period prior to a reload opportunity when the PWM is not reloaded every period due to CTRL[LDFQ] being non-zero.
	RegisterSm0tctrlFieldTrgfrqEnumTrgfrq_1 RegisterSm0tctrlFieldTrgfrqEnumType = true

	RegisterSm0tctrlFieldTrgfrqShift = 12
	RegisterSm0tctrlFieldTrgfrqMask  = 0x1000
)

// GetTrgfrq Trigger frequency
func (r *RegisterSm0tctrlType) GetTrgfrq() RegisterSm0tctrlFieldTrgfrqEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0tctrlFieldTrgfrqMask) != 0
}

// SetTrgfrq Trigger frequency
func (r *RegisterSm0tctrlType) SetTrgfrq(value RegisterSm0tctrlFieldTrgfrqEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0tctrlFieldTrgfrqMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0tctrlFieldTrgfrqMask)
	}
}

type RegisterSm0tctrlFieldPwbot1EnumType bool

const (
	// RegisterSm0tctrlFieldPwbot1EnumPwbot1_0 Route the PWM_OUT_TRIG1 signal to PWM_OUT_TRIG1 port.
	RegisterSm0tctrlFieldPwbot1EnumPwbot1_0 RegisterSm0tctrlFieldPwbot1EnumType = false

	// RegisterSm0tctrlFieldPwbot1EnumPwbot1_1 Route the PWMB output to the PWM_OUT_TRIG1 port.
	RegisterSm0tctrlFieldPwbot1EnumPwbot1_1 RegisterSm0tctrlFieldPwbot1EnumType = true

	RegisterSm0tctrlFieldPwbot1Shift = 14
	RegisterSm0tctrlFieldPwbot1Mask  = 0x4000
)

// GetPwbot1 Output Trigger 1 Source Select
func (r *RegisterSm0tctrlType) GetPwbot1() RegisterSm0tctrlFieldPwbot1EnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0tctrlFieldPwbot1Mask) != 0
}

// SetPwbot1 Output Trigger 1 Source Select
func (r *RegisterSm0tctrlType) SetPwbot1(value RegisterSm0tctrlFieldPwbot1EnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0tctrlFieldPwbot1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0tctrlFieldPwbot1Mask)
	}
}

type RegisterSm0tctrlFieldPwaot0EnumType bool

const (
	// RegisterSm0tctrlFieldPwaot0EnumPwaot0_0 Route the PWM_OUT_TRIG0 signal to PWM_OUT_TRIG0 port.
	RegisterSm0tctrlFieldPwaot0EnumPwaot0_0 RegisterSm0tctrlFieldPwaot0EnumType = false

	// RegisterSm0tctrlFieldPwaot0EnumPwaot0_1 Route the PWMA output to the PWM_OUT_TRIG0 port.
	RegisterSm0tctrlFieldPwaot0EnumPwaot0_1 RegisterSm0tctrlFieldPwaot0EnumType = true

	RegisterSm0tctrlFieldPwaot0Shift = 15
	RegisterSm0tctrlFieldPwaot0Mask  = 0x8000
)

// GetPwaot0 Output Trigger 0 Source Select
func (r *RegisterSm0tctrlType) GetPwaot0() RegisterSm0tctrlFieldPwaot0EnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0tctrlFieldPwaot0Mask) != 0
}

// SetPwaot0 Output Trigger 0 Source Select
func (r *RegisterSm0tctrlType) SetPwaot0(value RegisterSm0tctrlFieldPwaot0EnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0tctrlFieldPwaot0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0tctrlFieldPwaot0Mask)
	}
}

// RegisterSm0dismap0Type Fault Disable Mapping Register 0
type RegisterSm0dismap0Type uint16

func (r *RegisterSm0dismap0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0dismap0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0dismap0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0dismap0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0dismap0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0dismap0FieldDis0aShift = 0
	RegisterSm0dismap0FieldDis0aMask  = 0xf
)

// GetDis0a PWM_A Fault Disable Mask 0
func (r *RegisterSm0dismap0Type) GetDis0a() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0dismap0FieldDis0aMask) >> RegisterSm0dismap0FieldDis0aShift)
}

// SetDis0a PWM_A Fault Disable Mask 0
func (r *RegisterSm0dismap0Type) SetDis0a(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0dismap0FieldDis0aMask)|(uint16(value)<<RegisterSm0dismap0FieldDis0aShift))
}

const (
	RegisterSm0dismap0FieldDis0bShift = 4
	RegisterSm0dismap0FieldDis0bMask  = 0xf0
)

// GetDis0b PWM_B Fault Disable Mask 0
func (r *RegisterSm0dismap0Type) GetDis0b() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0dismap0FieldDis0bMask) >> RegisterSm0dismap0FieldDis0bShift)
}

// SetDis0b PWM_B Fault Disable Mask 0
func (r *RegisterSm0dismap0Type) SetDis0b(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0dismap0FieldDis0bMask)|(uint16(value)<<RegisterSm0dismap0FieldDis0bShift))
}

const (
	RegisterSm0dismap0FieldDis0xShift = 8
	RegisterSm0dismap0FieldDis0xMask  = 0xf00
)

// GetDis0x PWM_X Fault Disable Mask 0
func (r *RegisterSm0dismap0Type) GetDis0x() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0dismap0FieldDis0xMask) >> RegisterSm0dismap0FieldDis0xShift)
}

// SetDis0x PWM_X Fault Disable Mask 0
func (r *RegisterSm0dismap0Type) SetDis0x(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0dismap0FieldDis0xMask)|(uint16(value)<<RegisterSm0dismap0FieldDis0xShift))
}

// RegisterSm0dismap1Type Fault Disable Mapping Register 1
type RegisterSm0dismap1Type uint16

func (r *RegisterSm0dismap1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0dismap1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0dismap1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0dismap1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0dismap1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0dismap1FieldDis1aShift = 0
	RegisterSm0dismap1FieldDis1aMask  = 0xf
)

// GetDis1a PWM_A Fault Disable Mask 1
func (r *RegisterSm0dismap1Type) GetDis1a() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0dismap1FieldDis1aMask) >> RegisterSm0dismap1FieldDis1aShift)
}

// SetDis1a PWM_A Fault Disable Mask 1
func (r *RegisterSm0dismap1Type) SetDis1a(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0dismap1FieldDis1aMask)|(uint16(value)<<RegisterSm0dismap1FieldDis1aShift))
}

const (
	RegisterSm0dismap1FieldDis1bShift = 4
	RegisterSm0dismap1FieldDis1bMask  = 0xf0
)

// GetDis1b PWM_B Fault Disable Mask 1
func (r *RegisterSm0dismap1Type) GetDis1b() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0dismap1FieldDis1bMask) >> RegisterSm0dismap1FieldDis1bShift)
}

// SetDis1b PWM_B Fault Disable Mask 1
func (r *RegisterSm0dismap1Type) SetDis1b(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0dismap1FieldDis1bMask)|(uint16(value)<<RegisterSm0dismap1FieldDis1bShift))
}

const (
	RegisterSm0dismap1FieldDis1xShift = 8
	RegisterSm0dismap1FieldDis1xMask  = 0xf00
)

// GetDis1x PWM_X Fault Disable Mask 1
func (r *RegisterSm0dismap1Type) GetDis1x() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0dismap1FieldDis1xMask) >> RegisterSm0dismap1FieldDis1xShift)
}

// SetDis1x PWM_X Fault Disable Mask 1
func (r *RegisterSm0dismap1Type) SetDis1x(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0dismap1FieldDis1xMask)|(uint16(value)<<RegisterSm0dismap1FieldDis1xShift))
}

// RegisterSm0dtcnt0Type Deadtime Count Register 0
type RegisterSm0dtcnt0Type uint16

func (r *RegisterSm0dtcnt0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0dtcnt0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0dtcnt0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0dtcnt0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0dtcnt0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0dtcnt0FieldDtcnt0Shift = 0
	RegisterSm0dtcnt0FieldDtcnt0Mask  = 0xffff
)

// GetDtcnt0 DTCNT0
func (r *RegisterSm0dtcnt0Type) GetDtcnt0() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm0dtcnt0FieldDtcnt0Mask) >> RegisterSm0dtcnt0FieldDtcnt0Shift)
}

// SetDtcnt0 DTCNT0
func (r *RegisterSm0dtcnt0Type) SetDtcnt0(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0dtcnt0FieldDtcnt0Mask)|(uint16(value)<<RegisterSm0dtcnt0FieldDtcnt0Shift))
}

// RegisterSm0dtcnt1Type Deadtime Count Register 1
type RegisterSm0dtcnt1Type uint16

func (r *RegisterSm0dtcnt1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0dtcnt1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0dtcnt1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0dtcnt1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0dtcnt1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0dtcnt1FieldDtcnt1Shift = 0
	RegisterSm0dtcnt1FieldDtcnt1Mask  = 0xffff
)

// GetDtcnt1 DTCNT1
func (r *RegisterSm0dtcnt1Type) GetDtcnt1() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm0dtcnt1FieldDtcnt1Mask) >> RegisterSm0dtcnt1FieldDtcnt1Shift)
}

// SetDtcnt1 DTCNT1
func (r *RegisterSm0dtcnt1Type) SetDtcnt1(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0dtcnt1FieldDtcnt1Mask)|(uint16(value)<<RegisterSm0dtcnt1FieldDtcnt1Shift))
}

// RegisterSm0captctrlaType Capture Control A Register
type RegisterSm0captctrlaType uint16

func (r *RegisterSm0captctrlaType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0captctrlaType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0captctrlaType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0captctrlaType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0captctrlaType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm0captctrlaFieldArmaEnumType bool

const (
	// RegisterSm0captctrlaFieldArmaEnumArma_0 Input capture operation is disabled.
	RegisterSm0captctrlaFieldArmaEnumArma_0 RegisterSm0captctrlaFieldArmaEnumType = false

	// RegisterSm0captctrlaFieldArmaEnumArma_1 Input capture operation as specified by CAPTCTRLA[EDGAx] is enabled.
	RegisterSm0captctrlaFieldArmaEnumArma_1 RegisterSm0captctrlaFieldArmaEnumType = true

	RegisterSm0captctrlaFieldArmaShift = 0
	RegisterSm0captctrlaFieldArmaMask  = 0x1
)

// GetArma Arm A
func (r *RegisterSm0captctrlaType) GetArma() RegisterSm0captctrlaFieldArmaEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0captctrlaFieldArmaMask) != 0
}

// SetArma Arm A
func (r *RegisterSm0captctrlaType) SetArma(value RegisterSm0captctrlaFieldArmaEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0captctrlaFieldArmaMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0captctrlaFieldArmaMask)
	}
}

type RegisterSm0captctrlaFieldOneshotaEnumType bool

const (
	// RegisterSm0captctrlaFieldOneshotaEnumOneshota_0 Free running mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after CAPTCTRLA[ARMA] is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and capture circuit 0 is re-armed. The process continues indefinitely.If only one of the capture circuits is enabled, then captures continue indefinitely on the enabled capture circuit.
	RegisterSm0captctrlaFieldOneshotaEnumOneshota_0 RegisterSm0captctrlaFieldOneshotaEnumType = false

	// RegisterSm0captctrlaFieldOneshotaEnumOneshota_1 One shot mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after CAPTCTRLA[ARMA] is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and CAPTCTRLA[ARMA] is cleared. No further captures will be performed until CAPTCTRLA[ARMA] is set again.If only one of the capture circuits is enabled, then a single capture will occur on the enabled capture circuit and CAPTCTRLA[ARMA] is then cleared.
	RegisterSm0captctrlaFieldOneshotaEnumOneshota_1 RegisterSm0captctrlaFieldOneshotaEnumType = true

	RegisterSm0captctrlaFieldOneshotaShift = 1
	RegisterSm0captctrlaFieldOneshotaMask  = 0x2
)

// GetOneshota One Shot Mode A
func (r *RegisterSm0captctrlaType) GetOneshota() RegisterSm0captctrlaFieldOneshotaEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0captctrlaFieldOneshotaMask) != 0
}

// SetOneshota One Shot Mode A
func (r *RegisterSm0captctrlaType) SetOneshota(value RegisterSm0captctrlaFieldOneshotaEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0captctrlaFieldOneshotaMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0captctrlaFieldOneshotaMask)
	}
}

type RegisterSm0captctrlaFieldEdga0EnumType uint8

const (
	// RegisterSm0captctrlaFieldEdga0EnumEdga0_0 Disabled
	RegisterSm0captctrlaFieldEdga0EnumEdga0_0 RegisterSm0captctrlaFieldEdga0EnumType = 0x0

	// RegisterSm0captctrlaFieldEdga0EnumEdga0_1 Capture falling edges
	RegisterSm0captctrlaFieldEdga0EnumEdga0_1 RegisterSm0captctrlaFieldEdga0EnumType = 0x1

	// RegisterSm0captctrlaFieldEdga0EnumEdga0_2 Capture rising edges
	RegisterSm0captctrlaFieldEdga0EnumEdga0_2 RegisterSm0captctrlaFieldEdga0EnumType = 0x2

	// RegisterSm0captctrlaFieldEdga0EnumEdga0_3 Capture any edge
	RegisterSm0captctrlaFieldEdga0EnumEdga0_3 RegisterSm0captctrlaFieldEdga0EnumType = 0x3

	RegisterSm0captctrlaFieldEdga0Shift = 2
	RegisterSm0captctrlaFieldEdga0Mask  = 0xc
)

// GetEdga0 Edge A 0
func (r *RegisterSm0captctrlaType) GetEdga0() RegisterSm0captctrlaFieldEdga0EnumType {
	return RegisterSm0captctrlaFieldEdga0EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm0captctrlaFieldEdga0Mask) >> RegisterSm0captctrlaFieldEdga0Shift)
}

// SetEdga0 Edge A 0
func (r *RegisterSm0captctrlaType) SetEdga0(value RegisterSm0captctrlaFieldEdga0EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0captctrlaFieldEdga0Mask)|(uint16(value)<<RegisterSm0captctrlaFieldEdga0Shift))
}

type RegisterSm0captctrlaFieldEdga1EnumType uint8

const (
	// RegisterSm0captctrlaFieldEdga1EnumEdga1_0 Disabled
	RegisterSm0captctrlaFieldEdga1EnumEdga1_0 RegisterSm0captctrlaFieldEdga1EnumType = 0x0

	// RegisterSm0captctrlaFieldEdga1EnumEdga1_1 Capture falling edges
	RegisterSm0captctrlaFieldEdga1EnumEdga1_1 RegisterSm0captctrlaFieldEdga1EnumType = 0x1

	// RegisterSm0captctrlaFieldEdga1EnumEdga1_2 Capture rising edges
	RegisterSm0captctrlaFieldEdga1EnumEdga1_2 RegisterSm0captctrlaFieldEdga1EnumType = 0x2

	// RegisterSm0captctrlaFieldEdga1EnumEdga1_3 Capture any edge
	RegisterSm0captctrlaFieldEdga1EnumEdga1_3 RegisterSm0captctrlaFieldEdga1EnumType = 0x3

	RegisterSm0captctrlaFieldEdga1Shift = 4
	RegisterSm0captctrlaFieldEdga1Mask  = 0x30
)

// GetEdga1 Edge A 1
func (r *RegisterSm0captctrlaType) GetEdga1() RegisterSm0captctrlaFieldEdga1EnumType {
	return RegisterSm0captctrlaFieldEdga1EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm0captctrlaFieldEdga1Mask) >> RegisterSm0captctrlaFieldEdga1Shift)
}

// SetEdga1 Edge A 1
func (r *RegisterSm0captctrlaType) SetEdga1(value RegisterSm0captctrlaFieldEdga1EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0captctrlaFieldEdga1Mask)|(uint16(value)<<RegisterSm0captctrlaFieldEdga1Shift))
}

type RegisterSm0captctrlaFieldInp_selaEnumType bool

const (
	// RegisterSm0captctrlaFieldInpselaEnumInp_sela_0 Raw PWM_A input signal selected as source.
	RegisterSm0captctrlaFieldInpselaEnumInp_sela_0 RegisterSm0captctrlaFieldInp_selaEnumType = false

	// RegisterSm0captctrlaFieldInpselaEnumInp_sela_1 Output of edge counter/compare selected as source. Note that when this bitfield is set to 1, the internal edge counter is enabled and the rising and/or falling edges specified by the CAPTCTRLA[EDGA0] and CAPTCTRLA[EDGA1] fields are ignored. The software must still place a value other than 00 in either or both of the CAPTCTLRA[EDGA0] and/or CAPTCTRLA[EDGA1] fields in order to enable one or both of the capture registers.
	RegisterSm0captctrlaFieldInpselaEnumInp_sela_1 RegisterSm0captctrlaFieldInp_selaEnumType = true

	RegisterSm0captctrlaFieldInpselaShift = 6
	RegisterSm0captctrlaFieldInpselaMask  = 0x40
)

// GetInpsela Input Select A
func (r *RegisterSm0captctrlaType) GetInpsela() RegisterSm0captctrlaFieldInp_selaEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0captctrlaFieldInpselaMask) != 0
}

// SetInpsela Input Select A
func (r *RegisterSm0captctrlaType) SetInpsela(value RegisterSm0captctrlaFieldInp_selaEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0captctrlaFieldInpselaMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0captctrlaFieldInpselaMask)
	}
}

type RegisterSm0captctrlaFieldEdgcnta_enEnumType bool

const (
	// RegisterSm0captctrlaFieldEdgcntaenEnumEdgcnta_en_0 Edge counter disabled and held in reset
	RegisterSm0captctrlaFieldEdgcntaenEnumEdgcnta_en_0 RegisterSm0captctrlaFieldEdgcnta_enEnumType = false

	// RegisterSm0captctrlaFieldEdgcntaenEnumEdgcnta_en_1 Edge counter enabled
	RegisterSm0captctrlaFieldEdgcntaenEnumEdgcnta_en_1 RegisterSm0captctrlaFieldEdgcnta_enEnumType = true

	RegisterSm0captctrlaFieldEdgcntaenShift = 7
	RegisterSm0captctrlaFieldEdgcntaenMask  = 0x80
)

// GetEdgcntaen Edge Counter A Enable
func (r *RegisterSm0captctrlaType) GetEdgcntaen() RegisterSm0captctrlaFieldEdgcnta_enEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0captctrlaFieldEdgcntaenMask) != 0
}

// SetEdgcntaen Edge Counter A Enable
func (r *RegisterSm0captctrlaType) SetEdgcntaen(value RegisterSm0captctrlaFieldEdgcnta_enEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0captctrlaFieldEdgcntaenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0captctrlaFieldEdgcntaenMask)
	}
}

const (
	RegisterSm0captctrlaFieldCfawmShift = 8
	RegisterSm0captctrlaFieldCfawmMask  = 0x300
)

// GetCfawm Capture A FIFOs Water Mark
func (r *RegisterSm0captctrlaType) GetCfawm() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0captctrlaFieldCfawmMask) >> RegisterSm0captctrlaFieldCfawmShift)
}

// SetCfawm Capture A FIFOs Water Mark
func (r *RegisterSm0captctrlaType) SetCfawm(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0captctrlaFieldCfawmMask)|(uint16(value)<<RegisterSm0captctrlaFieldCfawmShift))
}

const (
	RegisterSm0captctrlaFieldCa0cntShift = 10
	RegisterSm0captctrlaFieldCa0cntMask  = 0x1c00
)

// GetCa0cnt Capture A0 FIFO Word Count
func (r *RegisterSm0captctrlaType) GetCa0cnt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0captctrlaFieldCa0cntMask) >> RegisterSm0captctrlaFieldCa0cntShift)
}

const (
	RegisterSm0captctrlaFieldCa1cntShift = 13
	RegisterSm0captctrlaFieldCa1cntMask  = 0xe000
)

// GetCa1cnt Capture A1 FIFO Word Count
func (r *RegisterSm0captctrlaType) GetCa1cnt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0captctrlaFieldCa1cntMask) >> RegisterSm0captctrlaFieldCa1cntShift)
}

// RegisterSm0captcompaType Capture Compare A Register
type RegisterSm0captcompaType uint16

func (r *RegisterSm0captcompaType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0captcompaType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0captcompaType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0captcompaType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0captcompaType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0captcompaFieldEdgcmpaShift = 0
	RegisterSm0captcompaFieldEdgcmpaMask  = 0xff
)

// GetEdgcmpa Edge Compare A
func (r *RegisterSm0captcompaType) GetEdgcmpa() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0captcompaFieldEdgcmpaMask) >> RegisterSm0captcompaFieldEdgcmpaShift)
}

// SetEdgcmpa Edge Compare A
func (r *RegisterSm0captcompaType) SetEdgcmpa(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0captcompaFieldEdgcmpaMask)|(uint16(value)<<RegisterSm0captcompaFieldEdgcmpaShift))
}

const (
	RegisterSm0captcompaFieldEdgcntaShift = 8
	RegisterSm0captcompaFieldEdgcntaMask  = 0xff00
)

// GetEdgcnta Edge Counter A
func (r *RegisterSm0captcompaType) GetEdgcnta() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0captcompaFieldEdgcntaMask) >> RegisterSm0captcompaFieldEdgcntaShift)
}

// RegisterSm0captctrlbType Capture Control B Register
type RegisterSm0captctrlbType uint16

func (r *RegisterSm0captctrlbType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0captctrlbType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0captctrlbType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0captctrlbType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0captctrlbType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm0captctrlbFieldArmbEnumType bool

const (
	// RegisterSm0captctrlbFieldArmbEnumArmb_0 Input capture operation is disabled.
	RegisterSm0captctrlbFieldArmbEnumArmb_0 RegisterSm0captctrlbFieldArmbEnumType = false

	// RegisterSm0captctrlbFieldArmbEnumArmb_1 Input capture operation as specified by CAPTCTRLB[EDGBx] is enabled.
	RegisterSm0captctrlbFieldArmbEnumArmb_1 RegisterSm0captctrlbFieldArmbEnumType = true

	RegisterSm0captctrlbFieldArmbShift = 0
	RegisterSm0captctrlbFieldArmbMask  = 0x1
)

// GetArmb Arm B
func (r *RegisterSm0captctrlbType) GetArmb() RegisterSm0captctrlbFieldArmbEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0captctrlbFieldArmbMask) != 0
}

// SetArmb Arm B
func (r *RegisterSm0captctrlbType) SetArmb(value RegisterSm0captctrlbFieldArmbEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0captctrlbFieldArmbMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0captctrlbFieldArmbMask)
	}
}

type RegisterSm0captctrlbFieldOneshotbEnumType bool

const (
	// RegisterSm0captctrlbFieldOneshotbEnumOneshotb_0 Free running mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after CAPTCTRLB[ARMB] is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and capture circuit 0 is re-armed. The process continues indefinitely.If only one of the capture circuits is enabled, then captures continue indefinitely on the enabled capture circuit.
	RegisterSm0captctrlbFieldOneshotbEnumOneshotb_0 RegisterSm0captctrlbFieldOneshotbEnumType = false

	// RegisterSm0captctrlbFieldOneshotbEnumOneshotb_1 One shot mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after CAPTCTRLB[ARMB] is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and CAPTCTRLB[ARMB] is cleared. No further captures will be performed until CAPTCTRLB[ARMB] is set again.If only one of the capture circuits is enabled, then a single capture will occur on the enabled capture circuit and CAPTCTRLB[ARMB] is then cleared.
	RegisterSm0captctrlbFieldOneshotbEnumOneshotb_1 RegisterSm0captctrlbFieldOneshotbEnumType = true

	RegisterSm0captctrlbFieldOneshotbShift = 1
	RegisterSm0captctrlbFieldOneshotbMask  = 0x2
)

// GetOneshotb One Shot Mode B
func (r *RegisterSm0captctrlbType) GetOneshotb() RegisterSm0captctrlbFieldOneshotbEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0captctrlbFieldOneshotbMask) != 0
}

// SetOneshotb One Shot Mode B
func (r *RegisterSm0captctrlbType) SetOneshotb(value RegisterSm0captctrlbFieldOneshotbEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0captctrlbFieldOneshotbMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0captctrlbFieldOneshotbMask)
	}
}

type RegisterSm0captctrlbFieldEdgb0EnumType uint8

const (
	// RegisterSm0captctrlbFieldEdgb0EnumEdgb0_0 Disabled
	RegisterSm0captctrlbFieldEdgb0EnumEdgb0_0 RegisterSm0captctrlbFieldEdgb0EnumType = 0x0

	// RegisterSm0captctrlbFieldEdgb0EnumEdgb0_1 Capture falling edges
	RegisterSm0captctrlbFieldEdgb0EnumEdgb0_1 RegisterSm0captctrlbFieldEdgb0EnumType = 0x1

	// RegisterSm0captctrlbFieldEdgb0EnumEdgb0_2 Capture rising edges
	RegisterSm0captctrlbFieldEdgb0EnumEdgb0_2 RegisterSm0captctrlbFieldEdgb0EnumType = 0x2

	// RegisterSm0captctrlbFieldEdgb0EnumEdgb0_3 Capture any edge
	RegisterSm0captctrlbFieldEdgb0EnumEdgb0_3 RegisterSm0captctrlbFieldEdgb0EnumType = 0x3

	RegisterSm0captctrlbFieldEdgb0Shift = 2
	RegisterSm0captctrlbFieldEdgb0Mask  = 0xc
)

// GetEdgb0 Edge B 0
func (r *RegisterSm0captctrlbType) GetEdgb0() RegisterSm0captctrlbFieldEdgb0EnumType {
	return RegisterSm0captctrlbFieldEdgb0EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm0captctrlbFieldEdgb0Mask) >> RegisterSm0captctrlbFieldEdgb0Shift)
}

// SetEdgb0 Edge B 0
func (r *RegisterSm0captctrlbType) SetEdgb0(value RegisterSm0captctrlbFieldEdgb0EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0captctrlbFieldEdgb0Mask)|(uint16(value)<<RegisterSm0captctrlbFieldEdgb0Shift))
}

type RegisterSm0captctrlbFieldEdgb1EnumType uint8

const (
	// RegisterSm0captctrlbFieldEdgb1EnumEdgb1_0 Disabled
	RegisterSm0captctrlbFieldEdgb1EnumEdgb1_0 RegisterSm0captctrlbFieldEdgb1EnumType = 0x0

	// RegisterSm0captctrlbFieldEdgb1EnumEdgb1_1 Capture falling edges
	RegisterSm0captctrlbFieldEdgb1EnumEdgb1_1 RegisterSm0captctrlbFieldEdgb1EnumType = 0x1

	// RegisterSm0captctrlbFieldEdgb1EnumEdgb1_2 Capture rising edges
	RegisterSm0captctrlbFieldEdgb1EnumEdgb1_2 RegisterSm0captctrlbFieldEdgb1EnumType = 0x2

	// RegisterSm0captctrlbFieldEdgb1EnumEdgb1_3 Capture any edge
	RegisterSm0captctrlbFieldEdgb1EnumEdgb1_3 RegisterSm0captctrlbFieldEdgb1EnumType = 0x3

	RegisterSm0captctrlbFieldEdgb1Shift = 4
	RegisterSm0captctrlbFieldEdgb1Mask  = 0x30
)

// GetEdgb1 Edge B 1
func (r *RegisterSm0captctrlbType) GetEdgb1() RegisterSm0captctrlbFieldEdgb1EnumType {
	return RegisterSm0captctrlbFieldEdgb1EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm0captctrlbFieldEdgb1Mask) >> RegisterSm0captctrlbFieldEdgb1Shift)
}

// SetEdgb1 Edge B 1
func (r *RegisterSm0captctrlbType) SetEdgb1(value RegisterSm0captctrlbFieldEdgb1EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0captctrlbFieldEdgb1Mask)|(uint16(value)<<RegisterSm0captctrlbFieldEdgb1Shift))
}

type RegisterSm0captctrlbFieldInp_selbEnumType bool

const (
	// RegisterSm0captctrlbFieldInpselbEnumInp_selb_0 Raw PWM_B input signal selected as source.
	RegisterSm0captctrlbFieldInpselbEnumInp_selb_0 RegisterSm0captctrlbFieldInp_selbEnumType = false

	// RegisterSm0captctrlbFieldInpselbEnumInp_selb_1 Output of edge counter/compare selected as source. Note that when this bitfield is set to 1, the internal edge counter is enabled and the rising and/or falling edges specified by the CAPTCTRLB[EDGB0] and CAPTCTRLB[EDGB1] fields are ignored. The software must still place a value other than 00 in either or both of the CAPTCTLRB[EDGB0] and/or CAPTCTRLB[EDGB1] fields in order to enable one or both of the capture registers.
	RegisterSm0captctrlbFieldInpselbEnumInp_selb_1 RegisterSm0captctrlbFieldInp_selbEnumType = true

	RegisterSm0captctrlbFieldInpselbShift = 6
	RegisterSm0captctrlbFieldInpselbMask  = 0x40
)

// GetInpselb Input Select B
func (r *RegisterSm0captctrlbType) GetInpselb() RegisterSm0captctrlbFieldInp_selbEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0captctrlbFieldInpselbMask) != 0
}

// SetInpselb Input Select B
func (r *RegisterSm0captctrlbType) SetInpselb(value RegisterSm0captctrlbFieldInp_selbEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0captctrlbFieldInpselbMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0captctrlbFieldInpselbMask)
	}
}

type RegisterSm0captctrlbFieldEdgcntb_enEnumType bool

const (
	// RegisterSm0captctrlbFieldEdgcntbenEnumEdgcntb_en_0 Edge counter disabled and held in reset
	RegisterSm0captctrlbFieldEdgcntbenEnumEdgcntb_en_0 RegisterSm0captctrlbFieldEdgcntb_enEnumType = false

	// RegisterSm0captctrlbFieldEdgcntbenEnumEdgcntb_en_1 Edge counter enabled
	RegisterSm0captctrlbFieldEdgcntbenEnumEdgcntb_en_1 RegisterSm0captctrlbFieldEdgcntb_enEnumType = true

	RegisterSm0captctrlbFieldEdgcntbenShift = 7
	RegisterSm0captctrlbFieldEdgcntbenMask  = 0x80
)

// GetEdgcntben Edge Counter B Enable
func (r *RegisterSm0captctrlbType) GetEdgcntben() RegisterSm0captctrlbFieldEdgcntb_enEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0captctrlbFieldEdgcntbenMask) != 0
}

// SetEdgcntben Edge Counter B Enable
func (r *RegisterSm0captctrlbType) SetEdgcntben(value RegisterSm0captctrlbFieldEdgcntb_enEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0captctrlbFieldEdgcntbenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0captctrlbFieldEdgcntbenMask)
	}
}

const (
	RegisterSm0captctrlbFieldCfbwmShift = 8
	RegisterSm0captctrlbFieldCfbwmMask  = 0x300
)

// GetCfbwm Capture B FIFOs Water Mark
func (r *RegisterSm0captctrlbType) GetCfbwm() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0captctrlbFieldCfbwmMask) >> RegisterSm0captctrlbFieldCfbwmShift)
}

// SetCfbwm Capture B FIFOs Water Mark
func (r *RegisterSm0captctrlbType) SetCfbwm(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0captctrlbFieldCfbwmMask)|(uint16(value)<<RegisterSm0captctrlbFieldCfbwmShift))
}

const (
	RegisterSm0captctrlbFieldCb0cntShift = 10
	RegisterSm0captctrlbFieldCb0cntMask  = 0x1c00
)

// GetCb0cnt Capture B0 FIFO Word Count
func (r *RegisterSm0captctrlbType) GetCb0cnt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0captctrlbFieldCb0cntMask) >> RegisterSm0captctrlbFieldCb0cntShift)
}

const (
	RegisterSm0captctrlbFieldCb1cntShift = 13
	RegisterSm0captctrlbFieldCb1cntMask  = 0xe000
)

// GetCb1cnt Capture B1 FIFO Word Count
func (r *RegisterSm0captctrlbType) GetCb1cnt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0captctrlbFieldCb1cntMask) >> RegisterSm0captctrlbFieldCb1cntShift)
}

// RegisterSm0captcompbType Capture Compare B Register
type RegisterSm0captcompbType uint16

func (r *RegisterSm0captcompbType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0captcompbType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0captcompbType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0captcompbType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0captcompbType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0captcompbFieldEdgcmpbShift = 0
	RegisterSm0captcompbFieldEdgcmpbMask  = 0xff
)

// GetEdgcmpb Edge Compare B
func (r *RegisterSm0captcompbType) GetEdgcmpb() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0captcompbFieldEdgcmpbMask) >> RegisterSm0captcompbFieldEdgcmpbShift)
}

// SetEdgcmpb Edge Compare B
func (r *RegisterSm0captcompbType) SetEdgcmpb(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0captcompbFieldEdgcmpbMask)|(uint16(value)<<RegisterSm0captcompbFieldEdgcmpbShift))
}

const (
	RegisterSm0captcompbFieldEdgcntbShift = 8
	RegisterSm0captcompbFieldEdgcntbMask  = 0xff00
)

// GetEdgcntb Edge Counter B
func (r *RegisterSm0captcompbType) GetEdgcntb() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0captcompbFieldEdgcntbMask) >> RegisterSm0captcompbFieldEdgcntbShift)
}

// RegisterSm0captctrlxType Capture Control X Register
type RegisterSm0captctrlxType uint16

func (r *RegisterSm0captctrlxType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0captctrlxType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0captctrlxType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0captctrlxType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0captctrlxType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm0captctrlxFieldArmxEnumType bool

const (
	// RegisterSm0captctrlxFieldArmxEnumArmx_0 Input capture operation is disabled.
	RegisterSm0captctrlxFieldArmxEnumArmx_0 RegisterSm0captctrlxFieldArmxEnumType = false

	// RegisterSm0captctrlxFieldArmxEnumArmx_1 Input capture operation as specified by CAPTCTRLX[EDGXx] is enabled.
	RegisterSm0captctrlxFieldArmxEnumArmx_1 RegisterSm0captctrlxFieldArmxEnumType = true

	RegisterSm0captctrlxFieldArmxShift = 0
	RegisterSm0captctrlxFieldArmxMask  = 0x1
)

// GetArmx Arm X
func (r *RegisterSm0captctrlxType) GetArmx() RegisterSm0captctrlxFieldArmxEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0captctrlxFieldArmxMask) != 0
}

// SetArmx Arm X
func (r *RegisterSm0captctrlxType) SetArmx(value RegisterSm0captctrlxFieldArmxEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0captctrlxFieldArmxMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0captctrlxFieldArmxMask)
	}
}

type RegisterSm0captctrlxFieldOneshotxEnumType bool

const (
	// RegisterSm0captctrlxFieldOneshotxEnumOneshotx_0 Free running mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after the ARMX bit is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and capture circuit 0 is re-armed. The process continues indefinitely.If only one of the capture circuits is enabled, then captures continue indefinitely on the enabled capture circuit.
	RegisterSm0captctrlxFieldOneshotxEnumOneshotx_0 RegisterSm0captctrlxFieldOneshotxEnumType = false

	// RegisterSm0captctrlxFieldOneshotxEnumOneshotx_1 One shot mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after the ARMX bit is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and the ARMX bit is cleared. No further captures will be performed until the ARMX bit is set again.If only one of the capture circuits is enabled, then a single capture will occur on the enabled capture circuit and the ARMX bit is then cleared.
	RegisterSm0captctrlxFieldOneshotxEnumOneshotx_1 RegisterSm0captctrlxFieldOneshotxEnumType = true

	RegisterSm0captctrlxFieldOneshotxShift = 1
	RegisterSm0captctrlxFieldOneshotxMask  = 0x2
)

// GetOneshotx One Shot Mode Aux
func (r *RegisterSm0captctrlxType) GetOneshotx() RegisterSm0captctrlxFieldOneshotxEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0captctrlxFieldOneshotxMask) != 0
}

// SetOneshotx One Shot Mode Aux
func (r *RegisterSm0captctrlxType) SetOneshotx(value RegisterSm0captctrlxFieldOneshotxEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0captctrlxFieldOneshotxMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0captctrlxFieldOneshotxMask)
	}
}

type RegisterSm0captctrlxFieldEdgx0EnumType uint8

const (
	// RegisterSm0captctrlxFieldEdgx0EnumEdgx0_0 Disabled
	RegisterSm0captctrlxFieldEdgx0EnumEdgx0_0 RegisterSm0captctrlxFieldEdgx0EnumType = 0x0

	// RegisterSm0captctrlxFieldEdgx0EnumEdgx0_1 Capture falling edges
	RegisterSm0captctrlxFieldEdgx0EnumEdgx0_1 RegisterSm0captctrlxFieldEdgx0EnumType = 0x1

	// RegisterSm0captctrlxFieldEdgx0EnumEdgx0_2 Capture rising edges
	RegisterSm0captctrlxFieldEdgx0EnumEdgx0_2 RegisterSm0captctrlxFieldEdgx0EnumType = 0x2

	// RegisterSm0captctrlxFieldEdgx0EnumEdgx0_3 Capture any edge
	RegisterSm0captctrlxFieldEdgx0EnumEdgx0_3 RegisterSm0captctrlxFieldEdgx0EnumType = 0x3

	RegisterSm0captctrlxFieldEdgx0Shift = 2
	RegisterSm0captctrlxFieldEdgx0Mask  = 0xc
)

// GetEdgx0 Edge X 0
func (r *RegisterSm0captctrlxType) GetEdgx0() RegisterSm0captctrlxFieldEdgx0EnumType {
	return RegisterSm0captctrlxFieldEdgx0EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm0captctrlxFieldEdgx0Mask) >> RegisterSm0captctrlxFieldEdgx0Shift)
}

// SetEdgx0 Edge X 0
func (r *RegisterSm0captctrlxType) SetEdgx0(value RegisterSm0captctrlxFieldEdgx0EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0captctrlxFieldEdgx0Mask)|(uint16(value)<<RegisterSm0captctrlxFieldEdgx0Shift))
}

type RegisterSm0captctrlxFieldEdgx1EnumType uint8

const (
	// RegisterSm0captctrlxFieldEdgx1EnumEdgx1_0 Disabled
	RegisterSm0captctrlxFieldEdgx1EnumEdgx1_0 RegisterSm0captctrlxFieldEdgx1EnumType = 0x0

	// RegisterSm0captctrlxFieldEdgx1EnumEdgx1_1 Capture falling edges
	RegisterSm0captctrlxFieldEdgx1EnumEdgx1_1 RegisterSm0captctrlxFieldEdgx1EnumType = 0x1

	// RegisterSm0captctrlxFieldEdgx1EnumEdgx1_2 Capture rising edges
	RegisterSm0captctrlxFieldEdgx1EnumEdgx1_2 RegisterSm0captctrlxFieldEdgx1EnumType = 0x2

	// RegisterSm0captctrlxFieldEdgx1EnumEdgx1_3 Capture any edge
	RegisterSm0captctrlxFieldEdgx1EnumEdgx1_3 RegisterSm0captctrlxFieldEdgx1EnumType = 0x3

	RegisterSm0captctrlxFieldEdgx1Shift = 4
	RegisterSm0captctrlxFieldEdgx1Mask  = 0x30
)

// GetEdgx1 Edge X 1
func (r *RegisterSm0captctrlxType) GetEdgx1() RegisterSm0captctrlxFieldEdgx1EnumType {
	return RegisterSm0captctrlxFieldEdgx1EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm0captctrlxFieldEdgx1Mask) >> RegisterSm0captctrlxFieldEdgx1Shift)
}

// SetEdgx1 Edge X 1
func (r *RegisterSm0captctrlxType) SetEdgx1(value RegisterSm0captctrlxFieldEdgx1EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0captctrlxFieldEdgx1Mask)|(uint16(value)<<RegisterSm0captctrlxFieldEdgx1Shift))
}

type RegisterSm0captctrlxFieldInp_selxEnumType bool

const (
	// RegisterSm0captctrlxFieldInpselxEnumInp_selx_0 Raw PWM_X input signal selected as source.
	RegisterSm0captctrlxFieldInpselxEnumInp_selx_0 RegisterSm0captctrlxFieldInp_selxEnumType = false

	// RegisterSm0captctrlxFieldInpselxEnumInp_selx_1 Output of edge counter/compare selected as source. Note that when this bitfield is set to 1, the internal edge counter is enabled and the rising and/or falling edges specified by the CAPTCTRLX[EDGX0] and CAPTCTRLX[EDGX1] fields are ignored. The software must still place a value other than 00 in either or both of the CAPTCTLRX[EDGX0] and/or CAPTCTRLX[EDGX1] fields in order to enable one or both of the capture registers.
	RegisterSm0captctrlxFieldInpselxEnumInp_selx_1 RegisterSm0captctrlxFieldInp_selxEnumType = true

	RegisterSm0captctrlxFieldInpselxShift = 6
	RegisterSm0captctrlxFieldInpselxMask  = 0x40
)

// GetInpselx Input Select X
func (r *RegisterSm0captctrlxType) GetInpselx() RegisterSm0captctrlxFieldInp_selxEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0captctrlxFieldInpselxMask) != 0
}

// SetInpselx Input Select X
func (r *RegisterSm0captctrlxType) SetInpselx(value RegisterSm0captctrlxFieldInp_selxEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0captctrlxFieldInpselxMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0captctrlxFieldInpselxMask)
	}
}

type RegisterSm0captctrlxFieldEdgcntx_enEnumType bool

const (
	// RegisterSm0captctrlxFieldEdgcntxenEnumEdgcntx_en_0 Edge counter disabled and held in reset
	RegisterSm0captctrlxFieldEdgcntxenEnumEdgcntx_en_0 RegisterSm0captctrlxFieldEdgcntx_enEnumType = false

	// RegisterSm0captctrlxFieldEdgcntxenEnumEdgcntx_en_1 Edge counter enabled
	RegisterSm0captctrlxFieldEdgcntxenEnumEdgcntx_en_1 RegisterSm0captctrlxFieldEdgcntx_enEnumType = true

	RegisterSm0captctrlxFieldEdgcntxenShift = 7
	RegisterSm0captctrlxFieldEdgcntxenMask  = 0x80
)

// GetEdgcntxen Edge Counter X Enable
func (r *RegisterSm0captctrlxType) GetEdgcntxen() RegisterSm0captctrlxFieldEdgcntx_enEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm0captctrlxFieldEdgcntxenMask) != 0
}

// SetEdgcntxen Edge Counter X Enable
func (r *RegisterSm0captctrlxType) SetEdgcntxen(value RegisterSm0captctrlxFieldEdgcntx_enEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm0captctrlxFieldEdgcntxenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm0captctrlxFieldEdgcntxenMask)
	}
}

const (
	RegisterSm0captctrlxFieldCfxwmShift = 8
	RegisterSm0captctrlxFieldCfxwmMask  = 0x300
)

// GetCfxwm Capture X FIFOs Water Mark
func (r *RegisterSm0captctrlxType) GetCfxwm() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0captctrlxFieldCfxwmMask) >> RegisterSm0captctrlxFieldCfxwmShift)
}

// SetCfxwm Capture X FIFOs Water Mark
func (r *RegisterSm0captctrlxType) SetCfxwm(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0captctrlxFieldCfxwmMask)|(uint16(value)<<RegisterSm0captctrlxFieldCfxwmShift))
}

const (
	RegisterSm0captctrlxFieldCx0cntShift = 10
	RegisterSm0captctrlxFieldCx0cntMask  = 0x1c00
)

// GetCx0cnt Capture X0 FIFO Word Count
func (r *RegisterSm0captctrlxType) GetCx0cnt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0captctrlxFieldCx0cntMask) >> RegisterSm0captctrlxFieldCx0cntShift)
}

const (
	RegisterSm0captctrlxFieldCx1cntShift = 13
	RegisterSm0captctrlxFieldCx1cntMask  = 0xe000
)

// GetCx1cnt Capture X1 FIFO Word Count
func (r *RegisterSm0captctrlxType) GetCx1cnt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0captctrlxFieldCx1cntMask) >> RegisterSm0captctrlxFieldCx1cntShift)
}

// RegisterSm0captcompxType Capture Compare X Register
type RegisterSm0captcompxType uint16

func (r *RegisterSm0captcompxType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0captcompxType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0captcompxType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0captcompxType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0captcompxType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0captcompxFieldEdgcmpxShift = 0
	RegisterSm0captcompxFieldEdgcmpxMask  = 0xff
)

// GetEdgcmpx Edge Compare X
func (r *RegisterSm0captcompxType) GetEdgcmpx() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0captcompxFieldEdgcmpxMask) >> RegisterSm0captcompxFieldEdgcmpxShift)
}

// SetEdgcmpx Edge Compare X
func (r *RegisterSm0captcompxType) SetEdgcmpx(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm0captcompxFieldEdgcmpxMask)|(uint16(value)<<RegisterSm0captcompxFieldEdgcmpxShift))
}

const (
	RegisterSm0captcompxFieldEdgcntxShift = 8
	RegisterSm0captcompxFieldEdgcntxMask  = 0xff00
)

// GetEdgcntx Edge Counter X
func (r *RegisterSm0captcompxType) GetEdgcntx() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0captcompxFieldEdgcntxMask) >> RegisterSm0captcompxFieldEdgcntxShift)
}

// RegisterSm0cval0Type Capture Value 0 Register
type RegisterSm0cval0Type uint16

func (r *RegisterSm0cval0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0cval0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0cval0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0cval0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0cval0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0cval0FieldCaptval0Shift = 0
	RegisterSm0cval0FieldCaptval0Mask  = 0xffff
)

// GetCaptval0 CAPTVAL0
func (r *RegisterSm0cval0Type) GetCaptval0() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm0cval0FieldCaptval0Mask) >> RegisterSm0cval0FieldCaptval0Shift)
}

// RegisterSm0cval0cycType Capture Value 0 Cycle Register
type RegisterSm0cval0cycType uint16

func (r *RegisterSm0cval0cycType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0cval0cycType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0cval0cycType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0cval0cycType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0cval0cycType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0cval0cycFieldCval0cycShift = 0
	RegisterSm0cval0cycFieldCval0cycMask  = 0xf
)

// GetCval0cyc CVAL0CYC
func (r *RegisterSm0cval0cycType) GetCval0cyc() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0cval0cycFieldCval0cycMask) >> RegisterSm0cval0cycFieldCval0cycShift)
}

// RegisterSm0cval1Type Capture Value 1 Register
type RegisterSm0cval1Type uint16

func (r *RegisterSm0cval1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0cval1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0cval1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0cval1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0cval1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0cval1FieldCaptval1Shift = 0
	RegisterSm0cval1FieldCaptval1Mask  = 0xffff
)

// GetCaptval1 CAPTVAL1
func (r *RegisterSm0cval1Type) GetCaptval1() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm0cval1FieldCaptval1Mask) >> RegisterSm0cval1FieldCaptval1Shift)
}

// RegisterSm0cval1cycType Capture Value 1 Cycle Register
type RegisterSm0cval1cycType uint16

func (r *RegisterSm0cval1cycType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0cval1cycType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0cval1cycType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0cval1cycType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0cval1cycType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0cval1cycFieldCval1cycShift = 0
	RegisterSm0cval1cycFieldCval1cycMask  = 0xf
)

// GetCval1cyc CVAL1CYC
func (r *RegisterSm0cval1cycType) GetCval1cyc() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0cval1cycFieldCval1cycMask) >> RegisterSm0cval1cycFieldCval1cycShift)
}

// RegisterSm0cval2Type Capture Value 2 Register
type RegisterSm0cval2Type uint16

func (r *RegisterSm0cval2Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0cval2Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0cval2Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0cval2Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0cval2Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0cval2FieldCaptval2Shift = 0
	RegisterSm0cval2FieldCaptval2Mask  = 0xffff
)

// GetCaptval2 CAPTVAL2
func (r *RegisterSm0cval2Type) GetCaptval2() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm0cval2FieldCaptval2Mask) >> RegisterSm0cval2FieldCaptval2Shift)
}

// RegisterSm0cval2cycType Capture Value 2 Cycle Register
type RegisterSm0cval2cycType uint16

func (r *RegisterSm0cval2cycType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0cval2cycType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0cval2cycType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0cval2cycType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0cval2cycType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0cval2cycFieldCval2cycShift = 0
	RegisterSm0cval2cycFieldCval2cycMask  = 0xf
)

// GetCval2cyc CVAL2CYC
func (r *RegisterSm0cval2cycType) GetCval2cyc() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0cval2cycFieldCval2cycMask) >> RegisterSm0cval2cycFieldCval2cycShift)
}

// RegisterSm0cval3Type Capture Value 3 Register
type RegisterSm0cval3Type uint16

func (r *RegisterSm0cval3Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0cval3Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0cval3Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0cval3Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0cval3Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0cval3FieldCaptval3Shift = 0
	RegisterSm0cval3FieldCaptval3Mask  = 0xffff
)

// GetCaptval3 CAPTVAL3
func (r *RegisterSm0cval3Type) GetCaptval3() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm0cval3FieldCaptval3Mask) >> RegisterSm0cval3FieldCaptval3Shift)
}

// RegisterSm0cval3cycType Capture Value 3 Cycle Register
type RegisterSm0cval3cycType uint16

func (r *RegisterSm0cval3cycType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0cval3cycType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0cval3cycType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0cval3cycType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0cval3cycType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0cval3cycFieldCval3cycShift = 0
	RegisterSm0cval3cycFieldCval3cycMask  = 0xf
)

// GetCval3cyc CVAL3CYC
func (r *RegisterSm0cval3cycType) GetCval3cyc() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0cval3cycFieldCval3cycMask) >> RegisterSm0cval3cycFieldCval3cycShift)
}

// RegisterSm0cval4Type Capture Value 4 Register
type RegisterSm0cval4Type uint16

func (r *RegisterSm0cval4Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0cval4Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0cval4Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0cval4Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0cval4Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0cval4FieldCaptval4Shift = 0
	RegisterSm0cval4FieldCaptval4Mask  = 0xffff
)

// GetCaptval4 CAPTVAL4
func (r *RegisterSm0cval4Type) GetCaptval4() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm0cval4FieldCaptval4Mask) >> RegisterSm0cval4FieldCaptval4Shift)
}

// RegisterSm0cval4cycType Capture Value 4 Cycle Register
type RegisterSm0cval4cycType uint16

func (r *RegisterSm0cval4cycType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0cval4cycType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0cval4cycType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0cval4cycType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0cval4cycType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0cval4cycFieldCval4cycShift = 0
	RegisterSm0cval4cycFieldCval4cycMask  = 0xf
)

// GetCval4cyc CVAL4CYC
func (r *RegisterSm0cval4cycType) GetCval4cyc() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0cval4cycFieldCval4cycMask) >> RegisterSm0cval4cycFieldCval4cycShift)
}

// RegisterSm0cval5Type Capture Value 5 Register
type RegisterSm0cval5Type uint16

func (r *RegisterSm0cval5Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0cval5Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0cval5Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0cval5Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0cval5Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0cval5FieldCaptval5Shift = 0
	RegisterSm0cval5FieldCaptval5Mask  = 0xffff
)

// GetCaptval5 CAPTVAL5
func (r *RegisterSm0cval5Type) GetCaptval5() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm0cval5FieldCaptval5Mask) >> RegisterSm0cval5FieldCaptval5Shift)
}

// RegisterSm0cval5cycType Capture Value 5 Cycle Register
type RegisterSm0cval5cycType uint16

func (r *RegisterSm0cval5cycType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm0cval5cycType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm0cval5cycType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm0cval5cycType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm0cval5cycType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm0cval5cycFieldCval5cycShift = 0
	RegisterSm0cval5cycFieldCval5cycMask  = 0xf
)

// GetCval5cyc CVAL5CYC
func (r *RegisterSm0cval5cycType) GetCval5cyc() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm0cval5cycFieldCval5cycMask) >> RegisterSm0cval5cycFieldCval5cycShift)
}

// RegisterSm1cntType Counter Register
type RegisterSm1cntType uint16

func (r *RegisterSm1cntType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1cntType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1cntType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1cntType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1cntType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1cntFieldCntShift = 0
	RegisterSm1cntFieldCntMask  = 0xffff
)

// GetCnt Counter Register Bits
func (r *RegisterSm1cntType) GetCnt() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm1cntFieldCntMask) >> RegisterSm1cntFieldCntShift)
}

// RegisterSm1initType Initial Count Register
type RegisterSm1initType uint16

func (r *RegisterSm1initType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1initType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1initType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1initType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1initType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1initFieldInitShift = 0
	RegisterSm1initFieldInitMask  = 0xffff
)

// GetInit Initial Count Register Bits
func (r *RegisterSm1initType) GetInit() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm1initFieldInitMask) >> RegisterSm1initFieldInitShift)
}

// SetInit Initial Count Register Bits
func (r *RegisterSm1initType) SetInit(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1initFieldInitMask)|(uint16(value)<<RegisterSm1initFieldInitShift))
}

// RegisterSm1ctrl2Type Control 2 Register
type RegisterSm1ctrl2Type uint16

func (r *RegisterSm1ctrl2Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1ctrl2Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1ctrl2Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1ctrl2Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1ctrl2Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm1ctrl2FieldClk_selEnumType uint8

const (
	// RegisterSm1ctrl2FieldClkselEnumClk_sel_0 The IPBus clock is used as the clock for the local prescaler and counter.
	RegisterSm1ctrl2FieldClkselEnumClk_sel_0 RegisterSm1ctrl2FieldClk_selEnumType = 0x0

	// RegisterSm1ctrl2FieldClkselEnumClk_sel_1 EXT_CLK is used as the clock for the local prescaler and counter.
	RegisterSm1ctrl2FieldClkselEnumClk_sel_1 RegisterSm1ctrl2FieldClk_selEnumType = 0x1

	// RegisterSm1ctrl2FieldClkselEnumClk_sel_2 Submodule 0's clock (AUX_CLK) is used as the source clock for the local prescaler and counter. This setting should not be used in submodule 0 as it will force the clock to logic 0.
	RegisterSm1ctrl2FieldClkselEnumClk_sel_2 RegisterSm1ctrl2FieldClk_selEnumType = 0x2

	RegisterSm1ctrl2FieldClkselShift = 0
	RegisterSm1ctrl2FieldClkselMask  = 0x3
)

// GetClksel Clock Source Select
func (r *RegisterSm1ctrl2Type) GetClksel() RegisterSm1ctrl2FieldClk_selEnumType {
	return RegisterSm1ctrl2FieldClk_selEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm1ctrl2FieldClkselMask) >> RegisterSm1ctrl2FieldClkselShift)
}

// SetClksel Clock Source Select
func (r *RegisterSm1ctrl2Type) SetClksel(value RegisterSm1ctrl2FieldClk_selEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1ctrl2FieldClkselMask)|(uint16(value)<<RegisterSm1ctrl2FieldClkselShift))
}

type RegisterSm1ctrl2FieldReload_selEnumType bool

const (
	// RegisterSm1ctrl2FieldReloadselEnumReload_sel_0 The local RELOAD signal is used to reload registers.
	RegisterSm1ctrl2FieldReloadselEnumReload_sel_0 RegisterSm1ctrl2FieldReload_selEnumType = false

	// RegisterSm1ctrl2FieldReloadselEnumReload_sel_1 The master RELOAD signal (from submodule 0) is used to reload registers. This setting should not be used in submodule 0 as it will force the RELOAD signal to logic 0.
	RegisterSm1ctrl2FieldReloadselEnumReload_sel_1 RegisterSm1ctrl2FieldReload_selEnumType = true

	RegisterSm1ctrl2FieldReloadselShift = 2
	RegisterSm1ctrl2FieldReloadselMask  = 0x4
)

// GetReloadsel Reload Source Select
func (r *RegisterSm1ctrl2Type) GetReloadsel() RegisterSm1ctrl2FieldReload_selEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1ctrl2FieldReloadselMask) != 0
}

// SetReloadsel Reload Source Select
func (r *RegisterSm1ctrl2Type) SetReloadsel(value RegisterSm1ctrl2FieldReload_selEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1ctrl2FieldReloadselMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1ctrl2FieldReloadselMask)
	}
}

type RegisterSm1ctrl2FieldForce_selEnumType uint8

const (
	// RegisterSm1ctrl2FieldForceselEnumForce_sel_0 The local force signal, CTRL2[FORCE], from this submodule is used to force updates.
	RegisterSm1ctrl2FieldForceselEnumForce_sel_0 RegisterSm1ctrl2FieldForce_selEnumType = 0x0

	// RegisterSm1ctrl2FieldForceselEnumForce_sel_1 The master force signal from submodule 0 is used to force updates. This setting should not be used in submodule 0 as it will hold the FORCE OUTPUT signal to logic 0.
	RegisterSm1ctrl2FieldForceselEnumForce_sel_1 RegisterSm1ctrl2FieldForce_selEnumType = 0x1

	// RegisterSm1ctrl2FieldForceselEnumForce_sel_2 The local reload signal from this submodule is used to force updates without regard to the state of LDOK.
	RegisterSm1ctrl2FieldForceselEnumForce_sel_2 RegisterSm1ctrl2FieldForce_selEnumType = 0x2

	// RegisterSm1ctrl2FieldForceselEnumForce_sel_3 The master reload signal from submodule0 is used to force updates if LDOK is set. This setting should not be used in submodule0 as it will hold the FORCE OUTPUT signal to logic 0.
	RegisterSm1ctrl2FieldForceselEnumForce_sel_3 RegisterSm1ctrl2FieldForce_selEnumType = 0x3

	// RegisterSm1ctrl2FieldForceselEnumForce_sel_4 The local sync signal from this submodule is used to force updates.
	RegisterSm1ctrl2FieldForceselEnumForce_sel_4 RegisterSm1ctrl2FieldForce_selEnumType = 0x4

	// RegisterSm1ctrl2FieldForceselEnumForce_sel_5 The master sync signal from submodule0 is used to force updates. This setting should not be used in submodule0 as it will hold the FORCE OUTPUT signal to logic 0.
	RegisterSm1ctrl2FieldForceselEnumForce_sel_5 RegisterSm1ctrl2FieldForce_selEnumType = 0x5

	// RegisterSm1ctrl2FieldForceselEnumForce_sel_6 The external force signal, EXT_FORCE, from outside the PWM module causes updates.
	RegisterSm1ctrl2FieldForceselEnumForce_sel_6 RegisterSm1ctrl2FieldForce_selEnumType = 0x6

	// RegisterSm1ctrl2FieldForceselEnumForce_sel_7 The external sync signal, EXT_SYNC, from outside the PWM module causes updates.
	RegisterSm1ctrl2FieldForceselEnumForce_sel_7 RegisterSm1ctrl2FieldForce_selEnumType = 0x7

	RegisterSm1ctrl2FieldForceselShift = 3
	RegisterSm1ctrl2FieldForceselMask  = 0x38
)

// GetForcesel This read/write bit determines the source of the FORCE OUTPUT signal for this submodule.
func (r *RegisterSm1ctrl2Type) GetForcesel() RegisterSm1ctrl2FieldForce_selEnumType {
	return RegisterSm1ctrl2FieldForce_selEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm1ctrl2FieldForceselMask) >> RegisterSm1ctrl2FieldForceselShift)
}

// SetForcesel This read/write bit determines the source of the FORCE OUTPUT signal for this submodule.
func (r *RegisterSm1ctrl2Type) SetForcesel(value RegisterSm1ctrl2FieldForce_selEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1ctrl2FieldForceselMask)|(uint16(value)<<RegisterSm1ctrl2FieldForceselShift))
}

const (
	RegisterSm1ctrl2FieldForceShift = 6
	RegisterSm1ctrl2FieldForceMask  = 0x40
)

// GetForce Force Initialization
func (r *RegisterSm1ctrl2Type) GetForce() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1ctrl2FieldForceMask) != 0
}

// SetForce Force Initialization
func (r *RegisterSm1ctrl2Type) SetForce(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1ctrl2FieldForceMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1ctrl2FieldForceMask)
	}
}

type RegisterSm1ctrl2FieldFrcenEnumType bool

const (
	// RegisterSm1ctrl2FieldFrcenEnumFrcen_0 Initialization from a FORCE_OUT is disabled.
	RegisterSm1ctrl2FieldFrcenEnumFrcen_0 RegisterSm1ctrl2FieldFrcenEnumType = false

	// RegisterSm1ctrl2FieldFrcenEnumFrcen_1 Initialization from a FORCE_OUT is enabled.
	RegisterSm1ctrl2FieldFrcenEnumFrcen_1 RegisterSm1ctrl2FieldFrcenEnumType = true

	RegisterSm1ctrl2FieldFrcenShift = 7
	RegisterSm1ctrl2FieldFrcenMask  = 0x80
)

// GetFrcen FRCEN
func (r *RegisterSm1ctrl2Type) GetFrcen() RegisterSm1ctrl2FieldFrcenEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1ctrl2FieldFrcenMask) != 0
}

// SetFrcen FRCEN
func (r *RegisterSm1ctrl2Type) SetFrcen(value RegisterSm1ctrl2FieldFrcenEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1ctrl2FieldFrcenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1ctrl2FieldFrcenMask)
	}
}

type RegisterSm1ctrl2FieldInit_selEnumType uint8

const (
	// RegisterSm1ctrl2FieldInitselEnumInit_sel_0 Local sync (PWM_X) causes initialization.
	RegisterSm1ctrl2FieldInitselEnumInit_sel_0 RegisterSm1ctrl2FieldInit_selEnumType = 0x0

	// RegisterSm1ctrl2FieldInitselEnumInit_sel_1 Master reload from submodule 0 causes initialization. This setting should not be used in submodule 0 as it will force the INIT signal to logic 0. The submodule counter will only reinitialize when a master reload occurs.
	RegisterSm1ctrl2FieldInitselEnumInit_sel_1 RegisterSm1ctrl2FieldInit_selEnumType = 0x1

	// RegisterSm1ctrl2FieldInitselEnumInit_sel_2 Master sync from submodule 0 causes initialization. This setting should not be used in submodule 0 as it will force the INIT signal to logic 0.
	RegisterSm1ctrl2FieldInitselEnumInit_sel_2 RegisterSm1ctrl2FieldInit_selEnumType = 0x2

	// RegisterSm1ctrl2FieldInitselEnumInit_sel_3 EXT_SYNC causes initialization.
	RegisterSm1ctrl2FieldInitselEnumInit_sel_3 RegisterSm1ctrl2FieldInit_selEnumType = 0x3

	RegisterSm1ctrl2FieldInitselShift = 8
	RegisterSm1ctrl2FieldInitselMask  = 0x300
)

// GetInitsel Initialization Control Select
func (r *RegisterSm1ctrl2Type) GetInitsel() RegisterSm1ctrl2FieldInit_selEnumType {
	return RegisterSm1ctrl2FieldInit_selEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm1ctrl2FieldInitselMask) >> RegisterSm1ctrl2FieldInitselShift)
}

// SetInitsel Initialization Control Select
func (r *RegisterSm1ctrl2Type) SetInitsel(value RegisterSm1ctrl2FieldInit_selEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1ctrl2FieldInitselMask)|(uint16(value)<<RegisterSm1ctrl2FieldInitselShift))
}

const (
	RegisterSm1ctrl2FieldPwmxinitShift = 10
	RegisterSm1ctrl2FieldPwmxinitMask  = 0x400
)

// GetPwmxinit PWM_X Initial Value
func (r *RegisterSm1ctrl2Type) GetPwmxinit() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1ctrl2FieldPwmxinitMask) != 0
}

// SetPwmxinit PWM_X Initial Value
func (r *RegisterSm1ctrl2Type) SetPwmxinit(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1ctrl2FieldPwmxinitMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1ctrl2FieldPwmxinitMask)
	}
}

const (
	RegisterSm1ctrl2FieldPwm45initShift = 11
	RegisterSm1ctrl2FieldPwm45initMask  = 0x800
)

// GetPwm45init PWM45 Initial Value
func (r *RegisterSm1ctrl2Type) GetPwm45init() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1ctrl2FieldPwm45initMask) != 0
}

// SetPwm45init PWM45 Initial Value
func (r *RegisterSm1ctrl2Type) SetPwm45init(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1ctrl2FieldPwm45initMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1ctrl2FieldPwm45initMask)
	}
}

const (
	RegisterSm1ctrl2FieldPwm23initShift = 12
	RegisterSm1ctrl2FieldPwm23initMask  = 0x1000
)

// GetPwm23init PWM23 Initial Value
func (r *RegisterSm1ctrl2Type) GetPwm23init() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1ctrl2FieldPwm23initMask) != 0
}

// SetPwm23init PWM23 Initial Value
func (r *RegisterSm1ctrl2Type) SetPwm23init(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1ctrl2FieldPwm23initMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1ctrl2FieldPwm23initMask)
	}
}

type RegisterSm1ctrl2FieldIndepEnumType bool

const (
	// RegisterSm1ctrl2FieldIndepEnumIndep_0 PWM_A and PWM_B form a complementary PWM pair.
	RegisterSm1ctrl2FieldIndepEnumIndep_0 RegisterSm1ctrl2FieldIndepEnumType = false

	// RegisterSm1ctrl2FieldIndepEnumIndep_1 PWM_A and PWM_B outputs are independent PWMs.
	RegisterSm1ctrl2FieldIndepEnumIndep_1 RegisterSm1ctrl2FieldIndepEnumType = true

	RegisterSm1ctrl2FieldIndepShift = 13
	RegisterSm1ctrl2FieldIndepMask  = 0x2000
)

// GetIndep Independent or Complementary Pair Operation
func (r *RegisterSm1ctrl2Type) GetIndep() RegisterSm1ctrl2FieldIndepEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1ctrl2FieldIndepMask) != 0
}

// SetIndep Independent or Complementary Pair Operation
func (r *RegisterSm1ctrl2Type) SetIndep(value RegisterSm1ctrl2FieldIndepEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1ctrl2FieldIndepMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1ctrl2FieldIndepMask)
	}
}

const (
	RegisterSm1ctrl2FieldWaitenShift = 14
	RegisterSm1ctrl2FieldWaitenMask  = 0x4000
)

// GetWaiten WAIT Enable
func (r *RegisterSm1ctrl2Type) GetWaiten() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1ctrl2FieldWaitenMask) != 0
}

// SetWaiten WAIT Enable
func (r *RegisterSm1ctrl2Type) SetWaiten(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1ctrl2FieldWaitenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1ctrl2FieldWaitenMask)
	}
}

const (
	RegisterSm1ctrl2FieldDbgenShift = 15
	RegisterSm1ctrl2FieldDbgenMask  = 0x8000
)

// GetDbgen Debug Enable
func (r *RegisterSm1ctrl2Type) GetDbgen() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1ctrl2FieldDbgenMask) != 0
}

// SetDbgen Debug Enable
func (r *RegisterSm1ctrl2Type) SetDbgen(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1ctrl2FieldDbgenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1ctrl2FieldDbgenMask)
	}
}

// RegisterSm1ctrlType Control Register
type RegisterSm1ctrlType uint16

func (r *RegisterSm1ctrlType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1ctrlType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1ctrlType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1ctrlType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1ctrlType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm1ctrlFieldDblenEnumType bool

const (
	// RegisterSm1ctrlFieldDblenEnumDblen_0 Double switching disabled.
	RegisterSm1ctrlFieldDblenEnumDblen_0 RegisterSm1ctrlFieldDblenEnumType = false

	// RegisterSm1ctrlFieldDblenEnumDblen_1 Double switching enabled.
	RegisterSm1ctrlFieldDblenEnumDblen_1 RegisterSm1ctrlFieldDblenEnumType = true

	RegisterSm1ctrlFieldDblenShift = 0
	RegisterSm1ctrlFieldDblenMask  = 0x1
)

// GetDblen Double Switching Enable
func (r *RegisterSm1ctrlType) GetDblen() RegisterSm1ctrlFieldDblenEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1ctrlFieldDblenMask) != 0
}

// SetDblen Double Switching Enable
func (r *RegisterSm1ctrlType) SetDblen(value RegisterSm1ctrlFieldDblenEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1ctrlFieldDblenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1ctrlFieldDblenMask)
	}
}

type RegisterSm1ctrlFieldDblxEnumType bool

const (
	// RegisterSm1ctrlFieldDblxEnumDblx_0 PWMX double pulse disabled.
	RegisterSm1ctrlFieldDblxEnumDblx_0 RegisterSm1ctrlFieldDblxEnumType = false

	// RegisterSm1ctrlFieldDblxEnumDblx_1 PWMX double pulse enabled.
	RegisterSm1ctrlFieldDblxEnumDblx_1 RegisterSm1ctrlFieldDblxEnumType = true

	RegisterSm1ctrlFieldDblxShift = 1
	RegisterSm1ctrlFieldDblxMask  = 0x2
)

// GetDblx PWMX Double Switching Enable
func (r *RegisterSm1ctrlType) GetDblx() RegisterSm1ctrlFieldDblxEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1ctrlFieldDblxMask) != 0
}

// SetDblx PWMX Double Switching Enable
func (r *RegisterSm1ctrlType) SetDblx(value RegisterSm1ctrlFieldDblxEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1ctrlFieldDblxMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1ctrlFieldDblxMask)
	}
}

type RegisterSm1ctrlFieldLdmodEnumType bool

const (
	// RegisterSm1ctrlFieldLdmodEnumLdmod_0 Buffered registers of this submodule are loaded and take effect at the next PWM reload if MCTRL[LDOK] is set.
	RegisterSm1ctrlFieldLdmodEnumLdmod_0 RegisterSm1ctrlFieldLdmodEnumType = false

	// RegisterSm1ctrlFieldLdmodEnumLdmod_1 Buffered registers of this submodule are loaded and take effect immediately upon MCTRL[LDOK] being set. In this case it is not necessary to set CTRL[FULL] or CTRL[HALF].
	RegisterSm1ctrlFieldLdmodEnumLdmod_1 RegisterSm1ctrlFieldLdmodEnumType = true

	RegisterSm1ctrlFieldLdmodShift = 2
	RegisterSm1ctrlFieldLdmodMask  = 0x4
)

// GetLdmod Load Mode Select
func (r *RegisterSm1ctrlType) GetLdmod() RegisterSm1ctrlFieldLdmodEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1ctrlFieldLdmodMask) != 0
}

// SetLdmod Load Mode Select
func (r *RegisterSm1ctrlType) SetLdmod(value RegisterSm1ctrlFieldLdmodEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1ctrlFieldLdmodMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1ctrlFieldLdmodMask)
	}
}

type RegisterSm1ctrlFieldSplitEnumType bool

const (
	// RegisterSm1ctrlFieldSplitEnumSplit_0 DBLPWM is not split. PWMA and PWMB each have double pulses.
	RegisterSm1ctrlFieldSplitEnumSplit_0 RegisterSm1ctrlFieldSplitEnumType = false

	// RegisterSm1ctrlFieldSplitEnumSplit_1 DBLPWM is split to PWMA and PWMB.
	RegisterSm1ctrlFieldSplitEnumSplit_1 RegisterSm1ctrlFieldSplitEnumType = true

	RegisterSm1ctrlFieldSplitShift = 3
	RegisterSm1ctrlFieldSplitMask  = 0x8
)

// GetSplit Split the DBLPWM signal to PWMA and PWMB
func (r *RegisterSm1ctrlType) GetSplit() RegisterSm1ctrlFieldSplitEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1ctrlFieldSplitMask) != 0
}

// SetSplit Split the DBLPWM signal to PWMA and PWMB
func (r *RegisterSm1ctrlType) SetSplit(value RegisterSm1ctrlFieldSplitEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1ctrlFieldSplitMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1ctrlFieldSplitMask)
	}
}

type RegisterSm1ctrlFieldPrscEnumType uint8

const (
	// RegisterSm1ctrlFieldPrscEnumPrsc_0 PWM clock frequency = fclk
	RegisterSm1ctrlFieldPrscEnumPrsc_0 RegisterSm1ctrlFieldPrscEnumType = 0x0

	// RegisterSm1ctrlFieldPrscEnumPrsc_1 PWM clock frequency = fclk/2
	RegisterSm1ctrlFieldPrscEnumPrsc_1 RegisterSm1ctrlFieldPrscEnumType = 0x1

	// RegisterSm1ctrlFieldPrscEnumPrsc_2 PWM clock frequency = fclk/4
	RegisterSm1ctrlFieldPrscEnumPrsc_2 RegisterSm1ctrlFieldPrscEnumType = 0x2

	// RegisterSm1ctrlFieldPrscEnumPrsc_3 PWM clock frequency = fclk/8
	RegisterSm1ctrlFieldPrscEnumPrsc_3 RegisterSm1ctrlFieldPrscEnumType = 0x3

	// RegisterSm1ctrlFieldPrscEnumPrsc_4 PWM clock frequency = fclk/16
	RegisterSm1ctrlFieldPrscEnumPrsc_4 RegisterSm1ctrlFieldPrscEnumType = 0x4

	// RegisterSm1ctrlFieldPrscEnumPrsc_5 PWM clock frequency = fclk/32
	RegisterSm1ctrlFieldPrscEnumPrsc_5 RegisterSm1ctrlFieldPrscEnumType = 0x5

	// RegisterSm1ctrlFieldPrscEnumPrsc_6 PWM clock frequency = fclk/64
	RegisterSm1ctrlFieldPrscEnumPrsc_6 RegisterSm1ctrlFieldPrscEnumType = 0x6

	// RegisterSm1ctrlFieldPrscEnumPrsc_7 PWM clock frequency = fclk/128
	RegisterSm1ctrlFieldPrscEnumPrsc_7 RegisterSm1ctrlFieldPrscEnumType = 0x7

	RegisterSm1ctrlFieldPrscShift = 4
	RegisterSm1ctrlFieldPrscMask  = 0x70
)

// GetPrsc Prescaler
func (r *RegisterSm1ctrlType) GetPrsc() RegisterSm1ctrlFieldPrscEnumType {
	return RegisterSm1ctrlFieldPrscEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm1ctrlFieldPrscMask) >> RegisterSm1ctrlFieldPrscShift)
}

// SetPrsc Prescaler
func (r *RegisterSm1ctrlType) SetPrsc(value RegisterSm1ctrlFieldPrscEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1ctrlFieldPrscMask)|(uint16(value)<<RegisterSm1ctrlFieldPrscShift))
}

type RegisterSm1ctrlFieldCompmodeEnumType bool

const (
	// RegisterSm1ctrlFieldCompmodeEnumCompmode_0 The VAL* registers and the PWM counter are compared using an "equal to" method. This means that PWM edges are only produced when the counter is equal to one of the VAL* register values. This implies that a PWMA output that is high at the end of a period will maintain this state until a match with VAL3 clears the output in the following period.
	RegisterSm1ctrlFieldCompmodeEnumCompmode_0 RegisterSm1ctrlFieldCompmodeEnumType = false

	// RegisterSm1ctrlFieldCompmodeEnumCompmode_1 The VAL* registers and the PWM counter are compared using an "equal to or greater than" method. This means that PWM edges are produced when the counter is equal to or greater than one of the VAL* register values. This implies that a PWMA output that is high at the end of a period could go low at the start of the next period if the starting counter value is greater than (but not necessarily equal to) the new VAL3 value.
	RegisterSm1ctrlFieldCompmodeEnumCompmode_1 RegisterSm1ctrlFieldCompmodeEnumType = true

	RegisterSm1ctrlFieldCompmodeShift = 7
	RegisterSm1ctrlFieldCompmodeMask  = 0x80
)

// GetCompmode Compare Mode
func (r *RegisterSm1ctrlType) GetCompmode() RegisterSm1ctrlFieldCompmodeEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1ctrlFieldCompmodeMask) != 0
}

// SetCompmode Compare Mode
func (r *RegisterSm1ctrlType) SetCompmode(value RegisterSm1ctrlFieldCompmodeEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1ctrlFieldCompmodeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1ctrlFieldCompmodeMask)
	}
}

const (
	RegisterSm1ctrlFieldDtShift = 8
	RegisterSm1ctrlFieldDtMask  = 0x300
)

// GetDt Deadtime
func (r *RegisterSm1ctrlType) GetDt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1ctrlFieldDtMask) >> RegisterSm1ctrlFieldDtShift)
}

type RegisterSm1ctrlFieldFullEnumType bool

const (
	// RegisterSm1ctrlFieldFullEnumFull_0 Full-cycle reloads disabled.
	RegisterSm1ctrlFieldFullEnumFull_0 RegisterSm1ctrlFieldFullEnumType = false

	// RegisterSm1ctrlFieldFullEnumFull_1 Full-cycle reloads enabled.
	RegisterSm1ctrlFieldFullEnumFull_1 RegisterSm1ctrlFieldFullEnumType = true

	RegisterSm1ctrlFieldFullShift = 10
	RegisterSm1ctrlFieldFullMask  = 0x400
)

// GetFull Full Cycle Reload
func (r *RegisterSm1ctrlType) GetFull() RegisterSm1ctrlFieldFullEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1ctrlFieldFullMask) != 0
}

// SetFull Full Cycle Reload
func (r *RegisterSm1ctrlType) SetFull(value RegisterSm1ctrlFieldFullEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1ctrlFieldFullMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1ctrlFieldFullMask)
	}
}

type RegisterSm1ctrlFieldHalfEnumType bool

const (
	// RegisterSm1ctrlFieldHalfEnumHalf_0 Half-cycle reloads disabled.
	RegisterSm1ctrlFieldHalfEnumHalf_0 RegisterSm1ctrlFieldHalfEnumType = false

	// RegisterSm1ctrlFieldHalfEnumHalf_1 Half-cycle reloads enabled.
	RegisterSm1ctrlFieldHalfEnumHalf_1 RegisterSm1ctrlFieldHalfEnumType = true

	RegisterSm1ctrlFieldHalfShift = 11
	RegisterSm1ctrlFieldHalfMask  = 0x800
)

// GetHalf Half Cycle Reload
func (r *RegisterSm1ctrlType) GetHalf() RegisterSm1ctrlFieldHalfEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1ctrlFieldHalfMask) != 0
}

// SetHalf Half Cycle Reload
func (r *RegisterSm1ctrlType) SetHalf(value RegisterSm1ctrlFieldHalfEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1ctrlFieldHalfMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1ctrlFieldHalfMask)
	}
}

type RegisterSm1ctrlFieldLdfqEnumType uint8

const (
	// RegisterSm1ctrlFieldLdfqEnumLdfq_0 Every PWM opportunity
	RegisterSm1ctrlFieldLdfqEnumLdfq_0 RegisterSm1ctrlFieldLdfqEnumType = 0x0

	// RegisterSm1ctrlFieldLdfqEnumLdfq_1 Every 2 PWM opportunities
	RegisterSm1ctrlFieldLdfqEnumLdfq_1 RegisterSm1ctrlFieldLdfqEnumType = 0x1

	// RegisterSm1ctrlFieldLdfqEnumLdfq_2 Every 3 PWM opportunities
	RegisterSm1ctrlFieldLdfqEnumLdfq_2 RegisterSm1ctrlFieldLdfqEnumType = 0x2

	// RegisterSm1ctrlFieldLdfqEnumLdfq_3 Every 4 PWM opportunities
	RegisterSm1ctrlFieldLdfqEnumLdfq_3 RegisterSm1ctrlFieldLdfqEnumType = 0x3

	// RegisterSm1ctrlFieldLdfqEnumLdfq_4 Every 5 PWM opportunities
	RegisterSm1ctrlFieldLdfqEnumLdfq_4 RegisterSm1ctrlFieldLdfqEnumType = 0x4

	// RegisterSm1ctrlFieldLdfqEnumLdfq_5 Every 6 PWM opportunities
	RegisterSm1ctrlFieldLdfqEnumLdfq_5 RegisterSm1ctrlFieldLdfqEnumType = 0x5

	// RegisterSm1ctrlFieldLdfqEnumLdfq_6 Every 7 PWM opportunities
	RegisterSm1ctrlFieldLdfqEnumLdfq_6 RegisterSm1ctrlFieldLdfqEnumType = 0x6

	// RegisterSm1ctrlFieldLdfqEnumLdfq_7 Every 8 PWM opportunities
	RegisterSm1ctrlFieldLdfqEnumLdfq_7 RegisterSm1ctrlFieldLdfqEnumType = 0x7

	// RegisterSm1ctrlFieldLdfqEnumLdfq_8 Every 9 PWM opportunities
	RegisterSm1ctrlFieldLdfqEnumLdfq_8 RegisterSm1ctrlFieldLdfqEnumType = 0x8

	// RegisterSm1ctrlFieldLdfqEnumLdfq_9 Every 10 PWM opportunities
	RegisterSm1ctrlFieldLdfqEnumLdfq_9 RegisterSm1ctrlFieldLdfqEnumType = 0x9

	// RegisterSm1ctrlFieldLdfqEnumLdfq_10 Every 11 PWM opportunities
	RegisterSm1ctrlFieldLdfqEnumLdfq_10 RegisterSm1ctrlFieldLdfqEnumType = 0xa

	// RegisterSm1ctrlFieldLdfqEnumLdfq_11 Every 12 PWM opportunities
	RegisterSm1ctrlFieldLdfqEnumLdfq_11 RegisterSm1ctrlFieldLdfqEnumType = 0xb

	// RegisterSm1ctrlFieldLdfqEnumLdfq_12 Every 13 PWM opportunities
	RegisterSm1ctrlFieldLdfqEnumLdfq_12 RegisterSm1ctrlFieldLdfqEnumType = 0xc

	// RegisterSm1ctrlFieldLdfqEnumLdfq_13 Every 14 PWM opportunities
	RegisterSm1ctrlFieldLdfqEnumLdfq_13 RegisterSm1ctrlFieldLdfqEnumType = 0xd

	// RegisterSm1ctrlFieldLdfqEnumLdfq_14 Every 15 PWM opportunities
	RegisterSm1ctrlFieldLdfqEnumLdfq_14 RegisterSm1ctrlFieldLdfqEnumType = 0xe

	// RegisterSm1ctrlFieldLdfqEnumLdfq_15 Every 16 PWM opportunities
	RegisterSm1ctrlFieldLdfqEnumLdfq_15 RegisterSm1ctrlFieldLdfqEnumType = 0xf

	RegisterSm1ctrlFieldLdfqShift = 12
	RegisterSm1ctrlFieldLdfqMask  = 0xf000
)

// GetLdfq Load Frequency
func (r *RegisterSm1ctrlType) GetLdfq() RegisterSm1ctrlFieldLdfqEnumType {
	return RegisterSm1ctrlFieldLdfqEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm1ctrlFieldLdfqMask) >> RegisterSm1ctrlFieldLdfqShift)
}

// SetLdfq Load Frequency
func (r *RegisterSm1ctrlType) SetLdfq(value RegisterSm1ctrlFieldLdfqEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1ctrlFieldLdfqMask)|(uint16(value)<<RegisterSm1ctrlFieldLdfqShift))
}

// RegisterSm1val0Type Value Register 0
type RegisterSm1val0Type uint16

func (r *RegisterSm1val0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1val0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1val0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1val0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1val0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1val0FieldVal0Shift = 0
	RegisterSm1val0FieldVal0Mask  = 0xffff
)

// GetVal0 Value Register 0
func (r *RegisterSm1val0Type) GetVal0() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm1val0FieldVal0Mask) >> RegisterSm1val0FieldVal0Shift)
}

// SetVal0 Value Register 0
func (r *RegisterSm1val0Type) SetVal0(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1val0FieldVal0Mask)|(uint16(value)<<RegisterSm1val0FieldVal0Shift))
}

// RegisterSm1fracval1Type Fractional Value Register 1
type RegisterSm1fracval1Type uint16

func (r *RegisterSm1fracval1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1fracval1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1fracval1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1fracval1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1fracval1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1fracval1FieldFracval1Shift = 11
	RegisterSm1fracval1FieldFracval1Mask  = 0xf800
)

// GetFracval1 Fractional Value 1 Register
func (r *RegisterSm1fracval1Type) GetFracval1() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1fracval1FieldFracval1Mask) >> RegisterSm1fracval1FieldFracval1Shift)
}

// SetFracval1 Fractional Value 1 Register
func (r *RegisterSm1fracval1Type) SetFracval1(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1fracval1FieldFracval1Mask)|(uint16(value)<<RegisterSm1fracval1FieldFracval1Shift))
}

// RegisterSm1val1Type Value Register 1
type RegisterSm1val1Type uint16

func (r *RegisterSm1val1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1val1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1val1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1val1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1val1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1val1FieldVal1Shift = 0
	RegisterSm1val1FieldVal1Mask  = 0xffff
)

// GetVal1 Value Register 1
func (r *RegisterSm1val1Type) GetVal1() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm1val1FieldVal1Mask) >> RegisterSm1val1FieldVal1Shift)
}

// SetVal1 Value Register 1
func (r *RegisterSm1val1Type) SetVal1(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1val1FieldVal1Mask)|(uint16(value)<<RegisterSm1val1FieldVal1Shift))
}

// RegisterSm1fracval2Type Fractional Value Register 2
type RegisterSm1fracval2Type uint16

func (r *RegisterSm1fracval2Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1fracval2Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1fracval2Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1fracval2Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1fracval2Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1fracval2FieldFracval2Shift = 11
	RegisterSm1fracval2FieldFracval2Mask  = 0xf800
)

// GetFracval2 Fractional Value 2
func (r *RegisterSm1fracval2Type) GetFracval2() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1fracval2FieldFracval2Mask) >> RegisterSm1fracval2FieldFracval2Shift)
}

// SetFracval2 Fractional Value 2
func (r *RegisterSm1fracval2Type) SetFracval2(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1fracval2FieldFracval2Mask)|(uint16(value)<<RegisterSm1fracval2FieldFracval2Shift))
}

// RegisterSm1val2Type Value Register 2
type RegisterSm1val2Type uint16

func (r *RegisterSm1val2Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1val2Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1val2Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1val2Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1val2Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1val2FieldVal2Shift = 0
	RegisterSm1val2FieldVal2Mask  = 0xffff
)

// GetVal2 Value Register 2
func (r *RegisterSm1val2Type) GetVal2() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm1val2FieldVal2Mask) >> RegisterSm1val2FieldVal2Shift)
}

// SetVal2 Value Register 2
func (r *RegisterSm1val2Type) SetVal2(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1val2FieldVal2Mask)|(uint16(value)<<RegisterSm1val2FieldVal2Shift))
}

// RegisterSm1fracval3Type Fractional Value Register 3
type RegisterSm1fracval3Type uint16

func (r *RegisterSm1fracval3Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1fracval3Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1fracval3Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1fracval3Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1fracval3Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1fracval3FieldFracval3Shift = 11
	RegisterSm1fracval3FieldFracval3Mask  = 0xf800
)

// GetFracval3 Fractional Value 3
func (r *RegisterSm1fracval3Type) GetFracval3() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1fracval3FieldFracval3Mask) >> RegisterSm1fracval3FieldFracval3Shift)
}

// SetFracval3 Fractional Value 3
func (r *RegisterSm1fracval3Type) SetFracval3(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1fracval3FieldFracval3Mask)|(uint16(value)<<RegisterSm1fracval3FieldFracval3Shift))
}

// RegisterSm1val3Type Value Register 3
type RegisterSm1val3Type uint16

func (r *RegisterSm1val3Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1val3Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1val3Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1val3Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1val3Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1val3FieldVal3Shift = 0
	RegisterSm1val3FieldVal3Mask  = 0xffff
)

// GetVal3 Value Register 3
func (r *RegisterSm1val3Type) GetVal3() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm1val3FieldVal3Mask) >> RegisterSm1val3FieldVal3Shift)
}

// SetVal3 Value Register 3
func (r *RegisterSm1val3Type) SetVal3(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1val3FieldVal3Mask)|(uint16(value)<<RegisterSm1val3FieldVal3Shift))
}

// RegisterSm1fracval4Type Fractional Value Register 4
type RegisterSm1fracval4Type uint16

func (r *RegisterSm1fracval4Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1fracval4Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1fracval4Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1fracval4Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1fracval4Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1fracval4FieldFracval4Shift = 11
	RegisterSm1fracval4FieldFracval4Mask  = 0xf800
)

// GetFracval4 Fractional Value 4
func (r *RegisterSm1fracval4Type) GetFracval4() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1fracval4FieldFracval4Mask) >> RegisterSm1fracval4FieldFracval4Shift)
}

// SetFracval4 Fractional Value 4
func (r *RegisterSm1fracval4Type) SetFracval4(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1fracval4FieldFracval4Mask)|(uint16(value)<<RegisterSm1fracval4FieldFracval4Shift))
}

// RegisterSm1val4Type Value Register 4
type RegisterSm1val4Type uint16

func (r *RegisterSm1val4Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1val4Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1val4Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1val4Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1val4Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1val4FieldVal4Shift = 0
	RegisterSm1val4FieldVal4Mask  = 0xffff
)

// GetVal4 Value Register 4
func (r *RegisterSm1val4Type) GetVal4() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm1val4FieldVal4Mask) >> RegisterSm1val4FieldVal4Shift)
}

// SetVal4 Value Register 4
func (r *RegisterSm1val4Type) SetVal4(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1val4FieldVal4Mask)|(uint16(value)<<RegisterSm1val4FieldVal4Shift))
}

// RegisterSm1fracval5Type Fractional Value Register 5
type RegisterSm1fracval5Type uint16

func (r *RegisterSm1fracval5Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1fracval5Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1fracval5Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1fracval5Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1fracval5Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1fracval5FieldFracval5Shift = 11
	RegisterSm1fracval5FieldFracval5Mask  = 0xf800
)

// GetFracval5 Fractional Value 5
func (r *RegisterSm1fracval5Type) GetFracval5() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1fracval5FieldFracval5Mask) >> RegisterSm1fracval5FieldFracval5Shift)
}

// SetFracval5 Fractional Value 5
func (r *RegisterSm1fracval5Type) SetFracval5(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1fracval5FieldFracval5Mask)|(uint16(value)<<RegisterSm1fracval5FieldFracval5Shift))
}

// RegisterSm1val5Type Value Register 5
type RegisterSm1val5Type uint16

func (r *RegisterSm1val5Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1val5Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1val5Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1val5Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1val5Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1val5FieldVal5Shift = 0
	RegisterSm1val5FieldVal5Mask  = 0xffff
)

// GetVal5 Value Register 5
func (r *RegisterSm1val5Type) GetVal5() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm1val5FieldVal5Mask) >> RegisterSm1val5FieldVal5Shift)
}

// SetVal5 Value Register 5
func (r *RegisterSm1val5Type) SetVal5(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1val5FieldVal5Mask)|(uint16(value)<<RegisterSm1val5FieldVal5Shift))
}

// RegisterSm1frctrlType Fractional Control Register
type RegisterSm1frctrlType uint16

func (r *RegisterSm1frctrlType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1frctrlType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1frctrlType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1frctrlType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1frctrlType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm1frctrlFieldFrac1_enEnumType bool

const (
	// RegisterSm1frctrlFieldFrac1enEnumFrac1_en_0 Disable fractional cycle length for the PWM period.
	RegisterSm1frctrlFieldFrac1enEnumFrac1_en_0 RegisterSm1frctrlFieldFrac1_enEnumType = false

	// RegisterSm1frctrlFieldFrac1enEnumFrac1_en_1 Enable fractional cycle length for the PWM period.
	RegisterSm1frctrlFieldFrac1enEnumFrac1_en_1 RegisterSm1frctrlFieldFrac1_enEnumType = true

	RegisterSm1frctrlFieldFrac1enShift = 1
	RegisterSm1frctrlFieldFrac1enMask  = 0x2
)

// GetFrac1en Fractional Cycle PWM Period Enable
func (r *RegisterSm1frctrlType) GetFrac1en() RegisterSm1frctrlFieldFrac1_enEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1frctrlFieldFrac1enMask) != 0
}

// SetFrac1en Fractional Cycle PWM Period Enable
func (r *RegisterSm1frctrlType) SetFrac1en(value RegisterSm1frctrlFieldFrac1_enEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1frctrlFieldFrac1enMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1frctrlFieldFrac1enMask)
	}
}

type RegisterSm1frctrlFieldFrac23_enEnumType bool

const (
	// RegisterSm1frctrlFieldFrac23enEnumFrac23_en_0 Disable fractional cycle placement for PWM_A.
	RegisterSm1frctrlFieldFrac23enEnumFrac23_en_0 RegisterSm1frctrlFieldFrac23_enEnumType = false

	// RegisterSm1frctrlFieldFrac23enEnumFrac23_en_1 Enable fractional cycle placement for PWM_A.
	RegisterSm1frctrlFieldFrac23enEnumFrac23_en_1 RegisterSm1frctrlFieldFrac23_enEnumType = true

	RegisterSm1frctrlFieldFrac23enShift = 2
	RegisterSm1frctrlFieldFrac23enMask  = 0x4
)

// GetFrac23en Fractional Cycle Placement Enable for PWM_A
func (r *RegisterSm1frctrlType) GetFrac23en() RegisterSm1frctrlFieldFrac23_enEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1frctrlFieldFrac23enMask) != 0
}

// SetFrac23en Fractional Cycle Placement Enable for PWM_A
func (r *RegisterSm1frctrlType) SetFrac23en(value RegisterSm1frctrlFieldFrac23_enEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1frctrlFieldFrac23enMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1frctrlFieldFrac23enMask)
	}
}

type RegisterSm1frctrlFieldFrac45_enEnumType bool

const (
	// RegisterSm1frctrlFieldFrac45enEnumFrac45_en_0 Disable fractional cycle placement for PWM_B.
	RegisterSm1frctrlFieldFrac45enEnumFrac45_en_0 RegisterSm1frctrlFieldFrac45_enEnumType = false

	// RegisterSm1frctrlFieldFrac45enEnumFrac45_en_1 Enable fractional cycle placement for PWM_B.
	RegisterSm1frctrlFieldFrac45enEnumFrac45_en_1 RegisterSm1frctrlFieldFrac45_enEnumType = true

	RegisterSm1frctrlFieldFrac45enShift = 4
	RegisterSm1frctrlFieldFrac45enMask  = 0x10
)

// GetFrac45en Fractional Cycle Placement Enable for PWM_B
func (r *RegisterSm1frctrlType) GetFrac45en() RegisterSm1frctrlFieldFrac45_enEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1frctrlFieldFrac45enMask) != 0
}

// SetFrac45en Fractional Cycle Placement Enable for PWM_B
func (r *RegisterSm1frctrlType) SetFrac45en(value RegisterSm1frctrlFieldFrac45_enEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1frctrlFieldFrac45enMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1frctrlFieldFrac45enMask)
	}
}

type RegisterSm1frctrlFieldFrac_puEnumType bool

const (
	// RegisterSm1frctrlFieldFracpuEnumFrac_pu_0 Turn off fractional delay logic.
	RegisterSm1frctrlFieldFracpuEnumFrac_pu_0 RegisterSm1frctrlFieldFrac_puEnumType = false

	// RegisterSm1frctrlFieldFracpuEnumFrac_pu_1 Power up fractional delay logic.
	RegisterSm1frctrlFieldFracpuEnumFrac_pu_1 RegisterSm1frctrlFieldFrac_puEnumType = true

	RegisterSm1frctrlFieldFracpuShift = 8
	RegisterSm1frctrlFieldFracpuMask  = 0x100
)

// GetFracpu Fractional Delay Circuit Power Up
func (r *RegisterSm1frctrlType) GetFracpu() RegisterSm1frctrlFieldFrac_puEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1frctrlFieldFracpuMask) != 0
}

// SetFracpu Fractional Delay Circuit Power Up
func (r *RegisterSm1frctrlType) SetFracpu(value RegisterSm1frctrlFieldFrac_puEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1frctrlFieldFracpuMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1frctrlFieldFracpuMask)
	}
}

const (
	RegisterSm1frctrlFieldTestShift = 15
	RegisterSm1frctrlFieldTestMask  = 0x8000
)

// GetTest Test Status Bit
func (r *RegisterSm1frctrlType) GetTest() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1frctrlFieldTestMask) != 0
}

// RegisterSm1octrlType Output Control Register
type RegisterSm1octrlType uint16

func (r *RegisterSm1octrlType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1octrlType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1octrlType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1octrlType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1octrlType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm1octrlFieldPwmxfsEnumType uint8

const (
	// RegisterSm1octrlFieldPwmxfsEnumPwmxfs_0 Output is forced to logic 0 state prior to consideration of output polarity control.
	RegisterSm1octrlFieldPwmxfsEnumPwmxfs_0 RegisterSm1octrlFieldPwmxfsEnumType = 0x0

	// RegisterSm1octrlFieldPwmxfsEnumPwmxfs_1 Output is forced to logic 1 state prior to consideration of output polarity control.
	RegisterSm1octrlFieldPwmxfsEnumPwmxfs_1 RegisterSm1octrlFieldPwmxfsEnumType = 0x1

	// RegisterSm1octrlFieldPwmxfsEnumPwmxfs_2 Output is tristated.
	RegisterSm1octrlFieldPwmxfsEnumPwmxfs_2 RegisterSm1octrlFieldPwmxfsEnumType = 0x2

	// RegisterSm1octrlFieldPwmxfsEnumPwmxfs_3 Output is tristated.
	RegisterSm1octrlFieldPwmxfsEnumPwmxfs_3 RegisterSm1octrlFieldPwmxfsEnumType = 0x3

	RegisterSm1octrlFieldPwmxfsShift = 0
	RegisterSm1octrlFieldPwmxfsMask  = 0x3
)

// GetPwmxfs PWM_X Fault State
func (r *RegisterSm1octrlType) GetPwmxfs() RegisterSm1octrlFieldPwmxfsEnumType {
	return RegisterSm1octrlFieldPwmxfsEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm1octrlFieldPwmxfsMask) >> RegisterSm1octrlFieldPwmxfsShift)
}

// SetPwmxfs PWM_X Fault State
func (r *RegisterSm1octrlType) SetPwmxfs(value RegisterSm1octrlFieldPwmxfsEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1octrlFieldPwmxfsMask)|(uint16(value)<<RegisterSm1octrlFieldPwmxfsShift))
}

type RegisterSm1octrlFieldPwmbfsEnumType uint8

const (
	// RegisterSm1octrlFieldPwmbfsEnumPwmbfs_0 Output is forced to logic 0 state prior to consideration of output polarity control.
	RegisterSm1octrlFieldPwmbfsEnumPwmbfs_0 RegisterSm1octrlFieldPwmbfsEnumType = 0x0

	// RegisterSm1octrlFieldPwmbfsEnumPwmbfs_1 Output is forced to logic 1 state prior to consideration of output polarity control.
	RegisterSm1octrlFieldPwmbfsEnumPwmbfs_1 RegisterSm1octrlFieldPwmbfsEnumType = 0x1

	// RegisterSm1octrlFieldPwmbfsEnumPwmbfs_2 Output is tristated.
	RegisterSm1octrlFieldPwmbfsEnumPwmbfs_2 RegisterSm1octrlFieldPwmbfsEnumType = 0x2

	// RegisterSm1octrlFieldPwmbfsEnumPwmbfs_3 Output is tristated.
	RegisterSm1octrlFieldPwmbfsEnumPwmbfs_3 RegisterSm1octrlFieldPwmbfsEnumType = 0x3

	RegisterSm1octrlFieldPwmbfsShift = 2
	RegisterSm1octrlFieldPwmbfsMask  = 0xc
)

// GetPwmbfs PWM_B Fault State
func (r *RegisterSm1octrlType) GetPwmbfs() RegisterSm1octrlFieldPwmbfsEnumType {
	return RegisterSm1octrlFieldPwmbfsEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm1octrlFieldPwmbfsMask) >> RegisterSm1octrlFieldPwmbfsShift)
}

// SetPwmbfs PWM_B Fault State
func (r *RegisterSm1octrlType) SetPwmbfs(value RegisterSm1octrlFieldPwmbfsEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1octrlFieldPwmbfsMask)|(uint16(value)<<RegisterSm1octrlFieldPwmbfsShift))
}

type RegisterSm1octrlFieldPwmafsEnumType uint8

const (
	// RegisterSm1octrlFieldPwmafsEnumPwmafs_0 Output is forced to logic 0 state prior to consideration of output polarity control.
	RegisterSm1octrlFieldPwmafsEnumPwmafs_0 RegisterSm1octrlFieldPwmafsEnumType = 0x0

	// RegisterSm1octrlFieldPwmafsEnumPwmafs_1 Output is forced to logic 1 state prior to consideration of output polarity control.
	RegisterSm1octrlFieldPwmafsEnumPwmafs_1 RegisterSm1octrlFieldPwmafsEnumType = 0x1

	// RegisterSm1octrlFieldPwmafsEnumPwmafs_2 Output is tristated.
	RegisterSm1octrlFieldPwmafsEnumPwmafs_2 RegisterSm1octrlFieldPwmafsEnumType = 0x2

	// RegisterSm1octrlFieldPwmafsEnumPwmafs_3 Output is tristated.
	RegisterSm1octrlFieldPwmafsEnumPwmafs_3 RegisterSm1octrlFieldPwmafsEnumType = 0x3

	RegisterSm1octrlFieldPwmafsShift = 4
	RegisterSm1octrlFieldPwmafsMask  = 0x30
)

// GetPwmafs PWM_A Fault State
func (r *RegisterSm1octrlType) GetPwmafs() RegisterSm1octrlFieldPwmafsEnumType {
	return RegisterSm1octrlFieldPwmafsEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm1octrlFieldPwmafsMask) >> RegisterSm1octrlFieldPwmafsShift)
}

// SetPwmafs PWM_A Fault State
func (r *RegisterSm1octrlType) SetPwmafs(value RegisterSm1octrlFieldPwmafsEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1octrlFieldPwmafsMask)|(uint16(value)<<RegisterSm1octrlFieldPwmafsShift))
}

type RegisterSm1octrlFieldPolxEnumType bool

const (
	// RegisterSm1octrlFieldPolxEnumPolx_0 PWM_X output not inverted. A high level on the PWM_X pin represents the "on" or "active" state.
	RegisterSm1octrlFieldPolxEnumPolx_0 RegisterSm1octrlFieldPolxEnumType = false

	// RegisterSm1octrlFieldPolxEnumPolx_1 PWM_X output inverted. A low level on the PWM_X pin represents the "on" or "active" state.
	RegisterSm1octrlFieldPolxEnumPolx_1 RegisterSm1octrlFieldPolxEnumType = true

	RegisterSm1octrlFieldPolxShift = 8
	RegisterSm1octrlFieldPolxMask  = 0x100
)

// GetPolx PWM_X Output Polarity
func (r *RegisterSm1octrlType) GetPolx() RegisterSm1octrlFieldPolxEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1octrlFieldPolxMask) != 0
}

// SetPolx PWM_X Output Polarity
func (r *RegisterSm1octrlType) SetPolx(value RegisterSm1octrlFieldPolxEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1octrlFieldPolxMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1octrlFieldPolxMask)
	}
}

type RegisterSm1octrlFieldPolbEnumType bool

const (
	// RegisterSm1octrlFieldPolbEnumPolb_0 PWM_B output not inverted. A high level on the PWM_B pin represents the "on" or "active" state.
	RegisterSm1octrlFieldPolbEnumPolb_0 RegisterSm1octrlFieldPolbEnumType = false

	// RegisterSm1octrlFieldPolbEnumPolb_1 PWM_B output inverted. A low level on the PWM_B pin represents the "on" or "active" state.
	RegisterSm1octrlFieldPolbEnumPolb_1 RegisterSm1octrlFieldPolbEnumType = true

	RegisterSm1octrlFieldPolbShift = 9
	RegisterSm1octrlFieldPolbMask  = 0x200
)

// GetPolb PWM_B Output Polarity
func (r *RegisterSm1octrlType) GetPolb() RegisterSm1octrlFieldPolbEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1octrlFieldPolbMask) != 0
}

// SetPolb PWM_B Output Polarity
func (r *RegisterSm1octrlType) SetPolb(value RegisterSm1octrlFieldPolbEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1octrlFieldPolbMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1octrlFieldPolbMask)
	}
}

type RegisterSm1octrlFieldPolaEnumType bool

const (
	// RegisterSm1octrlFieldPolaEnumPola_0 PWM_A output not inverted. A high level on the PWM_A pin represents the "on" or "active" state.
	RegisterSm1octrlFieldPolaEnumPola_0 RegisterSm1octrlFieldPolaEnumType = false

	// RegisterSm1octrlFieldPolaEnumPola_1 PWM_A output inverted. A low level on the PWM_A pin represents the "on" or "active" state.
	RegisterSm1octrlFieldPolaEnumPola_1 RegisterSm1octrlFieldPolaEnumType = true

	RegisterSm1octrlFieldPolaShift = 10
	RegisterSm1octrlFieldPolaMask  = 0x400
)

// GetPola PWM_A Output Polarity
func (r *RegisterSm1octrlType) GetPola() RegisterSm1octrlFieldPolaEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1octrlFieldPolaMask) != 0
}

// SetPola PWM_A Output Polarity
func (r *RegisterSm1octrlType) SetPola(value RegisterSm1octrlFieldPolaEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1octrlFieldPolaMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1octrlFieldPolaMask)
	}
}

const (
	RegisterSm1octrlFieldPwmxinShift = 13
	RegisterSm1octrlFieldPwmxinMask  = 0x2000
)

// GetPwmxin PWM_X Input
func (r *RegisterSm1octrlType) GetPwmxin() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1octrlFieldPwmxinMask) != 0
}

const (
	RegisterSm1octrlFieldPwmbinShift = 14
	RegisterSm1octrlFieldPwmbinMask  = 0x4000
)

// GetPwmbin PWM_B Input
func (r *RegisterSm1octrlType) GetPwmbin() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1octrlFieldPwmbinMask) != 0
}

const (
	RegisterSm1octrlFieldPwmainShift = 15
	RegisterSm1octrlFieldPwmainMask  = 0x8000
)

// GetPwmain PWM_A Input
func (r *RegisterSm1octrlType) GetPwmain() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1octrlFieldPwmainMask) != 0
}

// RegisterSm1stsType Status Register
type RegisterSm1stsType uint16

func (r *RegisterSm1stsType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1stsType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterSm1stsType) StoreBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterSm1stsType) ClearBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), 0)
}

func (r *RegisterSm1stsType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm1stsFieldCmpfEnumType uint8

const (
	// RegisterSm1stsFieldCmpfEnumCmpf_0 No compare event has occurred for a particular VALx value.
	RegisterSm1stsFieldCmpfEnumCmpf_0 RegisterSm1stsFieldCmpfEnumType = 0x0

	// RegisterSm1stsFieldCmpfEnumCmpf_1 A compare event has occurred for a particular VALx value.
	RegisterSm1stsFieldCmpfEnumCmpf_1 RegisterSm1stsFieldCmpfEnumType = 0x1

	RegisterSm1stsFieldCmpfShift = 0
	RegisterSm1stsFieldCmpfMask  = 0x3f
)

// GetCmpf Compare Flags
func (r *RegisterSm1stsType) GetCmpf() RegisterSm1stsFieldCmpfEnumType {
	return RegisterSm1stsFieldCmpfEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm1stsFieldCmpfMask) >> RegisterSm1stsFieldCmpfShift)
}

// ClearCmpf Compare Flags
//
// ClearCmpf clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterSm1stsType) ClearCmpf(bits RegisterSm1stsFieldCmpfEnumType) {
	volatile.StoreUint16((*uint16)(r), ((uint16(bits) << RegisterSm1stsFieldCmpfShift) & RegisterSm1stsFieldCmpfMask))
}

const (
	RegisterSm1stsFieldCfx0Shift = 6
	RegisterSm1stsFieldCfx0Mask  = 0x40
)

// GetCfx0 Capture Flag X0
func (r *RegisterSm1stsType) GetCfx0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1stsFieldCfx0Mask) != 0
}

// ClearCfx0 Capture Flag X0
//
// ClearCfx0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSm1stsType) ClearCfx0() {
	volatile.StoreUint16((*uint16)(r), RegisterSm1stsFieldCfx0Mask)
}

const (
	RegisterSm1stsFieldCfx1Shift = 7
	RegisterSm1stsFieldCfx1Mask  = 0x80
)

// GetCfx1 Capture Flag X1
func (r *RegisterSm1stsType) GetCfx1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1stsFieldCfx1Mask) != 0
}

// ClearCfx1 Capture Flag X1
//
// ClearCfx1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSm1stsType) ClearCfx1() {
	volatile.StoreUint16((*uint16)(r), RegisterSm1stsFieldCfx1Mask)
}

const (
	RegisterSm1stsFieldCfb0Shift = 8
	RegisterSm1stsFieldCfb0Mask  = 0x100
)

// GetCfb0 Capture Flag B0
func (r *RegisterSm1stsType) GetCfb0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1stsFieldCfb0Mask) != 0
}

// ClearCfb0 Capture Flag B0
//
// ClearCfb0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSm1stsType) ClearCfb0() {
	volatile.StoreUint16((*uint16)(r), RegisterSm1stsFieldCfb0Mask)
}

const (
	RegisterSm1stsFieldCfb1Shift = 9
	RegisterSm1stsFieldCfb1Mask  = 0x200
)

// GetCfb1 Capture Flag B1
func (r *RegisterSm1stsType) GetCfb1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1stsFieldCfb1Mask) != 0
}

// ClearCfb1 Capture Flag B1
//
// ClearCfb1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSm1stsType) ClearCfb1() {
	volatile.StoreUint16((*uint16)(r), RegisterSm1stsFieldCfb1Mask)
}

const (
	RegisterSm1stsFieldCfa0Shift = 10
	RegisterSm1stsFieldCfa0Mask  = 0x400
)

// GetCfa0 Capture Flag A0
func (r *RegisterSm1stsType) GetCfa0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1stsFieldCfa0Mask) != 0
}

// ClearCfa0 Capture Flag A0
//
// ClearCfa0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSm1stsType) ClearCfa0() {
	volatile.StoreUint16((*uint16)(r), RegisterSm1stsFieldCfa0Mask)
}

const (
	RegisterSm1stsFieldCfa1Shift = 11
	RegisterSm1stsFieldCfa1Mask  = 0x800
)

// GetCfa1 Capture Flag A1
func (r *RegisterSm1stsType) GetCfa1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1stsFieldCfa1Mask) != 0
}

// ClearCfa1 Capture Flag A1
//
// ClearCfa1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSm1stsType) ClearCfa1() {
	volatile.StoreUint16((*uint16)(r), RegisterSm1stsFieldCfa1Mask)
}

type RegisterSm1stsFieldRfEnumType bool

const (
	// RegisterSm1stsFieldRfEnumRf_0 No new reload cycle since last STS[RF] clearing
	RegisterSm1stsFieldRfEnumRf_0 RegisterSm1stsFieldRfEnumType = false

	// RegisterSm1stsFieldRfEnumRf_1 New reload cycle since last STS[RF] clearing
	RegisterSm1stsFieldRfEnumRf_1 RegisterSm1stsFieldRfEnumType = true

	RegisterSm1stsFieldRfShift = 12
	RegisterSm1stsFieldRfMask  = 0x1000
)

// GetRf Reload Flag
func (r *RegisterSm1stsType) GetRf() RegisterSm1stsFieldRfEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1stsFieldRfMask) != 0
}

// ClearRf Reload Flag
//
// ClearRf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSm1stsType) ClearRf() {
	volatile.StoreUint16((*uint16)(r), RegisterSm1stsFieldRfMask)
}

type RegisterSm1stsFieldRefEnumType bool

const (
	// RegisterSm1stsFieldRefEnumRef_0 No reload error occurred.
	RegisterSm1stsFieldRefEnumRef_0 RegisterSm1stsFieldRefEnumType = false

	// RegisterSm1stsFieldRefEnumRef_1 Reload signal occurred with non-coherent data and MCTRL[LDOK] = 0.
	RegisterSm1stsFieldRefEnumRef_1 RegisterSm1stsFieldRefEnumType = true

	RegisterSm1stsFieldRefShift = 13
	RegisterSm1stsFieldRefMask  = 0x2000
)

// GetRef Reload Error Flag
func (r *RegisterSm1stsType) GetRef() RegisterSm1stsFieldRefEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1stsFieldRefMask) != 0
}

// ClearRef Reload Error Flag
//
// ClearRef clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSm1stsType) ClearRef() {
	volatile.StoreUint16((*uint16)(r), RegisterSm1stsFieldRefMask)
}

type RegisterSm1stsFieldRufEnumType bool

const (
	// RegisterSm1stsFieldRufEnumRuf_0 No register update has occurred since last reload.
	RegisterSm1stsFieldRufEnumRuf_0 RegisterSm1stsFieldRufEnumType = false

	// RegisterSm1stsFieldRufEnumRuf_1 At least one of the double buffered registers has been updated since the last reload.
	RegisterSm1stsFieldRufEnumRuf_1 RegisterSm1stsFieldRufEnumType = true

	RegisterSm1stsFieldRufShift = 14
	RegisterSm1stsFieldRufMask  = 0x4000
)

// GetRuf Registers Updated Flag
func (r *RegisterSm1stsType) GetRuf() RegisterSm1stsFieldRufEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1stsFieldRufMask) != 0
}

// RegisterSm1intenType Interrupt Enable Register
type RegisterSm1intenType uint16

func (r *RegisterSm1intenType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1intenType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1intenType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1intenType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1intenType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm1intenFieldCmpieEnumType uint8

const (
	// RegisterSm1intenFieldCmpieEnumCmpie_0 The corresponding STS[CMPF] bit will not cause an interrupt request.
	RegisterSm1intenFieldCmpieEnumCmpie_0 RegisterSm1intenFieldCmpieEnumType = 0x0

	// RegisterSm1intenFieldCmpieEnumCmpie_1 The corresponding STS[CMPF] bit will cause an interrupt request.
	RegisterSm1intenFieldCmpieEnumCmpie_1 RegisterSm1intenFieldCmpieEnumType = 0x1

	RegisterSm1intenFieldCmpieShift = 0
	RegisterSm1intenFieldCmpieMask  = 0x3f
)

// GetCmpie Compare Interrupt Enables
func (r *RegisterSm1intenType) GetCmpie() RegisterSm1intenFieldCmpieEnumType {
	return RegisterSm1intenFieldCmpieEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm1intenFieldCmpieMask) >> RegisterSm1intenFieldCmpieShift)
}

// SetCmpie Compare Interrupt Enables
func (r *RegisterSm1intenType) SetCmpie(value RegisterSm1intenFieldCmpieEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1intenFieldCmpieMask)|(uint16(value)<<RegisterSm1intenFieldCmpieShift))
}

type RegisterSm1intenFieldCx0ieEnumType bool

const (
	// RegisterSm1intenFieldCx0ieEnumCx0ie_0 Interrupt request disabled for STS[CFX0].
	RegisterSm1intenFieldCx0ieEnumCx0ie_0 RegisterSm1intenFieldCx0ieEnumType = false

	// RegisterSm1intenFieldCx0ieEnumCx0ie_1 Interrupt request enabled for STS[CFX0].
	RegisterSm1intenFieldCx0ieEnumCx0ie_1 RegisterSm1intenFieldCx0ieEnumType = true

	RegisterSm1intenFieldCx0ieShift = 6
	RegisterSm1intenFieldCx0ieMask  = 0x40
)

// GetCx0ie Capture X 0 Interrupt Enable
func (r *RegisterSm1intenType) GetCx0ie() RegisterSm1intenFieldCx0ieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1intenFieldCx0ieMask) != 0
}

// SetCx0ie Capture X 0 Interrupt Enable
func (r *RegisterSm1intenType) SetCx0ie(value RegisterSm1intenFieldCx0ieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1intenFieldCx0ieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1intenFieldCx0ieMask)
	}
}

type RegisterSm1intenFieldCx1ieEnumType bool

const (
	// RegisterSm1intenFieldCx1ieEnumCx1ie_0 Interrupt request disabled for STS[CFX1].
	RegisterSm1intenFieldCx1ieEnumCx1ie_0 RegisterSm1intenFieldCx1ieEnumType = false

	// RegisterSm1intenFieldCx1ieEnumCx1ie_1 Interrupt request enabled for STS[CFX1].
	RegisterSm1intenFieldCx1ieEnumCx1ie_1 RegisterSm1intenFieldCx1ieEnumType = true

	RegisterSm1intenFieldCx1ieShift = 7
	RegisterSm1intenFieldCx1ieMask  = 0x80
)

// GetCx1ie Capture X 1 Interrupt Enable
func (r *RegisterSm1intenType) GetCx1ie() RegisterSm1intenFieldCx1ieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1intenFieldCx1ieMask) != 0
}

// SetCx1ie Capture X 1 Interrupt Enable
func (r *RegisterSm1intenType) SetCx1ie(value RegisterSm1intenFieldCx1ieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1intenFieldCx1ieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1intenFieldCx1ieMask)
	}
}

type RegisterSm1intenFieldCb0ieEnumType bool

const (
	// RegisterSm1intenFieldCb0ieEnumCb0ie_0 Interrupt request disabled for STS[CFB0].
	RegisterSm1intenFieldCb0ieEnumCb0ie_0 RegisterSm1intenFieldCb0ieEnumType = false

	// RegisterSm1intenFieldCb0ieEnumCb0ie_1 Interrupt request enabled for STS[CFB0].
	RegisterSm1intenFieldCb0ieEnumCb0ie_1 RegisterSm1intenFieldCb0ieEnumType = true

	RegisterSm1intenFieldCb0ieShift = 8
	RegisterSm1intenFieldCb0ieMask  = 0x100
)

// GetCb0ie Capture B 0 Interrupt Enable
func (r *RegisterSm1intenType) GetCb0ie() RegisterSm1intenFieldCb0ieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1intenFieldCb0ieMask) != 0
}

// SetCb0ie Capture B 0 Interrupt Enable
func (r *RegisterSm1intenType) SetCb0ie(value RegisterSm1intenFieldCb0ieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1intenFieldCb0ieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1intenFieldCb0ieMask)
	}
}

type RegisterSm1intenFieldCb1ieEnumType bool

const (
	// RegisterSm1intenFieldCb1ieEnumCb1ie_0 Interrupt request disabled for STS[CFB1].
	RegisterSm1intenFieldCb1ieEnumCb1ie_0 RegisterSm1intenFieldCb1ieEnumType = false

	// RegisterSm1intenFieldCb1ieEnumCb1ie_1 Interrupt request enabled for STS[CFB1].
	RegisterSm1intenFieldCb1ieEnumCb1ie_1 RegisterSm1intenFieldCb1ieEnumType = true

	RegisterSm1intenFieldCb1ieShift = 9
	RegisterSm1intenFieldCb1ieMask  = 0x200
)

// GetCb1ie Capture B 1 Interrupt Enable
func (r *RegisterSm1intenType) GetCb1ie() RegisterSm1intenFieldCb1ieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1intenFieldCb1ieMask) != 0
}

// SetCb1ie Capture B 1 Interrupt Enable
func (r *RegisterSm1intenType) SetCb1ie(value RegisterSm1intenFieldCb1ieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1intenFieldCb1ieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1intenFieldCb1ieMask)
	}
}

type RegisterSm1intenFieldCa0ieEnumType bool

const (
	// RegisterSm1intenFieldCa0ieEnumCa0ie_0 Interrupt request disabled for STS[CFA0].
	RegisterSm1intenFieldCa0ieEnumCa0ie_0 RegisterSm1intenFieldCa0ieEnumType = false

	// RegisterSm1intenFieldCa0ieEnumCa0ie_1 Interrupt request enabled for STS[CFA0].
	RegisterSm1intenFieldCa0ieEnumCa0ie_1 RegisterSm1intenFieldCa0ieEnumType = true

	RegisterSm1intenFieldCa0ieShift = 10
	RegisterSm1intenFieldCa0ieMask  = 0x400
)

// GetCa0ie Capture A 0 Interrupt Enable
func (r *RegisterSm1intenType) GetCa0ie() RegisterSm1intenFieldCa0ieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1intenFieldCa0ieMask) != 0
}

// SetCa0ie Capture A 0 Interrupt Enable
func (r *RegisterSm1intenType) SetCa0ie(value RegisterSm1intenFieldCa0ieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1intenFieldCa0ieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1intenFieldCa0ieMask)
	}
}

type RegisterSm1intenFieldCa1ieEnumType bool

const (
	// RegisterSm1intenFieldCa1ieEnumCa1ie_0 Interrupt request disabled for STS[CFA1].
	RegisterSm1intenFieldCa1ieEnumCa1ie_0 RegisterSm1intenFieldCa1ieEnumType = false

	// RegisterSm1intenFieldCa1ieEnumCa1ie_1 Interrupt request enabled for STS[CFA1].
	RegisterSm1intenFieldCa1ieEnumCa1ie_1 RegisterSm1intenFieldCa1ieEnumType = true

	RegisterSm1intenFieldCa1ieShift = 11
	RegisterSm1intenFieldCa1ieMask  = 0x800
)

// GetCa1ie Capture A 1 Interrupt Enable
func (r *RegisterSm1intenType) GetCa1ie() RegisterSm1intenFieldCa1ieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1intenFieldCa1ieMask) != 0
}

// SetCa1ie Capture A 1 Interrupt Enable
func (r *RegisterSm1intenType) SetCa1ie(value RegisterSm1intenFieldCa1ieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1intenFieldCa1ieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1intenFieldCa1ieMask)
	}
}

type RegisterSm1intenFieldRieEnumType bool

const (
	// RegisterSm1intenFieldRieEnumRie_0 STS[RF] CPU interrupt requests disabled
	RegisterSm1intenFieldRieEnumRie_0 RegisterSm1intenFieldRieEnumType = false

	// RegisterSm1intenFieldRieEnumRie_1 STS[RF] CPU interrupt requests enabled
	RegisterSm1intenFieldRieEnumRie_1 RegisterSm1intenFieldRieEnumType = true

	RegisterSm1intenFieldRieShift = 12
	RegisterSm1intenFieldRieMask  = 0x1000
)

// GetRie Reload Interrupt Enable
func (r *RegisterSm1intenType) GetRie() RegisterSm1intenFieldRieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1intenFieldRieMask) != 0
}

// SetRie Reload Interrupt Enable
func (r *RegisterSm1intenType) SetRie(value RegisterSm1intenFieldRieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1intenFieldRieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1intenFieldRieMask)
	}
}

type RegisterSm1intenFieldReieEnumType bool

const (
	// RegisterSm1intenFieldReieEnumReie_0 STS[REF] CPU interrupt requests disabled
	RegisterSm1intenFieldReieEnumReie_0 RegisterSm1intenFieldReieEnumType = false

	// RegisterSm1intenFieldReieEnumReie_1 STS[REF] CPU interrupt requests enabled
	RegisterSm1intenFieldReieEnumReie_1 RegisterSm1intenFieldReieEnumType = true

	RegisterSm1intenFieldReieShift = 13
	RegisterSm1intenFieldReieMask  = 0x2000
)

// GetReie Reload Error Interrupt Enable
func (r *RegisterSm1intenType) GetReie() RegisterSm1intenFieldReieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1intenFieldReieMask) != 0
}

// SetReie Reload Error Interrupt Enable
func (r *RegisterSm1intenType) SetReie(value RegisterSm1intenFieldReieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1intenFieldReieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1intenFieldReieMask)
	}
}

// RegisterSm1dmaenType DMA Enable Register
type RegisterSm1dmaenType uint16

func (r *RegisterSm1dmaenType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1dmaenType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1dmaenType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1dmaenType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1dmaenType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1dmaenFieldCx0deShift = 0
	RegisterSm1dmaenFieldCx0deMask  = 0x1
)

// GetCx0de Capture X0 FIFO DMA Enable
func (r *RegisterSm1dmaenType) GetCx0de() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1dmaenFieldCx0deMask) != 0
}

// SetCx0de Capture X0 FIFO DMA Enable
func (r *RegisterSm1dmaenType) SetCx0de(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1dmaenFieldCx0deMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1dmaenFieldCx0deMask)
	}
}

const (
	RegisterSm1dmaenFieldCx1deShift = 1
	RegisterSm1dmaenFieldCx1deMask  = 0x2
)

// GetCx1de Capture X1 FIFO DMA Enable
func (r *RegisterSm1dmaenType) GetCx1de() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1dmaenFieldCx1deMask) != 0
}

// SetCx1de Capture X1 FIFO DMA Enable
func (r *RegisterSm1dmaenType) SetCx1de(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1dmaenFieldCx1deMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1dmaenFieldCx1deMask)
	}
}

const (
	RegisterSm1dmaenFieldCb0deShift = 2
	RegisterSm1dmaenFieldCb0deMask  = 0x4
)

// GetCb0de Capture B0 FIFO DMA Enable
func (r *RegisterSm1dmaenType) GetCb0de() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1dmaenFieldCb0deMask) != 0
}

// SetCb0de Capture B0 FIFO DMA Enable
func (r *RegisterSm1dmaenType) SetCb0de(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1dmaenFieldCb0deMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1dmaenFieldCb0deMask)
	}
}

const (
	RegisterSm1dmaenFieldCb1deShift = 3
	RegisterSm1dmaenFieldCb1deMask  = 0x8
)

// GetCb1de Capture B1 FIFO DMA Enable
func (r *RegisterSm1dmaenType) GetCb1de() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1dmaenFieldCb1deMask) != 0
}

// SetCb1de Capture B1 FIFO DMA Enable
func (r *RegisterSm1dmaenType) SetCb1de(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1dmaenFieldCb1deMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1dmaenFieldCb1deMask)
	}
}

const (
	RegisterSm1dmaenFieldCa0deShift = 4
	RegisterSm1dmaenFieldCa0deMask  = 0x10
)

// GetCa0de Capture A0 FIFO DMA Enable
func (r *RegisterSm1dmaenType) GetCa0de() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1dmaenFieldCa0deMask) != 0
}

// SetCa0de Capture A0 FIFO DMA Enable
func (r *RegisterSm1dmaenType) SetCa0de(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1dmaenFieldCa0deMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1dmaenFieldCa0deMask)
	}
}

const (
	RegisterSm1dmaenFieldCa1deShift = 5
	RegisterSm1dmaenFieldCa1deMask  = 0x20
)

// GetCa1de Capture A1 FIFO DMA Enable
func (r *RegisterSm1dmaenType) GetCa1de() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1dmaenFieldCa1deMask) != 0
}

// SetCa1de Capture A1 FIFO DMA Enable
func (r *RegisterSm1dmaenType) SetCa1de(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1dmaenFieldCa1deMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1dmaenFieldCa1deMask)
	}
}

type RegisterSm1dmaenFieldCaptdeEnumType uint8

const (
	// RegisterSm1dmaenFieldCaptdeEnumCaptde_0 Read DMA requests disabled.
	RegisterSm1dmaenFieldCaptdeEnumCaptde_0 RegisterSm1dmaenFieldCaptdeEnumType = 0x0

	// RegisterSm1dmaenFieldCaptdeEnumCaptde_1 Exceeding a FIFO watermark sets the DMA read request. This requires at least one of DMAEN[CA1DE], DMAEN[CA0DE], DMAEN[CB1DE], DMAEN[CB0DE], DMAEN[CX1DE], or DMAEN[CX0DE] to also be set in order to determine to which watermark(s) the DMA request is sensitive.
	RegisterSm1dmaenFieldCaptdeEnumCaptde_1 RegisterSm1dmaenFieldCaptdeEnumType = 0x1

	// RegisterSm1dmaenFieldCaptdeEnumCaptde_2 A local sync (VAL1 matches counter) sets the read DMA request.
	RegisterSm1dmaenFieldCaptdeEnumCaptde_2 RegisterSm1dmaenFieldCaptdeEnumType = 0x2

	// RegisterSm1dmaenFieldCaptdeEnumCaptde_3 A local reload (STS[RF] being set) sets the read DMA request.
	RegisterSm1dmaenFieldCaptdeEnumCaptde_3 RegisterSm1dmaenFieldCaptdeEnumType = 0x3

	RegisterSm1dmaenFieldCaptdeShift = 6
	RegisterSm1dmaenFieldCaptdeMask  = 0xc0
)

// GetCaptde Capture DMA Enable Source Select
func (r *RegisterSm1dmaenType) GetCaptde() RegisterSm1dmaenFieldCaptdeEnumType {
	return RegisterSm1dmaenFieldCaptdeEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm1dmaenFieldCaptdeMask) >> RegisterSm1dmaenFieldCaptdeShift)
}

// SetCaptde Capture DMA Enable Source Select
func (r *RegisterSm1dmaenType) SetCaptde(value RegisterSm1dmaenFieldCaptdeEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1dmaenFieldCaptdeMask)|(uint16(value)<<RegisterSm1dmaenFieldCaptdeShift))
}

type RegisterSm1dmaenFieldFandEnumType bool

const (
	// RegisterSm1dmaenFieldFandEnumFand_0 Selected FIFO watermarks are OR'ed together.
	RegisterSm1dmaenFieldFandEnumFand_0 RegisterSm1dmaenFieldFandEnumType = false

	// RegisterSm1dmaenFieldFandEnumFand_1 Selected FIFO watermarks are AND'ed together.
	RegisterSm1dmaenFieldFandEnumFand_1 RegisterSm1dmaenFieldFandEnumType = true

	RegisterSm1dmaenFieldFandShift = 8
	RegisterSm1dmaenFieldFandMask  = 0x100
)

// GetFand FIFO Watermark AND Control
func (r *RegisterSm1dmaenType) GetFand() RegisterSm1dmaenFieldFandEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1dmaenFieldFandMask) != 0
}

// SetFand FIFO Watermark AND Control
func (r *RegisterSm1dmaenType) SetFand(value RegisterSm1dmaenFieldFandEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1dmaenFieldFandMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1dmaenFieldFandMask)
	}
}

type RegisterSm1dmaenFieldValdeEnumType bool

const (
	// RegisterSm1dmaenFieldValdeEnumValde_0 DMA write requests disabled
	RegisterSm1dmaenFieldValdeEnumValde_0 RegisterSm1dmaenFieldValdeEnumType = false

	// RegisterSm1dmaenFieldValdeEnumValde_1 DMA write requests for the VALx and FRACVALx registers enabled
	RegisterSm1dmaenFieldValdeEnumValde_1 RegisterSm1dmaenFieldValdeEnumType = true

	RegisterSm1dmaenFieldValdeShift = 9
	RegisterSm1dmaenFieldValdeMask  = 0x200
)

// GetValde Value Registers DMA Enable
func (r *RegisterSm1dmaenType) GetValde() RegisterSm1dmaenFieldValdeEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1dmaenFieldValdeMask) != 0
}

// SetValde Value Registers DMA Enable
func (r *RegisterSm1dmaenType) SetValde(value RegisterSm1dmaenFieldValdeEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1dmaenFieldValdeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1dmaenFieldValdeMask)
	}
}

// RegisterSm1tctrlType Output Trigger Control Register
type RegisterSm1tctrlType uint16

func (r *RegisterSm1tctrlType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1tctrlType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1tctrlType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1tctrlType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1tctrlType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm1tctrlFieldOut_trig_enEnumType uint8

const (
	// RegisterSm1tctrlFieldOuttrigenEnumOut_trig_en_0 PWM_OUT_TRIGx will not set when the counter value matches the VALx value.
	RegisterSm1tctrlFieldOuttrigenEnumOut_trig_en_0 RegisterSm1tctrlFieldOut_trig_enEnumType = 0x0

	// RegisterSm1tctrlFieldOuttrigenEnumOut_trig_en_1 PWM_OUT_TRIGx will set when the counter value matches the VALx value.
	RegisterSm1tctrlFieldOuttrigenEnumOut_trig_en_1 RegisterSm1tctrlFieldOut_trig_enEnumType = 0x1

	RegisterSm1tctrlFieldOuttrigenShift = 0
	RegisterSm1tctrlFieldOuttrigenMask  = 0x3f
)

// GetOuttrigen Output Trigger Enables
func (r *RegisterSm1tctrlType) GetOuttrigen() RegisterSm1tctrlFieldOut_trig_enEnumType {
	return RegisterSm1tctrlFieldOut_trig_enEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm1tctrlFieldOuttrigenMask) >> RegisterSm1tctrlFieldOuttrigenShift)
}

// SetOuttrigen Output Trigger Enables
func (r *RegisterSm1tctrlType) SetOuttrigen(value RegisterSm1tctrlFieldOut_trig_enEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1tctrlFieldOuttrigenMask)|(uint16(value)<<RegisterSm1tctrlFieldOuttrigenShift))
}

type RegisterSm1tctrlFieldTrgfrqEnumType bool

const (
	// RegisterSm1tctrlFieldTrgfrqEnumTrgfrq_0 Trigger outputs are generated during every PWM period even if the PWM is not reloaded every period due to CTRL[LDFQ] being non-zero.
	RegisterSm1tctrlFieldTrgfrqEnumTrgfrq_0 RegisterSm1tctrlFieldTrgfrqEnumType = false

	// RegisterSm1tctrlFieldTrgfrqEnumTrgfrq_1 Trigger outputs are generated only during the final PWM period prior to a reload opportunity when the PWM is not reloaded every period due to CTRL[LDFQ] being non-zero.
	RegisterSm1tctrlFieldTrgfrqEnumTrgfrq_1 RegisterSm1tctrlFieldTrgfrqEnumType = true

	RegisterSm1tctrlFieldTrgfrqShift = 12
	RegisterSm1tctrlFieldTrgfrqMask  = 0x1000
)

// GetTrgfrq Trigger frequency
func (r *RegisterSm1tctrlType) GetTrgfrq() RegisterSm1tctrlFieldTrgfrqEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1tctrlFieldTrgfrqMask) != 0
}

// SetTrgfrq Trigger frequency
func (r *RegisterSm1tctrlType) SetTrgfrq(value RegisterSm1tctrlFieldTrgfrqEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1tctrlFieldTrgfrqMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1tctrlFieldTrgfrqMask)
	}
}

type RegisterSm1tctrlFieldPwbot1EnumType bool

const (
	// RegisterSm1tctrlFieldPwbot1EnumPwbot1_0 Route the PWM_OUT_TRIG1 signal to PWM_OUT_TRIG1 port.
	RegisterSm1tctrlFieldPwbot1EnumPwbot1_0 RegisterSm1tctrlFieldPwbot1EnumType = false

	// RegisterSm1tctrlFieldPwbot1EnumPwbot1_1 Route the PWMB output to the PWM_OUT_TRIG1 port.
	RegisterSm1tctrlFieldPwbot1EnumPwbot1_1 RegisterSm1tctrlFieldPwbot1EnumType = true

	RegisterSm1tctrlFieldPwbot1Shift = 14
	RegisterSm1tctrlFieldPwbot1Mask  = 0x4000
)

// GetPwbot1 Output Trigger 1 Source Select
func (r *RegisterSm1tctrlType) GetPwbot1() RegisterSm1tctrlFieldPwbot1EnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1tctrlFieldPwbot1Mask) != 0
}

// SetPwbot1 Output Trigger 1 Source Select
func (r *RegisterSm1tctrlType) SetPwbot1(value RegisterSm1tctrlFieldPwbot1EnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1tctrlFieldPwbot1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1tctrlFieldPwbot1Mask)
	}
}

type RegisterSm1tctrlFieldPwaot0EnumType bool

const (
	// RegisterSm1tctrlFieldPwaot0EnumPwaot0_0 Route the PWM_OUT_TRIG0 signal to PWM_OUT_TRIG0 port.
	RegisterSm1tctrlFieldPwaot0EnumPwaot0_0 RegisterSm1tctrlFieldPwaot0EnumType = false

	// RegisterSm1tctrlFieldPwaot0EnumPwaot0_1 Route the PWMA output to the PWM_OUT_TRIG0 port.
	RegisterSm1tctrlFieldPwaot0EnumPwaot0_1 RegisterSm1tctrlFieldPwaot0EnumType = true

	RegisterSm1tctrlFieldPwaot0Shift = 15
	RegisterSm1tctrlFieldPwaot0Mask  = 0x8000
)

// GetPwaot0 Output Trigger 0 Source Select
func (r *RegisterSm1tctrlType) GetPwaot0() RegisterSm1tctrlFieldPwaot0EnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1tctrlFieldPwaot0Mask) != 0
}

// SetPwaot0 Output Trigger 0 Source Select
func (r *RegisterSm1tctrlType) SetPwaot0(value RegisterSm1tctrlFieldPwaot0EnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1tctrlFieldPwaot0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1tctrlFieldPwaot0Mask)
	}
}

// RegisterSm1dismap0Type Fault Disable Mapping Register 0
type RegisterSm1dismap0Type uint16

func (r *RegisterSm1dismap0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1dismap0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1dismap0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1dismap0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1dismap0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1dismap0FieldDis0aShift = 0
	RegisterSm1dismap0FieldDis0aMask  = 0xf
)

// GetDis0a PWM_A Fault Disable Mask 0
func (r *RegisterSm1dismap0Type) GetDis0a() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1dismap0FieldDis0aMask) >> RegisterSm1dismap0FieldDis0aShift)
}

// SetDis0a PWM_A Fault Disable Mask 0
func (r *RegisterSm1dismap0Type) SetDis0a(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1dismap0FieldDis0aMask)|(uint16(value)<<RegisterSm1dismap0FieldDis0aShift))
}

const (
	RegisterSm1dismap0FieldDis0bShift = 4
	RegisterSm1dismap0FieldDis0bMask  = 0xf0
)

// GetDis0b PWM_B Fault Disable Mask 0
func (r *RegisterSm1dismap0Type) GetDis0b() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1dismap0FieldDis0bMask) >> RegisterSm1dismap0FieldDis0bShift)
}

// SetDis0b PWM_B Fault Disable Mask 0
func (r *RegisterSm1dismap0Type) SetDis0b(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1dismap0FieldDis0bMask)|(uint16(value)<<RegisterSm1dismap0FieldDis0bShift))
}

const (
	RegisterSm1dismap0FieldDis0xShift = 8
	RegisterSm1dismap0FieldDis0xMask  = 0xf00
)

// GetDis0x PWM_X Fault Disable Mask 0
func (r *RegisterSm1dismap0Type) GetDis0x() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1dismap0FieldDis0xMask) >> RegisterSm1dismap0FieldDis0xShift)
}

// SetDis0x PWM_X Fault Disable Mask 0
func (r *RegisterSm1dismap0Type) SetDis0x(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1dismap0FieldDis0xMask)|(uint16(value)<<RegisterSm1dismap0FieldDis0xShift))
}

// RegisterSm1dismap1Type Fault Disable Mapping Register 1
type RegisterSm1dismap1Type uint16

func (r *RegisterSm1dismap1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1dismap1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1dismap1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1dismap1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1dismap1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1dismap1FieldDis1aShift = 0
	RegisterSm1dismap1FieldDis1aMask  = 0xf
)

// GetDis1a PWM_A Fault Disable Mask 1
func (r *RegisterSm1dismap1Type) GetDis1a() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1dismap1FieldDis1aMask) >> RegisterSm1dismap1FieldDis1aShift)
}

// SetDis1a PWM_A Fault Disable Mask 1
func (r *RegisterSm1dismap1Type) SetDis1a(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1dismap1FieldDis1aMask)|(uint16(value)<<RegisterSm1dismap1FieldDis1aShift))
}

const (
	RegisterSm1dismap1FieldDis1bShift = 4
	RegisterSm1dismap1FieldDis1bMask  = 0xf0
)

// GetDis1b PWM_B Fault Disable Mask 1
func (r *RegisterSm1dismap1Type) GetDis1b() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1dismap1FieldDis1bMask) >> RegisterSm1dismap1FieldDis1bShift)
}

// SetDis1b PWM_B Fault Disable Mask 1
func (r *RegisterSm1dismap1Type) SetDis1b(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1dismap1FieldDis1bMask)|(uint16(value)<<RegisterSm1dismap1FieldDis1bShift))
}

const (
	RegisterSm1dismap1FieldDis1xShift = 8
	RegisterSm1dismap1FieldDis1xMask  = 0xf00
)

// GetDis1x PWM_X Fault Disable Mask 1
func (r *RegisterSm1dismap1Type) GetDis1x() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1dismap1FieldDis1xMask) >> RegisterSm1dismap1FieldDis1xShift)
}

// SetDis1x PWM_X Fault Disable Mask 1
func (r *RegisterSm1dismap1Type) SetDis1x(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1dismap1FieldDis1xMask)|(uint16(value)<<RegisterSm1dismap1FieldDis1xShift))
}

// RegisterSm1dtcnt0Type Deadtime Count Register 0
type RegisterSm1dtcnt0Type uint16

func (r *RegisterSm1dtcnt0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1dtcnt0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1dtcnt0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1dtcnt0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1dtcnt0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1dtcnt0FieldDtcnt0Shift = 0
	RegisterSm1dtcnt0FieldDtcnt0Mask  = 0xffff
)

// GetDtcnt0 DTCNT0
func (r *RegisterSm1dtcnt0Type) GetDtcnt0() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm1dtcnt0FieldDtcnt0Mask) >> RegisterSm1dtcnt0FieldDtcnt0Shift)
}

// SetDtcnt0 DTCNT0
func (r *RegisterSm1dtcnt0Type) SetDtcnt0(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1dtcnt0FieldDtcnt0Mask)|(uint16(value)<<RegisterSm1dtcnt0FieldDtcnt0Shift))
}

// RegisterSm1dtcnt1Type Deadtime Count Register 1
type RegisterSm1dtcnt1Type uint16

func (r *RegisterSm1dtcnt1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1dtcnt1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1dtcnt1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1dtcnt1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1dtcnt1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1dtcnt1FieldDtcnt1Shift = 0
	RegisterSm1dtcnt1FieldDtcnt1Mask  = 0xffff
)

// GetDtcnt1 DTCNT1
func (r *RegisterSm1dtcnt1Type) GetDtcnt1() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm1dtcnt1FieldDtcnt1Mask) >> RegisterSm1dtcnt1FieldDtcnt1Shift)
}

// SetDtcnt1 DTCNT1
func (r *RegisterSm1dtcnt1Type) SetDtcnt1(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1dtcnt1FieldDtcnt1Mask)|(uint16(value)<<RegisterSm1dtcnt1FieldDtcnt1Shift))
}

// RegisterSm1captctrlaType Capture Control A Register
type RegisterSm1captctrlaType uint16

func (r *RegisterSm1captctrlaType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1captctrlaType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1captctrlaType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1captctrlaType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1captctrlaType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm1captctrlaFieldArmaEnumType bool

const (
	// RegisterSm1captctrlaFieldArmaEnumArma_0 Input capture operation is disabled.
	RegisterSm1captctrlaFieldArmaEnumArma_0 RegisterSm1captctrlaFieldArmaEnumType = false

	// RegisterSm1captctrlaFieldArmaEnumArma_1 Input capture operation as specified by CAPTCTRLA[EDGAx] is enabled.
	RegisterSm1captctrlaFieldArmaEnumArma_1 RegisterSm1captctrlaFieldArmaEnumType = true

	RegisterSm1captctrlaFieldArmaShift = 0
	RegisterSm1captctrlaFieldArmaMask  = 0x1
)

// GetArma Arm A
func (r *RegisterSm1captctrlaType) GetArma() RegisterSm1captctrlaFieldArmaEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1captctrlaFieldArmaMask) != 0
}

// SetArma Arm A
func (r *RegisterSm1captctrlaType) SetArma(value RegisterSm1captctrlaFieldArmaEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1captctrlaFieldArmaMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1captctrlaFieldArmaMask)
	}
}

type RegisterSm1captctrlaFieldOneshotaEnumType bool

const (
	// RegisterSm1captctrlaFieldOneshotaEnumOneshota_0 Free running mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after CAPTCTRLA[ARMA] is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and capture circuit 0 is re-armed. The process continues indefinitely.If only one of the capture circuits is enabled, then captures continue indefinitely on the enabled capture circuit.
	RegisterSm1captctrlaFieldOneshotaEnumOneshota_0 RegisterSm1captctrlaFieldOneshotaEnumType = false

	// RegisterSm1captctrlaFieldOneshotaEnumOneshota_1 One shot mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after CAPTCTRLA[ARMA] is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and CAPTCTRLA[ARMA] is cleared. No further captures will be performed until CAPTCTRLA[ARMA] is set again.If only one of the capture circuits is enabled, then a single capture will occur on the enabled capture circuit and CAPTCTRLA[ARMA] is then cleared.
	RegisterSm1captctrlaFieldOneshotaEnumOneshota_1 RegisterSm1captctrlaFieldOneshotaEnumType = true

	RegisterSm1captctrlaFieldOneshotaShift = 1
	RegisterSm1captctrlaFieldOneshotaMask  = 0x2
)

// GetOneshota One Shot Mode A
func (r *RegisterSm1captctrlaType) GetOneshota() RegisterSm1captctrlaFieldOneshotaEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1captctrlaFieldOneshotaMask) != 0
}

// SetOneshota One Shot Mode A
func (r *RegisterSm1captctrlaType) SetOneshota(value RegisterSm1captctrlaFieldOneshotaEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1captctrlaFieldOneshotaMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1captctrlaFieldOneshotaMask)
	}
}

type RegisterSm1captctrlaFieldEdga0EnumType uint8

const (
	// RegisterSm1captctrlaFieldEdga0EnumEdga0_0 Disabled
	RegisterSm1captctrlaFieldEdga0EnumEdga0_0 RegisterSm1captctrlaFieldEdga0EnumType = 0x0

	// RegisterSm1captctrlaFieldEdga0EnumEdga0_1 Capture falling edges
	RegisterSm1captctrlaFieldEdga0EnumEdga0_1 RegisterSm1captctrlaFieldEdga0EnumType = 0x1

	// RegisterSm1captctrlaFieldEdga0EnumEdga0_2 Capture rising edges
	RegisterSm1captctrlaFieldEdga0EnumEdga0_2 RegisterSm1captctrlaFieldEdga0EnumType = 0x2

	// RegisterSm1captctrlaFieldEdga0EnumEdga0_3 Capture any edge
	RegisterSm1captctrlaFieldEdga0EnumEdga0_3 RegisterSm1captctrlaFieldEdga0EnumType = 0x3

	RegisterSm1captctrlaFieldEdga0Shift = 2
	RegisterSm1captctrlaFieldEdga0Mask  = 0xc
)

// GetEdga0 Edge A 0
func (r *RegisterSm1captctrlaType) GetEdga0() RegisterSm1captctrlaFieldEdga0EnumType {
	return RegisterSm1captctrlaFieldEdga0EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm1captctrlaFieldEdga0Mask) >> RegisterSm1captctrlaFieldEdga0Shift)
}

// SetEdga0 Edge A 0
func (r *RegisterSm1captctrlaType) SetEdga0(value RegisterSm1captctrlaFieldEdga0EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1captctrlaFieldEdga0Mask)|(uint16(value)<<RegisterSm1captctrlaFieldEdga0Shift))
}

type RegisterSm1captctrlaFieldEdga1EnumType uint8

const (
	// RegisterSm1captctrlaFieldEdga1EnumEdga1_0 Disabled
	RegisterSm1captctrlaFieldEdga1EnumEdga1_0 RegisterSm1captctrlaFieldEdga1EnumType = 0x0

	// RegisterSm1captctrlaFieldEdga1EnumEdga1_1 Capture falling edges
	RegisterSm1captctrlaFieldEdga1EnumEdga1_1 RegisterSm1captctrlaFieldEdga1EnumType = 0x1

	// RegisterSm1captctrlaFieldEdga1EnumEdga1_2 Capture rising edges
	RegisterSm1captctrlaFieldEdga1EnumEdga1_2 RegisterSm1captctrlaFieldEdga1EnumType = 0x2

	// RegisterSm1captctrlaFieldEdga1EnumEdga1_3 Capture any edge
	RegisterSm1captctrlaFieldEdga1EnumEdga1_3 RegisterSm1captctrlaFieldEdga1EnumType = 0x3

	RegisterSm1captctrlaFieldEdga1Shift = 4
	RegisterSm1captctrlaFieldEdga1Mask  = 0x30
)

// GetEdga1 Edge A 1
func (r *RegisterSm1captctrlaType) GetEdga1() RegisterSm1captctrlaFieldEdga1EnumType {
	return RegisterSm1captctrlaFieldEdga1EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm1captctrlaFieldEdga1Mask) >> RegisterSm1captctrlaFieldEdga1Shift)
}

// SetEdga1 Edge A 1
func (r *RegisterSm1captctrlaType) SetEdga1(value RegisterSm1captctrlaFieldEdga1EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1captctrlaFieldEdga1Mask)|(uint16(value)<<RegisterSm1captctrlaFieldEdga1Shift))
}

type RegisterSm1captctrlaFieldInp_selaEnumType bool

const (
	// RegisterSm1captctrlaFieldInpselaEnumInp_sela_0 Raw PWM_A input signal selected as source.
	RegisterSm1captctrlaFieldInpselaEnumInp_sela_0 RegisterSm1captctrlaFieldInp_selaEnumType = false

	// RegisterSm1captctrlaFieldInpselaEnumInp_sela_1 Output of edge counter/compare selected as source. Note that when this bitfield is set to 1, the internal edge counter is enabled and the rising and/or falling edges specified by the CAPTCTRLA[EDGA0] and CAPTCTRLA[EDGA1] fields are ignored. The software must still place a value other than 00 in either or both of the CAPTCTLRA[EDGA0] and/or CAPTCTRLA[EDGA1] fields in order to enable one or both of the capture registers.
	RegisterSm1captctrlaFieldInpselaEnumInp_sela_1 RegisterSm1captctrlaFieldInp_selaEnumType = true

	RegisterSm1captctrlaFieldInpselaShift = 6
	RegisterSm1captctrlaFieldInpselaMask  = 0x40
)

// GetInpsela Input Select A
func (r *RegisterSm1captctrlaType) GetInpsela() RegisterSm1captctrlaFieldInp_selaEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1captctrlaFieldInpselaMask) != 0
}

// SetInpsela Input Select A
func (r *RegisterSm1captctrlaType) SetInpsela(value RegisterSm1captctrlaFieldInp_selaEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1captctrlaFieldInpselaMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1captctrlaFieldInpselaMask)
	}
}

type RegisterSm1captctrlaFieldEdgcnta_enEnumType bool

const (
	// RegisterSm1captctrlaFieldEdgcntaenEnumEdgcnta_en_0 Edge counter disabled and held in reset
	RegisterSm1captctrlaFieldEdgcntaenEnumEdgcnta_en_0 RegisterSm1captctrlaFieldEdgcnta_enEnumType = false

	// RegisterSm1captctrlaFieldEdgcntaenEnumEdgcnta_en_1 Edge counter enabled
	RegisterSm1captctrlaFieldEdgcntaenEnumEdgcnta_en_1 RegisterSm1captctrlaFieldEdgcnta_enEnumType = true

	RegisterSm1captctrlaFieldEdgcntaenShift = 7
	RegisterSm1captctrlaFieldEdgcntaenMask  = 0x80
)

// GetEdgcntaen Edge Counter A Enable
func (r *RegisterSm1captctrlaType) GetEdgcntaen() RegisterSm1captctrlaFieldEdgcnta_enEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1captctrlaFieldEdgcntaenMask) != 0
}

// SetEdgcntaen Edge Counter A Enable
func (r *RegisterSm1captctrlaType) SetEdgcntaen(value RegisterSm1captctrlaFieldEdgcnta_enEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1captctrlaFieldEdgcntaenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1captctrlaFieldEdgcntaenMask)
	}
}

const (
	RegisterSm1captctrlaFieldCfawmShift = 8
	RegisterSm1captctrlaFieldCfawmMask  = 0x300
)

// GetCfawm Capture A FIFOs Water Mark
func (r *RegisterSm1captctrlaType) GetCfawm() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1captctrlaFieldCfawmMask) >> RegisterSm1captctrlaFieldCfawmShift)
}

// SetCfawm Capture A FIFOs Water Mark
func (r *RegisterSm1captctrlaType) SetCfawm(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1captctrlaFieldCfawmMask)|(uint16(value)<<RegisterSm1captctrlaFieldCfawmShift))
}

const (
	RegisterSm1captctrlaFieldCa0cntShift = 10
	RegisterSm1captctrlaFieldCa0cntMask  = 0x1c00
)

// GetCa0cnt Capture A0 FIFO Word Count
func (r *RegisterSm1captctrlaType) GetCa0cnt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1captctrlaFieldCa0cntMask) >> RegisterSm1captctrlaFieldCa0cntShift)
}

const (
	RegisterSm1captctrlaFieldCa1cntShift = 13
	RegisterSm1captctrlaFieldCa1cntMask  = 0xe000
)

// GetCa1cnt Capture A1 FIFO Word Count
func (r *RegisterSm1captctrlaType) GetCa1cnt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1captctrlaFieldCa1cntMask) >> RegisterSm1captctrlaFieldCa1cntShift)
}

// RegisterSm1captcompaType Capture Compare A Register
type RegisterSm1captcompaType uint16

func (r *RegisterSm1captcompaType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1captcompaType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1captcompaType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1captcompaType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1captcompaType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1captcompaFieldEdgcmpaShift = 0
	RegisterSm1captcompaFieldEdgcmpaMask  = 0xff
)

// GetEdgcmpa Edge Compare A
func (r *RegisterSm1captcompaType) GetEdgcmpa() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1captcompaFieldEdgcmpaMask) >> RegisterSm1captcompaFieldEdgcmpaShift)
}

// SetEdgcmpa Edge Compare A
func (r *RegisterSm1captcompaType) SetEdgcmpa(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1captcompaFieldEdgcmpaMask)|(uint16(value)<<RegisterSm1captcompaFieldEdgcmpaShift))
}

const (
	RegisterSm1captcompaFieldEdgcntaShift = 8
	RegisterSm1captcompaFieldEdgcntaMask  = 0xff00
)

// GetEdgcnta Edge Counter A
func (r *RegisterSm1captcompaType) GetEdgcnta() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1captcompaFieldEdgcntaMask) >> RegisterSm1captcompaFieldEdgcntaShift)
}

// RegisterSm1captctrlbType Capture Control B Register
type RegisterSm1captctrlbType uint16

func (r *RegisterSm1captctrlbType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1captctrlbType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1captctrlbType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1captctrlbType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1captctrlbType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm1captctrlbFieldArmbEnumType bool

const (
	// RegisterSm1captctrlbFieldArmbEnumArmb_0 Input capture operation is disabled.
	RegisterSm1captctrlbFieldArmbEnumArmb_0 RegisterSm1captctrlbFieldArmbEnumType = false

	// RegisterSm1captctrlbFieldArmbEnumArmb_1 Input capture operation as specified by CAPTCTRLB[EDGBx] is enabled.
	RegisterSm1captctrlbFieldArmbEnumArmb_1 RegisterSm1captctrlbFieldArmbEnumType = true

	RegisterSm1captctrlbFieldArmbShift = 0
	RegisterSm1captctrlbFieldArmbMask  = 0x1
)

// GetArmb Arm B
func (r *RegisterSm1captctrlbType) GetArmb() RegisterSm1captctrlbFieldArmbEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1captctrlbFieldArmbMask) != 0
}

// SetArmb Arm B
func (r *RegisterSm1captctrlbType) SetArmb(value RegisterSm1captctrlbFieldArmbEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1captctrlbFieldArmbMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1captctrlbFieldArmbMask)
	}
}

type RegisterSm1captctrlbFieldOneshotbEnumType bool

const (
	// RegisterSm1captctrlbFieldOneshotbEnumOneshotb_0 Free running mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after CAPTCTRLB[ARMB] is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and capture circuit 0 is re-armed. The process continues indefinitely.If only one of the capture circuits is enabled, then captures continue indefinitely on the enabled capture circuit.
	RegisterSm1captctrlbFieldOneshotbEnumOneshotb_0 RegisterSm1captctrlbFieldOneshotbEnumType = false

	// RegisterSm1captctrlbFieldOneshotbEnumOneshotb_1 One shot mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after CAPTCTRLB[ARMB] is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and CAPTCTRLB[ARMB] is cleared. No further captures will be performed until CAPTCTRLB[ARMB] is set again.If only one of the capture circuits is enabled, then a single capture will occur on the enabled capture circuit and CAPTCTRLB[ARMB] is then cleared.
	RegisterSm1captctrlbFieldOneshotbEnumOneshotb_1 RegisterSm1captctrlbFieldOneshotbEnumType = true

	RegisterSm1captctrlbFieldOneshotbShift = 1
	RegisterSm1captctrlbFieldOneshotbMask  = 0x2
)

// GetOneshotb One Shot Mode B
func (r *RegisterSm1captctrlbType) GetOneshotb() RegisterSm1captctrlbFieldOneshotbEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1captctrlbFieldOneshotbMask) != 0
}

// SetOneshotb One Shot Mode B
func (r *RegisterSm1captctrlbType) SetOneshotb(value RegisterSm1captctrlbFieldOneshotbEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1captctrlbFieldOneshotbMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1captctrlbFieldOneshotbMask)
	}
}

type RegisterSm1captctrlbFieldEdgb0EnumType uint8

const (
	// RegisterSm1captctrlbFieldEdgb0EnumEdgb0_0 Disabled
	RegisterSm1captctrlbFieldEdgb0EnumEdgb0_0 RegisterSm1captctrlbFieldEdgb0EnumType = 0x0

	// RegisterSm1captctrlbFieldEdgb0EnumEdgb0_1 Capture falling edges
	RegisterSm1captctrlbFieldEdgb0EnumEdgb0_1 RegisterSm1captctrlbFieldEdgb0EnumType = 0x1

	// RegisterSm1captctrlbFieldEdgb0EnumEdgb0_2 Capture rising edges
	RegisterSm1captctrlbFieldEdgb0EnumEdgb0_2 RegisterSm1captctrlbFieldEdgb0EnumType = 0x2

	// RegisterSm1captctrlbFieldEdgb0EnumEdgb0_3 Capture any edge
	RegisterSm1captctrlbFieldEdgb0EnumEdgb0_3 RegisterSm1captctrlbFieldEdgb0EnumType = 0x3

	RegisterSm1captctrlbFieldEdgb0Shift = 2
	RegisterSm1captctrlbFieldEdgb0Mask  = 0xc
)

// GetEdgb0 Edge B 0
func (r *RegisterSm1captctrlbType) GetEdgb0() RegisterSm1captctrlbFieldEdgb0EnumType {
	return RegisterSm1captctrlbFieldEdgb0EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm1captctrlbFieldEdgb0Mask) >> RegisterSm1captctrlbFieldEdgb0Shift)
}

// SetEdgb0 Edge B 0
func (r *RegisterSm1captctrlbType) SetEdgb0(value RegisterSm1captctrlbFieldEdgb0EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1captctrlbFieldEdgb0Mask)|(uint16(value)<<RegisterSm1captctrlbFieldEdgb0Shift))
}

type RegisterSm1captctrlbFieldEdgb1EnumType uint8

const (
	// RegisterSm1captctrlbFieldEdgb1EnumEdgb1_0 Disabled
	RegisterSm1captctrlbFieldEdgb1EnumEdgb1_0 RegisterSm1captctrlbFieldEdgb1EnumType = 0x0

	// RegisterSm1captctrlbFieldEdgb1EnumEdgb1_1 Capture falling edges
	RegisterSm1captctrlbFieldEdgb1EnumEdgb1_1 RegisterSm1captctrlbFieldEdgb1EnumType = 0x1

	// RegisterSm1captctrlbFieldEdgb1EnumEdgb1_2 Capture rising edges
	RegisterSm1captctrlbFieldEdgb1EnumEdgb1_2 RegisterSm1captctrlbFieldEdgb1EnumType = 0x2

	// RegisterSm1captctrlbFieldEdgb1EnumEdgb1_3 Capture any edge
	RegisterSm1captctrlbFieldEdgb1EnumEdgb1_3 RegisterSm1captctrlbFieldEdgb1EnumType = 0x3

	RegisterSm1captctrlbFieldEdgb1Shift = 4
	RegisterSm1captctrlbFieldEdgb1Mask  = 0x30
)

// GetEdgb1 Edge B 1
func (r *RegisterSm1captctrlbType) GetEdgb1() RegisterSm1captctrlbFieldEdgb1EnumType {
	return RegisterSm1captctrlbFieldEdgb1EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm1captctrlbFieldEdgb1Mask) >> RegisterSm1captctrlbFieldEdgb1Shift)
}

// SetEdgb1 Edge B 1
func (r *RegisterSm1captctrlbType) SetEdgb1(value RegisterSm1captctrlbFieldEdgb1EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1captctrlbFieldEdgb1Mask)|(uint16(value)<<RegisterSm1captctrlbFieldEdgb1Shift))
}

type RegisterSm1captctrlbFieldInp_selbEnumType bool

const (
	// RegisterSm1captctrlbFieldInpselbEnumInp_selb_0 Raw PWM_B input signal selected as source.
	RegisterSm1captctrlbFieldInpselbEnumInp_selb_0 RegisterSm1captctrlbFieldInp_selbEnumType = false

	// RegisterSm1captctrlbFieldInpselbEnumInp_selb_1 Output of edge counter/compare selected as source. Note that when this bitfield is set to 1, the internal edge counter is enabled and the rising and/or falling edges specified by the CAPTCTRLB[EDGB0] and CAPTCTRLB[EDGB1] fields are ignored. The software must still place a value other than 00 in either or both of the CAPTCTLRB[EDGB0] and/or CAPTCTRLB[EDGB1] fields in order to enable one or both of the capture registers.
	RegisterSm1captctrlbFieldInpselbEnumInp_selb_1 RegisterSm1captctrlbFieldInp_selbEnumType = true

	RegisterSm1captctrlbFieldInpselbShift = 6
	RegisterSm1captctrlbFieldInpselbMask  = 0x40
)

// GetInpselb Input Select B
func (r *RegisterSm1captctrlbType) GetInpselb() RegisterSm1captctrlbFieldInp_selbEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1captctrlbFieldInpselbMask) != 0
}

// SetInpselb Input Select B
func (r *RegisterSm1captctrlbType) SetInpselb(value RegisterSm1captctrlbFieldInp_selbEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1captctrlbFieldInpselbMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1captctrlbFieldInpselbMask)
	}
}

type RegisterSm1captctrlbFieldEdgcntb_enEnumType bool

const (
	// RegisterSm1captctrlbFieldEdgcntbenEnumEdgcntb_en_0 Edge counter disabled and held in reset
	RegisterSm1captctrlbFieldEdgcntbenEnumEdgcntb_en_0 RegisterSm1captctrlbFieldEdgcntb_enEnumType = false

	// RegisterSm1captctrlbFieldEdgcntbenEnumEdgcntb_en_1 Edge counter enabled
	RegisterSm1captctrlbFieldEdgcntbenEnumEdgcntb_en_1 RegisterSm1captctrlbFieldEdgcntb_enEnumType = true

	RegisterSm1captctrlbFieldEdgcntbenShift = 7
	RegisterSm1captctrlbFieldEdgcntbenMask  = 0x80
)

// GetEdgcntben Edge Counter B Enable
func (r *RegisterSm1captctrlbType) GetEdgcntben() RegisterSm1captctrlbFieldEdgcntb_enEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1captctrlbFieldEdgcntbenMask) != 0
}

// SetEdgcntben Edge Counter B Enable
func (r *RegisterSm1captctrlbType) SetEdgcntben(value RegisterSm1captctrlbFieldEdgcntb_enEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1captctrlbFieldEdgcntbenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1captctrlbFieldEdgcntbenMask)
	}
}

const (
	RegisterSm1captctrlbFieldCfbwmShift = 8
	RegisterSm1captctrlbFieldCfbwmMask  = 0x300
)

// GetCfbwm Capture B FIFOs Water Mark
func (r *RegisterSm1captctrlbType) GetCfbwm() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1captctrlbFieldCfbwmMask) >> RegisterSm1captctrlbFieldCfbwmShift)
}

// SetCfbwm Capture B FIFOs Water Mark
func (r *RegisterSm1captctrlbType) SetCfbwm(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1captctrlbFieldCfbwmMask)|(uint16(value)<<RegisterSm1captctrlbFieldCfbwmShift))
}

const (
	RegisterSm1captctrlbFieldCb0cntShift = 10
	RegisterSm1captctrlbFieldCb0cntMask  = 0x1c00
)

// GetCb0cnt Capture B0 FIFO Word Count
func (r *RegisterSm1captctrlbType) GetCb0cnt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1captctrlbFieldCb0cntMask) >> RegisterSm1captctrlbFieldCb0cntShift)
}

const (
	RegisterSm1captctrlbFieldCb1cntShift = 13
	RegisterSm1captctrlbFieldCb1cntMask  = 0xe000
)

// GetCb1cnt Capture B1 FIFO Word Count
func (r *RegisterSm1captctrlbType) GetCb1cnt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1captctrlbFieldCb1cntMask) >> RegisterSm1captctrlbFieldCb1cntShift)
}

// RegisterSm1captcompbType Capture Compare B Register
type RegisterSm1captcompbType uint16

func (r *RegisterSm1captcompbType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1captcompbType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1captcompbType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1captcompbType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1captcompbType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1captcompbFieldEdgcmpbShift = 0
	RegisterSm1captcompbFieldEdgcmpbMask  = 0xff
)

// GetEdgcmpb Edge Compare B
func (r *RegisterSm1captcompbType) GetEdgcmpb() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1captcompbFieldEdgcmpbMask) >> RegisterSm1captcompbFieldEdgcmpbShift)
}

// SetEdgcmpb Edge Compare B
func (r *RegisterSm1captcompbType) SetEdgcmpb(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1captcompbFieldEdgcmpbMask)|(uint16(value)<<RegisterSm1captcompbFieldEdgcmpbShift))
}

const (
	RegisterSm1captcompbFieldEdgcntbShift = 8
	RegisterSm1captcompbFieldEdgcntbMask  = 0xff00
)

// GetEdgcntb Edge Counter B
func (r *RegisterSm1captcompbType) GetEdgcntb() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1captcompbFieldEdgcntbMask) >> RegisterSm1captcompbFieldEdgcntbShift)
}

// RegisterSm1captctrlxType Capture Control X Register
type RegisterSm1captctrlxType uint16

func (r *RegisterSm1captctrlxType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1captctrlxType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1captctrlxType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1captctrlxType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1captctrlxType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm1captctrlxFieldArmxEnumType bool

const (
	// RegisterSm1captctrlxFieldArmxEnumArmx_0 Input capture operation is disabled.
	RegisterSm1captctrlxFieldArmxEnumArmx_0 RegisterSm1captctrlxFieldArmxEnumType = false

	// RegisterSm1captctrlxFieldArmxEnumArmx_1 Input capture operation as specified by CAPTCTRLX[EDGXx] is enabled.
	RegisterSm1captctrlxFieldArmxEnumArmx_1 RegisterSm1captctrlxFieldArmxEnumType = true

	RegisterSm1captctrlxFieldArmxShift = 0
	RegisterSm1captctrlxFieldArmxMask  = 0x1
)

// GetArmx Arm X
func (r *RegisterSm1captctrlxType) GetArmx() RegisterSm1captctrlxFieldArmxEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1captctrlxFieldArmxMask) != 0
}

// SetArmx Arm X
func (r *RegisterSm1captctrlxType) SetArmx(value RegisterSm1captctrlxFieldArmxEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1captctrlxFieldArmxMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1captctrlxFieldArmxMask)
	}
}

type RegisterSm1captctrlxFieldOneshotxEnumType bool

const (
	// RegisterSm1captctrlxFieldOneshotxEnumOneshotx_0 Free running mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after the ARMX bit is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and capture circuit 0 is re-armed. The process continues indefinitely.If only one of the capture circuits is enabled, then captures continue indefinitely on the enabled capture circuit.
	RegisterSm1captctrlxFieldOneshotxEnumOneshotx_0 RegisterSm1captctrlxFieldOneshotxEnumType = false

	// RegisterSm1captctrlxFieldOneshotxEnumOneshotx_1 One shot mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after the ARMX bit is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and the ARMX bit is cleared. No further captures will be performed until the ARMX bit is set again.If only one of the capture circuits is enabled, then a single capture will occur on the enabled capture circuit and the ARMX bit is then cleared.
	RegisterSm1captctrlxFieldOneshotxEnumOneshotx_1 RegisterSm1captctrlxFieldOneshotxEnumType = true

	RegisterSm1captctrlxFieldOneshotxShift = 1
	RegisterSm1captctrlxFieldOneshotxMask  = 0x2
)

// GetOneshotx One Shot Mode Aux
func (r *RegisterSm1captctrlxType) GetOneshotx() RegisterSm1captctrlxFieldOneshotxEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1captctrlxFieldOneshotxMask) != 0
}

// SetOneshotx One Shot Mode Aux
func (r *RegisterSm1captctrlxType) SetOneshotx(value RegisterSm1captctrlxFieldOneshotxEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1captctrlxFieldOneshotxMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1captctrlxFieldOneshotxMask)
	}
}

type RegisterSm1captctrlxFieldEdgx0EnumType uint8

const (
	// RegisterSm1captctrlxFieldEdgx0EnumEdgx0_0 Disabled
	RegisterSm1captctrlxFieldEdgx0EnumEdgx0_0 RegisterSm1captctrlxFieldEdgx0EnumType = 0x0

	// RegisterSm1captctrlxFieldEdgx0EnumEdgx0_1 Capture falling edges
	RegisterSm1captctrlxFieldEdgx0EnumEdgx0_1 RegisterSm1captctrlxFieldEdgx0EnumType = 0x1

	// RegisterSm1captctrlxFieldEdgx0EnumEdgx0_2 Capture rising edges
	RegisterSm1captctrlxFieldEdgx0EnumEdgx0_2 RegisterSm1captctrlxFieldEdgx0EnumType = 0x2

	// RegisterSm1captctrlxFieldEdgx0EnumEdgx0_3 Capture any edge
	RegisterSm1captctrlxFieldEdgx0EnumEdgx0_3 RegisterSm1captctrlxFieldEdgx0EnumType = 0x3

	RegisterSm1captctrlxFieldEdgx0Shift = 2
	RegisterSm1captctrlxFieldEdgx0Mask  = 0xc
)

// GetEdgx0 Edge X 0
func (r *RegisterSm1captctrlxType) GetEdgx0() RegisterSm1captctrlxFieldEdgx0EnumType {
	return RegisterSm1captctrlxFieldEdgx0EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm1captctrlxFieldEdgx0Mask) >> RegisterSm1captctrlxFieldEdgx0Shift)
}

// SetEdgx0 Edge X 0
func (r *RegisterSm1captctrlxType) SetEdgx0(value RegisterSm1captctrlxFieldEdgx0EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1captctrlxFieldEdgx0Mask)|(uint16(value)<<RegisterSm1captctrlxFieldEdgx0Shift))
}

type RegisterSm1captctrlxFieldEdgx1EnumType uint8

const (
	// RegisterSm1captctrlxFieldEdgx1EnumEdgx1_0 Disabled
	RegisterSm1captctrlxFieldEdgx1EnumEdgx1_0 RegisterSm1captctrlxFieldEdgx1EnumType = 0x0

	// RegisterSm1captctrlxFieldEdgx1EnumEdgx1_1 Capture falling edges
	RegisterSm1captctrlxFieldEdgx1EnumEdgx1_1 RegisterSm1captctrlxFieldEdgx1EnumType = 0x1

	// RegisterSm1captctrlxFieldEdgx1EnumEdgx1_2 Capture rising edges
	RegisterSm1captctrlxFieldEdgx1EnumEdgx1_2 RegisterSm1captctrlxFieldEdgx1EnumType = 0x2

	// RegisterSm1captctrlxFieldEdgx1EnumEdgx1_3 Capture any edge
	RegisterSm1captctrlxFieldEdgx1EnumEdgx1_3 RegisterSm1captctrlxFieldEdgx1EnumType = 0x3

	RegisterSm1captctrlxFieldEdgx1Shift = 4
	RegisterSm1captctrlxFieldEdgx1Mask  = 0x30
)

// GetEdgx1 Edge X 1
func (r *RegisterSm1captctrlxType) GetEdgx1() RegisterSm1captctrlxFieldEdgx1EnumType {
	return RegisterSm1captctrlxFieldEdgx1EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm1captctrlxFieldEdgx1Mask) >> RegisterSm1captctrlxFieldEdgx1Shift)
}

// SetEdgx1 Edge X 1
func (r *RegisterSm1captctrlxType) SetEdgx1(value RegisterSm1captctrlxFieldEdgx1EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1captctrlxFieldEdgx1Mask)|(uint16(value)<<RegisterSm1captctrlxFieldEdgx1Shift))
}

type RegisterSm1captctrlxFieldInp_selxEnumType bool

const (
	// RegisterSm1captctrlxFieldInpselxEnumInp_selx_0 Raw PWM_X input signal selected as source.
	RegisterSm1captctrlxFieldInpselxEnumInp_selx_0 RegisterSm1captctrlxFieldInp_selxEnumType = false

	// RegisterSm1captctrlxFieldInpselxEnumInp_selx_1 Output of edge counter/compare selected as source. Note that when this bitfield is set to 1, the internal edge counter is enabled and the rising and/or falling edges specified by the CAPTCTRLX[EDGX0] and CAPTCTRLX[EDGX1] fields are ignored. The software must still place a value other than 00 in either or both of the CAPTCTLRX[EDGX0] and/or CAPTCTRLX[EDGX1] fields in order to enable one or both of the capture registers.
	RegisterSm1captctrlxFieldInpselxEnumInp_selx_1 RegisterSm1captctrlxFieldInp_selxEnumType = true

	RegisterSm1captctrlxFieldInpselxShift = 6
	RegisterSm1captctrlxFieldInpselxMask  = 0x40
)

// GetInpselx Input Select X
func (r *RegisterSm1captctrlxType) GetInpselx() RegisterSm1captctrlxFieldInp_selxEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1captctrlxFieldInpselxMask) != 0
}

// SetInpselx Input Select X
func (r *RegisterSm1captctrlxType) SetInpselx(value RegisterSm1captctrlxFieldInp_selxEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1captctrlxFieldInpselxMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1captctrlxFieldInpselxMask)
	}
}

type RegisterSm1captctrlxFieldEdgcntx_enEnumType bool

const (
	// RegisterSm1captctrlxFieldEdgcntxenEnumEdgcntx_en_0 Edge counter disabled and held in reset
	RegisterSm1captctrlxFieldEdgcntxenEnumEdgcntx_en_0 RegisterSm1captctrlxFieldEdgcntx_enEnumType = false

	// RegisterSm1captctrlxFieldEdgcntxenEnumEdgcntx_en_1 Edge counter enabled
	RegisterSm1captctrlxFieldEdgcntxenEnumEdgcntx_en_1 RegisterSm1captctrlxFieldEdgcntx_enEnumType = true

	RegisterSm1captctrlxFieldEdgcntxenShift = 7
	RegisterSm1captctrlxFieldEdgcntxenMask  = 0x80
)

// GetEdgcntxen Edge Counter X Enable
func (r *RegisterSm1captctrlxType) GetEdgcntxen() RegisterSm1captctrlxFieldEdgcntx_enEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm1captctrlxFieldEdgcntxenMask) != 0
}

// SetEdgcntxen Edge Counter X Enable
func (r *RegisterSm1captctrlxType) SetEdgcntxen(value RegisterSm1captctrlxFieldEdgcntx_enEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm1captctrlxFieldEdgcntxenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm1captctrlxFieldEdgcntxenMask)
	}
}

const (
	RegisterSm1captctrlxFieldCfxwmShift = 8
	RegisterSm1captctrlxFieldCfxwmMask  = 0x300
)

// GetCfxwm Capture X FIFOs Water Mark
func (r *RegisterSm1captctrlxType) GetCfxwm() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1captctrlxFieldCfxwmMask) >> RegisterSm1captctrlxFieldCfxwmShift)
}

// SetCfxwm Capture X FIFOs Water Mark
func (r *RegisterSm1captctrlxType) SetCfxwm(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1captctrlxFieldCfxwmMask)|(uint16(value)<<RegisterSm1captctrlxFieldCfxwmShift))
}

const (
	RegisterSm1captctrlxFieldCx0cntShift = 10
	RegisterSm1captctrlxFieldCx0cntMask  = 0x1c00
)

// GetCx0cnt Capture X0 FIFO Word Count
func (r *RegisterSm1captctrlxType) GetCx0cnt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1captctrlxFieldCx0cntMask) >> RegisterSm1captctrlxFieldCx0cntShift)
}

const (
	RegisterSm1captctrlxFieldCx1cntShift = 13
	RegisterSm1captctrlxFieldCx1cntMask  = 0xe000
)

// GetCx1cnt Capture X1 FIFO Word Count
func (r *RegisterSm1captctrlxType) GetCx1cnt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1captctrlxFieldCx1cntMask) >> RegisterSm1captctrlxFieldCx1cntShift)
}

// RegisterSm1captcompxType Capture Compare X Register
type RegisterSm1captcompxType uint16

func (r *RegisterSm1captcompxType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1captcompxType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1captcompxType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1captcompxType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1captcompxType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1captcompxFieldEdgcmpxShift = 0
	RegisterSm1captcompxFieldEdgcmpxMask  = 0xff
)

// GetEdgcmpx Edge Compare X
func (r *RegisterSm1captcompxType) GetEdgcmpx() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1captcompxFieldEdgcmpxMask) >> RegisterSm1captcompxFieldEdgcmpxShift)
}

// SetEdgcmpx Edge Compare X
func (r *RegisterSm1captcompxType) SetEdgcmpx(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm1captcompxFieldEdgcmpxMask)|(uint16(value)<<RegisterSm1captcompxFieldEdgcmpxShift))
}

const (
	RegisterSm1captcompxFieldEdgcntxShift = 8
	RegisterSm1captcompxFieldEdgcntxMask  = 0xff00
)

// GetEdgcntx Edge Counter X
func (r *RegisterSm1captcompxType) GetEdgcntx() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1captcompxFieldEdgcntxMask) >> RegisterSm1captcompxFieldEdgcntxShift)
}

// RegisterSm1cval0Type Capture Value 0 Register
type RegisterSm1cval0Type uint16

func (r *RegisterSm1cval0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1cval0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1cval0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1cval0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1cval0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1cval0FieldCaptval0Shift = 0
	RegisterSm1cval0FieldCaptval0Mask  = 0xffff
)

// GetCaptval0 CAPTVAL0
func (r *RegisterSm1cval0Type) GetCaptval0() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm1cval0FieldCaptval0Mask) >> RegisterSm1cval0FieldCaptval0Shift)
}

// RegisterSm1cval0cycType Capture Value 0 Cycle Register
type RegisterSm1cval0cycType uint16

func (r *RegisterSm1cval0cycType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1cval0cycType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1cval0cycType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1cval0cycType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1cval0cycType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1cval0cycFieldCval0cycShift = 0
	RegisterSm1cval0cycFieldCval0cycMask  = 0xf
)

// GetCval0cyc CVAL0CYC
func (r *RegisterSm1cval0cycType) GetCval0cyc() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1cval0cycFieldCval0cycMask) >> RegisterSm1cval0cycFieldCval0cycShift)
}

// RegisterSm1cval1Type Capture Value 1 Register
type RegisterSm1cval1Type uint16

func (r *RegisterSm1cval1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1cval1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1cval1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1cval1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1cval1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1cval1FieldCaptval1Shift = 0
	RegisterSm1cval1FieldCaptval1Mask  = 0xffff
)

// GetCaptval1 CAPTVAL1
func (r *RegisterSm1cval1Type) GetCaptval1() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm1cval1FieldCaptval1Mask) >> RegisterSm1cval1FieldCaptval1Shift)
}

// RegisterSm1cval1cycType Capture Value 1 Cycle Register
type RegisterSm1cval1cycType uint16

func (r *RegisterSm1cval1cycType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1cval1cycType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1cval1cycType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1cval1cycType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1cval1cycType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1cval1cycFieldCval1cycShift = 0
	RegisterSm1cval1cycFieldCval1cycMask  = 0xf
)

// GetCval1cyc CVAL1CYC
func (r *RegisterSm1cval1cycType) GetCval1cyc() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1cval1cycFieldCval1cycMask) >> RegisterSm1cval1cycFieldCval1cycShift)
}

// RegisterSm1cval2Type Capture Value 2 Register
type RegisterSm1cval2Type uint16

func (r *RegisterSm1cval2Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1cval2Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1cval2Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1cval2Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1cval2Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1cval2FieldCaptval2Shift = 0
	RegisterSm1cval2FieldCaptval2Mask  = 0xffff
)

// GetCaptval2 CAPTVAL2
func (r *RegisterSm1cval2Type) GetCaptval2() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm1cval2FieldCaptval2Mask) >> RegisterSm1cval2FieldCaptval2Shift)
}

// RegisterSm1cval2cycType Capture Value 2 Cycle Register
type RegisterSm1cval2cycType uint16

func (r *RegisterSm1cval2cycType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1cval2cycType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1cval2cycType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1cval2cycType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1cval2cycType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1cval2cycFieldCval2cycShift = 0
	RegisterSm1cval2cycFieldCval2cycMask  = 0xf
)

// GetCval2cyc CVAL2CYC
func (r *RegisterSm1cval2cycType) GetCval2cyc() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1cval2cycFieldCval2cycMask) >> RegisterSm1cval2cycFieldCval2cycShift)
}

// RegisterSm1cval3Type Capture Value 3 Register
type RegisterSm1cval3Type uint16

func (r *RegisterSm1cval3Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1cval3Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1cval3Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1cval3Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1cval3Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1cval3FieldCaptval3Shift = 0
	RegisterSm1cval3FieldCaptval3Mask  = 0xffff
)

// GetCaptval3 CAPTVAL3
func (r *RegisterSm1cval3Type) GetCaptval3() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm1cval3FieldCaptval3Mask) >> RegisterSm1cval3FieldCaptval3Shift)
}

// RegisterSm1cval3cycType Capture Value 3 Cycle Register
type RegisterSm1cval3cycType uint16

func (r *RegisterSm1cval3cycType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1cval3cycType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1cval3cycType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1cval3cycType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1cval3cycType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1cval3cycFieldCval3cycShift = 0
	RegisterSm1cval3cycFieldCval3cycMask  = 0xf
)

// GetCval3cyc CVAL3CYC
func (r *RegisterSm1cval3cycType) GetCval3cyc() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1cval3cycFieldCval3cycMask) >> RegisterSm1cval3cycFieldCval3cycShift)
}

// RegisterSm1cval4Type Capture Value 4 Register
type RegisterSm1cval4Type uint16

func (r *RegisterSm1cval4Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1cval4Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1cval4Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1cval4Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1cval4Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1cval4FieldCaptval4Shift = 0
	RegisterSm1cval4FieldCaptval4Mask  = 0xffff
)

// GetCaptval4 CAPTVAL4
func (r *RegisterSm1cval4Type) GetCaptval4() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm1cval4FieldCaptval4Mask) >> RegisterSm1cval4FieldCaptval4Shift)
}

// RegisterSm1cval4cycType Capture Value 4 Cycle Register
type RegisterSm1cval4cycType uint16

func (r *RegisterSm1cval4cycType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1cval4cycType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1cval4cycType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1cval4cycType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1cval4cycType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1cval4cycFieldCval4cycShift = 0
	RegisterSm1cval4cycFieldCval4cycMask  = 0xf
)

// GetCval4cyc CVAL4CYC
func (r *RegisterSm1cval4cycType) GetCval4cyc() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1cval4cycFieldCval4cycMask) >> RegisterSm1cval4cycFieldCval4cycShift)
}

// RegisterSm1cval5Type Capture Value 5 Register
type RegisterSm1cval5Type uint16

func (r *RegisterSm1cval5Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1cval5Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1cval5Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1cval5Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1cval5Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1cval5FieldCaptval5Shift = 0
	RegisterSm1cval5FieldCaptval5Mask  = 0xffff
)

// GetCaptval5 CAPTVAL5
func (r *RegisterSm1cval5Type) GetCaptval5() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm1cval5FieldCaptval5Mask) >> RegisterSm1cval5FieldCaptval5Shift)
}

// RegisterSm1cval5cycType Capture Value 5 Cycle Register
type RegisterSm1cval5cycType uint16

func (r *RegisterSm1cval5cycType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm1cval5cycType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm1cval5cycType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm1cval5cycType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm1cval5cycType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm1cval5cycFieldCval5cycShift = 0
	RegisterSm1cval5cycFieldCval5cycMask  = 0xf
)

// GetCval5cyc CVAL5CYC
func (r *RegisterSm1cval5cycType) GetCval5cyc() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm1cval5cycFieldCval5cycMask) >> RegisterSm1cval5cycFieldCval5cycShift)
}

// RegisterSm2cntType Counter Register
type RegisterSm2cntType uint16

func (r *RegisterSm2cntType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2cntType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2cntType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2cntType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2cntType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2cntFieldCntShift = 0
	RegisterSm2cntFieldCntMask  = 0xffff
)

// GetCnt Counter Register Bits
func (r *RegisterSm2cntType) GetCnt() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm2cntFieldCntMask) >> RegisterSm2cntFieldCntShift)
}

// RegisterSm2initType Initial Count Register
type RegisterSm2initType uint16

func (r *RegisterSm2initType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2initType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2initType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2initType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2initType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2initFieldInitShift = 0
	RegisterSm2initFieldInitMask  = 0xffff
)

// GetInit Initial Count Register Bits
func (r *RegisterSm2initType) GetInit() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm2initFieldInitMask) >> RegisterSm2initFieldInitShift)
}

// SetInit Initial Count Register Bits
func (r *RegisterSm2initType) SetInit(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2initFieldInitMask)|(uint16(value)<<RegisterSm2initFieldInitShift))
}

// RegisterSm2ctrl2Type Control 2 Register
type RegisterSm2ctrl2Type uint16

func (r *RegisterSm2ctrl2Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2ctrl2Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2ctrl2Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2ctrl2Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2ctrl2Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm2ctrl2FieldClk_selEnumType uint8

const (
	// RegisterSm2ctrl2FieldClkselEnumClk_sel_0 The IPBus clock is used as the clock for the local prescaler and counter.
	RegisterSm2ctrl2FieldClkselEnumClk_sel_0 RegisterSm2ctrl2FieldClk_selEnumType = 0x0

	// RegisterSm2ctrl2FieldClkselEnumClk_sel_1 EXT_CLK is used as the clock for the local prescaler and counter.
	RegisterSm2ctrl2FieldClkselEnumClk_sel_1 RegisterSm2ctrl2FieldClk_selEnumType = 0x1

	// RegisterSm2ctrl2FieldClkselEnumClk_sel_2 Submodule 0's clock (AUX_CLK) is used as the source clock for the local prescaler and counter. This setting should not be used in submodule 0 as it will force the clock to logic 0.
	RegisterSm2ctrl2FieldClkselEnumClk_sel_2 RegisterSm2ctrl2FieldClk_selEnumType = 0x2

	RegisterSm2ctrl2FieldClkselShift = 0
	RegisterSm2ctrl2FieldClkselMask  = 0x3
)

// GetClksel Clock Source Select
func (r *RegisterSm2ctrl2Type) GetClksel() RegisterSm2ctrl2FieldClk_selEnumType {
	return RegisterSm2ctrl2FieldClk_selEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm2ctrl2FieldClkselMask) >> RegisterSm2ctrl2FieldClkselShift)
}

// SetClksel Clock Source Select
func (r *RegisterSm2ctrl2Type) SetClksel(value RegisterSm2ctrl2FieldClk_selEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2ctrl2FieldClkselMask)|(uint16(value)<<RegisterSm2ctrl2FieldClkselShift))
}

type RegisterSm2ctrl2FieldReload_selEnumType bool

const (
	// RegisterSm2ctrl2FieldReloadselEnumReload_sel_0 The local RELOAD signal is used to reload registers.
	RegisterSm2ctrl2FieldReloadselEnumReload_sel_0 RegisterSm2ctrl2FieldReload_selEnumType = false

	// RegisterSm2ctrl2FieldReloadselEnumReload_sel_1 The master RELOAD signal (from submodule 0) is used to reload registers. This setting should not be used in submodule 0 as it will force the RELOAD signal to logic 0.
	RegisterSm2ctrl2FieldReloadselEnumReload_sel_1 RegisterSm2ctrl2FieldReload_selEnumType = true

	RegisterSm2ctrl2FieldReloadselShift = 2
	RegisterSm2ctrl2FieldReloadselMask  = 0x4
)

// GetReloadsel Reload Source Select
func (r *RegisterSm2ctrl2Type) GetReloadsel() RegisterSm2ctrl2FieldReload_selEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2ctrl2FieldReloadselMask) != 0
}

// SetReloadsel Reload Source Select
func (r *RegisterSm2ctrl2Type) SetReloadsel(value RegisterSm2ctrl2FieldReload_selEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2ctrl2FieldReloadselMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2ctrl2FieldReloadselMask)
	}
}

type RegisterSm2ctrl2FieldForce_selEnumType uint8

const (
	// RegisterSm2ctrl2FieldForceselEnumForce_sel_0 The local force signal, CTRL2[FORCE], from this submodule is used to force updates.
	RegisterSm2ctrl2FieldForceselEnumForce_sel_0 RegisterSm2ctrl2FieldForce_selEnumType = 0x0

	// RegisterSm2ctrl2FieldForceselEnumForce_sel_1 The master force signal from submodule 0 is used to force updates. This setting should not be used in submodule 0 as it will hold the FORCE OUTPUT signal to logic 0.
	RegisterSm2ctrl2FieldForceselEnumForce_sel_1 RegisterSm2ctrl2FieldForce_selEnumType = 0x1

	// RegisterSm2ctrl2FieldForceselEnumForce_sel_2 The local reload signal from this submodule is used to force updates without regard to the state of LDOK.
	RegisterSm2ctrl2FieldForceselEnumForce_sel_2 RegisterSm2ctrl2FieldForce_selEnumType = 0x2

	// RegisterSm2ctrl2FieldForceselEnumForce_sel_3 The master reload signal from submodule0 is used to force updates if LDOK is set. This setting should not be used in submodule0 as it will hold the FORCE OUTPUT signal to logic 0.
	RegisterSm2ctrl2FieldForceselEnumForce_sel_3 RegisterSm2ctrl2FieldForce_selEnumType = 0x3

	// RegisterSm2ctrl2FieldForceselEnumForce_sel_4 The local sync signal from this submodule is used to force updates.
	RegisterSm2ctrl2FieldForceselEnumForce_sel_4 RegisterSm2ctrl2FieldForce_selEnumType = 0x4

	// RegisterSm2ctrl2FieldForceselEnumForce_sel_5 The master sync signal from submodule0 is used to force updates. This setting should not be used in submodule0 as it will hold the FORCE OUTPUT signal to logic 0.
	RegisterSm2ctrl2FieldForceselEnumForce_sel_5 RegisterSm2ctrl2FieldForce_selEnumType = 0x5

	// RegisterSm2ctrl2FieldForceselEnumForce_sel_6 The external force signal, EXT_FORCE, from outside the PWM module causes updates.
	RegisterSm2ctrl2FieldForceselEnumForce_sel_6 RegisterSm2ctrl2FieldForce_selEnumType = 0x6

	// RegisterSm2ctrl2FieldForceselEnumForce_sel_7 The external sync signal, EXT_SYNC, from outside the PWM module causes updates.
	RegisterSm2ctrl2FieldForceselEnumForce_sel_7 RegisterSm2ctrl2FieldForce_selEnumType = 0x7

	RegisterSm2ctrl2FieldForceselShift = 3
	RegisterSm2ctrl2FieldForceselMask  = 0x38
)

// GetForcesel This read/write bit determines the source of the FORCE OUTPUT signal for this submodule.
func (r *RegisterSm2ctrl2Type) GetForcesel() RegisterSm2ctrl2FieldForce_selEnumType {
	return RegisterSm2ctrl2FieldForce_selEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm2ctrl2FieldForceselMask) >> RegisterSm2ctrl2FieldForceselShift)
}

// SetForcesel This read/write bit determines the source of the FORCE OUTPUT signal for this submodule.
func (r *RegisterSm2ctrl2Type) SetForcesel(value RegisterSm2ctrl2FieldForce_selEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2ctrl2FieldForceselMask)|(uint16(value)<<RegisterSm2ctrl2FieldForceselShift))
}

const (
	RegisterSm2ctrl2FieldForceShift = 6
	RegisterSm2ctrl2FieldForceMask  = 0x40
)

// GetForce Force Initialization
func (r *RegisterSm2ctrl2Type) GetForce() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2ctrl2FieldForceMask) != 0
}

// SetForce Force Initialization
func (r *RegisterSm2ctrl2Type) SetForce(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2ctrl2FieldForceMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2ctrl2FieldForceMask)
	}
}

type RegisterSm2ctrl2FieldFrcenEnumType bool

const (
	// RegisterSm2ctrl2FieldFrcenEnumFrcen_0 Initialization from a FORCE_OUT is disabled.
	RegisterSm2ctrl2FieldFrcenEnumFrcen_0 RegisterSm2ctrl2FieldFrcenEnumType = false

	// RegisterSm2ctrl2FieldFrcenEnumFrcen_1 Initialization from a FORCE_OUT is enabled.
	RegisterSm2ctrl2FieldFrcenEnumFrcen_1 RegisterSm2ctrl2FieldFrcenEnumType = true

	RegisterSm2ctrl2FieldFrcenShift = 7
	RegisterSm2ctrl2FieldFrcenMask  = 0x80
)

// GetFrcen FRCEN
func (r *RegisterSm2ctrl2Type) GetFrcen() RegisterSm2ctrl2FieldFrcenEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2ctrl2FieldFrcenMask) != 0
}

// SetFrcen FRCEN
func (r *RegisterSm2ctrl2Type) SetFrcen(value RegisterSm2ctrl2FieldFrcenEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2ctrl2FieldFrcenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2ctrl2FieldFrcenMask)
	}
}

type RegisterSm2ctrl2FieldInit_selEnumType uint8

const (
	// RegisterSm2ctrl2FieldInitselEnumInit_sel_0 Local sync (PWM_X) causes initialization.
	RegisterSm2ctrl2FieldInitselEnumInit_sel_0 RegisterSm2ctrl2FieldInit_selEnumType = 0x0

	// RegisterSm2ctrl2FieldInitselEnumInit_sel_1 Master reload from submodule 0 causes initialization. This setting should not be used in submodule 0 as it will force the INIT signal to logic 0. The submodule counter will only reinitialize when a master reload occurs.
	RegisterSm2ctrl2FieldInitselEnumInit_sel_1 RegisterSm2ctrl2FieldInit_selEnumType = 0x1

	// RegisterSm2ctrl2FieldInitselEnumInit_sel_2 Master sync from submodule 0 causes initialization. This setting should not be used in submodule 0 as it will force the INIT signal to logic 0.
	RegisterSm2ctrl2FieldInitselEnumInit_sel_2 RegisterSm2ctrl2FieldInit_selEnumType = 0x2

	// RegisterSm2ctrl2FieldInitselEnumInit_sel_3 EXT_SYNC causes initialization.
	RegisterSm2ctrl2FieldInitselEnumInit_sel_3 RegisterSm2ctrl2FieldInit_selEnumType = 0x3

	RegisterSm2ctrl2FieldInitselShift = 8
	RegisterSm2ctrl2FieldInitselMask  = 0x300
)

// GetInitsel Initialization Control Select
func (r *RegisterSm2ctrl2Type) GetInitsel() RegisterSm2ctrl2FieldInit_selEnumType {
	return RegisterSm2ctrl2FieldInit_selEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm2ctrl2FieldInitselMask) >> RegisterSm2ctrl2FieldInitselShift)
}

// SetInitsel Initialization Control Select
func (r *RegisterSm2ctrl2Type) SetInitsel(value RegisterSm2ctrl2FieldInit_selEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2ctrl2FieldInitselMask)|(uint16(value)<<RegisterSm2ctrl2FieldInitselShift))
}

const (
	RegisterSm2ctrl2FieldPwmxinitShift = 10
	RegisterSm2ctrl2FieldPwmxinitMask  = 0x400
)

// GetPwmxinit PWM_X Initial Value
func (r *RegisterSm2ctrl2Type) GetPwmxinit() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2ctrl2FieldPwmxinitMask) != 0
}

// SetPwmxinit PWM_X Initial Value
func (r *RegisterSm2ctrl2Type) SetPwmxinit(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2ctrl2FieldPwmxinitMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2ctrl2FieldPwmxinitMask)
	}
}

const (
	RegisterSm2ctrl2FieldPwm45initShift = 11
	RegisterSm2ctrl2FieldPwm45initMask  = 0x800
)

// GetPwm45init PWM45 Initial Value
func (r *RegisterSm2ctrl2Type) GetPwm45init() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2ctrl2FieldPwm45initMask) != 0
}

// SetPwm45init PWM45 Initial Value
func (r *RegisterSm2ctrl2Type) SetPwm45init(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2ctrl2FieldPwm45initMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2ctrl2FieldPwm45initMask)
	}
}

const (
	RegisterSm2ctrl2FieldPwm23initShift = 12
	RegisterSm2ctrl2FieldPwm23initMask  = 0x1000
)

// GetPwm23init PWM23 Initial Value
func (r *RegisterSm2ctrl2Type) GetPwm23init() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2ctrl2FieldPwm23initMask) != 0
}

// SetPwm23init PWM23 Initial Value
func (r *RegisterSm2ctrl2Type) SetPwm23init(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2ctrl2FieldPwm23initMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2ctrl2FieldPwm23initMask)
	}
}

type RegisterSm2ctrl2FieldIndepEnumType bool

const (
	// RegisterSm2ctrl2FieldIndepEnumIndep_0 PWM_A and PWM_B form a complementary PWM pair.
	RegisterSm2ctrl2FieldIndepEnumIndep_0 RegisterSm2ctrl2FieldIndepEnumType = false

	// RegisterSm2ctrl2FieldIndepEnumIndep_1 PWM_A and PWM_B outputs are independent PWMs.
	RegisterSm2ctrl2FieldIndepEnumIndep_1 RegisterSm2ctrl2FieldIndepEnumType = true

	RegisterSm2ctrl2FieldIndepShift = 13
	RegisterSm2ctrl2FieldIndepMask  = 0x2000
)

// GetIndep Independent or Complementary Pair Operation
func (r *RegisterSm2ctrl2Type) GetIndep() RegisterSm2ctrl2FieldIndepEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2ctrl2FieldIndepMask) != 0
}

// SetIndep Independent or Complementary Pair Operation
func (r *RegisterSm2ctrl2Type) SetIndep(value RegisterSm2ctrl2FieldIndepEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2ctrl2FieldIndepMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2ctrl2FieldIndepMask)
	}
}

const (
	RegisterSm2ctrl2FieldWaitenShift = 14
	RegisterSm2ctrl2FieldWaitenMask  = 0x4000
)

// GetWaiten WAIT Enable
func (r *RegisterSm2ctrl2Type) GetWaiten() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2ctrl2FieldWaitenMask) != 0
}

// SetWaiten WAIT Enable
func (r *RegisterSm2ctrl2Type) SetWaiten(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2ctrl2FieldWaitenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2ctrl2FieldWaitenMask)
	}
}

const (
	RegisterSm2ctrl2FieldDbgenShift = 15
	RegisterSm2ctrl2FieldDbgenMask  = 0x8000
)

// GetDbgen Debug Enable
func (r *RegisterSm2ctrl2Type) GetDbgen() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2ctrl2FieldDbgenMask) != 0
}

// SetDbgen Debug Enable
func (r *RegisterSm2ctrl2Type) SetDbgen(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2ctrl2FieldDbgenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2ctrl2FieldDbgenMask)
	}
}

// RegisterSm2ctrlType Control Register
type RegisterSm2ctrlType uint16

func (r *RegisterSm2ctrlType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2ctrlType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2ctrlType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2ctrlType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2ctrlType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm2ctrlFieldDblenEnumType bool

const (
	// RegisterSm2ctrlFieldDblenEnumDblen_0 Double switching disabled.
	RegisterSm2ctrlFieldDblenEnumDblen_0 RegisterSm2ctrlFieldDblenEnumType = false

	// RegisterSm2ctrlFieldDblenEnumDblen_1 Double switching enabled.
	RegisterSm2ctrlFieldDblenEnumDblen_1 RegisterSm2ctrlFieldDblenEnumType = true

	RegisterSm2ctrlFieldDblenShift = 0
	RegisterSm2ctrlFieldDblenMask  = 0x1
)

// GetDblen Double Switching Enable
func (r *RegisterSm2ctrlType) GetDblen() RegisterSm2ctrlFieldDblenEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2ctrlFieldDblenMask) != 0
}

// SetDblen Double Switching Enable
func (r *RegisterSm2ctrlType) SetDblen(value RegisterSm2ctrlFieldDblenEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2ctrlFieldDblenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2ctrlFieldDblenMask)
	}
}

type RegisterSm2ctrlFieldDblxEnumType bool

const (
	// RegisterSm2ctrlFieldDblxEnumDblx_0 PWMX double pulse disabled.
	RegisterSm2ctrlFieldDblxEnumDblx_0 RegisterSm2ctrlFieldDblxEnumType = false

	// RegisterSm2ctrlFieldDblxEnumDblx_1 PWMX double pulse enabled.
	RegisterSm2ctrlFieldDblxEnumDblx_1 RegisterSm2ctrlFieldDblxEnumType = true

	RegisterSm2ctrlFieldDblxShift = 1
	RegisterSm2ctrlFieldDblxMask  = 0x2
)

// GetDblx PWMX Double Switching Enable
func (r *RegisterSm2ctrlType) GetDblx() RegisterSm2ctrlFieldDblxEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2ctrlFieldDblxMask) != 0
}

// SetDblx PWMX Double Switching Enable
func (r *RegisterSm2ctrlType) SetDblx(value RegisterSm2ctrlFieldDblxEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2ctrlFieldDblxMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2ctrlFieldDblxMask)
	}
}

type RegisterSm2ctrlFieldLdmodEnumType bool

const (
	// RegisterSm2ctrlFieldLdmodEnumLdmod_0 Buffered registers of this submodule are loaded and take effect at the next PWM reload if MCTRL[LDOK] is set.
	RegisterSm2ctrlFieldLdmodEnumLdmod_0 RegisterSm2ctrlFieldLdmodEnumType = false

	// RegisterSm2ctrlFieldLdmodEnumLdmod_1 Buffered registers of this submodule are loaded and take effect immediately upon MCTRL[LDOK] being set. In this case it is not necessary to set CTRL[FULL] or CTRL[HALF].
	RegisterSm2ctrlFieldLdmodEnumLdmod_1 RegisterSm2ctrlFieldLdmodEnumType = true

	RegisterSm2ctrlFieldLdmodShift = 2
	RegisterSm2ctrlFieldLdmodMask  = 0x4
)

// GetLdmod Load Mode Select
func (r *RegisterSm2ctrlType) GetLdmod() RegisterSm2ctrlFieldLdmodEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2ctrlFieldLdmodMask) != 0
}

// SetLdmod Load Mode Select
func (r *RegisterSm2ctrlType) SetLdmod(value RegisterSm2ctrlFieldLdmodEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2ctrlFieldLdmodMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2ctrlFieldLdmodMask)
	}
}

type RegisterSm2ctrlFieldSplitEnumType bool

const (
	// RegisterSm2ctrlFieldSplitEnumSplit_0 DBLPWM is not split. PWMA and PWMB each have double pulses.
	RegisterSm2ctrlFieldSplitEnumSplit_0 RegisterSm2ctrlFieldSplitEnumType = false

	// RegisterSm2ctrlFieldSplitEnumSplit_1 DBLPWM is split to PWMA and PWMB.
	RegisterSm2ctrlFieldSplitEnumSplit_1 RegisterSm2ctrlFieldSplitEnumType = true

	RegisterSm2ctrlFieldSplitShift = 3
	RegisterSm2ctrlFieldSplitMask  = 0x8
)

// GetSplit Split the DBLPWM signal to PWMA and PWMB
func (r *RegisterSm2ctrlType) GetSplit() RegisterSm2ctrlFieldSplitEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2ctrlFieldSplitMask) != 0
}

// SetSplit Split the DBLPWM signal to PWMA and PWMB
func (r *RegisterSm2ctrlType) SetSplit(value RegisterSm2ctrlFieldSplitEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2ctrlFieldSplitMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2ctrlFieldSplitMask)
	}
}

type RegisterSm2ctrlFieldPrscEnumType uint8

const (
	// RegisterSm2ctrlFieldPrscEnumPrsc_0 PWM clock frequency = fclk
	RegisterSm2ctrlFieldPrscEnumPrsc_0 RegisterSm2ctrlFieldPrscEnumType = 0x0

	// RegisterSm2ctrlFieldPrscEnumPrsc_1 PWM clock frequency = fclk/2
	RegisterSm2ctrlFieldPrscEnumPrsc_1 RegisterSm2ctrlFieldPrscEnumType = 0x1

	// RegisterSm2ctrlFieldPrscEnumPrsc_2 PWM clock frequency = fclk/4
	RegisterSm2ctrlFieldPrscEnumPrsc_2 RegisterSm2ctrlFieldPrscEnumType = 0x2

	// RegisterSm2ctrlFieldPrscEnumPrsc_3 PWM clock frequency = fclk/8
	RegisterSm2ctrlFieldPrscEnumPrsc_3 RegisterSm2ctrlFieldPrscEnumType = 0x3

	// RegisterSm2ctrlFieldPrscEnumPrsc_4 PWM clock frequency = fclk/16
	RegisterSm2ctrlFieldPrscEnumPrsc_4 RegisterSm2ctrlFieldPrscEnumType = 0x4

	// RegisterSm2ctrlFieldPrscEnumPrsc_5 PWM clock frequency = fclk/32
	RegisterSm2ctrlFieldPrscEnumPrsc_5 RegisterSm2ctrlFieldPrscEnumType = 0x5

	// RegisterSm2ctrlFieldPrscEnumPrsc_6 PWM clock frequency = fclk/64
	RegisterSm2ctrlFieldPrscEnumPrsc_6 RegisterSm2ctrlFieldPrscEnumType = 0x6

	// RegisterSm2ctrlFieldPrscEnumPrsc_7 PWM clock frequency = fclk/128
	RegisterSm2ctrlFieldPrscEnumPrsc_7 RegisterSm2ctrlFieldPrscEnumType = 0x7

	RegisterSm2ctrlFieldPrscShift = 4
	RegisterSm2ctrlFieldPrscMask  = 0x70
)

// GetPrsc Prescaler
func (r *RegisterSm2ctrlType) GetPrsc() RegisterSm2ctrlFieldPrscEnumType {
	return RegisterSm2ctrlFieldPrscEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm2ctrlFieldPrscMask) >> RegisterSm2ctrlFieldPrscShift)
}

// SetPrsc Prescaler
func (r *RegisterSm2ctrlType) SetPrsc(value RegisterSm2ctrlFieldPrscEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2ctrlFieldPrscMask)|(uint16(value)<<RegisterSm2ctrlFieldPrscShift))
}

type RegisterSm2ctrlFieldCompmodeEnumType bool

const (
	// RegisterSm2ctrlFieldCompmodeEnumCompmode_0 The VAL* registers and the PWM counter are compared using an "equal to" method. This means that PWM edges are only produced when the counter is equal to one of the VAL* register values. This implies that a PWMA output that is high at the end of a period will maintain this state until a match with VAL3 clears the output in the following period.
	RegisterSm2ctrlFieldCompmodeEnumCompmode_0 RegisterSm2ctrlFieldCompmodeEnumType = false

	// RegisterSm2ctrlFieldCompmodeEnumCompmode_1 The VAL* registers and the PWM counter are compared using an "equal to or greater than" method. This means that PWM edges are produced when the counter is equal to or greater than one of the VAL* register values. This implies that a PWMA output that is high at the end of a period could go low at the start of the next period if the starting counter value is greater than (but not necessarily equal to) the new VAL3 value.
	RegisterSm2ctrlFieldCompmodeEnumCompmode_1 RegisterSm2ctrlFieldCompmodeEnumType = true

	RegisterSm2ctrlFieldCompmodeShift = 7
	RegisterSm2ctrlFieldCompmodeMask  = 0x80
)

// GetCompmode Compare Mode
func (r *RegisterSm2ctrlType) GetCompmode() RegisterSm2ctrlFieldCompmodeEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2ctrlFieldCompmodeMask) != 0
}

// SetCompmode Compare Mode
func (r *RegisterSm2ctrlType) SetCompmode(value RegisterSm2ctrlFieldCompmodeEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2ctrlFieldCompmodeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2ctrlFieldCompmodeMask)
	}
}

const (
	RegisterSm2ctrlFieldDtShift = 8
	RegisterSm2ctrlFieldDtMask  = 0x300
)

// GetDt Deadtime
func (r *RegisterSm2ctrlType) GetDt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2ctrlFieldDtMask) >> RegisterSm2ctrlFieldDtShift)
}

type RegisterSm2ctrlFieldFullEnumType bool

const (
	// RegisterSm2ctrlFieldFullEnumFull_0 Full-cycle reloads disabled.
	RegisterSm2ctrlFieldFullEnumFull_0 RegisterSm2ctrlFieldFullEnumType = false

	// RegisterSm2ctrlFieldFullEnumFull_1 Full-cycle reloads enabled.
	RegisterSm2ctrlFieldFullEnumFull_1 RegisterSm2ctrlFieldFullEnumType = true

	RegisterSm2ctrlFieldFullShift = 10
	RegisterSm2ctrlFieldFullMask  = 0x400
)

// GetFull Full Cycle Reload
func (r *RegisterSm2ctrlType) GetFull() RegisterSm2ctrlFieldFullEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2ctrlFieldFullMask) != 0
}

// SetFull Full Cycle Reload
func (r *RegisterSm2ctrlType) SetFull(value RegisterSm2ctrlFieldFullEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2ctrlFieldFullMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2ctrlFieldFullMask)
	}
}

type RegisterSm2ctrlFieldHalfEnumType bool

const (
	// RegisterSm2ctrlFieldHalfEnumHalf_0 Half-cycle reloads disabled.
	RegisterSm2ctrlFieldHalfEnumHalf_0 RegisterSm2ctrlFieldHalfEnumType = false

	// RegisterSm2ctrlFieldHalfEnumHalf_1 Half-cycle reloads enabled.
	RegisterSm2ctrlFieldHalfEnumHalf_1 RegisterSm2ctrlFieldHalfEnumType = true

	RegisterSm2ctrlFieldHalfShift = 11
	RegisterSm2ctrlFieldHalfMask  = 0x800
)

// GetHalf Half Cycle Reload
func (r *RegisterSm2ctrlType) GetHalf() RegisterSm2ctrlFieldHalfEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2ctrlFieldHalfMask) != 0
}

// SetHalf Half Cycle Reload
func (r *RegisterSm2ctrlType) SetHalf(value RegisterSm2ctrlFieldHalfEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2ctrlFieldHalfMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2ctrlFieldHalfMask)
	}
}

type RegisterSm2ctrlFieldLdfqEnumType uint8

const (
	// RegisterSm2ctrlFieldLdfqEnumLdfq_0 Every PWM opportunity
	RegisterSm2ctrlFieldLdfqEnumLdfq_0 RegisterSm2ctrlFieldLdfqEnumType = 0x0

	// RegisterSm2ctrlFieldLdfqEnumLdfq_1 Every 2 PWM opportunities
	RegisterSm2ctrlFieldLdfqEnumLdfq_1 RegisterSm2ctrlFieldLdfqEnumType = 0x1

	// RegisterSm2ctrlFieldLdfqEnumLdfq_2 Every 3 PWM opportunities
	RegisterSm2ctrlFieldLdfqEnumLdfq_2 RegisterSm2ctrlFieldLdfqEnumType = 0x2

	// RegisterSm2ctrlFieldLdfqEnumLdfq_3 Every 4 PWM opportunities
	RegisterSm2ctrlFieldLdfqEnumLdfq_3 RegisterSm2ctrlFieldLdfqEnumType = 0x3

	// RegisterSm2ctrlFieldLdfqEnumLdfq_4 Every 5 PWM opportunities
	RegisterSm2ctrlFieldLdfqEnumLdfq_4 RegisterSm2ctrlFieldLdfqEnumType = 0x4

	// RegisterSm2ctrlFieldLdfqEnumLdfq_5 Every 6 PWM opportunities
	RegisterSm2ctrlFieldLdfqEnumLdfq_5 RegisterSm2ctrlFieldLdfqEnumType = 0x5

	// RegisterSm2ctrlFieldLdfqEnumLdfq_6 Every 7 PWM opportunities
	RegisterSm2ctrlFieldLdfqEnumLdfq_6 RegisterSm2ctrlFieldLdfqEnumType = 0x6

	// RegisterSm2ctrlFieldLdfqEnumLdfq_7 Every 8 PWM opportunities
	RegisterSm2ctrlFieldLdfqEnumLdfq_7 RegisterSm2ctrlFieldLdfqEnumType = 0x7

	// RegisterSm2ctrlFieldLdfqEnumLdfq_8 Every 9 PWM opportunities
	RegisterSm2ctrlFieldLdfqEnumLdfq_8 RegisterSm2ctrlFieldLdfqEnumType = 0x8

	// RegisterSm2ctrlFieldLdfqEnumLdfq_9 Every 10 PWM opportunities
	RegisterSm2ctrlFieldLdfqEnumLdfq_9 RegisterSm2ctrlFieldLdfqEnumType = 0x9

	// RegisterSm2ctrlFieldLdfqEnumLdfq_10 Every 11 PWM opportunities
	RegisterSm2ctrlFieldLdfqEnumLdfq_10 RegisterSm2ctrlFieldLdfqEnumType = 0xa

	// RegisterSm2ctrlFieldLdfqEnumLdfq_11 Every 12 PWM opportunities
	RegisterSm2ctrlFieldLdfqEnumLdfq_11 RegisterSm2ctrlFieldLdfqEnumType = 0xb

	// RegisterSm2ctrlFieldLdfqEnumLdfq_12 Every 13 PWM opportunities
	RegisterSm2ctrlFieldLdfqEnumLdfq_12 RegisterSm2ctrlFieldLdfqEnumType = 0xc

	// RegisterSm2ctrlFieldLdfqEnumLdfq_13 Every 14 PWM opportunities
	RegisterSm2ctrlFieldLdfqEnumLdfq_13 RegisterSm2ctrlFieldLdfqEnumType = 0xd

	// RegisterSm2ctrlFieldLdfqEnumLdfq_14 Every 15 PWM opportunities
	RegisterSm2ctrlFieldLdfqEnumLdfq_14 RegisterSm2ctrlFieldLdfqEnumType = 0xe

	// RegisterSm2ctrlFieldLdfqEnumLdfq_15 Every 16 PWM opportunities
	RegisterSm2ctrlFieldLdfqEnumLdfq_15 RegisterSm2ctrlFieldLdfqEnumType = 0xf

	RegisterSm2ctrlFieldLdfqShift = 12
	RegisterSm2ctrlFieldLdfqMask  = 0xf000
)

// GetLdfq Load Frequency
func (r *RegisterSm2ctrlType) GetLdfq() RegisterSm2ctrlFieldLdfqEnumType {
	return RegisterSm2ctrlFieldLdfqEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm2ctrlFieldLdfqMask) >> RegisterSm2ctrlFieldLdfqShift)
}

// SetLdfq Load Frequency
func (r *RegisterSm2ctrlType) SetLdfq(value RegisterSm2ctrlFieldLdfqEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2ctrlFieldLdfqMask)|(uint16(value)<<RegisterSm2ctrlFieldLdfqShift))
}

// RegisterSm2val0Type Value Register 0
type RegisterSm2val0Type uint16

func (r *RegisterSm2val0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2val0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2val0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2val0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2val0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2val0FieldVal0Shift = 0
	RegisterSm2val0FieldVal0Mask  = 0xffff
)

// GetVal0 Value Register 0
func (r *RegisterSm2val0Type) GetVal0() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm2val0FieldVal0Mask) >> RegisterSm2val0FieldVal0Shift)
}

// SetVal0 Value Register 0
func (r *RegisterSm2val0Type) SetVal0(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2val0FieldVal0Mask)|(uint16(value)<<RegisterSm2val0FieldVal0Shift))
}

// RegisterSm2fracval1Type Fractional Value Register 1
type RegisterSm2fracval1Type uint16

func (r *RegisterSm2fracval1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2fracval1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2fracval1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2fracval1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2fracval1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2fracval1FieldFracval1Shift = 11
	RegisterSm2fracval1FieldFracval1Mask  = 0xf800
)

// GetFracval1 Fractional Value 1 Register
func (r *RegisterSm2fracval1Type) GetFracval1() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2fracval1FieldFracval1Mask) >> RegisterSm2fracval1FieldFracval1Shift)
}

// SetFracval1 Fractional Value 1 Register
func (r *RegisterSm2fracval1Type) SetFracval1(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2fracval1FieldFracval1Mask)|(uint16(value)<<RegisterSm2fracval1FieldFracval1Shift))
}

// RegisterSm2val1Type Value Register 1
type RegisterSm2val1Type uint16

func (r *RegisterSm2val1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2val1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2val1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2val1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2val1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2val1FieldVal1Shift = 0
	RegisterSm2val1FieldVal1Mask  = 0xffff
)

// GetVal1 Value Register 1
func (r *RegisterSm2val1Type) GetVal1() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm2val1FieldVal1Mask) >> RegisterSm2val1FieldVal1Shift)
}

// SetVal1 Value Register 1
func (r *RegisterSm2val1Type) SetVal1(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2val1FieldVal1Mask)|(uint16(value)<<RegisterSm2val1FieldVal1Shift))
}

// RegisterSm2fracval2Type Fractional Value Register 2
type RegisterSm2fracval2Type uint16

func (r *RegisterSm2fracval2Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2fracval2Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2fracval2Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2fracval2Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2fracval2Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2fracval2FieldFracval2Shift = 11
	RegisterSm2fracval2FieldFracval2Mask  = 0xf800
)

// GetFracval2 Fractional Value 2
func (r *RegisterSm2fracval2Type) GetFracval2() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2fracval2FieldFracval2Mask) >> RegisterSm2fracval2FieldFracval2Shift)
}

// SetFracval2 Fractional Value 2
func (r *RegisterSm2fracval2Type) SetFracval2(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2fracval2FieldFracval2Mask)|(uint16(value)<<RegisterSm2fracval2FieldFracval2Shift))
}

// RegisterSm2val2Type Value Register 2
type RegisterSm2val2Type uint16

func (r *RegisterSm2val2Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2val2Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2val2Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2val2Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2val2Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2val2FieldVal2Shift = 0
	RegisterSm2val2FieldVal2Mask  = 0xffff
)

// GetVal2 Value Register 2
func (r *RegisterSm2val2Type) GetVal2() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm2val2FieldVal2Mask) >> RegisterSm2val2FieldVal2Shift)
}

// SetVal2 Value Register 2
func (r *RegisterSm2val2Type) SetVal2(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2val2FieldVal2Mask)|(uint16(value)<<RegisterSm2val2FieldVal2Shift))
}

// RegisterSm2fracval3Type Fractional Value Register 3
type RegisterSm2fracval3Type uint16

func (r *RegisterSm2fracval3Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2fracval3Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2fracval3Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2fracval3Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2fracval3Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2fracval3FieldFracval3Shift = 11
	RegisterSm2fracval3FieldFracval3Mask  = 0xf800
)

// GetFracval3 Fractional Value 3
func (r *RegisterSm2fracval3Type) GetFracval3() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2fracval3FieldFracval3Mask) >> RegisterSm2fracval3FieldFracval3Shift)
}

// SetFracval3 Fractional Value 3
func (r *RegisterSm2fracval3Type) SetFracval3(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2fracval3FieldFracval3Mask)|(uint16(value)<<RegisterSm2fracval3FieldFracval3Shift))
}

// RegisterSm2val3Type Value Register 3
type RegisterSm2val3Type uint16

func (r *RegisterSm2val3Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2val3Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2val3Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2val3Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2val3Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2val3FieldVal3Shift = 0
	RegisterSm2val3FieldVal3Mask  = 0xffff
)

// GetVal3 Value Register 3
func (r *RegisterSm2val3Type) GetVal3() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm2val3FieldVal3Mask) >> RegisterSm2val3FieldVal3Shift)
}

// SetVal3 Value Register 3
func (r *RegisterSm2val3Type) SetVal3(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2val3FieldVal3Mask)|(uint16(value)<<RegisterSm2val3FieldVal3Shift))
}

// RegisterSm2fracval4Type Fractional Value Register 4
type RegisterSm2fracval4Type uint16

func (r *RegisterSm2fracval4Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2fracval4Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2fracval4Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2fracval4Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2fracval4Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2fracval4FieldFracval4Shift = 11
	RegisterSm2fracval4FieldFracval4Mask  = 0xf800
)

// GetFracval4 Fractional Value 4
func (r *RegisterSm2fracval4Type) GetFracval4() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2fracval4FieldFracval4Mask) >> RegisterSm2fracval4FieldFracval4Shift)
}

// SetFracval4 Fractional Value 4
func (r *RegisterSm2fracval4Type) SetFracval4(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2fracval4FieldFracval4Mask)|(uint16(value)<<RegisterSm2fracval4FieldFracval4Shift))
}

// RegisterSm2val4Type Value Register 4
type RegisterSm2val4Type uint16

func (r *RegisterSm2val4Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2val4Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2val4Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2val4Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2val4Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2val4FieldVal4Shift = 0
	RegisterSm2val4FieldVal4Mask  = 0xffff
)

// GetVal4 Value Register 4
func (r *RegisterSm2val4Type) GetVal4() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm2val4FieldVal4Mask) >> RegisterSm2val4FieldVal4Shift)
}

// SetVal4 Value Register 4
func (r *RegisterSm2val4Type) SetVal4(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2val4FieldVal4Mask)|(uint16(value)<<RegisterSm2val4FieldVal4Shift))
}

// RegisterSm2fracval5Type Fractional Value Register 5
type RegisterSm2fracval5Type uint16

func (r *RegisterSm2fracval5Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2fracval5Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2fracval5Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2fracval5Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2fracval5Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2fracval5FieldFracval5Shift = 11
	RegisterSm2fracval5FieldFracval5Mask  = 0xf800
)

// GetFracval5 Fractional Value 5
func (r *RegisterSm2fracval5Type) GetFracval5() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2fracval5FieldFracval5Mask) >> RegisterSm2fracval5FieldFracval5Shift)
}

// SetFracval5 Fractional Value 5
func (r *RegisterSm2fracval5Type) SetFracval5(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2fracval5FieldFracval5Mask)|(uint16(value)<<RegisterSm2fracval5FieldFracval5Shift))
}

// RegisterSm2val5Type Value Register 5
type RegisterSm2val5Type uint16

func (r *RegisterSm2val5Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2val5Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2val5Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2val5Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2val5Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2val5FieldVal5Shift = 0
	RegisterSm2val5FieldVal5Mask  = 0xffff
)

// GetVal5 Value Register 5
func (r *RegisterSm2val5Type) GetVal5() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm2val5FieldVal5Mask) >> RegisterSm2val5FieldVal5Shift)
}

// SetVal5 Value Register 5
func (r *RegisterSm2val5Type) SetVal5(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2val5FieldVal5Mask)|(uint16(value)<<RegisterSm2val5FieldVal5Shift))
}

// RegisterSm2frctrlType Fractional Control Register
type RegisterSm2frctrlType uint16

func (r *RegisterSm2frctrlType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2frctrlType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2frctrlType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2frctrlType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2frctrlType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm2frctrlFieldFrac1_enEnumType bool

const (
	// RegisterSm2frctrlFieldFrac1enEnumFrac1_en_0 Disable fractional cycle length for the PWM period.
	RegisterSm2frctrlFieldFrac1enEnumFrac1_en_0 RegisterSm2frctrlFieldFrac1_enEnumType = false

	// RegisterSm2frctrlFieldFrac1enEnumFrac1_en_1 Enable fractional cycle length for the PWM period.
	RegisterSm2frctrlFieldFrac1enEnumFrac1_en_1 RegisterSm2frctrlFieldFrac1_enEnumType = true

	RegisterSm2frctrlFieldFrac1enShift = 1
	RegisterSm2frctrlFieldFrac1enMask  = 0x2
)

// GetFrac1en Fractional Cycle PWM Period Enable
func (r *RegisterSm2frctrlType) GetFrac1en() RegisterSm2frctrlFieldFrac1_enEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2frctrlFieldFrac1enMask) != 0
}

// SetFrac1en Fractional Cycle PWM Period Enable
func (r *RegisterSm2frctrlType) SetFrac1en(value RegisterSm2frctrlFieldFrac1_enEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2frctrlFieldFrac1enMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2frctrlFieldFrac1enMask)
	}
}

type RegisterSm2frctrlFieldFrac23_enEnumType bool

const (
	// RegisterSm2frctrlFieldFrac23enEnumFrac23_en_0 Disable fractional cycle placement for PWM_A.
	RegisterSm2frctrlFieldFrac23enEnumFrac23_en_0 RegisterSm2frctrlFieldFrac23_enEnumType = false

	// RegisterSm2frctrlFieldFrac23enEnumFrac23_en_1 Enable fractional cycle placement for PWM_A.
	RegisterSm2frctrlFieldFrac23enEnumFrac23_en_1 RegisterSm2frctrlFieldFrac23_enEnumType = true

	RegisterSm2frctrlFieldFrac23enShift = 2
	RegisterSm2frctrlFieldFrac23enMask  = 0x4
)

// GetFrac23en Fractional Cycle Placement Enable for PWM_A
func (r *RegisterSm2frctrlType) GetFrac23en() RegisterSm2frctrlFieldFrac23_enEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2frctrlFieldFrac23enMask) != 0
}

// SetFrac23en Fractional Cycle Placement Enable for PWM_A
func (r *RegisterSm2frctrlType) SetFrac23en(value RegisterSm2frctrlFieldFrac23_enEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2frctrlFieldFrac23enMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2frctrlFieldFrac23enMask)
	}
}

type RegisterSm2frctrlFieldFrac45_enEnumType bool

const (
	// RegisterSm2frctrlFieldFrac45enEnumFrac45_en_0 Disable fractional cycle placement for PWM_B.
	RegisterSm2frctrlFieldFrac45enEnumFrac45_en_0 RegisterSm2frctrlFieldFrac45_enEnumType = false

	// RegisterSm2frctrlFieldFrac45enEnumFrac45_en_1 Enable fractional cycle placement for PWM_B.
	RegisterSm2frctrlFieldFrac45enEnumFrac45_en_1 RegisterSm2frctrlFieldFrac45_enEnumType = true

	RegisterSm2frctrlFieldFrac45enShift = 4
	RegisterSm2frctrlFieldFrac45enMask  = 0x10
)

// GetFrac45en Fractional Cycle Placement Enable for PWM_B
func (r *RegisterSm2frctrlType) GetFrac45en() RegisterSm2frctrlFieldFrac45_enEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2frctrlFieldFrac45enMask) != 0
}

// SetFrac45en Fractional Cycle Placement Enable for PWM_B
func (r *RegisterSm2frctrlType) SetFrac45en(value RegisterSm2frctrlFieldFrac45_enEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2frctrlFieldFrac45enMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2frctrlFieldFrac45enMask)
	}
}

type RegisterSm2frctrlFieldFrac_puEnumType bool

const (
	// RegisterSm2frctrlFieldFracpuEnumFrac_pu_0 Turn off fractional delay logic.
	RegisterSm2frctrlFieldFracpuEnumFrac_pu_0 RegisterSm2frctrlFieldFrac_puEnumType = false

	// RegisterSm2frctrlFieldFracpuEnumFrac_pu_1 Power up fractional delay logic.
	RegisterSm2frctrlFieldFracpuEnumFrac_pu_1 RegisterSm2frctrlFieldFrac_puEnumType = true

	RegisterSm2frctrlFieldFracpuShift = 8
	RegisterSm2frctrlFieldFracpuMask  = 0x100
)

// GetFracpu Fractional Delay Circuit Power Up
func (r *RegisterSm2frctrlType) GetFracpu() RegisterSm2frctrlFieldFrac_puEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2frctrlFieldFracpuMask) != 0
}

// SetFracpu Fractional Delay Circuit Power Up
func (r *RegisterSm2frctrlType) SetFracpu(value RegisterSm2frctrlFieldFrac_puEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2frctrlFieldFracpuMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2frctrlFieldFracpuMask)
	}
}

const (
	RegisterSm2frctrlFieldTestShift = 15
	RegisterSm2frctrlFieldTestMask  = 0x8000
)

// GetTest Test Status Bit
func (r *RegisterSm2frctrlType) GetTest() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2frctrlFieldTestMask) != 0
}

// RegisterSm2octrlType Output Control Register
type RegisterSm2octrlType uint16

func (r *RegisterSm2octrlType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2octrlType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2octrlType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2octrlType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2octrlType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm2octrlFieldPwmxfsEnumType uint8

const (
	// RegisterSm2octrlFieldPwmxfsEnumPwmxfs_0 Output is forced to logic 0 state prior to consideration of output polarity control.
	RegisterSm2octrlFieldPwmxfsEnumPwmxfs_0 RegisterSm2octrlFieldPwmxfsEnumType = 0x0

	// RegisterSm2octrlFieldPwmxfsEnumPwmxfs_1 Output is forced to logic 1 state prior to consideration of output polarity control.
	RegisterSm2octrlFieldPwmxfsEnumPwmxfs_1 RegisterSm2octrlFieldPwmxfsEnumType = 0x1

	// RegisterSm2octrlFieldPwmxfsEnumPwmxfs_2 Output is tristated.
	RegisterSm2octrlFieldPwmxfsEnumPwmxfs_2 RegisterSm2octrlFieldPwmxfsEnumType = 0x2

	// RegisterSm2octrlFieldPwmxfsEnumPwmxfs_3 Output is tristated.
	RegisterSm2octrlFieldPwmxfsEnumPwmxfs_3 RegisterSm2octrlFieldPwmxfsEnumType = 0x3

	RegisterSm2octrlFieldPwmxfsShift = 0
	RegisterSm2octrlFieldPwmxfsMask  = 0x3
)

// GetPwmxfs PWM_X Fault State
func (r *RegisterSm2octrlType) GetPwmxfs() RegisterSm2octrlFieldPwmxfsEnumType {
	return RegisterSm2octrlFieldPwmxfsEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm2octrlFieldPwmxfsMask) >> RegisterSm2octrlFieldPwmxfsShift)
}

// SetPwmxfs PWM_X Fault State
func (r *RegisterSm2octrlType) SetPwmxfs(value RegisterSm2octrlFieldPwmxfsEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2octrlFieldPwmxfsMask)|(uint16(value)<<RegisterSm2octrlFieldPwmxfsShift))
}

type RegisterSm2octrlFieldPwmbfsEnumType uint8

const (
	// RegisterSm2octrlFieldPwmbfsEnumPwmbfs_0 Output is forced to logic 0 state prior to consideration of output polarity control.
	RegisterSm2octrlFieldPwmbfsEnumPwmbfs_0 RegisterSm2octrlFieldPwmbfsEnumType = 0x0

	// RegisterSm2octrlFieldPwmbfsEnumPwmbfs_1 Output is forced to logic 1 state prior to consideration of output polarity control.
	RegisterSm2octrlFieldPwmbfsEnumPwmbfs_1 RegisterSm2octrlFieldPwmbfsEnumType = 0x1

	// RegisterSm2octrlFieldPwmbfsEnumPwmbfs_2 Output is tristated.
	RegisterSm2octrlFieldPwmbfsEnumPwmbfs_2 RegisterSm2octrlFieldPwmbfsEnumType = 0x2

	// RegisterSm2octrlFieldPwmbfsEnumPwmbfs_3 Output is tristated.
	RegisterSm2octrlFieldPwmbfsEnumPwmbfs_3 RegisterSm2octrlFieldPwmbfsEnumType = 0x3

	RegisterSm2octrlFieldPwmbfsShift = 2
	RegisterSm2octrlFieldPwmbfsMask  = 0xc
)

// GetPwmbfs PWM_B Fault State
func (r *RegisterSm2octrlType) GetPwmbfs() RegisterSm2octrlFieldPwmbfsEnumType {
	return RegisterSm2octrlFieldPwmbfsEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm2octrlFieldPwmbfsMask) >> RegisterSm2octrlFieldPwmbfsShift)
}

// SetPwmbfs PWM_B Fault State
func (r *RegisterSm2octrlType) SetPwmbfs(value RegisterSm2octrlFieldPwmbfsEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2octrlFieldPwmbfsMask)|(uint16(value)<<RegisterSm2octrlFieldPwmbfsShift))
}

type RegisterSm2octrlFieldPwmafsEnumType uint8

const (
	// RegisterSm2octrlFieldPwmafsEnumPwmafs_0 Output is forced to logic 0 state prior to consideration of output polarity control.
	RegisterSm2octrlFieldPwmafsEnumPwmafs_0 RegisterSm2octrlFieldPwmafsEnumType = 0x0

	// RegisterSm2octrlFieldPwmafsEnumPwmafs_1 Output is forced to logic 1 state prior to consideration of output polarity control.
	RegisterSm2octrlFieldPwmafsEnumPwmafs_1 RegisterSm2octrlFieldPwmafsEnumType = 0x1

	// RegisterSm2octrlFieldPwmafsEnumPwmafs_2 Output is tristated.
	RegisterSm2octrlFieldPwmafsEnumPwmafs_2 RegisterSm2octrlFieldPwmafsEnumType = 0x2

	// RegisterSm2octrlFieldPwmafsEnumPwmafs_3 Output is tristated.
	RegisterSm2octrlFieldPwmafsEnumPwmafs_3 RegisterSm2octrlFieldPwmafsEnumType = 0x3

	RegisterSm2octrlFieldPwmafsShift = 4
	RegisterSm2octrlFieldPwmafsMask  = 0x30
)

// GetPwmafs PWM_A Fault State
func (r *RegisterSm2octrlType) GetPwmafs() RegisterSm2octrlFieldPwmafsEnumType {
	return RegisterSm2octrlFieldPwmafsEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm2octrlFieldPwmafsMask) >> RegisterSm2octrlFieldPwmafsShift)
}

// SetPwmafs PWM_A Fault State
func (r *RegisterSm2octrlType) SetPwmafs(value RegisterSm2octrlFieldPwmafsEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2octrlFieldPwmafsMask)|(uint16(value)<<RegisterSm2octrlFieldPwmafsShift))
}

type RegisterSm2octrlFieldPolxEnumType bool

const (
	// RegisterSm2octrlFieldPolxEnumPolx_0 PWM_X output not inverted. A high level on the PWM_X pin represents the "on" or "active" state.
	RegisterSm2octrlFieldPolxEnumPolx_0 RegisterSm2octrlFieldPolxEnumType = false

	// RegisterSm2octrlFieldPolxEnumPolx_1 PWM_X output inverted. A low level on the PWM_X pin represents the "on" or "active" state.
	RegisterSm2octrlFieldPolxEnumPolx_1 RegisterSm2octrlFieldPolxEnumType = true

	RegisterSm2octrlFieldPolxShift = 8
	RegisterSm2octrlFieldPolxMask  = 0x100
)

// GetPolx PWM_X Output Polarity
func (r *RegisterSm2octrlType) GetPolx() RegisterSm2octrlFieldPolxEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2octrlFieldPolxMask) != 0
}

// SetPolx PWM_X Output Polarity
func (r *RegisterSm2octrlType) SetPolx(value RegisterSm2octrlFieldPolxEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2octrlFieldPolxMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2octrlFieldPolxMask)
	}
}

type RegisterSm2octrlFieldPolbEnumType bool

const (
	// RegisterSm2octrlFieldPolbEnumPolb_0 PWM_B output not inverted. A high level on the PWM_B pin represents the "on" or "active" state.
	RegisterSm2octrlFieldPolbEnumPolb_0 RegisterSm2octrlFieldPolbEnumType = false

	// RegisterSm2octrlFieldPolbEnumPolb_1 PWM_B output inverted. A low level on the PWM_B pin represents the "on" or "active" state.
	RegisterSm2octrlFieldPolbEnumPolb_1 RegisterSm2octrlFieldPolbEnumType = true

	RegisterSm2octrlFieldPolbShift = 9
	RegisterSm2octrlFieldPolbMask  = 0x200
)

// GetPolb PWM_B Output Polarity
func (r *RegisterSm2octrlType) GetPolb() RegisterSm2octrlFieldPolbEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2octrlFieldPolbMask) != 0
}

// SetPolb PWM_B Output Polarity
func (r *RegisterSm2octrlType) SetPolb(value RegisterSm2octrlFieldPolbEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2octrlFieldPolbMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2octrlFieldPolbMask)
	}
}

type RegisterSm2octrlFieldPolaEnumType bool

const (
	// RegisterSm2octrlFieldPolaEnumPola_0 PWM_A output not inverted. A high level on the PWM_A pin represents the "on" or "active" state.
	RegisterSm2octrlFieldPolaEnumPola_0 RegisterSm2octrlFieldPolaEnumType = false

	// RegisterSm2octrlFieldPolaEnumPola_1 PWM_A output inverted. A low level on the PWM_A pin represents the "on" or "active" state.
	RegisterSm2octrlFieldPolaEnumPola_1 RegisterSm2octrlFieldPolaEnumType = true

	RegisterSm2octrlFieldPolaShift = 10
	RegisterSm2octrlFieldPolaMask  = 0x400
)

// GetPola PWM_A Output Polarity
func (r *RegisterSm2octrlType) GetPola() RegisterSm2octrlFieldPolaEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2octrlFieldPolaMask) != 0
}

// SetPola PWM_A Output Polarity
func (r *RegisterSm2octrlType) SetPola(value RegisterSm2octrlFieldPolaEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2octrlFieldPolaMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2octrlFieldPolaMask)
	}
}

const (
	RegisterSm2octrlFieldPwmxinShift = 13
	RegisterSm2octrlFieldPwmxinMask  = 0x2000
)

// GetPwmxin PWM_X Input
func (r *RegisterSm2octrlType) GetPwmxin() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2octrlFieldPwmxinMask) != 0
}

const (
	RegisterSm2octrlFieldPwmbinShift = 14
	RegisterSm2octrlFieldPwmbinMask  = 0x4000
)

// GetPwmbin PWM_B Input
func (r *RegisterSm2octrlType) GetPwmbin() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2octrlFieldPwmbinMask) != 0
}

const (
	RegisterSm2octrlFieldPwmainShift = 15
	RegisterSm2octrlFieldPwmainMask  = 0x8000
)

// GetPwmain PWM_A Input
func (r *RegisterSm2octrlType) GetPwmain() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2octrlFieldPwmainMask) != 0
}

// RegisterSm2stsType Status Register
type RegisterSm2stsType uint16

func (r *RegisterSm2stsType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2stsType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterSm2stsType) StoreBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterSm2stsType) ClearBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), 0)
}

func (r *RegisterSm2stsType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm2stsFieldCmpfEnumType uint8

const (
	// RegisterSm2stsFieldCmpfEnumCmpf_0 No compare event has occurred for a particular VALx value.
	RegisterSm2stsFieldCmpfEnumCmpf_0 RegisterSm2stsFieldCmpfEnumType = 0x0

	// RegisterSm2stsFieldCmpfEnumCmpf_1 A compare event has occurred for a particular VALx value.
	RegisterSm2stsFieldCmpfEnumCmpf_1 RegisterSm2stsFieldCmpfEnumType = 0x1

	RegisterSm2stsFieldCmpfShift = 0
	RegisterSm2stsFieldCmpfMask  = 0x3f
)

// GetCmpf Compare Flags
func (r *RegisterSm2stsType) GetCmpf() RegisterSm2stsFieldCmpfEnumType {
	return RegisterSm2stsFieldCmpfEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm2stsFieldCmpfMask) >> RegisterSm2stsFieldCmpfShift)
}

// ClearCmpf Compare Flags
//
// ClearCmpf clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterSm2stsType) ClearCmpf(bits RegisterSm2stsFieldCmpfEnumType) {
	volatile.StoreUint16((*uint16)(r), ((uint16(bits) << RegisterSm2stsFieldCmpfShift) & RegisterSm2stsFieldCmpfMask))
}

const (
	RegisterSm2stsFieldCfx0Shift = 6
	RegisterSm2stsFieldCfx0Mask  = 0x40
)

// GetCfx0 Capture Flag X0
func (r *RegisterSm2stsType) GetCfx0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2stsFieldCfx0Mask) != 0
}

// ClearCfx0 Capture Flag X0
//
// ClearCfx0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSm2stsType) ClearCfx0() {
	volatile.StoreUint16((*uint16)(r), RegisterSm2stsFieldCfx0Mask)
}

const (
	RegisterSm2stsFieldCfx1Shift = 7
	RegisterSm2stsFieldCfx1Mask  = 0x80
)

// GetCfx1 Capture Flag X1
func (r *RegisterSm2stsType) GetCfx1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2stsFieldCfx1Mask) != 0
}

// ClearCfx1 Capture Flag X1
//
// ClearCfx1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSm2stsType) ClearCfx1() {
	volatile.StoreUint16((*uint16)(r), RegisterSm2stsFieldCfx1Mask)
}

const (
	RegisterSm2stsFieldCfb0Shift = 8
	RegisterSm2stsFieldCfb0Mask  = 0x100
)

// GetCfb0 Capture Flag B0
func (r *RegisterSm2stsType) GetCfb0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2stsFieldCfb0Mask) != 0
}

// ClearCfb0 Capture Flag B0
//
// ClearCfb0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSm2stsType) ClearCfb0() {
	volatile.StoreUint16((*uint16)(r), RegisterSm2stsFieldCfb0Mask)
}

const (
	RegisterSm2stsFieldCfb1Shift = 9
	RegisterSm2stsFieldCfb1Mask  = 0x200
)

// GetCfb1 Capture Flag B1
func (r *RegisterSm2stsType) GetCfb1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2stsFieldCfb1Mask) != 0
}

// ClearCfb1 Capture Flag B1
//
// ClearCfb1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSm2stsType) ClearCfb1() {
	volatile.StoreUint16((*uint16)(r), RegisterSm2stsFieldCfb1Mask)
}

const (
	RegisterSm2stsFieldCfa0Shift = 10
	RegisterSm2stsFieldCfa0Mask  = 0x400
)

// GetCfa0 Capture Flag A0
func (r *RegisterSm2stsType) GetCfa0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2stsFieldCfa0Mask) != 0
}

// ClearCfa0 Capture Flag A0
//
// ClearCfa0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSm2stsType) ClearCfa0() {
	volatile.StoreUint16((*uint16)(r), RegisterSm2stsFieldCfa0Mask)
}

const (
	RegisterSm2stsFieldCfa1Shift = 11
	RegisterSm2stsFieldCfa1Mask  = 0x800
)

// GetCfa1 Capture Flag A1
func (r *RegisterSm2stsType) GetCfa1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2stsFieldCfa1Mask) != 0
}

// ClearCfa1 Capture Flag A1
//
// ClearCfa1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSm2stsType) ClearCfa1() {
	volatile.StoreUint16((*uint16)(r), RegisterSm2stsFieldCfa1Mask)
}

type RegisterSm2stsFieldRfEnumType bool

const (
	// RegisterSm2stsFieldRfEnumRf_0 No new reload cycle since last STS[RF] clearing
	RegisterSm2stsFieldRfEnumRf_0 RegisterSm2stsFieldRfEnumType = false

	// RegisterSm2stsFieldRfEnumRf_1 New reload cycle since last STS[RF] clearing
	RegisterSm2stsFieldRfEnumRf_1 RegisterSm2stsFieldRfEnumType = true

	RegisterSm2stsFieldRfShift = 12
	RegisterSm2stsFieldRfMask  = 0x1000
)

// GetRf Reload Flag
func (r *RegisterSm2stsType) GetRf() RegisterSm2stsFieldRfEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2stsFieldRfMask) != 0
}

// ClearRf Reload Flag
//
// ClearRf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSm2stsType) ClearRf() {
	volatile.StoreUint16((*uint16)(r), RegisterSm2stsFieldRfMask)
}

type RegisterSm2stsFieldRefEnumType bool

const (
	// RegisterSm2stsFieldRefEnumRef_0 No reload error occurred.
	RegisterSm2stsFieldRefEnumRef_0 RegisterSm2stsFieldRefEnumType = false

	// RegisterSm2stsFieldRefEnumRef_1 Reload signal occurred with non-coherent data and MCTRL[LDOK] = 0.
	RegisterSm2stsFieldRefEnumRef_1 RegisterSm2stsFieldRefEnumType = true

	RegisterSm2stsFieldRefShift = 13
	RegisterSm2stsFieldRefMask  = 0x2000
)

// GetRef Reload Error Flag
func (r *RegisterSm2stsType) GetRef() RegisterSm2stsFieldRefEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2stsFieldRefMask) != 0
}

// ClearRef Reload Error Flag
//
// ClearRef clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSm2stsType) ClearRef() {
	volatile.StoreUint16((*uint16)(r), RegisterSm2stsFieldRefMask)
}

type RegisterSm2stsFieldRufEnumType bool

const (
	// RegisterSm2stsFieldRufEnumRuf_0 No register update has occurred since last reload.
	RegisterSm2stsFieldRufEnumRuf_0 RegisterSm2stsFieldRufEnumType = false

	// RegisterSm2stsFieldRufEnumRuf_1 At least one of the double buffered registers has been updated since the last reload.
	RegisterSm2stsFieldRufEnumRuf_1 RegisterSm2stsFieldRufEnumType = true

	RegisterSm2stsFieldRufShift = 14
	RegisterSm2stsFieldRufMask  = 0x4000
)

// GetRuf Registers Updated Flag
func (r *RegisterSm2stsType) GetRuf() RegisterSm2stsFieldRufEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2stsFieldRufMask) != 0
}

// RegisterSm2intenType Interrupt Enable Register
type RegisterSm2intenType uint16

func (r *RegisterSm2intenType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2intenType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2intenType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2intenType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2intenType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm2intenFieldCmpieEnumType uint8

const (
	// RegisterSm2intenFieldCmpieEnumCmpie_0 The corresponding STS[CMPF] bit will not cause an interrupt request.
	RegisterSm2intenFieldCmpieEnumCmpie_0 RegisterSm2intenFieldCmpieEnumType = 0x0

	// RegisterSm2intenFieldCmpieEnumCmpie_1 The corresponding STS[CMPF] bit will cause an interrupt request.
	RegisterSm2intenFieldCmpieEnumCmpie_1 RegisterSm2intenFieldCmpieEnumType = 0x1

	RegisterSm2intenFieldCmpieShift = 0
	RegisterSm2intenFieldCmpieMask  = 0x3f
)

// GetCmpie Compare Interrupt Enables
func (r *RegisterSm2intenType) GetCmpie() RegisterSm2intenFieldCmpieEnumType {
	return RegisterSm2intenFieldCmpieEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm2intenFieldCmpieMask) >> RegisterSm2intenFieldCmpieShift)
}

// SetCmpie Compare Interrupt Enables
func (r *RegisterSm2intenType) SetCmpie(value RegisterSm2intenFieldCmpieEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2intenFieldCmpieMask)|(uint16(value)<<RegisterSm2intenFieldCmpieShift))
}

type RegisterSm2intenFieldCx0ieEnumType bool

const (
	// RegisterSm2intenFieldCx0ieEnumCx0ie_0 Interrupt request disabled for STS[CFX0].
	RegisterSm2intenFieldCx0ieEnumCx0ie_0 RegisterSm2intenFieldCx0ieEnumType = false

	// RegisterSm2intenFieldCx0ieEnumCx0ie_1 Interrupt request enabled for STS[CFX0].
	RegisterSm2intenFieldCx0ieEnumCx0ie_1 RegisterSm2intenFieldCx0ieEnumType = true

	RegisterSm2intenFieldCx0ieShift = 6
	RegisterSm2intenFieldCx0ieMask  = 0x40
)

// GetCx0ie Capture X 0 Interrupt Enable
func (r *RegisterSm2intenType) GetCx0ie() RegisterSm2intenFieldCx0ieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2intenFieldCx0ieMask) != 0
}

// SetCx0ie Capture X 0 Interrupt Enable
func (r *RegisterSm2intenType) SetCx0ie(value RegisterSm2intenFieldCx0ieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2intenFieldCx0ieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2intenFieldCx0ieMask)
	}
}

type RegisterSm2intenFieldCx1ieEnumType bool

const (
	// RegisterSm2intenFieldCx1ieEnumCx1ie_0 Interrupt request disabled for STS[CFX1].
	RegisterSm2intenFieldCx1ieEnumCx1ie_0 RegisterSm2intenFieldCx1ieEnumType = false

	// RegisterSm2intenFieldCx1ieEnumCx1ie_1 Interrupt request enabled for STS[CFX1].
	RegisterSm2intenFieldCx1ieEnumCx1ie_1 RegisterSm2intenFieldCx1ieEnumType = true

	RegisterSm2intenFieldCx1ieShift = 7
	RegisterSm2intenFieldCx1ieMask  = 0x80
)

// GetCx1ie Capture X 1 Interrupt Enable
func (r *RegisterSm2intenType) GetCx1ie() RegisterSm2intenFieldCx1ieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2intenFieldCx1ieMask) != 0
}

// SetCx1ie Capture X 1 Interrupt Enable
func (r *RegisterSm2intenType) SetCx1ie(value RegisterSm2intenFieldCx1ieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2intenFieldCx1ieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2intenFieldCx1ieMask)
	}
}

type RegisterSm2intenFieldCb0ieEnumType bool

const (
	// RegisterSm2intenFieldCb0ieEnumCb0ie_0 Interrupt request disabled for STS[CFB0].
	RegisterSm2intenFieldCb0ieEnumCb0ie_0 RegisterSm2intenFieldCb0ieEnumType = false

	// RegisterSm2intenFieldCb0ieEnumCb0ie_1 Interrupt request enabled for STS[CFB0].
	RegisterSm2intenFieldCb0ieEnumCb0ie_1 RegisterSm2intenFieldCb0ieEnumType = true

	RegisterSm2intenFieldCb0ieShift = 8
	RegisterSm2intenFieldCb0ieMask  = 0x100
)

// GetCb0ie Capture B 0 Interrupt Enable
func (r *RegisterSm2intenType) GetCb0ie() RegisterSm2intenFieldCb0ieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2intenFieldCb0ieMask) != 0
}

// SetCb0ie Capture B 0 Interrupt Enable
func (r *RegisterSm2intenType) SetCb0ie(value RegisterSm2intenFieldCb0ieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2intenFieldCb0ieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2intenFieldCb0ieMask)
	}
}

type RegisterSm2intenFieldCb1ieEnumType bool

const (
	// RegisterSm2intenFieldCb1ieEnumCb1ie_0 Interrupt request disabled for STS[CFB1].
	RegisterSm2intenFieldCb1ieEnumCb1ie_0 RegisterSm2intenFieldCb1ieEnumType = false

	// RegisterSm2intenFieldCb1ieEnumCb1ie_1 Interrupt request enabled for STS[CFB1].
	RegisterSm2intenFieldCb1ieEnumCb1ie_1 RegisterSm2intenFieldCb1ieEnumType = true

	RegisterSm2intenFieldCb1ieShift = 9
	RegisterSm2intenFieldCb1ieMask  = 0x200
)

// GetCb1ie Capture B 1 Interrupt Enable
func (r *RegisterSm2intenType) GetCb1ie() RegisterSm2intenFieldCb1ieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2intenFieldCb1ieMask) != 0
}

// SetCb1ie Capture B 1 Interrupt Enable
func (r *RegisterSm2intenType) SetCb1ie(value RegisterSm2intenFieldCb1ieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2intenFieldCb1ieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2intenFieldCb1ieMask)
	}
}

type RegisterSm2intenFieldCa0ieEnumType bool

const (
	// RegisterSm2intenFieldCa0ieEnumCa0ie_0 Interrupt request disabled for STS[CFA0].
	RegisterSm2intenFieldCa0ieEnumCa0ie_0 RegisterSm2intenFieldCa0ieEnumType = false

	// RegisterSm2intenFieldCa0ieEnumCa0ie_1 Interrupt request enabled for STS[CFA0].
	RegisterSm2intenFieldCa0ieEnumCa0ie_1 RegisterSm2intenFieldCa0ieEnumType = true

	RegisterSm2intenFieldCa0ieShift = 10
	RegisterSm2intenFieldCa0ieMask  = 0x400
)

// GetCa0ie Capture A 0 Interrupt Enable
func (r *RegisterSm2intenType) GetCa0ie() RegisterSm2intenFieldCa0ieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2intenFieldCa0ieMask) != 0
}

// SetCa0ie Capture A 0 Interrupt Enable
func (r *RegisterSm2intenType) SetCa0ie(value RegisterSm2intenFieldCa0ieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2intenFieldCa0ieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2intenFieldCa0ieMask)
	}
}

type RegisterSm2intenFieldCa1ieEnumType bool

const (
	// RegisterSm2intenFieldCa1ieEnumCa1ie_0 Interrupt request disabled for STS[CFA1].
	RegisterSm2intenFieldCa1ieEnumCa1ie_0 RegisterSm2intenFieldCa1ieEnumType = false

	// RegisterSm2intenFieldCa1ieEnumCa1ie_1 Interrupt request enabled for STS[CFA1].
	RegisterSm2intenFieldCa1ieEnumCa1ie_1 RegisterSm2intenFieldCa1ieEnumType = true

	RegisterSm2intenFieldCa1ieShift = 11
	RegisterSm2intenFieldCa1ieMask  = 0x800
)

// GetCa1ie Capture A 1 Interrupt Enable
func (r *RegisterSm2intenType) GetCa1ie() RegisterSm2intenFieldCa1ieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2intenFieldCa1ieMask) != 0
}

// SetCa1ie Capture A 1 Interrupt Enable
func (r *RegisterSm2intenType) SetCa1ie(value RegisterSm2intenFieldCa1ieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2intenFieldCa1ieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2intenFieldCa1ieMask)
	}
}

type RegisterSm2intenFieldRieEnumType bool

const (
	// RegisterSm2intenFieldRieEnumRie_0 STS[RF] CPU interrupt requests disabled
	RegisterSm2intenFieldRieEnumRie_0 RegisterSm2intenFieldRieEnumType = false

	// RegisterSm2intenFieldRieEnumRie_1 STS[RF] CPU interrupt requests enabled
	RegisterSm2intenFieldRieEnumRie_1 RegisterSm2intenFieldRieEnumType = true

	RegisterSm2intenFieldRieShift = 12
	RegisterSm2intenFieldRieMask  = 0x1000
)

// GetRie Reload Interrupt Enable
func (r *RegisterSm2intenType) GetRie() RegisterSm2intenFieldRieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2intenFieldRieMask) != 0
}

// SetRie Reload Interrupt Enable
func (r *RegisterSm2intenType) SetRie(value RegisterSm2intenFieldRieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2intenFieldRieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2intenFieldRieMask)
	}
}

type RegisterSm2intenFieldReieEnumType bool

const (
	// RegisterSm2intenFieldReieEnumReie_0 STS[REF] CPU interrupt requests disabled
	RegisterSm2intenFieldReieEnumReie_0 RegisterSm2intenFieldReieEnumType = false

	// RegisterSm2intenFieldReieEnumReie_1 STS[REF] CPU interrupt requests enabled
	RegisterSm2intenFieldReieEnumReie_1 RegisterSm2intenFieldReieEnumType = true

	RegisterSm2intenFieldReieShift = 13
	RegisterSm2intenFieldReieMask  = 0x2000
)

// GetReie Reload Error Interrupt Enable
func (r *RegisterSm2intenType) GetReie() RegisterSm2intenFieldReieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2intenFieldReieMask) != 0
}

// SetReie Reload Error Interrupt Enable
func (r *RegisterSm2intenType) SetReie(value RegisterSm2intenFieldReieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2intenFieldReieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2intenFieldReieMask)
	}
}

// RegisterSm2dmaenType DMA Enable Register
type RegisterSm2dmaenType uint16

func (r *RegisterSm2dmaenType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2dmaenType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2dmaenType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2dmaenType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2dmaenType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2dmaenFieldCx0deShift = 0
	RegisterSm2dmaenFieldCx0deMask  = 0x1
)

// GetCx0de Capture X0 FIFO DMA Enable
func (r *RegisterSm2dmaenType) GetCx0de() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2dmaenFieldCx0deMask) != 0
}

// SetCx0de Capture X0 FIFO DMA Enable
func (r *RegisterSm2dmaenType) SetCx0de(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2dmaenFieldCx0deMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2dmaenFieldCx0deMask)
	}
}

const (
	RegisterSm2dmaenFieldCx1deShift = 1
	RegisterSm2dmaenFieldCx1deMask  = 0x2
)

// GetCx1de Capture X1 FIFO DMA Enable
func (r *RegisterSm2dmaenType) GetCx1de() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2dmaenFieldCx1deMask) != 0
}

// SetCx1de Capture X1 FIFO DMA Enable
func (r *RegisterSm2dmaenType) SetCx1de(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2dmaenFieldCx1deMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2dmaenFieldCx1deMask)
	}
}

const (
	RegisterSm2dmaenFieldCb0deShift = 2
	RegisterSm2dmaenFieldCb0deMask  = 0x4
)

// GetCb0de Capture B0 FIFO DMA Enable
func (r *RegisterSm2dmaenType) GetCb0de() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2dmaenFieldCb0deMask) != 0
}

// SetCb0de Capture B0 FIFO DMA Enable
func (r *RegisterSm2dmaenType) SetCb0de(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2dmaenFieldCb0deMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2dmaenFieldCb0deMask)
	}
}

const (
	RegisterSm2dmaenFieldCb1deShift = 3
	RegisterSm2dmaenFieldCb1deMask  = 0x8
)

// GetCb1de Capture B1 FIFO DMA Enable
func (r *RegisterSm2dmaenType) GetCb1de() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2dmaenFieldCb1deMask) != 0
}

// SetCb1de Capture B1 FIFO DMA Enable
func (r *RegisterSm2dmaenType) SetCb1de(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2dmaenFieldCb1deMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2dmaenFieldCb1deMask)
	}
}

const (
	RegisterSm2dmaenFieldCa0deShift = 4
	RegisterSm2dmaenFieldCa0deMask  = 0x10
)

// GetCa0de Capture A0 FIFO DMA Enable
func (r *RegisterSm2dmaenType) GetCa0de() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2dmaenFieldCa0deMask) != 0
}

// SetCa0de Capture A0 FIFO DMA Enable
func (r *RegisterSm2dmaenType) SetCa0de(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2dmaenFieldCa0deMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2dmaenFieldCa0deMask)
	}
}

const (
	RegisterSm2dmaenFieldCa1deShift = 5
	RegisterSm2dmaenFieldCa1deMask  = 0x20
)

// GetCa1de Capture A1 FIFO DMA Enable
func (r *RegisterSm2dmaenType) GetCa1de() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2dmaenFieldCa1deMask) != 0
}

// SetCa1de Capture A1 FIFO DMA Enable
func (r *RegisterSm2dmaenType) SetCa1de(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2dmaenFieldCa1deMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2dmaenFieldCa1deMask)
	}
}

type RegisterSm2dmaenFieldCaptdeEnumType uint8

const (
	// RegisterSm2dmaenFieldCaptdeEnumCaptde_0 Read DMA requests disabled.
	RegisterSm2dmaenFieldCaptdeEnumCaptde_0 RegisterSm2dmaenFieldCaptdeEnumType = 0x0

	// RegisterSm2dmaenFieldCaptdeEnumCaptde_1 Exceeding a FIFO watermark sets the DMA read request. This requires at least one of DMAEN[CA1DE], DMAEN[CA0DE], DMAEN[CB1DE], DMAEN[CB0DE], DMAEN[CX1DE], or DMAEN[CX0DE] to also be set in order to determine to which watermark(s) the DMA request is sensitive.
	RegisterSm2dmaenFieldCaptdeEnumCaptde_1 RegisterSm2dmaenFieldCaptdeEnumType = 0x1

	// RegisterSm2dmaenFieldCaptdeEnumCaptde_2 A local sync (VAL1 matches counter) sets the read DMA request.
	RegisterSm2dmaenFieldCaptdeEnumCaptde_2 RegisterSm2dmaenFieldCaptdeEnumType = 0x2

	// RegisterSm2dmaenFieldCaptdeEnumCaptde_3 A local reload (STS[RF] being set) sets the read DMA request.
	RegisterSm2dmaenFieldCaptdeEnumCaptde_3 RegisterSm2dmaenFieldCaptdeEnumType = 0x3

	RegisterSm2dmaenFieldCaptdeShift = 6
	RegisterSm2dmaenFieldCaptdeMask  = 0xc0
)

// GetCaptde Capture DMA Enable Source Select
func (r *RegisterSm2dmaenType) GetCaptde() RegisterSm2dmaenFieldCaptdeEnumType {
	return RegisterSm2dmaenFieldCaptdeEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm2dmaenFieldCaptdeMask) >> RegisterSm2dmaenFieldCaptdeShift)
}

// SetCaptde Capture DMA Enable Source Select
func (r *RegisterSm2dmaenType) SetCaptde(value RegisterSm2dmaenFieldCaptdeEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2dmaenFieldCaptdeMask)|(uint16(value)<<RegisterSm2dmaenFieldCaptdeShift))
}

type RegisterSm2dmaenFieldFandEnumType bool

const (
	// RegisterSm2dmaenFieldFandEnumFand_0 Selected FIFO watermarks are OR'ed together.
	RegisterSm2dmaenFieldFandEnumFand_0 RegisterSm2dmaenFieldFandEnumType = false

	// RegisterSm2dmaenFieldFandEnumFand_1 Selected FIFO watermarks are AND'ed together.
	RegisterSm2dmaenFieldFandEnumFand_1 RegisterSm2dmaenFieldFandEnumType = true

	RegisterSm2dmaenFieldFandShift = 8
	RegisterSm2dmaenFieldFandMask  = 0x100
)

// GetFand FIFO Watermark AND Control
func (r *RegisterSm2dmaenType) GetFand() RegisterSm2dmaenFieldFandEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2dmaenFieldFandMask) != 0
}

// SetFand FIFO Watermark AND Control
func (r *RegisterSm2dmaenType) SetFand(value RegisterSm2dmaenFieldFandEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2dmaenFieldFandMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2dmaenFieldFandMask)
	}
}

type RegisterSm2dmaenFieldValdeEnumType bool

const (
	// RegisterSm2dmaenFieldValdeEnumValde_0 DMA write requests disabled
	RegisterSm2dmaenFieldValdeEnumValde_0 RegisterSm2dmaenFieldValdeEnumType = false

	// RegisterSm2dmaenFieldValdeEnumValde_1 DMA write requests for the VALx and FRACVALx registers enabled
	RegisterSm2dmaenFieldValdeEnumValde_1 RegisterSm2dmaenFieldValdeEnumType = true

	RegisterSm2dmaenFieldValdeShift = 9
	RegisterSm2dmaenFieldValdeMask  = 0x200
)

// GetValde Value Registers DMA Enable
func (r *RegisterSm2dmaenType) GetValde() RegisterSm2dmaenFieldValdeEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2dmaenFieldValdeMask) != 0
}

// SetValde Value Registers DMA Enable
func (r *RegisterSm2dmaenType) SetValde(value RegisterSm2dmaenFieldValdeEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2dmaenFieldValdeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2dmaenFieldValdeMask)
	}
}

// RegisterSm2tctrlType Output Trigger Control Register
type RegisterSm2tctrlType uint16

func (r *RegisterSm2tctrlType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2tctrlType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2tctrlType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2tctrlType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2tctrlType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm2tctrlFieldOut_trig_enEnumType uint8

const (
	// RegisterSm2tctrlFieldOuttrigenEnumOut_trig_en_0 PWM_OUT_TRIGx will not set when the counter value matches the VALx value.
	RegisterSm2tctrlFieldOuttrigenEnumOut_trig_en_0 RegisterSm2tctrlFieldOut_trig_enEnumType = 0x0

	// RegisterSm2tctrlFieldOuttrigenEnumOut_trig_en_1 PWM_OUT_TRIGx will set when the counter value matches the VALx value.
	RegisterSm2tctrlFieldOuttrigenEnumOut_trig_en_1 RegisterSm2tctrlFieldOut_trig_enEnumType = 0x1

	RegisterSm2tctrlFieldOuttrigenShift = 0
	RegisterSm2tctrlFieldOuttrigenMask  = 0x3f
)

// GetOuttrigen Output Trigger Enables
func (r *RegisterSm2tctrlType) GetOuttrigen() RegisterSm2tctrlFieldOut_trig_enEnumType {
	return RegisterSm2tctrlFieldOut_trig_enEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm2tctrlFieldOuttrigenMask) >> RegisterSm2tctrlFieldOuttrigenShift)
}

// SetOuttrigen Output Trigger Enables
func (r *RegisterSm2tctrlType) SetOuttrigen(value RegisterSm2tctrlFieldOut_trig_enEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2tctrlFieldOuttrigenMask)|(uint16(value)<<RegisterSm2tctrlFieldOuttrigenShift))
}

type RegisterSm2tctrlFieldTrgfrqEnumType bool

const (
	// RegisterSm2tctrlFieldTrgfrqEnumTrgfrq_0 Trigger outputs are generated during every PWM period even if the PWM is not reloaded every period due to CTRL[LDFQ] being non-zero.
	RegisterSm2tctrlFieldTrgfrqEnumTrgfrq_0 RegisterSm2tctrlFieldTrgfrqEnumType = false

	// RegisterSm2tctrlFieldTrgfrqEnumTrgfrq_1 Trigger outputs are generated only during the final PWM period prior to a reload opportunity when the PWM is not reloaded every period due to CTRL[LDFQ] being non-zero.
	RegisterSm2tctrlFieldTrgfrqEnumTrgfrq_1 RegisterSm2tctrlFieldTrgfrqEnumType = true

	RegisterSm2tctrlFieldTrgfrqShift = 12
	RegisterSm2tctrlFieldTrgfrqMask  = 0x1000
)

// GetTrgfrq Trigger frequency
func (r *RegisterSm2tctrlType) GetTrgfrq() RegisterSm2tctrlFieldTrgfrqEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2tctrlFieldTrgfrqMask) != 0
}

// SetTrgfrq Trigger frequency
func (r *RegisterSm2tctrlType) SetTrgfrq(value RegisterSm2tctrlFieldTrgfrqEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2tctrlFieldTrgfrqMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2tctrlFieldTrgfrqMask)
	}
}

type RegisterSm2tctrlFieldPwbot1EnumType bool

const (
	// RegisterSm2tctrlFieldPwbot1EnumPwbot1_0 Route the PWM_OUT_TRIG1 signal to PWM_OUT_TRIG1 port.
	RegisterSm2tctrlFieldPwbot1EnumPwbot1_0 RegisterSm2tctrlFieldPwbot1EnumType = false

	// RegisterSm2tctrlFieldPwbot1EnumPwbot1_1 Route the PWMB output to the PWM_OUT_TRIG1 port.
	RegisterSm2tctrlFieldPwbot1EnumPwbot1_1 RegisterSm2tctrlFieldPwbot1EnumType = true

	RegisterSm2tctrlFieldPwbot1Shift = 14
	RegisterSm2tctrlFieldPwbot1Mask  = 0x4000
)

// GetPwbot1 Output Trigger 1 Source Select
func (r *RegisterSm2tctrlType) GetPwbot1() RegisterSm2tctrlFieldPwbot1EnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2tctrlFieldPwbot1Mask) != 0
}

// SetPwbot1 Output Trigger 1 Source Select
func (r *RegisterSm2tctrlType) SetPwbot1(value RegisterSm2tctrlFieldPwbot1EnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2tctrlFieldPwbot1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2tctrlFieldPwbot1Mask)
	}
}

type RegisterSm2tctrlFieldPwaot0EnumType bool

const (
	// RegisterSm2tctrlFieldPwaot0EnumPwaot0_0 Route the PWM_OUT_TRIG0 signal to PWM_OUT_TRIG0 port.
	RegisterSm2tctrlFieldPwaot0EnumPwaot0_0 RegisterSm2tctrlFieldPwaot0EnumType = false

	// RegisterSm2tctrlFieldPwaot0EnumPwaot0_1 Route the PWMA output to the PWM_OUT_TRIG0 port.
	RegisterSm2tctrlFieldPwaot0EnumPwaot0_1 RegisterSm2tctrlFieldPwaot0EnumType = true

	RegisterSm2tctrlFieldPwaot0Shift = 15
	RegisterSm2tctrlFieldPwaot0Mask  = 0x8000
)

// GetPwaot0 Output Trigger 0 Source Select
func (r *RegisterSm2tctrlType) GetPwaot0() RegisterSm2tctrlFieldPwaot0EnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2tctrlFieldPwaot0Mask) != 0
}

// SetPwaot0 Output Trigger 0 Source Select
func (r *RegisterSm2tctrlType) SetPwaot0(value RegisterSm2tctrlFieldPwaot0EnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2tctrlFieldPwaot0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2tctrlFieldPwaot0Mask)
	}
}

// RegisterSm2dismap0Type Fault Disable Mapping Register 0
type RegisterSm2dismap0Type uint16

func (r *RegisterSm2dismap0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2dismap0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2dismap0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2dismap0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2dismap0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2dismap0FieldDis0aShift = 0
	RegisterSm2dismap0FieldDis0aMask  = 0xf
)

// GetDis0a PWM_A Fault Disable Mask 0
func (r *RegisterSm2dismap0Type) GetDis0a() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2dismap0FieldDis0aMask) >> RegisterSm2dismap0FieldDis0aShift)
}

// SetDis0a PWM_A Fault Disable Mask 0
func (r *RegisterSm2dismap0Type) SetDis0a(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2dismap0FieldDis0aMask)|(uint16(value)<<RegisterSm2dismap0FieldDis0aShift))
}

const (
	RegisterSm2dismap0FieldDis0bShift = 4
	RegisterSm2dismap0FieldDis0bMask  = 0xf0
)

// GetDis0b PWM_B Fault Disable Mask 0
func (r *RegisterSm2dismap0Type) GetDis0b() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2dismap0FieldDis0bMask) >> RegisterSm2dismap0FieldDis0bShift)
}

// SetDis0b PWM_B Fault Disable Mask 0
func (r *RegisterSm2dismap0Type) SetDis0b(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2dismap0FieldDis0bMask)|(uint16(value)<<RegisterSm2dismap0FieldDis0bShift))
}

const (
	RegisterSm2dismap0FieldDis0xShift = 8
	RegisterSm2dismap0FieldDis0xMask  = 0xf00
)

// GetDis0x PWM_X Fault Disable Mask 0
func (r *RegisterSm2dismap0Type) GetDis0x() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2dismap0FieldDis0xMask) >> RegisterSm2dismap0FieldDis0xShift)
}

// SetDis0x PWM_X Fault Disable Mask 0
func (r *RegisterSm2dismap0Type) SetDis0x(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2dismap0FieldDis0xMask)|(uint16(value)<<RegisterSm2dismap0FieldDis0xShift))
}

// RegisterSm2dismap1Type Fault Disable Mapping Register 1
type RegisterSm2dismap1Type uint16

func (r *RegisterSm2dismap1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2dismap1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2dismap1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2dismap1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2dismap1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2dismap1FieldDis1aShift = 0
	RegisterSm2dismap1FieldDis1aMask  = 0xf
)

// GetDis1a PWM_A Fault Disable Mask 1
func (r *RegisterSm2dismap1Type) GetDis1a() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2dismap1FieldDis1aMask) >> RegisterSm2dismap1FieldDis1aShift)
}

// SetDis1a PWM_A Fault Disable Mask 1
func (r *RegisterSm2dismap1Type) SetDis1a(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2dismap1FieldDis1aMask)|(uint16(value)<<RegisterSm2dismap1FieldDis1aShift))
}

const (
	RegisterSm2dismap1FieldDis1bShift = 4
	RegisterSm2dismap1FieldDis1bMask  = 0xf0
)

// GetDis1b PWM_B Fault Disable Mask 1
func (r *RegisterSm2dismap1Type) GetDis1b() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2dismap1FieldDis1bMask) >> RegisterSm2dismap1FieldDis1bShift)
}

// SetDis1b PWM_B Fault Disable Mask 1
func (r *RegisterSm2dismap1Type) SetDis1b(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2dismap1FieldDis1bMask)|(uint16(value)<<RegisterSm2dismap1FieldDis1bShift))
}

const (
	RegisterSm2dismap1FieldDis1xShift = 8
	RegisterSm2dismap1FieldDis1xMask  = 0xf00
)

// GetDis1x PWM_X Fault Disable Mask 1
func (r *RegisterSm2dismap1Type) GetDis1x() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2dismap1FieldDis1xMask) >> RegisterSm2dismap1FieldDis1xShift)
}

// SetDis1x PWM_X Fault Disable Mask 1
func (r *RegisterSm2dismap1Type) SetDis1x(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2dismap1FieldDis1xMask)|(uint16(value)<<RegisterSm2dismap1FieldDis1xShift))
}

// RegisterSm2dtcnt0Type Deadtime Count Register 0
type RegisterSm2dtcnt0Type uint16

func (r *RegisterSm2dtcnt0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2dtcnt0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2dtcnt0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2dtcnt0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2dtcnt0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2dtcnt0FieldDtcnt0Shift = 0
	RegisterSm2dtcnt0FieldDtcnt0Mask  = 0xffff
)

// GetDtcnt0 DTCNT0
func (r *RegisterSm2dtcnt0Type) GetDtcnt0() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm2dtcnt0FieldDtcnt0Mask) >> RegisterSm2dtcnt0FieldDtcnt0Shift)
}

// SetDtcnt0 DTCNT0
func (r *RegisterSm2dtcnt0Type) SetDtcnt0(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2dtcnt0FieldDtcnt0Mask)|(uint16(value)<<RegisterSm2dtcnt0FieldDtcnt0Shift))
}

// RegisterSm2dtcnt1Type Deadtime Count Register 1
type RegisterSm2dtcnt1Type uint16

func (r *RegisterSm2dtcnt1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2dtcnt1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2dtcnt1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2dtcnt1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2dtcnt1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2dtcnt1FieldDtcnt1Shift = 0
	RegisterSm2dtcnt1FieldDtcnt1Mask  = 0xffff
)

// GetDtcnt1 DTCNT1
func (r *RegisterSm2dtcnt1Type) GetDtcnt1() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm2dtcnt1FieldDtcnt1Mask) >> RegisterSm2dtcnt1FieldDtcnt1Shift)
}

// SetDtcnt1 DTCNT1
func (r *RegisterSm2dtcnt1Type) SetDtcnt1(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2dtcnt1FieldDtcnt1Mask)|(uint16(value)<<RegisterSm2dtcnt1FieldDtcnt1Shift))
}

// RegisterSm2captctrlaType Capture Control A Register
type RegisterSm2captctrlaType uint16

func (r *RegisterSm2captctrlaType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2captctrlaType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2captctrlaType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2captctrlaType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2captctrlaType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm2captctrlaFieldArmaEnumType bool

const (
	// RegisterSm2captctrlaFieldArmaEnumArma_0 Input capture operation is disabled.
	RegisterSm2captctrlaFieldArmaEnumArma_0 RegisterSm2captctrlaFieldArmaEnumType = false

	// RegisterSm2captctrlaFieldArmaEnumArma_1 Input capture operation as specified by CAPTCTRLA[EDGAx] is enabled.
	RegisterSm2captctrlaFieldArmaEnumArma_1 RegisterSm2captctrlaFieldArmaEnumType = true

	RegisterSm2captctrlaFieldArmaShift = 0
	RegisterSm2captctrlaFieldArmaMask  = 0x1
)

// GetArma Arm A
func (r *RegisterSm2captctrlaType) GetArma() RegisterSm2captctrlaFieldArmaEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2captctrlaFieldArmaMask) != 0
}

// SetArma Arm A
func (r *RegisterSm2captctrlaType) SetArma(value RegisterSm2captctrlaFieldArmaEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2captctrlaFieldArmaMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2captctrlaFieldArmaMask)
	}
}

type RegisterSm2captctrlaFieldOneshotaEnumType bool

const (
	// RegisterSm2captctrlaFieldOneshotaEnumOneshota_0 Free running mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after CAPTCTRLA[ARMA] is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and capture circuit 0 is re-armed. The process continues indefinitely.If only one of the capture circuits is enabled, then captures continue indefinitely on the enabled capture circuit.
	RegisterSm2captctrlaFieldOneshotaEnumOneshota_0 RegisterSm2captctrlaFieldOneshotaEnumType = false

	// RegisterSm2captctrlaFieldOneshotaEnumOneshota_1 One shot mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after CAPTCTRLA[ARMA] is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and CAPTCTRLA[ARMA] is cleared. No further captures will be performed until CAPTCTRLA[ARMA] is set again.If only one of the capture circuits is enabled, then a single capture will occur on the enabled capture circuit and CAPTCTRLA[ARMA] is then cleared.
	RegisterSm2captctrlaFieldOneshotaEnumOneshota_1 RegisterSm2captctrlaFieldOneshotaEnumType = true

	RegisterSm2captctrlaFieldOneshotaShift = 1
	RegisterSm2captctrlaFieldOneshotaMask  = 0x2
)

// GetOneshota One Shot Mode A
func (r *RegisterSm2captctrlaType) GetOneshota() RegisterSm2captctrlaFieldOneshotaEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2captctrlaFieldOneshotaMask) != 0
}

// SetOneshota One Shot Mode A
func (r *RegisterSm2captctrlaType) SetOneshota(value RegisterSm2captctrlaFieldOneshotaEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2captctrlaFieldOneshotaMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2captctrlaFieldOneshotaMask)
	}
}

type RegisterSm2captctrlaFieldEdga0EnumType uint8

const (
	// RegisterSm2captctrlaFieldEdga0EnumEdga0_0 Disabled
	RegisterSm2captctrlaFieldEdga0EnumEdga0_0 RegisterSm2captctrlaFieldEdga0EnumType = 0x0

	// RegisterSm2captctrlaFieldEdga0EnumEdga0_1 Capture falling edges
	RegisterSm2captctrlaFieldEdga0EnumEdga0_1 RegisterSm2captctrlaFieldEdga0EnumType = 0x1

	// RegisterSm2captctrlaFieldEdga0EnumEdga0_2 Capture rising edges
	RegisterSm2captctrlaFieldEdga0EnumEdga0_2 RegisterSm2captctrlaFieldEdga0EnumType = 0x2

	// RegisterSm2captctrlaFieldEdga0EnumEdga0_3 Capture any edge
	RegisterSm2captctrlaFieldEdga0EnumEdga0_3 RegisterSm2captctrlaFieldEdga0EnumType = 0x3

	RegisterSm2captctrlaFieldEdga0Shift = 2
	RegisterSm2captctrlaFieldEdga0Mask  = 0xc
)

// GetEdga0 Edge A 0
func (r *RegisterSm2captctrlaType) GetEdga0() RegisterSm2captctrlaFieldEdga0EnumType {
	return RegisterSm2captctrlaFieldEdga0EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm2captctrlaFieldEdga0Mask) >> RegisterSm2captctrlaFieldEdga0Shift)
}

// SetEdga0 Edge A 0
func (r *RegisterSm2captctrlaType) SetEdga0(value RegisterSm2captctrlaFieldEdga0EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2captctrlaFieldEdga0Mask)|(uint16(value)<<RegisterSm2captctrlaFieldEdga0Shift))
}

type RegisterSm2captctrlaFieldEdga1EnumType uint8

const (
	// RegisterSm2captctrlaFieldEdga1EnumEdga1_0 Disabled
	RegisterSm2captctrlaFieldEdga1EnumEdga1_0 RegisterSm2captctrlaFieldEdga1EnumType = 0x0

	// RegisterSm2captctrlaFieldEdga1EnumEdga1_1 Capture falling edges
	RegisterSm2captctrlaFieldEdga1EnumEdga1_1 RegisterSm2captctrlaFieldEdga1EnumType = 0x1

	// RegisterSm2captctrlaFieldEdga1EnumEdga1_2 Capture rising edges
	RegisterSm2captctrlaFieldEdga1EnumEdga1_2 RegisterSm2captctrlaFieldEdga1EnumType = 0x2

	// RegisterSm2captctrlaFieldEdga1EnumEdga1_3 Capture any edge
	RegisterSm2captctrlaFieldEdga1EnumEdga1_3 RegisterSm2captctrlaFieldEdga1EnumType = 0x3

	RegisterSm2captctrlaFieldEdga1Shift = 4
	RegisterSm2captctrlaFieldEdga1Mask  = 0x30
)

// GetEdga1 Edge A 1
func (r *RegisterSm2captctrlaType) GetEdga1() RegisterSm2captctrlaFieldEdga1EnumType {
	return RegisterSm2captctrlaFieldEdga1EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm2captctrlaFieldEdga1Mask) >> RegisterSm2captctrlaFieldEdga1Shift)
}

// SetEdga1 Edge A 1
func (r *RegisterSm2captctrlaType) SetEdga1(value RegisterSm2captctrlaFieldEdga1EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2captctrlaFieldEdga1Mask)|(uint16(value)<<RegisterSm2captctrlaFieldEdga1Shift))
}

type RegisterSm2captctrlaFieldInp_selaEnumType bool

const (
	// RegisterSm2captctrlaFieldInpselaEnumInp_sela_0 Raw PWM_A input signal selected as source.
	RegisterSm2captctrlaFieldInpselaEnumInp_sela_0 RegisterSm2captctrlaFieldInp_selaEnumType = false

	// RegisterSm2captctrlaFieldInpselaEnumInp_sela_1 Output of edge counter/compare selected as source. Note that when this bitfield is set to 1, the internal edge counter is enabled and the rising and/or falling edges specified by the CAPTCTRLA[EDGA0] and CAPTCTRLA[EDGA1] fields are ignored. The software must still place a value other than 00 in either or both of the CAPTCTLRA[EDGA0] and/or CAPTCTRLA[EDGA1] fields in order to enable one or both of the capture registers.
	RegisterSm2captctrlaFieldInpselaEnumInp_sela_1 RegisterSm2captctrlaFieldInp_selaEnumType = true

	RegisterSm2captctrlaFieldInpselaShift = 6
	RegisterSm2captctrlaFieldInpselaMask  = 0x40
)

// GetInpsela Input Select A
func (r *RegisterSm2captctrlaType) GetInpsela() RegisterSm2captctrlaFieldInp_selaEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2captctrlaFieldInpselaMask) != 0
}

// SetInpsela Input Select A
func (r *RegisterSm2captctrlaType) SetInpsela(value RegisterSm2captctrlaFieldInp_selaEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2captctrlaFieldInpselaMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2captctrlaFieldInpselaMask)
	}
}

type RegisterSm2captctrlaFieldEdgcnta_enEnumType bool

const (
	// RegisterSm2captctrlaFieldEdgcntaenEnumEdgcnta_en_0 Edge counter disabled and held in reset
	RegisterSm2captctrlaFieldEdgcntaenEnumEdgcnta_en_0 RegisterSm2captctrlaFieldEdgcnta_enEnumType = false

	// RegisterSm2captctrlaFieldEdgcntaenEnumEdgcnta_en_1 Edge counter enabled
	RegisterSm2captctrlaFieldEdgcntaenEnumEdgcnta_en_1 RegisterSm2captctrlaFieldEdgcnta_enEnumType = true

	RegisterSm2captctrlaFieldEdgcntaenShift = 7
	RegisterSm2captctrlaFieldEdgcntaenMask  = 0x80
)

// GetEdgcntaen Edge Counter A Enable
func (r *RegisterSm2captctrlaType) GetEdgcntaen() RegisterSm2captctrlaFieldEdgcnta_enEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2captctrlaFieldEdgcntaenMask) != 0
}

// SetEdgcntaen Edge Counter A Enable
func (r *RegisterSm2captctrlaType) SetEdgcntaen(value RegisterSm2captctrlaFieldEdgcnta_enEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2captctrlaFieldEdgcntaenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2captctrlaFieldEdgcntaenMask)
	}
}

const (
	RegisterSm2captctrlaFieldCfawmShift = 8
	RegisterSm2captctrlaFieldCfawmMask  = 0x300
)

// GetCfawm Capture A FIFOs Water Mark
func (r *RegisterSm2captctrlaType) GetCfawm() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2captctrlaFieldCfawmMask) >> RegisterSm2captctrlaFieldCfawmShift)
}

// SetCfawm Capture A FIFOs Water Mark
func (r *RegisterSm2captctrlaType) SetCfawm(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2captctrlaFieldCfawmMask)|(uint16(value)<<RegisterSm2captctrlaFieldCfawmShift))
}

const (
	RegisterSm2captctrlaFieldCa0cntShift = 10
	RegisterSm2captctrlaFieldCa0cntMask  = 0x1c00
)

// GetCa0cnt Capture A0 FIFO Word Count
func (r *RegisterSm2captctrlaType) GetCa0cnt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2captctrlaFieldCa0cntMask) >> RegisterSm2captctrlaFieldCa0cntShift)
}

const (
	RegisterSm2captctrlaFieldCa1cntShift = 13
	RegisterSm2captctrlaFieldCa1cntMask  = 0xe000
)

// GetCa1cnt Capture A1 FIFO Word Count
func (r *RegisterSm2captctrlaType) GetCa1cnt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2captctrlaFieldCa1cntMask) >> RegisterSm2captctrlaFieldCa1cntShift)
}

// RegisterSm2captcompaType Capture Compare A Register
type RegisterSm2captcompaType uint16

func (r *RegisterSm2captcompaType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2captcompaType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2captcompaType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2captcompaType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2captcompaType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2captcompaFieldEdgcmpaShift = 0
	RegisterSm2captcompaFieldEdgcmpaMask  = 0xff
)

// GetEdgcmpa Edge Compare A
func (r *RegisterSm2captcompaType) GetEdgcmpa() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2captcompaFieldEdgcmpaMask) >> RegisterSm2captcompaFieldEdgcmpaShift)
}

// SetEdgcmpa Edge Compare A
func (r *RegisterSm2captcompaType) SetEdgcmpa(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2captcompaFieldEdgcmpaMask)|(uint16(value)<<RegisterSm2captcompaFieldEdgcmpaShift))
}

const (
	RegisterSm2captcompaFieldEdgcntaShift = 8
	RegisterSm2captcompaFieldEdgcntaMask  = 0xff00
)

// GetEdgcnta Edge Counter A
func (r *RegisterSm2captcompaType) GetEdgcnta() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2captcompaFieldEdgcntaMask) >> RegisterSm2captcompaFieldEdgcntaShift)
}

// RegisterSm2captctrlbType Capture Control B Register
type RegisterSm2captctrlbType uint16

func (r *RegisterSm2captctrlbType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2captctrlbType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2captctrlbType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2captctrlbType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2captctrlbType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm2captctrlbFieldArmbEnumType bool

const (
	// RegisterSm2captctrlbFieldArmbEnumArmb_0 Input capture operation is disabled.
	RegisterSm2captctrlbFieldArmbEnumArmb_0 RegisterSm2captctrlbFieldArmbEnumType = false

	// RegisterSm2captctrlbFieldArmbEnumArmb_1 Input capture operation as specified by CAPTCTRLB[EDGBx] is enabled.
	RegisterSm2captctrlbFieldArmbEnumArmb_1 RegisterSm2captctrlbFieldArmbEnumType = true

	RegisterSm2captctrlbFieldArmbShift = 0
	RegisterSm2captctrlbFieldArmbMask  = 0x1
)

// GetArmb Arm B
func (r *RegisterSm2captctrlbType) GetArmb() RegisterSm2captctrlbFieldArmbEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2captctrlbFieldArmbMask) != 0
}

// SetArmb Arm B
func (r *RegisterSm2captctrlbType) SetArmb(value RegisterSm2captctrlbFieldArmbEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2captctrlbFieldArmbMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2captctrlbFieldArmbMask)
	}
}

type RegisterSm2captctrlbFieldOneshotbEnumType bool

const (
	// RegisterSm2captctrlbFieldOneshotbEnumOneshotb_0 Free running mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after CAPTCTRLB[ARMB] is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and capture circuit 0 is re-armed. The process continues indefinitely.If only one of the capture circuits is enabled, then captures continue indefinitely on the enabled capture circuit.
	RegisterSm2captctrlbFieldOneshotbEnumOneshotb_0 RegisterSm2captctrlbFieldOneshotbEnumType = false

	// RegisterSm2captctrlbFieldOneshotbEnumOneshotb_1 One shot mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after CAPTCTRLB[ARMB] is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and CAPTCTRLB[ARMB] is cleared. No further captures will be performed until CAPTCTRLB[ARMB] is set again.If only one of the capture circuits is enabled, then a single capture will occur on the enabled capture circuit and CAPTCTRLB[ARMB] is then cleared.
	RegisterSm2captctrlbFieldOneshotbEnumOneshotb_1 RegisterSm2captctrlbFieldOneshotbEnumType = true

	RegisterSm2captctrlbFieldOneshotbShift = 1
	RegisterSm2captctrlbFieldOneshotbMask  = 0x2
)

// GetOneshotb One Shot Mode B
func (r *RegisterSm2captctrlbType) GetOneshotb() RegisterSm2captctrlbFieldOneshotbEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2captctrlbFieldOneshotbMask) != 0
}

// SetOneshotb One Shot Mode B
func (r *RegisterSm2captctrlbType) SetOneshotb(value RegisterSm2captctrlbFieldOneshotbEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2captctrlbFieldOneshotbMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2captctrlbFieldOneshotbMask)
	}
}

type RegisterSm2captctrlbFieldEdgb0EnumType uint8

const (
	// RegisterSm2captctrlbFieldEdgb0EnumEdgb0_0 Disabled
	RegisterSm2captctrlbFieldEdgb0EnumEdgb0_0 RegisterSm2captctrlbFieldEdgb0EnumType = 0x0

	// RegisterSm2captctrlbFieldEdgb0EnumEdgb0_1 Capture falling edges
	RegisterSm2captctrlbFieldEdgb0EnumEdgb0_1 RegisterSm2captctrlbFieldEdgb0EnumType = 0x1

	// RegisterSm2captctrlbFieldEdgb0EnumEdgb0_2 Capture rising edges
	RegisterSm2captctrlbFieldEdgb0EnumEdgb0_2 RegisterSm2captctrlbFieldEdgb0EnumType = 0x2

	// RegisterSm2captctrlbFieldEdgb0EnumEdgb0_3 Capture any edge
	RegisterSm2captctrlbFieldEdgb0EnumEdgb0_3 RegisterSm2captctrlbFieldEdgb0EnumType = 0x3

	RegisterSm2captctrlbFieldEdgb0Shift = 2
	RegisterSm2captctrlbFieldEdgb0Mask  = 0xc
)

// GetEdgb0 Edge B 0
func (r *RegisterSm2captctrlbType) GetEdgb0() RegisterSm2captctrlbFieldEdgb0EnumType {
	return RegisterSm2captctrlbFieldEdgb0EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm2captctrlbFieldEdgb0Mask) >> RegisterSm2captctrlbFieldEdgb0Shift)
}

// SetEdgb0 Edge B 0
func (r *RegisterSm2captctrlbType) SetEdgb0(value RegisterSm2captctrlbFieldEdgb0EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2captctrlbFieldEdgb0Mask)|(uint16(value)<<RegisterSm2captctrlbFieldEdgb0Shift))
}

type RegisterSm2captctrlbFieldEdgb1EnumType uint8

const (
	// RegisterSm2captctrlbFieldEdgb1EnumEdgb1_0 Disabled
	RegisterSm2captctrlbFieldEdgb1EnumEdgb1_0 RegisterSm2captctrlbFieldEdgb1EnumType = 0x0

	// RegisterSm2captctrlbFieldEdgb1EnumEdgb1_1 Capture falling edges
	RegisterSm2captctrlbFieldEdgb1EnumEdgb1_1 RegisterSm2captctrlbFieldEdgb1EnumType = 0x1

	// RegisterSm2captctrlbFieldEdgb1EnumEdgb1_2 Capture rising edges
	RegisterSm2captctrlbFieldEdgb1EnumEdgb1_2 RegisterSm2captctrlbFieldEdgb1EnumType = 0x2

	// RegisterSm2captctrlbFieldEdgb1EnumEdgb1_3 Capture any edge
	RegisterSm2captctrlbFieldEdgb1EnumEdgb1_3 RegisterSm2captctrlbFieldEdgb1EnumType = 0x3

	RegisterSm2captctrlbFieldEdgb1Shift = 4
	RegisterSm2captctrlbFieldEdgb1Mask  = 0x30
)

// GetEdgb1 Edge B 1
func (r *RegisterSm2captctrlbType) GetEdgb1() RegisterSm2captctrlbFieldEdgb1EnumType {
	return RegisterSm2captctrlbFieldEdgb1EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm2captctrlbFieldEdgb1Mask) >> RegisterSm2captctrlbFieldEdgb1Shift)
}

// SetEdgb1 Edge B 1
func (r *RegisterSm2captctrlbType) SetEdgb1(value RegisterSm2captctrlbFieldEdgb1EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2captctrlbFieldEdgb1Mask)|(uint16(value)<<RegisterSm2captctrlbFieldEdgb1Shift))
}

type RegisterSm2captctrlbFieldInp_selbEnumType bool

const (
	// RegisterSm2captctrlbFieldInpselbEnumInp_selb_0 Raw PWM_B input signal selected as source.
	RegisterSm2captctrlbFieldInpselbEnumInp_selb_0 RegisterSm2captctrlbFieldInp_selbEnumType = false

	// RegisterSm2captctrlbFieldInpselbEnumInp_selb_1 Output of edge counter/compare selected as source. Note that when this bitfield is set to 1, the internal edge counter is enabled and the rising and/or falling edges specified by the CAPTCTRLB[EDGB0] and CAPTCTRLB[EDGB1] fields are ignored. The software must still place a value other than 00 in either or both of the CAPTCTLRB[EDGB0] and/or CAPTCTRLB[EDGB1] fields in order to enable one or both of the capture registers.
	RegisterSm2captctrlbFieldInpselbEnumInp_selb_1 RegisterSm2captctrlbFieldInp_selbEnumType = true

	RegisterSm2captctrlbFieldInpselbShift = 6
	RegisterSm2captctrlbFieldInpselbMask  = 0x40
)

// GetInpselb Input Select B
func (r *RegisterSm2captctrlbType) GetInpselb() RegisterSm2captctrlbFieldInp_selbEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2captctrlbFieldInpselbMask) != 0
}

// SetInpselb Input Select B
func (r *RegisterSm2captctrlbType) SetInpselb(value RegisterSm2captctrlbFieldInp_selbEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2captctrlbFieldInpselbMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2captctrlbFieldInpselbMask)
	}
}

type RegisterSm2captctrlbFieldEdgcntb_enEnumType bool

const (
	// RegisterSm2captctrlbFieldEdgcntbenEnumEdgcntb_en_0 Edge counter disabled and held in reset
	RegisterSm2captctrlbFieldEdgcntbenEnumEdgcntb_en_0 RegisterSm2captctrlbFieldEdgcntb_enEnumType = false

	// RegisterSm2captctrlbFieldEdgcntbenEnumEdgcntb_en_1 Edge counter enabled
	RegisterSm2captctrlbFieldEdgcntbenEnumEdgcntb_en_1 RegisterSm2captctrlbFieldEdgcntb_enEnumType = true

	RegisterSm2captctrlbFieldEdgcntbenShift = 7
	RegisterSm2captctrlbFieldEdgcntbenMask  = 0x80
)

// GetEdgcntben Edge Counter B Enable
func (r *RegisterSm2captctrlbType) GetEdgcntben() RegisterSm2captctrlbFieldEdgcntb_enEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2captctrlbFieldEdgcntbenMask) != 0
}

// SetEdgcntben Edge Counter B Enable
func (r *RegisterSm2captctrlbType) SetEdgcntben(value RegisterSm2captctrlbFieldEdgcntb_enEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2captctrlbFieldEdgcntbenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2captctrlbFieldEdgcntbenMask)
	}
}

const (
	RegisterSm2captctrlbFieldCfbwmShift = 8
	RegisterSm2captctrlbFieldCfbwmMask  = 0x300
)

// GetCfbwm Capture B FIFOs Water Mark
func (r *RegisterSm2captctrlbType) GetCfbwm() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2captctrlbFieldCfbwmMask) >> RegisterSm2captctrlbFieldCfbwmShift)
}

// SetCfbwm Capture B FIFOs Water Mark
func (r *RegisterSm2captctrlbType) SetCfbwm(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2captctrlbFieldCfbwmMask)|(uint16(value)<<RegisterSm2captctrlbFieldCfbwmShift))
}

const (
	RegisterSm2captctrlbFieldCb0cntShift = 10
	RegisterSm2captctrlbFieldCb0cntMask  = 0x1c00
)

// GetCb0cnt Capture B0 FIFO Word Count
func (r *RegisterSm2captctrlbType) GetCb0cnt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2captctrlbFieldCb0cntMask) >> RegisterSm2captctrlbFieldCb0cntShift)
}

const (
	RegisterSm2captctrlbFieldCb1cntShift = 13
	RegisterSm2captctrlbFieldCb1cntMask  = 0xe000
)

// GetCb1cnt Capture B1 FIFO Word Count
func (r *RegisterSm2captctrlbType) GetCb1cnt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2captctrlbFieldCb1cntMask) >> RegisterSm2captctrlbFieldCb1cntShift)
}

// RegisterSm2captcompbType Capture Compare B Register
type RegisterSm2captcompbType uint16

func (r *RegisterSm2captcompbType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2captcompbType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2captcompbType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2captcompbType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2captcompbType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2captcompbFieldEdgcmpbShift = 0
	RegisterSm2captcompbFieldEdgcmpbMask  = 0xff
)

// GetEdgcmpb Edge Compare B
func (r *RegisterSm2captcompbType) GetEdgcmpb() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2captcompbFieldEdgcmpbMask) >> RegisterSm2captcompbFieldEdgcmpbShift)
}

// SetEdgcmpb Edge Compare B
func (r *RegisterSm2captcompbType) SetEdgcmpb(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2captcompbFieldEdgcmpbMask)|(uint16(value)<<RegisterSm2captcompbFieldEdgcmpbShift))
}

const (
	RegisterSm2captcompbFieldEdgcntbShift = 8
	RegisterSm2captcompbFieldEdgcntbMask  = 0xff00
)

// GetEdgcntb Edge Counter B
func (r *RegisterSm2captcompbType) GetEdgcntb() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2captcompbFieldEdgcntbMask) >> RegisterSm2captcompbFieldEdgcntbShift)
}

// RegisterSm2captctrlxType Capture Control X Register
type RegisterSm2captctrlxType uint16

func (r *RegisterSm2captctrlxType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2captctrlxType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2captctrlxType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2captctrlxType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2captctrlxType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm2captctrlxFieldArmxEnumType bool

const (
	// RegisterSm2captctrlxFieldArmxEnumArmx_0 Input capture operation is disabled.
	RegisterSm2captctrlxFieldArmxEnumArmx_0 RegisterSm2captctrlxFieldArmxEnumType = false

	// RegisterSm2captctrlxFieldArmxEnumArmx_1 Input capture operation as specified by CAPTCTRLX[EDGXx] is enabled.
	RegisterSm2captctrlxFieldArmxEnumArmx_1 RegisterSm2captctrlxFieldArmxEnumType = true

	RegisterSm2captctrlxFieldArmxShift = 0
	RegisterSm2captctrlxFieldArmxMask  = 0x1
)

// GetArmx Arm X
func (r *RegisterSm2captctrlxType) GetArmx() RegisterSm2captctrlxFieldArmxEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2captctrlxFieldArmxMask) != 0
}

// SetArmx Arm X
func (r *RegisterSm2captctrlxType) SetArmx(value RegisterSm2captctrlxFieldArmxEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2captctrlxFieldArmxMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2captctrlxFieldArmxMask)
	}
}

type RegisterSm2captctrlxFieldOneshotxEnumType bool

const (
	// RegisterSm2captctrlxFieldOneshotxEnumOneshotx_0 Free running mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after the ARMX bit is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and capture circuit 0 is re-armed. The process continues indefinitely.If only one of the capture circuits is enabled, then captures continue indefinitely on the enabled capture circuit.
	RegisterSm2captctrlxFieldOneshotxEnumOneshotx_0 RegisterSm2captctrlxFieldOneshotxEnumType = false

	// RegisterSm2captctrlxFieldOneshotxEnumOneshotx_1 One shot mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after the ARMX bit is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and the ARMX bit is cleared. No further captures will be performed until the ARMX bit is set again.If only one of the capture circuits is enabled, then a single capture will occur on the enabled capture circuit and the ARMX bit is then cleared.
	RegisterSm2captctrlxFieldOneshotxEnumOneshotx_1 RegisterSm2captctrlxFieldOneshotxEnumType = true

	RegisterSm2captctrlxFieldOneshotxShift = 1
	RegisterSm2captctrlxFieldOneshotxMask  = 0x2
)

// GetOneshotx One Shot Mode Aux
func (r *RegisterSm2captctrlxType) GetOneshotx() RegisterSm2captctrlxFieldOneshotxEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2captctrlxFieldOneshotxMask) != 0
}

// SetOneshotx One Shot Mode Aux
func (r *RegisterSm2captctrlxType) SetOneshotx(value RegisterSm2captctrlxFieldOneshotxEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2captctrlxFieldOneshotxMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2captctrlxFieldOneshotxMask)
	}
}

type RegisterSm2captctrlxFieldEdgx0EnumType uint8

const (
	// RegisterSm2captctrlxFieldEdgx0EnumEdgx0_0 Disabled
	RegisterSm2captctrlxFieldEdgx0EnumEdgx0_0 RegisterSm2captctrlxFieldEdgx0EnumType = 0x0

	// RegisterSm2captctrlxFieldEdgx0EnumEdgx0_1 Capture falling edges
	RegisterSm2captctrlxFieldEdgx0EnumEdgx0_1 RegisterSm2captctrlxFieldEdgx0EnumType = 0x1

	// RegisterSm2captctrlxFieldEdgx0EnumEdgx0_2 Capture rising edges
	RegisterSm2captctrlxFieldEdgx0EnumEdgx0_2 RegisterSm2captctrlxFieldEdgx0EnumType = 0x2

	// RegisterSm2captctrlxFieldEdgx0EnumEdgx0_3 Capture any edge
	RegisterSm2captctrlxFieldEdgx0EnumEdgx0_3 RegisterSm2captctrlxFieldEdgx0EnumType = 0x3

	RegisterSm2captctrlxFieldEdgx0Shift = 2
	RegisterSm2captctrlxFieldEdgx0Mask  = 0xc
)

// GetEdgx0 Edge X 0
func (r *RegisterSm2captctrlxType) GetEdgx0() RegisterSm2captctrlxFieldEdgx0EnumType {
	return RegisterSm2captctrlxFieldEdgx0EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm2captctrlxFieldEdgx0Mask) >> RegisterSm2captctrlxFieldEdgx0Shift)
}

// SetEdgx0 Edge X 0
func (r *RegisterSm2captctrlxType) SetEdgx0(value RegisterSm2captctrlxFieldEdgx0EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2captctrlxFieldEdgx0Mask)|(uint16(value)<<RegisterSm2captctrlxFieldEdgx0Shift))
}

type RegisterSm2captctrlxFieldEdgx1EnumType uint8

const (
	// RegisterSm2captctrlxFieldEdgx1EnumEdgx1_0 Disabled
	RegisterSm2captctrlxFieldEdgx1EnumEdgx1_0 RegisterSm2captctrlxFieldEdgx1EnumType = 0x0

	// RegisterSm2captctrlxFieldEdgx1EnumEdgx1_1 Capture falling edges
	RegisterSm2captctrlxFieldEdgx1EnumEdgx1_1 RegisterSm2captctrlxFieldEdgx1EnumType = 0x1

	// RegisterSm2captctrlxFieldEdgx1EnumEdgx1_2 Capture rising edges
	RegisterSm2captctrlxFieldEdgx1EnumEdgx1_2 RegisterSm2captctrlxFieldEdgx1EnumType = 0x2

	// RegisterSm2captctrlxFieldEdgx1EnumEdgx1_3 Capture any edge
	RegisterSm2captctrlxFieldEdgx1EnumEdgx1_3 RegisterSm2captctrlxFieldEdgx1EnumType = 0x3

	RegisterSm2captctrlxFieldEdgx1Shift = 4
	RegisterSm2captctrlxFieldEdgx1Mask  = 0x30
)

// GetEdgx1 Edge X 1
func (r *RegisterSm2captctrlxType) GetEdgx1() RegisterSm2captctrlxFieldEdgx1EnumType {
	return RegisterSm2captctrlxFieldEdgx1EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm2captctrlxFieldEdgx1Mask) >> RegisterSm2captctrlxFieldEdgx1Shift)
}

// SetEdgx1 Edge X 1
func (r *RegisterSm2captctrlxType) SetEdgx1(value RegisterSm2captctrlxFieldEdgx1EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2captctrlxFieldEdgx1Mask)|(uint16(value)<<RegisterSm2captctrlxFieldEdgx1Shift))
}

type RegisterSm2captctrlxFieldInp_selxEnumType bool

const (
	// RegisterSm2captctrlxFieldInpselxEnumInp_selx_0 Raw PWM_X input signal selected as source.
	RegisterSm2captctrlxFieldInpselxEnumInp_selx_0 RegisterSm2captctrlxFieldInp_selxEnumType = false

	// RegisterSm2captctrlxFieldInpselxEnumInp_selx_1 Output of edge counter/compare selected as source. Note that when this bitfield is set to 1, the internal edge counter is enabled and the rising and/or falling edges specified by the CAPTCTRLX[EDGX0] and CAPTCTRLX[EDGX1] fields are ignored. The software must still place a value other than 00 in either or both of the CAPTCTLRX[EDGX0] and/or CAPTCTRLX[EDGX1] fields in order to enable one or both of the capture registers.
	RegisterSm2captctrlxFieldInpselxEnumInp_selx_1 RegisterSm2captctrlxFieldInp_selxEnumType = true

	RegisterSm2captctrlxFieldInpselxShift = 6
	RegisterSm2captctrlxFieldInpselxMask  = 0x40
)

// GetInpselx Input Select X
func (r *RegisterSm2captctrlxType) GetInpselx() RegisterSm2captctrlxFieldInp_selxEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2captctrlxFieldInpselxMask) != 0
}

// SetInpselx Input Select X
func (r *RegisterSm2captctrlxType) SetInpselx(value RegisterSm2captctrlxFieldInp_selxEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2captctrlxFieldInpselxMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2captctrlxFieldInpselxMask)
	}
}

type RegisterSm2captctrlxFieldEdgcntx_enEnumType bool

const (
	// RegisterSm2captctrlxFieldEdgcntxenEnumEdgcntx_en_0 Edge counter disabled and held in reset
	RegisterSm2captctrlxFieldEdgcntxenEnumEdgcntx_en_0 RegisterSm2captctrlxFieldEdgcntx_enEnumType = false

	// RegisterSm2captctrlxFieldEdgcntxenEnumEdgcntx_en_1 Edge counter enabled
	RegisterSm2captctrlxFieldEdgcntxenEnumEdgcntx_en_1 RegisterSm2captctrlxFieldEdgcntx_enEnumType = true

	RegisterSm2captctrlxFieldEdgcntxenShift = 7
	RegisterSm2captctrlxFieldEdgcntxenMask  = 0x80
)

// GetEdgcntxen Edge Counter X Enable
func (r *RegisterSm2captctrlxType) GetEdgcntxen() RegisterSm2captctrlxFieldEdgcntx_enEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm2captctrlxFieldEdgcntxenMask) != 0
}

// SetEdgcntxen Edge Counter X Enable
func (r *RegisterSm2captctrlxType) SetEdgcntxen(value RegisterSm2captctrlxFieldEdgcntx_enEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm2captctrlxFieldEdgcntxenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm2captctrlxFieldEdgcntxenMask)
	}
}

const (
	RegisterSm2captctrlxFieldCfxwmShift = 8
	RegisterSm2captctrlxFieldCfxwmMask  = 0x300
)

// GetCfxwm Capture X FIFOs Water Mark
func (r *RegisterSm2captctrlxType) GetCfxwm() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2captctrlxFieldCfxwmMask) >> RegisterSm2captctrlxFieldCfxwmShift)
}

// SetCfxwm Capture X FIFOs Water Mark
func (r *RegisterSm2captctrlxType) SetCfxwm(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2captctrlxFieldCfxwmMask)|(uint16(value)<<RegisterSm2captctrlxFieldCfxwmShift))
}

const (
	RegisterSm2captctrlxFieldCx0cntShift = 10
	RegisterSm2captctrlxFieldCx0cntMask  = 0x1c00
)

// GetCx0cnt Capture X0 FIFO Word Count
func (r *RegisterSm2captctrlxType) GetCx0cnt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2captctrlxFieldCx0cntMask) >> RegisterSm2captctrlxFieldCx0cntShift)
}

const (
	RegisterSm2captctrlxFieldCx1cntShift = 13
	RegisterSm2captctrlxFieldCx1cntMask  = 0xe000
)

// GetCx1cnt Capture X1 FIFO Word Count
func (r *RegisterSm2captctrlxType) GetCx1cnt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2captctrlxFieldCx1cntMask) >> RegisterSm2captctrlxFieldCx1cntShift)
}

// RegisterSm2captcompxType Capture Compare X Register
type RegisterSm2captcompxType uint16

func (r *RegisterSm2captcompxType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2captcompxType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2captcompxType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2captcompxType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2captcompxType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2captcompxFieldEdgcmpxShift = 0
	RegisterSm2captcompxFieldEdgcmpxMask  = 0xff
)

// GetEdgcmpx Edge Compare X
func (r *RegisterSm2captcompxType) GetEdgcmpx() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2captcompxFieldEdgcmpxMask) >> RegisterSm2captcompxFieldEdgcmpxShift)
}

// SetEdgcmpx Edge Compare X
func (r *RegisterSm2captcompxType) SetEdgcmpx(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm2captcompxFieldEdgcmpxMask)|(uint16(value)<<RegisterSm2captcompxFieldEdgcmpxShift))
}

const (
	RegisterSm2captcompxFieldEdgcntxShift = 8
	RegisterSm2captcompxFieldEdgcntxMask  = 0xff00
)

// GetEdgcntx Edge Counter X
func (r *RegisterSm2captcompxType) GetEdgcntx() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2captcompxFieldEdgcntxMask) >> RegisterSm2captcompxFieldEdgcntxShift)
}

// RegisterSm2cval0Type Capture Value 0 Register
type RegisterSm2cval0Type uint16

func (r *RegisterSm2cval0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2cval0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2cval0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2cval0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2cval0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2cval0FieldCaptval0Shift = 0
	RegisterSm2cval0FieldCaptval0Mask  = 0xffff
)

// GetCaptval0 CAPTVAL0
func (r *RegisterSm2cval0Type) GetCaptval0() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm2cval0FieldCaptval0Mask) >> RegisterSm2cval0FieldCaptval0Shift)
}

// RegisterSm2cval0cycType Capture Value 0 Cycle Register
type RegisterSm2cval0cycType uint16

func (r *RegisterSm2cval0cycType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2cval0cycType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2cval0cycType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2cval0cycType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2cval0cycType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2cval0cycFieldCval0cycShift = 0
	RegisterSm2cval0cycFieldCval0cycMask  = 0xf
)

// GetCval0cyc CVAL0CYC
func (r *RegisterSm2cval0cycType) GetCval0cyc() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2cval0cycFieldCval0cycMask) >> RegisterSm2cval0cycFieldCval0cycShift)
}

// RegisterSm2cval1Type Capture Value 1 Register
type RegisterSm2cval1Type uint16

func (r *RegisterSm2cval1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2cval1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2cval1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2cval1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2cval1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2cval1FieldCaptval1Shift = 0
	RegisterSm2cval1FieldCaptval1Mask  = 0xffff
)

// GetCaptval1 CAPTVAL1
func (r *RegisterSm2cval1Type) GetCaptval1() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm2cval1FieldCaptval1Mask) >> RegisterSm2cval1FieldCaptval1Shift)
}

// RegisterSm2cval1cycType Capture Value 1 Cycle Register
type RegisterSm2cval1cycType uint16

func (r *RegisterSm2cval1cycType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2cval1cycType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2cval1cycType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2cval1cycType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2cval1cycType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2cval1cycFieldCval1cycShift = 0
	RegisterSm2cval1cycFieldCval1cycMask  = 0xf
)

// GetCval1cyc CVAL1CYC
func (r *RegisterSm2cval1cycType) GetCval1cyc() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2cval1cycFieldCval1cycMask) >> RegisterSm2cval1cycFieldCval1cycShift)
}

// RegisterSm2cval2Type Capture Value 2 Register
type RegisterSm2cval2Type uint16

func (r *RegisterSm2cval2Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2cval2Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2cval2Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2cval2Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2cval2Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2cval2FieldCaptval2Shift = 0
	RegisterSm2cval2FieldCaptval2Mask  = 0xffff
)

// GetCaptval2 CAPTVAL2
func (r *RegisterSm2cval2Type) GetCaptval2() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm2cval2FieldCaptval2Mask) >> RegisterSm2cval2FieldCaptval2Shift)
}

// RegisterSm2cval2cycType Capture Value 2 Cycle Register
type RegisterSm2cval2cycType uint16

func (r *RegisterSm2cval2cycType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2cval2cycType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2cval2cycType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2cval2cycType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2cval2cycType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2cval2cycFieldCval2cycShift = 0
	RegisterSm2cval2cycFieldCval2cycMask  = 0xf
)

// GetCval2cyc CVAL2CYC
func (r *RegisterSm2cval2cycType) GetCval2cyc() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2cval2cycFieldCval2cycMask) >> RegisterSm2cval2cycFieldCval2cycShift)
}

// RegisterSm2cval3Type Capture Value 3 Register
type RegisterSm2cval3Type uint16

func (r *RegisterSm2cval3Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2cval3Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2cval3Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2cval3Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2cval3Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2cval3FieldCaptval3Shift = 0
	RegisterSm2cval3FieldCaptval3Mask  = 0xffff
)

// GetCaptval3 CAPTVAL3
func (r *RegisterSm2cval3Type) GetCaptval3() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm2cval3FieldCaptval3Mask) >> RegisterSm2cval3FieldCaptval3Shift)
}

// RegisterSm2cval3cycType Capture Value 3 Cycle Register
type RegisterSm2cval3cycType uint16

func (r *RegisterSm2cval3cycType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2cval3cycType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2cval3cycType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2cval3cycType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2cval3cycType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2cval3cycFieldCval3cycShift = 0
	RegisterSm2cval3cycFieldCval3cycMask  = 0xf
)

// GetCval3cyc CVAL3CYC
func (r *RegisterSm2cval3cycType) GetCval3cyc() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2cval3cycFieldCval3cycMask) >> RegisterSm2cval3cycFieldCval3cycShift)
}

// RegisterSm2cval4Type Capture Value 4 Register
type RegisterSm2cval4Type uint16

func (r *RegisterSm2cval4Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2cval4Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2cval4Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2cval4Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2cval4Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2cval4FieldCaptval4Shift = 0
	RegisterSm2cval4FieldCaptval4Mask  = 0xffff
)

// GetCaptval4 CAPTVAL4
func (r *RegisterSm2cval4Type) GetCaptval4() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm2cval4FieldCaptval4Mask) >> RegisterSm2cval4FieldCaptval4Shift)
}

// RegisterSm2cval4cycType Capture Value 4 Cycle Register
type RegisterSm2cval4cycType uint16

func (r *RegisterSm2cval4cycType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2cval4cycType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2cval4cycType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2cval4cycType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2cval4cycType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2cval4cycFieldCval4cycShift = 0
	RegisterSm2cval4cycFieldCval4cycMask  = 0xf
)

// GetCval4cyc CVAL4CYC
func (r *RegisterSm2cval4cycType) GetCval4cyc() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2cval4cycFieldCval4cycMask) >> RegisterSm2cval4cycFieldCval4cycShift)
}

// RegisterSm2cval5Type Capture Value 5 Register
type RegisterSm2cval5Type uint16

func (r *RegisterSm2cval5Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2cval5Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2cval5Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2cval5Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2cval5Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2cval5FieldCaptval5Shift = 0
	RegisterSm2cval5FieldCaptval5Mask  = 0xffff
)

// GetCaptval5 CAPTVAL5
func (r *RegisterSm2cval5Type) GetCaptval5() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm2cval5FieldCaptval5Mask) >> RegisterSm2cval5FieldCaptval5Shift)
}

// RegisterSm2cval5cycType Capture Value 5 Cycle Register
type RegisterSm2cval5cycType uint16

func (r *RegisterSm2cval5cycType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm2cval5cycType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm2cval5cycType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm2cval5cycType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm2cval5cycType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm2cval5cycFieldCval5cycShift = 0
	RegisterSm2cval5cycFieldCval5cycMask  = 0xf
)

// GetCval5cyc CVAL5CYC
func (r *RegisterSm2cval5cycType) GetCval5cyc() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm2cval5cycFieldCval5cycMask) >> RegisterSm2cval5cycFieldCval5cycShift)
}

// RegisterSm3cntType Counter Register
type RegisterSm3cntType uint16

func (r *RegisterSm3cntType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3cntType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3cntType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3cntType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3cntType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3cntFieldCntShift = 0
	RegisterSm3cntFieldCntMask  = 0xffff
)

// GetCnt Counter Register Bits
func (r *RegisterSm3cntType) GetCnt() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm3cntFieldCntMask) >> RegisterSm3cntFieldCntShift)
}

// RegisterSm3initType Initial Count Register
type RegisterSm3initType uint16

func (r *RegisterSm3initType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3initType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3initType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3initType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3initType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3initFieldInitShift = 0
	RegisterSm3initFieldInitMask  = 0xffff
)

// GetInit Initial Count Register Bits
func (r *RegisterSm3initType) GetInit() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm3initFieldInitMask) >> RegisterSm3initFieldInitShift)
}

// SetInit Initial Count Register Bits
func (r *RegisterSm3initType) SetInit(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3initFieldInitMask)|(uint16(value)<<RegisterSm3initFieldInitShift))
}

// RegisterSm3ctrl2Type Control 2 Register
type RegisterSm3ctrl2Type uint16

func (r *RegisterSm3ctrl2Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3ctrl2Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3ctrl2Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3ctrl2Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3ctrl2Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm3ctrl2FieldClk_selEnumType uint8

const (
	// RegisterSm3ctrl2FieldClkselEnumClk_sel_0 The IPBus clock is used as the clock for the local prescaler and counter.
	RegisterSm3ctrl2FieldClkselEnumClk_sel_0 RegisterSm3ctrl2FieldClk_selEnumType = 0x0

	// RegisterSm3ctrl2FieldClkselEnumClk_sel_1 EXT_CLK is used as the clock for the local prescaler and counter.
	RegisterSm3ctrl2FieldClkselEnumClk_sel_1 RegisterSm3ctrl2FieldClk_selEnumType = 0x1

	// RegisterSm3ctrl2FieldClkselEnumClk_sel_2 Submodule 0's clock (AUX_CLK) is used as the source clock for the local prescaler and counter. This setting should not be used in submodule 0 as it will force the clock to logic 0.
	RegisterSm3ctrl2FieldClkselEnumClk_sel_2 RegisterSm3ctrl2FieldClk_selEnumType = 0x2

	RegisterSm3ctrl2FieldClkselShift = 0
	RegisterSm3ctrl2FieldClkselMask  = 0x3
)

// GetClksel Clock Source Select
func (r *RegisterSm3ctrl2Type) GetClksel() RegisterSm3ctrl2FieldClk_selEnumType {
	return RegisterSm3ctrl2FieldClk_selEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm3ctrl2FieldClkselMask) >> RegisterSm3ctrl2FieldClkselShift)
}

// SetClksel Clock Source Select
func (r *RegisterSm3ctrl2Type) SetClksel(value RegisterSm3ctrl2FieldClk_selEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3ctrl2FieldClkselMask)|(uint16(value)<<RegisterSm3ctrl2FieldClkselShift))
}

type RegisterSm3ctrl2FieldReload_selEnumType bool

const (
	// RegisterSm3ctrl2FieldReloadselEnumReload_sel_0 The local RELOAD signal is used to reload registers.
	RegisterSm3ctrl2FieldReloadselEnumReload_sel_0 RegisterSm3ctrl2FieldReload_selEnumType = false

	// RegisterSm3ctrl2FieldReloadselEnumReload_sel_1 The master RELOAD signal (from submodule 0) is used to reload registers. This setting should not be used in submodule 0 as it will force the RELOAD signal to logic 0.
	RegisterSm3ctrl2FieldReloadselEnumReload_sel_1 RegisterSm3ctrl2FieldReload_selEnumType = true

	RegisterSm3ctrl2FieldReloadselShift = 2
	RegisterSm3ctrl2FieldReloadselMask  = 0x4
)

// GetReloadsel Reload Source Select
func (r *RegisterSm3ctrl2Type) GetReloadsel() RegisterSm3ctrl2FieldReload_selEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3ctrl2FieldReloadselMask) != 0
}

// SetReloadsel Reload Source Select
func (r *RegisterSm3ctrl2Type) SetReloadsel(value RegisterSm3ctrl2FieldReload_selEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3ctrl2FieldReloadselMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3ctrl2FieldReloadselMask)
	}
}

type RegisterSm3ctrl2FieldForce_selEnumType uint8

const (
	// RegisterSm3ctrl2FieldForceselEnumForce_sel_0 The local force signal, CTRL2[FORCE], from this submodule is used to force updates.
	RegisterSm3ctrl2FieldForceselEnumForce_sel_0 RegisterSm3ctrl2FieldForce_selEnumType = 0x0

	// RegisterSm3ctrl2FieldForceselEnumForce_sel_1 The master force signal from submodule 0 is used to force updates. This setting should not be used in submodule 0 as it will hold the FORCE OUTPUT signal to logic 0.
	RegisterSm3ctrl2FieldForceselEnumForce_sel_1 RegisterSm3ctrl2FieldForce_selEnumType = 0x1

	// RegisterSm3ctrl2FieldForceselEnumForce_sel_2 The local reload signal from this submodule is used to force updates without regard to the state of LDOK.
	RegisterSm3ctrl2FieldForceselEnumForce_sel_2 RegisterSm3ctrl2FieldForce_selEnumType = 0x2

	// RegisterSm3ctrl2FieldForceselEnumForce_sel_3 The master reload signal from submodule0 is used to force updates if LDOK is set. This setting should not be used in submodule0 as it will hold the FORCE OUTPUT signal to logic 0.
	RegisterSm3ctrl2FieldForceselEnumForce_sel_3 RegisterSm3ctrl2FieldForce_selEnumType = 0x3

	// RegisterSm3ctrl2FieldForceselEnumForce_sel_4 The local sync signal from this submodule is used to force updates.
	RegisterSm3ctrl2FieldForceselEnumForce_sel_4 RegisterSm3ctrl2FieldForce_selEnumType = 0x4

	// RegisterSm3ctrl2FieldForceselEnumForce_sel_5 The master sync signal from submodule0 is used to force updates. This setting should not be used in submodule0 as it will hold the FORCE OUTPUT signal to logic 0.
	RegisterSm3ctrl2FieldForceselEnumForce_sel_5 RegisterSm3ctrl2FieldForce_selEnumType = 0x5

	// RegisterSm3ctrl2FieldForceselEnumForce_sel_6 The external force signal, EXT_FORCE, from outside the PWM module causes updates.
	RegisterSm3ctrl2FieldForceselEnumForce_sel_6 RegisterSm3ctrl2FieldForce_selEnumType = 0x6

	// RegisterSm3ctrl2FieldForceselEnumForce_sel_7 The external sync signal, EXT_SYNC, from outside the PWM module causes updates.
	RegisterSm3ctrl2FieldForceselEnumForce_sel_7 RegisterSm3ctrl2FieldForce_selEnumType = 0x7

	RegisterSm3ctrl2FieldForceselShift = 3
	RegisterSm3ctrl2FieldForceselMask  = 0x38
)

// GetForcesel This read/write bit determines the source of the FORCE OUTPUT signal for this submodule.
func (r *RegisterSm3ctrl2Type) GetForcesel() RegisterSm3ctrl2FieldForce_selEnumType {
	return RegisterSm3ctrl2FieldForce_selEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm3ctrl2FieldForceselMask) >> RegisterSm3ctrl2FieldForceselShift)
}

// SetForcesel This read/write bit determines the source of the FORCE OUTPUT signal for this submodule.
func (r *RegisterSm3ctrl2Type) SetForcesel(value RegisterSm3ctrl2FieldForce_selEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3ctrl2FieldForceselMask)|(uint16(value)<<RegisterSm3ctrl2FieldForceselShift))
}

const (
	RegisterSm3ctrl2FieldForceShift = 6
	RegisterSm3ctrl2FieldForceMask  = 0x40
)

// GetForce Force Initialization
func (r *RegisterSm3ctrl2Type) GetForce() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3ctrl2FieldForceMask) != 0
}

// SetForce Force Initialization
func (r *RegisterSm3ctrl2Type) SetForce(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3ctrl2FieldForceMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3ctrl2FieldForceMask)
	}
}

type RegisterSm3ctrl2FieldFrcenEnumType bool

const (
	// RegisterSm3ctrl2FieldFrcenEnumFrcen_0 Initialization from a FORCE_OUT is disabled.
	RegisterSm3ctrl2FieldFrcenEnumFrcen_0 RegisterSm3ctrl2FieldFrcenEnumType = false

	// RegisterSm3ctrl2FieldFrcenEnumFrcen_1 Initialization from a FORCE_OUT is enabled.
	RegisterSm3ctrl2FieldFrcenEnumFrcen_1 RegisterSm3ctrl2FieldFrcenEnumType = true

	RegisterSm3ctrl2FieldFrcenShift = 7
	RegisterSm3ctrl2FieldFrcenMask  = 0x80
)

// GetFrcen FRCEN
func (r *RegisterSm3ctrl2Type) GetFrcen() RegisterSm3ctrl2FieldFrcenEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3ctrl2FieldFrcenMask) != 0
}

// SetFrcen FRCEN
func (r *RegisterSm3ctrl2Type) SetFrcen(value RegisterSm3ctrl2FieldFrcenEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3ctrl2FieldFrcenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3ctrl2FieldFrcenMask)
	}
}

type RegisterSm3ctrl2FieldInit_selEnumType uint8

const (
	// RegisterSm3ctrl2FieldInitselEnumInit_sel_0 Local sync (PWM_X) causes initialization.
	RegisterSm3ctrl2FieldInitselEnumInit_sel_0 RegisterSm3ctrl2FieldInit_selEnumType = 0x0

	// RegisterSm3ctrl2FieldInitselEnumInit_sel_1 Master reload from submodule 0 causes initialization. This setting should not be used in submodule 0 as it will force the INIT signal to logic 0. The submodule counter will only reinitialize when a master reload occurs.
	RegisterSm3ctrl2FieldInitselEnumInit_sel_1 RegisterSm3ctrl2FieldInit_selEnumType = 0x1

	// RegisterSm3ctrl2FieldInitselEnumInit_sel_2 Master sync from submodule 0 causes initialization. This setting should not be used in submodule 0 as it will force the INIT signal to logic 0.
	RegisterSm3ctrl2FieldInitselEnumInit_sel_2 RegisterSm3ctrl2FieldInit_selEnumType = 0x2

	// RegisterSm3ctrl2FieldInitselEnumInit_sel_3 EXT_SYNC causes initialization.
	RegisterSm3ctrl2FieldInitselEnumInit_sel_3 RegisterSm3ctrl2FieldInit_selEnumType = 0x3

	RegisterSm3ctrl2FieldInitselShift = 8
	RegisterSm3ctrl2FieldInitselMask  = 0x300
)

// GetInitsel Initialization Control Select
func (r *RegisterSm3ctrl2Type) GetInitsel() RegisterSm3ctrl2FieldInit_selEnumType {
	return RegisterSm3ctrl2FieldInit_selEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm3ctrl2FieldInitselMask) >> RegisterSm3ctrl2FieldInitselShift)
}

// SetInitsel Initialization Control Select
func (r *RegisterSm3ctrl2Type) SetInitsel(value RegisterSm3ctrl2FieldInit_selEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3ctrl2FieldInitselMask)|(uint16(value)<<RegisterSm3ctrl2FieldInitselShift))
}

const (
	RegisterSm3ctrl2FieldPwmxinitShift = 10
	RegisterSm3ctrl2FieldPwmxinitMask  = 0x400
)

// GetPwmxinit PWM_X Initial Value
func (r *RegisterSm3ctrl2Type) GetPwmxinit() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3ctrl2FieldPwmxinitMask) != 0
}

// SetPwmxinit PWM_X Initial Value
func (r *RegisterSm3ctrl2Type) SetPwmxinit(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3ctrl2FieldPwmxinitMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3ctrl2FieldPwmxinitMask)
	}
}

const (
	RegisterSm3ctrl2FieldPwm45initShift = 11
	RegisterSm3ctrl2FieldPwm45initMask  = 0x800
)

// GetPwm45init PWM45 Initial Value
func (r *RegisterSm3ctrl2Type) GetPwm45init() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3ctrl2FieldPwm45initMask) != 0
}

// SetPwm45init PWM45 Initial Value
func (r *RegisterSm3ctrl2Type) SetPwm45init(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3ctrl2FieldPwm45initMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3ctrl2FieldPwm45initMask)
	}
}

const (
	RegisterSm3ctrl2FieldPwm23initShift = 12
	RegisterSm3ctrl2FieldPwm23initMask  = 0x1000
)

// GetPwm23init PWM23 Initial Value
func (r *RegisterSm3ctrl2Type) GetPwm23init() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3ctrl2FieldPwm23initMask) != 0
}

// SetPwm23init PWM23 Initial Value
func (r *RegisterSm3ctrl2Type) SetPwm23init(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3ctrl2FieldPwm23initMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3ctrl2FieldPwm23initMask)
	}
}

type RegisterSm3ctrl2FieldIndepEnumType bool

const (
	// RegisterSm3ctrl2FieldIndepEnumIndep_0 PWM_A and PWM_B form a complementary PWM pair.
	RegisterSm3ctrl2FieldIndepEnumIndep_0 RegisterSm3ctrl2FieldIndepEnumType = false

	// RegisterSm3ctrl2FieldIndepEnumIndep_1 PWM_A and PWM_B outputs are independent PWMs.
	RegisterSm3ctrl2FieldIndepEnumIndep_1 RegisterSm3ctrl2FieldIndepEnumType = true

	RegisterSm3ctrl2FieldIndepShift = 13
	RegisterSm3ctrl2FieldIndepMask  = 0x2000
)

// GetIndep Independent or Complementary Pair Operation
func (r *RegisterSm3ctrl2Type) GetIndep() RegisterSm3ctrl2FieldIndepEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3ctrl2FieldIndepMask) != 0
}

// SetIndep Independent or Complementary Pair Operation
func (r *RegisterSm3ctrl2Type) SetIndep(value RegisterSm3ctrl2FieldIndepEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3ctrl2FieldIndepMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3ctrl2FieldIndepMask)
	}
}

const (
	RegisterSm3ctrl2FieldWaitenShift = 14
	RegisterSm3ctrl2FieldWaitenMask  = 0x4000
)

// GetWaiten WAIT Enable
func (r *RegisterSm3ctrl2Type) GetWaiten() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3ctrl2FieldWaitenMask) != 0
}

// SetWaiten WAIT Enable
func (r *RegisterSm3ctrl2Type) SetWaiten(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3ctrl2FieldWaitenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3ctrl2FieldWaitenMask)
	}
}

const (
	RegisterSm3ctrl2FieldDbgenShift = 15
	RegisterSm3ctrl2FieldDbgenMask  = 0x8000
)

// GetDbgen Debug Enable
func (r *RegisterSm3ctrl2Type) GetDbgen() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3ctrl2FieldDbgenMask) != 0
}

// SetDbgen Debug Enable
func (r *RegisterSm3ctrl2Type) SetDbgen(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3ctrl2FieldDbgenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3ctrl2FieldDbgenMask)
	}
}

// RegisterSm3ctrlType Control Register
type RegisterSm3ctrlType uint16

func (r *RegisterSm3ctrlType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3ctrlType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3ctrlType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3ctrlType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3ctrlType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm3ctrlFieldDblenEnumType bool

const (
	// RegisterSm3ctrlFieldDblenEnumDblen_0 Double switching disabled.
	RegisterSm3ctrlFieldDblenEnumDblen_0 RegisterSm3ctrlFieldDblenEnumType = false

	// RegisterSm3ctrlFieldDblenEnumDblen_1 Double switching enabled.
	RegisterSm3ctrlFieldDblenEnumDblen_1 RegisterSm3ctrlFieldDblenEnumType = true

	RegisterSm3ctrlFieldDblenShift = 0
	RegisterSm3ctrlFieldDblenMask  = 0x1
)

// GetDblen Double Switching Enable
func (r *RegisterSm3ctrlType) GetDblen() RegisterSm3ctrlFieldDblenEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3ctrlFieldDblenMask) != 0
}

// SetDblen Double Switching Enable
func (r *RegisterSm3ctrlType) SetDblen(value RegisterSm3ctrlFieldDblenEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3ctrlFieldDblenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3ctrlFieldDblenMask)
	}
}

type RegisterSm3ctrlFieldDblxEnumType bool

const (
	// RegisterSm3ctrlFieldDblxEnumDblx_0 PWMX double pulse disabled.
	RegisterSm3ctrlFieldDblxEnumDblx_0 RegisterSm3ctrlFieldDblxEnumType = false

	// RegisterSm3ctrlFieldDblxEnumDblx_1 PWMX double pulse enabled.
	RegisterSm3ctrlFieldDblxEnumDblx_1 RegisterSm3ctrlFieldDblxEnumType = true

	RegisterSm3ctrlFieldDblxShift = 1
	RegisterSm3ctrlFieldDblxMask  = 0x2
)

// GetDblx PWMX Double Switching Enable
func (r *RegisterSm3ctrlType) GetDblx() RegisterSm3ctrlFieldDblxEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3ctrlFieldDblxMask) != 0
}

// SetDblx PWMX Double Switching Enable
func (r *RegisterSm3ctrlType) SetDblx(value RegisterSm3ctrlFieldDblxEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3ctrlFieldDblxMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3ctrlFieldDblxMask)
	}
}

type RegisterSm3ctrlFieldLdmodEnumType bool

const (
	// RegisterSm3ctrlFieldLdmodEnumLdmod_0 Buffered registers of this submodule are loaded and take effect at the next PWM reload if MCTRL[LDOK] is set.
	RegisterSm3ctrlFieldLdmodEnumLdmod_0 RegisterSm3ctrlFieldLdmodEnumType = false

	// RegisterSm3ctrlFieldLdmodEnumLdmod_1 Buffered registers of this submodule are loaded and take effect immediately upon MCTRL[LDOK] being set. In this case it is not necessary to set CTRL[FULL] or CTRL[HALF].
	RegisterSm3ctrlFieldLdmodEnumLdmod_1 RegisterSm3ctrlFieldLdmodEnumType = true

	RegisterSm3ctrlFieldLdmodShift = 2
	RegisterSm3ctrlFieldLdmodMask  = 0x4
)

// GetLdmod Load Mode Select
func (r *RegisterSm3ctrlType) GetLdmod() RegisterSm3ctrlFieldLdmodEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3ctrlFieldLdmodMask) != 0
}

// SetLdmod Load Mode Select
func (r *RegisterSm3ctrlType) SetLdmod(value RegisterSm3ctrlFieldLdmodEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3ctrlFieldLdmodMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3ctrlFieldLdmodMask)
	}
}

type RegisterSm3ctrlFieldSplitEnumType bool

const (
	// RegisterSm3ctrlFieldSplitEnumSplit_0 DBLPWM is not split. PWMA and PWMB each have double pulses.
	RegisterSm3ctrlFieldSplitEnumSplit_0 RegisterSm3ctrlFieldSplitEnumType = false

	// RegisterSm3ctrlFieldSplitEnumSplit_1 DBLPWM is split to PWMA and PWMB.
	RegisterSm3ctrlFieldSplitEnumSplit_1 RegisterSm3ctrlFieldSplitEnumType = true

	RegisterSm3ctrlFieldSplitShift = 3
	RegisterSm3ctrlFieldSplitMask  = 0x8
)

// GetSplit Split the DBLPWM signal to PWMA and PWMB
func (r *RegisterSm3ctrlType) GetSplit() RegisterSm3ctrlFieldSplitEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3ctrlFieldSplitMask) != 0
}

// SetSplit Split the DBLPWM signal to PWMA and PWMB
func (r *RegisterSm3ctrlType) SetSplit(value RegisterSm3ctrlFieldSplitEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3ctrlFieldSplitMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3ctrlFieldSplitMask)
	}
}

type RegisterSm3ctrlFieldPrscEnumType uint8

const (
	// RegisterSm3ctrlFieldPrscEnumPrsc_0 PWM clock frequency = fclk
	RegisterSm3ctrlFieldPrscEnumPrsc_0 RegisterSm3ctrlFieldPrscEnumType = 0x0

	// RegisterSm3ctrlFieldPrscEnumPrsc_1 PWM clock frequency = fclk/2
	RegisterSm3ctrlFieldPrscEnumPrsc_1 RegisterSm3ctrlFieldPrscEnumType = 0x1

	// RegisterSm3ctrlFieldPrscEnumPrsc_2 PWM clock frequency = fclk/4
	RegisterSm3ctrlFieldPrscEnumPrsc_2 RegisterSm3ctrlFieldPrscEnumType = 0x2

	// RegisterSm3ctrlFieldPrscEnumPrsc_3 PWM clock frequency = fclk/8
	RegisterSm3ctrlFieldPrscEnumPrsc_3 RegisterSm3ctrlFieldPrscEnumType = 0x3

	// RegisterSm3ctrlFieldPrscEnumPrsc_4 PWM clock frequency = fclk/16
	RegisterSm3ctrlFieldPrscEnumPrsc_4 RegisterSm3ctrlFieldPrscEnumType = 0x4

	// RegisterSm3ctrlFieldPrscEnumPrsc_5 PWM clock frequency = fclk/32
	RegisterSm3ctrlFieldPrscEnumPrsc_5 RegisterSm3ctrlFieldPrscEnumType = 0x5

	// RegisterSm3ctrlFieldPrscEnumPrsc_6 PWM clock frequency = fclk/64
	RegisterSm3ctrlFieldPrscEnumPrsc_6 RegisterSm3ctrlFieldPrscEnumType = 0x6

	// RegisterSm3ctrlFieldPrscEnumPrsc_7 PWM clock frequency = fclk/128
	RegisterSm3ctrlFieldPrscEnumPrsc_7 RegisterSm3ctrlFieldPrscEnumType = 0x7

	RegisterSm3ctrlFieldPrscShift = 4
	RegisterSm3ctrlFieldPrscMask  = 0x70
)

// GetPrsc Prescaler
func (r *RegisterSm3ctrlType) GetPrsc() RegisterSm3ctrlFieldPrscEnumType {
	return RegisterSm3ctrlFieldPrscEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm3ctrlFieldPrscMask) >> RegisterSm3ctrlFieldPrscShift)
}

// SetPrsc Prescaler
func (r *RegisterSm3ctrlType) SetPrsc(value RegisterSm3ctrlFieldPrscEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3ctrlFieldPrscMask)|(uint16(value)<<RegisterSm3ctrlFieldPrscShift))
}

type RegisterSm3ctrlFieldCompmodeEnumType bool

const (
	// RegisterSm3ctrlFieldCompmodeEnumCompmode_0 The VAL* registers and the PWM counter are compared using an "equal to" method. This means that PWM edges are only produced when the counter is equal to one of the VAL* register values. This implies that a PWMA output that is high at the end of a period will maintain this state until a match with VAL3 clears the output in the following period.
	RegisterSm3ctrlFieldCompmodeEnumCompmode_0 RegisterSm3ctrlFieldCompmodeEnumType = false

	// RegisterSm3ctrlFieldCompmodeEnumCompmode_1 The VAL* registers and the PWM counter are compared using an "equal to or greater than" method. This means that PWM edges are produced when the counter is equal to or greater than one of the VAL* register values. This implies that a PWMA output that is high at the end of a period could go low at the start of the next period if the starting counter value is greater than (but not necessarily equal to) the new VAL3 value.
	RegisterSm3ctrlFieldCompmodeEnumCompmode_1 RegisterSm3ctrlFieldCompmodeEnumType = true

	RegisterSm3ctrlFieldCompmodeShift = 7
	RegisterSm3ctrlFieldCompmodeMask  = 0x80
)

// GetCompmode Compare Mode
func (r *RegisterSm3ctrlType) GetCompmode() RegisterSm3ctrlFieldCompmodeEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3ctrlFieldCompmodeMask) != 0
}

// SetCompmode Compare Mode
func (r *RegisterSm3ctrlType) SetCompmode(value RegisterSm3ctrlFieldCompmodeEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3ctrlFieldCompmodeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3ctrlFieldCompmodeMask)
	}
}

const (
	RegisterSm3ctrlFieldDtShift = 8
	RegisterSm3ctrlFieldDtMask  = 0x300
)

// GetDt Deadtime
func (r *RegisterSm3ctrlType) GetDt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3ctrlFieldDtMask) >> RegisterSm3ctrlFieldDtShift)
}

type RegisterSm3ctrlFieldFullEnumType bool

const (
	// RegisterSm3ctrlFieldFullEnumFull_0 Full-cycle reloads disabled.
	RegisterSm3ctrlFieldFullEnumFull_0 RegisterSm3ctrlFieldFullEnumType = false

	// RegisterSm3ctrlFieldFullEnumFull_1 Full-cycle reloads enabled.
	RegisterSm3ctrlFieldFullEnumFull_1 RegisterSm3ctrlFieldFullEnumType = true

	RegisterSm3ctrlFieldFullShift = 10
	RegisterSm3ctrlFieldFullMask  = 0x400
)

// GetFull Full Cycle Reload
func (r *RegisterSm3ctrlType) GetFull() RegisterSm3ctrlFieldFullEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3ctrlFieldFullMask) != 0
}

// SetFull Full Cycle Reload
func (r *RegisterSm3ctrlType) SetFull(value RegisterSm3ctrlFieldFullEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3ctrlFieldFullMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3ctrlFieldFullMask)
	}
}

type RegisterSm3ctrlFieldHalfEnumType bool

const (
	// RegisterSm3ctrlFieldHalfEnumHalf_0 Half-cycle reloads disabled.
	RegisterSm3ctrlFieldHalfEnumHalf_0 RegisterSm3ctrlFieldHalfEnumType = false

	// RegisterSm3ctrlFieldHalfEnumHalf_1 Half-cycle reloads enabled.
	RegisterSm3ctrlFieldHalfEnumHalf_1 RegisterSm3ctrlFieldHalfEnumType = true

	RegisterSm3ctrlFieldHalfShift = 11
	RegisterSm3ctrlFieldHalfMask  = 0x800
)

// GetHalf Half Cycle Reload
func (r *RegisterSm3ctrlType) GetHalf() RegisterSm3ctrlFieldHalfEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3ctrlFieldHalfMask) != 0
}

// SetHalf Half Cycle Reload
func (r *RegisterSm3ctrlType) SetHalf(value RegisterSm3ctrlFieldHalfEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3ctrlFieldHalfMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3ctrlFieldHalfMask)
	}
}

type RegisterSm3ctrlFieldLdfqEnumType uint8

const (
	// RegisterSm3ctrlFieldLdfqEnumLdfq_0 Every PWM opportunity
	RegisterSm3ctrlFieldLdfqEnumLdfq_0 RegisterSm3ctrlFieldLdfqEnumType = 0x0

	// RegisterSm3ctrlFieldLdfqEnumLdfq_1 Every 2 PWM opportunities
	RegisterSm3ctrlFieldLdfqEnumLdfq_1 RegisterSm3ctrlFieldLdfqEnumType = 0x1

	// RegisterSm3ctrlFieldLdfqEnumLdfq_2 Every 3 PWM opportunities
	RegisterSm3ctrlFieldLdfqEnumLdfq_2 RegisterSm3ctrlFieldLdfqEnumType = 0x2

	// RegisterSm3ctrlFieldLdfqEnumLdfq_3 Every 4 PWM opportunities
	RegisterSm3ctrlFieldLdfqEnumLdfq_3 RegisterSm3ctrlFieldLdfqEnumType = 0x3

	// RegisterSm3ctrlFieldLdfqEnumLdfq_4 Every 5 PWM opportunities
	RegisterSm3ctrlFieldLdfqEnumLdfq_4 RegisterSm3ctrlFieldLdfqEnumType = 0x4

	// RegisterSm3ctrlFieldLdfqEnumLdfq_5 Every 6 PWM opportunities
	RegisterSm3ctrlFieldLdfqEnumLdfq_5 RegisterSm3ctrlFieldLdfqEnumType = 0x5

	// RegisterSm3ctrlFieldLdfqEnumLdfq_6 Every 7 PWM opportunities
	RegisterSm3ctrlFieldLdfqEnumLdfq_6 RegisterSm3ctrlFieldLdfqEnumType = 0x6

	// RegisterSm3ctrlFieldLdfqEnumLdfq_7 Every 8 PWM opportunities
	RegisterSm3ctrlFieldLdfqEnumLdfq_7 RegisterSm3ctrlFieldLdfqEnumType = 0x7

	// RegisterSm3ctrlFieldLdfqEnumLdfq_8 Every 9 PWM opportunities
	RegisterSm3ctrlFieldLdfqEnumLdfq_8 RegisterSm3ctrlFieldLdfqEnumType = 0x8

	// RegisterSm3ctrlFieldLdfqEnumLdfq_9 Every 10 PWM opportunities
	RegisterSm3ctrlFieldLdfqEnumLdfq_9 RegisterSm3ctrlFieldLdfqEnumType = 0x9

	// RegisterSm3ctrlFieldLdfqEnumLdfq_10 Every 11 PWM opportunities
	RegisterSm3ctrlFieldLdfqEnumLdfq_10 RegisterSm3ctrlFieldLdfqEnumType = 0xa

	// RegisterSm3ctrlFieldLdfqEnumLdfq_11 Every 12 PWM opportunities
	RegisterSm3ctrlFieldLdfqEnumLdfq_11 RegisterSm3ctrlFieldLdfqEnumType = 0xb

	// RegisterSm3ctrlFieldLdfqEnumLdfq_12 Every 13 PWM opportunities
	RegisterSm3ctrlFieldLdfqEnumLdfq_12 RegisterSm3ctrlFieldLdfqEnumType = 0xc

	// RegisterSm3ctrlFieldLdfqEnumLdfq_13 Every 14 PWM opportunities
	RegisterSm3ctrlFieldLdfqEnumLdfq_13 RegisterSm3ctrlFieldLdfqEnumType = 0xd

	// RegisterSm3ctrlFieldLdfqEnumLdfq_14 Every 15 PWM opportunities
	RegisterSm3ctrlFieldLdfqEnumLdfq_14 RegisterSm3ctrlFieldLdfqEnumType = 0xe

	// RegisterSm3ctrlFieldLdfqEnumLdfq_15 Every 16 PWM opportunities
	RegisterSm3ctrlFieldLdfqEnumLdfq_15 RegisterSm3ctrlFieldLdfqEnumType = 0xf

	RegisterSm3ctrlFieldLdfqShift = 12
	RegisterSm3ctrlFieldLdfqMask  = 0xf000
)

// GetLdfq Load Frequency
func (r *RegisterSm3ctrlType) GetLdfq() RegisterSm3ctrlFieldLdfqEnumType {
	return RegisterSm3ctrlFieldLdfqEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm3ctrlFieldLdfqMask) >> RegisterSm3ctrlFieldLdfqShift)
}

// SetLdfq Load Frequency
func (r *RegisterSm3ctrlType) SetLdfq(value RegisterSm3ctrlFieldLdfqEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3ctrlFieldLdfqMask)|(uint16(value)<<RegisterSm3ctrlFieldLdfqShift))
}

// RegisterSm3val0Type Value Register 0
type RegisterSm3val0Type uint16

func (r *RegisterSm3val0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3val0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3val0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3val0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3val0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3val0FieldVal0Shift = 0
	RegisterSm3val0FieldVal0Mask  = 0xffff
)

// GetVal0 Value Register 0
func (r *RegisterSm3val0Type) GetVal0() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm3val0FieldVal0Mask) >> RegisterSm3val0FieldVal0Shift)
}

// SetVal0 Value Register 0
func (r *RegisterSm3val0Type) SetVal0(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3val0FieldVal0Mask)|(uint16(value)<<RegisterSm3val0FieldVal0Shift))
}

// RegisterSm3fracval1Type Fractional Value Register 1
type RegisterSm3fracval1Type uint16

func (r *RegisterSm3fracval1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3fracval1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3fracval1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3fracval1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3fracval1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3fracval1FieldFracval1Shift = 11
	RegisterSm3fracval1FieldFracval1Mask  = 0xf800
)

// GetFracval1 Fractional Value 1 Register
func (r *RegisterSm3fracval1Type) GetFracval1() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3fracval1FieldFracval1Mask) >> RegisterSm3fracval1FieldFracval1Shift)
}

// SetFracval1 Fractional Value 1 Register
func (r *RegisterSm3fracval1Type) SetFracval1(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3fracval1FieldFracval1Mask)|(uint16(value)<<RegisterSm3fracval1FieldFracval1Shift))
}

// RegisterSm3val1Type Value Register 1
type RegisterSm3val1Type uint16

func (r *RegisterSm3val1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3val1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3val1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3val1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3val1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3val1FieldVal1Shift = 0
	RegisterSm3val1FieldVal1Mask  = 0xffff
)

// GetVal1 Value Register 1
func (r *RegisterSm3val1Type) GetVal1() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm3val1FieldVal1Mask) >> RegisterSm3val1FieldVal1Shift)
}

// SetVal1 Value Register 1
func (r *RegisterSm3val1Type) SetVal1(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3val1FieldVal1Mask)|(uint16(value)<<RegisterSm3val1FieldVal1Shift))
}

// RegisterSm3fracval2Type Fractional Value Register 2
type RegisterSm3fracval2Type uint16

func (r *RegisterSm3fracval2Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3fracval2Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3fracval2Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3fracval2Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3fracval2Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3fracval2FieldFracval2Shift = 11
	RegisterSm3fracval2FieldFracval2Mask  = 0xf800
)

// GetFracval2 Fractional Value 2
func (r *RegisterSm3fracval2Type) GetFracval2() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3fracval2FieldFracval2Mask) >> RegisterSm3fracval2FieldFracval2Shift)
}

// SetFracval2 Fractional Value 2
func (r *RegisterSm3fracval2Type) SetFracval2(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3fracval2FieldFracval2Mask)|(uint16(value)<<RegisterSm3fracval2FieldFracval2Shift))
}

// RegisterSm3val2Type Value Register 2
type RegisterSm3val2Type uint16

func (r *RegisterSm3val2Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3val2Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3val2Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3val2Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3val2Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3val2FieldVal2Shift = 0
	RegisterSm3val2FieldVal2Mask  = 0xffff
)

// GetVal2 Value Register 2
func (r *RegisterSm3val2Type) GetVal2() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm3val2FieldVal2Mask) >> RegisterSm3val2FieldVal2Shift)
}

// SetVal2 Value Register 2
func (r *RegisterSm3val2Type) SetVal2(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3val2FieldVal2Mask)|(uint16(value)<<RegisterSm3val2FieldVal2Shift))
}

// RegisterSm3fracval3Type Fractional Value Register 3
type RegisterSm3fracval3Type uint16

func (r *RegisterSm3fracval3Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3fracval3Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3fracval3Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3fracval3Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3fracval3Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3fracval3FieldFracval3Shift = 11
	RegisterSm3fracval3FieldFracval3Mask  = 0xf800
)

// GetFracval3 Fractional Value 3
func (r *RegisterSm3fracval3Type) GetFracval3() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3fracval3FieldFracval3Mask) >> RegisterSm3fracval3FieldFracval3Shift)
}

// SetFracval3 Fractional Value 3
func (r *RegisterSm3fracval3Type) SetFracval3(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3fracval3FieldFracval3Mask)|(uint16(value)<<RegisterSm3fracval3FieldFracval3Shift))
}

// RegisterSm3val3Type Value Register 3
type RegisterSm3val3Type uint16

func (r *RegisterSm3val3Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3val3Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3val3Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3val3Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3val3Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3val3FieldVal3Shift = 0
	RegisterSm3val3FieldVal3Mask  = 0xffff
)

// GetVal3 Value Register 3
func (r *RegisterSm3val3Type) GetVal3() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm3val3FieldVal3Mask) >> RegisterSm3val3FieldVal3Shift)
}

// SetVal3 Value Register 3
func (r *RegisterSm3val3Type) SetVal3(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3val3FieldVal3Mask)|(uint16(value)<<RegisterSm3val3FieldVal3Shift))
}

// RegisterSm3fracval4Type Fractional Value Register 4
type RegisterSm3fracval4Type uint16

func (r *RegisterSm3fracval4Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3fracval4Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3fracval4Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3fracval4Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3fracval4Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3fracval4FieldFracval4Shift = 11
	RegisterSm3fracval4FieldFracval4Mask  = 0xf800
)

// GetFracval4 Fractional Value 4
func (r *RegisterSm3fracval4Type) GetFracval4() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3fracval4FieldFracval4Mask) >> RegisterSm3fracval4FieldFracval4Shift)
}

// SetFracval4 Fractional Value 4
func (r *RegisterSm3fracval4Type) SetFracval4(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3fracval4FieldFracval4Mask)|(uint16(value)<<RegisterSm3fracval4FieldFracval4Shift))
}

// RegisterSm3val4Type Value Register 4
type RegisterSm3val4Type uint16

func (r *RegisterSm3val4Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3val4Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3val4Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3val4Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3val4Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3val4FieldVal4Shift = 0
	RegisterSm3val4FieldVal4Mask  = 0xffff
)

// GetVal4 Value Register 4
func (r *RegisterSm3val4Type) GetVal4() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm3val4FieldVal4Mask) >> RegisterSm3val4FieldVal4Shift)
}

// SetVal4 Value Register 4
func (r *RegisterSm3val4Type) SetVal4(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3val4FieldVal4Mask)|(uint16(value)<<RegisterSm3val4FieldVal4Shift))
}

// RegisterSm3fracval5Type Fractional Value Register 5
type RegisterSm3fracval5Type uint16

func (r *RegisterSm3fracval5Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3fracval5Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3fracval5Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3fracval5Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3fracval5Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3fracval5FieldFracval5Shift = 11
	RegisterSm3fracval5FieldFracval5Mask  = 0xf800
)

// GetFracval5 Fractional Value 5
func (r *RegisterSm3fracval5Type) GetFracval5() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3fracval5FieldFracval5Mask) >> RegisterSm3fracval5FieldFracval5Shift)
}

// SetFracval5 Fractional Value 5
func (r *RegisterSm3fracval5Type) SetFracval5(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3fracval5FieldFracval5Mask)|(uint16(value)<<RegisterSm3fracval5FieldFracval5Shift))
}

// RegisterSm3val5Type Value Register 5
type RegisterSm3val5Type uint16

func (r *RegisterSm3val5Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3val5Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3val5Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3val5Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3val5Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3val5FieldVal5Shift = 0
	RegisterSm3val5FieldVal5Mask  = 0xffff
)

// GetVal5 Value Register 5
func (r *RegisterSm3val5Type) GetVal5() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm3val5FieldVal5Mask) >> RegisterSm3val5FieldVal5Shift)
}

// SetVal5 Value Register 5
func (r *RegisterSm3val5Type) SetVal5(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3val5FieldVal5Mask)|(uint16(value)<<RegisterSm3val5FieldVal5Shift))
}

// RegisterSm3frctrlType Fractional Control Register
type RegisterSm3frctrlType uint16

func (r *RegisterSm3frctrlType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3frctrlType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3frctrlType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3frctrlType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3frctrlType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm3frctrlFieldFrac1_enEnumType bool

const (
	// RegisterSm3frctrlFieldFrac1enEnumFrac1_en_0 Disable fractional cycle length for the PWM period.
	RegisterSm3frctrlFieldFrac1enEnumFrac1_en_0 RegisterSm3frctrlFieldFrac1_enEnumType = false

	// RegisterSm3frctrlFieldFrac1enEnumFrac1_en_1 Enable fractional cycle length for the PWM period.
	RegisterSm3frctrlFieldFrac1enEnumFrac1_en_1 RegisterSm3frctrlFieldFrac1_enEnumType = true

	RegisterSm3frctrlFieldFrac1enShift = 1
	RegisterSm3frctrlFieldFrac1enMask  = 0x2
)

// GetFrac1en Fractional Cycle PWM Period Enable
func (r *RegisterSm3frctrlType) GetFrac1en() RegisterSm3frctrlFieldFrac1_enEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3frctrlFieldFrac1enMask) != 0
}

// SetFrac1en Fractional Cycle PWM Period Enable
func (r *RegisterSm3frctrlType) SetFrac1en(value RegisterSm3frctrlFieldFrac1_enEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3frctrlFieldFrac1enMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3frctrlFieldFrac1enMask)
	}
}

type RegisterSm3frctrlFieldFrac23_enEnumType bool

const (
	// RegisterSm3frctrlFieldFrac23enEnumFrac23_en_0 Disable fractional cycle placement for PWM_A.
	RegisterSm3frctrlFieldFrac23enEnumFrac23_en_0 RegisterSm3frctrlFieldFrac23_enEnumType = false

	// RegisterSm3frctrlFieldFrac23enEnumFrac23_en_1 Enable fractional cycle placement for PWM_A.
	RegisterSm3frctrlFieldFrac23enEnumFrac23_en_1 RegisterSm3frctrlFieldFrac23_enEnumType = true

	RegisterSm3frctrlFieldFrac23enShift = 2
	RegisterSm3frctrlFieldFrac23enMask  = 0x4
)

// GetFrac23en Fractional Cycle Placement Enable for PWM_A
func (r *RegisterSm3frctrlType) GetFrac23en() RegisterSm3frctrlFieldFrac23_enEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3frctrlFieldFrac23enMask) != 0
}

// SetFrac23en Fractional Cycle Placement Enable for PWM_A
func (r *RegisterSm3frctrlType) SetFrac23en(value RegisterSm3frctrlFieldFrac23_enEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3frctrlFieldFrac23enMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3frctrlFieldFrac23enMask)
	}
}

type RegisterSm3frctrlFieldFrac45_enEnumType bool

const (
	// RegisterSm3frctrlFieldFrac45enEnumFrac45_en_0 Disable fractional cycle placement for PWM_B.
	RegisterSm3frctrlFieldFrac45enEnumFrac45_en_0 RegisterSm3frctrlFieldFrac45_enEnumType = false

	// RegisterSm3frctrlFieldFrac45enEnumFrac45_en_1 Enable fractional cycle placement for PWM_B.
	RegisterSm3frctrlFieldFrac45enEnumFrac45_en_1 RegisterSm3frctrlFieldFrac45_enEnumType = true

	RegisterSm3frctrlFieldFrac45enShift = 4
	RegisterSm3frctrlFieldFrac45enMask  = 0x10
)

// GetFrac45en Fractional Cycle Placement Enable for PWM_B
func (r *RegisterSm3frctrlType) GetFrac45en() RegisterSm3frctrlFieldFrac45_enEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3frctrlFieldFrac45enMask) != 0
}

// SetFrac45en Fractional Cycle Placement Enable for PWM_B
func (r *RegisterSm3frctrlType) SetFrac45en(value RegisterSm3frctrlFieldFrac45_enEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3frctrlFieldFrac45enMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3frctrlFieldFrac45enMask)
	}
}

type RegisterSm3frctrlFieldFrac_puEnumType bool

const (
	// RegisterSm3frctrlFieldFracpuEnumFrac_pu_0 Turn off fractional delay logic.
	RegisterSm3frctrlFieldFracpuEnumFrac_pu_0 RegisterSm3frctrlFieldFrac_puEnumType = false

	// RegisterSm3frctrlFieldFracpuEnumFrac_pu_1 Power up fractional delay logic.
	RegisterSm3frctrlFieldFracpuEnumFrac_pu_1 RegisterSm3frctrlFieldFrac_puEnumType = true

	RegisterSm3frctrlFieldFracpuShift = 8
	RegisterSm3frctrlFieldFracpuMask  = 0x100
)

// GetFracpu Fractional Delay Circuit Power Up
func (r *RegisterSm3frctrlType) GetFracpu() RegisterSm3frctrlFieldFrac_puEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3frctrlFieldFracpuMask) != 0
}

// SetFracpu Fractional Delay Circuit Power Up
func (r *RegisterSm3frctrlType) SetFracpu(value RegisterSm3frctrlFieldFrac_puEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3frctrlFieldFracpuMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3frctrlFieldFracpuMask)
	}
}

const (
	RegisterSm3frctrlFieldTestShift = 15
	RegisterSm3frctrlFieldTestMask  = 0x8000
)

// GetTest Test Status Bit
func (r *RegisterSm3frctrlType) GetTest() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3frctrlFieldTestMask) != 0
}

// RegisterSm3octrlType Output Control Register
type RegisterSm3octrlType uint16

func (r *RegisterSm3octrlType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3octrlType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3octrlType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3octrlType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3octrlType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm3octrlFieldPwmxfsEnumType uint8

const (
	// RegisterSm3octrlFieldPwmxfsEnumPwmxfs_0 Output is forced to logic 0 state prior to consideration of output polarity control.
	RegisterSm3octrlFieldPwmxfsEnumPwmxfs_0 RegisterSm3octrlFieldPwmxfsEnumType = 0x0

	// RegisterSm3octrlFieldPwmxfsEnumPwmxfs_1 Output is forced to logic 1 state prior to consideration of output polarity control.
	RegisterSm3octrlFieldPwmxfsEnumPwmxfs_1 RegisterSm3octrlFieldPwmxfsEnumType = 0x1

	// RegisterSm3octrlFieldPwmxfsEnumPwmxfs_2 Output is tristated.
	RegisterSm3octrlFieldPwmxfsEnumPwmxfs_2 RegisterSm3octrlFieldPwmxfsEnumType = 0x2

	// RegisterSm3octrlFieldPwmxfsEnumPwmxfs_3 Output is tristated.
	RegisterSm3octrlFieldPwmxfsEnumPwmxfs_3 RegisterSm3octrlFieldPwmxfsEnumType = 0x3

	RegisterSm3octrlFieldPwmxfsShift = 0
	RegisterSm3octrlFieldPwmxfsMask  = 0x3
)

// GetPwmxfs PWM_X Fault State
func (r *RegisterSm3octrlType) GetPwmxfs() RegisterSm3octrlFieldPwmxfsEnumType {
	return RegisterSm3octrlFieldPwmxfsEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm3octrlFieldPwmxfsMask) >> RegisterSm3octrlFieldPwmxfsShift)
}

// SetPwmxfs PWM_X Fault State
func (r *RegisterSm3octrlType) SetPwmxfs(value RegisterSm3octrlFieldPwmxfsEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3octrlFieldPwmxfsMask)|(uint16(value)<<RegisterSm3octrlFieldPwmxfsShift))
}

type RegisterSm3octrlFieldPwmbfsEnumType uint8

const (
	// RegisterSm3octrlFieldPwmbfsEnumPwmbfs_0 Output is forced to logic 0 state prior to consideration of output polarity control.
	RegisterSm3octrlFieldPwmbfsEnumPwmbfs_0 RegisterSm3octrlFieldPwmbfsEnumType = 0x0

	// RegisterSm3octrlFieldPwmbfsEnumPwmbfs_1 Output is forced to logic 1 state prior to consideration of output polarity control.
	RegisterSm3octrlFieldPwmbfsEnumPwmbfs_1 RegisterSm3octrlFieldPwmbfsEnumType = 0x1

	// RegisterSm3octrlFieldPwmbfsEnumPwmbfs_2 Output is tristated.
	RegisterSm3octrlFieldPwmbfsEnumPwmbfs_2 RegisterSm3octrlFieldPwmbfsEnumType = 0x2

	// RegisterSm3octrlFieldPwmbfsEnumPwmbfs_3 Output is tristated.
	RegisterSm3octrlFieldPwmbfsEnumPwmbfs_3 RegisterSm3octrlFieldPwmbfsEnumType = 0x3

	RegisterSm3octrlFieldPwmbfsShift = 2
	RegisterSm3octrlFieldPwmbfsMask  = 0xc
)

// GetPwmbfs PWM_B Fault State
func (r *RegisterSm3octrlType) GetPwmbfs() RegisterSm3octrlFieldPwmbfsEnumType {
	return RegisterSm3octrlFieldPwmbfsEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm3octrlFieldPwmbfsMask) >> RegisterSm3octrlFieldPwmbfsShift)
}

// SetPwmbfs PWM_B Fault State
func (r *RegisterSm3octrlType) SetPwmbfs(value RegisterSm3octrlFieldPwmbfsEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3octrlFieldPwmbfsMask)|(uint16(value)<<RegisterSm3octrlFieldPwmbfsShift))
}

type RegisterSm3octrlFieldPwmafsEnumType uint8

const (
	// RegisterSm3octrlFieldPwmafsEnumPwmafs_0 Output is forced to logic 0 state prior to consideration of output polarity control.
	RegisterSm3octrlFieldPwmafsEnumPwmafs_0 RegisterSm3octrlFieldPwmafsEnumType = 0x0

	// RegisterSm3octrlFieldPwmafsEnumPwmafs_1 Output is forced to logic 1 state prior to consideration of output polarity control.
	RegisterSm3octrlFieldPwmafsEnumPwmafs_1 RegisterSm3octrlFieldPwmafsEnumType = 0x1

	// RegisterSm3octrlFieldPwmafsEnumPwmafs_2 Output is tristated.
	RegisterSm3octrlFieldPwmafsEnumPwmafs_2 RegisterSm3octrlFieldPwmafsEnumType = 0x2

	// RegisterSm3octrlFieldPwmafsEnumPwmafs_3 Output is tristated.
	RegisterSm3octrlFieldPwmafsEnumPwmafs_3 RegisterSm3octrlFieldPwmafsEnumType = 0x3

	RegisterSm3octrlFieldPwmafsShift = 4
	RegisterSm3octrlFieldPwmafsMask  = 0x30
)

// GetPwmafs PWM_A Fault State
func (r *RegisterSm3octrlType) GetPwmafs() RegisterSm3octrlFieldPwmafsEnumType {
	return RegisterSm3octrlFieldPwmafsEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm3octrlFieldPwmafsMask) >> RegisterSm3octrlFieldPwmafsShift)
}

// SetPwmafs PWM_A Fault State
func (r *RegisterSm3octrlType) SetPwmafs(value RegisterSm3octrlFieldPwmafsEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3octrlFieldPwmafsMask)|(uint16(value)<<RegisterSm3octrlFieldPwmafsShift))
}

type RegisterSm3octrlFieldPolxEnumType bool

const (
	// RegisterSm3octrlFieldPolxEnumPolx_0 PWM_X output not inverted. A high level on the PWM_X pin represents the "on" or "active" state.
	RegisterSm3octrlFieldPolxEnumPolx_0 RegisterSm3octrlFieldPolxEnumType = false

	// RegisterSm3octrlFieldPolxEnumPolx_1 PWM_X output inverted. A low level on the PWM_X pin represents the "on" or "active" state.
	RegisterSm3octrlFieldPolxEnumPolx_1 RegisterSm3octrlFieldPolxEnumType = true

	RegisterSm3octrlFieldPolxShift = 8
	RegisterSm3octrlFieldPolxMask  = 0x100
)

// GetPolx PWM_X Output Polarity
func (r *RegisterSm3octrlType) GetPolx() RegisterSm3octrlFieldPolxEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3octrlFieldPolxMask) != 0
}

// SetPolx PWM_X Output Polarity
func (r *RegisterSm3octrlType) SetPolx(value RegisterSm3octrlFieldPolxEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3octrlFieldPolxMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3octrlFieldPolxMask)
	}
}

type RegisterSm3octrlFieldPolbEnumType bool

const (
	// RegisterSm3octrlFieldPolbEnumPolb_0 PWM_B output not inverted. A high level on the PWM_B pin represents the "on" or "active" state.
	RegisterSm3octrlFieldPolbEnumPolb_0 RegisterSm3octrlFieldPolbEnumType = false

	// RegisterSm3octrlFieldPolbEnumPolb_1 PWM_B output inverted. A low level on the PWM_B pin represents the "on" or "active" state.
	RegisterSm3octrlFieldPolbEnumPolb_1 RegisterSm3octrlFieldPolbEnumType = true

	RegisterSm3octrlFieldPolbShift = 9
	RegisterSm3octrlFieldPolbMask  = 0x200
)

// GetPolb PWM_B Output Polarity
func (r *RegisterSm3octrlType) GetPolb() RegisterSm3octrlFieldPolbEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3octrlFieldPolbMask) != 0
}

// SetPolb PWM_B Output Polarity
func (r *RegisterSm3octrlType) SetPolb(value RegisterSm3octrlFieldPolbEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3octrlFieldPolbMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3octrlFieldPolbMask)
	}
}

type RegisterSm3octrlFieldPolaEnumType bool

const (
	// RegisterSm3octrlFieldPolaEnumPola_0 PWM_A output not inverted. A high level on the PWM_A pin represents the "on" or "active" state.
	RegisterSm3octrlFieldPolaEnumPola_0 RegisterSm3octrlFieldPolaEnumType = false

	// RegisterSm3octrlFieldPolaEnumPola_1 PWM_A output inverted. A low level on the PWM_A pin represents the "on" or "active" state.
	RegisterSm3octrlFieldPolaEnumPola_1 RegisterSm3octrlFieldPolaEnumType = true

	RegisterSm3octrlFieldPolaShift = 10
	RegisterSm3octrlFieldPolaMask  = 0x400
)

// GetPola PWM_A Output Polarity
func (r *RegisterSm3octrlType) GetPola() RegisterSm3octrlFieldPolaEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3octrlFieldPolaMask) != 0
}

// SetPola PWM_A Output Polarity
func (r *RegisterSm3octrlType) SetPola(value RegisterSm3octrlFieldPolaEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3octrlFieldPolaMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3octrlFieldPolaMask)
	}
}

const (
	RegisterSm3octrlFieldPwmxinShift = 13
	RegisterSm3octrlFieldPwmxinMask  = 0x2000
)

// GetPwmxin PWM_X Input
func (r *RegisterSm3octrlType) GetPwmxin() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3octrlFieldPwmxinMask) != 0
}

const (
	RegisterSm3octrlFieldPwmbinShift = 14
	RegisterSm3octrlFieldPwmbinMask  = 0x4000
)

// GetPwmbin PWM_B Input
func (r *RegisterSm3octrlType) GetPwmbin() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3octrlFieldPwmbinMask) != 0
}

const (
	RegisterSm3octrlFieldPwmainShift = 15
	RegisterSm3octrlFieldPwmainMask  = 0x8000
)

// GetPwmain PWM_A Input
func (r *RegisterSm3octrlType) GetPwmain() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3octrlFieldPwmainMask) != 0
}

// RegisterSm3stsType Status Register
type RegisterSm3stsType uint16

func (r *RegisterSm3stsType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3stsType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterSm3stsType) StoreBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterSm3stsType) ClearBits(mask uint16) {
	volatile.StoreUint16((*uint16)(r), 0)
}

func (r *RegisterSm3stsType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm3stsFieldCmpfEnumType uint8

const (
	// RegisterSm3stsFieldCmpfEnumCmpf_0 No compare event has occurred for a particular VALx value.
	RegisterSm3stsFieldCmpfEnumCmpf_0 RegisterSm3stsFieldCmpfEnumType = 0x0

	// RegisterSm3stsFieldCmpfEnumCmpf_1 A compare event has occurred for a particular VALx value.
	RegisterSm3stsFieldCmpfEnumCmpf_1 RegisterSm3stsFieldCmpfEnumType = 0x1

	RegisterSm3stsFieldCmpfShift = 0
	RegisterSm3stsFieldCmpfMask  = 0x3f
)

// GetCmpf Compare Flags
func (r *RegisterSm3stsType) GetCmpf() RegisterSm3stsFieldCmpfEnumType {
	return RegisterSm3stsFieldCmpfEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm3stsFieldCmpfMask) >> RegisterSm3stsFieldCmpfShift)
}

// ClearCmpf Compare Flags
//
// ClearCmpf clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterSm3stsType) ClearCmpf(bits RegisterSm3stsFieldCmpfEnumType) {
	volatile.StoreUint16((*uint16)(r), ((uint16(bits) << RegisterSm3stsFieldCmpfShift) & RegisterSm3stsFieldCmpfMask))
}

const (
	RegisterSm3stsFieldCfx0Shift = 6
	RegisterSm3stsFieldCfx0Mask  = 0x40
)

// GetCfx0 Capture Flag X0
func (r *RegisterSm3stsType) GetCfx0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3stsFieldCfx0Mask) != 0
}

// ClearCfx0 Capture Flag X0
//
// ClearCfx0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSm3stsType) ClearCfx0() {
	volatile.StoreUint16((*uint16)(r), RegisterSm3stsFieldCfx0Mask)
}

const (
	RegisterSm3stsFieldCfx1Shift = 7
	RegisterSm3stsFieldCfx1Mask  = 0x80
)

// GetCfx1 Capture Flag X1
func (r *RegisterSm3stsType) GetCfx1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3stsFieldCfx1Mask) != 0
}

// ClearCfx1 Capture Flag X1
//
// ClearCfx1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSm3stsType) ClearCfx1() {
	volatile.StoreUint16((*uint16)(r), RegisterSm3stsFieldCfx1Mask)
}

const (
	RegisterSm3stsFieldCfb0Shift = 8
	RegisterSm3stsFieldCfb0Mask  = 0x100
)

// GetCfb0 Capture Flag B0
func (r *RegisterSm3stsType) GetCfb0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3stsFieldCfb0Mask) != 0
}

// ClearCfb0 Capture Flag B0
//
// ClearCfb0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSm3stsType) ClearCfb0() {
	volatile.StoreUint16((*uint16)(r), RegisterSm3stsFieldCfb0Mask)
}

const (
	RegisterSm3stsFieldCfb1Shift = 9
	RegisterSm3stsFieldCfb1Mask  = 0x200
)

// GetCfb1 Capture Flag B1
func (r *RegisterSm3stsType) GetCfb1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3stsFieldCfb1Mask) != 0
}

// ClearCfb1 Capture Flag B1
//
// ClearCfb1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSm3stsType) ClearCfb1() {
	volatile.StoreUint16((*uint16)(r), RegisterSm3stsFieldCfb1Mask)
}

const (
	RegisterSm3stsFieldCfa0Shift = 10
	RegisterSm3stsFieldCfa0Mask  = 0x400
)

// GetCfa0 Capture Flag A0
func (r *RegisterSm3stsType) GetCfa0() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3stsFieldCfa0Mask) != 0
}

// ClearCfa0 Capture Flag A0
//
// ClearCfa0 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSm3stsType) ClearCfa0() {
	volatile.StoreUint16((*uint16)(r), RegisterSm3stsFieldCfa0Mask)
}

const (
	RegisterSm3stsFieldCfa1Shift = 11
	RegisterSm3stsFieldCfa1Mask  = 0x800
)

// GetCfa1 Capture Flag A1
func (r *RegisterSm3stsType) GetCfa1() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3stsFieldCfa1Mask) != 0
}

// ClearCfa1 Capture Flag A1
//
// ClearCfa1 clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSm3stsType) ClearCfa1() {
	volatile.StoreUint16((*uint16)(r), RegisterSm3stsFieldCfa1Mask)
}

type RegisterSm3stsFieldRfEnumType bool

const (
	// RegisterSm3stsFieldRfEnumRf_0 No new reload cycle since last STS[RF] clearing
	RegisterSm3stsFieldRfEnumRf_0 RegisterSm3stsFieldRfEnumType = false

	// RegisterSm3stsFieldRfEnumRf_1 New reload cycle since last STS[RF] clearing
	RegisterSm3stsFieldRfEnumRf_1 RegisterSm3stsFieldRfEnumType = true

	RegisterSm3stsFieldRfShift = 12
	RegisterSm3stsFieldRfMask  = 0x1000
)

// GetRf Reload Flag
func (r *RegisterSm3stsType) GetRf() RegisterSm3stsFieldRfEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3stsFieldRfMask) != 0
}

// ClearRf Reload Flag
//
// ClearRf clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSm3stsType) ClearRf() {
	volatile.StoreUint16((*uint16)(r), RegisterSm3stsFieldRfMask)
}

type RegisterSm3stsFieldRefEnumType bool

const (
	// RegisterSm3stsFieldRefEnumRef_0 No reload error occurred.
	RegisterSm3stsFieldRefEnumRef_0 RegisterSm3stsFieldRefEnumType = false

	// RegisterSm3stsFieldRefEnumRef_1 Reload signal occurred with non-coherent data and MCTRL[LDOK] = 0.
	RegisterSm3stsFieldRefEnumRef_1 RegisterSm3stsFieldRefEnumType = true

	RegisterSm3stsFieldRefShift = 13
	RegisterSm3stsFieldRefMask  = 0x2000
)

// GetRef Reload Error Flag
func (r *RegisterSm3stsType) GetRef() RegisterSm3stsFieldRefEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3stsFieldRefMask) != 0
}

// ClearRef Reload Error Flag
//
// ClearRef clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSm3stsType) ClearRef() {
	volatile.StoreUint16((*uint16)(r), RegisterSm3stsFieldRefMask)
}

type RegisterSm3stsFieldRufEnumType bool

const (
	// RegisterSm3stsFieldRufEnumRuf_0 No register update has occurred since last reload.
	RegisterSm3stsFieldRufEnumRuf_0 RegisterSm3stsFieldRufEnumType = false

	// RegisterSm3stsFieldRufEnumRuf_1 At least one of the double buffered registers has been updated since the last reload.
	RegisterSm3stsFieldRufEnumRuf_1 RegisterSm3stsFieldRufEnumType = true

	RegisterSm3stsFieldRufShift = 14
	RegisterSm3stsFieldRufMask  = 0x4000
)

// GetRuf Registers Updated Flag
func (r *RegisterSm3stsType) GetRuf() RegisterSm3stsFieldRufEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3stsFieldRufMask) != 0
}

// RegisterSm3intenType Interrupt Enable Register
type RegisterSm3intenType uint16

func (r *RegisterSm3intenType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3intenType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3intenType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3intenType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3intenType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm3intenFieldCmpieEnumType uint8

const (
	// RegisterSm3intenFieldCmpieEnumCmpie_0 The corresponding STS[CMPF] bit will not cause an interrupt request.
	RegisterSm3intenFieldCmpieEnumCmpie_0 RegisterSm3intenFieldCmpieEnumType = 0x0

	// RegisterSm3intenFieldCmpieEnumCmpie_1 The corresponding STS[CMPF] bit will cause an interrupt request.
	RegisterSm3intenFieldCmpieEnumCmpie_1 RegisterSm3intenFieldCmpieEnumType = 0x1

	RegisterSm3intenFieldCmpieShift = 0
	RegisterSm3intenFieldCmpieMask  = 0x3f
)

// GetCmpie Compare Interrupt Enables
func (r *RegisterSm3intenType) GetCmpie() RegisterSm3intenFieldCmpieEnumType {
	return RegisterSm3intenFieldCmpieEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm3intenFieldCmpieMask) >> RegisterSm3intenFieldCmpieShift)
}

// SetCmpie Compare Interrupt Enables
func (r *RegisterSm3intenType) SetCmpie(value RegisterSm3intenFieldCmpieEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3intenFieldCmpieMask)|(uint16(value)<<RegisterSm3intenFieldCmpieShift))
}

type RegisterSm3intenFieldCx0ieEnumType bool

const (
	// RegisterSm3intenFieldCx0ieEnumCx0ie_0 Interrupt request disabled for STS[CFX0].
	RegisterSm3intenFieldCx0ieEnumCx0ie_0 RegisterSm3intenFieldCx0ieEnumType = false

	// RegisterSm3intenFieldCx0ieEnumCx0ie_1 Interrupt request enabled for STS[CFX0].
	RegisterSm3intenFieldCx0ieEnumCx0ie_1 RegisterSm3intenFieldCx0ieEnumType = true

	RegisterSm3intenFieldCx0ieShift = 6
	RegisterSm3intenFieldCx0ieMask  = 0x40
)

// GetCx0ie Capture X 0 Interrupt Enable
func (r *RegisterSm3intenType) GetCx0ie() RegisterSm3intenFieldCx0ieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3intenFieldCx0ieMask) != 0
}

// SetCx0ie Capture X 0 Interrupt Enable
func (r *RegisterSm3intenType) SetCx0ie(value RegisterSm3intenFieldCx0ieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3intenFieldCx0ieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3intenFieldCx0ieMask)
	}
}

type RegisterSm3intenFieldCx1ieEnumType bool

const (
	// RegisterSm3intenFieldCx1ieEnumCx1ie_0 Interrupt request disabled for STS[CFX1].
	RegisterSm3intenFieldCx1ieEnumCx1ie_0 RegisterSm3intenFieldCx1ieEnumType = false

	// RegisterSm3intenFieldCx1ieEnumCx1ie_1 Interrupt request enabled for STS[CFX1].
	RegisterSm3intenFieldCx1ieEnumCx1ie_1 RegisterSm3intenFieldCx1ieEnumType = true

	RegisterSm3intenFieldCx1ieShift = 7
	RegisterSm3intenFieldCx1ieMask  = 0x80
)

// GetCx1ie Capture X 1 Interrupt Enable
func (r *RegisterSm3intenType) GetCx1ie() RegisterSm3intenFieldCx1ieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3intenFieldCx1ieMask) != 0
}

// SetCx1ie Capture X 1 Interrupt Enable
func (r *RegisterSm3intenType) SetCx1ie(value RegisterSm3intenFieldCx1ieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3intenFieldCx1ieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3intenFieldCx1ieMask)
	}
}

type RegisterSm3intenFieldCb0ieEnumType bool

const (
	// RegisterSm3intenFieldCb0ieEnumCb0ie_0 Interrupt request disabled for STS[CFB0].
	RegisterSm3intenFieldCb0ieEnumCb0ie_0 RegisterSm3intenFieldCb0ieEnumType = false

	// RegisterSm3intenFieldCb0ieEnumCb0ie_1 Interrupt request enabled for STS[CFB0].
	RegisterSm3intenFieldCb0ieEnumCb0ie_1 RegisterSm3intenFieldCb0ieEnumType = true

	RegisterSm3intenFieldCb0ieShift = 8
	RegisterSm3intenFieldCb0ieMask  = 0x100
)

// GetCb0ie Capture B 0 Interrupt Enable
func (r *RegisterSm3intenType) GetCb0ie() RegisterSm3intenFieldCb0ieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3intenFieldCb0ieMask) != 0
}

// SetCb0ie Capture B 0 Interrupt Enable
func (r *RegisterSm3intenType) SetCb0ie(value RegisterSm3intenFieldCb0ieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3intenFieldCb0ieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3intenFieldCb0ieMask)
	}
}

type RegisterSm3intenFieldCb1ieEnumType bool

const (
	// RegisterSm3intenFieldCb1ieEnumCb1ie_0 Interrupt request disabled for STS[CFB1].
	RegisterSm3intenFieldCb1ieEnumCb1ie_0 RegisterSm3intenFieldCb1ieEnumType = false

	// RegisterSm3intenFieldCb1ieEnumCb1ie_1 Interrupt request enabled for STS[CFB1].
	RegisterSm3intenFieldCb1ieEnumCb1ie_1 RegisterSm3intenFieldCb1ieEnumType = true

	RegisterSm3intenFieldCb1ieShift = 9
	RegisterSm3intenFieldCb1ieMask  = 0x200
)

// GetCb1ie Capture B 1 Interrupt Enable
func (r *RegisterSm3intenType) GetCb1ie() RegisterSm3intenFieldCb1ieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3intenFieldCb1ieMask) != 0
}

// SetCb1ie Capture B 1 Interrupt Enable
func (r *RegisterSm3intenType) SetCb1ie(value RegisterSm3intenFieldCb1ieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3intenFieldCb1ieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3intenFieldCb1ieMask)
	}
}

type RegisterSm3intenFieldCa0ieEnumType bool

const (
	// RegisterSm3intenFieldCa0ieEnumCa0ie_0 Interrupt request disabled for STS[CFA0].
	RegisterSm3intenFieldCa0ieEnumCa0ie_0 RegisterSm3intenFieldCa0ieEnumType = false

	// RegisterSm3intenFieldCa0ieEnumCa0ie_1 Interrupt request enabled for STS[CFA0].
	RegisterSm3intenFieldCa0ieEnumCa0ie_1 RegisterSm3intenFieldCa0ieEnumType = true

	RegisterSm3intenFieldCa0ieShift = 10
	RegisterSm3intenFieldCa0ieMask  = 0x400
)

// GetCa0ie Capture A 0 Interrupt Enable
func (r *RegisterSm3intenType) GetCa0ie() RegisterSm3intenFieldCa0ieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3intenFieldCa0ieMask) != 0
}

// SetCa0ie Capture A 0 Interrupt Enable
func (r *RegisterSm3intenType) SetCa0ie(value RegisterSm3intenFieldCa0ieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3intenFieldCa0ieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3intenFieldCa0ieMask)
	}
}

type RegisterSm3intenFieldCa1ieEnumType bool

const (
	// RegisterSm3intenFieldCa1ieEnumCa1ie_0 Interrupt request disabled for STS[CFA1].
	RegisterSm3intenFieldCa1ieEnumCa1ie_0 RegisterSm3intenFieldCa1ieEnumType = false

	// RegisterSm3intenFieldCa1ieEnumCa1ie_1 Interrupt request enabled for STS[CFA1].
	RegisterSm3intenFieldCa1ieEnumCa1ie_1 RegisterSm3intenFieldCa1ieEnumType = true

	RegisterSm3intenFieldCa1ieShift = 11
	RegisterSm3intenFieldCa1ieMask  = 0x800
)

// GetCa1ie Capture A 1 Interrupt Enable
func (r *RegisterSm3intenType) GetCa1ie() RegisterSm3intenFieldCa1ieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3intenFieldCa1ieMask) != 0
}

// SetCa1ie Capture A 1 Interrupt Enable
func (r *RegisterSm3intenType) SetCa1ie(value RegisterSm3intenFieldCa1ieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3intenFieldCa1ieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3intenFieldCa1ieMask)
	}
}

type RegisterSm3intenFieldRieEnumType bool

const (
	// RegisterSm3intenFieldRieEnumRie_0 STS[RF] CPU interrupt requests disabled
	RegisterSm3intenFieldRieEnumRie_0 RegisterSm3intenFieldRieEnumType = false

	// RegisterSm3intenFieldRieEnumRie_1 STS[RF] CPU interrupt requests enabled
	RegisterSm3intenFieldRieEnumRie_1 RegisterSm3intenFieldRieEnumType = true

	RegisterSm3intenFieldRieShift = 12
	RegisterSm3intenFieldRieMask  = 0x1000
)

// GetRie Reload Interrupt Enable
func (r *RegisterSm3intenType) GetRie() RegisterSm3intenFieldRieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3intenFieldRieMask) != 0
}

// SetRie Reload Interrupt Enable
func (r *RegisterSm3intenType) SetRie(value RegisterSm3intenFieldRieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3intenFieldRieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3intenFieldRieMask)
	}
}

type RegisterSm3intenFieldReieEnumType bool

const (
	// RegisterSm3intenFieldReieEnumReie_0 STS[REF] CPU interrupt requests disabled
	RegisterSm3intenFieldReieEnumReie_0 RegisterSm3intenFieldReieEnumType = false

	// RegisterSm3intenFieldReieEnumReie_1 STS[REF] CPU interrupt requests enabled
	RegisterSm3intenFieldReieEnumReie_1 RegisterSm3intenFieldReieEnumType = true

	RegisterSm3intenFieldReieShift = 13
	RegisterSm3intenFieldReieMask  = 0x2000
)

// GetReie Reload Error Interrupt Enable
func (r *RegisterSm3intenType) GetReie() RegisterSm3intenFieldReieEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3intenFieldReieMask) != 0
}

// SetReie Reload Error Interrupt Enable
func (r *RegisterSm3intenType) SetReie(value RegisterSm3intenFieldReieEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3intenFieldReieMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3intenFieldReieMask)
	}
}

// RegisterSm3dmaenType DMA Enable Register
type RegisterSm3dmaenType uint16

func (r *RegisterSm3dmaenType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3dmaenType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3dmaenType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3dmaenType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3dmaenType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3dmaenFieldCx0deShift = 0
	RegisterSm3dmaenFieldCx0deMask  = 0x1
)

// GetCx0de Capture X0 FIFO DMA Enable
func (r *RegisterSm3dmaenType) GetCx0de() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3dmaenFieldCx0deMask) != 0
}

// SetCx0de Capture X0 FIFO DMA Enable
func (r *RegisterSm3dmaenType) SetCx0de(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3dmaenFieldCx0deMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3dmaenFieldCx0deMask)
	}
}

const (
	RegisterSm3dmaenFieldCx1deShift = 1
	RegisterSm3dmaenFieldCx1deMask  = 0x2
)

// GetCx1de Capture X1 FIFO DMA Enable
func (r *RegisterSm3dmaenType) GetCx1de() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3dmaenFieldCx1deMask) != 0
}

// SetCx1de Capture X1 FIFO DMA Enable
func (r *RegisterSm3dmaenType) SetCx1de(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3dmaenFieldCx1deMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3dmaenFieldCx1deMask)
	}
}

const (
	RegisterSm3dmaenFieldCb0deShift = 2
	RegisterSm3dmaenFieldCb0deMask  = 0x4
)

// GetCb0de Capture B0 FIFO DMA Enable
func (r *RegisterSm3dmaenType) GetCb0de() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3dmaenFieldCb0deMask) != 0
}

// SetCb0de Capture B0 FIFO DMA Enable
func (r *RegisterSm3dmaenType) SetCb0de(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3dmaenFieldCb0deMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3dmaenFieldCb0deMask)
	}
}

const (
	RegisterSm3dmaenFieldCb1deShift = 3
	RegisterSm3dmaenFieldCb1deMask  = 0x8
)

// GetCb1de Capture B1 FIFO DMA Enable
func (r *RegisterSm3dmaenType) GetCb1de() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3dmaenFieldCb1deMask) != 0
}

// SetCb1de Capture B1 FIFO DMA Enable
func (r *RegisterSm3dmaenType) SetCb1de(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3dmaenFieldCb1deMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3dmaenFieldCb1deMask)
	}
}

const (
	RegisterSm3dmaenFieldCa0deShift = 4
	RegisterSm3dmaenFieldCa0deMask  = 0x10
)

// GetCa0de Capture A0 FIFO DMA Enable
func (r *RegisterSm3dmaenType) GetCa0de() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3dmaenFieldCa0deMask) != 0
}

// SetCa0de Capture A0 FIFO DMA Enable
func (r *RegisterSm3dmaenType) SetCa0de(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3dmaenFieldCa0deMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3dmaenFieldCa0deMask)
	}
}

const (
	RegisterSm3dmaenFieldCa1deShift = 5
	RegisterSm3dmaenFieldCa1deMask  = 0x20
)

// GetCa1de Capture A1 FIFO DMA Enable
func (r *RegisterSm3dmaenType) GetCa1de() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3dmaenFieldCa1deMask) != 0
}

// SetCa1de Capture A1 FIFO DMA Enable
func (r *RegisterSm3dmaenType) SetCa1de(value bool) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3dmaenFieldCa1deMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3dmaenFieldCa1deMask)
	}
}

type RegisterSm3dmaenFieldCaptdeEnumType uint8

const (
	// RegisterSm3dmaenFieldCaptdeEnumCaptde_0 Read DMA requests disabled.
	RegisterSm3dmaenFieldCaptdeEnumCaptde_0 RegisterSm3dmaenFieldCaptdeEnumType = 0x0

	// RegisterSm3dmaenFieldCaptdeEnumCaptde_1 Exceeding a FIFO watermark sets the DMA read request. This requires at least one of DMAEN[CA1DE], DMAEN[CA0DE], DMAEN[CB1DE], DMAEN[CB0DE], DMAEN[CX1DE], or DMAEN[CX0DE] to also be set in order to determine to which watermark(s) the DMA request is sensitive.
	RegisterSm3dmaenFieldCaptdeEnumCaptde_1 RegisterSm3dmaenFieldCaptdeEnumType = 0x1

	// RegisterSm3dmaenFieldCaptdeEnumCaptde_2 A local sync (VAL1 matches counter) sets the read DMA request.
	RegisterSm3dmaenFieldCaptdeEnumCaptde_2 RegisterSm3dmaenFieldCaptdeEnumType = 0x2

	// RegisterSm3dmaenFieldCaptdeEnumCaptde_3 A local reload (STS[RF] being set) sets the read DMA request.
	RegisterSm3dmaenFieldCaptdeEnumCaptde_3 RegisterSm3dmaenFieldCaptdeEnumType = 0x3

	RegisterSm3dmaenFieldCaptdeShift = 6
	RegisterSm3dmaenFieldCaptdeMask  = 0xc0
)

// GetCaptde Capture DMA Enable Source Select
func (r *RegisterSm3dmaenType) GetCaptde() RegisterSm3dmaenFieldCaptdeEnumType {
	return RegisterSm3dmaenFieldCaptdeEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm3dmaenFieldCaptdeMask) >> RegisterSm3dmaenFieldCaptdeShift)
}

// SetCaptde Capture DMA Enable Source Select
func (r *RegisterSm3dmaenType) SetCaptde(value RegisterSm3dmaenFieldCaptdeEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3dmaenFieldCaptdeMask)|(uint16(value)<<RegisterSm3dmaenFieldCaptdeShift))
}

type RegisterSm3dmaenFieldFandEnumType bool

const (
	// RegisterSm3dmaenFieldFandEnumFand_0 Selected FIFO watermarks are OR'ed together.
	RegisterSm3dmaenFieldFandEnumFand_0 RegisterSm3dmaenFieldFandEnumType = false

	// RegisterSm3dmaenFieldFandEnumFand_1 Selected FIFO watermarks are AND'ed together.
	RegisterSm3dmaenFieldFandEnumFand_1 RegisterSm3dmaenFieldFandEnumType = true

	RegisterSm3dmaenFieldFandShift = 8
	RegisterSm3dmaenFieldFandMask  = 0x100
)

// GetFand FIFO Watermark AND Control
func (r *RegisterSm3dmaenType) GetFand() RegisterSm3dmaenFieldFandEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3dmaenFieldFandMask) != 0
}

// SetFand FIFO Watermark AND Control
func (r *RegisterSm3dmaenType) SetFand(value RegisterSm3dmaenFieldFandEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3dmaenFieldFandMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3dmaenFieldFandMask)
	}
}

type RegisterSm3dmaenFieldValdeEnumType bool

const (
	// RegisterSm3dmaenFieldValdeEnumValde_0 DMA write requests disabled
	RegisterSm3dmaenFieldValdeEnumValde_0 RegisterSm3dmaenFieldValdeEnumType = false

	// RegisterSm3dmaenFieldValdeEnumValde_1 DMA write requests for the VALx and FRACVALx registers enabled
	RegisterSm3dmaenFieldValdeEnumValde_1 RegisterSm3dmaenFieldValdeEnumType = true

	RegisterSm3dmaenFieldValdeShift = 9
	RegisterSm3dmaenFieldValdeMask  = 0x200
)

// GetValde Value Registers DMA Enable
func (r *RegisterSm3dmaenType) GetValde() RegisterSm3dmaenFieldValdeEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3dmaenFieldValdeMask) != 0
}

// SetValde Value Registers DMA Enable
func (r *RegisterSm3dmaenType) SetValde(value RegisterSm3dmaenFieldValdeEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3dmaenFieldValdeMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3dmaenFieldValdeMask)
	}
}

// RegisterSm3tctrlType Output Trigger Control Register
type RegisterSm3tctrlType uint16

func (r *RegisterSm3tctrlType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3tctrlType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3tctrlType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3tctrlType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3tctrlType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm3tctrlFieldOut_trig_enEnumType uint8

const (
	// RegisterSm3tctrlFieldOuttrigenEnumOut_trig_en_0 PWM_OUT_TRIGx will not set when the counter value matches the VALx value.
	RegisterSm3tctrlFieldOuttrigenEnumOut_trig_en_0 RegisterSm3tctrlFieldOut_trig_enEnumType = 0x0

	// RegisterSm3tctrlFieldOuttrigenEnumOut_trig_en_1 PWM_OUT_TRIGx will set when the counter value matches the VALx value.
	RegisterSm3tctrlFieldOuttrigenEnumOut_trig_en_1 RegisterSm3tctrlFieldOut_trig_enEnumType = 0x1

	RegisterSm3tctrlFieldOuttrigenShift = 0
	RegisterSm3tctrlFieldOuttrigenMask  = 0x3f
)

// GetOuttrigen Output Trigger Enables
func (r *RegisterSm3tctrlType) GetOuttrigen() RegisterSm3tctrlFieldOut_trig_enEnumType {
	return RegisterSm3tctrlFieldOut_trig_enEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm3tctrlFieldOuttrigenMask) >> RegisterSm3tctrlFieldOuttrigenShift)
}

// SetOuttrigen Output Trigger Enables
func (r *RegisterSm3tctrlType) SetOuttrigen(value RegisterSm3tctrlFieldOut_trig_enEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3tctrlFieldOuttrigenMask)|(uint16(value)<<RegisterSm3tctrlFieldOuttrigenShift))
}

type RegisterSm3tctrlFieldTrgfrqEnumType bool

const (
	// RegisterSm3tctrlFieldTrgfrqEnumTrgfrq_0 Trigger outputs are generated during every PWM period even if the PWM is not reloaded every period due to CTRL[LDFQ] being non-zero.
	RegisterSm3tctrlFieldTrgfrqEnumTrgfrq_0 RegisterSm3tctrlFieldTrgfrqEnumType = false

	// RegisterSm3tctrlFieldTrgfrqEnumTrgfrq_1 Trigger outputs are generated only during the final PWM period prior to a reload opportunity when the PWM is not reloaded every period due to CTRL[LDFQ] being non-zero.
	RegisterSm3tctrlFieldTrgfrqEnumTrgfrq_1 RegisterSm3tctrlFieldTrgfrqEnumType = true

	RegisterSm3tctrlFieldTrgfrqShift = 12
	RegisterSm3tctrlFieldTrgfrqMask  = 0x1000
)

// GetTrgfrq Trigger frequency
func (r *RegisterSm3tctrlType) GetTrgfrq() RegisterSm3tctrlFieldTrgfrqEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3tctrlFieldTrgfrqMask) != 0
}

// SetTrgfrq Trigger frequency
func (r *RegisterSm3tctrlType) SetTrgfrq(value RegisterSm3tctrlFieldTrgfrqEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3tctrlFieldTrgfrqMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3tctrlFieldTrgfrqMask)
	}
}

type RegisterSm3tctrlFieldPwbot1EnumType bool

const (
	// RegisterSm3tctrlFieldPwbot1EnumPwbot1_0 Route the PWM_OUT_TRIG1 signal to PWM_OUT_TRIG1 port.
	RegisterSm3tctrlFieldPwbot1EnumPwbot1_0 RegisterSm3tctrlFieldPwbot1EnumType = false

	// RegisterSm3tctrlFieldPwbot1EnumPwbot1_1 Route the PWMB output to the PWM_OUT_TRIG1 port.
	RegisterSm3tctrlFieldPwbot1EnumPwbot1_1 RegisterSm3tctrlFieldPwbot1EnumType = true

	RegisterSm3tctrlFieldPwbot1Shift = 14
	RegisterSm3tctrlFieldPwbot1Mask  = 0x4000
)

// GetPwbot1 Output Trigger 1 Source Select
func (r *RegisterSm3tctrlType) GetPwbot1() RegisterSm3tctrlFieldPwbot1EnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3tctrlFieldPwbot1Mask) != 0
}

// SetPwbot1 Output Trigger 1 Source Select
func (r *RegisterSm3tctrlType) SetPwbot1(value RegisterSm3tctrlFieldPwbot1EnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3tctrlFieldPwbot1Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3tctrlFieldPwbot1Mask)
	}
}

type RegisterSm3tctrlFieldPwaot0EnumType bool

const (
	// RegisterSm3tctrlFieldPwaot0EnumPwaot0_0 Route the PWM_OUT_TRIG0 signal to PWM_OUT_TRIG0 port.
	RegisterSm3tctrlFieldPwaot0EnumPwaot0_0 RegisterSm3tctrlFieldPwaot0EnumType = false

	// RegisterSm3tctrlFieldPwaot0EnumPwaot0_1 Route the PWMA output to the PWM_OUT_TRIG0 port.
	RegisterSm3tctrlFieldPwaot0EnumPwaot0_1 RegisterSm3tctrlFieldPwaot0EnumType = true

	RegisterSm3tctrlFieldPwaot0Shift = 15
	RegisterSm3tctrlFieldPwaot0Mask  = 0x8000
)

// GetPwaot0 Output Trigger 0 Source Select
func (r *RegisterSm3tctrlType) GetPwaot0() RegisterSm3tctrlFieldPwaot0EnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3tctrlFieldPwaot0Mask) != 0
}

// SetPwaot0 Output Trigger 0 Source Select
func (r *RegisterSm3tctrlType) SetPwaot0(value RegisterSm3tctrlFieldPwaot0EnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3tctrlFieldPwaot0Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3tctrlFieldPwaot0Mask)
	}
}

// RegisterSm3dismap0Type Fault Disable Mapping Register 0
type RegisterSm3dismap0Type uint16

func (r *RegisterSm3dismap0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3dismap0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3dismap0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3dismap0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3dismap0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3dismap0FieldDis0aShift = 0
	RegisterSm3dismap0FieldDis0aMask  = 0xf
)

// GetDis0a PWM_A Fault Disable Mask 0
func (r *RegisterSm3dismap0Type) GetDis0a() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3dismap0FieldDis0aMask) >> RegisterSm3dismap0FieldDis0aShift)
}

// SetDis0a PWM_A Fault Disable Mask 0
func (r *RegisterSm3dismap0Type) SetDis0a(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3dismap0FieldDis0aMask)|(uint16(value)<<RegisterSm3dismap0FieldDis0aShift))
}

const (
	RegisterSm3dismap0FieldDis0bShift = 4
	RegisterSm3dismap0FieldDis0bMask  = 0xf0
)

// GetDis0b PWM_B Fault Disable Mask 0
func (r *RegisterSm3dismap0Type) GetDis0b() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3dismap0FieldDis0bMask) >> RegisterSm3dismap0FieldDis0bShift)
}

// SetDis0b PWM_B Fault Disable Mask 0
func (r *RegisterSm3dismap0Type) SetDis0b(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3dismap0FieldDis0bMask)|(uint16(value)<<RegisterSm3dismap0FieldDis0bShift))
}

const (
	RegisterSm3dismap0FieldDis0xShift = 8
	RegisterSm3dismap0FieldDis0xMask  = 0xf00
)

// GetDis0x PWM_X Fault Disable Mask 0
func (r *RegisterSm3dismap0Type) GetDis0x() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3dismap0FieldDis0xMask) >> RegisterSm3dismap0FieldDis0xShift)
}

// SetDis0x PWM_X Fault Disable Mask 0
func (r *RegisterSm3dismap0Type) SetDis0x(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3dismap0FieldDis0xMask)|(uint16(value)<<RegisterSm3dismap0FieldDis0xShift))
}

// RegisterSm3dismap1Type Fault Disable Mapping Register 1
type RegisterSm3dismap1Type uint16

func (r *RegisterSm3dismap1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3dismap1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3dismap1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3dismap1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3dismap1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3dismap1FieldDis1aShift = 0
	RegisterSm3dismap1FieldDis1aMask  = 0xf
)

// GetDis1a PWM_A Fault Disable Mask 1
func (r *RegisterSm3dismap1Type) GetDis1a() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3dismap1FieldDis1aMask) >> RegisterSm3dismap1FieldDis1aShift)
}

// SetDis1a PWM_A Fault Disable Mask 1
func (r *RegisterSm3dismap1Type) SetDis1a(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3dismap1FieldDis1aMask)|(uint16(value)<<RegisterSm3dismap1FieldDis1aShift))
}

const (
	RegisterSm3dismap1FieldDis1bShift = 4
	RegisterSm3dismap1FieldDis1bMask  = 0xf0
)

// GetDis1b PWM_B Fault Disable Mask 1
func (r *RegisterSm3dismap1Type) GetDis1b() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3dismap1FieldDis1bMask) >> RegisterSm3dismap1FieldDis1bShift)
}

// SetDis1b PWM_B Fault Disable Mask 1
func (r *RegisterSm3dismap1Type) SetDis1b(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3dismap1FieldDis1bMask)|(uint16(value)<<RegisterSm3dismap1FieldDis1bShift))
}

const (
	RegisterSm3dismap1FieldDis1xShift = 8
	RegisterSm3dismap1FieldDis1xMask  = 0xf00
)

// GetDis1x PWM_X Fault Disable Mask 1
func (r *RegisterSm3dismap1Type) GetDis1x() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3dismap1FieldDis1xMask) >> RegisterSm3dismap1FieldDis1xShift)
}

// SetDis1x PWM_X Fault Disable Mask 1
func (r *RegisterSm3dismap1Type) SetDis1x(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3dismap1FieldDis1xMask)|(uint16(value)<<RegisterSm3dismap1FieldDis1xShift))
}

// RegisterSm3dtcnt0Type Deadtime Count Register 0
type RegisterSm3dtcnt0Type uint16

func (r *RegisterSm3dtcnt0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3dtcnt0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3dtcnt0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3dtcnt0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3dtcnt0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3dtcnt0FieldDtcnt0Shift = 0
	RegisterSm3dtcnt0FieldDtcnt0Mask  = 0xffff
)

// GetDtcnt0 DTCNT0
func (r *RegisterSm3dtcnt0Type) GetDtcnt0() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm3dtcnt0FieldDtcnt0Mask) >> RegisterSm3dtcnt0FieldDtcnt0Shift)
}

// SetDtcnt0 DTCNT0
func (r *RegisterSm3dtcnt0Type) SetDtcnt0(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3dtcnt0FieldDtcnt0Mask)|(uint16(value)<<RegisterSm3dtcnt0FieldDtcnt0Shift))
}

// RegisterSm3dtcnt1Type Deadtime Count Register 1
type RegisterSm3dtcnt1Type uint16

func (r *RegisterSm3dtcnt1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3dtcnt1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3dtcnt1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3dtcnt1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3dtcnt1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3dtcnt1FieldDtcnt1Shift = 0
	RegisterSm3dtcnt1FieldDtcnt1Mask  = 0xffff
)

// GetDtcnt1 DTCNT1
func (r *RegisterSm3dtcnt1Type) GetDtcnt1() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm3dtcnt1FieldDtcnt1Mask) >> RegisterSm3dtcnt1FieldDtcnt1Shift)
}

// SetDtcnt1 DTCNT1
func (r *RegisterSm3dtcnt1Type) SetDtcnt1(value uint16) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3dtcnt1FieldDtcnt1Mask)|(uint16(value)<<RegisterSm3dtcnt1FieldDtcnt1Shift))
}

// RegisterSm3captctrlaType Capture Control A Register
type RegisterSm3captctrlaType uint16

func (r *RegisterSm3captctrlaType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3captctrlaType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3captctrlaType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3captctrlaType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3captctrlaType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm3captctrlaFieldArmaEnumType bool

const (
	// RegisterSm3captctrlaFieldArmaEnumArma_0 Input capture operation is disabled.
	RegisterSm3captctrlaFieldArmaEnumArma_0 RegisterSm3captctrlaFieldArmaEnumType = false

	// RegisterSm3captctrlaFieldArmaEnumArma_1 Input capture operation as specified by CAPTCTRLA[EDGAx] is enabled.
	RegisterSm3captctrlaFieldArmaEnumArma_1 RegisterSm3captctrlaFieldArmaEnumType = true

	RegisterSm3captctrlaFieldArmaShift = 0
	RegisterSm3captctrlaFieldArmaMask  = 0x1
)

// GetArma Arm A
func (r *RegisterSm3captctrlaType) GetArma() RegisterSm3captctrlaFieldArmaEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3captctrlaFieldArmaMask) != 0
}

// SetArma Arm A
func (r *RegisterSm3captctrlaType) SetArma(value RegisterSm3captctrlaFieldArmaEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3captctrlaFieldArmaMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3captctrlaFieldArmaMask)
	}
}

type RegisterSm3captctrlaFieldOneshotaEnumType bool

const (
	// RegisterSm3captctrlaFieldOneshotaEnumOneshota_0 Free running mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after CAPTCTRLA[ARMA] is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and capture circuit 0 is re-armed. The process continues indefinitely.If only one of the capture circuits is enabled, then captures continue indefinitely on the enabled capture circuit.
	RegisterSm3captctrlaFieldOneshotaEnumOneshota_0 RegisterSm3captctrlaFieldOneshotaEnumType = false

	// RegisterSm3captctrlaFieldOneshotaEnumOneshota_1 One shot mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after CAPTCTRLA[ARMA] is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and CAPTCTRLA[ARMA] is cleared. No further captures will be performed until CAPTCTRLA[ARMA] is set again.If only one of the capture circuits is enabled, then a single capture will occur on the enabled capture circuit and CAPTCTRLA[ARMA] is then cleared.
	RegisterSm3captctrlaFieldOneshotaEnumOneshota_1 RegisterSm3captctrlaFieldOneshotaEnumType = true

	RegisterSm3captctrlaFieldOneshotaShift = 1
	RegisterSm3captctrlaFieldOneshotaMask  = 0x2
)

// GetOneshota One Shot Mode A
func (r *RegisterSm3captctrlaType) GetOneshota() RegisterSm3captctrlaFieldOneshotaEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3captctrlaFieldOneshotaMask) != 0
}

// SetOneshota One Shot Mode A
func (r *RegisterSm3captctrlaType) SetOneshota(value RegisterSm3captctrlaFieldOneshotaEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3captctrlaFieldOneshotaMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3captctrlaFieldOneshotaMask)
	}
}

type RegisterSm3captctrlaFieldEdga0EnumType uint8

const (
	// RegisterSm3captctrlaFieldEdga0EnumEdga0_0 Disabled
	RegisterSm3captctrlaFieldEdga0EnumEdga0_0 RegisterSm3captctrlaFieldEdga0EnumType = 0x0

	// RegisterSm3captctrlaFieldEdga0EnumEdga0_1 Capture falling edges
	RegisterSm3captctrlaFieldEdga0EnumEdga0_1 RegisterSm3captctrlaFieldEdga0EnumType = 0x1

	// RegisterSm3captctrlaFieldEdga0EnumEdga0_2 Capture rising edges
	RegisterSm3captctrlaFieldEdga0EnumEdga0_2 RegisterSm3captctrlaFieldEdga0EnumType = 0x2

	// RegisterSm3captctrlaFieldEdga0EnumEdga0_3 Capture any edge
	RegisterSm3captctrlaFieldEdga0EnumEdga0_3 RegisterSm3captctrlaFieldEdga0EnumType = 0x3

	RegisterSm3captctrlaFieldEdga0Shift = 2
	RegisterSm3captctrlaFieldEdga0Mask  = 0xc
)

// GetEdga0 Edge A 0
func (r *RegisterSm3captctrlaType) GetEdga0() RegisterSm3captctrlaFieldEdga0EnumType {
	return RegisterSm3captctrlaFieldEdga0EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm3captctrlaFieldEdga0Mask) >> RegisterSm3captctrlaFieldEdga0Shift)
}

// SetEdga0 Edge A 0
func (r *RegisterSm3captctrlaType) SetEdga0(value RegisterSm3captctrlaFieldEdga0EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3captctrlaFieldEdga0Mask)|(uint16(value)<<RegisterSm3captctrlaFieldEdga0Shift))
}

type RegisterSm3captctrlaFieldEdga1EnumType uint8

const (
	// RegisterSm3captctrlaFieldEdga1EnumEdga1_0 Disabled
	RegisterSm3captctrlaFieldEdga1EnumEdga1_0 RegisterSm3captctrlaFieldEdga1EnumType = 0x0

	// RegisterSm3captctrlaFieldEdga1EnumEdga1_1 Capture falling edges
	RegisterSm3captctrlaFieldEdga1EnumEdga1_1 RegisterSm3captctrlaFieldEdga1EnumType = 0x1

	// RegisterSm3captctrlaFieldEdga1EnumEdga1_2 Capture rising edges
	RegisterSm3captctrlaFieldEdga1EnumEdga1_2 RegisterSm3captctrlaFieldEdga1EnumType = 0x2

	// RegisterSm3captctrlaFieldEdga1EnumEdga1_3 Capture any edge
	RegisterSm3captctrlaFieldEdga1EnumEdga1_3 RegisterSm3captctrlaFieldEdga1EnumType = 0x3

	RegisterSm3captctrlaFieldEdga1Shift = 4
	RegisterSm3captctrlaFieldEdga1Mask  = 0x30
)

// GetEdga1 Edge A 1
func (r *RegisterSm3captctrlaType) GetEdga1() RegisterSm3captctrlaFieldEdga1EnumType {
	return RegisterSm3captctrlaFieldEdga1EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm3captctrlaFieldEdga1Mask) >> RegisterSm3captctrlaFieldEdga1Shift)
}

// SetEdga1 Edge A 1
func (r *RegisterSm3captctrlaType) SetEdga1(value RegisterSm3captctrlaFieldEdga1EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3captctrlaFieldEdga1Mask)|(uint16(value)<<RegisterSm3captctrlaFieldEdga1Shift))
}

type RegisterSm3captctrlaFieldInp_selaEnumType bool

const (
	// RegisterSm3captctrlaFieldInpselaEnumInp_sela_0 Raw PWM_A input signal selected as source.
	RegisterSm3captctrlaFieldInpselaEnumInp_sela_0 RegisterSm3captctrlaFieldInp_selaEnumType = false

	// RegisterSm3captctrlaFieldInpselaEnumInp_sela_1 Output of edge counter/compare selected as source. Note that when this bitfield is set to 1, the internal edge counter is enabled and the rising and/or falling edges specified by the CAPTCTRLA[EDGA0] and CAPTCTRLA[EDGA1] fields are ignored. The software must still place a value other than 00 in either or both of the CAPTCTLRA[EDGA0] and/or CAPTCTRLA[EDGA1] fields in order to enable one or both of the capture registers.
	RegisterSm3captctrlaFieldInpselaEnumInp_sela_1 RegisterSm3captctrlaFieldInp_selaEnumType = true

	RegisterSm3captctrlaFieldInpselaShift = 6
	RegisterSm3captctrlaFieldInpselaMask  = 0x40
)

// GetInpsela Input Select A
func (r *RegisterSm3captctrlaType) GetInpsela() RegisterSm3captctrlaFieldInp_selaEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3captctrlaFieldInpselaMask) != 0
}

// SetInpsela Input Select A
func (r *RegisterSm3captctrlaType) SetInpsela(value RegisterSm3captctrlaFieldInp_selaEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3captctrlaFieldInpselaMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3captctrlaFieldInpselaMask)
	}
}

type RegisterSm3captctrlaFieldEdgcnta_enEnumType bool

const (
	// RegisterSm3captctrlaFieldEdgcntaenEnumEdgcnta_en_0 Edge counter disabled and held in reset
	RegisterSm3captctrlaFieldEdgcntaenEnumEdgcnta_en_0 RegisterSm3captctrlaFieldEdgcnta_enEnumType = false

	// RegisterSm3captctrlaFieldEdgcntaenEnumEdgcnta_en_1 Edge counter enabled
	RegisterSm3captctrlaFieldEdgcntaenEnumEdgcnta_en_1 RegisterSm3captctrlaFieldEdgcnta_enEnumType = true

	RegisterSm3captctrlaFieldEdgcntaenShift = 7
	RegisterSm3captctrlaFieldEdgcntaenMask  = 0x80
)

// GetEdgcntaen Edge Counter A Enable
func (r *RegisterSm3captctrlaType) GetEdgcntaen() RegisterSm3captctrlaFieldEdgcnta_enEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3captctrlaFieldEdgcntaenMask) != 0
}

// SetEdgcntaen Edge Counter A Enable
func (r *RegisterSm3captctrlaType) SetEdgcntaen(value RegisterSm3captctrlaFieldEdgcnta_enEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3captctrlaFieldEdgcntaenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3captctrlaFieldEdgcntaenMask)
	}
}

const (
	RegisterSm3captctrlaFieldCfawmShift = 8
	RegisterSm3captctrlaFieldCfawmMask  = 0x300
)

// GetCfawm Capture A FIFOs Water Mark
func (r *RegisterSm3captctrlaType) GetCfawm() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3captctrlaFieldCfawmMask) >> RegisterSm3captctrlaFieldCfawmShift)
}

// SetCfawm Capture A FIFOs Water Mark
func (r *RegisterSm3captctrlaType) SetCfawm(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3captctrlaFieldCfawmMask)|(uint16(value)<<RegisterSm3captctrlaFieldCfawmShift))
}

const (
	RegisterSm3captctrlaFieldCa0cntShift = 10
	RegisterSm3captctrlaFieldCa0cntMask  = 0x1c00
)

// GetCa0cnt Capture A0 FIFO Word Count
func (r *RegisterSm3captctrlaType) GetCa0cnt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3captctrlaFieldCa0cntMask) >> RegisterSm3captctrlaFieldCa0cntShift)
}

const (
	RegisterSm3captctrlaFieldCa1cntShift = 13
	RegisterSm3captctrlaFieldCa1cntMask  = 0xe000
)

// GetCa1cnt Capture A1 FIFO Word Count
func (r *RegisterSm3captctrlaType) GetCa1cnt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3captctrlaFieldCa1cntMask) >> RegisterSm3captctrlaFieldCa1cntShift)
}

// RegisterSm3captcompaType Capture Compare A Register
type RegisterSm3captcompaType uint16

func (r *RegisterSm3captcompaType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3captcompaType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3captcompaType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3captcompaType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3captcompaType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3captcompaFieldEdgcmpaShift = 0
	RegisterSm3captcompaFieldEdgcmpaMask  = 0xff
)

// GetEdgcmpa Edge Compare A
func (r *RegisterSm3captcompaType) GetEdgcmpa() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3captcompaFieldEdgcmpaMask) >> RegisterSm3captcompaFieldEdgcmpaShift)
}

// SetEdgcmpa Edge Compare A
func (r *RegisterSm3captcompaType) SetEdgcmpa(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3captcompaFieldEdgcmpaMask)|(uint16(value)<<RegisterSm3captcompaFieldEdgcmpaShift))
}

const (
	RegisterSm3captcompaFieldEdgcntaShift = 8
	RegisterSm3captcompaFieldEdgcntaMask  = 0xff00
)

// GetEdgcnta Edge Counter A
func (r *RegisterSm3captcompaType) GetEdgcnta() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3captcompaFieldEdgcntaMask) >> RegisterSm3captcompaFieldEdgcntaShift)
}

// RegisterSm3captctrlbType Capture Control B Register
type RegisterSm3captctrlbType uint16

func (r *RegisterSm3captctrlbType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3captctrlbType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3captctrlbType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3captctrlbType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3captctrlbType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm3captctrlbFieldArmbEnumType bool

const (
	// RegisterSm3captctrlbFieldArmbEnumArmb_0 Input capture operation is disabled.
	RegisterSm3captctrlbFieldArmbEnumArmb_0 RegisterSm3captctrlbFieldArmbEnumType = false

	// RegisterSm3captctrlbFieldArmbEnumArmb_1 Input capture operation as specified by CAPTCTRLB[EDGBx] is enabled.
	RegisterSm3captctrlbFieldArmbEnumArmb_1 RegisterSm3captctrlbFieldArmbEnumType = true

	RegisterSm3captctrlbFieldArmbShift = 0
	RegisterSm3captctrlbFieldArmbMask  = 0x1
)

// GetArmb Arm B
func (r *RegisterSm3captctrlbType) GetArmb() RegisterSm3captctrlbFieldArmbEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3captctrlbFieldArmbMask) != 0
}

// SetArmb Arm B
func (r *RegisterSm3captctrlbType) SetArmb(value RegisterSm3captctrlbFieldArmbEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3captctrlbFieldArmbMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3captctrlbFieldArmbMask)
	}
}

type RegisterSm3captctrlbFieldOneshotbEnumType bool

const (
	// RegisterSm3captctrlbFieldOneshotbEnumOneshotb_0 Free running mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after CAPTCTRLB[ARMB] is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and capture circuit 0 is re-armed. The process continues indefinitely.If only one of the capture circuits is enabled, then captures continue indefinitely on the enabled capture circuit.
	RegisterSm3captctrlbFieldOneshotbEnumOneshotb_0 RegisterSm3captctrlbFieldOneshotbEnumType = false

	// RegisterSm3captctrlbFieldOneshotbEnumOneshotb_1 One shot mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after CAPTCTRLB[ARMB] is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and CAPTCTRLB[ARMB] is cleared. No further captures will be performed until CAPTCTRLB[ARMB] is set again.If only one of the capture circuits is enabled, then a single capture will occur on the enabled capture circuit and CAPTCTRLB[ARMB] is then cleared.
	RegisterSm3captctrlbFieldOneshotbEnumOneshotb_1 RegisterSm3captctrlbFieldOneshotbEnumType = true

	RegisterSm3captctrlbFieldOneshotbShift = 1
	RegisterSm3captctrlbFieldOneshotbMask  = 0x2
)

// GetOneshotb One Shot Mode B
func (r *RegisterSm3captctrlbType) GetOneshotb() RegisterSm3captctrlbFieldOneshotbEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3captctrlbFieldOneshotbMask) != 0
}

// SetOneshotb One Shot Mode B
func (r *RegisterSm3captctrlbType) SetOneshotb(value RegisterSm3captctrlbFieldOneshotbEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3captctrlbFieldOneshotbMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3captctrlbFieldOneshotbMask)
	}
}

type RegisterSm3captctrlbFieldEdgb0EnumType uint8

const (
	// RegisterSm3captctrlbFieldEdgb0EnumEdgb0_0 Disabled
	RegisterSm3captctrlbFieldEdgb0EnumEdgb0_0 RegisterSm3captctrlbFieldEdgb0EnumType = 0x0

	// RegisterSm3captctrlbFieldEdgb0EnumEdgb0_1 Capture falling edges
	RegisterSm3captctrlbFieldEdgb0EnumEdgb0_1 RegisterSm3captctrlbFieldEdgb0EnumType = 0x1

	// RegisterSm3captctrlbFieldEdgb0EnumEdgb0_2 Capture rising edges
	RegisterSm3captctrlbFieldEdgb0EnumEdgb0_2 RegisterSm3captctrlbFieldEdgb0EnumType = 0x2

	// RegisterSm3captctrlbFieldEdgb0EnumEdgb0_3 Capture any edge
	RegisterSm3captctrlbFieldEdgb0EnumEdgb0_3 RegisterSm3captctrlbFieldEdgb0EnumType = 0x3

	RegisterSm3captctrlbFieldEdgb0Shift = 2
	RegisterSm3captctrlbFieldEdgb0Mask  = 0xc
)

// GetEdgb0 Edge B 0
func (r *RegisterSm3captctrlbType) GetEdgb0() RegisterSm3captctrlbFieldEdgb0EnumType {
	return RegisterSm3captctrlbFieldEdgb0EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm3captctrlbFieldEdgb0Mask) >> RegisterSm3captctrlbFieldEdgb0Shift)
}

// SetEdgb0 Edge B 0
func (r *RegisterSm3captctrlbType) SetEdgb0(value RegisterSm3captctrlbFieldEdgb0EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3captctrlbFieldEdgb0Mask)|(uint16(value)<<RegisterSm3captctrlbFieldEdgb0Shift))
}

type RegisterSm3captctrlbFieldEdgb1EnumType uint8

const (
	// RegisterSm3captctrlbFieldEdgb1EnumEdgb1_0 Disabled
	RegisterSm3captctrlbFieldEdgb1EnumEdgb1_0 RegisterSm3captctrlbFieldEdgb1EnumType = 0x0

	// RegisterSm3captctrlbFieldEdgb1EnumEdgb1_1 Capture falling edges
	RegisterSm3captctrlbFieldEdgb1EnumEdgb1_1 RegisterSm3captctrlbFieldEdgb1EnumType = 0x1

	// RegisterSm3captctrlbFieldEdgb1EnumEdgb1_2 Capture rising edges
	RegisterSm3captctrlbFieldEdgb1EnumEdgb1_2 RegisterSm3captctrlbFieldEdgb1EnumType = 0x2

	// RegisterSm3captctrlbFieldEdgb1EnumEdgb1_3 Capture any edge
	RegisterSm3captctrlbFieldEdgb1EnumEdgb1_3 RegisterSm3captctrlbFieldEdgb1EnumType = 0x3

	RegisterSm3captctrlbFieldEdgb1Shift = 4
	RegisterSm3captctrlbFieldEdgb1Mask  = 0x30
)

// GetEdgb1 Edge B 1
func (r *RegisterSm3captctrlbType) GetEdgb1() RegisterSm3captctrlbFieldEdgb1EnumType {
	return RegisterSm3captctrlbFieldEdgb1EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm3captctrlbFieldEdgb1Mask) >> RegisterSm3captctrlbFieldEdgb1Shift)
}

// SetEdgb1 Edge B 1
func (r *RegisterSm3captctrlbType) SetEdgb1(value RegisterSm3captctrlbFieldEdgb1EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3captctrlbFieldEdgb1Mask)|(uint16(value)<<RegisterSm3captctrlbFieldEdgb1Shift))
}

type RegisterSm3captctrlbFieldInp_selbEnumType bool

const (
	// RegisterSm3captctrlbFieldInpselbEnumInp_selb_0 Raw PWM_B input signal selected as source.
	RegisterSm3captctrlbFieldInpselbEnumInp_selb_0 RegisterSm3captctrlbFieldInp_selbEnumType = false

	// RegisterSm3captctrlbFieldInpselbEnumInp_selb_1 Output of edge counter/compare selected as source. Note that when this bitfield is set to 1, the internal edge counter is enabled and the rising and/or falling edges specified by the CAPTCTRLB[EDGB0] and CAPTCTRLB[EDGB1] fields are ignored. The software must still place a value other than 00 in either or both of the CAPTCTLRB[EDGB0] and/or CAPTCTRLB[EDGB1] fields in order to enable one or both of the capture registers.
	RegisterSm3captctrlbFieldInpselbEnumInp_selb_1 RegisterSm3captctrlbFieldInp_selbEnumType = true

	RegisterSm3captctrlbFieldInpselbShift = 6
	RegisterSm3captctrlbFieldInpselbMask  = 0x40
)

// GetInpselb Input Select B
func (r *RegisterSm3captctrlbType) GetInpselb() RegisterSm3captctrlbFieldInp_selbEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3captctrlbFieldInpselbMask) != 0
}

// SetInpselb Input Select B
func (r *RegisterSm3captctrlbType) SetInpselb(value RegisterSm3captctrlbFieldInp_selbEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3captctrlbFieldInpselbMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3captctrlbFieldInpselbMask)
	}
}

type RegisterSm3captctrlbFieldEdgcntb_enEnumType bool

const (
	// RegisterSm3captctrlbFieldEdgcntbenEnumEdgcntb_en_0 Edge counter disabled and held in reset
	RegisterSm3captctrlbFieldEdgcntbenEnumEdgcntb_en_0 RegisterSm3captctrlbFieldEdgcntb_enEnumType = false

	// RegisterSm3captctrlbFieldEdgcntbenEnumEdgcntb_en_1 Edge counter enabled
	RegisterSm3captctrlbFieldEdgcntbenEnumEdgcntb_en_1 RegisterSm3captctrlbFieldEdgcntb_enEnumType = true

	RegisterSm3captctrlbFieldEdgcntbenShift = 7
	RegisterSm3captctrlbFieldEdgcntbenMask  = 0x80
)

// GetEdgcntben Edge Counter B Enable
func (r *RegisterSm3captctrlbType) GetEdgcntben() RegisterSm3captctrlbFieldEdgcntb_enEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3captctrlbFieldEdgcntbenMask) != 0
}

// SetEdgcntben Edge Counter B Enable
func (r *RegisterSm3captctrlbType) SetEdgcntben(value RegisterSm3captctrlbFieldEdgcntb_enEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3captctrlbFieldEdgcntbenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3captctrlbFieldEdgcntbenMask)
	}
}

const (
	RegisterSm3captctrlbFieldCfbwmShift = 8
	RegisterSm3captctrlbFieldCfbwmMask  = 0x300
)

// GetCfbwm Capture B FIFOs Water Mark
func (r *RegisterSm3captctrlbType) GetCfbwm() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3captctrlbFieldCfbwmMask) >> RegisterSm3captctrlbFieldCfbwmShift)
}

// SetCfbwm Capture B FIFOs Water Mark
func (r *RegisterSm3captctrlbType) SetCfbwm(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3captctrlbFieldCfbwmMask)|(uint16(value)<<RegisterSm3captctrlbFieldCfbwmShift))
}

const (
	RegisterSm3captctrlbFieldCb0cntShift = 10
	RegisterSm3captctrlbFieldCb0cntMask  = 0x1c00
)

// GetCb0cnt Capture B0 FIFO Word Count
func (r *RegisterSm3captctrlbType) GetCb0cnt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3captctrlbFieldCb0cntMask) >> RegisterSm3captctrlbFieldCb0cntShift)
}

const (
	RegisterSm3captctrlbFieldCb1cntShift = 13
	RegisterSm3captctrlbFieldCb1cntMask  = 0xe000
)

// GetCb1cnt Capture B1 FIFO Word Count
func (r *RegisterSm3captctrlbType) GetCb1cnt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3captctrlbFieldCb1cntMask) >> RegisterSm3captctrlbFieldCb1cntShift)
}

// RegisterSm3captcompbType Capture Compare B Register
type RegisterSm3captcompbType uint16

func (r *RegisterSm3captcompbType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3captcompbType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3captcompbType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3captcompbType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3captcompbType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3captcompbFieldEdgcmpbShift = 0
	RegisterSm3captcompbFieldEdgcmpbMask  = 0xff
)

// GetEdgcmpb Edge Compare B
func (r *RegisterSm3captcompbType) GetEdgcmpb() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3captcompbFieldEdgcmpbMask) >> RegisterSm3captcompbFieldEdgcmpbShift)
}

// SetEdgcmpb Edge Compare B
func (r *RegisterSm3captcompbType) SetEdgcmpb(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3captcompbFieldEdgcmpbMask)|(uint16(value)<<RegisterSm3captcompbFieldEdgcmpbShift))
}

const (
	RegisterSm3captcompbFieldEdgcntbShift = 8
	RegisterSm3captcompbFieldEdgcntbMask  = 0xff00
)

// GetEdgcntb Edge Counter B
func (r *RegisterSm3captcompbType) GetEdgcntb() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3captcompbFieldEdgcntbMask) >> RegisterSm3captcompbFieldEdgcntbShift)
}

// RegisterSm3captctrlxType Capture Control X Register
type RegisterSm3captctrlxType uint16

func (r *RegisterSm3captctrlxType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3captctrlxType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3captctrlxType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3captctrlxType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3captctrlxType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSm3captctrlxFieldArmxEnumType bool

const (
	// RegisterSm3captctrlxFieldArmxEnumArmx_0 Input capture operation is disabled.
	RegisterSm3captctrlxFieldArmxEnumArmx_0 RegisterSm3captctrlxFieldArmxEnumType = false

	// RegisterSm3captctrlxFieldArmxEnumArmx_1 Input capture operation as specified by CAPTCTRLX[EDGXx] is enabled.
	RegisterSm3captctrlxFieldArmxEnumArmx_1 RegisterSm3captctrlxFieldArmxEnumType = true

	RegisterSm3captctrlxFieldArmxShift = 0
	RegisterSm3captctrlxFieldArmxMask  = 0x1
)

// GetArmx Arm X
func (r *RegisterSm3captctrlxType) GetArmx() RegisterSm3captctrlxFieldArmxEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3captctrlxFieldArmxMask) != 0
}

// SetArmx Arm X
func (r *RegisterSm3captctrlxType) SetArmx(value RegisterSm3captctrlxFieldArmxEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3captctrlxFieldArmxMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3captctrlxFieldArmxMask)
	}
}

type RegisterSm3captctrlxFieldOneshotxEnumType bool

const (
	// RegisterSm3captctrlxFieldOneshotxEnumOneshotx_0 Free running mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after the ARMX bit is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and capture circuit 0 is re-armed. The process continues indefinitely.If only one of the capture circuits is enabled, then captures continue indefinitely on the enabled capture circuit.
	RegisterSm3captctrlxFieldOneshotxEnumOneshotx_0 RegisterSm3captctrlxFieldOneshotxEnumType = false

	// RegisterSm3captctrlxFieldOneshotxEnumOneshotx_1 One shot mode is selected. If both capture circuits are enabled, then capture circuit 0 is armed first after the ARMX bit is set. Once a capture occurs, capture circuit 0 is disarmed and capture circuit 1 is armed. After capture circuit 1 performs a capture, it is disarmed and the ARMX bit is cleared. No further captures will be performed until the ARMX bit is set again.If only one of the capture circuits is enabled, then a single capture will occur on the enabled capture circuit and the ARMX bit is then cleared.
	RegisterSm3captctrlxFieldOneshotxEnumOneshotx_1 RegisterSm3captctrlxFieldOneshotxEnumType = true

	RegisterSm3captctrlxFieldOneshotxShift = 1
	RegisterSm3captctrlxFieldOneshotxMask  = 0x2
)

// GetOneshotx One Shot Mode Aux
func (r *RegisterSm3captctrlxType) GetOneshotx() RegisterSm3captctrlxFieldOneshotxEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3captctrlxFieldOneshotxMask) != 0
}

// SetOneshotx One Shot Mode Aux
func (r *RegisterSm3captctrlxType) SetOneshotx(value RegisterSm3captctrlxFieldOneshotxEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3captctrlxFieldOneshotxMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3captctrlxFieldOneshotxMask)
	}
}

type RegisterSm3captctrlxFieldEdgx0EnumType uint8

const (
	// RegisterSm3captctrlxFieldEdgx0EnumEdgx0_0 Disabled
	RegisterSm3captctrlxFieldEdgx0EnumEdgx0_0 RegisterSm3captctrlxFieldEdgx0EnumType = 0x0

	// RegisterSm3captctrlxFieldEdgx0EnumEdgx0_1 Capture falling edges
	RegisterSm3captctrlxFieldEdgx0EnumEdgx0_1 RegisterSm3captctrlxFieldEdgx0EnumType = 0x1

	// RegisterSm3captctrlxFieldEdgx0EnumEdgx0_2 Capture rising edges
	RegisterSm3captctrlxFieldEdgx0EnumEdgx0_2 RegisterSm3captctrlxFieldEdgx0EnumType = 0x2

	// RegisterSm3captctrlxFieldEdgx0EnumEdgx0_3 Capture any edge
	RegisterSm3captctrlxFieldEdgx0EnumEdgx0_3 RegisterSm3captctrlxFieldEdgx0EnumType = 0x3

	RegisterSm3captctrlxFieldEdgx0Shift = 2
	RegisterSm3captctrlxFieldEdgx0Mask  = 0xc
)

// GetEdgx0 Edge X 0
func (r *RegisterSm3captctrlxType) GetEdgx0() RegisterSm3captctrlxFieldEdgx0EnumType {
	return RegisterSm3captctrlxFieldEdgx0EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm3captctrlxFieldEdgx0Mask) >> RegisterSm3captctrlxFieldEdgx0Shift)
}

// SetEdgx0 Edge X 0
func (r *RegisterSm3captctrlxType) SetEdgx0(value RegisterSm3captctrlxFieldEdgx0EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3captctrlxFieldEdgx0Mask)|(uint16(value)<<RegisterSm3captctrlxFieldEdgx0Shift))
}

type RegisterSm3captctrlxFieldEdgx1EnumType uint8

const (
	// RegisterSm3captctrlxFieldEdgx1EnumEdgx1_0 Disabled
	RegisterSm3captctrlxFieldEdgx1EnumEdgx1_0 RegisterSm3captctrlxFieldEdgx1EnumType = 0x0

	// RegisterSm3captctrlxFieldEdgx1EnumEdgx1_1 Capture falling edges
	RegisterSm3captctrlxFieldEdgx1EnumEdgx1_1 RegisterSm3captctrlxFieldEdgx1EnumType = 0x1

	// RegisterSm3captctrlxFieldEdgx1EnumEdgx1_2 Capture rising edges
	RegisterSm3captctrlxFieldEdgx1EnumEdgx1_2 RegisterSm3captctrlxFieldEdgx1EnumType = 0x2

	// RegisterSm3captctrlxFieldEdgx1EnumEdgx1_3 Capture any edge
	RegisterSm3captctrlxFieldEdgx1EnumEdgx1_3 RegisterSm3captctrlxFieldEdgx1EnumType = 0x3

	RegisterSm3captctrlxFieldEdgx1Shift = 4
	RegisterSm3captctrlxFieldEdgx1Mask  = 0x30
)

// GetEdgx1 Edge X 1
func (r *RegisterSm3captctrlxType) GetEdgx1() RegisterSm3captctrlxFieldEdgx1EnumType {
	return RegisterSm3captctrlxFieldEdgx1EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterSm3captctrlxFieldEdgx1Mask) >> RegisterSm3captctrlxFieldEdgx1Shift)
}

// SetEdgx1 Edge X 1
func (r *RegisterSm3captctrlxType) SetEdgx1(value RegisterSm3captctrlxFieldEdgx1EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3captctrlxFieldEdgx1Mask)|(uint16(value)<<RegisterSm3captctrlxFieldEdgx1Shift))
}

type RegisterSm3captctrlxFieldInp_selxEnumType bool

const (
	// RegisterSm3captctrlxFieldInpselxEnumInp_selx_0 Raw PWM_X input signal selected as source.
	RegisterSm3captctrlxFieldInpselxEnumInp_selx_0 RegisterSm3captctrlxFieldInp_selxEnumType = false

	// RegisterSm3captctrlxFieldInpselxEnumInp_selx_1 Output of edge counter/compare selected as source. Note that when this bitfield is set to 1, the internal edge counter is enabled and the rising and/or falling edges specified by the CAPTCTRLX[EDGX0] and CAPTCTRLX[EDGX1] fields are ignored. The software must still place a value other than 00 in either or both of the CAPTCTLRX[EDGX0] and/or CAPTCTRLX[EDGX1] fields in order to enable one or both of the capture registers.
	RegisterSm3captctrlxFieldInpselxEnumInp_selx_1 RegisterSm3captctrlxFieldInp_selxEnumType = true

	RegisterSm3captctrlxFieldInpselxShift = 6
	RegisterSm3captctrlxFieldInpselxMask  = 0x40
)

// GetInpselx Input Select X
func (r *RegisterSm3captctrlxType) GetInpselx() RegisterSm3captctrlxFieldInp_selxEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3captctrlxFieldInpselxMask) != 0
}

// SetInpselx Input Select X
func (r *RegisterSm3captctrlxType) SetInpselx(value RegisterSm3captctrlxFieldInp_selxEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3captctrlxFieldInpselxMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3captctrlxFieldInpselxMask)
	}
}

type RegisterSm3captctrlxFieldEdgcntx_enEnumType bool

const (
	// RegisterSm3captctrlxFieldEdgcntxenEnumEdgcntx_en_0 Edge counter disabled and held in reset
	RegisterSm3captctrlxFieldEdgcntxenEnumEdgcntx_en_0 RegisterSm3captctrlxFieldEdgcntx_enEnumType = false

	// RegisterSm3captctrlxFieldEdgcntxenEnumEdgcntx_en_1 Edge counter enabled
	RegisterSm3captctrlxFieldEdgcntxenEnumEdgcntx_en_1 RegisterSm3captctrlxFieldEdgcntx_enEnumType = true

	RegisterSm3captctrlxFieldEdgcntxenShift = 7
	RegisterSm3captctrlxFieldEdgcntxenMask  = 0x80
)

// GetEdgcntxen Edge Counter X Enable
func (r *RegisterSm3captctrlxType) GetEdgcntxen() RegisterSm3captctrlxFieldEdgcntx_enEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSm3captctrlxFieldEdgcntxenMask) != 0
}

// SetEdgcntxen Edge Counter X Enable
func (r *RegisterSm3captctrlxType) SetEdgcntxen(value RegisterSm3captctrlxFieldEdgcntx_enEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSm3captctrlxFieldEdgcntxenMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSm3captctrlxFieldEdgcntxenMask)
	}
}

const (
	RegisterSm3captctrlxFieldCfxwmShift = 8
	RegisterSm3captctrlxFieldCfxwmMask  = 0x300
)

// GetCfxwm Capture X FIFOs Water Mark
func (r *RegisterSm3captctrlxType) GetCfxwm() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3captctrlxFieldCfxwmMask) >> RegisterSm3captctrlxFieldCfxwmShift)
}

// SetCfxwm Capture X FIFOs Water Mark
func (r *RegisterSm3captctrlxType) SetCfxwm(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3captctrlxFieldCfxwmMask)|(uint16(value)<<RegisterSm3captctrlxFieldCfxwmShift))
}

const (
	RegisterSm3captctrlxFieldCx0cntShift = 10
	RegisterSm3captctrlxFieldCx0cntMask  = 0x1c00
)

// GetCx0cnt Capture X0 FIFO Word Count
func (r *RegisterSm3captctrlxType) GetCx0cnt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3captctrlxFieldCx0cntMask) >> RegisterSm3captctrlxFieldCx0cntShift)
}

const (
	RegisterSm3captctrlxFieldCx1cntShift = 13
	RegisterSm3captctrlxFieldCx1cntMask  = 0xe000
)

// GetCx1cnt Capture X1 FIFO Word Count
func (r *RegisterSm3captctrlxType) GetCx1cnt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3captctrlxFieldCx1cntMask) >> RegisterSm3captctrlxFieldCx1cntShift)
}

// RegisterSm3captcompxType Capture Compare X Register
type RegisterSm3captcompxType uint16

func (r *RegisterSm3captcompxType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3captcompxType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3captcompxType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3captcompxType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3captcompxType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3captcompxFieldEdgcmpxShift = 0
	RegisterSm3captcompxFieldEdgcmpxMask  = 0xff
)

// GetEdgcmpx Edge Compare X
func (r *RegisterSm3captcompxType) GetEdgcmpx() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3captcompxFieldEdgcmpxMask) >> RegisterSm3captcompxFieldEdgcmpxShift)
}

// SetEdgcmpx Edge Compare X
func (r *RegisterSm3captcompxType) SetEdgcmpx(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterSm3captcompxFieldEdgcmpxMask)|(uint16(value)<<RegisterSm3captcompxFieldEdgcmpxShift))
}

const (
	RegisterSm3captcompxFieldEdgcntxShift = 8
	RegisterSm3captcompxFieldEdgcntxMask  = 0xff00
)

// GetEdgcntx Edge Counter X
func (r *RegisterSm3captcompxType) GetEdgcntx() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3captcompxFieldEdgcntxMask) >> RegisterSm3captcompxFieldEdgcntxShift)
}

// RegisterSm3cval0Type Capture Value 0 Register
type RegisterSm3cval0Type uint16

func (r *RegisterSm3cval0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3cval0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3cval0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3cval0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3cval0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3cval0FieldCaptval0Shift = 0
	RegisterSm3cval0FieldCaptval0Mask  = 0xffff
)

// GetCaptval0 CAPTVAL0
func (r *RegisterSm3cval0Type) GetCaptval0() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm3cval0FieldCaptval0Mask) >> RegisterSm3cval0FieldCaptval0Shift)
}

// RegisterSm3cval0cycType Capture Value 0 Cycle Register
type RegisterSm3cval0cycType uint16

func (r *RegisterSm3cval0cycType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3cval0cycType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3cval0cycType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3cval0cycType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3cval0cycType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3cval0cycFieldCval0cycShift = 0
	RegisterSm3cval0cycFieldCval0cycMask  = 0xf
)

// GetCval0cyc CVAL0CYC
func (r *RegisterSm3cval0cycType) GetCval0cyc() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3cval0cycFieldCval0cycMask) >> RegisterSm3cval0cycFieldCval0cycShift)
}

// RegisterSm3cval1Type Capture Value 1 Register
type RegisterSm3cval1Type uint16

func (r *RegisterSm3cval1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3cval1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3cval1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3cval1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3cval1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3cval1FieldCaptval1Shift = 0
	RegisterSm3cval1FieldCaptval1Mask  = 0xffff
)

// GetCaptval1 CAPTVAL1
func (r *RegisterSm3cval1Type) GetCaptval1() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm3cval1FieldCaptval1Mask) >> RegisterSm3cval1FieldCaptval1Shift)
}

// RegisterSm3cval1cycType Capture Value 1 Cycle Register
type RegisterSm3cval1cycType uint16

func (r *RegisterSm3cval1cycType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3cval1cycType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3cval1cycType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3cval1cycType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3cval1cycType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3cval1cycFieldCval1cycShift = 0
	RegisterSm3cval1cycFieldCval1cycMask  = 0xf
)

// GetCval1cyc CVAL1CYC
func (r *RegisterSm3cval1cycType) GetCval1cyc() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3cval1cycFieldCval1cycMask) >> RegisterSm3cval1cycFieldCval1cycShift)
}

// RegisterSm3cval2Type Capture Value 2 Register
type RegisterSm3cval2Type uint16

func (r *RegisterSm3cval2Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3cval2Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3cval2Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3cval2Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3cval2Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3cval2FieldCaptval2Shift = 0
	RegisterSm3cval2FieldCaptval2Mask  = 0xffff
)

// GetCaptval2 CAPTVAL2
func (r *RegisterSm3cval2Type) GetCaptval2() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm3cval2FieldCaptval2Mask) >> RegisterSm3cval2FieldCaptval2Shift)
}

// RegisterSm3cval2cycType Capture Value 2 Cycle Register
type RegisterSm3cval2cycType uint16

func (r *RegisterSm3cval2cycType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3cval2cycType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3cval2cycType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3cval2cycType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3cval2cycType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3cval2cycFieldCval2cycShift = 0
	RegisterSm3cval2cycFieldCval2cycMask  = 0xf
)

// GetCval2cyc CVAL2CYC
func (r *RegisterSm3cval2cycType) GetCval2cyc() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3cval2cycFieldCval2cycMask) >> RegisterSm3cval2cycFieldCval2cycShift)
}

// RegisterSm3cval3Type Capture Value 3 Register
type RegisterSm3cval3Type uint16

func (r *RegisterSm3cval3Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3cval3Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3cval3Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3cval3Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3cval3Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3cval3FieldCaptval3Shift = 0
	RegisterSm3cval3FieldCaptval3Mask  = 0xffff
)

// GetCaptval3 CAPTVAL3
func (r *RegisterSm3cval3Type) GetCaptval3() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm3cval3FieldCaptval3Mask) >> RegisterSm3cval3FieldCaptval3Shift)
}

// RegisterSm3cval3cycType Capture Value 3 Cycle Register
type RegisterSm3cval3cycType uint16

func (r *RegisterSm3cval3cycType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3cval3cycType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3cval3cycType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3cval3cycType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3cval3cycType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3cval3cycFieldCval3cycShift = 0
	RegisterSm3cval3cycFieldCval3cycMask  = 0xf
)

// GetCval3cyc CVAL3CYC
func (r *RegisterSm3cval3cycType) GetCval3cyc() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3cval3cycFieldCval3cycMask) >> RegisterSm3cval3cycFieldCval3cycShift)
}

// RegisterSm3cval4Type Capture Value 4 Register
type RegisterSm3cval4Type uint16

func (r *RegisterSm3cval4Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3cval4Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3cval4Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3cval4Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3cval4Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3cval4FieldCaptval4Shift = 0
	RegisterSm3cval4FieldCaptval4Mask  = 0xffff
)

// GetCaptval4 CAPTVAL4
func (r *RegisterSm3cval4Type) GetCaptval4() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm3cval4FieldCaptval4Mask) >> RegisterSm3cval4FieldCaptval4Shift)
}

// RegisterSm3cval4cycType Capture Value 4 Cycle Register
type RegisterSm3cval4cycType uint16

func (r *RegisterSm3cval4cycType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3cval4cycType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3cval4cycType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3cval4cycType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3cval4cycType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3cval4cycFieldCval4cycShift = 0
	RegisterSm3cval4cycFieldCval4cycMask  = 0xf
)

// GetCval4cyc CVAL4CYC
func (r *RegisterSm3cval4cycType) GetCval4cyc() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3cval4cycFieldCval4cycMask) >> RegisterSm3cval4cycFieldCval4cycShift)
}

// RegisterSm3cval5Type Capture Value 5 Register
type RegisterSm3cval5Type uint16

func (r *RegisterSm3cval5Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3cval5Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3cval5Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3cval5Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3cval5Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3cval5FieldCaptval5Shift = 0
	RegisterSm3cval5FieldCaptval5Mask  = 0xffff
)

// GetCaptval5 CAPTVAL5
func (r *RegisterSm3cval5Type) GetCaptval5() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterSm3cval5FieldCaptval5Mask) >> RegisterSm3cval5FieldCaptval5Shift)
}

// RegisterSm3cval5cycType Capture Value 5 Cycle Register
type RegisterSm3cval5cycType uint16

func (r *RegisterSm3cval5cycType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSm3cval5cycType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSm3cval5cycType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSm3cval5cycType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSm3cval5cycType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterSm3cval5cycFieldCval5cycShift = 0
	RegisterSm3cval5cycFieldCval5cycMask  = 0xf
)

// GetCval5cyc CVAL5CYC
func (r *RegisterSm3cval5cycType) GetCval5cyc() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterSm3cval5cycFieldCval5cycMask) >> RegisterSm3cval5cycFieldCval5cycShift)
}

// RegisterOutenType Output Enable Register
type RegisterOutenType uint16

func (r *RegisterOutenType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterOutenType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterOutenType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterOutenType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterOutenType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterOutenFieldPwmx_enEnumType uint8

const (
	// RegisterOutenFieldPwmxenEnumPwmx_en_0 PWM_X output disabled.
	RegisterOutenFieldPwmxenEnumPwmx_en_0 RegisterOutenFieldPwmx_enEnumType = 0x0

	// RegisterOutenFieldPwmxenEnumPwmx_en_1 PWM_X output enabled.
	RegisterOutenFieldPwmxenEnumPwmx_en_1 RegisterOutenFieldPwmx_enEnumType = 0x1

	RegisterOutenFieldPwmxenShift = 0
	RegisterOutenFieldPwmxenMask  = 0xf
)

// GetPwmxen PWM_X Output Enables
func (r *RegisterOutenType) GetPwmxen() RegisterOutenFieldPwmx_enEnumType {
	return RegisterOutenFieldPwmx_enEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterOutenFieldPwmxenMask) >> RegisterOutenFieldPwmxenShift)
}

// SetPwmxen PWM_X Output Enables
func (r *RegisterOutenType) SetPwmxen(value RegisterOutenFieldPwmx_enEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterOutenFieldPwmxenMask)|(uint16(value)<<RegisterOutenFieldPwmxenShift))
}

type RegisterOutenFieldPwmb_enEnumType uint8

const (
	// RegisterOutenFieldPwmbenEnumPwmb_en_0 PWM_B output disabled.
	RegisterOutenFieldPwmbenEnumPwmb_en_0 RegisterOutenFieldPwmb_enEnumType = 0x0

	// RegisterOutenFieldPwmbenEnumPwmb_en_1 PWM_B output enabled.
	RegisterOutenFieldPwmbenEnumPwmb_en_1 RegisterOutenFieldPwmb_enEnumType = 0x1

	RegisterOutenFieldPwmbenShift = 4
	RegisterOutenFieldPwmbenMask  = 0xf0
)

// GetPwmben PWM_B Output Enables
func (r *RegisterOutenType) GetPwmben() RegisterOutenFieldPwmb_enEnumType {
	return RegisterOutenFieldPwmb_enEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterOutenFieldPwmbenMask) >> RegisterOutenFieldPwmbenShift)
}

// SetPwmben PWM_B Output Enables
func (r *RegisterOutenType) SetPwmben(value RegisterOutenFieldPwmb_enEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterOutenFieldPwmbenMask)|(uint16(value)<<RegisterOutenFieldPwmbenShift))
}

type RegisterOutenFieldPwma_enEnumType uint8

const (
	// RegisterOutenFieldPwmaenEnumPwma_en_0 PWM_A output disabled.
	RegisterOutenFieldPwmaenEnumPwma_en_0 RegisterOutenFieldPwma_enEnumType = 0x0

	// RegisterOutenFieldPwmaenEnumPwma_en_1 PWM_A output enabled.
	RegisterOutenFieldPwmaenEnumPwma_en_1 RegisterOutenFieldPwma_enEnumType = 0x1

	RegisterOutenFieldPwmaenShift = 8
	RegisterOutenFieldPwmaenMask  = 0xf00
)

// GetPwmaen PWM_A Output Enables
func (r *RegisterOutenType) GetPwmaen() RegisterOutenFieldPwma_enEnumType {
	return RegisterOutenFieldPwma_enEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterOutenFieldPwmaenMask) >> RegisterOutenFieldPwmaenShift)
}

// SetPwmaen PWM_A Output Enables
func (r *RegisterOutenType) SetPwmaen(value RegisterOutenFieldPwma_enEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterOutenFieldPwmaenMask)|(uint16(value)<<RegisterOutenFieldPwmaenShift))
}

// RegisterMaskType Mask Register
type RegisterMaskType uint16

func (r *RegisterMaskType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterMaskType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterMaskType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterMaskType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterMaskType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterMaskFieldMaskxEnumType uint8

const (
	// RegisterMaskFieldMaskxEnumMaskx_0 PWM_X output normal.
	RegisterMaskFieldMaskxEnumMaskx_0 RegisterMaskFieldMaskxEnumType = 0x0

	// RegisterMaskFieldMaskxEnumMaskx_1 PWM_X output masked.
	RegisterMaskFieldMaskxEnumMaskx_1 RegisterMaskFieldMaskxEnumType = 0x1

	RegisterMaskFieldMaskxShift = 0
	RegisterMaskFieldMaskxMask  = 0xf
)

// GetMaskx PWM_X Masks
func (r *RegisterMaskType) GetMaskx() RegisterMaskFieldMaskxEnumType {
	return RegisterMaskFieldMaskxEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterMaskFieldMaskxMask) >> RegisterMaskFieldMaskxShift)
}

// SetMaskx PWM_X Masks
func (r *RegisterMaskType) SetMaskx(value RegisterMaskFieldMaskxEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterMaskFieldMaskxMask)|(uint16(value)<<RegisterMaskFieldMaskxShift))
}

type RegisterMaskFieldMaskbEnumType uint8

const (
	// RegisterMaskFieldMaskbEnumMaskb_0 PWM_B output normal.
	RegisterMaskFieldMaskbEnumMaskb_0 RegisterMaskFieldMaskbEnumType = 0x0

	// RegisterMaskFieldMaskbEnumMaskb_1 PWM_B output masked.
	RegisterMaskFieldMaskbEnumMaskb_1 RegisterMaskFieldMaskbEnumType = 0x1

	RegisterMaskFieldMaskbShift = 4
	RegisterMaskFieldMaskbMask  = 0xf0
)

// GetMaskb PWM_B Masks
func (r *RegisterMaskType) GetMaskb() RegisterMaskFieldMaskbEnumType {
	return RegisterMaskFieldMaskbEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterMaskFieldMaskbMask) >> RegisterMaskFieldMaskbShift)
}

// SetMaskb PWM_B Masks
func (r *RegisterMaskType) SetMaskb(value RegisterMaskFieldMaskbEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterMaskFieldMaskbMask)|(uint16(value)<<RegisterMaskFieldMaskbShift))
}

type RegisterMaskFieldMaskaEnumType uint8

const (
	// RegisterMaskFieldMaskaEnumMaska_0 PWM_A output normal.
	RegisterMaskFieldMaskaEnumMaska_0 RegisterMaskFieldMaskaEnumType = 0x0

	// RegisterMaskFieldMaskaEnumMaska_1 PWM_A output masked.
	RegisterMaskFieldMaskaEnumMaska_1 RegisterMaskFieldMaskaEnumType = 0x1

	RegisterMaskFieldMaskaShift = 8
	RegisterMaskFieldMaskaMask  = 0xf00
)

// GetMaska PWM_A Masks
func (r *RegisterMaskType) GetMaska() RegisterMaskFieldMaskaEnumType {
	return RegisterMaskFieldMaskaEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterMaskFieldMaskaMask) >> RegisterMaskFieldMaskaShift)
}

// SetMaska PWM_A Masks
func (r *RegisterMaskType) SetMaska(value RegisterMaskFieldMaskaEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterMaskFieldMaskaMask)|(uint16(value)<<RegisterMaskFieldMaskaShift))
}

type RegisterMaskFieldUpdate_maskEnumType uint8

const (
	// RegisterMaskFieldUpdatemaskEnumUpdate_mask_0 Normal operation. MASK* bits within the corresponding submodule are not updated until a FORCE_OUT event occurs within the submodule.
	RegisterMaskFieldUpdatemaskEnumUpdate_mask_0 RegisterMaskFieldUpdate_maskEnumType = 0x0

	// RegisterMaskFieldUpdatemaskEnumUpdate_mask_1 Immediate operation. MASK* bits within the corresponding submodule are updated on the following clock edge after setting this bit.
	RegisterMaskFieldUpdatemaskEnumUpdate_mask_1 RegisterMaskFieldUpdate_maskEnumType = 0x1

	RegisterMaskFieldUpdatemaskShift = 12
	RegisterMaskFieldUpdatemaskMask  = 0xf000
)

// SetUpdatemask Update Mask Bits Immediately
func (r *RegisterMaskType) SetUpdatemask(value RegisterMaskFieldUpdate_maskEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterMaskFieldUpdatemaskMask)|(uint16(value)<<RegisterMaskFieldUpdatemaskShift))
}

// RegisterSwcoutType Software Controlled Output Register
type RegisterSwcoutType uint16

func (r *RegisterSwcoutType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterSwcoutType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterSwcoutType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterSwcoutType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterSwcoutType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterSwcoutFieldSm0out45EnumType bool

const (
	// RegisterSwcoutFieldSm0out45EnumSm0out45_0 A logic 0 is supplied to the deadtime generator of submodule 0 instead of PWM45.
	RegisterSwcoutFieldSm0out45EnumSm0out45_0 RegisterSwcoutFieldSm0out45EnumType = false

	// RegisterSwcoutFieldSm0out45EnumSm0out45_1 A logic 1 is supplied to the deadtime generator of submodule 0 instead of PWM45.
	RegisterSwcoutFieldSm0out45EnumSm0out45_1 RegisterSwcoutFieldSm0out45EnumType = true

	RegisterSwcoutFieldSm0out45Shift = 0
	RegisterSwcoutFieldSm0out45Mask  = 0x1
)

// GetSm0out45 Submodule 0 Software Controlled Output 45
func (r *RegisterSwcoutType) GetSm0out45() RegisterSwcoutFieldSm0out45EnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSwcoutFieldSm0out45Mask) != 0
}

// SetSm0out45 Submodule 0 Software Controlled Output 45
func (r *RegisterSwcoutType) SetSm0out45(value RegisterSwcoutFieldSm0out45EnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSwcoutFieldSm0out45Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSwcoutFieldSm0out45Mask)
	}
}

type RegisterSwcoutFieldSm0out23EnumType bool

const (
	// RegisterSwcoutFieldSm0out23EnumSm0out23_0 A logic 0 is supplied to the deadtime generator of submodule 0 instead of PWM23.
	RegisterSwcoutFieldSm0out23EnumSm0out23_0 RegisterSwcoutFieldSm0out23EnumType = false

	// RegisterSwcoutFieldSm0out23EnumSm0out23_1 A logic 1 is supplied to the deadtime generator of submodule 0 instead of PWM23.
	RegisterSwcoutFieldSm0out23EnumSm0out23_1 RegisterSwcoutFieldSm0out23EnumType = true

	RegisterSwcoutFieldSm0out23Shift = 1
	RegisterSwcoutFieldSm0out23Mask  = 0x2
)

// GetSm0out23 Submodule 0 Software Controlled Output 23
func (r *RegisterSwcoutType) GetSm0out23() RegisterSwcoutFieldSm0out23EnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSwcoutFieldSm0out23Mask) != 0
}

// SetSm0out23 Submodule 0 Software Controlled Output 23
func (r *RegisterSwcoutType) SetSm0out23(value RegisterSwcoutFieldSm0out23EnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSwcoutFieldSm0out23Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSwcoutFieldSm0out23Mask)
	}
}

type RegisterSwcoutFieldSm1out45EnumType bool

const (
	// RegisterSwcoutFieldSm1out45EnumSm1out45_0 A logic 0 is supplied to the deadtime generator of submodule 1 instead of PWM45.
	RegisterSwcoutFieldSm1out45EnumSm1out45_0 RegisterSwcoutFieldSm1out45EnumType = false

	// RegisterSwcoutFieldSm1out45EnumSm1out45_1 A logic 1 is supplied to the deadtime generator of submodule 1 instead of PWM45.
	RegisterSwcoutFieldSm1out45EnumSm1out45_1 RegisterSwcoutFieldSm1out45EnumType = true

	RegisterSwcoutFieldSm1out45Shift = 2
	RegisterSwcoutFieldSm1out45Mask  = 0x4
)

// GetSm1out45 Submodule 1 Software Controlled Output 45
func (r *RegisterSwcoutType) GetSm1out45() RegisterSwcoutFieldSm1out45EnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSwcoutFieldSm1out45Mask) != 0
}

// SetSm1out45 Submodule 1 Software Controlled Output 45
func (r *RegisterSwcoutType) SetSm1out45(value RegisterSwcoutFieldSm1out45EnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSwcoutFieldSm1out45Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSwcoutFieldSm1out45Mask)
	}
}

type RegisterSwcoutFieldSm1out23EnumType bool

const (
	// RegisterSwcoutFieldSm1out23EnumSm1out23_0 A logic 0 is supplied to the deadtime generator of submodule 1 instead of PWM23.
	RegisterSwcoutFieldSm1out23EnumSm1out23_0 RegisterSwcoutFieldSm1out23EnumType = false

	// RegisterSwcoutFieldSm1out23EnumSm1out23_1 A logic 1 is supplied to the deadtime generator of submodule 1 instead of PWM23.
	RegisterSwcoutFieldSm1out23EnumSm1out23_1 RegisterSwcoutFieldSm1out23EnumType = true

	RegisterSwcoutFieldSm1out23Shift = 3
	RegisterSwcoutFieldSm1out23Mask  = 0x8
)

// GetSm1out23 Submodule 1 Software Controlled Output 23
func (r *RegisterSwcoutType) GetSm1out23() RegisterSwcoutFieldSm1out23EnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSwcoutFieldSm1out23Mask) != 0
}

// SetSm1out23 Submodule 1 Software Controlled Output 23
func (r *RegisterSwcoutType) SetSm1out23(value RegisterSwcoutFieldSm1out23EnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSwcoutFieldSm1out23Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSwcoutFieldSm1out23Mask)
	}
}

type RegisterSwcoutFieldSm2out45EnumType bool

const (
	// RegisterSwcoutFieldSm2out45EnumSm2out45_0 A logic 0 is supplied to the deadtime generator of submodule 2 instead of PWM45.
	RegisterSwcoutFieldSm2out45EnumSm2out45_0 RegisterSwcoutFieldSm2out45EnumType = false

	// RegisterSwcoutFieldSm2out45EnumSm2out45_1 A logic 1 is supplied to the deadtime generator of submodule 2 instead of PWM45.
	RegisterSwcoutFieldSm2out45EnumSm2out45_1 RegisterSwcoutFieldSm2out45EnumType = true

	RegisterSwcoutFieldSm2out45Shift = 4
	RegisterSwcoutFieldSm2out45Mask  = 0x10
)

// GetSm2out45 Submodule 2 Software Controlled Output 45
func (r *RegisterSwcoutType) GetSm2out45() RegisterSwcoutFieldSm2out45EnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSwcoutFieldSm2out45Mask) != 0
}

// SetSm2out45 Submodule 2 Software Controlled Output 45
func (r *RegisterSwcoutType) SetSm2out45(value RegisterSwcoutFieldSm2out45EnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSwcoutFieldSm2out45Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSwcoutFieldSm2out45Mask)
	}
}

type RegisterSwcoutFieldSm2out23EnumType bool

const (
	// RegisterSwcoutFieldSm2out23EnumSm2out23_0 A logic 0 is supplied to the deadtime generator of submodule 2 instead of PWM23.
	RegisterSwcoutFieldSm2out23EnumSm2out23_0 RegisterSwcoutFieldSm2out23EnumType = false

	// RegisterSwcoutFieldSm2out23EnumSm2out23_1 A logic 1 is supplied to the deadtime generator of submodule 2 instead of PWM23.
	RegisterSwcoutFieldSm2out23EnumSm2out23_1 RegisterSwcoutFieldSm2out23EnumType = true

	RegisterSwcoutFieldSm2out23Shift = 5
	RegisterSwcoutFieldSm2out23Mask  = 0x20
)

// GetSm2out23 Submodule 2 Software Controlled Output 23
func (r *RegisterSwcoutType) GetSm2out23() RegisterSwcoutFieldSm2out23EnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSwcoutFieldSm2out23Mask) != 0
}

// SetSm2out23 Submodule 2 Software Controlled Output 23
func (r *RegisterSwcoutType) SetSm2out23(value RegisterSwcoutFieldSm2out23EnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSwcoutFieldSm2out23Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSwcoutFieldSm2out23Mask)
	}
}

type RegisterSwcoutFieldSm3out45EnumType bool

const (
	// RegisterSwcoutFieldSm3out45EnumSm3out45_0 A logic 0 is supplied to the deadtime generator of submodule 3 instead of PWM45.
	RegisterSwcoutFieldSm3out45EnumSm3out45_0 RegisterSwcoutFieldSm3out45EnumType = false

	// RegisterSwcoutFieldSm3out45EnumSm3out45_1 A logic 1 is supplied to the deadtime generator of submodule 3 instead of PWM45.
	RegisterSwcoutFieldSm3out45EnumSm3out45_1 RegisterSwcoutFieldSm3out45EnumType = true

	RegisterSwcoutFieldSm3out45Shift = 6
	RegisterSwcoutFieldSm3out45Mask  = 0x40
)

// GetSm3out45 Submodule 3 Software Controlled Output 45
func (r *RegisterSwcoutType) GetSm3out45() RegisterSwcoutFieldSm3out45EnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSwcoutFieldSm3out45Mask) != 0
}

// SetSm3out45 Submodule 3 Software Controlled Output 45
func (r *RegisterSwcoutType) SetSm3out45(value RegisterSwcoutFieldSm3out45EnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSwcoutFieldSm3out45Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSwcoutFieldSm3out45Mask)
	}
}

type RegisterSwcoutFieldSm3out23EnumType bool

const (
	// RegisterSwcoutFieldSm3out23EnumSm3out23_0 A logic 0 is supplied to the deadtime generator of submodule 3 instead of PWM23.
	RegisterSwcoutFieldSm3out23EnumSm3out23_0 RegisterSwcoutFieldSm3out23EnumType = false

	// RegisterSwcoutFieldSm3out23EnumSm3out23_1 A logic 1 is supplied to the deadtime generator of submodule 3 instead of PWM23.
	RegisterSwcoutFieldSm3out23EnumSm3out23_1 RegisterSwcoutFieldSm3out23EnumType = true

	RegisterSwcoutFieldSm3out23Shift = 7
	RegisterSwcoutFieldSm3out23Mask  = 0x80
)

// GetSm3out23 Submodule 3 Software Controlled Output 23
func (r *RegisterSwcoutType) GetSm3out23() RegisterSwcoutFieldSm3out23EnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterSwcoutFieldSm3out23Mask) != 0
}

// SetSm3out23 Submodule 3 Software Controlled Output 23
func (r *RegisterSwcoutType) SetSm3out23(value RegisterSwcoutFieldSm3out23EnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterSwcoutFieldSm3out23Mask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterSwcoutFieldSm3out23Mask)
	}
}

// RegisterDtsrcselType PWM Source Select Register
type RegisterDtsrcselType uint16

func (r *RegisterDtsrcselType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterDtsrcselType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterDtsrcselType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterDtsrcselType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterDtsrcselType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterDtsrcselFieldSm0sel45EnumType uint8

const (
	// RegisterDtsrcselFieldSm0sel45EnumSm0sel45_0 Generated SM0PWM45 signal is used by the deadtime logic.
	RegisterDtsrcselFieldSm0sel45EnumSm0sel45_0 RegisterDtsrcselFieldSm0sel45EnumType = 0x0

	// RegisterDtsrcselFieldSm0sel45EnumSm0sel45_1 Inverted generated SM0PWM45 signal is used by the deadtime logic.
	RegisterDtsrcselFieldSm0sel45EnumSm0sel45_1 RegisterDtsrcselFieldSm0sel45EnumType = 0x1

	// RegisterDtsrcselFieldSm0sel45EnumSm0sel45_2 SWCOUT[SM0OUT45] is used by the deadtime logic.
	RegisterDtsrcselFieldSm0sel45EnumSm0sel45_2 RegisterDtsrcselFieldSm0sel45EnumType = 0x2

	// RegisterDtsrcselFieldSm0sel45EnumSm0sel45_3 PWM0_EXTB signal is used by the deadtime logic.
	RegisterDtsrcselFieldSm0sel45EnumSm0sel45_3 RegisterDtsrcselFieldSm0sel45EnumType = 0x3

	RegisterDtsrcselFieldSm0sel45Shift = 0
	RegisterDtsrcselFieldSm0sel45Mask  = 0x3
)

// GetSm0sel45 Submodule 0 PWM45 Control Select
func (r *RegisterDtsrcselType) GetSm0sel45() RegisterDtsrcselFieldSm0sel45EnumType {
	return RegisterDtsrcselFieldSm0sel45EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterDtsrcselFieldSm0sel45Mask) >> RegisterDtsrcselFieldSm0sel45Shift)
}

// SetSm0sel45 Submodule 0 PWM45 Control Select
func (r *RegisterDtsrcselType) SetSm0sel45(value RegisterDtsrcselFieldSm0sel45EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterDtsrcselFieldSm0sel45Mask)|(uint16(value)<<RegisterDtsrcselFieldSm0sel45Shift))
}

type RegisterDtsrcselFieldSm0sel23EnumType uint8

const (
	// RegisterDtsrcselFieldSm0sel23EnumSm0sel23_0 Generated SM0PWM23 signal is used by the deadtime logic.
	RegisterDtsrcselFieldSm0sel23EnumSm0sel23_0 RegisterDtsrcselFieldSm0sel23EnumType = 0x0

	// RegisterDtsrcselFieldSm0sel23EnumSm0sel23_1 Inverted generated SM0PWM23 signal is used by the deadtime logic.
	RegisterDtsrcselFieldSm0sel23EnumSm0sel23_1 RegisterDtsrcselFieldSm0sel23EnumType = 0x1

	// RegisterDtsrcselFieldSm0sel23EnumSm0sel23_2 SWCOUT[SM0OUT23] is used by the deadtime logic.
	RegisterDtsrcselFieldSm0sel23EnumSm0sel23_2 RegisterDtsrcselFieldSm0sel23EnumType = 0x2

	// RegisterDtsrcselFieldSm0sel23EnumSm0sel23_3 PWM0_EXTA signal is used by the deadtime logic.
	RegisterDtsrcselFieldSm0sel23EnumSm0sel23_3 RegisterDtsrcselFieldSm0sel23EnumType = 0x3

	RegisterDtsrcselFieldSm0sel23Shift = 2
	RegisterDtsrcselFieldSm0sel23Mask  = 0xc
)

// GetSm0sel23 Submodule 0 PWM23 Control Select
func (r *RegisterDtsrcselType) GetSm0sel23() RegisterDtsrcselFieldSm0sel23EnumType {
	return RegisterDtsrcselFieldSm0sel23EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterDtsrcselFieldSm0sel23Mask) >> RegisterDtsrcselFieldSm0sel23Shift)
}

// SetSm0sel23 Submodule 0 PWM23 Control Select
func (r *RegisterDtsrcselType) SetSm0sel23(value RegisterDtsrcselFieldSm0sel23EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterDtsrcselFieldSm0sel23Mask)|(uint16(value)<<RegisterDtsrcselFieldSm0sel23Shift))
}

type RegisterDtsrcselFieldSm1sel45EnumType uint8

const (
	// RegisterDtsrcselFieldSm1sel45EnumSm1sel45_0 Generated SM1PWM45 signal is used by the deadtime logic.
	RegisterDtsrcselFieldSm1sel45EnumSm1sel45_0 RegisterDtsrcselFieldSm1sel45EnumType = 0x0

	// RegisterDtsrcselFieldSm1sel45EnumSm1sel45_1 Inverted generated SM1PWM45 signal is used by the deadtime logic.
	RegisterDtsrcselFieldSm1sel45EnumSm1sel45_1 RegisterDtsrcselFieldSm1sel45EnumType = 0x1

	// RegisterDtsrcselFieldSm1sel45EnumSm1sel45_2 SWCOUT[SM1OUT45] is used by the deadtime logic.
	RegisterDtsrcselFieldSm1sel45EnumSm1sel45_2 RegisterDtsrcselFieldSm1sel45EnumType = 0x2

	// RegisterDtsrcselFieldSm1sel45EnumSm1sel45_3 PWM1_EXTB signal is used by the deadtime logic.
	RegisterDtsrcselFieldSm1sel45EnumSm1sel45_3 RegisterDtsrcselFieldSm1sel45EnumType = 0x3

	RegisterDtsrcselFieldSm1sel45Shift = 4
	RegisterDtsrcselFieldSm1sel45Mask  = 0x30
)

// GetSm1sel45 Submodule 1 PWM45 Control Select
func (r *RegisterDtsrcselType) GetSm1sel45() RegisterDtsrcselFieldSm1sel45EnumType {
	return RegisterDtsrcselFieldSm1sel45EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterDtsrcselFieldSm1sel45Mask) >> RegisterDtsrcselFieldSm1sel45Shift)
}

// SetSm1sel45 Submodule 1 PWM45 Control Select
func (r *RegisterDtsrcselType) SetSm1sel45(value RegisterDtsrcselFieldSm1sel45EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterDtsrcselFieldSm1sel45Mask)|(uint16(value)<<RegisterDtsrcselFieldSm1sel45Shift))
}

type RegisterDtsrcselFieldSm1sel23EnumType uint8

const (
	// RegisterDtsrcselFieldSm1sel23EnumSm1sel23_0 Generated SM1PWM23 signal is used by the deadtime logic.
	RegisterDtsrcselFieldSm1sel23EnumSm1sel23_0 RegisterDtsrcselFieldSm1sel23EnumType = 0x0

	// RegisterDtsrcselFieldSm1sel23EnumSm1sel23_1 Inverted generated SM1PWM23 signal is used by the deadtime logic.
	RegisterDtsrcselFieldSm1sel23EnumSm1sel23_1 RegisterDtsrcselFieldSm1sel23EnumType = 0x1

	// RegisterDtsrcselFieldSm1sel23EnumSm1sel23_2 SWCOUT[SM1OUT23] is used by the deadtime logic.
	RegisterDtsrcselFieldSm1sel23EnumSm1sel23_2 RegisterDtsrcselFieldSm1sel23EnumType = 0x2

	// RegisterDtsrcselFieldSm1sel23EnumSm1sel23_3 PWM1_EXTA signal is used by the deadtime logic.
	RegisterDtsrcselFieldSm1sel23EnumSm1sel23_3 RegisterDtsrcselFieldSm1sel23EnumType = 0x3

	RegisterDtsrcselFieldSm1sel23Shift = 6
	RegisterDtsrcselFieldSm1sel23Mask  = 0xc0
)

// GetSm1sel23 Submodule 1 PWM23 Control Select
func (r *RegisterDtsrcselType) GetSm1sel23() RegisterDtsrcselFieldSm1sel23EnumType {
	return RegisterDtsrcselFieldSm1sel23EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterDtsrcselFieldSm1sel23Mask) >> RegisterDtsrcselFieldSm1sel23Shift)
}

// SetSm1sel23 Submodule 1 PWM23 Control Select
func (r *RegisterDtsrcselType) SetSm1sel23(value RegisterDtsrcselFieldSm1sel23EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterDtsrcselFieldSm1sel23Mask)|(uint16(value)<<RegisterDtsrcselFieldSm1sel23Shift))
}

type RegisterDtsrcselFieldSm2sel45EnumType uint8

const (
	// RegisterDtsrcselFieldSm2sel45EnumSm2sel45_0 Generated SM2PWM45 signal is used by the deadtime logic.
	RegisterDtsrcselFieldSm2sel45EnumSm2sel45_0 RegisterDtsrcselFieldSm2sel45EnumType = 0x0

	// RegisterDtsrcselFieldSm2sel45EnumSm2sel45_1 Inverted generated SM2PWM45 signal is used by the deadtime logic.
	RegisterDtsrcselFieldSm2sel45EnumSm2sel45_1 RegisterDtsrcselFieldSm2sel45EnumType = 0x1

	// RegisterDtsrcselFieldSm2sel45EnumSm2sel45_2 SWCOUT[SM2OUT45] is used by the deadtime logic.
	RegisterDtsrcselFieldSm2sel45EnumSm2sel45_2 RegisterDtsrcselFieldSm2sel45EnumType = 0x2

	// RegisterDtsrcselFieldSm2sel45EnumSm2sel45_3 PWM2_EXTB signal is used by the deadtime logic.
	RegisterDtsrcselFieldSm2sel45EnumSm2sel45_3 RegisterDtsrcselFieldSm2sel45EnumType = 0x3

	RegisterDtsrcselFieldSm2sel45Shift = 8
	RegisterDtsrcselFieldSm2sel45Mask  = 0x300
)

// GetSm2sel45 Submodule 2 PWM45 Control Select
func (r *RegisterDtsrcselType) GetSm2sel45() RegisterDtsrcselFieldSm2sel45EnumType {
	return RegisterDtsrcselFieldSm2sel45EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterDtsrcselFieldSm2sel45Mask) >> RegisterDtsrcselFieldSm2sel45Shift)
}

// SetSm2sel45 Submodule 2 PWM45 Control Select
func (r *RegisterDtsrcselType) SetSm2sel45(value RegisterDtsrcselFieldSm2sel45EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterDtsrcselFieldSm2sel45Mask)|(uint16(value)<<RegisterDtsrcselFieldSm2sel45Shift))
}

type RegisterDtsrcselFieldSm2sel23EnumType uint8

const (
	// RegisterDtsrcselFieldSm2sel23EnumSm2sel23_0 Generated SM2PWM23 signal is used by the deadtime logic.
	RegisterDtsrcselFieldSm2sel23EnumSm2sel23_0 RegisterDtsrcselFieldSm2sel23EnumType = 0x0

	// RegisterDtsrcselFieldSm2sel23EnumSm2sel23_1 Inverted generated SM2PWM23 signal is used by the deadtime logic.
	RegisterDtsrcselFieldSm2sel23EnumSm2sel23_1 RegisterDtsrcselFieldSm2sel23EnumType = 0x1

	// RegisterDtsrcselFieldSm2sel23EnumSm2sel23_2 SWCOUT[SM2OUT23] is used by the deadtime logic.
	RegisterDtsrcselFieldSm2sel23EnumSm2sel23_2 RegisterDtsrcselFieldSm2sel23EnumType = 0x2

	// RegisterDtsrcselFieldSm2sel23EnumSm2sel23_3 PWM2_EXTA signal is used by the deadtime logic.
	RegisterDtsrcselFieldSm2sel23EnumSm2sel23_3 RegisterDtsrcselFieldSm2sel23EnumType = 0x3

	RegisterDtsrcselFieldSm2sel23Shift = 10
	RegisterDtsrcselFieldSm2sel23Mask  = 0xc00
)

// GetSm2sel23 Submodule 2 PWM23 Control Select
func (r *RegisterDtsrcselType) GetSm2sel23() RegisterDtsrcselFieldSm2sel23EnumType {
	return RegisterDtsrcselFieldSm2sel23EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterDtsrcselFieldSm2sel23Mask) >> RegisterDtsrcselFieldSm2sel23Shift)
}

// SetSm2sel23 Submodule 2 PWM23 Control Select
func (r *RegisterDtsrcselType) SetSm2sel23(value RegisterDtsrcselFieldSm2sel23EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterDtsrcselFieldSm2sel23Mask)|(uint16(value)<<RegisterDtsrcselFieldSm2sel23Shift))
}

type RegisterDtsrcselFieldSm3sel45EnumType uint8

const (
	// RegisterDtsrcselFieldSm3sel45EnumSm3sel45_0 Generated SM3PWM45 signal is used by the deadtime logic.
	RegisterDtsrcselFieldSm3sel45EnumSm3sel45_0 RegisterDtsrcselFieldSm3sel45EnumType = 0x0

	// RegisterDtsrcselFieldSm3sel45EnumSm3sel45_1 Inverted generated SM3PWM45 signal is used by the deadtime logic.
	RegisterDtsrcselFieldSm3sel45EnumSm3sel45_1 RegisterDtsrcselFieldSm3sel45EnumType = 0x1

	// RegisterDtsrcselFieldSm3sel45EnumSm3sel45_2 SWCOUT[SM3OUT45] is used by the deadtime logic.
	RegisterDtsrcselFieldSm3sel45EnumSm3sel45_2 RegisterDtsrcselFieldSm3sel45EnumType = 0x2

	// RegisterDtsrcselFieldSm3sel45EnumSm3sel45_3 PWM3_EXTB signal is used by the deadtime logic.
	RegisterDtsrcselFieldSm3sel45EnumSm3sel45_3 RegisterDtsrcselFieldSm3sel45EnumType = 0x3

	RegisterDtsrcselFieldSm3sel45Shift = 12
	RegisterDtsrcselFieldSm3sel45Mask  = 0x3000
)

// GetSm3sel45 Submodule 3 PWM45 Control Select
func (r *RegisterDtsrcselType) GetSm3sel45() RegisterDtsrcselFieldSm3sel45EnumType {
	return RegisterDtsrcselFieldSm3sel45EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterDtsrcselFieldSm3sel45Mask) >> RegisterDtsrcselFieldSm3sel45Shift)
}

// SetSm3sel45 Submodule 3 PWM45 Control Select
func (r *RegisterDtsrcselType) SetSm3sel45(value RegisterDtsrcselFieldSm3sel45EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterDtsrcselFieldSm3sel45Mask)|(uint16(value)<<RegisterDtsrcselFieldSm3sel45Shift))
}

type RegisterDtsrcselFieldSm3sel23EnumType uint8

const (
	// RegisterDtsrcselFieldSm3sel23EnumSm3sel23_0 Generated SM3PWM23 signal is used by the deadtime logic.
	RegisterDtsrcselFieldSm3sel23EnumSm3sel23_0 RegisterDtsrcselFieldSm3sel23EnumType = 0x0

	// RegisterDtsrcselFieldSm3sel23EnumSm3sel23_1 Inverted generated SM3PWM23 signal is used by the deadtime logic.
	RegisterDtsrcselFieldSm3sel23EnumSm3sel23_1 RegisterDtsrcselFieldSm3sel23EnumType = 0x1

	// RegisterDtsrcselFieldSm3sel23EnumSm3sel23_2 SWCOUT[SM3OUT23] is used by the deadtime logic.
	RegisterDtsrcselFieldSm3sel23EnumSm3sel23_2 RegisterDtsrcselFieldSm3sel23EnumType = 0x2

	// RegisterDtsrcselFieldSm3sel23EnumSm3sel23_3 PWM3_EXTA signal is used by the deadtime logic.
	RegisterDtsrcselFieldSm3sel23EnumSm3sel23_3 RegisterDtsrcselFieldSm3sel23EnumType = 0x3

	RegisterDtsrcselFieldSm3sel23Shift = 14
	RegisterDtsrcselFieldSm3sel23Mask  = 0xc000
)

// GetSm3sel23 Submodule 3 PWM23 Control Select
func (r *RegisterDtsrcselType) GetSm3sel23() RegisterDtsrcselFieldSm3sel23EnumType {
	return RegisterDtsrcselFieldSm3sel23EnumType((volatile.LoadUint16((*uint16)(r)) & RegisterDtsrcselFieldSm3sel23Mask) >> RegisterDtsrcselFieldSm3sel23Shift)
}

// SetSm3sel23 Submodule 3 PWM23 Control Select
func (r *RegisterDtsrcselType) SetSm3sel23(value RegisterDtsrcselFieldSm3sel23EnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterDtsrcselFieldSm3sel23Mask)|(uint16(value)<<RegisterDtsrcselFieldSm3sel23Shift))
}

// RegisterMctrlType Master Control Register
type RegisterMctrlType uint16

func (r *RegisterMctrlType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterMctrlType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterMctrlType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterMctrlType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterMctrlType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterMctrlFieldLdokEnumType uint8

const (
	// RegisterMctrlFieldLdokEnumLdok_0 Do not load new values.
	RegisterMctrlFieldLdokEnumLdok_0 RegisterMctrlFieldLdokEnumType = 0x0

	// RegisterMctrlFieldLdokEnumLdok_1 Load prescaler, modulus, and PWM values of the corresponding submodule.
	RegisterMctrlFieldLdokEnumLdok_1 RegisterMctrlFieldLdokEnumType = 0x1

	RegisterMctrlFieldLdokShift = 0
	RegisterMctrlFieldLdokMask  = 0xf
)

// GetLdok Load Okay
func (r *RegisterMctrlType) GetLdok() RegisterMctrlFieldLdokEnumType {
	return RegisterMctrlFieldLdokEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterMctrlFieldLdokMask) >> RegisterMctrlFieldLdokShift)
}

// SetLdok Load Okay
func (r *RegisterMctrlType) SetLdok(value RegisterMctrlFieldLdokEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterMctrlFieldLdokMask)|(uint16(value)<<RegisterMctrlFieldLdokShift))
}

const (
	RegisterMctrlFieldCldokShift = 4
	RegisterMctrlFieldCldokMask  = 0xf0
)

// GetCldok Clear Load Okay
func (r *RegisterMctrlType) GetCldok() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterMctrlFieldCldokMask) >> RegisterMctrlFieldCldokShift)
}

// SetCldok Clear Load Okay
func (r *RegisterMctrlType) SetCldok(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterMctrlFieldCldokMask)|(uint16(value)<<RegisterMctrlFieldCldokShift))
}

type RegisterMctrlFieldRunEnumType uint8

const (
	// RegisterMctrlFieldRunEnumRun_0 PWM generator is disabled in the corresponding submodule.
	RegisterMctrlFieldRunEnumRun_0 RegisterMctrlFieldRunEnumType = 0x0

	// RegisterMctrlFieldRunEnumRun_1 PWM generator is enabled in the corresponding submodule.
	RegisterMctrlFieldRunEnumRun_1 RegisterMctrlFieldRunEnumType = 0x1

	RegisterMctrlFieldRunShift = 8
	RegisterMctrlFieldRunMask  = 0xf00
)

// GetRun Run
func (r *RegisterMctrlType) GetRun() RegisterMctrlFieldRunEnumType {
	return RegisterMctrlFieldRunEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterMctrlFieldRunMask) >> RegisterMctrlFieldRunShift)
}

// SetRun Run
func (r *RegisterMctrlType) SetRun(value RegisterMctrlFieldRunEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterMctrlFieldRunMask)|(uint16(value)<<RegisterMctrlFieldRunShift))
}

type RegisterMctrlFieldIpolEnumType uint8

const (
	// RegisterMctrlFieldIpolEnumIpol_0 PWM23 is used to generate complementary PWM pair in the corresponding submodule.
	RegisterMctrlFieldIpolEnumIpol_0 RegisterMctrlFieldIpolEnumType = 0x0

	// RegisterMctrlFieldIpolEnumIpol_1 PWM45 is used to generate complementary PWM pair in the corresponding submodule.
	RegisterMctrlFieldIpolEnumIpol_1 RegisterMctrlFieldIpolEnumType = 0x1

	RegisterMctrlFieldIpolShift = 12
	RegisterMctrlFieldIpolMask  = 0xf000
)

// GetIpol Current Polarity
func (r *RegisterMctrlType) GetIpol() RegisterMctrlFieldIpolEnumType {
	return RegisterMctrlFieldIpolEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterMctrlFieldIpolMask) >> RegisterMctrlFieldIpolShift)
}

// SetIpol Current Polarity
func (r *RegisterMctrlType) SetIpol(value RegisterMctrlFieldIpolEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterMctrlFieldIpolMask)|(uint16(value)<<RegisterMctrlFieldIpolShift))
}

// RegisterMctrl2Type Master Control 2 Register
type RegisterMctrl2Type uint16

func (r *RegisterMctrl2Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterMctrl2Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterMctrl2Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterMctrl2Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterMctrl2Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterMctrl2FieldMonpllEnumType uint8

const (
	// RegisterMctrl2FieldMonpllEnumMonpll_0 Not locked. Do not monitor PLL operation. Resetting of the fractional delay block in case of PLL losing lock will be controlled by software.
	RegisterMctrl2FieldMonpllEnumMonpll_0 RegisterMctrl2FieldMonpllEnumType = 0x0

	// RegisterMctrl2FieldMonpllEnumMonpll_1 Not locked. Monitor PLL operation to automatically disable the fractional delay block when the PLL encounters problems.
	RegisterMctrl2FieldMonpllEnumMonpll_1 RegisterMctrl2FieldMonpllEnumType = 0x1

	// RegisterMctrl2FieldMonpllEnumMonpll_2 Locked. Do not monitor PLL operation. Resetting of the fractional delay block in case of PLL losing lock will be controlled by software. These bits are write protected until the next reset.
	RegisterMctrl2FieldMonpllEnumMonpll_2 RegisterMctrl2FieldMonpllEnumType = 0x2

	// RegisterMctrl2FieldMonpllEnumMonpll_3 Locked. Monitor PLL operation to automatically disable the fractional delay block when the PLL encounters problems. These bits are write protected until the next reset.
	RegisterMctrl2FieldMonpllEnumMonpll_3 RegisterMctrl2FieldMonpllEnumType = 0x3

	RegisterMctrl2FieldMonpllShift = 0
	RegisterMctrl2FieldMonpllMask  = 0x3
)

// GetMonpll Monitor PLL State
func (r *RegisterMctrl2Type) GetMonpll() RegisterMctrl2FieldMonpllEnumType {
	return RegisterMctrl2FieldMonpllEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterMctrl2FieldMonpllMask) >> RegisterMctrl2FieldMonpllShift)
}

// SetMonpll Monitor PLL State
func (r *RegisterMctrl2Type) SetMonpll(value RegisterMctrl2FieldMonpllEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterMctrl2FieldMonpllMask)|(uint16(value)<<RegisterMctrl2FieldMonpllShift))
}

// RegisterFctrl0Type Fault Control Register
type RegisterFctrl0Type uint16

func (r *RegisterFctrl0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterFctrl0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterFctrl0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterFctrl0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterFctrl0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterFctrl0FieldFieEnumType uint8

const (
	// RegisterFctrl0FieldFieEnumFie_0 FAULTx CPU interrupt requests disabled.
	RegisterFctrl0FieldFieEnumFie_0 RegisterFctrl0FieldFieEnumType = 0x0

	// RegisterFctrl0FieldFieEnumFie_1 FAULTx CPU interrupt requests enabled.
	RegisterFctrl0FieldFieEnumFie_1 RegisterFctrl0FieldFieEnumType = 0x1

	RegisterFctrl0FieldFieShift = 0
	RegisterFctrl0FieldFieMask  = 0xf
)

// GetFie Fault Interrupt Enables
func (r *RegisterFctrl0Type) GetFie() RegisterFctrl0FieldFieEnumType {
	return RegisterFctrl0FieldFieEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterFctrl0FieldFieMask) >> RegisterFctrl0FieldFieShift)
}

// SetFie Fault Interrupt Enables
func (r *RegisterFctrl0Type) SetFie(value RegisterFctrl0FieldFieEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterFctrl0FieldFieMask)|(uint16(value)<<RegisterFctrl0FieldFieShift))
}

type RegisterFctrl0FieldFsafeEnumType uint8

const (
	// RegisterFctrl0FieldFsafeEnumFsafe_0 Normal mode. PWM outputs disabled by this fault are not enabled until FSTS[FFLAGx] is clear at the start of a half cycle or full cycle depending on the state of FSTS[FFULL] without regard to the state of FSTS[FFPINx]. The PWM outputs disabled by this fault input will not be re-enabled until the actual FAULTx input signal de-asserts since the fault input will combinationally disable the PWM outputs (as programmed in DISMAPn).
	RegisterFctrl0FieldFsafeEnumFsafe_0 RegisterFctrl0FieldFsafeEnumType = 0x0

	// RegisterFctrl0FieldFsafeEnumFsafe_1 Safe mode. PWM outputs disabled by this fault are not enabled until FSTS[FFLAGx] is clear and FSTS[FFPINx] is clear at the start of a half cycle or full cycle depending on the state of FSTS[FFULL].
	RegisterFctrl0FieldFsafeEnumFsafe_1 RegisterFctrl0FieldFsafeEnumType = 0x1

	RegisterFctrl0FieldFsafeShift = 4
	RegisterFctrl0FieldFsafeMask  = 0xf0
)

// GetFsafe Fault Safety Mode
func (r *RegisterFctrl0Type) GetFsafe() RegisterFctrl0FieldFsafeEnumType {
	return RegisterFctrl0FieldFsafeEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterFctrl0FieldFsafeMask) >> RegisterFctrl0FieldFsafeShift)
}

// SetFsafe Fault Safety Mode
func (r *RegisterFctrl0Type) SetFsafe(value RegisterFctrl0FieldFsafeEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterFctrl0FieldFsafeMask)|(uint16(value)<<RegisterFctrl0FieldFsafeShift))
}

type RegisterFctrl0FieldFautoEnumType uint8

const (
	// RegisterFctrl0FieldFautoEnumFauto_0 Manual fault clearing. PWM outputs disabled by this fault are not enabled until FSTS[FFLAGx] is clear at the start of a half cycle or full cycle depending the state of FSTS[FFULL]. This is further controlled by FCTRL[FSAFE].
	RegisterFctrl0FieldFautoEnumFauto_0 RegisterFctrl0FieldFautoEnumType = 0x0

	// RegisterFctrl0FieldFautoEnumFauto_1 Automatic fault clearing. PWM outputs disabled by this fault are enabled when FSTS[FFPINx] is clear at the start of a half cycle or full cycle depending on the state of FSTS[FFULL] without regard to the state of FSTS[FFLAGx].
	RegisterFctrl0FieldFautoEnumFauto_1 RegisterFctrl0FieldFautoEnumType = 0x1

	RegisterFctrl0FieldFautoShift = 8
	RegisterFctrl0FieldFautoMask  = 0xf00
)

// GetFauto Automatic Fault Clearing
func (r *RegisterFctrl0Type) GetFauto() RegisterFctrl0FieldFautoEnumType {
	return RegisterFctrl0FieldFautoEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterFctrl0FieldFautoMask) >> RegisterFctrl0FieldFautoShift)
}

// SetFauto Automatic Fault Clearing
func (r *RegisterFctrl0Type) SetFauto(value RegisterFctrl0FieldFautoEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterFctrl0FieldFautoMask)|(uint16(value)<<RegisterFctrl0FieldFautoShift))
}

type RegisterFctrl0FieldFlvlEnumType uint8

const (
	// RegisterFctrl0FieldFlvlEnumFlvl_0 A logic 0 on the fault input indicates a fault condition.
	RegisterFctrl0FieldFlvlEnumFlvl_0 RegisterFctrl0FieldFlvlEnumType = 0x0

	// RegisterFctrl0FieldFlvlEnumFlvl_1 A logic 1 on the fault input indicates a fault condition.
	RegisterFctrl0FieldFlvlEnumFlvl_1 RegisterFctrl0FieldFlvlEnumType = 0x1

	RegisterFctrl0FieldFlvlShift = 12
	RegisterFctrl0FieldFlvlMask  = 0xf000
)

// GetFlvl Fault Level
func (r *RegisterFctrl0Type) GetFlvl() RegisterFctrl0FieldFlvlEnumType {
	return RegisterFctrl0FieldFlvlEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterFctrl0FieldFlvlMask) >> RegisterFctrl0FieldFlvlShift)
}

// SetFlvl Fault Level
func (r *RegisterFctrl0Type) SetFlvl(value RegisterFctrl0FieldFlvlEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterFctrl0FieldFlvlMask)|(uint16(value)<<RegisterFctrl0FieldFlvlShift))
}

// RegisterFsts0Type Fault Status Register
type RegisterFsts0Type uint16

func (r *RegisterFsts0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterFsts0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterFsts0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterFsts0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterFsts0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterFsts0FieldFflagEnumType uint8

const (
	// RegisterFsts0FieldFflagEnumFflag_0 No fault on the FAULTx pin.
	RegisterFsts0FieldFflagEnumFflag_0 RegisterFsts0FieldFflagEnumType = 0x0

	// RegisterFsts0FieldFflagEnumFflag_1 Fault on the FAULTx pin.
	RegisterFsts0FieldFflagEnumFflag_1 RegisterFsts0FieldFflagEnumType = 0x1

	RegisterFsts0FieldFflagShift = 0
	RegisterFsts0FieldFflagMask  = 0xf
)

// GetFflag Fault Flags
func (r *RegisterFsts0Type) GetFflag() RegisterFsts0FieldFflagEnumType {
	return RegisterFsts0FieldFflagEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterFsts0FieldFflagMask) >> RegisterFsts0FieldFflagShift)
}

// SetFflag Fault Flags
func (r *RegisterFsts0Type) SetFflag(value RegisterFsts0FieldFflagEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterFsts0FieldFflagMask)|(uint16(value)<<RegisterFsts0FieldFflagShift))
}

type RegisterFsts0FieldFfullEnumType uint8

const (
	// RegisterFsts0FieldFfullEnumFfull_0 PWM outputs are not re-enabled at the start of a full cycle
	RegisterFsts0FieldFfullEnumFfull_0 RegisterFsts0FieldFfullEnumType = 0x0

	// RegisterFsts0FieldFfullEnumFfull_1 PWM outputs are re-enabled at the start of a full cycle
	RegisterFsts0FieldFfullEnumFfull_1 RegisterFsts0FieldFfullEnumType = 0x1

	RegisterFsts0FieldFfullShift = 4
	RegisterFsts0FieldFfullMask  = 0xf0
)

// GetFfull Full Cycle
func (r *RegisterFsts0Type) GetFfull() RegisterFsts0FieldFfullEnumType {
	return RegisterFsts0FieldFfullEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterFsts0FieldFfullMask) >> RegisterFsts0FieldFfullShift)
}

// SetFfull Full Cycle
func (r *RegisterFsts0Type) SetFfull(value RegisterFsts0FieldFfullEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterFsts0FieldFfullMask)|(uint16(value)<<RegisterFsts0FieldFfullShift))
}

const (
	RegisterFsts0FieldFfpinShift = 8
	RegisterFsts0FieldFfpinMask  = 0xf00
)

// GetFfpin Filtered Fault Pins
func (r *RegisterFsts0Type) GetFfpin() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterFsts0FieldFfpinMask) >> RegisterFsts0FieldFfpinShift)
}

type RegisterFsts0FieldFhalfEnumType uint8

const (
	// RegisterFsts0FieldFhalfEnumFhalf_0 PWM outputs are not re-enabled at the start of a half cycle.
	RegisterFsts0FieldFhalfEnumFhalf_0 RegisterFsts0FieldFhalfEnumType = 0x0

	// RegisterFsts0FieldFhalfEnumFhalf_1 PWM outputs are re-enabled at the start of a half cycle (as defined by VAL0).
	RegisterFsts0FieldFhalfEnumFhalf_1 RegisterFsts0FieldFhalfEnumType = 0x1

	RegisterFsts0FieldFhalfShift = 12
	RegisterFsts0FieldFhalfMask  = 0xf000
)

// GetFhalf Half Cycle Fault Recovery
func (r *RegisterFsts0Type) GetFhalf() RegisterFsts0FieldFhalfEnumType {
	return RegisterFsts0FieldFhalfEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterFsts0FieldFhalfMask) >> RegisterFsts0FieldFhalfShift)
}

// SetFhalf Half Cycle Fault Recovery
func (r *RegisterFsts0Type) SetFhalf(value RegisterFsts0FieldFhalfEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterFsts0FieldFhalfMask)|(uint16(value)<<RegisterFsts0FieldFhalfShift))
}

// RegisterFfilt0Type Fault Filter Register
type RegisterFfilt0Type uint16

func (r *RegisterFfilt0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterFfilt0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterFfilt0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterFfilt0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterFfilt0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterFfilt0FieldFiltperShift = 0
	RegisterFfilt0FieldFiltperMask  = 0xff
)

// GetFiltper Fault Filter Period
func (r *RegisterFfilt0Type) GetFiltper() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterFfilt0FieldFiltperMask) >> RegisterFfilt0FieldFiltperShift)
}

// SetFiltper Fault Filter Period
func (r *RegisterFfilt0Type) SetFiltper(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterFfilt0FieldFiltperMask)|(uint16(value)<<RegisterFfilt0FieldFiltperShift))
}

const (
	RegisterFfilt0FieldFiltcntShift = 8
	RegisterFfilt0FieldFiltcntMask  = 0x700
)

// GetFiltcnt Fault Filter Count
func (r *RegisterFfilt0Type) GetFiltcnt() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterFfilt0FieldFiltcntMask) >> RegisterFfilt0FieldFiltcntShift)
}

// SetFiltcnt Fault Filter Count
func (r *RegisterFfilt0Type) SetFiltcnt(value uint8) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterFfilt0FieldFiltcntMask)|(uint16(value)<<RegisterFfilt0FieldFiltcntShift))
}

type RegisterFfilt0FieldGstrEnumType bool

const (
	// RegisterFfilt0FieldGstrEnumGstr_0 Fault input glitch stretching is disabled.
	RegisterFfilt0FieldGstrEnumGstr_0 RegisterFfilt0FieldGstrEnumType = false

	// RegisterFfilt0FieldGstrEnumGstr_1 Input fault signals will be stretched to at least 2 IPBus clock cycles.
	RegisterFfilt0FieldGstrEnumGstr_1 RegisterFfilt0FieldGstrEnumType = true

	RegisterFfilt0FieldGstrShift = 15
	RegisterFfilt0FieldGstrMask  = 0x8000
)

// GetGstr Fault Glitch Stretch Enable
func (r *RegisterFfilt0Type) GetGstr() RegisterFfilt0FieldGstrEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterFfilt0FieldGstrMask) != 0
}

// SetGstr Fault Glitch Stretch Enable
func (r *RegisterFfilt0Type) SetGstr(value RegisterFfilt0FieldGstrEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterFfilt0FieldGstrMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterFfilt0FieldGstrMask)
	}
}

// RegisterFtst0Type Fault Test Register
type RegisterFtst0Type uint16

func (r *RegisterFtst0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterFtst0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterFtst0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterFtst0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterFtst0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterFtst0FieldFtestEnumType bool

const (
	// RegisterFtst0FieldFtestEnumFtest_0 No fault
	RegisterFtst0FieldFtestEnumFtest_0 RegisterFtst0FieldFtestEnumType = false

	// RegisterFtst0FieldFtestEnumFtest_1 Cause a simulated fault
	RegisterFtst0FieldFtestEnumFtest_1 RegisterFtst0FieldFtestEnumType = true

	RegisterFtst0FieldFtestShift = 0
	RegisterFtst0FieldFtestMask  = 0x1
)

// GetFtest Fault Test
func (r *RegisterFtst0Type) GetFtest() RegisterFtst0FieldFtestEnumType {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterFtst0FieldFtestMask) != 0
}

// SetFtest Fault Test
func (r *RegisterFtst0Type) SetFtest(value RegisterFtst0FieldFtestEnumType) {
	if value {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))|RegisterFtst0FieldFtestMask)
	} else {
		volatile.StoreUint16((*uint16)(r), volatile.LoadUint16((*uint16)(r))&^RegisterFtst0FieldFtestMask)
	}
}

// RegisterFctrl20Type Fault Control 2 Register
type RegisterFctrl20Type uint16

func (r *RegisterFctrl20Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterFctrl20Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterFctrl20Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterFctrl20Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterFctrl20Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterFctrl20FieldNocombEnumType uint8

const (
	// RegisterFctrl20FieldNocombEnumNocomb_0 There is a combinational link from the fault inputs to the PWM outputs. The fault inputs are combined with the filtered and latched fault signals to disable the PWM outputs.
	RegisterFctrl20FieldNocombEnumNocomb_0 RegisterFctrl20FieldNocombEnumType = 0x0

	// RegisterFctrl20FieldNocombEnumNocomb_1 The direct combinational path from the fault inputs to the PWM outputs is disabled and the filtered and latched fault signals are used to disable the PWM outputs.
	RegisterFctrl20FieldNocombEnumNocomb_1 RegisterFctrl20FieldNocombEnumType = 0x1

	RegisterFctrl20FieldNocombShift = 0
	RegisterFctrl20FieldNocombMask  = 0xf
)

// GetNocomb No Combinational Path From Fault Input To PWM Output
func (r *RegisterFctrl20Type) GetNocomb() RegisterFctrl20FieldNocombEnumType {
	return RegisterFctrl20FieldNocombEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterFctrl20FieldNocombMask) >> RegisterFctrl20FieldNocombShift)
}

// SetNocomb No Combinational Path From Fault Input To PWM Output
func (r *RegisterFctrl20Type) SetNocomb(value RegisterFctrl20FieldNocombEnumType) {
	volatile.StoreUint16((*uint16)(r), (volatile.LoadUint16((*uint16)(r))&^RegisterFctrl20FieldNocombMask)|(uint16(value)<<RegisterFctrl20FieldNocombShift))
}
