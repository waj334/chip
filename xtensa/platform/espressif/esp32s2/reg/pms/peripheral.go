//go:build xtensa && lx7 && esp32s2

package pms

import (
	"unsafe"
	"volatile"
)

var (
	Pms = (*_pms)(unsafe.Pointer(uintptr(0x3f4c1000)))
)

type _pms struct {
	Sdio0               RegisterSdio0Type
	Sdio1               RegisterSdio1Type
	Macdump0            RegisterMacdump0Type
	Macdump1            RegisterMacdump1Type
	Proiram00           RegisterProiram00Type
	Proiram01           RegisterProiram01Type
	Proiram02           RegisterProiram02Type
	Proiram03           RegisterProiram03Type
	Proiram04           RegisterProiram04Type
	Proiram05           RegisterProiram05Type
	Prodram00           RegisterProdram00Type
	Prodram01           RegisterProdram01Type
	Prodram02           RegisterProdram02Type
	Prodram03           RegisterProdram03Type
	Prodram04           RegisterProdram04Type
	Prodport0           RegisterProdport0Type
	Prodport1           RegisterProdport1Type
	Prodport2           RegisterProdport2Type
	Prodport3           RegisterProdport3Type
	Prodport4           RegisterProdport4Type
	Prodport5           RegisterProdport5Type
	Prodport6           RegisterProdport6Type
	Prodport7           RegisterProdport7Type
	Proahb0             RegisterProahb0Type
	Proahb1             RegisterProahb1Type
	Proahb2             RegisterProahb2Type
	Proahb3             RegisterProahb3Type
	Proahb4             RegisterProahb4Type
	Protrace0           RegisterProtrace0Type
	Protrace1           RegisterProtrace1Type
	Procache0           RegisterProcache0Type
	Procache1           RegisterProcache1Type
	Procache2           RegisterProcache2Type
	Procache3           RegisterProcache3Type
	Procache4           RegisterProcache4Type
	Dmaapbi0            RegisterDmaapbi0Type
	Dmaapbi1            RegisterDmaapbi1Type
	Dmaapbi2            RegisterDmaapbi2Type
	Dmaapbi3            RegisterDmaapbi3Type
	Dmarxi0             RegisterDmarxi0Type
	Dmarxi1             RegisterDmarxi1Type
	Dmarxi2             RegisterDmarxi2Type
	Dmarxi3             RegisterDmarxi3Type
	Dmatxi0             RegisterDmatxi0Type
	Dmatxi1             RegisterDmatxi1Type
	Dmatxi2             RegisterDmatxi2Type
	Dmatxi3             RegisterDmatxi3Type
	Probootlocation0    RegisterProbootlocation0Type
	Probootlocation1    RegisterProbootlocation1Type
	Cachesource0        RegisterCachesource0Type
	Cachesource1        RegisterCachesource1Type
	Apbperipheral0      RegisterApbperipheral0Type
	Apbperipheral1      RegisterApbperipheral1Type
	Occupy0             RegisterOccupy0Type
	Occupy1             RegisterOccupy1Type
	Occupy2             RegisterOccupy2Type
	Occupy3             RegisterOccupy3Type
	Cachetagaccess0     RegisterCachetagaccess0Type
	Cachetagaccess1     RegisterCachetagaccess1Type
	Cachemmuaccess0     RegisterCachemmuaccess0Type
	Cachemmuaccess1     RegisterCachemmuaccess1Type
	Apbperipheralintr   RegisterApbperipheralintrType
	Apbperipheralstatus RegisterApbperipheralstatusType
	Cpuperipheralintr   RegisterCpuperipheralintrType
	Cpuperipheralstatus RegisterCpuperipheralstatusType
	Clockgate           RegisterClockgateType
	_                   [3828]byte
	Date                RegisterDateType
}

// RegisterSdio0Type SDIO permission control register 0.
type RegisterSdio0Type uint32

func (r *RegisterSdio0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSdio0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSdio0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSdio0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSdio0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSdio0FieldSdiolockShift = 0
	RegisterSdio0FieldSdiolockMask  = 0x1
)

// GetSdiolock Lock register. Setting to 1 locks SDIO permission control registers.
func (r *RegisterSdio0Type) GetSdiolock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdio0FieldSdiolockMask) != 0
}

// SetSdiolock Lock register. Setting to 1 locks SDIO permission control registers.
func (r *RegisterSdio0Type) SetSdiolock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSdio0FieldSdiolockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSdio0FieldSdiolockMask)
	}
}

// RegisterSdio1Type SDIO permission control register 1.
type RegisterSdio1Type uint32

func (r *RegisterSdio1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSdio1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSdio1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSdio1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSdio1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSdio1FieldSdiodisableShift = 0
	RegisterSdio1FieldSdiodisableMask  = 0x1
)

// GetSdiodisable Setting to 1 disables the SDIO function.
func (r *RegisterSdio1Type) GetSdiodisable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdio1FieldSdiodisableMask) != 0
}

// SetSdiodisable Setting to 1 disables the SDIO function.
func (r *RegisterSdio1Type) SetSdiodisable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSdio1FieldSdiodisableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSdio1FieldSdiodisableMask)
	}
}

// RegisterMacdump0Type MAC dump permission control register 0.
type RegisterMacdump0Type uint32

func (r *RegisterMacdump0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMacdump0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMacdump0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMacdump0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMacdump0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMacdump0FieldMacdumplockShift = 0
	RegisterMacdump0FieldMacdumplockMask  = 0x1
)

// GetMacdumplock Lock register. Setting to 1 locks MAC dump permission control registers.
func (r *RegisterMacdump0Type) GetMacdumplock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMacdump0FieldMacdumplockMask) != 0
}

// SetMacdumplock Lock register. Setting to 1 locks MAC dump permission control registers.
func (r *RegisterMacdump0Type) SetMacdumplock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMacdump0FieldMacdumplockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMacdump0FieldMacdumplockMask)
	}
}

// RegisterMacdump1Type MAC dump permission control register 1.
type RegisterMacdump1Type uint32

func (r *RegisterMacdump1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMacdump1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMacdump1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMacdump1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMacdump1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMacdump1FieldMacdumpconnectShift = 0
	RegisterMacdump1FieldMacdumpconnectMask  = 0xfff
)

// GetMacdumpconnect Configure MAC dump connection.
func (r *RegisterMacdump1Type) GetMacdumpconnect() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterMacdump1FieldMacdumpconnectMask) >> RegisterMacdump1FieldMacdumpconnectShift)
}

// SetMacdumpconnect Configure MAC dump connection.
func (r *RegisterMacdump1Type) SetMacdumpconnect(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMacdump1FieldMacdumpconnectMask)|(uint32(value)<<RegisterMacdump1FieldMacdumpconnectShift))
}

// RegisterProiram00Type IBUS permission control register 0.
type RegisterProiram00Type uint32

func (r *RegisterProiram00Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProiram00Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProiram00Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProiram00Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProiram00Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProiram00FieldProiram0lockShift = 0
	RegisterProiram00FieldProiram0lockMask  = 0x1
)

// GetProiram0lock Lock register. Setting to 1 locks IBUS permission control registers.
func (r *RegisterProiram00Type) GetProiram0lock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProiram00FieldProiram0lockMask) != 0
}

// SetProiram0lock Lock register. Setting to 1 locks IBUS permission control registers.
func (r *RegisterProiram00Type) SetProiram0lock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProiram00FieldProiram0lockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProiram00FieldProiram0lockMask)
	}
}

// RegisterProiram01Type IBUS permission control register 1.
type RegisterProiram01Type uint32

func (r *RegisterProiram01Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProiram01Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProiram01Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProiram01Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProiram01Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProiram01FieldProiram0sram0fShift = 0
	RegisterProiram01FieldProiram0sram0fMask  = 0x1
)

// GetProiram0sram0f Setting to 1 grants IBUS permission to fetch SRAM Block 0.
func (r *RegisterProiram01Type) GetProiram0sram0f() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProiram01FieldProiram0sram0fMask) != 0
}

// SetProiram0sram0f Setting to 1 grants IBUS permission to fetch SRAM Block 0.
func (r *RegisterProiram01Type) SetProiram0sram0f(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProiram01FieldProiram0sram0fMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProiram01FieldProiram0sram0fMask)
	}
}

const (
	RegisterProiram01FieldProiram0sram0rShift = 1
	RegisterProiram01FieldProiram0sram0rMask  = 0x2
)

// GetProiram0sram0r Setting to 1 grants IBUS permission to read SRAM Block 0.
func (r *RegisterProiram01Type) GetProiram0sram0r() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProiram01FieldProiram0sram0rMask) != 0
}

// SetProiram0sram0r Setting to 1 grants IBUS permission to read SRAM Block 0.
func (r *RegisterProiram01Type) SetProiram0sram0r(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProiram01FieldProiram0sram0rMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProiram01FieldProiram0sram0rMask)
	}
}

const (
	RegisterProiram01FieldProiram0sram0wShift = 2
	RegisterProiram01FieldProiram0sram0wMask  = 0x4
)

// GetProiram0sram0w Setting to 1 grants IBUS permission to write SRAM Block 0.
func (r *RegisterProiram01Type) GetProiram0sram0w() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProiram01FieldProiram0sram0wMask) != 0
}

// SetProiram0sram0w Setting to 1 grants IBUS permission to write SRAM Block 0.
func (r *RegisterProiram01Type) SetProiram0sram0w(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProiram01FieldProiram0sram0wMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProiram01FieldProiram0sram0wMask)
	}
}

const (
	RegisterProiram01FieldProiram0sram1fShift = 3
	RegisterProiram01FieldProiram0sram1fMask  = 0x8
)

// GetProiram0sram1f Setting to 1 grants IBUS permission to fetch SRAM Block 1.
func (r *RegisterProiram01Type) GetProiram0sram1f() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProiram01FieldProiram0sram1fMask) != 0
}

// SetProiram0sram1f Setting to 1 grants IBUS permission to fetch SRAM Block 1.
func (r *RegisterProiram01Type) SetProiram0sram1f(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProiram01FieldProiram0sram1fMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProiram01FieldProiram0sram1fMask)
	}
}

const (
	RegisterProiram01FieldProiram0sram1rShift = 4
	RegisterProiram01FieldProiram0sram1rMask  = 0x10
)

// GetProiram0sram1r Setting to 1 grants IBUS permission to read SRAM Block 1.
func (r *RegisterProiram01Type) GetProiram0sram1r() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProiram01FieldProiram0sram1rMask) != 0
}

// SetProiram0sram1r Setting to 1 grants IBUS permission to read SRAM Block 1.
func (r *RegisterProiram01Type) SetProiram0sram1r(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProiram01FieldProiram0sram1rMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProiram01FieldProiram0sram1rMask)
	}
}

const (
	RegisterProiram01FieldProiram0sram1wShift = 5
	RegisterProiram01FieldProiram0sram1wMask  = 0x20
)

// GetProiram0sram1w Setting to 1 grants IBUS permission to write SRAM Block 1.
func (r *RegisterProiram01Type) GetProiram0sram1w() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProiram01FieldProiram0sram1wMask) != 0
}

// SetProiram0sram1w Setting to 1 grants IBUS permission to write SRAM Block 1.
func (r *RegisterProiram01Type) SetProiram0sram1w(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProiram01FieldProiram0sram1wMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProiram01FieldProiram0sram1wMask)
	}
}

const (
	RegisterProiram01FieldProiram0sram2fShift = 6
	RegisterProiram01FieldProiram0sram2fMask  = 0x40
)

// GetProiram0sram2f Setting to 1 grants IBUS permission to fetch SRAM Block 2.
func (r *RegisterProiram01Type) GetProiram0sram2f() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProiram01FieldProiram0sram2fMask) != 0
}

// SetProiram0sram2f Setting to 1 grants IBUS permission to fetch SRAM Block 2.
func (r *RegisterProiram01Type) SetProiram0sram2f(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProiram01FieldProiram0sram2fMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProiram01FieldProiram0sram2fMask)
	}
}

const (
	RegisterProiram01FieldProiram0sram2rShift = 7
	RegisterProiram01FieldProiram0sram2rMask  = 0x80
)

// GetProiram0sram2r Setting to 1 grants IBUS permission to read SRAM Block 2.
func (r *RegisterProiram01Type) GetProiram0sram2r() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProiram01FieldProiram0sram2rMask) != 0
}

// SetProiram0sram2r Setting to 1 grants IBUS permission to read SRAM Block 2.
func (r *RegisterProiram01Type) SetProiram0sram2r(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProiram01FieldProiram0sram2rMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProiram01FieldProiram0sram2rMask)
	}
}

const (
	RegisterProiram01FieldProiram0sram2wShift = 8
	RegisterProiram01FieldProiram0sram2wMask  = 0x100
)

// GetProiram0sram2w Setting to 1 grants IBUS permission to write SRAM Block 2.
func (r *RegisterProiram01Type) GetProiram0sram2w() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProiram01FieldProiram0sram2wMask) != 0
}

// SetProiram0sram2w Setting to 1 grants IBUS permission to write SRAM Block 2.
func (r *RegisterProiram01Type) SetProiram0sram2w(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProiram01FieldProiram0sram2wMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProiram01FieldProiram0sram2wMask)
	}
}

const (
	RegisterProiram01FieldProiram0sram3fShift = 9
	RegisterProiram01FieldProiram0sram3fMask  = 0x200
)

// GetProiram0sram3f Setting to 1 grants IBUS permission to fetch SRAM Block 3.
func (r *RegisterProiram01Type) GetProiram0sram3f() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProiram01FieldProiram0sram3fMask) != 0
}

// SetProiram0sram3f Setting to 1 grants IBUS permission to fetch SRAM Block 3.
func (r *RegisterProiram01Type) SetProiram0sram3f(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProiram01FieldProiram0sram3fMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProiram01FieldProiram0sram3fMask)
	}
}

const (
	RegisterProiram01FieldProiram0sram3rShift = 10
	RegisterProiram01FieldProiram0sram3rMask  = 0x400
)

// GetProiram0sram3r Setting to 1 grants IBUS permission to read SRAM Block 3.
func (r *RegisterProiram01Type) GetProiram0sram3r() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProiram01FieldProiram0sram3rMask) != 0
}

// SetProiram0sram3r Setting to 1 grants IBUS permission to read SRAM Block 3.
func (r *RegisterProiram01Type) SetProiram0sram3r(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProiram01FieldProiram0sram3rMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProiram01FieldProiram0sram3rMask)
	}
}

const (
	RegisterProiram01FieldProiram0sram3wShift = 11
	RegisterProiram01FieldProiram0sram3wMask  = 0x800
)

// GetProiram0sram3w Setting to 1 grants IBUS permission to write SRAM Block 3.
func (r *RegisterProiram01Type) GetProiram0sram3w() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProiram01FieldProiram0sram3wMask) != 0
}

// SetProiram0sram3w Setting to 1 grants IBUS permission to write SRAM Block 3.
func (r *RegisterProiram01Type) SetProiram0sram3w(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProiram01FieldProiram0sram3wMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProiram01FieldProiram0sram3wMask)
	}
}

// RegisterProiram02Type IBUS permission control register 2.
type RegisterProiram02Type uint32

func (r *RegisterProiram02Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProiram02Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProiram02Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProiram02Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProiram02Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProiram02FieldProiram0sram4spltaddrShift = 0
	RegisterProiram02FieldProiram0sram4spltaddrMask  = 0x1ffff
)

// GetProiram0sram4spltaddr Configure the split address of SRAM Block 4-21 for IBUS access.
func (r *RegisterProiram02Type) GetProiram0sram4spltaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProiram02FieldProiram0sram4spltaddrMask) >> RegisterProiram02FieldProiram0sram4spltaddrShift)
}

// SetProiram0sram4spltaddr Configure the split address of SRAM Block 4-21 for IBUS access.
func (r *RegisterProiram02Type) SetProiram0sram4spltaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProiram02FieldProiram0sram4spltaddrMask)|(uint32(value)<<RegisterProiram02FieldProiram0sram4spltaddrShift))
}

const (
	RegisterProiram02FieldProiram0sram4lfShift = 17
	RegisterProiram02FieldProiram0sram4lfMask  = 0x20000
)

// GetProiram0sram4lf Setting to 1 grants IBUS permission to fetch SRAM Block 4-21 low address region.
func (r *RegisterProiram02Type) GetProiram0sram4lf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProiram02FieldProiram0sram4lfMask) != 0
}

// SetProiram0sram4lf Setting to 1 grants IBUS permission to fetch SRAM Block 4-21 low address region.
func (r *RegisterProiram02Type) SetProiram0sram4lf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProiram02FieldProiram0sram4lfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProiram02FieldProiram0sram4lfMask)
	}
}

const (
	RegisterProiram02FieldProiram0sram4lrShift = 18
	RegisterProiram02FieldProiram0sram4lrMask  = 0x40000
)

// GetProiram0sram4lr Setting to 1 grants IBUS permission to read SRAM Block 4-21 low address region.
func (r *RegisterProiram02Type) GetProiram0sram4lr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProiram02FieldProiram0sram4lrMask) != 0
}

// SetProiram0sram4lr Setting to 1 grants IBUS permission to read SRAM Block 4-21 low address region.
func (r *RegisterProiram02Type) SetProiram0sram4lr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProiram02FieldProiram0sram4lrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProiram02FieldProiram0sram4lrMask)
	}
}

const (
	RegisterProiram02FieldProiram0sram4lwShift = 19
	RegisterProiram02FieldProiram0sram4lwMask  = 0x80000
)

// GetProiram0sram4lw Setting to 1 grants IBUS permission to write SRAM Block 4-21 low address region.
func (r *RegisterProiram02Type) GetProiram0sram4lw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProiram02FieldProiram0sram4lwMask) != 0
}

// SetProiram0sram4lw Setting to 1 grants IBUS permission to write SRAM Block 4-21 low address region.
func (r *RegisterProiram02Type) SetProiram0sram4lw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProiram02FieldProiram0sram4lwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProiram02FieldProiram0sram4lwMask)
	}
}

const (
	RegisterProiram02FieldProiram0sram4hfShift = 20
	RegisterProiram02FieldProiram0sram4hfMask  = 0x100000
)

// GetProiram0sram4hf Setting to 1 grants IBUS permission to fetch SRAM Block 4-21 high address region.
func (r *RegisterProiram02Type) GetProiram0sram4hf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProiram02FieldProiram0sram4hfMask) != 0
}

// SetProiram0sram4hf Setting to 1 grants IBUS permission to fetch SRAM Block 4-21 high address region.
func (r *RegisterProiram02Type) SetProiram0sram4hf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProiram02FieldProiram0sram4hfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProiram02FieldProiram0sram4hfMask)
	}
}

const (
	RegisterProiram02FieldProiram0sram4hrShift = 21
	RegisterProiram02FieldProiram0sram4hrMask  = 0x200000
)

// GetProiram0sram4hr Setting to 1 grants IBUS permission to read SRAM Block 4-21 high address region.
func (r *RegisterProiram02Type) GetProiram0sram4hr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProiram02FieldProiram0sram4hrMask) != 0
}

// SetProiram0sram4hr Setting to 1 grants IBUS permission to read SRAM Block 4-21 high address region.
func (r *RegisterProiram02Type) SetProiram0sram4hr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProiram02FieldProiram0sram4hrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProiram02FieldProiram0sram4hrMask)
	}
}

const (
	RegisterProiram02FieldProiram0sram4hwShift = 22
	RegisterProiram02FieldProiram0sram4hwMask  = 0x400000
)

// GetProiram0sram4hw Setting to 1 grants IBUS permission to write SRAM Block 4-21 high address region.
func (r *RegisterProiram02Type) GetProiram0sram4hw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProiram02FieldProiram0sram4hwMask) != 0
}

// SetProiram0sram4hw Setting to 1 grants IBUS permission to write SRAM Block 4-21 high address region.
func (r *RegisterProiram02Type) SetProiram0sram4hw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProiram02FieldProiram0sram4hwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProiram02FieldProiram0sram4hwMask)
	}
}

// RegisterProiram03Type IBUS permission control register 3.
type RegisterProiram03Type uint32

func (r *RegisterProiram03Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProiram03Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProiram03Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProiram03Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProiram03Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProiram03FieldProiram0rtcfastspltaddrShift = 0
	RegisterProiram03FieldProiram0rtcfastspltaddrMask  = 0x7ff
)

// GetProiram0rtcfastspltaddr Configure the split address of RTC FAST for IBUS access.
func (r *RegisterProiram03Type) GetProiram0rtcfastspltaddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterProiram03FieldProiram0rtcfastspltaddrMask) >> RegisterProiram03FieldProiram0rtcfastspltaddrShift)
}

// SetProiram0rtcfastspltaddr Configure the split address of RTC FAST for IBUS access.
func (r *RegisterProiram03Type) SetProiram0rtcfastspltaddr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProiram03FieldProiram0rtcfastspltaddrMask)|(uint32(value)<<RegisterProiram03FieldProiram0rtcfastspltaddrShift))
}

const (
	RegisterProiram03FieldProiram0rtcfastlfShift = 11
	RegisterProiram03FieldProiram0rtcfastlfMask  = 0x800
)

// GetProiram0rtcfastlf Setting to 1 grants IBUS permission to fetch RTC FAST low address region.
func (r *RegisterProiram03Type) GetProiram0rtcfastlf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProiram03FieldProiram0rtcfastlfMask) != 0
}

// SetProiram0rtcfastlf Setting to 1 grants IBUS permission to fetch RTC FAST low address region.
func (r *RegisterProiram03Type) SetProiram0rtcfastlf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProiram03FieldProiram0rtcfastlfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProiram03FieldProiram0rtcfastlfMask)
	}
}

const (
	RegisterProiram03FieldProiram0rtcfastlrShift = 12
	RegisterProiram03FieldProiram0rtcfastlrMask  = 0x1000
)

// GetProiram0rtcfastlr Setting to 1 grants IBUS permission to read RTC FAST low address region.
func (r *RegisterProiram03Type) GetProiram0rtcfastlr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProiram03FieldProiram0rtcfastlrMask) != 0
}

// SetProiram0rtcfastlr Setting to 1 grants IBUS permission to read RTC FAST low address region.
func (r *RegisterProiram03Type) SetProiram0rtcfastlr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProiram03FieldProiram0rtcfastlrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProiram03FieldProiram0rtcfastlrMask)
	}
}

const (
	RegisterProiram03FieldProiram0rtcfastlwShift = 13
	RegisterProiram03FieldProiram0rtcfastlwMask  = 0x2000
)

// GetProiram0rtcfastlw Setting to 1 grants IBUS permission to write RTC FAST low address region.
func (r *RegisterProiram03Type) GetProiram0rtcfastlw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProiram03FieldProiram0rtcfastlwMask) != 0
}

// SetProiram0rtcfastlw Setting to 1 grants IBUS permission to write RTC FAST low address region.
func (r *RegisterProiram03Type) SetProiram0rtcfastlw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProiram03FieldProiram0rtcfastlwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProiram03FieldProiram0rtcfastlwMask)
	}
}

const (
	RegisterProiram03FieldProiram0rtcfasthfShift = 14
	RegisterProiram03FieldProiram0rtcfasthfMask  = 0x4000
)

// GetProiram0rtcfasthf Setting to 1 grants IBUS permission to fetch RTC FAST high address region.
func (r *RegisterProiram03Type) GetProiram0rtcfasthf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProiram03FieldProiram0rtcfasthfMask) != 0
}

// SetProiram0rtcfasthf Setting to 1 grants IBUS permission to fetch RTC FAST high address region.
func (r *RegisterProiram03Type) SetProiram0rtcfasthf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProiram03FieldProiram0rtcfasthfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProiram03FieldProiram0rtcfasthfMask)
	}
}

const (
	RegisterProiram03FieldProiram0rtcfasthrShift = 15
	RegisterProiram03FieldProiram0rtcfasthrMask  = 0x8000
)

// GetProiram0rtcfasthr Setting to 1 grants IBUS permission to read RTC FAST high address region.
func (r *RegisterProiram03Type) GetProiram0rtcfasthr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProiram03FieldProiram0rtcfasthrMask) != 0
}

// SetProiram0rtcfasthr Setting to 1 grants IBUS permission to read RTC FAST high address region.
func (r *RegisterProiram03Type) SetProiram0rtcfasthr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProiram03FieldProiram0rtcfasthrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProiram03FieldProiram0rtcfasthrMask)
	}
}

const (
	RegisterProiram03FieldProiram0rtcfasthwShift = 16
	RegisterProiram03FieldProiram0rtcfasthwMask  = 0x10000
)

// GetProiram0rtcfasthw Setting to 1 grants IBUS permission to write RTC FAST high address region.
func (r *RegisterProiram03Type) GetProiram0rtcfasthw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProiram03FieldProiram0rtcfasthwMask) != 0
}

// SetProiram0rtcfasthw Setting to 1 grants IBUS permission to write RTC FAST high address region.
func (r *RegisterProiram03Type) SetProiram0rtcfasthw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProiram03FieldProiram0rtcfasthwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProiram03FieldProiram0rtcfasthwMask)
	}
}

// RegisterProiram04Type IBUS permission control register 4.
type RegisterProiram04Type uint32

func (r *RegisterProiram04Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProiram04Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProiram04Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProiram04Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProiram04Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProiram04FieldProiram0ilgclrShift = 0
	RegisterProiram04FieldProiram0ilgclrMask  = 0x1
)

// GetProiram0ilgclr The clear signal for IBUS access interrupt.
func (r *RegisterProiram04Type) GetProiram0ilgclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProiram04FieldProiram0ilgclrMask) != 0
}

// SetProiram0ilgclr The clear signal for IBUS access interrupt.
func (r *RegisterProiram04Type) SetProiram0ilgclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProiram04FieldProiram0ilgclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProiram04FieldProiram0ilgclrMask)
	}
}

const (
	RegisterProiram04FieldProiram0ilgenShift = 1
	RegisterProiram04FieldProiram0ilgenMask  = 0x2
)

// GetProiram0ilgen The enable signal for IBUS access interrupt.
func (r *RegisterProiram04Type) GetProiram0ilgen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProiram04FieldProiram0ilgenMask) != 0
}

// SetProiram0ilgen The enable signal for IBUS access interrupt.
func (r *RegisterProiram04Type) SetProiram0ilgen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProiram04FieldProiram0ilgenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProiram04FieldProiram0ilgenMask)
	}
}

const (
	RegisterProiram04FieldProiram0ilgintrShift = 2
	RegisterProiram04FieldProiram0ilgintrMask  = 0x4
)

// GetProiram0ilgintr IBUS access interrupt signal.
func (r *RegisterProiram04Type) GetProiram0ilgintr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProiram04FieldProiram0ilgintrMask) != 0
}

// RegisterProiram05Type IBUS status register.
type RegisterProiram05Type uint32

func (r *RegisterProiram05Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProiram05Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProiram05Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProiram05Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProiram05Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProiram05FieldProiram0ilgstShift = 0
	RegisterProiram05FieldProiram0ilgstMask  = 0x3fffff
)

// GetProiram0ilgst Record the illegitimate information of IBUS. [21:2]: store the bits [21:2] of IBUS address. [1]: 1 means data access, 0 means instruction access. [0]: 1 means write operation, 0 means read operation.
func (r *RegisterProiram05Type) GetProiram0ilgst() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProiram05FieldProiram0ilgstMask) >> RegisterProiram05FieldProiram0ilgstShift)
}

// RegisterProdram00Type DBUS permission control register 0.
type RegisterProdram00Type uint32

func (r *RegisterProdram00Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdram00Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdram00Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdram00Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdram00Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdram00FieldProdram0lockShift = 0
	RegisterProdram00FieldProdram0lockMask  = 0x1
)

// GetProdram0lock Lock register. Setting to 1 locks DBUS0 permission control registers.
func (r *RegisterProdram00Type) GetProdram0lock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdram00FieldProdram0lockMask) != 0
}

// SetProdram0lock Lock register. Setting to 1 locks DBUS0 permission control registers.
func (r *RegisterProdram00Type) SetProdram0lock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdram00FieldProdram0lockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdram00FieldProdram0lockMask)
	}
}

// RegisterProdram01Type DBUS permission control register 1.
type RegisterProdram01Type uint32

func (r *RegisterProdram01Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdram01Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdram01Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdram01Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdram01Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdram01FieldProdram0sram0rShift = 0
	RegisterProdram01FieldProdram0sram0rMask  = 0x1
)

// GetProdram0sram0r Setting to 1 grants DBUS0 permission to read SRAM Block 0.
func (r *RegisterProdram01Type) GetProdram0sram0r() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdram01FieldProdram0sram0rMask) != 0
}

// SetProdram0sram0r Setting to 1 grants DBUS0 permission to read SRAM Block 0.
func (r *RegisterProdram01Type) SetProdram0sram0r(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdram01FieldProdram0sram0rMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdram01FieldProdram0sram0rMask)
	}
}

const (
	RegisterProdram01FieldProdram0sram0wShift = 1
	RegisterProdram01FieldProdram0sram0wMask  = 0x2
)

// GetProdram0sram0w Setting to 1 grants DBUS0 permission to write SRAM Block 0.
func (r *RegisterProdram01Type) GetProdram0sram0w() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdram01FieldProdram0sram0wMask) != 0
}

// SetProdram0sram0w Setting to 1 grants DBUS0 permission to write SRAM Block 0.
func (r *RegisterProdram01Type) SetProdram0sram0w(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdram01FieldProdram0sram0wMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdram01FieldProdram0sram0wMask)
	}
}

const (
	RegisterProdram01FieldProdram0sram1rShift = 2
	RegisterProdram01FieldProdram0sram1rMask  = 0x4
)

// GetProdram0sram1r Setting to 1 grants DBUS0 permission to read SRAM Block 1.
func (r *RegisterProdram01Type) GetProdram0sram1r() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdram01FieldProdram0sram1rMask) != 0
}

// SetProdram0sram1r Setting to 1 grants DBUS0 permission to read SRAM Block 1.
func (r *RegisterProdram01Type) SetProdram0sram1r(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdram01FieldProdram0sram1rMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdram01FieldProdram0sram1rMask)
	}
}

const (
	RegisterProdram01FieldProdram0sram1wShift = 3
	RegisterProdram01FieldProdram0sram1wMask  = 0x8
)

// GetProdram0sram1w Setting to 1 grants DBUS0 permission to write SRAM Block 1.
func (r *RegisterProdram01Type) GetProdram0sram1w() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdram01FieldProdram0sram1wMask) != 0
}

// SetProdram0sram1w Setting to 1 grants DBUS0 permission to write SRAM Block 1.
func (r *RegisterProdram01Type) SetProdram0sram1w(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdram01FieldProdram0sram1wMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdram01FieldProdram0sram1wMask)
	}
}

const (
	RegisterProdram01FieldProdram0sram2rShift = 4
	RegisterProdram01FieldProdram0sram2rMask  = 0x10
)

// GetProdram0sram2r Setting to 1 grants DBUS0 permission to read SRAM Block 2.
func (r *RegisterProdram01Type) GetProdram0sram2r() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdram01FieldProdram0sram2rMask) != 0
}

// SetProdram0sram2r Setting to 1 grants DBUS0 permission to read SRAM Block 2.
func (r *RegisterProdram01Type) SetProdram0sram2r(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdram01FieldProdram0sram2rMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdram01FieldProdram0sram2rMask)
	}
}

const (
	RegisterProdram01FieldProdram0sram2wShift = 5
	RegisterProdram01FieldProdram0sram2wMask  = 0x20
)

// GetProdram0sram2w Setting to 1 grants DBUS0 permission to write SRAM Block 2.
func (r *RegisterProdram01Type) GetProdram0sram2w() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdram01FieldProdram0sram2wMask) != 0
}

// SetProdram0sram2w Setting to 1 grants DBUS0 permission to write SRAM Block 2.
func (r *RegisterProdram01Type) SetProdram0sram2w(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdram01FieldProdram0sram2wMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdram01FieldProdram0sram2wMask)
	}
}

const (
	RegisterProdram01FieldProdram0sram3rShift = 6
	RegisterProdram01FieldProdram0sram3rMask  = 0x40
)

// GetProdram0sram3r Setting to 1 grants DBUS0 permission to read SRAM Block 3.
func (r *RegisterProdram01Type) GetProdram0sram3r() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdram01FieldProdram0sram3rMask) != 0
}

// SetProdram0sram3r Setting to 1 grants DBUS0 permission to read SRAM Block 3.
func (r *RegisterProdram01Type) SetProdram0sram3r(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdram01FieldProdram0sram3rMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdram01FieldProdram0sram3rMask)
	}
}

const (
	RegisterProdram01FieldProdram0sram3wShift = 7
	RegisterProdram01FieldProdram0sram3wMask  = 0x80
)

// GetProdram0sram3w Setting to 1 grants DBUS0 permission to write SRAM Block 3.
func (r *RegisterProdram01Type) GetProdram0sram3w() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdram01FieldProdram0sram3wMask) != 0
}

// SetProdram0sram3w Setting to 1 grants DBUS0 permission to write SRAM Block 3.
func (r *RegisterProdram01Type) SetProdram0sram3w(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdram01FieldProdram0sram3wMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdram01FieldProdram0sram3wMask)
	}
}

const (
	RegisterProdram01FieldProdram0sram4spltaddrShift = 8
	RegisterProdram01FieldProdram0sram4spltaddrMask  = 0x1ffff00
)

// GetProdram0sram4spltaddr Configure the split address of SRAM Block 4-21 for DBUS0 access.
func (r *RegisterProdram01Type) GetProdram0sram4spltaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProdram01FieldProdram0sram4spltaddrMask) >> RegisterProdram01FieldProdram0sram4spltaddrShift)
}

// SetProdram0sram4spltaddr Configure the split address of SRAM Block 4-21 for DBUS0 access.
func (r *RegisterProdram01Type) SetProdram0sram4spltaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProdram01FieldProdram0sram4spltaddrMask)|(uint32(value)<<RegisterProdram01FieldProdram0sram4spltaddrShift))
}

const (
	RegisterProdram01FieldProdram0sram4lrShift = 25
	RegisterProdram01FieldProdram0sram4lrMask  = 0x2000000
)

// GetProdram0sram4lr Setting to 1 grants DBUS0 permission to read SRAM Block 4-21 low address region.
func (r *RegisterProdram01Type) GetProdram0sram4lr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdram01FieldProdram0sram4lrMask) != 0
}

// SetProdram0sram4lr Setting to 1 grants DBUS0 permission to read SRAM Block 4-21 low address region.
func (r *RegisterProdram01Type) SetProdram0sram4lr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdram01FieldProdram0sram4lrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdram01FieldProdram0sram4lrMask)
	}
}

const (
	RegisterProdram01FieldProdram0sram4lwShift = 26
	RegisterProdram01FieldProdram0sram4lwMask  = 0x4000000
)

// GetProdram0sram4lw Setting to 1 grants DBUS0 permission to write SRAM Block 4-21 low address region.
func (r *RegisterProdram01Type) GetProdram0sram4lw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdram01FieldProdram0sram4lwMask) != 0
}

// SetProdram0sram4lw Setting to 1 grants DBUS0 permission to write SRAM Block 4-21 low address region.
func (r *RegisterProdram01Type) SetProdram0sram4lw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdram01FieldProdram0sram4lwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdram01FieldProdram0sram4lwMask)
	}
}

const (
	RegisterProdram01FieldProdram0sram4hrShift = 27
	RegisterProdram01FieldProdram0sram4hrMask  = 0x8000000
)

// GetProdram0sram4hr Setting to 1 grants DBUS0 permission to read SRAM Block 4-21 high address region.
func (r *RegisterProdram01Type) GetProdram0sram4hr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdram01FieldProdram0sram4hrMask) != 0
}

// SetProdram0sram4hr Setting to 1 grants DBUS0 permission to read SRAM Block 4-21 high address region.
func (r *RegisterProdram01Type) SetProdram0sram4hr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdram01FieldProdram0sram4hrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdram01FieldProdram0sram4hrMask)
	}
}

const (
	RegisterProdram01FieldProdram0sram4hwShift = 28
	RegisterProdram01FieldProdram0sram4hwMask  = 0x10000000
)

// GetProdram0sram4hw Setting to 1 grants DBUS0 permission to write SRAM Block 4-21 high address region.
func (r *RegisterProdram01Type) GetProdram0sram4hw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdram01FieldProdram0sram4hwMask) != 0
}

// SetProdram0sram4hw Setting to 1 grants DBUS0 permission to write SRAM Block 4-21 high address region.
func (r *RegisterProdram01Type) SetProdram0sram4hw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdram01FieldProdram0sram4hwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdram01FieldProdram0sram4hwMask)
	}
}

// RegisterProdram02Type DBUS permission control register 2.
type RegisterProdram02Type uint32

func (r *RegisterProdram02Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdram02Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdram02Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdram02Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdram02Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdram02FieldProdram0rtcfastspltaddrShift = 0
	RegisterProdram02FieldProdram0rtcfastspltaddrMask  = 0x7ff
)

// GetProdram0rtcfastspltaddr Configure the split address of RTC FAST for DBUS0 access.
func (r *RegisterProdram02Type) GetProdram0rtcfastspltaddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterProdram02FieldProdram0rtcfastspltaddrMask) >> RegisterProdram02FieldProdram0rtcfastspltaddrShift)
}

// SetProdram0rtcfastspltaddr Configure the split address of RTC FAST for DBUS0 access.
func (r *RegisterProdram02Type) SetProdram0rtcfastspltaddr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProdram02FieldProdram0rtcfastspltaddrMask)|(uint32(value)<<RegisterProdram02FieldProdram0rtcfastspltaddrShift))
}

const (
	RegisterProdram02FieldProdram0rtcfastlrShift = 11
	RegisterProdram02FieldProdram0rtcfastlrMask  = 0x800
)

// GetProdram0rtcfastlr Setting to 1 grants DBUS0 permission to read RTC FAST low address region.
func (r *RegisterProdram02Type) GetProdram0rtcfastlr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdram02FieldProdram0rtcfastlrMask) != 0
}

// SetProdram0rtcfastlr Setting to 1 grants DBUS0 permission to read RTC FAST low address region.
func (r *RegisterProdram02Type) SetProdram0rtcfastlr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdram02FieldProdram0rtcfastlrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdram02FieldProdram0rtcfastlrMask)
	}
}

const (
	RegisterProdram02FieldProdram0rtcfastlwShift = 12
	RegisterProdram02FieldProdram0rtcfastlwMask  = 0x1000
)

// GetProdram0rtcfastlw Setting to 1 grants DBUS0 permission to write RTC FAST low address region.
func (r *RegisterProdram02Type) GetProdram0rtcfastlw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdram02FieldProdram0rtcfastlwMask) != 0
}

// SetProdram0rtcfastlw Setting to 1 grants DBUS0 permission to write RTC FAST low address region.
func (r *RegisterProdram02Type) SetProdram0rtcfastlw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdram02FieldProdram0rtcfastlwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdram02FieldProdram0rtcfastlwMask)
	}
}

const (
	RegisterProdram02FieldProdram0rtcfasthrShift = 13
	RegisterProdram02FieldProdram0rtcfasthrMask  = 0x2000
)

// GetProdram0rtcfasthr Setting to 1 grants DBUS0 permission to read RTC FAST high address region.
func (r *RegisterProdram02Type) GetProdram0rtcfasthr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdram02FieldProdram0rtcfasthrMask) != 0
}

// SetProdram0rtcfasthr Setting to 1 grants DBUS0 permission to read RTC FAST high address region.
func (r *RegisterProdram02Type) SetProdram0rtcfasthr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdram02FieldProdram0rtcfasthrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdram02FieldProdram0rtcfasthrMask)
	}
}

const (
	RegisterProdram02FieldProdram0rtcfasthwShift = 14
	RegisterProdram02FieldProdram0rtcfasthwMask  = 0x4000
)

// GetProdram0rtcfasthw Setting to 1 grants DBUS0 permission to write RTC FAST high address region.
func (r *RegisterProdram02Type) GetProdram0rtcfasthw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdram02FieldProdram0rtcfasthwMask) != 0
}

// SetProdram0rtcfasthw Setting to 1 grants DBUS0 permission to write RTC FAST high address region.
func (r *RegisterProdram02Type) SetProdram0rtcfasthw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdram02FieldProdram0rtcfasthwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdram02FieldProdram0rtcfasthwMask)
	}
}

// RegisterProdram03Type DBUS permission control register 3.
type RegisterProdram03Type uint32

func (r *RegisterProdram03Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdram03Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdram03Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdram03Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdram03Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdram03FieldProdram0ilgclrShift = 0
	RegisterProdram03FieldProdram0ilgclrMask  = 0x1
)

// GetProdram0ilgclr The clear signal for DBUS0 access interrupt.
func (r *RegisterProdram03Type) GetProdram0ilgclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdram03FieldProdram0ilgclrMask) != 0
}

// SetProdram0ilgclr The clear signal for DBUS0 access interrupt.
func (r *RegisterProdram03Type) SetProdram0ilgclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdram03FieldProdram0ilgclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdram03FieldProdram0ilgclrMask)
	}
}

const (
	RegisterProdram03FieldProdram0ilgenShift = 1
	RegisterProdram03FieldProdram0ilgenMask  = 0x2
)

// GetProdram0ilgen The enable signal for DBUS0 access interrupt.
func (r *RegisterProdram03Type) GetProdram0ilgen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdram03FieldProdram0ilgenMask) != 0
}

// SetProdram0ilgen The enable signal for DBUS0 access interrupt.
func (r *RegisterProdram03Type) SetProdram0ilgen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdram03FieldProdram0ilgenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdram03FieldProdram0ilgenMask)
	}
}

const (
	RegisterProdram03FieldProdram0ilgintrShift = 2
	RegisterProdram03FieldProdram0ilgintrMask  = 0x4
)

// GetProdram0ilgintr DBUS0 access interrupt signal.
func (r *RegisterProdram03Type) GetProdram0ilgintr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdram03FieldProdram0ilgintrMask) != 0
}

// RegisterProdram04Type DBUS status register.
type RegisterProdram04Type uint32

func (r *RegisterProdram04Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdram04Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdram04Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdram04Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdram04Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdram04FieldProdram0ilgstShift = 0
	RegisterProdram04FieldProdram0ilgstMask  = 0x3ffffff
)

// GetProdram0ilgst Record the illegitimate information of DBUS. [25:6]: store the bits [21:2] of DBUS address. [5]: 1 means atomic access, 0 means nonatomic access. [4]: 1 means write operation, 0 means read operation. [3:0]: DBUS0 bus byte enables.
func (r *RegisterProdram04Type) GetProdram0ilgst() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProdram04FieldProdram0ilgstMask) >> RegisterProdram04FieldProdram0ilgstShift)
}

// RegisterProdport0Type PeriBus1 permission control register 0.
type RegisterProdport0Type uint32

func (r *RegisterProdport0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdport0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdport0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdport0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdport0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdport0FieldProdportlockShift = 0
	RegisterProdport0FieldProdportlockMask  = 0x1
)

// GetProdportlock Lock register. Setting to 1 locks PeriBus1 permission control registers.
func (r *RegisterProdport0Type) GetProdportlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdport0FieldProdportlockMask) != 0
}

// SetProdportlock Lock register. Setting to 1 locks PeriBus1 permission control registers.
func (r *RegisterProdport0Type) SetProdportlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdport0FieldProdportlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdport0FieldProdportlockMask)
	}
}

// RegisterProdport1Type PeriBus1 permission control register 1.
type RegisterProdport1Type uint32

func (r *RegisterProdport1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdport1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdport1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdport1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdport1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdport1FieldProdportapbperipheralforbidShift = 0
	RegisterProdport1FieldProdportapbperipheralforbidMask  = 0x1
)

// GetProdportapbperipheralforbid Setting to 1 denies PeriBus1 bus???s access to APB peripheral.
func (r *RegisterProdport1Type) GetProdportapbperipheralforbid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdport1FieldProdportapbperipheralforbidMask) != 0
}

// SetProdportapbperipheralforbid Setting to 1 denies PeriBus1 bus???s access to APB peripheral.
func (r *RegisterProdport1Type) SetProdportapbperipheralforbid(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdport1FieldProdportapbperipheralforbidMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdport1FieldProdportapbperipheralforbidMask)
	}
}

const (
	RegisterProdport1FieldProdportrtcslowspltaddrShift = 1
	RegisterProdport1FieldProdportrtcslowspltaddrMask  = 0xffe
)

// GetProdportrtcslowspltaddr Configure the split address of RTC FAST for PeriBus1 access.
func (r *RegisterProdport1Type) GetProdportrtcslowspltaddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterProdport1FieldProdportrtcslowspltaddrMask) >> RegisterProdport1FieldProdportrtcslowspltaddrShift)
}

// SetProdportrtcslowspltaddr Configure the split address of RTC FAST for PeriBus1 access.
func (r *RegisterProdport1Type) SetProdportrtcslowspltaddr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProdport1FieldProdportrtcslowspltaddrMask)|(uint32(value)<<RegisterProdport1FieldProdportrtcslowspltaddrShift))
}

const (
	RegisterProdport1FieldProdportrtcslowlrShift = 12
	RegisterProdport1FieldProdportrtcslowlrMask  = 0x1000
)

// GetProdportrtcslowlr Setting to 1 grants PeriBus1 permission to read RTC FAST low address region.
func (r *RegisterProdport1Type) GetProdportrtcslowlr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdport1FieldProdportrtcslowlrMask) != 0
}

// SetProdportrtcslowlr Setting to 1 grants PeriBus1 permission to read RTC FAST low address region.
func (r *RegisterProdport1Type) SetProdportrtcslowlr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdport1FieldProdportrtcslowlrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdport1FieldProdportrtcslowlrMask)
	}
}

const (
	RegisterProdport1FieldProdportrtcslowlwShift = 13
	RegisterProdport1FieldProdportrtcslowlwMask  = 0x2000
)

// GetProdportrtcslowlw Setting to 1 grants PeriBus1 permission to write RTC FAST low address region.
func (r *RegisterProdport1Type) GetProdportrtcslowlw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdport1FieldProdportrtcslowlwMask) != 0
}

// SetProdportrtcslowlw Setting to 1 grants PeriBus1 permission to write RTC FAST low address region.
func (r *RegisterProdport1Type) SetProdportrtcslowlw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdport1FieldProdportrtcslowlwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdport1FieldProdportrtcslowlwMask)
	}
}

const (
	RegisterProdport1FieldProdportrtcslowhrShift = 14
	RegisterProdport1FieldProdportrtcslowhrMask  = 0x4000
)

// GetProdportrtcslowhr Setting to 1 grants PeriBus1 permission to read RTC FAST high address region.
func (r *RegisterProdport1Type) GetProdportrtcslowhr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdport1FieldProdportrtcslowhrMask) != 0
}

// SetProdportrtcslowhr Setting to 1 grants PeriBus1 permission to read RTC FAST high address region.
func (r *RegisterProdport1Type) SetProdportrtcslowhr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdport1FieldProdportrtcslowhrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdport1FieldProdportrtcslowhrMask)
	}
}

const (
	RegisterProdport1FieldProdportrtcslowhwShift = 15
	RegisterProdport1FieldProdportrtcslowhwMask  = 0x8000
)

// GetProdportrtcslowhw Setting to 1 grants PeriBus1 permission to write RTC FAST high address region.
func (r *RegisterProdport1Type) GetProdportrtcslowhw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdport1FieldProdportrtcslowhwMask) != 0
}

// SetProdportrtcslowhw Setting to 1 grants PeriBus1 permission to write RTC FAST high address region.
func (r *RegisterProdport1Type) SetProdportrtcslowhw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdport1FieldProdportrtcslowhwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdport1FieldProdportrtcslowhwMask)
	}
}

const (
	RegisterProdport1FieldProdportreservefifovalidShift = 16
	RegisterProdport1FieldProdportreservefifovalidMask  = 0xf0000
)

// GetProdportreservefifovalid Configure whether to enable read protection for user-configured FIFO address.
func (r *RegisterProdport1Type) GetProdportreservefifovalid() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProdport1FieldProdportreservefifovalidMask) >> RegisterProdport1FieldProdportreservefifovalidShift)
}

// SetProdportreservefifovalid Configure whether to enable read protection for user-configured FIFO address.
func (r *RegisterProdport1Type) SetProdportreservefifovalid(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProdport1FieldProdportreservefifovalidMask)|(uint32(value)<<RegisterProdport1FieldProdportreservefifovalidShift))
}

// RegisterProdport2Type PeriBus1 permission control register 2.
type RegisterProdport2Type uint32

func (r *RegisterProdport2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdport2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdport2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdport2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdport2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdport2FieldProdportreservefifo0Shift = 0
	RegisterProdport2FieldProdportreservefifo0Mask  = 0x3ffff
)

// GetProdportreservefifo0 Configure read-protection address 0.
func (r *RegisterProdport2Type) GetProdportreservefifo0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProdport2FieldProdportreservefifo0Mask) >> RegisterProdport2FieldProdportreservefifo0Shift)
}

// SetProdportreservefifo0 Configure read-protection address 0.
func (r *RegisterProdport2Type) SetProdportreservefifo0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProdport2FieldProdportreservefifo0Mask)|(uint32(value)<<RegisterProdport2FieldProdportreservefifo0Shift))
}

// RegisterProdport3Type PeriBus1 permission control register 3.
type RegisterProdport3Type uint32

func (r *RegisterProdport3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdport3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdport3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdport3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdport3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdport3FieldProdportreservefifo1Shift = 0
	RegisterProdport3FieldProdportreservefifo1Mask  = 0x3ffff
)

// GetProdportreservefifo1 Configure read-protection address 1.
func (r *RegisterProdport3Type) GetProdportreservefifo1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProdport3FieldProdportreservefifo1Mask) >> RegisterProdport3FieldProdportreservefifo1Shift)
}

// SetProdportreservefifo1 Configure read-protection address 1.
func (r *RegisterProdport3Type) SetProdportreservefifo1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProdport3FieldProdportreservefifo1Mask)|(uint32(value)<<RegisterProdport3FieldProdportreservefifo1Shift))
}

// RegisterProdport4Type PeriBus1 permission control register 4.
type RegisterProdport4Type uint32

func (r *RegisterProdport4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdport4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdport4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdport4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdport4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdport4FieldProdportreservefifo2Shift = 0
	RegisterProdport4FieldProdportreservefifo2Mask  = 0x3ffff
)

// GetProdportreservefifo2 Configure read-protection address 2.
func (r *RegisterProdport4Type) GetProdportreservefifo2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProdport4FieldProdportreservefifo2Mask) >> RegisterProdport4FieldProdportreservefifo2Shift)
}

// SetProdportreservefifo2 Configure read-protection address 2.
func (r *RegisterProdport4Type) SetProdportreservefifo2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProdport4FieldProdportreservefifo2Mask)|(uint32(value)<<RegisterProdport4FieldProdportreservefifo2Shift))
}

// RegisterProdport5Type PeriBus1 permission control register 5.
type RegisterProdport5Type uint32

func (r *RegisterProdport5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdport5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdport5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdport5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdport5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdport5FieldProdportreservefifo3Shift = 0
	RegisterProdport5FieldProdportreservefifo3Mask  = 0x3ffff
)

// GetProdportreservefifo3 Configure read-protection address 3.
func (r *RegisterProdport5Type) GetProdportreservefifo3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProdport5FieldProdportreservefifo3Mask) >> RegisterProdport5FieldProdportreservefifo3Shift)
}

// SetProdportreservefifo3 Configure read-protection address 3.
func (r *RegisterProdport5Type) SetProdportreservefifo3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProdport5FieldProdportreservefifo3Mask)|(uint32(value)<<RegisterProdport5FieldProdportreservefifo3Shift))
}

// RegisterProdport6Type PeriBus1 permission control register 6.
type RegisterProdport6Type uint32

func (r *RegisterProdport6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdport6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdport6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdport6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdport6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdport6FieldProdportilgclrShift = 0
	RegisterProdport6FieldProdportilgclrMask  = 0x1
)

// GetProdportilgclr The clear signal for PeriBus1 access interrupt.
func (r *RegisterProdport6Type) GetProdportilgclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdport6FieldProdportilgclrMask) != 0
}

// SetProdportilgclr The clear signal for PeriBus1 access interrupt.
func (r *RegisterProdport6Type) SetProdportilgclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdport6FieldProdportilgclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdport6FieldProdportilgclrMask)
	}
}

const (
	RegisterProdport6FieldProdportilgenShift = 1
	RegisterProdport6FieldProdportilgenMask  = 0x2
)

// GetProdportilgen The enable signal for PeriBus1 access interrupt.
func (r *RegisterProdport6Type) GetProdportilgen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdport6FieldProdportilgenMask) != 0
}

// SetProdportilgen The enable signal for PeriBus1 access interrupt.
func (r *RegisterProdport6Type) SetProdportilgen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdport6FieldProdportilgenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdport6FieldProdportilgenMask)
	}
}

const (
	RegisterProdport6FieldProdportilgintrShift = 2
	RegisterProdport6FieldProdportilgintrMask  = 0x4
)

// GetProdportilgintr PeriBus1 access interrupt signal.
func (r *RegisterProdport6Type) GetProdportilgintr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdport6FieldProdportilgintrMask) != 0
}

// RegisterProdport7Type PeriBus1 status register.
type RegisterProdport7Type uint32

func (r *RegisterProdport7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdport7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdport7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdport7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdport7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdport7FieldProdportilgstShift = 0
	RegisterProdport7FieldProdportilgstMask  = 0x3ffffff
)

// GetProdportilgst Record the illegitimate information of PeriBus1. [25:6]: store the bits [21:2] of PeriBus1 address. [5]: 1 means atomic access, 0 means nonatomic access. [4]: if bits [31:22] of PeriBus1 address are 0xfd, then the bit value is 1, otherwise it is 0. [3:0]: PeriBus1 byte enables.
func (r *RegisterProdport7Type) GetProdportilgst() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProdport7FieldProdportilgstMask) >> RegisterProdport7FieldProdportilgstShift)
}

// RegisterProahb0Type PeriBus2 permission control register 0.
type RegisterProahb0Type uint32

func (r *RegisterProahb0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProahb0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProahb0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProahb0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProahb0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProahb0FieldProahblockShift = 0
	RegisterProahb0FieldProahblockMask  = 0x1
)

// GetProahblock Lock register. Setting to 1 locks PeriBus2 permission control registers.
func (r *RegisterProahb0Type) GetProahblock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProahb0FieldProahblockMask) != 0
}

// SetProahblock Lock register. Setting to 1 locks PeriBus2 permission control registers.
func (r *RegisterProahb0Type) SetProahblock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProahb0FieldProahblockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProahb0FieldProahblockMask)
	}
}

// RegisterProahb1Type PeriBus2 permission control register 1.
type RegisterProahb1Type uint32

func (r *RegisterProahb1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProahb1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProahb1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProahb1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProahb1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProahb1FieldProahbrtcslow0spltaddrShift = 0
	RegisterProahb1FieldProahbrtcslow0spltaddrMask  = 0x7ff
)

// GetProahbrtcslow0spltaddr Configure the split address of RTCSlow_0 for PeriBus2 access.
func (r *RegisterProahb1Type) GetProahbrtcslow0spltaddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterProahb1FieldProahbrtcslow0spltaddrMask) >> RegisterProahb1FieldProahbrtcslow0spltaddrShift)
}

// SetProahbrtcslow0spltaddr Configure the split address of RTCSlow_0 for PeriBus2 access.
func (r *RegisterProahb1Type) SetProahbrtcslow0spltaddr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProahb1FieldProahbrtcslow0spltaddrMask)|(uint32(value)<<RegisterProahb1FieldProahbrtcslow0spltaddrShift))
}

const (
	RegisterProahb1FieldProahbrtcslow0lfShift = 11
	RegisterProahb1FieldProahbrtcslow0lfMask  = 0x800
)

// GetProahbrtcslow0lf Setting to 1 grants PeriBus2 permission to fetch RTCSlow_0 low address region.
func (r *RegisterProahb1Type) GetProahbrtcslow0lf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProahb1FieldProahbrtcslow0lfMask) != 0
}

// SetProahbrtcslow0lf Setting to 1 grants PeriBus2 permission to fetch RTCSlow_0 low address region.
func (r *RegisterProahb1Type) SetProahbrtcslow0lf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProahb1FieldProahbrtcslow0lfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProahb1FieldProahbrtcslow0lfMask)
	}
}

const (
	RegisterProahb1FieldProahbrtcslow0lrShift = 12
	RegisterProahb1FieldProahbrtcslow0lrMask  = 0x1000
)

// GetProahbrtcslow0lr Setting to 1 grants PeriBus2 permission to read RTCSlow_0 low address region.
func (r *RegisterProahb1Type) GetProahbrtcslow0lr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProahb1FieldProahbrtcslow0lrMask) != 0
}

// SetProahbrtcslow0lr Setting to 1 grants PeriBus2 permission to read RTCSlow_0 low address region.
func (r *RegisterProahb1Type) SetProahbrtcslow0lr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProahb1FieldProahbrtcslow0lrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProahb1FieldProahbrtcslow0lrMask)
	}
}

const (
	RegisterProahb1FieldProahbrtcslow0lwShift = 13
	RegisterProahb1FieldProahbrtcslow0lwMask  = 0x2000
)

// GetProahbrtcslow0lw Setting to 1 grants PeriBus2 permission to write RTCSlow_0 low address region.
func (r *RegisterProahb1Type) GetProahbrtcslow0lw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProahb1FieldProahbrtcslow0lwMask) != 0
}

// SetProahbrtcslow0lw Setting to 1 grants PeriBus2 permission to write RTCSlow_0 low address region.
func (r *RegisterProahb1Type) SetProahbrtcslow0lw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProahb1FieldProahbrtcslow0lwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProahb1FieldProahbrtcslow0lwMask)
	}
}

const (
	RegisterProahb1FieldProahbrtcslow0hfShift = 14
	RegisterProahb1FieldProahbrtcslow0hfMask  = 0x4000
)

// GetProahbrtcslow0hf Setting to 1 grants PeriBus2 permission to fetch RTCSlow_0 high address region.
func (r *RegisterProahb1Type) GetProahbrtcslow0hf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProahb1FieldProahbrtcslow0hfMask) != 0
}

// SetProahbrtcslow0hf Setting to 1 grants PeriBus2 permission to fetch RTCSlow_0 high address region.
func (r *RegisterProahb1Type) SetProahbrtcslow0hf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProahb1FieldProahbrtcslow0hfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProahb1FieldProahbrtcslow0hfMask)
	}
}

const (
	RegisterProahb1FieldProahbrtcslow0hrShift = 15
	RegisterProahb1FieldProahbrtcslow0hrMask  = 0x8000
)

// GetProahbrtcslow0hr Setting to 1 grants PeriBus2 permission to read RTCSlow_0 high address region.
func (r *RegisterProahb1Type) GetProahbrtcslow0hr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProahb1FieldProahbrtcslow0hrMask) != 0
}

// SetProahbrtcslow0hr Setting to 1 grants PeriBus2 permission to read RTCSlow_0 high address region.
func (r *RegisterProahb1Type) SetProahbrtcslow0hr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProahb1FieldProahbrtcslow0hrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProahb1FieldProahbrtcslow0hrMask)
	}
}

const (
	RegisterProahb1FieldProahbrtcslow0hwShift = 16
	RegisterProahb1FieldProahbrtcslow0hwMask  = 0x10000
)

// GetProahbrtcslow0hw Setting to 1 grants PeriBus2 permission to write RTCSlow_0 high address region.
func (r *RegisterProahb1Type) GetProahbrtcslow0hw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProahb1FieldProahbrtcslow0hwMask) != 0
}

// SetProahbrtcslow0hw Setting to 1 grants PeriBus2 permission to write RTCSlow_0 high address region.
func (r *RegisterProahb1Type) SetProahbrtcslow0hw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProahb1FieldProahbrtcslow0hwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProahb1FieldProahbrtcslow0hwMask)
	}
}

// RegisterProahb2Type PeriBus2 permission control register 2.
type RegisterProahb2Type uint32

func (r *RegisterProahb2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProahb2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProahb2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProahb2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProahb2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProahb2FieldProahbrtcslow1spltaddrShift = 0
	RegisterProahb2FieldProahbrtcslow1spltaddrMask  = 0x7ff
)

// GetProahbrtcslow1spltaddr Configure the split address of RTCSlow_1 for PeriBus2 access.
func (r *RegisterProahb2Type) GetProahbrtcslow1spltaddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterProahb2FieldProahbrtcslow1spltaddrMask) >> RegisterProahb2FieldProahbrtcslow1spltaddrShift)
}

// SetProahbrtcslow1spltaddr Configure the split address of RTCSlow_1 for PeriBus2 access.
func (r *RegisterProahb2Type) SetProahbrtcslow1spltaddr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProahb2FieldProahbrtcslow1spltaddrMask)|(uint32(value)<<RegisterProahb2FieldProahbrtcslow1spltaddrShift))
}

const (
	RegisterProahb2FieldProahbrtcslow1lfShift = 11
	RegisterProahb2FieldProahbrtcslow1lfMask  = 0x800
)

// GetProahbrtcslow1lf Setting to 1 grants PeriBus2 permission to fetch RTCSlow_1 low address region.
func (r *RegisterProahb2Type) GetProahbrtcslow1lf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProahb2FieldProahbrtcslow1lfMask) != 0
}

// SetProahbrtcslow1lf Setting to 1 grants PeriBus2 permission to fetch RTCSlow_1 low address region.
func (r *RegisterProahb2Type) SetProahbrtcslow1lf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProahb2FieldProahbrtcslow1lfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProahb2FieldProahbrtcslow1lfMask)
	}
}

const (
	RegisterProahb2FieldProahbrtcslow1lrShift = 12
	RegisterProahb2FieldProahbrtcslow1lrMask  = 0x1000
)

// GetProahbrtcslow1lr Setting to 1 grants PeriBus2 permission to read RTCSlow_1 low address region.
func (r *RegisterProahb2Type) GetProahbrtcslow1lr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProahb2FieldProahbrtcslow1lrMask) != 0
}

// SetProahbrtcslow1lr Setting to 1 grants PeriBus2 permission to read RTCSlow_1 low address region.
func (r *RegisterProahb2Type) SetProahbrtcslow1lr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProahb2FieldProahbrtcslow1lrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProahb2FieldProahbrtcslow1lrMask)
	}
}

const (
	RegisterProahb2FieldProahbrtcslow1lwShift = 13
	RegisterProahb2FieldProahbrtcslow1lwMask  = 0x2000
)

// GetProahbrtcslow1lw Setting to 1 grants PeriBus2 permission to write RTCSlow_1 low address region.
func (r *RegisterProahb2Type) GetProahbrtcslow1lw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProahb2FieldProahbrtcslow1lwMask) != 0
}

// SetProahbrtcslow1lw Setting to 1 grants PeriBus2 permission to write RTCSlow_1 low address region.
func (r *RegisterProahb2Type) SetProahbrtcslow1lw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProahb2FieldProahbrtcslow1lwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProahb2FieldProahbrtcslow1lwMask)
	}
}

const (
	RegisterProahb2FieldProahbrtcslow1hfShift = 14
	RegisterProahb2FieldProahbrtcslow1hfMask  = 0x4000
)

// GetProahbrtcslow1hf Setting to 1 grants PeriBus2 permission to fetch RTCSlow_1 high address region.
func (r *RegisterProahb2Type) GetProahbrtcslow1hf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProahb2FieldProahbrtcslow1hfMask) != 0
}

// SetProahbrtcslow1hf Setting to 1 grants PeriBus2 permission to fetch RTCSlow_1 high address region.
func (r *RegisterProahb2Type) SetProahbrtcslow1hf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProahb2FieldProahbrtcslow1hfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProahb2FieldProahbrtcslow1hfMask)
	}
}

const (
	RegisterProahb2FieldProahbrtcslow1hrShift = 15
	RegisterProahb2FieldProahbrtcslow1hrMask  = 0x8000
)

// GetProahbrtcslow1hr Setting to 1 grants PeriBus2 permission to read RTCSlow_1 high address region.
func (r *RegisterProahb2Type) GetProahbrtcslow1hr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProahb2FieldProahbrtcslow1hrMask) != 0
}

// SetProahbrtcslow1hr Setting to 1 grants PeriBus2 permission to read RTCSlow_1 high address region.
func (r *RegisterProahb2Type) SetProahbrtcslow1hr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProahb2FieldProahbrtcslow1hrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProahb2FieldProahbrtcslow1hrMask)
	}
}

const (
	RegisterProahb2FieldProahbrtcslow1hwShift = 16
	RegisterProahb2FieldProahbrtcslow1hwMask  = 0x10000
)

// GetProahbrtcslow1hw Setting to 1 grants PeriBus2 permission to write RTCSlow_1 high address region.
func (r *RegisterProahb2Type) GetProahbrtcslow1hw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProahb2FieldProahbrtcslow1hwMask) != 0
}

// SetProahbrtcslow1hw Setting to 1 grants PeriBus2 permission to write RTCSlow_1 high address region.
func (r *RegisterProahb2Type) SetProahbrtcslow1hw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProahb2FieldProahbrtcslow1hwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProahb2FieldProahbrtcslow1hwMask)
	}
}

// RegisterProahb3Type PeriBus2 permission control register 3.
type RegisterProahb3Type uint32

func (r *RegisterProahb3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProahb3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProahb3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProahb3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProahb3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProahb3FieldProahbilgclrShift = 0
	RegisterProahb3FieldProahbilgclrMask  = 0x1
)

// GetProahbilgclr The clear signal for PeriBus2 access interrupt.
func (r *RegisterProahb3Type) GetProahbilgclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProahb3FieldProahbilgclrMask) != 0
}

// SetProahbilgclr The clear signal for PeriBus2 access interrupt.
func (r *RegisterProahb3Type) SetProahbilgclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProahb3FieldProahbilgclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProahb3FieldProahbilgclrMask)
	}
}

const (
	RegisterProahb3FieldProahbilgenShift = 1
	RegisterProahb3FieldProahbilgenMask  = 0x2
)

// GetProahbilgen The enable signal for PeriBus2 access interrupt.
func (r *RegisterProahb3Type) GetProahbilgen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProahb3FieldProahbilgenMask) != 0
}

// SetProahbilgen The enable signal for PeriBus2 access interrupt.
func (r *RegisterProahb3Type) SetProahbilgen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProahb3FieldProahbilgenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProahb3FieldProahbilgenMask)
	}
}

const (
	RegisterProahb3FieldProahbilgintrShift = 2
	RegisterProahb3FieldProahbilgintrMask  = 0x4
)

// GetProahbilgintr PeriBus2 access interrupt signal.
func (r *RegisterProahb3Type) GetProahbilgintr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProahb3FieldProahbilgintrMask) != 0
}

// RegisterProahb4Type PeriBus2 status register.
type RegisterProahb4Type uint32

func (r *RegisterProahb4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProahb4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProahb4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProahb4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProahb4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProahb4FieldProahbilgstShift = 0
	RegisterProahb4FieldProahbilgstMask  = 0xffffffff
)

// GetProahbilgst Record the illegitimate information of PeriBus2. [31:2]: store the bits [31:2] of PeriBus2 address. [1]: 1 means data access, 0 means instruction access. [0]: 1 means write operation, 0 means read operation.
func (r *RegisterProahb4Type) GetProahbilgst() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProahb4FieldProahbilgstMask) >> RegisterProahb4FieldProahbilgstShift)
}

// RegisterProtrace0Type Trace memory permission control register 0.
type RegisterProtrace0Type uint32

func (r *RegisterProtrace0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtrace0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtrace0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtrace0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtrace0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtrace0FieldProtracelockShift = 0
	RegisterProtrace0FieldProtracelockMask  = 0x1
)

// GetProtracelock Lock register. Setting to 1 locks trace function permission control registers.
func (r *RegisterProtrace0Type) GetProtracelock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProtrace0FieldProtracelockMask) != 0
}

// SetProtracelock Lock register. Setting to 1 locks trace function permission control registers.
func (r *RegisterProtrace0Type) SetProtracelock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProtrace0FieldProtracelockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProtrace0FieldProtracelockMask)
	}
}

// RegisterProtrace1Type Trace memory permission control register 1.
type RegisterProtrace1Type uint32

func (r *RegisterProtrace1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtrace1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtrace1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtrace1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtrace1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtrace1FieldProtracedisableShift = 0
	RegisterProtrace1FieldProtracedisableMask  = 0x1
)

// GetProtracedisable Setting to 1 disables the trace memory function.
func (r *RegisterProtrace1Type) GetProtracedisable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProtrace1FieldProtracedisableMask) != 0
}

// SetProtracedisable Setting to 1 disables the trace memory function.
func (r *RegisterProtrace1Type) SetProtracedisable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProtrace1FieldProtracedisableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProtrace1FieldProtracedisableMask)
	}
}

// RegisterProcache0Type Cache permission control register 0.
type RegisterProcache0Type uint32

func (r *RegisterProcache0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcache0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcache0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcache0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcache0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcache0FieldProcachelockShift = 0
	RegisterProcache0FieldProcachelockMask  = 0x1
)

// GetProcachelock Lock register. Setting to 1 locks cache permission control registers.
func (r *RegisterProcache0Type) GetProcachelock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcache0FieldProcachelockMask) != 0
}

// SetProcachelock Lock register. Setting to 1 locks cache permission control registers.
func (r *RegisterProcache0Type) SetProcachelock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcache0FieldProcachelockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcache0FieldProcachelockMask)
	}
}

// RegisterProcache1Type Cache permission control register 1.
type RegisterProcache1Type uint32

func (r *RegisterProcache1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcache1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcache1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcache1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcache1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcache1FieldProcacheconnectShift = 0
	RegisterProcache1FieldProcacheconnectMask  = 0xffff
)

// GetProcacheconnect Configure which SRAM Block will be occupied by Icache or Dcache.
func (r *RegisterProcache1Type) GetProcacheconnect() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterProcache1FieldProcacheconnectMask) >> RegisterProcache1FieldProcacheconnectShift)
}

// SetProcacheconnect Configure which SRAM Block will be occupied by Icache or Dcache.
func (r *RegisterProcache1Type) SetProcacheconnect(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcache1FieldProcacheconnectMask)|(uint32(value)<<RegisterProcache1FieldProcacheconnectShift))
}

// RegisterProcache2Type Cache permission control register 2.
type RegisterProcache2Type uint32

func (r *RegisterProcache2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcache2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcache2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcache2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcache2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcache2FieldProcacheilgclrShift = 0
	RegisterProcache2FieldProcacheilgclrMask  = 0x1
)

// GetProcacheilgclr The clear signal for cache access interrupt.
func (r *RegisterProcache2Type) GetProcacheilgclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcache2FieldProcacheilgclrMask) != 0
}

// SetProcacheilgclr The clear signal for cache access interrupt.
func (r *RegisterProcache2Type) SetProcacheilgclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcache2FieldProcacheilgclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcache2FieldProcacheilgclrMask)
	}
}

const (
	RegisterProcache2FieldProcacheilgenShift = 1
	RegisterProcache2FieldProcacheilgenMask  = 0x2
)

// GetProcacheilgen The enable signal for cache access interrupt.
func (r *RegisterProcache2Type) GetProcacheilgen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcache2FieldProcacheilgenMask) != 0
}

// SetProcacheilgen The enable signal for cache access interrupt.
func (r *RegisterProcache2Type) SetProcacheilgen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcache2FieldProcacheilgenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcache2FieldProcacheilgenMask)
	}
}

const (
	RegisterProcache2FieldProcacheilgintrShift = 2
	RegisterProcache2FieldProcacheilgintrMask  = 0x4
)

// GetProcacheilgintr Cache access interrupt signal.
func (r *RegisterProcache2Type) GetProcacheilgintr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcache2FieldProcacheilgintrMask) != 0
}

// RegisterProcache3Type Icache status register.
type RegisterProcache3Type uint32

func (r *RegisterProcache3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcache3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcache3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcache3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcache3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcache3FieldProcacheilgstiShift = 0
	RegisterProcache3FieldProcacheilgstiMask  = 0x1ffff
)

// GetProcacheilgsti Record the illegitimate information of ICache to access memory. [16]: access enable, active low. [15:4]: store the bits [11:0] of address. [3:0]: Icache bus write byte enables, active low.
func (r *RegisterProcache3Type) GetProcacheilgsti() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProcache3FieldProcacheilgstiMask) >> RegisterProcache3FieldProcacheilgstiShift)
}

// RegisterProcache4Type Dcache status register.
type RegisterProcache4Type uint32

func (r *RegisterProcache4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcache4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcache4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcache4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcache4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcache4FieldProcacheilgstdShift = 0
	RegisterProcache4FieldProcacheilgstdMask  = 0x1ffff
)

// GetProcacheilgstd Record the illegitimate information of Dcache to access memory. [16]: access enable, active low. [15:4]: store the bits [11:0] of address. [3:0]: Dcache bus write byte enables, active low.
func (r *RegisterProcache4Type) GetProcacheilgstd() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProcache4FieldProcacheilgstdMask) >> RegisterProcache4FieldProcacheilgstdShift)
}

// RegisterDmaapbi0Type Internal DMA permission control register 0.
type RegisterDmaapbi0Type uint32

func (r *RegisterDmaapbi0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbi0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbi0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbi0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbi0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbi0FieldDmaapbilockShift = 0
	RegisterDmaapbi0FieldDmaapbilockMask  = 0x1
)

// GetDmaapbilock Lock register. Setting to 1 locks internal DMA permission control registers.
func (r *RegisterDmaapbi0Type) GetDmaapbilock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbi0FieldDmaapbilockMask) != 0
}

// SetDmaapbilock Lock register. Setting to 1 locks internal DMA permission control registers.
func (r *RegisterDmaapbi0Type) SetDmaapbilock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbi0FieldDmaapbilockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbi0FieldDmaapbilockMask)
	}
}

// RegisterDmaapbi1Type Internal DMA permission control register 1.
type RegisterDmaapbi1Type uint32

func (r *RegisterDmaapbi1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbi1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbi1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbi1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbi1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbi1FieldDmaapbisram0rShift = 0
	RegisterDmaapbi1FieldDmaapbisram0rMask  = 0x1
)

// GetDmaapbisram0r Setting to 1 grants internal DMA permission to read SRAM Block 0.
func (r *RegisterDmaapbi1Type) GetDmaapbisram0r() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbi1FieldDmaapbisram0rMask) != 0
}

// SetDmaapbisram0r Setting to 1 grants internal DMA permission to read SRAM Block 0.
func (r *RegisterDmaapbi1Type) SetDmaapbisram0r(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbi1FieldDmaapbisram0rMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbi1FieldDmaapbisram0rMask)
	}
}

const (
	RegisterDmaapbi1FieldDmaapbisram0wShift = 1
	RegisterDmaapbi1FieldDmaapbisram0wMask  = 0x2
)

// GetDmaapbisram0w Setting to 1 grants internal DMA permission to write SRAM Block 0.
func (r *RegisterDmaapbi1Type) GetDmaapbisram0w() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbi1FieldDmaapbisram0wMask) != 0
}

// SetDmaapbisram0w Setting to 1 grants internal DMA permission to write SRAM Block 0.
func (r *RegisterDmaapbi1Type) SetDmaapbisram0w(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbi1FieldDmaapbisram0wMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbi1FieldDmaapbisram0wMask)
	}
}

const (
	RegisterDmaapbi1FieldDmaapbisram1rShift = 2
	RegisterDmaapbi1FieldDmaapbisram1rMask  = 0x4
)

// GetDmaapbisram1r Setting to 1 grants internal DMA permission to read SRAM Block 1.
func (r *RegisterDmaapbi1Type) GetDmaapbisram1r() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbi1FieldDmaapbisram1rMask) != 0
}

// SetDmaapbisram1r Setting to 1 grants internal DMA permission to read SRAM Block 1.
func (r *RegisterDmaapbi1Type) SetDmaapbisram1r(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbi1FieldDmaapbisram1rMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbi1FieldDmaapbisram1rMask)
	}
}

const (
	RegisterDmaapbi1FieldDmaapbisram1wShift = 3
	RegisterDmaapbi1FieldDmaapbisram1wMask  = 0x8
)

// GetDmaapbisram1w Setting to 1 grants internal DMA permission to write SRAM Block 1.
func (r *RegisterDmaapbi1Type) GetDmaapbisram1w() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbi1FieldDmaapbisram1wMask) != 0
}

// SetDmaapbisram1w Setting to 1 grants internal DMA permission to write SRAM Block 1.
func (r *RegisterDmaapbi1Type) SetDmaapbisram1w(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbi1FieldDmaapbisram1wMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbi1FieldDmaapbisram1wMask)
	}
}

const (
	RegisterDmaapbi1FieldDmaapbisram2rShift = 4
	RegisterDmaapbi1FieldDmaapbisram2rMask  = 0x10
)

// GetDmaapbisram2r Setting to 1 grants internal DMA permission to read SRAM Block 2.
func (r *RegisterDmaapbi1Type) GetDmaapbisram2r() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbi1FieldDmaapbisram2rMask) != 0
}

// SetDmaapbisram2r Setting to 1 grants internal DMA permission to read SRAM Block 2.
func (r *RegisterDmaapbi1Type) SetDmaapbisram2r(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbi1FieldDmaapbisram2rMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbi1FieldDmaapbisram2rMask)
	}
}

const (
	RegisterDmaapbi1FieldDmaapbisram2wShift = 5
	RegisterDmaapbi1FieldDmaapbisram2wMask  = 0x20
)

// GetDmaapbisram2w Setting to 1 grants internal DMA permission to write SRAM Block 2.
func (r *RegisterDmaapbi1Type) GetDmaapbisram2w() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbi1FieldDmaapbisram2wMask) != 0
}

// SetDmaapbisram2w Setting to 1 grants internal DMA permission to write SRAM Block 2.
func (r *RegisterDmaapbi1Type) SetDmaapbisram2w(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbi1FieldDmaapbisram2wMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbi1FieldDmaapbisram2wMask)
	}
}

const (
	RegisterDmaapbi1FieldDmaapbisram3rShift = 6
	RegisterDmaapbi1FieldDmaapbisram3rMask  = 0x40
)

// GetDmaapbisram3r Setting to 1 grants internal DMA permission to read SRAM Block 3.
func (r *RegisterDmaapbi1Type) GetDmaapbisram3r() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbi1FieldDmaapbisram3rMask) != 0
}

// SetDmaapbisram3r Setting to 1 grants internal DMA permission to read SRAM Block 3.
func (r *RegisterDmaapbi1Type) SetDmaapbisram3r(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbi1FieldDmaapbisram3rMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbi1FieldDmaapbisram3rMask)
	}
}

const (
	RegisterDmaapbi1FieldDmaapbisram3wShift = 7
	RegisterDmaapbi1FieldDmaapbisram3wMask  = 0x80
)

// GetDmaapbisram3w Setting to 1 grants internal DMA permission to write SRAM Block 3.
func (r *RegisterDmaapbi1Type) GetDmaapbisram3w() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbi1FieldDmaapbisram3wMask) != 0
}

// SetDmaapbisram3w Setting to 1 grants internal DMA permission to write SRAM Block 3.
func (r *RegisterDmaapbi1Type) SetDmaapbisram3w(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbi1FieldDmaapbisram3wMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbi1FieldDmaapbisram3wMask)
	}
}

const (
	RegisterDmaapbi1FieldDmaapbisram4spltaddrShift = 8
	RegisterDmaapbi1FieldDmaapbisram4spltaddrMask  = 0x1ffff00
)

// GetDmaapbisram4spltaddr Configure the split address of SRAM Block 4-21 for internal DMA access.
func (r *RegisterDmaapbi1Type) GetDmaapbisram4spltaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbi1FieldDmaapbisram4spltaddrMask) >> RegisterDmaapbi1FieldDmaapbisram4spltaddrShift)
}

// SetDmaapbisram4spltaddr Configure the split address of SRAM Block 4-21 for internal DMA access.
func (r *RegisterDmaapbi1Type) SetDmaapbisram4spltaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbi1FieldDmaapbisram4spltaddrMask)|(uint32(value)<<RegisterDmaapbi1FieldDmaapbisram4spltaddrShift))
}

const (
	RegisterDmaapbi1FieldDmaapbisram4lrShift = 25
	RegisterDmaapbi1FieldDmaapbisram4lrMask  = 0x2000000
)

// GetDmaapbisram4lr Setting to 1 grants internal DMA permission to read SRAM Block 4-21 low address region.
func (r *RegisterDmaapbi1Type) GetDmaapbisram4lr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbi1FieldDmaapbisram4lrMask) != 0
}

// SetDmaapbisram4lr Setting to 1 grants internal DMA permission to read SRAM Block 4-21 low address region.
func (r *RegisterDmaapbi1Type) SetDmaapbisram4lr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbi1FieldDmaapbisram4lrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbi1FieldDmaapbisram4lrMask)
	}
}

const (
	RegisterDmaapbi1FieldDmaapbisram4lwShift = 26
	RegisterDmaapbi1FieldDmaapbisram4lwMask  = 0x4000000
)

// GetDmaapbisram4lw Setting to 1 grants internal DMA permission to write SRAM Block 4-21 low address region.
func (r *RegisterDmaapbi1Type) GetDmaapbisram4lw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbi1FieldDmaapbisram4lwMask) != 0
}

// SetDmaapbisram4lw Setting to 1 grants internal DMA permission to write SRAM Block 4-21 low address region.
func (r *RegisterDmaapbi1Type) SetDmaapbisram4lw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbi1FieldDmaapbisram4lwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbi1FieldDmaapbisram4lwMask)
	}
}

const (
	RegisterDmaapbi1FieldDmaapbisram4hrShift = 27
	RegisterDmaapbi1FieldDmaapbisram4hrMask  = 0x8000000
)

// GetDmaapbisram4hr Setting to 1 grants internal DMA permission to read SRAM Block 4-21 high address region.
func (r *RegisterDmaapbi1Type) GetDmaapbisram4hr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbi1FieldDmaapbisram4hrMask) != 0
}

// SetDmaapbisram4hr Setting to 1 grants internal DMA permission to read SRAM Block 4-21 high address region.
func (r *RegisterDmaapbi1Type) SetDmaapbisram4hr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbi1FieldDmaapbisram4hrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbi1FieldDmaapbisram4hrMask)
	}
}

const (
	RegisterDmaapbi1FieldDmaapbisram4hwShift = 28
	RegisterDmaapbi1FieldDmaapbisram4hwMask  = 0x10000000
)

// GetDmaapbisram4hw Setting to 1 grants internal DMA permission to write SRAM Block 4-21 high address region.
func (r *RegisterDmaapbi1Type) GetDmaapbisram4hw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbi1FieldDmaapbisram4hwMask) != 0
}

// SetDmaapbisram4hw Setting to 1 grants internal DMA permission to write SRAM Block 4-21 high address region.
func (r *RegisterDmaapbi1Type) SetDmaapbisram4hw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbi1FieldDmaapbisram4hwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbi1FieldDmaapbisram4hwMask)
	}
}

// RegisterDmaapbi2Type Internal DMA permission control register 2.
type RegisterDmaapbi2Type uint32

func (r *RegisterDmaapbi2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbi2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbi2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbi2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbi2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbi2FieldDmaapbiilgclrShift = 0
	RegisterDmaapbi2FieldDmaapbiilgclrMask  = 0x1
)

// GetDmaapbiilgclr The clear signal for internal DMA access interrupt.
func (r *RegisterDmaapbi2Type) GetDmaapbiilgclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbi2FieldDmaapbiilgclrMask) != 0
}

// SetDmaapbiilgclr The clear signal for internal DMA access interrupt.
func (r *RegisterDmaapbi2Type) SetDmaapbiilgclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbi2FieldDmaapbiilgclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbi2FieldDmaapbiilgclrMask)
	}
}

const (
	RegisterDmaapbi2FieldDmaapbiilgenShift = 1
	RegisterDmaapbi2FieldDmaapbiilgenMask  = 0x2
)

// GetDmaapbiilgen The enable signal for internal DMA access interrupt.
func (r *RegisterDmaapbi2Type) GetDmaapbiilgen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbi2FieldDmaapbiilgenMask) != 0
}

// SetDmaapbiilgen The enable signal for internal DMA access interrupt.
func (r *RegisterDmaapbi2Type) SetDmaapbiilgen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbi2FieldDmaapbiilgenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbi2FieldDmaapbiilgenMask)
	}
}

const (
	RegisterDmaapbi2FieldDmaapbiilgintrShift = 2
	RegisterDmaapbi2FieldDmaapbiilgintrMask  = 0x4
)

// GetDmaapbiilgintr Internal DMA access interrupt signal.
func (r *RegisterDmaapbi2Type) GetDmaapbiilgintr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbi2FieldDmaapbiilgintrMask) != 0
}

// RegisterDmaapbi3Type Internal DMA status register.
type RegisterDmaapbi3Type uint32

func (r *RegisterDmaapbi3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbi3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbi3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbi3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbi3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbi3FieldDmaapbiilgstShift = 0
	RegisterDmaapbi3FieldDmaapbiilgstMask  = 0x7fffff
)

// GetDmaapbiilgst Record the illegitimate information of Internal DMA. [22:6]: store the bits [18:2] of address. [5]: if bits [31:19] of address are 0x7ff, then the bit value is 1, otherwise it is 0. [4]: 1 means write operation, 0 means read operation. [3:0]: Internal DMA bus byte enables.
func (r *RegisterDmaapbi3Type) GetDmaapbiilgst() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbi3FieldDmaapbiilgstMask) >> RegisterDmaapbi3FieldDmaapbiilgstShift)
}

// RegisterDmarxi0Type RX Copy DMA permission control register 0.
type RegisterDmarxi0Type uint32

func (r *RegisterDmarxi0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmarxi0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmarxi0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmarxi0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmarxi0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmarxi0FieldDmarxilockShift = 0
	RegisterDmarxi0FieldDmarxilockMask  = 0x1
)

// GetDmarxilock Lock register. Setting to 1 locks RX Copy DMA permission control registers.
func (r *RegisterDmarxi0Type) GetDmarxilock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmarxi0FieldDmarxilockMask) != 0
}

// SetDmarxilock Lock register. Setting to 1 locks RX Copy DMA permission control registers.
func (r *RegisterDmarxi0Type) SetDmarxilock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmarxi0FieldDmarxilockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmarxi0FieldDmarxilockMask)
	}
}

// RegisterDmarxi1Type RX Copy DMA permission control register 1.
type RegisterDmarxi1Type uint32

func (r *RegisterDmarxi1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmarxi1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmarxi1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmarxi1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmarxi1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmarxi1FieldDmarxisram0rShift = 0
	RegisterDmarxi1FieldDmarxisram0rMask  = 0x1
)

// GetDmarxisram0r Setting to 1 grants RX Copy DMA permission to read SRAM Block 0.
func (r *RegisterDmarxi1Type) GetDmarxisram0r() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmarxi1FieldDmarxisram0rMask) != 0
}

// SetDmarxisram0r Setting to 1 grants RX Copy DMA permission to read SRAM Block 0.
func (r *RegisterDmarxi1Type) SetDmarxisram0r(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmarxi1FieldDmarxisram0rMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmarxi1FieldDmarxisram0rMask)
	}
}

const (
	RegisterDmarxi1FieldDmarxisram0wShift = 1
	RegisterDmarxi1FieldDmarxisram0wMask  = 0x2
)

// GetDmarxisram0w Setting to 1 grants RX Copy DMA permission to write SRAM Block 0.
func (r *RegisterDmarxi1Type) GetDmarxisram0w() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmarxi1FieldDmarxisram0wMask) != 0
}

// SetDmarxisram0w Setting to 1 grants RX Copy DMA permission to write SRAM Block 0.
func (r *RegisterDmarxi1Type) SetDmarxisram0w(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmarxi1FieldDmarxisram0wMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmarxi1FieldDmarxisram0wMask)
	}
}

const (
	RegisterDmarxi1FieldDmarxisram1rShift = 2
	RegisterDmarxi1FieldDmarxisram1rMask  = 0x4
)

// GetDmarxisram1r Setting to 1 grants RX Copy DMA permission to read SRAM Block 1.
func (r *RegisterDmarxi1Type) GetDmarxisram1r() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmarxi1FieldDmarxisram1rMask) != 0
}

// SetDmarxisram1r Setting to 1 grants RX Copy DMA permission to read SRAM Block 1.
func (r *RegisterDmarxi1Type) SetDmarxisram1r(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmarxi1FieldDmarxisram1rMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmarxi1FieldDmarxisram1rMask)
	}
}

const (
	RegisterDmarxi1FieldDmarxisram1wShift = 3
	RegisterDmarxi1FieldDmarxisram1wMask  = 0x8
)

// GetDmarxisram1w Setting to 1 grants RX Copy DMA permission to write SRAM Block 1.
func (r *RegisterDmarxi1Type) GetDmarxisram1w() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmarxi1FieldDmarxisram1wMask) != 0
}

// SetDmarxisram1w Setting to 1 grants RX Copy DMA permission to write SRAM Block 1.
func (r *RegisterDmarxi1Type) SetDmarxisram1w(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmarxi1FieldDmarxisram1wMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmarxi1FieldDmarxisram1wMask)
	}
}

const (
	RegisterDmarxi1FieldDmarxisram2rShift = 4
	RegisterDmarxi1FieldDmarxisram2rMask  = 0x10
)

// GetDmarxisram2r Setting to 1 grants RX Copy DMA permission to read SRAM Block 2.
func (r *RegisterDmarxi1Type) GetDmarxisram2r() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmarxi1FieldDmarxisram2rMask) != 0
}

// SetDmarxisram2r Setting to 1 grants RX Copy DMA permission to read SRAM Block 2.
func (r *RegisterDmarxi1Type) SetDmarxisram2r(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmarxi1FieldDmarxisram2rMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmarxi1FieldDmarxisram2rMask)
	}
}

const (
	RegisterDmarxi1FieldDmarxisram2wShift = 5
	RegisterDmarxi1FieldDmarxisram2wMask  = 0x20
)

// GetDmarxisram2w Setting to 1 grants RX Copy DMA permission to write SRAM Block 2.
func (r *RegisterDmarxi1Type) GetDmarxisram2w() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmarxi1FieldDmarxisram2wMask) != 0
}

// SetDmarxisram2w Setting to 1 grants RX Copy DMA permission to write SRAM Block 2.
func (r *RegisterDmarxi1Type) SetDmarxisram2w(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmarxi1FieldDmarxisram2wMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmarxi1FieldDmarxisram2wMask)
	}
}

const (
	RegisterDmarxi1FieldDmarxisram3rShift = 6
	RegisterDmarxi1FieldDmarxisram3rMask  = 0x40
)

// GetDmarxisram3r Setting to 1 grants RX Copy DMA permission to read SRAM Block 3.
func (r *RegisterDmarxi1Type) GetDmarxisram3r() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmarxi1FieldDmarxisram3rMask) != 0
}

// SetDmarxisram3r Setting to 1 grants RX Copy DMA permission to read SRAM Block 3.
func (r *RegisterDmarxi1Type) SetDmarxisram3r(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmarxi1FieldDmarxisram3rMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmarxi1FieldDmarxisram3rMask)
	}
}

const (
	RegisterDmarxi1FieldDmarxisram3wShift = 7
	RegisterDmarxi1FieldDmarxisram3wMask  = 0x80
)

// GetDmarxisram3w Setting to 1 grants RX Copy DMA permission to write SRAM Block 3.
func (r *RegisterDmarxi1Type) GetDmarxisram3w() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmarxi1FieldDmarxisram3wMask) != 0
}

// SetDmarxisram3w Setting to 1 grants RX Copy DMA permission to write SRAM Block 3.
func (r *RegisterDmarxi1Type) SetDmarxisram3w(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmarxi1FieldDmarxisram3wMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmarxi1FieldDmarxisram3wMask)
	}
}

const (
	RegisterDmarxi1FieldDmarxisram4spltaddrShift = 8
	RegisterDmarxi1FieldDmarxisram4spltaddrMask  = 0x1ffff00
)

// GetDmarxisram4spltaddr Configure the split address of SRAM Block 4-21 for RX Copy DMA access.
func (r *RegisterDmarxi1Type) GetDmarxisram4spltaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDmarxi1FieldDmarxisram4spltaddrMask) >> RegisterDmarxi1FieldDmarxisram4spltaddrShift)
}

// SetDmarxisram4spltaddr Configure the split address of SRAM Block 4-21 for RX Copy DMA access.
func (r *RegisterDmarxi1Type) SetDmarxisram4spltaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmarxi1FieldDmarxisram4spltaddrMask)|(uint32(value)<<RegisterDmarxi1FieldDmarxisram4spltaddrShift))
}

const (
	RegisterDmarxi1FieldDmarxisram4lrShift = 25
	RegisterDmarxi1FieldDmarxisram4lrMask  = 0x2000000
)

// GetDmarxisram4lr Setting to 1 grants RX Copy DMA permission to read SRAM Block 4-21 low address region.
func (r *RegisterDmarxi1Type) GetDmarxisram4lr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmarxi1FieldDmarxisram4lrMask) != 0
}

// SetDmarxisram4lr Setting to 1 grants RX Copy DMA permission to read SRAM Block 4-21 low address region.
func (r *RegisterDmarxi1Type) SetDmarxisram4lr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmarxi1FieldDmarxisram4lrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmarxi1FieldDmarxisram4lrMask)
	}
}

const (
	RegisterDmarxi1FieldDmarxisram4lwShift = 26
	RegisterDmarxi1FieldDmarxisram4lwMask  = 0x4000000
)

// GetDmarxisram4lw Setting to 1 grants RX Copy DMA permission to write SRAM Block 4-21 low address region.
func (r *RegisterDmarxi1Type) GetDmarxisram4lw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmarxi1FieldDmarxisram4lwMask) != 0
}

// SetDmarxisram4lw Setting to 1 grants RX Copy DMA permission to write SRAM Block 4-21 low address region.
func (r *RegisterDmarxi1Type) SetDmarxisram4lw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmarxi1FieldDmarxisram4lwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmarxi1FieldDmarxisram4lwMask)
	}
}

const (
	RegisterDmarxi1FieldDmarxisram4hrShift = 27
	RegisterDmarxi1FieldDmarxisram4hrMask  = 0x8000000
)

// GetDmarxisram4hr Setting to 1 grants RX Copy DMA permission to read SRAM Block 4-21 high address region.
func (r *RegisterDmarxi1Type) GetDmarxisram4hr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmarxi1FieldDmarxisram4hrMask) != 0
}

// SetDmarxisram4hr Setting to 1 grants RX Copy DMA permission to read SRAM Block 4-21 high address region.
func (r *RegisterDmarxi1Type) SetDmarxisram4hr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmarxi1FieldDmarxisram4hrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmarxi1FieldDmarxisram4hrMask)
	}
}

const (
	RegisterDmarxi1FieldDmarxisram4hwShift = 28
	RegisterDmarxi1FieldDmarxisram4hwMask  = 0x10000000
)

// GetDmarxisram4hw Setting to 1 grants RX Copy DMA permission to write SRAM Block 4~21 high address region.
func (r *RegisterDmarxi1Type) GetDmarxisram4hw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmarxi1FieldDmarxisram4hwMask) != 0
}

// SetDmarxisram4hw Setting to 1 grants RX Copy DMA permission to write SRAM Block 4~21 high address region.
func (r *RegisterDmarxi1Type) SetDmarxisram4hw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmarxi1FieldDmarxisram4hwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmarxi1FieldDmarxisram4hwMask)
	}
}

// RegisterDmarxi2Type RX Copy DMA permission control register 2.
type RegisterDmarxi2Type uint32

func (r *RegisterDmarxi2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmarxi2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmarxi2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmarxi2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmarxi2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmarxi2FieldDmarxiilgclrShift = 0
	RegisterDmarxi2FieldDmarxiilgclrMask  = 0x1
)

// GetDmarxiilgclr The clear signal for RX Copy DMA access interrupt.
func (r *RegisterDmarxi2Type) GetDmarxiilgclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmarxi2FieldDmarxiilgclrMask) != 0
}

// SetDmarxiilgclr The clear signal for RX Copy DMA access interrupt.
func (r *RegisterDmarxi2Type) SetDmarxiilgclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmarxi2FieldDmarxiilgclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmarxi2FieldDmarxiilgclrMask)
	}
}

const (
	RegisterDmarxi2FieldDmarxiilgenShift = 1
	RegisterDmarxi2FieldDmarxiilgenMask  = 0x2
)

// GetDmarxiilgen The enable signal for RX Copy DMA access interrupt.
func (r *RegisterDmarxi2Type) GetDmarxiilgen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmarxi2FieldDmarxiilgenMask) != 0
}

// SetDmarxiilgen The enable signal for RX Copy DMA access interrupt.
func (r *RegisterDmarxi2Type) SetDmarxiilgen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmarxi2FieldDmarxiilgenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmarxi2FieldDmarxiilgenMask)
	}
}

const (
	RegisterDmarxi2FieldDmarxiilgintrShift = 2
	RegisterDmarxi2FieldDmarxiilgintrMask  = 0x4
)

// GetDmarxiilgintr RX Copy DMA access interrupt signal.
func (r *RegisterDmarxi2Type) GetDmarxiilgintr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmarxi2FieldDmarxiilgintrMask) != 0
}

// RegisterDmarxi3Type RX Copy DMA status register.
type RegisterDmarxi3Type uint32

func (r *RegisterDmarxi3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmarxi3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmarxi3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmarxi3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmarxi3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmarxi3FieldDmarxiilgstShift = 0
	RegisterDmarxi3FieldDmarxiilgstMask  = 0x7fffff
)

// GetDmarxiilgst Record the illegitimate information of RX Copy DMA. [22:6]: store the bits [18:2] of address. [5]: if bits [31:19] of address are 0x7ff, then the bit value is 1, otherwise it is 0. [4]: 1 means write operation, 0 means read operation. [3:0]: RX Copy DMA bus byte enables.
func (r *RegisterDmarxi3Type) GetDmarxiilgst() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDmarxi3FieldDmarxiilgstMask) >> RegisterDmarxi3FieldDmarxiilgstShift)
}

// RegisterDmatxi0Type TX Copy DMA permission control register 0.
type RegisterDmatxi0Type uint32

func (r *RegisterDmatxi0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmatxi0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmatxi0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmatxi0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmatxi0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmatxi0FieldDmatxilockShift = 0
	RegisterDmatxi0FieldDmatxilockMask  = 0x1
)

// GetDmatxilock Lock register. Setting to 1 locks TX Copy DMA permission control registers.
func (r *RegisterDmatxi0Type) GetDmatxilock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmatxi0FieldDmatxilockMask) != 0
}

// SetDmatxilock Lock register. Setting to 1 locks TX Copy DMA permission control registers.
func (r *RegisterDmatxi0Type) SetDmatxilock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmatxi0FieldDmatxilockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmatxi0FieldDmatxilockMask)
	}
}

// RegisterDmatxi1Type TX Copy DMA permission control register 1.
type RegisterDmatxi1Type uint32

func (r *RegisterDmatxi1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmatxi1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmatxi1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmatxi1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmatxi1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmatxi1FieldDmatxisram0rShift = 0
	RegisterDmatxi1FieldDmatxisram0rMask  = 0x1
)

// GetDmatxisram0r Setting to 1 grants TX Copy DMA permission to read SRAM Block 0.
func (r *RegisterDmatxi1Type) GetDmatxisram0r() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmatxi1FieldDmatxisram0rMask) != 0
}

// SetDmatxisram0r Setting to 1 grants TX Copy DMA permission to read SRAM Block 0.
func (r *RegisterDmatxi1Type) SetDmatxisram0r(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmatxi1FieldDmatxisram0rMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmatxi1FieldDmatxisram0rMask)
	}
}

const (
	RegisterDmatxi1FieldDmatxisram0wShift = 1
	RegisterDmatxi1FieldDmatxisram0wMask  = 0x2
)

// GetDmatxisram0w Setting to 1 grants TX Copy DMA permission to write SRAM Block 0.
func (r *RegisterDmatxi1Type) GetDmatxisram0w() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmatxi1FieldDmatxisram0wMask) != 0
}

// SetDmatxisram0w Setting to 1 grants TX Copy DMA permission to write SRAM Block 0.
func (r *RegisterDmatxi1Type) SetDmatxisram0w(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmatxi1FieldDmatxisram0wMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmatxi1FieldDmatxisram0wMask)
	}
}

const (
	RegisterDmatxi1FieldDmatxisram1rShift = 2
	RegisterDmatxi1FieldDmatxisram1rMask  = 0x4
)

// GetDmatxisram1r Setting to 1 grants TX Copy DMA permission to read SRAM Block 1.
func (r *RegisterDmatxi1Type) GetDmatxisram1r() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmatxi1FieldDmatxisram1rMask) != 0
}

// SetDmatxisram1r Setting to 1 grants TX Copy DMA permission to read SRAM Block 1.
func (r *RegisterDmatxi1Type) SetDmatxisram1r(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmatxi1FieldDmatxisram1rMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmatxi1FieldDmatxisram1rMask)
	}
}

const (
	RegisterDmatxi1FieldDmatxisram1wShift = 3
	RegisterDmatxi1FieldDmatxisram1wMask  = 0x8
)

// GetDmatxisram1w Setting to 1 grants TX Copy DMA permission to write SRAM Block 1.
func (r *RegisterDmatxi1Type) GetDmatxisram1w() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmatxi1FieldDmatxisram1wMask) != 0
}

// SetDmatxisram1w Setting to 1 grants TX Copy DMA permission to write SRAM Block 1.
func (r *RegisterDmatxi1Type) SetDmatxisram1w(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmatxi1FieldDmatxisram1wMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmatxi1FieldDmatxisram1wMask)
	}
}

const (
	RegisterDmatxi1FieldDmatxisram2rShift = 4
	RegisterDmatxi1FieldDmatxisram2rMask  = 0x10
)

// GetDmatxisram2r Setting to 1 grants TX Copy DMA permission to read SRAM Block 2.
func (r *RegisterDmatxi1Type) GetDmatxisram2r() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmatxi1FieldDmatxisram2rMask) != 0
}

// SetDmatxisram2r Setting to 1 grants TX Copy DMA permission to read SRAM Block 2.
func (r *RegisterDmatxi1Type) SetDmatxisram2r(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmatxi1FieldDmatxisram2rMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmatxi1FieldDmatxisram2rMask)
	}
}

const (
	RegisterDmatxi1FieldDmatxisram2wShift = 5
	RegisterDmatxi1FieldDmatxisram2wMask  = 0x20
)

// GetDmatxisram2w Setting to 1 grants TX Copy DMA permission to write SRAM Block 2.
func (r *RegisterDmatxi1Type) GetDmatxisram2w() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmatxi1FieldDmatxisram2wMask) != 0
}

// SetDmatxisram2w Setting to 1 grants TX Copy DMA permission to write SRAM Block 2.
func (r *RegisterDmatxi1Type) SetDmatxisram2w(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmatxi1FieldDmatxisram2wMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmatxi1FieldDmatxisram2wMask)
	}
}

const (
	RegisterDmatxi1FieldDmatxisram3rShift = 6
	RegisterDmatxi1FieldDmatxisram3rMask  = 0x40
)

// GetDmatxisram3r Setting to 1 grants TX Copy DMA permission to read SRAM Block 3.
func (r *RegisterDmatxi1Type) GetDmatxisram3r() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmatxi1FieldDmatxisram3rMask) != 0
}

// SetDmatxisram3r Setting to 1 grants TX Copy DMA permission to read SRAM Block 3.
func (r *RegisterDmatxi1Type) SetDmatxisram3r(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmatxi1FieldDmatxisram3rMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmatxi1FieldDmatxisram3rMask)
	}
}

const (
	RegisterDmatxi1FieldDmatxisram3wShift = 7
	RegisterDmatxi1FieldDmatxisram3wMask  = 0x80
)

// GetDmatxisram3w Setting to 1 grants TX Copy DMA permission to write SRAM Block 3.
func (r *RegisterDmatxi1Type) GetDmatxisram3w() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmatxi1FieldDmatxisram3wMask) != 0
}

// SetDmatxisram3w Setting to 1 grants TX Copy DMA permission to write SRAM Block 3.
func (r *RegisterDmatxi1Type) SetDmatxisram3w(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmatxi1FieldDmatxisram3wMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmatxi1FieldDmatxisram3wMask)
	}
}

const (
	RegisterDmatxi1FieldDmatxisram4spltaddrShift = 8
	RegisterDmatxi1FieldDmatxisram4spltaddrMask  = 0x1ffff00
)

// GetDmatxisram4spltaddr Configure the split address of SRAM Block 4-21 for TX Copy DMA access.
func (r *RegisterDmatxi1Type) GetDmatxisram4spltaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDmatxi1FieldDmatxisram4spltaddrMask) >> RegisterDmatxi1FieldDmatxisram4spltaddrShift)
}

// SetDmatxisram4spltaddr Configure the split address of SRAM Block 4-21 for TX Copy DMA access.
func (r *RegisterDmatxi1Type) SetDmatxisram4spltaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmatxi1FieldDmatxisram4spltaddrMask)|(uint32(value)<<RegisterDmatxi1FieldDmatxisram4spltaddrShift))
}

const (
	RegisterDmatxi1FieldDmatxisram4lrShift = 25
	RegisterDmatxi1FieldDmatxisram4lrMask  = 0x2000000
)

// GetDmatxisram4lr Setting to 1 grants TX Copy DMA permission to read SRAM Block 4-21 low address region.
func (r *RegisterDmatxi1Type) GetDmatxisram4lr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmatxi1FieldDmatxisram4lrMask) != 0
}

// SetDmatxisram4lr Setting to 1 grants TX Copy DMA permission to read SRAM Block 4-21 low address region.
func (r *RegisterDmatxi1Type) SetDmatxisram4lr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmatxi1FieldDmatxisram4lrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmatxi1FieldDmatxisram4lrMask)
	}
}

const (
	RegisterDmatxi1FieldDmatxisram4lwShift = 26
	RegisterDmatxi1FieldDmatxisram4lwMask  = 0x4000000
)

// GetDmatxisram4lw Setting to 1 grants TX Copy DMA permission to write SRAM Block 4-21 low address region.
func (r *RegisterDmatxi1Type) GetDmatxisram4lw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmatxi1FieldDmatxisram4lwMask) != 0
}

// SetDmatxisram4lw Setting to 1 grants TX Copy DMA permission to write SRAM Block 4-21 low address region.
func (r *RegisterDmatxi1Type) SetDmatxisram4lw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmatxi1FieldDmatxisram4lwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmatxi1FieldDmatxisram4lwMask)
	}
}

const (
	RegisterDmatxi1FieldDmatxisram4hrShift = 27
	RegisterDmatxi1FieldDmatxisram4hrMask  = 0x8000000
)

// GetDmatxisram4hr Setting to 1 grants TX Copy DMA permission to read SRAM Block 4-21 high address region.
func (r *RegisterDmatxi1Type) GetDmatxisram4hr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmatxi1FieldDmatxisram4hrMask) != 0
}

// SetDmatxisram4hr Setting to 1 grants TX Copy DMA permission to read SRAM Block 4-21 high address region.
func (r *RegisterDmatxi1Type) SetDmatxisram4hr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmatxi1FieldDmatxisram4hrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmatxi1FieldDmatxisram4hrMask)
	}
}

const (
	RegisterDmatxi1FieldDmatxisram4hwShift = 28
	RegisterDmatxi1FieldDmatxisram4hwMask  = 0x10000000
)

// GetDmatxisram4hw Setting to 1 grants TX Copy DMA permission to write SRAM Block 4-21 high address region.
func (r *RegisterDmatxi1Type) GetDmatxisram4hw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmatxi1FieldDmatxisram4hwMask) != 0
}

// SetDmatxisram4hw Setting to 1 grants TX Copy DMA permission to write SRAM Block 4-21 high address region.
func (r *RegisterDmatxi1Type) SetDmatxisram4hw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmatxi1FieldDmatxisram4hwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmatxi1FieldDmatxisram4hwMask)
	}
}

// RegisterDmatxi2Type TX Copy DMA permission control register 2.
type RegisterDmatxi2Type uint32

func (r *RegisterDmatxi2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmatxi2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmatxi2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmatxi2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmatxi2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmatxi2FieldDmatxiilgclrShift = 0
	RegisterDmatxi2FieldDmatxiilgclrMask  = 0x1
)

// GetDmatxiilgclr The clear signal for TX Copy DMA access interrupt.
func (r *RegisterDmatxi2Type) GetDmatxiilgclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmatxi2FieldDmatxiilgclrMask) != 0
}

// SetDmatxiilgclr The clear signal for TX Copy DMA access interrupt.
func (r *RegisterDmatxi2Type) SetDmatxiilgclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmatxi2FieldDmatxiilgclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmatxi2FieldDmatxiilgclrMask)
	}
}

const (
	RegisterDmatxi2FieldDmatxiilgenShift = 1
	RegisterDmatxi2FieldDmatxiilgenMask  = 0x2
)

// GetDmatxiilgen The enable signal for TX Copy DMA access interrupt.
func (r *RegisterDmatxi2Type) GetDmatxiilgen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmatxi2FieldDmatxiilgenMask) != 0
}

// SetDmatxiilgen The enable signal for TX Copy DMA access interrupt.
func (r *RegisterDmatxi2Type) SetDmatxiilgen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmatxi2FieldDmatxiilgenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmatxi2FieldDmatxiilgenMask)
	}
}

const (
	RegisterDmatxi2FieldDmatxiilgintrShift = 2
	RegisterDmatxi2FieldDmatxiilgintrMask  = 0x4
)

// GetDmatxiilgintr TX Copy DMA access interrupt signal.
func (r *RegisterDmatxi2Type) GetDmatxiilgintr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmatxi2FieldDmatxiilgintrMask) != 0
}

// RegisterDmatxi3Type TX Copy DMA status register.
type RegisterDmatxi3Type uint32

func (r *RegisterDmatxi3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmatxi3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmatxi3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmatxi3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmatxi3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmatxi3FieldDmatxiilgstShift = 0
	RegisterDmatxi3FieldDmatxiilgstMask  = 0x7fffff
)

// GetDmatxiilgst Record the illegitimate information of TX Copy DMA. [22:6]: store the bits [18:2] of address. [5]: if bits [31:19] of address are 0x7ff, then the bit value is 1, otherwise it is 0. [4]: 1 means write operation, 0 means read operation. [3:0]: TX Copy DMA bus byte enables.
func (r *RegisterDmatxi3Type) GetDmatxiilgst() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDmatxi3FieldDmatxiilgstMask) >> RegisterDmatxi3FieldDmatxiilgstShift)
}

// RegisterProbootlocation0Type Boot permission control register 0.
type RegisterProbootlocation0Type uint32

func (r *RegisterProbootlocation0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProbootlocation0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProbootlocation0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProbootlocation0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProbootlocation0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProbootlocation0FieldProbootlocationlockShift = 0
	RegisterProbootlocation0FieldProbootlocationlockMask  = 0x1
)

// GetProbootlocationlock Lock register. Setting to 1 locks boot remap permission control registers.
func (r *RegisterProbootlocation0Type) GetProbootlocationlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProbootlocation0FieldProbootlocationlockMask) != 0
}

// SetProbootlocationlock Lock register. Setting to 1 locks boot remap permission control registers.
func (r *RegisterProbootlocation0Type) SetProbootlocationlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProbootlocation0FieldProbootlocationlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProbootlocation0FieldProbootlocationlockMask)
	}
}

// RegisterProbootlocation1Type Boot permission control register 1.
type RegisterProbootlocation1Type uint32

func (r *RegisterProbootlocation1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProbootlocation1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProbootlocation1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProbootlocation1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProbootlocation1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProbootlocation1FieldProbootremapShift = 0
	RegisterProbootlocation1FieldProbootremapMask  = 0x1
)

// GetProbootremap If set to 1, enable boot remap function.
func (r *RegisterProbootlocation1Type) GetProbootremap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProbootlocation1FieldProbootremapMask) != 0
}

// SetProbootremap If set to 1, enable boot remap function.
func (r *RegisterProbootlocation1Type) SetProbootremap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProbootlocation1FieldProbootremapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProbootlocation1FieldProbootremapMask)
	}
}

// RegisterCachesource0Type Cache access permission control register 0.
type RegisterCachesource0Type uint32

func (r *RegisterCachesource0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachesource0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachesource0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachesource0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachesource0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachesource0FieldCachesourcelockShift = 0
	RegisterCachesource0FieldCachesourcelockMask  = 0x1
)

// GetCachesourcelock Lock register. Setting to 1 locks cache access permission control registers.
func (r *RegisterCachesource0Type) GetCachesourcelock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachesource0FieldCachesourcelockMask) != 0
}

// SetCachesourcelock Lock register. Setting to 1 locks cache access permission control registers.
func (r *RegisterCachesource0Type) SetCachesourcelock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachesource0FieldCachesourcelockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachesource0FieldCachesourcelockMask)
	}
}

// RegisterCachesource1Type Cache access permission control register 1.
type RegisterCachesource1Type uint32

func (r *RegisterCachesource1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachesource1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachesource1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachesource1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachesource1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachesource1FieldProcacheisourceproiram1Shift = 0
	RegisterCachesource1FieldProcacheisourceproiram1Mask  = 0x1
)

// GetProcacheisourceproiram1 xx
func (r *RegisterCachesource1Type) GetProcacheisourceproiram1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachesource1FieldProcacheisourceproiram1Mask) != 0
}

// SetProcacheisourceproiram1 xx
func (r *RegisterCachesource1Type) SetProcacheisourceproiram1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachesource1FieldProcacheisourceproiram1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachesource1FieldProcacheisourceproiram1Mask)
	}
}

const (
	RegisterCachesource1FieldProcacheisourceproirom0Shift = 1
	RegisterCachesource1FieldProcacheisourceproirom0Mask  = 0x2
)

// GetProcacheisourceproirom0 xx
func (r *RegisterCachesource1Type) GetProcacheisourceproirom0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachesource1FieldProcacheisourceproirom0Mask) != 0
}

// SetProcacheisourceproirom0 xx
func (r *RegisterCachesource1Type) SetProcacheisourceproirom0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachesource1FieldProcacheisourceproirom0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachesource1FieldProcacheisourceproirom0Mask)
	}
}

const (
	RegisterCachesource1FieldProcacheisourceprodrom0Shift = 2
	RegisterCachesource1FieldProcacheisourceprodrom0Mask  = 0x4
)

// GetProcacheisourceprodrom0 xx
func (r *RegisterCachesource1Type) GetProcacheisourceprodrom0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachesource1FieldProcacheisourceprodrom0Mask) != 0
}

// SetProcacheisourceprodrom0 xx
func (r *RegisterCachesource1Type) SetProcacheisourceprodrom0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachesource1FieldProcacheisourceprodrom0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachesource1FieldProcacheisourceprodrom0Mask)
	}
}

const (
	RegisterCachesource1FieldProcachedsourceprodram0Shift = 3
	RegisterCachesource1FieldProcachedsourceprodram0Mask  = 0x8
)

// GetProcachedsourceprodram0 xx
func (r *RegisterCachesource1Type) GetProcachedsourceprodram0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachesource1FieldProcachedsourceprodram0Mask) != 0
}

// SetProcachedsourceprodram0 xx
func (r *RegisterCachesource1Type) SetProcachedsourceprodram0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachesource1FieldProcachedsourceprodram0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachesource1FieldProcachedsourceprodram0Mask)
	}
}

const (
	RegisterCachesource1FieldProcachedsourceprodportShift = 4
	RegisterCachesource1FieldProcachedsourceprodportMask  = 0x10
)

// GetProcachedsourceprodport xx
func (r *RegisterCachesource1Type) GetProcachedsourceprodport() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachesource1FieldProcachedsourceprodportMask) != 0
}

// SetProcachedsourceprodport xx
func (r *RegisterCachesource1Type) SetProcachedsourceprodport(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachesource1FieldProcachedsourceprodportMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachesource1FieldProcachedsourceprodportMask)
	}
}

const (
	RegisterCachesource1FieldProcachedsourceprodrom0Shift = 5
	RegisterCachesource1FieldProcachedsourceprodrom0Mask  = 0x20
)

// GetProcachedsourceprodrom0 xx
func (r *RegisterCachesource1Type) GetProcachedsourceprodrom0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachesource1FieldProcachedsourceprodrom0Mask) != 0
}

// SetProcachedsourceprodrom0 xx
func (r *RegisterCachesource1Type) SetProcachedsourceprodrom0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachesource1FieldProcachedsourceprodrom0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachesource1FieldProcachedsourceprodrom0Mask)
	}
}

// RegisterApbperipheral0Type Peripheral access permission control register 0.
type RegisterApbperipheral0Type uint32

func (r *RegisterApbperipheral0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApbperipheral0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApbperipheral0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApbperipheral0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApbperipheral0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApbperipheral0FieldApbperipherallockShift = 0
	RegisterApbperipheral0FieldApbperipherallockMask  = 0x1
)

// GetApbperipherallock Lock register. Setting to 1 locks TX Copy DMA permission control registers.
func (r *RegisterApbperipheral0Type) GetApbperipherallock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbperipheral0FieldApbperipherallockMask) != 0
}

// SetApbperipherallock Lock register. Setting to 1 locks TX Copy DMA permission control registers.
func (r *RegisterApbperipheral0Type) SetApbperipherallock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbperipheral0FieldApbperipherallockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbperipheral0FieldApbperipherallockMask)
	}
}

// RegisterApbperipheral1Type Peripheral access permission control register 1.
type RegisterApbperipheral1Type uint32

func (r *RegisterApbperipheral1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApbperipheral1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApbperipheral1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApbperipheral1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApbperipheral1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApbperipheral1FieldApbperipheralsplitburstShift = 0
	RegisterApbperipheral1FieldApbperipheralsplitburstMask  = 0x1
)

// GetApbperipheralsplitburst Setting to 1 splits the data phase of the last access and the address phase of following access.
func (r *RegisterApbperipheral1Type) GetApbperipheralsplitburst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbperipheral1FieldApbperipheralsplitburstMask) != 0
}

// SetApbperipheralsplitburst Setting to 1 splits the data phase of the last access and the address phase of following access.
func (r *RegisterApbperipheral1Type) SetApbperipheralsplitburst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbperipheral1FieldApbperipheralsplitburstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbperipheral1FieldApbperipheralsplitburstMask)
	}
}

// RegisterOccupy0Type Occupy permission control register 0.
type RegisterOccupy0Type uint32

func (r *RegisterOccupy0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOccupy0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOccupy0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOccupy0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOccupy0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOccupy0FieldOccupylockShift = 0
	RegisterOccupy0FieldOccupylockMask  = 0x1
)

// GetOccupylock Lock register. Setting to 1 locks occupy permission control registers.
func (r *RegisterOccupy0Type) GetOccupylock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOccupy0FieldOccupylockMask) != 0
}

// SetOccupylock Lock register. Setting to 1 locks occupy permission control registers.
func (r *RegisterOccupy0Type) SetOccupylock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOccupy0FieldOccupylockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOccupy0FieldOccupylockMask)
	}
}

// RegisterOccupy1Type Occupy permission control register 1.
type RegisterOccupy1Type uint32

func (r *RegisterOccupy1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOccupy1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOccupy1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOccupy1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOccupy1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOccupy1FieldOccupycacheShift = 0
	RegisterOccupy1FieldOccupycacheMask  = 0xf
)

// GetOccupycache Configure whether SRAM Block 0-3 is used as cache memory.
func (r *RegisterOccupy1Type) GetOccupycache() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOccupy1FieldOccupycacheMask) >> RegisterOccupy1FieldOccupycacheShift)
}

// SetOccupycache Configure whether SRAM Block 0-3 is used as cache memory.
func (r *RegisterOccupy1Type) SetOccupycache(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOccupy1FieldOccupycacheMask)|(uint32(value)<<RegisterOccupy1FieldOccupycacheShift))
}

// RegisterOccupy2Type Occupy permission control register 2.
type RegisterOccupy2Type uint32

func (r *RegisterOccupy2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOccupy2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOccupy2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOccupy2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOccupy2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOccupy2FieldOccupymacdumpShift = 0
	RegisterOccupy2FieldOccupymacdumpMask  = 0xf
)

// GetOccupymacdump Configure whether SRAM Block 18-21 is used as mac dump.
func (r *RegisterOccupy2Type) GetOccupymacdump() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOccupy2FieldOccupymacdumpMask) >> RegisterOccupy2FieldOccupymacdumpShift)
}

// SetOccupymacdump Configure whether SRAM Block 18-21 is used as mac dump.
func (r *RegisterOccupy2Type) SetOccupymacdump(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOccupy2FieldOccupymacdumpMask)|(uint32(value)<<RegisterOccupy2FieldOccupymacdumpShift))
}

// RegisterOccupy3Type Occupy permission control register 3.
type RegisterOccupy3Type uint32

func (r *RegisterOccupy3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOccupy3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOccupy3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOccupy3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOccupy3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOccupy3FieldOccupyprotraceShift = 0
	RegisterOccupy3FieldOccupyprotraceMask  = 0x3ffff
)

// GetOccupyprotrace Configure one block of SRAM Block 4-21 is used as trace memory.
func (r *RegisterOccupy3Type) GetOccupyprotrace() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOccupy3FieldOccupyprotraceMask) >> RegisterOccupy3FieldOccupyprotraceShift)
}

// SetOccupyprotrace Configure one block of SRAM Block 4-21 is used as trace memory.
func (r *RegisterOccupy3Type) SetOccupyprotrace(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOccupy3FieldOccupyprotraceMask)|(uint32(value)<<RegisterOccupy3FieldOccupyprotraceShift))
}

// RegisterCachetagaccess0Type Cache tag permission control register 0.
type RegisterCachetagaccess0Type uint32

func (r *RegisterCachetagaccess0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachetagaccess0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachetagaccess0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachetagaccess0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachetagaccess0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachetagaccess0FieldCachetagaccesslockShift = 0
	RegisterCachetagaccess0FieldCachetagaccesslockMask  = 0x1
)

// GetCachetagaccesslock Lock register. Setting to 1 locks cache tag permission control registers.
func (r *RegisterCachetagaccess0Type) GetCachetagaccesslock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachetagaccess0FieldCachetagaccesslockMask) != 0
}

// SetCachetagaccesslock Lock register. Setting to 1 locks cache tag permission control registers.
func (r *RegisterCachetagaccess0Type) SetCachetagaccesslock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachetagaccess0FieldCachetagaccesslockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachetagaccess0FieldCachetagaccesslockMask)
	}
}

// RegisterCachetagaccess1Type Cache tag permission control register 1.
type RegisterCachetagaccess1Type uint32

func (r *RegisterCachetagaccess1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachetagaccess1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachetagaccess1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachetagaccess1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachetagaccess1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachetagaccess1FieldProitagrdacsShift = 0
	RegisterCachetagaccess1FieldProitagrdacsMask  = 0x1
)

// GetProitagrdacs Setting to 1 permits read access to Icache tag memory.
func (r *RegisterCachetagaccess1Type) GetProitagrdacs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachetagaccess1FieldProitagrdacsMask) != 0
}

// SetProitagrdacs Setting to 1 permits read access to Icache tag memory.
func (r *RegisterCachetagaccess1Type) SetProitagrdacs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachetagaccess1FieldProitagrdacsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachetagaccess1FieldProitagrdacsMask)
	}
}

const (
	RegisterCachetagaccess1FieldProitagwracsShift = 1
	RegisterCachetagaccess1FieldProitagwracsMask  = 0x2
)

// GetProitagwracs Setting to 1 permits write access to Icache tag memory.
func (r *RegisterCachetagaccess1Type) GetProitagwracs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachetagaccess1FieldProitagwracsMask) != 0
}

// SetProitagwracs Setting to 1 permits write access to Icache tag memory.
func (r *RegisterCachetagaccess1Type) SetProitagwracs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachetagaccess1FieldProitagwracsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachetagaccess1FieldProitagwracsMask)
	}
}

const (
	RegisterCachetagaccess1FieldProdtagrdacsShift = 2
	RegisterCachetagaccess1FieldProdtagrdacsMask  = 0x4
)

// GetProdtagrdacs Setting to 1 permits read access to Dcache tag memory.
func (r *RegisterCachetagaccess1Type) GetProdtagrdacs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachetagaccess1FieldProdtagrdacsMask) != 0
}

// SetProdtagrdacs Setting to 1 permits read access to Dcache tag memory.
func (r *RegisterCachetagaccess1Type) SetProdtagrdacs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachetagaccess1FieldProdtagrdacsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachetagaccess1FieldProdtagrdacsMask)
	}
}

const (
	RegisterCachetagaccess1FieldProdtagwracsShift = 3
	RegisterCachetagaccess1FieldProdtagwracsMask  = 0x8
)

// GetProdtagwracs Setting to 1 permits write access to Dcache tag memory.
func (r *RegisterCachetagaccess1Type) GetProdtagwracs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachetagaccess1FieldProdtagwracsMask) != 0
}

// SetProdtagwracs Setting to 1 permits write access to Dcache tag memory.
func (r *RegisterCachetagaccess1Type) SetProdtagwracs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachetagaccess1FieldProdtagwracsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachetagaccess1FieldProdtagwracsMask)
	}
}

// RegisterCachemmuaccess0Type Cache MMU permission control register 0.
type RegisterCachemmuaccess0Type uint32

func (r *RegisterCachemmuaccess0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachemmuaccess0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachemmuaccess0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachemmuaccess0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachemmuaccess0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachemmuaccess0FieldCachemmuaccesslockShift = 0
	RegisterCachemmuaccess0FieldCachemmuaccesslockMask  = 0x1
)

// GetCachemmuaccesslock Lock register. Setting to 1 locks cache MMU permission control registers.
func (r *RegisterCachemmuaccess0Type) GetCachemmuaccesslock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachemmuaccess0FieldCachemmuaccesslockMask) != 0
}

// SetCachemmuaccesslock Lock register. Setting to 1 locks cache MMU permission control registers.
func (r *RegisterCachemmuaccess0Type) SetCachemmuaccesslock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachemmuaccess0FieldCachemmuaccesslockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachemmuaccess0FieldCachemmuaccesslockMask)
	}
}

// RegisterCachemmuaccess1Type Cache MMU permission control register 1.
type RegisterCachemmuaccess1Type uint32

func (r *RegisterCachemmuaccess1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachemmuaccess1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachemmuaccess1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachemmuaccess1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachemmuaccess1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachemmuaccess1FieldPrommurdacsShift = 0
	RegisterCachemmuaccess1FieldPrommurdacsMask  = 0x1
)

// GetPrommurdacs Setting to 1 permits read access to MMU memory.
func (r *RegisterCachemmuaccess1Type) GetPrommurdacs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachemmuaccess1FieldPrommurdacsMask) != 0
}

// SetPrommurdacs Setting to 1 permits read access to MMU memory.
func (r *RegisterCachemmuaccess1Type) SetPrommurdacs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachemmuaccess1FieldPrommurdacsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachemmuaccess1FieldPrommurdacsMask)
	}
}

const (
	RegisterCachemmuaccess1FieldPrommuwracsShift = 1
	RegisterCachemmuaccess1FieldPrommuwracsMask  = 0x2
)

// GetPrommuwracs Setting to 1 permits write access to MMU memory.
func (r *RegisterCachemmuaccess1Type) GetPrommuwracs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachemmuaccess1FieldPrommuwracsMask) != 0
}

// SetPrommuwracs Setting to 1 permits write access to MMU memory.
func (r *RegisterCachemmuaccess1Type) SetPrommuwracs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachemmuaccess1FieldPrommuwracsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachemmuaccess1FieldPrommuwracsMask)
	}
}

// RegisterApbperipheralintrType PeribBus2 permission control register.
type RegisterApbperipheralintrType uint32

func (r *RegisterApbperipheralintrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApbperipheralintrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApbperipheralintrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApbperipheralintrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApbperipheralintrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApbperipheralintrFieldApbperibyteerrorclrShift = 0
	RegisterApbperipheralintrFieldApbperibyteerrorclrMask  = 0x1
)

// GetApbperibyteerrorclr The clear signal for APB peripheral interrupt.
func (r *RegisterApbperipheralintrType) GetApbperibyteerrorclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbperipheralintrFieldApbperibyteerrorclrMask) != 0
}

// SetApbperibyteerrorclr The clear signal for APB peripheral interrupt.
func (r *RegisterApbperipheralintrType) SetApbperibyteerrorclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbperipheralintrFieldApbperibyteerrorclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbperipheralintrFieldApbperibyteerrorclrMask)
	}
}

const (
	RegisterApbperipheralintrFieldApbperibyteerrorenShift = 1
	RegisterApbperipheralintrFieldApbperibyteerrorenMask  = 0x2
)

// GetApbperibyteerroren The enable signal for APB peripheral access interrupt.
func (r *RegisterApbperipheralintrType) GetApbperibyteerroren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbperipheralintrFieldApbperibyteerrorenMask) != 0
}

// SetApbperibyteerroren The enable signal for APB peripheral access interrupt.
func (r *RegisterApbperipheralintrType) SetApbperibyteerroren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbperipheralintrFieldApbperibyteerrorenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbperipheralintrFieldApbperibyteerrorenMask)
	}
}

const (
	RegisterApbperipheralintrFieldApbperibyteerrorintrShift = 2
	RegisterApbperipheralintrFieldApbperibyteerrorintrMask  = 0x4
)

// GetApbperibyteerrorintr APB peripheral access interrupt signal.
func (r *RegisterApbperipheralintrType) GetApbperibyteerrorintr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbperipheralintrFieldApbperibyteerrorintrMask) != 0
}

// RegisterApbperipheralstatusType PeribBus2 peripheral access status register.
type RegisterApbperipheralstatusType uint32

func (r *RegisterApbperipheralstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApbperipheralstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApbperipheralstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApbperipheralstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApbperipheralstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApbperipheralstatusFieldApbperibyteerroraddrShift = 0
	RegisterApbperipheralstatusFieldApbperibyteerroraddrMask  = 0xffffffff
)

// GetApbperibyteerroraddr Record the illegitimate address of APB peripheral.
func (r *RegisterApbperipheralstatusType) GetApbperibyteerroraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterApbperipheralstatusFieldApbperibyteerroraddrMask) >> RegisterApbperipheralstatusFieldApbperibyteerroraddrShift)
}

// RegisterCpuperipheralintrType PeribBus1 permission control register.
type RegisterCpuperipheralintrType uint32

func (r *RegisterCpuperipheralintrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuperipheralintrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuperipheralintrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuperipheralintrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuperipheralintrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuperipheralintrFieldCpuperibyteerrorclrShift = 0
	RegisterCpuperipheralintrFieldCpuperibyteerrorclrMask  = 0x1
)

// GetCpuperibyteerrorclr The clear signal for CPU peripheral access interrupt.
func (r *RegisterCpuperipheralintrType) GetCpuperibyteerrorclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuperipheralintrFieldCpuperibyteerrorclrMask) != 0
}

// SetCpuperibyteerrorclr The clear signal for CPU peripheral access interrupt.
func (r *RegisterCpuperipheralintrType) SetCpuperibyteerrorclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpuperipheralintrFieldCpuperibyteerrorclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpuperipheralintrFieldCpuperibyteerrorclrMask)
	}
}

const (
	RegisterCpuperipheralintrFieldCpuperibyteerrorenShift = 1
	RegisterCpuperipheralintrFieldCpuperibyteerrorenMask  = 0x2
)

// GetCpuperibyteerroren The enable signal for CPU peripheral access interrupt.
func (r *RegisterCpuperipheralintrType) GetCpuperibyteerroren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuperipheralintrFieldCpuperibyteerrorenMask) != 0
}

// SetCpuperibyteerroren The enable signal for CPU peripheral access interrupt.
func (r *RegisterCpuperipheralintrType) SetCpuperibyteerroren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpuperipheralintrFieldCpuperibyteerrorenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpuperipheralintrFieldCpuperibyteerrorenMask)
	}
}

const (
	RegisterCpuperipheralintrFieldCpuperibyteerrorintrShift = 2
	RegisterCpuperipheralintrFieldCpuperibyteerrorintrMask  = 0x4
)

// GetCpuperibyteerrorintr CPU peripheral access interrupt signal.
func (r *RegisterCpuperipheralintrType) GetCpuperibyteerrorintr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuperipheralintrFieldCpuperibyteerrorintrMask) != 0
}

// RegisterCpuperipheralstatusType PeribBus1 peripheral access status register.
type RegisterCpuperipheralstatusType uint32

func (r *RegisterCpuperipheralstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuperipheralstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuperipheralstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuperipheralstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuperipheralstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuperipheralstatusFieldCpuperibyteerroraddrShift = 0
	RegisterCpuperipheralstatusFieldCpuperibyteerroraddrMask  = 0xffffffff
)

// GetCpuperibyteerroraddr Record the illegitimate address of CPU peripheral.
func (r *RegisterCpuperipheralstatusType) GetCpuperibyteerroraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCpuperipheralstatusFieldCpuperibyteerroraddrMask) >> RegisterCpuperipheralstatusFieldCpuperibyteerroraddrShift)
}

// RegisterClockgateType Clock gate register of permission control.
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

// GetClken Enable the clock of permission control module when set to 1.
func (r *RegisterClockgateType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClockgateFieldClkenMask) != 0
}

// SetClken Enable the clock of permission control module when set to 1.
func (r *RegisterClockgateType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClockgateFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClockgateFieldClkenMask)
	}
}

// RegisterDateType Version control register.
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

// GetDate Version control register.
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate Version control register.
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
