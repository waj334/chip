//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package nvmc

import (
	"unsafe"
	"volatile"
)

var (
	Nvmc = (*_nvmc)(unsafe.Pointer(uintptr(0x4001e000)))
)

type _nvmc struct {
	_                   [1024]byte
	Ready               RegisterReadyType
	_                   [4]byte
	Readynext           RegisterReadynextType
	_                   [248]byte
	Config              RegisterConfigType
	Erasepage           RegisterErasepageType
	Eraseall            RegisterEraseallType
	Erasepcr0           RegisterErasepcr0Type
	Eraseuicr           RegisterEraseuicrType
	Erasepagepartial    RegisterErasepagepartialType
	Erasepagepartialcfg RegisterErasepagepartialcfgType
	_                   [32]byte
	Icachecnf           RegisterIcachecnfType
	_                   [4]byte
	Ihit                RegisterIhitType
	Imiss               RegisterImissType
}

func (p *_nvmc) Erasepcr1() *RegisterErasepcr1Type {
	return (*RegisterErasepcr1Type)(unsafe.Add(unsafe.Pointer(p), 0x508))
}

// RegisterReadyType Ready flag
type RegisterReadyType uint32

func (r *RegisterReadyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterReadyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterReadyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterReadyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterReadyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterReadyFieldReadyEnumType bool

const (
	// RegisterReadyFieldReadyEnumBusy NVMC is busy (on-going write or erase operation)
	RegisterReadyFieldReadyEnumBusy RegisterReadyFieldReadyEnumType = false

	// RegisterReadyFieldReadyEnumReady NVMC is ready
	RegisterReadyFieldReadyEnumReady RegisterReadyFieldReadyEnumType = true

	RegisterReadyFieldReadyShift = 0
	RegisterReadyFieldReadyMask  = 0x1
)

// GetReady NVMC is ready or busy
func (r *RegisterReadyType) GetReady() RegisterReadyFieldReadyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReadyFieldReadyMask) != 0
}

// RegisterReadynextType Ready flag
type RegisterReadynextType uint32

func (r *RegisterReadynextType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterReadynextType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterReadynextType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterReadynextType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterReadynextType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterReadynextFieldReadynextEnumType bool

const (
	// RegisterReadynextFieldReadynextEnumBusy NVMC cannot accept any write operation
	RegisterReadynextFieldReadynextEnumBusy RegisterReadynextFieldReadynextEnumType = false

	// RegisterReadynextFieldReadynextEnumReady NVMC is ready
	RegisterReadynextFieldReadynextEnumReady RegisterReadynextFieldReadynextEnumType = true

	RegisterReadynextFieldReadynextShift = 0
	RegisterReadynextFieldReadynextMask  = 0x1
)

// GetReadynext NVMC can accept a new write operation
func (r *RegisterReadynextType) GetReadynext() RegisterReadynextFieldReadynextEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterReadynextFieldReadynextMask) != 0
}

// RegisterConfigType Configuration register
type RegisterConfigType uint32

func (r *RegisterConfigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterConfigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterConfigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterConfigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterConfigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterConfigFieldWenEnumType uint8

const (
	// RegisterConfigFieldWenEnumRen Read only access
	RegisterConfigFieldWenEnumRen RegisterConfigFieldWenEnumType = 0x0

	// RegisterConfigFieldWenEnumWen Write enabled
	RegisterConfigFieldWenEnumWen RegisterConfigFieldWenEnumType = 0x1

	// RegisterConfigFieldWenEnumEen Erase enabled
	RegisterConfigFieldWenEnumEen RegisterConfigFieldWenEnumType = 0x2

	RegisterConfigFieldWenShift = 0
	RegisterConfigFieldWenMask  = 0x3
)

// GetWen Program memory access mode. It is strongly recommended to only activate erase and write modes when they are actively used. Enabling write or erase will invalidate the cache and keep it invalidated.
func (r *RegisterConfigType) GetWen() RegisterConfigFieldWenEnumType {
	return RegisterConfigFieldWenEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterConfigFieldWenMask) >> RegisterConfigFieldWenShift)
}

// SetWen Program memory access mode. It is strongly recommended to only activate erase and write modes when they are actively used. Enabling write or erase will invalidate the cache and keep it invalidated.
func (r *RegisterConfigType) SetWen(value RegisterConfigFieldWenEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfigFieldWenMask)|(uint32(value)<<RegisterConfigFieldWenShift))
}

// RegisterErasepageType Register for erasing a page in code area
type RegisterErasepageType uint32

func (r *RegisterErasepageType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterErasepageType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterErasepageType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterErasepageType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterErasepageType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterErasepageFieldErasepageShift = 0
	RegisterErasepageFieldErasepageMask  = 0xffffffff
)

// SetErasepage Register for starting erase of a page in code area
func (r *RegisterErasepageType) SetErasepage(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterErasepageFieldErasepageMask)|(uint32(value)<<RegisterErasepageFieldErasepageShift))
}

// RegisterErasepcr1Type Deprecated register - Register for erasing a page in code area, equivalent to ERASEPAGE
type RegisterErasepcr1Type uint32

func (r *RegisterErasepcr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterErasepcr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterErasepcr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterErasepcr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterErasepcr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterErasepcr1FieldErasepcr1Shift = 0
	RegisterErasepcr1FieldErasepcr1Mask  = 0xffffffff
)

// SetErasepcr1 Register for erasing a page in code area, equivalent to ERASEPAGE
func (r *RegisterErasepcr1Type) SetErasepcr1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterErasepcr1FieldErasepcr1Mask)|(uint32(value)<<RegisterErasepcr1FieldErasepcr1Shift))
}

// RegisterEraseallType Register for erasing all non-volatile user memory
type RegisterEraseallType uint32

func (r *RegisterEraseallType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEraseallType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEraseallType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEraseallType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEraseallType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEraseallFieldEraseallEnumType bool

const (
	// RegisterEraseallFieldEraseallEnumNooperation No operation
	RegisterEraseallFieldEraseallEnumNooperation RegisterEraseallFieldEraseallEnumType = false

	// RegisterEraseallFieldEraseallEnumErase Start chip erase
	RegisterEraseallFieldEraseallEnumErase RegisterEraseallFieldEraseallEnumType = true

	RegisterEraseallFieldEraseallShift = 0
	RegisterEraseallFieldEraseallMask  = 0x1
)

// SetEraseall Erase all non-volatile memory including UICR registers. The erase must be enabled using CONFIG.WEN before the non-volatile memory can be erased.
func (r *RegisterEraseallType) SetEraseall(value RegisterEraseallFieldEraseallEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEraseallFieldEraseallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEraseallFieldEraseallMask)
	}
}

// RegisterErasepcr0Type Deprecated register - Register for erasing a page in code area, equivalent to ERASEPAGE
type RegisterErasepcr0Type uint32

func (r *RegisterErasepcr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterErasepcr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterErasepcr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterErasepcr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterErasepcr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterErasepcr0FieldErasepcr0Shift = 0
	RegisterErasepcr0FieldErasepcr0Mask  = 0xffffffff
)

// SetErasepcr0 Register for starting erase of a page in code area, equivalent to ERASEPAGE
func (r *RegisterErasepcr0Type) SetErasepcr0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterErasepcr0FieldErasepcr0Mask)|(uint32(value)<<RegisterErasepcr0FieldErasepcr0Shift))
}

// RegisterEraseuicrType Register for erasing user information configuration registers
type RegisterEraseuicrType uint32

func (r *RegisterEraseuicrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEraseuicrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEraseuicrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEraseuicrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEraseuicrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterEraseuicrFieldEraseuicrEnumType bool

const (
	// RegisterEraseuicrFieldEraseuicrEnumNooperation No operation
	RegisterEraseuicrFieldEraseuicrEnumNooperation RegisterEraseuicrFieldEraseuicrEnumType = false

	// RegisterEraseuicrFieldEraseuicrEnumErase Start erase of UICR
	RegisterEraseuicrFieldEraseuicrEnumErase RegisterEraseuicrFieldEraseuicrEnumType = true

	RegisterEraseuicrFieldEraseuicrShift = 0
	RegisterEraseuicrFieldEraseuicrMask  = 0x1
)

// SetEraseuicr Register starting erase of all user information configuration registers. The erase must be enabled using CONFIG.WEN before the UICR can be erased.
func (r *RegisterEraseuicrType) SetEraseuicr(value RegisterEraseuicrFieldEraseuicrEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEraseuicrFieldEraseuicrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEraseuicrFieldEraseuicrMask)
	}
}

// RegisterErasepagepartialType Register for partial erase of a page in code area
type RegisterErasepagepartialType uint32

func (r *RegisterErasepagepartialType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterErasepagepartialType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterErasepagepartialType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterErasepagepartialType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterErasepagepartialType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterErasepagepartialFieldErasepagepartialShift = 0
	RegisterErasepagepartialFieldErasepagepartialMask  = 0xffffffff
)

// SetErasepagepartial Register for starting partial erase of a page in code area
func (r *RegisterErasepagepartialType) SetErasepagepartial(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterErasepagepartialFieldErasepagepartialMask)|(uint32(value)<<RegisterErasepagepartialFieldErasepagepartialShift))
}

// RegisterErasepagepartialcfgType Register for partial erase configuration
type RegisterErasepagepartialcfgType uint32

func (r *RegisterErasepagepartialcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterErasepagepartialcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterErasepagepartialcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterErasepagepartialcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterErasepagepartialcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterErasepagepartialcfgFieldDurationShift = 0
	RegisterErasepagepartialcfgFieldDurationMask  = 0x7f
)

// GetDuration Duration of the partial erase in milliseconds
func (r *RegisterErasepagepartialcfgType) GetDuration() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterErasepagepartialcfgFieldDurationMask) >> RegisterErasepagepartialcfgFieldDurationShift)
}

// SetDuration Duration of the partial erase in milliseconds
func (r *RegisterErasepagepartialcfgType) SetDuration(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterErasepagepartialcfgFieldDurationMask)|(uint32(value)<<RegisterErasepagepartialcfgFieldDurationShift))
}

// RegisterIcachecnfType I-code cache configuration register
type RegisterIcachecnfType uint32

func (r *RegisterIcachecnfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcachecnfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcachecnfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcachecnfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcachecnfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIcachecnfFieldCacheenEnumType bool

const (
	// RegisterIcachecnfFieldCacheenEnumDisabled Disable cache. Invalidates all cache entries.
	RegisterIcachecnfFieldCacheenEnumDisabled RegisterIcachecnfFieldCacheenEnumType = false

	// RegisterIcachecnfFieldCacheenEnumEnabled Enable cache
	RegisterIcachecnfFieldCacheenEnumEnabled RegisterIcachecnfFieldCacheenEnumType = true

	RegisterIcachecnfFieldCacheenShift = 0
	RegisterIcachecnfFieldCacheenMask  = 0x1
)

// GetCacheen Cache enable
func (r *RegisterIcachecnfType) GetCacheen() RegisterIcachecnfFieldCacheenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcachecnfFieldCacheenMask) != 0
}

// SetCacheen Cache enable
func (r *RegisterIcachecnfType) SetCacheen(value RegisterIcachecnfFieldCacheenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcachecnfFieldCacheenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcachecnfFieldCacheenMask)
	}
}

type RegisterIcachecnfFieldCacheprofenEnumType bool

const (
	// RegisterIcachecnfFieldCacheprofenEnumDisabled Disable cache profiling
	RegisterIcachecnfFieldCacheprofenEnumDisabled RegisterIcachecnfFieldCacheprofenEnumType = false

	// RegisterIcachecnfFieldCacheprofenEnumEnabled Enable cache profiling
	RegisterIcachecnfFieldCacheprofenEnumEnabled RegisterIcachecnfFieldCacheprofenEnumType = true

	RegisterIcachecnfFieldCacheprofenShift = 8
	RegisterIcachecnfFieldCacheprofenMask  = 0x100
)

// GetCacheprofen Cache profiling enable
func (r *RegisterIcachecnfType) GetCacheprofen() RegisterIcachecnfFieldCacheprofenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcachecnfFieldCacheprofenMask) != 0
}

// SetCacheprofen Cache profiling enable
func (r *RegisterIcachecnfType) SetCacheprofen(value RegisterIcachecnfFieldCacheprofenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcachecnfFieldCacheprofenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcachecnfFieldCacheprofenMask)
	}
}

// RegisterIhitType I-code cache hit counter
type RegisterIhitType uint32

func (r *RegisterIhitType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIhitType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIhitType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIhitType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIhitType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIhitFieldHitsShift = 0
	RegisterIhitFieldHitsMask  = 0xffffffff
)

// GetHits Number of cache hits. Register is writable, but only to '0'.
func (r *RegisterIhitType) GetHits() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIhitFieldHitsMask) >> RegisterIhitFieldHitsShift)
}

// SetHits Number of cache hits. Register is writable, but only to '0'.
func (r *RegisterIhitType) SetHits(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIhitFieldHitsMask)|(uint32(value)<<RegisterIhitFieldHitsShift))
}

// RegisterImissType I-code cache miss counter
type RegisterImissType uint32

func (r *RegisterImissType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterImissType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterImissType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterImissType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterImissType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterImissFieldMissesShift = 0
	RegisterImissFieldMissesMask  = 0xffffffff
)

// GetMisses Number of cache misses. Register is writable, but only to '0'.
func (r *RegisterImissType) GetMisses() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterImissFieldMissesMask) >> RegisterImissFieldMissesShift)
}

// SetMisses Number of cache misses. Register is writable, but only to '0'.
func (r *RegisterImissType) SetMisses(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterImissFieldMissesMask)|(uint32(value)<<RegisterImissFieldMissesShift))
}
