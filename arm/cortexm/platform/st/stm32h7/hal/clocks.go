//go:build stm32h7

package hal

import (
	"pkg.si-go.dev/chip/arm/cortexm"
	"pkg.si-go.dev/chip/arm/cortexm/platform/st/stm32h7/reg/rcc"
)

// ClockSource identifies a hardware clock source for selectable peripheral
// clock muxes. Used as the value type for the Default*ClockSource constants.
type ClockSource uint8

const (
	ClockSourceNone ClockSource = iota
	ClockSourcePclk1
	ClockSourcePclk2
	ClockSourcePclk3
	ClockSourcePclk4
	ClockSourcePll1p
	ClockSourcePll1q
	ClockSourcePll1r
	ClockSourcePll2p
	ClockSourcePll2q
	ClockSourcePll2r
	ClockSourcePll3p
	ClockSourcePll3q
	ClockSourcePll3r
	ClockSourceHse
	ClockSourceLse
	ClockSourceHsi
	ClockSourceCsi
	ClockSourceLsi
	ClockSourceRc48
	ClockSourcePerCk
	ClockSourceI2sCkin
	ClockSourceTim2
	ClockSourceCpu1
	ClockSourceSysClk
	ClockSourceHclk3
	ClockSourceHseRtc
)

// Divider expresses an integer clock divider. Values are the actual division
// factor (Div2 = divide by 2). Used both at compile time for frequency math
// and at runtime to select the matching register field encoding.
type Divider uint16

const (
	Div1   Divider = 1
	Div2   Divider = 2
	Div4   Divider = 4
	Div8   Divider = 8
	Div16  Divider = 16
	Div32  Divider = 32
	Div64  Divider = 64
	Div128 Divider = 128
	Div256 Divider = 256
	Div512 Divider = 512
)

// Internal oscillator frequencies — fixed by hardware.
const (
	HsiFrequencyHz  uint64 = 64_000_000
	CsiFrequencyHz  uint64 = 4_000_000
	LsiFrequencyHz  uint64 = 32_000
	Rc48FrequencyHz uint64 = 48_000_000
)

// Default board oscillator frequencies. Boards may use different crystals;
// these are only used by the default ConfigureClocks.
const (
	DefaultHseFrequencyHz uint64 = 16_000_000
	DefaultLseFrequencyHz uint64 = 32_768
)

// Default oscillator enables.
const (
	DefaultEnableRc48 = true
	DefaultEnableHse  = false
	DefaultEnableLse  = false
)

// Default PLL input dividers. The PLL input frequency must be in the range
// 1–16 MHz; check the reference manual for valid combinations with the
// configured PLL source.
const (
	DefaultDivm1 uint8 = 4  // PLL1 input = 64M / 4 = 16 MHz
	DefaultDivm2 uint8 = 32 // PLL2 input = 64M / 32 = 2 MHz
	DefaultDivm3 uint8 = 16 // PLL3 input = 64M / 16 = 4 MHz
)

// Default PLL multipliers (Divn) and output dividers.
//
// PLL1 VCO = (input × Divn) where input = HSI / Divm1 = 16 MHz, so
// VCO = 16 × 60 = 960 MHz. Output frequencies follow from the dividers.
const (
	DefaultDivn1 uint16 = 60
	DefaultDivn2 uint16 = 300
	DefaultDivn3 uint16 = 16

	DefaultDivp1 uint8 = 2 // 960 / 2 = 480 MHz (CPU)
	DefaultDivq1 uint8 = 8 // 960 / 8 = 120 MHz (SPI1/2/3, RNG, SDMMC alt)
	DefaultDivr1 uint8 = 2 // 960 / 2 = 480 MHz

	DefaultDivp2 uint8 = 4 // 600 / 4 = 150 MHz
	DefaultDivq2 uint8 = 4 // 600 / 4 = 150 MHz
	DefaultDivr2 uint8 = 6 // 600 / 6 = 100 MHz (SDMMC clock source)

	DefaultDivp3 uint8 = 2 // 64 / 2 = 32 MHz (placeholder; reconfigure as needed)
	DefaultDivq3 uint8 = 2 // 64 / 2 = 32 MHz
	DefaultDivr3 uint8 = 2 // 64 / 2 = 32 MHz
)

// Default bus prescalers from the CPU clock down through the AHB and APB
// hierarchy. With CPU = 480 MHz, HPRE = /2 yields HCLK = 240 MHz which
// satisfies the 240 MHz HCLK ceiling for VOS0.
const (
	DefaultD1cpre    Divider = Div1
	DefaultHpre      Divider = Div2
	DefaultD1ppre    Divider = Div2
	DefaultD2ppre1   Divider = Div2
	DefaultD2ppre2   Divider = Div2
	DefaultD3ppre    Divider = Div2
	DefaultDivRtcHse Divider = Div32
)

// Default peripheral clock source selections.
const (
	DefaultPllSource         = ClockSourceHsi
	DefaultRtcClockSource    = ClockSourceLse
	DefaultI2c13Source       = ClockSourcePclk1
	DefaultI2c4Source        = ClockSourcePclk4
	DefaultUsart16Source     = ClockSourcePclk2
	DefaultUsart234578Source = ClockSourcePclk1
	DefaultSpi123ClockSource = ClockSourcePll1q
	DefaultSpi45ClockSource  = ClockSourceHsi
	DefaultSpi6ClockSource   = ClockSourceHsi
	DefaultSdmmcClockSource  = ClockSourcePll2r
	DefaultRngClockSource    = ClockSourceRc48
	DefaultFmcClockSource    = ClockSourceHclk3
)

// Default frequencies derived from the configuration above. These are the
// values ConfigureClocks will write into the corresponding globals.
//
// Boards that override ConfigureClocks compute their own equivalents and
// write to the globals directly.
const (
	defaultPll1VcoHz uint64 = (HsiFrequencyHz / uint64(DefaultDivm1)) * uint64(DefaultDivn1)
	defaultPll2VcoHz uint64 = (HsiFrequencyHz / uint64(DefaultDivm2)) * uint64(DefaultDivn2)
	defaultPll3VcoHz uint64 = (HsiFrequencyHz / uint64(DefaultDivm3)) * uint64(DefaultDivn3)

	DefaultDivp1FrequencyHz uint64 = defaultPll1VcoHz / uint64(DefaultDivp1)
	DefaultDivq1FrequencyHz uint64 = defaultPll1VcoHz / uint64(DefaultDivq1)
	DefaultDivr1FrequencyHz uint64 = defaultPll1VcoHz / uint64(DefaultDivr1)
	DefaultDivp2FrequencyHz uint64 = defaultPll2VcoHz / uint64(DefaultDivp2)
	DefaultDivq2FrequencyHz uint64 = defaultPll2VcoHz / uint64(DefaultDivq2)
	DefaultDivr2FrequencyHz uint64 = defaultPll2VcoHz / uint64(DefaultDivr2)
	DefaultDivp3FrequencyHz uint64 = defaultPll3VcoHz / uint64(DefaultDivp3)
	DefaultDivq3FrequencyHz uint64 = defaultPll3VcoHz / uint64(DefaultDivq3)
	DefaultDivr3FrequencyHz uint64 = defaultPll3VcoHz / uint64(DefaultDivr3)

	DefaultCpu1FrequencyHz uint64 = DefaultDivp1FrequencyHz / uint64(DefaultD1cpre)
	DefaultHpreFrequencyHz uint64 = DefaultDivp1FrequencyHz / uint64(DefaultHpre)

	DefaultPclk1FrequencyHz uint64 = DefaultHpreFrequencyHz / uint64(DefaultD2ppre1)
	DefaultPclk2FrequencyHz uint64 = DefaultHpreFrequencyHz / uint64(DefaultD2ppre2)
	DefaultPclk3FrequencyHz uint64 = DefaultHpreFrequencyHz / uint64(DefaultD1ppre)
	DefaultPclk4FrequencyHz uint64 = DefaultHpreFrequencyHz / uint64(DefaultD3ppre)
)

// Configured clock frequencies. Populated by ConfigureClocks (or a board's
// equivalent) during postinit. Peripheral drivers read these to derive
// their own timings.
//
// Reading these before postinit returns zero — drivers must not be used
// before clocks are configured.
var (
	D1cpre    Divider
	Hpre      Divider
	D1ppre    Divider
	D2ppre1   Divider
	D2ppre2   Divider
	D3ppre    Divider
	DivRtcHse Divider

	HseFrequencyHz uint64
	LseFrequencyHz uint64

	Cpu1FrequencyHz uint64
	HpreFrequencyHz uint64

	Hclk1FrequencyHz uint64
	Hclk2FrequencyHz uint64
	Hclk3FrequencyHz uint64
	Hclk4FrequencyHz uint64

	Pclk1FrequencyHz uint64
	Pclk2FrequencyHz uint64
	Pclk3FrequencyHz uint64
	Pclk4FrequencyHz uint64

	Divp1FrequencyHz uint64
	Divq1FrequencyHz uint64
	Divr1FrequencyHz uint64

	Divp2FrequencyHz uint64
	Divq2FrequencyHz uint64
	Divr2FrequencyHz uint64

	Divp3FrequencyHz uint64
	Divq3FrequencyHz uint64
	Divr3FrequencyHz uint64

	PllSourceFrequencyHz         uint64
	RtcSourceFrequencyHz         uint64
	I2c13SourceFrequencyHz       uint64
	I2c4SourceFrequencyHz        uint64
	Usart16SourceFrequencyHz     uint64
	Usart234578SourceFrequencyHz uint64
	Spi123SourceFrequencyHz      uint64
	Spi45SourceFrequencyHz       uint64
	Spi6SourceFrequencyHz        uint64
	SdmmcSourceFrequencyHz       uint64
	RngSourceFrequencyHz         uint64
	FmcSourceFrequencyHz         uint64
	QspiSourceFrequencyHz        uint64
	LtdcSourceFrequencyHz        uint64
	DsiHostReferenceFrequencyHz  uint64
	DsiHostPhyFrequencyHz        uint64
	DsiHostLaneByteFrequencyHz   uint64
	DsiHostTxEscapeFrequencyHz   uint64
)

// SetDefaultFrequencies writes the chip-default frequency values into
// the package globals. Called by the default postinit after ConfigureClocks
// has applied the matching configuration.
//
// Boards that program different clock values must publish their actual
// frequencies (either by writing to the globals directly or by providing
// their own publish function) so peripheral drivers see consistent values.
func SetDefaultFrequencies() {
	D1cpre = DefaultD1cpre
	Hpre = DefaultHpre
	D1ppre = DefaultD1ppre
	D2ppre1 = DefaultD2ppre1
	D2ppre2 = DefaultD2ppre2
	D3ppre = DefaultD3ppre
	DivRtcHse = DefaultDivRtcHse

	HseFrequencyHz = DefaultHseFrequencyHz
	LseFrequencyHz = DefaultLseFrequencyHz

	Cpu1FrequencyHz = DefaultCpu1FrequencyHz
	HpreFrequencyHz = DefaultHpreFrequencyHz

	Hclk1FrequencyHz = DefaultHpreFrequencyHz
	Hclk2FrequencyHz = DefaultHpreFrequencyHz
	Hclk3FrequencyHz = DefaultHpreFrequencyHz
	Hclk4FrequencyHz = DefaultHpreFrequencyHz

	Pclk1FrequencyHz = DefaultPclk1FrequencyHz
	Pclk2FrequencyHz = DefaultPclk2FrequencyHz
	Pclk3FrequencyHz = DefaultPclk3FrequencyHz
	Pclk4FrequencyHz = DefaultPclk4FrequencyHz

	Divp1FrequencyHz = DefaultDivp1FrequencyHz
	Divq1FrequencyHz = DefaultDivq1FrequencyHz
	Divr1FrequencyHz = DefaultDivr1FrequencyHz
	Divp2FrequencyHz = DefaultDivp2FrequencyHz
	Divq2FrequencyHz = DefaultDivq2FrequencyHz
	Divr2FrequencyHz = DefaultDivr2FrequencyHz
	Divp3FrequencyHz = DefaultDivp3FrequencyHz
	Divq3FrequencyHz = DefaultDivq3FrequencyHz
	Divr3FrequencyHz = DefaultDivr3FrequencyHz

	PllSourceFrequencyHz = HsiFrequencyHz

	switch DefaultRtcClockSource {
	case ClockSourceLse:
		RtcSourceFrequencyHz = DefaultLseFrequencyHz
	case ClockSourceLsi:
		RtcSourceFrequencyHz = LsiFrequencyHz
	case ClockSourceHseRtc:
		RtcSourceFrequencyHz = DefaultHseFrequencyHz / uint64(DefaultDivRtcHse)
	}

	I2c13SourceFrequencyHz = DefaultPclk1FrequencyHz
	I2c4SourceFrequencyHz = DefaultPclk4FrequencyHz
	Usart16SourceFrequencyHz = DefaultPclk2FrequencyHz
	Usart234578SourceFrequencyHz = DefaultPclk1FrequencyHz
	Spi123SourceFrequencyHz = DefaultDivq1FrequencyHz
	Spi45SourceFrequencyHz = HsiFrequencyHz
	Spi6SourceFrequencyHz = HsiFrequencyHz
	SdmmcSourceFrequencyHz = DefaultDivr2FrequencyHz
	RngSourceFrequencyHz = Rc48FrequencyHz

	if isRevisionY() {
		// ConfigureClocks runs PLL1 at 5/6 of the default (see revision.go).
		Cpu1FrequencyHz = scaleRevY(Cpu1FrequencyHz)
		HpreFrequencyHz = scaleRevY(HpreFrequencyHz)
		Hclk1FrequencyHz = HpreFrequencyHz
		Hclk2FrequencyHz = HpreFrequencyHz
		Hclk3FrequencyHz = HpreFrequencyHz
		Hclk4FrequencyHz = HpreFrequencyHz
		Pclk1FrequencyHz = scaleRevY(Pclk1FrequencyHz)
		Pclk2FrequencyHz = scaleRevY(Pclk2FrequencyHz)
		Pclk3FrequencyHz = scaleRevY(Pclk3FrequencyHz)
		Pclk4FrequencyHz = scaleRevY(Pclk4FrequencyHz)
		Divp1FrequencyHz = scaleRevY(Divp1FrequencyHz)
		Divq1FrequencyHz = scaleRevY(Divq1FrequencyHz)
		Divr1FrequencyHz = scaleRevY(Divr1FrequencyHz)
		I2c13SourceFrequencyHz = scaleRevY(I2c13SourceFrequencyHz)
		I2c4SourceFrequencyHz = scaleRevY(I2c4SourceFrequencyHz)
		Usart16SourceFrequencyHz = scaleRevY(Usart16SourceFrequencyHz)
		Usart234578SourceFrequencyHz = scaleRevY(Usart234578SourceFrequencyHz)
		Spi123SourceFrequencyHz = scaleRevY(Spi123SourceFrequencyHz)
	}

	// SysTick runs on this core's clock: CPU1 on the Cortex-M7, HCLK on the
	// Cortex-M4.
	cortexm.UpdateSysTickFrequency(uint32(CoreFrequencyHz()))
}

// TimerMultiplier returns the multiplier between the APB peripheral clock
// and the timer clock for a given APB prescaler. Used by timer drivers to
// derive timer-clock frequencies from PCLK frequencies.
func TimerMultiplier(d2ppre Divider) uint64 {
	timpre := rcc.Rcc.Cfgr.GetTimpre()
	switch d2ppre {
	case Div1:
		return 1
	case Div2:
		return 2
	case Div4, Div8, Div16:
		if timpre {
			return 4
		}
		return 2
	default:
		panic("invalid divider value")
	}
}

// APB1TimerFrequencyHz computes the APB1 timer kernel clock (TIM2..TIM7,
// TIM12..TIM14) from hclkHz by reading the live RCC.D2CFGR.D2PPRE1 and
// RCC.CFGR.TIMPRE hardware fields. Safe on Cortex-M4 where Cortex-M7 owns the
// clock tree.
func APB1TimerFrequencyHz(hclkHz uint64) uint64 {
	ppre := rcc.Rcc.D2cfgr.GetD2ppre1()
	if ppre&4 == 0 {
		return hclkHz
	}
	shift := uint(ppre&3) + 1
	if rcc.Rcc.Cfgr.GetTimpre() {
		if shift <= 2 {
			return hclkHz
		}
		return hclkHz >> (shift - 2)
	}
	return hclkHz >> (shift - 1)
}
