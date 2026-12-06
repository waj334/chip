//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && rp2040

package syscfg

import (
	"unsafe"
	"volatile"
)

var (
	Syscfg = (*_syscfg)(unsafe.Pointer(uintptr(0x40004000)))
)

type _syscfg struct {
	Proc0nmimask       RegisterProc0nmimaskType
	Proc1nmimask       RegisterProc1nmimaskType
	Procconfig         RegisterProcconfigType
	Procinsyncbypass   RegisterProcinsyncbypassType
	Procinsyncbypasshi RegisterProcinsyncbypasshiType
	Dbgforce           RegisterDbgforceType
	Mempowerdown       RegisterMempowerdownType
}

// RegisterProc0nmimaskType Processor core 0 NMI source mask
type RegisterProc0nmimaskType uint32

func (r *RegisterProc0nmimaskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc0nmimaskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc0nmimaskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc0nmimaskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc0nmimaskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc0nmimaskFieldProc0nmimaskShift = 0
	RegisterProc0nmimaskFieldProc0nmimaskMask  = 0xffffffff
)

// GetProc0nmimask Set a bit high to enable NMI from that IRQ
func (r *RegisterProc0nmimaskType) GetProc0nmimask() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProc0nmimaskFieldProc0nmimaskMask) >> RegisterProc0nmimaskFieldProc0nmimaskShift)
}

// SetProc0nmimask Set a bit high to enable NMI from that IRQ
func (r *RegisterProc0nmimaskType) SetProc0nmimask(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProc0nmimaskFieldProc0nmimaskMask)|(uint32(value)<<RegisterProc0nmimaskFieldProc0nmimaskShift))
}

// RegisterProc1nmimaskType Processor core 1 NMI source mask
type RegisterProc1nmimaskType uint32

func (r *RegisterProc1nmimaskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProc1nmimaskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProc1nmimaskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProc1nmimaskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProc1nmimaskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProc1nmimaskFieldProc1nmimaskShift = 0
	RegisterProc1nmimaskFieldProc1nmimaskMask  = 0xffffffff
)

// GetProc1nmimask Set a bit high to enable NMI from that IRQ
func (r *RegisterProc1nmimaskType) GetProc1nmimask() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProc1nmimaskFieldProc1nmimaskMask) >> RegisterProc1nmimaskFieldProc1nmimaskShift)
}

// SetProc1nmimask Set a bit high to enable NMI from that IRQ
func (r *RegisterProc1nmimaskType) SetProc1nmimask(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProc1nmimaskFieldProc1nmimaskMask)|(uint32(value)<<RegisterProc1nmimaskFieldProc1nmimaskShift))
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

const (
	RegisterProcconfigFieldProc0dapinstidShift = 24
	RegisterProcconfigFieldProc0dapinstidMask  = 0xf000000
)

// GetProc0dapinstid Configure proc0 DAP instance ID. Recommend that this is NOT changed until you require debug access in multi-chip environment WARNING: do not set to 15 as this is reserved for RescueDP
func (r *RegisterProcconfigType) GetProc0dapinstid() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcconfigFieldProc0dapinstidMask) >> RegisterProcconfigFieldProc0dapinstidShift)
}

// SetProc0dapinstid Configure proc0 DAP instance ID. Recommend that this is NOT changed until you require debug access in multi-chip environment WARNING: do not set to 15 as this is reserved for RescueDP
func (r *RegisterProcconfigType) SetProc0dapinstid(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcconfigFieldProc0dapinstidMask)|(uint32(value)<<RegisterProcconfigFieldProc0dapinstidShift))
}

const (
	RegisterProcconfigFieldProc1dapinstidShift = 28
	RegisterProcconfigFieldProc1dapinstidMask  = 0xf0000000
)

// GetProc1dapinstid Configure proc1 DAP instance ID. Recommend that this is NOT changed until you require debug access in multi-chip environment WARNING: do not set to 15 as this is reserved for RescueDP
func (r *RegisterProcconfigType) GetProc1dapinstid() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcconfigFieldProc1dapinstidMask) >> RegisterProcconfigFieldProc1dapinstidShift)
}

// SetProc1dapinstid Configure proc1 DAP instance ID. Recommend that this is NOT changed until you require debug access in multi-chip environment WARNING: do not set to 15 as this is reserved for RescueDP
func (r *RegisterProcconfigType) SetProc1dapinstid(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcconfigFieldProc1dapinstidMask)|(uint32(value)<<RegisterProcconfigFieldProc1dapinstidShift))
}

// RegisterProcinsyncbypassType For each bit, if 1, bypass the input synchronizer between that GPIO and the GPIO input register in the SIO. The input synchronizers should generally be unbypassed, to avoid injecting metastabilities into processors. If you're feeling brave, you can bypass to save two cycles of input latency. This register applies to GPIO 0...29.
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
	RegisterProcinsyncbypassFieldProcinsyncbypassShift = 0
	RegisterProcinsyncbypassFieldProcinsyncbypassMask  = 0x3fffffff
)

func (r *RegisterProcinsyncbypassType) GetProcinsyncbypass() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProcinsyncbypassFieldProcinsyncbypassMask) >> RegisterProcinsyncbypassFieldProcinsyncbypassShift)
}

func (r *RegisterProcinsyncbypassType) SetProcinsyncbypass(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcinsyncbypassFieldProcinsyncbypassMask)|(uint32(value)<<RegisterProcinsyncbypassFieldProcinsyncbypassShift))
}

// RegisterProcinsyncbypasshiType For each bit, if 1, bypass the input synchronizer between that GPIO and the GPIO input register in the SIO. The input synchronizers should generally be unbypassed, to avoid injecting metastabilities into processors. If you're feeling brave, you can bypass to save two cycles of input latency. This register applies to GPIO 30...35 (the QSPI IOs).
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
	RegisterProcinsyncbypasshiFieldProcinsyncbypasshiShift = 0
	RegisterProcinsyncbypasshiFieldProcinsyncbypasshiMask  = 0x3f
)

func (r *RegisterProcinsyncbypasshiType) GetProcinsyncbypasshi() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcinsyncbypasshiFieldProcinsyncbypasshiMask) >> RegisterProcinsyncbypasshiFieldProcinsyncbypasshiShift)
}

func (r *RegisterProcinsyncbypasshiType) SetProcinsyncbypasshi(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcinsyncbypasshiFieldProcinsyncbypasshiMask)|(uint32(value)<<RegisterProcinsyncbypasshiFieldProcinsyncbypasshiShift))
}

// RegisterDbgforceType Directly control the SWD debug port of either processor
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
	RegisterDbgforceFieldProc0swdoShift = 0
	RegisterDbgforceFieldProc0swdoMask  = 0x1
)

// GetProc0swdo Observe the value of processor 0 SWDIO output.
func (r *RegisterDbgforceType) GetProc0swdo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbgforceFieldProc0swdoMask) != 0
}

const (
	RegisterDbgforceFieldProc0swdiShift = 1
	RegisterDbgforceFieldProc0swdiMask  = 0x2
)

// GetProc0swdi Directly drive processor 0 SWDIO input, if PROC0_ATTACH is set
func (r *RegisterDbgforceType) GetProc0swdi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbgforceFieldProc0swdiMask) != 0
}

// SetProc0swdi Directly drive processor 0 SWDIO input, if PROC0_ATTACH is set
func (r *RegisterDbgforceType) SetProc0swdi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDbgforceFieldProc0swdiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDbgforceFieldProc0swdiMask)
	}
}

const (
	RegisterDbgforceFieldProc0swclkShift = 2
	RegisterDbgforceFieldProc0swclkMask  = 0x4
)

// GetProc0swclk Directly drive processor 0 SWCLK, if PROC0_ATTACH is set
func (r *RegisterDbgforceType) GetProc0swclk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbgforceFieldProc0swclkMask) != 0
}

// SetProc0swclk Directly drive processor 0 SWCLK, if PROC0_ATTACH is set
func (r *RegisterDbgforceType) SetProc0swclk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDbgforceFieldProc0swclkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDbgforceFieldProc0swclkMask)
	}
}

const (
	RegisterDbgforceFieldProc0attachShift = 3
	RegisterDbgforceFieldProc0attachMask  = 0x8
)

// GetProc0attach Attach processor 0 debug port to syscfg controls, and disconnect it from external SWD pads.
func (r *RegisterDbgforceType) GetProc0attach() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbgforceFieldProc0attachMask) != 0
}

// SetProc0attach Attach processor 0 debug port to syscfg controls, and disconnect it from external SWD pads.
func (r *RegisterDbgforceType) SetProc0attach(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDbgforceFieldProc0attachMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDbgforceFieldProc0attachMask)
	}
}

const (
	RegisterDbgforceFieldProc1swdoShift = 4
	RegisterDbgforceFieldProc1swdoMask  = 0x10
)

// GetProc1swdo Observe the value of processor 1 SWDIO output.
func (r *RegisterDbgforceType) GetProc1swdo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbgforceFieldProc1swdoMask) != 0
}

const (
	RegisterDbgforceFieldProc1swdiShift = 5
	RegisterDbgforceFieldProc1swdiMask  = 0x20
)

// GetProc1swdi Directly drive processor 1 SWDIO input, if PROC1_ATTACH is set
func (r *RegisterDbgforceType) GetProc1swdi() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbgforceFieldProc1swdiMask) != 0
}

// SetProc1swdi Directly drive processor 1 SWDIO input, if PROC1_ATTACH is set
func (r *RegisterDbgforceType) SetProc1swdi(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDbgforceFieldProc1swdiMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDbgforceFieldProc1swdiMask)
	}
}

const (
	RegisterDbgforceFieldProc1swclkShift = 6
	RegisterDbgforceFieldProc1swclkMask  = 0x40
)

// GetProc1swclk Directly drive processor 1 SWCLK, if PROC1_ATTACH is set
func (r *RegisterDbgforceType) GetProc1swclk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbgforceFieldProc1swclkMask) != 0
}

// SetProc1swclk Directly drive processor 1 SWCLK, if PROC1_ATTACH is set
func (r *RegisterDbgforceType) SetProc1swclk(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDbgforceFieldProc1swclkMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDbgforceFieldProc1swclkMask)
	}
}

const (
	RegisterDbgforceFieldProc1attachShift = 7
	RegisterDbgforceFieldProc1attachMask  = 0x80
)

// GetProc1attach Attach processor 1 debug port to syscfg controls, and disconnect it from external SWD pads.
func (r *RegisterDbgforceType) GetProc1attach() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbgforceFieldProc1attachMask) != 0
}

// SetProc1attach Attach processor 1 debug port to syscfg controls, and disconnect it from external SWD pads.
func (r *RegisterDbgforceType) SetProc1attach(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDbgforceFieldProc1attachMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDbgforceFieldProc1attachMask)
	}
}

// RegisterMempowerdownType Control power downs to memories. Set high to power down memories. Use with extreme caution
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
	RegisterMempowerdownFieldUsbShift = 6
	RegisterMempowerdownFieldUsbMask  = 0x40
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
	RegisterMempowerdownFieldRomShift = 7
	RegisterMempowerdownFieldRomMask  = 0x80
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
