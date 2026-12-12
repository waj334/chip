//go:build riscv && rv32 && rv32imc && esp32c3

package rsa

import (
	"unsafe"
	"volatile"
)

var (
	Rsa = (*_rsa)(unsafe.Pointer(uintptr(0x6003c000)))
)

type _rsa struct {
	Mmem            [96]RegisterMmemType
	_               [128]byte
	Zmem            [96]RegisterZmemType
	_               [128]byte
	Ymem            [96]RegisterYmemType
	_               [128]byte
	Xmem            [96]RegisterXmemType
	_               [128]byte
	Mprime          RegisterMprimeType
	Mode            RegisterModeType
	Queryclean      RegisterQuerycleanType
	Setstartmodexp  RegisterSetstartmodexpType
	Setstartmodmult RegisterSetstartmodmultType
	Setstartmult    RegisterSetstartmultType
	Queryidle       RegisterQueryidleType
	Intclr          RegisterIntclrType
	Constanttime    RegisterConstanttimeType
	Searchenable    RegisterSearchenableType
	Searchpos       RegisterSearchposType
	Intena          RegisterIntenaType
	Date            RegisterDateType
}

// RegisterMmemType The memory that stores M
type RegisterMmemType uint32

func (r *RegisterMmemType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMmemType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMmemType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMmemType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMmemType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterZmemType The memory that stores Z
type RegisterZmemType uint32

func (r *RegisterZmemType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterZmemType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterZmemType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterZmemType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterZmemType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterYmemType The memory that stores Y
type RegisterYmemType uint32

func (r *RegisterYmemType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterYmemType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterYmemType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterYmemType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterYmemType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterXmemType The memory that stores X
type RegisterXmemType uint32

func (r *RegisterXmemType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterXmemType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterXmemType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterXmemType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterXmemType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterMprimeType RSA M_prime register
type RegisterMprimeType uint32

func (r *RegisterMprimeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMprimeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMprimeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMprimeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMprimeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMprimeFieldMprimeShift = 0
	RegisterMprimeFieldMprimeMask  = 0xffffffff
)

// GetMprime Those bits stores m'
func (r *RegisterMprimeType) GetMprime() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMprimeFieldMprimeMask) >> RegisterMprimeFieldMprimeShift)
}

// SetMprime Those bits stores m'
func (r *RegisterMprimeType) SetMprime(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMprimeFieldMprimeMask)|(uint32(value)<<RegisterMprimeFieldMprimeShift))
}

// RegisterModeType RSA mode register
type RegisterModeType uint32

func (r *RegisterModeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterModeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterModeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterModeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterModeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterModeFieldModeShift = 0
	RegisterModeFieldModeMask  = 0x7f
)

// GetMode rsa mode (rsa length).
func (r *RegisterModeType) GetMode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterModeFieldModeMask) >> RegisterModeFieldModeShift)
}

// SetMode rsa mode (rsa length).
func (r *RegisterModeType) SetMode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterModeFieldModeMask)|(uint32(value)<<RegisterModeFieldModeShift))
}

// RegisterQuerycleanType RSA query clean register
type RegisterQuerycleanType uint32

func (r *RegisterQuerycleanType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterQuerycleanType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterQuerycleanType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterQuerycleanType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterQuerycleanType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterQuerycleanFieldQuerycleanShift = 0
	RegisterQuerycleanFieldQuerycleanMask  = 0x1
)

// GetQueryclean query clean
func (r *RegisterQuerycleanType) GetQueryclean() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterQuerycleanFieldQuerycleanMask) != 0
}

// RegisterSetstartmodexpType RSA modular exponentiation trigger register.
type RegisterSetstartmodexpType uint32

func (r *RegisterSetstartmodexpType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSetstartmodexpType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterSetstartmodexpType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterSetstartmodexpType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterSetstartmodexpType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSetstartmodexpFieldSetstartmodexpShift = 0
	RegisterSetstartmodexpFieldSetstartmodexpMask  = 0x1
)

// SetSetstartmodexp start modular exponentiation
//
// SetSetstartmodexp sets the field, leaving the other action fields of the register as they are.
func (r *RegisterSetstartmodexpType) SetSetstartmodexp() {
	volatile.StoreUint32((*uint32)(r), RegisterSetstartmodexpFieldSetstartmodexpMask)
}

// RegisterSetstartmodmultType RSA modular multiplication trigger register.
type RegisterSetstartmodmultType uint32

func (r *RegisterSetstartmodmultType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSetstartmodmultType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterSetstartmodmultType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterSetstartmodmultType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterSetstartmodmultType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSetstartmodmultFieldSetstartmodmultShift = 0
	RegisterSetstartmodmultFieldSetstartmodmultMask  = 0x1
)

// SetSetstartmodmult start modular multiplication
//
// SetSetstartmodmult sets the field, leaving the other action fields of the register as they are.
func (r *RegisterSetstartmodmultType) SetSetstartmodmult() {
	volatile.StoreUint32((*uint32)(r), RegisterSetstartmodmultFieldSetstartmodmultMask)
}

// RegisterSetstartmultType RSA normal multiplication trigger register.
type RegisterSetstartmultType uint32

func (r *RegisterSetstartmultType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSetstartmultType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterSetstartmultType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterSetstartmultType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterSetstartmultType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSetstartmultFieldSetstartmultShift = 0
	RegisterSetstartmultFieldSetstartmultMask  = 0x1
)

// SetSetstartmult start multiplicaiton
//
// SetSetstartmult sets the field, leaving the other action fields of the register as they are.
func (r *RegisterSetstartmultType) SetSetstartmult() {
	volatile.StoreUint32((*uint32)(r), RegisterSetstartmultFieldSetstartmultMask)
}

// RegisterQueryidleType RSA query idle register
type RegisterQueryidleType uint32

func (r *RegisterQueryidleType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterQueryidleType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterQueryidleType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterQueryidleType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterQueryidleType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterQueryidleFieldQueryidleShift = 0
	RegisterQueryidleFieldQueryidleMask  = 0x1
)

// GetQueryidle query rsa idle. 1'b0: busy, 1'b1: idle
func (r *RegisterQueryidleType) GetQueryidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterQueryidleFieldQueryidleMask) != 0
}

// RegisterIntclrType RSA interrupt clear register
type RegisterIntclrType uint32

func (r *RegisterIntclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntclrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntclrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntclrFieldClearinterruptShift = 0
	RegisterIntclrFieldClearinterruptMask  = 0x1
)

// ClearClearinterrupt set this bit to clear RSA interrupt.
//
// ClearClearinterrupt clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearClearinterrupt() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldClearinterruptMask)
}

// RegisterConstanttimeType RSA constant time option register
type RegisterConstanttimeType uint32

func (r *RegisterConstanttimeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterConstanttimeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterConstanttimeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterConstanttimeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterConstanttimeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterConstanttimeFieldConstanttimeShift = 0
	RegisterConstanttimeFieldConstanttimeMask  = 0x1
)

// GetConstanttime Configure this bit to 0 for acceleration. 0: with acceleration, 1: without acceleration(defalut).
func (r *RegisterConstanttimeType) GetConstanttime() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConstanttimeFieldConstanttimeMask) != 0
}

// SetConstanttime Configure this bit to 0 for acceleration. 0: with acceleration, 1: without acceleration(defalut).
func (r *RegisterConstanttimeType) SetConstanttime(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConstanttimeFieldConstanttimeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConstanttimeFieldConstanttimeMask)
	}
}

// RegisterSearchenableType RSA search option
type RegisterSearchenableType uint32

func (r *RegisterSearchenableType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSearchenableType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSearchenableType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSearchenableType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSearchenableType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSearchenableFieldSearchenableShift = 0
	RegisterSearchenableFieldSearchenableMask  = 0x1
)

// GetSearchenable Configure this bit to 1 for acceleration. 1: with acceleration, 0: without acceleration(default). This option should be used together with RSA_SEARCH_POS.
func (r *RegisterSearchenableType) GetSearchenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSearchenableFieldSearchenableMask) != 0
}

// SetSearchenable Configure this bit to 1 for acceleration. 1: with acceleration, 0: without acceleration(default). This option should be used together with RSA_SEARCH_POS.
func (r *RegisterSearchenableType) SetSearchenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSearchenableFieldSearchenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSearchenableFieldSearchenableMask)
	}
}

// RegisterSearchposType RSA search position configure register
type RegisterSearchposType uint32

func (r *RegisterSearchposType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSearchposType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSearchposType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSearchposType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSearchposType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSearchposFieldSearchposShift = 0
	RegisterSearchposFieldSearchposMask  = 0xfff
)

// GetSearchpos Configure this field to set search position. This field should be used together with RSA_SEARCH_ENABLE. The field is only meaningful when RSA_SEARCH_ENABLE is high.
func (r *RegisterSearchposType) GetSearchpos() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSearchposFieldSearchposMask) >> RegisterSearchposFieldSearchposShift)
}

// SetSearchpos Configure this field to set search position. This field should be used together with RSA_SEARCH_ENABLE. The field is only meaningful when RSA_SEARCH_ENABLE is high.
func (r *RegisterSearchposType) SetSearchpos(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSearchposFieldSearchposMask)|(uint32(value)<<RegisterSearchposFieldSearchposShift))
}

// RegisterIntenaType RSA interrupt enable register
type RegisterIntenaType uint32

func (r *RegisterIntenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntenaFieldIntenaShift = 0
	RegisterIntenaFieldIntenaMask  = 0x1
)

// GetIntena Set this bit to enable interrupt that occurs when rsa calculation is done. 1'b0: disable, 1'b1: enable(default).
func (r *RegisterIntenaType) GetIntena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldIntenaMask) != 0
}

// SetIntena Set this bit to enable interrupt that occurs when rsa calculation is done. 1'b0: disable, 1'b1: enable(default).
func (r *RegisterIntenaType) SetIntena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldIntenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldIntenaMask)
	}
}

// RegisterDateType RSA version control register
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
	RegisterDateFieldDateMask  = 0x3fffffff
)

// GetDate rsa version information
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate rsa version information
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
