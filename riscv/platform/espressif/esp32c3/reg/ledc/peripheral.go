//go:build riscv && rv32 && rv32imc && esp32c3

package ledc

import (
	"unsafe"
	"volatile"
)

var (
	Ledc = (*_ledc)(unsafe.Pointer(uintptr(0x60019000)))
)

type _ledc struct {
	Chconf0   [6]RegisterChconf0Type
	_         [136]byte
	Timerconf [4]RegisterTimerconfType
	_         [16]byte
	Intraw    RegisterIntrawType
	Intst     RegisterIntstType
	Intena    RegisterIntenaType
	Intclr    RegisterIntclrType
	Conf      RegisterConfType
	_         [40]byte
	Date      RegisterDateType
}

func (p *_ledc) Chhpoint() *RegisterChhpointType {
	return (*RegisterChhpointType)(unsafe.Add(unsafe.Pointer(p), 0x4))
}

func (p *_ledc) Chduty() *RegisterChdutyType {
	return (*RegisterChdutyType)(unsafe.Add(unsafe.Pointer(p), 0x8))
}

func (p *_ledc) Chconf1() *RegisterChconf1Type {
	return (*RegisterChconf1Type)(unsafe.Add(unsafe.Pointer(p), 0xc))
}

func (p *_ledc) Chdutyr() *RegisterChdutyrType {
	return (*RegisterChdutyrType)(unsafe.Add(unsafe.Pointer(p), 0x10))
}

func (p *_ledc) Timervalue() *RegisterTimervalueType {
	return (*RegisterTimervalueType)(unsafe.Add(unsafe.Pointer(p), 0xa4))
}

// RegisterChconf0Type LEDC_LSCH%s_CONF%s.
type RegisterChconf0Type uint32

func (r *RegisterChconf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChconf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChconf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChconf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChconf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChconf0FieldTimerselShift = 0
	RegisterChconf0FieldTimerselMask  = 0x3
)

// GetTimersel reg_timer_sel_lsch0.
func (r *RegisterChconf0Type) GetTimersel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChconf0FieldTimerselMask) >> RegisterChconf0FieldTimerselShift)
}

// SetTimersel reg_timer_sel_lsch0.
func (r *RegisterChconf0Type) SetTimersel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChconf0FieldTimerselMask)|(uint32(value)<<RegisterChconf0FieldTimerselShift))
}

const (
	RegisterChconf0FieldSigoutenShift = 2
	RegisterChconf0FieldSigoutenMask  = 0x4
)

// GetSigouten reg_sig_out_en_lsch0.
func (r *RegisterChconf0Type) GetSigouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChconf0FieldSigoutenMask) != 0
}

// SetSigouten reg_sig_out_en_lsch0.
func (r *RegisterChconf0Type) SetSigouten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChconf0FieldSigoutenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChconf0FieldSigoutenMask)
	}
}

const (
	RegisterChconf0FieldIdlelvShift = 3
	RegisterChconf0FieldIdlelvMask  = 0x8
)

// GetIdlelv reg_idle_lv_lsch0.
func (r *RegisterChconf0Type) GetIdlelv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChconf0FieldIdlelvMask) != 0
}

// SetIdlelv reg_idle_lv_lsch0.
func (r *RegisterChconf0Type) SetIdlelv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChconf0FieldIdlelvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChconf0FieldIdlelvMask)
	}
}

const (
	RegisterChconf0FieldParaupShift = 4
	RegisterChconf0FieldParaupMask  = 0x10
)

// SetParaup reg_para_up_lsch0.
func (r *RegisterChconf0Type) SetParaup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChconf0FieldParaupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChconf0FieldParaupMask)
	}
}

const (
	RegisterChconf0FieldOvfnumShift = 5
	RegisterChconf0FieldOvfnumMask  = 0x7fe0
)

// GetOvfnum reg_ovf_num_lsch0.
func (r *RegisterChconf0Type) GetOvfnum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChconf0FieldOvfnumMask) >> RegisterChconf0FieldOvfnumShift)
}

// SetOvfnum reg_ovf_num_lsch0.
func (r *RegisterChconf0Type) SetOvfnum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChconf0FieldOvfnumMask)|(uint32(value)<<RegisterChconf0FieldOvfnumShift))
}

const (
	RegisterChconf0FieldOvfcntenShift = 15
	RegisterChconf0FieldOvfcntenMask  = 0x8000
)

// GetOvfcnten reg_ovf_cnt_en_lsch0.
func (r *RegisterChconf0Type) GetOvfcnten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChconf0FieldOvfcntenMask) != 0
}

// SetOvfcnten reg_ovf_cnt_en_lsch0.
func (r *RegisterChconf0Type) SetOvfcnten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChconf0FieldOvfcntenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChconf0FieldOvfcntenMask)
	}
}

const (
	RegisterChconf0FieldOvfcntresetShift = 16
	RegisterChconf0FieldOvfcntresetMask  = 0x10000
)

// SetOvfcntreset reg_ovf_cnt_reset_lsch0.
func (r *RegisterChconf0Type) SetOvfcntreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChconf0FieldOvfcntresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChconf0FieldOvfcntresetMask)
	}
}

// RegisterChhpointType LEDC_LSCH%s_HPOINT.
type RegisterChhpointType uint32

func (r *RegisterChhpointType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChhpointType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChhpointType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChhpointType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChhpointType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChhpointFieldHpointShift = 0
	RegisterChhpointFieldHpointMask  = 0x3fff
)

// GetHpoint reg_hpoint_lsch0.
func (r *RegisterChhpointType) GetHpoint() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChhpointFieldHpointMask) >> RegisterChhpointFieldHpointShift)
}

// SetHpoint reg_hpoint_lsch0.
func (r *RegisterChhpointType) SetHpoint(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChhpointFieldHpointMask)|(uint32(value)<<RegisterChhpointFieldHpointShift))
}

// RegisterChdutyType LEDC_LSCH%s_DUTY.
type RegisterChdutyType uint32

func (r *RegisterChdutyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChdutyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChdutyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChdutyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChdutyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChdutyFieldDutyShift = 0
	RegisterChdutyFieldDutyMask  = 0x7ffff
)

// GetDuty reg_duty_lsch0.
func (r *RegisterChdutyType) GetDuty() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterChdutyFieldDutyMask) >> RegisterChdutyFieldDutyShift)
}

// SetDuty reg_duty_lsch0.
func (r *RegisterChdutyType) SetDuty(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChdutyFieldDutyMask)|(uint32(value)<<RegisterChdutyFieldDutyShift))
}

// RegisterChconf1Type LEDC_LSCH%s_CONF1.
type RegisterChconf1Type uint32

func (r *RegisterChconf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChconf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChconf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChconf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChconf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChconf1FieldDutyscaleShift = 0
	RegisterChconf1FieldDutyscaleMask  = 0x3ff
)

// GetDutyscale reg_duty_scale_lsch0.
func (r *RegisterChconf1Type) GetDutyscale() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChconf1FieldDutyscaleMask) >> RegisterChconf1FieldDutyscaleShift)
}

// SetDutyscale reg_duty_scale_lsch0.
func (r *RegisterChconf1Type) SetDutyscale(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChconf1FieldDutyscaleMask)|(uint32(value)<<RegisterChconf1FieldDutyscaleShift))
}

const (
	RegisterChconf1FieldDutycycleShift = 10
	RegisterChconf1FieldDutycycleMask  = 0xffc00
)

// GetDutycycle reg_duty_cycle_lsch0.
func (r *RegisterChconf1Type) GetDutycycle() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChconf1FieldDutycycleMask) >> RegisterChconf1FieldDutycycleShift)
}

// SetDutycycle reg_duty_cycle_lsch0.
func (r *RegisterChconf1Type) SetDutycycle(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChconf1FieldDutycycleMask)|(uint32(value)<<RegisterChconf1FieldDutycycleShift))
}

const (
	RegisterChconf1FieldDutynumShift = 20
	RegisterChconf1FieldDutynumMask  = 0x3ff00000
)

// GetDutynum reg_duty_num_lsch0.
func (r *RegisterChconf1Type) GetDutynum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChconf1FieldDutynumMask) >> RegisterChconf1FieldDutynumShift)
}

// SetDutynum reg_duty_num_lsch0.
func (r *RegisterChconf1Type) SetDutynum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChconf1FieldDutynumMask)|(uint32(value)<<RegisterChconf1FieldDutynumShift))
}

const (
	RegisterChconf1FieldDutyincShift = 30
	RegisterChconf1FieldDutyincMask  = 0x40000000
)

// GetDutyinc reg_duty_inc_lsch0.
func (r *RegisterChconf1Type) GetDutyinc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChconf1FieldDutyincMask) != 0
}

// SetDutyinc reg_duty_inc_lsch0.
func (r *RegisterChconf1Type) SetDutyinc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChconf1FieldDutyincMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChconf1FieldDutyincMask)
	}
}

const (
	RegisterChconf1FieldDutystartShift = 31
	RegisterChconf1FieldDutystartMask  = 0x80000000
)

// GetDutystart reg_duty_start_lsch0.
func (r *RegisterChconf1Type) GetDutystart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChconf1FieldDutystartMask) != 0
}

// SetDutystart reg_duty_start_lsch0.
func (r *RegisterChconf1Type) SetDutystart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChconf1FieldDutystartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChconf1FieldDutystartMask)
	}
}

// RegisterChdutyrType LEDC_LSCH%s_DUTY_R.
type RegisterChdutyrType uint32

func (r *RegisterChdutyrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChdutyrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChdutyrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChdutyrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChdutyrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChdutyrFieldDutyrShift = 0
	RegisterChdutyrFieldDutyrMask  = 0x7ffff
)

// GetDutyr reg_duty_lsch0_r.
func (r *RegisterChdutyrType) GetDutyr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterChdutyrFieldDutyrMask) >> RegisterChdutyrFieldDutyrShift)
}

// RegisterTimerconfType LEDC_LSTIMER%s_CONF.
type RegisterTimerconfType uint32

func (r *RegisterTimerconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimerconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimerconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimerconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimerconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimerconfFieldDutyresShift = 0
	RegisterTimerconfFieldDutyresMask  = 0xf
)

// GetDutyres reg_lstimer0_duty_res.
func (r *RegisterTimerconfType) GetDutyres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimerconfFieldDutyresMask) >> RegisterTimerconfFieldDutyresShift)
}

// SetDutyres reg_lstimer0_duty_res.
func (r *RegisterTimerconfType) SetDutyres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimerconfFieldDutyresMask)|(uint32(value)<<RegisterTimerconfFieldDutyresShift))
}

const (
	RegisterTimerconfFieldClkdivShift = 4
	RegisterTimerconfFieldClkdivMask  = 0x3ffff0
)

// GetClkdiv reg_clk_div_lstimer0.
func (r *RegisterTimerconfType) GetClkdiv() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTimerconfFieldClkdivMask) >> RegisterTimerconfFieldClkdivShift)
}

// SetClkdiv reg_clk_div_lstimer0.
func (r *RegisterTimerconfType) SetClkdiv(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimerconfFieldClkdivMask)|(uint32(value)<<RegisterTimerconfFieldClkdivShift))
}

const (
	RegisterTimerconfFieldPauseShift = 22
	RegisterTimerconfFieldPauseMask  = 0x400000
)

// GetPause reg_lstimer0_pause.
func (r *RegisterTimerconfType) GetPause() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimerconfFieldPauseMask) != 0
}

// SetPause reg_lstimer0_pause.
func (r *RegisterTimerconfType) SetPause(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimerconfFieldPauseMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimerconfFieldPauseMask)
	}
}

const (
	RegisterTimerconfFieldRstShift = 23
	RegisterTimerconfFieldRstMask  = 0x800000
)

// GetRst reg_lstimer0_rst.
func (r *RegisterTimerconfType) GetRst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimerconfFieldRstMask) != 0
}

// SetRst reg_lstimer0_rst.
func (r *RegisterTimerconfType) SetRst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimerconfFieldRstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimerconfFieldRstMask)
	}
}

const (
	RegisterTimerconfFieldTickselShift = 24
	RegisterTimerconfFieldTickselMask  = 0x1000000
)

// GetTicksel reg_tick_sel_lstimer0.
func (r *RegisterTimerconfType) GetTicksel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimerconfFieldTickselMask) != 0
}

// SetTicksel reg_tick_sel_lstimer0.
func (r *RegisterTimerconfType) SetTicksel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimerconfFieldTickselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimerconfFieldTickselMask)
	}
}

const (
	RegisterTimerconfFieldParaupShift = 25
	RegisterTimerconfFieldParaupMask  = 0x2000000
)

// SetParaup reg_lstimer0_para_up.
func (r *RegisterTimerconfType) SetParaup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimerconfFieldParaupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimerconfFieldParaupMask)
	}
}

// RegisterTimervalueType LEDC_LSTIMER%s_VALUE.
type RegisterTimervalueType uint32

func (r *RegisterTimervalueType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimervalueType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimervalueType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimervalueType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimervalueType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimervalueFieldCntShift = 0
	RegisterTimervalueFieldCntMask  = 0x3fff
)

// GetCnt reg_lstimer0_cnt.
func (r *RegisterTimervalueType) GetCnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimervalueFieldCntMask) >> RegisterTimervalueFieldCntShift)
}

// RegisterIntrawType LEDC_INT_RAW.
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
	RegisterIntrawFieldLstimer0ovfintrawShift = 0
	RegisterIntrawFieldLstimer0ovfintrawMask  = 0x1
)

// GetLstimer0ovfintraw reg_lstimer0_ovf_int_raw.
func (r *RegisterIntrawType) GetLstimer0ovfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldLstimer0ovfintrawMask) != 0
}

// SetLstimer0ovfintraw reg_lstimer0_ovf_int_raw.
func (r *RegisterIntrawType) SetLstimer0ovfintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldLstimer0ovfintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldLstimer0ovfintrawMask)
	}
}

const (
	RegisterIntrawFieldLstimer1ovfintrawShift = 1
	RegisterIntrawFieldLstimer1ovfintrawMask  = 0x2
)

// GetLstimer1ovfintraw reg_lstimer1_ovf_int_raw.
func (r *RegisterIntrawType) GetLstimer1ovfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldLstimer1ovfintrawMask) != 0
}

// SetLstimer1ovfintraw reg_lstimer1_ovf_int_raw.
func (r *RegisterIntrawType) SetLstimer1ovfintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldLstimer1ovfintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldLstimer1ovfintrawMask)
	}
}

const (
	RegisterIntrawFieldLstimer2ovfintrawShift = 2
	RegisterIntrawFieldLstimer2ovfintrawMask  = 0x4
)

// GetLstimer2ovfintraw reg_lstimer2_ovf_int_raw.
func (r *RegisterIntrawType) GetLstimer2ovfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldLstimer2ovfintrawMask) != 0
}

// SetLstimer2ovfintraw reg_lstimer2_ovf_int_raw.
func (r *RegisterIntrawType) SetLstimer2ovfintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldLstimer2ovfintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldLstimer2ovfintrawMask)
	}
}

const (
	RegisterIntrawFieldLstimer3ovfintrawShift = 3
	RegisterIntrawFieldLstimer3ovfintrawMask  = 0x8
)

// GetLstimer3ovfintraw reg_lstimer3_ovf_int_raw.
func (r *RegisterIntrawType) GetLstimer3ovfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldLstimer3ovfintrawMask) != 0
}

// SetLstimer3ovfintraw reg_lstimer3_ovf_int_raw.
func (r *RegisterIntrawType) SetLstimer3ovfintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldLstimer3ovfintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldLstimer3ovfintrawMask)
	}
}

const (
	RegisterIntrawFieldDutychngendlsch0intrawShift = 4
	RegisterIntrawFieldDutychngendlsch0intrawMask  = 0x10
)

// GetDutychngendlsch0intraw reg_duty_chng_end_lsch0_int_raw.
func (r *RegisterIntrawType) GetDutychngendlsch0intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDutychngendlsch0intrawMask) != 0
}

// SetDutychngendlsch0intraw reg_duty_chng_end_lsch0_int_raw.
func (r *RegisterIntrawType) SetDutychngendlsch0intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldDutychngendlsch0intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldDutychngendlsch0intrawMask)
	}
}

const (
	RegisterIntrawFieldDutychngendlsch1intrawShift = 5
	RegisterIntrawFieldDutychngendlsch1intrawMask  = 0x20
)

// GetDutychngendlsch1intraw reg_duty_chng_end_lsch1_int_raw.
func (r *RegisterIntrawType) GetDutychngendlsch1intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDutychngendlsch1intrawMask) != 0
}

// SetDutychngendlsch1intraw reg_duty_chng_end_lsch1_int_raw.
func (r *RegisterIntrawType) SetDutychngendlsch1intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldDutychngendlsch1intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldDutychngendlsch1intrawMask)
	}
}

const (
	RegisterIntrawFieldDutychngendlsch2intrawShift = 6
	RegisterIntrawFieldDutychngendlsch2intrawMask  = 0x40
)

// GetDutychngendlsch2intraw reg_duty_chng_end_lsch2_int_raw.
func (r *RegisterIntrawType) GetDutychngendlsch2intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDutychngendlsch2intrawMask) != 0
}

// SetDutychngendlsch2intraw reg_duty_chng_end_lsch2_int_raw.
func (r *RegisterIntrawType) SetDutychngendlsch2intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldDutychngendlsch2intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldDutychngendlsch2intrawMask)
	}
}

const (
	RegisterIntrawFieldDutychngendlsch3intrawShift = 7
	RegisterIntrawFieldDutychngendlsch3intrawMask  = 0x80
)

// GetDutychngendlsch3intraw reg_duty_chng_end_lsch3_int_raw.
func (r *RegisterIntrawType) GetDutychngendlsch3intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDutychngendlsch3intrawMask) != 0
}

// SetDutychngendlsch3intraw reg_duty_chng_end_lsch3_int_raw.
func (r *RegisterIntrawType) SetDutychngendlsch3intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldDutychngendlsch3intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldDutychngendlsch3intrawMask)
	}
}

const (
	RegisterIntrawFieldDutychngendlsch4intrawShift = 8
	RegisterIntrawFieldDutychngendlsch4intrawMask  = 0x100
)

// GetDutychngendlsch4intraw reg_duty_chng_end_lsch4_int_raw.
func (r *RegisterIntrawType) GetDutychngendlsch4intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDutychngendlsch4intrawMask) != 0
}

// SetDutychngendlsch4intraw reg_duty_chng_end_lsch4_int_raw.
func (r *RegisterIntrawType) SetDutychngendlsch4intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldDutychngendlsch4intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldDutychngendlsch4intrawMask)
	}
}

const (
	RegisterIntrawFieldDutychngendlsch5intrawShift = 9
	RegisterIntrawFieldDutychngendlsch5intrawMask  = 0x200
)

// GetDutychngendlsch5intraw reg_duty_chng_end_lsch5_int_raw.
func (r *RegisterIntrawType) GetDutychngendlsch5intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDutychngendlsch5intrawMask) != 0
}

// SetDutychngendlsch5intraw reg_duty_chng_end_lsch5_int_raw.
func (r *RegisterIntrawType) SetDutychngendlsch5intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldDutychngendlsch5intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldDutychngendlsch5intrawMask)
	}
}

const (
	RegisterIntrawFieldOvfcntlsch0intrawShift = 10
	RegisterIntrawFieldOvfcntlsch0intrawMask  = 0x400
)

// GetOvfcntlsch0intraw reg_ovf_cnt_lsch0_int_raw.
func (r *RegisterIntrawType) GetOvfcntlsch0intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOvfcntlsch0intrawMask) != 0
}

// SetOvfcntlsch0intraw reg_ovf_cnt_lsch0_int_raw.
func (r *RegisterIntrawType) SetOvfcntlsch0intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldOvfcntlsch0intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldOvfcntlsch0intrawMask)
	}
}

const (
	RegisterIntrawFieldOvfcntlsch1intrawShift = 11
	RegisterIntrawFieldOvfcntlsch1intrawMask  = 0x800
)

// GetOvfcntlsch1intraw reg_ovf_cnt_lsch1_int_raw.
func (r *RegisterIntrawType) GetOvfcntlsch1intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOvfcntlsch1intrawMask) != 0
}

// SetOvfcntlsch1intraw reg_ovf_cnt_lsch1_int_raw.
func (r *RegisterIntrawType) SetOvfcntlsch1intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldOvfcntlsch1intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldOvfcntlsch1intrawMask)
	}
}

const (
	RegisterIntrawFieldOvfcntlsch2intrawShift = 12
	RegisterIntrawFieldOvfcntlsch2intrawMask  = 0x1000
)

// GetOvfcntlsch2intraw reg_ovf_cnt_lsch2_int_raw.
func (r *RegisterIntrawType) GetOvfcntlsch2intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOvfcntlsch2intrawMask) != 0
}

// SetOvfcntlsch2intraw reg_ovf_cnt_lsch2_int_raw.
func (r *RegisterIntrawType) SetOvfcntlsch2intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldOvfcntlsch2intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldOvfcntlsch2intrawMask)
	}
}

const (
	RegisterIntrawFieldOvfcntlsch3intrawShift = 13
	RegisterIntrawFieldOvfcntlsch3intrawMask  = 0x2000
)

// GetOvfcntlsch3intraw reg_ovf_cnt_lsch3_int_raw.
func (r *RegisterIntrawType) GetOvfcntlsch3intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOvfcntlsch3intrawMask) != 0
}

// SetOvfcntlsch3intraw reg_ovf_cnt_lsch3_int_raw.
func (r *RegisterIntrawType) SetOvfcntlsch3intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldOvfcntlsch3intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldOvfcntlsch3intrawMask)
	}
}

const (
	RegisterIntrawFieldOvfcntlsch4intrawShift = 14
	RegisterIntrawFieldOvfcntlsch4intrawMask  = 0x4000
)

// GetOvfcntlsch4intraw reg_ovf_cnt_lsch4_int_raw.
func (r *RegisterIntrawType) GetOvfcntlsch4intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOvfcntlsch4intrawMask) != 0
}

// SetOvfcntlsch4intraw reg_ovf_cnt_lsch4_int_raw.
func (r *RegisterIntrawType) SetOvfcntlsch4intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldOvfcntlsch4intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldOvfcntlsch4intrawMask)
	}
}

const (
	RegisterIntrawFieldOvfcntlsch5intrawShift = 15
	RegisterIntrawFieldOvfcntlsch5intrawMask  = 0x8000
)

// GetOvfcntlsch5intraw reg_ovf_cnt_lsch5_int_raw.
func (r *RegisterIntrawType) GetOvfcntlsch5intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOvfcntlsch5intrawMask) != 0
}

// SetOvfcntlsch5intraw reg_ovf_cnt_lsch5_int_raw.
func (r *RegisterIntrawType) SetOvfcntlsch5intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldOvfcntlsch5intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldOvfcntlsch5intrawMask)
	}
}

// RegisterIntstType LEDC_INT_ST.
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
	RegisterIntstFieldLstimer0ovfintstShift = 0
	RegisterIntstFieldLstimer0ovfintstMask  = 0x1
)

// GetLstimer0ovfintst reg_lstimer0_ovf_int_st.
func (r *RegisterIntstType) GetLstimer0ovfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldLstimer0ovfintstMask) != 0
}

const (
	RegisterIntstFieldLstimer1ovfintstShift = 1
	RegisterIntstFieldLstimer1ovfintstMask  = 0x2
)

// GetLstimer1ovfintst reg_lstimer1_ovf_int_st.
func (r *RegisterIntstType) GetLstimer1ovfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldLstimer1ovfintstMask) != 0
}

const (
	RegisterIntstFieldLstimer2ovfintstShift = 2
	RegisterIntstFieldLstimer2ovfintstMask  = 0x4
)

// GetLstimer2ovfintst reg_lstimer2_ovf_int_st.
func (r *RegisterIntstType) GetLstimer2ovfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldLstimer2ovfintstMask) != 0
}

const (
	RegisterIntstFieldLstimer3ovfintstShift = 3
	RegisterIntstFieldLstimer3ovfintstMask  = 0x8
)

// GetLstimer3ovfintst reg_lstimer3_ovf_int_st.
func (r *RegisterIntstType) GetLstimer3ovfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldLstimer3ovfintstMask) != 0
}

const (
	RegisterIntstFieldDutychngendlsch0intstShift = 4
	RegisterIntstFieldDutychngendlsch0intstMask  = 0x10
)

// GetDutychngendlsch0intst reg_duty_chng_end_lsch0_int_st.
func (r *RegisterIntstType) GetDutychngendlsch0intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDutychngendlsch0intstMask) != 0
}

const (
	RegisterIntstFieldDutychngendlsch1intstShift = 5
	RegisterIntstFieldDutychngendlsch1intstMask  = 0x20
)

// GetDutychngendlsch1intst reg_duty_chng_end_lsch1_int_st.
func (r *RegisterIntstType) GetDutychngendlsch1intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDutychngendlsch1intstMask) != 0
}

const (
	RegisterIntstFieldDutychngendlsch2intstShift = 6
	RegisterIntstFieldDutychngendlsch2intstMask  = 0x40
)

// GetDutychngendlsch2intst reg_duty_chng_end_lsch2_int_st.
func (r *RegisterIntstType) GetDutychngendlsch2intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDutychngendlsch2intstMask) != 0
}

const (
	RegisterIntstFieldDutychngendlsch3intstShift = 7
	RegisterIntstFieldDutychngendlsch3intstMask  = 0x80
)

// GetDutychngendlsch3intst reg_duty_chng_end_lsch3_int_st.
func (r *RegisterIntstType) GetDutychngendlsch3intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDutychngendlsch3intstMask) != 0
}

const (
	RegisterIntstFieldDutychngendlsch4intstShift = 8
	RegisterIntstFieldDutychngendlsch4intstMask  = 0x100
)

// GetDutychngendlsch4intst reg_duty_chng_end_lsch4_int_st.
func (r *RegisterIntstType) GetDutychngendlsch4intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDutychngendlsch4intstMask) != 0
}

const (
	RegisterIntstFieldDutychngendlsch5intstShift = 9
	RegisterIntstFieldDutychngendlsch5intstMask  = 0x200
)

// GetDutychngendlsch5intst reg_duty_chng_end_lsch5_int_st.
func (r *RegisterIntstType) GetDutychngendlsch5intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDutychngendlsch5intstMask) != 0
}

const (
	RegisterIntstFieldOvfcntlsch0intstShift = 10
	RegisterIntstFieldOvfcntlsch0intstMask  = 0x400
)

// GetOvfcntlsch0intst reg_ovf_cnt_lsch0_int_st.
func (r *RegisterIntstType) GetOvfcntlsch0intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOvfcntlsch0intstMask) != 0
}

const (
	RegisterIntstFieldOvfcntlsch1intstShift = 11
	RegisterIntstFieldOvfcntlsch1intstMask  = 0x800
)

// GetOvfcntlsch1intst reg_ovf_cnt_lsch1_int_st.
func (r *RegisterIntstType) GetOvfcntlsch1intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOvfcntlsch1intstMask) != 0
}

const (
	RegisterIntstFieldOvfcntlsch2intstShift = 12
	RegisterIntstFieldOvfcntlsch2intstMask  = 0x1000
)

// GetOvfcntlsch2intst reg_ovf_cnt_lsch2_int_st.
func (r *RegisterIntstType) GetOvfcntlsch2intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOvfcntlsch2intstMask) != 0
}

const (
	RegisterIntstFieldOvfcntlsch3intstShift = 13
	RegisterIntstFieldOvfcntlsch3intstMask  = 0x2000
)

// GetOvfcntlsch3intst reg_ovf_cnt_lsch3_int_st.
func (r *RegisterIntstType) GetOvfcntlsch3intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOvfcntlsch3intstMask) != 0
}

const (
	RegisterIntstFieldOvfcntlsch4intstShift = 14
	RegisterIntstFieldOvfcntlsch4intstMask  = 0x4000
)

// GetOvfcntlsch4intst reg_ovf_cnt_lsch4_int_st.
func (r *RegisterIntstType) GetOvfcntlsch4intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOvfcntlsch4intstMask) != 0
}

const (
	RegisterIntstFieldOvfcntlsch5intstShift = 15
	RegisterIntstFieldOvfcntlsch5intstMask  = 0x8000
)

// GetOvfcntlsch5intst reg_ovf_cnt_lsch5_int_st.
func (r *RegisterIntstType) GetOvfcntlsch5intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOvfcntlsch5intstMask) != 0
}

// RegisterIntenaType LEDC_INT_ENA.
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
	RegisterIntenaFieldLstimer0ovfintenaShift = 0
	RegisterIntenaFieldLstimer0ovfintenaMask  = 0x1
)

// GetLstimer0ovfintena reg_lstimer0_ovf_int_ena.
func (r *RegisterIntenaType) GetLstimer0ovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldLstimer0ovfintenaMask) != 0
}

// SetLstimer0ovfintena reg_lstimer0_ovf_int_ena.
func (r *RegisterIntenaType) SetLstimer0ovfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldLstimer0ovfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldLstimer0ovfintenaMask)
	}
}

const (
	RegisterIntenaFieldLstimer1ovfintenaShift = 1
	RegisterIntenaFieldLstimer1ovfintenaMask  = 0x2
)

// GetLstimer1ovfintena reg_lstimer1_ovf_int_ena.
func (r *RegisterIntenaType) GetLstimer1ovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldLstimer1ovfintenaMask) != 0
}

// SetLstimer1ovfintena reg_lstimer1_ovf_int_ena.
func (r *RegisterIntenaType) SetLstimer1ovfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldLstimer1ovfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldLstimer1ovfintenaMask)
	}
}

const (
	RegisterIntenaFieldLstimer2ovfintenaShift = 2
	RegisterIntenaFieldLstimer2ovfintenaMask  = 0x4
)

// GetLstimer2ovfintena reg_lstimer2_ovf_int_ena.
func (r *RegisterIntenaType) GetLstimer2ovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldLstimer2ovfintenaMask) != 0
}

// SetLstimer2ovfintena reg_lstimer2_ovf_int_ena.
func (r *RegisterIntenaType) SetLstimer2ovfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldLstimer2ovfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldLstimer2ovfintenaMask)
	}
}

const (
	RegisterIntenaFieldLstimer3ovfintenaShift = 3
	RegisterIntenaFieldLstimer3ovfintenaMask  = 0x8
)

// GetLstimer3ovfintena reg_lstimer3_ovf_int_ena.
func (r *RegisterIntenaType) GetLstimer3ovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldLstimer3ovfintenaMask) != 0
}

// SetLstimer3ovfintena reg_lstimer3_ovf_int_ena.
func (r *RegisterIntenaType) SetLstimer3ovfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldLstimer3ovfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldLstimer3ovfintenaMask)
	}
}

const (
	RegisterIntenaFieldDutychngendlsch0intenaShift = 4
	RegisterIntenaFieldDutychngendlsch0intenaMask  = 0x10
)

// GetDutychngendlsch0intena reg_duty_chng_end_lsch0_int_ena.
func (r *RegisterIntenaType) GetDutychngendlsch0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDutychngendlsch0intenaMask) != 0
}

// SetDutychngendlsch0intena reg_duty_chng_end_lsch0_int_ena.
func (r *RegisterIntenaType) SetDutychngendlsch0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDutychngendlsch0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDutychngendlsch0intenaMask)
	}
}

const (
	RegisterIntenaFieldDutychngendlsch1intenaShift = 5
	RegisterIntenaFieldDutychngendlsch1intenaMask  = 0x20
)

// GetDutychngendlsch1intena reg_duty_chng_end_lsch1_int_ena.
func (r *RegisterIntenaType) GetDutychngendlsch1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDutychngendlsch1intenaMask) != 0
}

// SetDutychngendlsch1intena reg_duty_chng_end_lsch1_int_ena.
func (r *RegisterIntenaType) SetDutychngendlsch1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDutychngendlsch1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDutychngendlsch1intenaMask)
	}
}

const (
	RegisterIntenaFieldDutychngendlsch2intenaShift = 6
	RegisterIntenaFieldDutychngendlsch2intenaMask  = 0x40
)

// GetDutychngendlsch2intena reg_duty_chng_end_lsch2_int_ena.
func (r *RegisterIntenaType) GetDutychngendlsch2intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDutychngendlsch2intenaMask) != 0
}

// SetDutychngendlsch2intena reg_duty_chng_end_lsch2_int_ena.
func (r *RegisterIntenaType) SetDutychngendlsch2intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDutychngendlsch2intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDutychngendlsch2intenaMask)
	}
}

const (
	RegisterIntenaFieldDutychngendlsch3intenaShift = 7
	RegisterIntenaFieldDutychngendlsch3intenaMask  = 0x80
)

// GetDutychngendlsch3intena reg_duty_chng_end_lsch3_int_ena.
func (r *RegisterIntenaType) GetDutychngendlsch3intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDutychngendlsch3intenaMask) != 0
}

// SetDutychngendlsch3intena reg_duty_chng_end_lsch3_int_ena.
func (r *RegisterIntenaType) SetDutychngendlsch3intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDutychngendlsch3intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDutychngendlsch3intenaMask)
	}
}

const (
	RegisterIntenaFieldDutychngendlsch4intenaShift = 8
	RegisterIntenaFieldDutychngendlsch4intenaMask  = 0x100
)

// GetDutychngendlsch4intena reg_duty_chng_end_lsch4_int_ena.
func (r *RegisterIntenaType) GetDutychngendlsch4intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDutychngendlsch4intenaMask) != 0
}

// SetDutychngendlsch4intena reg_duty_chng_end_lsch4_int_ena.
func (r *RegisterIntenaType) SetDutychngendlsch4intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDutychngendlsch4intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDutychngendlsch4intenaMask)
	}
}

const (
	RegisterIntenaFieldDutychngendlsch5intenaShift = 9
	RegisterIntenaFieldDutychngendlsch5intenaMask  = 0x200
)

// GetDutychngendlsch5intena reg_duty_chng_end_lsch5_int_ena.
func (r *RegisterIntenaType) GetDutychngendlsch5intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDutychngendlsch5intenaMask) != 0
}

// SetDutychngendlsch5intena reg_duty_chng_end_lsch5_int_ena.
func (r *RegisterIntenaType) SetDutychngendlsch5intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDutychngendlsch5intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDutychngendlsch5intenaMask)
	}
}

const (
	RegisterIntenaFieldOvfcntlsch0intenaShift = 10
	RegisterIntenaFieldOvfcntlsch0intenaMask  = 0x400
)

// GetOvfcntlsch0intena reg_ovf_cnt_lsch0_int_ena.
func (r *RegisterIntenaType) GetOvfcntlsch0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOvfcntlsch0intenaMask) != 0
}

// SetOvfcntlsch0intena reg_ovf_cnt_lsch0_int_ena.
func (r *RegisterIntenaType) SetOvfcntlsch0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOvfcntlsch0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOvfcntlsch0intenaMask)
	}
}

const (
	RegisterIntenaFieldOvfcntlsch1intenaShift = 11
	RegisterIntenaFieldOvfcntlsch1intenaMask  = 0x800
)

// GetOvfcntlsch1intena reg_ovf_cnt_lsch1_int_ena.
func (r *RegisterIntenaType) GetOvfcntlsch1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOvfcntlsch1intenaMask) != 0
}

// SetOvfcntlsch1intena reg_ovf_cnt_lsch1_int_ena.
func (r *RegisterIntenaType) SetOvfcntlsch1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOvfcntlsch1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOvfcntlsch1intenaMask)
	}
}

const (
	RegisterIntenaFieldOvfcntlsch2intenaShift = 12
	RegisterIntenaFieldOvfcntlsch2intenaMask  = 0x1000
)

// GetOvfcntlsch2intena reg_ovf_cnt_lsch2_int_ena.
func (r *RegisterIntenaType) GetOvfcntlsch2intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOvfcntlsch2intenaMask) != 0
}

// SetOvfcntlsch2intena reg_ovf_cnt_lsch2_int_ena.
func (r *RegisterIntenaType) SetOvfcntlsch2intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOvfcntlsch2intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOvfcntlsch2intenaMask)
	}
}

const (
	RegisterIntenaFieldOvfcntlsch3intenaShift = 13
	RegisterIntenaFieldOvfcntlsch3intenaMask  = 0x2000
)

// GetOvfcntlsch3intena reg_ovf_cnt_lsch3_int_ena.
func (r *RegisterIntenaType) GetOvfcntlsch3intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOvfcntlsch3intenaMask) != 0
}

// SetOvfcntlsch3intena reg_ovf_cnt_lsch3_int_ena.
func (r *RegisterIntenaType) SetOvfcntlsch3intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOvfcntlsch3intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOvfcntlsch3intenaMask)
	}
}

const (
	RegisterIntenaFieldOvfcntlsch4intenaShift = 14
	RegisterIntenaFieldOvfcntlsch4intenaMask  = 0x4000
)

// GetOvfcntlsch4intena reg_ovf_cnt_lsch4_int_ena.
func (r *RegisterIntenaType) GetOvfcntlsch4intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOvfcntlsch4intenaMask) != 0
}

// SetOvfcntlsch4intena reg_ovf_cnt_lsch4_int_ena.
func (r *RegisterIntenaType) SetOvfcntlsch4intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOvfcntlsch4intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOvfcntlsch4intenaMask)
	}
}

const (
	RegisterIntenaFieldOvfcntlsch5intenaShift = 15
	RegisterIntenaFieldOvfcntlsch5intenaMask  = 0x8000
)

// GetOvfcntlsch5intena reg_ovf_cnt_lsch5_int_ena.
func (r *RegisterIntenaType) GetOvfcntlsch5intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOvfcntlsch5intenaMask) != 0
}

// SetOvfcntlsch5intena reg_ovf_cnt_lsch5_int_ena.
func (r *RegisterIntenaType) SetOvfcntlsch5intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOvfcntlsch5intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOvfcntlsch5intenaMask)
	}
}

// RegisterIntclrType LEDC_INT_CLR.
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
	RegisterIntclrFieldLstimer0ovfintclrShift = 0
	RegisterIntclrFieldLstimer0ovfintclrMask  = 0x1
)

// SetLstimer0ovfintclr reg_lstimer0_ovf_int_clr.
func (r *RegisterIntclrType) SetLstimer0ovfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldLstimer0ovfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldLstimer0ovfintclrMask)
	}
}

const (
	RegisterIntclrFieldLstimer1ovfintclrShift = 1
	RegisterIntclrFieldLstimer1ovfintclrMask  = 0x2
)

// SetLstimer1ovfintclr reg_lstimer1_ovf_int_clr.
func (r *RegisterIntclrType) SetLstimer1ovfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldLstimer1ovfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldLstimer1ovfintclrMask)
	}
}

const (
	RegisterIntclrFieldLstimer2ovfintclrShift = 2
	RegisterIntclrFieldLstimer2ovfintclrMask  = 0x4
)

// SetLstimer2ovfintclr reg_lstimer2_ovf_int_clr.
func (r *RegisterIntclrType) SetLstimer2ovfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldLstimer2ovfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldLstimer2ovfintclrMask)
	}
}

const (
	RegisterIntclrFieldLstimer3ovfintclrShift = 3
	RegisterIntclrFieldLstimer3ovfintclrMask  = 0x8
)

// SetLstimer3ovfintclr reg_lstimer3_ovf_int_clr.
func (r *RegisterIntclrType) SetLstimer3ovfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldLstimer3ovfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldLstimer3ovfintclrMask)
	}
}

const (
	RegisterIntclrFieldDutychngendlsch0intclrShift = 4
	RegisterIntclrFieldDutychngendlsch0intclrMask  = 0x10
)

// SetDutychngendlsch0intclr reg_duty_chng_end_lsch0_int_clr.
func (r *RegisterIntclrType) SetDutychngendlsch0intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDutychngendlsch0intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDutychngendlsch0intclrMask)
	}
}

const (
	RegisterIntclrFieldDutychngendlsch1intclrShift = 5
	RegisterIntclrFieldDutychngendlsch1intclrMask  = 0x20
)

// SetDutychngendlsch1intclr reg_duty_chng_end_lsch1_int_clr.
func (r *RegisterIntclrType) SetDutychngendlsch1intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDutychngendlsch1intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDutychngendlsch1intclrMask)
	}
}

const (
	RegisterIntclrFieldDutychngendlsch2intclrShift = 6
	RegisterIntclrFieldDutychngendlsch2intclrMask  = 0x40
)

// SetDutychngendlsch2intclr reg_duty_chng_end_lsch2_int_clr.
func (r *RegisterIntclrType) SetDutychngendlsch2intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDutychngendlsch2intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDutychngendlsch2intclrMask)
	}
}

const (
	RegisterIntclrFieldDutychngendlsch3intclrShift = 7
	RegisterIntclrFieldDutychngendlsch3intclrMask  = 0x80
)

// SetDutychngendlsch3intclr reg_duty_chng_end_lsch3_int_clr.
func (r *RegisterIntclrType) SetDutychngendlsch3intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDutychngendlsch3intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDutychngendlsch3intclrMask)
	}
}

const (
	RegisterIntclrFieldDutychngendlsch4intclrShift = 8
	RegisterIntclrFieldDutychngendlsch4intclrMask  = 0x100
)

// SetDutychngendlsch4intclr reg_duty_chng_end_lsch4_int_clr.
func (r *RegisterIntclrType) SetDutychngendlsch4intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDutychngendlsch4intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDutychngendlsch4intclrMask)
	}
}

const (
	RegisterIntclrFieldDutychngendlsch5intclrShift = 9
	RegisterIntclrFieldDutychngendlsch5intclrMask  = 0x200
)

// SetDutychngendlsch5intclr reg_duty_chng_end_lsch5_int_clr.
func (r *RegisterIntclrType) SetDutychngendlsch5intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDutychngendlsch5intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDutychngendlsch5intclrMask)
	}
}

const (
	RegisterIntclrFieldOvfcntlsch0intclrShift = 10
	RegisterIntclrFieldOvfcntlsch0intclrMask  = 0x400
)

// SetOvfcntlsch0intclr reg_ovf_cnt_lsch0_int_clr.
func (r *RegisterIntclrType) SetOvfcntlsch0intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOvfcntlsch0intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOvfcntlsch0intclrMask)
	}
}

const (
	RegisterIntclrFieldOvfcntlsch1intclrShift = 11
	RegisterIntclrFieldOvfcntlsch1intclrMask  = 0x800
)

// SetOvfcntlsch1intclr reg_ovf_cnt_lsch1_int_clr.
func (r *RegisterIntclrType) SetOvfcntlsch1intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOvfcntlsch1intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOvfcntlsch1intclrMask)
	}
}

const (
	RegisterIntclrFieldOvfcntlsch2intclrShift = 12
	RegisterIntclrFieldOvfcntlsch2intclrMask  = 0x1000
)

// SetOvfcntlsch2intclr reg_ovf_cnt_lsch2_int_clr.
func (r *RegisterIntclrType) SetOvfcntlsch2intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOvfcntlsch2intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOvfcntlsch2intclrMask)
	}
}

const (
	RegisterIntclrFieldOvfcntlsch3intclrShift = 13
	RegisterIntclrFieldOvfcntlsch3intclrMask  = 0x2000
)

// SetOvfcntlsch3intclr reg_ovf_cnt_lsch3_int_clr.
func (r *RegisterIntclrType) SetOvfcntlsch3intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOvfcntlsch3intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOvfcntlsch3intclrMask)
	}
}

const (
	RegisterIntclrFieldOvfcntlsch4intclrShift = 14
	RegisterIntclrFieldOvfcntlsch4intclrMask  = 0x4000
)

// SetOvfcntlsch4intclr reg_ovf_cnt_lsch4_int_clr.
func (r *RegisterIntclrType) SetOvfcntlsch4intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOvfcntlsch4intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOvfcntlsch4intclrMask)
	}
}

const (
	RegisterIntclrFieldOvfcntlsch5intclrShift = 15
	RegisterIntclrFieldOvfcntlsch5intclrMask  = 0x8000
)

// SetOvfcntlsch5intclr reg_ovf_cnt_lsch5_int_clr.
func (r *RegisterIntclrType) SetOvfcntlsch5intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOvfcntlsch5intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOvfcntlsch5intclrMask)
	}
}

// RegisterConfType LEDC_CONF.
type RegisterConfType uint32

func (r *RegisterConfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterConfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterConfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterConfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterConfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterConfFieldApbclkselShift = 0
	RegisterConfFieldApbclkselMask  = 0x3
)

// GetApbclksel reg_apb_clk_sel.
func (r *RegisterConfType) GetApbclksel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldApbclkselMask) >> RegisterConfFieldApbclkselShift)
}

// SetApbclksel reg_apb_clk_sel.
func (r *RegisterConfType) SetApbclksel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldApbclkselMask)|(uint32(value)<<RegisterConfFieldApbclkselShift))
}

const (
	RegisterConfFieldClkenShift = 31
	RegisterConfFieldClkenMask  = 0x80000000
)

// GetClken reg_clk_en.
func (r *RegisterConfType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldClkenMask) != 0
}

// SetClken reg_clk_en.
func (r *RegisterConfType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldClkenMask)
	}
}

// RegisterDateType LEDC_DATE.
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
	RegisterDateFieldLedcdateShift = 0
	RegisterDateFieldLedcdateMask  = 0xffffffff
)

// GetLedcdate reg_ledc_date.
func (r *RegisterDateType) GetLedcdate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldLedcdateMask) >> RegisterDateFieldLedcdateShift)
}

// SetLedcdate reg_ledc_date.
func (r *RegisterDateType) SetLedcdate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldLedcdateMask)|(uint32(value)<<RegisterDateFieldLedcdateShift))
}
