//go:build nrf52840

// Package adc drives the nRF52840 12-bit EasyDMA SAR ADC (SAADC) in calibrated
// single-shot mode across analog inputs AIN0..AIN7 and internal VDD (channel 8).
package adc

import (
	"sync"
	"unsafe"

	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/hal/pin"
	"pkg.si-go.dev/chip/arm/cortexm/platform/nordic/nrf52840/reg/saadc"
	corehal "pkg.si-go.dev/chip/core/hal"

	coreadc "pkg.si-go.dev/chip/core/hal/adc"
)

var _ coreadc.ADC = (*Saadc)(nil)

const (
	Resolution = 12
	MaxValue   = (1 << Resolution) - 1

	// Channels 0..7 map to AIN0..AIN7; ChannelVDD samples internal VDD.
	AIN0 = 0
	AIN1 = 1
	AIN2 = 2
	AIN3 = 3
	AIN4 = 4
	AIN5 = 5
	AIN6 = 6
	AIN7 = 7

	NumGPIOChannels = 8
	ChannelVDD      = 8
)

// Saadc is the nRF52840 SAADC successive-approximation analog-to-digital converter.
type Saadc struct {
	mutex   sync.Mutex
	enabled bool
	sample  int16
}

var (
	adcInstance Saadc
	SAADC       = &adcInstance
)

var ainPins = [NumGPIOChannels]pin.Pin{
	pin.P0_02, // AIN0
	pin.P0_03, // AIN1
	pin.P0_04, // AIN2
	pin.P0_05, // AIN3
	pin.P0_28, // AIN4
	pin.P0_29, // AIN5
	pin.P0_30, // AIN6
	pin.P0_31, // AIN7
}

// ChannelPin returns the GPIO corresponding to AIN channel ch (0..7), or
// pin.NoPin for ChannelVDD or an invalid channel.
func ChannelPin(ch int) pin.Pin {
	if ch < 0 || ch >= NumGPIOChannels {
		return pin.NoPin
	}
	return ainPins[ch]
}

// PinChannel returns the SAADC AIN index (0..7) for GPIO p, or -1 if p is not
// an analog input pin.
func PinChannel(p pin.Pin) int {
	for i, ap := range ainPins {
		if ap == p {
			return i
		}
	}
	return -1
}

// Configure enables the SAADC at 12-bit resolution and performs hardware offset
// self-calibration.
func (a *Saadc) Configure() error {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	r := saadc.Saadc
	r.Enable.Store(0)
	r.Intenclr.Store(0xFFFFFFFF)
	for i := 0; i < 8; i++ {
		r.Ch[i].Pselp.Store(0)
		r.Ch[i].Pseln.Store(0)
	}
	r.Resolution.Store(2) // 12-bit
	r.Oversample.Store(0)
	r.Samplerate.Store(0)
	r.Enable.Store(1)

	r.Eventscalibratedone.Store(0)
	r.Taskscalibrateoffset.Store(1)
	start := nrf52840.Micros()
	for r.Eventscalibratedone.Load() == 0 {
		if nrf52840.Micros()-start > 100_000 {
			r.Enable.Store(0)
			return corehal.ErrTimeout
		}
	}
	r.Eventscalibratedone.Store(0)
	r.Eventsstopped.Store(0)
	r.Tasksstop.Store(1)
	for r.Eventsstopped.Load() == 0 && nrf52840.Micros()-start < 110_000 {
	}
	r.Eventsstopped.Store(0)

	a.enabled = true
	return nil
}

// ConfigureChannel disconnects the digital input buffer and pulls on AIN ch.
func (a *Saadc) ConfigureChannel(ch int) error {
	if ch == ChannelVDD {
		return nil
	}
	p := ChannelPin(ch)
	if p == pin.NoPin {
		return corehal.ErrInvalidParameter
	}
	p.SetMode(pin.Analog)
	return nil
}

// Read implements core/hal/adc.ADC: one conversion on channel ch,
// left-justified to 16 bits.
func (a *Saadc) Read(ch int) (uint16, error) {
	raw, err := a.ReadRaw(ch)
	return coreadc.Normalize(uint32(raw), Resolution), err
}

// ReadRaw performs a single 12-bit conversion on channel ch (0..7 for
// AIN0..AIN7, or ChannelVDD for internal supply voltage) using Gain 1/6 and
// the internal 0.6 V reference (0..3.6 V full scale), returning a value in
// 0..4095.
func (a *Saadc) ReadRaw(ch int) (uint16, error) {
	if ch < 0 || ch > ChannelVDD {
		return 0, corehal.ErrInvalidParameter
	}
	if !a.enabled {
		if err := a.Configure(); err != nil {
			return 0, err
		}
	}

	a.mutex.Lock()
	defer a.mutex.Unlock()

	r := saadc.Saadc
	// PSELP encoding: 1 = AIN0 .. 8 = AIN7, 9 = VDD.
	psel := uint32(ch + 1)
	// CONFIG: RESP=0, RESN=0, GAIN=0 (1/6), REFSEL=0 (Internal 0.6V), TACQ=2 (10 us) << 16, MODE=0 (SE).
	const chCfg = uint32(2) << 16
	r.Ch[0].Config.Store(chCfg)
	r.Ch[0].Pseln.Store(0)
	r.Ch[0].Pselp.Store(psel)

	a.sample = 0
	r.Result.Ptr.Store(uint32(uintptr(unsafe.Pointer(&a.sample))))
	r.Result.Maxcnt.Store(1)
	r.Eventsstarted.Store(0)
	r.Eventsend.Store(0)
	r.Eventsstopped.Store(0)
	cortexm.DSB()

	r.Tasksstart.Store(1)
	start := nrf52840.Micros()
	for r.Eventsstarted.Load() == 0 {
		if nrf52840.Micros()-start > 10_000 {
			r.Ch[0].Pselp.Store(0)
			return 0, corehal.ErrTimeout
		}
	}
	r.Eventsstarted.Store(0)

	r.Taskssample.Store(1)
	for r.Eventsend.Load() == 0 {
		if nrf52840.Micros()-start > 20_000 {
			r.Tasksstop.Store(1)
			r.Ch[0].Pselp.Store(0)
			return 0, corehal.ErrTimeout
		}
	}
	r.Eventsend.Store(0)

	r.Tasksstop.Store(1)
	for r.Eventsstopped.Load() == 0 && nrf52840.Micros()-start < 30_000 {
	}
	r.Eventsstopped.Store(0)
	r.Ch[0].Pselp.Store(0)

	val := int(a.sample)
	if val < 0 {
		val = 0
	}
	if val > MaxValue {
		val = MaxValue
	}
	return uint16(val), nil
}

// ReadMillivolts converts a single-ended reading on ch into millivolts
// (3600 mV full scale with internal 0.6 V reference and 1/6 gain).
func (a *Saadc) ReadMillivolts(ch int) (uint32, error) {
	raw, err := a.ReadRaw(ch)
	if err != nil {
		return 0, err
	}
	return (uint32(raw)*3600 + 2048) / 4096, nil
}
