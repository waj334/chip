//go:build stm32h7

package timer

import (
	"time"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/hal"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/reg/rcc"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/reg/tim6_7"
	corehal "pkg.si-go.dev/chip/core/hal"
	coretimer "pkg.si-go.dev/chip/core/hal/timer"
)

// BasicTIM identifies one STM32H7 16-bit basic timer (TIM6 or TIM7).
// BasicTIM implements core/hal/timer.Periodic and also supports hardware
// trigger output (TRGO) pacing for DAC conversions.
type BasicTIM uint8

var _ coretimer.Periodic = TIM6

const (
	TIM6 BasicTIM = 0
	TIM7 BasicTIM = 1
)

// TriggerOutput selects the Master Mode Selection (CR2.MMS) signal driven on
// TRGO.
type TriggerOutput uint8

const (
	TriggerReset  TriggerOutput = 0
	TriggerEnable TriggerOutput = 1
	TriggerUpdate TriggerOutput = 2
)

// BasicConfig configures a 16-bit basic timer (TIM6/TIM7).
type BasicConfig struct {
	// Prescaler divides the timer kernel clock by Prescaler+1.
	Prescaler uint16
	// Period is the number of prescaled ticks per update event (1..65536;
	// written to ARR as Period-1).
	Period uint32
	// MasterMode selects the TRGO signal (for example TriggerUpdate for DAC).
	MasterMode TriggerOutput
	// OnePulse stops the counter after a single update event.
	OnePulse bool
}

var basicCallbacks [2]func()

func (t BasicTIM) valid() bool { return t <= TIM7 }

func (t BasicTIM) enableClock() {
	if t == TIM6 {
		hal.EnableAPB1LClock(rcc.RegisterApb1lenrFieldTim6enMask)
	} else {
		hal.EnableAPB1LClock(rcc.RegisterApb1lenrFieldTim7enMask)
	}
}

func (t BasicTIM) irq() cortexm.Interrupt {
	if t == TIM6 {
		return stm32h7.IrqTim6Dac
	}
	return stm32h7.IrqTim7
}

// ClockHz returns the live APB1 timer kernel clock frequency derived from
// hclkHz and the hardware RCC prescaler registers.
func (t BasicTIM) ClockHz(hclkHz uint64) uint64 {
	return hal.APB1TimerFrequencyHz(hclkHz)
}

// Configure sets t's prescaler, period, and TRGO master mode without starting
// the counter.
func (t BasicTIM) Configure(cfg BasicConfig) error {
	if !t.valid() || cfg.Period == 0 || cfg.Period > 65536 || cfg.MasterMode > TriggerUpdate {
		return corehal.ErrInvalidParameter
	}
	t.enableClock()
	reg := tim6_7.Instances[t]
	reg.Cr1.Store(0)
	reg.Dier.Store(0)
	reg.Psc.SetPsc(cfg.Prescaler)
	reg.Arr.SetArr(uint16(cfg.Period - 1))
	reg.Egr.SetUg() // latch PSC/ARR into shadow registers before enabling TRGO
	reg.Sr.ClearUif()
	reg.Cr2.Store(uint32(cfg.MasterMode) << 4)
	if cfg.OnePulse {
		reg.Cr1.SetOpm(true)
	}
	return nil
}

// Start enables the basic timer counter.
func (t BasicTIM) Start() {
	if !t.valid() {
		return
	}
	tim6_7.Instances[t].Cr1.SetCen(true)
}

// Stop disables the basic timer counter and disarms any periodic callback.
func (t BasicTIM) Stop() {
	if !t.valid() {
		return
	}
	state := cortexm.DisableInterrupts()
	reg := tim6_7.Instances[t]
	reg.Cr1.SetCen(false)
	reg.Dier.SetUie(false)
	reg.Sr.ClearUif()
	basicCallbacks[t] = nil
	t.irq().Disable()
	cortexm.EnableInterrupts(state)
}

// StartPeriodic implements core/hal/timer.Periodic, invoking fn in interrupt
// context every period.
func (t BasicTIM) StartPeriodic(period time.Duration, fn func()) error {
	if !t.valid() || period <= 0 || fn == nil {
		return corehal.ErrInvalidParameter
	}
	hclk := hal.HpreFrequencyHz
	if hclk == 0 {
		hclk = hal.CoreFrequencyHz()
	}
	clkHz := t.ClockHz(hclk)
	if clkHz == 0 {
		return corehal.ErrInvalidState
	}

	totalTicks := (uint64(period)*clkHz + 500_000_000) / 1_000_000_000
	if totalTicks < 1 {
		totalTicks = 1
	}
	// Choose the smallest prescaler so ARR fits in 16 bits.
	psc := uint64(0)
	if totalTicks > 65536 {
		psc = (totalTicks - 1) / 65536
		if psc > 0xFFFF {
			return corehal.ErrInvalidParameter
		}
	}
	arr := (totalTicks + psc) / (psc + 1)
	if arr == 0 {
		arr = 1
	}
	if arr > 65536 {
		arr = 65536
	}

	state := cortexm.DisableInterrupts()
	if err := t.Configure(BasicConfig{
		Prescaler:  uint16(psc),
		Period:     uint32(arr),
		MasterMode: TriggerUpdate,
	}); err != nil {
		cortexm.EnableInterrupts(state)
		return err
	}
	basicCallbacks[t] = fn
	reg := tim6_7.Instances[t]
	reg.Dier.SetUie(true)
	irq := t.irq()
	irq.SetPriority(0x80)
	irq.Enable()
	reg.Cr1.SetCen(true)
	cortexm.EnableInterrupts(state)
	return nil
}

func handleBasicIRQ(t BasicTIM) {
	reg := tim6_7.Instances[t]
	if !reg.Sr.GetUif() {
		return
	}
	reg.Sr.ClearUif()
	if fn := basicCallbacks[t]; fn != nil {
		fn()
	}
}

//sigo:interrupt tim6DacHandler Tim6DacHandler
func tim6DacHandler() { handleBasicIRQ(TIM6) }

//sigo:interrupt tim7Handler Tim7Handler
func tim7Handler() { handleBasicIRQ(TIM7) }
