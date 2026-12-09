//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package interrupt_core1

import (
	"unsafe"
	"volatile"
)

var (
	InterruptCore1 = (*_interruptCore1)(unsafe.Pointer(uintptr(0x600c2000)))
)

type _interruptCore1 struct {
	_                                    [2048]byte
	Appmacintrmap                        RegisterAppmacintrmapType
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
	Uhci0intrmap                         RegisterUhci0intrmapType
	Uhci1intrmap                         RegisterUhci1intrmapType
	Gpiointerruptpromap                  RegisterGpiointerruptpromapType
	Gpiointerruptpronmimap               RegisterGpiointerruptpronmimapType
	Gpiointerruptappmap                  RegisterGpiointerruptappmapType
	Gpiointerruptappnmimap               RegisterGpiointerruptappnmimapType
	Spiintr1map                          RegisterSpiintr1mapType
	Spiintr2map                          RegisterSpiintr2mapType
	Spiintr3map                          RegisterSpiintr3mapType
	Spiintr4map                          RegisterSpiintr4mapType
	Lcdcamintmap                         RegisterLcdcamintmapType
	I2s0intmap                           RegisterI2s0intmapType
	I2s1intmap                           RegisterI2s1intmapType
	Uartintrmap                          RegisterUartintrmapType
	Uart1intrmap                         RegisterUart1intrmapType
	Uart2intrmap                         RegisterUart2intrmapType
	Sdiohostinterruptmap                 RegisterSdiohostinterruptmapType
	Pwm0intrmap                          RegisterPwm0intrmapType
	Pwm1intrmap                          RegisterPwm1intrmapType
	Pwm2intrmap                          RegisterPwm2intrmapType
	Pwm3intrmap                          RegisterPwm3intrmapType
	Ledcintmap                           RegisterLedcintmapType
	Efuseintmap                          RegisterEfuseintmapType
	Canintmap                            RegisterCanintmapType
	Usbintrmap                           RegisterUsbintrmapType
	Rtccoreintrmap                       RegisterRtccoreintrmapType
	Rmtintrmap                           RegisterRmtintrmapType
	Pcntintrmap                          RegisterPcntintrmapType
	I2cext0intrmap                       RegisterI2cext0intrmapType
	I2cext1intrmap                       RegisterI2cext1intrmapType
	Spi2dmaintmap                        RegisterSpi2dmaintmapType
	Spi3dmaintmap                        RegisterSpi3dmaintmapType
	Spi4dmaintmap                        RegisterSpi4dmaintmapType
	Wdgintmap                            RegisterWdgintmapType
	Timerint1map                         RegisterTimerint1mapType
	Timerint2map                         RegisterTimerint2mapType
	Tgt0intmap                           RegisterTgt0intmapType
	Tgt1intmap                           RegisterTgt1intmapType
	Tgwdtintmap                          RegisterTgwdtintmapType
	Tg1t0intmap                          RegisterTg1t0intmapType
	Tg1t1intmap                          RegisterTg1t1intmapType
	Tg1wdtintmap                         RegisterTg1wdtintmapType
	Cacheiaintmap                        RegisterCacheiaintmapType
	Systimertarget0intmap                RegisterSystimertarget0intmapType
	Systimertarget1intmap                RegisterSystimertarget1intmapType
	Systimertarget2intmap                RegisterSystimertarget2intmapType
	Spimemrejectintrmap                  RegisterSpimemrejectintrmapType
	Dcachepreloadintmap                  RegisterDcachepreloadintmapType
	Icachepreloadintmap                  RegisterIcachepreloadintmapType
	Dcachesyncintmap                     RegisterDcachesyncintmapType
	Icachesyncintmap                     RegisterIcachesyncintmapType
	Apbadcintmap                         RegisterApbadcintmapType
	Dmainch0intmap                       RegisterDmainch0intmapType
	Dmainch1intmap                       RegisterDmainch1intmapType
	Dmainch2intmap                       RegisterDmainch2intmapType
	Dmainch3intmap                       RegisterDmainch3intmapType
	Dmainch4intmap                       RegisterDmainch4intmapType
	Dmaoutch0intmap                      RegisterDmaoutch0intmapType
	Dmaoutch1intmap                      RegisterDmaoutch1intmapType
	Dmaoutch2intmap                      RegisterDmaoutch2intmapType
	Dmaoutch3intmap                      RegisterDmaoutch3intmapType
	Dmaoutch4intmap                      RegisterDmaoutch4intmapType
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
	Core1iram0pmsmonitorviolateintrmap   RegisterCore1iram0pmsmonitorviolateintrmapType
	Core1dram0pmsmonitorviolateintrmap   RegisterCore1dram0pmsmonitorviolateintrmapType
	Core1pifpmsmonitorviolateintrmap     RegisterCore1pifpmsmonitorviolateintrmapType
	Core1pifpmsmonitorviolatesizeintrmap RegisterCore1pifpmsmonitorviolatesizeintrmapType
	Backuppmsviolateintrmap              RegisterBackuppmsviolateintrmapType
	Cachecore0acsintmap                  RegisterCachecore0acsintmapType
	Cachecore1acsintmap                  RegisterCachecore1acsintmapType
	Usbdeviceintmap                      RegisterUsbdeviceintmapType
	Peribackupintmap                     RegisterPeribackupintmapType
	Dmaextmemrejectintmap                RegisterDmaextmemrejectintmapType
	Appintrstatus0                       RegisterAppintrstatus0Type
	Appintrstatus1                       RegisterAppintrstatus1Type
	Appintrstatus2                       RegisterAppintrstatus2Type
	Appintrstatus3                       RegisterAppintrstatus3Type
	Clockgate                            RegisterClockgateType
	_                                    [1628]byte
	Date                                 RegisterDateType
}

// RegisterAppmacintrmapType mac interrupt configuration register
type RegisterAppmacintrmapType uint32

func (r *RegisterAppmacintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppmacintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppmacintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppmacintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppmacintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppmacintrmapFieldMacintrmapShift = 0
	RegisterAppmacintrmapFieldMacintrmapMask  = 0x1f
)

// GetMacintrmap this register used to map mac interrupt to one of core1's external interrupt
func (r *RegisterAppmacintrmapType) GetMacintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppmacintrmapFieldMacintrmapMask) >> RegisterAppmacintrmapFieldMacintrmapShift)
}

// SetMacintrmap this register used to map mac interrupt to one of core1's external interrupt
func (r *RegisterAppmacintrmapType) SetMacintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppmacintrmapFieldMacintrmapMask)|(uint32(value)<<RegisterAppmacintrmapFieldMacintrmapShift))
}

// RegisterMacnmimapType mac_nmi interrupt configuration register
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

// GetMacnmimap this register used to map_nmi interrupt to one of core1's external interrupt
func (r *RegisterMacnmimapType) GetMacnmimap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMacnmimapFieldMacnmimapMask) >> RegisterMacnmimapFieldMacnmimapShift)
}

// SetMacnmimap this register used to map_nmi interrupt to one of core1's external interrupt
func (r *RegisterMacnmimapType) SetMacnmimap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMacnmimapFieldMacnmimapMask)|(uint32(value)<<RegisterMacnmimapFieldMacnmimapShift))
}

// RegisterPwrintrmapType pwr interrupt configuration register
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

// GetPwrintrmap this register used to map pwr interrupt to one of core1's external interrupt
func (r *RegisterPwrintrmapType) GetPwrintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPwrintrmapFieldPwrintrmapMask) >> RegisterPwrintrmapFieldPwrintrmapShift)
}

// SetPwrintrmap this register used to map pwr interrupt to one of core1's external interrupt
func (r *RegisterPwrintrmapType) SetPwrintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPwrintrmapFieldPwrintrmapMask)|(uint32(value)<<RegisterPwrintrmapFieldPwrintrmapShift))
}

// RegisterBbintmapType bb interrupt configuration register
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

// GetBbintmap this register used to map bb interrupt to one of core1's external interrupt
func (r *RegisterBbintmapType) GetBbintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBbintmapFieldBbintmapMask) >> RegisterBbintmapFieldBbintmapShift)
}

// SetBbintmap this register used to map bb interrupt to one of core1's external interrupt
func (r *RegisterBbintmapType) SetBbintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBbintmapFieldBbintmapMask)|(uint32(value)<<RegisterBbintmapFieldBbintmapShift))
}

// RegisterBtmacintmapType bb_mac interrupt configuration register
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

// GetBtmacintmap this register used to map bb_mac interrupt to one of core1's external interrupt
func (r *RegisterBtmacintmapType) GetBtmacintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBtmacintmapFieldBtmacintmapMask) >> RegisterBtmacintmapFieldBtmacintmapShift)
}

// SetBtmacintmap this register used to map bb_mac interrupt to one of core1's external interrupt
func (r *RegisterBtmacintmapType) SetBtmacintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBtmacintmapFieldBtmacintmapMask)|(uint32(value)<<RegisterBtmacintmapFieldBtmacintmapShift))
}

// RegisterBtbbintmapType bt_bb interrupt configuration register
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

// GetBtbbintmap this register used to map bt_bb interrupt to one of core1's external interrupt
func (r *RegisterBtbbintmapType) GetBtbbintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBtbbintmapFieldBtbbintmapMask) >> RegisterBtbbintmapFieldBtbbintmapShift)
}

// SetBtbbintmap this register used to map bt_bb interrupt to one of core1's external interrupt
func (r *RegisterBtbbintmapType) SetBtbbintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBtbbintmapFieldBtbbintmapMask)|(uint32(value)<<RegisterBtbbintmapFieldBtbbintmapShift))
}

// RegisterBtbbnmimapType bt_bb_nmi interrupt configuration register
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

// GetBtbbnmimap this register used to map bb_bt_nmi interrupt to one of core1's external interrupt
func (r *RegisterBtbbnmimapType) GetBtbbnmimap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBtbbnmimapFieldBtbbnmimapMask) >> RegisterBtbbnmimapFieldBtbbnmimapShift)
}

// SetBtbbnmimap this register used to map bb_bt_nmi interrupt to one of core1's external interrupt
func (r *RegisterBtbbnmimapType) SetBtbbnmimap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBtbbnmimapFieldBtbbnmimapMask)|(uint32(value)<<RegisterBtbbnmimapFieldBtbbnmimapShift))
}

// RegisterRwbtirqmapType rwbt_irq interrupt configuration register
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

// GetRwbtirqmap this register used to map rwbt_irq interrupt to one of core1's external interrupt
func (r *RegisterRwbtirqmapType) GetRwbtirqmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRwbtirqmapFieldRwbtirqmapMask) >> RegisterRwbtirqmapFieldRwbtirqmapShift)
}

// SetRwbtirqmap this register used to map rwbt_irq interrupt to one of core1's external interrupt
func (r *RegisterRwbtirqmapType) SetRwbtirqmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRwbtirqmapFieldRwbtirqmapMask)|(uint32(value)<<RegisterRwbtirqmapFieldRwbtirqmapShift))
}

// RegisterRwbleirqmapType rwble_irq interrupt configuration register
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

// GetRwbleirqmap this register used to map rwble_irq interrupt to one of core1's external interrupt
func (r *RegisterRwbleirqmapType) GetRwbleirqmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRwbleirqmapFieldRwbleirqmapMask) >> RegisterRwbleirqmapFieldRwbleirqmapShift)
}

// SetRwbleirqmap this register used to map rwble_irq interrupt to one of core1's external interrupt
func (r *RegisterRwbleirqmapType) SetRwbleirqmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRwbleirqmapFieldRwbleirqmapMask)|(uint32(value)<<RegisterRwbleirqmapFieldRwbleirqmapShift))
}

// RegisterRwbtnmimapType rwbt_nmi interrupt configuration register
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

// GetRwbtnmimap this register used to map rwbt_nmi interupt to one of core1's external interrupt
func (r *RegisterRwbtnmimapType) GetRwbtnmimap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRwbtnmimapFieldRwbtnmimapMask) >> RegisterRwbtnmimapFieldRwbtnmimapShift)
}

// SetRwbtnmimap this register used to map rwbt_nmi interupt to one of core1's external interrupt
func (r *RegisterRwbtnmimapType) SetRwbtnmimap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRwbtnmimapFieldRwbtnmimapMask)|(uint32(value)<<RegisterRwbtnmimapFieldRwbtnmimapShift))
}

// RegisterRwblenmimapType rwble_nmi interrupt configuration register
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

// GetRwblenmimap this register used to map rwble_nmi interrupt to one of core1's external interrupt
func (r *RegisterRwblenmimapType) GetRwblenmimap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRwblenmimapFieldRwblenmimapMask) >> RegisterRwblenmimapFieldRwblenmimapShift)
}

// SetRwblenmimap this register used to map rwble_nmi interrupt to one of core1's external interrupt
func (r *RegisterRwblenmimapType) SetRwblenmimap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRwblenmimapFieldRwblenmimapMask)|(uint32(value)<<RegisterRwblenmimapFieldRwblenmimapShift))
}

// RegisterI2cmstintmapType i2c_mst interrupt configuration register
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

// GetI2cmstintmap this register used to map i2c_mst interrupt to one of core1's external interrupt
func (r *RegisterI2cmstintmapType) GetI2cmstintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterI2cmstintmapFieldI2cmstintmapMask) >> RegisterI2cmstintmapFieldI2cmstintmapShift)
}

// SetI2cmstintmap this register used to map i2c_mst interrupt to one of core1's external interrupt
func (r *RegisterI2cmstintmapType) SetI2cmstintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterI2cmstintmapFieldI2cmstintmapMask)|(uint32(value)<<RegisterI2cmstintmapFieldI2cmstintmapShift))
}

// RegisterSlc0intrmapType slc0 interrupt configuration register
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

// GetSlc0intrmap this register used to map slc0 interrupt to one of core1's external interrupt
func (r *RegisterSlc0intrmapType) GetSlc0intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSlc0intrmapFieldSlc0intrmapMask) >> RegisterSlc0intrmapFieldSlc0intrmapShift)
}

// SetSlc0intrmap this register used to map slc0 interrupt to one of core1's external interrupt
func (r *RegisterSlc0intrmapType) SetSlc0intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlc0intrmapFieldSlc0intrmapMask)|(uint32(value)<<RegisterSlc0intrmapFieldSlc0intrmapShift))
}

// RegisterSlc1intrmapType slc1 interrupt configuration register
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

// GetSlc1intrmap this register used to map slc1 interrupt to one of core1's external interrupt
func (r *RegisterSlc1intrmapType) GetSlc1intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSlc1intrmapFieldSlc1intrmapMask) >> RegisterSlc1intrmapFieldSlc1intrmapShift)
}

// SetSlc1intrmap this register used to map slc1 interrupt to one of core1's external interrupt
func (r *RegisterSlc1intrmapType) SetSlc1intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSlc1intrmapFieldSlc1intrmapMask)|(uint32(value)<<RegisterSlc1intrmapFieldSlc1intrmapShift))
}

// RegisterUhci0intrmapType uhci0 interrupt configuration register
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

// GetUhci0intrmap this register used to map uhci0 interrupt to one of core1's external interrupt
func (r *RegisterUhci0intrmapType) GetUhci0intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUhci0intrmapFieldUhci0intrmapMask) >> RegisterUhci0intrmapFieldUhci0intrmapShift)
}

// SetUhci0intrmap this register used to map uhci0 interrupt to one of core1's external interrupt
func (r *RegisterUhci0intrmapType) SetUhci0intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUhci0intrmapFieldUhci0intrmapMask)|(uint32(value)<<RegisterUhci0intrmapFieldUhci0intrmapShift))
}

// RegisterUhci1intrmapType uhci1 interrupt configuration register
type RegisterUhci1intrmapType uint32

func (r *RegisterUhci1intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUhci1intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUhci1intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUhci1intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUhci1intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUhci1intrmapFieldUhci1intrmapShift = 0
	RegisterUhci1intrmapFieldUhci1intrmapMask  = 0x1f
)

// GetUhci1intrmap this register used to map uhci1 interrupt to one of core1's external interrupt
func (r *RegisterUhci1intrmapType) GetUhci1intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUhci1intrmapFieldUhci1intrmapMask) >> RegisterUhci1intrmapFieldUhci1intrmapShift)
}

// SetUhci1intrmap this register used to map uhci1 interrupt to one of core1's external interrupt
func (r *RegisterUhci1intrmapType) SetUhci1intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUhci1intrmapFieldUhci1intrmapMask)|(uint32(value)<<RegisterUhci1intrmapFieldUhci1intrmapShift))
}

// RegisterGpiointerruptpromapType gpio_interrupt_pro interrupt configuration register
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

// GetGpiointerruptpromap this register used to map gpio_interrupt_pro interrupt to one of core1's external interrupt
func (r *RegisterGpiointerruptpromapType) GetGpiointerruptpromap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpiointerruptpromapFieldGpiointerruptpromapMask) >> RegisterGpiointerruptpromapFieldGpiointerruptpromapShift)
}

// SetGpiointerruptpromap this register used to map gpio_interrupt_pro interrupt to one of core1's external interrupt
func (r *RegisterGpiointerruptpromapType) SetGpiointerruptpromap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiointerruptpromapFieldGpiointerruptpromapMask)|(uint32(value)<<RegisterGpiointerruptpromapFieldGpiointerruptpromapShift))
}

// RegisterGpiointerruptpronmimapType gpio_interrupt_pro_nmi interrupt configuration register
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

// GetGpiointerruptpronmimap this register used to map gpio_interrupt_pro_nmi interrupt to one of core1's external interrupt
func (r *RegisterGpiointerruptpronmimapType) GetGpiointerruptpronmimap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpiointerruptpronmimapFieldGpiointerruptpronmimapMask) >> RegisterGpiointerruptpronmimapFieldGpiointerruptpronmimapShift)
}

// SetGpiointerruptpronmimap this register used to map gpio_interrupt_pro_nmi interrupt to one of core1's external interrupt
func (r *RegisterGpiointerruptpronmimapType) SetGpiointerruptpronmimap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiointerruptpronmimapFieldGpiointerruptpronmimapMask)|(uint32(value)<<RegisterGpiointerruptpronmimapFieldGpiointerruptpronmimapShift))
}

// RegisterGpiointerruptappmapType gpio_interrupt_app interrupt configuration register
type RegisterGpiointerruptappmapType uint32

func (r *RegisterGpiointerruptappmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpiointerruptappmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpiointerruptappmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpiointerruptappmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpiointerruptappmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpiointerruptappmapFieldGpiointerruptappmapShift = 0
	RegisterGpiointerruptappmapFieldGpiointerruptappmapMask  = 0x1f
)

// GetGpiointerruptappmap this register used to map gpio_interrupt_app interrupt to one of core1's external interrupt
func (r *RegisterGpiointerruptappmapType) GetGpiointerruptappmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpiointerruptappmapFieldGpiointerruptappmapMask) >> RegisterGpiointerruptappmapFieldGpiointerruptappmapShift)
}

// SetGpiointerruptappmap this register used to map gpio_interrupt_app interrupt to one of core1's external interrupt
func (r *RegisterGpiointerruptappmapType) SetGpiointerruptappmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiointerruptappmapFieldGpiointerruptappmapMask)|(uint32(value)<<RegisterGpiointerruptappmapFieldGpiointerruptappmapShift))
}

// RegisterGpiointerruptappnmimapType gpio_interrupt_app_nmi interrupt configuration register
type RegisterGpiointerruptappnmimapType uint32

func (r *RegisterGpiointerruptappnmimapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterGpiointerruptappnmimapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterGpiointerruptappnmimapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterGpiointerruptappnmimapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterGpiointerruptappnmimapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterGpiointerruptappnmimapFieldGpiointerruptappnmimapShift = 0
	RegisterGpiointerruptappnmimapFieldGpiointerruptappnmimapMask  = 0x1f
)

// GetGpiointerruptappnmimap this register used to map gpio_interrupt_app_nmi interrupt to one of core1's external interrupt
func (r *RegisterGpiointerruptappnmimapType) GetGpiointerruptappnmimap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterGpiointerruptappnmimapFieldGpiointerruptappnmimapMask) >> RegisterGpiointerruptappnmimapFieldGpiointerruptappnmimapShift)
}

// SetGpiointerruptappnmimap this register used to map gpio_interrupt_app_nmi interrupt to one of core1's external interrupt
func (r *RegisterGpiointerruptappnmimapType) SetGpiointerruptappnmimap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterGpiointerruptappnmimapFieldGpiointerruptappnmimapMask)|(uint32(value)<<RegisterGpiointerruptappnmimapFieldGpiointerruptappnmimapShift))
}

// RegisterSpiintr1mapType spi_intr_1 interrupt configuration register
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

// GetSpiintr1map this register used to map spi_intr_1 interrupt to one of core1's external interrupt
func (r *RegisterSpiintr1mapType) GetSpiintr1map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpiintr1mapFieldSpiintr1mapMask) >> RegisterSpiintr1mapFieldSpiintr1mapShift)
}

// SetSpiintr1map this register used to map spi_intr_1 interrupt to one of core1's external interrupt
func (r *RegisterSpiintr1mapType) SetSpiintr1map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpiintr1mapFieldSpiintr1mapMask)|(uint32(value)<<RegisterSpiintr1mapFieldSpiintr1mapShift))
}

// RegisterSpiintr2mapType spi_intr_2 interrupt configuration register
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

// GetSpiintr2map this register used to map spi_intr_2 interrupt to one of core1's external interrupt
func (r *RegisterSpiintr2mapType) GetSpiintr2map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpiintr2mapFieldSpiintr2mapMask) >> RegisterSpiintr2mapFieldSpiintr2mapShift)
}

// SetSpiintr2map this register used to map spi_intr_2 interrupt to one of core1's external interrupt
func (r *RegisterSpiintr2mapType) SetSpiintr2map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpiintr2mapFieldSpiintr2mapMask)|(uint32(value)<<RegisterSpiintr2mapFieldSpiintr2mapShift))
}

// RegisterSpiintr3mapType spi_intr_3 interrupt configuration register
type RegisterSpiintr3mapType uint32

func (r *RegisterSpiintr3mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpiintr3mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpiintr3mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpiintr3mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpiintr3mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpiintr3mapFieldSpiintr3mapShift = 0
	RegisterSpiintr3mapFieldSpiintr3mapMask  = 0x1f
)

// GetSpiintr3map this register used to map spi_intr_3 interrupt to one of core1's external interrupt
func (r *RegisterSpiintr3mapType) GetSpiintr3map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpiintr3mapFieldSpiintr3mapMask) >> RegisterSpiintr3mapFieldSpiintr3mapShift)
}

// SetSpiintr3map this register used to map spi_intr_3 interrupt to one of core1's external interrupt
func (r *RegisterSpiintr3mapType) SetSpiintr3map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpiintr3mapFieldSpiintr3mapMask)|(uint32(value)<<RegisterSpiintr3mapFieldSpiintr3mapShift))
}

// RegisterSpiintr4mapType spi_intr_4 interrupt configuration register
type RegisterSpiintr4mapType uint32

func (r *RegisterSpiintr4mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpiintr4mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpiintr4mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpiintr4mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpiintr4mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpiintr4mapFieldSpiintr4mapShift = 0
	RegisterSpiintr4mapFieldSpiintr4mapMask  = 0x1f
)

// GetSpiintr4map this register used to map spi_intr_4 interrupt to one of core1's external interrupt
func (r *RegisterSpiintr4mapType) GetSpiintr4map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpiintr4mapFieldSpiintr4mapMask) >> RegisterSpiintr4mapFieldSpiintr4mapShift)
}

// SetSpiintr4map this register used to map spi_intr_4 interrupt to one of core1's external interrupt
func (r *RegisterSpiintr4mapType) SetSpiintr4map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpiintr4mapFieldSpiintr4mapMask)|(uint32(value)<<RegisterSpiintr4mapFieldSpiintr4mapShift))
}

// RegisterLcdcamintmapType lcd_cam interrupt configuration register
type RegisterLcdcamintmapType uint32

func (r *RegisterLcdcamintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLcdcamintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLcdcamintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLcdcamintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLcdcamintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLcdcamintmapFieldLcdcamintmapShift = 0
	RegisterLcdcamintmapFieldLcdcamintmapMask  = 0x1f
)

// GetLcdcamintmap this register used to map lcd_cam interrupt to one of core1's external interrupt
func (r *RegisterLcdcamintmapType) GetLcdcamintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLcdcamintmapFieldLcdcamintmapMask) >> RegisterLcdcamintmapFieldLcdcamintmapShift)
}

// SetLcdcamintmap this register used to map lcd_cam interrupt to one of core1's external interrupt
func (r *RegisterLcdcamintmapType) SetLcdcamintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLcdcamintmapFieldLcdcamintmapMask)|(uint32(value)<<RegisterLcdcamintmapFieldLcdcamintmapShift))
}

// RegisterI2s0intmapType i2s0 interrupt configuration register
type RegisterI2s0intmapType uint32

func (r *RegisterI2s0intmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterI2s0intmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterI2s0intmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterI2s0intmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterI2s0intmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterI2s0intmapFieldI2s0intmapShift = 0
	RegisterI2s0intmapFieldI2s0intmapMask  = 0x1f
)

// GetI2s0intmap this register used to map i2s0 interrupt to one of core1's external interrupt
func (r *RegisterI2s0intmapType) GetI2s0intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterI2s0intmapFieldI2s0intmapMask) >> RegisterI2s0intmapFieldI2s0intmapShift)
}

// SetI2s0intmap this register used to map i2s0 interrupt to one of core1's external interrupt
func (r *RegisterI2s0intmapType) SetI2s0intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterI2s0intmapFieldI2s0intmapMask)|(uint32(value)<<RegisterI2s0intmapFieldI2s0intmapShift))
}

// RegisterI2s1intmapType i2s1 interrupt configuration register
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

// GetI2s1intmap this register used to map i2s1 interrupt to one of core1's external interrupt
func (r *RegisterI2s1intmapType) GetI2s1intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterI2s1intmapFieldI2s1intmapMask) >> RegisterI2s1intmapFieldI2s1intmapShift)
}

// SetI2s1intmap this register used to map i2s1 interrupt to one of core1's external interrupt
func (r *RegisterI2s1intmapType) SetI2s1intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterI2s1intmapFieldI2s1intmapMask)|(uint32(value)<<RegisterI2s1intmapFieldI2s1intmapShift))
}

// RegisterUartintrmapType uart interrupt configuration register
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

// GetUartintrmap this register used to map uart interrupt to one of core1's external interrupt
func (r *RegisterUartintrmapType) GetUartintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUartintrmapFieldUartintrmapMask) >> RegisterUartintrmapFieldUartintrmapShift)
}

// SetUartintrmap this register used to map uart interrupt to one of core1's external interrupt
func (r *RegisterUartintrmapType) SetUartintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUartintrmapFieldUartintrmapMask)|(uint32(value)<<RegisterUartintrmapFieldUartintrmapShift))
}

// RegisterUart1intrmapType uart1 interrupt configuration register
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

// GetUart1intrmap this register used to map uart1 interrupt to one of core1's external interrupt
func (r *RegisterUart1intrmapType) GetUart1intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUart1intrmapFieldUart1intrmapMask) >> RegisterUart1intrmapFieldUart1intrmapShift)
}

// SetUart1intrmap this register used to map uart1 interrupt to one of core1's external interrupt
func (r *RegisterUart1intrmapType) SetUart1intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUart1intrmapFieldUart1intrmapMask)|(uint32(value)<<RegisterUart1intrmapFieldUart1intrmapShift))
}

// RegisterUart2intrmapType uart2 interrupt configuration register
type RegisterUart2intrmapType uint32

func (r *RegisterUart2intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUart2intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUart2intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUart2intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUart2intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUart2intrmapFieldUart2intrmapShift = 0
	RegisterUart2intrmapFieldUart2intrmapMask  = 0x1f
)

// GetUart2intrmap this register used to map uart2 interrupt to one of core1's external interrupt
func (r *RegisterUart2intrmapType) GetUart2intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUart2intrmapFieldUart2intrmapMask) >> RegisterUart2intrmapFieldUart2intrmapShift)
}

// SetUart2intrmap this register used to map uart2 interrupt to one of core1's external interrupt
func (r *RegisterUart2intrmapType) SetUart2intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUart2intrmapFieldUart2intrmapMask)|(uint32(value)<<RegisterUart2intrmapFieldUart2intrmapShift))
}

// RegisterSdiohostinterruptmapType sdio_host interrupt configuration register
type RegisterSdiohostinterruptmapType uint32

func (r *RegisterSdiohostinterruptmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSdiohostinterruptmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSdiohostinterruptmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSdiohostinterruptmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSdiohostinterruptmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSdiohostinterruptmapFieldSdiohostinterruptmapShift = 0
	RegisterSdiohostinterruptmapFieldSdiohostinterruptmapMask  = 0x1f
)

// GetSdiohostinterruptmap this register used to map sdio_host interrupt to one of core1's external interrupt
func (r *RegisterSdiohostinterruptmapType) GetSdiohostinterruptmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdiohostinterruptmapFieldSdiohostinterruptmapMask) >> RegisterSdiohostinterruptmapFieldSdiohostinterruptmapShift)
}

// SetSdiohostinterruptmap this register used to map sdio_host interrupt to one of core1's external interrupt
func (r *RegisterSdiohostinterruptmapType) SetSdiohostinterruptmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdiohostinterruptmapFieldSdiohostinterruptmapMask)|(uint32(value)<<RegisterSdiohostinterruptmapFieldSdiohostinterruptmapShift))
}

// RegisterPwm0intrmapType pwm0 interrupt configuration register
type RegisterPwm0intrmapType uint32

func (r *RegisterPwm0intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPwm0intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPwm0intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPwm0intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPwm0intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPwm0intrmapFieldPwm0intrmapShift = 0
	RegisterPwm0intrmapFieldPwm0intrmapMask  = 0x1f
)

// GetPwm0intrmap this register used to map pwm0 interrupt to one of core1's external interrupt
func (r *RegisterPwm0intrmapType) GetPwm0intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPwm0intrmapFieldPwm0intrmapMask) >> RegisterPwm0intrmapFieldPwm0intrmapShift)
}

// SetPwm0intrmap this register used to map pwm0 interrupt to one of core1's external interrupt
func (r *RegisterPwm0intrmapType) SetPwm0intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPwm0intrmapFieldPwm0intrmapMask)|(uint32(value)<<RegisterPwm0intrmapFieldPwm0intrmapShift))
}

// RegisterPwm1intrmapType pwm1 interrupt configuration register
type RegisterPwm1intrmapType uint32

func (r *RegisterPwm1intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPwm1intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPwm1intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPwm1intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPwm1intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPwm1intrmapFieldPwm1intrmapShift = 0
	RegisterPwm1intrmapFieldPwm1intrmapMask  = 0x1f
)

// GetPwm1intrmap this register used to map pwm1 interrupt to one of core1's external interrupt
func (r *RegisterPwm1intrmapType) GetPwm1intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPwm1intrmapFieldPwm1intrmapMask) >> RegisterPwm1intrmapFieldPwm1intrmapShift)
}

// SetPwm1intrmap this register used to map pwm1 interrupt to one of core1's external interrupt
func (r *RegisterPwm1intrmapType) SetPwm1intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPwm1intrmapFieldPwm1intrmapMask)|(uint32(value)<<RegisterPwm1intrmapFieldPwm1intrmapShift))
}

// RegisterPwm2intrmapType pwm2 interrupt configuration register
type RegisterPwm2intrmapType uint32

func (r *RegisterPwm2intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPwm2intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPwm2intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPwm2intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPwm2intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPwm2intrmapFieldPwm2intrmapShift = 0
	RegisterPwm2intrmapFieldPwm2intrmapMask  = 0x1f
)

// GetPwm2intrmap this register used to map pwm2 interrupt to one of core1's external interrupt
func (r *RegisterPwm2intrmapType) GetPwm2intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPwm2intrmapFieldPwm2intrmapMask) >> RegisterPwm2intrmapFieldPwm2intrmapShift)
}

// SetPwm2intrmap this register used to map pwm2 interrupt to one of core1's external interrupt
func (r *RegisterPwm2intrmapType) SetPwm2intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPwm2intrmapFieldPwm2intrmapMask)|(uint32(value)<<RegisterPwm2intrmapFieldPwm2intrmapShift))
}

// RegisterPwm3intrmapType pwm3 interrupt configuration register
type RegisterPwm3intrmapType uint32

func (r *RegisterPwm3intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPwm3intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPwm3intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPwm3intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPwm3intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPwm3intrmapFieldPwm3intrmapShift = 0
	RegisterPwm3intrmapFieldPwm3intrmapMask  = 0x1f
)

// GetPwm3intrmap this register used to map pwm3 interrupt to one of core1's external interrupt
func (r *RegisterPwm3intrmapType) GetPwm3intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPwm3intrmapFieldPwm3intrmapMask) >> RegisterPwm3intrmapFieldPwm3intrmapShift)
}

// SetPwm3intrmap this register used to map pwm3 interrupt to one of core1's external interrupt
func (r *RegisterPwm3intrmapType) SetPwm3intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPwm3intrmapFieldPwm3intrmapMask)|(uint32(value)<<RegisterPwm3intrmapFieldPwm3intrmapShift))
}

// RegisterLedcintmapType ledc interrupt configuration register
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

// GetLedcintmap this register used to map ledc interrupt to one of core1's external interrupt
func (r *RegisterLedcintmapType) GetLedcintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLedcintmapFieldLedcintmapMask) >> RegisterLedcintmapFieldLedcintmapShift)
}

// SetLedcintmap this register used to map ledc interrupt to one of core1's external interrupt
func (r *RegisterLedcintmapType) SetLedcintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLedcintmapFieldLedcintmapMask)|(uint32(value)<<RegisterLedcintmapFieldLedcintmapShift))
}

// RegisterEfuseintmapType efuse interrupt configuration register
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

// GetEfuseintmap this register used to map efuse interrupt to one of core1's external interrupt
func (r *RegisterEfuseintmapType) GetEfuseintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEfuseintmapFieldEfuseintmapMask) >> RegisterEfuseintmapFieldEfuseintmapShift)
}

// SetEfuseintmap this register used to map efuse interrupt to one of core1's external interrupt
func (r *RegisterEfuseintmapType) SetEfuseintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEfuseintmapFieldEfuseintmapMask)|(uint32(value)<<RegisterEfuseintmapFieldEfuseintmapShift))
}

// RegisterCanintmapType can interrupt configuration register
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

// GetCanintmap this register used to map can interrupt to one of core1's external interrupt
func (r *RegisterCanintmapType) GetCanintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCanintmapFieldCanintmapMask) >> RegisterCanintmapFieldCanintmapShift)
}

// SetCanintmap this register used to map can interrupt to one of core1's external interrupt
func (r *RegisterCanintmapType) SetCanintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCanintmapFieldCanintmapMask)|(uint32(value)<<RegisterCanintmapFieldCanintmapShift))
}

// RegisterUsbintrmapType usb interrupt configuration register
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

// GetUsbintrmap this register used to map usb interrupt to one of core1's external interrupt
func (r *RegisterUsbintrmapType) GetUsbintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUsbintrmapFieldUsbintrmapMask) >> RegisterUsbintrmapFieldUsbintrmapShift)
}

// SetUsbintrmap this register used to map usb interrupt to one of core1's external interrupt
func (r *RegisterUsbintrmapType) SetUsbintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUsbintrmapFieldUsbintrmapMask)|(uint32(value)<<RegisterUsbintrmapFieldUsbintrmapShift))
}

// RegisterRtccoreintrmapType rtc_core interrupt configuration register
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

// GetRtccoreintrmap this register used to map rtc_core interrupt to one of core1's external interrupt
func (r *RegisterRtccoreintrmapType) GetRtccoreintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRtccoreintrmapFieldRtccoreintrmapMask) >> RegisterRtccoreintrmapFieldRtccoreintrmapShift)
}

// SetRtccoreintrmap this register used to map rtc_core interrupt to one of core1's external interrupt
func (r *RegisterRtccoreintrmapType) SetRtccoreintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRtccoreintrmapFieldRtccoreintrmapMask)|(uint32(value)<<RegisterRtccoreintrmapFieldRtccoreintrmapShift))
}

// RegisterRmtintrmapType rmt interrupt configuration register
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

// GetRmtintrmap this register used to map rmt interrupt to one of core1's external interrupt
func (r *RegisterRmtintrmapType) GetRmtintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRmtintrmapFieldRmtintrmapMask) >> RegisterRmtintrmapFieldRmtintrmapShift)
}

// SetRmtintrmap this register used to map rmt interrupt to one of core1's external interrupt
func (r *RegisterRmtintrmapType) SetRmtintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRmtintrmapFieldRmtintrmapMask)|(uint32(value)<<RegisterRmtintrmapFieldRmtintrmapShift))
}

// RegisterPcntintrmapType pcnt interrupt configuration register
type RegisterPcntintrmapType uint32

func (r *RegisterPcntintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPcntintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPcntintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPcntintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPcntintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPcntintrmapFieldPcntintrmapShift = 0
	RegisterPcntintrmapFieldPcntintrmapMask  = 0x1f
)

// GetPcntintrmap this register used to map pcnt interrupt to one of core1's external interrupt
func (r *RegisterPcntintrmapType) GetPcntintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPcntintrmapFieldPcntintrmapMask) >> RegisterPcntintrmapFieldPcntintrmapShift)
}

// SetPcntintrmap this register used to map pcnt interrupt to one of core1's external interrupt
func (r *RegisterPcntintrmapType) SetPcntintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPcntintrmapFieldPcntintrmapMask)|(uint32(value)<<RegisterPcntintrmapFieldPcntintrmapShift))
}

// RegisterI2cext0intrmapType i2c_ext0 interrupt configuration register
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

// GetI2cext0intrmap this register used to map i2c_ext0 interrupt to one of core1's external interrupt
func (r *RegisterI2cext0intrmapType) GetI2cext0intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterI2cext0intrmapFieldI2cext0intrmapMask) >> RegisterI2cext0intrmapFieldI2cext0intrmapShift)
}

// SetI2cext0intrmap this register used to map i2c_ext0 interrupt to one of core1's external interrupt
func (r *RegisterI2cext0intrmapType) SetI2cext0intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterI2cext0intrmapFieldI2cext0intrmapMask)|(uint32(value)<<RegisterI2cext0intrmapFieldI2cext0intrmapShift))
}

// RegisterI2cext1intrmapType i2c_ext1 interrupt configuration register
type RegisterI2cext1intrmapType uint32

func (r *RegisterI2cext1intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterI2cext1intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterI2cext1intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterI2cext1intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterI2cext1intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterI2cext1intrmapFieldI2cext1intrmapShift = 0
	RegisterI2cext1intrmapFieldI2cext1intrmapMask  = 0x1f
)

// GetI2cext1intrmap this register used to map i2c_ext1 interrupt to one of core1's external interrupt
func (r *RegisterI2cext1intrmapType) GetI2cext1intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterI2cext1intrmapFieldI2cext1intrmapMask) >> RegisterI2cext1intrmapFieldI2cext1intrmapShift)
}

// SetI2cext1intrmap this register used to map i2c_ext1 interrupt to one of core1's external interrupt
func (r *RegisterI2cext1intrmapType) SetI2cext1intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterI2cext1intrmapFieldI2cext1intrmapMask)|(uint32(value)<<RegisterI2cext1intrmapFieldI2cext1intrmapShift))
}

// RegisterSpi2dmaintmapType spi2_dma interrupt configuration register
type RegisterSpi2dmaintmapType uint32

func (r *RegisterSpi2dmaintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpi2dmaintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpi2dmaintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpi2dmaintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpi2dmaintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpi2dmaintmapFieldSpi2dmaintmapShift = 0
	RegisterSpi2dmaintmapFieldSpi2dmaintmapMask  = 0x1f
)

// GetSpi2dmaintmap this register used to map spi2_dma interrupt to one of core1's external interrupt
func (r *RegisterSpi2dmaintmapType) GetSpi2dmaintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpi2dmaintmapFieldSpi2dmaintmapMask) >> RegisterSpi2dmaintmapFieldSpi2dmaintmapShift)
}

// SetSpi2dmaintmap this register used to map spi2_dma interrupt to one of core1's external interrupt
func (r *RegisterSpi2dmaintmapType) SetSpi2dmaintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpi2dmaintmapFieldSpi2dmaintmapMask)|(uint32(value)<<RegisterSpi2dmaintmapFieldSpi2dmaintmapShift))
}

// RegisterSpi3dmaintmapType spi3_dma interrupt configuration register
type RegisterSpi3dmaintmapType uint32

func (r *RegisterSpi3dmaintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpi3dmaintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpi3dmaintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpi3dmaintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpi3dmaintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpi3dmaintmapFieldSpi3dmaintmapShift = 0
	RegisterSpi3dmaintmapFieldSpi3dmaintmapMask  = 0x1f
)

// GetSpi3dmaintmap this register used to map spi3_dma interrupt to one of core1's external interrupt
func (r *RegisterSpi3dmaintmapType) GetSpi3dmaintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpi3dmaintmapFieldSpi3dmaintmapMask) >> RegisterSpi3dmaintmapFieldSpi3dmaintmapShift)
}

// SetSpi3dmaintmap this register used to map spi3_dma interrupt to one of core1's external interrupt
func (r *RegisterSpi3dmaintmapType) SetSpi3dmaintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpi3dmaintmapFieldSpi3dmaintmapMask)|(uint32(value)<<RegisterSpi3dmaintmapFieldSpi3dmaintmapShift))
}

// RegisterSpi4dmaintmapType spi4_dma interrupt configuration register
type RegisterSpi4dmaintmapType uint32

func (r *RegisterSpi4dmaintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpi4dmaintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpi4dmaintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpi4dmaintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpi4dmaintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpi4dmaintmapFieldSpi4dmaintmapShift = 0
	RegisterSpi4dmaintmapFieldSpi4dmaintmapMask  = 0x1f
)

// GetSpi4dmaintmap this register used to map spi4_dma interrupt to one of core1's external interrupt
func (r *RegisterSpi4dmaintmapType) GetSpi4dmaintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpi4dmaintmapFieldSpi4dmaintmapMask) >> RegisterSpi4dmaintmapFieldSpi4dmaintmapShift)
}

// SetSpi4dmaintmap this register used to map spi4_dma interrupt to one of core1's external interrupt
func (r *RegisterSpi4dmaintmapType) SetSpi4dmaintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpi4dmaintmapFieldSpi4dmaintmapMask)|(uint32(value)<<RegisterSpi4dmaintmapFieldSpi4dmaintmapShift))
}

// RegisterWdgintmapType wdg interrupt configuration register
type RegisterWdgintmapType uint32

func (r *RegisterWdgintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWdgintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWdgintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWdgintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWdgintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWdgintmapFieldWdgintmapShift = 0
	RegisterWdgintmapFieldWdgintmapMask  = 0x1f
)

// GetWdgintmap this register used to map wdg interrupt to one of core1's external interrupt
func (r *RegisterWdgintmapType) GetWdgintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWdgintmapFieldWdgintmapMask) >> RegisterWdgintmapFieldWdgintmapShift)
}

// SetWdgintmap this register used to map wdg interrupt to one of core1's external interrupt
func (r *RegisterWdgintmapType) SetWdgintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWdgintmapFieldWdgintmapMask)|(uint32(value)<<RegisterWdgintmapFieldWdgintmapShift))
}

// RegisterTimerint1mapType timer_int1 interrupt configuration register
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

// GetTimerint1map this register used to map timer_int1 interrupt to one of core1's external interrupt
func (r *RegisterTimerint1mapType) GetTimerint1map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimerint1mapFieldTimerint1mapMask) >> RegisterTimerint1mapFieldTimerint1mapShift)
}

// SetTimerint1map this register used to map timer_int1 interrupt to one of core1's external interrupt
func (r *RegisterTimerint1mapType) SetTimerint1map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimerint1mapFieldTimerint1mapMask)|(uint32(value)<<RegisterTimerint1mapFieldTimerint1mapShift))
}

// RegisterTimerint2mapType timer_int2 interrupt configuration register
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

// GetTimerint2map this register used to map timer_int2 interrupt to one of core1's external interrupt
func (r *RegisterTimerint2mapType) GetTimerint2map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimerint2mapFieldTimerint2mapMask) >> RegisterTimerint2mapFieldTimerint2mapShift)
}

// SetTimerint2map this register used to map timer_int2 interrupt to one of core1's external interrupt
func (r *RegisterTimerint2mapType) SetTimerint2map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimerint2mapFieldTimerint2mapMask)|(uint32(value)<<RegisterTimerint2mapFieldTimerint2mapShift))
}

// RegisterTgt0intmapType tg_t0 interrupt configuration register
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

// GetTgt0intmap this register used to map tg_t0 interrupt to one of core1's external interrupt
func (r *RegisterTgt0intmapType) GetTgt0intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTgt0intmapFieldTgt0intmapMask) >> RegisterTgt0intmapFieldTgt0intmapShift)
}

// SetTgt0intmap this register used to map tg_t0 interrupt to one of core1's external interrupt
func (r *RegisterTgt0intmapType) SetTgt0intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTgt0intmapFieldTgt0intmapMask)|(uint32(value)<<RegisterTgt0intmapFieldTgt0intmapShift))
}

// RegisterTgt1intmapType tg_t1 interrupt configuration register
type RegisterTgt1intmapType uint32

func (r *RegisterTgt1intmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTgt1intmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTgt1intmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTgt1intmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTgt1intmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTgt1intmapFieldTgt1intmapShift = 0
	RegisterTgt1intmapFieldTgt1intmapMask  = 0x1f
)

// GetTgt1intmap this register used to map tg_t1 interrupt to one of core1's external interrupt
func (r *RegisterTgt1intmapType) GetTgt1intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTgt1intmapFieldTgt1intmapMask) >> RegisterTgt1intmapFieldTgt1intmapShift)
}

// SetTgt1intmap this register used to map tg_t1 interrupt to one of core1's external interrupt
func (r *RegisterTgt1intmapType) SetTgt1intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTgt1intmapFieldTgt1intmapMask)|(uint32(value)<<RegisterTgt1intmapFieldTgt1intmapShift))
}

// RegisterTgwdtintmapType tg_wdt interrupt configuration register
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

// GetTgwdtintmap this register used to map rg_wdt interrupt to one of core1's external interrupt
func (r *RegisterTgwdtintmapType) GetTgwdtintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTgwdtintmapFieldTgwdtintmapMask) >> RegisterTgwdtintmapFieldTgwdtintmapShift)
}

// SetTgwdtintmap this register used to map rg_wdt interrupt to one of core1's external interrupt
func (r *RegisterTgwdtintmapType) SetTgwdtintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTgwdtintmapFieldTgwdtintmapMask)|(uint32(value)<<RegisterTgwdtintmapFieldTgwdtintmapShift))
}

// RegisterTg1t0intmapType tg1_t0 interrupt configuration register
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

// GetTg1t0intmap this register used to map tg1_t0 interrupt to one of core1's external interrupt
func (r *RegisterTg1t0intmapType) GetTg1t0intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTg1t0intmapFieldTg1t0intmapMask) >> RegisterTg1t0intmapFieldTg1t0intmapShift)
}

// SetTg1t0intmap this register used to map tg1_t0 interrupt to one of core1's external interrupt
func (r *RegisterTg1t0intmapType) SetTg1t0intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTg1t0intmapFieldTg1t0intmapMask)|(uint32(value)<<RegisterTg1t0intmapFieldTg1t0intmapShift))
}

// RegisterTg1t1intmapType tg1_t1 interrupt configuration register
type RegisterTg1t1intmapType uint32

func (r *RegisterTg1t1intmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTg1t1intmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTg1t1intmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTg1t1intmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTg1t1intmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTg1t1intmapFieldTg1t1intmapShift = 0
	RegisterTg1t1intmapFieldTg1t1intmapMask  = 0x1f
)

// GetTg1t1intmap this register used to map tg1_t1 interrupt to one of core1's external interrupt
func (r *RegisterTg1t1intmapType) GetTg1t1intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTg1t1intmapFieldTg1t1intmapMask) >> RegisterTg1t1intmapFieldTg1t1intmapShift)
}

// SetTg1t1intmap this register used to map tg1_t1 interrupt to one of core1's external interrupt
func (r *RegisterTg1t1intmapType) SetTg1t1intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTg1t1intmapFieldTg1t1intmapMask)|(uint32(value)<<RegisterTg1t1intmapFieldTg1t1intmapShift))
}

// RegisterTg1wdtintmapType tg1_wdt interrupt configuration register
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

// GetTg1wdtintmap this register used to map tg1_wdt interrupt to one of core1's external interrupt
func (r *RegisterTg1wdtintmapType) GetTg1wdtintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTg1wdtintmapFieldTg1wdtintmapMask) >> RegisterTg1wdtintmapFieldTg1wdtintmapShift)
}

// SetTg1wdtintmap this register used to map tg1_wdt interrupt to one of core1's external interrupt
func (r *RegisterTg1wdtintmapType) SetTg1wdtintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTg1wdtintmapFieldTg1wdtintmapMask)|(uint32(value)<<RegisterTg1wdtintmapFieldTg1wdtintmapShift))
}

// RegisterCacheiaintmapType cache_ia interrupt configuration register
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

// GetCacheiaintmap this register used to map cache_ia interrupt to one of core1's external interrupt
func (r *RegisterCacheiaintmapType) GetCacheiaintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCacheiaintmapFieldCacheiaintmapMask) >> RegisterCacheiaintmapFieldCacheiaintmapShift)
}

// SetCacheiaintmap this register used to map cache_ia interrupt to one of core1's external interrupt
func (r *RegisterCacheiaintmapType) SetCacheiaintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCacheiaintmapFieldCacheiaintmapMask)|(uint32(value)<<RegisterCacheiaintmapFieldCacheiaintmapShift))
}

// RegisterSystimertarget0intmapType systimer_target0 interrupt configuration register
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

// GetSystimertarget0intmap this register used to map systimer_target0 interrupt to one of core1's external interrupt
func (r *RegisterSystimertarget0intmapType) GetSystimertarget0intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSystimertarget0intmapFieldSystimertarget0intmapMask) >> RegisterSystimertarget0intmapFieldSystimertarget0intmapShift)
}

// SetSystimertarget0intmap this register used to map systimer_target0 interrupt to one of core1's external interrupt
func (r *RegisterSystimertarget0intmapType) SetSystimertarget0intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSystimertarget0intmapFieldSystimertarget0intmapMask)|(uint32(value)<<RegisterSystimertarget0intmapFieldSystimertarget0intmapShift))
}

// RegisterSystimertarget1intmapType systimer_target1 interrupt configuration register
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

// GetSystimertarget1intmap this register used to map systimer_target1 interrupt to one of core1's external interrupt
func (r *RegisterSystimertarget1intmapType) GetSystimertarget1intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSystimertarget1intmapFieldSystimertarget1intmapMask) >> RegisterSystimertarget1intmapFieldSystimertarget1intmapShift)
}

// SetSystimertarget1intmap this register used to map systimer_target1 interrupt to one of core1's external interrupt
func (r *RegisterSystimertarget1intmapType) SetSystimertarget1intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSystimertarget1intmapFieldSystimertarget1intmapMask)|(uint32(value)<<RegisterSystimertarget1intmapFieldSystimertarget1intmapShift))
}

// RegisterSystimertarget2intmapType systimer_target2 interrupt configuration register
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

// GetSystimertarget2intmap this register used to map systimer_target2 interrupt to one of core1's external interrupt
func (r *RegisterSystimertarget2intmapType) GetSystimertarget2intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSystimertarget2intmapFieldSystimertarget2intmapMask) >> RegisterSystimertarget2intmapFieldSystimertarget2intmapShift)
}

// SetSystimertarget2intmap this register used to map systimer_target2 interrupt to one of core1's external interrupt
func (r *RegisterSystimertarget2intmapType) SetSystimertarget2intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSystimertarget2intmapFieldSystimertarget2intmapMask)|(uint32(value)<<RegisterSystimertarget2intmapFieldSystimertarget2intmapShift))
}

// RegisterSpimemrejectintrmapType spi_mem_reject interrupt configuration register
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

// GetSpimemrejectintrmap this register used to map spi_mem_reject interrupt to one of core1's external interrupt
func (r *RegisterSpimemrejectintrmapType) GetSpimemrejectintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpimemrejectintrmapFieldSpimemrejectintrmapMask) >> RegisterSpimemrejectintrmapFieldSpimemrejectintrmapShift)
}

// SetSpimemrejectintrmap this register used to map spi_mem_reject interrupt to one of core1's external interrupt
func (r *RegisterSpimemrejectintrmapType) SetSpimemrejectintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpimemrejectintrmapFieldSpimemrejectintrmapMask)|(uint32(value)<<RegisterSpimemrejectintrmapFieldSpimemrejectintrmapShift))
}

// RegisterDcachepreloadintmapType dcache_prelaod interrupt configuration register
type RegisterDcachepreloadintmapType uint32

func (r *RegisterDcachepreloadintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcachepreloadintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcachepreloadintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcachepreloadintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcachepreloadintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcachepreloadintmapFieldDcachepreloadintmapShift = 0
	RegisterDcachepreloadintmapFieldDcachepreloadintmapMask  = 0x1f
)

// GetDcachepreloadintmap this register used to map dcache_prelaod interrupt to one of core1's external interrupt
func (r *RegisterDcachepreloadintmapType) GetDcachepreloadintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDcachepreloadintmapFieldDcachepreloadintmapMask) >> RegisterDcachepreloadintmapFieldDcachepreloadintmapShift)
}

// SetDcachepreloadintmap this register used to map dcache_prelaod interrupt to one of core1's external interrupt
func (r *RegisterDcachepreloadintmapType) SetDcachepreloadintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcachepreloadintmapFieldDcachepreloadintmapMask)|(uint32(value)<<RegisterDcachepreloadintmapFieldDcachepreloadintmapShift))
}

// RegisterIcachepreloadintmapType icache_preload interrupt configuration register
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

// GetIcachepreloadintmap this register used to map icache_preload interrupt to one of core1's external interrupt
func (r *RegisterIcachepreloadintmapType) GetIcachepreloadintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIcachepreloadintmapFieldIcachepreloadintmapMask) >> RegisterIcachepreloadintmapFieldIcachepreloadintmapShift)
}

// SetIcachepreloadintmap this register used to map icache_preload interrupt to one of core1's external interrupt
func (r *RegisterIcachepreloadintmapType) SetIcachepreloadintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcachepreloadintmapFieldIcachepreloadintmapMask)|(uint32(value)<<RegisterIcachepreloadintmapFieldIcachepreloadintmapShift))
}

// RegisterDcachesyncintmapType dcache_sync interrupt configuration register
type RegisterDcachesyncintmapType uint32

func (r *RegisterDcachesyncintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcachesyncintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcachesyncintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcachesyncintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcachesyncintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcachesyncintmapFieldDcachesyncintmapShift = 0
	RegisterDcachesyncintmapFieldDcachesyncintmapMask  = 0x1f
)

// GetDcachesyncintmap this register used to map dcache_sync interrupt to one of core1's external interrupt
func (r *RegisterDcachesyncintmapType) GetDcachesyncintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDcachesyncintmapFieldDcachesyncintmapMask) >> RegisterDcachesyncintmapFieldDcachesyncintmapShift)
}

// SetDcachesyncintmap this register used to map dcache_sync interrupt to one of core1's external interrupt
func (r *RegisterDcachesyncintmapType) SetDcachesyncintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcachesyncintmapFieldDcachesyncintmapMask)|(uint32(value)<<RegisterDcachesyncintmapFieldDcachesyncintmapShift))
}

// RegisterIcachesyncintmapType icache_sync interrupt configuration register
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

// GetIcachesyncintmap this register used to map icache_sync interrupt to one of core1's external interrupt
func (r *RegisterIcachesyncintmapType) GetIcachesyncintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIcachesyncintmapFieldIcachesyncintmapMask) >> RegisterIcachesyncintmapFieldIcachesyncintmapShift)
}

// SetIcachesyncintmap this register used to map icache_sync interrupt to one of core1's external interrupt
func (r *RegisterIcachesyncintmapType) SetIcachesyncintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIcachesyncintmapFieldIcachesyncintmapMask)|(uint32(value)<<RegisterIcachesyncintmapFieldIcachesyncintmapShift))
}

// RegisterApbadcintmapType apb_adc interrupt configuration register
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

// GetApbadcintmap this register used to map apb_adc interrupt to one of core1's external interrupt
func (r *RegisterApbadcintmapType) GetApbadcintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApbadcintmapFieldApbadcintmapMask) >> RegisterApbadcintmapFieldApbadcintmapShift)
}

// SetApbadcintmap this register used to map apb_adc interrupt to one of core1's external interrupt
func (r *RegisterApbadcintmapType) SetApbadcintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApbadcintmapFieldApbadcintmapMask)|(uint32(value)<<RegisterApbadcintmapFieldApbadcintmapShift))
}

// RegisterDmainch0intmapType dma_in_ch0 interrupt configuration register
type RegisterDmainch0intmapType uint32

func (r *RegisterDmainch0intmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmainch0intmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmainch0intmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmainch0intmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmainch0intmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmainch0intmapFieldDmainch0intmapShift = 0
	RegisterDmainch0intmapFieldDmainch0intmapMask  = 0x1f
)

// GetDmainch0intmap this register used to map dma_in_ch0 interrupt to one of core1's external interrupt
func (r *RegisterDmainch0intmapType) GetDmainch0intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmainch0intmapFieldDmainch0intmapMask) >> RegisterDmainch0intmapFieldDmainch0intmapShift)
}

// SetDmainch0intmap this register used to map dma_in_ch0 interrupt to one of core1's external interrupt
func (r *RegisterDmainch0intmapType) SetDmainch0intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmainch0intmapFieldDmainch0intmapMask)|(uint32(value)<<RegisterDmainch0intmapFieldDmainch0intmapShift))
}

// RegisterDmainch1intmapType dma_in_ch1 interrupt configuration register
type RegisterDmainch1intmapType uint32

func (r *RegisterDmainch1intmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmainch1intmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmainch1intmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmainch1intmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmainch1intmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmainch1intmapFieldDmainch1intmapShift = 0
	RegisterDmainch1intmapFieldDmainch1intmapMask  = 0x1f
)

// GetDmainch1intmap this register used to map dma_in_ch1 interrupt to one of core1's external interrupt
func (r *RegisterDmainch1intmapType) GetDmainch1intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmainch1intmapFieldDmainch1intmapMask) >> RegisterDmainch1intmapFieldDmainch1intmapShift)
}

// SetDmainch1intmap this register used to map dma_in_ch1 interrupt to one of core1's external interrupt
func (r *RegisterDmainch1intmapType) SetDmainch1intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmainch1intmapFieldDmainch1intmapMask)|(uint32(value)<<RegisterDmainch1intmapFieldDmainch1intmapShift))
}

// RegisterDmainch2intmapType dma_in_ch2 interrupt configuration register
type RegisterDmainch2intmapType uint32

func (r *RegisterDmainch2intmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmainch2intmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmainch2intmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmainch2intmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmainch2intmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmainch2intmapFieldDmainch2intmapShift = 0
	RegisterDmainch2intmapFieldDmainch2intmapMask  = 0x1f
)

// GetDmainch2intmap this register used to map dma_in_ch2 interrupt to one of core1's external interrupt
func (r *RegisterDmainch2intmapType) GetDmainch2intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmainch2intmapFieldDmainch2intmapMask) >> RegisterDmainch2intmapFieldDmainch2intmapShift)
}

// SetDmainch2intmap this register used to map dma_in_ch2 interrupt to one of core1's external interrupt
func (r *RegisterDmainch2intmapType) SetDmainch2intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmainch2intmapFieldDmainch2intmapMask)|(uint32(value)<<RegisterDmainch2intmapFieldDmainch2intmapShift))
}

// RegisterDmainch3intmapType dma_in_ch3 interrupt configuration register
type RegisterDmainch3intmapType uint32

func (r *RegisterDmainch3intmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmainch3intmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmainch3intmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmainch3intmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmainch3intmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmainch3intmapFieldDmainch3intmapShift = 0
	RegisterDmainch3intmapFieldDmainch3intmapMask  = 0x1f
)

// GetDmainch3intmap this register used to map dma_in_ch3 interrupt to one of core1's external interrupt
func (r *RegisterDmainch3intmapType) GetDmainch3intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmainch3intmapFieldDmainch3intmapMask) >> RegisterDmainch3intmapFieldDmainch3intmapShift)
}

// SetDmainch3intmap this register used to map dma_in_ch3 interrupt to one of core1's external interrupt
func (r *RegisterDmainch3intmapType) SetDmainch3intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmainch3intmapFieldDmainch3intmapMask)|(uint32(value)<<RegisterDmainch3intmapFieldDmainch3intmapShift))
}

// RegisterDmainch4intmapType dma_in_ch4 interrupt configuration register
type RegisterDmainch4intmapType uint32

func (r *RegisterDmainch4intmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmainch4intmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmainch4intmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmainch4intmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmainch4intmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmainch4intmapFieldDmainch4intmapShift = 0
	RegisterDmainch4intmapFieldDmainch4intmapMask  = 0x1f
)

// GetDmainch4intmap this register used to map dma_in_ch4 interrupt to one of core1's external interrupt
func (r *RegisterDmainch4intmapType) GetDmainch4intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmainch4intmapFieldDmainch4intmapMask) >> RegisterDmainch4intmapFieldDmainch4intmapShift)
}

// SetDmainch4intmap this register used to map dma_in_ch4 interrupt to one of core1's external interrupt
func (r *RegisterDmainch4intmapType) SetDmainch4intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmainch4intmapFieldDmainch4intmapMask)|(uint32(value)<<RegisterDmainch4intmapFieldDmainch4intmapShift))
}

// RegisterDmaoutch0intmapType dma_out_ch0 interrupt configuration register
type RegisterDmaoutch0intmapType uint32

func (r *RegisterDmaoutch0intmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaoutch0intmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaoutch0intmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaoutch0intmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaoutch0intmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaoutch0intmapFieldDmaoutch0intmapShift = 0
	RegisterDmaoutch0intmapFieldDmaoutch0intmapMask  = 0x1f
)

// GetDmaoutch0intmap this register used to map dma_out_ch0 interrupt to one of core1's external interrupt
func (r *RegisterDmaoutch0intmapType) GetDmaoutch0intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaoutch0intmapFieldDmaoutch0intmapMask) >> RegisterDmaoutch0intmapFieldDmaoutch0intmapShift)
}

// SetDmaoutch0intmap this register used to map dma_out_ch0 interrupt to one of core1's external interrupt
func (r *RegisterDmaoutch0intmapType) SetDmaoutch0intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaoutch0intmapFieldDmaoutch0intmapMask)|(uint32(value)<<RegisterDmaoutch0intmapFieldDmaoutch0intmapShift))
}

// RegisterDmaoutch1intmapType dma_out_ch1 interrupt configuration register
type RegisterDmaoutch1intmapType uint32

func (r *RegisterDmaoutch1intmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaoutch1intmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaoutch1intmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaoutch1intmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaoutch1intmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaoutch1intmapFieldDmaoutch1intmapShift = 0
	RegisterDmaoutch1intmapFieldDmaoutch1intmapMask  = 0x1f
)

// GetDmaoutch1intmap this register used to map dma_out_ch1 interrupt to one of core1's external interrupt
func (r *RegisterDmaoutch1intmapType) GetDmaoutch1intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaoutch1intmapFieldDmaoutch1intmapMask) >> RegisterDmaoutch1intmapFieldDmaoutch1intmapShift)
}

// SetDmaoutch1intmap this register used to map dma_out_ch1 interrupt to one of core1's external interrupt
func (r *RegisterDmaoutch1intmapType) SetDmaoutch1intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaoutch1intmapFieldDmaoutch1intmapMask)|(uint32(value)<<RegisterDmaoutch1intmapFieldDmaoutch1intmapShift))
}

// RegisterDmaoutch2intmapType dma_out_ch2 interrupt configuration register
type RegisterDmaoutch2intmapType uint32

func (r *RegisterDmaoutch2intmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaoutch2intmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaoutch2intmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaoutch2intmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaoutch2intmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaoutch2intmapFieldDmaoutch2intmapShift = 0
	RegisterDmaoutch2intmapFieldDmaoutch2intmapMask  = 0x1f
)

// GetDmaoutch2intmap this register used to map dma_out_ch2 interrupt to one of core1's external interrupt
func (r *RegisterDmaoutch2intmapType) GetDmaoutch2intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaoutch2intmapFieldDmaoutch2intmapMask) >> RegisterDmaoutch2intmapFieldDmaoutch2intmapShift)
}

// SetDmaoutch2intmap this register used to map dma_out_ch2 interrupt to one of core1's external interrupt
func (r *RegisterDmaoutch2intmapType) SetDmaoutch2intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaoutch2intmapFieldDmaoutch2intmapMask)|(uint32(value)<<RegisterDmaoutch2intmapFieldDmaoutch2intmapShift))
}

// RegisterDmaoutch3intmapType dma_out_ch3 interrupt configuration register
type RegisterDmaoutch3intmapType uint32

func (r *RegisterDmaoutch3intmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaoutch3intmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaoutch3intmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaoutch3intmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaoutch3intmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaoutch3intmapFieldDmaoutch3intmapShift = 0
	RegisterDmaoutch3intmapFieldDmaoutch3intmapMask  = 0x1f
)

// GetDmaoutch3intmap this register used to map dma_out_ch3 interrupt to one of core1's external interrupt
func (r *RegisterDmaoutch3intmapType) GetDmaoutch3intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaoutch3intmapFieldDmaoutch3intmapMask) >> RegisterDmaoutch3intmapFieldDmaoutch3intmapShift)
}

// SetDmaoutch3intmap this register used to map dma_out_ch3 interrupt to one of core1's external interrupt
func (r *RegisterDmaoutch3intmapType) SetDmaoutch3intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaoutch3intmapFieldDmaoutch3intmapMask)|(uint32(value)<<RegisterDmaoutch3intmapFieldDmaoutch3intmapShift))
}

// RegisterDmaoutch4intmapType dma_out_ch4 interrupt configuration register
type RegisterDmaoutch4intmapType uint32

func (r *RegisterDmaoutch4intmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaoutch4intmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaoutch4intmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaoutch4intmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaoutch4intmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaoutch4intmapFieldDmaoutch4intmapShift = 0
	RegisterDmaoutch4intmapFieldDmaoutch4intmapMask  = 0x1f
)

// GetDmaoutch4intmap this register used to map dma_out_ch4 interrupt to one of core1's external interrupt
func (r *RegisterDmaoutch4intmapType) GetDmaoutch4intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaoutch4intmapFieldDmaoutch4intmapMask) >> RegisterDmaoutch4intmapFieldDmaoutch4intmapShift)
}

// SetDmaoutch4intmap this register used to map dma_out_ch4 interrupt to one of core1's external interrupt
func (r *RegisterDmaoutch4intmapType) SetDmaoutch4intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaoutch4intmapFieldDmaoutch4intmapMask)|(uint32(value)<<RegisterDmaoutch4intmapFieldDmaoutch4intmapShift))
}

// RegisterRsaintmapType rsa interrupt configuration register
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

// GetRsaintmap this register used to map rsa interrupt to one of core1's external interrupt
func (r *RegisterRsaintmapType) GetRsaintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRsaintmapFieldRsaintmapMask) >> RegisterRsaintmapFieldRsaintmapShift)
}

// SetRsaintmap this register used to map rsa interrupt to one of core1's external interrupt
func (r *RegisterRsaintmapType) SetRsaintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRsaintmapFieldRsaintmapMask)|(uint32(value)<<RegisterRsaintmapFieldRsaintmapShift))
}

// RegisterAesintmapType aes interrupt configuration register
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

// GetAesintmap this register used to map aes interrupt to one of core1's external interrupt
func (r *RegisterAesintmapType) GetAesintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAesintmapFieldAesintmapMask) >> RegisterAesintmapFieldAesintmapShift)
}

// SetAesintmap this register used to map aes interrupt to one of core1's external interrupt
func (r *RegisterAesintmapType) SetAesintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAesintmapFieldAesintmapMask)|(uint32(value)<<RegisterAesintmapFieldAesintmapShift))
}

// RegisterShaintmapType sha interrupt configuration register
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

// GetShaintmap this register used to map sha interrupt to one of core1's external interrupt
func (r *RegisterShaintmapType) GetShaintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShaintmapFieldShaintmapMask) >> RegisterShaintmapFieldShaintmapShift)
}

// SetShaintmap this register used to map sha interrupt to one of core1's external interrupt
func (r *RegisterShaintmapType) SetShaintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShaintmapFieldShaintmapMask)|(uint32(value)<<RegisterShaintmapFieldShaintmapShift))
}

// RegisterCpuintrfromcpu0mapType cpu_intr_from_cpu_0 interrupt configuration register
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

// GetCpuintrfromcpu0map this register used to map cpu_intr_from_cpu_0 interrupt to one of core1's external interrupt
func (r *RegisterCpuintrfromcpu0mapType) GetCpuintrfromcpu0map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintrfromcpu0mapFieldCpuintrfromcpu0mapMask) >> RegisterCpuintrfromcpu0mapFieldCpuintrfromcpu0mapShift)
}

// SetCpuintrfromcpu0map this register used to map cpu_intr_from_cpu_0 interrupt to one of core1's external interrupt
func (r *RegisterCpuintrfromcpu0mapType) SetCpuintrfromcpu0map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintrfromcpu0mapFieldCpuintrfromcpu0mapMask)|(uint32(value)<<RegisterCpuintrfromcpu0mapFieldCpuintrfromcpu0mapShift))
}

// RegisterCpuintrfromcpu1mapType cpu_intr_from_cpu_1 interrupt configuration register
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

// GetCpuintrfromcpu1map this register used to map cpu_intr_from_cpu_1 interrupt to one of core1's external interrupt
func (r *RegisterCpuintrfromcpu1mapType) GetCpuintrfromcpu1map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintrfromcpu1mapFieldCpuintrfromcpu1mapMask) >> RegisterCpuintrfromcpu1mapFieldCpuintrfromcpu1mapShift)
}

// SetCpuintrfromcpu1map this register used to map cpu_intr_from_cpu_1 interrupt to one of core1's external interrupt
func (r *RegisterCpuintrfromcpu1mapType) SetCpuintrfromcpu1map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintrfromcpu1mapFieldCpuintrfromcpu1mapMask)|(uint32(value)<<RegisterCpuintrfromcpu1mapFieldCpuintrfromcpu1mapShift))
}

// RegisterCpuintrfromcpu2mapType cpu_intr_from_cpu_2 interrupt configuration register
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

// GetCpuintrfromcpu2map this register used to map cpu_intr_from_cpu_2 interrupt to one of core1's external interrupt
func (r *RegisterCpuintrfromcpu2mapType) GetCpuintrfromcpu2map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintrfromcpu2mapFieldCpuintrfromcpu2mapMask) >> RegisterCpuintrfromcpu2mapFieldCpuintrfromcpu2mapShift)
}

// SetCpuintrfromcpu2map this register used to map cpu_intr_from_cpu_2 interrupt to one of core1's external interrupt
func (r *RegisterCpuintrfromcpu2mapType) SetCpuintrfromcpu2map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintrfromcpu2mapFieldCpuintrfromcpu2mapMask)|(uint32(value)<<RegisterCpuintrfromcpu2mapFieldCpuintrfromcpu2mapShift))
}

// RegisterCpuintrfromcpu3mapType cpu_intr_from_cpu_3 interrupt configuration register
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

// GetCpuintrfromcpu3map this register used to map cpu_intr_from_cpu_3 interrupt to one of core1's external interrupt
func (r *RegisterCpuintrfromcpu3mapType) GetCpuintrfromcpu3map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuintrfromcpu3mapFieldCpuintrfromcpu3mapMask) >> RegisterCpuintrfromcpu3mapFieldCpuintrfromcpu3mapShift)
}

// SetCpuintrfromcpu3map this register used to map cpu_intr_from_cpu_3 interrupt to one of core1's external interrupt
func (r *RegisterCpuintrfromcpu3mapType) SetCpuintrfromcpu3map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuintrfromcpu3mapFieldCpuintrfromcpu3mapMask)|(uint32(value)<<RegisterCpuintrfromcpu3mapFieldCpuintrfromcpu3mapShift))
}

// RegisterAssistdebugintrmapType assist_debug interrupt configuration register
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

// GetAssistdebugintrmap this register used to map assist_debug interrupt to one of core1's external interrupt
func (r *RegisterAssistdebugintrmapType) GetAssistdebugintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAssistdebugintrmapFieldAssistdebugintrmapMask) >> RegisterAssistdebugintrmapFieldAssistdebugintrmapShift)
}

// SetAssistdebugintrmap this register used to map assist_debug interrupt to one of core1's external interrupt
func (r *RegisterAssistdebugintrmapType) SetAssistdebugintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAssistdebugintrmapFieldAssistdebugintrmapMask)|(uint32(value)<<RegisterAssistdebugintrmapFieldAssistdebugintrmapShift))
}

// RegisterDmaapbperipmsmonitorviolateintrmapType dma_pms_monitor_violatile interrupt configuration register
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

// GetDmaapbperipmsmonitorviolateintrmap this register used to map dma_pms_monitor_violatile interrupt to one of core1's external interrupt
func (r *RegisterDmaapbperipmsmonitorviolateintrmapType) GetDmaapbperipmsmonitorviolateintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperipmsmonitorviolateintrmapFieldDmaapbperipmsmonitorviolateintrmapMask) >> RegisterDmaapbperipmsmonitorviolateintrmapFieldDmaapbperipmsmonitorviolateintrmapShift)
}

// SetDmaapbperipmsmonitorviolateintrmap this register used to map dma_pms_monitor_violatile interrupt to one of core1's external interrupt
func (r *RegisterDmaapbperipmsmonitorviolateintrmapType) SetDmaapbperipmsmonitorviolateintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperipmsmonitorviolateintrmapFieldDmaapbperipmsmonitorviolateintrmapMask)|(uint32(value)<<RegisterDmaapbperipmsmonitorviolateintrmapFieldDmaapbperipmsmonitorviolateintrmapShift))
}

// RegisterCore0iram0pmsmonitorviolateintrmapType core0_IRam0_pms_monitor_violatile interrupt configuration register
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

// GetCore0iram0pmsmonitorviolateintrmap this register used to map core0_IRam0_pms_monitor_violatile interrupt to one of core1's external interrupt
func (r *RegisterCore0iram0pmsmonitorviolateintrmapType) GetCore0iram0pmsmonitorviolateintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0iram0pmsmonitorviolateintrmapFieldCore0iram0pmsmonitorviolateintrmapMask) >> RegisterCore0iram0pmsmonitorviolateintrmapFieldCore0iram0pmsmonitorviolateintrmapShift)
}

// SetCore0iram0pmsmonitorviolateintrmap this register used to map core0_IRam0_pms_monitor_violatile interrupt to one of core1's external interrupt
func (r *RegisterCore0iram0pmsmonitorviolateintrmapType) SetCore0iram0pmsmonitorviolateintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0iram0pmsmonitorviolateintrmapFieldCore0iram0pmsmonitorviolateintrmapMask)|(uint32(value)<<RegisterCore0iram0pmsmonitorviolateintrmapFieldCore0iram0pmsmonitorviolateintrmapShift))
}

// RegisterCore0dram0pmsmonitorviolateintrmapType core0_DRam0_pms_monitor_violatile interrupt configuration register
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

// GetCore0dram0pmsmonitorviolateintrmap this register used to map core0_DRam0_pms_monitor_violatile interrupt to one of core1's external interrupt
func (r *RegisterCore0dram0pmsmonitorviolateintrmapType) GetCore0dram0pmsmonitorviolateintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0pmsmonitorviolateintrmapFieldCore0dram0pmsmonitorviolateintrmapMask) >> RegisterCore0dram0pmsmonitorviolateintrmapFieldCore0dram0pmsmonitorviolateintrmapShift)
}

// SetCore0dram0pmsmonitorviolateintrmap this register used to map core0_DRam0_pms_monitor_violatile interrupt to one of core1's external interrupt
func (r *RegisterCore0dram0pmsmonitorviolateintrmapType) SetCore0dram0pmsmonitorviolateintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0dram0pmsmonitorviolateintrmapFieldCore0dram0pmsmonitorviolateintrmapMask)|(uint32(value)<<RegisterCore0dram0pmsmonitorviolateintrmapFieldCore0dram0pmsmonitorviolateintrmapShift))
}

// RegisterCore0pifpmsmonitorviolateintrmapType core0_PIF_pms_monitor_violatile interrupt configuration register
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

// GetCore0pifpmsmonitorviolateintrmap this register used to map core0_PIF_pms_monitor_violatile interrupt to one of core1's external interrupt
func (r *RegisterCore0pifpmsmonitorviolateintrmapType) GetCore0pifpmsmonitorviolateintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitorviolateintrmapFieldCore0pifpmsmonitorviolateintrmapMask) >> RegisterCore0pifpmsmonitorviolateintrmapFieldCore0pifpmsmonitorviolateintrmapShift)
}

// SetCore0pifpmsmonitorviolateintrmap this register used to map core0_PIF_pms_monitor_violatile interrupt to one of core1's external interrupt
func (r *RegisterCore0pifpmsmonitorviolateintrmapType) SetCore0pifpmsmonitorviolateintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsmonitorviolateintrmapFieldCore0pifpmsmonitorviolateintrmapMask)|(uint32(value)<<RegisterCore0pifpmsmonitorviolateintrmapFieldCore0pifpmsmonitorviolateintrmapShift))
}

// RegisterCore0pifpmsmonitorviolatesizeintrmapType core0_PIF_pms_monitor_violatile_size interrupt configuration register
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

// GetCore0pifpmsmonitorviolatesizeintrmap this register used to map core0_PIF_pms_monitor_violatile_size interrupt to one of core1's external interrupt
func (r *RegisterCore0pifpmsmonitorviolatesizeintrmapType) GetCore0pifpmsmonitorviolatesizeintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitorviolatesizeintrmapFieldCore0pifpmsmonitorviolatesizeintrmapMask) >> RegisterCore0pifpmsmonitorviolatesizeintrmapFieldCore0pifpmsmonitorviolatesizeintrmapShift)
}

// SetCore0pifpmsmonitorviolatesizeintrmap this register used to map core0_PIF_pms_monitor_violatile_size interrupt to one of core1's external interrupt
func (r *RegisterCore0pifpmsmonitorviolatesizeintrmapType) SetCore0pifpmsmonitorviolatesizeintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsmonitorviolatesizeintrmapFieldCore0pifpmsmonitorviolatesizeintrmapMask)|(uint32(value)<<RegisterCore0pifpmsmonitorviolatesizeintrmapFieldCore0pifpmsmonitorviolatesizeintrmapShift))
}

// RegisterCore1iram0pmsmonitorviolateintrmapType core1_IRam0_pms_monitor_violatile interrupt configuration register
type RegisterCore1iram0pmsmonitorviolateintrmapType uint32

func (r *RegisterCore1iram0pmsmonitorviolateintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1iram0pmsmonitorviolateintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1iram0pmsmonitorviolateintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1iram0pmsmonitorviolateintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1iram0pmsmonitorviolateintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1iram0pmsmonitorviolateintrmapFieldCore1iram0pmsmonitorviolateintrmapShift = 0
	RegisterCore1iram0pmsmonitorviolateintrmapFieldCore1iram0pmsmonitorviolateintrmapMask  = 0x1f
)

// GetCore1iram0pmsmonitorviolateintrmap this register used to map core1_IRam0_pms_monitor_violatile interrupt to one of core1's external interrupt
func (r *RegisterCore1iram0pmsmonitorviolateintrmapType) GetCore1iram0pmsmonitorviolateintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1iram0pmsmonitorviolateintrmapFieldCore1iram0pmsmonitorviolateintrmapMask) >> RegisterCore1iram0pmsmonitorviolateintrmapFieldCore1iram0pmsmonitorviolateintrmapShift)
}

// SetCore1iram0pmsmonitorviolateintrmap this register used to map core1_IRam0_pms_monitor_violatile interrupt to one of core1's external interrupt
func (r *RegisterCore1iram0pmsmonitorviolateintrmapType) SetCore1iram0pmsmonitorviolateintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1iram0pmsmonitorviolateintrmapFieldCore1iram0pmsmonitorviolateintrmapMask)|(uint32(value)<<RegisterCore1iram0pmsmonitorviolateintrmapFieldCore1iram0pmsmonitorviolateintrmapShift))
}

// RegisterCore1dram0pmsmonitorviolateintrmapType core1_DRam0_pms_monitor_violatile interrupt configuration register
type RegisterCore1dram0pmsmonitorviolateintrmapType uint32

func (r *RegisterCore1dram0pmsmonitorviolateintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1dram0pmsmonitorviolateintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1dram0pmsmonitorviolateintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1dram0pmsmonitorviolateintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1dram0pmsmonitorviolateintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1dram0pmsmonitorviolateintrmapFieldCore1dram0pmsmonitorviolateintrmapShift = 0
	RegisterCore1dram0pmsmonitorviolateintrmapFieldCore1dram0pmsmonitorviolateintrmapMask  = 0x1f
)

// GetCore1dram0pmsmonitorviolateintrmap this register used to map core1_DRam0_pms_monitor_violatile interrupt to one of core1's external interrupt
func (r *RegisterCore1dram0pmsmonitorviolateintrmapType) GetCore1dram0pmsmonitorviolateintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1dram0pmsmonitorviolateintrmapFieldCore1dram0pmsmonitorviolateintrmapMask) >> RegisterCore1dram0pmsmonitorviolateintrmapFieldCore1dram0pmsmonitorviolateintrmapShift)
}

// SetCore1dram0pmsmonitorviolateintrmap this register used to map core1_DRam0_pms_monitor_violatile interrupt to one of core1's external interrupt
func (r *RegisterCore1dram0pmsmonitorviolateintrmapType) SetCore1dram0pmsmonitorviolateintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1dram0pmsmonitorviolateintrmapFieldCore1dram0pmsmonitorviolateintrmapMask)|(uint32(value)<<RegisterCore1dram0pmsmonitorviolateintrmapFieldCore1dram0pmsmonitorviolateintrmapShift))
}

// RegisterCore1pifpmsmonitorviolateintrmapType core1_PIF_pms_monitor_violatile interrupt configuration register
type RegisterCore1pifpmsmonitorviolateintrmapType uint32

func (r *RegisterCore1pifpmsmonitorviolateintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1pifpmsmonitorviolateintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1pifpmsmonitorviolateintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1pifpmsmonitorviolateintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1pifpmsmonitorviolateintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1pifpmsmonitorviolateintrmapFieldCore1pifpmsmonitorviolateintrmapShift = 0
	RegisterCore1pifpmsmonitorviolateintrmapFieldCore1pifpmsmonitorviolateintrmapMask  = 0x1f
)

// GetCore1pifpmsmonitorviolateintrmap this register used to map core1_PIF_pms_monitor_violatile interrupt to one of core1's external interrupt
func (r *RegisterCore1pifpmsmonitorviolateintrmapType) GetCore1pifpmsmonitorviolateintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsmonitorviolateintrmapFieldCore1pifpmsmonitorviolateintrmapMask) >> RegisterCore1pifpmsmonitorviolateintrmapFieldCore1pifpmsmonitorviolateintrmapShift)
}

// SetCore1pifpmsmonitorviolateintrmap this register used to map core1_PIF_pms_monitor_violatile interrupt to one of core1's external interrupt
func (r *RegisterCore1pifpmsmonitorviolateintrmapType) SetCore1pifpmsmonitorviolateintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsmonitorviolateintrmapFieldCore1pifpmsmonitorviolateintrmapMask)|(uint32(value)<<RegisterCore1pifpmsmonitorviolateintrmapFieldCore1pifpmsmonitorviolateintrmapShift))
}

// RegisterCore1pifpmsmonitorviolatesizeintrmapType core1_PIF_pms_monitor_violatile_size interrupt configuration register
type RegisterCore1pifpmsmonitorviolatesizeintrmapType uint32

func (r *RegisterCore1pifpmsmonitorviolatesizeintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1pifpmsmonitorviolatesizeintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1pifpmsmonitorviolatesizeintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1pifpmsmonitorviolatesizeintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1pifpmsmonitorviolatesizeintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1pifpmsmonitorviolatesizeintrmapFieldCore1pifpmsmonitorviolatesizeintrmapShift = 0
	RegisterCore1pifpmsmonitorviolatesizeintrmapFieldCore1pifpmsmonitorviolatesizeintrmapMask  = 0x1f
)

// GetCore1pifpmsmonitorviolatesizeintrmap this register used to map core1_PIF_pms_monitor_violatile_size interrupt to one of core1's external interrupt
func (r *RegisterCore1pifpmsmonitorviolatesizeintrmapType) GetCore1pifpmsmonitorviolatesizeintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsmonitorviolatesizeintrmapFieldCore1pifpmsmonitorviolatesizeintrmapMask) >> RegisterCore1pifpmsmonitorviolatesizeintrmapFieldCore1pifpmsmonitorviolatesizeintrmapShift)
}

// SetCore1pifpmsmonitorviolatesizeintrmap this register used to map core1_PIF_pms_monitor_violatile_size interrupt to one of core1's external interrupt
func (r *RegisterCore1pifpmsmonitorviolatesizeintrmapType) SetCore1pifpmsmonitorviolatesizeintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsmonitorviolatesizeintrmapFieldCore1pifpmsmonitorviolatesizeintrmapMask)|(uint32(value)<<RegisterCore1pifpmsmonitorviolatesizeintrmapFieldCore1pifpmsmonitorviolatesizeintrmapShift))
}

// RegisterBackuppmsviolateintrmapType backup_pms_monitor_violatile interrupt configuration register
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

// GetBackuppmsviolateintrmap this register used to map backup_pms_monitor_violatile interrupt to one of core1's external interrupt
func (r *RegisterBackuppmsviolateintrmapType) GetBackuppmsviolateintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackuppmsviolateintrmapFieldBackuppmsviolateintrmapMask) >> RegisterBackuppmsviolateintrmapFieldBackuppmsviolateintrmapShift)
}

// SetBackuppmsviolateintrmap this register used to map backup_pms_monitor_violatile interrupt to one of core1's external interrupt
func (r *RegisterBackuppmsviolateintrmapType) SetBackuppmsviolateintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackuppmsviolateintrmapFieldBackuppmsviolateintrmapMask)|(uint32(value)<<RegisterBackuppmsviolateintrmapFieldBackuppmsviolateintrmapShift))
}

// RegisterCachecore0acsintmapType cache_core0_acs interrupt configuration register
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

// GetCachecore0acsintmap this register used to map cache_core0_acs interrupt to one of core1's external interrupt
func (r *RegisterCachecore0acsintmapType) GetCachecore0acsintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCachecore0acsintmapFieldCachecore0acsintmapMask) >> RegisterCachecore0acsintmapFieldCachecore0acsintmapShift)
}

// SetCachecore0acsintmap this register used to map cache_core0_acs interrupt to one of core1's external interrupt
func (r *RegisterCachecore0acsintmapType) SetCachecore0acsintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCachecore0acsintmapFieldCachecore0acsintmapMask)|(uint32(value)<<RegisterCachecore0acsintmapFieldCachecore0acsintmapShift))
}

// RegisterCachecore1acsintmapType cache_core1_acs interrupt configuration register
type RegisterCachecore1acsintmapType uint32

func (r *RegisterCachecore1acsintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachecore1acsintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachecore1acsintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachecore1acsintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachecore1acsintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachecore1acsintmapFieldCachecore1acsintmapShift = 0
	RegisterCachecore1acsintmapFieldCachecore1acsintmapMask  = 0x1f
)

// GetCachecore1acsintmap this register used to map cache_core1_acs interrupt to one of core1's external interrupt
func (r *RegisterCachecore1acsintmapType) GetCachecore1acsintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCachecore1acsintmapFieldCachecore1acsintmapMask) >> RegisterCachecore1acsintmapFieldCachecore1acsintmapShift)
}

// SetCachecore1acsintmap this register used to map cache_core1_acs interrupt to one of core1's external interrupt
func (r *RegisterCachecore1acsintmapType) SetCachecore1acsintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCachecore1acsintmapFieldCachecore1acsintmapMask)|(uint32(value)<<RegisterCachecore1acsintmapFieldCachecore1acsintmapShift))
}

// RegisterUsbdeviceintmapType usb_device interrupt configuration register
type RegisterUsbdeviceintmapType uint32

func (r *RegisterUsbdeviceintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsbdeviceintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsbdeviceintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsbdeviceintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsbdeviceintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsbdeviceintmapFieldUsbdeviceintmapShift = 0
	RegisterUsbdeviceintmapFieldUsbdeviceintmapMask  = 0x1f
)

// GetUsbdeviceintmap this register used to map usb_device interrupt to one of core1's external interrupt
func (r *RegisterUsbdeviceintmapType) GetUsbdeviceintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUsbdeviceintmapFieldUsbdeviceintmapMask) >> RegisterUsbdeviceintmapFieldUsbdeviceintmapShift)
}

// SetUsbdeviceintmap this register used to map usb_device interrupt to one of core1's external interrupt
func (r *RegisterUsbdeviceintmapType) SetUsbdeviceintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterUsbdeviceintmapFieldUsbdeviceintmapMask)|(uint32(value)<<RegisterUsbdeviceintmapFieldUsbdeviceintmapShift))
}

// RegisterPeribackupintmapType peri_backup interrupt configuration register
type RegisterPeribackupintmapType uint32

func (r *RegisterPeribackupintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPeribackupintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPeribackupintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPeribackupintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPeribackupintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPeribackupintmapFieldPeribackupintmapShift = 0
	RegisterPeribackupintmapFieldPeribackupintmapMask  = 0x1f
)

// GetPeribackupintmap this register used to map peri_backup interrupt to one of core1's external interrupt
func (r *RegisterPeribackupintmapType) GetPeribackupintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPeribackupintmapFieldPeribackupintmapMask) >> RegisterPeribackupintmapFieldPeribackupintmapShift)
}

// SetPeribackupintmap this register used to map peri_backup interrupt to one of core1's external interrupt
func (r *RegisterPeribackupintmapType) SetPeribackupintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPeribackupintmapFieldPeribackupintmapMask)|(uint32(value)<<RegisterPeribackupintmapFieldPeribackupintmapShift))
}

// RegisterDmaextmemrejectintmapType dma_extmem_reject interrupt configuration register
type RegisterDmaextmemrejectintmapType uint32

func (r *RegisterDmaextmemrejectintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaextmemrejectintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaextmemrejectintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaextmemrejectintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaextmemrejectintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaextmemrejectintmapFieldDmaextmemrejectintmapShift = 0
	RegisterDmaextmemrejectintmapFieldDmaextmemrejectintmapMask  = 0x1f
)

// GetDmaextmemrejectintmap this register used to map dma_extmem_reject interrupt to one of core1's external interrupt
func (r *RegisterDmaextmemrejectintmapType) GetDmaextmemrejectintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaextmemrejectintmapFieldDmaextmemrejectintmapMask) >> RegisterDmaextmemrejectintmapFieldDmaextmemrejectintmapShift)
}

// SetDmaextmemrejectintmap this register used to map dma_extmem_reject interrupt to one of core1's external interrupt
func (r *RegisterDmaextmemrejectintmapType) SetDmaextmemrejectintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaextmemrejectintmapFieldDmaextmemrejectintmapMask)|(uint32(value)<<RegisterDmaextmemrejectintmapFieldDmaextmemrejectintmapShift))
}

// RegisterAppintrstatus0Type interrupt status register
type RegisterAppintrstatus0Type uint32

func (r *RegisterAppintrstatus0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppintrstatus0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppintrstatus0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppintrstatus0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppintrstatus0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppintrstatus0FieldIntrstatus0Shift = 0
	RegisterAppintrstatus0FieldIntrstatus0Mask  = 0xffffffff
)

// GetIntrstatus0 this register store the status of the first 32 interrupt source
func (r *RegisterAppintrstatus0Type) GetIntrstatus0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAppintrstatus0FieldIntrstatus0Mask) >> RegisterAppintrstatus0FieldIntrstatus0Shift)
}

// RegisterAppintrstatus1Type interrupt status register
type RegisterAppintrstatus1Type uint32

func (r *RegisterAppintrstatus1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppintrstatus1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppintrstatus1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppintrstatus1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppintrstatus1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppintrstatus1FieldIntrstatus1Shift = 0
	RegisterAppintrstatus1FieldIntrstatus1Mask  = 0xffffffff
)

// GetIntrstatus1 this register store the status of the first 32 interrupt source
func (r *RegisterAppintrstatus1Type) GetIntrstatus1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAppintrstatus1FieldIntrstatus1Mask) >> RegisterAppintrstatus1FieldIntrstatus1Shift)
}

// RegisterAppintrstatus2Type interrupt status register
type RegisterAppintrstatus2Type uint32

func (r *RegisterAppintrstatus2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppintrstatus2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppintrstatus2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppintrstatus2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppintrstatus2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppintrstatus2FieldIntrstatus2Shift = 0
	RegisterAppintrstatus2FieldIntrstatus2Mask  = 0xffffffff
)

// GetIntrstatus2 this register store the status of the first 32 interrupt source
func (r *RegisterAppintrstatus2Type) GetIntrstatus2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAppintrstatus2FieldIntrstatus2Mask) >> RegisterAppintrstatus2FieldIntrstatus2Shift)
}

// RegisterAppintrstatus3Type interrupt status register
type RegisterAppintrstatus3Type uint32

func (r *RegisterAppintrstatus3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppintrstatus3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppintrstatus3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppintrstatus3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppintrstatus3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppintrstatus3FieldIntrstatus3Shift = 0
	RegisterAppintrstatus3FieldIntrstatus3Mask  = 0xffffffff
)

// GetIntrstatus3 this register store the status of the first 32 interrupt source
func (r *RegisterAppintrstatus3Type) GetIntrstatus3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAppintrstatus3FieldIntrstatus3Mask) >> RegisterAppintrstatus3FieldIntrstatus3Shift)
}

// RegisterClockgateType clock gate register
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

// GetRegclken this register uesd to control clock-gating interupt martrix
func (r *RegisterClockgateType) GetRegclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClockgateFieldRegclkenMask) != 0
}

// SetRegclken this register uesd to control clock-gating interupt martrix
func (r *RegisterClockgateType) SetRegclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClockgateFieldRegclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClockgateFieldRegclkenMask)
	}
}

// RegisterDateType version register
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
	RegisterDateFieldInterruptdateShift = 0
	RegisterDateFieldInterruptdateMask  = 0xfffffff
)

// GetInterruptdate version register
func (r *RegisterDateType) GetInterruptdate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldInterruptdateMask) >> RegisterDateFieldInterruptdateShift)
}

// SetInterruptdate version register
func (r *RegisterDateType) SetInterruptdate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldInterruptdateMask)|(uint32(value)<<RegisterDateFieldInterruptdateShift))
}
