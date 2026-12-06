//go:build riscv && rv32 && rv32imc && esp32c3

package apb_ctrl

import (
	"unsafe"
	"volatile"
)

var (
	ApbCtrl = (*_apbCtrl)(unsafe.Pointer(uintptr(0x60026000)))
)

type _apbCtrl struct {
	Sysclkconf        RegisterSysclkconfType
	Tickconf          RegisterTickconfType
	Clkouten          RegisterClkoutenType
	Wifibbcfg         RegisterWifibbcfgType
	Wifibbcfg2        RegisterWifibbcfg2Type
	Wificlken         RegisterWificlkenType
	Wifirsten         RegisterWifirstenType
	Hostinfsel        RegisterHostinfselType
	Extmempmslock     RegisterExtmempmslockType
	_                 [4]byte
	Flashace0attr     RegisterFlashace0attrType
	Flashace1attr     RegisterFlashace1attrType
	Flashace2attr     RegisterFlashace2attrType
	Flashace3attr     RegisterFlashace3attrType
	Flashace0addr     RegisterFlashace0addrType
	Flashace1addr     RegisterFlashace1addrType
	Flashace2addr     RegisterFlashace2addrType
	Flashace3addr     RegisterFlashace3addrType
	Flashace0size     RegisterFlashace0sizeType
	Flashace1size     RegisterFlashace1sizeType
	Flashace2size     RegisterFlashace2sizeType
	Flashace3size     RegisterFlashace3sizeType
	_                 [48]byte
	Spimempmsctrl     RegisterSpimempmsctrlType
	Spimemrejectaddr  RegisterSpimemrejectaddrType
	Sdioctrl          RegisterSdioctrlType
	Redcysig0         RegisterRedcysig0Type
	Redcysig1         RegisterRedcysig1Type
	Frontendmempd     RegisterFrontendmempdType
	Retentionctrl     RegisterRetentionctrlType
	Clkgateforceon    RegisterClkgateforceonType
	Mempowerdown      RegisterMempowerdownType
	Mempowerup        RegisterMempowerupType
	Rnddata           RegisterRnddataType
	Peribackupconfig  RegisterPeribackupconfigType
	Peribackupapbaddr RegisterPeribackupapbaddrType
	Peribackupmemaddr RegisterPeribackupmemaddrType
	Peribackupintraw  RegisterPeribackupintrawType
	Peribackupintst   RegisterPeribackupintstType
	Peribackupintena  RegisterPeribackupintenaType
	_                 [4]byte
	Peribackupintclr  RegisterPeribackupintclrType
	_                 [808]byte
	Date              RegisterDateType
}

// RegisterSysclkconfType APB_CTRL_SYSCLK_CONF_REG
type RegisterSysclkconfType uint32

func (r *RegisterSysclkconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSysclkconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSysclkconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSysclkconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSysclkconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSysclkconfFieldPredivcntShift = 0
	RegisterSysclkconfFieldPredivcntMask  = 0x3ff
)

// GetPredivcnt reg_pre_div_cnt
func (r *RegisterSysclkconfType) GetPredivcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSysclkconfFieldPredivcntMask) >> RegisterSysclkconfFieldPredivcntShift)
}

// SetPredivcnt reg_pre_div_cnt
func (r *RegisterSysclkconfType) SetPredivcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSysclkconfFieldPredivcntMask)|(uint32(value)<<RegisterSysclkconfFieldPredivcntShift))
}

const (
	RegisterSysclkconfFieldClk320menShift = 10
	RegisterSysclkconfFieldClk320menMask  = 0x400
)

// GetClk320men reg_clk_320m_en
func (r *RegisterSysclkconfType) GetClk320men() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysclkconfFieldClk320menMask) != 0
}

// SetClk320men reg_clk_320m_en
func (r *RegisterSysclkconfType) SetClk320men(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSysclkconfFieldClk320menMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSysclkconfFieldClk320menMask)
	}
}

const (
	RegisterSysclkconfFieldClkenShift = 11
	RegisterSysclkconfFieldClkenMask  = 0x800
)

// GetClken reg_clk_en
func (r *RegisterSysclkconfType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysclkconfFieldClkenMask) != 0
}

// SetClken reg_clk_en
func (r *RegisterSysclkconfType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSysclkconfFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSysclkconfFieldClkenMask)
	}
}

const (
	RegisterSysclkconfFieldRsttickcntShift = 12
	RegisterSysclkconfFieldRsttickcntMask  = 0x1000
)

// GetRsttickcnt reg_rst_tick_cnt
func (r *RegisterSysclkconfType) GetRsttickcnt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysclkconfFieldRsttickcntMask) != 0
}

// SetRsttickcnt reg_rst_tick_cnt
func (r *RegisterSysclkconfType) SetRsttickcnt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSysclkconfFieldRsttickcntMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSysclkconfFieldRsttickcntMask)
	}
}

// RegisterTickconfType APB_CTRL_TICK_CONF_REG
type RegisterTickconfType uint32

func (r *RegisterTickconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTickconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTickconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTickconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTickconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTickconfFieldXtalticknumShift = 0
	RegisterTickconfFieldXtalticknumMask  = 0xff
)

// GetXtalticknum reg_xtal_tick_num
func (r *RegisterTickconfType) GetXtalticknum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTickconfFieldXtalticknumMask) >> RegisterTickconfFieldXtalticknumShift)
}

// SetXtalticknum reg_xtal_tick_num
func (r *RegisterTickconfType) SetXtalticknum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTickconfFieldXtalticknumMask)|(uint32(value)<<RegisterTickconfFieldXtalticknumShift))
}

const (
	RegisterTickconfFieldCk8mticknumShift = 8
	RegisterTickconfFieldCk8mticknumMask  = 0xff00
)

// GetCk8mticknum reg_ck8m_tick_num
func (r *RegisterTickconfType) GetCk8mticknum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTickconfFieldCk8mticknumMask) >> RegisterTickconfFieldCk8mticknumShift)
}

// SetCk8mticknum reg_ck8m_tick_num
func (r *RegisterTickconfType) SetCk8mticknum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTickconfFieldCk8mticknumMask)|(uint32(value)<<RegisterTickconfFieldCk8mticknumShift))
}

const (
	RegisterTickconfFieldTickenableShift = 16
	RegisterTickconfFieldTickenableMask  = 0x10000
)

// GetTickenable reg_tick_enable
func (r *RegisterTickconfType) GetTickenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTickconfFieldTickenableMask) != 0
}

// SetTickenable reg_tick_enable
func (r *RegisterTickconfType) SetTickenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTickconfFieldTickenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTickconfFieldTickenableMask)
	}
}

// RegisterClkoutenType APB_CTRL_CLK_OUT_EN_REG
type RegisterClkoutenType uint32

func (r *RegisterClkoutenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkoutenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkoutenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkoutenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkoutenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkoutenFieldClk20oenShift = 0
	RegisterClkoutenFieldClk20oenMask  = 0x1
)

// GetClk20oen reg_clk20_oen
func (r *RegisterClkoutenType) GetClk20oen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClk20oenMask) != 0
}

// SetClk20oen reg_clk20_oen
func (r *RegisterClkoutenType) SetClk20oen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkoutenFieldClk20oenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkoutenFieldClk20oenMask)
	}
}

const (
	RegisterClkoutenFieldClk22oenShift = 1
	RegisterClkoutenFieldClk22oenMask  = 0x2
)

// GetClk22oen reg_clk22_oen
func (r *RegisterClkoutenType) GetClk22oen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClk22oenMask) != 0
}

// SetClk22oen reg_clk22_oen
func (r *RegisterClkoutenType) SetClk22oen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkoutenFieldClk22oenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkoutenFieldClk22oenMask)
	}
}

const (
	RegisterClkoutenFieldClk44oenShift = 2
	RegisterClkoutenFieldClk44oenMask  = 0x4
)

// GetClk44oen reg_clk44_oen
func (r *RegisterClkoutenType) GetClk44oen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClk44oenMask) != 0
}

// SetClk44oen reg_clk44_oen
func (r *RegisterClkoutenType) SetClk44oen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkoutenFieldClk44oenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkoutenFieldClk44oenMask)
	}
}

const (
	RegisterClkoutenFieldClkbboenShift = 3
	RegisterClkoutenFieldClkbboenMask  = 0x8
)

// GetClkbboen reg_clk_bb_oen
func (r *RegisterClkoutenType) GetClkbboen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClkbboenMask) != 0
}

// SetClkbboen reg_clk_bb_oen
func (r *RegisterClkoutenType) SetClkbboen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkoutenFieldClkbboenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkoutenFieldClkbboenMask)
	}
}

const (
	RegisterClkoutenFieldClk80oenShift = 4
	RegisterClkoutenFieldClk80oenMask  = 0x10
)

// GetClk80oen reg_clk80_oen
func (r *RegisterClkoutenType) GetClk80oen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClk80oenMask) != 0
}

// SetClk80oen reg_clk80_oen
func (r *RegisterClkoutenType) SetClk80oen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkoutenFieldClk80oenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkoutenFieldClk80oenMask)
	}
}

const (
	RegisterClkoutenFieldClk160oenShift = 5
	RegisterClkoutenFieldClk160oenMask  = 0x20
)

// GetClk160oen reg_clk160_oen
func (r *RegisterClkoutenType) GetClk160oen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClk160oenMask) != 0
}

// SetClk160oen reg_clk160_oen
func (r *RegisterClkoutenType) SetClk160oen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkoutenFieldClk160oenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkoutenFieldClk160oenMask)
	}
}

const (
	RegisterClkoutenFieldClk320moenShift = 6
	RegisterClkoutenFieldClk320moenMask  = 0x40
)

// GetClk320moen reg_clk_320m_oen
func (r *RegisterClkoutenType) GetClk320moen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClk320moenMask) != 0
}

// SetClk320moen reg_clk_320m_oen
func (r *RegisterClkoutenType) SetClk320moen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkoutenFieldClk320moenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkoutenFieldClk320moenMask)
	}
}

const (
	RegisterClkoutenFieldClkadcinfoenShift = 7
	RegisterClkoutenFieldClkadcinfoenMask  = 0x80
)

// GetClkadcinfoen reg_clk_adc_inf_oen
func (r *RegisterClkoutenType) GetClkadcinfoen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClkadcinfoenMask) != 0
}

// SetClkadcinfoen reg_clk_adc_inf_oen
func (r *RegisterClkoutenType) SetClkadcinfoen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkoutenFieldClkadcinfoenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkoutenFieldClkadcinfoenMask)
	}
}

const (
	RegisterClkoutenFieldClkdaccpuoenShift = 8
	RegisterClkoutenFieldClkdaccpuoenMask  = 0x100
)

// GetClkdaccpuoen reg_clk_dac_cpu_oen
func (r *RegisterClkoutenType) GetClkdaccpuoen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClkdaccpuoenMask) != 0
}

// SetClkdaccpuoen reg_clk_dac_cpu_oen
func (r *RegisterClkoutenType) SetClkdaccpuoen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkoutenFieldClkdaccpuoenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkoutenFieldClkdaccpuoenMask)
	}
}

const (
	RegisterClkoutenFieldClk40xbboenShift = 9
	RegisterClkoutenFieldClk40xbboenMask  = 0x200
)

// GetClk40xbboen reg_clk40x_bb_oen
func (r *RegisterClkoutenType) GetClk40xbboen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClk40xbboenMask) != 0
}

// SetClk40xbboen reg_clk40x_bb_oen
func (r *RegisterClkoutenType) SetClk40xbboen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkoutenFieldClk40xbboenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkoutenFieldClk40xbboenMask)
	}
}

const (
	RegisterClkoutenFieldClkxtaloenShift = 10
	RegisterClkoutenFieldClkxtaloenMask  = 0x400
)

// GetClkxtaloen reg_clk_xtal_oen
func (r *RegisterClkoutenType) GetClkxtaloen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClkxtaloenMask) != 0
}

// SetClkxtaloen reg_clk_xtal_oen
func (r *RegisterClkoutenType) SetClkxtaloen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkoutenFieldClkxtaloenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkoutenFieldClkxtaloenMask)
	}
}

// RegisterWifibbcfgType APB_CTRL_WIFI_BB_CFG_REG
type RegisterWifibbcfgType uint32

func (r *RegisterWifibbcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWifibbcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWifibbcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWifibbcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWifibbcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWifibbcfgFieldWifibbcfgShift = 0
	RegisterWifibbcfgFieldWifibbcfgMask  = 0xffffffff
)

// GetWifibbcfg reg_wifi_bb_cfg
func (r *RegisterWifibbcfgType) GetWifibbcfg() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWifibbcfgFieldWifibbcfgMask) >> RegisterWifibbcfgFieldWifibbcfgShift)
}

// SetWifibbcfg reg_wifi_bb_cfg
func (r *RegisterWifibbcfgType) SetWifibbcfg(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWifibbcfgFieldWifibbcfgMask)|(uint32(value)<<RegisterWifibbcfgFieldWifibbcfgShift))
}

// RegisterWifibbcfg2Type APB_CTRL_WIFI_BB_CFG_2_REG
type RegisterWifibbcfg2Type uint32

func (r *RegisterWifibbcfg2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWifibbcfg2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWifibbcfg2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWifibbcfg2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWifibbcfg2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWifibbcfg2FieldWifibbcfg2Shift = 0
	RegisterWifibbcfg2FieldWifibbcfg2Mask  = 0xffffffff
)

// GetWifibbcfg2 reg_wifi_bb_cfg_2
func (r *RegisterWifibbcfg2Type) GetWifibbcfg2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWifibbcfg2FieldWifibbcfg2Mask) >> RegisterWifibbcfg2FieldWifibbcfg2Shift)
}

// SetWifibbcfg2 reg_wifi_bb_cfg_2
func (r *RegisterWifibbcfg2Type) SetWifibbcfg2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWifibbcfg2FieldWifibbcfg2Mask)|(uint32(value)<<RegisterWifibbcfg2FieldWifibbcfg2Shift))
}

// RegisterWificlkenType APB_CTRL_WIFI_CLK_EN_REG
type RegisterWificlkenType uint32

func (r *RegisterWificlkenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWificlkenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWificlkenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWificlkenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWificlkenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWificlkenFieldWificlkenShift = 0
	RegisterWificlkenFieldWificlkenMask  = 0xffffffff
)

// GetWificlken reg_wifi_clk_en
func (r *RegisterWificlkenType) GetWificlken() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWificlkenFieldWificlkenMask) >> RegisterWificlkenFieldWificlkenShift)
}

// SetWificlken reg_wifi_clk_en
func (r *RegisterWificlkenType) SetWificlken(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWificlkenFieldWificlkenMask)|(uint32(value)<<RegisterWificlkenFieldWificlkenShift))
}

// RegisterWifirstenType APB_CTRL_WIFI_RST_EN_REG
type RegisterWifirstenType uint32

func (r *RegisterWifirstenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWifirstenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWifirstenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWifirstenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWifirstenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWifirstenFieldWifirstShift = 0
	RegisterWifirstenFieldWifirstMask  = 0xffffffff
)

// GetWifirst reg_wifi_rst
func (r *RegisterWifirstenType) GetWifirst() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWifirstenFieldWifirstMask) >> RegisterWifirstenFieldWifirstShift)
}

// SetWifirst reg_wifi_rst
func (r *RegisterWifirstenType) SetWifirst(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWifirstenFieldWifirstMask)|(uint32(value)<<RegisterWifirstenFieldWifirstShift))
}

// RegisterHostinfselType APB_CTRL_HOST_INF_SEL_REG
type RegisterHostinfselType uint32

func (r *RegisterHostinfselType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostinfselType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostinfselType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostinfselType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostinfselType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostinfselFieldPeriioswapShift = 0
	RegisterHostinfselFieldPeriioswapMask  = 0xff
)

// GetPeriioswap reg_peri_io_swap
func (r *RegisterHostinfselType) GetPeriioswap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostinfselFieldPeriioswapMask) >> RegisterHostinfselFieldPeriioswapShift)
}

// SetPeriioswap reg_peri_io_swap
func (r *RegisterHostinfselType) SetPeriioswap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostinfselFieldPeriioswapMask)|(uint32(value)<<RegisterHostinfselFieldPeriioswapShift))
}

// RegisterExtmempmslockType APB_CTRL_EXT_MEM_PMS_LOCK_REG
type RegisterExtmempmslockType uint32

func (r *RegisterExtmempmslockType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterExtmempmslockType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterExtmempmslockType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterExtmempmslockType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterExtmempmslockType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterExtmempmslockFieldExtmempmslockShift = 0
	RegisterExtmempmslockFieldExtmempmslockMask  = 0x1
)

// GetExtmempmslock reg_ext_mem_pms_lock
func (r *RegisterExtmempmslockType) GetExtmempmslock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtmempmslockFieldExtmempmslockMask) != 0
}

// SetExtmempmslock reg_ext_mem_pms_lock
func (r *RegisterExtmempmslockType) SetExtmempmslock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtmempmslockFieldExtmempmslockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtmempmslockFieldExtmempmslockMask)
	}
}

// RegisterFlashace0attrType APB_CTRL_FLASH_ACE0_ATTR_REG
type RegisterFlashace0attrType uint32

func (r *RegisterFlashace0attrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFlashace0attrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFlashace0attrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFlashace0attrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFlashace0attrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFlashace0attrFieldFlashace0attrShift = 0
	RegisterFlashace0attrFieldFlashace0attrMask  = 0x3
)

// GetFlashace0attr reg_flash_ace0_attr
func (r *RegisterFlashace0attrType) GetFlashace0attr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace0attrFieldFlashace0attrMask) >> RegisterFlashace0attrFieldFlashace0attrShift)
}

// SetFlashace0attr reg_flash_ace0_attr
func (r *RegisterFlashace0attrType) SetFlashace0attr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace0attrFieldFlashace0attrMask)|(uint32(value)<<RegisterFlashace0attrFieldFlashace0attrShift))
}

// RegisterFlashace1attrType APB_CTRL_FLASH_ACE1_ATTR_REG
type RegisterFlashace1attrType uint32

func (r *RegisterFlashace1attrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFlashace1attrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFlashace1attrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFlashace1attrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFlashace1attrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFlashace1attrFieldFlashace1attrShift = 0
	RegisterFlashace1attrFieldFlashace1attrMask  = 0x3
)

// GetFlashace1attr reg_flash_ace1_attr
func (r *RegisterFlashace1attrType) GetFlashace1attr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace1attrFieldFlashace1attrMask) >> RegisterFlashace1attrFieldFlashace1attrShift)
}

// SetFlashace1attr reg_flash_ace1_attr
func (r *RegisterFlashace1attrType) SetFlashace1attr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace1attrFieldFlashace1attrMask)|(uint32(value)<<RegisterFlashace1attrFieldFlashace1attrShift))
}

// RegisterFlashace2attrType APB_CTRL_FLASH_ACE2_ATTR_REG
type RegisterFlashace2attrType uint32

func (r *RegisterFlashace2attrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFlashace2attrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFlashace2attrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFlashace2attrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFlashace2attrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFlashace2attrFieldFlashace2attrShift = 0
	RegisterFlashace2attrFieldFlashace2attrMask  = 0x3
)

// GetFlashace2attr reg_flash_ace2_attr
func (r *RegisterFlashace2attrType) GetFlashace2attr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace2attrFieldFlashace2attrMask) >> RegisterFlashace2attrFieldFlashace2attrShift)
}

// SetFlashace2attr reg_flash_ace2_attr
func (r *RegisterFlashace2attrType) SetFlashace2attr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace2attrFieldFlashace2attrMask)|(uint32(value)<<RegisterFlashace2attrFieldFlashace2attrShift))
}

// RegisterFlashace3attrType APB_CTRL_FLASH_ACE3_ATTR_REG
type RegisterFlashace3attrType uint32

func (r *RegisterFlashace3attrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFlashace3attrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFlashace3attrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFlashace3attrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFlashace3attrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFlashace3attrFieldFlashace3attrShift = 0
	RegisterFlashace3attrFieldFlashace3attrMask  = 0x3
)

// GetFlashace3attr reg_flash_ace3_attr
func (r *RegisterFlashace3attrType) GetFlashace3attr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace3attrFieldFlashace3attrMask) >> RegisterFlashace3attrFieldFlashace3attrShift)
}

// SetFlashace3attr reg_flash_ace3_attr
func (r *RegisterFlashace3attrType) SetFlashace3attr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace3attrFieldFlashace3attrMask)|(uint32(value)<<RegisterFlashace3attrFieldFlashace3attrShift))
}

// RegisterFlashace0addrType APB_CTRL_FLASH_ACE0_ADDR_REG
type RegisterFlashace0addrType uint32

func (r *RegisterFlashace0addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFlashace0addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFlashace0addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFlashace0addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFlashace0addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFlashace0addrFieldSShift = 0
	RegisterFlashace0addrFieldSMask  = 0xffffffff
)

// GetS reg_flash_ace0_addr_s
func (r *RegisterFlashace0addrType) GetS() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace0addrFieldSMask) >> RegisterFlashace0addrFieldSShift)
}

// SetS reg_flash_ace0_addr_s
func (r *RegisterFlashace0addrType) SetS(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace0addrFieldSMask)|(uint32(value)<<RegisterFlashace0addrFieldSShift))
}

// RegisterFlashace1addrType APB_CTRL_FLASH_ACE1_ADDR_REG
type RegisterFlashace1addrType uint32

func (r *RegisterFlashace1addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFlashace1addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFlashace1addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFlashace1addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFlashace1addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFlashace1addrFieldSShift = 0
	RegisterFlashace1addrFieldSMask  = 0xffffffff
)

// GetS reg_flash_ace1_addr_s
func (r *RegisterFlashace1addrType) GetS() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace1addrFieldSMask) >> RegisterFlashace1addrFieldSShift)
}

// SetS reg_flash_ace1_addr_s
func (r *RegisterFlashace1addrType) SetS(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace1addrFieldSMask)|(uint32(value)<<RegisterFlashace1addrFieldSShift))
}

// RegisterFlashace2addrType APB_CTRL_FLASH_ACE2_ADDR_REG
type RegisterFlashace2addrType uint32

func (r *RegisterFlashace2addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFlashace2addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFlashace2addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFlashace2addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFlashace2addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFlashace2addrFieldSShift = 0
	RegisterFlashace2addrFieldSMask  = 0xffffffff
)

// GetS reg_flash_ace2_addr_s
func (r *RegisterFlashace2addrType) GetS() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace2addrFieldSMask) >> RegisterFlashace2addrFieldSShift)
}

// SetS reg_flash_ace2_addr_s
func (r *RegisterFlashace2addrType) SetS(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace2addrFieldSMask)|(uint32(value)<<RegisterFlashace2addrFieldSShift))
}

// RegisterFlashace3addrType APB_CTRL_FLASH_ACE3_ADDR_REG
type RegisterFlashace3addrType uint32

func (r *RegisterFlashace3addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFlashace3addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFlashace3addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFlashace3addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFlashace3addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFlashace3addrFieldSShift = 0
	RegisterFlashace3addrFieldSMask  = 0xffffffff
)

// GetS reg_flash_ace3_addr_s
func (r *RegisterFlashace3addrType) GetS() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace3addrFieldSMask) >> RegisterFlashace3addrFieldSShift)
}

// SetS reg_flash_ace3_addr_s
func (r *RegisterFlashace3addrType) SetS(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace3addrFieldSMask)|(uint32(value)<<RegisterFlashace3addrFieldSShift))
}

// RegisterFlashace0sizeType APB_CTRL_FLASH_ACE0_SIZE_REG
type RegisterFlashace0sizeType uint32

func (r *RegisterFlashace0sizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFlashace0sizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFlashace0sizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFlashace0sizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFlashace0sizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFlashace0sizeFieldFlashace0sizeShift = 0
	RegisterFlashace0sizeFieldFlashace0sizeMask  = 0x1fff
)

// GetFlashace0size reg_flash_ace0_size
func (r *RegisterFlashace0sizeType) GetFlashace0size() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace0sizeFieldFlashace0sizeMask) >> RegisterFlashace0sizeFieldFlashace0sizeShift)
}

// SetFlashace0size reg_flash_ace0_size
func (r *RegisterFlashace0sizeType) SetFlashace0size(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace0sizeFieldFlashace0sizeMask)|(uint32(value)<<RegisterFlashace0sizeFieldFlashace0sizeShift))
}

// RegisterFlashace1sizeType APB_CTRL_FLASH_ACE1_SIZE_REG
type RegisterFlashace1sizeType uint32

func (r *RegisterFlashace1sizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFlashace1sizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFlashace1sizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFlashace1sizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFlashace1sizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFlashace1sizeFieldFlashace1sizeShift = 0
	RegisterFlashace1sizeFieldFlashace1sizeMask  = 0x1fff
)

// GetFlashace1size reg_flash_ace1_size
func (r *RegisterFlashace1sizeType) GetFlashace1size() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace1sizeFieldFlashace1sizeMask) >> RegisterFlashace1sizeFieldFlashace1sizeShift)
}

// SetFlashace1size reg_flash_ace1_size
func (r *RegisterFlashace1sizeType) SetFlashace1size(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace1sizeFieldFlashace1sizeMask)|(uint32(value)<<RegisterFlashace1sizeFieldFlashace1sizeShift))
}

// RegisterFlashace2sizeType APB_CTRL_FLASH_ACE2_SIZE_REG
type RegisterFlashace2sizeType uint32

func (r *RegisterFlashace2sizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFlashace2sizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFlashace2sizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFlashace2sizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFlashace2sizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFlashace2sizeFieldFlashace2sizeShift = 0
	RegisterFlashace2sizeFieldFlashace2sizeMask  = 0x1fff
)

// GetFlashace2size reg_flash_ace2_size
func (r *RegisterFlashace2sizeType) GetFlashace2size() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace2sizeFieldFlashace2sizeMask) >> RegisterFlashace2sizeFieldFlashace2sizeShift)
}

// SetFlashace2size reg_flash_ace2_size
func (r *RegisterFlashace2sizeType) SetFlashace2size(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace2sizeFieldFlashace2sizeMask)|(uint32(value)<<RegisterFlashace2sizeFieldFlashace2sizeShift))
}

// RegisterFlashace3sizeType APB_CTRL_FLASH_ACE3_SIZE_REG
type RegisterFlashace3sizeType uint32

func (r *RegisterFlashace3sizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFlashace3sizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFlashace3sizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFlashace3sizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFlashace3sizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFlashace3sizeFieldFlashace3sizeShift = 0
	RegisterFlashace3sizeFieldFlashace3sizeMask  = 0x1fff
)

// GetFlashace3size reg_flash_ace3_size
func (r *RegisterFlashace3sizeType) GetFlashace3size() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace3sizeFieldFlashace3sizeMask) >> RegisterFlashace3sizeFieldFlashace3sizeShift)
}

// SetFlashace3size reg_flash_ace3_size
func (r *RegisterFlashace3sizeType) SetFlashace3size(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace3sizeFieldFlashace3sizeMask)|(uint32(value)<<RegisterFlashace3sizeFieldFlashace3sizeShift))
}

// RegisterSpimempmsctrlType APB_CTRL_SPI_MEM_PMS_CTRL_REG
type RegisterSpimempmsctrlType uint32

func (r *RegisterSpimempmsctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpimempmsctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpimempmsctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpimempmsctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpimempmsctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpimempmsctrlFieldSpimemrejectintShift = 0
	RegisterSpimempmsctrlFieldSpimemrejectintMask  = 0x1
)

// GetSpimemrejectint reg_spi_mem_reject_int
func (r *RegisterSpimempmsctrlType) GetSpimemrejectint() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpimempmsctrlFieldSpimemrejectintMask) != 0
}

const (
	RegisterSpimempmsctrlFieldSpimemrejectclrShift = 1
	RegisterSpimempmsctrlFieldSpimemrejectclrMask  = 0x2
)

// SetSpimemrejectclr reg_spi_mem_reject_clr
func (r *RegisterSpimempmsctrlType) SetSpimemrejectclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpimempmsctrlFieldSpimemrejectclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpimempmsctrlFieldSpimemrejectclrMask)
	}
}

const (
	RegisterSpimempmsctrlFieldSpimemrejectcdeShift = 2
	RegisterSpimempmsctrlFieldSpimemrejectcdeMask  = 0x7c
)

// GetSpimemrejectcde reg_spi_mem_reject_cde
func (r *RegisterSpimempmsctrlType) GetSpimemrejectcde() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpimempmsctrlFieldSpimemrejectcdeMask) >> RegisterSpimempmsctrlFieldSpimemrejectcdeShift)
}

// RegisterSpimemrejectaddrType APB_CTRL_SPI_MEM_REJECT_ADDR_REG
type RegisterSpimemrejectaddrType uint32

func (r *RegisterSpimemrejectaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpimemrejectaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpimemrejectaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpimemrejectaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpimemrejectaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpimemrejectaddrFieldSpimemrejectaddrShift = 0
	RegisterSpimemrejectaddrFieldSpimemrejectaddrMask  = 0xffffffff
)

// GetSpimemrejectaddr reg_spi_mem_reject_addr
func (r *RegisterSpimemrejectaddrType) GetSpimemrejectaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpimemrejectaddrFieldSpimemrejectaddrMask) >> RegisterSpimemrejectaddrFieldSpimemrejectaddrShift)
}

// RegisterSdioctrlType APB_CTRL_SDIO_CTRL_REG
type RegisterSdioctrlType uint32

func (r *RegisterSdioctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSdioctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSdioctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSdioctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSdioctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSdioctrlFieldSdiowinaccessenShift = 0
	RegisterSdioctrlFieldSdiowinaccessenMask  = 0x1
)

// GetSdiowinaccessen reg_sdio_win_access_en
func (r *RegisterSdioctrlType) GetSdiowinaccessen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdioctrlFieldSdiowinaccessenMask) != 0
}

// SetSdiowinaccessen reg_sdio_win_access_en
func (r *RegisterSdioctrlType) SetSdiowinaccessen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSdioctrlFieldSdiowinaccessenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSdioctrlFieldSdiowinaccessenMask)
	}
}

// RegisterRedcysig0Type APB_CTRL_REDCY_SIG0_REG_REG
type RegisterRedcysig0Type uint32

func (r *RegisterRedcysig0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRedcysig0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRedcysig0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRedcysig0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRedcysig0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRedcysig0FieldRedcysig0Shift = 0
	RegisterRedcysig0FieldRedcysig0Mask  = 0x7fffffff
)

// GetRedcysig0 reg_redcy_sig0
func (r *RegisterRedcysig0Type) GetRedcysig0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRedcysig0FieldRedcysig0Mask) >> RegisterRedcysig0FieldRedcysig0Shift)
}

// SetRedcysig0 reg_redcy_sig0
func (r *RegisterRedcysig0Type) SetRedcysig0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRedcysig0FieldRedcysig0Mask)|(uint32(value)<<RegisterRedcysig0FieldRedcysig0Shift))
}

const (
	RegisterRedcysig0FieldRedcyandorShift = 31
	RegisterRedcysig0FieldRedcyandorMask  = 0x80000000
)

// GetRedcyandor reg_redcy_andor
func (r *RegisterRedcysig0Type) GetRedcyandor() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRedcysig0FieldRedcyandorMask) != 0
}

// RegisterRedcysig1Type APB_CTRL_REDCY_SIG1_REG_REG
type RegisterRedcysig1Type uint32

func (r *RegisterRedcysig1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRedcysig1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRedcysig1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRedcysig1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRedcysig1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRedcysig1FieldRedcysig1Shift = 0
	RegisterRedcysig1FieldRedcysig1Mask  = 0x7fffffff
)

// GetRedcysig1 reg_redcy_sig1
func (r *RegisterRedcysig1Type) GetRedcysig1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRedcysig1FieldRedcysig1Mask) >> RegisterRedcysig1FieldRedcysig1Shift)
}

// SetRedcysig1 reg_redcy_sig1
func (r *RegisterRedcysig1Type) SetRedcysig1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRedcysig1FieldRedcysig1Mask)|(uint32(value)<<RegisterRedcysig1FieldRedcysig1Shift))
}

const (
	RegisterRedcysig1FieldRedcynandorShift = 31
	RegisterRedcysig1FieldRedcynandorMask  = 0x80000000
)

// GetRedcynandor reg_redcy_nandor
func (r *RegisterRedcysig1Type) GetRedcynandor() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRedcysig1FieldRedcynandorMask) != 0
}

// RegisterFrontendmempdType APB_CTRL_FRONT_END_MEM_PD_REG
type RegisterFrontendmempdType uint32

func (r *RegisterFrontendmempdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFrontendmempdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFrontendmempdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFrontendmempdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFrontendmempdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFrontendmempdFieldAgcmemforcepuShift = 0
	RegisterFrontendmempdFieldAgcmemforcepuMask  = 0x1
)

// GetAgcmemforcepu reg_agc_mem_force_pu
func (r *RegisterFrontendmempdType) GetAgcmemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrontendmempdFieldAgcmemforcepuMask) != 0
}

// SetAgcmemforcepu reg_agc_mem_force_pu
func (r *RegisterFrontendmempdType) SetAgcmemforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrontendmempdFieldAgcmemforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrontendmempdFieldAgcmemforcepuMask)
	}
}

const (
	RegisterFrontendmempdFieldAgcmemforcepdShift = 1
	RegisterFrontendmempdFieldAgcmemforcepdMask  = 0x2
)

// GetAgcmemforcepd reg_agc_mem_force_pd
func (r *RegisterFrontendmempdType) GetAgcmemforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrontendmempdFieldAgcmemforcepdMask) != 0
}

// SetAgcmemforcepd reg_agc_mem_force_pd
func (r *RegisterFrontendmempdType) SetAgcmemforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrontendmempdFieldAgcmemforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrontendmempdFieldAgcmemforcepdMask)
	}
}

const (
	RegisterFrontendmempdFieldPbusmemforcepuShift = 2
	RegisterFrontendmempdFieldPbusmemforcepuMask  = 0x4
)

// GetPbusmemforcepu reg_pbus_mem_force_pu
func (r *RegisterFrontendmempdType) GetPbusmemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrontendmempdFieldPbusmemforcepuMask) != 0
}

// SetPbusmemforcepu reg_pbus_mem_force_pu
func (r *RegisterFrontendmempdType) SetPbusmemforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrontendmempdFieldPbusmemforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrontendmempdFieldPbusmemforcepuMask)
	}
}

const (
	RegisterFrontendmempdFieldPbusmemforcepdShift = 3
	RegisterFrontendmempdFieldPbusmemforcepdMask  = 0x8
)

// GetPbusmemforcepd reg_pbus_mem_force_pd
func (r *RegisterFrontendmempdType) GetPbusmemforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrontendmempdFieldPbusmemforcepdMask) != 0
}

// SetPbusmemforcepd reg_pbus_mem_force_pd
func (r *RegisterFrontendmempdType) SetPbusmemforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrontendmempdFieldPbusmemforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrontendmempdFieldPbusmemforcepdMask)
	}
}

const (
	RegisterFrontendmempdFieldDcmemforcepuShift = 4
	RegisterFrontendmempdFieldDcmemforcepuMask  = 0x10
)

// GetDcmemforcepu reg_dc_mem_force_pu
func (r *RegisterFrontendmempdType) GetDcmemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrontendmempdFieldDcmemforcepuMask) != 0
}

// SetDcmemforcepu reg_dc_mem_force_pu
func (r *RegisterFrontendmempdType) SetDcmemforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrontendmempdFieldDcmemforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrontendmempdFieldDcmemforcepuMask)
	}
}

const (
	RegisterFrontendmempdFieldDcmemforcepdShift = 5
	RegisterFrontendmempdFieldDcmemforcepdMask  = 0x20
)

// GetDcmemforcepd reg_dc_mem_force_pd
func (r *RegisterFrontendmempdType) GetDcmemforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrontendmempdFieldDcmemforcepdMask) != 0
}

// SetDcmemforcepd reg_dc_mem_force_pd
func (r *RegisterFrontendmempdType) SetDcmemforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrontendmempdFieldDcmemforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrontendmempdFieldDcmemforcepdMask)
	}
}

// RegisterRetentionctrlType APB_CTRL_RETENTION_CTRL_REG
type RegisterRetentionctrlType uint32

func (r *RegisterRetentionctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRetentionctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRetentionctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRetentionctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRetentionctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRetentionctrlFieldRetentionlinkaddrShift = 0
	RegisterRetentionctrlFieldRetentionlinkaddrMask  = 0x7ffffff
)

// GetRetentionlinkaddr reg_retention_link_addr
func (r *RegisterRetentionctrlType) GetRetentionlinkaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRetentionctrlFieldRetentionlinkaddrMask) >> RegisterRetentionctrlFieldRetentionlinkaddrShift)
}

// SetRetentionlinkaddr reg_retention_link_addr
func (r *RegisterRetentionctrlType) SetRetentionlinkaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRetentionctrlFieldRetentionlinkaddrMask)|(uint32(value)<<RegisterRetentionctrlFieldRetentionlinkaddrShift))
}

const (
	RegisterRetentionctrlFieldNobypasscpuisorstShift = 27
	RegisterRetentionctrlFieldNobypasscpuisorstMask  = 0x8000000
)

// GetNobypasscpuisorst reg_nobypass_cpu_iso_rst
func (r *RegisterRetentionctrlType) GetNobypasscpuisorst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRetentionctrlFieldNobypasscpuisorstMask) != 0
}

// SetNobypasscpuisorst reg_nobypass_cpu_iso_rst
func (r *RegisterRetentionctrlType) SetNobypasscpuisorst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRetentionctrlFieldNobypasscpuisorstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRetentionctrlFieldNobypasscpuisorstMask)
	}
}

// RegisterClkgateforceonType APB_CTRL_CLKGATE_FORCE_ON_REG
type RegisterClkgateforceonType uint32

func (r *RegisterClkgateforceonType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkgateforceonType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkgateforceonType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkgateforceonType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkgateforceonType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkgateforceonFieldRomclkgateforceonShift = 0
	RegisterClkgateforceonFieldRomclkgateforceonMask  = 0x3
)

// GetRomclkgateforceon reg_rom_clkgate_force_on
func (r *RegisterClkgateforceonType) GetRomclkgateforceon() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkgateforceonFieldRomclkgateforceonMask) >> RegisterClkgateforceonFieldRomclkgateforceonShift)
}

// SetRomclkgateforceon reg_rom_clkgate_force_on
func (r *RegisterClkgateforceonType) SetRomclkgateforceon(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkgateforceonFieldRomclkgateforceonMask)|(uint32(value)<<RegisterClkgateforceonFieldRomclkgateforceonShift))
}

const (
	RegisterClkgateforceonFieldSramclkgateforceonShift = 2
	RegisterClkgateforceonFieldSramclkgateforceonMask  = 0x3c
)

// GetSramclkgateforceon reg_sram_clkgate_force_on
func (r *RegisterClkgateforceonType) GetSramclkgateforceon() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkgateforceonFieldSramclkgateforceonMask) >> RegisterClkgateforceonFieldSramclkgateforceonShift)
}

// SetSramclkgateforceon reg_sram_clkgate_force_on
func (r *RegisterClkgateforceonType) SetSramclkgateforceon(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkgateforceonFieldSramclkgateforceonMask)|(uint32(value)<<RegisterClkgateforceonFieldSramclkgateforceonShift))
}

// RegisterMempowerdownType APB_CTRL_MEM_POWER_DOWN_REG
type RegisterMempowerdownType uint32

func (r *RegisterMempowerdownType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMempowerdownType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMempowerdownType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMempowerdownType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMempowerdownType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMempowerdownFieldRompowerdownShift = 0
	RegisterMempowerdownFieldRompowerdownMask  = 0x3
)

// GetRompowerdown reg_rom_power_down
func (r *RegisterMempowerdownType) GetRompowerdown() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMempowerdownFieldRompowerdownMask) >> RegisterMempowerdownFieldRompowerdownShift)
}

// SetRompowerdown reg_rom_power_down
func (r *RegisterMempowerdownType) SetRompowerdown(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMempowerdownFieldRompowerdownMask)|(uint32(value)<<RegisterMempowerdownFieldRompowerdownShift))
}

const (
	RegisterMempowerdownFieldSrampowerdownShift = 2
	RegisterMempowerdownFieldSrampowerdownMask  = 0x3c
)

// GetSrampowerdown reg_sram_power_down
func (r *RegisterMempowerdownType) GetSrampowerdown() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMempowerdownFieldSrampowerdownMask) >> RegisterMempowerdownFieldSrampowerdownShift)
}

// SetSrampowerdown reg_sram_power_down
func (r *RegisterMempowerdownType) SetSrampowerdown(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMempowerdownFieldSrampowerdownMask)|(uint32(value)<<RegisterMempowerdownFieldSrampowerdownShift))
}

// RegisterMempowerupType APB_CTRL_MEM_POWER_UP_REG
type RegisterMempowerupType uint32

func (r *RegisterMempowerupType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMempowerupType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMempowerupType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMempowerupType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMempowerupType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMempowerupFieldRompowerupShift = 0
	RegisterMempowerupFieldRompowerupMask  = 0x3
)

// GetRompowerup reg_rom_power_up
func (r *RegisterMempowerupType) GetRompowerup() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMempowerupFieldRompowerupMask) >> RegisterMempowerupFieldRompowerupShift)
}

// SetRompowerup reg_rom_power_up
func (r *RegisterMempowerupType) SetRompowerup(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMempowerupFieldRompowerupMask)|(uint32(value)<<RegisterMempowerupFieldRompowerupShift))
}

const (
	RegisterMempowerupFieldSrampowerupShift = 2
	RegisterMempowerupFieldSrampowerupMask  = 0x3c
)

// GetSrampowerup reg_sram_power_up
func (r *RegisterMempowerupType) GetSrampowerup() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMempowerupFieldSrampowerupMask) >> RegisterMempowerupFieldSrampowerupShift)
}

// SetSrampowerup reg_sram_power_up
func (r *RegisterMempowerupType) SetSrampowerup(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMempowerupFieldSrampowerupMask)|(uint32(value)<<RegisterMempowerupFieldSrampowerupShift))
}

// RegisterRnddataType APB_CTRL_RND_DATA_REG
type RegisterRnddataType uint32

func (r *RegisterRnddataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRnddataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRnddataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRnddataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRnddataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRnddataFieldRnddataShift = 0
	RegisterRnddataFieldRnddataMask  = 0xffffffff
)

// GetRnddata reg_rnd_data
func (r *RegisterRnddataType) GetRnddata() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRnddataFieldRnddataMask) >> RegisterRnddataFieldRnddataShift)
}

// RegisterPeribackupconfigType APB_CTRL_PERI_BACKUP_CONFIG_REG_REG
type RegisterPeribackupconfigType uint32

func (r *RegisterPeribackupconfigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPeribackupconfigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPeribackupconfigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPeribackupconfigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPeribackupconfigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPeribackupconfigFieldPeribackupflowerrShift = 1
	RegisterPeribackupconfigFieldPeribackupflowerrMask  = 0x6
)

// GetPeribackupflowerr reg_peri_backup_flow_err
func (r *RegisterPeribackupconfigType) GetPeribackupflowerr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPeribackupconfigFieldPeribackupflowerrMask) >> RegisterPeribackupconfigFieldPeribackupflowerrShift)
}

const (
	RegisterPeribackupconfigFieldPeribackupburstlimitShift = 4
	RegisterPeribackupconfigFieldPeribackupburstlimitMask  = 0x1f0
)

// GetPeribackupburstlimit reg_peri_backup_burst_limit
func (r *RegisterPeribackupconfigType) GetPeribackupburstlimit() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPeribackupconfigFieldPeribackupburstlimitMask) >> RegisterPeribackupconfigFieldPeribackupburstlimitShift)
}

// SetPeribackupburstlimit reg_peri_backup_burst_limit
func (r *RegisterPeribackupconfigType) SetPeribackupburstlimit(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPeribackupconfigFieldPeribackupburstlimitMask)|(uint32(value)<<RegisterPeribackupconfigFieldPeribackupburstlimitShift))
}

const (
	RegisterPeribackupconfigFieldPeribackuptoutthresShift = 9
	RegisterPeribackupconfigFieldPeribackuptoutthresMask  = 0x7fe00
)

// GetPeribackuptoutthres reg_peri_backup_tout_thres
func (r *RegisterPeribackupconfigType) GetPeribackuptoutthres() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPeribackupconfigFieldPeribackuptoutthresMask) >> RegisterPeribackupconfigFieldPeribackuptoutthresShift)
}

// SetPeribackuptoutthres reg_peri_backup_tout_thres
func (r *RegisterPeribackupconfigType) SetPeribackuptoutthres(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPeribackupconfigFieldPeribackuptoutthresMask)|(uint32(value)<<RegisterPeribackupconfigFieldPeribackuptoutthresShift))
}

const (
	RegisterPeribackupconfigFieldPeribackupsizeShift = 19
	RegisterPeribackupconfigFieldPeribackupsizeMask  = 0x1ff80000
)

// GetPeribackupsize reg_peri_backup_size
func (r *RegisterPeribackupconfigType) GetPeribackupsize() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPeribackupconfigFieldPeribackupsizeMask) >> RegisterPeribackupconfigFieldPeribackupsizeShift)
}

// SetPeribackupsize reg_peri_backup_size
func (r *RegisterPeribackupconfigType) SetPeribackupsize(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPeribackupconfigFieldPeribackupsizeMask)|(uint32(value)<<RegisterPeribackupconfigFieldPeribackupsizeShift))
}

const (
	RegisterPeribackupconfigFieldPeribackupstartShift = 29
	RegisterPeribackupconfigFieldPeribackupstartMask  = 0x20000000
)

// SetPeribackupstart reg_peri_backup_start
func (r *RegisterPeribackupconfigType) SetPeribackupstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeribackupconfigFieldPeribackupstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeribackupconfigFieldPeribackupstartMask)
	}
}

const (
	RegisterPeribackupconfigFieldPeribackuptomemShift = 30
	RegisterPeribackupconfigFieldPeribackuptomemMask  = 0x40000000
)

// GetPeribackuptomem reg_peri_backup_to_mem
func (r *RegisterPeribackupconfigType) GetPeribackuptomem() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeribackupconfigFieldPeribackuptomemMask) != 0
}

// SetPeribackuptomem reg_peri_backup_to_mem
func (r *RegisterPeribackupconfigType) SetPeribackuptomem(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeribackupconfigFieldPeribackuptomemMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeribackupconfigFieldPeribackuptomemMask)
	}
}

const (
	RegisterPeribackupconfigFieldPeribackupenaShift = 31
	RegisterPeribackupconfigFieldPeribackupenaMask  = 0x80000000
)

// GetPeribackupena reg_peri_backup_ena
func (r *RegisterPeribackupconfigType) GetPeribackupena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeribackupconfigFieldPeribackupenaMask) != 0
}

// SetPeribackupena reg_peri_backup_ena
func (r *RegisterPeribackupconfigType) SetPeribackupena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeribackupconfigFieldPeribackupenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeribackupconfigFieldPeribackupenaMask)
	}
}

// RegisterPeribackupapbaddrType APB_CTRL_PERI_BACKUP_APB_ADDR_REG_REG
type RegisterPeribackupapbaddrType uint32

func (r *RegisterPeribackupapbaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPeribackupapbaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPeribackupapbaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPeribackupapbaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPeribackupapbaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPeribackupapbaddrFieldBackupapbstartaddrShift = 0
	RegisterPeribackupapbaddrFieldBackupapbstartaddrMask  = 0xffffffff
)

// GetBackupapbstartaddr reg_backup_apb_start_addr
func (r *RegisterPeribackupapbaddrType) GetBackupapbstartaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPeribackupapbaddrFieldBackupapbstartaddrMask) >> RegisterPeribackupapbaddrFieldBackupapbstartaddrShift)
}

// SetBackupapbstartaddr reg_backup_apb_start_addr
func (r *RegisterPeribackupapbaddrType) SetBackupapbstartaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPeribackupapbaddrFieldBackupapbstartaddrMask)|(uint32(value)<<RegisterPeribackupapbaddrFieldBackupapbstartaddrShift))
}

// RegisterPeribackupmemaddrType APB_CTRL_PERI_BACKUP_MEM_ADDR_REG_REG
type RegisterPeribackupmemaddrType uint32

func (r *RegisterPeribackupmemaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPeribackupmemaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPeribackupmemaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPeribackupmemaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPeribackupmemaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPeribackupmemaddrFieldBackupmemstartaddrShift = 0
	RegisterPeribackupmemaddrFieldBackupmemstartaddrMask  = 0xffffffff
)

// GetBackupmemstartaddr reg_backup_mem_start_addr
func (r *RegisterPeribackupmemaddrType) GetBackupmemstartaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPeribackupmemaddrFieldBackupmemstartaddrMask) >> RegisterPeribackupmemaddrFieldBackupmemstartaddrShift)
}

// SetBackupmemstartaddr reg_backup_mem_start_addr
func (r *RegisterPeribackupmemaddrType) SetBackupmemstartaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPeribackupmemaddrFieldBackupmemstartaddrMask)|(uint32(value)<<RegisterPeribackupmemaddrFieldBackupmemstartaddrShift))
}

// RegisterPeribackupintrawType APB_CTRL_PERI_BACKUP_INT_RAW_REG
type RegisterPeribackupintrawType uint32

func (r *RegisterPeribackupintrawType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPeribackupintrawType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPeribackupintrawType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPeribackupintrawType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPeribackupintrawType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPeribackupintrawFieldPeribackupdoneintrawShift = 0
	RegisterPeribackupintrawFieldPeribackupdoneintrawMask  = 0x1
)

// GetPeribackupdoneintraw reg_peri_backup_done_int_raw
func (r *RegisterPeribackupintrawType) GetPeribackupdoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeribackupintrawFieldPeribackupdoneintrawMask) != 0
}

const (
	RegisterPeribackupintrawFieldPeribackuperrintrawShift = 1
	RegisterPeribackupintrawFieldPeribackuperrintrawMask  = 0x2
)

// GetPeribackuperrintraw reg_peri_backup_err_int_raw
func (r *RegisterPeribackupintrawType) GetPeribackuperrintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeribackupintrawFieldPeribackuperrintrawMask) != 0
}

// RegisterPeribackupintstType APB_CTRL_PERI_BACKUP_INT_ST_REG
type RegisterPeribackupintstType uint32

func (r *RegisterPeribackupintstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPeribackupintstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPeribackupintstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPeribackupintstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPeribackupintstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPeribackupintstFieldPeribackupdoneintstShift = 0
	RegisterPeribackupintstFieldPeribackupdoneintstMask  = 0x1
)

// GetPeribackupdoneintst reg_peri_backup_done_int_st
func (r *RegisterPeribackupintstType) GetPeribackupdoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeribackupintstFieldPeribackupdoneintstMask) != 0
}

const (
	RegisterPeribackupintstFieldPeribackuperrintstShift = 1
	RegisterPeribackupintstFieldPeribackuperrintstMask  = 0x2
)

// GetPeribackuperrintst reg_peri_backup_err_int_st
func (r *RegisterPeribackupintstType) GetPeribackuperrintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeribackupintstFieldPeribackuperrintstMask) != 0
}

// RegisterPeribackupintenaType APB_CTRL_PERI_BACKUP_INT_ENA_REG
type RegisterPeribackupintenaType uint32

func (r *RegisterPeribackupintenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPeribackupintenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPeribackupintenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPeribackupintenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPeribackupintenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPeribackupintenaFieldPeribackupdoneintenaShift = 0
	RegisterPeribackupintenaFieldPeribackupdoneintenaMask  = 0x1
)

// GetPeribackupdoneintena reg_peri_backup_done_int_ena
func (r *RegisterPeribackupintenaType) GetPeribackupdoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeribackupintenaFieldPeribackupdoneintenaMask) != 0
}

// SetPeribackupdoneintena reg_peri_backup_done_int_ena
func (r *RegisterPeribackupintenaType) SetPeribackupdoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeribackupintenaFieldPeribackupdoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeribackupintenaFieldPeribackupdoneintenaMask)
	}
}

const (
	RegisterPeribackupintenaFieldPeribackuperrintenaShift = 1
	RegisterPeribackupintenaFieldPeribackuperrintenaMask  = 0x2
)

// GetPeribackuperrintena reg_peri_backup_err_int_ena
func (r *RegisterPeribackupintenaType) GetPeribackuperrintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeribackupintenaFieldPeribackuperrintenaMask) != 0
}

// SetPeribackuperrintena reg_peri_backup_err_int_ena
func (r *RegisterPeribackupintenaType) SetPeribackuperrintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeribackupintenaFieldPeribackuperrintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeribackupintenaFieldPeribackuperrintenaMask)
	}
}

// RegisterPeribackupintclrType APB_CTRL_PERI_BACKUP_INT_CLR_REG
type RegisterPeribackupintclrType uint32

func (r *RegisterPeribackupintclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPeribackupintclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPeribackupintclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPeribackupintclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPeribackupintclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPeribackupintclrFieldPeribackupdoneintclrShift = 0
	RegisterPeribackupintclrFieldPeribackupdoneintclrMask  = 0x1
)

// SetPeribackupdoneintclr reg_peri_backup_done_int_clr
func (r *RegisterPeribackupintclrType) SetPeribackupdoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeribackupintclrFieldPeribackupdoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeribackupintclrFieldPeribackupdoneintclrMask)
	}
}

const (
	RegisterPeribackupintclrFieldPeribackuperrintclrShift = 1
	RegisterPeribackupintclrFieldPeribackuperrintclrMask  = 0x2
)

// SetPeribackuperrintclr reg_peri_backup_err_int_clr
func (r *RegisterPeribackupintclrType) SetPeribackuperrintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeribackupintclrFieldPeribackuperrintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeribackupintclrFieldPeribackuperrintclrMask)
	}
}

// RegisterDateType APB_CTRL_DATE_REG
type RegisterDateType uint32

func (r *RegisterDateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDateFieldDateShift = 0
	RegisterDateFieldDateMask  = 0xffffffff
)

// GetDate reg_dateVersion control
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate reg_dateVersion control
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
