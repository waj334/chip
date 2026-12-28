//go:build stm32h7

package adc

import (
	"runtime"
	"sync"
	"time"

	corehal "pkg.si-go.dev/chip/core/hal"

	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/hal"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/reg/adc"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/reg/pwr"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/reg/rcc"

	coreadc "pkg.si-go.dev/chip/core/hal/adc"
)

var _ coreadc.ADC = ADC1

const (
	ADC1 ADC = iota
	ADC2
	ADC3
)

type Resolution uint8

const (
	Resolution8Bit Resolution = iota + 1
	Resolution10Bit
	Resolution12Bit
	Resolution14Bit
	Resolution16Bit
)

type Config struct {
	Enable     bool
	Resolution Resolution
}

var (
	mutex [3]sync.Mutex
	// resBits is the conversion width of each instance (16 after reset).
	resBits = [3]uint8{16, 16, 16}
)

// bits returns the conversion width selected by r.
func (r Resolution) bits() uint8 {
	return [...]uint8{Resolution8Bit: 8, Resolution10Bit: 10, Resolution12Bit: 12, Resolution14Bit: 14, Resolution16Bit: 16}[r]
}

// ADC identifies one STM32H7x7 ADC instance (ADC1..ADC3). It implements
// core/hal/adc.ADC.
type ADC uint8

func (a ADC) Configure(config Config) error {
	instance := adc.Instances[a]

	// Validate configuration.
	if config.Resolution > Resolution16Bit {
		return corehal.ErrInvalidConfig
	}

	if a == ADC3 {
		hal.EnableAHB4Clock(rcc.RegisterAhb4enrFieldAdc3enMask)
	} else {
		hal.EnableAHB1Clock(rcc.RegisterAhb1enrFieldAdc12enMask)
	}

	mutex[a].Lock()
	if instance.Cr.GetAden() {
		// Disable the instance. Writing 0 to ADEN does nothing: ADDIS
		// disables the ADC, and the hardware then clears ADEN. ADDIS
		// is ignored while a conversion is ongoing, so stop it first.
		if instance.Cr.GetAdstart() {
			instance.Cr.SetAdstp()
			for instance.Cr.GetAdstart() {
				runtime.Gosched()
			}
		}
		instance.Cr.SetAddis()
		for instance.Cr.GetAden() {
			runtime.Gosched()
		}

		// Disable the ADC voltage regulator.
		instance.Cr.SetAdvregen(false)
		for instance.Cr.GetAdvregen() {
			runtime.Gosched()
		}

		// Enable deep power down.
		instance.Cr.SetDeeppwd(false)
	}

	if config.Enable {
		// Disable deep power down.
		instance.Cr.SetDeeppwd(false)

		// Start ADC calibration
		instance.Cr.SetAdcal()
		for instance.Cr.GetAdcal() {
			runtime.Gosched()
		}

		// Enable the ADC voltage regulator.
		instance.Cr.SetAdvregen(true)
		for !instance.Cr.GetAdvregen() {
			runtime.Gosched()
		}

		// Enable reference voltage.
		pwr.Pwr.Cr3.SetVbe(true)

		// Wait for the ADC to stabilize.
		time.Sleep(time.Second)

		if config.Resolution > 0 {
			// Set the data resolution.
			switch config.Resolution {
			case Resolution8Bit:
				instance.Cfgr.SetRes(adc.RegisterCfgrFieldResEnumResolution8bit)
			case Resolution10Bit:
				instance.Cfgr.SetRes(adc.RegisterCfgrFieldResEnumResolution10bit)
			case Resolution12Bit:
				instance.Cfgr.SetRes(adc.RegisterCfgrFieldResEnumResolution12bit)
			case Resolution14Bit:
				instance.Cfgr.SetRes(adc.RegisterCfgrFieldResEnumResolution14bit)
			case Resolution16Bit:
				instance.Cfgr.SetRes(adc.RegisterCfgrFieldResEnumResolution16bit)
			default:
				panic("unreachable")
			}
			resBits[a] = config.Resolution.bits()
		}

		// Sample all channels.
		instance.Pcsel.SetPcsel(0xF_FFFF)

		// Enable the ADC and then wait for it to become ready.
		instance.Cr.SetAden()
		for !instance.Isr.GetAdrdy() {
			runtime.Gosched()
		}
	}

	mutex[a].Unlock()
	return nil
}

// Read implements core/hal/adc.ADC: one conversion on channel, left-justified
// to 16 bits whatever the configured Resolution.
func (a ADC) Read(channel int) (uint16, error) {
	raw, err := a.ReadRaw(channel)
	return coreadc.Normalize(raw, resBits[a]), err
}

// ReadRaw performs one conversion on channel and returns the code at the
// configured Resolution.
func (a ADC) ReadRaw(channel int) (uint32, error) {
	instance := adc.Instances[a]
	mutex[a].Lock()
	// The ADC must be enabled.
	if !instance.Cr.GetAden() {
		mutex[a].Unlock()
		return 0, corehal.ErrInvalidState
	}

	if instance.Isr.GetEoc() {
		// Read and discard stale data.
		_ = instance.Dr.GetRdata()
	}

	instance.Sqr1.SetSq1(uint8(channel))
	instance.Cr.SetAdstart()
	for !instance.Isr.GetEoc() {
		// Yield to another goroutine while waiting on the conversion to complete.
		runtime.Gosched()
	}
	value := instance.Dr.GetRdata()
	mutex[a].Unlock()

	return uint32(value), nil
}
