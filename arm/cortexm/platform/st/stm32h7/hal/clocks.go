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
	DefaultQspiClockSource   = ClockSourceHclk3
	DefaultPerCkClockSource  = ClockSourceHsi
	DefaultAdcClockSource    = ClockSourcePll2p
)

// PLLConfig configures one STM32H7 PLL (PLL1, PLL2, or PLL3).
// Set Enable=false (or N=0) to leave the PLL off. A zero P, Q, or R divider
// leaves that output disabled.
type PLLConfig struct {
	Enable bool
	M      uint8  // input divider (1..63)
	N      uint16 // VCO multiplier (4..512)
	P      uint8  // P output divider (1..128; 0 = disabled)
	Q      uint8  // Q output divider (1..128; 0 = disabled)
	R      uint8  // R output divider (1..128; 0 = disabled)
}

// DSIClockConfig optionally records the DSIHOST wrapper PLL ratios derived from
// HSE so PublishClockConfig populates DsiHost*FrequencyHz for display drivers.
// The DSIHOST wrapper PLL registers themselves are programmed by hal/dsihost.
type DSIClockConfig struct {
	IDF         uint32
	NDIV        uint32
	ODF         uint32
	TxEscapeDiv uint32
}

// ClockConfig describes a complete STM32H7 clock tree. It is a plain value
// struct containing no pointers so board presets can return it from constants
// during _preinit (before .data/.bss initialization).
type ClockConfig struct {
	// Oscillators.
	HSEHz      uint64
	HSEBypass  bool
	LSEHz      uint64
	EnableHSE  bool
	EnableLSE  bool
	EnableRC48 bool

	// PLLs.
	PLLSource ClockSource // ClockSourceHsi, ClockSourceHse, or ClockSourceCsi
	PLL1      PLLConfig
	PLL2      PLLConfig
	PLL3      PLLConfig

	// Bus prescalers (zero defaults to Div1).
	D1CPRE    Divider
	HPRE      Divider
	D1PPRE    Divider
	D2PPRE1   Divider
	D2PPRE2   Divider
	D3PPRE    Divider
	DivRtcHSE Divider

	// Peripheral kernel clock muxes (ClockSourceNone keeps reset default).
	RTCSource         ClockSource
	I2C13Source       ClockSource
	I2C4Source        ClockSource
	USART16Source     ClockSource
	USART234578Source ClockSource
	SPI123Source      ClockSource
	SPI45Source       ClockSource
	SPI6Source        ClockSource
	SDMMCSource       ClockSource
	RNGSource         ClockSource
	FMCSource         ClockSource
	QSPISource        ClockSource
	PerCKSource       ClockSource
	ADCSource         ClockSource

	// Optional DSIHOST wrapper PLL ratios for PublishClockConfig.
	DSI DSIClockConfig
}

// DefaultClockConfig returns the chip-default STM32H7 clock tree (HSI 64 MHz ->
// 480 MHz CPU1 / 240 MHz HCLK on rev V, automatically scaled to 400 MHz /
// 200 MHz on rev Y).
func DefaultClockConfig() ClockConfig {
	return ClockConfig{
		HSEHz:      DefaultHseFrequencyHz,
		LSEHz:      DefaultLseFrequencyHz,
		EnableHSE:  DefaultEnableHse,
		EnableLSE:  DefaultEnableLse,
		EnableRC48: DefaultEnableRc48,

		PLLSource: DefaultPllSource,
		PLL1: PLLConfig{
			Enable: true,
			M:      DefaultDivm1,
			N:      DefaultDivn1,
			P:      DefaultDivp1,
			Q:      DefaultDivq1,
			R:      DefaultDivr1,
		},
		PLL2: PLLConfig{
			Enable: true,
			M:      DefaultDivm2,
			N:      DefaultDivn2,
			P:      DefaultDivp2,
			Q:      DefaultDivq2,
			R:      DefaultDivr2,
		},
		PLL3: PLLConfig{
			Enable: true,
			M:      DefaultDivm3,
			N:      DefaultDivn3,
			P:      DefaultDivp3,
			Q:      DefaultDivq3,
			R:      DefaultDivr3,
		},

		D1CPRE:    DefaultD1cpre,
		HPRE:      DefaultHpre,
		D1PPRE:    DefaultD1ppre,
		D2PPRE1:   DefaultD2ppre1,
		D2PPRE2:   DefaultD2ppre2,
		D3PPRE:    DefaultD3ppre,
		DivRtcHSE: DefaultDivRtcHse,

		RTCSource:         DefaultRtcClockSource,
		I2C13Source:       DefaultI2c13Source,
		I2C4Source:        DefaultI2c4Source,
		USART16Source:     DefaultUsart16Source,
		USART234578Source: DefaultUsart234578Source,
		SPI123Source:      DefaultSpi123ClockSource,
		SPI45Source:       DefaultSpi45ClockSource,
		SPI6Source:        DefaultSpi6ClockSource,
		SDMMCSource:       DefaultSdmmcClockSource,
		RNGSource:         DefaultRngClockSource,
		FMCSource:         DefaultFmcClockSource,
		QSPISource:        DefaultQspiClockSource,
		PerCKSource:       DefaultPerCkClockSource,
		ADCSource:         DefaultAdcClockSource,
	}
}

func dividerOrOne(d Divider) Divider {
	if d == 0 {
		return Div1
	}
	return d
}

func pllSourceHz(cfg ClockConfig) uint64 {
	switch cfg.PLLSource {
	case ClockSourceHse:
		return cfg.HSEHz
	case ClockSourceHsi:
		return HsiFrequencyHz
	case ClockSourceCsi:
		return CsiFrequencyHz
	default:
		return 0
	}
}

func effectivePLL1N(cfg ClockConfig, revY bool) uint16 {
	if !cfg.PLL1.Enable || cfg.PLL1.M == 0 || cfg.PLL1.N == 0 {
		return cfg.PLL1.N
	}
	if !revY {
		return cfg.PLL1.N
	}
	p := cfg.PLL1.P
	if p == 0 {
		p = 1
	}
	d1cpre := dividerOrOne(cfg.D1CPRE)
	cpuHz := (pllSourceHz(cfg) / uint64(cfg.PLL1.M)) * uint64(cfg.PLL1.N) / uint64(p) / uint64(d1cpre)
	if cpuHz > 400_000_000 {
		return uint16(uint64(cfg.PLL1.N) * revYScaleNum / revYScaleDen)
	}
	return cfg.PLL1.N
}

func pllOutputs(srcHz uint64, p PLLConfig, n uint16) (pHz, qHz, rHz uint64) {
	if !p.Enable || p.M == 0 || n == 0 || srcHz == 0 {
		return 0, 0, 0
	}
	vcoHz := (srcHz / uint64(p.M)) * uint64(n)
	if p.P > 0 {
		pHz = vcoHz / uint64(p.P)
	}
	if p.Q > 0 {
		qHz = vcoHz / uint64(p.Q)
	}
	if p.R > 0 {
		rHz = vcoHz / uint64(p.R)
	}
	return pHz, qHz, rHz
}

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

func resolveClockSource(src, fallback ClockSource, perCkHz uint64) uint64 {
	if src == ClockSourceNone {
		src = fallback
	}
	switch src {
	case ClockSourcePclk1:
		return Pclk1FrequencyHz
	case ClockSourcePclk2:
		return Pclk2FrequencyHz
	case ClockSourcePclk3:
		return Pclk3FrequencyHz
	case ClockSourcePclk4:
		return Pclk4FrequencyHz
	case ClockSourcePll1p:
		return Divp1FrequencyHz
	case ClockSourcePll1q:
		return Divq1FrequencyHz
	case ClockSourcePll1r:
		return Divr1FrequencyHz
	case ClockSourcePll2p:
		return Divp2FrequencyHz
	case ClockSourcePll2q:
		return Divq2FrequencyHz
	case ClockSourcePll2r:
		return Divr2FrequencyHz
	case ClockSourcePll3p:
		return Divp3FrequencyHz
	case ClockSourcePll3q:
		return Divq3FrequencyHz
	case ClockSourcePll3r:
		return Divr3FrequencyHz
	case ClockSourceHse:
		return HseFrequencyHz
	case ClockSourceLse:
		return LseFrequencyHz
	case ClockSourceHsi:
		return HsiFrequencyHz
	case ClockSourceCsi:
		return CsiFrequencyHz
	case ClockSourceLsi:
		return LsiFrequencyHz
	case ClockSourceRc48:
		return Rc48FrequencyHz
	case ClockSourcePerCk:
		return perCkHz
	case ClockSourceCpu1:
		return Cpu1FrequencyHz
	case ClockSourceSysClk:
		return Divp1FrequencyHz
	case ClockSourceHclk3:
		return Hclk3FrequencyHz
	default:
		return 0
	}
}

// PublishClockConfig computes all derived frequencies from cfg, writes them
// into the package globals, and updates SysTick for the calling core. Call
// during _postinit (after .data/.bss initialization) on both Cortex-M7 and
// Cortex-M4.
func PublishClockConfig(cfg ClockConfig) {
	d1cpre := dividerOrOne(cfg.D1CPRE)
	hpre := dividerOrOne(cfg.HPRE)
	d1ppre := dividerOrOne(cfg.D1PPRE)
	d2ppre1 := dividerOrOne(cfg.D2PPRE1)
	d2ppre2 := dividerOrOne(cfg.D2PPRE2)
	d3ppre := dividerOrOne(cfg.D3PPRE)

	D1cpre = d1cpre
	Hpre = hpre
	D1ppre = d1ppre
	D2ppre1 = d2ppre1
	D2ppre2 = d2ppre2
	D3ppre = d3ppre
	DivRtcHse = cfg.DivRtcHSE

	HseFrequencyHz = cfg.HSEHz
	LseFrequencyHz = cfg.LSEHz

	pllSrcHz := pllSourceHz(cfg)
	PllSourceFrequencyHz = pllSrcHz

	pll1N := effectivePLL1N(cfg, isRevisionY())
	Divp1FrequencyHz, Divq1FrequencyHz, Divr1FrequencyHz = pllOutputs(pllSrcHz, cfg.PLL1, pll1N)
	Divp2FrequencyHz, Divq2FrequencyHz, Divr2FrequencyHz = pllOutputs(pllSrcHz, cfg.PLL2, cfg.PLL2.N)
	Divp3FrequencyHz, Divq3FrequencyHz, Divr3FrequencyHz = pllOutputs(pllSrcHz, cfg.PLL3, cfg.PLL3.N)

	sysClkHz := Divp1FrequencyHz
	if sysClkHz == 0 {
		sysClkHz = HsiFrequencyHz
	}

	Cpu1FrequencyHz = sysClkHz / uint64(d1cpre)
	HpreFrequencyHz = Cpu1FrequencyHz / uint64(hpre)

	Hclk1FrequencyHz = HpreFrequencyHz
	Hclk2FrequencyHz = HpreFrequencyHz
	Hclk3FrequencyHz = HpreFrequencyHz
	Hclk4FrequencyHz = HpreFrequencyHz

	Pclk1FrequencyHz = HpreFrequencyHz / uint64(d2ppre1)
	Pclk2FrequencyHz = HpreFrequencyHz / uint64(d2ppre2)
	Pclk3FrequencyHz = HpreFrequencyHz / uint64(d1ppre)
	Pclk4FrequencyHz = HpreFrequencyHz / uint64(d3ppre)

	perCkHz := HsiFrequencyHz
	switch cfg.PerCKSource {
	case ClockSourceCsi:
		perCkHz = CsiFrequencyHz
	case ClockSourceHse:
		perCkHz = cfg.HSEHz
	}

	switch cfg.RTCSource {
	case ClockSourceLse:
		RtcSourceFrequencyHz = cfg.LSEHz
	case ClockSourceLsi:
		RtcSourceFrequencyHz = LsiFrequencyHz
	case ClockSourceHseRtc:
		if cfg.DivRtcHSE > 0 {
			RtcSourceFrequencyHz = cfg.HSEHz / uint64(cfg.DivRtcHSE)
		} else {
			RtcSourceFrequencyHz = 0
		}
	default:
		RtcSourceFrequencyHz = 0
	}

	I2c13SourceFrequencyHz = resolveClockSource(cfg.I2C13Source, ClockSourcePclk1, perCkHz)
	I2c4SourceFrequencyHz = resolveClockSource(cfg.I2C4Source, ClockSourcePclk4, perCkHz)
	Usart16SourceFrequencyHz = resolveClockSource(cfg.USART16Source, ClockSourcePclk2, perCkHz)
	Usart234578SourceFrequencyHz = resolveClockSource(cfg.USART234578Source, ClockSourcePclk1, perCkHz)
	Spi123SourceFrequencyHz = resolveClockSource(cfg.SPI123Source, ClockSourcePll1q, perCkHz)
	Spi45SourceFrequencyHz = resolveClockSource(cfg.SPI45Source, ClockSourcePclk2, perCkHz)
	Spi6SourceFrequencyHz = resolveClockSource(cfg.SPI6Source, ClockSourcePclk4, perCkHz)
	SdmmcSourceFrequencyHz = resolveClockSource(cfg.SDMMCSource, ClockSourcePll1q, perCkHz)
	RngSourceFrequencyHz = resolveClockSource(cfg.RNGSource, ClockSourceRc48, perCkHz)
	FmcSourceFrequencyHz = resolveClockSource(cfg.FMCSource, ClockSourceHclk3, perCkHz)
	QspiSourceFrequencyHz = resolveClockSource(cfg.QSPISource, ClockSourceHclk3, perCkHz)
	LtdcSourceFrequencyHz = Divr3FrequencyHz

	if cfg.DSI.IDF > 0 && cfg.DSI.ODF > 0 && cfg.HSEHz > 0 {
		DsiHostReferenceFrequencyHz = cfg.HSEHz
		DsiHostPhyFrequencyHz = cfg.HSEHz / uint64(cfg.DSI.IDF) * uint64(cfg.DSI.NDIV) / uint64(cfg.DSI.ODF)
		DsiHostLaneByteFrequencyHz = DsiHostPhyFrequencyHz / 8
		if cfg.DSI.TxEscapeDiv > 0 {
			DsiHostTxEscapeFrequencyHz = DsiHostLaneByteFrequencyHz / uint64(cfg.DSI.TxEscapeDiv)
		} else {
			DsiHostTxEscapeFrequencyHz = 0
		}
	} else {
		DsiHostReferenceFrequencyHz = 0
		DsiHostPhyFrequencyHz = 0
		DsiHostLaneByteFrequencyHz = 0
		DsiHostTxEscapeFrequencyHz = 0
	}

	// SysTick runs on this core's clock: CPU1 on the Cortex-M7, HCLK on the
	// Cortex-M4.
	cortexm.UpdateSysTickFrequency(uint32(CoreFrequencyHz()))
}

// SetDefaultFrequencies writes the chip-default frequency values into
// the package globals. Called by the default postinit after ConfigureClocks
// has applied the matching configuration.
func SetDefaultFrequencies() {
	PublishClockConfig(DefaultClockConfig())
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
