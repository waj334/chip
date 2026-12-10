//go:build esp32s3

// Package pwm drives the ESP32-S3 LED PWM controller (LEDC): four timers
// (Groups) set the frequency and duty resolution, and eight channels each
// follow one timer and drive one pin through the GPIO matrix.
//
// A timer picks the highest duty resolution (up to 14 bits) its frequency
// allows from the 80 MHz source clock.
package pwm

import (
	"time"
	"unsafe"
	"volatile"

	corehal "pkg.si-go.dev/chip/core/hal"
	corepwm "pkg.si-go.dev/chip/core/hal/pwm"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s3"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s3/hal/pin"
)

const (
	ledcBase = 0x6001_9000

	regChConf0   = 0x00 // + 0x14*ch
	regChHpoint  = 0x04
	regChDuty    = 0x08
	regChConf1   = 0x0C
	regTimerConf = 0xA0 // + 8*timer
	regConf      = 0xD0

	chTimerSelMask = 3
	chSigOutEn     = 1 << 2
	chIdleLv       = 1 << 3
	chParaUp       = 1 << 4

	conf1DutyStart = 1 << 31
	conf1DutyInc   = 1 << 30
	conf1DutyNum1  = 1 << 20
	conf1Cycle1    = 1 << 10

	tmrResMask  = 0xF
	tmrDivShift = 4
	tmrPause    = 1 << 22
	tmrRst      = 1 << 23
	tmrParaUp   = 1 << 25

	confAPBClk = 1
	confClkEn  = 1 << 31

	sourceHz = esp32s3.APBFrequency
	maxRes   = 14
	maxDiv   = 1<<18 - 1 // 10.8 fixed point
)

func reg(off uintptr) *uint32     { return (*uint32)(unsafe.Pointer(uintptr(ledcBase) + off)) }
func load(off uintptr) uint32     { return volatile.LoadUint32(reg(off)) }
func store(off uintptr, v uint32) { volatile.StoreUint32(reg(off), v) }

var initialized bool

func initPeripheral() {
	if !initialized {
		esp32s3.PeriphLEDC.Enable()
		store(regConf, confClkEn|confAPBClk)
		initialized = true
	}
}

// Timer is a LEDC timer: the frequency and resolution its channels share.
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

var _ corepwm.Group = TIMER0

// SetFrequency sets the PWM frequency (about 5 Hz to 40 MHz; the duty
// resolution drops as the frequency rises). Channels on this timer keep
// their duty as a fraction.
func (t *Timer) SetFrequency(hz uint32) error {
	if hz == 0 || hz > sourceHz/2 {
		return corehal.ErrInvalidParameter
	}
	initPeripheral()
	res := uint8(0)
	div := uint64(0)
	for r := uint8(maxRes); r >= 1; r-- {
		// div in 1/256 units: source*256 / (hz << r)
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
	store(regTimerConf+off, uint32(res)|uint32(div)<<tmrDivShift|tmrRst)
	store(regTimerConf+off, uint32(res)|uint32(div)<<tmrDivShift|tmrParaUp)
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

// Max is the duty value for 100% (2^resolution).
func (t *Timer) Max() uint32 {
	if t.res == 0 {
		return 0
	}
	return 1 << t.res
}

// Channel is a LEDC channel.
type Channel struct {
	index   uint8
	timer   *Timer
	pin     pin.Pin
	invert  bool
	enabled bool
	duty    uint32
}

var (
	channels = [8]Channel{{index: 0}, {index: 1}, {index: 2}, {index: 3}, {index: 4}, {index: 5}, {index: 6}, {index: 7}}
	CH0      = &channels[0]
	CH1      = &channels[1]
	CH2      = &channels[2]
	CH3      = &channels[3]
	CH4      = &channels[4]
	CH5      = &channels[5]
	CH6      = &channels[6]
	CH7      = &channels[7]
)

var _ corepwm.Channel = CH0

// ChannelConfig configures a channel. Polarity ActiveLow inverts the output.
type ChannelConfig struct {
	Pin      pin.Pin
	Timer    *Timer
	Polarity corepwm.Polarity
}

// Configure attaches the channel to its timer and pin, at 0% duty. Set the
// timer's frequency first.
func (c *Channel) Configure(cfg ChannelConfig) error {
	if cfg.Timer == nil || cfg.Timer.res == 0 || cfg.Pin == pin.NoPin {
		return corehal.ErrInvalidConfig
	}
	initPeripheral()
	c.timer, c.pin, c.invert = cfg.Timer, cfg.Pin, cfg.Polarity == corepwm.ActiveLow
	off := uintptr(c.index) * 0x14
	store(regChHpoint+off, 0)
	store(regChConf0+off, uint32(c.timer.index))
	c.pin.ConnectOutput(pin.SigLEDC0+pin.Signal(c.index), c.invert)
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
	v := uint32(c.timer.index) | chParaUp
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
	store(regChDuty+off, ticks<<4) // 4 fractional bits
	store(regChConf1+off, conf1DutyStart|conf1DutyInc|conf1DutyNum1|conf1Cycle1)
	store(regChConf0+off, load(regChConf0+off)|chParaUp)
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
