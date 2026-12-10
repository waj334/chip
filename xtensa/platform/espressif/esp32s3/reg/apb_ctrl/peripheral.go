//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package apb_ctrl

import (
	"unsafe"
	"volatile"
)

var (
	ApbCtrl = (*_apbCtrl)(unsafe.Pointer(uintptr(0x60026000)))
)

type _apbCtrl struct {
	Sysclkconf            RegisterSysclkconfType
	Tickconf              RegisterTickconfType
	Clkouten              RegisterClkoutenType
	Wifibbcfg             RegisterWifibbcfgType
	Wifibbcfg2            RegisterWifibbcfg2Type
	Wificlken             RegisterWificlkenType
	Wifirsten             RegisterWifirstenType
	Hostinfsel            RegisterHostinfselType
	Extmempmslock         RegisterExtmempmslockType
	Extmemwritebackbypass RegisterExtmemwritebackbypassType
	Flashace0attr         RegisterFlashace0attrType
	Flashace1attr         RegisterFlashace1attrType
	Flashace2attr         RegisterFlashace2attrType
	Flashace3attr         RegisterFlashace3attrType
	Flashace0addr         RegisterFlashace0addrType
	Flashace1addr         RegisterFlashace1addrType
	Flashace2addr         RegisterFlashace2addrType
	Flashace3addr         RegisterFlashace3addrType
	Flashace0size         RegisterFlashace0sizeType
	Flashace1size         RegisterFlashace1sizeType
	Flashace2size         RegisterFlashace2sizeType
	Flashace3size         RegisterFlashace3sizeType
	Sramace0attr          RegisterSramace0attrType
	Sramace1attr          RegisterSramace1attrType
	Sramace2attr          RegisterSramace2attrType
	Sramace3attr          RegisterSramace3attrType
	Sramace0addr          RegisterSramace0addrType
	Sramace1addr          RegisterSramace1addrType
	Sramace2addr          RegisterSramace2addrType
	Sramace3addr          RegisterSramace3addrType
	Sramace0size          RegisterSramace0sizeType
	Sramace1size          RegisterSramace1sizeType
	Sramace2size          RegisterSramace2sizeType
	Sramace3size          RegisterSramace3sizeType
	Spimempmsctrl         RegisterSpimempmsctrlType
	Spimemrejectaddr      RegisterSpimemrejectaddrType
	Sdioctrl              RegisterSdioctrlType
	Redcysig0             RegisterRedcysig0Type
	Redcysig1             RegisterRedcysig1Type
	Frontendmempd         RegisterFrontendmempdType
	Spimemeccctrl         RegisterSpimemeccctrlType
	_                     [4]byte
	Clkgateforceon        RegisterClkgateforceonType
	Mempowerdown          RegisterMempowerdownType
	Mempowerup            RegisterMempowerupType
	Retentionctrl         RegisterRetentionctrlType
	Retentionctrl1        RegisterRetentionctrl1Type
	Retentionctrl2        RegisterRetentionctrl2Type
	Retentionctrl3        RegisterRetentionctrl3Type
	Retentionctrl4        RegisterRetentionctrl4Type
	Retentionctrl5        RegisterRetentionctrl5Type
	_                     [816]byte
	Date                  RegisterDateType
}

// RegisterSysclkconfType ******* Description ***********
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

// GetPredivcnt ******* Description ***********
func (r *RegisterSysclkconfType) GetPredivcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSysclkconfFieldPredivcntMask) >> RegisterSysclkconfFieldPredivcntShift)
}

// SetPredivcnt ******* Description ***********
func (r *RegisterSysclkconfType) SetPredivcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSysclkconfFieldPredivcntMask)|(uint32(value)<<RegisterSysclkconfFieldPredivcntShift))
}

const (
	RegisterSysclkconfFieldClk320menShift = 10
	RegisterSysclkconfFieldClk320menMask  = 0x400
)

// GetClk320men ******* Description ***********
func (r *RegisterSysclkconfType) GetClk320men() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysclkconfFieldClk320menMask) != 0
}

// SetClk320men ******* Description ***********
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

// GetClken ******* Description ***********
func (r *RegisterSysclkconfType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysclkconfFieldClkenMask) != 0
}

// SetClken ******* Description ***********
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

// GetRsttickcnt ******* Description ***********
func (r *RegisterSysclkconfType) GetRsttickcnt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysclkconfFieldRsttickcntMask) != 0
}

// SetRsttickcnt ******* Description ***********
func (r *RegisterSysclkconfType) SetRsttickcnt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSysclkconfFieldRsttickcntMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSysclkconfFieldRsttickcntMask)
	}
}

// RegisterTickconfType ******* Description ***********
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

// GetXtalticknum ******* Description ***********
func (r *RegisterTickconfType) GetXtalticknum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTickconfFieldXtalticknumMask) >> RegisterTickconfFieldXtalticknumShift)
}

// SetXtalticknum ******* Description ***********
func (r *RegisterTickconfType) SetXtalticknum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTickconfFieldXtalticknumMask)|(uint32(value)<<RegisterTickconfFieldXtalticknumShift))
}

const (
	RegisterTickconfFieldCk8mticknumShift = 8
	RegisterTickconfFieldCk8mticknumMask  = 0xff00
)

// GetCk8mticknum ******* Description ***********
func (r *RegisterTickconfType) GetCk8mticknum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTickconfFieldCk8mticknumMask) >> RegisterTickconfFieldCk8mticknumShift)
}

// SetCk8mticknum ******* Description ***********
func (r *RegisterTickconfType) SetCk8mticknum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTickconfFieldCk8mticknumMask)|(uint32(value)<<RegisterTickconfFieldCk8mticknumShift))
}

const (
	RegisterTickconfFieldTickenableShift = 16
	RegisterTickconfFieldTickenableMask  = 0x10000
)

// GetTickenable ******* Description ***********
func (r *RegisterTickconfType) GetTickenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTickconfFieldTickenableMask) != 0
}

// SetTickenable ******* Description ***********
func (r *RegisterTickconfType) SetTickenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTickconfFieldTickenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTickconfFieldTickenableMask)
	}
}

// RegisterClkoutenType ******* Description ***********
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

// GetClk20oen ******* Description ***********
func (r *RegisterClkoutenType) GetClk20oen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClk20oenMask) != 0
}

// SetClk20oen ******* Description ***********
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

// GetClk22oen ******* Description ***********
func (r *RegisterClkoutenType) GetClk22oen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClk22oenMask) != 0
}

// SetClk22oen ******* Description ***********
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

// GetClk44oen ******* Description ***********
func (r *RegisterClkoutenType) GetClk44oen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClk44oenMask) != 0
}

// SetClk44oen ******* Description ***********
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

// GetClkbboen ******* Description ***********
func (r *RegisterClkoutenType) GetClkbboen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClkbboenMask) != 0
}

// SetClkbboen ******* Description ***********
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

// GetClk80oen ******* Description ***********
func (r *RegisterClkoutenType) GetClk80oen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClk80oenMask) != 0
}

// SetClk80oen ******* Description ***********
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

// GetClk160oen ******* Description ***********
func (r *RegisterClkoutenType) GetClk160oen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClk160oenMask) != 0
}

// SetClk160oen ******* Description ***********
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

// GetClk320moen ******* Description ***********
func (r *RegisterClkoutenType) GetClk320moen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClk320moenMask) != 0
}

// SetClk320moen ******* Description ***********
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

// GetClkadcinfoen ******* Description ***********
func (r *RegisterClkoutenType) GetClkadcinfoen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClkadcinfoenMask) != 0
}

// SetClkadcinfoen ******* Description ***********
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

// GetClkdaccpuoen ******* Description ***********
func (r *RegisterClkoutenType) GetClkdaccpuoen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClkdaccpuoenMask) != 0
}

// SetClkdaccpuoen ******* Description ***********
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

// GetClk40xbboen ******* Description ***********
func (r *RegisterClkoutenType) GetClk40xbboen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClk40xbboenMask) != 0
}

// SetClk40xbboen ******* Description ***********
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

// GetClkxtaloen ******* Description ***********
func (r *RegisterClkoutenType) GetClkxtaloen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClkxtaloenMask) != 0
}

// SetClkxtaloen ******* Description ***********
func (r *RegisterClkoutenType) SetClkxtaloen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkoutenFieldClkxtaloenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkoutenFieldClkxtaloenMask)
	}
}

// RegisterWifibbcfgType ******* Description ***********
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

// GetWifibbcfg ******* Description ***********
func (r *RegisterWifibbcfgType) GetWifibbcfg() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWifibbcfgFieldWifibbcfgMask) >> RegisterWifibbcfgFieldWifibbcfgShift)
}

// SetWifibbcfg ******* Description ***********
func (r *RegisterWifibbcfgType) SetWifibbcfg(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWifibbcfgFieldWifibbcfgMask)|(uint32(value)<<RegisterWifibbcfgFieldWifibbcfgShift))
}

// RegisterWifibbcfg2Type ******* Description ***********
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

// GetWifibbcfg2 ******* Description ***********
func (r *RegisterWifibbcfg2Type) GetWifibbcfg2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWifibbcfg2FieldWifibbcfg2Mask) >> RegisterWifibbcfg2FieldWifibbcfg2Shift)
}

// SetWifibbcfg2 ******* Description ***********
func (r *RegisterWifibbcfg2Type) SetWifibbcfg2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWifibbcfg2FieldWifibbcfg2Mask)|(uint32(value)<<RegisterWifibbcfg2FieldWifibbcfg2Shift))
}

// RegisterWificlkenType ******* Description ***********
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

// GetWificlken ******* Description ***********
func (r *RegisterWificlkenType) GetWificlken() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWificlkenFieldWificlkenMask) >> RegisterWificlkenFieldWificlkenShift)
}

// SetWificlken ******* Description ***********
func (r *RegisterWificlkenType) SetWificlken(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWificlkenFieldWificlkenMask)|(uint32(value)<<RegisterWificlkenFieldWificlkenShift))
}

// RegisterWifirstenType ******* Description ***********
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

// GetWifirst ******* Description ***********
func (r *RegisterWifirstenType) GetWifirst() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWifirstenFieldWifirstMask) >> RegisterWifirstenFieldWifirstShift)
}

// SetWifirst ******* Description ***********
func (r *RegisterWifirstenType) SetWifirst(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWifirstenFieldWifirstMask)|(uint32(value)<<RegisterWifirstenFieldWifirstShift))
}

// RegisterHostinfselType ******* Description ***********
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

// GetPeriioswap ******* Description ***********
func (r *RegisterHostinfselType) GetPeriioswap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostinfselFieldPeriioswapMask) >> RegisterHostinfselFieldPeriioswapShift)
}

// SetPeriioswap ******* Description ***********
func (r *RegisterHostinfselType) SetPeriioswap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostinfselFieldPeriioswapMask)|(uint32(value)<<RegisterHostinfselFieldPeriioswapShift))
}

// RegisterExtmempmslockType ******* Description ***********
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

// GetExtmempmslock ******* Description ***********
func (r *RegisterExtmempmslockType) GetExtmempmslock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtmempmslockFieldExtmempmslockMask) != 0
}

// SetExtmempmslock ******* Description ***********
func (r *RegisterExtmempmslockType) SetExtmempmslock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtmempmslockFieldExtmempmslockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtmempmslockFieldExtmempmslockMask)
	}
}

// RegisterExtmemwritebackbypassType ******* Description ***********
type RegisterExtmemwritebackbypassType uint32

func (r *RegisterExtmemwritebackbypassType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterExtmemwritebackbypassType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterExtmemwritebackbypassType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterExtmemwritebackbypassType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterExtmemwritebackbypassType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterExtmemwritebackbypassFieldWritebackbypassShift = 0
	RegisterExtmemwritebackbypassFieldWritebackbypassMask  = 0x1
)

// GetWritebackbypass Set 1 to bypass cache writeback request to external memory so that spi will not check its attribute.
func (r *RegisterExtmemwritebackbypassType) GetWritebackbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtmemwritebackbypassFieldWritebackbypassMask) != 0
}

// SetWritebackbypass Set 1 to bypass cache writeback request to external memory so that spi will not check its attribute.
func (r *RegisterExtmemwritebackbypassType) SetWritebackbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtmemwritebackbypassFieldWritebackbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtmemwritebackbypassFieldWritebackbypassMask)
	}
}

// RegisterFlashace0attrType ******* Description ***********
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
	RegisterFlashace0attrFieldFlashace0attrMask  = 0x1ff
)

// GetFlashace0attr ******* Description ***********
func (r *RegisterFlashace0attrType) GetFlashace0attr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace0attrFieldFlashace0attrMask) >> RegisterFlashace0attrFieldFlashace0attrShift)
}

// SetFlashace0attr ******* Description ***********
func (r *RegisterFlashace0attrType) SetFlashace0attr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace0attrFieldFlashace0attrMask)|(uint32(value)<<RegisterFlashace0attrFieldFlashace0attrShift))
}

// RegisterFlashace1attrType ******* Description ***********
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
	RegisterFlashace1attrFieldFlashace1attrMask  = 0x1ff
)

// GetFlashace1attr ******* Description ***********
func (r *RegisterFlashace1attrType) GetFlashace1attr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace1attrFieldFlashace1attrMask) >> RegisterFlashace1attrFieldFlashace1attrShift)
}

// SetFlashace1attr ******* Description ***********
func (r *RegisterFlashace1attrType) SetFlashace1attr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace1attrFieldFlashace1attrMask)|(uint32(value)<<RegisterFlashace1attrFieldFlashace1attrShift))
}

// RegisterFlashace2attrType ******* Description ***********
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
	RegisterFlashace2attrFieldFlashace2attrMask  = 0x1ff
)

// GetFlashace2attr ******* Description ***********
func (r *RegisterFlashace2attrType) GetFlashace2attr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace2attrFieldFlashace2attrMask) >> RegisterFlashace2attrFieldFlashace2attrShift)
}

// SetFlashace2attr ******* Description ***********
func (r *RegisterFlashace2attrType) SetFlashace2attr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace2attrFieldFlashace2attrMask)|(uint32(value)<<RegisterFlashace2attrFieldFlashace2attrShift))
}

// RegisterFlashace3attrType ******* Description ***********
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
	RegisterFlashace3attrFieldFlashace3attrMask  = 0x1ff
)

// GetFlashace3attr ******* Description ***********
func (r *RegisterFlashace3attrType) GetFlashace3attr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace3attrFieldFlashace3attrMask) >> RegisterFlashace3attrFieldFlashace3attrShift)
}

// SetFlashace3attr ******* Description ***********
func (r *RegisterFlashace3attrType) SetFlashace3attr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace3attrFieldFlashace3attrMask)|(uint32(value)<<RegisterFlashace3attrFieldFlashace3attrShift))
}

// RegisterFlashace0addrType ******* Description ***********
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

// GetS ******* Description ***********
func (r *RegisterFlashace0addrType) GetS() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace0addrFieldSMask) >> RegisterFlashace0addrFieldSShift)
}

// SetS ******* Description ***********
func (r *RegisterFlashace0addrType) SetS(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace0addrFieldSMask)|(uint32(value)<<RegisterFlashace0addrFieldSShift))
}

// RegisterFlashace1addrType ******* Description ***********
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

// GetS ******* Description ***********
func (r *RegisterFlashace1addrType) GetS() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace1addrFieldSMask) >> RegisterFlashace1addrFieldSShift)
}

// SetS ******* Description ***********
func (r *RegisterFlashace1addrType) SetS(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace1addrFieldSMask)|(uint32(value)<<RegisterFlashace1addrFieldSShift))
}

// RegisterFlashace2addrType ******* Description ***********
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

// GetS ******* Description ***********
func (r *RegisterFlashace2addrType) GetS() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace2addrFieldSMask) >> RegisterFlashace2addrFieldSShift)
}

// SetS ******* Description ***********
func (r *RegisterFlashace2addrType) SetS(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace2addrFieldSMask)|(uint32(value)<<RegisterFlashace2addrFieldSShift))
}

// RegisterFlashace3addrType ******* Description ***********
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

// GetS ******* Description ***********
func (r *RegisterFlashace3addrType) GetS() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace3addrFieldSMask) >> RegisterFlashace3addrFieldSShift)
}

// SetS ******* Description ***********
func (r *RegisterFlashace3addrType) SetS(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace3addrFieldSMask)|(uint32(value)<<RegisterFlashace3addrFieldSShift))
}

// RegisterFlashace0sizeType ******* Description ***********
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
	RegisterFlashace0sizeFieldFlashace0sizeMask  = 0xffff
)

// GetFlashace0size ******* Description ***********
func (r *RegisterFlashace0sizeType) GetFlashace0size() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace0sizeFieldFlashace0sizeMask) >> RegisterFlashace0sizeFieldFlashace0sizeShift)
}

// SetFlashace0size ******* Description ***********
func (r *RegisterFlashace0sizeType) SetFlashace0size(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace0sizeFieldFlashace0sizeMask)|(uint32(value)<<RegisterFlashace0sizeFieldFlashace0sizeShift))
}

// RegisterFlashace1sizeType ******* Description ***********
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
	RegisterFlashace1sizeFieldFlashace1sizeMask  = 0xffff
)

// GetFlashace1size ******* Description ***********
func (r *RegisterFlashace1sizeType) GetFlashace1size() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace1sizeFieldFlashace1sizeMask) >> RegisterFlashace1sizeFieldFlashace1sizeShift)
}

// SetFlashace1size ******* Description ***********
func (r *RegisterFlashace1sizeType) SetFlashace1size(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace1sizeFieldFlashace1sizeMask)|(uint32(value)<<RegisterFlashace1sizeFieldFlashace1sizeShift))
}

// RegisterFlashace2sizeType ******* Description ***********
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
	RegisterFlashace2sizeFieldFlashace2sizeMask  = 0xffff
)

// GetFlashace2size ******* Description ***********
func (r *RegisterFlashace2sizeType) GetFlashace2size() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace2sizeFieldFlashace2sizeMask) >> RegisterFlashace2sizeFieldFlashace2sizeShift)
}

// SetFlashace2size ******* Description ***********
func (r *RegisterFlashace2sizeType) SetFlashace2size(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace2sizeFieldFlashace2sizeMask)|(uint32(value)<<RegisterFlashace2sizeFieldFlashace2sizeShift))
}

// RegisterFlashace3sizeType ******* Description ***********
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
	RegisterFlashace3sizeFieldFlashace3sizeMask  = 0xffff
)

// GetFlashace3size ******* Description ***********
func (r *RegisterFlashace3sizeType) GetFlashace3size() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace3sizeFieldFlashace3sizeMask) >> RegisterFlashace3sizeFieldFlashace3sizeShift)
}

// SetFlashace3size ******* Description ***********
func (r *RegisterFlashace3sizeType) SetFlashace3size(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace3sizeFieldFlashace3sizeMask)|(uint32(value)<<RegisterFlashace3sizeFieldFlashace3sizeShift))
}

// RegisterSramace0attrType ******* Description ***********
type RegisterSramace0attrType uint32

func (r *RegisterSramace0attrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSramace0attrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSramace0attrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSramace0attrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSramace0attrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSramace0attrFieldSramace0attrShift = 0
	RegisterSramace0attrFieldSramace0attrMask  = 0x1ff
)

// GetSramace0attr ******* Description ***********
func (r *RegisterSramace0attrType) GetSramace0attr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSramace0attrFieldSramace0attrMask) >> RegisterSramace0attrFieldSramace0attrShift)
}

// SetSramace0attr ******* Description ***********
func (r *RegisterSramace0attrType) SetSramace0attr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramace0attrFieldSramace0attrMask)|(uint32(value)<<RegisterSramace0attrFieldSramace0attrShift))
}

// RegisterSramace1attrType ******* Description ***********
type RegisterSramace1attrType uint32

func (r *RegisterSramace1attrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSramace1attrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSramace1attrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSramace1attrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSramace1attrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSramace1attrFieldSramace1attrShift = 0
	RegisterSramace1attrFieldSramace1attrMask  = 0x1ff
)

// GetSramace1attr ******* Description ***********
func (r *RegisterSramace1attrType) GetSramace1attr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSramace1attrFieldSramace1attrMask) >> RegisterSramace1attrFieldSramace1attrShift)
}

// SetSramace1attr ******* Description ***********
func (r *RegisterSramace1attrType) SetSramace1attr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramace1attrFieldSramace1attrMask)|(uint32(value)<<RegisterSramace1attrFieldSramace1attrShift))
}

// RegisterSramace2attrType ******* Description ***********
type RegisterSramace2attrType uint32

func (r *RegisterSramace2attrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSramace2attrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSramace2attrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSramace2attrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSramace2attrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSramace2attrFieldSramace2attrShift = 0
	RegisterSramace2attrFieldSramace2attrMask  = 0x1ff
)

// GetSramace2attr ******* Description ***********
func (r *RegisterSramace2attrType) GetSramace2attr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSramace2attrFieldSramace2attrMask) >> RegisterSramace2attrFieldSramace2attrShift)
}

// SetSramace2attr ******* Description ***********
func (r *RegisterSramace2attrType) SetSramace2attr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramace2attrFieldSramace2attrMask)|(uint32(value)<<RegisterSramace2attrFieldSramace2attrShift))
}

// RegisterSramace3attrType ******* Description ***********
type RegisterSramace3attrType uint32

func (r *RegisterSramace3attrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSramace3attrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSramace3attrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSramace3attrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSramace3attrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSramace3attrFieldSramace3attrShift = 0
	RegisterSramace3attrFieldSramace3attrMask  = 0x1ff
)

// GetSramace3attr ******* Description ***********
func (r *RegisterSramace3attrType) GetSramace3attr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSramace3attrFieldSramace3attrMask) >> RegisterSramace3attrFieldSramace3attrShift)
}

// SetSramace3attr ******* Description ***********
func (r *RegisterSramace3attrType) SetSramace3attr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramace3attrFieldSramace3attrMask)|(uint32(value)<<RegisterSramace3attrFieldSramace3attrShift))
}

// RegisterSramace0addrType ******* Description ***********
type RegisterSramace0addrType uint32

func (r *RegisterSramace0addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSramace0addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSramace0addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSramace0addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSramace0addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSramace0addrFieldSShift = 0
	RegisterSramace0addrFieldSMask  = 0xffffffff
)

// GetS ******* Description ***********
func (r *RegisterSramace0addrType) GetS() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSramace0addrFieldSMask) >> RegisterSramace0addrFieldSShift)
}

// SetS ******* Description ***********
func (r *RegisterSramace0addrType) SetS(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramace0addrFieldSMask)|(uint32(value)<<RegisterSramace0addrFieldSShift))
}

// RegisterSramace1addrType ******* Description ***********
type RegisterSramace1addrType uint32

func (r *RegisterSramace1addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSramace1addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSramace1addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSramace1addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSramace1addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSramace1addrFieldSShift = 0
	RegisterSramace1addrFieldSMask  = 0xffffffff
)

// GetS ******* Description ***********
func (r *RegisterSramace1addrType) GetS() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSramace1addrFieldSMask) >> RegisterSramace1addrFieldSShift)
}

// SetS ******* Description ***********
func (r *RegisterSramace1addrType) SetS(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramace1addrFieldSMask)|(uint32(value)<<RegisterSramace1addrFieldSShift))
}

// RegisterSramace2addrType ******* Description ***********
type RegisterSramace2addrType uint32

func (r *RegisterSramace2addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSramace2addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSramace2addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSramace2addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSramace2addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSramace2addrFieldSShift = 0
	RegisterSramace2addrFieldSMask  = 0xffffffff
)

// GetS ******* Description ***********
func (r *RegisterSramace2addrType) GetS() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSramace2addrFieldSMask) >> RegisterSramace2addrFieldSShift)
}

// SetS ******* Description ***********
func (r *RegisterSramace2addrType) SetS(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramace2addrFieldSMask)|(uint32(value)<<RegisterSramace2addrFieldSShift))
}

// RegisterSramace3addrType ******* Description ***********
type RegisterSramace3addrType uint32

func (r *RegisterSramace3addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSramace3addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSramace3addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSramace3addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSramace3addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSramace3addrFieldSShift = 0
	RegisterSramace3addrFieldSMask  = 0xffffffff
)

// GetS ******* Description ***********
func (r *RegisterSramace3addrType) GetS() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSramace3addrFieldSMask) >> RegisterSramace3addrFieldSShift)
}

// SetS ******* Description ***********
func (r *RegisterSramace3addrType) SetS(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramace3addrFieldSMask)|(uint32(value)<<RegisterSramace3addrFieldSShift))
}

// RegisterSramace0sizeType ******* Description ***********
type RegisterSramace0sizeType uint32

func (r *RegisterSramace0sizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSramace0sizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSramace0sizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSramace0sizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSramace0sizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSramace0sizeFieldSramace0sizeShift = 0
	RegisterSramace0sizeFieldSramace0sizeMask  = 0xffff
)

// GetSramace0size ******* Description ***********
func (r *RegisterSramace0sizeType) GetSramace0size() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSramace0sizeFieldSramace0sizeMask) >> RegisterSramace0sizeFieldSramace0sizeShift)
}

// SetSramace0size ******* Description ***********
func (r *RegisterSramace0sizeType) SetSramace0size(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramace0sizeFieldSramace0sizeMask)|(uint32(value)<<RegisterSramace0sizeFieldSramace0sizeShift))
}

// RegisterSramace1sizeType ******* Description ***********
type RegisterSramace1sizeType uint32

func (r *RegisterSramace1sizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSramace1sizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSramace1sizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSramace1sizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSramace1sizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSramace1sizeFieldSramace1sizeShift = 0
	RegisterSramace1sizeFieldSramace1sizeMask  = 0xffff
)

// GetSramace1size ******* Description ***********
func (r *RegisterSramace1sizeType) GetSramace1size() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSramace1sizeFieldSramace1sizeMask) >> RegisterSramace1sizeFieldSramace1sizeShift)
}

// SetSramace1size ******* Description ***********
func (r *RegisterSramace1sizeType) SetSramace1size(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramace1sizeFieldSramace1sizeMask)|(uint32(value)<<RegisterSramace1sizeFieldSramace1sizeShift))
}

// RegisterSramace2sizeType ******* Description ***********
type RegisterSramace2sizeType uint32

func (r *RegisterSramace2sizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSramace2sizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSramace2sizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSramace2sizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSramace2sizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSramace2sizeFieldSramace2sizeShift = 0
	RegisterSramace2sizeFieldSramace2sizeMask  = 0xffff
)

// GetSramace2size ******* Description ***********
func (r *RegisterSramace2sizeType) GetSramace2size() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSramace2sizeFieldSramace2sizeMask) >> RegisterSramace2sizeFieldSramace2sizeShift)
}

// SetSramace2size ******* Description ***********
func (r *RegisterSramace2sizeType) SetSramace2size(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramace2sizeFieldSramace2sizeMask)|(uint32(value)<<RegisterSramace2sizeFieldSramace2sizeShift))
}

// RegisterSramace3sizeType ******* Description ***********
type RegisterSramace3sizeType uint32

func (r *RegisterSramace3sizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSramace3sizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSramace3sizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSramace3sizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSramace3sizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSramace3sizeFieldSramace3sizeShift = 0
	RegisterSramace3sizeFieldSramace3sizeMask  = 0xffff
)

// GetSramace3size ******* Description ***********
func (r *RegisterSramace3sizeType) GetSramace3size() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSramace3sizeFieldSramace3sizeMask) >> RegisterSramace3sizeFieldSramace3sizeShift)
}

// SetSramace3size ******* Description ***********
func (r *RegisterSramace3sizeType) SetSramace3size(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramace3sizeFieldSramace3sizeMask)|(uint32(value)<<RegisterSramace3sizeFieldSramace3sizeShift))
}

// RegisterSpimempmsctrlType ******* Description ***********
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

// GetSpimemrejectint ******* Description ***********
func (r *RegisterSpimempmsctrlType) GetSpimemrejectint() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpimempmsctrlFieldSpimemrejectintMask) != 0
}

const (
	RegisterSpimempmsctrlFieldSpimemrejectclrShift = 1
	RegisterSpimempmsctrlFieldSpimemrejectclrMask  = 0x2
)

// SetSpimemrejectclr ******* Description ***********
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

// GetSpimemrejectcde ******* Description ***********
func (r *RegisterSpimempmsctrlType) GetSpimemrejectcde() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpimempmsctrlFieldSpimemrejectcdeMask) >> RegisterSpimempmsctrlFieldSpimemrejectcdeShift)
}

// RegisterSpimemrejectaddrType ******* Description ***********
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

// GetSpimemrejectaddr ******* Description ***********
func (r *RegisterSpimemrejectaddrType) GetSpimemrejectaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpimemrejectaddrFieldSpimemrejectaddrMask) >> RegisterSpimemrejectaddrFieldSpimemrejectaddrShift)
}

// RegisterSdioctrlType ******* Description ***********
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

// GetSdiowinaccessen ******* Description ***********
func (r *RegisterSdioctrlType) GetSdiowinaccessen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdioctrlFieldSdiowinaccessenMask) != 0
}

// SetSdiowinaccessen ******* Description ***********
func (r *RegisterSdioctrlType) SetSdiowinaccessen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSdioctrlFieldSdiowinaccessenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSdioctrlFieldSdiowinaccessenMask)
	}
}

// RegisterRedcysig0Type ******* Description ***********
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

// GetRedcysig0 ******* Description ***********
func (r *RegisterRedcysig0Type) GetRedcysig0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRedcysig0FieldRedcysig0Mask) >> RegisterRedcysig0FieldRedcysig0Shift)
}

// SetRedcysig0 ******* Description ***********
func (r *RegisterRedcysig0Type) SetRedcysig0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRedcysig0FieldRedcysig0Mask)|(uint32(value)<<RegisterRedcysig0FieldRedcysig0Shift))
}

const (
	RegisterRedcysig0FieldRedcyandorShift = 31
	RegisterRedcysig0FieldRedcyandorMask  = 0x80000000
)

// GetRedcyandor ******* Description ***********
func (r *RegisterRedcysig0Type) GetRedcyandor() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRedcysig0FieldRedcyandorMask) != 0
}

// RegisterRedcysig1Type ******* Description ***********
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

// GetRedcysig1 ******* Description ***********
func (r *RegisterRedcysig1Type) GetRedcysig1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRedcysig1FieldRedcysig1Mask) >> RegisterRedcysig1FieldRedcysig1Shift)
}

// SetRedcysig1 ******* Description ***********
func (r *RegisterRedcysig1Type) SetRedcysig1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRedcysig1FieldRedcysig1Mask)|(uint32(value)<<RegisterRedcysig1FieldRedcysig1Shift))
}

const (
	RegisterRedcysig1FieldRedcynandorShift = 31
	RegisterRedcysig1FieldRedcynandorMask  = 0x80000000
)

// GetRedcynandor ******* Description ***********
func (r *RegisterRedcysig1Type) GetRedcynandor() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRedcysig1FieldRedcynandorMask) != 0
}

// RegisterFrontendmempdType ******* Description ***********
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

// GetAgcmemforcepu ******* Description ***********
func (r *RegisterFrontendmempdType) GetAgcmemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrontendmempdFieldAgcmemforcepuMask) != 0
}

// SetAgcmemforcepu ******* Description ***********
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

// GetAgcmemforcepd ******* Description ***********
func (r *RegisterFrontendmempdType) GetAgcmemforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrontendmempdFieldAgcmemforcepdMask) != 0
}

// SetAgcmemforcepd ******* Description ***********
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

// GetPbusmemforcepu ******* Description ***********
func (r *RegisterFrontendmempdType) GetPbusmemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrontendmempdFieldPbusmemforcepuMask) != 0
}

// SetPbusmemforcepu ******* Description ***********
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

// GetPbusmemforcepd ******* Description ***********
func (r *RegisterFrontendmempdType) GetPbusmemforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrontendmempdFieldPbusmemforcepdMask) != 0
}

// SetPbusmemforcepd ******* Description ***********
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

// GetDcmemforcepu ******* Description ***********
func (r *RegisterFrontendmempdType) GetDcmemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrontendmempdFieldDcmemforcepuMask) != 0
}

// SetDcmemforcepu ******* Description ***********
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

// GetDcmemforcepd ******* Description ***********
func (r *RegisterFrontendmempdType) GetDcmemforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrontendmempdFieldDcmemforcepdMask) != 0
}

// SetDcmemforcepd ******* Description ***********
func (r *RegisterFrontendmempdType) SetDcmemforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrontendmempdFieldDcmemforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrontendmempdFieldDcmemforcepdMask)
	}
}

const (
	RegisterFrontendmempdFieldFreqmemforcepuShift = 6
	RegisterFrontendmempdFieldFreqmemforcepuMask  = 0x40
)

// GetFreqmemforcepu ******* Description ***********
func (r *RegisterFrontendmempdType) GetFreqmemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrontendmempdFieldFreqmemforcepuMask) != 0
}

// SetFreqmemforcepu ******* Description ***********
func (r *RegisterFrontendmempdType) SetFreqmemforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrontendmempdFieldFreqmemforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrontendmempdFieldFreqmemforcepuMask)
	}
}

const (
	RegisterFrontendmempdFieldFreqmemforcepdShift = 7
	RegisterFrontendmempdFieldFreqmemforcepdMask  = 0x80
)

// GetFreqmemforcepd ******* Description ***********
func (r *RegisterFrontendmempdType) GetFreqmemforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrontendmempdFieldFreqmemforcepdMask) != 0
}

// SetFreqmemforcepd ******* Description ***********
func (r *RegisterFrontendmempdType) SetFreqmemforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrontendmempdFieldFreqmemforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrontendmempdFieldFreqmemforcepdMask)
	}
}

// RegisterSpimemeccctrlType ******* Description ***********
type RegisterSpimemeccctrlType uint32

func (r *RegisterSpimemeccctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpimemeccctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpimemeccctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpimemeccctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpimemeccctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpimemeccctrlFieldFlashpagesizeShift = 18
	RegisterSpimemeccctrlFieldFlashpagesizeMask  = 0xc0000
)

// GetFlashpagesize Set the page size of the used MSPI flash. 0: 256 bytes. 1: 512 bytes. 2: 1024 bytes. 3: 2048 bytes.
func (r *RegisterSpimemeccctrlType) GetFlashpagesize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpimemeccctrlFieldFlashpagesizeMask) >> RegisterSpimemeccctrlFieldFlashpagesizeShift)
}

// SetFlashpagesize Set the page size of the used MSPI flash. 0: 256 bytes. 1: 512 bytes. 2: 1024 bytes. 3: 2048 bytes.
func (r *RegisterSpimemeccctrlType) SetFlashpagesize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpimemeccctrlFieldFlashpagesizeMask)|(uint32(value)<<RegisterSpimemeccctrlFieldFlashpagesizeShift))
}

const (
	RegisterSpimemeccctrlFieldSrampagesizeShift = 20
	RegisterSpimemeccctrlFieldSrampagesizeMask  = 0x300000
)

// GetSrampagesize Set the page size of the used MSPI external RAM. 0: 256 bytes. 1: 512 bytes. 2: 1024 bytes. 3: 2048 bytes.
func (r *RegisterSpimemeccctrlType) GetSrampagesize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpimemeccctrlFieldSrampagesizeMask) >> RegisterSpimemeccctrlFieldSrampagesizeShift)
}

// SetSrampagesize Set the page size of the used MSPI external RAM. 0: 256 bytes. 1: 512 bytes. 2: 1024 bytes. 3: 2048 bytes.
func (r *RegisterSpimemeccctrlType) SetSrampagesize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpimemeccctrlFieldSrampagesizeMask)|(uint32(value)<<RegisterSpimemeccctrlFieldSrampagesizeShift))
}

// RegisterClkgateforceonType ******* Description ***********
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
	RegisterClkgateforceonFieldRomclkgateforceonMask  = 0x7
)

// GetRomclkgateforceon ******* Description ***********
func (r *RegisterClkgateforceonType) GetRomclkgateforceon() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterClkgateforceonFieldRomclkgateforceonMask) >> RegisterClkgateforceonFieldRomclkgateforceonShift)
}

// SetRomclkgateforceon ******* Description ***********
func (r *RegisterClkgateforceonType) SetRomclkgateforceon(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkgateforceonFieldRomclkgateforceonMask)|(uint32(value)<<RegisterClkgateforceonFieldRomclkgateforceonShift))
}

const (
	RegisterClkgateforceonFieldSramclkgateforceonShift = 3
	RegisterClkgateforceonFieldSramclkgateforceonMask  = 0x3ff8
)

// GetSramclkgateforceon ******* Description ***********
func (r *RegisterClkgateforceonType) GetSramclkgateforceon() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterClkgateforceonFieldSramclkgateforceonMask) >> RegisterClkgateforceonFieldSramclkgateforceonShift)
}

// SetSramclkgateforceon ******* Description ***********
func (r *RegisterClkgateforceonType) SetSramclkgateforceon(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterClkgateforceonFieldSramclkgateforceonMask)|(uint32(value)<<RegisterClkgateforceonFieldSramclkgateforceonShift))
}

// RegisterMempowerdownType ******* Description ***********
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
	RegisterMempowerdownFieldRompowerdownMask  = 0x7
)

// GetRompowerdown ******* Description ***********
func (r *RegisterMempowerdownType) GetRompowerdown() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMempowerdownFieldRompowerdownMask) >> RegisterMempowerdownFieldRompowerdownShift)
}

// SetRompowerdown ******* Description ***********
func (r *RegisterMempowerdownType) SetRompowerdown(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMempowerdownFieldRompowerdownMask)|(uint32(value)<<RegisterMempowerdownFieldRompowerdownShift))
}

const (
	RegisterMempowerdownFieldSrampowerdownShift = 3
	RegisterMempowerdownFieldSrampowerdownMask  = 0x3ff8
)

// GetSrampowerdown ******* Description ***********
func (r *RegisterMempowerdownType) GetSrampowerdown() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterMempowerdownFieldSrampowerdownMask) >> RegisterMempowerdownFieldSrampowerdownShift)
}

// SetSrampowerdown ******* Description ***********
func (r *RegisterMempowerdownType) SetSrampowerdown(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMempowerdownFieldSrampowerdownMask)|(uint32(value)<<RegisterMempowerdownFieldSrampowerdownShift))
}

// RegisterMempowerupType ******* Description ***********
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
	RegisterMempowerupFieldRompowerupMask  = 0x7
)

// GetRompowerup ******* Description ***********
func (r *RegisterMempowerupType) GetRompowerup() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMempowerupFieldRompowerupMask) >> RegisterMempowerupFieldRompowerupShift)
}

// SetRompowerup ******* Description ***********
func (r *RegisterMempowerupType) SetRompowerup(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMempowerupFieldRompowerupMask)|(uint32(value)<<RegisterMempowerupFieldRompowerupShift))
}

const (
	RegisterMempowerupFieldSrampowerupShift = 3
	RegisterMempowerupFieldSrampowerupMask  = 0x3ff8
)

// GetSrampowerup ******* Description ***********
func (r *RegisterMempowerupType) GetSrampowerup() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterMempowerupFieldSrampowerupMask) >> RegisterMempowerupFieldSrampowerupShift)
}

// SetSrampowerup ******* Description ***********
func (r *RegisterMempowerupType) SetSrampowerup(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMempowerupFieldSrampowerupMask)|(uint32(value)<<RegisterMempowerupFieldSrampowerupShift))
}

// RegisterRetentionctrlType ******* Description ***********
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
	RegisterRetentionctrlFieldRetentioncpulinkaddrShift = 0
	RegisterRetentionctrlFieldRetentioncpulinkaddrMask  = 0x7ffffff
)

// GetRetentioncpulinkaddr ******* Description ***********
func (r *RegisterRetentionctrlType) GetRetentioncpulinkaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRetentionctrlFieldRetentioncpulinkaddrMask) >> RegisterRetentionctrlFieldRetentioncpulinkaddrShift)
}

// SetRetentioncpulinkaddr ******* Description ***********
func (r *RegisterRetentionctrlType) SetRetentioncpulinkaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRetentionctrlFieldRetentioncpulinkaddrMask)|(uint32(value)<<RegisterRetentionctrlFieldRetentioncpulinkaddrShift))
}

const (
	RegisterRetentionctrlFieldNobypasscpuisorstShift = 27
	RegisterRetentionctrlFieldNobypasscpuisorstMask  = 0x8000000
)

// GetNobypasscpuisorst ******* Description ***********
func (r *RegisterRetentionctrlType) GetNobypasscpuisorst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRetentionctrlFieldNobypasscpuisorstMask) != 0
}

// SetNobypasscpuisorst ******* Description ***********
func (r *RegisterRetentionctrlType) SetNobypasscpuisorst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRetentionctrlFieldNobypasscpuisorstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRetentionctrlFieldNobypasscpuisorstMask)
	}
}

// RegisterRetentionctrl1Type ******* Description ***********
type RegisterRetentionctrl1Type uint32

func (r *RegisterRetentionctrl1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRetentionctrl1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRetentionctrl1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRetentionctrl1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRetentionctrl1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRetentionctrl1FieldRetentiontaglinkaddrShift = 0
	RegisterRetentionctrl1FieldRetentiontaglinkaddrMask  = 0x7ffffff
)

// GetRetentiontaglinkaddr ******* Description ***********
func (r *RegisterRetentionctrl1Type) GetRetentiontaglinkaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRetentionctrl1FieldRetentiontaglinkaddrMask) >> RegisterRetentionctrl1FieldRetentiontaglinkaddrShift)
}

// SetRetentiontaglinkaddr ******* Description ***********
func (r *RegisterRetentionctrl1Type) SetRetentiontaglinkaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRetentionctrl1FieldRetentiontaglinkaddrMask)|(uint32(value)<<RegisterRetentionctrl1FieldRetentiontaglinkaddrShift))
}

// RegisterRetentionctrl2Type ******* Description ***********
type RegisterRetentionctrl2Type uint32

func (r *RegisterRetentionctrl2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRetentionctrl2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRetentionctrl2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRetentionctrl2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRetentionctrl2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRetentionctrl2FieldReticachesizeShift = 4
	RegisterRetentionctrl2FieldReticachesizeMask  = 0xff0
)

// GetReticachesize ******* Description ***********
func (r *RegisterRetentionctrl2Type) GetReticachesize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRetentionctrl2FieldReticachesizeMask) >> RegisterRetentionctrl2FieldReticachesizeShift)
}

// SetReticachesize ******* Description ***********
func (r *RegisterRetentionctrl2Type) SetReticachesize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRetentionctrl2FieldReticachesizeMask)|(uint32(value)<<RegisterRetentionctrl2FieldReticachesizeShift))
}

const (
	RegisterRetentionctrl2FieldReticachevldsizeShift = 13
	RegisterRetentionctrl2FieldReticachevldsizeMask  = 0x1fe000
)

// GetReticachevldsize ******* Description ***********
func (r *RegisterRetentionctrl2Type) GetReticachevldsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRetentionctrl2FieldReticachevldsizeMask) >> RegisterRetentionctrl2FieldReticachevldsizeShift)
}

// SetReticachevldsize ******* Description ***********
func (r *RegisterRetentionctrl2Type) SetReticachevldsize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRetentionctrl2FieldReticachevldsizeMask)|(uint32(value)<<RegisterRetentionctrl2FieldReticachevldsizeShift))
}

const (
	RegisterRetentionctrl2FieldReticachestartpointShift = 22
	RegisterRetentionctrl2FieldReticachestartpointMask  = 0x3fc00000
)

// GetReticachestartpoint ******* Description ***********
func (r *RegisterRetentionctrl2Type) GetReticachestartpoint() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRetentionctrl2FieldReticachestartpointMask) >> RegisterRetentionctrl2FieldReticachestartpointShift)
}

// SetReticachestartpoint ******* Description ***********
func (r *RegisterRetentionctrl2Type) SetReticachestartpoint(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRetentionctrl2FieldReticachestartpointMask)|(uint32(value)<<RegisterRetentionctrl2FieldReticachestartpointShift))
}

const (
	RegisterRetentionctrl2FieldReticacheenableShift = 31
	RegisterRetentionctrl2FieldReticacheenableMask  = 0x80000000
)

// GetReticacheenable ******* Description ***********
func (r *RegisterRetentionctrl2Type) GetReticacheenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRetentionctrl2FieldReticacheenableMask) != 0
}

// SetReticacheenable ******* Description ***********
func (r *RegisterRetentionctrl2Type) SetReticacheenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRetentionctrl2FieldReticacheenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRetentionctrl2FieldReticacheenableMask)
	}
}

// RegisterRetentionctrl3Type ******* Description ***********
type RegisterRetentionctrl3Type uint32

func (r *RegisterRetentionctrl3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRetentionctrl3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRetentionctrl3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRetentionctrl3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRetentionctrl3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRetentionctrl3FieldRetdcachesizeShift = 4
	RegisterRetentionctrl3FieldRetdcachesizeMask  = 0x1ff0
)

// GetRetdcachesize ******* Description ***********
func (r *RegisterRetentionctrl3Type) GetRetdcachesize() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRetentionctrl3FieldRetdcachesizeMask) >> RegisterRetentionctrl3FieldRetdcachesizeShift)
}

// SetRetdcachesize ******* Description ***********
func (r *RegisterRetentionctrl3Type) SetRetdcachesize(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRetentionctrl3FieldRetdcachesizeMask)|(uint32(value)<<RegisterRetentionctrl3FieldRetdcachesizeShift))
}

const (
	RegisterRetentionctrl3FieldRetdcachevldsizeShift = 13
	RegisterRetentionctrl3FieldRetdcachevldsizeMask  = 0x3fe000
)

// GetRetdcachevldsize ******* Description ***********
func (r *RegisterRetentionctrl3Type) GetRetdcachevldsize() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRetentionctrl3FieldRetdcachevldsizeMask) >> RegisterRetentionctrl3FieldRetdcachevldsizeShift)
}

// SetRetdcachevldsize ******* Description ***********
func (r *RegisterRetentionctrl3Type) SetRetdcachevldsize(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRetentionctrl3FieldRetdcachevldsizeMask)|(uint32(value)<<RegisterRetentionctrl3FieldRetdcachevldsizeShift))
}

const (
	RegisterRetentionctrl3FieldRetdcachestartpointShift = 22
	RegisterRetentionctrl3FieldRetdcachestartpointMask  = 0x7fc00000
)

// GetRetdcachestartpoint ******* Description ***********
func (r *RegisterRetentionctrl3Type) GetRetdcachestartpoint() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRetentionctrl3FieldRetdcachestartpointMask) >> RegisterRetentionctrl3FieldRetdcachestartpointShift)
}

// SetRetdcachestartpoint ******* Description ***********
func (r *RegisterRetentionctrl3Type) SetRetdcachestartpoint(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRetentionctrl3FieldRetdcachestartpointMask)|(uint32(value)<<RegisterRetentionctrl3FieldRetdcachestartpointShift))
}

const (
	RegisterRetentionctrl3FieldRetdcacheenableShift = 31
	RegisterRetentionctrl3FieldRetdcacheenableMask  = 0x80000000
)

// GetRetdcacheenable ******* Description ***********
func (r *RegisterRetentionctrl3Type) GetRetdcacheenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRetentionctrl3FieldRetdcacheenableMask) != 0
}

// SetRetdcacheenable ******* Description ***********
func (r *RegisterRetentionctrl3Type) SetRetdcacheenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRetentionctrl3FieldRetdcacheenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRetentionctrl3FieldRetdcacheenableMask)
	}
}

// RegisterRetentionctrl4Type ******* Description ***********
type RegisterRetentionctrl4Type uint32

func (r *RegisterRetentionctrl4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRetentionctrl4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRetentionctrl4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRetentionctrl4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRetentionctrl4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRetentionctrl4FieldRetentioninvcfgShift = 0
	RegisterRetentionctrl4FieldRetentioninvcfgMask  = 0xffffffff
)

// GetRetentioninvcfg ******* Description ***********
func (r *RegisterRetentionctrl4Type) GetRetentioninvcfg() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRetentionctrl4FieldRetentioninvcfgMask) >> RegisterRetentionctrl4FieldRetentioninvcfgShift)
}

// SetRetentioninvcfg ******* Description ***********
func (r *RegisterRetentionctrl4Type) SetRetentioninvcfg(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRetentionctrl4FieldRetentioninvcfgMask)|(uint32(value)<<RegisterRetentionctrl4FieldRetentioninvcfgShift))
}

// RegisterRetentionctrl5Type ******* Description ***********
type RegisterRetentionctrl5Type uint32

func (r *RegisterRetentionctrl5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRetentionctrl5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRetentionctrl5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRetentionctrl5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRetentionctrl5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRetentionctrl5FieldRetentiondisableShift = 0
	RegisterRetentionctrl5FieldRetentiondisableMask  = 0x1
)

// GetRetentiondisable ******* Description ***********
func (r *RegisterRetentionctrl5Type) GetRetentiondisable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRetentionctrl5FieldRetentiondisableMask) != 0
}

// SetRetentiondisable ******* Description ***********
func (r *RegisterRetentionctrl5Type) SetRetentiondisable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRetentionctrl5FieldRetentiondisableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRetentionctrl5FieldRetentiondisableMask)
	}
}

// RegisterDateType ******* Description ***********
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

// GetDate Version control
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate Version control
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
