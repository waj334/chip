//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package ledc

import (
	"unsafe"
	"volatile"
)

var (
	Ledc = (*_ledc)(unsafe.Pointer(uintptr(0x60019000)))
)

type _ledc struct {
	Chconf0   [8]RegisterChconf0Type
	_         [128]byte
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

// RegisterChconf0Type Configuration register 0 for channel %s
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

// GetTimersel This field is used to select one of timers for channel %s. 0: select timer0 1: select timer1 2: select timer2 3: select timer3
func (r *RegisterChconf0Type) GetTimersel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChconf0FieldTimerselMask) >> RegisterChconf0FieldTimerselShift)
}

// SetTimersel This field is used to select one of timers for channel %s. 0: select timer0 1: select timer1 2: select timer2 3: select timer3
func (r *RegisterChconf0Type) SetTimersel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChconf0FieldTimerselMask)|(uint32(value)<<RegisterChconf0FieldTimerselShift))
}

const (
	RegisterChconf0FieldSigoutenShift = 2
	RegisterChconf0FieldSigoutenMask  = 0x4
)

// GetSigouten Set this bit to enable signal output on channel %s.
func (r *RegisterChconf0Type) GetSigouten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChconf0FieldSigoutenMask) != 0
}

// SetSigouten Set this bit to enable signal output on channel %s.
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

// GetIdlelv This bit is used to control the output value when channel %s is inactive (when LEDC_SIG_OUT_EN_CH%s is 0).
func (r *RegisterChconf0Type) GetIdlelv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChconf0FieldIdlelvMask) != 0
}

// SetIdlelv This bit is used to control the output value when channel %s is inactive (when LEDC_SIG_OUT_EN_CH%s is 0).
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

// SetParaup This bit is used to update LEDC_HPOINT_CH%s, LEDC_DUTY_START_CH%s, LEDC_SIG_OUT_EN_CH%s, LEDC_TIMER_SEL_CH%s, LEDC_DUTY_NUM_CH%s, LEDC_DUTY_CYCLE_CH%s, LEDC_DUTY_SCALE_CH%s, LEDC_DUTY_INC_CH%s, and LEDC_OVF_CNT_EN_CH%s fields for channel %s, and will be automatically cleared by hardware.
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

// GetOvfnum This register is used to configure the maximum times of overflow minus 1. The LEDC_OVF_CNT_CH%s_INT interrupt will be triggered when channel %s overflows for (LEDC_OVF_NUM_CH%s + 1) times.
func (r *RegisterChconf0Type) GetOvfnum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChconf0FieldOvfnumMask) >> RegisterChconf0FieldOvfnumShift)
}

// SetOvfnum This register is used to configure the maximum times of overflow minus 1. The LEDC_OVF_CNT_CH%s_INT interrupt will be triggered when channel %s overflows for (LEDC_OVF_NUM_CH%s + 1) times.
func (r *RegisterChconf0Type) SetOvfnum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChconf0FieldOvfnumMask)|(uint32(value)<<RegisterChconf0FieldOvfnumShift))
}

const (
	RegisterChconf0FieldOvfcntenShift = 15
	RegisterChconf0FieldOvfcntenMask  = 0x8000
)

// GetOvfcnten This bit is used to enable the ovf_cnt of channel %s.
func (r *RegisterChconf0Type) GetOvfcnten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChconf0FieldOvfcntenMask) != 0
}

// SetOvfcnten This bit is used to enable the ovf_cnt of channel %s.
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

// SetOvfcntreset Set this bit to reset the ovf_cnt of channel %s.
func (r *RegisterChconf0Type) SetOvfcntreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChconf0FieldOvfcntresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChconf0FieldOvfcntresetMask)
	}
}

const (
	RegisterChconf0FieldOvfcntresetstShift = 17
	RegisterChconf0FieldOvfcntresetstMask  = 0x20000
)

// GetOvfcntresetst This is the status bit of LEDC_OVF_CNT_RESET_CH%s.
func (r *RegisterChconf0Type) GetOvfcntresetst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChconf0FieldOvfcntresetstMask) != 0
}

// SetOvfcntresetst This is the status bit of LEDC_OVF_CNT_RESET_CH%s.
func (r *RegisterChconf0Type) SetOvfcntresetst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChconf0FieldOvfcntresetstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChconf0FieldOvfcntresetstMask)
	}
}

// RegisterChhpointType High point register for channel %s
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

// GetHpoint The output value changes to high when the selected timers has reached the value specified by this register.
func (r *RegisterChhpointType) GetHpoint() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChhpointFieldHpointMask) >> RegisterChhpointFieldHpointShift)
}

// SetHpoint The output value changes to high when the selected timers has reached the value specified by this register.
func (r *RegisterChhpointType) SetHpoint(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChhpointFieldHpointMask)|(uint32(value)<<RegisterChhpointFieldHpointShift))
}

// RegisterChdutyType Initial duty cycle for channel %s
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

// GetDuty This register is used to change the output duty by controlling the Lpoint. The output value turns to low when the selected timers has reached the Lpoint.
func (r *RegisterChdutyType) GetDuty() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterChdutyFieldDutyMask) >> RegisterChdutyFieldDutyShift)
}

// SetDuty This register is used to change the output duty by controlling the Lpoint. The output value turns to low when the selected timers has reached the Lpoint.
func (r *RegisterChdutyType) SetDuty(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChdutyFieldDutyMask)|(uint32(value)<<RegisterChdutyFieldDutyShift))
}

// RegisterChconf1Type Configuration register 1 for channel %s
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

// GetDutyscale This register is used to configure the changing step scale of duty on channel %s.
func (r *RegisterChconf1Type) GetDutyscale() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChconf1FieldDutyscaleMask) >> RegisterChconf1FieldDutyscaleShift)
}

// SetDutyscale This register is used to configure the changing step scale of duty on channel %s.
func (r *RegisterChconf1Type) SetDutyscale(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChconf1FieldDutyscaleMask)|(uint32(value)<<RegisterChconf1FieldDutyscaleShift))
}

const (
	RegisterChconf1FieldDutycycleShift = 10
	RegisterChconf1FieldDutycycleMask  = 0xffc00
)

// GetDutycycle The duty will change every LEDC_DUTY_CYCLE_CH%s on channel %s.
func (r *RegisterChconf1Type) GetDutycycle() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChconf1FieldDutycycleMask) >> RegisterChconf1FieldDutycycleShift)
}

// SetDutycycle The duty will change every LEDC_DUTY_CYCLE_CH%s on channel %s.
func (r *RegisterChconf1Type) SetDutycycle(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChconf1FieldDutycycleMask)|(uint32(value)<<RegisterChconf1FieldDutycycleShift))
}

const (
	RegisterChconf1FieldDutynumShift = 20
	RegisterChconf1FieldDutynumMask  = 0x3ff00000
)

// GetDutynum This register is used to control the number of times the duty cycle will be changed.
func (r *RegisterChconf1Type) GetDutynum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChconf1FieldDutynumMask) >> RegisterChconf1FieldDutynumShift)
}

// SetDutynum This register is used to control the number of times the duty cycle will be changed.
func (r *RegisterChconf1Type) SetDutynum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChconf1FieldDutynumMask)|(uint32(value)<<RegisterChconf1FieldDutynumShift))
}

const (
	RegisterChconf1FieldDutyincShift = 30
	RegisterChconf1FieldDutyincMask  = 0x40000000
)

// GetDutyinc This register is used to increase or decrease the duty of output signal on channel %s. 1: Increase; 0: Decrease.
func (r *RegisterChconf1Type) GetDutyinc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChconf1FieldDutyincMask) != 0
}

// SetDutyinc This register is used to increase or decrease the duty of output signal on channel %s. 1: Increase; 0: Decrease.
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

// GetDutystart Other configured fields in LEDC_CH%s_CONF1_REG will start to take effect when this bit is set to 1.
func (r *RegisterChconf1Type) GetDutystart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterChconf1FieldDutystartMask) != 0
}

// SetDutystart Other configured fields in LEDC_CH%s_CONF1_REG will start to take effect when this bit is set to 1.
func (r *RegisterChconf1Type) SetDutystart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterChconf1FieldDutystartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterChconf1FieldDutystartMask)
	}
}

// RegisterChdutyrType Current duty cycle for channel %s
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

// GetDutyr This register stores the current duty of output signal on channel %s.
func (r *RegisterChdutyrType) GetDutyr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterChdutyrFieldDutyrMask) >> RegisterChdutyrFieldDutyrShift)
}

// RegisterTimerconfType Timer %s configuration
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

// GetDutyres This register is used to control the range of the counter in timer %s.
func (r *RegisterTimerconfType) GetDutyres() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimerconfFieldDutyresMask) >> RegisterTimerconfFieldDutyresShift)
}

// SetDutyres This register is used to control the range of the counter in timer %s.
func (r *RegisterTimerconfType) SetDutyres(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimerconfFieldDutyresMask)|(uint32(value)<<RegisterTimerconfFieldDutyresShift))
}

const (
	RegisterTimerconfFieldClkdivShift = 4
	RegisterTimerconfFieldClkdivMask  = 0x3ffff0
)

// GetClkdiv This register is used to configure the divisor for the divider in timer %s. The least significant eight bits represent the fractional part.
func (r *RegisterTimerconfType) GetClkdiv() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTimerconfFieldClkdivMask) >> RegisterTimerconfFieldClkdivShift)
}

// SetClkdiv This register is used to configure the divisor for the divider in timer %s. The least significant eight bits represent the fractional part.
func (r *RegisterTimerconfType) SetClkdiv(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimerconfFieldClkdivMask)|(uint32(value)<<RegisterTimerconfFieldClkdivShift))
}

const (
	RegisterTimerconfFieldPauseShift = 22
	RegisterTimerconfFieldPauseMask  = 0x400000
)

// GetPause This bit is used to suspend the counter in timer %s.
func (r *RegisterTimerconfType) GetPause() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimerconfFieldPauseMask) != 0
}

// SetPause This bit is used to suspend the counter in timer %s.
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

// GetRst This bit is used to reset timer %s. The counter will show 0 after reset.
func (r *RegisterTimerconfType) GetRst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimerconfFieldRstMask) != 0
}

// SetRst This bit is used to reset timer %s. The counter will show 0 after reset.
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

// GetTicksel This bit is used to select clock for timer %s. When this bit is set to 1 LEDC_APB_CLK_SEL[1:0] should be 1, otherwise the timer clock may be not accurate. 1'h0: SLOW_CLK 1'h1: REF_TICK
func (r *RegisterTimerconfType) GetTicksel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimerconfFieldTickselMask) != 0
}

// SetTicksel This bit is used to select clock for timer %s. When this bit is set to 1 LEDC_APB_CLK_SEL[1:0] should be 1, otherwise the timer clock may be not accurate. 1'h0: SLOW_CLK 1'h1: REF_TICK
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

// SetParaup Set this bit to update LEDC_CLK_DIV_TIMER%s and LEDC_TIMER%s_DUTY_RES.
func (r *RegisterTimerconfType) SetParaup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimerconfFieldParaupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimerconfFieldParaupMask)
	}
}

// RegisterTimervalueType Timer %s current counter value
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

// GetCnt This register stores the current counter value of timer %s.
func (r *RegisterTimervalueType) GetCnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTimervalueFieldCntMask) >> RegisterTimervalueFieldCntShift)
}

// RegisterIntrawType Raw interrupt status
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
	RegisterIntrawFieldTimer0ovfintrawShift = 0
	RegisterIntrawFieldTimer0ovfintrawMask  = 0x1
)

// GetTimer0ovfintraw Triggered when the timer0 has reached its maximum counter value.
func (r *RegisterIntrawType) GetTimer0ovfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTimer0ovfintrawMask) != 0
}

// SetTimer0ovfintraw Triggered when the timer0 has reached its maximum counter value.
func (r *RegisterIntrawType) SetTimer0ovfintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldTimer0ovfintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldTimer0ovfintrawMask)
	}
}

const (
	RegisterIntrawFieldTimer1ovfintrawShift = 1
	RegisterIntrawFieldTimer1ovfintrawMask  = 0x2
)

// GetTimer1ovfintraw Triggered when the timer1 has reached its maximum counter value.
func (r *RegisterIntrawType) GetTimer1ovfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTimer1ovfintrawMask) != 0
}

// SetTimer1ovfintraw Triggered when the timer1 has reached its maximum counter value.
func (r *RegisterIntrawType) SetTimer1ovfintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldTimer1ovfintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldTimer1ovfintrawMask)
	}
}

const (
	RegisterIntrawFieldTimer2ovfintrawShift = 2
	RegisterIntrawFieldTimer2ovfintrawMask  = 0x4
)

// GetTimer2ovfintraw Triggered when the timer2 has reached its maximum counter value.
func (r *RegisterIntrawType) GetTimer2ovfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTimer2ovfintrawMask) != 0
}

// SetTimer2ovfintraw Triggered when the timer2 has reached its maximum counter value.
func (r *RegisterIntrawType) SetTimer2ovfintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldTimer2ovfintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldTimer2ovfintrawMask)
	}
}

const (
	RegisterIntrawFieldTimer3ovfintrawShift = 3
	RegisterIntrawFieldTimer3ovfintrawMask  = 0x8
)

// GetTimer3ovfintraw Triggered when the timer3 has reached its maximum counter value.
func (r *RegisterIntrawType) GetTimer3ovfintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTimer3ovfintrawMask) != 0
}

// SetTimer3ovfintraw Triggered when the timer3 has reached its maximum counter value.
func (r *RegisterIntrawType) SetTimer3ovfintraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldTimer3ovfintrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldTimer3ovfintrawMask)
	}
}

const (
	RegisterIntrawFieldDutychngendch0intrawShift = 4
	RegisterIntrawFieldDutychngendch0intrawMask  = 0x10
)

// GetDutychngendch0intraw Interrupt raw bit for channel 0. Triggered when the gradual change of duty has finished.
func (r *RegisterIntrawType) GetDutychngendch0intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDutychngendch0intrawMask) != 0
}

// SetDutychngendch0intraw Interrupt raw bit for channel 0. Triggered when the gradual change of duty has finished.
func (r *RegisterIntrawType) SetDutychngendch0intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldDutychngendch0intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldDutychngendch0intrawMask)
	}
}

const (
	RegisterIntrawFieldDutychngendch1intrawShift = 5
	RegisterIntrawFieldDutychngendch1intrawMask  = 0x20
)

// GetDutychngendch1intraw Interrupt raw bit for channel 1. Triggered when the gradual change of duty has finished.
func (r *RegisterIntrawType) GetDutychngendch1intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDutychngendch1intrawMask) != 0
}

// SetDutychngendch1intraw Interrupt raw bit for channel 1. Triggered when the gradual change of duty has finished.
func (r *RegisterIntrawType) SetDutychngendch1intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldDutychngendch1intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldDutychngendch1intrawMask)
	}
}

const (
	RegisterIntrawFieldDutychngendch2intrawShift = 6
	RegisterIntrawFieldDutychngendch2intrawMask  = 0x40
)

// GetDutychngendch2intraw Interrupt raw bit for channel 2. Triggered when the gradual change of duty has finished.
func (r *RegisterIntrawType) GetDutychngendch2intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDutychngendch2intrawMask) != 0
}

// SetDutychngendch2intraw Interrupt raw bit for channel 2. Triggered when the gradual change of duty has finished.
func (r *RegisterIntrawType) SetDutychngendch2intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldDutychngendch2intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldDutychngendch2intrawMask)
	}
}

const (
	RegisterIntrawFieldDutychngendch3intrawShift = 7
	RegisterIntrawFieldDutychngendch3intrawMask  = 0x80
)

// GetDutychngendch3intraw Interrupt raw bit for channel 3. Triggered when the gradual change of duty has finished.
func (r *RegisterIntrawType) GetDutychngendch3intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDutychngendch3intrawMask) != 0
}

// SetDutychngendch3intraw Interrupt raw bit for channel 3. Triggered when the gradual change of duty has finished.
func (r *RegisterIntrawType) SetDutychngendch3intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldDutychngendch3intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldDutychngendch3intrawMask)
	}
}

const (
	RegisterIntrawFieldDutychngendch4intrawShift = 8
	RegisterIntrawFieldDutychngendch4intrawMask  = 0x100
)

// GetDutychngendch4intraw Interrupt raw bit for channel 4. Triggered when the gradual change of duty has finished.
func (r *RegisterIntrawType) GetDutychngendch4intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDutychngendch4intrawMask) != 0
}

// SetDutychngendch4intraw Interrupt raw bit for channel 4. Triggered when the gradual change of duty has finished.
func (r *RegisterIntrawType) SetDutychngendch4intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldDutychngendch4intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldDutychngendch4intrawMask)
	}
}

const (
	RegisterIntrawFieldDutychngendch5intrawShift = 9
	RegisterIntrawFieldDutychngendch5intrawMask  = 0x200
)

// GetDutychngendch5intraw Interrupt raw bit for channel 5. Triggered when the gradual change of duty has finished.
func (r *RegisterIntrawType) GetDutychngendch5intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDutychngendch5intrawMask) != 0
}

// SetDutychngendch5intraw Interrupt raw bit for channel 5. Triggered when the gradual change of duty has finished.
func (r *RegisterIntrawType) SetDutychngendch5intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldDutychngendch5intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldDutychngendch5intrawMask)
	}
}

const (
	RegisterIntrawFieldDutychngendch6intrawShift = 10
	RegisterIntrawFieldDutychngendch6intrawMask  = 0x400
)

// GetDutychngendch6intraw Interrupt raw bit for channel 6. Triggered when the gradual change of duty has finished.
func (r *RegisterIntrawType) GetDutychngendch6intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDutychngendch6intrawMask) != 0
}

// SetDutychngendch6intraw Interrupt raw bit for channel 6. Triggered when the gradual change of duty has finished.
func (r *RegisterIntrawType) SetDutychngendch6intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldDutychngendch6intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldDutychngendch6intrawMask)
	}
}

const (
	RegisterIntrawFieldDutychngendch7intrawShift = 11
	RegisterIntrawFieldDutychngendch7intrawMask  = 0x800
)

// GetDutychngendch7intraw Interrupt raw bit for channel 7. Triggered when the gradual change of duty has finished.
func (r *RegisterIntrawType) GetDutychngendch7intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldDutychngendch7intrawMask) != 0
}

// SetDutychngendch7intraw Interrupt raw bit for channel 7. Triggered when the gradual change of duty has finished.
func (r *RegisterIntrawType) SetDutychngendch7intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldDutychngendch7intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldDutychngendch7intrawMask)
	}
}

const (
	RegisterIntrawFieldOvfcntch0intrawShift = 12
	RegisterIntrawFieldOvfcntch0intrawMask  = 0x1000
)

// GetOvfcntch0intraw Interrupt raw bit for channel 0. Triggered when the ovf_cnt has reached the value specified by LEDC_OVF_NUM_CH0.
func (r *RegisterIntrawType) GetOvfcntch0intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOvfcntch0intrawMask) != 0
}

// SetOvfcntch0intraw Interrupt raw bit for channel 0. Triggered when the ovf_cnt has reached the value specified by LEDC_OVF_NUM_CH0.
func (r *RegisterIntrawType) SetOvfcntch0intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldOvfcntch0intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldOvfcntch0intrawMask)
	}
}

const (
	RegisterIntrawFieldOvfcntch1intrawShift = 13
	RegisterIntrawFieldOvfcntch1intrawMask  = 0x2000
)

// GetOvfcntch1intraw Interrupt raw bit for channel 1. Triggered when the ovf_cnt has reached the value specified by LEDC_OVF_NUM_CH1.
func (r *RegisterIntrawType) GetOvfcntch1intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOvfcntch1intrawMask) != 0
}

// SetOvfcntch1intraw Interrupt raw bit for channel 1. Triggered when the ovf_cnt has reached the value specified by LEDC_OVF_NUM_CH1.
func (r *RegisterIntrawType) SetOvfcntch1intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldOvfcntch1intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldOvfcntch1intrawMask)
	}
}

const (
	RegisterIntrawFieldOvfcntch2intrawShift = 14
	RegisterIntrawFieldOvfcntch2intrawMask  = 0x4000
)

// GetOvfcntch2intraw Interrupt raw bit for channel 2. Triggered when the ovf_cnt has reached the value specified by LEDC_OVF_NUM_CH2.
func (r *RegisterIntrawType) GetOvfcntch2intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOvfcntch2intrawMask) != 0
}

// SetOvfcntch2intraw Interrupt raw bit for channel 2. Triggered when the ovf_cnt has reached the value specified by LEDC_OVF_NUM_CH2.
func (r *RegisterIntrawType) SetOvfcntch2intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldOvfcntch2intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldOvfcntch2intrawMask)
	}
}

const (
	RegisterIntrawFieldOvfcntch3intrawShift = 15
	RegisterIntrawFieldOvfcntch3intrawMask  = 0x8000
)

// GetOvfcntch3intraw Interrupt raw bit for channel 3. Triggered when the ovf_cnt has reached the value specified by LEDC_OVF_NUM_CH3.
func (r *RegisterIntrawType) GetOvfcntch3intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOvfcntch3intrawMask) != 0
}

// SetOvfcntch3intraw Interrupt raw bit for channel 3. Triggered when the ovf_cnt has reached the value specified by LEDC_OVF_NUM_CH3.
func (r *RegisterIntrawType) SetOvfcntch3intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldOvfcntch3intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldOvfcntch3intrawMask)
	}
}

const (
	RegisterIntrawFieldOvfcntch4intrawShift = 16
	RegisterIntrawFieldOvfcntch4intrawMask  = 0x10000
)

// GetOvfcntch4intraw Interrupt raw bit for channel 4. Triggered when the ovf_cnt has reached the value specified by LEDC_OVF_NUM_CH4.
func (r *RegisterIntrawType) GetOvfcntch4intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOvfcntch4intrawMask) != 0
}

// SetOvfcntch4intraw Interrupt raw bit for channel 4. Triggered when the ovf_cnt has reached the value specified by LEDC_OVF_NUM_CH4.
func (r *RegisterIntrawType) SetOvfcntch4intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldOvfcntch4intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldOvfcntch4intrawMask)
	}
}

const (
	RegisterIntrawFieldOvfcntch5intrawShift = 17
	RegisterIntrawFieldOvfcntch5intrawMask  = 0x20000
)

// GetOvfcntch5intraw Interrupt raw bit for channel 5. Triggered when the ovf_cnt has reached the value specified by LEDC_OVF_NUM_CH5.
func (r *RegisterIntrawType) GetOvfcntch5intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOvfcntch5intrawMask) != 0
}

// SetOvfcntch5intraw Interrupt raw bit for channel 5. Triggered when the ovf_cnt has reached the value specified by LEDC_OVF_NUM_CH5.
func (r *RegisterIntrawType) SetOvfcntch5intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldOvfcntch5intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldOvfcntch5intrawMask)
	}
}

const (
	RegisterIntrawFieldOvfcntch6intrawShift = 18
	RegisterIntrawFieldOvfcntch6intrawMask  = 0x40000
)

// GetOvfcntch6intraw Interrupt raw bit for channel 6. Triggered when the ovf_cnt has reached the value specified by LEDC_OVF_NUM_CH6.
func (r *RegisterIntrawType) GetOvfcntch6intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOvfcntch6intrawMask) != 0
}

// SetOvfcntch6intraw Interrupt raw bit for channel 6. Triggered when the ovf_cnt has reached the value specified by LEDC_OVF_NUM_CH6.
func (r *RegisterIntrawType) SetOvfcntch6intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldOvfcntch6intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldOvfcntch6intrawMask)
	}
}

const (
	RegisterIntrawFieldOvfcntch7intrawShift = 19
	RegisterIntrawFieldOvfcntch7intrawMask  = 0x80000
)

// GetOvfcntch7intraw Interrupt raw bit for channel 7. Triggered when the ovf_cnt has reached the value specified by LEDC_OVF_NUM_CH7.
func (r *RegisterIntrawType) GetOvfcntch7intraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldOvfcntch7intrawMask) != 0
}

// SetOvfcntch7intraw Interrupt raw bit for channel 7. Triggered when the ovf_cnt has reached the value specified by LEDC_OVF_NUM_CH7.
func (r *RegisterIntrawType) SetOvfcntch7intraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntrawFieldOvfcntch7intrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntrawFieldOvfcntch7intrawMask)
	}
}

// RegisterIntstType Masked interrupt status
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
	RegisterIntstFieldTimer0ovfintstShift = 0
	RegisterIntstFieldTimer0ovfintstMask  = 0x1
)

// GetTimer0ovfintst This is the masked interrupt status bit for the LEDC_TIMER0_OVF_INT interrupt when LEDC_TIMER0_OVF_INT_ENA is set to 1.
func (r *RegisterIntstType) GetTimer0ovfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTimer0ovfintstMask) != 0
}

const (
	RegisterIntstFieldTimer1ovfintstShift = 1
	RegisterIntstFieldTimer1ovfintstMask  = 0x2
)

// GetTimer1ovfintst This is the masked interrupt status bit for the LEDC_TIMER1_OVF_INT interrupt when LEDC_TIMER1_OVF_INT_ENA is set to 1.
func (r *RegisterIntstType) GetTimer1ovfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTimer1ovfintstMask) != 0
}

const (
	RegisterIntstFieldTimer2ovfintstShift = 2
	RegisterIntstFieldTimer2ovfintstMask  = 0x4
)

// GetTimer2ovfintst This is the masked interrupt status bit for the LEDC_TIMER2_OVF_INT interrupt when LEDC_TIMER2_OVF_INT_ENA is set to 1.
func (r *RegisterIntstType) GetTimer2ovfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTimer2ovfintstMask) != 0
}

const (
	RegisterIntstFieldTimer3ovfintstShift = 3
	RegisterIntstFieldTimer3ovfintstMask  = 0x8
)

// GetTimer3ovfintst This is the masked interrupt status bit for the LEDC_TIMER3_OVF_INT interrupt when LEDC_TIMER3_OVF_INT_ENA is set to 1.
func (r *RegisterIntstType) GetTimer3ovfintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTimer3ovfintstMask) != 0
}

const (
	RegisterIntstFieldDutychngendch0intstShift = 4
	RegisterIntstFieldDutychngendch0intstMask  = 0x10
)

// GetDutychngendch0intst This is the masked interrupt status bit for the LEDC_DUTY_CHNG_END_CH0_INT interrupt when LEDC_DUTY_CHNG_END_CH0_INT_ENAIS set to 1.
func (r *RegisterIntstType) GetDutychngendch0intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDutychngendch0intstMask) != 0
}

const (
	RegisterIntstFieldDutychngendch1intstShift = 5
	RegisterIntstFieldDutychngendch1intstMask  = 0x20
)

// GetDutychngendch1intst This is the masked interrupt status bit for the LEDC_DUTY_CHNG_END_CH1_INT interrupt when LEDC_DUTY_CHNG_END_CH1_INT_ENAIS set to 1.
func (r *RegisterIntstType) GetDutychngendch1intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDutychngendch1intstMask) != 0
}

const (
	RegisterIntstFieldDutychngendch2intstShift = 6
	RegisterIntstFieldDutychngendch2intstMask  = 0x40
)

// GetDutychngendch2intst This is the masked interrupt status bit for the LEDC_DUTY_CHNG_END_CH2_INT interrupt when LEDC_DUTY_CHNG_END_CH2_INT_ENAIS set to 1.
func (r *RegisterIntstType) GetDutychngendch2intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDutychngendch2intstMask) != 0
}

const (
	RegisterIntstFieldDutychngendch3intstShift = 7
	RegisterIntstFieldDutychngendch3intstMask  = 0x80
)

// GetDutychngendch3intst This is the masked interrupt status bit for the LEDC_DUTY_CHNG_END_CH3_INT interrupt when LEDC_DUTY_CHNG_END_CH3_INT_ENAIS set to 1.
func (r *RegisterIntstType) GetDutychngendch3intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDutychngendch3intstMask) != 0
}

const (
	RegisterIntstFieldDutychngendch4intstShift = 8
	RegisterIntstFieldDutychngendch4intstMask  = 0x100
)

// GetDutychngendch4intst This is the masked interrupt status bit for the LEDC_DUTY_CHNG_END_CH4_INT interrupt when LEDC_DUTY_CHNG_END_CH4_INT_ENAIS set to 1.
func (r *RegisterIntstType) GetDutychngendch4intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDutychngendch4intstMask) != 0
}

const (
	RegisterIntstFieldDutychngendch5intstShift = 9
	RegisterIntstFieldDutychngendch5intstMask  = 0x200
)

// GetDutychngendch5intst This is the masked interrupt status bit for the LEDC_DUTY_CHNG_END_CH5_INT interrupt when LEDC_DUTY_CHNG_END_CH5_INT_ENAIS set to 1.
func (r *RegisterIntstType) GetDutychngendch5intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDutychngendch5intstMask) != 0
}

const (
	RegisterIntstFieldDutychngendch6intstShift = 10
	RegisterIntstFieldDutychngendch6intstMask  = 0x400
)

// GetDutychngendch6intst This is the masked interrupt status bit for the LEDC_DUTY_CHNG_END_CH6_INT interrupt when LEDC_DUTY_CHNG_END_CH6_INT_ENAIS set to 1.
func (r *RegisterIntstType) GetDutychngendch6intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDutychngendch6intstMask) != 0
}

const (
	RegisterIntstFieldDutychngendch7intstShift = 11
	RegisterIntstFieldDutychngendch7intstMask  = 0x800
)

// GetDutychngendch7intst This is the masked interrupt status bit for the LEDC_DUTY_CHNG_END_CH7_INT interrupt when LEDC_DUTY_CHNG_END_CH7_INT_ENAIS set to 1.
func (r *RegisterIntstType) GetDutychngendch7intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldDutychngendch7intstMask) != 0
}

const (
	RegisterIntstFieldOvfcntch0intstShift = 12
	RegisterIntstFieldOvfcntch0intstMask  = 0x1000
)

// GetOvfcntch0intst This is the masked interrupt status bit for the LEDC_OVF_CNT_CH0_INT interrupt when LEDC_OVF_CNT_CH0_INT_ENA is set to 1.
func (r *RegisterIntstType) GetOvfcntch0intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOvfcntch0intstMask) != 0
}

const (
	RegisterIntstFieldOvfcntch1intstShift = 13
	RegisterIntstFieldOvfcntch1intstMask  = 0x2000
)

// GetOvfcntch1intst This is the masked interrupt status bit for the LEDC_OVF_CNT_CH1_INT interrupt when LEDC_OVF_CNT_CH1_INT_ENA is set to 1.
func (r *RegisterIntstType) GetOvfcntch1intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOvfcntch1intstMask) != 0
}

const (
	RegisterIntstFieldOvfcntch2intstShift = 14
	RegisterIntstFieldOvfcntch2intstMask  = 0x4000
)

// GetOvfcntch2intst This is the masked interrupt status bit for the LEDC_OVF_CNT_CH2_INT interrupt when LEDC_OVF_CNT_CH2_INT_ENA is set to 1.
func (r *RegisterIntstType) GetOvfcntch2intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOvfcntch2intstMask) != 0
}

const (
	RegisterIntstFieldOvfcntch3intstShift = 15
	RegisterIntstFieldOvfcntch3intstMask  = 0x8000
)

// GetOvfcntch3intst This is the masked interrupt status bit for the LEDC_OVF_CNT_CH3_INT interrupt when LEDC_OVF_CNT_CH3_INT_ENA is set to 1.
func (r *RegisterIntstType) GetOvfcntch3intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOvfcntch3intstMask) != 0
}

const (
	RegisterIntstFieldOvfcntch4intstShift = 16
	RegisterIntstFieldOvfcntch4intstMask  = 0x10000
)

// GetOvfcntch4intst This is the masked interrupt status bit for the LEDC_OVF_CNT_CH4_INT interrupt when LEDC_OVF_CNT_CH4_INT_ENA is set to 1.
func (r *RegisterIntstType) GetOvfcntch4intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOvfcntch4intstMask) != 0
}

const (
	RegisterIntstFieldOvfcntch5intstShift = 17
	RegisterIntstFieldOvfcntch5intstMask  = 0x20000
)

// GetOvfcntch5intst This is the masked interrupt status bit for the LEDC_OVF_CNT_CH5_INT interrupt when LEDC_OVF_CNT_CH5_INT_ENA is set to 1.
func (r *RegisterIntstType) GetOvfcntch5intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOvfcntch5intstMask) != 0
}

const (
	RegisterIntstFieldOvfcntch6intstShift = 18
	RegisterIntstFieldOvfcntch6intstMask  = 0x40000
)

// GetOvfcntch6intst This is the masked interrupt status bit for the LEDC_OVF_CNT_CH6_INT interrupt when LEDC_OVF_CNT_CH6_INT_ENA is set to 1.
func (r *RegisterIntstType) GetOvfcntch6intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOvfcntch6intstMask) != 0
}

const (
	RegisterIntstFieldOvfcntch7intstShift = 19
	RegisterIntstFieldOvfcntch7intstMask  = 0x80000
)

// GetOvfcntch7intst This is the masked interrupt status bit for the LEDC_OVF_CNT_CH7_INT interrupt when LEDC_OVF_CNT_CH7_INT_ENA is set to 1.
func (r *RegisterIntstType) GetOvfcntch7intst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldOvfcntch7intstMask) != 0
}

// RegisterIntenaType Interrupt enable bits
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
	RegisterIntenaFieldTimer0ovfintenaShift = 0
	RegisterIntenaFieldTimer0ovfintenaMask  = 0x1
)

// GetTimer0ovfintena The interrupt enable bit for the LEDC_TIMER0_OVF_INT interrupt.
func (r *RegisterIntenaType) GetTimer0ovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTimer0ovfintenaMask) != 0
}

// SetTimer0ovfintena The interrupt enable bit for the LEDC_TIMER0_OVF_INT interrupt.
func (r *RegisterIntenaType) SetTimer0ovfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTimer0ovfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTimer0ovfintenaMask)
	}
}

const (
	RegisterIntenaFieldTimer1ovfintenaShift = 1
	RegisterIntenaFieldTimer1ovfintenaMask  = 0x2
)

// GetTimer1ovfintena The interrupt enable bit for the LEDC_TIMER1_OVF_INT interrupt.
func (r *RegisterIntenaType) GetTimer1ovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTimer1ovfintenaMask) != 0
}

// SetTimer1ovfintena The interrupt enable bit for the LEDC_TIMER1_OVF_INT interrupt.
func (r *RegisterIntenaType) SetTimer1ovfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTimer1ovfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTimer1ovfintenaMask)
	}
}

const (
	RegisterIntenaFieldTimer2ovfintenaShift = 2
	RegisterIntenaFieldTimer2ovfintenaMask  = 0x4
)

// GetTimer2ovfintena The interrupt enable bit for the LEDC_TIMER2_OVF_INT interrupt.
func (r *RegisterIntenaType) GetTimer2ovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTimer2ovfintenaMask) != 0
}

// SetTimer2ovfintena The interrupt enable bit for the LEDC_TIMER2_OVF_INT interrupt.
func (r *RegisterIntenaType) SetTimer2ovfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTimer2ovfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTimer2ovfintenaMask)
	}
}

const (
	RegisterIntenaFieldTimer3ovfintenaShift = 3
	RegisterIntenaFieldTimer3ovfintenaMask  = 0x8
)

// GetTimer3ovfintena The interrupt enable bit for the LEDC_TIMER3_OVF_INT interrupt.
func (r *RegisterIntenaType) GetTimer3ovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTimer3ovfintenaMask) != 0
}

// SetTimer3ovfintena The interrupt enable bit for the LEDC_TIMER3_OVF_INT interrupt.
func (r *RegisterIntenaType) SetTimer3ovfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTimer3ovfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTimer3ovfintenaMask)
	}
}

const (
	RegisterIntenaFieldDutychngendch0intenaShift = 4
	RegisterIntenaFieldDutychngendch0intenaMask  = 0x10
)

// GetDutychngendch0intena The interrupt enable bit for the LEDC_DUTY_CHNG_END_CH0_INT interrupt.
func (r *RegisterIntenaType) GetDutychngendch0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDutychngendch0intenaMask) != 0
}

// SetDutychngendch0intena The interrupt enable bit for the LEDC_DUTY_CHNG_END_CH0_INT interrupt.
func (r *RegisterIntenaType) SetDutychngendch0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDutychngendch0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDutychngendch0intenaMask)
	}
}

const (
	RegisterIntenaFieldDutychngendch1intenaShift = 5
	RegisterIntenaFieldDutychngendch1intenaMask  = 0x20
)

// GetDutychngendch1intena The interrupt enable bit for the LEDC_DUTY_CHNG_END_CH1_INT interrupt.
func (r *RegisterIntenaType) GetDutychngendch1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDutychngendch1intenaMask) != 0
}

// SetDutychngendch1intena The interrupt enable bit for the LEDC_DUTY_CHNG_END_CH1_INT interrupt.
func (r *RegisterIntenaType) SetDutychngendch1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDutychngendch1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDutychngendch1intenaMask)
	}
}

const (
	RegisterIntenaFieldDutychngendch2intenaShift = 6
	RegisterIntenaFieldDutychngendch2intenaMask  = 0x40
)

// GetDutychngendch2intena The interrupt enable bit for the LEDC_DUTY_CHNG_END_CH2_INT interrupt.
func (r *RegisterIntenaType) GetDutychngendch2intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDutychngendch2intenaMask) != 0
}

// SetDutychngendch2intena The interrupt enable bit for the LEDC_DUTY_CHNG_END_CH2_INT interrupt.
func (r *RegisterIntenaType) SetDutychngendch2intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDutychngendch2intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDutychngendch2intenaMask)
	}
}

const (
	RegisterIntenaFieldDutychngendch3intenaShift = 7
	RegisterIntenaFieldDutychngendch3intenaMask  = 0x80
)

// GetDutychngendch3intena The interrupt enable bit for the LEDC_DUTY_CHNG_END_CH3_INT interrupt.
func (r *RegisterIntenaType) GetDutychngendch3intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDutychngendch3intenaMask) != 0
}

// SetDutychngendch3intena The interrupt enable bit for the LEDC_DUTY_CHNG_END_CH3_INT interrupt.
func (r *RegisterIntenaType) SetDutychngendch3intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDutychngendch3intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDutychngendch3intenaMask)
	}
}

const (
	RegisterIntenaFieldDutychngendch4intenaShift = 8
	RegisterIntenaFieldDutychngendch4intenaMask  = 0x100
)

// GetDutychngendch4intena The interrupt enable bit for the LEDC_DUTY_CHNG_END_CH4_INT interrupt.
func (r *RegisterIntenaType) GetDutychngendch4intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDutychngendch4intenaMask) != 0
}

// SetDutychngendch4intena The interrupt enable bit for the LEDC_DUTY_CHNG_END_CH4_INT interrupt.
func (r *RegisterIntenaType) SetDutychngendch4intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDutychngendch4intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDutychngendch4intenaMask)
	}
}

const (
	RegisterIntenaFieldDutychngendch5intenaShift = 9
	RegisterIntenaFieldDutychngendch5intenaMask  = 0x200
)

// GetDutychngendch5intena The interrupt enable bit for the LEDC_DUTY_CHNG_END_CH5_INT interrupt.
func (r *RegisterIntenaType) GetDutychngendch5intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDutychngendch5intenaMask) != 0
}

// SetDutychngendch5intena The interrupt enable bit for the LEDC_DUTY_CHNG_END_CH5_INT interrupt.
func (r *RegisterIntenaType) SetDutychngendch5intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDutychngendch5intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDutychngendch5intenaMask)
	}
}

const (
	RegisterIntenaFieldDutychngendch6intenaShift = 10
	RegisterIntenaFieldDutychngendch6intenaMask  = 0x400
)

// GetDutychngendch6intena The interrupt enable bit for the LEDC_DUTY_CHNG_END_CH6_INT interrupt.
func (r *RegisterIntenaType) GetDutychngendch6intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDutychngendch6intenaMask) != 0
}

// SetDutychngendch6intena The interrupt enable bit for the LEDC_DUTY_CHNG_END_CH6_INT interrupt.
func (r *RegisterIntenaType) SetDutychngendch6intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDutychngendch6intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDutychngendch6intenaMask)
	}
}

const (
	RegisterIntenaFieldDutychngendch7intenaShift = 11
	RegisterIntenaFieldDutychngendch7intenaMask  = 0x800
)

// GetDutychngendch7intena The interrupt enable bit for the LEDC_DUTY_CHNG_END_CH7_INT interrupt.
func (r *RegisterIntenaType) GetDutychngendch7intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldDutychngendch7intenaMask) != 0
}

// SetDutychngendch7intena The interrupt enable bit for the LEDC_DUTY_CHNG_END_CH7_INT interrupt.
func (r *RegisterIntenaType) SetDutychngendch7intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldDutychngendch7intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldDutychngendch7intenaMask)
	}
}

const (
	RegisterIntenaFieldOvfcntch0intenaShift = 12
	RegisterIntenaFieldOvfcntch0intenaMask  = 0x1000
)

// GetOvfcntch0intena The interrupt enable bit for the LEDC_OVF_CNT_CH0_INT interrupt.
func (r *RegisterIntenaType) GetOvfcntch0intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOvfcntch0intenaMask) != 0
}

// SetOvfcntch0intena The interrupt enable bit for the LEDC_OVF_CNT_CH0_INT interrupt.
func (r *RegisterIntenaType) SetOvfcntch0intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOvfcntch0intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOvfcntch0intenaMask)
	}
}

const (
	RegisterIntenaFieldOvfcntch1intenaShift = 13
	RegisterIntenaFieldOvfcntch1intenaMask  = 0x2000
)

// GetOvfcntch1intena The interrupt enable bit for the LEDC_OVF_CNT_CH1_INT interrupt.
func (r *RegisterIntenaType) GetOvfcntch1intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOvfcntch1intenaMask) != 0
}

// SetOvfcntch1intena The interrupt enable bit for the LEDC_OVF_CNT_CH1_INT interrupt.
func (r *RegisterIntenaType) SetOvfcntch1intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOvfcntch1intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOvfcntch1intenaMask)
	}
}

const (
	RegisterIntenaFieldOvfcntch2intenaShift = 14
	RegisterIntenaFieldOvfcntch2intenaMask  = 0x4000
)

// GetOvfcntch2intena The interrupt enable bit for the LEDC_OVF_CNT_CH2_INT interrupt.
func (r *RegisterIntenaType) GetOvfcntch2intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOvfcntch2intenaMask) != 0
}

// SetOvfcntch2intena The interrupt enable bit for the LEDC_OVF_CNT_CH2_INT interrupt.
func (r *RegisterIntenaType) SetOvfcntch2intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOvfcntch2intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOvfcntch2intenaMask)
	}
}

const (
	RegisterIntenaFieldOvfcntch3intenaShift = 15
	RegisterIntenaFieldOvfcntch3intenaMask  = 0x8000
)

// GetOvfcntch3intena The interrupt enable bit for the LEDC_OVF_CNT_CH3_INT interrupt.
func (r *RegisterIntenaType) GetOvfcntch3intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOvfcntch3intenaMask) != 0
}

// SetOvfcntch3intena The interrupt enable bit for the LEDC_OVF_CNT_CH3_INT interrupt.
func (r *RegisterIntenaType) SetOvfcntch3intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOvfcntch3intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOvfcntch3intenaMask)
	}
}

const (
	RegisterIntenaFieldOvfcntch4intenaShift = 16
	RegisterIntenaFieldOvfcntch4intenaMask  = 0x10000
)

// GetOvfcntch4intena The interrupt enable bit for the LEDC_OVF_CNT_CH4_INT interrupt.
func (r *RegisterIntenaType) GetOvfcntch4intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOvfcntch4intenaMask) != 0
}

// SetOvfcntch4intena The interrupt enable bit for the LEDC_OVF_CNT_CH4_INT interrupt.
func (r *RegisterIntenaType) SetOvfcntch4intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOvfcntch4intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOvfcntch4intenaMask)
	}
}

const (
	RegisterIntenaFieldOvfcntch5intenaShift = 17
	RegisterIntenaFieldOvfcntch5intenaMask  = 0x20000
)

// GetOvfcntch5intena The interrupt enable bit for the LEDC_OVF_CNT_CH5_INT interrupt.
func (r *RegisterIntenaType) GetOvfcntch5intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOvfcntch5intenaMask) != 0
}

// SetOvfcntch5intena The interrupt enable bit for the LEDC_OVF_CNT_CH5_INT interrupt.
func (r *RegisterIntenaType) SetOvfcntch5intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOvfcntch5intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOvfcntch5intenaMask)
	}
}

const (
	RegisterIntenaFieldOvfcntch6intenaShift = 18
	RegisterIntenaFieldOvfcntch6intenaMask  = 0x40000
)

// GetOvfcntch6intena The interrupt enable bit for the LEDC_OVF_CNT_CH6_INT interrupt.
func (r *RegisterIntenaType) GetOvfcntch6intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOvfcntch6intenaMask) != 0
}

// SetOvfcntch6intena The interrupt enable bit for the LEDC_OVF_CNT_CH6_INT interrupt.
func (r *RegisterIntenaType) SetOvfcntch6intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOvfcntch6intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOvfcntch6intenaMask)
	}
}

const (
	RegisterIntenaFieldOvfcntch7intenaShift = 19
	RegisterIntenaFieldOvfcntch7intenaMask  = 0x80000
)

// GetOvfcntch7intena The interrupt enable bit for the LEDC_OVF_CNT_CH7_INT interrupt.
func (r *RegisterIntenaType) GetOvfcntch7intena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldOvfcntch7intenaMask) != 0
}

// SetOvfcntch7intena The interrupt enable bit for the LEDC_OVF_CNT_CH7_INT interrupt.
func (r *RegisterIntenaType) SetOvfcntch7intena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldOvfcntch7intenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldOvfcntch7intenaMask)
	}
}

// RegisterIntclrType Interrupt clear bits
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
	RegisterIntclrFieldTimer0ovfintclrShift = 0
	RegisterIntclrFieldTimer0ovfintclrMask  = 0x1
)

// SetTimer0ovfintclr Set this bit to clear the LEDC_TIMER0_OVF_INT interrupt.
func (r *RegisterIntclrType) SetTimer0ovfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTimer0ovfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTimer0ovfintclrMask)
	}
}

const (
	RegisterIntclrFieldTimer1ovfintclrShift = 1
	RegisterIntclrFieldTimer1ovfintclrMask  = 0x2
)

// SetTimer1ovfintclr Set this bit to clear the LEDC_TIMER1_OVF_INT interrupt.
func (r *RegisterIntclrType) SetTimer1ovfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTimer1ovfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTimer1ovfintclrMask)
	}
}

const (
	RegisterIntclrFieldTimer2ovfintclrShift = 2
	RegisterIntclrFieldTimer2ovfintclrMask  = 0x4
)

// SetTimer2ovfintclr Set this bit to clear the LEDC_TIMER2_OVF_INT interrupt.
func (r *RegisterIntclrType) SetTimer2ovfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTimer2ovfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTimer2ovfintclrMask)
	}
}

const (
	RegisterIntclrFieldTimer3ovfintclrShift = 3
	RegisterIntclrFieldTimer3ovfintclrMask  = 0x8
)

// SetTimer3ovfintclr Set this bit to clear the LEDC_TIMER3_OVF_INT interrupt.
func (r *RegisterIntclrType) SetTimer3ovfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldTimer3ovfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldTimer3ovfintclrMask)
	}
}

const (
	RegisterIntclrFieldDutychngendch0intclrShift = 4
	RegisterIntclrFieldDutychngendch0intclrMask  = 0x10
)

// SetDutychngendch0intclr Set this bit to clear the LEDC_DUTY_CHNG_END_CH0_INT interrupt.
func (r *RegisterIntclrType) SetDutychngendch0intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDutychngendch0intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDutychngendch0intclrMask)
	}
}

const (
	RegisterIntclrFieldDutychngendch1intclrShift = 5
	RegisterIntclrFieldDutychngendch1intclrMask  = 0x20
)

// SetDutychngendch1intclr Set this bit to clear the LEDC_DUTY_CHNG_END_CH1_INT interrupt.
func (r *RegisterIntclrType) SetDutychngendch1intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDutychngendch1intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDutychngendch1intclrMask)
	}
}

const (
	RegisterIntclrFieldDutychngendch2intclrShift = 6
	RegisterIntclrFieldDutychngendch2intclrMask  = 0x40
)

// SetDutychngendch2intclr Set this bit to clear the LEDC_DUTY_CHNG_END_CH2_INT interrupt.
func (r *RegisterIntclrType) SetDutychngendch2intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDutychngendch2intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDutychngendch2intclrMask)
	}
}

const (
	RegisterIntclrFieldDutychngendch3intclrShift = 7
	RegisterIntclrFieldDutychngendch3intclrMask  = 0x80
)

// SetDutychngendch3intclr Set this bit to clear the LEDC_DUTY_CHNG_END_CH3_INT interrupt.
func (r *RegisterIntclrType) SetDutychngendch3intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDutychngendch3intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDutychngendch3intclrMask)
	}
}

const (
	RegisterIntclrFieldDutychngendch4intclrShift = 8
	RegisterIntclrFieldDutychngendch4intclrMask  = 0x100
)

// SetDutychngendch4intclr Set this bit to clear the LEDC_DUTY_CHNG_END_CH4_INT interrupt.
func (r *RegisterIntclrType) SetDutychngendch4intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDutychngendch4intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDutychngendch4intclrMask)
	}
}

const (
	RegisterIntclrFieldDutychngendch5intclrShift = 9
	RegisterIntclrFieldDutychngendch5intclrMask  = 0x200
)

// SetDutychngendch5intclr Set this bit to clear the LEDC_DUTY_CHNG_END_CH5_INT interrupt.
func (r *RegisterIntclrType) SetDutychngendch5intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDutychngendch5intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDutychngendch5intclrMask)
	}
}

const (
	RegisterIntclrFieldDutychngendch6intclrShift = 10
	RegisterIntclrFieldDutychngendch6intclrMask  = 0x400
)

// SetDutychngendch6intclr Set this bit to clear the LEDC_DUTY_CHNG_END_CH6_INT interrupt.
func (r *RegisterIntclrType) SetDutychngendch6intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDutychngendch6intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDutychngendch6intclrMask)
	}
}

const (
	RegisterIntclrFieldDutychngendch7intclrShift = 11
	RegisterIntclrFieldDutychngendch7intclrMask  = 0x800
)

// SetDutychngendch7intclr Set this bit to clear the LEDC_DUTY_CHNG_END_CH7_INT interrupt.
func (r *RegisterIntclrType) SetDutychngendch7intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldDutychngendch7intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldDutychngendch7intclrMask)
	}
}

const (
	RegisterIntclrFieldOvfcntch0intclrShift = 12
	RegisterIntclrFieldOvfcntch0intclrMask  = 0x1000
)

// SetOvfcntch0intclr Set this bit to clear the LEDC_OVF_CNT_CH0_INT interrupt.
func (r *RegisterIntclrType) SetOvfcntch0intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOvfcntch0intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOvfcntch0intclrMask)
	}
}

const (
	RegisterIntclrFieldOvfcntch1intclrShift = 13
	RegisterIntclrFieldOvfcntch1intclrMask  = 0x2000
)

// SetOvfcntch1intclr Set this bit to clear the LEDC_OVF_CNT_CH1_INT interrupt.
func (r *RegisterIntclrType) SetOvfcntch1intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOvfcntch1intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOvfcntch1intclrMask)
	}
}

const (
	RegisterIntclrFieldOvfcntch2intclrShift = 14
	RegisterIntclrFieldOvfcntch2intclrMask  = 0x4000
)

// SetOvfcntch2intclr Set this bit to clear the LEDC_OVF_CNT_CH2_INT interrupt.
func (r *RegisterIntclrType) SetOvfcntch2intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOvfcntch2intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOvfcntch2intclrMask)
	}
}

const (
	RegisterIntclrFieldOvfcntch3intclrShift = 15
	RegisterIntclrFieldOvfcntch3intclrMask  = 0x8000
)

// SetOvfcntch3intclr Set this bit to clear the LEDC_OVF_CNT_CH3_INT interrupt.
func (r *RegisterIntclrType) SetOvfcntch3intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOvfcntch3intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOvfcntch3intclrMask)
	}
}

const (
	RegisterIntclrFieldOvfcntch4intclrShift = 16
	RegisterIntclrFieldOvfcntch4intclrMask  = 0x10000
)

// SetOvfcntch4intclr Set this bit to clear the LEDC_OVF_CNT_CH4_INT interrupt.
func (r *RegisterIntclrType) SetOvfcntch4intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOvfcntch4intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOvfcntch4intclrMask)
	}
}

const (
	RegisterIntclrFieldOvfcntch5intclrShift = 17
	RegisterIntclrFieldOvfcntch5intclrMask  = 0x20000
)

// SetOvfcntch5intclr Set this bit to clear the LEDC_OVF_CNT_CH5_INT interrupt.
func (r *RegisterIntclrType) SetOvfcntch5intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOvfcntch5intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOvfcntch5intclrMask)
	}
}

const (
	RegisterIntclrFieldOvfcntch6intclrShift = 18
	RegisterIntclrFieldOvfcntch6intclrMask  = 0x40000
)

// SetOvfcntch6intclr Set this bit to clear the LEDC_OVF_CNT_CH6_INT interrupt.
func (r *RegisterIntclrType) SetOvfcntch6intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOvfcntch6intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOvfcntch6intclrMask)
	}
}

const (
	RegisterIntclrFieldOvfcntch7intclrShift = 19
	RegisterIntclrFieldOvfcntch7intclrMask  = 0x80000
)

// SetOvfcntch7intclr Set this bit to clear the LEDC_OVF_CNT_CH7_INT interrupt.
func (r *RegisterIntclrType) SetOvfcntch7intclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldOvfcntch7intclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldOvfcntch7intclrMask)
	}
}

// RegisterConfType Global ledc configuration register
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

// GetApbclksel This bit is used to select clock source for the 4 timers . 2'd1: APB_CLK 2'd2: RTC8M_CLK 2'd3: XTAL_CLK
func (r *RegisterConfType) GetApbclksel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldApbclkselMask) >> RegisterConfFieldApbclkselShift)
}

// SetApbclksel This bit is used to select clock source for the 4 timers . 2'd1: APB_CLK 2'd2: RTC8M_CLK 2'd3: XTAL_CLK
func (r *RegisterConfType) SetApbclksel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldApbclkselMask)|(uint32(value)<<RegisterConfFieldApbclkselShift))
}

const (
	RegisterConfFieldClkenShift = 31
	RegisterConfFieldClkenMask  = 0x80000000
)

// GetClken This bit is used to control clock. 1'b1: Force clock on for register. 1'h0: Support clock only when application writes registers.
func (r *RegisterConfType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldClkenMask) != 0
}

// SetClken This bit is used to control clock. 1'b1: Force clock on for register. 1'h0: Support clock only when application writes registers.
func (r *RegisterConfType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConfFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldClkenMask)
	}
}

// RegisterDateType Version control register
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
	RegisterDateFieldDateMask  = 0xffffffff
)

// GetDate This is the version control register.
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate This is the version control register.
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
