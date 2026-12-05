//go:build arm && cortexm && cortexm33 && armv8m_main && thumb && rp2350

package syscfg

import (
	"unsafe"
	"volatile"
)

var (
	Syscfg = (*_syscfg)(unsafe.Pointer(uintptr(0x40008000)))
)

type _syscfg struct {
	Procconfig         RegisterProcconfigType
	Procinsyncbypass   RegisterProcinsyncbypassType
	Procinsyncbypasshi RegisterProcinsyncbypasshiType
	Dbgforce           RegisterDbgforceType
	Mempowerdown       RegisterMempowerdownType
	Auxctrl            RegisterAuxctrlType
}

// RegisterProcconfigType Configuration for processors
type RegisterProcconfigType uint32

func (r *RegisterProcconfigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcconfigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcconfigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcconfigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcconfigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcconfigFieldProc0haltedShift = 0
	RegisterProcconfigFieldProc0haltedMask  = 0x1
)

// GetProc0halted Indication that proc0 has halted
func (r *RegisterProcconfigType) GetProc0halted() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcconfigFieldProc0haltedMask) != 0
}

const (
	RegisterProcconfigFieldProc1haltedShift = 1
	RegisterProcconfigFieldProc1haltedMask  = 0x2
)

// GetProc1halted Indication that proc1 has halted
func (r *RegisterProcconfigType) GetProc1halted() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcconfigFieldProc1haltedMask) != 0
}

// RegisterProcinsyncbypassType For each bit, if 1, bypass the input synchronizer between that GPIO and the GPIO input register in the SIO. The input synchronizers should generally be unbypassed, to avoid injecting metastabilities into processors. If you're feeling brave, you can bypass to save two cycles of input latency. This register applies to GPIO 0...31.
type RegisterProcinsyncbypassType uint32

func (r *RegisterProcinsyncbypassType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcinsyncbypassType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcinsyncbypassType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcinsyncbypassType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcinsyncbypassType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcinsyncbypassFieldGpioShift = 0
	RegisterProcinsyncbypassFieldGpioMask  = 0xffffffff
)

func (r *RegisterProcinsyncbypassType) GetGpio() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProcinsyncbypassFieldGpioMask) >> RegisterProcinsyncbypassFieldGpioShift)
}

func (r *RegisterProcinsyncbypassType) SetGpio(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcinsyncbypassFieldGpioMask)|(uint32(value)<<RegisterProcinsyncbypassFieldGpioShift))
}

// RegisterProcinsyncbypasshiType For each bit, if 1, bypass the input synchronizer between that GPIO and the GPIO input register in the SIO. The input synchronizers should generally be unbypassed, to avoid injecting metastabilities into processors. If you're feeling brave, you can bypass to save two cycles of input latency. This register applies to GPIO 32...47. USB GPIO 56..57 QSPI GPIO 58..63
type RegisterProcinsyncbypasshiType uint32

func (r *RegisterProcinsyncbypasshiType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcinsyncbypasshiType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcinsyncbypasshiType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcinsyncbypasshiType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcinsyncbypasshiType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcinsyncbypasshiFieldGpioShift = 0
	RegisterProcinsyncbypasshiFieldGpioMask  = 0xffff
)

func (r *RegisterProcinsyncbypasshiType) GetGpio() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterProcinsyncbypasshiFieldGpioMask) >> RegisterProcinsyncbypasshiFieldGpioShift)
}

func (r *RegisterProcinsyncbypasshiType) SetGpio(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcinsyncbypasshiFieldGpioMask)|(uint32(value)<<RegisterProcinsyncbypasshiFieldGpioShift))
}

const (
	RegisterProcinsyncbypasshiFieldUsbdpShift = 24
	RegisterProcinsyncbypasshiFieldUsbdpMask  = 0x1000000
)

func (r *RegisterProcinsyncbypasshiType) GetUsbdp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcinsyncbypasshiFieldUsbdpMask) != 0
}

func (r *RegisterProcinsyncbypasshiType) SetUsbdp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcinsyncbypasshiFieldUsbdpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcinsyncbypasshiFieldUsbdpMask)
	}
}

const (
	RegisterProcinsyncbypasshiFieldUsbdmShift = 25
	RegisterProcinsyncbypasshiFieldUsbdmMask  = 0x2000000
)

func (r *RegisterProcinsyncbypasshiType) GetUsbdm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcinsyncbypasshiFieldUsbdmMask) != 0
}

func (r *RegisterProcinsyncbypasshiType) SetUsbdm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcinsyncbypasshiFieldUsbdmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcinsyncbypasshiFieldUsbdmMask)
	}
}

const (
	RegisterProcinsyncbypasshiFieldQspisckShift = 26
	RegisterProcinsyncbypasshiFieldQspisckMask  = 0x4000000
)

func (r *RegisterProcinsyncbypasshiType) GetQspisck() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcinsyncbypasshiFieldQspisckMask) != 0
}

func (r *RegisterProcinsyncbypasshiType) SetQspisck(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcinsyncbypasshiFieldQspisckMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcinsyncbypasshiFieldQspisckMask)
	}
}

const (
	RegisterProcinsyncbypasshiFieldQspicsnShift = 27
	RegisterProcinsyncbypasshiFieldQspicsnMask  = 0x8000000
)

func (r *RegisterProcinsyncbypasshiType) GetQspicsn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcinsyncbypasshiFieldQspicsnMask) != 0
}

func (r *RegisterProcinsyncbypasshiType) SetQspicsn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcinsyncbypasshiFieldQspicsnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcinsyncbypasshiFieldQspicsnMask)
	}
}

const (
	RegisterProcinsyncbypasshiFieldQspisdShift = 28
	RegisterProcinsyncbypasshiFieldQspisdMask  = 0xf0000000
)

func (r *RegisterProcinsyncbypasshiType) GetQspisd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcinsyncbypasshiFieldQspisdMask) >> RegisterProcinsyncbypasshiFieldQspisdShift)
}

func (r *RegisterProcinsyncbypasshiType) SetQspisd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcinsyncbypasshiFieldQspisdMask)|(uint32(value)<<RegisterProcinsyncbypasshiFieldQspisdShift))
}

// RegisterDbgforceType Directly control the chip SWD debug port
type RegisterDbgforceType uint32

func (r *RegisterDbgforceType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbgforceType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbgforceType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbgforceType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbgforceType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbgforceFieldSwdoShift = 0
	RegisterDbgforceFieldSwdoMask  = 0x1
)

// GetSwdo Observe the value of SWDIO output.
func (r *RegisterDbgforceType) GetSwdo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbgforceFieldSwdoMask) != 0
}

const (
	RegisterDbgforceFieldSwdiShift = 1
	RegisterDbgforceFieldSwdiMask  = 0x2
)

// GetSwdi Directly drive SWDIO input, if ATTACH is set
func (r *RegisterDbgforceType) GetSwdi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbgforceFieldSwdiMask) != 0
}

// SetSwdi Directly drive SWDIO input, if ATTACH is set
func (r *RegisterDbgforceType) SetSwdi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDbgforceFieldSwdiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDbgforceFieldSwdiMask)
	}
}

const (
	RegisterDbgforceFieldSwclkShift = 2
	RegisterDbgforceFieldSwclkMask  = 0x4
)

// GetSwclk Directly drive SWCLK, if ATTACH is set
func (r *RegisterDbgforceType) GetSwclk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbgforceFieldSwclkMask) != 0
}

// SetSwclk Directly drive SWCLK, if ATTACH is set
func (r *RegisterDbgforceType) SetSwclk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDbgforceFieldSwclkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDbgforceFieldSwclkMask)
	}
}

const (
	RegisterDbgforceFieldAttachShift = 3
	RegisterDbgforceFieldAttachMask  = 0x8
)

// GetAttach Attach chip debug port to syscfg controls, and disconnect it from external SWD pads.
func (r *RegisterDbgforceType) GetAttach() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbgforceFieldAttachMask) != 0
}

// SetAttach Attach chip debug port to syscfg controls, and disconnect it from external SWD pads.
func (r *RegisterDbgforceType) SetAttach(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDbgforceFieldAttachMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDbgforceFieldAttachMask)
	}
}

// RegisterMempowerdownType Control PD pins to memories. Set high to put memories to a low power state. In this state the memories will retain contents but not be accessible Use with caution
type RegisterMempowerdownType uint32

func (r *RegisterMempowerdownType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMempowerdownType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMempowerdownType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMempowerdownType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMempowerdownType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMempowerdownFieldSram0Shift = 0
	RegisterMempowerdownFieldSram0Mask  = 0x1
)

func (r *RegisterMempowerdownType) GetSram0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMempowerdownFieldSram0Mask) != 0
}

func (r *RegisterMempowerdownType) SetSram0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMempowerdownFieldSram0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMempowerdownFieldSram0Mask)
	}
}

const (
	RegisterMempowerdownFieldSram1Shift = 1
	RegisterMempowerdownFieldSram1Mask  = 0x2
)

func (r *RegisterMempowerdownType) GetSram1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMempowerdownFieldSram1Mask) != 0
}

func (r *RegisterMempowerdownType) SetSram1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMempowerdownFieldSram1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMempowerdownFieldSram1Mask)
	}
}

const (
	RegisterMempowerdownFieldSram2Shift = 2
	RegisterMempowerdownFieldSram2Mask  = 0x4
)

func (r *RegisterMempowerdownType) GetSram2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMempowerdownFieldSram2Mask) != 0
}

func (r *RegisterMempowerdownType) SetSram2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMempowerdownFieldSram2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMempowerdownFieldSram2Mask)
	}
}

const (
	RegisterMempowerdownFieldSram3Shift = 3
	RegisterMempowerdownFieldSram3Mask  = 0x8
)

func (r *RegisterMempowerdownType) GetSram3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMempowerdownFieldSram3Mask) != 0
}

func (r *RegisterMempowerdownType) SetSram3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMempowerdownFieldSram3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMempowerdownFieldSram3Mask)
	}
}

const (
	RegisterMempowerdownFieldSram4Shift = 4
	RegisterMempowerdownFieldSram4Mask  = 0x10
)

func (r *RegisterMempowerdownType) GetSram4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMempowerdownFieldSram4Mask) != 0
}

func (r *RegisterMempowerdownType) SetSram4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMempowerdownFieldSram4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMempowerdownFieldSram4Mask)
	}
}

const (
	RegisterMempowerdownFieldSram5Shift = 5
	RegisterMempowerdownFieldSram5Mask  = 0x20
)

func (r *RegisterMempowerdownType) GetSram5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMempowerdownFieldSram5Mask) != 0
}

func (r *RegisterMempowerdownType) SetSram5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMempowerdownFieldSram5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMempowerdownFieldSram5Mask)
	}
}

const (
	RegisterMempowerdownFieldSram6Shift = 6
	RegisterMempowerdownFieldSram6Mask  = 0x40
)

func (r *RegisterMempowerdownType) GetSram6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMempowerdownFieldSram6Mask) != 0
}

func (r *RegisterMempowerdownType) SetSram6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMempowerdownFieldSram6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMempowerdownFieldSram6Mask)
	}
}

const (
	RegisterMempowerdownFieldSram7Shift = 7
	RegisterMempowerdownFieldSram7Mask  = 0x80
)

func (r *RegisterMempowerdownType) GetSram7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMempowerdownFieldSram7Mask) != 0
}

func (r *RegisterMempowerdownType) SetSram7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMempowerdownFieldSram7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMempowerdownFieldSram7Mask)
	}
}

const (
	RegisterMempowerdownFieldSram8Shift = 8
	RegisterMempowerdownFieldSram8Mask  = 0x100
)

func (r *RegisterMempowerdownType) GetSram8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMempowerdownFieldSram8Mask) != 0
}

func (r *RegisterMempowerdownType) SetSram8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMempowerdownFieldSram8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMempowerdownFieldSram8Mask)
	}
}

const (
	RegisterMempowerdownFieldSram9Shift = 9
	RegisterMempowerdownFieldSram9Mask  = 0x200
)

func (r *RegisterMempowerdownType) GetSram9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMempowerdownFieldSram9Mask) != 0
}

func (r *RegisterMempowerdownType) SetSram9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMempowerdownFieldSram9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMempowerdownFieldSram9Mask)
	}
}

const (
	RegisterMempowerdownFieldUsbShift = 10
	RegisterMempowerdownFieldUsbMask  = 0x400
)

func (r *RegisterMempowerdownType) GetUsb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMempowerdownFieldUsbMask) != 0
}

func (r *RegisterMempowerdownType) SetUsb(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMempowerdownFieldUsbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMempowerdownFieldUsbMask)
	}
}

const (
	RegisterMempowerdownFieldRomShift = 11
	RegisterMempowerdownFieldRomMask  = 0x800
)

func (r *RegisterMempowerdownType) GetRom() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMempowerdownFieldRomMask) != 0
}

func (r *RegisterMempowerdownType) SetRom(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMempowerdownFieldRomMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMempowerdownFieldRomMask)
	}
}

const (
	RegisterMempowerdownFieldBootramShift = 12
	RegisterMempowerdownFieldBootramMask  = 0x1000
)

func (r *RegisterMempowerdownType) GetBootram() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMempowerdownFieldBootramMask) != 0
}

func (r *RegisterMempowerdownType) SetBootram(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMempowerdownFieldBootramMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMempowerdownFieldBootramMask)
	}
}

// RegisterAuxctrlType Auxiliary system control register
type RegisterAuxctrlType uint32

func (r *RegisterAuxctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAuxctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAuxctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAuxctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAuxctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAuxctrlFieldAuxctrlShift = 0
	RegisterAuxctrlFieldAuxctrlMask  = 0xff
)

// GetAuxctrl * Bits 7:3: Reserved * Bit 2: Set to mask OTP power analogue power supply detection from resetting OTP controller and PSM * Bit 1: When clear, the LPOSC output is XORed into the TRNG ROSC output as an additional, uncorrelated entropy source. When set, this behaviour is disabled. * Bit 0: Force POWMAN clock to switch to LPOSC, by asserting its WDRESET input. This must be set before initiating a watchdog reset of the RSM from a stage that includes CLOCKS, if POWMAN is running from clk_ref at the point that the watchdog reset takes place. Otherwise, the short pulse generated on clk_ref by the reset of the CLOCKS block may affect POWMAN register state.
func (r *RegisterAuxctrlType) GetAuxctrl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAuxctrlFieldAuxctrlMask) >> RegisterAuxctrlFieldAuxctrlShift)
}

// SetAuxctrl * Bits 7:3: Reserved * Bit 2: Set to mask OTP power analogue power supply detection from resetting OTP controller and PSM * Bit 1: When clear, the LPOSC output is XORed into the TRNG ROSC output as an additional, uncorrelated entropy source. When set, this behaviour is disabled. * Bit 0: Force POWMAN clock to switch to LPOSC, by asserting its WDRESET input. This must be set before initiating a watchdog reset of the RSM from a stage that includes CLOCKS, if POWMAN is running from clk_ref at the point that the watchdog reset takes place. Otherwise, the short pulse generated on clk_ref by the reset of the CLOCKS block may affect POWMAN register state.
func (r *RegisterAuxctrlType) SetAuxctrl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAuxctrlFieldAuxctrlMask)|(uint32(value)<<RegisterAuxctrlFieldAuxctrlShift))
}
