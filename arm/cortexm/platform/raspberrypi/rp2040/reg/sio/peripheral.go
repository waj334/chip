//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && rp2040

package sio

import (
	"unsafe"
	"volatile"
)

var (
	Sio = (*_sio)(unsafe.Pointer(uintptr(0xd0000000)))
)

type _sio struct {
	Cpuid            RegisterCpuidType
	Gpioin           RegisterGpioinType
	Gpiohiin         RegisterGpiohiinType
	_                [4]byte
	Gpioout          RegisterGpiooutType
	Gpiooutset       RegisterGpiooutsetType
	Gpiooutclr       RegisterGpiooutclrType
	Gpiooutxor       RegisterGpiooutxorType
	Gpiooe           RegisterGpiooeType
	Gpiooeset        RegisterGpiooesetType
	Gpiooeclr        RegisterGpiooeclrType
	Gpiooexor        RegisterGpiooexorType
	Gpiohiout        RegisterGpiohioutType
	Gpiohioutset     RegisterGpiohioutsetType
	Gpiohioutclr     RegisterGpiohioutclrType
	Gpiohioutxor     RegisterGpiohioutxorType
	Gpiohioe         RegisterGpiohioeType
	Gpiohioeset      RegisterGpiohioesetType
	Gpiohioeclr      RegisterGpiohioeclrType
	Gpiohioexor      RegisterGpiohioexorType
	Fifost           RegisterFifostType
	Fifowr           RegisterFifowrType
	Fiford           RegisterFifordType
	Spinlockst       RegisterSpinlockstType
	Divudividend     RegisterDivudividendType
	Divudivisor      RegisterDivudivisorType
	Divsdividend     RegisterDivsdividendType
	Divsdivisor      RegisterDivsdivisorType
	Divquotient      RegisterDivquotientType
	Divremainder     RegisterDivremainderType
	Divcsr           RegisterDivcsrType
	_                [4]byte
	Interp0accum0    RegisterInterp0accum0Type
	Interp0accum1    RegisterInterp0accum1Type
	Interp0base0     RegisterInterp0base0Type
	Interp0base1     RegisterInterp0base1Type
	Interp0base2     RegisterInterp0base2Type
	Interp0poplane0  RegisterInterp0poplane0Type
	Interp0poplane1  RegisterInterp0poplane1Type
	Interp0popfull   RegisterInterp0popfullType
	Interp0peeklane0 RegisterInterp0peeklane0Type
	Interp0peeklane1 RegisterInterp0peeklane1Type
	Interp0peekfull  RegisterInterp0peekfullType
	Interp0ctrllane0 RegisterInterp0ctrllane0Type
	Interp0ctrllane1 RegisterInterp0ctrllane1Type
	Interp0accum0add RegisterInterp0accum0addType
	Interp0accum1add RegisterInterp0accum1addType
	Interp0base1and0 RegisterInterp0base1and0Type
	Interp1accum0    RegisterInterp1accum0Type
	Interp1accum1    RegisterInterp1accum1Type
	Interp1base0     RegisterInterp1base0Type
	Interp1base1     RegisterInterp1base1Type
	Interp1base2     RegisterInterp1base2Type
	Interp1poplane0  RegisterInterp1poplane0Type
	Interp1poplane1  RegisterInterp1poplane1Type
	Interp1popfull   RegisterInterp1popfullType
	Interp1peeklane0 RegisterInterp1peeklane0Type
	Interp1peeklane1 RegisterInterp1peeklane1Type
	Interp1peekfull  RegisterInterp1peekfullType
	Interp1ctrllane0 RegisterInterp1ctrllane0Type
	Interp1ctrllane1 RegisterInterp1ctrllane1Type
	Interp1accum0add RegisterInterp1accum0addType
	Interp1accum1add RegisterInterp1accum1addType
	Interp1base1and0 RegisterInterp1base1and0Type
	Spinlock0        RegisterSpinlock0Type
	Spinlock1        RegisterSpinlock1Type
	Spinlock2        RegisterSpinlock2Type
	Spinlock3        RegisterSpinlock3Type
	Spinlock4        RegisterSpinlock4Type
	Spinlock5        RegisterSpinlock5Type
	Spinlock6        RegisterSpinlock6Type
	Spinlock7        RegisterSpinlock7Type
	Spinlock8        RegisterSpinlock8Type
	Spinlock9        RegisterSpinlock9Type
	Spinlock10       RegisterSpinlock10Type
	Spinlock11       RegisterSpinlock11Type
	Spinlock12       RegisterSpinlock12Type
	Spinlock13       RegisterSpinlock13Type
	Spinlock14       RegisterSpinlock14Type
	Spinlock15       RegisterSpinlock15Type
	Spinlock16       RegisterSpinlock16Type
	Spinlock17       RegisterSpinlock17Type
	Spinlock18       RegisterSpinlock18Type
	Spinlock19       RegisterSpinlock19Type
	Spinlock20       RegisterSpinlock20Type
	Spinlock21       RegisterSpinlock21Type
	Spinlock22       RegisterSpinlock22Type
	Spinlock23       RegisterSpinlock23Type
	Spinlock24       RegisterSpinlock24Type
	Spinlock25       RegisterSpinlock25Type
	Spinlock26       RegisterSpinlock26Type
	Spinlock27       RegisterSpinlock27Type
	Spinlock28       RegisterSpinlock28Type
	Spinlock29       RegisterSpinlock29Type
	Spinlock30       RegisterSpinlock30Type
	Spinlock31       RegisterSpinlock31Type
}

// RegisterCpuidType Processor core identifier
type RegisterCpuidType uint32

func (r *RegisterCpuidType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuidType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuidType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuidType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuidType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuidFieldCpuidShift = 0
	RegisterCpuidFieldCpuidMask  = 0xffffffff
)

// GetCpuid Value is 0 when read from processor core 0, and 1 when read from processor core 1.
func (r *RegisterCpuidType) GetCpuid() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCpuidFieldCpuidMask) >> RegisterCpuidFieldCpuidShift)
}

// RegisterGpioinType Input value for GPIO pins
type RegisterGpioinType uint32

func (r *RegisterGpioinType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpioinType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpioinType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpioinType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpioinType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpioinFieldGpioinShift = 0
	RegisterGpioinFieldGpioinMask  = 0x3fffffff
)

// GetGpioin Input value for GPIO0...29
func (r *RegisterGpioinType) GetGpioin() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGpioinFieldGpioinMask) >> RegisterGpioinFieldGpioinShift)
}

// RegisterGpiohiinType Input value for QSPI pins
type RegisterGpiohiinType uint32

func (r *RegisterGpiohiinType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpiohiinType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpiohiinType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpiohiinType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpiohiinType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpiohiinFieldGpiohiinShift = 0
	RegisterGpiohiinFieldGpiohiinMask  = 0x3f
)

// GetGpiohiin Input value on QSPI IO in order 0..5: SCLK, SSn, SD0, SD1, SD2, SD3
func (r *RegisterGpiohiinType) GetGpiohiin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpiohiinFieldGpiohiinMask) >> RegisterGpiohiinFieldGpiohiinShift)
}

// RegisterGpiooutType GPIO output value
type RegisterGpiooutType uint32

func (r *RegisterGpiooutType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpiooutType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpiooutType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpiooutType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpiooutType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpiooutFieldGpiooutShift = 0
	RegisterGpiooutFieldGpiooutMask  = 0x3fffffff
)

// GetGpioout Set output level (1/0 -> high/low) for GPIO0...29. Reading back gives the last value written, NOT the input value from the pins. If core 0 and core 1 both write to GPIO_OUT simultaneously (or to a SET/CLR/XOR alias), the result is as though the write from core 0 took place first, and the write from core 1 was then applied to that intermediate result.
func (r *RegisterGpiooutType) GetGpioout() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGpiooutFieldGpiooutMask) >> RegisterGpiooutFieldGpiooutShift)
}

// SetGpioout Set output level (1/0 -> high/low) for GPIO0...29. Reading back gives the last value written, NOT the input value from the pins. If core 0 and core 1 both write to GPIO_OUT simultaneously (or to a SET/CLR/XOR alias), the result is as though the write from core 0 took place first, and the write from core 1 was then applied to that intermediate result.
func (r *RegisterGpiooutType) SetGpioout(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiooutFieldGpiooutMask)|(uint32(value)<<RegisterGpiooutFieldGpiooutShift))
}

// RegisterGpiooutsetType GPIO output value set
type RegisterGpiooutsetType uint32

func (r *RegisterGpiooutsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpiooutsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterGpiooutsetType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterGpiooutsetType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterGpiooutsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpiooutsetFieldGpiooutsetShift = 0
	RegisterGpiooutsetFieldGpiooutsetMask  = 0x3fffffff
)

// SetGpiooutset Perform an atomic bit-set on GPIO_OUT, i.e. `GPIO_OUT |= wdata`
//
// SetGpiooutset sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterGpiooutsetType) SetGpiooutset(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterGpiooutsetFieldGpiooutsetShift) & RegisterGpiooutsetFieldGpiooutsetMask))
}

// RegisterGpiooutclrType GPIO output value clear
type RegisterGpiooutclrType uint32

func (r *RegisterGpiooutclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpiooutclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterGpiooutclrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterGpiooutclrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterGpiooutclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpiooutclrFieldGpiooutclrShift = 0
	RegisterGpiooutclrFieldGpiooutclrMask  = 0x3fffffff
)

// ClearGpiooutclr Perform an atomic bit-clear on GPIO_OUT, i.e. `GPIO_OUT &= ~wdata`
//
// ClearGpiooutclr clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterGpiooutclrType) ClearGpiooutclr(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterGpiooutclrFieldGpiooutclrShift) & RegisterGpiooutclrFieldGpiooutclrMask))
}

// RegisterGpiooutxorType GPIO output value XOR
type RegisterGpiooutxorType uint32

func (r *RegisterGpiooutxorType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpiooutxorType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterGpiooutxorType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterGpiooutxorType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterGpiooutxorType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpiooutxorFieldGpiooutxorShift = 0
	RegisterGpiooutxorFieldGpiooutxorMask  = 0x3fffffff
)

// ToggleGpiooutxor Perform an atomic bitwise XOR on GPIO_OUT, i.e. `GPIO_OUT ^= wdata`
//
// ToggleGpiooutxor toggles the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterGpiooutxorType) ToggleGpiooutxor(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterGpiooutxorFieldGpiooutxorShift) & RegisterGpiooutxorFieldGpiooutxorMask))
}

// RegisterGpiooeType GPIO output enable
type RegisterGpiooeType uint32

func (r *RegisterGpiooeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpiooeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpiooeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpiooeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpiooeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpiooeFieldGpiooeShift = 0
	RegisterGpiooeFieldGpiooeMask  = 0x3fffffff
)

// GetGpiooe Set output enable (1/0 -> output/input) for GPIO0...29. Reading back gives the last value written. If core 0 and core 1 both write to GPIO_OE simultaneously (or to a SET/CLR/XOR alias), the result is as though the write from core 0 took place first, and the write from core 1 was then applied to that intermediate result.
func (r *RegisterGpiooeType) GetGpiooe() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGpiooeFieldGpiooeMask) >> RegisterGpiooeFieldGpiooeShift)
}

// SetGpiooe Set output enable (1/0 -> output/input) for GPIO0...29. Reading back gives the last value written. If core 0 and core 1 both write to GPIO_OE simultaneously (or to a SET/CLR/XOR alias), the result is as though the write from core 0 took place first, and the write from core 1 was then applied to that intermediate result.
func (r *RegisterGpiooeType) SetGpiooe(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiooeFieldGpiooeMask)|(uint32(value)<<RegisterGpiooeFieldGpiooeShift))
}

// RegisterGpiooesetType GPIO output enable set
type RegisterGpiooesetType uint32

func (r *RegisterGpiooesetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpiooesetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterGpiooesetType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterGpiooesetType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterGpiooesetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpiooesetFieldGpiooesetShift = 0
	RegisterGpiooesetFieldGpiooesetMask  = 0x3fffffff
)

// SetGpiooeset Perform an atomic bit-set on GPIO_OE, i.e. `GPIO_OE |= wdata`
//
// SetGpiooeset sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterGpiooesetType) SetGpiooeset(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterGpiooesetFieldGpiooesetShift) & RegisterGpiooesetFieldGpiooesetMask))
}

// RegisterGpiooeclrType GPIO output enable clear
type RegisterGpiooeclrType uint32

func (r *RegisterGpiooeclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpiooeclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterGpiooeclrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterGpiooeclrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterGpiooeclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpiooeclrFieldGpiooeclrShift = 0
	RegisterGpiooeclrFieldGpiooeclrMask  = 0x3fffffff
)

// ClearGpiooeclr Perform an atomic bit-clear on GPIO_OE, i.e. `GPIO_OE &= ~wdata`
//
// ClearGpiooeclr clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterGpiooeclrType) ClearGpiooeclr(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterGpiooeclrFieldGpiooeclrShift) & RegisterGpiooeclrFieldGpiooeclrMask))
}

// RegisterGpiooexorType GPIO output enable XOR
type RegisterGpiooexorType uint32

func (r *RegisterGpiooexorType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpiooexorType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterGpiooexorType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterGpiooexorType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterGpiooexorType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpiooexorFieldGpiooexorShift = 0
	RegisterGpiooexorFieldGpiooexorMask  = 0x3fffffff
)

// ToggleGpiooexor Perform an atomic bitwise XOR on GPIO_OE, i.e. `GPIO_OE ^= wdata`
//
// ToggleGpiooexor toggles the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterGpiooexorType) ToggleGpiooexor(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterGpiooexorFieldGpiooexorShift) & RegisterGpiooexorFieldGpiooexorMask))
}

// RegisterGpiohioutType QSPI output value
type RegisterGpiohioutType uint32

func (r *RegisterGpiohioutType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpiohioutType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpiohioutType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpiohioutType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpiohioutType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpiohioutFieldGpiohioutShift = 0
	RegisterGpiohioutFieldGpiohioutMask  = 0x3f
)

// GetGpiohiout Set output level (1/0 -> high/low) for QSPI IO0...5. Reading back gives the last value written, NOT the input value from the pins. If core 0 and core 1 both write to GPIO_HI_OUT simultaneously (or to a SET/CLR/XOR alias), the result is as though the write from core 0 took place first, and the write from core 1 was then applied to that intermediate result.
func (r *RegisterGpiohioutType) GetGpiohiout() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpiohioutFieldGpiohioutMask) >> RegisterGpiohioutFieldGpiohioutShift)
}

// SetGpiohiout Set output level (1/0 -> high/low) for QSPI IO0...5. Reading back gives the last value written, NOT the input value from the pins. If core 0 and core 1 both write to GPIO_HI_OUT simultaneously (or to a SET/CLR/XOR alias), the result is as though the write from core 0 took place first, and the write from core 1 was then applied to that intermediate result.
func (r *RegisterGpiohioutType) SetGpiohiout(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioutFieldGpiohioutMask)|(uint32(value)<<RegisterGpiohioutFieldGpiohioutShift))
}

// RegisterGpiohioutsetType QSPI output value set
type RegisterGpiohioutsetType uint32

func (r *RegisterGpiohioutsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpiohioutsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterGpiohioutsetType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterGpiohioutsetType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterGpiohioutsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpiohioutsetFieldGpiohioutsetShift = 0
	RegisterGpiohioutsetFieldGpiohioutsetMask  = 0x3f
)

// SetGpiohioutset Perform an atomic bit-set on GPIO_HI_OUT, i.e. `GPIO_HI_OUT |= wdata`
//
// SetGpiohioutset sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterGpiohioutsetType) SetGpiohioutset(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterGpiohioutsetFieldGpiohioutsetShift) & RegisterGpiohioutsetFieldGpiohioutsetMask))
}

// RegisterGpiohioutclrType QSPI output value clear
type RegisterGpiohioutclrType uint32

func (r *RegisterGpiohioutclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpiohioutclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterGpiohioutclrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterGpiohioutclrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterGpiohioutclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpiohioutclrFieldGpiohioutclrShift = 0
	RegisterGpiohioutclrFieldGpiohioutclrMask  = 0x3f
)

// ClearGpiohioutclr Perform an atomic bit-clear on GPIO_HI_OUT, i.e. `GPIO_HI_OUT &= ~wdata`
//
// ClearGpiohioutclr clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterGpiohioutclrType) ClearGpiohioutclr(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterGpiohioutclrFieldGpiohioutclrShift) & RegisterGpiohioutclrFieldGpiohioutclrMask))
}

// RegisterGpiohioutxorType QSPI output value XOR
type RegisterGpiohioutxorType uint32

func (r *RegisterGpiohioutxorType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpiohioutxorType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterGpiohioutxorType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterGpiohioutxorType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterGpiohioutxorType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpiohioutxorFieldGpiohioutxorShift = 0
	RegisterGpiohioutxorFieldGpiohioutxorMask  = 0x3f
)

// ToggleGpiohioutxor Perform an atomic bitwise XOR on GPIO_HI_OUT, i.e. `GPIO_HI_OUT ^= wdata`
//
// ToggleGpiohioutxor toggles the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterGpiohioutxorType) ToggleGpiohioutxor(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterGpiohioutxorFieldGpiohioutxorShift) & RegisterGpiohioutxorFieldGpiohioutxorMask))
}

// RegisterGpiohioeType QSPI output enable
type RegisterGpiohioeType uint32

func (r *RegisterGpiohioeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpiohioeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpiohioeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpiohioeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpiohioeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpiohioeFieldGpiohioeShift = 0
	RegisterGpiohioeFieldGpiohioeMask  = 0x3f
)

// GetGpiohioe Set output enable (1/0 -> output/input) for QSPI IO0...5. Reading back gives the last value written. If core 0 and core 1 both write to GPIO_HI_OE simultaneously (or to a SET/CLR/XOR alias), the result is as though the write from core 0 took place first, and the write from core 1 was then applied to that intermediate result.
func (r *RegisterGpiohioeType) GetGpiohioe() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpiohioeFieldGpiohioeMask) >> RegisterGpiohioeFieldGpiohioeShift)
}

// SetGpiohioe Set output enable (1/0 -> output/input) for QSPI IO0...5. Reading back gives the last value written. If core 0 and core 1 both write to GPIO_HI_OE simultaneously (or to a SET/CLR/XOR alias), the result is as though the write from core 0 took place first, and the write from core 1 was then applied to that intermediate result.
func (r *RegisterGpiohioeType) SetGpiohioe(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioeFieldGpiohioeMask)|(uint32(value)<<RegisterGpiohioeFieldGpiohioeShift))
}

// RegisterGpiohioesetType QSPI output enable set
type RegisterGpiohioesetType uint32

func (r *RegisterGpiohioesetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpiohioesetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterGpiohioesetType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterGpiohioesetType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterGpiohioesetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpiohioesetFieldGpiohioesetShift = 0
	RegisterGpiohioesetFieldGpiohioesetMask  = 0x3f
)

// SetGpiohioeset Perform an atomic bit-set on GPIO_HI_OE, i.e. `GPIO_HI_OE |= wdata`
//
// SetGpiohioeset sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterGpiohioesetType) SetGpiohioeset(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterGpiohioesetFieldGpiohioesetShift) & RegisterGpiohioesetFieldGpiohioesetMask))
}

// RegisterGpiohioeclrType QSPI output enable clear
type RegisterGpiohioeclrType uint32

func (r *RegisterGpiohioeclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpiohioeclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterGpiohioeclrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterGpiohioeclrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterGpiohioeclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpiohioeclrFieldGpiohioeclrShift = 0
	RegisterGpiohioeclrFieldGpiohioeclrMask  = 0x3f
)

// ClearGpiohioeclr Perform an atomic bit-clear on GPIO_HI_OE, i.e. `GPIO_HI_OE &= ~wdata`
//
// ClearGpiohioeclr clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterGpiohioeclrType) ClearGpiohioeclr(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterGpiohioeclrFieldGpiohioeclrShift) & RegisterGpiohioeclrFieldGpiohioeclrMask))
}

// RegisterGpiohioexorType QSPI output enable XOR
type RegisterGpiohioexorType uint32

func (r *RegisterGpiohioexorType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpiohioexorType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterGpiohioexorType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterGpiohioexorType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterGpiohioexorType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpiohioexorFieldGpiohioexorShift = 0
	RegisterGpiohioexorFieldGpiohioexorMask  = 0x3f
)

// ToggleGpiohioexor Perform an atomic bitwise XOR on GPIO_HI_OE, i.e. `GPIO_HI_OE ^= wdata`
//
// ToggleGpiohioexor toggles the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterGpiohioexorType) ToggleGpiohioexor(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterGpiohioexorFieldGpiohioexorShift) & RegisterGpiohioexorFieldGpiohioexorMask))
}

// RegisterFifostType Status register for inter-core FIFOs (mailboxes). There is one FIFO in the core 0 -> core 1 direction, and one core 1 -> core 0. Both are 32 bits wide and 8 words deep. Core 0 can see the read side of the 1->0 FIFO (RX), and the write side of 0->1 FIFO (TX). Core 1 can see the read side of the 0->1 FIFO (RX), and the write side of 1->0 FIFO (TX). The SIO IRQ for each core is the logical OR of the VLD, WOF and ROE fields of its FIFO_ST register.
type RegisterFifostType uint32

func (r *RegisterFifostType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFifostType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterFifostType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterFifostType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterFifostType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFifostFieldVldShift = 0
	RegisterFifostFieldVldMask  = 0x1
)

// GetVld Value is 1 if this core's RX FIFO is not empty (i.e. if FIFO_RD is valid)
func (r *RegisterFifostType) GetVld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifostFieldVldMask) != 0
}

const (
	RegisterFifostFieldRdyShift = 1
	RegisterFifostFieldRdyMask  = 0x2
)

// GetRdy Value is 1 if this core's TX FIFO is not full (i.e. if FIFO_WR is ready for more data)
func (r *RegisterFifostType) GetRdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifostFieldRdyMask) != 0
}

const (
	RegisterFifostFieldWofShift = 2
	RegisterFifostFieldWofMask  = 0x4
)

// GetWof Sticky flag indicating the TX FIFO was written when full. This write was ignored by the FIFO.
func (r *RegisterFifostType) GetWof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifostFieldWofMask) != 0
}

// ClearWof Sticky flag indicating the TX FIFO was written when full. This write was ignored by the FIFO.
//
// ClearWof clears the field, leaving the other action fields of the register as they are.
func (r *RegisterFifostType) ClearWof() {
	volatile.StoreUint32((*uint32)(r), RegisterFifostFieldWofMask)
}

const (
	RegisterFifostFieldRoeShift = 3
	RegisterFifostFieldRoeMask  = 0x8
)

// GetRoe Sticky flag indicating the RX FIFO was read when empty. This read was ignored by the FIFO.
func (r *RegisterFifostType) GetRoe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFifostFieldRoeMask) != 0
}

// ClearRoe Sticky flag indicating the RX FIFO was read when empty. This read was ignored by the FIFO.
//
// ClearRoe clears the field, leaving the other action fields of the register as they are.
func (r *RegisterFifostType) ClearRoe() {
	volatile.StoreUint32((*uint32)(r), RegisterFifostFieldRoeMask)
}

// RegisterFifowrType Write access to this core's TX FIFO
type RegisterFifowrType uint32

func (r *RegisterFifowrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFifowrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFifowrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFifowrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFifowrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFifowrFieldFifowrShift = 0
	RegisterFifowrFieldFifowrMask  = 0xffffffff
)

func (r *RegisterFifowrType) SetFifowr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFifowrFieldFifowrMask)|(uint32(value)<<RegisterFifowrFieldFifowrShift))
}

// RegisterFifordType Read access to this core's RX FIFO
type RegisterFifordType uint32

func (r *RegisterFifordType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFifordType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFifordType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFifordType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFifordType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFifordFieldFifordShift = 0
	RegisterFifordFieldFifordMask  = 0xffffffff
)

func (r *RegisterFifordType) GetFiford() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterFifordFieldFifordMask) >> RegisterFifordFieldFifordShift)
}

// RegisterSpinlockstType Spinlock state A bitmap containing the state of all 32 spinlocks (1=locked). Mainly intended for debugging.
type RegisterSpinlockstType uint32

func (r *RegisterSpinlockstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlockstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlockstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlockstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlockstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlockstFieldSpinlockstShift = 0
	RegisterSpinlockstFieldSpinlockstMask  = 0xffffffff
)

func (r *RegisterSpinlockstType) GetSpinlockst() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlockstFieldSpinlockstMask) >> RegisterSpinlockstFieldSpinlockstShift)
}

// RegisterDivudividendType Divider unsigned dividend Write to the DIVIDEND operand of the divider, i.e. the p in `p / q`. Any operand write starts a new calculation. The results appear in QUOTIENT, REMAINDER. UDIVIDEND/SDIVIDEND are aliases of the same internal register. The U alias starts an unsigned calculation, and the S alias starts a signed calculation.
type RegisterDivudividendType uint32

func (r *RegisterDivudividendType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDivudividendType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDivudividendType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDivudividendType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDivudividendType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDivudividendFieldDivudividendShift = 0
	RegisterDivudividendFieldDivudividendMask  = 0xffffffff
)

func (r *RegisterDivudividendType) GetDivudividend() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDivudividendFieldDivudividendMask) >> RegisterDivudividendFieldDivudividendShift)
}

func (r *RegisterDivudividendType) SetDivudividend(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDivudividendFieldDivudividendMask)|(uint32(value)<<RegisterDivudividendFieldDivudividendShift))
}

// RegisterDivudivisorType Divider unsigned divisor Write to the DIVISOR operand of the divider, i.e. the q in `p / q`. Any operand write starts a new calculation. The results appear in QUOTIENT, REMAINDER. UDIVISOR/SDIVISOR are aliases of the same internal register. The U alias starts an unsigned calculation, and the S alias starts a signed calculation.
type RegisterDivudivisorType uint32

func (r *RegisterDivudivisorType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDivudivisorType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDivudivisorType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDivudivisorType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDivudivisorType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDivudivisorFieldDivudivisorShift = 0
	RegisterDivudivisorFieldDivudivisorMask  = 0xffffffff
)

func (r *RegisterDivudivisorType) GetDivudivisor() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDivudivisorFieldDivudivisorMask) >> RegisterDivudivisorFieldDivudivisorShift)
}

func (r *RegisterDivudivisorType) SetDivudivisor(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDivudivisorFieldDivudivisorMask)|(uint32(value)<<RegisterDivudivisorFieldDivudivisorShift))
}

// RegisterDivsdividendType Divider signed dividend The same as UDIVIDEND, but starts a signed calculation, rather than unsigned.
type RegisterDivsdividendType uint32

func (r *RegisterDivsdividendType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDivsdividendType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDivsdividendType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDivsdividendType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDivsdividendType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDivsdividendFieldDivsdividendShift = 0
	RegisterDivsdividendFieldDivsdividendMask  = 0xffffffff
)

func (r *RegisterDivsdividendType) GetDivsdividend() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDivsdividendFieldDivsdividendMask) >> RegisterDivsdividendFieldDivsdividendShift)
}

func (r *RegisterDivsdividendType) SetDivsdividend(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDivsdividendFieldDivsdividendMask)|(uint32(value)<<RegisterDivsdividendFieldDivsdividendShift))
}

// RegisterDivsdivisorType Divider signed divisor The same as UDIVISOR, but starts a signed calculation, rather than unsigned.
type RegisterDivsdivisorType uint32

func (r *RegisterDivsdivisorType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDivsdivisorType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDivsdivisorType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDivsdivisorType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDivsdivisorType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDivsdivisorFieldDivsdivisorShift = 0
	RegisterDivsdivisorFieldDivsdivisorMask  = 0xffffffff
)

func (r *RegisterDivsdivisorType) GetDivsdivisor() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDivsdivisorFieldDivsdivisorMask) >> RegisterDivsdivisorFieldDivsdivisorShift)
}

func (r *RegisterDivsdivisorType) SetDivsdivisor(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDivsdivisorFieldDivsdivisorMask)|(uint32(value)<<RegisterDivsdivisorFieldDivsdivisorShift))
}

// RegisterDivquotientType Divider result quotient The result of `DIVIDEND / DIVISOR` (division). Contents undefined while CSR_READY is low. For signed calculations, QUOTIENT is negative when the signs of DIVIDEND and DIVISOR differ. This register can be written to directly, for context save/restore purposes. This halts any in-progress calculation and sets the CSR_READY and CSR_DIRTY flags. Reading from QUOTIENT clears the CSR_DIRTY flag, so should read results in the order REMAINDER, QUOTIENT if CSR_DIRTY is used.
type RegisterDivquotientType uint32

func (r *RegisterDivquotientType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDivquotientType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDivquotientType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDivquotientType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDivquotientType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDivquotientFieldDivquotientShift = 0
	RegisterDivquotientFieldDivquotientMask  = 0xffffffff
)

func (r *RegisterDivquotientType) GetDivquotient() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDivquotientFieldDivquotientMask) >> RegisterDivquotientFieldDivquotientShift)
}

func (r *RegisterDivquotientType) SetDivquotient(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDivquotientFieldDivquotientMask)|(uint32(value)<<RegisterDivquotientFieldDivquotientShift))
}

// RegisterDivremainderType Divider result remainder The result of `DIVIDEND % DIVISOR` (modulo). Contents undefined while CSR_READY is low. For signed calculations, REMAINDER is negative only when DIVIDEND is negative. This register can be written to directly, for context save/restore purposes. This halts any in-progress calculation and sets the CSR_READY and CSR_DIRTY flags.
type RegisterDivremainderType uint32

func (r *RegisterDivremainderType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDivremainderType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDivremainderType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDivremainderType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDivremainderType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDivremainderFieldDivremainderShift = 0
	RegisterDivremainderFieldDivremainderMask  = 0xffffffff
)

func (r *RegisterDivremainderType) GetDivremainder() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDivremainderFieldDivremainderMask) >> RegisterDivremainderFieldDivremainderShift)
}

func (r *RegisterDivremainderType) SetDivremainder(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDivremainderFieldDivremainderMask)|(uint32(value)<<RegisterDivremainderFieldDivremainderShift))
}

// RegisterDivcsrType Control and status register for divider.
type RegisterDivcsrType uint32

func (r *RegisterDivcsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDivcsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDivcsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDivcsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDivcsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDivcsrFieldReadyShift = 0
	RegisterDivcsrFieldReadyMask  = 0x1
)

// GetReady Reads as 0 when a calculation is in progress, 1 otherwise. Writing an operand (xDIVIDEND, xDIVISOR) will immediately start a new calculation, no matter if one is already in progress. Writing to a result register will immediately terminate any in-progress calculation and set the READY and DIRTY flags.
func (r *RegisterDivcsrType) GetReady() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDivcsrFieldReadyMask) != 0
}

const (
	RegisterDivcsrFieldDirtyShift = 1
	RegisterDivcsrFieldDirtyMask  = 0x2
)

// GetDirty Changes to 1 when any register is written, and back to 0 when QUOTIENT is read. Software can use this flag to make save/restore more efficient (skip if not DIRTY). If the flag is used in this way, it's recommended to either read QUOTIENT only, or REMAINDER and then QUOTIENT, to prevent data loss on context switch.
func (r *RegisterDivcsrType) GetDirty() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDivcsrFieldDirtyMask) != 0
}

// RegisterInterp0accum0Type Read/write access to accumulator 0
type RegisterInterp0accum0Type uint32

func (r *RegisterInterp0accum0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterp0accum0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterp0accum0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterp0accum0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterp0accum0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterp0accum0FieldInterp0accum0Shift = 0
	RegisterInterp0accum0FieldInterp0accum0Mask  = 0xffffffff
)

func (r *RegisterInterp0accum0Type) GetInterp0accum0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInterp0accum0FieldInterp0accum0Mask) >> RegisterInterp0accum0FieldInterp0accum0Shift)
}

func (r *RegisterInterp0accum0Type) SetInterp0accum0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterp0accum0FieldInterp0accum0Mask)|(uint32(value)<<RegisterInterp0accum0FieldInterp0accum0Shift))
}

// RegisterInterp0accum1Type Read/write access to accumulator 1
type RegisterInterp0accum1Type uint32

func (r *RegisterInterp0accum1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterp0accum1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterp0accum1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterp0accum1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterp0accum1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterp0accum1FieldInterp0accum1Shift = 0
	RegisterInterp0accum1FieldInterp0accum1Mask  = 0xffffffff
)

func (r *RegisterInterp0accum1Type) GetInterp0accum1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInterp0accum1FieldInterp0accum1Mask) >> RegisterInterp0accum1FieldInterp0accum1Shift)
}

func (r *RegisterInterp0accum1Type) SetInterp0accum1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterp0accum1FieldInterp0accum1Mask)|(uint32(value)<<RegisterInterp0accum1FieldInterp0accum1Shift))
}

// RegisterInterp0base0Type Read/write access to BASE0 register.
type RegisterInterp0base0Type uint32

func (r *RegisterInterp0base0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterp0base0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterp0base0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterp0base0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterp0base0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterp0base0FieldInterp0base0Shift = 0
	RegisterInterp0base0FieldInterp0base0Mask  = 0xffffffff
)

func (r *RegisterInterp0base0Type) GetInterp0base0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInterp0base0FieldInterp0base0Mask) >> RegisterInterp0base0FieldInterp0base0Shift)
}

func (r *RegisterInterp0base0Type) SetInterp0base0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterp0base0FieldInterp0base0Mask)|(uint32(value)<<RegisterInterp0base0FieldInterp0base0Shift))
}

// RegisterInterp0base1Type Read/write access to BASE1 register.
type RegisterInterp0base1Type uint32

func (r *RegisterInterp0base1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterp0base1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterp0base1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterp0base1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterp0base1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterp0base1FieldInterp0base1Shift = 0
	RegisterInterp0base1FieldInterp0base1Mask  = 0xffffffff
)

func (r *RegisterInterp0base1Type) GetInterp0base1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInterp0base1FieldInterp0base1Mask) >> RegisterInterp0base1FieldInterp0base1Shift)
}

func (r *RegisterInterp0base1Type) SetInterp0base1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterp0base1FieldInterp0base1Mask)|(uint32(value)<<RegisterInterp0base1FieldInterp0base1Shift))
}

// RegisterInterp0base2Type Read/write access to BASE2 register.
type RegisterInterp0base2Type uint32

func (r *RegisterInterp0base2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterp0base2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterp0base2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterp0base2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterp0base2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterp0base2FieldInterp0base2Shift = 0
	RegisterInterp0base2FieldInterp0base2Mask  = 0xffffffff
)

func (r *RegisterInterp0base2Type) GetInterp0base2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInterp0base2FieldInterp0base2Mask) >> RegisterInterp0base2FieldInterp0base2Shift)
}

func (r *RegisterInterp0base2Type) SetInterp0base2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterp0base2FieldInterp0base2Mask)|(uint32(value)<<RegisterInterp0base2FieldInterp0base2Shift))
}

// RegisterInterp0poplane0Type Read LANE0 result, and simultaneously write lane results to both accumulators (POP).
type RegisterInterp0poplane0Type uint32

func (r *RegisterInterp0poplane0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterp0poplane0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterp0poplane0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterp0poplane0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterp0poplane0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterp0poplane0FieldInterp0poplane0Shift = 0
	RegisterInterp0poplane0FieldInterp0poplane0Mask  = 0xffffffff
)

func (r *RegisterInterp0poplane0Type) GetInterp0poplane0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInterp0poplane0FieldInterp0poplane0Mask) >> RegisterInterp0poplane0FieldInterp0poplane0Shift)
}

// RegisterInterp0poplane1Type Read LANE1 result, and simultaneously write lane results to both accumulators (POP).
type RegisterInterp0poplane1Type uint32

func (r *RegisterInterp0poplane1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterp0poplane1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterp0poplane1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterp0poplane1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterp0poplane1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterp0poplane1FieldInterp0poplane1Shift = 0
	RegisterInterp0poplane1FieldInterp0poplane1Mask  = 0xffffffff
)

func (r *RegisterInterp0poplane1Type) GetInterp0poplane1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInterp0poplane1FieldInterp0poplane1Mask) >> RegisterInterp0poplane1FieldInterp0poplane1Shift)
}

// RegisterInterp0popfullType Read FULL result, and simultaneously write lane results to both accumulators (POP).
type RegisterInterp0popfullType uint32

func (r *RegisterInterp0popfullType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterp0popfullType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterp0popfullType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterp0popfullType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterp0popfullType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterp0popfullFieldInterp0popfullShift = 0
	RegisterInterp0popfullFieldInterp0popfullMask  = 0xffffffff
)

func (r *RegisterInterp0popfullType) GetInterp0popfull() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInterp0popfullFieldInterp0popfullMask) >> RegisterInterp0popfullFieldInterp0popfullShift)
}

// RegisterInterp0peeklane0Type Read LANE0 result, without altering any internal state (PEEK).
type RegisterInterp0peeklane0Type uint32

func (r *RegisterInterp0peeklane0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterp0peeklane0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterp0peeklane0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterp0peeklane0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterp0peeklane0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterp0peeklane0FieldInterp0peeklane0Shift = 0
	RegisterInterp0peeklane0FieldInterp0peeklane0Mask  = 0xffffffff
)

func (r *RegisterInterp0peeklane0Type) GetInterp0peeklane0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInterp0peeklane0FieldInterp0peeklane0Mask) >> RegisterInterp0peeklane0FieldInterp0peeklane0Shift)
}

// RegisterInterp0peeklane1Type Read LANE1 result, without altering any internal state (PEEK).
type RegisterInterp0peeklane1Type uint32

func (r *RegisterInterp0peeklane1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterp0peeklane1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterp0peeklane1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterp0peeklane1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterp0peeklane1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterp0peeklane1FieldInterp0peeklane1Shift = 0
	RegisterInterp0peeklane1FieldInterp0peeklane1Mask  = 0xffffffff
)

func (r *RegisterInterp0peeklane1Type) GetInterp0peeklane1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInterp0peeklane1FieldInterp0peeklane1Mask) >> RegisterInterp0peeklane1FieldInterp0peeklane1Shift)
}

// RegisterInterp0peekfullType Read FULL result, without altering any internal state (PEEK).
type RegisterInterp0peekfullType uint32

func (r *RegisterInterp0peekfullType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterp0peekfullType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterp0peekfullType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterp0peekfullType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterp0peekfullType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterp0peekfullFieldInterp0peekfullShift = 0
	RegisterInterp0peekfullFieldInterp0peekfullMask  = 0xffffffff
)

func (r *RegisterInterp0peekfullType) GetInterp0peekfull() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInterp0peekfullFieldInterp0peekfullMask) >> RegisterInterp0peekfullFieldInterp0peekfullShift)
}

// RegisterInterp0ctrllane0Type Control register for lane 0
type RegisterInterp0ctrllane0Type uint32

func (r *RegisterInterp0ctrllane0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterp0ctrllane0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterp0ctrllane0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterp0ctrllane0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterp0ctrllane0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterp0ctrllane0FieldShiftShift = 0
	RegisterInterp0ctrllane0FieldShiftMask  = 0x1f
)

// GetShift Logical right-shift applied to accumulator before masking
func (r *RegisterInterp0ctrllane0Type) GetShift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInterp0ctrllane0FieldShiftMask) >> RegisterInterp0ctrllane0FieldShiftShift)
}

// SetShift Logical right-shift applied to accumulator before masking
func (r *RegisterInterp0ctrllane0Type) SetShift(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterp0ctrllane0FieldShiftMask)|(uint32(value)<<RegisterInterp0ctrllane0FieldShiftShift))
}

const (
	RegisterInterp0ctrllane0FieldMasklsbShift = 5
	RegisterInterp0ctrllane0FieldMasklsbMask  = 0x3e0
)

// GetMasklsb The least-significant bit allowed to pass by the mask (inclusive)
func (r *RegisterInterp0ctrllane0Type) GetMasklsb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInterp0ctrllane0FieldMasklsbMask) >> RegisterInterp0ctrllane0FieldMasklsbShift)
}

// SetMasklsb The least-significant bit allowed to pass by the mask (inclusive)
func (r *RegisterInterp0ctrllane0Type) SetMasklsb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterp0ctrllane0FieldMasklsbMask)|(uint32(value)<<RegisterInterp0ctrllane0FieldMasklsbShift))
}

const (
	RegisterInterp0ctrllane0FieldMaskmsbShift = 10
	RegisterInterp0ctrllane0FieldMaskmsbMask  = 0x7c00
)

// GetMaskmsb The most-significant bit allowed to pass by the mask (inclusive) Setting MSB < LSB may cause chip to turn inside-out
func (r *RegisterInterp0ctrllane0Type) GetMaskmsb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInterp0ctrllane0FieldMaskmsbMask) >> RegisterInterp0ctrllane0FieldMaskmsbShift)
}

// SetMaskmsb The most-significant bit allowed to pass by the mask (inclusive) Setting MSB < LSB may cause chip to turn inside-out
func (r *RegisterInterp0ctrllane0Type) SetMaskmsb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterp0ctrllane0FieldMaskmsbMask)|(uint32(value)<<RegisterInterp0ctrllane0FieldMaskmsbShift))
}

const (
	RegisterInterp0ctrllane0FieldSignedShift = 15
	RegisterInterp0ctrllane0FieldSignedMask  = 0x8000
)

// GetSigned If SIGNED is set, the shifted and masked accumulator value is sign-extended to 32 bits before adding to BASE0, and LANE0 PEEK/POP appear extended to 32 bits when read by processor.
func (r *RegisterInterp0ctrllane0Type) GetSigned() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInterp0ctrllane0FieldSignedMask) != 0
}

// SetSigned If SIGNED is set, the shifted and masked accumulator value is sign-extended to 32 bits before adding to BASE0, and LANE0 PEEK/POP appear extended to 32 bits when read by processor.
func (r *RegisterInterp0ctrllane0Type) SetSigned(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInterp0ctrllane0FieldSignedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInterp0ctrllane0FieldSignedMask)
	}
}

const (
	RegisterInterp0ctrllane0FieldCrossinputShift = 16
	RegisterInterp0ctrllane0FieldCrossinputMask  = 0x10000
)

// GetCrossinput If 1, feed the opposite lane's accumulator into this lane's shift + mask hardware. Takes effect even if ADD_RAW is set (the CROSS_INPUT mux is before the shift+mask bypass)
func (r *RegisterInterp0ctrllane0Type) GetCrossinput() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInterp0ctrllane0FieldCrossinputMask) != 0
}

// SetCrossinput If 1, feed the opposite lane's accumulator into this lane's shift + mask hardware. Takes effect even if ADD_RAW is set (the CROSS_INPUT mux is before the shift+mask bypass)
func (r *RegisterInterp0ctrllane0Type) SetCrossinput(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInterp0ctrllane0FieldCrossinputMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInterp0ctrllane0FieldCrossinputMask)
	}
}

const (
	RegisterInterp0ctrllane0FieldCrossresultShift = 17
	RegisterInterp0ctrllane0FieldCrossresultMask  = 0x20000
)

// GetCrossresult If 1, feed the opposite lane's result into this lane's accumulator on POP.
func (r *RegisterInterp0ctrllane0Type) GetCrossresult() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInterp0ctrllane0FieldCrossresultMask) != 0
}

// SetCrossresult If 1, feed the opposite lane's result into this lane's accumulator on POP.
func (r *RegisterInterp0ctrllane0Type) SetCrossresult(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInterp0ctrllane0FieldCrossresultMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInterp0ctrllane0FieldCrossresultMask)
	}
}

const (
	RegisterInterp0ctrllane0FieldAddrawShift = 18
	RegisterInterp0ctrllane0FieldAddrawMask  = 0x40000
)

// GetAddraw If 1, mask + shift is bypassed for LANE0 result. This does not affect FULL result.
func (r *RegisterInterp0ctrllane0Type) GetAddraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInterp0ctrllane0FieldAddrawMask) != 0
}

// SetAddraw If 1, mask + shift is bypassed for LANE0 result. This does not affect FULL result.
func (r *RegisterInterp0ctrllane0Type) SetAddraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInterp0ctrllane0FieldAddrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInterp0ctrllane0FieldAddrawMask)
	}
}

const (
	RegisterInterp0ctrllane0FieldForcemsbShift = 19
	RegisterInterp0ctrllane0FieldForcemsbMask  = 0x180000
)

// GetForcemsb ORed into bits 29:28 of the lane result presented to the processor on the bus. No effect on the internal 32-bit datapath. Handy for using a lane to generate sequence of pointers into flash or SRAM.
func (r *RegisterInterp0ctrllane0Type) GetForcemsb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInterp0ctrllane0FieldForcemsbMask) >> RegisterInterp0ctrllane0FieldForcemsbShift)
}

// SetForcemsb ORed into bits 29:28 of the lane result presented to the processor on the bus. No effect on the internal 32-bit datapath. Handy for using a lane to generate sequence of pointers into flash or SRAM.
func (r *RegisterInterp0ctrllane0Type) SetForcemsb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterp0ctrllane0FieldForcemsbMask)|(uint32(value)<<RegisterInterp0ctrllane0FieldForcemsbShift))
}

const (
	RegisterInterp0ctrllane0FieldBlendShift = 21
	RegisterInterp0ctrllane0FieldBlendMask  = 0x200000
)

// GetBlend Only present on INTERP0 on each core. If BLEND mode is enabled: - LANE1 result is a linear interpolation between BASE0 and BASE1, controlled by the 8 LSBs of lane 1 shift and mask value (a fractional number between 0 and 255/256ths) - LANE0 result does not have BASE0 added (yields only the 8 LSBs of lane 1 shift+mask value) - FULL result does not have lane 1 shift+mask value added (BASE2 + lane 0 shift+mask) LANE1 SIGNED flag controls whether the interpolation is signed or unsigned.
func (r *RegisterInterp0ctrllane0Type) GetBlend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInterp0ctrllane0FieldBlendMask) != 0
}

// SetBlend Only present on INTERP0 on each core. If BLEND mode is enabled: - LANE1 result is a linear interpolation between BASE0 and BASE1, controlled by the 8 LSBs of lane 1 shift and mask value (a fractional number between 0 and 255/256ths) - LANE0 result does not have BASE0 added (yields only the 8 LSBs of lane 1 shift+mask value) - FULL result does not have lane 1 shift+mask value added (BASE2 + lane 0 shift+mask) LANE1 SIGNED flag controls whether the interpolation is signed or unsigned.
func (r *RegisterInterp0ctrllane0Type) SetBlend(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInterp0ctrllane0FieldBlendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInterp0ctrllane0FieldBlendMask)
	}
}

const (
	RegisterInterp0ctrllane0FieldOverf0Shift = 23
	RegisterInterp0ctrllane0FieldOverf0Mask  = 0x800000
)

// GetOverf0 Indicates if any masked-off MSBs in ACCUM0 are set.
func (r *RegisterInterp0ctrllane0Type) GetOverf0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInterp0ctrllane0FieldOverf0Mask) != 0
}

const (
	RegisterInterp0ctrllane0FieldOverf1Shift = 24
	RegisterInterp0ctrllane0FieldOverf1Mask  = 0x1000000
)

// GetOverf1 Indicates if any masked-off MSBs in ACCUM1 are set.
func (r *RegisterInterp0ctrllane0Type) GetOverf1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInterp0ctrllane0FieldOverf1Mask) != 0
}

const (
	RegisterInterp0ctrllane0FieldOverfShift = 25
	RegisterInterp0ctrllane0FieldOverfMask  = 0x2000000
)

// GetOverf Set if either OVERF0 or OVERF1 is set.
func (r *RegisterInterp0ctrllane0Type) GetOverf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInterp0ctrllane0FieldOverfMask) != 0
}

// RegisterInterp0ctrllane1Type Control register for lane 1
type RegisterInterp0ctrllane1Type uint32

func (r *RegisterInterp0ctrllane1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterp0ctrllane1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterp0ctrllane1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterp0ctrllane1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterp0ctrllane1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterp0ctrllane1FieldShiftShift = 0
	RegisterInterp0ctrllane1FieldShiftMask  = 0x1f
)

// GetShift Logical right-shift applied to accumulator before masking
func (r *RegisterInterp0ctrllane1Type) GetShift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInterp0ctrllane1FieldShiftMask) >> RegisterInterp0ctrllane1FieldShiftShift)
}

// SetShift Logical right-shift applied to accumulator before masking
func (r *RegisterInterp0ctrllane1Type) SetShift(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterp0ctrllane1FieldShiftMask)|(uint32(value)<<RegisterInterp0ctrllane1FieldShiftShift))
}

const (
	RegisterInterp0ctrllane1FieldMasklsbShift = 5
	RegisterInterp0ctrllane1FieldMasklsbMask  = 0x3e0
)

// GetMasklsb The least-significant bit allowed to pass by the mask (inclusive)
func (r *RegisterInterp0ctrllane1Type) GetMasklsb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInterp0ctrllane1FieldMasklsbMask) >> RegisterInterp0ctrllane1FieldMasklsbShift)
}

// SetMasklsb The least-significant bit allowed to pass by the mask (inclusive)
func (r *RegisterInterp0ctrllane1Type) SetMasklsb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterp0ctrllane1FieldMasklsbMask)|(uint32(value)<<RegisterInterp0ctrllane1FieldMasklsbShift))
}

const (
	RegisterInterp0ctrllane1FieldMaskmsbShift = 10
	RegisterInterp0ctrllane1FieldMaskmsbMask  = 0x7c00
)

// GetMaskmsb The most-significant bit allowed to pass by the mask (inclusive) Setting MSB < LSB may cause chip to turn inside-out
func (r *RegisterInterp0ctrllane1Type) GetMaskmsb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInterp0ctrllane1FieldMaskmsbMask) >> RegisterInterp0ctrllane1FieldMaskmsbShift)
}

// SetMaskmsb The most-significant bit allowed to pass by the mask (inclusive) Setting MSB < LSB may cause chip to turn inside-out
func (r *RegisterInterp0ctrllane1Type) SetMaskmsb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterp0ctrllane1FieldMaskmsbMask)|(uint32(value)<<RegisterInterp0ctrllane1FieldMaskmsbShift))
}

const (
	RegisterInterp0ctrllane1FieldSignedShift = 15
	RegisterInterp0ctrllane1FieldSignedMask  = 0x8000
)

// GetSigned If SIGNED is set, the shifted and masked accumulator value is sign-extended to 32 bits before adding to BASE1, and LANE1 PEEK/POP appear extended to 32 bits when read by processor.
func (r *RegisterInterp0ctrllane1Type) GetSigned() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInterp0ctrllane1FieldSignedMask) != 0
}

// SetSigned If SIGNED is set, the shifted and masked accumulator value is sign-extended to 32 bits before adding to BASE1, and LANE1 PEEK/POP appear extended to 32 bits when read by processor.
func (r *RegisterInterp0ctrllane1Type) SetSigned(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInterp0ctrllane1FieldSignedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInterp0ctrllane1FieldSignedMask)
	}
}

const (
	RegisterInterp0ctrllane1FieldCrossinputShift = 16
	RegisterInterp0ctrllane1FieldCrossinputMask  = 0x10000
)

// GetCrossinput If 1, feed the opposite lane's accumulator into this lane's shift + mask hardware. Takes effect even if ADD_RAW is set (the CROSS_INPUT mux is before the shift+mask bypass)
func (r *RegisterInterp0ctrllane1Type) GetCrossinput() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInterp0ctrllane1FieldCrossinputMask) != 0
}

// SetCrossinput If 1, feed the opposite lane's accumulator into this lane's shift + mask hardware. Takes effect even if ADD_RAW is set (the CROSS_INPUT mux is before the shift+mask bypass)
func (r *RegisterInterp0ctrllane1Type) SetCrossinput(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInterp0ctrllane1FieldCrossinputMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInterp0ctrllane1FieldCrossinputMask)
	}
}

const (
	RegisterInterp0ctrllane1FieldCrossresultShift = 17
	RegisterInterp0ctrllane1FieldCrossresultMask  = 0x20000
)

// GetCrossresult If 1, feed the opposite lane's result into this lane's accumulator on POP.
func (r *RegisterInterp0ctrllane1Type) GetCrossresult() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInterp0ctrllane1FieldCrossresultMask) != 0
}

// SetCrossresult If 1, feed the opposite lane's result into this lane's accumulator on POP.
func (r *RegisterInterp0ctrllane1Type) SetCrossresult(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInterp0ctrllane1FieldCrossresultMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInterp0ctrllane1FieldCrossresultMask)
	}
}

const (
	RegisterInterp0ctrllane1FieldAddrawShift = 18
	RegisterInterp0ctrllane1FieldAddrawMask  = 0x40000
)

// GetAddraw If 1, mask + shift is bypassed for LANE1 result. This does not affect FULL result.
func (r *RegisterInterp0ctrllane1Type) GetAddraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInterp0ctrllane1FieldAddrawMask) != 0
}

// SetAddraw If 1, mask + shift is bypassed for LANE1 result. This does not affect FULL result.
func (r *RegisterInterp0ctrllane1Type) SetAddraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInterp0ctrllane1FieldAddrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInterp0ctrllane1FieldAddrawMask)
	}
}

const (
	RegisterInterp0ctrllane1FieldForcemsbShift = 19
	RegisterInterp0ctrllane1FieldForcemsbMask  = 0x180000
)

// GetForcemsb ORed into bits 29:28 of the lane result presented to the processor on the bus. No effect on the internal 32-bit datapath. Handy for using a lane to generate sequence of pointers into flash or SRAM.
func (r *RegisterInterp0ctrllane1Type) GetForcemsb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInterp0ctrllane1FieldForcemsbMask) >> RegisterInterp0ctrllane1FieldForcemsbShift)
}

// SetForcemsb ORed into bits 29:28 of the lane result presented to the processor on the bus. No effect on the internal 32-bit datapath. Handy for using a lane to generate sequence of pointers into flash or SRAM.
func (r *RegisterInterp0ctrllane1Type) SetForcemsb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterp0ctrllane1FieldForcemsbMask)|(uint32(value)<<RegisterInterp0ctrllane1FieldForcemsbShift))
}

// RegisterInterp0accum0addType Values written here are atomically added to ACCUM0 Reading yields lane 0's raw shift and mask value (BASE0 not added).
type RegisterInterp0accum0addType uint32

func (r *RegisterInterp0accum0addType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterp0accum0addType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterp0accum0addType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterp0accum0addType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterp0accum0addType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterp0accum0addFieldInterp0accum0addShift = 0
	RegisterInterp0accum0addFieldInterp0accum0addMask  = 0xffffff
)

func (r *RegisterInterp0accum0addType) GetInterp0accum0add() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInterp0accum0addFieldInterp0accum0addMask) >> RegisterInterp0accum0addFieldInterp0accum0addShift)
}

func (r *RegisterInterp0accum0addType) SetInterp0accum0add(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterp0accum0addFieldInterp0accum0addMask)|(uint32(value)<<RegisterInterp0accum0addFieldInterp0accum0addShift))
}

// RegisterInterp0accum1addType Values written here are atomically added to ACCUM1 Reading yields lane 1's raw shift and mask value (BASE1 not added).
type RegisterInterp0accum1addType uint32

func (r *RegisterInterp0accum1addType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterp0accum1addType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterp0accum1addType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterp0accum1addType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterp0accum1addType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterp0accum1addFieldInterp0accum1addShift = 0
	RegisterInterp0accum1addFieldInterp0accum1addMask  = 0xffffff
)

func (r *RegisterInterp0accum1addType) GetInterp0accum1add() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInterp0accum1addFieldInterp0accum1addMask) >> RegisterInterp0accum1addFieldInterp0accum1addShift)
}

func (r *RegisterInterp0accum1addType) SetInterp0accum1add(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterp0accum1addFieldInterp0accum1addMask)|(uint32(value)<<RegisterInterp0accum1addFieldInterp0accum1addShift))
}

// RegisterInterp0base1and0Type On write, the lower 16 bits go to BASE0, upper bits to BASE1 simultaneously. Each half is sign-extended to 32 bits if that lane's SIGNED flag is set.
type RegisterInterp0base1and0Type uint32

func (r *RegisterInterp0base1and0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterp0base1and0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterp0base1and0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterp0base1and0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterp0base1and0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterp0base1and0FieldInterp0base1and0Shift = 0
	RegisterInterp0base1and0FieldInterp0base1and0Mask  = 0xffffffff
)

func (r *RegisterInterp0base1and0Type) SetInterp0base1and0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterp0base1and0FieldInterp0base1and0Mask)|(uint32(value)<<RegisterInterp0base1and0FieldInterp0base1and0Shift))
}

// RegisterInterp1accum0Type Read/write access to accumulator 0
type RegisterInterp1accum0Type uint32

func (r *RegisterInterp1accum0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterp1accum0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterp1accum0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterp1accum0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterp1accum0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterp1accum0FieldInterp1accum0Shift = 0
	RegisterInterp1accum0FieldInterp1accum0Mask  = 0xffffffff
)

func (r *RegisterInterp1accum0Type) GetInterp1accum0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInterp1accum0FieldInterp1accum0Mask) >> RegisterInterp1accum0FieldInterp1accum0Shift)
}

func (r *RegisterInterp1accum0Type) SetInterp1accum0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterp1accum0FieldInterp1accum0Mask)|(uint32(value)<<RegisterInterp1accum0FieldInterp1accum0Shift))
}

// RegisterInterp1accum1Type Read/write access to accumulator 1
type RegisterInterp1accum1Type uint32

func (r *RegisterInterp1accum1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterp1accum1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterp1accum1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterp1accum1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterp1accum1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterp1accum1FieldInterp1accum1Shift = 0
	RegisterInterp1accum1FieldInterp1accum1Mask  = 0xffffffff
)

func (r *RegisterInterp1accum1Type) GetInterp1accum1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInterp1accum1FieldInterp1accum1Mask) >> RegisterInterp1accum1FieldInterp1accum1Shift)
}

func (r *RegisterInterp1accum1Type) SetInterp1accum1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterp1accum1FieldInterp1accum1Mask)|(uint32(value)<<RegisterInterp1accum1FieldInterp1accum1Shift))
}

// RegisterInterp1base0Type Read/write access to BASE0 register.
type RegisterInterp1base0Type uint32

func (r *RegisterInterp1base0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterp1base0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterp1base0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterp1base0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterp1base0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterp1base0FieldInterp1base0Shift = 0
	RegisterInterp1base0FieldInterp1base0Mask  = 0xffffffff
)

func (r *RegisterInterp1base0Type) GetInterp1base0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInterp1base0FieldInterp1base0Mask) >> RegisterInterp1base0FieldInterp1base0Shift)
}

func (r *RegisterInterp1base0Type) SetInterp1base0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterp1base0FieldInterp1base0Mask)|(uint32(value)<<RegisterInterp1base0FieldInterp1base0Shift))
}

// RegisterInterp1base1Type Read/write access to BASE1 register.
type RegisterInterp1base1Type uint32

func (r *RegisterInterp1base1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterp1base1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterp1base1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterp1base1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterp1base1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterp1base1FieldInterp1base1Shift = 0
	RegisterInterp1base1FieldInterp1base1Mask  = 0xffffffff
)

func (r *RegisterInterp1base1Type) GetInterp1base1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInterp1base1FieldInterp1base1Mask) >> RegisterInterp1base1FieldInterp1base1Shift)
}

func (r *RegisterInterp1base1Type) SetInterp1base1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterp1base1FieldInterp1base1Mask)|(uint32(value)<<RegisterInterp1base1FieldInterp1base1Shift))
}

// RegisterInterp1base2Type Read/write access to BASE2 register.
type RegisterInterp1base2Type uint32

func (r *RegisterInterp1base2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterp1base2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterp1base2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterp1base2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterp1base2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterp1base2FieldInterp1base2Shift = 0
	RegisterInterp1base2FieldInterp1base2Mask  = 0xffffffff
)

func (r *RegisterInterp1base2Type) GetInterp1base2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInterp1base2FieldInterp1base2Mask) >> RegisterInterp1base2FieldInterp1base2Shift)
}

func (r *RegisterInterp1base2Type) SetInterp1base2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterp1base2FieldInterp1base2Mask)|(uint32(value)<<RegisterInterp1base2FieldInterp1base2Shift))
}

// RegisterInterp1poplane0Type Read LANE0 result, and simultaneously write lane results to both accumulators (POP).
type RegisterInterp1poplane0Type uint32

func (r *RegisterInterp1poplane0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterp1poplane0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterp1poplane0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterp1poplane0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterp1poplane0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterp1poplane0FieldInterp1poplane0Shift = 0
	RegisterInterp1poplane0FieldInterp1poplane0Mask  = 0xffffffff
)

func (r *RegisterInterp1poplane0Type) GetInterp1poplane0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInterp1poplane0FieldInterp1poplane0Mask) >> RegisterInterp1poplane0FieldInterp1poplane0Shift)
}

// RegisterInterp1poplane1Type Read LANE1 result, and simultaneously write lane results to both accumulators (POP).
type RegisterInterp1poplane1Type uint32

func (r *RegisterInterp1poplane1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterp1poplane1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterp1poplane1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterp1poplane1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterp1poplane1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterp1poplane1FieldInterp1poplane1Shift = 0
	RegisterInterp1poplane1FieldInterp1poplane1Mask  = 0xffffffff
)

func (r *RegisterInterp1poplane1Type) GetInterp1poplane1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInterp1poplane1FieldInterp1poplane1Mask) >> RegisterInterp1poplane1FieldInterp1poplane1Shift)
}

// RegisterInterp1popfullType Read FULL result, and simultaneously write lane results to both accumulators (POP).
type RegisterInterp1popfullType uint32

func (r *RegisterInterp1popfullType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterp1popfullType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterp1popfullType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterp1popfullType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterp1popfullType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterp1popfullFieldInterp1popfullShift = 0
	RegisterInterp1popfullFieldInterp1popfullMask  = 0xffffffff
)

func (r *RegisterInterp1popfullType) GetInterp1popfull() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInterp1popfullFieldInterp1popfullMask) >> RegisterInterp1popfullFieldInterp1popfullShift)
}

// RegisterInterp1peeklane0Type Read LANE0 result, without altering any internal state (PEEK).
type RegisterInterp1peeklane0Type uint32

func (r *RegisterInterp1peeklane0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterp1peeklane0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterp1peeklane0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterp1peeklane0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterp1peeklane0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterp1peeklane0FieldInterp1peeklane0Shift = 0
	RegisterInterp1peeklane0FieldInterp1peeklane0Mask  = 0xffffffff
)

func (r *RegisterInterp1peeklane0Type) GetInterp1peeklane0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInterp1peeklane0FieldInterp1peeklane0Mask) >> RegisterInterp1peeklane0FieldInterp1peeklane0Shift)
}

// RegisterInterp1peeklane1Type Read LANE1 result, without altering any internal state (PEEK).
type RegisterInterp1peeklane1Type uint32

func (r *RegisterInterp1peeklane1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterp1peeklane1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterp1peeklane1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterp1peeklane1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterp1peeklane1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterp1peeklane1FieldInterp1peeklane1Shift = 0
	RegisterInterp1peeklane1FieldInterp1peeklane1Mask  = 0xffffffff
)

func (r *RegisterInterp1peeklane1Type) GetInterp1peeklane1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInterp1peeklane1FieldInterp1peeklane1Mask) >> RegisterInterp1peeklane1FieldInterp1peeklane1Shift)
}

// RegisterInterp1peekfullType Read FULL result, without altering any internal state (PEEK).
type RegisterInterp1peekfullType uint32

func (r *RegisterInterp1peekfullType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterp1peekfullType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterp1peekfullType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterp1peekfullType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterp1peekfullType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterp1peekfullFieldInterp1peekfullShift = 0
	RegisterInterp1peekfullFieldInterp1peekfullMask  = 0xffffffff
)

func (r *RegisterInterp1peekfullType) GetInterp1peekfull() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInterp1peekfullFieldInterp1peekfullMask) >> RegisterInterp1peekfullFieldInterp1peekfullShift)
}

// RegisterInterp1ctrllane0Type Control register for lane 0
type RegisterInterp1ctrllane0Type uint32

func (r *RegisterInterp1ctrllane0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterp1ctrllane0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterp1ctrllane0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterp1ctrllane0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterp1ctrllane0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterp1ctrllane0FieldShiftShift = 0
	RegisterInterp1ctrllane0FieldShiftMask  = 0x1f
)

// GetShift Logical right-shift applied to accumulator before masking
func (r *RegisterInterp1ctrllane0Type) GetShift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInterp1ctrllane0FieldShiftMask) >> RegisterInterp1ctrllane0FieldShiftShift)
}

// SetShift Logical right-shift applied to accumulator before masking
func (r *RegisterInterp1ctrllane0Type) SetShift(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterp1ctrllane0FieldShiftMask)|(uint32(value)<<RegisterInterp1ctrllane0FieldShiftShift))
}

const (
	RegisterInterp1ctrllane0FieldMasklsbShift = 5
	RegisterInterp1ctrllane0FieldMasklsbMask  = 0x3e0
)

// GetMasklsb The least-significant bit allowed to pass by the mask (inclusive)
func (r *RegisterInterp1ctrllane0Type) GetMasklsb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInterp1ctrllane0FieldMasklsbMask) >> RegisterInterp1ctrllane0FieldMasklsbShift)
}

// SetMasklsb The least-significant bit allowed to pass by the mask (inclusive)
func (r *RegisterInterp1ctrllane0Type) SetMasklsb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterp1ctrllane0FieldMasklsbMask)|(uint32(value)<<RegisterInterp1ctrllane0FieldMasklsbShift))
}

const (
	RegisterInterp1ctrllane0FieldMaskmsbShift = 10
	RegisterInterp1ctrllane0FieldMaskmsbMask  = 0x7c00
)

// GetMaskmsb The most-significant bit allowed to pass by the mask (inclusive) Setting MSB < LSB may cause chip to turn inside-out
func (r *RegisterInterp1ctrllane0Type) GetMaskmsb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInterp1ctrllane0FieldMaskmsbMask) >> RegisterInterp1ctrllane0FieldMaskmsbShift)
}

// SetMaskmsb The most-significant bit allowed to pass by the mask (inclusive) Setting MSB < LSB may cause chip to turn inside-out
func (r *RegisterInterp1ctrllane0Type) SetMaskmsb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterp1ctrllane0FieldMaskmsbMask)|(uint32(value)<<RegisterInterp1ctrllane0FieldMaskmsbShift))
}

const (
	RegisterInterp1ctrllane0FieldSignedShift = 15
	RegisterInterp1ctrllane0FieldSignedMask  = 0x8000
)

// GetSigned If SIGNED is set, the shifted and masked accumulator value is sign-extended to 32 bits before adding to BASE0, and LANE0 PEEK/POP appear extended to 32 bits when read by processor.
func (r *RegisterInterp1ctrllane0Type) GetSigned() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInterp1ctrllane0FieldSignedMask) != 0
}

// SetSigned If SIGNED is set, the shifted and masked accumulator value is sign-extended to 32 bits before adding to BASE0, and LANE0 PEEK/POP appear extended to 32 bits when read by processor.
func (r *RegisterInterp1ctrllane0Type) SetSigned(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInterp1ctrllane0FieldSignedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInterp1ctrllane0FieldSignedMask)
	}
}

const (
	RegisterInterp1ctrllane0FieldCrossinputShift = 16
	RegisterInterp1ctrllane0FieldCrossinputMask  = 0x10000
)

// GetCrossinput If 1, feed the opposite lane's accumulator into this lane's shift + mask hardware. Takes effect even if ADD_RAW is set (the CROSS_INPUT mux is before the shift+mask bypass)
func (r *RegisterInterp1ctrllane0Type) GetCrossinput() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInterp1ctrllane0FieldCrossinputMask) != 0
}

// SetCrossinput If 1, feed the opposite lane's accumulator into this lane's shift + mask hardware. Takes effect even if ADD_RAW is set (the CROSS_INPUT mux is before the shift+mask bypass)
func (r *RegisterInterp1ctrllane0Type) SetCrossinput(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInterp1ctrllane0FieldCrossinputMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInterp1ctrllane0FieldCrossinputMask)
	}
}

const (
	RegisterInterp1ctrllane0FieldCrossresultShift = 17
	RegisterInterp1ctrllane0FieldCrossresultMask  = 0x20000
)

// GetCrossresult If 1, feed the opposite lane's result into this lane's accumulator on POP.
func (r *RegisterInterp1ctrllane0Type) GetCrossresult() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInterp1ctrllane0FieldCrossresultMask) != 0
}

// SetCrossresult If 1, feed the opposite lane's result into this lane's accumulator on POP.
func (r *RegisterInterp1ctrllane0Type) SetCrossresult(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInterp1ctrllane0FieldCrossresultMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInterp1ctrllane0FieldCrossresultMask)
	}
}

const (
	RegisterInterp1ctrllane0FieldAddrawShift = 18
	RegisterInterp1ctrllane0FieldAddrawMask  = 0x40000
)

// GetAddraw If 1, mask + shift is bypassed for LANE0 result. This does not affect FULL result.
func (r *RegisterInterp1ctrllane0Type) GetAddraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInterp1ctrllane0FieldAddrawMask) != 0
}

// SetAddraw If 1, mask + shift is bypassed for LANE0 result. This does not affect FULL result.
func (r *RegisterInterp1ctrllane0Type) SetAddraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInterp1ctrllane0FieldAddrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInterp1ctrllane0FieldAddrawMask)
	}
}

const (
	RegisterInterp1ctrllane0FieldForcemsbShift = 19
	RegisterInterp1ctrllane0FieldForcemsbMask  = 0x180000
)

// GetForcemsb ORed into bits 29:28 of the lane result presented to the processor on the bus. No effect on the internal 32-bit datapath. Handy for using a lane to generate sequence of pointers into flash or SRAM.
func (r *RegisterInterp1ctrllane0Type) GetForcemsb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInterp1ctrllane0FieldForcemsbMask) >> RegisterInterp1ctrllane0FieldForcemsbShift)
}

// SetForcemsb ORed into bits 29:28 of the lane result presented to the processor on the bus. No effect on the internal 32-bit datapath. Handy for using a lane to generate sequence of pointers into flash or SRAM.
func (r *RegisterInterp1ctrllane0Type) SetForcemsb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterp1ctrllane0FieldForcemsbMask)|(uint32(value)<<RegisterInterp1ctrllane0FieldForcemsbShift))
}

const (
	RegisterInterp1ctrllane0FieldClampShift = 22
	RegisterInterp1ctrllane0FieldClampMask  = 0x400000
)

// GetClamp Only present on INTERP1 on each core. If CLAMP mode is enabled: - LANE0 result is shifted and masked ACCUM0, clamped by a lower bound of BASE0 and an upper bound of BASE1. - Signedness of these comparisons is determined by LANE0_CTRL_SIGNED
func (r *RegisterInterp1ctrllane0Type) GetClamp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInterp1ctrllane0FieldClampMask) != 0
}

// SetClamp Only present on INTERP1 on each core. If CLAMP mode is enabled: - LANE0 result is shifted and masked ACCUM0, clamped by a lower bound of BASE0 and an upper bound of BASE1. - Signedness of these comparisons is determined by LANE0_CTRL_SIGNED
func (r *RegisterInterp1ctrllane0Type) SetClamp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInterp1ctrllane0FieldClampMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInterp1ctrllane0FieldClampMask)
	}
}

const (
	RegisterInterp1ctrllane0FieldOverf0Shift = 23
	RegisterInterp1ctrllane0FieldOverf0Mask  = 0x800000
)

// GetOverf0 Indicates if any masked-off MSBs in ACCUM0 are set.
func (r *RegisterInterp1ctrllane0Type) GetOverf0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInterp1ctrllane0FieldOverf0Mask) != 0
}

const (
	RegisterInterp1ctrllane0FieldOverf1Shift = 24
	RegisterInterp1ctrllane0FieldOverf1Mask  = 0x1000000
)

// GetOverf1 Indicates if any masked-off MSBs in ACCUM1 are set.
func (r *RegisterInterp1ctrllane0Type) GetOverf1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInterp1ctrllane0FieldOverf1Mask) != 0
}

const (
	RegisterInterp1ctrllane0FieldOverfShift = 25
	RegisterInterp1ctrllane0FieldOverfMask  = 0x2000000
)

// GetOverf Set if either OVERF0 or OVERF1 is set.
func (r *RegisterInterp1ctrllane0Type) GetOverf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInterp1ctrllane0FieldOverfMask) != 0
}

// RegisterInterp1ctrllane1Type Control register for lane 1
type RegisterInterp1ctrllane1Type uint32

func (r *RegisterInterp1ctrllane1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterp1ctrllane1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterp1ctrllane1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterp1ctrllane1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterp1ctrllane1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterp1ctrllane1FieldShiftShift = 0
	RegisterInterp1ctrllane1FieldShiftMask  = 0x1f
)

// GetShift Logical right-shift applied to accumulator before masking
func (r *RegisterInterp1ctrllane1Type) GetShift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInterp1ctrllane1FieldShiftMask) >> RegisterInterp1ctrllane1FieldShiftShift)
}

// SetShift Logical right-shift applied to accumulator before masking
func (r *RegisterInterp1ctrllane1Type) SetShift(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterp1ctrllane1FieldShiftMask)|(uint32(value)<<RegisterInterp1ctrllane1FieldShiftShift))
}

const (
	RegisterInterp1ctrllane1FieldMasklsbShift = 5
	RegisterInterp1ctrllane1FieldMasklsbMask  = 0x3e0
)

// GetMasklsb The least-significant bit allowed to pass by the mask (inclusive)
func (r *RegisterInterp1ctrllane1Type) GetMasklsb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInterp1ctrllane1FieldMasklsbMask) >> RegisterInterp1ctrllane1FieldMasklsbShift)
}

// SetMasklsb The least-significant bit allowed to pass by the mask (inclusive)
func (r *RegisterInterp1ctrllane1Type) SetMasklsb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterp1ctrllane1FieldMasklsbMask)|(uint32(value)<<RegisterInterp1ctrllane1FieldMasklsbShift))
}

const (
	RegisterInterp1ctrllane1FieldMaskmsbShift = 10
	RegisterInterp1ctrllane1FieldMaskmsbMask  = 0x7c00
)

// GetMaskmsb The most-significant bit allowed to pass by the mask (inclusive) Setting MSB < LSB may cause chip to turn inside-out
func (r *RegisterInterp1ctrllane1Type) GetMaskmsb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInterp1ctrllane1FieldMaskmsbMask) >> RegisterInterp1ctrllane1FieldMaskmsbShift)
}

// SetMaskmsb The most-significant bit allowed to pass by the mask (inclusive) Setting MSB < LSB may cause chip to turn inside-out
func (r *RegisterInterp1ctrllane1Type) SetMaskmsb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterp1ctrllane1FieldMaskmsbMask)|(uint32(value)<<RegisterInterp1ctrllane1FieldMaskmsbShift))
}

const (
	RegisterInterp1ctrllane1FieldSignedShift = 15
	RegisterInterp1ctrllane1FieldSignedMask  = 0x8000
)

// GetSigned If SIGNED is set, the shifted and masked accumulator value is sign-extended to 32 bits before adding to BASE1, and LANE1 PEEK/POP appear extended to 32 bits when read by processor.
func (r *RegisterInterp1ctrllane1Type) GetSigned() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInterp1ctrllane1FieldSignedMask) != 0
}

// SetSigned If SIGNED is set, the shifted and masked accumulator value is sign-extended to 32 bits before adding to BASE1, and LANE1 PEEK/POP appear extended to 32 bits when read by processor.
func (r *RegisterInterp1ctrllane1Type) SetSigned(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInterp1ctrllane1FieldSignedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInterp1ctrllane1FieldSignedMask)
	}
}

const (
	RegisterInterp1ctrllane1FieldCrossinputShift = 16
	RegisterInterp1ctrllane1FieldCrossinputMask  = 0x10000
)

// GetCrossinput If 1, feed the opposite lane's accumulator into this lane's shift + mask hardware. Takes effect even if ADD_RAW is set (the CROSS_INPUT mux is before the shift+mask bypass)
func (r *RegisterInterp1ctrllane1Type) GetCrossinput() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInterp1ctrllane1FieldCrossinputMask) != 0
}

// SetCrossinput If 1, feed the opposite lane's accumulator into this lane's shift + mask hardware. Takes effect even if ADD_RAW is set (the CROSS_INPUT mux is before the shift+mask bypass)
func (r *RegisterInterp1ctrllane1Type) SetCrossinput(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInterp1ctrllane1FieldCrossinputMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInterp1ctrllane1FieldCrossinputMask)
	}
}

const (
	RegisterInterp1ctrllane1FieldCrossresultShift = 17
	RegisterInterp1ctrllane1FieldCrossresultMask  = 0x20000
)

// GetCrossresult If 1, feed the opposite lane's result into this lane's accumulator on POP.
func (r *RegisterInterp1ctrllane1Type) GetCrossresult() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInterp1ctrllane1FieldCrossresultMask) != 0
}

// SetCrossresult If 1, feed the opposite lane's result into this lane's accumulator on POP.
func (r *RegisterInterp1ctrllane1Type) SetCrossresult(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInterp1ctrllane1FieldCrossresultMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInterp1ctrllane1FieldCrossresultMask)
	}
}

const (
	RegisterInterp1ctrllane1FieldAddrawShift = 18
	RegisterInterp1ctrllane1FieldAddrawMask  = 0x40000
)

// GetAddraw If 1, mask + shift is bypassed for LANE1 result. This does not affect FULL result.
func (r *RegisterInterp1ctrllane1Type) GetAddraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInterp1ctrllane1FieldAddrawMask) != 0
}

// SetAddraw If 1, mask + shift is bypassed for LANE1 result. This does not affect FULL result.
func (r *RegisterInterp1ctrllane1Type) SetAddraw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInterp1ctrllane1FieldAddrawMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInterp1ctrllane1FieldAddrawMask)
	}
}

const (
	RegisterInterp1ctrllane1FieldForcemsbShift = 19
	RegisterInterp1ctrllane1FieldForcemsbMask  = 0x180000
)

// GetForcemsb ORed into bits 29:28 of the lane result presented to the processor on the bus. No effect on the internal 32-bit datapath. Handy for using a lane to generate sequence of pointers into flash or SRAM.
func (r *RegisterInterp1ctrllane1Type) GetForcemsb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInterp1ctrllane1FieldForcemsbMask) >> RegisterInterp1ctrllane1FieldForcemsbShift)
}

// SetForcemsb ORed into bits 29:28 of the lane result presented to the processor on the bus. No effect on the internal 32-bit datapath. Handy for using a lane to generate sequence of pointers into flash or SRAM.
func (r *RegisterInterp1ctrllane1Type) SetForcemsb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterp1ctrllane1FieldForcemsbMask)|(uint32(value)<<RegisterInterp1ctrllane1FieldForcemsbShift))
}

// RegisterInterp1accum0addType Values written here are atomically added to ACCUM0 Reading yields lane 0's raw shift and mask value (BASE0 not added).
type RegisterInterp1accum0addType uint32

func (r *RegisterInterp1accum0addType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterp1accum0addType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterp1accum0addType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterp1accum0addType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterp1accum0addType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterp1accum0addFieldInterp1accum0addShift = 0
	RegisterInterp1accum0addFieldInterp1accum0addMask  = 0xffffff
)

func (r *RegisterInterp1accum0addType) GetInterp1accum0add() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInterp1accum0addFieldInterp1accum0addMask) >> RegisterInterp1accum0addFieldInterp1accum0addShift)
}

func (r *RegisterInterp1accum0addType) SetInterp1accum0add(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterp1accum0addFieldInterp1accum0addMask)|(uint32(value)<<RegisterInterp1accum0addFieldInterp1accum0addShift))
}

// RegisterInterp1accum1addType Values written here are atomically added to ACCUM1 Reading yields lane 1's raw shift and mask value (BASE1 not added).
type RegisterInterp1accum1addType uint32

func (r *RegisterInterp1accum1addType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterp1accum1addType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterp1accum1addType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterp1accum1addType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterp1accum1addType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterp1accum1addFieldInterp1accum1addShift = 0
	RegisterInterp1accum1addFieldInterp1accum1addMask  = 0xffffff
)

func (r *RegisterInterp1accum1addType) GetInterp1accum1add() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInterp1accum1addFieldInterp1accum1addMask) >> RegisterInterp1accum1addFieldInterp1accum1addShift)
}

func (r *RegisterInterp1accum1addType) SetInterp1accum1add(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterp1accum1addFieldInterp1accum1addMask)|(uint32(value)<<RegisterInterp1accum1addFieldInterp1accum1addShift))
}

// RegisterInterp1base1and0Type On write, the lower 16 bits go to BASE0, upper bits to BASE1 simultaneously. Each half is sign-extended to 32 bits if that lane's SIGNED flag is set.
type RegisterInterp1base1and0Type uint32

func (r *RegisterInterp1base1and0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterp1base1and0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterp1base1and0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterp1base1and0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterp1base1and0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterp1base1and0FieldInterp1base1and0Shift = 0
	RegisterInterp1base1and0FieldInterp1base1and0Mask  = 0xffffffff
)

func (r *RegisterInterp1base1and0Type) SetInterp1base1and0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterp1base1and0FieldInterp1base1and0Mask)|(uint32(value)<<RegisterInterp1base1and0FieldInterp1base1and0Shift))
}

// RegisterSpinlock0Type Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.
type RegisterSpinlock0Type uint32

func (r *RegisterSpinlock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlock0FieldSpinlock0Shift = 0
	RegisterSpinlock0FieldSpinlock0Mask  = 0xffffffff
)

func (r *RegisterSpinlock0Type) GetSpinlock0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlock0FieldSpinlock0Mask) >> RegisterSpinlock0FieldSpinlock0Shift)
}

func (r *RegisterSpinlock0Type) SetSpinlock0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpinlock0FieldSpinlock0Mask)|(uint32(value)<<RegisterSpinlock0FieldSpinlock0Shift))
}

// RegisterSpinlock1Type Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.
type RegisterSpinlock1Type uint32

func (r *RegisterSpinlock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlock1FieldSpinlock1Shift = 0
	RegisterSpinlock1FieldSpinlock1Mask  = 0xffffffff
)

func (r *RegisterSpinlock1Type) GetSpinlock1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlock1FieldSpinlock1Mask) >> RegisterSpinlock1FieldSpinlock1Shift)
}

func (r *RegisterSpinlock1Type) SetSpinlock1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpinlock1FieldSpinlock1Mask)|(uint32(value)<<RegisterSpinlock1FieldSpinlock1Shift))
}

// RegisterSpinlock2Type Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.
type RegisterSpinlock2Type uint32

func (r *RegisterSpinlock2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlock2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlock2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlock2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlock2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlock2FieldSpinlock2Shift = 0
	RegisterSpinlock2FieldSpinlock2Mask  = 0xffffffff
)

func (r *RegisterSpinlock2Type) GetSpinlock2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlock2FieldSpinlock2Mask) >> RegisterSpinlock2FieldSpinlock2Shift)
}

func (r *RegisterSpinlock2Type) SetSpinlock2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpinlock2FieldSpinlock2Mask)|(uint32(value)<<RegisterSpinlock2FieldSpinlock2Shift))
}

// RegisterSpinlock3Type Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.
type RegisterSpinlock3Type uint32

func (r *RegisterSpinlock3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlock3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlock3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlock3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlock3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlock3FieldSpinlock3Shift = 0
	RegisterSpinlock3FieldSpinlock3Mask  = 0xffffffff
)

func (r *RegisterSpinlock3Type) GetSpinlock3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlock3FieldSpinlock3Mask) >> RegisterSpinlock3FieldSpinlock3Shift)
}

func (r *RegisterSpinlock3Type) SetSpinlock3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpinlock3FieldSpinlock3Mask)|(uint32(value)<<RegisterSpinlock3FieldSpinlock3Shift))
}

// RegisterSpinlock4Type Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.
type RegisterSpinlock4Type uint32

func (r *RegisterSpinlock4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlock4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlock4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlock4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlock4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlock4FieldSpinlock4Shift = 0
	RegisterSpinlock4FieldSpinlock4Mask  = 0xffffffff
)

func (r *RegisterSpinlock4Type) GetSpinlock4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlock4FieldSpinlock4Mask) >> RegisterSpinlock4FieldSpinlock4Shift)
}

func (r *RegisterSpinlock4Type) SetSpinlock4(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpinlock4FieldSpinlock4Mask)|(uint32(value)<<RegisterSpinlock4FieldSpinlock4Shift))
}

// RegisterSpinlock5Type Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.
type RegisterSpinlock5Type uint32

func (r *RegisterSpinlock5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlock5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlock5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlock5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlock5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlock5FieldSpinlock5Shift = 0
	RegisterSpinlock5FieldSpinlock5Mask  = 0xffffffff
)

func (r *RegisterSpinlock5Type) GetSpinlock5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlock5FieldSpinlock5Mask) >> RegisterSpinlock5FieldSpinlock5Shift)
}

func (r *RegisterSpinlock5Type) SetSpinlock5(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpinlock5FieldSpinlock5Mask)|(uint32(value)<<RegisterSpinlock5FieldSpinlock5Shift))
}

// RegisterSpinlock6Type Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.
type RegisterSpinlock6Type uint32

func (r *RegisterSpinlock6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlock6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlock6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlock6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlock6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlock6FieldSpinlock6Shift = 0
	RegisterSpinlock6FieldSpinlock6Mask  = 0xffffffff
)

func (r *RegisterSpinlock6Type) GetSpinlock6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlock6FieldSpinlock6Mask) >> RegisterSpinlock6FieldSpinlock6Shift)
}

func (r *RegisterSpinlock6Type) SetSpinlock6(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpinlock6FieldSpinlock6Mask)|(uint32(value)<<RegisterSpinlock6FieldSpinlock6Shift))
}

// RegisterSpinlock7Type Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.
type RegisterSpinlock7Type uint32

func (r *RegisterSpinlock7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlock7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlock7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlock7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlock7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlock7FieldSpinlock7Shift = 0
	RegisterSpinlock7FieldSpinlock7Mask  = 0xffffffff
)

func (r *RegisterSpinlock7Type) GetSpinlock7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlock7FieldSpinlock7Mask) >> RegisterSpinlock7FieldSpinlock7Shift)
}

func (r *RegisterSpinlock7Type) SetSpinlock7(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpinlock7FieldSpinlock7Mask)|(uint32(value)<<RegisterSpinlock7FieldSpinlock7Shift))
}

// RegisterSpinlock8Type Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.
type RegisterSpinlock8Type uint32

func (r *RegisterSpinlock8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlock8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlock8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlock8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlock8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlock8FieldSpinlock8Shift = 0
	RegisterSpinlock8FieldSpinlock8Mask  = 0xffffffff
)

func (r *RegisterSpinlock8Type) GetSpinlock8() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlock8FieldSpinlock8Mask) >> RegisterSpinlock8FieldSpinlock8Shift)
}

func (r *RegisterSpinlock8Type) SetSpinlock8(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpinlock8FieldSpinlock8Mask)|(uint32(value)<<RegisterSpinlock8FieldSpinlock8Shift))
}

// RegisterSpinlock9Type Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.
type RegisterSpinlock9Type uint32

func (r *RegisterSpinlock9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlock9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlock9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlock9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlock9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlock9FieldSpinlock9Shift = 0
	RegisterSpinlock9FieldSpinlock9Mask  = 0xffffffff
)

func (r *RegisterSpinlock9Type) GetSpinlock9() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlock9FieldSpinlock9Mask) >> RegisterSpinlock9FieldSpinlock9Shift)
}

func (r *RegisterSpinlock9Type) SetSpinlock9(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpinlock9FieldSpinlock9Mask)|(uint32(value)<<RegisterSpinlock9FieldSpinlock9Shift))
}

// RegisterSpinlock10Type Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.
type RegisterSpinlock10Type uint32

func (r *RegisterSpinlock10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlock10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlock10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlock10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlock10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlock10FieldSpinlock10Shift = 0
	RegisterSpinlock10FieldSpinlock10Mask  = 0xffffffff
)

func (r *RegisterSpinlock10Type) GetSpinlock10() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlock10FieldSpinlock10Mask) >> RegisterSpinlock10FieldSpinlock10Shift)
}

func (r *RegisterSpinlock10Type) SetSpinlock10(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpinlock10FieldSpinlock10Mask)|(uint32(value)<<RegisterSpinlock10FieldSpinlock10Shift))
}

// RegisterSpinlock11Type Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.
type RegisterSpinlock11Type uint32

func (r *RegisterSpinlock11Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlock11Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlock11Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlock11Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlock11Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlock11FieldSpinlock11Shift = 0
	RegisterSpinlock11FieldSpinlock11Mask  = 0xffffffff
)

func (r *RegisterSpinlock11Type) GetSpinlock11() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlock11FieldSpinlock11Mask) >> RegisterSpinlock11FieldSpinlock11Shift)
}

func (r *RegisterSpinlock11Type) SetSpinlock11(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpinlock11FieldSpinlock11Mask)|(uint32(value)<<RegisterSpinlock11FieldSpinlock11Shift))
}

// RegisterSpinlock12Type Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.
type RegisterSpinlock12Type uint32

func (r *RegisterSpinlock12Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlock12Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlock12Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlock12Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlock12Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlock12FieldSpinlock12Shift = 0
	RegisterSpinlock12FieldSpinlock12Mask  = 0xffffffff
)

func (r *RegisterSpinlock12Type) GetSpinlock12() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlock12FieldSpinlock12Mask) >> RegisterSpinlock12FieldSpinlock12Shift)
}

func (r *RegisterSpinlock12Type) SetSpinlock12(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpinlock12FieldSpinlock12Mask)|(uint32(value)<<RegisterSpinlock12FieldSpinlock12Shift))
}

// RegisterSpinlock13Type Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.
type RegisterSpinlock13Type uint32

func (r *RegisterSpinlock13Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlock13Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlock13Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlock13Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlock13Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlock13FieldSpinlock13Shift = 0
	RegisterSpinlock13FieldSpinlock13Mask  = 0xffffffff
)

func (r *RegisterSpinlock13Type) GetSpinlock13() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlock13FieldSpinlock13Mask) >> RegisterSpinlock13FieldSpinlock13Shift)
}

func (r *RegisterSpinlock13Type) SetSpinlock13(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpinlock13FieldSpinlock13Mask)|(uint32(value)<<RegisterSpinlock13FieldSpinlock13Shift))
}

// RegisterSpinlock14Type Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.
type RegisterSpinlock14Type uint32

func (r *RegisterSpinlock14Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlock14Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlock14Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlock14Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlock14Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlock14FieldSpinlock14Shift = 0
	RegisterSpinlock14FieldSpinlock14Mask  = 0xffffffff
)

func (r *RegisterSpinlock14Type) GetSpinlock14() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlock14FieldSpinlock14Mask) >> RegisterSpinlock14FieldSpinlock14Shift)
}

func (r *RegisterSpinlock14Type) SetSpinlock14(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpinlock14FieldSpinlock14Mask)|(uint32(value)<<RegisterSpinlock14FieldSpinlock14Shift))
}

// RegisterSpinlock15Type Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.
type RegisterSpinlock15Type uint32

func (r *RegisterSpinlock15Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlock15Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlock15Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlock15Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlock15Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlock15FieldSpinlock15Shift = 0
	RegisterSpinlock15FieldSpinlock15Mask  = 0xffffffff
)

func (r *RegisterSpinlock15Type) GetSpinlock15() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlock15FieldSpinlock15Mask) >> RegisterSpinlock15FieldSpinlock15Shift)
}

func (r *RegisterSpinlock15Type) SetSpinlock15(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpinlock15FieldSpinlock15Mask)|(uint32(value)<<RegisterSpinlock15FieldSpinlock15Shift))
}

// RegisterSpinlock16Type Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.
type RegisterSpinlock16Type uint32

func (r *RegisterSpinlock16Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlock16Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlock16Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlock16Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlock16Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlock16FieldSpinlock16Shift = 0
	RegisterSpinlock16FieldSpinlock16Mask  = 0xffffffff
)

func (r *RegisterSpinlock16Type) GetSpinlock16() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlock16FieldSpinlock16Mask) >> RegisterSpinlock16FieldSpinlock16Shift)
}

func (r *RegisterSpinlock16Type) SetSpinlock16(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpinlock16FieldSpinlock16Mask)|(uint32(value)<<RegisterSpinlock16FieldSpinlock16Shift))
}

// RegisterSpinlock17Type Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.
type RegisterSpinlock17Type uint32

func (r *RegisterSpinlock17Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlock17Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlock17Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlock17Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlock17Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlock17FieldSpinlock17Shift = 0
	RegisterSpinlock17FieldSpinlock17Mask  = 0xffffffff
)

func (r *RegisterSpinlock17Type) GetSpinlock17() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlock17FieldSpinlock17Mask) >> RegisterSpinlock17FieldSpinlock17Shift)
}

func (r *RegisterSpinlock17Type) SetSpinlock17(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpinlock17FieldSpinlock17Mask)|(uint32(value)<<RegisterSpinlock17FieldSpinlock17Shift))
}

// RegisterSpinlock18Type Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.
type RegisterSpinlock18Type uint32

func (r *RegisterSpinlock18Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlock18Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlock18Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlock18Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlock18Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlock18FieldSpinlock18Shift = 0
	RegisterSpinlock18FieldSpinlock18Mask  = 0xffffffff
)

func (r *RegisterSpinlock18Type) GetSpinlock18() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlock18FieldSpinlock18Mask) >> RegisterSpinlock18FieldSpinlock18Shift)
}

func (r *RegisterSpinlock18Type) SetSpinlock18(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpinlock18FieldSpinlock18Mask)|(uint32(value)<<RegisterSpinlock18FieldSpinlock18Shift))
}

// RegisterSpinlock19Type Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.
type RegisterSpinlock19Type uint32

func (r *RegisterSpinlock19Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlock19Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlock19Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlock19Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlock19Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlock19FieldSpinlock19Shift = 0
	RegisterSpinlock19FieldSpinlock19Mask  = 0xffffffff
)

func (r *RegisterSpinlock19Type) GetSpinlock19() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlock19FieldSpinlock19Mask) >> RegisterSpinlock19FieldSpinlock19Shift)
}

func (r *RegisterSpinlock19Type) SetSpinlock19(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpinlock19FieldSpinlock19Mask)|(uint32(value)<<RegisterSpinlock19FieldSpinlock19Shift))
}

// RegisterSpinlock20Type Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.
type RegisterSpinlock20Type uint32

func (r *RegisterSpinlock20Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlock20Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlock20Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlock20Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlock20Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlock20FieldSpinlock20Shift = 0
	RegisterSpinlock20FieldSpinlock20Mask  = 0xffffffff
)

func (r *RegisterSpinlock20Type) GetSpinlock20() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlock20FieldSpinlock20Mask) >> RegisterSpinlock20FieldSpinlock20Shift)
}

func (r *RegisterSpinlock20Type) SetSpinlock20(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpinlock20FieldSpinlock20Mask)|(uint32(value)<<RegisterSpinlock20FieldSpinlock20Shift))
}

// RegisterSpinlock21Type Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.
type RegisterSpinlock21Type uint32

func (r *RegisterSpinlock21Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlock21Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlock21Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlock21Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlock21Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlock21FieldSpinlock21Shift = 0
	RegisterSpinlock21FieldSpinlock21Mask  = 0xffffffff
)

func (r *RegisterSpinlock21Type) GetSpinlock21() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlock21FieldSpinlock21Mask) >> RegisterSpinlock21FieldSpinlock21Shift)
}

func (r *RegisterSpinlock21Type) SetSpinlock21(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpinlock21FieldSpinlock21Mask)|(uint32(value)<<RegisterSpinlock21FieldSpinlock21Shift))
}

// RegisterSpinlock22Type Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.
type RegisterSpinlock22Type uint32

func (r *RegisterSpinlock22Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlock22Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlock22Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlock22Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlock22Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlock22FieldSpinlock22Shift = 0
	RegisterSpinlock22FieldSpinlock22Mask  = 0xffffffff
)

func (r *RegisterSpinlock22Type) GetSpinlock22() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlock22FieldSpinlock22Mask) >> RegisterSpinlock22FieldSpinlock22Shift)
}

func (r *RegisterSpinlock22Type) SetSpinlock22(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpinlock22FieldSpinlock22Mask)|(uint32(value)<<RegisterSpinlock22FieldSpinlock22Shift))
}

// RegisterSpinlock23Type Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.
type RegisterSpinlock23Type uint32

func (r *RegisterSpinlock23Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlock23Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlock23Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlock23Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlock23Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlock23FieldSpinlock23Shift = 0
	RegisterSpinlock23FieldSpinlock23Mask  = 0xffffffff
)

func (r *RegisterSpinlock23Type) GetSpinlock23() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlock23FieldSpinlock23Mask) >> RegisterSpinlock23FieldSpinlock23Shift)
}

func (r *RegisterSpinlock23Type) SetSpinlock23(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpinlock23FieldSpinlock23Mask)|(uint32(value)<<RegisterSpinlock23FieldSpinlock23Shift))
}

// RegisterSpinlock24Type Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.
type RegisterSpinlock24Type uint32

func (r *RegisterSpinlock24Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlock24Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlock24Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlock24Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlock24Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlock24FieldSpinlock24Shift = 0
	RegisterSpinlock24FieldSpinlock24Mask  = 0xffffffff
)

func (r *RegisterSpinlock24Type) GetSpinlock24() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlock24FieldSpinlock24Mask) >> RegisterSpinlock24FieldSpinlock24Shift)
}

func (r *RegisterSpinlock24Type) SetSpinlock24(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpinlock24FieldSpinlock24Mask)|(uint32(value)<<RegisterSpinlock24FieldSpinlock24Shift))
}

// RegisterSpinlock25Type Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.
type RegisterSpinlock25Type uint32

func (r *RegisterSpinlock25Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlock25Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlock25Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlock25Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlock25Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlock25FieldSpinlock25Shift = 0
	RegisterSpinlock25FieldSpinlock25Mask  = 0xffffffff
)

func (r *RegisterSpinlock25Type) GetSpinlock25() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlock25FieldSpinlock25Mask) >> RegisterSpinlock25FieldSpinlock25Shift)
}

func (r *RegisterSpinlock25Type) SetSpinlock25(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpinlock25FieldSpinlock25Mask)|(uint32(value)<<RegisterSpinlock25FieldSpinlock25Shift))
}

// RegisterSpinlock26Type Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.
type RegisterSpinlock26Type uint32

func (r *RegisterSpinlock26Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlock26Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlock26Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlock26Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlock26Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlock26FieldSpinlock26Shift = 0
	RegisterSpinlock26FieldSpinlock26Mask  = 0xffffffff
)

func (r *RegisterSpinlock26Type) GetSpinlock26() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlock26FieldSpinlock26Mask) >> RegisterSpinlock26FieldSpinlock26Shift)
}

func (r *RegisterSpinlock26Type) SetSpinlock26(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpinlock26FieldSpinlock26Mask)|(uint32(value)<<RegisterSpinlock26FieldSpinlock26Shift))
}

// RegisterSpinlock27Type Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.
type RegisterSpinlock27Type uint32

func (r *RegisterSpinlock27Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlock27Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlock27Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlock27Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlock27Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlock27FieldSpinlock27Shift = 0
	RegisterSpinlock27FieldSpinlock27Mask  = 0xffffffff
)

func (r *RegisterSpinlock27Type) GetSpinlock27() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlock27FieldSpinlock27Mask) >> RegisterSpinlock27FieldSpinlock27Shift)
}

func (r *RegisterSpinlock27Type) SetSpinlock27(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpinlock27FieldSpinlock27Mask)|(uint32(value)<<RegisterSpinlock27FieldSpinlock27Shift))
}

// RegisterSpinlock28Type Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.
type RegisterSpinlock28Type uint32

func (r *RegisterSpinlock28Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlock28Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlock28Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlock28Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlock28Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlock28FieldSpinlock28Shift = 0
	RegisterSpinlock28FieldSpinlock28Mask  = 0xffffffff
)

func (r *RegisterSpinlock28Type) GetSpinlock28() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlock28FieldSpinlock28Mask) >> RegisterSpinlock28FieldSpinlock28Shift)
}

func (r *RegisterSpinlock28Type) SetSpinlock28(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpinlock28FieldSpinlock28Mask)|(uint32(value)<<RegisterSpinlock28FieldSpinlock28Shift))
}

// RegisterSpinlock29Type Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.
type RegisterSpinlock29Type uint32

func (r *RegisterSpinlock29Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlock29Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlock29Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlock29Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlock29Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlock29FieldSpinlock29Shift = 0
	RegisterSpinlock29FieldSpinlock29Mask  = 0xffffffff
)

func (r *RegisterSpinlock29Type) GetSpinlock29() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlock29FieldSpinlock29Mask) >> RegisterSpinlock29FieldSpinlock29Shift)
}

func (r *RegisterSpinlock29Type) SetSpinlock29(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpinlock29FieldSpinlock29Mask)|(uint32(value)<<RegisterSpinlock29FieldSpinlock29Shift))
}

// RegisterSpinlock30Type Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.
type RegisterSpinlock30Type uint32

func (r *RegisterSpinlock30Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlock30Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlock30Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlock30Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlock30Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlock30FieldSpinlock30Shift = 0
	RegisterSpinlock30FieldSpinlock30Mask  = 0xffffffff
)

func (r *RegisterSpinlock30Type) GetSpinlock30() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlock30FieldSpinlock30Mask) >> RegisterSpinlock30FieldSpinlock30Shift)
}

func (r *RegisterSpinlock30Type) SetSpinlock30(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpinlock30FieldSpinlock30Mask)|(uint32(value)<<RegisterSpinlock30FieldSpinlock30Shift))
}

// RegisterSpinlock31Type Reading from a spinlock address will: - Return 0 if lock is already locked - Otherwise return nonzero, and simultaneously claim the lock Writing (any value) releases the lock. If core 0 and core 1 attempt to claim the same lock simultaneously, core 0 wins. The value returned on success is 0x1 << lock number.
type RegisterSpinlock31Type uint32

func (r *RegisterSpinlock31Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpinlock31Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpinlock31Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpinlock31Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpinlock31Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpinlock31FieldSpinlock31Shift = 0
	RegisterSpinlock31FieldSpinlock31Mask  = 0xffffffff
)

func (r *RegisterSpinlock31Type) GetSpinlock31() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSpinlock31FieldSpinlock31Mask) >> RegisterSpinlock31FieldSpinlock31Shift)
}

func (r *RegisterSpinlock31Type) SetSpinlock31(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpinlock31FieldSpinlock31Mask)|(uint32(value)<<RegisterSpinlock31FieldSpinlock31Shift))
}
