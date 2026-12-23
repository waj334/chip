//go:build esp32

// Package adc reads the ESP32's SAR ADCs in one-shot mode through the RTC
// controller: 12-bit conversions on ADC1 (channels 0..7: GPIO36-39, 32-35)
// and ADC2 (channels 0..9: GPIO4, 0, 2, 15, 13, 12, 14, 27, 25, 26).
// ADC2 is shared with Wi-Fi, which this package does not arbitrate against.
package adc

import (
	"sync"
	"unsafe"
	"volatile"

	corehal "pkg.si-go.dev/chip/core/hal"
	coreadc "pkg.si-go.dev/chip/core/hal/adc"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32/hal/pin"
)

// Attenuation sets the input range (approximate, without eFuse calibration).
type Attenuation uint8

const (
	Atten0dB   Attenuation = 0 // up to about 950 mV
	Atten2_5dB Attenuation = 1 // up to about 1250 mV
	Atten6dB   Attenuation = 2 // up to about 1750 mV
	Atten11dB  Attenuation = 3 // up to about 3100 mV
)

// Unit is one SAR ADC.
type Unit uint8

const (
	Unit1 Unit = 0
	Unit2 Unit = 1
)

// Channel is an ADC input.
type Channel struct {
	pin   pin.Pin
	unit  Unit
	index uint8
	atten Attenuation
}

var (
	channels = [18]Channel{
		// ADC1 (8 channels)
		{pin: pin.GPIO36, unit: Unit1, index: 0, atten: Atten11dB},
		{pin: pin.GPIO37, unit: Unit1, index: 1, atten: Atten11dB},
		{pin: pin.GPIO38, unit: Unit1, index: 2, atten: Atten11dB},
		{pin: pin.GPIO39, unit: Unit1, index: 3, atten: Atten11dB},
		{pin: pin.GPIO32, unit: Unit1, index: 4, atten: Atten11dB},
		{pin: pin.GPIO33, unit: Unit1, index: 5, atten: Atten11dB},
		{pin: pin.GPIO34, unit: Unit1, index: 6, atten: Atten11dB},
		{pin: pin.GPIO35, unit: Unit1, index: 7, atten: Atten11dB},
		// ADC2 (10 channels)
		{pin: pin.GPIO4, unit: Unit2, index: 0, atten: Atten11dB},
		{pin: pin.GPIO0, unit: Unit2, index: 1, atten: Atten11dB},
		{pin: pin.GPIO2, unit: Unit2, index: 2, atten: Atten11dB},
		{pin: pin.GPIO15, unit: Unit2, index: 3, atten: Atten11dB},
		{pin: pin.GPIO13, unit: Unit2, index: 4, atten: Atten11dB},
		{pin: pin.GPIO12, unit: Unit2, index: 5, atten: Atten11dB},
		{pin: pin.GPIO14, unit: Unit2, index: 6, atten: Atten11dB},
		{pin: pin.GPIO27, unit: Unit2, index: 7, atten: Atten11dB},
		{pin: pin.GPIO25, unit: Unit2, index: 8, atten: Atten11dB},
		{pin: pin.GPIO26, unit: Unit2, index: 9, atten: Atten11dB},
	}

	ADC1_CH0 = &channels[0]  // GPIO36 (VP)
	ADC1_CH1 = &channels[1]  // GPIO37
	ADC1_CH2 = &channels[2]  // GPIO38
	ADC1_CH3 = &channels[3]  // GPIO39 (VN)
	ADC1_CH4 = &channels[4]  // GPIO32
	ADC1_CH5 = &channels[5]  // GPIO33
	ADC1_CH6 = &channels[6]  // GPIO34
	ADC1_CH7 = &channels[7]  // GPIO35
	ADC2_CH0 = &channels[8]  // GPIO4
	ADC2_CH1 = &channels[9]  // GPIO0
	ADC2_CH2 = &channels[10] // GPIO2
	ADC2_CH3 = &channels[11] // GPIO15
	ADC2_CH4 = &channels[12] // GPIO13
	ADC2_CH5 = &channels[13] // GPIO12
	ADC2_CH6 = &channels[14] // GPIO14
	ADC2_CH7 = &channels[15] // GPIO27
	ADC2_CH8 = &channels[16] // GPIO25 (DAC1)
	ADC2_CH9 = &channels[17] // GPIO26 (DAC2)

	mutex       sync.Mutex
	initialized bool
)

// ChannelFor returns the ADC channel on p, or nil if p has none.
func ChannelFor(p pin.Pin) *Channel {
	for i := range channels {
		if channels[i].pin == p {
			return &channels[i]
		}
	}
	return nil
}

const (
	// Resolution is the conversion width in bits.
	Resolution = 12
	// Max is the full-scale raw reading.
	Max = 1<<Resolution - 1
)

// SARADC is one SAR ADC unit as a multi-channel converter implementing
// core/hal/adc.ADC.
type SARADC struct {
	unit Unit
}

var (
	adcInstances = [2]SARADC{{unit: Unit1}, {unit: Unit2}}

	// ADC1 is SAR ADC1 (channels 0..7).
	ADC1 = &adcInstances[0]
	// ADC2 is SAR ADC2 (channels 0..9).
	ADC2 = &adcInstances[1]
)

var _ coreadc.ADC = (*SARADC)(nil)

// Read implements core/hal/adc.ADC: one conversion left-justified to 16 bits.
func (a *SARADC) Read(channel int) (uint16, error) {
	if a.unit == Unit1 {
		if channel < 0 || channel >= 8 {
			return 0, corehal.ErrInvalidParameter
		}
		raw, err := channels[channel].Read()
		return coreadc.Normalize(uint32(raw), Resolution), err
	}
	if channel < 0 || channel >= 10 {
		return 0, corehal.ErrInvalidParameter
	}
	raw, err := channels[8+channel].Read()
	return coreadc.Normalize(uint32(raw), Resolution), err
}

const (
	sensBase         = 0x3FF4_8800
	regSarReadCtrl   = sensBase + 0x00
	regSarMeasWait2  = sensBase + 0x0C
	regSarStartForce = sensBase + 0x2C
	regSarAtten1     = sensBase + 0x34
	regSarAtten2     = sensBase + 0x38
	regSarMeasStart1 = sensBase + 0x54
	regSarReadCtrl2  = sensBase + 0x90
	regSarMeasStart2 = sensBase + 0x94

	sarDataMask     = 0xFFF
	sarDone         = 1 << 16
	sarStart        = 1 << 17
	sarStartForce   = 1 << 18
	sarEnPadShift   = 19
	sarEnPadForce   = 1 << 31
	sar1DataInv     = 1 << 28
	sar1DigForce    = 1 << 27
	sar2DataInv     = 1 << 29
	sar2DigForce    = 1 << 28
	sar2PwdetForce  = 1 << 27
	sarClkGated     = 1 << 18
	sarSampleBit12  = 3 << 16
	sarBitWidthMask = 0x0F
	sarBitWidth12   = 0x0F // SAR1_BIT_WIDTH=3, SAR2_BIT_WIDTH=3
	sar2EnTest      = 1 << 4
	sarClkEn        = 1 << 10
	forceXPDMask    = (3 << 16) | (3 << 18)
	forceXPDOn      = (2 << 16) | (3 << 18) // Hall amp off, SAR ADC powered on
)

func reg32(addr uintptr) *uint32 { return (*uint32)(unsafe.Pointer(addr)) }

func initLocked() {
	if initialized {
		return
	}
	// Power on SAR ADC and disable Hall amplifier.
	w2 := reg32(regSarMeasWait2)
	volatile.StoreUint32(w2, (volatile.LoadUint32(w2)&^forceXPDMask)|forceXPDOn)

	// Configure 12-bit RTC controller mode for both SAR ADC1 and SAR ADC2.
	sf := reg32(regSarStartForce)
	volatile.StoreUint32(sf, (volatile.LoadUint32(sf)&^(sarBitWidthMask|sar2EnTest))|sarBitWidth12|sarClkEn)

	rc1 := reg32(regSarReadCtrl)
	volatile.StoreUint32(rc1, (volatile.LoadUint32(rc1)&^(0xFF|3<<16|sar1DigForce))|2|sarSampleBit12|sarClkGated|sar1DataInv)

	rc2 := reg32(regSarReadCtrl2)
	volatile.StoreUint32(rc2, (volatile.LoadUint32(rc2)&^(0xFF|3<<16|sar2DigForce|sar2PwdetForce))|2|sarSampleBit12|sarClkGated|sar2DataInv)

	initialized = true
}

// Config configures an ADC channel.
type Config struct {
	Attenuation Attenuation
}

// Configure sets the channel's attenuation and puts its pad in analog mode.
func (c *Channel) Configure(cfg Config) error {
	if c == nil || cfg.Attenuation > Atten11dB {
		return corehal.ErrInvalidParameter
	}
	mutex.Lock()
	defer mutex.Unlock()
	initLocked()
	c.atten = cfg.Attenuation
	c.pin.SetMode(pin.Analog)
	c.applyAttenLocked()
	return nil
}

func (c *Channel) applyAttenLocked() {
	addr := uintptr(regSarAtten1)
	if c.unit == Unit2 {
		addr = regSarAtten2
	}
	shift := uint32(c.index) * 2
	r := reg32(addr)
	v := (volatile.LoadUint32(r) &^ (3 << shift)) | (uint32(c.atten&3) << shift)
	volatile.StoreUint32(r, v)
}

// Read performs one 12-bit conversion (0..4095).
func (c *Channel) Read() (uint16, error) {
	if c == nil {
		return 0, corehal.ErrInvalidParameter
	}
	mutex.Lock()
	defer mutex.Unlock()
	initLocked()
	c.applyAttenLocked()

	addr := uintptr(regSarMeasStart1)
	if c.unit == Unit2 {
		addr = regSarMeasStart2
	}
	r := reg32(addr)
	base := uint32(sarEnPadForce) | sarStartForce | (uint32(1) << (sarEnPadShift + uint32(c.index)))
	volatile.StoreUint32(r, base)
	volatile.StoreUint32(r, base|sarStart)

	start := esp32.Micros()
	for volatile.LoadUint32(r)&sarDone == 0 {
		if esp32.Micros()-start > 10_000 {
			return 0, corehal.ErrTimeout
		}
	}
	return uint16(volatile.LoadUint32(r) & sarDataMask), nil
}

// ReadRaw is an alias for Read returning the raw 12-bit code (0..4095).
func (c *Channel) ReadRaw() (uint16, error) {
	return c.Read()
}

// ReadMillivolts returns an approximate voltage in millivolts for the
// channel's configured attenuation (without eFuse curve calibration).
func (c *Channel) ReadMillivolts() (uint32, error) {
	raw, err := c.Read()
	if err != nil {
		return 0, err
	}
	var fullScaleMV uint32
	switch c.atten {
	case Atten0dB:
		fullScaleMV = 950
	case Atten2_5dB:
		fullScaleMV = 1250
	case Atten6dB:
		fullScaleMV = 1750
	default:
		fullScaleMV = 3100
	}
	return uint32(raw) * fullScaleMV / Max, nil
}
