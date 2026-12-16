//go:build imxrt1062

// Package adc drives the two 12-bit SAR ADCs (ADC1 and ADC2) on the NXP i.MX
// RT1062 with hardware self-calibration and automatic pad keeper disable.
package adc

import (
	"runtime"
	"sync"

	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/adc1"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nxp/imxrt1062/reg/ccm"
	corehal "pkg.si-go.dev/chip/core/hal"
	coreadc "pkg.si-go.dev/chip/core/hal/adc"
)

const (
	// Resolution is the native conversion width in bits (12-bit: 0..4095).
	Resolution = 12
	MaxValue   = (1 << Resolution) - 1

	// ErrCalibration reports a failed hardware self-calibration.
	ErrCalibration corehal.Error = "adc: calibration failed"
	// ErrTimeout reports a timed-out conversion.
	ErrTimeout corehal.Error = "adc: conversion timeout"
)

// Averaging selects hardware oversampling count per conversion.
type Averaging uint8

const (
	Avg1  Averaging = 0
	Avg4  Averaging = 1
	Avg8  Averaging = 2
	Avg16 Averaging = 3
	Avg32 Averaging = 4
)

// Config configures an ADC converter.
type Config struct {
	Averaging Averaging
}

// Converter is an i.MX RT1062 12-bit SAR ADC peripheral (ADC1 or ADC2).
type Converter struct {
	index      uint8
	mutex      sync.Mutex
	configured bool
	avg        Averaging
}

var (
	ADC1 = &Converter{index: 0, avg: Avg8}
	ADC2 = &Converter{index: 1, avg: Avg8}
)

var _ coreadc.ADC = (*Converter)(nil)

type analogPinMap struct {
	p    pin.Pin
	mask uint8 // bit 0 = ADC1 valid, bit 1 = ADC2 valid
	ch1  uint8
	ch2  uint8
}

var analogPins = [...]analogPinMap{
	{pin.GPIO_AD_B1_11, 3, 0, 0},
	{pin.GPIO_AD_B0_12, 1, 1, 0},
	{pin.GPIO_AD_B0_13, 1, 2, 0},
	{pin.GPIO_AD_B0_14, 1, 3, 0},
	{pin.GPIO_AD_B0_15, 1, 4, 0},
	{pin.GPIO_AD_B1_12, 2, 0, 1},
	{pin.GPIO_AD_B1_13, 2, 0, 2},
	{pin.GPIO_AD_B1_14, 2, 0, 3},
	{pin.GPIO_AD_B1_15, 2, 0, 4},
	{pin.GPIO_AD_B1_00, 3, 5, 5},
	{pin.GPIO_AD_B1_01, 3, 6, 6},
	{pin.GPIO_AD_B1_02, 3, 7, 7},
	{pin.GPIO_AD_B1_03, 3, 8, 8},
	{pin.GPIO_AD_B1_04, 3, 9, 9},
	{pin.GPIO_AD_B1_05, 3, 10, 10},
	{pin.GPIO_AD_B1_06, 3, 11, 11},
	{pin.GPIO_AD_B1_07, 3, 12, 12},
	{pin.GPIO_AD_B1_08, 3, 13, 13},
	{pin.GPIO_AD_B1_09, 3, 14, 14},
	{pin.GPIO_AD_B1_10, 3, 15, 15},
}

// Configure un-gates the ADC clock, configures 12-bit conversion timing from
// IPG/8 (18.75 MHz ADCK), and runs hardware self-calibration.
func (a *Converter) Configure(cfg Config) error {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.avg = cfg.Averaging
	return a.initLocked()
}

func (a *Converter) initLocked() error {
	if a.index == 0 {
		ccm.Ccm.Ccgr1.StoreBits(3 << 16) // ADC1: CCGR1 CG8
	} else {
		ccm.Ccm.Ccgr1.StoreBits(3 << 8) // ADC2: CCGR1 CG4
	}

	hw := adc1.Instances[a.index]

	// CFG:
	//   ADICLK = 1 (IPG/2 = 75 MHz)
	//   MODE   = 2 (12-bit resolution)
	//   ADLSMP = 1 (long sample time)
	//   ADIV   = 2 (/4 => 18.75 MHz ADCK, well within 20 MHz 12-bit spec)
	//   ADSTS  = 3 (25 ADCK sample cycles for clean high-impedance sampling)
	//   ADHSC  = 1 (high-speed conversion sequence)
	//   OVWREN = 1 (allow result overwrite)
	cfgVal := uint32(1) | (2 << 2) | (1 << 4) | (2 << 5) | (3 << 8) | (1 << 10) | (1 << 16)
	var gcVal uint32
	if a.avg >= Avg4 && a.avg <= Avg32 {
		cfgVal |= uint32(a.avg-Avg4) << 14 // AVGS
		gcVal |= 1 << 5                    // AVGE
	}
	hw.Cfg.Store(cfgVal)
	hw.Gc.Store(gcVal)

	// Run hardware self-calibration (GC.CAL = bit 7).
	hw.Gs.Store(1 << 1) // clear CALF
	hw.Gc.Store(gcVal | (1 << 7))
	start := imxrt1062.Micros()
	for hw.Gc.Load()&(1<<7) != 0 {
		if imxrt1062.Micros()-start > 50_000 {
			return ErrTimeout
		}
		runtime.Gosched()
	}
	if hw.Gs.Load()&(1<<1) != 0 {
		hw.Gs.Store(1 << 1)
		return ErrCalibration
	}

	a.configured = true
	return nil
}

// ConfigurePin disables the digital pad keeper on p (`pin.Analog`) and returns
// its input channel number (0..15) on this ADC converter.
func (a *Converter) ConfigurePin(p pin.Pin) (int, error) {
	bit := uint8(1) << a.index
	for i := range analogPins {
		m := &analogPins[i]
		if m.p == p && (m.mask&bit) != 0 {
			p.SetMode(pin.Analog)
			if a.index == 0 {
				return int(m.ch1), nil
			}
			return int(m.ch2), nil
		}
	}
	return -1, corehal.ErrInvalidPinout
}

// LookupPin returns the preferred ADC converter (ADC1 or ADC2) and channel for
// an analog-capable pad, configuring the pad into high-impedance Analog mode.
func LookupPin(p pin.Pin) (*Converter, int, error) {
	for i := range analogPins {
		m := &analogPins[i]
		if m.p != p {
			continue
		}
		p.SetMode(pin.Analog)
		if m.mask&1 != 0 {
			return ADC1, int(m.ch1), nil
		}
		return ADC2, int(m.ch2), nil
	}
	return nil, -1, corehal.ErrInvalidPinout
}

// ReadRaw performs a single 12-bit conversion on channel (0..15) and returns 0..4095.
func (a *Converter) ReadRaw(channel int) (uint16, error) {
	if channel < 0 || channel > 15 {
		return 0, corehal.ErrInvalidParameter
	}
	a.mutex.Lock()
	defer a.mutex.Unlock()

	if !a.configured {
		if err := a.initLocked(); err != nil {
			return 0, err
		}
	}
	hw := adc1.Instances[a.index]
	hw.Hc0.Store(uint32(channel) & 0x1F) // AIEN=0, ADCH=channel triggers conversion
	start := imxrt1062.Micros()
	for hw.Hs.Load()&1 == 0 {
		if imxrt1062.Micros()-start > 10_000 {
			return 0, ErrTimeout
		}
	}
	return uint16(hw.R0.Load() & MaxValue), nil
}

// Read implements core/hal/adc.ADC, returning a 16-bit left-justified result.
func (a *Converter) Read(channel int) (uint16, error) {
	raw, err := a.ReadRaw(channel)
	if err != nil {
		return 0, err
	}
	return coreadc.Normalize(uint32(raw), Resolution), nil
}
