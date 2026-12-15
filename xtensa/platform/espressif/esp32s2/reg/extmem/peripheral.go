//go:build xtensa && lx7 && esp32s2

package extmem

import (
	"unsafe"
	"volatile"
)

var (
	Extmem = (*_extmem)(unsafe.Pointer(uintptr(0x61800000)))
)

type _extmem struct {
	Prodcachectrl                    RegisterProdcachectrlType
	Prodcachectrl1                   RegisterProdcachectrl1Type
	Prodcachetagpowerctrl            RegisterProdcachetagpowerctrlType
	Prodcachelock0addr               RegisterProdcachelock0addrType
	Prodcachelock0size               RegisterProdcachelock0sizeType
	Prodcachelock1addr               RegisterProdcachelock1addrType
	Prodcachelock1size               RegisterProdcachelock1sizeType
	Prodcachememsync0                RegisterProdcachememsync0Type
	Prodcachememsync1                RegisterProdcachememsync1Type
	Prodcachepreloadaddr             RegisterProdcachepreloadaddrType
	Prodcachepreloadsize             RegisterProdcachepreloadsizeType
	Prodcacheautoloadcfg             RegisterProdcacheautoloadcfgType
	Prodcacheautoloadsection0addr    RegisterProdcacheautoloadsection0addrType
	Prodcacheautoloadsection0size    RegisterProdcacheautoloadsection0sizeType
	Prodcacheautoloadsection1addr    RegisterProdcacheautoloadsection1addrType
	Prodcacheautoloadsection1size    RegisterProdcacheautoloadsection1sizeType
	Proicachectrl                    RegisterProicachectrlType
	Proicachectrl1                   RegisterProicachectrl1Type
	Proicachetagpowerctrl            RegisterProicachetagpowerctrlType
	Proicachelock0addr               RegisterProicachelock0addrType
	Proicachelock0size               RegisterProicachelock0sizeType
	Proicachelock1addr               RegisterProicachelock1addrType
	Proicachelock1size               RegisterProicachelock1sizeType
	Proicachememsync0                RegisterProicachememsync0Type
	Proicachememsync1                RegisterProicachememsync1Type
	Proicachepreloadaddr             RegisterProicachepreloadaddrType
	Proicachepreloadsize             RegisterProicachepreloadsizeType
	Proicacheautoloadcfg             RegisterProicacheautoloadcfgType
	Proicacheautoloadsection0addr    RegisterProicacheautoloadsection0addrType
	Proicacheautoloadsection0size    RegisterProicacheautoloadsection0sizeType
	Proicacheautoloadsection1addr    RegisterProicacheautoloadsection1addrType
	Proicacheautoloadsection1size    RegisterProicacheautoloadsection1sizeType
	Icpreloadcnt                     RegisterIcpreloadcntType
	Icpreloadmisscnt                 RegisterIcpreloadmisscntType
	Ibus2abandoncnt                  RegisterIbus2abandoncntType
	Ibus1abandoncnt                  RegisterIbus1abandoncntType
	Ibus0abandoncnt                  RegisterIbus0abandoncntType
	Ibus2acsmisscnt                  RegisterIbus2acsmisscntType
	Ibus1acsmisscnt                  RegisterIbus1acsmisscntType
	Ibus0acsmisscnt                  RegisterIbus0acsmisscntType
	Ibus2acscnt                      RegisterIbus2acscntType
	Ibus1acscnt                      RegisterIbus1acscntType
	Ibus0acscnt                      RegisterIbus0acscntType
	Dcpreloadcnt                     RegisterDcpreloadcntType
	Dcpreloadevictcnt                RegisterDcpreloadevictcntType
	Dcpreloadmisscnt                 RegisterDcpreloadmisscntType
	Dbus2abandoncnt                  RegisterDbus2abandoncntType
	Dbus1abandoncnt                  RegisterDbus1abandoncntType
	Dbus0abandoncnt                  RegisterDbus0abandoncntType
	Dbus2acswbcnt                    RegisterDbus2acswbcntType
	Dbus1acswbcnt                    RegisterDbus1acswbcntType
	Dbus0acswbcnt                    RegisterDbus0acswbcntType
	Dbus2acsmisscnt                  RegisterDbus2acsmisscntType
	Dbus1acsmisscnt                  RegisterDbus1acsmisscntType
	Dbus0acsmisscnt                  RegisterDbus0acsmisscntType
	Dbus2acscnt                      RegisterDbus2acscntType
	Dbus1acscnt                      RegisterDbus1acscntType
	Dbus0acscnt                      RegisterDbus0acscntType
	Cachedbgintena                   RegisterCachedbgintenaType
	Cachedbgintclr                   RegisterCachedbgintclrType
	Cachedbgstatus0                  RegisterCachedbgstatus0Type
	Cachedbgstatus1                  RegisterCachedbgstatus1Type
	Procacheacscntclr                RegisterProcacheacscntclrType
	Prodcacherejectst                RegisterProdcacherejectstType
	Prodcacherejectvaddr             RegisterProdcacherejectvaddrType
	Proicacherejectst                RegisterProicacherejectstType
	Proicacherejectvaddr             RegisterProicacherejectvaddrType
	Procachemmufaultcontent          RegisterProcachemmufaultcontentType
	Procachemmufaultvaddr            RegisterProcachemmufaultvaddrType
	Procachewraparoundctrl           RegisterProcachewraparoundctrlType
	Procachemmupowerctrl             RegisterProcachemmupowerctrlType
	Procachestate                    RegisterProcachestateType
	Cacheencryptdecryptrecorddisable RegisterCacheencryptdecryptrecorddisableType
	Cacheencryptdecryptclkforceon    RegisterCacheencryptdecryptclkforceonType
	Cachebridgearbiterctrl           RegisterCachebridgearbiterctrlType
	Cachepreloadintctrl              RegisterCachepreloadintctrlType
	Cachesyncintctrl                 RegisterCachesyncintctrlType
	Cacheconfmisc                    RegisterCacheconfmiscType
	Clockgate                        RegisterClockgateType
	_                                [704]byte
	Proextmemregdate                 RegisterProextmemregdateType
}

// RegisterProdcachectrlType register description
type RegisterProdcachectrlType uint32

func (r *RegisterProdcachectrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdcachectrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdcachectrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdcachectrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdcachectrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdcachectrlFieldProdcacheenableShift = 0
	RegisterProdcachectrlFieldProdcacheenableMask  = 0x1
)

// GetProdcacheenable The bit is used to activate the data cache. 0: disable, 1: enable
func (r *RegisterProdcachectrlType) GetProdcacheenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachectrlFieldProdcacheenableMask) != 0
}

// SetProdcacheenable The bit is used to activate the data cache. 0: disable, 1: enable
func (r *RegisterProdcachectrlType) SetProdcacheenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdcachectrlFieldProdcacheenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdcachectrlFieldProdcacheenableMask)
	}
}

const (
	RegisterProdcachectrlFieldProdcachesetsizemodeShift = 2
	RegisterProdcachectrlFieldProdcachesetsizemodeMask  = 0x4
)

// GetProdcachesetsizemode The bit is used to configure cache memory size.0: 8KB, 1: 16KB
func (r *RegisterProdcachectrlType) GetProdcachesetsizemode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachectrlFieldProdcachesetsizemodeMask) != 0
}

// SetProdcachesetsizemode The bit is used to configure cache memory size.0: 8KB, 1: 16KB
func (r *RegisterProdcachectrlType) SetProdcachesetsizemode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdcachectrlFieldProdcachesetsizemodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdcachectrlFieldProdcachesetsizemodeMask)
	}
}

const (
	RegisterProdcachectrlFieldProdcacheblocksizemodeShift = 3
	RegisterProdcachectrlFieldProdcacheblocksizemodeMask  = 0x8
)

// GetProdcacheblocksizemode The bit is used to configure cache block size.0: 16 bytes, 1: 32 bytes
func (r *RegisterProdcachectrlType) GetProdcacheblocksizemode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachectrlFieldProdcacheblocksizemodeMask) != 0
}

// SetProdcacheblocksizemode The bit is used to configure cache block size.0: 16 bytes, 1: 32 bytes
func (r *RegisterProdcachectrlType) SetProdcacheblocksizemode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdcachectrlFieldProdcacheblocksizemodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdcachectrlFieldProdcacheblocksizemodeMask)
	}
}

const (
	RegisterProdcachectrlFieldProdcacheinvalidateenaShift = 8
	RegisterProdcachectrlFieldProdcacheinvalidateenaMask  = 0x100
)

// GetProdcacheinvalidateena The bit is used to enable invalidate operation. It will be cleared by hardware after invalidate operation done.
func (r *RegisterProdcachectrlType) GetProdcacheinvalidateena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachectrlFieldProdcacheinvalidateenaMask) != 0
}

// SetProdcacheinvalidateena The bit is used to enable invalidate operation. It will be cleared by hardware after invalidate operation done.
func (r *RegisterProdcachectrlType) SetProdcacheinvalidateena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdcachectrlFieldProdcacheinvalidateenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdcachectrlFieldProdcacheinvalidateenaMask)
	}
}

const (
	RegisterProdcachectrlFieldProdcacheinvalidatedoneShift = 9
	RegisterProdcachectrlFieldProdcacheinvalidatedoneMask  = 0x200
)

// GetProdcacheinvalidatedone The bit is used to indicate invalidate operation is finished.
func (r *RegisterProdcachectrlType) GetProdcacheinvalidatedone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachectrlFieldProdcacheinvalidatedoneMask) != 0
}

const (
	RegisterProdcachectrlFieldProdcacheflushenaShift = 10
	RegisterProdcachectrlFieldProdcacheflushenaMask  = 0x400
)

// GetProdcacheflushena The bit is used to enable flush operation. It will be cleared by hardware after flush operation done.
func (r *RegisterProdcachectrlType) GetProdcacheflushena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachectrlFieldProdcacheflushenaMask) != 0
}

// SetProdcacheflushena The bit is used to enable flush operation. It will be cleared by hardware after flush operation done.
func (r *RegisterProdcachectrlType) SetProdcacheflushena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdcachectrlFieldProdcacheflushenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdcachectrlFieldProdcacheflushenaMask)
	}
}

const (
	RegisterProdcachectrlFieldProdcacheflushdoneShift = 11
	RegisterProdcachectrlFieldProdcacheflushdoneMask  = 0x800
)

// GetProdcacheflushdone The bit is used to indicate flush operation is finished.
func (r *RegisterProdcachectrlType) GetProdcacheflushdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachectrlFieldProdcacheflushdoneMask) != 0
}

const (
	RegisterProdcachectrlFieldProdcachecleanenaShift = 12
	RegisterProdcachectrlFieldProdcachecleanenaMask  = 0x1000
)

// GetProdcachecleanena The bit is used to enable clean operation. It will be cleared by hardware after clean operation done.
func (r *RegisterProdcachectrlType) GetProdcachecleanena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachectrlFieldProdcachecleanenaMask) != 0
}

// SetProdcachecleanena The bit is used to enable clean operation. It will be cleared by hardware after clean operation done.
func (r *RegisterProdcachectrlType) SetProdcachecleanena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdcachectrlFieldProdcachecleanenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdcachectrlFieldProdcachecleanenaMask)
	}
}

const (
	RegisterProdcachectrlFieldProdcachecleandoneShift = 13
	RegisterProdcachectrlFieldProdcachecleandoneMask  = 0x2000
)

// GetProdcachecleandone The bit is used to indicate clean operation is finished.
func (r *RegisterProdcachectrlType) GetProdcachecleandone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachectrlFieldProdcachecleandoneMask) != 0
}

const (
	RegisterProdcachectrlFieldProdcachelock0enShift = 14
	RegisterProdcachectrlFieldProdcachelock0enMask  = 0x4000
)

// GetProdcachelock0en The bit is used to enable pre-lock operation which is combined with PRO_DCACHE_LOCK0_ADDR_REG and PRO_DCACHE_LOCK0_SIZE_REG.
func (r *RegisterProdcachectrlType) GetProdcachelock0en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachectrlFieldProdcachelock0enMask) != 0
}

// SetProdcachelock0en The bit is used to enable pre-lock operation which is combined with PRO_DCACHE_LOCK0_ADDR_REG and PRO_DCACHE_LOCK0_SIZE_REG.
func (r *RegisterProdcachectrlType) SetProdcachelock0en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdcachectrlFieldProdcachelock0enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdcachectrlFieldProdcachelock0enMask)
	}
}

const (
	RegisterProdcachectrlFieldProdcachelock1enShift = 15
	RegisterProdcachectrlFieldProdcachelock1enMask  = 0x8000
)

// GetProdcachelock1en The bit is used to enable pre-lock operation which is combined with PRO_DCACHE_LOCK1_ADDR_REG and PRO_DCACHE_LOCK1_SIZE_REG.
func (r *RegisterProdcachectrlType) GetProdcachelock1en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachectrlFieldProdcachelock1enMask) != 0
}

// SetProdcachelock1en The bit is used to enable pre-lock operation which is combined with PRO_DCACHE_LOCK1_ADDR_REG and PRO_DCACHE_LOCK1_SIZE_REG.
func (r *RegisterProdcachectrlType) SetProdcachelock1en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdcachectrlFieldProdcachelock1enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdcachectrlFieldProdcachelock1enMask)
	}
}

const (
	RegisterProdcachectrlFieldProdcacheautoloadenaShift = 18
	RegisterProdcachectrlFieldProdcacheautoloadenaMask  = 0x40000
)

// GetProdcacheautoloadena The bit is used to enable and disable conditional-preload operation. It is combined with pre_dcache_autoload_done. 1: enable, 0: disable.
func (r *RegisterProdcachectrlType) GetProdcacheautoloadena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachectrlFieldProdcacheautoloadenaMask) != 0
}

// SetProdcacheautoloadena The bit is used to enable and disable conditional-preload operation. It is combined with pre_dcache_autoload_done. 1: enable, 0: disable.
func (r *RegisterProdcachectrlType) SetProdcacheautoloadena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdcachectrlFieldProdcacheautoloadenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdcachectrlFieldProdcacheautoloadenaMask)
	}
}

const (
	RegisterProdcachectrlFieldProdcacheautoloaddoneShift = 19
	RegisterProdcachectrlFieldProdcacheautoloaddoneMask  = 0x80000
)

// GetProdcacheautoloaddone The bit is used to indicate conditional-preload operation is finished.
func (r *RegisterProdcachectrlType) GetProdcacheautoloaddone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachectrlFieldProdcacheautoloaddoneMask) != 0
}

const (
	RegisterProdcachectrlFieldProdcachepreloadenaShift = 20
	RegisterProdcachectrlFieldProdcachepreloadenaMask  = 0x100000
)

// GetProdcachepreloadena The bit is used to enable preload operation. It will be cleared by hardware after preload operation done.
func (r *RegisterProdcachectrlType) GetProdcachepreloadena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachectrlFieldProdcachepreloadenaMask) != 0
}

// SetProdcachepreloadena The bit is used to enable preload operation. It will be cleared by hardware after preload operation done.
func (r *RegisterProdcachectrlType) SetProdcachepreloadena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdcachectrlFieldProdcachepreloadenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdcachectrlFieldProdcachepreloadenaMask)
	}
}

const (
	RegisterProdcachectrlFieldProdcachepreloaddoneShift = 21
	RegisterProdcachectrlFieldProdcachepreloaddoneMask  = 0x200000
)

// GetProdcachepreloaddone The bit is used to indicate preload operation is finished.
func (r *RegisterProdcachectrlType) GetProdcachepreloaddone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachectrlFieldProdcachepreloaddoneMask) != 0
}

const (
	RegisterProdcachectrlFieldProdcacheunlockenaShift = 22
	RegisterProdcachectrlFieldProdcacheunlockenaMask  = 0x400000
)

// GetProdcacheunlockena The bit is used to enable unlock operation. It will be cleared by hardware after unlock operation done.
func (r *RegisterProdcachectrlType) GetProdcacheunlockena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachectrlFieldProdcacheunlockenaMask) != 0
}

// SetProdcacheunlockena The bit is used to enable unlock operation. It will be cleared by hardware after unlock operation done.
func (r *RegisterProdcachectrlType) SetProdcacheunlockena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdcachectrlFieldProdcacheunlockenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdcachectrlFieldProdcacheunlockenaMask)
	}
}

const (
	RegisterProdcachectrlFieldProdcacheunlockdoneShift = 23
	RegisterProdcachectrlFieldProdcacheunlockdoneMask  = 0x800000
)

// GetProdcacheunlockdone The bit is used to indicate unlock operation is finished.
func (r *RegisterProdcachectrlType) GetProdcacheunlockdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachectrlFieldProdcacheunlockdoneMask) != 0
}

const (
	RegisterProdcachectrlFieldProdcachelockenaShift = 24
	RegisterProdcachectrlFieldProdcachelockenaMask  = 0x1000000
)

// GetProdcachelockena The bit is used to enable lock operation. It will be cleared by hardware after lock operation done.
func (r *RegisterProdcachectrlType) GetProdcachelockena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachectrlFieldProdcachelockenaMask) != 0
}

// SetProdcachelockena The bit is used to enable lock operation. It will be cleared by hardware after lock operation done.
func (r *RegisterProdcachectrlType) SetProdcachelockena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdcachectrlFieldProdcachelockenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdcachectrlFieldProdcachelockenaMask)
	}
}

const (
	RegisterProdcachectrlFieldProdcachelockdoneShift = 25
	RegisterProdcachectrlFieldProdcachelockdoneMask  = 0x2000000
)

// GetProdcachelockdone The bit is used to indicate lock operation is finished.
func (r *RegisterProdcachectrlType) GetProdcachelockdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachectrlFieldProdcachelockdoneMask) != 0
}

// RegisterProdcachectrl1Type register description
type RegisterProdcachectrl1Type uint32

func (r *RegisterProdcachectrl1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdcachectrl1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdcachectrl1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdcachectrl1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdcachectrl1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdcachectrl1FieldProdcachemaskbus0Shift = 0
	RegisterProdcachectrl1FieldProdcachemaskbus0Mask  = 0x1
)

// GetProdcachemaskbus0 The bit is used to disable dbus0, 0: enable, 1: disable
func (r *RegisterProdcachectrl1Type) GetProdcachemaskbus0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachectrl1FieldProdcachemaskbus0Mask) != 0
}

// SetProdcachemaskbus0 The bit is used to disable dbus0, 0: enable, 1: disable
func (r *RegisterProdcachectrl1Type) SetProdcachemaskbus0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdcachectrl1FieldProdcachemaskbus0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdcachectrl1FieldProdcachemaskbus0Mask)
	}
}

const (
	RegisterProdcachectrl1FieldProdcachemaskbus1Shift = 1
	RegisterProdcachectrl1FieldProdcachemaskbus1Mask  = 0x2
)

// GetProdcachemaskbus1 The bit is used to disable dbus1, 0: enable, 1: disable
func (r *RegisterProdcachectrl1Type) GetProdcachemaskbus1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachectrl1FieldProdcachemaskbus1Mask) != 0
}

// SetProdcachemaskbus1 The bit is used to disable dbus1, 0: enable, 1: disable
func (r *RegisterProdcachectrl1Type) SetProdcachemaskbus1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdcachectrl1FieldProdcachemaskbus1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdcachectrl1FieldProdcachemaskbus1Mask)
	}
}

const (
	RegisterProdcachectrl1FieldProdcachemaskbus2Shift = 2
	RegisterProdcachectrl1FieldProdcachemaskbus2Mask  = 0x4
)

// GetProdcachemaskbus2 The bit is used to disable dbus2, 0: enable, 1: disable
func (r *RegisterProdcachectrl1Type) GetProdcachemaskbus2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachectrl1FieldProdcachemaskbus2Mask) != 0
}

// SetProdcachemaskbus2 The bit is used to disable dbus2, 0: enable, 1: disable
func (r *RegisterProdcachectrl1Type) SetProdcachemaskbus2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdcachectrl1FieldProdcachemaskbus2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdcachectrl1FieldProdcachemaskbus2Mask)
	}
}

// RegisterProdcachetagpowerctrlType register description
type RegisterProdcachetagpowerctrlType uint32

func (r *RegisterProdcachetagpowerctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdcachetagpowerctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdcachetagpowerctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdcachetagpowerctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdcachetagpowerctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdcachetagpowerctrlFieldProdcachetagmemforceonShift = 0
	RegisterProdcachetagpowerctrlFieldProdcachetagmemforceonMask  = 0x1
)

// GetProdcachetagmemforceon The bit is used to close clock gating of dcache tag memory. 1: close gating, 0: open clock gating.
func (r *RegisterProdcachetagpowerctrlType) GetProdcachetagmemforceon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachetagpowerctrlFieldProdcachetagmemforceonMask) != 0
}

// SetProdcachetagmemforceon The bit is used to close clock gating of dcache tag memory. 1: close gating, 0: open clock gating.
func (r *RegisterProdcachetagpowerctrlType) SetProdcachetagmemforceon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdcachetagpowerctrlFieldProdcachetagmemforceonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdcachetagpowerctrlFieldProdcachetagmemforceonMask)
	}
}

const (
	RegisterProdcachetagpowerctrlFieldProdcachetagmemforcepdShift = 1
	RegisterProdcachetagpowerctrlFieldProdcachetagmemforcepdMask  = 0x2
)

// GetProdcachetagmemforcepd The bit is used to power dcache tag memory down, 0: follow rtc_lslp_pd, 1: power down
func (r *RegisterProdcachetagpowerctrlType) GetProdcachetagmemforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachetagpowerctrlFieldProdcachetagmemforcepdMask) != 0
}

// SetProdcachetagmemforcepd The bit is used to power dcache tag memory down, 0: follow rtc_lslp_pd, 1: power down
func (r *RegisterProdcachetagpowerctrlType) SetProdcachetagmemforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdcachetagpowerctrlFieldProdcachetagmemforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdcachetagpowerctrlFieldProdcachetagmemforcepdMask)
	}
}

const (
	RegisterProdcachetagpowerctrlFieldProdcachetagmemforcepuShift = 2
	RegisterProdcachetagpowerctrlFieldProdcachetagmemforcepuMask  = 0x4
)

// GetProdcachetagmemforcepu The bit is used to power dcache tag memory down, 0: follow rtc_lslp_pd, 1: power up
func (r *RegisterProdcachetagpowerctrlType) GetProdcachetagmemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachetagpowerctrlFieldProdcachetagmemforcepuMask) != 0
}

// SetProdcachetagmemforcepu The bit is used to power dcache tag memory down, 0: follow rtc_lslp_pd, 1: power up
func (r *RegisterProdcachetagpowerctrlType) SetProdcachetagmemforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdcachetagpowerctrlFieldProdcachetagmemforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdcachetagpowerctrlFieldProdcachetagmemforcepuMask)
	}
}

// RegisterProdcachelock0addrType register description
type RegisterProdcachelock0addrType uint32

func (r *RegisterProdcachelock0addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdcachelock0addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdcachelock0addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdcachelock0addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdcachelock0addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdcachelock0addrFieldProdcachelock0addrShift = 0
	RegisterProdcachelock0addrFieldProdcachelock0addrMask  = 0xffffffff
)

// GetProdcachelock0addr The bits are used to configure the first start virtual address of data locking, which is combined with PRO_DCACHE_LOCK0_SIZE_REG
func (r *RegisterProdcachelock0addrType) GetProdcachelock0addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProdcachelock0addrFieldProdcachelock0addrMask) >> RegisterProdcachelock0addrFieldProdcachelock0addrShift)
}

// SetProdcachelock0addr The bits are used to configure the first start virtual address of data locking, which is combined with PRO_DCACHE_LOCK0_SIZE_REG
func (r *RegisterProdcachelock0addrType) SetProdcachelock0addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProdcachelock0addrFieldProdcachelock0addrMask)|(uint32(value)<<RegisterProdcachelock0addrFieldProdcachelock0addrShift))
}

// RegisterProdcachelock0sizeType register description
type RegisterProdcachelock0sizeType uint32

func (r *RegisterProdcachelock0sizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdcachelock0sizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdcachelock0sizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdcachelock0sizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdcachelock0sizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdcachelock0sizeFieldProdcachelock0sizeShift = 0
	RegisterProdcachelock0sizeFieldProdcachelock0sizeMask  = 0xffff
)

// GetProdcachelock0size The bits are used to configure the first length of data locking, which is combined with PRO_DCACHE_LOCK0_ADDR_REG
func (r *RegisterProdcachelock0sizeType) GetProdcachelock0size() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterProdcachelock0sizeFieldProdcachelock0sizeMask) >> RegisterProdcachelock0sizeFieldProdcachelock0sizeShift)
}

// SetProdcachelock0size The bits are used to configure the first length of data locking, which is combined with PRO_DCACHE_LOCK0_ADDR_REG
func (r *RegisterProdcachelock0sizeType) SetProdcachelock0size(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProdcachelock0sizeFieldProdcachelock0sizeMask)|(uint32(value)<<RegisterProdcachelock0sizeFieldProdcachelock0sizeShift))
}

// RegisterProdcachelock1addrType register description
type RegisterProdcachelock1addrType uint32

func (r *RegisterProdcachelock1addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdcachelock1addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdcachelock1addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdcachelock1addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdcachelock1addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdcachelock1addrFieldProdcachelock1addrShift = 0
	RegisterProdcachelock1addrFieldProdcachelock1addrMask  = 0xffffffff
)

// GetProdcachelock1addr The bits are used to configure the second start virtual address of data locking, which is combined with PRO_DCACHE_LOCK1_SIZE_REG
func (r *RegisterProdcachelock1addrType) GetProdcachelock1addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProdcachelock1addrFieldProdcachelock1addrMask) >> RegisterProdcachelock1addrFieldProdcachelock1addrShift)
}

// SetProdcachelock1addr The bits are used to configure the second start virtual address of data locking, which is combined with PRO_DCACHE_LOCK1_SIZE_REG
func (r *RegisterProdcachelock1addrType) SetProdcachelock1addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProdcachelock1addrFieldProdcachelock1addrMask)|(uint32(value)<<RegisterProdcachelock1addrFieldProdcachelock1addrShift))
}

// RegisterProdcachelock1sizeType register description
type RegisterProdcachelock1sizeType uint32

func (r *RegisterProdcachelock1sizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdcachelock1sizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdcachelock1sizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdcachelock1sizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdcachelock1sizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdcachelock1sizeFieldProdcachelock1sizeShift = 0
	RegisterProdcachelock1sizeFieldProdcachelock1sizeMask  = 0xffff
)

// GetProdcachelock1size The bits are used to configure the second length of data locking, which is combined with PRO_DCACHE_LOCK1_ADDR_REG
func (r *RegisterProdcachelock1sizeType) GetProdcachelock1size() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterProdcachelock1sizeFieldProdcachelock1sizeMask) >> RegisterProdcachelock1sizeFieldProdcachelock1sizeShift)
}

// SetProdcachelock1size The bits are used to configure the second length of data locking, which is combined with PRO_DCACHE_LOCK1_ADDR_REG
func (r *RegisterProdcachelock1sizeType) SetProdcachelock1size(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProdcachelock1sizeFieldProdcachelock1sizeMask)|(uint32(value)<<RegisterProdcachelock1sizeFieldProdcachelock1sizeShift))
}

// RegisterProdcachememsync0Type register description
type RegisterProdcachememsync0Type uint32

func (r *RegisterProdcachememsync0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdcachememsync0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdcachememsync0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdcachememsync0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdcachememsync0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdcachememsync0FieldProdcachememsyncaddrShift = 0
	RegisterProdcachememsync0FieldProdcachememsyncaddrMask  = 0xffffffff
)

// GetProdcachememsyncaddr The bits are used to configure the start virtual address for invalidate, flush, clean, lock and unlock operations. The manual operations will be issued if the address is validate. The auto operations will be issued if the address is invalidate. It should be combined with PRO_DCACHE_MEM_SYNC1.
func (r *RegisterProdcachememsync0Type) GetProdcachememsyncaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProdcachememsync0FieldProdcachememsyncaddrMask) >> RegisterProdcachememsync0FieldProdcachememsyncaddrShift)
}

// SetProdcachememsyncaddr The bits are used to configure the start virtual address for invalidate, flush, clean, lock and unlock operations. The manual operations will be issued if the address is validate. The auto operations will be issued if the address is invalidate. It should be combined with PRO_DCACHE_MEM_SYNC1.
func (r *RegisterProdcachememsync0Type) SetProdcachememsyncaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProdcachememsync0FieldProdcachememsyncaddrMask)|(uint32(value)<<RegisterProdcachememsync0FieldProdcachememsyncaddrShift))
}

// RegisterProdcachememsync1Type register description
type RegisterProdcachememsync1Type uint32

func (r *RegisterProdcachememsync1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdcachememsync1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdcachememsync1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdcachememsync1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdcachememsync1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdcachememsync1FieldProdcachememsyncsizeShift = 0
	RegisterProdcachememsync1FieldProdcachememsyncsizeMask  = 0x7ffff
)

// GetProdcachememsyncsize The bits are used to configure the length for invalidate, flush, clean, lock and unlock operations. The manual operations will be issued if it is validate. The auto operations will be issued if it is invalidate. It should be combined with PRO_DCACHE_MEM_SYNC0.
func (r *RegisterProdcachememsync1Type) GetProdcachememsyncsize() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProdcachememsync1FieldProdcachememsyncsizeMask) >> RegisterProdcachememsync1FieldProdcachememsyncsizeShift)
}

// SetProdcachememsyncsize The bits are used to configure the length for invalidate, flush, clean, lock and unlock operations. The manual operations will be issued if it is validate. The auto operations will be issued if it is invalidate. It should be combined with PRO_DCACHE_MEM_SYNC0.
func (r *RegisterProdcachememsync1Type) SetProdcachememsyncsize(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProdcachememsync1FieldProdcachememsyncsizeMask)|(uint32(value)<<RegisterProdcachememsync1FieldProdcachememsyncsizeShift))
}

// RegisterProdcachepreloadaddrType register description
type RegisterProdcachepreloadaddrType uint32

func (r *RegisterProdcachepreloadaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdcachepreloadaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdcachepreloadaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdcachepreloadaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdcachepreloadaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdcachepreloadaddrFieldProdcachepreloadaddrShift = 0
	RegisterProdcachepreloadaddrFieldProdcachepreloadaddrMask  = 0xffffffff
)

// GetProdcachepreloadaddr The bits are used to configure the start virtual address for manual pre-load operation. It should be combined with PRO_DCACHE_PRELOAD_SIZE_REG.
func (r *RegisterProdcachepreloadaddrType) GetProdcachepreloadaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProdcachepreloadaddrFieldProdcachepreloadaddrMask) >> RegisterProdcachepreloadaddrFieldProdcachepreloadaddrShift)
}

// SetProdcachepreloadaddr The bits are used to configure the start virtual address for manual pre-load operation. It should be combined with PRO_DCACHE_PRELOAD_SIZE_REG.
func (r *RegisterProdcachepreloadaddrType) SetProdcachepreloadaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProdcachepreloadaddrFieldProdcachepreloadaddrMask)|(uint32(value)<<RegisterProdcachepreloadaddrFieldProdcachepreloadaddrShift))
}

// RegisterProdcachepreloadsizeType register description
type RegisterProdcachepreloadsizeType uint32

func (r *RegisterProdcachepreloadsizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdcachepreloadsizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdcachepreloadsizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdcachepreloadsizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdcachepreloadsizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdcachepreloadsizeFieldProdcachepreloadsizeShift = 0
	RegisterProdcachepreloadsizeFieldProdcachepreloadsizeMask  = 0x3ff
)

// GetProdcachepreloadsize The bits are used to configure the length for manual pre-load operation. It should be combined with PRO_DCACHE_PRELOAD_ADDR_REG..
func (r *RegisterProdcachepreloadsizeType) GetProdcachepreloadsize() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterProdcachepreloadsizeFieldProdcachepreloadsizeMask) >> RegisterProdcachepreloadsizeFieldProdcachepreloadsizeShift)
}

// SetProdcachepreloadsize The bits are used to configure the length for manual pre-load operation. It should be combined with PRO_DCACHE_PRELOAD_ADDR_REG..
func (r *RegisterProdcachepreloadsizeType) SetProdcachepreloadsize(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProdcachepreloadsizeFieldProdcachepreloadsizeMask)|(uint32(value)<<RegisterProdcachepreloadsizeFieldProdcachepreloadsizeShift))
}

const (
	RegisterProdcachepreloadsizeFieldProdcachepreloadorderShift = 10
	RegisterProdcachepreloadsizeFieldProdcachepreloadorderMask  = 0x400
)

// GetProdcachepreloadorder The bits are used to configure the direction of manual pre-load operation. 1: descending, 0: ascending.
func (r *RegisterProdcachepreloadsizeType) GetProdcachepreloadorder() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachepreloadsizeFieldProdcachepreloadorderMask) != 0
}

// SetProdcachepreloadorder The bits are used to configure the direction of manual pre-load operation. 1: descending, 0: ascending.
func (r *RegisterProdcachepreloadsizeType) SetProdcachepreloadorder(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdcachepreloadsizeFieldProdcachepreloadorderMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdcachepreloadsizeFieldProdcachepreloadorderMask)
	}
}

// RegisterProdcacheautoloadcfgType register description
type RegisterProdcacheautoloadcfgType uint32

func (r *RegisterProdcacheautoloadcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdcacheautoloadcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdcacheautoloadcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdcacheautoloadcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdcacheautoloadcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdcacheautoloadcfgFieldProdcacheautoloadmodeShift = 0
	RegisterProdcacheautoloadcfgFieldProdcacheautoloadmodeMask  = 0x1
)

// GetProdcacheautoloadmode Reserved.
func (r *RegisterProdcacheautoloadcfgType) GetProdcacheautoloadmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcacheautoloadcfgFieldProdcacheautoloadmodeMask) != 0
}

// SetProdcacheautoloadmode Reserved.
func (r *RegisterProdcacheautoloadcfgType) SetProdcacheautoloadmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdcacheautoloadcfgFieldProdcacheautoloadmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdcacheautoloadcfgFieldProdcacheautoloadmodeMask)
	}
}

const (
	RegisterProdcacheautoloadcfgFieldProdcacheautoloadstepShift = 1
	RegisterProdcacheautoloadcfgFieldProdcacheautoloadstepMask  = 0x6
)

// GetProdcacheautoloadstep Reserved.
func (r *RegisterProdcacheautoloadcfgType) GetProdcacheautoloadstep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProdcacheautoloadcfgFieldProdcacheautoloadstepMask) >> RegisterProdcacheautoloadcfgFieldProdcacheautoloadstepShift)
}

// SetProdcacheautoloadstep Reserved.
func (r *RegisterProdcacheautoloadcfgType) SetProdcacheautoloadstep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProdcacheautoloadcfgFieldProdcacheautoloadstepMask)|(uint32(value)<<RegisterProdcacheautoloadcfgFieldProdcacheautoloadstepShift))
}

const (
	RegisterProdcacheautoloadcfgFieldProdcacheautoloadorderShift = 3
	RegisterProdcacheautoloadcfgFieldProdcacheautoloadorderMask  = 0x8
)

// GetProdcacheautoloadorder The bits are used to configure the direction of conditional pre-load operation. 1: descending, 0: ascending.
func (r *RegisterProdcacheautoloadcfgType) GetProdcacheautoloadorder() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcacheautoloadcfgFieldProdcacheautoloadorderMask) != 0
}

// SetProdcacheautoloadorder The bits are used to configure the direction of conditional pre-load operation. 1: descending, 0: ascending.
func (r *RegisterProdcacheautoloadcfgType) SetProdcacheautoloadorder(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdcacheautoloadcfgFieldProdcacheautoloadorderMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdcacheautoloadcfgFieldProdcacheautoloadorderMask)
	}
}

const (
	RegisterProdcacheautoloadcfgFieldProdcacheautoloadrqstShift = 4
	RegisterProdcacheautoloadcfgFieldProdcacheautoloadrqstMask  = 0x30
)

// GetProdcacheautoloadrqst The bits are used to configure trigger conditions for conditional pre-load. 0/3: cache miss, 1: cache hit, 2: both cache miss and hit.
func (r *RegisterProdcacheautoloadcfgType) GetProdcacheautoloadrqst() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProdcacheautoloadcfgFieldProdcacheautoloadrqstMask) >> RegisterProdcacheautoloadcfgFieldProdcacheautoloadrqstShift)
}

// SetProdcacheautoloadrqst The bits are used to configure trigger conditions for conditional pre-load. 0/3: cache miss, 1: cache hit, 2: both cache miss and hit.
func (r *RegisterProdcacheautoloadcfgType) SetProdcacheautoloadrqst(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProdcacheautoloadcfgFieldProdcacheautoloadrqstMask)|(uint32(value)<<RegisterProdcacheautoloadcfgFieldProdcacheautoloadrqstShift))
}

const (
	RegisterProdcacheautoloadcfgFieldProdcacheautoloadsizeShift = 6
	RegisterProdcacheautoloadcfgFieldProdcacheautoloadsizeMask  = 0xc0
)

// GetProdcacheautoloadsize The bits are used to configure the numbers of the cache block for the issuing conditional pre-load operation.
func (r *RegisterProdcacheautoloadcfgType) GetProdcacheautoloadsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProdcacheautoloadcfgFieldProdcacheautoloadsizeMask) >> RegisterProdcacheautoloadcfgFieldProdcacheautoloadsizeShift)
}

// SetProdcacheautoloadsize The bits are used to configure the numbers of the cache block for the issuing conditional pre-load operation.
func (r *RegisterProdcacheautoloadcfgType) SetProdcacheautoloadsize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProdcacheautoloadcfgFieldProdcacheautoloadsizeMask)|(uint32(value)<<RegisterProdcacheautoloadcfgFieldProdcacheautoloadsizeShift))
}

const (
	RegisterProdcacheautoloadcfgFieldProdcacheautoloadsct0enaShift = 8
	RegisterProdcacheautoloadcfgFieldProdcacheautoloadsct0enaMask  = 0x100
)

// GetProdcacheautoloadsct0ena The bits are used to enable the second section for conditional pre-load operation.
func (r *RegisterProdcacheautoloadcfgType) GetProdcacheautoloadsct0ena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcacheautoloadcfgFieldProdcacheautoloadsct0enaMask) != 0
}

// SetProdcacheautoloadsct0ena The bits are used to enable the second section for conditional pre-load operation.
func (r *RegisterProdcacheautoloadcfgType) SetProdcacheautoloadsct0ena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdcacheautoloadcfgFieldProdcacheautoloadsct0enaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdcacheautoloadcfgFieldProdcacheautoloadsct0enaMask)
	}
}

const (
	RegisterProdcacheautoloadcfgFieldProdcacheautoloadsct1enaShift = 9
	RegisterProdcacheautoloadcfgFieldProdcacheautoloadsct1enaMask  = 0x200
)

// GetProdcacheautoloadsct1ena The bits are used to enable the first section for conditional pre-load operation.
func (r *RegisterProdcacheautoloadcfgType) GetProdcacheautoloadsct1ena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcacheautoloadcfgFieldProdcacheautoloadsct1enaMask) != 0
}

// SetProdcacheautoloadsct1ena The bits are used to enable the first section for conditional pre-load operation.
func (r *RegisterProdcacheautoloadcfgType) SetProdcacheautoloadsct1ena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdcacheautoloadcfgFieldProdcacheautoloadsct1enaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdcacheautoloadcfgFieldProdcacheautoloadsct1enaMask)
	}
}

// RegisterProdcacheautoloadsection0addrType register description
type RegisterProdcacheautoloadsection0addrType uint32

func (r *RegisterProdcacheautoloadsection0addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdcacheautoloadsection0addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdcacheautoloadsection0addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdcacheautoloadsection0addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdcacheautoloadsection0addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdcacheautoloadsection0addrFieldProdcacheautoloadsct0addrShift = 0
	RegisterProdcacheautoloadsection0addrFieldProdcacheautoloadsct0addrMask  = 0xffffffff
)

// GetProdcacheautoloadsct0addr The bits are used to configure the start virtual address of the first section for conditional pre-load operation. It should be combined with pro_dcache_autoload_sct0_ena.
func (r *RegisterProdcacheautoloadsection0addrType) GetProdcacheautoloadsct0addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProdcacheautoloadsection0addrFieldProdcacheautoloadsct0addrMask) >> RegisterProdcacheautoloadsection0addrFieldProdcacheautoloadsct0addrShift)
}

// SetProdcacheautoloadsct0addr The bits are used to configure the start virtual address of the first section for conditional pre-load operation. It should be combined with pro_dcache_autoload_sct0_ena.
func (r *RegisterProdcacheautoloadsection0addrType) SetProdcacheautoloadsct0addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProdcacheautoloadsection0addrFieldProdcacheautoloadsct0addrMask)|(uint32(value)<<RegisterProdcacheautoloadsection0addrFieldProdcacheautoloadsct0addrShift))
}

// RegisterProdcacheautoloadsection0sizeType register description
type RegisterProdcacheautoloadsection0sizeType uint32

func (r *RegisterProdcacheautoloadsection0sizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdcacheautoloadsection0sizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdcacheautoloadsection0sizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdcacheautoloadsection0sizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdcacheautoloadsection0sizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdcacheautoloadsection0sizeFieldProdcacheautoloadsct0sizeShift = 0
	RegisterProdcacheautoloadsection0sizeFieldProdcacheautoloadsct0sizeMask  = 0xffffff
)

// GetProdcacheautoloadsct0size The bits are used to configure the length of the first section for conditional pre-load operation. It should be combined with pro_dcache_autoload_sct0_ena.
func (r *RegisterProdcacheautoloadsection0sizeType) GetProdcacheautoloadsct0size() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProdcacheautoloadsection0sizeFieldProdcacheautoloadsct0sizeMask) >> RegisterProdcacheautoloadsection0sizeFieldProdcacheautoloadsct0sizeShift)
}

// SetProdcacheautoloadsct0size The bits are used to configure the length of the first section for conditional pre-load operation. It should be combined with pro_dcache_autoload_sct0_ena.
func (r *RegisterProdcacheautoloadsection0sizeType) SetProdcacheautoloadsct0size(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProdcacheautoloadsection0sizeFieldProdcacheautoloadsct0sizeMask)|(uint32(value)<<RegisterProdcacheautoloadsection0sizeFieldProdcacheautoloadsct0sizeShift))
}

// RegisterProdcacheautoloadsection1addrType register description
type RegisterProdcacheautoloadsection1addrType uint32

func (r *RegisterProdcacheautoloadsection1addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdcacheautoloadsection1addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdcacheautoloadsection1addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdcacheautoloadsection1addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdcacheautoloadsection1addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdcacheautoloadsection1addrFieldProdcacheautoloadsct1addrShift = 0
	RegisterProdcacheautoloadsection1addrFieldProdcacheautoloadsct1addrMask  = 0xffffffff
)

// GetProdcacheautoloadsct1addr The bits are used to configure the start virtual address of the second section for conditional pre-load operation. It should be combined with pro_dcache_autoload_sct1_ena.
func (r *RegisterProdcacheautoloadsection1addrType) GetProdcacheautoloadsct1addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProdcacheautoloadsection1addrFieldProdcacheautoloadsct1addrMask) >> RegisterProdcacheautoloadsection1addrFieldProdcacheautoloadsct1addrShift)
}

// SetProdcacheautoloadsct1addr The bits are used to configure the start virtual address of the second section for conditional pre-load operation. It should be combined with pro_dcache_autoload_sct1_ena.
func (r *RegisterProdcacheautoloadsection1addrType) SetProdcacheautoloadsct1addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProdcacheautoloadsection1addrFieldProdcacheautoloadsct1addrMask)|(uint32(value)<<RegisterProdcacheautoloadsection1addrFieldProdcacheautoloadsct1addrShift))
}

// RegisterProdcacheautoloadsection1sizeType register description
type RegisterProdcacheautoloadsection1sizeType uint32

func (r *RegisterProdcacheautoloadsection1sizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdcacheautoloadsection1sizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdcacheautoloadsection1sizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdcacheautoloadsection1sizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdcacheautoloadsection1sizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdcacheautoloadsection1sizeFieldProdcacheautoloadsct1sizeShift = 0
	RegisterProdcacheautoloadsection1sizeFieldProdcacheautoloadsct1sizeMask  = 0xffffff
)

// GetProdcacheautoloadsct1size The bits are used to configure the length of the second section for conditional pre-load operation. It should be combined with pro_dcache_autoload_sct1_ena.
func (r *RegisterProdcacheautoloadsection1sizeType) GetProdcacheautoloadsct1size() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProdcacheautoloadsection1sizeFieldProdcacheautoloadsct1sizeMask) >> RegisterProdcacheautoloadsection1sizeFieldProdcacheautoloadsct1sizeShift)
}

// SetProdcacheautoloadsct1size The bits are used to configure the length of the second section for conditional pre-load operation. It should be combined with pro_dcache_autoload_sct1_ena.
func (r *RegisterProdcacheautoloadsection1sizeType) SetProdcacheautoloadsct1size(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProdcacheautoloadsection1sizeFieldProdcacheautoloadsct1sizeMask)|(uint32(value)<<RegisterProdcacheautoloadsection1sizeFieldProdcacheautoloadsct1sizeShift))
}

// RegisterProicachectrlType register description
type RegisterProicachectrlType uint32

func (r *RegisterProicachectrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProicachectrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProicachectrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProicachectrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProicachectrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProicachectrlFieldProicacheenableShift = 0
	RegisterProicachectrlFieldProicacheenableMask  = 0x1
)

// GetProicacheenable The bit is used to activate the data cache. 0: disable, 1: enable
func (r *RegisterProicachectrlType) GetProicacheenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProicachectrlFieldProicacheenableMask) != 0
}

// SetProicacheenable The bit is used to activate the data cache. 0: disable, 1: enable
func (r *RegisterProicachectrlType) SetProicacheenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProicachectrlFieldProicacheenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProicachectrlFieldProicacheenableMask)
	}
}

const (
	RegisterProicachectrlFieldProicachesetsizemodeShift = 2
	RegisterProicachectrlFieldProicachesetsizemodeMask  = 0x4
)

// GetProicachesetsizemode The bit is used to configure cache memory size.0: 8KB, 1: 16KB
func (r *RegisterProicachectrlType) GetProicachesetsizemode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProicachectrlFieldProicachesetsizemodeMask) != 0
}

// SetProicachesetsizemode The bit is used to configure cache memory size.0: 8KB, 1: 16KB
func (r *RegisterProicachectrlType) SetProicachesetsizemode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProicachectrlFieldProicachesetsizemodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProicachectrlFieldProicachesetsizemodeMask)
	}
}

const (
	RegisterProicachectrlFieldProicacheblocksizemodeShift = 3
	RegisterProicachectrlFieldProicacheblocksizemodeMask  = 0x8
)

// GetProicacheblocksizemode The bit is used to configure cache block size.0: 16 bytes, 1: 32 bytes
func (r *RegisterProicachectrlType) GetProicacheblocksizemode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProicachectrlFieldProicacheblocksizemodeMask) != 0
}

// SetProicacheblocksizemode The bit is used to configure cache block size.0: 16 bytes, 1: 32 bytes
func (r *RegisterProicachectrlType) SetProicacheblocksizemode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProicachectrlFieldProicacheblocksizemodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProicachectrlFieldProicacheblocksizemodeMask)
	}
}

const (
	RegisterProicachectrlFieldProicacheinvalidateenaShift = 8
	RegisterProicachectrlFieldProicacheinvalidateenaMask  = 0x100
)

// GetProicacheinvalidateena The bit is used to enable invalidate operation. It will be cleared by hardware after invalidate operation done.
func (r *RegisterProicachectrlType) GetProicacheinvalidateena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProicachectrlFieldProicacheinvalidateenaMask) != 0
}

// SetProicacheinvalidateena The bit is used to enable invalidate operation. It will be cleared by hardware after invalidate operation done.
func (r *RegisterProicachectrlType) SetProicacheinvalidateena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProicachectrlFieldProicacheinvalidateenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProicachectrlFieldProicacheinvalidateenaMask)
	}
}

const (
	RegisterProicachectrlFieldProicacheinvalidatedoneShift = 9
	RegisterProicachectrlFieldProicacheinvalidatedoneMask  = 0x200
)

// GetProicacheinvalidatedone The bit is used to indicate invalidate operation is finished.
func (r *RegisterProicachectrlType) GetProicacheinvalidatedone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProicachectrlFieldProicacheinvalidatedoneMask) != 0
}

const (
	RegisterProicachectrlFieldProicachelock0enShift = 14
	RegisterProicachectrlFieldProicachelock0enMask  = 0x4000
)

// GetProicachelock0en The bit is used to enable pre-lock operation which is combined with PRO_ICACHE_LOCK0_ADDR_REG and PRO_ICACHE_LOCK0_SIZE_REG.
func (r *RegisterProicachectrlType) GetProicachelock0en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProicachectrlFieldProicachelock0enMask) != 0
}

// SetProicachelock0en The bit is used to enable pre-lock operation which is combined with PRO_ICACHE_LOCK0_ADDR_REG and PRO_ICACHE_LOCK0_SIZE_REG.
func (r *RegisterProicachectrlType) SetProicachelock0en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProicachectrlFieldProicachelock0enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProicachectrlFieldProicachelock0enMask)
	}
}

const (
	RegisterProicachectrlFieldProicachelock1enShift = 15
	RegisterProicachectrlFieldProicachelock1enMask  = 0x8000
)

// GetProicachelock1en The bit is used to enable pre-lock operation which is combined with PRO_ICACHE_LOCK1_ADDR_REG and PRO_ICACHE_LOCK1_SIZE_REG.
func (r *RegisterProicachectrlType) GetProicachelock1en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProicachectrlFieldProicachelock1enMask) != 0
}

// SetProicachelock1en The bit is used to enable pre-lock operation which is combined with PRO_ICACHE_LOCK1_ADDR_REG and PRO_ICACHE_LOCK1_SIZE_REG.
func (r *RegisterProicachectrlType) SetProicachelock1en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProicachectrlFieldProicachelock1enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProicachectrlFieldProicachelock1enMask)
	}
}

const (
	RegisterProicachectrlFieldProicacheautoloadenaShift = 18
	RegisterProicachectrlFieldProicacheautoloadenaMask  = 0x40000
)

// GetProicacheautoloadena The bit is used to enable and disable conditional-preload operation. It is combined with pre_dcache_autoload_done. 1: enable, 0: disable.
func (r *RegisterProicachectrlType) GetProicacheautoloadena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProicachectrlFieldProicacheautoloadenaMask) != 0
}

// SetProicacheautoloadena The bit is used to enable and disable conditional-preload operation. It is combined with pre_dcache_autoload_done. 1: enable, 0: disable.
func (r *RegisterProicachectrlType) SetProicacheautoloadena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProicachectrlFieldProicacheautoloadenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProicachectrlFieldProicacheautoloadenaMask)
	}
}

const (
	RegisterProicachectrlFieldProicacheautoloaddoneShift = 19
	RegisterProicachectrlFieldProicacheautoloaddoneMask  = 0x80000
)

// GetProicacheautoloaddone The bit is used to indicate conditional-preload operation is finished.
func (r *RegisterProicachectrlType) GetProicacheautoloaddone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProicachectrlFieldProicacheautoloaddoneMask) != 0
}

const (
	RegisterProicachectrlFieldProicachepreloadenaShift = 20
	RegisterProicachectrlFieldProicachepreloadenaMask  = 0x100000
)

// GetProicachepreloadena The bit is used to enable preload operation. It will be cleared by hardware after preload operation done.
func (r *RegisterProicachectrlType) GetProicachepreloadena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProicachectrlFieldProicachepreloadenaMask) != 0
}

// SetProicachepreloadena The bit is used to enable preload operation. It will be cleared by hardware after preload operation done.
func (r *RegisterProicachectrlType) SetProicachepreloadena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProicachectrlFieldProicachepreloadenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProicachectrlFieldProicachepreloadenaMask)
	}
}

const (
	RegisterProicachectrlFieldProicachepreloaddoneShift = 21
	RegisterProicachectrlFieldProicachepreloaddoneMask  = 0x200000
)

// GetProicachepreloaddone The bit is used to indicate preload operation is finished.
func (r *RegisterProicachectrlType) GetProicachepreloaddone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProicachectrlFieldProicachepreloaddoneMask) != 0
}

const (
	RegisterProicachectrlFieldProicacheunlockenaShift = 22
	RegisterProicachectrlFieldProicacheunlockenaMask  = 0x400000
)

// GetProicacheunlockena The bit is used to enable unlock operation. It will be cleared by hardware after unlock operation done.
func (r *RegisterProicachectrlType) GetProicacheunlockena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProicachectrlFieldProicacheunlockenaMask) != 0
}

// SetProicacheunlockena The bit is used to enable unlock operation. It will be cleared by hardware after unlock operation done.
func (r *RegisterProicachectrlType) SetProicacheunlockena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProicachectrlFieldProicacheunlockenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProicachectrlFieldProicacheunlockenaMask)
	}
}

const (
	RegisterProicachectrlFieldProicacheunlockdoneShift = 23
	RegisterProicachectrlFieldProicacheunlockdoneMask  = 0x800000
)

// GetProicacheunlockdone The bit is used to indicate unlock operation is finished.
func (r *RegisterProicachectrlType) GetProicacheunlockdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProicachectrlFieldProicacheunlockdoneMask) != 0
}

const (
	RegisterProicachectrlFieldProicachelockenaShift = 24
	RegisterProicachectrlFieldProicachelockenaMask  = 0x1000000
)

// GetProicachelockena The bit is used to enable lock operation. It will be cleared by hardware after lock operation done.
func (r *RegisterProicachectrlType) GetProicachelockena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProicachectrlFieldProicachelockenaMask) != 0
}

// SetProicachelockena The bit is used to enable lock operation. It will be cleared by hardware after lock operation done.
func (r *RegisterProicachectrlType) SetProicachelockena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProicachectrlFieldProicachelockenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProicachectrlFieldProicachelockenaMask)
	}
}

const (
	RegisterProicachectrlFieldProicachelockdoneShift = 25
	RegisterProicachectrlFieldProicachelockdoneMask  = 0x2000000
)

// GetProicachelockdone The bit is used to indicate lock operation is finished.
func (r *RegisterProicachectrlType) GetProicachelockdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProicachectrlFieldProicachelockdoneMask) != 0
}

// RegisterProicachectrl1Type register description
type RegisterProicachectrl1Type uint32

func (r *RegisterProicachectrl1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProicachectrl1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProicachectrl1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProicachectrl1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProicachectrl1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProicachectrl1FieldProicachemaskbus0Shift = 0
	RegisterProicachectrl1FieldProicachemaskbus0Mask  = 0x1
)

// GetProicachemaskbus0 The bit is used to disable ibus0, 0: enable, 1: disable
func (r *RegisterProicachectrl1Type) GetProicachemaskbus0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProicachectrl1FieldProicachemaskbus0Mask) != 0
}

// SetProicachemaskbus0 The bit is used to disable ibus0, 0: enable, 1: disable
func (r *RegisterProicachectrl1Type) SetProicachemaskbus0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProicachectrl1FieldProicachemaskbus0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProicachectrl1FieldProicachemaskbus0Mask)
	}
}

const (
	RegisterProicachectrl1FieldProicachemaskbus1Shift = 1
	RegisterProicachectrl1FieldProicachemaskbus1Mask  = 0x2
)

// GetProicachemaskbus1 The bit is used to disable ibus1, 0: enable, 1: disable
func (r *RegisterProicachectrl1Type) GetProicachemaskbus1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProicachectrl1FieldProicachemaskbus1Mask) != 0
}

// SetProicachemaskbus1 The bit is used to disable ibus1, 0: enable, 1: disable
func (r *RegisterProicachectrl1Type) SetProicachemaskbus1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProicachectrl1FieldProicachemaskbus1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProicachectrl1FieldProicachemaskbus1Mask)
	}
}

const (
	RegisterProicachectrl1FieldProicachemaskbus2Shift = 2
	RegisterProicachectrl1FieldProicachemaskbus2Mask  = 0x4
)

// GetProicachemaskbus2 The bit is used to disable ibus2, 0: enable, 1: disable
func (r *RegisterProicachectrl1Type) GetProicachemaskbus2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProicachectrl1FieldProicachemaskbus2Mask) != 0
}

// SetProicachemaskbus2 The bit is used to disable ibus2, 0: enable, 1: disable
func (r *RegisterProicachectrl1Type) SetProicachemaskbus2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProicachectrl1FieldProicachemaskbus2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProicachectrl1FieldProicachemaskbus2Mask)
	}
}

// RegisterProicachetagpowerctrlType register description
type RegisterProicachetagpowerctrlType uint32

func (r *RegisterProicachetagpowerctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProicachetagpowerctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProicachetagpowerctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProicachetagpowerctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProicachetagpowerctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProicachetagpowerctrlFieldProicachetagmemforceonShift = 0
	RegisterProicachetagpowerctrlFieldProicachetagmemforceonMask  = 0x1
)

// GetProicachetagmemforceon The bit is used to close clock gating of icache tag memory. 1: close gating, 0: open clock gating.
func (r *RegisterProicachetagpowerctrlType) GetProicachetagmemforceon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProicachetagpowerctrlFieldProicachetagmemforceonMask) != 0
}

// SetProicachetagmemforceon The bit is used to close clock gating of icache tag memory. 1: close gating, 0: open clock gating.
func (r *RegisterProicachetagpowerctrlType) SetProicachetagmemforceon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProicachetagpowerctrlFieldProicachetagmemforceonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProicachetagpowerctrlFieldProicachetagmemforceonMask)
	}
}

const (
	RegisterProicachetagpowerctrlFieldProicachetagmemforcepdShift = 1
	RegisterProicachetagpowerctrlFieldProicachetagmemforcepdMask  = 0x2
)

// GetProicachetagmemforcepd The bit is used to power icache tag memory down, 0: follow rtc_lslp, 1: power down
func (r *RegisterProicachetagpowerctrlType) GetProicachetagmemforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProicachetagpowerctrlFieldProicachetagmemforcepdMask) != 0
}

// SetProicachetagmemforcepd The bit is used to power icache tag memory down, 0: follow rtc_lslp, 1: power down
func (r *RegisterProicachetagpowerctrlType) SetProicachetagmemforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProicachetagpowerctrlFieldProicachetagmemforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProicachetagpowerctrlFieldProicachetagmemforcepdMask)
	}
}

const (
	RegisterProicachetagpowerctrlFieldProicachetagmemforcepuShift = 2
	RegisterProicachetagpowerctrlFieldProicachetagmemforcepuMask  = 0x4
)

// GetProicachetagmemforcepu The bit is used to power icache tag memory down, 0: follow rtc_lslp, 1: power up
func (r *RegisterProicachetagpowerctrlType) GetProicachetagmemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProicachetagpowerctrlFieldProicachetagmemforcepuMask) != 0
}

// SetProicachetagmemforcepu The bit is used to power icache tag memory down, 0: follow rtc_lslp, 1: power up
func (r *RegisterProicachetagpowerctrlType) SetProicachetagmemforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProicachetagpowerctrlFieldProicachetagmemforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProicachetagpowerctrlFieldProicachetagmemforcepuMask)
	}
}

// RegisterProicachelock0addrType register description
type RegisterProicachelock0addrType uint32

func (r *RegisterProicachelock0addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProicachelock0addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProicachelock0addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProicachelock0addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProicachelock0addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProicachelock0addrFieldProicachelock0addrShift = 0
	RegisterProicachelock0addrFieldProicachelock0addrMask  = 0xffffffff
)

// GetProicachelock0addr The bits are used to configure the first start virtual address of data locking, which is combined with PRO_ICACHE_LOCK0_SIZE_REG
func (r *RegisterProicachelock0addrType) GetProicachelock0addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProicachelock0addrFieldProicachelock0addrMask) >> RegisterProicachelock0addrFieldProicachelock0addrShift)
}

// SetProicachelock0addr The bits are used to configure the first start virtual address of data locking, which is combined with PRO_ICACHE_LOCK0_SIZE_REG
func (r *RegisterProicachelock0addrType) SetProicachelock0addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProicachelock0addrFieldProicachelock0addrMask)|(uint32(value)<<RegisterProicachelock0addrFieldProicachelock0addrShift))
}

// RegisterProicachelock0sizeType register description
type RegisterProicachelock0sizeType uint32

func (r *RegisterProicachelock0sizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProicachelock0sizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProicachelock0sizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProicachelock0sizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProicachelock0sizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProicachelock0sizeFieldProicachelock0sizeShift = 0
	RegisterProicachelock0sizeFieldProicachelock0sizeMask  = 0xffff
)

// GetProicachelock0size The bits are used to configure the first length of data locking, which is combined with PRO_ICACHE_LOCK0_ADDR_REG
func (r *RegisterProicachelock0sizeType) GetProicachelock0size() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterProicachelock0sizeFieldProicachelock0sizeMask) >> RegisterProicachelock0sizeFieldProicachelock0sizeShift)
}

// SetProicachelock0size The bits are used to configure the first length of data locking, which is combined with PRO_ICACHE_LOCK0_ADDR_REG
func (r *RegisterProicachelock0sizeType) SetProicachelock0size(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProicachelock0sizeFieldProicachelock0sizeMask)|(uint32(value)<<RegisterProicachelock0sizeFieldProicachelock0sizeShift))
}

// RegisterProicachelock1addrType register description
type RegisterProicachelock1addrType uint32

func (r *RegisterProicachelock1addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProicachelock1addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProicachelock1addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProicachelock1addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProicachelock1addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProicachelock1addrFieldProicachelock1addrShift = 0
	RegisterProicachelock1addrFieldProicachelock1addrMask  = 0xffffffff
)

// GetProicachelock1addr The bits are used to configure the second start virtual address of data locking, which is combined with PRO_ICACHE_LOCK1_SIZE_REG
func (r *RegisterProicachelock1addrType) GetProicachelock1addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProicachelock1addrFieldProicachelock1addrMask) >> RegisterProicachelock1addrFieldProicachelock1addrShift)
}

// SetProicachelock1addr The bits are used to configure the second start virtual address of data locking, which is combined with PRO_ICACHE_LOCK1_SIZE_REG
func (r *RegisterProicachelock1addrType) SetProicachelock1addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProicachelock1addrFieldProicachelock1addrMask)|(uint32(value)<<RegisterProicachelock1addrFieldProicachelock1addrShift))
}

// RegisterProicachelock1sizeType register description
type RegisterProicachelock1sizeType uint32

func (r *RegisterProicachelock1sizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProicachelock1sizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProicachelock1sizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProicachelock1sizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProicachelock1sizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProicachelock1sizeFieldProicachelock1sizeShift = 0
	RegisterProicachelock1sizeFieldProicachelock1sizeMask  = 0xffff
)

// GetProicachelock1size The bits are used to configure the second length of data locking, which is combined with PRO_ICACHE_LOCK1_ADDR_REG
func (r *RegisterProicachelock1sizeType) GetProicachelock1size() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterProicachelock1sizeFieldProicachelock1sizeMask) >> RegisterProicachelock1sizeFieldProicachelock1sizeShift)
}

// SetProicachelock1size The bits are used to configure the second length of data locking, which is combined with PRO_ICACHE_LOCK1_ADDR_REG
func (r *RegisterProicachelock1sizeType) SetProicachelock1size(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProicachelock1sizeFieldProicachelock1sizeMask)|(uint32(value)<<RegisterProicachelock1sizeFieldProicachelock1sizeShift))
}

// RegisterProicachememsync0Type register description
type RegisterProicachememsync0Type uint32

func (r *RegisterProicachememsync0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProicachememsync0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProicachememsync0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProicachememsync0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProicachememsync0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProicachememsync0FieldProicachememsyncaddrShift = 0
	RegisterProicachememsync0FieldProicachememsyncaddrMask  = 0xffffffff
)

// GetProicachememsyncaddr The bits are used to configure the start virtual address for invalidate, flush, clean, lock and unlock operations. The manual operations will be issued if the address is validate. The auto operations will be issued if the address is invalidate. It should be combined with PRO_ICACHE_MEM_SYNC1.
func (r *RegisterProicachememsync0Type) GetProicachememsyncaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProicachememsync0FieldProicachememsyncaddrMask) >> RegisterProicachememsync0FieldProicachememsyncaddrShift)
}

// SetProicachememsyncaddr The bits are used to configure the start virtual address for invalidate, flush, clean, lock and unlock operations. The manual operations will be issued if the address is validate. The auto operations will be issued if the address is invalidate. It should be combined with PRO_ICACHE_MEM_SYNC1.
func (r *RegisterProicachememsync0Type) SetProicachememsyncaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProicachememsync0FieldProicachememsyncaddrMask)|(uint32(value)<<RegisterProicachememsync0FieldProicachememsyncaddrShift))
}

// RegisterProicachememsync1Type register description
type RegisterProicachememsync1Type uint32

func (r *RegisterProicachememsync1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProicachememsync1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProicachememsync1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProicachememsync1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProicachememsync1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProicachememsync1FieldProicachememsyncsizeShift = 0
	RegisterProicachememsync1FieldProicachememsyncsizeMask  = 0x7ffff
)

// GetProicachememsyncsize The bits are used to configure the length for invalidate, flush, clean, lock and unlock operations. The manual operations will be issued if it is validate. The auto operations will be issued if it is invalidate. It should be combined with PRO_ICACHE_MEM_SYNC0.
func (r *RegisterProicachememsync1Type) GetProicachememsyncsize() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProicachememsync1FieldProicachememsyncsizeMask) >> RegisterProicachememsync1FieldProicachememsyncsizeShift)
}

// SetProicachememsyncsize The bits are used to configure the length for invalidate, flush, clean, lock and unlock operations. The manual operations will be issued if it is validate. The auto operations will be issued if it is invalidate. It should be combined with PRO_ICACHE_MEM_SYNC0.
func (r *RegisterProicachememsync1Type) SetProicachememsyncsize(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProicachememsync1FieldProicachememsyncsizeMask)|(uint32(value)<<RegisterProicachememsync1FieldProicachememsyncsizeShift))
}

// RegisterProicachepreloadaddrType register description
type RegisterProicachepreloadaddrType uint32

func (r *RegisterProicachepreloadaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProicachepreloadaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProicachepreloadaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProicachepreloadaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProicachepreloadaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProicachepreloadaddrFieldProicachepreloadaddrShift = 0
	RegisterProicachepreloadaddrFieldProicachepreloadaddrMask  = 0xffffffff
)

// GetProicachepreloadaddr The bits are used to configure the start virtual address for manual pre-load operation. It should be combined with PRO_ICACHE_PRELOAD_SIZE_REG.
func (r *RegisterProicachepreloadaddrType) GetProicachepreloadaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProicachepreloadaddrFieldProicachepreloadaddrMask) >> RegisterProicachepreloadaddrFieldProicachepreloadaddrShift)
}

// SetProicachepreloadaddr The bits are used to configure the start virtual address for manual pre-load operation. It should be combined with PRO_ICACHE_PRELOAD_SIZE_REG.
func (r *RegisterProicachepreloadaddrType) SetProicachepreloadaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProicachepreloadaddrFieldProicachepreloadaddrMask)|(uint32(value)<<RegisterProicachepreloadaddrFieldProicachepreloadaddrShift))
}

// RegisterProicachepreloadsizeType register description
type RegisterProicachepreloadsizeType uint32

func (r *RegisterProicachepreloadsizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProicachepreloadsizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProicachepreloadsizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProicachepreloadsizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProicachepreloadsizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProicachepreloadsizeFieldProicachepreloadsizeShift = 0
	RegisterProicachepreloadsizeFieldProicachepreloadsizeMask  = 0x3ff
)

// GetProicachepreloadsize The bits are used to configure the length for manual pre-load operation. It should be combined with PRO_ICACHE_PRELOAD_ADDR_REG..
func (r *RegisterProicachepreloadsizeType) GetProicachepreloadsize() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterProicachepreloadsizeFieldProicachepreloadsizeMask) >> RegisterProicachepreloadsizeFieldProicachepreloadsizeShift)
}

// SetProicachepreloadsize The bits are used to configure the length for manual pre-load operation. It should be combined with PRO_ICACHE_PRELOAD_ADDR_REG..
func (r *RegisterProicachepreloadsizeType) SetProicachepreloadsize(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProicachepreloadsizeFieldProicachepreloadsizeMask)|(uint32(value)<<RegisterProicachepreloadsizeFieldProicachepreloadsizeShift))
}

const (
	RegisterProicachepreloadsizeFieldProicachepreloadorderShift = 10
	RegisterProicachepreloadsizeFieldProicachepreloadorderMask  = 0x400
)

// GetProicachepreloadorder The bits are used to configure the direction of manual pre-load operation. 1: descending, 0: ascending.
func (r *RegisterProicachepreloadsizeType) GetProicachepreloadorder() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProicachepreloadsizeFieldProicachepreloadorderMask) != 0
}

// SetProicachepreloadorder The bits are used to configure the direction of manual pre-load operation. 1: descending, 0: ascending.
func (r *RegisterProicachepreloadsizeType) SetProicachepreloadorder(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProicachepreloadsizeFieldProicachepreloadorderMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProicachepreloadsizeFieldProicachepreloadorderMask)
	}
}

// RegisterProicacheautoloadcfgType register description
type RegisterProicacheautoloadcfgType uint32

func (r *RegisterProicacheautoloadcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProicacheautoloadcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProicacheautoloadcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProicacheautoloadcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProicacheautoloadcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProicacheautoloadcfgFieldProicacheautoloadmodeShift = 0
	RegisterProicacheautoloadcfgFieldProicacheautoloadmodeMask  = 0x1
)

// GetProicacheautoloadmode Reserved.
func (r *RegisterProicacheautoloadcfgType) GetProicacheautoloadmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProicacheautoloadcfgFieldProicacheautoloadmodeMask) != 0
}

// SetProicacheautoloadmode Reserved.
func (r *RegisterProicacheautoloadcfgType) SetProicacheautoloadmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProicacheautoloadcfgFieldProicacheautoloadmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProicacheautoloadcfgFieldProicacheautoloadmodeMask)
	}
}

const (
	RegisterProicacheautoloadcfgFieldProicacheautoloadstepShift = 1
	RegisterProicacheautoloadcfgFieldProicacheautoloadstepMask  = 0x6
)

// GetProicacheautoloadstep Reserved.
func (r *RegisterProicacheautoloadcfgType) GetProicacheautoloadstep() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProicacheautoloadcfgFieldProicacheautoloadstepMask) >> RegisterProicacheautoloadcfgFieldProicacheautoloadstepShift)
}

// SetProicacheautoloadstep Reserved.
func (r *RegisterProicacheautoloadcfgType) SetProicacheautoloadstep(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProicacheautoloadcfgFieldProicacheautoloadstepMask)|(uint32(value)<<RegisterProicacheautoloadcfgFieldProicacheautoloadstepShift))
}

const (
	RegisterProicacheautoloadcfgFieldProicacheautoloadorderShift = 3
	RegisterProicacheautoloadcfgFieldProicacheautoloadorderMask  = 0x8
)

// GetProicacheautoloadorder The bits are used to configure the direction of conditional pre-load operation. 1: descending, 0: ascending.
func (r *RegisterProicacheautoloadcfgType) GetProicacheautoloadorder() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProicacheautoloadcfgFieldProicacheautoloadorderMask) != 0
}

// SetProicacheautoloadorder The bits are used to configure the direction of conditional pre-load operation. 1: descending, 0: ascending.
func (r *RegisterProicacheautoloadcfgType) SetProicacheautoloadorder(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProicacheautoloadcfgFieldProicacheautoloadorderMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProicacheautoloadcfgFieldProicacheautoloadorderMask)
	}
}

const (
	RegisterProicacheautoloadcfgFieldProicacheautoloadrqstShift = 4
	RegisterProicacheautoloadcfgFieldProicacheautoloadrqstMask  = 0x30
)

// GetProicacheautoloadrqst The bits are used to configure trigger conditions for conditional pre-load. 0/3: cache miss, 1: cache hit, 2: both cache miss and hit.
func (r *RegisterProicacheautoloadcfgType) GetProicacheautoloadrqst() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProicacheautoloadcfgFieldProicacheautoloadrqstMask) >> RegisterProicacheautoloadcfgFieldProicacheautoloadrqstShift)
}

// SetProicacheautoloadrqst The bits are used to configure trigger conditions for conditional pre-load. 0/3: cache miss, 1: cache hit, 2: both cache miss and hit.
func (r *RegisterProicacheautoloadcfgType) SetProicacheautoloadrqst(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProicacheautoloadcfgFieldProicacheautoloadrqstMask)|(uint32(value)<<RegisterProicacheautoloadcfgFieldProicacheautoloadrqstShift))
}

const (
	RegisterProicacheautoloadcfgFieldProicacheautoloadsizeShift = 6
	RegisterProicacheautoloadcfgFieldProicacheautoloadsizeMask  = 0xc0
)

// GetProicacheautoloadsize The bits are used to configure the numbers of the cache block for the issuing conditional pre-load operation.
func (r *RegisterProicacheautoloadcfgType) GetProicacheautoloadsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProicacheautoloadcfgFieldProicacheautoloadsizeMask) >> RegisterProicacheautoloadcfgFieldProicacheautoloadsizeShift)
}

// SetProicacheautoloadsize The bits are used to configure the numbers of the cache block for the issuing conditional pre-load operation.
func (r *RegisterProicacheautoloadcfgType) SetProicacheautoloadsize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProicacheautoloadcfgFieldProicacheautoloadsizeMask)|(uint32(value)<<RegisterProicacheautoloadcfgFieldProicacheautoloadsizeShift))
}

const (
	RegisterProicacheautoloadcfgFieldProicacheautoloadsct0enaShift = 8
	RegisterProicacheautoloadcfgFieldProicacheautoloadsct0enaMask  = 0x100
)

// GetProicacheautoloadsct0ena The bits are used to enable the second section for conditional pre-load operation.
func (r *RegisterProicacheautoloadcfgType) GetProicacheautoloadsct0ena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProicacheautoloadcfgFieldProicacheautoloadsct0enaMask) != 0
}

// SetProicacheautoloadsct0ena The bits are used to enable the second section for conditional pre-load operation.
func (r *RegisterProicacheautoloadcfgType) SetProicacheautoloadsct0ena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProicacheautoloadcfgFieldProicacheautoloadsct0enaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProicacheautoloadcfgFieldProicacheautoloadsct0enaMask)
	}
}

const (
	RegisterProicacheautoloadcfgFieldProicacheautoloadsct1enaShift = 9
	RegisterProicacheautoloadcfgFieldProicacheautoloadsct1enaMask  = 0x200
)

// GetProicacheautoloadsct1ena The bits are used to enable the first section for conditional pre-load operation.
func (r *RegisterProicacheautoloadcfgType) GetProicacheautoloadsct1ena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProicacheautoloadcfgFieldProicacheautoloadsct1enaMask) != 0
}

// SetProicacheautoloadsct1ena The bits are used to enable the first section for conditional pre-load operation.
func (r *RegisterProicacheautoloadcfgType) SetProicacheautoloadsct1ena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProicacheautoloadcfgFieldProicacheautoloadsct1enaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProicacheautoloadcfgFieldProicacheautoloadsct1enaMask)
	}
}

// RegisterProicacheautoloadsection0addrType register description
type RegisterProicacheautoloadsection0addrType uint32

func (r *RegisterProicacheautoloadsection0addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProicacheautoloadsection0addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProicacheautoloadsection0addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProicacheautoloadsection0addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProicacheautoloadsection0addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProicacheautoloadsection0addrFieldProicacheautoloadsct0addrShift = 0
	RegisterProicacheautoloadsection0addrFieldProicacheautoloadsct0addrMask  = 0xffffffff
)

// GetProicacheautoloadsct0addr The bits are used to configure the start virtual address of the first section for conditional pre-load operation. It should be combined with pro_icache_autoload_sct0_ena.
func (r *RegisterProicacheautoloadsection0addrType) GetProicacheautoloadsct0addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProicacheautoloadsection0addrFieldProicacheautoloadsct0addrMask) >> RegisterProicacheautoloadsection0addrFieldProicacheautoloadsct0addrShift)
}

// SetProicacheautoloadsct0addr The bits are used to configure the start virtual address of the first section for conditional pre-load operation. It should be combined with pro_icache_autoload_sct0_ena.
func (r *RegisterProicacheautoloadsection0addrType) SetProicacheautoloadsct0addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProicacheautoloadsection0addrFieldProicacheautoloadsct0addrMask)|(uint32(value)<<RegisterProicacheautoloadsection0addrFieldProicacheautoloadsct0addrShift))
}

// RegisterProicacheautoloadsection0sizeType register description
type RegisterProicacheautoloadsection0sizeType uint32

func (r *RegisterProicacheautoloadsection0sizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProicacheautoloadsection0sizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProicacheautoloadsection0sizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProicacheautoloadsection0sizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProicacheautoloadsection0sizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProicacheautoloadsection0sizeFieldProicacheautoloadsct0sizeShift = 0
	RegisterProicacheautoloadsection0sizeFieldProicacheautoloadsct0sizeMask  = 0xffffff
)

// GetProicacheautoloadsct0size The bits are used to configure the length of the first section for conditional pre-load operation. It should be combined with pro_icache_autoload_sct0_ena.
func (r *RegisterProicacheautoloadsection0sizeType) GetProicacheautoloadsct0size() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProicacheautoloadsection0sizeFieldProicacheautoloadsct0sizeMask) >> RegisterProicacheautoloadsection0sizeFieldProicacheautoloadsct0sizeShift)
}

// SetProicacheautoloadsct0size The bits are used to configure the length of the first section for conditional pre-load operation. It should be combined with pro_icache_autoload_sct0_ena.
func (r *RegisterProicacheautoloadsection0sizeType) SetProicacheautoloadsct0size(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProicacheautoloadsection0sizeFieldProicacheautoloadsct0sizeMask)|(uint32(value)<<RegisterProicacheautoloadsection0sizeFieldProicacheautoloadsct0sizeShift))
}

// RegisterProicacheautoloadsection1addrType register description
type RegisterProicacheautoloadsection1addrType uint32

func (r *RegisterProicacheautoloadsection1addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProicacheautoloadsection1addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProicacheautoloadsection1addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProicacheautoloadsection1addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProicacheautoloadsection1addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProicacheautoloadsection1addrFieldProicacheautoloadsct1addrShift = 0
	RegisterProicacheautoloadsection1addrFieldProicacheautoloadsct1addrMask  = 0xffffffff
)

// GetProicacheautoloadsct1addr The bits are used to configure the start virtual address of the second section for conditional pre-load operation. It should be combined with pro_icache_autoload_sct1_ena.
func (r *RegisterProicacheautoloadsection1addrType) GetProicacheautoloadsct1addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProicacheautoloadsection1addrFieldProicacheautoloadsct1addrMask) >> RegisterProicacheautoloadsection1addrFieldProicacheautoloadsct1addrShift)
}

// SetProicacheautoloadsct1addr The bits are used to configure the start virtual address of the second section for conditional pre-load operation. It should be combined with pro_icache_autoload_sct1_ena.
func (r *RegisterProicacheautoloadsection1addrType) SetProicacheautoloadsct1addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProicacheautoloadsection1addrFieldProicacheautoloadsct1addrMask)|(uint32(value)<<RegisterProicacheautoloadsection1addrFieldProicacheautoloadsct1addrShift))
}

// RegisterProicacheautoloadsection1sizeType register description
type RegisterProicacheautoloadsection1sizeType uint32

func (r *RegisterProicacheautoloadsection1sizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProicacheautoloadsection1sizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProicacheautoloadsection1sizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProicacheautoloadsection1sizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProicacheautoloadsection1sizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProicacheautoloadsection1sizeFieldProicacheautoloadsct1sizeShift = 0
	RegisterProicacheautoloadsection1sizeFieldProicacheautoloadsct1sizeMask  = 0xffffff
)

// GetProicacheautoloadsct1size The bits are used to configure the length of the second section for conditional pre-load operation. It should be combined with pro_icache_autoload_sct1_ena.
func (r *RegisterProicacheautoloadsection1sizeType) GetProicacheautoloadsct1size() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProicacheautoloadsection1sizeFieldProicacheautoloadsct1sizeMask) >> RegisterProicacheautoloadsection1sizeFieldProicacheautoloadsct1sizeShift)
}

// SetProicacheautoloadsct1size The bits are used to configure the length of the second section for conditional pre-load operation. It should be combined with pro_icache_autoload_sct1_ena.
func (r *RegisterProicacheautoloadsection1sizeType) SetProicacheautoloadsct1size(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProicacheautoloadsection1sizeFieldProicacheautoloadsct1sizeMask)|(uint32(value)<<RegisterProicacheautoloadsection1sizeFieldProicacheautoloadsct1sizeShift))
}

// RegisterIcpreloadcntType register description
type RegisterIcpreloadcntType uint32

func (r *RegisterIcpreloadcntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcpreloadcntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcpreloadcntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcpreloadcntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcpreloadcntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcpreloadcntFieldIcpreloadcntShift = 0
	RegisterIcpreloadcntFieldIcpreloadcntMask  = 0xffff
)

// GetIcpreloadcnt The bits are used to count the number of issued pre-load which include manual pre-load and conditional pre-load.
func (r *RegisterIcpreloadcntType) GetIcpreloadcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIcpreloadcntFieldIcpreloadcntMask) >> RegisterIcpreloadcntFieldIcpreloadcntShift)
}

// RegisterIcpreloadmisscntType register description
type RegisterIcpreloadmisscntType uint32

func (r *RegisterIcpreloadmisscntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcpreloadmisscntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcpreloadmisscntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcpreloadmisscntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcpreloadmisscntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcpreloadmisscntFieldIcpreloadmisscntShift = 0
	RegisterIcpreloadmisscntFieldIcpreloadmisscntMask  = 0xffff
)

// GetIcpreloadmisscnt The bits are used to count the number of missed pre-load which include manual pre-load and conditional pre-load.
func (r *RegisterIcpreloadmisscntType) GetIcpreloadmisscnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIcpreloadmisscntFieldIcpreloadmisscntMask) >> RegisterIcpreloadmisscntFieldIcpreloadmisscntShift)
}

// RegisterIbus2abandoncntType register description
type RegisterIbus2abandoncntType uint32

func (r *RegisterIbus2abandoncntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIbus2abandoncntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIbus2abandoncntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIbus2abandoncntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIbus2abandoncntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIbus2abandoncntFieldIbus2abandoncntShift = 0
	RegisterIbus2abandoncntFieldIbus2abandoncntMask  = 0xffff
)

// GetIbus2abandoncnt The bits are used to count the number of the abandoned ibus2 access.
func (r *RegisterIbus2abandoncntType) GetIbus2abandoncnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIbus2abandoncntFieldIbus2abandoncntMask) >> RegisterIbus2abandoncntFieldIbus2abandoncntShift)
}

// RegisterIbus1abandoncntType register description
type RegisterIbus1abandoncntType uint32

func (r *RegisterIbus1abandoncntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIbus1abandoncntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIbus1abandoncntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIbus1abandoncntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIbus1abandoncntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIbus1abandoncntFieldIbus1abandoncntShift = 0
	RegisterIbus1abandoncntFieldIbus1abandoncntMask  = 0xffff
)

// GetIbus1abandoncnt The bits are used to count the number of the abandoned ibus1 access.
func (r *RegisterIbus1abandoncntType) GetIbus1abandoncnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIbus1abandoncntFieldIbus1abandoncntMask) >> RegisterIbus1abandoncntFieldIbus1abandoncntShift)
}

// RegisterIbus0abandoncntType register description
type RegisterIbus0abandoncntType uint32

func (r *RegisterIbus0abandoncntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIbus0abandoncntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIbus0abandoncntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIbus0abandoncntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIbus0abandoncntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIbus0abandoncntFieldIbus0abandoncntShift = 0
	RegisterIbus0abandoncntFieldIbus0abandoncntMask  = 0xffff
)

// GetIbus0abandoncnt The bits are used to count the number of the abandoned ibus0 access.
func (r *RegisterIbus0abandoncntType) GetIbus0abandoncnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIbus0abandoncntFieldIbus0abandoncntMask) >> RegisterIbus0abandoncntFieldIbus0abandoncntShift)
}

// RegisterIbus2acsmisscntType register description
type RegisterIbus2acsmisscntType uint32

func (r *RegisterIbus2acsmisscntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIbus2acsmisscntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIbus2acsmisscntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIbus2acsmisscntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIbus2acsmisscntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIbus2acsmisscntFieldIbus2acsmisscntShift = 0
	RegisterIbus2acsmisscntFieldIbus2acsmisscntMask  = 0xffffffff
)

// GetIbus2acsmisscnt The bits are used to count the number of the cache miss caused by ibus2 access.
func (r *RegisterIbus2acsmisscntType) GetIbus2acsmisscnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIbus2acsmisscntFieldIbus2acsmisscntMask) >> RegisterIbus2acsmisscntFieldIbus2acsmisscntShift)
}

// RegisterIbus1acsmisscntType register description
type RegisterIbus1acsmisscntType uint32

func (r *RegisterIbus1acsmisscntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIbus1acsmisscntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIbus1acsmisscntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIbus1acsmisscntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIbus1acsmisscntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIbus1acsmisscntFieldIbus1acsmisscntShift = 0
	RegisterIbus1acsmisscntFieldIbus1acsmisscntMask  = 0xffffffff
)

// GetIbus1acsmisscnt The bits are used to count the number of the cache miss caused by ibus1 access.
func (r *RegisterIbus1acsmisscntType) GetIbus1acsmisscnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIbus1acsmisscntFieldIbus1acsmisscntMask) >> RegisterIbus1acsmisscntFieldIbus1acsmisscntShift)
}

// RegisterIbus0acsmisscntType register description
type RegisterIbus0acsmisscntType uint32

func (r *RegisterIbus0acsmisscntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIbus0acsmisscntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIbus0acsmisscntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIbus0acsmisscntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIbus0acsmisscntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIbus0acsmisscntFieldIbus0acsmisscntShift = 0
	RegisterIbus0acsmisscntFieldIbus0acsmisscntMask  = 0xffffffff
)

// GetIbus0acsmisscnt The bits are used to count the number of the cache miss caused by ibus0 access.
func (r *RegisterIbus0acsmisscntType) GetIbus0acsmisscnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIbus0acsmisscntFieldIbus0acsmisscntMask) >> RegisterIbus0acsmisscntFieldIbus0acsmisscntShift)
}

// RegisterIbus2acscntType register description
type RegisterIbus2acscntType uint32

func (r *RegisterIbus2acscntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIbus2acscntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIbus2acscntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIbus2acscntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIbus2acscntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIbus2acscntFieldIbus2acscntShift = 0
	RegisterIbus2acscntFieldIbus2acscntMask  = 0xffffffff
)

// GetIbus2acscnt The bits are used to count the number of ibus2 access icache.
func (r *RegisterIbus2acscntType) GetIbus2acscnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIbus2acscntFieldIbus2acscntMask) >> RegisterIbus2acscntFieldIbus2acscntShift)
}

// RegisterIbus1acscntType register description
type RegisterIbus1acscntType uint32

func (r *RegisterIbus1acscntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIbus1acscntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIbus1acscntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIbus1acscntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIbus1acscntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIbus1acscntFieldIbus1acscntShift = 0
	RegisterIbus1acscntFieldIbus1acscntMask  = 0xffffffff
)

// GetIbus1acscnt The bits are used to count the number of ibus1 access icache.
func (r *RegisterIbus1acscntType) GetIbus1acscnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIbus1acscntFieldIbus1acscntMask) >> RegisterIbus1acscntFieldIbus1acscntShift)
}

// RegisterIbus0acscntType register description
type RegisterIbus0acscntType uint32

func (r *RegisterIbus0acscntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIbus0acscntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIbus0acscntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIbus0acscntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIbus0acscntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIbus0acscntFieldIbus0acscntShift = 0
	RegisterIbus0acscntFieldIbus0acscntMask  = 0xffffffff
)

// GetIbus0acscnt The bits are used to count the number of ibus0 access icache.
func (r *RegisterIbus0acscntType) GetIbus0acscnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIbus0acscntFieldIbus0acscntMask) >> RegisterIbus0acscntFieldIbus0acscntShift)
}

// RegisterDcpreloadcntType register description
type RegisterDcpreloadcntType uint32

func (r *RegisterDcpreloadcntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcpreloadcntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcpreloadcntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcpreloadcntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcpreloadcntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcpreloadcntFieldDcpreloadcntShift = 0
	RegisterDcpreloadcntFieldDcpreloadcntMask  = 0xffff
)

// GetDcpreloadcnt The bits are used to count the number of issued pre-load which include manual pre-load and conditional pre-load.
func (r *RegisterDcpreloadcntType) GetDcpreloadcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDcpreloadcntFieldDcpreloadcntMask) >> RegisterDcpreloadcntFieldDcpreloadcntShift)
}

// RegisterDcpreloadevictcntType register description
type RegisterDcpreloadevictcntType uint32

func (r *RegisterDcpreloadevictcntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcpreloadevictcntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcpreloadevictcntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcpreloadevictcntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcpreloadevictcntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcpreloadevictcntFieldDcpreloadevictcntShift = 0
	RegisterDcpreloadevictcntFieldDcpreloadevictcntMask  = 0xffff
)

// GetDcpreloadevictcnt The bits are used to count the number of cache evictions by pre-load which include manual pre-load and conditional pre-load.
func (r *RegisterDcpreloadevictcntType) GetDcpreloadevictcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDcpreloadevictcntFieldDcpreloadevictcntMask) >> RegisterDcpreloadevictcntFieldDcpreloadevictcntShift)
}

// RegisterDcpreloadmisscntType register description
type RegisterDcpreloadmisscntType uint32

func (r *RegisterDcpreloadmisscntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcpreloadmisscntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcpreloadmisscntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcpreloadmisscntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcpreloadmisscntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcpreloadmisscntFieldDcpreloadmisscntShift = 0
	RegisterDcpreloadmisscntFieldDcpreloadmisscntMask  = 0xffff
)

// GetDcpreloadmisscnt The bits are used to count the number of missed pre-load which include manual pre-load and conditional pre-load.
func (r *RegisterDcpreloadmisscntType) GetDcpreloadmisscnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDcpreloadmisscntFieldDcpreloadmisscntMask) >> RegisterDcpreloadmisscntFieldDcpreloadmisscntShift)
}

// RegisterDbus2abandoncntType register description
type RegisterDbus2abandoncntType uint32

func (r *RegisterDbus2abandoncntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbus2abandoncntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbus2abandoncntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbus2abandoncntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbus2abandoncntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbus2abandoncntFieldDbus2abandoncntShift = 0
	RegisterDbus2abandoncntFieldDbus2abandoncntMask  = 0xffff
)

// GetDbus2abandoncnt The bits are used to count the number of the abandoned dbus2 access.
func (r *RegisterDbus2abandoncntType) GetDbus2abandoncnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDbus2abandoncntFieldDbus2abandoncntMask) >> RegisterDbus2abandoncntFieldDbus2abandoncntShift)
}

// RegisterDbus1abandoncntType register description
type RegisterDbus1abandoncntType uint32

func (r *RegisterDbus1abandoncntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbus1abandoncntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbus1abandoncntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbus1abandoncntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbus1abandoncntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbus1abandoncntFieldDbus1abandoncntShift = 0
	RegisterDbus1abandoncntFieldDbus1abandoncntMask  = 0xffff
)

// GetDbus1abandoncnt The bits are used to count the number of the abandoned dbus1 access.
func (r *RegisterDbus1abandoncntType) GetDbus1abandoncnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDbus1abandoncntFieldDbus1abandoncntMask) >> RegisterDbus1abandoncntFieldDbus1abandoncntShift)
}

// RegisterDbus0abandoncntType register description
type RegisterDbus0abandoncntType uint32

func (r *RegisterDbus0abandoncntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbus0abandoncntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbus0abandoncntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbus0abandoncntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbus0abandoncntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbus0abandoncntFieldDbus0abandoncntShift = 0
	RegisterDbus0abandoncntFieldDbus0abandoncntMask  = 0xffff
)

// GetDbus0abandoncnt The bits are used to count the number of the abandoned dbus0 access.
func (r *RegisterDbus0abandoncntType) GetDbus0abandoncnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDbus0abandoncntFieldDbus0abandoncntMask) >> RegisterDbus0abandoncntFieldDbus0abandoncntShift)
}

// RegisterDbus2acswbcntType register description
type RegisterDbus2acswbcntType uint32

func (r *RegisterDbus2acswbcntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbus2acswbcntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbus2acswbcntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbus2acswbcntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbus2acswbcntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbus2acswbcntFieldDbus2acswbcntShift = 0
	RegisterDbus2acswbcntFieldDbus2acswbcntMask  = 0xfffff
)

// GetDbus2acswbcnt The bits are used to count the number of cache evictions by dbus2 access cache.
func (r *RegisterDbus2acswbcntType) GetDbus2acswbcnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDbus2acswbcntFieldDbus2acswbcntMask) >> RegisterDbus2acswbcntFieldDbus2acswbcntShift)
}

// RegisterDbus1acswbcntType register description
type RegisterDbus1acswbcntType uint32

func (r *RegisterDbus1acswbcntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbus1acswbcntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbus1acswbcntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbus1acswbcntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbus1acswbcntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbus1acswbcntFieldDbus1acswbcntShift = 0
	RegisterDbus1acswbcntFieldDbus1acswbcntMask  = 0xfffff
)

// GetDbus1acswbcnt The bits are used to count the number of cache evictions by dbus1 access cache.
func (r *RegisterDbus1acswbcntType) GetDbus1acswbcnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDbus1acswbcntFieldDbus1acswbcntMask) >> RegisterDbus1acswbcntFieldDbus1acswbcntShift)
}

// RegisterDbus0acswbcntType register description
type RegisterDbus0acswbcntType uint32

func (r *RegisterDbus0acswbcntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbus0acswbcntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbus0acswbcntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbus0acswbcntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbus0acswbcntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbus0acswbcntFieldDbus0acswbcntShift = 0
	RegisterDbus0acswbcntFieldDbus0acswbcntMask  = 0xfffff
)

// GetDbus0acswbcnt The bits are used to count the number of cache evictions by dbus0 access cache.
func (r *RegisterDbus0acswbcntType) GetDbus0acswbcnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDbus0acswbcntFieldDbus0acswbcntMask) >> RegisterDbus0acswbcntFieldDbus0acswbcntShift)
}

// RegisterDbus2acsmisscntType register description
type RegisterDbus2acsmisscntType uint32

func (r *RegisterDbus2acsmisscntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbus2acsmisscntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbus2acsmisscntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbus2acsmisscntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbus2acsmisscntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbus2acsmisscntFieldDbus2acsmisscntShift = 0
	RegisterDbus2acsmisscntFieldDbus2acsmisscntMask  = 0xffffffff
)

// GetDbus2acsmisscnt The bits are used to count the number of the cache miss caused by dbus2 access.
func (r *RegisterDbus2acsmisscntType) GetDbus2acsmisscnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDbus2acsmisscntFieldDbus2acsmisscntMask) >> RegisterDbus2acsmisscntFieldDbus2acsmisscntShift)
}

// RegisterDbus1acsmisscntType register description
type RegisterDbus1acsmisscntType uint32

func (r *RegisterDbus1acsmisscntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbus1acsmisscntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbus1acsmisscntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbus1acsmisscntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbus1acsmisscntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbus1acsmisscntFieldDbus1acsmisscntShift = 0
	RegisterDbus1acsmisscntFieldDbus1acsmisscntMask  = 0xffffffff
)

// GetDbus1acsmisscnt The bits are used to count the number of the cache miss caused by dbus1 access.
func (r *RegisterDbus1acsmisscntType) GetDbus1acsmisscnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDbus1acsmisscntFieldDbus1acsmisscntMask) >> RegisterDbus1acsmisscntFieldDbus1acsmisscntShift)
}

// RegisterDbus0acsmisscntType register description
type RegisterDbus0acsmisscntType uint32

func (r *RegisterDbus0acsmisscntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbus0acsmisscntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbus0acsmisscntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbus0acsmisscntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbus0acsmisscntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbus0acsmisscntFieldDbus0acsmisscntShift = 0
	RegisterDbus0acsmisscntFieldDbus0acsmisscntMask  = 0xffffffff
)

// GetDbus0acsmisscnt The bits are used to count the number of the cache miss caused by dbus0 access.
func (r *RegisterDbus0acsmisscntType) GetDbus0acsmisscnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDbus0acsmisscntFieldDbus0acsmisscntMask) >> RegisterDbus0acsmisscntFieldDbus0acsmisscntShift)
}

// RegisterDbus2acscntType register description
type RegisterDbus2acscntType uint32

func (r *RegisterDbus2acscntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbus2acscntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbus2acscntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbus2acscntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbus2acscntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbus2acscntFieldDbus2acscntShift = 0
	RegisterDbus2acscntFieldDbus2acscntMask  = 0xffffffff
)

// GetDbus2acscnt The bits are used to count the number of dbus2 access dcache.
func (r *RegisterDbus2acscntType) GetDbus2acscnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDbus2acscntFieldDbus2acscntMask) >> RegisterDbus2acscntFieldDbus2acscntShift)
}

// RegisterDbus1acscntType register description
type RegisterDbus1acscntType uint32

func (r *RegisterDbus1acscntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbus1acscntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbus1acscntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbus1acscntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbus1acscntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbus1acscntFieldDbus1acscntShift = 0
	RegisterDbus1acscntFieldDbus1acscntMask  = 0xffffffff
)

// GetDbus1acscnt The bits are used to count the number of dbus1 access dcache.
func (r *RegisterDbus1acscntType) GetDbus1acscnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDbus1acscntFieldDbus1acscntMask) >> RegisterDbus1acscntFieldDbus1acscntShift)
}

// RegisterDbus0acscntType register description
type RegisterDbus0acscntType uint32

func (r *RegisterDbus0acscntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbus0acscntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbus0acscntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbus0acscntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbus0acscntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbus0acscntFieldDbus0acscntShift = 0
	RegisterDbus0acscntFieldDbus0acscntMask  = 0xffffffff
)

// GetDbus0acscnt The bits are used to count the number of dbus0 access dcache.
func (r *RegisterDbus0acscntType) GetDbus0acscnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDbus0acscntFieldDbus0acscntMask) >> RegisterDbus0acscntFieldDbus0acscntShift)
}

// RegisterCachedbgintenaType register description
type RegisterCachedbgintenaType uint32

func (r *RegisterCachedbgintenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachedbgintenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachedbgintenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachedbgintenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachedbgintenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachedbgintenaFieldCachedbgenShift = 0
	RegisterCachedbgintenaFieldCachedbgenMask  = 0x1
)

// GetCachedbgen The bit is used to activate the cache track function. 1: enable, 0: disable.
func (r *RegisterCachedbgintenaType) GetCachedbgen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgintenaFieldCachedbgenMask) != 0
}

// SetCachedbgen The bit is used to activate the cache track function. 1: enable, 0: disable.
func (r *RegisterCachedbgintenaType) SetCachedbgen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintenaFieldCachedbgenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintenaFieldCachedbgenMask)
	}
}

const (
	RegisterCachedbgintenaFieldIbusacsmskicintenaShift = 2
	RegisterCachedbgintenaFieldIbusacsmskicintenaMask  = 0x4
)

// GetIbusacsmskicintena The bit is used to enable interrupt by cpu access icache while the corresponding ibus is disabled which include speculative access.
func (r *RegisterCachedbgintenaType) GetIbusacsmskicintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgintenaFieldIbusacsmskicintenaMask) != 0
}

// SetIbusacsmskicintena The bit is used to enable interrupt by cpu access icache while the corresponding ibus is disabled which include speculative access.
func (r *RegisterCachedbgintenaType) SetIbusacsmskicintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintenaFieldIbusacsmskicintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintenaFieldIbusacsmskicintenaMask)
	}
}

const (
	RegisterCachedbgintenaFieldIbuscntovfintenaShift = 3
	RegisterCachedbgintenaFieldIbuscntovfintenaMask  = 0x8
)

// GetIbuscntovfintena The bit is used to enable interrupt by ibus counter overflow.
func (r *RegisterCachedbgintenaType) GetIbuscntovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgintenaFieldIbuscntovfintenaMask) != 0
}

// SetIbuscntovfintena The bit is used to enable interrupt by ibus counter overflow.
func (r *RegisterCachedbgintenaType) SetIbuscntovfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintenaFieldIbuscntovfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintenaFieldIbuscntovfintenaMask)
	}
}

const (
	RegisterCachedbgintenaFieldIcsyncsizefaultintenaShift = 4
	RegisterCachedbgintenaFieldIcsyncsizefaultintenaMask  = 0x10
)

// GetIcsyncsizefaultintena The bit is used to enable interrupt by manual sync configurations fault.
func (r *RegisterCachedbgintenaType) GetIcsyncsizefaultintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgintenaFieldIcsyncsizefaultintenaMask) != 0
}

// SetIcsyncsizefaultintena The bit is used to enable interrupt by manual sync configurations fault.
func (r *RegisterCachedbgintenaType) SetIcsyncsizefaultintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintenaFieldIcsyncsizefaultintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintenaFieldIcsyncsizefaultintenaMask)
	}
}

const (
	RegisterCachedbgintenaFieldIcpreloadsizefaultintenaShift = 5
	RegisterCachedbgintenaFieldIcpreloadsizefaultintenaMask  = 0x20
)

// GetIcpreloadsizefaultintena The bit is used to enable interrupt by manual pre-load configurations fault.
func (r *RegisterCachedbgintenaType) GetIcpreloadsizefaultintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgintenaFieldIcpreloadsizefaultintenaMask) != 0
}

// SetIcpreloadsizefaultintena The bit is used to enable interrupt by manual pre-load configurations fault.
func (r *RegisterCachedbgintenaType) SetIcpreloadsizefaultintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintenaFieldIcpreloadsizefaultintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintenaFieldIcpreloadsizefaultintenaMask)
	}
}

const (
	RegisterCachedbgintenaFieldIcacherejectintenaShift = 6
	RegisterCachedbgintenaFieldIcacherejectintenaMask  = 0x40
)

// GetIcacherejectintena The bit is used to enable interrupt by authentication fail.
func (r *RegisterCachedbgintenaType) GetIcacherejectintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgintenaFieldIcacherejectintenaMask) != 0
}

// SetIcacherejectintena The bit is used to enable interrupt by authentication fail.
func (r *RegisterCachedbgintenaType) SetIcacherejectintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintenaFieldIcacherejectintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintenaFieldIcacherejectintenaMask)
	}
}

const (
	RegisterCachedbgintenaFieldIcachesetpreloadilgintenaShift = 7
	RegisterCachedbgintenaFieldIcachesetpreloadilgintenaMask  = 0x80
)

// GetIcachesetpreloadilgintena The bit is used to enable interrupt by illegal writing preload registers of icache while icache is busy to issue lock,sync and pre-load operations.
func (r *RegisterCachedbgintenaType) GetIcachesetpreloadilgintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgintenaFieldIcachesetpreloadilgintenaMask) != 0
}

// SetIcachesetpreloadilgintena The bit is used to enable interrupt by illegal writing preload registers of icache while icache is busy to issue lock,sync and pre-load operations.
func (r *RegisterCachedbgintenaType) SetIcachesetpreloadilgintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintenaFieldIcachesetpreloadilgintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintenaFieldIcachesetpreloadilgintenaMask)
	}
}

const (
	RegisterCachedbgintenaFieldIcachesetsyncilgintenaShift = 8
	RegisterCachedbgintenaFieldIcachesetsyncilgintenaMask  = 0x100
)

// GetIcachesetsyncilgintena The bit is used to enable interrupt by illegal writing sync registers of icache while icache is busy to issue lock,sync and pre-load operations.
func (r *RegisterCachedbgintenaType) GetIcachesetsyncilgintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgintenaFieldIcachesetsyncilgintenaMask) != 0
}

// SetIcachesetsyncilgintena The bit is used to enable interrupt by illegal writing sync registers of icache while icache is busy to issue lock,sync and pre-load operations.
func (r *RegisterCachedbgintenaType) SetIcachesetsyncilgintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintenaFieldIcachesetsyncilgintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintenaFieldIcachesetsyncilgintenaMask)
	}
}

const (
	RegisterCachedbgintenaFieldIcachesetlockilgintenaShift = 9
	RegisterCachedbgintenaFieldIcachesetlockilgintenaMask  = 0x200
)

// GetIcachesetlockilgintena The bit is used to enable interrupt by illegal writing lock registers of icache while icache is busy to issue lock,sync or pre-load operations.
func (r *RegisterCachedbgintenaType) GetIcachesetlockilgintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgintenaFieldIcachesetlockilgintenaMask) != 0
}

// SetIcachesetlockilgintena The bit is used to enable interrupt by illegal writing lock registers of icache while icache is busy to issue lock,sync or pre-load operations.
func (r *RegisterCachedbgintenaType) SetIcachesetlockilgintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintenaFieldIcachesetlockilgintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintenaFieldIcachesetlockilgintenaMask)
	}
}

const (
	RegisterCachedbgintenaFieldDbusacsmskdcintenaShift = 10
	RegisterCachedbgintenaFieldDbusacsmskdcintenaMask  = 0x400
)

// GetDbusacsmskdcintena The bit is used to enable interrupt by cpu access dcache while the corresponding dbus is disabled which include speculative access.
func (r *RegisterCachedbgintenaType) GetDbusacsmskdcintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgintenaFieldDbusacsmskdcintenaMask) != 0
}

// SetDbusacsmskdcintena The bit is used to enable interrupt by cpu access dcache while the corresponding dbus is disabled which include speculative access.
func (r *RegisterCachedbgintenaType) SetDbusacsmskdcintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintenaFieldDbusacsmskdcintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintenaFieldDbusacsmskdcintenaMask)
	}
}

const (
	RegisterCachedbgintenaFieldDbuscntovfintenaShift = 11
	RegisterCachedbgintenaFieldDbuscntovfintenaMask  = 0x800
)

// GetDbuscntovfintena The bit is used to enable interrupt by dbus counter overflow.
func (r *RegisterCachedbgintenaType) GetDbuscntovfintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgintenaFieldDbuscntovfintenaMask) != 0
}

// SetDbuscntovfintena The bit is used to enable interrupt by dbus counter overflow.
func (r *RegisterCachedbgintenaType) SetDbuscntovfintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintenaFieldDbuscntovfintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintenaFieldDbuscntovfintenaMask)
	}
}

const (
	RegisterCachedbgintenaFieldDcsyncsizefaultintenaShift = 12
	RegisterCachedbgintenaFieldDcsyncsizefaultintenaMask  = 0x1000
)

// GetDcsyncsizefaultintena The bit is used to enable interrupt by manual sync configurations fault.
func (r *RegisterCachedbgintenaType) GetDcsyncsizefaultintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgintenaFieldDcsyncsizefaultintenaMask) != 0
}

// SetDcsyncsizefaultintena The bit is used to enable interrupt by manual sync configurations fault.
func (r *RegisterCachedbgintenaType) SetDcsyncsizefaultintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintenaFieldDcsyncsizefaultintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintenaFieldDcsyncsizefaultintenaMask)
	}
}

const (
	RegisterCachedbgintenaFieldDcpreloadsizefaultintenaShift = 13
	RegisterCachedbgintenaFieldDcpreloadsizefaultintenaMask  = 0x2000
)

// GetDcpreloadsizefaultintena The bit is used to enable interrupt by manual pre-load configurations fault.
func (r *RegisterCachedbgintenaType) GetDcpreloadsizefaultintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgintenaFieldDcpreloadsizefaultintenaMask) != 0
}

// SetDcpreloadsizefaultintena The bit is used to enable interrupt by manual pre-load configurations fault.
func (r *RegisterCachedbgintenaType) SetDcpreloadsizefaultintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintenaFieldDcpreloadsizefaultintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintenaFieldDcpreloadsizefaultintenaMask)
	}
}

const (
	RegisterCachedbgintenaFieldDcachewriteflashintenaShift = 14
	RegisterCachedbgintenaFieldDcachewriteflashintenaMask  = 0x4000
)

// GetDcachewriteflashintena The bit is used to enable interrupt by dcache trying to write flash.
func (r *RegisterCachedbgintenaType) GetDcachewriteflashintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgintenaFieldDcachewriteflashintenaMask) != 0
}

// SetDcachewriteflashintena The bit is used to enable interrupt by dcache trying to write flash.
func (r *RegisterCachedbgintenaType) SetDcachewriteflashintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintenaFieldDcachewriteflashintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintenaFieldDcachewriteflashintenaMask)
	}
}

const (
	RegisterCachedbgintenaFieldDcacherejectintenaShift = 15
	RegisterCachedbgintenaFieldDcacherejectintenaMask  = 0x8000
)

// GetDcacherejectintena The bit is used to enable interrupt by authentication fail.
func (r *RegisterCachedbgintenaType) GetDcacherejectintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgintenaFieldDcacherejectintenaMask) != 0
}

// SetDcacherejectintena The bit is used to enable interrupt by authentication fail.
func (r *RegisterCachedbgintenaType) SetDcacherejectintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintenaFieldDcacherejectintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintenaFieldDcacherejectintenaMask)
	}
}

const (
	RegisterCachedbgintenaFieldDcachesetpreloadilgintenaShift = 16
	RegisterCachedbgintenaFieldDcachesetpreloadilgintenaMask  = 0x10000
)

// GetDcachesetpreloadilgintena The bit is used to enable interrupt by illegal writing preload registers of dcache while dcache is busy to issue lock,sync and pre-load operations.
func (r *RegisterCachedbgintenaType) GetDcachesetpreloadilgintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgintenaFieldDcachesetpreloadilgintenaMask) != 0
}

// SetDcachesetpreloadilgintena The bit is used to enable interrupt by illegal writing preload registers of dcache while dcache is busy to issue lock,sync and pre-load operations.
func (r *RegisterCachedbgintenaType) SetDcachesetpreloadilgintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintenaFieldDcachesetpreloadilgintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintenaFieldDcachesetpreloadilgintenaMask)
	}
}

const (
	RegisterCachedbgintenaFieldDcachesetsyncilgintenaShift = 17
	RegisterCachedbgintenaFieldDcachesetsyncilgintenaMask  = 0x20000
)

// GetDcachesetsyncilgintena The bit is used to enable interrupt by illegal writing sync registers of dcache while dcache is busy to issue lock,sync and pre-load operations.
func (r *RegisterCachedbgintenaType) GetDcachesetsyncilgintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgintenaFieldDcachesetsyncilgintenaMask) != 0
}

// SetDcachesetsyncilgintena The bit is used to enable interrupt by illegal writing sync registers of dcache while dcache is busy to issue lock,sync and pre-load operations.
func (r *RegisterCachedbgintenaType) SetDcachesetsyncilgintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintenaFieldDcachesetsyncilgintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintenaFieldDcachesetsyncilgintenaMask)
	}
}

const (
	RegisterCachedbgintenaFieldDcachesetlockilgintenaShift = 18
	RegisterCachedbgintenaFieldDcachesetlockilgintenaMask  = 0x40000
)

// GetDcachesetlockilgintena The bit is used to enable interrupt by illegal writing lock registers of dcache while dcache is busy to issue lock,sync or pre-load operations.
func (r *RegisterCachedbgintenaType) GetDcachesetlockilgintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgintenaFieldDcachesetlockilgintenaMask) != 0
}

// SetDcachesetlockilgintena The bit is used to enable interrupt by illegal writing lock registers of dcache while dcache is busy to issue lock,sync or pre-load operations.
func (r *RegisterCachedbgintenaType) SetDcachesetlockilgintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintenaFieldDcachesetlockilgintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintenaFieldDcachesetlockilgintenaMask)
	}
}

const (
	RegisterCachedbgintenaFieldMmuentryfaultintenaShift = 19
	RegisterCachedbgintenaFieldMmuentryfaultintenaMask  = 0x80000
)

// GetMmuentryfaultintena The bit is used to enable interrupt by mmu entry fault.
func (r *RegisterCachedbgintenaType) GetMmuentryfaultintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgintenaFieldMmuentryfaultintenaMask) != 0
}

// SetMmuentryfaultintena The bit is used to enable interrupt by mmu entry fault.
func (r *RegisterCachedbgintenaType) SetMmuentryfaultintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintenaFieldMmuentryfaultintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintenaFieldMmuentryfaultintenaMask)
	}
}

// RegisterCachedbgintclrType register description
type RegisterCachedbgintclrType uint32

func (r *RegisterCachedbgintclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachedbgintclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachedbgintclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachedbgintclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachedbgintclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachedbgintclrFieldIbusacsmskicintclrShift = 0
	RegisterCachedbgintclrFieldIbusacsmskicintclrMask  = 0x1
)

// SetIbusacsmskicintclr The bit is used to clear interrupt by cpu access icache while the corresponding ibus is disabled or icache is disabled which include speculative access.
func (r *RegisterCachedbgintclrType) SetIbusacsmskicintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintclrFieldIbusacsmskicintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintclrFieldIbusacsmskicintclrMask)
	}
}

const (
	RegisterCachedbgintclrFieldIbuscntovfintclrShift = 1
	RegisterCachedbgintclrFieldIbuscntovfintclrMask  = 0x2
)

// SetIbuscntovfintclr The bit is used to clear interrupt by ibus counter overflow.
func (r *RegisterCachedbgintclrType) SetIbuscntovfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintclrFieldIbuscntovfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintclrFieldIbuscntovfintclrMask)
	}
}

const (
	RegisterCachedbgintclrFieldIcsyncsizefaultintclrShift = 2
	RegisterCachedbgintclrFieldIcsyncsizefaultintclrMask  = 0x4
)

// SetIcsyncsizefaultintclr The bit is used to clear interrupt by manual sync configurations fault.
func (r *RegisterCachedbgintclrType) SetIcsyncsizefaultintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintclrFieldIcsyncsizefaultintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintclrFieldIcsyncsizefaultintclrMask)
	}
}

const (
	RegisterCachedbgintclrFieldIcpreloadsizefaultintclrShift = 3
	RegisterCachedbgintclrFieldIcpreloadsizefaultintclrMask  = 0x8
)

// SetIcpreloadsizefaultintclr The bit is used to clear interrupt by manual pre-load configurations fault.
func (r *RegisterCachedbgintclrType) SetIcpreloadsizefaultintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintclrFieldIcpreloadsizefaultintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintclrFieldIcpreloadsizefaultintclrMask)
	}
}

const (
	RegisterCachedbgintclrFieldIcacherejectintclrShift = 4
	RegisterCachedbgintclrFieldIcacherejectintclrMask  = 0x10
)

// SetIcacherejectintclr The bit is used to clear interrupt by authentication fail.
func (r *RegisterCachedbgintclrType) SetIcacherejectintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintclrFieldIcacherejectintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintclrFieldIcacherejectintclrMask)
	}
}

const (
	RegisterCachedbgintclrFieldIcachesetilgintclrShift = 5
	RegisterCachedbgintclrFieldIcachesetilgintclrMask  = 0x20
)

// SetIcachesetilgintclr The bit is used to clear interrupt by illegal writing lock registers of icache while icache is busy to issue lock,sync or pre-load operations.
func (r *RegisterCachedbgintclrType) SetIcachesetilgintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintclrFieldIcachesetilgintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintclrFieldIcachesetilgintclrMask)
	}
}

const (
	RegisterCachedbgintclrFieldDbusacsmskdcintclrShift = 6
	RegisterCachedbgintclrFieldDbusacsmskdcintclrMask  = 0x40
)

// SetDbusacsmskdcintclr The bit is used to clear interrupt by cpu access dcache while the corresponding dbus is disabled or dcache is disabled which include speculative access.
func (r *RegisterCachedbgintclrType) SetDbusacsmskdcintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintclrFieldDbusacsmskdcintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintclrFieldDbusacsmskdcintclrMask)
	}
}

const (
	RegisterCachedbgintclrFieldDbuscntovfintclrShift = 7
	RegisterCachedbgintclrFieldDbuscntovfintclrMask  = 0x80
)

// SetDbuscntovfintclr The bit is used to clear interrupt by dbus counter overflow.
func (r *RegisterCachedbgintclrType) SetDbuscntovfintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintclrFieldDbuscntovfintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintclrFieldDbuscntovfintclrMask)
	}
}

const (
	RegisterCachedbgintclrFieldDcsyncsizefaultintclrShift = 8
	RegisterCachedbgintclrFieldDcsyncsizefaultintclrMask  = 0x100
)

// SetDcsyncsizefaultintclr The bit is used to clear interrupt by manual sync configurations fault.
func (r *RegisterCachedbgintclrType) SetDcsyncsizefaultintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintclrFieldDcsyncsizefaultintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintclrFieldDcsyncsizefaultintclrMask)
	}
}

const (
	RegisterCachedbgintclrFieldDcpreloadsizefaultintclrShift = 9
	RegisterCachedbgintclrFieldDcpreloadsizefaultintclrMask  = 0x200
)

// SetDcpreloadsizefaultintclr The bit is used to clear interrupt by manual pre-load configurations fault.
func (r *RegisterCachedbgintclrType) SetDcpreloadsizefaultintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintclrFieldDcpreloadsizefaultintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintclrFieldDcpreloadsizefaultintclrMask)
	}
}

const (
	RegisterCachedbgintclrFieldDcachewriteflashintclrShift = 10
	RegisterCachedbgintclrFieldDcachewriteflashintclrMask  = 0x400
)

// SetDcachewriteflashintclr The bit is used to clear interrupt by dcache trying to write flash.
func (r *RegisterCachedbgintclrType) SetDcachewriteflashintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintclrFieldDcachewriteflashintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintclrFieldDcachewriteflashintclrMask)
	}
}

const (
	RegisterCachedbgintclrFieldDcacherejectintclrShift = 11
	RegisterCachedbgintclrFieldDcacherejectintclrMask  = 0x800
)

// SetDcacherejectintclr The bit is used to clear interrupt by authentication fail.
func (r *RegisterCachedbgintclrType) SetDcacherejectintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintclrFieldDcacherejectintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintclrFieldDcacherejectintclrMask)
	}
}

const (
	RegisterCachedbgintclrFieldDcachesetilgintclrShift = 12
	RegisterCachedbgintclrFieldDcachesetilgintclrMask  = 0x1000
)

// SetDcachesetilgintclr The bit is used to clear interrupt by illegal writing lock registers of dcache while dcache is busy to issue lock,sync or pre-load operations.
func (r *RegisterCachedbgintclrType) SetDcachesetilgintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintclrFieldDcachesetilgintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintclrFieldDcachesetilgintclrMask)
	}
}

const (
	RegisterCachedbgintclrFieldMmuentryfaultintclrShift = 13
	RegisterCachedbgintclrFieldMmuentryfaultintclrMask  = 0x2000
)

// SetMmuentryfaultintclr The bit is used to clear interrupt by mmu entry fault.
func (r *RegisterCachedbgintclrType) SetMmuentryfaultintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedbgintclrFieldMmuentryfaultintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedbgintclrFieldMmuentryfaultintclrMask)
	}
}

// RegisterCachedbgstatus0Type register description
type RegisterCachedbgstatus0Type uint32

func (r *RegisterCachedbgstatus0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachedbgstatus0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachedbgstatus0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachedbgstatus0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachedbgstatus0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachedbgstatus0FieldIbus0acsmskicachestShift = 0
	RegisterCachedbgstatus0FieldIbus0acsmskicachestMask  = 0x1
)

// GetIbus0acsmskicachest The bit is used to indicate interrupt by cpu access icache while the ibus0 is disabled or icache is disabled which include speculative access.
func (r *RegisterCachedbgstatus0Type) GetIbus0acsmskicachest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus0FieldIbus0acsmskicachestMask) != 0
}

const (
	RegisterCachedbgstatus0FieldIbus1acsmskicachestShift = 1
	RegisterCachedbgstatus0FieldIbus1acsmskicachestMask  = 0x2
)

// GetIbus1acsmskicachest The bit is used to indicate interrupt by cpu access icache while the ibus1 is disabled or icache is disabled which include speculative access.
func (r *RegisterCachedbgstatus0Type) GetIbus1acsmskicachest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus0FieldIbus1acsmskicachestMask) != 0
}

const (
	RegisterCachedbgstatus0FieldIbus2acsmskicachestShift = 2
	RegisterCachedbgstatus0FieldIbus2acsmskicachestMask  = 0x4
)

// GetIbus2acsmskicachest The bit is used to indicate interrupt by cpu access icache while the ibus2 is disabled or icache is disabled which include speculative access.
func (r *RegisterCachedbgstatus0Type) GetIbus2acsmskicachest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus0FieldIbus2acsmskicachestMask) != 0
}

const (
	RegisterCachedbgstatus0FieldIbus0acscntovfstShift = 4
	RegisterCachedbgstatus0FieldIbus0acscntovfstMask  = 0x10
)

// GetIbus0acscntovfst The bit is used to indicate interrupt by ibus0 counter overflow.
func (r *RegisterCachedbgstatus0Type) GetIbus0acscntovfst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus0FieldIbus0acscntovfstMask) != 0
}

const (
	RegisterCachedbgstatus0FieldIbus1acscntovfstShift = 5
	RegisterCachedbgstatus0FieldIbus1acscntovfstMask  = 0x20
)

// GetIbus1acscntovfst The bit is used to indicate interrupt by ibus1 counter overflow.
func (r *RegisterCachedbgstatus0Type) GetIbus1acscntovfst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus0FieldIbus1acscntovfstMask) != 0
}

const (
	RegisterCachedbgstatus0FieldIbus2acscntovfstShift = 6
	RegisterCachedbgstatus0FieldIbus2acscntovfstMask  = 0x40
)

// GetIbus2acscntovfst The bit is used to indicate interrupt by ibus2 counter overflow.
func (r *RegisterCachedbgstatus0Type) GetIbus2acscntovfst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus0FieldIbus2acscntovfstMask) != 0
}

const (
	RegisterCachedbgstatus0FieldIbus0acsmisscntovfstShift = 8
	RegisterCachedbgstatus0FieldIbus0acsmisscntovfstMask  = 0x100
)

// GetIbus0acsmisscntovfst The bit is used to indicate interrupt by ibus0 miss counter overflow.
func (r *RegisterCachedbgstatus0Type) GetIbus0acsmisscntovfst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus0FieldIbus0acsmisscntovfstMask) != 0
}

const (
	RegisterCachedbgstatus0FieldIbus1acsmisscntovfstShift = 9
	RegisterCachedbgstatus0FieldIbus1acsmisscntovfstMask  = 0x200
)

// GetIbus1acsmisscntovfst The bit is used to indicate interrupt by ibus1 miss counter overflow.
func (r *RegisterCachedbgstatus0Type) GetIbus1acsmisscntovfst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus0FieldIbus1acsmisscntovfstMask) != 0
}

const (
	RegisterCachedbgstatus0FieldIbus2acsmisscntovfstShift = 10
	RegisterCachedbgstatus0FieldIbus2acsmisscntovfstMask  = 0x400
)

// GetIbus2acsmisscntovfst The bit is used to indicate interrupt by ibus2 miss counter overflow.
func (r *RegisterCachedbgstatus0Type) GetIbus2acsmisscntovfst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus0FieldIbus2acsmisscntovfstMask) != 0
}

const (
	RegisterCachedbgstatus0FieldIbus0abandoncntovfstShift = 12
	RegisterCachedbgstatus0FieldIbus0abandoncntovfstMask  = 0x1000
)

// GetIbus0abandoncntovfst The bit is used to indicate interrupt by ibus0 abandon counter overflow.
func (r *RegisterCachedbgstatus0Type) GetIbus0abandoncntovfst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus0FieldIbus0abandoncntovfstMask) != 0
}

const (
	RegisterCachedbgstatus0FieldIbus1abandoncntovfstShift = 13
	RegisterCachedbgstatus0FieldIbus1abandoncntovfstMask  = 0x2000
)

// GetIbus1abandoncntovfst The bit is used to indicate interrupt by ibus1 abandon counter overflow.
func (r *RegisterCachedbgstatus0Type) GetIbus1abandoncntovfst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus0FieldIbus1abandoncntovfstMask) != 0
}

const (
	RegisterCachedbgstatus0FieldIbus2abandoncntovfstShift = 14
	RegisterCachedbgstatus0FieldIbus2abandoncntovfstMask  = 0x4000
)

// GetIbus2abandoncntovfst The bit is used to indicate interrupt by ibus2 abandon counter overflow.
func (r *RegisterCachedbgstatus0Type) GetIbus2abandoncntovfst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus0FieldIbus2abandoncntovfstMask) != 0
}

const (
	RegisterCachedbgstatus0FieldIcpreloadmisscntovfstShift = 16
	RegisterCachedbgstatus0FieldIcpreloadmisscntovfstMask  = 0x10000
)

// GetIcpreloadmisscntovfst The bit is used to indicate interrupt by pre-load miss counter overflow.
func (r *RegisterCachedbgstatus0Type) GetIcpreloadmisscntovfst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus0FieldIcpreloadmisscntovfstMask) != 0
}

const (
	RegisterCachedbgstatus0FieldIcpreloadcntovfstShift = 18
	RegisterCachedbgstatus0FieldIcpreloadcntovfstMask  = 0x40000
)

// GetIcpreloadcntovfst The bit is used to indicate interrupt by pre-load counter overflow.
func (r *RegisterCachedbgstatus0Type) GetIcpreloadcntovfst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus0FieldIcpreloadcntovfstMask) != 0
}

const (
	RegisterCachedbgstatus0FieldIcsyncsizefaultstShift = 19
	RegisterCachedbgstatus0FieldIcsyncsizefaultstMask  = 0x80000
)

// GetIcsyncsizefaultst The bit is used to indicate interrupt by manual sync configurations fault.
func (r *RegisterCachedbgstatus0Type) GetIcsyncsizefaultst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus0FieldIcsyncsizefaultstMask) != 0
}

const (
	RegisterCachedbgstatus0FieldIcpreloadsizefaultstShift = 20
	RegisterCachedbgstatus0FieldIcpreloadsizefaultstMask  = 0x100000
)

// GetIcpreloadsizefaultst The bit is used to indicate interrupt by manual pre-load configurations fault.
func (r *RegisterCachedbgstatus0Type) GetIcpreloadsizefaultst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus0FieldIcpreloadsizefaultstMask) != 0
}

const (
	RegisterCachedbgstatus0FieldIcacherejectstShift = 21
	RegisterCachedbgstatus0FieldIcacherejectstMask  = 0x200000
)

// GetIcacherejectst The bit is used to indicate interrupt by authentication fail.
func (r *RegisterCachedbgstatus0Type) GetIcacherejectst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus0FieldIcacherejectstMask) != 0
}

const (
	RegisterCachedbgstatus0FieldIcachesetpreloadilgstShift = 22
	RegisterCachedbgstatus0FieldIcachesetpreloadilgstMask  = 0x400000
)

// GetIcachesetpreloadilgst The bit is used to indicate interrupt by illegal writing preload registers of icache while icache is busy to issue lock,sync and pre-load operations.
func (r *RegisterCachedbgstatus0Type) GetIcachesetpreloadilgst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus0FieldIcachesetpreloadilgstMask) != 0
}

const (
	RegisterCachedbgstatus0FieldIcachesetsyncilgstShift = 23
	RegisterCachedbgstatus0FieldIcachesetsyncilgstMask  = 0x800000
)

// GetIcachesetsyncilgst The bit is used to indicate interrupt by illegal writing sync registers of icache while icache is busy to issue lock,sync and pre-load operations.
func (r *RegisterCachedbgstatus0Type) GetIcachesetsyncilgst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus0FieldIcachesetsyncilgstMask) != 0
}

const (
	RegisterCachedbgstatus0FieldIcachesetlockilgstShift = 24
	RegisterCachedbgstatus0FieldIcachesetlockilgstMask  = 0x1000000
)

// GetIcachesetlockilgst The bit is used to indicate interrupt by illegal writing lock registers of icache while icache is busy to issue lock,sync or pre-load operations.
func (r *RegisterCachedbgstatus0Type) GetIcachesetlockilgst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus0FieldIcachesetlockilgstMask) != 0
}

// RegisterCachedbgstatus1Type register description
type RegisterCachedbgstatus1Type uint32

func (r *RegisterCachedbgstatus1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachedbgstatus1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachedbgstatus1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachedbgstatus1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachedbgstatus1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachedbgstatus1FieldDbus0acsmskdcachestShift = 0
	RegisterCachedbgstatus1FieldDbus0acsmskdcachestMask  = 0x1
)

// GetDbus0acsmskdcachest The bit is used to indicate interrupt by cpu access dcache while the dbus0 is disabled or dcache is disabled which include speculative access.
func (r *RegisterCachedbgstatus1Type) GetDbus0acsmskdcachest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus1FieldDbus0acsmskdcachestMask) != 0
}

const (
	RegisterCachedbgstatus1FieldDbus1acsmskdcachestShift = 1
	RegisterCachedbgstatus1FieldDbus1acsmskdcachestMask  = 0x2
)

// GetDbus1acsmskdcachest The bit is used to indicate interrupt by cpu access dcache while the dbus1 is disabled or dcache is disabled which include speculative access.
func (r *RegisterCachedbgstatus1Type) GetDbus1acsmskdcachest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus1FieldDbus1acsmskdcachestMask) != 0
}

const (
	RegisterCachedbgstatus1FieldDbus2acsmskdcachestShift = 2
	RegisterCachedbgstatus1FieldDbus2acsmskdcachestMask  = 0x4
)

// GetDbus2acsmskdcachest The bit is used to indicate interrupt by cpu access dcache while the dbus2 is disabled or dcache is disabled which include speculative access.
func (r *RegisterCachedbgstatus1Type) GetDbus2acsmskdcachest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus1FieldDbus2acsmskdcachestMask) != 0
}

const (
	RegisterCachedbgstatus1FieldDbus0acscntovfstShift = 4
	RegisterCachedbgstatus1FieldDbus0acscntovfstMask  = 0x10
)

// GetDbus0acscntovfst The bit is used to indicate interrupt by dbus0 counter overflow.
func (r *RegisterCachedbgstatus1Type) GetDbus0acscntovfst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus1FieldDbus0acscntovfstMask) != 0
}

const (
	RegisterCachedbgstatus1FieldDbus1acscntovfstShift = 5
	RegisterCachedbgstatus1FieldDbus1acscntovfstMask  = 0x20
)

// GetDbus1acscntovfst The bit is used to indicate interrupt by dbus1 counter overflow.
func (r *RegisterCachedbgstatus1Type) GetDbus1acscntovfst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus1FieldDbus1acscntovfstMask) != 0
}

const (
	RegisterCachedbgstatus1FieldDbus2acscntovfstShift = 6
	RegisterCachedbgstatus1FieldDbus2acscntovfstMask  = 0x40
)

// GetDbus2acscntovfst The bit is used to indicate interrupt by dbus2 counter overflow.
func (r *RegisterCachedbgstatus1Type) GetDbus2acscntovfst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus1FieldDbus2acscntovfstMask) != 0
}

const (
	RegisterCachedbgstatus1FieldDbus0acsmisscntovfstShift = 8
	RegisterCachedbgstatus1FieldDbus0acsmisscntovfstMask  = 0x100
)

// GetDbus0acsmisscntovfst The bit is used to indicate interrupt by dbus0 miss counter overflow.
func (r *RegisterCachedbgstatus1Type) GetDbus0acsmisscntovfst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus1FieldDbus0acsmisscntovfstMask) != 0
}

const (
	RegisterCachedbgstatus1FieldDbus1acsmisscntovfstShift = 9
	RegisterCachedbgstatus1FieldDbus1acsmisscntovfstMask  = 0x200
)

// GetDbus1acsmisscntovfst The bit is used to indicate interrupt by dbus1 miss counter overflow.
func (r *RegisterCachedbgstatus1Type) GetDbus1acsmisscntovfst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus1FieldDbus1acsmisscntovfstMask) != 0
}

const (
	RegisterCachedbgstatus1FieldDbus2acsmisscntovfstShift = 10
	RegisterCachedbgstatus1FieldDbus2acsmisscntovfstMask  = 0x400
)

// GetDbus2acsmisscntovfst The bit is used to indicate interrupt by dbus2 miss counter overflow.
func (r *RegisterCachedbgstatus1Type) GetDbus2acsmisscntovfst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus1FieldDbus2acsmisscntovfstMask) != 0
}

const (
	RegisterCachedbgstatus1FieldDbus0acswbcntovfstShift = 12
	RegisterCachedbgstatus1FieldDbus0acswbcntovfstMask  = 0x1000
)

// GetDbus0acswbcntovfst The bit is used to indicate interrupt by dbus0 eviction counter overflow.
func (r *RegisterCachedbgstatus1Type) GetDbus0acswbcntovfst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus1FieldDbus0acswbcntovfstMask) != 0
}

const (
	RegisterCachedbgstatus1FieldDbus1acswbcntovfstShift = 13
	RegisterCachedbgstatus1FieldDbus1acswbcntovfstMask  = 0x2000
)

// GetDbus1acswbcntovfst The bit is used to indicate interrupt by dbus1 eviction counter overflow.
func (r *RegisterCachedbgstatus1Type) GetDbus1acswbcntovfst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus1FieldDbus1acswbcntovfstMask) != 0
}

const (
	RegisterCachedbgstatus1FieldDbus2acswbcntovfstShift = 14
	RegisterCachedbgstatus1FieldDbus2acswbcntovfstMask  = 0x4000
)

// GetDbus2acswbcntovfst The bit is used to indicate interrupt by dbus2 eviction counter overflow.
func (r *RegisterCachedbgstatus1Type) GetDbus2acswbcntovfst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus1FieldDbus2acswbcntovfstMask) != 0
}

const (
	RegisterCachedbgstatus1FieldDbus0abandoncntovfstShift = 16
	RegisterCachedbgstatus1FieldDbus0abandoncntovfstMask  = 0x10000
)

// GetDbus0abandoncntovfst The bit is used to indicate interrupt by dbus0 abandon counter overflow.
func (r *RegisterCachedbgstatus1Type) GetDbus0abandoncntovfst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus1FieldDbus0abandoncntovfstMask) != 0
}

const (
	RegisterCachedbgstatus1FieldDbus1abandoncntovfstShift = 17
	RegisterCachedbgstatus1FieldDbus1abandoncntovfstMask  = 0x20000
)

// GetDbus1abandoncntovfst The bit is used to indicate interrupt by dbus1 abandon counter overflow.
func (r *RegisterCachedbgstatus1Type) GetDbus1abandoncntovfst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus1FieldDbus1abandoncntovfstMask) != 0
}

const (
	RegisterCachedbgstatus1FieldDbus2abandoncntovfstShift = 18
	RegisterCachedbgstatus1FieldDbus2abandoncntovfstMask  = 0x40000
)

// GetDbus2abandoncntovfst The bit is used to indicate interrupt by dbus2 abandon counter overflow.
func (r *RegisterCachedbgstatus1Type) GetDbus2abandoncntovfst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus1FieldDbus2abandoncntovfstMask) != 0
}

const (
	RegisterCachedbgstatus1FieldDcpreloadmisscntovfstShift = 20
	RegisterCachedbgstatus1FieldDcpreloadmisscntovfstMask  = 0x100000
)

// GetDcpreloadmisscntovfst The bit is used to indicate interrupt by pre-load miss counter overflow.
func (r *RegisterCachedbgstatus1Type) GetDcpreloadmisscntovfst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus1FieldDcpreloadmisscntovfstMask) != 0
}

const (
	RegisterCachedbgstatus1FieldDcpreloadevictcntovfstShift = 21
	RegisterCachedbgstatus1FieldDcpreloadevictcntovfstMask  = 0x200000
)

// GetDcpreloadevictcntovfst The bit is used to indicate interrupt by pre-load eviction counter overflow.
func (r *RegisterCachedbgstatus1Type) GetDcpreloadevictcntovfst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus1FieldDcpreloadevictcntovfstMask) != 0
}

const (
	RegisterCachedbgstatus1FieldDcpreloadcntovfstShift = 22
	RegisterCachedbgstatus1FieldDcpreloadcntovfstMask  = 0x400000
)

// GetDcpreloadcntovfst The bit is used to indicate interrupt by pre-load counter overflow.
func (r *RegisterCachedbgstatus1Type) GetDcpreloadcntovfst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus1FieldDcpreloadcntovfstMask) != 0
}

const (
	RegisterCachedbgstatus1FieldDcsyncsizefaultstShift = 23
	RegisterCachedbgstatus1FieldDcsyncsizefaultstMask  = 0x800000
)

// GetDcsyncsizefaultst The bit is used to indicate interrupt by manual sync configurations fault.
func (r *RegisterCachedbgstatus1Type) GetDcsyncsizefaultst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus1FieldDcsyncsizefaultstMask) != 0
}

const (
	RegisterCachedbgstatus1FieldDcpreloadsizefaultstShift = 24
	RegisterCachedbgstatus1FieldDcpreloadsizefaultstMask  = 0x1000000
)

// GetDcpreloadsizefaultst The bit is used to indicate interrupt by manual pre-load configurations fault.
func (r *RegisterCachedbgstatus1Type) GetDcpreloadsizefaultst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus1FieldDcpreloadsizefaultstMask) != 0
}

const (
	RegisterCachedbgstatus1FieldDcachewriteflashstShift = 25
	RegisterCachedbgstatus1FieldDcachewriteflashstMask  = 0x2000000
)

// GetDcachewriteflashst The bit is used to indicate interrupt by dcache trying to write flash.
func (r *RegisterCachedbgstatus1Type) GetDcachewriteflashst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus1FieldDcachewriteflashstMask) != 0
}

const (
	RegisterCachedbgstatus1FieldDcacherejectstShift = 26
	RegisterCachedbgstatus1FieldDcacherejectstMask  = 0x4000000
)

// GetDcacherejectst The bit is used to indicate interrupt by authentication fail.
func (r *RegisterCachedbgstatus1Type) GetDcacherejectst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus1FieldDcacherejectstMask) != 0
}

const (
	RegisterCachedbgstatus1FieldDcachesetpreloadilgstShift = 27
	RegisterCachedbgstatus1FieldDcachesetpreloadilgstMask  = 0x8000000
)

// GetDcachesetpreloadilgst The bit is used to indicate interrupt by illegal writing preload registers of icache while icache is busy to issue lock,sync and pre-load operations.
func (r *RegisterCachedbgstatus1Type) GetDcachesetpreloadilgst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus1FieldDcachesetpreloadilgstMask) != 0
}

const (
	RegisterCachedbgstatus1FieldDcachesetsyncilgstShift = 28
	RegisterCachedbgstatus1FieldDcachesetsyncilgstMask  = 0x10000000
)

// GetDcachesetsyncilgst The bit is used to indicate interrupt by illegal writing sync registers of icache while icache is busy to issue lock,sync and pre-load operations.
func (r *RegisterCachedbgstatus1Type) GetDcachesetsyncilgst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus1FieldDcachesetsyncilgstMask) != 0
}

const (
	RegisterCachedbgstatus1FieldDcachesetlockilgstShift = 29
	RegisterCachedbgstatus1FieldDcachesetlockilgstMask  = 0x20000000
)

// GetDcachesetlockilgst The bit is used to indicate interrupt by illegal writing lock registers of icache while icache is busy to issue lock,sync or pre-load operations.
func (r *RegisterCachedbgstatus1Type) GetDcachesetlockilgst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus1FieldDcachesetlockilgstMask) != 0
}

const (
	RegisterCachedbgstatus1FieldMmuentryfaultstShift = 30
	RegisterCachedbgstatus1FieldMmuentryfaultstMask  = 0x40000000
)

// GetMmuentryfaultst The bit is used to indicate interrupt by mmu entry fault.
func (r *RegisterCachedbgstatus1Type) GetMmuentryfaultst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedbgstatus1FieldMmuentryfaultstMask) != 0
}

// RegisterProcacheacscntclrType register description
type RegisterProcacheacscntclrType uint32

func (r *RegisterProcacheacscntclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcacheacscntclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcacheacscntclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcacheacscntclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcacheacscntclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcacheacscntclrFieldProdcacheacscntclrShift = 0
	RegisterProcacheacscntclrFieldProdcacheacscntclrMask  = 0x1
)

// SetProdcacheacscntclr The bit is used to clear dcache counter which include DC_PRELOAD_CNT_REG, DC_PRELOAD_EVICT_CNT_REG, DC_PRELOAD_MISS_CNT_REG, DBUS0-2_ABANDON_CNT_REG, DBUS0-2_ACS_WB_CNT_REG, DBUS0-2_ACS_MISS_CNT_REG and DBUS0-2_ACS_CNT_REG.
func (r *RegisterProcacheacscntclrType) SetProdcacheacscntclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcacheacscntclrFieldProdcacheacscntclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcacheacscntclrFieldProdcacheacscntclrMask)
	}
}

const (
	RegisterProcacheacscntclrFieldProicacheacscntclrShift = 1
	RegisterProcacheacscntclrFieldProicacheacscntclrMask  = 0x2
)

// SetProicacheacscntclr The bit is used to clear icache counter which include IC_PRELOAD_CNT_REG, IC_PRELOAD_MISS_CNT_REG, IBUS0-2_ABANDON_CNT_REG, IBUS0-2_ACS_MISS_CNT_REG and IBUS0-2_ACS_CNT_REG.
func (r *RegisterProcacheacscntclrType) SetProicacheacscntclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcacheacscntclrFieldProicacheacscntclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcacheacscntclrFieldProicacheacscntclrMask)
	}
}

// RegisterProdcacherejectstType register description
type RegisterProdcacherejectstType uint32

func (r *RegisterProdcacherejectstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdcacherejectstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdcacherejectstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdcacherejectstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdcacherejectstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdcacherejectstFieldProdcachetagattrShift = 0
	RegisterProdcacherejectstFieldProdcachetagattrMask  = 0x7
)

// GetProdcachetagattr The bits are used to indicate the attribute of data from external memory when authentication fail. 0: invalidate, 1: execute-able, 2: read-able, 4: write-able.
func (r *RegisterProdcacherejectstType) GetProdcachetagattr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProdcacherejectstFieldProdcachetagattrMask) >> RegisterProdcacherejectstFieldProdcachetagattrShift)
}

const (
	RegisterProdcacherejectstFieldProdcachecpuattrShift = 3
	RegisterProdcacherejectstFieldProdcachecpuattrMask  = 0x38
)

// GetProdcachecpuattr The bits are used to indicate the attribute of CPU access dcache when authentication fail. 0: invalidate, 1: execute-able, 2: read-able, 4: write-able.
func (r *RegisterProdcacherejectstType) GetProdcachecpuattr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProdcacherejectstFieldProdcachecpuattrMask) >> RegisterProdcacherejectstFieldProdcachecpuattrShift)
}

// RegisterProdcacherejectvaddrType register description
type RegisterProdcacherejectvaddrType uint32

func (r *RegisterProdcacherejectvaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdcacherejectvaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdcacherejectvaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdcacherejectvaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdcacherejectvaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdcacherejectvaddrFieldProdcachecpuvaddrShift = 0
	RegisterProdcacherejectvaddrFieldProdcachecpuvaddrMask  = 0xffffffff
)

// GetProdcachecpuvaddr The bits are used to indicate the virtual address of CPU access dcache when authentication fail.
func (r *RegisterProdcacherejectvaddrType) GetProdcachecpuvaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProdcacherejectvaddrFieldProdcachecpuvaddrMask) >> RegisterProdcacherejectvaddrFieldProdcachecpuvaddrShift)
}

// RegisterProicacherejectstType register description
type RegisterProicacherejectstType uint32

func (r *RegisterProicacherejectstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProicacherejectstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProicacherejectstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProicacherejectstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProicacherejectstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProicacherejectstFieldProicachetagattrShift = 0
	RegisterProicacherejectstFieldProicachetagattrMask  = 0x7
)

// GetProicachetagattr The bits are used to indicate the attribute of data from external memory when authentication fail. 0: invalidate, 1: execute-able, 2: read-able, 4: write-able.
func (r *RegisterProicacherejectstType) GetProicachetagattr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProicacherejectstFieldProicachetagattrMask) >> RegisterProicacherejectstFieldProicachetagattrShift)
}

const (
	RegisterProicacherejectstFieldProicachecpuattrShift = 3
	RegisterProicacherejectstFieldProicachecpuattrMask  = 0x38
)

// GetProicachecpuattr The bits are used to indicate the attribute of CPU access icache when authentication fail. 0: invalidate, 1: execute-able, 2: read-able
func (r *RegisterProicacherejectstType) GetProicachecpuattr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProicacherejectstFieldProicachecpuattrMask) >> RegisterProicacherejectstFieldProicachecpuattrShift)
}

// RegisterProicacherejectvaddrType register description
type RegisterProicacherejectvaddrType uint32

func (r *RegisterProicacherejectvaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProicacherejectvaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProicacherejectvaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProicacherejectvaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProicacherejectvaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProicacherejectvaddrFieldProicachecpuvaddrShift = 0
	RegisterProicacherejectvaddrFieldProicachecpuvaddrMask  = 0xffffffff
)

// GetProicachecpuvaddr The bits are used to indicate the virtual address of CPU access icache when authentication fail.
func (r *RegisterProicacherejectvaddrType) GetProicachecpuvaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProicacherejectvaddrFieldProicachecpuvaddrMask) >> RegisterProicacherejectvaddrFieldProicachecpuvaddrShift)
}

// RegisterProcachemmufaultcontentType register description
type RegisterProcachemmufaultcontentType uint32

func (r *RegisterProcachemmufaultcontentType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcachemmufaultcontentType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcachemmufaultcontentType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcachemmufaultcontentType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcachemmufaultcontentType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcachemmufaultcontentFieldProcachemmufaultcontentShift = 0
	RegisterProcachemmufaultcontentFieldProcachemmufaultcontentMask  = 0x1ffff
)

// GetProcachemmufaultcontent The bits are used to indicate the content of mmu entry which cause mmu fault..
func (r *RegisterProcachemmufaultcontentType) GetProcachemmufaultcontent() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProcachemmufaultcontentFieldProcachemmufaultcontentMask) >> RegisterProcachemmufaultcontentFieldProcachemmufaultcontentShift)
}

const (
	RegisterProcachemmufaultcontentFieldProcachemmufaultcodeShift = 17
	RegisterProcachemmufaultcontentFieldProcachemmufaultcodeMask  = 0xe0000
)

// GetProcachemmufaultcode The bits are used to indicate the operations which cause mmu fault occurrence. 0: default, 1: cpu miss, 2: preload miss, 3: flush, 4: cpu miss evict recovery address, 5: load miss evict recovery address, 6: external dma tx, 7: external dma rx
func (r *RegisterProcachemmufaultcontentType) GetProcachemmufaultcode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcachemmufaultcontentFieldProcachemmufaultcodeMask) >> RegisterProcachemmufaultcontentFieldProcachemmufaultcodeShift)
}

// RegisterProcachemmufaultvaddrType register description
type RegisterProcachemmufaultvaddrType uint32

func (r *RegisterProcachemmufaultvaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcachemmufaultvaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcachemmufaultvaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcachemmufaultvaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcachemmufaultvaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcachemmufaultvaddrFieldProcachemmufaultvaddrShift = 0
	RegisterProcachemmufaultvaddrFieldProcachemmufaultvaddrMask  = 0xffffffff
)

// GetProcachemmufaultvaddr The bits are used to indicate the virtual address which cause mmu fault..
func (r *RegisterProcachemmufaultvaddrType) GetProcachemmufaultvaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProcachemmufaultvaddrFieldProcachemmufaultvaddrMask) >> RegisterProcachemmufaultvaddrFieldProcachemmufaultvaddrShift)
}

// RegisterProcachewraparoundctrlType register description
type RegisterProcachewraparoundctrlType uint32

func (r *RegisterProcachewraparoundctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcachewraparoundctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcachewraparoundctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcachewraparoundctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcachewraparoundctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcachewraparoundctrlFieldProcacheflashwraparoundShift = 0
	RegisterProcachewraparoundctrlFieldProcacheflashwraparoundMask  = 0x1
)

// GetProcacheflashwraparound The bit is used to enable wrap around mode when read data from flash.
func (r *RegisterProcachewraparoundctrlType) GetProcacheflashwraparound() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcachewraparoundctrlFieldProcacheflashwraparoundMask) != 0
}

// SetProcacheflashwraparound The bit is used to enable wrap around mode when read data from flash.
func (r *RegisterProcachewraparoundctrlType) SetProcacheflashwraparound(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcachewraparoundctrlFieldProcacheflashwraparoundMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcachewraparoundctrlFieldProcacheflashwraparoundMask)
	}
}

const (
	RegisterProcachewraparoundctrlFieldProcachesramrdwraparoundShift = 1
	RegisterProcachewraparoundctrlFieldProcachesramrdwraparoundMask  = 0x2
)

// GetProcachesramrdwraparound The bit is used to enable wrap around mode when read data from spiram.
func (r *RegisterProcachewraparoundctrlType) GetProcachesramrdwraparound() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcachewraparoundctrlFieldProcachesramrdwraparoundMask) != 0
}

// SetProcachesramrdwraparound The bit is used to enable wrap around mode when read data from spiram.
func (r *RegisterProcachewraparoundctrlType) SetProcachesramrdwraparound(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcachewraparoundctrlFieldProcachesramrdwraparoundMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcachewraparoundctrlFieldProcachesramrdwraparoundMask)
	}
}

// RegisterProcachemmupowerctrlType register description
type RegisterProcachemmupowerctrlType uint32

func (r *RegisterProcachemmupowerctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcachemmupowerctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcachemmupowerctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcachemmupowerctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcachemmupowerctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcachemmupowerctrlFieldProcachemmumemforceonShift = 0
	RegisterProcachemmupowerctrlFieldProcachemmumemforceonMask  = 0x1
)

// GetProcachemmumemforceon The bit is used to enable clock gating to save power when access mmu memory, 0: enable, 1: disable
func (r *RegisterProcachemmupowerctrlType) GetProcachemmumemforceon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcachemmupowerctrlFieldProcachemmumemforceonMask) != 0
}

// SetProcachemmumemforceon The bit is used to enable clock gating to save power when access mmu memory, 0: enable, 1: disable
func (r *RegisterProcachemmupowerctrlType) SetProcachemmumemforceon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcachemmupowerctrlFieldProcachemmumemforceonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcachemmupowerctrlFieldProcachemmumemforceonMask)
	}
}

const (
	RegisterProcachemmupowerctrlFieldProcachemmumemforcepdShift = 1
	RegisterProcachemmupowerctrlFieldProcachemmumemforcepdMask  = 0x2
)

// GetProcachemmumemforcepd The bit is used to power mmu memory down, 0: follow_rtc_lslp_pd, 1: power down
func (r *RegisterProcachemmupowerctrlType) GetProcachemmumemforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcachemmupowerctrlFieldProcachemmumemforcepdMask) != 0
}

// SetProcachemmumemforcepd The bit is used to power mmu memory down, 0: follow_rtc_lslp_pd, 1: power down
func (r *RegisterProcachemmupowerctrlType) SetProcachemmumemforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcachemmupowerctrlFieldProcachemmumemforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcachemmupowerctrlFieldProcachemmumemforcepdMask)
	}
}

const (
	RegisterProcachemmupowerctrlFieldProcachemmumemforcepuShift = 2
	RegisterProcachemmupowerctrlFieldProcachemmumemforcepuMask  = 0x4
)

// GetProcachemmumemforcepu The bit is used to power mmu memory down, 0: follow_rtc_lslp_pd, 1: power up
func (r *RegisterProcachemmupowerctrlType) GetProcachemmumemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcachemmupowerctrlFieldProcachemmumemforcepuMask) != 0
}

// SetProcachemmumemforcepu The bit is used to power mmu memory down, 0: follow_rtc_lslp_pd, 1: power up
func (r *RegisterProcachemmupowerctrlType) SetProcachemmumemforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcachemmupowerctrlFieldProcachemmumemforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcachemmupowerctrlFieldProcachemmumemforcepuMask)
	}
}

// RegisterProcachestateType register description
type RegisterProcachestateType uint32

func (r *RegisterProcachestateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcachestateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcachestateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcachestateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcachestateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcachestateFieldProicachestateShift = 0
	RegisterProcachestateFieldProicachestateMask  = 0xfff
)

// GetProicachestate The bit is used to indicate icache main fsm is in idle state or not. 1: in idle state, 0: not in idle state
func (r *RegisterProcachestateType) GetProicachestate() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterProcachestateFieldProicachestateMask) >> RegisterProcachestateFieldProicachestateShift)
}

const (
	RegisterProcachestateFieldProdcachestateShift = 12
	RegisterProcachestateFieldProdcachestateMask  = 0xfff000
)

// GetProdcachestate The bit is used to indicate dcache main fsm is in idle state or not. 1: in idle state, 0: not in idle state
func (r *RegisterProcachestateType) GetProdcachestate() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterProcachestateFieldProdcachestateMask) >> RegisterProcachestateFieldProdcachestateShift)
}

// RegisterCacheencryptdecryptrecorddisableType register description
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

// RegisterCacheencryptdecryptclkforceonType register description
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
	RegisterCacheencryptdecryptclkforceonFieldClkforceondbencryptShift = 0
	RegisterCacheencryptdecryptclkforceonFieldClkforceondbencryptMask  = 0x1
)

// GetClkforceondbencrypt The bit is used to close clock gating of encrypt clock. 1: close gating, 0: open clock gating.
func (r *RegisterCacheencryptdecryptclkforceonType) GetClkforceondbencrypt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheencryptdecryptclkforceonFieldClkforceondbencryptMask) != 0
}

// SetClkforceondbencrypt The bit is used to close clock gating of encrypt clock. 1: close gating, 0: open clock gating.
func (r *RegisterCacheencryptdecryptclkforceonType) SetClkforceondbencrypt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheencryptdecryptclkforceonFieldClkforceondbencryptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheencryptdecryptclkforceonFieldClkforceondbencryptMask)
	}
}

const (
	RegisterCacheencryptdecryptclkforceonFieldClkforceong0cbdecryptShift = 1
	RegisterCacheencryptdecryptclkforceonFieldClkforceong0cbdecryptMask  = 0x2
)

// GetClkforceong0cbdecrypt The bit is used to close clock gating of decrypt clock. 1: close gating, 0: open clock gating.
func (r *RegisterCacheencryptdecryptclkforceonType) GetClkforceong0cbdecrypt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheencryptdecryptclkforceonFieldClkforceong0cbdecryptMask) != 0
}

// SetClkforceong0cbdecrypt The bit is used to close clock gating of decrypt clock. 1: close gating, 0: open clock gating.
func (r *RegisterCacheencryptdecryptclkforceonType) SetClkforceong0cbdecrypt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheencryptdecryptclkforceonFieldClkforceong0cbdecryptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheencryptdecryptclkforceonFieldClkforceong0cbdecryptMask)
	}
}

const (
	RegisterCacheencryptdecryptclkforceonFieldClkforceonautomaticencryptdecryptShift = 2
	RegisterCacheencryptdecryptclkforceonFieldClkforceonautomaticencryptdecryptMask  = 0x4
)

// GetClkforceonautomaticencryptdecrypt The bit is used to close clock gating of encrypt and decrypt clock. 1: close gating, 0: open clock gating.
func (r *RegisterCacheencryptdecryptclkforceonType) GetClkforceonautomaticencryptdecrypt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheencryptdecryptclkforceonFieldClkforceonautomaticencryptdecryptMask) != 0
}

// SetClkforceonautomaticencryptdecrypt The bit is used to close clock gating of encrypt and decrypt clock. 1: close gating, 0: open clock gating.
func (r *RegisterCacheencryptdecryptclkforceonType) SetClkforceonautomaticencryptdecrypt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheencryptdecryptclkforceonFieldClkforceonautomaticencryptdecryptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheencryptdecryptclkforceonFieldClkforceonautomaticencryptdecryptMask)
	}
}

// RegisterCachebridgearbiterctrlType register description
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

// GetAllocwbholdarbiter Reserved.
func (r *RegisterCachebridgearbiterctrlType) GetAllocwbholdarbiter() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachebridgearbiterctrlFieldAllocwbholdarbiterMask) != 0
}

// SetAllocwbholdarbiter Reserved.
func (r *RegisterCachebridgearbiterctrlType) SetAllocwbholdarbiter(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachebridgearbiterctrlFieldAllocwbholdarbiterMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachebridgearbiterctrlFieldAllocwbholdarbiterMask)
	}
}

// RegisterCachepreloadintctrlType register description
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
	RegisterCachepreloadintctrlFieldProicachepreloadintstShift = 0
	RegisterCachepreloadintctrlFieldProicachepreloadintstMask  = 0x1
)

// GetProicachepreloadintst The bit is used to indicate the interrupt by icache pre-load done.
func (r *RegisterCachepreloadintctrlType) GetProicachepreloadintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachepreloadintctrlFieldProicachepreloadintstMask) != 0
}

const (
	RegisterCachepreloadintctrlFieldProicachepreloadintenaShift = 1
	RegisterCachepreloadintctrlFieldProicachepreloadintenaMask  = 0x2
)

// GetProicachepreloadintena The bit is used to enable the interrupt by icache pre-load done.
func (r *RegisterCachepreloadintctrlType) GetProicachepreloadintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachepreloadintctrlFieldProicachepreloadintenaMask) != 0
}

// SetProicachepreloadintena The bit is used to enable the interrupt by icache pre-load done.
func (r *RegisterCachepreloadintctrlType) SetProicachepreloadintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachepreloadintctrlFieldProicachepreloadintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachepreloadintctrlFieldProicachepreloadintenaMask)
	}
}

const (
	RegisterCachepreloadintctrlFieldProicachepreloadintclrShift = 2
	RegisterCachepreloadintctrlFieldProicachepreloadintclrMask  = 0x4
)

// SetProicachepreloadintclr The bit is used to clear the interrupt by icache pre-load done.
func (r *RegisterCachepreloadintctrlType) SetProicachepreloadintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachepreloadintctrlFieldProicachepreloadintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachepreloadintctrlFieldProicachepreloadintclrMask)
	}
}

const (
	RegisterCachepreloadintctrlFieldProdcachepreloadintstShift = 3
	RegisterCachepreloadintctrlFieldProdcachepreloadintstMask  = 0x8
)

// GetProdcachepreloadintst The bit is used to indicate the interrupt by dcache pre-load done.
func (r *RegisterCachepreloadintctrlType) GetProdcachepreloadintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachepreloadintctrlFieldProdcachepreloadintstMask) != 0
}

const (
	RegisterCachepreloadintctrlFieldProdcachepreloadintenaShift = 4
	RegisterCachepreloadintctrlFieldProdcachepreloadintenaMask  = 0x10
)

// GetProdcachepreloadintena The bit is used to enable the interrupt by dcache pre-load done.
func (r *RegisterCachepreloadintctrlType) GetProdcachepreloadintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachepreloadintctrlFieldProdcachepreloadintenaMask) != 0
}

// SetProdcachepreloadintena The bit is used to enable the interrupt by dcache pre-load done.
func (r *RegisterCachepreloadintctrlType) SetProdcachepreloadintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachepreloadintctrlFieldProdcachepreloadintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachepreloadintctrlFieldProdcachepreloadintenaMask)
	}
}

const (
	RegisterCachepreloadintctrlFieldProdcachepreloadintclrShift = 5
	RegisterCachepreloadintctrlFieldProdcachepreloadintclrMask  = 0x20
)

// SetProdcachepreloadintclr The bit is used to clear the interrupt by dcache pre-load done.
func (r *RegisterCachepreloadintctrlType) SetProdcachepreloadintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachepreloadintctrlFieldProdcachepreloadintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachepreloadintctrlFieldProdcachepreloadintclrMask)
	}
}

// RegisterCachesyncintctrlType register description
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
	RegisterCachesyncintctrlFieldProicachesyncintstShift = 0
	RegisterCachesyncintctrlFieldProicachesyncintstMask  = 0x1
)

// GetProicachesyncintst The bit is used to indicate the interrupt by icache sync done.
func (r *RegisterCachesyncintctrlType) GetProicachesyncintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachesyncintctrlFieldProicachesyncintstMask) != 0
}

const (
	RegisterCachesyncintctrlFieldProicachesyncintenaShift = 1
	RegisterCachesyncintctrlFieldProicachesyncintenaMask  = 0x2
)

// GetProicachesyncintena The bit is used to enable the interrupt by icache sync done.
func (r *RegisterCachesyncintctrlType) GetProicachesyncintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachesyncintctrlFieldProicachesyncintenaMask) != 0
}

// SetProicachesyncintena The bit is used to enable the interrupt by icache sync done.
func (r *RegisterCachesyncintctrlType) SetProicachesyncintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachesyncintctrlFieldProicachesyncintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachesyncintctrlFieldProicachesyncintenaMask)
	}
}

const (
	RegisterCachesyncintctrlFieldProicachesyncintclrShift = 2
	RegisterCachesyncintctrlFieldProicachesyncintclrMask  = 0x4
)

// SetProicachesyncintclr The bit is used to clear the interrupt by icache sync done.
func (r *RegisterCachesyncintctrlType) SetProicachesyncintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachesyncintctrlFieldProicachesyncintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachesyncintctrlFieldProicachesyncintclrMask)
	}
}

const (
	RegisterCachesyncintctrlFieldProdcachesyncintstShift = 3
	RegisterCachesyncintctrlFieldProdcachesyncintstMask  = 0x8
)

// GetProdcachesyncintst The bit is used to indicate the interrupt by dcache sync done.
func (r *RegisterCachesyncintctrlType) GetProdcachesyncintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachesyncintctrlFieldProdcachesyncintstMask) != 0
}

const (
	RegisterCachesyncintctrlFieldProdcachesyncintenaShift = 4
	RegisterCachesyncintctrlFieldProdcachesyncintenaMask  = 0x10
)

// GetProdcachesyncintena The bit is used to enable the interrupt by dcache sync done.
func (r *RegisterCachesyncintctrlType) GetProdcachesyncintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachesyncintctrlFieldProdcachesyncintenaMask) != 0
}

// SetProdcachesyncintena The bit is used to enable the interrupt by dcache sync done.
func (r *RegisterCachesyncintctrlType) SetProdcachesyncintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachesyncintctrlFieldProdcachesyncintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachesyncintctrlFieldProdcachesyncintenaMask)
	}
}

const (
	RegisterCachesyncintctrlFieldProdcachesyncintclrShift = 5
	RegisterCachesyncintctrlFieldProdcachesyncintclrMask  = 0x20
)

// SetProdcachesyncintclr The bit is used to clear the interrupt by dcache sync done.
func (r *RegisterCachesyncintctrlType) SetProdcachesyncintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachesyncintctrlFieldProdcachesyncintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachesyncintctrlFieldProdcachesyncintclrMask)
	}
}

// RegisterCacheconfmiscType register description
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
	RegisterCacheconfmiscFieldProcacheignorepreloadmmuentryfaultShift = 0
	RegisterCacheconfmiscFieldProcacheignorepreloadmmuentryfaultMask  = 0x1
)

// GetProcacheignorepreloadmmuentryfault The bit is used to disable checking mmu entry fault by preload operation.
func (r *RegisterCacheconfmiscType) GetProcacheignorepreloadmmuentryfault() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheconfmiscFieldProcacheignorepreloadmmuentryfaultMask) != 0
}

// SetProcacheignorepreloadmmuentryfault The bit is used to disable checking mmu entry fault by preload operation.
func (r *RegisterCacheconfmiscType) SetProcacheignorepreloadmmuentryfault(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheconfmiscFieldProcacheignorepreloadmmuentryfaultMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheconfmiscFieldProcacheignorepreloadmmuentryfaultMask)
	}
}

const (
	RegisterCacheconfmiscFieldProcacheignoresyncmmuentryfaultShift = 1
	RegisterCacheconfmiscFieldProcacheignoresyncmmuentryfaultMask  = 0x2
)

// GetProcacheignoresyncmmuentryfault The bit is used to disable checking mmu entry fault by sync operation.
func (r *RegisterCacheconfmiscType) GetProcacheignoresyncmmuentryfault() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheconfmiscFieldProcacheignoresyncmmuentryfaultMask) != 0
}

// SetProcacheignoresyncmmuentryfault The bit is used to disable checking mmu entry fault by sync operation.
func (r *RegisterCacheconfmiscType) SetProcacheignoresyncmmuentryfault(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheconfmiscFieldProcacheignoresyncmmuentryfaultMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheconfmiscFieldProcacheignoresyncmmuentryfaultMask)
	}
}

// RegisterClockgateType register description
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

// GetClken Reserved.
func (r *RegisterClockgateType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClockgateFieldClkenMask) != 0
}

// SetClken Reserved.
func (r *RegisterClockgateType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClockgateFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClockgateFieldClkenMask)
	}
}

// RegisterProextmemregdateType register description
type RegisterProextmemregdateType uint32

func (r *RegisterProextmemregdateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProextmemregdateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProextmemregdateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProextmemregdateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProextmemregdateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProextmemregdateFieldProextmemregdateShift = 0
	RegisterProextmemregdateFieldProextmemregdateMask  = 0xfffffff
)

// GetProextmemregdate Reserved.
func (r *RegisterProextmemregdateType) GetProextmemregdate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProextmemregdateFieldProextmemregdateMask) >> RegisterProextmemregdateFieldProextmemregdateShift)
}

// SetProextmemregdate Reserved.
func (r *RegisterProextmemregdateType) SetProextmemregdate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProextmemregdateFieldProextmemregdateMask)|(uint32(value)<<RegisterProextmemregdateFieldProextmemregdateShift))
}
