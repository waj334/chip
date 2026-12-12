//go:build atsamx5x

package rtc

import (
	"sync"
	"time"

	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/reg/mclk"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/reg/mode0"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/reg/mode2"
	"pkg.si-go.dev/chip/arm/cortexm/platform/microchip/atsamx5x/reg/osc32kctrl"
	corehal "pkg.si-go.dev/chip/core/hal"
	corertc "pkg.si-go.dev/chip/core/hal/rtc"
)

const (
	OFF Prescaler = iota
	DIV1
	DIV2
	DIV4
	DIV8
	DIV16
	DIV32
	DIV64
	DIV128
	DIV256
	DIV512
	DIV1024
)

const (
	Internal Oscillator = iota
	External
)

const (
	F1K Frequency = iota
	F32K
)

const calendarBaseYear = 2000

var (
	rtcInstance          Rtc
	RTC                         = &rtcInstance
	SOURCE_CLK_FREQUENCY uint32 = 32_768
)

var _ corertc.RTC = (*Rtc)(nil)

type Prescaler uint8
type Oscillator uint8
type Frequency uint8

type Config struct {
	Prescaler    Prescaler
	ClearOnMatch bool
	Value        uint32
	Compare      [2]uint32
	OnCompare0   func()
	OnCompare1   func()
	OnOverflow   func()
}

type CalendarConfig struct {
	Oscillator Oscillator
	ForceReset bool
}

type Rtc struct {
	mutex        sync.Mutex
	prescaler    uint16
	frequency    uint32
	period       uint32
	calendarMode bool
	timeValid    bool
	epochUnixNs  int64
	onCompare0   func()
	onCompare1   func()
	onOverflow   func()
}

func EnableClocks(oscillator Oscillator, frequency Frequency) error {
	switch oscillator {
	case Internal:
		switch frequency {
		case F1K:
			osc32kctrl.Osc32kctrl.Rtcctrl.SetRtcsel(osc32kctrl.RegisterRtcctrlFieldRtcselEnumUlp1k)
			SOURCE_CLK_FREQUENCY = 1_024
		case F32K:
			osc32kctrl.Osc32kctrl.Rtcctrl.SetRtcsel(osc32kctrl.RegisterRtcctrlFieldRtcselEnumUlp32k)
			SOURCE_CLK_FREQUENCY = 32_768
		default:
			return corehal.ErrInvalidConfig
		}
	case External:
		switch frequency {
		case F1K:
			osc32kctrl.Osc32kctrl.Rtcctrl.SetRtcsel(osc32kctrl.RegisterRtcctrlFieldRtcselEnumXosc1k)
			SOURCE_CLK_FREQUENCY = 1_024
		case F32K:
			osc32kctrl.Osc32kctrl.Rtcctrl.SetRtcsel(osc32kctrl.RegisterRtcctrlFieldRtcselEnumXosc32k)
			SOURCE_CLK_FREQUENCY = 32_768
		default:
			return corehal.ErrInvalidConfig
		}
	default:
		return corehal.ErrInvalidConfig
	}
	mclk.Mclk.Apbamask.SetRtc(true)
	return nil
}

func DisableClocks() {
	mclk.Mclk.Apbamask.SetRtc(false)
}

// ConfigureCalendar configures the hardware RTC in Mode 2 (UTC wall-clock calendar)
// driven at 1 Hz (1.024 kHz source / 1024 prescaler).
func (r *Rtc) ConfigureCalendar(config CalendarConfig) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	mclk.Mclk.Apbamask.SetRtc(true)
	if !config.ForceReset && mode2.Mode2.Ctrla.GetEnable() &&
		mode2.Mode2.Ctrla.GetMode() == mode2.RegisterCtrlaFieldModeEnumClock {
		r.calendarMode = true
		r.timeValid = mode2.Mode2.Clock.GetMonth() >= 1 && mode2.Mode2.Clock.GetDay() >= 1
		return nil
	}

	if config.Oscillator == External && osc32kctrl.Osc32kctrl.Status.GetXosc32krdy() {
		osc32kctrl.Osc32kctrl.Rtcctrl.SetRtcsel(osc32kctrl.RegisterRtcctrlFieldRtcselEnumXosc1k)
	} else {
		osc32kctrl.Osc32kctrl.Rtcctrl.SetRtcsel(osc32kctrl.RegisterRtcctrlFieldRtcselEnumUlp1k)
	}
	SOURCE_CLK_FREQUENCY = 1_024

	mode2.Mode2.Ctrla.SetEnable(false)
	for mode2.Mode2.Syncbusy.GetEnable() {
	}
	mode2.Mode2.Ctrla.SetSwrst()
	for mode2.Mode2.Syncbusy.GetSwrst() {
	}

	mode2.Mode2.Ctrla.SetMode(mode2.RegisterCtrlaFieldModeEnumClock)
	mode2.Mode2.Ctrla.SetClkrep(false) // 24-hour mode
	mode2.Mode2.Ctrla.SetPrescaler(mode2.RegisterCtrlaFieldPrescalerEnumDiv1024)
	mode2.Mode2.Ctrla.SetClocksync(true)
	for mode2.Mode2.Syncbusy.GetClocksync() {
	}

	mode2.Mode2.Ctrla.SetEnable(true)
	for mode2.Mode2.Syncbusy.GetEnable() {
	}

	r.calendarMode = true
	r.timeValid = false
	return nil
}

// Configure configures the hardware RTC in Mode 0 (32-bit counter/compare timer).
func (r *Rtc) Configure(config Config) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	mclk.Mclk.Apbamask.SetRtc(true)
	if SOURCE_CLK_FREQUENCY == 0 {
		SOURCE_CLK_FREQUENCY = 32_768
	}

	mode0.Mode0.Ctrla.SetEnable(false)
	for mode0.Mode0.Syncbusy.GetEnable() {
	}

	mode0.Mode0.Ctrla.SetMatchclr(config.ClearOnMatch)
	mode0.Mode0.Ctrla.SetMode(mode0.RegisterCtrlaFieldModeEnumCount32)
	mode0.Mode0.Ctrla.SetCountsync(true)
	for mode0.Mode0.Syncbusy.GetCountsync() {
	}

	r.setCompareValueLocked(config.Compare)

	switch config.Prescaler {
	case OFF:
		mode0.Mode0.Ctrla.SetPrescaler(mode0.RegisterCtrlaFieldPrescalerEnumOff)
		r.prescaler = 0
	case DIV1:
		mode0.Mode0.Ctrla.SetPrescaler(mode0.RegisterCtrlaFieldPrescalerEnumDiv1)
		r.prescaler = 0
	case DIV2:
		mode0.Mode0.Ctrla.SetPrescaler(mode0.RegisterCtrlaFieldPrescalerEnumDiv2)
		r.prescaler = 1
	case DIV4:
		mode0.Mode0.Ctrla.SetPrescaler(mode0.RegisterCtrlaFieldPrescalerEnumDiv4)
		r.prescaler = 2
	case DIV8:
		mode0.Mode0.Ctrla.SetPrescaler(mode0.RegisterCtrlaFieldPrescalerEnumDiv8)
		r.prescaler = 3
	case DIV16:
		mode0.Mode0.Ctrla.SetPrescaler(mode0.RegisterCtrlaFieldPrescalerEnumDiv16)
		r.prescaler = 4
	case DIV32:
		mode0.Mode0.Ctrla.SetPrescaler(mode0.RegisterCtrlaFieldPrescalerEnumDiv32)
		r.prescaler = 5
	case DIV64:
		mode0.Mode0.Ctrla.SetPrescaler(mode0.RegisterCtrlaFieldPrescalerEnumDiv64)
		r.prescaler = 6
	case DIV128:
		mode0.Mode0.Ctrla.SetPrescaler(mode0.RegisterCtrlaFieldPrescalerEnumDiv128)
		r.prescaler = 7
	case DIV256:
		mode0.Mode0.Ctrla.SetPrescaler(mode0.RegisterCtrlaFieldPrescalerEnumDiv256)
		r.prescaler = 8
	case DIV512:
		mode0.Mode0.Ctrla.SetPrescaler(mode0.RegisterCtrlaFieldPrescalerEnumDiv512)
		r.prescaler = 9
	case DIV1024:
		mode0.Mode0.Ctrla.SetPrescaler(mode0.RegisterCtrlaFieldPrescalerEnumDiv1024)
		r.prescaler = 10
	default:
		return corehal.ErrInvalidConfig
	}

	mode0.Mode0.Count.SetCount(config.Value)
	for mode0.Mode0.Syncbusy.GetCount() {
	}

	mode0.Mode0.Ctrla.SetEnable(true)
	for mode0.Mode0.Syncbusy.GetEnable() {
	}

	r.calendarMode = false
	r.frequency = SOURCE_CLK_FREQUENCY / (1 << r.prescaler)
	if r.frequency > 0 {
		r.period = uint32(time.Second) / r.frequency
	}

	r.onCompare0 = config.OnCompare0
	r.onCompare1 = config.OnCompare1
	r.onOverflow = config.OnOverflow

	atsamx5x.IrqRtc.Enable()
	if config.OnCompare0 != nil {
		mode0.Mode0.Intenset.SetCmp0()
	}
	if config.OnCompare1 != nil {
		mode0.Mode0.Intenset.SetCmp1()
	}
	if config.OnOverflow != nil {
		mode0.Mode0.Intenset.SetOvf()
	}

	return nil
}

// Now implements core/hal/rtc.RTC, returning the current UTC wall-clock time.
func (r *Rtc) Now() (time.Time, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if r.calendarMode {
		if !r.timeValid || !mode2.Mode2.Ctrla.GetEnable() {
			return time.Time{}, corehal.ErrNotReady
		}
		for mode2.Mode2.Syncbusy.GetClock() {
		}
		clk := mode2.Mode2.Clock
		year := calendarBaseYear + int(clk.GetYear())
		month := time.Month(clk.GetMonth())
		day := int(clk.GetDay())
		hour := int(clk.GetHour())
		minute := int(clk.GetMinute())
		second := int(clk.GetSecond())
		return time.Date(year, month, day, hour, minute, second, 0, time.UTC), nil
	}

	if !r.timeValid || !mode0.Mode0.Ctrla.GetEnable() {
		return time.Time{}, corehal.ErrNotReady
	}
	ns := r.epochUnixNs + int64(r.ElapsedNanoseconds())
	return time.Unix(0, ns).UTC(), nil
}

// Set implements core/hal/rtc.RTC, programming the hardware calendar to t (in UTC).
func (r *Rtc) Set(t time.Time) error {
	utc := t.UTC()
	if utc.Year() < calendarBaseYear || utc.Year() > calendarBaseYear+63 {
		return corehal.ErrInvalidParameter
	}

	if !r.calendarMode && !mode0.Mode0.Ctrla.GetEnable() {
		if err := r.ConfigureCalendar(CalendarConfig{Oscillator: External}); err != nil {
			return err
		}
	}

	r.mutex.Lock()
	defer r.mutex.Unlock()

	if r.calendarMode {
		var clk mode2.RegisterClockType
		clk.SetYear(uint8(utc.Year() - calendarBaseYear))
		clk.SetMonth(uint8(utc.Month()))
		clk.SetDay(uint8(utc.Day()))
		clk.SetHour(mode2.RegisterClockFieldHourEnumType(utc.Hour()))
		clk.SetMinute(uint8(utc.Minute()))
		clk.SetSecond(uint8(utc.Second()))
		mode2.Mode2.Clock = clk
		for mode2.Mode2.Syncbusy.GetClock() {
		}
		r.timeValid = true
		return nil
	}

	r.epochUnixNs = utc.UnixNano() - int64(r.ElapsedNanoseconds())
	r.timeValid = true
	return nil
}

// Ready implements core/hal/rtc.RTC.
func (r *Rtc) Ready() bool {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if r.calendarMode {
		return r.timeValid && mode2.Mode2.Ctrla.GetEnable()
	}
	return r.timeValid && mode0.Mode0.Ctrla.GetEnable()
}

func (r *Rtc) Value() uint32 {
	if !mode0.Mode0.Ctrla.GetEnable() {
		return 0
	}
	for mode0.Mode0.Syncbusy.GetCount() {
	}
	return mode0.Mode0.Count.GetCount()
}

func (r *Rtc) SetValue(value uint32) {
	mode0.Mode0.Count.SetCount(value)
	for mode0.Mode0.Syncbusy.GetCount() {
	}
}

func (r *Rtc) CompareValue() [2]uint32 {
	return [2]uint32{
		mode0.Mode0.Comp[0].GetComp(),
		mode0.Mode0.Comp[1].GetComp(),
	}
}

func (r *Rtc) SetCompareValue(value [2]uint32) {
	r.mutex.Lock()
	r.setCompareValueLocked(value)
	r.mutex.Unlock()
}

func (r *Rtc) setCompareValueLocked(value [2]uint32) {
	mode0.Mode0.Comp[0].SetComp(value[0])
	for mode0.Mode0.Syncbusy.GetComp0() {
	}
	mode0.Mode0.Comp[1].SetComp(value[1])
	for mode0.Mode0.Syncbusy.GetComp1() {
	}
}

func (r *Rtc) Frequency() uint32 {
	return r.frequency
}

func (r *Rtc) Period() uint32 {
	return r.period
}

// ElapsedNanoseconds returns the elapsed counter duration in nanoseconds in Mode 0.
func (r *Rtc) ElapsedNanoseconds() uint64 {
	return uint64(r.Value()) * uint64(r.period)
}

func (r *Rtc) Ticks(d time.Duration) uint32 {
	if r.period == 0 {
		return 0
	}
	return uint32(uint64(d) / uint64(r.period))
}

// INTFLAG is write-one-to-clear, so each flag is cleared with a plain store of
// its own bit: a read-modify-write would write back, and so clear, every other
// flag pending at the time, and the checks below would then miss them.
//
//sigo:interrupt rtcHandler RtcHandler
func rtcHandler() {
	if mode0.Mode0.Intflag.GetCmp0() {
		mode0.Mode0.Intflag.Store(mode0.RegisterIntflagFieldCmp0Mask)
		if RTC.onCompare0 != nil {
			RTC.onCompare0()
		}
	}
	if mode0.Mode0.Intflag.GetCmp1() {
		mode0.Mode0.Intflag.Store(mode0.RegisterIntflagFieldCmp1Mask)
		if RTC.onCompare1 != nil {
			RTC.onCompare1()
		}
	}
	if mode0.Mode0.Intflag.GetOvf() {
		mode0.Mode0.Intflag.Store(mode0.RegisterIntflagFieldOvfMask)
		if RTC.onOverflow != nil {
			RTC.onOverflow()
		}
	}
}
