//go:build rp2350 || rp2350_riscv

package accessctrl

import (
	"unsafe"
	"volatile"
)

var (
	Accessctrl = (*_accessctrl)(unsafe.Pointer(uintptr(0x40060000)))
)

type _accessctrl struct {
	Lock            RegisterLockType
	Forcecorens     RegisterForcecorensType
	Cfgreset        RegisterCfgresetType
	Gpionsmask0     RegisterGpionsmask0Type
	Gpionsmask1     RegisterGpionsmask1Type
	Rom             RegisterRomType
	Xipmain         RegisterXipmainType
	Sram0           RegisterSram0Type
	Sram1           RegisterSram1Type
	Sram2           RegisterSram2Type
	Sram3           RegisterSram3Type
	Sram4           RegisterSram4Type
	Sram5           RegisterSram5Type
	Sram6           RegisterSram6Type
	Sram7           RegisterSram7Type
	Sram8           RegisterSram8Type
	Sram9           RegisterSram9Type
	Dma             RegisterDmaType
	Usbctrl         RegisterUsbctrlType
	Pio0            RegisterPio0Type
	Pio1            RegisterPio1Type
	Pio2            RegisterPio2Type
	Coresighttrace  RegisterCoresighttraceType
	Coresightperiph RegisterCoresightperiphType
	Sysinfo         RegisterSysinfoType
	Resets          RegisterResetsType
	Iobank0         RegisterIobank0Type
	Iobank1         RegisterIobank1Type
	Padsbank0       RegisterPadsbank0Type
	Padsqspi        RegisterPadsqspiType
	Busctrl         RegisterBusctrlType
	Adc             RegisterAdcType
	Hstx            RegisterHstxType
	I2c0            RegisterI2c0Type
	I2c1            RegisterI2c1Type
	Pwm             RegisterPwmType
	Spi0            RegisterSpi0Type
	Spi1            RegisterSpi1Type
	Timer0          RegisterTimer0Type
	Timer1          RegisterTimer1Type
	Uart0           RegisterUart0Type
	Uart1           RegisterUart1Type
	Otp             RegisterOtpType
	Tbman           RegisterTbmanType
	Powman          RegisterPowmanType
	Trng            RegisterTrngType
	Sha256          RegisterSha256Type
	Syscfg          RegisterSyscfgType
	Clocks          RegisterClocksType
	Xosc            RegisterXoscType
	Rosc            RegisterRoscType
	Pllsys          RegisterPllsysType
	Pllusb          RegisterPllusbType
	Ticks           RegisterTicksType
	Watchdog        RegisterWatchdogType
	Psm             RegisterPsmType
	Xipctrl         RegisterXipctrlType
	Xipqmi          RegisterXipqmiType
	Xipaux          RegisterXipauxType
}

// RegisterLockType Once a LOCK bit is written to 1, ACCESSCTRL silently ignores writes from that master. LOCK is writable only by a Secure, Privileged processor or debugger. LOCK bits are only writable when their value is zero. Once set, they can never be cleared, except by a full reset of ACCESSCTRL Setting the LOCK bit does not affect whether an access raises a bus error. Unprivileged writes, or writes from the DMA, will continue to raise bus errors. All other accesses will continue not to.
type RegisterLockType uint32

func (r *RegisterLockType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLockType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLockType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLockType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLockType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLockFieldCore0Shift = 0
	RegisterLockFieldCore0Mask  = 0x1
)

func (r *RegisterLockType) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLockFieldCore0Mask) != 0
}

func (r *RegisterLockType) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLockFieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLockFieldCore0Mask)
	}
}

const (
	RegisterLockFieldCore1Shift = 1
	RegisterLockFieldCore1Mask  = 0x2
)

func (r *RegisterLockType) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLockFieldCore1Mask) != 0
}

func (r *RegisterLockType) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLockFieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLockFieldCore1Mask)
	}
}

const (
	RegisterLockFieldDmaShift = 2
	RegisterLockFieldDmaMask  = 0x4
)

func (r *RegisterLockType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLockFieldDmaMask) != 0
}

const (
	RegisterLockFieldDebugShift = 3
	RegisterLockFieldDebugMask  = 0x8
)

func (r *RegisterLockType) GetDebug() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLockFieldDebugMask) != 0
}

func (r *RegisterLockType) SetDebug(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLockFieldDebugMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLockFieldDebugMask)
	}
}

// RegisterForcecorensType Force core 1's bus accesses to always be Non-secure, no matter the core's internal state. Useful for schemes where one core is designated as the Non-secure core, since some peripherals may filter individual registers internally based on security state but not on master ID.
type RegisterForcecorensType uint32

func (r *RegisterForcecorensType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterForcecorensType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterForcecorensType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterForcecorensType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterForcecorensType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterForcecorensFieldCore1Shift = 1
	RegisterForcecorensFieldCore1Mask  = 0x2
)

func (r *RegisterForcecorensType) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterForcecorensFieldCore1Mask) != 0
}

func (r *RegisterForcecorensType) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterForcecorensFieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterForcecorensFieldCore1Mask)
	}
}

// RegisterCfgresetType Write 1 to reset all ACCESSCTRL configuration, except for the LOCK and FORCE_CORE_NS registers. This bit is used in the RP2350 bootrom to quickly restore ACCESSCTRL to a known state during the boot path. Note that, like all registers in ACCESSCTRL, this register is not writable when the writer's corresponding LOCK bit is set, therefore a master which has been locked out of ACCESSCTRL can not use the CFGRESET register to disturb its contents.
type RegisterCfgresetType uint32

func (r *RegisterCfgresetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCfgresetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCfgresetType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCfgresetType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterCfgresetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCfgresetFieldCfgresetShift = 0
	RegisterCfgresetFieldCfgresetMask  = 0x1
)

func (r *RegisterCfgresetType) GetCfgreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfgresetFieldCfgresetMask) != 0
}

// ClearCfgreset clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCfgresetType) ClearCfgreset() {
	volatile.StoreUint32((*uint32)(r), RegisterCfgresetFieldCfgresetMask)
}

// RegisterGpionsmask0Type Control whether GPIO0...31 are accessible to Non-secure code. Writable only by a Secure, Privileged processor or debugger. 0 -> Secure access only 1 -> Secure + Non-secure access
type RegisterGpionsmask0Type uint32

func (r *RegisterGpionsmask0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpionsmask0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpionsmask0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpionsmask0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpionsmask0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpionsmask0FieldGpionsmask0Shift = 0
	RegisterGpionsmask0FieldGpionsmask0Mask  = 0xffffffff
)

func (r *RegisterGpionsmask0Type) GetGpionsmask0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterGpionsmask0FieldGpionsmask0Mask) >> RegisterGpionsmask0FieldGpionsmask0Shift)
}

func (r *RegisterGpionsmask0Type) SetGpionsmask0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpionsmask0FieldGpionsmask0Mask)|(uint32(value)<<RegisterGpionsmask0FieldGpionsmask0Shift))
}

// RegisterGpionsmask1Type Control whether GPIO32..47 are accessible to Non-secure code, and whether QSPI and USB bitbang are accessible through the Non-secure SIO. Writable only by a Secure, Privileged processor or debugger.
type RegisterGpionsmask1Type uint32

func (r *RegisterGpionsmask1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpionsmask1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpionsmask1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpionsmask1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpionsmask1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpionsmask1FieldGpioShift = 0
	RegisterGpionsmask1FieldGpioMask  = 0xffff
)

func (r *RegisterGpionsmask1Type) GetGpio() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterGpionsmask1FieldGpioMask) >> RegisterGpionsmask1FieldGpioShift)
}

func (r *RegisterGpionsmask1Type) SetGpio(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpionsmask1FieldGpioMask)|(uint32(value)<<RegisterGpionsmask1FieldGpioShift))
}

const (
	RegisterGpionsmask1FieldUsbdpShift = 24
	RegisterGpionsmask1FieldUsbdpMask  = 0x1000000
)

func (r *RegisterGpionsmask1Type) GetUsbdp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpionsmask1FieldUsbdpMask) != 0
}

func (r *RegisterGpionsmask1Type) SetUsbdp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpionsmask1FieldUsbdpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpionsmask1FieldUsbdpMask)
	}
}

const (
	RegisterGpionsmask1FieldUsbdmShift = 25
	RegisterGpionsmask1FieldUsbdmMask  = 0x2000000
)

func (r *RegisterGpionsmask1Type) GetUsbdm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpionsmask1FieldUsbdmMask) != 0
}

func (r *RegisterGpionsmask1Type) SetUsbdm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpionsmask1FieldUsbdmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpionsmask1FieldUsbdmMask)
	}
}

const (
	RegisterGpionsmask1FieldQspisckShift = 26
	RegisterGpionsmask1FieldQspisckMask  = 0x4000000
)

func (r *RegisterGpionsmask1Type) GetQspisck() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpionsmask1FieldQspisckMask) != 0
}

func (r *RegisterGpionsmask1Type) SetQspisck(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpionsmask1FieldQspisckMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpionsmask1FieldQspisckMask)
	}
}

const (
	RegisterGpionsmask1FieldQspicsnShift = 27
	RegisterGpionsmask1FieldQspicsnMask  = 0x8000000
)

func (r *RegisterGpionsmask1Type) GetQspicsn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterGpionsmask1FieldQspicsnMask) != 0
}

func (r *RegisterGpionsmask1Type) SetQspicsn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterGpionsmask1FieldQspicsnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterGpionsmask1FieldQspicsnMask)
	}
}

const (
	RegisterGpionsmask1FieldQspisdShift = 28
	RegisterGpionsmask1FieldQspisdMask  = 0xf0000000
)

func (r *RegisterGpionsmask1Type) GetQspisd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpionsmask1FieldQspisdMask) >> RegisterGpionsmask1FieldQspisdShift)
}

func (r *RegisterGpionsmask1Type) SetQspisd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpionsmask1FieldQspisdMask)|(uint32(value)<<RegisterGpionsmask1FieldQspisdShift))
}

// RegisterRomType Control whether debugger, DMA, core 0 and core 1 can access ROM, and at what security/privilege levels they can do so. Defaults to fully open access. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterRomType uint32

func (r *RegisterRomType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRomType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRomType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRomType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRomType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRomFieldNsuShift = 0
	RegisterRomFieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, ROM can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterRomType) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRomFieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, ROM can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterRomType) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRomFieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRomFieldNsuMask)
	}
}

const (
	RegisterRomFieldNspShift = 1
	RegisterRomFieldNspMask  = 0x2
)

// GetNsp If 1, ROM can be accessed from a Non-secure, Privileged context.
func (r *RegisterRomType) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRomFieldNspMask) != 0
}

// SetNsp If 1, ROM can be accessed from a Non-secure, Privileged context.
func (r *RegisterRomType) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRomFieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRomFieldNspMask)
	}
}

const (
	RegisterRomFieldSuShift = 2
	RegisterRomFieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, ROM can be accessed from a Secure, Unprivileged context.
func (r *RegisterRomType) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRomFieldSuMask) != 0
}

// SetSu If 1, and SP is also set, ROM can be accessed from a Secure, Unprivileged context.
func (r *RegisterRomType) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRomFieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRomFieldSuMask)
	}
}

const (
	RegisterRomFieldSpShift = 3
	RegisterRomFieldSpMask  = 0x8
)

// GetSp If 1, ROM can be accessed from a Secure, Privileged context.
func (r *RegisterRomType) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRomFieldSpMask) != 0
}

// SetSp If 1, ROM can be accessed from a Secure, Privileged context.
func (r *RegisterRomType) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRomFieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRomFieldSpMask)
	}
}

const (
	RegisterRomFieldCore0Shift = 4
	RegisterRomFieldCore0Mask  = 0x10
)

// GetCore0 If 1, ROM can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterRomType) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRomFieldCore0Mask) != 0
}

// SetCore0 If 1, ROM can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterRomType) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRomFieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRomFieldCore0Mask)
	}
}

const (
	RegisterRomFieldCore1Shift = 5
	RegisterRomFieldCore1Mask  = 0x20
)

// GetCore1 If 1, ROM can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterRomType) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRomFieldCore1Mask) != 0
}

// SetCore1 If 1, ROM can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterRomType) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRomFieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRomFieldCore1Mask)
	}
}

const (
	RegisterRomFieldDmaShift = 6
	RegisterRomFieldDmaMask  = 0x40
)

// GetDma If 1, ROM can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterRomType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRomFieldDmaMask) != 0
}

// SetDma If 1, ROM can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterRomType) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRomFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRomFieldDmaMask)
	}
}

const (
	RegisterRomFieldDbgShift = 7
	RegisterRomFieldDbgMask  = 0x80
)

// GetDbg If 1, ROM can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterRomType) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRomFieldDbgMask) != 0
}

// SetDbg If 1, ROM can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterRomType) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRomFieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRomFieldDbgMask)
	}
}

// RegisterXipmainType Control whether debugger, DMA, core 0 and core 1 can access XIP_MAIN, and at what security/privilege levels they can do so. Defaults to fully open access. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterXipmainType uint32

func (r *RegisterXipmainType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterXipmainType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterXipmainType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterXipmainType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterXipmainType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterXipmainFieldNsuShift = 0
	RegisterXipmainFieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, XIP_MAIN can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterXipmainType) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXipmainFieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, XIP_MAIN can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterXipmainType) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXipmainFieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXipmainFieldNsuMask)
	}
}

const (
	RegisterXipmainFieldNspShift = 1
	RegisterXipmainFieldNspMask  = 0x2
)

// GetNsp If 1, XIP_MAIN can be accessed from a Non-secure, Privileged context.
func (r *RegisterXipmainType) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXipmainFieldNspMask) != 0
}

// SetNsp If 1, XIP_MAIN can be accessed from a Non-secure, Privileged context.
func (r *RegisterXipmainType) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXipmainFieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXipmainFieldNspMask)
	}
}

const (
	RegisterXipmainFieldSuShift = 2
	RegisterXipmainFieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, XIP_MAIN can be accessed from a Secure, Unprivileged context.
func (r *RegisterXipmainType) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXipmainFieldSuMask) != 0
}

// SetSu If 1, and SP is also set, XIP_MAIN can be accessed from a Secure, Unprivileged context.
func (r *RegisterXipmainType) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXipmainFieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXipmainFieldSuMask)
	}
}

const (
	RegisterXipmainFieldSpShift = 3
	RegisterXipmainFieldSpMask  = 0x8
)

// GetSp If 1, XIP_MAIN can be accessed from a Secure, Privileged context.
func (r *RegisterXipmainType) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXipmainFieldSpMask) != 0
}

// SetSp If 1, XIP_MAIN can be accessed from a Secure, Privileged context.
func (r *RegisterXipmainType) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXipmainFieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXipmainFieldSpMask)
	}
}

const (
	RegisterXipmainFieldCore0Shift = 4
	RegisterXipmainFieldCore0Mask  = 0x10
)

// GetCore0 If 1, XIP_MAIN can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXipmainType) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXipmainFieldCore0Mask) != 0
}

// SetCore0 If 1, XIP_MAIN can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXipmainType) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXipmainFieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXipmainFieldCore0Mask)
	}
}

const (
	RegisterXipmainFieldCore1Shift = 5
	RegisterXipmainFieldCore1Mask  = 0x20
)

// GetCore1 If 1, XIP_MAIN can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXipmainType) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXipmainFieldCore1Mask) != 0
}

// SetCore1 If 1, XIP_MAIN can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXipmainType) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXipmainFieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXipmainFieldCore1Mask)
	}
}

const (
	RegisterXipmainFieldDmaShift = 6
	RegisterXipmainFieldDmaMask  = 0x40
)

// GetDma If 1, XIP_MAIN can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXipmainType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXipmainFieldDmaMask) != 0
}

// SetDma If 1, XIP_MAIN can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXipmainType) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXipmainFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXipmainFieldDmaMask)
	}
}

const (
	RegisterXipmainFieldDbgShift = 7
	RegisterXipmainFieldDbgMask  = 0x80
)

// GetDbg If 1, XIP_MAIN can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXipmainType) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXipmainFieldDbgMask) != 0
}

// SetDbg If 1, XIP_MAIN can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXipmainType) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXipmainFieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXipmainFieldDbgMask)
	}
}

// RegisterSram0Type Control whether debugger, DMA, core 0 and core 1 can access SRAM0, and at what security/privilege levels they can do so. Defaults to fully open access. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterSram0Type uint32

func (r *RegisterSram0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSram0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSram0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSram0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSram0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSram0FieldNsuShift = 0
	RegisterSram0FieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, SRAM0 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterSram0Type) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram0FieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, SRAM0 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterSram0Type) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram0FieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram0FieldNsuMask)
	}
}

const (
	RegisterSram0FieldNspShift = 1
	RegisterSram0FieldNspMask  = 0x2
)

// GetNsp If 1, SRAM0 can be accessed from a Non-secure, Privileged context.
func (r *RegisterSram0Type) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram0FieldNspMask) != 0
}

// SetNsp If 1, SRAM0 can be accessed from a Non-secure, Privileged context.
func (r *RegisterSram0Type) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram0FieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram0FieldNspMask)
	}
}

const (
	RegisterSram0FieldSuShift = 2
	RegisterSram0FieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, SRAM0 can be accessed from a Secure, Unprivileged context.
func (r *RegisterSram0Type) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram0FieldSuMask) != 0
}

// SetSu If 1, and SP is also set, SRAM0 can be accessed from a Secure, Unprivileged context.
func (r *RegisterSram0Type) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram0FieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram0FieldSuMask)
	}
}

const (
	RegisterSram0FieldSpShift = 3
	RegisterSram0FieldSpMask  = 0x8
)

// GetSp If 1, SRAM0 can be accessed from a Secure, Privileged context.
func (r *RegisterSram0Type) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram0FieldSpMask) != 0
}

// SetSp If 1, SRAM0 can be accessed from a Secure, Privileged context.
func (r *RegisterSram0Type) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram0FieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram0FieldSpMask)
	}
}

const (
	RegisterSram0FieldCore0Shift = 4
	RegisterSram0FieldCore0Mask  = 0x10
)

// GetCore0 If 1, SRAM0 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram0Type) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram0FieldCore0Mask) != 0
}

// SetCore0 If 1, SRAM0 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram0Type) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram0FieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram0FieldCore0Mask)
	}
}

const (
	RegisterSram0FieldCore1Shift = 5
	RegisterSram0FieldCore1Mask  = 0x20
)

// GetCore1 If 1, SRAM0 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram0Type) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram0FieldCore1Mask) != 0
}

// SetCore1 If 1, SRAM0 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram0Type) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram0FieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram0FieldCore1Mask)
	}
}

const (
	RegisterSram0FieldDmaShift = 6
	RegisterSram0FieldDmaMask  = 0x40
)

// GetDma If 1, SRAM0 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram0Type) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram0FieldDmaMask) != 0
}

// SetDma If 1, SRAM0 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram0Type) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram0FieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram0FieldDmaMask)
	}
}

const (
	RegisterSram0FieldDbgShift = 7
	RegisterSram0FieldDbgMask  = 0x80
)

// GetDbg If 1, SRAM0 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram0Type) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram0FieldDbgMask) != 0
}

// SetDbg If 1, SRAM0 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram0Type) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram0FieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram0FieldDbgMask)
	}
}

// RegisterSram1Type Control whether debugger, DMA, core 0 and core 1 can access SRAM1, and at what security/privilege levels they can do so. Defaults to fully open access. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterSram1Type uint32

func (r *RegisterSram1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSram1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSram1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSram1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSram1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSram1FieldNsuShift = 0
	RegisterSram1FieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, SRAM1 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterSram1Type) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram1FieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, SRAM1 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterSram1Type) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram1FieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram1FieldNsuMask)
	}
}

const (
	RegisterSram1FieldNspShift = 1
	RegisterSram1FieldNspMask  = 0x2
)

// GetNsp If 1, SRAM1 can be accessed from a Non-secure, Privileged context.
func (r *RegisterSram1Type) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram1FieldNspMask) != 0
}

// SetNsp If 1, SRAM1 can be accessed from a Non-secure, Privileged context.
func (r *RegisterSram1Type) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram1FieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram1FieldNspMask)
	}
}

const (
	RegisterSram1FieldSuShift = 2
	RegisterSram1FieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, SRAM1 can be accessed from a Secure, Unprivileged context.
func (r *RegisterSram1Type) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram1FieldSuMask) != 0
}

// SetSu If 1, and SP is also set, SRAM1 can be accessed from a Secure, Unprivileged context.
func (r *RegisterSram1Type) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram1FieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram1FieldSuMask)
	}
}

const (
	RegisterSram1FieldSpShift = 3
	RegisterSram1FieldSpMask  = 0x8
)

// GetSp If 1, SRAM1 can be accessed from a Secure, Privileged context.
func (r *RegisterSram1Type) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram1FieldSpMask) != 0
}

// SetSp If 1, SRAM1 can be accessed from a Secure, Privileged context.
func (r *RegisterSram1Type) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram1FieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram1FieldSpMask)
	}
}

const (
	RegisterSram1FieldCore0Shift = 4
	RegisterSram1FieldCore0Mask  = 0x10
)

// GetCore0 If 1, SRAM1 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram1Type) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram1FieldCore0Mask) != 0
}

// SetCore0 If 1, SRAM1 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram1Type) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram1FieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram1FieldCore0Mask)
	}
}

const (
	RegisterSram1FieldCore1Shift = 5
	RegisterSram1FieldCore1Mask  = 0x20
)

// GetCore1 If 1, SRAM1 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram1Type) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram1FieldCore1Mask) != 0
}

// SetCore1 If 1, SRAM1 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram1Type) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram1FieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram1FieldCore1Mask)
	}
}

const (
	RegisterSram1FieldDmaShift = 6
	RegisterSram1FieldDmaMask  = 0x40
)

// GetDma If 1, SRAM1 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram1Type) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram1FieldDmaMask) != 0
}

// SetDma If 1, SRAM1 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram1Type) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram1FieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram1FieldDmaMask)
	}
}

const (
	RegisterSram1FieldDbgShift = 7
	RegisterSram1FieldDbgMask  = 0x80
)

// GetDbg If 1, SRAM1 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram1Type) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram1FieldDbgMask) != 0
}

// SetDbg If 1, SRAM1 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram1Type) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram1FieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram1FieldDbgMask)
	}
}

// RegisterSram2Type Control whether debugger, DMA, core 0 and core 1 can access SRAM2, and at what security/privilege levels they can do so. Defaults to fully open access. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterSram2Type uint32

func (r *RegisterSram2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSram2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSram2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSram2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSram2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSram2FieldNsuShift = 0
	RegisterSram2FieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, SRAM2 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterSram2Type) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram2FieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, SRAM2 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterSram2Type) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram2FieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram2FieldNsuMask)
	}
}

const (
	RegisterSram2FieldNspShift = 1
	RegisterSram2FieldNspMask  = 0x2
)

// GetNsp If 1, SRAM2 can be accessed from a Non-secure, Privileged context.
func (r *RegisterSram2Type) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram2FieldNspMask) != 0
}

// SetNsp If 1, SRAM2 can be accessed from a Non-secure, Privileged context.
func (r *RegisterSram2Type) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram2FieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram2FieldNspMask)
	}
}

const (
	RegisterSram2FieldSuShift = 2
	RegisterSram2FieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, SRAM2 can be accessed from a Secure, Unprivileged context.
func (r *RegisterSram2Type) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram2FieldSuMask) != 0
}

// SetSu If 1, and SP is also set, SRAM2 can be accessed from a Secure, Unprivileged context.
func (r *RegisterSram2Type) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram2FieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram2FieldSuMask)
	}
}

const (
	RegisterSram2FieldSpShift = 3
	RegisterSram2FieldSpMask  = 0x8
)

// GetSp If 1, SRAM2 can be accessed from a Secure, Privileged context.
func (r *RegisterSram2Type) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram2FieldSpMask) != 0
}

// SetSp If 1, SRAM2 can be accessed from a Secure, Privileged context.
func (r *RegisterSram2Type) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram2FieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram2FieldSpMask)
	}
}

const (
	RegisterSram2FieldCore0Shift = 4
	RegisterSram2FieldCore0Mask  = 0x10
)

// GetCore0 If 1, SRAM2 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram2Type) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram2FieldCore0Mask) != 0
}

// SetCore0 If 1, SRAM2 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram2Type) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram2FieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram2FieldCore0Mask)
	}
}

const (
	RegisterSram2FieldCore1Shift = 5
	RegisterSram2FieldCore1Mask  = 0x20
)

// GetCore1 If 1, SRAM2 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram2Type) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram2FieldCore1Mask) != 0
}

// SetCore1 If 1, SRAM2 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram2Type) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram2FieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram2FieldCore1Mask)
	}
}

const (
	RegisterSram2FieldDmaShift = 6
	RegisterSram2FieldDmaMask  = 0x40
)

// GetDma If 1, SRAM2 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram2Type) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram2FieldDmaMask) != 0
}

// SetDma If 1, SRAM2 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram2Type) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram2FieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram2FieldDmaMask)
	}
}

const (
	RegisterSram2FieldDbgShift = 7
	RegisterSram2FieldDbgMask  = 0x80
)

// GetDbg If 1, SRAM2 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram2Type) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram2FieldDbgMask) != 0
}

// SetDbg If 1, SRAM2 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram2Type) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram2FieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram2FieldDbgMask)
	}
}

// RegisterSram3Type Control whether debugger, DMA, core 0 and core 1 can access SRAM3, and at what security/privilege levels they can do so. Defaults to fully open access. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterSram3Type uint32

func (r *RegisterSram3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSram3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSram3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSram3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSram3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSram3FieldNsuShift = 0
	RegisterSram3FieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, SRAM3 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterSram3Type) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram3FieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, SRAM3 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterSram3Type) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram3FieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram3FieldNsuMask)
	}
}

const (
	RegisterSram3FieldNspShift = 1
	RegisterSram3FieldNspMask  = 0x2
)

// GetNsp If 1, SRAM3 can be accessed from a Non-secure, Privileged context.
func (r *RegisterSram3Type) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram3FieldNspMask) != 0
}

// SetNsp If 1, SRAM3 can be accessed from a Non-secure, Privileged context.
func (r *RegisterSram3Type) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram3FieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram3FieldNspMask)
	}
}

const (
	RegisterSram3FieldSuShift = 2
	RegisterSram3FieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, SRAM3 can be accessed from a Secure, Unprivileged context.
func (r *RegisterSram3Type) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram3FieldSuMask) != 0
}

// SetSu If 1, and SP is also set, SRAM3 can be accessed from a Secure, Unprivileged context.
func (r *RegisterSram3Type) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram3FieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram3FieldSuMask)
	}
}

const (
	RegisterSram3FieldSpShift = 3
	RegisterSram3FieldSpMask  = 0x8
)

// GetSp If 1, SRAM3 can be accessed from a Secure, Privileged context.
func (r *RegisterSram3Type) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram3FieldSpMask) != 0
}

// SetSp If 1, SRAM3 can be accessed from a Secure, Privileged context.
func (r *RegisterSram3Type) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram3FieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram3FieldSpMask)
	}
}

const (
	RegisterSram3FieldCore0Shift = 4
	RegisterSram3FieldCore0Mask  = 0x10
)

// GetCore0 If 1, SRAM3 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram3Type) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram3FieldCore0Mask) != 0
}

// SetCore0 If 1, SRAM3 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram3Type) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram3FieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram3FieldCore0Mask)
	}
}

const (
	RegisterSram3FieldCore1Shift = 5
	RegisterSram3FieldCore1Mask  = 0x20
)

// GetCore1 If 1, SRAM3 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram3Type) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram3FieldCore1Mask) != 0
}

// SetCore1 If 1, SRAM3 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram3Type) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram3FieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram3FieldCore1Mask)
	}
}

const (
	RegisterSram3FieldDmaShift = 6
	RegisterSram3FieldDmaMask  = 0x40
)

// GetDma If 1, SRAM3 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram3Type) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram3FieldDmaMask) != 0
}

// SetDma If 1, SRAM3 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram3Type) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram3FieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram3FieldDmaMask)
	}
}

const (
	RegisterSram3FieldDbgShift = 7
	RegisterSram3FieldDbgMask  = 0x80
)

// GetDbg If 1, SRAM3 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram3Type) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram3FieldDbgMask) != 0
}

// SetDbg If 1, SRAM3 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram3Type) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram3FieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram3FieldDbgMask)
	}
}

// RegisterSram4Type Control whether debugger, DMA, core 0 and core 1 can access SRAM4, and at what security/privilege levels they can do so. Defaults to fully open access. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterSram4Type uint32

func (r *RegisterSram4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSram4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSram4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSram4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSram4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSram4FieldNsuShift = 0
	RegisterSram4FieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, SRAM4 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterSram4Type) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram4FieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, SRAM4 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterSram4Type) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram4FieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram4FieldNsuMask)
	}
}

const (
	RegisterSram4FieldNspShift = 1
	RegisterSram4FieldNspMask  = 0x2
)

// GetNsp If 1, SRAM4 can be accessed from a Non-secure, Privileged context.
func (r *RegisterSram4Type) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram4FieldNspMask) != 0
}

// SetNsp If 1, SRAM4 can be accessed from a Non-secure, Privileged context.
func (r *RegisterSram4Type) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram4FieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram4FieldNspMask)
	}
}

const (
	RegisterSram4FieldSuShift = 2
	RegisterSram4FieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, SRAM4 can be accessed from a Secure, Unprivileged context.
func (r *RegisterSram4Type) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram4FieldSuMask) != 0
}

// SetSu If 1, and SP is also set, SRAM4 can be accessed from a Secure, Unprivileged context.
func (r *RegisterSram4Type) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram4FieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram4FieldSuMask)
	}
}

const (
	RegisterSram4FieldSpShift = 3
	RegisterSram4FieldSpMask  = 0x8
)

// GetSp If 1, SRAM4 can be accessed from a Secure, Privileged context.
func (r *RegisterSram4Type) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram4FieldSpMask) != 0
}

// SetSp If 1, SRAM4 can be accessed from a Secure, Privileged context.
func (r *RegisterSram4Type) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram4FieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram4FieldSpMask)
	}
}

const (
	RegisterSram4FieldCore0Shift = 4
	RegisterSram4FieldCore0Mask  = 0x10
)

// GetCore0 If 1, SRAM4 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram4Type) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram4FieldCore0Mask) != 0
}

// SetCore0 If 1, SRAM4 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram4Type) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram4FieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram4FieldCore0Mask)
	}
}

const (
	RegisterSram4FieldCore1Shift = 5
	RegisterSram4FieldCore1Mask  = 0x20
)

// GetCore1 If 1, SRAM4 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram4Type) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram4FieldCore1Mask) != 0
}

// SetCore1 If 1, SRAM4 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram4Type) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram4FieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram4FieldCore1Mask)
	}
}

const (
	RegisterSram4FieldDmaShift = 6
	RegisterSram4FieldDmaMask  = 0x40
)

// GetDma If 1, SRAM4 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram4Type) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram4FieldDmaMask) != 0
}

// SetDma If 1, SRAM4 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram4Type) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram4FieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram4FieldDmaMask)
	}
}

const (
	RegisterSram4FieldDbgShift = 7
	RegisterSram4FieldDbgMask  = 0x80
)

// GetDbg If 1, SRAM4 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram4Type) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram4FieldDbgMask) != 0
}

// SetDbg If 1, SRAM4 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram4Type) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram4FieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram4FieldDbgMask)
	}
}

// RegisterSram5Type Control whether debugger, DMA, core 0 and core 1 can access SRAM5, and at what security/privilege levels they can do so. Defaults to fully open access. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterSram5Type uint32

func (r *RegisterSram5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSram5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSram5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSram5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSram5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSram5FieldNsuShift = 0
	RegisterSram5FieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, SRAM5 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterSram5Type) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram5FieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, SRAM5 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterSram5Type) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram5FieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram5FieldNsuMask)
	}
}

const (
	RegisterSram5FieldNspShift = 1
	RegisterSram5FieldNspMask  = 0x2
)

// GetNsp If 1, SRAM5 can be accessed from a Non-secure, Privileged context.
func (r *RegisterSram5Type) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram5FieldNspMask) != 0
}

// SetNsp If 1, SRAM5 can be accessed from a Non-secure, Privileged context.
func (r *RegisterSram5Type) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram5FieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram5FieldNspMask)
	}
}

const (
	RegisterSram5FieldSuShift = 2
	RegisterSram5FieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, SRAM5 can be accessed from a Secure, Unprivileged context.
func (r *RegisterSram5Type) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram5FieldSuMask) != 0
}

// SetSu If 1, and SP is also set, SRAM5 can be accessed from a Secure, Unprivileged context.
func (r *RegisterSram5Type) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram5FieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram5FieldSuMask)
	}
}

const (
	RegisterSram5FieldSpShift = 3
	RegisterSram5FieldSpMask  = 0x8
)

// GetSp If 1, SRAM5 can be accessed from a Secure, Privileged context.
func (r *RegisterSram5Type) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram5FieldSpMask) != 0
}

// SetSp If 1, SRAM5 can be accessed from a Secure, Privileged context.
func (r *RegisterSram5Type) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram5FieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram5FieldSpMask)
	}
}

const (
	RegisterSram5FieldCore0Shift = 4
	RegisterSram5FieldCore0Mask  = 0x10
)

// GetCore0 If 1, SRAM5 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram5Type) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram5FieldCore0Mask) != 0
}

// SetCore0 If 1, SRAM5 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram5Type) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram5FieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram5FieldCore0Mask)
	}
}

const (
	RegisterSram5FieldCore1Shift = 5
	RegisterSram5FieldCore1Mask  = 0x20
)

// GetCore1 If 1, SRAM5 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram5Type) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram5FieldCore1Mask) != 0
}

// SetCore1 If 1, SRAM5 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram5Type) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram5FieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram5FieldCore1Mask)
	}
}

const (
	RegisterSram5FieldDmaShift = 6
	RegisterSram5FieldDmaMask  = 0x40
)

// GetDma If 1, SRAM5 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram5Type) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram5FieldDmaMask) != 0
}

// SetDma If 1, SRAM5 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram5Type) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram5FieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram5FieldDmaMask)
	}
}

const (
	RegisterSram5FieldDbgShift = 7
	RegisterSram5FieldDbgMask  = 0x80
)

// GetDbg If 1, SRAM5 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram5Type) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram5FieldDbgMask) != 0
}

// SetDbg If 1, SRAM5 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram5Type) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram5FieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram5FieldDbgMask)
	}
}

// RegisterSram6Type Control whether debugger, DMA, core 0 and core 1 can access SRAM6, and at what security/privilege levels they can do so. Defaults to fully open access. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterSram6Type uint32

func (r *RegisterSram6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSram6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSram6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSram6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSram6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSram6FieldNsuShift = 0
	RegisterSram6FieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, SRAM6 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterSram6Type) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram6FieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, SRAM6 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterSram6Type) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram6FieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram6FieldNsuMask)
	}
}

const (
	RegisterSram6FieldNspShift = 1
	RegisterSram6FieldNspMask  = 0x2
)

// GetNsp If 1, SRAM6 can be accessed from a Non-secure, Privileged context.
func (r *RegisterSram6Type) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram6FieldNspMask) != 0
}

// SetNsp If 1, SRAM6 can be accessed from a Non-secure, Privileged context.
func (r *RegisterSram6Type) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram6FieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram6FieldNspMask)
	}
}

const (
	RegisterSram6FieldSuShift = 2
	RegisterSram6FieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, SRAM6 can be accessed from a Secure, Unprivileged context.
func (r *RegisterSram6Type) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram6FieldSuMask) != 0
}

// SetSu If 1, and SP is also set, SRAM6 can be accessed from a Secure, Unprivileged context.
func (r *RegisterSram6Type) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram6FieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram6FieldSuMask)
	}
}

const (
	RegisterSram6FieldSpShift = 3
	RegisterSram6FieldSpMask  = 0x8
)

// GetSp If 1, SRAM6 can be accessed from a Secure, Privileged context.
func (r *RegisterSram6Type) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram6FieldSpMask) != 0
}

// SetSp If 1, SRAM6 can be accessed from a Secure, Privileged context.
func (r *RegisterSram6Type) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram6FieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram6FieldSpMask)
	}
}

const (
	RegisterSram6FieldCore0Shift = 4
	RegisterSram6FieldCore0Mask  = 0x10
)

// GetCore0 If 1, SRAM6 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram6Type) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram6FieldCore0Mask) != 0
}

// SetCore0 If 1, SRAM6 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram6Type) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram6FieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram6FieldCore0Mask)
	}
}

const (
	RegisterSram6FieldCore1Shift = 5
	RegisterSram6FieldCore1Mask  = 0x20
)

// GetCore1 If 1, SRAM6 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram6Type) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram6FieldCore1Mask) != 0
}

// SetCore1 If 1, SRAM6 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram6Type) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram6FieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram6FieldCore1Mask)
	}
}

const (
	RegisterSram6FieldDmaShift = 6
	RegisterSram6FieldDmaMask  = 0x40
)

// GetDma If 1, SRAM6 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram6Type) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram6FieldDmaMask) != 0
}

// SetDma If 1, SRAM6 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram6Type) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram6FieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram6FieldDmaMask)
	}
}

const (
	RegisterSram6FieldDbgShift = 7
	RegisterSram6FieldDbgMask  = 0x80
)

// GetDbg If 1, SRAM6 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram6Type) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram6FieldDbgMask) != 0
}

// SetDbg If 1, SRAM6 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram6Type) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram6FieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram6FieldDbgMask)
	}
}

// RegisterSram7Type Control whether debugger, DMA, core 0 and core 1 can access SRAM7, and at what security/privilege levels they can do so. Defaults to fully open access. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterSram7Type uint32

func (r *RegisterSram7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSram7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSram7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSram7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSram7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSram7FieldNsuShift = 0
	RegisterSram7FieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, SRAM7 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterSram7Type) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram7FieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, SRAM7 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterSram7Type) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram7FieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram7FieldNsuMask)
	}
}

const (
	RegisterSram7FieldNspShift = 1
	RegisterSram7FieldNspMask  = 0x2
)

// GetNsp If 1, SRAM7 can be accessed from a Non-secure, Privileged context.
func (r *RegisterSram7Type) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram7FieldNspMask) != 0
}

// SetNsp If 1, SRAM7 can be accessed from a Non-secure, Privileged context.
func (r *RegisterSram7Type) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram7FieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram7FieldNspMask)
	}
}

const (
	RegisterSram7FieldSuShift = 2
	RegisterSram7FieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, SRAM7 can be accessed from a Secure, Unprivileged context.
func (r *RegisterSram7Type) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram7FieldSuMask) != 0
}

// SetSu If 1, and SP is also set, SRAM7 can be accessed from a Secure, Unprivileged context.
func (r *RegisterSram7Type) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram7FieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram7FieldSuMask)
	}
}

const (
	RegisterSram7FieldSpShift = 3
	RegisterSram7FieldSpMask  = 0x8
)

// GetSp If 1, SRAM7 can be accessed from a Secure, Privileged context.
func (r *RegisterSram7Type) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram7FieldSpMask) != 0
}

// SetSp If 1, SRAM7 can be accessed from a Secure, Privileged context.
func (r *RegisterSram7Type) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram7FieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram7FieldSpMask)
	}
}

const (
	RegisterSram7FieldCore0Shift = 4
	RegisterSram7FieldCore0Mask  = 0x10
)

// GetCore0 If 1, SRAM7 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram7Type) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram7FieldCore0Mask) != 0
}

// SetCore0 If 1, SRAM7 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram7Type) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram7FieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram7FieldCore0Mask)
	}
}

const (
	RegisterSram7FieldCore1Shift = 5
	RegisterSram7FieldCore1Mask  = 0x20
)

// GetCore1 If 1, SRAM7 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram7Type) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram7FieldCore1Mask) != 0
}

// SetCore1 If 1, SRAM7 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram7Type) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram7FieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram7FieldCore1Mask)
	}
}

const (
	RegisterSram7FieldDmaShift = 6
	RegisterSram7FieldDmaMask  = 0x40
)

// GetDma If 1, SRAM7 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram7Type) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram7FieldDmaMask) != 0
}

// SetDma If 1, SRAM7 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram7Type) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram7FieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram7FieldDmaMask)
	}
}

const (
	RegisterSram7FieldDbgShift = 7
	RegisterSram7FieldDbgMask  = 0x80
)

// GetDbg If 1, SRAM7 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram7Type) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram7FieldDbgMask) != 0
}

// SetDbg If 1, SRAM7 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram7Type) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram7FieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram7FieldDbgMask)
	}
}

// RegisterSram8Type Control whether debugger, DMA, core 0 and core 1 can access SRAM8, and at what security/privilege levels they can do so. Defaults to fully open access. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterSram8Type uint32

func (r *RegisterSram8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSram8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSram8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSram8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSram8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSram8FieldNsuShift = 0
	RegisterSram8FieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, SRAM8 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterSram8Type) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram8FieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, SRAM8 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterSram8Type) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram8FieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram8FieldNsuMask)
	}
}

const (
	RegisterSram8FieldNspShift = 1
	RegisterSram8FieldNspMask  = 0x2
)

// GetNsp If 1, SRAM8 can be accessed from a Non-secure, Privileged context.
func (r *RegisterSram8Type) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram8FieldNspMask) != 0
}

// SetNsp If 1, SRAM8 can be accessed from a Non-secure, Privileged context.
func (r *RegisterSram8Type) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram8FieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram8FieldNspMask)
	}
}

const (
	RegisterSram8FieldSuShift = 2
	RegisterSram8FieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, SRAM8 can be accessed from a Secure, Unprivileged context.
func (r *RegisterSram8Type) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram8FieldSuMask) != 0
}

// SetSu If 1, and SP is also set, SRAM8 can be accessed from a Secure, Unprivileged context.
func (r *RegisterSram8Type) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram8FieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram8FieldSuMask)
	}
}

const (
	RegisterSram8FieldSpShift = 3
	RegisterSram8FieldSpMask  = 0x8
)

// GetSp If 1, SRAM8 can be accessed from a Secure, Privileged context.
func (r *RegisterSram8Type) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram8FieldSpMask) != 0
}

// SetSp If 1, SRAM8 can be accessed from a Secure, Privileged context.
func (r *RegisterSram8Type) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram8FieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram8FieldSpMask)
	}
}

const (
	RegisterSram8FieldCore0Shift = 4
	RegisterSram8FieldCore0Mask  = 0x10
)

// GetCore0 If 1, SRAM8 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram8Type) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram8FieldCore0Mask) != 0
}

// SetCore0 If 1, SRAM8 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram8Type) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram8FieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram8FieldCore0Mask)
	}
}

const (
	RegisterSram8FieldCore1Shift = 5
	RegisterSram8FieldCore1Mask  = 0x20
)

// GetCore1 If 1, SRAM8 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram8Type) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram8FieldCore1Mask) != 0
}

// SetCore1 If 1, SRAM8 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram8Type) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram8FieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram8FieldCore1Mask)
	}
}

const (
	RegisterSram8FieldDmaShift = 6
	RegisterSram8FieldDmaMask  = 0x40
)

// GetDma If 1, SRAM8 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram8Type) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram8FieldDmaMask) != 0
}

// SetDma If 1, SRAM8 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram8Type) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram8FieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram8FieldDmaMask)
	}
}

const (
	RegisterSram8FieldDbgShift = 7
	RegisterSram8FieldDbgMask  = 0x80
)

// GetDbg If 1, SRAM8 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram8Type) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram8FieldDbgMask) != 0
}

// SetDbg If 1, SRAM8 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram8Type) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram8FieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram8FieldDbgMask)
	}
}

// RegisterSram9Type Control whether debugger, DMA, core 0 and core 1 can access SRAM9, and at what security/privilege levels they can do so. Defaults to fully open access. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterSram9Type uint32

func (r *RegisterSram9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSram9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSram9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSram9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSram9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSram9FieldNsuShift = 0
	RegisterSram9FieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, SRAM9 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterSram9Type) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram9FieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, SRAM9 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterSram9Type) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram9FieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram9FieldNsuMask)
	}
}

const (
	RegisterSram9FieldNspShift = 1
	RegisterSram9FieldNspMask  = 0x2
)

// GetNsp If 1, SRAM9 can be accessed from a Non-secure, Privileged context.
func (r *RegisterSram9Type) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram9FieldNspMask) != 0
}

// SetNsp If 1, SRAM9 can be accessed from a Non-secure, Privileged context.
func (r *RegisterSram9Type) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram9FieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram9FieldNspMask)
	}
}

const (
	RegisterSram9FieldSuShift = 2
	RegisterSram9FieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, SRAM9 can be accessed from a Secure, Unprivileged context.
func (r *RegisterSram9Type) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram9FieldSuMask) != 0
}

// SetSu If 1, and SP is also set, SRAM9 can be accessed from a Secure, Unprivileged context.
func (r *RegisterSram9Type) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram9FieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram9FieldSuMask)
	}
}

const (
	RegisterSram9FieldSpShift = 3
	RegisterSram9FieldSpMask  = 0x8
)

// GetSp If 1, SRAM9 can be accessed from a Secure, Privileged context.
func (r *RegisterSram9Type) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram9FieldSpMask) != 0
}

// SetSp If 1, SRAM9 can be accessed from a Secure, Privileged context.
func (r *RegisterSram9Type) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram9FieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram9FieldSpMask)
	}
}

const (
	RegisterSram9FieldCore0Shift = 4
	RegisterSram9FieldCore0Mask  = 0x10
)

// GetCore0 If 1, SRAM9 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram9Type) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram9FieldCore0Mask) != 0
}

// SetCore0 If 1, SRAM9 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram9Type) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram9FieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram9FieldCore0Mask)
	}
}

const (
	RegisterSram9FieldCore1Shift = 5
	RegisterSram9FieldCore1Mask  = 0x20
)

// GetCore1 If 1, SRAM9 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram9Type) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram9FieldCore1Mask) != 0
}

// SetCore1 If 1, SRAM9 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram9Type) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram9FieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram9FieldCore1Mask)
	}
}

const (
	RegisterSram9FieldDmaShift = 6
	RegisterSram9FieldDmaMask  = 0x40
)

// GetDma If 1, SRAM9 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram9Type) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram9FieldDmaMask) != 0
}

// SetDma If 1, SRAM9 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram9Type) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram9FieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram9FieldDmaMask)
	}
}

const (
	RegisterSram9FieldDbgShift = 7
	RegisterSram9FieldDbgMask  = 0x80
)

// GetDbg If 1, SRAM9 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram9Type) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSram9FieldDbgMask) != 0
}

// SetDbg If 1, SRAM9 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSram9Type) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSram9FieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSram9FieldDbgMask)
	}
}

// RegisterDmaType Control whether debugger, DMA, core 0 and core 1 can access DMA, and at what security/privilege levels they can do so. Defaults to Secure access from any master. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterDmaType uint32

func (r *RegisterDmaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaFieldNsuShift = 0
	RegisterDmaFieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, DMA can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterDmaType) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaFieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, DMA can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterDmaType) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaFieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaFieldNsuMask)
	}
}

const (
	RegisterDmaFieldNspShift = 1
	RegisterDmaFieldNspMask  = 0x2
)

// GetNsp If 1, DMA can be accessed from a Non-secure, Privileged context.
func (r *RegisterDmaType) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaFieldNspMask) != 0
}

// SetNsp If 1, DMA can be accessed from a Non-secure, Privileged context.
func (r *RegisterDmaType) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaFieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaFieldNspMask)
	}
}

const (
	RegisterDmaFieldSuShift = 2
	RegisterDmaFieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, DMA can be accessed from a Secure, Unprivileged context.
func (r *RegisterDmaType) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaFieldSuMask) != 0
}

// SetSu If 1, and SP is also set, DMA can be accessed from a Secure, Unprivileged context.
func (r *RegisterDmaType) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaFieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaFieldSuMask)
	}
}

const (
	RegisterDmaFieldSpShift = 3
	RegisterDmaFieldSpMask  = 0x8
)

// GetSp If 1, DMA can be accessed from a Secure, Privileged context.
func (r *RegisterDmaType) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaFieldSpMask) != 0
}

// SetSp If 1, DMA can be accessed from a Secure, Privileged context.
func (r *RegisterDmaType) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaFieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaFieldSpMask)
	}
}

const (
	RegisterDmaFieldCore0Shift = 4
	RegisterDmaFieldCore0Mask  = 0x10
)

// GetCore0 If 1, DMA can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterDmaType) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaFieldCore0Mask) != 0
}

// SetCore0 If 1, DMA can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterDmaType) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaFieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaFieldCore0Mask)
	}
}

const (
	RegisterDmaFieldCore1Shift = 5
	RegisterDmaFieldCore1Mask  = 0x20
)

// GetCore1 If 1, DMA can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterDmaType) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaFieldCore1Mask) != 0
}

// SetCore1 If 1, DMA can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterDmaType) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaFieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaFieldCore1Mask)
	}
}

const (
	RegisterDmaFieldDmaShift = 6
	RegisterDmaFieldDmaMask  = 0x40
)

// GetDma If 1, DMA can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterDmaType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaFieldDmaMask) != 0
}

// SetDma If 1, DMA can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterDmaType) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaFieldDmaMask)
	}
}

const (
	RegisterDmaFieldDbgShift = 7
	RegisterDmaFieldDbgMask  = 0x80
)

// GetDbg If 1, DMA can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterDmaType) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaFieldDbgMask) != 0
}

// SetDbg If 1, DMA can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterDmaType) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaFieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaFieldDbgMask)
	}
}

// RegisterUsbctrlType Control whether debugger, DMA, core 0 and core 1 can access USBCTRL, and at what security/privilege levels they can do so. Defaults to Secure access from any master. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterUsbctrlType uint32

func (r *RegisterUsbctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsbctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsbctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsbctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsbctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsbctrlFieldNsuShift = 0
	RegisterUsbctrlFieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, USBCTRL can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterUsbctrlType) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbctrlFieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, USBCTRL can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterUsbctrlType) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbctrlFieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbctrlFieldNsuMask)
	}
}

const (
	RegisterUsbctrlFieldNspShift = 1
	RegisterUsbctrlFieldNspMask  = 0x2
)

// GetNsp If 1, USBCTRL can be accessed from a Non-secure, Privileged context.
func (r *RegisterUsbctrlType) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbctrlFieldNspMask) != 0
}

// SetNsp If 1, USBCTRL can be accessed from a Non-secure, Privileged context.
func (r *RegisterUsbctrlType) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbctrlFieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbctrlFieldNspMask)
	}
}

const (
	RegisterUsbctrlFieldSuShift = 2
	RegisterUsbctrlFieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, USBCTRL can be accessed from a Secure, Unprivileged context.
func (r *RegisterUsbctrlType) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbctrlFieldSuMask) != 0
}

// SetSu If 1, and SP is also set, USBCTRL can be accessed from a Secure, Unprivileged context.
func (r *RegisterUsbctrlType) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbctrlFieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbctrlFieldSuMask)
	}
}

const (
	RegisterUsbctrlFieldSpShift = 3
	RegisterUsbctrlFieldSpMask  = 0x8
)

// GetSp If 1, USBCTRL can be accessed from a Secure, Privileged context.
func (r *RegisterUsbctrlType) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbctrlFieldSpMask) != 0
}

// SetSp If 1, USBCTRL can be accessed from a Secure, Privileged context.
func (r *RegisterUsbctrlType) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbctrlFieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbctrlFieldSpMask)
	}
}

const (
	RegisterUsbctrlFieldCore0Shift = 4
	RegisterUsbctrlFieldCore0Mask  = 0x10
)

// GetCore0 If 1, USBCTRL can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterUsbctrlType) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbctrlFieldCore0Mask) != 0
}

// SetCore0 If 1, USBCTRL can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterUsbctrlType) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbctrlFieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbctrlFieldCore0Mask)
	}
}

const (
	RegisterUsbctrlFieldCore1Shift = 5
	RegisterUsbctrlFieldCore1Mask  = 0x20
)

// GetCore1 If 1, USBCTRL can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterUsbctrlType) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbctrlFieldCore1Mask) != 0
}

// SetCore1 If 1, USBCTRL can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterUsbctrlType) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbctrlFieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbctrlFieldCore1Mask)
	}
}

const (
	RegisterUsbctrlFieldDmaShift = 6
	RegisterUsbctrlFieldDmaMask  = 0x40
)

// GetDma If 1, USBCTRL can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterUsbctrlType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbctrlFieldDmaMask) != 0
}

// SetDma If 1, USBCTRL can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterUsbctrlType) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbctrlFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbctrlFieldDmaMask)
	}
}

const (
	RegisterUsbctrlFieldDbgShift = 7
	RegisterUsbctrlFieldDbgMask  = 0x80
)

// GetDbg If 1, USBCTRL can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterUsbctrlType) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbctrlFieldDbgMask) != 0
}

// SetDbg If 1, USBCTRL can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterUsbctrlType) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsbctrlFieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsbctrlFieldDbgMask)
	}
}

// RegisterPio0Type Control whether debugger, DMA, core 0 and core 1 can access PIO0, and at what security/privilege levels they can do so. Defaults to Secure access from any master. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterPio0Type uint32

func (r *RegisterPio0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPio0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPio0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPio0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPio0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPio0FieldNsuShift = 0
	RegisterPio0FieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, PIO0 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterPio0Type) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPio0FieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, PIO0 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterPio0Type) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPio0FieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPio0FieldNsuMask)
	}
}

const (
	RegisterPio0FieldNspShift = 1
	RegisterPio0FieldNspMask  = 0x2
)

// GetNsp If 1, PIO0 can be accessed from a Non-secure, Privileged context.
func (r *RegisterPio0Type) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPio0FieldNspMask) != 0
}

// SetNsp If 1, PIO0 can be accessed from a Non-secure, Privileged context.
func (r *RegisterPio0Type) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPio0FieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPio0FieldNspMask)
	}
}

const (
	RegisterPio0FieldSuShift = 2
	RegisterPio0FieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, PIO0 can be accessed from a Secure, Unprivileged context.
func (r *RegisterPio0Type) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPio0FieldSuMask) != 0
}

// SetSu If 1, and SP is also set, PIO0 can be accessed from a Secure, Unprivileged context.
func (r *RegisterPio0Type) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPio0FieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPio0FieldSuMask)
	}
}

const (
	RegisterPio0FieldSpShift = 3
	RegisterPio0FieldSpMask  = 0x8
)

// GetSp If 1, PIO0 can be accessed from a Secure, Privileged context.
func (r *RegisterPio0Type) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPio0FieldSpMask) != 0
}

// SetSp If 1, PIO0 can be accessed from a Secure, Privileged context.
func (r *RegisterPio0Type) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPio0FieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPio0FieldSpMask)
	}
}

const (
	RegisterPio0FieldCore0Shift = 4
	RegisterPio0FieldCore0Mask  = 0x10
)

// GetCore0 If 1, PIO0 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPio0Type) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPio0FieldCore0Mask) != 0
}

// SetCore0 If 1, PIO0 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPio0Type) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPio0FieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPio0FieldCore0Mask)
	}
}

const (
	RegisterPio0FieldCore1Shift = 5
	RegisterPio0FieldCore1Mask  = 0x20
)

// GetCore1 If 1, PIO0 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPio0Type) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPio0FieldCore1Mask) != 0
}

// SetCore1 If 1, PIO0 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPio0Type) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPio0FieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPio0FieldCore1Mask)
	}
}

const (
	RegisterPio0FieldDmaShift = 6
	RegisterPio0FieldDmaMask  = 0x40
)

// GetDma If 1, PIO0 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPio0Type) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPio0FieldDmaMask) != 0
}

// SetDma If 1, PIO0 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPio0Type) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPio0FieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPio0FieldDmaMask)
	}
}

const (
	RegisterPio0FieldDbgShift = 7
	RegisterPio0FieldDbgMask  = 0x80
)

// GetDbg If 1, PIO0 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPio0Type) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPio0FieldDbgMask) != 0
}

// SetDbg If 1, PIO0 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPio0Type) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPio0FieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPio0FieldDbgMask)
	}
}

// RegisterPio1Type Control whether debugger, DMA, core 0 and core 1 can access PIO1, and at what security/privilege levels they can do so. Defaults to Secure access from any master. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterPio1Type uint32

func (r *RegisterPio1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPio1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPio1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPio1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPio1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPio1FieldNsuShift = 0
	RegisterPio1FieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, PIO1 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterPio1Type) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPio1FieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, PIO1 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterPio1Type) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPio1FieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPio1FieldNsuMask)
	}
}

const (
	RegisterPio1FieldNspShift = 1
	RegisterPio1FieldNspMask  = 0x2
)

// GetNsp If 1, PIO1 can be accessed from a Non-secure, Privileged context.
func (r *RegisterPio1Type) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPio1FieldNspMask) != 0
}

// SetNsp If 1, PIO1 can be accessed from a Non-secure, Privileged context.
func (r *RegisterPio1Type) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPio1FieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPio1FieldNspMask)
	}
}

const (
	RegisterPio1FieldSuShift = 2
	RegisterPio1FieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, PIO1 can be accessed from a Secure, Unprivileged context.
func (r *RegisterPio1Type) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPio1FieldSuMask) != 0
}

// SetSu If 1, and SP is also set, PIO1 can be accessed from a Secure, Unprivileged context.
func (r *RegisterPio1Type) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPio1FieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPio1FieldSuMask)
	}
}

const (
	RegisterPio1FieldSpShift = 3
	RegisterPio1FieldSpMask  = 0x8
)

// GetSp If 1, PIO1 can be accessed from a Secure, Privileged context.
func (r *RegisterPio1Type) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPio1FieldSpMask) != 0
}

// SetSp If 1, PIO1 can be accessed from a Secure, Privileged context.
func (r *RegisterPio1Type) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPio1FieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPio1FieldSpMask)
	}
}

const (
	RegisterPio1FieldCore0Shift = 4
	RegisterPio1FieldCore0Mask  = 0x10
)

// GetCore0 If 1, PIO1 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPio1Type) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPio1FieldCore0Mask) != 0
}

// SetCore0 If 1, PIO1 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPio1Type) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPio1FieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPio1FieldCore0Mask)
	}
}

const (
	RegisterPio1FieldCore1Shift = 5
	RegisterPio1FieldCore1Mask  = 0x20
)

// GetCore1 If 1, PIO1 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPio1Type) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPio1FieldCore1Mask) != 0
}

// SetCore1 If 1, PIO1 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPio1Type) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPio1FieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPio1FieldCore1Mask)
	}
}

const (
	RegisterPio1FieldDmaShift = 6
	RegisterPio1FieldDmaMask  = 0x40
)

// GetDma If 1, PIO1 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPio1Type) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPio1FieldDmaMask) != 0
}

// SetDma If 1, PIO1 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPio1Type) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPio1FieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPio1FieldDmaMask)
	}
}

const (
	RegisterPio1FieldDbgShift = 7
	RegisterPio1FieldDbgMask  = 0x80
)

// GetDbg If 1, PIO1 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPio1Type) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPio1FieldDbgMask) != 0
}

// SetDbg If 1, PIO1 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPio1Type) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPio1FieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPio1FieldDbgMask)
	}
}

// RegisterPio2Type Control whether debugger, DMA, core 0 and core 1 can access PIO2, and at what security/privilege levels they can do so. Defaults to Secure access from any master. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterPio2Type uint32

func (r *RegisterPio2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPio2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPio2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPio2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPio2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPio2FieldNsuShift = 0
	RegisterPio2FieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, PIO2 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterPio2Type) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPio2FieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, PIO2 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterPio2Type) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPio2FieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPio2FieldNsuMask)
	}
}

const (
	RegisterPio2FieldNspShift = 1
	RegisterPio2FieldNspMask  = 0x2
)

// GetNsp If 1, PIO2 can be accessed from a Non-secure, Privileged context.
func (r *RegisterPio2Type) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPio2FieldNspMask) != 0
}

// SetNsp If 1, PIO2 can be accessed from a Non-secure, Privileged context.
func (r *RegisterPio2Type) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPio2FieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPio2FieldNspMask)
	}
}

const (
	RegisterPio2FieldSuShift = 2
	RegisterPio2FieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, PIO2 can be accessed from a Secure, Unprivileged context.
func (r *RegisterPio2Type) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPio2FieldSuMask) != 0
}

// SetSu If 1, and SP is also set, PIO2 can be accessed from a Secure, Unprivileged context.
func (r *RegisterPio2Type) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPio2FieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPio2FieldSuMask)
	}
}

const (
	RegisterPio2FieldSpShift = 3
	RegisterPio2FieldSpMask  = 0x8
)

// GetSp If 1, PIO2 can be accessed from a Secure, Privileged context.
func (r *RegisterPio2Type) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPio2FieldSpMask) != 0
}

// SetSp If 1, PIO2 can be accessed from a Secure, Privileged context.
func (r *RegisterPio2Type) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPio2FieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPio2FieldSpMask)
	}
}

const (
	RegisterPio2FieldCore0Shift = 4
	RegisterPio2FieldCore0Mask  = 0x10
)

// GetCore0 If 1, PIO2 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPio2Type) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPio2FieldCore0Mask) != 0
}

// SetCore0 If 1, PIO2 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPio2Type) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPio2FieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPio2FieldCore0Mask)
	}
}

const (
	RegisterPio2FieldCore1Shift = 5
	RegisterPio2FieldCore1Mask  = 0x20
)

// GetCore1 If 1, PIO2 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPio2Type) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPio2FieldCore1Mask) != 0
}

// SetCore1 If 1, PIO2 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPio2Type) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPio2FieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPio2FieldCore1Mask)
	}
}

const (
	RegisterPio2FieldDmaShift = 6
	RegisterPio2FieldDmaMask  = 0x40
)

// GetDma If 1, PIO2 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPio2Type) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPio2FieldDmaMask) != 0
}

// SetDma If 1, PIO2 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPio2Type) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPio2FieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPio2FieldDmaMask)
	}
}

const (
	RegisterPio2FieldDbgShift = 7
	RegisterPio2FieldDbgMask  = 0x80
)

// GetDbg If 1, PIO2 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPio2Type) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPio2FieldDbgMask) != 0
}

// SetDbg If 1, PIO2 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPio2Type) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPio2FieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPio2FieldDbgMask)
	}
}

// RegisterCoresighttraceType Control whether debugger, DMA, core 0 and core 1 can access CORESIGHT_TRACE, and at what security/privilege levels they can do so. Defaults to Secure, Privileged processor or debug access only. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterCoresighttraceType uint32

func (r *RegisterCoresighttraceType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCoresighttraceType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCoresighttraceType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCoresighttraceType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCoresighttraceType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCoresighttraceFieldNsuShift = 0
	RegisterCoresighttraceFieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, CORESIGHT_TRACE can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterCoresighttraceType) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCoresighttraceFieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, CORESIGHT_TRACE can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterCoresighttraceType) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCoresighttraceFieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCoresighttraceFieldNsuMask)
	}
}

const (
	RegisterCoresighttraceFieldNspShift = 1
	RegisterCoresighttraceFieldNspMask  = 0x2
)

// GetNsp If 1, CORESIGHT_TRACE can be accessed from a Non-secure, Privileged context.
func (r *RegisterCoresighttraceType) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCoresighttraceFieldNspMask) != 0
}

// SetNsp If 1, CORESIGHT_TRACE can be accessed from a Non-secure, Privileged context.
func (r *RegisterCoresighttraceType) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCoresighttraceFieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCoresighttraceFieldNspMask)
	}
}

const (
	RegisterCoresighttraceFieldSuShift = 2
	RegisterCoresighttraceFieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, CORESIGHT_TRACE can be accessed from a Secure, Unprivileged context.
func (r *RegisterCoresighttraceType) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCoresighttraceFieldSuMask) != 0
}

// SetSu If 1, and SP is also set, CORESIGHT_TRACE can be accessed from a Secure, Unprivileged context.
func (r *RegisterCoresighttraceType) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCoresighttraceFieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCoresighttraceFieldSuMask)
	}
}

const (
	RegisterCoresighttraceFieldSpShift = 3
	RegisterCoresighttraceFieldSpMask  = 0x8
)

// GetSp If 1, CORESIGHT_TRACE can be accessed from a Secure, Privileged context.
func (r *RegisterCoresighttraceType) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCoresighttraceFieldSpMask) != 0
}

// SetSp If 1, CORESIGHT_TRACE can be accessed from a Secure, Privileged context.
func (r *RegisterCoresighttraceType) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCoresighttraceFieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCoresighttraceFieldSpMask)
	}
}

const (
	RegisterCoresighttraceFieldCore0Shift = 4
	RegisterCoresighttraceFieldCore0Mask  = 0x10
)

// GetCore0 If 1, CORESIGHT_TRACE can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterCoresighttraceType) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCoresighttraceFieldCore0Mask) != 0
}

// SetCore0 If 1, CORESIGHT_TRACE can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterCoresighttraceType) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCoresighttraceFieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCoresighttraceFieldCore0Mask)
	}
}

const (
	RegisterCoresighttraceFieldCore1Shift = 5
	RegisterCoresighttraceFieldCore1Mask  = 0x20
)

// GetCore1 If 1, CORESIGHT_TRACE can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterCoresighttraceType) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCoresighttraceFieldCore1Mask) != 0
}

// SetCore1 If 1, CORESIGHT_TRACE can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterCoresighttraceType) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCoresighttraceFieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCoresighttraceFieldCore1Mask)
	}
}

const (
	RegisterCoresighttraceFieldDmaShift = 6
	RegisterCoresighttraceFieldDmaMask  = 0x40
)

// GetDma If 1, CORESIGHT_TRACE can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterCoresighttraceType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCoresighttraceFieldDmaMask) != 0
}

// SetDma If 1, CORESIGHT_TRACE can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterCoresighttraceType) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCoresighttraceFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCoresighttraceFieldDmaMask)
	}
}

const (
	RegisterCoresighttraceFieldDbgShift = 7
	RegisterCoresighttraceFieldDbgMask  = 0x80
)

// GetDbg If 1, CORESIGHT_TRACE can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterCoresighttraceType) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCoresighttraceFieldDbgMask) != 0
}

// SetDbg If 1, CORESIGHT_TRACE can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterCoresighttraceType) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCoresighttraceFieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCoresighttraceFieldDbgMask)
	}
}

// RegisterCoresightperiphType Control whether debugger, DMA, core 0 and core 1 can access CORESIGHT_PERIPH, and at what security/privilege levels they can do so. Defaults to Secure, Privileged processor or debug access only. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterCoresightperiphType uint32

func (r *RegisterCoresightperiphType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCoresightperiphType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCoresightperiphType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCoresightperiphType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCoresightperiphType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCoresightperiphFieldNsuShift = 0
	RegisterCoresightperiphFieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, CORESIGHT_PERIPH can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterCoresightperiphType) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCoresightperiphFieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, CORESIGHT_PERIPH can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterCoresightperiphType) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCoresightperiphFieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCoresightperiphFieldNsuMask)
	}
}

const (
	RegisterCoresightperiphFieldNspShift = 1
	RegisterCoresightperiphFieldNspMask  = 0x2
)

// GetNsp If 1, CORESIGHT_PERIPH can be accessed from a Non-secure, Privileged context.
func (r *RegisterCoresightperiphType) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCoresightperiphFieldNspMask) != 0
}

// SetNsp If 1, CORESIGHT_PERIPH can be accessed from a Non-secure, Privileged context.
func (r *RegisterCoresightperiphType) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCoresightperiphFieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCoresightperiphFieldNspMask)
	}
}

const (
	RegisterCoresightperiphFieldSuShift = 2
	RegisterCoresightperiphFieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, CORESIGHT_PERIPH can be accessed from a Secure, Unprivileged context.
func (r *RegisterCoresightperiphType) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCoresightperiphFieldSuMask) != 0
}

// SetSu If 1, and SP is also set, CORESIGHT_PERIPH can be accessed from a Secure, Unprivileged context.
func (r *RegisterCoresightperiphType) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCoresightperiphFieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCoresightperiphFieldSuMask)
	}
}

const (
	RegisterCoresightperiphFieldSpShift = 3
	RegisterCoresightperiphFieldSpMask  = 0x8
)

// GetSp If 1, CORESIGHT_PERIPH can be accessed from a Secure, Privileged context.
func (r *RegisterCoresightperiphType) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCoresightperiphFieldSpMask) != 0
}

// SetSp If 1, CORESIGHT_PERIPH can be accessed from a Secure, Privileged context.
func (r *RegisterCoresightperiphType) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCoresightperiphFieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCoresightperiphFieldSpMask)
	}
}

const (
	RegisterCoresightperiphFieldCore0Shift = 4
	RegisterCoresightperiphFieldCore0Mask  = 0x10
)

// GetCore0 If 1, CORESIGHT_PERIPH can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterCoresightperiphType) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCoresightperiphFieldCore0Mask) != 0
}

// SetCore0 If 1, CORESIGHT_PERIPH can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterCoresightperiphType) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCoresightperiphFieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCoresightperiphFieldCore0Mask)
	}
}

const (
	RegisterCoresightperiphFieldCore1Shift = 5
	RegisterCoresightperiphFieldCore1Mask  = 0x20
)

// GetCore1 If 1, CORESIGHT_PERIPH can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterCoresightperiphType) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCoresightperiphFieldCore1Mask) != 0
}

// SetCore1 If 1, CORESIGHT_PERIPH can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterCoresightperiphType) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCoresightperiphFieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCoresightperiphFieldCore1Mask)
	}
}

const (
	RegisterCoresightperiphFieldDmaShift = 6
	RegisterCoresightperiphFieldDmaMask  = 0x40
)

// GetDma If 1, CORESIGHT_PERIPH can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterCoresightperiphType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCoresightperiphFieldDmaMask) != 0
}

// SetDma If 1, CORESIGHT_PERIPH can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterCoresightperiphType) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCoresightperiphFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCoresightperiphFieldDmaMask)
	}
}

const (
	RegisterCoresightperiphFieldDbgShift = 7
	RegisterCoresightperiphFieldDbgMask  = 0x80
)

// GetDbg If 1, CORESIGHT_PERIPH can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterCoresightperiphType) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCoresightperiphFieldDbgMask) != 0
}

// SetDbg If 1, CORESIGHT_PERIPH can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterCoresightperiphType) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCoresightperiphFieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCoresightperiphFieldDbgMask)
	}
}

// RegisterSysinfoType Control whether debugger, DMA, core 0 and core 1 can access SYSINFO, and at what security/privilege levels they can do so. Defaults to fully open access. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterSysinfoType uint32

func (r *RegisterSysinfoType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSysinfoType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSysinfoType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSysinfoType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSysinfoType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSysinfoFieldNsuShift = 0
	RegisterSysinfoFieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, SYSINFO can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterSysinfoType) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysinfoFieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, SYSINFO can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterSysinfoType) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSysinfoFieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSysinfoFieldNsuMask)
	}
}

const (
	RegisterSysinfoFieldNspShift = 1
	RegisterSysinfoFieldNspMask  = 0x2
)

// GetNsp If 1, SYSINFO can be accessed from a Non-secure, Privileged context.
func (r *RegisterSysinfoType) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysinfoFieldNspMask) != 0
}

// SetNsp If 1, SYSINFO can be accessed from a Non-secure, Privileged context.
func (r *RegisterSysinfoType) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSysinfoFieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSysinfoFieldNspMask)
	}
}

const (
	RegisterSysinfoFieldSuShift = 2
	RegisterSysinfoFieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, SYSINFO can be accessed from a Secure, Unprivileged context.
func (r *RegisterSysinfoType) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysinfoFieldSuMask) != 0
}

// SetSu If 1, and SP is also set, SYSINFO can be accessed from a Secure, Unprivileged context.
func (r *RegisterSysinfoType) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSysinfoFieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSysinfoFieldSuMask)
	}
}

const (
	RegisterSysinfoFieldSpShift = 3
	RegisterSysinfoFieldSpMask  = 0x8
)

// GetSp If 1, SYSINFO can be accessed from a Secure, Privileged context.
func (r *RegisterSysinfoType) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysinfoFieldSpMask) != 0
}

// SetSp If 1, SYSINFO can be accessed from a Secure, Privileged context.
func (r *RegisterSysinfoType) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSysinfoFieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSysinfoFieldSpMask)
	}
}

const (
	RegisterSysinfoFieldCore0Shift = 4
	RegisterSysinfoFieldCore0Mask  = 0x10
)

// GetCore0 If 1, SYSINFO can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSysinfoType) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysinfoFieldCore0Mask) != 0
}

// SetCore0 If 1, SYSINFO can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSysinfoType) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSysinfoFieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSysinfoFieldCore0Mask)
	}
}

const (
	RegisterSysinfoFieldCore1Shift = 5
	RegisterSysinfoFieldCore1Mask  = 0x20
)

// GetCore1 If 1, SYSINFO can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSysinfoType) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysinfoFieldCore1Mask) != 0
}

// SetCore1 If 1, SYSINFO can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSysinfoType) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSysinfoFieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSysinfoFieldCore1Mask)
	}
}

const (
	RegisterSysinfoFieldDmaShift = 6
	RegisterSysinfoFieldDmaMask  = 0x40
)

// GetDma If 1, SYSINFO can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSysinfoType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysinfoFieldDmaMask) != 0
}

// SetDma If 1, SYSINFO can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSysinfoType) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSysinfoFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSysinfoFieldDmaMask)
	}
}

const (
	RegisterSysinfoFieldDbgShift = 7
	RegisterSysinfoFieldDbgMask  = 0x80
)

// GetDbg If 1, SYSINFO can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSysinfoType) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSysinfoFieldDbgMask) != 0
}

// SetDbg If 1, SYSINFO can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSysinfoType) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSysinfoFieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSysinfoFieldDbgMask)
	}
}

// RegisterResetsType Control whether debugger, DMA, core 0 and core 1 can access RESETS, and at what security/privilege levels they can do so. Defaults to Secure access from any master. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterResetsType uint32

func (r *RegisterResetsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterResetsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterResetsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterResetsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterResetsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterResetsFieldNsuShift = 0
	RegisterResetsFieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, RESETS can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterResetsType) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetsFieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, RESETS can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterResetsType) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetsFieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetsFieldNsuMask)
	}
}

const (
	RegisterResetsFieldNspShift = 1
	RegisterResetsFieldNspMask  = 0x2
)

// GetNsp If 1, RESETS can be accessed from a Non-secure, Privileged context.
func (r *RegisterResetsType) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetsFieldNspMask) != 0
}

// SetNsp If 1, RESETS can be accessed from a Non-secure, Privileged context.
func (r *RegisterResetsType) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetsFieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetsFieldNspMask)
	}
}

const (
	RegisterResetsFieldSuShift = 2
	RegisterResetsFieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, RESETS can be accessed from a Secure, Unprivileged context.
func (r *RegisterResetsType) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetsFieldSuMask) != 0
}

// SetSu If 1, and SP is also set, RESETS can be accessed from a Secure, Unprivileged context.
func (r *RegisterResetsType) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetsFieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetsFieldSuMask)
	}
}

const (
	RegisterResetsFieldSpShift = 3
	RegisterResetsFieldSpMask  = 0x8
)

// GetSp If 1, RESETS can be accessed from a Secure, Privileged context.
func (r *RegisterResetsType) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetsFieldSpMask) != 0
}

// SetSp If 1, RESETS can be accessed from a Secure, Privileged context.
func (r *RegisterResetsType) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetsFieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetsFieldSpMask)
	}
}

const (
	RegisterResetsFieldCore0Shift = 4
	RegisterResetsFieldCore0Mask  = 0x10
)

// GetCore0 If 1, RESETS can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterResetsType) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetsFieldCore0Mask) != 0
}

// SetCore0 If 1, RESETS can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterResetsType) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetsFieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetsFieldCore0Mask)
	}
}

const (
	RegisterResetsFieldCore1Shift = 5
	RegisterResetsFieldCore1Mask  = 0x20
)

// GetCore1 If 1, RESETS can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterResetsType) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetsFieldCore1Mask) != 0
}

// SetCore1 If 1, RESETS can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterResetsType) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetsFieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetsFieldCore1Mask)
	}
}

const (
	RegisterResetsFieldDmaShift = 6
	RegisterResetsFieldDmaMask  = 0x40
)

// GetDma If 1, RESETS can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterResetsType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetsFieldDmaMask) != 0
}

// SetDma If 1, RESETS can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterResetsType) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetsFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetsFieldDmaMask)
	}
}

const (
	RegisterResetsFieldDbgShift = 7
	RegisterResetsFieldDbgMask  = 0x80
)

// GetDbg If 1, RESETS can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterResetsType) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterResetsFieldDbgMask) != 0
}

// SetDbg If 1, RESETS can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterResetsType) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterResetsFieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterResetsFieldDbgMask)
	}
}

// RegisterIobank0Type Control whether debugger, DMA, core 0 and core 1 can access IO_BANK0, and at what security/privilege levels they can do so. Defaults to Secure access from any master. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterIobank0Type uint32

func (r *RegisterIobank0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIobank0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIobank0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIobank0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIobank0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIobank0FieldNsuShift = 0
	RegisterIobank0FieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, IO_BANK0 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterIobank0Type) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIobank0FieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, IO_BANK0 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterIobank0Type) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIobank0FieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIobank0FieldNsuMask)
	}
}

const (
	RegisterIobank0FieldNspShift = 1
	RegisterIobank0FieldNspMask  = 0x2
)

// GetNsp If 1, IO_BANK0 can be accessed from a Non-secure, Privileged context.
func (r *RegisterIobank0Type) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIobank0FieldNspMask) != 0
}

// SetNsp If 1, IO_BANK0 can be accessed from a Non-secure, Privileged context.
func (r *RegisterIobank0Type) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIobank0FieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIobank0FieldNspMask)
	}
}

const (
	RegisterIobank0FieldSuShift = 2
	RegisterIobank0FieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, IO_BANK0 can be accessed from a Secure, Unprivileged context.
func (r *RegisterIobank0Type) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIobank0FieldSuMask) != 0
}

// SetSu If 1, and SP is also set, IO_BANK0 can be accessed from a Secure, Unprivileged context.
func (r *RegisterIobank0Type) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIobank0FieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIobank0FieldSuMask)
	}
}

const (
	RegisterIobank0FieldSpShift = 3
	RegisterIobank0FieldSpMask  = 0x8
)

// GetSp If 1, IO_BANK0 can be accessed from a Secure, Privileged context.
func (r *RegisterIobank0Type) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIobank0FieldSpMask) != 0
}

// SetSp If 1, IO_BANK0 can be accessed from a Secure, Privileged context.
func (r *RegisterIobank0Type) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIobank0FieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIobank0FieldSpMask)
	}
}

const (
	RegisterIobank0FieldCore0Shift = 4
	RegisterIobank0FieldCore0Mask  = 0x10
)

// GetCore0 If 1, IO_BANK0 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterIobank0Type) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIobank0FieldCore0Mask) != 0
}

// SetCore0 If 1, IO_BANK0 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterIobank0Type) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIobank0FieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIobank0FieldCore0Mask)
	}
}

const (
	RegisterIobank0FieldCore1Shift = 5
	RegisterIobank0FieldCore1Mask  = 0x20
)

// GetCore1 If 1, IO_BANK0 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterIobank0Type) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIobank0FieldCore1Mask) != 0
}

// SetCore1 If 1, IO_BANK0 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterIobank0Type) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIobank0FieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIobank0FieldCore1Mask)
	}
}

const (
	RegisterIobank0FieldDmaShift = 6
	RegisterIobank0FieldDmaMask  = 0x40
)

// GetDma If 1, IO_BANK0 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterIobank0Type) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIobank0FieldDmaMask) != 0
}

// SetDma If 1, IO_BANK0 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterIobank0Type) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIobank0FieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIobank0FieldDmaMask)
	}
}

const (
	RegisterIobank0FieldDbgShift = 7
	RegisterIobank0FieldDbgMask  = 0x80
)

// GetDbg If 1, IO_BANK0 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterIobank0Type) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIobank0FieldDbgMask) != 0
}

// SetDbg If 1, IO_BANK0 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterIobank0Type) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIobank0FieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIobank0FieldDbgMask)
	}
}

// RegisterIobank1Type Control whether debugger, DMA, core 0 and core 1 can access IO_BANK1, and at what security/privilege levels they can do so. Defaults to Secure access from any master. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterIobank1Type uint32

func (r *RegisterIobank1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIobank1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIobank1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIobank1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIobank1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIobank1FieldNsuShift = 0
	RegisterIobank1FieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, IO_BANK1 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterIobank1Type) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIobank1FieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, IO_BANK1 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterIobank1Type) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIobank1FieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIobank1FieldNsuMask)
	}
}

const (
	RegisterIobank1FieldNspShift = 1
	RegisterIobank1FieldNspMask  = 0x2
)

// GetNsp If 1, IO_BANK1 can be accessed from a Non-secure, Privileged context.
func (r *RegisterIobank1Type) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIobank1FieldNspMask) != 0
}

// SetNsp If 1, IO_BANK1 can be accessed from a Non-secure, Privileged context.
func (r *RegisterIobank1Type) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIobank1FieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIobank1FieldNspMask)
	}
}

const (
	RegisterIobank1FieldSuShift = 2
	RegisterIobank1FieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, IO_BANK1 can be accessed from a Secure, Unprivileged context.
func (r *RegisterIobank1Type) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIobank1FieldSuMask) != 0
}

// SetSu If 1, and SP is also set, IO_BANK1 can be accessed from a Secure, Unprivileged context.
func (r *RegisterIobank1Type) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIobank1FieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIobank1FieldSuMask)
	}
}

const (
	RegisterIobank1FieldSpShift = 3
	RegisterIobank1FieldSpMask  = 0x8
)

// GetSp If 1, IO_BANK1 can be accessed from a Secure, Privileged context.
func (r *RegisterIobank1Type) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIobank1FieldSpMask) != 0
}

// SetSp If 1, IO_BANK1 can be accessed from a Secure, Privileged context.
func (r *RegisterIobank1Type) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIobank1FieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIobank1FieldSpMask)
	}
}

const (
	RegisterIobank1FieldCore0Shift = 4
	RegisterIobank1FieldCore0Mask  = 0x10
)

// GetCore0 If 1, IO_BANK1 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterIobank1Type) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIobank1FieldCore0Mask) != 0
}

// SetCore0 If 1, IO_BANK1 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterIobank1Type) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIobank1FieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIobank1FieldCore0Mask)
	}
}

const (
	RegisterIobank1FieldCore1Shift = 5
	RegisterIobank1FieldCore1Mask  = 0x20
)

// GetCore1 If 1, IO_BANK1 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterIobank1Type) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIobank1FieldCore1Mask) != 0
}

// SetCore1 If 1, IO_BANK1 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterIobank1Type) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIobank1FieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIobank1FieldCore1Mask)
	}
}

const (
	RegisterIobank1FieldDmaShift = 6
	RegisterIobank1FieldDmaMask  = 0x40
)

// GetDma If 1, IO_BANK1 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterIobank1Type) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIobank1FieldDmaMask) != 0
}

// SetDma If 1, IO_BANK1 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterIobank1Type) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIobank1FieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIobank1FieldDmaMask)
	}
}

const (
	RegisterIobank1FieldDbgShift = 7
	RegisterIobank1FieldDbgMask  = 0x80
)

// GetDbg If 1, IO_BANK1 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterIobank1Type) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIobank1FieldDbgMask) != 0
}

// SetDbg If 1, IO_BANK1 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterIobank1Type) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIobank1FieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIobank1FieldDbgMask)
	}
}

// RegisterPadsbank0Type Control whether debugger, DMA, core 0 and core 1 can access PADS_BANK0, and at what security/privilege levels they can do so. Defaults to Secure access from any master. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterPadsbank0Type uint32

func (r *RegisterPadsbank0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPadsbank0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPadsbank0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPadsbank0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPadsbank0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPadsbank0FieldNsuShift = 0
	RegisterPadsbank0FieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, PADS_BANK0 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterPadsbank0Type) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadsbank0FieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, PADS_BANK0 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterPadsbank0Type) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadsbank0FieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadsbank0FieldNsuMask)
	}
}

const (
	RegisterPadsbank0FieldNspShift = 1
	RegisterPadsbank0FieldNspMask  = 0x2
)

// GetNsp If 1, PADS_BANK0 can be accessed from a Non-secure, Privileged context.
func (r *RegisterPadsbank0Type) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadsbank0FieldNspMask) != 0
}

// SetNsp If 1, PADS_BANK0 can be accessed from a Non-secure, Privileged context.
func (r *RegisterPadsbank0Type) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadsbank0FieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadsbank0FieldNspMask)
	}
}

const (
	RegisterPadsbank0FieldSuShift = 2
	RegisterPadsbank0FieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, PADS_BANK0 can be accessed from a Secure, Unprivileged context.
func (r *RegisterPadsbank0Type) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadsbank0FieldSuMask) != 0
}

// SetSu If 1, and SP is also set, PADS_BANK0 can be accessed from a Secure, Unprivileged context.
func (r *RegisterPadsbank0Type) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadsbank0FieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadsbank0FieldSuMask)
	}
}

const (
	RegisterPadsbank0FieldSpShift = 3
	RegisterPadsbank0FieldSpMask  = 0x8
)

// GetSp If 1, PADS_BANK0 can be accessed from a Secure, Privileged context.
func (r *RegisterPadsbank0Type) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadsbank0FieldSpMask) != 0
}

// SetSp If 1, PADS_BANK0 can be accessed from a Secure, Privileged context.
func (r *RegisterPadsbank0Type) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadsbank0FieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadsbank0FieldSpMask)
	}
}

const (
	RegisterPadsbank0FieldCore0Shift = 4
	RegisterPadsbank0FieldCore0Mask  = 0x10
)

// GetCore0 If 1, PADS_BANK0 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPadsbank0Type) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadsbank0FieldCore0Mask) != 0
}

// SetCore0 If 1, PADS_BANK0 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPadsbank0Type) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadsbank0FieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadsbank0FieldCore0Mask)
	}
}

const (
	RegisterPadsbank0FieldCore1Shift = 5
	RegisterPadsbank0FieldCore1Mask  = 0x20
)

// GetCore1 If 1, PADS_BANK0 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPadsbank0Type) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadsbank0FieldCore1Mask) != 0
}

// SetCore1 If 1, PADS_BANK0 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPadsbank0Type) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadsbank0FieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadsbank0FieldCore1Mask)
	}
}

const (
	RegisterPadsbank0FieldDmaShift = 6
	RegisterPadsbank0FieldDmaMask  = 0x40
)

// GetDma If 1, PADS_BANK0 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPadsbank0Type) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadsbank0FieldDmaMask) != 0
}

// SetDma If 1, PADS_BANK0 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPadsbank0Type) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadsbank0FieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadsbank0FieldDmaMask)
	}
}

const (
	RegisterPadsbank0FieldDbgShift = 7
	RegisterPadsbank0FieldDbgMask  = 0x80
)

// GetDbg If 1, PADS_BANK0 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPadsbank0Type) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadsbank0FieldDbgMask) != 0
}

// SetDbg If 1, PADS_BANK0 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPadsbank0Type) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadsbank0FieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadsbank0FieldDbgMask)
	}
}

// RegisterPadsqspiType Control whether debugger, DMA, core 0 and core 1 can access PADS_QSPI, and at what security/privilege levels they can do so. Defaults to Secure access from any master. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterPadsqspiType uint32

func (r *RegisterPadsqspiType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPadsqspiType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPadsqspiType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPadsqspiType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPadsqspiType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPadsqspiFieldNsuShift = 0
	RegisterPadsqspiFieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, PADS_QSPI can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterPadsqspiType) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadsqspiFieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, PADS_QSPI can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterPadsqspiType) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadsqspiFieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadsqspiFieldNsuMask)
	}
}

const (
	RegisterPadsqspiFieldNspShift = 1
	RegisterPadsqspiFieldNspMask  = 0x2
)

// GetNsp If 1, PADS_QSPI can be accessed from a Non-secure, Privileged context.
func (r *RegisterPadsqspiType) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadsqspiFieldNspMask) != 0
}

// SetNsp If 1, PADS_QSPI can be accessed from a Non-secure, Privileged context.
func (r *RegisterPadsqspiType) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadsqspiFieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadsqspiFieldNspMask)
	}
}

const (
	RegisterPadsqspiFieldSuShift = 2
	RegisterPadsqspiFieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, PADS_QSPI can be accessed from a Secure, Unprivileged context.
func (r *RegisterPadsqspiType) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadsqspiFieldSuMask) != 0
}

// SetSu If 1, and SP is also set, PADS_QSPI can be accessed from a Secure, Unprivileged context.
func (r *RegisterPadsqspiType) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadsqspiFieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadsqspiFieldSuMask)
	}
}

const (
	RegisterPadsqspiFieldSpShift = 3
	RegisterPadsqspiFieldSpMask  = 0x8
)

// GetSp If 1, PADS_QSPI can be accessed from a Secure, Privileged context.
func (r *RegisterPadsqspiType) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadsqspiFieldSpMask) != 0
}

// SetSp If 1, PADS_QSPI can be accessed from a Secure, Privileged context.
func (r *RegisterPadsqspiType) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadsqspiFieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadsqspiFieldSpMask)
	}
}

const (
	RegisterPadsqspiFieldCore0Shift = 4
	RegisterPadsqspiFieldCore0Mask  = 0x10
)

// GetCore0 If 1, PADS_QSPI can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPadsqspiType) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadsqspiFieldCore0Mask) != 0
}

// SetCore0 If 1, PADS_QSPI can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPadsqspiType) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadsqspiFieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadsqspiFieldCore0Mask)
	}
}

const (
	RegisterPadsqspiFieldCore1Shift = 5
	RegisterPadsqspiFieldCore1Mask  = 0x20
)

// GetCore1 If 1, PADS_QSPI can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPadsqspiType) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadsqspiFieldCore1Mask) != 0
}

// SetCore1 If 1, PADS_QSPI can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPadsqspiType) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadsqspiFieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadsqspiFieldCore1Mask)
	}
}

const (
	RegisterPadsqspiFieldDmaShift = 6
	RegisterPadsqspiFieldDmaMask  = 0x40
)

// GetDma If 1, PADS_QSPI can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPadsqspiType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadsqspiFieldDmaMask) != 0
}

// SetDma If 1, PADS_QSPI can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPadsqspiType) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadsqspiFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadsqspiFieldDmaMask)
	}
}

const (
	RegisterPadsqspiFieldDbgShift = 7
	RegisterPadsqspiFieldDbgMask  = 0x80
)

// GetDbg If 1, PADS_QSPI can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPadsqspiType) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPadsqspiFieldDbgMask) != 0
}

// SetDbg If 1, PADS_QSPI can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPadsqspiType) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPadsqspiFieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPadsqspiFieldDbgMask)
	}
}

// RegisterBusctrlType Control whether debugger, DMA, core 0 and core 1 can access BUSCTRL, and at what security/privilege levels they can do so. Defaults to Secure access from any master. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterBusctrlType uint32

func (r *RegisterBusctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBusctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBusctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBusctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBusctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBusctrlFieldNsuShift = 0
	RegisterBusctrlFieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, BUSCTRL can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterBusctrlType) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusctrlFieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, BUSCTRL can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterBusctrlType) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBusctrlFieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBusctrlFieldNsuMask)
	}
}

const (
	RegisterBusctrlFieldNspShift = 1
	RegisterBusctrlFieldNspMask  = 0x2
)

// GetNsp If 1, BUSCTRL can be accessed from a Non-secure, Privileged context.
func (r *RegisterBusctrlType) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusctrlFieldNspMask) != 0
}

// SetNsp If 1, BUSCTRL can be accessed from a Non-secure, Privileged context.
func (r *RegisterBusctrlType) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBusctrlFieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBusctrlFieldNspMask)
	}
}

const (
	RegisterBusctrlFieldSuShift = 2
	RegisterBusctrlFieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, BUSCTRL can be accessed from a Secure, Unprivileged context.
func (r *RegisterBusctrlType) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusctrlFieldSuMask) != 0
}

// SetSu If 1, and SP is also set, BUSCTRL can be accessed from a Secure, Unprivileged context.
func (r *RegisterBusctrlType) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBusctrlFieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBusctrlFieldSuMask)
	}
}

const (
	RegisterBusctrlFieldSpShift = 3
	RegisterBusctrlFieldSpMask  = 0x8
)

// GetSp If 1, BUSCTRL can be accessed from a Secure, Privileged context.
func (r *RegisterBusctrlType) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusctrlFieldSpMask) != 0
}

// SetSp If 1, BUSCTRL can be accessed from a Secure, Privileged context.
func (r *RegisterBusctrlType) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBusctrlFieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBusctrlFieldSpMask)
	}
}

const (
	RegisterBusctrlFieldCore0Shift = 4
	RegisterBusctrlFieldCore0Mask  = 0x10
)

// GetCore0 If 1, BUSCTRL can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterBusctrlType) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusctrlFieldCore0Mask) != 0
}

// SetCore0 If 1, BUSCTRL can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterBusctrlType) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBusctrlFieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBusctrlFieldCore0Mask)
	}
}

const (
	RegisterBusctrlFieldCore1Shift = 5
	RegisterBusctrlFieldCore1Mask  = 0x20
)

// GetCore1 If 1, BUSCTRL can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterBusctrlType) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusctrlFieldCore1Mask) != 0
}

// SetCore1 If 1, BUSCTRL can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterBusctrlType) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBusctrlFieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBusctrlFieldCore1Mask)
	}
}

const (
	RegisterBusctrlFieldDmaShift = 6
	RegisterBusctrlFieldDmaMask  = 0x40
)

// GetDma If 1, BUSCTRL can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterBusctrlType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusctrlFieldDmaMask) != 0
}

// SetDma If 1, BUSCTRL can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterBusctrlType) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBusctrlFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBusctrlFieldDmaMask)
	}
}

const (
	RegisterBusctrlFieldDbgShift = 7
	RegisterBusctrlFieldDbgMask  = 0x80
)

// GetDbg If 1, BUSCTRL can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterBusctrlType) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBusctrlFieldDbgMask) != 0
}

// SetDbg If 1, BUSCTRL can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterBusctrlType) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBusctrlFieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBusctrlFieldDbgMask)
	}
}

// RegisterAdcType Control whether debugger, DMA, core 0 and core 1 can access ADC, and at what security/privilege levels they can do so. Defaults to Secure access from any master. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterAdcType uint32

func (r *RegisterAdcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAdcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAdcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAdcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAdcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAdcFieldNsuShift = 0
	RegisterAdcFieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, ADC can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterAdcType) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAdcFieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, ADC can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterAdcType) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAdcFieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAdcFieldNsuMask)
	}
}

const (
	RegisterAdcFieldNspShift = 1
	RegisterAdcFieldNspMask  = 0x2
)

// GetNsp If 1, ADC can be accessed from a Non-secure, Privileged context.
func (r *RegisterAdcType) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAdcFieldNspMask) != 0
}

// SetNsp If 1, ADC can be accessed from a Non-secure, Privileged context.
func (r *RegisterAdcType) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAdcFieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAdcFieldNspMask)
	}
}

const (
	RegisterAdcFieldSuShift = 2
	RegisterAdcFieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, ADC can be accessed from a Secure, Unprivileged context.
func (r *RegisterAdcType) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAdcFieldSuMask) != 0
}

// SetSu If 1, and SP is also set, ADC can be accessed from a Secure, Unprivileged context.
func (r *RegisterAdcType) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAdcFieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAdcFieldSuMask)
	}
}

const (
	RegisterAdcFieldSpShift = 3
	RegisterAdcFieldSpMask  = 0x8
)

// GetSp If 1, ADC can be accessed from a Secure, Privileged context.
func (r *RegisterAdcType) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAdcFieldSpMask) != 0
}

// SetSp If 1, ADC can be accessed from a Secure, Privileged context.
func (r *RegisterAdcType) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAdcFieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAdcFieldSpMask)
	}
}

const (
	RegisterAdcFieldCore0Shift = 4
	RegisterAdcFieldCore0Mask  = 0x10
)

// GetCore0 If 1, ADC can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterAdcType) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAdcFieldCore0Mask) != 0
}

// SetCore0 If 1, ADC can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterAdcType) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAdcFieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAdcFieldCore0Mask)
	}
}

const (
	RegisterAdcFieldCore1Shift = 5
	RegisterAdcFieldCore1Mask  = 0x20
)

// GetCore1 If 1, ADC can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterAdcType) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAdcFieldCore1Mask) != 0
}

// SetCore1 If 1, ADC can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterAdcType) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAdcFieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAdcFieldCore1Mask)
	}
}

const (
	RegisterAdcFieldDmaShift = 6
	RegisterAdcFieldDmaMask  = 0x40
)

// GetDma If 1, ADC can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterAdcType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAdcFieldDmaMask) != 0
}

// SetDma If 1, ADC can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterAdcType) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAdcFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAdcFieldDmaMask)
	}
}

const (
	RegisterAdcFieldDbgShift = 7
	RegisterAdcFieldDbgMask  = 0x80
)

// GetDbg If 1, ADC can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterAdcType) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAdcFieldDbgMask) != 0
}

// SetDbg If 1, ADC can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterAdcType) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAdcFieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAdcFieldDbgMask)
	}
}

// RegisterHstxType Control whether debugger, DMA, core 0 and core 1 can access HSTX, and at what security/privilege levels they can do so. Defaults to Secure access from any master. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterHstxType uint32

func (r *RegisterHstxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHstxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHstxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHstxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHstxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHstxFieldNsuShift = 0
	RegisterHstxFieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, HSTX can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterHstxType) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHstxFieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, HSTX can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterHstxType) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHstxFieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHstxFieldNsuMask)
	}
}

const (
	RegisterHstxFieldNspShift = 1
	RegisterHstxFieldNspMask  = 0x2
)

// GetNsp If 1, HSTX can be accessed from a Non-secure, Privileged context.
func (r *RegisterHstxType) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHstxFieldNspMask) != 0
}

// SetNsp If 1, HSTX can be accessed from a Non-secure, Privileged context.
func (r *RegisterHstxType) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHstxFieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHstxFieldNspMask)
	}
}

const (
	RegisterHstxFieldSuShift = 2
	RegisterHstxFieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, HSTX can be accessed from a Secure, Unprivileged context.
func (r *RegisterHstxType) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHstxFieldSuMask) != 0
}

// SetSu If 1, and SP is also set, HSTX can be accessed from a Secure, Unprivileged context.
func (r *RegisterHstxType) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHstxFieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHstxFieldSuMask)
	}
}

const (
	RegisterHstxFieldSpShift = 3
	RegisterHstxFieldSpMask  = 0x8
)

// GetSp If 1, HSTX can be accessed from a Secure, Privileged context.
func (r *RegisterHstxType) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHstxFieldSpMask) != 0
}

// SetSp If 1, HSTX can be accessed from a Secure, Privileged context.
func (r *RegisterHstxType) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHstxFieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHstxFieldSpMask)
	}
}

const (
	RegisterHstxFieldCore0Shift = 4
	RegisterHstxFieldCore0Mask  = 0x10
)

// GetCore0 If 1, HSTX can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterHstxType) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHstxFieldCore0Mask) != 0
}

// SetCore0 If 1, HSTX can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterHstxType) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHstxFieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHstxFieldCore0Mask)
	}
}

const (
	RegisterHstxFieldCore1Shift = 5
	RegisterHstxFieldCore1Mask  = 0x20
)

// GetCore1 If 1, HSTX can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterHstxType) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHstxFieldCore1Mask) != 0
}

// SetCore1 If 1, HSTX can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterHstxType) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHstxFieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHstxFieldCore1Mask)
	}
}

const (
	RegisterHstxFieldDmaShift = 6
	RegisterHstxFieldDmaMask  = 0x40
)

// GetDma If 1, HSTX can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterHstxType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHstxFieldDmaMask) != 0
}

// SetDma If 1, HSTX can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterHstxType) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHstxFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHstxFieldDmaMask)
	}
}

const (
	RegisterHstxFieldDbgShift = 7
	RegisterHstxFieldDbgMask  = 0x80
)

// GetDbg If 1, HSTX can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterHstxType) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHstxFieldDbgMask) != 0
}

// SetDbg If 1, HSTX can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterHstxType) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterHstxFieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterHstxFieldDbgMask)
	}
}

// RegisterI2c0Type Control whether debugger, DMA, core 0 and core 1 can access I2C0, and at what security/privilege levels they can do so. Defaults to Secure access from any master. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterI2c0Type uint32

func (r *RegisterI2c0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterI2c0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterI2c0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterI2c0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterI2c0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterI2c0FieldNsuShift = 0
	RegisterI2c0FieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, I2C0 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterI2c0Type) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterI2c0FieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, I2C0 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterI2c0Type) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterI2c0FieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterI2c0FieldNsuMask)
	}
}

const (
	RegisterI2c0FieldNspShift = 1
	RegisterI2c0FieldNspMask  = 0x2
)

// GetNsp If 1, I2C0 can be accessed from a Non-secure, Privileged context.
func (r *RegisterI2c0Type) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterI2c0FieldNspMask) != 0
}

// SetNsp If 1, I2C0 can be accessed from a Non-secure, Privileged context.
func (r *RegisterI2c0Type) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterI2c0FieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterI2c0FieldNspMask)
	}
}

const (
	RegisterI2c0FieldSuShift = 2
	RegisterI2c0FieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, I2C0 can be accessed from a Secure, Unprivileged context.
func (r *RegisterI2c0Type) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterI2c0FieldSuMask) != 0
}

// SetSu If 1, and SP is also set, I2C0 can be accessed from a Secure, Unprivileged context.
func (r *RegisterI2c0Type) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterI2c0FieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterI2c0FieldSuMask)
	}
}

const (
	RegisterI2c0FieldSpShift = 3
	RegisterI2c0FieldSpMask  = 0x8
)

// GetSp If 1, I2C0 can be accessed from a Secure, Privileged context.
func (r *RegisterI2c0Type) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterI2c0FieldSpMask) != 0
}

// SetSp If 1, I2C0 can be accessed from a Secure, Privileged context.
func (r *RegisterI2c0Type) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterI2c0FieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterI2c0FieldSpMask)
	}
}

const (
	RegisterI2c0FieldCore0Shift = 4
	RegisterI2c0FieldCore0Mask  = 0x10
)

// GetCore0 If 1, I2C0 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterI2c0Type) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterI2c0FieldCore0Mask) != 0
}

// SetCore0 If 1, I2C0 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterI2c0Type) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterI2c0FieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterI2c0FieldCore0Mask)
	}
}

const (
	RegisterI2c0FieldCore1Shift = 5
	RegisterI2c0FieldCore1Mask  = 0x20
)

// GetCore1 If 1, I2C0 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterI2c0Type) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterI2c0FieldCore1Mask) != 0
}

// SetCore1 If 1, I2C0 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterI2c0Type) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterI2c0FieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterI2c0FieldCore1Mask)
	}
}

const (
	RegisterI2c0FieldDmaShift = 6
	RegisterI2c0FieldDmaMask  = 0x40
)

// GetDma If 1, I2C0 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterI2c0Type) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterI2c0FieldDmaMask) != 0
}

// SetDma If 1, I2C0 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterI2c0Type) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterI2c0FieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterI2c0FieldDmaMask)
	}
}

const (
	RegisterI2c0FieldDbgShift = 7
	RegisterI2c0FieldDbgMask  = 0x80
)

// GetDbg If 1, I2C0 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterI2c0Type) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterI2c0FieldDbgMask) != 0
}

// SetDbg If 1, I2C0 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterI2c0Type) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterI2c0FieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterI2c0FieldDbgMask)
	}
}

// RegisterI2c1Type Control whether debugger, DMA, core 0 and core 1 can access I2C1, and at what security/privilege levels they can do so. Defaults to Secure access from any master. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterI2c1Type uint32

func (r *RegisterI2c1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterI2c1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterI2c1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterI2c1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterI2c1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterI2c1FieldNsuShift = 0
	RegisterI2c1FieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, I2C1 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterI2c1Type) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterI2c1FieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, I2C1 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterI2c1Type) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterI2c1FieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterI2c1FieldNsuMask)
	}
}

const (
	RegisterI2c1FieldNspShift = 1
	RegisterI2c1FieldNspMask  = 0x2
)

// GetNsp If 1, I2C1 can be accessed from a Non-secure, Privileged context.
func (r *RegisterI2c1Type) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterI2c1FieldNspMask) != 0
}

// SetNsp If 1, I2C1 can be accessed from a Non-secure, Privileged context.
func (r *RegisterI2c1Type) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterI2c1FieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterI2c1FieldNspMask)
	}
}

const (
	RegisterI2c1FieldSuShift = 2
	RegisterI2c1FieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, I2C1 can be accessed from a Secure, Unprivileged context.
func (r *RegisterI2c1Type) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterI2c1FieldSuMask) != 0
}

// SetSu If 1, and SP is also set, I2C1 can be accessed from a Secure, Unprivileged context.
func (r *RegisterI2c1Type) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterI2c1FieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterI2c1FieldSuMask)
	}
}

const (
	RegisterI2c1FieldSpShift = 3
	RegisterI2c1FieldSpMask  = 0x8
)

// GetSp If 1, I2C1 can be accessed from a Secure, Privileged context.
func (r *RegisterI2c1Type) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterI2c1FieldSpMask) != 0
}

// SetSp If 1, I2C1 can be accessed from a Secure, Privileged context.
func (r *RegisterI2c1Type) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterI2c1FieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterI2c1FieldSpMask)
	}
}

const (
	RegisterI2c1FieldCore0Shift = 4
	RegisterI2c1FieldCore0Mask  = 0x10
)

// GetCore0 If 1, I2C1 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterI2c1Type) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterI2c1FieldCore0Mask) != 0
}

// SetCore0 If 1, I2C1 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterI2c1Type) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterI2c1FieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterI2c1FieldCore0Mask)
	}
}

const (
	RegisterI2c1FieldCore1Shift = 5
	RegisterI2c1FieldCore1Mask  = 0x20
)

// GetCore1 If 1, I2C1 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterI2c1Type) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterI2c1FieldCore1Mask) != 0
}

// SetCore1 If 1, I2C1 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterI2c1Type) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterI2c1FieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterI2c1FieldCore1Mask)
	}
}

const (
	RegisterI2c1FieldDmaShift = 6
	RegisterI2c1FieldDmaMask  = 0x40
)

// GetDma If 1, I2C1 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterI2c1Type) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterI2c1FieldDmaMask) != 0
}

// SetDma If 1, I2C1 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterI2c1Type) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterI2c1FieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterI2c1FieldDmaMask)
	}
}

const (
	RegisterI2c1FieldDbgShift = 7
	RegisterI2c1FieldDbgMask  = 0x80
)

// GetDbg If 1, I2C1 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterI2c1Type) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterI2c1FieldDbgMask) != 0
}

// SetDbg If 1, I2C1 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterI2c1Type) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterI2c1FieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterI2c1FieldDbgMask)
	}
}

// RegisterPwmType Control whether debugger, DMA, core 0 and core 1 can access PWM, and at what security/privilege levels they can do so. Defaults to Secure access from any master. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterPwmType uint32

func (r *RegisterPwmType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPwmType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPwmType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPwmType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPwmType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPwmFieldNsuShift = 0
	RegisterPwmFieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, PWM can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterPwmType) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwmFieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, PWM can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterPwmType) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwmFieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwmFieldNsuMask)
	}
}

const (
	RegisterPwmFieldNspShift = 1
	RegisterPwmFieldNspMask  = 0x2
)

// GetNsp If 1, PWM can be accessed from a Non-secure, Privileged context.
func (r *RegisterPwmType) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwmFieldNspMask) != 0
}

// SetNsp If 1, PWM can be accessed from a Non-secure, Privileged context.
func (r *RegisterPwmType) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwmFieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwmFieldNspMask)
	}
}

const (
	RegisterPwmFieldSuShift = 2
	RegisterPwmFieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, PWM can be accessed from a Secure, Unprivileged context.
func (r *RegisterPwmType) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwmFieldSuMask) != 0
}

// SetSu If 1, and SP is also set, PWM can be accessed from a Secure, Unprivileged context.
func (r *RegisterPwmType) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwmFieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwmFieldSuMask)
	}
}

const (
	RegisterPwmFieldSpShift = 3
	RegisterPwmFieldSpMask  = 0x8
)

// GetSp If 1, PWM can be accessed from a Secure, Privileged context.
func (r *RegisterPwmType) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwmFieldSpMask) != 0
}

// SetSp If 1, PWM can be accessed from a Secure, Privileged context.
func (r *RegisterPwmType) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwmFieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwmFieldSpMask)
	}
}

const (
	RegisterPwmFieldCore0Shift = 4
	RegisterPwmFieldCore0Mask  = 0x10
)

// GetCore0 If 1, PWM can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPwmType) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwmFieldCore0Mask) != 0
}

// SetCore0 If 1, PWM can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPwmType) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwmFieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwmFieldCore0Mask)
	}
}

const (
	RegisterPwmFieldCore1Shift = 5
	RegisterPwmFieldCore1Mask  = 0x20
)

// GetCore1 If 1, PWM can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPwmType) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwmFieldCore1Mask) != 0
}

// SetCore1 If 1, PWM can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPwmType) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwmFieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwmFieldCore1Mask)
	}
}

const (
	RegisterPwmFieldDmaShift = 6
	RegisterPwmFieldDmaMask  = 0x40
)

// GetDma If 1, PWM can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPwmType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwmFieldDmaMask) != 0
}

// SetDma If 1, PWM can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPwmType) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwmFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwmFieldDmaMask)
	}
}

const (
	RegisterPwmFieldDbgShift = 7
	RegisterPwmFieldDbgMask  = 0x80
)

// GetDbg If 1, PWM can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPwmType) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPwmFieldDbgMask) != 0
}

// SetDbg If 1, PWM can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPwmType) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPwmFieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPwmFieldDbgMask)
	}
}

// RegisterSpi0Type Control whether debugger, DMA, core 0 and core 1 can access SPI0, and at what security/privilege levels they can do so. Defaults to Secure access from any master. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterSpi0Type uint32

func (r *RegisterSpi0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpi0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpi0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpi0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpi0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpi0FieldNsuShift = 0
	RegisterSpi0FieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, SPI0 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterSpi0Type) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpi0FieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, SPI0 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterSpi0Type) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpi0FieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpi0FieldNsuMask)
	}
}

const (
	RegisterSpi0FieldNspShift = 1
	RegisterSpi0FieldNspMask  = 0x2
)

// GetNsp If 1, SPI0 can be accessed from a Non-secure, Privileged context.
func (r *RegisterSpi0Type) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpi0FieldNspMask) != 0
}

// SetNsp If 1, SPI0 can be accessed from a Non-secure, Privileged context.
func (r *RegisterSpi0Type) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpi0FieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpi0FieldNspMask)
	}
}

const (
	RegisterSpi0FieldSuShift = 2
	RegisterSpi0FieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, SPI0 can be accessed from a Secure, Unprivileged context.
func (r *RegisterSpi0Type) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpi0FieldSuMask) != 0
}

// SetSu If 1, and SP is also set, SPI0 can be accessed from a Secure, Unprivileged context.
func (r *RegisterSpi0Type) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpi0FieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpi0FieldSuMask)
	}
}

const (
	RegisterSpi0FieldSpShift = 3
	RegisterSpi0FieldSpMask  = 0x8
)

// GetSp If 1, SPI0 can be accessed from a Secure, Privileged context.
func (r *RegisterSpi0Type) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpi0FieldSpMask) != 0
}

// SetSp If 1, SPI0 can be accessed from a Secure, Privileged context.
func (r *RegisterSpi0Type) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpi0FieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpi0FieldSpMask)
	}
}

const (
	RegisterSpi0FieldCore0Shift = 4
	RegisterSpi0FieldCore0Mask  = 0x10
)

// GetCore0 If 1, SPI0 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSpi0Type) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpi0FieldCore0Mask) != 0
}

// SetCore0 If 1, SPI0 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSpi0Type) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpi0FieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpi0FieldCore0Mask)
	}
}

const (
	RegisterSpi0FieldCore1Shift = 5
	RegisterSpi0FieldCore1Mask  = 0x20
)

// GetCore1 If 1, SPI0 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSpi0Type) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpi0FieldCore1Mask) != 0
}

// SetCore1 If 1, SPI0 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSpi0Type) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpi0FieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpi0FieldCore1Mask)
	}
}

const (
	RegisterSpi0FieldDmaShift = 6
	RegisterSpi0FieldDmaMask  = 0x40
)

// GetDma If 1, SPI0 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSpi0Type) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpi0FieldDmaMask) != 0
}

// SetDma If 1, SPI0 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSpi0Type) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpi0FieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpi0FieldDmaMask)
	}
}

const (
	RegisterSpi0FieldDbgShift = 7
	RegisterSpi0FieldDbgMask  = 0x80
)

// GetDbg If 1, SPI0 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSpi0Type) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpi0FieldDbgMask) != 0
}

// SetDbg If 1, SPI0 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSpi0Type) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpi0FieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpi0FieldDbgMask)
	}
}

// RegisterSpi1Type Control whether debugger, DMA, core 0 and core 1 can access SPI1, and at what security/privilege levels they can do so. Defaults to Secure access from any master. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterSpi1Type uint32

func (r *RegisterSpi1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpi1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpi1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpi1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpi1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpi1FieldNsuShift = 0
	RegisterSpi1FieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, SPI1 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterSpi1Type) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpi1FieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, SPI1 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterSpi1Type) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpi1FieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpi1FieldNsuMask)
	}
}

const (
	RegisterSpi1FieldNspShift = 1
	RegisterSpi1FieldNspMask  = 0x2
)

// GetNsp If 1, SPI1 can be accessed from a Non-secure, Privileged context.
func (r *RegisterSpi1Type) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpi1FieldNspMask) != 0
}

// SetNsp If 1, SPI1 can be accessed from a Non-secure, Privileged context.
func (r *RegisterSpi1Type) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpi1FieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpi1FieldNspMask)
	}
}

const (
	RegisterSpi1FieldSuShift = 2
	RegisterSpi1FieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, SPI1 can be accessed from a Secure, Unprivileged context.
func (r *RegisterSpi1Type) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpi1FieldSuMask) != 0
}

// SetSu If 1, and SP is also set, SPI1 can be accessed from a Secure, Unprivileged context.
func (r *RegisterSpi1Type) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpi1FieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpi1FieldSuMask)
	}
}

const (
	RegisterSpi1FieldSpShift = 3
	RegisterSpi1FieldSpMask  = 0x8
)

// GetSp If 1, SPI1 can be accessed from a Secure, Privileged context.
func (r *RegisterSpi1Type) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpi1FieldSpMask) != 0
}

// SetSp If 1, SPI1 can be accessed from a Secure, Privileged context.
func (r *RegisterSpi1Type) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpi1FieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpi1FieldSpMask)
	}
}

const (
	RegisterSpi1FieldCore0Shift = 4
	RegisterSpi1FieldCore0Mask  = 0x10
)

// GetCore0 If 1, SPI1 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSpi1Type) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpi1FieldCore0Mask) != 0
}

// SetCore0 If 1, SPI1 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSpi1Type) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpi1FieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpi1FieldCore0Mask)
	}
}

const (
	RegisterSpi1FieldCore1Shift = 5
	RegisterSpi1FieldCore1Mask  = 0x20
)

// GetCore1 If 1, SPI1 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSpi1Type) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpi1FieldCore1Mask) != 0
}

// SetCore1 If 1, SPI1 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSpi1Type) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpi1FieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpi1FieldCore1Mask)
	}
}

const (
	RegisterSpi1FieldDmaShift = 6
	RegisterSpi1FieldDmaMask  = 0x40
)

// GetDma If 1, SPI1 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSpi1Type) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpi1FieldDmaMask) != 0
}

// SetDma If 1, SPI1 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSpi1Type) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpi1FieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpi1FieldDmaMask)
	}
}

const (
	RegisterSpi1FieldDbgShift = 7
	RegisterSpi1FieldDbgMask  = 0x80
)

// GetDbg If 1, SPI1 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSpi1Type) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSpi1FieldDbgMask) != 0
}

// SetDbg If 1, SPI1 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSpi1Type) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSpi1FieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSpi1FieldDbgMask)
	}
}

// RegisterTimer0Type Control whether debugger, DMA, core 0 and core 1 can access TIMER0, and at what security/privilege levels they can do so. Defaults to Secure access from any master. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterTimer0Type uint32

func (r *RegisterTimer0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimer0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimer0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimer0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer0FieldNsuShift = 0
	RegisterTimer0FieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, TIMER0 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterTimer0Type) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer0FieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, TIMER0 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterTimer0Type) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimer0FieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimer0FieldNsuMask)
	}
}

const (
	RegisterTimer0FieldNspShift = 1
	RegisterTimer0FieldNspMask  = 0x2
)

// GetNsp If 1, TIMER0 can be accessed from a Non-secure, Privileged context.
func (r *RegisterTimer0Type) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer0FieldNspMask) != 0
}

// SetNsp If 1, TIMER0 can be accessed from a Non-secure, Privileged context.
func (r *RegisterTimer0Type) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimer0FieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimer0FieldNspMask)
	}
}

const (
	RegisterTimer0FieldSuShift = 2
	RegisterTimer0FieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, TIMER0 can be accessed from a Secure, Unprivileged context.
func (r *RegisterTimer0Type) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer0FieldSuMask) != 0
}

// SetSu If 1, and SP is also set, TIMER0 can be accessed from a Secure, Unprivileged context.
func (r *RegisterTimer0Type) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimer0FieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimer0FieldSuMask)
	}
}

const (
	RegisterTimer0FieldSpShift = 3
	RegisterTimer0FieldSpMask  = 0x8
)

// GetSp If 1, TIMER0 can be accessed from a Secure, Privileged context.
func (r *RegisterTimer0Type) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer0FieldSpMask) != 0
}

// SetSp If 1, TIMER0 can be accessed from a Secure, Privileged context.
func (r *RegisterTimer0Type) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimer0FieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimer0FieldSpMask)
	}
}

const (
	RegisterTimer0FieldCore0Shift = 4
	RegisterTimer0FieldCore0Mask  = 0x10
)

// GetCore0 If 1, TIMER0 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTimer0Type) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer0FieldCore0Mask) != 0
}

// SetCore0 If 1, TIMER0 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTimer0Type) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimer0FieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimer0FieldCore0Mask)
	}
}

const (
	RegisterTimer0FieldCore1Shift = 5
	RegisterTimer0FieldCore1Mask  = 0x20
)

// GetCore1 If 1, TIMER0 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTimer0Type) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer0FieldCore1Mask) != 0
}

// SetCore1 If 1, TIMER0 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTimer0Type) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimer0FieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimer0FieldCore1Mask)
	}
}

const (
	RegisterTimer0FieldDmaShift = 6
	RegisterTimer0FieldDmaMask  = 0x40
)

// GetDma If 1, TIMER0 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTimer0Type) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer0FieldDmaMask) != 0
}

// SetDma If 1, TIMER0 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTimer0Type) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimer0FieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimer0FieldDmaMask)
	}
}

const (
	RegisterTimer0FieldDbgShift = 7
	RegisterTimer0FieldDbgMask  = 0x80
)

// GetDbg If 1, TIMER0 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTimer0Type) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer0FieldDbgMask) != 0
}

// SetDbg If 1, TIMER0 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTimer0Type) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimer0FieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimer0FieldDbgMask)
	}
}

// RegisterTimer1Type Control whether debugger, DMA, core 0 and core 1 can access TIMER1, and at what security/privilege levels they can do so. Defaults to Secure access from any master. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterTimer1Type uint32

func (r *RegisterTimer1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimer1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimer1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimer1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimer1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimer1FieldNsuShift = 0
	RegisterTimer1FieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, TIMER1 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterTimer1Type) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer1FieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, TIMER1 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterTimer1Type) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimer1FieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimer1FieldNsuMask)
	}
}

const (
	RegisterTimer1FieldNspShift = 1
	RegisterTimer1FieldNspMask  = 0x2
)

// GetNsp If 1, TIMER1 can be accessed from a Non-secure, Privileged context.
func (r *RegisterTimer1Type) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer1FieldNspMask) != 0
}

// SetNsp If 1, TIMER1 can be accessed from a Non-secure, Privileged context.
func (r *RegisterTimer1Type) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimer1FieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimer1FieldNspMask)
	}
}

const (
	RegisterTimer1FieldSuShift = 2
	RegisterTimer1FieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, TIMER1 can be accessed from a Secure, Unprivileged context.
func (r *RegisterTimer1Type) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer1FieldSuMask) != 0
}

// SetSu If 1, and SP is also set, TIMER1 can be accessed from a Secure, Unprivileged context.
func (r *RegisterTimer1Type) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimer1FieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimer1FieldSuMask)
	}
}

const (
	RegisterTimer1FieldSpShift = 3
	RegisterTimer1FieldSpMask  = 0x8
)

// GetSp If 1, TIMER1 can be accessed from a Secure, Privileged context.
func (r *RegisterTimer1Type) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer1FieldSpMask) != 0
}

// SetSp If 1, TIMER1 can be accessed from a Secure, Privileged context.
func (r *RegisterTimer1Type) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimer1FieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimer1FieldSpMask)
	}
}

const (
	RegisterTimer1FieldCore0Shift = 4
	RegisterTimer1FieldCore0Mask  = 0x10
)

// GetCore0 If 1, TIMER1 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTimer1Type) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer1FieldCore0Mask) != 0
}

// SetCore0 If 1, TIMER1 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTimer1Type) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimer1FieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimer1FieldCore0Mask)
	}
}

const (
	RegisterTimer1FieldCore1Shift = 5
	RegisterTimer1FieldCore1Mask  = 0x20
)

// GetCore1 If 1, TIMER1 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTimer1Type) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer1FieldCore1Mask) != 0
}

// SetCore1 If 1, TIMER1 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTimer1Type) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimer1FieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimer1FieldCore1Mask)
	}
}

const (
	RegisterTimer1FieldDmaShift = 6
	RegisterTimer1FieldDmaMask  = 0x40
)

// GetDma If 1, TIMER1 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTimer1Type) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer1FieldDmaMask) != 0
}

// SetDma If 1, TIMER1 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTimer1Type) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimer1FieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimer1FieldDmaMask)
	}
}

const (
	RegisterTimer1FieldDbgShift = 7
	RegisterTimer1FieldDbgMask  = 0x80
)

// GetDbg If 1, TIMER1 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTimer1Type) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimer1FieldDbgMask) != 0
}

// SetDbg If 1, TIMER1 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTimer1Type) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimer1FieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimer1FieldDbgMask)
	}
}

// RegisterUart0Type Control whether debugger, DMA, core 0 and core 1 can access UART0, and at what security/privilege levels they can do so. Defaults to Secure access from any master. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterUart0Type uint32

func (r *RegisterUart0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUart0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUart0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUart0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUart0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUart0FieldNsuShift = 0
	RegisterUart0FieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, UART0 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterUart0Type) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUart0FieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, UART0 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterUart0Type) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUart0FieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUart0FieldNsuMask)
	}
}

const (
	RegisterUart0FieldNspShift = 1
	RegisterUart0FieldNspMask  = 0x2
)

// GetNsp If 1, UART0 can be accessed from a Non-secure, Privileged context.
func (r *RegisterUart0Type) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUart0FieldNspMask) != 0
}

// SetNsp If 1, UART0 can be accessed from a Non-secure, Privileged context.
func (r *RegisterUart0Type) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUart0FieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUart0FieldNspMask)
	}
}

const (
	RegisterUart0FieldSuShift = 2
	RegisterUart0FieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, UART0 can be accessed from a Secure, Unprivileged context.
func (r *RegisterUart0Type) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUart0FieldSuMask) != 0
}

// SetSu If 1, and SP is also set, UART0 can be accessed from a Secure, Unprivileged context.
func (r *RegisterUart0Type) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUart0FieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUart0FieldSuMask)
	}
}

const (
	RegisterUart0FieldSpShift = 3
	RegisterUart0FieldSpMask  = 0x8
)

// GetSp If 1, UART0 can be accessed from a Secure, Privileged context.
func (r *RegisterUart0Type) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUart0FieldSpMask) != 0
}

// SetSp If 1, UART0 can be accessed from a Secure, Privileged context.
func (r *RegisterUart0Type) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUart0FieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUart0FieldSpMask)
	}
}

const (
	RegisterUart0FieldCore0Shift = 4
	RegisterUart0FieldCore0Mask  = 0x10
)

// GetCore0 If 1, UART0 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterUart0Type) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUart0FieldCore0Mask) != 0
}

// SetCore0 If 1, UART0 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterUart0Type) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUart0FieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUart0FieldCore0Mask)
	}
}

const (
	RegisterUart0FieldCore1Shift = 5
	RegisterUart0FieldCore1Mask  = 0x20
)

// GetCore1 If 1, UART0 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterUart0Type) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUart0FieldCore1Mask) != 0
}

// SetCore1 If 1, UART0 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterUart0Type) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUart0FieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUart0FieldCore1Mask)
	}
}

const (
	RegisterUart0FieldDmaShift = 6
	RegisterUart0FieldDmaMask  = 0x40
)

// GetDma If 1, UART0 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterUart0Type) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUart0FieldDmaMask) != 0
}

// SetDma If 1, UART0 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterUart0Type) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUart0FieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUart0FieldDmaMask)
	}
}

const (
	RegisterUart0FieldDbgShift = 7
	RegisterUart0FieldDbgMask  = 0x80
)

// GetDbg If 1, UART0 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterUart0Type) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUart0FieldDbgMask) != 0
}

// SetDbg If 1, UART0 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterUart0Type) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUart0FieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUart0FieldDbgMask)
	}
}

// RegisterUart1Type Control whether debugger, DMA, core 0 and core 1 can access UART1, and at what security/privilege levels they can do so. Defaults to Secure access from any master. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterUart1Type uint32

func (r *RegisterUart1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUart1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUart1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUart1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUart1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUart1FieldNsuShift = 0
	RegisterUart1FieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, UART1 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterUart1Type) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUart1FieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, UART1 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterUart1Type) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUart1FieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUart1FieldNsuMask)
	}
}

const (
	RegisterUart1FieldNspShift = 1
	RegisterUart1FieldNspMask  = 0x2
)

// GetNsp If 1, UART1 can be accessed from a Non-secure, Privileged context.
func (r *RegisterUart1Type) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUart1FieldNspMask) != 0
}

// SetNsp If 1, UART1 can be accessed from a Non-secure, Privileged context.
func (r *RegisterUart1Type) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUart1FieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUart1FieldNspMask)
	}
}

const (
	RegisterUart1FieldSuShift = 2
	RegisterUart1FieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, UART1 can be accessed from a Secure, Unprivileged context.
func (r *RegisterUart1Type) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUart1FieldSuMask) != 0
}

// SetSu If 1, and SP is also set, UART1 can be accessed from a Secure, Unprivileged context.
func (r *RegisterUart1Type) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUart1FieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUart1FieldSuMask)
	}
}

const (
	RegisterUart1FieldSpShift = 3
	RegisterUart1FieldSpMask  = 0x8
)

// GetSp If 1, UART1 can be accessed from a Secure, Privileged context.
func (r *RegisterUart1Type) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUart1FieldSpMask) != 0
}

// SetSp If 1, UART1 can be accessed from a Secure, Privileged context.
func (r *RegisterUart1Type) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUart1FieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUart1FieldSpMask)
	}
}

const (
	RegisterUart1FieldCore0Shift = 4
	RegisterUart1FieldCore0Mask  = 0x10
)

// GetCore0 If 1, UART1 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterUart1Type) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUart1FieldCore0Mask) != 0
}

// SetCore0 If 1, UART1 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterUart1Type) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUart1FieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUart1FieldCore0Mask)
	}
}

const (
	RegisterUart1FieldCore1Shift = 5
	RegisterUart1FieldCore1Mask  = 0x20
)

// GetCore1 If 1, UART1 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterUart1Type) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUart1FieldCore1Mask) != 0
}

// SetCore1 If 1, UART1 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterUart1Type) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUart1FieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUart1FieldCore1Mask)
	}
}

const (
	RegisterUart1FieldDmaShift = 6
	RegisterUart1FieldDmaMask  = 0x40
)

// GetDma If 1, UART1 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterUart1Type) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUart1FieldDmaMask) != 0
}

// SetDma If 1, UART1 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterUart1Type) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUart1FieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUart1FieldDmaMask)
	}
}

const (
	RegisterUart1FieldDbgShift = 7
	RegisterUart1FieldDbgMask  = 0x80
)

// GetDbg If 1, UART1 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterUart1Type) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUart1FieldDbgMask) != 0
}

// SetDbg If 1, UART1 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterUart1Type) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUart1FieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUart1FieldDbgMask)
	}
}

// RegisterOtpType Control whether debugger, DMA, core 0 and core 1 can access OTP, and at what security/privilege levels they can do so. Defaults to Secure access from any master. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterOtpType uint32

func (r *RegisterOtpType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOtpType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOtpType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOtpType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOtpType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOtpFieldNsuShift = 0
	RegisterOtpFieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, OTP can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterOtpType) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtpFieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, OTP can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterOtpType) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtpFieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtpFieldNsuMask)
	}
}

const (
	RegisterOtpFieldNspShift = 1
	RegisterOtpFieldNspMask  = 0x2
)

// GetNsp If 1, OTP can be accessed from a Non-secure, Privileged context.
func (r *RegisterOtpType) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtpFieldNspMask) != 0
}

// SetNsp If 1, OTP can be accessed from a Non-secure, Privileged context.
func (r *RegisterOtpType) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtpFieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtpFieldNspMask)
	}
}

const (
	RegisterOtpFieldSuShift = 2
	RegisterOtpFieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, OTP can be accessed from a Secure, Unprivileged context.
func (r *RegisterOtpType) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtpFieldSuMask) != 0
}

// SetSu If 1, and SP is also set, OTP can be accessed from a Secure, Unprivileged context.
func (r *RegisterOtpType) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtpFieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtpFieldSuMask)
	}
}

const (
	RegisterOtpFieldSpShift = 3
	RegisterOtpFieldSpMask  = 0x8
)

// GetSp If 1, OTP can be accessed from a Secure, Privileged context.
func (r *RegisterOtpType) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtpFieldSpMask) != 0
}

// SetSp If 1, OTP can be accessed from a Secure, Privileged context.
func (r *RegisterOtpType) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtpFieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtpFieldSpMask)
	}
}

const (
	RegisterOtpFieldCore0Shift = 4
	RegisterOtpFieldCore0Mask  = 0x10
)

// GetCore0 If 1, OTP can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterOtpType) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtpFieldCore0Mask) != 0
}

// SetCore0 If 1, OTP can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterOtpType) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtpFieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtpFieldCore0Mask)
	}
}

const (
	RegisterOtpFieldCore1Shift = 5
	RegisterOtpFieldCore1Mask  = 0x20
)

// GetCore1 If 1, OTP can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterOtpType) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtpFieldCore1Mask) != 0
}

// SetCore1 If 1, OTP can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterOtpType) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtpFieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtpFieldCore1Mask)
	}
}

const (
	RegisterOtpFieldDmaShift = 6
	RegisterOtpFieldDmaMask  = 0x40
)

// GetDma If 1, OTP can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterOtpType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtpFieldDmaMask) != 0
}

// SetDma If 1, OTP can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterOtpType) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtpFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtpFieldDmaMask)
	}
}

const (
	RegisterOtpFieldDbgShift = 7
	RegisterOtpFieldDbgMask  = 0x80
)

// GetDbg If 1, OTP can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterOtpType) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOtpFieldDbgMask) != 0
}

// SetDbg If 1, OTP can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterOtpType) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOtpFieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOtpFieldDbgMask)
	}
}

// RegisterTbmanType Control whether debugger, DMA, core 0 and core 1 can access TBMAN, and at what security/privilege levels they can do so. Defaults to Secure access from any master. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterTbmanType uint32

func (r *RegisterTbmanType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTbmanType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTbmanType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTbmanType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTbmanType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTbmanFieldNsuShift = 0
	RegisterTbmanFieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, TBMAN can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterTbmanType) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTbmanFieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, TBMAN can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterTbmanType) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTbmanFieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTbmanFieldNsuMask)
	}
}

const (
	RegisterTbmanFieldNspShift = 1
	RegisterTbmanFieldNspMask  = 0x2
)

// GetNsp If 1, TBMAN can be accessed from a Non-secure, Privileged context.
func (r *RegisterTbmanType) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTbmanFieldNspMask) != 0
}

// SetNsp If 1, TBMAN can be accessed from a Non-secure, Privileged context.
func (r *RegisterTbmanType) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTbmanFieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTbmanFieldNspMask)
	}
}

const (
	RegisterTbmanFieldSuShift = 2
	RegisterTbmanFieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, TBMAN can be accessed from a Secure, Unprivileged context.
func (r *RegisterTbmanType) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTbmanFieldSuMask) != 0
}

// SetSu If 1, and SP is also set, TBMAN can be accessed from a Secure, Unprivileged context.
func (r *RegisterTbmanType) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTbmanFieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTbmanFieldSuMask)
	}
}

const (
	RegisterTbmanFieldSpShift = 3
	RegisterTbmanFieldSpMask  = 0x8
)

// GetSp If 1, TBMAN can be accessed from a Secure, Privileged context.
func (r *RegisterTbmanType) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTbmanFieldSpMask) != 0
}

// SetSp If 1, TBMAN can be accessed from a Secure, Privileged context.
func (r *RegisterTbmanType) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTbmanFieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTbmanFieldSpMask)
	}
}

const (
	RegisterTbmanFieldCore0Shift = 4
	RegisterTbmanFieldCore0Mask  = 0x10
)

// GetCore0 If 1, TBMAN can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTbmanType) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTbmanFieldCore0Mask) != 0
}

// SetCore0 If 1, TBMAN can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTbmanType) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTbmanFieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTbmanFieldCore0Mask)
	}
}

const (
	RegisterTbmanFieldCore1Shift = 5
	RegisterTbmanFieldCore1Mask  = 0x20
)

// GetCore1 If 1, TBMAN can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTbmanType) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTbmanFieldCore1Mask) != 0
}

// SetCore1 If 1, TBMAN can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTbmanType) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTbmanFieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTbmanFieldCore1Mask)
	}
}

const (
	RegisterTbmanFieldDmaShift = 6
	RegisterTbmanFieldDmaMask  = 0x40
)

// GetDma If 1, TBMAN can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTbmanType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTbmanFieldDmaMask) != 0
}

// SetDma If 1, TBMAN can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTbmanType) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTbmanFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTbmanFieldDmaMask)
	}
}

const (
	RegisterTbmanFieldDbgShift = 7
	RegisterTbmanFieldDbgMask  = 0x80
)

// GetDbg If 1, TBMAN can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTbmanType) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTbmanFieldDbgMask) != 0
}

// SetDbg If 1, TBMAN can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTbmanType) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTbmanFieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTbmanFieldDbgMask)
	}
}

// RegisterPowmanType Control whether debugger, DMA, core 0 and core 1 can access POWMAN, and at what security/privilege levels they can do so. Defaults to Secure, Privileged processor or debug access only. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterPowmanType uint32

func (r *RegisterPowmanType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPowmanType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPowmanType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPowmanType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPowmanType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPowmanFieldNsuShift = 0
	RegisterPowmanFieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, POWMAN can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterPowmanType) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowmanFieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, POWMAN can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterPowmanType) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowmanFieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowmanFieldNsuMask)
	}
}

const (
	RegisterPowmanFieldNspShift = 1
	RegisterPowmanFieldNspMask  = 0x2
)

// GetNsp If 1, POWMAN can be accessed from a Non-secure, Privileged context.
func (r *RegisterPowmanType) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowmanFieldNspMask) != 0
}

// SetNsp If 1, POWMAN can be accessed from a Non-secure, Privileged context.
func (r *RegisterPowmanType) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowmanFieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowmanFieldNspMask)
	}
}

const (
	RegisterPowmanFieldSuShift = 2
	RegisterPowmanFieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, POWMAN can be accessed from a Secure, Unprivileged context.
func (r *RegisterPowmanType) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowmanFieldSuMask) != 0
}

// SetSu If 1, and SP is also set, POWMAN can be accessed from a Secure, Unprivileged context.
func (r *RegisterPowmanType) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowmanFieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowmanFieldSuMask)
	}
}

const (
	RegisterPowmanFieldSpShift = 3
	RegisterPowmanFieldSpMask  = 0x8
)

// GetSp If 1, POWMAN can be accessed from a Secure, Privileged context.
func (r *RegisterPowmanType) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowmanFieldSpMask) != 0
}

// SetSp If 1, POWMAN can be accessed from a Secure, Privileged context.
func (r *RegisterPowmanType) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowmanFieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowmanFieldSpMask)
	}
}

const (
	RegisterPowmanFieldCore0Shift = 4
	RegisterPowmanFieldCore0Mask  = 0x10
)

// GetCore0 If 1, POWMAN can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPowmanType) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowmanFieldCore0Mask) != 0
}

// SetCore0 If 1, POWMAN can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPowmanType) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowmanFieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowmanFieldCore0Mask)
	}
}

const (
	RegisterPowmanFieldCore1Shift = 5
	RegisterPowmanFieldCore1Mask  = 0x20
)

// GetCore1 If 1, POWMAN can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPowmanType) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowmanFieldCore1Mask) != 0
}

// SetCore1 If 1, POWMAN can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPowmanType) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowmanFieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowmanFieldCore1Mask)
	}
}

const (
	RegisterPowmanFieldDmaShift = 6
	RegisterPowmanFieldDmaMask  = 0x40
)

// GetDma If 1, POWMAN can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPowmanType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowmanFieldDmaMask) != 0
}

// SetDma If 1, POWMAN can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPowmanType) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowmanFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowmanFieldDmaMask)
	}
}

const (
	RegisterPowmanFieldDbgShift = 7
	RegisterPowmanFieldDbgMask  = 0x80
)

// GetDbg If 1, POWMAN can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPowmanType) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPowmanFieldDbgMask) != 0
}

// SetDbg If 1, POWMAN can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPowmanType) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPowmanFieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPowmanFieldDbgMask)
	}
}

// RegisterTrngType Control whether debugger, DMA, core 0 and core 1 can access TRNG, and at what security/privilege levels they can do so. Defaults to Secure, Privileged processor or debug access only. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterTrngType uint32

func (r *RegisterTrngType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrngType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrngType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrngType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrngType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrngFieldNsuShift = 0
	RegisterTrngFieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, TRNG can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterTrngType) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrngFieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, TRNG can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterTrngType) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrngFieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrngFieldNsuMask)
	}
}

const (
	RegisterTrngFieldNspShift = 1
	RegisterTrngFieldNspMask  = 0x2
)

// GetNsp If 1, TRNG can be accessed from a Non-secure, Privileged context.
func (r *RegisterTrngType) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrngFieldNspMask) != 0
}

// SetNsp If 1, TRNG can be accessed from a Non-secure, Privileged context.
func (r *RegisterTrngType) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrngFieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrngFieldNspMask)
	}
}

const (
	RegisterTrngFieldSuShift = 2
	RegisterTrngFieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, TRNG can be accessed from a Secure, Unprivileged context.
func (r *RegisterTrngType) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrngFieldSuMask) != 0
}

// SetSu If 1, and SP is also set, TRNG can be accessed from a Secure, Unprivileged context.
func (r *RegisterTrngType) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrngFieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrngFieldSuMask)
	}
}

const (
	RegisterTrngFieldSpShift = 3
	RegisterTrngFieldSpMask  = 0x8
)

// GetSp If 1, TRNG can be accessed from a Secure, Privileged context.
func (r *RegisterTrngType) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrngFieldSpMask) != 0
}

// SetSp If 1, TRNG can be accessed from a Secure, Privileged context.
func (r *RegisterTrngType) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrngFieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrngFieldSpMask)
	}
}

const (
	RegisterTrngFieldCore0Shift = 4
	RegisterTrngFieldCore0Mask  = 0x10
)

// GetCore0 If 1, TRNG can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTrngType) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrngFieldCore0Mask) != 0
}

// SetCore0 If 1, TRNG can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTrngType) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrngFieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrngFieldCore0Mask)
	}
}

const (
	RegisterTrngFieldCore1Shift = 5
	RegisterTrngFieldCore1Mask  = 0x20
)

// GetCore1 If 1, TRNG can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTrngType) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrngFieldCore1Mask) != 0
}

// SetCore1 If 1, TRNG can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTrngType) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrngFieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrngFieldCore1Mask)
	}
}

const (
	RegisterTrngFieldDmaShift = 6
	RegisterTrngFieldDmaMask  = 0x40
)

// GetDma If 1, TRNG can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTrngType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrngFieldDmaMask) != 0
}

// SetDma If 1, TRNG can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTrngType) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrngFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrngFieldDmaMask)
	}
}

const (
	RegisterTrngFieldDbgShift = 7
	RegisterTrngFieldDbgMask  = 0x80
)

// GetDbg If 1, TRNG can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTrngType) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrngFieldDbgMask) != 0
}

// SetDbg If 1, TRNG can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTrngType) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrngFieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrngFieldDbgMask)
	}
}

// RegisterSha256Type Control whether debugger, DMA, core 0 and core 1 can access SHA256, and at what security/privilege levels they can do so. Defaults to Secure, Privileged access only. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterSha256Type uint32

func (r *RegisterSha256Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSha256Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSha256Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSha256Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSha256Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSha256FieldNsuShift = 0
	RegisterSha256FieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, SHA256 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterSha256Type) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSha256FieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, SHA256 can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterSha256Type) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSha256FieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSha256FieldNsuMask)
	}
}

const (
	RegisterSha256FieldNspShift = 1
	RegisterSha256FieldNspMask  = 0x2
)

// GetNsp If 1, SHA256 can be accessed from a Non-secure, Privileged context.
func (r *RegisterSha256Type) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSha256FieldNspMask) != 0
}

// SetNsp If 1, SHA256 can be accessed from a Non-secure, Privileged context.
func (r *RegisterSha256Type) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSha256FieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSha256FieldNspMask)
	}
}

const (
	RegisterSha256FieldSuShift = 2
	RegisterSha256FieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, SHA256 can be accessed from a Secure, Unprivileged context.
func (r *RegisterSha256Type) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSha256FieldSuMask) != 0
}

// SetSu If 1, and SP is also set, SHA256 can be accessed from a Secure, Unprivileged context.
func (r *RegisterSha256Type) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSha256FieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSha256FieldSuMask)
	}
}

const (
	RegisterSha256FieldSpShift = 3
	RegisterSha256FieldSpMask  = 0x8
)

// GetSp If 1, SHA256 can be accessed from a Secure, Privileged context.
func (r *RegisterSha256Type) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSha256FieldSpMask) != 0
}

// SetSp If 1, SHA256 can be accessed from a Secure, Privileged context.
func (r *RegisterSha256Type) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSha256FieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSha256FieldSpMask)
	}
}

const (
	RegisterSha256FieldCore0Shift = 4
	RegisterSha256FieldCore0Mask  = 0x10
)

// GetCore0 If 1, SHA256 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSha256Type) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSha256FieldCore0Mask) != 0
}

// SetCore0 If 1, SHA256 can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSha256Type) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSha256FieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSha256FieldCore0Mask)
	}
}

const (
	RegisterSha256FieldCore1Shift = 5
	RegisterSha256FieldCore1Mask  = 0x20
)

// GetCore1 If 1, SHA256 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSha256Type) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSha256FieldCore1Mask) != 0
}

// SetCore1 If 1, SHA256 can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSha256Type) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSha256FieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSha256FieldCore1Mask)
	}
}

const (
	RegisterSha256FieldDmaShift = 6
	RegisterSha256FieldDmaMask  = 0x40
)

// GetDma If 1, SHA256 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSha256Type) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSha256FieldDmaMask) != 0
}

// SetDma If 1, SHA256 can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSha256Type) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSha256FieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSha256FieldDmaMask)
	}
}

const (
	RegisterSha256FieldDbgShift = 7
	RegisterSha256FieldDbgMask  = 0x80
)

// GetDbg If 1, SHA256 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSha256Type) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSha256FieldDbgMask) != 0
}

// SetDbg If 1, SHA256 can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSha256Type) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSha256FieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSha256FieldDbgMask)
	}
}

// RegisterSyscfgType Control whether debugger, DMA, core 0 and core 1 can access SYSCFG, and at what security/privilege levels they can do so. Defaults to Secure, Privileged processor or debug access only. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterSyscfgType uint32

func (r *RegisterSyscfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSyscfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSyscfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSyscfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSyscfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSyscfgFieldNsuShift = 0
	RegisterSyscfgFieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, SYSCFG can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterSyscfgType) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyscfgFieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, SYSCFG can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterSyscfgType) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSyscfgFieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSyscfgFieldNsuMask)
	}
}

const (
	RegisterSyscfgFieldNspShift = 1
	RegisterSyscfgFieldNspMask  = 0x2
)

// GetNsp If 1, SYSCFG can be accessed from a Non-secure, Privileged context.
func (r *RegisterSyscfgType) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyscfgFieldNspMask) != 0
}

// SetNsp If 1, SYSCFG can be accessed from a Non-secure, Privileged context.
func (r *RegisterSyscfgType) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSyscfgFieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSyscfgFieldNspMask)
	}
}

const (
	RegisterSyscfgFieldSuShift = 2
	RegisterSyscfgFieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, SYSCFG can be accessed from a Secure, Unprivileged context.
func (r *RegisterSyscfgType) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyscfgFieldSuMask) != 0
}

// SetSu If 1, and SP is also set, SYSCFG can be accessed from a Secure, Unprivileged context.
func (r *RegisterSyscfgType) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSyscfgFieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSyscfgFieldSuMask)
	}
}

const (
	RegisterSyscfgFieldSpShift = 3
	RegisterSyscfgFieldSpMask  = 0x8
)

// GetSp If 1, SYSCFG can be accessed from a Secure, Privileged context.
func (r *RegisterSyscfgType) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyscfgFieldSpMask) != 0
}

// SetSp If 1, SYSCFG can be accessed from a Secure, Privileged context.
func (r *RegisterSyscfgType) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSyscfgFieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSyscfgFieldSpMask)
	}
}

const (
	RegisterSyscfgFieldCore0Shift = 4
	RegisterSyscfgFieldCore0Mask  = 0x10
)

// GetCore0 If 1, SYSCFG can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSyscfgType) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyscfgFieldCore0Mask) != 0
}

// SetCore0 If 1, SYSCFG can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSyscfgType) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSyscfgFieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSyscfgFieldCore0Mask)
	}
}

const (
	RegisterSyscfgFieldCore1Shift = 5
	RegisterSyscfgFieldCore1Mask  = 0x20
)

// GetCore1 If 1, SYSCFG can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSyscfgType) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyscfgFieldCore1Mask) != 0
}

// SetCore1 If 1, SYSCFG can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSyscfgType) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSyscfgFieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSyscfgFieldCore1Mask)
	}
}

const (
	RegisterSyscfgFieldDmaShift = 6
	RegisterSyscfgFieldDmaMask  = 0x40
)

// GetDma If 1, SYSCFG can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSyscfgType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyscfgFieldDmaMask) != 0
}

// SetDma If 1, SYSCFG can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSyscfgType) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSyscfgFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSyscfgFieldDmaMask)
	}
}

const (
	RegisterSyscfgFieldDbgShift = 7
	RegisterSyscfgFieldDbgMask  = 0x80
)

// GetDbg If 1, SYSCFG can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSyscfgType) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSyscfgFieldDbgMask) != 0
}

// SetDbg If 1, SYSCFG can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterSyscfgType) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSyscfgFieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSyscfgFieldDbgMask)
	}
}

// RegisterClocksType Control whether debugger, DMA, core 0 and core 1 can access CLOCKS, and at what security/privilege levels they can do so. Defaults to Secure, Privileged processor or debug access only. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterClocksType uint32

func (r *RegisterClocksType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClocksType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClocksType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClocksType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClocksType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClocksFieldNsuShift = 0
	RegisterClocksFieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, CLOCKS can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterClocksType) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClocksFieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, CLOCKS can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterClocksType) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClocksFieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClocksFieldNsuMask)
	}
}

const (
	RegisterClocksFieldNspShift = 1
	RegisterClocksFieldNspMask  = 0x2
)

// GetNsp If 1, CLOCKS can be accessed from a Non-secure, Privileged context.
func (r *RegisterClocksType) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClocksFieldNspMask) != 0
}

// SetNsp If 1, CLOCKS can be accessed from a Non-secure, Privileged context.
func (r *RegisterClocksType) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClocksFieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClocksFieldNspMask)
	}
}

const (
	RegisterClocksFieldSuShift = 2
	RegisterClocksFieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, CLOCKS can be accessed from a Secure, Unprivileged context.
func (r *RegisterClocksType) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClocksFieldSuMask) != 0
}

// SetSu If 1, and SP is also set, CLOCKS can be accessed from a Secure, Unprivileged context.
func (r *RegisterClocksType) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClocksFieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClocksFieldSuMask)
	}
}

const (
	RegisterClocksFieldSpShift = 3
	RegisterClocksFieldSpMask  = 0x8
)

// GetSp If 1, CLOCKS can be accessed from a Secure, Privileged context.
func (r *RegisterClocksType) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClocksFieldSpMask) != 0
}

// SetSp If 1, CLOCKS can be accessed from a Secure, Privileged context.
func (r *RegisterClocksType) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClocksFieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClocksFieldSpMask)
	}
}

const (
	RegisterClocksFieldCore0Shift = 4
	RegisterClocksFieldCore0Mask  = 0x10
)

// GetCore0 If 1, CLOCKS can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterClocksType) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClocksFieldCore0Mask) != 0
}

// SetCore0 If 1, CLOCKS can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterClocksType) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClocksFieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClocksFieldCore0Mask)
	}
}

const (
	RegisterClocksFieldCore1Shift = 5
	RegisterClocksFieldCore1Mask  = 0x20
)

// GetCore1 If 1, CLOCKS can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterClocksType) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClocksFieldCore1Mask) != 0
}

// SetCore1 If 1, CLOCKS can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterClocksType) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClocksFieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClocksFieldCore1Mask)
	}
}

const (
	RegisterClocksFieldDmaShift = 6
	RegisterClocksFieldDmaMask  = 0x40
)

// GetDma If 1, CLOCKS can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterClocksType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClocksFieldDmaMask) != 0
}

// SetDma If 1, CLOCKS can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterClocksType) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClocksFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClocksFieldDmaMask)
	}
}

const (
	RegisterClocksFieldDbgShift = 7
	RegisterClocksFieldDbgMask  = 0x80
)

// GetDbg If 1, CLOCKS can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterClocksType) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClocksFieldDbgMask) != 0
}

// SetDbg If 1, CLOCKS can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterClocksType) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClocksFieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClocksFieldDbgMask)
	}
}

// RegisterXoscType Control whether debugger, DMA, core 0 and core 1 can access XOSC, and at what security/privilege levels they can do so. Defaults to Secure, Privileged processor or debug access only. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterXoscType uint32

func (r *RegisterXoscType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterXoscType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterXoscType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterXoscType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterXoscType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterXoscFieldNsuShift = 0
	RegisterXoscFieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, XOSC can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterXoscType) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXoscFieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, XOSC can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterXoscType) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXoscFieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXoscFieldNsuMask)
	}
}

const (
	RegisterXoscFieldNspShift = 1
	RegisterXoscFieldNspMask  = 0x2
)

// GetNsp If 1, XOSC can be accessed from a Non-secure, Privileged context.
func (r *RegisterXoscType) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXoscFieldNspMask) != 0
}

// SetNsp If 1, XOSC can be accessed from a Non-secure, Privileged context.
func (r *RegisterXoscType) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXoscFieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXoscFieldNspMask)
	}
}

const (
	RegisterXoscFieldSuShift = 2
	RegisterXoscFieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, XOSC can be accessed from a Secure, Unprivileged context.
func (r *RegisterXoscType) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXoscFieldSuMask) != 0
}

// SetSu If 1, and SP is also set, XOSC can be accessed from a Secure, Unprivileged context.
func (r *RegisterXoscType) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXoscFieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXoscFieldSuMask)
	}
}

const (
	RegisterXoscFieldSpShift = 3
	RegisterXoscFieldSpMask  = 0x8
)

// GetSp If 1, XOSC can be accessed from a Secure, Privileged context.
func (r *RegisterXoscType) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXoscFieldSpMask) != 0
}

// SetSp If 1, XOSC can be accessed from a Secure, Privileged context.
func (r *RegisterXoscType) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXoscFieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXoscFieldSpMask)
	}
}

const (
	RegisterXoscFieldCore0Shift = 4
	RegisterXoscFieldCore0Mask  = 0x10
)

// GetCore0 If 1, XOSC can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXoscType) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXoscFieldCore0Mask) != 0
}

// SetCore0 If 1, XOSC can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXoscType) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXoscFieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXoscFieldCore0Mask)
	}
}

const (
	RegisterXoscFieldCore1Shift = 5
	RegisterXoscFieldCore1Mask  = 0x20
)

// GetCore1 If 1, XOSC can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXoscType) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXoscFieldCore1Mask) != 0
}

// SetCore1 If 1, XOSC can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXoscType) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXoscFieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXoscFieldCore1Mask)
	}
}

const (
	RegisterXoscFieldDmaShift = 6
	RegisterXoscFieldDmaMask  = 0x40
)

// GetDma If 1, XOSC can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXoscType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXoscFieldDmaMask) != 0
}

// SetDma If 1, XOSC can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXoscType) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXoscFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXoscFieldDmaMask)
	}
}

const (
	RegisterXoscFieldDbgShift = 7
	RegisterXoscFieldDbgMask  = 0x80
)

// GetDbg If 1, XOSC can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXoscType) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXoscFieldDbgMask) != 0
}

// SetDbg If 1, XOSC can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXoscType) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXoscFieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXoscFieldDbgMask)
	}
}

// RegisterRoscType Control whether debugger, DMA, core 0 and core 1 can access ROSC, and at what security/privilege levels they can do so. Defaults to Secure, Privileged processor or debug access only. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterRoscType uint32

func (r *RegisterRoscType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRoscType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRoscType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRoscType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRoscType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRoscFieldNsuShift = 0
	RegisterRoscFieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, ROSC can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterRoscType) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRoscFieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, ROSC can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterRoscType) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRoscFieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRoscFieldNsuMask)
	}
}

const (
	RegisterRoscFieldNspShift = 1
	RegisterRoscFieldNspMask  = 0x2
)

// GetNsp If 1, ROSC can be accessed from a Non-secure, Privileged context.
func (r *RegisterRoscType) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRoscFieldNspMask) != 0
}

// SetNsp If 1, ROSC can be accessed from a Non-secure, Privileged context.
func (r *RegisterRoscType) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRoscFieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRoscFieldNspMask)
	}
}

const (
	RegisterRoscFieldSuShift = 2
	RegisterRoscFieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, ROSC can be accessed from a Secure, Unprivileged context.
func (r *RegisterRoscType) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRoscFieldSuMask) != 0
}

// SetSu If 1, and SP is also set, ROSC can be accessed from a Secure, Unprivileged context.
func (r *RegisterRoscType) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRoscFieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRoscFieldSuMask)
	}
}

const (
	RegisterRoscFieldSpShift = 3
	RegisterRoscFieldSpMask  = 0x8
)

// GetSp If 1, ROSC can be accessed from a Secure, Privileged context.
func (r *RegisterRoscType) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRoscFieldSpMask) != 0
}

// SetSp If 1, ROSC can be accessed from a Secure, Privileged context.
func (r *RegisterRoscType) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRoscFieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRoscFieldSpMask)
	}
}

const (
	RegisterRoscFieldCore0Shift = 4
	RegisterRoscFieldCore0Mask  = 0x10
)

// GetCore0 If 1, ROSC can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterRoscType) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRoscFieldCore0Mask) != 0
}

// SetCore0 If 1, ROSC can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterRoscType) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRoscFieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRoscFieldCore0Mask)
	}
}

const (
	RegisterRoscFieldCore1Shift = 5
	RegisterRoscFieldCore1Mask  = 0x20
)

// GetCore1 If 1, ROSC can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterRoscType) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRoscFieldCore1Mask) != 0
}

// SetCore1 If 1, ROSC can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterRoscType) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRoscFieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRoscFieldCore1Mask)
	}
}

const (
	RegisterRoscFieldDmaShift = 6
	RegisterRoscFieldDmaMask  = 0x40
)

// GetDma If 1, ROSC can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterRoscType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRoscFieldDmaMask) != 0
}

// SetDma If 1, ROSC can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterRoscType) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRoscFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRoscFieldDmaMask)
	}
}

const (
	RegisterRoscFieldDbgShift = 7
	RegisterRoscFieldDbgMask  = 0x80
)

// GetDbg If 1, ROSC can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterRoscType) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRoscFieldDbgMask) != 0
}

// SetDbg If 1, ROSC can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterRoscType) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRoscFieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRoscFieldDbgMask)
	}
}

// RegisterPllsysType Control whether debugger, DMA, core 0 and core 1 can access PLL_SYS, and at what security/privilege levels they can do so. Defaults to Secure, Privileged processor or debug access only. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterPllsysType uint32

func (r *RegisterPllsysType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllsysType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllsysType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllsysType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllsysType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllsysFieldNsuShift = 0
	RegisterPllsysFieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, PLL_SYS can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterPllsysType) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllsysFieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, PLL_SYS can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterPllsysType) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllsysFieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllsysFieldNsuMask)
	}
}

const (
	RegisterPllsysFieldNspShift = 1
	RegisterPllsysFieldNspMask  = 0x2
)

// GetNsp If 1, PLL_SYS can be accessed from a Non-secure, Privileged context.
func (r *RegisterPllsysType) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllsysFieldNspMask) != 0
}

// SetNsp If 1, PLL_SYS can be accessed from a Non-secure, Privileged context.
func (r *RegisterPllsysType) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllsysFieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllsysFieldNspMask)
	}
}

const (
	RegisterPllsysFieldSuShift = 2
	RegisterPllsysFieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, PLL_SYS can be accessed from a Secure, Unprivileged context.
func (r *RegisterPllsysType) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllsysFieldSuMask) != 0
}

// SetSu If 1, and SP is also set, PLL_SYS can be accessed from a Secure, Unprivileged context.
func (r *RegisterPllsysType) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllsysFieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllsysFieldSuMask)
	}
}

const (
	RegisterPllsysFieldSpShift = 3
	RegisterPllsysFieldSpMask  = 0x8
)

// GetSp If 1, PLL_SYS can be accessed from a Secure, Privileged context.
func (r *RegisterPllsysType) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllsysFieldSpMask) != 0
}

// SetSp If 1, PLL_SYS can be accessed from a Secure, Privileged context.
func (r *RegisterPllsysType) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllsysFieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllsysFieldSpMask)
	}
}

const (
	RegisterPllsysFieldCore0Shift = 4
	RegisterPllsysFieldCore0Mask  = 0x10
)

// GetCore0 If 1, PLL_SYS can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPllsysType) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllsysFieldCore0Mask) != 0
}

// SetCore0 If 1, PLL_SYS can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPllsysType) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllsysFieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllsysFieldCore0Mask)
	}
}

const (
	RegisterPllsysFieldCore1Shift = 5
	RegisterPllsysFieldCore1Mask  = 0x20
)

// GetCore1 If 1, PLL_SYS can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPllsysType) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllsysFieldCore1Mask) != 0
}

// SetCore1 If 1, PLL_SYS can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPllsysType) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllsysFieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllsysFieldCore1Mask)
	}
}

const (
	RegisterPllsysFieldDmaShift = 6
	RegisterPllsysFieldDmaMask  = 0x40
)

// GetDma If 1, PLL_SYS can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPllsysType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllsysFieldDmaMask) != 0
}

// SetDma If 1, PLL_SYS can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPllsysType) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllsysFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllsysFieldDmaMask)
	}
}

const (
	RegisterPllsysFieldDbgShift = 7
	RegisterPllsysFieldDbgMask  = 0x80
)

// GetDbg If 1, PLL_SYS can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPllsysType) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllsysFieldDbgMask) != 0
}

// SetDbg If 1, PLL_SYS can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPllsysType) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllsysFieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllsysFieldDbgMask)
	}
}

// RegisterPllusbType Control whether debugger, DMA, core 0 and core 1 can access PLL_USB, and at what security/privilege levels they can do so. Defaults to Secure, Privileged processor or debug access only. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterPllusbType uint32

func (r *RegisterPllusbType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPllusbType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPllusbType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPllusbType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPllusbType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPllusbFieldNsuShift = 0
	RegisterPllusbFieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, PLL_USB can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterPllusbType) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusbFieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, PLL_USB can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterPllusbType) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusbFieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusbFieldNsuMask)
	}
}

const (
	RegisterPllusbFieldNspShift = 1
	RegisterPllusbFieldNspMask  = 0x2
)

// GetNsp If 1, PLL_USB can be accessed from a Non-secure, Privileged context.
func (r *RegisterPllusbType) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusbFieldNspMask) != 0
}

// SetNsp If 1, PLL_USB can be accessed from a Non-secure, Privileged context.
func (r *RegisterPllusbType) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusbFieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusbFieldNspMask)
	}
}

const (
	RegisterPllusbFieldSuShift = 2
	RegisterPllusbFieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, PLL_USB can be accessed from a Secure, Unprivileged context.
func (r *RegisterPllusbType) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusbFieldSuMask) != 0
}

// SetSu If 1, and SP is also set, PLL_USB can be accessed from a Secure, Unprivileged context.
func (r *RegisterPllusbType) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusbFieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusbFieldSuMask)
	}
}

const (
	RegisterPllusbFieldSpShift = 3
	RegisterPllusbFieldSpMask  = 0x8
)

// GetSp If 1, PLL_USB can be accessed from a Secure, Privileged context.
func (r *RegisterPllusbType) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusbFieldSpMask) != 0
}

// SetSp If 1, PLL_USB can be accessed from a Secure, Privileged context.
func (r *RegisterPllusbType) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusbFieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusbFieldSpMask)
	}
}

const (
	RegisterPllusbFieldCore0Shift = 4
	RegisterPllusbFieldCore0Mask  = 0x10
)

// GetCore0 If 1, PLL_USB can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPllusbType) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusbFieldCore0Mask) != 0
}

// SetCore0 If 1, PLL_USB can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPllusbType) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusbFieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusbFieldCore0Mask)
	}
}

const (
	RegisterPllusbFieldCore1Shift = 5
	RegisterPllusbFieldCore1Mask  = 0x20
)

// GetCore1 If 1, PLL_USB can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPllusbType) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusbFieldCore1Mask) != 0
}

// SetCore1 If 1, PLL_USB can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPllusbType) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusbFieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusbFieldCore1Mask)
	}
}

const (
	RegisterPllusbFieldDmaShift = 6
	RegisterPllusbFieldDmaMask  = 0x40
)

// GetDma If 1, PLL_USB can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPllusbType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusbFieldDmaMask) != 0
}

// SetDma If 1, PLL_USB can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPllusbType) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusbFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusbFieldDmaMask)
	}
}

const (
	RegisterPllusbFieldDbgShift = 7
	RegisterPllusbFieldDbgMask  = 0x80
)

// GetDbg If 1, PLL_USB can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPllusbType) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPllusbFieldDbgMask) != 0
}

// SetDbg If 1, PLL_USB can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPllusbType) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPllusbFieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPllusbFieldDbgMask)
	}
}

// RegisterTicksType Control whether debugger, DMA, core 0 and core 1 can access TICKS, and at what security/privilege levels they can do so. Defaults to Secure, Privileged processor or debug access only. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterTicksType uint32

func (r *RegisterTicksType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTicksType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTicksType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTicksType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTicksType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTicksFieldNsuShift = 0
	RegisterTicksFieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, TICKS can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterTicksType) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTicksFieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, TICKS can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterTicksType) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTicksFieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTicksFieldNsuMask)
	}
}

const (
	RegisterTicksFieldNspShift = 1
	RegisterTicksFieldNspMask  = 0x2
)

// GetNsp If 1, TICKS can be accessed from a Non-secure, Privileged context.
func (r *RegisterTicksType) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTicksFieldNspMask) != 0
}

// SetNsp If 1, TICKS can be accessed from a Non-secure, Privileged context.
func (r *RegisterTicksType) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTicksFieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTicksFieldNspMask)
	}
}

const (
	RegisterTicksFieldSuShift = 2
	RegisterTicksFieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, TICKS can be accessed from a Secure, Unprivileged context.
func (r *RegisterTicksType) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTicksFieldSuMask) != 0
}

// SetSu If 1, and SP is also set, TICKS can be accessed from a Secure, Unprivileged context.
func (r *RegisterTicksType) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTicksFieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTicksFieldSuMask)
	}
}

const (
	RegisterTicksFieldSpShift = 3
	RegisterTicksFieldSpMask  = 0x8
)

// GetSp If 1, TICKS can be accessed from a Secure, Privileged context.
func (r *RegisterTicksType) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTicksFieldSpMask) != 0
}

// SetSp If 1, TICKS can be accessed from a Secure, Privileged context.
func (r *RegisterTicksType) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTicksFieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTicksFieldSpMask)
	}
}

const (
	RegisterTicksFieldCore0Shift = 4
	RegisterTicksFieldCore0Mask  = 0x10
)

// GetCore0 If 1, TICKS can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTicksType) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTicksFieldCore0Mask) != 0
}

// SetCore0 If 1, TICKS can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTicksType) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTicksFieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTicksFieldCore0Mask)
	}
}

const (
	RegisterTicksFieldCore1Shift = 5
	RegisterTicksFieldCore1Mask  = 0x20
)

// GetCore1 If 1, TICKS can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTicksType) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTicksFieldCore1Mask) != 0
}

// SetCore1 If 1, TICKS can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTicksType) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTicksFieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTicksFieldCore1Mask)
	}
}

const (
	RegisterTicksFieldDmaShift = 6
	RegisterTicksFieldDmaMask  = 0x40
)

// GetDma If 1, TICKS can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTicksType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTicksFieldDmaMask) != 0
}

// SetDma If 1, TICKS can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTicksType) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTicksFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTicksFieldDmaMask)
	}
}

const (
	RegisterTicksFieldDbgShift = 7
	RegisterTicksFieldDbgMask  = 0x80
)

// GetDbg If 1, TICKS can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTicksType) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTicksFieldDbgMask) != 0
}

// SetDbg If 1, TICKS can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterTicksType) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTicksFieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTicksFieldDbgMask)
	}
}

// RegisterWatchdogType Control whether debugger, DMA, core 0 and core 1 can access WATCHDOG, and at what security/privilege levels they can do so. Defaults to Secure, Privileged processor or debug access only. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterWatchdogType uint32

func (r *RegisterWatchdogType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWatchdogType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWatchdogType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWatchdogType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWatchdogType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWatchdogFieldNsuShift = 0
	RegisterWatchdogFieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, WATCHDOG can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterWatchdogType) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWatchdogFieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, WATCHDOG can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterWatchdogType) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWatchdogFieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWatchdogFieldNsuMask)
	}
}

const (
	RegisterWatchdogFieldNspShift = 1
	RegisterWatchdogFieldNspMask  = 0x2
)

// GetNsp If 1, WATCHDOG can be accessed from a Non-secure, Privileged context.
func (r *RegisterWatchdogType) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWatchdogFieldNspMask) != 0
}

// SetNsp If 1, WATCHDOG can be accessed from a Non-secure, Privileged context.
func (r *RegisterWatchdogType) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWatchdogFieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWatchdogFieldNspMask)
	}
}

const (
	RegisterWatchdogFieldSuShift = 2
	RegisterWatchdogFieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, WATCHDOG can be accessed from a Secure, Unprivileged context.
func (r *RegisterWatchdogType) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWatchdogFieldSuMask) != 0
}

// SetSu If 1, and SP is also set, WATCHDOG can be accessed from a Secure, Unprivileged context.
func (r *RegisterWatchdogType) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWatchdogFieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWatchdogFieldSuMask)
	}
}

const (
	RegisterWatchdogFieldSpShift = 3
	RegisterWatchdogFieldSpMask  = 0x8
)

// GetSp If 1, WATCHDOG can be accessed from a Secure, Privileged context.
func (r *RegisterWatchdogType) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWatchdogFieldSpMask) != 0
}

// SetSp If 1, WATCHDOG can be accessed from a Secure, Privileged context.
func (r *RegisterWatchdogType) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWatchdogFieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWatchdogFieldSpMask)
	}
}

const (
	RegisterWatchdogFieldCore0Shift = 4
	RegisterWatchdogFieldCore0Mask  = 0x10
)

// GetCore0 If 1, WATCHDOG can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterWatchdogType) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWatchdogFieldCore0Mask) != 0
}

// SetCore0 If 1, WATCHDOG can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterWatchdogType) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWatchdogFieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWatchdogFieldCore0Mask)
	}
}

const (
	RegisterWatchdogFieldCore1Shift = 5
	RegisterWatchdogFieldCore1Mask  = 0x20
)

// GetCore1 If 1, WATCHDOG can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterWatchdogType) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWatchdogFieldCore1Mask) != 0
}

// SetCore1 If 1, WATCHDOG can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterWatchdogType) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWatchdogFieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWatchdogFieldCore1Mask)
	}
}

const (
	RegisterWatchdogFieldDmaShift = 6
	RegisterWatchdogFieldDmaMask  = 0x40
)

// GetDma If 1, WATCHDOG can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterWatchdogType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWatchdogFieldDmaMask) != 0
}

// SetDma If 1, WATCHDOG can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterWatchdogType) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWatchdogFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWatchdogFieldDmaMask)
	}
}

const (
	RegisterWatchdogFieldDbgShift = 7
	RegisterWatchdogFieldDbgMask  = 0x80
)

// GetDbg If 1, WATCHDOG can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterWatchdogType) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterWatchdogFieldDbgMask) != 0
}

// SetDbg If 1, WATCHDOG can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterWatchdogType) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterWatchdogFieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterWatchdogFieldDbgMask)
	}
}

// RegisterPsmType Control whether debugger, DMA, core 0 and core 1 can access PSM, and at what security/privilege levels they can do so. Defaults to Secure, Privileged processor or debug access only. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterPsmType uint32

func (r *RegisterPsmType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPsmType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPsmType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPsmType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPsmType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPsmFieldNsuShift = 0
	RegisterPsmFieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, PSM can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterPsmType) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsmFieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, PSM can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterPsmType) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPsmFieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPsmFieldNsuMask)
	}
}

const (
	RegisterPsmFieldNspShift = 1
	RegisterPsmFieldNspMask  = 0x2
)

// GetNsp If 1, PSM can be accessed from a Non-secure, Privileged context.
func (r *RegisterPsmType) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsmFieldNspMask) != 0
}

// SetNsp If 1, PSM can be accessed from a Non-secure, Privileged context.
func (r *RegisterPsmType) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPsmFieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPsmFieldNspMask)
	}
}

const (
	RegisterPsmFieldSuShift = 2
	RegisterPsmFieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, PSM can be accessed from a Secure, Unprivileged context.
func (r *RegisterPsmType) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsmFieldSuMask) != 0
}

// SetSu If 1, and SP is also set, PSM can be accessed from a Secure, Unprivileged context.
func (r *RegisterPsmType) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPsmFieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPsmFieldSuMask)
	}
}

const (
	RegisterPsmFieldSpShift = 3
	RegisterPsmFieldSpMask  = 0x8
)

// GetSp If 1, PSM can be accessed from a Secure, Privileged context.
func (r *RegisterPsmType) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsmFieldSpMask) != 0
}

// SetSp If 1, PSM can be accessed from a Secure, Privileged context.
func (r *RegisterPsmType) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPsmFieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPsmFieldSpMask)
	}
}

const (
	RegisterPsmFieldCore0Shift = 4
	RegisterPsmFieldCore0Mask  = 0x10
)

// GetCore0 If 1, PSM can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPsmType) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsmFieldCore0Mask) != 0
}

// SetCore0 If 1, PSM can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPsmType) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPsmFieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPsmFieldCore0Mask)
	}
}

const (
	RegisterPsmFieldCore1Shift = 5
	RegisterPsmFieldCore1Mask  = 0x20
)

// GetCore1 If 1, PSM can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPsmType) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsmFieldCore1Mask) != 0
}

// SetCore1 If 1, PSM can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPsmType) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPsmFieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPsmFieldCore1Mask)
	}
}

const (
	RegisterPsmFieldDmaShift = 6
	RegisterPsmFieldDmaMask  = 0x40
)

// GetDma If 1, PSM can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPsmType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsmFieldDmaMask) != 0
}

// SetDma If 1, PSM can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPsmType) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPsmFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPsmFieldDmaMask)
	}
}

const (
	RegisterPsmFieldDbgShift = 7
	RegisterPsmFieldDbgMask  = 0x80
)

// GetDbg If 1, PSM can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPsmType) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPsmFieldDbgMask) != 0
}

// SetDbg If 1, PSM can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterPsmType) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPsmFieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPsmFieldDbgMask)
	}
}

// RegisterXipctrlType Control whether debugger, DMA, core 0 and core 1 can access XIP_CTRL, and at what security/privilege levels they can do so. Defaults to Secure, Privileged processor or debug access only. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterXipctrlType uint32

func (r *RegisterXipctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterXipctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterXipctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterXipctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterXipctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterXipctrlFieldNsuShift = 0
	RegisterXipctrlFieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, XIP_CTRL can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterXipctrlType) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXipctrlFieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, XIP_CTRL can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterXipctrlType) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXipctrlFieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXipctrlFieldNsuMask)
	}
}

const (
	RegisterXipctrlFieldNspShift = 1
	RegisterXipctrlFieldNspMask  = 0x2
)

// GetNsp If 1, XIP_CTRL can be accessed from a Non-secure, Privileged context.
func (r *RegisterXipctrlType) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXipctrlFieldNspMask) != 0
}

// SetNsp If 1, XIP_CTRL can be accessed from a Non-secure, Privileged context.
func (r *RegisterXipctrlType) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXipctrlFieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXipctrlFieldNspMask)
	}
}

const (
	RegisterXipctrlFieldSuShift = 2
	RegisterXipctrlFieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, XIP_CTRL can be accessed from a Secure, Unprivileged context.
func (r *RegisterXipctrlType) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXipctrlFieldSuMask) != 0
}

// SetSu If 1, and SP is also set, XIP_CTRL can be accessed from a Secure, Unprivileged context.
func (r *RegisterXipctrlType) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXipctrlFieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXipctrlFieldSuMask)
	}
}

const (
	RegisterXipctrlFieldSpShift = 3
	RegisterXipctrlFieldSpMask  = 0x8
)

// GetSp If 1, XIP_CTRL can be accessed from a Secure, Privileged context.
func (r *RegisterXipctrlType) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXipctrlFieldSpMask) != 0
}

// SetSp If 1, XIP_CTRL can be accessed from a Secure, Privileged context.
func (r *RegisterXipctrlType) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXipctrlFieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXipctrlFieldSpMask)
	}
}

const (
	RegisterXipctrlFieldCore0Shift = 4
	RegisterXipctrlFieldCore0Mask  = 0x10
)

// GetCore0 If 1, XIP_CTRL can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXipctrlType) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXipctrlFieldCore0Mask) != 0
}

// SetCore0 If 1, XIP_CTRL can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXipctrlType) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXipctrlFieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXipctrlFieldCore0Mask)
	}
}

const (
	RegisterXipctrlFieldCore1Shift = 5
	RegisterXipctrlFieldCore1Mask  = 0x20
)

// GetCore1 If 1, XIP_CTRL can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXipctrlType) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXipctrlFieldCore1Mask) != 0
}

// SetCore1 If 1, XIP_CTRL can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXipctrlType) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXipctrlFieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXipctrlFieldCore1Mask)
	}
}

const (
	RegisterXipctrlFieldDmaShift = 6
	RegisterXipctrlFieldDmaMask  = 0x40
)

// GetDma If 1, XIP_CTRL can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXipctrlType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXipctrlFieldDmaMask) != 0
}

// SetDma If 1, XIP_CTRL can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXipctrlType) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXipctrlFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXipctrlFieldDmaMask)
	}
}

const (
	RegisterXipctrlFieldDbgShift = 7
	RegisterXipctrlFieldDbgMask  = 0x80
)

// GetDbg If 1, XIP_CTRL can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXipctrlType) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXipctrlFieldDbgMask) != 0
}

// SetDbg If 1, XIP_CTRL can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXipctrlType) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXipctrlFieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXipctrlFieldDbgMask)
	}
}

// RegisterXipqmiType Control whether debugger, DMA, core 0 and core 1 can access XIP_QMI, and at what security/privilege levels they can do so. Defaults to Secure, Privileged processor or debug access only. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterXipqmiType uint32

func (r *RegisterXipqmiType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterXipqmiType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterXipqmiType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterXipqmiType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterXipqmiType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterXipqmiFieldNsuShift = 0
	RegisterXipqmiFieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, XIP_QMI can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterXipqmiType) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXipqmiFieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, XIP_QMI can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterXipqmiType) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXipqmiFieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXipqmiFieldNsuMask)
	}
}

const (
	RegisterXipqmiFieldNspShift = 1
	RegisterXipqmiFieldNspMask  = 0x2
)

// GetNsp If 1, XIP_QMI can be accessed from a Non-secure, Privileged context.
func (r *RegisterXipqmiType) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXipqmiFieldNspMask) != 0
}

// SetNsp If 1, XIP_QMI can be accessed from a Non-secure, Privileged context.
func (r *RegisterXipqmiType) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXipqmiFieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXipqmiFieldNspMask)
	}
}

const (
	RegisterXipqmiFieldSuShift = 2
	RegisterXipqmiFieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, XIP_QMI can be accessed from a Secure, Unprivileged context.
func (r *RegisterXipqmiType) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXipqmiFieldSuMask) != 0
}

// SetSu If 1, and SP is also set, XIP_QMI can be accessed from a Secure, Unprivileged context.
func (r *RegisterXipqmiType) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXipqmiFieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXipqmiFieldSuMask)
	}
}

const (
	RegisterXipqmiFieldSpShift = 3
	RegisterXipqmiFieldSpMask  = 0x8
)

// GetSp If 1, XIP_QMI can be accessed from a Secure, Privileged context.
func (r *RegisterXipqmiType) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXipqmiFieldSpMask) != 0
}

// SetSp If 1, XIP_QMI can be accessed from a Secure, Privileged context.
func (r *RegisterXipqmiType) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXipqmiFieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXipqmiFieldSpMask)
	}
}

const (
	RegisterXipqmiFieldCore0Shift = 4
	RegisterXipqmiFieldCore0Mask  = 0x10
)

// GetCore0 If 1, XIP_QMI can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXipqmiType) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXipqmiFieldCore0Mask) != 0
}

// SetCore0 If 1, XIP_QMI can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXipqmiType) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXipqmiFieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXipqmiFieldCore0Mask)
	}
}

const (
	RegisterXipqmiFieldCore1Shift = 5
	RegisterXipqmiFieldCore1Mask  = 0x20
)

// GetCore1 If 1, XIP_QMI can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXipqmiType) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXipqmiFieldCore1Mask) != 0
}

// SetCore1 If 1, XIP_QMI can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXipqmiType) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXipqmiFieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXipqmiFieldCore1Mask)
	}
}

const (
	RegisterXipqmiFieldDmaShift = 6
	RegisterXipqmiFieldDmaMask  = 0x40
)

// GetDma If 1, XIP_QMI can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXipqmiType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXipqmiFieldDmaMask) != 0
}

// SetDma If 1, XIP_QMI can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXipqmiType) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXipqmiFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXipqmiFieldDmaMask)
	}
}

const (
	RegisterXipqmiFieldDbgShift = 7
	RegisterXipqmiFieldDbgMask  = 0x80
)

// GetDbg If 1, XIP_QMI can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXipqmiType) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXipqmiFieldDbgMask) != 0
}

// SetDbg If 1, XIP_QMI can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXipqmiType) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXipqmiFieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXipqmiFieldDbgMask)
	}
}

// RegisterXipauxType Control whether debugger, DMA, core 0 and core 1 can access XIP_AUX, and at what security/privilege levels they can do so. Defaults to Secure, Privileged access only. This register is writable only from a Secure, Privileged processor or debugger, with the exception of the NSU bit, which becomes Non-secure-Privileged-writable when the NSP bit is set.
type RegisterXipauxType uint32

func (r *RegisterXipauxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterXipauxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterXipauxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterXipauxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterXipauxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterXipauxFieldNsuShift = 0
	RegisterXipauxFieldNsuMask  = 0x1
)

// GetNsu If 1, and NSP is also set, XIP_AUX can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterXipauxType) GetNsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXipauxFieldNsuMask) != 0
}

// SetNsu If 1, and NSP is also set, XIP_AUX can be accessed from a Non-secure, Unprivileged context. This bit is writable from a Non-secure, Privileged context, if and only if the NSP bit is set.
func (r *RegisterXipauxType) SetNsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXipauxFieldNsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXipauxFieldNsuMask)
	}
}

const (
	RegisterXipauxFieldNspShift = 1
	RegisterXipauxFieldNspMask  = 0x2
)

// GetNsp If 1, XIP_AUX can be accessed from a Non-secure, Privileged context.
func (r *RegisterXipauxType) GetNsp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXipauxFieldNspMask) != 0
}

// SetNsp If 1, XIP_AUX can be accessed from a Non-secure, Privileged context.
func (r *RegisterXipauxType) SetNsp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXipauxFieldNspMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXipauxFieldNspMask)
	}
}

const (
	RegisterXipauxFieldSuShift = 2
	RegisterXipauxFieldSuMask  = 0x4
)

// GetSu If 1, and SP is also set, XIP_AUX can be accessed from a Secure, Unprivileged context.
func (r *RegisterXipauxType) GetSu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXipauxFieldSuMask) != 0
}

// SetSu If 1, and SP is also set, XIP_AUX can be accessed from a Secure, Unprivileged context.
func (r *RegisterXipauxType) SetSu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXipauxFieldSuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXipauxFieldSuMask)
	}
}

const (
	RegisterXipauxFieldSpShift = 3
	RegisterXipauxFieldSpMask  = 0x8
)

// GetSp If 1, XIP_AUX can be accessed from a Secure, Privileged context.
func (r *RegisterXipauxType) GetSp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXipauxFieldSpMask) != 0
}

// SetSp If 1, XIP_AUX can be accessed from a Secure, Privileged context.
func (r *RegisterXipauxType) SetSp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXipauxFieldSpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXipauxFieldSpMask)
	}
}

const (
	RegisterXipauxFieldCore0Shift = 4
	RegisterXipauxFieldCore0Mask  = 0x10
)

// GetCore0 If 1, XIP_AUX can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXipauxType) GetCore0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXipauxFieldCore0Mask) != 0
}

// SetCore0 If 1, XIP_AUX can be accessed by core 0, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXipauxType) SetCore0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXipauxFieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXipauxFieldCore0Mask)
	}
}

const (
	RegisterXipauxFieldCore1Shift = 5
	RegisterXipauxFieldCore1Mask  = 0x20
)

// GetCore1 If 1, XIP_AUX can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXipauxType) GetCore1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXipauxFieldCore1Mask) != 0
}

// SetCore1 If 1, XIP_AUX can be accessed by core 1, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXipauxType) SetCore1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXipauxFieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXipauxFieldCore1Mask)
	}
}

const (
	RegisterXipauxFieldDmaShift = 6
	RegisterXipauxFieldDmaMask  = 0x40
)

// GetDma If 1, XIP_AUX can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXipauxType) GetDma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXipauxFieldDmaMask) != 0
}

// SetDma If 1, XIP_AUX can be accessed by the DMA, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXipauxType) SetDma(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXipauxFieldDmaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXipauxFieldDmaMask)
	}
}

const (
	RegisterXipauxFieldDbgShift = 7
	RegisterXipauxFieldDbgMask  = 0x80
)

// GetDbg If 1, XIP_AUX can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXipauxType) GetDbg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterXipauxFieldDbgMask) != 0
}

// SetDbg If 1, XIP_AUX can be accessed by the debugger, at security/privilege levels permitted by SP/NSP/SU/NSU in this register.
func (r *RegisterXipauxType) SetDbg(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterXipauxFieldDbgMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterXipauxFieldDbgMask)
	}
}
