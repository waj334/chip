//go:build rp2040

// Package adc drives the RP2040 12-bit SAR ADC in single-shot mode.
//
// ADC channels 0..3 are GPIO26..GPIO29; channel 4 is the on-chip
// temperature sensor (TemperatureChannel).
package adc

import (
	"sync"

	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/raspberrypi/rp2040/reg/adc"
	corehal "pkg.si-go.dev/chip/core/hal"

	coreadc "pkg.si-go.dev/chip/core/hal/adc"
)

var _ coreadc.ADC = (*Adc)(nil)

// Resolution is the conversion width in bits; ReadRaw returns 0..MaxValue.
const (
	Resolution = 12
	MaxValue   = 1<<Resolution - 1
)

// ErrConversion reports a conversion the ADC flagged as erroneous.
const ErrConversion corehal.Error = "adc: conversion error"

const (
	csEN        = adc.RegisterCsFieldEnMask
	csTSEN      = adc.RegisterCsFieldTsenMask
	csStartOnce = adc.RegisterCsFieldStartonceMask
	csReady     = adc.RegisterCsFieldReadyMask
	csErr       = adc.RegisterCsFieldErrMask
	csAinselSh  = adc.RegisterCsFieldAinselShift
	csAinselMsk = adc.RegisterCsFieldAinselMask

	// A conversion takes 96 clk_adc cycles (2 µs at 48 MHz).
	readyTimeoutUs = 100
)

// Adc is the RP2040 ADC. It implements core/hal/adc.ADC.
type Adc struct {
	mutex   sync.Mutex
	enabled bool
}

// ADC is the single RP2040 ADC.
var (
	adcInstance Adc
	ADC         = &adcInstance
)

const (
	// NumChannels is the number of GPIO-connected ADC channels.
	NumChannels = 4
	// TemperatureChannel is the temperature sensor's channel number.
	TemperatureChannel = 4
)

// ChannelPin returns the GPIO for ADC channel ch, or pin.NoPin for the
// temperature sensor or an invalid channel.
func ChannelPin(ch int) pin.Pin {
	if ch < 0 || ch >= NumChannels {
		return pin.NoPin
	}
	return pin.GPIO26 + pin.Pin(ch)
}

// Configure resets and enables the ADC. clk_adc (48 MHz) is set up at startup.
func (a *Adc) Configure() error {
	a.mutex.Lock()
	rp2040.ResetPeripheral(rp2040.ResetBitADC)
	adc.Adc.Cs.Store(csEN)
	ok := waitReady()
	a.enabled = ok
	a.mutex.Unlock()
	if !ok {
		return corehal.ErrTimeout
	}
	return nil
}

// ConfigureChannel switches the pad of GPIO channel ch to analog: digital
// input, output and pulls disabled.
func (a *Adc) ConfigureChannel(ch int) error {
	p := ChannelPin(ch)
	if p == pin.NoPin {
		return corehal.ErrInvalidParameter
	}
	p.SetMode(pin.Analog)
	return nil
}

func waitReady() bool {
	start := rp2040.Micros()
	for adc.Adc.Cs.Load()&csReady == 0 {
		if rp2040.Micros()-start > readyTimeoutUs {
			return false
		}
	}
	return true
}

// Read implements core/hal/adc.ADC: one conversion on channel ch
// (0..TemperatureChannel), left-justified to 16 bits.
func (a *Adc) Read(ch int) (uint16, error) {
	raw, err := a.ReadRaw(ch)
	return coreadc.Normalize(uint32(raw), Resolution), err
}

// ReadRaw performs one conversion on channel ch (0..TemperatureChannel) and
// returns the raw 12-bit result (0..MaxValue).
func (a *Adc) ReadRaw(ch int) (uint16, error) {
	if !a.enabled {
		return 0, corehal.ErrInvalidState
	}
	if ch < 0 || ch > TemperatureChannel {
		return 0, corehal.ErrInvalidParameter
	}
	a.mutex.Lock()
	r := adc.Adc
	prevTSEN := r.Cs.Load() & csTSEN
	cs := uint32(csEN) | prevTSEN | (uint32(ch)<<csAinselSh)&csAinselMsk
	if ch == TemperatureChannel {
		cs |= csTSEN
	}
	r.Cs.Store(cs)
	if ch == TemperatureChannel && prevTSEN == 0 {
		// Wait ~50 µs for the internal temperature sensor bias source to settle
		// on initial enable, then keep TS_EN enabled for subsequent reads.
		t0 := rp2040.Micros()
		for rp2040.Micros()-t0 < 50 {
		}
	}
	if !waitReady() {
		a.mutex.Unlock()
		return 0, corehal.ErrTimeout
	}
	r.Cs.Store(cs | csStartOnce)
	ok := waitReady()
	status := r.Cs.Load()
	result := uint16(r.Result.Load() & MaxValue)
	a.mutex.Unlock()
	switch {
	case !ok:
		return 0, corehal.ErrTimeout
	case status&csErr != 0:
		return 0, ErrConversion
	}
	return result, nil
}

// ReadMillivolts converts channel ch and scales it to millivolts against
// vrefMillivolts (3300 on boards that tie ADC_AVDD to 3.3 V).
func (a *Adc) ReadMillivolts(ch int, vrefMillivolts uint32) (uint32, error) {
	raw, err := a.ReadRaw(ch)
	if err != nil {
		return 0, err
	}
	return uint32((uint64(raw)*uint64(vrefMillivolts) + MaxValue/2) / MaxValue), nil
}

// ReadTemperature returns the die temperature in millidegrees Celsius,
// assuming a 3.3 V ADC reference: T = 27 - (V - 0.706) / 0.001721.
func (a *Adc) ReadTemperature() (int32, error) {
	raw, err := a.ReadRaw(TemperatureChannel)
	if err != nil {
		return 0, err
	}
	microvolts := int64(raw) * 3_300_000 / (MaxValue + 1)
	return int32(27_000 - (microvolts-706_000)*1000/1721), nil
}
