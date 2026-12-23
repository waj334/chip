//go:build esp32

// Package pwm drives the ESP32 LED PWM controller (LEDC) high-speed bank:
// four timers (TIMER0..TIMER3) set frequency and duty resolution, and eight
// channels (CH0..CH7) each follow one timer and drive one pin through the
// GPIO matrix.
package pwm

import (
	"time"
	"unsafe"
	"volatile"

	corehal "pkg.si-go.dev/chip/core/hal"
	corepwm "pkg.si-go.dev/chip/core/hal/pwm"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32/hal/pin"
)

const (
	ledcBase = 0x3FF5_9000

	regChConf0   = 0x00  // HSCHn_CONF0 (+ 0x14*ch)
	regChHpoint  = 0x04  // HSCHn_HPOINT
	regChDuty    = 0x08  // HSCHn_DUTY
	regChConf1   = 0x0C  // HSCHn_CONF1
	regTimerConf = 0x140 // HSTIMERn_CONF (+ 8*timer)
	regConf      = 0x190 // LEDC_CONF

	chTimerSelMask = 3
	chSigOutEn     = 1 << 2
	chIdleLv       = 1 << 3

	conf1DutyStart = 1 << 31
	conf1DutyInc   = 1 << 30
	conf1DutyNum1  = 1 << 20
	conf1Cycle1    = 1 << 10

	tmrResMask  = 0x1F
	tmrDivShift = 5
	tmrPause    = 1 << 23
	tmrRst      = 1 << 24
	tmrTickAPB  = 1 << 25

	confAPBClk = 1 << 0

	sourceHz = esp32.APBFrequency
	maxRes   = 15
	maxDiv   = 1<<18 - 1 // 10.8 fixed point
)

func reg(off uintptr) *uint32     { return (*uint32)(unsafe.Pointer(uintptr(ledcBase) + off)) }
func load(off uintptr) uint32     { return volatile.LoadUint32(reg(off)) }
func store(off uintptr, v uint32) { volatile.StoreUint32(reg(off), v) }

var initialized bool

func initPeripheral() {
	if !initialized {
		esp32.PeriphLEDC.Enable()
		store(regConf, confAPBClk)
		initialized = true
	}
}

// Timer is a LEDC high-speed timer: the frequency and resolution its
// channels share.
type Timer struct {
	index uint8
	res   uint8
	hz    uint32
}

var (
	timers = [4]Timer{{index: 0}, {index: 1}, {index: 2}, {index: 3}}
	TIMER0 = &timers[0]
	TIMER1 = &timers[1]
	TIMER2 = &timers[2]
	TIMER3 = &timers[3]
)

var _ corepwm.Group = (*Timer)(nil)

// SetFrequency sets the PWM frequency. Channels on this timer keep their
// duty as a fraction.
func (t *Timer) SetFrequency(hz uint32) error {
	if hz == 0 || hz > sourceHz/2 {
		return corehal.ErrInvalidParameter
	}
	initPeripheral()
	res := uint8(0)
	div := uint64(0)
	for r := uint8(maxRes); r >= 1; r-- {
		d := (uint64(sourceHz)*256 + (uint64(hz)<<r)/2) / (uint64(hz) << r)
		if d >= 256 && d <= maxDiv {
			res, div = r, d
			break
		}
	}
	if res == 0 {
		return corehal.ErrInvalidParameter
	}
	oldMax := t.Max()
	var duties [len(channels)]uint32
	for i := range channels {
		if c := &channels[i]; c.timer == t && c.enabled {
			duties[i] = c.Duty()
		}
	}
	t.res = res
	t.hz = uint32(uint64(sourceHz) * 256 / (div << res))
	off := uintptr(t.index) * 8
	v := uint32(res)&tmrResMask | uint32(div)<<tmrDivShift | tmrTickAPB
	store(regTimerConf+off, v|tmrRst)
	store(regTimerConf+off, v)
	for i := range channels {
		if c := &channels[i]; c.timer == t && c.enabled {
			c.Set(corepwm.RescaleTicks(duties[i], oldMax, t.Max()))
		}
	}
	return nil
}

func (t *Timer) SetPeriod(period time.Duration) error {
	if period <= 0 {
		return corehal.ErrInvalidParameter
	}
	return t.SetFrequency(uint32(time.Second / period))
}

func (t *Timer) Frequency() uint32 { return t.hz }

func (t *Timer) Period() time.Duration {
	if t.hz == 0 {
		return 0
	}
	return time.Second / time.Duration(t.hz)
}

func (t *Timer) Max() uint32 {
	if t.res == 0 {
		return 0
	}
	return 1 << t.res
}

// Channel is a LEDC high-speed channel.
type Channel struct {
	index   uint8
	timer   *Timer
	pin     pin.Pin
	invert  bool
	enabled bool
	duty    uint32
}

var (
	channels = [8]Channel{
		{index: 0}, {index: 1}, {index: 2}, {index: 3},
		{index: 4}, {index: 5}, {index: 6}, {index: 7},
	}
	CH0 = &channels[0]
	CH1 = &channels[1]
	CH2 = &channels[2]
	CH3 = &channels[3]
	CH4 = &channels[4]
	CH5 = &channels[5]
	CH6 = &channels[6]
	CH7 = &channels[7]
)

var _ corepwm.Channel = (*Channel)(nil)

// ChannelConfig configures a channel.
type ChannelConfig struct {
	Pin      pin.Pin
	Timer    *Timer
	Polarity corepwm.Polarity
}

// Configure attaches the channel to its timer and pin, at 0% duty.
func (c *Channel) Configure(cfg ChannelConfig) error {
	if cfg.Timer == nil || cfg.Timer.res == 0 || cfg.Pin == pin.NoPin {
		return corehal.ErrInvalidConfig
	}
	initPeripheral()
	c.timer, c.pin, c.invert = cfg.Timer, cfg.Pin, cfg.Polarity == corepwm.ActiveLow
	off := uintptr(c.index) * 0x14
	store(regChHpoint+off, 0)
	store(regChConf0+off, uint32(c.timer.index))
	c.pin.ConnectOutput(pin.SigLEDCHS0+pin.Signal(c.index), c.invert)
	c.enabled = false
	c.Set(0)
	c.Enable(true)
	return nil
}

func (c *Channel) Enable(enabled bool) {
	if c.timer == nil {
		return
	}
	off := uintptr(c.index) * 0x14
	v := uint32(c.timer.index)
	if enabled {
		v |= chSigOutEn
	}
	store(regChConf0+off, v)
	c.enabled = enabled
}

func (c *Channel) Enabled() bool { return c.enabled }

func (c *Channel) Max() uint32 {
	if c.timer == nil {
		return 0
	}
	return c.timer.Max()
}

// Set sets the high time in timer ticks (0..Max).
func (c *Channel) Set(ticks uint32) {
	if c.timer == nil {
		return
	}
	if max := c.Max(); ticks > max {
		ticks = max
	}
	c.duty = ticks
	off := uintptr(c.index) * 0x14
	store(regChDuty+off, ticks<<4)
	store(regChConf1+off, conf1DutyStart|conf1DutyInc|conf1DutyNum1|conf1Cycle1)
}

func (c *Channel) Duty() uint32 { return c.duty }

func (c *Channel) SetDuty(num, denom uint32) error {
	ticks, ok := corepwm.ScaleDuty(num, denom, c.Max())
	if !ok {
		return corehal.ErrInvalidParameter
	}
	c.Set(ticks)
	return nil
}

func (c *Channel) SetPulseWidth(width time.Duration) error {
	ticks, ok := corepwm.PulseWidthToTicks(width, c.Period(), c.Max())
	if !ok {
		return corehal.ErrInvalidParameter
	}
	c.Set(ticks)
	return nil
}

func (c *Channel) Frequency() uint32 {
	if c.timer == nil {
		return 0
	}
	return c.timer.Frequency()
}

func (c *Channel) Period() time.Duration {
	if c.timer == nil {
		return 0
	}
	return c.timer.Period()
}
