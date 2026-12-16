//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package usbnc1

import (
	"unsafe"
	"volatile"
)

var (
	Usbnc1 = (*_usbnc1)(unsafe.Pointer(uintptr(0x402e0000)))
	Usbnc2 = (*_usbnc1)(unsafe.Pointer(uintptr(0x402e0004)))
)

type _usbnc1 struct {
	_               [2048]byte
	Usbotg1ctrl     RegisterUsbotg1ctrlType
	_               [20]byte
	Usbotg1phyctrl0 RegisterUsbotg1phyctrl0Type
}

// RegisterUsbotg1ctrlType USB OTG1 Control Register
type RegisterUsbotg1ctrlType uint32

func (r *RegisterUsbotg1ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsbotg1ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsbotg1ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsbotg1ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsbotg1ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterUsbotg1ctrlFieldOver_cur_disEnumType bool

const (
	// RegisterUsbotg1ctrlFieldOvercurdisEnumOver_cur_dis_0 Enables overcurrent detection
	RegisterUsbotg1ctrlFieldOvercurdisEnumOver_cur_dis_0 RegisterUsbotg1ctrlFieldOver_cur_disEnumType = false

	// RegisterUsbotg1ctrlFieldOvercurdisEnumOver_cur_dis_1 Disables overcurrent detection
	RegisterUsbotg1ctrlFieldOvercurdisEnumOver_cur_dis_1 RegisterUsbotg1ctrlFieldOver_cur_disEnumType = true

	RegisterUsbotg1ctrlFieldOvercurdisShift = 7
	RegisterUsbotg1ctrlFieldOvercurdisMask  = 0x80
)

// GetOvercurdis Disable OTG1 Overcurrent Detection
func (r *RegisterUsbotg1ctrlType) GetOvercurdis() RegisterUsbotg1ctrlFieldOver_cur_disEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbotg1ctrlFieldOvercurdisMask) != 0
}

// SetOvercurdis Disable OTG1 Overcurrent Detection
func (r *RegisterUsbotg1ctrlType) SetOvercurdis(value RegisterUsbotg1ctrlFieldOver_cur_disEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbotg1ctrlFieldOvercurdisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbotg1ctrlFieldOvercurdisMask)
	}
}

type RegisterUsbotg1ctrlFieldOver_cur_polEnumType bool

const (
	// RegisterUsbotg1ctrlFieldOvercurpolEnumOver_cur_pol_0 High active (high on this signal represents an overcurrent condition)
	RegisterUsbotg1ctrlFieldOvercurpolEnumOver_cur_pol_0 RegisterUsbotg1ctrlFieldOver_cur_polEnumType = false

	// RegisterUsbotg1ctrlFieldOvercurpolEnumOver_cur_pol_1 Low active (low on this signal represents an overcurrent condition)
	RegisterUsbotg1ctrlFieldOvercurpolEnumOver_cur_pol_1 RegisterUsbotg1ctrlFieldOver_cur_polEnumType = true

	RegisterUsbotg1ctrlFieldOvercurpolShift = 8
	RegisterUsbotg1ctrlFieldOvercurpolMask  = 0x100
)

// GetOvercurpol OTG1 Polarity of Overcurrent The polarity of OTG1 port overcurrent event
func (r *RegisterUsbotg1ctrlType) GetOvercurpol() RegisterUsbotg1ctrlFieldOver_cur_polEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbotg1ctrlFieldOvercurpolMask) != 0
}

// SetOvercurpol OTG1 Polarity of Overcurrent The polarity of OTG1 port overcurrent event
func (r *RegisterUsbotg1ctrlType) SetOvercurpol(value RegisterUsbotg1ctrlFieldOver_cur_polEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbotg1ctrlFieldOvercurpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbotg1ctrlFieldOvercurpolMask)
	}
}

type RegisterUsbotg1ctrlFieldPwr_polEnumType bool

const (
	// RegisterUsbotg1ctrlFieldPwrpolEnumPwr_pol_0 PMIC Power Pin is Low active.
	RegisterUsbotg1ctrlFieldPwrpolEnumPwr_pol_0 RegisterUsbotg1ctrlFieldPwr_polEnumType = false

	// RegisterUsbotg1ctrlFieldPwrpolEnumPwr_pol_1 PMIC Power Pin is High active.
	RegisterUsbotg1ctrlFieldPwrpolEnumPwr_pol_1 RegisterUsbotg1ctrlFieldPwr_polEnumType = true

	RegisterUsbotg1ctrlFieldPwrpolShift = 9
	RegisterUsbotg1ctrlFieldPwrpolMask  = 0x200
)

// GetPwrpol OTG1 Power Polarity This bit should be set according to PMIC Power Pin polarity.
func (r *RegisterUsbotg1ctrlType) GetPwrpol() RegisterUsbotg1ctrlFieldPwr_polEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbotg1ctrlFieldPwrpolMask) != 0
}

// SetPwrpol OTG1 Power Polarity This bit should be set according to PMIC Power Pin polarity.
func (r *RegisterUsbotg1ctrlType) SetPwrpol(value RegisterUsbotg1ctrlFieldPwr_polEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbotg1ctrlFieldPwrpolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbotg1ctrlFieldPwrpolMask)
	}
}

type RegisterUsbotg1ctrlFieldWieEnumType bool

const (
	// RegisterUsbotg1ctrlFieldWieEnumWie_0 Interrupt Disabled
	RegisterUsbotg1ctrlFieldWieEnumWie_0 RegisterUsbotg1ctrlFieldWieEnumType = false

	// RegisterUsbotg1ctrlFieldWieEnumWie_1 Interrupt Enabled
	RegisterUsbotg1ctrlFieldWieEnumWie_1 RegisterUsbotg1ctrlFieldWieEnumType = true

	RegisterUsbotg1ctrlFieldWieShift = 10
	RegisterUsbotg1ctrlFieldWieMask  = 0x400
)

// GetWie OTG1 Wake-up Interrupt Enable This bit enables or disables the OTG1 wake-up interrupt
func (r *RegisterUsbotg1ctrlType) GetWie() RegisterUsbotg1ctrlFieldWieEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbotg1ctrlFieldWieMask) != 0
}

// SetWie OTG1 Wake-up Interrupt Enable This bit enables or disables the OTG1 wake-up interrupt
func (r *RegisterUsbotg1ctrlType) SetWie(value RegisterUsbotg1ctrlFieldWieEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbotg1ctrlFieldWieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbotg1ctrlFieldWieMask)
	}
}

type RegisterUsbotg1ctrlFieldWkup_sw_enEnumType bool

const (
	// RegisterUsbotg1ctrlFieldWkupswenEnumWkup_sw_en_0 Disable
	RegisterUsbotg1ctrlFieldWkupswenEnumWkup_sw_en_0 RegisterUsbotg1ctrlFieldWkup_sw_enEnumType = false

	// RegisterUsbotg1ctrlFieldWkupswenEnumWkup_sw_en_1 Enable
	RegisterUsbotg1ctrlFieldWkupswenEnumWkup_sw_en_1 RegisterUsbotg1ctrlFieldWkup_sw_enEnumType = true

	RegisterUsbotg1ctrlFieldWkupswenShift = 14
	RegisterUsbotg1ctrlFieldWkupswenMask  = 0x4000
)

// GetWkupswen OTG1 Software Wake-up Enable
func (r *RegisterUsbotg1ctrlType) GetWkupswen() RegisterUsbotg1ctrlFieldWkup_sw_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbotg1ctrlFieldWkupswenMask) != 0
}

// SetWkupswen OTG1 Software Wake-up Enable
func (r *RegisterUsbotg1ctrlType) SetWkupswen(value RegisterUsbotg1ctrlFieldWkup_sw_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbotg1ctrlFieldWkupswenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbotg1ctrlFieldWkupswenMask)
	}
}

type RegisterUsbotg1ctrlFieldWkup_swEnumType bool

const (
	// RegisterUsbotg1ctrlFieldWkupswEnumWkup_sw_0 Inactive
	RegisterUsbotg1ctrlFieldWkupswEnumWkup_sw_0 RegisterUsbotg1ctrlFieldWkup_swEnumType = false

	// RegisterUsbotg1ctrlFieldWkupswEnumWkup_sw_1 Force wake-up
	RegisterUsbotg1ctrlFieldWkupswEnumWkup_sw_1 RegisterUsbotg1ctrlFieldWkup_swEnumType = true

	RegisterUsbotg1ctrlFieldWkupswShift = 15
	RegisterUsbotg1ctrlFieldWkupswMask  = 0x8000
)

// GetWkupsw OTG1 Software Wake-up
func (r *RegisterUsbotg1ctrlType) GetWkupsw() RegisterUsbotg1ctrlFieldWkup_swEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbotg1ctrlFieldWkupswMask) != 0
}

// SetWkupsw OTG1 Software Wake-up
func (r *RegisterUsbotg1ctrlType) SetWkupsw(value RegisterUsbotg1ctrlFieldWkup_swEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbotg1ctrlFieldWkupswMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbotg1ctrlFieldWkupswMask)
	}
}

type RegisterUsbotg1ctrlFieldWkup_id_enEnumType bool

const (
	// RegisterUsbotg1ctrlFieldWkupidenEnumWkup_id_en_0 Disable
	RegisterUsbotg1ctrlFieldWkupidenEnumWkup_id_en_0 RegisterUsbotg1ctrlFieldWkup_id_enEnumType = false

	// RegisterUsbotg1ctrlFieldWkupidenEnumWkup_id_en_1 Enable
	RegisterUsbotg1ctrlFieldWkupidenEnumWkup_id_en_1 RegisterUsbotg1ctrlFieldWkup_id_enEnumType = true

	RegisterUsbotg1ctrlFieldWkupidenShift = 16
	RegisterUsbotg1ctrlFieldWkupidenMask  = 0x10000
)

// GetWkupiden OTG1 Wake-up on ID change enable
func (r *RegisterUsbotg1ctrlType) GetWkupiden() RegisterUsbotg1ctrlFieldWkup_id_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbotg1ctrlFieldWkupidenMask) != 0
}

// SetWkupiden OTG1 Wake-up on ID change enable
func (r *RegisterUsbotg1ctrlType) SetWkupiden(value RegisterUsbotg1ctrlFieldWkup_id_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbotg1ctrlFieldWkupidenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbotg1ctrlFieldWkupidenMask)
	}
}

type RegisterUsbotg1ctrlFieldWkup_vbus_enEnumType bool

const (
	// RegisterUsbotg1ctrlFieldWkupvbusenEnumWkup_vbus_en_0 Disable
	RegisterUsbotg1ctrlFieldWkupvbusenEnumWkup_vbus_en_0 RegisterUsbotg1ctrlFieldWkup_vbus_enEnumType = false

	// RegisterUsbotg1ctrlFieldWkupvbusenEnumWkup_vbus_en_1 Enable
	RegisterUsbotg1ctrlFieldWkupvbusenEnumWkup_vbus_en_1 RegisterUsbotg1ctrlFieldWkup_vbus_enEnumType = true

	RegisterUsbotg1ctrlFieldWkupvbusenShift = 17
	RegisterUsbotg1ctrlFieldWkupvbusenMask  = 0x20000
)

// GetWkupvbusen OTG1 wake-up on VBUS change enable
func (r *RegisterUsbotg1ctrlType) GetWkupvbusen() RegisterUsbotg1ctrlFieldWkup_vbus_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbotg1ctrlFieldWkupvbusenMask) != 0
}

// SetWkupvbusen OTG1 wake-up on VBUS change enable
func (r *RegisterUsbotg1ctrlType) SetWkupvbusen(value RegisterUsbotg1ctrlFieldWkup_vbus_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbotg1ctrlFieldWkupvbusenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbotg1ctrlFieldWkupvbusenMask)
	}
}

type RegisterUsbotg1ctrlFieldWkup_dpdm_enEnumType bool

const (
	// RegisterUsbotg1ctrlFieldWkupdpdmenEnumWkup_dpdm_en_0 DPDM changes wake-up to be disabled only when VBUS is 0.
	RegisterUsbotg1ctrlFieldWkupdpdmenEnumWkup_dpdm_en_0 RegisterUsbotg1ctrlFieldWkup_dpdm_enEnumType = false

	// RegisterUsbotg1ctrlFieldWkupdpdmenEnumWkup_dpdm_en_1 (Default) DPDM changes wake-up to be enabled, it is for device only.
	RegisterUsbotg1ctrlFieldWkupdpdmenEnumWkup_dpdm_en_1 RegisterUsbotg1ctrlFieldWkup_dpdm_enEnumType = true

	RegisterUsbotg1ctrlFieldWkupdpdmenShift = 29
	RegisterUsbotg1ctrlFieldWkupdpdmenMask  = 0x20000000
)

// GetWkupdpdmen Wake-up on DPDM change enable
func (r *RegisterUsbotg1ctrlType) GetWkupdpdmen() RegisterUsbotg1ctrlFieldWkup_dpdm_enEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbotg1ctrlFieldWkupdpdmenMask) != 0
}

// SetWkupdpdmen Wake-up on DPDM change enable
func (r *RegisterUsbotg1ctrlType) SetWkupdpdmen(value RegisterUsbotg1ctrlFieldWkup_dpdm_enEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbotg1ctrlFieldWkupdpdmenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbotg1ctrlFieldWkupdpdmenMask)
	}
}

type RegisterUsbotg1ctrlFieldWirEnumType bool

const (
	// RegisterUsbotg1ctrlFieldWirEnumWir_0 No wake-up interrupt request received
	RegisterUsbotg1ctrlFieldWirEnumWir_0 RegisterUsbotg1ctrlFieldWirEnumType = false

	// RegisterUsbotg1ctrlFieldWirEnumWir_1 Wake-up Interrupt Request received
	RegisterUsbotg1ctrlFieldWirEnumWir_1 RegisterUsbotg1ctrlFieldWirEnumType = true

	RegisterUsbotg1ctrlFieldWirShift = 31
	RegisterUsbotg1ctrlFieldWirMask  = 0x80000000
)

// GetWir OTG1 Wake-up Interrupt Request This bit indicates that a wake-up interrupt request is received on the OTG1 port
func (r *RegisterUsbotg1ctrlType) GetWir() RegisterUsbotg1ctrlFieldWirEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbotg1ctrlFieldWirMask) != 0
}

// RegisterUsbotg1phyctrl0Type OTG1 UTMI PHY Control 0 Register
type RegisterUsbotg1phyctrl0Type uint32

func (r *RegisterUsbotg1phyctrl0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsbotg1phyctrl0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsbotg1phyctrl0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsbotg1phyctrl0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsbotg1phyctrl0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterUsbotg1phyctrl0FieldUtmi_clk_vldEnumType bool

const (
	// RegisterUsbotg1phyctrl0FieldUtmiclkvldEnumUtmi_clk_vld_0 Invalid
	RegisterUsbotg1phyctrl0FieldUtmiclkvldEnumUtmi_clk_vld_0 RegisterUsbotg1phyctrl0FieldUtmi_clk_vldEnumType = false

	// RegisterUsbotg1phyctrl0FieldUtmiclkvldEnumUtmi_clk_vld_1 Valid
	RegisterUsbotg1phyctrl0FieldUtmiclkvldEnumUtmi_clk_vld_1 RegisterUsbotg1phyctrl0FieldUtmi_clk_vldEnumType = true

	RegisterUsbotg1phyctrl0FieldUtmiclkvldShift = 31
	RegisterUsbotg1phyctrl0FieldUtmiclkvldMask  = 0x80000000
)

// GetUtmiclkvld Indicating whether OTG1 UTMI PHY clock is valid
func (r *RegisterUsbotg1phyctrl0Type) GetUtmiclkvld() RegisterUsbotg1phyctrl0FieldUtmi_clk_vldEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbotg1phyctrl0FieldUtmiclkvldMask) != 0
}

// SetUtmiclkvld Indicating whether OTG1 UTMI PHY clock is valid
func (r *RegisterUsbotg1phyctrl0Type) SetUtmiclkvld(value RegisterUsbotg1phyctrl0FieldUtmi_clk_vldEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbotg1phyctrl0FieldUtmiclkvldMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbotg1phyctrl0FieldUtmiclkvldMask)
	}
}
