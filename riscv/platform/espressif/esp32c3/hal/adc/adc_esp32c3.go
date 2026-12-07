//go:build esp32c3

// Package adc reads the ESP32-C3's SAR ADC1 in one-shot mode: 12-bit
// conversions on GPIO0-GPIO4 (channels 0-4). Each attenuation's offset is
// self-calibrated against the internal ground on first use; readings are
// raw codes without the eFuse gain correction, so expect a few percent of
// gain error when converting to volts.
package adc

import (
	"sync"
	"unsafe"
	"volatile"

	corehal "pkg.si-go.dev/chip/core/hal"
	"pkg.si-go.dev/chip/riscv/platform/espressif/esp32c3"
	"pkg.si-go.dev/chip/riscv/platform/espressif/esp32c3/hal/pin"

	coreadc "pkg.si-go.dev/chip/core/hal/adc"
)

// Attenuation sets the input range (approximate, without calibration).
type Attenuation uint8

const (
	Atten0dB   Attenuation = 0 // up to about 750 mV
	Atten2_5dB Attenuation = 1 // up to about 1050 mV
	Atten6dB   Attenuation = 2 // up to about 1300 mV
	Atten11dB  Attenuation = 3 // up to about 2500 mV
)

// Channel is an ADC1 input.
type Channel struct {
	pin   pin.Pin
	index uint8
	atten Attenuation
}

var (
	channels = [5]Channel{
		{pin: pin.GPIO0, index: 0, atten: Atten11dB},
		{pin: pin.GPIO1, index: 1, atten: Atten11dB},
		{pin: pin.GPIO2, index: 2, atten: Atten11dB},
		{pin: pin.GPIO3, index: 3, atten: Atten11dB},
		{pin: pin.GPIO4, index: 4, atten: Atten11dB},
	}
	CH0 = &channels[0] // GPIO0
	CH1 = &channels[1] // GPIO1
	CH2 = &channels[2] // GPIO2
	CH3 = &channels[3] // GPIO3
	CH4 = &channels[4] // GPIO4

	mutex       sync.Mutex
	initialized bool

	// Calibrated initial codes per attenuation (0: not yet calibrated).
	initCodes   [4]uint16
	currentCode uint16 = 0xFFFF
)

const (
	// Resolution is the conversion width in bits.
	Resolution = 12
	// Max is the full-scale raw reading.
	Max = 1<<Resolution - 1
)

// SARADC is the SAR ADC1 controller as a multi-channel converter. It
// implements core/hal/adc.ADC; channel n is CHn (GPIOn) at the attenuation
// set by CHn.Configure (11 dB by default).
type SARADC struct{}

var (
	adc1Instance SARADC

	// ADC1 is SAR ADC1.
	ADC1 = &adc1Instance
)

var _ coreadc.ADC = ADC1

// Read implements core/hal/adc.ADC: one conversion of channel (0..4),
// left-justified to 16 bits.
func (*SARADC) Read(channel int) (uint16, error) {
	if channel < 0 || channel >= len(channels) {
		return 0, corehal.ErrInvalidParameter
	}
	raw, err := channels[channel].Read()
	return coreadc.Normalize(uint32(raw), Resolution), err
}

const (
	base = 0x6004_0000

	regCtrl     = 0x00
	regOnetime  = 0x20
	regArbCtrl  = 0x24
	regSar1Data = 0x2C
	regIntRaw   = 0x44
	regIntClr   = 0x4C
	regClkm     = 0x54

	ctrlClkGated    = 1 << 6
	ctrlClkDivShift = 7
	ctrlXpdForceOn  = 3 << 27

	onetimeAttenShift = 23
	onetimeChanShift  = 25
	onetimeStart      = 1 << 29
	onetimeSar1       = 1 << 31

	intSar1Done = 1 << 31

	clkmDivNum = 15
	clkmDivB   = 1 << 8
	clkmEn     = 1 << 20
	clkmSelAPB = 2 << 21

	// SAR ADC registers on the analog I2C bus.
	i2cSarADC       = 0x69
	i2cSarHost      = 0
	sar1InitHigh    = 0x1 // [3:0]
	sar1InitLow     = 0x0 // [7:0]
	sar1Dref        = 0x2 // [6:4]
	sar1EncalGnd    = 0x7 // [5:5]
	calibrateRounds = 6

	// The analog I2C master holds the SAR ADC's analog configuration.
	anaConfig     = 0x6000_E044
	anaConfig2    = 0x6000_E048
	anaSarForcePD = 1 << 18
	anaSarCfg2En  = 1 << 16
)

func reg(off uintptr) *uint32     { return (*uint32)(unsafe.Pointer(uintptr(base) + off)) }
func load(off uintptr) uint32     { return volatile.LoadUint32(reg(off)) }
func store(off uintptr, v uint32) { volatile.StoreUint32(reg(off), v) }

func abs32(a uintptr) *uint32 { return (*uint32)(unsafe.Pointer(a)) }

func initPeripheral() {
	if initialized {
		return
	}
	esp32c3.PeriphAPBSARADC.Enable()
	volatile.StoreUint32(abs32(anaConfig), volatile.LoadUint32(abs32(anaConfig))&^anaSarForcePD)
	volatile.StoreUint32(abs32(anaConfig2), volatile.LoadUint32(abs32(anaConfig2))|anaSarCfg2En)
	store(regClkm, clkmEn|clkmSelAPB|clkmDivB|clkmDivNum)
	store(regCtrl, load(regCtrl)|ctrlClkGated|ctrlXpdForceOn|1<<ctrlClkDivShift)
	esp32c3.RegI2CWrite(i2cSarADC, i2cSarHost, sar1Dref, 6, 4, 1)
	initialized = true
}

func setInitCode(code uint16) {
	if code == currentCode {
		return
	}
	esp32c3.RegI2CWrite(i2cSarADC, i2cSarHost, sar1InitHigh, 3, 0, uint8(code>>8))
	esp32c3.RegI2CWrite(i2cSarADC, i2cSarHost, sar1InitLow, 7, 0, uint8(code))
	currentCode = code
}

// calibrate finds the initial code at which the grounded input reads zero
// (ESP-IDF's adc_hal_self_calibration), averaged over a few rounds with
// the extremes dropped.
func calibrate(atten Attenuation) uint16 {
	esp32c3.RegI2CWrite(i2cSarADC, i2cSarHost, sar1EncalGnd, 5, 5, 1)
	var codes [calibrateRounds]uint32
	for r := range codes {
		hi, lo := uint32(4096), uint32(0)
		for hi-lo > 1 {
			mid := (hi + lo) / 2
			setInitCode(uint16(mid))
			if v, _ := convert(0, atten); v == 0 {
				hi = mid
			} else {
				lo = mid
			}
		}
		codes[r] = hi
	}
	esp32c3.RegI2CWrite(i2cSarADC, i2cSarHost, sar1EncalGnd, 5, 5, 0)
	sum, min, max := uint32(0), uint32(0xFFFF), uint32(0)
	for _, c := range codes {
		sum += c
		if c < min {
			min = c
		}
		if c > max {
			max = c
		}
	}
	return uint16((sum - min - max + (calibrateRounds-2)/2) / (calibrateRounds - 2))
}

// convert runs one conversion; the caller holds mutex.
func convert(channel uint8, atten Attenuation) (uint16, error) {
	cfg := uint32(onetimeSar1) | uint32(channel)<<onetimeChanShift | uint32(atten)<<onetimeAttenShift
	store(regIntClr, intSar1Done)
	store(regOnetime, cfg)
	store(regOnetime, cfg|onetimeStart)
	start := esp32c3.Micros()
	for load(regIntRaw)&intSar1Done == 0 {
		if esp32c3.Micros()-start > 10_000 {
			store(regOnetime, 0)
			return 0, corehal.ErrTimeout
		}
	}
	v := load(regSar1Data) & 0xFFF
	store(regIntClr, intSar1Done)
	store(regOnetime, 0)
	return uint16(v), nil
}

// codeFor returns atten's calibrated initial code, calibrating on first
// use; the caller holds mutex.
func codeFor(atten Attenuation) uint16 {
	if initCodes[atten] == 0 {
		initCodes[atten] = calibrate(atten)
	}
	return initCodes[atten]
}

// Configure sets the channel's attenuation and turns its pin into an
// analog input (digital input and pulls off).
func (c *Channel) Configure(atten Attenuation) error {
	if atten > Atten11dB {
		return corehal.ErrInvalidParameter
	}
	mutex.Lock()
	initPeripheral()
	codeFor(atten)
	mutex.Unlock()
	c.atten = atten
	c.pin.SetMode(pin.Analog)
	return nil
}

// Read runs one conversion and returns the raw 12-bit code.
func (c *Channel) Read() (uint16, error) {
	mutex.Lock()
	defer mutex.Unlock()
	initPeripheral()
	setInitCode(codeFor(c.atten))
	return convert(c.index, c.atten)
}

// CalibrationCode returns the offset code calibrated for atten (for
// diagnostics).
func CalibrationCode(atten Attenuation) uint16 {
	mutex.Lock()
	defer mutex.Unlock()
	initPeripheral()
	return codeFor(atten)
}

// Average returns the mean of n conversions.
func (c *Channel) Average(n int) (uint16, error) {
	if n < 1 {
		n = 1
	}
	sum := uint32(0)
	for i := 0; i < n; i++ {
		v, err := c.Read()
		if err != nil {
			return 0, err
		}
		sum += uint32(v)
	}
	return uint16(sum / uint32(n)), nil
}
