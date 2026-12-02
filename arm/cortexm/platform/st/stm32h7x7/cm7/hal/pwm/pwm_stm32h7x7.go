//go:build stm32h7x7

// Package pwm drives the STM32H7x7 hardware general-purpose and advanced-control
// PWM timers (TIM1..TIM5, TIM8, TIM12..TIM17).
//
// Timer implements core/hal/pwm.Group and Channel implements
// core/hal/pwm.Channel without heap allocations. Preload registers (ARPE and
// OCxPE) are enabled so runtime duty-cycle and frequency updates take effect
// glitch-free on timer update boundaries.
package pwm

import (
	"sync"
	"sync/atomic"
	"time"
	"unsafe"
	"volatile"

	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/cm7/hal"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/cm7/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/cm7/reg/rcc"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/cm7/reg/tim12"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/cm7/reg/tim13_14"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/cm7/reg/tim15"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/cm7/reg/tim16_17"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/cm7/reg/tim1_8"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/cm7/reg/tim2_3_4_5"
	corehal "pkg.si-go.dev/chip/core/hal"
	corepin "pkg.si-go.dev/chip/core/hal/pin"
	corepwm "pkg.si-go.dev/chip/core/hal/pwm"
)

// Timer identifies a hardware PWM timer peripheral on STM32H7x7.
type Timer uint8

const (
	TIM1 Timer = iota
	TIM2
	TIM3
	TIM4
	TIM5
	TIM8
	TIM12
	TIM13
	TIM14
	TIM15
	TIM16
	TIM17
	timerCount
)

// ChannelID identifies an output-compare channel (1..4) on a Timer.
type ChannelID uint8

const (
	CH1 ChannelID = 1
	CH2 ChannelID = 2
	CH3 ChannelID = 3
	CH4 ChannelID = 4
)

// Common STM32 TIM register layout shared across TIM1..TIM17.
type timRegs struct {
	cr1   uint32
	cr2   uint32
	smcr  uint32
	dier  uint32
	sr    uint32
	egr   uint32
	ccmr1 uint32
	ccmr2 uint32
	ccer  uint32
	cnt   uint32
	psc   uint32
	arr   uint32
	rcr   uint32
	ccr   [4]uint32
	bdtr  uint32
}

const (
	cr1CEN      = uint32(1 << 0)
	cr1CMSMask  = uint32(0x3 << 5)
	cr1CMS3     = uint32(0x3 << 5) // Center-aligned mode 3 (up & down)
	cr1ARPE     = uint32(1 << 7)
	cr1CKDShift = 8
	cr1CKDMask  = uint32(0x3 << 8)

	egrUG = uint32(1 << 0)

	// Output compare PWM mode 1 (0b0110): active while CNT < CCRx, with preload
	// enabled (OCxPE = bit 3) and output mode selected (CCxS = 0b00).
	ocPWMMode1Preload = uint32((0x6 << 4) | (1 << 3))
	ocChannelFieldMask = uint32(0xFF) | uint32(1<<16) // CCxS..OCxCE + OCxM_3

	bdtrDTGMask = uint32(0xFF)
	bdtrOSSI    = uint32(1 << 10)
	bdtrOSSR    = uint32(1 << 11)
	bdtrMOE     = uint32(1 << 15)
)

// Config configures a hardware Timer timebase for PWM generation.
type Config struct {
	// Enable turns on the timer peripheral clock and starts its counter.
	Enable bool

	// Frequency sets the PWM carrier frequency in Hz (defaults to 1000 Hz when
	// both Frequency and Period are zero). Ignored when Period > 0.
	Frequency uint32

	// Period sets the PWM carrier period directly (for example 20*time.Millisecond
	// for 50 Hz servo control). Takes precedence over Frequency when > 0.
	Period time.Duration

	// Alignment selects EdgeAligned (default) or CenterAligned counting.
	// CenterAligned is supported on TIM1..TIM5 and TIM8.
	Alignment corepwm.Alignment

	// DeadTime inserts hardware dead-time between complementary CHx and CHxN
	// transitions on advanced/break timers (TIM1, TIM8, TIM15, TIM16, TIM17).
	DeadTime time.Duration
}

// ChannelConfig configures one output-compare PWM channel on a Timer.
type ChannelConfig struct {
	// Channel optionally selects CH1..CH4 explicitly. If 0, it is inferred from
	// Pin.
	Channel ChannelID

	// Pin is the GPIO pin driven by this PWM channel (either TIMx_CHy or, for
	// single-ended complementary routing, TIMx_CHyN). Required.
	Pin pin.Pin

	// ComplementaryPin optionally enables the matching TIMx_CHyN output alongside
	// Pin (TIMx_CHy) for half-bridge complementary motor control with dead-time.
	ComplementaryPin pin.Pin

	// Polarity sets the active logic level of Pin (ActiveHigh by default).
	Polarity corepwm.Polarity

	// ComplementaryPolarity sets the active logic level of ComplementaryPin when
	// ComplementaryPin != pin.NoPin (ActiveHigh by default, which outputs the
	// complement of OCxREF separated by DeadTime).
	ComplementaryPolarity corepwm.Polarity

	// OutputMode selects PushPull (default) or OpenDrain on the configured pin(s).
	OutputMode corepin.OutputMode

	// Speed selects the GPIO slew rate (defaults to HighSpeed if LowSpeed/zero).
	Speed corepin.SpeedMode

	// Pull configures the GPIO pull resistor (NoPull by default).
	Pull corepin.PullMode

	// Disabled leaves the channel output disabled initially when true; by
	// default ConfigureChannel enables the channel output at 0% duty.
	Disabled bool
}

// PinConfig configures a single GPIO pin for hardware PWM via ConfigurePin.
type PinConfig struct {
	Frequency  uint32
	Period     time.Duration
	Polarity   corepwm.Polarity
	OutputMode corepin.OutputMode
	Speed      corepin.SpeedMode
	Pull       corepin.PullMode
}

type timerState struct {
	mu         sync.Mutex
	configured bool
	alignment  corepwm.Alignment
	maxCompare uint32 // atomic
	freqHz     uint32 // atomic
	periodNs   int64  // atomic
	channels   [4]Channel
}

// Channel is a single hardware timer PWM channel. It implements
// core/hal/pwm.Channel without heap allocation.
type Channel struct {
	timer          Timer
	index          uint8 // 0..3
	configured     bool
	usePrimary     bool
	useComp        bool
	invertPrimary  bool
	invertComp     bool
	dutyTicks      uint32 // atomic
	enabled        uint32 // atomic (0 or 1)
}

var (
	states [timerCount]timerState

	_ corepwm.Group   = TIM1
	_ corepwm.Channel = (*Channel)(nil)
)

func (t Timer) regs() *timRegs {
	switch t {
	case TIM1:
		return (*timRegs)(unsafe.Pointer(tim1_8.Tim1))
	case TIM2:
		return (*timRegs)(unsafe.Pointer(tim2_3_4_5.Tim2))
	case TIM3:
		return (*timRegs)(unsafe.Pointer(tim2_3_4_5.Tim3))
	case TIM4:
		return (*timRegs)(unsafe.Pointer(tim2_3_4_5.Tim4))
	case TIM5:
		return (*timRegs)(unsafe.Pointer(tim2_3_4_5.Tim5))
	case TIM8:
		return (*timRegs)(unsafe.Pointer(tim1_8.Tim8))
	case TIM12:
		return (*timRegs)(unsafe.Pointer(tim12.Tim12))
	case TIM13:
		return (*timRegs)(unsafe.Pointer(tim13_14.Tim13))
	case TIM14:
		return (*timRegs)(unsafe.Pointer(tim13_14.Tim14))
	case TIM15:
		return (*timRegs)(unsafe.Pointer(tim15.Tim15))
	case TIM16:
		return (*timRegs)(unsafe.Pointer(tim16_17.Tim16))
	case TIM17:
		return (*timRegs)(unsafe.Pointer(tim16_17.Tim17))
	default:
		return nil
	}
}

func (t Timer) maxChannels() uint8 {
	switch t {
	case TIM1, TIM2, TIM3, TIM4, TIM5, TIM8:
		return 4
	case TIM12, TIM15:
		return 2
	case TIM13, TIM14, TIM16, TIM17:
		return 1
	default:
		return 0
	}
}

func (t Timer) counterMask() uint32 {
	switch t {
	case TIM2, TIM5:
		return 0xFFFF_FFFF
	default:
		return 0xFFFF
	}
}

func (t Timer) hasBreakFeature() bool {
	switch t {
	case TIM1, TIM8, TIM15, TIM16, TIM17:
		return true
	default:
		return false
	}
}

func (t Timer) supportsCenterAligned() bool {
	switch t {
	case TIM1, TIM2, TIM3, TIM4, TIM5, TIM8:
		return true
	default:
		return false
	}
}

func (t Timer) kernelClockHz() uint64 {
	switch t {
	case TIM1, TIM8, TIM15, TIM16, TIM17:
		return hal.Pclk2FrequencyHz * hal.TimerMultiplier(hal.D2ppre2)
	default:
		return hal.Pclk1FrequencyHz * hal.TimerMultiplier(hal.D2ppre1)
	}
}

func (t Timer) setClockEnabled(en bool) {
	switch t {
	case TIM1:
		rcc.Rcc.Apb2enr.SetTim1en(en)
	case TIM2:
		rcc.Rcc.Apb1lenr.SetTim2en(en)
	case TIM3:
		rcc.Rcc.Apb1lenr.SetTim3en(en)
	case TIM4:
		rcc.Rcc.Apb1lenr.SetTim4en(en)
	case TIM5:
		rcc.Rcc.Apb1lenr.SetTim5en(en)
	case TIM8:
		rcc.Rcc.Apb2enr.SetTim8en(en)
	case TIM12:
		rcc.Rcc.Apb1lenr.SetTim12en(en)
	case TIM13:
		rcc.Rcc.Apb1lenr.SetTim13en(en)
	case TIM14:
		rcc.Rcc.Apb1lenr.SetTim14en(en)
	case TIM15:
		rcc.Rcc.Apb2enr.SetTim15en(en)
	case TIM16:
		rcc.Rcc.Apb2enr.SetTim16en(en)
	case TIM17:
		rcc.Rcc.Apb2enr.SetTim17en(en)
	}
}

func (t Timer) resetPeripheral() {
	switch t {
	case TIM1:
		rcc.Rcc.Apb2rstr.SetTim1rst(true)
		for !rcc.Rcc.Apb2rstr.GetTim1rst() {
		}
		rcc.Rcc.Apb2rstr.SetTim1rst(false)
		for rcc.Rcc.Apb2rstr.GetTim1rst() {
		}
	case TIM2:
		rcc.Rcc.Apb1lrstr.SetTim2rst(true)
		for !rcc.Rcc.Apb1lrstr.GetTim2rst() {
		}
		rcc.Rcc.Apb1lrstr.SetTim2rst(false)
		for rcc.Rcc.Apb1lrstr.GetTim2rst() {
		}
	case TIM3:
		rcc.Rcc.Apb1lrstr.SetTim3rst(true)
		for !rcc.Rcc.Apb1lrstr.GetTim3rst() {
		}
		rcc.Rcc.Apb1lrstr.SetTim3rst(false)
		for rcc.Rcc.Apb1lrstr.GetTim3rst() {
		}
	case TIM4:
		rcc.Rcc.Apb1lrstr.SetTim4rst(true)
		for !rcc.Rcc.Apb1lrstr.GetTim4rst() {
		}
		rcc.Rcc.Apb1lrstr.SetTim4rst(false)
		for rcc.Rcc.Apb1lrstr.GetTim4rst() {
		}
	case TIM5:
		rcc.Rcc.Apb1lrstr.SetTim5rst(true)
		for !rcc.Rcc.Apb1lrstr.GetTim5rst() {
		}
		rcc.Rcc.Apb1lrstr.SetTim5rst(false)
		for rcc.Rcc.Apb1lrstr.GetTim5rst() {
		}
	case TIM8:
		rcc.Rcc.Apb2rstr.SetTim8rst(true)
		for !rcc.Rcc.Apb2rstr.GetTim8rst() {
		}
		rcc.Rcc.Apb2rstr.SetTim8rst(false)
		for rcc.Rcc.Apb2rstr.GetTim8rst() {
		}
	case TIM12:
		rcc.Rcc.Apb1lrstr.SetTim12rst(true)
		for !rcc.Rcc.Apb1lrstr.GetTim12rst() {
		}
		rcc.Rcc.Apb1lrstr.SetTim12rst(false)
		for rcc.Rcc.Apb1lrstr.GetTim12rst() {
		}
	case TIM13:
		rcc.Rcc.Apb1lrstr.SetTim13rst(true)
		for !rcc.Rcc.Apb1lrstr.GetTim13rst() {
		}
		rcc.Rcc.Apb1lrstr.SetTim13rst(false)
		for rcc.Rcc.Apb1lrstr.GetTim13rst() {
		}
	case TIM14:
		rcc.Rcc.Apb1lrstr.SetTim14rst(true)
		for !rcc.Rcc.Apb1lrstr.GetTim14rst() {
		}
		rcc.Rcc.Apb1lrstr.SetTim14rst(false)
		for rcc.Rcc.Apb1lrstr.GetTim14rst() {
		}
	case TIM15:
		rcc.Rcc.Apb2rstr.SetTim15rst(true)
		for !rcc.Rcc.Apb2rstr.GetTim15rst() {
		}
		rcc.Rcc.Apb2rstr.SetTim15rst(false)
		for rcc.Rcc.Apb2rstr.GetTim15rst() {
		}
	case TIM16:
		rcc.Rcc.Apb2rstr.SetTim16rst(true)
		for !rcc.Rcc.Apb2rstr.GetTim16rst() {
		}
		rcc.Rcc.Apb2rstr.SetTim16rst(false)
		for rcc.Rcc.Apb2rstr.GetTim16rst() {
		}
	case TIM17:
		rcc.Rcc.Apb2rstr.SetTim17rst(true)
		for !rcc.Rcc.Apb2rstr.GetTim17rst() {
		}
		rcc.Rcc.Apb2rstr.SetTim17rst(false)
		for rcc.Rcc.Apb2rstr.GetTim17rst() {
		}
	}
}

// Configure initializes or disables the hardware PWM timer timebase.
func (t Timer) Configure(cfg Config) error {
	if t >= timerCount {
		return corehal.ErrInvalidConfig
	}
	if cfg.Alignment == corepwm.CenterAligned && !t.supportsCenterAligned() {
		return corehal.ErrInvalidConfig
	}
	if cfg.DeadTime > 0 && !t.hasBreakFeature() {
		return corehal.ErrInvalidConfig
	}

	st := &states[t]
	st.mu.Lock()

	if !cfg.Enable {
		if st.configured {
			r := t.regs()
			volatile.StoreUint32(&r.cr1, volatile.LoadUint32(&r.cr1)&^cr1CEN)
			if t.hasBreakFeature() {
				volatile.StoreUint32(&r.bdtr, 0)
			}
		}
		t.resetPeripheral()
		t.setClockEnabled(false)
		st.configured = false
		atomic.StoreUint32(&st.maxCompare, 0)
		atomic.StoreUint32(&st.freqHz, 0)
		atomic.StoreInt64(&st.periodNs, 0)
		for i := range st.channels {
			st.channels[i] = Channel{}
		}
		st.mu.Unlock()
		return nil
	}

	clkHz := t.kernelClockHz()
	tb, err := solveTimebase(clkHz, cfg.Frequency, cfg.Period, t.counterMask(), cfg.Alignment)
	if err != nil {
		st.mu.Unlock()
		return err
	}

	var ckd, dtg uint8
	if cfg.DeadTime > 0 {
		ckd, dtg, err = encodeDeadTime(clkHz, cfg.DeadTime)
		if err != nil {
			st.mu.Unlock()
			return err
		}
	}

	t.resetPeripheral()
	t.setClockEnabled(true)
	// Read back RCC enable to ensure peripheral bus clock is active before first
	// register write on Cortex-M7.
	r := t.regs()
	_ = volatile.LoadUint32(&r.cr1)

	volatile.StoreUint32(&r.cr1, 0)
	volatile.StoreUint32(&r.dier, 0)
	volatile.StoreUint32(&r.ccer, 0)

	cr1 := cr1ARPE | (uint32(ckd) << cr1CKDShift)
	if cfg.Alignment == corepwm.CenterAligned {
		cr1 |= cr1CMS3
	}
	volatile.StoreUint32(&r.cr1, cr1)
	volatile.StoreUint32(&r.psc, uint32(tb.psc))
	volatile.StoreUint32(&r.arr, tb.arr)
	volatile.StoreUint32(&r.cnt, 0)
	for i := uint8(0); i < t.maxChannels(); i++ {
		volatile.StoreUint32(&r.ccr[i], 0)
		st.channels[i] = Channel{timer: t, index: i}
	}

	// Latch PSC and ARR into shadow registers immediately.
	volatile.StoreUint32(&r.egr, egrUG)
	volatile.StoreUint32(&r.sr, 0)

	if t.hasBreakFeature() {
		bdtr := bdtrMOE | bdtrOSSR | bdtrOSSI | (uint32(dtg) & bdtrDTGMask)
		volatile.StoreUint32(&r.bdtr, bdtr)
	}

	volatile.StoreUint32(&r.cr1, cr1|cr1CEN)

	st.configured = true
	st.alignment = cfg.Alignment
	atomic.StoreUint32(&st.maxCompare, tb.maxCompare)
	atomic.StoreUint32(&st.freqHz, tb.actualHz)
	atomic.StoreInt64(&st.periodNs, tb.actualNs)

	st.mu.Unlock()
	return nil
}

// ConfigureChannel attaches a GPIO pin (and optional complementary pin) to a
// channel on an already-configured Timer and returns its static Channel handle.
func (t Timer) ConfigureChannel(cfg ChannelConfig) (*Channel, error) {
	if t >= timerCount {
		return nil, corehal.ErrInvalidConfig
	}
	if cfg.Pin == pin.NoPin {
		return nil, corehal.ErrInvalidPinout
	}

	chID, isComp, af, err := resolveTimerPin(t, cfg.Pin, cfg.Channel)
	if err != nil {
		return nil, err
	}
	idx := uint8(chID - 1)
	if idx >= t.maxChannels() {
		return nil, corehal.ErrInvalidPinout
	}

	var compAF corepin.Mode
	hasCompPin := cfg.ComplementaryPin != pin.NoPin
	if hasCompPin {
		if isComp {
			// When ComplementaryPin is also supplied, Pin must be the primary CHx
			// output and ComplementaryPin must be the matching CHxN output.
			return nil, corehal.ErrInvalidPinout
		}
		compCh, compFlag, cAF, err := resolveTimerPin(t, cfg.ComplementaryPin, chID)
		if err != nil || compCh != chID || !compFlag {
			return nil, corehal.ErrInvalidPinout
		}
		compAF = cAF
	}

	st := &states[t]
	st.mu.Lock()
	if !st.configured {
		st.mu.Unlock()
		return nil, corehal.ErrInvalidState
	}

	r := t.regs()
	ch := &st.channels[idx]

	// Disable channel outputs in CCER before reconfiguring CCMR / polarity.
	shift := uint32(idx) * 4
	ccer := volatile.LoadUint32(&r.ccer)
	ccer &^= 0xF << shift
	volatile.StoreUint32(&r.ccer, ccer)

	// Set CCRx = 0 (0% duty) initially unless preserving prior duty.
	atomic.StoreUint32(&ch.dutyTicks, 0)
	volatile.StoreUint32(&r.ccr[idx], 0)

	// Configure PWM Mode 1 + OCxPE preload in CCMR1 (CH1/CH2) or CCMR2 (CH3/CH4).
	if idx < 2 {
		ccmr := volatile.LoadUint32(&r.ccmr1)
		if idx == 0 {
			ccmr = (ccmr &^ ocChannelFieldMask) | ocPWMMode1Preload
		} else {
			ccmr = (ccmr &^ (ocChannelFieldMask << 8)) | (ocPWMMode1Preload << 8)
		}
		volatile.StoreUint32(&r.ccmr1, ccmr)
	} else {
		ccmr := volatile.LoadUint32(&r.ccmr2)
		if idx == 2 {
			ccmr = (ccmr &^ ocChannelFieldMask) | ocPWMMode1Preload
		} else {
			ccmr = (ccmr &^ (ocChannelFieldMask << 8)) | (ocPWMMode1Preload << 8)
		}
		volatile.StoreUint32(&r.ccmr2, ccmr)
	}

	speed := cfg.Speed
	if speed == 0 {
		speed = pin.HighSpeed
	}
	configureAFPin(cfg.Pin, af, cfg.OutputMode, speed, cfg.Pull)
	if hasCompPin {
		configureAFPin(cfg.ComplementaryPin, compAF, cfg.OutputMode, speed, cfg.Pull)
	}

	ch.timer = t
	ch.index = idx
	ch.configured = true
	if isComp {
		ch.usePrimary = false
		ch.useComp = true
		ch.invertPrimary = false
		ch.invertComp = cfg.Polarity == corepwm.ActiveLow
	} else {
		ch.usePrimary = true
		ch.useComp = hasCompPin
		ch.invertPrimary = cfg.Polarity == corepwm.ActiveLow
		ch.invertComp = cfg.ComplementaryPolarity == corepwm.ActiveLow
	}

	enableNow := !cfg.Disabled
	if enableNow {
		atomic.StoreUint32(&ch.enabled, 1)
	} else {
		atomic.StoreUint32(&ch.enabled, 0)
	}
	applyCCERLocked(r, ch, enableNow)

	st.mu.Unlock()
	return ch, nil
}

// ConfigurePin selects a default non-conflicting hardware timer for p via
// LookupPin, initializes the timer if needed, and configures p as a PWM output.
// If p has no hardware timer alternate function (such as PI12/PJ13/PE3), it
// returns corehal.ErrInvalidPinout so callers can fall back to core/hal/pwm's
// SoftwareGroup.
func ConfigurePin(p pin.Pin, cfg PinConfig) (*Channel, error) {
	mapping, ok := LookupPin(p)
	if !ok {
		return nil, corehal.ErrInvalidPinout
	}

	t := mapping.Timer
	st := &states[t]
	st.mu.Lock()
	alreadyConfigured := st.configured
	st.mu.Unlock()

	if !alreadyConfigured {
		if err := t.Configure(Config{
			Enable:    true,
			Frequency: cfg.Frequency,
			Period:    cfg.Period,
		}); err != nil {
			return nil, err
		}
	} else if cfg.Period > 0 {
		if err := t.SetPeriod(cfg.Period); err != nil {
			return nil, err
		}
	} else if cfg.Frequency > 0 && t.Frequency() != cfg.Frequency {
		if err := t.SetFrequency(cfg.Frequency); err != nil {
			return nil, err
		}
	}

	return t.ConfigureChannel(ChannelConfig{
		Channel:    mapping.Channel,
		Pin:        p,
		Polarity:   cfg.Polarity,
		OutputMode: cfg.OutputMode,
		Speed:      cfg.Speed,
		Pull:       cfg.Pull,
	})
}

func configureAFPin(p pin.Pin, af corepin.Mode, outMode corepin.OutputMode, speed corepin.SpeedMode, pull corepin.PullMode) {
	p.SetOutputMode(outMode)
	p.SetSpeedMode(speed)
	p.SetPullMode(pull)
	p.SetMode(pin.AltFunction | af)
}

func applyCCERLocked(r *timRegs, ch *Channel, enabled bool) {
	shift := uint32(ch.index) * 4
	var bits uint32
	if ch.invertPrimary {
		bits |= 1 << 1 // CCxP
	}
	if ch.invertComp {
		bits |= 1 << 3 // CCxNP
	}
	if enabled {
		if ch.usePrimary {
			bits |= 1 << 0 // CCxE
		}
		if ch.useComp {
			bits |= 1 << 2 // CCxNE
		}
	}
	ccer := volatile.LoadUint32(&r.ccer)
	ccer = (ccer &^ (0xF << shift)) | (bits << shift)
	volatile.StoreUint32(&r.ccer, ccer)
}

// Max returns the full-scale compare count (100% duty) for the timer.
func (t Timer) Max() uint32 {
	if t >= timerCount {
		return 0
	}
	return atomic.LoadUint32(&states[t].maxCompare)
}

// Frequency returns the configured PWM carrier frequency in Hz.
func (t Timer) Frequency() uint32 {
	if t >= timerCount {
		return 0
	}
	return atomic.LoadUint32(&states[t].freqHz)
}

// Period returns the configured PWM carrier period.
func (t Timer) Period() time.Duration {
	if t >= timerCount {
		return 0
	}
	return time.Duration(atomic.LoadInt64(&states[t].periodNs))
}

// SetFrequency updates the carrier frequency in Hz while rescaling active
// channels to preserve their relative duty ratios.
func (t Timer) SetFrequency(hz uint32) error {
	if hz == 0 {
		return corehal.ErrInvalidParameter
	}
	return t.updateTimebase(hz, 0)
}

// SetPeriod updates the carrier period while rescaling active channels to
// preserve their relative duty ratios.
func (t Timer) SetPeriod(period time.Duration) error {
	if period <= 0 {
		return corehal.ErrInvalidParameter
	}
	return t.updateTimebase(0, period)
}

func (t Timer) updateTimebase(freqHz uint32, period time.Duration) error {
	if t >= timerCount {
		return corehal.ErrInvalidConfig
	}
	st := &states[t]
	st.mu.Lock()
	if !st.configured {
		st.mu.Unlock()
		return corehal.ErrInvalidState
	}

	tb, err := solveTimebase(t.kernelClockHz(), freqHz, period, t.counterMask(), st.alignment)
	if err != nil {
		st.mu.Unlock()
		return err
	}

	r := t.regs()
	oldMax := atomic.LoadUint32(&st.maxCompare)
	oldPSC := uint16(volatile.LoadUint32(&r.psc))

	volatile.StoreUint32(&r.psc, uint32(tb.psc))
	volatile.StoreUint32(&r.arr, tb.arr)

	maxCh := t.maxChannels()
	for i := uint8(0); i < maxCh; i++ {
		ch := &st.channels[i]
		if !ch.configured {
			continue
		}
		oldDuty := atomic.LoadUint32(&ch.dutyTicks)
		newDuty := corepwm.RescaleTicks(oldDuty, oldMax, tb.maxCompare)
		atomic.StoreUint32(&ch.dutyTicks, newDuty)
		volatile.StoreUint32(&r.ccr[i], newDuty)
	}

	// PSC and ARR are preloaded; if PSC changed or current CNT exceeds new ARR,
	// trigger UG so the new prescaler takes effect immediately rather than
	// waiting up to several seconds on a slow previous period.
	if oldPSC != tb.psc || volatile.LoadUint32(&r.cnt) > tb.arr {
		volatile.StoreUint32(&r.egr, egrUG)
		volatile.StoreUint32(&r.sr, 0)
	}

	atomic.StoreUint32(&st.maxCompare, tb.maxCompare)
	atomic.StoreUint32(&st.freqHz, tb.actualHz)
	atomic.StoreInt64(&st.periodNs, tb.actualNs)

	st.mu.Unlock()
	return nil
}

// Timer returns the hardware Timer owning c.
func (c *Channel) Timer() Timer {
	if c == nil {
		return timerCount
	}
	return c.timer
}

// ID returns the 1-based ChannelID (CH1..CH4) of c.
func (c *Channel) ID() ChannelID {
	if c == nil {
		return 0
	}
	return ChannelID(c.index + 1)
}

// Enable turns the hardware PWM channel output(s) on or off.
func (c *Channel) Enable(enabled bool) {
	if c == nil || c.timer >= timerCount {
		return
	}
	st := &states[c.timer]
	st.mu.Lock()
	if st.configured && c.configured {
		if enabled {
			atomic.StoreUint32(&c.enabled, 1)
		} else {
			atomic.StoreUint32(&c.enabled, 0)
		}
		applyCCERLocked(c.timer.regs(), c, enabled)
	}
	st.mu.Unlock()
}

// Enabled reports whether the channel output is enabled.
func (c *Channel) Enabled() bool {
	if c == nil {
		return false
	}
	return atomic.LoadUint32(&c.enabled) != 0
}

// Max returns the full-scale compare value (100% duty).
func (c *Channel) Max() uint32 {
	if c == nil || c.timer >= timerCount {
		return 0
	}
	return atomic.LoadUint32(&states[c.timer].maxCompare)
}

// Duty returns the current compare count in [0, Max()].
func (c *Channel) Duty() uint32 {
	if c == nil {
		return 0
	}
	return atomic.LoadUint32(&c.dutyTicks)
}

// Set writes the compare register in [0, Max()] with zero allocations and no
// mutex lock on the fast path (CCRx is a single atomic 32-bit MMIO write
// buffered by OCxPE preload).
func (c *Channel) Set(ticks uint32) {
	if c == nil || !c.configured || c.timer >= timerCount {
		return
	}
	max := atomic.LoadUint32(&states[c.timer].maxCompare)
	if ticks > max {
		ticks = max
	}
	atomic.StoreUint32(&c.dutyTicks, ticks)
	r := c.timer.regs()
	volatile.StoreUint32(&r.ccr[c.index], ticks)
}

// SetDuty sets the channel duty cycle as the rounded fraction num/denom.
func (c *Channel) SetDuty(num, denom uint32) error {
	if c == nil || !c.configured || c.timer >= timerCount {
		return corehal.ErrInvalidState
	}
	max := atomic.LoadUint32(&states[c.timer].maxCompare)
	ticks, ok := corepwm.ScaleDuty(num, denom, max)
	if !ok {
		return corehal.ErrInvalidParameter
	}
	c.Set(ticks)
	return nil
}

// SetPulseWidth sets the active pulse duration within Period() (for example
// 1500*time.Microsecond on a 50 Hz servo channel).
func (c *Channel) SetPulseWidth(width time.Duration) error {
	if c == nil || !c.configured || c.timer >= timerCount {
		return corehal.ErrInvalidState
	}
	st := &states[c.timer]
	period := time.Duration(atomic.LoadInt64(&st.periodNs))
	max := atomic.LoadUint32(&st.maxCompare)
	ticks, ok := corepwm.PulseWidthToTicks(width, period, max)
	if !ok {
		return corehal.ErrInvalidState
	}
	c.Set(ticks)
	return nil
}

// Frequency returns the carrier frequency in Hz.
func (c *Channel) Frequency() uint32 {
	if c == nil {
		return 0
	}
	return c.timer.Frequency()
}

// Period returns the carrier period.
func (c *Channel) Period() time.Duration {
	if c == nil {
		return 0
	}
	return c.timer.Period()
}
