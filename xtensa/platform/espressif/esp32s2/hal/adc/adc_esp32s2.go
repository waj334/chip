//go:build esp32s2

// Package adc reads the ESP32-S2's SAR ADCs in one-shot mode through the
// RTC controller: 12-bit conversions on ADC1 (GPIO1-GPIO10, channels 0-9)
// and ADC2 (GPIO11-GPIO20, channels 0-9). ADC2 is shared with Wi-Fi, which
// this package does not arbitrate against. Each unit's offset is
// self-calibrated per attenuation against the internal ground on first
// use; readings are raw codes without the eFuse gain correction, so expect
// a few percent of gain error when converting to volts.
package adc

import (
	"sync"
	"unsafe"
	"volatile"

	corehal "pkg.si-go.dev/chip/core/hal"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s2"
	"pkg.si-go.dev/chip/xtensa/platform/espressif/esp32s2/hal/pin"

	coreadc "pkg.si-go.dev/chip/core/hal/adc"
)

// Attenuation sets the input range (approximate, without calibration).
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
	channels = [20]Channel{
		{pin: pin.GPIO1, unit: Unit1, index: 0, atten: Atten11dB},
		{pin: pin.GPIO2, unit: Unit1, index: 1, atten: Atten11dB},
		{pin: pin.GPIO3, unit: Unit1, index: 2, atten: Atten11dB},
		{pin: pin.GPIO4, unit: Unit1, index: 3, atten: Atten11dB},
		{pin: pin.GPIO5, unit: Unit1, index: 4, atten: Atten11dB},
		{pin: pin.GPIO6, unit: Unit1, index: 5, atten: Atten11dB},
		{pin: pin.GPIO7, unit: Unit1, index: 6, atten: Atten11dB},
		{pin: pin.GPIO8, unit: Unit1, index: 7, atten: Atten11dB},
		{pin: pin.GPIO9, unit: Unit1, index: 8, atten: Atten11dB},
		{pin: pin.GPIO10, unit: Unit1, index: 9, atten: Atten11dB},
		{pin: pin.GPIO11, unit: Unit2, index: 0, atten: Atten11dB},
		{pin: pin.GPIO12, unit: Unit2, index: 1, atten: Atten11dB},
		{pin: pin.GPIO13, unit: Unit2, index: 2, atten: Atten11dB},
		{pin: pin.GPIO14, unit: Unit2, index: 3, atten: Atten11dB},
		{pin: pin.GPIO15, unit: Unit2, index: 4, atten: Atten11dB},
		{pin: pin.GPIO16, unit: Unit2, index: 5, atten: Atten11dB},
		{pin: pin.GPIO17, unit: Unit2, index: 6, atten: Atten11dB},
		{pin: pin.GPIO18, unit: Unit2, index: 7, atten: Atten11dB},
		{pin: pin.GPIO19, unit: Unit2, index: 8, atten: Atten11dB},
		{pin: pin.GPIO20, unit: Unit2, index: 9, atten: Atten11dB},
	}

	ADC1_CH0 = &channels[0]  // GPIO1
	ADC1_CH1 = &channels[1]  // GPIO2
	ADC1_CH2 = &channels[2]  // GPIO3
	ADC1_CH3 = &channels[3]  // GPIO4
	ADC1_CH4 = &channels[4]  // GPIO5
	ADC1_CH5 = &channels[5]  // GPIO6
	ADC1_CH6 = &channels[6]  // GPIO7
	ADC1_CH7 = &channels[7]  // GPIO8
	ADC1_CH8 = &channels[8]  // GPIO9
	ADC1_CH9 = &channels[9]  // GPIO10
	ADC2_CH0 = &channels[10] // GPIO11
	ADC2_CH1 = &channels[11] // GPIO12
	ADC2_CH2 = &channels[12] // GPIO13
	ADC2_CH3 = &channels[13] // GPIO14
	ADC2_CH4 = &channels[14] // GPIO15
	ADC2_CH5 = &channels[15] // GPIO16
	ADC2_CH6 = &channels[16] // GPIO17
	ADC2_CH7 = &channels[17] // GPIO18
	ADC2_CH8 = &channels[18] // GPIO19
	ADC2_CH9 = &channels[19] // GPIO20

	mutex       sync.Mutex
	initialized bool

	// Calibrated initial codes per unit and attenuation (0: not yet
	// calibrated), and the code each unit holds now.
	initCodes    [2][4]uint16
	currentCodes = [2]uint16{0xFFFF, 0xFFFF}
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

// SARADC is one SAR ADC unit as a multi-channel converter. It implements
// core/hal/adc.ADC; channel n is the unit's CHn at the attenuation set by
// its Configure (11 dB by default).
type SARADC struct {
	unit Unit
}

var (
	adcInstances = [2]SARADC{{unit: Unit1}, {unit: Unit2}}

	// ADC1 is SAR ADC1 (GPIO1-GPIO10).
	ADC1 = &adcInstances[0]
	// ADC2 is SAR ADC2 (GPIO11-GPIO20).
	ADC2 = &adcInstances[1]
)

var _ coreadc.ADC = ADC1

// Read implements core/hal/adc.ADC: one conversion of channel (0..9),
// left-justified to 16 bits.
func (a *SARADC) Read(channel int) (uint16, error) {
	if channel < 0 || channel >= 10 {
		return 0, corehal.ErrInvalidParameter
	}
	raw, err := channels[int(a.unit)*10+channel].Read()
	return coreadc.Normalize(uint32(raw), Resolution), err
}

const (
	sensBase = 0x3F40_8800

	regReader1Ctrl   = 0x000
	regMeas1Ctrl1    = 0x008
	regMeas1Ctrl2    = 0x00C
	regMeas1Mux      = 0x010
	regAtten1        = 0x014
	regReader2Ctrl   = 0x024
	regMeas2Ctrl2    = 0x030
	regMeas2Mux      = 0x034
	regAtten2        = 0x038
	regPowerXpdSar   = 0x03C
	readerClkDivMask = 0xFF
	readerClkDiv1    = 1
	readerDataInv1   = 1 << 28
	readerDataInv2   = 1 << 29
	meas1AmpMask     = 0xFF << 24
	meas1AmpPD       = 3 << 24 // FORCE_XPD_AMP: powered down
	measRaw13Mask    = 0x1FFF  // ESP32-S2 RTC SAR ADC outputs 13-bit raw codes
	measDone         = 1 << 16
	measStart        = 1 << 17
	measStartForce   = 1 << 18
	measEnPadShift   = 19
	measEnPadMask    = 0xFFF << measEnPadShift
	measEnPadForce   = 1 << 31
	mux1DigForce     = 1 << 31
	mux2RTCForce     = 1 << 31
	xpdSarMask       = 3 << 29
	xpdSarPowerUp    = 3 << 29
	sarClkEn         = 1 << 31 // SAR_POWER_XPD_SAR SARCLK_EN
	meas1ClkGateEn   = 1 << 23 // SAR_MEAS1_CTRL1 RTC_SARADC_CLKGATE_EN

	// APB_SARADC's arbiter grants ADC2 to the RTC controller.
	arbCtrl         = 0x3F44_0038
	arbAPBForce     = 1 << 2
	arbRTCForce     = 1 << 3
	arbWiFiForce    = 1 << 4
	arbGrantForce   = 1 << 5
	arbForceMask    = arbAPBForce | arbRTCForce | arbWiFiForce | arbGrantForce
	conversionLimit = 10_000 // µs

	// SAR ADC registers on the analog I2C bus.
	i2cSarADC       = 0x69
	i2cSarHost      = 1
	calibrateRounds = 6

	// The analog I2C master holds the SAR ADC's analog configuration.
	anaConfig     = 0x6000_E044
	anaConfig2    = 0x6000_E048
	anaSarForcePD = 1 << 18
	anaSarCfg2En  = 1 << 16

	// RTC_CNTL ANA_CONF powers the SAR ADC's analog I2C slave.
	rtcAnaConf       = 0x3F40_8034
	rtcSarI2CForcePD = 1 << 21
	rtcSarI2CForcePU = 1 << 22
)

// Per-unit analog I2C registers: initial code high [3:0] and low [7:0],
// reference [6:4] and the ground-calibration switch (one bit of 0x7).
var (
	i2cInitHigh = [2]uint8{0x1, 0x4}
	i2cInitLow  = [2]uint8{0x0, 0x3}
	i2cDref     = [2]uint8{0x2, 0x5}
	i2cEncalBit = [2]uint8{5, 7}
)

func reg(off uintptr) *uint32     { return (*uint32)(unsafe.Pointer(uintptr(sensBase) + off)) }
func load(off uintptr) uint32     { return volatile.LoadUint32(reg(off)) }
func store(off uintptr, v uint32) { volatile.StoreUint32(reg(off), v) }
func modify(off uintptr, clear, set uint32) {
	store(off, load(off)&^clear|set)
}

func abs32(a uintptr) *uint32 { return (*uint32)(unsafe.Pointer(a)) }

func initPeripheral() {
	if initialized {
		return
	}
	esp32s2.PeriphAPBSARADC.Enable()
	volatile.StoreUint32(abs32(rtcAnaConf), volatile.LoadUint32(abs32(rtcAnaConf))&^rtcSarI2CForcePD|rtcSarI2CForcePU)
	volatile.StoreUint32(abs32(anaConfig), volatile.LoadUint32(abs32(anaConfig))&^anaSarForcePD)
	volatile.StoreUint32(abs32(anaConfig2), volatile.LoadUint32(abs32(anaConfig2))|anaSarCfg2En)

	modify(regPowerXpdSar, xpdSarMask, xpdSarPowerUp|sarClkEn)
	modify(regMeas1Ctrl1, meas1AmpMask, meas1AmpPD|meas1ClkGateEn)

	// Software starts conversions and picks the pad; the RTC controller
	// (not the digital one) owns both units.
	modify(regReader1Ctrl, readerDataInv1|readerClkDivMask, readerClkDiv1)
	modify(regReader2Ctrl, readerDataInv2|readerClkDivMask, readerClkDiv1)
	modify(regMeas1Mux, mux1DigForce, 0)
	modify(regMeas1Ctrl2, 0, measStartForce|measEnPadForce)
	modify(regMeas2Mux, 0, mux2RTCForce)
	modify(regMeas2Ctrl2, 0, measStartForce|measEnPadForce)
	volatile.StoreUint32(abs32(arbCtrl), volatile.LoadUint32(abs32(arbCtrl))&^arbForceMask|arbRTCForce)

	for u := Unit1; u <= Unit2; u++ {
		esp32s2.RegI2CWrite(i2cSarADC, i2cSarHost, i2cDref[u], 6, 4, 4)
	}
	initialized = true
}

func setInitCode(u Unit, code uint16) {
	if code == currentCodes[u] {
		return
	}
	esp32s2.RegI2CWrite(i2cSarADC, i2cSarHost, i2cInitHigh[u], 3, 0, uint8(code>>8))
	esp32s2.RegI2CWrite(i2cSarADC, i2cSarHost, i2cInitLow[u], 7, 0, uint8(code))
	currentCodes[u] = code
}

// calibrate finds the initial code at which the grounded input reads zero
// (ESP-IDF's adc_hal_self_calibration), averaged over a few rounds with
// the extremes dropped.
func calibrate(u Unit, atten Attenuation) uint16 {
	bit := i2cEncalBit[u]
	esp32s2.RegI2CWrite(i2cSarADC, i2cSarHost, 0x7, bit, bit, 1)
	var codes [calibrateRounds]uint32
	for r := range codes {
		hi, lo := uint32(4096), uint32(0)
		for hi-lo > 1 {
			mid := (hi + lo) / 2
			setInitCode(u, uint16(mid))
			// Disconnect external GPIO pads (padMask = 0) so only the
			// internal ground switch drives the converter; hardware uses
			// channel 0's attenuation when no pad bit is set.
			if v, _ := convertRaw13(u, 0, 0, atten); v == 0 {
				hi = mid
			} else {
				lo = mid
			}
		}
		codes[r] = hi
	}
	esp32s2.RegI2CWrite(i2cSarADC, i2cSarHost, 0x7, bit, bit, 0)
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

// convertRaw13 runs one 13-bit hardware conversion; the caller holds mutex.
func convertRaw13(u Unit, attenChannel uint8, padMask uint32, atten Attenuation) (uint16, error) {
	attenReg, ctrl := uintptr(regAtten1), uintptr(regMeas1Ctrl2)
	if u == Unit2 {
		attenReg, ctrl = regAtten2, regMeas2Ctrl2
	}
	shift := 2 * uint32(attenChannel)
	modify(attenReg, 3<<shift, uint32(atten)<<shift)
	modify(ctrl, measEnPadMask|measStart, (padMask<<measEnPadShift)&measEnPadMask)
	modify(ctrl, 0, measStart)
	start := esp32s2.Micros()
	for load(ctrl)&measDone == 0 {
		if esp32s2.Micros()-start > conversionLimit {
			modify(ctrl, measStart, 0)
			return 0, corehal.ErrTimeout
		}
	}
	v := load(ctrl) & measRaw13Mask
	modify(ctrl, measStart, 0)
	return uint16(v), nil
}

// convert runs one conversion scaled to 12 bits (0..Max); the caller holds mutex.
func convert(u Unit, channel uint8, atten Attenuation) (uint16, error) {
	v, err := convertRaw13(u, channel, 1<<uint32(channel), atten)
	if err != nil {
		return 0, err
	}
	return v >> 1, nil
}

// codeFor returns the unit's calibrated initial code for atten,
// calibrating on first use; the caller holds mutex.
func codeFor(u Unit, atten Attenuation) uint16 {
	if initCodes[u][atten] == 0 {
		initCodes[u][atten] = calibrate(u, atten)
	}
	return initCodes[u][atten]
}

// Configure sets the channel's attenuation and turns its pin into an
// analog input (digital input and pulls off).
func (c *Channel) Configure(atten Attenuation) error {
	if atten > Atten11dB {
		return corehal.ErrInvalidParameter
	}
	mutex.Lock()
	initPeripheral()
	codeFor(c.unit, atten)
	mutex.Unlock()
	c.atten = atten
	c.pin.SetMode(pin.Analog)
	return nil
}

// Read runs one conversion and returns the raw 12-bit code.
func (c *Channel) Read() (uint16, error) {
	mutex.Lock()
	initPeripheral()
	setInitCode(c.unit, codeFor(c.unit, c.atten))
	v, err := convert(c.unit, c.index, c.atten)
	mutex.Unlock()
	return v, err
}

// CalibrationCode returns the unit's offset code calibrated for atten (for
// diagnostics).
func CalibrationCode(u Unit, atten Attenuation) uint16 {
	mutex.Lock()
	initPeripheral()
	v := codeFor(u, atten)
	mutex.Unlock()
	return v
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
