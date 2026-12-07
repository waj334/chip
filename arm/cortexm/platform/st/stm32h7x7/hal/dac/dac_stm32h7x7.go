//go:build stm32h7x7

// Package dac drives the STM32H7x7 12-bit DAC (DAC1, outputs DAC1_OUT1 on PA4
// and DAC1_OUT2 on PA5).
package dac

import (
	"sync"

	corehal "pkg.si-go.dev/chip/core/hal"

	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7x7/reg/dac"

	coredac "pkg.si-go.dev/chip/core/hal/dac"
)

var _ coredac.DAC = DAC1

// DAC identifies one STM32H7x7 DAC peripheral. It implements
// core/hal/dac.DAC with channels numbered as in the datasheet (1 and 2).
type DAC uint8

const (
	DAC1 DAC = 0
)

const (
	// Resolution is the conversion width in bits.
	Resolution = 12
	// NumChannels is the number of output channels per DAC.
	NumChannels = 2
)

var mutex sync.Mutex

// Config enables or disables one DAC output channel.
type Config struct {
	Enable bool
}

// Configure applies cfg to channel (1 or 2).
func (d DAC) Configure(channel int, cfg Config) error {
	if d != DAC1 {
		return corehal.ErrInvalidParameter
	}
	mutex.Lock()
	defer mutex.Unlock()
	switch channel {
	case 1:
		dac.Dac.Cr.SetEn1(cfg.Enable)
	case 2:
		dac.Dac.Cr.SetEn2(cfg.Enable)
	default:
		return corehal.ErrInvalidParameter
	}
	return nil
}

// Write implements core/hal/dac.DAC. value is 16-bit left-justified; the DAC
// outputs its top 12 bits.
func (d DAC) Write(channel int, value uint16) error {
	if d != DAC1 {
		return corehal.ErrInvalidParameter
	}
	code := uint16(coredac.Denormalize(value, Resolution))
	mutex.Lock()
	defer mutex.Unlock()
	switch channel {
	case 1:
		if !dac.Dac.Cr.GetEn1() {
			return corehal.ErrInvalidState
		}
		dac.Dac.Dhr12r1.SetDacc1dhr(code)
	case 2:
		if !dac.Dac.Cr.GetEn2() {
			return corehal.ErrInvalidState
		}
		dac.Dac.Dhr12r2.SetDacc2dhr(code)
	default:
		return corehal.ErrInvalidParameter
	}
	return nil
}
