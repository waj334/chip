//go:build rp2350

// Package adc drives the RP2350 12-bit SAR ADC in single-shot mode.
//
// ADC channel n is GPIO26+n on the RP2350A (QFN-60, 4 channels) and GPIO40+n
// on the RP2350B (QFN-80, 8 channels). The on-chip temperature sensor is the
// channel after the last GPIO channel (see TemperatureChannel).
package adc

import (
	"sync"
	"sync/atomic"

	corehal "pkg.si-go.dev/chip/core/hal"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/hal/pin"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/reg/adc"
	"pkg.si-go.dev/chip/platform/raspberrypi/rp2350/reg/sysinfo"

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

// Adc is the RP2350 ADC. It implements core/hal/adc.ADC.
type Adc struct {
	mutex   sync.Mutex
	enabled bool
}

// ADC is the single RP2350 ADC.
var (
	adcInstance Adc
	ADC         = &adcInstance
)

// packageSel caches SYSINFO.PACKAGE_SEL + 1 (0 = not read yet).
var packageSel uint32

// qfn80 reports whether the chip is an RP2350B (SYSINFO.PACKAGE_SEL = 0).
// SYSINFO comes out of reset held; reading it in reset stalls the bus.
func qfn80() bool {
	v := atomic.LoadUint32(&packageSel)
	if v == 0 {
		rp2350.UnresetPeripheral(rp2350.ResetBitSysinfo)
		v = sysinfo.Sysinfo.Packagesel.Load()&1 + 1
		atomic.StoreUint32(&packageSel, v)
	}
	return v == 1
}

// NumChannels is the number of GPIO-connected ADC channels: 4 or 8.
func NumChannels() int {
	if qfn80() {
		return 8
	}
	return 4
}

// TemperatureChannel is the temperature sensor's channel number.
func TemperatureChannel() int {
	return NumChannels()
}

// ChannelPin returns the GPIO for ADC channel ch, or pin.NoPin for the
// temperature sensor or an invalid channel.
func ChannelPin(ch int) pin.Pin {
	if ch < 0 || ch >= NumChannels() {
		return pin.NoPin
	}
	if qfn80() {
		return pin.Pin(40 + ch)
	}
	return pin.Pin(26 + ch)
}

// Configure resets and enables the ADC. clk_adc (48 MHz) is set up at startup.
func (a *Adc) Configure() error {
	a.mutex.Lock()
	rp2350.ResetPeripheral(rp2350.ResetBitADC)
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
	start := rp2350.Micros()
	for adc.Adc.Cs.Load()&csReady == 0 {
		if rp2350.Micros()-start > readyTimeoutUs {
			return false
		}
	}
	return true
}

// Read implements core/hal/adc.ADC: one conversion on channel ch
// (0..TemperatureChannel()), left-justified to 16 bits.
func (a *Adc) Read(ch int) (uint16, error) {
	raw, err := a.ReadRaw(ch)
	return coreadc.Normalize(uint32(raw), Resolution), err
}

// ReadRaw performs one conversion on channel ch (0..TemperatureChannel()) and
// returns the raw 12-bit result (0..MaxValue).
func (a *Adc) ReadRaw(ch int) (uint16, error) {
	if !a.enabled {
		return 0, corehal.ErrInvalidState
	}
	if ch < 0 || ch > TemperatureChannel() {
		return 0, corehal.ErrInvalidParameter
	}
	a.mutex.Lock()
	cs := uint32(csEN) | (uint32(ch)<<csAinselSh)&csAinselMsk
	if ch == TemperatureChannel() {
		cs |= csTSEN
	}
	r := adc.Adc
	r.Cs.Store(cs)
	if !waitReady() {
		a.mutex.Unlock()
		return 0, corehal.ErrTimeout
	}
	r.Cs.Store(cs | csStartOnce)
	ok := waitReady()
	status := r.Cs.Load()
	result := uint16(r.Result.Load() & MaxValue)
	r.Cs.Store(csEN) // temperature sensor back off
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
	raw, err := a.ReadRaw(TemperatureChannel())
	if err != nil {
		return 0, err
	}
	microvolts := int64(raw) * 3_300_000 / (MaxValue + 1)
	return int32(27_000 - (microvolts-706_000)*1000/1721), nil
}
