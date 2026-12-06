//go:build riscv && rv32 && rv32imc && esp32c3

package extmem

import (
	"unsafe"
	"volatile"
)

var (
	Extmem = (*_extmem)(unsafe.Pointer(uintptr(0x600c4000)))
)

type _extmem struct {
	Icachectrl                       RegisterIcachectrlType
	Icachectrl1                      RegisterIcachectrl1Type
	Icachetagpowerctrl               RegisterIcachetagpowerctrlType
	Icacheprelockctrl                RegisterIcacheprelockctrlType
	Icacheprelocksct0addr            RegisterIcacheprelocksct0addrType
	Icacheprelocksct1addr            RegisterIcacheprelocksct1addrType
	Icacheprelocksctsize             RegisterIcacheprelocksctsizeType
	Icachelockctrl                   RegisterIcachelockctrlType
	Icachelockaddr                   RegisterIcachelockaddrType
	Icachelocksize                   RegisterIcachelocksizeType
	Icachesyncctrl                   RegisterIcachesyncctrlType
	Icachesyncaddr                   RegisterIcachesyncaddrType
	Icachesyncsize                   RegisterIcachesyncsizeType
	Icachepreloadctrl                RegisterIcachepreloadctrlType
	Icachepreloadaddr                RegisterIcachepreloadaddrType
	Icachepreloadsize                RegisterIcachepreloadsizeType
	Icacheautoloadctrl               RegisterIcacheautoloadctrlType
	Icacheautoloadsct0addr           RegisterIcacheautoloadsct0addrType
	Icacheautoloadsct0size           RegisterIcacheautoloadsct0sizeType
	Icacheautoloadsct1addr           RegisterIcacheautoloadsct1addrType
	Icacheautoloadsct1size           RegisterIcacheautoloadsct1sizeType
	Ibustoflashstartvaddr            RegisterIbustoflashstartvaddrType
	Ibustoflashendvaddr              RegisterIbustoflashendvaddrType
	Dbustoflashstartvaddr            RegisterDbustoflashstartvaddrType
	Dbustoflashendvaddr              RegisterDbustoflashendvaddrType
	Cacheacscntclr                   RegisterCacheacscntclrType
	Ibusacsmisscnt                   RegisterIbusacsmisscntType
	Ibusacscnt                       RegisterIbusacscntType
	Dbusacsflashmisscnt              RegisterDbusacsflashmisscntType
	Dbusacscnt                       RegisterDbusacscntType
	Cacheilgintena                   RegisterCacheilgintenaType
	Cacheilgintclr                   RegisterCacheilgintclrType
	Cacheilgintst                    RegisterCacheilgintstType
	Core0acscacheintena              RegisterCore0acscacheintenaType
	Core0acscacheintclr              RegisterCore0acscacheintclrType
	Core0acscacheintst               RegisterCore0acscacheintstType
	Core0dbusrejectst                RegisterCore0dbusrejectstType
	Core0dbusrejectvaddr             RegisterCore0dbusrejectvaddrType
	Core0ibusrejectst                RegisterCore0ibusrejectstType
	Core0ibusrejectvaddr             RegisterCore0ibusrejectvaddrType
	Cachemmufaultcontent             RegisterCachemmufaultcontentType
	Cachemmufaultvaddr               RegisterCachemmufaultvaddrType
	Cachewraparoundctrl              RegisterCachewraparoundctrlType
	Cachemmupowerctrl                RegisterCachemmupowerctrlType
	Cachestate                       RegisterCachestateType
	Cacheencryptdecryptrecorddisable RegisterCacheencryptdecryptrecorddisableType
	Cacheencryptdecryptclkforceon    RegisterCacheencryptdecryptclkforceonType
	Cachepreloadintctrl              RegisterCachepreloadintctrlType
	Cachesyncintctrl                 RegisterCachesyncintctrlType
	Cachemmuowner                    RegisterCachemmuownerType
	Cacheconfmisc                    RegisterCacheconfmiscType
	Icachefreeze                     RegisterIcachefreezeType
	Icacheatomicoperateena           RegisterIcacheatomicoperateenaType
	Cacherequest                     RegisterCacherequestType
	Ibuspmstbllock                   RegisterIbuspmstbllockType
	Ibuspmstblboundary0              RegisterIbuspmstblboundary0Type
	Ibuspmstblboundary1              RegisterIbuspmstblboundary1Type
	Ibuspmstblboundary2              RegisterIbuspmstblboundary2Type
	Ibuspmstblattr                   RegisterIbuspmstblattrType
	Dbuspmstbllock                   RegisterDbuspmstbllockType
	Dbuspmstblboundary0              RegisterDbuspmstblboundary0Type
	Dbuspmstblboundary1              RegisterDbuspmstblboundary1Type
	Dbuspmstblboundary2              RegisterDbuspmstblboundary2Type
	Dbuspmstblattr                   RegisterDbuspmstblattrType
	Clockgate                        RegisterClockgateType
	_                                [760]byte
	Regdate                          RegisterRegdateType
}

// RegisterIcachectrlType This description will be updated in the near future.
type RegisterIcachectrlType uint32

func (r *RegisterIcachectrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcachectrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcachectrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcachectrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcachectrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcachectrlFieldIcacheenableShift = 0
	RegisterIcachectrlFieldIcacheenableMask  = 0x1
)

// GetIcacheenable The bit is used to activate the data cache. 0: disable, 1: enable
func (r *RegisterIcachectrlType) GetIcacheenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcachectrlFieldIcacheenableMask) != 0
}

// SetIcacheenable The bit is used to activate the data cache. 0: disable, 1: enable
func (r *RegisterIcachectrlType) SetIcacheenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcachectrlFieldIcacheenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcachectrlFieldIcacheenableMask)
	}
}

// RegisterIcachectrl1Type This description will be updated in the near future.
type RegisterIcachectrl1Type uint32

func (r *RegisterIcachectrl1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcachectrl1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcachectrl1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcachectrl1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcachectrl1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcachectrl1FieldIcacheshutibusShift = 0
	RegisterIcachectrl1FieldIcacheshutibusMask  = 0x1
)

// GetIcacheshutibus The bit is used to disable core0 ibus, 0: enable, 1: disable
func (r *RegisterIcachectrl1Type) GetIcacheshutibus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcachectrl1FieldIcacheshutibusMask) != 0
}

// SetIcacheshutibus The bit is used to disable core0 ibus, 0: enable, 1: disable
func (r *RegisterIcachectrl1Type) SetIcacheshutibus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcachectrl1FieldIcacheshutibusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcachectrl1FieldIcacheshutibusMask)
	}
}

const (
	RegisterIcachectrl1FieldIcacheshutdbusShift = 1
	RegisterIcachectrl1FieldIcacheshutdbusMask  = 0x2
)

// GetIcacheshutdbus The bit is used to disable core1 ibus, 0: enable, 1: disable
func (r *RegisterIcachectrl1Type) GetIcacheshutdbus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcachectrl1FieldIcacheshutdbusMask) != 0
}

// SetIcacheshutdbus The bit is used to disable core1 ibus, 0: enable, 1: disable
func (r *RegisterIcachectrl1Type) SetIcacheshutdbus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcachectrl1FieldIcacheshutdbusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcachectrl1FieldIcacheshutdbusMask)
	}
}

// RegisterIcachetagpowerctrlType This description will be updated in the near future.
type RegisterIcachetagpowerctrlType uint32

func (r *RegisterIcachetagpowerctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcachetagpowerctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcachetagpowerctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcachetagpowerctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcachetagpowerctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcachetagpowerctrlFieldIcachetagmemforceonShift = 0
	RegisterIcachetagpowerctrlFieldIcachetagmemforceonMask  = 0x1
)

// GetIcachetagmemforceon The bit is used to close clock gating of icache tag memory. 1: close gating, 0: open clock gating.
func (r *RegisterIcachetagpowerctrlType) GetIcachetagmemforceon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcachetagpowerctrlFieldIcachetagmemforceonMask) != 0
}

// SetIcachetagmemforceon The bit is used to close clock gating of icache tag memory. 1: close gating, 0: open clock gating.
func (r *RegisterIcachetagpowerctrlType) SetIcachetagmemforceon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcachetagpowerctrlFieldIcachetagmemforceonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcachetagpowerctrlFieldIcachetagmemforceonMask)
	}
}

const (
	RegisterIcachetagpowerctrlFieldIcachetagmemforcepdShift = 1
	RegisterIcachetagpowerctrlFieldIcachetagmemforcepdMask  = 0x2
)

// GetIcachetagmemforcepd The bit is used to power icache tag memory down, 0: follow rtc_lslp, 1: power down
func (r *RegisterIcachetagpowerctrlType) GetIcachetagmemforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcachetagpowerctrlFieldIcachetagmemforcepdMask) != 0
}

// SetIcachetagmemforcepd The bit is used to power icache tag memory down, 0: follow rtc_lslp, 1: power down
func (r *RegisterIcachetagpowerctrlType) SetIcachetagmemforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcachetagpowerctrlFieldIcachetagmemforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcachetagpowerctrlFieldIcachetagmemforcepdMask)
	}
}

const (
	RegisterIcachetagpowerctrlFieldIcachetagmemforcepuShift = 2
	RegisterIcachetagpowerctrlFieldIcachetagmemforcepuMask  = 0x4
)

// GetIcachetagmemforcepu The bit is used to power icache tag memory up, 0: follow rtc_lslp, 1: power up
func (r *RegisterIcachetagpowerctrlType) GetIcachetagmemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcachetagpowerctrlFieldIcachetagmemforcepuMask) != 0
}

// SetIcachetagmemforcepu The bit is used to power icache tag memory up, 0: follow rtc_lslp, 1: power up
func (r *RegisterIcachetagpowerctrlType) SetIcachetagmemforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcachetagpowerctrlFieldIcachetagmemforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcachetagpowerctrlFieldIcachetagmemforcepuMask)
	}
}

// RegisterIcacheprelockctrlType This description will be updated in the near future.
type RegisterIcacheprelockctrlType uint32

func (r *RegisterIcacheprelockctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcacheprelockctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcacheprelockctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcacheprelockctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcacheprelockctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcacheprelockctrlFieldIcacheprelocksct0enShift = 0
	RegisterIcacheprelockctrlFieldIcacheprelocksct0enMask  = 0x1
)

// GetIcacheprelocksct0en The bit is used to enable the first section of prelock function.
func (r *RegisterIcacheprelockctrlType) GetIcacheprelocksct0en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcacheprelockctrlFieldIcacheprelocksct0enMask) != 0
}

// SetIcacheprelocksct0en The bit is used to enable the first section of prelock function.
func (r *RegisterIcacheprelockctrlType) SetIcacheprelocksct0en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcacheprelockctrlFieldIcacheprelocksct0enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcacheprelockctrlFieldIcacheprelocksct0enMask)
	}
}

const (
	RegisterIcacheprelockctrlFieldIcacheprelocksct1enShift = 1
	RegisterIcacheprelockctrlFieldIcacheprelocksct1enMask  = 0x2
)

// GetIcacheprelocksct1en The bit is used to enable the second section of prelock function.
func (r *RegisterIcacheprelockctrlType) GetIcacheprelocksct1en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcacheprelockctrlFieldIcacheprelocksct1enMask) != 0
}

// SetIcacheprelocksct1en The bit is used to enable the second section of prelock function.
func (r *RegisterIcacheprelockctrlType) SetIcacheprelocksct1en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcacheprelockctrlFieldIcacheprelocksct1enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcacheprelockctrlFieldIcacheprelocksct1enMask)
	}
}

// RegisterIcacheprelocksct0addrType This description will be updated in the near future.
type RegisterIcacheprelocksct0addrType uint32

func (r *RegisterIcacheprelocksct0addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcacheprelocksct0addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcacheprelocksct0addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcacheprelocksct0addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcacheprelocksct0addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcacheprelocksct0addrFieldIcacheprelocksct0addrShift = 0
	RegisterIcacheprelocksct0addrFieldIcacheprelocksct0addrMask  = 0xffffffff
)

// GetIcacheprelocksct0addr The bits are used to configure the first start virtual address of data prelock, which is combined with ICACHE_PRELOCK_SCT0_SIZE_REG
func (r *RegisterIcacheprelocksct0addrType) GetIcacheprelocksct0addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIcacheprelocksct0addrFieldIcacheprelocksct0addrMask) >> RegisterIcacheprelocksct0addrFieldIcacheprelocksct0addrShift)
}

// SetIcacheprelocksct0addr The bits are used to configure the first start virtual address of data prelock, which is combined with ICACHE_PRELOCK_SCT0_SIZE_REG
func (r *RegisterIcacheprelocksct0addrType) SetIcacheprelocksct0addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcacheprelocksct0addrFieldIcacheprelocksct0addrMask)|(uint32(value)<<RegisterIcacheprelocksct0addrFieldIcacheprelocksct0addrShift))
}

// RegisterIcacheprelocksct1addrType This description will be updated in the near future.
type RegisterIcacheprelocksct1addrType uint32

func (r *RegisterIcacheprelocksct1addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcacheprelocksct1addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcacheprelocksct1addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcacheprelocksct1addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcacheprelocksct1addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcacheprelocksct1addrFieldIcacheprelocksct1addrShift = 0
	RegisterIcacheprelocksct1addrFieldIcacheprelocksct1addrMask  = 0xffffffff
)

// GetIcacheprelocksct1addr The bits are used to configure the second start virtual address of data prelock, which is combined with ICACHE_PRELOCK_SCT1_SIZE_REG
func (r *RegisterIcacheprelocksct1addrType) GetIcacheprelocksct1addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIcacheprelocksct1addrFieldIcacheprelocksct1addrMask) >> RegisterIcacheprelocksct1addrFieldIcacheprelocksct1addrShift)
}

// SetIcacheprelocksct1addr The bits are used to configure the second start virtual address of data prelock, which is combined with ICACHE_PRELOCK_SCT1_SIZE_REG
func (r *RegisterIcacheprelocksct1addrType) SetIcacheprelocksct1addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcacheprelocksct1addrFieldIcacheprelocksct1addrMask)|(uint32(value)<<RegisterIcacheprelocksct1addrFieldIcacheprelocksct1addrShift))
}

// RegisterIcacheprelocksctsizeType This description will be updated in the near future.
type RegisterIcacheprelocksctsizeType uint32

func (r *RegisterIcacheprelocksctsizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcacheprelocksctsizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcacheprelocksctsizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcacheprelocksctsizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcacheprelocksctsizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcacheprelocksctsizeFieldIcacheprelocksct1sizeShift = 0
	RegisterIcacheprelocksctsizeFieldIcacheprelocksct1sizeMask  = 0xffff
)

// GetIcacheprelocksct1size The bits are used to configure the second length of data locking, which is combined with ICACHE_PRELOCK_SCT1_ADDR_REG
func (r *RegisterIcacheprelocksctsizeType) GetIcacheprelocksct1size() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIcacheprelocksctsizeFieldIcacheprelocksct1sizeMask) >> RegisterIcacheprelocksctsizeFieldIcacheprelocksct1sizeShift)
}

// SetIcacheprelocksct1size The bits are used to configure the second length of data locking, which is combined with ICACHE_PRELOCK_SCT1_ADDR_REG
func (r *RegisterIcacheprelocksctsizeType) SetIcacheprelocksct1size(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcacheprelocksctsizeFieldIcacheprelocksct1sizeMask)|(uint32(value)<<RegisterIcacheprelocksctsizeFieldIcacheprelocksct1sizeShift))
}

const (
	RegisterIcacheprelocksctsizeFieldIcacheprelocksct0sizeShift = 16
	RegisterIcacheprelocksctsizeFieldIcacheprelocksct0sizeMask  = 0xffff0000
)

// GetIcacheprelocksct0size The bits are used to configure the first length of data locking, which is combined with ICACHE_PRELOCK_SCT0_ADDR_REG
func (r *RegisterIcacheprelocksctsizeType) GetIcacheprelocksct0size() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIcacheprelocksctsizeFieldIcacheprelocksct0sizeMask) >> RegisterIcacheprelocksctsizeFieldIcacheprelocksct0sizeShift)
}

// SetIcacheprelocksct0size The bits are used to configure the first length of data locking, which is combined with ICACHE_PRELOCK_SCT0_ADDR_REG
func (r *RegisterIcacheprelocksctsizeType) SetIcacheprelocksct0size(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcacheprelocksctsizeFieldIcacheprelocksct0sizeMask)|(uint32(value)<<RegisterIcacheprelocksctsizeFieldIcacheprelocksct0sizeShift))
}

// RegisterIcachelockctrlType This description will be updated in the near future.
type RegisterIcachelockctrlType uint32

func (r *RegisterIcachelockctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcachelockctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcachelockctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcachelockctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcachelockctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcachelockctrlFieldIcachelockenaShift = 0
	RegisterIcachelockctrlFieldIcachelockenaMask  = 0x1
)

// GetIcachelockena The bit is used to enable lock operation. It will be cleared by hardware after lock operation done.
func (r *RegisterIcachelockctrlType) GetIcachelockena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcachelockctrlFieldIcachelockenaMask) != 0
}

// SetIcachelockena The bit is used to enable lock operation. It will be cleared by hardware after lock operation done.
func (r *RegisterIcachelockctrlType) SetIcachelockena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcachelockctrlFieldIcachelockenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcachelockctrlFieldIcachelockenaMask)
	}
}

const (
	RegisterIcachelockctrlFieldIcacheunlockenaShift = 1
	RegisterIcachelockctrlFieldIcacheunlockenaMask  = 0x2
)

// GetIcacheunlockena The bit is used to enable unlock operation. It will be cleared by hardware after unlock operation done.
func (r *RegisterIcachelockctrlType) GetIcacheunlockena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcachelockctrlFieldIcacheunlockenaMask) != 0
}

// SetIcacheunlockena The bit is used to enable unlock operation. It will be cleared by hardware after unlock operation done.
func (r *RegisterIcachelockctrlType) SetIcacheunlockena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcachelockctrlFieldIcacheunlockenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcachelockctrlFieldIcacheunlockenaMask)
	}
}

const (
	RegisterIcachelockctrlFieldIcachelockdoneShift = 2
	RegisterIcachelockctrlFieldIcachelockdoneMask  = 0x4
)

// GetIcachelockdone The bit is used to indicate unlock/lock operation is finished.
func (r *RegisterIcachelockctrlType) GetIcachelockdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcachelockctrlFieldIcachelockdoneMask) != 0
}

// RegisterIcachelockaddrType This description will be updated in the near future.
type RegisterIcachelockaddrType uint32

func (r *RegisterIcachelockaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcachelockaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcachelockaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcachelockaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcachelockaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcachelockaddrFieldIcachelockaddrShift = 0
	RegisterIcachelockaddrFieldIcachelockaddrMask  = 0xffffffff
)

// GetIcachelockaddr The bits are used to configure the start virtual address for lock operations. It should be combined with ICACHE_LOCK_SIZE_REG.
func (r *RegisterIcachelockaddrType) GetIcachelockaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIcachelockaddrFieldIcachelockaddrMask) >> RegisterIcachelockaddrFieldIcachelockaddrShift)
}

// SetIcachelockaddr The bits are used to configure the start virtual address for lock operations. It should be combined with ICACHE_LOCK_SIZE_REG.
func (r *RegisterIcachelockaddrType) SetIcachelockaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcachelockaddrFieldIcachelockaddrMask)|(uint32(value)<<RegisterIcachelockaddrFieldIcachelockaddrShift))
}

// RegisterIcachelocksizeType This description will be updated in the near future.
type RegisterIcachelocksizeType uint32

func (r *RegisterIcachelocksizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcachelocksizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcachelocksizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcachelocksizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcachelocksizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcachelocksizeFieldIcachelocksizeShift = 0
	RegisterIcachelocksizeFieldIcachelocksizeMask  = 0xffff
)

// GetIcachelocksize The bits are used to configure the length for lock operations. The bits are the counts of cache block. It should be combined with ICACHE_LOCK_ADDR_REG.
func (r *RegisterIcachelocksizeType) GetIcachelocksize() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIcachelocksizeFieldIcachelocksizeMask) >> RegisterIcachelocksizeFieldIcachelocksizeShift)
}

// SetIcachelocksize The bits are used to configure the length for lock operations. The bits are the counts of cache block. It should be combined with ICACHE_LOCK_ADDR_REG.
func (r *RegisterIcachelocksizeType) SetIcachelocksize(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcachelocksizeFieldIcachelocksizeMask)|(uint32(value)<<RegisterIcachelocksizeFieldIcachelocksizeShift))
}

// RegisterIcachesyncctrlType This description will be updated in the near future.
type RegisterIcachesyncctrlType uint32

func (r *RegisterIcachesyncctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcachesyncctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcachesyncctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcachesyncctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcachesyncctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcachesyncctrlFieldIcacheinvalidateenaShift = 0
	RegisterIcachesyncctrlFieldIcacheinvalidateenaMask  = 0x1
)

// GetIcacheinvalidateena The bit is used to enable invalidate operation. It will be cleared by hardware after invalidate operation done.
func (r *RegisterIcachesyncctrlType) GetIcacheinvalidateena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcachesyncctrlFieldIcacheinvalidateenaMask) != 0
}

// SetIcacheinvalidateena The bit is used to enable invalidate operation. It will be cleared by hardware after invalidate operation done.
func (r *RegisterIcachesyncctrlType) SetIcacheinvalidateena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcachesyncctrlFieldIcacheinvalidateenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcachesyncctrlFieldIcacheinvalidateenaMask)
	}
}

const (
	RegisterIcachesyncctrlFieldIcachesyncdoneShift = 1
	RegisterIcachesyncctrlFieldIcachesyncdoneMask  = 0x2
)

// GetIcachesyncdone The bit is used to indicate invalidate operation is finished.
func (r *RegisterIcachesyncctrlType) GetIcachesyncdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcachesyncctrlFieldIcachesyncdoneMask) != 0
}

// RegisterIcachesyncaddrType This description will be updated in the near future.
type RegisterIcachesyncaddrType uint32

func (r *RegisterIcachesyncaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcachesyncaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcachesyncaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcachesyncaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcachesyncaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcachesyncaddrFieldIcachesyncaddrShift = 0
	RegisterIcachesyncaddrFieldIcachesyncaddrMask  = 0xffffffff
)

// GetIcachesyncaddr The bits are used to configure the start virtual address for clean operations. It should be combined with ICACHE_SYNC_SIZE_REG.
func (r *RegisterIcachesyncaddrType) GetIcachesyncaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIcachesyncaddrFieldIcachesyncaddrMask) >> RegisterIcachesyncaddrFieldIcachesyncaddrShift)
}

// SetIcachesyncaddr The bits are used to configure the start virtual address for clean operations. It should be combined with ICACHE_SYNC_SIZE_REG.
func (r *RegisterIcachesyncaddrType) SetIcachesyncaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcachesyncaddrFieldIcachesyncaddrMask)|(uint32(value)<<RegisterIcachesyncaddrFieldIcachesyncaddrShift))
}

// RegisterIcachesyncsizeType This description will be updated in the near future.
type RegisterIcachesyncsizeType uint32

func (r *RegisterIcachesyncsizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcachesyncsizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcachesyncsizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcachesyncsizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcachesyncsizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcachesyncsizeFieldIcachesyncsizeShift = 0
	RegisterIcachesyncsizeFieldIcachesyncsizeMask  = 0x7fffff
)

// GetIcachesyncsize The bits are used to configure the length for sync operations. The bits are the counts of cache block. It should be combined with ICACHE_SYNC_ADDR_REG.
func (r *RegisterIcachesyncsizeType) GetIcachesyncsize() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIcachesyncsizeFieldIcachesyncsizeMask) >> RegisterIcachesyncsizeFieldIcachesyncsizeShift)
}

// SetIcachesyncsize The bits are used to configure the length for sync operations. The bits are the counts of cache block. It should be combined with ICACHE_SYNC_ADDR_REG.
func (r *RegisterIcachesyncsizeType) SetIcachesyncsize(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcachesyncsizeFieldIcachesyncsizeMask)|(uint32(value)<<RegisterIcachesyncsizeFieldIcachesyncsizeShift))
}

// RegisterIcachepreloadctrlType This description will be updated in the near future.
type RegisterIcachepreloadctrlType uint32

func (r *RegisterIcachepreloadctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcachepreloadctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcachepreloadctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcachepreloadctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcachepreloadctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcachepreloadctrlFieldIcachepreloadenaShift = 0
	RegisterIcachepreloadctrlFieldIcachepreloadenaMask  = 0x1
)

// GetIcachepreloadena The bit is used to enable preload operation. It will be cleared by hardware after preload operation done.
func (r *RegisterIcachepreloadctrlType) GetIcachepreloadena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcachepreloadctrlFieldIcachepreloadenaMask) != 0
}

// SetIcachepreloadena The bit is used to enable preload operation. It will be cleared by hardware after preload operation done.
func (r *RegisterIcachepreloadctrlType) SetIcachepreloadena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcachepreloadctrlFieldIcachepreloadenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcachepreloadctrlFieldIcachepreloadenaMask)
	}
}

const (
	RegisterIcachepreloadctrlFieldIcachepreloaddoneShift = 1
	RegisterIcachepreloadctrlFieldIcachepreloaddoneMask  = 0x2
)

// GetIcachepreloaddone The bit is used to indicate preload operation is finished.
func (r *RegisterIcachepreloadctrlType) GetIcachepreloaddone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcachepreloadctrlFieldIcachepreloaddoneMask) != 0
}

const (
	RegisterIcachepreloadctrlFieldIcachepreloadorderShift = 2
	RegisterIcachepreloadctrlFieldIcachepreloadorderMask  = 0x4
)

// GetIcachepreloadorder The bit is used to configure the direction of preload operation. 1: descending, 0: ascending.
func (r *RegisterIcachepreloadctrlType) GetIcachepreloadorder() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcachepreloadctrlFieldIcachepreloadorderMask) != 0
}

// SetIcachepreloadorder The bit is used to configure the direction of preload operation. 1: descending, 0: ascending.
func (r *RegisterIcachepreloadctrlType) SetIcachepreloadorder(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcachepreloadctrlFieldIcachepreloadorderMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcachepreloadctrlFieldIcachepreloadorderMask)
	}
}

// RegisterIcachepreloadaddrType This description will be updated in the near future.
type RegisterIcachepreloadaddrType uint32

func (r *RegisterIcachepreloadaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcachepreloadaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcachepreloadaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcachepreloadaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcachepreloadaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcachepreloadaddrFieldIcachepreloadaddrShift = 0
	RegisterIcachepreloadaddrFieldIcachepreloadaddrMask  = 0xffffffff
)

// GetIcachepreloadaddr The bits are used to configure the start virtual address for preload operation. It should be combined with ICACHE_PRELOAD_SIZE_REG.
func (r *RegisterIcachepreloadaddrType) GetIcachepreloadaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIcachepreloadaddrFieldIcachepreloadaddrMask) >> RegisterIcachepreloadaddrFieldIcachepreloadaddrShift)
}

// SetIcachepreloadaddr The bits are used to configure the start virtual address for preload operation. It should be combined with ICACHE_PRELOAD_SIZE_REG.
func (r *RegisterIcachepreloadaddrType) SetIcachepreloadaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcachepreloadaddrFieldIcachepreloadaddrMask)|(uint32(value)<<RegisterIcachepreloadaddrFieldIcachepreloadaddrShift))
}

// RegisterIcachepreloadsizeType This description will be updated in the near future.
type RegisterIcachepreloadsizeType uint32

func (r *RegisterIcachepreloadsizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcachepreloadsizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcachepreloadsizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcachepreloadsizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcachepreloadsizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcachepreloadsizeFieldIcachepreloadsizeShift = 0
	RegisterIcachepreloadsizeFieldIcachepreloadsizeMask  = 0xffff
)

// GetIcachepreloadsize The bits are used to configure the length for preload operation. The bits are the counts of cache block. It should be combined with ICACHE_PRELOAD_ADDR_REG..
func (r *RegisterIcachepreloadsizeType) GetIcachepreloadsize() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIcachepreloadsizeFieldIcachepreloadsizeMask) >> RegisterIcachepreloadsizeFieldIcachepreloadsizeShift)
}

// SetIcachepreloadsize The bits are used to configure the length for preload operation. The bits are the counts of cache block. It should be combined with ICACHE_PRELOAD_ADDR_REG..
func (r *RegisterIcachepreloadsizeType) SetIcachepreloadsize(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcachepreloadsizeFieldIcachepreloadsizeMask)|(uint32(value)<<RegisterIcachepreloadsizeFieldIcachepreloadsizeShift))
}

// RegisterIcacheautoloadctrlType This description will be updated in the near future.
type RegisterIcacheautoloadctrlType uint32

func (r *RegisterIcacheautoloadctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcacheautoloadctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcacheautoloadctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcacheautoloadctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcacheautoloadctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcacheautoloadctrlFieldIcacheautoloadsct0enaShift = 0
	RegisterIcacheautoloadctrlFieldIcacheautoloadsct0enaMask  = 0x1
)

// GetIcacheautoloadsct0ena The bits are used to enable the first section for autoload operation.
func (r *RegisterIcacheautoloadctrlType) GetIcacheautoloadsct0ena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcacheautoloadctrlFieldIcacheautoloadsct0enaMask) != 0
}

// SetIcacheautoloadsct0ena The bits are used to enable the first section for autoload operation.
func (r *RegisterIcacheautoloadctrlType) SetIcacheautoloadsct0ena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcacheautoloadctrlFieldIcacheautoloadsct0enaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcacheautoloadctrlFieldIcacheautoloadsct0enaMask)
	}
}

const (
	RegisterIcacheautoloadctrlFieldIcacheautoloadsct1enaShift = 1
	RegisterIcacheautoloadctrlFieldIcacheautoloadsct1enaMask  = 0x2
)

// GetIcacheautoloadsct1ena The bits are used to enable the second section for autoload operation.
func (r *RegisterIcacheautoloadctrlType) GetIcacheautoloadsct1ena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcacheautoloadctrlFieldIcacheautoloadsct1enaMask) != 0
}

// SetIcacheautoloadsct1ena The bits are used to enable the second section for autoload operation.
func (r *RegisterIcacheautoloadctrlType) SetIcacheautoloadsct1ena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcacheautoloadctrlFieldIcacheautoloadsct1enaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcacheautoloadctrlFieldIcacheautoloadsct1enaMask)
	}
}

const (
	RegisterIcacheautoloadctrlFieldIcacheautoloadenaShift = 2
	RegisterIcacheautoloadctrlFieldIcacheautoloadenaMask  = 0x4
)

// GetIcacheautoloadena The bit is used to enable and disable autoload operation. It is combined with icache_autoload_done. 1: enable, 0: disable.
func (r *RegisterIcacheautoloadctrlType) GetIcacheautoloadena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcacheautoloadctrlFieldIcacheautoloadenaMask) != 0
}

// SetIcacheautoloadena The bit is used to enable and disable autoload operation. It is combined with icache_autoload_done. 1: enable, 0: disable.
func (r *RegisterIcacheautoloadctrlType) SetIcacheautoloadena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcacheautoloadctrlFieldIcacheautoloadenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcacheautoloadctrlFieldIcacheautoloadenaMask)
	}
}

const (
	RegisterIcacheautoloadctrlFieldIcacheautoloaddoneShift = 3
	RegisterIcacheautoloadctrlFieldIcacheautoloaddoneMask  = 0x8
)

// GetIcacheautoloaddone The bit is used to indicate autoload operation is finished.
func (r *RegisterIcacheautoloadctrlType) GetIcacheautoloaddone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcacheautoloadctrlFieldIcacheautoloaddoneMask) != 0
}

const (
	RegisterIcacheautoloadctrlFieldIcacheautoloadorderShift = 4
	RegisterIcacheautoloadctrlFieldIcacheautoloadorderMask  = 0x10
)

// GetIcacheautoloadorder The bits are used to configure the direction of autoload. 1: descending, 0: ascending.
func (r *RegisterIcacheautoloadctrlType) GetIcacheautoloadorder() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcacheautoloadctrlFieldIcacheautoloadorderMask) != 0
}

// SetIcacheautoloadorder The bits are used to configure the direction of autoload. 1: descending, 0: ascending.
func (r *RegisterIcacheautoloadctrlType) SetIcacheautoloadorder(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcacheautoloadctrlFieldIcacheautoloadorderMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcacheautoloadctrlFieldIcacheautoloadorderMask)
	}
}

const (
	RegisterIcacheautoloadctrlFieldIcacheautoloadrqstShift = 5
	RegisterIcacheautoloadctrlFieldIcacheautoloadrqstMask  = 0x60
)

// GetIcacheautoloadrqst The bits are used to configure trigger conditions for autoload. 0/3: cache miss, 1: cache hit, 2: both cache miss and hit.
func (r *RegisterIcacheautoloadctrlType) GetIcacheautoloadrqst() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIcacheautoloadctrlFieldIcacheautoloadrqstMask) >> RegisterIcacheautoloadctrlFieldIcacheautoloadrqstShift)
}

// SetIcacheautoloadrqst The bits are used to configure trigger conditions for autoload. 0/3: cache miss, 1: cache hit, 2: both cache miss and hit.
func (r *RegisterIcacheautoloadctrlType) SetIcacheautoloadrqst(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcacheautoloadctrlFieldIcacheautoloadrqstMask)|(uint32(value)<<RegisterIcacheautoloadctrlFieldIcacheautoloadrqstShift))
}

// RegisterIcacheautoloadsct0addrType This description will be updated in the near future.
type RegisterIcacheautoloadsct0addrType uint32

func (r *RegisterIcacheautoloadsct0addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcacheautoloadsct0addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcacheautoloadsct0addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcacheautoloadsct0addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcacheautoloadsct0addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcacheautoloadsct0addrFieldIcacheautoloadsct0addrShift = 0
	RegisterIcacheautoloadsct0addrFieldIcacheautoloadsct0addrMask  = 0xffffffff
)

// GetIcacheautoloadsct0addr The bits are used to configure the start virtual address of the first section for autoload operation. It should be combined with icache_autoload_sct0_ena.
func (r *RegisterIcacheautoloadsct0addrType) GetIcacheautoloadsct0addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIcacheautoloadsct0addrFieldIcacheautoloadsct0addrMask) >> RegisterIcacheautoloadsct0addrFieldIcacheautoloadsct0addrShift)
}

// SetIcacheautoloadsct0addr The bits are used to configure the start virtual address of the first section for autoload operation. It should be combined with icache_autoload_sct0_ena.
func (r *RegisterIcacheautoloadsct0addrType) SetIcacheautoloadsct0addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcacheautoloadsct0addrFieldIcacheautoloadsct0addrMask)|(uint32(value)<<RegisterIcacheautoloadsct0addrFieldIcacheautoloadsct0addrShift))
}

// RegisterIcacheautoloadsct0sizeType This description will be updated in the near future.
type RegisterIcacheautoloadsct0sizeType uint32

func (r *RegisterIcacheautoloadsct0sizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcacheautoloadsct0sizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcacheautoloadsct0sizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcacheautoloadsct0sizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcacheautoloadsct0sizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcacheautoloadsct0sizeFieldIcacheautoloadsct0sizeShift = 0
	RegisterIcacheautoloadsct0sizeFieldIcacheautoloadsct0sizeMask  = 0x7ffffff
)

// GetIcacheautoloadsct0size The bits are used to configure the length of the first section for autoload operation. It should be combined with icache_autoload_sct0_ena.
func (r *RegisterIcacheautoloadsct0sizeType) GetIcacheautoloadsct0size() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIcacheautoloadsct0sizeFieldIcacheautoloadsct0sizeMask) >> RegisterIcacheautoloadsct0sizeFieldIcacheautoloadsct0sizeShift)
}

// SetIcacheautoloadsct0size The bits are used to configure the length of the first section for autoload operation. It should be combined with icache_autoload_sct0_ena.
func (r *RegisterIcacheautoloadsct0sizeType) SetIcacheautoloadsct0size(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcacheautoloadsct0sizeFieldIcacheautoloadsct0sizeMask)|(uint32(value)<<RegisterIcacheautoloadsct0sizeFieldIcacheautoloadsct0sizeShift))
}

// RegisterIcacheautoloadsct1addrType This description will be updated in the near future.
type RegisterIcacheautoloadsct1addrType uint32

func (r *RegisterIcacheautoloadsct1addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcacheautoloadsct1addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcacheautoloadsct1addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcacheautoloadsct1addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcacheautoloadsct1addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcacheautoloadsct1addrFieldIcacheautoloadsct1addrShift = 0
	RegisterIcacheautoloadsct1addrFieldIcacheautoloadsct1addrMask  = 0xffffffff
)

// GetIcacheautoloadsct1addr The bits are used to configure the start virtual address of the second section for autoload operation. It should be combined with icache_autoload_sct1_ena.
func (r *RegisterIcacheautoloadsct1addrType) GetIcacheautoloadsct1addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIcacheautoloadsct1addrFieldIcacheautoloadsct1addrMask) >> RegisterIcacheautoloadsct1addrFieldIcacheautoloadsct1addrShift)
}

// SetIcacheautoloadsct1addr The bits are used to configure the start virtual address of the second section for autoload operation. It should be combined with icache_autoload_sct1_ena.
func (r *RegisterIcacheautoloadsct1addrType) SetIcacheautoloadsct1addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcacheautoloadsct1addrFieldIcacheautoloadsct1addrMask)|(uint32(value)<<RegisterIcacheautoloadsct1addrFieldIcacheautoloadsct1addrShift))
}

// RegisterIcacheautoloadsct1sizeType This description will be updated in the near future.
type RegisterIcacheautoloadsct1sizeType uint32

func (r *RegisterIcacheautoloadsct1sizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcacheautoloadsct1sizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcacheautoloadsct1sizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcacheautoloadsct1sizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcacheautoloadsct1sizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcacheautoloadsct1sizeFieldIcacheautoloadsct1sizeShift = 0
	RegisterIcacheautoloadsct1sizeFieldIcacheautoloadsct1sizeMask  = 0x7ffffff
)

// GetIcacheautoloadsct1size The bits are used to configure the length of the second section for autoload operation. It should be combined with icache_autoload_sct1_ena.
func (r *RegisterIcacheautoloadsct1sizeType) GetIcacheautoloadsct1size() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIcacheautoloadsct1sizeFieldIcacheautoloadsct1sizeMask) >> RegisterIcacheautoloadsct1sizeFieldIcacheautoloadsct1sizeShift)
}

// SetIcacheautoloadsct1size The bits are used to configure the length of the second section for autoload operation. It should be combined with icache_autoload_sct1_ena.
func (r *RegisterIcacheautoloadsct1sizeType) SetIcacheautoloadsct1size(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcacheautoloadsct1sizeFieldIcacheautoloadsct1sizeMask)|(uint32(value)<<RegisterIcacheautoloadsct1sizeFieldIcacheautoloadsct1sizeShift))
}

// RegisterIbustoflashstartvaddrType This description will be updated in the near future.
type RegisterIbustoflashstartvaddrType uint32

func (r *RegisterIbustoflashstartvaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIbustoflashstartvaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIbustoflashstartvaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIbustoflashstartvaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIbustoflashstartvaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIbustoflashstartvaddrFieldIbustoflashstartvaddrShift = 0
	RegisterIbustoflashstartvaddrFieldIbustoflashstartvaddrMask  = 0xffffffff
)

// GetIbustoflashstartvaddr The bits are used to configure the start virtual address of ibus to access flash. The register is used to give constraints to ibus access counter.
func (r *RegisterIbustoflashstartvaddrType) GetIbustoflashstartvaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIbustoflashstartvaddrFieldIbustoflashstartvaddrMask) >> RegisterIbustoflashstartvaddrFieldIbustoflashstartvaddrShift)
}

// SetIbustoflashstartvaddr The bits are used to configure the start virtual address of ibus to access flash. The register is used to give constraints to ibus access counter.
func (r *RegisterIbustoflashstartvaddrType) SetIbustoflashstartvaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIbustoflashstartvaddrFieldIbustoflashstartvaddrMask)|(uint32(value)<<RegisterIbustoflashstartvaddrFieldIbustoflashstartvaddrShift))
}

// RegisterIbustoflashendvaddrType This description will be updated in the near future.
type RegisterIbustoflashendvaddrType uint32

func (r *RegisterIbustoflashendvaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIbustoflashendvaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIbustoflashendvaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIbustoflashendvaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIbustoflashendvaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIbustoflashendvaddrFieldIbustoflashendvaddrShift = 0
	RegisterIbustoflashendvaddrFieldIbustoflashendvaddrMask  = 0xffffffff
)

// GetIbustoflashendvaddr The bits are used to configure the end virtual address of ibus to access flash. The register is used to give constraints to ibus access counter.
func (r *RegisterIbustoflashendvaddrType) GetIbustoflashendvaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIbustoflashendvaddrFieldIbustoflashendvaddrMask) >> RegisterIbustoflashendvaddrFieldIbustoflashendvaddrShift)
}

// SetIbustoflashendvaddr The bits are used to configure the end virtual address of ibus to access flash. The register is used to give constraints to ibus access counter.
func (r *RegisterIbustoflashendvaddrType) SetIbustoflashendvaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIbustoflashendvaddrFieldIbustoflashendvaddrMask)|(uint32(value)<<RegisterIbustoflashendvaddrFieldIbustoflashendvaddrShift))
}

// RegisterDbustoflashstartvaddrType This description will be updated in the near future.
type RegisterDbustoflashstartvaddrType uint32

func (r *RegisterDbustoflashstartvaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbustoflashstartvaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbustoflashstartvaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbustoflashstartvaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbustoflashstartvaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbustoflashstartvaddrFieldDbustoflashstartvaddrShift = 0
	RegisterDbustoflashstartvaddrFieldDbustoflashstartvaddrMask  = 0xffffffff
)

// GetDbustoflashstartvaddr The bits are used to configure the start virtual address of dbus to access flash. The register is used to give constraints to dbus access counter.
func (r *RegisterDbustoflashstartvaddrType) GetDbustoflashstartvaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDbustoflashstartvaddrFieldDbustoflashstartvaddrMask) >> RegisterDbustoflashstartvaddrFieldDbustoflashstartvaddrShift)
}

// SetDbustoflashstartvaddr The bits are used to configure the start virtual address of dbus to access flash. The register is used to give constraints to dbus access counter.
func (r *RegisterDbustoflashstartvaddrType) SetDbustoflashstartvaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbustoflashstartvaddrFieldDbustoflashstartvaddrMask)|(uint32(value)<<RegisterDbustoflashstartvaddrFieldDbustoflashstartvaddrShift))
}

// RegisterDbustoflashendvaddrType This description will be updated in the near future.
type RegisterDbustoflashendvaddrType uint32

func (r *RegisterDbustoflashendvaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbustoflashendvaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbustoflashendvaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbustoflashendvaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbustoflashendvaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbustoflashendvaddrFieldDbustoflashendvaddrShift = 0
	RegisterDbustoflashendvaddrFieldDbustoflashendvaddrMask  = 0xffffffff
)

// GetDbustoflashendvaddr The bits are used to configure the end virtual address of dbus to access flash. The register is used to give constraints to dbus access counter.
func (r *RegisterDbustoflashendvaddrType) GetDbustoflashendvaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDbustoflashendvaddrFieldDbustoflashendvaddrMask) >> RegisterDbustoflashendvaddrFieldDbustoflashendvaddrShift)
}

// SetDbustoflashendvaddr The bits are used to configure the end virtual address of dbus to access flash. The register is used to give constraints to dbus access counter.
func (r *RegisterDbustoflashendvaddrType) SetDbustoflashendvaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbustoflashendvaddrFieldDbustoflashendvaddrMask)|(uint32(value)<<RegisterDbustoflashendvaddrFieldDbustoflashendvaddrShift))
}

// RegisterCacheacscntclrType This description will be updated in the near future.
type RegisterCacheacscntclrType uint32

func (r *RegisterCacheacscntclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCacheacscntclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCacheacscntclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCacheacscntclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCacheacscntclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCacheacscntclrFieldIbusacscntclrShift = 0
	RegisterCacheacscntclrFieldIbusacscntclrMask  = 0x1
)

// SetIbusacscntclr The bit is used to clear ibus counter.
func (r *RegisterCacheacscntclrType) SetIbusacscntclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheacscntclrFieldIbusacscntclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheacscntclrFieldIbusacscntclrMask)
	}
}

const (
	RegisterCacheacscntclrFieldDbusacscntclrShift = 1
	RegisterCacheacscntclrFieldDbusacscntclrMask  = 0x2
)

// SetDbusacscntclr The bit is used to clear dbus counter.
func (r *RegisterCacheacscntclrType) SetDbusacscntclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheacscntclrFieldDbusacscntclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheacscntclrFieldDbusacscntclrMask)
	}
}

// RegisterIbusacsmisscntType This description will be updated in the near future.
type RegisterIbusacsmisscntType uint32

func (r *RegisterIbusacsmisscntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIbusacsmisscntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIbusacsmisscntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIbusacsmisscntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIbusacsmisscntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIbusacsmisscntFieldIbusacsmisscntShift = 0
	RegisterIbusacsmisscntFieldIbusacsmisscntMask  = 0xffffffff
)

// GetIbusacsmisscnt The bits are used to count the number of the cache miss caused by ibus access flash.
func (r *RegisterIbusacsmisscntType) GetIbusacsmisscnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIbusacsmisscntFieldIbusacsmisscntMask) >> RegisterIbusacsmisscntFieldIbusacsmisscntShift)
}

// RegisterIbusacscntType This description will be updated in the near future.
type RegisterIbusacscntType uint32

func (r *RegisterIbusacscntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIbusacscntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIbusacscntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIbusacscntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIbusacscntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIbusacscntFieldIbusacscntShift = 0
	RegisterIbusacscntFieldIbusacscntMask  = 0xffffffff
)

// GetIbusacscnt The bits are used to count the number of ibus access flash through icache.
func (r *RegisterIbusacscntType) GetIbusacscnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIbusacscntFieldIbusacscntMask) >> RegisterIbusacscntFieldIbusacscntShift)
}

// RegisterDbusacsflashmisscntType This description will be updated in the near future.
type RegisterDbusacsflashmisscntType uint32

func (r *RegisterDbusacsflashmisscntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbusacsflashmisscntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbusacsflashmisscntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbusacsflashmisscntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbusacsflashmisscntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbusacsflashmisscntFieldDbusacsflashmisscntShift = 0
	RegisterDbusacsflashmisscntFieldDbusacsflashmisscntMask  = 0xffffffff
)

// GetDbusacsflashmisscnt The bits are used to count the number of the cache miss caused by dbus access flash.
func (r *RegisterDbusacsflashmisscntType) GetDbusacsflashmisscnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDbusacsflashmisscntFieldDbusacsflashmisscntMask) >> RegisterDbusacsflashmisscntFieldDbusacsflashmisscntShift)
}

// RegisterDbusacscntType This description will be updated in the near future.
type RegisterDbusacscntType uint32

func (r *RegisterDbusacscntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbusacscntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbusacscntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbusacscntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbusacscntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbusacscntFieldDbusacscntShift = 0
	RegisterDbusacscntFieldDbusacscntMask  = 0xffffffff
)

// GetDbusacscnt The bits are used to count the number of dbus access flash through icache.
func (r *RegisterDbusacscntType) GetDbusacscnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDbusacscntFieldDbusacscntMask) >> RegisterDbusacscntFieldDbusacscntShift)
}

// RegisterCacheilgintenaType This description will be updated in the near future.
type RegisterCacheilgintenaType uint32

func (r *RegisterCacheilgintenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCacheilgintenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCacheilgintenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCacheilgintenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCacheilgintenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCacheilgintenaFieldIcachesyncopfaultintenaShift = 0
	RegisterCacheilgintenaFieldIcachesyncopfaultintenaMask  = 0x1
)

// GetIcachesyncopfaultintena The bit is used to enable interrupt by sync configurations fault.
func (r *RegisterCacheilgintenaType) GetIcachesyncopfaultintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheilgintenaFieldIcachesyncopfaultintenaMask) != 0
}

// SetIcachesyncopfaultintena The bit is used to enable interrupt by sync configurations fault.
func (r *RegisterCacheilgintenaType) SetIcachesyncopfaultintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheilgintenaFieldIcachesyncopfaultintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheilgintenaFieldIcachesyncopfaultintenaMask)
	}
}

const (
	RegisterCacheilgintenaFieldIcachepreloadopfaultintenaShift = 1
	RegisterCacheilgintenaFieldIcachepreloadopfaultintenaMask  = 0x2
)

// GetIcachepreloadopfaultintena The bit is used to enable interrupt by preload configurations fault.
func (r *RegisterCacheilgintenaType) GetIcachepreloadopfaultintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheilgintenaFieldIcachepreloadopfaultintenaMask) != 0
}

// SetIcachepreloadopfaultintena The bit is used to enable interrupt by preload configurations fault.
func (r *RegisterCacheilgintenaType) SetIcachepreloadopfaultintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheilgintenaFieldIcachepreloadopfaultintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheilgintenaFieldIcachepreloadopfaultintenaMask)
	}
}

const (
	RegisterCacheilgintenaFieldMmuentryfaultintenaShift = 5
	RegisterCacheilgintenaFieldMmuentryfaultintenaMask  = 0x20
)

// GetMmuentryfaultintena The bit is used to enable interrupt by mmu entry fault.
func (r *RegisterCacheilgintenaType) GetMmuentryfaultintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheilgintenaFieldMmuentryfaultintenaMask) != 0
}

// SetMmuentryfaultintena The bit is used to enable interrupt by mmu entry fault.
func (r *RegisterCacheilgintenaType) SetMmuentryfaultintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheilgintenaFieldMmuentryfaultintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheilgintenaFieldMmuentryfaultintenaMask)
	}
}

const (
	RegisterCacheilgintenaFieldIbuscntovfintenaShift = 7
	RegisterCacheilgintenaFieldIbuscntovfintenaMask  = 0x80
)

// GetIbuscntovfintena The bit is used to enable interrupt by ibus counter overflow.
func (r *RegisterCacheilgintenaType) GetIbuscntovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheilgintenaFieldIbuscntovfintenaMask) != 0
}

// SetIbuscntovfintena The bit is used to enable interrupt by ibus counter overflow.
func (r *RegisterCacheilgintenaType) SetIbuscntovfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheilgintenaFieldIbuscntovfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheilgintenaFieldIbuscntovfintenaMask)
	}
}

const (
	RegisterCacheilgintenaFieldDbuscntovfintenaShift = 8
	RegisterCacheilgintenaFieldDbuscntovfintenaMask  = 0x100
)

// GetDbuscntovfintena The bit is used to enable interrupt by dbus counter overflow.
func (r *RegisterCacheilgintenaType) GetDbuscntovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheilgintenaFieldDbuscntovfintenaMask) != 0
}

// SetDbuscntovfintena The bit is used to enable interrupt by dbus counter overflow.
func (r *RegisterCacheilgintenaType) SetDbuscntovfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheilgintenaFieldDbuscntovfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheilgintenaFieldDbuscntovfintenaMask)
	}
}

// RegisterCacheilgintclrType This description will be updated in the near future.
type RegisterCacheilgintclrType uint32

func (r *RegisterCacheilgintclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCacheilgintclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCacheilgintclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCacheilgintclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCacheilgintclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCacheilgintclrFieldIcachesyncopfaultintclrShift = 0
	RegisterCacheilgintclrFieldIcachesyncopfaultintclrMask  = 0x1
)

// SetIcachesyncopfaultintclr The bit is used to clear interrupt by sync configurations fault.
func (r *RegisterCacheilgintclrType) SetIcachesyncopfaultintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheilgintclrFieldIcachesyncopfaultintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheilgintclrFieldIcachesyncopfaultintclrMask)
	}
}

const (
	RegisterCacheilgintclrFieldIcachepreloadopfaultintclrShift = 1
	RegisterCacheilgintclrFieldIcachepreloadopfaultintclrMask  = 0x2
)

// SetIcachepreloadopfaultintclr The bit is used to clear interrupt by preload configurations fault.
func (r *RegisterCacheilgintclrType) SetIcachepreloadopfaultintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheilgintclrFieldIcachepreloadopfaultintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheilgintclrFieldIcachepreloadopfaultintclrMask)
	}
}

const (
	RegisterCacheilgintclrFieldMmuentryfaultintclrShift = 5
	RegisterCacheilgintclrFieldMmuentryfaultintclrMask  = 0x20
)

// SetMmuentryfaultintclr The bit is used to clear interrupt by mmu entry fault.
func (r *RegisterCacheilgintclrType) SetMmuentryfaultintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheilgintclrFieldMmuentryfaultintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheilgintclrFieldMmuentryfaultintclrMask)
	}
}

const (
	RegisterCacheilgintclrFieldIbuscntovfintclrShift = 7
	RegisterCacheilgintclrFieldIbuscntovfintclrMask  = 0x80
)

// SetIbuscntovfintclr The bit is used to clear interrupt by ibus counter overflow.
func (r *RegisterCacheilgintclrType) SetIbuscntovfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheilgintclrFieldIbuscntovfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheilgintclrFieldIbuscntovfintclrMask)
	}
}

const (
	RegisterCacheilgintclrFieldDbuscntovfintclrShift = 8
	RegisterCacheilgintclrFieldDbuscntovfintclrMask  = 0x100
)

// SetDbuscntovfintclr The bit is used to clear interrupt by dbus counter overflow.
func (r *RegisterCacheilgintclrType) SetDbuscntovfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheilgintclrFieldDbuscntovfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheilgintclrFieldDbuscntovfintclrMask)
	}
}

// RegisterCacheilgintstType This description will be updated in the near future.
type RegisterCacheilgintstType uint32

func (r *RegisterCacheilgintstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCacheilgintstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCacheilgintstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCacheilgintstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCacheilgintstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCacheilgintstFieldIcachesyncopfaultstShift = 0
	RegisterCacheilgintstFieldIcachesyncopfaultstMask  = 0x1
)

// GetIcachesyncopfaultst The bit is used to indicate interrupt by sync configurations fault.
func (r *RegisterCacheilgintstType) GetIcachesyncopfaultst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheilgintstFieldIcachesyncopfaultstMask) != 0
}

const (
	RegisterCacheilgintstFieldIcachepreloadopfaultstShift = 1
	RegisterCacheilgintstFieldIcachepreloadopfaultstMask  = 0x2
)

// GetIcachepreloadopfaultst The bit is used to indicate interrupt by preload configurations fault.
func (r *RegisterCacheilgintstType) GetIcachepreloadopfaultst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheilgintstFieldIcachepreloadopfaultstMask) != 0
}

const (
	RegisterCacheilgintstFieldMmuentryfaultstShift = 5
	RegisterCacheilgintstFieldMmuentryfaultstMask  = 0x20
)

// GetMmuentryfaultst The bit is used to indicate interrupt by mmu entry fault.
func (r *RegisterCacheilgintstType) GetMmuentryfaultst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheilgintstFieldMmuentryfaultstMask) != 0
}

const (
	RegisterCacheilgintstFieldIbusacscntovfstShift = 7
	RegisterCacheilgintstFieldIbusacscntovfstMask  = 0x80
)

// GetIbusacscntovfst The bit is used to indicate interrupt by ibus access flash/spiram counter overflow.
func (r *RegisterCacheilgintstType) GetIbusacscntovfst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheilgintstFieldIbusacscntovfstMask) != 0
}

const (
	RegisterCacheilgintstFieldIbusacsmisscntovfstShift = 8
	RegisterCacheilgintstFieldIbusacsmisscntovfstMask  = 0x100
)

// GetIbusacsmisscntovfst The bit is used to indicate interrupt by ibus access flash/spiram miss counter overflow.
func (r *RegisterCacheilgintstType) GetIbusacsmisscntovfst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheilgintstFieldIbusacsmisscntovfstMask) != 0
}

const (
	RegisterCacheilgintstFieldDbusacscntovfstShift = 9
	RegisterCacheilgintstFieldDbusacscntovfstMask  = 0x200
)

// GetDbusacscntovfst The bit is used to indicate interrupt by dbus access flash/spiram counter overflow.
func (r *RegisterCacheilgintstType) GetDbusacscntovfst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheilgintstFieldDbusacscntovfstMask) != 0
}

const (
	RegisterCacheilgintstFieldDbusacsflashmisscntovfstShift = 10
	RegisterCacheilgintstFieldDbusacsflashmisscntovfstMask  = 0x400
)

// GetDbusacsflashmisscntovfst The bit is used to indicate interrupt by dbus access flash miss counter overflow.
func (r *RegisterCacheilgintstType) GetDbusacsflashmisscntovfst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheilgintstFieldDbusacsflashmisscntovfstMask) != 0
}

// RegisterCore0acscacheintenaType This description will be updated in the near future.
type RegisterCore0acscacheintenaType uint32

func (r *RegisterCore0acscacheintenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0acscacheintenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0acscacheintenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0acscacheintenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0acscacheintenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0acscacheintenaFieldCore0ibusacsmskicintenaShift = 0
	RegisterCore0acscacheintenaFieldCore0ibusacsmskicintenaMask  = 0x1
)

// GetCore0ibusacsmskicintena The bit is used to enable interrupt by cpu access icache while the corresponding ibus is disabled which include speculative access.
func (r *RegisterCore0acscacheintenaType) GetCore0ibusacsmskicintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0acscacheintenaFieldCore0ibusacsmskicintenaMask) != 0
}

// SetCore0ibusacsmskicintena The bit is used to enable interrupt by cpu access icache while the corresponding ibus is disabled which include speculative access.
func (r *RegisterCore0acscacheintenaType) SetCore0ibusacsmskicintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0acscacheintenaFieldCore0ibusacsmskicintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0acscacheintenaFieldCore0ibusacsmskicintenaMask)
	}
}

const (
	RegisterCore0acscacheintenaFieldCore0ibuswricintenaShift = 1
	RegisterCore0acscacheintenaFieldCore0ibuswricintenaMask  = 0x2
)

// GetCore0ibuswricintena The bit is used to enable interrupt by ibus trying to write icache
func (r *RegisterCore0acscacheintenaType) GetCore0ibuswricintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0acscacheintenaFieldCore0ibuswricintenaMask) != 0
}

// SetCore0ibuswricintena The bit is used to enable interrupt by ibus trying to write icache
func (r *RegisterCore0acscacheintenaType) SetCore0ibuswricintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0acscacheintenaFieldCore0ibuswricintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0acscacheintenaFieldCore0ibuswricintenaMask)
	}
}

const (
	RegisterCore0acscacheintenaFieldCore0ibusrejectintenaShift = 2
	RegisterCore0acscacheintenaFieldCore0ibusrejectintenaMask  = 0x4
)

// GetCore0ibusrejectintena The bit is used to enable interrupt by authentication fail.
func (r *RegisterCore0acscacheintenaType) GetCore0ibusrejectintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0acscacheintenaFieldCore0ibusrejectintenaMask) != 0
}

// SetCore0ibusrejectintena The bit is used to enable interrupt by authentication fail.
func (r *RegisterCore0acscacheintenaType) SetCore0ibusrejectintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0acscacheintenaFieldCore0ibusrejectintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0acscacheintenaFieldCore0ibusrejectintenaMask)
	}
}

const (
	RegisterCore0acscacheintenaFieldCore0dbusacsmskicintenaShift = 3
	RegisterCore0acscacheintenaFieldCore0dbusacsmskicintenaMask  = 0x8
)

// GetCore0dbusacsmskicintena The bit is used to enable interrupt by cpu access icache while the corresponding dbus is disabled which include speculative access.
func (r *RegisterCore0acscacheintenaType) GetCore0dbusacsmskicintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0acscacheintenaFieldCore0dbusacsmskicintenaMask) != 0
}

// SetCore0dbusacsmskicintena The bit is used to enable interrupt by cpu access icache while the corresponding dbus is disabled which include speculative access.
func (r *RegisterCore0acscacheintenaType) SetCore0dbusacsmskicintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0acscacheintenaFieldCore0dbusacsmskicintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0acscacheintenaFieldCore0dbusacsmskicintenaMask)
	}
}

const (
	RegisterCore0acscacheintenaFieldCore0dbusrejectintenaShift = 4
	RegisterCore0acscacheintenaFieldCore0dbusrejectintenaMask  = 0x10
)

// GetCore0dbusrejectintena The bit is used to enable interrupt by authentication fail.
func (r *RegisterCore0acscacheintenaType) GetCore0dbusrejectintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0acscacheintenaFieldCore0dbusrejectintenaMask) != 0
}

// SetCore0dbusrejectintena The bit is used to enable interrupt by authentication fail.
func (r *RegisterCore0acscacheintenaType) SetCore0dbusrejectintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0acscacheintenaFieldCore0dbusrejectintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0acscacheintenaFieldCore0dbusrejectintenaMask)
	}
}

const (
	RegisterCore0acscacheintenaFieldCore0dbuswricintenaShift = 5
	RegisterCore0acscacheintenaFieldCore0dbuswricintenaMask  = 0x20
)

// GetCore0dbuswricintena The bit is used to enable interrupt by dbus trying to write icache
func (r *RegisterCore0acscacheintenaType) GetCore0dbuswricintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0acscacheintenaFieldCore0dbuswricintenaMask) != 0
}

// SetCore0dbuswricintena The bit is used to enable interrupt by dbus trying to write icache
func (r *RegisterCore0acscacheintenaType) SetCore0dbuswricintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0acscacheintenaFieldCore0dbuswricintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0acscacheintenaFieldCore0dbuswricintenaMask)
	}
}

// RegisterCore0acscacheintclrType This description will be updated in the near future.
type RegisterCore0acscacheintclrType uint32

func (r *RegisterCore0acscacheintclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0acscacheintclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0acscacheintclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0acscacheintclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0acscacheintclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0acscacheintclrFieldCore0ibusacsmskicintclrShift = 0
	RegisterCore0acscacheintclrFieldCore0ibusacsmskicintclrMask  = 0x1
)

// SetCore0ibusacsmskicintclr The bit is used to clear interrupt by cpu access icache while the corresponding ibus is disabled or icache is disabled which include speculative access.
func (r *RegisterCore0acscacheintclrType) SetCore0ibusacsmskicintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0acscacheintclrFieldCore0ibusacsmskicintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0acscacheintclrFieldCore0ibusacsmskicintclrMask)
	}
}

const (
	RegisterCore0acscacheintclrFieldCore0ibuswricintclrShift = 1
	RegisterCore0acscacheintclrFieldCore0ibuswricintclrMask  = 0x2
)

// SetCore0ibuswricintclr The bit is used to clear interrupt by ibus trying to write icache
func (r *RegisterCore0acscacheintclrType) SetCore0ibuswricintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0acscacheintclrFieldCore0ibuswricintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0acscacheintclrFieldCore0ibuswricintclrMask)
	}
}

const (
	RegisterCore0acscacheintclrFieldCore0ibusrejectintclrShift = 2
	RegisterCore0acscacheintclrFieldCore0ibusrejectintclrMask  = 0x4
)

// SetCore0ibusrejectintclr The bit is used to clear interrupt by authentication fail.
func (r *RegisterCore0acscacheintclrType) SetCore0ibusrejectintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0acscacheintclrFieldCore0ibusrejectintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0acscacheintclrFieldCore0ibusrejectintclrMask)
	}
}

const (
	RegisterCore0acscacheintclrFieldCore0dbusacsmskicintclrShift = 3
	RegisterCore0acscacheintclrFieldCore0dbusacsmskicintclrMask  = 0x8
)

// SetCore0dbusacsmskicintclr The bit is used to clear interrupt by cpu access icache while the corresponding dbus is disabled or icache is disabled which include speculative access.
func (r *RegisterCore0acscacheintclrType) SetCore0dbusacsmskicintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0acscacheintclrFieldCore0dbusacsmskicintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0acscacheintclrFieldCore0dbusacsmskicintclrMask)
	}
}

const (
	RegisterCore0acscacheintclrFieldCore0dbusrejectintclrShift = 4
	RegisterCore0acscacheintclrFieldCore0dbusrejectintclrMask  = 0x10
)

// SetCore0dbusrejectintclr The bit is used to clear interrupt by authentication fail.
func (r *RegisterCore0acscacheintclrType) SetCore0dbusrejectintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0acscacheintclrFieldCore0dbusrejectintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0acscacheintclrFieldCore0dbusrejectintclrMask)
	}
}

const (
	RegisterCore0acscacheintclrFieldCore0dbuswricintclrShift = 5
	RegisterCore0acscacheintclrFieldCore0dbuswricintclrMask  = 0x20
)

// SetCore0dbuswricintclr The bit is used to clear interrupt by dbus trying to write icache
func (r *RegisterCore0acscacheintclrType) SetCore0dbuswricintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0acscacheintclrFieldCore0dbuswricintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0acscacheintclrFieldCore0dbuswricintclrMask)
	}
}

// RegisterCore0acscacheintstType This description will be updated in the near future.
type RegisterCore0acscacheintstType uint32

func (r *RegisterCore0acscacheintstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0acscacheintstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0acscacheintstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0acscacheintstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0acscacheintstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0acscacheintstFieldCore0ibusacsmskicachestShift = 0
	RegisterCore0acscacheintstFieldCore0ibusacsmskicachestMask  = 0x1
)

// GetCore0ibusacsmskicachest The bit is used to indicate interrupt by cpu access icache while the core0_ibus is disabled or icache is disabled which include speculative access.
func (r *RegisterCore0acscacheintstType) GetCore0ibusacsmskicachest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0acscacheintstFieldCore0ibusacsmskicachestMask) != 0
}

const (
	RegisterCore0acscacheintstFieldCore0ibuswricachestShift = 1
	RegisterCore0acscacheintstFieldCore0ibuswricachestMask  = 0x2
)

// GetCore0ibuswricachest The bit is used to indicate interrupt by ibus trying to write icache
func (r *RegisterCore0acscacheintstType) GetCore0ibuswricachest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0acscacheintstFieldCore0ibuswricachestMask) != 0
}

const (
	RegisterCore0acscacheintstFieldCore0ibusrejectstShift = 2
	RegisterCore0acscacheintstFieldCore0ibusrejectstMask  = 0x4
)

// GetCore0ibusrejectst The bit is used to indicate interrupt by authentication fail.
func (r *RegisterCore0acscacheintstType) GetCore0ibusrejectst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0acscacheintstFieldCore0ibusrejectstMask) != 0
}

const (
	RegisterCore0acscacheintstFieldCore0dbusacsmskicachestShift = 3
	RegisterCore0acscacheintstFieldCore0dbusacsmskicachestMask  = 0x8
)

// GetCore0dbusacsmskicachest The bit is used to indicate interrupt by cpu access icache while the core0_dbus is disabled or icache is disabled which include speculative access.
func (r *RegisterCore0acscacheintstType) GetCore0dbusacsmskicachest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0acscacheintstFieldCore0dbusacsmskicachestMask) != 0
}

const (
	RegisterCore0acscacheintstFieldCore0dbusrejectstShift = 4
	RegisterCore0acscacheintstFieldCore0dbusrejectstMask  = 0x10
)

// GetCore0dbusrejectst The bit is used to indicate interrupt by authentication fail.
func (r *RegisterCore0acscacheintstType) GetCore0dbusrejectst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0acscacheintstFieldCore0dbusrejectstMask) != 0
}

const (
	RegisterCore0acscacheintstFieldCore0dbuswricachestShift = 5
	RegisterCore0acscacheintstFieldCore0dbuswricachestMask  = 0x20
)

// GetCore0dbuswricachest The bit is used to indicate interrupt by dbus trying to write icache
func (r *RegisterCore0acscacheintstType) GetCore0dbuswricachest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0acscacheintstFieldCore0dbuswricachestMask) != 0
}

// RegisterCore0dbusrejectstType This description will be updated in the near future.
type RegisterCore0dbusrejectstType uint32

func (r *RegisterCore0dbusrejectstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0dbusrejectstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0dbusrejectstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0dbusrejectstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0dbusrejectstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0dbusrejectstFieldCore0dbusattrShift = 0
	RegisterCore0dbusrejectstFieldCore0dbusattrMask  = 0x7
)

// GetCore0dbusattr The bits are used to indicate the attribute of CPU access dbus when authentication fail. 0: invalidate, 1: execute-able, 2: read-able, 4: write-able.
func (r *RegisterCore0dbusrejectstType) GetCore0dbusattr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0dbusrejectstFieldCore0dbusattrMask) >> RegisterCore0dbusrejectstFieldCore0dbusattrShift)
}

const (
	RegisterCore0dbusrejectstFieldCore0dbusworldShift = 3
	RegisterCore0dbusrejectstFieldCore0dbusworldMask  = 0x8
)

// GetCore0dbusworld The bit is used to indicate the world of CPU access dbus when authentication fail. 0: WORLD0, 1: WORLD1
func (r *RegisterCore0dbusrejectstType) GetCore0dbusworld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0dbusrejectstFieldCore0dbusworldMask) != 0
}

// RegisterCore0dbusrejectvaddrType This description will be updated in the near future.
type RegisterCore0dbusrejectvaddrType uint32

func (r *RegisterCore0dbusrejectvaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0dbusrejectvaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0dbusrejectvaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0dbusrejectvaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0dbusrejectvaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0dbusrejectvaddrFieldCore0dbusvaddrShift = 0
	RegisterCore0dbusrejectvaddrFieldCore0dbusvaddrMask  = 0xffffffff
)

// GetCore0dbusvaddr The bits are used to indicate the virtual address of CPU access dbus when authentication fail.
func (r *RegisterCore0dbusrejectvaddrType) GetCore0dbusvaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0dbusrejectvaddrFieldCore0dbusvaddrMask) >> RegisterCore0dbusrejectvaddrFieldCore0dbusvaddrShift)
}

// RegisterCore0ibusrejectstType This description will be updated in the near future.
type RegisterCore0ibusrejectstType uint32

func (r *RegisterCore0ibusrejectstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0ibusrejectstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0ibusrejectstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0ibusrejectstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0ibusrejectstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0ibusrejectstFieldCore0ibusattrShift = 0
	RegisterCore0ibusrejectstFieldCore0ibusattrMask  = 0x7
)

// GetCore0ibusattr The bits are used to indicate the attribute of CPU access ibus when authentication fail. 0: invalidate, 1: execute-able, 2: read-able
func (r *RegisterCore0ibusrejectstType) GetCore0ibusattr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0ibusrejectstFieldCore0ibusattrMask) >> RegisterCore0ibusrejectstFieldCore0ibusattrShift)
}

const (
	RegisterCore0ibusrejectstFieldCore0ibusworldShift = 3
	RegisterCore0ibusrejectstFieldCore0ibusworldMask  = 0x8
)

// GetCore0ibusworld The bit is used to indicate the world of CPU access ibus when authentication fail. 0: WORLD0, 1: WORLD1
func (r *RegisterCore0ibusrejectstType) GetCore0ibusworld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0ibusrejectstFieldCore0ibusworldMask) != 0
}

// RegisterCore0ibusrejectvaddrType This description will be updated in the near future.
type RegisterCore0ibusrejectvaddrType uint32

func (r *RegisterCore0ibusrejectvaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0ibusrejectvaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0ibusrejectvaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0ibusrejectvaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0ibusrejectvaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0ibusrejectvaddrFieldCore0ibusvaddrShift = 0
	RegisterCore0ibusrejectvaddrFieldCore0ibusvaddrMask  = 0xffffffff
)

// GetCore0ibusvaddr The bits are used to indicate the virtual address of CPU access ibus when authentication fail.
func (r *RegisterCore0ibusrejectvaddrType) GetCore0ibusvaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0ibusrejectvaddrFieldCore0ibusvaddrMask) >> RegisterCore0ibusrejectvaddrFieldCore0ibusvaddrShift)
}

// RegisterCachemmufaultcontentType This description will be updated in the near future.
type RegisterCachemmufaultcontentType uint32

func (r *RegisterCachemmufaultcontentType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachemmufaultcontentType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachemmufaultcontentType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachemmufaultcontentType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachemmufaultcontentType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachemmufaultcontentFieldCachemmufaultcontentShift = 0
	RegisterCachemmufaultcontentFieldCachemmufaultcontentMask  = 0x3ff
)

// GetCachemmufaultcontent The bits are used to indicate the content of mmu entry which cause mmu fault..
func (r *RegisterCachemmufaultcontentType) GetCachemmufaultcontent() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCachemmufaultcontentFieldCachemmufaultcontentMask) >> RegisterCachemmufaultcontentFieldCachemmufaultcontentShift)
}

const (
	RegisterCachemmufaultcontentFieldCachemmufaultcodeShift = 10
	RegisterCachemmufaultcontentFieldCachemmufaultcodeMask  = 0x3c00
)

// GetCachemmufaultcode The right-most 3 bits are used to indicate the operations which cause mmu fault occurrence. 0: default, 1: cpu miss, 2: preload miss, 3: writeback, 4: cpu miss evict recovery address, 5: load miss evict recovery address, 6: external dma tx, 7: external dma rx. The most significant bit is used to indicate this operation occurs in which one icache.
func (r *RegisterCachemmufaultcontentType) GetCachemmufaultcode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCachemmufaultcontentFieldCachemmufaultcodeMask) >> RegisterCachemmufaultcontentFieldCachemmufaultcodeShift)
}

// RegisterCachemmufaultvaddrType This description will be updated in the near future.
type RegisterCachemmufaultvaddrType uint32

func (r *RegisterCachemmufaultvaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachemmufaultvaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachemmufaultvaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachemmufaultvaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachemmufaultvaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachemmufaultvaddrFieldCachemmufaultvaddrShift = 0
	RegisterCachemmufaultvaddrFieldCachemmufaultvaddrMask  = 0xffffffff
)

// GetCachemmufaultvaddr The bits are used to indicate the virtual address which cause mmu fault..
func (r *RegisterCachemmufaultvaddrType) GetCachemmufaultvaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCachemmufaultvaddrFieldCachemmufaultvaddrMask) >> RegisterCachemmufaultvaddrFieldCachemmufaultvaddrShift)
}

// RegisterCachewraparoundctrlType This description will be updated in the near future.
type RegisterCachewraparoundctrlType uint32

func (r *RegisterCachewraparoundctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachewraparoundctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachewraparoundctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachewraparoundctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachewraparoundctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachewraparoundctrlFieldCacheflashwraparoundShift = 0
	RegisterCachewraparoundctrlFieldCacheflashwraparoundMask  = 0x1
)

// GetCacheflashwraparound The bit is used to enable wrap around mode when read data from flash.
func (r *RegisterCachewraparoundctrlType) GetCacheflashwraparound() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachewraparoundctrlFieldCacheflashwraparoundMask) != 0
}

// SetCacheflashwraparound The bit is used to enable wrap around mode when read data from flash.
func (r *RegisterCachewraparoundctrlType) SetCacheflashwraparound(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachewraparoundctrlFieldCacheflashwraparoundMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachewraparoundctrlFieldCacheflashwraparoundMask)
	}
}

// RegisterCachemmupowerctrlType This description will be updated in the near future.
type RegisterCachemmupowerctrlType uint32

func (r *RegisterCachemmupowerctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachemmupowerctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachemmupowerctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachemmupowerctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachemmupowerctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachemmupowerctrlFieldCachemmumemforceonShift = 0
	RegisterCachemmupowerctrlFieldCachemmumemforceonMask  = 0x1
)

// GetCachemmumemforceon The bit is used to enable clock gating to save power when access mmu memory, 0: enable, 1: disable
func (r *RegisterCachemmupowerctrlType) GetCachemmumemforceon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachemmupowerctrlFieldCachemmumemforceonMask) != 0
}

// SetCachemmumemforceon The bit is used to enable clock gating to save power when access mmu memory, 0: enable, 1: disable
func (r *RegisterCachemmupowerctrlType) SetCachemmumemforceon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachemmupowerctrlFieldCachemmumemforceonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachemmupowerctrlFieldCachemmumemforceonMask)
	}
}

const (
	RegisterCachemmupowerctrlFieldCachemmumemforcepdShift = 1
	RegisterCachemmupowerctrlFieldCachemmumemforcepdMask  = 0x2
)

// GetCachemmumemforcepd The bit is used to power mmu memory down, 0: follow_rtc_lslp_pd, 1: power down
func (r *RegisterCachemmupowerctrlType) GetCachemmumemforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachemmupowerctrlFieldCachemmumemforcepdMask) != 0
}

// SetCachemmumemforcepd The bit is used to power mmu memory down, 0: follow_rtc_lslp_pd, 1: power down
func (r *RegisterCachemmupowerctrlType) SetCachemmumemforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachemmupowerctrlFieldCachemmumemforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachemmupowerctrlFieldCachemmumemforcepdMask)
	}
}

const (
	RegisterCachemmupowerctrlFieldCachemmumemforcepuShift = 2
	RegisterCachemmupowerctrlFieldCachemmumemforcepuMask  = 0x4
)

// GetCachemmumemforcepu The bit is used to power mmu memory down, 0: follow_rtc_lslp_pd, 1: power up
func (r *RegisterCachemmupowerctrlType) GetCachemmumemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachemmupowerctrlFieldCachemmumemforcepuMask) != 0
}

// SetCachemmumemforcepu The bit is used to power mmu memory down, 0: follow_rtc_lslp_pd, 1: power up
func (r *RegisterCachemmupowerctrlType) SetCachemmumemforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachemmupowerctrlFieldCachemmumemforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachemmupowerctrlFieldCachemmumemforcepuMask)
	}
}

// RegisterCachestateType This description will be updated in the near future.
type RegisterCachestateType uint32

func (r *RegisterCachestateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachestateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachestateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachestateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachestateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachestateFieldIcachestateShift = 0
	RegisterCachestateFieldIcachestateMask  = 0xfff
)

// GetIcachestate The bit is used to indicate whether icache main fsm is in idle state or not. 1: in idle state, 0: not in idle state
func (r *RegisterCachestateType) GetIcachestate() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCachestateFieldIcachestateMask) >> RegisterCachestateFieldIcachestateShift)
}

// RegisterCacheencryptdecryptrecorddisableType This description will be updated in the near future.
type RegisterCacheencryptdecryptrecorddisableType uint32

func (r *RegisterCacheencryptdecryptrecorddisableType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCacheencryptdecryptrecorddisableType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCacheencryptdecryptrecorddisableType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCacheencryptdecryptrecorddisableType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCacheencryptdecryptrecorddisableType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCacheencryptdecryptrecorddisableFieldRecorddisabledbencryptShift = 0
	RegisterCacheencryptdecryptrecorddisableFieldRecorddisabledbencryptMask  = 0x1
)

// GetRecorddisabledbencrypt Reserved.
func (r *RegisterCacheencryptdecryptrecorddisableType) GetRecorddisabledbencrypt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheencryptdecryptrecorddisableFieldRecorddisabledbencryptMask) != 0
}

// SetRecorddisabledbencrypt Reserved.
func (r *RegisterCacheencryptdecryptrecorddisableType) SetRecorddisabledbencrypt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheencryptdecryptrecorddisableFieldRecorddisabledbencryptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheencryptdecryptrecorddisableFieldRecorddisabledbencryptMask)
	}
}

const (
	RegisterCacheencryptdecryptrecorddisableFieldRecorddisableg0cbdecryptShift = 1
	RegisterCacheencryptdecryptrecorddisableFieldRecorddisableg0cbdecryptMask  = 0x2
)

// GetRecorddisableg0cbdecrypt Reserved.
func (r *RegisterCacheencryptdecryptrecorddisableType) GetRecorddisableg0cbdecrypt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheencryptdecryptrecorddisableFieldRecorddisableg0cbdecryptMask) != 0
}

// SetRecorddisableg0cbdecrypt Reserved.
func (r *RegisterCacheencryptdecryptrecorddisableType) SetRecorddisableg0cbdecrypt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheencryptdecryptrecorddisableFieldRecorddisableg0cbdecryptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheencryptdecryptrecorddisableFieldRecorddisableg0cbdecryptMask)
	}
}

// RegisterCacheencryptdecryptclkforceonType This description will be updated in the near future.
type RegisterCacheencryptdecryptclkforceonType uint32

func (r *RegisterCacheencryptdecryptclkforceonType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCacheencryptdecryptclkforceonType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCacheencryptdecryptclkforceonType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCacheencryptdecryptclkforceonType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCacheencryptdecryptclkforceonType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCacheencryptdecryptclkforceonFieldClkforceonmanualcryptShift = 0
	RegisterCacheencryptdecryptclkforceonFieldClkforceonmanualcryptMask  = 0x1
)

// GetClkforceonmanualcrypt The bit is used to close clock gating of manual crypt clock. 1: close gating, 0: open clock gating.
func (r *RegisterCacheencryptdecryptclkforceonType) GetClkforceonmanualcrypt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheencryptdecryptclkforceonFieldClkforceonmanualcryptMask) != 0
}

// SetClkforceonmanualcrypt The bit is used to close clock gating of manual crypt clock. 1: close gating, 0: open clock gating.
func (r *RegisterCacheencryptdecryptclkforceonType) SetClkforceonmanualcrypt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheencryptdecryptclkforceonFieldClkforceonmanualcryptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheencryptdecryptclkforceonFieldClkforceonmanualcryptMask)
	}
}

const (
	RegisterCacheencryptdecryptclkforceonFieldClkforceonautocryptShift = 1
	RegisterCacheencryptdecryptclkforceonFieldClkforceonautocryptMask  = 0x2
)

// GetClkforceonautocrypt The bit is used to close clock gating of automatic crypt clock. 1: close gating, 0: open clock gating.
func (r *RegisterCacheencryptdecryptclkforceonType) GetClkforceonautocrypt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheencryptdecryptclkforceonFieldClkforceonautocryptMask) != 0
}

// SetClkforceonautocrypt The bit is used to close clock gating of automatic crypt clock. 1: close gating, 0: open clock gating.
func (r *RegisterCacheencryptdecryptclkforceonType) SetClkforceonautocrypt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheencryptdecryptclkforceonFieldClkforceonautocryptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheencryptdecryptclkforceonFieldClkforceonautocryptMask)
	}
}

const (
	RegisterCacheencryptdecryptclkforceonFieldClkforceoncryptShift = 2
	RegisterCacheencryptdecryptclkforceonFieldClkforceoncryptMask  = 0x4
)

// GetClkforceoncrypt The bit is used to close clock gating of external memory encrypt and decrypt clock. 1: close gating, 0: open clock gating.
func (r *RegisterCacheencryptdecryptclkforceonType) GetClkforceoncrypt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheencryptdecryptclkforceonFieldClkforceoncryptMask) != 0
}

// SetClkforceoncrypt The bit is used to close clock gating of external memory encrypt and decrypt clock. 1: close gating, 0: open clock gating.
func (r *RegisterCacheencryptdecryptclkforceonType) SetClkforceoncrypt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheencryptdecryptclkforceonFieldClkforceoncryptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheencryptdecryptclkforceonFieldClkforceoncryptMask)
	}
}

// RegisterCachepreloadintctrlType This description will be updated in the near future.
type RegisterCachepreloadintctrlType uint32

func (r *RegisterCachepreloadintctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachepreloadintctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachepreloadintctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachepreloadintctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachepreloadintctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachepreloadintctrlFieldIcachepreloadintstShift = 0
	RegisterCachepreloadintctrlFieldIcachepreloadintstMask  = 0x1
)

// GetIcachepreloadintst The bit is used to indicate the interrupt by icache pre-load done.
func (r *RegisterCachepreloadintctrlType) GetIcachepreloadintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachepreloadintctrlFieldIcachepreloadintstMask) != 0
}

const (
	RegisterCachepreloadintctrlFieldIcachepreloadintenaShift = 1
	RegisterCachepreloadintctrlFieldIcachepreloadintenaMask  = 0x2
)

// GetIcachepreloadintena The bit is used to enable the interrupt by icache pre-load done.
func (r *RegisterCachepreloadintctrlType) GetIcachepreloadintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachepreloadintctrlFieldIcachepreloadintenaMask) != 0
}

// SetIcachepreloadintena The bit is used to enable the interrupt by icache pre-load done.
func (r *RegisterCachepreloadintctrlType) SetIcachepreloadintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachepreloadintctrlFieldIcachepreloadintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachepreloadintctrlFieldIcachepreloadintenaMask)
	}
}

const (
	RegisterCachepreloadintctrlFieldIcachepreloadintclrShift = 2
	RegisterCachepreloadintctrlFieldIcachepreloadintclrMask  = 0x4
)

// SetIcachepreloadintclr The bit is used to clear the interrupt by icache pre-load done.
func (r *RegisterCachepreloadintctrlType) SetIcachepreloadintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachepreloadintctrlFieldIcachepreloadintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachepreloadintctrlFieldIcachepreloadintclrMask)
	}
}

// RegisterCachesyncintctrlType This description will be updated in the near future.
type RegisterCachesyncintctrlType uint32

func (r *RegisterCachesyncintctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachesyncintctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachesyncintctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachesyncintctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachesyncintctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachesyncintctrlFieldIcachesyncintstShift = 0
	RegisterCachesyncintctrlFieldIcachesyncintstMask  = 0x1
)

// GetIcachesyncintst The bit is used to indicate the interrupt by icache sync done.
func (r *RegisterCachesyncintctrlType) GetIcachesyncintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachesyncintctrlFieldIcachesyncintstMask) != 0
}

const (
	RegisterCachesyncintctrlFieldIcachesyncintenaShift = 1
	RegisterCachesyncintctrlFieldIcachesyncintenaMask  = 0x2
)

// GetIcachesyncintena The bit is used to enable the interrupt by icache sync done.
func (r *RegisterCachesyncintctrlType) GetIcachesyncintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachesyncintctrlFieldIcachesyncintenaMask) != 0
}

// SetIcachesyncintena The bit is used to enable the interrupt by icache sync done.
func (r *RegisterCachesyncintctrlType) SetIcachesyncintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachesyncintctrlFieldIcachesyncintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachesyncintctrlFieldIcachesyncintenaMask)
	}
}

const (
	RegisterCachesyncintctrlFieldIcachesyncintclrShift = 2
	RegisterCachesyncintctrlFieldIcachesyncintclrMask  = 0x4
)

// SetIcachesyncintclr The bit is used to clear the interrupt by icache sync done.
func (r *RegisterCachesyncintctrlType) SetIcachesyncintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachesyncintctrlFieldIcachesyncintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachesyncintctrlFieldIcachesyncintclrMask)
	}
}

// RegisterCachemmuownerType This description will be updated in the near future.
type RegisterCachemmuownerType uint32

func (r *RegisterCachemmuownerType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachemmuownerType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachemmuownerType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachemmuownerType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachemmuownerType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachemmuownerFieldCachemmuownerShift = 0
	RegisterCachemmuownerFieldCachemmuownerMask  = 0xf
)

// GetCachemmuowner The bits are used to specify the owner of MMU.bit0/bit2: ibus, bit1/bit3: dbus
func (r *RegisterCachemmuownerType) GetCachemmuowner() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCachemmuownerFieldCachemmuownerMask) >> RegisterCachemmuownerFieldCachemmuownerShift)
}

// SetCachemmuowner The bits are used to specify the owner of MMU.bit0/bit2: ibus, bit1/bit3: dbus
func (r *RegisterCachemmuownerType) SetCachemmuowner(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCachemmuownerFieldCachemmuownerMask)|(uint32(value)<<RegisterCachemmuownerFieldCachemmuownerShift))
}

// RegisterCacheconfmiscType This description will be updated in the near future.
type RegisterCacheconfmiscType uint32

func (r *RegisterCacheconfmiscType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCacheconfmiscType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCacheconfmiscType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCacheconfmiscType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCacheconfmiscType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCacheconfmiscFieldCacheignorepreloadmmuentryfaultShift = 0
	RegisterCacheconfmiscFieldCacheignorepreloadmmuentryfaultMask  = 0x1
)

// GetCacheignorepreloadmmuentryfault The bit is used to disable checking mmu entry fault by preload operation.
func (r *RegisterCacheconfmiscType) GetCacheignorepreloadmmuentryfault() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheconfmiscFieldCacheignorepreloadmmuentryfaultMask) != 0
}

// SetCacheignorepreloadmmuentryfault The bit is used to disable checking mmu entry fault by preload operation.
func (r *RegisterCacheconfmiscType) SetCacheignorepreloadmmuentryfault(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheconfmiscFieldCacheignorepreloadmmuentryfaultMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheconfmiscFieldCacheignorepreloadmmuentryfaultMask)
	}
}

const (
	RegisterCacheconfmiscFieldCacheignoresyncmmuentryfaultShift = 1
	RegisterCacheconfmiscFieldCacheignoresyncmmuentryfaultMask  = 0x2
)

// GetCacheignoresyncmmuentryfault The bit is used to disable checking mmu entry fault by sync operation.
func (r *RegisterCacheconfmiscType) GetCacheignoresyncmmuentryfault() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheconfmiscFieldCacheignoresyncmmuentryfaultMask) != 0
}

// SetCacheignoresyncmmuentryfault The bit is used to disable checking mmu entry fault by sync operation.
func (r *RegisterCacheconfmiscType) SetCacheignoresyncmmuentryfault(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheconfmiscFieldCacheignoresyncmmuentryfaultMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheconfmiscFieldCacheignoresyncmmuentryfaultMask)
	}
}

const (
	RegisterCacheconfmiscFieldCachetraceenaShift = 2
	RegisterCacheconfmiscFieldCachetraceenaMask  = 0x4
)

// GetCachetraceena The bit is used to enable cache trace function.
func (r *RegisterCacheconfmiscType) GetCachetraceena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheconfmiscFieldCachetraceenaMask) != 0
}

// SetCachetraceena The bit is used to enable cache trace function.
func (r *RegisterCacheconfmiscType) SetCachetraceena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheconfmiscFieldCachetraceenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheconfmiscFieldCachetraceenaMask)
	}
}

// RegisterIcachefreezeType This description will be updated in the near future.
type RegisterIcachefreezeType uint32

func (r *RegisterIcachefreezeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcachefreezeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcachefreezeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcachefreezeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcachefreezeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcachefreezeFieldEnaShift = 0
	RegisterIcachefreezeFieldEnaMask  = 0x1
)

// GetEna The bit is used to enable icache freeze mode
func (r *RegisterIcachefreezeType) GetEna() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcachefreezeFieldEnaMask) != 0
}

// SetEna The bit is used to enable icache freeze mode
func (r *RegisterIcachefreezeType) SetEna(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcachefreezeFieldEnaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcachefreezeFieldEnaMask)
	}
}

const (
	RegisterIcachefreezeFieldModeShift = 1
	RegisterIcachefreezeFieldModeMask  = 0x2
)

// GetMode The bit is used to configure freeze mode, 0: assert busy if CPU miss 1: assert hit if CPU miss
func (r *RegisterIcachefreezeType) GetMode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcachefreezeFieldModeMask) != 0
}

// SetMode The bit is used to configure freeze mode, 0: assert busy if CPU miss 1: assert hit if CPU miss
func (r *RegisterIcachefreezeType) SetMode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcachefreezeFieldModeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcachefreezeFieldModeMask)
	}
}

const (
	RegisterIcachefreezeFieldDoneShift = 2
	RegisterIcachefreezeFieldDoneMask  = 0x4
)

// GetDone The bit is used to indicate icache freeze success
func (r *RegisterIcachefreezeType) GetDone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcachefreezeFieldDoneMask) != 0
}

// RegisterIcacheatomicoperateenaType This description will be updated in the near future.
type RegisterIcacheatomicoperateenaType uint32

func (r *RegisterIcacheatomicoperateenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcacheatomicoperateenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcacheatomicoperateenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcacheatomicoperateenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcacheatomicoperateenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcacheatomicoperateenaFieldIcacheatomicoperateenaShift = 0
	RegisterIcacheatomicoperateenaFieldIcacheatomicoperateenaMask  = 0x1
)

// GetIcacheatomicoperateena The bit is used to activate icache atomic operation protection. In this case, sync/lock operation can not interrupt miss-work. This feature does not work during invalidateAll operation.
func (r *RegisterIcacheatomicoperateenaType) GetIcacheatomicoperateena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcacheatomicoperateenaFieldIcacheatomicoperateenaMask) != 0
}

// SetIcacheatomicoperateena The bit is used to activate icache atomic operation protection. In this case, sync/lock operation can not interrupt miss-work. This feature does not work during invalidateAll operation.
func (r *RegisterIcacheatomicoperateenaType) SetIcacheatomicoperateena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcacheatomicoperateenaFieldIcacheatomicoperateenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcacheatomicoperateenaFieldIcacheatomicoperateenaMask)
	}
}

// RegisterCacherequestType This description will be updated in the near future.
type RegisterCacherequestType uint32

func (r *RegisterCacherequestType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCacherequestType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCacherequestType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCacherequestType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCacherequestType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCacherequestFieldBypassShift = 0
	RegisterCacherequestFieldBypassMask  = 0x1
)

// GetBypass The bit is used to disable request recording which could cause performance issue
func (r *RegisterCacherequestType) GetBypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacherequestFieldBypassMask) != 0
}

// SetBypass The bit is used to disable request recording which could cause performance issue
func (r *RegisterCacherequestType) SetBypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacherequestFieldBypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacherequestFieldBypassMask)
	}
}

// RegisterIbuspmstbllockType This description will be updated in the near future.
type RegisterIbuspmstbllockType uint32

func (r *RegisterIbuspmstbllockType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIbuspmstbllockType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIbuspmstbllockType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIbuspmstbllockType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIbuspmstbllockType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIbuspmstbllockFieldIbuspmslockShift = 0
	RegisterIbuspmstbllockFieldIbuspmslockMask  = 0x1
)

// GetIbuspmslock The bit is used to configure the ibus permission control section boundary0
func (r *RegisterIbuspmstbllockType) GetIbuspmslock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIbuspmstbllockFieldIbuspmslockMask) != 0
}

// SetIbuspmslock The bit is used to configure the ibus permission control section boundary0
func (r *RegisterIbuspmstbllockType) SetIbuspmslock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIbuspmstbllockFieldIbuspmslockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIbuspmstbllockFieldIbuspmslockMask)
	}
}

// RegisterIbuspmstblboundary0Type This description will be updated in the near future.
type RegisterIbuspmstblboundary0Type uint32

func (r *RegisterIbuspmstblboundary0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIbuspmstblboundary0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIbuspmstblboundary0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIbuspmstblboundary0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIbuspmstblboundary0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIbuspmstblboundary0FieldIbuspmsboundary0Shift = 0
	RegisterIbuspmstblboundary0FieldIbuspmsboundary0Mask  = 0xfff
)

// GetIbuspmsboundary0 The bit is used to configure the ibus permission control section boundary0
func (r *RegisterIbuspmstblboundary0Type) GetIbuspmsboundary0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIbuspmstblboundary0FieldIbuspmsboundary0Mask) >> RegisterIbuspmstblboundary0FieldIbuspmsboundary0Shift)
}

// SetIbuspmsboundary0 The bit is used to configure the ibus permission control section boundary0
func (r *RegisterIbuspmstblboundary0Type) SetIbuspmsboundary0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIbuspmstblboundary0FieldIbuspmsboundary0Mask)|(uint32(value)<<RegisterIbuspmstblboundary0FieldIbuspmsboundary0Shift))
}

// RegisterIbuspmstblboundary1Type This description will be updated in the near future.
type RegisterIbuspmstblboundary1Type uint32

func (r *RegisterIbuspmstblboundary1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIbuspmstblboundary1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIbuspmstblboundary1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIbuspmstblboundary1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIbuspmstblboundary1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIbuspmstblboundary1FieldIbuspmsboundary1Shift = 0
	RegisterIbuspmstblboundary1FieldIbuspmsboundary1Mask  = 0xfff
)

// GetIbuspmsboundary1 The bit is used to configure the ibus permission control section boundary1
func (r *RegisterIbuspmstblboundary1Type) GetIbuspmsboundary1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIbuspmstblboundary1FieldIbuspmsboundary1Mask) >> RegisterIbuspmstblboundary1FieldIbuspmsboundary1Shift)
}

// SetIbuspmsboundary1 The bit is used to configure the ibus permission control section boundary1
func (r *RegisterIbuspmstblboundary1Type) SetIbuspmsboundary1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIbuspmstblboundary1FieldIbuspmsboundary1Mask)|(uint32(value)<<RegisterIbuspmstblboundary1FieldIbuspmsboundary1Shift))
}

// RegisterIbuspmstblboundary2Type This description will be updated in the near future.
type RegisterIbuspmstblboundary2Type uint32

func (r *RegisterIbuspmstblboundary2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIbuspmstblboundary2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIbuspmstblboundary2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIbuspmstblboundary2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIbuspmstblboundary2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIbuspmstblboundary2FieldIbuspmsboundary2Shift = 0
	RegisterIbuspmstblboundary2FieldIbuspmsboundary2Mask  = 0xfff
)

// GetIbuspmsboundary2 The bit is used to configure the ibus permission control section boundary2
func (r *RegisterIbuspmstblboundary2Type) GetIbuspmsboundary2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIbuspmstblboundary2FieldIbuspmsboundary2Mask) >> RegisterIbuspmstblboundary2FieldIbuspmsboundary2Shift)
}

// SetIbuspmsboundary2 The bit is used to configure the ibus permission control section boundary2
func (r *RegisterIbuspmstblboundary2Type) SetIbuspmsboundary2(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIbuspmstblboundary2FieldIbuspmsboundary2Mask)|(uint32(value)<<RegisterIbuspmstblboundary2FieldIbuspmsboundary2Shift))
}

// RegisterIbuspmstblattrType This description will be updated in the near future.
type RegisterIbuspmstblattrType uint32

func (r *RegisterIbuspmstblattrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIbuspmstblattrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIbuspmstblattrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIbuspmstblattrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIbuspmstblattrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIbuspmstblattrFieldIbuspmssct1attrShift = 0
	RegisterIbuspmstblattrFieldIbuspmssct1attrMask  = 0xf
)

// GetIbuspmssct1attr The bit is used to configure attribute of the ibus permission control section1, bit0: fetch in world0, bit1: load in world0, bit2: fetch in world1, bit3: load in world1
func (r *RegisterIbuspmstblattrType) GetIbuspmssct1attr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIbuspmstblattrFieldIbuspmssct1attrMask) >> RegisterIbuspmstblattrFieldIbuspmssct1attrShift)
}

// SetIbuspmssct1attr The bit is used to configure attribute of the ibus permission control section1, bit0: fetch in world0, bit1: load in world0, bit2: fetch in world1, bit3: load in world1
func (r *RegisterIbuspmstblattrType) SetIbuspmssct1attr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIbuspmstblattrFieldIbuspmssct1attrMask)|(uint32(value)<<RegisterIbuspmstblattrFieldIbuspmssct1attrShift))
}

const (
	RegisterIbuspmstblattrFieldIbuspmssct2attrShift = 4
	RegisterIbuspmstblattrFieldIbuspmssct2attrMask  = 0xf0
)

// GetIbuspmssct2attr The bit is used to configure attribute of the ibus permission control section2, bit0: fetch in world0, bit1: load in world0, bit2: fetch in world1, bit3: load in world1
func (r *RegisterIbuspmstblattrType) GetIbuspmssct2attr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIbuspmstblattrFieldIbuspmssct2attrMask) >> RegisterIbuspmstblattrFieldIbuspmssct2attrShift)
}

// SetIbuspmssct2attr The bit is used to configure attribute of the ibus permission control section2, bit0: fetch in world0, bit1: load in world0, bit2: fetch in world1, bit3: load in world1
func (r *RegisterIbuspmstblattrType) SetIbuspmssct2attr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIbuspmstblattrFieldIbuspmssct2attrMask)|(uint32(value)<<RegisterIbuspmstblattrFieldIbuspmssct2attrShift))
}

// RegisterDbuspmstbllockType This description will be updated in the near future.
type RegisterDbuspmstbllockType uint32

func (r *RegisterDbuspmstbllockType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbuspmstbllockType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbuspmstbllockType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbuspmstbllockType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbuspmstbllockType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbuspmstbllockFieldDbuspmslockShift = 0
	RegisterDbuspmstbllockFieldDbuspmslockMask  = 0x1
)

// GetDbuspmslock The bit is used to configure the ibus permission control section boundary0
func (r *RegisterDbuspmstbllockType) GetDbuspmslock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbuspmstbllockFieldDbuspmslockMask) != 0
}

// SetDbuspmslock The bit is used to configure the ibus permission control section boundary0
func (r *RegisterDbuspmstbllockType) SetDbuspmslock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDbuspmstbllockFieldDbuspmslockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDbuspmstbllockFieldDbuspmslockMask)
	}
}

// RegisterDbuspmstblboundary0Type This description will be updated in the near future.
type RegisterDbuspmstblboundary0Type uint32

func (r *RegisterDbuspmstblboundary0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbuspmstblboundary0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbuspmstblboundary0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbuspmstblboundary0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbuspmstblboundary0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbuspmstblboundary0FieldDbuspmsboundary0Shift = 0
	RegisterDbuspmstblboundary0FieldDbuspmsboundary0Mask  = 0xfff
)

// GetDbuspmsboundary0 The bit is used to configure the dbus permission control section boundary0
func (r *RegisterDbuspmstblboundary0Type) GetDbuspmsboundary0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDbuspmstblboundary0FieldDbuspmsboundary0Mask) >> RegisterDbuspmstblboundary0FieldDbuspmsboundary0Shift)
}

// SetDbuspmsboundary0 The bit is used to configure the dbus permission control section boundary0
func (r *RegisterDbuspmstblboundary0Type) SetDbuspmsboundary0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbuspmstblboundary0FieldDbuspmsboundary0Mask)|(uint32(value)<<RegisterDbuspmstblboundary0FieldDbuspmsboundary0Shift))
}

// RegisterDbuspmstblboundary1Type This description will be updated in the near future.
type RegisterDbuspmstblboundary1Type uint32

func (r *RegisterDbuspmstblboundary1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbuspmstblboundary1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbuspmstblboundary1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbuspmstblboundary1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbuspmstblboundary1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbuspmstblboundary1FieldDbuspmsboundary1Shift = 0
	RegisterDbuspmstblboundary1FieldDbuspmsboundary1Mask  = 0xfff
)

// GetDbuspmsboundary1 The bit is used to configure the dbus permission control section boundary1
func (r *RegisterDbuspmstblboundary1Type) GetDbuspmsboundary1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDbuspmstblboundary1FieldDbuspmsboundary1Mask) >> RegisterDbuspmstblboundary1FieldDbuspmsboundary1Shift)
}

// SetDbuspmsboundary1 The bit is used to configure the dbus permission control section boundary1
func (r *RegisterDbuspmstblboundary1Type) SetDbuspmsboundary1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbuspmstblboundary1FieldDbuspmsboundary1Mask)|(uint32(value)<<RegisterDbuspmstblboundary1FieldDbuspmsboundary1Shift))
}

// RegisterDbuspmstblboundary2Type This description will be updated in the near future.
type RegisterDbuspmstblboundary2Type uint32

func (r *RegisterDbuspmstblboundary2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbuspmstblboundary2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbuspmstblboundary2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbuspmstblboundary2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbuspmstblboundary2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbuspmstblboundary2FieldDbuspmsboundary2Shift = 0
	RegisterDbuspmstblboundary2FieldDbuspmsboundary2Mask  = 0xfff
)

// GetDbuspmsboundary2 The bit is used to configure the dbus permission control section boundary2
func (r *RegisterDbuspmstblboundary2Type) GetDbuspmsboundary2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDbuspmstblboundary2FieldDbuspmsboundary2Mask) >> RegisterDbuspmstblboundary2FieldDbuspmsboundary2Shift)
}

// SetDbuspmsboundary2 The bit is used to configure the dbus permission control section boundary2
func (r *RegisterDbuspmstblboundary2Type) SetDbuspmsboundary2(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbuspmstblboundary2FieldDbuspmsboundary2Mask)|(uint32(value)<<RegisterDbuspmstblboundary2FieldDbuspmsboundary2Shift))
}

// RegisterDbuspmstblattrType This description will be updated in the near future.
type RegisterDbuspmstblattrType uint32

func (r *RegisterDbuspmstblattrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbuspmstblattrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbuspmstblattrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbuspmstblattrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbuspmstblattrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbuspmstblattrFieldDbuspmssct1attrShift = 0
	RegisterDbuspmstblattrFieldDbuspmssct1attrMask  = 0x3
)

// GetDbuspmssct1attr The bit is used to configure attribute of the dbus permission control section1, bit0: load in world0, bit2: load in world1
func (r *RegisterDbuspmstblattrType) GetDbuspmssct1attr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbuspmstblattrFieldDbuspmssct1attrMask) >> RegisterDbuspmstblattrFieldDbuspmssct1attrShift)
}

// SetDbuspmssct1attr The bit is used to configure attribute of the dbus permission control section1, bit0: load in world0, bit2: load in world1
func (r *RegisterDbuspmstblattrType) SetDbuspmssct1attr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbuspmstblattrFieldDbuspmssct1attrMask)|(uint32(value)<<RegisterDbuspmstblattrFieldDbuspmssct1attrShift))
}

const (
	RegisterDbuspmstblattrFieldDbuspmssct2attrShift = 2
	RegisterDbuspmstblattrFieldDbuspmssct2attrMask  = 0xc
)

// GetDbuspmssct2attr The bit is used to configure attribute of the dbus permission control section2, bit0: load in world0, bit2: load in world1
func (r *RegisterDbuspmstblattrType) GetDbuspmssct2attr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbuspmstblattrFieldDbuspmssct2attrMask) >> RegisterDbuspmstblattrFieldDbuspmssct2attrShift)
}

// SetDbuspmssct2attr The bit is used to configure attribute of the dbus permission control section2, bit0: load in world0, bit2: load in world1
func (r *RegisterDbuspmstblattrType) SetDbuspmssct2attr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbuspmstblattrFieldDbuspmssct2attrMask)|(uint32(value)<<RegisterDbuspmstblattrFieldDbuspmssct2attrShift))
}

// RegisterClockgateType This description will be updated in the near future.
type RegisterClockgateType uint32

func (r *RegisterClockgateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClockgateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClockgateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClockgateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClockgateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClockgateFieldClkenShift = 0
	RegisterClockgateFieldClkenMask  = 0x1
)

// GetClken clock gate enable.
func (r *RegisterClockgateType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClockgateFieldClkenMask) != 0
}

// SetClken clock gate enable.
func (r *RegisterClockgateType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClockgateFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClockgateFieldClkenMask)
	}
}

// RegisterRegdateType This description will be updated in the near future.
type RegisterRegdateType uint32

func (r *RegisterRegdateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegdateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegdateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegdateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegdateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegdateFieldDateShift = 0
	RegisterRegdateFieldDateMask  = 0xfffffff
)

// GetDate version information
func (r *RegisterRegdateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegdateFieldDateMask) >> RegisterRegdateFieldDateShift)
}

// SetDate version information
func (r *RegisterRegdateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegdateFieldDateMask)|(uint32(value)<<RegisterRegdateFieldDateShift))
}
