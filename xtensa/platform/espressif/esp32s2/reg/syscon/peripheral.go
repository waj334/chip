//go:build xtensa && lx7 && esp32s2

package syscon

import (
	"unsafe"
	"volatile"
)

var (
	Syscon = (*_syscon)(unsafe.Pointer(uintptr(0x3f426000)))
)

type _syscon struct {
	Sysclkconf       RegisterSysclkconfType
	Tickconf         RegisterTickconfType
	Clkouten         RegisterClkoutenType
	Hostinfsel       RegisterHostinfselType
	Extmempmslock    RegisterExtmempmslockType
	Flashace0attr    RegisterFlashace0attrType
	Flashace1attr    RegisterFlashace1attrType
	Flashace2attr    RegisterFlashace2attrType
	Flashace3attr    RegisterFlashace3attrType
	Flashace0addr    RegisterFlashace0addrType
	Flashace1addr    RegisterFlashace1addrType
	Flashace2addr    RegisterFlashace2addrType
	Flashace3addr    RegisterFlashace3addrType
	Flashace0size    RegisterFlashace0sizeType
	Flashace1size    RegisterFlashace1sizeType
	Flashace2size    RegisterFlashace2sizeType
	Flashace3size    RegisterFlashace3sizeType
	Sramace0attr     RegisterSramace0attrType
	Sramace1attr     RegisterSramace1attrType
	Sramace2attr     RegisterSramace2attrType
	Sramace3attr     RegisterSramace3attrType
	Sramace0addr     RegisterSramace0addrType
	Sramace1addr     RegisterSramace1addrType
	Sramace2addr     RegisterSramace2addrType
	Sramace3addr     RegisterSramace3addrType
	Sramace0size     RegisterSramace0sizeType
	Sramace1size     RegisterSramace1sizeType
	Sramace2size     RegisterSramace2sizeType
	Sramace3size     RegisterSramace3sizeType
	Spimempmsctrl    RegisterSpimempmsctrlType
	Spimemrejectaddr RegisterSpimemrejectaddrType
	Sdioctrl         RegisterSdioctrlType
	Redcysig0        RegisterRedcysig0Type
	Redcysig1        RegisterRedcysig1Type
	Wifibbcfg        RegisterWifibbcfgType
	Wifibbcfg2       RegisterWifibbcfg2Type
	Wificlken        RegisterWificlkenType
	Wifirsten        RegisterWifirstenType
	Frontendmempd    RegisterFrontendmempdType
	_                [864]byte
	Date             RegisterDateType
}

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
	RegisterSysclkconfFieldClk320menShift = 10
	RegisterSysclkconfFieldClk320menMask  = 0x400
)

func (r *RegisterSysclkconfType) GetClk320men() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysclkconfFieldClk320menMask) != 0
}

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

func (r *RegisterSysclkconfType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysclkconfFieldClkenMask) != 0
}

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

func (r *RegisterSysclkconfType) GetRsttickcnt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysclkconfFieldRsttickcntMask) != 0
}

func (r *RegisterSysclkconfType) SetRsttickcnt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSysclkconfFieldRsttickcntMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSysclkconfFieldRsttickcntMask)
	}
}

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

func (r *RegisterTickconfType) GetXtalticknum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTickconfFieldXtalticknumMask) >> RegisterTickconfFieldXtalticknumShift)
}

func (r *RegisterTickconfType) SetXtalticknum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTickconfFieldXtalticknumMask)|(uint32(value)<<RegisterTickconfFieldXtalticknumShift))
}

const (
	RegisterTickconfFieldCk8mticknumShift = 8
	RegisterTickconfFieldCk8mticknumMask  = 0xff00
)

func (r *RegisterTickconfType) GetCk8mticknum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTickconfFieldCk8mticknumMask) >> RegisterTickconfFieldCk8mticknumShift)
}

func (r *RegisterTickconfType) SetCk8mticknum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTickconfFieldCk8mticknumMask)|(uint32(value)<<RegisterTickconfFieldCk8mticknumShift))
}

const (
	RegisterTickconfFieldTickenableShift = 16
	RegisterTickconfFieldTickenableMask  = 0x10000
)

func (r *RegisterTickconfType) GetTickenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTickconfFieldTickenableMask) != 0
}

func (r *RegisterTickconfType) SetTickenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTickconfFieldTickenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTickconfFieldTickenableMask)
	}
}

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

func (r *RegisterClkoutenType) GetClk20oen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClk20oenMask) != 0
}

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

func (r *RegisterClkoutenType) GetClk22oen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClk22oenMask) != 0
}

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

func (r *RegisterClkoutenType) GetClk44oen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClk44oenMask) != 0
}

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

func (r *RegisterClkoutenType) GetClkbboen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClkbboenMask) != 0
}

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

func (r *RegisterClkoutenType) GetClk80oen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClk80oenMask) != 0
}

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

func (r *RegisterClkoutenType) GetClk160oen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClk160oenMask) != 0
}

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

func (r *RegisterClkoutenType) GetClk320moen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClk320moenMask) != 0
}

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

func (r *RegisterClkoutenType) GetClkadcinfoen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClkadcinfoenMask) != 0
}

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

func (r *RegisterClkoutenType) GetClkdaccpuoen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClkdaccpuoenMask) != 0
}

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

func (r *RegisterClkoutenType) GetClk40xbboen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClk40xbboenMask) != 0
}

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

func (r *RegisterClkoutenType) GetClkxtaloen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkoutenFieldClkxtaloenMask) != 0
}

func (r *RegisterClkoutenType) SetClkxtaloen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkoutenFieldClkxtaloenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkoutenFieldClkxtaloenMask)
	}
}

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

func (r *RegisterHostinfselType) GetPeriioswap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostinfselFieldPeriioswapMask) >> RegisterHostinfselFieldPeriioswapShift)
}

func (r *RegisterHostinfselType) SetPeriioswap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostinfselFieldPeriioswapMask)|(uint32(value)<<RegisterHostinfselFieldPeriioswapShift))
}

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

func (r *RegisterExtmempmslockType) GetExtmempmslock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExtmempmslockFieldExtmempmslockMask) != 0
}

func (r *RegisterExtmempmslockType) SetExtmempmslock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExtmempmslockFieldExtmempmslockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExtmempmslockFieldExtmempmslockMask)
	}
}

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
	RegisterFlashace0attrFieldFlashace0attrMask  = 0x7
)

func (r *RegisterFlashace0attrType) GetFlashace0attr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace0attrFieldFlashace0attrMask) >> RegisterFlashace0attrFieldFlashace0attrShift)
}

func (r *RegisterFlashace0attrType) SetFlashace0attr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace0attrFieldFlashace0attrMask)|(uint32(value)<<RegisterFlashace0attrFieldFlashace0attrShift))
}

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
	RegisterFlashace1attrFieldFlashace1attrMask  = 0x7
)

func (r *RegisterFlashace1attrType) GetFlashace1attr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace1attrFieldFlashace1attrMask) >> RegisterFlashace1attrFieldFlashace1attrShift)
}

func (r *RegisterFlashace1attrType) SetFlashace1attr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace1attrFieldFlashace1attrMask)|(uint32(value)<<RegisterFlashace1attrFieldFlashace1attrShift))
}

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
	RegisterFlashace2attrFieldFlashace2attrMask  = 0x7
)

func (r *RegisterFlashace2attrType) GetFlashace2attr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace2attrFieldFlashace2attrMask) >> RegisterFlashace2attrFieldFlashace2attrShift)
}

func (r *RegisterFlashace2attrType) SetFlashace2attr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace2attrFieldFlashace2attrMask)|(uint32(value)<<RegisterFlashace2attrFieldFlashace2attrShift))
}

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
	RegisterFlashace3attrFieldFlashace3attrMask  = 0x7
)

func (r *RegisterFlashace3attrType) GetFlashace3attr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace3attrFieldFlashace3attrMask) >> RegisterFlashace3attrFieldFlashace3attrShift)
}

func (r *RegisterFlashace3attrType) SetFlashace3attr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace3attrFieldFlashace3attrMask)|(uint32(value)<<RegisterFlashace3attrFieldFlashace3attrShift))
}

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

func (r *RegisterFlashace0addrType) GetS() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace0addrFieldSMask) >> RegisterFlashace0addrFieldSShift)
}

func (r *RegisterFlashace0addrType) SetS(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace0addrFieldSMask)|(uint32(value)<<RegisterFlashace0addrFieldSShift))
}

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

func (r *RegisterFlashace1addrType) GetS() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace1addrFieldSMask) >> RegisterFlashace1addrFieldSShift)
}

func (r *RegisterFlashace1addrType) SetS(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace1addrFieldSMask)|(uint32(value)<<RegisterFlashace1addrFieldSShift))
}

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

func (r *RegisterFlashace2addrType) GetS() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace2addrFieldSMask) >> RegisterFlashace2addrFieldSShift)
}

func (r *RegisterFlashace2addrType) SetS(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace2addrFieldSMask)|(uint32(value)<<RegisterFlashace2addrFieldSShift))
}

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

func (r *RegisterFlashace3addrType) GetS() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace3addrFieldSMask) >> RegisterFlashace3addrFieldSShift)
}

func (r *RegisterFlashace3addrType) SetS(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace3addrFieldSMask)|(uint32(value)<<RegisterFlashace3addrFieldSShift))
}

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

func (r *RegisterFlashace0sizeType) GetFlashace0size() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace0sizeFieldFlashace0sizeMask) >> RegisterFlashace0sizeFieldFlashace0sizeShift)
}

func (r *RegisterFlashace0sizeType) SetFlashace0size(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace0sizeFieldFlashace0sizeMask)|(uint32(value)<<RegisterFlashace0sizeFieldFlashace0sizeShift))
}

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

func (r *RegisterFlashace1sizeType) GetFlashace1size() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace1sizeFieldFlashace1sizeMask) >> RegisterFlashace1sizeFieldFlashace1sizeShift)
}

func (r *RegisterFlashace1sizeType) SetFlashace1size(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace1sizeFieldFlashace1sizeMask)|(uint32(value)<<RegisterFlashace1sizeFieldFlashace1sizeShift))
}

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

func (r *RegisterFlashace2sizeType) GetFlashace2size() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace2sizeFieldFlashace2sizeMask) >> RegisterFlashace2sizeFieldFlashace2sizeShift)
}

func (r *RegisterFlashace2sizeType) SetFlashace2size(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace2sizeFieldFlashace2sizeMask)|(uint32(value)<<RegisterFlashace2sizeFieldFlashace2sizeShift))
}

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

func (r *RegisterFlashace3sizeType) GetFlashace3size() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFlashace3sizeFieldFlashace3sizeMask) >> RegisterFlashace3sizeFieldFlashace3sizeShift)
}

func (r *RegisterFlashace3sizeType) SetFlashace3size(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFlashace3sizeFieldFlashace3sizeMask)|(uint32(value)<<RegisterFlashace3sizeFieldFlashace3sizeShift))
}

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
	RegisterSramace0attrFieldSramace0attrMask  = 0x7
)

func (r *RegisterSramace0attrType) GetSramace0attr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSramace0attrFieldSramace0attrMask) >> RegisterSramace0attrFieldSramace0attrShift)
}

func (r *RegisterSramace0attrType) SetSramace0attr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramace0attrFieldSramace0attrMask)|(uint32(value)<<RegisterSramace0attrFieldSramace0attrShift))
}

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
	RegisterSramace1attrFieldSramace1attrMask  = 0x7
)

func (r *RegisterSramace1attrType) GetSramace1attr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSramace1attrFieldSramace1attrMask) >> RegisterSramace1attrFieldSramace1attrShift)
}

func (r *RegisterSramace1attrType) SetSramace1attr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramace1attrFieldSramace1attrMask)|(uint32(value)<<RegisterSramace1attrFieldSramace1attrShift))
}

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
	RegisterSramace2attrFieldSramace2attrMask  = 0x7
)

func (r *RegisterSramace2attrType) GetSramace2attr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSramace2attrFieldSramace2attrMask) >> RegisterSramace2attrFieldSramace2attrShift)
}

func (r *RegisterSramace2attrType) SetSramace2attr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramace2attrFieldSramace2attrMask)|(uint32(value)<<RegisterSramace2attrFieldSramace2attrShift))
}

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
	RegisterSramace3attrFieldSramace3attrMask  = 0x7
)

func (r *RegisterSramace3attrType) GetSramace3attr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSramace3attrFieldSramace3attrMask) >> RegisterSramace3attrFieldSramace3attrShift)
}

func (r *RegisterSramace3attrType) SetSramace3attr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramace3attrFieldSramace3attrMask)|(uint32(value)<<RegisterSramace3attrFieldSramace3attrShift))
}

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

func (r *RegisterSramace0addrType) GetS() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSramace0addrFieldSMask) >> RegisterSramace0addrFieldSShift)
}

func (r *RegisterSramace0addrType) SetS(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramace0addrFieldSMask)|(uint32(value)<<RegisterSramace0addrFieldSShift))
}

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

func (r *RegisterSramace1addrType) GetS() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSramace1addrFieldSMask) >> RegisterSramace1addrFieldSShift)
}

func (r *RegisterSramace1addrType) SetS(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramace1addrFieldSMask)|(uint32(value)<<RegisterSramace1addrFieldSShift))
}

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

func (r *RegisterSramace2addrType) GetS() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSramace2addrFieldSMask) >> RegisterSramace2addrFieldSShift)
}

func (r *RegisterSramace2addrType) SetS(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramace2addrFieldSMask)|(uint32(value)<<RegisterSramace2addrFieldSShift))
}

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

func (r *RegisterSramace3addrType) GetS() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSramace3addrFieldSMask) >> RegisterSramace3addrFieldSShift)
}

func (r *RegisterSramace3addrType) SetS(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramace3addrFieldSMask)|(uint32(value)<<RegisterSramace3addrFieldSShift))
}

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

func (r *RegisterSramace0sizeType) GetSramace0size() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSramace0sizeFieldSramace0sizeMask) >> RegisterSramace0sizeFieldSramace0sizeShift)
}

func (r *RegisterSramace0sizeType) SetSramace0size(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramace0sizeFieldSramace0sizeMask)|(uint32(value)<<RegisterSramace0sizeFieldSramace0sizeShift))
}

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

func (r *RegisterSramace1sizeType) GetSramace1size() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSramace1sizeFieldSramace1sizeMask) >> RegisterSramace1sizeFieldSramace1sizeShift)
}

func (r *RegisterSramace1sizeType) SetSramace1size(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramace1sizeFieldSramace1sizeMask)|(uint32(value)<<RegisterSramace1sizeFieldSramace1sizeShift))
}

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

func (r *RegisterSramace2sizeType) GetSramace2size() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSramace2sizeFieldSramace2sizeMask) >> RegisterSramace2sizeFieldSramace2sizeShift)
}

func (r *RegisterSramace2sizeType) SetSramace2size(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramace2sizeFieldSramace2sizeMask)|(uint32(value)<<RegisterSramace2sizeFieldSramace2sizeShift))
}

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

func (r *RegisterSramace3sizeType) GetSramace3size() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSramace3sizeFieldSramace3sizeMask) >> RegisterSramace3sizeFieldSramace3sizeShift)
}

func (r *RegisterSramace3sizeType) SetSramace3size(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramace3sizeFieldSramace3sizeMask)|(uint32(value)<<RegisterSramace3sizeFieldSramace3sizeShift))
}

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

func (r *RegisterSpimempmsctrlType) GetSpimemrejectint() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpimempmsctrlFieldSpimemrejectintMask) != 0
}

const (
	RegisterSpimempmsctrlFieldSpimemrejectclrShift = 1
	RegisterSpimempmsctrlFieldSpimemrejectclrMask  = 0x2
)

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

func (r *RegisterSpimempmsctrlType) GetSpimemrejectcde() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpimempmsctrlFieldSpimemrejectcdeMask) >> RegisterSpimempmsctrlFieldSpimemrejectcdeShift)
}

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

func (r *RegisterSpimemrejectaddrType) GetSpimemrejectaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpimemrejectaddrFieldSpimemrejectaddrMask) >> RegisterSpimemrejectaddrFieldSpimemrejectaddrShift)
}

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

func (r *RegisterSdioctrlType) GetSdiowinaccessen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdioctrlFieldSdiowinaccessenMask) != 0
}

func (r *RegisterSdioctrlType) SetSdiowinaccessen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSdioctrlFieldSdiowinaccessenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSdioctrlFieldSdiowinaccessenMask)
	}
}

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

func (r *RegisterRedcysig0Type) GetRedcysig0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRedcysig0FieldRedcysig0Mask) >> RegisterRedcysig0FieldRedcysig0Shift)
}

func (r *RegisterRedcysig0Type) SetRedcysig0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRedcysig0FieldRedcysig0Mask)|(uint32(value)<<RegisterRedcysig0FieldRedcysig0Shift))
}

const (
	RegisterRedcysig0FieldRedcyandorShift = 31
	RegisterRedcysig0FieldRedcyandorMask  = 0x80000000
)

func (r *RegisterRedcysig0Type) GetRedcyandor() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRedcysig0FieldRedcyandorMask) != 0
}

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

func (r *RegisterRedcysig1Type) GetRedcysig1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRedcysig1FieldRedcysig1Mask) >> RegisterRedcysig1FieldRedcysig1Shift)
}

func (r *RegisterRedcysig1Type) SetRedcysig1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRedcysig1FieldRedcysig1Mask)|(uint32(value)<<RegisterRedcysig1FieldRedcysig1Shift))
}

const (
	RegisterRedcysig1FieldRedcynandorShift = 31
	RegisterRedcysig1FieldRedcynandorMask  = 0x80000000
)

func (r *RegisterRedcysig1Type) GetRedcynandor() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRedcysig1FieldRedcynandorMask) != 0
}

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

func (r *RegisterWifibbcfgType) GetWifibbcfg() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWifibbcfgFieldWifibbcfgMask) >> RegisterWifibbcfgFieldWifibbcfgShift)
}

func (r *RegisterWifibbcfgType) SetWifibbcfg(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWifibbcfgFieldWifibbcfgMask)|(uint32(value)<<RegisterWifibbcfgFieldWifibbcfgShift))
}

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

func (r *RegisterWifibbcfg2Type) GetWifibbcfg2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWifibbcfg2FieldWifibbcfg2Mask) >> RegisterWifibbcfg2FieldWifibbcfg2Shift)
}

func (r *RegisterWifibbcfg2Type) SetWifibbcfg2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWifibbcfg2FieldWifibbcfg2Mask)|(uint32(value)<<RegisterWifibbcfg2FieldWifibbcfg2Shift))
}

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

func (r *RegisterWificlkenType) GetWificlken() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWificlkenFieldWificlkenMask) >> RegisterWificlkenFieldWificlkenShift)
}

func (r *RegisterWificlkenType) SetWificlken(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWificlkenFieldWificlkenMask)|(uint32(value)<<RegisterWificlkenFieldWificlkenShift))
}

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

func (r *RegisterWifirstenType) GetWifirst() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWifirstenFieldWifirstMask) >> RegisterWifirstenFieldWifirstShift)
}

func (r *RegisterWifirstenType) SetWifirst(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWifirstenFieldWifirstMask)|(uint32(value)<<RegisterWifirstenFieldWifirstShift))
}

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

func (r *RegisterFrontendmempdType) GetAgcmemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrontendmempdFieldAgcmemforcepuMask) != 0
}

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

func (r *RegisterFrontendmempdType) GetAgcmemforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrontendmempdFieldAgcmemforcepdMask) != 0
}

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

func (r *RegisterFrontendmempdType) GetPbusmemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrontendmempdFieldPbusmemforcepuMask) != 0
}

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

func (r *RegisterFrontendmempdType) GetPbusmemforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrontendmempdFieldPbusmemforcepdMask) != 0
}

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

func (r *RegisterFrontendmempdType) GetDcmemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrontendmempdFieldDcmemforcepuMask) != 0
}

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

func (r *RegisterFrontendmempdType) GetDcmemforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrontendmempdFieldDcmemforcepdMask) != 0
}

func (r *RegisterFrontendmempdType) SetDcmemforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrontendmempdFieldDcmemforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrontendmempdFieldDcmemforcepdMask)
	}
}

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

func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
