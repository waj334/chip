//go:build xtensa && lx7 && esp32s2

package system

import (
	"unsafe"
	"volatile"
)

var (
	System = (*_system)(unsafe.Pointer(uintptr(0x3f4c0000)))
)

type _system struct {
	Romctrl0                            RegisterRomctrl0Type
	Romctrl1                            RegisterRomctrl1Type
	Sramctrl0                           RegisterSramctrl0Type
	Sramctrl1                           RegisterSramctrl1Type
	Cpupericlken                        RegisterCpupericlkenType
	Cpuperirsten                        RegisterCpuperirstenType
	Cpuperconf                          RegisterCpuperconfType
	Jtagctrl0                           RegisterJtagctrl0Type
	Jtagctrl1                           RegisterJtagctrl1Type
	Jtagctrl2                           RegisterJtagctrl2Type
	Jtagctrl3                           RegisterJtagctrl3Type
	Jtagctrl4                           RegisterJtagctrl4Type
	Jtagctrl5                           RegisterJtagctrl5Type
	Jtagctrl6                           RegisterJtagctrl6Type
	Jtagctrl7                           RegisterJtagctrl7Type
	Mempdmask                           RegisterMempdmaskType
	Peripclken0                         RegisterPeripclken0Type
	Peripclken1                         RegisterPeripclken1Type
	Periprsten0                         RegisterPeriprsten0Type
	Periprsten1                         RegisterPeriprsten1Type
	Lpckdivint                          RegisterLpckdivintType
	Btlpckdivfrac                       RegisterBtlpckdivfracType
	Cpuintrfromcpu0                     RegisterCpuintrfromcpu0Type
	Cpuintrfromcpu1                     RegisterCpuintrfromcpu1Type
	Cpuintrfromcpu2                     RegisterCpuintrfromcpu2Type
	Cpuintrfromcpu3                     RegisterCpuintrfromcpu3Type
	Rsapdctrl                           RegisterRsapdctrlType
	Bustoextmemena                      RegisterBustoextmemenaType
	Cachecontrol                        RegisterCachecontrolType
	Externaldeviceencryptdecryptcontrol RegisterExternaldeviceencryptdecryptcontrolType
	Rtcfastmemconfig                    RegisterRtcfastmemconfigType
	Rtcfastmemcrc                       RegisterRtcfastmemcrcType
	Redundantecoctrl                    RegisterRedundantecoctrlType
	Clockgate                           RegisterClockgateType
	Sramctrl2                           RegisterSramctrl2Type
	Sysclkconf                          RegisterSysclkconfType
	_                                   [3948]byte
	Date                                RegisterDateType
}

// RegisterRomctrl0Type System ROM configuration register 0
type RegisterRomctrl0Type uint32

func (r *RegisterRomctrl0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRomctrl0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRomctrl0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRomctrl0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRomctrl0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRomctrl0FieldRomfoShift = 0
	RegisterRomctrl0FieldRomfoMask  = 0x3
)

// GetRomfo This field is used to force on clock gate of internal ROM.
func (r *RegisterRomctrl0Type) GetRomfo() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRomctrl0FieldRomfoMask) >> RegisterRomctrl0FieldRomfoShift)
}

// SetRomfo This field is used to force on clock gate of internal ROM.
func (r *RegisterRomctrl0Type) SetRomfo(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRomctrl0FieldRomfoMask)|(uint32(value)<<RegisterRomctrl0FieldRomfoShift))
}

// RegisterRomctrl1Type System ROM configuration register 1
type RegisterRomctrl1Type uint32

func (r *RegisterRomctrl1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRomctrl1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRomctrl1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRomctrl1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRomctrl1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRomctrl1FieldRomforcepdShift = 0
	RegisterRomctrl1FieldRomforcepdMask  = 0x3
)

// GetRomforcepd This field is used to power down internal ROM.
func (r *RegisterRomctrl1Type) GetRomforcepd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRomctrl1FieldRomforcepdMask) >> RegisterRomctrl1FieldRomforcepdShift)
}

// SetRomforcepd This field is used to power down internal ROM.
func (r *RegisterRomctrl1Type) SetRomforcepd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRomctrl1FieldRomforcepdMask)|(uint32(value)<<RegisterRomctrl1FieldRomforcepdShift))
}

const (
	RegisterRomctrl1FieldRomforcepuShift = 2
	RegisterRomctrl1FieldRomforcepuMask  = 0xc
)

// GetRomforcepu This field is used to power up internal ROM.
func (r *RegisterRomctrl1Type) GetRomforcepu() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRomctrl1FieldRomforcepuMask) >> RegisterRomctrl1FieldRomforcepuShift)
}

// SetRomforcepu This field is used to power up internal ROM.
func (r *RegisterRomctrl1Type) SetRomforcepu(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRomctrl1FieldRomforcepuMask)|(uint32(value)<<RegisterRomctrl1FieldRomforcepuShift))
}

// RegisterSramctrl0Type System SRAM configuration register 0
type RegisterSramctrl0Type uint32

func (r *RegisterSramctrl0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSramctrl0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSramctrl0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSramctrl0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSramctrl0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSramctrl0FieldSramfoShift = 0
	RegisterSramctrl0FieldSramfoMask  = 0x3fffff
)

// GetSramfo This field is used to force on clock gate of internal SRAM.
func (r *RegisterSramctrl0Type) GetSramfo() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSramctrl0FieldSramfoMask) >> RegisterSramctrl0FieldSramfoShift)
}

// SetSramfo This field is used to force on clock gate of internal SRAM.
func (r *RegisterSramctrl0Type) SetSramfo(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramctrl0FieldSramfoMask)|(uint32(value)<<RegisterSramctrl0FieldSramfoShift))
}

// RegisterSramctrl1Type System SRAM configuration register 1
type RegisterSramctrl1Type uint32

func (r *RegisterSramctrl1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSramctrl1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSramctrl1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSramctrl1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSramctrl1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSramctrl1FieldSramforcepdShift = 0
	RegisterSramctrl1FieldSramforcepdMask  = 0x3fffff
)

// GetSramforcepd This field is used to power down internal SRAM.
func (r *RegisterSramctrl1Type) GetSramforcepd() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSramctrl1FieldSramforcepdMask) >> RegisterSramctrl1FieldSramforcepdShift)
}

// SetSramforcepd This field is used to power down internal SRAM.
func (r *RegisterSramctrl1Type) SetSramforcepd(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramctrl1FieldSramforcepdMask)|(uint32(value)<<RegisterSramctrl1FieldSramforcepdShift))
}

// RegisterCpupericlkenType CPU peripheral clock enable register
type RegisterCpupericlkenType uint32

func (r *RegisterCpupericlkenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpupericlkenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpupericlkenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpupericlkenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpupericlkenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpupericlkenFieldClkendedicatedgpioShift = 7
	RegisterCpupericlkenFieldClkendedicatedgpioMask  = 0x80
)

// GetClkendedicatedgpio Set this bit to enable clock of DEDICATED GPIO module.
func (r *RegisterCpupericlkenType) GetClkendedicatedgpio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpupericlkenFieldClkendedicatedgpioMask) != 0
}

// SetClkendedicatedgpio Set this bit to enable clock of DEDICATED GPIO module.
func (r *RegisterCpupericlkenType) SetClkendedicatedgpio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpupericlkenFieldClkendedicatedgpioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpupericlkenFieldClkendedicatedgpioMask)
	}
}

// RegisterCpuperirstenType CPU peripheral reset register
type RegisterCpuperirstenType uint32

func (r *RegisterCpuperirstenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuperirstenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuperirstenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuperirstenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuperirstenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuperirstenFieldRstendedicatedgpioShift = 7
	RegisterCpuperirstenFieldRstendedicatedgpioMask  = 0x80
)

// GetRstendedicatedgpio Set this bit to reset DEDICATED GPIO module.
func (r *RegisterCpuperirstenType) GetRstendedicatedgpio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuperirstenFieldRstendedicatedgpioMask) != 0
}

// SetRstendedicatedgpio Set this bit to reset DEDICATED GPIO module.
func (r *RegisterCpuperirstenType) SetRstendedicatedgpio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpuperirstenFieldRstendedicatedgpioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpuperirstenFieldRstendedicatedgpioMask)
	}
}

// RegisterCpuperconfType CPU peripheral clock configuration register
type RegisterCpuperconfType uint32

func (r *RegisterCpuperconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuperconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuperconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuperconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuperconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuperconfFieldCpuperiodselShift = 0
	RegisterCpuperconfFieldCpuperiodselMask  = 0x3
)

// GetCpuperiodsel This field is used to select the clock frequency of CPU or CPU period.
func (r *RegisterCpuperconfType) GetCpuperiodsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuperconfFieldCpuperiodselMask) >> RegisterCpuperconfFieldCpuperiodselShift)
}

// SetCpuperiodsel This field is used to select the clock frequency of CPU or CPU period.
func (r *RegisterCpuperconfType) SetCpuperiodsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuperconfFieldCpuperiodselMask)|(uint32(value)<<RegisterCpuperconfFieldCpuperiodselShift))
}

const (
	RegisterCpuperconfFieldPllfreqselShift = 2
	RegisterCpuperconfFieldPllfreqselMask  = 0x4
)

// GetPllfreqsel This field is used to select the PLL clock frequency based on CPU period.
func (r *RegisterCpuperconfType) GetPllfreqsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuperconfFieldPllfreqselMask) != 0
}

// SetPllfreqsel This field is used to select the PLL clock frequency based on CPU period.
func (r *RegisterCpuperconfType) SetPllfreqsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpuperconfFieldPllfreqselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpuperconfFieldPllfreqselMask)
	}
}

const (
	RegisterCpuperconfFieldCpuwaitmodeforceonShift = 3
	RegisterCpuperconfFieldCpuwaitmodeforceonMask  = 0x8
)

// GetCpuwaitmodeforceon Set this bit to force on CPU wait mode. In this mode, the clock gate of CPU is turned off until any interrupts happen. This mode could also be force on via WAITI instruction.
func (r *RegisterCpuperconfType) GetCpuwaitmodeforceon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuperconfFieldCpuwaitmodeforceonMask) != 0
}

// SetCpuwaitmodeforceon Set this bit to force on CPU wait mode. In this mode, the clock gate of CPU is turned off until any interrupts happen. This mode could also be force on via WAITI instruction.
func (r *RegisterCpuperconfType) SetCpuwaitmodeforceon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpuperconfFieldCpuwaitmodeforceonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpuperconfFieldCpuwaitmodeforceonMask)
	}
}

const (
	RegisterCpuperconfFieldCpuwaitidelaynumShift = 4
	RegisterCpuperconfFieldCpuwaitidelaynumMask  = 0xf0
)

// GetCpuwaitidelaynum Sets the number of delay cycles to enter CPU wait mode after a WAITI instruction.
func (r *RegisterCpuperconfType) GetCpuwaitidelaynum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuperconfFieldCpuwaitidelaynumMask) >> RegisterCpuperconfFieldCpuwaitidelaynumShift)
}

// SetCpuwaitidelaynum Sets the number of delay cycles to enter CPU wait mode after a WAITI instruction.
func (r *RegisterCpuperconfType) SetCpuwaitidelaynum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuperconfFieldCpuwaitidelaynumMask)|(uint32(value)<<RegisterCpuperconfFieldCpuwaitidelaynumShift))
}

// RegisterJtagctrl0Type JTAG configuration register 0
type RegisterJtagctrl0Type uint32

func (r *RegisterJtagctrl0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterJtagctrl0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterJtagctrl0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterJtagctrl0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterJtagctrl0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterJtagctrl0FieldCancelefusedisablejtagtemporary0Shift = 0
	RegisterJtagctrl0FieldCancelefusedisablejtagtemporary0Mask  = 0xffffffff
)

// SetCancelefusedisablejtagtemporary0 Stores the 0 to 31 bits of the 256 bits register used to cancel the temporary disable of eFuse to JTAG.
func (r *RegisterJtagctrl0Type) SetCancelefusedisablejtagtemporary0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterJtagctrl0FieldCancelefusedisablejtagtemporary0Mask)|(uint32(value)<<RegisterJtagctrl0FieldCancelefusedisablejtagtemporary0Shift))
}

// RegisterJtagctrl1Type JTAG configuration register 1
type RegisterJtagctrl1Type uint32

func (r *RegisterJtagctrl1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterJtagctrl1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterJtagctrl1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterJtagctrl1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterJtagctrl1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterJtagctrl1FieldCancelefusedisablejtagtemporary1Shift = 0
	RegisterJtagctrl1FieldCancelefusedisablejtagtemporary1Mask  = 0xffffffff
)

// SetCancelefusedisablejtagtemporary1 Stores the 32 to 63 bits of the 256 bits register used to cancel the temporary disable of eFuse to JTAG.
func (r *RegisterJtagctrl1Type) SetCancelefusedisablejtagtemporary1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterJtagctrl1FieldCancelefusedisablejtagtemporary1Mask)|(uint32(value)<<RegisterJtagctrl1FieldCancelefusedisablejtagtemporary1Shift))
}

// RegisterJtagctrl2Type JTAG configuration register 2
type RegisterJtagctrl2Type uint32

func (r *RegisterJtagctrl2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterJtagctrl2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterJtagctrl2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterJtagctrl2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterJtagctrl2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterJtagctrl2FieldCancelefusedisablejtagtemporary2Shift = 0
	RegisterJtagctrl2FieldCancelefusedisablejtagtemporary2Mask  = 0xffffffff
)

// SetCancelefusedisablejtagtemporary2 Stores the 64 to 95 bits of the 256 bits register used to cancel the temporary disable of eFuse to JTAG.
func (r *RegisterJtagctrl2Type) SetCancelefusedisablejtagtemporary2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterJtagctrl2FieldCancelefusedisablejtagtemporary2Mask)|(uint32(value)<<RegisterJtagctrl2FieldCancelefusedisablejtagtemporary2Shift))
}

// RegisterJtagctrl3Type JTAG configuration register 3
type RegisterJtagctrl3Type uint32

func (r *RegisterJtagctrl3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterJtagctrl3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterJtagctrl3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterJtagctrl3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterJtagctrl3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterJtagctrl3FieldCancelefusedisablejtagtemporary3Shift = 0
	RegisterJtagctrl3FieldCancelefusedisablejtagtemporary3Mask  = 0xffffffff
)

// SetCancelefusedisablejtagtemporary3 Stores the 96 to 127 bits of the 256 bits register used to cancel the temporary disable of eFuse to JTAG.
func (r *RegisterJtagctrl3Type) SetCancelefusedisablejtagtemporary3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterJtagctrl3FieldCancelefusedisablejtagtemporary3Mask)|(uint32(value)<<RegisterJtagctrl3FieldCancelefusedisablejtagtemporary3Shift))
}

// RegisterJtagctrl4Type JTAG configuration register 4
type RegisterJtagctrl4Type uint32

func (r *RegisterJtagctrl4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterJtagctrl4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterJtagctrl4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterJtagctrl4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterJtagctrl4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterJtagctrl4FieldCancelefusedisablejtagtemporary4Shift = 0
	RegisterJtagctrl4FieldCancelefusedisablejtagtemporary4Mask  = 0xffffffff
)

// SetCancelefusedisablejtagtemporary4 Stores the 128 to 159 bits of the 256 bits register used to cancel the temporary disable of eFuse to JTAG.
func (r *RegisterJtagctrl4Type) SetCancelefusedisablejtagtemporary4(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterJtagctrl4FieldCancelefusedisablejtagtemporary4Mask)|(uint32(value)<<RegisterJtagctrl4FieldCancelefusedisablejtagtemporary4Shift))
}

// RegisterJtagctrl5Type JTAG configuration register 5
type RegisterJtagctrl5Type uint32

func (r *RegisterJtagctrl5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterJtagctrl5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterJtagctrl5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterJtagctrl5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterJtagctrl5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterJtagctrl5FieldCancelefusedisablejtagtemporary5Shift = 0
	RegisterJtagctrl5FieldCancelefusedisablejtagtemporary5Mask  = 0xffffffff
)

// SetCancelefusedisablejtagtemporary5 Stores the 160 to 191 bits of the 256 bits register used to cancel the temporary disable of eFuse to JTAG.
func (r *RegisterJtagctrl5Type) SetCancelefusedisablejtagtemporary5(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterJtagctrl5FieldCancelefusedisablejtagtemporary5Mask)|(uint32(value)<<RegisterJtagctrl5FieldCancelefusedisablejtagtemporary5Shift))
}

// RegisterJtagctrl6Type JTAG configuration register 6
type RegisterJtagctrl6Type uint32

func (r *RegisterJtagctrl6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterJtagctrl6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterJtagctrl6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterJtagctrl6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterJtagctrl6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterJtagctrl6FieldCancelefusedisablejtagtemporary6Shift = 0
	RegisterJtagctrl6FieldCancelefusedisablejtagtemporary6Mask  = 0xffffffff
)

// SetCancelefusedisablejtagtemporary6 Stores the 192 to 223 bits of the 256 bits register used to cancel the temporary disable of eFuse to JTAG.
func (r *RegisterJtagctrl6Type) SetCancelefusedisablejtagtemporary6(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterJtagctrl6FieldCancelefusedisablejtagtemporary6Mask)|(uint32(value)<<RegisterJtagctrl6FieldCancelefusedisablejtagtemporary6Shift))
}

// RegisterJtagctrl7Type JTAG configuration register 7
type RegisterJtagctrl7Type uint32

func (r *RegisterJtagctrl7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterJtagctrl7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterJtagctrl7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterJtagctrl7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterJtagctrl7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterJtagctrl7FieldCancelefusedisablejtagtemporary7Shift = 0
	RegisterJtagctrl7FieldCancelefusedisablejtagtemporary7Mask  = 0xffffffff
)

// SetCancelefusedisablejtagtemporary7 Stores the 0 to 224 bits of the 255 bits register used to cancel the temporary disable of eFuse to JTAG.
func (r *RegisterJtagctrl7Type) SetCancelefusedisablejtagtemporary7(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterJtagctrl7FieldCancelefusedisablejtagtemporary7Mask)|(uint32(value)<<RegisterJtagctrl7FieldCancelefusedisablejtagtemporary7Shift))
}

// RegisterMempdmaskType Memory power-related controlling register (under low-sleep)
type RegisterMempdmaskType uint32

func (r *RegisterMempdmaskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMempdmaskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMempdmaskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMempdmaskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMempdmaskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMempdmaskFieldLslpmempdmaskShift = 0
	RegisterMempdmaskFieldLslpmempdmaskMask  = 0x1
)

// GetLslpmempdmask Set this bit to allow the memory to work as usual when the chip enters the light-sleep state.
func (r *RegisterMempdmaskType) GetLslpmempdmask() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMempdmaskFieldLslpmempdmaskMask) != 0
}

// SetLslpmempdmask Set this bit to allow the memory to work as usual when the chip enters the light-sleep state.
func (r *RegisterMempdmaskType) SetLslpmempdmask(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMempdmaskFieldLslpmempdmaskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMempdmaskFieldLslpmempdmaskMask)
	}
}

// RegisterPeripclken0Type System peripheral clock (for hardware accelerators) enable register
type RegisterPeripclken0Type uint32

func (r *RegisterPeripclken0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPeripclken0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPeripclken0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPeripclken0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPeripclken0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPeripclken0FieldTimersclkenShift = 0
	RegisterPeripclken0FieldTimersclkenMask  = 0x1
)

// GetTimersclken Set this bit to enable clock of timers.
func (r *RegisterPeripclken0Type) GetTimersclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldTimersclkenMask) != 0
}

// SetTimersclken Set this bit to enable clock of timers.
func (r *RegisterPeripclken0Type) SetTimersclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldTimersclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldTimersclkenMask)
	}
}

const (
	RegisterPeripclken0FieldSpi01clkenShift = 1
	RegisterPeripclken0FieldSpi01clkenMask  = 0x2
)

// GetSpi01clken Set this bit to enable clock of SPI0 and SPI1.
func (r *RegisterPeripclken0Type) GetSpi01clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldSpi01clkenMask) != 0
}

// SetSpi01clken Set this bit to enable clock of SPI0 and SPI1.
func (r *RegisterPeripclken0Type) SetSpi01clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldSpi01clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldSpi01clkenMask)
	}
}

const (
	RegisterPeripclken0FieldUartclkenShift = 2
	RegisterPeripclken0FieldUartclkenMask  = 0x4
)

// GetUartclken Set this bit to enable clock of UART0.
func (r *RegisterPeripclken0Type) GetUartclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldUartclkenMask) != 0
}

// SetUartclken Set this bit to enable clock of UART0.
func (r *RegisterPeripclken0Type) SetUartclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldUartclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldUartclkenMask)
	}
}

const (
	RegisterPeripclken0FieldWdgclkenShift = 3
	RegisterPeripclken0FieldWdgclkenMask  = 0x8
)

// GetWdgclken Set this bit to enable clock of WDG.
func (r *RegisterPeripclken0Type) GetWdgclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldWdgclkenMask) != 0
}

// SetWdgclken Set this bit to enable clock of WDG.
func (r *RegisterPeripclken0Type) SetWdgclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldWdgclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldWdgclkenMask)
	}
}

const (
	RegisterPeripclken0FieldI2s0clkenShift = 4
	RegisterPeripclken0FieldI2s0clkenMask  = 0x10
)

// GetI2s0clken Set this bit to enable clock of I2S0.
func (r *RegisterPeripclken0Type) GetI2s0clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldI2s0clkenMask) != 0
}

// SetI2s0clken Set this bit to enable clock of I2S0.
func (r *RegisterPeripclken0Type) SetI2s0clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldI2s0clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldI2s0clkenMask)
	}
}

const (
	RegisterPeripclken0FieldUart1clkenShift = 5
	RegisterPeripclken0FieldUart1clkenMask  = 0x20
)

// GetUart1clken Set this bit to enable clock of UART1.
func (r *RegisterPeripclken0Type) GetUart1clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldUart1clkenMask) != 0
}

// SetUart1clken Set this bit to enable clock of UART1.
func (r *RegisterPeripclken0Type) SetUart1clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldUart1clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldUart1clkenMask)
	}
}

const (
	RegisterPeripclken0FieldSpi2clkenShift = 6
	RegisterPeripclken0FieldSpi2clkenMask  = 0x40
)

// GetSpi2clken Set this bit to enable clock of SPI2.
func (r *RegisterPeripclken0Type) GetSpi2clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldSpi2clkenMask) != 0
}

// SetSpi2clken Set this bit to enable clock of SPI2.
func (r *RegisterPeripclken0Type) SetSpi2clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldSpi2clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldSpi2clkenMask)
	}
}

const (
	RegisterPeripclken0FieldI2cext0clkenShift = 7
	RegisterPeripclken0FieldI2cext0clkenMask  = 0x80
)

// GetI2cext0clken Set this bit to enable clock of I2C EXT0.
func (r *RegisterPeripclken0Type) GetI2cext0clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldI2cext0clkenMask) != 0
}

// SetI2cext0clken Set this bit to enable clock of I2C EXT0.
func (r *RegisterPeripclken0Type) SetI2cext0clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldI2cext0clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldI2cext0clkenMask)
	}
}

const (
	RegisterPeripclken0FieldUhci0clkenShift = 8
	RegisterPeripclken0FieldUhci0clkenMask  = 0x100
)

// GetUhci0clken Set this bit to enable clock of UHCI0.
func (r *RegisterPeripclken0Type) GetUhci0clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldUhci0clkenMask) != 0
}

// SetUhci0clken Set this bit to enable clock of UHCI0.
func (r *RegisterPeripclken0Type) SetUhci0clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldUhci0clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldUhci0clkenMask)
	}
}

const (
	RegisterPeripclken0FieldRmtclkenShift = 9
	RegisterPeripclken0FieldRmtclkenMask  = 0x200
)

// GetRmtclken Set this bit to enable clock of remote controller.
func (r *RegisterPeripclken0Type) GetRmtclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldRmtclkenMask) != 0
}

// SetRmtclken Set this bit to enable clock of remote controller.
func (r *RegisterPeripclken0Type) SetRmtclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldRmtclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldRmtclkenMask)
	}
}

const (
	RegisterPeripclken0FieldPcntclkenShift = 10
	RegisterPeripclken0FieldPcntclkenMask  = 0x400
)

// GetPcntclken Set this bit to enable clock of pulse count.
func (r *RegisterPeripclken0Type) GetPcntclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldPcntclkenMask) != 0
}

// SetPcntclken Set this bit to enable clock of pulse count.
func (r *RegisterPeripclken0Type) SetPcntclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldPcntclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldPcntclkenMask)
	}
}

const (
	RegisterPeripclken0FieldLedcclkenShift = 11
	RegisterPeripclken0FieldLedcclkenMask  = 0x800
)

// GetLedcclken Set this bit to enable clock of LED PWM.
func (r *RegisterPeripclken0Type) GetLedcclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldLedcclkenMask) != 0
}

// SetLedcclken Set this bit to enable clock of LED PWM.
func (r *RegisterPeripclken0Type) SetLedcclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldLedcclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldLedcclkenMask)
	}
}

const (
	RegisterPeripclken0FieldUhci1clkenShift = 12
	RegisterPeripclken0FieldUhci1clkenMask  = 0x1000
)

// GetUhci1clken Set this bit to enable clock of UHCI1.
func (r *RegisterPeripclken0Type) GetUhci1clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldUhci1clkenMask) != 0
}

// SetUhci1clken Set this bit to enable clock of UHCI1.
func (r *RegisterPeripclken0Type) SetUhci1clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldUhci1clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldUhci1clkenMask)
	}
}

const (
	RegisterPeripclken0FieldTimergroupclkenShift = 13
	RegisterPeripclken0FieldTimergroupclkenMask  = 0x2000
)

// GetTimergroupclken Set this bit to enable clock of timer group0.
func (r *RegisterPeripclken0Type) GetTimergroupclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldTimergroupclkenMask) != 0
}

// SetTimergroupclken Set this bit to enable clock of timer group0.
func (r *RegisterPeripclken0Type) SetTimergroupclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldTimergroupclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldTimergroupclkenMask)
	}
}

const (
	RegisterPeripclken0FieldEfuseclkenShift = 14
	RegisterPeripclken0FieldEfuseclkenMask  = 0x4000
)

// GetEfuseclken Set this bit to enable clock of eFuse.
func (r *RegisterPeripclken0Type) GetEfuseclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldEfuseclkenMask) != 0
}

// SetEfuseclken Set this bit to enable clock of eFuse.
func (r *RegisterPeripclken0Type) SetEfuseclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldEfuseclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldEfuseclkenMask)
	}
}

const (
	RegisterPeripclken0FieldTimergroup1clkenShift = 15
	RegisterPeripclken0FieldTimergroup1clkenMask  = 0x8000
)

// GetTimergroup1clken Set this bit to enable clock of timer group1.
func (r *RegisterPeripclken0Type) GetTimergroup1clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldTimergroup1clkenMask) != 0
}

// SetTimergroup1clken Set this bit to enable clock of timer group1.
func (r *RegisterPeripclken0Type) SetTimergroup1clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldTimergroup1clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldTimergroup1clkenMask)
	}
}

const (
	RegisterPeripclken0FieldSpi3clkenShift = 16
	RegisterPeripclken0FieldSpi3clkenMask  = 0x10000
)

// GetSpi3clken Set this bit to enable clock of SPI3.
func (r *RegisterPeripclken0Type) GetSpi3clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldSpi3clkenMask) != 0
}

// SetSpi3clken Set this bit to enable clock of SPI3.
func (r *RegisterPeripclken0Type) SetSpi3clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldSpi3clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldSpi3clkenMask)
	}
}

const (
	RegisterPeripclken0FieldPwm0clkenShift = 17
	RegisterPeripclken0FieldPwm0clkenMask  = 0x20000
)

// GetPwm0clken Set this bit to enable clock of PWM0.
func (r *RegisterPeripclken0Type) GetPwm0clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldPwm0clkenMask) != 0
}

// SetPwm0clken Set this bit to enable clock of PWM0.
func (r *RegisterPeripclken0Type) SetPwm0clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldPwm0clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldPwm0clkenMask)
	}
}

const (
	RegisterPeripclken0FieldI2cext1clkenShift = 18
	RegisterPeripclken0FieldI2cext1clkenMask  = 0x40000
)

// GetI2cext1clken Set this bit to enable clock of I2C EXT1.
func (r *RegisterPeripclken0Type) GetI2cext1clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldI2cext1clkenMask) != 0
}

// SetI2cext1clken Set this bit to enable clock of I2C EXT1.
func (r *RegisterPeripclken0Type) SetI2cext1clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldI2cext1clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldI2cext1clkenMask)
	}
}

const (
	RegisterPeripclken0FieldTwaiclkenShift = 19
	RegisterPeripclken0FieldTwaiclkenMask  = 0x80000
)

// GetTwaiclken Set this bit to enable clock of CAN.
func (r *RegisterPeripclken0Type) GetTwaiclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldTwaiclkenMask) != 0
}

// SetTwaiclken Set this bit to enable clock of CAN.
func (r *RegisterPeripclken0Type) SetTwaiclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldTwaiclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldTwaiclkenMask)
	}
}

const (
	RegisterPeripclken0FieldPwm1clkenShift = 20
	RegisterPeripclken0FieldPwm1clkenMask  = 0x100000
)

// GetPwm1clken Set this bit to enable clock of PWM1.
func (r *RegisterPeripclken0Type) GetPwm1clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldPwm1clkenMask) != 0
}

// SetPwm1clken Set this bit to enable clock of PWM1.
func (r *RegisterPeripclken0Type) SetPwm1clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldPwm1clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldPwm1clkenMask)
	}
}

const (
	RegisterPeripclken0FieldI2s1clkenShift = 21
	RegisterPeripclken0FieldI2s1clkenMask  = 0x200000
)

// GetI2s1clken Set this bit to enable clock of I2S1.
func (r *RegisterPeripclken0Type) GetI2s1clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldI2s1clkenMask) != 0
}

// SetI2s1clken Set this bit to enable clock of I2S1.
func (r *RegisterPeripclken0Type) SetI2s1clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldI2s1clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldI2s1clkenMask)
	}
}

const (
	RegisterPeripclken0FieldSpi2dmaclkenShift = 22
	RegisterPeripclken0FieldSpi2dmaclkenMask  = 0x400000
)

// GetSpi2dmaclken Set this bit to enable clock of SPI2 DMA.
func (r *RegisterPeripclken0Type) GetSpi2dmaclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldSpi2dmaclkenMask) != 0
}

// SetSpi2dmaclken Set this bit to enable clock of SPI2 DMA.
func (r *RegisterPeripclken0Type) SetSpi2dmaclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldSpi2dmaclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldSpi2dmaclkenMask)
	}
}

const (
	RegisterPeripclken0FieldUsbclkenShift = 23
	RegisterPeripclken0FieldUsbclkenMask  = 0x800000
)

// GetUsbclken Set this bit to enable clock of USB.
func (r *RegisterPeripclken0Type) GetUsbclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldUsbclkenMask) != 0
}

// SetUsbclken Set this bit to enable clock of USB.
func (r *RegisterPeripclken0Type) SetUsbclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldUsbclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldUsbclkenMask)
	}
}

const (
	RegisterPeripclken0FieldUartmemclkenShift = 24
	RegisterPeripclken0FieldUartmemclkenMask  = 0x1000000
)

// GetUartmemclken Set this bit to enable clock of UART memory.
func (r *RegisterPeripclken0Type) GetUartmemclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldUartmemclkenMask) != 0
}

// SetUartmemclken Set this bit to enable clock of UART memory.
func (r *RegisterPeripclken0Type) SetUartmemclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldUartmemclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldUartmemclkenMask)
	}
}

const (
	RegisterPeripclken0FieldPwm2clkenShift = 25
	RegisterPeripclken0FieldPwm2clkenMask  = 0x2000000
)

// GetPwm2clken Set this bit to enable clock of PWM2.
func (r *RegisterPeripclken0Type) GetPwm2clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldPwm2clkenMask) != 0
}

// SetPwm2clken Set this bit to enable clock of PWM2.
func (r *RegisterPeripclken0Type) SetPwm2clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldPwm2clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldPwm2clkenMask)
	}
}

const (
	RegisterPeripclken0FieldPwm3clkenShift = 26
	RegisterPeripclken0FieldPwm3clkenMask  = 0x4000000
)

// GetPwm3clken Set this bit to enable clock of PWM3.
func (r *RegisterPeripclken0Type) GetPwm3clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldPwm3clkenMask) != 0
}

// SetPwm3clken Set this bit to enable clock of PWM3.
func (r *RegisterPeripclken0Type) SetPwm3clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldPwm3clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldPwm3clkenMask)
	}
}

const (
	RegisterPeripclken0FieldSpi3dmaclkenShift = 27
	RegisterPeripclken0FieldSpi3dmaclkenMask  = 0x8000000
)

// GetSpi3dmaclken Set this bit to enable clock of SPI3 DMA.
func (r *RegisterPeripclken0Type) GetSpi3dmaclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldSpi3dmaclkenMask) != 0
}

// SetSpi3dmaclken Set this bit to enable clock of SPI3 DMA.
func (r *RegisterPeripclken0Type) SetSpi3dmaclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldSpi3dmaclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldSpi3dmaclkenMask)
	}
}

const (
	RegisterPeripclken0FieldApbsaradcclkenShift = 28
	RegisterPeripclken0FieldApbsaradcclkenMask  = 0x10000000
)

// GetApbsaradcclken Set this bit to enable clock of SAR ADC.
func (r *RegisterPeripclken0Type) GetApbsaradcclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldApbsaradcclkenMask) != 0
}

// SetApbsaradcclken Set this bit to enable clock of SAR ADC.
func (r *RegisterPeripclken0Type) SetApbsaradcclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldApbsaradcclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldApbsaradcclkenMask)
	}
}

const (
	RegisterPeripclken0FieldSystimerclkenShift = 29
	RegisterPeripclken0FieldSystimerclkenMask  = 0x20000000
)

// GetSystimerclken Set this bit to enable clock of system timer.
func (r *RegisterPeripclken0Type) GetSystimerclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldSystimerclkenMask) != 0
}

// SetSystimerclken Set this bit to enable clock of system timer.
func (r *RegisterPeripclken0Type) SetSystimerclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldSystimerclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldSystimerclkenMask)
	}
}

const (
	RegisterPeripclken0FieldAdc2arbclkenShift = 30
	RegisterPeripclken0FieldAdc2arbclkenMask  = 0x40000000
)

// GetAdc2arbclken Set this bit to enable clock of aribiter of ADC2.
func (r *RegisterPeripclken0Type) GetAdc2arbclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldAdc2arbclkenMask) != 0
}

// SetAdc2arbclken Set this bit to enable clock of aribiter of ADC2.
func (r *RegisterPeripclken0Type) SetAdc2arbclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldAdc2arbclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldAdc2arbclkenMask)
	}
}

const (
	RegisterPeripclken0FieldSpi4clkenShift = 31
	RegisterPeripclken0FieldSpi4clkenMask  = 0x80000000
)

// GetSpi4clken Set this bit to enable clock of SPI4.
func (r *RegisterPeripclken0Type) GetSpi4clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken0FieldSpi4clkenMask) != 0
}

// SetSpi4clken Set this bit to enable clock of SPI4.
func (r *RegisterPeripclken0Type) SetSpi4clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken0FieldSpi4clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken0FieldSpi4clkenMask)
	}
}

// RegisterPeripclken1Type System peripheral clock (for hardware accelerators) enable register 1
type RegisterPeripclken1Type uint32

func (r *RegisterPeripclken1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPeripclken1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPeripclken1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPeripclken1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPeripclken1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPeripclken1FieldCryptoaesclkenShift = 1
	RegisterPeripclken1FieldCryptoaesclkenMask  = 0x2
)

// GetCryptoaesclken Set this bit to enable clock of cryptography AES.
func (r *RegisterPeripclken1Type) GetCryptoaesclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken1FieldCryptoaesclkenMask) != 0
}

// SetCryptoaesclken Set this bit to enable clock of cryptography AES.
func (r *RegisterPeripclken1Type) SetCryptoaesclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken1FieldCryptoaesclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken1FieldCryptoaesclkenMask)
	}
}

const (
	RegisterPeripclken1FieldCryptoshaclkenShift = 2
	RegisterPeripclken1FieldCryptoshaclkenMask  = 0x4
)

// GetCryptoshaclken Set this bit to enable clock of cryptography SHA.
func (r *RegisterPeripclken1Type) GetCryptoshaclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken1FieldCryptoshaclkenMask) != 0
}

// SetCryptoshaclken Set this bit to enable clock of cryptography SHA.
func (r *RegisterPeripclken1Type) SetCryptoshaclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken1FieldCryptoshaclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken1FieldCryptoshaclkenMask)
	}
}

const (
	RegisterPeripclken1FieldCryptorsaclkenShift = 3
	RegisterPeripclken1FieldCryptorsaclkenMask  = 0x8
)

// GetCryptorsaclken Set this bit to enable clock of cryptography RSA.
func (r *RegisterPeripclken1Type) GetCryptorsaclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken1FieldCryptorsaclkenMask) != 0
}

// SetCryptorsaclken Set this bit to enable clock of cryptography RSA.
func (r *RegisterPeripclken1Type) SetCryptorsaclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken1FieldCryptorsaclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken1FieldCryptorsaclkenMask)
	}
}

const (
	RegisterPeripclken1FieldCryptodsclkenShift = 4
	RegisterPeripclken1FieldCryptodsclkenMask  = 0x10
)

// GetCryptodsclken Set this bit to enable clock of cryptography Digital Signature.
func (r *RegisterPeripclken1Type) GetCryptodsclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken1FieldCryptodsclkenMask) != 0
}

// SetCryptodsclken Set this bit to enable clock of cryptography Digital Signature.
func (r *RegisterPeripclken1Type) SetCryptodsclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken1FieldCryptodsclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken1FieldCryptodsclkenMask)
	}
}

const (
	RegisterPeripclken1FieldCryptohmacclkenShift = 5
	RegisterPeripclken1FieldCryptohmacclkenMask  = 0x20
)

// GetCryptohmacclken Set this bit to enable clock of cryptography HMAC.
func (r *RegisterPeripclken1Type) GetCryptohmacclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken1FieldCryptohmacclkenMask) != 0
}

// SetCryptohmacclken Set this bit to enable clock of cryptography HMAC.
func (r *RegisterPeripclken1Type) SetCryptohmacclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken1FieldCryptohmacclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken1FieldCryptohmacclkenMask)
	}
}

const (
	RegisterPeripclken1FieldCryptodmaclkenShift = 6
	RegisterPeripclken1FieldCryptodmaclkenMask  = 0x40
)

// GetCryptodmaclken Set this bit to enable clock of cryptography DMA.
func (r *RegisterPeripclken1Type) GetCryptodmaclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclken1FieldCryptodmaclkenMask) != 0
}

// SetCryptodmaclken Set this bit to enable clock of cryptography DMA.
func (r *RegisterPeripclken1Type) SetCryptodmaclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclken1FieldCryptodmaclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclken1FieldCryptodmaclkenMask)
	}
}

// RegisterPeriprsten0Type System peripheral (hardware accelerators) reset register 0
type RegisterPeriprsten0Type uint32

func (r *RegisterPeriprsten0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPeriprsten0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPeriprsten0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPeriprsten0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPeriprsten0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPeriprsten0FieldTimersrstShift = 0
	RegisterPeriprsten0FieldTimersrstMask  = 0x1
)

// GetTimersrst Set this bit to reset timers.
func (r *RegisterPeriprsten0Type) GetTimersrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldTimersrstMask) != 0
}

// SetTimersrst Set this bit to reset timers.
func (r *RegisterPeriprsten0Type) SetTimersrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldTimersrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldTimersrstMask)
	}
}

const (
	RegisterPeriprsten0FieldSpi01rstShift = 1
	RegisterPeriprsten0FieldSpi01rstMask  = 0x2
)

// GetSpi01rst Set this bit to reset SPI0 and SPI1.
func (r *RegisterPeriprsten0Type) GetSpi01rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldSpi01rstMask) != 0
}

// SetSpi01rst Set this bit to reset SPI0 and SPI1.
func (r *RegisterPeriprsten0Type) SetSpi01rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldSpi01rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldSpi01rstMask)
	}
}

const (
	RegisterPeriprsten0FieldUartrstShift = 2
	RegisterPeriprsten0FieldUartrstMask  = 0x4
)

// GetUartrst Set this bit to reset UART0.
func (r *RegisterPeriprsten0Type) GetUartrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldUartrstMask) != 0
}

// SetUartrst Set this bit to reset UART0.
func (r *RegisterPeriprsten0Type) SetUartrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldUartrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldUartrstMask)
	}
}

const (
	RegisterPeriprsten0FieldWdgrstShift = 3
	RegisterPeriprsten0FieldWdgrstMask  = 0x8
)

// GetWdgrst Set this bit to reset WDG.
func (r *RegisterPeriprsten0Type) GetWdgrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldWdgrstMask) != 0
}

// SetWdgrst Set this bit to reset WDG.
func (r *RegisterPeriprsten0Type) SetWdgrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldWdgrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldWdgrstMask)
	}
}

const (
	RegisterPeriprsten0FieldI2s0rstShift = 4
	RegisterPeriprsten0FieldI2s0rstMask  = 0x10
)

// GetI2s0rst Set this bit to reset I2S0.
func (r *RegisterPeriprsten0Type) GetI2s0rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldI2s0rstMask) != 0
}

// SetI2s0rst Set this bit to reset I2S0.
func (r *RegisterPeriprsten0Type) SetI2s0rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldI2s0rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldI2s0rstMask)
	}
}

const (
	RegisterPeriprsten0FieldUart1rstShift = 5
	RegisterPeriprsten0FieldUart1rstMask  = 0x20
)

// GetUart1rst Set this bit to reset UART1.
func (r *RegisterPeriprsten0Type) GetUart1rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldUart1rstMask) != 0
}

// SetUart1rst Set this bit to reset UART1.
func (r *RegisterPeriprsten0Type) SetUart1rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldUart1rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldUart1rstMask)
	}
}

const (
	RegisterPeriprsten0FieldSpi2rstShift = 6
	RegisterPeriprsten0FieldSpi2rstMask  = 0x40
)

// GetSpi2rst Set this bit to reset SPI2.
func (r *RegisterPeriprsten0Type) GetSpi2rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldSpi2rstMask) != 0
}

// SetSpi2rst Set this bit to reset SPI2.
func (r *RegisterPeriprsten0Type) SetSpi2rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldSpi2rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldSpi2rstMask)
	}
}

const (
	RegisterPeriprsten0FieldI2cext0rstShift = 7
	RegisterPeriprsten0FieldI2cext0rstMask  = 0x80
)

// GetI2cext0rst Set this bit to reset I2C EXT0.
func (r *RegisterPeriprsten0Type) GetI2cext0rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldI2cext0rstMask) != 0
}

// SetI2cext0rst Set this bit to reset I2C EXT0.
func (r *RegisterPeriprsten0Type) SetI2cext0rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldI2cext0rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldI2cext0rstMask)
	}
}

const (
	RegisterPeriprsten0FieldUhci0rstShift = 8
	RegisterPeriprsten0FieldUhci0rstMask  = 0x100
)

// GetUhci0rst Set this bit to reset UHCI0.
func (r *RegisterPeriprsten0Type) GetUhci0rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldUhci0rstMask) != 0
}

// SetUhci0rst Set this bit to reset UHCI0.
func (r *RegisterPeriprsten0Type) SetUhci0rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldUhci0rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldUhci0rstMask)
	}
}

const (
	RegisterPeriprsten0FieldRmtrstShift = 9
	RegisterPeriprsten0FieldRmtrstMask  = 0x200
)

// GetRmtrst Set this bit to reset remote controller.
func (r *RegisterPeriprsten0Type) GetRmtrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldRmtrstMask) != 0
}

// SetRmtrst Set this bit to reset remote controller.
func (r *RegisterPeriprsten0Type) SetRmtrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldRmtrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldRmtrstMask)
	}
}

const (
	RegisterPeriprsten0FieldPcntrstShift = 10
	RegisterPeriprsten0FieldPcntrstMask  = 0x400
)

// GetPcntrst Set this bit to reset pulse count.
func (r *RegisterPeriprsten0Type) GetPcntrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldPcntrstMask) != 0
}

// SetPcntrst Set this bit to reset pulse count.
func (r *RegisterPeriprsten0Type) SetPcntrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldPcntrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldPcntrstMask)
	}
}

const (
	RegisterPeriprsten0FieldLedcrstShift = 11
	RegisterPeriprsten0FieldLedcrstMask  = 0x800
)

// GetLedcrst Set this bit to reset LED PWM.
func (r *RegisterPeriprsten0Type) GetLedcrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldLedcrstMask) != 0
}

// SetLedcrst Set this bit to reset LED PWM.
func (r *RegisterPeriprsten0Type) SetLedcrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldLedcrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldLedcrstMask)
	}
}

const (
	RegisterPeriprsten0FieldUhci1rstShift = 12
	RegisterPeriprsten0FieldUhci1rstMask  = 0x1000
)

// GetUhci1rst Set this bit to reset UHCI1.
func (r *RegisterPeriprsten0Type) GetUhci1rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldUhci1rstMask) != 0
}

// SetUhci1rst Set this bit to reset UHCI1.
func (r *RegisterPeriprsten0Type) SetUhci1rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldUhci1rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldUhci1rstMask)
	}
}

const (
	RegisterPeriprsten0FieldTimergrouprstShift = 13
	RegisterPeriprsten0FieldTimergrouprstMask  = 0x2000
)

// GetTimergrouprst Set this bit to reset timer group0.
func (r *RegisterPeriprsten0Type) GetTimergrouprst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldTimergrouprstMask) != 0
}

// SetTimergrouprst Set this bit to reset timer group0.
func (r *RegisterPeriprsten0Type) SetTimergrouprst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldTimergrouprstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldTimergrouprstMask)
	}
}

const (
	RegisterPeriprsten0FieldEfuserstShift = 14
	RegisterPeriprsten0FieldEfuserstMask  = 0x4000
)

// GetEfuserst Set this bit to reset eFuse.
func (r *RegisterPeriprsten0Type) GetEfuserst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldEfuserstMask) != 0
}

// SetEfuserst Set this bit to reset eFuse.
func (r *RegisterPeriprsten0Type) SetEfuserst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldEfuserstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldEfuserstMask)
	}
}

const (
	RegisterPeriprsten0FieldTimergroup1rstShift = 15
	RegisterPeriprsten0FieldTimergroup1rstMask  = 0x8000
)

// GetTimergroup1rst Set this bit to reset timer group1.
func (r *RegisterPeriprsten0Type) GetTimergroup1rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldTimergroup1rstMask) != 0
}

// SetTimergroup1rst Set this bit to reset timer group1.
func (r *RegisterPeriprsten0Type) SetTimergroup1rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldTimergroup1rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldTimergroup1rstMask)
	}
}

const (
	RegisterPeriprsten0FieldSpi3rstShift = 16
	RegisterPeriprsten0FieldSpi3rstMask  = 0x10000
)

// GetSpi3rst Set this bit to reset SPI3.
func (r *RegisterPeriprsten0Type) GetSpi3rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldSpi3rstMask) != 0
}

// SetSpi3rst Set this bit to reset SPI3.
func (r *RegisterPeriprsten0Type) SetSpi3rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldSpi3rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldSpi3rstMask)
	}
}

const (
	RegisterPeriprsten0FieldPwm0rstShift = 17
	RegisterPeriprsten0FieldPwm0rstMask  = 0x20000
)

// GetPwm0rst Set this bit to reset PWM0.
func (r *RegisterPeriprsten0Type) GetPwm0rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldPwm0rstMask) != 0
}

// SetPwm0rst Set this bit to reset PWM0.
func (r *RegisterPeriprsten0Type) SetPwm0rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldPwm0rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldPwm0rstMask)
	}
}

const (
	RegisterPeriprsten0FieldI2cext1rstShift = 18
	RegisterPeriprsten0FieldI2cext1rstMask  = 0x40000
)

// GetI2cext1rst Set this bit to reset I2C EXT1.
func (r *RegisterPeriprsten0Type) GetI2cext1rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldI2cext1rstMask) != 0
}

// SetI2cext1rst Set this bit to reset I2C EXT1.
func (r *RegisterPeriprsten0Type) SetI2cext1rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldI2cext1rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldI2cext1rstMask)
	}
}

const (
	RegisterPeriprsten0FieldTwairstShift = 19
	RegisterPeriprsten0FieldTwairstMask  = 0x80000
)

// GetTwairst Set this bit to reset CAN.
func (r *RegisterPeriprsten0Type) GetTwairst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldTwairstMask) != 0
}

// SetTwairst Set this bit to reset CAN.
func (r *RegisterPeriprsten0Type) SetTwairst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldTwairstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldTwairstMask)
	}
}

const (
	RegisterPeriprsten0FieldPwm1rstShift = 20
	RegisterPeriprsten0FieldPwm1rstMask  = 0x100000
)

// GetPwm1rst Set this bit to reset PWM1.
func (r *RegisterPeriprsten0Type) GetPwm1rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldPwm1rstMask) != 0
}

// SetPwm1rst Set this bit to reset PWM1.
func (r *RegisterPeriprsten0Type) SetPwm1rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldPwm1rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldPwm1rstMask)
	}
}

const (
	RegisterPeriprsten0FieldI2s1rstShift = 21
	RegisterPeriprsten0FieldI2s1rstMask  = 0x200000
)

// GetI2s1rst Set this bit to reset I2S1.
func (r *RegisterPeriprsten0Type) GetI2s1rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldI2s1rstMask) != 0
}

// SetI2s1rst Set this bit to reset I2S1.
func (r *RegisterPeriprsten0Type) SetI2s1rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldI2s1rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldI2s1rstMask)
	}
}

const (
	RegisterPeriprsten0FieldSpi2dmarstShift = 22
	RegisterPeriprsten0FieldSpi2dmarstMask  = 0x400000
)

// GetSpi2dmarst Set this bit to reset SPI2 DMA.
func (r *RegisterPeriprsten0Type) GetSpi2dmarst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldSpi2dmarstMask) != 0
}

// SetSpi2dmarst Set this bit to reset SPI2 DMA.
func (r *RegisterPeriprsten0Type) SetSpi2dmarst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldSpi2dmarstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldSpi2dmarstMask)
	}
}

const (
	RegisterPeriprsten0FieldUsbrstShift = 23
	RegisterPeriprsten0FieldUsbrstMask  = 0x800000
)

// GetUsbrst Set this bit to reset USB.
func (r *RegisterPeriprsten0Type) GetUsbrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldUsbrstMask) != 0
}

// SetUsbrst Set this bit to reset USB.
func (r *RegisterPeriprsten0Type) SetUsbrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldUsbrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldUsbrstMask)
	}
}

const (
	RegisterPeriprsten0FieldUartmemrstShift = 24
	RegisterPeriprsten0FieldUartmemrstMask  = 0x1000000
)

// GetUartmemrst Set this bit to reset UART memory.
func (r *RegisterPeriprsten0Type) GetUartmemrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldUartmemrstMask) != 0
}

// SetUartmemrst Set this bit to reset UART memory.
func (r *RegisterPeriprsten0Type) SetUartmemrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldUartmemrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldUartmemrstMask)
	}
}

const (
	RegisterPeriprsten0FieldPwm2rstShift = 25
	RegisterPeriprsten0FieldPwm2rstMask  = 0x2000000
)

// GetPwm2rst Set this bit to reset PWM2.
func (r *RegisterPeriprsten0Type) GetPwm2rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldPwm2rstMask) != 0
}

// SetPwm2rst Set this bit to reset PWM2.
func (r *RegisterPeriprsten0Type) SetPwm2rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldPwm2rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldPwm2rstMask)
	}
}

const (
	RegisterPeriprsten0FieldPwm3rstShift = 26
	RegisterPeriprsten0FieldPwm3rstMask  = 0x4000000
)

// GetPwm3rst Set this bit to reset PWM3.
func (r *RegisterPeriprsten0Type) GetPwm3rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldPwm3rstMask) != 0
}

// SetPwm3rst Set this bit to reset PWM3.
func (r *RegisterPeriprsten0Type) SetPwm3rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldPwm3rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldPwm3rstMask)
	}
}

const (
	RegisterPeriprsten0FieldSpi3dmarstShift = 27
	RegisterPeriprsten0FieldSpi3dmarstMask  = 0x8000000
)

// GetSpi3dmarst Set this bit to reset SPI3 DMA.
func (r *RegisterPeriprsten0Type) GetSpi3dmarst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldSpi3dmarstMask) != 0
}

// SetSpi3dmarst Set this bit to reset SPI3 DMA.
func (r *RegisterPeriprsten0Type) SetSpi3dmarst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldSpi3dmarstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldSpi3dmarstMask)
	}
}

const (
	RegisterPeriprsten0FieldApbsaradcrstShift = 28
	RegisterPeriprsten0FieldApbsaradcrstMask  = 0x10000000
)

// GetApbsaradcrst Set this bit to reset SAR ADC.
func (r *RegisterPeriprsten0Type) GetApbsaradcrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldApbsaradcrstMask) != 0
}

// SetApbsaradcrst Set this bit to reset SAR ADC.
func (r *RegisterPeriprsten0Type) SetApbsaradcrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldApbsaradcrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldApbsaradcrstMask)
	}
}

const (
	RegisterPeriprsten0FieldSystimerrstShift = 29
	RegisterPeriprsten0FieldSystimerrstMask  = 0x20000000
)

// GetSystimerrst Set this bit to reset system timer.
func (r *RegisterPeriprsten0Type) GetSystimerrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldSystimerrstMask) != 0
}

// SetSystimerrst Set this bit to reset system timer.
func (r *RegisterPeriprsten0Type) SetSystimerrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldSystimerrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldSystimerrstMask)
	}
}

const (
	RegisterPeriprsten0FieldAdc2arbrstShift = 30
	RegisterPeriprsten0FieldAdc2arbrstMask  = 0x40000000
)

// GetAdc2arbrst Set this bit to reset aribiter of ADC2.
func (r *RegisterPeriprsten0Type) GetAdc2arbrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldAdc2arbrstMask) != 0
}

// SetAdc2arbrst Set this bit to reset aribiter of ADC2.
func (r *RegisterPeriprsten0Type) SetAdc2arbrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldAdc2arbrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldAdc2arbrstMask)
	}
}

const (
	RegisterPeriprsten0FieldSpi4rstShift = 31
	RegisterPeriprsten0FieldSpi4rstMask  = 0x80000000
)

// GetSpi4rst Set this bit to reset SPI4.
func (r *RegisterPeriprsten0Type) GetSpi4rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten0FieldSpi4rstMask) != 0
}

// SetSpi4rst Set this bit to reset SPI4.
func (r *RegisterPeriprsten0Type) SetSpi4rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten0FieldSpi4rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten0FieldSpi4rstMask)
	}
}

// RegisterPeriprsten1Type System peripheral (hardware accelerators) reset register 1
type RegisterPeriprsten1Type uint32

func (r *RegisterPeriprsten1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPeriprsten1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPeriprsten1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPeriprsten1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPeriprsten1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPeriprsten1FieldCryptoaesrstShift = 1
	RegisterPeriprsten1FieldCryptoaesrstMask  = 0x2
)

// GetCryptoaesrst Set this bit to reset cryptography AES.
func (r *RegisterPeriprsten1Type) GetCryptoaesrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten1FieldCryptoaesrstMask) != 0
}

// SetCryptoaesrst Set this bit to reset cryptography AES.
func (r *RegisterPeriprsten1Type) SetCryptoaesrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten1FieldCryptoaesrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten1FieldCryptoaesrstMask)
	}
}

const (
	RegisterPeriprsten1FieldCryptosharstShift = 2
	RegisterPeriprsten1FieldCryptosharstMask  = 0x4
)

// GetCryptosharst Set this bit to reset cryptography SHA.
func (r *RegisterPeriprsten1Type) GetCryptosharst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten1FieldCryptosharstMask) != 0
}

// SetCryptosharst Set this bit to reset cryptography SHA.
func (r *RegisterPeriprsten1Type) SetCryptosharst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten1FieldCryptosharstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten1FieldCryptosharstMask)
	}
}

const (
	RegisterPeriprsten1FieldCryptorsarstShift = 3
	RegisterPeriprsten1FieldCryptorsarstMask  = 0x8
)

// GetCryptorsarst Set this bit to reset cryptography RSA.
func (r *RegisterPeriprsten1Type) GetCryptorsarst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten1FieldCryptorsarstMask) != 0
}

// SetCryptorsarst Set this bit to reset cryptography RSA.
func (r *RegisterPeriprsten1Type) SetCryptorsarst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten1FieldCryptorsarstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten1FieldCryptorsarstMask)
	}
}

const (
	RegisterPeriprsten1FieldCryptodsrstShift = 4
	RegisterPeriprsten1FieldCryptodsrstMask  = 0x10
)

// GetCryptodsrst Set this bit to reset cryptography digital signature.
func (r *RegisterPeriprsten1Type) GetCryptodsrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten1FieldCryptodsrstMask) != 0
}

// SetCryptodsrst Set this bit to reset cryptography digital signature.
func (r *RegisterPeriprsten1Type) SetCryptodsrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten1FieldCryptodsrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten1FieldCryptodsrstMask)
	}
}

const (
	RegisterPeriprsten1FieldCryptohmacrstShift = 5
	RegisterPeriprsten1FieldCryptohmacrstMask  = 0x20
)

// GetCryptohmacrst Set this bit to reset cryptography HMAC.
func (r *RegisterPeriprsten1Type) GetCryptohmacrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten1FieldCryptohmacrstMask) != 0
}

// SetCryptohmacrst Set this bit to reset cryptography HMAC.
func (r *RegisterPeriprsten1Type) SetCryptohmacrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten1FieldCryptohmacrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten1FieldCryptohmacrstMask)
	}
}

const (
	RegisterPeriprsten1FieldCryptodmarstShift = 6
	RegisterPeriprsten1FieldCryptodmarstMask  = 0x40
)

// GetCryptodmarst Set this bit to reset cryptography DMA.
func (r *RegisterPeriprsten1Type) GetCryptodmarst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprsten1FieldCryptodmarstMask) != 0
}

// SetCryptodmarst Set this bit to reset cryptography DMA.
func (r *RegisterPeriprsten1Type) SetCryptodmarst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprsten1FieldCryptodmarstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprsten1FieldCryptodmarstMask)
	}
}

// RegisterLpckdivintType Low power clock divider integer register
type RegisterLpckdivintType uint32

func (r *RegisterLpckdivintType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLpckdivintType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLpckdivintType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLpckdivintType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLpckdivintType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLpckdivintFieldLpckdivnumShift = 0
	RegisterLpckdivintFieldLpckdivnumMask  = 0xfff
)

// GetLpckdivnum This field is used to set the integer number of the divider value.
func (r *RegisterLpckdivintType) GetLpckdivnum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLpckdivintFieldLpckdivnumMask) >> RegisterLpckdivintFieldLpckdivnumShift)
}

// SetLpckdivnum This field is used to set the integer number of the divider value.
func (r *RegisterLpckdivintType) SetLpckdivnum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLpckdivintFieldLpckdivnumMask)|(uint32(value)<<RegisterLpckdivintFieldLpckdivnumShift))
}

// RegisterBtlpckdivfracType Divider fraction configuration register for low-power clock
type RegisterBtlpckdivfracType uint32

func (r *RegisterBtlpckdivfracType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBtlpckdivfracType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBtlpckdivfracType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBtlpckdivfracType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBtlpckdivfracType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBtlpckdivfracFieldLpclkselrtcslowShift = 24
	RegisterBtlpckdivfracFieldLpclkselrtcslowMask  = 0x1000000
)

// GetLpclkselrtcslow Set this bit to select RTC slow clock as the low power clock.
func (r *RegisterBtlpckdivfracType) GetLpclkselrtcslow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBtlpckdivfracFieldLpclkselrtcslowMask) != 0
}

// SetLpclkselrtcslow Set this bit to select RTC slow clock as the low power clock.
func (r *RegisterBtlpckdivfracType) SetLpclkselrtcslow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBtlpckdivfracFieldLpclkselrtcslowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBtlpckdivfracFieldLpclkselrtcslowMask)
	}
}

const (
	RegisterBtlpckdivfracFieldLpclksel8mShift = 25
	RegisterBtlpckdivfracFieldLpclksel8mMask  = 0x2000000
)

// GetLpclksel8m Set this bit to select 8m clock as the low power clock.
func (r *RegisterBtlpckdivfracType) GetLpclksel8m() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBtlpckdivfracFieldLpclksel8mMask) != 0
}

// SetLpclksel8m Set this bit to select 8m clock as the low power clock.
func (r *RegisterBtlpckdivfracType) SetLpclksel8m(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBtlpckdivfracFieldLpclksel8mMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBtlpckdivfracFieldLpclksel8mMask)
	}
}

const (
	RegisterBtlpckdivfracFieldLpclkselxtalShift = 26
	RegisterBtlpckdivfracFieldLpclkselxtalMask  = 0x4000000
)

// GetLpclkselxtal Set this bit to select xtal clock as the low power clock.
func (r *RegisterBtlpckdivfracType) GetLpclkselxtal() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBtlpckdivfracFieldLpclkselxtalMask) != 0
}

// SetLpclkselxtal Set this bit to select xtal clock as the low power clock.
func (r *RegisterBtlpckdivfracType) SetLpclkselxtal(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBtlpckdivfracFieldLpclkselxtalMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBtlpckdivfracFieldLpclkselxtalMask)
	}
}

const (
	RegisterBtlpckdivfracFieldLpclkselxtal32kShift = 27
	RegisterBtlpckdivfracFieldLpclkselxtal32kMask  = 0x8000000
)

// GetLpclkselxtal32k Set this bit to select xtal32k clock as the low power clock.
func (r *RegisterBtlpckdivfracType) GetLpclkselxtal32k() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBtlpckdivfracFieldLpclkselxtal32kMask) != 0
}

// SetLpclkselxtal32k Set this bit to select xtal32k clock as the low power clock.
func (r *RegisterBtlpckdivfracType) SetLpclkselxtal32k(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBtlpckdivfracFieldLpclkselxtal32kMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBtlpckdivfracFieldLpclkselxtal32kMask)
	}
}

const (
	RegisterBtlpckdivfracFieldLpclkrtcenShift = 28
	RegisterBtlpckdivfracFieldLpclkrtcenMask  = 0x10000000
)

// GetLpclkrtcen Set this bit to enable the RTC low power clock.
func (r *RegisterBtlpckdivfracType) GetLpclkrtcen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBtlpckdivfracFieldLpclkrtcenMask) != 0
}

// SetLpclkrtcen Set this bit to enable the RTC low power clock.
func (r *RegisterBtlpckdivfracType) SetLpclkrtcen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBtlpckdivfracFieldLpclkrtcenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBtlpckdivfracFieldLpclkrtcenMask)
	}
}

// RegisterCpuintrfromcpu0Type CPU interrupt controlling register 0
type RegisterCpuintrfromcpu0Type uint32

func (r *RegisterCpuintrfromcpu0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintrfromcpu0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintrfromcpu0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintrfromcpu0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintrfromcpu0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintrfromcpu0FieldCpuintrfromcpu0Shift = 0
	RegisterCpuintrfromcpu0FieldCpuintrfromcpu0Mask  = 0x1
)

// GetCpuintrfromcpu0 Set this bit to generate CPU interrupt 0. This bit needs to be reset by software in the ISR process.
func (r *RegisterCpuintrfromcpu0Type) GetCpuintrfromcpu0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuintrfromcpu0FieldCpuintrfromcpu0Mask) != 0
}

// SetCpuintrfromcpu0 Set this bit to generate CPU interrupt 0. This bit needs to be reset by software in the ISR process.
func (r *RegisterCpuintrfromcpu0Type) SetCpuintrfromcpu0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpuintrfromcpu0FieldCpuintrfromcpu0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpuintrfromcpu0FieldCpuintrfromcpu0Mask)
	}
}

// RegisterCpuintrfromcpu1Type CPU interrupt controlling register 1
type RegisterCpuintrfromcpu1Type uint32

func (r *RegisterCpuintrfromcpu1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintrfromcpu1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintrfromcpu1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintrfromcpu1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintrfromcpu1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintrfromcpu1FieldCpuintrfromcpu1Shift = 0
	RegisterCpuintrfromcpu1FieldCpuintrfromcpu1Mask  = 0x1
)

// GetCpuintrfromcpu1 Set this bit to generate CPU interrupt 1. This bit needs to be reset by software in the ISR process.
func (r *RegisterCpuintrfromcpu1Type) GetCpuintrfromcpu1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuintrfromcpu1FieldCpuintrfromcpu1Mask) != 0
}

// SetCpuintrfromcpu1 Set this bit to generate CPU interrupt 1. This bit needs to be reset by software in the ISR process.
func (r *RegisterCpuintrfromcpu1Type) SetCpuintrfromcpu1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpuintrfromcpu1FieldCpuintrfromcpu1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpuintrfromcpu1FieldCpuintrfromcpu1Mask)
	}
}

// RegisterCpuintrfromcpu2Type CPU interrupt controlling register 2
type RegisterCpuintrfromcpu2Type uint32

func (r *RegisterCpuintrfromcpu2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintrfromcpu2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintrfromcpu2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintrfromcpu2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintrfromcpu2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintrfromcpu2FieldCpuintrfromcpu2Shift = 0
	RegisterCpuintrfromcpu2FieldCpuintrfromcpu2Mask  = 0x1
)

// GetCpuintrfromcpu2 Set this bit to generate CPU interrupt 2. This bit needs to be reset by software in the ISR process.
func (r *RegisterCpuintrfromcpu2Type) GetCpuintrfromcpu2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuintrfromcpu2FieldCpuintrfromcpu2Mask) != 0
}

// SetCpuintrfromcpu2 Set this bit to generate CPU interrupt 2. This bit needs to be reset by software in the ISR process.
func (r *RegisterCpuintrfromcpu2Type) SetCpuintrfromcpu2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpuintrfromcpu2FieldCpuintrfromcpu2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpuintrfromcpu2FieldCpuintrfromcpu2Mask)
	}
}

// RegisterCpuintrfromcpu3Type CPU interrupt controlling register 3
type RegisterCpuintrfromcpu3Type uint32

func (r *RegisterCpuintrfromcpu3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintrfromcpu3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintrfromcpu3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintrfromcpu3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintrfromcpu3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintrfromcpu3FieldCpuintrfromcpu3Shift = 0
	RegisterCpuintrfromcpu3FieldCpuintrfromcpu3Mask  = 0x1
)

// GetCpuintrfromcpu3 Set this bit to generate CPU interrupt 3. This bit needs to be reset by software in the ISR process.
func (r *RegisterCpuintrfromcpu3Type) GetCpuintrfromcpu3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuintrfromcpu3FieldCpuintrfromcpu3Mask) != 0
}

// SetCpuintrfromcpu3 Set this bit to generate CPU interrupt 3. This bit needs to be reset by software in the ISR process.
func (r *RegisterCpuintrfromcpu3Type) SetCpuintrfromcpu3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpuintrfromcpu3FieldCpuintrfromcpu3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpuintrfromcpu3FieldCpuintrfromcpu3Mask)
	}
}

// RegisterRsapdctrlType RSA memory remapping register
type RegisterRsapdctrlType uint32

func (r *RegisterRsapdctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRsapdctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRsapdctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRsapdctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRsapdctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRsapdctrlFieldRsamempdShift = 0
	RegisterRsapdctrlFieldRsamempdMask  = 0x1
)

// GetRsamempd Set this bit to power down RSA memory. This bit has the lowest priority. When Digital Signature occupies the RSA, this bit is invalid.
func (r *RegisterRsapdctrlType) GetRsamempd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRsapdctrlFieldRsamempdMask) != 0
}

// SetRsamempd Set this bit to power down RSA memory. This bit has the lowest priority. When Digital Signature occupies the RSA, this bit is invalid.
func (r *RegisterRsapdctrlType) SetRsamempd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRsapdctrlFieldRsamempdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRsapdctrlFieldRsamempdMask)
	}
}

const (
	RegisterRsapdctrlFieldRsamemforcepuShift = 1
	RegisterRsapdctrlFieldRsamemforcepuMask  = 0x2
)

// GetRsamemforcepu Set this bit to force power up RSA memory. This bit has the second highest priority.
func (r *RegisterRsapdctrlType) GetRsamemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRsapdctrlFieldRsamemforcepuMask) != 0
}

// SetRsamemforcepu Set this bit to force power up RSA memory. This bit has the second highest priority.
func (r *RegisterRsapdctrlType) SetRsamemforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRsapdctrlFieldRsamemforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRsapdctrlFieldRsamemforcepuMask)
	}
}

const (
	RegisterRsapdctrlFieldRsamemforcepdShift = 2
	RegisterRsapdctrlFieldRsamemforcepdMask  = 0x4
)

// GetRsamemforcepd Set this bit to force power down RSA memory. This bit has the highest priority.
func (r *RegisterRsapdctrlType) GetRsamemforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRsapdctrlFieldRsamemforcepdMask) != 0
}

// SetRsamemforcepd Set this bit to force power down RSA memory. This bit has the highest priority.
func (r *RegisterRsapdctrlType) SetRsamemforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRsapdctrlFieldRsamemforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRsapdctrlFieldRsamemforcepdMask)
	}
}

// RegisterBustoextmemenaType EDMA enable register
type RegisterBustoextmemenaType uint32

func (r *RegisterBustoextmemenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBustoextmemenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBustoextmemenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBustoextmemenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBustoextmemenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBustoextmemenaFieldBustoextmemenaShift = 0
	RegisterBustoextmemenaFieldBustoextmemenaMask  = 0x1
)

// GetBustoextmemena Set this bit to enable bus to EDMA.
func (r *RegisterBustoextmemenaType) GetBustoextmemena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBustoextmemenaFieldBustoextmemenaMask) != 0
}

// SetBustoextmemena Set this bit to enable bus to EDMA.
func (r *RegisterBustoextmemenaType) SetBustoextmemena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBustoextmemenaFieldBustoextmemenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBustoextmemenaFieldBustoextmemenaMask)
	}
}

// RegisterCachecontrolType Cache control register
type RegisterCachecontrolType uint32

func (r *RegisterCachecontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachecontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachecontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachecontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachecontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachecontrolFieldProicacheclkonShift = 0
	RegisterCachecontrolFieldProicacheclkonMask  = 0x1
)

// GetProicacheclkon Set this bit to enable clock of i-cache.
func (r *RegisterCachecontrolType) GetProicacheclkon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachecontrolFieldProicacheclkonMask) != 0
}

// SetProicacheclkon Set this bit to enable clock of i-cache.
func (r *RegisterCachecontrolType) SetProicacheclkon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachecontrolFieldProicacheclkonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachecontrolFieldProicacheclkonMask)
	}
}

const (
	RegisterCachecontrolFieldProdcacheclkonShift = 1
	RegisterCachecontrolFieldProdcacheclkonMask  = 0x2
)

// GetProdcacheclkon Set this bit to enable clock of d-cache.
func (r *RegisterCachecontrolType) GetProdcacheclkon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachecontrolFieldProdcacheclkonMask) != 0
}

// SetProdcacheclkon Set this bit to enable clock of d-cache.
func (r *RegisterCachecontrolType) SetProdcacheclkon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachecontrolFieldProdcacheclkonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachecontrolFieldProdcacheclkonMask)
	}
}

const (
	RegisterCachecontrolFieldProcacheresetShift = 2
	RegisterCachecontrolFieldProcacheresetMask  = 0x4
)

// GetProcachereset Set this bit to reset cache.
func (r *RegisterCachecontrolType) GetProcachereset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachecontrolFieldProcacheresetMask) != 0
}

// SetProcachereset Set this bit to reset cache.
func (r *RegisterCachecontrolType) SetProcachereset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachecontrolFieldProcacheresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachecontrolFieldProcacheresetMask)
	}
}

// RegisterExternaldeviceencryptdecryptcontrolType External memory encrypt and decrypt controlling register
type RegisterExternaldeviceencryptdecryptcontrolType uint32

func (r *RegisterExternaldeviceencryptdecryptcontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterExternaldeviceencryptdecryptcontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterExternaldeviceencryptdecryptcontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterExternaldeviceencryptdecryptcontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterExternaldeviceencryptdecryptcontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterExternaldeviceencryptdecryptcontrolFieldEnablespimanualencryptShift = 0
	RegisterExternaldeviceencryptdecryptcontrolFieldEnablespimanualencryptMask  = 0x1
)

// GetEnablespimanualencrypt Set this bit to enable Manual Encryption under SPI Boot mode.
func (r *RegisterExternaldeviceencryptdecryptcontrolType) GetEnablespimanualencrypt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExternaldeviceencryptdecryptcontrolFieldEnablespimanualencryptMask) != 0
}

// SetEnablespimanualencrypt Set this bit to enable Manual Encryption under SPI Boot mode.
func (r *RegisterExternaldeviceencryptdecryptcontrolType) SetEnablespimanualencrypt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExternaldeviceencryptdecryptcontrolFieldEnablespimanualencryptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExternaldeviceencryptdecryptcontrolFieldEnablespimanualencryptMask)
	}
}

const (
	RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloaddbencryptShift = 1
	RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloaddbencryptMask  = 0x2
)

// GetEnabledownloaddbencrypt Set this bit to enable Auto Encryption under Download Boot mode.
func (r *RegisterExternaldeviceencryptdecryptcontrolType) GetEnabledownloaddbencrypt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloaddbencryptMask) != 0
}

// SetEnabledownloaddbencrypt Set this bit to enable Auto Encryption under Download Boot mode.
func (r *RegisterExternaldeviceencryptdecryptcontrolType) SetEnabledownloaddbencrypt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloaddbencryptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloaddbencryptMask)
	}
}

const (
	RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloadg0cbdecryptShift = 2
	RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloadg0cbdecryptMask  = 0x4
)

// GetEnabledownloadg0cbdecrypt Set this bit to enable Auto Decryption under Download Boot mode.
func (r *RegisterExternaldeviceencryptdecryptcontrolType) GetEnabledownloadg0cbdecrypt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloadg0cbdecryptMask) != 0
}

// SetEnabledownloadg0cbdecrypt Set this bit to enable Auto Decryption under Download Boot mode.
func (r *RegisterExternaldeviceencryptdecryptcontrolType) SetEnabledownloadg0cbdecrypt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloadg0cbdecryptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloadg0cbdecryptMask)
	}
}

const (
	RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloadmanualencryptShift = 3
	RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloadmanualencryptMask  = 0x8
)

// GetEnabledownloadmanualencrypt Set this bit to enable Manual Encryption under Download Boot mode.
func (r *RegisterExternaldeviceencryptdecryptcontrolType) GetEnabledownloadmanualencrypt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloadmanualencryptMask) != 0
}

// SetEnabledownloadmanualencrypt Set this bit to enable Manual Encryption under Download Boot mode.
func (r *RegisterExternaldeviceencryptdecryptcontrolType) SetEnabledownloadmanualencrypt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloadmanualencryptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterExternaldeviceencryptdecryptcontrolFieldEnabledownloadmanualencryptMask)
	}
}

// RegisterRtcfastmemconfigType RTC fast memory configuration register
type RegisterRtcfastmemconfigType uint32

func (r *RegisterRtcfastmemconfigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRtcfastmemconfigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRtcfastmemconfigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRtcfastmemconfigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRtcfastmemconfigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRtcfastmemconfigFieldRtcmemcrcstartShift = 8
	RegisterRtcfastmemconfigFieldRtcmemcrcstartMask  = 0x100
)

// GetRtcmemcrcstart Set this bit to start the CRC of RTC memory.
func (r *RegisterRtcfastmemconfigType) GetRtcmemcrcstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcfastmemconfigFieldRtcmemcrcstartMask) != 0
}

// SetRtcmemcrcstart Set this bit to start the CRC of RTC memory.
func (r *RegisterRtcfastmemconfigType) SetRtcmemcrcstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtcfastmemconfigFieldRtcmemcrcstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtcfastmemconfigFieldRtcmemcrcstartMask)
	}
}

const (
	RegisterRtcfastmemconfigFieldRtcmemcrcaddrShift = 9
	RegisterRtcfastmemconfigFieldRtcmemcrcaddrMask  = 0xffe00
)

// GetRtcmemcrcaddr This field is used to set address of RTC memory for CRC.
func (r *RegisterRtcfastmemconfigType) GetRtcmemcrcaddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRtcfastmemconfigFieldRtcmemcrcaddrMask) >> RegisterRtcfastmemconfigFieldRtcmemcrcaddrShift)
}

// SetRtcmemcrcaddr This field is used to set address of RTC memory for CRC.
func (r *RegisterRtcfastmemconfigType) SetRtcmemcrcaddr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcfastmemconfigFieldRtcmemcrcaddrMask)|(uint32(value)<<RegisterRtcfastmemconfigFieldRtcmemcrcaddrShift))
}

const (
	RegisterRtcfastmemconfigFieldRtcmemcrclenShift = 20
	RegisterRtcfastmemconfigFieldRtcmemcrclenMask  = 0x7ff00000
)

// GetRtcmemcrclen This field is used to set length of RTC memory for CRC based on start address.
func (r *RegisterRtcfastmemconfigType) GetRtcmemcrclen() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRtcfastmemconfigFieldRtcmemcrclenMask) >> RegisterRtcfastmemconfigFieldRtcmemcrclenShift)
}

// SetRtcmemcrclen This field is used to set length of RTC memory for CRC based on start address.
func (r *RegisterRtcfastmemconfigType) SetRtcmemcrclen(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtcfastmemconfigFieldRtcmemcrclenMask)|(uint32(value)<<RegisterRtcfastmemconfigFieldRtcmemcrclenShift))
}

const (
	RegisterRtcfastmemconfigFieldRtcmemcrcfinishShift = 31
	RegisterRtcfastmemconfigFieldRtcmemcrcfinishMask  = 0x80000000
)

// GetRtcmemcrcfinish This bit stores the status of RTC memory CRC. High level means finished while low level means not finished.
func (r *RegisterRtcfastmemconfigType) GetRtcmemcrcfinish() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcfastmemconfigFieldRtcmemcrcfinishMask) != 0
}

// RegisterRtcfastmemcrcType RTC fast memory CRC controlling register
type RegisterRtcfastmemcrcType uint32

func (r *RegisterRtcfastmemcrcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRtcfastmemcrcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRtcfastmemcrcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRtcfastmemcrcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRtcfastmemcrcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRtcfastmemcrcFieldRtcmemcrcresShift = 0
	RegisterRtcfastmemcrcFieldRtcmemcrcresMask  = 0xffffffff
)

// GetRtcmemcrcres This field stores the CRC result of RTC memory.
func (r *RegisterRtcfastmemcrcType) GetRtcmemcrcres() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRtcfastmemcrcFieldRtcmemcrcresMask) >> RegisterRtcfastmemcrcFieldRtcmemcrcresShift)
}

// RegisterRedundantecoctrlType Redundant ECO control register
type RegisterRedundantecoctrlType uint32

func (r *RegisterRedundantecoctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRedundantecoctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRedundantecoctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRedundantecoctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRedundantecoctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRedundantecoctrlFieldRedundantecodriveShift = 0
	RegisterRedundantecoctrlFieldRedundantecodriveMask  = 0x1
)

// GetRedundantecodrive The redundant ECO drive bit to avoid optimization in circuits.
func (r *RegisterRedundantecoctrlType) GetRedundantecodrive() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRedundantecoctrlFieldRedundantecodriveMask) != 0
}

// SetRedundantecodrive The redundant ECO drive bit to avoid optimization in circuits.
func (r *RegisterRedundantecoctrlType) SetRedundantecodrive(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRedundantecoctrlFieldRedundantecodriveMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRedundantecoctrlFieldRedundantecodriveMask)
	}
}

const (
	RegisterRedundantecoctrlFieldRedundantecoresultShift = 1
	RegisterRedundantecoctrlFieldRedundantecoresultMask  = 0x2
)

// GetRedundantecoresult The redundant ECO result bit to avoid optimization in circuits.
func (r *RegisterRedundantecoctrlType) GetRedundantecoresult() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRedundantecoctrlFieldRedundantecoresultMask) != 0
}

// RegisterClockgateType Clock gate control register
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

// GetClken Set this bit to enable clock of this module.
func (r *RegisterClockgateType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClockgateFieldClkenMask) != 0
}

// SetClken Set this bit to enable clock of this module.
func (r *RegisterClockgateType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClockgateFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClockgateFieldClkenMask)
	}
}

// RegisterSramctrl2Type System SRAM configuration register 2
type RegisterSramctrl2Type uint32

func (r *RegisterSramctrl2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSramctrl2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSramctrl2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSramctrl2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSramctrl2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSramctrl2FieldSramforcepuShift = 0
	RegisterSramctrl2FieldSramforcepuMask  = 0x3fffff
)

// GetSramforcepu This field is used to power up internal SRAM.
func (r *RegisterSramctrl2Type) GetSramforcepu() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSramctrl2FieldSramforcepuMask) >> RegisterSramctrl2FieldSramforcepuShift)
}

// SetSramforcepu This field is used to power up internal SRAM.
func (r *RegisterSramctrl2Type) SetSramforcepu(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramctrl2FieldSramforcepuMask)|(uint32(value)<<RegisterSramctrl2FieldSramforcepuShift))
}

// RegisterSysclkconfType SoC clock configuration register
type RegisterSysclkconfType uint32

func (r *RegisterSysclkconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSysclkconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSysclkconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSysclkconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSysclkconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSysclkconfFieldPredivcntShift = 0
	RegisterSysclkconfFieldPredivcntMask  = 0x3ff
)

// GetPredivcnt This field is used to set the count of prescaler of XTAL\_CLK.
func (r *RegisterSysclkconfType) GetPredivcnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterSysclkconfFieldPredivcntMask) >> RegisterSysclkconfFieldPredivcntShift)
}

// SetPredivcnt This field is used to set the count of prescaler of XTAL\_CLK.
func (r *RegisterSysclkconfType) SetPredivcnt(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSysclkconfFieldPredivcntMask)|(uint32(value)<<RegisterSysclkconfFieldPredivcntShift))
}

const (
	RegisterSysclkconfFieldSocclkselShift = 10
	RegisterSysclkconfFieldSocclkselMask  = 0xc00
)

// GetSocclksel This field is used to select SOC clock.
func (r *RegisterSysclkconfType) GetSocclksel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSysclkconfFieldSocclkselMask) >> RegisterSysclkconfFieldSocclkselShift)
}

// SetSocclksel This field is used to select SOC clock.
func (r *RegisterSysclkconfType) SetSocclksel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSysclkconfFieldSocclkselMask)|(uint32(value)<<RegisterSysclkconfFieldSocclkselShift))
}

const (
	RegisterSysclkconfFieldClkxtalfreqShift = 12
	RegisterSysclkconfFieldClkxtalfreqMask  = 0x7f000
)

// GetClkxtalfreq This field is used to read XTAL frequency in MHz.
func (r *RegisterSysclkconfType) GetClkxtalfreq() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSysclkconfFieldClkxtalfreqMask) >> RegisterSysclkconfFieldClkxtalfreqShift)
}

const (
	RegisterSysclkconfFieldClkdivenShift = 19
	RegisterSysclkconfFieldClkdivenMask  = 0x80000
)

// GetClkdiven Not used, extends from ESP32.
func (r *RegisterSysclkconfType) GetClkdiven() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysclkconfFieldClkdivenMask) != 0
}

// RegisterDateType Version control register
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
