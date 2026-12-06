//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && rp2040

package ppb

import (
	"unsafe"
	"volatile"
)

var (
	Ppb = (*_ppb)(unsafe.Pointer(uintptr(0xe0000000)))
)

type _ppb struct {
	_         [57360]byte
	Systcsr   RegisterSystcsrType
	Systrvr   RegisterSystrvrType
	Systcvr   RegisterSystcvrType
	Systcalib RegisterSystcalibType
	_         [224]byte
	Nviciser  RegisterNviciserType
	_         [124]byte
	Nvicicer  RegisterNvicicerType
	_         [124]byte
	Nvicispr  RegisterNvicisprType
	_         [124]byte
	Nvicicpr  RegisterNvicicprType
	_         [380]byte
	Nvicipr0  RegisterNvicipr0Type
	Nvicipr1  RegisterNvicipr1Type
	Nvicipr2  RegisterNvicipr2Type
	Nvicipr3  RegisterNvicipr3Type
	Nvicipr4  RegisterNvicipr4Type
	Nvicipr5  RegisterNvicipr5Type
	Nvicipr6  RegisterNvicipr6Type
	Nvicipr7  RegisterNvicipr7Type
	_         [2272]byte
	Cpuid     RegisterCpuidType
	Icsr      RegisterIcsrType
	Vtor      RegisterVtorType
	Aircr     RegisterAircrType
	Scr       RegisterScrType
	Ccr       RegisterCcrType
	_         [4]byte
	Shpr2     RegisterShpr2Type
	Shpr3     RegisterShpr3Type
	Shcsr     RegisterShcsrType
	_         [104]byte
	Mputype   RegisterMputypeType
	Mpuctrl   RegisterMpuctrlType
	Mpurnr    RegisterMpurnrType
	Mpurbar   RegisterMpurbarType
	Mpurasr   RegisterMpurasrType
}

// RegisterSystcsrType Use the SysTick Control and Status Register to enable the SysTick features.
type RegisterSystcsrType uint32

func (r *RegisterSystcsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSystcsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSystcsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSystcsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSystcsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSystcsrFieldEnableShift = 0
	RegisterSystcsrFieldEnableMask  = 0x1
)

// GetEnable Enable SysTick counter: 0 = Counter disabled. 1 = Counter enabled.
func (r *RegisterSystcsrType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSystcsrFieldEnableMask) != 0
}

// SetEnable Enable SysTick counter: 0 = Counter disabled. 1 = Counter enabled.
func (r *RegisterSystcsrType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSystcsrFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSystcsrFieldEnableMask)
	}
}

const (
	RegisterSystcsrFieldTickintShift = 1
	RegisterSystcsrFieldTickintMask  = 0x2
)

// GetTickint Enables SysTick exception request: 0 = Counting down to zero does not assert the SysTick exception request. 1 = Counting down to zero to asserts the SysTick exception request.
func (r *RegisterSystcsrType) GetTickint() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSystcsrFieldTickintMask) != 0
}

// SetTickint Enables SysTick exception request: 0 = Counting down to zero does not assert the SysTick exception request. 1 = Counting down to zero to asserts the SysTick exception request.
func (r *RegisterSystcsrType) SetTickint(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSystcsrFieldTickintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSystcsrFieldTickintMask)
	}
}

const (
	RegisterSystcsrFieldClksourceShift = 2
	RegisterSystcsrFieldClksourceMask  = 0x4
)

// GetClksource SysTick clock source. Always reads as one if SYST_CALIB reports NOREF. Selects the SysTick timer clock source: 0 = External reference clock. 1 = Processor clock.
func (r *RegisterSystcsrType) GetClksource() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSystcsrFieldClksourceMask) != 0
}

// SetClksource SysTick clock source. Always reads as one if SYST_CALIB reports NOREF. Selects the SysTick timer clock source: 0 = External reference clock. 1 = Processor clock.
func (r *RegisterSystcsrType) SetClksource(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSystcsrFieldClksourceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSystcsrFieldClksourceMask)
	}
}

const (
	RegisterSystcsrFieldCountflagShift = 16
	RegisterSystcsrFieldCountflagMask  = 0x10000
)

// GetCountflag Returns 1 if timer counted to 0 since last time this was read. Clears on read by application or debugger.
func (r *RegisterSystcsrType) GetCountflag() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSystcsrFieldCountflagMask) != 0
}

// RegisterSystrvrType Use the SysTick Reload Value Register to specify the start value to load into the current value register when the counter reaches 0. It can be any value between 0 and 0x00FFFFFF. A start value of 0 is possible, but has no effect because the SysTick interrupt and COUNTFLAG are activated when counting from 1 to 0. The reset value of this register is UNKNOWN. To generate a multi-shot timer with a period of N processor clock cycles, use a RELOAD value of N-1. For example, if the SysTick interrupt is required every 100 clock pulses, set RELOAD to 99.
type RegisterSystrvrType uint32

func (r *RegisterSystrvrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSystrvrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSystrvrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSystrvrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSystrvrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSystrvrFieldReloadShift = 0
	RegisterSystrvrFieldReloadMask  = 0xffffff
)

// GetReload Value to load into the SysTick Current Value Register when the counter reaches 0.
func (r *RegisterSystrvrType) GetReload() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSystrvrFieldReloadMask) >> RegisterSystrvrFieldReloadShift)
}

// SetReload Value to load into the SysTick Current Value Register when the counter reaches 0.
func (r *RegisterSystrvrType) SetReload(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSystrvrFieldReloadMask)|(uint32(value)<<RegisterSystrvrFieldReloadShift))
}

// RegisterSystcvrType Use the SysTick Current Value Register to find the current value in the register. The reset value of this register is UNKNOWN.
type RegisterSystcvrType uint32

func (r *RegisterSystcvrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSystcvrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSystcvrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSystcvrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSystcvrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSystcvrFieldCurrentShift = 0
	RegisterSystcvrFieldCurrentMask  = 0xffffff
)

// GetCurrent Reads return the current value of the SysTick counter. This register is write-clear. Writing to it with any value clears the register to 0. Clearing this register also clears the COUNTFLAG bit of the SysTick Control and Status Register.
func (r *RegisterSystcvrType) GetCurrent() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSystcvrFieldCurrentMask) >> RegisterSystcvrFieldCurrentShift)
}

// SetCurrent Reads return the current value of the SysTick counter. This register is write-clear. Writing to it with any value clears the register to 0. Clearing this register also clears the COUNTFLAG bit of the SysTick Control and Status Register.
func (r *RegisterSystcvrType) SetCurrent(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSystcvrFieldCurrentMask)|(uint32(value)<<RegisterSystcvrFieldCurrentShift))
}

// RegisterSystcalibType Use the SysTick Calibration Value Register to enable software to scale to any required speed using divide and multiply.
type RegisterSystcalibType uint32

func (r *RegisterSystcalibType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSystcalibType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSystcalibType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSystcalibType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSystcalibType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSystcalibFieldTenmsShift = 0
	RegisterSystcalibFieldTenmsMask  = 0xffffff
)

// GetTenms An optional Reload value to be used for 10ms (100Hz) timing, subject to system clock skew errors. If the value reads as 0, the calibration value is not known.
func (r *RegisterSystcalibType) GetTenms() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSystcalibFieldTenmsMask) >> RegisterSystcalibFieldTenmsShift)
}

const (
	RegisterSystcalibFieldSkewShift = 30
	RegisterSystcalibFieldSkewMask  = 0x40000000
)

// GetSkew If reads as 1, the calibration value for 10ms is inexact (due to clock frequency).
func (r *RegisterSystcalibType) GetSkew() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSystcalibFieldSkewMask) != 0
}

const (
	RegisterSystcalibFieldNorefShift = 31
	RegisterSystcalibFieldNorefMask  = 0x80000000
)

// GetNoref If reads as 1, the Reference clock is not provided - the CLKSOURCE bit of the SysTick Control and Status register will be forced to 1 and cannot be cleared to 0.
func (r *RegisterSystcalibType) GetNoref() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSystcalibFieldNorefMask) != 0
}

// RegisterNviciserType Use the Interrupt Set-Enable Register to enable interrupts and determine which interrupts are currently enabled. If a pending interrupt is enabled, the NVIC activates the interrupt based on its priority. If an interrupt is not enabled, asserting its interrupt signal changes the interrupt state to pending, but the NVIC never activates the interrupt, regardless of its priority.
type RegisterNviciserType uint32

func (r *RegisterNviciserType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNviciserType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNviciserType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNviciserType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNviciserType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNviciserFieldSetenaShift = 0
	RegisterNviciserFieldSetenaMask  = 0xffffffff
)

// GetSetena Interrupt set-enable bits. Write: 0 = No effect. 1 = Enable interrupt. Read: 0 = Interrupt disabled. 1 = Interrupt enabled.
func (r *RegisterNviciserType) GetSetena() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterNviciserFieldSetenaMask) >> RegisterNviciserFieldSetenaShift)
}

// SetSetena Interrupt set-enable bits. Write: 0 = No effect. 1 = Enable interrupt. Read: 0 = Interrupt disabled. 1 = Interrupt enabled.
func (r *RegisterNviciserType) SetSetena(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNviciserFieldSetenaMask)|(uint32(value)<<RegisterNviciserFieldSetenaShift))
}

// RegisterNvicicerType Use the Interrupt Clear-Enable Registers to disable interrupts and determine which interrupts are currently enabled.
type RegisterNvicicerType uint32

func (r *RegisterNvicicerType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicicerType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNvicicerType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNvicicerType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNvicicerType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicicerFieldClrenaShift = 0
	RegisterNvicicerFieldClrenaMask  = 0xffffffff
)

// GetClrena Interrupt clear-enable bits. Write: 0 = No effect. 1 = Disable interrupt. Read: 0 = Interrupt disabled. 1 = Interrupt enabled.
func (r *RegisterNvicicerType) GetClrena() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterNvicicerFieldClrenaMask) >> RegisterNvicicerFieldClrenaShift)
}

// SetClrena Interrupt clear-enable bits. Write: 0 = No effect. 1 = Disable interrupt. Read: 0 = Interrupt disabled. 1 = Interrupt enabled.
func (r *RegisterNvicicerType) SetClrena(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicicerFieldClrenaMask)|(uint32(value)<<RegisterNvicicerFieldClrenaShift))
}

// RegisterNvicisprType The NVIC_ISPR forces interrupts into the pending state, and shows which interrupts are pending.
type RegisterNvicisprType uint32

func (r *RegisterNvicisprType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicisprType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNvicisprType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNvicisprType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNvicisprType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicisprFieldSetpendShift = 0
	RegisterNvicisprFieldSetpendMask  = 0xffffffff
)

// GetSetpend Interrupt set-pending bits. Write: 0 = No effect. 1 = Changes interrupt state to pending. Read: 0 = Interrupt is not pending. 1 = Interrupt is pending. Note: Writing 1 to the NVIC_ISPR bit corresponding to: An interrupt that is pending has no effect. A disabled interrupt sets the state of that interrupt to pending.
func (r *RegisterNvicisprType) GetSetpend() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterNvicisprFieldSetpendMask) >> RegisterNvicisprFieldSetpendShift)
}

// SetSetpend Interrupt set-pending bits. Write: 0 = No effect. 1 = Changes interrupt state to pending. Read: 0 = Interrupt is not pending. 1 = Interrupt is pending. Note: Writing 1 to the NVIC_ISPR bit corresponding to: An interrupt that is pending has no effect. A disabled interrupt sets the state of that interrupt to pending.
func (r *RegisterNvicisprType) SetSetpend(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicisprFieldSetpendMask)|(uint32(value)<<RegisterNvicisprFieldSetpendShift))
}

// RegisterNvicicprType Use the Interrupt Clear-Pending Register to clear pending interrupts and determine which interrupts are currently pending.
type RegisterNvicicprType uint32

func (r *RegisterNvicicprType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicicprType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNvicicprType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNvicicprType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNvicicprType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicicprFieldClrpendShift = 0
	RegisterNvicicprFieldClrpendMask  = 0xffffffff
)

// GetClrpend Interrupt clear-pending bits. Write: 0 = No effect. 1 = Removes pending state and interrupt. Read: 0 = Interrupt is not pending. 1 = Interrupt is pending.
func (r *RegisterNvicicprType) GetClrpend() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterNvicicprFieldClrpendMask) >> RegisterNvicicprFieldClrpendShift)
}

// SetClrpend Interrupt clear-pending bits. Write: 0 = No effect. 1 = Removes pending state and interrupt. Read: 0 = Interrupt is not pending. 1 = Interrupt is pending.
func (r *RegisterNvicicprType) SetClrpend(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicicprFieldClrpendMask)|(uint32(value)<<RegisterNvicicprFieldClrpendShift))
}

// RegisterNvicipr0Type Use the Interrupt Priority Registers to assign a priority from 0 to 3 to each of the available interrupts. 0 is the highest priority, and 3 is the lowest. Note: Writing 1 to an NVIC_ICPR bit does not affect the active state of the corresponding interrupt. These registers are only word-accessible
type RegisterNvicipr0Type uint32

func (r *RegisterNvicipr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicipr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNvicipr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNvicipr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNvicipr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicipr0FieldIp0Shift = 6
	RegisterNvicipr0FieldIp0Mask  = 0xc0
)

// GetIp0 Priority of interrupt 0
func (r *RegisterNvicipr0Type) GetIp0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr0FieldIp0Mask) >> RegisterNvicipr0FieldIp0Shift)
}

// SetIp0 Priority of interrupt 0
func (r *RegisterNvicipr0Type) SetIp0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr0FieldIp0Mask)|(uint32(value)<<RegisterNvicipr0FieldIp0Shift))
}

const (
	RegisterNvicipr0FieldIp1Shift = 14
	RegisterNvicipr0FieldIp1Mask  = 0xc000
)

// GetIp1 Priority of interrupt 1
func (r *RegisterNvicipr0Type) GetIp1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr0FieldIp1Mask) >> RegisterNvicipr0FieldIp1Shift)
}

// SetIp1 Priority of interrupt 1
func (r *RegisterNvicipr0Type) SetIp1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr0FieldIp1Mask)|(uint32(value)<<RegisterNvicipr0FieldIp1Shift))
}

const (
	RegisterNvicipr0FieldIp2Shift = 22
	RegisterNvicipr0FieldIp2Mask  = 0xc00000
)

// GetIp2 Priority of interrupt 2
func (r *RegisterNvicipr0Type) GetIp2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr0FieldIp2Mask) >> RegisterNvicipr0FieldIp2Shift)
}

// SetIp2 Priority of interrupt 2
func (r *RegisterNvicipr0Type) SetIp2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr0FieldIp2Mask)|(uint32(value)<<RegisterNvicipr0FieldIp2Shift))
}

const (
	RegisterNvicipr0FieldIp3Shift = 30
	RegisterNvicipr0FieldIp3Mask  = 0xc0000000
)

// GetIp3 Priority of interrupt 3
func (r *RegisterNvicipr0Type) GetIp3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr0FieldIp3Mask) >> RegisterNvicipr0FieldIp3Shift)
}

// SetIp3 Priority of interrupt 3
func (r *RegisterNvicipr0Type) SetIp3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr0FieldIp3Mask)|(uint32(value)<<RegisterNvicipr0FieldIp3Shift))
}

// RegisterNvicipr1Type Use the Interrupt Priority Registers to assign a priority from 0 to 3 to each of the available interrupts. 0 is the highest priority, and 3 is the lowest.
type RegisterNvicipr1Type uint32

func (r *RegisterNvicipr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicipr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNvicipr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNvicipr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNvicipr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicipr1FieldIp4Shift = 6
	RegisterNvicipr1FieldIp4Mask  = 0xc0
)

// GetIp4 Priority of interrupt 4
func (r *RegisterNvicipr1Type) GetIp4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr1FieldIp4Mask) >> RegisterNvicipr1FieldIp4Shift)
}

// SetIp4 Priority of interrupt 4
func (r *RegisterNvicipr1Type) SetIp4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr1FieldIp4Mask)|(uint32(value)<<RegisterNvicipr1FieldIp4Shift))
}

const (
	RegisterNvicipr1FieldIp5Shift = 14
	RegisterNvicipr1FieldIp5Mask  = 0xc000
)

// GetIp5 Priority of interrupt 5
func (r *RegisterNvicipr1Type) GetIp5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr1FieldIp5Mask) >> RegisterNvicipr1FieldIp5Shift)
}

// SetIp5 Priority of interrupt 5
func (r *RegisterNvicipr1Type) SetIp5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr1FieldIp5Mask)|(uint32(value)<<RegisterNvicipr1FieldIp5Shift))
}

const (
	RegisterNvicipr1FieldIp6Shift = 22
	RegisterNvicipr1FieldIp6Mask  = 0xc00000
)

// GetIp6 Priority of interrupt 6
func (r *RegisterNvicipr1Type) GetIp6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr1FieldIp6Mask) >> RegisterNvicipr1FieldIp6Shift)
}

// SetIp6 Priority of interrupt 6
func (r *RegisterNvicipr1Type) SetIp6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr1FieldIp6Mask)|(uint32(value)<<RegisterNvicipr1FieldIp6Shift))
}

const (
	RegisterNvicipr1FieldIp7Shift = 30
	RegisterNvicipr1FieldIp7Mask  = 0xc0000000
)

// GetIp7 Priority of interrupt 7
func (r *RegisterNvicipr1Type) GetIp7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr1FieldIp7Mask) >> RegisterNvicipr1FieldIp7Shift)
}

// SetIp7 Priority of interrupt 7
func (r *RegisterNvicipr1Type) SetIp7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr1FieldIp7Mask)|(uint32(value)<<RegisterNvicipr1FieldIp7Shift))
}

// RegisterNvicipr2Type Use the Interrupt Priority Registers to assign a priority from 0 to 3 to each of the available interrupts. 0 is the highest priority, and 3 is the lowest.
type RegisterNvicipr2Type uint32

func (r *RegisterNvicipr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicipr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNvicipr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNvicipr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNvicipr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicipr2FieldIp8Shift = 6
	RegisterNvicipr2FieldIp8Mask  = 0xc0
)

// GetIp8 Priority of interrupt 8
func (r *RegisterNvicipr2Type) GetIp8() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr2FieldIp8Mask) >> RegisterNvicipr2FieldIp8Shift)
}

// SetIp8 Priority of interrupt 8
func (r *RegisterNvicipr2Type) SetIp8(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr2FieldIp8Mask)|(uint32(value)<<RegisterNvicipr2FieldIp8Shift))
}

const (
	RegisterNvicipr2FieldIp9Shift = 14
	RegisterNvicipr2FieldIp9Mask  = 0xc000
)

// GetIp9 Priority of interrupt 9
func (r *RegisterNvicipr2Type) GetIp9() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr2FieldIp9Mask) >> RegisterNvicipr2FieldIp9Shift)
}

// SetIp9 Priority of interrupt 9
func (r *RegisterNvicipr2Type) SetIp9(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr2FieldIp9Mask)|(uint32(value)<<RegisterNvicipr2FieldIp9Shift))
}

const (
	RegisterNvicipr2FieldIp10Shift = 22
	RegisterNvicipr2FieldIp10Mask  = 0xc00000
)

// GetIp10 Priority of interrupt 10
func (r *RegisterNvicipr2Type) GetIp10() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr2FieldIp10Mask) >> RegisterNvicipr2FieldIp10Shift)
}

// SetIp10 Priority of interrupt 10
func (r *RegisterNvicipr2Type) SetIp10(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr2FieldIp10Mask)|(uint32(value)<<RegisterNvicipr2FieldIp10Shift))
}

const (
	RegisterNvicipr2FieldIp11Shift = 30
	RegisterNvicipr2FieldIp11Mask  = 0xc0000000
)

// GetIp11 Priority of interrupt 11
func (r *RegisterNvicipr2Type) GetIp11() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr2FieldIp11Mask) >> RegisterNvicipr2FieldIp11Shift)
}

// SetIp11 Priority of interrupt 11
func (r *RegisterNvicipr2Type) SetIp11(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr2FieldIp11Mask)|(uint32(value)<<RegisterNvicipr2FieldIp11Shift))
}

// RegisterNvicipr3Type Use the Interrupt Priority Registers to assign a priority from 0 to 3 to each of the available interrupts. 0 is the highest priority, and 3 is the lowest.
type RegisterNvicipr3Type uint32

func (r *RegisterNvicipr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicipr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNvicipr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNvicipr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNvicipr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicipr3FieldIp12Shift = 6
	RegisterNvicipr3FieldIp12Mask  = 0xc0
)

// GetIp12 Priority of interrupt 12
func (r *RegisterNvicipr3Type) GetIp12() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr3FieldIp12Mask) >> RegisterNvicipr3FieldIp12Shift)
}

// SetIp12 Priority of interrupt 12
func (r *RegisterNvicipr3Type) SetIp12(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr3FieldIp12Mask)|(uint32(value)<<RegisterNvicipr3FieldIp12Shift))
}

const (
	RegisterNvicipr3FieldIp13Shift = 14
	RegisterNvicipr3FieldIp13Mask  = 0xc000
)

// GetIp13 Priority of interrupt 13
func (r *RegisterNvicipr3Type) GetIp13() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr3FieldIp13Mask) >> RegisterNvicipr3FieldIp13Shift)
}

// SetIp13 Priority of interrupt 13
func (r *RegisterNvicipr3Type) SetIp13(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr3FieldIp13Mask)|(uint32(value)<<RegisterNvicipr3FieldIp13Shift))
}

const (
	RegisterNvicipr3FieldIp14Shift = 22
	RegisterNvicipr3FieldIp14Mask  = 0xc00000
)

// GetIp14 Priority of interrupt 14
func (r *RegisterNvicipr3Type) GetIp14() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr3FieldIp14Mask) >> RegisterNvicipr3FieldIp14Shift)
}

// SetIp14 Priority of interrupt 14
func (r *RegisterNvicipr3Type) SetIp14(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr3FieldIp14Mask)|(uint32(value)<<RegisterNvicipr3FieldIp14Shift))
}

const (
	RegisterNvicipr3FieldIp15Shift = 30
	RegisterNvicipr3FieldIp15Mask  = 0xc0000000
)

// GetIp15 Priority of interrupt 15
func (r *RegisterNvicipr3Type) GetIp15() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr3FieldIp15Mask) >> RegisterNvicipr3FieldIp15Shift)
}

// SetIp15 Priority of interrupt 15
func (r *RegisterNvicipr3Type) SetIp15(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr3FieldIp15Mask)|(uint32(value)<<RegisterNvicipr3FieldIp15Shift))
}

// RegisterNvicipr4Type Use the Interrupt Priority Registers to assign a priority from 0 to 3 to each of the available interrupts. 0 is the highest priority, and 3 is the lowest.
type RegisterNvicipr4Type uint32

func (r *RegisterNvicipr4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicipr4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNvicipr4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNvicipr4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNvicipr4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicipr4FieldIp16Shift = 6
	RegisterNvicipr4FieldIp16Mask  = 0xc0
)

// GetIp16 Priority of interrupt 16
func (r *RegisterNvicipr4Type) GetIp16() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr4FieldIp16Mask) >> RegisterNvicipr4FieldIp16Shift)
}

// SetIp16 Priority of interrupt 16
func (r *RegisterNvicipr4Type) SetIp16(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr4FieldIp16Mask)|(uint32(value)<<RegisterNvicipr4FieldIp16Shift))
}

const (
	RegisterNvicipr4FieldIp17Shift = 14
	RegisterNvicipr4FieldIp17Mask  = 0xc000
)

// GetIp17 Priority of interrupt 17
func (r *RegisterNvicipr4Type) GetIp17() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr4FieldIp17Mask) >> RegisterNvicipr4FieldIp17Shift)
}

// SetIp17 Priority of interrupt 17
func (r *RegisterNvicipr4Type) SetIp17(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr4FieldIp17Mask)|(uint32(value)<<RegisterNvicipr4FieldIp17Shift))
}

const (
	RegisterNvicipr4FieldIp18Shift = 22
	RegisterNvicipr4FieldIp18Mask  = 0xc00000
)

// GetIp18 Priority of interrupt 18
func (r *RegisterNvicipr4Type) GetIp18() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr4FieldIp18Mask) >> RegisterNvicipr4FieldIp18Shift)
}

// SetIp18 Priority of interrupt 18
func (r *RegisterNvicipr4Type) SetIp18(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr4FieldIp18Mask)|(uint32(value)<<RegisterNvicipr4FieldIp18Shift))
}

const (
	RegisterNvicipr4FieldIp19Shift = 30
	RegisterNvicipr4FieldIp19Mask  = 0xc0000000
)

// GetIp19 Priority of interrupt 19
func (r *RegisterNvicipr4Type) GetIp19() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr4FieldIp19Mask) >> RegisterNvicipr4FieldIp19Shift)
}

// SetIp19 Priority of interrupt 19
func (r *RegisterNvicipr4Type) SetIp19(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr4FieldIp19Mask)|(uint32(value)<<RegisterNvicipr4FieldIp19Shift))
}

// RegisterNvicipr5Type Use the Interrupt Priority Registers to assign a priority from 0 to 3 to each of the available interrupts. 0 is the highest priority, and 3 is the lowest.
type RegisterNvicipr5Type uint32

func (r *RegisterNvicipr5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicipr5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNvicipr5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNvicipr5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNvicipr5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicipr5FieldIp20Shift = 6
	RegisterNvicipr5FieldIp20Mask  = 0xc0
)

// GetIp20 Priority of interrupt 20
func (r *RegisterNvicipr5Type) GetIp20() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr5FieldIp20Mask) >> RegisterNvicipr5FieldIp20Shift)
}

// SetIp20 Priority of interrupt 20
func (r *RegisterNvicipr5Type) SetIp20(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr5FieldIp20Mask)|(uint32(value)<<RegisterNvicipr5FieldIp20Shift))
}

const (
	RegisterNvicipr5FieldIp21Shift = 14
	RegisterNvicipr5FieldIp21Mask  = 0xc000
)

// GetIp21 Priority of interrupt 21
func (r *RegisterNvicipr5Type) GetIp21() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr5FieldIp21Mask) >> RegisterNvicipr5FieldIp21Shift)
}

// SetIp21 Priority of interrupt 21
func (r *RegisterNvicipr5Type) SetIp21(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr5FieldIp21Mask)|(uint32(value)<<RegisterNvicipr5FieldIp21Shift))
}

const (
	RegisterNvicipr5FieldIp22Shift = 22
	RegisterNvicipr5FieldIp22Mask  = 0xc00000
)

// GetIp22 Priority of interrupt 22
func (r *RegisterNvicipr5Type) GetIp22() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr5FieldIp22Mask) >> RegisterNvicipr5FieldIp22Shift)
}

// SetIp22 Priority of interrupt 22
func (r *RegisterNvicipr5Type) SetIp22(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr5FieldIp22Mask)|(uint32(value)<<RegisterNvicipr5FieldIp22Shift))
}

const (
	RegisterNvicipr5FieldIp23Shift = 30
	RegisterNvicipr5FieldIp23Mask  = 0xc0000000
)

// GetIp23 Priority of interrupt 23
func (r *RegisterNvicipr5Type) GetIp23() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr5FieldIp23Mask) >> RegisterNvicipr5FieldIp23Shift)
}

// SetIp23 Priority of interrupt 23
func (r *RegisterNvicipr5Type) SetIp23(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr5FieldIp23Mask)|(uint32(value)<<RegisterNvicipr5FieldIp23Shift))
}

// RegisterNvicipr6Type Use the Interrupt Priority Registers to assign a priority from 0 to 3 to each of the available interrupts. 0 is the highest priority, and 3 is the lowest.
type RegisterNvicipr6Type uint32

func (r *RegisterNvicipr6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicipr6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNvicipr6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNvicipr6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNvicipr6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicipr6FieldIp24Shift = 6
	RegisterNvicipr6FieldIp24Mask  = 0xc0
)

// GetIp24 Priority of interrupt 24
func (r *RegisterNvicipr6Type) GetIp24() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr6FieldIp24Mask) >> RegisterNvicipr6FieldIp24Shift)
}

// SetIp24 Priority of interrupt 24
func (r *RegisterNvicipr6Type) SetIp24(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr6FieldIp24Mask)|(uint32(value)<<RegisterNvicipr6FieldIp24Shift))
}

const (
	RegisterNvicipr6FieldIp25Shift = 14
	RegisterNvicipr6FieldIp25Mask  = 0xc000
)

// GetIp25 Priority of interrupt 25
func (r *RegisterNvicipr6Type) GetIp25() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr6FieldIp25Mask) >> RegisterNvicipr6FieldIp25Shift)
}

// SetIp25 Priority of interrupt 25
func (r *RegisterNvicipr6Type) SetIp25(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr6FieldIp25Mask)|(uint32(value)<<RegisterNvicipr6FieldIp25Shift))
}

const (
	RegisterNvicipr6FieldIp26Shift = 22
	RegisterNvicipr6FieldIp26Mask  = 0xc00000
)

// GetIp26 Priority of interrupt 26
func (r *RegisterNvicipr6Type) GetIp26() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr6FieldIp26Mask) >> RegisterNvicipr6FieldIp26Shift)
}

// SetIp26 Priority of interrupt 26
func (r *RegisterNvicipr6Type) SetIp26(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr6FieldIp26Mask)|(uint32(value)<<RegisterNvicipr6FieldIp26Shift))
}

const (
	RegisterNvicipr6FieldIp27Shift = 30
	RegisterNvicipr6FieldIp27Mask  = 0xc0000000
)

// GetIp27 Priority of interrupt 27
func (r *RegisterNvicipr6Type) GetIp27() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr6FieldIp27Mask) >> RegisterNvicipr6FieldIp27Shift)
}

// SetIp27 Priority of interrupt 27
func (r *RegisterNvicipr6Type) SetIp27(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr6FieldIp27Mask)|(uint32(value)<<RegisterNvicipr6FieldIp27Shift))
}

// RegisterNvicipr7Type Use the Interrupt Priority Registers to assign a priority from 0 to 3 to each of the available interrupts. 0 is the highest priority, and 3 is the lowest.
type RegisterNvicipr7Type uint32

func (r *RegisterNvicipr7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicipr7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNvicipr7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNvicipr7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNvicipr7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicipr7FieldIp28Shift = 6
	RegisterNvicipr7FieldIp28Mask  = 0xc0
)

// GetIp28 Priority of interrupt 28
func (r *RegisterNvicipr7Type) GetIp28() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr7FieldIp28Mask) >> RegisterNvicipr7FieldIp28Shift)
}

// SetIp28 Priority of interrupt 28
func (r *RegisterNvicipr7Type) SetIp28(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr7FieldIp28Mask)|(uint32(value)<<RegisterNvicipr7FieldIp28Shift))
}

const (
	RegisterNvicipr7FieldIp29Shift = 14
	RegisterNvicipr7FieldIp29Mask  = 0xc000
)

// GetIp29 Priority of interrupt 29
func (r *RegisterNvicipr7Type) GetIp29() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr7FieldIp29Mask) >> RegisterNvicipr7FieldIp29Shift)
}

// SetIp29 Priority of interrupt 29
func (r *RegisterNvicipr7Type) SetIp29(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr7FieldIp29Mask)|(uint32(value)<<RegisterNvicipr7FieldIp29Shift))
}

const (
	RegisterNvicipr7FieldIp30Shift = 22
	RegisterNvicipr7FieldIp30Mask  = 0xc00000
)

// GetIp30 Priority of interrupt 30
func (r *RegisterNvicipr7Type) GetIp30() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr7FieldIp30Mask) >> RegisterNvicipr7FieldIp30Shift)
}

// SetIp30 Priority of interrupt 30
func (r *RegisterNvicipr7Type) SetIp30(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr7FieldIp30Mask)|(uint32(value)<<RegisterNvicipr7FieldIp30Shift))
}

const (
	RegisterNvicipr7FieldIp31Shift = 30
	RegisterNvicipr7FieldIp31Mask  = 0xc0000000
)

// GetIp31 Priority of interrupt 31
func (r *RegisterNvicipr7Type) GetIp31() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr7FieldIp31Mask) >> RegisterNvicipr7FieldIp31Shift)
}

// SetIp31 Priority of interrupt 31
func (r *RegisterNvicipr7Type) SetIp31(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr7FieldIp31Mask)|(uint32(value)<<RegisterNvicipr7FieldIp31Shift))
}

// RegisterCpuidType Read the CPU ID Base Register to determine: the ID number of the processor core, the version number of the processor core, the implementation details of the processor core.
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
	RegisterCpuidFieldRevisionShift = 0
	RegisterCpuidFieldRevisionMask  = 0xf
)

// GetRevision Minor revision number m in the rnpm revision status: 0x1 = Patch 1.
func (r *RegisterCpuidType) GetRevision() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuidFieldRevisionMask) >> RegisterCpuidFieldRevisionShift)
}

const (
	RegisterCpuidFieldPartnoShift = 4
	RegisterCpuidFieldPartnoMask  = 0xfff0
)

// GetPartno Number of processor within family: 0xC60 = Cortex-M0+
func (r *RegisterCpuidType) GetPartno() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCpuidFieldPartnoMask) >> RegisterCpuidFieldPartnoShift)
}

const (
	RegisterCpuidFieldArchitectureShift = 16
	RegisterCpuidFieldArchitectureMask  = 0xf0000
)

// GetArchitecture Constant that defines the architecture of the processor: 0xC = ARMv6-M architecture.
func (r *RegisterCpuidType) GetArchitecture() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuidFieldArchitectureMask) >> RegisterCpuidFieldArchitectureShift)
}

const (
	RegisterCpuidFieldVariantShift = 20
	RegisterCpuidFieldVariantMask  = 0xf00000
)

// GetVariant Major revision number n in the rnpm revision status: 0x0 = Revision 0.
func (r *RegisterCpuidType) GetVariant() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuidFieldVariantMask) >> RegisterCpuidFieldVariantShift)
}

const (
	RegisterCpuidFieldImplementerShift = 24
	RegisterCpuidFieldImplementerMask  = 0xff000000
)

// GetImplementer Implementor code: 0x41 = ARM
func (r *RegisterCpuidType) GetImplementer() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuidFieldImplementerMask) >> RegisterCpuidFieldImplementerShift)
}

// RegisterIcsrType Use the Interrupt Control State Register to set a pending Non-Maskable Interrupt (NMI), set or clear a pending PendSV, set or clear a pending SysTick, check for pending exceptions, check the vector number of the highest priority pended exception, check the vector number of the active exception.
type RegisterIcsrType uint32

func (r *RegisterIcsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcsrFieldVectactiveShift = 0
	RegisterIcsrFieldVectactiveMask  = 0x1ff
)

// GetVectactive Active exception number field. Reset clears the VECTACTIVE field.
func (r *RegisterIcsrType) GetVectactive() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIcsrFieldVectactiveMask) >> RegisterIcsrFieldVectactiveShift)
}

const (
	RegisterIcsrFieldVectpendingShift = 12
	RegisterIcsrFieldVectpendingMask  = 0x1ff000
)

// GetVectpending Indicates the exception number for the highest priority pending exception: 0 = no pending exceptions. Non zero = The pending state includes the effect of memory-mapped enable and mask registers. It does not include the PRIMASK special-purpose register qualifier.
func (r *RegisterIcsrType) GetVectpending() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIcsrFieldVectpendingMask) >> RegisterIcsrFieldVectpendingShift)
}

const (
	RegisterIcsrFieldIsrpendingShift = 22
	RegisterIcsrFieldIsrpendingMask  = 0x400000
)

// GetIsrpending External interrupt pending flag
func (r *RegisterIcsrType) GetIsrpending() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcsrFieldIsrpendingMask) != 0
}

const (
	RegisterIcsrFieldIsrpreemptShift = 23
	RegisterIcsrFieldIsrpreemptMask  = 0x800000
)

// GetIsrpreempt The system can only access this bit when the core is halted. It indicates that a pending interrupt is to be taken in the next running cycle. If C_MASKINTS is clear in the Debug Halting Control and Status Register, the interrupt is serviced.
func (r *RegisterIcsrType) GetIsrpreempt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcsrFieldIsrpreemptMask) != 0
}

const (
	RegisterIcsrFieldPendstclrShift = 25
	RegisterIcsrFieldPendstclrMask  = 0x2000000
)

// GetPendstclr SysTick exception clear-pending bit. Write: 0 = No effect. 1 = Removes the pending state from the SysTick exception. This bit is WO. On a register read its value is Unknown.
func (r *RegisterIcsrType) GetPendstclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcsrFieldPendstclrMask) != 0
}

// SetPendstclr SysTick exception clear-pending bit. Write: 0 = No effect. 1 = Removes the pending state from the SysTick exception. This bit is WO. On a register read its value is Unknown.
func (r *RegisterIcsrType) SetPendstclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcsrFieldPendstclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcsrFieldPendstclrMask)
	}
}

const (
	RegisterIcsrFieldPendstsetShift = 26
	RegisterIcsrFieldPendstsetMask  = 0x4000000
)

// GetPendstset SysTick exception set-pending bit. Write: 0 = No effect. 1 = Changes SysTick exception state to pending. Read: 0 = SysTick exception is not pending. 1 = SysTick exception is pending.
func (r *RegisterIcsrType) GetPendstset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcsrFieldPendstsetMask) != 0
}

// SetPendstset SysTick exception set-pending bit. Write: 0 = No effect. 1 = Changes SysTick exception state to pending. Read: 0 = SysTick exception is not pending. 1 = SysTick exception is pending.
func (r *RegisterIcsrType) SetPendstset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcsrFieldPendstsetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcsrFieldPendstsetMask)
	}
}

const (
	RegisterIcsrFieldPendsvclrShift = 27
	RegisterIcsrFieldPendsvclrMask  = 0x8000000
)

// GetPendsvclr PendSV clear-pending bit. Write: 0 = No effect. 1 = Removes the pending state from the PendSV exception.
func (r *RegisterIcsrType) GetPendsvclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcsrFieldPendsvclrMask) != 0
}

// SetPendsvclr PendSV clear-pending bit. Write: 0 = No effect. 1 = Removes the pending state from the PendSV exception.
func (r *RegisterIcsrType) SetPendsvclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcsrFieldPendsvclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcsrFieldPendsvclrMask)
	}
}

const (
	RegisterIcsrFieldPendsvsetShift = 28
	RegisterIcsrFieldPendsvsetMask  = 0x10000000
)

// GetPendsvset PendSV set-pending bit. Write: 0 = No effect. 1 = Changes PendSV exception state to pending. Read: 0 = PendSV exception is not pending. 1 = PendSV exception is pending. Writing 1 to this bit is the only way to set the PendSV exception state to pending.
func (r *RegisterIcsrType) GetPendsvset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcsrFieldPendsvsetMask) != 0
}

// SetPendsvset PendSV set-pending bit. Write: 0 = No effect. 1 = Changes PendSV exception state to pending. Read: 0 = PendSV exception is not pending. 1 = PendSV exception is pending. Writing 1 to this bit is the only way to set the PendSV exception state to pending.
func (r *RegisterIcsrType) SetPendsvset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcsrFieldPendsvsetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcsrFieldPendsvsetMask)
	}
}

const (
	RegisterIcsrFieldNmipendsetShift = 31
	RegisterIcsrFieldNmipendsetMask  = 0x80000000
)

// GetNmipendset Setting this bit will activate an NMI. Since NMI is the highest priority exception, it will activate as soon as it is registered. NMI set-pending bit. Write: 0 = No effect. 1 = Changes NMI exception state to pending. Read: 0 = NMI exception is not pending. 1 = NMI exception is pending. Because NMI is the highest-priority exception, normally the processor enters the NMI exception handler as soon as it detects a write of 1 to this bit. Entering the handler then clears this bit to 0. This means a read of this bit by the NMI exception handler returns 1 only if the NMI signal is reasserted while the processor is executing that handler.
func (r *RegisterIcsrType) GetNmipendset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcsrFieldNmipendsetMask) != 0
}

// SetNmipendset Setting this bit will activate an NMI. Since NMI is the highest priority exception, it will activate as soon as it is registered. NMI set-pending bit. Write: 0 = No effect. 1 = Changes NMI exception state to pending. Read: 0 = NMI exception is not pending. 1 = NMI exception is pending. Because NMI is the highest-priority exception, normally the processor enters the NMI exception handler as soon as it detects a write of 1 to this bit. Entering the handler then clears this bit to 0. This means a read of this bit by the NMI exception handler returns 1 only if the NMI signal is reasserted while the processor is executing that handler.
func (r *RegisterIcsrType) SetNmipendset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIcsrFieldNmipendsetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIcsrFieldNmipendsetMask)
	}
}

// RegisterVtorType The VTOR holds the vector table offset address.
type RegisterVtorType uint32

func (r *RegisterVtorType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterVtorType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterVtorType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterVtorType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterVtorType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterVtorFieldTbloffShift = 8
	RegisterVtorFieldTbloffMask  = 0xffffff00
)

// GetTbloff Bits [31:8] of the indicate the vector table offset address.
func (r *RegisterVtorType) GetTbloff() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterVtorFieldTbloffMask) >> RegisterVtorFieldTbloffShift)
}

// SetTbloff Bits [31:8] of the indicate the vector table offset address.
func (r *RegisterVtorType) SetTbloff(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterVtorFieldTbloffMask)|(uint32(value)<<RegisterVtorFieldTbloffShift))
}

// RegisterAircrType Use the Application Interrupt and Reset Control Register to: determine data endianness, clear all active state information from debug halt mode, request a system reset.
type RegisterAircrType uint32

func (r *RegisterAircrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAircrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAircrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAircrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAircrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAircrFieldVectclractiveShift = 1
	RegisterAircrFieldVectclractiveMask  = 0x2
)

// GetVectclractive Clears all active state information for fixed and configurable exceptions. This bit: is self-clearing, can only be set by the DAP when the core is halted. When set: clears all active exception status of the processor, forces a return to Thread mode, forces an IPSR of 0. A debugger must re-initialize the stack.
func (r *RegisterAircrType) GetVectclractive() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAircrFieldVectclractiveMask) != 0
}

// SetVectclractive Clears all active state information for fixed and configurable exceptions. This bit: is self-clearing, can only be set by the DAP when the core is halted. When set: clears all active exception status of the processor, forces a return to Thread mode, forces an IPSR of 0. A debugger must re-initialize the stack.
func (r *RegisterAircrType) SetVectclractive(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAircrFieldVectclractiveMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAircrFieldVectclractiveMask)
	}
}

const (
	RegisterAircrFieldSysresetreqShift = 2
	RegisterAircrFieldSysresetreqMask  = 0x4
)

// GetSysresetreq Writing 1 to this bit causes the SYSRESETREQ signal to the outer system to be asserted to request a reset. The intention is to force a large system reset of all major components except for debug. The C_HALT bit in the DHCSR is cleared as a result of the system reset requested. The debugger does not lose contact with the device.
func (r *RegisterAircrType) GetSysresetreq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAircrFieldSysresetreqMask) != 0
}

// SetSysresetreq Writing 1 to this bit causes the SYSRESETREQ signal to the outer system to be asserted to request a reset. The intention is to force a large system reset of all major components except for debug. The C_HALT bit in the DHCSR is cleared as a result of the system reset requested. The debugger does not lose contact with the device.
func (r *RegisterAircrType) SetSysresetreq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAircrFieldSysresetreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAircrFieldSysresetreqMask)
	}
}

const (
	RegisterAircrFieldEndianessShift = 15
	RegisterAircrFieldEndianessMask  = 0x8000
)

// GetEndianess Data endianness implemented: 0 = Little-endian.
func (r *RegisterAircrType) GetEndianess() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAircrFieldEndianessMask) != 0
}

const (
	RegisterAircrFieldVectkeyShift = 16
	RegisterAircrFieldVectkeyMask  = 0xffff0000
)

// GetVectkey Register key: Reads as Unknown On writes, write 0x05FA to VECTKEY, otherwise the write is ignored.
func (r *RegisterAircrType) GetVectkey() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAircrFieldVectkeyMask) >> RegisterAircrFieldVectkeyShift)
}

// SetVectkey Register key: Reads as Unknown On writes, write 0x05FA to VECTKEY, otherwise the write is ignored.
func (r *RegisterAircrType) SetVectkey(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAircrFieldVectkeyMask)|(uint32(value)<<RegisterAircrFieldVectkeyShift))
}

// RegisterScrType System Control Register. Use the System Control Register for power-management functions: signal to the system when the processor can enter a low power state, control how the processor enters and exits low power states.
type RegisterScrType uint32

func (r *RegisterScrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScrFieldSleeponexitShift = 1
	RegisterScrFieldSleeponexitMask  = 0x2
)

// GetSleeponexit Indicates sleep-on-exit when returning from Handler mode to Thread mode: 0 = Do not sleep when returning to Thread mode. 1 = Enter sleep, or deep sleep, on return from an ISR to Thread mode. Setting this bit to 1 enables an interrupt driven application to avoid returning to an empty main application.
func (r *RegisterScrType) GetSleeponexit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldSleeponexitMask) != 0
}

// SetSleeponexit Indicates sleep-on-exit when returning from Handler mode to Thread mode: 0 = Do not sleep when returning to Thread mode. 1 = Enter sleep, or deep sleep, on return from an ISR to Thread mode. Setting this bit to 1 enables an interrupt driven application to avoid returning to an empty main application.
func (r *RegisterScrType) SetSleeponexit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScrFieldSleeponexitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldSleeponexitMask)
	}
}

const (
	RegisterScrFieldSleepdeepShift = 2
	RegisterScrFieldSleepdeepMask  = 0x4
)

// GetSleepdeep Controls whether the processor uses sleep or deep sleep as its low power mode: 0 = Sleep. 1 = Deep sleep.
func (r *RegisterScrType) GetSleepdeep() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldSleepdeepMask) != 0
}

// SetSleepdeep Controls whether the processor uses sleep or deep sleep as its low power mode: 0 = Sleep. 1 = Deep sleep.
func (r *RegisterScrType) SetSleepdeep(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScrFieldSleepdeepMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldSleepdeepMask)
	}
}

const (
	RegisterScrFieldSevonpendShift = 4
	RegisterScrFieldSevonpendMask  = 0x10
)

// GetSevonpend Send Event on Pending bit: 0 = Only enabled interrupts or events can wakeup the processor, disabled interrupts are excluded. 1 = Enabled events and all interrupts, including disabled interrupts, can wakeup the processor. When an event or interrupt becomes pending, the event signal wakes up the processor from WFE. If the processor is not waiting for an event, the event is registered and affects the next WFE. The processor also wakes up on execution of an SEV instruction or an external event.
func (r *RegisterScrType) GetSevonpend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldSevonpendMask) != 0
}

// SetSevonpend Send Event on Pending bit: 0 = Only enabled interrupts or events can wakeup the processor, disabled interrupts are excluded. 1 = Enabled events and all interrupts, including disabled interrupts, can wakeup the processor. When an event or interrupt becomes pending, the event signal wakes up the processor from WFE. If the processor is not waiting for an event, the event is registered and affects the next WFE. The processor also wakes up on execution of an SEV instruction or an external event.
func (r *RegisterScrType) SetSevonpend(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScrFieldSevonpendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldSevonpendMask)
	}
}

// RegisterCcrType The Configuration and Control Register permanently enables stack alignment and causes unaligned accesses to result in a Hard Fault.
type RegisterCcrType uint32

func (r *RegisterCcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCcrFieldUnaligntrpShift = 3
	RegisterCcrFieldUnaligntrpMask  = 0x8
)

// GetUnaligntrp Always reads as one, indicates that all unaligned accesses generate a HardFault.
func (r *RegisterCcrType) GetUnaligntrp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCcrFieldUnaligntrpMask) != 0
}

const (
	RegisterCcrFieldStkalignShift = 9
	RegisterCcrFieldStkalignMask  = 0x200
)

// GetStkalign Always reads as one, indicates 8-byte stack alignment on exception entry. On exception entry, the processor uses bit[9] of the stacked PSR to indicate the stack alignment. On return from the exception it uses this stacked bit to restore the correct stack alignment.
func (r *RegisterCcrType) GetStkalign() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCcrFieldStkalignMask) != 0
}

// RegisterShpr2Type System handlers are a special class of exception handler that can have their priority set to any of the priority levels. Use the System Handler Priority Register 2 to set the priority of SVCall.
type RegisterShpr2Type uint32

func (r *RegisterShpr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShpr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShpr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShpr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShpr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShpr2FieldPri11Shift = 30
	RegisterShpr2FieldPri11Mask  = 0xc0000000
)

// GetPri11 Priority of system handler 11, SVCall
func (r *RegisterShpr2Type) GetPri11() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShpr2FieldPri11Mask) >> RegisterShpr2FieldPri11Shift)
}

// SetPri11 Priority of system handler 11, SVCall
func (r *RegisterShpr2Type) SetPri11(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShpr2FieldPri11Mask)|(uint32(value)<<RegisterShpr2FieldPri11Shift))
}

// RegisterShpr3Type System handlers are a special class of exception handler that can have their priority set to any of the priority levels. Use the System Handler Priority Register 3 to set the priority of PendSV and SysTick.
type RegisterShpr3Type uint32

func (r *RegisterShpr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShpr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShpr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShpr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShpr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShpr3FieldPri14Shift = 22
	RegisterShpr3FieldPri14Mask  = 0xc00000
)

// GetPri14 Priority of system handler 14, PendSV
func (r *RegisterShpr3Type) GetPri14() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShpr3FieldPri14Mask) >> RegisterShpr3FieldPri14Shift)
}

// SetPri14 Priority of system handler 14, PendSV
func (r *RegisterShpr3Type) SetPri14(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShpr3FieldPri14Mask)|(uint32(value)<<RegisterShpr3FieldPri14Shift))
}

const (
	RegisterShpr3FieldPri15Shift = 30
	RegisterShpr3FieldPri15Mask  = 0xc0000000
)

// GetPri15 Priority of system handler 15, SysTick
func (r *RegisterShpr3Type) GetPri15() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShpr3FieldPri15Mask) >> RegisterShpr3FieldPri15Shift)
}

// SetPri15 Priority of system handler 15, SysTick
func (r *RegisterShpr3Type) SetPri15(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShpr3FieldPri15Mask)|(uint32(value)<<RegisterShpr3FieldPri15Shift))
}

// RegisterShcsrType Use the System Handler Control and State Register to determine or clear the pending status of SVCall.
type RegisterShcsrType uint32

func (r *RegisterShcsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShcsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShcsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShcsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShcsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShcsrFieldSvcallpendedShift = 15
	RegisterShcsrFieldSvcallpendedMask  = 0x8000
)

// GetSvcallpended Reads as 1 if SVCall is Pending. Write 1 to set pending SVCall, write 0 to clear pending SVCall.
func (r *RegisterShcsrType) GetSvcallpended() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShcsrFieldSvcallpendedMask) != 0
}

// SetSvcallpended Reads as 1 if SVCall is Pending. Write 1 to set pending SVCall, write 0 to clear pending SVCall.
func (r *RegisterShcsrType) SetSvcallpended(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShcsrFieldSvcallpendedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShcsrFieldSvcallpendedMask)
	}
}

// RegisterMputypeType Read the MPU Type Register to determine if the processor implements an MPU, and how many regions the MPU supports.
type RegisterMputypeType uint32

func (r *RegisterMputypeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMputypeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMputypeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMputypeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMputypeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMputypeFieldSeparateShift = 0
	RegisterMputypeFieldSeparateMask  = 0x1
)

// GetSeparate Indicates support for separate instruction and data address maps. Reads as 0 as ARMv6-M only supports a unified MPU.
func (r *RegisterMputypeType) GetSeparate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMputypeFieldSeparateMask) != 0
}

const (
	RegisterMputypeFieldDregionShift = 8
	RegisterMputypeFieldDregionMask  = 0xff00
)

// GetDregion Number of regions supported by the MPU.
func (r *RegisterMputypeType) GetDregion() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMputypeFieldDregionMask) >> RegisterMputypeFieldDregionShift)
}

const (
	RegisterMputypeFieldIregionShift = 16
	RegisterMputypeFieldIregionMask  = 0xff0000
)

// GetIregion Instruction region. Reads as zero as ARMv6-M only supports a unified MPU.
func (r *RegisterMputypeType) GetIregion() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMputypeFieldIregionMask) >> RegisterMputypeFieldIregionShift)
}

// RegisterMpuctrlType Use the MPU Control Register to enable and disable the MPU, and to control whether the default memory map is enabled as a background region for privileged accesses, and whether the MPU is enabled for HardFaults and NMIs.
type RegisterMpuctrlType uint32

func (r *RegisterMpuctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMpuctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMpuctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMpuctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMpuctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMpuctrlFieldEnableShift = 0
	RegisterMpuctrlFieldEnableMask  = 0x1
)

// GetEnable Enables the MPU. If the MPU is disabled, privileged and unprivileged accesses use the default memory map. 0 = MPU disabled. 1 = MPU enabled.
func (r *RegisterMpuctrlType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMpuctrlFieldEnableMask) != 0
}

// SetEnable Enables the MPU. If the MPU is disabled, privileged and unprivileged accesses use the default memory map. 0 = MPU disabled. 1 = MPU enabled.
func (r *RegisterMpuctrlType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMpuctrlFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMpuctrlFieldEnableMask)
	}
}

const (
	RegisterMpuctrlFieldHfnmienaShift = 1
	RegisterMpuctrlFieldHfnmienaMask  = 0x2
)

// GetHfnmiena Controls the use of the MPU for HardFaults and NMIs. Setting this bit when ENABLE is clear results in UNPREDICTABLE behaviour. When the MPU is enabled: 0 = MPU is disabled during HardFault and NMI handlers, regardless of the value of the ENABLE bit. 1 = the MPU is enabled during HardFault and NMI handlers.
func (r *RegisterMpuctrlType) GetHfnmiena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMpuctrlFieldHfnmienaMask) != 0
}

// SetHfnmiena Controls the use of the MPU for HardFaults and NMIs. Setting this bit when ENABLE is clear results in UNPREDICTABLE behaviour. When the MPU is enabled: 0 = MPU is disabled during HardFault and NMI handlers, regardless of the value of the ENABLE bit. 1 = the MPU is enabled during HardFault and NMI handlers.
func (r *RegisterMpuctrlType) SetHfnmiena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMpuctrlFieldHfnmienaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMpuctrlFieldHfnmienaMask)
	}
}

const (
	RegisterMpuctrlFieldPrivdefenaShift = 2
	RegisterMpuctrlFieldPrivdefenaMask  = 0x4
)

// GetPrivdefena Controls whether the default memory map is enabled as a background region for privileged accesses. This bit is ignored when ENABLE is clear. 0 = If the MPU is enabled, disables use of the default memory map. Any memory access to a location not covered by any enabled region causes a fault. 1 = If the MPU is enabled, enables use of the default memory map as a background region for privileged software accesses. When enabled, the background region acts as if it is region number -1. Any region that is defined and enabled has priority over this default map.
func (r *RegisterMpuctrlType) GetPrivdefena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMpuctrlFieldPrivdefenaMask) != 0
}

// SetPrivdefena Controls whether the default memory map is enabled as a background region for privileged accesses. This bit is ignored when ENABLE is clear. 0 = If the MPU is enabled, disables use of the default memory map. Any memory access to a location not covered by any enabled region causes a fault. 1 = If the MPU is enabled, enables use of the default memory map as a background region for privileged software accesses. When enabled, the background region acts as if it is region number -1. Any region that is defined and enabled has priority over this default map.
func (r *RegisterMpuctrlType) SetPrivdefena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMpuctrlFieldPrivdefenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMpuctrlFieldPrivdefenaMask)
	}
}

// RegisterMpurnrType Use the MPU Region Number Register to select the region currently accessed by MPU_RBAR and MPU_RASR.
type RegisterMpurnrType uint32

func (r *RegisterMpurnrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMpurnrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMpurnrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMpurnrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMpurnrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMpurnrFieldRegionShift = 0
	RegisterMpurnrFieldRegionMask  = 0xf
)

// GetRegion Indicates the MPU region referenced by the MPU_RBAR and MPU_RASR registers. The MPU supports 8 memory regions, so the permitted values of this field are 0-7.
func (r *RegisterMpurnrType) GetRegion() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMpurnrFieldRegionMask) >> RegisterMpurnrFieldRegionShift)
}

// SetRegion Indicates the MPU region referenced by the MPU_RBAR and MPU_RASR registers. The MPU supports 8 memory regions, so the permitted values of this field are 0-7.
func (r *RegisterMpurnrType) SetRegion(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpurnrFieldRegionMask)|(uint32(value)<<RegisterMpurnrFieldRegionShift))
}

// RegisterMpurbarType Read the MPU Region Base Address Register to determine the base address of the region identified by MPU_RNR. Write to update the base address of said region or that of a specified region, with whose number MPU_RNR will also be updated.
type RegisterMpurbarType uint32

func (r *RegisterMpurbarType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMpurbarType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMpurbarType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMpurbarType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMpurbarType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMpurbarFieldRegionShift = 0
	RegisterMpurbarFieldRegionMask  = 0xf
)

// GetRegion On writes, specifies the number of the region whose base address to update provided VALID is set written as 1. On reads, returns bits [3:0] of MPU_RNR.
func (r *RegisterMpurbarType) GetRegion() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMpurbarFieldRegionMask) >> RegisterMpurbarFieldRegionShift)
}

// SetRegion On writes, specifies the number of the region whose base address to update provided VALID is set written as 1. On reads, returns bits [3:0] of MPU_RNR.
func (r *RegisterMpurbarType) SetRegion(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpurbarFieldRegionMask)|(uint32(value)<<RegisterMpurbarFieldRegionShift))
}

const (
	RegisterMpurbarFieldValidShift = 4
	RegisterMpurbarFieldValidMask  = 0x10
)

// GetValid On writes, indicates whether the write must update the base address of the region identified by the REGION field, updating the MPU_RNR to indicate this new region. Write: 0 = MPU_RNR not changed, and the processor: Updates the base address for the region specified in the MPU_RNR. Ignores the value of the REGION field. 1 = The processor: Updates the value of the MPU_RNR to the value of the REGION field. Updates the base address for the region specified in the REGION field. Always reads as zero.
func (r *RegisterMpurbarType) GetValid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMpurbarFieldValidMask) != 0
}

// SetValid On writes, indicates whether the write must update the base address of the region identified by the REGION field, updating the MPU_RNR to indicate this new region. Write: 0 = MPU_RNR not changed, and the processor: Updates the base address for the region specified in the MPU_RNR. Ignores the value of the REGION field. 1 = The processor: Updates the value of the MPU_RNR to the value of the REGION field. Updates the base address for the region specified in the REGION field. Always reads as zero.
func (r *RegisterMpurbarType) SetValid(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMpurbarFieldValidMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMpurbarFieldValidMask)
	}
}

const (
	RegisterMpurbarFieldAddrShift = 8
	RegisterMpurbarFieldAddrMask  = 0xffffff00
)

// GetAddr Base address of the region.
func (r *RegisterMpurbarType) GetAddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMpurbarFieldAddrMask) >> RegisterMpurbarFieldAddrShift)
}

// SetAddr Base address of the region.
func (r *RegisterMpurbarType) SetAddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpurbarFieldAddrMask)|(uint32(value)<<RegisterMpurbarFieldAddrShift))
}

// RegisterMpurasrType Use the MPU Region Attribute and Size Register to define the size, access behaviour and memory type of the region identified by MPU_RNR, and enable that region.
type RegisterMpurasrType uint32

func (r *RegisterMpurasrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMpurasrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMpurasrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMpurasrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMpurasrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMpurasrFieldEnableShift = 0
	RegisterMpurasrFieldEnableMask  = 0x1
)

// GetEnable Enables the region.
func (r *RegisterMpurasrType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMpurasrFieldEnableMask) != 0
}

// SetEnable Enables the region.
func (r *RegisterMpurasrType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMpurasrFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMpurasrFieldEnableMask)
	}
}

const (
	RegisterMpurasrFieldSizeShift = 1
	RegisterMpurasrFieldSizeMask  = 0x3e
)

// GetSize Indicates the region size. Region size in bytes = 2^(SIZE+1). The minimum permitted value is 7 (b00111) = 256Bytes
func (r *RegisterMpurasrType) GetSize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMpurasrFieldSizeMask) >> RegisterMpurasrFieldSizeShift)
}

// SetSize Indicates the region size. Region size in bytes = 2^(SIZE+1). The minimum permitted value is 7 (b00111) = 256Bytes
func (r *RegisterMpurasrType) SetSize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpurasrFieldSizeMask)|(uint32(value)<<RegisterMpurasrFieldSizeShift))
}

const (
	RegisterMpurasrFieldSrdShift = 8
	RegisterMpurasrFieldSrdMask  = 0xff00
)

// GetSrd Subregion Disable. For regions of 256 bytes or larger, each bit of this field controls whether one of the eight equal subregions is enabled.
func (r *RegisterMpurasrType) GetSrd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMpurasrFieldSrdMask) >> RegisterMpurasrFieldSrdShift)
}

// SetSrd Subregion Disable. For regions of 256 bytes or larger, each bit of this field controls whether one of the eight equal subregions is enabled.
func (r *RegisterMpurasrType) SetSrd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpurasrFieldSrdMask)|(uint32(value)<<RegisterMpurasrFieldSrdShift))
}

const (
	RegisterMpurasrFieldAttrsShift = 16
	RegisterMpurasrFieldAttrsMask  = 0xffff0000
)

// GetAttrs The MPU Region Attribute field. Use to define the region attribute control. 28 = XN: Instruction access disable bit: 0 = Instruction fetches enabled. 1 = Instruction fetches disabled. 26:24 = AP: Access permission field 18 = S: Shareable bit 17 = C: Cacheable bit 16 = B: Bufferable bit
func (r *RegisterMpurasrType) GetAttrs() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterMpurasrFieldAttrsMask) >> RegisterMpurasrFieldAttrsShift)
}

// SetAttrs The MPU Region Attribute field. Use to define the region attribute control. 28 = XN: Instruction access disable bit: 0 = Instruction fetches enabled. 1 = Instruction fetches disabled. 26:24 = AP: Access permission field 18 = S: Shareable bit 17 = C: Cacheable bit 16 = B: Bufferable bit
func (r *RegisterMpurasrType) SetAttrs(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpurasrFieldAttrsMask)|(uint32(value)<<RegisterMpurasrFieldAttrsShift))
}
