//go:build rp2350 || rp2350_riscv

package sio

import (
	"unsafe"
	"volatile"
)

var (
	Sio   = (*_sio)(unsafe.Pointer(uintptr(0xd0000000)))
	SioNs = (*_sio)(unsafe.Pointer(uintptr(0xd0020000)))
)

type _sio struct {
	Cpuid            RegisterCpuidType
	Gpioin           RegisterGpioinType
	Gpiohiin         RegisterGpiohiinType
	_                [4]byte
	Gpioout          RegisterGpiooutType
	Gpiohiout        RegisterGpiohioutType
	Gpiooutset       RegisterGpiooutsetType
	Gpiohioutset     RegisterGpiohioutsetType
	Gpiooutclr       RegisterGpiooutclrType
	Gpiohioutclr     RegisterGpiohioutclrType
	Gpiooutxor       RegisterGpiooutxorType
	Gpiohioutxor     RegisterGpiohioutxorType
	Gpiooe           RegisterGpiooeType
	Gpiohioe         RegisterGpiohioeType
	Gpiooeset        RegisterGpiooesetType
	Gpiohioeset      RegisterGpiohioesetType
	Gpiooeclr        RegisterGpiooeclrType
	Gpiohioeclr      RegisterGpiohioeclrType
	Gpiooexor        RegisterGpiooexorType
	Gpiohioexor      RegisterGpiohioexorType
	Fifost           RegisterFifostType
	Fifowr           RegisterFifowrType
	Fiford           RegisterFifordType
	Spinlockst       RegisterSpinlockstType
	_                [32]byte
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
	Doorbelloutset   RegisterDoorbelloutsetType
	Doorbelloutclr   RegisterDoorbelloutclrType
	Doorbellinset    RegisterDoorbellinsetType
	Doorbellinclr    RegisterDoorbellinclrType
	Perinonsec       RegisterPerinonsecType
	_                [12]byte
	Riscvsoftirq     RegisterRiscvsoftirqType
	Mtimectrl        RegisterMtimectrlType
	_                [8]byte
	Mtime            RegisterMtimeType
	Mtimeh           RegisterMtimehType
	Mtimecmp         RegisterMtimecmpType
	Mtimecmph        RegisterMtimecmphType
	Tmdsctrl         RegisterTmdsctrlType
	Tmdswdata        RegisterTmdswdataType
	Tmdspeeksingle   RegisterTmdspeeksingleType
	Tmdspopsingle    RegisterTmdspopsingleType
	Tmdspeekdoublel0 RegisterTmdspeekdoublel0Type
	Tmdspopdoublel0  RegisterTmdspopdoublel0Type
	Tmdspeekdoublel1 RegisterTmdspeekdoublel1Type
	Tmdspopdoublel1  RegisterTmdspopdoublel1Type
	Tmdspeekdoublel2 RegisterTmdspeekdoublel2Type
	Tmdspopdoublel2  RegisterTmdspopdoublel2Type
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

// RegisterGpioinType Input value for GPIO0...31. In the Non-secure SIO, Secure-only GPIOs (as per ACCESSCTRL) appear as zero.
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
	RegisterGpioinFieldGpioinMask  = 0xffffffff
)

func (r *RegisterGpioinType) GetGpioin() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGpioinFieldGpioinMask) >> RegisterGpioinFieldGpioinShift)
}

// RegisterGpiohiinType Input value on GPIO32...47, QSPI IOs and USB pins In the Non-secure SIO, Secure-only GPIOs (as per ACCESSCTRL) appear as zero.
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
	RegisterGpiohiinFieldGpioShift = 0
	RegisterGpiohiinFieldGpioMask  = 0xffff
)

// GetGpio Input value on GPIO32...47
func (r *RegisterGpiohiinType) GetGpio() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterGpiohiinFieldGpioMask) >> RegisterGpiohiinFieldGpioShift)
}

const (
	RegisterGpiohiinFieldUsbdpShift = 24
	RegisterGpiohiinFieldUsbdpMask  = 0x1000000
)

// GetUsbdp Input value on USB D+ pin
func (r *RegisterGpiohiinType) GetUsbdp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpiohiinFieldUsbdpMask) != 0
}

const (
	RegisterGpiohiinFieldUsbdmShift = 25
	RegisterGpiohiinFieldUsbdmMask  = 0x2000000
)

// GetUsbdm Input value on USB D- pin
func (r *RegisterGpiohiinType) GetUsbdm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpiohiinFieldUsbdmMask) != 0
}

const (
	RegisterGpiohiinFieldQspisckShift = 26
	RegisterGpiohiinFieldQspisckMask  = 0x4000000
)

// GetQspisck Input value on QSPI SCK pin
func (r *RegisterGpiohiinType) GetQspisck() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpiohiinFieldQspisckMask) != 0
}

const (
	RegisterGpiohiinFieldQspicsnShift = 27
	RegisterGpiohiinFieldQspicsnMask  = 0x8000000
)

// GetQspicsn Input value on QSPI CSn pin
func (r *RegisterGpiohiinType) GetQspicsn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpiohiinFieldQspicsnMask) != 0
}

const (
	RegisterGpiohiinFieldQspisdShift = 28
	RegisterGpiohiinFieldQspisdMask  = 0xf0000000
)

// GetQspisd Input value on QSPI SD0 (MOSI), SD1 (MISO), SD2 and SD3 pins
func (r *RegisterGpiohiinType) GetQspisd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpiohiinFieldQspisdMask) >> RegisterGpiohiinFieldQspisdShift)
}

// RegisterGpiooutType GPIO0...31 output value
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
	RegisterGpiooutFieldGpiooutMask  = 0xffffffff
)

// GetGpioout Set output level (1/0 -> high/low) for GPIO0...31. Reading back gives the last value written, NOT the input value from the pins. If core 0 and core 1 both write to GPIO_OUT simultaneously (or to a SET/CLR/XOR alias), the result is as though the write from core 0 took place first, and the write from core 1 was then applied to that intermediate result. In the Non-secure SIO, Secure-only GPIOs (as per ACCESSCTRL) ignore writes, and their output status reads back as zero. This is also true for SET/CLR/XOR aliases of this register.
func (r *RegisterGpiooutType) GetGpioout() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGpiooutFieldGpiooutMask) >> RegisterGpiooutFieldGpiooutShift)
}

// SetGpioout Set output level (1/0 -> high/low) for GPIO0...31. Reading back gives the last value written, NOT the input value from the pins. If core 0 and core 1 both write to GPIO_OUT simultaneously (or to a SET/CLR/XOR alias), the result is as though the write from core 0 took place first, and the write from core 1 was then applied to that intermediate result. In the Non-secure SIO, Secure-only GPIOs (as per ACCESSCTRL) ignore writes, and their output status reads back as zero. This is also true for SET/CLR/XOR aliases of this register.
func (r *RegisterGpiooutType) SetGpioout(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiooutFieldGpiooutMask)|(uint32(value)<<RegisterGpiooutFieldGpiooutShift))
}

// RegisterGpiohioutType Output value for GPIO32...47, QSPI IOs and USB pins. Write to set output level (1/0 -> high/low). Reading back gives the last value written, NOT the input value from the pins. If core 0 and core 1 both write to GPIO_HI_OUT simultaneously (or to a SET/CLR/XOR alias), the result is as though the write from core 0 took place first, and the write from core 1 was then applied to that intermediate result. In the Non-secure SIO, Secure-only GPIOs (as per ACCESSCTRL) ignore writes, and their output status reads back as zero. This is also true for SET/CLR/XOR aliases of this register.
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
	RegisterGpiohioutFieldGpioShift = 0
	RegisterGpiohioutFieldGpioMask  = 0xffff
)

// GetGpio Output value for GPIO32...47
func (r *RegisterGpiohioutType) GetGpio() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterGpiohioutFieldGpioMask) >> RegisterGpiohioutFieldGpioShift)
}

// SetGpio Output value for GPIO32...47
func (r *RegisterGpiohioutType) SetGpio(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioutFieldGpioMask)|(uint32(value)<<RegisterGpiohioutFieldGpioShift))
}

const (
	RegisterGpiohioutFieldUsbdpShift = 24
	RegisterGpiohioutFieldUsbdpMask  = 0x1000000
)

// GetUsbdp Output value for USB D+ pin
func (r *RegisterGpiohioutType) GetUsbdp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpiohioutFieldUsbdpMask) != 0
}

// SetUsbdp Output value for USB D+ pin
func (r *RegisterGpiohioutType) SetUsbdp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiohioutFieldUsbdpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioutFieldUsbdpMask)
	}
}

const (
	RegisterGpiohioutFieldUsbdmShift = 25
	RegisterGpiohioutFieldUsbdmMask  = 0x2000000
)

// GetUsbdm Output value for USB D- pin
func (r *RegisterGpiohioutType) GetUsbdm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpiohioutFieldUsbdmMask) != 0
}

// SetUsbdm Output value for USB D- pin
func (r *RegisterGpiohioutType) SetUsbdm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiohioutFieldUsbdmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioutFieldUsbdmMask)
	}
}

const (
	RegisterGpiohioutFieldQspisckShift = 26
	RegisterGpiohioutFieldQspisckMask  = 0x4000000
)

// GetQspisck Output value for QSPI SCK pin
func (r *RegisterGpiohioutType) GetQspisck() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpiohioutFieldQspisckMask) != 0
}

// SetQspisck Output value for QSPI SCK pin
func (r *RegisterGpiohioutType) SetQspisck(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiohioutFieldQspisckMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioutFieldQspisckMask)
	}
}

const (
	RegisterGpiohioutFieldQspicsnShift = 27
	RegisterGpiohioutFieldQspicsnMask  = 0x8000000
)

// GetQspicsn Output value for QSPI CSn pin
func (r *RegisterGpiohioutType) GetQspicsn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpiohioutFieldQspicsnMask) != 0
}

// SetQspicsn Output value for QSPI CSn pin
func (r *RegisterGpiohioutType) SetQspicsn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiohioutFieldQspicsnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioutFieldQspicsnMask)
	}
}

const (
	RegisterGpiohioutFieldQspisdShift = 28
	RegisterGpiohioutFieldQspisdMask  = 0xf0000000
)

// GetQspisd Output value for QSPI SD0 (MOSI), SD1 (MISO), SD2 and SD3 pins
func (r *RegisterGpiohioutType) GetQspisd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpiohioutFieldQspisdMask) >> RegisterGpiohioutFieldQspisdShift)
}

// SetQspisd Output value for QSPI SD0 (MOSI), SD1 (MISO), SD2 and SD3 pins
func (r *RegisterGpiohioutType) SetQspisd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioutFieldQspisdMask)|(uint32(value)<<RegisterGpiohioutFieldQspisdShift))
}

// RegisterGpiooutsetType GPIO0...31 output value set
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
	RegisterGpiooutsetFieldGpiooutsetMask  = 0xffffffff
)

// SetGpiooutset Perform an atomic bit-set on GPIO_OUT, i.e. `GPIO_OUT |= wdata`
//
// SetGpiooutset sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterGpiooutsetType) SetGpiooutset(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterGpiooutsetFieldGpiooutsetShift) & RegisterGpiooutsetFieldGpiooutsetMask))
}

// RegisterGpiohioutsetType Output value set for GPIO32..47, QSPI IOs and USB pins. Perform an atomic bit-set on GPIO_HI_OUT, i.e. `GPIO_HI_OUT |= wdata`
type RegisterGpiohioutsetType uint32

func (r *RegisterGpiohioutsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpiohioutsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpiohioutsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpiohioutsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpiohioutsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpiohioutsetFieldGpioShift = 0
	RegisterGpiohioutsetFieldGpioMask  = 0xffff
)

func (r *RegisterGpiohioutsetType) SetGpio(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioutsetFieldGpioMask)|(uint32(value)<<RegisterGpiohioutsetFieldGpioShift))
}

const (
	RegisterGpiohioutsetFieldUsbdpShift = 24
	RegisterGpiohioutsetFieldUsbdpMask  = 0x1000000
)

func (r *RegisterGpiohioutsetType) SetUsbdp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiohioutsetFieldUsbdpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioutsetFieldUsbdpMask)
	}
}

const (
	RegisterGpiohioutsetFieldUsbdmShift = 25
	RegisterGpiohioutsetFieldUsbdmMask  = 0x2000000
)

func (r *RegisterGpiohioutsetType) SetUsbdm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiohioutsetFieldUsbdmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioutsetFieldUsbdmMask)
	}
}

const (
	RegisterGpiohioutsetFieldQspisckShift = 26
	RegisterGpiohioutsetFieldQspisckMask  = 0x4000000
)

func (r *RegisterGpiohioutsetType) SetQspisck(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiohioutsetFieldQspisckMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioutsetFieldQspisckMask)
	}
}

const (
	RegisterGpiohioutsetFieldQspicsnShift = 27
	RegisterGpiohioutsetFieldQspicsnMask  = 0x8000000
)

func (r *RegisterGpiohioutsetType) SetQspicsn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiohioutsetFieldQspicsnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioutsetFieldQspicsnMask)
	}
}

const (
	RegisterGpiohioutsetFieldQspisdShift = 28
	RegisterGpiohioutsetFieldQspisdMask  = 0xf0000000
)

func (r *RegisterGpiohioutsetType) SetQspisd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioutsetFieldQspisdMask)|(uint32(value)<<RegisterGpiohioutsetFieldQspisdShift))
}

// RegisterGpiooutclrType GPIO0...31 output value clear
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
	RegisterGpiooutclrFieldGpiooutclrMask  = 0xffffffff
)

// ClearGpiooutclr Perform an atomic bit-clear on GPIO_OUT, i.e. `GPIO_OUT &= ~wdata`
//
// ClearGpiooutclr clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterGpiooutclrType) ClearGpiooutclr(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterGpiooutclrFieldGpiooutclrShift) & RegisterGpiooutclrFieldGpiooutclrMask))
}

// RegisterGpiohioutclrType Output value clear for GPIO32..47, QSPI IOs and USB pins. Perform an atomic bit-clear on GPIO_HI_OUT, i.e. `GPIO_HI_OUT &= ~wdata`
type RegisterGpiohioutclrType uint32

func (r *RegisterGpiohioutclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpiohioutclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpiohioutclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpiohioutclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpiohioutclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpiohioutclrFieldGpioShift = 0
	RegisterGpiohioutclrFieldGpioMask  = 0xffff
)

func (r *RegisterGpiohioutclrType) SetGpio(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioutclrFieldGpioMask)|(uint32(value)<<RegisterGpiohioutclrFieldGpioShift))
}

const (
	RegisterGpiohioutclrFieldUsbdpShift = 24
	RegisterGpiohioutclrFieldUsbdpMask  = 0x1000000
)

func (r *RegisterGpiohioutclrType) SetUsbdp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiohioutclrFieldUsbdpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioutclrFieldUsbdpMask)
	}
}

const (
	RegisterGpiohioutclrFieldUsbdmShift = 25
	RegisterGpiohioutclrFieldUsbdmMask  = 0x2000000
)

func (r *RegisterGpiohioutclrType) SetUsbdm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiohioutclrFieldUsbdmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioutclrFieldUsbdmMask)
	}
}

const (
	RegisterGpiohioutclrFieldQspisckShift = 26
	RegisterGpiohioutclrFieldQspisckMask  = 0x4000000
)

func (r *RegisterGpiohioutclrType) SetQspisck(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiohioutclrFieldQspisckMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioutclrFieldQspisckMask)
	}
}

const (
	RegisterGpiohioutclrFieldQspicsnShift = 27
	RegisterGpiohioutclrFieldQspicsnMask  = 0x8000000
)

func (r *RegisterGpiohioutclrType) SetQspicsn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiohioutclrFieldQspicsnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioutclrFieldQspicsnMask)
	}
}

const (
	RegisterGpiohioutclrFieldQspisdShift = 28
	RegisterGpiohioutclrFieldQspisdMask  = 0xf0000000
)

func (r *RegisterGpiohioutclrType) SetQspisd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioutclrFieldQspisdMask)|(uint32(value)<<RegisterGpiohioutclrFieldQspisdShift))
}

// RegisterGpiooutxorType GPIO0...31 output value XOR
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
	RegisterGpiooutxorFieldGpiooutxorMask  = 0xffffffff
)

// ToggleGpiooutxor Perform an atomic bitwise XOR on GPIO_OUT, i.e. `GPIO_OUT ^= wdata`
//
// ToggleGpiooutxor toggles the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterGpiooutxorType) ToggleGpiooutxor(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterGpiooutxorFieldGpiooutxorShift) & RegisterGpiooutxorFieldGpiooutxorMask))
}

// RegisterGpiohioutxorType Output value XOR for GPIO32..47, QSPI IOs and USB pins. Perform an atomic bitwise XOR on GPIO_HI_OUT, i.e. `GPIO_HI_OUT ^= wdata`
type RegisterGpiohioutxorType uint32

func (r *RegisterGpiohioutxorType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpiohioutxorType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpiohioutxorType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpiohioutxorType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpiohioutxorType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpiohioutxorFieldGpioShift = 0
	RegisterGpiohioutxorFieldGpioMask  = 0xffff
)

func (r *RegisterGpiohioutxorType) SetGpio(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioutxorFieldGpioMask)|(uint32(value)<<RegisterGpiohioutxorFieldGpioShift))
}

const (
	RegisterGpiohioutxorFieldUsbdpShift = 24
	RegisterGpiohioutxorFieldUsbdpMask  = 0x1000000
)

func (r *RegisterGpiohioutxorType) SetUsbdp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiohioutxorFieldUsbdpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioutxorFieldUsbdpMask)
	}
}

const (
	RegisterGpiohioutxorFieldUsbdmShift = 25
	RegisterGpiohioutxorFieldUsbdmMask  = 0x2000000
)

func (r *RegisterGpiohioutxorType) SetUsbdm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiohioutxorFieldUsbdmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioutxorFieldUsbdmMask)
	}
}

const (
	RegisterGpiohioutxorFieldQspisckShift = 26
	RegisterGpiohioutxorFieldQspisckMask  = 0x4000000
)

func (r *RegisterGpiohioutxorType) SetQspisck(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiohioutxorFieldQspisckMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioutxorFieldQspisckMask)
	}
}

const (
	RegisterGpiohioutxorFieldQspicsnShift = 27
	RegisterGpiohioutxorFieldQspicsnMask  = 0x8000000
)

func (r *RegisterGpiohioutxorType) SetQspicsn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiohioutxorFieldQspicsnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioutxorFieldQspicsnMask)
	}
}

const (
	RegisterGpiohioutxorFieldQspisdShift = 28
	RegisterGpiohioutxorFieldQspisdMask  = 0xf0000000
)

func (r *RegisterGpiohioutxorType) SetQspisd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioutxorFieldQspisdMask)|(uint32(value)<<RegisterGpiohioutxorFieldQspisdShift))
}

// RegisterGpiooeType GPIO0...31 output enable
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
	RegisterGpiooeFieldGpiooeMask  = 0xffffffff
)

// GetGpiooe Set output enable (1/0 -> output/input) for GPIO0...31. Reading back gives the last value written. If core 0 and core 1 both write to GPIO_OE simultaneously (or to a SET/CLR/XOR alias), the result is as though the write from core 0 took place first, and the write from core 1 was then applied to that intermediate result. In the Non-secure SIO, Secure-only GPIOs (as per ACCESSCTRL) ignore writes, and their output status reads back as zero. This is also true for SET/CLR/XOR aliases of this register.
func (r *RegisterGpiooeType) GetGpiooe() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGpiooeFieldGpiooeMask) >> RegisterGpiooeFieldGpiooeShift)
}

// SetGpiooe Set output enable (1/0 -> output/input) for GPIO0...31. Reading back gives the last value written. If core 0 and core 1 both write to GPIO_OE simultaneously (or to a SET/CLR/XOR alias), the result is as though the write from core 0 took place first, and the write from core 1 was then applied to that intermediate result. In the Non-secure SIO, Secure-only GPIOs (as per ACCESSCTRL) ignore writes, and their output status reads back as zero. This is also true for SET/CLR/XOR aliases of this register.
func (r *RegisterGpiooeType) SetGpiooe(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiooeFieldGpiooeMask)|(uint32(value)<<RegisterGpiooeFieldGpiooeShift))
}

// RegisterGpiohioeType Output enable value for GPIO32...47, QSPI IOs and USB pins. Write output enable (1/0 -> output/input). Reading back gives the last value written. If core 0 and core 1 both write to GPIO_HI_OE simultaneously (or to a SET/CLR/XOR alias), the result is as though the write from core 0 took place first, and the write from core 1 was then applied to that intermediate result. In the Non-secure SIO, Secure-only GPIOs (as per ACCESSCTRL) ignore writes, and their output status reads back as zero. This is also true for SET/CLR/XOR aliases of this register.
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
	RegisterGpiohioeFieldGpioShift = 0
	RegisterGpiohioeFieldGpioMask  = 0xffff
)

// GetGpio Output enable value for GPIO32...47
func (r *RegisterGpiohioeType) GetGpio() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterGpiohioeFieldGpioMask) >> RegisterGpiohioeFieldGpioShift)
}

// SetGpio Output enable value for GPIO32...47
func (r *RegisterGpiohioeType) SetGpio(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioeFieldGpioMask)|(uint32(value)<<RegisterGpiohioeFieldGpioShift))
}

const (
	RegisterGpiohioeFieldUsbdpShift = 24
	RegisterGpiohioeFieldUsbdpMask  = 0x1000000
)

// GetUsbdp Output enable value for USB D+ pin
func (r *RegisterGpiohioeType) GetUsbdp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpiohioeFieldUsbdpMask) != 0
}

// SetUsbdp Output enable value for USB D+ pin
func (r *RegisterGpiohioeType) SetUsbdp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiohioeFieldUsbdpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioeFieldUsbdpMask)
	}
}

const (
	RegisterGpiohioeFieldUsbdmShift = 25
	RegisterGpiohioeFieldUsbdmMask  = 0x2000000
)

// GetUsbdm Output enable value for USB D- pin
func (r *RegisterGpiohioeType) GetUsbdm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpiohioeFieldUsbdmMask) != 0
}

// SetUsbdm Output enable value for USB D- pin
func (r *RegisterGpiohioeType) SetUsbdm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiohioeFieldUsbdmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioeFieldUsbdmMask)
	}
}

const (
	RegisterGpiohioeFieldQspisckShift = 26
	RegisterGpiohioeFieldQspisckMask  = 0x4000000
)

// GetQspisck Output enable value for QSPI SCK pin
func (r *RegisterGpiohioeType) GetQspisck() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpiohioeFieldQspisckMask) != 0
}

// SetQspisck Output enable value for QSPI SCK pin
func (r *RegisterGpiohioeType) SetQspisck(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiohioeFieldQspisckMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioeFieldQspisckMask)
	}
}

const (
	RegisterGpiohioeFieldQspicsnShift = 27
	RegisterGpiohioeFieldQspicsnMask  = 0x8000000
)

// GetQspicsn Output enable value for QSPI CSn pin
func (r *RegisterGpiohioeType) GetQspicsn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpiohioeFieldQspicsnMask) != 0
}

// SetQspicsn Output enable value for QSPI CSn pin
func (r *RegisterGpiohioeType) SetQspicsn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiohioeFieldQspicsnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioeFieldQspicsnMask)
	}
}

const (
	RegisterGpiohioeFieldQspisdShift = 28
	RegisterGpiohioeFieldQspisdMask  = 0xf0000000
)

// GetQspisd Output enable value for QSPI SD0 (MOSI), SD1 (MISO), SD2 and SD3 pins
func (r *RegisterGpiohioeType) GetQspisd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpiohioeFieldQspisdMask) >> RegisterGpiohioeFieldQspisdShift)
}

// SetQspisd Output enable value for QSPI SD0 (MOSI), SD1 (MISO), SD2 and SD3 pins
func (r *RegisterGpiohioeType) SetQspisd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioeFieldQspisdMask)|(uint32(value)<<RegisterGpiohioeFieldQspisdShift))
}

// RegisterGpiooesetType GPIO0...31 output enable set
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
	RegisterGpiooesetFieldGpiooesetMask  = 0xffffffff
)

// SetGpiooeset Perform an atomic bit-set on GPIO_OE, i.e. `GPIO_OE |= wdata`
//
// SetGpiooeset sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterGpiooesetType) SetGpiooeset(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterGpiooesetFieldGpiooesetShift) & RegisterGpiooesetFieldGpiooesetMask))
}

// RegisterGpiohioesetType Output enable set for GPIO32...47, QSPI IOs and USB pins. Perform an atomic bit-set on GPIO_HI_OE, i.e. `GPIO_HI_OE |= wdata`
type RegisterGpiohioesetType uint32

func (r *RegisterGpiohioesetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpiohioesetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpiohioesetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpiohioesetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpiohioesetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpiohioesetFieldGpioShift = 0
	RegisterGpiohioesetFieldGpioMask  = 0xffff
)

func (r *RegisterGpiohioesetType) SetGpio(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioesetFieldGpioMask)|(uint32(value)<<RegisterGpiohioesetFieldGpioShift))
}

const (
	RegisterGpiohioesetFieldUsbdpShift = 24
	RegisterGpiohioesetFieldUsbdpMask  = 0x1000000
)

func (r *RegisterGpiohioesetType) SetUsbdp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiohioesetFieldUsbdpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioesetFieldUsbdpMask)
	}
}

const (
	RegisterGpiohioesetFieldUsbdmShift = 25
	RegisterGpiohioesetFieldUsbdmMask  = 0x2000000
)

func (r *RegisterGpiohioesetType) SetUsbdm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiohioesetFieldUsbdmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioesetFieldUsbdmMask)
	}
}

const (
	RegisterGpiohioesetFieldQspisckShift = 26
	RegisterGpiohioesetFieldQspisckMask  = 0x4000000
)

func (r *RegisterGpiohioesetType) SetQspisck(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiohioesetFieldQspisckMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioesetFieldQspisckMask)
	}
}

const (
	RegisterGpiohioesetFieldQspicsnShift = 27
	RegisterGpiohioesetFieldQspicsnMask  = 0x8000000
)

func (r *RegisterGpiohioesetType) SetQspicsn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiohioesetFieldQspicsnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioesetFieldQspicsnMask)
	}
}

const (
	RegisterGpiohioesetFieldQspisdShift = 28
	RegisterGpiohioesetFieldQspisdMask  = 0xf0000000
)

func (r *RegisterGpiohioesetType) SetQspisd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioesetFieldQspisdMask)|(uint32(value)<<RegisterGpiohioesetFieldQspisdShift))
}

// RegisterGpiooeclrType GPIO0...31 output enable clear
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
	RegisterGpiooeclrFieldGpiooeclrMask  = 0xffffffff
)

// ClearGpiooeclr Perform an atomic bit-clear on GPIO_OE, i.e. `GPIO_OE &= ~wdata`
//
// ClearGpiooeclr clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterGpiooeclrType) ClearGpiooeclr(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterGpiooeclrFieldGpiooeclrShift) & RegisterGpiooeclrFieldGpiooeclrMask))
}

// RegisterGpiohioeclrType Output enable clear for GPIO32...47, QSPI IOs and USB pins. Perform an atomic bit-clear on GPIO_HI_OE, i.e. `GPIO_HI_OE &= ~wdata`
type RegisterGpiohioeclrType uint32

func (r *RegisterGpiohioeclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpiohioeclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpiohioeclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpiohioeclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpiohioeclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpiohioeclrFieldGpioShift = 0
	RegisterGpiohioeclrFieldGpioMask  = 0xffff
)

func (r *RegisterGpiohioeclrType) SetGpio(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioeclrFieldGpioMask)|(uint32(value)<<RegisterGpiohioeclrFieldGpioShift))
}

const (
	RegisterGpiohioeclrFieldUsbdpShift = 24
	RegisterGpiohioeclrFieldUsbdpMask  = 0x1000000
)

func (r *RegisterGpiohioeclrType) SetUsbdp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiohioeclrFieldUsbdpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioeclrFieldUsbdpMask)
	}
}

const (
	RegisterGpiohioeclrFieldUsbdmShift = 25
	RegisterGpiohioeclrFieldUsbdmMask  = 0x2000000
)

func (r *RegisterGpiohioeclrType) SetUsbdm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiohioeclrFieldUsbdmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioeclrFieldUsbdmMask)
	}
}

const (
	RegisterGpiohioeclrFieldQspisckShift = 26
	RegisterGpiohioeclrFieldQspisckMask  = 0x4000000
)

func (r *RegisterGpiohioeclrType) SetQspisck(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiohioeclrFieldQspisckMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioeclrFieldQspisckMask)
	}
}

const (
	RegisterGpiohioeclrFieldQspicsnShift = 27
	RegisterGpiohioeclrFieldQspicsnMask  = 0x8000000
)

func (r *RegisterGpiohioeclrType) SetQspicsn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiohioeclrFieldQspicsnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioeclrFieldQspicsnMask)
	}
}

const (
	RegisterGpiohioeclrFieldQspisdShift = 28
	RegisterGpiohioeclrFieldQspisdMask  = 0xf0000000
)

func (r *RegisterGpiohioeclrType) SetQspisd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioeclrFieldQspisdMask)|(uint32(value)<<RegisterGpiohioeclrFieldQspisdShift))
}

// RegisterGpiooexorType GPIO0...31 output enable XOR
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
	RegisterGpiooexorFieldGpiooexorMask  = 0xffffffff
)

// ToggleGpiooexor Perform an atomic bitwise XOR on GPIO_OE, i.e. `GPIO_OE ^= wdata`
//
// ToggleGpiooexor toggles the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterGpiooexorType) ToggleGpiooexor(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterGpiooexorFieldGpiooexorShift) & RegisterGpiooexorFieldGpiooexorMask))
}

// RegisterGpiohioexorType Output enable XOR for GPIO32...47, QSPI IOs and USB pins. Perform an atomic bitwise XOR on GPIO_HI_OE, i.e. `GPIO_HI_OE ^= wdata`
type RegisterGpiohioexorType uint32

func (r *RegisterGpiohioexorType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpiohioexorType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpiohioexorType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpiohioexorType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpiohioexorType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpiohioexorFieldGpioShift = 0
	RegisterGpiohioexorFieldGpioMask  = 0xffff
)

func (r *RegisterGpiohioexorType) SetGpio(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioexorFieldGpioMask)|(uint32(value)<<RegisterGpiohioexorFieldGpioShift))
}

const (
	RegisterGpiohioexorFieldUsbdpShift = 24
	RegisterGpiohioexorFieldUsbdpMask  = 0x1000000
)

func (r *RegisterGpiohioexorType) SetUsbdp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiohioexorFieldUsbdpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioexorFieldUsbdpMask)
	}
}

const (
	RegisterGpiohioexorFieldUsbdmShift = 25
	RegisterGpiohioexorFieldUsbdmMask  = 0x2000000
)

func (r *RegisterGpiohioexorType) SetUsbdm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiohioexorFieldUsbdmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioexorFieldUsbdmMask)
	}
}

const (
	RegisterGpiohioexorFieldQspisckShift = 26
	RegisterGpiohioexorFieldQspisckMask  = 0x4000000
)

func (r *RegisterGpiohioexorType) SetQspisck(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiohioexorFieldQspisckMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioexorFieldQspisckMask)
	}
}

const (
	RegisterGpiohioexorFieldQspicsnShift = 27
	RegisterGpiohioexorFieldQspicsnMask  = 0x8000000
)

func (r *RegisterGpiohioexorType) SetQspicsn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpiohioexorFieldQspicsnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioexorFieldQspicsnMask)
	}
}

const (
	RegisterGpiohioexorFieldQspisdShift = 28
	RegisterGpiohioexorFieldQspisdMask  = 0xf0000000
)

func (r *RegisterGpiohioexorType) SetQspisd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiohioexorFieldQspisdMask)|(uint32(value)<<RegisterGpiohioexorFieldQspisdShift))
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

// GetShift Right-rotate applied to accumulator before masking. By appropriately configuring the masks, left and right shifts can be synthesised.
func (r *RegisterInterp0ctrllane0Type) GetShift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInterp0ctrllane0FieldShiftMask) >> RegisterInterp0ctrllane0FieldShiftShift)
}

// SetShift Right-rotate applied to accumulator before masking. By appropriately configuring the masks, left and right shifts can be synthesised.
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

// GetShift Right-rotate applied to accumulator before masking. By appropriately configuring the masks, left and right shifts can be synthesised.
func (r *RegisterInterp0ctrllane1Type) GetShift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInterp0ctrllane1FieldShiftMask) >> RegisterInterp0ctrllane1FieldShiftShift)
}

// SetShift Right-rotate applied to accumulator before masking. By appropriately configuring the masks, left and right shifts can be synthesised.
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

// GetShift Right-rotate applied to accumulator before masking. By appropriately configuring the masks, left and right shifts can be synthesised.
func (r *RegisterInterp1ctrllane0Type) GetShift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInterp1ctrllane0FieldShiftMask) >> RegisterInterp1ctrllane0FieldShiftShift)
}

// SetShift Right-rotate applied to accumulator before masking. By appropriately configuring the masks, left and right shifts can be synthesised.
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

// GetShift Right-rotate applied to accumulator before masking. By appropriately configuring the masks, left and right shifts can be synthesised.
func (r *RegisterInterp1ctrllane1Type) GetShift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInterp1ctrllane1FieldShiftMask) >> RegisterInterp1ctrllane1FieldShiftShift)
}

// SetShift Right-rotate applied to accumulator before masking. By appropriately configuring the masks, left and right shifts can be synthesised.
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

// RegisterDoorbelloutsetType Trigger a doorbell interrupt on the opposite core. Write 1 to a bit to set the corresponding bit in DOORBELL_IN on the opposite core. This raises the opposite core's doorbell interrupt. Read to get the status of the doorbells currently asserted on the opposite core. This is equivalent to that core reading its own DOORBELL_IN status.
type RegisterDoorbelloutsetType uint32

func (r *RegisterDoorbelloutsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoorbelloutsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterDoorbelloutsetType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterDoorbelloutsetType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterDoorbelloutsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoorbelloutsetFieldDoorbelloutsetShift = 0
	RegisterDoorbelloutsetFieldDoorbelloutsetMask  = 0xff
)

func (r *RegisterDoorbelloutsetType) GetDoorbelloutset() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoorbelloutsetFieldDoorbelloutsetMask) >> RegisterDoorbelloutsetFieldDoorbelloutsetShift)
}

// SetDoorbelloutset sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterDoorbelloutsetType) SetDoorbelloutset(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterDoorbelloutsetFieldDoorbelloutsetShift) & RegisterDoorbelloutsetFieldDoorbelloutsetMask))
}

// RegisterDoorbelloutclrType Clear doorbells which have been posted to the opposite core. This register is intended for debugging and initialisation purposes. Writing 1 to a bit in DOORBELL_OUT_CLR clears the corresponding bit in DOORBELL_IN on the opposite core. Clearing all bits will cause that core's doorbell interrupt to deassert. Since the usual order of events is for software to send events using DOORBELL_OUT_SET, and acknowledge incoming events by writing to DOORBELL_IN_CLR, this register should be used with caution to avoid race conditions. Reading returns the status of the doorbells currently asserted on the other core, i.e. is equivalent to that core reading its own DOORBELL_IN status.
type RegisterDoorbelloutclrType uint32

func (r *RegisterDoorbelloutclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoorbelloutclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterDoorbelloutclrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterDoorbelloutclrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterDoorbelloutclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoorbelloutclrFieldDoorbelloutclrShift = 0
	RegisterDoorbelloutclrFieldDoorbelloutclrMask  = 0xff
)

func (r *RegisterDoorbelloutclrType) GetDoorbelloutclr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoorbelloutclrFieldDoorbelloutclrMask) >> RegisterDoorbelloutclrFieldDoorbelloutclrShift)
}

// ClearDoorbelloutclr clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterDoorbelloutclrType) ClearDoorbelloutclr(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterDoorbelloutclrFieldDoorbelloutclrShift) & RegisterDoorbelloutclrFieldDoorbelloutclrMask))
}

// RegisterDoorbellinsetType Write 1s to trigger doorbell interrupts on this core. Read to get status of doorbells currently asserted on this core.
type RegisterDoorbellinsetType uint32

func (r *RegisterDoorbellinsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoorbellinsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterDoorbellinsetType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterDoorbellinsetType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterDoorbellinsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoorbellinsetFieldDoorbellinsetShift = 0
	RegisterDoorbellinsetFieldDoorbellinsetMask  = 0xff
)

func (r *RegisterDoorbellinsetType) GetDoorbellinset() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoorbellinsetFieldDoorbellinsetMask) >> RegisterDoorbellinsetFieldDoorbellinsetShift)
}

// SetDoorbellinset sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterDoorbellinsetType) SetDoorbellinset(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterDoorbellinsetFieldDoorbellinsetShift) & RegisterDoorbellinsetFieldDoorbellinsetMask))
}

// RegisterDoorbellinclrType Check and acknowledge doorbells posted to this core. This core's doorbell interrupt is asserted when any bit in this register is 1. Write 1 to each bit to clear that bit. The doorbell interrupt deasserts once all bits are cleared. Read to get status of doorbells currently asserted on this core.
type RegisterDoorbellinclrType uint32

func (r *RegisterDoorbellinclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDoorbellinclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterDoorbellinclrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterDoorbellinclrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterDoorbellinclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDoorbellinclrFieldDoorbellinclrShift = 0
	RegisterDoorbellinclrFieldDoorbellinclrMask  = 0xff
)

func (r *RegisterDoorbellinclrType) GetDoorbellinclr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDoorbellinclrFieldDoorbellinclrMask) >> RegisterDoorbellinclrFieldDoorbellinclrShift)
}

// ClearDoorbellinclr clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterDoorbellinclrType) ClearDoorbellinclr(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterDoorbellinclrFieldDoorbellinclrShift) & RegisterDoorbellinclrFieldDoorbellinclrMask))
}

// RegisterPerinonsecType Detach certain core-local peripherals from Secure SIO, and attach them to Non-secure SIO, so that Non-secure software can use them. Attempting to access one of these peripherals from the Secure SIO when it is attached to the Non-secure SIO, or vice versa, will generate a bus error. This register is per-core, and is only present on the Secure SIO. Most SIO hardware is duplicated across the Secure and Non-secure SIO, so is not listed in this register.
type RegisterPerinonsecType uint32

func (r *RegisterPerinonsecType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPerinonsecType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPerinonsecType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPerinonsecType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPerinonsecType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPerinonsecFieldInterp0Shift = 0
	RegisterPerinonsecFieldInterp0Mask  = 0x1
)

// GetInterp0 If 1, detach interpolator 0 (of this core) from the Secure SIO, and attach to the Non-secure SIO.
func (r *RegisterPerinonsecType) GetInterp0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPerinonsecFieldInterp0Mask) != 0
}

// SetInterp0 If 1, detach interpolator 0 (of this core) from the Secure SIO, and attach to the Non-secure SIO.
func (r *RegisterPerinonsecType) SetInterp0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPerinonsecFieldInterp0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPerinonsecFieldInterp0Mask)
	}
}

const (
	RegisterPerinonsecFieldInterp1Shift = 1
	RegisterPerinonsecFieldInterp1Mask  = 0x2
)

// GetInterp1 If 1, detach interpolator 1 (of this core) from the Secure SIO, and attach to the Non-secure SIO.
func (r *RegisterPerinonsecType) GetInterp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPerinonsecFieldInterp1Mask) != 0
}

// SetInterp1 If 1, detach interpolator 1 (of this core) from the Secure SIO, and attach to the Non-secure SIO.
func (r *RegisterPerinonsecType) SetInterp1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPerinonsecFieldInterp1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPerinonsecFieldInterp1Mask)
	}
}

const (
	RegisterPerinonsecFieldTmdsShift = 5
	RegisterPerinonsecFieldTmdsMask  = 0x20
)

// GetTmds IF 1, detach TMDS encoder (of this core) from the Secure SIO, and attach to the Non-secure SIO.
func (r *RegisterPerinonsecType) GetTmds() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPerinonsecFieldTmdsMask) != 0
}

// SetTmds IF 1, detach TMDS encoder (of this core) from the Secure SIO, and attach to the Non-secure SIO.
func (r *RegisterPerinonsecType) SetTmds(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPerinonsecFieldTmdsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPerinonsecFieldTmdsMask)
	}
}

// RegisterRiscvsoftirqType Control the assertion of the standard software interrupt (MIP.MSIP) on the RISC-V cores. Unlike the RISC-V timer, this interrupt is not routed to a normal system-level interrupt line, so can not be used by the Arm cores. It is safe for both cores to write to this register on the same cycle. The set/clear effect is accumulated across both cores, and then applied. If a flag is both set and cleared on the same cycle, only the set takes effect.
type RegisterRiscvsoftirqType uint32

func (r *RegisterRiscvsoftirqType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRiscvsoftirqType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRiscvsoftirqType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRiscvsoftirqType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRiscvsoftirqType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRiscvsoftirqFieldCore0setShift = 0
	RegisterRiscvsoftirqFieldCore0setMask  = 0x1
)

// GetCore0set Write 1 to atomically set the core 0 software interrupt flag. Read to get the status of this flag.
func (r *RegisterRiscvsoftirqType) GetCore0set() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRiscvsoftirqFieldCore0setMask) != 0
}

// SetCore0set Write 1 to atomically set the core 0 software interrupt flag. Read to get the status of this flag.
func (r *RegisterRiscvsoftirqType) SetCore0set(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRiscvsoftirqFieldCore0setMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRiscvsoftirqFieldCore0setMask)
	}
}

const (
	RegisterRiscvsoftirqFieldCore1setShift = 1
	RegisterRiscvsoftirqFieldCore1setMask  = 0x2
)

// GetCore1set Write 1 to atomically set the core 1 software interrupt flag. Read to get the status of this flag.
func (r *RegisterRiscvsoftirqType) GetCore1set() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRiscvsoftirqFieldCore1setMask) != 0
}

// SetCore1set Write 1 to atomically set the core 1 software interrupt flag. Read to get the status of this flag.
func (r *RegisterRiscvsoftirqType) SetCore1set(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRiscvsoftirqFieldCore1setMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRiscvsoftirqFieldCore1setMask)
	}
}

const (
	RegisterRiscvsoftirqFieldCore0clrShift = 8
	RegisterRiscvsoftirqFieldCore0clrMask  = 0x100
)

// GetCore0clr Write 1 to atomically clear the core 0 software interrupt flag. Read to get the status of this flag.
func (r *RegisterRiscvsoftirqType) GetCore0clr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRiscvsoftirqFieldCore0clrMask) != 0
}

// SetCore0clr Write 1 to atomically clear the core 0 software interrupt flag. Read to get the status of this flag.
func (r *RegisterRiscvsoftirqType) SetCore0clr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRiscvsoftirqFieldCore0clrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRiscvsoftirqFieldCore0clrMask)
	}
}

const (
	RegisterRiscvsoftirqFieldCore1clrShift = 9
	RegisterRiscvsoftirqFieldCore1clrMask  = 0x200
)

// GetCore1clr Write 1 to atomically clear the core 1 software interrupt flag. Read to get the status of this flag.
func (r *RegisterRiscvsoftirqType) GetCore1clr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRiscvsoftirqFieldCore1clrMask) != 0
}

// SetCore1clr Write 1 to atomically clear the core 1 software interrupt flag. Read to get the status of this flag.
func (r *RegisterRiscvsoftirqType) SetCore1clr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRiscvsoftirqFieldCore1clrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRiscvsoftirqFieldCore1clrMask)
	}
}

// RegisterMtimectrlType Control register for the RISC-V 64-bit Machine-mode timer. This timer is only present in the Secure SIO, so is only accessible to an Arm core in Secure mode or a RISC-V core in Machine mode. Note whilst this timer follows the RISC-V privileged specification, it is equally usable by the Arm cores. The interrupts are routed to normal system-level interrupt lines as well as to the MIP.MTIP inputs on the RISC-V cores.
type RegisterMtimectrlType uint32

func (r *RegisterMtimectrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMtimectrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMtimectrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMtimectrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMtimectrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMtimectrlFieldEnShift = 0
	RegisterMtimectrlFieldEnMask  = 0x1
)

// GetEn Timer enable bit. When 0, the timer will not increment automatically.
func (r *RegisterMtimectrlType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMtimectrlFieldEnMask) != 0
}

// SetEn Timer enable bit. When 0, the timer will not increment automatically.
func (r *RegisterMtimectrlType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMtimectrlFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMtimectrlFieldEnMask)
	}
}

const (
	RegisterMtimectrlFieldFullspeedShift = 1
	RegisterMtimectrlFieldFullspeedMask  = 0x2
)

// GetFullspeed If 1, increment the timer every cycle (i.e. run directly from the system clock), rather than incrementing on the system-level timer tick input.
func (r *RegisterMtimectrlType) GetFullspeed() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMtimectrlFieldFullspeedMask) != 0
}

// SetFullspeed If 1, increment the timer every cycle (i.e. run directly from the system clock), rather than incrementing on the system-level timer tick input.
func (r *RegisterMtimectrlType) SetFullspeed(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMtimectrlFieldFullspeedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMtimectrlFieldFullspeedMask)
	}
}

const (
	RegisterMtimectrlFieldDbgpausecore0Shift = 2
	RegisterMtimectrlFieldDbgpausecore0Mask  = 0x4
)

// GetDbgpausecore0 If 1, the timer pauses when core 0 is in the debug halt state.
func (r *RegisterMtimectrlType) GetDbgpausecore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMtimectrlFieldDbgpausecore0Mask) != 0
}

// SetDbgpausecore0 If 1, the timer pauses when core 0 is in the debug halt state.
func (r *RegisterMtimectrlType) SetDbgpausecore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMtimectrlFieldDbgpausecore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMtimectrlFieldDbgpausecore0Mask)
	}
}

const (
	RegisterMtimectrlFieldDbgpausecore1Shift = 3
	RegisterMtimectrlFieldDbgpausecore1Mask  = 0x8
)

// GetDbgpausecore1 If 1, the timer pauses when core 1 is in the debug halt state.
func (r *RegisterMtimectrlType) GetDbgpausecore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMtimectrlFieldDbgpausecore1Mask) != 0
}

// SetDbgpausecore1 If 1, the timer pauses when core 1 is in the debug halt state.
func (r *RegisterMtimectrlType) SetDbgpausecore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMtimectrlFieldDbgpausecore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMtimectrlFieldDbgpausecore1Mask)
	}
}

// RegisterMtimeType Read/write access to the low half of RISC-V Machine-mode timer. This register is shared between both cores. If both cores write on the same cycle, core 1 takes precedence.
type RegisterMtimeType uint32

func (r *RegisterMtimeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMtimeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMtimeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMtimeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMtimeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMtimeFieldMtimeShift = 0
	RegisterMtimeFieldMtimeMask  = 0xffffffff
)

func (r *RegisterMtimeType) GetMtime() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMtimeFieldMtimeMask) >> RegisterMtimeFieldMtimeShift)
}

func (r *RegisterMtimeType) SetMtime(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMtimeFieldMtimeMask)|(uint32(value)<<RegisterMtimeFieldMtimeShift))
}

// RegisterMtimehType Read/write access to the high half of RISC-V Machine-mode timer. This register is shared between both cores. If both cores write on the same cycle, core 1 takes precedence.
type RegisterMtimehType uint32

func (r *RegisterMtimehType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMtimehType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMtimehType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMtimehType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMtimehType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMtimehFieldMtimehShift = 0
	RegisterMtimehFieldMtimehMask  = 0xffffffff
)

func (r *RegisterMtimehType) GetMtimeh() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMtimehFieldMtimehMask) >> RegisterMtimehFieldMtimehShift)
}

func (r *RegisterMtimehType) SetMtimeh(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMtimehFieldMtimehMask)|(uint32(value)<<RegisterMtimehFieldMtimehShift))
}

// RegisterMtimecmpType Low half of RISC-V Machine-mode timer comparator. This register is core-local, i.e., each core gets a copy of this register, with the comparison result routed to its own interrupt line. The timer interrupt is asserted whenever MTIME is greater than or equal to MTIMECMP. This comparison is unsigned, and performed on the full 64-bit values.
type RegisterMtimecmpType uint32

func (r *RegisterMtimecmpType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMtimecmpType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMtimecmpType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMtimecmpType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMtimecmpType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMtimecmpFieldMtimecmpShift = 0
	RegisterMtimecmpFieldMtimecmpMask  = 0xffffffff
)

func (r *RegisterMtimecmpType) GetMtimecmp() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMtimecmpFieldMtimecmpMask) >> RegisterMtimecmpFieldMtimecmpShift)
}

func (r *RegisterMtimecmpType) SetMtimecmp(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMtimecmpFieldMtimecmpMask)|(uint32(value)<<RegisterMtimecmpFieldMtimecmpShift))
}

// RegisterMtimecmphType High half of RISC-V Machine-mode timer comparator. This register is core-local. The timer interrupt is asserted whenever MTIME is greater than or equal to MTIMECMP. This comparison is unsigned, and performed on the full 64-bit values.
type RegisterMtimecmphType uint32

func (r *RegisterMtimecmphType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMtimecmphType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMtimecmphType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMtimecmphType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMtimecmphType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMtimecmphFieldMtimecmphShift = 0
	RegisterMtimecmphFieldMtimecmphMask  = 0xffffffff
)

func (r *RegisterMtimecmphType) GetMtimecmph() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMtimecmphFieldMtimecmphMask) >> RegisterMtimecmphFieldMtimecmphShift)
}

func (r *RegisterMtimecmphType) SetMtimecmph(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMtimecmphFieldMtimecmphMask)|(uint32(value)<<RegisterMtimecmphFieldMtimecmphShift))
}

// RegisterTmdsctrlType Control register for TMDS encoder.
type RegisterTmdsctrlType uint32

func (r *RegisterTmdsctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTmdsctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterTmdsctrlType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf9fffff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterTmdsctrlType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf9fffff)&^mask)
}

func (r *RegisterTmdsctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTmdsctrlFieldL0rotShift = 0
	RegisterTmdsctrlFieldL0rotMask  = 0xf
)

// GetL0rot Right-rotate the 16 LSBs of the colour accumulator by 0-15 bits, in order to get the MSB of the lane 0 (blue) colour data aligned with the MSB of the 8-bit encoder input. For example, for RGB565 (red most significant), blue is bits 4:0, so should be right-rotated by 13 to align with bits 7:3 of the encoder input.
func (r *RegisterTmdsctrlType) GetL0rot() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTmdsctrlFieldL0rotMask) >> RegisterTmdsctrlFieldL0rotShift)
}

// SetL0rot Right-rotate the 16 LSBs of the colour accumulator by 0-15 bits, in order to get the MSB of the lane 0 (blue) colour data aligned with the MSB of the 8-bit encoder input. For example, for RGB565 (red most significant), blue is bits 4:0, so should be right-rotated by 13 to align with bits 7:3 of the encoder input.
func (r *RegisterTmdsctrlType) SetL0rot(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf9ffff0)|(uint32(value)<<RegisterTmdsctrlFieldL0rotShift))
}

const (
	RegisterTmdsctrlFieldL1rotShift = 4
	RegisterTmdsctrlFieldL1rotMask  = 0xf0
)

// GetL1rot Right-rotate the 16 LSBs of the colour accumulator by 0-15 bits, in order to get the MSB of the lane 1 (green) colour data aligned with the MSB of the 8-bit encoder input. For example, for RGB565, green is bits 10:5, so should be right-rotated by 3 bits to align with bits 7:2 of the encoder input.
func (r *RegisterTmdsctrlType) GetL1rot() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTmdsctrlFieldL1rotMask) >> RegisterTmdsctrlFieldL1rotShift)
}

// SetL1rot Right-rotate the 16 LSBs of the colour accumulator by 0-15 bits, in order to get the MSB of the lane 1 (green) colour data aligned with the MSB of the 8-bit encoder input. For example, for RGB565, green is bits 10:5, so should be right-rotated by 3 bits to align with bits 7:2 of the encoder input.
func (r *RegisterTmdsctrlType) SetL1rot(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf9fff0f)|(uint32(value)<<RegisterTmdsctrlFieldL1rotShift))
}

const (
	RegisterTmdsctrlFieldL2rotShift = 8
	RegisterTmdsctrlFieldL2rotMask  = 0xf00
)

// GetL2rot Right-rotate the 16 LSBs of the colour accumulator by 0-15 bits, in order to get the MSB of the lane 2 (red) colour data aligned with the MSB of the 8-bit encoder input. For example, for RGB565 (red most significant), red is bits 15:11, so should be right-rotated by 8 bits to align with bits 7:3 of the encoder input.
func (r *RegisterTmdsctrlType) GetL2rot() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTmdsctrlFieldL2rotMask) >> RegisterTmdsctrlFieldL2rotShift)
}

// SetL2rot Right-rotate the 16 LSBs of the colour accumulator by 0-15 bits, in order to get the MSB of the lane 2 (red) colour data aligned with the MSB of the 8-bit encoder input. For example, for RGB565 (red most significant), red is bits 15:11, so should be right-rotated by 8 bits to align with bits 7:3 of the encoder input.
func (r *RegisterTmdsctrlType) SetL2rot(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf9ff0ff)|(uint32(value)<<RegisterTmdsctrlFieldL2rotShift))
}

const (
	RegisterTmdsctrlFieldL0nbitsShift = 12
	RegisterTmdsctrlFieldL0nbitsMask  = 0x7000
)

// GetL0nbits Number of valid colour MSBs for lane 0 (1-8 bits, encoded as 0 through 7). Remaining LSBs are masked to 0 after the rotate.
func (r *RegisterTmdsctrlType) GetL0nbits() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTmdsctrlFieldL0nbitsMask) >> RegisterTmdsctrlFieldL0nbitsShift)
}

// SetL0nbits Number of valid colour MSBs for lane 0 (1-8 bits, encoded as 0 through 7). Remaining LSBs are masked to 0 after the rotate.
func (r *RegisterTmdsctrlType) SetL0nbits(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf9f8fff)|(uint32(value)<<RegisterTmdsctrlFieldL0nbitsShift))
}

const (
	RegisterTmdsctrlFieldL1nbitsShift = 15
	RegisterTmdsctrlFieldL1nbitsMask  = 0x38000
)

// GetL1nbits Number of valid colour MSBs for lane 1 (1-8 bits, encoded as 0 through 7). Remaining LSBs are masked to 0 after the rotate.
func (r *RegisterTmdsctrlType) GetL1nbits() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTmdsctrlFieldL1nbitsMask) >> RegisterTmdsctrlFieldL1nbitsShift)
}

// SetL1nbits Number of valid colour MSBs for lane 1 (1-8 bits, encoded as 0 through 7). Remaining LSBs are masked to 0 after the rotate.
func (r *RegisterTmdsctrlType) SetL1nbits(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf9c7fff)|(uint32(value)<<RegisterTmdsctrlFieldL1nbitsShift))
}

const (
	RegisterTmdsctrlFieldL2nbitsShift = 18
	RegisterTmdsctrlFieldL2nbitsMask  = 0x1c0000
)

// GetL2nbits Number of valid colour MSBs for lane 2 (1-8 bits, encoded as 0 through 7). Remaining LSBs are masked to 0 after the rotate.
func (r *RegisterTmdsctrlType) GetL2nbits() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTmdsctrlFieldL2nbitsMask) >> RegisterTmdsctrlFieldL2nbitsShift)
}

// SetL2nbits Number of valid colour MSBs for lane 2 (1-8 bits, encoded as 0 through 7). Remaining LSBs are masked to 0 after the rotate.
func (r *RegisterTmdsctrlType) SetL2nbits(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf83ffff)|(uint32(value)<<RegisterTmdsctrlFieldL2nbitsShift))
}

const (
	RegisterTmdsctrlFieldInterleaveShift = 23
	RegisterTmdsctrlFieldInterleaveMask  = 0x800000
)

// GetInterleave Enable lane interleaving for reads of PEEK_SINGLE/POP_SINGLE. When interleaving is disabled, each of the 3 symbols appears as a contiguous 10-bit field, with lane 0 being the least-significant and starting at bit 0 of the register. When interleaving is enabled, the symbols are packed into 5 chunks of 3 lanes times 2 bits (30 bits total). Each chunk contains two bits of a TMDS symbol per lane, with lane 0 being the least significant.
func (r *RegisterTmdsctrlType) GetInterleave() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTmdsctrlFieldInterleaveMask) != 0
}

// SetInterleave Enable lane interleaving for reads of PEEK_SINGLE/POP_SINGLE. When interleaving is disabled, each of the 3 symbols appears as a contiguous 10-bit field, with lane 0 being the least-significant and starting at bit 0 of the register. When interleaving is enabled, the symbols are packed into 5 chunks of 3 lanes times 2 bits (30 bits total). Each chunk contains two bits of a TMDS symbol per lane, with lane 0 being the least significant.
func (r *RegisterTmdsctrlType) SetInterleave(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1fffff)|RegisterTmdsctrlFieldInterleaveMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1fffff)&^RegisterTmdsctrlFieldInterleaveMask)
	}
}

type RegisterTmdsctrlFieldPix_shiftEnumType uint8

const (
	// RegisterTmdsctrlFieldPixshiftEnum0 Do not shift the colour data register.
	RegisterTmdsctrlFieldPixshiftEnum0 RegisterTmdsctrlFieldPix_shiftEnumType = 0x0

	// RegisterTmdsctrlFieldPixshiftEnum1 Shift the colour data register by 1 bit
	RegisterTmdsctrlFieldPixshiftEnum1 RegisterTmdsctrlFieldPix_shiftEnumType = 0x1

	// RegisterTmdsctrlFieldPixshiftEnum2 Shift the colour data register by 2 bits
	RegisterTmdsctrlFieldPixshiftEnum2 RegisterTmdsctrlFieldPix_shiftEnumType = 0x2

	// RegisterTmdsctrlFieldPixshiftEnum4 Shift the colour data register by 4 bits
	RegisterTmdsctrlFieldPixshiftEnum4 RegisterTmdsctrlFieldPix_shiftEnumType = 0x3

	// RegisterTmdsctrlFieldPixshiftEnum8 Shift the colour data register by 8 bits
	RegisterTmdsctrlFieldPixshiftEnum8 RegisterTmdsctrlFieldPix_shiftEnumType = 0x4

	// RegisterTmdsctrlFieldPixshiftEnum16 Shift the colour data register by 16 bits
	RegisterTmdsctrlFieldPixshiftEnum16 RegisterTmdsctrlFieldPix_shiftEnumType = 0x5

	RegisterTmdsctrlFieldPixshiftShift = 24
	RegisterTmdsctrlFieldPixshiftMask  = 0x7000000
)

// GetPixshift Shift applied to the colour data register with each read of a POP alias register. Reading from the POP_SINGLE register, or reading from the POP_DOUBLE register with PIX2_NOSHIFT set (for pixel doubling), shifts by the indicated amount. Reading from a POP_DOUBLE register when PIX2_NOSHIFT is clear will shift by double the indicated amount. (Shift by 32 means no shift.)
func (r *RegisterTmdsctrlType) GetPixshift() RegisterTmdsctrlFieldPix_shiftEnumType {
	return RegisterTmdsctrlFieldPix_shiftEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterTmdsctrlFieldPixshiftMask) >> RegisterTmdsctrlFieldPixshiftShift)
}

// SetPixshift Shift applied to the colour data register with each read of a POP alias register. Reading from the POP_SINGLE register, or reading from the POP_DOUBLE register with PIX2_NOSHIFT set (for pixel doubling), shifts by the indicated amount. Reading from a POP_DOUBLE register when PIX2_NOSHIFT is clear will shift by double the indicated amount. (Shift by 32 means no shift.)
func (r *RegisterTmdsctrlType) SetPixshift(value RegisterTmdsctrlFieldPix_shiftEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x89fffff)|(uint32(value)<<RegisterTmdsctrlFieldPixshiftShift))
}

const (
	RegisterTmdsctrlFieldPix2noshiftShift = 27
	RegisterTmdsctrlFieldPix2noshiftMask  = 0x8000000
)

// GetPix2noshift When encoding two pixels's worth of symbols in one cycle (a read of a PEEK/POP_DOUBLE register), the second encoder sees a shifted version of the colour data register. This control disables that shift, so that both encoder layers see the same pixel data. This is used for pixel doubling.
func (r *RegisterTmdsctrlType) GetPix2noshift() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTmdsctrlFieldPix2noshiftMask) != 0
}

// SetPix2noshift When encoding two pixels's worth of symbols in one cycle (a read of a PEEK/POP_DOUBLE register), the second encoder sees a shifted version of the colour data register. This control disables that shift, so that both encoder layers see the same pixel data. This is used for pixel doubling.
func (r *RegisterTmdsctrlType) SetPix2noshift(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x79fffff)|RegisterTmdsctrlFieldPix2noshiftMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x79fffff)&^RegisterTmdsctrlFieldPix2noshiftMask)
	}
}

const (
	RegisterTmdsctrlFieldClearbalanceShift = 28
	RegisterTmdsctrlFieldClearbalanceMask  = 0x10000000
)

// GetClearbalance Clear the running DC balance state of the TMDS encoders. This bit should be written once at the beginning of each scanline.
func (r *RegisterTmdsctrlType) GetClearbalance() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTmdsctrlFieldClearbalanceMask) != 0
}

// SetClearbalance Clear the running DC balance state of the TMDS encoders. This bit should be written once at the beginning of each scanline.
//
// SetClearbalance sets the field, leaving the other action fields of the register as they are.
func (r *RegisterTmdsctrlType) SetClearbalance() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf9fffff)|RegisterTmdsctrlFieldClearbalanceMask)
}

// RegisterTmdswdataType Write-only access to the TMDS colour data register.
type RegisterTmdswdataType uint32

func (r *RegisterTmdswdataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTmdswdataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTmdswdataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTmdswdataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTmdswdataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTmdswdataFieldTmdswdataShift = 0
	RegisterTmdswdataFieldTmdswdataMask  = 0xffffffff
)

func (r *RegisterTmdswdataType) SetTmdswdata(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTmdswdataFieldTmdswdataMask)|(uint32(value)<<RegisterTmdswdataFieldTmdswdataShift))
}

// RegisterTmdspeeksingleType Get the encoding of one pixel's worth of colour data, packed into a 32-bit value (3x10-bit symbols). The PEEK alias does not shift the colour register when read, but still advances the running DC balance state of each encoder. This is useful for pixel doubling.
type RegisterTmdspeeksingleType uint32

func (r *RegisterTmdspeeksingleType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTmdspeeksingleType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTmdspeeksingleType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTmdspeeksingleType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTmdspeeksingleType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTmdspeeksingleFieldTmdspeeksingleShift = 0
	RegisterTmdspeeksingleFieldTmdspeeksingleMask  = 0xffffffff
)

func (r *RegisterTmdspeeksingleType) GetTmdspeeksingle() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTmdspeeksingleFieldTmdspeeksingleMask) >> RegisterTmdspeeksingleFieldTmdspeeksingleShift)
}

// RegisterTmdspopsingleType Get the encoding of one pixel's worth of colour data, packed into a 32-bit value. The packing is 5 chunks of 3 lanes times 2 bits (30 bits total). Each chunk contains two bits of a TMDS symbol per lane. This format is intended for shifting out with the HSTX peripheral on RP2350. The POP alias shifts the colour register when read, as well as advancing the running DC balance state of each encoder.
type RegisterTmdspopsingleType uint32

func (r *RegisterTmdspopsingleType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTmdspopsingleType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTmdspopsingleType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTmdspopsingleType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTmdspopsingleType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTmdspopsingleFieldTmdspopsingleShift = 0
	RegisterTmdspopsingleFieldTmdspopsingleMask  = 0xffffffff
)

func (r *RegisterTmdspopsingleType) GetTmdspopsingle() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTmdspopsingleFieldTmdspopsingleMask) >> RegisterTmdspopsingleFieldTmdspopsingleShift)
}

// RegisterTmdspeekdoublel0Type Get lane 0 of the encoding of two pixels' worth of colour data. Two 10-bit TMDS symbols are packed at the bottom of a 32-bit word. The PEEK alias does not shift the colour register when read, but still advances the lane 0 DC balance state. This is useful if all 3 lanes' worth of encode are to be read at once, rather than processing the entire scanline for one lane before moving to the next lane.
type RegisterTmdspeekdoublel0Type uint32

func (r *RegisterTmdspeekdoublel0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTmdspeekdoublel0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTmdspeekdoublel0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTmdspeekdoublel0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTmdspeekdoublel0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTmdspeekdoublel0FieldTmdspeekdoublel0Shift = 0
	RegisterTmdspeekdoublel0FieldTmdspeekdoublel0Mask  = 0xffffffff
)

func (r *RegisterTmdspeekdoublel0Type) GetTmdspeekdoublel0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTmdspeekdoublel0FieldTmdspeekdoublel0Mask) >> RegisterTmdspeekdoublel0FieldTmdspeekdoublel0Shift)
}

// RegisterTmdspopdoublel0Type Get lane 0 of the encoding of two pixels' worth of colour data. Two 10-bit TMDS symbols are packed at the bottom of a 32-bit word. The POP alias shifts the colour register when read, according to the values of PIX_SHIFT and PIX2_NOSHIFT.
type RegisterTmdspopdoublel0Type uint32

func (r *RegisterTmdspopdoublel0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTmdspopdoublel0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTmdspopdoublel0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTmdspopdoublel0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTmdspopdoublel0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTmdspopdoublel0FieldTmdspopdoublel0Shift = 0
	RegisterTmdspopdoublel0FieldTmdspopdoublel0Mask  = 0xffffffff
)

func (r *RegisterTmdspopdoublel0Type) GetTmdspopdoublel0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTmdspopdoublel0FieldTmdspopdoublel0Mask) >> RegisterTmdspopdoublel0FieldTmdspopdoublel0Shift)
}

// RegisterTmdspeekdoublel1Type Get lane 1 of the encoding of two pixels' worth of colour data. Two 10-bit TMDS symbols are packed at the bottom of a 32-bit word. The PEEK alias does not shift the colour register when read, but still advances the lane 1 DC balance state. This is useful if all 3 lanes' worth of encode are to be read at once, rather than processing the entire scanline for one lane before moving to the next lane.
type RegisterTmdspeekdoublel1Type uint32

func (r *RegisterTmdspeekdoublel1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTmdspeekdoublel1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTmdspeekdoublel1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTmdspeekdoublel1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTmdspeekdoublel1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTmdspeekdoublel1FieldTmdspeekdoublel1Shift = 0
	RegisterTmdspeekdoublel1FieldTmdspeekdoublel1Mask  = 0xffffffff
)

func (r *RegisterTmdspeekdoublel1Type) GetTmdspeekdoublel1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTmdspeekdoublel1FieldTmdspeekdoublel1Mask) >> RegisterTmdspeekdoublel1FieldTmdspeekdoublel1Shift)
}

// RegisterTmdspopdoublel1Type Get lane 1 of the encoding of two pixels' worth of colour data. Two 10-bit TMDS symbols are packed at the bottom of a 32-bit word. The POP alias shifts the colour register when read, according to the values of PIX_SHIFT and PIX2_NOSHIFT.
type RegisterTmdspopdoublel1Type uint32

func (r *RegisterTmdspopdoublel1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTmdspopdoublel1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTmdspopdoublel1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTmdspopdoublel1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTmdspopdoublel1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTmdspopdoublel1FieldTmdspopdoublel1Shift = 0
	RegisterTmdspopdoublel1FieldTmdspopdoublel1Mask  = 0xffffffff
)

func (r *RegisterTmdspopdoublel1Type) GetTmdspopdoublel1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTmdspopdoublel1FieldTmdspopdoublel1Mask) >> RegisterTmdspopdoublel1FieldTmdspopdoublel1Shift)
}

// RegisterTmdspeekdoublel2Type Get lane 2 of the encoding of two pixels' worth of colour data. Two 10-bit TMDS symbols are packed at the bottom of a 32-bit word. The PEEK alias does not shift the colour register when read, but still advances the lane 2 DC balance state. This is useful if all 3 lanes' worth of encode are to be read at once, rather than processing the entire scanline for one lane before moving to the next lane.
type RegisterTmdspeekdoublel2Type uint32

func (r *RegisterTmdspeekdoublel2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTmdspeekdoublel2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTmdspeekdoublel2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTmdspeekdoublel2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTmdspeekdoublel2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTmdspeekdoublel2FieldTmdspeekdoublel2Shift = 0
	RegisterTmdspeekdoublel2FieldTmdspeekdoublel2Mask  = 0xffffffff
)

func (r *RegisterTmdspeekdoublel2Type) GetTmdspeekdoublel2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTmdspeekdoublel2FieldTmdspeekdoublel2Mask) >> RegisterTmdspeekdoublel2FieldTmdspeekdoublel2Shift)
}

// RegisterTmdspopdoublel2Type Get lane 2 of the encoding of two pixels' worth of colour data. Two 10-bit TMDS symbols are packed at the bottom of a 32-bit word. The POP alias shifts the colour register when read, according to the values of PIX_SHIFT and PIX2_NOSHIFT.
type RegisterTmdspopdoublel2Type uint32

func (r *RegisterTmdspopdoublel2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTmdspopdoublel2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTmdspopdoublel2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTmdspopdoublel2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTmdspopdoublel2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTmdspopdoublel2FieldTmdspopdoublel2Shift = 0
	RegisterTmdspopdoublel2FieldTmdspopdoublel2Mask  = 0xffffffff
)

func (r *RegisterTmdspopdoublel2Type) GetTmdspopdoublel2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTmdspopdoublel2FieldTmdspopdoublel2Mask) >> RegisterTmdspopdoublel2FieldTmdspopdoublel2Shift)
}
