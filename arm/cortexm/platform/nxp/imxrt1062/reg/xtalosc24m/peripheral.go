//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package xtalosc24m

import (
	"unsafe"
	"volatile"
)

var (
	Xtalosc24m = (*_xtalosc24m)(unsafe.Pointer(uintptr(0x400d8000)))
)

type _xtalosc24m struct {
	_             [336]byte
	Misc0         RegisterMisc0Type
	Misc0set      RegisterMisc0setType
	Misc0clr      RegisterMisc0clrType
	Misc0tog      RegisterMisc0togType
	_             [272]byte
	Lowpwrctrl    RegisterLowpwrctrlType
	Lowpwrctrlset RegisterLowpwrctrlsetType
	Lowpwrctrlclr RegisterLowpwrctrlclrType
	Lowpwrctrltog RegisterLowpwrctrltogType
	_             [32]byte
	Oscconfig0    RegisterOscconfig0Type
	Oscconfig0set RegisterOscconfig0setType
	Oscconfig0clr RegisterOscconfig0clrType
	Oscconfig0tog RegisterOscconfig0togType
	Oscconfig1    RegisterOscconfig1Type
	Oscconfig1set RegisterOscconfig1setType
	Oscconfig1clr RegisterOscconfig1clrType
	Oscconfig1tog RegisterOscconfig1togType
	Oscconfig2    RegisterOscconfig2Type
	Oscconfig2set RegisterOscconfig2setType
	Oscconfig2clr RegisterOscconfig2clrType
	Oscconfig2tog RegisterOscconfig2togType
}

// RegisterMisc0Type Miscellaneous Register 0
type RegisterMisc0Type uint32

func (r *RegisterMisc0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMisc0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMisc0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMisc0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMisc0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMisc0FieldReftoppwdShift = 0
	RegisterMisc0FieldReftoppwdMask  = 0x1
)

// GetReftoppwd Control bit to power-down the analog bandgap reference circuitry
func (r *RegisterMisc0Type) GetReftoppwd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldReftoppwdMask) != 0
}

// SetReftoppwd Control bit to power-down the analog bandgap reference circuitry
func (r *RegisterMisc0Type) SetReftoppwd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0FieldReftoppwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldReftoppwdMask)
	}
}

type RegisterMisc0FieldReftop_selfbiasoffEnumType bool

const (
	// RegisterMisc0FieldReftopselfbiasoffEnumReftop_selfbiasoff_0 Uses coarse bias currents for startup
	RegisterMisc0FieldReftopselfbiasoffEnumReftop_selfbiasoff_0 RegisterMisc0FieldReftop_selfbiasoffEnumType = false

	// RegisterMisc0FieldReftopselfbiasoffEnumReftop_selfbiasoff_1 Uses bandgap-based bias currents for best performance.
	RegisterMisc0FieldReftopselfbiasoffEnumReftop_selfbiasoff_1 RegisterMisc0FieldReftop_selfbiasoffEnumType = true

	RegisterMisc0FieldReftopselfbiasoffShift = 3
	RegisterMisc0FieldReftopselfbiasoffMask  = 0x8
)

// GetReftopselfbiasoff Control bit to disable the self-bias circuit in the analog bandgap
func (r *RegisterMisc0Type) GetReftopselfbiasoff() RegisterMisc0FieldReftop_selfbiasoffEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldReftopselfbiasoffMask) != 0
}

// SetReftopselfbiasoff Control bit to disable the self-bias circuit in the analog bandgap
func (r *RegisterMisc0Type) SetReftopselfbiasoff(value RegisterMisc0FieldReftop_selfbiasoffEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0FieldReftopselfbiasoffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldReftopselfbiasoffMask)
	}
}

type RegisterMisc0FieldReftop_vbgadjEnumType uint8

const (
	// RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_0 Nominal VBG
	RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_0 RegisterMisc0FieldReftop_vbgadjEnumType = 0x0

	// RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_1 VBG+0.78%
	RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_1 RegisterMisc0FieldReftop_vbgadjEnumType = 0x1

	// RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_2 VBG+1.56%
	RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_2 RegisterMisc0FieldReftop_vbgadjEnumType = 0x2

	// RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_3 VBG+2.34%
	RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_3 RegisterMisc0FieldReftop_vbgadjEnumType = 0x3

	// RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_4 VBG-0.78%
	RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_4 RegisterMisc0FieldReftop_vbgadjEnumType = 0x4

	// RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_5 VBG-1.56%
	RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_5 RegisterMisc0FieldReftop_vbgadjEnumType = 0x5

	// RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_6 VBG-2.34%
	RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_6 RegisterMisc0FieldReftop_vbgadjEnumType = 0x6

	// RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_7 VBG-3.12%
	RegisterMisc0FieldReftopvbgadjEnumReftop_vbgadj_7 RegisterMisc0FieldReftop_vbgadjEnumType = 0x7

	RegisterMisc0FieldReftopvbgadjShift = 4
	RegisterMisc0FieldReftopvbgadjMask  = 0x70
)

// GetReftopvbgadj Not related to oscillator.
func (r *RegisterMisc0Type) GetReftopvbgadj() RegisterMisc0FieldReftop_vbgadjEnumType {
	return RegisterMisc0FieldReftop_vbgadjEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldReftopvbgadjMask) >> RegisterMisc0FieldReftopvbgadjShift)
}

// SetReftopvbgadj Not related to oscillator.
func (r *RegisterMisc0Type) SetReftopvbgadj(value RegisterMisc0FieldReftop_vbgadjEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldReftopvbgadjMask)|(uint32(value)<<RegisterMisc0FieldReftopvbgadjShift))
}

const (
	RegisterMisc0FieldReftopvbgupShift = 7
	RegisterMisc0FieldReftopvbgupMask  = 0x80
)

// GetReftopvbgup Status bit that signals the analog bandgap voltage is up and stable
func (r *RegisterMisc0Type) GetReftopvbgup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldReftopvbgupMask) != 0
}

// SetReftopvbgup Status bit that signals the analog bandgap voltage is up and stable
func (r *RegisterMisc0Type) SetReftopvbgup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0FieldReftopvbgupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldReftopvbgupMask)
	}
}

type RegisterMisc0FieldStop_mode_configEnumType uint8

const (
	// RegisterMisc0FieldStopmodeconfigEnumStop_mode_config_0 All analog except rtc powered down on stop mode assertion. XtalOsc=on, RCOsc=off;
	RegisterMisc0FieldStopmodeconfigEnumStop_mode_config_0 RegisterMisc0FieldStop_mode_configEnumType = 0x0

	// RegisterMisc0FieldStopmodeconfigEnumStop_mode_config_1 Certain analog functions such as certain regulators left up. XtalOsc=on, RCOsc=off;
	RegisterMisc0FieldStopmodeconfigEnumStop_mode_config_1 RegisterMisc0FieldStop_mode_configEnumType = 0x1

	// RegisterMisc0FieldStopmodeconfigEnumStop_mode_config_2 XtalOsc=off, RCOsc=on, Old BG=on, New BG=off.
	RegisterMisc0FieldStopmodeconfigEnumStop_mode_config_2 RegisterMisc0FieldStop_mode_configEnumType = 0x2

	// RegisterMisc0FieldStopmodeconfigEnumStop_mode_config_3 XtalOsc=off, RCOsc=on, Old BG=off, New BG=on.
	RegisterMisc0FieldStopmodeconfigEnumStop_mode_config_3 RegisterMisc0FieldStop_mode_configEnumType = 0x3

	RegisterMisc0FieldStopmodeconfigShift = 10
	RegisterMisc0FieldStopmodeconfigMask  = 0xc00
)

// GetStopmodeconfig Configure the analog behavior in stop mode.Not related to oscillator.
func (r *RegisterMisc0Type) GetStopmodeconfig() RegisterMisc0FieldStop_mode_configEnumType {
	return RegisterMisc0FieldStop_mode_configEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldStopmodeconfigMask) >> RegisterMisc0FieldStopmodeconfigShift)
}

// SetStopmodeconfig Configure the analog behavior in stop mode.Not related to oscillator.
func (r *RegisterMisc0Type) SetStopmodeconfig(value RegisterMisc0FieldStop_mode_configEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldStopmodeconfigMask)|(uint32(value)<<RegisterMisc0FieldStopmodeconfigShift))
}

type RegisterMisc0FieldDiscon_high_snvsEnumType bool

const (
	// RegisterMisc0FieldDisconhighsnvsEnumDiscon_high_snvs_0 Turn on the switch
	RegisterMisc0FieldDisconhighsnvsEnumDiscon_high_snvs_0 RegisterMisc0FieldDiscon_high_snvsEnumType = false

	// RegisterMisc0FieldDisconhighsnvsEnumDiscon_high_snvs_1 Turn off the switch
	RegisterMisc0FieldDisconhighsnvsEnumDiscon_high_snvs_1 RegisterMisc0FieldDiscon_high_snvsEnumType = true

	RegisterMisc0FieldDisconhighsnvsShift = 12
	RegisterMisc0FieldDisconhighsnvsMask  = 0x1000
)

// GetDisconhighsnvs This bit controls a switch from VDD_HIGH_IN to VDD_SNVS_IN.
func (r *RegisterMisc0Type) GetDisconhighsnvs() RegisterMisc0FieldDiscon_high_snvsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldDisconhighsnvsMask) != 0
}

// SetDisconhighsnvs This bit controls a switch from VDD_HIGH_IN to VDD_SNVS_IN.
func (r *RegisterMisc0Type) SetDisconhighsnvs(value RegisterMisc0FieldDiscon_high_snvsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0FieldDisconhighsnvsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldDisconhighsnvsMask)
	}
}

type RegisterMisc0FieldOsc_iEnumType uint8

const (
	// RegisterMisc0FieldOsciEnumNominal Nominal
	RegisterMisc0FieldOsciEnumNominal RegisterMisc0FieldOsc_iEnumType = 0x0

	// RegisterMisc0FieldOsciEnumMinus_12_5_percent Decrease current by 12.5%
	RegisterMisc0FieldOsciEnumMinus_12_5_percent RegisterMisc0FieldOsc_iEnumType = 0x1

	// RegisterMisc0FieldOsciEnumMinus_25_percent Decrease current by 25.0%
	RegisterMisc0FieldOsciEnumMinus_25_percent RegisterMisc0FieldOsc_iEnumType = 0x2

	// RegisterMisc0FieldOsciEnumMinus_37_5_percent Decrease current by 37.5%
	RegisterMisc0FieldOsciEnumMinus_37_5_percent RegisterMisc0FieldOsc_iEnumType = 0x3

	RegisterMisc0FieldOsciShift = 13
	RegisterMisc0FieldOsciMask  = 0x6000
)

// GetOsci This field determines the bias current in the 24MHz oscillator
func (r *RegisterMisc0Type) GetOsci() RegisterMisc0FieldOsc_iEnumType {
	return RegisterMisc0FieldOsc_iEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldOsciMask) >> RegisterMisc0FieldOsciShift)
}

// SetOsci This field determines the bias current in the 24MHz oscillator
func (r *RegisterMisc0Type) SetOsci(value RegisterMisc0FieldOsc_iEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldOsciMask)|(uint32(value)<<RegisterMisc0FieldOsciShift))
}

const (
	RegisterMisc0FieldOscxtalokShift = 15
	RegisterMisc0FieldOscxtalokMask  = 0x8000
)

// GetOscxtalok Status bit that signals that the output of the 24-MHz crystal oscillator is stable
func (r *RegisterMisc0Type) GetOscxtalok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldOscxtalokMask) != 0
}

const (
	RegisterMisc0FieldOscxtalokenShift = 16
	RegisterMisc0FieldOscxtalokenMask  = 0x10000
)

// GetOscxtaloken This bit enables the detector that signals when the 24MHz crystal oscillator is stable.
func (r *RegisterMisc0Type) GetOscxtaloken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldOscxtalokenMask) != 0
}

// SetOscxtaloken This bit enables the detector that signals when the 24MHz crystal oscillator is stable.
func (r *RegisterMisc0Type) SetOscxtaloken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0FieldOscxtalokenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldOscxtalokenMask)
	}
}

type RegisterMisc0FieldClkgate_ctrlEnumType bool

const (
	// RegisterMisc0FieldClkgatectrlEnumAllow_auto_gate Allow the logic to automatically gate the clock when the XTAL is powered down.
	RegisterMisc0FieldClkgatectrlEnumAllow_auto_gate RegisterMisc0FieldClkgate_ctrlEnumType = false

	// RegisterMisc0FieldClkgatectrlEnumNo_auto_gate Prevent the logic from ever gating off the clock.
	RegisterMisc0FieldClkgatectrlEnumNo_auto_gate RegisterMisc0FieldClkgate_ctrlEnumType = true

	RegisterMisc0FieldClkgatectrlShift = 25
	RegisterMisc0FieldClkgatectrlMask  = 0x2000000
)

// GetClkgatectrl This bit allows disabling the clock gate (always ungated) for the xtal 24MHz clock that clocks the digital logic in the analog block
func (r *RegisterMisc0Type) GetClkgatectrl() RegisterMisc0FieldClkgate_ctrlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldClkgatectrlMask) != 0
}

// SetClkgatectrl This bit allows disabling the clock gate (always ungated) for the xtal 24MHz clock that clocks the digital logic in the analog block
func (r *RegisterMisc0Type) SetClkgatectrl(value RegisterMisc0FieldClkgate_ctrlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0FieldClkgatectrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldClkgatectrlMask)
	}
}

type RegisterMisc0FieldClkgate_delayEnumType uint8

const (
	// RegisterMisc0FieldClkgatedelayEnumClkgate_delay_0 0.5ms
	RegisterMisc0FieldClkgatedelayEnumClkgate_delay_0 RegisterMisc0FieldClkgate_delayEnumType = 0x0

	// RegisterMisc0FieldClkgatedelayEnumClkgate_delay_1 1.0ms
	RegisterMisc0FieldClkgatedelayEnumClkgate_delay_1 RegisterMisc0FieldClkgate_delayEnumType = 0x1

	// RegisterMisc0FieldClkgatedelayEnumClkgate_delay_2 2.0ms
	RegisterMisc0FieldClkgatedelayEnumClkgate_delay_2 RegisterMisc0FieldClkgate_delayEnumType = 0x2

	// RegisterMisc0FieldClkgatedelayEnumClkgate_delay_3 3.0ms
	RegisterMisc0FieldClkgatedelayEnumClkgate_delay_3 RegisterMisc0FieldClkgate_delayEnumType = 0x3

	// RegisterMisc0FieldClkgatedelayEnumClkgate_delay_4 4.0ms
	RegisterMisc0FieldClkgatedelayEnumClkgate_delay_4 RegisterMisc0FieldClkgate_delayEnumType = 0x4

	// RegisterMisc0FieldClkgatedelayEnumClkgate_delay_5 5.0ms
	RegisterMisc0FieldClkgatedelayEnumClkgate_delay_5 RegisterMisc0FieldClkgate_delayEnumType = 0x5

	// RegisterMisc0FieldClkgatedelayEnumClkgate_delay_6 6.0ms
	RegisterMisc0FieldClkgatedelayEnumClkgate_delay_6 RegisterMisc0FieldClkgate_delayEnumType = 0x6

	// RegisterMisc0FieldClkgatedelayEnumClkgate_delay_7 7.0ms
	RegisterMisc0FieldClkgatedelayEnumClkgate_delay_7 RegisterMisc0FieldClkgate_delayEnumType = 0x7

	RegisterMisc0FieldClkgatedelayShift = 26
	RegisterMisc0FieldClkgatedelayMask  = 0x1c000000
)

// GetClkgatedelay This field specifies the delay between powering up the XTAL 24MHz clock and releasing the clock to the digital logic inside the analog block
func (r *RegisterMisc0Type) GetClkgatedelay() RegisterMisc0FieldClkgate_delayEnumType {
	return RegisterMisc0FieldClkgate_delayEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldClkgatedelayMask) >> RegisterMisc0FieldClkgatedelayShift)
}

// SetClkgatedelay This field specifies the delay between powering up the XTAL 24MHz clock and releasing the clock to the digital logic inside the analog block
func (r *RegisterMisc0Type) SetClkgatedelay(value RegisterMisc0FieldClkgate_delayEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldClkgatedelayMask)|(uint32(value)<<RegisterMisc0FieldClkgatedelayShift))
}

type RegisterMisc0FieldRtc_xtal_sourceEnumType bool

const (
	// RegisterMisc0FieldRtcxtalsourceEnumRtc_xtal_source_0 Internal ring oscillator
	RegisterMisc0FieldRtcxtalsourceEnumRtc_xtal_source_0 RegisterMisc0FieldRtc_xtal_sourceEnumType = false

	// RegisterMisc0FieldRtcxtalsourceEnumRtc_xtal_source_1 RTC_XTAL
	RegisterMisc0FieldRtcxtalsourceEnumRtc_xtal_source_1 RegisterMisc0FieldRtc_xtal_sourceEnumType = true

	RegisterMisc0FieldRtcxtalsourceShift = 29
	RegisterMisc0FieldRtcxtalsourceMask  = 0x20000000
)

// GetRtcxtalsource This field indicates which chip source is being used for the rtc clock.
func (r *RegisterMisc0Type) GetRtcxtalsource() RegisterMisc0FieldRtc_xtal_sourceEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldRtcxtalsourceMask) != 0
}

const (
	RegisterMisc0FieldXtal24mpwdShift = 30
	RegisterMisc0FieldXtal24mpwdMask  = 0x40000000
)

// GetXtal24mpwd This field powers down the 24M crystal oscillator if set true.
func (r *RegisterMisc0Type) GetXtal24mpwd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldXtal24mpwdMask) != 0
}

// SetXtal24mpwd This field powers down the 24M crystal oscillator if set true.
func (r *RegisterMisc0Type) SetXtal24mpwd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0FieldXtal24mpwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldXtal24mpwdMask)
	}
}

type RegisterMisc0FieldVid_pll_predivEnumType bool

const (
	// RegisterMisc0FieldVidpllpredivEnumVid_pll_prediv_0 Divide by 1
	RegisterMisc0FieldVidpllpredivEnumVid_pll_prediv_0 RegisterMisc0FieldVid_pll_predivEnumType = false

	// RegisterMisc0FieldVidpllpredivEnumVid_pll_prediv_1 Divide by 2
	RegisterMisc0FieldVidpllpredivEnumVid_pll_prediv_1 RegisterMisc0FieldVid_pll_predivEnumType = true

	RegisterMisc0FieldVidpllpredivShift = 31
	RegisterMisc0FieldVidpllpredivMask  = 0x80000000
)

// GetVidpllprediv Predivider for the source clock of the PLL's. Not related to oscillator.
func (r *RegisterMisc0Type) GetVidpllprediv() RegisterMisc0FieldVid_pll_predivEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0FieldVidpllpredivMask) != 0
}

// SetVidpllprediv Predivider for the source clock of the PLL's. Not related to oscillator.
func (r *RegisterMisc0Type) SetVidpllprediv(value RegisterMisc0FieldVid_pll_predivEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0FieldVidpllpredivMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0FieldVidpllpredivMask)
	}
}

// RegisterMisc0setType Miscellaneous Register 0
type RegisterMisc0setType uint32

func (r *RegisterMisc0setType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMisc0setType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMisc0setType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMisc0setType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMisc0setType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMisc0setFieldReftoppwdShift = 0
	RegisterMisc0setFieldReftoppwdMask  = 0x1
)

// GetReftoppwd Control bit to power-down the analog bandgap reference circuitry
func (r *RegisterMisc0setType) GetReftoppwd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldReftoppwdMask) != 0
}

// SetReftoppwd Control bit to power-down the analog bandgap reference circuitry
func (r *RegisterMisc0setType) SetReftoppwd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0setFieldReftoppwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldReftoppwdMask)
	}
}

type RegisterMisc0setFieldReftop_selfbiasoffEnumType bool

const (
	// RegisterMisc0setFieldReftopselfbiasoffEnumReftop_selfbiasoff_0 Uses coarse bias currents for startup
	RegisterMisc0setFieldReftopselfbiasoffEnumReftop_selfbiasoff_0 RegisterMisc0setFieldReftop_selfbiasoffEnumType = false

	// RegisterMisc0setFieldReftopselfbiasoffEnumReftop_selfbiasoff_1 Uses bandgap-based bias currents for best performance.
	RegisterMisc0setFieldReftopselfbiasoffEnumReftop_selfbiasoff_1 RegisterMisc0setFieldReftop_selfbiasoffEnumType = true

	RegisterMisc0setFieldReftopselfbiasoffShift = 3
	RegisterMisc0setFieldReftopselfbiasoffMask  = 0x8
)

// GetReftopselfbiasoff Control bit to disable the self-bias circuit in the analog bandgap
func (r *RegisterMisc0setType) GetReftopselfbiasoff() RegisterMisc0setFieldReftop_selfbiasoffEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldReftopselfbiasoffMask) != 0
}

// SetReftopselfbiasoff Control bit to disable the self-bias circuit in the analog bandgap
func (r *RegisterMisc0setType) SetReftopselfbiasoff(value RegisterMisc0setFieldReftop_selfbiasoffEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0setFieldReftopselfbiasoffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldReftopselfbiasoffMask)
	}
}

type RegisterMisc0setFieldReftop_vbgadjEnumType uint8

const (
	// RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_0 Nominal VBG
	RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_0 RegisterMisc0setFieldReftop_vbgadjEnumType = 0x0

	// RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_1 VBG+0.78%
	RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_1 RegisterMisc0setFieldReftop_vbgadjEnumType = 0x1

	// RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_2 VBG+1.56%
	RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_2 RegisterMisc0setFieldReftop_vbgadjEnumType = 0x2

	// RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_3 VBG+2.34%
	RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_3 RegisterMisc0setFieldReftop_vbgadjEnumType = 0x3

	// RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_4 VBG-0.78%
	RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_4 RegisterMisc0setFieldReftop_vbgadjEnumType = 0x4

	// RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_5 VBG-1.56%
	RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_5 RegisterMisc0setFieldReftop_vbgadjEnumType = 0x5

	// RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_6 VBG-2.34%
	RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_6 RegisterMisc0setFieldReftop_vbgadjEnumType = 0x6

	// RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_7 VBG-3.12%
	RegisterMisc0setFieldReftopvbgadjEnumReftop_vbgadj_7 RegisterMisc0setFieldReftop_vbgadjEnumType = 0x7

	RegisterMisc0setFieldReftopvbgadjShift = 4
	RegisterMisc0setFieldReftopvbgadjMask  = 0x70
)

// GetReftopvbgadj Not related to oscillator.
func (r *RegisterMisc0setType) GetReftopvbgadj() RegisterMisc0setFieldReftop_vbgadjEnumType {
	return RegisterMisc0setFieldReftop_vbgadjEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldReftopvbgadjMask) >> RegisterMisc0setFieldReftopvbgadjShift)
}

// SetReftopvbgadj Not related to oscillator.
func (r *RegisterMisc0setType) SetReftopvbgadj(value RegisterMisc0setFieldReftop_vbgadjEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldReftopvbgadjMask)|(uint32(value)<<RegisterMisc0setFieldReftopvbgadjShift))
}

const (
	RegisterMisc0setFieldReftopvbgupShift = 7
	RegisterMisc0setFieldReftopvbgupMask  = 0x80
)

// GetReftopvbgup Status bit that signals the analog bandgap voltage is up and stable
func (r *RegisterMisc0setType) GetReftopvbgup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldReftopvbgupMask) != 0
}

// SetReftopvbgup Status bit that signals the analog bandgap voltage is up and stable
func (r *RegisterMisc0setType) SetReftopvbgup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0setFieldReftopvbgupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldReftopvbgupMask)
	}
}

type RegisterMisc0setFieldStop_mode_configEnumType uint8

const (
	// RegisterMisc0setFieldStopmodeconfigEnumStop_mode_config_0 All analog except rtc powered down on stop mode assertion. XtalOsc=on, RCOsc=off;
	RegisterMisc0setFieldStopmodeconfigEnumStop_mode_config_0 RegisterMisc0setFieldStop_mode_configEnumType = 0x0

	// RegisterMisc0setFieldStopmodeconfigEnumStop_mode_config_1 Certain analog functions such as certain regulators left up. XtalOsc=on, RCOsc=off;
	RegisterMisc0setFieldStopmodeconfigEnumStop_mode_config_1 RegisterMisc0setFieldStop_mode_configEnumType = 0x1

	// RegisterMisc0setFieldStopmodeconfigEnumStop_mode_config_2 XtalOsc=off, RCOsc=on, Old BG=on, New BG=off.
	RegisterMisc0setFieldStopmodeconfigEnumStop_mode_config_2 RegisterMisc0setFieldStop_mode_configEnumType = 0x2

	// RegisterMisc0setFieldStopmodeconfigEnumStop_mode_config_3 XtalOsc=off, RCOsc=on, Old BG=off, New BG=on.
	RegisterMisc0setFieldStopmodeconfigEnumStop_mode_config_3 RegisterMisc0setFieldStop_mode_configEnumType = 0x3

	RegisterMisc0setFieldStopmodeconfigShift = 10
	RegisterMisc0setFieldStopmodeconfigMask  = 0xc00
)

// GetStopmodeconfig Configure the analog behavior in stop mode.Not related to oscillator.
func (r *RegisterMisc0setType) GetStopmodeconfig() RegisterMisc0setFieldStop_mode_configEnumType {
	return RegisterMisc0setFieldStop_mode_configEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldStopmodeconfigMask) >> RegisterMisc0setFieldStopmodeconfigShift)
}

// SetStopmodeconfig Configure the analog behavior in stop mode.Not related to oscillator.
func (r *RegisterMisc0setType) SetStopmodeconfig(value RegisterMisc0setFieldStop_mode_configEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldStopmodeconfigMask)|(uint32(value)<<RegisterMisc0setFieldStopmodeconfigShift))
}

type RegisterMisc0setFieldDiscon_high_snvsEnumType bool

const (
	// RegisterMisc0setFieldDisconhighsnvsEnumDiscon_high_snvs_0 Turn on the switch
	RegisterMisc0setFieldDisconhighsnvsEnumDiscon_high_snvs_0 RegisterMisc0setFieldDiscon_high_snvsEnumType = false

	// RegisterMisc0setFieldDisconhighsnvsEnumDiscon_high_snvs_1 Turn off the switch
	RegisterMisc0setFieldDisconhighsnvsEnumDiscon_high_snvs_1 RegisterMisc0setFieldDiscon_high_snvsEnumType = true

	RegisterMisc0setFieldDisconhighsnvsShift = 12
	RegisterMisc0setFieldDisconhighsnvsMask  = 0x1000
)

// GetDisconhighsnvs This bit controls a switch from VDD_HIGH_IN to VDD_SNVS_IN.
func (r *RegisterMisc0setType) GetDisconhighsnvs() RegisterMisc0setFieldDiscon_high_snvsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldDisconhighsnvsMask) != 0
}

// SetDisconhighsnvs This bit controls a switch from VDD_HIGH_IN to VDD_SNVS_IN.
func (r *RegisterMisc0setType) SetDisconhighsnvs(value RegisterMisc0setFieldDiscon_high_snvsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0setFieldDisconhighsnvsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldDisconhighsnvsMask)
	}
}

type RegisterMisc0setFieldOsc_iEnumType uint8

const (
	// RegisterMisc0setFieldOsciEnumNominal Nominal
	RegisterMisc0setFieldOsciEnumNominal RegisterMisc0setFieldOsc_iEnumType = 0x0

	// RegisterMisc0setFieldOsciEnumMinus_12_5_percent Decrease current by 12.5%
	RegisterMisc0setFieldOsciEnumMinus_12_5_percent RegisterMisc0setFieldOsc_iEnumType = 0x1

	// RegisterMisc0setFieldOsciEnumMinus_25_percent Decrease current by 25.0%
	RegisterMisc0setFieldOsciEnumMinus_25_percent RegisterMisc0setFieldOsc_iEnumType = 0x2

	// RegisterMisc0setFieldOsciEnumMinus_37_5_percent Decrease current by 37.5%
	RegisterMisc0setFieldOsciEnumMinus_37_5_percent RegisterMisc0setFieldOsc_iEnumType = 0x3

	RegisterMisc0setFieldOsciShift = 13
	RegisterMisc0setFieldOsciMask  = 0x6000
)

// GetOsci This field determines the bias current in the 24MHz oscillator
func (r *RegisterMisc0setType) GetOsci() RegisterMisc0setFieldOsc_iEnumType {
	return RegisterMisc0setFieldOsc_iEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldOsciMask) >> RegisterMisc0setFieldOsciShift)
}

// SetOsci This field determines the bias current in the 24MHz oscillator
func (r *RegisterMisc0setType) SetOsci(value RegisterMisc0setFieldOsc_iEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldOsciMask)|(uint32(value)<<RegisterMisc0setFieldOsciShift))
}

const (
	RegisterMisc0setFieldOscxtalokShift = 15
	RegisterMisc0setFieldOscxtalokMask  = 0x8000
)

// GetOscxtalok Status bit that signals that the output of the 24-MHz crystal oscillator is stable
func (r *RegisterMisc0setType) GetOscxtalok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldOscxtalokMask) != 0
}

const (
	RegisterMisc0setFieldOscxtalokenShift = 16
	RegisterMisc0setFieldOscxtalokenMask  = 0x10000
)

// GetOscxtaloken This bit enables the detector that signals when the 24MHz crystal oscillator is stable.
func (r *RegisterMisc0setType) GetOscxtaloken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldOscxtalokenMask) != 0
}

// SetOscxtaloken This bit enables the detector that signals when the 24MHz crystal oscillator is stable.
func (r *RegisterMisc0setType) SetOscxtaloken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0setFieldOscxtalokenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldOscxtalokenMask)
	}
}

type RegisterMisc0setFieldClkgate_ctrlEnumType bool

const (
	// RegisterMisc0setFieldClkgatectrlEnumAllow_auto_gate Allow the logic to automatically gate the clock when the XTAL is powered down.
	RegisterMisc0setFieldClkgatectrlEnumAllow_auto_gate RegisterMisc0setFieldClkgate_ctrlEnumType = false

	// RegisterMisc0setFieldClkgatectrlEnumNo_auto_gate Prevent the logic from ever gating off the clock.
	RegisterMisc0setFieldClkgatectrlEnumNo_auto_gate RegisterMisc0setFieldClkgate_ctrlEnumType = true

	RegisterMisc0setFieldClkgatectrlShift = 25
	RegisterMisc0setFieldClkgatectrlMask  = 0x2000000
)

// GetClkgatectrl This bit allows disabling the clock gate (always ungated) for the xtal 24MHz clock that clocks the digital logic in the analog block
func (r *RegisterMisc0setType) GetClkgatectrl() RegisterMisc0setFieldClkgate_ctrlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldClkgatectrlMask) != 0
}

// SetClkgatectrl This bit allows disabling the clock gate (always ungated) for the xtal 24MHz clock that clocks the digital logic in the analog block
func (r *RegisterMisc0setType) SetClkgatectrl(value RegisterMisc0setFieldClkgate_ctrlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0setFieldClkgatectrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldClkgatectrlMask)
	}
}

type RegisterMisc0setFieldClkgate_delayEnumType uint8

const (
	// RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_0 0.5ms
	RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_0 RegisterMisc0setFieldClkgate_delayEnumType = 0x0

	// RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_1 1.0ms
	RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_1 RegisterMisc0setFieldClkgate_delayEnumType = 0x1

	// RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_2 2.0ms
	RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_2 RegisterMisc0setFieldClkgate_delayEnumType = 0x2

	// RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_3 3.0ms
	RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_3 RegisterMisc0setFieldClkgate_delayEnumType = 0x3

	// RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_4 4.0ms
	RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_4 RegisterMisc0setFieldClkgate_delayEnumType = 0x4

	// RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_5 5.0ms
	RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_5 RegisterMisc0setFieldClkgate_delayEnumType = 0x5

	// RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_6 6.0ms
	RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_6 RegisterMisc0setFieldClkgate_delayEnumType = 0x6

	// RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_7 7.0ms
	RegisterMisc0setFieldClkgatedelayEnumClkgate_delay_7 RegisterMisc0setFieldClkgate_delayEnumType = 0x7

	RegisterMisc0setFieldClkgatedelayShift = 26
	RegisterMisc0setFieldClkgatedelayMask  = 0x1c000000
)

// GetClkgatedelay This field specifies the delay between powering up the XTAL 24MHz clock and releasing the clock to the digital logic inside the analog block
func (r *RegisterMisc0setType) GetClkgatedelay() RegisterMisc0setFieldClkgate_delayEnumType {
	return RegisterMisc0setFieldClkgate_delayEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldClkgatedelayMask) >> RegisterMisc0setFieldClkgatedelayShift)
}

// SetClkgatedelay This field specifies the delay between powering up the XTAL 24MHz clock and releasing the clock to the digital logic inside the analog block
func (r *RegisterMisc0setType) SetClkgatedelay(value RegisterMisc0setFieldClkgate_delayEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldClkgatedelayMask)|(uint32(value)<<RegisterMisc0setFieldClkgatedelayShift))
}

type RegisterMisc0setFieldRtc_xtal_sourceEnumType bool

const (
	// RegisterMisc0setFieldRtcxtalsourceEnumRtc_xtal_source_0 Internal ring oscillator
	RegisterMisc0setFieldRtcxtalsourceEnumRtc_xtal_source_0 RegisterMisc0setFieldRtc_xtal_sourceEnumType = false

	// RegisterMisc0setFieldRtcxtalsourceEnumRtc_xtal_source_1 RTC_XTAL
	RegisterMisc0setFieldRtcxtalsourceEnumRtc_xtal_source_1 RegisterMisc0setFieldRtc_xtal_sourceEnumType = true

	RegisterMisc0setFieldRtcxtalsourceShift = 29
	RegisterMisc0setFieldRtcxtalsourceMask  = 0x20000000
)

// GetRtcxtalsource This field indicates which chip source is being used for the rtc clock.
func (r *RegisterMisc0setType) GetRtcxtalsource() RegisterMisc0setFieldRtc_xtal_sourceEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldRtcxtalsourceMask) != 0
}

const (
	RegisterMisc0setFieldXtal24mpwdShift = 30
	RegisterMisc0setFieldXtal24mpwdMask  = 0x40000000
)

// GetXtal24mpwd This field powers down the 24M crystal oscillator if set true.
func (r *RegisterMisc0setType) GetXtal24mpwd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldXtal24mpwdMask) != 0
}

// SetXtal24mpwd This field powers down the 24M crystal oscillator if set true.
func (r *RegisterMisc0setType) SetXtal24mpwd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0setFieldXtal24mpwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldXtal24mpwdMask)
	}
}

type RegisterMisc0setFieldVid_pll_predivEnumType bool

const (
	// RegisterMisc0setFieldVidpllpredivEnumVid_pll_prediv_0 Divide by 1
	RegisterMisc0setFieldVidpllpredivEnumVid_pll_prediv_0 RegisterMisc0setFieldVid_pll_predivEnumType = false

	// RegisterMisc0setFieldVidpllpredivEnumVid_pll_prediv_1 Divide by 2
	RegisterMisc0setFieldVidpllpredivEnumVid_pll_prediv_1 RegisterMisc0setFieldVid_pll_predivEnumType = true

	RegisterMisc0setFieldVidpllpredivShift = 31
	RegisterMisc0setFieldVidpllpredivMask  = 0x80000000
)

// GetVidpllprediv Predivider for the source clock of the PLL's. Not related to oscillator.
func (r *RegisterMisc0setType) GetVidpllprediv() RegisterMisc0setFieldVid_pll_predivEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0setFieldVidpllpredivMask) != 0
}

// SetVidpllprediv Predivider for the source clock of the PLL's. Not related to oscillator.
func (r *RegisterMisc0setType) SetVidpllprediv(value RegisterMisc0setFieldVid_pll_predivEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0setFieldVidpllpredivMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0setFieldVidpllpredivMask)
	}
}

// RegisterMisc0clrType Miscellaneous Register 0
type RegisterMisc0clrType uint32

func (r *RegisterMisc0clrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMisc0clrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMisc0clrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMisc0clrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMisc0clrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMisc0clrFieldReftoppwdShift = 0
	RegisterMisc0clrFieldReftoppwdMask  = 0x1
)

// GetReftoppwd Control bit to power-down the analog bandgap reference circuitry
func (r *RegisterMisc0clrType) GetReftoppwd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldReftoppwdMask) != 0
}

// SetReftoppwd Control bit to power-down the analog bandgap reference circuitry
func (r *RegisterMisc0clrType) SetReftoppwd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0clrFieldReftoppwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldReftoppwdMask)
	}
}

type RegisterMisc0clrFieldReftop_selfbiasoffEnumType bool

const (
	// RegisterMisc0clrFieldReftopselfbiasoffEnumReftop_selfbiasoff_0 Uses coarse bias currents for startup
	RegisterMisc0clrFieldReftopselfbiasoffEnumReftop_selfbiasoff_0 RegisterMisc0clrFieldReftop_selfbiasoffEnumType = false

	// RegisterMisc0clrFieldReftopselfbiasoffEnumReftop_selfbiasoff_1 Uses bandgap-based bias currents for best performance.
	RegisterMisc0clrFieldReftopselfbiasoffEnumReftop_selfbiasoff_1 RegisterMisc0clrFieldReftop_selfbiasoffEnumType = true

	RegisterMisc0clrFieldReftopselfbiasoffShift = 3
	RegisterMisc0clrFieldReftopselfbiasoffMask  = 0x8
)

// GetReftopselfbiasoff Control bit to disable the self-bias circuit in the analog bandgap
func (r *RegisterMisc0clrType) GetReftopselfbiasoff() RegisterMisc0clrFieldReftop_selfbiasoffEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldReftopselfbiasoffMask) != 0
}

// SetReftopselfbiasoff Control bit to disable the self-bias circuit in the analog bandgap
func (r *RegisterMisc0clrType) SetReftopselfbiasoff(value RegisterMisc0clrFieldReftop_selfbiasoffEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0clrFieldReftopselfbiasoffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldReftopselfbiasoffMask)
	}
}

type RegisterMisc0clrFieldReftop_vbgadjEnumType uint8

const (
	// RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_0 Nominal VBG
	RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_0 RegisterMisc0clrFieldReftop_vbgadjEnumType = 0x0

	// RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_1 VBG+0.78%
	RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_1 RegisterMisc0clrFieldReftop_vbgadjEnumType = 0x1

	// RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_2 VBG+1.56%
	RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_2 RegisterMisc0clrFieldReftop_vbgadjEnumType = 0x2

	// RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_3 VBG+2.34%
	RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_3 RegisterMisc0clrFieldReftop_vbgadjEnumType = 0x3

	// RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_4 VBG-0.78%
	RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_4 RegisterMisc0clrFieldReftop_vbgadjEnumType = 0x4

	// RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_5 VBG-1.56%
	RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_5 RegisterMisc0clrFieldReftop_vbgadjEnumType = 0x5

	// RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_6 VBG-2.34%
	RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_6 RegisterMisc0clrFieldReftop_vbgadjEnumType = 0x6

	// RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_7 VBG-3.12%
	RegisterMisc0clrFieldReftopvbgadjEnumReftop_vbgadj_7 RegisterMisc0clrFieldReftop_vbgadjEnumType = 0x7

	RegisterMisc0clrFieldReftopvbgadjShift = 4
	RegisterMisc0clrFieldReftopvbgadjMask  = 0x70
)

// GetReftopvbgadj Not related to oscillator.
func (r *RegisterMisc0clrType) GetReftopvbgadj() RegisterMisc0clrFieldReftop_vbgadjEnumType {
	return RegisterMisc0clrFieldReftop_vbgadjEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldReftopvbgadjMask) >> RegisterMisc0clrFieldReftopvbgadjShift)
}

// SetReftopvbgadj Not related to oscillator.
func (r *RegisterMisc0clrType) SetReftopvbgadj(value RegisterMisc0clrFieldReftop_vbgadjEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldReftopvbgadjMask)|(uint32(value)<<RegisterMisc0clrFieldReftopvbgadjShift))
}

const (
	RegisterMisc0clrFieldReftopvbgupShift = 7
	RegisterMisc0clrFieldReftopvbgupMask  = 0x80
)

// GetReftopvbgup Status bit that signals the analog bandgap voltage is up and stable
func (r *RegisterMisc0clrType) GetReftopvbgup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldReftopvbgupMask) != 0
}

// SetReftopvbgup Status bit that signals the analog bandgap voltage is up and stable
func (r *RegisterMisc0clrType) SetReftopvbgup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0clrFieldReftopvbgupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldReftopvbgupMask)
	}
}

type RegisterMisc0clrFieldStop_mode_configEnumType uint8

const (
	// RegisterMisc0clrFieldStopmodeconfigEnumStop_mode_config_0 All analog except rtc powered down on stop mode assertion. XtalOsc=on, RCOsc=off;
	RegisterMisc0clrFieldStopmodeconfigEnumStop_mode_config_0 RegisterMisc0clrFieldStop_mode_configEnumType = 0x0

	// RegisterMisc0clrFieldStopmodeconfigEnumStop_mode_config_1 Certain analog functions such as certain regulators left up. XtalOsc=on, RCOsc=off;
	RegisterMisc0clrFieldStopmodeconfigEnumStop_mode_config_1 RegisterMisc0clrFieldStop_mode_configEnumType = 0x1

	// RegisterMisc0clrFieldStopmodeconfigEnumStop_mode_config_2 XtalOsc=off, RCOsc=on, Old BG=on, New BG=off.
	RegisterMisc0clrFieldStopmodeconfigEnumStop_mode_config_2 RegisterMisc0clrFieldStop_mode_configEnumType = 0x2

	// RegisterMisc0clrFieldStopmodeconfigEnumStop_mode_config_3 XtalOsc=off, RCOsc=on, Old BG=off, New BG=on.
	RegisterMisc0clrFieldStopmodeconfigEnumStop_mode_config_3 RegisterMisc0clrFieldStop_mode_configEnumType = 0x3

	RegisterMisc0clrFieldStopmodeconfigShift = 10
	RegisterMisc0clrFieldStopmodeconfigMask  = 0xc00
)

// GetStopmodeconfig Configure the analog behavior in stop mode.Not related to oscillator.
func (r *RegisterMisc0clrType) GetStopmodeconfig() RegisterMisc0clrFieldStop_mode_configEnumType {
	return RegisterMisc0clrFieldStop_mode_configEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldStopmodeconfigMask) >> RegisterMisc0clrFieldStopmodeconfigShift)
}

// SetStopmodeconfig Configure the analog behavior in stop mode.Not related to oscillator.
func (r *RegisterMisc0clrType) SetStopmodeconfig(value RegisterMisc0clrFieldStop_mode_configEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldStopmodeconfigMask)|(uint32(value)<<RegisterMisc0clrFieldStopmodeconfigShift))
}

type RegisterMisc0clrFieldDiscon_high_snvsEnumType bool

const (
	// RegisterMisc0clrFieldDisconhighsnvsEnumDiscon_high_snvs_0 Turn on the switch
	RegisterMisc0clrFieldDisconhighsnvsEnumDiscon_high_snvs_0 RegisterMisc0clrFieldDiscon_high_snvsEnumType = false

	// RegisterMisc0clrFieldDisconhighsnvsEnumDiscon_high_snvs_1 Turn off the switch
	RegisterMisc0clrFieldDisconhighsnvsEnumDiscon_high_snvs_1 RegisterMisc0clrFieldDiscon_high_snvsEnumType = true

	RegisterMisc0clrFieldDisconhighsnvsShift = 12
	RegisterMisc0clrFieldDisconhighsnvsMask  = 0x1000
)

// GetDisconhighsnvs This bit controls a switch from VDD_HIGH_IN to VDD_SNVS_IN.
func (r *RegisterMisc0clrType) GetDisconhighsnvs() RegisterMisc0clrFieldDiscon_high_snvsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldDisconhighsnvsMask) != 0
}

// SetDisconhighsnvs This bit controls a switch from VDD_HIGH_IN to VDD_SNVS_IN.
func (r *RegisterMisc0clrType) SetDisconhighsnvs(value RegisterMisc0clrFieldDiscon_high_snvsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0clrFieldDisconhighsnvsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldDisconhighsnvsMask)
	}
}

type RegisterMisc0clrFieldOsc_iEnumType uint8

const (
	// RegisterMisc0clrFieldOsciEnumNominal Nominal
	RegisterMisc0clrFieldOsciEnumNominal RegisterMisc0clrFieldOsc_iEnumType = 0x0

	// RegisterMisc0clrFieldOsciEnumMinus_12_5_percent Decrease current by 12.5%
	RegisterMisc0clrFieldOsciEnumMinus_12_5_percent RegisterMisc0clrFieldOsc_iEnumType = 0x1

	// RegisterMisc0clrFieldOsciEnumMinus_25_percent Decrease current by 25.0%
	RegisterMisc0clrFieldOsciEnumMinus_25_percent RegisterMisc0clrFieldOsc_iEnumType = 0x2

	// RegisterMisc0clrFieldOsciEnumMinus_37_5_percent Decrease current by 37.5%
	RegisterMisc0clrFieldOsciEnumMinus_37_5_percent RegisterMisc0clrFieldOsc_iEnumType = 0x3

	RegisterMisc0clrFieldOsciShift = 13
	RegisterMisc0clrFieldOsciMask  = 0x6000
)

// GetOsci This field determines the bias current in the 24MHz oscillator
func (r *RegisterMisc0clrType) GetOsci() RegisterMisc0clrFieldOsc_iEnumType {
	return RegisterMisc0clrFieldOsc_iEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldOsciMask) >> RegisterMisc0clrFieldOsciShift)
}

// SetOsci This field determines the bias current in the 24MHz oscillator
func (r *RegisterMisc0clrType) SetOsci(value RegisterMisc0clrFieldOsc_iEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldOsciMask)|(uint32(value)<<RegisterMisc0clrFieldOsciShift))
}

const (
	RegisterMisc0clrFieldOscxtalokShift = 15
	RegisterMisc0clrFieldOscxtalokMask  = 0x8000
)

// GetOscxtalok Status bit that signals that the output of the 24-MHz crystal oscillator is stable
func (r *RegisterMisc0clrType) GetOscxtalok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldOscxtalokMask) != 0
}

const (
	RegisterMisc0clrFieldOscxtalokenShift = 16
	RegisterMisc0clrFieldOscxtalokenMask  = 0x10000
)

// GetOscxtaloken This bit enables the detector that signals when the 24MHz crystal oscillator is stable.
func (r *RegisterMisc0clrType) GetOscxtaloken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldOscxtalokenMask) != 0
}

// SetOscxtaloken This bit enables the detector that signals when the 24MHz crystal oscillator is stable.
func (r *RegisterMisc0clrType) SetOscxtaloken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0clrFieldOscxtalokenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldOscxtalokenMask)
	}
}

type RegisterMisc0clrFieldClkgate_ctrlEnumType bool

const (
	// RegisterMisc0clrFieldClkgatectrlEnumAllow_auto_gate Allow the logic to automatically gate the clock when the XTAL is powered down.
	RegisterMisc0clrFieldClkgatectrlEnumAllow_auto_gate RegisterMisc0clrFieldClkgate_ctrlEnumType = false

	// RegisterMisc0clrFieldClkgatectrlEnumNo_auto_gate Prevent the logic from ever gating off the clock.
	RegisterMisc0clrFieldClkgatectrlEnumNo_auto_gate RegisterMisc0clrFieldClkgate_ctrlEnumType = true

	RegisterMisc0clrFieldClkgatectrlShift = 25
	RegisterMisc0clrFieldClkgatectrlMask  = 0x2000000
)

// GetClkgatectrl This bit allows disabling the clock gate (always ungated) for the xtal 24MHz clock that clocks the digital logic in the analog block
func (r *RegisterMisc0clrType) GetClkgatectrl() RegisterMisc0clrFieldClkgate_ctrlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldClkgatectrlMask) != 0
}

// SetClkgatectrl This bit allows disabling the clock gate (always ungated) for the xtal 24MHz clock that clocks the digital logic in the analog block
func (r *RegisterMisc0clrType) SetClkgatectrl(value RegisterMisc0clrFieldClkgate_ctrlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0clrFieldClkgatectrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldClkgatectrlMask)
	}
}

type RegisterMisc0clrFieldClkgate_delayEnumType uint8

const (
	// RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_0 0.5ms
	RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_0 RegisterMisc0clrFieldClkgate_delayEnumType = 0x0

	// RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_1 1.0ms
	RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_1 RegisterMisc0clrFieldClkgate_delayEnumType = 0x1

	// RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_2 2.0ms
	RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_2 RegisterMisc0clrFieldClkgate_delayEnumType = 0x2

	// RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_3 3.0ms
	RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_3 RegisterMisc0clrFieldClkgate_delayEnumType = 0x3

	// RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_4 4.0ms
	RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_4 RegisterMisc0clrFieldClkgate_delayEnumType = 0x4

	// RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_5 5.0ms
	RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_5 RegisterMisc0clrFieldClkgate_delayEnumType = 0x5

	// RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_6 6.0ms
	RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_6 RegisterMisc0clrFieldClkgate_delayEnumType = 0x6

	// RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_7 7.0ms
	RegisterMisc0clrFieldClkgatedelayEnumClkgate_delay_7 RegisterMisc0clrFieldClkgate_delayEnumType = 0x7

	RegisterMisc0clrFieldClkgatedelayShift = 26
	RegisterMisc0clrFieldClkgatedelayMask  = 0x1c000000
)

// GetClkgatedelay This field specifies the delay between powering up the XTAL 24MHz clock and releasing the clock to the digital logic inside the analog block
func (r *RegisterMisc0clrType) GetClkgatedelay() RegisterMisc0clrFieldClkgate_delayEnumType {
	return RegisterMisc0clrFieldClkgate_delayEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldClkgatedelayMask) >> RegisterMisc0clrFieldClkgatedelayShift)
}

// SetClkgatedelay This field specifies the delay between powering up the XTAL 24MHz clock and releasing the clock to the digital logic inside the analog block
func (r *RegisterMisc0clrType) SetClkgatedelay(value RegisterMisc0clrFieldClkgate_delayEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldClkgatedelayMask)|(uint32(value)<<RegisterMisc0clrFieldClkgatedelayShift))
}

type RegisterMisc0clrFieldRtc_xtal_sourceEnumType bool

const (
	// RegisterMisc0clrFieldRtcxtalsourceEnumRtc_xtal_source_0 Internal ring oscillator
	RegisterMisc0clrFieldRtcxtalsourceEnumRtc_xtal_source_0 RegisterMisc0clrFieldRtc_xtal_sourceEnumType = false

	// RegisterMisc0clrFieldRtcxtalsourceEnumRtc_xtal_source_1 RTC_XTAL
	RegisterMisc0clrFieldRtcxtalsourceEnumRtc_xtal_source_1 RegisterMisc0clrFieldRtc_xtal_sourceEnumType = true

	RegisterMisc0clrFieldRtcxtalsourceShift = 29
	RegisterMisc0clrFieldRtcxtalsourceMask  = 0x20000000
)

// GetRtcxtalsource This field indicates which chip source is being used for the rtc clock.
func (r *RegisterMisc0clrType) GetRtcxtalsource() RegisterMisc0clrFieldRtc_xtal_sourceEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldRtcxtalsourceMask) != 0
}

const (
	RegisterMisc0clrFieldXtal24mpwdShift = 30
	RegisterMisc0clrFieldXtal24mpwdMask  = 0x40000000
)

// GetXtal24mpwd This field powers down the 24M crystal oscillator if set true.
func (r *RegisterMisc0clrType) GetXtal24mpwd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldXtal24mpwdMask) != 0
}

// SetXtal24mpwd This field powers down the 24M crystal oscillator if set true.
func (r *RegisterMisc0clrType) SetXtal24mpwd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0clrFieldXtal24mpwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldXtal24mpwdMask)
	}
}

type RegisterMisc0clrFieldVid_pll_predivEnumType bool

const (
	// RegisterMisc0clrFieldVidpllpredivEnumVid_pll_prediv_0 Divide by 1
	RegisterMisc0clrFieldVidpllpredivEnumVid_pll_prediv_0 RegisterMisc0clrFieldVid_pll_predivEnumType = false

	// RegisterMisc0clrFieldVidpllpredivEnumVid_pll_prediv_1 Divide by 2
	RegisterMisc0clrFieldVidpllpredivEnumVid_pll_prediv_1 RegisterMisc0clrFieldVid_pll_predivEnumType = true

	RegisterMisc0clrFieldVidpllpredivShift = 31
	RegisterMisc0clrFieldVidpllpredivMask  = 0x80000000
)

// GetVidpllprediv Predivider for the source clock of the PLL's. Not related to oscillator.
func (r *RegisterMisc0clrType) GetVidpllprediv() RegisterMisc0clrFieldVid_pll_predivEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0clrFieldVidpllpredivMask) != 0
}

// SetVidpllprediv Predivider for the source clock of the PLL's. Not related to oscillator.
func (r *RegisterMisc0clrType) SetVidpllprediv(value RegisterMisc0clrFieldVid_pll_predivEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0clrFieldVidpllpredivMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0clrFieldVidpllpredivMask)
	}
}

// RegisterMisc0togType Miscellaneous Register 0
type RegisterMisc0togType uint32

func (r *RegisterMisc0togType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMisc0togType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMisc0togType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMisc0togType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMisc0togType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMisc0togFieldReftoppwdShift = 0
	RegisterMisc0togFieldReftoppwdMask  = 0x1
)

// GetReftoppwd Control bit to power-down the analog bandgap reference circuitry
func (r *RegisterMisc0togType) GetReftoppwd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldReftoppwdMask) != 0
}

// SetReftoppwd Control bit to power-down the analog bandgap reference circuitry
func (r *RegisterMisc0togType) SetReftoppwd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0togFieldReftoppwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldReftoppwdMask)
	}
}

type RegisterMisc0togFieldReftop_selfbiasoffEnumType bool

const (
	// RegisterMisc0togFieldReftopselfbiasoffEnumReftop_selfbiasoff_0 Uses coarse bias currents for startup
	RegisterMisc0togFieldReftopselfbiasoffEnumReftop_selfbiasoff_0 RegisterMisc0togFieldReftop_selfbiasoffEnumType = false

	// RegisterMisc0togFieldReftopselfbiasoffEnumReftop_selfbiasoff_1 Uses bandgap-based bias currents for best performance.
	RegisterMisc0togFieldReftopselfbiasoffEnumReftop_selfbiasoff_1 RegisterMisc0togFieldReftop_selfbiasoffEnumType = true

	RegisterMisc0togFieldReftopselfbiasoffShift = 3
	RegisterMisc0togFieldReftopselfbiasoffMask  = 0x8
)

// GetReftopselfbiasoff Control bit to disable the self-bias circuit in the analog bandgap
func (r *RegisterMisc0togType) GetReftopselfbiasoff() RegisterMisc0togFieldReftop_selfbiasoffEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldReftopselfbiasoffMask) != 0
}

// SetReftopselfbiasoff Control bit to disable the self-bias circuit in the analog bandgap
func (r *RegisterMisc0togType) SetReftopselfbiasoff(value RegisterMisc0togFieldReftop_selfbiasoffEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0togFieldReftopselfbiasoffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldReftopselfbiasoffMask)
	}
}

type RegisterMisc0togFieldReftop_vbgadjEnumType uint8

const (
	// RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_0 Nominal VBG
	RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_0 RegisterMisc0togFieldReftop_vbgadjEnumType = 0x0

	// RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_1 VBG+0.78%
	RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_1 RegisterMisc0togFieldReftop_vbgadjEnumType = 0x1

	// RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_2 VBG+1.56%
	RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_2 RegisterMisc0togFieldReftop_vbgadjEnumType = 0x2

	// RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_3 VBG+2.34%
	RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_3 RegisterMisc0togFieldReftop_vbgadjEnumType = 0x3

	// RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_4 VBG-0.78%
	RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_4 RegisterMisc0togFieldReftop_vbgadjEnumType = 0x4

	// RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_5 VBG-1.56%
	RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_5 RegisterMisc0togFieldReftop_vbgadjEnumType = 0x5

	// RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_6 VBG-2.34%
	RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_6 RegisterMisc0togFieldReftop_vbgadjEnumType = 0x6

	// RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_7 VBG-3.12%
	RegisterMisc0togFieldReftopvbgadjEnumReftop_vbgadj_7 RegisterMisc0togFieldReftop_vbgadjEnumType = 0x7

	RegisterMisc0togFieldReftopvbgadjShift = 4
	RegisterMisc0togFieldReftopvbgadjMask  = 0x70
)

// GetReftopvbgadj Not related to oscillator.
func (r *RegisterMisc0togType) GetReftopvbgadj() RegisterMisc0togFieldReftop_vbgadjEnumType {
	return RegisterMisc0togFieldReftop_vbgadjEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldReftopvbgadjMask) >> RegisterMisc0togFieldReftopvbgadjShift)
}

// SetReftopvbgadj Not related to oscillator.
func (r *RegisterMisc0togType) SetReftopvbgadj(value RegisterMisc0togFieldReftop_vbgadjEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldReftopvbgadjMask)|(uint32(value)<<RegisterMisc0togFieldReftopvbgadjShift))
}

const (
	RegisterMisc0togFieldReftopvbgupShift = 7
	RegisterMisc0togFieldReftopvbgupMask  = 0x80
)

// GetReftopvbgup Status bit that signals the analog bandgap voltage is up and stable
func (r *RegisterMisc0togType) GetReftopvbgup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldReftopvbgupMask) != 0
}

// SetReftopvbgup Status bit that signals the analog bandgap voltage is up and stable
func (r *RegisterMisc0togType) SetReftopvbgup(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0togFieldReftopvbgupMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldReftopvbgupMask)
	}
}

type RegisterMisc0togFieldStop_mode_configEnumType uint8

const (
	// RegisterMisc0togFieldStopmodeconfigEnumStop_mode_config_0 All analog except rtc powered down on stop mode assertion. XtalOsc=on, RCOsc=off;
	RegisterMisc0togFieldStopmodeconfigEnumStop_mode_config_0 RegisterMisc0togFieldStop_mode_configEnumType = 0x0

	// RegisterMisc0togFieldStopmodeconfigEnumStop_mode_config_1 Certain analog functions such as certain regulators left up. XtalOsc=on, RCOsc=off;
	RegisterMisc0togFieldStopmodeconfigEnumStop_mode_config_1 RegisterMisc0togFieldStop_mode_configEnumType = 0x1

	// RegisterMisc0togFieldStopmodeconfigEnumStop_mode_config_2 XtalOsc=off, RCOsc=on, Old BG=on, New BG=off.
	RegisterMisc0togFieldStopmodeconfigEnumStop_mode_config_2 RegisterMisc0togFieldStop_mode_configEnumType = 0x2

	// RegisterMisc0togFieldStopmodeconfigEnumStop_mode_config_3 XtalOsc=off, RCOsc=on, Old BG=off, New BG=on.
	RegisterMisc0togFieldStopmodeconfigEnumStop_mode_config_3 RegisterMisc0togFieldStop_mode_configEnumType = 0x3

	RegisterMisc0togFieldStopmodeconfigShift = 10
	RegisterMisc0togFieldStopmodeconfigMask  = 0xc00
)

// GetStopmodeconfig Configure the analog behavior in stop mode.Not related to oscillator.
func (r *RegisterMisc0togType) GetStopmodeconfig() RegisterMisc0togFieldStop_mode_configEnumType {
	return RegisterMisc0togFieldStop_mode_configEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldStopmodeconfigMask) >> RegisterMisc0togFieldStopmodeconfigShift)
}

// SetStopmodeconfig Configure the analog behavior in stop mode.Not related to oscillator.
func (r *RegisterMisc0togType) SetStopmodeconfig(value RegisterMisc0togFieldStop_mode_configEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldStopmodeconfigMask)|(uint32(value)<<RegisterMisc0togFieldStopmodeconfigShift))
}

type RegisterMisc0togFieldDiscon_high_snvsEnumType bool

const (
	// RegisterMisc0togFieldDisconhighsnvsEnumDiscon_high_snvs_0 Turn on the switch
	RegisterMisc0togFieldDisconhighsnvsEnumDiscon_high_snvs_0 RegisterMisc0togFieldDiscon_high_snvsEnumType = false

	// RegisterMisc0togFieldDisconhighsnvsEnumDiscon_high_snvs_1 Turn off the switch
	RegisterMisc0togFieldDisconhighsnvsEnumDiscon_high_snvs_1 RegisterMisc0togFieldDiscon_high_snvsEnumType = true

	RegisterMisc0togFieldDisconhighsnvsShift = 12
	RegisterMisc0togFieldDisconhighsnvsMask  = 0x1000
)

// GetDisconhighsnvs This bit controls a switch from VDD_HIGH_IN to VDD_SNVS_IN.
func (r *RegisterMisc0togType) GetDisconhighsnvs() RegisterMisc0togFieldDiscon_high_snvsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldDisconhighsnvsMask) != 0
}

// SetDisconhighsnvs This bit controls a switch from VDD_HIGH_IN to VDD_SNVS_IN.
func (r *RegisterMisc0togType) SetDisconhighsnvs(value RegisterMisc0togFieldDiscon_high_snvsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0togFieldDisconhighsnvsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldDisconhighsnvsMask)
	}
}

type RegisterMisc0togFieldOsc_iEnumType uint8

const (
	// RegisterMisc0togFieldOsciEnumNominal Nominal
	RegisterMisc0togFieldOsciEnumNominal RegisterMisc0togFieldOsc_iEnumType = 0x0

	// RegisterMisc0togFieldOsciEnumMinus_12_5_percent Decrease current by 12.5%
	RegisterMisc0togFieldOsciEnumMinus_12_5_percent RegisterMisc0togFieldOsc_iEnumType = 0x1

	// RegisterMisc0togFieldOsciEnumMinus_25_percent Decrease current by 25.0%
	RegisterMisc0togFieldOsciEnumMinus_25_percent RegisterMisc0togFieldOsc_iEnumType = 0x2

	// RegisterMisc0togFieldOsciEnumMinus_37_5_percent Decrease current by 37.5%
	RegisterMisc0togFieldOsciEnumMinus_37_5_percent RegisterMisc0togFieldOsc_iEnumType = 0x3

	RegisterMisc0togFieldOsciShift = 13
	RegisterMisc0togFieldOsciMask  = 0x6000
)

// GetOsci This field determines the bias current in the 24MHz oscillator
func (r *RegisterMisc0togType) GetOsci() RegisterMisc0togFieldOsc_iEnumType {
	return RegisterMisc0togFieldOsc_iEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldOsciMask) >> RegisterMisc0togFieldOsciShift)
}

// SetOsci This field determines the bias current in the 24MHz oscillator
func (r *RegisterMisc0togType) SetOsci(value RegisterMisc0togFieldOsc_iEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldOsciMask)|(uint32(value)<<RegisterMisc0togFieldOsciShift))
}

const (
	RegisterMisc0togFieldOscxtalokShift = 15
	RegisterMisc0togFieldOscxtalokMask  = 0x8000
)

// GetOscxtalok Status bit that signals that the output of the 24-MHz crystal oscillator is stable
func (r *RegisterMisc0togType) GetOscxtalok() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldOscxtalokMask) != 0
}

const (
	RegisterMisc0togFieldOscxtalokenShift = 16
	RegisterMisc0togFieldOscxtalokenMask  = 0x10000
)

// GetOscxtaloken This bit enables the detector that signals when the 24MHz crystal oscillator is stable.
func (r *RegisterMisc0togType) GetOscxtaloken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldOscxtalokenMask) != 0
}

// SetOscxtaloken This bit enables the detector that signals when the 24MHz crystal oscillator is stable.
func (r *RegisterMisc0togType) SetOscxtaloken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0togFieldOscxtalokenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldOscxtalokenMask)
	}
}

type RegisterMisc0togFieldClkgate_ctrlEnumType bool

const (
	// RegisterMisc0togFieldClkgatectrlEnumAllow_auto_gate Allow the logic to automatically gate the clock when the XTAL is powered down.
	RegisterMisc0togFieldClkgatectrlEnumAllow_auto_gate RegisterMisc0togFieldClkgate_ctrlEnumType = false

	// RegisterMisc0togFieldClkgatectrlEnumNo_auto_gate Prevent the logic from ever gating off the clock.
	RegisterMisc0togFieldClkgatectrlEnumNo_auto_gate RegisterMisc0togFieldClkgate_ctrlEnumType = true

	RegisterMisc0togFieldClkgatectrlShift = 25
	RegisterMisc0togFieldClkgatectrlMask  = 0x2000000
)

// GetClkgatectrl This bit allows disabling the clock gate (always ungated) for the xtal 24MHz clock that clocks the digital logic in the analog block
func (r *RegisterMisc0togType) GetClkgatectrl() RegisterMisc0togFieldClkgate_ctrlEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldClkgatectrlMask) != 0
}

// SetClkgatectrl This bit allows disabling the clock gate (always ungated) for the xtal 24MHz clock that clocks the digital logic in the analog block
func (r *RegisterMisc0togType) SetClkgatectrl(value RegisterMisc0togFieldClkgate_ctrlEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0togFieldClkgatectrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldClkgatectrlMask)
	}
}

type RegisterMisc0togFieldClkgate_delayEnumType uint8

const (
	// RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_0 0.5ms
	RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_0 RegisterMisc0togFieldClkgate_delayEnumType = 0x0

	// RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_1 1.0ms
	RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_1 RegisterMisc0togFieldClkgate_delayEnumType = 0x1

	// RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_2 2.0ms
	RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_2 RegisterMisc0togFieldClkgate_delayEnumType = 0x2

	// RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_3 3.0ms
	RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_3 RegisterMisc0togFieldClkgate_delayEnumType = 0x3

	// RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_4 4.0ms
	RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_4 RegisterMisc0togFieldClkgate_delayEnumType = 0x4

	// RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_5 5.0ms
	RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_5 RegisterMisc0togFieldClkgate_delayEnumType = 0x5

	// RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_6 6.0ms
	RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_6 RegisterMisc0togFieldClkgate_delayEnumType = 0x6

	// RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_7 7.0ms
	RegisterMisc0togFieldClkgatedelayEnumClkgate_delay_7 RegisterMisc0togFieldClkgate_delayEnumType = 0x7

	RegisterMisc0togFieldClkgatedelayShift = 26
	RegisterMisc0togFieldClkgatedelayMask  = 0x1c000000
)

// GetClkgatedelay This field specifies the delay between powering up the XTAL 24MHz clock and releasing the clock to the digital logic inside the analog block
func (r *RegisterMisc0togType) GetClkgatedelay() RegisterMisc0togFieldClkgate_delayEnumType {
	return RegisterMisc0togFieldClkgate_delayEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldClkgatedelayMask) >> RegisterMisc0togFieldClkgatedelayShift)
}

// SetClkgatedelay This field specifies the delay between powering up the XTAL 24MHz clock and releasing the clock to the digital logic inside the analog block
func (r *RegisterMisc0togType) SetClkgatedelay(value RegisterMisc0togFieldClkgate_delayEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldClkgatedelayMask)|(uint32(value)<<RegisterMisc0togFieldClkgatedelayShift))
}

type RegisterMisc0togFieldRtc_xtal_sourceEnumType bool

const (
	// RegisterMisc0togFieldRtcxtalsourceEnumRtc_xtal_source_0 Internal ring oscillator
	RegisterMisc0togFieldRtcxtalsourceEnumRtc_xtal_source_0 RegisterMisc0togFieldRtc_xtal_sourceEnumType = false

	// RegisterMisc0togFieldRtcxtalsourceEnumRtc_xtal_source_1 RTC_XTAL
	RegisterMisc0togFieldRtcxtalsourceEnumRtc_xtal_source_1 RegisterMisc0togFieldRtc_xtal_sourceEnumType = true

	RegisterMisc0togFieldRtcxtalsourceShift = 29
	RegisterMisc0togFieldRtcxtalsourceMask  = 0x20000000
)

// GetRtcxtalsource This field indicates which chip source is being used for the rtc clock.
func (r *RegisterMisc0togType) GetRtcxtalsource() RegisterMisc0togFieldRtc_xtal_sourceEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldRtcxtalsourceMask) != 0
}

const (
	RegisterMisc0togFieldXtal24mpwdShift = 30
	RegisterMisc0togFieldXtal24mpwdMask  = 0x40000000
)

// GetXtal24mpwd This field powers down the 24M crystal oscillator if set true.
func (r *RegisterMisc0togType) GetXtal24mpwd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldXtal24mpwdMask) != 0
}

// SetXtal24mpwd This field powers down the 24M crystal oscillator if set true.
func (r *RegisterMisc0togType) SetXtal24mpwd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0togFieldXtal24mpwdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldXtal24mpwdMask)
	}
}

type RegisterMisc0togFieldVid_pll_predivEnumType bool

const (
	// RegisterMisc0togFieldVidpllpredivEnumVid_pll_prediv_0 Divide by 1
	RegisterMisc0togFieldVidpllpredivEnumVid_pll_prediv_0 RegisterMisc0togFieldVid_pll_predivEnumType = false

	// RegisterMisc0togFieldVidpllpredivEnumVid_pll_prediv_1 Divide by 2
	RegisterMisc0togFieldVidpllpredivEnumVid_pll_prediv_1 RegisterMisc0togFieldVid_pll_predivEnumType = true

	RegisterMisc0togFieldVidpllpredivShift = 31
	RegisterMisc0togFieldVidpllpredivMask  = 0x80000000
)

// GetVidpllprediv Predivider for the source clock of the PLL's. Not related to oscillator.
func (r *RegisterMisc0togType) GetVidpllprediv() RegisterMisc0togFieldVid_pll_predivEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMisc0togFieldVidpllpredivMask) != 0
}

// SetVidpllprediv Predivider for the source clock of the PLL's. Not related to oscillator.
func (r *RegisterMisc0togType) SetVidpllprediv(value RegisterMisc0togFieldVid_pll_predivEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMisc0togFieldVidpllpredivMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMisc0togFieldVidpllpredivMask)
	}
}

// RegisterLowpwrctrlType XTAL OSC (LP) Control Register
type RegisterLowpwrctrlType uint32

func (r *RegisterLowpwrctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLowpwrctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLowpwrctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLowpwrctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLowpwrctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterLowpwrctrlFieldRc_osc_enEnumType bool

const (
	// RegisterLowpwrctrlFieldRcoscenEnumRc_osc_en_0 Use XTAL OSC to source the 24MHz clock
	RegisterLowpwrctrlFieldRcoscenEnumRc_osc_en_0 RegisterLowpwrctrlFieldRc_osc_enEnumType = false

	// RegisterLowpwrctrlFieldRcoscenEnumRc_osc_en_1 Use RC OSC
	RegisterLowpwrctrlFieldRcoscenEnumRc_osc_en_1 RegisterLowpwrctrlFieldRc_osc_enEnumType = true

	RegisterLowpwrctrlFieldRcoscenShift = 0
	RegisterLowpwrctrlFieldRcoscenMask  = 0x1
)

// GetRcoscen RC Osc. enable control.
func (r *RegisterLowpwrctrlType) GetRcoscen() RegisterLowpwrctrlFieldRc_osc_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlFieldRcoscenMask) != 0
}

// SetRcoscen RC Osc. enable control.
func (r *RegisterLowpwrctrlType) SetRcoscen(value RegisterLowpwrctrlFieldRc_osc_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlFieldRcoscenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlFieldRcoscenMask)
	}
}

type RegisterLowpwrctrlFieldOsc_selEnumType bool

const (
	// RegisterLowpwrctrlFieldOscselEnumOsc_sel_0 XTAL OSC
	RegisterLowpwrctrlFieldOscselEnumOsc_sel_0 RegisterLowpwrctrlFieldOsc_selEnumType = false

	// RegisterLowpwrctrlFieldOscselEnumOsc_sel_1 RC OSC
	RegisterLowpwrctrlFieldOscselEnumOsc_sel_1 RegisterLowpwrctrlFieldOsc_selEnumType = true

	RegisterLowpwrctrlFieldOscselShift = 4
	RegisterLowpwrctrlFieldOscselMask  = 0x10
)

// GetOscsel Select the source for the 24MHz clock.
func (r *RegisterLowpwrctrlType) GetOscsel() RegisterLowpwrctrlFieldOsc_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlFieldOscselMask) != 0
}

// SetOscsel Select the source for the 24MHz clock.
func (r *RegisterLowpwrctrlType) SetOscsel(value RegisterLowpwrctrlFieldOsc_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlFieldOscselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlFieldOscselMask)
	}
}

type RegisterLowpwrctrlFieldLpbg_selEnumType bool

const (
	// RegisterLowpwrctrlFieldLpbgselEnumLpbg_sel_0 Normal power bandgap
	RegisterLowpwrctrlFieldLpbgselEnumLpbg_sel_0 RegisterLowpwrctrlFieldLpbg_selEnumType = false

	// RegisterLowpwrctrlFieldLpbgselEnumLpbg_sel_1 Low power bandgap
	RegisterLowpwrctrlFieldLpbgselEnumLpbg_sel_1 RegisterLowpwrctrlFieldLpbg_selEnumType = true

	RegisterLowpwrctrlFieldLpbgselShift = 5
	RegisterLowpwrctrlFieldLpbgselMask  = 0x20
)

// GetLpbgsel Bandgap select. Not related to oscillator.
func (r *RegisterLowpwrctrlType) GetLpbgsel() RegisterLowpwrctrlFieldLpbg_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlFieldLpbgselMask) != 0
}

// SetLpbgsel Bandgap select. Not related to oscillator.
func (r *RegisterLowpwrctrlType) SetLpbgsel(value RegisterLowpwrctrlFieldLpbg_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlFieldLpbgselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlFieldLpbgselMask)
	}
}

const (
	RegisterLowpwrctrlFieldLpbgtestShift = 6
	RegisterLowpwrctrlFieldLpbgtestMask  = 0x40
)

// GetLpbgtest Low power bandgap test bit. Not related to oscillator.
func (r *RegisterLowpwrctrlType) GetLpbgtest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlFieldLpbgtestMask) != 0
}

// SetLpbgtest Low power bandgap test bit. Not related to oscillator.
func (r *RegisterLowpwrctrlType) SetLpbgtest(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlFieldLpbgtestMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlFieldLpbgtestMask)
	}
}

const (
	RegisterLowpwrctrlFieldReftopibiasoffShift = 7
	RegisterLowpwrctrlFieldReftopibiasoffMask  = 0x80
)

// GetReftopibiasoff Low power reftop ibias disable. Not related to oscillator.
func (r *RegisterLowpwrctrlType) GetReftopibiasoff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlFieldReftopibiasoffMask) != 0
}

// SetReftopibiasoff Low power reftop ibias disable. Not related to oscillator.
func (r *RegisterLowpwrctrlType) SetReftopibiasoff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlFieldReftopibiasoffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlFieldReftopibiasoffMask)
	}
}

const (
	RegisterLowpwrctrlFieldL1pwrgateShift = 8
	RegisterLowpwrctrlFieldL1pwrgateMask  = 0x100
)

// GetL1pwrgate L1 power gate control. Used as software override. Not related to oscillator.
func (r *RegisterLowpwrctrlType) GetL1pwrgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlFieldL1pwrgateMask) != 0
}

// SetL1pwrgate L1 power gate control. Used as software override. Not related to oscillator.
func (r *RegisterLowpwrctrlType) SetL1pwrgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlFieldL1pwrgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlFieldL1pwrgateMask)
	}
}

const (
	RegisterLowpwrctrlFieldL2pwrgateShift = 9
	RegisterLowpwrctrlFieldL2pwrgateMask  = 0x200
)

// GetL2pwrgate L2 power gate control. Used as software override. Not related to oscillator.
func (r *RegisterLowpwrctrlType) GetL2pwrgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlFieldL2pwrgateMask) != 0
}

// SetL2pwrgate L2 power gate control. Used as software override. Not related to oscillator.
func (r *RegisterLowpwrctrlType) SetL2pwrgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlFieldL2pwrgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlFieldL2pwrgateMask)
	}
}

const (
	RegisterLowpwrctrlFieldCpupwrgateShift = 10
	RegisterLowpwrctrlFieldCpupwrgateMask  = 0x400
)

// GetCpupwrgate CPU power gate control. Used as software override. Test purpose only Not related to oscillator.
func (r *RegisterLowpwrctrlType) GetCpupwrgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlFieldCpupwrgateMask) != 0
}

// SetCpupwrgate CPU power gate control. Used as software override. Test purpose only Not related to oscillator.
func (r *RegisterLowpwrctrlType) SetCpupwrgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlFieldCpupwrgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlFieldCpupwrgateMask)
	}
}

const (
	RegisterLowpwrctrlFieldDisplaypwrgateShift = 11
	RegisterLowpwrctrlFieldDisplaypwrgateMask  = 0x800
)

// GetDisplaypwrgate Display logic power gate control. Used as software override. Not related to oscillator.
func (r *RegisterLowpwrctrlType) GetDisplaypwrgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlFieldDisplaypwrgateMask) != 0
}

// SetDisplaypwrgate Display logic power gate control. Used as software override. Not related to oscillator.
func (r *RegisterLowpwrctrlType) SetDisplaypwrgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlFieldDisplaypwrgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlFieldDisplaypwrgateMask)
	}
}

const (
	RegisterLowpwrctrlFieldRcosccgoverrideShift = 13
	RegisterLowpwrctrlFieldRcosccgoverrideMask  = 0x2000
)

// GetRcosccgoverride For debug purposes only
func (r *RegisterLowpwrctrlType) GetRcosccgoverride() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlFieldRcosccgoverrideMask) != 0
}

// SetRcosccgoverride For debug purposes only
func (r *RegisterLowpwrctrlType) SetRcosccgoverride(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlFieldRcosccgoverrideMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlFieldRcosccgoverrideMask)
	}
}

type RegisterLowpwrctrlFieldXtalosc_pwrup_delayEnumType uint8

const (
	// RegisterLowpwrctrlFieldXtaloscpwrupdelayEnumXtalosc_pwrup_delay_0 0.25ms
	RegisterLowpwrctrlFieldXtaloscpwrupdelayEnumXtalosc_pwrup_delay_0 RegisterLowpwrctrlFieldXtalosc_pwrup_delayEnumType = 0x0

	// RegisterLowpwrctrlFieldXtaloscpwrupdelayEnumXtalosc_pwrup_delay_1 0.5ms
	RegisterLowpwrctrlFieldXtaloscpwrupdelayEnumXtalosc_pwrup_delay_1 RegisterLowpwrctrlFieldXtalosc_pwrup_delayEnumType = 0x1

	// RegisterLowpwrctrlFieldXtaloscpwrupdelayEnumXtalosc_pwrup_delay_2 1ms
	RegisterLowpwrctrlFieldXtaloscpwrupdelayEnumXtalosc_pwrup_delay_2 RegisterLowpwrctrlFieldXtalosc_pwrup_delayEnumType = 0x2

	// RegisterLowpwrctrlFieldXtaloscpwrupdelayEnumXtalosc_pwrup_delay_3 2ms
	RegisterLowpwrctrlFieldXtaloscpwrupdelayEnumXtalosc_pwrup_delay_3 RegisterLowpwrctrlFieldXtalosc_pwrup_delayEnumType = 0x3

	RegisterLowpwrctrlFieldXtaloscpwrupdelayShift = 14
	RegisterLowpwrctrlFieldXtaloscpwrupdelayMask  = 0xc000
)

// GetXtaloscpwrupdelay Specifies the time delay between when the 24MHz xtal is powered up until it is stable and ready to use
func (r *RegisterLowpwrctrlType) GetXtaloscpwrupdelay() RegisterLowpwrctrlFieldXtalosc_pwrup_delayEnumType {
	return RegisterLowpwrctrlFieldXtalosc_pwrup_delayEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlFieldXtaloscpwrupdelayMask) >> RegisterLowpwrctrlFieldXtaloscpwrupdelayShift)
}

// SetXtaloscpwrupdelay Specifies the time delay between when the 24MHz xtal is powered up until it is stable and ready to use
func (r *RegisterLowpwrctrlType) SetXtaloscpwrupdelay(value RegisterLowpwrctrlFieldXtalosc_pwrup_delayEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlFieldXtaloscpwrupdelayMask)|(uint32(value)<<RegisterLowpwrctrlFieldXtaloscpwrupdelayShift))
}

type RegisterLowpwrctrlFieldXtalosc_pwrup_statEnumType bool

const (
	// RegisterLowpwrctrlFieldXtaloscpwrupstatEnumXtalosc_pwrup_stat_0 Not stable
	RegisterLowpwrctrlFieldXtaloscpwrupstatEnumXtalosc_pwrup_stat_0 RegisterLowpwrctrlFieldXtalosc_pwrup_statEnumType = false

	// RegisterLowpwrctrlFieldXtaloscpwrupstatEnumXtalosc_pwrup_stat_1 Stable and ready to use
	RegisterLowpwrctrlFieldXtaloscpwrupstatEnumXtalosc_pwrup_stat_1 RegisterLowpwrctrlFieldXtalosc_pwrup_statEnumType = true

	RegisterLowpwrctrlFieldXtaloscpwrupstatShift = 16
	RegisterLowpwrctrlFieldXtaloscpwrupstatMask  = 0x10000
)

// GetXtaloscpwrupstat Status of the 24MHz xtal oscillator.
func (r *RegisterLowpwrctrlType) GetXtaloscpwrupstat() RegisterLowpwrctrlFieldXtalosc_pwrup_statEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlFieldXtaloscpwrupstatMask) != 0
}

const (
	RegisterLowpwrctrlFieldMixpwrgateShift = 17
	RegisterLowpwrctrlFieldMixpwrgateMask  = 0x20000
)

// GetMixpwrgate Display power gate control. Used as software mask. Set to zero to force ungated.
func (r *RegisterLowpwrctrlType) GetMixpwrgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlFieldMixpwrgateMask) != 0
}

// SetMixpwrgate Display power gate control. Used as software mask. Set to zero to force ungated.
func (r *RegisterLowpwrctrlType) SetMixpwrgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlFieldMixpwrgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlFieldMixpwrgateMask)
	}
}

const (
	RegisterLowpwrctrlFieldGpupwrgateShift = 18
	RegisterLowpwrctrlFieldGpupwrgateMask  = 0x40000
)

// GetGpupwrgate GPU power gate control. Used as software mask. Set to zero to force ungated.
func (r *RegisterLowpwrctrlType) GetGpupwrgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlFieldGpupwrgateMask) != 0
}

// SetGpupwrgate GPU power gate control. Used as software mask. Set to zero to force ungated.
func (r *RegisterLowpwrctrlType) SetGpupwrgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlFieldGpupwrgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlFieldGpupwrgateMask)
	}
}

// RegisterLowpwrctrlsetType XTAL OSC (LP) Control Register
type RegisterLowpwrctrlsetType uint32

func (r *RegisterLowpwrctrlsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLowpwrctrlsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLowpwrctrlsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLowpwrctrlsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLowpwrctrlsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterLowpwrctrlsetFieldRc_osc_enEnumType bool

const (
	// RegisterLowpwrctrlsetFieldRcoscenEnumRc_osc_en_0 Use XTAL OSC to source the 24MHz clock
	RegisterLowpwrctrlsetFieldRcoscenEnumRc_osc_en_0 RegisterLowpwrctrlsetFieldRc_osc_enEnumType = false

	// RegisterLowpwrctrlsetFieldRcoscenEnumRc_osc_en_1 Use RC OSC
	RegisterLowpwrctrlsetFieldRcoscenEnumRc_osc_en_1 RegisterLowpwrctrlsetFieldRc_osc_enEnumType = true

	RegisterLowpwrctrlsetFieldRcoscenShift = 0
	RegisterLowpwrctrlsetFieldRcoscenMask  = 0x1
)

// GetRcoscen RC Osc. enable control.
func (r *RegisterLowpwrctrlsetType) GetRcoscen() RegisterLowpwrctrlsetFieldRc_osc_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlsetFieldRcoscenMask) != 0
}

// SetRcoscen RC Osc. enable control.
func (r *RegisterLowpwrctrlsetType) SetRcoscen(value RegisterLowpwrctrlsetFieldRc_osc_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlsetFieldRcoscenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlsetFieldRcoscenMask)
	}
}

type RegisterLowpwrctrlsetFieldOsc_selEnumType bool

const (
	// RegisterLowpwrctrlsetFieldOscselEnumOsc_sel_0 XTAL OSC
	RegisterLowpwrctrlsetFieldOscselEnumOsc_sel_0 RegisterLowpwrctrlsetFieldOsc_selEnumType = false

	// RegisterLowpwrctrlsetFieldOscselEnumOsc_sel_1 RC OSC
	RegisterLowpwrctrlsetFieldOscselEnumOsc_sel_1 RegisterLowpwrctrlsetFieldOsc_selEnumType = true

	RegisterLowpwrctrlsetFieldOscselShift = 4
	RegisterLowpwrctrlsetFieldOscselMask  = 0x10
)

// GetOscsel Select the source for the 24MHz clock.
func (r *RegisterLowpwrctrlsetType) GetOscsel() RegisterLowpwrctrlsetFieldOsc_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlsetFieldOscselMask) != 0
}

// SetOscsel Select the source for the 24MHz clock.
func (r *RegisterLowpwrctrlsetType) SetOscsel(value RegisterLowpwrctrlsetFieldOsc_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlsetFieldOscselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlsetFieldOscselMask)
	}
}

type RegisterLowpwrctrlsetFieldLpbg_selEnumType bool

const (
	// RegisterLowpwrctrlsetFieldLpbgselEnumLpbg_sel_0 Normal power bandgap
	RegisterLowpwrctrlsetFieldLpbgselEnumLpbg_sel_0 RegisterLowpwrctrlsetFieldLpbg_selEnumType = false

	// RegisterLowpwrctrlsetFieldLpbgselEnumLpbg_sel_1 Low power bandgap
	RegisterLowpwrctrlsetFieldLpbgselEnumLpbg_sel_1 RegisterLowpwrctrlsetFieldLpbg_selEnumType = true

	RegisterLowpwrctrlsetFieldLpbgselShift = 5
	RegisterLowpwrctrlsetFieldLpbgselMask  = 0x20
)

// GetLpbgsel Bandgap select. Not related to oscillator.
func (r *RegisterLowpwrctrlsetType) GetLpbgsel() RegisterLowpwrctrlsetFieldLpbg_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlsetFieldLpbgselMask) != 0
}

// SetLpbgsel Bandgap select. Not related to oscillator.
func (r *RegisterLowpwrctrlsetType) SetLpbgsel(value RegisterLowpwrctrlsetFieldLpbg_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlsetFieldLpbgselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlsetFieldLpbgselMask)
	}
}

const (
	RegisterLowpwrctrlsetFieldLpbgtestShift = 6
	RegisterLowpwrctrlsetFieldLpbgtestMask  = 0x40
)

// GetLpbgtest Low power bandgap test bit. Not related to oscillator.
func (r *RegisterLowpwrctrlsetType) GetLpbgtest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlsetFieldLpbgtestMask) != 0
}

// SetLpbgtest Low power bandgap test bit. Not related to oscillator.
func (r *RegisterLowpwrctrlsetType) SetLpbgtest(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlsetFieldLpbgtestMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlsetFieldLpbgtestMask)
	}
}

const (
	RegisterLowpwrctrlsetFieldReftopibiasoffShift = 7
	RegisterLowpwrctrlsetFieldReftopibiasoffMask  = 0x80
)

// GetReftopibiasoff Low power reftop ibias disable. Not related to oscillator.
func (r *RegisterLowpwrctrlsetType) GetReftopibiasoff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlsetFieldReftopibiasoffMask) != 0
}

// SetReftopibiasoff Low power reftop ibias disable. Not related to oscillator.
func (r *RegisterLowpwrctrlsetType) SetReftopibiasoff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlsetFieldReftopibiasoffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlsetFieldReftopibiasoffMask)
	}
}

const (
	RegisterLowpwrctrlsetFieldL1pwrgateShift = 8
	RegisterLowpwrctrlsetFieldL1pwrgateMask  = 0x100
)

// GetL1pwrgate L1 power gate control. Used as software override. Not related to oscillator.
func (r *RegisterLowpwrctrlsetType) GetL1pwrgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlsetFieldL1pwrgateMask) != 0
}

// SetL1pwrgate L1 power gate control. Used as software override. Not related to oscillator.
func (r *RegisterLowpwrctrlsetType) SetL1pwrgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlsetFieldL1pwrgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlsetFieldL1pwrgateMask)
	}
}

const (
	RegisterLowpwrctrlsetFieldL2pwrgateShift = 9
	RegisterLowpwrctrlsetFieldL2pwrgateMask  = 0x200
)

// GetL2pwrgate L2 power gate control. Used as software override. Not related to oscillator.
func (r *RegisterLowpwrctrlsetType) GetL2pwrgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlsetFieldL2pwrgateMask) != 0
}

// SetL2pwrgate L2 power gate control. Used as software override. Not related to oscillator.
func (r *RegisterLowpwrctrlsetType) SetL2pwrgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlsetFieldL2pwrgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlsetFieldL2pwrgateMask)
	}
}

const (
	RegisterLowpwrctrlsetFieldCpupwrgateShift = 10
	RegisterLowpwrctrlsetFieldCpupwrgateMask  = 0x400
)

// GetCpupwrgate CPU power gate control. Used as software override. Test purpose only Not related to oscillator.
func (r *RegisterLowpwrctrlsetType) GetCpupwrgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlsetFieldCpupwrgateMask) != 0
}

// SetCpupwrgate CPU power gate control. Used as software override. Test purpose only Not related to oscillator.
func (r *RegisterLowpwrctrlsetType) SetCpupwrgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlsetFieldCpupwrgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlsetFieldCpupwrgateMask)
	}
}

const (
	RegisterLowpwrctrlsetFieldDisplaypwrgateShift = 11
	RegisterLowpwrctrlsetFieldDisplaypwrgateMask  = 0x800
)

// GetDisplaypwrgate Display logic power gate control. Used as software override. Not related to oscillator.
func (r *RegisterLowpwrctrlsetType) GetDisplaypwrgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlsetFieldDisplaypwrgateMask) != 0
}

// SetDisplaypwrgate Display logic power gate control. Used as software override. Not related to oscillator.
func (r *RegisterLowpwrctrlsetType) SetDisplaypwrgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlsetFieldDisplaypwrgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlsetFieldDisplaypwrgateMask)
	}
}

const (
	RegisterLowpwrctrlsetFieldRcosccgoverrideShift = 13
	RegisterLowpwrctrlsetFieldRcosccgoverrideMask  = 0x2000
)

// GetRcosccgoverride For debug purposes only
func (r *RegisterLowpwrctrlsetType) GetRcosccgoverride() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlsetFieldRcosccgoverrideMask) != 0
}

// SetRcosccgoverride For debug purposes only
func (r *RegisterLowpwrctrlsetType) SetRcosccgoverride(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlsetFieldRcosccgoverrideMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlsetFieldRcosccgoverrideMask)
	}
}

type RegisterLowpwrctrlsetFieldXtalosc_pwrup_delayEnumType uint8

const (
	// RegisterLowpwrctrlsetFieldXtaloscpwrupdelayEnumXtalosc_pwrup_delay_0 0.25ms
	RegisterLowpwrctrlsetFieldXtaloscpwrupdelayEnumXtalosc_pwrup_delay_0 RegisterLowpwrctrlsetFieldXtalosc_pwrup_delayEnumType = 0x0

	// RegisterLowpwrctrlsetFieldXtaloscpwrupdelayEnumXtalosc_pwrup_delay_1 0.5ms
	RegisterLowpwrctrlsetFieldXtaloscpwrupdelayEnumXtalosc_pwrup_delay_1 RegisterLowpwrctrlsetFieldXtalosc_pwrup_delayEnumType = 0x1

	// RegisterLowpwrctrlsetFieldXtaloscpwrupdelayEnumXtalosc_pwrup_delay_2 1ms
	RegisterLowpwrctrlsetFieldXtaloscpwrupdelayEnumXtalosc_pwrup_delay_2 RegisterLowpwrctrlsetFieldXtalosc_pwrup_delayEnumType = 0x2

	// RegisterLowpwrctrlsetFieldXtaloscpwrupdelayEnumXtalosc_pwrup_delay_3 2ms
	RegisterLowpwrctrlsetFieldXtaloscpwrupdelayEnumXtalosc_pwrup_delay_3 RegisterLowpwrctrlsetFieldXtalosc_pwrup_delayEnumType = 0x3

	RegisterLowpwrctrlsetFieldXtaloscpwrupdelayShift = 14
	RegisterLowpwrctrlsetFieldXtaloscpwrupdelayMask  = 0xc000
)

// GetXtaloscpwrupdelay Specifies the time delay between when the 24MHz xtal is powered up until it is stable and ready to use
func (r *RegisterLowpwrctrlsetType) GetXtaloscpwrupdelay() RegisterLowpwrctrlsetFieldXtalosc_pwrup_delayEnumType {
	return RegisterLowpwrctrlsetFieldXtalosc_pwrup_delayEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlsetFieldXtaloscpwrupdelayMask) >> RegisterLowpwrctrlsetFieldXtaloscpwrupdelayShift)
}

// SetXtaloscpwrupdelay Specifies the time delay between when the 24MHz xtal is powered up until it is stable and ready to use
func (r *RegisterLowpwrctrlsetType) SetXtaloscpwrupdelay(value RegisterLowpwrctrlsetFieldXtalosc_pwrup_delayEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlsetFieldXtaloscpwrupdelayMask)|(uint32(value)<<RegisterLowpwrctrlsetFieldXtaloscpwrupdelayShift))
}

type RegisterLowpwrctrlsetFieldXtalosc_pwrup_statEnumType bool

const (
	// RegisterLowpwrctrlsetFieldXtaloscpwrupstatEnumXtalosc_pwrup_stat_0 Not stable
	RegisterLowpwrctrlsetFieldXtaloscpwrupstatEnumXtalosc_pwrup_stat_0 RegisterLowpwrctrlsetFieldXtalosc_pwrup_statEnumType = false

	// RegisterLowpwrctrlsetFieldXtaloscpwrupstatEnumXtalosc_pwrup_stat_1 Stable and ready to use
	RegisterLowpwrctrlsetFieldXtaloscpwrupstatEnumXtalosc_pwrup_stat_1 RegisterLowpwrctrlsetFieldXtalosc_pwrup_statEnumType = true

	RegisterLowpwrctrlsetFieldXtaloscpwrupstatShift = 16
	RegisterLowpwrctrlsetFieldXtaloscpwrupstatMask  = 0x10000
)

// GetXtaloscpwrupstat Status of the 24MHz xtal oscillator.
func (r *RegisterLowpwrctrlsetType) GetXtaloscpwrupstat() RegisterLowpwrctrlsetFieldXtalosc_pwrup_statEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlsetFieldXtaloscpwrupstatMask) != 0
}

const (
	RegisterLowpwrctrlsetFieldMixpwrgateShift = 17
	RegisterLowpwrctrlsetFieldMixpwrgateMask  = 0x20000
)

// GetMixpwrgate Display power gate control. Used as software mask. Set to zero to force ungated.
func (r *RegisterLowpwrctrlsetType) GetMixpwrgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlsetFieldMixpwrgateMask) != 0
}

// SetMixpwrgate Display power gate control. Used as software mask. Set to zero to force ungated.
func (r *RegisterLowpwrctrlsetType) SetMixpwrgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlsetFieldMixpwrgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlsetFieldMixpwrgateMask)
	}
}

const (
	RegisterLowpwrctrlsetFieldGpupwrgateShift = 18
	RegisterLowpwrctrlsetFieldGpupwrgateMask  = 0x40000
)

// GetGpupwrgate GPU power gate control. Used as software mask. Set to zero to force ungated.
func (r *RegisterLowpwrctrlsetType) GetGpupwrgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlsetFieldGpupwrgateMask) != 0
}

// SetGpupwrgate GPU power gate control. Used as software mask. Set to zero to force ungated.
func (r *RegisterLowpwrctrlsetType) SetGpupwrgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlsetFieldGpupwrgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlsetFieldGpupwrgateMask)
	}
}

// RegisterLowpwrctrlclrType XTAL OSC (LP) Control Register
type RegisterLowpwrctrlclrType uint32

func (r *RegisterLowpwrctrlclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLowpwrctrlclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLowpwrctrlclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLowpwrctrlclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLowpwrctrlclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterLowpwrctrlclrFieldRc_osc_enEnumType bool

const (
	// RegisterLowpwrctrlclrFieldRcoscenEnumRc_osc_en_0 Use XTAL OSC to source the 24MHz clock
	RegisterLowpwrctrlclrFieldRcoscenEnumRc_osc_en_0 RegisterLowpwrctrlclrFieldRc_osc_enEnumType = false

	// RegisterLowpwrctrlclrFieldRcoscenEnumRc_osc_en_1 Use RC OSC
	RegisterLowpwrctrlclrFieldRcoscenEnumRc_osc_en_1 RegisterLowpwrctrlclrFieldRc_osc_enEnumType = true

	RegisterLowpwrctrlclrFieldRcoscenShift = 0
	RegisterLowpwrctrlclrFieldRcoscenMask  = 0x1
)

// GetRcoscen RC Osc. enable control.
func (r *RegisterLowpwrctrlclrType) GetRcoscen() RegisterLowpwrctrlclrFieldRc_osc_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlclrFieldRcoscenMask) != 0
}

// SetRcoscen RC Osc. enable control.
func (r *RegisterLowpwrctrlclrType) SetRcoscen(value RegisterLowpwrctrlclrFieldRc_osc_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlclrFieldRcoscenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlclrFieldRcoscenMask)
	}
}

type RegisterLowpwrctrlclrFieldOsc_selEnumType bool

const (
	// RegisterLowpwrctrlclrFieldOscselEnumOsc_sel_0 XTAL OSC
	RegisterLowpwrctrlclrFieldOscselEnumOsc_sel_0 RegisterLowpwrctrlclrFieldOsc_selEnumType = false

	// RegisterLowpwrctrlclrFieldOscselEnumOsc_sel_1 RC OSC
	RegisterLowpwrctrlclrFieldOscselEnumOsc_sel_1 RegisterLowpwrctrlclrFieldOsc_selEnumType = true

	RegisterLowpwrctrlclrFieldOscselShift = 4
	RegisterLowpwrctrlclrFieldOscselMask  = 0x10
)

// GetOscsel Select the source for the 24MHz clock.
func (r *RegisterLowpwrctrlclrType) GetOscsel() RegisterLowpwrctrlclrFieldOsc_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlclrFieldOscselMask) != 0
}

// SetOscsel Select the source for the 24MHz clock.
func (r *RegisterLowpwrctrlclrType) SetOscsel(value RegisterLowpwrctrlclrFieldOsc_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlclrFieldOscselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlclrFieldOscselMask)
	}
}

type RegisterLowpwrctrlclrFieldLpbg_selEnumType bool

const (
	// RegisterLowpwrctrlclrFieldLpbgselEnumLpbg_sel_0 Normal power bandgap
	RegisterLowpwrctrlclrFieldLpbgselEnumLpbg_sel_0 RegisterLowpwrctrlclrFieldLpbg_selEnumType = false

	// RegisterLowpwrctrlclrFieldLpbgselEnumLpbg_sel_1 Low power bandgap
	RegisterLowpwrctrlclrFieldLpbgselEnumLpbg_sel_1 RegisterLowpwrctrlclrFieldLpbg_selEnumType = true

	RegisterLowpwrctrlclrFieldLpbgselShift = 5
	RegisterLowpwrctrlclrFieldLpbgselMask  = 0x20
)

// GetLpbgsel Bandgap select. Not related to oscillator.
func (r *RegisterLowpwrctrlclrType) GetLpbgsel() RegisterLowpwrctrlclrFieldLpbg_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlclrFieldLpbgselMask) != 0
}

// SetLpbgsel Bandgap select. Not related to oscillator.
func (r *RegisterLowpwrctrlclrType) SetLpbgsel(value RegisterLowpwrctrlclrFieldLpbg_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlclrFieldLpbgselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlclrFieldLpbgselMask)
	}
}

const (
	RegisterLowpwrctrlclrFieldLpbgtestShift = 6
	RegisterLowpwrctrlclrFieldLpbgtestMask  = 0x40
)

// GetLpbgtest Low power bandgap test bit. Not related to oscillator.
func (r *RegisterLowpwrctrlclrType) GetLpbgtest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlclrFieldLpbgtestMask) != 0
}

// SetLpbgtest Low power bandgap test bit. Not related to oscillator.
func (r *RegisterLowpwrctrlclrType) SetLpbgtest(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlclrFieldLpbgtestMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlclrFieldLpbgtestMask)
	}
}

const (
	RegisterLowpwrctrlclrFieldReftopibiasoffShift = 7
	RegisterLowpwrctrlclrFieldReftopibiasoffMask  = 0x80
)

// GetReftopibiasoff Low power reftop ibias disable. Not related to oscillator.
func (r *RegisterLowpwrctrlclrType) GetReftopibiasoff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlclrFieldReftopibiasoffMask) != 0
}

// SetReftopibiasoff Low power reftop ibias disable. Not related to oscillator.
func (r *RegisterLowpwrctrlclrType) SetReftopibiasoff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlclrFieldReftopibiasoffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlclrFieldReftopibiasoffMask)
	}
}

const (
	RegisterLowpwrctrlclrFieldL1pwrgateShift = 8
	RegisterLowpwrctrlclrFieldL1pwrgateMask  = 0x100
)

// GetL1pwrgate L1 power gate control. Used as software override. Not related to oscillator.
func (r *RegisterLowpwrctrlclrType) GetL1pwrgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlclrFieldL1pwrgateMask) != 0
}

// SetL1pwrgate L1 power gate control. Used as software override. Not related to oscillator.
func (r *RegisterLowpwrctrlclrType) SetL1pwrgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlclrFieldL1pwrgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlclrFieldL1pwrgateMask)
	}
}

const (
	RegisterLowpwrctrlclrFieldL2pwrgateShift = 9
	RegisterLowpwrctrlclrFieldL2pwrgateMask  = 0x200
)

// GetL2pwrgate L2 power gate control. Used as software override. Not related to oscillator.
func (r *RegisterLowpwrctrlclrType) GetL2pwrgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlclrFieldL2pwrgateMask) != 0
}

// SetL2pwrgate L2 power gate control. Used as software override. Not related to oscillator.
func (r *RegisterLowpwrctrlclrType) SetL2pwrgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlclrFieldL2pwrgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlclrFieldL2pwrgateMask)
	}
}

const (
	RegisterLowpwrctrlclrFieldCpupwrgateShift = 10
	RegisterLowpwrctrlclrFieldCpupwrgateMask  = 0x400
)

// GetCpupwrgate CPU power gate control. Used as software override. Test purpose only Not related to oscillator.
func (r *RegisterLowpwrctrlclrType) GetCpupwrgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlclrFieldCpupwrgateMask) != 0
}

// SetCpupwrgate CPU power gate control. Used as software override. Test purpose only Not related to oscillator.
func (r *RegisterLowpwrctrlclrType) SetCpupwrgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlclrFieldCpupwrgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlclrFieldCpupwrgateMask)
	}
}

const (
	RegisterLowpwrctrlclrFieldDisplaypwrgateShift = 11
	RegisterLowpwrctrlclrFieldDisplaypwrgateMask  = 0x800
)

// GetDisplaypwrgate Display logic power gate control. Used as software override. Not related to oscillator.
func (r *RegisterLowpwrctrlclrType) GetDisplaypwrgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlclrFieldDisplaypwrgateMask) != 0
}

// SetDisplaypwrgate Display logic power gate control. Used as software override. Not related to oscillator.
func (r *RegisterLowpwrctrlclrType) SetDisplaypwrgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlclrFieldDisplaypwrgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlclrFieldDisplaypwrgateMask)
	}
}

const (
	RegisterLowpwrctrlclrFieldRcosccgoverrideShift = 13
	RegisterLowpwrctrlclrFieldRcosccgoverrideMask  = 0x2000
)

// GetRcosccgoverride For debug purposes only
func (r *RegisterLowpwrctrlclrType) GetRcosccgoverride() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlclrFieldRcosccgoverrideMask) != 0
}

// SetRcosccgoverride For debug purposes only
func (r *RegisterLowpwrctrlclrType) SetRcosccgoverride(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlclrFieldRcosccgoverrideMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlclrFieldRcosccgoverrideMask)
	}
}

type RegisterLowpwrctrlclrFieldXtalosc_pwrup_delayEnumType uint8

const (
	// RegisterLowpwrctrlclrFieldXtaloscpwrupdelayEnumXtalosc_pwrup_delay_0 0.25ms
	RegisterLowpwrctrlclrFieldXtaloscpwrupdelayEnumXtalosc_pwrup_delay_0 RegisterLowpwrctrlclrFieldXtalosc_pwrup_delayEnumType = 0x0

	// RegisterLowpwrctrlclrFieldXtaloscpwrupdelayEnumXtalosc_pwrup_delay_1 0.5ms
	RegisterLowpwrctrlclrFieldXtaloscpwrupdelayEnumXtalosc_pwrup_delay_1 RegisterLowpwrctrlclrFieldXtalosc_pwrup_delayEnumType = 0x1

	// RegisterLowpwrctrlclrFieldXtaloscpwrupdelayEnumXtalosc_pwrup_delay_2 1ms
	RegisterLowpwrctrlclrFieldXtaloscpwrupdelayEnumXtalosc_pwrup_delay_2 RegisterLowpwrctrlclrFieldXtalosc_pwrup_delayEnumType = 0x2

	// RegisterLowpwrctrlclrFieldXtaloscpwrupdelayEnumXtalosc_pwrup_delay_3 2ms
	RegisterLowpwrctrlclrFieldXtaloscpwrupdelayEnumXtalosc_pwrup_delay_3 RegisterLowpwrctrlclrFieldXtalosc_pwrup_delayEnumType = 0x3

	RegisterLowpwrctrlclrFieldXtaloscpwrupdelayShift = 14
	RegisterLowpwrctrlclrFieldXtaloscpwrupdelayMask  = 0xc000
)

// GetXtaloscpwrupdelay Specifies the time delay between when the 24MHz xtal is powered up until it is stable and ready to use
func (r *RegisterLowpwrctrlclrType) GetXtaloscpwrupdelay() RegisterLowpwrctrlclrFieldXtalosc_pwrup_delayEnumType {
	return RegisterLowpwrctrlclrFieldXtalosc_pwrup_delayEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlclrFieldXtaloscpwrupdelayMask) >> RegisterLowpwrctrlclrFieldXtaloscpwrupdelayShift)
}

// SetXtaloscpwrupdelay Specifies the time delay between when the 24MHz xtal is powered up until it is stable and ready to use
func (r *RegisterLowpwrctrlclrType) SetXtaloscpwrupdelay(value RegisterLowpwrctrlclrFieldXtalosc_pwrup_delayEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlclrFieldXtaloscpwrupdelayMask)|(uint32(value)<<RegisterLowpwrctrlclrFieldXtaloscpwrupdelayShift))
}

type RegisterLowpwrctrlclrFieldXtalosc_pwrup_statEnumType bool

const (
	// RegisterLowpwrctrlclrFieldXtaloscpwrupstatEnumXtalosc_pwrup_stat_0 Not stable
	RegisterLowpwrctrlclrFieldXtaloscpwrupstatEnumXtalosc_pwrup_stat_0 RegisterLowpwrctrlclrFieldXtalosc_pwrup_statEnumType = false

	// RegisterLowpwrctrlclrFieldXtaloscpwrupstatEnumXtalosc_pwrup_stat_1 Stable and ready to use
	RegisterLowpwrctrlclrFieldXtaloscpwrupstatEnumXtalosc_pwrup_stat_1 RegisterLowpwrctrlclrFieldXtalosc_pwrup_statEnumType = true

	RegisterLowpwrctrlclrFieldXtaloscpwrupstatShift = 16
	RegisterLowpwrctrlclrFieldXtaloscpwrupstatMask  = 0x10000
)

// GetXtaloscpwrupstat Status of the 24MHz xtal oscillator.
func (r *RegisterLowpwrctrlclrType) GetXtaloscpwrupstat() RegisterLowpwrctrlclrFieldXtalosc_pwrup_statEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlclrFieldXtaloscpwrupstatMask) != 0
}

const (
	RegisterLowpwrctrlclrFieldMixpwrgateShift = 17
	RegisterLowpwrctrlclrFieldMixpwrgateMask  = 0x20000
)

// GetMixpwrgate Display power gate control. Used as software mask. Set to zero to force ungated.
func (r *RegisterLowpwrctrlclrType) GetMixpwrgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlclrFieldMixpwrgateMask) != 0
}

// SetMixpwrgate Display power gate control. Used as software mask. Set to zero to force ungated.
func (r *RegisterLowpwrctrlclrType) SetMixpwrgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlclrFieldMixpwrgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlclrFieldMixpwrgateMask)
	}
}

const (
	RegisterLowpwrctrlclrFieldGpupwrgateShift = 18
	RegisterLowpwrctrlclrFieldGpupwrgateMask  = 0x40000
)

// GetGpupwrgate GPU power gate control. Used as software mask. Set to zero to force ungated.
func (r *RegisterLowpwrctrlclrType) GetGpupwrgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrlclrFieldGpupwrgateMask) != 0
}

// SetGpupwrgate GPU power gate control. Used as software mask. Set to zero to force ungated.
func (r *RegisterLowpwrctrlclrType) SetGpupwrgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrlclrFieldGpupwrgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrlclrFieldGpupwrgateMask)
	}
}

// RegisterLowpwrctrltogType XTAL OSC (LP) Control Register
type RegisterLowpwrctrltogType uint32

func (r *RegisterLowpwrctrltogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLowpwrctrltogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLowpwrctrltogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLowpwrctrltogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLowpwrctrltogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterLowpwrctrltogFieldRc_osc_enEnumType bool

const (
	// RegisterLowpwrctrltogFieldRcoscenEnumRc_osc_en_0 Use XTAL OSC to source the 24MHz clock
	RegisterLowpwrctrltogFieldRcoscenEnumRc_osc_en_0 RegisterLowpwrctrltogFieldRc_osc_enEnumType = false

	// RegisterLowpwrctrltogFieldRcoscenEnumRc_osc_en_1 Use RC OSC
	RegisterLowpwrctrltogFieldRcoscenEnumRc_osc_en_1 RegisterLowpwrctrltogFieldRc_osc_enEnumType = true

	RegisterLowpwrctrltogFieldRcoscenShift = 0
	RegisterLowpwrctrltogFieldRcoscenMask  = 0x1
)

// GetRcoscen RC Osc. enable control.
func (r *RegisterLowpwrctrltogType) GetRcoscen() RegisterLowpwrctrltogFieldRc_osc_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrltogFieldRcoscenMask) != 0
}

// SetRcoscen RC Osc. enable control.
func (r *RegisterLowpwrctrltogType) SetRcoscen(value RegisterLowpwrctrltogFieldRc_osc_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrltogFieldRcoscenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrltogFieldRcoscenMask)
	}
}

type RegisterLowpwrctrltogFieldOsc_selEnumType bool

const (
	// RegisterLowpwrctrltogFieldOscselEnumOsc_sel_0 XTAL OSC
	RegisterLowpwrctrltogFieldOscselEnumOsc_sel_0 RegisterLowpwrctrltogFieldOsc_selEnumType = false

	// RegisterLowpwrctrltogFieldOscselEnumOsc_sel_1 RC OSC
	RegisterLowpwrctrltogFieldOscselEnumOsc_sel_1 RegisterLowpwrctrltogFieldOsc_selEnumType = true

	RegisterLowpwrctrltogFieldOscselShift = 4
	RegisterLowpwrctrltogFieldOscselMask  = 0x10
)

// GetOscsel Select the source for the 24MHz clock.
func (r *RegisterLowpwrctrltogType) GetOscsel() RegisterLowpwrctrltogFieldOsc_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrltogFieldOscselMask) != 0
}

// SetOscsel Select the source for the 24MHz clock.
func (r *RegisterLowpwrctrltogType) SetOscsel(value RegisterLowpwrctrltogFieldOsc_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrltogFieldOscselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrltogFieldOscselMask)
	}
}

type RegisterLowpwrctrltogFieldLpbg_selEnumType bool

const (
	// RegisterLowpwrctrltogFieldLpbgselEnumLpbg_sel_0 Normal power bandgap
	RegisterLowpwrctrltogFieldLpbgselEnumLpbg_sel_0 RegisterLowpwrctrltogFieldLpbg_selEnumType = false

	// RegisterLowpwrctrltogFieldLpbgselEnumLpbg_sel_1 Low power bandgap
	RegisterLowpwrctrltogFieldLpbgselEnumLpbg_sel_1 RegisterLowpwrctrltogFieldLpbg_selEnumType = true

	RegisterLowpwrctrltogFieldLpbgselShift = 5
	RegisterLowpwrctrltogFieldLpbgselMask  = 0x20
)

// GetLpbgsel Bandgap select. Not related to oscillator.
func (r *RegisterLowpwrctrltogType) GetLpbgsel() RegisterLowpwrctrltogFieldLpbg_selEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrltogFieldLpbgselMask) != 0
}

// SetLpbgsel Bandgap select. Not related to oscillator.
func (r *RegisterLowpwrctrltogType) SetLpbgsel(value RegisterLowpwrctrltogFieldLpbg_selEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrltogFieldLpbgselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrltogFieldLpbgselMask)
	}
}

const (
	RegisterLowpwrctrltogFieldLpbgtestShift = 6
	RegisterLowpwrctrltogFieldLpbgtestMask  = 0x40
)

// GetLpbgtest Low power bandgap test bit. Not related to oscillator.
func (r *RegisterLowpwrctrltogType) GetLpbgtest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrltogFieldLpbgtestMask) != 0
}

// SetLpbgtest Low power bandgap test bit. Not related to oscillator.
func (r *RegisterLowpwrctrltogType) SetLpbgtest(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrltogFieldLpbgtestMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrltogFieldLpbgtestMask)
	}
}

const (
	RegisterLowpwrctrltogFieldReftopibiasoffShift = 7
	RegisterLowpwrctrltogFieldReftopibiasoffMask  = 0x80
)

// GetReftopibiasoff Low power reftop ibias disable. Not related to oscillator.
func (r *RegisterLowpwrctrltogType) GetReftopibiasoff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrltogFieldReftopibiasoffMask) != 0
}

// SetReftopibiasoff Low power reftop ibias disable. Not related to oscillator.
func (r *RegisterLowpwrctrltogType) SetReftopibiasoff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrltogFieldReftopibiasoffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrltogFieldReftopibiasoffMask)
	}
}

const (
	RegisterLowpwrctrltogFieldL1pwrgateShift = 8
	RegisterLowpwrctrltogFieldL1pwrgateMask  = 0x100
)

// GetL1pwrgate L1 power gate control. Used as software override. Not related to oscillator.
func (r *RegisterLowpwrctrltogType) GetL1pwrgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrltogFieldL1pwrgateMask) != 0
}

// SetL1pwrgate L1 power gate control. Used as software override. Not related to oscillator.
func (r *RegisterLowpwrctrltogType) SetL1pwrgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrltogFieldL1pwrgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrltogFieldL1pwrgateMask)
	}
}

const (
	RegisterLowpwrctrltogFieldL2pwrgateShift = 9
	RegisterLowpwrctrltogFieldL2pwrgateMask  = 0x200
)

// GetL2pwrgate L2 power gate control. Used as software override. Not related to oscillator.
func (r *RegisterLowpwrctrltogType) GetL2pwrgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrltogFieldL2pwrgateMask) != 0
}

// SetL2pwrgate L2 power gate control. Used as software override. Not related to oscillator.
func (r *RegisterLowpwrctrltogType) SetL2pwrgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrltogFieldL2pwrgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrltogFieldL2pwrgateMask)
	}
}

const (
	RegisterLowpwrctrltogFieldCpupwrgateShift = 10
	RegisterLowpwrctrltogFieldCpupwrgateMask  = 0x400
)

// GetCpupwrgate CPU power gate control. Used as software override. Test purpose only Not related to oscillator.
func (r *RegisterLowpwrctrltogType) GetCpupwrgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrltogFieldCpupwrgateMask) != 0
}

// SetCpupwrgate CPU power gate control. Used as software override. Test purpose only Not related to oscillator.
func (r *RegisterLowpwrctrltogType) SetCpupwrgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrltogFieldCpupwrgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrltogFieldCpupwrgateMask)
	}
}

const (
	RegisterLowpwrctrltogFieldDisplaypwrgateShift = 11
	RegisterLowpwrctrltogFieldDisplaypwrgateMask  = 0x800
)

// GetDisplaypwrgate Display logic power gate control. Used as software override. Not related to oscillator.
func (r *RegisterLowpwrctrltogType) GetDisplaypwrgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrltogFieldDisplaypwrgateMask) != 0
}

// SetDisplaypwrgate Display logic power gate control. Used as software override. Not related to oscillator.
func (r *RegisterLowpwrctrltogType) SetDisplaypwrgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrltogFieldDisplaypwrgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrltogFieldDisplaypwrgateMask)
	}
}

const (
	RegisterLowpwrctrltogFieldRcosccgoverrideShift = 13
	RegisterLowpwrctrltogFieldRcosccgoverrideMask  = 0x2000
)

// GetRcosccgoverride For debug purposes only
func (r *RegisterLowpwrctrltogType) GetRcosccgoverride() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrltogFieldRcosccgoverrideMask) != 0
}

// SetRcosccgoverride For debug purposes only
func (r *RegisterLowpwrctrltogType) SetRcosccgoverride(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrltogFieldRcosccgoverrideMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrltogFieldRcosccgoverrideMask)
	}
}

type RegisterLowpwrctrltogFieldXtalosc_pwrup_delayEnumType uint8

const (
	// RegisterLowpwrctrltogFieldXtaloscpwrupdelayEnumXtalosc_pwrup_delay_0 0.25ms
	RegisterLowpwrctrltogFieldXtaloscpwrupdelayEnumXtalosc_pwrup_delay_0 RegisterLowpwrctrltogFieldXtalosc_pwrup_delayEnumType = 0x0

	// RegisterLowpwrctrltogFieldXtaloscpwrupdelayEnumXtalosc_pwrup_delay_1 0.5ms
	RegisterLowpwrctrltogFieldXtaloscpwrupdelayEnumXtalosc_pwrup_delay_1 RegisterLowpwrctrltogFieldXtalosc_pwrup_delayEnumType = 0x1

	// RegisterLowpwrctrltogFieldXtaloscpwrupdelayEnumXtalosc_pwrup_delay_2 1ms
	RegisterLowpwrctrltogFieldXtaloscpwrupdelayEnumXtalosc_pwrup_delay_2 RegisterLowpwrctrltogFieldXtalosc_pwrup_delayEnumType = 0x2

	// RegisterLowpwrctrltogFieldXtaloscpwrupdelayEnumXtalosc_pwrup_delay_3 2ms
	RegisterLowpwrctrltogFieldXtaloscpwrupdelayEnumXtalosc_pwrup_delay_3 RegisterLowpwrctrltogFieldXtalosc_pwrup_delayEnumType = 0x3

	RegisterLowpwrctrltogFieldXtaloscpwrupdelayShift = 14
	RegisterLowpwrctrltogFieldXtaloscpwrupdelayMask  = 0xc000
)

// GetXtaloscpwrupdelay Specifies the time delay between when the 24MHz xtal is powered up until it is stable and ready to use
func (r *RegisterLowpwrctrltogType) GetXtaloscpwrupdelay() RegisterLowpwrctrltogFieldXtalosc_pwrup_delayEnumType {
	return RegisterLowpwrctrltogFieldXtalosc_pwrup_delayEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrltogFieldXtaloscpwrupdelayMask) >> RegisterLowpwrctrltogFieldXtaloscpwrupdelayShift)
}

// SetXtaloscpwrupdelay Specifies the time delay between when the 24MHz xtal is powered up until it is stable and ready to use
func (r *RegisterLowpwrctrltogType) SetXtaloscpwrupdelay(value RegisterLowpwrctrltogFieldXtalosc_pwrup_delayEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrltogFieldXtaloscpwrupdelayMask)|(uint32(value)<<RegisterLowpwrctrltogFieldXtaloscpwrupdelayShift))
}

type RegisterLowpwrctrltogFieldXtalosc_pwrup_statEnumType bool

const (
	// RegisterLowpwrctrltogFieldXtaloscpwrupstatEnumXtalosc_pwrup_stat_0 Not stable
	RegisterLowpwrctrltogFieldXtaloscpwrupstatEnumXtalosc_pwrup_stat_0 RegisterLowpwrctrltogFieldXtalosc_pwrup_statEnumType = false

	// RegisterLowpwrctrltogFieldXtaloscpwrupstatEnumXtalosc_pwrup_stat_1 Stable and ready to use
	RegisterLowpwrctrltogFieldXtaloscpwrupstatEnumXtalosc_pwrup_stat_1 RegisterLowpwrctrltogFieldXtalosc_pwrup_statEnumType = true

	RegisterLowpwrctrltogFieldXtaloscpwrupstatShift = 16
	RegisterLowpwrctrltogFieldXtaloscpwrupstatMask  = 0x10000
)

// GetXtaloscpwrupstat Status of the 24MHz xtal oscillator.
func (r *RegisterLowpwrctrltogType) GetXtaloscpwrupstat() RegisterLowpwrctrltogFieldXtalosc_pwrup_statEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrltogFieldXtaloscpwrupstatMask) != 0
}

const (
	RegisterLowpwrctrltogFieldMixpwrgateShift = 17
	RegisterLowpwrctrltogFieldMixpwrgateMask  = 0x20000
)

// GetMixpwrgate Display power gate control. Used as software mask. Set to zero to force ungated.
func (r *RegisterLowpwrctrltogType) GetMixpwrgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrltogFieldMixpwrgateMask) != 0
}

// SetMixpwrgate Display power gate control. Used as software mask. Set to zero to force ungated.
func (r *RegisterLowpwrctrltogType) SetMixpwrgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrltogFieldMixpwrgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrltogFieldMixpwrgateMask)
	}
}

const (
	RegisterLowpwrctrltogFieldGpupwrgateShift = 18
	RegisterLowpwrctrltogFieldGpupwrgateMask  = 0x40000
)

// GetGpupwrgate GPU power gate control. Used as software mask. Set to zero to force ungated.
func (r *RegisterLowpwrctrltogType) GetGpupwrgate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLowpwrctrltogFieldGpupwrgateMask) != 0
}

// SetGpupwrgate GPU power gate control. Used as software mask. Set to zero to force ungated.
func (r *RegisterLowpwrctrltogType) SetGpupwrgate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLowpwrctrltogFieldGpupwrgateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLowpwrctrltogFieldGpupwrgateMask)
	}
}

// RegisterOscconfig0Type XTAL OSC Configuration 0 Register
type RegisterOscconfig0Type uint32

func (r *RegisterOscconfig0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOscconfig0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOscconfig0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOscconfig0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOscconfig0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOscconfig0FieldStartShift = 0
	RegisterOscconfig0FieldStartMask  = 0x1
)

// GetStart Start/stop bit for the RC tuning calculation logic. If stopped the tuning logic is reset.
func (r *RegisterOscconfig0Type) GetStart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig0FieldStartMask) != 0
}

// SetStart Start/stop bit for the RC tuning calculation logic. If stopped the tuning logic is reset.
func (r *RegisterOscconfig0Type) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOscconfig0FieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig0FieldStartMask)
	}
}

const (
	RegisterOscconfig0FieldEnableShift = 1
	RegisterOscconfig0FieldEnableMask  = 0x2
)

// GetEnable Enables the tuning logic to calculate new RC tuning values
func (r *RegisterOscconfig0Type) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig0FieldEnableMask) != 0
}

// SetEnable Enables the tuning logic to calculate new RC tuning values
func (r *RegisterOscconfig0Type) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOscconfig0FieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig0FieldEnableMask)
	}
}

const (
	RegisterOscconfig0FieldBypassShift = 2
	RegisterOscconfig0FieldBypassMask  = 0x4
)

// GetBypass Bypasses any calculated RC tuning value and uses the programmed register value.
func (r *RegisterOscconfig0Type) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig0FieldBypassMask) != 0
}

// SetBypass Bypasses any calculated RC tuning value and uses the programmed register value.
func (r *RegisterOscconfig0Type) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOscconfig0FieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig0FieldBypassMask)
	}
}

const (
	RegisterOscconfig0FieldInvertShift = 3
	RegisterOscconfig0FieldInvertMask  = 0x8
)

// GetInvert Invert the stepping of the calculated RC tuning value.
func (r *RegisterOscconfig0Type) GetInvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig0FieldInvertMask) != 0
}

// SetInvert Invert the stepping of the calculated RC tuning value.
func (r *RegisterOscconfig0Type) SetInvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOscconfig0FieldInvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig0FieldInvertMask)
	}
}

const (
	RegisterOscconfig0FieldRcoscprogShift = 4
	RegisterOscconfig0FieldRcoscprogMask  = 0xff0
)

// GetRcoscprog RC osc. tuning values.
func (r *RegisterOscconfig0Type) GetRcoscprog() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig0FieldRcoscprogMask) >> RegisterOscconfig0FieldRcoscprogShift)
}

// SetRcoscprog RC osc. tuning values.
func (r *RegisterOscconfig0Type) SetRcoscprog(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig0FieldRcoscprogMask)|(uint32(value)<<RegisterOscconfig0FieldRcoscprogShift))
}

const (
	RegisterOscconfig0FieldHystplusShift = 12
	RegisterOscconfig0FieldHystplusMask  = 0xf000
)

// GetHystplus Positive hysteresis value
func (r *RegisterOscconfig0Type) GetHystplus() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig0FieldHystplusMask) >> RegisterOscconfig0FieldHystplusShift)
}

// SetHystplus Positive hysteresis value
func (r *RegisterOscconfig0Type) SetHystplus(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig0FieldHystplusMask)|(uint32(value)<<RegisterOscconfig0FieldHystplusShift))
}

const (
	RegisterOscconfig0FieldHystminusShift = 16
	RegisterOscconfig0FieldHystminusMask  = 0xf0000
)

// GetHystminus Negative hysteresis value
func (r *RegisterOscconfig0Type) GetHystminus() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig0FieldHystminusMask) >> RegisterOscconfig0FieldHystminusShift)
}

// SetHystminus Negative hysteresis value
func (r *RegisterOscconfig0Type) SetHystminus(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig0FieldHystminusMask)|(uint32(value)<<RegisterOscconfig0FieldHystminusShift))
}

const (
	RegisterOscconfig0FieldRcoscprogcurShift = 24
	RegisterOscconfig0FieldRcoscprogcurMask  = 0xff000000
)

// GetRcoscprogcur The current tuning value in use.
func (r *RegisterOscconfig0Type) GetRcoscprogcur() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig0FieldRcoscprogcurMask) >> RegisterOscconfig0FieldRcoscprogcurShift)
}

// SetRcoscprogcur The current tuning value in use.
func (r *RegisterOscconfig0Type) SetRcoscprogcur(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig0FieldRcoscprogcurMask)|(uint32(value)<<RegisterOscconfig0FieldRcoscprogcurShift))
}

// RegisterOscconfig0setType XTAL OSC Configuration 0 Register
type RegisterOscconfig0setType uint32

func (r *RegisterOscconfig0setType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOscconfig0setType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOscconfig0setType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOscconfig0setType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOscconfig0setType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOscconfig0setFieldStartShift = 0
	RegisterOscconfig0setFieldStartMask  = 0x1
)

// GetStart Start/stop bit for the RC tuning calculation logic. If stopped the tuning logic is reset.
func (r *RegisterOscconfig0setType) GetStart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig0setFieldStartMask) != 0
}

// SetStart Start/stop bit for the RC tuning calculation logic. If stopped the tuning logic is reset.
func (r *RegisterOscconfig0setType) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOscconfig0setFieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig0setFieldStartMask)
	}
}

const (
	RegisterOscconfig0setFieldEnableShift = 1
	RegisterOscconfig0setFieldEnableMask  = 0x2
)

// GetEnable Enables the tuning logic to calculate new RC tuning values
func (r *RegisterOscconfig0setType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig0setFieldEnableMask) != 0
}

// SetEnable Enables the tuning logic to calculate new RC tuning values
func (r *RegisterOscconfig0setType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOscconfig0setFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig0setFieldEnableMask)
	}
}

const (
	RegisterOscconfig0setFieldBypassShift = 2
	RegisterOscconfig0setFieldBypassMask  = 0x4
)

// GetBypass Bypasses any calculated RC tuning value and uses the programmed register value.
func (r *RegisterOscconfig0setType) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig0setFieldBypassMask) != 0
}

// SetBypass Bypasses any calculated RC tuning value and uses the programmed register value.
func (r *RegisterOscconfig0setType) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOscconfig0setFieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig0setFieldBypassMask)
	}
}

const (
	RegisterOscconfig0setFieldInvertShift = 3
	RegisterOscconfig0setFieldInvertMask  = 0x8
)

// GetInvert Invert the stepping of the calculated RC tuning value.
func (r *RegisterOscconfig0setType) GetInvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig0setFieldInvertMask) != 0
}

// SetInvert Invert the stepping of the calculated RC tuning value.
func (r *RegisterOscconfig0setType) SetInvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOscconfig0setFieldInvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig0setFieldInvertMask)
	}
}

const (
	RegisterOscconfig0setFieldRcoscprogShift = 4
	RegisterOscconfig0setFieldRcoscprogMask  = 0xff0
)

// GetRcoscprog RC osc. tuning values.
func (r *RegisterOscconfig0setType) GetRcoscprog() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig0setFieldRcoscprogMask) >> RegisterOscconfig0setFieldRcoscprogShift)
}

// SetRcoscprog RC osc. tuning values.
func (r *RegisterOscconfig0setType) SetRcoscprog(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig0setFieldRcoscprogMask)|(uint32(value)<<RegisterOscconfig0setFieldRcoscprogShift))
}

const (
	RegisterOscconfig0setFieldHystplusShift = 12
	RegisterOscconfig0setFieldHystplusMask  = 0xf000
)

// GetHystplus Positive hysteresis value
func (r *RegisterOscconfig0setType) GetHystplus() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig0setFieldHystplusMask) >> RegisterOscconfig0setFieldHystplusShift)
}

// SetHystplus Positive hysteresis value
func (r *RegisterOscconfig0setType) SetHystplus(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig0setFieldHystplusMask)|(uint32(value)<<RegisterOscconfig0setFieldHystplusShift))
}

const (
	RegisterOscconfig0setFieldHystminusShift = 16
	RegisterOscconfig0setFieldHystminusMask  = 0xf0000
)

// GetHystminus Negative hysteresis value
func (r *RegisterOscconfig0setType) GetHystminus() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig0setFieldHystminusMask) >> RegisterOscconfig0setFieldHystminusShift)
}

// SetHystminus Negative hysteresis value
func (r *RegisterOscconfig0setType) SetHystminus(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig0setFieldHystminusMask)|(uint32(value)<<RegisterOscconfig0setFieldHystminusShift))
}

const (
	RegisterOscconfig0setFieldRcoscprogcurShift = 24
	RegisterOscconfig0setFieldRcoscprogcurMask  = 0xff000000
)

// GetRcoscprogcur The current tuning value in use.
func (r *RegisterOscconfig0setType) GetRcoscprogcur() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig0setFieldRcoscprogcurMask) >> RegisterOscconfig0setFieldRcoscprogcurShift)
}

// SetRcoscprogcur The current tuning value in use.
func (r *RegisterOscconfig0setType) SetRcoscprogcur(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig0setFieldRcoscprogcurMask)|(uint32(value)<<RegisterOscconfig0setFieldRcoscprogcurShift))
}

// RegisterOscconfig0clrType XTAL OSC Configuration 0 Register
type RegisterOscconfig0clrType uint32

func (r *RegisterOscconfig0clrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOscconfig0clrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOscconfig0clrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOscconfig0clrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOscconfig0clrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOscconfig0clrFieldStartShift = 0
	RegisterOscconfig0clrFieldStartMask  = 0x1
)

// GetStart Start/stop bit for the RC tuning calculation logic. If stopped the tuning logic is reset.
func (r *RegisterOscconfig0clrType) GetStart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig0clrFieldStartMask) != 0
}

// SetStart Start/stop bit for the RC tuning calculation logic. If stopped the tuning logic is reset.
func (r *RegisterOscconfig0clrType) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOscconfig0clrFieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig0clrFieldStartMask)
	}
}

const (
	RegisterOscconfig0clrFieldEnableShift = 1
	RegisterOscconfig0clrFieldEnableMask  = 0x2
)

// GetEnable Enables the tuning logic to calculate new RC tuning values
func (r *RegisterOscconfig0clrType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig0clrFieldEnableMask) != 0
}

// SetEnable Enables the tuning logic to calculate new RC tuning values
func (r *RegisterOscconfig0clrType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOscconfig0clrFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig0clrFieldEnableMask)
	}
}

const (
	RegisterOscconfig0clrFieldBypassShift = 2
	RegisterOscconfig0clrFieldBypassMask  = 0x4
)

// GetBypass Bypasses any calculated RC tuning value and uses the programmed register value.
func (r *RegisterOscconfig0clrType) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig0clrFieldBypassMask) != 0
}

// SetBypass Bypasses any calculated RC tuning value and uses the programmed register value.
func (r *RegisterOscconfig0clrType) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOscconfig0clrFieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig0clrFieldBypassMask)
	}
}

const (
	RegisterOscconfig0clrFieldInvertShift = 3
	RegisterOscconfig0clrFieldInvertMask  = 0x8
)

// GetInvert Invert the stepping of the calculated RC tuning value.
func (r *RegisterOscconfig0clrType) GetInvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig0clrFieldInvertMask) != 0
}

// SetInvert Invert the stepping of the calculated RC tuning value.
func (r *RegisterOscconfig0clrType) SetInvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOscconfig0clrFieldInvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig0clrFieldInvertMask)
	}
}

const (
	RegisterOscconfig0clrFieldRcoscprogShift = 4
	RegisterOscconfig0clrFieldRcoscprogMask  = 0xff0
)

// GetRcoscprog RC osc. tuning values.
func (r *RegisterOscconfig0clrType) GetRcoscprog() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig0clrFieldRcoscprogMask) >> RegisterOscconfig0clrFieldRcoscprogShift)
}

// SetRcoscprog RC osc. tuning values.
func (r *RegisterOscconfig0clrType) SetRcoscprog(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig0clrFieldRcoscprogMask)|(uint32(value)<<RegisterOscconfig0clrFieldRcoscprogShift))
}

const (
	RegisterOscconfig0clrFieldHystplusShift = 12
	RegisterOscconfig0clrFieldHystplusMask  = 0xf000
)

// GetHystplus Positive hysteresis value
func (r *RegisterOscconfig0clrType) GetHystplus() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig0clrFieldHystplusMask) >> RegisterOscconfig0clrFieldHystplusShift)
}

// SetHystplus Positive hysteresis value
func (r *RegisterOscconfig0clrType) SetHystplus(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig0clrFieldHystplusMask)|(uint32(value)<<RegisterOscconfig0clrFieldHystplusShift))
}

const (
	RegisterOscconfig0clrFieldHystminusShift = 16
	RegisterOscconfig0clrFieldHystminusMask  = 0xf0000
)

// GetHystminus Negative hysteresis value
func (r *RegisterOscconfig0clrType) GetHystminus() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig0clrFieldHystminusMask) >> RegisterOscconfig0clrFieldHystminusShift)
}

// SetHystminus Negative hysteresis value
func (r *RegisterOscconfig0clrType) SetHystminus(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig0clrFieldHystminusMask)|(uint32(value)<<RegisterOscconfig0clrFieldHystminusShift))
}

const (
	RegisterOscconfig0clrFieldRcoscprogcurShift = 24
	RegisterOscconfig0clrFieldRcoscprogcurMask  = 0xff000000
)

// GetRcoscprogcur The current tuning value in use.
func (r *RegisterOscconfig0clrType) GetRcoscprogcur() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig0clrFieldRcoscprogcurMask) >> RegisterOscconfig0clrFieldRcoscprogcurShift)
}

// SetRcoscprogcur The current tuning value in use.
func (r *RegisterOscconfig0clrType) SetRcoscprogcur(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig0clrFieldRcoscprogcurMask)|(uint32(value)<<RegisterOscconfig0clrFieldRcoscprogcurShift))
}

// RegisterOscconfig0togType XTAL OSC Configuration 0 Register
type RegisterOscconfig0togType uint32

func (r *RegisterOscconfig0togType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOscconfig0togType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOscconfig0togType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOscconfig0togType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOscconfig0togType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOscconfig0togFieldStartShift = 0
	RegisterOscconfig0togFieldStartMask  = 0x1
)

// GetStart Start/stop bit for the RC tuning calculation logic. If stopped the tuning logic is reset.
func (r *RegisterOscconfig0togType) GetStart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig0togFieldStartMask) != 0
}

// SetStart Start/stop bit for the RC tuning calculation logic. If stopped the tuning logic is reset.
func (r *RegisterOscconfig0togType) SetStart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOscconfig0togFieldStartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig0togFieldStartMask)
	}
}

const (
	RegisterOscconfig0togFieldEnableShift = 1
	RegisterOscconfig0togFieldEnableMask  = 0x2
)

// GetEnable Enables the tuning logic to calculate new RC tuning values
func (r *RegisterOscconfig0togType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig0togFieldEnableMask) != 0
}

// SetEnable Enables the tuning logic to calculate new RC tuning values
func (r *RegisterOscconfig0togType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOscconfig0togFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig0togFieldEnableMask)
	}
}

const (
	RegisterOscconfig0togFieldBypassShift = 2
	RegisterOscconfig0togFieldBypassMask  = 0x4
)

// GetBypass Bypasses any calculated RC tuning value and uses the programmed register value.
func (r *RegisterOscconfig0togType) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig0togFieldBypassMask) != 0
}

// SetBypass Bypasses any calculated RC tuning value and uses the programmed register value.
func (r *RegisterOscconfig0togType) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOscconfig0togFieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig0togFieldBypassMask)
	}
}

const (
	RegisterOscconfig0togFieldInvertShift = 3
	RegisterOscconfig0togFieldInvertMask  = 0x8
)

// GetInvert Invert the stepping of the calculated RC tuning value.
func (r *RegisterOscconfig0togType) GetInvert() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig0togFieldInvertMask) != 0
}

// SetInvert Invert the stepping of the calculated RC tuning value.
func (r *RegisterOscconfig0togType) SetInvert(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOscconfig0togFieldInvertMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig0togFieldInvertMask)
	}
}

const (
	RegisterOscconfig0togFieldRcoscprogShift = 4
	RegisterOscconfig0togFieldRcoscprogMask  = 0xff0
)

// GetRcoscprog RC osc. tuning values.
func (r *RegisterOscconfig0togType) GetRcoscprog() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig0togFieldRcoscprogMask) >> RegisterOscconfig0togFieldRcoscprogShift)
}

// SetRcoscprog RC osc. tuning values.
func (r *RegisterOscconfig0togType) SetRcoscprog(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig0togFieldRcoscprogMask)|(uint32(value)<<RegisterOscconfig0togFieldRcoscprogShift))
}

const (
	RegisterOscconfig0togFieldHystplusShift = 12
	RegisterOscconfig0togFieldHystplusMask  = 0xf000
)

// GetHystplus Positive hysteresis value
func (r *RegisterOscconfig0togType) GetHystplus() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig0togFieldHystplusMask) >> RegisterOscconfig0togFieldHystplusShift)
}

// SetHystplus Positive hysteresis value
func (r *RegisterOscconfig0togType) SetHystplus(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig0togFieldHystplusMask)|(uint32(value)<<RegisterOscconfig0togFieldHystplusShift))
}

const (
	RegisterOscconfig0togFieldHystminusShift = 16
	RegisterOscconfig0togFieldHystminusMask  = 0xf0000
)

// GetHystminus Negative hysteresis value
func (r *RegisterOscconfig0togType) GetHystminus() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig0togFieldHystminusMask) >> RegisterOscconfig0togFieldHystminusShift)
}

// SetHystminus Negative hysteresis value
func (r *RegisterOscconfig0togType) SetHystminus(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig0togFieldHystminusMask)|(uint32(value)<<RegisterOscconfig0togFieldHystminusShift))
}

const (
	RegisterOscconfig0togFieldRcoscprogcurShift = 24
	RegisterOscconfig0togFieldRcoscprogcurMask  = 0xff000000
)

// GetRcoscprogcur The current tuning value in use.
func (r *RegisterOscconfig0togType) GetRcoscprogcur() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig0togFieldRcoscprogcurMask) >> RegisterOscconfig0togFieldRcoscprogcurShift)
}

// SetRcoscprogcur The current tuning value in use.
func (r *RegisterOscconfig0togType) SetRcoscprogcur(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig0togFieldRcoscprogcurMask)|(uint32(value)<<RegisterOscconfig0togFieldRcoscprogcurShift))
}

// RegisterOscconfig1Type XTAL OSC Configuration 1 Register
type RegisterOscconfig1Type uint32

func (r *RegisterOscconfig1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOscconfig1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOscconfig1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOscconfig1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOscconfig1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOscconfig1FieldCountrctrgShift = 0
	RegisterOscconfig1FieldCountrctrgMask  = 0xfff
)

// GetCountrctrg The target count used to tune the RC OSC frequency
func (r *RegisterOscconfig1Type) GetCountrctrg() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig1FieldCountrctrgMask) >> RegisterOscconfig1FieldCountrctrgShift)
}

// SetCountrctrg The target count used to tune the RC OSC frequency
func (r *RegisterOscconfig1Type) SetCountrctrg(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig1FieldCountrctrgMask)|(uint32(value)<<RegisterOscconfig1FieldCountrctrgShift))
}

const (
	RegisterOscconfig1FieldCountrccurShift = 20
	RegisterOscconfig1FieldCountrccurMask  = 0xfff00000
)

// GetCountrccur The current tuning value in use.
func (r *RegisterOscconfig1Type) GetCountrccur() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig1FieldCountrccurMask) >> RegisterOscconfig1FieldCountrccurShift)
}

// SetCountrccur The current tuning value in use.
func (r *RegisterOscconfig1Type) SetCountrccur(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig1FieldCountrccurMask)|(uint32(value)<<RegisterOscconfig1FieldCountrccurShift))
}

// RegisterOscconfig1setType XTAL OSC Configuration 1 Register
type RegisterOscconfig1setType uint32

func (r *RegisterOscconfig1setType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOscconfig1setType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOscconfig1setType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOscconfig1setType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOscconfig1setType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOscconfig1setFieldCountrctrgShift = 0
	RegisterOscconfig1setFieldCountrctrgMask  = 0xfff
)

// GetCountrctrg The target count used to tune the RC OSC frequency
func (r *RegisterOscconfig1setType) GetCountrctrg() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig1setFieldCountrctrgMask) >> RegisterOscconfig1setFieldCountrctrgShift)
}

// SetCountrctrg The target count used to tune the RC OSC frequency
func (r *RegisterOscconfig1setType) SetCountrctrg(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig1setFieldCountrctrgMask)|(uint32(value)<<RegisterOscconfig1setFieldCountrctrgShift))
}

const (
	RegisterOscconfig1setFieldCountrccurShift = 20
	RegisterOscconfig1setFieldCountrccurMask  = 0xfff00000
)

// GetCountrccur The current tuning value in use.
func (r *RegisterOscconfig1setType) GetCountrccur() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig1setFieldCountrccurMask) >> RegisterOscconfig1setFieldCountrccurShift)
}

// SetCountrccur The current tuning value in use.
func (r *RegisterOscconfig1setType) SetCountrccur(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig1setFieldCountrccurMask)|(uint32(value)<<RegisterOscconfig1setFieldCountrccurShift))
}

// RegisterOscconfig1clrType XTAL OSC Configuration 1 Register
type RegisterOscconfig1clrType uint32

func (r *RegisterOscconfig1clrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOscconfig1clrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOscconfig1clrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOscconfig1clrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOscconfig1clrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOscconfig1clrFieldCountrctrgShift = 0
	RegisterOscconfig1clrFieldCountrctrgMask  = 0xfff
)

// GetCountrctrg The target count used to tune the RC OSC frequency
func (r *RegisterOscconfig1clrType) GetCountrctrg() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig1clrFieldCountrctrgMask) >> RegisterOscconfig1clrFieldCountrctrgShift)
}

// SetCountrctrg The target count used to tune the RC OSC frequency
func (r *RegisterOscconfig1clrType) SetCountrctrg(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig1clrFieldCountrctrgMask)|(uint32(value)<<RegisterOscconfig1clrFieldCountrctrgShift))
}

const (
	RegisterOscconfig1clrFieldCountrccurShift = 20
	RegisterOscconfig1clrFieldCountrccurMask  = 0xfff00000
)

// GetCountrccur The current tuning value in use.
func (r *RegisterOscconfig1clrType) GetCountrccur() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig1clrFieldCountrccurMask) >> RegisterOscconfig1clrFieldCountrccurShift)
}

// SetCountrccur The current tuning value in use.
func (r *RegisterOscconfig1clrType) SetCountrccur(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig1clrFieldCountrccurMask)|(uint32(value)<<RegisterOscconfig1clrFieldCountrccurShift))
}

// RegisterOscconfig1togType XTAL OSC Configuration 1 Register
type RegisterOscconfig1togType uint32

func (r *RegisterOscconfig1togType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOscconfig1togType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOscconfig1togType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOscconfig1togType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOscconfig1togType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOscconfig1togFieldCountrctrgShift = 0
	RegisterOscconfig1togFieldCountrctrgMask  = 0xfff
)

// GetCountrctrg The target count used to tune the RC OSC frequency
func (r *RegisterOscconfig1togType) GetCountrctrg() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig1togFieldCountrctrgMask) >> RegisterOscconfig1togFieldCountrctrgShift)
}

// SetCountrctrg The target count used to tune the RC OSC frequency
func (r *RegisterOscconfig1togType) SetCountrctrg(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig1togFieldCountrctrgMask)|(uint32(value)<<RegisterOscconfig1togFieldCountrctrgShift))
}

const (
	RegisterOscconfig1togFieldCountrccurShift = 20
	RegisterOscconfig1togFieldCountrccurMask  = 0xfff00000
)

// GetCountrccur The current tuning value in use.
func (r *RegisterOscconfig1togType) GetCountrccur() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig1togFieldCountrccurMask) >> RegisterOscconfig1togFieldCountrccurShift)
}

// SetCountrccur The current tuning value in use.
func (r *RegisterOscconfig1togType) SetCountrccur(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig1togFieldCountrccurMask)|(uint32(value)<<RegisterOscconfig1togFieldCountrccurShift))
}

// RegisterOscconfig2Type XTAL OSC Configuration 2 Register
type RegisterOscconfig2Type uint32

func (r *RegisterOscconfig2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOscconfig2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOscconfig2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOscconfig2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOscconfig2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOscconfig2FieldCount1mtrgShift = 0
	RegisterOscconfig2FieldCount1mtrgMask  = 0xfff
)

// GetCount1mtrg The target count used to tune the 1MHz clock frequency
func (r *RegisterOscconfig2Type) GetCount1mtrg() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig2FieldCount1mtrgMask) >> RegisterOscconfig2FieldCount1mtrgShift)
}

// SetCount1mtrg The target count used to tune the 1MHz clock frequency
func (r *RegisterOscconfig2Type) SetCount1mtrg(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig2FieldCount1mtrgMask)|(uint32(value)<<RegisterOscconfig2FieldCount1mtrgShift))
}

const (
	RegisterOscconfig2FieldEnable1mShift = 16
	RegisterOscconfig2FieldEnable1mMask  = 0x10000
)

// GetEnable1m Enable the 1MHz clock output. 0 - disabled; 1 - enabled.
func (r *RegisterOscconfig2Type) GetEnable1m() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig2FieldEnable1mMask) != 0
}

// SetEnable1m Enable the 1MHz clock output. 0 - disabled; 1 - enabled.
func (r *RegisterOscconfig2Type) SetEnable1m(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOscconfig2FieldEnable1mMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig2FieldEnable1mMask)
	}
}

const (
	RegisterOscconfig2FieldMux1mShift = 17
	RegisterOscconfig2FieldMux1mMask  = 0x20000
)

// GetMux1m Mux the corrected or uncorrected 1MHz clock to the output
func (r *RegisterOscconfig2Type) GetMux1m() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig2FieldMux1mMask) != 0
}

// SetMux1m Mux the corrected or uncorrected 1MHz clock to the output
func (r *RegisterOscconfig2Type) SetMux1m(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOscconfig2FieldMux1mMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig2FieldMux1mMask)
	}
}

const (
	RegisterOscconfig2FieldClk1merrflShift = 31
	RegisterOscconfig2FieldClk1merrflMask  = 0x80000000
)

// GetClk1merrfl Flag indicates that the count_1m count wasn't reached within 1 32kHz period
func (r *RegisterOscconfig2Type) GetClk1merrfl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig2FieldClk1merrflMask) != 0
}

// SetClk1merrfl Flag indicates that the count_1m count wasn't reached within 1 32kHz period
func (r *RegisterOscconfig2Type) SetClk1merrfl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOscconfig2FieldClk1merrflMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig2FieldClk1merrflMask)
	}
}

// RegisterOscconfig2setType XTAL OSC Configuration 2 Register
type RegisterOscconfig2setType uint32

func (r *RegisterOscconfig2setType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOscconfig2setType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOscconfig2setType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOscconfig2setType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOscconfig2setType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOscconfig2setFieldCount1mtrgShift = 0
	RegisterOscconfig2setFieldCount1mtrgMask  = 0xfff
)

// GetCount1mtrg The target count used to tune the 1MHz clock frequency
func (r *RegisterOscconfig2setType) GetCount1mtrg() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig2setFieldCount1mtrgMask) >> RegisterOscconfig2setFieldCount1mtrgShift)
}

// SetCount1mtrg The target count used to tune the 1MHz clock frequency
func (r *RegisterOscconfig2setType) SetCount1mtrg(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig2setFieldCount1mtrgMask)|(uint32(value)<<RegisterOscconfig2setFieldCount1mtrgShift))
}

const (
	RegisterOscconfig2setFieldEnable1mShift = 16
	RegisterOscconfig2setFieldEnable1mMask  = 0x10000
)

// GetEnable1m Enable the 1MHz clock output. 0 - disabled; 1 - enabled.
func (r *RegisterOscconfig2setType) GetEnable1m() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig2setFieldEnable1mMask) != 0
}

// SetEnable1m Enable the 1MHz clock output. 0 - disabled; 1 - enabled.
func (r *RegisterOscconfig2setType) SetEnable1m(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOscconfig2setFieldEnable1mMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig2setFieldEnable1mMask)
	}
}

const (
	RegisterOscconfig2setFieldMux1mShift = 17
	RegisterOscconfig2setFieldMux1mMask  = 0x20000
)

// GetMux1m Mux the corrected or uncorrected 1MHz clock to the output
func (r *RegisterOscconfig2setType) GetMux1m() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig2setFieldMux1mMask) != 0
}

// SetMux1m Mux the corrected or uncorrected 1MHz clock to the output
func (r *RegisterOscconfig2setType) SetMux1m(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOscconfig2setFieldMux1mMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig2setFieldMux1mMask)
	}
}

const (
	RegisterOscconfig2setFieldClk1merrflShift = 31
	RegisterOscconfig2setFieldClk1merrflMask  = 0x80000000
)

// GetClk1merrfl Flag indicates that the count_1m count wasn't reached within 1 32kHz period
func (r *RegisterOscconfig2setType) GetClk1merrfl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig2setFieldClk1merrflMask) != 0
}

// SetClk1merrfl Flag indicates that the count_1m count wasn't reached within 1 32kHz period
func (r *RegisterOscconfig2setType) SetClk1merrfl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOscconfig2setFieldClk1merrflMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig2setFieldClk1merrflMask)
	}
}

// RegisterOscconfig2clrType XTAL OSC Configuration 2 Register
type RegisterOscconfig2clrType uint32

func (r *RegisterOscconfig2clrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOscconfig2clrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOscconfig2clrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOscconfig2clrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOscconfig2clrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOscconfig2clrFieldCount1mtrgShift = 0
	RegisterOscconfig2clrFieldCount1mtrgMask  = 0xfff
)

// GetCount1mtrg The target count used to tune the 1MHz clock frequency
func (r *RegisterOscconfig2clrType) GetCount1mtrg() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig2clrFieldCount1mtrgMask) >> RegisterOscconfig2clrFieldCount1mtrgShift)
}

// SetCount1mtrg The target count used to tune the 1MHz clock frequency
func (r *RegisterOscconfig2clrType) SetCount1mtrg(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig2clrFieldCount1mtrgMask)|(uint32(value)<<RegisterOscconfig2clrFieldCount1mtrgShift))
}

const (
	RegisterOscconfig2clrFieldEnable1mShift = 16
	RegisterOscconfig2clrFieldEnable1mMask  = 0x10000
)

// GetEnable1m Enable the 1MHz clock output. 0 - disabled; 1 - enabled.
func (r *RegisterOscconfig2clrType) GetEnable1m() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig2clrFieldEnable1mMask) != 0
}

// SetEnable1m Enable the 1MHz clock output. 0 - disabled; 1 - enabled.
func (r *RegisterOscconfig2clrType) SetEnable1m(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOscconfig2clrFieldEnable1mMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig2clrFieldEnable1mMask)
	}
}

const (
	RegisterOscconfig2clrFieldMux1mShift = 17
	RegisterOscconfig2clrFieldMux1mMask  = 0x20000
)

// GetMux1m Mux the corrected or uncorrected 1MHz clock to the output
func (r *RegisterOscconfig2clrType) GetMux1m() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig2clrFieldMux1mMask) != 0
}

// SetMux1m Mux the corrected or uncorrected 1MHz clock to the output
func (r *RegisterOscconfig2clrType) SetMux1m(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOscconfig2clrFieldMux1mMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig2clrFieldMux1mMask)
	}
}

const (
	RegisterOscconfig2clrFieldClk1merrflShift = 31
	RegisterOscconfig2clrFieldClk1merrflMask  = 0x80000000
)

// GetClk1merrfl Flag indicates that the count_1m count wasn't reached within 1 32kHz period
func (r *RegisterOscconfig2clrType) GetClk1merrfl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig2clrFieldClk1merrflMask) != 0
}

// SetClk1merrfl Flag indicates that the count_1m count wasn't reached within 1 32kHz period
func (r *RegisterOscconfig2clrType) SetClk1merrfl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOscconfig2clrFieldClk1merrflMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig2clrFieldClk1merrflMask)
	}
}

// RegisterOscconfig2togType XTAL OSC Configuration 2 Register
type RegisterOscconfig2togType uint32

func (r *RegisterOscconfig2togType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOscconfig2togType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOscconfig2togType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOscconfig2togType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOscconfig2togType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOscconfig2togFieldCount1mtrgShift = 0
	RegisterOscconfig2togFieldCount1mtrgMask  = 0xfff
)

// GetCount1mtrg The target count used to tune the 1MHz clock frequency
func (r *RegisterOscconfig2togType) GetCount1mtrg() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig2togFieldCount1mtrgMask) >> RegisterOscconfig2togFieldCount1mtrgShift)
}

// SetCount1mtrg The target count used to tune the 1MHz clock frequency
func (r *RegisterOscconfig2togType) SetCount1mtrg(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig2togFieldCount1mtrgMask)|(uint32(value)<<RegisterOscconfig2togFieldCount1mtrgShift))
}

const (
	RegisterOscconfig2togFieldEnable1mShift = 16
	RegisterOscconfig2togFieldEnable1mMask  = 0x10000
)

// GetEnable1m Enable the 1MHz clock output. 0 - disabled; 1 - enabled.
func (r *RegisterOscconfig2togType) GetEnable1m() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig2togFieldEnable1mMask) != 0
}

// SetEnable1m Enable the 1MHz clock output. 0 - disabled; 1 - enabled.
func (r *RegisterOscconfig2togType) SetEnable1m(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOscconfig2togFieldEnable1mMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig2togFieldEnable1mMask)
	}
}

const (
	RegisterOscconfig2togFieldMux1mShift = 17
	RegisterOscconfig2togFieldMux1mMask  = 0x20000
)

// GetMux1m Mux the corrected or uncorrected 1MHz clock to the output
func (r *RegisterOscconfig2togType) GetMux1m() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig2togFieldMux1mMask) != 0
}

// SetMux1m Mux the corrected or uncorrected 1MHz clock to the output
func (r *RegisterOscconfig2togType) SetMux1m(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOscconfig2togFieldMux1mMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig2togFieldMux1mMask)
	}
}

const (
	RegisterOscconfig2togFieldClk1merrflShift = 31
	RegisterOscconfig2togFieldClk1merrflMask  = 0x80000000
)

// GetClk1merrfl Flag indicates that the count_1m count wasn't reached within 1 32kHz period
func (r *RegisterOscconfig2togType) GetClk1merrfl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOscconfig2togFieldClk1merrflMask) != 0
}

// SetClk1merrfl Flag indicates that the count_1m count wasn't reached within 1 32kHz period
func (r *RegisterOscconfig2togType) SetClk1merrfl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOscconfig2togFieldClk1merrflMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOscconfig2togFieldClk1merrflMask)
	}
}
