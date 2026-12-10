//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package extmem

import (
	"unsafe"
	"volatile"
)

var (
	Extmem = (*_extmem)(unsafe.Pointer(uintptr(0x600c4000)))
)

type _extmem struct {
	Dcachectrl                       RegisterDcachectrlType
	Dcachectrl1                      RegisterDcachectrl1Type
	Dcachetagpowerctrl               RegisterDcachetagpowerctrlType
	Dcacheprelockctrl                RegisterDcacheprelockctrlType
	Dcacheprelocksct0addr            RegisterDcacheprelocksct0addrType
	Dcacheprelocksct1addr            RegisterDcacheprelocksct1addrType
	Dcacheprelocksctsize             RegisterDcacheprelocksctsizeType
	Dcachelockctrl                   RegisterDcachelockctrlType
	Dcachelockaddr                   RegisterDcachelockaddrType
	Dcachelocksize                   RegisterDcachelocksizeType
	Dcachesyncctrl                   RegisterDcachesyncctrlType
	Dcachesyncaddr                   RegisterDcachesyncaddrType
	Dcachesyncsize                   RegisterDcachesyncsizeType
	Dcacheoccupyctrl                 RegisterDcacheoccupyctrlType
	Dcacheoccupyaddr                 RegisterDcacheoccupyaddrType
	Dcacheoccupysize                 RegisterDcacheoccupysizeType
	Dcachepreloadctrl                RegisterDcachepreloadctrlType
	Dcachepreloadaddr                RegisterDcachepreloadaddrType
	Dcachepreloadsize                RegisterDcachepreloadsizeType
	Dcacheautoloadctrl               RegisterDcacheautoloadctrlType
	Dcacheautoloadsct0addr           RegisterDcacheautoloadsct0addrType
	Dcacheautoloadsct0size           RegisterDcacheautoloadsct0sizeType
	Dcacheautoloadsct1addr           RegisterDcacheautoloadsct1addrType
	Dcacheautoloadsct1size           RegisterDcacheautoloadsct1sizeType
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
	Dbusacsspirammisscnt             RegisterDbusacsspirammisscntType
	Dbusacscnt                       RegisterDbusacscntType
	Cacheilgintena                   RegisterCacheilgintenaType
	Cacheilgintclr                   RegisterCacheilgintclrType
	Cacheilgintst                    RegisterCacheilgintstType
	Core0acscacheintena              RegisterCore0acscacheintenaType
	Core0acscacheintclr              RegisterCore0acscacheintclrType
	Core0acscacheintst               RegisterCore0acscacheintstType
	Core1acscacheintena              RegisterCore1acscacheintenaType
	Core1acscacheintclr              RegisterCore1acscacheintclrType
	Core1acscacheintst               RegisterCore1acscacheintstType
	Core0dbusrejectst                RegisterCore0dbusrejectstType
	Core0dbusrejectvaddr             RegisterCore0dbusrejectvaddrType
	Core0ibusrejectst                RegisterCore0ibusrejectstType
	Core0ibusrejectvaddr             RegisterCore0ibusrejectvaddrType
	Core1dbusrejectst                RegisterCore1dbusrejectstType
	Core1dbusrejectvaddr             RegisterCore1dbusrejectvaddrType
	Core1ibusrejectst                RegisterCore1ibusrejectstType
	Core1ibusrejectvaddr             RegisterCore1ibusrejectvaddrType
	Cachemmufaultcontent             RegisterCachemmufaultcontentType
	Cachemmufaultvaddr               RegisterCachemmufaultvaddrType
	Cachewraparoundctrl              RegisterCachewraparoundctrlType
	Cachemmupowerctrl                RegisterCachemmupowerctrlType
	Cachestate                       RegisterCachestateType
	Cacheencryptdecryptrecorddisable RegisterCacheencryptdecryptrecorddisableType
	Cacheencryptdecryptclkforceon    RegisterCacheencryptdecryptclkforceonType
	Cachebridgearbiterctrl           RegisterCachebridgearbiterctrlType
	Cachepreloadintctrl              RegisterCachepreloadintctrlType
	Cachesyncintctrl                 RegisterCachesyncintctrlType
	Cachemmuowner                    RegisterCachemmuownerType
	Cacheconfmisc                    RegisterCacheconfmiscType
	Dcachefreeze                     RegisterDcachefreezeType
	Icachefreeze                     RegisterIcachefreezeType
	Icacheatomicoperateena           RegisterIcacheatomicoperateenaType
	Dcacheatomicoperateena           RegisterDcacheatomicoperateenaType
	Cacherequest                     RegisterCacherequestType
	Clockgate                        RegisterClockgateType
	_                                [24]byte
	Cachetagobjectctrl               RegisterCachetagobjectctrlType
	Cachetagwayobject                RegisterCachetagwayobjectType
	Cachevaddr                       RegisterCachevaddrType
	Cachetagcontent                  RegisterCachetagcontentType
	_                                [620]byte
	Date                             RegisterDateType
}

// RegisterDcachectrlType ******* Description ***********
type RegisterDcachectrlType uint32

func (r *RegisterDcachectrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcachectrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcachectrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcachectrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcachectrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcachectrlFieldDcacheenableShift = 0
	RegisterDcachectrlFieldDcacheenableMask  = 0x1
)

// GetDcacheenable The bit is used to activate the data cache. 0: disable, 1: enable
func (r *RegisterDcachectrlType) GetDcacheenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcachectrlFieldDcacheenableMask) != 0
}

// SetDcacheenable The bit is used to activate the data cache. 0: disable, 1: enable
func (r *RegisterDcachectrlType) SetDcacheenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcachectrlFieldDcacheenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcachectrlFieldDcacheenableMask)
	}
}

const (
	RegisterDcachectrlFieldDcachesizemodeShift = 2
	RegisterDcachectrlFieldDcachesizemodeMask  = 0x4
)

// GetDcachesizemode The bit is used to configure cache memory size.0: 32KB, 1: 64KB
func (r *RegisterDcachectrlType) GetDcachesizemode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcachectrlFieldDcachesizemodeMask) != 0
}

// SetDcachesizemode The bit is used to configure cache memory size.0: 32KB, 1: 64KB
func (r *RegisterDcachectrlType) SetDcachesizemode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcachectrlFieldDcachesizemodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcachectrlFieldDcachesizemodeMask)
	}
}

const (
	RegisterDcachectrlFieldDcacheblocksizemodeShift = 3
	RegisterDcachectrlFieldDcacheblocksizemodeMask  = 0x18
)

// GetDcacheblocksizemode The bit is used to configure cache block size.0: 16 bytes, 1: 32 bytes,2: 64 bytes
func (r *RegisterDcachectrlType) GetDcacheblocksizemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDcachectrlFieldDcacheblocksizemodeMask) >> RegisterDcachectrlFieldDcacheblocksizemodeShift)
}

// SetDcacheblocksizemode The bit is used to configure cache block size.0: 16 bytes, 1: 32 bytes,2: 64 bytes
func (r *RegisterDcachectrlType) SetDcacheblocksizemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcachectrlFieldDcacheblocksizemodeMask)|(uint32(value)<<RegisterDcachectrlFieldDcacheblocksizemodeShift))
}

// RegisterDcachectrl1Type ******* Description ***********
type RegisterDcachectrl1Type uint32

func (r *RegisterDcachectrl1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcachectrl1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcachectrl1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcachectrl1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcachectrl1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcachectrl1FieldDcacheshutcore0busShift = 0
	RegisterDcachectrl1FieldDcacheshutcore0busMask  = 0x1
)

// GetDcacheshutcore0bus The bit is used to disable core0 dbus, 0: enable, 1: disable
func (r *RegisterDcachectrl1Type) GetDcacheshutcore0bus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcachectrl1FieldDcacheshutcore0busMask) != 0
}

// SetDcacheshutcore0bus The bit is used to disable core0 dbus, 0: enable, 1: disable
func (r *RegisterDcachectrl1Type) SetDcacheshutcore0bus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcachectrl1FieldDcacheshutcore0busMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcachectrl1FieldDcacheshutcore0busMask)
	}
}

const (
	RegisterDcachectrl1FieldDcacheshutcore1busShift = 1
	RegisterDcachectrl1FieldDcacheshutcore1busMask  = 0x2
)

// GetDcacheshutcore1bus The bit is used to disable core1 dbus, 0: enable, 1: disable
func (r *RegisterDcachectrl1Type) GetDcacheshutcore1bus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcachectrl1FieldDcacheshutcore1busMask) != 0
}

// SetDcacheshutcore1bus The bit is used to disable core1 dbus, 0: enable, 1: disable
func (r *RegisterDcachectrl1Type) SetDcacheshutcore1bus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcachectrl1FieldDcacheshutcore1busMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcachectrl1FieldDcacheshutcore1busMask)
	}
}

// RegisterDcachetagpowerctrlType ******* Description ***********
type RegisterDcachetagpowerctrlType uint32

func (r *RegisterDcachetagpowerctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcachetagpowerctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcachetagpowerctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcachetagpowerctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcachetagpowerctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcachetagpowerctrlFieldDcachetagmemforceonShift = 0
	RegisterDcachetagpowerctrlFieldDcachetagmemforceonMask  = 0x1
)

// GetDcachetagmemforceon The bit is used to close clock gating of dcache tag memory. 1: close gating, 0: open clock gating.
func (r *RegisterDcachetagpowerctrlType) GetDcachetagmemforceon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcachetagpowerctrlFieldDcachetagmemforceonMask) != 0
}

// SetDcachetagmemforceon The bit is used to close clock gating of dcache tag memory. 1: close gating, 0: open clock gating.
func (r *RegisterDcachetagpowerctrlType) SetDcachetagmemforceon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcachetagpowerctrlFieldDcachetagmemforceonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcachetagpowerctrlFieldDcachetagmemforceonMask)
	}
}

const (
	RegisterDcachetagpowerctrlFieldDcachetagmemforcepdShift = 1
	RegisterDcachetagpowerctrlFieldDcachetagmemforcepdMask  = 0x2
)

// GetDcachetagmemforcepd The bit is used to power dcache tag memory down, 0: follow rtc_lslp_pd, 1: power down
func (r *RegisterDcachetagpowerctrlType) GetDcachetagmemforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcachetagpowerctrlFieldDcachetagmemforcepdMask) != 0
}

// SetDcachetagmemforcepd The bit is used to power dcache tag memory down, 0: follow rtc_lslp_pd, 1: power down
func (r *RegisterDcachetagpowerctrlType) SetDcachetagmemforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcachetagpowerctrlFieldDcachetagmemforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcachetagpowerctrlFieldDcachetagmemforcepdMask)
	}
}

const (
	RegisterDcachetagpowerctrlFieldDcachetagmemforcepuShift = 2
	RegisterDcachetagpowerctrlFieldDcachetagmemforcepuMask  = 0x4
)

// GetDcachetagmemforcepu The bit is used to power dcache tag memory up, 0: follow rtc_lslp_pd, 1: power up
func (r *RegisterDcachetagpowerctrlType) GetDcachetagmemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcachetagpowerctrlFieldDcachetagmemforcepuMask) != 0
}

// SetDcachetagmemforcepu The bit is used to power dcache tag memory up, 0: follow rtc_lslp_pd, 1: power up
func (r *RegisterDcachetagpowerctrlType) SetDcachetagmemforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcachetagpowerctrlFieldDcachetagmemforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcachetagpowerctrlFieldDcachetagmemforcepuMask)
	}
}

// RegisterDcacheprelockctrlType ******* Description ***********
type RegisterDcacheprelockctrlType uint32

func (r *RegisterDcacheprelockctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcacheprelockctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcacheprelockctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcacheprelockctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcacheprelockctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcacheprelockctrlFieldDcacheprelocksct0enShift = 0
	RegisterDcacheprelockctrlFieldDcacheprelocksct0enMask  = 0x1
)

// GetDcacheprelocksct0en The bit is used to enable the first section of prelock function.
func (r *RegisterDcacheprelockctrlType) GetDcacheprelocksct0en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcacheprelockctrlFieldDcacheprelocksct0enMask) != 0
}

// SetDcacheprelocksct0en The bit is used to enable the first section of prelock function.
func (r *RegisterDcacheprelockctrlType) SetDcacheprelocksct0en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcacheprelockctrlFieldDcacheprelocksct0enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcacheprelockctrlFieldDcacheprelocksct0enMask)
	}
}

const (
	RegisterDcacheprelockctrlFieldDcacheprelocksct1enShift = 1
	RegisterDcacheprelockctrlFieldDcacheprelocksct1enMask  = 0x2
)

// GetDcacheprelocksct1en The bit is used to enable the second section of prelock function.
func (r *RegisterDcacheprelockctrlType) GetDcacheprelocksct1en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcacheprelockctrlFieldDcacheprelocksct1enMask) != 0
}

// SetDcacheprelocksct1en The bit is used to enable the second section of prelock function.
func (r *RegisterDcacheprelockctrlType) SetDcacheprelocksct1en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcacheprelockctrlFieldDcacheprelocksct1enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcacheprelockctrlFieldDcacheprelocksct1enMask)
	}
}

// RegisterDcacheprelocksct0addrType ******* Description ***********
type RegisterDcacheprelocksct0addrType uint32

func (r *RegisterDcacheprelocksct0addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcacheprelocksct0addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcacheprelocksct0addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcacheprelocksct0addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcacheprelocksct0addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcacheprelocksct0addrFieldDcacheprelocksct0addrShift = 0
	RegisterDcacheprelocksct0addrFieldDcacheprelocksct0addrMask  = 0xffffffff
)

// GetDcacheprelocksct0addr The bits are used to configure the first start virtual address of data prelock, which is combined with DCACHE_PRELOCK_SCT0_SIZE_REG
func (r *RegisterDcacheprelocksct0addrType) GetDcacheprelocksct0addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDcacheprelocksct0addrFieldDcacheprelocksct0addrMask) >> RegisterDcacheprelocksct0addrFieldDcacheprelocksct0addrShift)
}

// SetDcacheprelocksct0addr The bits are used to configure the first start virtual address of data prelock, which is combined with DCACHE_PRELOCK_SCT0_SIZE_REG
func (r *RegisterDcacheprelocksct0addrType) SetDcacheprelocksct0addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcacheprelocksct0addrFieldDcacheprelocksct0addrMask)|(uint32(value)<<RegisterDcacheprelocksct0addrFieldDcacheprelocksct0addrShift))
}

// RegisterDcacheprelocksct1addrType ******* Description ***********
type RegisterDcacheprelocksct1addrType uint32

func (r *RegisterDcacheprelocksct1addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcacheprelocksct1addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcacheprelocksct1addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcacheprelocksct1addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcacheprelocksct1addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcacheprelocksct1addrFieldDcacheprelocksct1addrShift = 0
	RegisterDcacheprelocksct1addrFieldDcacheprelocksct1addrMask  = 0xffffffff
)

// GetDcacheprelocksct1addr The bits are used to configure the second start virtual address of data prelock, which is combined with DCACHE_PRELOCK_SCT1_SIZE_REG
func (r *RegisterDcacheprelocksct1addrType) GetDcacheprelocksct1addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDcacheprelocksct1addrFieldDcacheprelocksct1addrMask) >> RegisterDcacheprelocksct1addrFieldDcacheprelocksct1addrShift)
}

// SetDcacheprelocksct1addr The bits are used to configure the second start virtual address of data prelock, which is combined with DCACHE_PRELOCK_SCT1_SIZE_REG
func (r *RegisterDcacheprelocksct1addrType) SetDcacheprelocksct1addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcacheprelocksct1addrFieldDcacheprelocksct1addrMask)|(uint32(value)<<RegisterDcacheprelocksct1addrFieldDcacheprelocksct1addrShift))
}

// RegisterDcacheprelocksctsizeType ******* Description ***********
type RegisterDcacheprelocksctsizeType uint32

func (r *RegisterDcacheprelocksctsizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcacheprelocksctsizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcacheprelocksctsizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcacheprelocksctsizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcacheprelocksctsizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcacheprelocksctsizeFieldDcacheprelocksct1sizeShift = 0
	RegisterDcacheprelocksctsizeFieldDcacheprelocksct1sizeMask  = 0xffff
)

// GetDcacheprelocksct1size The bits are used to configure the second length of data locking, which is combined with DCACHE_PRELOCK_SCT1_ADDR_REG
func (r *RegisterDcacheprelocksctsizeType) GetDcacheprelocksct1size() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDcacheprelocksctsizeFieldDcacheprelocksct1sizeMask) >> RegisterDcacheprelocksctsizeFieldDcacheprelocksct1sizeShift)
}

// SetDcacheprelocksct1size The bits are used to configure the second length of data locking, which is combined with DCACHE_PRELOCK_SCT1_ADDR_REG
func (r *RegisterDcacheprelocksctsizeType) SetDcacheprelocksct1size(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcacheprelocksctsizeFieldDcacheprelocksct1sizeMask)|(uint32(value)<<RegisterDcacheprelocksctsizeFieldDcacheprelocksct1sizeShift))
}

const (
	RegisterDcacheprelocksctsizeFieldDcacheprelocksct0sizeShift = 16
	RegisterDcacheprelocksctsizeFieldDcacheprelocksct0sizeMask  = 0xffff0000
)

// GetDcacheprelocksct0size The bits are used to configure the first length of data locking, which is combined with DCACHE_PRELOCK_SCT0_ADDR_REG
func (r *RegisterDcacheprelocksctsizeType) GetDcacheprelocksct0size() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDcacheprelocksctsizeFieldDcacheprelocksct0sizeMask) >> RegisterDcacheprelocksctsizeFieldDcacheprelocksct0sizeShift)
}

// SetDcacheprelocksct0size The bits are used to configure the first length of data locking, which is combined with DCACHE_PRELOCK_SCT0_ADDR_REG
func (r *RegisterDcacheprelocksctsizeType) SetDcacheprelocksct0size(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcacheprelocksctsizeFieldDcacheprelocksct0sizeMask)|(uint32(value)<<RegisterDcacheprelocksctsizeFieldDcacheprelocksct0sizeShift))
}

// RegisterDcachelockctrlType ******* Description ***********
type RegisterDcachelockctrlType uint32

func (r *RegisterDcachelockctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcachelockctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcachelockctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcachelockctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcachelockctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcachelockctrlFieldDcachelockenaShift = 0
	RegisterDcachelockctrlFieldDcachelockenaMask  = 0x1
)

// GetDcachelockena The bit is used to enable lock operation. It will be cleared by hardware after lock operation done.
func (r *RegisterDcachelockctrlType) GetDcachelockena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcachelockctrlFieldDcachelockenaMask) != 0
}

// SetDcachelockena The bit is used to enable lock operation. It will be cleared by hardware after lock operation done.
func (r *RegisterDcachelockctrlType) SetDcachelockena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcachelockctrlFieldDcachelockenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcachelockctrlFieldDcachelockenaMask)
	}
}

const (
	RegisterDcachelockctrlFieldDcacheunlockenaShift = 1
	RegisterDcachelockctrlFieldDcacheunlockenaMask  = 0x2
)

// GetDcacheunlockena The bit is used to enable unlock operation. It will be cleared by hardware after unlock operation done.
func (r *RegisterDcachelockctrlType) GetDcacheunlockena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcachelockctrlFieldDcacheunlockenaMask) != 0
}

// SetDcacheunlockena The bit is used to enable unlock operation. It will be cleared by hardware after unlock operation done.
func (r *RegisterDcachelockctrlType) SetDcacheunlockena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcachelockctrlFieldDcacheunlockenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcachelockctrlFieldDcacheunlockenaMask)
	}
}

const (
	RegisterDcachelockctrlFieldDcachelockdoneShift = 2
	RegisterDcachelockctrlFieldDcachelockdoneMask  = 0x4
)

// GetDcachelockdone The bit is used to indicate unlock/lock operation is finished.
func (r *RegisterDcachelockctrlType) GetDcachelockdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcachelockctrlFieldDcachelockdoneMask) != 0
}

// RegisterDcachelockaddrType ******* Description ***********
type RegisterDcachelockaddrType uint32

func (r *RegisterDcachelockaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcachelockaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcachelockaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcachelockaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcachelockaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcachelockaddrFieldDcachelockaddrShift = 0
	RegisterDcachelockaddrFieldDcachelockaddrMask  = 0xffffffff
)

// GetDcachelockaddr The bits are used to configure the start virtual address for lock operations. It should be combined with DCACHE_LOCK_SIZE_REG.
func (r *RegisterDcachelockaddrType) GetDcachelockaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDcachelockaddrFieldDcachelockaddrMask) >> RegisterDcachelockaddrFieldDcachelockaddrShift)
}

// SetDcachelockaddr The bits are used to configure the start virtual address for lock operations. It should be combined with DCACHE_LOCK_SIZE_REG.
func (r *RegisterDcachelockaddrType) SetDcachelockaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcachelockaddrFieldDcachelockaddrMask)|(uint32(value)<<RegisterDcachelockaddrFieldDcachelockaddrShift))
}

// RegisterDcachelocksizeType ******* Description ***********
type RegisterDcachelocksizeType uint32

func (r *RegisterDcachelocksizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcachelocksizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcachelocksizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcachelocksizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcachelocksizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcachelocksizeFieldDcachelocksizeShift = 0
	RegisterDcachelocksizeFieldDcachelocksizeMask  = 0xffff
)

// GetDcachelocksize The bits are used to configure the length for lock operations. The bits are the counts of cache block. It should be combined with DCACHE_LOCK_ADDR_REG.
func (r *RegisterDcachelocksizeType) GetDcachelocksize() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDcachelocksizeFieldDcachelocksizeMask) >> RegisterDcachelocksizeFieldDcachelocksizeShift)
}

// SetDcachelocksize The bits are used to configure the length for lock operations. The bits are the counts of cache block. It should be combined with DCACHE_LOCK_ADDR_REG.
func (r *RegisterDcachelocksizeType) SetDcachelocksize(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcachelocksizeFieldDcachelocksizeMask)|(uint32(value)<<RegisterDcachelocksizeFieldDcachelocksizeShift))
}

// RegisterDcachesyncctrlType ******* Description ***********
type RegisterDcachesyncctrlType uint32

func (r *RegisterDcachesyncctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcachesyncctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcachesyncctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcachesyncctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcachesyncctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcachesyncctrlFieldDcacheinvalidateenaShift = 0
	RegisterDcachesyncctrlFieldDcacheinvalidateenaMask  = 0x1
)

// GetDcacheinvalidateena The bit is used to enable invalidate operation. It will be cleared by hardware after invalidate operation done.
func (r *RegisterDcachesyncctrlType) GetDcacheinvalidateena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcachesyncctrlFieldDcacheinvalidateenaMask) != 0
}

// SetDcacheinvalidateena The bit is used to enable invalidate operation. It will be cleared by hardware after invalidate operation done.
func (r *RegisterDcachesyncctrlType) SetDcacheinvalidateena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcachesyncctrlFieldDcacheinvalidateenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcachesyncctrlFieldDcacheinvalidateenaMask)
	}
}

const (
	RegisterDcachesyncctrlFieldDcachewritebackenaShift = 1
	RegisterDcachesyncctrlFieldDcachewritebackenaMask  = 0x2
)

// GetDcachewritebackena The bit is used to enable writeback operation. It will be cleared by hardware after writeback operation done.
func (r *RegisterDcachesyncctrlType) GetDcachewritebackena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcachesyncctrlFieldDcachewritebackenaMask) != 0
}

// SetDcachewritebackena The bit is used to enable writeback operation. It will be cleared by hardware after writeback operation done.
func (r *RegisterDcachesyncctrlType) SetDcachewritebackena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcachesyncctrlFieldDcachewritebackenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcachesyncctrlFieldDcachewritebackenaMask)
	}
}

const (
	RegisterDcachesyncctrlFieldDcachecleanenaShift = 2
	RegisterDcachesyncctrlFieldDcachecleanenaMask  = 0x4
)

// GetDcachecleanena The bit is used to enable clean operation. It will be cleared by hardware after clean operation done.
func (r *RegisterDcachesyncctrlType) GetDcachecleanena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcachesyncctrlFieldDcachecleanenaMask) != 0
}

// SetDcachecleanena The bit is used to enable clean operation. It will be cleared by hardware after clean operation done.
func (r *RegisterDcachesyncctrlType) SetDcachecleanena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcachesyncctrlFieldDcachecleanenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcachesyncctrlFieldDcachecleanenaMask)
	}
}

const (
	RegisterDcachesyncctrlFieldDcachesyncdoneShift = 3
	RegisterDcachesyncctrlFieldDcachesyncdoneMask  = 0x8
)

// GetDcachesyncdone The bit is used to indicate clean/writeback/invalidate operation is finished.
func (r *RegisterDcachesyncctrlType) GetDcachesyncdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcachesyncctrlFieldDcachesyncdoneMask) != 0
}

// RegisterDcachesyncaddrType ******* Description ***********
type RegisterDcachesyncaddrType uint32

func (r *RegisterDcachesyncaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcachesyncaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcachesyncaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcachesyncaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcachesyncaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcachesyncaddrFieldDcachesyncaddrShift = 0
	RegisterDcachesyncaddrFieldDcachesyncaddrMask  = 0xffffffff
)

// GetDcachesyncaddr The bits are used to configure the start virtual address for clean operations. It should be combined with DCACHE_SYNC_SIZE_REG.
func (r *RegisterDcachesyncaddrType) GetDcachesyncaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDcachesyncaddrFieldDcachesyncaddrMask) >> RegisterDcachesyncaddrFieldDcachesyncaddrShift)
}

// SetDcachesyncaddr The bits are used to configure the start virtual address for clean operations. It should be combined with DCACHE_SYNC_SIZE_REG.
func (r *RegisterDcachesyncaddrType) SetDcachesyncaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcachesyncaddrFieldDcachesyncaddrMask)|(uint32(value)<<RegisterDcachesyncaddrFieldDcachesyncaddrShift))
}

// RegisterDcachesyncsizeType ******* Description ***********
type RegisterDcachesyncsizeType uint32

func (r *RegisterDcachesyncsizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcachesyncsizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcachesyncsizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcachesyncsizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcachesyncsizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcachesyncsizeFieldDcachesyncsizeShift = 0
	RegisterDcachesyncsizeFieldDcachesyncsizeMask  = 0x7fffff
)

// GetDcachesyncsize The bits are used to configure the length for sync operations. The bits are the counts of cache block. It should be combined with DCACHE_SYNC_ADDR_REG.
func (r *RegisterDcachesyncsizeType) GetDcachesyncsize() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDcachesyncsizeFieldDcachesyncsizeMask) >> RegisterDcachesyncsizeFieldDcachesyncsizeShift)
}

// SetDcachesyncsize The bits are used to configure the length for sync operations. The bits are the counts of cache block. It should be combined with DCACHE_SYNC_ADDR_REG.
func (r *RegisterDcachesyncsizeType) SetDcachesyncsize(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcachesyncsizeFieldDcachesyncsizeMask)|(uint32(value)<<RegisterDcachesyncsizeFieldDcachesyncsizeShift))
}

// RegisterDcacheoccupyctrlType ******* Description ***********
type RegisterDcacheoccupyctrlType uint32

func (r *RegisterDcacheoccupyctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcacheoccupyctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcacheoccupyctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcacheoccupyctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcacheoccupyctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcacheoccupyctrlFieldDcacheoccupyenaShift = 0
	RegisterDcacheoccupyctrlFieldDcacheoccupyenaMask  = 0x1
)

// GetDcacheoccupyena The bit is used to enable occupy operation. It will be cleared by hardware after issuing Auot-Invalidate Operation.
func (r *RegisterDcacheoccupyctrlType) GetDcacheoccupyena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcacheoccupyctrlFieldDcacheoccupyenaMask) != 0
}

// SetDcacheoccupyena The bit is used to enable occupy operation. It will be cleared by hardware after issuing Auot-Invalidate Operation.
func (r *RegisterDcacheoccupyctrlType) SetDcacheoccupyena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcacheoccupyctrlFieldDcacheoccupyenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcacheoccupyctrlFieldDcacheoccupyenaMask)
	}
}

const (
	RegisterDcacheoccupyctrlFieldDcacheoccupydoneShift = 1
	RegisterDcacheoccupyctrlFieldDcacheoccupydoneMask  = 0x2
)

// GetDcacheoccupydone The bit is used to indicate occupy operation is finished.
func (r *RegisterDcacheoccupyctrlType) GetDcacheoccupydone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcacheoccupyctrlFieldDcacheoccupydoneMask) != 0
}

// RegisterDcacheoccupyaddrType ******* Description ***********
type RegisterDcacheoccupyaddrType uint32

func (r *RegisterDcacheoccupyaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcacheoccupyaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcacheoccupyaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcacheoccupyaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcacheoccupyaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcacheoccupyaddrFieldDcacheoccupyaddrShift = 0
	RegisterDcacheoccupyaddrFieldDcacheoccupyaddrMask  = 0xffffffff
)

// GetDcacheoccupyaddr The bits are used to configure the start virtual address for occupy operation. It should be combined with DCACHE_OCCUPY_SIZE_REG.
func (r *RegisterDcacheoccupyaddrType) GetDcacheoccupyaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDcacheoccupyaddrFieldDcacheoccupyaddrMask) >> RegisterDcacheoccupyaddrFieldDcacheoccupyaddrShift)
}

// SetDcacheoccupyaddr The bits are used to configure the start virtual address for occupy operation. It should be combined with DCACHE_OCCUPY_SIZE_REG.
func (r *RegisterDcacheoccupyaddrType) SetDcacheoccupyaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcacheoccupyaddrFieldDcacheoccupyaddrMask)|(uint32(value)<<RegisterDcacheoccupyaddrFieldDcacheoccupyaddrShift))
}

// RegisterDcacheoccupysizeType ******* Description ***********
type RegisterDcacheoccupysizeType uint32

func (r *RegisterDcacheoccupysizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcacheoccupysizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcacheoccupysizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcacheoccupysizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcacheoccupysizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcacheoccupysizeFieldDcacheoccupysizeShift = 0
	RegisterDcacheoccupysizeFieldDcacheoccupysizeMask  = 0xffff
)

// GetDcacheoccupysize The bits are used to configure the length for occupy operation. The bits are the counts of cache block. It should be combined with DCACHE_OCCUPY_ADDR_REG.
func (r *RegisterDcacheoccupysizeType) GetDcacheoccupysize() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDcacheoccupysizeFieldDcacheoccupysizeMask) >> RegisterDcacheoccupysizeFieldDcacheoccupysizeShift)
}

// SetDcacheoccupysize The bits are used to configure the length for occupy operation. The bits are the counts of cache block. It should be combined with DCACHE_OCCUPY_ADDR_REG.
func (r *RegisterDcacheoccupysizeType) SetDcacheoccupysize(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcacheoccupysizeFieldDcacheoccupysizeMask)|(uint32(value)<<RegisterDcacheoccupysizeFieldDcacheoccupysizeShift))
}

// RegisterDcachepreloadctrlType ******* Description ***********
type RegisterDcachepreloadctrlType uint32

func (r *RegisterDcachepreloadctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcachepreloadctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcachepreloadctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcachepreloadctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcachepreloadctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcachepreloadctrlFieldDcachepreloadenaShift = 0
	RegisterDcachepreloadctrlFieldDcachepreloadenaMask  = 0x1
)

// GetDcachepreloadena The bit is used to enable preload operation. It will be cleared by hardware after preload operation done.
func (r *RegisterDcachepreloadctrlType) GetDcachepreloadena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcachepreloadctrlFieldDcachepreloadenaMask) != 0
}

// SetDcachepreloadena The bit is used to enable preload operation. It will be cleared by hardware after preload operation done.
func (r *RegisterDcachepreloadctrlType) SetDcachepreloadena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcachepreloadctrlFieldDcachepreloadenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcachepreloadctrlFieldDcachepreloadenaMask)
	}
}

const (
	RegisterDcachepreloadctrlFieldDcachepreloaddoneShift = 1
	RegisterDcachepreloadctrlFieldDcachepreloaddoneMask  = 0x2
)

// GetDcachepreloaddone The bit is used to indicate preload operation is finished.
func (r *RegisterDcachepreloadctrlType) GetDcachepreloaddone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcachepreloadctrlFieldDcachepreloaddoneMask) != 0
}

const (
	RegisterDcachepreloadctrlFieldDcachepreloadorderShift = 2
	RegisterDcachepreloadctrlFieldDcachepreloadorderMask  = 0x4
)

// GetDcachepreloadorder The bit is used to configure the direction of preload operation. 1: descending, 0: ascending.
func (r *RegisterDcachepreloadctrlType) GetDcachepreloadorder() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcachepreloadctrlFieldDcachepreloadorderMask) != 0
}

// SetDcachepreloadorder The bit is used to configure the direction of preload operation. 1: descending, 0: ascending.
func (r *RegisterDcachepreloadctrlType) SetDcachepreloadorder(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcachepreloadctrlFieldDcachepreloadorderMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcachepreloadctrlFieldDcachepreloadorderMask)
	}
}

// RegisterDcachepreloadaddrType ******* Description ***********
type RegisterDcachepreloadaddrType uint32

func (r *RegisterDcachepreloadaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcachepreloadaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcachepreloadaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcachepreloadaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcachepreloadaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcachepreloadaddrFieldDcachepreloadaddrShift = 0
	RegisterDcachepreloadaddrFieldDcachepreloadaddrMask  = 0xffffffff
)

// GetDcachepreloadaddr The bits are used to configure the start virtual address for preload operation. It should be combined with DCACHE_PRELOAD_SIZE_REG.
func (r *RegisterDcachepreloadaddrType) GetDcachepreloadaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDcachepreloadaddrFieldDcachepreloadaddrMask) >> RegisterDcachepreloadaddrFieldDcachepreloadaddrShift)
}

// SetDcachepreloadaddr The bits are used to configure the start virtual address for preload operation. It should be combined with DCACHE_PRELOAD_SIZE_REG.
func (r *RegisterDcachepreloadaddrType) SetDcachepreloadaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcachepreloadaddrFieldDcachepreloadaddrMask)|(uint32(value)<<RegisterDcachepreloadaddrFieldDcachepreloadaddrShift))
}

// RegisterDcachepreloadsizeType ******* Description ***********
type RegisterDcachepreloadsizeType uint32

func (r *RegisterDcachepreloadsizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcachepreloadsizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcachepreloadsizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcachepreloadsizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcachepreloadsizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcachepreloadsizeFieldDcachepreloadsizeShift = 0
	RegisterDcachepreloadsizeFieldDcachepreloadsizeMask  = 0xffff
)

// GetDcachepreloadsize The bits are used to configure the length for preload operation. The bits are the counts of cache block. It should be combined with DCACHE_PRELOAD_ADDR_REG..
func (r *RegisterDcachepreloadsizeType) GetDcachepreloadsize() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDcachepreloadsizeFieldDcachepreloadsizeMask) >> RegisterDcachepreloadsizeFieldDcachepreloadsizeShift)
}

// SetDcachepreloadsize The bits are used to configure the length for preload operation. The bits are the counts of cache block. It should be combined with DCACHE_PRELOAD_ADDR_REG..
func (r *RegisterDcachepreloadsizeType) SetDcachepreloadsize(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcachepreloadsizeFieldDcachepreloadsizeMask)|(uint32(value)<<RegisterDcachepreloadsizeFieldDcachepreloadsizeShift))
}

// RegisterDcacheautoloadctrlType ******* Description ***********
type RegisterDcacheautoloadctrlType uint32

func (r *RegisterDcacheautoloadctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcacheautoloadctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcacheautoloadctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcacheautoloadctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcacheautoloadctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcacheautoloadctrlFieldDcacheautoloadsct0enaShift = 0
	RegisterDcacheautoloadctrlFieldDcacheautoloadsct0enaMask  = 0x1
)

// GetDcacheautoloadsct0ena The bits are used to enable the first section for autoload operation.
func (r *RegisterDcacheautoloadctrlType) GetDcacheautoloadsct0ena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcacheautoloadctrlFieldDcacheautoloadsct0enaMask) != 0
}

// SetDcacheautoloadsct0ena The bits are used to enable the first section for autoload operation.
func (r *RegisterDcacheautoloadctrlType) SetDcacheautoloadsct0ena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcacheautoloadctrlFieldDcacheautoloadsct0enaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcacheautoloadctrlFieldDcacheautoloadsct0enaMask)
	}
}

const (
	RegisterDcacheautoloadctrlFieldDcacheautoloadsct1enaShift = 1
	RegisterDcacheautoloadctrlFieldDcacheautoloadsct1enaMask  = 0x2
)

// GetDcacheautoloadsct1ena The bits are used to enable the second section for autoload operation.
func (r *RegisterDcacheautoloadctrlType) GetDcacheautoloadsct1ena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcacheautoloadctrlFieldDcacheautoloadsct1enaMask) != 0
}

// SetDcacheautoloadsct1ena The bits are used to enable the second section for autoload operation.
func (r *RegisterDcacheautoloadctrlType) SetDcacheautoloadsct1ena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcacheautoloadctrlFieldDcacheautoloadsct1enaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcacheautoloadctrlFieldDcacheautoloadsct1enaMask)
	}
}

const (
	RegisterDcacheautoloadctrlFieldDcacheautoloadenaShift = 2
	RegisterDcacheautoloadctrlFieldDcacheautoloadenaMask  = 0x4
)

// GetDcacheautoloadena The bit is used to enable and disable autoload operation. It is combined with dcache_autoload_done. 1: enable, 0: disable.
func (r *RegisterDcacheautoloadctrlType) GetDcacheautoloadena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcacheautoloadctrlFieldDcacheautoloadenaMask) != 0
}

// SetDcacheautoloadena The bit is used to enable and disable autoload operation. It is combined with dcache_autoload_done. 1: enable, 0: disable.
func (r *RegisterDcacheautoloadctrlType) SetDcacheautoloadena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcacheautoloadctrlFieldDcacheautoloadenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcacheautoloadctrlFieldDcacheautoloadenaMask)
	}
}

const (
	RegisterDcacheautoloadctrlFieldDcacheautoloaddoneShift = 3
	RegisterDcacheautoloadctrlFieldDcacheautoloaddoneMask  = 0x8
)

// GetDcacheautoloaddone The bit is used to indicate autoload operation is finished.
func (r *RegisterDcacheautoloadctrlType) GetDcacheautoloaddone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcacheautoloadctrlFieldDcacheautoloaddoneMask) != 0
}

const (
	RegisterDcacheautoloadctrlFieldDcacheautoloadorderShift = 4
	RegisterDcacheautoloadctrlFieldDcacheautoloadorderMask  = 0x10
)

// GetDcacheautoloadorder The bits are used to configure the direction of autoload. 1: descending, 0: ascending.
func (r *RegisterDcacheautoloadctrlType) GetDcacheautoloadorder() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcacheautoloadctrlFieldDcacheautoloadorderMask) != 0
}

// SetDcacheautoloadorder The bits are used to configure the direction of autoload. 1: descending, 0: ascending.
func (r *RegisterDcacheautoloadctrlType) SetDcacheautoloadorder(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcacheautoloadctrlFieldDcacheautoloadorderMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcacheautoloadctrlFieldDcacheautoloadorderMask)
	}
}

const (
	RegisterDcacheautoloadctrlFieldDcacheautoloadrqstShift = 5
	RegisterDcacheautoloadctrlFieldDcacheautoloadrqstMask  = 0x60
)

// GetDcacheautoloadrqst The bits are used to configure trigger conditions for autoload. 0/3: cache miss, 1: cache hit, 2: both cache miss and hit.
func (r *RegisterDcacheautoloadctrlType) GetDcacheautoloadrqst() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDcacheautoloadctrlFieldDcacheautoloadrqstMask) >> RegisterDcacheautoloadctrlFieldDcacheautoloadrqstShift)
}

// SetDcacheautoloadrqst The bits are used to configure trigger conditions for autoload. 0/3: cache miss, 1: cache hit, 2: both cache miss and hit.
func (r *RegisterDcacheautoloadctrlType) SetDcacheautoloadrqst(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcacheautoloadctrlFieldDcacheautoloadrqstMask)|(uint32(value)<<RegisterDcacheautoloadctrlFieldDcacheautoloadrqstShift))
}

const (
	RegisterDcacheautoloadctrlFieldDcacheautoloadsizeShift = 7
	RegisterDcacheautoloadctrlFieldDcacheautoloadsizeMask  = 0x180
)

// GetDcacheautoloadsize The bits are used to configure the numbers of the cache block for the issuing autoload operation.
func (r *RegisterDcacheautoloadctrlType) GetDcacheautoloadsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDcacheautoloadctrlFieldDcacheautoloadsizeMask) >> RegisterDcacheautoloadctrlFieldDcacheautoloadsizeShift)
}

// SetDcacheautoloadsize The bits are used to configure the numbers of the cache block for the issuing autoload operation.
func (r *RegisterDcacheautoloadctrlType) SetDcacheautoloadsize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcacheautoloadctrlFieldDcacheautoloadsizeMask)|(uint32(value)<<RegisterDcacheautoloadctrlFieldDcacheautoloadsizeShift))
}

const (
	RegisterDcacheautoloadctrlFieldDcacheautoloadbufferclearShift = 9
	RegisterDcacheautoloadctrlFieldDcacheautoloadbufferclearMask  = 0x200
)

// GetDcacheautoloadbufferclear The bit is used to clear autoload buffer in dcache.
func (r *RegisterDcacheautoloadctrlType) GetDcacheautoloadbufferclear() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcacheautoloadctrlFieldDcacheautoloadbufferclearMask) != 0
}

// SetDcacheautoloadbufferclear The bit is used to clear autoload buffer in dcache.
func (r *RegisterDcacheautoloadctrlType) SetDcacheautoloadbufferclear(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcacheautoloadctrlFieldDcacheautoloadbufferclearMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcacheautoloadctrlFieldDcacheautoloadbufferclearMask)
	}
}

// RegisterDcacheautoloadsct0addrType ******* Description ***********
type RegisterDcacheautoloadsct0addrType uint32

func (r *RegisterDcacheautoloadsct0addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcacheautoloadsct0addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcacheautoloadsct0addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcacheautoloadsct0addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcacheautoloadsct0addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcacheautoloadsct0addrFieldDcacheautoloadsct0addrShift = 0
	RegisterDcacheautoloadsct0addrFieldDcacheautoloadsct0addrMask  = 0xffffffff
)

// GetDcacheautoloadsct0addr The bits are used to configure the start virtual address of the first section for autoload operation. It should be combined with dcache_autoload_sct0_ena.
func (r *RegisterDcacheautoloadsct0addrType) GetDcacheautoloadsct0addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDcacheautoloadsct0addrFieldDcacheautoloadsct0addrMask) >> RegisterDcacheautoloadsct0addrFieldDcacheautoloadsct0addrShift)
}

// SetDcacheautoloadsct0addr The bits are used to configure the start virtual address of the first section for autoload operation. It should be combined with dcache_autoload_sct0_ena.
func (r *RegisterDcacheautoloadsct0addrType) SetDcacheautoloadsct0addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcacheautoloadsct0addrFieldDcacheautoloadsct0addrMask)|(uint32(value)<<RegisterDcacheautoloadsct0addrFieldDcacheautoloadsct0addrShift))
}

// RegisterDcacheautoloadsct0sizeType ******* Description ***********
type RegisterDcacheautoloadsct0sizeType uint32

func (r *RegisterDcacheautoloadsct0sizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcacheautoloadsct0sizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcacheautoloadsct0sizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcacheautoloadsct0sizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcacheautoloadsct0sizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcacheautoloadsct0sizeFieldDcacheautoloadsct0sizeShift = 0
	RegisterDcacheautoloadsct0sizeFieldDcacheautoloadsct0sizeMask  = 0x7ffffff
)

// GetDcacheautoloadsct0size The bits are used to configure the length of the first section for autoload operation. It should be combined with dcache_autoload_sct0_ena.
func (r *RegisterDcacheautoloadsct0sizeType) GetDcacheautoloadsct0size() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDcacheautoloadsct0sizeFieldDcacheautoloadsct0sizeMask) >> RegisterDcacheautoloadsct0sizeFieldDcacheautoloadsct0sizeShift)
}

// SetDcacheautoloadsct0size The bits are used to configure the length of the first section for autoload operation. It should be combined with dcache_autoload_sct0_ena.
func (r *RegisterDcacheautoloadsct0sizeType) SetDcacheautoloadsct0size(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcacheautoloadsct0sizeFieldDcacheautoloadsct0sizeMask)|(uint32(value)<<RegisterDcacheautoloadsct0sizeFieldDcacheautoloadsct0sizeShift))
}

// RegisterDcacheautoloadsct1addrType ******* Description ***********
type RegisterDcacheautoloadsct1addrType uint32

func (r *RegisterDcacheautoloadsct1addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcacheautoloadsct1addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcacheautoloadsct1addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcacheautoloadsct1addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcacheautoloadsct1addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcacheautoloadsct1addrFieldDcacheautoloadsct1addrShift = 0
	RegisterDcacheautoloadsct1addrFieldDcacheautoloadsct1addrMask  = 0xffffffff
)

// GetDcacheautoloadsct1addr The bits are used to configure the start virtual address of the second section for autoload operation. It should be combined with dcache_autoload_sct1_ena.
func (r *RegisterDcacheautoloadsct1addrType) GetDcacheautoloadsct1addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDcacheautoloadsct1addrFieldDcacheautoloadsct1addrMask) >> RegisterDcacheautoloadsct1addrFieldDcacheautoloadsct1addrShift)
}

// SetDcacheautoloadsct1addr The bits are used to configure the start virtual address of the second section for autoload operation. It should be combined with dcache_autoload_sct1_ena.
func (r *RegisterDcacheautoloadsct1addrType) SetDcacheautoloadsct1addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcacheautoloadsct1addrFieldDcacheautoloadsct1addrMask)|(uint32(value)<<RegisterDcacheautoloadsct1addrFieldDcacheautoloadsct1addrShift))
}

// RegisterDcacheautoloadsct1sizeType ******* Description ***********
type RegisterDcacheautoloadsct1sizeType uint32

func (r *RegisterDcacheautoloadsct1sizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcacheautoloadsct1sizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcacheautoloadsct1sizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcacheautoloadsct1sizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcacheautoloadsct1sizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcacheautoloadsct1sizeFieldDcacheautoloadsct1sizeShift = 0
	RegisterDcacheautoloadsct1sizeFieldDcacheautoloadsct1sizeMask  = 0x7ffffff
)

// GetDcacheautoloadsct1size The bits are used to configure the length of the second section for autoload operation. It should be combined with dcache_autoload_sct1_ena.
func (r *RegisterDcacheautoloadsct1sizeType) GetDcacheautoloadsct1size() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDcacheautoloadsct1sizeFieldDcacheautoloadsct1sizeMask) >> RegisterDcacheautoloadsct1sizeFieldDcacheautoloadsct1sizeShift)
}

// SetDcacheautoloadsct1size The bits are used to configure the length of the second section for autoload operation. It should be combined with dcache_autoload_sct1_ena.
func (r *RegisterDcacheautoloadsct1sizeType) SetDcacheautoloadsct1size(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcacheautoloadsct1sizeFieldDcacheautoloadsct1sizeMask)|(uint32(value)<<RegisterDcacheautoloadsct1sizeFieldDcacheautoloadsct1sizeShift))
}

// RegisterIcachectrlType ******* Description ***********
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

const (
	RegisterIcachectrlFieldIcachewaymodeShift = 1
	RegisterIcachectrlFieldIcachewaymodeMask  = 0x2
)

// GetIcachewaymode The bit is used to configure cache way mode.0: 4-way, 1: 8-way
func (r *RegisterIcachectrlType) GetIcachewaymode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcachectrlFieldIcachewaymodeMask) != 0
}

// SetIcachewaymode The bit is used to configure cache way mode.0: 4-way, 1: 8-way
func (r *RegisterIcachectrlType) SetIcachewaymode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcachectrlFieldIcachewaymodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcachectrlFieldIcachewaymodeMask)
	}
}

const (
	RegisterIcachectrlFieldIcachesizemodeShift = 2
	RegisterIcachectrlFieldIcachesizemodeMask  = 0x4
)

// GetIcachesizemode The bit is used to configure cache memory size.0: 16KB, 1: 32KB
func (r *RegisterIcachectrlType) GetIcachesizemode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcachectrlFieldIcachesizemodeMask) != 0
}

// SetIcachesizemode The bit is used to configure cache memory size.0: 16KB, 1: 32KB
func (r *RegisterIcachectrlType) SetIcachesizemode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcachectrlFieldIcachesizemodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcachectrlFieldIcachesizemodeMask)
	}
}

const (
	RegisterIcachectrlFieldIcacheblocksizemodeShift = 3
	RegisterIcachectrlFieldIcacheblocksizemodeMask  = 0x8
)

// GetIcacheblocksizemode The bit is used to configure cache block size.0: 16 bytes, 1: 32 bytes
func (r *RegisterIcachectrlType) GetIcacheblocksizemode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcachectrlFieldIcacheblocksizemodeMask) != 0
}

// SetIcacheblocksizemode The bit is used to configure cache block size.0: 16 bytes, 1: 32 bytes
func (r *RegisterIcachectrlType) SetIcacheblocksizemode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcachectrlFieldIcacheblocksizemodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcachectrlFieldIcacheblocksizemodeMask)
	}
}

// RegisterIcachectrl1Type ******* Description ***********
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
	RegisterIcachectrl1FieldIcacheshutcore0busShift = 0
	RegisterIcachectrl1FieldIcacheshutcore0busMask  = 0x1
)

// GetIcacheshutcore0bus The bit is used to disable core0 ibus, 0: enable, 1: disable
func (r *RegisterIcachectrl1Type) GetIcacheshutcore0bus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcachectrl1FieldIcacheshutcore0busMask) != 0
}

// SetIcacheshutcore0bus The bit is used to disable core0 ibus, 0: enable, 1: disable
func (r *RegisterIcachectrl1Type) SetIcacheshutcore0bus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcachectrl1FieldIcacheshutcore0busMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcachectrl1FieldIcacheshutcore0busMask)
	}
}

const (
	RegisterIcachectrl1FieldIcacheshutcore1busShift = 1
	RegisterIcachectrl1FieldIcacheshutcore1busMask  = 0x2
)

// GetIcacheshutcore1bus The bit is used to disable core1 ibus, 0: enable, 1: disable
func (r *RegisterIcachectrl1Type) GetIcacheshutcore1bus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcachectrl1FieldIcacheshutcore1busMask) != 0
}

// SetIcacheshutcore1bus The bit is used to disable core1 ibus, 0: enable, 1: disable
func (r *RegisterIcachectrl1Type) SetIcacheshutcore1bus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcachectrl1FieldIcacheshutcore1busMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcachectrl1FieldIcacheshutcore1busMask)
	}
}

// RegisterIcachetagpowerctrlType ******* Description ***********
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

// RegisterIcacheprelockctrlType ******* Description ***********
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

// RegisterIcacheprelocksct0addrType ******* Description ***********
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

// RegisterIcacheprelocksct1addrType ******* Description ***********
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

// RegisterIcacheprelocksctsizeType ******* Description ***********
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

// RegisterIcachelockctrlType ******* Description ***********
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

// RegisterIcachelockaddrType ******* Description ***********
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

// RegisterIcachelocksizeType ******* Description ***********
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

// RegisterIcachesyncctrlType ******* Description ***********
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

// RegisterIcachesyncaddrType ******* Description ***********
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

// RegisterIcachesyncsizeType ******* Description ***********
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

// RegisterIcachepreloadctrlType ******* Description ***********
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

// RegisterIcachepreloadaddrType ******* Description ***********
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

// RegisterIcachepreloadsizeType ******* Description ***********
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

// RegisterIcacheautoloadctrlType ******* Description ***********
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

const (
	RegisterIcacheautoloadctrlFieldIcacheautoloadsizeShift = 7
	RegisterIcacheautoloadctrlFieldIcacheautoloadsizeMask  = 0x180
)

// GetIcacheautoloadsize The bits are used to configure the numbers of the cache block for the issuing autoload operation.
func (r *RegisterIcacheautoloadctrlType) GetIcacheautoloadsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIcacheautoloadctrlFieldIcacheautoloadsizeMask) >> RegisterIcacheautoloadctrlFieldIcacheautoloadsizeShift)
}

// SetIcacheautoloadsize The bits are used to configure the numbers of the cache block for the issuing autoload operation.
func (r *RegisterIcacheautoloadctrlType) SetIcacheautoloadsize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcacheautoloadctrlFieldIcacheautoloadsizeMask)|(uint32(value)<<RegisterIcacheautoloadctrlFieldIcacheautoloadsizeShift))
}

const (
	RegisterIcacheautoloadctrlFieldIcacheautoloadbufferclearShift = 9
	RegisterIcacheautoloadctrlFieldIcacheautoloadbufferclearMask  = 0x200
)

// GetIcacheautoloadbufferclear The bit is used to clear autoload buffer in icache.
func (r *RegisterIcacheautoloadctrlType) GetIcacheautoloadbufferclear() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcacheautoloadctrlFieldIcacheautoloadbufferclearMask) != 0
}

// SetIcacheautoloadbufferclear The bit is used to clear autoload buffer in icache.
func (r *RegisterIcacheautoloadctrlType) SetIcacheautoloadbufferclear(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcacheautoloadctrlFieldIcacheautoloadbufferclearMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcacheautoloadctrlFieldIcacheautoloadbufferclearMask)
	}
}

// RegisterIcacheautoloadsct0addrType ******* Description ***********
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

// RegisterIcacheautoloadsct0sizeType ******* Description ***********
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

// RegisterIcacheautoloadsct1addrType ******* Description ***********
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

// RegisterIcacheautoloadsct1sizeType ******* Description ***********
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

// RegisterIbustoflashstartvaddrType ******* Description ***********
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

// RegisterIbustoflashendvaddrType ******* Description ***********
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

// RegisterDbustoflashstartvaddrType ******* Description ***********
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

// RegisterDbustoflashendvaddrType ******* Description ***********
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

// RegisterCacheacscntclrType ******* Description ***********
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
	RegisterCacheacscntclrFieldDcacheacscntclrShift = 0
	RegisterCacheacscntclrFieldDcacheacscntclrMask  = 0x1
)

// SetDcacheacscntclr The bit is used to clear dcache counter.
func (r *RegisterCacheacscntclrType) SetDcacheacscntclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheacscntclrFieldDcacheacscntclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheacscntclrFieldDcacheacscntclrMask)
	}
}

const (
	RegisterCacheacscntclrFieldIcacheacscntclrShift = 1
	RegisterCacheacscntclrFieldIcacheacscntclrMask  = 0x2
)

// SetIcacheacscntclr The bit is used to clear icache counter.
func (r *RegisterCacheacscntclrType) SetIcacheacscntclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheacscntclrFieldIcacheacscntclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheacscntclrFieldIcacheacscntclrMask)
	}
}

// RegisterIbusacsmisscntType ******* Description ***********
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

// GetIbusacsmisscnt The bits are used to count the number of the cache miss caused by ibus access flash/spiram.
func (r *RegisterIbusacsmisscntType) GetIbusacsmisscnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIbusacsmisscntFieldIbusacsmisscntMask) >> RegisterIbusacsmisscntFieldIbusacsmisscntShift)
}

// RegisterIbusacscntType ******* Description ***********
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

// GetIbusacscnt The bits are used to count the number of ibus access flash/spiram through icache.
func (r *RegisterIbusacscntType) GetIbusacscnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIbusacscntFieldIbusacscntMask) >> RegisterIbusacscntFieldIbusacscntShift)
}

// RegisterDbusacsflashmisscntType ******* Description ***********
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

// RegisterDbusacsspirammisscntType ******* Description ***********
type RegisterDbusacsspirammisscntType uint32

func (r *RegisterDbusacsspirammisscntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbusacsspirammisscntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbusacsspirammisscntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbusacsspirammisscntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbusacsspirammisscntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbusacsspirammisscntFieldDbusacsspirammisscntShift = 0
	RegisterDbusacsspirammisscntFieldDbusacsspirammisscntMask  = 0xffffffff
)

// GetDbusacsspirammisscnt The bits are used to count the number of the cache miss caused by dbus access spiram.
func (r *RegisterDbusacsspirammisscntType) GetDbusacsspirammisscnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDbusacsspirammisscntFieldDbusacsspirammisscntMask) >> RegisterDbusacsspirammisscntFieldDbusacsspirammisscntShift)
}

// RegisterDbusacscntType ******* Description ***********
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

// GetDbusacscnt The bits are used to count the number of dbus access flash/spiram through dcache.
func (r *RegisterDbusacscntType) GetDbusacscnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDbusacscntFieldDbusacscntMask) >> RegisterDbusacscntFieldDbusacscntShift)
}

// RegisterCacheilgintenaType ******* Description ***********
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
	RegisterCacheilgintenaFieldDcachesyncopfaultintenaShift = 2
	RegisterCacheilgintenaFieldDcachesyncopfaultintenaMask  = 0x4
)

// GetDcachesyncopfaultintena The bit is used to enable interrupt by sync configurations fault.
func (r *RegisterCacheilgintenaType) GetDcachesyncopfaultintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheilgintenaFieldDcachesyncopfaultintenaMask) != 0
}

// SetDcachesyncopfaultintena The bit is used to enable interrupt by sync configurations fault.
func (r *RegisterCacheilgintenaType) SetDcachesyncopfaultintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheilgintenaFieldDcachesyncopfaultintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheilgintenaFieldDcachesyncopfaultintenaMask)
	}
}

const (
	RegisterCacheilgintenaFieldDcachepreloadopfaultintenaShift = 3
	RegisterCacheilgintenaFieldDcachepreloadopfaultintenaMask  = 0x8
)

// GetDcachepreloadopfaultintena The bit is used to enable interrupt by preload configurations fault.
func (r *RegisterCacheilgintenaType) GetDcachepreloadopfaultintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheilgintenaFieldDcachepreloadopfaultintenaMask) != 0
}

// SetDcachepreloadopfaultintena The bit is used to enable interrupt by preload configurations fault.
func (r *RegisterCacheilgintenaType) SetDcachepreloadopfaultintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheilgintenaFieldDcachepreloadopfaultintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheilgintenaFieldDcachepreloadopfaultintenaMask)
	}
}

const (
	RegisterCacheilgintenaFieldDcachewriteflashintenaShift = 4
	RegisterCacheilgintenaFieldDcachewriteflashintenaMask  = 0x10
)

// GetDcachewriteflashintena The bit is used to enable interrupt by dcache trying to write flash.
func (r *RegisterCacheilgintenaType) GetDcachewriteflashintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheilgintenaFieldDcachewriteflashintenaMask) != 0
}

// SetDcachewriteflashintena The bit is used to enable interrupt by dcache trying to write flash.
func (r *RegisterCacheilgintenaType) SetDcachewriteflashintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheilgintenaFieldDcachewriteflashintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheilgintenaFieldDcachewriteflashintenaMask)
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
	RegisterCacheilgintenaFieldDcacheoccupyexcintenaShift = 6
	RegisterCacheilgintenaFieldDcacheoccupyexcintenaMask  = 0x40
)

// GetDcacheoccupyexcintena The bit is used to enable interrupt by dcache trying to replace a line whose blocks all have been occupied by occupy-mode.
func (r *RegisterCacheilgintenaType) GetDcacheoccupyexcintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheilgintenaFieldDcacheoccupyexcintenaMask) != 0
}

// SetDcacheoccupyexcintena The bit is used to enable interrupt by dcache trying to replace a line whose blocks all have been occupied by occupy-mode.
func (r *RegisterCacheilgintenaType) SetDcacheoccupyexcintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheilgintenaFieldDcacheoccupyexcintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheilgintenaFieldDcacheoccupyexcintenaMask)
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

// RegisterCacheilgintclrType ******* Description ***********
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
	RegisterCacheilgintclrFieldDcachesyncopfaultintclrShift = 2
	RegisterCacheilgintclrFieldDcachesyncopfaultintclrMask  = 0x4
)

// SetDcachesyncopfaultintclr The bit is used to clear interrupt by sync configurations fault.
func (r *RegisterCacheilgintclrType) SetDcachesyncopfaultintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheilgintclrFieldDcachesyncopfaultintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheilgintclrFieldDcachesyncopfaultintclrMask)
	}
}

const (
	RegisterCacheilgintclrFieldDcachepreloadopfaultintclrShift = 3
	RegisterCacheilgintclrFieldDcachepreloadopfaultintclrMask  = 0x8
)

// SetDcachepreloadopfaultintclr The bit is used to clear interrupt by preload configurations fault.
func (r *RegisterCacheilgintclrType) SetDcachepreloadopfaultintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheilgintclrFieldDcachepreloadopfaultintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheilgintclrFieldDcachepreloadopfaultintclrMask)
	}
}

const (
	RegisterCacheilgintclrFieldDcachewriteflashintclrShift = 4
	RegisterCacheilgintclrFieldDcachewriteflashintclrMask  = 0x10
)

// SetDcachewriteflashintclr The bit is used to clear interrupt by dcache trying to write flash.
func (r *RegisterCacheilgintclrType) SetDcachewriteflashintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheilgintclrFieldDcachewriteflashintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheilgintclrFieldDcachewriteflashintclrMask)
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
	RegisterCacheilgintclrFieldDcacheoccupyexcintclrShift = 6
	RegisterCacheilgintclrFieldDcacheoccupyexcintclrMask  = 0x40
)

// SetDcacheoccupyexcintclr The bit is used to clear interrupt by dcache trying to replace a line whose blocks all have been occupied by occupy-mode.
func (r *RegisterCacheilgintclrType) SetDcacheoccupyexcintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheilgintclrFieldDcacheoccupyexcintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheilgintclrFieldDcacheoccupyexcintclrMask)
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

// RegisterCacheilgintstType ******* Description ***********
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
	RegisterCacheilgintstFieldDcachesyncopfaultstShift = 2
	RegisterCacheilgintstFieldDcachesyncopfaultstMask  = 0x4
)

// GetDcachesyncopfaultst The bit is used to indicate interrupt by sync configurations fault.
func (r *RegisterCacheilgintstType) GetDcachesyncopfaultst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheilgintstFieldDcachesyncopfaultstMask) != 0
}

const (
	RegisterCacheilgintstFieldDcachepreloadopfaultstShift = 3
	RegisterCacheilgintstFieldDcachepreloadopfaultstMask  = 0x8
)

// GetDcachepreloadopfaultst The bit is used to indicate interrupt by preload configurations fault.
func (r *RegisterCacheilgintstType) GetDcachepreloadopfaultst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheilgintstFieldDcachepreloadopfaultstMask) != 0
}

const (
	RegisterCacheilgintstFieldDcachewriteflashstShift = 4
	RegisterCacheilgintstFieldDcachewriteflashstMask  = 0x10
)

// GetDcachewriteflashst The bit is used to indicate interrupt by dcache trying to write flash.
func (r *RegisterCacheilgintstType) GetDcachewriteflashst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheilgintstFieldDcachewriteflashstMask) != 0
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
	RegisterCacheilgintstFieldDcacheoccupyexcstShift = 6
	RegisterCacheilgintstFieldDcacheoccupyexcstMask  = 0x40
)

// GetDcacheoccupyexcst The bit is used to indicate interrupt by dcache trying to replace a line whose blocks all have been occupied by occupy-mode.
func (r *RegisterCacheilgintstType) GetDcacheoccupyexcst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheilgintstFieldDcacheoccupyexcstMask) != 0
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

const (
	RegisterCacheilgintstFieldDbusacsspirammisscntovfstShift = 11
	RegisterCacheilgintstFieldDbusacsspirammisscntovfstMask  = 0x800
)

// GetDbusacsspirammisscntovfst The bit is used to indicate interrupt by dbus access spiram miss counter overflow.
func (r *RegisterCacheilgintstType) GetDbusacsspirammisscntovfst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheilgintstFieldDbusacsspirammisscntovfstMask) != 0
}

// RegisterCore0acscacheintenaType ******* Description ***********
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
	RegisterCore0acscacheintenaFieldCore0dbusacsmskdcintenaShift = 3
	RegisterCore0acscacheintenaFieldCore0dbusacsmskdcintenaMask  = 0x8
)

// GetCore0dbusacsmskdcintena The bit is used to enable interrupt by cpu access dcache while the corresponding dbus is disabled which include speculative access.
func (r *RegisterCore0acscacheintenaType) GetCore0dbusacsmskdcintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0acscacheintenaFieldCore0dbusacsmskdcintenaMask) != 0
}

// SetCore0dbusacsmskdcintena The bit is used to enable interrupt by cpu access dcache while the corresponding dbus is disabled which include speculative access.
func (r *RegisterCore0acscacheintenaType) SetCore0dbusacsmskdcintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0acscacheintenaFieldCore0dbusacsmskdcintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0acscacheintenaFieldCore0dbusacsmskdcintenaMask)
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

// RegisterCore0acscacheintclrType ******* Description ***********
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
	RegisterCore0acscacheintclrFieldCore0dbusacsmskdcintclrShift = 3
	RegisterCore0acscacheintclrFieldCore0dbusacsmskdcintclrMask  = 0x8
)

// SetCore0dbusacsmskdcintclr The bit is used to clear interrupt by cpu access dcache while the corresponding dbus is disabled or dcache is disabled which include speculative access.
func (r *RegisterCore0acscacheintclrType) SetCore0dbusacsmskdcintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0acscacheintclrFieldCore0dbusacsmskdcintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0acscacheintclrFieldCore0dbusacsmskdcintclrMask)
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

// RegisterCore0acscacheintstType ******* Description ***********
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
	RegisterCore0acscacheintstFieldCore0dbusacsmskdcachestShift = 3
	RegisterCore0acscacheintstFieldCore0dbusacsmskdcachestMask  = 0x8
)

// GetCore0dbusacsmskdcachest The bit is used to indicate interrupt by cpu access dcache while the core0_dbus is disabled or dcache is disabled which include speculative access.
func (r *RegisterCore0acscacheintstType) GetCore0dbusacsmskdcachest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0acscacheintstFieldCore0dbusacsmskdcachestMask) != 0
}

const (
	RegisterCore0acscacheintstFieldCore0dbusrejectstShift = 4
	RegisterCore0acscacheintstFieldCore0dbusrejectstMask  = 0x10
)

// GetCore0dbusrejectst The bit is used to indicate interrupt by authentication fail.
func (r *RegisterCore0acscacheintstType) GetCore0dbusrejectst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0acscacheintstFieldCore0dbusrejectstMask) != 0
}

// RegisterCore1acscacheintenaType ******* Description ***********
type RegisterCore1acscacheintenaType uint32

func (r *RegisterCore1acscacheintenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1acscacheintenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1acscacheintenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1acscacheintenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1acscacheintenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1acscacheintenaFieldCore1ibusacsmskicintenaShift = 0
	RegisterCore1acscacheintenaFieldCore1ibusacsmskicintenaMask  = 0x1
)

// GetCore1ibusacsmskicintena The bit is used to enable interrupt by cpu access icache while the corresponding ibus is disabled which include speculative access.
func (r *RegisterCore1acscacheintenaType) GetCore1ibusacsmskicintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1acscacheintenaFieldCore1ibusacsmskicintenaMask) != 0
}

// SetCore1ibusacsmskicintena The bit is used to enable interrupt by cpu access icache while the corresponding ibus is disabled which include speculative access.
func (r *RegisterCore1acscacheintenaType) SetCore1ibusacsmskicintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1acscacheintenaFieldCore1ibusacsmskicintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1acscacheintenaFieldCore1ibusacsmskicintenaMask)
	}
}

const (
	RegisterCore1acscacheintenaFieldCore1ibuswricintenaShift = 1
	RegisterCore1acscacheintenaFieldCore1ibuswricintenaMask  = 0x2
)

// GetCore1ibuswricintena The bit is used to enable interrupt by ibus trying to write icache
func (r *RegisterCore1acscacheintenaType) GetCore1ibuswricintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1acscacheintenaFieldCore1ibuswricintenaMask) != 0
}

// SetCore1ibuswricintena The bit is used to enable interrupt by ibus trying to write icache
func (r *RegisterCore1acscacheintenaType) SetCore1ibuswricintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1acscacheintenaFieldCore1ibuswricintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1acscacheintenaFieldCore1ibuswricintenaMask)
	}
}

const (
	RegisterCore1acscacheintenaFieldCore1ibusrejectintenaShift = 2
	RegisterCore1acscacheintenaFieldCore1ibusrejectintenaMask  = 0x4
)

// GetCore1ibusrejectintena The bit is used to enable interrupt by authentication fail.
func (r *RegisterCore1acscacheintenaType) GetCore1ibusrejectintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1acscacheintenaFieldCore1ibusrejectintenaMask) != 0
}

// SetCore1ibusrejectintena The bit is used to enable interrupt by authentication fail.
func (r *RegisterCore1acscacheintenaType) SetCore1ibusrejectintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1acscacheintenaFieldCore1ibusrejectintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1acscacheintenaFieldCore1ibusrejectintenaMask)
	}
}

const (
	RegisterCore1acscacheintenaFieldCore1dbusacsmskdcintenaShift = 3
	RegisterCore1acscacheintenaFieldCore1dbusacsmskdcintenaMask  = 0x8
)

// GetCore1dbusacsmskdcintena The bit is used to enable interrupt by cpu access dcache while the corresponding dbus is disabled which include speculative access.
func (r *RegisterCore1acscacheintenaType) GetCore1dbusacsmskdcintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1acscacheintenaFieldCore1dbusacsmskdcintenaMask) != 0
}

// SetCore1dbusacsmskdcintena The bit is used to enable interrupt by cpu access dcache while the corresponding dbus is disabled which include speculative access.
func (r *RegisterCore1acscacheintenaType) SetCore1dbusacsmskdcintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1acscacheintenaFieldCore1dbusacsmskdcintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1acscacheintenaFieldCore1dbusacsmskdcintenaMask)
	}
}

const (
	RegisterCore1acscacheintenaFieldCore1dbusrejectintenaShift = 4
	RegisterCore1acscacheintenaFieldCore1dbusrejectintenaMask  = 0x10
)

// GetCore1dbusrejectintena The bit is used to enable interrupt by authentication fail.
func (r *RegisterCore1acscacheintenaType) GetCore1dbusrejectintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1acscacheintenaFieldCore1dbusrejectintenaMask) != 0
}

// SetCore1dbusrejectintena The bit is used to enable interrupt by authentication fail.
func (r *RegisterCore1acscacheintenaType) SetCore1dbusrejectintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1acscacheintenaFieldCore1dbusrejectintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1acscacheintenaFieldCore1dbusrejectintenaMask)
	}
}

// RegisterCore1acscacheintclrType ******* Description ***********
type RegisterCore1acscacheintclrType uint32

func (r *RegisterCore1acscacheintclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1acscacheintclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1acscacheintclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1acscacheintclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1acscacheintclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1acscacheintclrFieldCore1ibusacsmskicintclrShift = 0
	RegisterCore1acscacheintclrFieldCore1ibusacsmskicintclrMask  = 0x1
)

// SetCore1ibusacsmskicintclr The bit is used to clear interrupt by cpu access icache while the corresponding ibus is disabled or icache is disabled which include speculative access.
func (r *RegisterCore1acscacheintclrType) SetCore1ibusacsmskicintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1acscacheintclrFieldCore1ibusacsmskicintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1acscacheintclrFieldCore1ibusacsmskicintclrMask)
	}
}

const (
	RegisterCore1acscacheintclrFieldCore1ibuswricintclrShift = 1
	RegisterCore1acscacheintclrFieldCore1ibuswricintclrMask  = 0x2
)

// SetCore1ibuswricintclr The bit is used to clear interrupt by ibus trying to write icache
func (r *RegisterCore1acscacheintclrType) SetCore1ibuswricintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1acscacheintclrFieldCore1ibuswricintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1acscacheintclrFieldCore1ibuswricintclrMask)
	}
}

const (
	RegisterCore1acscacheintclrFieldCore1ibusrejectintclrShift = 2
	RegisterCore1acscacheintclrFieldCore1ibusrejectintclrMask  = 0x4
)

// SetCore1ibusrejectintclr The bit is used to clear interrupt by authentication fail.
func (r *RegisterCore1acscacheintclrType) SetCore1ibusrejectintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1acscacheintclrFieldCore1ibusrejectintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1acscacheintclrFieldCore1ibusrejectintclrMask)
	}
}

const (
	RegisterCore1acscacheintclrFieldCore1dbusacsmskdcintclrShift = 3
	RegisterCore1acscacheintclrFieldCore1dbusacsmskdcintclrMask  = 0x8
)

// SetCore1dbusacsmskdcintclr The bit is used to clear interrupt by cpu access dcache while the corresponding dbus is disabled or dcache is disabled which include speculative access.
func (r *RegisterCore1acscacheintclrType) SetCore1dbusacsmskdcintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1acscacheintclrFieldCore1dbusacsmskdcintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1acscacheintclrFieldCore1dbusacsmskdcintclrMask)
	}
}

const (
	RegisterCore1acscacheintclrFieldCore1dbusrejectintclrShift = 4
	RegisterCore1acscacheintclrFieldCore1dbusrejectintclrMask  = 0x10
)

// SetCore1dbusrejectintclr The bit is used to clear interrupt by authentication fail.
func (r *RegisterCore1acscacheintclrType) SetCore1dbusrejectintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1acscacheintclrFieldCore1dbusrejectintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1acscacheintclrFieldCore1dbusrejectintclrMask)
	}
}

// RegisterCore1acscacheintstType ******* Description ***********
type RegisterCore1acscacheintstType uint32

func (r *RegisterCore1acscacheintstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1acscacheintstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1acscacheintstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1acscacheintstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1acscacheintstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1acscacheintstFieldCore1ibusacsmskicachestShift = 0
	RegisterCore1acscacheintstFieldCore1ibusacsmskicachestMask  = 0x1
)

// GetCore1ibusacsmskicachest The bit is used to indicate interrupt by cpu access icache while the core1_ibus is disabled or icache is disabled which include speculative access.
func (r *RegisterCore1acscacheintstType) GetCore1ibusacsmskicachest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1acscacheintstFieldCore1ibusacsmskicachestMask) != 0
}

const (
	RegisterCore1acscacheintstFieldCore1ibuswricachestShift = 1
	RegisterCore1acscacheintstFieldCore1ibuswricachestMask  = 0x2
)

// GetCore1ibuswricachest The bit is used to indicate interrupt by ibus trying to write icache
func (r *RegisterCore1acscacheintstType) GetCore1ibuswricachest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1acscacheintstFieldCore1ibuswricachestMask) != 0
}

const (
	RegisterCore1acscacheintstFieldCore1ibusrejectstShift = 2
	RegisterCore1acscacheintstFieldCore1ibusrejectstMask  = 0x4
)

// GetCore1ibusrejectst The bit is used to indicate interrupt by authentication fail.
func (r *RegisterCore1acscacheintstType) GetCore1ibusrejectst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1acscacheintstFieldCore1ibusrejectstMask) != 0
}

const (
	RegisterCore1acscacheintstFieldCore1dbusacsmskdcachestShift = 3
	RegisterCore1acscacheintstFieldCore1dbusacsmskdcachestMask  = 0x8
)

// GetCore1dbusacsmskdcachest The bit is used to indicate interrupt by cpu access dcache while the core1_dbus is disabled or dcache is disabled which include speculative access.
func (r *RegisterCore1acscacheintstType) GetCore1dbusacsmskdcachest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1acscacheintstFieldCore1dbusacsmskdcachestMask) != 0
}

const (
	RegisterCore1acscacheintstFieldCore1dbusrejectstShift = 4
	RegisterCore1acscacheintstFieldCore1dbusrejectstMask  = 0x10
)

// GetCore1dbusrejectst The bit is used to indicate interrupt by authentication fail.
func (r *RegisterCore1acscacheintstType) GetCore1dbusrejectst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1acscacheintstFieldCore1dbusrejectstMask) != 0
}

// RegisterCore0dbusrejectstType ******* Description ***********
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
	RegisterCore0dbusrejectstFieldCore0dbustagattrShift = 0
	RegisterCore0dbusrejectstFieldCore0dbustagattrMask  = 0x7
)

// GetCore0dbustagattr The bits are used to indicate the attribute of data from external memory when authentication fail. 0: invalidate, 1: execute-able, 2: read-able, 4: write-able.
func (r *RegisterCore0dbusrejectstType) GetCore0dbustagattr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0dbusrejectstFieldCore0dbustagattrMask) >> RegisterCore0dbusrejectstFieldCore0dbustagattrShift)
}

const (
	RegisterCore0dbusrejectstFieldCore0dbusattrShift = 3
	RegisterCore0dbusrejectstFieldCore0dbusattrMask  = 0x38
)

// GetCore0dbusattr The bits are used to indicate the attribute of CPU access dbus when authentication fail. 0: invalidate, 1: execute-able, 2: read-able, 4: write-able.
func (r *RegisterCore0dbusrejectstType) GetCore0dbusattr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0dbusrejectstFieldCore0dbusattrMask) >> RegisterCore0dbusrejectstFieldCore0dbusattrShift)
}

const (
	RegisterCore0dbusrejectstFieldCore0dbusworldShift = 6
	RegisterCore0dbusrejectstFieldCore0dbusworldMask  = 0x40
)

// GetCore0dbusworld The bit is used to indicate the world of CPU access dbus when authentication fail. 0: WORLD0, 1: WORLD1
func (r *RegisterCore0dbusrejectstType) GetCore0dbusworld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0dbusrejectstFieldCore0dbusworldMask) != 0
}

// RegisterCore0dbusrejectvaddrType ******* Description ***********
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

// RegisterCore0ibusrejectstType ******* Description ***********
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
	RegisterCore0ibusrejectstFieldCore0ibustagattrShift = 0
	RegisterCore0ibusrejectstFieldCore0ibustagattrMask  = 0x7
)

// GetCore0ibustagattr The bits are used to indicate the attribute of data from external memory when authentication fail. 0: invalidate, 1: execute-able, 2: read-able, 4: write-able.
func (r *RegisterCore0ibusrejectstType) GetCore0ibustagattr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0ibusrejectstFieldCore0ibustagattrMask) >> RegisterCore0ibusrejectstFieldCore0ibustagattrShift)
}

const (
	RegisterCore0ibusrejectstFieldCore0ibusattrShift = 3
	RegisterCore0ibusrejectstFieldCore0ibusattrMask  = 0x38
)

// GetCore0ibusattr The bits are used to indicate the attribute of CPU access ibus when authentication fail. 0: invalidate, 1: execute-able, 2: read-able
func (r *RegisterCore0ibusrejectstType) GetCore0ibusattr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0ibusrejectstFieldCore0ibusattrMask) >> RegisterCore0ibusrejectstFieldCore0ibusattrShift)
}

const (
	RegisterCore0ibusrejectstFieldCore0ibusworldShift = 6
	RegisterCore0ibusrejectstFieldCore0ibusworldMask  = 0x40
)

// GetCore0ibusworld The bit is used to indicate the world of CPU access ibus when authentication fail. 0: WORLD0, 1: WORLD1
func (r *RegisterCore0ibusrejectstType) GetCore0ibusworld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0ibusrejectstFieldCore0ibusworldMask) != 0
}

// RegisterCore0ibusrejectvaddrType ******* Description ***********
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

// RegisterCore1dbusrejectstType ******* Description ***********
type RegisterCore1dbusrejectstType uint32

func (r *RegisterCore1dbusrejectstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1dbusrejectstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1dbusrejectstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1dbusrejectstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1dbusrejectstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1dbusrejectstFieldCore1dbustagattrShift = 0
	RegisterCore1dbusrejectstFieldCore1dbustagattrMask  = 0x7
)

// GetCore1dbustagattr The bits are used to indicate the attribute of data from external memory when authentication fail. 0: invalidate, 1: execute-able, 2: read-able, 4: write-able.
func (r *RegisterCore1dbusrejectstType) GetCore1dbustagattr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1dbusrejectstFieldCore1dbustagattrMask) >> RegisterCore1dbusrejectstFieldCore1dbustagattrShift)
}

const (
	RegisterCore1dbusrejectstFieldCore1dbusattrShift = 3
	RegisterCore1dbusrejectstFieldCore1dbusattrMask  = 0x38
)

// GetCore1dbusattr The bits are used to indicate the attribute of CPU access dbus when authentication fail. 0: invalidate, 1: execute-able, 2: read-able, 4: write-able.
func (r *RegisterCore1dbusrejectstType) GetCore1dbusattr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1dbusrejectstFieldCore1dbusattrMask) >> RegisterCore1dbusrejectstFieldCore1dbusattrShift)
}

const (
	RegisterCore1dbusrejectstFieldCore1dbusworldShift = 6
	RegisterCore1dbusrejectstFieldCore1dbusworldMask  = 0x40
)

// GetCore1dbusworld The bit is used to indicate the world of CPU access dbus when authentication fail. 0: WORLD0, 1: WORLD1
func (r *RegisterCore1dbusrejectstType) GetCore1dbusworld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1dbusrejectstFieldCore1dbusworldMask) != 0
}

// RegisterCore1dbusrejectvaddrType ******* Description ***********
type RegisterCore1dbusrejectvaddrType uint32

func (r *RegisterCore1dbusrejectvaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1dbusrejectvaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1dbusrejectvaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1dbusrejectvaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1dbusrejectvaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1dbusrejectvaddrFieldCore1dbusvaddrShift = 0
	RegisterCore1dbusrejectvaddrFieldCore1dbusvaddrMask  = 0xffffffff
)

// GetCore1dbusvaddr The bits are used to indicate the virtual address of CPU access dbus when authentication fail.
func (r *RegisterCore1dbusrejectvaddrType) GetCore1dbusvaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1dbusrejectvaddrFieldCore1dbusvaddrMask) >> RegisterCore1dbusrejectvaddrFieldCore1dbusvaddrShift)
}

// RegisterCore1ibusrejectstType ******* Description ***********
type RegisterCore1ibusrejectstType uint32

func (r *RegisterCore1ibusrejectstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1ibusrejectstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1ibusrejectstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1ibusrejectstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1ibusrejectstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1ibusrejectstFieldCore1ibustagattrShift = 0
	RegisterCore1ibusrejectstFieldCore1ibustagattrMask  = 0x7
)

// GetCore1ibustagattr The bits are used to indicate the attribute of data from external memory when authentication fail. 0: invalidate, 1: execute-able, 2: read-able, 4: write-able.
func (r *RegisterCore1ibusrejectstType) GetCore1ibustagattr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1ibusrejectstFieldCore1ibustagattrMask) >> RegisterCore1ibusrejectstFieldCore1ibustagattrShift)
}

const (
	RegisterCore1ibusrejectstFieldCore1ibusattrShift = 3
	RegisterCore1ibusrejectstFieldCore1ibusattrMask  = 0x38
)

// GetCore1ibusattr The bits are used to indicate the attribute of CPU access ibus when authentication fail. 0: invalidate, 1: execute-able, 2: read-able
func (r *RegisterCore1ibusrejectstType) GetCore1ibusattr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1ibusrejectstFieldCore1ibusattrMask) >> RegisterCore1ibusrejectstFieldCore1ibusattrShift)
}

const (
	RegisterCore1ibusrejectstFieldCore1ibusworldShift = 6
	RegisterCore1ibusrejectstFieldCore1ibusworldMask  = 0x40
)

// GetCore1ibusworld The bit is used to indicate the world of CPU access ibus when authentication fail. 0: WORLD0, 1: WORLD1
func (r *RegisterCore1ibusrejectstType) GetCore1ibusworld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1ibusrejectstFieldCore1ibusworldMask) != 0
}

// RegisterCore1ibusrejectvaddrType ******* Description ***********
type RegisterCore1ibusrejectvaddrType uint32

func (r *RegisterCore1ibusrejectvaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1ibusrejectvaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1ibusrejectvaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1ibusrejectvaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1ibusrejectvaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1ibusrejectvaddrFieldCore1ibusvaddrShift = 0
	RegisterCore1ibusrejectvaddrFieldCore1ibusvaddrMask  = 0xffffffff
)

// GetCore1ibusvaddr The bits are used to indicate the virtual address of CPU access ibus when authentication fail.
func (r *RegisterCore1ibusrejectvaddrType) GetCore1ibusvaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1ibusrejectvaddrFieldCore1ibusvaddrMask) >> RegisterCore1ibusrejectvaddrFieldCore1ibusvaddrShift)
}

// RegisterCachemmufaultcontentType ******* Description ***********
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
	RegisterCachemmufaultcontentFieldCachemmufaultcontentMask  = 0xffff
)

// GetCachemmufaultcontent The bits are used to indicate the content of mmu entry which cause mmu fault..
func (r *RegisterCachemmufaultcontentType) GetCachemmufaultcontent() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCachemmufaultcontentFieldCachemmufaultcontentMask) >> RegisterCachemmufaultcontentFieldCachemmufaultcontentShift)
}

const (
	RegisterCachemmufaultcontentFieldCachemmufaultcodeShift = 16
	RegisterCachemmufaultcontentFieldCachemmufaultcodeMask  = 0xf0000
)

// GetCachemmufaultcode The right-most 3 bits are used to indicate the operations which cause mmu fault occurrence. 0: default, 1: cpu miss, 2: preload miss, 3: writeback, 4: cpu miss evict recovery address, 5: load miss evict recovery address, 6: external dma tx, 7: external dma rx. The most significant bit is used to indicate this operation occurs in which one icache.
func (r *RegisterCachemmufaultcontentType) GetCachemmufaultcode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCachemmufaultcontentFieldCachemmufaultcodeMask) >> RegisterCachemmufaultcontentFieldCachemmufaultcodeShift)
}

// RegisterCachemmufaultvaddrType ******* Description ***********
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

// RegisterCachewraparoundctrlType ******* Description ***********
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

const (
	RegisterCachewraparoundctrlFieldCachesramrdwraparoundShift = 1
	RegisterCachewraparoundctrlFieldCachesramrdwraparoundMask  = 0x2
)

// GetCachesramrdwraparound The bit is used to enable wrap around mode when read data from spiram.
func (r *RegisterCachewraparoundctrlType) GetCachesramrdwraparound() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachewraparoundctrlFieldCachesramrdwraparoundMask) != 0
}

// SetCachesramrdwraparound The bit is used to enable wrap around mode when read data from spiram.
func (r *RegisterCachewraparoundctrlType) SetCachesramrdwraparound(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachewraparoundctrlFieldCachesramrdwraparoundMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachewraparoundctrlFieldCachesramrdwraparoundMask)
	}
}

// RegisterCachemmupowerctrlType ******* Description ***********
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

// RegisterCachestateType ******* Description ***********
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

const (
	RegisterCachestateFieldDcachestateShift = 12
	RegisterCachestateFieldDcachestateMask  = 0xfff000
)

// GetDcachestate The bit is used to indicate whether dcache main fsm is in idle state or not. 1: in idle state, 0: not in idle state
func (r *RegisterCachestateType) GetDcachestate() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCachestateFieldDcachestateMask) >> RegisterCachestateFieldDcachestateShift)
}

// RegisterCacheencryptdecryptrecorddisableType ******* Description ***********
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

// GetRecorddisabledbencrypt Reserved
func (r *RegisterCacheencryptdecryptrecorddisableType) GetRecorddisabledbencrypt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheencryptdecryptrecorddisableFieldRecorddisabledbencryptMask) != 0
}

// SetRecorddisabledbencrypt Reserved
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

// GetRecorddisableg0cbdecrypt Reserved
func (r *RegisterCacheencryptdecryptrecorddisableType) GetRecorddisableg0cbdecrypt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheencryptdecryptrecorddisableFieldRecorddisableg0cbdecryptMask) != 0
}

// SetRecorddisableg0cbdecrypt Reserved
func (r *RegisterCacheencryptdecryptrecorddisableType) SetRecorddisableg0cbdecrypt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheencryptdecryptrecorddisableFieldRecorddisableg0cbdecryptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheencryptdecryptrecorddisableFieldRecorddisableg0cbdecryptMask)
	}
}

// RegisterCacheencryptdecryptclkforceonType ******* Description ***********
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

// RegisterCachebridgearbiterctrlType ******* Description ***********
type RegisterCachebridgearbiterctrlType uint32

func (r *RegisterCachebridgearbiterctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachebridgearbiterctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachebridgearbiterctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachebridgearbiterctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachebridgearbiterctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachebridgearbiterctrlFieldAllocwbholdarbiterShift = 0
	RegisterCachebridgearbiterctrlFieldAllocwbholdarbiterMask  = 0x1
)

// GetAllocwbholdarbiter Reserved
func (r *RegisterCachebridgearbiterctrlType) GetAllocwbholdarbiter() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachebridgearbiterctrlFieldAllocwbholdarbiterMask) != 0
}

// SetAllocwbholdarbiter Reserved
func (r *RegisterCachebridgearbiterctrlType) SetAllocwbholdarbiter(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachebridgearbiterctrlFieldAllocwbholdarbiterMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachebridgearbiterctrlFieldAllocwbholdarbiterMask)
	}
}

// RegisterCachepreloadintctrlType ******* Description ***********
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

const (
	RegisterCachepreloadintctrlFieldDcachepreloadintstShift = 3
	RegisterCachepreloadintctrlFieldDcachepreloadintstMask  = 0x8
)

// GetDcachepreloadintst The bit is used to indicate the interrupt by dcache pre-load done.
func (r *RegisterCachepreloadintctrlType) GetDcachepreloadintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachepreloadintctrlFieldDcachepreloadintstMask) != 0
}

const (
	RegisterCachepreloadintctrlFieldDcachepreloadintenaShift = 4
	RegisterCachepreloadintctrlFieldDcachepreloadintenaMask  = 0x10
)

// GetDcachepreloadintena The bit is used to enable the interrupt by dcache pre-load done.
func (r *RegisterCachepreloadintctrlType) GetDcachepreloadintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachepreloadintctrlFieldDcachepreloadintenaMask) != 0
}

// SetDcachepreloadintena The bit is used to enable the interrupt by dcache pre-load done.
func (r *RegisterCachepreloadintctrlType) SetDcachepreloadintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachepreloadintctrlFieldDcachepreloadintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachepreloadintctrlFieldDcachepreloadintenaMask)
	}
}

const (
	RegisterCachepreloadintctrlFieldDcachepreloadintclrShift = 5
	RegisterCachepreloadintctrlFieldDcachepreloadintclrMask  = 0x20
)

// SetDcachepreloadintclr The bit is used to clear the interrupt by dcache pre-load done.
func (r *RegisterCachepreloadintctrlType) SetDcachepreloadintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachepreloadintctrlFieldDcachepreloadintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachepreloadintctrlFieldDcachepreloadintclrMask)
	}
}

// RegisterCachesyncintctrlType ******* Description ***********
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

const (
	RegisterCachesyncintctrlFieldDcachesyncintstShift = 3
	RegisterCachesyncintctrlFieldDcachesyncintstMask  = 0x8
)

// GetDcachesyncintst The bit is used to indicate the interrupt by dcache sync done.
func (r *RegisterCachesyncintctrlType) GetDcachesyncintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachesyncintctrlFieldDcachesyncintstMask) != 0
}

const (
	RegisterCachesyncintctrlFieldDcachesyncintenaShift = 4
	RegisterCachesyncintctrlFieldDcachesyncintenaMask  = 0x10
)

// GetDcachesyncintena The bit is used to enable the interrupt by dcache sync done.
func (r *RegisterCachesyncintctrlType) GetDcachesyncintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachesyncintctrlFieldDcachesyncintenaMask) != 0
}

// SetDcachesyncintena The bit is used to enable the interrupt by dcache sync done.
func (r *RegisterCachesyncintctrlType) SetDcachesyncintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachesyncintctrlFieldDcachesyncintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachesyncintctrlFieldDcachesyncintenaMask)
	}
}

const (
	RegisterCachesyncintctrlFieldDcachesyncintclrShift = 5
	RegisterCachesyncintctrlFieldDcachesyncintclrMask  = 0x20
)

// SetDcachesyncintclr The bit is used to clear the interrupt by dcache sync done.
func (r *RegisterCachesyncintctrlType) SetDcachesyncintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachesyncintctrlFieldDcachesyncintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachesyncintctrlFieldDcachesyncintclrMask)
	}
}

// RegisterCachemmuownerType ******* Description ***********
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
	RegisterCachemmuownerFieldCachemmuownerMask  = 0xffffff
)

// GetCachemmuowner The bits are used to specify the owner of MMU.bit0: icache, bit1: dcache, bit2: dma, bit3: reserved.
func (r *RegisterCachemmuownerType) GetCachemmuowner() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCachemmuownerFieldCachemmuownerMask) >> RegisterCachemmuownerFieldCachemmuownerShift)
}

// SetCachemmuowner The bits are used to specify the owner of MMU.bit0: icache, bit1: dcache, bit2: dma, bit3: reserved.
func (r *RegisterCachemmuownerType) SetCachemmuowner(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCachemmuownerFieldCachemmuownerMask)|(uint32(value)<<RegisterCachemmuownerFieldCachemmuownerShift))
}

// RegisterCacheconfmiscType ******* Description ***********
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

// RegisterDcachefreezeType ******* Description ***********
type RegisterDcachefreezeType uint32

func (r *RegisterDcachefreezeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcachefreezeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcachefreezeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcachefreezeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcachefreezeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcachefreezeFieldEnaShift = 0
	RegisterDcachefreezeFieldEnaMask  = 0x1
)

// GetEna The bit is used to enable dcache freeze mode
func (r *RegisterDcachefreezeType) GetEna() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcachefreezeFieldEnaMask) != 0
}

// SetEna The bit is used to enable dcache freeze mode
func (r *RegisterDcachefreezeType) SetEna(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcachefreezeFieldEnaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcachefreezeFieldEnaMask)
	}
}

const (
	RegisterDcachefreezeFieldModeShift = 1
	RegisterDcachefreezeFieldModeMask  = 0x2
)

// GetMode The bit is used to configure freeze mode, 0: assert busy if CPU miss 1: assert hit if CPU miss
func (r *RegisterDcachefreezeType) GetMode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcachefreezeFieldModeMask) != 0
}

// SetMode The bit is used to configure freeze mode, 0: assert busy if CPU miss 1: assert hit if CPU miss
func (r *RegisterDcachefreezeType) SetMode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcachefreezeFieldModeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcachefreezeFieldModeMask)
	}
}

const (
	RegisterDcachefreezeFieldDoneShift = 2
	RegisterDcachefreezeFieldDoneMask  = 0x4
)

// GetDone The bit is used to indicate dcache freeze success
func (r *RegisterDcachefreezeType) GetDone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcachefreezeFieldDoneMask) != 0
}

// RegisterIcachefreezeType ******* Description ***********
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

// RegisterIcacheatomicoperateenaType ******* Description ***********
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

// RegisterDcacheatomicoperateenaType ******* Description ***********
type RegisterDcacheatomicoperateenaType uint32

func (r *RegisterDcacheatomicoperateenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcacheatomicoperateenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcacheatomicoperateenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcacheatomicoperateenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcacheatomicoperateenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcacheatomicoperateenaFieldDcacheatomicoperateenaShift = 0
	RegisterDcacheatomicoperateenaFieldDcacheatomicoperateenaMask  = 0x1
)

// GetDcacheatomicoperateena The bit is used to activate dcache atomic operation protection. In this case, sync/lock/occupy operation can not interrupt miss-work. This feature does not work during invalidateAll operation.
func (r *RegisterDcacheatomicoperateenaType) GetDcacheatomicoperateena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcacheatomicoperateenaFieldDcacheatomicoperateenaMask) != 0
}

// SetDcacheatomicoperateena The bit is used to activate dcache atomic operation protection. In this case, sync/lock/occupy operation can not interrupt miss-work. This feature does not work during invalidateAll operation.
func (r *RegisterDcacheatomicoperateenaType) SetDcacheatomicoperateena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcacheatomicoperateenaFieldDcacheatomicoperateenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcacheatomicoperateenaFieldDcacheatomicoperateenaMask)
	}
}

// RegisterCacherequestType ******* Description ***********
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

// RegisterClockgateType ******* Description ***********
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

// GetClken Reserved
func (r *RegisterClockgateType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClockgateFieldClkenMask) != 0
}

// SetClken Reserved
func (r *RegisterClockgateType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClockgateFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClockgateFieldClkenMask)
	}
}

// RegisterCachetagobjectctrlType ******* Description ***********
type RegisterCachetagobjectctrlType uint32

func (r *RegisterCachetagobjectctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachetagobjectctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachetagobjectctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachetagobjectctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachetagobjectctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachetagobjectctrlFieldIcachetagobjectShift = 0
	RegisterCachetagobjectctrlFieldIcachetagobjectMask  = 0x1
)

// GetIcachetagobject Set this bit to set icache tag memory as object. This bit should be onehot with the others fields inside this register.
func (r *RegisterCachetagobjectctrlType) GetIcachetagobject() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachetagobjectctrlFieldIcachetagobjectMask) != 0
}

// SetIcachetagobject Set this bit to set icache tag memory as object. This bit should be onehot with the others fields inside this register.
func (r *RegisterCachetagobjectctrlType) SetIcachetagobject(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachetagobjectctrlFieldIcachetagobjectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachetagobjectctrlFieldIcachetagobjectMask)
	}
}

const (
	RegisterCachetagobjectctrlFieldDcachetagobjectShift = 1
	RegisterCachetagobjectctrlFieldDcachetagobjectMask  = 0x2
)

// GetDcachetagobject Set this bit to set dcache tag memory as object. This bit should be onehot with the others fields inside this register.
func (r *RegisterCachetagobjectctrlType) GetDcachetagobject() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachetagobjectctrlFieldDcachetagobjectMask) != 0
}

// SetDcachetagobject Set this bit to set dcache tag memory as object. This bit should be onehot with the others fields inside this register.
func (r *RegisterCachetagobjectctrlType) SetDcachetagobject(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachetagobjectctrlFieldDcachetagobjectMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachetagobjectctrlFieldDcachetagobjectMask)
	}
}

// RegisterCachetagwayobjectType ******* Description ***********
type RegisterCachetagwayobjectType uint32

func (r *RegisterCachetagwayobjectType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachetagwayobjectType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachetagwayobjectType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachetagwayobjectType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachetagwayobjectType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachetagwayobjectFieldCachetagwayobjectShift = 0
	RegisterCachetagwayobjectFieldCachetagwayobjectMask  = 0x7
)

// GetCachetagwayobject Set this bits to select which way of the tag-object will be accessed. 0: way0, 1: way1, 2: way2, 3: way3, .., 7: way7.
func (r *RegisterCachetagwayobjectType) GetCachetagwayobject() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCachetagwayobjectFieldCachetagwayobjectMask) >> RegisterCachetagwayobjectFieldCachetagwayobjectShift)
}

// SetCachetagwayobject Set this bits to select which way of the tag-object will be accessed. 0: way0, 1: way1, 2: way2, 3: way3, .., 7: way7.
func (r *RegisterCachetagwayobjectType) SetCachetagwayobject(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCachetagwayobjectFieldCachetagwayobjectMask)|(uint32(value)<<RegisterCachetagwayobjectFieldCachetagwayobjectShift))
}

// RegisterCachevaddrType ******* Description ***********
type RegisterCachevaddrType uint32

func (r *RegisterCachevaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachevaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachevaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachevaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachevaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachevaddrFieldCachevaddrShift = 0
	RegisterCachevaddrFieldCachevaddrMask  = 0xffffffff
)

// GetCachevaddr Those bits stores the virtual address which will decide where inside the specified tag memory object will be accessed.
func (r *RegisterCachevaddrType) GetCachevaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCachevaddrFieldCachevaddrMask) >> RegisterCachevaddrFieldCachevaddrShift)
}

// SetCachevaddr Those bits stores the virtual address which will decide where inside the specified tag memory object will be accessed.
func (r *RegisterCachevaddrType) SetCachevaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCachevaddrFieldCachevaddrMask)|(uint32(value)<<RegisterCachevaddrFieldCachevaddrShift))
}

// RegisterCachetagcontentType ******* Description ***********
type RegisterCachetagcontentType uint32

func (r *RegisterCachetagcontentType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachetagcontentType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachetagcontentType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachetagcontentType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachetagcontentType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachetagcontentFieldCachetagcontentShift = 0
	RegisterCachetagcontentFieldCachetagcontentMask  = 0xffffffff
)

// GetCachetagcontent This is a constant place where we can write data to or read data from the tag memory on the specified cache.
func (r *RegisterCachetagcontentType) GetCachetagcontent() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCachetagcontentFieldCachetagcontentMask) >> RegisterCachetagcontentFieldCachetagcontentShift)
}

// SetCachetagcontent This is a constant place where we can write data to or read data from the tag memory on the specified cache.
func (r *RegisterCachetagcontentType) SetCachetagcontent(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCachetagcontentFieldCachetagcontentMask)|(uint32(value)<<RegisterCachetagcontentFieldCachetagcontentShift))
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
	RegisterDateFieldDateMask  = 0xfffffff
)

// GetDate version information.
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate version information.
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
