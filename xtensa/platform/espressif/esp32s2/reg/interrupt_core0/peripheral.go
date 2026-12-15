//go:build xtensa && lx7 && esp32s2

package interrupt_core0

import (
	"unsafe"
	"volatile"
)

var (
	InterruptCore0 = (*_interruptCore0)(unsafe.Pointer(uintptr(0x3f4c2000)))
)

type _interruptCore0 struct {
	Promacintrmap             RegisterPromacintrmapType
	Promacnmimap              RegisterPromacnmimapType
	Propwrintrmap             RegisterPropwrintrmapType
	Probbintmap               RegisterProbbintmapType
	Probtmacintmap            RegisterProbtmacintmapType
	Probtbbintmap             RegisterProbtbbintmapType
	Probtbbnmimap             RegisterProbtbbnmimapType
	Prorwbtirqmap             RegisterProrwbtirqmapType
	Prorwbleirqmap            RegisterProrwbleirqmapType
	Prorwbtnmimap             RegisterProrwbtnmimapType
	Prorwblenmimap            RegisterProrwblenmimapType
	Proslc0intrmap            RegisterProslc0intrmapType
	Proslc1intrmap            RegisterProslc1intrmapType
	Prouhci0intrmap           RegisterProuhci0intrmapType
	Prouhci1intrmap           RegisterProuhci1intrmapType
	Protgt0levelintmap        RegisterProtgt0levelintmapType
	Protgt1levelintmap        RegisterProtgt1levelintmapType
	Protgwdtlevelintmap       RegisterProtgwdtlevelintmapType
	Protglactlevelintmap      RegisterProtglactlevelintmapType
	Protg1t0levelintmap       RegisterProtg1t0levelintmapType
	Protg1t1levelintmap       RegisterProtg1t1levelintmapType
	Protg1wdtlevelintmap      RegisterProtg1wdtlevelintmapType
	Protg1lactlevelintmap     RegisterProtg1lactlevelintmapType
	Progpiointerruptpromap    RegisterProgpiointerruptpromapType
	Progpiointerruptpronmimap RegisterProgpiointerruptpronmimapType
	Progpiointerruptappmap    RegisterProgpiointerruptappmapType
	Progpiointerruptappnmimap RegisterProgpiointerruptappnmimapType
	Prodedicatedgpioinintrmap RegisterProdedicatedgpioinintrmapType
	Procpuintrfromcpu0map     RegisterProcpuintrfromcpu0mapType
	Procpuintrfromcpu1map     RegisterProcpuintrfromcpu1mapType
	Procpuintrfromcpu2map     RegisterProcpuintrfromcpu2mapType
	Procpuintrfromcpu3map     RegisterProcpuintrfromcpu3mapType
	Prospiintr1map            RegisterProspiintr1mapType
	Prospiintr2map            RegisterProspiintr2mapType
	Prospiintr3map            RegisterProspiintr3mapType
	Proi2s0intmap             RegisterProi2s0intmapType
	Proi2s1intmap             RegisterProi2s1intmapType
	Prouartintrmap            RegisterProuartintrmapType
	Prouart1intrmap           RegisterProuart1intrmapType
	Prouart2intrmap           RegisterProuart2intrmapType
	Prosdiohostinterruptmap   RegisterProsdiohostinterruptmapType
	Propwm0intrmap            RegisterPropwm0intrmapType
	Propwm1intrmap            RegisterPropwm1intrmapType
	Propwm2intrmap            RegisterPropwm2intrmapType
	Propwm3intrmap            RegisterPropwm3intrmapType
	Proledcintmap             RegisterProledcintmapType
	Proefuseintmap            RegisterProefuseintmapType
	Procanintmap              RegisterProcanintmapType
	Prousbintrmap             RegisterProusbintrmapType
	Prortccoreintrmap         RegisterPrortccoreintrmapType
	Prormtintrmap             RegisterPrormtintrmapType
	Propcntintrmap            RegisterPropcntintrmapType
	Proi2cext0intrmap         RegisterProi2cext0intrmapType
	Proi2cext1intrmap         RegisterProi2cext1intrmapType
	Prorsaintrmap             RegisterProrsaintrmapType
	Proshaintrmap             RegisterProshaintrmapType
	Proaesintrmap             RegisterProaesintrmapType
	Prospi2dmaintmap          RegisterProspi2dmaintmapType
	Prospi3dmaintmap          RegisterProspi3dmaintmapType
	Prowdgintmap              RegisterProwdgintmapType
	Protimerint1map           RegisterProtimerint1mapType
	Protimerint2map           RegisterProtimerint2mapType
	Protgt0edgeintmap         RegisterProtgt0edgeintmapType
	Protgt1edgeintmap         RegisterProtgt1edgeintmapType
	Protgwdtedgeintmap        RegisterProtgwdtedgeintmapType
	Protglactedgeintmap       RegisterProtglactedgeintmapType
	Protg1t0edgeintmap        RegisterProtg1t0edgeintmapType
	Protg1t1edgeintmap        RegisterProtg1t1edgeintmapType
	Protg1wdtedgeintmap       RegisterProtg1wdtedgeintmapType
	Protg1lactedgeintmap      RegisterProtg1lactedgeintmapType
	Procacheiaintmap          RegisterProcacheiaintmapType
	Prosystimertarget0intmap  RegisterProsystimertarget0intmapType
	Prosystimertarget1intmap  RegisterProsystimertarget1intmapType
	Prosystimertarget2intmap  RegisterProsystimertarget2intmapType
	Proassistdebugintrmap     RegisterProassistdebugintrmapType
	Propmsproiram0ilgintrmap  RegisterPropmsproiram0ilgintrmapType
	Propmsprodram0ilgintrmap  RegisterPropmsprodram0ilgintrmapType
	Propmsprodportilgintrmap  RegisterPropmsprodportilgintrmapType
	Propmsproahbilgintrmap    RegisterPropmsproahbilgintrmapType
	Propmsprocacheilgintrmap  RegisterPropmsprocacheilgintrmapType
	Propmsdmaapbiilgintrmap   RegisterPropmsdmaapbiilgintrmapType
	Propmsdmarxiilgintrmap    RegisterPropmsdmarxiilgintrmapType
	Propmsdmatxiilgintrmap    RegisterPropmsdmatxiilgintrmapType
	Prospimemrejectintrmap    RegisterProspimemrejectintrmapType
	Prodmacopyintrmap         RegisterProdmacopyintrmapType
	Prospi4dmaintmap          RegisterProspi4dmaintmapType
	Prospiintr4map            RegisterProspiintr4mapType
	Prodcachepreloadintmap    RegisterProdcachepreloadintmapType
	Proicachepreloadintmap    RegisterProicachepreloadintmapType
	Proapbadcintmap           RegisterProapbadcintmapType
	Procryptodmaintmap        RegisterProcryptodmaintmapType
	Procpuperierrorintmap     RegisterProcpuperierrorintmapType
	Proapbperierrorintmap     RegisterProapbperierrorintmapType
	Prodcachesyncintmap       RegisterProdcachesyncintmapType
	Proicachesyncintmap       RegisterProicachesyncintmapType
	Prointrstatus0            RegisterProintrstatus0Type
	Prointrstatus1            RegisterProintrstatus1Type
	Prointrstatus2            RegisterProintrstatus2Type
	Clockgate                 RegisterClockgateType
	_                         [3696]byte
	Regdate                   RegisterRegdateType
}

// RegisterPromacintrmapType MAC_INTR interrupt configuration register
type RegisterPromacintrmapType uint32

func (r *RegisterPromacintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPromacintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPromacintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPromacintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPromacintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPromacintrmapFieldPromacintrmapShift = 0
	RegisterPromacintrmapFieldPromacintrmapMask  = 0x1f
)

// GetPromacintrmap This register is used to map MAC_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterPromacintrmapType) GetPromacintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPromacintrmapFieldPromacintrmapMask) >> RegisterPromacintrmapFieldPromacintrmapShift)
}

// SetPromacintrmap This register is used to map MAC_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterPromacintrmapType) SetPromacintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPromacintrmapFieldPromacintrmapMask)|(uint32(value)<<RegisterPromacintrmapFieldPromacintrmapShift))
}

// RegisterPromacnmimapType MAC_NMI interrupt configuration register
type RegisterPromacnmimapType uint32

func (r *RegisterPromacnmimapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPromacnmimapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPromacnmimapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPromacnmimapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPromacnmimapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPromacnmimapFieldPromacnmimapShift = 0
	RegisterPromacnmimapFieldPromacnmimapMask  = 0x1f
)

// GetPromacnmimap This register is used to map MAC_NMI interrupt signal to one of the CPU interrupts.
func (r *RegisterPromacnmimapType) GetPromacnmimap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPromacnmimapFieldPromacnmimapMask) >> RegisterPromacnmimapFieldPromacnmimapShift)
}

// SetPromacnmimap This register is used to map MAC_NMI interrupt signal to one of the CPU interrupts.
func (r *RegisterPromacnmimapType) SetPromacnmimap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPromacnmimapFieldPromacnmimapMask)|(uint32(value)<<RegisterPromacnmimapFieldPromacnmimapShift))
}

// RegisterPropwrintrmapType PWR_INTR interrupt configuration register
type RegisterPropwrintrmapType uint32

func (r *RegisterPropwrintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPropwrintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPropwrintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPropwrintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPropwrintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPropwrintrmapFieldPropwrintrmapShift = 0
	RegisterPropwrintrmapFieldPropwrintrmapMask  = 0x1f
)

// GetPropwrintrmap This register is used to map PWR_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterPropwrintrmapType) GetPropwrintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPropwrintrmapFieldPropwrintrmapMask) >> RegisterPropwrintrmapFieldPropwrintrmapShift)
}

// SetPropwrintrmap This register is used to map PWR_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterPropwrintrmapType) SetPropwrintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPropwrintrmapFieldPropwrintrmapMask)|(uint32(value)<<RegisterPropwrintrmapFieldPropwrintrmapShift))
}

// RegisterProbbintmapType BB_INT interrupt configuration register
type RegisterProbbintmapType uint32

func (r *RegisterProbbintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProbbintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProbbintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProbbintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProbbintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProbbintmapFieldProbbintmapShift = 0
	RegisterProbbintmapFieldProbbintmapMask  = 0x1f
)

// GetProbbintmap This register is used to map BB_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProbbintmapType) GetProbbintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProbbintmapFieldProbbintmapMask) >> RegisterProbbintmapFieldProbbintmapShift)
}

// SetProbbintmap This register is used to map BB_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProbbintmapType) SetProbbintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProbbintmapFieldProbbintmapMask)|(uint32(value)<<RegisterProbbintmapFieldProbbintmapShift))
}

// RegisterProbtmacintmapType BT_MAC_INT interrupt configuration register
type RegisterProbtmacintmapType uint32

func (r *RegisterProbtmacintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProbtmacintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProbtmacintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProbtmacintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProbtmacintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProbtmacintmapFieldProbtmacintmapShift = 0
	RegisterProbtmacintmapFieldProbtmacintmapMask  = 0x1f
)

// GetProbtmacintmap This register is used to map BT_MAC_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProbtmacintmapType) GetProbtmacintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProbtmacintmapFieldProbtmacintmapMask) >> RegisterProbtmacintmapFieldProbtmacintmapShift)
}

// SetProbtmacintmap This register is used to map BT_MAC_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProbtmacintmapType) SetProbtmacintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProbtmacintmapFieldProbtmacintmapMask)|(uint32(value)<<RegisterProbtmacintmapFieldProbtmacintmapShift))
}

// RegisterProbtbbintmapType BT_BB_INT interrupt configuration register
type RegisterProbtbbintmapType uint32

func (r *RegisterProbtbbintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProbtbbintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProbtbbintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProbtbbintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProbtbbintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProbtbbintmapFieldProbtbbintmapShift = 0
	RegisterProbtbbintmapFieldProbtbbintmapMask  = 0x1f
)

// GetProbtbbintmap This register is used to map BT_BB_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProbtbbintmapType) GetProbtbbintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProbtbbintmapFieldProbtbbintmapMask) >> RegisterProbtbbintmapFieldProbtbbintmapShift)
}

// SetProbtbbintmap This register is used to map BT_BB_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProbtbbintmapType) SetProbtbbintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProbtbbintmapFieldProbtbbintmapMask)|(uint32(value)<<RegisterProbtbbintmapFieldProbtbbintmapShift))
}

// RegisterProbtbbnmimapType BT_BB_NMI interrupt configuration register
type RegisterProbtbbnmimapType uint32

func (r *RegisterProbtbbnmimapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProbtbbnmimapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProbtbbnmimapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProbtbbnmimapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProbtbbnmimapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProbtbbnmimapFieldProbtbbnmimapShift = 0
	RegisterProbtbbnmimapFieldProbtbbnmimapMask  = 0x1f
)

// GetProbtbbnmimap This register is used to map BT_BB_NMI interrupt signal to one of the CPU interrupts.
func (r *RegisterProbtbbnmimapType) GetProbtbbnmimap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProbtbbnmimapFieldProbtbbnmimapMask) >> RegisterProbtbbnmimapFieldProbtbbnmimapShift)
}

// SetProbtbbnmimap This register is used to map BT_BB_NMI interrupt signal to one of the CPU interrupts.
func (r *RegisterProbtbbnmimapType) SetProbtbbnmimap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProbtbbnmimapFieldProbtbbnmimapMask)|(uint32(value)<<RegisterProbtbbnmimapFieldProbtbbnmimapShift))
}

// RegisterProrwbtirqmapType RWBT_IRQ interrupt configuration register
type RegisterProrwbtirqmapType uint32

func (r *RegisterProrwbtirqmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProrwbtirqmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProrwbtirqmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProrwbtirqmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProrwbtirqmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProrwbtirqmapFieldProrwbtirqmapShift = 0
	RegisterProrwbtirqmapFieldProrwbtirqmapMask  = 0x1f
)

// GetProrwbtirqmap This register is used to map RWBT_IRQ interrupt signal to one of the CPU interrupts.
func (r *RegisterProrwbtirqmapType) GetProrwbtirqmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProrwbtirqmapFieldProrwbtirqmapMask) >> RegisterProrwbtirqmapFieldProrwbtirqmapShift)
}

// SetProrwbtirqmap This register is used to map RWBT_IRQ interrupt signal to one of the CPU interrupts.
func (r *RegisterProrwbtirqmapType) SetProrwbtirqmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProrwbtirqmapFieldProrwbtirqmapMask)|(uint32(value)<<RegisterProrwbtirqmapFieldProrwbtirqmapShift))
}

// RegisterProrwbleirqmapType RWBLE_IRQ interrupt configuration register
type RegisterProrwbleirqmapType uint32

func (r *RegisterProrwbleirqmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProrwbleirqmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProrwbleirqmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProrwbleirqmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProrwbleirqmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProrwbleirqmapFieldProrwbleirqmapShift = 0
	RegisterProrwbleirqmapFieldProrwbleirqmapMask  = 0x1f
)

// GetProrwbleirqmap This register is used to map RWBLE_IRQ interrupt signal to one of the CPU interrupts.
func (r *RegisterProrwbleirqmapType) GetProrwbleirqmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProrwbleirqmapFieldProrwbleirqmapMask) >> RegisterProrwbleirqmapFieldProrwbleirqmapShift)
}

// SetProrwbleirqmap This register is used to map RWBLE_IRQ interrupt signal to one of the CPU interrupts.
func (r *RegisterProrwbleirqmapType) SetProrwbleirqmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProrwbleirqmapFieldProrwbleirqmapMask)|(uint32(value)<<RegisterProrwbleirqmapFieldProrwbleirqmapShift))
}

// RegisterProrwbtnmimapType RWBT_NMI interrupt configuration register
type RegisterProrwbtnmimapType uint32

func (r *RegisterProrwbtnmimapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProrwbtnmimapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProrwbtnmimapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProrwbtnmimapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProrwbtnmimapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProrwbtnmimapFieldProrwbtnmimapShift = 0
	RegisterProrwbtnmimapFieldProrwbtnmimapMask  = 0x1f
)

// GetProrwbtnmimap This register is used to map RWBT_NMI interrupt signal to one of the CPU interrupts.
func (r *RegisterProrwbtnmimapType) GetProrwbtnmimap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProrwbtnmimapFieldProrwbtnmimapMask) >> RegisterProrwbtnmimapFieldProrwbtnmimapShift)
}

// SetProrwbtnmimap This register is used to map RWBT_NMI interrupt signal to one of the CPU interrupts.
func (r *RegisterProrwbtnmimapType) SetProrwbtnmimap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProrwbtnmimapFieldProrwbtnmimapMask)|(uint32(value)<<RegisterProrwbtnmimapFieldProrwbtnmimapShift))
}

// RegisterProrwblenmimapType RWBLE_NMI interrupt configuration register
type RegisterProrwblenmimapType uint32

func (r *RegisterProrwblenmimapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProrwblenmimapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProrwblenmimapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProrwblenmimapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProrwblenmimapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProrwblenmimapFieldProrwblenmimapShift = 0
	RegisterProrwblenmimapFieldProrwblenmimapMask  = 0x1f
)

// GetProrwblenmimap This register is used to map RWBLE_NMI interrupt signal to one of the CPU interrupts.
func (r *RegisterProrwblenmimapType) GetProrwblenmimap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProrwblenmimapFieldProrwblenmimapMask) >> RegisterProrwblenmimapFieldProrwblenmimapShift)
}

// SetProrwblenmimap This register is used to map RWBLE_NMI interrupt signal to one of the CPU interrupts.
func (r *RegisterProrwblenmimapType) SetProrwblenmimap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProrwblenmimapFieldProrwblenmimapMask)|(uint32(value)<<RegisterProrwblenmimapFieldProrwblenmimapShift))
}

// RegisterProslc0intrmapType SLC0_INTR interrupt configuration register
type RegisterProslc0intrmapType uint32

func (r *RegisterProslc0intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProslc0intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProslc0intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProslc0intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProslc0intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProslc0intrmapFieldProslc0intrmapShift = 0
	RegisterProslc0intrmapFieldProslc0intrmapMask  = 0x1f
)

// GetProslc0intrmap This register is used to map SLC0_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterProslc0intrmapType) GetProslc0intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProslc0intrmapFieldProslc0intrmapMask) >> RegisterProslc0intrmapFieldProslc0intrmapShift)
}

// SetProslc0intrmap This register is used to map SLC0_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterProslc0intrmapType) SetProslc0intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProslc0intrmapFieldProslc0intrmapMask)|(uint32(value)<<RegisterProslc0intrmapFieldProslc0intrmapShift))
}

// RegisterProslc1intrmapType SLC1_INTR interrupt configuration register
type RegisterProslc1intrmapType uint32

func (r *RegisterProslc1intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProslc1intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProslc1intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProslc1intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProslc1intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProslc1intrmapFieldProslc1intrmapShift = 0
	RegisterProslc1intrmapFieldProslc1intrmapMask  = 0x1f
)

// GetProslc1intrmap This register is used to map SLC1_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterProslc1intrmapType) GetProslc1intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProslc1intrmapFieldProslc1intrmapMask) >> RegisterProslc1intrmapFieldProslc1intrmapShift)
}

// SetProslc1intrmap This register is used to map SLC1_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterProslc1intrmapType) SetProslc1intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProslc1intrmapFieldProslc1intrmapMask)|(uint32(value)<<RegisterProslc1intrmapFieldProslc1intrmapShift))
}

// RegisterProuhci0intrmapType UHCI0_INTR interrupt configuration register
type RegisterProuhci0intrmapType uint32

func (r *RegisterProuhci0intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProuhci0intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProuhci0intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProuhci0intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProuhci0intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProuhci0intrmapFieldProuhci0intrmapShift = 0
	RegisterProuhci0intrmapFieldProuhci0intrmapMask  = 0x1f
)

// GetProuhci0intrmap This register is used to map UHCI0_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterProuhci0intrmapType) GetProuhci0intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProuhci0intrmapFieldProuhci0intrmapMask) >> RegisterProuhci0intrmapFieldProuhci0intrmapShift)
}

// SetProuhci0intrmap This register is used to map UHCI0_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterProuhci0intrmapType) SetProuhci0intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProuhci0intrmapFieldProuhci0intrmapMask)|(uint32(value)<<RegisterProuhci0intrmapFieldProuhci0intrmapShift))
}

// RegisterProuhci1intrmapType UHCI1_INTR interrupt configuration register
type RegisterProuhci1intrmapType uint32

func (r *RegisterProuhci1intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProuhci1intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProuhci1intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProuhci1intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProuhci1intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProuhci1intrmapFieldProuhci1intrmapShift = 0
	RegisterProuhci1intrmapFieldProuhci1intrmapMask  = 0x1f
)

// GetProuhci1intrmap This register is used to map UHCI1_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterProuhci1intrmapType) GetProuhci1intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProuhci1intrmapFieldProuhci1intrmapMask) >> RegisterProuhci1intrmapFieldProuhci1intrmapShift)
}

// SetProuhci1intrmap This register is used to map UHCI1_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterProuhci1intrmapType) SetProuhci1intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProuhci1intrmapFieldProuhci1intrmapMask)|(uint32(value)<<RegisterProuhci1intrmapFieldProuhci1intrmapShift))
}

// RegisterProtgt0levelintmapType TG_T0_LEVEL_INT interrupt configuration register
type RegisterProtgt0levelintmapType uint32

func (r *RegisterProtgt0levelintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtgt0levelintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtgt0levelintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtgt0levelintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtgt0levelintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtgt0levelintmapFieldProtgt0levelintmapShift = 0
	RegisterProtgt0levelintmapFieldProtgt0levelintmapMask  = 0x1f
)

// GetProtgt0levelintmap This register is used to map TG_T0_LEVEL_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProtgt0levelintmapType) GetProtgt0levelintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtgt0levelintmapFieldProtgt0levelintmapMask) >> RegisterProtgt0levelintmapFieldProtgt0levelintmapShift)
}

// SetProtgt0levelintmap This register is used to map TG_T0_LEVEL_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProtgt0levelintmapType) SetProtgt0levelintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtgt0levelintmapFieldProtgt0levelintmapMask)|(uint32(value)<<RegisterProtgt0levelintmapFieldProtgt0levelintmapShift))
}

// RegisterProtgt1levelintmapType TG_T1_LEVEL_INT interrupt configuration register
type RegisterProtgt1levelintmapType uint32

func (r *RegisterProtgt1levelintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtgt1levelintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtgt1levelintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtgt1levelintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtgt1levelintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtgt1levelintmapFieldProtgt1levelintmapShift = 0
	RegisterProtgt1levelintmapFieldProtgt1levelintmapMask  = 0x1f
)

// GetProtgt1levelintmap This register is used to map TG_T1_LEVEL_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProtgt1levelintmapType) GetProtgt1levelintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtgt1levelintmapFieldProtgt1levelintmapMask) >> RegisterProtgt1levelintmapFieldProtgt1levelintmapShift)
}

// SetProtgt1levelintmap This register is used to map TG_T1_LEVEL_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProtgt1levelintmapType) SetProtgt1levelintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtgt1levelintmapFieldProtgt1levelintmapMask)|(uint32(value)<<RegisterProtgt1levelintmapFieldProtgt1levelintmapShift))
}

// RegisterProtgwdtlevelintmapType TG_WDT_LEVEL_INT interrupt configuration register
type RegisterProtgwdtlevelintmapType uint32

func (r *RegisterProtgwdtlevelintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtgwdtlevelintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtgwdtlevelintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtgwdtlevelintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtgwdtlevelintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtgwdtlevelintmapFieldProtgwdtlevelintmapShift = 0
	RegisterProtgwdtlevelintmapFieldProtgwdtlevelintmapMask  = 0x1f
)

// GetProtgwdtlevelintmap This register is used to map TG_WDT_LEVEL_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProtgwdtlevelintmapType) GetProtgwdtlevelintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtgwdtlevelintmapFieldProtgwdtlevelintmapMask) >> RegisterProtgwdtlevelintmapFieldProtgwdtlevelintmapShift)
}

// SetProtgwdtlevelintmap This register is used to map TG_WDT_LEVEL_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProtgwdtlevelintmapType) SetProtgwdtlevelintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtgwdtlevelintmapFieldProtgwdtlevelintmapMask)|(uint32(value)<<RegisterProtgwdtlevelintmapFieldProtgwdtlevelintmapShift))
}

// RegisterProtglactlevelintmapType TG_LACT_LEVEL_INT interrupt configuration register
type RegisterProtglactlevelintmapType uint32

func (r *RegisterProtglactlevelintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtglactlevelintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtglactlevelintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtglactlevelintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtglactlevelintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtglactlevelintmapFieldProtglactlevelintmapShift = 0
	RegisterProtglactlevelintmapFieldProtglactlevelintmapMask  = 0x1f
)

// GetProtglactlevelintmap This register is used to map TG_LACT_LEVEL_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProtglactlevelintmapType) GetProtglactlevelintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtglactlevelintmapFieldProtglactlevelintmapMask) >> RegisterProtglactlevelintmapFieldProtglactlevelintmapShift)
}

// SetProtglactlevelintmap This register is used to map TG_LACT_LEVEL_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProtglactlevelintmapType) SetProtglactlevelintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtglactlevelintmapFieldProtglactlevelintmapMask)|(uint32(value)<<RegisterProtglactlevelintmapFieldProtglactlevelintmapShift))
}

// RegisterProtg1t0levelintmapType TG1_T0_LEVEL_INT interrupt configuration register
type RegisterProtg1t0levelintmapType uint32

func (r *RegisterProtg1t0levelintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtg1t0levelintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtg1t0levelintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtg1t0levelintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtg1t0levelintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtg1t0levelintmapFieldProtg1t0levelintmapShift = 0
	RegisterProtg1t0levelintmapFieldProtg1t0levelintmapMask  = 0x1f
)

// GetProtg1t0levelintmap This register is used to map TG1_T0_LEVEL_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProtg1t0levelintmapType) GetProtg1t0levelintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtg1t0levelintmapFieldProtg1t0levelintmapMask) >> RegisterProtg1t0levelintmapFieldProtg1t0levelintmapShift)
}

// SetProtg1t0levelintmap This register is used to map TG1_T0_LEVEL_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProtg1t0levelintmapType) SetProtg1t0levelintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtg1t0levelintmapFieldProtg1t0levelintmapMask)|(uint32(value)<<RegisterProtg1t0levelintmapFieldProtg1t0levelintmapShift))
}

// RegisterProtg1t1levelintmapType TG1_T1_LEVEL_INT interrupt configuration register
type RegisterProtg1t1levelintmapType uint32

func (r *RegisterProtg1t1levelintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtg1t1levelintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtg1t1levelintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtg1t1levelintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtg1t1levelintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtg1t1levelintmapFieldProtg1t1levelintmapShift = 0
	RegisterProtg1t1levelintmapFieldProtg1t1levelintmapMask  = 0x1f
)

// GetProtg1t1levelintmap This register is used to map TG1_T1_LEVEL_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProtg1t1levelintmapType) GetProtg1t1levelintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtg1t1levelintmapFieldProtg1t1levelintmapMask) >> RegisterProtg1t1levelintmapFieldProtg1t1levelintmapShift)
}

// SetProtg1t1levelintmap This register is used to map TG1_T1_LEVEL_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProtg1t1levelintmapType) SetProtg1t1levelintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtg1t1levelintmapFieldProtg1t1levelintmapMask)|(uint32(value)<<RegisterProtg1t1levelintmapFieldProtg1t1levelintmapShift))
}

// RegisterProtg1wdtlevelintmapType TG1_WDT_LEVEL_INT interrupt configuration register
type RegisterProtg1wdtlevelintmapType uint32

func (r *RegisterProtg1wdtlevelintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtg1wdtlevelintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtg1wdtlevelintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtg1wdtlevelintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtg1wdtlevelintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtg1wdtlevelintmapFieldProtg1wdtlevelintmapShift = 0
	RegisterProtg1wdtlevelintmapFieldProtg1wdtlevelintmapMask  = 0x1f
)

// GetProtg1wdtlevelintmap This register is used to map TG1_WDT_LEVEL_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProtg1wdtlevelintmapType) GetProtg1wdtlevelintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtg1wdtlevelintmapFieldProtg1wdtlevelintmapMask) >> RegisterProtg1wdtlevelintmapFieldProtg1wdtlevelintmapShift)
}

// SetProtg1wdtlevelintmap This register is used to map TG1_WDT_LEVEL_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProtg1wdtlevelintmapType) SetProtg1wdtlevelintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtg1wdtlevelintmapFieldProtg1wdtlevelintmapMask)|(uint32(value)<<RegisterProtg1wdtlevelintmapFieldProtg1wdtlevelintmapShift))
}

// RegisterProtg1lactlevelintmapType TG1_LACT_LEVEL_INT interrupt configuration register
type RegisterProtg1lactlevelintmapType uint32

func (r *RegisterProtg1lactlevelintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtg1lactlevelintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtg1lactlevelintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtg1lactlevelintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtg1lactlevelintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtg1lactlevelintmapFieldProtg1lactlevelintmapShift = 0
	RegisterProtg1lactlevelintmapFieldProtg1lactlevelintmapMask  = 0x1f
)

// GetProtg1lactlevelintmap This register is used to map TG1_LACT_LEVEL_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProtg1lactlevelintmapType) GetProtg1lactlevelintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtg1lactlevelintmapFieldProtg1lactlevelintmapMask) >> RegisterProtg1lactlevelintmapFieldProtg1lactlevelintmapShift)
}

// SetProtg1lactlevelintmap This register is used to map TG1_LACT_LEVEL_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProtg1lactlevelintmapType) SetProtg1lactlevelintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtg1lactlevelintmapFieldProtg1lactlevelintmapMask)|(uint32(value)<<RegisterProtg1lactlevelintmapFieldProtg1lactlevelintmapShift))
}

// RegisterProgpiointerruptpromapType GPIO_INTERRUPT_PRO interrupt configuration register
type RegisterProgpiointerruptpromapType uint32

func (r *RegisterProgpiointerruptpromapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProgpiointerruptpromapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProgpiointerruptpromapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProgpiointerruptpromapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProgpiointerruptpromapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProgpiointerruptpromapFieldProgpiointerruptpromapShift = 0
	RegisterProgpiointerruptpromapFieldProgpiointerruptpromapMask  = 0x1f
)

// GetProgpiointerruptpromap This register is used to map GPIO_INTERRUPT_PRO interrupt signal to one of the CPU interrupts.
func (r *RegisterProgpiointerruptpromapType) GetProgpiointerruptpromap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProgpiointerruptpromapFieldProgpiointerruptpromapMask) >> RegisterProgpiointerruptpromapFieldProgpiointerruptpromapShift)
}

// SetProgpiointerruptpromap This register is used to map GPIO_INTERRUPT_PRO interrupt signal to one of the CPU interrupts.
func (r *RegisterProgpiointerruptpromapType) SetProgpiointerruptpromap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProgpiointerruptpromapFieldProgpiointerruptpromapMask)|(uint32(value)<<RegisterProgpiointerruptpromapFieldProgpiointerruptpromapShift))
}

// RegisterProgpiointerruptpronmimapType GPIO_INTERRUPT_PRO_NMI interrupt configuration register
type RegisterProgpiointerruptpronmimapType uint32

func (r *RegisterProgpiointerruptpronmimapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProgpiointerruptpronmimapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProgpiointerruptpronmimapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProgpiointerruptpronmimapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProgpiointerruptpronmimapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProgpiointerruptpronmimapFieldProgpiointerruptpronmimapShift = 0
	RegisterProgpiointerruptpronmimapFieldProgpiointerruptpronmimapMask  = 0x1f
)

// GetProgpiointerruptpronmimap This register is used to map GPIO_INTERRUPT_PRO_NMI interrupt signal to one of the CPU interrupts.
func (r *RegisterProgpiointerruptpronmimapType) GetProgpiointerruptpronmimap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProgpiointerruptpronmimapFieldProgpiointerruptpronmimapMask) >> RegisterProgpiointerruptpronmimapFieldProgpiointerruptpronmimapShift)
}

// SetProgpiointerruptpronmimap This register is used to map GPIO_INTERRUPT_PRO_NMI interrupt signal to one of the CPU interrupts.
func (r *RegisterProgpiointerruptpronmimapType) SetProgpiointerruptpronmimap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProgpiointerruptpronmimapFieldProgpiointerruptpronmimapMask)|(uint32(value)<<RegisterProgpiointerruptpronmimapFieldProgpiointerruptpronmimapShift))
}

// RegisterProgpiointerruptappmapType GPIO_INTERRUPT_APP interrupt configuration register
type RegisterProgpiointerruptappmapType uint32

func (r *RegisterProgpiointerruptappmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProgpiointerruptappmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProgpiointerruptappmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProgpiointerruptappmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProgpiointerruptappmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProgpiointerruptappmapFieldProgpiointerruptappmapShift = 0
	RegisterProgpiointerruptappmapFieldProgpiointerruptappmapMask  = 0x1f
)

// GetProgpiointerruptappmap This register is used to map GPIO_INTERRUPT_APP interrupt signal to one of the CPU interrupts.
func (r *RegisterProgpiointerruptappmapType) GetProgpiointerruptappmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProgpiointerruptappmapFieldProgpiointerruptappmapMask) >> RegisterProgpiointerruptappmapFieldProgpiointerruptappmapShift)
}

// SetProgpiointerruptappmap This register is used to map GPIO_INTERRUPT_APP interrupt signal to one of the CPU interrupts.
func (r *RegisterProgpiointerruptappmapType) SetProgpiointerruptappmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProgpiointerruptappmapFieldProgpiointerruptappmapMask)|(uint32(value)<<RegisterProgpiointerruptappmapFieldProgpiointerruptappmapShift))
}

// RegisterProgpiointerruptappnmimapType GPIO_INTERRUPT_APP_NMI interrupt configuration register
type RegisterProgpiointerruptappnmimapType uint32

func (r *RegisterProgpiointerruptappnmimapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProgpiointerruptappnmimapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProgpiointerruptappnmimapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProgpiointerruptappnmimapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProgpiointerruptappnmimapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProgpiointerruptappnmimapFieldProgpiointerruptappnmimapShift = 0
	RegisterProgpiointerruptappnmimapFieldProgpiointerruptappnmimapMask  = 0x1f
)

// GetProgpiointerruptappnmimap This register is used to map GPIO_INTERRUPT_APP_NMI interrupt signal to one of the CPU interrupts.
func (r *RegisterProgpiointerruptappnmimapType) GetProgpiointerruptappnmimap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProgpiointerruptappnmimapFieldProgpiointerruptappnmimapMask) >> RegisterProgpiointerruptappnmimapFieldProgpiointerruptappnmimapShift)
}

// SetProgpiointerruptappnmimap This register is used to map GPIO_INTERRUPT_APP_NMI interrupt signal to one of the CPU interrupts.
func (r *RegisterProgpiointerruptappnmimapType) SetProgpiointerruptappnmimap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProgpiointerruptappnmimapFieldProgpiointerruptappnmimapMask)|(uint32(value)<<RegisterProgpiointerruptappnmimapFieldProgpiointerruptappnmimapShift))
}

// RegisterProdedicatedgpioinintrmapType DEDICATED_GPIO_IN_INTR interrupt configuration register
type RegisterProdedicatedgpioinintrmapType uint32

func (r *RegisterProdedicatedgpioinintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdedicatedgpioinintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdedicatedgpioinintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdedicatedgpioinintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdedicatedgpioinintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdedicatedgpioinintrmapFieldProdedicatedgpioinintrmapShift = 0
	RegisterProdedicatedgpioinintrmapFieldProdedicatedgpioinintrmapMask  = 0x1f
)

// GetProdedicatedgpioinintrmap This register is used to map DEDICATED_GPIO_IN_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterProdedicatedgpioinintrmapType) GetProdedicatedgpioinintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProdedicatedgpioinintrmapFieldProdedicatedgpioinintrmapMask) >> RegisterProdedicatedgpioinintrmapFieldProdedicatedgpioinintrmapShift)
}

// SetProdedicatedgpioinintrmap This register is used to map DEDICATED_GPIO_IN_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterProdedicatedgpioinintrmapType) SetProdedicatedgpioinintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProdedicatedgpioinintrmapFieldProdedicatedgpioinintrmapMask)|(uint32(value)<<RegisterProdedicatedgpioinintrmapFieldProdedicatedgpioinintrmapShift))
}

// RegisterProcpuintrfromcpu0mapType CPU_INTR_FROM_CPU_0 interrupt configuration register
type RegisterProcpuintrfromcpu0mapType uint32

func (r *RegisterProcpuintrfromcpu0mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcpuintrfromcpu0mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcpuintrfromcpu0mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcpuintrfromcpu0mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcpuintrfromcpu0mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcpuintrfromcpu0mapFieldProcpuintrfromcpu0mapShift = 0
	RegisterProcpuintrfromcpu0mapFieldProcpuintrfromcpu0mapMask  = 0x1f
)

// GetProcpuintrfromcpu0map This register is used to map CPU_INTR_FROM_CPU_0 interrupt signal to one of the CPU interrupts.
func (r *RegisterProcpuintrfromcpu0mapType) GetProcpuintrfromcpu0map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcpuintrfromcpu0mapFieldProcpuintrfromcpu0mapMask) >> RegisterProcpuintrfromcpu0mapFieldProcpuintrfromcpu0mapShift)
}

// SetProcpuintrfromcpu0map This register is used to map CPU_INTR_FROM_CPU_0 interrupt signal to one of the CPU interrupts.
func (r *RegisterProcpuintrfromcpu0mapType) SetProcpuintrfromcpu0map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcpuintrfromcpu0mapFieldProcpuintrfromcpu0mapMask)|(uint32(value)<<RegisterProcpuintrfromcpu0mapFieldProcpuintrfromcpu0mapShift))
}

// RegisterProcpuintrfromcpu1mapType CPU_INTR_FROM_CPU_1 interrupt configuration register
type RegisterProcpuintrfromcpu1mapType uint32

func (r *RegisterProcpuintrfromcpu1mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcpuintrfromcpu1mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcpuintrfromcpu1mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcpuintrfromcpu1mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcpuintrfromcpu1mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcpuintrfromcpu1mapFieldProcpuintrfromcpu1mapShift = 0
	RegisterProcpuintrfromcpu1mapFieldProcpuintrfromcpu1mapMask  = 0x1f
)

// GetProcpuintrfromcpu1map This register is used to map CPU_INTR_FROM_CPU_1 interrupt signal to one of the CPU interrupts.
func (r *RegisterProcpuintrfromcpu1mapType) GetProcpuintrfromcpu1map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcpuintrfromcpu1mapFieldProcpuintrfromcpu1mapMask) >> RegisterProcpuintrfromcpu1mapFieldProcpuintrfromcpu1mapShift)
}

// SetProcpuintrfromcpu1map This register is used to map CPU_INTR_FROM_CPU_1 interrupt signal to one of the CPU interrupts.
func (r *RegisterProcpuintrfromcpu1mapType) SetProcpuintrfromcpu1map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcpuintrfromcpu1mapFieldProcpuintrfromcpu1mapMask)|(uint32(value)<<RegisterProcpuintrfromcpu1mapFieldProcpuintrfromcpu1mapShift))
}

// RegisterProcpuintrfromcpu2mapType CPU_INTR_FROM_CPU_2 interrupt configuration register
type RegisterProcpuintrfromcpu2mapType uint32

func (r *RegisterProcpuintrfromcpu2mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcpuintrfromcpu2mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcpuintrfromcpu2mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcpuintrfromcpu2mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcpuintrfromcpu2mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcpuintrfromcpu2mapFieldProcpuintrfromcpu2mapShift = 0
	RegisterProcpuintrfromcpu2mapFieldProcpuintrfromcpu2mapMask  = 0x1f
)

// GetProcpuintrfromcpu2map This register is used to map CPU_INTR_FROM_CPU_2 interrupt signal to one of the CPU interrupts.
func (r *RegisterProcpuintrfromcpu2mapType) GetProcpuintrfromcpu2map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcpuintrfromcpu2mapFieldProcpuintrfromcpu2mapMask) >> RegisterProcpuintrfromcpu2mapFieldProcpuintrfromcpu2mapShift)
}

// SetProcpuintrfromcpu2map This register is used to map CPU_INTR_FROM_CPU_2 interrupt signal to one of the CPU interrupts.
func (r *RegisterProcpuintrfromcpu2mapType) SetProcpuintrfromcpu2map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcpuintrfromcpu2mapFieldProcpuintrfromcpu2mapMask)|(uint32(value)<<RegisterProcpuintrfromcpu2mapFieldProcpuintrfromcpu2mapShift))
}

// RegisterProcpuintrfromcpu3mapType CPU_INTR_FROM_CPU_3 interrupt configuration register
type RegisterProcpuintrfromcpu3mapType uint32

func (r *RegisterProcpuintrfromcpu3mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcpuintrfromcpu3mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcpuintrfromcpu3mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcpuintrfromcpu3mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcpuintrfromcpu3mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcpuintrfromcpu3mapFieldProcpuintrfromcpu3mapShift = 0
	RegisterProcpuintrfromcpu3mapFieldProcpuintrfromcpu3mapMask  = 0x1f
)

// GetProcpuintrfromcpu3map This register is used to map CPU_INTR_FROM_CPU_3 interrupt signal to one of the CPU interrupts.
func (r *RegisterProcpuintrfromcpu3mapType) GetProcpuintrfromcpu3map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcpuintrfromcpu3mapFieldProcpuintrfromcpu3mapMask) >> RegisterProcpuintrfromcpu3mapFieldProcpuintrfromcpu3mapShift)
}

// SetProcpuintrfromcpu3map This register is used to map CPU_INTR_FROM_CPU_3 interrupt signal to one of the CPU interrupts.
func (r *RegisterProcpuintrfromcpu3mapType) SetProcpuintrfromcpu3map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcpuintrfromcpu3mapFieldProcpuintrfromcpu3mapMask)|(uint32(value)<<RegisterProcpuintrfromcpu3mapFieldProcpuintrfromcpu3mapShift))
}

// RegisterProspiintr1mapType SPI_INTR_1 interrupt configuration register
type RegisterProspiintr1mapType uint32

func (r *RegisterProspiintr1mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProspiintr1mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProspiintr1mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProspiintr1mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProspiintr1mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProspiintr1mapFieldProspiintr1mapShift = 0
	RegisterProspiintr1mapFieldProspiintr1mapMask  = 0x1f
)

// GetProspiintr1map This register is used to map SPI_INTR_1 interrupt signal to one of the CPU interrupts.
func (r *RegisterProspiintr1mapType) GetProspiintr1map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProspiintr1mapFieldProspiintr1mapMask) >> RegisterProspiintr1mapFieldProspiintr1mapShift)
}

// SetProspiintr1map This register is used to map SPI_INTR_1 interrupt signal to one of the CPU interrupts.
func (r *RegisterProspiintr1mapType) SetProspiintr1map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProspiintr1mapFieldProspiintr1mapMask)|(uint32(value)<<RegisterProspiintr1mapFieldProspiintr1mapShift))
}

// RegisterProspiintr2mapType SPI_INTR_2 interrupt configuration register
type RegisterProspiintr2mapType uint32

func (r *RegisterProspiintr2mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProspiintr2mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProspiintr2mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProspiintr2mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProspiintr2mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProspiintr2mapFieldProspiintr2mapShift = 0
	RegisterProspiintr2mapFieldProspiintr2mapMask  = 0x1f
)

// GetProspiintr2map This register is used to map SPI_INTR_2 interrupt signal to one of the CPU interrupts.
func (r *RegisterProspiintr2mapType) GetProspiintr2map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProspiintr2mapFieldProspiintr2mapMask) >> RegisterProspiintr2mapFieldProspiintr2mapShift)
}

// SetProspiintr2map This register is used to map SPI_INTR_2 interrupt signal to one of the CPU interrupts.
func (r *RegisterProspiintr2mapType) SetProspiintr2map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProspiintr2mapFieldProspiintr2mapMask)|(uint32(value)<<RegisterProspiintr2mapFieldProspiintr2mapShift))
}

// RegisterProspiintr3mapType SPI_INTR_3 interrupt configuration register
type RegisterProspiintr3mapType uint32

func (r *RegisterProspiintr3mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProspiintr3mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProspiintr3mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProspiintr3mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProspiintr3mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProspiintr3mapFieldProspiintr3mapShift = 0
	RegisterProspiintr3mapFieldProspiintr3mapMask  = 0x1f
)

// GetProspiintr3map This register is used to map SPI_INTR_3 interrupt signal to one of the CPU interrupts.
func (r *RegisterProspiintr3mapType) GetProspiintr3map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProspiintr3mapFieldProspiintr3mapMask) >> RegisterProspiintr3mapFieldProspiintr3mapShift)
}

// SetProspiintr3map This register is used to map SPI_INTR_3 interrupt signal to one of the CPU interrupts.
func (r *RegisterProspiintr3mapType) SetProspiintr3map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProspiintr3mapFieldProspiintr3mapMask)|(uint32(value)<<RegisterProspiintr3mapFieldProspiintr3mapShift))
}

// RegisterProi2s0intmapType I2S0_INT interrupt configuration register
type RegisterProi2s0intmapType uint32

func (r *RegisterProi2s0intmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProi2s0intmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProi2s0intmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProi2s0intmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProi2s0intmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProi2s0intmapFieldProi2s0intmapShift = 0
	RegisterProi2s0intmapFieldProi2s0intmapMask  = 0x1f
)

// GetProi2s0intmap This register is used to map I2S0_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProi2s0intmapType) GetProi2s0intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProi2s0intmapFieldProi2s0intmapMask) >> RegisterProi2s0intmapFieldProi2s0intmapShift)
}

// SetProi2s0intmap This register is used to map I2S0_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProi2s0intmapType) SetProi2s0intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProi2s0intmapFieldProi2s0intmapMask)|(uint32(value)<<RegisterProi2s0intmapFieldProi2s0intmapShift))
}

// RegisterProi2s1intmapType I2S1_INT interrupt configuration register
type RegisterProi2s1intmapType uint32

func (r *RegisterProi2s1intmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProi2s1intmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProi2s1intmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProi2s1intmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProi2s1intmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProi2s1intmapFieldProi2s1intmapShift = 0
	RegisterProi2s1intmapFieldProi2s1intmapMask  = 0x1f
)

// GetProi2s1intmap This register is used to map I2S1_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProi2s1intmapType) GetProi2s1intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProi2s1intmapFieldProi2s1intmapMask) >> RegisterProi2s1intmapFieldProi2s1intmapShift)
}

// SetProi2s1intmap This register is used to map I2S1_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProi2s1intmapType) SetProi2s1intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProi2s1intmapFieldProi2s1intmapMask)|(uint32(value)<<RegisterProi2s1intmapFieldProi2s1intmapShift))
}

// RegisterProuartintrmapType UART_INT interrupt configuration register
type RegisterProuartintrmapType uint32

func (r *RegisterProuartintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProuartintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProuartintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProuartintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProuartintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProuartintrmapFieldProuartintrmapShift = 0
	RegisterProuartintrmapFieldProuartintrmapMask  = 0x1f
)

// GetProuartintrmap This register is used to map UART_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProuartintrmapType) GetProuartintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProuartintrmapFieldProuartintrmapMask) >> RegisterProuartintrmapFieldProuartintrmapShift)
}

// SetProuartintrmap This register is used to map UART_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProuartintrmapType) SetProuartintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProuartintrmapFieldProuartintrmapMask)|(uint32(value)<<RegisterProuartintrmapFieldProuartintrmapShift))
}

// RegisterProuart1intrmapType UART1_INT interrupt configuration register
type RegisterProuart1intrmapType uint32

func (r *RegisterProuart1intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProuart1intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProuart1intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProuart1intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProuart1intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProuart1intrmapFieldProuart1intrmapShift = 0
	RegisterProuart1intrmapFieldProuart1intrmapMask  = 0x1f
)

// GetProuart1intrmap This register is used to map UART1_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProuart1intrmapType) GetProuart1intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProuart1intrmapFieldProuart1intrmapMask) >> RegisterProuart1intrmapFieldProuart1intrmapShift)
}

// SetProuart1intrmap This register is used to map UART1_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProuart1intrmapType) SetProuart1intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProuart1intrmapFieldProuart1intrmapMask)|(uint32(value)<<RegisterProuart1intrmapFieldProuart1intrmapShift))
}

// RegisterProuart2intrmapType UART2_INT interrupt configuration register
type RegisterProuart2intrmapType uint32

func (r *RegisterProuart2intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProuart2intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProuart2intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProuart2intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProuart2intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProuart2intrmapFieldProuart2intrmapShift = 0
	RegisterProuart2intrmapFieldProuart2intrmapMask  = 0x1f
)

// GetProuart2intrmap This register is used to map UART2_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProuart2intrmapType) GetProuart2intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProuart2intrmapFieldProuart2intrmapMask) >> RegisterProuart2intrmapFieldProuart2intrmapShift)
}

// SetProuart2intrmap This register is used to map UART2_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProuart2intrmapType) SetProuart2intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProuart2intrmapFieldProuart2intrmapMask)|(uint32(value)<<RegisterProuart2intrmapFieldProuart2intrmapShift))
}

// RegisterProsdiohostinterruptmapType SDIO_HOST_INTERRUPT configuration register
type RegisterProsdiohostinterruptmapType uint32

func (r *RegisterProsdiohostinterruptmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProsdiohostinterruptmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProsdiohostinterruptmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProsdiohostinterruptmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProsdiohostinterruptmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProsdiohostinterruptmapFieldProsdiohostinterruptmapShift = 0
	RegisterProsdiohostinterruptmapFieldProsdiohostinterruptmapMask  = 0x1f
)

// GetProsdiohostinterruptmap This register is used to map SDIO_HOST_INTERRUPT signal to one of the CPU interrupts.
func (r *RegisterProsdiohostinterruptmapType) GetProsdiohostinterruptmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProsdiohostinterruptmapFieldProsdiohostinterruptmapMask) >> RegisterProsdiohostinterruptmapFieldProsdiohostinterruptmapShift)
}

// SetProsdiohostinterruptmap This register is used to map SDIO_HOST_INTERRUPT signal to one of the CPU interrupts.
func (r *RegisterProsdiohostinterruptmapType) SetProsdiohostinterruptmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProsdiohostinterruptmapFieldProsdiohostinterruptmapMask)|(uint32(value)<<RegisterProsdiohostinterruptmapFieldProsdiohostinterruptmapShift))
}

// RegisterPropwm0intrmapType PWM0_INTR interrupt configuration register
type RegisterPropwm0intrmapType uint32

func (r *RegisterPropwm0intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPropwm0intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPropwm0intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPropwm0intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPropwm0intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPropwm0intrmapFieldPropwm0intrmapShift = 0
	RegisterPropwm0intrmapFieldPropwm0intrmapMask  = 0x1f
)

// GetPropwm0intrmap This register is used to map PWM0_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterPropwm0intrmapType) GetPropwm0intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPropwm0intrmapFieldPropwm0intrmapMask) >> RegisterPropwm0intrmapFieldPropwm0intrmapShift)
}

// SetPropwm0intrmap This register is used to map PWM0_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterPropwm0intrmapType) SetPropwm0intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPropwm0intrmapFieldPropwm0intrmapMask)|(uint32(value)<<RegisterPropwm0intrmapFieldPropwm0intrmapShift))
}

// RegisterPropwm1intrmapType PWM1_INTR interrupt configuration register
type RegisterPropwm1intrmapType uint32

func (r *RegisterPropwm1intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPropwm1intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPropwm1intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPropwm1intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPropwm1intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPropwm1intrmapFieldPropwm1intrmapShift = 0
	RegisterPropwm1intrmapFieldPropwm1intrmapMask  = 0x1f
)

// GetPropwm1intrmap This register is used to map PWM1_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterPropwm1intrmapType) GetPropwm1intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPropwm1intrmapFieldPropwm1intrmapMask) >> RegisterPropwm1intrmapFieldPropwm1intrmapShift)
}

// SetPropwm1intrmap This register is used to map PWM1_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterPropwm1intrmapType) SetPropwm1intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPropwm1intrmapFieldPropwm1intrmapMask)|(uint32(value)<<RegisterPropwm1intrmapFieldPropwm1intrmapShift))
}

// RegisterPropwm2intrmapType PWM2_INTR interrupt configuration register
type RegisterPropwm2intrmapType uint32

func (r *RegisterPropwm2intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPropwm2intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPropwm2intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPropwm2intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPropwm2intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPropwm2intrmapFieldPropwm2intrmapShift = 0
	RegisterPropwm2intrmapFieldPropwm2intrmapMask  = 0x1f
)

// GetPropwm2intrmap This register is used to map PWM2_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterPropwm2intrmapType) GetPropwm2intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPropwm2intrmapFieldPropwm2intrmapMask) >> RegisterPropwm2intrmapFieldPropwm2intrmapShift)
}

// SetPropwm2intrmap This register is used to map PWM2_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterPropwm2intrmapType) SetPropwm2intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPropwm2intrmapFieldPropwm2intrmapMask)|(uint32(value)<<RegisterPropwm2intrmapFieldPropwm2intrmapShift))
}

// RegisterPropwm3intrmapType PWM3_INTR interrupt configuration register
type RegisterPropwm3intrmapType uint32

func (r *RegisterPropwm3intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPropwm3intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPropwm3intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPropwm3intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPropwm3intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPropwm3intrmapFieldPropwm3intrmapShift = 0
	RegisterPropwm3intrmapFieldPropwm3intrmapMask  = 0x1f
)

// GetPropwm3intrmap This register is used to map PWM3_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterPropwm3intrmapType) GetPropwm3intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPropwm3intrmapFieldPropwm3intrmapMask) >> RegisterPropwm3intrmapFieldPropwm3intrmapShift)
}

// SetPropwm3intrmap This register is used to map PWM3_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterPropwm3intrmapType) SetPropwm3intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPropwm3intrmapFieldPropwm3intrmapMask)|(uint32(value)<<RegisterPropwm3intrmapFieldPropwm3intrmapShift))
}

// RegisterProledcintmapType LEDC_INTR interrupt configuration register
type RegisterProledcintmapType uint32

func (r *RegisterProledcintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProledcintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProledcintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProledcintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProledcintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProledcintmapFieldProledcintmapShift = 0
	RegisterProledcintmapFieldProledcintmapMask  = 0x1f
)

// GetProledcintmap This register is used to map LEDC_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterProledcintmapType) GetProledcintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProledcintmapFieldProledcintmapMask) >> RegisterProledcintmapFieldProledcintmapShift)
}

// SetProledcintmap This register is used to map LEDC_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterProledcintmapType) SetProledcintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProledcintmapFieldProledcintmapMask)|(uint32(value)<<RegisterProledcintmapFieldProledcintmapShift))
}

// RegisterProefuseintmapType EFUSE_INT interrupt configuration register
type RegisterProefuseintmapType uint32

func (r *RegisterProefuseintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProefuseintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProefuseintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProefuseintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProefuseintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProefuseintmapFieldProefuseintmapShift = 0
	RegisterProefuseintmapFieldProefuseintmapMask  = 0x1f
)

// GetProefuseintmap This register is used to map EFUSE_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProefuseintmapType) GetProefuseintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProefuseintmapFieldProefuseintmapMask) >> RegisterProefuseintmapFieldProefuseintmapShift)
}

// SetProefuseintmap This register is used to map EFUSE_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProefuseintmapType) SetProefuseintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProefuseintmapFieldProefuseintmapMask)|(uint32(value)<<RegisterProefuseintmapFieldProefuseintmapShift))
}

// RegisterProcanintmapType CAN_INT interrupt configuration register
type RegisterProcanintmapType uint32

func (r *RegisterProcanintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcanintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcanintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcanintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcanintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcanintmapFieldProcanintmapShift = 0
	RegisterProcanintmapFieldProcanintmapMask  = 0x1f
)

// GetProcanintmap This register is used to map CAN_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProcanintmapType) GetProcanintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcanintmapFieldProcanintmapMask) >> RegisterProcanintmapFieldProcanintmapShift)
}

// SetProcanintmap This register is used to map CAN_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProcanintmapType) SetProcanintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcanintmapFieldProcanintmapMask)|(uint32(value)<<RegisterProcanintmapFieldProcanintmapShift))
}

// RegisterProusbintrmapType USB_INT interrupt configuration register
type RegisterProusbintrmapType uint32

func (r *RegisterProusbintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProusbintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProusbintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProusbintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProusbintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProusbintrmapFieldProusbintrmapShift = 0
	RegisterProusbintrmapFieldProusbintrmapMask  = 0x1f
)

// GetProusbintrmap This register is used to map USB_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProusbintrmapType) GetProusbintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProusbintrmapFieldProusbintrmapMask) >> RegisterProusbintrmapFieldProusbintrmapShift)
}

// SetProusbintrmap This register is used to map USB_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProusbintrmapType) SetProusbintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProusbintrmapFieldProusbintrmapMask)|(uint32(value)<<RegisterProusbintrmapFieldProusbintrmapShift))
}

// RegisterPrortccoreintrmapType RTC_CORE_INTR interrupt configuration register
type RegisterPrortccoreintrmapType uint32

func (r *RegisterPrortccoreintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPrortccoreintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPrortccoreintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPrortccoreintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPrortccoreintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPrortccoreintrmapFieldPrortccoreintrmapShift = 0
	RegisterPrortccoreintrmapFieldPrortccoreintrmapMask  = 0x1f
)

// GetPrortccoreintrmap This register is used to map RTC_CORE_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterPrortccoreintrmapType) GetPrortccoreintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPrortccoreintrmapFieldPrortccoreintrmapMask) >> RegisterPrortccoreintrmapFieldPrortccoreintrmapShift)
}

// SetPrortccoreintrmap This register is used to map RTC_CORE_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterPrortccoreintrmapType) SetPrortccoreintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrortccoreintrmapFieldPrortccoreintrmapMask)|(uint32(value)<<RegisterPrortccoreintrmapFieldPrortccoreintrmapShift))
}

// RegisterPrormtintrmapType RMT_INTR interrupt configuration register
type RegisterPrormtintrmapType uint32

func (r *RegisterPrormtintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPrormtintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPrormtintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPrormtintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPrormtintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPrormtintrmapFieldPrormtintrmapShift = 0
	RegisterPrormtintrmapFieldPrormtintrmapMask  = 0x1f
)

// GetPrormtintrmap This register is used to map RMT_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterPrormtintrmapType) GetPrormtintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPrormtintrmapFieldPrormtintrmapMask) >> RegisterPrormtintrmapFieldPrormtintrmapShift)
}

// SetPrormtintrmap This register is used to map RMT_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterPrormtintrmapType) SetPrormtintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrormtintrmapFieldPrormtintrmapMask)|(uint32(value)<<RegisterPrormtintrmapFieldPrormtintrmapShift))
}

// RegisterPropcntintrmapType PCNT_INTR interrupt configuration register
type RegisterPropcntintrmapType uint32

func (r *RegisterPropcntintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPropcntintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPropcntintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPropcntintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPropcntintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPropcntintrmapFieldPropcntintrmapShift = 0
	RegisterPropcntintrmapFieldPropcntintrmapMask  = 0x1f
)

// GetPropcntintrmap This register is used to map PCNT_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterPropcntintrmapType) GetPropcntintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPropcntintrmapFieldPropcntintrmapMask) >> RegisterPropcntintrmapFieldPropcntintrmapShift)
}

// SetPropcntintrmap This register is used to map PCNT_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterPropcntintrmapType) SetPropcntintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPropcntintrmapFieldPropcntintrmapMask)|(uint32(value)<<RegisterPropcntintrmapFieldPropcntintrmapShift))
}

// RegisterProi2cext0intrmapType I2C_EXT0_INTR interrupt configuration register
type RegisterProi2cext0intrmapType uint32

func (r *RegisterProi2cext0intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProi2cext0intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProi2cext0intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProi2cext0intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProi2cext0intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProi2cext0intrmapFieldProi2cext0intrmapShift = 0
	RegisterProi2cext0intrmapFieldProi2cext0intrmapMask  = 0x1f
)

// GetProi2cext0intrmap This register is used to map I2C_EXT0_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterProi2cext0intrmapType) GetProi2cext0intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProi2cext0intrmapFieldProi2cext0intrmapMask) >> RegisterProi2cext0intrmapFieldProi2cext0intrmapShift)
}

// SetProi2cext0intrmap This register is used to map I2C_EXT0_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterProi2cext0intrmapType) SetProi2cext0intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProi2cext0intrmapFieldProi2cext0intrmapMask)|(uint32(value)<<RegisterProi2cext0intrmapFieldProi2cext0intrmapShift))
}

// RegisterProi2cext1intrmapType I2C_EXT1_INTR interrupt configuration register
type RegisterProi2cext1intrmapType uint32

func (r *RegisterProi2cext1intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProi2cext1intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProi2cext1intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProi2cext1intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProi2cext1intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProi2cext1intrmapFieldProi2cext1intrmapShift = 0
	RegisterProi2cext1intrmapFieldProi2cext1intrmapMask  = 0x1f
)

// GetProi2cext1intrmap This register is used to map I2C_EXT1_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterProi2cext1intrmapType) GetProi2cext1intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProi2cext1intrmapFieldProi2cext1intrmapMask) >> RegisterProi2cext1intrmapFieldProi2cext1intrmapShift)
}

// SetProi2cext1intrmap This register is used to map I2C_EXT1_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterProi2cext1intrmapType) SetProi2cext1intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProi2cext1intrmapFieldProi2cext1intrmapMask)|(uint32(value)<<RegisterProi2cext1intrmapFieldProi2cext1intrmapShift))
}

// RegisterProrsaintrmapType RSA_INTR interrupt configuration register
type RegisterProrsaintrmapType uint32

func (r *RegisterProrsaintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProrsaintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProrsaintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProrsaintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProrsaintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProrsaintrmapFieldProrsaintrmapShift = 0
	RegisterProrsaintrmapFieldProrsaintrmapMask  = 0x1f
)

// GetProrsaintrmap This register is used to map RSA_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterProrsaintrmapType) GetProrsaintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProrsaintrmapFieldProrsaintrmapMask) >> RegisterProrsaintrmapFieldProrsaintrmapShift)
}

// SetProrsaintrmap This register is used to map RSA_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterProrsaintrmapType) SetProrsaintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProrsaintrmapFieldProrsaintrmapMask)|(uint32(value)<<RegisterProrsaintrmapFieldProrsaintrmapShift))
}

// RegisterProshaintrmapType SHA_INTR interrupt configuration register
type RegisterProshaintrmapType uint32

func (r *RegisterProshaintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProshaintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProshaintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProshaintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProshaintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProshaintrmapFieldProshaintrmapShift = 0
	RegisterProshaintrmapFieldProshaintrmapMask  = 0x1f
)

// GetProshaintrmap This register is used to map SHA_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterProshaintrmapType) GetProshaintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProshaintrmapFieldProshaintrmapMask) >> RegisterProshaintrmapFieldProshaintrmapShift)
}

// SetProshaintrmap This register is used to map SHA_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterProshaintrmapType) SetProshaintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProshaintrmapFieldProshaintrmapMask)|(uint32(value)<<RegisterProshaintrmapFieldProshaintrmapShift))
}

// RegisterProaesintrmapType AES_INTR interrupt configuration register
type RegisterProaesintrmapType uint32

func (r *RegisterProaesintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProaesintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProaesintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProaesintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProaesintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProaesintrmapFieldProaesintrmapShift = 0
	RegisterProaesintrmapFieldProaesintrmapMask  = 0x1f
)

// GetProaesintrmap This register is used to map AES_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterProaesintrmapType) GetProaesintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProaesintrmapFieldProaesintrmapMask) >> RegisterProaesintrmapFieldProaesintrmapShift)
}

// SetProaesintrmap This register is used to map AES_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterProaesintrmapType) SetProaesintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProaesintrmapFieldProaesintrmapMask)|(uint32(value)<<RegisterProaesintrmapFieldProaesintrmapShift))
}

// RegisterProspi2dmaintmapType SPI2_DMA_INT interrupt configuration register
type RegisterProspi2dmaintmapType uint32

func (r *RegisterProspi2dmaintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProspi2dmaintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProspi2dmaintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProspi2dmaintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProspi2dmaintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProspi2dmaintmapFieldProspi2dmaintmapShift = 0
	RegisterProspi2dmaintmapFieldProspi2dmaintmapMask  = 0x1f
)

// GetProspi2dmaintmap This register is used to map AES_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterProspi2dmaintmapType) GetProspi2dmaintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProspi2dmaintmapFieldProspi2dmaintmapMask) >> RegisterProspi2dmaintmapFieldProspi2dmaintmapShift)
}

// SetProspi2dmaintmap This register is used to map AES_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterProspi2dmaintmapType) SetProspi2dmaintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProspi2dmaintmapFieldProspi2dmaintmapMask)|(uint32(value)<<RegisterProspi2dmaintmapFieldProspi2dmaintmapShift))
}

// RegisterProspi3dmaintmapType SPI3_DMA_INT interrupt configuration register
type RegisterProspi3dmaintmapType uint32

func (r *RegisterProspi3dmaintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProspi3dmaintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProspi3dmaintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProspi3dmaintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProspi3dmaintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProspi3dmaintmapFieldProspi3dmaintmapShift = 0
	RegisterProspi3dmaintmapFieldProspi3dmaintmapMask  = 0x1f
)

// GetProspi3dmaintmap This register is used to map SPI3_DMA_INT dma interrupt signal to one of the CPU interrupts.
func (r *RegisterProspi3dmaintmapType) GetProspi3dmaintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProspi3dmaintmapFieldProspi3dmaintmapMask) >> RegisterProspi3dmaintmapFieldProspi3dmaintmapShift)
}

// SetProspi3dmaintmap This register is used to map SPI3_DMA_INT dma interrupt signal to one of the CPU interrupts.
func (r *RegisterProspi3dmaintmapType) SetProspi3dmaintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProspi3dmaintmapFieldProspi3dmaintmapMask)|(uint32(value)<<RegisterProspi3dmaintmapFieldProspi3dmaintmapShift))
}

// RegisterProwdgintmapType WDG_INT interrupt configuration register
type RegisterProwdgintmapType uint32

func (r *RegisterProwdgintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProwdgintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProwdgintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProwdgintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProwdgintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProwdgintmapFieldProwdgintmapShift = 0
	RegisterProwdgintmapFieldProwdgintmapMask  = 0x1f
)

// GetProwdgintmap This register is used to map WDG_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProwdgintmapType) GetProwdgintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProwdgintmapFieldProwdgintmapMask) >> RegisterProwdgintmapFieldProwdgintmapShift)
}

// SetProwdgintmap This register is used to map WDG_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProwdgintmapType) SetProwdgintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProwdgintmapFieldProwdgintmapMask)|(uint32(value)<<RegisterProwdgintmapFieldProwdgintmapShift))
}

// RegisterProtimerint1mapType TIMER_INT1 interrupt configuration register
type RegisterProtimerint1mapType uint32

func (r *RegisterProtimerint1mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtimerint1mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtimerint1mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtimerint1mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtimerint1mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtimerint1mapFieldProtimerint1mapShift = 0
	RegisterProtimerint1mapFieldProtimerint1mapMask  = 0x1f
)

// GetProtimerint1map This register is used to map TIMER_INT1 interrupt signal to one of the CPU interrupts.
func (r *RegisterProtimerint1mapType) GetProtimerint1map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtimerint1mapFieldProtimerint1mapMask) >> RegisterProtimerint1mapFieldProtimerint1mapShift)
}

// SetProtimerint1map This register is used to map TIMER_INT1 interrupt signal to one of the CPU interrupts.
func (r *RegisterProtimerint1mapType) SetProtimerint1map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtimerint1mapFieldProtimerint1mapMask)|(uint32(value)<<RegisterProtimerint1mapFieldProtimerint1mapShift))
}

// RegisterProtimerint2mapType TIMER_INT2 interrupt configuration register
type RegisterProtimerint2mapType uint32

func (r *RegisterProtimerint2mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtimerint2mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtimerint2mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtimerint2mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtimerint2mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtimerint2mapFieldProtimerint2mapShift = 0
	RegisterProtimerint2mapFieldProtimerint2mapMask  = 0x1f
)

// GetProtimerint2map This register is used to map TIMER_INT2 interrupt signal to one of the CPU interrupts.
func (r *RegisterProtimerint2mapType) GetProtimerint2map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtimerint2mapFieldProtimerint2mapMask) >> RegisterProtimerint2mapFieldProtimerint2mapShift)
}

// SetProtimerint2map This register is used to map TIMER_INT2 interrupt signal to one of the CPU interrupts.
func (r *RegisterProtimerint2mapType) SetProtimerint2map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtimerint2mapFieldProtimerint2mapMask)|(uint32(value)<<RegisterProtimerint2mapFieldProtimerint2mapShift))
}

// RegisterProtgt0edgeintmapType TG_T0_EDGE_INT interrupt configuration register
type RegisterProtgt0edgeintmapType uint32

func (r *RegisterProtgt0edgeintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtgt0edgeintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtgt0edgeintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtgt0edgeintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtgt0edgeintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtgt0edgeintmapFieldProtgt0edgeintmapShift = 0
	RegisterProtgt0edgeintmapFieldProtgt0edgeintmapMask  = 0x1f
)

// GetProtgt0edgeintmap This register is used to map TG_T0_EDGE_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProtgt0edgeintmapType) GetProtgt0edgeintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtgt0edgeintmapFieldProtgt0edgeintmapMask) >> RegisterProtgt0edgeintmapFieldProtgt0edgeintmapShift)
}

// SetProtgt0edgeintmap This register is used to map TG_T0_EDGE_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProtgt0edgeintmapType) SetProtgt0edgeintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtgt0edgeintmapFieldProtgt0edgeintmapMask)|(uint32(value)<<RegisterProtgt0edgeintmapFieldProtgt0edgeintmapShift))
}

// RegisterProtgt1edgeintmapType TG_T1_EDGE_INT interrupt configuration register
type RegisterProtgt1edgeintmapType uint32

func (r *RegisterProtgt1edgeintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtgt1edgeintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtgt1edgeintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtgt1edgeintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtgt1edgeintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtgt1edgeintmapFieldProtgt1edgeintmapShift = 0
	RegisterProtgt1edgeintmapFieldProtgt1edgeintmapMask  = 0x1f
)

// GetProtgt1edgeintmap This register is used to map TG_T1_EDGE_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProtgt1edgeintmapType) GetProtgt1edgeintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtgt1edgeintmapFieldProtgt1edgeintmapMask) >> RegisterProtgt1edgeintmapFieldProtgt1edgeintmapShift)
}

// SetProtgt1edgeintmap This register is used to map TG_T1_EDGE_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProtgt1edgeintmapType) SetProtgt1edgeintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtgt1edgeintmapFieldProtgt1edgeintmapMask)|(uint32(value)<<RegisterProtgt1edgeintmapFieldProtgt1edgeintmapShift))
}

// RegisterProtgwdtedgeintmapType TG_WDT_EDGE_INT interrupt configuration register
type RegisterProtgwdtedgeintmapType uint32

func (r *RegisterProtgwdtedgeintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtgwdtedgeintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtgwdtedgeintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtgwdtedgeintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtgwdtedgeintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtgwdtedgeintmapFieldProtgwdtedgeintmapShift = 0
	RegisterProtgwdtedgeintmapFieldProtgwdtedgeintmapMask  = 0x1f
)

// GetProtgwdtedgeintmap This register is used to map TG_WDT_EDGE_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProtgwdtedgeintmapType) GetProtgwdtedgeintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtgwdtedgeintmapFieldProtgwdtedgeintmapMask) >> RegisterProtgwdtedgeintmapFieldProtgwdtedgeintmapShift)
}

// SetProtgwdtedgeintmap This register is used to map TG_WDT_EDGE_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProtgwdtedgeintmapType) SetProtgwdtedgeintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtgwdtedgeintmapFieldProtgwdtedgeintmapMask)|(uint32(value)<<RegisterProtgwdtedgeintmapFieldProtgwdtedgeintmapShift))
}

// RegisterProtglactedgeintmapType TG_LACT_EDGE_INT interrupt configuration register
type RegisterProtglactedgeintmapType uint32

func (r *RegisterProtglactedgeintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtglactedgeintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtglactedgeintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtglactedgeintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtglactedgeintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtglactedgeintmapFieldProtglactedgeintmapShift = 0
	RegisterProtglactedgeintmapFieldProtglactedgeintmapMask  = 0x1f
)

// GetProtglactedgeintmap This register is used to map TG_LACT_EDGE_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProtglactedgeintmapType) GetProtglactedgeintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtglactedgeintmapFieldProtglactedgeintmapMask) >> RegisterProtglactedgeintmapFieldProtglactedgeintmapShift)
}

// SetProtglactedgeintmap This register is used to map TG_LACT_EDGE_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProtglactedgeintmapType) SetProtglactedgeintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtglactedgeintmapFieldProtglactedgeintmapMask)|(uint32(value)<<RegisterProtglactedgeintmapFieldProtglactedgeintmapShift))
}

// RegisterProtg1t0edgeintmapType TG1_T0_EDGE_INT interrupt configuration register
type RegisterProtg1t0edgeintmapType uint32

func (r *RegisterProtg1t0edgeintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtg1t0edgeintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtg1t0edgeintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtg1t0edgeintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtg1t0edgeintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtg1t0edgeintmapFieldProtg1t0edgeintmapShift = 0
	RegisterProtg1t0edgeintmapFieldProtg1t0edgeintmapMask  = 0x1f
)

// GetProtg1t0edgeintmap This register is used to map TG1_T0_EDGE_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProtg1t0edgeintmapType) GetProtg1t0edgeintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtg1t0edgeintmapFieldProtg1t0edgeintmapMask) >> RegisterProtg1t0edgeintmapFieldProtg1t0edgeintmapShift)
}

// SetProtg1t0edgeintmap This register is used to map TG1_T0_EDGE_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProtg1t0edgeintmapType) SetProtg1t0edgeintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtg1t0edgeintmapFieldProtg1t0edgeintmapMask)|(uint32(value)<<RegisterProtg1t0edgeintmapFieldProtg1t0edgeintmapShift))
}

// RegisterProtg1t1edgeintmapType TG1_T1_EDGE_INT interrupt configuration register
type RegisterProtg1t1edgeintmapType uint32

func (r *RegisterProtg1t1edgeintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtg1t1edgeintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtg1t1edgeintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtg1t1edgeintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtg1t1edgeintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtg1t1edgeintmapFieldProtg1t1edgeintmapShift = 0
	RegisterProtg1t1edgeintmapFieldProtg1t1edgeintmapMask  = 0x1f
)

// GetProtg1t1edgeintmap This register is used to map TG1_T1_EDGE_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProtg1t1edgeintmapType) GetProtg1t1edgeintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtg1t1edgeintmapFieldProtg1t1edgeintmapMask) >> RegisterProtg1t1edgeintmapFieldProtg1t1edgeintmapShift)
}

// SetProtg1t1edgeintmap This register is used to map TG1_T1_EDGE_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProtg1t1edgeintmapType) SetProtg1t1edgeintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtg1t1edgeintmapFieldProtg1t1edgeintmapMask)|(uint32(value)<<RegisterProtg1t1edgeintmapFieldProtg1t1edgeintmapShift))
}

// RegisterProtg1wdtedgeintmapType TG1_WDT_EDGE_INT interrupt configuration register
type RegisterProtg1wdtedgeintmapType uint32

func (r *RegisterProtg1wdtedgeintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtg1wdtedgeintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtg1wdtedgeintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtg1wdtedgeintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtg1wdtedgeintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtg1wdtedgeintmapFieldProtg1wdtedgeintmapShift = 0
	RegisterProtg1wdtedgeintmapFieldProtg1wdtedgeintmapMask  = 0x1f
)

// GetProtg1wdtedgeintmap This register is used to map TG1_WDT_EDGE_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProtg1wdtedgeintmapType) GetProtg1wdtedgeintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtg1wdtedgeintmapFieldProtg1wdtedgeintmapMask) >> RegisterProtg1wdtedgeintmapFieldProtg1wdtedgeintmapShift)
}

// SetProtg1wdtedgeintmap This register is used to map TG1_WDT_EDGE_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProtg1wdtedgeintmapType) SetProtg1wdtedgeintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtg1wdtedgeintmapFieldProtg1wdtedgeintmapMask)|(uint32(value)<<RegisterProtg1wdtedgeintmapFieldProtg1wdtedgeintmapShift))
}

// RegisterProtg1lactedgeintmapType TG1_LACT_EDGE_INT interrupt configuration register
type RegisterProtg1lactedgeintmapType uint32

func (r *RegisterProtg1lactedgeintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtg1lactedgeintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtg1lactedgeintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtg1lactedgeintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtg1lactedgeintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtg1lactedgeintmapFieldProtg1lactedgeintmapShift = 0
	RegisterProtg1lactedgeintmapFieldProtg1lactedgeintmapMask  = 0x1f
)

// GetProtg1lactedgeintmap This register is used to map TG1_LACT_EDGE_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProtg1lactedgeintmapType) GetProtg1lactedgeintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtg1lactedgeintmapFieldProtg1lactedgeintmapMask) >> RegisterProtg1lactedgeintmapFieldProtg1lactedgeintmapShift)
}

// SetProtg1lactedgeintmap This register is used to map TG1_LACT_EDGE_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProtg1lactedgeintmapType) SetProtg1lactedgeintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtg1lactedgeintmapFieldProtg1lactedgeintmapMask)|(uint32(value)<<RegisterProtg1lactedgeintmapFieldProtg1lactedgeintmapShift))
}

// RegisterProcacheiaintmapType CACHE_IA_INT interrupt configuration register
type RegisterProcacheiaintmapType uint32

func (r *RegisterProcacheiaintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcacheiaintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcacheiaintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcacheiaintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcacheiaintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcacheiaintmapFieldProcacheiaintmapShift = 0
	RegisterProcacheiaintmapFieldProcacheiaintmapMask  = 0x1f
)

// GetProcacheiaintmap This register is used to map CACHE_IA_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProcacheiaintmapType) GetProcacheiaintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcacheiaintmapFieldProcacheiaintmapMask) >> RegisterProcacheiaintmapFieldProcacheiaintmapShift)
}

// SetProcacheiaintmap This register is used to map CACHE_IA_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProcacheiaintmapType) SetProcacheiaintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcacheiaintmapFieldProcacheiaintmapMask)|(uint32(value)<<RegisterProcacheiaintmapFieldProcacheiaintmapShift))
}

// RegisterProsystimertarget0intmapType SYSTIMER_TARGET0_INT interrupt configuration register
type RegisterProsystimertarget0intmapType uint32

func (r *RegisterProsystimertarget0intmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProsystimertarget0intmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProsystimertarget0intmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProsystimertarget0intmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProsystimertarget0intmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProsystimertarget0intmapFieldProsystimertarget0intmapShift = 0
	RegisterProsystimertarget0intmapFieldProsystimertarget0intmapMask  = 0x1f
)

// GetProsystimertarget0intmap This register is used to map SYSTIMER_TARGET0_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProsystimertarget0intmapType) GetProsystimertarget0intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProsystimertarget0intmapFieldProsystimertarget0intmapMask) >> RegisterProsystimertarget0intmapFieldProsystimertarget0intmapShift)
}

// SetProsystimertarget0intmap This register is used to map SYSTIMER_TARGET0_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProsystimertarget0intmapType) SetProsystimertarget0intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProsystimertarget0intmapFieldProsystimertarget0intmapMask)|(uint32(value)<<RegisterProsystimertarget0intmapFieldProsystimertarget0intmapShift))
}

// RegisterProsystimertarget1intmapType SYSTIMER_TARGET1_INT interrupt configuration register
type RegisterProsystimertarget1intmapType uint32

func (r *RegisterProsystimertarget1intmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProsystimertarget1intmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProsystimertarget1intmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProsystimertarget1intmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProsystimertarget1intmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProsystimertarget1intmapFieldProsystimertarget1intmapShift = 0
	RegisterProsystimertarget1intmapFieldProsystimertarget1intmapMask  = 0x1f
)

// GetProsystimertarget1intmap This register is used to map SYSTIMER_TARGET1_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProsystimertarget1intmapType) GetProsystimertarget1intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProsystimertarget1intmapFieldProsystimertarget1intmapMask) >> RegisterProsystimertarget1intmapFieldProsystimertarget1intmapShift)
}

// SetProsystimertarget1intmap This register is used to map SYSTIMER_TARGET1_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProsystimertarget1intmapType) SetProsystimertarget1intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProsystimertarget1intmapFieldProsystimertarget1intmapMask)|(uint32(value)<<RegisterProsystimertarget1intmapFieldProsystimertarget1intmapShift))
}

// RegisterProsystimertarget2intmapType SYSTIMER_TARGET2_INT interrupt configuration register
type RegisterProsystimertarget2intmapType uint32

func (r *RegisterProsystimertarget2intmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProsystimertarget2intmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProsystimertarget2intmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProsystimertarget2intmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProsystimertarget2intmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProsystimertarget2intmapFieldProsystimertarget2intmapShift = 0
	RegisterProsystimertarget2intmapFieldProsystimertarget2intmapMask  = 0x1f
)

// GetProsystimertarget2intmap This register is used to map SYSTIMER_TARGET2_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProsystimertarget2intmapType) GetProsystimertarget2intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProsystimertarget2intmapFieldProsystimertarget2intmapMask) >> RegisterProsystimertarget2intmapFieldProsystimertarget2intmapShift)
}

// SetProsystimertarget2intmap This register is used to map SYSTIMER_TARGET2_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProsystimertarget2intmapType) SetProsystimertarget2intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProsystimertarget2intmapFieldProsystimertarget2intmapMask)|(uint32(value)<<RegisterProsystimertarget2intmapFieldProsystimertarget2intmapShift))
}

// RegisterProassistdebugintrmapType ASSIST_DEBUG_INTR interrupt configuration register
type RegisterProassistdebugintrmapType uint32

func (r *RegisterProassistdebugintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProassistdebugintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProassistdebugintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProassistdebugintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProassistdebugintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProassistdebugintrmapFieldProassistdebugintrmapShift = 0
	RegisterProassistdebugintrmapFieldProassistdebugintrmapMask  = 0x1f
)

// GetProassistdebugintrmap This register is used to map ASSIST_DEBUG_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterProassistdebugintrmapType) GetProassistdebugintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProassistdebugintrmapFieldProassistdebugintrmapMask) >> RegisterProassistdebugintrmapFieldProassistdebugintrmapShift)
}

// SetProassistdebugintrmap This register is used to map ASSIST_DEBUG_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterProassistdebugintrmapType) SetProassistdebugintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProassistdebugintrmapFieldProassistdebugintrmapMask)|(uint32(value)<<RegisterProassistdebugintrmapFieldProassistdebugintrmapShift))
}

// RegisterPropmsproiram0ilgintrmapType PMS_PRO_IRAM0_ILG interrupt configuration register
type RegisterPropmsproiram0ilgintrmapType uint32

func (r *RegisterPropmsproiram0ilgintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPropmsproiram0ilgintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPropmsproiram0ilgintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPropmsproiram0ilgintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPropmsproiram0ilgintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPropmsproiram0ilgintrmapFieldPropmsproiram0ilgintrmapShift = 0
	RegisterPropmsproiram0ilgintrmapFieldPropmsproiram0ilgintrmapMask  = 0x1f
)

// GetPropmsproiram0ilgintrmap This register is used to map PMS_PRO_IRAM0_ILG interrupt signal to one of the CPU interrupts.
func (r *RegisterPropmsproiram0ilgintrmapType) GetPropmsproiram0ilgintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPropmsproiram0ilgintrmapFieldPropmsproiram0ilgintrmapMask) >> RegisterPropmsproiram0ilgintrmapFieldPropmsproiram0ilgintrmapShift)
}

// SetPropmsproiram0ilgintrmap This register is used to map PMS_PRO_IRAM0_ILG interrupt signal to one of the CPU interrupts.
func (r *RegisterPropmsproiram0ilgintrmapType) SetPropmsproiram0ilgintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPropmsproiram0ilgintrmapFieldPropmsproiram0ilgintrmapMask)|(uint32(value)<<RegisterPropmsproiram0ilgintrmapFieldPropmsproiram0ilgintrmapShift))
}

// RegisterPropmsprodram0ilgintrmapType PMS_PRO_DRAM0_ILG interrupt configuration register
type RegisterPropmsprodram0ilgintrmapType uint32

func (r *RegisterPropmsprodram0ilgintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPropmsprodram0ilgintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPropmsprodram0ilgintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPropmsprodram0ilgintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPropmsprodram0ilgintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPropmsprodram0ilgintrmapFieldPropmsprodram0ilgintrmapShift = 0
	RegisterPropmsprodram0ilgintrmapFieldPropmsprodram0ilgintrmapMask  = 0x1f
)

// GetPropmsprodram0ilgintrmap This register is used to map PMS_PRO_DRAM0_ILG interrupt signal to one of the CPU interrupts.
func (r *RegisterPropmsprodram0ilgintrmapType) GetPropmsprodram0ilgintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPropmsprodram0ilgintrmapFieldPropmsprodram0ilgintrmapMask) >> RegisterPropmsprodram0ilgintrmapFieldPropmsprodram0ilgintrmapShift)
}

// SetPropmsprodram0ilgintrmap This register is used to map PMS_PRO_DRAM0_ILG interrupt signal to one of the CPU interrupts.
func (r *RegisterPropmsprodram0ilgintrmapType) SetPropmsprodram0ilgintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPropmsprodram0ilgintrmapFieldPropmsprodram0ilgintrmapMask)|(uint32(value)<<RegisterPropmsprodram0ilgintrmapFieldPropmsprodram0ilgintrmapShift))
}

// RegisterPropmsprodportilgintrmapType PMS_PRO_DPORT_ILG interrupt configuration register
type RegisterPropmsprodportilgintrmapType uint32

func (r *RegisterPropmsprodportilgintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPropmsprodportilgintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPropmsprodportilgintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPropmsprodportilgintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPropmsprodportilgintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPropmsprodportilgintrmapFieldPropmsprodportilgintrmapShift = 0
	RegisterPropmsprodportilgintrmapFieldPropmsprodportilgintrmapMask  = 0x1f
)

// GetPropmsprodportilgintrmap This register is used to map PMS_PRO_DPORT_ILG interrupt signal to one of the CPU interrupts.
func (r *RegisterPropmsprodportilgintrmapType) GetPropmsprodportilgintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPropmsprodportilgintrmapFieldPropmsprodportilgintrmapMask) >> RegisterPropmsprodportilgintrmapFieldPropmsprodportilgintrmapShift)
}

// SetPropmsprodportilgintrmap This register is used to map PMS_PRO_DPORT_ILG interrupt signal to one of the CPU interrupts.
func (r *RegisterPropmsprodportilgintrmapType) SetPropmsprodportilgintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPropmsprodportilgintrmapFieldPropmsprodportilgintrmapMask)|(uint32(value)<<RegisterPropmsprodportilgintrmapFieldPropmsprodportilgintrmapShift))
}

// RegisterPropmsproahbilgintrmapType PMS_PRO_AHB_ILG interrupt configuration register
type RegisterPropmsproahbilgintrmapType uint32

func (r *RegisterPropmsproahbilgintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPropmsproahbilgintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPropmsproahbilgintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPropmsproahbilgintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPropmsproahbilgintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPropmsproahbilgintrmapFieldPropmsproahbilgintrmapShift = 0
	RegisterPropmsproahbilgintrmapFieldPropmsproahbilgintrmapMask  = 0x1f
)

// GetPropmsproahbilgintrmap This register is used to map PMS_PRO_AHB_ILG interrupt signal to one of the CPU interrupts.
func (r *RegisterPropmsproahbilgintrmapType) GetPropmsproahbilgintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPropmsproahbilgintrmapFieldPropmsproahbilgintrmapMask) >> RegisterPropmsproahbilgintrmapFieldPropmsproahbilgintrmapShift)
}

// SetPropmsproahbilgintrmap This register is used to map PMS_PRO_AHB_ILG interrupt signal to one of the CPU interrupts.
func (r *RegisterPropmsproahbilgintrmapType) SetPropmsproahbilgintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPropmsproahbilgintrmapFieldPropmsproahbilgintrmapMask)|(uint32(value)<<RegisterPropmsproahbilgintrmapFieldPropmsproahbilgintrmapShift))
}

// RegisterPropmsprocacheilgintrmapType PMS_PRO_CACHE_ILG interrupt configuration register
type RegisterPropmsprocacheilgintrmapType uint32

func (r *RegisterPropmsprocacheilgintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPropmsprocacheilgintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPropmsprocacheilgintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPropmsprocacheilgintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPropmsprocacheilgintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPropmsprocacheilgintrmapFieldPropmsprocacheilgintrmapShift = 0
	RegisterPropmsprocacheilgintrmapFieldPropmsprocacheilgintrmapMask  = 0x1f
)

// GetPropmsprocacheilgintrmap This register is used to map PMS_PRO_CACHE_ILG interrupt signal to one of the CPU interrupts.
func (r *RegisterPropmsprocacheilgintrmapType) GetPropmsprocacheilgintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPropmsprocacheilgintrmapFieldPropmsprocacheilgintrmapMask) >> RegisterPropmsprocacheilgintrmapFieldPropmsprocacheilgintrmapShift)
}

// SetPropmsprocacheilgintrmap This register is used to map PMS_PRO_CACHE_ILG interrupt signal to one of the CPU interrupts.
func (r *RegisterPropmsprocacheilgintrmapType) SetPropmsprocacheilgintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPropmsprocacheilgintrmapFieldPropmsprocacheilgintrmapMask)|(uint32(value)<<RegisterPropmsprocacheilgintrmapFieldPropmsprocacheilgintrmapShift))
}

// RegisterPropmsdmaapbiilgintrmapType PMS_DMA_APB_I_ILG interrupt configuration register
type RegisterPropmsdmaapbiilgintrmapType uint32

func (r *RegisterPropmsdmaapbiilgintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPropmsdmaapbiilgintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPropmsdmaapbiilgintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPropmsdmaapbiilgintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPropmsdmaapbiilgintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPropmsdmaapbiilgintrmapFieldPropmsdmaapbiilgintrmapShift = 0
	RegisterPropmsdmaapbiilgintrmapFieldPropmsdmaapbiilgintrmapMask  = 0x1f
)

// GetPropmsdmaapbiilgintrmap This register is used to map PMS_DMA_APB_I_ILG interrupt signal to one of the CPU interrupts.
func (r *RegisterPropmsdmaapbiilgintrmapType) GetPropmsdmaapbiilgintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPropmsdmaapbiilgintrmapFieldPropmsdmaapbiilgintrmapMask) >> RegisterPropmsdmaapbiilgintrmapFieldPropmsdmaapbiilgintrmapShift)
}

// SetPropmsdmaapbiilgintrmap This register is used to map PMS_DMA_APB_I_ILG interrupt signal to one of the CPU interrupts.
func (r *RegisterPropmsdmaapbiilgintrmapType) SetPropmsdmaapbiilgintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPropmsdmaapbiilgintrmapFieldPropmsdmaapbiilgintrmapMask)|(uint32(value)<<RegisterPropmsdmaapbiilgintrmapFieldPropmsdmaapbiilgintrmapShift))
}

// RegisterPropmsdmarxiilgintrmapType PMS_DMA_RX_I_ILG interrupt configuration register
type RegisterPropmsdmarxiilgintrmapType uint32

func (r *RegisterPropmsdmarxiilgintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPropmsdmarxiilgintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPropmsdmarxiilgintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPropmsdmarxiilgintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPropmsdmarxiilgintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPropmsdmarxiilgintrmapFieldPropmsdmarxiilgintrmapShift = 0
	RegisterPropmsdmarxiilgintrmapFieldPropmsdmarxiilgintrmapMask  = 0x1f
)

// GetPropmsdmarxiilgintrmap This register is used to map PMS_DMA_RX_I_ILG interrupt signal to one of the CPU interrupts.
func (r *RegisterPropmsdmarxiilgintrmapType) GetPropmsdmarxiilgintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPropmsdmarxiilgintrmapFieldPropmsdmarxiilgintrmapMask) >> RegisterPropmsdmarxiilgintrmapFieldPropmsdmarxiilgintrmapShift)
}

// SetPropmsdmarxiilgintrmap This register is used to map PMS_DMA_RX_I_ILG interrupt signal to one of the CPU interrupts.
func (r *RegisterPropmsdmarxiilgintrmapType) SetPropmsdmarxiilgintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPropmsdmarxiilgintrmapFieldPropmsdmarxiilgintrmapMask)|(uint32(value)<<RegisterPropmsdmarxiilgintrmapFieldPropmsdmarxiilgintrmapShift))
}

// RegisterPropmsdmatxiilgintrmapType PMS_DMA_TX_I_ILG interrupt configuration register
type RegisterPropmsdmatxiilgintrmapType uint32

func (r *RegisterPropmsdmatxiilgintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPropmsdmatxiilgintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPropmsdmatxiilgintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPropmsdmatxiilgintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPropmsdmatxiilgintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPropmsdmatxiilgintrmapFieldPropmsdmatxiilgintrmapShift = 0
	RegisterPropmsdmatxiilgintrmapFieldPropmsdmatxiilgintrmapMask  = 0x1f
)

// GetPropmsdmatxiilgintrmap This register is used to map PMS_DMA_TX_I_ILG interrupt signal to one of the CPU interrupts.
func (r *RegisterPropmsdmatxiilgintrmapType) GetPropmsdmatxiilgintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPropmsdmatxiilgintrmapFieldPropmsdmatxiilgintrmapMask) >> RegisterPropmsdmatxiilgintrmapFieldPropmsdmatxiilgintrmapShift)
}

// SetPropmsdmatxiilgintrmap This register is used to map PMS_DMA_TX_I_ILG interrupt signal to one of the CPU interrupts.
func (r *RegisterPropmsdmatxiilgintrmapType) SetPropmsdmatxiilgintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPropmsdmatxiilgintrmapFieldPropmsdmatxiilgintrmapMask)|(uint32(value)<<RegisterPropmsdmatxiilgintrmapFieldPropmsdmatxiilgintrmapShift))
}

// RegisterProspimemrejectintrmapType SPI_MEM_REJECT_INTR interrupt configuration register
type RegisterProspimemrejectintrmapType uint32

func (r *RegisterProspimemrejectintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProspimemrejectintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProspimemrejectintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProspimemrejectintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProspimemrejectintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProspimemrejectintrmapFieldProspimemrejectintrmapShift = 0
	RegisterProspimemrejectintrmapFieldProspimemrejectintrmapMask  = 0x1f
)

// GetProspimemrejectintrmap This register is used to map SPI_MEM_REJECT_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterProspimemrejectintrmapType) GetProspimemrejectintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProspimemrejectintrmapFieldProspimemrejectintrmapMask) >> RegisterProspimemrejectintrmapFieldProspimemrejectintrmapShift)
}

// SetProspimemrejectintrmap This register is used to map SPI_MEM_REJECT_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterProspimemrejectintrmapType) SetProspimemrejectintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProspimemrejectintrmapFieldProspimemrejectintrmapMask)|(uint32(value)<<RegisterProspimemrejectintrmapFieldProspimemrejectintrmapShift))
}

// RegisterProdmacopyintrmapType DMA_COPY_INTR interrupt configuration register
type RegisterProdmacopyintrmapType uint32

func (r *RegisterProdmacopyintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdmacopyintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdmacopyintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdmacopyintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdmacopyintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdmacopyintrmapFieldProdmacopyintrmapShift = 0
	RegisterProdmacopyintrmapFieldProdmacopyintrmapMask  = 0x1f
)

// GetProdmacopyintrmap This register is used to map DMA_COPY_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterProdmacopyintrmapType) GetProdmacopyintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProdmacopyintrmapFieldProdmacopyintrmapMask) >> RegisterProdmacopyintrmapFieldProdmacopyintrmapShift)
}

// SetProdmacopyintrmap This register is used to map DMA_COPY_INTR interrupt signal to one of the CPU interrupts.
func (r *RegisterProdmacopyintrmapType) SetProdmacopyintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProdmacopyintrmapFieldProdmacopyintrmapMask)|(uint32(value)<<RegisterProdmacopyintrmapFieldProdmacopyintrmapShift))
}

// RegisterProspi4dmaintmapType SPI4_DMA_INT interrupt configuration register
type RegisterProspi4dmaintmapType uint32

func (r *RegisterProspi4dmaintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProspi4dmaintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProspi4dmaintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProspi4dmaintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProspi4dmaintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProspi4dmaintmapFieldProspi4dmaintmapShift = 0
	RegisterProspi4dmaintmapFieldProspi4dmaintmapMask  = 0x1f
)

// GetProspi4dmaintmap This register is used to map SPI4_DMA_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProspi4dmaintmapType) GetProspi4dmaintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProspi4dmaintmapFieldProspi4dmaintmapMask) >> RegisterProspi4dmaintmapFieldProspi4dmaintmapShift)
}

// SetProspi4dmaintmap This register is used to map SPI4_DMA_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProspi4dmaintmapType) SetProspi4dmaintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProspi4dmaintmapFieldProspi4dmaintmapMask)|(uint32(value)<<RegisterProspi4dmaintmapFieldProspi4dmaintmapShift))
}

// RegisterProspiintr4mapType SPI_INTR_4 interrupt configuration register
type RegisterProspiintr4mapType uint32

func (r *RegisterProspiintr4mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProspiintr4mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProspiintr4mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProspiintr4mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProspiintr4mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProspiintr4mapFieldProspiintr4mapShift = 0
	RegisterProspiintr4mapFieldProspiintr4mapMask  = 0x1f
)

// GetProspiintr4map This register is used to map SPI_INTR_4 interrupt signal to one of the CPU interrupts.
func (r *RegisterProspiintr4mapType) GetProspiintr4map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProspiintr4mapFieldProspiintr4mapMask) >> RegisterProspiintr4mapFieldProspiintr4mapShift)
}

// SetProspiintr4map This register is used to map SPI_INTR_4 interrupt signal to one of the CPU interrupts.
func (r *RegisterProspiintr4mapType) SetProspiintr4map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProspiintr4mapFieldProspiintr4mapMask)|(uint32(value)<<RegisterProspiintr4mapFieldProspiintr4mapShift))
}

// RegisterProdcachepreloadintmapType DCACHE_PRELOAD_INT interrupt configuration register
type RegisterProdcachepreloadintmapType uint32

func (r *RegisterProdcachepreloadintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdcachepreloadintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdcachepreloadintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdcachepreloadintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdcachepreloadintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdcachepreloadintmapFieldProdcachepreloadintmapShift = 0
	RegisterProdcachepreloadintmapFieldProdcachepreloadintmapMask  = 0x1f
)

// GetProdcachepreloadintmap This register is used to map DCACHE_PRELOAD_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProdcachepreloadintmapType) GetProdcachepreloadintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProdcachepreloadintmapFieldProdcachepreloadintmapMask) >> RegisterProdcachepreloadintmapFieldProdcachepreloadintmapShift)
}

// SetProdcachepreloadintmap This register is used to map DCACHE_PRELOAD_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProdcachepreloadintmapType) SetProdcachepreloadintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProdcachepreloadintmapFieldProdcachepreloadintmapMask)|(uint32(value)<<RegisterProdcachepreloadintmapFieldProdcachepreloadintmapShift))
}

// RegisterProicachepreloadintmapType ICACHE_PRELOAD_INT interrupt configuration register
type RegisterProicachepreloadintmapType uint32

func (r *RegisterProicachepreloadintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProicachepreloadintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProicachepreloadintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProicachepreloadintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProicachepreloadintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProicachepreloadintmapFieldProicachepreloadintmapShift = 0
	RegisterProicachepreloadintmapFieldProicachepreloadintmapMask  = 0x1f
)

// GetProicachepreloadintmap This register is used to map ICACHE_PRELOAD_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProicachepreloadintmapType) GetProicachepreloadintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProicachepreloadintmapFieldProicachepreloadintmapMask) >> RegisterProicachepreloadintmapFieldProicachepreloadintmapShift)
}

// SetProicachepreloadintmap This register is used to map ICACHE_PRELOAD_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProicachepreloadintmapType) SetProicachepreloadintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProicachepreloadintmapFieldProicachepreloadintmapMask)|(uint32(value)<<RegisterProicachepreloadintmapFieldProicachepreloadintmapShift))
}

// RegisterProapbadcintmapType APB_ADC_INT interrupt configuration register
type RegisterProapbadcintmapType uint32

func (r *RegisterProapbadcintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProapbadcintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProapbadcintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProapbadcintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProapbadcintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProapbadcintmapFieldProapbadcintmapShift = 0
	RegisterProapbadcintmapFieldProapbadcintmapMask  = 0x1f
)

// GetProapbadcintmap This register is used to map APB_ADC_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProapbadcintmapType) GetProapbadcintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProapbadcintmapFieldProapbadcintmapMask) >> RegisterProapbadcintmapFieldProapbadcintmapShift)
}

// SetProapbadcintmap This register is used to map APB_ADC_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProapbadcintmapType) SetProapbadcintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProapbadcintmapFieldProapbadcintmapMask)|(uint32(value)<<RegisterProapbadcintmapFieldProapbadcintmapShift))
}

// RegisterProcryptodmaintmapType CRYPTO_DMA_INT interrupt configuration register
type RegisterProcryptodmaintmapType uint32

func (r *RegisterProcryptodmaintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcryptodmaintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcryptodmaintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcryptodmaintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcryptodmaintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcryptodmaintmapFieldProcryptodmaintmapShift = 0
	RegisterProcryptodmaintmapFieldProcryptodmaintmapMask  = 0x1f
)

// GetProcryptodmaintmap This register is used to map CRYPTO_DMA_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProcryptodmaintmapType) GetProcryptodmaintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcryptodmaintmapFieldProcryptodmaintmapMask) >> RegisterProcryptodmaintmapFieldProcryptodmaintmapShift)
}

// SetProcryptodmaintmap This register is used to map CRYPTO_DMA_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProcryptodmaintmapType) SetProcryptodmaintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcryptodmaintmapFieldProcryptodmaintmapMask)|(uint32(value)<<RegisterProcryptodmaintmapFieldProcryptodmaintmapShift))
}

// RegisterProcpuperierrorintmapType CPU_PERI_ERROR_INT interrupt configuration register
type RegisterProcpuperierrorintmapType uint32

func (r *RegisterProcpuperierrorintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcpuperierrorintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcpuperierrorintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcpuperierrorintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcpuperierrorintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcpuperierrorintmapFieldProcpuperierrorintmapShift = 0
	RegisterProcpuperierrorintmapFieldProcpuperierrorintmapMask  = 0x1f
)

// GetProcpuperierrorintmap This register is used to map CPU_PERI_ERROR_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProcpuperierrorintmapType) GetProcpuperierrorintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcpuperierrorintmapFieldProcpuperierrorintmapMask) >> RegisterProcpuperierrorintmapFieldProcpuperierrorintmapShift)
}

// SetProcpuperierrorintmap This register is used to map CPU_PERI_ERROR_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProcpuperierrorintmapType) SetProcpuperierrorintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcpuperierrorintmapFieldProcpuperierrorintmapMask)|(uint32(value)<<RegisterProcpuperierrorintmapFieldProcpuperierrorintmapShift))
}

// RegisterProapbperierrorintmapType APB_PERI_ERROR_INT interrupt configuration register
type RegisterProapbperierrorintmapType uint32

func (r *RegisterProapbperierrorintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProapbperierrorintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProapbperierrorintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProapbperierrorintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProapbperierrorintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProapbperierrorintmapFieldProapbperierrorintmapShift = 0
	RegisterProapbperierrorintmapFieldProapbperierrorintmapMask  = 0x1f
)

// GetProapbperierrorintmap This register is used to map APB_PERI_ERROR_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProapbperierrorintmapType) GetProapbperierrorintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProapbperierrorintmapFieldProapbperierrorintmapMask) >> RegisterProapbperierrorintmapFieldProapbperierrorintmapShift)
}

// SetProapbperierrorintmap This register is used to map APB_PERI_ERROR_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProapbperierrorintmapType) SetProapbperierrorintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProapbperierrorintmapFieldProapbperierrorintmapMask)|(uint32(value)<<RegisterProapbperierrorintmapFieldProapbperierrorintmapShift))
}

// RegisterProdcachesyncintmapType DCACHE_SYNC_INT interrupt configuration register
type RegisterProdcachesyncintmapType uint32

func (r *RegisterProdcachesyncintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdcachesyncintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdcachesyncintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdcachesyncintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdcachesyncintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdcachesyncintmapFieldProdcachesyncintmapShift = 0
	RegisterProdcachesyncintmapFieldProdcachesyncintmapMask  = 0x1f
)

// GetProdcachesyncintmap This register is used to map DCACHE_SYNC_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProdcachesyncintmapType) GetProdcachesyncintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProdcachesyncintmapFieldProdcachesyncintmapMask) >> RegisterProdcachesyncintmapFieldProdcachesyncintmapShift)
}

// SetProdcachesyncintmap This register is used to map DCACHE_SYNC_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProdcachesyncintmapType) SetProdcachesyncintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProdcachesyncintmapFieldProdcachesyncintmapMask)|(uint32(value)<<RegisterProdcachesyncintmapFieldProdcachesyncintmapShift))
}

// RegisterProicachesyncintmapType ICACHE_SYNC_INT interrupt configuration register
type RegisterProicachesyncintmapType uint32

func (r *RegisterProicachesyncintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProicachesyncintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProicachesyncintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProicachesyncintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProicachesyncintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProicachesyncintmapFieldProicachesyncintmapShift = 0
	RegisterProicachesyncintmapFieldProicachesyncintmapMask  = 0x1f
)

// GetProicachesyncintmap This register is used to map ICACHE_SYNC_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProicachesyncintmapType) GetProicachesyncintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProicachesyncintmapFieldProicachesyncintmapMask) >> RegisterProicachesyncintmapFieldProicachesyncintmapShift)
}

// SetProicachesyncintmap This register is used to map ICACHE_SYNC_INT interrupt signal to one of the CPU interrupts.
func (r *RegisterProicachesyncintmapType) SetProicachesyncintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProicachesyncintmapFieldProicachesyncintmapMask)|(uint32(value)<<RegisterProicachesyncintmapFieldProicachesyncintmapShift))
}

// RegisterProintrstatus0Type Interrupt status register 0
type RegisterProintrstatus0Type uint32

func (r *RegisterProintrstatus0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProintrstatus0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProintrstatus0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProintrstatus0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProintrstatus0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProintrstatus0FieldProintrstatus0Shift = 0
	RegisterProintrstatus0FieldProintrstatus0Mask  = 0xffffffff
)

// GetProintrstatus0 This register stores the status of the first 32 input interrupt sources.
func (r *RegisterProintrstatus0Type) GetProintrstatus0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProintrstatus0FieldProintrstatus0Mask) >> RegisterProintrstatus0FieldProintrstatus0Shift)
}

// RegisterProintrstatus1Type Interrupt status register 1
type RegisterProintrstatus1Type uint32

func (r *RegisterProintrstatus1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProintrstatus1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProintrstatus1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProintrstatus1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProintrstatus1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProintrstatus1FieldProintrstatus1Shift = 0
	RegisterProintrstatus1FieldProintrstatus1Mask  = 0xffffffff
)

// GetProintrstatus1 This register stores the status of the second 32 input interrupt sources.
func (r *RegisterProintrstatus1Type) GetProintrstatus1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProintrstatus1FieldProintrstatus1Mask) >> RegisterProintrstatus1FieldProintrstatus1Shift)
}

// RegisterProintrstatus2Type Interrupt status register 2
type RegisterProintrstatus2Type uint32

func (r *RegisterProintrstatus2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProintrstatus2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProintrstatus2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProintrstatus2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProintrstatus2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProintrstatus2FieldProintrstatus2Shift = 0
	RegisterProintrstatus2FieldProintrstatus2Mask  = 0xffffffff
)

// GetProintrstatus2 This register stores the status of the last 31 input interrupt sources.
func (r *RegisterProintrstatus2Type) GetProintrstatus2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProintrstatus2FieldProintrstatus2Mask) >> RegisterProintrstatus2FieldProintrstatus2Shift)
}

// RegisterClockgateType NMI interrupt signals mask register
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

// GetClken This bit is used to enable or disable the clock of interrupt matrix. 1: enable the clock. 0: disable the clock.
func (r *RegisterClockgateType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClockgateFieldClkenMask) != 0
}

// SetClken This bit is used to enable or disable the clock of interrupt matrix. 1: enable the clock. 0: disable the clock.
func (r *RegisterClockgateType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClockgateFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClockgateFieldClkenMask)
	}
}

const (
	RegisterClockgateFieldPronmimaskhwShift = 1
	RegisterClockgateFieldPronmimaskhwMask  = 0x2
)

// GetPronmimaskhw This bit is used to disable all NMI interrupt signals to CPU.
func (r *RegisterClockgateType) GetPronmimaskhw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClockgateFieldPronmimaskhwMask) != 0
}

// SetPronmimaskhw This bit is used to disable all NMI interrupt signals to CPU.
func (r *RegisterClockgateType) SetPronmimaskhw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClockgateFieldPronmimaskhwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClockgateFieldPronmimaskhwMask)
	}
}

// RegisterRegdateType Version control register
type RegisterRegdateType uint32

func (r *RegisterRegdateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegdateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegdateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegdateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegdateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegdateFieldInterruptregdateShift = 0
	RegisterRegdateFieldInterruptregdateMask  = 0xfffffff
)

// GetInterruptregdate This is the version register.
func (r *RegisterRegdateType) GetInterruptregdate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegdateFieldInterruptregdateMask) >> RegisterRegdateFieldInterruptregdateShift)
}

// SetInterruptregdate This is the version register.
func (r *RegisterRegdateType) SetInterruptregdate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegdateFieldInterruptregdateMask)|(uint32(value)<<RegisterRegdateFieldInterruptregdateShift))
}
