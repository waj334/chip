//go:build riscv && rv32 && rv32imc && esp32c3

package interrupt_core0

import (
	"unsafe"
	"volatile"
)

var (
	InterruptCore0 = (*_interruptCore0)(unsafe.Pointer(uintptr(0x600c2000)))
)

type _interruptCore0 struct {
	Macintrmap                           RegisterMacintrmapType
	Macnmimap                            RegisterMacnmimapType
	Pwrintrmap                           RegisterPwrintrmapType
	Bbintmap                             RegisterBbintmapType
	Btmacintmap                          RegisterBtmacintmapType
	Btbbintmap                           RegisterBtbbintmapType
	Btbbnmimap                           RegisterBtbbnmimapType
	Rwbtirqmap                           RegisterRwbtirqmapType
	Rwbleirqmap                          RegisterRwbleirqmapType
	Rwbtnmimap                           RegisterRwbtnmimapType
	Rwblenmimap                          RegisterRwblenmimapType
	I2cmstintmap                         RegisterI2cmstintmapType
	Slc0intrmap                          RegisterSlc0intrmapType
	Slc1intrmap                          RegisterSlc1intrmapType
	Apbctrlintrmap                       RegisterApbctrlintrmapType
	Uhci0intrmap                         RegisterUhci0intrmapType
	Gpiointerruptpromap                  RegisterGpiointerruptpromapType
	Gpiointerruptpronmimap               RegisterGpiointerruptpronmimapType
	Spiintr1map                          RegisterSpiintr1mapType
	Spiintr2map                          RegisterSpiintr2mapType
	I2s1intmap                           RegisterI2s1intmapType
	Uartintrmap                          RegisterUartintrmapType
	Uart1intrmap                         RegisterUart1intrmapType
	Ledcintmap                           RegisterLedcintmapType
	Efuseintmap                          RegisterEfuseintmapType
	Canintmap                            RegisterCanintmapType
	Usbintrmap                           RegisterUsbintrmapType
	Rtccoreintrmap                       RegisterRtccoreintrmapType
	Rmtintrmap                           RegisterRmtintrmapType
	I2cext0intrmap                       RegisterI2cext0intrmapType
	Timerint1map                         RegisterTimerint1mapType
	Timerint2map                         RegisterTimerint2mapType
	Tgt0intmap                           RegisterTgt0intmapType
	Tgwdtintmap                          RegisterTgwdtintmapType
	Tg1t0intmap                          RegisterTg1t0intmapType
	Tg1wdtintmap                         RegisterTg1wdtintmapType
	Cacheiaintmap                        RegisterCacheiaintmapType
	Systimertarget0intmap                RegisterSystimertarget0intmapType
	Systimertarget1intmap                RegisterSystimertarget1intmapType
	Systimertarget2intmap                RegisterSystimertarget2intmapType
	Spimemrejectintrmap                  RegisterSpimemrejectintrmapType
	Icachepreloadintmap                  RegisterIcachepreloadintmapType
	Icachesyncintmap                     RegisterIcachesyncintmapType
	Apbadcintmap                         RegisterApbadcintmapType
	Dmach0intmap                         RegisterDmach0intmapType
	Dmach1intmap                         RegisterDmach1intmapType
	Dmach2intmap                         RegisterDmach2intmapType
	Rsaintmap                            RegisterRsaintmapType
	Aesintmap                            RegisterAesintmapType
	Shaintmap                            RegisterShaintmapType
	Cpuintrfromcpu0map                   RegisterCpuintrfromcpu0mapType
	Cpuintrfromcpu1map                   RegisterCpuintrfromcpu1mapType
	Cpuintrfromcpu2map                   RegisterCpuintrfromcpu2mapType
	Cpuintrfromcpu3map                   RegisterCpuintrfromcpu3mapType
	Assistdebugintrmap                   RegisterAssistdebugintrmapType
	Dmaapbperipmsmonitorviolateintrmap   RegisterDmaapbperipmsmonitorviolateintrmapType
	Core0iram0pmsmonitorviolateintrmap   RegisterCore0iram0pmsmonitorviolateintrmapType
	Core0dram0pmsmonitorviolateintrmap   RegisterCore0dram0pmsmonitorviolateintrmapType
	Core0pifpmsmonitorviolateintrmap     RegisterCore0pifpmsmonitorviolateintrmapType
	Core0pifpmsmonitorviolatesizeintrmap RegisterCore0pifpmsmonitorviolatesizeintrmapType
	Backuppmsviolateintrmap              RegisterBackuppmsviolateintrmapType
	Cachecore0acsintmap                  RegisterCachecore0acsintmapType
	Intrstatusreg0                       RegisterIntrstatusreg0Type
	Intrstatusreg1                       RegisterIntrstatusreg1Type
	Clockgate                            RegisterClockgateType
	Cpuintenable                         RegisterCpuintenableType
	Cpuinttype                           RegisterCpuinttypeType
	Cpuintclear                          RegisterCpuintclearType
	Cpuinteipstatus                      RegisterCpuinteipstatusType
	Cpuintpri0                           RegisterCpuintpri0Type
	Cpuintpri1                           RegisterCpuintpri1Type
	Cpuintpri2                           RegisterCpuintpri2Type
	Cpuintpri3                           RegisterCpuintpri3Type
	Cpuintpri4                           RegisterCpuintpri4Type
	Cpuintpri5                           RegisterCpuintpri5Type
	Cpuintpri6                           RegisterCpuintpri6Type
	Cpuintpri7                           RegisterCpuintpri7Type
	Cpuintpri8                           RegisterCpuintpri8Type
	Cpuintpri9                           RegisterCpuintpri9Type
	Cpuintpri10                          RegisterCpuintpri10Type
	Cpuintpri11                          RegisterCpuintpri11Type
	Cpuintpri12                          RegisterCpuintpri12Type
	Cpuintpri13                          RegisterCpuintpri13Type
	Cpuintpri14                          RegisterCpuintpri14Type
	Cpuintpri15                          RegisterCpuintpri15Type
	Cpuintpri16                          RegisterCpuintpri16Type
	Cpuintpri17                          RegisterCpuintpri17Type
	Cpuintpri18                          RegisterCpuintpri18Type
	Cpuintpri19                          RegisterCpuintpri19Type
	Cpuintpri20                          RegisterCpuintpri20Type
	Cpuintpri21                          RegisterCpuintpri21Type
	Cpuintpri22                          RegisterCpuintpri22Type
	Cpuintpri23                          RegisterCpuintpri23Type
	Cpuintpri24                          RegisterCpuintpri24Type
	Cpuintpri25                          RegisterCpuintpri25Type
	Cpuintpri26                          RegisterCpuintpri26Type
	Cpuintpri27                          RegisterCpuintpri27Type
	Cpuintpri28                          RegisterCpuintpri28Type
	Cpuintpri29                          RegisterCpuintpri29Type
	Cpuintpri30                          RegisterCpuintpri30Type
	Cpuintpri31                          RegisterCpuintpri31Type
	Cpuintthresh                         RegisterCpuintthreshType
	_                                    [1636]byte
	Interruptregdate                     RegisterInterruptregdateType
}

// RegisterMacintrmapType mac intr map register
type RegisterMacintrmapType uint32

func (r *RegisterMacintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMacintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMacintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMacintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMacintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMacintrmapFieldMacintrmapShift = 0
	RegisterMacintrmapFieldMacintrmapMask  = 0x1f
)

// GetMacintrmap core0_mac_intr_map
func (r *RegisterMacintrmapType) GetMacintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMacintrmapFieldMacintrmapMask) >> RegisterMacintrmapFieldMacintrmapShift)
}

// SetMacintrmap core0_mac_intr_map
func (r *RegisterMacintrmapType) SetMacintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMacintrmapFieldMacintrmapMask)|(uint32(value)<<RegisterMacintrmapFieldMacintrmapShift))
}

// RegisterMacnmimapType mac nmi_intr map register
type RegisterMacnmimapType uint32

func (r *RegisterMacnmimapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMacnmimapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMacnmimapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMacnmimapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMacnmimapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMacnmimapFieldMacnmimapShift = 0
	RegisterMacnmimapFieldMacnmimapMask  = 0x1f
)

// GetMacnmimap reg_core0_mac_nmi_map
func (r *RegisterMacnmimapType) GetMacnmimap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMacnmimapFieldMacnmimapMask) >> RegisterMacnmimapFieldMacnmimapShift)
}

// SetMacnmimap reg_core0_mac_nmi_map
func (r *RegisterMacnmimapType) SetMacnmimap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMacnmimapFieldMacnmimapMask)|(uint32(value)<<RegisterMacnmimapFieldMacnmimapShift))
}

// RegisterPwrintrmapType pwr intr map register
type RegisterPwrintrmapType uint32

func (r *RegisterPwrintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPwrintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPwrintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPwrintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPwrintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPwrintrmapFieldPwrintrmapShift = 0
	RegisterPwrintrmapFieldPwrintrmapMask  = 0x1f
)

// GetPwrintrmap reg_core0_pwr_intr_map
func (r *RegisterPwrintrmapType) GetPwrintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPwrintrmapFieldPwrintrmapMask) >> RegisterPwrintrmapFieldPwrintrmapShift)
}

// SetPwrintrmap reg_core0_pwr_intr_map
func (r *RegisterPwrintrmapType) SetPwrintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPwrintrmapFieldPwrintrmapMask)|(uint32(value)<<RegisterPwrintrmapFieldPwrintrmapShift))
}

// RegisterBbintmapType bb intr map register
type RegisterBbintmapType uint32

func (r *RegisterBbintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBbintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBbintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBbintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBbintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBbintmapFieldBbintmapShift = 0
	RegisterBbintmapFieldBbintmapMask  = 0x1f
)

// GetBbintmap reg_core0_bb_int_map
func (r *RegisterBbintmapType) GetBbintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBbintmapFieldBbintmapMask) >> RegisterBbintmapFieldBbintmapShift)
}

// SetBbintmap reg_core0_bb_int_map
func (r *RegisterBbintmapType) SetBbintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBbintmapFieldBbintmapMask)|(uint32(value)<<RegisterBbintmapFieldBbintmapShift))
}

// RegisterBtmacintmapType bt intr map register
type RegisterBtmacintmapType uint32

func (r *RegisterBtmacintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBtmacintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBtmacintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBtmacintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBtmacintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBtmacintmapFieldBtmacintmapShift = 0
	RegisterBtmacintmapFieldBtmacintmapMask  = 0x1f
)

// GetBtmacintmap reg_core0_bt_mac_int_map
func (r *RegisterBtmacintmapType) GetBtmacintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBtmacintmapFieldBtmacintmapMask) >> RegisterBtmacintmapFieldBtmacintmapShift)
}

// SetBtmacintmap reg_core0_bt_mac_int_map
func (r *RegisterBtmacintmapType) SetBtmacintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBtmacintmapFieldBtmacintmapMask)|(uint32(value)<<RegisterBtmacintmapFieldBtmacintmapShift))
}

// RegisterBtbbintmapType bb_bt intr map register
type RegisterBtbbintmapType uint32

func (r *RegisterBtbbintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBtbbintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBtbbintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBtbbintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBtbbintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBtbbintmapFieldBtbbintmapShift = 0
	RegisterBtbbintmapFieldBtbbintmapMask  = 0x1f
)

// GetBtbbintmap reg_core0_bt_bb_int_map
func (r *RegisterBtbbintmapType) GetBtbbintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBtbbintmapFieldBtbbintmapMask) >> RegisterBtbbintmapFieldBtbbintmapShift)
}

// SetBtbbintmap reg_core0_bt_bb_int_map
func (r *RegisterBtbbintmapType) SetBtbbintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBtbbintmapFieldBtbbintmapMask)|(uint32(value)<<RegisterBtbbintmapFieldBtbbintmapShift))
}

// RegisterBtbbnmimapType bb_bt_nmi intr map register
type RegisterBtbbnmimapType uint32

func (r *RegisterBtbbnmimapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBtbbnmimapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBtbbnmimapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBtbbnmimapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBtbbnmimapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBtbbnmimapFieldBtbbnmimapShift = 0
	RegisterBtbbnmimapFieldBtbbnmimapMask  = 0x1f
)

// GetBtbbnmimap reg_core0_bt_bb_nmi_map
func (r *RegisterBtbbnmimapType) GetBtbbnmimap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBtbbnmimapFieldBtbbnmimapMask) >> RegisterBtbbnmimapFieldBtbbnmimapShift)
}

// SetBtbbnmimap reg_core0_bt_bb_nmi_map
func (r *RegisterBtbbnmimapType) SetBtbbnmimap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBtbbnmimapFieldBtbbnmimapMask)|(uint32(value)<<RegisterBtbbnmimapFieldBtbbnmimapShift))
}

// RegisterRwbtirqmapType rwbt intr map register
type RegisterRwbtirqmapType uint32

func (r *RegisterRwbtirqmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRwbtirqmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRwbtirqmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRwbtirqmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRwbtirqmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRwbtirqmapFieldRwbtirqmapShift = 0
	RegisterRwbtirqmapFieldRwbtirqmapMask  = 0x1f
)

// GetRwbtirqmap reg_core0_rwbt_irq_map
func (r *RegisterRwbtirqmapType) GetRwbtirqmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRwbtirqmapFieldRwbtirqmapMask) >> RegisterRwbtirqmapFieldRwbtirqmapShift)
}

// SetRwbtirqmap reg_core0_rwbt_irq_map
func (r *RegisterRwbtirqmapType) SetRwbtirqmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRwbtirqmapFieldRwbtirqmapMask)|(uint32(value)<<RegisterRwbtirqmapFieldRwbtirqmapShift))
}

// RegisterRwbleirqmapType rwble intr map register
type RegisterRwbleirqmapType uint32

func (r *RegisterRwbleirqmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRwbleirqmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRwbleirqmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRwbleirqmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRwbleirqmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRwbleirqmapFieldRwbleirqmapShift = 0
	RegisterRwbleirqmapFieldRwbleirqmapMask  = 0x1f
)

// GetRwbleirqmap reg_core0_rwble_irq_map
func (r *RegisterRwbleirqmapType) GetRwbleirqmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRwbleirqmapFieldRwbleirqmapMask) >> RegisterRwbleirqmapFieldRwbleirqmapShift)
}

// SetRwbleirqmap reg_core0_rwble_irq_map
func (r *RegisterRwbleirqmapType) SetRwbleirqmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRwbleirqmapFieldRwbleirqmapMask)|(uint32(value)<<RegisterRwbleirqmapFieldRwbleirqmapShift))
}

// RegisterRwbtnmimapType rwbt_nmi intr map register
type RegisterRwbtnmimapType uint32

func (r *RegisterRwbtnmimapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRwbtnmimapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRwbtnmimapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRwbtnmimapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRwbtnmimapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRwbtnmimapFieldRwbtnmimapShift = 0
	RegisterRwbtnmimapFieldRwbtnmimapMask  = 0x1f
)

// GetRwbtnmimap reg_core0_rwbt_nmi_map
func (r *RegisterRwbtnmimapType) GetRwbtnmimap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRwbtnmimapFieldRwbtnmimapMask) >> RegisterRwbtnmimapFieldRwbtnmimapShift)
}

// SetRwbtnmimap reg_core0_rwbt_nmi_map
func (r *RegisterRwbtnmimapType) SetRwbtnmimap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRwbtnmimapFieldRwbtnmimapMask)|(uint32(value)<<RegisterRwbtnmimapFieldRwbtnmimapShift))
}

// RegisterRwblenmimapType rwble_nmi intr map register
type RegisterRwblenmimapType uint32

func (r *RegisterRwblenmimapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRwblenmimapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRwblenmimapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRwblenmimapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRwblenmimapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRwblenmimapFieldRwblenmimapShift = 0
	RegisterRwblenmimapFieldRwblenmimapMask  = 0x1f
)

// GetRwblenmimap reg_core0_rwble_nmi_map
func (r *RegisterRwblenmimapType) GetRwblenmimap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRwblenmimapFieldRwblenmimapMask) >> RegisterRwblenmimapFieldRwblenmimapShift)
}

// SetRwblenmimap reg_core0_rwble_nmi_map
func (r *RegisterRwblenmimapType) SetRwblenmimap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRwblenmimapFieldRwblenmimapMask)|(uint32(value)<<RegisterRwblenmimapFieldRwblenmimapShift))
}

// RegisterI2cmstintmapType i2c intr map register
type RegisterI2cmstintmapType uint32

func (r *RegisterI2cmstintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterI2cmstintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterI2cmstintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterI2cmstintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterI2cmstintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterI2cmstintmapFieldI2cmstintmapShift = 0
	RegisterI2cmstintmapFieldI2cmstintmapMask  = 0x1f
)

// GetI2cmstintmap reg_core0_i2c_mst_int_map
func (r *RegisterI2cmstintmapType) GetI2cmstintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterI2cmstintmapFieldI2cmstintmapMask) >> RegisterI2cmstintmapFieldI2cmstintmapShift)
}

// SetI2cmstintmap reg_core0_i2c_mst_int_map
func (r *RegisterI2cmstintmapType) SetI2cmstintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterI2cmstintmapFieldI2cmstintmapMask)|(uint32(value)<<RegisterI2cmstintmapFieldI2cmstintmapShift))
}

// RegisterSlc0intrmapType slc0 intr map register
type RegisterSlc0intrmapType uint32

func (r *RegisterSlc0intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSlc0intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSlc0intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSlc0intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSlc0intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSlc0intrmapFieldSlc0intrmapShift = 0
	RegisterSlc0intrmapFieldSlc0intrmapMask  = 0x1f
)

// GetSlc0intrmap reg_core0_slc0_intr_map
func (r *RegisterSlc0intrmapType) GetSlc0intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSlc0intrmapFieldSlc0intrmapMask) >> RegisterSlc0intrmapFieldSlc0intrmapShift)
}

// SetSlc0intrmap reg_core0_slc0_intr_map
func (r *RegisterSlc0intrmapType) SetSlc0intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlc0intrmapFieldSlc0intrmapMask)|(uint32(value)<<RegisterSlc0intrmapFieldSlc0intrmapShift))
}

// RegisterSlc1intrmapType slc1 intr map register
type RegisterSlc1intrmapType uint32

func (r *RegisterSlc1intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSlc1intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSlc1intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSlc1intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSlc1intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSlc1intrmapFieldSlc1intrmapShift = 0
	RegisterSlc1intrmapFieldSlc1intrmapMask  = 0x1f
)

// GetSlc1intrmap reg_core0_slc1_intr_map
func (r *RegisterSlc1intrmapType) GetSlc1intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSlc1intrmapFieldSlc1intrmapMask) >> RegisterSlc1intrmapFieldSlc1intrmapShift)
}

// SetSlc1intrmap reg_core0_slc1_intr_map
func (r *RegisterSlc1intrmapType) SetSlc1intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlc1intrmapFieldSlc1intrmapMask)|(uint32(value)<<RegisterSlc1intrmapFieldSlc1intrmapShift))
}

// RegisterApbctrlintrmapType apb_ctrl intr map register
type RegisterApbctrlintrmapType uint32

func (r *RegisterApbctrlintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApbctrlintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApbctrlintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApbctrlintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApbctrlintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApbctrlintrmapFieldApbctrlintrmapShift = 0
	RegisterApbctrlintrmapFieldApbctrlintrmapMask  = 0x1f
)

// GetApbctrlintrmap reg_core0_apb_ctrl_intr_map
func (r *RegisterApbctrlintrmapType) GetApbctrlintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApbctrlintrmapFieldApbctrlintrmapMask) >> RegisterApbctrlintrmapFieldApbctrlintrmapShift)
}

// SetApbctrlintrmap reg_core0_apb_ctrl_intr_map
func (r *RegisterApbctrlintrmapType) SetApbctrlintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApbctrlintrmapFieldApbctrlintrmapMask)|(uint32(value)<<RegisterApbctrlintrmapFieldApbctrlintrmapShift))
}

// RegisterUhci0intrmapType uchi0 intr map register
type RegisterUhci0intrmapType uint32

func (r *RegisterUhci0intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUhci0intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUhci0intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUhci0intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUhci0intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUhci0intrmapFieldUhci0intrmapShift = 0
	RegisterUhci0intrmapFieldUhci0intrmapMask  = 0x1f
)

// GetUhci0intrmap reg_core0_uhci0_intr_map
func (r *RegisterUhci0intrmapType) GetUhci0intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUhci0intrmapFieldUhci0intrmapMask) >> RegisterUhci0intrmapFieldUhci0intrmapShift)
}

// SetUhci0intrmap reg_core0_uhci0_intr_map
func (r *RegisterUhci0intrmapType) SetUhci0intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUhci0intrmapFieldUhci0intrmapMask)|(uint32(value)<<RegisterUhci0intrmapFieldUhci0intrmapShift))
}

// RegisterGpiointerruptpromapType gpio intr map register
type RegisterGpiointerruptpromapType uint32

func (r *RegisterGpiointerruptpromapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpiointerruptpromapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpiointerruptpromapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpiointerruptpromapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpiointerruptpromapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpiointerruptpromapFieldGpiointerruptpromapShift = 0
	RegisterGpiointerruptpromapFieldGpiointerruptpromapMask  = 0x1f
)

// GetGpiointerruptpromap reg_core0_gpio_interrupt_pro_map
func (r *RegisterGpiointerruptpromapType) GetGpiointerruptpromap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpiointerruptpromapFieldGpiointerruptpromapMask) >> RegisterGpiointerruptpromapFieldGpiointerruptpromapShift)
}

// SetGpiointerruptpromap reg_core0_gpio_interrupt_pro_map
func (r *RegisterGpiointerruptpromapType) SetGpiointerruptpromap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiointerruptpromapFieldGpiointerruptpromapMask)|(uint32(value)<<RegisterGpiointerruptpromapFieldGpiointerruptpromapShift))
}

// RegisterGpiointerruptpronmimapType gpio_pro intr map register
type RegisterGpiointerruptpronmimapType uint32

func (r *RegisterGpiointerruptpronmimapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpiointerruptpronmimapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpiointerruptpronmimapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpiointerruptpronmimapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpiointerruptpronmimapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpiointerruptpronmimapFieldGpiointerruptpronmimapShift = 0
	RegisterGpiointerruptpronmimapFieldGpiointerruptpronmimapMask  = 0x1f
)

// GetGpiointerruptpronmimap reg_core0_gpio_interrupt_pro_nmi_map
func (r *RegisterGpiointerruptpronmimapType) GetGpiointerruptpronmimap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpiointerruptpronmimapFieldGpiointerruptpronmimapMask) >> RegisterGpiointerruptpronmimapFieldGpiointerruptpronmimapShift)
}

// SetGpiointerruptpronmimap reg_core0_gpio_interrupt_pro_nmi_map
func (r *RegisterGpiointerruptpronmimapType) SetGpiointerruptpronmimap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiointerruptpronmimapFieldGpiointerruptpronmimapMask)|(uint32(value)<<RegisterGpiointerruptpronmimapFieldGpiointerruptpronmimapShift))
}

// RegisterSpiintr1mapType gpio_pro_nmi intr map register
type RegisterSpiintr1mapType uint32

func (r *RegisterSpiintr1mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpiintr1mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpiintr1mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpiintr1mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpiintr1mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpiintr1mapFieldSpiintr1mapShift = 0
	RegisterSpiintr1mapFieldSpiintr1mapMask  = 0x1f
)

// GetSpiintr1map reg_core0_spi_intr_1_map
func (r *RegisterSpiintr1mapType) GetSpiintr1map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpiintr1mapFieldSpiintr1mapMask) >> RegisterSpiintr1mapFieldSpiintr1mapShift)
}

// SetSpiintr1map reg_core0_spi_intr_1_map
func (r *RegisterSpiintr1mapType) SetSpiintr1map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpiintr1mapFieldSpiintr1mapMask)|(uint32(value)<<RegisterSpiintr1mapFieldSpiintr1mapShift))
}

// RegisterSpiintr2mapType spi1 intr map register
type RegisterSpiintr2mapType uint32

func (r *RegisterSpiintr2mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpiintr2mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpiintr2mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpiintr2mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpiintr2mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpiintr2mapFieldSpiintr2mapShift = 0
	RegisterSpiintr2mapFieldSpiintr2mapMask  = 0x1f
)

// GetSpiintr2map reg_core0_spi_intr_2_map
func (r *RegisterSpiintr2mapType) GetSpiintr2map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpiintr2mapFieldSpiintr2mapMask) >> RegisterSpiintr2mapFieldSpiintr2mapShift)
}

// SetSpiintr2map reg_core0_spi_intr_2_map
func (r *RegisterSpiintr2mapType) SetSpiintr2map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpiintr2mapFieldSpiintr2mapMask)|(uint32(value)<<RegisterSpiintr2mapFieldSpiintr2mapShift))
}

// RegisterI2s1intmapType spi2 intr map register
type RegisterI2s1intmapType uint32

func (r *RegisterI2s1intmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterI2s1intmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterI2s1intmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterI2s1intmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterI2s1intmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterI2s1intmapFieldI2s1intmapShift = 0
	RegisterI2s1intmapFieldI2s1intmapMask  = 0x1f
)

// GetI2s1intmap reg_core0_i2s1_int_map
func (r *RegisterI2s1intmapType) GetI2s1intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterI2s1intmapFieldI2s1intmapMask) >> RegisterI2s1intmapFieldI2s1intmapShift)
}

// SetI2s1intmap reg_core0_i2s1_int_map
func (r *RegisterI2s1intmapType) SetI2s1intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterI2s1intmapFieldI2s1intmapMask)|(uint32(value)<<RegisterI2s1intmapFieldI2s1intmapShift))
}

// RegisterUartintrmapType i2s1 intr map register
type RegisterUartintrmapType uint32

func (r *RegisterUartintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUartintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUartintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUartintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUartintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUartintrmapFieldUartintrmapShift = 0
	RegisterUartintrmapFieldUartintrmapMask  = 0x1f
)

// GetUartintrmap reg_core0_uart_intr_map
func (r *RegisterUartintrmapType) GetUartintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUartintrmapFieldUartintrmapMask) >> RegisterUartintrmapFieldUartintrmapShift)
}

// SetUartintrmap reg_core0_uart_intr_map
func (r *RegisterUartintrmapType) SetUartintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUartintrmapFieldUartintrmapMask)|(uint32(value)<<RegisterUartintrmapFieldUartintrmapShift))
}

// RegisterUart1intrmapType uart1 intr map register
type RegisterUart1intrmapType uint32

func (r *RegisterUart1intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUart1intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUart1intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUart1intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUart1intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUart1intrmapFieldUart1intrmapShift = 0
	RegisterUart1intrmapFieldUart1intrmapMask  = 0x1f
)

// GetUart1intrmap reg_core0_uart1_intr_map
func (r *RegisterUart1intrmapType) GetUart1intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUart1intrmapFieldUart1intrmapMask) >> RegisterUart1intrmapFieldUart1intrmapShift)
}

// SetUart1intrmap reg_core0_uart1_intr_map
func (r *RegisterUart1intrmapType) SetUart1intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUart1intrmapFieldUart1intrmapMask)|(uint32(value)<<RegisterUart1intrmapFieldUart1intrmapShift))
}

// RegisterLedcintmapType ledc intr map register
type RegisterLedcintmapType uint32

func (r *RegisterLedcintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLedcintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLedcintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLedcintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLedcintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLedcintmapFieldLedcintmapShift = 0
	RegisterLedcintmapFieldLedcintmapMask  = 0x1f
)

// GetLedcintmap reg_core0_ledc_int_map
func (r *RegisterLedcintmapType) GetLedcintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLedcintmapFieldLedcintmapMask) >> RegisterLedcintmapFieldLedcintmapShift)
}

// SetLedcintmap reg_core0_ledc_int_map
func (r *RegisterLedcintmapType) SetLedcintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLedcintmapFieldLedcintmapMask)|(uint32(value)<<RegisterLedcintmapFieldLedcintmapShift))
}

// RegisterEfuseintmapType efuse intr map register
type RegisterEfuseintmapType uint32

func (r *RegisterEfuseintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEfuseintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEfuseintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEfuseintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEfuseintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEfuseintmapFieldEfuseintmapShift = 0
	RegisterEfuseintmapFieldEfuseintmapMask  = 0x1f
)

// GetEfuseintmap reg_core0_efuse_int_map
func (r *RegisterEfuseintmapType) GetEfuseintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEfuseintmapFieldEfuseintmapMask) >> RegisterEfuseintmapFieldEfuseintmapShift)
}

// SetEfuseintmap reg_core0_efuse_int_map
func (r *RegisterEfuseintmapType) SetEfuseintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEfuseintmapFieldEfuseintmapMask)|(uint32(value)<<RegisterEfuseintmapFieldEfuseintmapShift))
}

// RegisterCanintmapType can intr map register
type RegisterCanintmapType uint32

func (r *RegisterCanintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCanintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCanintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCanintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCanintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCanintmapFieldCanintmapShift = 0
	RegisterCanintmapFieldCanintmapMask  = 0x1f
)

// GetCanintmap reg_core0_can_int_map
func (r *RegisterCanintmapType) GetCanintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCanintmapFieldCanintmapMask) >> RegisterCanintmapFieldCanintmapShift)
}

// SetCanintmap reg_core0_can_int_map
func (r *RegisterCanintmapType) SetCanintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCanintmapFieldCanintmapMask)|(uint32(value)<<RegisterCanintmapFieldCanintmapShift))
}

// RegisterUsbintrmapType usb intr map register
type RegisterUsbintrmapType uint32

func (r *RegisterUsbintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsbintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsbintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsbintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsbintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsbintrmapFieldUsbintrmapShift = 0
	RegisterUsbintrmapFieldUsbintrmapMask  = 0x1f
)

// GetUsbintrmap reg_core0_usb_intr_map
func (r *RegisterUsbintrmapType) GetUsbintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUsbintrmapFieldUsbintrmapMask) >> RegisterUsbintrmapFieldUsbintrmapShift)
}

// SetUsbintrmap reg_core0_usb_intr_map
func (r *RegisterUsbintrmapType) SetUsbintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUsbintrmapFieldUsbintrmapMask)|(uint32(value)<<RegisterUsbintrmapFieldUsbintrmapShift))
}

// RegisterRtccoreintrmapType rtc intr map register
type RegisterRtccoreintrmapType uint32

func (r *RegisterRtccoreintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRtccoreintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRtccoreintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRtccoreintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRtccoreintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRtccoreintrmapFieldRtccoreintrmapShift = 0
	RegisterRtccoreintrmapFieldRtccoreintrmapMask  = 0x1f
)

// GetRtccoreintrmap reg_core0_rtc_core_intr_map
func (r *RegisterRtccoreintrmapType) GetRtccoreintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtccoreintrmapFieldRtccoreintrmapMask) >> RegisterRtccoreintrmapFieldRtccoreintrmapShift)
}

// SetRtccoreintrmap reg_core0_rtc_core_intr_map
func (r *RegisterRtccoreintrmapType) SetRtccoreintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtccoreintrmapFieldRtccoreintrmapMask)|(uint32(value)<<RegisterRtccoreintrmapFieldRtccoreintrmapShift))
}

// RegisterRmtintrmapType rmt intr map register
type RegisterRmtintrmapType uint32

func (r *RegisterRmtintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRmtintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRmtintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRmtintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRmtintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRmtintrmapFieldRmtintrmapShift = 0
	RegisterRmtintrmapFieldRmtintrmapMask  = 0x1f
)

// GetRmtintrmap reg_core0_rmt_intr_map
func (r *RegisterRmtintrmapType) GetRmtintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRmtintrmapFieldRmtintrmapMask) >> RegisterRmtintrmapFieldRmtintrmapShift)
}

// SetRmtintrmap reg_core0_rmt_intr_map
func (r *RegisterRmtintrmapType) SetRmtintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRmtintrmapFieldRmtintrmapMask)|(uint32(value)<<RegisterRmtintrmapFieldRmtintrmapShift))
}

// RegisterI2cext0intrmapType i2c intr map register
type RegisterI2cext0intrmapType uint32

func (r *RegisterI2cext0intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterI2cext0intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterI2cext0intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterI2cext0intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterI2cext0intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterI2cext0intrmapFieldI2cext0intrmapShift = 0
	RegisterI2cext0intrmapFieldI2cext0intrmapMask  = 0x1f
)

// GetI2cext0intrmap reg_core0_i2c_ext0_intr_map
func (r *RegisterI2cext0intrmapType) GetI2cext0intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterI2cext0intrmapFieldI2cext0intrmapMask) >> RegisterI2cext0intrmapFieldI2cext0intrmapShift)
}

// SetI2cext0intrmap reg_core0_i2c_ext0_intr_map
func (r *RegisterI2cext0intrmapType) SetI2cext0intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterI2cext0intrmapFieldI2cext0intrmapMask)|(uint32(value)<<RegisterI2cext0intrmapFieldI2cext0intrmapShift))
}

// RegisterTimerint1mapType timer1 intr map register
type RegisterTimerint1mapType uint32

func (r *RegisterTimerint1mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimerint1mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimerint1mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimerint1mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimerint1mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimerint1mapFieldTimerint1mapShift = 0
	RegisterTimerint1mapFieldTimerint1mapMask  = 0x1f
)

// GetTimerint1map reg_core0_timer_int1_map
func (r *RegisterTimerint1mapType) GetTimerint1map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimerint1mapFieldTimerint1mapMask) >> RegisterTimerint1mapFieldTimerint1mapShift)
}

// SetTimerint1map reg_core0_timer_int1_map
func (r *RegisterTimerint1mapType) SetTimerint1map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimerint1mapFieldTimerint1mapMask)|(uint32(value)<<RegisterTimerint1mapFieldTimerint1mapShift))
}

// RegisterTimerint2mapType timer2 intr map register
type RegisterTimerint2mapType uint32

func (r *RegisterTimerint2mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimerint2mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimerint2mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimerint2mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimerint2mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimerint2mapFieldTimerint2mapShift = 0
	RegisterTimerint2mapFieldTimerint2mapMask  = 0x1f
)

// GetTimerint2map reg_core0_timer_int2_map
func (r *RegisterTimerint2mapType) GetTimerint2map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimerint2mapFieldTimerint2mapMask) >> RegisterTimerint2mapFieldTimerint2mapShift)
}

// SetTimerint2map reg_core0_timer_int2_map
func (r *RegisterTimerint2mapType) SetTimerint2map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimerint2mapFieldTimerint2mapMask)|(uint32(value)<<RegisterTimerint2mapFieldTimerint2mapShift))
}

// RegisterTgt0intmapType tg to intr map register
type RegisterTgt0intmapType uint32

func (r *RegisterTgt0intmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTgt0intmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTgt0intmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTgt0intmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTgt0intmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTgt0intmapFieldTgt0intmapShift = 0
	RegisterTgt0intmapFieldTgt0intmapMask  = 0x1f
)

// GetTgt0intmap reg_core0_tg_t0_int_map
func (r *RegisterTgt0intmapType) GetTgt0intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTgt0intmapFieldTgt0intmapMask) >> RegisterTgt0intmapFieldTgt0intmapShift)
}

// SetTgt0intmap reg_core0_tg_t0_int_map
func (r *RegisterTgt0intmapType) SetTgt0intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTgt0intmapFieldTgt0intmapMask)|(uint32(value)<<RegisterTgt0intmapFieldTgt0intmapShift))
}

// RegisterTgwdtintmapType tg wdt intr map register
type RegisterTgwdtintmapType uint32

func (r *RegisterTgwdtintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTgwdtintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTgwdtintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTgwdtintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTgwdtintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTgwdtintmapFieldTgwdtintmapShift = 0
	RegisterTgwdtintmapFieldTgwdtintmapMask  = 0x1f
)

// GetTgwdtintmap reg_core0_tg_wdt_int_map
func (r *RegisterTgwdtintmapType) GetTgwdtintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTgwdtintmapFieldTgwdtintmapMask) >> RegisterTgwdtintmapFieldTgwdtintmapShift)
}

// SetTgwdtintmap reg_core0_tg_wdt_int_map
func (r *RegisterTgwdtintmapType) SetTgwdtintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTgwdtintmapFieldTgwdtintmapMask)|(uint32(value)<<RegisterTgwdtintmapFieldTgwdtintmapShift))
}

// RegisterTg1t0intmapType tg1 to intr map register
type RegisterTg1t0intmapType uint32

func (r *RegisterTg1t0intmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTg1t0intmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTg1t0intmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTg1t0intmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTg1t0intmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTg1t0intmapFieldTg1t0intmapShift = 0
	RegisterTg1t0intmapFieldTg1t0intmapMask  = 0x1f
)

// GetTg1t0intmap reg_core0_tg1_t0_int_map
func (r *RegisterTg1t0intmapType) GetTg1t0intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTg1t0intmapFieldTg1t0intmapMask) >> RegisterTg1t0intmapFieldTg1t0intmapShift)
}

// SetTg1t0intmap reg_core0_tg1_t0_int_map
func (r *RegisterTg1t0intmapType) SetTg1t0intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTg1t0intmapFieldTg1t0intmapMask)|(uint32(value)<<RegisterTg1t0intmapFieldTg1t0intmapShift))
}

// RegisterTg1wdtintmapType tg1 wdt intr map register
type RegisterTg1wdtintmapType uint32

func (r *RegisterTg1wdtintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTg1wdtintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTg1wdtintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTg1wdtintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTg1wdtintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTg1wdtintmapFieldTg1wdtintmapShift = 0
	RegisterTg1wdtintmapFieldTg1wdtintmapMask  = 0x1f
)

// GetTg1wdtintmap reg_core0_tg1_wdt_int_map
func (r *RegisterTg1wdtintmapType) GetTg1wdtintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTg1wdtintmapFieldTg1wdtintmapMask) >> RegisterTg1wdtintmapFieldTg1wdtintmapShift)
}

// SetTg1wdtintmap reg_core0_tg1_wdt_int_map
func (r *RegisterTg1wdtintmapType) SetTg1wdtintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTg1wdtintmapFieldTg1wdtintmapMask)|(uint32(value)<<RegisterTg1wdtintmapFieldTg1wdtintmapShift))
}

// RegisterCacheiaintmapType cache ia intr map register
type RegisterCacheiaintmapType uint32

func (r *RegisterCacheiaintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCacheiaintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCacheiaintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCacheiaintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCacheiaintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCacheiaintmapFieldCacheiaintmapShift = 0
	RegisterCacheiaintmapFieldCacheiaintmapMask  = 0x1f
)

// GetCacheiaintmap reg_core0_cache_ia_int_map
func (r *RegisterCacheiaintmapType) GetCacheiaintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCacheiaintmapFieldCacheiaintmapMask) >> RegisterCacheiaintmapFieldCacheiaintmapShift)
}

// SetCacheiaintmap reg_core0_cache_ia_int_map
func (r *RegisterCacheiaintmapType) SetCacheiaintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCacheiaintmapFieldCacheiaintmapMask)|(uint32(value)<<RegisterCacheiaintmapFieldCacheiaintmapShift))
}

// RegisterSystimertarget0intmapType systimer intr map register
type RegisterSystimertarget0intmapType uint32

func (r *RegisterSystimertarget0intmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSystimertarget0intmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSystimertarget0intmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSystimertarget0intmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSystimertarget0intmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSystimertarget0intmapFieldSystimertarget0intmapShift = 0
	RegisterSystimertarget0intmapFieldSystimertarget0intmapMask  = 0x1f
)

// GetSystimertarget0intmap reg_core0_systimer_target0_int_map
func (r *RegisterSystimertarget0intmapType) GetSystimertarget0intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSystimertarget0intmapFieldSystimertarget0intmapMask) >> RegisterSystimertarget0intmapFieldSystimertarget0intmapShift)
}

// SetSystimertarget0intmap reg_core0_systimer_target0_int_map
func (r *RegisterSystimertarget0intmapType) SetSystimertarget0intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSystimertarget0intmapFieldSystimertarget0intmapMask)|(uint32(value)<<RegisterSystimertarget0intmapFieldSystimertarget0intmapShift))
}

// RegisterSystimertarget1intmapType systimer target1 intr map register
type RegisterSystimertarget1intmapType uint32

func (r *RegisterSystimertarget1intmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSystimertarget1intmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSystimertarget1intmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSystimertarget1intmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSystimertarget1intmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSystimertarget1intmapFieldSystimertarget1intmapShift = 0
	RegisterSystimertarget1intmapFieldSystimertarget1intmapMask  = 0x1f
)

// GetSystimertarget1intmap reg_core0_systimer_target1_int_map
func (r *RegisterSystimertarget1intmapType) GetSystimertarget1intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSystimertarget1intmapFieldSystimertarget1intmapMask) >> RegisterSystimertarget1intmapFieldSystimertarget1intmapShift)
}

// SetSystimertarget1intmap reg_core0_systimer_target1_int_map
func (r *RegisterSystimertarget1intmapType) SetSystimertarget1intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSystimertarget1intmapFieldSystimertarget1intmapMask)|(uint32(value)<<RegisterSystimertarget1intmapFieldSystimertarget1intmapShift))
}

// RegisterSystimertarget2intmapType systimer target2 intr map register
type RegisterSystimertarget2intmapType uint32

func (r *RegisterSystimertarget2intmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSystimertarget2intmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSystimertarget2intmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSystimertarget2intmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSystimertarget2intmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSystimertarget2intmapFieldSystimertarget2intmapShift = 0
	RegisterSystimertarget2intmapFieldSystimertarget2intmapMask  = 0x1f
)

// GetSystimertarget2intmap reg_core0_systimer_target2_int_map
func (r *RegisterSystimertarget2intmapType) GetSystimertarget2intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSystimertarget2intmapFieldSystimertarget2intmapMask) >> RegisterSystimertarget2intmapFieldSystimertarget2intmapShift)
}

// SetSystimertarget2intmap reg_core0_systimer_target2_int_map
func (r *RegisterSystimertarget2intmapType) SetSystimertarget2intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSystimertarget2intmapFieldSystimertarget2intmapMask)|(uint32(value)<<RegisterSystimertarget2intmapFieldSystimertarget2intmapShift))
}

// RegisterSpimemrejectintrmapType spi mem reject intr map register
type RegisterSpimemrejectintrmapType uint32

func (r *RegisterSpimemrejectintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpimemrejectintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpimemrejectintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpimemrejectintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpimemrejectintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpimemrejectintrmapFieldSpimemrejectintrmapShift = 0
	RegisterSpimemrejectintrmapFieldSpimemrejectintrmapMask  = 0x1f
)

// GetSpimemrejectintrmap reg_core0_spi_mem_reject_intr_map
func (r *RegisterSpimemrejectintrmapType) GetSpimemrejectintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpimemrejectintrmapFieldSpimemrejectintrmapMask) >> RegisterSpimemrejectintrmapFieldSpimemrejectintrmapShift)
}

// SetSpimemrejectintrmap reg_core0_spi_mem_reject_intr_map
func (r *RegisterSpimemrejectintrmapType) SetSpimemrejectintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpimemrejectintrmapFieldSpimemrejectintrmapMask)|(uint32(value)<<RegisterSpimemrejectintrmapFieldSpimemrejectintrmapShift))
}

// RegisterIcachepreloadintmapType icache perload intr map register
type RegisterIcachepreloadintmapType uint32

func (r *RegisterIcachepreloadintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcachepreloadintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcachepreloadintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcachepreloadintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcachepreloadintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcachepreloadintmapFieldIcachepreloadintmapShift = 0
	RegisterIcachepreloadintmapFieldIcachepreloadintmapMask  = 0x1f
)

// GetIcachepreloadintmap reg_core0_icache_preload_int_map
func (r *RegisterIcachepreloadintmapType) GetIcachepreloadintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIcachepreloadintmapFieldIcachepreloadintmapMask) >> RegisterIcachepreloadintmapFieldIcachepreloadintmapShift)
}

// SetIcachepreloadintmap reg_core0_icache_preload_int_map
func (r *RegisterIcachepreloadintmapType) SetIcachepreloadintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcachepreloadintmapFieldIcachepreloadintmapMask)|(uint32(value)<<RegisterIcachepreloadintmapFieldIcachepreloadintmapShift))
}

// RegisterIcachesyncintmapType icache sync intr map register
type RegisterIcachesyncintmapType uint32

func (r *RegisterIcachesyncintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcachesyncintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIcachesyncintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIcachesyncintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIcachesyncintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcachesyncintmapFieldIcachesyncintmapShift = 0
	RegisterIcachesyncintmapFieldIcachesyncintmapMask  = 0x1f
)

// GetIcachesyncintmap reg_core0_icache_sync_int_map
func (r *RegisterIcachesyncintmapType) GetIcachesyncintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIcachesyncintmapFieldIcachesyncintmapMask) >> RegisterIcachesyncintmapFieldIcachesyncintmapShift)
}

// SetIcachesyncintmap reg_core0_icache_sync_int_map
func (r *RegisterIcachesyncintmapType) SetIcachesyncintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcachesyncintmapFieldIcachesyncintmapMask)|(uint32(value)<<RegisterIcachesyncintmapFieldIcachesyncintmapShift))
}

// RegisterApbadcintmapType adc intr map register
type RegisterApbadcintmapType uint32

func (r *RegisterApbadcintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApbadcintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApbadcintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApbadcintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApbadcintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApbadcintmapFieldApbadcintmapShift = 0
	RegisterApbadcintmapFieldApbadcintmapMask  = 0x1f
)

// GetApbadcintmap reg_core0_apb_adc_int_map
func (r *RegisterApbadcintmapType) GetApbadcintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApbadcintmapFieldApbadcintmapMask) >> RegisterApbadcintmapFieldApbadcintmapShift)
}

// SetApbadcintmap reg_core0_apb_adc_int_map
func (r *RegisterApbadcintmapType) SetApbadcintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApbadcintmapFieldApbadcintmapMask)|(uint32(value)<<RegisterApbadcintmapFieldApbadcintmapShift))
}

// RegisterDmach0intmapType dma ch0 intr map register
type RegisterDmach0intmapType uint32

func (r *RegisterDmach0intmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmach0intmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmach0intmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmach0intmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmach0intmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmach0intmapFieldDmach0intmapShift = 0
	RegisterDmach0intmapFieldDmach0intmapMask  = 0x1f
)

// GetDmach0intmap reg_core0_dma_ch0_int_map
func (r *RegisterDmach0intmapType) GetDmach0intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmach0intmapFieldDmach0intmapMask) >> RegisterDmach0intmapFieldDmach0intmapShift)
}

// SetDmach0intmap reg_core0_dma_ch0_int_map
func (r *RegisterDmach0intmapType) SetDmach0intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmach0intmapFieldDmach0intmapMask)|(uint32(value)<<RegisterDmach0intmapFieldDmach0intmapShift))
}

// RegisterDmach1intmapType dma ch1 intr map register
type RegisterDmach1intmapType uint32

func (r *RegisterDmach1intmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmach1intmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmach1intmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmach1intmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmach1intmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmach1intmapFieldDmach1intmapShift = 0
	RegisterDmach1intmapFieldDmach1intmapMask  = 0x1f
)

// GetDmach1intmap reg_core0_dma_ch1_int_map
func (r *RegisterDmach1intmapType) GetDmach1intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmach1intmapFieldDmach1intmapMask) >> RegisterDmach1intmapFieldDmach1intmapShift)
}

// SetDmach1intmap reg_core0_dma_ch1_int_map
func (r *RegisterDmach1intmapType) SetDmach1intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmach1intmapFieldDmach1intmapMask)|(uint32(value)<<RegisterDmach1intmapFieldDmach1intmapShift))
}

// RegisterDmach2intmapType dma ch2 intr map register
type RegisterDmach2intmapType uint32

func (r *RegisterDmach2intmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmach2intmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmach2intmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmach2intmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmach2intmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmach2intmapFieldDmach2intmapShift = 0
	RegisterDmach2intmapFieldDmach2intmapMask  = 0x1f
)

// GetDmach2intmap reg_core0_dma_ch2_int_map
func (r *RegisterDmach2intmapType) GetDmach2intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmach2intmapFieldDmach2intmapMask) >> RegisterDmach2intmapFieldDmach2intmapShift)
}

// SetDmach2intmap reg_core0_dma_ch2_int_map
func (r *RegisterDmach2intmapType) SetDmach2intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmach2intmapFieldDmach2intmapMask)|(uint32(value)<<RegisterDmach2intmapFieldDmach2intmapShift))
}

// RegisterRsaintmapType rsa intr map register
type RegisterRsaintmapType uint32

func (r *RegisterRsaintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRsaintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRsaintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRsaintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRsaintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRsaintmapFieldRsaintmapShift = 0
	RegisterRsaintmapFieldRsaintmapMask  = 0x1f
)

// GetRsaintmap reg_core0_rsa_int_map
func (r *RegisterRsaintmapType) GetRsaintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRsaintmapFieldRsaintmapMask) >> RegisterRsaintmapFieldRsaintmapShift)
}

// SetRsaintmap reg_core0_rsa_int_map
func (r *RegisterRsaintmapType) SetRsaintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRsaintmapFieldRsaintmapMask)|(uint32(value)<<RegisterRsaintmapFieldRsaintmapShift))
}

// RegisterAesintmapType aes intr map register
type RegisterAesintmapType uint32

func (r *RegisterAesintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAesintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAesintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAesintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAesintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAesintmapFieldAesintmapShift = 0
	RegisterAesintmapFieldAesintmapMask  = 0x1f
)

// GetAesintmap reg_core0_aes_int_map
func (r *RegisterAesintmapType) GetAesintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAesintmapFieldAesintmapMask) >> RegisterAesintmapFieldAesintmapShift)
}

// SetAesintmap reg_core0_aes_int_map
func (r *RegisterAesintmapType) SetAesintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAesintmapFieldAesintmapMask)|(uint32(value)<<RegisterAesintmapFieldAesintmapShift))
}

// RegisterShaintmapType sha intr map register
type RegisterShaintmapType uint32

func (r *RegisterShaintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShaintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShaintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShaintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShaintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShaintmapFieldShaintmapShift = 0
	RegisterShaintmapFieldShaintmapMask  = 0x1f
)

// GetShaintmap reg_core0_sha_int_map
func (r *RegisterShaintmapType) GetShaintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShaintmapFieldShaintmapMask) >> RegisterShaintmapFieldShaintmapShift)
}

// SetShaintmap reg_core0_sha_int_map
func (r *RegisterShaintmapType) SetShaintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShaintmapFieldShaintmapMask)|(uint32(value)<<RegisterShaintmapFieldShaintmapShift))
}

// RegisterCpuintrfromcpu0mapType cpu from cpu 0 intr map register
type RegisterCpuintrfromcpu0mapType uint32

func (r *RegisterCpuintrfromcpu0mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintrfromcpu0mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintrfromcpu0mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintrfromcpu0mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintrfromcpu0mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintrfromcpu0mapFieldCpuintrfromcpu0mapShift = 0
	RegisterCpuintrfromcpu0mapFieldCpuintrfromcpu0mapMask  = 0x1f
)

// GetCpuintrfromcpu0map reg_core0_cpu_intr_from_cpu_0_map
func (r *RegisterCpuintrfromcpu0mapType) GetCpuintrfromcpu0map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintrfromcpu0mapFieldCpuintrfromcpu0mapMask) >> RegisterCpuintrfromcpu0mapFieldCpuintrfromcpu0mapShift)
}

// SetCpuintrfromcpu0map reg_core0_cpu_intr_from_cpu_0_map
func (r *RegisterCpuintrfromcpu0mapType) SetCpuintrfromcpu0map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintrfromcpu0mapFieldCpuintrfromcpu0mapMask)|(uint32(value)<<RegisterCpuintrfromcpu0mapFieldCpuintrfromcpu0mapShift))
}

// RegisterCpuintrfromcpu1mapType cpu from cpu 0 intr map register
type RegisterCpuintrfromcpu1mapType uint32

func (r *RegisterCpuintrfromcpu1mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintrfromcpu1mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintrfromcpu1mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintrfromcpu1mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintrfromcpu1mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintrfromcpu1mapFieldCpuintrfromcpu1mapShift = 0
	RegisterCpuintrfromcpu1mapFieldCpuintrfromcpu1mapMask  = 0x1f
)

// GetCpuintrfromcpu1map reg_core0_cpu_intr_from_cpu_1_map
func (r *RegisterCpuintrfromcpu1mapType) GetCpuintrfromcpu1map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintrfromcpu1mapFieldCpuintrfromcpu1mapMask) >> RegisterCpuintrfromcpu1mapFieldCpuintrfromcpu1mapShift)
}

// SetCpuintrfromcpu1map reg_core0_cpu_intr_from_cpu_1_map
func (r *RegisterCpuintrfromcpu1mapType) SetCpuintrfromcpu1map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintrfromcpu1mapFieldCpuintrfromcpu1mapMask)|(uint32(value)<<RegisterCpuintrfromcpu1mapFieldCpuintrfromcpu1mapShift))
}

// RegisterCpuintrfromcpu2mapType cpu from cpu 1 intr map register
type RegisterCpuintrfromcpu2mapType uint32

func (r *RegisterCpuintrfromcpu2mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintrfromcpu2mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintrfromcpu2mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintrfromcpu2mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintrfromcpu2mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintrfromcpu2mapFieldCpuintrfromcpu2mapShift = 0
	RegisterCpuintrfromcpu2mapFieldCpuintrfromcpu2mapMask  = 0x1f
)

// GetCpuintrfromcpu2map reg_core0_cpu_intr_from_cpu_2_map
func (r *RegisterCpuintrfromcpu2mapType) GetCpuintrfromcpu2map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintrfromcpu2mapFieldCpuintrfromcpu2mapMask) >> RegisterCpuintrfromcpu2mapFieldCpuintrfromcpu2mapShift)
}

// SetCpuintrfromcpu2map reg_core0_cpu_intr_from_cpu_2_map
func (r *RegisterCpuintrfromcpu2mapType) SetCpuintrfromcpu2map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintrfromcpu2mapFieldCpuintrfromcpu2mapMask)|(uint32(value)<<RegisterCpuintrfromcpu2mapFieldCpuintrfromcpu2mapShift))
}

// RegisterCpuintrfromcpu3mapType cpu from cpu 3 intr map register
type RegisterCpuintrfromcpu3mapType uint32

func (r *RegisterCpuintrfromcpu3mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintrfromcpu3mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintrfromcpu3mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintrfromcpu3mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintrfromcpu3mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintrfromcpu3mapFieldCpuintrfromcpu3mapShift = 0
	RegisterCpuintrfromcpu3mapFieldCpuintrfromcpu3mapMask  = 0x1f
)

// GetCpuintrfromcpu3map reg_core0_cpu_intr_from_cpu_3_map
func (r *RegisterCpuintrfromcpu3mapType) GetCpuintrfromcpu3map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintrfromcpu3mapFieldCpuintrfromcpu3mapMask) >> RegisterCpuintrfromcpu3mapFieldCpuintrfromcpu3mapShift)
}

// SetCpuintrfromcpu3map reg_core0_cpu_intr_from_cpu_3_map
func (r *RegisterCpuintrfromcpu3mapType) SetCpuintrfromcpu3map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintrfromcpu3mapFieldCpuintrfromcpu3mapMask)|(uint32(value)<<RegisterCpuintrfromcpu3mapFieldCpuintrfromcpu3mapShift))
}

// RegisterAssistdebugintrmapType assist debug intr map register
type RegisterAssistdebugintrmapType uint32

func (r *RegisterAssistdebugintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAssistdebugintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAssistdebugintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAssistdebugintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAssistdebugintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAssistdebugintrmapFieldAssistdebugintrmapShift = 0
	RegisterAssistdebugintrmapFieldAssistdebugintrmapMask  = 0x1f
)

// GetAssistdebugintrmap reg_core0_assist_debug_intr_map
func (r *RegisterAssistdebugintrmapType) GetAssistdebugintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAssistdebugintrmapFieldAssistdebugintrmapMask) >> RegisterAssistdebugintrmapFieldAssistdebugintrmapShift)
}

// SetAssistdebugintrmap reg_core0_assist_debug_intr_map
func (r *RegisterAssistdebugintrmapType) SetAssistdebugintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAssistdebugintrmapFieldAssistdebugintrmapMask)|(uint32(value)<<RegisterAssistdebugintrmapFieldAssistdebugintrmapShift))
}

// RegisterDmaapbperipmsmonitorviolateintrmapType dma pms violatile intr map register
type RegisterDmaapbperipmsmonitorviolateintrmapType uint32

func (r *RegisterDmaapbperipmsmonitorviolateintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperipmsmonitorviolateintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperipmsmonitorviolateintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperipmsmonitorviolateintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperipmsmonitorviolateintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperipmsmonitorviolateintrmapFieldDmaapbperipmsmonitorviolateintrmapShift = 0
	RegisterDmaapbperipmsmonitorviolateintrmapFieldDmaapbperipmsmonitorviolateintrmapMask  = 0x1f
)

// GetDmaapbperipmsmonitorviolateintrmap reg_core0_dma_apbperi_pms_monitor_violate_intr_map
func (r *RegisterDmaapbperipmsmonitorviolateintrmapType) GetDmaapbperipmsmonitorviolateintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperipmsmonitorviolateintrmapFieldDmaapbperipmsmonitorviolateintrmapMask) >> RegisterDmaapbperipmsmonitorviolateintrmapFieldDmaapbperipmsmonitorviolateintrmapShift)
}

// SetDmaapbperipmsmonitorviolateintrmap reg_core0_dma_apbperi_pms_monitor_violate_intr_map
func (r *RegisterDmaapbperipmsmonitorviolateintrmapType) SetDmaapbperipmsmonitorviolateintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperipmsmonitorviolateintrmapFieldDmaapbperipmsmonitorviolateintrmapMask)|(uint32(value)<<RegisterDmaapbperipmsmonitorviolateintrmapFieldDmaapbperipmsmonitorviolateintrmapShift))
}

// RegisterCore0iram0pmsmonitorviolateintrmapType iram0 pms violatile intr map register
type RegisterCore0iram0pmsmonitorviolateintrmapType uint32

func (r *RegisterCore0iram0pmsmonitorviolateintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0iram0pmsmonitorviolateintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0iram0pmsmonitorviolateintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0iram0pmsmonitorviolateintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0iram0pmsmonitorviolateintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0iram0pmsmonitorviolateintrmapFieldCore0iram0pmsmonitorviolateintrmapShift = 0
	RegisterCore0iram0pmsmonitorviolateintrmapFieldCore0iram0pmsmonitorviolateintrmapMask  = 0x1f
)

// GetCore0iram0pmsmonitorviolateintrmap reg_core0_core_0_iram0_pms_monitor_violate_intr_map
func (r *RegisterCore0iram0pmsmonitorviolateintrmapType) GetCore0iram0pmsmonitorviolateintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0iram0pmsmonitorviolateintrmapFieldCore0iram0pmsmonitorviolateintrmapMask) >> RegisterCore0iram0pmsmonitorviolateintrmapFieldCore0iram0pmsmonitorviolateintrmapShift)
}

// SetCore0iram0pmsmonitorviolateintrmap reg_core0_core_0_iram0_pms_monitor_violate_intr_map
func (r *RegisterCore0iram0pmsmonitorviolateintrmapType) SetCore0iram0pmsmonitorviolateintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0iram0pmsmonitorviolateintrmapFieldCore0iram0pmsmonitorviolateintrmapMask)|(uint32(value)<<RegisterCore0iram0pmsmonitorviolateintrmapFieldCore0iram0pmsmonitorviolateintrmapShift))
}

// RegisterCore0dram0pmsmonitorviolateintrmapType mac intr map register
type RegisterCore0dram0pmsmonitorviolateintrmapType uint32

func (r *RegisterCore0dram0pmsmonitorviolateintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0dram0pmsmonitorviolateintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0dram0pmsmonitorviolateintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0dram0pmsmonitorviolateintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0dram0pmsmonitorviolateintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0dram0pmsmonitorviolateintrmapFieldCore0dram0pmsmonitorviolateintrmapShift = 0
	RegisterCore0dram0pmsmonitorviolateintrmapFieldCore0dram0pmsmonitorviolateintrmapMask  = 0x1f
)

// GetCore0dram0pmsmonitorviolateintrmap reg_core0_core_0_dram0_pms_monitor_violate_intr_map
func (r *RegisterCore0dram0pmsmonitorviolateintrmapType) GetCore0dram0pmsmonitorviolateintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0pmsmonitorviolateintrmapFieldCore0dram0pmsmonitorviolateintrmapMask) >> RegisterCore0dram0pmsmonitorviolateintrmapFieldCore0dram0pmsmonitorviolateintrmapShift)
}

// SetCore0dram0pmsmonitorviolateintrmap reg_core0_core_0_dram0_pms_monitor_violate_intr_map
func (r *RegisterCore0dram0pmsmonitorviolateintrmapType) SetCore0dram0pmsmonitorviolateintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0dram0pmsmonitorviolateintrmapFieldCore0dram0pmsmonitorviolateintrmapMask)|(uint32(value)<<RegisterCore0dram0pmsmonitorviolateintrmapFieldCore0dram0pmsmonitorviolateintrmapShift))
}

// RegisterCore0pifpmsmonitorviolateintrmapType mac intr map register
type RegisterCore0pifpmsmonitorviolateintrmapType uint32

func (r *RegisterCore0pifpmsmonitorviolateintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0pifpmsmonitorviolateintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0pifpmsmonitorviolateintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0pifpmsmonitorviolateintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0pifpmsmonitorviolateintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0pifpmsmonitorviolateintrmapFieldCore0pifpmsmonitorviolateintrmapShift = 0
	RegisterCore0pifpmsmonitorviolateintrmapFieldCore0pifpmsmonitorviolateintrmapMask  = 0x1f
)

// GetCore0pifpmsmonitorviolateintrmap reg_core0_core_0_pif_pms_monitor_violate_intr_map
func (r *RegisterCore0pifpmsmonitorviolateintrmapType) GetCore0pifpmsmonitorviolateintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitorviolateintrmapFieldCore0pifpmsmonitorviolateintrmapMask) >> RegisterCore0pifpmsmonitorviolateintrmapFieldCore0pifpmsmonitorviolateintrmapShift)
}

// SetCore0pifpmsmonitorviolateintrmap reg_core0_core_0_pif_pms_monitor_violate_intr_map
func (r *RegisterCore0pifpmsmonitorviolateintrmapType) SetCore0pifpmsmonitorviolateintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsmonitorviolateintrmapFieldCore0pifpmsmonitorviolateintrmapMask)|(uint32(value)<<RegisterCore0pifpmsmonitorviolateintrmapFieldCore0pifpmsmonitorviolateintrmapShift))
}

// RegisterCore0pifpmsmonitorviolatesizeintrmapType mac intr map register
type RegisterCore0pifpmsmonitorviolatesizeintrmapType uint32

func (r *RegisterCore0pifpmsmonitorviolatesizeintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0pifpmsmonitorviolatesizeintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0pifpmsmonitorviolatesizeintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0pifpmsmonitorviolatesizeintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0pifpmsmonitorviolatesizeintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0pifpmsmonitorviolatesizeintrmapFieldCore0pifpmsmonitorviolatesizeintrmapShift = 0
	RegisterCore0pifpmsmonitorviolatesizeintrmapFieldCore0pifpmsmonitorviolatesizeintrmapMask  = 0x1f
)

// GetCore0pifpmsmonitorviolatesizeintrmap reg_core0_core_0_pif_pms_monitor_violate_size_intr_map
func (r *RegisterCore0pifpmsmonitorviolatesizeintrmapType) GetCore0pifpmsmonitorviolatesizeintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitorviolatesizeintrmapFieldCore0pifpmsmonitorviolatesizeintrmapMask) >> RegisterCore0pifpmsmonitorviolatesizeintrmapFieldCore0pifpmsmonitorviolatesizeintrmapShift)
}

// SetCore0pifpmsmonitorviolatesizeintrmap reg_core0_core_0_pif_pms_monitor_violate_size_intr_map
func (r *RegisterCore0pifpmsmonitorviolatesizeintrmapType) SetCore0pifpmsmonitorviolatesizeintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsmonitorviolatesizeintrmapFieldCore0pifpmsmonitorviolatesizeintrmapMask)|(uint32(value)<<RegisterCore0pifpmsmonitorviolatesizeintrmapFieldCore0pifpmsmonitorviolatesizeintrmapShift))
}

// RegisterBackuppmsviolateintrmapType mac intr map register
type RegisterBackuppmsviolateintrmapType uint32

func (r *RegisterBackuppmsviolateintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBackuppmsviolateintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBackuppmsviolateintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBackuppmsviolateintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBackuppmsviolateintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBackuppmsviolateintrmapFieldBackuppmsviolateintrmapShift = 0
	RegisterBackuppmsviolateintrmapFieldBackuppmsviolateintrmapMask  = 0x1f
)

// GetBackuppmsviolateintrmap reg_core0_backup_pms_violate_intr_map
func (r *RegisterBackuppmsviolateintrmapType) GetBackuppmsviolateintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackuppmsviolateintrmapFieldBackuppmsviolateintrmapMask) >> RegisterBackuppmsviolateintrmapFieldBackuppmsviolateintrmapShift)
}

// SetBackuppmsviolateintrmap reg_core0_backup_pms_violate_intr_map
func (r *RegisterBackuppmsviolateintrmapType) SetBackuppmsviolateintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackuppmsviolateintrmapFieldBackuppmsviolateintrmapMask)|(uint32(value)<<RegisterBackuppmsviolateintrmapFieldBackuppmsviolateintrmapShift))
}

// RegisterCachecore0acsintmapType mac intr map register
type RegisterCachecore0acsintmapType uint32

func (r *RegisterCachecore0acsintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachecore0acsintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachecore0acsintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachecore0acsintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachecore0acsintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachecore0acsintmapFieldCachecore0acsintmapShift = 0
	RegisterCachecore0acsintmapFieldCachecore0acsintmapMask  = 0x1f
)

// GetCachecore0acsintmap reg_core0_cache_core0_acs_int_map
func (r *RegisterCachecore0acsintmapType) GetCachecore0acsintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCachecore0acsintmapFieldCachecore0acsintmapMask) >> RegisterCachecore0acsintmapFieldCachecore0acsintmapShift)
}

// SetCachecore0acsintmap reg_core0_cache_core0_acs_int_map
func (r *RegisterCachecore0acsintmapType) SetCachecore0acsintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCachecore0acsintmapFieldCachecore0acsintmapMask)|(uint32(value)<<RegisterCachecore0acsintmapFieldCachecore0acsintmapShift))
}

// RegisterIntrstatusreg0Type mac intr map register
type RegisterIntrstatusreg0Type uint32

func (r *RegisterIntrstatusreg0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrstatusreg0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntrstatusreg0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntrstatusreg0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntrstatusreg0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrstatusreg0FieldIntrstatus0Shift = 0
	RegisterIntrstatusreg0FieldIntrstatus0Mask  = 0xffffffff
)

// GetIntrstatus0 reg_core0_intr_status_0
func (r *RegisterIntrstatusreg0Type) GetIntrstatus0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIntrstatusreg0FieldIntrstatus0Mask) >> RegisterIntrstatusreg0FieldIntrstatus0Shift)
}

// RegisterIntrstatusreg1Type mac intr map register
type RegisterIntrstatusreg1Type uint32

func (r *RegisterIntrstatusreg1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrstatusreg1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntrstatusreg1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntrstatusreg1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntrstatusreg1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrstatusreg1FieldIntrstatus1Shift = 0
	RegisterIntrstatusreg1FieldIntrstatus1Mask  = 0xffffffff
)

// GetIntrstatus1 reg_core0_intr_status_1
func (r *RegisterIntrstatusreg1Type) GetIntrstatus1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIntrstatusreg1FieldIntrstatus1Mask) >> RegisterIntrstatusreg1FieldIntrstatus1Shift)
}

// RegisterClockgateType mac intr map register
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
	RegisterClockgateFieldRegclkenShift = 0
	RegisterClockgateFieldRegclkenMask  = 0x1
)

// GetRegclken reg_core0_reg_clk_en
func (r *RegisterClockgateType) GetRegclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClockgateFieldRegclkenMask) != 0
}

// SetRegclken reg_core0_reg_clk_en
func (r *RegisterClockgateType) SetRegclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClockgateFieldRegclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClockgateFieldRegclkenMask)
	}
}

// RegisterCpuintenableType mac intr map register
type RegisterCpuintenableType uint32

func (r *RegisterCpuintenableType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintenableType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintenableType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintenableType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintenableType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintenableFieldCpuintenableShift = 0
	RegisterCpuintenableFieldCpuintenableMask  = 0xffffffff
)

// GetCpuintenable reg_core0_cpu_int_enable
func (r *RegisterCpuintenableType) GetCpuintenable() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintenableFieldCpuintenableMask) >> RegisterCpuintenableFieldCpuintenableShift)
}

// SetCpuintenable reg_core0_cpu_int_enable
func (r *RegisterCpuintenableType) SetCpuintenable(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintenableFieldCpuintenableMask)|(uint32(value)<<RegisterCpuintenableFieldCpuintenableShift))
}

// RegisterCpuinttypeType mac intr map register
type RegisterCpuinttypeType uint32

func (r *RegisterCpuinttypeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuinttypeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuinttypeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuinttypeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuinttypeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuinttypeFieldCpuinttypeShift = 0
	RegisterCpuinttypeFieldCpuinttypeMask  = 0xffffffff
)

// GetCpuinttype reg_core0_cpu_int_type
func (r *RegisterCpuinttypeType) GetCpuinttype() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCpuinttypeFieldCpuinttypeMask) >> RegisterCpuinttypeFieldCpuinttypeShift)
}

// SetCpuinttype reg_core0_cpu_int_type
func (r *RegisterCpuinttypeType) SetCpuinttype(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuinttypeFieldCpuinttypeMask)|(uint32(value)<<RegisterCpuinttypeFieldCpuinttypeShift))
}

// RegisterCpuintclearType mac intr map register
type RegisterCpuintclearType uint32

func (r *RegisterCpuintclearType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintclearType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintclearType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintclearType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintclearType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintclearFieldCpuintclearShift = 0
	RegisterCpuintclearFieldCpuintclearMask  = 0xffffffff
)

// GetCpuintclear reg_core0_cpu_int_clear
func (r *RegisterCpuintclearType) GetCpuintclear() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintclearFieldCpuintclearMask) >> RegisterCpuintclearFieldCpuintclearShift)
}

// SetCpuintclear reg_core0_cpu_int_clear
func (r *RegisterCpuintclearType) SetCpuintclear(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintclearFieldCpuintclearMask)|(uint32(value)<<RegisterCpuintclearFieldCpuintclearShift))
}

// RegisterCpuinteipstatusType mac intr map register
type RegisterCpuinteipstatusType uint32

func (r *RegisterCpuinteipstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuinteipstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuinteipstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuinteipstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuinteipstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuinteipstatusFieldCpuinteipstatusShift = 0
	RegisterCpuinteipstatusFieldCpuinteipstatusMask  = 0xffffffff
)

// GetCpuinteipstatus reg_core0_cpu_int_eip_status
func (r *RegisterCpuinteipstatusType) GetCpuinteipstatus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCpuinteipstatusFieldCpuinteipstatusMask) >> RegisterCpuinteipstatusFieldCpuinteipstatusShift)
}

// RegisterCpuintpri0Type mac intr map register
type RegisterCpuintpri0Type uint32

func (r *RegisterCpuintpri0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintpri0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintpri0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintpri0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintpri0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintpri0FieldCpupri0mapShift = 0
	RegisterCpuintpri0FieldCpupri0mapMask  = 0xf
)

// GetCpupri0map reg_core0_cpu_pri_0_map
func (r *RegisterCpuintpri0Type) GetCpupri0map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintpri0FieldCpupri0mapMask) >> RegisterCpuintpri0FieldCpupri0mapShift)
}

// SetCpupri0map reg_core0_cpu_pri_0_map
func (r *RegisterCpuintpri0Type) SetCpupri0map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintpri0FieldCpupri0mapMask)|(uint32(value)<<RegisterCpuintpri0FieldCpupri0mapShift))
}

// RegisterCpuintpri1Type mac intr map register
type RegisterCpuintpri1Type uint32

func (r *RegisterCpuintpri1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintpri1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintpri1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintpri1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintpri1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintpri1FieldCpupri1mapShift = 0
	RegisterCpuintpri1FieldCpupri1mapMask  = 0xf
)

// GetCpupri1map reg_core0_cpu_pri_1_map
func (r *RegisterCpuintpri1Type) GetCpupri1map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintpri1FieldCpupri1mapMask) >> RegisterCpuintpri1FieldCpupri1mapShift)
}

// SetCpupri1map reg_core0_cpu_pri_1_map
func (r *RegisterCpuintpri1Type) SetCpupri1map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintpri1FieldCpupri1mapMask)|(uint32(value)<<RegisterCpuintpri1FieldCpupri1mapShift))
}

// RegisterCpuintpri2Type mac intr map register
type RegisterCpuintpri2Type uint32

func (r *RegisterCpuintpri2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintpri2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintpri2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintpri2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintpri2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintpri2FieldCpupri2mapShift = 0
	RegisterCpuintpri2FieldCpupri2mapMask  = 0xf
)

// GetCpupri2map reg_core0_cpu_pri_2_map
func (r *RegisterCpuintpri2Type) GetCpupri2map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintpri2FieldCpupri2mapMask) >> RegisterCpuintpri2FieldCpupri2mapShift)
}

// SetCpupri2map reg_core0_cpu_pri_2_map
func (r *RegisterCpuintpri2Type) SetCpupri2map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintpri2FieldCpupri2mapMask)|(uint32(value)<<RegisterCpuintpri2FieldCpupri2mapShift))
}

// RegisterCpuintpri3Type mac intr map register
type RegisterCpuintpri3Type uint32

func (r *RegisterCpuintpri3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintpri3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintpri3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintpri3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintpri3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintpri3FieldCpupri3mapShift = 0
	RegisterCpuintpri3FieldCpupri3mapMask  = 0xf
)

// GetCpupri3map reg_core0_cpu_pri_3_map
func (r *RegisterCpuintpri3Type) GetCpupri3map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintpri3FieldCpupri3mapMask) >> RegisterCpuintpri3FieldCpupri3mapShift)
}

// SetCpupri3map reg_core0_cpu_pri_3_map
func (r *RegisterCpuintpri3Type) SetCpupri3map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintpri3FieldCpupri3mapMask)|(uint32(value)<<RegisterCpuintpri3FieldCpupri3mapShift))
}

// RegisterCpuintpri4Type mac intr map register
type RegisterCpuintpri4Type uint32

func (r *RegisterCpuintpri4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintpri4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintpri4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintpri4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintpri4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintpri4FieldCpupri4mapShift = 0
	RegisterCpuintpri4FieldCpupri4mapMask  = 0xf
)

// GetCpupri4map reg_core0_cpu_pri_4_map
func (r *RegisterCpuintpri4Type) GetCpupri4map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintpri4FieldCpupri4mapMask) >> RegisterCpuintpri4FieldCpupri4mapShift)
}

// SetCpupri4map reg_core0_cpu_pri_4_map
func (r *RegisterCpuintpri4Type) SetCpupri4map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintpri4FieldCpupri4mapMask)|(uint32(value)<<RegisterCpuintpri4FieldCpupri4mapShift))
}

// RegisterCpuintpri5Type mac intr map register
type RegisterCpuintpri5Type uint32

func (r *RegisterCpuintpri5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintpri5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintpri5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintpri5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintpri5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintpri5FieldCpupri5mapShift = 0
	RegisterCpuintpri5FieldCpupri5mapMask  = 0xf
)

// GetCpupri5map reg_core0_cpu_pri_5_map
func (r *RegisterCpuintpri5Type) GetCpupri5map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintpri5FieldCpupri5mapMask) >> RegisterCpuintpri5FieldCpupri5mapShift)
}

// SetCpupri5map reg_core0_cpu_pri_5_map
func (r *RegisterCpuintpri5Type) SetCpupri5map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintpri5FieldCpupri5mapMask)|(uint32(value)<<RegisterCpuintpri5FieldCpupri5mapShift))
}

// RegisterCpuintpri6Type mac intr map register
type RegisterCpuintpri6Type uint32

func (r *RegisterCpuintpri6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintpri6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintpri6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintpri6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintpri6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintpri6FieldCpupri6mapShift = 0
	RegisterCpuintpri6FieldCpupri6mapMask  = 0xf
)

// GetCpupri6map reg_core0_cpu_pri_6_map
func (r *RegisterCpuintpri6Type) GetCpupri6map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintpri6FieldCpupri6mapMask) >> RegisterCpuintpri6FieldCpupri6mapShift)
}

// SetCpupri6map reg_core0_cpu_pri_6_map
func (r *RegisterCpuintpri6Type) SetCpupri6map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintpri6FieldCpupri6mapMask)|(uint32(value)<<RegisterCpuintpri6FieldCpupri6mapShift))
}

// RegisterCpuintpri7Type mac intr map register
type RegisterCpuintpri7Type uint32

func (r *RegisterCpuintpri7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintpri7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintpri7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintpri7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintpri7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintpri7FieldCpupri7mapShift = 0
	RegisterCpuintpri7FieldCpupri7mapMask  = 0xf
)

// GetCpupri7map reg_core0_cpu_pri_7_map
func (r *RegisterCpuintpri7Type) GetCpupri7map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintpri7FieldCpupri7mapMask) >> RegisterCpuintpri7FieldCpupri7mapShift)
}

// SetCpupri7map reg_core0_cpu_pri_7_map
func (r *RegisterCpuintpri7Type) SetCpupri7map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintpri7FieldCpupri7mapMask)|(uint32(value)<<RegisterCpuintpri7FieldCpupri7mapShift))
}

// RegisterCpuintpri8Type mac intr map register
type RegisterCpuintpri8Type uint32

func (r *RegisterCpuintpri8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintpri8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintpri8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintpri8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintpri8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintpri8FieldCpupri8mapShift = 0
	RegisterCpuintpri8FieldCpupri8mapMask  = 0xf
)

// GetCpupri8map reg_core0_cpu_pri_8_map
func (r *RegisterCpuintpri8Type) GetCpupri8map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintpri8FieldCpupri8mapMask) >> RegisterCpuintpri8FieldCpupri8mapShift)
}

// SetCpupri8map reg_core0_cpu_pri_8_map
func (r *RegisterCpuintpri8Type) SetCpupri8map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintpri8FieldCpupri8mapMask)|(uint32(value)<<RegisterCpuintpri8FieldCpupri8mapShift))
}

// RegisterCpuintpri9Type mac intr map register
type RegisterCpuintpri9Type uint32

func (r *RegisterCpuintpri9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintpri9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintpri9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintpri9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintpri9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintpri9FieldCpupri9mapShift = 0
	RegisterCpuintpri9FieldCpupri9mapMask  = 0xf
)

// GetCpupri9map reg_core0_cpu_pri_9_map
func (r *RegisterCpuintpri9Type) GetCpupri9map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintpri9FieldCpupri9mapMask) >> RegisterCpuintpri9FieldCpupri9mapShift)
}

// SetCpupri9map reg_core0_cpu_pri_9_map
func (r *RegisterCpuintpri9Type) SetCpupri9map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintpri9FieldCpupri9mapMask)|(uint32(value)<<RegisterCpuintpri9FieldCpupri9mapShift))
}

// RegisterCpuintpri10Type mac intr map register
type RegisterCpuintpri10Type uint32

func (r *RegisterCpuintpri10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintpri10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintpri10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintpri10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintpri10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintpri10FieldCpupri10mapShift = 0
	RegisterCpuintpri10FieldCpupri10mapMask  = 0xf
)

// GetCpupri10map reg_core0_cpu_pri_10_map
func (r *RegisterCpuintpri10Type) GetCpupri10map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintpri10FieldCpupri10mapMask) >> RegisterCpuintpri10FieldCpupri10mapShift)
}

// SetCpupri10map reg_core0_cpu_pri_10_map
func (r *RegisterCpuintpri10Type) SetCpupri10map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintpri10FieldCpupri10mapMask)|(uint32(value)<<RegisterCpuintpri10FieldCpupri10mapShift))
}

// RegisterCpuintpri11Type mac intr map register
type RegisterCpuintpri11Type uint32

func (r *RegisterCpuintpri11Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintpri11Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintpri11Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintpri11Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintpri11Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintpri11FieldCpupri11mapShift = 0
	RegisterCpuintpri11FieldCpupri11mapMask  = 0xf
)

// GetCpupri11map reg_core0_cpu_pri_11_map
func (r *RegisterCpuintpri11Type) GetCpupri11map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintpri11FieldCpupri11mapMask) >> RegisterCpuintpri11FieldCpupri11mapShift)
}

// SetCpupri11map reg_core0_cpu_pri_11_map
func (r *RegisterCpuintpri11Type) SetCpupri11map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintpri11FieldCpupri11mapMask)|(uint32(value)<<RegisterCpuintpri11FieldCpupri11mapShift))
}

// RegisterCpuintpri12Type mac intr map register
type RegisterCpuintpri12Type uint32

func (r *RegisterCpuintpri12Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintpri12Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintpri12Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintpri12Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintpri12Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintpri12FieldCpupri12mapShift = 0
	RegisterCpuintpri12FieldCpupri12mapMask  = 0xf
)

// GetCpupri12map reg_core0_cpu_pri_12_map
func (r *RegisterCpuintpri12Type) GetCpupri12map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintpri12FieldCpupri12mapMask) >> RegisterCpuintpri12FieldCpupri12mapShift)
}

// SetCpupri12map reg_core0_cpu_pri_12_map
func (r *RegisterCpuintpri12Type) SetCpupri12map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintpri12FieldCpupri12mapMask)|(uint32(value)<<RegisterCpuintpri12FieldCpupri12mapShift))
}

// RegisterCpuintpri13Type mac intr map register
type RegisterCpuintpri13Type uint32

func (r *RegisterCpuintpri13Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintpri13Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintpri13Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintpri13Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintpri13Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintpri13FieldCpupri13mapShift = 0
	RegisterCpuintpri13FieldCpupri13mapMask  = 0xf
)

// GetCpupri13map reg_core0_cpu_pri_13_map
func (r *RegisterCpuintpri13Type) GetCpupri13map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintpri13FieldCpupri13mapMask) >> RegisterCpuintpri13FieldCpupri13mapShift)
}

// SetCpupri13map reg_core0_cpu_pri_13_map
func (r *RegisterCpuintpri13Type) SetCpupri13map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintpri13FieldCpupri13mapMask)|(uint32(value)<<RegisterCpuintpri13FieldCpupri13mapShift))
}

// RegisterCpuintpri14Type mac intr map register
type RegisterCpuintpri14Type uint32

func (r *RegisterCpuintpri14Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintpri14Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintpri14Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintpri14Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintpri14Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintpri14FieldCpupri14mapShift = 0
	RegisterCpuintpri14FieldCpupri14mapMask  = 0xf
)

// GetCpupri14map reg_core0_cpu_pri_14_map
func (r *RegisterCpuintpri14Type) GetCpupri14map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintpri14FieldCpupri14mapMask) >> RegisterCpuintpri14FieldCpupri14mapShift)
}

// SetCpupri14map reg_core0_cpu_pri_14_map
func (r *RegisterCpuintpri14Type) SetCpupri14map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintpri14FieldCpupri14mapMask)|(uint32(value)<<RegisterCpuintpri14FieldCpupri14mapShift))
}

// RegisterCpuintpri15Type mac intr map register
type RegisterCpuintpri15Type uint32

func (r *RegisterCpuintpri15Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintpri15Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintpri15Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintpri15Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintpri15Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintpri15FieldCpupri15mapShift = 0
	RegisterCpuintpri15FieldCpupri15mapMask  = 0xf
)

// GetCpupri15map reg_core0_cpu_pri_15_map
func (r *RegisterCpuintpri15Type) GetCpupri15map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintpri15FieldCpupri15mapMask) >> RegisterCpuintpri15FieldCpupri15mapShift)
}

// SetCpupri15map reg_core0_cpu_pri_15_map
func (r *RegisterCpuintpri15Type) SetCpupri15map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintpri15FieldCpupri15mapMask)|(uint32(value)<<RegisterCpuintpri15FieldCpupri15mapShift))
}

// RegisterCpuintpri16Type mac intr map register
type RegisterCpuintpri16Type uint32

func (r *RegisterCpuintpri16Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintpri16Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintpri16Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintpri16Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintpri16Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintpri16FieldCpupri16mapShift = 0
	RegisterCpuintpri16FieldCpupri16mapMask  = 0xf
)

// GetCpupri16map reg_core0_cpu_pri_16_map
func (r *RegisterCpuintpri16Type) GetCpupri16map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintpri16FieldCpupri16mapMask) >> RegisterCpuintpri16FieldCpupri16mapShift)
}

// SetCpupri16map reg_core0_cpu_pri_16_map
func (r *RegisterCpuintpri16Type) SetCpupri16map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintpri16FieldCpupri16mapMask)|(uint32(value)<<RegisterCpuintpri16FieldCpupri16mapShift))
}

// RegisterCpuintpri17Type mac intr map register
type RegisterCpuintpri17Type uint32

func (r *RegisterCpuintpri17Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintpri17Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintpri17Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintpri17Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintpri17Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintpri17FieldCpupri17mapShift = 0
	RegisterCpuintpri17FieldCpupri17mapMask  = 0xf
)

// GetCpupri17map reg_core0_cpu_pri_17_map
func (r *RegisterCpuintpri17Type) GetCpupri17map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintpri17FieldCpupri17mapMask) >> RegisterCpuintpri17FieldCpupri17mapShift)
}

// SetCpupri17map reg_core0_cpu_pri_17_map
func (r *RegisterCpuintpri17Type) SetCpupri17map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintpri17FieldCpupri17mapMask)|(uint32(value)<<RegisterCpuintpri17FieldCpupri17mapShift))
}

// RegisterCpuintpri18Type mac intr map register
type RegisterCpuintpri18Type uint32

func (r *RegisterCpuintpri18Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintpri18Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintpri18Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintpri18Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintpri18Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintpri18FieldCpupri18mapShift = 0
	RegisterCpuintpri18FieldCpupri18mapMask  = 0xf
)

// GetCpupri18map reg_core0_cpu_pri_18_map
func (r *RegisterCpuintpri18Type) GetCpupri18map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintpri18FieldCpupri18mapMask) >> RegisterCpuintpri18FieldCpupri18mapShift)
}

// SetCpupri18map reg_core0_cpu_pri_18_map
func (r *RegisterCpuintpri18Type) SetCpupri18map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintpri18FieldCpupri18mapMask)|(uint32(value)<<RegisterCpuintpri18FieldCpupri18mapShift))
}

// RegisterCpuintpri19Type mac intr map register
type RegisterCpuintpri19Type uint32

func (r *RegisterCpuintpri19Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintpri19Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintpri19Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintpri19Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintpri19Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintpri19FieldCpupri19mapShift = 0
	RegisterCpuintpri19FieldCpupri19mapMask  = 0xf
)

// GetCpupri19map reg_core0_cpu_pri_19_map
func (r *RegisterCpuintpri19Type) GetCpupri19map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintpri19FieldCpupri19mapMask) >> RegisterCpuintpri19FieldCpupri19mapShift)
}

// SetCpupri19map reg_core0_cpu_pri_19_map
func (r *RegisterCpuintpri19Type) SetCpupri19map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintpri19FieldCpupri19mapMask)|(uint32(value)<<RegisterCpuintpri19FieldCpupri19mapShift))
}

// RegisterCpuintpri20Type mac intr map register
type RegisterCpuintpri20Type uint32

func (r *RegisterCpuintpri20Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintpri20Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintpri20Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintpri20Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintpri20Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintpri20FieldCpupri20mapShift = 0
	RegisterCpuintpri20FieldCpupri20mapMask  = 0xf
)

// GetCpupri20map reg_core0_cpu_pri_20_map
func (r *RegisterCpuintpri20Type) GetCpupri20map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintpri20FieldCpupri20mapMask) >> RegisterCpuintpri20FieldCpupri20mapShift)
}

// SetCpupri20map reg_core0_cpu_pri_20_map
func (r *RegisterCpuintpri20Type) SetCpupri20map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintpri20FieldCpupri20mapMask)|(uint32(value)<<RegisterCpuintpri20FieldCpupri20mapShift))
}

// RegisterCpuintpri21Type mac intr map register
type RegisterCpuintpri21Type uint32

func (r *RegisterCpuintpri21Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintpri21Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintpri21Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintpri21Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintpri21Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintpri21FieldCpupri21mapShift = 0
	RegisterCpuintpri21FieldCpupri21mapMask  = 0xf
)

// GetCpupri21map reg_core0_cpu_pri_21_map
func (r *RegisterCpuintpri21Type) GetCpupri21map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintpri21FieldCpupri21mapMask) >> RegisterCpuintpri21FieldCpupri21mapShift)
}

// SetCpupri21map reg_core0_cpu_pri_21_map
func (r *RegisterCpuintpri21Type) SetCpupri21map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintpri21FieldCpupri21mapMask)|(uint32(value)<<RegisterCpuintpri21FieldCpupri21mapShift))
}

// RegisterCpuintpri22Type mac intr map register
type RegisterCpuintpri22Type uint32

func (r *RegisterCpuintpri22Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintpri22Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintpri22Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintpri22Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintpri22Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintpri22FieldCpupri22mapShift = 0
	RegisterCpuintpri22FieldCpupri22mapMask  = 0xf
)

// GetCpupri22map reg_core0_cpu_pri_22_map
func (r *RegisterCpuintpri22Type) GetCpupri22map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintpri22FieldCpupri22mapMask) >> RegisterCpuintpri22FieldCpupri22mapShift)
}

// SetCpupri22map reg_core0_cpu_pri_22_map
func (r *RegisterCpuintpri22Type) SetCpupri22map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintpri22FieldCpupri22mapMask)|(uint32(value)<<RegisterCpuintpri22FieldCpupri22mapShift))
}

// RegisterCpuintpri23Type mac intr map register
type RegisterCpuintpri23Type uint32

func (r *RegisterCpuintpri23Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintpri23Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintpri23Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintpri23Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintpri23Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintpri23FieldCpupri23mapShift = 0
	RegisterCpuintpri23FieldCpupri23mapMask  = 0xf
)

// GetCpupri23map reg_core0_cpu_pri_23_map
func (r *RegisterCpuintpri23Type) GetCpupri23map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintpri23FieldCpupri23mapMask) >> RegisterCpuintpri23FieldCpupri23mapShift)
}

// SetCpupri23map reg_core0_cpu_pri_23_map
func (r *RegisterCpuintpri23Type) SetCpupri23map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintpri23FieldCpupri23mapMask)|(uint32(value)<<RegisterCpuintpri23FieldCpupri23mapShift))
}

// RegisterCpuintpri24Type mac intr map register
type RegisterCpuintpri24Type uint32

func (r *RegisterCpuintpri24Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintpri24Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintpri24Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintpri24Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintpri24Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintpri24FieldCpupri24mapShift = 0
	RegisterCpuintpri24FieldCpupri24mapMask  = 0xf
)

// GetCpupri24map reg_core0_cpu_pri_24_map
func (r *RegisterCpuintpri24Type) GetCpupri24map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintpri24FieldCpupri24mapMask) >> RegisterCpuintpri24FieldCpupri24mapShift)
}

// SetCpupri24map reg_core0_cpu_pri_24_map
func (r *RegisterCpuintpri24Type) SetCpupri24map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintpri24FieldCpupri24mapMask)|(uint32(value)<<RegisterCpuintpri24FieldCpupri24mapShift))
}

// RegisterCpuintpri25Type mac intr map register
type RegisterCpuintpri25Type uint32

func (r *RegisterCpuintpri25Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintpri25Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintpri25Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintpri25Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintpri25Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintpri25FieldCpupri25mapShift = 0
	RegisterCpuintpri25FieldCpupri25mapMask  = 0xf
)

// GetCpupri25map reg_core0_cpu_pri_25_map
func (r *RegisterCpuintpri25Type) GetCpupri25map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintpri25FieldCpupri25mapMask) >> RegisterCpuintpri25FieldCpupri25mapShift)
}

// SetCpupri25map reg_core0_cpu_pri_25_map
func (r *RegisterCpuintpri25Type) SetCpupri25map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintpri25FieldCpupri25mapMask)|(uint32(value)<<RegisterCpuintpri25FieldCpupri25mapShift))
}

// RegisterCpuintpri26Type mac intr map register
type RegisterCpuintpri26Type uint32

func (r *RegisterCpuintpri26Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintpri26Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintpri26Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintpri26Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintpri26Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintpri26FieldCpupri26mapShift = 0
	RegisterCpuintpri26FieldCpupri26mapMask  = 0xf
)

// GetCpupri26map reg_core0_cpu_pri_26_map
func (r *RegisterCpuintpri26Type) GetCpupri26map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintpri26FieldCpupri26mapMask) >> RegisterCpuintpri26FieldCpupri26mapShift)
}

// SetCpupri26map reg_core0_cpu_pri_26_map
func (r *RegisterCpuintpri26Type) SetCpupri26map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintpri26FieldCpupri26mapMask)|(uint32(value)<<RegisterCpuintpri26FieldCpupri26mapShift))
}

// RegisterCpuintpri27Type mac intr map register
type RegisterCpuintpri27Type uint32

func (r *RegisterCpuintpri27Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintpri27Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintpri27Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintpri27Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintpri27Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintpri27FieldCpupri27mapShift = 0
	RegisterCpuintpri27FieldCpupri27mapMask  = 0xf
)

// GetCpupri27map reg_core0_cpu_pri_27_map
func (r *RegisterCpuintpri27Type) GetCpupri27map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintpri27FieldCpupri27mapMask) >> RegisterCpuintpri27FieldCpupri27mapShift)
}

// SetCpupri27map reg_core0_cpu_pri_27_map
func (r *RegisterCpuintpri27Type) SetCpupri27map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintpri27FieldCpupri27mapMask)|(uint32(value)<<RegisterCpuintpri27FieldCpupri27mapShift))
}

// RegisterCpuintpri28Type mac intr map register
type RegisterCpuintpri28Type uint32

func (r *RegisterCpuintpri28Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintpri28Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintpri28Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintpri28Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintpri28Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintpri28FieldCpupri28mapShift = 0
	RegisterCpuintpri28FieldCpupri28mapMask  = 0xf
)

// GetCpupri28map reg_core0_cpu_pri_28_map
func (r *RegisterCpuintpri28Type) GetCpupri28map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintpri28FieldCpupri28mapMask) >> RegisterCpuintpri28FieldCpupri28mapShift)
}

// SetCpupri28map reg_core0_cpu_pri_28_map
func (r *RegisterCpuintpri28Type) SetCpupri28map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintpri28FieldCpupri28mapMask)|(uint32(value)<<RegisterCpuintpri28FieldCpupri28mapShift))
}

// RegisterCpuintpri29Type mac intr map register
type RegisterCpuintpri29Type uint32

func (r *RegisterCpuintpri29Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintpri29Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintpri29Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintpri29Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintpri29Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintpri29FieldCpupri29mapShift = 0
	RegisterCpuintpri29FieldCpupri29mapMask  = 0xf
)

// GetCpupri29map reg_core0_cpu_pri_29_map
func (r *RegisterCpuintpri29Type) GetCpupri29map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintpri29FieldCpupri29mapMask) >> RegisterCpuintpri29FieldCpupri29mapShift)
}

// SetCpupri29map reg_core0_cpu_pri_29_map
func (r *RegisterCpuintpri29Type) SetCpupri29map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintpri29FieldCpupri29mapMask)|(uint32(value)<<RegisterCpuintpri29FieldCpupri29mapShift))
}

// RegisterCpuintpri30Type mac intr map register
type RegisterCpuintpri30Type uint32

func (r *RegisterCpuintpri30Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintpri30Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintpri30Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintpri30Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintpri30Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintpri30FieldCpupri30mapShift = 0
	RegisterCpuintpri30FieldCpupri30mapMask  = 0xf
)

// GetCpupri30map reg_core0_cpu_pri_30_map
func (r *RegisterCpuintpri30Type) GetCpupri30map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintpri30FieldCpupri30mapMask) >> RegisterCpuintpri30FieldCpupri30mapShift)
}

// SetCpupri30map reg_core0_cpu_pri_30_map
func (r *RegisterCpuintpri30Type) SetCpupri30map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintpri30FieldCpupri30mapMask)|(uint32(value)<<RegisterCpuintpri30FieldCpupri30mapShift))
}

// RegisterCpuintpri31Type mac intr map register
type RegisterCpuintpri31Type uint32

func (r *RegisterCpuintpri31Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintpri31Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintpri31Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintpri31Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintpri31Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintpri31FieldCpupri31mapShift = 0
	RegisterCpuintpri31FieldCpupri31mapMask  = 0xf
)

// GetCpupri31map reg_core0_cpu_pri_31_map
func (r *RegisterCpuintpri31Type) GetCpupri31map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintpri31FieldCpupri31mapMask) >> RegisterCpuintpri31FieldCpupri31mapShift)
}

// SetCpupri31map reg_core0_cpu_pri_31_map
func (r *RegisterCpuintpri31Type) SetCpupri31map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintpri31FieldCpupri31mapMask)|(uint32(value)<<RegisterCpuintpri31FieldCpupri31mapShift))
}

// RegisterCpuintthreshType mac intr map register
type RegisterCpuintthreshType uint32

func (r *RegisterCpuintthreshType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintthreshType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintthreshType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintthreshType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintthreshType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintthreshFieldCpuintthreshShift = 0
	RegisterCpuintthreshFieldCpuintthreshMask  = 0xf
)

// GetCpuintthresh reg_core0_cpu_int_thresh
func (r *RegisterCpuintthreshType) GetCpuintthresh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintthreshFieldCpuintthreshMask) >> RegisterCpuintthreshFieldCpuintthreshShift)
}

// SetCpuintthresh reg_core0_cpu_int_thresh
func (r *RegisterCpuintthreshType) SetCpuintthresh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintthreshFieldCpuintthreshMask)|(uint32(value)<<RegisterCpuintthreshFieldCpuintthreshShift))
}

// RegisterInterruptregdateType mac intr map register
type RegisterInterruptregdateType uint32

func (r *RegisterInterruptregdateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInterruptregdateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInterruptregdateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInterruptregdateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInterruptregdateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInterruptregdateFieldInterruptregdateShift = 0
	RegisterInterruptregdateFieldInterruptregdateMask  = 0xfffffff
)

// GetInterruptregdate reg_core0_interrupt_reg_date
func (r *RegisterInterruptregdateType) GetInterruptregdate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInterruptregdateFieldInterruptregdateMask) >> RegisterInterruptregdateFieldInterruptregdateShift)
}

// SetInterruptregdate reg_core0_interrupt_reg_date
func (r *RegisterInterruptregdateType) SetInterruptregdate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInterruptregdateFieldInterruptregdateMask)|(uint32(value)<<RegisterInterruptregdateFieldInterruptregdateShift))
}
