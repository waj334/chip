//go:build arm && cortexm && cortexm33 && armv8m_main && thumb && rp2350

package clocks

import (
	"unsafe"
	"volatile"
)

var (
	Clocks = (*_clocks)(unsafe.Pointer(uintptr(0x40010000)))
)

type _clocks struct {
	Clkgpout0ctrl     RegisterClkgpout0ctrlType
	Clkgpout0div      RegisterClkgpout0divType
	Clkgpout0selected RegisterClkgpout0selectedType
	Clkgpout1ctrl     RegisterClkgpout1ctrlType
	Clkgpout1div      RegisterClkgpout1divType
	Clkgpout1selected RegisterClkgpout1selectedType
	Clkgpout2ctrl     RegisterClkgpout2ctrlType
	Clkgpout2div      RegisterClkgpout2divType
	Clkgpout2selected RegisterClkgpout2selectedType
	Clkgpout3ctrl     RegisterClkgpout3ctrlType
	Clkgpout3div      RegisterClkgpout3divType
	Clkgpout3selected RegisterClkgpout3selectedType
	Clkrefctrl        RegisterClkrefctrlType
	Clkrefdiv         RegisterClkrefdivType
	Clkrefselected    RegisterClkrefselectedType
	Clksysctrl        RegisterClksysctrlType
	Clksysdiv         RegisterClksysdivType
	Clksysselected    RegisterClksysselectedType
	Clkperictrl       RegisterClkperictrlType
	Clkperidiv        RegisterClkperidivType
	Clkperiselected   RegisterClkperiselectedType
	Clkhstxctrl       RegisterClkhstxctrlType
	Clkhstxdiv        RegisterClkhstxdivType
	Clkhstxselected   RegisterClkhstxselectedType
	Clkusbctrl        RegisterClkusbctrlType
	Clkusbdiv         RegisterClkusbdivType
	Clkusbselected    RegisterClkusbselectedType
	Clkadcctrl        RegisterClkadcctrlType
	Clkadcdiv         RegisterClkadcdivType
	Clkadcselected    RegisterClkadcselectedType
	Dftclkxoscctrl    RegisterDftclkxoscctrlType
	Dftclkroscctrl    RegisterDftclkroscctrlType
	Dftclklposcctrl   RegisterDftclklposcctrlType
	Clksysresusctrl   RegisterClksysresusctrlType
	Clksysresusstatus RegisterClksysresusstatusType
	Fc0refkhz         RegisterFc0refkhzType
	Fc0minkhz         RegisterFc0minkhzType
	Fc0maxkhz         RegisterFc0maxkhzType
	Fc0delay          RegisterFc0delayType
	Fc0interval       RegisterFc0intervalType
	Fc0src            RegisterFc0srcType
	Fc0status         RegisterFc0statusType
	Fc0result         RegisterFc0resultType
	Wakeen0           RegisterWakeen0Type
	Wakeen1           RegisterWakeen1Type
	Sleepen0          RegisterSleepen0Type
	Sleepen1          RegisterSleepen1Type
	Enabled0          RegisterEnabled0Type
	Enabled1          RegisterEnabled1Type
	Intr              RegisterIntrType
	Inte              RegisterInteType
	Intf              RegisterIntfType
	Ints              RegisterIntsType
}

// RegisterClkgpout0ctrlType Clock control, can be changed on-the-fly (except for auxsrc)
type RegisterClkgpout0ctrlType uint32

func (r *RegisterClkgpout0ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkgpout0ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkgpout0ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkgpout0ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkgpout0ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterClkgpout0ctrlFieldAuxsrcEnumType uint8

const (
	RegisterClkgpout0ctrlFieldAuxsrcEnumClksrc_pll_sys                  RegisterClkgpout0ctrlFieldAuxsrcEnumType = 0x0
	RegisterClkgpout0ctrlFieldAuxsrcEnumClksrc_gpin0                    RegisterClkgpout0ctrlFieldAuxsrcEnumType = 0x1
	RegisterClkgpout0ctrlFieldAuxsrcEnumClksrc_gpin1                    RegisterClkgpout0ctrlFieldAuxsrcEnumType = 0x2
	RegisterClkgpout0ctrlFieldAuxsrcEnumClksrc_pll_usb                  RegisterClkgpout0ctrlFieldAuxsrcEnumType = 0x3
	RegisterClkgpout0ctrlFieldAuxsrcEnumClksrc_pll_usb_primary_ref_opcg RegisterClkgpout0ctrlFieldAuxsrcEnumType = 0x4
	RegisterClkgpout0ctrlFieldAuxsrcEnumRosc_clksrc                     RegisterClkgpout0ctrlFieldAuxsrcEnumType = 0x5
	RegisterClkgpout0ctrlFieldAuxsrcEnumXosc_clksrc                     RegisterClkgpout0ctrlFieldAuxsrcEnumType = 0x6
	RegisterClkgpout0ctrlFieldAuxsrcEnumLposc_clksrc                    RegisterClkgpout0ctrlFieldAuxsrcEnumType = 0x7
	RegisterClkgpout0ctrlFieldAuxsrcEnumClk_sys                         RegisterClkgpout0ctrlFieldAuxsrcEnumType = 0x8
	RegisterClkgpout0ctrlFieldAuxsrcEnumClk_usb                         RegisterClkgpout0ctrlFieldAuxsrcEnumType = 0x9
	RegisterClkgpout0ctrlFieldAuxsrcEnumClk_adc                         RegisterClkgpout0ctrlFieldAuxsrcEnumType = 0xa
	RegisterClkgpout0ctrlFieldAuxsrcEnumClk_ref                         RegisterClkgpout0ctrlFieldAuxsrcEnumType = 0xb
	RegisterClkgpout0ctrlFieldAuxsrcEnumClk_peri                        RegisterClkgpout0ctrlFieldAuxsrcEnumType = 0xc
	RegisterClkgpout0ctrlFieldAuxsrcEnumClk_hstx                        RegisterClkgpout0ctrlFieldAuxsrcEnumType = 0xd
	RegisterClkgpout0ctrlFieldAuxsrcEnumOtp_clk2fc                      RegisterClkgpout0ctrlFieldAuxsrcEnumType = 0xe

	RegisterClkgpout0ctrlFieldAuxsrcShift = 5
	RegisterClkgpout0ctrlFieldAuxsrcMask  = 0x1e0
)

// GetAuxsrc Selects the auxiliary clock source, will glitch when switching
func (r *RegisterClkgpout0ctrlType) GetAuxsrc() RegisterClkgpout0ctrlFieldAuxsrcEnumType {
	return RegisterClkgpout0ctrlFieldAuxsrcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout0ctrlFieldAuxsrcMask) >> RegisterClkgpout0ctrlFieldAuxsrcShift)
}

// SetAuxsrc Selects the auxiliary clock source, will glitch when switching
func (r *RegisterClkgpout0ctrlType) SetAuxsrc(value RegisterClkgpout0ctrlFieldAuxsrcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkgpout0ctrlFieldAuxsrcMask)|(uint32(value)<<RegisterClkgpout0ctrlFieldAuxsrcShift))
}

const (
	RegisterClkgpout0ctrlFieldKillShift = 10
	RegisterClkgpout0ctrlFieldKillMask  = 0x400
)

// GetKill Asynchronously kills the clock generator, enable must be set low before deasserting kill
func (r *RegisterClkgpout0ctrlType) GetKill() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout0ctrlFieldKillMask) != 0
}

// SetKill Asynchronously kills the clock generator, enable must be set low before deasserting kill
func (r *RegisterClkgpout0ctrlType) SetKill(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkgpout0ctrlFieldKillMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkgpout0ctrlFieldKillMask)
	}
}

const (
	RegisterClkgpout0ctrlFieldEnableShift = 11
	RegisterClkgpout0ctrlFieldEnableMask  = 0x800
)

// GetEnable Starts and stops the clock generator cleanly
func (r *RegisterClkgpout0ctrlType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout0ctrlFieldEnableMask) != 0
}

// SetEnable Starts and stops the clock generator cleanly
func (r *RegisterClkgpout0ctrlType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkgpout0ctrlFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkgpout0ctrlFieldEnableMask)
	}
}

const (
	RegisterClkgpout0ctrlFieldDc50Shift = 12
	RegisterClkgpout0ctrlFieldDc50Mask  = 0x1000
)

// GetDc50 Enables duty cycle correction for odd divisors, can be changed on-the-fly
func (r *RegisterClkgpout0ctrlType) GetDc50() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout0ctrlFieldDc50Mask) != 0
}

// SetDc50 Enables duty cycle correction for odd divisors, can be changed on-the-fly
func (r *RegisterClkgpout0ctrlType) SetDc50(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkgpout0ctrlFieldDc50Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkgpout0ctrlFieldDc50Mask)
	}
}

const (
	RegisterClkgpout0ctrlFieldPhaseShift = 16
	RegisterClkgpout0ctrlFieldPhaseMask  = 0x30000
)

// GetPhase This delays the enable signal by up to 3 cycles of the input clock This must be set before the clock is enabled to have any effect
func (r *RegisterClkgpout0ctrlType) GetPhase() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout0ctrlFieldPhaseMask) >> RegisterClkgpout0ctrlFieldPhaseShift)
}

// SetPhase This delays the enable signal by up to 3 cycles of the input clock This must be set before the clock is enabled to have any effect
func (r *RegisterClkgpout0ctrlType) SetPhase(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkgpout0ctrlFieldPhaseMask)|(uint32(value)<<RegisterClkgpout0ctrlFieldPhaseShift))
}

const (
	RegisterClkgpout0ctrlFieldNudgeShift = 20
	RegisterClkgpout0ctrlFieldNudgeMask  = 0x100000
)

// GetNudge An edge on this signal shifts the phase of the output by 1 cycle of the input clock This can be done at any time
func (r *RegisterClkgpout0ctrlType) GetNudge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout0ctrlFieldNudgeMask) != 0
}

// SetNudge An edge on this signal shifts the phase of the output by 1 cycle of the input clock This can be done at any time
func (r *RegisterClkgpout0ctrlType) SetNudge(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkgpout0ctrlFieldNudgeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkgpout0ctrlFieldNudgeMask)
	}
}

const (
	RegisterClkgpout0ctrlFieldEnabledShift = 28
	RegisterClkgpout0ctrlFieldEnabledMask  = 0x10000000
)

// GetEnabled clock generator is enabled
func (r *RegisterClkgpout0ctrlType) GetEnabled() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout0ctrlFieldEnabledMask) != 0
}

type RegisterClkgpout0divType uint32

func (r *RegisterClkgpout0divType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkgpout0divType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkgpout0divType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkgpout0divType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkgpout0divType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkgpout0divFieldFracShift = 0
	RegisterClkgpout0divFieldFracMask  = 0xffff
)

// GetFrac Fractional component of the divisor, can be changed on-the-fly
func (r *RegisterClkgpout0divType) GetFrac() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout0divFieldFracMask) >> RegisterClkgpout0divFieldFracShift)
}

// SetFrac Fractional component of the divisor, can be changed on-the-fly
func (r *RegisterClkgpout0divType) SetFrac(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkgpout0divFieldFracMask)|(uint32(value)<<RegisterClkgpout0divFieldFracShift))
}

const (
	RegisterClkgpout0divFieldIntShift = 16
	RegisterClkgpout0divFieldIntMask  = 0xffff0000
)

// GetInt Integer part of clock divisor, 0 -> max+1, can be changed on-the-fly
func (r *RegisterClkgpout0divType) GetInt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout0divFieldIntMask) >> RegisterClkgpout0divFieldIntShift)
}

// SetInt Integer part of clock divisor, 0 -> max+1, can be changed on-the-fly
func (r *RegisterClkgpout0divType) SetInt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkgpout0divFieldIntMask)|(uint32(value)<<RegisterClkgpout0divFieldIntShift))
}

// RegisterClkgpout0selectedType Indicates which src is currently selected (one-hot)
type RegisterClkgpout0selectedType uint32

func (r *RegisterClkgpout0selectedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkgpout0selectedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkgpout0selectedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkgpout0selectedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkgpout0selectedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkgpout0selectedFieldClkgpout0selectedShift = 0
	RegisterClkgpout0selectedFieldClkgpout0selectedMask  = 0x1
)

// GetClkgpout0selected This slice does not have a glitchless mux (only the AUX_SRC field is present, not SRC) so this register is hardwired to 0x1.
func (r *RegisterClkgpout0selectedType) GetClkgpout0selected() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout0selectedFieldClkgpout0selectedMask) != 0
}

// RegisterClkgpout1ctrlType Clock control, can be changed on-the-fly (except for auxsrc)
type RegisterClkgpout1ctrlType uint32

func (r *RegisterClkgpout1ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkgpout1ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkgpout1ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkgpout1ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkgpout1ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterClkgpout1ctrlFieldAuxsrcEnumType uint8

const (
	RegisterClkgpout1ctrlFieldAuxsrcEnumClksrc_pll_sys                  RegisterClkgpout1ctrlFieldAuxsrcEnumType = 0x0
	RegisterClkgpout1ctrlFieldAuxsrcEnumClksrc_gpin0                    RegisterClkgpout1ctrlFieldAuxsrcEnumType = 0x1
	RegisterClkgpout1ctrlFieldAuxsrcEnumClksrc_gpin1                    RegisterClkgpout1ctrlFieldAuxsrcEnumType = 0x2
	RegisterClkgpout1ctrlFieldAuxsrcEnumClksrc_pll_usb                  RegisterClkgpout1ctrlFieldAuxsrcEnumType = 0x3
	RegisterClkgpout1ctrlFieldAuxsrcEnumClksrc_pll_usb_primary_ref_opcg RegisterClkgpout1ctrlFieldAuxsrcEnumType = 0x4
	RegisterClkgpout1ctrlFieldAuxsrcEnumRosc_clksrc                     RegisterClkgpout1ctrlFieldAuxsrcEnumType = 0x5
	RegisterClkgpout1ctrlFieldAuxsrcEnumXosc_clksrc                     RegisterClkgpout1ctrlFieldAuxsrcEnumType = 0x6
	RegisterClkgpout1ctrlFieldAuxsrcEnumLposc_clksrc                    RegisterClkgpout1ctrlFieldAuxsrcEnumType = 0x7
	RegisterClkgpout1ctrlFieldAuxsrcEnumClk_sys                         RegisterClkgpout1ctrlFieldAuxsrcEnumType = 0x8
	RegisterClkgpout1ctrlFieldAuxsrcEnumClk_usb                         RegisterClkgpout1ctrlFieldAuxsrcEnumType = 0x9
	RegisterClkgpout1ctrlFieldAuxsrcEnumClk_adc                         RegisterClkgpout1ctrlFieldAuxsrcEnumType = 0xa
	RegisterClkgpout1ctrlFieldAuxsrcEnumClk_ref                         RegisterClkgpout1ctrlFieldAuxsrcEnumType = 0xb
	RegisterClkgpout1ctrlFieldAuxsrcEnumClk_peri                        RegisterClkgpout1ctrlFieldAuxsrcEnumType = 0xc
	RegisterClkgpout1ctrlFieldAuxsrcEnumClk_hstx                        RegisterClkgpout1ctrlFieldAuxsrcEnumType = 0xd
	RegisterClkgpout1ctrlFieldAuxsrcEnumOtp_clk2fc                      RegisterClkgpout1ctrlFieldAuxsrcEnumType = 0xe

	RegisterClkgpout1ctrlFieldAuxsrcShift = 5
	RegisterClkgpout1ctrlFieldAuxsrcMask  = 0x1e0
)

// GetAuxsrc Selects the auxiliary clock source, will glitch when switching
func (r *RegisterClkgpout1ctrlType) GetAuxsrc() RegisterClkgpout1ctrlFieldAuxsrcEnumType {
	return RegisterClkgpout1ctrlFieldAuxsrcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout1ctrlFieldAuxsrcMask) >> RegisterClkgpout1ctrlFieldAuxsrcShift)
}

// SetAuxsrc Selects the auxiliary clock source, will glitch when switching
func (r *RegisterClkgpout1ctrlType) SetAuxsrc(value RegisterClkgpout1ctrlFieldAuxsrcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkgpout1ctrlFieldAuxsrcMask)|(uint32(value)<<RegisterClkgpout1ctrlFieldAuxsrcShift))
}

const (
	RegisterClkgpout1ctrlFieldKillShift = 10
	RegisterClkgpout1ctrlFieldKillMask  = 0x400
)

// GetKill Asynchronously kills the clock generator, enable must be set low before deasserting kill
func (r *RegisterClkgpout1ctrlType) GetKill() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout1ctrlFieldKillMask) != 0
}

// SetKill Asynchronously kills the clock generator, enable must be set low before deasserting kill
func (r *RegisterClkgpout1ctrlType) SetKill(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkgpout1ctrlFieldKillMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkgpout1ctrlFieldKillMask)
	}
}

const (
	RegisterClkgpout1ctrlFieldEnableShift = 11
	RegisterClkgpout1ctrlFieldEnableMask  = 0x800
)

// GetEnable Starts and stops the clock generator cleanly
func (r *RegisterClkgpout1ctrlType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout1ctrlFieldEnableMask) != 0
}

// SetEnable Starts and stops the clock generator cleanly
func (r *RegisterClkgpout1ctrlType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkgpout1ctrlFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkgpout1ctrlFieldEnableMask)
	}
}

const (
	RegisterClkgpout1ctrlFieldDc50Shift = 12
	RegisterClkgpout1ctrlFieldDc50Mask  = 0x1000
)

// GetDc50 Enables duty cycle correction for odd divisors, can be changed on-the-fly
func (r *RegisterClkgpout1ctrlType) GetDc50() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout1ctrlFieldDc50Mask) != 0
}

// SetDc50 Enables duty cycle correction for odd divisors, can be changed on-the-fly
func (r *RegisterClkgpout1ctrlType) SetDc50(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkgpout1ctrlFieldDc50Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkgpout1ctrlFieldDc50Mask)
	}
}

const (
	RegisterClkgpout1ctrlFieldPhaseShift = 16
	RegisterClkgpout1ctrlFieldPhaseMask  = 0x30000
)

// GetPhase This delays the enable signal by up to 3 cycles of the input clock This must be set before the clock is enabled to have any effect
func (r *RegisterClkgpout1ctrlType) GetPhase() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout1ctrlFieldPhaseMask) >> RegisterClkgpout1ctrlFieldPhaseShift)
}

// SetPhase This delays the enable signal by up to 3 cycles of the input clock This must be set before the clock is enabled to have any effect
func (r *RegisterClkgpout1ctrlType) SetPhase(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkgpout1ctrlFieldPhaseMask)|(uint32(value)<<RegisterClkgpout1ctrlFieldPhaseShift))
}

const (
	RegisterClkgpout1ctrlFieldNudgeShift = 20
	RegisterClkgpout1ctrlFieldNudgeMask  = 0x100000
)

// GetNudge An edge on this signal shifts the phase of the output by 1 cycle of the input clock This can be done at any time
func (r *RegisterClkgpout1ctrlType) GetNudge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout1ctrlFieldNudgeMask) != 0
}

// SetNudge An edge on this signal shifts the phase of the output by 1 cycle of the input clock This can be done at any time
func (r *RegisterClkgpout1ctrlType) SetNudge(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkgpout1ctrlFieldNudgeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkgpout1ctrlFieldNudgeMask)
	}
}

const (
	RegisterClkgpout1ctrlFieldEnabledShift = 28
	RegisterClkgpout1ctrlFieldEnabledMask  = 0x10000000
)

// GetEnabled clock generator is enabled
func (r *RegisterClkgpout1ctrlType) GetEnabled() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout1ctrlFieldEnabledMask) != 0
}

type RegisterClkgpout1divType uint32

func (r *RegisterClkgpout1divType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkgpout1divType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkgpout1divType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkgpout1divType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkgpout1divType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkgpout1divFieldFracShift = 0
	RegisterClkgpout1divFieldFracMask  = 0xffff
)

// GetFrac Fractional component of the divisor, can be changed on-the-fly
func (r *RegisterClkgpout1divType) GetFrac() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout1divFieldFracMask) >> RegisterClkgpout1divFieldFracShift)
}

// SetFrac Fractional component of the divisor, can be changed on-the-fly
func (r *RegisterClkgpout1divType) SetFrac(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkgpout1divFieldFracMask)|(uint32(value)<<RegisterClkgpout1divFieldFracShift))
}

const (
	RegisterClkgpout1divFieldIntShift = 16
	RegisterClkgpout1divFieldIntMask  = 0xffff0000
)

// GetInt Integer part of clock divisor, 0 -> max+1, can be changed on-the-fly
func (r *RegisterClkgpout1divType) GetInt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout1divFieldIntMask) >> RegisterClkgpout1divFieldIntShift)
}

// SetInt Integer part of clock divisor, 0 -> max+1, can be changed on-the-fly
func (r *RegisterClkgpout1divType) SetInt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkgpout1divFieldIntMask)|(uint32(value)<<RegisterClkgpout1divFieldIntShift))
}

// RegisterClkgpout1selectedType Indicates which src is currently selected (one-hot)
type RegisterClkgpout1selectedType uint32

func (r *RegisterClkgpout1selectedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkgpout1selectedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkgpout1selectedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkgpout1selectedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkgpout1selectedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkgpout1selectedFieldClkgpout1selectedShift = 0
	RegisterClkgpout1selectedFieldClkgpout1selectedMask  = 0x1
)

// GetClkgpout1selected This slice does not have a glitchless mux (only the AUX_SRC field is present, not SRC) so this register is hardwired to 0x1.
func (r *RegisterClkgpout1selectedType) GetClkgpout1selected() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout1selectedFieldClkgpout1selectedMask) != 0
}

// RegisterClkgpout2ctrlType Clock control, can be changed on-the-fly (except for auxsrc)
type RegisterClkgpout2ctrlType uint32

func (r *RegisterClkgpout2ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkgpout2ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkgpout2ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkgpout2ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkgpout2ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterClkgpout2ctrlFieldAuxsrcEnumType uint8

const (
	RegisterClkgpout2ctrlFieldAuxsrcEnumClksrc_pll_sys                  RegisterClkgpout2ctrlFieldAuxsrcEnumType = 0x0
	RegisterClkgpout2ctrlFieldAuxsrcEnumClksrc_gpin0                    RegisterClkgpout2ctrlFieldAuxsrcEnumType = 0x1
	RegisterClkgpout2ctrlFieldAuxsrcEnumClksrc_gpin1                    RegisterClkgpout2ctrlFieldAuxsrcEnumType = 0x2
	RegisterClkgpout2ctrlFieldAuxsrcEnumClksrc_pll_usb                  RegisterClkgpout2ctrlFieldAuxsrcEnumType = 0x3
	RegisterClkgpout2ctrlFieldAuxsrcEnumClksrc_pll_usb_primary_ref_opcg RegisterClkgpout2ctrlFieldAuxsrcEnumType = 0x4
	RegisterClkgpout2ctrlFieldAuxsrcEnumRosc_clksrc_ph                  RegisterClkgpout2ctrlFieldAuxsrcEnumType = 0x5
	RegisterClkgpout2ctrlFieldAuxsrcEnumXosc_clksrc                     RegisterClkgpout2ctrlFieldAuxsrcEnumType = 0x6
	RegisterClkgpout2ctrlFieldAuxsrcEnumLposc_clksrc                    RegisterClkgpout2ctrlFieldAuxsrcEnumType = 0x7
	RegisterClkgpout2ctrlFieldAuxsrcEnumClk_sys                         RegisterClkgpout2ctrlFieldAuxsrcEnumType = 0x8
	RegisterClkgpout2ctrlFieldAuxsrcEnumClk_usb                         RegisterClkgpout2ctrlFieldAuxsrcEnumType = 0x9
	RegisterClkgpout2ctrlFieldAuxsrcEnumClk_adc                         RegisterClkgpout2ctrlFieldAuxsrcEnumType = 0xa
	RegisterClkgpout2ctrlFieldAuxsrcEnumClk_ref                         RegisterClkgpout2ctrlFieldAuxsrcEnumType = 0xb
	RegisterClkgpout2ctrlFieldAuxsrcEnumClk_peri                        RegisterClkgpout2ctrlFieldAuxsrcEnumType = 0xc
	RegisterClkgpout2ctrlFieldAuxsrcEnumClk_hstx                        RegisterClkgpout2ctrlFieldAuxsrcEnumType = 0xd
	RegisterClkgpout2ctrlFieldAuxsrcEnumOtp_clk2fc                      RegisterClkgpout2ctrlFieldAuxsrcEnumType = 0xe

	RegisterClkgpout2ctrlFieldAuxsrcShift = 5
	RegisterClkgpout2ctrlFieldAuxsrcMask  = 0x1e0
)

// GetAuxsrc Selects the auxiliary clock source, will glitch when switching
func (r *RegisterClkgpout2ctrlType) GetAuxsrc() RegisterClkgpout2ctrlFieldAuxsrcEnumType {
	return RegisterClkgpout2ctrlFieldAuxsrcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout2ctrlFieldAuxsrcMask) >> RegisterClkgpout2ctrlFieldAuxsrcShift)
}

// SetAuxsrc Selects the auxiliary clock source, will glitch when switching
func (r *RegisterClkgpout2ctrlType) SetAuxsrc(value RegisterClkgpout2ctrlFieldAuxsrcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkgpout2ctrlFieldAuxsrcMask)|(uint32(value)<<RegisterClkgpout2ctrlFieldAuxsrcShift))
}

const (
	RegisterClkgpout2ctrlFieldKillShift = 10
	RegisterClkgpout2ctrlFieldKillMask  = 0x400
)

// GetKill Asynchronously kills the clock generator, enable must be set low before deasserting kill
func (r *RegisterClkgpout2ctrlType) GetKill() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout2ctrlFieldKillMask) != 0
}

// SetKill Asynchronously kills the clock generator, enable must be set low before deasserting kill
func (r *RegisterClkgpout2ctrlType) SetKill(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkgpout2ctrlFieldKillMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkgpout2ctrlFieldKillMask)
	}
}

const (
	RegisterClkgpout2ctrlFieldEnableShift = 11
	RegisterClkgpout2ctrlFieldEnableMask  = 0x800
)

// GetEnable Starts and stops the clock generator cleanly
func (r *RegisterClkgpout2ctrlType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout2ctrlFieldEnableMask) != 0
}

// SetEnable Starts and stops the clock generator cleanly
func (r *RegisterClkgpout2ctrlType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkgpout2ctrlFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkgpout2ctrlFieldEnableMask)
	}
}

const (
	RegisterClkgpout2ctrlFieldDc50Shift = 12
	RegisterClkgpout2ctrlFieldDc50Mask  = 0x1000
)

// GetDc50 Enables duty cycle correction for odd divisors, can be changed on-the-fly
func (r *RegisterClkgpout2ctrlType) GetDc50() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout2ctrlFieldDc50Mask) != 0
}

// SetDc50 Enables duty cycle correction for odd divisors, can be changed on-the-fly
func (r *RegisterClkgpout2ctrlType) SetDc50(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkgpout2ctrlFieldDc50Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkgpout2ctrlFieldDc50Mask)
	}
}

const (
	RegisterClkgpout2ctrlFieldPhaseShift = 16
	RegisterClkgpout2ctrlFieldPhaseMask  = 0x30000
)

// GetPhase This delays the enable signal by up to 3 cycles of the input clock This must be set before the clock is enabled to have any effect
func (r *RegisterClkgpout2ctrlType) GetPhase() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout2ctrlFieldPhaseMask) >> RegisterClkgpout2ctrlFieldPhaseShift)
}

// SetPhase This delays the enable signal by up to 3 cycles of the input clock This must be set before the clock is enabled to have any effect
func (r *RegisterClkgpout2ctrlType) SetPhase(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkgpout2ctrlFieldPhaseMask)|(uint32(value)<<RegisterClkgpout2ctrlFieldPhaseShift))
}

const (
	RegisterClkgpout2ctrlFieldNudgeShift = 20
	RegisterClkgpout2ctrlFieldNudgeMask  = 0x100000
)

// GetNudge An edge on this signal shifts the phase of the output by 1 cycle of the input clock This can be done at any time
func (r *RegisterClkgpout2ctrlType) GetNudge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout2ctrlFieldNudgeMask) != 0
}

// SetNudge An edge on this signal shifts the phase of the output by 1 cycle of the input clock This can be done at any time
func (r *RegisterClkgpout2ctrlType) SetNudge(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkgpout2ctrlFieldNudgeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkgpout2ctrlFieldNudgeMask)
	}
}

const (
	RegisterClkgpout2ctrlFieldEnabledShift = 28
	RegisterClkgpout2ctrlFieldEnabledMask  = 0x10000000
)

// GetEnabled clock generator is enabled
func (r *RegisterClkgpout2ctrlType) GetEnabled() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout2ctrlFieldEnabledMask) != 0
}

type RegisterClkgpout2divType uint32

func (r *RegisterClkgpout2divType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkgpout2divType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkgpout2divType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkgpout2divType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkgpout2divType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkgpout2divFieldFracShift = 0
	RegisterClkgpout2divFieldFracMask  = 0xffff
)

// GetFrac Fractional component of the divisor, can be changed on-the-fly
func (r *RegisterClkgpout2divType) GetFrac() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout2divFieldFracMask) >> RegisterClkgpout2divFieldFracShift)
}

// SetFrac Fractional component of the divisor, can be changed on-the-fly
func (r *RegisterClkgpout2divType) SetFrac(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkgpout2divFieldFracMask)|(uint32(value)<<RegisterClkgpout2divFieldFracShift))
}

const (
	RegisterClkgpout2divFieldIntShift = 16
	RegisterClkgpout2divFieldIntMask  = 0xffff0000
)

// GetInt Integer part of clock divisor, 0 -> max+1, can be changed on-the-fly
func (r *RegisterClkgpout2divType) GetInt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout2divFieldIntMask) >> RegisterClkgpout2divFieldIntShift)
}

// SetInt Integer part of clock divisor, 0 -> max+1, can be changed on-the-fly
func (r *RegisterClkgpout2divType) SetInt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkgpout2divFieldIntMask)|(uint32(value)<<RegisterClkgpout2divFieldIntShift))
}

// RegisterClkgpout2selectedType Indicates which src is currently selected (one-hot)
type RegisterClkgpout2selectedType uint32

func (r *RegisterClkgpout2selectedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkgpout2selectedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkgpout2selectedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkgpout2selectedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkgpout2selectedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkgpout2selectedFieldClkgpout2selectedShift = 0
	RegisterClkgpout2selectedFieldClkgpout2selectedMask  = 0x1
)

// GetClkgpout2selected This slice does not have a glitchless mux (only the AUX_SRC field is present, not SRC) so this register is hardwired to 0x1.
func (r *RegisterClkgpout2selectedType) GetClkgpout2selected() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout2selectedFieldClkgpout2selectedMask) != 0
}

// RegisterClkgpout3ctrlType Clock control, can be changed on-the-fly (except for auxsrc)
type RegisterClkgpout3ctrlType uint32

func (r *RegisterClkgpout3ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkgpout3ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkgpout3ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkgpout3ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkgpout3ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterClkgpout3ctrlFieldAuxsrcEnumType uint8

const (
	RegisterClkgpout3ctrlFieldAuxsrcEnumClksrc_pll_sys                  RegisterClkgpout3ctrlFieldAuxsrcEnumType = 0x0
	RegisterClkgpout3ctrlFieldAuxsrcEnumClksrc_gpin0                    RegisterClkgpout3ctrlFieldAuxsrcEnumType = 0x1
	RegisterClkgpout3ctrlFieldAuxsrcEnumClksrc_gpin1                    RegisterClkgpout3ctrlFieldAuxsrcEnumType = 0x2
	RegisterClkgpout3ctrlFieldAuxsrcEnumClksrc_pll_usb                  RegisterClkgpout3ctrlFieldAuxsrcEnumType = 0x3
	RegisterClkgpout3ctrlFieldAuxsrcEnumClksrc_pll_usb_primary_ref_opcg RegisterClkgpout3ctrlFieldAuxsrcEnumType = 0x4
	RegisterClkgpout3ctrlFieldAuxsrcEnumRosc_clksrc_ph                  RegisterClkgpout3ctrlFieldAuxsrcEnumType = 0x5
	RegisterClkgpout3ctrlFieldAuxsrcEnumXosc_clksrc                     RegisterClkgpout3ctrlFieldAuxsrcEnumType = 0x6
	RegisterClkgpout3ctrlFieldAuxsrcEnumLposc_clksrc                    RegisterClkgpout3ctrlFieldAuxsrcEnumType = 0x7
	RegisterClkgpout3ctrlFieldAuxsrcEnumClk_sys                         RegisterClkgpout3ctrlFieldAuxsrcEnumType = 0x8
	RegisterClkgpout3ctrlFieldAuxsrcEnumClk_usb                         RegisterClkgpout3ctrlFieldAuxsrcEnumType = 0x9
	RegisterClkgpout3ctrlFieldAuxsrcEnumClk_adc                         RegisterClkgpout3ctrlFieldAuxsrcEnumType = 0xa
	RegisterClkgpout3ctrlFieldAuxsrcEnumClk_ref                         RegisterClkgpout3ctrlFieldAuxsrcEnumType = 0xb
	RegisterClkgpout3ctrlFieldAuxsrcEnumClk_peri                        RegisterClkgpout3ctrlFieldAuxsrcEnumType = 0xc
	RegisterClkgpout3ctrlFieldAuxsrcEnumClk_hstx                        RegisterClkgpout3ctrlFieldAuxsrcEnumType = 0xd
	RegisterClkgpout3ctrlFieldAuxsrcEnumOtp_clk2fc                      RegisterClkgpout3ctrlFieldAuxsrcEnumType = 0xe

	RegisterClkgpout3ctrlFieldAuxsrcShift = 5
	RegisterClkgpout3ctrlFieldAuxsrcMask  = 0x1e0
)

// GetAuxsrc Selects the auxiliary clock source, will glitch when switching
func (r *RegisterClkgpout3ctrlType) GetAuxsrc() RegisterClkgpout3ctrlFieldAuxsrcEnumType {
	return RegisterClkgpout3ctrlFieldAuxsrcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout3ctrlFieldAuxsrcMask) >> RegisterClkgpout3ctrlFieldAuxsrcShift)
}

// SetAuxsrc Selects the auxiliary clock source, will glitch when switching
func (r *RegisterClkgpout3ctrlType) SetAuxsrc(value RegisterClkgpout3ctrlFieldAuxsrcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkgpout3ctrlFieldAuxsrcMask)|(uint32(value)<<RegisterClkgpout3ctrlFieldAuxsrcShift))
}

const (
	RegisterClkgpout3ctrlFieldKillShift = 10
	RegisterClkgpout3ctrlFieldKillMask  = 0x400
)

// GetKill Asynchronously kills the clock generator, enable must be set low before deasserting kill
func (r *RegisterClkgpout3ctrlType) GetKill() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout3ctrlFieldKillMask) != 0
}

// SetKill Asynchronously kills the clock generator, enable must be set low before deasserting kill
func (r *RegisterClkgpout3ctrlType) SetKill(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkgpout3ctrlFieldKillMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkgpout3ctrlFieldKillMask)
	}
}

const (
	RegisterClkgpout3ctrlFieldEnableShift = 11
	RegisterClkgpout3ctrlFieldEnableMask  = 0x800
)

// GetEnable Starts and stops the clock generator cleanly
func (r *RegisterClkgpout3ctrlType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout3ctrlFieldEnableMask) != 0
}

// SetEnable Starts and stops the clock generator cleanly
func (r *RegisterClkgpout3ctrlType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkgpout3ctrlFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkgpout3ctrlFieldEnableMask)
	}
}

const (
	RegisterClkgpout3ctrlFieldDc50Shift = 12
	RegisterClkgpout3ctrlFieldDc50Mask  = 0x1000
)

// GetDc50 Enables duty cycle correction for odd divisors, can be changed on-the-fly
func (r *RegisterClkgpout3ctrlType) GetDc50() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout3ctrlFieldDc50Mask) != 0
}

// SetDc50 Enables duty cycle correction for odd divisors, can be changed on-the-fly
func (r *RegisterClkgpout3ctrlType) SetDc50(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkgpout3ctrlFieldDc50Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkgpout3ctrlFieldDc50Mask)
	}
}

const (
	RegisterClkgpout3ctrlFieldPhaseShift = 16
	RegisterClkgpout3ctrlFieldPhaseMask  = 0x30000
)

// GetPhase This delays the enable signal by up to 3 cycles of the input clock This must be set before the clock is enabled to have any effect
func (r *RegisterClkgpout3ctrlType) GetPhase() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout3ctrlFieldPhaseMask) >> RegisterClkgpout3ctrlFieldPhaseShift)
}

// SetPhase This delays the enable signal by up to 3 cycles of the input clock This must be set before the clock is enabled to have any effect
func (r *RegisterClkgpout3ctrlType) SetPhase(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkgpout3ctrlFieldPhaseMask)|(uint32(value)<<RegisterClkgpout3ctrlFieldPhaseShift))
}

const (
	RegisterClkgpout3ctrlFieldNudgeShift = 20
	RegisterClkgpout3ctrlFieldNudgeMask  = 0x100000
)

// GetNudge An edge on this signal shifts the phase of the output by 1 cycle of the input clock This can be done at any time
func (r *RegisterClkgpout3ctrlType) GetNudge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout3ctrlFieldNudgeMask) != 0
}

// SetNudge An edge on this signal shifts the phase of the output by 1 cycle of the input clock This can be done at any time
func (r *RegisterClkgpout3ctrlType) SetNudge(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkgpout3ctrlFieldNudgeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkgpout3ctrlFieldNudgeMask)
	}
}

const (
	RegisterClkgpout3ctrlFieldEnabledShift = 28
	RegisterClkgpout3ctrlFieldEnabledMask  = 0x10000000
)

// GetEnabled clock generator is enabled
func (r *RegisterClkgpout3ctrlType) GetEnabled() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout3ctrlFieldEnabledMask) != 0
}

type RegisterClkgpout3divType uint32

func (r *RegisterClkgpout3divType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkgpout3divType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkgpout3divType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkgpout3divType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkgpout3divType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkgpout3divFieldFracShift = 0
	RegisterClkgpout3divFieldFracMask  = 0xffff
)

// GetFrac Fractional component of the divisor, can be changed on-the-fly
func (r *RegisterClkgpout3divType) GetFrac() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout3divFieldFracMask) >> RegisterClkgpout3divFieldFracShift)
}

// SetFrac Fractional component of the divisor, can be changed on-the-fly
func (r *RegisterClkgpout3divType) SetFrac(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkgpout3divFieldFracMask)|(uint32(value)<<RegisterClkgpout3divFieldFracShift))
}

const (
	RegisterClkgpout3divFieldIntShift = 16
	RegisterClkgpout3divFieldIntMask  = 0xffff0000
)

// GetInt Integer part of clock divisor, 0 -> max+1, can be changed on-the-fly
func (r *RegisterClkgpout3divType) GetInt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout3divFieldIntMask) >> RegisterClkgpout3divFieldIntShift)
}

// SetInt Integer part of clock divisor, 0 -> max+1, can be changed on-the-fly
func (r *RegisterClkgpout3divType) SetInt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkgpout3divFieldIntMask)|(uint32(value)<<RegisterClkgpout3divFieldIntShift))
}

// RegisterClkgpout3selectedType Indicates which src is currently selected (one-hot)
type RegisterClkgpout3selectedType uint32

func (r *RegisterClkgpout3selectedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkgpout3selectedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkgpout3selectedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkgpout3selectedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkgpout3selectedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkgpout3selectedFieldClkgpout3selectedShift = 0
	RegisterClkgpout3selectedFieldClkgpout3selectedMask  = 0x1
)

// GetClkgpout3selected This slice does not have a glitchless mux (only the AUX_SRC field is present, not SRC) so this register is hardwired to 0x1.
func (r *RegisterClkgpout3selectedType) GetClkgpout3selected() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkgpout3selectedFieldClkgpout3selectedMask) != 0
}

// RegisterClkrefctrlType Clock control, can be changed on-the-fly (except for auxsrc)
type RegisterClkrefctrlType uint32

func (r *RegisterClkrefctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkrefctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkrefctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkrefctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkrefctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterClkrefctrlFieldSrcEnumType uint8

const (
	RegisterClkrefctrlFieldSrcEnumRosc_clksrc_ph     RegisterClkrefctrlFieldSrcEnumType = 0x0
	RegisterClkrefctrlFieldSrcEnumClksrc_clk_ref_aux RegisterClkrefctrlFieldSrcEnumType = 0x1
	RegisterClkrefctrlFieldSrcEnumXosc_clksrc        RegisterClkrefctrlFieldSrcEnumType = 0x2
	RegisterClkrefctrlFieldSrcEnumLposc_clksrc       RegisterClkrefctrlFieldSrcEnumType = 0x3

	RegisterClkrefctrlFieldSrcShift = 0
	RegisterClkrefctrlFieldSrcMask  = 0x3
)

// GetSrc Selects the clock source glitchlessly, can be changed on-the-fly
func (r *RegisterClkrefctrlType) GetSrc() RegisterClkrefctrlFieldSrcEnumType {
	return RegisterClkrefctrlFieldSrcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterClkrefctrlFieldSrcMask) >> RegisterClkrefctrlFieldSrcShift)
}

// SetSrc Selects the clock source glitchlessly, can be changed on-the-fly
func (r *RegisterClkrefctrlType) SetSrc(value RegisterClkrefctrlFieldSrcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkrefctrlFieldSrcMask)|(uint32(value)<<RegisterClkrefctrlFieldSrcShift))
}

type RegisterClkrefctrlFieldAuxsrcEnumType uint8

const (
	RegisterClkrefctrlFieldAuxsrcEnumClksrc_pll_usb                  RegisterClkrefctrlFieldAuxsrcEnumType = 0x0
	RegisterClkrefctrlFieldAuxsrcEnumClksrc_gpin0                    RegisterClkrefctrlFieldAuxsrcEnumType = 0x1
	RegisterClkrefctrlFieldAuxsrcEnumClksrc_gpin1                    RegisterClkrefctrlFieldAuxsrcEnumType = 0x2
	RegisterClkrefctrlFieldAuxsrcEnumClksrc_pll_usb_primary_ref_opcg RegisterClkrefctrlFieldAuxsrcEnumType = 0x3

	RegisterClkrefctrlFieldAuxsrcShift = 5
	RegisterClkrefctrlFieldAuxsrcMask  = 0x60
)

// GetAuxsrc Selects the auxiliary clock source, will glitch when switching
func (r *RegisterClkrefctrlType) GetAuxsrc() RegisterClkrefctrlFieldAuxsrcEnumType {
	return RegisterClkrefctrlFieldAuxsrcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterClkrefctrlFieldAuxsrcMask) >> RegisterClkrefctrlFieldAuxsrcShift)
}

// SetAuxsrc Selects the auxiliary clock source, will glitch when switching
func (r *RegisterClkrefctrlType) SetAuxsrc(value RegisterClkrefctrlFieldAuxsrcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkrefctrlFieldAuxsrcMask)|(uint32(value)<<RegisterClkrefctrlFieldAuxsrcShift))
}

type RegisterClkrefdivType uint32

func (r *RegisterClkrefdivType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkrefdivType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkrefdivType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkrefdivType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkrefdivType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkrefdivFieldIntShift = 16
	RegisterClkrefdivFieldIntMask  = 0xff0000
)

// GetInt Integer part of clock divisor, 0 -> max+1, can be changed on-the-fly
func (r *RegisterClkrefdivType) GetInt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkrefdivFieldIntMask) >> RegisterClkrefdivFieldIntShift)
}

// SetInt Integer part of clock divisor, 0 -> max+1, can be changed on-the-fly
func (r *RegisterClkrefdivType) SetInt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkrefdivFieldIntMask)|(uint32(value)<<RegisterClkrefdivFieldIntShift))
}

// RegisterClkrefselectedType Indicates which src is currently selected (one-hot)
type RegisterClkrefselectedType uint32

func (r *RegisterClkrefselectedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkrefselectedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkrefselectedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkrefselectedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkrefselectedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkrefselectedFieldClkrefselectedShift = 0
	RegisterClkrefselectedFieldClkrefselectedMask  = 0xf
)

// GetClkrefselected The glitchless multiplexer does not switch instantaneously (to avoid glitches), so software should poll this register to wait for the switch to complete. This register contains one decoded bit for each of the clock sources enumerated in the CTRL SRC field. At most one of these bits will be set at any time, indicating that clock is currently present at the output of the glitchless mux. Whilst switching is in progress, this register may briefly show all-0s.
func (r *RegisterClkrefselectedType) GetClkrefselected() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkrefselectedFieldClkrefselectedMask) >> RegisterClkrefselectedFieldClkrefselectedShift)
}

// RegisterClksysctrlType Clock control, can be changed on-the-fly (except for auxsrc)
type RegisterClksysctrlType uint32

func (r *RegisterClksysctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClksysctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClksysctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClksysctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClksysctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterClksysctrlFieldSrcEnumType bool

const (
	RegisterClksysctrlFieldSrcEnumClk_ref            RegisterClksysctrlFieldSrcEnumType = false
	RegisterClksysctrlFieldSrcEnumClksrc_clk_sys_aux RegisterClksysctrlFieldSrcEnumType = true

	RegisterClksysctrlFieldSrcShift = 0
	RegisterClksysctrlFieldSrcMask  = 0x1
)

// GetSrc Selects the clock source glitchlessly, can be changed on-the-fly
func (r *RegisterClksysctrlType) GetSrc() RegisterClksysctrlFieldSrcEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClksysctrlFieldSrcMask) != 0
}

// SetSrc Selects the clock source glitchlessly, can be changed on-the-fly
func (r *RegisterClksysctrlType) SetSrc(value RegisterClksysctrlFieldSrcEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClksysctrlFieldSrcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClksysctrlFieldSrcMask)
	}
}

type RegisterClksysctrlFieldAuxsrcEnumType uint8

const (
	RegisterClksysctrlFieldAuxsrcEnumClksrc_pll_sys RegisterClksysctrlFieldAuxsrcEnumType = 0x0
	RegisterClksysctrlFieldAuxsrcEnumClksrc_pll_usb RegisterClksysctrlFieldAuxsrcEnumType = 0x1
	RegisterClksysctrlFieldAuxsrcEnumRosc_clksrc    RegisterClksysctrlFieldAuxsrcEnumType = 0x2
	RegisterClksysctrlFieldAuxsrcEnumXosc_clksrc    RegisterClksysctrlFieldAuxsrcEnumType = 0x3
	RegisterClksysctrlFieldAuxsrcEnumClksrc_gpin0   RegisterClksysctrlFieldAuxsrcEnumType = 0x4
	RegisterClksysctrlFieldAuxsrcEnumClksrc_gpin1   RegisterClksysctrlFieldAuxsrcEnumType = 0x5

	RegisterClksysctrlFieldAuxsrcShift = 5
	RegisterClksysctrlFieldAuxsrcMask  = 0xe0
)

// GetAuxsrc Selects the auxiliary clock source, will glitch when switching
func (r *RegisterClksysctrlType) GetAuxsrc() RegisterClksysctrlFieldAuxsrcEnumType {
	return RegisterClksysctrlFieldAuxsrcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterClksysctrlFieldAuxsrcMask) >> RegisterClksysctrlFieldAuxsrcShift)
}

// SetAuxsrc Selects the auxiliary clock source, will glitch when switching
func (r *RegisterClksysctrlType) SetAuxsrc(value RegisterClksysctrlFieldAuxsrcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClksysctrlFieldAuxsrcMask)|(uint32(value)<<RegisterClksysctrlFieldAuxsrcShift))
}

type RegisterClksysdivType uint32

func (r *RegisterClksysdivType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClksysdivType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClksysdivType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClksysdivType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClksysdivType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClksysdivFieldFracShift = 0
	RegisterClksysdivFieldFracMask  = 0xffff
)

// GetFrac Fractional component of the divisor, can be changed on-the-fly
func (r *RegisterClksysdivType) GetFrac() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterClksysdivFieldFracMask) >> RegisterClksysdivFieldFracShift)
}

// SetFrac Fractional component of the divisor, can be changed on-the-fly
func (r *RegisterClksysdivType) SetFrac(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClksysdivFieldFracMask)|(uint32(value)<<RegisterClksysdivFieldFracShift))
}

const (
	RegisterClksysdivFieldIntShift = 16
	RegisterClksysdivFieldIntMask  = 0xffff0000
)

// GetInt Integer part of clock divisor, 0 -> max+1, can be changed on-the-fly
func (r *RegisterClksysdivType) GetInt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterClksysdivFieldIntMask) >> RegisterClksysdivFieldIntShift)
}

// SetInt Integer part of clock divisor, 0 -> max+1, can be changed on-the-fly
func (r *RegisterClksysdivType) SetInt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClksysdivFieldIntMask)|(uint32(value)<<RegisterClksysdivFieldIntShift))
}

// RegisterClksysselectedType Indicates which src is currently selected (one-hot)
type RegisterClksysselectedType uint32

func (r *RegisterClksysselectedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClksysselectedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClksysselectedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClksysselectedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClksysselectedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClksysselectedFieldClksysselectedShift = 0
	RegisterClksysselectedFieldClksysselectedMask  = 0x3
)

// GetClksysselected The glitchless multiplexer does not switch instantaneously (to avoid glitches), so software should poll this register to wait for the switch to complete. This register contains one decoded bit for each of the clock sources enumerated in the CTRL SRC field. At most one of these bits will be set at any time, indicating that clock is currently present at the output of the glitchless mux. Whilst switching is in progress, this register may briefly show all-0s.
func (r *RegisterClksysselectedType) GetClksysselected() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClksysselectedFieldClksysselectedMask) >> RegisterClksysselectedFieldClksysselectedShift)
}

// RegisterClkperictrlType Clock control, can be changed on-the-fly (except for auxsrc)
type RegisterClkperictrlType uint32

func (r *RegisterClkperictrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkperictrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkperictrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkperictrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkperictrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterClkperictrlFieldAuxsrcEnumType uint8

const (
	RegisterClkperictrlFieldAuxsrcEnumClk_sys        RegisterClkperictrlFieldAuxsrcEnumType = 0x0
	RegisterClkperictrlFieldAuxsrcEnumClksrc_pll_sys RegisterClkperictrlFieldAuxsrcEnumType = 0x1
	RegisterClkperictrlFieldAuxsrcEnumClksrc_pll_usb RegisterClkperictrlFieldAuxsrcEnumType = 0x2
	RegisterClkperictrlFieldAuxsrcEnumRosc_clksrc_ph RegisterClkperictrlFieldAuxsrcEnumType = 0x3
	RegisterClkperictrlFieldAuxsrcEnumXosc_clksrc    RegisterClkperictrlFieldAuxsrcEnumType = 0x4
	RegisterClkperictrlFieldAuxsrcEnumClksrc_gpin0   RegisterClkperictrlFieldAuxsrcEnumType = 0x5
	RegisterClkperictrlFieldAuxsrcEnumClksrc_gpin1   RegisterClkperictrlFieldAuxsrcEnumType = 0x6

	RegisterClkperictrlFieldAuxsrcShift = 5
	RegisterClkperictrlFieldAuxsrcMask  = 0xe0
)

// GetAuxsrc Selects the auxiliary clock source, will glitch when switching
func (r *RegisterClkperictrlType) GetAuxsrc() RegisterClkperictrlFieldAuxsrcEnumType {
	return RegisterClkperictrlFieldAuxsrcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterClkperictrlFieldAuxsrcMask) >> RegisterClkperictrlFieldAuxsrcShift)
}

// SetAuxsrc Selects the auxiliary clock source, will glitch when switching
func (r *RegisterClkperictrlType) SetAuxsrc(value RegisterClkperictrlFieldAuxsrcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkperictrlFieldAuxsrcMask)|(uint32(value)<<RegisterClkperictrlFieldAuxsrcShift))
}

const (
	RegisterClkperictrlFieldKillShift = 10
	RegisterClkperictrlFieldKillMask  = 0x400
)

// GetKill Asynchronously kills the clock generator, enable must be set low before deasserting kill
func (r *RegisterClkperictrlType) GetKill() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkperictrlFieldKillMask) != 0
}

// SetKill Asynchronously kills the clock generator, enable must be set low before deasserting kill
func (r *RegisterClkperictrlType) SetKill(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkperictrlFieldKillMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkperictrlFieldKillMask)
	}
}

const (
	RegisterClkperictrlFieldEnableShift = 11
	RegisterClkperictrlFieldEnableMask  = 0x800
)

// GetEnable Starts and stops the clock generator cleanly
func (r *RegisterClkperictrlType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkperictrlFieldEnableMask) != 0
}

// SetEnable Starts and stops the clock generator cleanly
func (r *RegisterClkperictrlType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkperictrlFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkperictrlFieldEnableMask)
	}
}

const (
	RegisterClkperictrlFieldEnabledShift = 28
	RegisterClkperictrlFieldEnabledMask  = 0x10000000
)

// GetEnabled clock generator is enabled
func (r *RegisterClkperictrlType) GetEnabled() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkperictrlFieldEnabledMask) != 0
}

type RegisterClkperidivType uint32

func (r *RegisterClkperidivType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkperidivType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkperidivType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkperidivType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkperidivType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkperidivFieldIntShift = 16
	RegisterClkperidivFieldIntMask  = 0x30000
)

// GetInt Integer part of clock divisor, 0 -> max+1, can be changed on-the-fly
func (r *RegisterClkperidivType) GetInt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkperidivFieldIntMask) >> RegisterClkperidivFieldIntShift)
}

// SetInt Integer part of clock divisor, 0 -> max+1, can be changed on-the-fly
func (r *RegisterClkperidivType) SetInt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkperidivFieldIntMask)|(uint32(value)<<RegisterClkperidivFieldIntShift))
}

// RegisterClkperiselectedType Indicates which src is currently selected (one-hot)
type RegisterClkperiselectedType uint32

func (r *RegisterClkperiselectedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkperiselectedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkperiselectedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkperiselectedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkperiselectedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkperiselectedFieldClkperiselectedShift = 0
	RegisterClkperiselectedFieldClkperiselectedMask  = 0x1
)

// GetClkperiselected This slice does not have a glitchless mux (only the AUX_SRC field is present, not SRC) so this register is hardwired to 0x1.
func (r *RegisterClkperiselectedType) GetClkperiselected() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkperiselectedFieldClkperiselectedMask) != 0
}

// RegisterClkhstxctrlType Clock control, can be changed on-the-fly (except for auxsrc)
type RegisterClkhstxctrlType uint32

func (r *RegisterClkhstxctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkhstxctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkhstxctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkhstxctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkhstxctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterClkhstxctrlFieldAuxsrcEnumType uint8

const (
	RegisterClkhstxctrlFieldAuxsrcEnumClk_sys        RegisterClkhstxctrlFieldAuxsrcEnumType = 0x0
	RegisterClkhstxctrlFieldAuxsrcEnumClksrc_pll_sys RegisterClkhstxctrlFieldAuxsrcEnumType = 0x1
	RegisterClkhstxctrlFieldAuxsrcEnumClksrc_pll_usb RegisterClkhstxctrlFieldAuxsrcEnumType = 0x2
	RegisterClkhstxctrlFieldAuxsrcEnumClksrc_gpin0   RegisterClkhstxctrlFieldAuxsrcEnumType = 0x3
	RegisterClkhstxctrlFieldAuxsrcEnumClksrc_gpin1   RegisterClkhstxctrlFieldAuxsrcEnumType = 0x4

	RegisterClkhstxctrlFieldAuxsrcShift = 5
	RegisterClkhstxctrlFieldAuxsrcMask  = 0xe0
)

// GetAuxsrc Selects the auxiliary clock source, will glitch when switching
func (r *RegisterClkhstxctrlType) GetAuxsrc() RegisterClkhstxctrlFieldAuxsrcEnumType {
	return RegisterClkhstxctrlFieldAuxsrcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterClkhstxctrlFieldAuxsrcMask) >> RegisterClkhstxctrlFieldAuxsrcShift)
}

// SetAuxsrc Selects the auxiliary clock source, will glitch when switching
func (r *RegisterClkhstxctrlType) SetAuxsrc(value RegisterClkhstxctrlFieldAuxsrcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkhstxctrlFieldAuxsrcMask)|(uint32(value)<<RegisterClkhstxctrlFieldAuxsrcShift))
}

const (
	RegisterClkhstxctrlFieldKillShift = 10
	RegisterClkhstxctrlFieldKillMask  = 0x400
)

// GetKill Asynchronously kills the clock generator, enable must be set low before deasserting kill
func (r *RegisterClkhstxctrlType) GetKill() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkhstxctrlFieldKillMask) != 0
}

// SetKill Asynchronously kills the clock generator, enable must be set low before deasserting kill
func (r *RegisterClkhstxctrlType) SetKill(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkhstxctrlFieldKillMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkhstxctrlFieldKillMask)
	}
}

const (
	RegisterClkhstxctrlFieldEnableShift = 11
	RegisterClkhstxctrlFieldEnableMask  = 0x800
)

// GetEnable Starts and stops the clock generator cleanly
func (r *RegisterClkhstxctrlType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkhstxctrlFieldEnableMask) != 0
}

// SetEnable Starts and stops the clock generator cleanly
func (r *RegisterClkhstxctrlType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkhstxctrlFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkhstxctrlFieldEnableMask)
	}
}

const (
	RegisterClkhstxctrlFieldPhaseShift = 16
	RegisterClkhstxctrlFieldPhaseMask  = 0x30000
)

// GetPhase This delays the enable signal by up to 3 cycles of the input clock This must be set before the clock is enabled to have any effect
func (r *RegisterClkhstxctrlType) GetPhase() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkhstxctrlFieldPhaseMask) >> RegisterClkhstxctrlFieldPhaseShift)
}

// SetPhase This delays the enable signal by up to 3 cycles of the input clock This must be set before the clock is enabled to have any effect
func (r *RegisterClkhstxctrlType) SetPhase(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkhstxctrlFieldPhaseMask)|(uint32(value)<<RegisterClkhstxctrlFieldPhaseShift))
}

const (
	RegisterClkhstxctrlFieldNudgeShift = 20
	RegisterClkhstxctrlFieldNudgeMask  = 0x100000
)

// GetNudge An edge on this signal shifts the phase of the output by 1 cycle of the input clock This can be done at any time
func (r *RegisterClkhstxctrlType) GetNudge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkhstxctrlFieldNudgeMask) != 0
}

// SetNudge An edge on this signal shifts the phase of the output by 1 cycle of the input clock This can be done at any time
func (r *RegisterClkhstxctrlType) SetNudge(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkhstxctrlFieldNudgeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkhstxctrlFieldNudgeMask)
	}
}

const (
	RegisterClkhstxctrlFieldEnabledShift = 28
	RegisterClkhstxctrlFieldEnabledMask  = 0x10000000
)

// GetEnabled clock generator is enabled
func (r *RegisterClkhstxctrlType) GetEnabled() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkhstxctrlFieldEnabledMask) != 0
}

type RegisterClkhstxdivType uint32

func (r *RegisterClkhstxdivType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkhstxdivType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkhstxdivType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkhstxdivType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkhstxdivType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkhstxdivFieldIntShift = 16
	RegisterClkhstxdivFieldIntMask  = 0x30000
)

// GetInt Integer part of clock divisor, 0 -> max+1, can be changed on-the-fly
func (r *RegisterClkhstxdivType) GetInt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkhstxdivFieldIntMask) >> RegisterClkhstxdivFieldIntShift)
}

// SetInt Integer part of clock divisor, 0 -> max+1, can be changed on-the-fly
func (r *RegisterClkhstxdivType) SetInt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkhstxdivFieldIntMask)|(uint32(value)<<RegisterClkhstxdivFieldIntShift))
}

// RegisterClkhstxselectedType Indicates which src is currently selected (one-hot)
type RegisterClkhstxselectedType uint32

func (r *RegisterClkhstxselectedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkhstxselectedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkhstxselectedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkhstxselectedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkhstxselectedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkhstxselectedFieldClkhstxselectedShift = 0
	RegisterClkhstxselectedFieldClkhstxselectedMask  = 0x1
)

// GetClkhstxselected This slice does not have a glitchless mux (only the AUX_SRC field is present, not SRC) so this register is hardwired to 0x1.
func (r *RegisterClkhstxselectedType) GetClkhstxselected() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkhstxselectedFieldClkhstxselectedMask) != 0
}

// RegisterClkusbctrlType Clock control, can be changed on-the-fly (except for auxsrc)
type RegisterClkusbctrlType uint32

func (r *RegisterClkusbctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkusbctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkusbctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkusbctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkusbctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterClkusbctrlFieldAuxsrcEnumType uint8

const (
	RegisterClkusbctrlFieldAuxsrcEnumClksrc_pll_usb RegisterClkusbctrlFieldAuxsrcEnumType = 0x0
	RegisterClkusbctrlFieldAuxsrcEnumClksrc_pll_sys RegisterClkusbctrlFieldAuxsrcEnumType = 0x1
	RegisterClkusbctrlFieldAuxsrcEnumRosc_clksrc_ph RegisterClkusbctrlFieldAuxsrcEnumType = 0x2
	RegisterClkusbctrlFieldAuxsrcEnumXosc_clksrc    RegisterClkusbctrlFieldAuxsrcEnumType = 0x3
	RegisterClkusbctrlFieldAuxsrcEnumClksrc_gpin0   RegisterClkusbctrlFieldAuxsrcEnumType = 0x4
	RegisterClkusbctrlFieldAuxsrcEnumClksrc_gpin1   RegisterClkusbctrlFieldAuxsrcEnumType = 0x5

	RegisterClkusbctrlFieldAuxsrcShift = 5
	RegisterClkusbctrlFieldAuxsrcMask  = 0xe0
)

// GetAuxsrc Selects the auxiliary clock source, will glitch when switching
func (r *RegisterClkusbctrlType) GetAuxsrc() RegisterClkusbctrlFieldAuxsrcEnumType {
	return RegisterClkusbctrlFieldAuxsrcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterClkusbctrlFieldAuxsrcMask) >> RegisterClkusbctrlFieldAuxsrcShift)
}

// SetAuxsrc Selects the auxiliary clock source, will glitch when switching
func (r *RegisterClkusbctrlType) SetAuxsrc(value RegisterClkusbctrlFieldAuxsrcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkusbctrlFieldAuxsrcMask)|(uint32(value)<<RegisterClkusbctrlFieldAuxsrcShift))
}

const (
	RegisterClkusbctrlFieldKillShift = 10
	RegisterClkusbctrlFieldKillMask  = 0x400
)

// GetKill Asynchronously kills the clock generator, enable must be set low before deasserting kill
func (r *RegisterClkusbctrlType) GetKill() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkusbctrlFieldKillMask) != 0
}

// SetKill Asynchronously kills the clock generator, enable must be set low before deasserting kill
func (r *RegisterClkusbctrlType) SetKill(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkusbctrlFieldKillMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkusbctrlFieldKillMask)
	}
}

const (
	RegisterClkusbctrlFieldEnableShift = 11
	RegisterClkusbctrlFieldEnableMask  = 0x800
)

// GetEnable Starts and stops the clock generator cleanly
func (r *RegisterClkusbctrlType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkusbctrlFieldEnableMask) != 0
}

// SetEnable Starts and stops the clock generator cleanly
func (r *RegisterClkusbctrlType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkusbctrlFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkusbctrlFieldEnableMask)
	}
}

const (
	RegisterClkusbctrlFieldPhaseShift = 16
	RegisterClkusbctrlFieldPhaseMask  = 0x30000
)

// GetPhase This delays the enable signal by up to 3 cycles of the input clock This must be set before the clock is enabled to have any effect
func (r *RegisterClkusbctrlType) GetPhase() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkusbctrlFieldPhaseMask) >> RegisterClkusbctrlFieldPhaseShift)
}

// SetPhase This delays the enable signal by up to 3 cycles of the input clock This must be set before the clock is enabled to have any effect
func (r *RegisterClkusbctrlType) SetPhase(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkusbctrlFieldPhaseMask)|(uint32(value)<<RegisterClkusbctrlFieldPhaseShift))
}

const (
	RegisterClkusbctrlFieldNudgeShift = 20
	RegisterClkusbctrlFieldNudgeMask  = 0x100000
)

// GetNudge An edge on this signal shifts the phase of the output by 1 cycle of the input clock This can be done at any time
func (r *RegisterClkusbctrlType) GetNudge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkusbctrlFieldNudgeMask) != 0
}

// SetNudge An edge on this signal shifts the phase of the output by 1 cycle of the input clock This can be done at any time
func (r *RegisterClkusbctrlType) SetNudge(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkusbctrlFieldNudgeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkusbctrlFieldNudgeMask)
	}
}

const (
	RegisterClkusbctrlFieldEnabledShift = 28
	RegisterClkusbctrlFieldEnabledMask  = 0x10000000
)

// GetEnabled clock generator is enabled
func (r *RegisterClkusbctrlType) GetEnabled() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkusbctrlFieldEnabledMask) != 0
}

type RegisterClkusbdivType uint32

func (r *RegisterClkusbdivType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkusbdivType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkusbdivType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkusbdivType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkusbdivType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkusbdivFieldIntShift = 16
	RegisterClkusbdivFieldIntMask  = 0xf0000
)

// GetInt Integer part of clock divisor, 0 -> max+1, can be changed on-the-fly
func (r *RegisterClkusbdivType) GetInt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkusbdivFieldIntMask) >> RegisterClkusbdivFieldIntShift)
}

// SetInt Integer part of clock divisor, 0 -> max+1, can be changed on-the-fly
func (r *RegisterClkusbdivType) SetInt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkusbdivFieldIntMask)|(uint32(value)<<RegisterClkusbdivFieldIntShift))
}

// RegisterClkusbselectedType Indicates which src is currently selected (one-hot)
type RegisterClkusbselectedType uint32

func (r *RegisterClkusbselectedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkusbselectedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkusbselectedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkusbselectedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkusbselectedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkusbselectedFieldClkusbselectedShift = 0
	RegisterClkusbselectedFieldClkusbselectedMask  = 0x1
)

// GetClkusbselected This slice does not have a glitchless mux (only the AUX_SRC field is present, not SRC) so this register is hardwired to 0x1.
func (r *RegisterClkusbselectedType) GetClkusbselected() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkusbselectedFieldClkusbselectedMask) != 0
}

// RegisterClkadcctrlType Clock control, can be changed on-the-fly (except for auxsrc)
type RegisterClkadcctrlType uint32

func (r *RegisterClkadcctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkadcctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkadcctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkadcctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkadcctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterClkadcctrlFieldAuxsrcEnumType uint8

const (
	RegisterClkadcctrlFieldAuxsrcEnumClksrc_pll_usb RegisterClkadcctrlFieldAuxsrcEnumType = 0x0
	RegisterClkadcctrlFieldAuxsrcEnumClksrc_pll_sys RegisterClkadcctrlFieldAuxsrcEnumType = 0x1
	RegisterClkadcctrlFieldAuxsrcEnumRosc_clksrc_ph RegisterClkadcctrlFieldAuxsrcEnumType = 0x2
	RegisterClkadcctrlFieldAuxsrcEnumXosc_clksrc    RegisterClkadcctrlFieldAuxsrcEnumType = 0x3
	RegisterClkadcctrlFieldAuxsrcEnumClksrc_gpin0   RegisterClkadcctrlFieldAuxsrcEnumType = 0x4
	RegisterClkadcctrlFieldAuxsrcEnumClksrc_gpin1   RegisterClkadcctrlFieldAuxsrcEnumType = 0x5

	RegisterClkadcctrlFieldAuxsrcShift = 5
	RegisterClkadcctrlFieldAuxsrcMask  = 0xe0
)

// GetAuxsrc Selects the auxiliary clock source, will glitch when switching
func (r *RegisterClkadcctrlType) GetAuxsrc() RegisterClkadcctrlFieldAuxsrcEnumType {
	return RegisterClkadcctrlFieldAuxsrcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterClkadcctrlFieldAuxsrcMask) >> RegisterClkadcctrlFieldAuxsrcShift)
}

// SetAuxsrc Selects the auxiliary clock source, will glitch when switching
func (r *RegisterClkadcctrlType) SetAuxsrc(value RegisterClkadcctrlFieldAuxsrcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkadcctrlFieldAuxsrcMask)|(uint32(value)<<RegisterClkadcctrlFieldAuxsrcShift))
}

const (
	RegisterClkadcctrlFieldKillShift = 10
	RegisterClkadcctrlFieldKillMask  = 0x400
)

// GetKill Asynchronously kills the clock generator, enable must be set low before deasserting kill
func (r *RegisterClkadcctrlType) GetKill() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkadcctrlFieldKillMask) != 0
}

// SetKill Asynchronously kills the clock generator, enable must be set low before deasserting kill
func (r *RegisterClkadcctrlType) SetKill(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkadcctrlFieldKillMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkadcctrlFieldKillMask)
	}
}

const (
	RegisterClkadcctrlFieldEnableShift = 11
	RegisterClkadcctrlFieldEnableMask  = 0x800
)

// GetEnable Starts and stops the clock generator cleanly
func (r *RegisterClkadcctrlType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkadcctrlFieldEnableMask) != 0
}

// SetEnable Starts and stops the clock generator cleanly
func (r *RegisterClkadcctrlType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkadcctrlFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkadcctrlFieldEnableMask)
	}
}

const (
	RegisterClkadcctrlFieldPhaseShift = 16
	RegisterClkadcctrlFieldPhaseMask  = 0x30000
)

// GetPhase This delays the enable signal by up to 3 cycles of the input clock This must be set before the clock is enabled to have any effect
func (r *RegisterClkadcctrlType) GetPhase() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkadcctrlFieldPhaseMask) >> RegisterClkadcctrlFieldPhaseShift)
}

// SetPhase This delays the enable signal by up to 3 cycles of the input clock This must be set before the clock is enabled to have any effect
func (r *RegisterClkadcctrlType) SetPhase(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkadcctrlFieldPhaseMask)|(uint32(value)<<RegisterClkadcctrlFieldPhaseShift))
}

const (
	RegisterClkadcctrlFieldNudgeShift = 20
	RegisterClkadcctrlFieldNudgeMask  = 0x100000
)

// GetNudge An edge on this signal shifts the phase of the output by 1 cycle of the input clock This can be done at any time
func (r *RegisterClkadcctrlType) GetNudge() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkadcctrlFieldNudgeMask) != 0
}

// SetNudge An edge on this signal shifts the phase of the output by 1 cycle of the input clock This can be done at any time
func (r *RegisterClkadcctrlType) SetNudge(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkadcctrlFieldNudgeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkadcctrlFieldNudgeMask)
	}
}

const (
	RegisterClkadcctrlFieldEnabledShift = 28
	RegisterClkadcctrlFieldEnabledMask  = 0x10000000
)

// GetEnabled clock generator is enabled
func (r *RegisterClkadcctrlType) GetEnabled() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkadcctrlFieldEnabledMask) != 0
}

type RegisterClkadcdivType uint32

func (r *RegisterClkadcdivType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkadcdivType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkadcdivType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkadcdivType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkadcdivType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkadcdivFieldIntShift = 16
	RegisterClkadcdivFieldIntMask  = 0xf0000
)

// GetInt Integer part of clock divisor, 0 -> max+1, can be changed on-the-fly
func (r *RegisterClkadcdivType) GetInt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkadcdivFieldIntMask) >> RegisterClkadcdivFieldIntShift)
}

// SetInt Integer part of clock divisor, 0 -> max+1, can be changed on-the-fly
func (r *RegisterClkadcdivType) SetInt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkadcdivFieldIntMask)|(uint32(value)<<RegisterClkadcdivFieldIntShift))
}

// RegisterClkadcselectedType Indicates which src is currently selected (one-hot)
type RegisterClkadcselectedType uint32

func (r *RegisterClkadcselectedType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkadcselectedType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkadcselectedType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkadcselectedType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkadcselectedType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkadcselectedFieldClkadcselectedShift = 0
	RegisterClkadcselectedFieldClkadcselectedMask  = 0x1
)

// GetClkadcselected This slice does not have a glitchless mux (only the AUX_SRC field is present, not SRC) so this register is hardwired to 0x1.
func (r *RegisterClkadcselectedType) GetClkadcselected() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkadcselectedFieldClkadcselectedMask) != 0
}

type RegisterDftclkxoscctrlType uint32

func (r *RegisterDftclkxoscctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDftclkxoscctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDftclkxoscctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDftclkxoscctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDftclkxoscctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterDftclkxoscctrlFieldSrcEnumType uint8

const (
	RegisterDftclkxoscctrlFieldSrcEnumNull                   RegisterDftclkxoscctrlFieldSrcEnumType = 0x0
	RegisterDftclkxoscctrlFieldSrcEnumClksrc_pll_usb_primary RegisterDftclkxoscctrlFieldSrcEnumType = 0x1
	RegisterDftclkxoscctrlFieldSrcEnumClksrc_gpin0           RegisterDftclkxoscctrlFieldSrcEnumType = 0x2

	RegisterDftclkxoscctrlFieldSrcShift = 0
	RegisterDftclkxoscctrlFieldSrcMask  = 0x3
)

func (r *RegisterDftclkxoscctrlType) GetSrc() RegisterDftclkxoscctrlFieldSrcEnumType {
	return RegisterDftclkxoscctrlFieldSrcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterDftclkxoscctrlFieldSrcMask) >> RegisterDftclkxoscctrlFieldSrcShift)
}

func (r *RegisterDftclkxoscctrlType) SetSrc(value RegisterDftclkxoscctrlFieldSrcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDftclkxoscctrlFieldSrcMask)|(uint32(value)<<RegisterDftclkxoscctrlFieldSrcShift))
}

type RegisterDftclkroscctrlType uint32

func (r *RegisterDftclkroscctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDftclkroscctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDftclkroscctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDftclkroscctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDftclkroscctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterDftclkroscctrlFieldSrcEnumType uint8

const (
	RegisterDftclkroscctrlFieldSrcEnumNull                        RegisterDftclkroscctrlFieldSrcEnumType = 0x0
	RegisterDftclkroscctrlFieldSrcEnumClksrc_pll_sys_primary_rosc RegisterDftclkroscctrlFieldSrcEnumType = 0x1
	RegisterDftclkroscctrlFieldSrcEnumClksrc_gpin1                RegisterDftclkroscctrlFieldSrcEnumType = 0x2

	RegisterDftclkroscctrlFieldSrcShift = 0
	RegisterDftclkroscctrlFieldSrcMask  = 0x3
)

func (r *RegisterDftclkroscctrlType) GetSrc() RegisterDftclkroscctrlFieldSrcEnumType {
	return RegisterDftclkroscctrlFieldSrcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterDftclkroscctrlFieldSrcMask) >> RegisterDftclkroscctrlFieldSrcShift)
}

func (r *RegisterDftclkroscctrlType) SetSrc(value RegisterDftclkroscctrlFieldSrcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDftclkroscctrlFieldSrcMask)|(uint32(value)<<RegisterDftclkroscctrlFieldSrcShift))
}

type RegisterDftclklposcctrlType uint32

func (r *RegisterDftclklposcctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDftclklposcctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDftclklposcctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDftclklposcctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDftclklposcctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterDftclklposcctrlFieldSrcEnumType uint8

const (
	RegisterDftclklposcctrlFieldSrcEnumNull                         RegisterDftclklposcctrlFieldSrcEnumType = 0x0
	RegisterDftclklposcctrlFieldSrcEnumClksrc_pll_usb_primary_lposc RegisterDftclklposcctrlFieldSrcEnumType = 0x1
	RegisterDftclklposcctrlFieldSrcEnumClksrc_gpin1                 RegisterDftclklposcctrlFieldSrcEnumType = 0x2

	RegisterDftclklposcctrlFieldSrcShift = 0
	RegisterDftclklposcctrlFieldSrcMask  = 0x3
)

func (r *RegisterDftclklposcctrlType) GetSrc() RegisterDftclklposcctrlFieldSrcEnumType {
	return RegisterDftclklposcctrlFieldSrcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterDftclklposcctrlFieldSrcMask) >> RegisterDftclklposcctrlFieldSrcShift)
}

func (r *RegisterDftclklposcctrlType) SetSrc(value RegisterDftclklposcctrlFieldSrcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDftclklposcctrlFieldSrcMask)|(uint32(value)<<RegisterDftclklposcctrlFieldSrcShift))
}

type RegisterClksysresusctrlType uint32

func (r *RegisterClksysresusctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClksysresusctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClksysresusctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClksysresusctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClksysresusctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClksysresusctrlFieldTimeoutShift = 0
	RegisterClksysresusctrlFieldTimeoutMask  = 0xff
)

// GetTimeout This is expressed as a number of clk_ref cycles and must be >= 2x clk_ref_freq/min_clk_tst_freq
func (r *RegisterClksysresusctrlType) GetTimeout() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClksysresusctrlFieldTimeoutMask) >> RegisterClksysresusctrlFieldTimeoutShift)
}

// SetTimeout This is expressed as a number of clk_ref cycles and must be >= 2x clk_ref_freq/min_clk_tst_freq
func (r *RegisterClksysresusctrlType) SetTimeout(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClksysresusctrlFieldTimeoutMask)|(uint32(value)<<RegisterClksysresusctrlFieldTimeoutShift))
}

const (
	RegisterClksysresusctrlFieldEnableShift = 8
	RegisterClksysresusctrlFieldEnableMask  = 0x100
)

// GetEnable Enable resus
func (r *RegisterClksysresusctrlType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClksysresusctrlFieldEnableMask) != 0
}

// SetEnable Enable resus
func (r *RegisterClksysresusctrlType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClksysresusctrlFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClksysresusctrlFieldEnableMask)
	}
}

const (
	RegisterClksysresusctrlFieldFrceShift = 12
	RegisterClksysresusctrlFieldFrceMask  = 0x1000
)

// GetFrce Force a resus, for test purposes only
func (r *RegisterClksysresusctrlType) GetFrce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClksysresusctrlFieldFrceMask) != 0
}

// SetFrce Force a resus, for test purposes only
func (r *RegisterClksysresusctrlType) SetFrce(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClksysresusctrlFieldFrceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClksysresusctrlFieldFrceMask)
	}
}

const (
	RegisterClksysresusctrlFieldClearShift = 16
	RegisterClksysresusctrlFieldClearMask  = 0x10000
)

// GetClear For clearing the resus after the fault that triggered it has been corrected
func (r *RegisterClksysresusctrlType) GetClear() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClksysresusctrlFieldClearMask) != 0
}

// SetClear For clearing the resus after the fault that triggered it has been corrected
func (r *RegisterClksysresusctrlType) SetClear(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClksysresusctrlFieldClearMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClksysresusctrlFieldClearMask)
	}
}

type RegisterClksysresusstatusType uint32

func (r *RegisterClksysresusstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClksysresusstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClksysresusstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClksysresusstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClksysresusstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClksysresusstatusFieldResussedShift = 0
	RegisterClksysresusstatusFieldResussedMask  = 0x1
)

// GetResussed Clock has been resuscitated, correct the error then send ctrl_clear=1
func (r *RegisterClksysresusstatusType) GetResussed() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClksysresusstatusFieldResussedMask) != 0
}

// RegisterFc0refkhzType Reference clock frequency in kHz
type RegisterFc0refkhzType uint32

func (r *RegisterFc0refkhzType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFc0refkhzType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFc0refkhzType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFc0refkhzType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFc0refkhzType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFc0refkhzFieldFc0refkhzShift = 0
	RegisterFc0refkhzFieldFc0refkhzMask  = 0xfffff
)

func (r *RegisterFc0refkhzType) GetFc0refkhz() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterFc0refkhzFieldFc0refkhzMask) >> RegisterFc0refkhzFieldFc0refkhzShift)
}

func (r *RegisterFc0refkhzType) SetFc0refkhz(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFc0refkhzFieldFc0refkhzMask)|(uint32(value)<<RegisterFc0refkhzFieldFc0refkhzShift))
}

// RegisterFc0minkhzType Minimum pass frequency in kHz. This is optional. Set to 0 if you are not using the pass/fail flags
type RegisterFc0minkhzType uint32

func (r *RegisterFc0minkhzType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFc0minkhzType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFc0minkhzType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFc0minkhzType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFc0minkhzType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFc0minkhzFieldFc0minkhzShift = 0
	RegisterFc0minkhzFieldFc0minkhzMask  = 0x1ffffff
)

func (r *RegisterFc0minkhzType) GetFc0minkhz() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterFc0minkhzFieldFc0minkhzMask) >> RegisterFc0minkhzFieldFc0minkhzShift)
}

func (r *RegisterFc0minkhzType) SetFc0minkhz(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFc0minkhzFieldFc0minkhzMask)|(uint32(value)<<RegisterFc0minkhzFieldFc0minkhzShift))
}

// RegisterFc0maxkhzType Maximum pass frequency in kHz. This is optional. Set to 0x1ffffff if you are not using the pass/fail flags
type RegisterFc0maxkhzType uint32

func (r *RegisterFc0maxkhzType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFc0maxkhzType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFc0maxkhzType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFc0maxkhzType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFc0maxkhzType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFc0maxkhzFieldFc0maxkhzShift = 0
	RegisterFc0maxkhzFieldFc0maxkhzMask  = 0x1ffffff
)

func (r *RegisterFc0maxkhzType) GetFc0maxkhz() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterFc0maxkhzFieldFc0maxkhzMask) >> RegisterFc0maxkhzFieldFc0maxkhzShift)
}

func (r *RegisterFc0maxkhzType) SetFc0maxkhz(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFc0maxkhzFieldFc0maxkhzMask)|(uint32(value)<<RegisterFc0maxkhzFieldFc0maxkhzShift))
}

// RegisterFc0delayType Delays the start of frequency counting to allow the mux to settle Delay is measured in multiples of the reference clock period
type RegisterFc0delayType uint32

func (r *RegisterFc0delayType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFc0delayType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFc0delayType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFc0delayType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFc0delayType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFc0delayFieldFc0delayShift = 0
	RegisterFc0delayFieldFc0delayMask  = 0x7
)

func (r *RegisterFc0delayType) GetFc0delay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFc0delayFieldFc0delayMask) >> RegisterFc0delayFieldFc0delayShift)
}

func (r *RegisterFc0delayType) SetFc0delay(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFc0delayFieldFc0delayMask)|(uint32(value)<<RegisterFc0delayFieldFc0delayShift))
}

// RegisterFc0intervalType The test interval is 0.98us * 2**interval, but let's call it 1us * 2**interval The default gives a test interval of 250us
type RegisterFc0intervalType uint32

func (r *RegisterFc0intervalType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFc0intervalType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFc0intervalType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFc0intervalType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFc0intervalType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFc0intervalFieldFc0intervalShift = 0
	RegisterFc0intervalFieldFc0intervalMask  = 0xf
)

func (r *RegisterFc0intervalType) GetFc0interval() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFc0intervalFieldFc0intervalMask) >> RegisterFc0intervalFieldFc0intervalShift)
}

func (r *RegisterFc0intervalType) SetFc0interval(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFc0intervalFieldFc0intervalMask)|(uint32(value)<<RegisterFc0intervalFieldFc0intervalShift))
}

// RegisterFc0srcType Clock sent to frequency counter, set to 0 when not required Writing to this register initiates the frequency count
type RegisterFc0srcType uint32

func (r *RegisterFc0srcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFc0srcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFc0srcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFc0srcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFc0srcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterFc0srcFieldFc0_srcEnumType uint8

const (
	RegisterFc0srcFieldFc0srcEnumNull                       RegisterFc0srcFieldFc0_srcEnumType = 0x0
	RegisterFc0srcFieldFc0srcEnumPll_sys_clksrc_primary     RegisterFc0srcFieldFc0_srcEnumType = 0x1
	RegisterFc0srcFieldFc0srcEnumPll_usb_clksrc_primary     RegisterFc0srcFieldFc0_srcEnumType = 0x2
	RegisterFc0srcFieldFc0srcEnumRosc_clksrc                RegisterFc0srcFieldFc0_srcEnumType = 0x3
	RegisterFc0srcFieldFc0srcEnumRosc_clksrc_ph             RegisterFc0srcFieldFc0_srcEnumType = 0x4
	RegisterFc0srcFieldFc0srcEnumXosc_clksrc                RegisterFc0srcFieldFc0_srcEnumType = 0x5
	RegisterFc0srcFieldFc0srcEnumClksrc_gpin0               RegisterFc0srcFieldFc0_srcEnumType = 0x6
	RegisterFc0srcFieldFc0srcEnumClksrc_gpin1               RegisterFc0srcFieldFc0_srcEnumType = 0x7
	RegisterFc0srcFieldFc0srcEnumClk_ref                    RegisterFc0srcFieldFc0_srcEnumType = 0x8
	RegisterFc0srcFieldFc0srcEnumClk_sys                    RegisterFc0srcFieldFc0_srcEnumType = 0x9
	RegisterFc0srcFieldFc0srcEnumClk_peri                   RegisterFc0srcFieldFc0_srcEnumType = 0xa
	RegisterFc0srcFieldFc0srcEnumClk_usb                    RegisterFc0srcFieldFc0_srcEnumType = 0xb
	RegisterFc0srcFieldFc0srcEnumClk_adc                    RegisterFc0srcFieldFc0_srcEnumType = 0xc
	RegisterFc0srcFieldFc0srcEnumClk_hstx                   RegisterFc0srcFieldFc0_srcEnumType = 0xd
	RegisterFc0srcFieldFc0srcEnumLposc_clksrc               RegisterFc0srcFieldFc0_srcEnumType = 0xe
	RegisterFc0srcFieldFc0srcEnumOtp_clk2fc                 RegisterFc0srcFieldFc0_srcEnumType = 0xf
	RegisterFc0srcFieldFc0srcEnumPll_usb_clksrc_primary_dft RegisterFc0srcFieldFc0_srcEnumType = 0x10

	RegisterFc0srcFieldFc0srcShift = 0
	RegisterFc0srcFieldFc0srcMask  = 0xff
)

func (r *RegisterFc0srcType) GetFc0src() RegisterFc0srcFieldFc0_srcEnumType {
	return RegisterFc0srcFieldFc0_srcEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterFc0srcFieldFc0srcMask) >> RegisterFc0srcFieldFc0srcShift)
}

func (r *RegisterFc0srcType) SetFc0src(value RegisterFc0srcFieldFc0_srcEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFc0srcFieldFc0srcMask)|(uint32(value)<<RegisterFc0srcFieldFc0srcShift))
}

// RegisterFc0statusType Frequency counter status
type RegisterFc0statusType uint32

func (r *RegisterFc0statusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFc0statusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFc0statusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFc0statusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFc0statusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFc0statusFieldPassShift = 0
	RegisterFc0statusFieldPassMask  = 0x1
)

// GetPass Test passed
func (r *RegisterFc0statusType) GetPass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFc0statusFieldPassMask) != 0
}

const (
	RegisterFc0statusFieldDoneShift = 4
	RegisterFc0statusFieldDoneMask  = 0x10
)

// GetDone Test complete
func (r *RegisterFc0statusType) GetDone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFc0statusFieldDoneMask) != 0
}

const (
	RegisterFc0statusFieldRunningShift = 8
	RegisterFc0statusFieldRunningMask  = 0x100
)

// GetRunning Test running
func (r *RegisterFc0statusType) GetRunning() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFc0statusFieldRunningMask) != 0
}

const (
	RegisterFc0statusFieldWaitingShift = 12
	RegisterFc0statusFieldWaitingMask  = 0x1000
)

// GetWaiting Waiting for test clock to start
func (r *RegisterFc0statusType) GetWaiting() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFc0statusFieldWaitingMask) != 0
}

const (
	RegisterFc0statusFieldFailShift = 16
	RegisterFc0statusFieldFailMask  = 0x10000
)

// GetFail Test failed
func (r *RegisterFc0statusType) GetFail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFc0statusFieldFailMask) != 0
}

const (
	RegisterFc0statusFieldSlowShift = 20
	RegisterFc0statusFieldSlowMask  = 0x100000
)

// GetSlow Test clock slower than expected, only valid when status_done=1
func (r *RegisterFc0statusType) GetSlow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFc0statusFieldSlowMask) != 0
}

const (
	RegisterFc0statusFieldFastShift = 24
	RegisterFc0statusFieldFastMask  = 0x1000000
)

// GetFast Test clock faster than expected, only valid when status_done=1
func (r *RegisterFc0statusType) GetFast() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFc0statusFieldFastMask) != 0
}

const (
	RegisterFc0statusFieldDiedShift = 28
	RegisterFc0statusFieldDiedMask  = 0x10000000
)

// GetDied Test clock stopped during test
func (r *RegisterFc0statusType) GetDied() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFc0statusFieldDiedMask) != 0
}

// RegisterFc0resultType Result of frequency measurement, only valid when status_done=1
type RegisterFc0resultType uint32

func (r *RegisterFc0resultType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFc0resultType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFc0resultType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFc0resultType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFc0resultType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFc0resultFieldFracShift = 0
	RegisterFc0resultFieldFracMask  = 0x1f
)

func (r *RegisterFc0resultType) GetFrac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFc0resultFieldFracMask) >> RegisterFc0resultFieldFracShift)
}

const (
	RegisterFc0resultFieldKhzShift = 5
	RegisterFc0resultFieldKhzMask  = 0x3fffffe0
)

func (r *RegisterFc0resultType) GetKhz() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterFc0resultFieldKhzMask) >> RegisterFc0resultFieldKhzShift)
}

// RegisterWakeen0Type enable clock in wake mode
type RegisterWakeen0Type uint32

func (r *RegisterWakeen0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWakeen0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWakeen0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWakeen0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWakeen0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWakeen0FieldClksysclocksShift = 0
	RegisterWakeen0FieldClksysclocksMask  = 0x1
)

func (r *RegisterWakeen0Type) GetClksysclocks() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen0FieldClksysclocksMask) != 0
}

func (r *RegisterWakeen0Type) SetClksysclocks(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen0FieldClksysclocksMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen0FieldClksysclocksMask)
	}
}

const (
	RegisterWakeen0FieldClksysaccessctrlShift = 1
	RegisterWakeen0FieldClksysaccessctrlMask  = 0x2
)

func (r *RegisterWakeen0Type) GetClksysaccessctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen0FieldClksysaccessctrlMask) != 0
}

func (r *RegisterWakeen0Type) SetClksysaccessctrl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen0FieldClksysaccessctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen0FieldClksysaccessctrlMask)
	}
}

const (
	RegisterWakeen0FieldClkadcShift = 2
	RegisterWakeen0FieldClkadcMask  = 0x4
)

func (r *RegisterWakeen0Type) GetClkadc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen0FieldClkadcMask) != 0
}

func (r *RegisterWakeen0Type) SetClkadc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen0FieldClkadcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen0FieldClkadcMask)
	}
}

const (
	RegisterWakeen0FieldClksysadcShift = 3
	RegisterWakeen0FieldClksysadcMask  = 0x8
)

func (r *RegisterWakeen0Type) GetClksysadc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen0FieldClksysadcMask) != 0
}

func (r *RegisterWakeen0Type) SetClksysadc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen0FieldClksysadcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen0FieldClksysadcMask)
	}
}

const (
	RegisterWakeen0FieldClksysbootramShift = 4
	RegisterWakeen0FieldClksysbootramMask  = 0x10
)

func (r *RegisterWakeen0Type) GetClksysbootram() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen0FieldClksysbootramMask) != 0
}

func (r *RegisterWakeen0Type) SetClksysbootram(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen0FieldClksysbootramMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen0FieldClksysbootramMask)
	}
}

const (
	RegisterWakeen0FieldClksysbusctrlShift = 5
	RegisterWakeen0FieldClksysbusctrlMask  = 0x20
)

func (r *RegisterWakeen0Type) GetClksysbusctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen0FieldClksysbusctrlMask) != 0
}

func (r *RegisterWakeen0Type) SetClksysbusctrl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen0FieldClksysbusctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen0FieldClksysbusctrlMask)
	}
}

const (
	RegisterWakeen0FieldClksysbusfabricShift = 6
	RegisterWakeen0FieldClksysbusfabricMask  = 0x40
)

func (r *RegisterWakeen0Type) GetClksysbusfabric() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen0FieldClksysbusfabricMask) != 0
}

func (r *RegisterWakeen0Type) SetClksysbusfabric(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen0FieldClksysbusfabricMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen0FieldClksysbusfabricMask)
	}
}

const (
	RegisterWakeen0FieldClksysdmaShift = 7
	RegisterWakeen0FieldClksysdmaMask  = 0x80
)

func (r *RegisterWakeen0Type) GetClksysdma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen0FieldClksysdmaMask) != 0
}

func (r *RegisterWakeen0Type) SetClksysdma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen0FieldClksysdmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen0FieldClksysdmaMask)
	}
}

const (
	RegisterWakeen0FieldClksysglitchdetectorShift = 8
	RegisterWakeen0FieldClksysglitchdetectorMask  = 0x100
)

func (r *RegisterWakeen0Type) GetClksysglitchdetector() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen0FieldClksysglitchdetectorMask) != 0
}

func (r *RegisterWakeen0Type) SetClksysglitchdetector(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen0FieldClksysglitchdetectorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen0FieldClksysglitchdetectorMask)
	}
}

const (
	RegisterWakeen0FieldClkhstxShift = 9
	RegisterWakeen0FieldClkhstxMask  = 0x200
)

func (r *RegisterWakeen0Type) GetClkhstx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen0FieldClkhstxMask) != 0
}

func (r *RegisterWakeen0Type) SetClkhstx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen0FieldClkhstxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen0FieldClkhstxMask)
	}
}

const (
	RegisterWakeen0FieldClksyshstxShift = 10
	RegisterWakeen0FieldClksyshstxMask  = 0x400
)

func (r *RegisterWakeen0Type) GetClksyshstx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen0FieldClksyshstxMask) != 0
}

func (r *RegisterWakeen0Type) SetClksyshstx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen0FieldClksyshstxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen0FieldClksyshstxMask)
	}
}

const (
	RegisterWakeen0FieldClksysi2c0Shift = 11
	RegisterWakeen0FieldClksysi2c0Mask  = 0x800
)

func (r *RegisterWakeen0Type) GetClksysi2c0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen0FieldClksysi2c0Mask) != 0
}

func (r *RegisterWakeen0Type) SetClksysi2c0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen0FieldClksysi2c0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen0FieldClksysi2c0Mask)
	}
}

const (
	RegisterWakeen0FieldClksysi2c1Shift = 12
	RegisterWakeen0FieldClksysi2c1Mask  = 0x1000
)

func (r *RegisterWakeen0Type) GetClksysi2c1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen0FieldClksysi2c1Mask) != 0
}

func (r *RegisterWakeen0Type) SetClksysi2c1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen0FieldClksysi2c1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen0FieldClksysi2c1Mask)
	}
}

const (
	RegisterWakeen0FieldClksysioShift = 13
	RegisterWakeen0FieldClksysioMask  = 0x2000
)

func (r *RegisterWakeen0Type) GetClksysio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen0FieldClksysioMask) != 0
}

func (r *RegisterWakeen0Type) SetClksysio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen0FieldClksysioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen0FieldClksysioMask)
	}
}

const (
	RegisterWakeen0FieldClksysjtagShift = 14
	RegisterWakeen0FieldClksysjtagMask  = 0x4000
)

func (r *RegisterWakeen0Type) GetClksysjtag() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen0FieldClksysjtagMask) != 0
}

func (r *RegisterWakeen0Type) SetClksysjtag(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen0FieldClksysjtagMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen0FieldClksysjtagMask)
	}
}

const (
	RegisterWakeen0FieldClkrefotpShift = 15
	RegisterWakeen0FieldClkrefotpMask  = 0x8000
)

func (r *RegisterWakeen0Type) GetClkrefotp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen0FieldClkrefotpMask) != 0
}

func (r *RegisterWakeen0Type) SetClkrefotp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen0FieldClkrefotpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen0FieldClkrefotpMask)
	}
}

const (
	RegisterWakeen0FieldClksysotpShift = 16
	RegisterWakeen0FieldClksysotpMask  = 0x10000
)

func (r *RegisterWakeen0Type) GetClksysotp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen0FieldClksysotpMask) != 0
}

func (r *RegisterWakeen0Type) SetClksysotp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen0FieldClksysotpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen0FieldClksysotpMask)
	}
}

const (
	RegisterWakeen0FieldClksyspadsShift = 17
	RegisterWakeen0FieldClksyspadsMask  = 0x20000
)

func (r *RegisterWakeen0Type) GetClksyspads() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen0FieldClksyspadsMask) != 0
}

func (r *RegisterWakeen0Type) SetClksyspads(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen0FieldClksyspadsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen0FieldClksyspadsMask)
	}
}

const (
	RegisterWakeen0FieldClksyspio0Shift = 18
	RegisterWakeen0FieldClksyspio0Mask  = 0x40000
)

func (r *RegisterWakeen0Type) GetClksyspio0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen0FieldClksyspio0Mask) != 0
}

func (r *RegisterWakeen0Type) SetClksyspio0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen0FieldClksyspio0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen0FieldClksyspio0Mask)
	}
}

const (
	RegisterWakeen0FieldClksyspio1Shift = 19
	RegisterWakeen0FieldClksyspio1Mask  = 0x80000
)

func (r *RegisterWakeen0Type) GetClksyspio1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen0FieldClksyspio1Mask) != 0
}

func (r *RegisterWakeen0Type) SetClksyspio1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen0FieldClksyspio1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen0FieldClksyspio1Mask)
	}
}

const (
	RegisterWakeen0FieldClksyspio2Shift = 20
	RegisterWakeen0FieldClksyspio2Mask  = 0x100000
)

func (r *RegisterWakeen0Type) GetClksyspio2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen0FieldClksyspio2Mask) != 0
}

func (r *RegisterWakeen0Type) SetClksyspio2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen0FieldClksyspio2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen0FieldClksyspio2Mask)
	}
}

const (
	RegisterWakeen0FieldClksyspllsysShift = 21
	RegisterWakeen0FieldClksyspllsysMask  = 0x200000
)

func (r *RegisterWakeen0Type) GetClksyspllsys() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen0FieldClksyspllsysMask) != 0
}

func (r *RegisterWakeen0Type) SetClksyspllsys(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen0FieldClksyspllsysMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen0FieldClksyspllsysMask)
	}
}

const (
	RegisterWakeen0FieldClksyspllusbShift = 22
	RegisterWakeen0FieldClksyspllusbMask  = 0x400000
)

func (r *RegisterWakeen0Type) GetClksyspllusb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen0FieldClksyspllusbMask) != 0
}

func (r *RegisterWakeen0Type) SetClksyspllusb(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen0FieldClksyspllusbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen0FieldClksyspllusbMask)
	}
}

const (
	RegisterWakeen0FieldClkrefpowmanShift = 23
	RegisterWakeen0FieldClkrefpowmanMask  = 0x800000
)

func (r *RegisterWakeen0Type) GetClkrefpowman() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen0FieldClkrefpowmanMask) != 0
}

func (r *RegisterWakeen0Type) SetClkrefpowman(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen0FieldClkrefpowmanMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen0FieldClkrefpowmanMask)
	}
}

const (
	RegisterWakeen0FieldClksyspowmanShift = 24
	RegisterWakeen0FieldClksyspowmanMask  = 0x1000000
)

func (r *RegisterWakeen0Type) GetClksyspowman() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen0FieldClksyspowmanMask) != 0
}

func (r *RegisterWakeen0Type) SetClksyspowman(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen0FieldClksyspowmanMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen0FieldClksyspowmanMask)
	}
}

const (
	RegisterWakeen0FieldClksyspwmShift = 25
	RegisterWakeen0FieldClksyspwmMask  = 0x2000000
)

func (r *RegisterWakeen0Type) GetClksyspwm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen0FieldClksyspwmMask) != 0
}

func (r *RegisterWakeen0Type) SetClksyspwm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen0FieldClksyspwmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen0FieldClksyspwmMask)
	}
}

const (
	RegisterWakeen0FieldClksysresetsShift = 26
	RegisterWakeen0FieldClksysresetsMask  = 0x4000000
)

func (r *RegisterWakeen0Type) GetClksysresets() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen0FieldClksysresetsMask) != 0
}

func (r *RegisterWakeen0Type) SetClksysresets(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen0FieldClksysresetsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen0FieldClksysresetsMask)
	}
}

const (
	RegisterWakeen0FieldClksysromShift = 27
	RegisterWakeen0FieldClksysromMask  = 0x8000000
)

func (r *RegisterWakeen0Type) GetClksysrom() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen0FieldClksysromMask) != 0
}

func (r *RegisterWakeen0Type) SetClksysrom(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen0FieldClksysromMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen0FieldClksysromMask)
	}
}

const (
	RegisterWakeen0FieldClksysroscShift = 28
	RegisterWakeen0FieldClksysroscMask  = 0x10000000
)

func (r *RegisterWakeen0Type) GetClksysrosc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen0FieldClksysroscMask) != 0
}

func (r *RegisterWakeen0Type) SetClksysrosc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen0FieldClksysroscMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen0FieldClksysroscMask)
	}
}

const (
	RegisterWakeen0FieldClksyspsmShift = 29
	RegisterWakeen0FieldClksyspsmMask  = 0x20000000
)

func (r *RegisterWakeen0Type) GetClksyspsm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen0FieldClksyspsmMask) != 0
}

func (r *RegisterWakeen0Type) SetClksyspsm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen0FieldClksyspsmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen0FieldClksyspsmMask)
	}
}

const (
	RegisterWakeen0FieldClksyssha256Shift = 30
	RegisterWakeen0FieldClksyssha256Mask  = 0x40000000
)

func (r *RegisterWakeen0Type) GetClksyssha256() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen0FieldClksyssha256Mask) != 0
}

func (r *RegisterWakeen0Type) SetClksyssha256(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen0FieldClksyssha256Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen0FieldClksyssha256Mask)
	}
}

const (
	RegisterWakeen0FieldClksyssioShift = 31
	RegisterWakeen0FieldClksyssioMask  = 0x80000000
)

func (r *RegisterWakeen0Type) GetClksyssio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen0FieldClksyssioMask) != 0
}

func (r *RegisterWakeen0Type) SetClksyssio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen0FieldClksyssioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen0FieldClksyssioMask)
	}
}

// RegisterWakeen1Type enable clock in wake mode
type RegisterWakeen1Type uint32

func (r *RegisterWakeen1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWakeen1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWakeen1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWakeen1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWakeen1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWakeen1FieldClkperispi0Shift = 0
	RegisterWakeen1FieldClkperispi0Mask  = 0x1
)

func (r *RegisterWakeen1Type) GetClkperispi0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen1FieldClkperispi0Mask) != 0
}

func (r *RegisterWakeen1Type) SetClkperispi0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen1FieldClkperispi0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen1FieldClkperispi0Mask)
	}
}

const (
	RegisterWakeen1FieldClksysspi0Shift = 1
	RegisterWakeen1FieldClksysspi0Mask  = 0x2
)

func (r *RegisterWakeen1Type) GetClksysspi0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen1FieldClksysspi0Mask) != 0
}

func (r *RegisterWakeen1Type) SetClksysspi0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen1FieldClksysspi0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen1FieldClksysspi0Mask)
	}
}

const (
	RegisterWakeen1FieldClkperispi1Shift = 2
	RegisterWakeen1FieldClkperispi1Mask  = 0x4
)

func (r *RegisterWakeen1Type) GetClkperispi1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen1FieldClkperispi1Mask) != 0
}

func (r *RegisterWakeen1Type) SetClkperispi1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen1FieldClkperispi1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen1FieldClkperispi1Mask)
	}
}

const (
	RegisterWakeen1FieldClksysspi1Shift = 3
	RegisterWakeen1FieldClksysspi1Mask  = 0x8
)

func (r *RegisterWakeen1Type) GetClksysspi1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen1FieldClksysspi1Mask) != 0
}

func (r *RegisterWakeen1Type) SetClksysspi1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen1FieldClksysspi1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen1FieldClksysspi1Mask)
	}
}

const (
	RegisterWakeen1FieldClksyssram0Shift = 4
	RegisterWakeen1FieldClksyssram0Mask  = 0x10
)

func (r *RegisterWakeen1Type) GetClksyssram0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen1FieldClksyssram0Mask) != 0
}

func (r *RegisterWakeen1Type) SetClksyssram0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen1FieldClksyssram0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen1FieldClksyssram0Mask)
	}
}

const (
	RegisterWakeen1FieldClksyssram1Shift = 5
	RegisterWakeen1FieldClksyssram1Mask  = 0x20
)

func (r *RegisterWakeen1Type) GetClksyssram1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen1FieldClksyssram1Mask) != 0
}

func (r *RegisterWakeen1Type) SetClksyssram1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen1FieldClksyssram1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen1FieldClksyssram1Mask)
	}
}

const (
	RegisterWakeen1FieldClksyssram2Shift = 6
	RegisterWakeen1FieldClksyssram2Mask  = 0x40
)

func (r *RegisterWakeen1Type) GetClksyssram2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen1FieldClksyssram2Mask) != 0
}

func (r *RegisterWakeen1Type) SetClksyssram2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen1FieldClksyssram2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen1FieldClksyssram2Mask)
	}
}

const (
	RegisterWakeen1FieldClksyssram3Shift = 7
	RegisterWakeen1FieldClksyssram3Mask  = 0x80
)

func (r *RegisterWakeen1Type) GetClksyssram3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen1FieldClksyssram3Mask) != 0
}

func (r *RegisterWakeen1Type) SetClksyssram3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen1FieldClksyssram3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen1FieldClksyssram3Mask)
	}
}

const (
	RegisterWakeen1FieldClksyssram4Shift = 8
	RegisterWakeen1FieldClksyssram4Mask  = 0x100
)

func (r *RegisterWakeen1Type) GetClksyssram4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen1FieldClksyssram4Mask) != 0
}

func (r *RegisterWakeen1Type) SetClksyssram4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen1FieldClksyssram4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen1FieldClksyssram4Mask)
	}
}

const (
	RegisterWakeen1FieldClksyssram5Shift = 9
	RegisterWakeen1FieldClksyssram5Mask  = 0x200
)

func (r *RegisterWakeen1Type) GetClksyssram5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen1FieldClksyssram5Mask) != 0
}

func (r *RegisterWakeen1Type) SetClksyssram5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen1FieldClksyssram5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen1FieldClksyssram5Mask)
	}
}

const (
	RegisterWakeen1FieldClksyssram6Shift = 10
	RegisterWakeen1FieldClksyssram6Mask  = 0x400
)

func (r *RegisterWakeen1Type) GetClksyssram6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen1FieldClksyssram6Mask) != 0
}

func (r *RegisterWakeen1Type) SetClksyssram6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen1FieldClksyssram6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen1FieldClksyssram6Mask)
	}
}

const (
	RegisterWakeen1FieldClksyssram7Shift = 11
	RegisterWakeen1FieldClksyssram7Mask  = 0x800
)

func (r *RegisterWakeen1Type) GetClksyssram7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen1FieldClksyssram7Mask) != 0
}

func (r *RegisterWakeen1Type) SetClksyssram7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen1FieldClksyssram7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen1FieldClksyssram7Mask)
	}
}

const (
	RegisterWakeen1FieldClksyssram8Shift = 12
	RegisterWakeen1FieldClksyssram8Mask  = 0x1000
)

func (r *RegisterWakeen1Type) GetClksyssram8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen1FieldClksyssram8Mask) != 0
}

func (r *RegisterWakeen1Type) SetClksyssram8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen1FieldClksyssram8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen1FieldClksyssram8Mask)
	}
}

const (
	RegisterWakeen1FieldClksyssram9Shift = 13
	RegisterWakeen1FieldClksyssram9Mask  = 0x2000
)

func (r *RegisterWakeen1Type) GetClksyssram9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen1FieldClksyssram9Mask) != 0
}

func (r *RegisterWakeen1Type) SetClksyssram9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen1FieldClksyssram9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen1FieldClksyssram9Mask)
	}
}

const (
	RegisterWakeen1FieldClksyssyscfgShift = 14
	RegisterWakeen1FieldClksyssyscfgMask  = 0x4000
)

func (r *RegisterWakeen1Type) GetClksyssyscfg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen1FieldClksyssyscfgMask) != 0
}

func (r *RegisterWakeen1Type) SetClksyssyscfg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen1FieldClksyssyscfgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen1FieldClksyssyscfgMask)
	}
}

const (
	RegisterWakeen1FieldClksyssysinfoShift = 15
	RegisterWakeen1FieldClksyssysinfoMask  = 0x8000
)

func (r *RegisterWakeen1Type) GetClksyssysinfo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen1FieldClksyssysinfoMask) != 0
}

func (r *RegisterWakeen1Type) SetClksyssysinfo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen1FieldClksyssysinfoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen1FieldClksyssysinfoMask)
	}
}

const (
	RegisterWakeen1FieldClksystbmanShift = 16
	RegisterWakeen1FieldClksystbmanMask  = 0x10000
)

func (r *RegisterWakeen1Type) GetClksystbman() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen1FieldClksystbmanMask) != 0
}

func (r *RegisterWakeen1Type) SetClksystbman(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen1FieldClksystbmanMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen1FieldClksystbmanMask)
	}
}

const (
	RegisterWakeen1FieldClkrefticksShift = 17
	RegisterWakeen1FieldClkrefticksMask  = 0x20000
)

func (r *RegisterWakeen1Type) GetClkrefticks() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen1FieldClkrefticksMask) != 0
}

func (r *RegisterWakeen1Type) SetClkrefticks(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen1FieldClkrefticksMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen1FieldClkrefticksMask)
	}
}

const (
	RegisterWakeen1FieldClksysticksShift = 18
	RegisterWakeen1FieldClksysticksMask  = 0x40000
)

func (r *RegisterWakeen1Type) GetClksysticks() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen1FieldClksysticksMask) != 0
}

func (r *RegisterWakeen1Type) SetClksysticks(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen1FieldClksysticksMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen1FieldClksysticksMask)
	}
}

const (
	RegisterWakeen1FieldClksystimer0Shift = 19
	RegisterWakeen1FieldClksystimer0Mask  = 0x80000
)

func (r *RegisterWakeen1Type) GetClksystimer0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen1FieldClksystimer0Mask) != 0
}

func (r *RegisterWakeen1Type) SetClksystimer0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen1FieldClksystimer0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen1FieldClksystimer0Mask)
	}
}

const (
	RegisterWakeen1FieldClksystimer1Shift = 20
	RegisterWakeen1FieldClksystimer1Mask  = 0x100000
)

func (r *RegisterWakeen1Type) GetClksystimer1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen1FieldClksystimer1Mask) != 0
}

func (r *RegisterWakeen1Type) SetClksystimer1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen1FieldClksystimer1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen1FieldClksystimer1Mask)
	}
}

const (
	RegisterWakeen1FieldClksystrngShift = 21
	RegisterWakeen1FieldClksystrngMask  = 0x200000
)

func (r *RegisterWakeen1Type) GetClksystrng() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen1FieldClksystrngMask) != 0
}

func (r *RegisterWakeen1Type) SetClksystrng(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen1FieldClksystrngMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen1FieldClksystrngMask)
	}
}

const (
	RegisterWakeen1FieldClkperiuart0Shift = 22
	RegisterWakeen1FieldClkperiuart0Mask  = 0x400000
)

func (r *RegisterWakeen1Type) GetClkperiuart0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen1FieldClkperiuart0Mask) != 0
}

func (r *RegisterWakeen1Type) SetClkperiuart0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen1FieldClkperiuart0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen1FieldClkperiuart0Mask)
	}
}

const (
	RegisterWakeen1FieldClksysuart0Shift = 23
	RegisterWakeen1FieldClksysuart0Mask  = 0x800000
)

func (r *RegisterWakeen1Type) GetClksysuart0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen1FieldClksysuart0Mask) != 0
}

func (r *RegisterWakeen1Type) SetClksysuart0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen1FieldClksysuart0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen1FieldClksysuart0Mask)
	}
}

const (
	RegisterWakeen1FieldClkperiuart1Shift = 24
	RegisterWakeen1FieldClkperiuart1Mask  = 0x1000000
)

func (r *RegisterWakeen1Type) GetClkperiuart1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen1FieldClkperiuart1Mask) != 0
}

func (r *RegisterWakeen1Type) SetClkperiuart1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen1FieldClkperiuart1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen1FieldClkperiuart1Mask)
	}
}

const (
	RegisterWakeen1FieldClksysuart1Shift = 25
	RegisterWakeen1FieldClksysuart1Mask  = 0x2000000
)

func (r *RegisterWakeen1Type) GetClksysuart1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen1FieldClksysuart1Mask) != 0
}

func (r *RegisterWakeen1Type) SetClksysuart1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen1FieldClksysuart1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen1FieldClksysuart1Mask)
	}
}

const (
	RegisterWakeen1FieldClksysusbctrlShift = 26
	RegisterWakeen1FieldClksysusbctrlMask  = 0x4000000
)

func (r *RegisterWakeen1Type) GetClksysusbctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen1FieldClksysusbctrlMask) != 0
}

func (r *RegisterWakeen1Type) SetClksysusbctrl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen1FieldClksysusbctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen1FieldClksysusbctrlMask)
	}
}

const (
	RegisterWakeen1FieldClkusbShift = 27
	RegisterWakeen1FieldClkusbMask  = 0x8000000
)

func (r *RegisterWakeen1Type) GetClkusb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen1FieldClkusbMask) != 0
}

func (r *RegisterWakeen1Type) SetClkusb(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen1FieldClkusbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen1FieldClkusbMask)
	}
}

const (
	RegisterWakeen1FieldClksyswatchdogShift = 28
	RegisterWakeen1FieldClksyswatchdogMask  = 0x10000000
)

func (r *RegisterWakeen1Type) GetClksyswatchdog() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen1FieldClksyswatchdogMask) != 0
}

func (r *RegisterWakeen1Type) SetClksyswatchdog(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen1FieldClksyswatchdogMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen1FieldClksyswatchdogMask)
	}
}

const (
	RegisterWakeen1FieldClksysxipShift = 29
	RegisterWakeen1FieldClksysxipMask  = 0x20000000
)

func (r *RegisterWakeen1Type) GetClksysxip() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen1FieldClksysxipMask) != 0
}

func (r *RegisterWakeen1Type) SetClksysxip(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen1FieldClksysxipMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen1FieldClksysxipMask)
	}
}

const (
	RegisterWakeen1FieldClksysxoscShift = 30
	RegisterWakeen1FieldClksysxoscMask  = 0x40000000
)

func (r *RegisterWakeen1Type) GetClksysxosc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWakeen1FieldClksysxoscMask) != 0
}

func (r *RegisterWakeen1Type) SetClksysxosc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWakeen1FieldClksysxoscMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWakeen1FieldClksysxoscMask)
	}
}

// RegisterSleepen0Type enable clock in sleep mode
type RegisterSleepen0Type uint32

func (r *RegisterSleepen0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSleepen0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSleepen0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSleepen0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSleepen0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSleepen0FieldClksysclocksShift = 0
	RegisterSleepen0FieldClksysclocksMask  = 0x1
)

func (r *RegisterSleepen0Type) GetClksysclocks() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen0FieldClksysclocksMask) != 0
}

func (r *RegisterSleepen0Type) SetClksysclocks(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen0FieldClksysclocksMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen0FieldClksysclocksMask)
	}
}

const (
	RegisterSleepen0FieldClksysaccessctrlShift = 1
	RegisterSleepen0FieldClksysaccessctrlMask  = 0x2
)

func (r *RegisterSleepen0Type) GetClksysaccessctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen0FieldClksysaccessctrlMask) != 0
}

func (r *RegisterSleepen0Type) SetClksysaccessctrl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen0FieldClksysaccessctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen0FieldClksysaccessctrlMask)
	}
}

const (
	RegisterSleepen0FieldClkadcShift = 2
	RegisterSleepen0FieldClkadcMask  = 0x4
)

func (r *RegisterSleepen0Type) GetClkadc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen0FieldClkadcMask) != 0
}

func (r *RegisterSleepen0Type) SetClkadc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen0FieldClkadcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen0FieldClkadcMask)
	}
}

const (
	RegisterSleepen0FieldClksysadcShift = 3
	RegisterSleepen0FieldClksysadcMask  = 0x8
)

func (r *RegisterSleepen0Type) GetClksysadc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen0FieldClksysadcMask) != 0
}

func (r *RegisterSleepen0Type) SetClksysadc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen0FieldClksysadcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen0FieldClksysadcMask)
	}
}

const (
	RegisterSleepen0FieldClksysbootramShift = 4
	RegisterSleepen0FieldClksysbootramMask  = 0x10
)

func (r *RegisterSleepen0Type) GetClksysbootram() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen0FieldClksysbootramMask) != 0
}

func (r *RegisterSleepen0Type) SetClksysbootram(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen0FieldClksysbootramMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen0FieldClksysbootramMask)
	}
}

const (
	RegisterSleepen0FieldClksysbusctrlShift = 5
	RegisterSleepen0FieldClksysbusctrlMask  = 0x20
)

func (r *RegisterSleepen0Type) GetClksysbusctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen0FieldClksysbusctrlMask) != 0
}

func (r *RegisterSleepen0Type) SetClksysbusctrl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen0FieldClksysbusctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen0FieldClksysbusctrlMask)
	}
}

const (
	RegisterSleepen0FieldClksysbusfabricShift = 6
	RegisterSleepen0FieldClksysbusfabricMask  = 0x40
)

func (r *RegisterSleepen0Type) GetClksysbusfabric() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen0FieldClksysbusfabricMask) != 0
}

func (r *RegisterSleepen0Type) SetClksysbusfabric(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen0FieldClksysbusfabricMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen0FieldClksysbusfabricMask)
	}
}

const (
	RegisterSleepen0FieldClksysdmaShift = 7
	RegisterSleepen0FieldClksysdmaMask  = 0x80
)

func (r *RegisterSleepen0Type) GetClksysdma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen0FieldClksysdmaMask) != 0
}

func (r *RegisterSleepen0Type) SetClksysdma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen0FieldClksysdmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen0FieldClksysdmaMask)
	}
}

const (
	RegisterSleepen0FieldClksysglitchdetectorShift = 8
	RegisterSleepen0FieldClksysglitchdetectorMask  = 0x100
)

func (r *RegisterSleepen0Type) GetClksysglitchdetector() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen0FieldClksysglitchdetectorMask) != 0
}

func (r *RegisterSleepen0Type) SetClksysglitchdetector(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen0FieldClksysglitchdetectorMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen0FieldClksysglitchdetectorMask)
	}
}

const (
	RegisterSleepen0FieldClkhstxShift = 9
	RegisterSleepen0FieldClkhstxMask  = 0x200
)

func (r *RegisterSleepen0Type) GetClkhstx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen0FieldClkhstxMask) != 0
}

func (r *RegisterSleepen0Type) SetClkhstx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen0FieldClkhstxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen0FieldClkhstxMask)
	}
}

const (
	RegisterSleepen0FieldClksyshstxShift = 10
	RegisterSleepen0FieldClksyshstxMask  = 0x400
)

func (r *RegisterSleepen0Type) GetClksyshstx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen0FieldClksyshstxMask) != 0
}

func (r *RegisterSleepen0Type) SetClksyshstx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen0FieldClksyshstxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen0FieldClksyshstxMask)
	}
}

const (
	RegisterSleepen0FieldClksysi2c0Shift = 11
	RegisterSleepen0FieldClksysi2c0Mask  = 0x800
)

func (r *RegisterSleepen0Type) GetClksysi2c0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen0FieldClksysi2c0Mask) != 0
}

func (r *RegisterSleepen0Type) SetClksysi2c0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen0FieldClksysi2c0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen0FieldClksysi2c0Mask)
	}
}

const (
	RegisterSleepen0FieldClksysi2c1Shift = 12
	RegisterSleepen0FieldClksysi2c1Mask  = 0x1000
)

func (r *RegisterSleepen0Type) GetClksysi2c1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen0FieldClksysi2c1Mask) != 0
}

func (r *RegisterSleepen0Type) SetClksysi2c1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen0FieldClksysi2c1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen0FieldClksysi2c1Mask)
	}
}

const (
	RegisterSleepen0FieldClksysioShift = 13
	RegisterSleepen0FieldClksysioMask  = 0x2000
)

func (r *RegisterSleepen0Type) GetClksysio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen0FieldClksysioMask) != 0
}

func (r *RegisterSleepen0Type) SetClksysio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen0FieldClksysioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen0FieldClksysioMask)
	}
}

const (
	RegisterSleepen0FieldClksysjtagShift = 14
	RegisterSleepen0FieldClksysjtagMask  = 0x4000
)

func (r *RegisterSleepen0Type) GetClksysjtag() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen0FieldClksysjtagMask) != 0
}

func (r *RegisterSleepen0Type) SetClksysjtag(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen0FieldClksysjtagMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen0FieldClksysjtagMask)
	}
}

const (
	RegisterSleepen0FieldClkrefotpShift = 15
	RegisterSleepen0FieldClkrefotpMask  = 0x8000
)

func (r *RegisterSleepen0Type) GetClkrefotp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen0FieldClkrefotpMask) != 0
}

func (r *RegisterSleepen0Type) SetClkrefotp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen0FieldClkrefotpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen0FieldClkrefotpMask)
	}
}

const (
	RegisterSleepen0FieldClksysotpShift = 16
	RegisterSleepen0FieldClksysotpMask  = 0x10000
)

func (r *RegisterSleepen0Type) GetClksysotp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen0FieldClksysotpMask) != 0
}

func (r *RegisterSleepen0Type) SetClksysotp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen0FieldClksysotpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen0FieldClksysotpMask)
	}
}

const (
	RegisterSleepen0FieldClksyspadsShift = 17
	RegisterSleepen0FieldClksyspadsMask  = 0x20000
)

func (r *RegisterSleepen0Type) GetClksyspads() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen0FieldClksyspadsMask) != 0
}

func (r *RegisterSleepen0Type) SetClksyspads(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen0FieldClksyspadsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen0FieldClksyspadsMask)
	}
}

const (
	RegisterSleepen0FieldClksyspio0Shift = 18
	RegisterSleepen0FieldClksyspio0Mask  = 0x40000
)

func (r *RegisterSleepen0Type) GetClksyspio0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen0FieldClksyspio0Mask) != 0
}

func (r *RegisterSleepen0Type) SetClksyspio0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen0FieldClksyspio0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen0FieldClksyspio0Mask)
	}
}

const (
	RegisterSleepen0FieldClksyspio1Shift = 19
	RegisterSleepen0FieldClksyspio1Mask  = 0x80000
)

func (r *RegisterSleepen0Type) GetClksyspio1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen0FieldClksyspio1Mask) != 0
}

func (r *RegisterSleepen0Type) SetClksyspio1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen0FieldClksyspio1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen0FieldClksyspio1Mask)
	}
}

const (
	RegisterSleepen0FieldClksyspio2Shift = 20
	RegisterSleepen0FieldClksyspio2Mask  = 0x100000
)

func (r *RegisterSleepen0Type) GetClksyspio2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen0FieldClksyspio2Mask) != 0
}

func (r *RegisterSleepen0Type) SetClksyspio2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen0FieldClksyspio2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen0FieldClksyspio2Mask)
	}
}

const (
	RegisterSleepen0FieldClksyspllsysShift = 21
	RegisterSleepen0FieldClksyspllsysMask  = 0x200000
)

func (r *RegisterSleepen0Type) GetClksyspllsys() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen0FieldClksyspllsysMask) != 0
}

func (r *RegisterSleepen0Type) SetClksyspllsys(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen0FieldClksyspllsysMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen0FieldClksyspllsysMask)
	}
}

const (
	RegisterSleepen0FieldClksyspllusbShift = 22
	RegisterSleepen0FieldClksyspllusbMask  = 0x400000
)

func (r *RegisterSleepen0Type) GetClksyspllusb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen0FieldClksyspllusbMask) != 0
}

func (r *RegisterSleepen0Type) SetClksyspllusb(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen0FieldClksyspllusbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen0FieldClksyspllusbMask)
	}
}

const (
	RegisterSleepen0FieldClkrefpowmanShift = 23
	RegisterSleepen0FieldClkrefpowmanMask  = 0x800000
)

func (r *RegisterSleepen0Type) GetClkrefpowman() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen0FieldClkrefpowmanMask) != 0
}

func (r *RegisterSleepen0Type) SetClkrefpowman(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen0FieldClkrefpowmanMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen0FieldClkrefpowmanMask)
	}
}

const (
	RegisterSleepen0FieldClksyspowmanShift = 24
	RegisterSleepen0FieldClksyspowmanMask  = 0x1000000
)

func (r *RegisterSleepen0Type) GetClksyspowman() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen0FieldClksyspowmanMask) != 0
}

func (r *RegisterSleepen0Type) SetClksyspowman(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen0FieldClksyspowmanMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen0FieldClksyspowmanMask)
	}
}

const (
	RegisterSleepen0FieldClksyspwmShift = 25
	RegisterSleepen0FieldClksyspwmMask  = 0x2000000
)

func (r *RegisterSleepen0Type) GetClksyspwm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen0FieldClksyspwmMask) != 0
}

func (r *RegisterSleepen0Type) SetClksyspwm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen0FieldClksyspwmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen0FieldClksyspwmMask)
	}
}

const (
	RegisterSleepen0FieldClksysresetsShift = 26
	RegisterSleepen0FieldClksysresetsMask  = 0x4000000
)

func (r *RegisterSleepen0Type) GetClksysresets() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen0FieldClksysresetsMask) != 0
}

func (r *RegisterSleepen0Type) SetClksysresets(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen0FieldClksysresetsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen0FieldClksysresetsMask)
	}
}

const (
	RegisterSleepen0FieldClksysromShift = 27
	RegisterSleepen0FieldClksysromMask  = 0x8000000
)

func (r *RegisterSleepen0Type) GetClksysrom() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen0FieldClksysromMask) != 0
}

func (r *RegisterSleepen0Type) SetClksysrom(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen0FieldClksysromMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen0FieldClksysromMask)
	}
}

const (
	RegisterSleepen0FieldClksysroscShift = 28
	RegisterSleepen0FieldClksysroscMask  = 0x10000000
)

func (r *RegisterSleepen0Type) GetClksysrosc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen0FieldClksysroscMask) != 0
}

func (r *RegisterSleepen0Type) SetClksysrosc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen0FieldClksysroscMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen0FieldClksysroscMask)
	}
}

const (
	RegisterSleepen0FieldClksyspsmShift = 29
	RegisterSleepen0FieldClksyspsmMask  = 0x20000000
)

func (r *RegisterSleepen0Type) GetClksyspsm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen0FieldClksyspsmMask) != 0
}

func (r *RegisterSleepen0Type) SetClksyspsm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen0FieldClksyspsmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen0FieldClksyspsmMask)
	}
}

const (
	RegisterSleepen0FieldClksyssha256Shift = 30
	RegisterSleepen0FieldClksyssha256Mask  = 0x40000000
)

func (r *RegisterSleepen0Type) GetClksyssha256() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen0FieldClksyssha256Mask) != 0
}

func (r *RegisterSleepen0Type) SetClksyssha256(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen0FieldClksyssha256Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen0FieldClksyssha256Mask)
	}
}

const (
	RegisterSleepen0FieldClksyssioShift = 31
	RegisterSleepen0FieldClksyssioMask  = 0x80000000
)

func (r *RegisterSleepen0Type) GetClksyssio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen0FieldClksyssioMask) != 0
}

func (r *RegisterSleepen0Type) SetClksyssio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen0FieldClksyssioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen0FieldClksyssioMask)
	}
}

// RegisterSleepen1Type enable clock in sleep mode
type RegisterSleepen1Type uint32

func (r *RegisterSleepen1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSleepen1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSleepen1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSleepen1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSleepen1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSleepen1FieldClkperispi0Shift = 0
	RegisterSleepen1FieldClkperispi0Mask  = 0x1
)

func (r *RegisterSleepen1Type) GetClkperispi0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen1FieldClkperispi0Mask) != 0
}

func (r *RegisterSleepen1Type) SetClkperispi0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen1FieldClkperispi0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen1FieldClkperispi0Mask)
	}
}

const (
	RegisterSleepen1FieldClksysspi0Shift = 1
	RegisterSleepen1FieldClksysspi0Mask  = 0x2
)

func (r *RegisterSleepen1Type) GetClksysspi0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen1FieldClksysspi0Mask) != 0
}

func (r *RegisterSleepen1Type) SetClksysspi0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen1FieldClksysspi0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen1FieldClksysspi0Mask)
	}
}

const (
	RegisterSleepen1FieldClkperispi1Shift = 2
	RegisterSleepen1FieldClkperispi1Mask  = 0x4
)

func (r *RegisterSleepen1Type) GetClkperispi1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen1FieldClkperispi1Mask) != 0
}

func (r *RegisterSleepen1Type) SetClkperispi1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen1FieldClkperispi1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen1FieldClkperispi1Mask)
	}
}

const (
	RegisterSleepen1FieldClksysspi1Shift = 3
	RegisterSleepen1FieldClksysspi1Mask  = 0x8
)

func (r *RegisterSleepen1Type) GetClksysspi1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen1FieldClksysspi1Mask) != 0
}

func (r *RegisterSleepen1Type) SetClksysspi1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen1FieldClksysspi1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen1FieldClksysspi1Mask)
	}
}

const (
	RegisterSleepen1FieldClksyssram0Shift = 4
	RegisterSleepen1FieldClksyssram0Mask  = 0x10
)

func (r *RegisterSleepen1Type) GetClksyssram0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen1FieldClksyssram0Mask) != 0
}

func (r *RegisterSleepen1Type) SetClksyssram0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen1FieldClksyssram0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen1FieldClksyssram0Mask)
	}
}

const (
	RegisterSleepen1FieldClksyssram1Shift = 5
	RegisterSleepen1FieldClksyssram1Mask  = 0x20
)

func (r *RegisterSleepen1Type) GetClksyssram1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen1FieldClksyssram1Mask) != 0
}

func (r *RegisterSleepen1Type) SetClksyssram1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen1FieldClksyssram1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen1FieldClksyssram1Mask)
	}
}

const (
	RegisterSleepen1FieldClksyssram2Shift = 6
	RegisterSleepen1FieldClksyssram2Mask  = 0x40
)

func (r *RegisterSleepen1Type) GetClksyssram2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen1FieldClksyssram2Mask) != 0
}

func (r *RegisterSleepen1Type) SetClksyssram2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen1FieldClksyssram2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen1FieldClksyssram2Mask)
	}
}

const (
	RegisterSleepen1FieldClksyssram3Shift = 7
	RegisterSleepen1FieldClksyssram3Mask  = 0x80
)

func (r *RegisterSleepen1Type) GetClksyssram3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen1FieldClksyssram3Mask) != 0
}

func (r *RegisterSleepen1Type) SetClksyssram3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen1FieldClksyssram3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen1FieldClksyssram3Mask)
	}
}

const (
	RegisterSleepen1FieldClksyssram4Shift = 8
	RegisterSleepen1FieldClksyssram4Mask  = 0x100
)

func (r *RegisterSleepen1Type) GetClksyssram4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen1FieldClksyssram4Mask) != 0
}

func (r *RegisterSleepen1Type) SetClksyssram4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen1FieldClksyssram4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen1FieldClksyssram4Mask)
	}
}

const (
	RegisterSleepen1FieldClksyssram5Shift = 9
	RegisterSleepen1FieldClksyssram5Mask  = 0x200
)

func (r *RegisterSleepen1Type) GetClksyssram5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen1FieldClksyssram5Mask) != 0
}

func (r *RegisterSleepen1Type) SetClksyssram5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen1FieldClksyssram5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen1FieldClksyssram5Mask)
	}
}

const (
	RegisterSleepen1FieldClksyssram6Shift = 10
	RegisterSleepen1FieldClksyssram6Mask  = 0x400
)

func (r *RegisterSleepen1Type) GetClksyssram6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen1FieldClksyssram6Mask) != 0
}

func (r *RegisterSleepen1Type) SetClksyssram6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen1FieldClksyssram6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen1FieldClksyssram6Mask)
	}
}

const (
	RegisterSleepen1FieldClksyssram7Shift = 11
	RegisterSleepen1FieldClksyssram7Mask  = 0x800
)

func (r *RegisterSleepen1Type) GetClksyssram7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen1FieldClksyssram7Mask) != 0
}

func (r *RegisterSleepen1Type) SetClksyssram7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen1FieldClksyssram7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen1FieldClksyssram7Mask)
	}
}

const (
	RegisterSleepen1FieldClksyssram8Shift = 12
	RegisterSleepen1FieldClksyssram8Mask  = 0x1000
)

func (r *RegisterSleepen1Type) GetClksyssram8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen1FieldClksyssram8Mask) != 0
}

func (r *RegisterSleepen1Type) SetClksyssram8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen1FieldClksyssram8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen1FieldClksyssram8Mask)
	}
}

const (
	RegisterSleepen1FieldClksyssram9Shift = 13
	RegisterSleepen1FieldClksyssram9Mask  = 0x2000
)

func (r *RegisterSleepen1Type) GetClksyssram9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen1FieldClksyssram9Mask) != 0
}

func (r *RegisterSleepen1Type) SetClksyssram9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen1FieldClksyssram9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen1FieldClksyssram9Mask)
	}
}

const (
	RegisterSleepen1FieldClksyssyscfgShift = 14
	RegisterSleepen1FieldClksyssyscfgMask  = 0x4000
)

func (r *RegisterSleepen1Type) GetClksyssyscfg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen1FieldClksyssyscfgMask) != 0
}

func (r *RegisterSleepen1Type) SetClksyssyscfg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen1FieldClksyssyscfgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen1FieldClksyssyscfgMask)
	}
}

const (
	RegisterSleepen1FieldClksyssysinfoShift = 15
	RegisterSleepen1FieldClksyssysinfoMask  = 0x8000
)

func (r *RegisterSleepen1Type) GetClksyssysinfo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen1FieldClksyssysinfoMask) != 0
}

func (r *RegisterSleepen1Type) SetClksyssysinfo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen1FieldClksyssysinfoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen1FieldClksyssysinfoMask)
	}
}

const (
	RegisterSleepen1FieldClksystbmanShift = 16
	RegisterSleepen1FieldClksystbmanMask  = 0x10000
)

func (r *RegisterSleepen1Type) GetClksystbman() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen1FieldClksystbmanMask) != 0
}

func (r *RegisterSleepen1Type) SetClksystbman(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen1FieldClksystbmanMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen1FieldClksystbmanMask)
	}
}

const (
	RegisterSleepen1FieldClkrefticksShift = 17
	RegisterSleepen1FieldClkrefticksMask  = 0x20000
)

func (r *RegisterSleepen1Type) GetClkrefticks() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen1FieldClkrefticksMask) != 0
}

func (r *RegisterSleepen1Type) SetClkrefticks(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen1FieldClkrefticksMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen1FieldClkrefticksMask)
	}
}

const (
	RegisterSleepen1FieldClksysticksShift = 18
	RegisterSleepen1FieldClksysticksMask  = 0x40000
)

func (r *RegisterSleepen1Type) GetClksysticks() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen1FieldClksysticksMask) != 0
}

func (r *RegisterSleepen1Type) SetClksysticks(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen1FieldClksysticksMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen1FieldClksysticksMask)
	}
}

const (
	RegisterSleepen1FieldClksystimer0Shift = 19
	RegisterSleepen1FieldClksystimer0Mask  = 0x80000
)

func (r *RegisterSleepen1Type) GetClksystimer0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen1FieldClksystimer0Mask) != 0
}

func (r *RegisterSleepen1Type) SetClksystimer0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen1FieldClksystimer0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen1FieldClksystimer0Mask)
	}
}

const (
	RegisterSleepen1FieldClksystimer1Shift = 20
	RegisterSleepen1FieldClksystimer1Mask  = 0x100000
)

func (r *RegisterSleepen1Type) GetClksystimer1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen1FieldClksystimer1Mask) != 0
}

func (r *RegisterSleepen1Type) SetClksystimer1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen1FieldClksystimer1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen1FieldClksystimer1Mask)
	}
}

const (
	RegisterSleepen1FieldClksystrngShift = 21
	RegisterSleepen1FieldClksystrngMask  = 0x200000
)

func (r *RegisterSleepen1Type) GetClksystrng() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen1FieldClksystrngMask) != 0
}

func (r *RegisterSleepen1Type) SetClksystrng(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen1FieldClksystrngMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen1FieldClksystrngMask)
	}
}

const (
	RegisterSleepen1FieldClkperiuart0Shift = 22
	RegisterSleepen1FieldClkperiuart0Mask  = 0x400000
)

func (r *RegisterSleepen1Type) GetClkperiuart0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen1FieldClkperiuart0Mask) != 0
}

func (r *RegisterSleepen1Type) SetClkperiuart0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen1FieldClkperiuart0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen1FieldClkperiuart0Mask)
	}
}

const (
	RegisterSleepen1FieldClksysuart0Shift = 23
	RegisterSleepen1FieldClksysuart0Mask  = 0x800000
)

func (r *RegisterSleepen1Type) GetClksysuart0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen1FieldClksysuart0Mask) != 0
}

func (r *RegisterSleepen1Type) SetClksysuart0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen1FieldClksysuart0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen1FieldClksysuart0Mask)
	}
}

const (
	RegisterSleepen1FieldClkperiuart1Shift = 24
	RegisterSleepen1FieldClkperiuart1Mask  = 0x1000000
)

func (r *RegisterSleepen1Type) GetClkperiuart1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen1FieldClkperiuart1Mask) != 0
}

func (r *RegisterSleepen1Type) SetClkperiuart1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen1FieldClkperiuart1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen1FieldClkperiuart1Mask)
	}
}

const (
	RegisterSleepen1FieldClksysuart1Shift = 25
	RegisterSleepen1FieldClksysuart1Mask  = 0x2000000
)

func (r *RegisterSleepen1Type) GetClksysuart1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen1FieldClksysuart1Mask) != 0
}

func (r *RegisterSleepen1Type) SetClksysuart1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen1FieldClksysuart1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen1FieldClksysuart1Mask)
	}
}

const (
	RegisterSleepen1FieldClksysusbctrlShift = 26
	RegisterSleepen1FieldClksysusbctrlMask  = 0x4000000
)

func (r *RegisterSleepen1Type) GetClksysusbctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen1FieldClksysusbctrlMask) != 0
}

func (r *RegisterSleepen1Type) SetClksysusbctrl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen1FieldClksysusbctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen1FieldClksysusbctrlMask)
	}
}

const (
	RegisterSleepen1FieldClkusbShift = 27
	RegisterSleepen1FieldClkusbMask  = 0x8000000
)

func (r *RegisterSleepen1Type) GetClkusb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen1FieldClkusbMask) != 0
}

func (r *RegisterSleepen1Type) SetClkusb(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen1FieldClkusbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen1FieldClkusbMask)
	}
}

const (
	RegisterSleepen1FieldClksyswatchdogShift = 28
	RegisterSleepen1FieldClksyswatchdogMask  = 0x10000000
)

func (r *RegisterSleepen1Type) GetClksyswatchdog() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen1FieldClksyswatchdogMask) != 0
}

func (r *RegisterSleepen1Type) SetClksyswatchdog(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen1FieldClksyswatchdogMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen1FieldClksyswatchdogMask)
	}
}

const (
	RegisterSleepen1FieldClksysxipShift = 29
	RegisterSleepen1FieldClksysxipMask  = 0x20000000
)

func (r *RegisterSleepen1Type) GetClksysxip() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen1FieldClksysxipMask) != 0
}

func (r *RegisterSleepen1Type) SetClksysxip(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen1FieldClksysxipMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen1FieldClksysxipMask)
	}
}

const (
	RegisterSleepen1FieldClksysxoscShift = 30
	RegisterSleepen1FieldClksysxoscMask  = 0x40000000
)

func (r *RegisterSleepen1Type) GetClksysxosc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSleepen1FieldClksysxoscMask) != 0
}

func (r *RegisterSleepen1Type) SetClksysxosc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSleepen1FieldClksysxoscMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSleepen1FieldClksysxoscMask)
	}
}

// RegisterEnabled0Type indicates the state of the clock enable
type RegisterEnabled0Type uint32

func (r *RegisterEnabled0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEnabled0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEnabled0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEnabled0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEnabled0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEnabled0FieldClksysclocksShift = 0
	RegisterEnabled0FieldClksysclocksMask  = 0x1
)

func (r *RegisterEnabled0Type) GetClksysclocks() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled0FieldClksysclocksMask) != 0
}

const (
	RegisterEnabled0FieldClksysaccessctrlShift = 1
	RegisterEnabled0FieldClksysaccessctrlMask  = 0x2
)

func (r *RegisterEnabled0Type) GetClksysaccessctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled0FieldClksysaccessctrlMask) != 0
}

const (
	RegisterEnabled0FieldClkadcShift = 2
	RegisterEnabled0FieldClkadcMask  = 0x4
)

func (r *RegisterEnabled0Type) GetClkadc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled0FieldClkadcMask) != 0
}

const (
	RegisterEnabled0FieldClksysadcShift = 3
	RegisterEnabled0FieldClksysadcMask  = 0x8
)

func (r *RegisterEnabled0Type) GetClksysadc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled0FieldClksysadcMask) != 0
}

const (
	RegisterEnabled0FieldClksysbootramShift = 4
	RegisterEnabled0FieldClksysbootramMask  = 0x10
)

func (r *RegisterEnabled0Type) GetClksysbootram() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled0FieldClksysbootramMask) != 0
}

const (
	RegisterEnabled0FieldClksysbusctrlShift = 5
	RegisterEnabled0FieldClksysbusctrlMask  = 0x20
)

func (r *RegisterEnabled0Type) GetClksysbusctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled0FieldClksysbusctrlMask) != 0
}

const (
	RegisterEnabled0FieldClksysbusfabricShift = 6
	RegisterEnabled0FieldClksysbusfabricMask  = 0x40
)

func (r *RegisterEnabled0Type) GetClksysbusfabric() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled0FieldClksysbusfabricMask) != 0
}

const (
	RegisterEnabled0FieldClksysdmaShift = 7
	RegisterEnabled0FieldClksysdmaMask  = 0x80
)

func (r *RegisterEnabled0Type) GetClksysdma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled0FieldClksysdmaMask) != 0
}

const (
	RegisterEnabled0FieldClksysglitchdetectorShift = 8
	RegisterEnabled0FieldClksysglitchdetectorMask  = 0x100
)

func (r *RegisterEnabled0Type) GetClksysglitchdetector() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled0FieldClksysglitchdetectorMask) != 0
}

const (
	RegisterEnabled0FieldClkhstxShift = 9
	RegisterEnabled0FieldClkhstxMask  = 0x200
)

func (r *RegisterEnabled0Type) GetClkhstx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled0FieldClkhstxMask) != 0
}

const (
	RegisterEnabled0FieldClksyshstxShift = 10
	RegisterEnabled0FieldClksyshstxMask  = 0x400
)

func (r *RegisterEnabled0Type) GetClksyshstx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled0FieldClksyshstxMask) != 0
}

const (
	RegisterEnabled0FieldClksysi2c0Shift = 11
	RegisterEnabled0FieldClksysi2c0Mask  = 0x800
)

func (r *RegisterEnabled0Type) GetClksysi2c0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled0FieldClksysi2c0Mask) != 0
}

const (
	RegisterEnabled0FieldClksysi2c1Shift = 12
	RegisterEnabled0FieldClksysi2c1Mask  = 0x1000
)

func (r *RegisterEnabled0Type) GetClksysi2c1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled0FieldClksysi2c1Mask) != 0
}

const (
	RegisterEnabled0FieldClksysioShift = 13
	RegisterEnabled0FieldClksysioMask  = 0x2000
)

func (r *RegisterEnabled0Type) GetClksysio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled0FieldClksysioMask) != 0
}

const (
	RegisterEnabled0FieldClksysjtagShift = 14
	RegisterEnabled0FieldClksysjtagMask  = 0x4000
)

func (r *RegisterEnabled0Type) GetClksysjtag() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled0FieldClksysjtagMask) != 0
}

const (
	RegisterEnabled0FieldClkrefotpShift = 15
	RegisterEnabled0FieldClkrefotpMask  = 0x8000
)

func (r *RegisterEnabled0Type) GetClkrefotp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled0FieldClkrefotpMask) != 0
}

const (
	RegisterEnabled0FieldClksysotpShift = 16
	RegisterEnabled0FieldClksysotpMask  = 0x10000
)

func (r *RegisterEnabled0Type) GetClksysotp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled0FieldClksysotpMask) != 0
}

const (
	RegisterEnabled0FieldClksyspadsShift = 17
	RegisterEnabled0FieldClksyspadsMask  = 0x20000
)

func (r *RegisterEnabled0Type) GetClksyspads() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled0FieldClksyspadsMask) != 0
}

const (
	RegisterEnabled0FieldClksyspio0Shift = 18
	RegisterEnabled0FieldClksyspio0Mask  = 0x40000
)

func (r *RegisterEnabled0Type) GetClksyspio0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled0FieldClksyspio0Mask) != 0
}

const (
	RegisterEnabled0FieldClksyspio1Shift = 19
	RegisterEnabled0FieldClksyspio1Mask  = 0x80000
)

func (r *RegisterEnabled0Type) GetClksyspio1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled0FieldClksyspio1Mask) != 0
}

const (
	RegisterEnabled0FieldClksyspio2Shift = 20
	RegisterEnabled0FieldClksyspio2Mask  = 0x100000
)

func (r *RegisterEnabled0Type) GetClksyspio2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled0FieldClksyspio2Mask) != 0
}

const (
	RegisterEnabled0FieldClksyspllsysShift = 21
	RegisterEnabled0FieldClksyspllsysMask  = 0x200000
)

func (r *RegisterEnabled0Type) GetClksyspllsys() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled0FieldClksyspllsysMask) != 0
}

const (
	RegisterEnabled0FieldClksyspllusbShift = 22
	RegisterEnabled0FieldClksyspllusbMask  = 0x400000
)

func (r *RegisterEnabled0Type) GetClksyspllusb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled0FieldClksyspllusbMask) != 0
}

const (
	RegisterEnabled0FieldClkrefpowmanShift = 23
	RegisterEnabled0FieldClkrefpowmanMask  = 0x800000
)

func (r *RegisterEnabled0Type) GetClkrefpowman() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled0FieldClkrefpowmanMask) != 0
}

const (
	RegisterEnabled0FieldClksyspowmanShift = 24
	RegisterEnabled0FieldClksyspowmanMask  = 0x1000000
)

func (r *RegisterEnabled0Type) GetClksyspowman() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled0FieldClksyspowmanMask) != 0
}

const (
	RegisterEnabled0FieldClksyspwmShift = 25
	RegisterEnabled0FieldClksyspwmMask  = 0x2000000
)

func (r *RegisterEnabled0Type) GetClksyspwm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled0FieldClksyspwmMask) != 0
}

const (
	RegisterEnabled0FieldClksysresetsShift = 26
	RegisterEnabled0FieldClksysresetsMask  = 0x4000000
)

func (r *RegisterEnabled0Type) GetClksysresets() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled0FieldClksysresetsMask) != 0
}

const (
	RegisterEnabled0FieldClksysromShift = 27
	RegisterEnabled0FieldClksysromMask  = 0x8000000
)

func (r *RegisterEnabled0Type) GetClksysrom() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled0FieldClksysromMask) != 0
}

const (
	RegisterEnabled0FieldClksysroscShift = 28
	RegisterEnabled0FieldClksysroscMask  = 0x10000000
)

func (r *RegisterEnabled0Type) GetClksysrosc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled0FieldClksysroscMask) != 0
}

const (
	RegisterEnabled0FieldClksyspsmShift = 29
	RegisterEnabled0FieldClksyspsmMask  = 0x20000000
)

func (r *RegisterEnabled0Type) GetClksyspsm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled0FieldClksyspsmMask) != 0
}

const (
	RegisterEnabled0FieldClksyssha256Shift = 30
	RegisterEnabled0FieldClksyssha256Mask  = 0x40000000
)

func (r *RegisterEnabled0Type) GetClksyssha256() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled0FieldClksyssha256Mask) != 0
}

const (
	RegisterEnabled0FieldClksyssioShift = 31
	RegisterEnabled0FieldClksyssioMask  = 0x80000000
)

func (r *RegisterEnabled0Type) GetClksyssio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled0FieldClksyssioMask) != 0
}

// RegisterEnabled1Type indicates the state of the clock enable
type RegisterEnabled1Type uint32

func (r *RegisterEnabled1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEnabled1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEnabled1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEnabled1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEnabled1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEnabled1FieldClkperispi0Shift = 0
	RegisterEnabled1FieldClkperispi0Mask  = 0x1
)

func (r *RegisterEnabled1Type) GetClkperispi0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled1FieldClkperispi0Mask) != 0
}

const (
	RegisterEnabled1FieldClksysspi0Shift = 1
	RegisterEnabled1FieldClksysspi0Mask  = 0x2
)

func (r *RegisterEnabled1Type) GetClksysspi0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled1FieldClksysspi0Mask) != 0
}

const (
	RegisterEnabled1FieldClkperispi1Shift = 2
	RegisterEnabled1FieldClkperispi1Mask  = 0x4
)

func (r *RegisterEnabled1Type) GetClkperispi1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled1FieldClkperispi1Mask) != 0
}

const (
	RegisterEnabled1FieldClksysspi1Shift = 3
	RegisterEnabled1FieldClksysspi1Mask  = 0x8
)

func (r *RegisterEnabled1Type) GetClksysspi1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled1FieldClksysspi1Mask) != 0
}

const (
	RegisterEnabled1FieldClksyssram0Shift = 4
	RegisterEnabled1FieldClksyssram0Mask  = 0x10
)

func (r *RegisterEnabled1Type) GetClksyssram0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled1FieldClksyssram0Mask) != 0
}

const (
	RegisterEnabled1FieldClksyssram1Shift = 5
	RegisterEnabled1FieldClksyssram1Mask  = 0x20
)

func (r *RegisterEnabled1Type) GetClksyssram1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled1FieldClksyssram1Mask) != 0
}

const (
	RegisterEnabled1FieldClksyssram2Shift = 6
	RegisterEnabled1FieldClksyssram2Mask  = 0x40
)

func (r *RegisterEnabled1Type) GetClksyssram2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled1FieldClksyssram2Mask) != 0
}

const (
	RegisterEnabled1FieldClksyssram3Shift = 7
	RegisterEnabled1FieldClksyssram3Mask  = 0x80
)

func (r *RegisterEnabled1Type) GetClksyssram3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled1FieldClksyssram3Mask) != 0
}

const (
	RegisterEnabled1FieldClksyssram4Shift = 8
	RegisterEnabled1FieldClksyssram4Mask  = 0x100
)

func (r *RegisterEnabled1Type) GetClksyssram4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled1FieldClksyssram4Mask) != 0
}

const (
	RegisterEnabled1FieldClksyssram5Shift = 9
	RegisterEnabled1FieldClksyssram5Mask  = 0x200
)

func (r *RegisterEnabled1Type) GetClksyssram5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled1FieldClksyssram5Mask) != 0
}

const (
	RegisterEnabled1FieldClksyssram6Shift = 10
	RegisterEnabled1FieldClksyssram6Mask  = 0x400
)

func (r *RegisterEnabled1Type) GetClksyssram6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled1FieldClksyssram6Mask) != 0
}

const (
	RegisterEnabled1FieldClksyssram7Shift = 11
	RegisterEnabled1FieldClksyssram7Mask  = 0x800
)

func (r *RegisterEnabled1Type) GetClksyssram7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled1FieldClksyssram7Mask) != 0
}

const (
	RegisterEnabled1FieldClksyssram8Shift = 12
	RegisterEnabled1FieldClksyssram8Mask  = 0x1000
)

func (r *RegisterEnabled1Type) GetClksyssram8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled1FieldClksyssram8Mask) != 0
}

const (
	RegisterEnabled1FieldClksyssram9Shift = 13
	RegisterEnabled1FieldClksyssram9Mask  = 0x2000
)

func (r *RegisterEnabled1Type) GetClksyssram9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled1FieldClksyssram9Mask) != 0
}

const (
	RegisterEnabled1FieldClksyssyscfgShift = 14
	RegisterEnabled1FieldClksyssyscfgMask  = 0x4000
)

func (r *RegisterEnabled1Type) GetClksyssyscfg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled1FieldClksyssyscfgMask) != 0
}

const (
	RegisterEnabled1FieldClksyssysinfoShift = 15
	RegisterEnabled1FieldClksyssysinfoMask  = 0x8000
)

func (r *RegisterEnabled1Type) GetClksyssysinfo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled1FieldClksyssysinfoMask) != 0
}

const (
	RegisterEnabled1FieldClksystbmanShift = 16
	RegisterEnabled1FieldClksystbmanMask  = 0x10000
)

func (r *RegisterEnabled1Type) GetClksystbman() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled1FieldClksystbmanMask) != 0
}

const (
	RegisterEnabled1FieldClkrefticksShift = 17
	RegisterEnabled1FieldClkrefticksMask  = 0x20000
)

func (r *RegisterEnabled1Type) GetClkrefticks() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled1FieldClkrefticksMask) != 0
}

const (
	RegisterEnabled1FieldClksysticksShift = 18
	RegisterEnabled1FieldClksysticksMask  = 0x40000
)

func (r *RegisterEnabled1Type) GetClksysticks() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled1FieldClksysticksMask) != 0
}

const (
	RegisterEnabled1FieldClksystimer0Shift = 19
	RegisterEnabled1FieldClksystimer0Mask  = 0x80000
)

func (r *RegisterEnabled1Type) GetClksystimer0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled1FieldClksystimer0Mask) != 0
}

const (
	RegisterEnabled1FieldClksystimer1Shift = 20
	RegisterEnabled1FieldClksystimer1Mask  = 0x100000
)

func (r *RegisterEnabled1Type) GetClksystimer1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled1FieldClksystimer1Mask) != 0
}

const (
	RegisterEnabled1FieldClksystrngShift = 21
	RegisterEnabled1FieldClksystrngMask  = 0x200000
)

func (r *RegisterEnabled1Type) GetClksystrng() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled1FieldClksystrngMask) != 0
}

const (
	RegisterEnabled1FieldClkperiuart0Shift = 22
	RegisterEnabled1FieldClkperiuart0Mask  = 0x400000
)

func (r *RegisterEnabled1Type) GetClkperiuart0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled1FieldClkperiuart0Mask) != 0
}

const (
	RegisterEnabled1FieldClksysuart0Shift = 23
	RegisterEnabled1FieldClksysuart0Mask  = 0x800000
)

func (r *RegisterEnabled1Type) GetClksysuart0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled1FieldClksysuart0Mask) != 0
}

const (
	RegisterEnabled1FieldClkperiuart1Shift = 24
	RegisterEnabled1FieldClkperiuart1Mask  = 0x1000000
)

func (r *RegisterEnabled1Type) GetClkperiuart1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled1FieldClkperiuart1Mask) != 0
}

const (
	RegisterEnabled1FieldClksysuart1Shift = 25
	RegisterEnabled1FieldClksysuart1Mask  = 0x2000000
)

func (r *RegisterEnabled1Type) GetClksysuart1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled1FieldClksysuart1Mask) != 0
}

const (
	RegisterEnabled1FieldClksysusbctrlShift = 26
	RegisterEnabled1FieldClksysusbctrlMask  = 0x4000000
)

func (r *RegisterEnabled1Type) GetClksysusbctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled1FieldClksysusbctrlMask) != 0
}

const (
	RegisterEnabled1FieldClkusbShift = 27
	RegisterEnabled1FieldClkusbMask  = 0x8000000
)

func (r *RegisterEnabled1Type) GetClkusb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled1FieldClkusbMask) != 0
}

const (
	RegisterEnabled1FieldClksyswatchdogShift = 28
	RegisterEnabled1FieldClksyswatchdogMask  = 0x10000000
)

func (r *RegisterEnabled1Type) GetClksyswatchdog() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled1FieldClksyswatchdogMask) != 0
}

const (
	RegisterEnabled1FieldClksysxipShift = 29
	RegisterEnabled1FieldClksysxipMask  = 0x20000000
)

func (r *RegisterEnabled1Type) GetClksysxip() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled1FieldClksysxipMask) != 0
}

const (
	RegisterEnabled1FieldClksysxoscShift = 30
	RegisterEnabled1FieldClksysxoscMask  = 0x40000000
)

func (r *RegisterEnabled1Type) GetClksysxosc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEnabled1FieldClksysxoscMask) != 0
}

// RegisterIntrType Raw Interrupts
type RegisterIntrType uint32

func (r *RegisterIntrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrFieldClksysresusShift = 0
	RegisterIntrFieldClksysresusMask  = 0x1
)

func (r *RegisterIntrType) GetClksysresus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldClksysresusMask) != 0
}

// RegisterInteType Interrupt Enable
type RegisterInteType uint32

func (r *RegisterInteType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInteType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInteType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInteType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInteType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInteFieldClksysresusShift = 0
	RegisterInteFieldClksysresusMask  = 0x1
)

func (r *RegisterInteType) GetClksysresus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldClksysresusMask) != 0
}

func (r *RegisterInteType) SetClksysresus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldClksysresusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldClksysresusMask)
	}
}

// RegisterIntfType Interrupt Force
type RegisterIntfType uint32

func (r *RegisterIntfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntfFieldClksysresusShift = 0
	RegisterIntfFieldClksysresusMask  = 0x1
)

func (r *RegisterIntfType) GetClksysresus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldClksysresusMask) != 0
}

func (r *RegisterIntfType) SetClksysresus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldClksysresusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldClksysresusMask)
	}
}

// RegisterIntsType Interrupt status after masking & forcing
type RegisterIntsType uint32

func (r *RegisterIntsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntsFieldClksysresusShift = 0
	RegisterIntsFieldClksysresusMask  = 0x1
)

func (r *RegisterIntsType) GetClksysresus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldClksysresusMask) != 0
}
