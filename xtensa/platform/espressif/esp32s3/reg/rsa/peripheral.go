//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package rsa

import (
	"unsafe"
	"volatile"
)

var (
	Rsa = (*_rsa)(unsafe.Pointer(uintptr(0x6003c000)))
)

type _rsa struct {
	Mmem           [128]RegisterMmemType
	Zmem           [128]RegisterZmemType
	Ymem           [128]RegisterYmemType
	Xmem           [128]RegisterXmemType
	Mprime         RegisterMprimeType
	Mode           RegisterModeType
	Clean          RegisterCleanType
	Modexpstart    RegisterModexpstartType
	Modmultstart   RegisterModmultstartType
	Multstart      RegisterMultstartType
	Idle           RegisterIdleType
	Clearinterrupt RegisterClearinterruptType
	Constanttime   RegisterConstanttimeType
	Searchenable   RegisterSearchenableType
	Searchpos      RegisterSearchposType
	Interruptena   RegisterInterruptenaType
	Date           RegisterDateType
}

// RegisterMmemType Memory M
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

// RegisterZmemType Memory Z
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

// RegisterYmemType Memory Y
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

// RegisterXmemType Memory X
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

// RegisterMprimeType RSA M' register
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

// GetMprime Stores M'
func (r *RegisterMprimeType) GetMprime() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMprimeFieldMprimeMask) >> RegisterMprimeFieldMprimeShift)
}

// SetMprime Stores M'
func (r *RegisterMprimeType) SetMprime(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMprimeFieldMprimeMask)|(uint32(value)<<RegisterMprimeFieldMprimeShift))
}

// RegisterModeType RSA length mode register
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

// GetMode Stores the RSA length mode
func (r *RegisterModeType) GetMode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterModeFieldModeMask) >> RegisterModeFieldModeShift)
}

// SetMode Stores the RSA length mode
func (r *RegisterModeType) SetMode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterModeFieldModeMask)|(uint32(value)<<RegisterModeFieldModeShift))
}

// RegisterCleanType RSA clean register
type RegisterCleanType uint32

func (r *RegisterCleanType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCleanType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCleanType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCleanType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCleanType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCleanFieldCleanShift = 0
	RegisterCleanFieldCleanMask  = 0x1
)

// GetClean The content of this bit is 1 when memories complete initialization.
func (r *RegisterCleanType) GetClean() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCleanFieldCleanMask) != 0
}

// RegisterModexpstartType Modular exponentiation trigger register.
type RegisterModexpstartType uint32

func (r *RegisterModexpstartType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterModexpstartType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterModexpstartType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterModexpstartType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterModexpstartType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterModexpstartFieldModexpstartShift = 0
	RegisterModexpstartFieldModexpstartMask  = 0x1
)

// SetModexpstart Set this bit to 1 to start the modular exponentiation.
func (r *RegisterModexpstartType) SetModexpstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterModexpstartFieldModexpstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterModexpstartFieldModexpstartMask)
	}
}

// RegisterModmultstartType Modular multiplication trigger register.
type RegisterModmultstartType uint32

func (r *RegisterModmultstartType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterModmultstartType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterModmultstartType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterModmultstartType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterModmultstartType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterModmultstartFieldModmultstartShift = 0
	RegisterModmultstartFieldModmultstartMask  = 0x1
)

// SetModmultstart Set this bit to 1 to start the modular multiplication
func (r *RegisterModmultstartType) SetModmultstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterModmultstartFieldModmultstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterModmultstartFieldModmultstartMask)
	}
}

// RegisterMultstartType Normal multiplication trigger register.
type RegisterMultstartType uint32

func (r *RegisterMultstartType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMultstartType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMultstartType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMultstartType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMultstartType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMultstartFieldMultstartShift = 0
	RegisterMultstartFieldMultstartMask  = 0x1
)

// SetMultstart Set this bit to 1 to start the multiplicaiton.
func (r *RegisterMultstartType) SetMultstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMultstartFieldMultstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMultstartFieldMultstartMask)
	}
}

// RegisterIdleType RSA idle register
type RegisterIdleType uint32

func (r *RegisterIdleType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIdleType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIdleType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIdleType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIdleType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIdleFieldIdleShift = 0
	RegisterIdleFieldIdleMask  = 0x1
)

// GetIdle The content of this bit is 1 when the RSA accelerator is idle.
func (r *RegisterIdleType) GetIdle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIdleFieldIdleMask) != 0
}

// RegisterClearinterruptType RSA interrupt clear register
type RegisterClearinterruptType uint32

func (r *RegisterClearinterruptType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClearinterruptType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterClearinterruptType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterClearinterruptType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterClearinterruptType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClearinterruptFieldClearinterruptShift = 0
	RegisterClearinterruptFieldClearinterruptMask  = 0x1
)

// ClearClearinterrupt set this bit to 1 to clear the RSA interrupt.
//
// ClearClearinterrupt clears the field, leaving the other action fields of the register as they are.
func (r *RegisterClearinterruptType) ClearClearinterrupt() {
	volatile.StoreUint32((*uint32)(r), RegisterClearinterruptFieldClearinterruptMask)
}

// RegisterConstanttimeType CONSTANT_TIME option control register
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

// GetConstanttime Controls the CONSTANT_TIME option. 0: acceleration. 1: no acceleration(by default).
func (r *RegisterConstanttimeType) GetConstanttime() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterConstanttimeFieldConstanttimeMask) != 0
}

// SetConstanttime Controls the CONSTANT_TIME option. 0: acceleration. 1: no acceleration(by default).
func (r *RegisterConstanttimeType) SetConstanttime(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterConstanttimeFieldConstanttimeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterConstanttimeFieldConstanttimeMask)
	}
}

// RegisterSearchenableType SEARCH option enable register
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

// GetSearchenable Controls the SEARCH option. 0: no acceleration(by default). 1: acceleration.
func (r *RegisterSearchenableType) GetSearchenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSearchenableFieldSearchenableMask) != 0
}

// SetSearchenable Controls the SEARCH option. 0: no acceleration(by default). 1: acceleration.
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

// GetSearchpos This field is used to configure the starting search position when the acceleration option of SEARCH is used.
func (r *RegisterSearchposType) GetSearchpos() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSearchposFieldSearchposMask) >> RegisterSearchposFieldSearchposShift)
}

// SetSearchpos This field is used to configure the starting search position when the acceleration option of SEARCH is used.
func (r *RegisterSearchposType) SetSearchpos(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSearchposFieldSearchposMask)|(uint32(value)<<RegisterSearchposFieldSearchposShift))
}

// RegisterInterruptenaType RSA interrupt enable register
type RegisterInterruptenaType uint32

func (r *RegisterInterruptenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterruptenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterruptenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterruptenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterruptenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterruptenaFieldInterruptenaShift = 0
	RegisterInterruptenaFieldInterruptenaMask  = 0x1
)

// GetInterruptena Set this bit to 1 to enable the RSA interrupt. This option is enabled by default.
func (r *RegisterInterruptenaType) GetInterruptena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInterruptenaFieldInterruptenaMask) != 0
}

// SetInterruptena Set this bit to 1 to enable the RSA interrupt. This option is enabled by default.
func (r *RegisterInterruptenaType) SetInterruptena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInterruptenaFieldInterruptenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInterruptenaFieldInterruptenaMask)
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
