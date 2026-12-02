//go:build stm32h7x7

package pwm

import (
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/cm7/hal/pin"
	corehal "pkg.si-go.dev/chip/core/hal"
	corepin "pkg.si-go.dev/chip/core/hal/pin"
)

// PinMapping describes a hardware timer output-compare route for a GPIO pin.
type PinMapping struct {
	Timer         Timer
	Channel       ChannelID
	Complementary bool
	AltFunc       corepin.Mode
}

// resolveTimerPin validates that p supports output compare on timer t (and
// optionally channel wantCh if non-zero) and returns the channel ID, whether
// the pin is the complementary TIMx_CHyN output, and the GPIO alternate
// function mode.
func resolveTimerPin(t Timer, p pin.Pin, wantCh ChannelID) (ch ChannelID, comp bool, af corepin.Mode, err error) {
	switch t {
	case TIM1:
		af = pin.Alt1
		switch p {
		case pin.PA8, pin.PE9, pin.PK1:
			ch, comp = CH1, false
		case pin.PA7, pin.PB13, pin.PE8, pin.PK0:
			ch, comp = CH1, true
		case pin.PA9, pin.PE11, pin.PJ11:
			ch, comp = CH2, false
		case pin.PB0, pin.PB14, pin.PE10, pin.PJ10:
			ch, comp = CH2, true
		case pin.PA10, pin.PE13, pin.PJ9:
			ch, comp = CH3, false
		case pin.PB1, pin.PB15, pin.PE12, pin.PJ8:
			ch, comp = CH3, true
		case pin.PA11, pin.PE14:
			ch, comp = CH4, false
		default:
			return 0, false, 0, corehal.ErrInvalidPinout
		}

	case TIM2:
		af = pin.Alt1
		switch p {
		case pin.PA0, pin.PA5, pin.PA15:
			ch = CH1
		case pin.PA1, pin.PB3:
			ch = CH2
		case pin.PA2, pin.PB10:
			ch = CH3
		case pin.PA3, pin.PB11:
			ch = CH4
		default:
			return 0, false, 0, corehal.ErrInvalidPinout
		}

	case TIM3:
		af = pin.Alt2
		switch p {
		case pin.PA6, pin.PB4, pin.PC6:
			ch = CH1
		case pin.PA7, pin.PB5, pin.PC7:
			ch = CH2
		case pin.PB0, pin.PC8:
			ch = CH3
		case pin.PB1, pin.PC9:
			ch = CH4
		default:
			return 0, false, 0, corehal.ErrInvalidPinout
		}

	case TIM4:
		af = pin.Alt2
		switch p {
		case pin.PB6, pin.PD12:
			ch = CH1
		case pin.PB7, pin.PD13:
			ch = CH2
		case pin.PB8, pin.PD14:
			ch = CH3
		case pin.PB9, pin.PD15:
			ch = CH4
		default:
			return 0, false, 0, corehal.ErrInvalidPinout
		}

	case TIM5:
		af = pin.Alt2
		switch p {
		case pin.PA0, pin.PH10:
			ch = CH1
		case pin.PA1, pin.PH11:
			ch = CH2
		case pin.PA2, pin.PH12:
			ch = CH3
		case pin.PA3, pin.PI0:
			ch = CH4
		default:
			return 0, false, 0, corehal.ErrInvalidPinout
		}

	case TIM8:
		af = pin.Alt3
		switch p {
		case pin.PC6, pin.PI5, pin.PJ8:
			ch, comp = CH1, false
		case pin.PA5, pin.PA7, pin.PH13, pin.PJ9:
			ch, comp = CH1, true
		case pin.PC7, pin.PI6, pin.PJ6, pin.PJ10:
			ch, comp = CH2, false
		case pin.PB0, pin.PB14, pin.PH14, pin.PJ7, pin.PJ11:
			ch, comp = CH2, true
		case pin.PC8, pin.PI7, pin.PK0:
			ch, comp = CH3, false
		case pin.PB1, pin.PB15, pin.PH15, pin.PK1:
			ch, comp = CH3, true
		case pin.PC9, pin.PI2:
			ch, comp = CH4, false
		default:
			return 0, false, 0, corehal.ErrInvalidPinout
		}

	case TIM12:
		af = pin.Alt2
		switch p {
		case pin.PB14, pin.PH6:
			ch = CH1
		case pin.PB15, pin.PH9:
			ch = CH2
		default:
			return 0, false, 0, corehal.ErrInvalidPinout
		}

	case TIM13:
		af = pin.Alt9
		switch p {
		case pin.PA6, pin.PF8:
			ch = CH1
		default:
			return 0, false, 0, corehal.ErrInvalidPinout
		}

	case TIM14:
		af = pin.Alt9
		switch p {
		case pin.PA7, pin.PF9:
			ch = CH1
		default:
			return 0, false, 0, corehal.ErrInvalidPinout
		}

	case TIM15:
		af = pin.Alt4
		switch p {
		case pin.PA2, pin.PE5:
			ch, comp = CH1, false
		case pin.PA1, pin.PE4:
			ch, comp = CH1, true
		case pin.PA3, pin.PE6:
			ch, comp = CH2, false
		default:
			return 0, false, 0, corehal.ErrInvalidPinout
		}

	case TIM16:
		af = pin.Alt1
		switch p {
		case pin.PB8, pin.PF6:
			ch, comp = CH1, false
		case pin.PB6, pin.PF8:
			ch, comp = CH1, true
		default:
			return 0, false, 0, corehal.ErrInvalidPinout
		}

	case TIM17:
		af = pin.Alt1
		switch p {
		case pin.PB9, pin.PF7:
			ch, comp = CH1, false
		case pin.PB7, pin.PF9:
			ch, comp = CH1, true
		default:
			return 0, false, 0, corehal.ErrInvalidPinout
		}

	default:
		return 0, false, 0, corehal.ErrInvalidConfig
	}

	if wantCh != 0 && ch != wantCh {
		return 0, false, 0, corehal.ErrInvalidPinout
	}
	return ch, comp, af, nil
}

// LookupPin returns a preferred default hardware timer mapping for p that
// avoids TIM2 (commonly used by the runtime monotonic clock) unless TIM2 is the
// only timer connected to p.
//
// On Arduino GIGA R1 WiFi, LookupPin maps D2..D13 to 12 non-overlapping
// channels across TIM1, TIM3, TIM4, TIM8, TIM12, and TIM15.
func LookupPin(p pin.Pin) (PinMapping, bool) {
	// Preferred non-conflicting primary routes first.
	preferred := [...]Timer{
		TIM15, TIM12, TIM16, TIM17, TIM13, TIM14,
		TIM3, TIM4, TIM8, TIM1, TIM5, TIM2,
	}

	// Specific overrides so GIGA R1 PWM header pins D2..D13 map to orthogonal
	// primary channels without colliding with each other:
	//   D2=PA3 (TIM15_CH2), D3=PA2 (TIM15_CH1), D4=PJ8 (TIM8_CH1),
	//   D5=PA7 (TIM3_CH2),  D6=PD13 (TIM4_CH2), D7=PB4 (TIM3_CH1),
	//   D8=PB8 (TIM16_CH1), D9=PB9 (TIM17_CH1), D10=PK1 (TIM1_CH1),
	//   D11=PJ10 (TIM8_CH2), D12=PJ11 (TIM1_CH2), D13=PH6 (TIM12_CH1).
	switch p {
	case pin.PA7:
		return PinMapping{Timer: TIM3, Channel: CH2, Complementary: false, AltFunc: pin.Alt2}, true
	case pin.PJ8:
		return PinMapping{Timer: TIM8, Channel: CH1, Complementary: false, AltFunc: pin.Alt3}, true
	case pin.PJ10:
		return PinMapping{Timer: TIM8, Channel: CH2, Complementary: false, AltFunc: pin.Alt3}, true
	case pin.PJ11:
		return PinMapping{Timer: TIM1, Channel: CH2, Complementary: false, AltFunc: pin.Alt1}, true
	case pin.PK1:
		return PinMapping{Timer: TIM1, Channel: CH1, Complementary: false, AltFunc: pin.Alt1}, true
	}

	// Pass 1: prefer primary (non-complementary) outputs on non-TIM2 timers.
	for _, t := range preferred {
		if t == TIM2 {
			continue
		}
		if ch, comp, af, err := resolveTimerPin(t, p, 0); err == nil && !comp {
			return PinMapping{Timer: t, Channel: ch, Complementary: false, AltFunc: af}, true
		}
	}
	// Pass 2: allow complementary CHxN outputs on non-TIM2 timers.
	for _, t := range preferred {
		if t == TIM2 {
			continue
		}
		if ch, comp, af, err := resolveTimerPin(t, p, 0); err == nil {
			return PinMapping{Timer: t, Channel: ch, Complementary: comp, AltFunc: af}, true
		}
	}
	// Pass 3: fall back to TIM2 if no other timer reaches p (e.g. PB3, PA15).
	if ch, comp, af, err := resolveTimerPin(TIM2, p, 0); err == nil {
		return PinMapping{Timer: TIM2, Channel: ch, Complementary: comp, AltFunc: af}, true
	}
	return PinMapping{}, false
}
