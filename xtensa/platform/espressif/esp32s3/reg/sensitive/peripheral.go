//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package sensitive

import (
	"unsafe"
	"volatile"
)

var (
	Sensitive = (*_sensitive)(unsafe.Pointer(uintptr(0x600c1000)))
)

type _sensitive struct {
	Cachedataarrayconnect0                RegisterCachedataarrayconnect0Type
	Cachedataarrayconnect1                RegisterCachedataarrayconnect1Type
	Apbperipheralaccess0                  RegisterApbperipheralaccess0Type
	Apbperipheralaccess1                  RegisterApbperipheralaccess1Type
	Internalsramusage0                    RegisterInternalsramusage0Type
	Internalsramusage1                    RegisterInternalsramusage1Type
	Internalsramusage2                    RegisterInternalsramusage2Type
	Internalsramusage3                    RegisterInternalsramusage3Type
	Internalsramusage4                    RegisterInternalsramusage4Type
	Retentiondisable                      RegisterRetentiondisableType
	Cachetagaccess0                       RegisterCachetagaccess0Type
	Cachetagaccess1                       RegisterCachetagaccess1Type
	Cachemmuaccess0                       RegisterCachemmuaccess0Type
	Cachemmuaccess1                       RegisterCachemmuaccess1Type
	Dmaapbperispi2pmsconstrain0           RegisterDmaapbperispi2pmsconstrain0Type
	Dmaapbperispi2pmsconstrain1           RegisterDmaapbperispi2pmsconstrain1Type
	Dmaapbperispi3pmsconstrain0           RegisterDmaapbperispi3pmsconstrain0Type
	Dmaapbperispi3pmsconstrain1           RegisterDmaapbperispi3pmsconstrain1Type
	Dmaapbperiuhci0pmsconstrain0          RegisterDmaapbperiuhci0pmsconstrain0Type
	Dmaapbperiuhci0pmsconstrain1          RegisterDmaapbperiuhci0pmsconstrain1Type
	Dmaapbperii2s0pmsconstrain0           RegisterDmaapbperii2s0pmsconstrain0Type
	Dmaapbperii2s0pmsconstrain1           RegisterDmaapbperii2s0pmsconstrain1Type
	Dmaapbperii2s1pmsconstrain0           RegisterDmaapbperii2s1pmsconstrain0Type
	Dmaapbperii2s1pmsconstrain1           RegisterDmaapbperii2s1pmsconstrain1Type
	Dmaapbperimacpmsconstrain0            RegisterDmaapbperimacpmsconstrain0Type
	Dmaapbperimacpmsconstrain1            RegisterDmaapbperimacpmsconstrain1Type
	Dmaapbperibackuppmsconstrain0         RegisterDmaapbperibackuppmsconstrain0Type
	Dmaapbperibackuppmsconstrain1         RegisterDmaapbperibackuppmsconstrain1Type
	Dmaapbperiaespmsconstrain0            RegisterDmaapbperiaespmsconstrain0Type
	Dmaapbperiaespmsconstrain1            RegisterDmaapbperiaespmsconstrain1Type
	Dmaapbperishapmsconstrain0            RegisterDmaapbperishapmsconstrain0Type
	Dmaapbperishapmsconstrain1            RegisterDmaapbperishapmsconstrain1Type
	Dmaapbperiadcdacpmsconstrain0         RegisterDmaapbperiadcdacpmsconstrain0Type
	Dmaapbperiadcdacpmsconstrain1         RegisterDmaapbperiadcdacpmsconstrain1Type
	Dmaapbperirmtpmsconstrain0            RegisterDmaapbperirmtpmsconstrain0Type
	Dmaapbperirmtpmsconstrain1            RegisterDmaapbperirmtpmsconstrain1Type
	Dmaapbperilcdcampmsconstrain0         RegisterDmaapbperilcdcampmsconstrain0Type
	Dmaapbperilcdcampmsconstrain1         RegisterDmaapbperilcdcampmsconstrain1Type
	Dmaapbperiusbpmsconstrain0            RegisterDmaapbperiusbpmsconstrain0Type
	Dmaapbperiusbpmsconstrain1            RegisterDmaapbperiusbpmsconstrain1Type
	Dmaapbperilcpmsconstrain0             RegisterDmaapbperilcpmsconstrain0Type
	Dmaapbperilcpmsconstrain1             RegisterDmaapbperilcpmsconstrain1Type
	Dmaapbperisdiopmsconstrain0           RegisterDmaapbperisdiopmsconstrain0Type
	Dmaapbperisdiopmsconstrain1           RegisterDmaapbperisdiopmsconstrain1Type
	Dmaapbperipmsmonitor0                 RegisterDmaapbperipmsmonitor0Type
	Dmaapbperipmsmonitor1                 RegisterDmaapbperipmsmonitor1Type
	Dmaapbperipmsmonitor2                 RegisterDmaapbperipmsmonitor2Type
	Dmaapbperipmsmonitor3                 RegisterDmaapbperipmsmonitor3Type
	Corexiram0dram0dmasplitlineconstrain0 RegisterCorexiram0dram0dmasplitlineconstrain0Type
	Corexiram0dram0dmasplitlineconstrain1 RegisterCorexiram0dram0dmasplitlineconstrain1Type
	Corexiram0dram0dmasplitlineconstrain2 RegisterCorexiram0dram0dmasplitlineconstrain2Type
	Corexiram0dram0dmasplitlineconstrain3 RegisterCorexiram0dram0dmasplitlineconstrain3Type
	Corexiram0dram0dmasplitlineconstrain4 RegisterCorexiram0dram0dmasplitlineconstrain4Type
	Corexiram0dram0dmasplitlineconstrain5 RegisterCorexiram0dram0dmasplitlineconstrain5Type
	Corexiram0pmsconstrain0               RegisterCorexiram0pmsconstrain0Type
	Corexiram0pmsconstrain1               RegisterCorexiram0pmsconstrain1Type
	Corexiram0pmsconstrain2               RegisterCorexiram0pmsconstrain2Type
	Core0iram0pmsmonitor0                 RegisterCore0iram0pmsmonitor0Type
	Core0iram0pmsmonitor1                 RegisterCore0iram0pmsmonitor1Type
	Core0iram0pmsmonitor2                 RegisterCore0iram0pmsmonitor2Type
	Core1iram0pmsmonitor0                 RegisterCore1iram0pmsmonitor0Type
	Core1iram0pmsmonitor1                 RegisterCore1iram0pmsmonitor1Type
	Core1iram0pmsmonitor2                 RegisterCore1iram0pmsmonitor2Type
	Corexdram0pmsconstrain0               RegisterCorexdram0pmsconstrain0Type
	Corexdram0pmsconstrain1               RegisterCorexdram0pmsconstrain1Type
	Core0dram0pmsmonitor0                 RegisterCore0dram0pmsmonitor0Type
	Core0dram0pmsmonitor1                 RegisterCore0dram0pmsmonitor1Type
	Core0dram0pmsmonitor2                 RegisterCore0dram0pmsmonitor2Type
	Core0dram0pmsmonitor3                 RegisterCore0dram0pmsmonitor3Type
	Core1dram0pmsmonitor0                 RegisterCore1dram0pmsmonitor0Type
	Core1dram0pmsmonitor1                 RegisterCore1dram0pmsmonitor1Type
	Core1dram0pmsmonitor2                 RegisterCore1dram0pmsmonitor2Type
	Core1dram0pmsmonitor3                 RegisterCore1dram0pmsmonitor3Type
	Core0pifpmsconstrain0                 RegisterCore0pifpmsconstrain0Type
	Core0pifpmsconstrain1                 RegisterCore0pifpmsconstrain1Type
	Core0pifpmsconstrain2                 RegisterCore0pifpmsconstrain2Type
	Core0pifpmsconstrain3                 RegisterCore0pifpmsconstrain3Type
	Core0pifpmsconstrain4                 RegisterCore0pifpmsconstrain4Type
	Core0pifpmsconstrain5                 RegisterCore0pifpmsconstrain5Type
	Core0pifpmsconstrain6                 RegisterCore0pifpmsconstrain6Type
	Core0pifpmsconstrain7                 RegisterCore0pifpmsconstrain7Type
	Core0pifpmsconstrain8                 RegisterCore0pifpmsconstrain8Type
	Core0pifpmsconstrain9                 RegisterCore0pifpmsconstrain9Type
	Core0pifpmsconstrain10                RegisterCore0pifpmsconstrain10Type
	Core0pifpmsconstrain11                RegisterCore0pifpmsconstrain11Type
	Core0pifpmsconstrain12                RegisterCore0pifpmsconstrain12Type
	Core0pifpmsconstrain13                RegisterCore0pifpmsconstrain13Type
	Core0pifpmsconstrain14                RegisterCore0pifpmsconstrain14Type
	Core0regionpmsconstrain0              RegisterCore0regionpmsconstrain0Type
	Core0regionpmsconstrain1              RegisterCore0regionpmsconstrain1Type
	Core0regionpmsconstrain2              RegisterCore0regionpmsconstrain2Type
	Core0regionpmsconstrain3              RegisterCore0regionpmsconstrain3Type
	Core0regionpmsconstrain4              RegisterCore0regionpmsconstrain4Type
	Core0regionpmsconstrain5              RegisterCore0regionpmsconstrain5Type
	Core0regionpmsconstrain6              RegisterCore0regionpmsconstrain6Type
	Core0regionpmsconstrain7              RegisterCore0regionpmsconstrain7Type
	Core0regionpmsconstrain8              RegisterCore0regionpmsconstrain8Type
	Core0regionpmsconstrain9              RegisterCore0regionpmsconstrain9Type
	Core0regionpmsconstrain10             RegisterCore0regionpmsconstrain10Type
	Core0regionpmsconstrain11             RegisterCore0regionpmsconstrain11Type
	Core0regionpmsconstrain12             RegisterCore0regionpmsconstrain12Type
	Core0regionpmsconstrain13             RegisterCore0regionpmsconstrain13Type
	Core0regionpmsconstrain14             RegisterCore0regionpmsconstrain14Type
	Core0pifpmsmonitor0                   RegisterCore0pifpmsmonitor0Type
	Core0pifpmsmonitor1                   RegisterCore0pifpmsmonitor1Type
	Core0pifpmsmonitor2                   RegisterCore0pifpmsmonitor2Type
	Core0pifpmsmonitor3                   RegisterCore0pifpmsmonitor3Type
	Core0pifpmsmonitor4                   RegisterCore0pifpmsmonitor4Type
	Core0pifpmsmonitor5                   RegisterCore0pifpmsmonitor5Type
	Core0pifpmsmonitor6                   RegisterCore0pifpmsmonitor6Type
	Core0vecbaseoverridelock              RegisterCore0vecbaseoverridelockType
	Core0vecbaseoverride0                 RegisterCore0vecbaseoverride0Type
	Core0vecbaseoverride1                 RegisterCore0vecbaseoverride1Type
	Core0vecbaseoverride2                 RegisterCore0vecbaseoverride2Type
	Core0toomanyexceptionsmoverride0      RegisterCore0toomanyexceptionsmoverride0Type
	Core0toomanyexceptionsmoverride1      RegisterCore0toomanyexceptionsmoverride1Type
	Core1pifpmsconstrain0                 RegisterCore1pifpmsconstrain0Type
	Core1pifpmsconstrain1                 RegisterCore1pifpmsconstrain1Type
	Core1pifpmsconstrain2                 RegisterCore1pifpmsconstrain2Type
	Core1pifpmsconstrain3                 RegisterCore1pifpmsconstrain3Type
	Core1pifpmsconstrain4                 RegisterCore1pifpmsconstrain4Type
	Core1pifpmsconstrain5                 RegisterCore1pifpmsconstrain5Type
	Core1pifpmsconstrain6                 RegisterCore1pifpmsconstrain6Type
	Core1pifpmsconstrain7                 RegisterCore1pifpmsconstrain7Type
	Core1pifpmsconstrain8                 RegisterCore1pifpmsconstrain8Type
	Core1pifpmsconstrain9                 RegisterCore1pifpmsconstrain9Type
	Core1pifpmsconstrain10                RegisterCore1pifpmsconstrain10Type
	Core1pifpmsconstrain11                RegisterCore1pifpmsconstrain11Type
	Core1pifpmsconstrain12                RegisterCore1pifpmsconstrain12Type
	Core1pifpmsconstrain13                RegisterCore1pifpmsconstrain13Type
	Core1pifpmsconstrain14                RegisterCore1pifpmsconstrain14Type
	Core1regionpmsconstrain0              RegisterCore1regionpmsconstrain0Type
	Core1regionpmsconstrain1              RegisterCore1regionpmsconstrain1Type
	Core1regionpmsconstrain2              RegisterCore1regionpmsconstrain2Type
	Core1regionpmsconstrain3              RegisterCore1regionpmsconstrain3Type
	Core1regionpmsconstrain4              RegisterCore1regionpmsconstrain4Type
	Core1regionpmsconstrain5              RegisterCore1regionpmsconstrain5Type
	Core1regionpmsconstrain6              RegisterCore1regionpmsconstrain6Type
	Core1regionpmsconstrain7              RegisterCore1regionpmsconstrain7Type
	Core1regionpmsconstrain8              RegisterCore1regionpmsconstrain8Type
	Core1regionpmsconstrain9              RegisterCore1regionpmsconstrain9Type
	Core1regionpmsconstrain10             RegisterCore1regionpmsconstrain10Type
	Core1regionpmsconstrain11             RegisterCore1regionpmsconstrain11Type
	Core1regionpmsconstrain12             RegisterCore1regionpmsconstrain12Type
	Core1regionpmsconstrain13             RegisterCore1regionpmsconstrain13Type
	Core1regionpmsconstrain14             RegisterCore1regionpmsconstrain14Type
	Core1pifpmsmonitor0                   RegisterCore1pifpmsmonitor0Type
	Core1pifpmsmonitor1                   RegisterCore1pifpmsmonitor1Type
	Core1pifpmsmonitor2                   RegisterCore1pifpmsmonitor2Type
	Core1pifpmsmonitor3                   RegisterCore1pifpmsmonitor3Type
	Core1pifpmsmonitor4                   RegisterCore1pifpmsmonitor4Type
	Core1pifpmsmonitor5                   RegisterCore1pifpmsmonitor5Type
	Core1pifpmsmonitor6                   RegisterCore1pifpmsmonitor6Type
	Core1vecbaseoverridelock              RegisterCore1vecbaseoverridelockType
	Core1vecbaseoverride0                 RegisterCore1vecbaseoverride0Type
	Core1vecbaseoverride1                 RegisterCore1vecbaseoverride1Type
	Core1vecbaseoverride2                 RegisterCore1vecbaseoverride2Type
	Core1toomanyexceptionsmoverride0      RegisterCore1toomanyexceptionsmoverride0Type
	Core1toomanyexceptionsmoverride1      RegisterCore1toomanyexceptionsmoverride1Type
	Backupbuspmsconstrain0                RegisterBackupbuspmsconstrain0Type
	Backupbuspmsconstrain1                RegisterBackupbuspmsconstrain1Type
	Backupbuspmsconstrain2                RegisterBackupbuspmsconstrain2Type
	Backupbuspmsconstrain3                RegisterBackupbuspmsconstrain3Type
	Backupbuspmsconstrain4                RegisterBackupbuspmsconstrain4Type
	Backupbuspmsconstrain5                RegisterBackupbuspmsconstrain5Type
	Backupbuspmsconstrain6                RegisterBackupbuspmsconstrain6Type
	Backupbuspmsmonitor0                  RegisterBackupbuspmsmonitor0Type
	Backupbuspmsmonitor1                  RegisterBackupbuspmsmonitor1Type
	Backupbuspmsmonitor2                  RegisterBackupbuspmsmonitor2Type
	Backupbuspmsmonitor3                  RegisterBackupbuspmsmonitor3Type
	Edmaboundarylock                      RegisterEdmaboundarylockType
	Edmaboundary0                         RegisterEdmaboundary0Type
	Edmaboundary1                         RegisterEdmaboundary1Type
	Edmaboundary2                         RegisterEdmaboundary2Type
	Edmapmsspi2lock                       RegisterEdmapmsspi2lockType
	Edmapmsspi2                           RegisterEdmapmsspi2Type
	Edmapmsspi3lock                       RegisterEdmapmsspi3lockType
	Edmapmsspi3                           RegisterEdmapmsspi3Type
	Edmapmsuhci0lock                      RegisterEdmapmsuhci0lockType
	Edmapmsuhci0                          RegisterEdmapmsuhci0Type
	Edmapmsi2s0lock                       RegisterEdmapmsi2s0lockType
	Edmapmsi2s0                           RegisterEdmapmsi2s0Type
	Edmapmsi2s1lock                       RegisterEdmapmsi2s1lockType
	Edmapmsi2s1                           RegisterEdmapmsi2s1Type
	Edmapmslcdcamlock                     RegisterEdmapmslcdcamlockType
	Edmapmslcdcam                         RegisterEdmapmslcdcamType
	Edmapmsaeslock                        RegisterEdmapmsaeslockType
	Edmapmsaes                            RegisterEdmapmsaesType
	Edmapmsshalock                        RegisterEdmapmsshalockType
	Edmapmssha                            RegisterEdmapmsshaType
	Edmapmsadcdaclock                     RegisterEdmapmsadcdaclockType
	Edmapmsadcdac                         RegisterEdmapmsadcdacType
	Edmapmsrmtlock                        RegisterEdmapmsrmtlockType
	Edmapmsrmt                            RegisterEdmapmsrmtType
	Clockgate                             RegisterClockgateType
	Rtcpms                                RegisterRtcpmsType
	_                                     [3308]byte
	Date                                  RegisterDateType
}

// RegisterCachedataarrayconnect0Type Cache data array configuration register 0.
type RegisterCachedataarrayconnect0Type uint32

func (r *RegisterCachedataarrayconnect0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachedataarrayconnect0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachedataarrayconnect0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachedataarrayconnect0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachedataarrayconnect0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachedataarrayconnect0FieldCachedataarrayconnectlockShift = 0
	RegisterCachedataarrayconnect0FieldCachedataarrayconnectlockMask  = 0x1
)

// GetCachedataarrayconnectlock Set 1 to lock cache data array registers.
func (r *RegisterCachedataarrayconnect0Type) GetCachedataarrayconnectlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachedataarrayconnect0FieldCachedataarrayconnectlockMask) != 0
}

// SetCachedataarrayconnectlock Set 1 to lock cache data array registers.
func (r *RegisterCachedataarrayconnect0Type) SetCachedataarrayconnectlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachedataarrayconnect0FieldCachedataarrayconnectlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachedataarrayconnect0FieldCachedataarrayconnectlockMask)
	}
}

// RegisterCachedataarrayconnect1Type Cache data array configuration register 1.
type RegisterCachedataarrayconnect1Type uint32

func (r *RegisterCachedataarrayconnect1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachedataarrayconnect1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachedataarrayconnect1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachedataarrayconnect1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachedataarrayconnect1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachedataarrayconnect1FieldCachedataarrayconnectflattenShift = 0
	RegisterCachedataarrayconnect1FieldCachedataarrayconnectflattenMask  = 0xff
)

// GetCachedataarrayconnectflatten Cache data array connection configuration.
func (r *RegisterCachedataarrayconnect1Type) GetCachedataarrayconnectflatten() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCachedataarrayconnect1FieldCachedataarrayconnectflattenMask) >> RegisterCachedataarrayconnect1FieldCachedataarrayconnectflattenShift)
}

// SetCachedataarrayconnectflatten Cache data array connection configuration.
func (r *RegisterCachedataarrayconnect1Type) SetCachedataarrayconnectflatten(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCachedataarrayconnect1FieldCachedataarrayconnectflattenMask)|(uint32(value)<<RegisterCachedataarrayconnect1FieldCachedataarrayconnectflattenShift))
}

// RegisterApbperipheralaccess0Type APB peripheral configuration register 0.
type RegisterApbperipheralaccess0Type uint32

func (r *RegisterApbperipheralaccess0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApbperipheralaccess0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApbperipheralaccess0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApbperipheralaccess0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApbperipheralaccess0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApbperipheralaccess0FieldApbperipheralaccesslockShift = 0
	RegisterApbperipheralaccess0FieldApbperipheralaccesslockMask  = 0x1
)

// GetApbperipheralaccesslock Set 1 to lock APB peripheral Configuration Register.
func (r *RegisterApbperipheralaccess0Type) GetApbperipheralaccesslock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbperipheralaccess0FieldApbperipheralaccesslockMask) != 0
}

// SetApbperipheralaccesslock Set 1 to lock APB peripheral Configuration Register.
func (r *RegisterApbperipheralaccess0Type) SetApbperipheralaccesslock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbperipheralaccess0FieldApbperipheralaccesslockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbperipheralaccess0FieldApbperipheralaccesslockMask)
	}
}

// RegisterApbperipheralaccess1Type APB peripheral configuration register 1.
type RegisterApbperipheralaccess1Type uint32

func (r *RegisterApbperipheralaccess1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApbperipheralaccess1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApbperipheralaccess1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApbperipheralaccess1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApbperipheralaccess1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApbperipheralaccess1FieldApbperipheralaccesssplitburstShift = 0
	RegisterApbperipheralaccess1FieldApbperipheralaccesssplitburstMask  = 0x1
)

// GetApbperipheralaccesssplitburst Set 1 to support split function for AHB access to APB peripherals.
func (r *RegisterApbperipheralaccess1Type) GetApbperipheralaccesssplitburst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbperipheralaccess1FieldApbperipheralaccesssplitburstMask) != 0
}

// SetApbperipheralaccesssplitburst Set 1 to support split function for AHB access to APB peripherals.
func (r *RegisterApbperipheralaccess1Type) SetApbperipheralaccesssplitburst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbperipheralaccess1FieldApbperipheralaccesssplitburstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbperipheralaccess1FieldApbperipheralaccesssplitburstMask)
	}
}

// RegisterInternalsramusage0Type Internal SRAM configuration register 0.
type RegisterInternalsramusage0Type uint32

func (r *RegisterInternalsramusage0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInternalsramusage0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInternalsramusage0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInternalsramusage0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInternalsramusage0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInternalsramusage0FieldInternalsramusagelockShift = 0
	RegisterInternalsramusage0FieldInternalsramusagelockMask  = 0x1
)

// GetInternalsramusagelock Set 1 to lock internal SRAM Configuration Register.
func (r *RegisterInternalsramusage0Type) GetInternalsramusagelock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInternalsramusage0FieldInternalsramusagelockMask) != 0
}

// SetInternalsramusagelock Set 1 to lock internal SRAM Configuration Register.
func (r *RegisterInternalsramusage0Type) SetInternalsramusagelock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInternalsramusage0FieldInternalsramusagelockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInternalsramusage0FieldInternalsramusagelockMask)
	}
}

// RegisterInternalsramusage1Type Internal SRAM configuration register 1.
type RegisterInternalsramusage1Type uint32

func (r *RegisterInternalsramusage1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInternalsramusage1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInternalsramusage1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInternalsramusage1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInternalsramusage1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInternalsramusage1FieldInternalsramicacheusageShift = 0
	RegisterInternalsramusage1FieldInternalsramicacheusageMask  = 0x3
)

// GetInternalsramicacheusage Set 1 to someone bit means corresponding internal SRAM level can be accessed by icache.
func (r *RegisterInternalsramusage1Type) GetInternalsramicacheusage() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInternalsramusage1FieldInternalsramicacheusageMask) >> RegisterInternalsramusage1FieldInternalsramicacheusageShift)
}

// SetInternalsramicacheusage Set 1 to someone bit means corresponding internal SRAM level can be accessed by icache.
func (r *RegisterInternalsramusage1Type) SetInternalsramicacheusage(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInternalsramusage1FieldInternalsramicacheusageMask)|(uint32(value)<<RegisterInternalsramusage1FieldInternalsramicacheusageShift))
}

const (
	RegisterInternalsramusage1FieldInternalsramdcacheusageShift = 2
	RegisterInternalsramusage1FieldInternalsramdcacheusageMask  = 0xc
)

// GetInternalsramdcacheusage Set 1 to someone bit means corresponding internal SRAM level can be accessed by dcache.
func (r *RegisterInternalsramusage1Type) GetInternalsramdcacheusage() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInternalsramusage1FieldInternalsramdcacheusageMask) >> RegisterInternalsramusage1FieldInternalsramdcacheusageShift)
}

// SetInternalsramdcacheusage Set 1 to someone bit means corresponding internal SRAM level can be accessed by dcache.
func (r *RegisterInternalsramusage1Type) SetInternalsramdcacheusage(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInternalsramusage1FieldInternalsramdcacheusageMask)|(uint32(value)<<RegisterInternalsramusage1FieldInternalsramdcacheusageShift))
}

const (
	RegisterInternalsramusage1FieldInternalsramcpuusageShift = 4
	RegisterInternalsramusage1FieldInternalsramcpuusageMask  = 0x7f0
)

// GetInternalsramcpuusage Set 1 to someone bit means corresponding internal SRAM level can be accessed by cpu.
func (r *RegisterInternalsramusage1Type) GetInternalsramcpuusage() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInternalsramusage1FieldInternalsramcpuusageMask) >> RegisterInternalsramusage1FieldInternalsramcpuusageShift)
}

// SetInternalsramcpuusage Set 1 to someone bit means corresponding internal SRAM level can be accessed by cpu.
func (r *RegisterInternalsramusage1Type) SetInternalsramcpuusage(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInternalsramusage1FieldInternalsramcpuusageMask)|(uint32(value)<<RegisterInternalsramusage1FieldInternalsramcpuusageShift))
}

// RegisterInternalsramusage2Type Internal SRAM configuration register 2.
type RegisterInternalsramusage2Type uint32

func (r *RegisterInternalsramusage2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInternalsramusage2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInternalsramusage2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInternalsramusage2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInternalsramusage2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInternalsramusage2FieldInternalsramcore0traceusageShift = 0
	RegisterInternalsramusage2FieldInternalsramcore0traceusageMask  = 0x7f
)

// GetInternalsramcore0traceusage Set 1 to someone bit means corresponding internal SRAM level can be accessed by core0 trace bus.
func (r *RegisterInternalsramusage2Type) GetInternalsramcore0traceusage() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInternalsramusage2FieldInternalsramcore0traceusageMask) >> RegisterInternalsramusage2FieldInternalsramcore0traceusageShift)
}

// SetInternalsramcore0traceusage Set 1 to someone bit means corresponding internal SRAM level can be accessed by core0 trace bus.
func (r *RegisterInternalsramusage2Type) SetInternalsramcore0traceusage(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInternalsramusage2FieldInternalsramcore0traceusageMask)|(uint32(value)<<RegisterInternalsramusage2FieldInternalsramcore0traceusageShift))
}

const (
	RegisterInternalsramusage2FieldInternalsramcore1traceusageShift = 7
	RegisterInternalsramusage2FieldInternalsramcore1traceusageMask  = 0x3f80
)

// GetInternalsramcore1traceusage Set 1 to someone bit means corresponding internal SRAM level can be accessed by core1 trace bus.
func (r *RegisterInternalsramusage2Type) GetInternalsramcore1traceusage() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInternalsramusage2FieldInternalsramcore1traceusageMask) >> RegisterInternalsramusage2FieldInternalsramcore1traceusageShift)
}

// SetInternalsramcore1traceusage Set 1 to someone bit means corresponding internal SRAM level can be accessed by core1 trace bus.
func (r *RegisterInternalsramusage2Type) SetInternalsramcore1traceusage(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInternalsramusage2FieldInternalsramcore1traceusageMask)|(uint32(value)<<RegisterInternalsramusage2FieldInternalsramcore1traceusageShift))
}

const (
	RegisterInternalsramusage2FieldInternalsramcore0traceallocShift = 14
	RegisterInternalsramusage2FieldInternalsramcore0traceallocMask  = 0xc000
)

// GetInternalsramcore0tracealloc Which internal SRAM bank (16KB) of 64KB can be accessed by core0 trace bus.
func (r *RegisterInternalsramusage2Type) GetInternalsramcore0tracealloc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInternalsramusage2FieldInternalsramcore0traceallocMask) >> RegisterInternalsramusage2FieldInternalsramcore0traceallocShift)
}

// SetInternalsramcore0tracealloc Which internal SRAM bank (16KB) of 64KB can be accessed by core0 trace bus.
func (r *RegisterInternalsramusage2Type) SetInternalsramcore0tracealloc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInternalsramusage2FieldInternalsramcore0traceallocMask)|(uint32(value)<<RegisterInternalsramusage2FieldInternalsramcore0traceallocShift))
}

const (
	RegisterInternalsramusage2FieldInternalsramcore1traceallocShift = 16
	RegisterInternalsramusage2FieldInternalsramcore1traceallocMask  = 0x30000
)

// GetInternalsramcore1tracealloc Which internal SRAM bank (16KB) of 64KB can be accessed by core1 trace bus.
func (r *RegisterInternalsramusage2Type) GetInternalsramcore1tracealloc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInternalsramusage2FieldInternalsramcore1traceallocMask) >> RegisterInternalsramusage2FieldInternalsramcore1traceallocShift)
}

// SetInternalsramcore1tracealloc Which internal SRAM bank (16KB) of 64KB can be accessed by core1 trace bus.
func (r *RegisterInternalsramusage2Type) SetInternalsramcore1tracealloc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInternalsramusage2FieldInternalsramcore1traceallocMask)|(uint32(value)<<RegisterInternalsramusage2FieldInternalsramcore1traceallocShift))
}

// RegisterInternalsramusage3Type Internal SRAM configuration register 3.
type RegisterInternalsramusage3Type uint32

func (r *RegisterInternalsramusage3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInternalsramusage3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInternalsramusage3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInternalsramusage3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInternalsramusage3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInternalsramusage3FieldInternalsrammacdumpusageShift = 0
	RegisterInternalsramusage3FieldInternalsrammacdumpusageMask  = 0xf
)

// GetInternalsrammacdumpusage Set 1 to someone bit means corresponding internal SRAM level can be accessed by mac dump.
func (r *RegisterInternalsramusage3Type) GetInternalsrammacdumpusage() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInternalsramusage3FieldInternalsrammacdumpusageMask) >> RegisterInternalsramusage3FieldInternalsrammacdumpusageShift)
}

// SetInternalsrammacdumpusage Set 1 to someone bit means corresponding internal SRAM level can be accessed by mac dump.
func (r *RegisterInternalsramusage3Type) SetInternalsrammacdumpusage(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInternalsramusage3FieldInternalsrammacdumpusageMask)|(uint32(value)<<RegisterInternalsramusage3FieldInternalsrammacdumpusageShift))
}

// RegisterInternalsramusage4Type Internal SRAM configuration register 4.
type RegisterInternalsramusage4Type uint32

func (r *RegisterInternalsramusage4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInternalsramusage4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInternalsramusage4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInternalsramusage4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInternalsramusage4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInternalsramusage4FieldInternalsramlogusageShift = 0
	RegisterInternalsramusage4FieldInternalsramlogusageMask  = 0x7f
)

// GetInternalsramlogusage Set 1 to someone bit means corresponding internal SRAM level can be accessed by log bus.
func (r *RegisterInternalsramusage4Type) GetInternalsramlogusage() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInternalsramusage4FieldInternalsramlogusageMask) >> RegisterInternalsramusage4FieldInternalsramlogusageShift)
}

// SetInternalsramlogusage Set 1 to someone bit means corresponding internal SRAM level can be accessed by log bus.
func (r *RegisterInternalsramusage4Type) SetInternalsramlogusage(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInternalsramusage4FieldInternalsramlogusageMask)|(uint32(value)<<RegisterInternalsramusage4FieldInternalsramlogusageShift))
}

// RegisterRetentiondisableType Retention configuration register.
type RegisterRetentiondisableType uint32

func (r *RegisterRetentiondisableType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRetentiondisableType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRetentiondisableType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRetentiondisableType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRetentiondisableType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRetentiondisableFieldRetentiondisableShift = 0
	RegisterRetentiondisableFieldRetentiondisableMask  = 0x1
)

// GetRetentiondisable Set 1 to disable retention function and lock disable state.
func (r *RegisterRetentiondisableType) GetRetentiondisable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRetentiondisableFieldRetentiondisableMask) != 0
}

// SetRetentiondisable Set 1 to disable retention function and lock disable state.
func (r *RegisterRetentiondisableType) SetRetentiondisable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRetentiondisableFieldRetentiondisableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRetentiondisableFieldRetentiondisableMask)
	}
}

// RegisterCachetagaccess0Type Cache tag configuration register 0.
type RegisterCachetagaccess0Type uint32

func (r *RegisterCachetagaccess0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachetagaccess0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachetagaccess0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachetagaccess0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachetagaccess0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachetagaccess0FieldCachetagaccesslockShift = 0
	RegisterCachetagaccess0FieldCachetagaccesslockMask  = 0x1
)

// GetCachetagaccesslock Set 1 to lock cache tag Configuration Register.
func (r *RegisterCachetagaccess0Type) GetCachetagaccesslock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachetagaccess0FieldCachetagaccesslockMask) != 0
}

// SetCachetagaccesslock Set 1 to lock cache tag Configuration Register.
func (r *RegisterCachetagaccess0Type) SetCachetagaccesslock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachetagaccess0FieldCachetagaccesslockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachetagaccess0FieldCachetagaccesslockMask)
	}
}

// RegisterCachetagaccess1Type Cache tag configuration register 1.
type RegisterCachetagaccess1Type uint32

func (r *RegisterCachetagaccess1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachetagaccess1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachetagaccess1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachetagaccess1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachetagaccess1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachetagaccess1FieldProitagrdacsShift = 0
	RegisterCachetagaccess1FieldProitagrdacsMask  = 0x1
)

// GetProitagrdacs Set 1 to enable Icache read access tag memory.
func (r *RegisterCachetagaccess1Type) GetProitagrdacs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachetagaccess1FieldProitagrdacsMask) != 0
}

// SetProitagrdacs Set 1 to enable Icache read access tag memory.
func (r *RegisterCachetagaccess1Type) SetProitagrdacs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachetagaccess1FieldProitagrdacsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachetagaccess1FieldProitagrdacsMask)
	}
}

const (
	RegisterCachetagaccess1FieldProitagwracsShift = 1
	RegisterCachetagaccess1FieldProitagwracsMask  = 0x2
)

// GetProitagwracs Set 1 to enable Icache wrtie access tag memory.
func (r *RegisterCachetagaccess1Type) GetProitagwracs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachetagaccess1FieldProitagwracsMask) != 0
}

// SetProitagwracs Set 1 to enable Icache wrtie access tag memory.
func (r *RegisterCachetagaccess1Type) SetProitagwracs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachetagaccess1FieldProitagwracsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachetagaccess1FieldProitagwracsMask)
	}
}

const (
	RegisterCachetagaccess1FieldProdtagrdacsShift = 2
	RegisterCachetagaccess1FieldProdtagrdacsMask  = 0x4
)

// GetProdtagrdacs Set 1 to enable Dcache read access tag memory.
func (r *RegisterCachetagaccess1Type) GetProdtagrdacs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachetagaccess1FieldProdtagrdacsMask) != 0
}

// SetProdtagrdacs Set 1 to enable Dcache read access tag memory.
func (r *RegisterCachetagaccess1Type) SetProdtagrdacs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachetagaccess1FieldProdtagrdacsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachetagaccess1FieldProdtagrdacsMask)
	}
}

const (
	RegisterCachetagaccess1FieldProdtagwracsShift = 3
	RegisterCachetagaccess1FieldProdtagwracsMask  = 0x8
)

// GetProdtagwracs Set 1 to enable Dcache wrtie access tag memory.
func (r *RegisterCachetagaccess1Type) GetProdtagwracs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachetagaccess1FieldProdtagwracsMask) != 0
}

// SetProdtagwracs Set 1 to enable Dcache wrtie access tag memory.
func (r *RegisterCachetagaccess1Type) SetProdtagwracs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachetagaccess1FieldProdtagwracsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachetagaccess1FieldProdtagwracsMask)
	}
}

// RegisterCachemmuaccess0Type Cache MMU configuration register 0.
type RegisterCachemmuaccess0Type uint32

func (r *RegisterCachemmuaccess0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachemmuaccess0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachemmuaccess0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachemmuaccess0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachemmuaccess0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachemmuaccess0FieldCachemmuaccesslockShift = 0
	RegisterCachemmuaccess0FieldCachemmuaccesslockMask  = 0x1
)

// GetCachemmuaccesslock Set 1 to lock cache MMU registers.
func (r *RegisterCachemmuaccess0Type) GetCachemmuaccesslock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachemmuaccess0FieldCachemmuaccesslockMask) != 0
}

// SetCachemmuaccesslock Set 1 to lock cache MMU registers.
func (r *RegisterCachemmuaccess0Type) SetCachemmuaccesslock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachemmuaccess0FieldCachemmuaccesslockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachemmuaccess0FieldCachemmuaccesslockMask)
	}
}

// RegisterCachemmuaccess1Type Cache MMU configuration register 1.
type RegisterCachemmuaccess1Type uint32

func (r *RegisterCachemmuaccess1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachemmuaccess1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachemmuaccess1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachemmuaccess1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachemmuaccess1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachemmuaccess1FieldPrommurdacsShift = 0
	RegisterCachemmuaccess1FieldPrommurdacsMask  = 0x1
)

// GetPrommurdacs Set 1 to enable read access MMU memory.
func (r *RegisterCachemmuaccess1Type) GetPrommurdacs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachemmuaccess1FieldPrommurdacsMask) != 0
}

// SetPrommurdacs Set 1 to enable read access MMU memory.
func (r *RegisterCachemmuaccess1Type) SetPrommurdacs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachemmuaccess1FieldPrommurdacsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachemmuaccess1FieldPrommurdacsMask)
	}
}

const (
	RegisterCachemmuaccess1FieldPrommuwracsShift = 1
	RegisterCachemmuaccess1FieldPrommuwracsMask  = 0x2
)

// GetPrommuwracs Set 1 to enable write access MMU memory.
func (r *RegisterCachemmuaccess1Type) GetPrommuwracs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachemmuaccess1FieldPrommuwracsMask) != 0
}

// SetPrommuwracs Set 1 to enable write access MMU memory.
func (r *RegisterCachemmuaccess1Type) SetPrommuwracs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachemmuaccess1FieldPrommuwracsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachemmuaccess1FieldPrommuwracsMask)
	}
}

// RegisterDmaapbperispi2pmsconstrain0Type spi2 dma permission configuration register 0.
type RegisterDmaapbperispi2pmsconstrain0Type uint32

func (r *RegisterDmaapbperispi2pmsconstrain0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperispi2pmsconstrain0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperispi2pmsconstrain0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperispi2pmsconstrain0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperispi2pmsconstrain0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperispi2pmsconstrain0FieldDmaapbperispi2pmsconstrainlockShift = 0
	RegisterDmaapbperispi2pmsconstrain0FieldDmaapbperispi2pmsconstrainlockMask  = 0x1
)

// GetDmaapbperispi2pmsconstrainlock Set 1 to lock spi2 dma permission Configuration Register.
func (r *RegisterDmaapbperispi2pmsconstrain0Type) GetDmaapbperispi2pmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperispi2pmsconstrain0FieldDmaapbperispi2pmsconstrainlockMask) != 0
}

// SetDmaapbperispi2pmsconstrainlock Set 1 to lock spi2 dma permission Configuration Register.
func (r *RegisterDmaapbperispi2pmsconstrain0Type) SetDmaapbperispi2pmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbperispi2pmsconstrain0FieldDmaapbperispi2pmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperispi2pmsconstrain0FieldDmaapbperispi2pmsconstrainlockMask)
	}
}

// RegisterDmaapbperispi2pmsconstrain1Type spi2 dma permission configuration register 1.
type RegisterDmaapbperispi2pmsconstrain1Type uint32

func (r *RegisterDmaapbperispi2pmsconstrain1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperispi2pmsconstrain1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperispi2pmsconstrain1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperispi2pmsconstrain1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperispi2pmsconstrain1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsrampms0Shift = 0
	RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsrampms0Mask  = 0x3
)

// GetDmaapbperispi2pmsconstrainsrampms0 spi2's permission(store,load) in data region0 of SRAM
func (r *RegisterDmaapbperispi2pmsconstrain1Type) GetDmaapbperispi2pmsconstrainsrampms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsrampms0Mask) >> RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsrampms0Shift)
}

// SetDmaapbperispi2pmsconstrainsrampms0 spi2's permission(store,load) in data region0 of SRAM
func (r *RegisterDmaapbperispi2pmsconstrain1Type) SetDmaapbperispi2pmsconstrainsrampms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsrampms0Mask)|(uint32(value)<<RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsrampms0Shift))
}

const (
	RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsrampms1Shift = 2
	RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsrampms1Mask  = 0xc
)

// GetDmaapbperispi2pmsconstrainsrampms1 spi2's permission(store,load) in data region1 of SRAM
func (r *RegisterDmaapbperispi2pmsconstrain1Type) GetDmaapbperispi2pmsconstrainsrampms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsrampms1Mask) >> RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsrampms1Shift)
}

// SetDmaapbperispi2pmsconstrainsrampms1 spi2's permission(store,load) in data region1 of SRAM
func (r *RegisterDmaapbperispi2pmsconstrain1Type) SetDmaapbperispi2pmsconstrainsrampms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsrampms1Mask)|(uint32(value)<<RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsrampms1Shift))
}

const (
	RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsrampms2Shift = 4
	RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsrampms2Mask  = 0x30
)

// GetDmaapbperispi2pmsconstrainsrampms2 spi2's permission(store,load) in data region2 of SRAM
func (r *RegisterDmaapbperispi2pmsconstrain1Type) GetDmaapbperispi2pmsconstrainsrampms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsrampms2Mask) >> RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsrampms2Shift)
}

// SetDmaapbperispi2pmsconstrainsrampms2 spi2's permission(store,load) in data region2 of SRAM
func (r *RegisterDmaapbperispi2pmsconstrain1Type) SetDmaapbperispi2pmsconstrainsrampms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsrampms2Mask)|(uint32(value)<<RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsrampms2Shift))
}

const (
	RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsrampms3Shift = 6
	RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsrampms3Mask  = 0xc0
)

// GetDmaapbperispi2pmsconstrainsrampms3 spi2's permission(store,load) in data region3 of SRAM
func (r *RegisterDmaapbperispi2pmsconstrain1Type) GetDmaapbperispi2pmsconstrainsrampms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsrampms3Mask) >> RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsrampms3Shift)
}

// SetDmaapbperispi2pmsconstrainsrampms3 spi2's permission(store,load) in data region3 of SRAM
func (r *RegisterDmaapbperispi2pmsconstrain1Type) SetDmaapbperispi2pmsconstrainsrampms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsrampms3Mask)|(uint32(value)<<RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsrampms3Shift))
}

const (
	RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramcachedataarraypms0Shift = 8
	RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramcachedataarraypms0Mask  = 0x300
)

// GetDmaapbperispi2pmsconstrainsramcachedataarraypms0 spi2's permission(store,load) in dcache data sram block0
func (r *RegisterDmaapbperispi2pmsconstrain1Type) GetDmaapbperispi2pmsconstrainsramcachedataarraypms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramcachedataarraypms0Mask) >> RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramcachedataarraypms0Shift)
}

// SetDmaapbperispi2pmsconstrainsramcachedataarraypms0 spi2's permission(store,load) in dcache data sram block0
func (r *RegisterDmaapbperispi2pmsconstrain1Type) SetDmaapbperispi2pmsconstrainsramcachedataarraypms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramcachedataarraypms0Mask)|(uint32(value)<<RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramcachedataarraypms0Shift))
}

const (
	RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramcachedataarraypms1Shift = 10
	RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramcachedataarraypms1Mask  = 0xc00
)

// GetDmaapbperispi2pmsconstrainsramcachedataarraypms1 spi2's permission(store,load) in dcache data sram block1
func (r *RegisterDmaapbperispi2pmsconstrain1Type) GetDmaapbperispi2pmsconstrainsramcachedataarraypms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramcachedataarraypms1Mask) >> RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramcachedataarraypms1Shift)
}

// SetDmaapbperispi2pmsconstrainsramcachedataarraypms1 spi2's permission(store,load) in dcache data sram block1
func (r *RegisterDmaapbperispi2pmsconstrain1Type) SetDmaapbperispi2pmsconstrainsramcachedataarraypms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramcachedataarraypms1Mask)|(uint32(value)<<RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramcachedataarraypms1Shift))
}

// RegisterDmaapbperispi3pmsconstrain0Type spi3 dma permission configuration register 0.
type RegisterDmaapbperispi3pmsconstrain0Type uint32

func (r *RegisterDmaapbperispi3pmsconstrain0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperispi3pmsconstrain0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperispi3pmsconstrain0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperispi3pmsconstrain0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperispi3pmsconstrain0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperispi3pmsconstrain0FieldDmaapbperispi3pmsconstrainlockShift = 0
	RegisterDmaapbperispi3pmsconstrain0FieldDmaapbperispi3pmsconstrainlockMask  = 0x1
)

// GetDmaapbperispi3pmsconstrainlock Set 1 to lock spi3 dma permission Configuration Register.
func (r *RegisterDmaapbperispi3pmsconstrain0Type) GetDmaapbperispi3pmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperispi3pmsconstrain0FieldDmaapbperispi3pmsconstrainlockMask) != 0
}

// SetDmaapbperispi3pmsconstrainlock Set 1 to lock spi3 dma permission Configuration Register.
func (r *RegisterDmaapbperispi3pmsconstrain0Type) SetDmaapbperispi3pmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbperispi3pmsconstrain0FieldDmaapbperispi3pmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperispi3pmsconstrain0FieldDmaapbperispi3pmsconstrainlockMask)
	}
}

// RegisterDmaapbperispi3pmsconstrain1Type spi3 dma permission configuration register 1.
type RegisterDmaapbperispi3pmsconstrain1Type uint32

func (r *RegisterDmaapbperispi3pmsconstrain1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperispi3pmsconstrain1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperispi3pmsconstrain1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperispi3pmsconstrain1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperispi3pmsconstrain1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsrampms0Shift = 0
	RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsrampms0Mask  = 0x3
)

// GetDmaapbperispi3pmsconstrainsrampms0 spi3's permission(store,load) in data region0 of SRAM
func (r *RegisterDmaapbperispi3pmsconstrain1Type) GetDmaapbperispi3pmsconstrainsrampms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsrampms0Mask) >> RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsrampms0Shift)
}

// SetDmaapbperispi3pmsconstrainsrampms0 spi3's permission(store,load) in data region0 of SRAM
func (r *RegisterDmaapbperispi3pmsconstrain1Type) SetDmaapbperispi3pmsconstrainsrampms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsrampms0Mask)|(uint32(value)<<RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsrampms0Shift))
}

const (
	RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsrampms1Shift = 2
	RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsrampms1Mask  = 0xc
)

// GetDmaapbperispi3pmsconstrainsrampms1 spi3's permission(store,load) in data region1 of SRAM
func (r *RegisterDmaapbperispi3pmsconstrain1Type) GetDmaapbperispi3pmsconstrainsrampms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsrampms1Mask) >> RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsrampms1Shift)
}

// SetDmaapbperispi3pmsconstrainsrampms1 spi3's permission(store,load) in data region1 of SRAM
func (r *RegisterDmaapbperispi3pmsconstrain1Type) SetDmaapbperispi3pmsconstrainsrampms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsrampms1Mask)|(uint32(value)<<RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsrampms1Shift))
}

const (
	RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsrampms2Shift = 4
	RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsrampms2Mask  = 0x30
)

// GetDmaapbperispi3pmsconstrainsrampms2 spi3's permission(store,load) in data region2 of SRAM
func (r *RegisterDmaapbperispi3pmsconstrain1Type) GetDmaapbperispi3pmsconstrainsrampms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsrampms2Mask) >> RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsrampms2Shift)
}

// SetDmaapbperispi3pmsconstrainsrampms2 spi3's permission(store,load) in data region2 of SRAM
func (r *RegisterDmaapbperispi3pmsconstrain1Type) SetDmaapbperispi3pmsconstrainsrampms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsrampms2Mask)|(uint32(value)<<RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsrampms2Shift))
}

const (
	RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsrampms3Shift = 6
	RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsrampms3Mask  = 0xc0
)

// GetDmaapbperispi3pmsconstrainsrampms3 spi3's permission(store,load) in data region3 of SRAM
func (r *RegisterDmaapbperispi3pmsconstrain1Type) GetDmaapbperispi3pmsconstrainsrampms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsrampms3Mask) >> RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsrampms3Shift)
}

// SetDmaapbperispi3pmsconstrainsrampms3 spi3's permission(store,load) in data region3 of SRAM
func (r *RegisterDmaapbperispi3pmsconstrain1Type) SetDmaapbperispi3pmsconstrainsrampms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsrampms3Mask)|(uint32(value)<<RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsrampms3Shift))
}

const (
	RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsramcachedataarraypms0Shift = 8
	RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsramcachedataarraypms0Mask  = 0x300
)

// GetDmaapbperispi3pmsconstrainsramcachedataarraypms0 spi3's permission(store,load) in dcache data sram block0
func (r *RegisterDmaapbperispi3pmsconstrain1Type) GetDmaapbperispi3pmsconstrainsramcachedataarraypms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsramcachedataarraypms0Mask) >> RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsramcachedataarraypms0Shift)
}

// SetDmaapbperispi3pmsconstrainsramcachedataarraypms0 spi3's permission(store,load) in dcache data sram block0
func (r *RegisterDmaapbperispi3pmsconstrain1Type) SetDmaapbperispi3pmsconstrainsramcachedataarraypms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsramcachedataarraypms0Mask)|(uint32(value)<<RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsramcachedataarraypms0Shift))
}

const (
	RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsramcachedataarraypms1Shift = 10
	RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsramcachedataarraypms1Mask  = 0xc00
)

// GetDmaapbperispi3pmsconstrainsramcachedataarraypms1 spi3's permission(store,load) in dcache data sram block1
func (r *RegisterDmaapbperispi3pmsconstrain1Type) GetDmaapbperispi3pmsconstrainsramcachedataarraypms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsramcachedataarraypms1Mask) >> RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsramcachedataarraypms1Shift)
}

// SetDmaapbperispi3pmsconstrainsramcachedataarraypms1 spi3's permission(store,load) in dcache data sram block1
func (r *RegisterDmaapbperispi3pmsconstrain1Type) SetDmaapbperispi3pmsconstrainsramcachedataarraypms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsramcachedataarraypms1Mask)|(uint32(value)<<RegisterDmaapbperispi3pmsconstrain1FieldDmaapbperispi3pmsconstrainsramcachedataarraypms1Shift))
}

// RegisterDmaapbperiuhci0pmsconstrain0Type uhci0 dma permission configuration register 0.
type RegisterDmaapbperiuhci0pmsconstrain0Type uint32

func (r *RegisterDmaapbperiuhci0pmsconstrain0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperiuhci0pmsconstrain0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperiuhci0pmsconstrain0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperiuhci0pmsconstrain0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperiuhci0pmsconstrain0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperiuhci0pmsconstrain0FieldDmaapbperiuhci0pmsconstrainlockShift = 0
	RegisterDmaapbperiuhci0pmsconstrain0FieldDmaapbperiuhci0pmsconstrainlockMask  = 0x1
)

// GetDmaapbperiuhci0pmsconstrainlock Set 1 to lock uhci0 dma permission Configuration Register.
func (r *RegisterDmaapbperiuhci0pmsconstrain0Type) GetDmaapbperiuhci0pmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiuhci0pmsconstrain0FieldDmaapbperiuhci0pmsconstrainlockMask) != 0
}

// SetDmaapbperiuhci0pmsconstrainlock Set 1 to lock uhci0 dma permission Configuration Register.
func (r *RegisterDmaapbperiuhci0pmsconstrain0Type) SetDmaapbperiuhci0pmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbperiuhci0pmsconstrain0FieldDmaapbperiuhci0pmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiuhci0pmsconstrain0FieldDmaapbperiuhci0pmsconstrainlockMask)
	}
}

// RegisterDmaapbperiuhci0pmsconstrain1Type uhci0 dma permission configuration register 1.
type RegisterDmaapbperiuhci0pmsconstrain1Type uint32

func (r *RegisterDmaapbperiuhci0pmsconstrain1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperiuhci0pmsconstrain1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperiuhci0pmsconstrain1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperiuhci0pmsconstrain1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperiuhci0pmsconstrain1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsrampms0Shift = 0
	RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsrampms0Mask  = 0x3
)

// GetDmaapbperiuhci0pmsconstrainsrampms0 uhci0's permission(store,load) in data region0 of SRAM
func (r *RegisterDmaapbperiuhci0pmsconstrain1Type) GetDmaapbperiuhci0pmsconstrainsrampms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsrampms0Mask) >> RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsrampms0Shift)
}

// SetDmaapbperiuhci0pmsconstrainsrampms0 uhci0's permission(store,load) in data region0 of SRAM
func (r *RegisterDmaapbperiuhci0pmsconstrain1Type) SetDmaapbperiuhci0pmsconstrainsrampms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsrampms0Mask)|(uint32(value)<<RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsrampms0Shift))
}

const (
	RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsrampms1Shift = 2
	RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsrampms1Mask  = 0xc
)

// GetDmaapbperiuhci0pmsconstrainsrampms1 uhci0's permission(store,load) in data region1 of SRAM
func (r *RegisterDmaapbperiuhci0pmsconstrain1Type) GetDmaapbperiuhci0pmsconstrainsrampms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsrampms1Mask) >> RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsrampms1Shift)
}

// SetDmaapbperiuhci0pmsconstrainsrampms1 uhci0's permission(store,load) in data region1 of SRAM
func (r *RegisterDmaapbperiuhci0pmsconstrain1Type) SetDmaapbperiuhci0pmsconstrainsrampms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsrampms1Mask)|(uint32(value)<<RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsrampms1Shift))
}

const (
	RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsrampms2Shift = 4
	RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsrampms2Mask  = 0x30
)

// GetDmaapbperiuhci0pmsconstrainsrampms2 uhci0's permission(store,load) in data region2 of SRAM
func (r *RegisterDmaapbperiuhci0pmsconstrain1Type) GetDmaapbperiuhci0pmsconstrainsrampms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsrampms2Mask) >> RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsrampms2Shift)
}

// SetDmaapbperiuhci0pmsconstrainsrampms2 uhci0's permission(store,load) in data region2 of SRAM
func (r *RegisterDmaapbperiuhci0pmsconstrain1Type) SetDmaapbperiuhci0pmsconstrainsrampms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsrampms2Mask)|(uint32(value)<<RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsrampms2Shift))
}

const (
	RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsrampms3Shift = 6
	RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsrampms3Mask  = 0xc0
)

// GetDmaapbperiuhci0pmsconstrainsrampms3 uhci0's permission(store,load) in data region3 of SRAM
func (r *RegisterDmaapbperiuhci0pmsconstrain1Type) GetDmaapbperiuhci0pmsconstrainsrampms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsrampms3Mask) >> RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsrampms3Shift)
}

// SetDmaapbperiuhci0pmsconstrainsrampms3 uhci0's permission(store,load) in data region3 of SRAM
func (r *RegisterDmaapbperiuhci0pmsconstrain1Type) SetDmaapbperiuhci0pmsconstrainsrampms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsrampms3Mask)|(uint32(value)<<RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsrampms3Shift))
}

const (
	RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsramcachedataarraypms0Shift = 8
	RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsramcachedataarraypms0Mask  = 0x300
)

// GetDmaapbperiuhci0pmsconstrainsramcachedataarraypms0 uhci0's permission(store,load) in dcache data sram block0
func (r *RegisterDmaapbperiuhci0pmsconstrain1Type) GetDmaapbperiuhci0pmsconstrainsramcachedataarraypms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsramcachedataarraypms0Mask) >> RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsramcachedataarraypms0Shift)
}

// SetDmaapbperiuhci0pmsconstrainsramcachedataarraypms0 uhci0's permission(store,load) in dcache data sram block0
func (r *RegisterDmaapbperiuhci0pmsconstrain1Type) SetDmaapbperiuhci0pmsconstrainsramcachedataarraypms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsramcachedataarraypms0Mask)|(uint32(value)<<RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsramcachedataarraypms0Shift))
}

const (
	RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsramcachedataarraypms1Shift = 10
	RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsramcachedataarraypms1Mask  = 0xc00
)

// GetDmaapbperiuhci0pmsconstrainsramcachedataarraypms1 uhci0's permission(store,load) in dcache data sram block1
func (r *RegisterDmaapbperiuhci0pmsconstrain1Type) GetDmaapbperiuhci0pmsconstrainsramcachedataarraypms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsramcachedataarraypms1Mask) >> RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsramcachedataarraypms1Shift)
}

// SetDmaapbperiuhci0pmsconstrainsramcachedataarraypms1 uhci0's permission(store,load) in dcache data sram block1
func (r *RegisterDmaapbperiuhci0pmsconstrain1Type) SetDmaapbperiuhci0pmsconstrainsramcachedataarraypms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsramcachedataarraypms1Mask)|(uint32(value)<<RegisterDmaapbperiuhci0pmsconstrain1FieldDmaapbperiuhci0pmsconstrainsramcachedataarraypms1Shift))
}

// RegisterDmaapbperii2s0pmsconstrain0Type i2s0 dma permission configuration register 0.
type RegisterDmaapbperii2s0pmsconstrain0Type uint32

func (r *RegisterDmaapbperii2s0pmsconstrain0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperii2s0pmsconstrain0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperii2s0pmsconstrain0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperii2s0pmsconstrain0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperii2s0pmsconstrain0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperii2s0pmsconstrain0FieldDmaapbperii2s0pmsconstrainlockShift = 0
	RegisterDmaapbperii2s0pmsconstrain0FieldDmaapbperii2s0pmsconstrainlockMask  = 0x1
)

// GetDmaapbperii2s0pmsconstrainlock Set 1 to lock i2s0 dma permission Configuration Register.
func (r *RegisterDmaapbperii2s0pmsconstrain0Type) GetDmaapbperii2s0pmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperii2s0pmsconstrain0FieldDmaapbperii2s0pmsconstrainlockMask) != 0
}

// SetDmaapbperii2s0pmsconstrainlock Set 1 to lock i2s0 dma permission Configuration Register.
func (r *RegisterDmaapbperii2s0pmsconstrain0Type) SetDmaapbperii2s0pmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbperii2s0pmsconstrain0FieldDmaapbperii2s0pmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperii2s0pmsconstrain0FieldDmaapbperii2s0pmsconstrainlockMask)
	}
}

// RegisterDmaapbperii2s0pmsconstrain1Type i2s0 dma permission configuration register 1.
type RegisterDmaapbperii2s0pmsconstrain1Type uint32

func (r *RegisterDmaapbperii2s0pmsconstrain1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperii2s0pmsconstrain1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperii2s0pmsconstrain1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperii2s0pmsconstrain1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperii2s0pmsconstrain1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsrampms0Shift = 0
	RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsrampms0Mask  = 0x3
)

// GetDmaapbperii2s0pmsconstrainsrampms0 i2s0's permission(store,load) in data region0 of SRAM
func (r *RegisterDmaapbperii2s0pmsconstrain1Type) GetDmaapbperii2s0pmsconstrainsrampms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsrampms0Mask) >> RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsrampms0Shift)
}

// SetDmaapbperii2s0pmsconstrainsrampms0 i2s0's permission(store,load) in data region0 of SRAM
func (r *RegisterDmaapbperii2s0pmsconstrain1Type) SetDmaapbperii2s0pmsconstrainsrampms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsrampms0Mask)|(uint32(value)<<RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsrampms0Shift))
}

const (
	RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsrampms1Shift = 2
	RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsrampms1Mask  = 0xc
)

// GetDmaapbperii2s0pmsconstrainsrampms1 i2s0's permission(store,load) in data region1 of SRAM
func (r *RegisterDmaapbperii2s0pmsconstrain1Type) GetDmaapbperii2s0pmsconstrainsrampms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsrampms1Mask) >> RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsrampms1Shift)
}

// SetDmaapbperii2s0pmsconstrainsrampms1 i2s0's permission(store,load) in data region1 of SRAM
func (r *RegisterDmaapbperii2s0pmsconstrain1Type) SetDmaapbperii2s0pmsconstrainsrampms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsrampms1Mask)|(uint32(value)<<RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsrampms1Shift))
}

const (
	RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsrampms2Shift = 4
	RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsrampms2Mask  = 0x30
)

// GetDmaapbperii2s0pmsconstrainsrampms2 i2s0's permission(store,load) in data region2 of SRAM
func (r *RegisterDmaapbperii2s0pmsconstrain1Type) GetDmaapbperii2s0pmsconstrainsrampms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsrampms2Mask) >> RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsrampms2Shift)
}

// SetDmaapbperii2s0pmsconstrainsrampms2 i2s0's permission(store,load) in data region2 of SRAM
func (r *RegisterDmaapbperii2s0pmsconstrain1Type) SetDmaapbperii2s0pmsconstrainsrampms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsrampms2Mask)|(uint32(value)<<RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsrampms2Shift))
}

const (
	RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsrampms3Shift = 6
	RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsrampms3Mask  = 0xc0
)

// GetDmaapbperii2s0pmsconstrainsrampms3 i2s0's permission(store,load) in data region3 of SRAM
func (r *RegisterDmaapbperii2s0pmsconstrain1Type) GetDmaapbperii2s0pmsconstrainsrampms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsrampms3Mask) >> RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsrampms3Shift)
}

// SetDmaapbperii2s0pmsconstrainsrampms3 i2s0's permission(store,load) in data region3 of SRAM
func (r *RegisterDmaapbperii2s0pmsconstrain1Type) SetDmaapbperii2s0pmsconstrainsrampms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsrampms3Mask)|(uint32(value)<<RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsrampms3Shift))
}

const (
	RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramcachedataarraypms0Shift = 8
	RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramcachedataarraypms0Mask  = 0x300
)

// GetDmaapbperii2s0pmsconstrainsramcachedataarraypms0 i2s0's permission(store,load) in dcache data sram block0
func (r *RegisterDmaapbperii2s0pmsconstrain1Type) GetDmaapbperii2s0pmsconstrainsramcachedataarraypms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramcachedataarraypms0Mask) >> RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramcachedataarraypms0Shift)
}

// SetDmaapbperii2s0pmsconstrainsramcachedataarraypms0 i2s0's permission(store,load) in dcache data sram block0
func (r *RegisterDmaapbperii2s0pmsconstrain1Type) SetDmaapbperii2s0pmsconstrainsramcachedataarraypms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramcachedataarraypms0Mask)|(uint32(value)<<RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramcachedataarraypms0Shift))
}

const (
	RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramcachedataarraypms1Shift = 10
	RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramcachedataarraypms1Mask  = 0xc00
)

// GetDmaapbperii2s0pmsconstrainsramcachedataarraypms1 i2s0's permission(store,load) in dcache data sram block1
func (r *RegisterDmaapbperii2s0pmsconstrain1Type) GetDmaapbperii2s0pmsconstrainsramcachedataarraypms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramcachedataarraypms1Mask) >> RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramcachedataarraypms1Shift)
}

// SetDmaapbperii2s0pmsconstrainsramcachedataarraypms1 i2s0's permission(store,load) in dcache data sram block1
func (r *RegisterDmaapbperii2s0pmsconstrain1Type) SetDmaapbperii2s0pmsconstrainsramcachedataarraypms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramcachedataarraypms1Mask)|(uint32(value)<<RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramcachedataarraypms1Shift))
}

// RegisterDmaapbperii2s1pmsconstrain0Type i2s1 dma permission configuration register 0.
type RegisterDmaapbperii2s1pmsconstrain0Type uint32

func (r *RegisterDmaapbperii2s1pmsconstrain0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperii2s1pmsconstrain0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperii2s1pmsconstrain0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperii2s1pmsconstrain0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperii2s1pmsconstrain0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperii2s1pmsconstrain0FieldDmaapbperii2s1pmsconstrainlockShift = 0
	RegisterDmaapbperii2s1pmsconstrain0FieldDmaapbperii2s1pmsconstrainlockMask  = 0x1
)

// GetDmaapbperii2s1pmsconstrainlock Set 1 to lock i2s1 dma permission Configuration Register.
func (r *RegisterDmaapbperii2s1pmsconstrain0Type) GetDmaapbperii2s1pmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperii2s1pmsconstrain0FieldDmaapbperii2s1pmsconstrainlockMask) != 0
}

// SetDmaapbperii2s1pmsconstrainlock Set 1 to lock i2s1 dma permission Configuration Register.
func (r *RegisterDmaapbperii2s1pmsconstrain0Type) SetDmaapbperii2s1pmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbperii2s1pmsconstrain0FieldDmaapbperii2s1pmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperii2s1pmsconstrain0FieldDmaapbperii2s1pmsconstrainlockMask)
	}
}

// RegisterDmaapbperii2s1pmsconstrain1Type i2s1 dma permission configuration register 1.
type RegisterDmaapbperii2s1pmsconstrain1Type uint32

func (r *RegisterDmaapbperii2s1pmsconstrain1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperii2s1pmsconstrain1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperii2s1pmsconstrain1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperii2s1pmsconstrain1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperii2s1pmsconstrain1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsrampms0Shift = 0
	RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsrampms0Mask  = 0x3
)

// GetDmaapbperii2s1pmsconstrainsrampms0 i2s1's permission(store,load) in data region0 of SRAM
func (r *RegisterDmaapbperii2s1pmsconstrain1Type) GetDmaapbperii2s1pmsconstrainsrampms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsrampms0Mask) >> RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsrampms0Shift)
}

// SetDmaapbperii2s1pmsconstrainsrampms0 i2s1's permission(store,load) in data region0 of SRAM
func (r *RegisterDmaapbperii2s1pmsconstrain1Type) SetDmaapbperii2s1pmsconstrainsrampms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsrampms0Mask)|(uint32(value)<<RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsrampms0Shift))
}

const (
	RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsrampms1Shift = 2
	RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsrampms1Mask  = 0xc
)

// GetDmaapbperii2s1pmsconstrainsrampms1 i2s1's permission(store,load) in data region1 of SRAM
func (r *RegisterDmaapbperii2s1pmsconstrain1Type) GetDmaapbperii2s1pmsconstrainsrampms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsrampms1Mask) >> RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsrampms1Shift)
}

// SetDmaapbperii2s1pmsconstrainsrampms1 i2s1's permission(store,load) in data region1 of SRAM
func (r *RegisterDmaapbperii2s1pmsconstrain1Type) SetDmaapbperii2s1pmsconstrainsrampms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsrampms1Mask)|(uint32(value)<<RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsrampms1Shift))
}

const (
	RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsrampms2Shift = 4
	RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsrampms2Mask  = 0x30
)

// GetDmaapbperii2s1pmsconstrainsrampms2 i2s1's permission(store,load) in data region2 of SRAM
func (r *RegisterDmaapbperii2s1pmsconstrain1Type) GetDmaapbperii2s1pmsconstrainsrampms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsrampms2Mask) >> RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsrampms2Shift)
}

// SetDmaapbperii2s1pmsconstrainsrampms2 i2s1's permission(store,load) in data region2 of SRAM
func (r *RegisterDmaapbperii2s1pmsconstrain1Type) SetDmaapbperii2s1pmsconstrainsrampms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsrampms2Mask)|(uint32(value)<<RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsrampms2Shift))
}

const (
	RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsrampms3Shift = 6
	RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsrampms3Mask  = 0xc0
)

// GetDmaapbperii2s1pmsconstrainsrampms3 i2s1's permission(store,load) in data region3 of SRAM
func (r *RegisterDmaapbperii2s1pmsconstrain1Type) GetDmaapbperii2s1pmsconstrainsrampms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsrampms3Mask) >> RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsrampms3Shift)
}

// SetDmaapbperii2s1pmsconstrainsrampms3 i2s1's permission(store,load) in data region3 of SRAM
func (r *RegisterDmaapbperii2s1pmsconstrain1Type) SetDmaapbperii2s1pmsconstrainsrampms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsrampms3Mask)|(uint32(value)<<RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsrampms3Shift))
}

const (
	RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsramcachedataarraypms0Shift = 8
	RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsramcachedataarraypms0Mask  = 0x300
)

// GetDmaapbperii2s1pmsconstrainsramcachedataarraypms0 i2s1's permission(store,load) in dcache data sram block0
func (r *RegisterDmaapbperii2s1pmsconstrain1Type) GetDmaapbperii2s1pmsconstrainsramcachedataarraypms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsramcachedataarraypms0Mask) >> RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsramcachedataarraypms0Shift)
}

// SetDmaapbperii2s1pmsconstrainsramcachedataarraypms0 i2s1's permission(store,load) in dcache data sram block0
func (r *RegisterDmaapbperii2s1pmsconstrain1Type) SetDmaapbperii2s1pmsconstrainsramcachedataarraypms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsramcachedataarraypms0Mask)|(uint32(value)<<RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsramcachedataarraypms0Shift))
}

const (
	RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsramcachedataarraypms1Shift = 10
	RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsramcachedataarraypms1Mask  = 0xc00
)

// GetDmaapbperii2s1pmsconstrainsramcachedataarraypms1 i2s1's permission(store,load) in dcache data sram block1
func (r *RegisterDmaapbperii2s1pmsconstrain1Type) GetDmaapbperii2s1pmsconstrainsramcachedataarraypms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsramcachedataarraypms1Mask) >> RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsramcachedataarraypms1Shift)
}

// SetDmaapbperii2s1pmsconstrainsramcachedataarraypms1 i2s1's permission(store,load) in dcache data sram block1
func (r *RegisterDmaapbperii2s1pmsconstrain1Type) SetDmaapbperii2s1pmsconstrainsramcachedataarraypms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsramcachedataarraypms1Mask)|(uint32(value)<<RegisterDmaapbperii2s1pmsconstrain1FieldDmaapbperii2s1pmsconstrainsramcachedataarraypms1Shift))
}

// RegisterDmaapbperimacpmsconstrain0Type mac dma permission configuration register 0.
type RegisterDmaapbperimacpmsconstrain0Type uint32

func (r *RegisterDmaapbperimacpmsconstrain0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperimacpmsconstrain0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperimacpmsconstrain0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperimacpmsconstrain0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperimacpmsconstrain0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperimacpmsconstrain0FieldDmaapbperimacpmsconstrainlockShift = 0
	RegisterDmaapbperimacpmsconstrain0FieldDmaapbperimacpmsconstrainlockMask  = 0x1
)

// GetDmaapbperimacpmsconstrainlock Set 1 to lock mac dma permission Configuration Register.
func (r *RegisterDmaapbperimacpmsconstrain0Type) GetDmaapbperimacpmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperimacpmsconstrain0FieldDmaapbperimacpmsconstrainlockMask) != 0
}

// SetDmaapbperimacpmsconstrainlock Set 1 to lock mac dma permission Configuration Register.
func (r *RegisterDmaapbperimacpmsconstrain0Type) SetDmaapbperimacpmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbperimacpmsconstrain0FieldDmaapbperimacpmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperimacpmsconstrain0FieldDmaapbperimacpmsconstrainlockMask)
	}
}

// RegisterDmaapbperimacpmsconstrain1Type mac dma permission configuration register 1.
type RegisterDmaapbperimacpmsconstrain1Type uint32

func (r *RegisterDmaapbperimacpmsconstrain1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperimacpmsconstrain1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperimacpmsconstrain1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperimacpmsconstrain1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperimacpmsconstrain1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsrampms0Shift = 0
	RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsrampms0Mask  = 0x3
)

// GetDmaapbperimacpmsconstrainsrampms0 mac's permission(store,load) in data region0 of SRAM
func (r *RegisterDmaapbperimacpmsconstrain1Type) GetDmaapbperimacpmsconstrainsrampms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsrampms0Mask) >> RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsrampms0Shift)
}

// SetDmaapbperimacpmsconstrainsrampms0 mac's permission(store,load) in data region0 of SRAM
func (r *RegisterDmaapbperimacpmsconstrain1Type) SetDmaapbperimacpmsconstrainsrampms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsrampms0Mask)|(uint32(value)<<RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsrampms0Shift))
}

const (
	RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsrampms1Shift = 2
	RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsrampms1Mask  = 0xc
)

// GetDmaapbperimacpmsconstrainsrampms1 mac's permission(store,load) in data region1 of SRAM
func (r *RegisterDmaapbperimacpmsconstrain1Type) GetDmaapbperimacpmsconstrainsrampms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsrampms1Mask) >> RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsrampms1Shift)
}

// SetDmaapbperimacpmsconstrainsrampms1 mac's permission(store,load) in data region1 of SRAM
func (r *RegisterDmaapbperimacpmsconstrain1Type) SetDmaapbperimacpmsconstrainsrampms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsrampms1Mask)|(uint32(value)<<RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsrampms1Shift))
}

const (
	RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsrampms2Shift = 4
	RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsrampms2Mask  = 0x30
)

// GetDmaapbperimacpmsconstrainsrampms2 mac's permission(store,load) in data region2 of SRAM
func (r *RegisterDmaapbperimacpmsconstrain1Type) GetDmaapbperimacpmsconstrainsrampms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsrampms2Mask) >> RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsrampms2Shift)
}

// SetDmaapbperimacpmsconstrainsrampms2 mac's permission(store,load) in data region2 of SRAM
func (r *RegisterDmaapbperimacpmsconstrain1Type) SetDmaapbperimacpmsconstrainsrampms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsrampms2Mask)|(uint32(value)<<RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsrampms2Shift))
}

const (
	RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsrampms3Shift = 6
	RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsrampms3Mask  = 0xc0
)

// GetDmaapbperimacpmsconstrainsrampms3 mac's permission(store,load) in data region3 of SRAM
func (r *RegisterDmaapbperimacpmsconstrain1Type) GetDmaapbperimacpmsconstrainsrampms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsrampms3Mask) >> RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsrampms3Shift)
}

// SetDmaapbperimacpmsconstrainsrampms3 mac's permission(store,load) in data region3 of SRAM
func (r *RegisterDmaapbperimacpmsconstrain1Type) SetDmaapbperimacpmsconstrainsrampms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsrampms3Mask)|(uint32(value)<<RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsrampms3Shift))
}

const (
	RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramcachedataarraypms0Shift = 8
	RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramcachedataarraypms0Mask  = 0x300
)

// GetDmaapbperimacpmsconstrainsramcachedataarraypms0 mac's permission(store,load) in dcache data sram block0
func (r *RegisterDmaapbperimacpmsconstrain1Type) GetDmaapbperimacpmsconstrainsramcachedataarraypms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramcachedataarraypms0Mask) >> RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramcachedataarraypms0Shift)
}

// SetDmaapbperimacpmsconstrainsramcachedataarraypms0 mac's permission(store,load) in dcache data sram block0
func (r *RegisterDmaapbperimacpmsconstrain1Type) SetDmaapbperimacpmsconstrainsramcachedataarraypms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramcachedataarraypms0Mask)|(uint32(value)<<RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramcachedataarraypms0Shift))
}

const (
	RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramcachedataarraypms1Shift = 10
	RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramcachedataarraypms1Mask  = 0xc00
)

// GetDmaapbperimacpmsconstrainsramcachedataarraypms1 mac's permission(store,load) in dcache data sram block1
func (r *RegisterDmaapbperimacpmsconstrain1Type) GetDmaapbperimacpmsconstrainsramcachedataarraypms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramcachedataarraypms1Mask) >> RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramcachedataarraypms1Shift)
}

// SetDmaapbperimacpmsconstrainsramcachedataarraypms1 mac's permission(store,load) in dcache data sram block1
func (r *RegisterDmaapbperimacpmsconstrain1Type) SetDmaapbperimacpmsconstrainsramcachedataarraypms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramcachedataarraypms1Mask)|(uint32(value)<<RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramcachedataarraypms1Shift))
}

// RegisterDmaapbperibackuppmsconstrain0Type backup dma permission configuration register 0.
type RegisterDmaapbperibackuppmsconstrain0Type uint32

func (r *RegisterDmaapbperibackuppmsconstrain0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperibackuppmsconstrain0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperibackuppmsconstrain0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperibackuppmsconstrain0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperibackuppmsconstrain0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperibackuppmsconstrain0FieldDmaapbperibackuppmsconstrainlockShift = 0
	RegisterDmaapbperibackuppmsconstrain0FieldDmaapbperibackuppmsconstrainlockMask  = 0x1
)

// GetDmaapbperibackuppmsconstrainlock Set 1 to lock backup dma permission Configuration Register.
func (r *RegisterDmaapbperibackuppmsconstrain0Type) GetDmaapbperibackuppmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperibackuppmsconstrain0FieldDmaapbperibackuppmsconstrainlockMask) != 0
}

// SetDmaapbperibackuppmsconstrainlock Set 1 to lock backup dma permission Configuration Register.
func (r *RegisterDmaapbperibackuppmsconstrain0Type) SetDmaapbperibackuppmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbperibackuppmsconstrain0FieldDmaapbperibackuppmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperibackuppmsconstrain0FieldDmaapbperibackuppmsconstrainlockMask)
	}
}

// RegisterDmaapbperibackuppmsconstrain1Type backup dma permission configuration register 1.
type RegisterDmaapbperibackuppmsconstrain1Type uint32

func (r *RegisterDmaapbperibackuppmsconstrain1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperibackuppmsconstrain1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperibackuppmsconstrain1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperibackuppmsconstrain1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperibackuppmsconstrain1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsrampms0Shift = 0
	RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsrampms0Mask  = 0x3
)

// GetDmaapbperibackuppmsconstrainsrampms0 backup's permission(store,load) in data region0 of SRAM
func (r *RegisterDmaapbperibackuppmsconstrain1Type) GetDmaapbperibackuppmsconstrainsrampms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsrampms0Mask) >> RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsrampms0Shift)
}

// SetDmaapbperibackuppmsconstrainsrampms0 backup's permission(store,load) in data region0 of SRAM
func (r *RegisterDmaapbperibackuppmsconstrain1Type) SetDmaapbperibackuppmsconstrainsrampms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsrampms0Mask)|(uint32(value)<<RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsrampms0Shift))
}

const (
	RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsrampms1Shift = 2
	RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsrampms1Mask  = 0xc
)

// GetDmaapbperibackuppmsconstrainsrampms1 backup's permission(store,load) in data region1 of SRAM
func (r *RegisterDmaapbperibackuppmsconstrain1Type) GetDmaapbperibackuppmsconstrainsrampms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsrampms1Mask) >> RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsrampms1Shift)
}

// SetDmaapbperibackuppmsconstrainsrampms1 backup's permission(store,load) in data region1 of SRAM
func (r *RegisterDmaapbperibackuppmsconstrain1Type) SetDmaapbperibackuppmsconstrainsrampms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsrampms1Mask)|(uint32(value)<<RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsrampms1Shift))
}

const (
	RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsrampms2Shift = 4
	RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsrampms2Mask  = 0x30
)

// GetDmaapbperibackuppmsconstrainsrampms2 backup's permission(store,load) in data region2 of SRAM
func (r *RegisterDmaapbperibackuppmsconstrain1Type) GetDmaapbperibackuppmsconstrainsrampms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsrampms2Mask) >> RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsrampms2Shift)
}

// SetDmaapbperibackuppmsconstrainsrampms2 backup's permission(store,load) in data region2 of SRAM
func (r *RegisterDmaapbperibackuppmsconstrain1Type) SetDmaapbperibackuppmsconstrainsrampms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsrampms2Mask)|(uint32(value)<<RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsrampms2Shift))
}

const (
	RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsrampms3Shift = 6
	RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsrampms3Mask  = 0xc0
)

// GetDmaapbperibackuppmsconstrainsrampms3 backup's permission(store,load) in data region3 of SRAM
func (r *RegisterDmaapbperibackuppmsconstrain1Type) GetDmaapbperibackuppmsconstrainsrampms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsrampms3Mask) >> RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsrampms3Shift)
}

// SetDmaapbperibackuppmsconstrainsrampms3 backup's permission(store,load) in data region3 of SRAM
func (r *RegisterDmaapbperibackuppmsconstrain1Type) SetDmaapbperibackuppmsconstrainsrampms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsrampms3Mask)|(uint32(value)<<RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsrampms3Shift))
}

const (
	RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramcachedataarraypms0Shift = 8
	RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramcachedataarraypms0Mask  = 0x300
)

// GetDmaapbperibackuppmsconstrainsramcachedataarraypms0 backup's permission(store,load) in dcache data sram block0
func (r *RegisterDmaapbperibackuppmsconstrain1Type) GetDmaapbperibackuppmsconstrainsramcachedataarraypms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramcachedataarraypms0Mask) >> RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramcachedataarraypms0Shift)
}

// SetDmaapbperibackuppmsconstrainsramcachedataarraypms0 backup's permission(store,load) in dcache data sram block0
func (r *RegisterDmaapbperibackuppmsconstrain1Type) SetDmaapbperibackuppmsconstrainsramcachedataarraypms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramcachedataarraypms0Mask)|(uint32(value)<<RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramcachedataarraypms0Shift))
}

const (
	RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramcachedataarraypms1Shift = 10
	RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramcachedataarraypms1Mask  = 0xc00
)

// GetDmaapbperibackuppmsconstrainsramcachedataarraypms1 backup's permission(store,load) in dcache data sram block1
func (r *RegisterDmaapbperibackuppmsconstrain1Type) GetDmaapbperibackuppmsconstrainsramcachedataarraypms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramcachedataarraypms1Mask) >> RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramcachedataarraypms1Shift)
}

// SetDmaapbperibackuppmsconstrainsramcachedataarraypms1 backup's permission(store,load) in dcache data sram block1
func (r *RegisterDmaapbperibackuppmsconstrain1Type) SetDmaapbperibackuppmsconstrainsramcachedataarraypms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramcachedataarraypms1Mask)|(uint32(value)<<RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramcachedataarraypms1Shift))
}

// RegisterDmaapbperiaespmsconstrain0Type aes dma permission configuration register 0.
type RegisterDmaapbperiaespmsconstrain0Type uint32

func (r *RegisterDmaapbperiaespmsconstrain0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperiaespmsconstrain0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperiaespmsconstrain0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperiaespmsconstrain0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperiaespmsconstrain0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperiaespmsconstrain0FieldDmaapbperiaespmsconstrainlockShift = 0
	RegisterDmaapbperiaespmsconstrain0FieldDmaapbperiaespmsconstrainlockMask  = 0x1
)

// GetDmaapbperiaespmsconstrainlock Set 1 to lock aes dma permission Configuration Register.
func (r *RegisterDmaapbperiaespmsconstrain0Type) GetDmaapbperiaespmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiaespmsconstrain0FieldDmaapbperiaespmsconstrainlockMask) != 0
}

// SetDmaapbperiaespmsconstrainlock Set 1 to lock aes dma permission Configuration Register.
func (r *RegisterDmaapbperiaespmsconstrain0Type) SetDmaapbperiaespmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbperiaespmsconstrain0FieldDmaapbperiaespmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiaespmsconstrain0FieldDmaapbperiaespmsconstrainlockMask)
	}
}

// RegisterDmaapbperiaespmsconstrain1Type aes dma permission configuration register 1.
type RegisterDmaapbperiaespmsconstrain1Type uint32

func (r *RegisterDmaapbperiaespmsconstrain1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperiaespmsconstrain1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperiaespmsconstrain1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperiaespmsconstrain1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperiaespmsconstrain1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsrampms0Shift = 0
	RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsrampms0Mask  = 0x3
)

// GetDmaapbperiaespmsconstrainsrampms0 aes's permission(store,load) in data region0 of SRAM
func (r *RegisterDmaapbperiaespmsconstrain1Type) GetDmaapbperiaespmsconstrainsrampms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsrampms0Mask) >> RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsrampms0Shift)
}

// SetDmaapbperiaespmsconstrainsrampms0 aes's permission(store,load) in data region0 of SRAM
func (r *RegisterDmaapbperiaespmsconstrain1Type) SetDmaapbperiaespmsconstrainsrampms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsrampms0Mask)|(uint32(value)<<RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsrampms0Shift))
}

const (
	RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsrampms1Shift = 2
	RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsrampms1Mask  = 0xc
)

// GetDmaapbperiaespmsconstrainsrampms1 aes's permission(store,load) in data region1 of SRAM
func (r *RegisterDmaapbperiaespmsconstrain1Type) GetDmaapbperiaespmsconstrainsrampms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsrampms1Mask) >> RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsrampms1Shift)
}

// SetDmaapbperiaespmsconstrainsrampms1 aes's permission(store,load) in data region1 of SRAM
func (r *RegisterDmaapbperiaespmsconstrain1Type) SetDmaapbperiaespmsconstrainsrampms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsrampms1Mask)|(uint32(value)<<RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsrampms1Shift))
}

const (
	RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsrampms2Shift = 4
	RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsrampms2Mask  = 0x30
)

// GetDmaapbperiaespmsconstrainsrampms2 aes's permission(store,load) in data region2 of SRAM
func (r *RegisterDmaapbperiaespmsconstrain1Type) GetDmaapbperiaespmsconstrainsrampms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsrampms2Mask) >> RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsrampms2Shift)
}

// SetDmaapbperiaespmsconstrainsrampms2 aes's permission(store,load) in data region2 of SRAM
func (r *RegisterDmaapbperiaespmsconstrain1Type) SetDmaapbperiaespmsconstrainsrampms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsrampms2Mask)|(uint32(value)<<RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsrampms2Shift))
}

const (
	RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsrampms3Shift = 6
	RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsrampms3Mask  = 0xc0
)

// GetDmaapbperiaespmsconstrainsrampms3 aes's permission(store,load) in data region3 of SRAM
func (r *RegisterDmaapbperiaespmsconstrain1Type) GetDmaapbperiaespmsconstrainsrampms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsrampms3Mask) >> RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsrampms3Shift)
}

// SetDmaapbperiaespmsconstrainsrampms3 aes's permission(store,load) in data region3 of SRAM
func (r *RegisterDmaapbperiaespmsconstrain1Type) SetDmaapbperiaespmsconstrainsrampms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsrampms3Mask)|(uint32(value)<<RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsrampms3Shift))
}

const (
	RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramcachedataarraypms0Shift = 8
	RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramcachedataarraypms0Mask  = 0x300
)

// GetDmaapbperiaespmsconstrainsramcachedataarraypms0 aes's permission(store,load) in dcache data sram block0
func (r *RegisterDmaapbperiaespmsconstrain1Type) GetDmaapbperiaespmsconstrainsramcachedataarraypms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramcachedataarraypms0Mask) >> RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramcachedataarraypms0Shift)
}

// SetDmaapbperiaespmsconstrainsramcachedataarraypms0 aes's permission(store,load) in dcache data sram block0
func (r *RegisterDmaapbperiaespmsconstrain1Type) SetDmaapbperiaespmsconstrainsramcachedataarraypms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramcachedataarraypms0Mask)|(uint32(value)<<RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramcachedataarraypms0Shift))
}

const (
	RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramcachedataarraypms1Shift = 10
	RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramcachedataarraypms1Mask  = 0xc00
)

// GetDmaapbperiaespmsconstrainsramcachedataarraypms1 aes's permission(store,load) in dcache data sram block1
func (r *RegisterDmaapbperiaespmsconstrain1Type) GetDmaapbperiaespmsconstrainsramcachedataarraypms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramcachedataarraypms1Mask) >> RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramcachedataarraypms1Shift)
}

// SetDmaapbperiaespmsconstrainsramcachedataarraypms1 aes's permission(store,load) in dcache data sram block1
func (r *RegisterDmaapbperiaespmsconstrain1Type) SetDmaapbperiaespmsconstrainsramcachedataarraypms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramcachedataarraypms1Mask)|(uint32(value)<<RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramcachedataarraypms1Shift))
}

// RegisterDmaapbperishapmsconstrain0Type sha dma permission configuration register 0.
type RegisterDmaapbperishapmsconstrain0Type uint32

func (r *RegisterDmaapbperishapmsconstrain0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperishapmsconstrain0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperishapmsconstrain0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperishapmsconstrain0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperishapmsconstrain0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperishapmsconstrain0FieldDmaapbperishapmsconstrainlockShift = 0
	RegisterDmaapbperishapmsconstrain0FieldDmaapbperishapmsconstrainlockMask  = 0x1
)

// GetDmaapbperishapmsconstrainlock Set 1 to lock sha dma permission Configuration Register.
func (r *RegisterDmaapbperishapmsconstrain0Type) GetDmaapbperishapmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperishapmsconstrain0FieldDmaapbperishapmsconstrainlockMask) != 0
}

// SetDmaapbperishapmsconstrainlock Set 1 to lock sha dma permission Configuration Register.
func (r *RegisterDmaapbperishapmsconstrain0Type) SetDmaapbperishapmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbperishapmsconstrain0FieldDmaapbperishapmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperishapmsconstrain0FieldDmaapbperishapmsconstrainlockMask)
	}
}

// RegisterDmaapbperishapmsconstrain1Type sha dma permission configuration register 1.
type RegisterDmaapbperishapmsconstrain1Type uint32

func (r *RegisterDmaapbperishapmsconstrain1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperishapmsconstrain1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperishapmsconstrain1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperishapmsconstrain1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperishapmsconstrain1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsrampms0Shift = 0
	RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsrampms0Mask  = 0x3
)

// GetDmaapbperishapmsconstrainsrampms0 sha's permission(store,load) in data region0 of SRAM
func (r *RegisterDmaapbperishapmsconstrain1Type) GetDmaapbperishapmsconstrainsrampms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsrampms0Mask) >> RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsrampms0Shift)
}

// SetDmaapbperishapmsconstrainsrampms0 sha's permission(store,load) in data region0 of SRAM
func (r *RegisterDmaapbperishapmsconstrain1Type) SetDmaapbperishapmsconstrainsrampms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsrampms0Mask)|(uint32(value)<<RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsrampms0Shift))
}

const (
	RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsrampms1Shift = 2
	RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsrampms1Mask  = 0xc
)

// GetDmaapbperishapmsconstrainsrampms1 sha's permission(store,load) in data region1 of SRAM
func (r *RegisterDmaapbperishapmsconstrain1Type) GetDmaapbperishapmsconstrainsrampms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsrampms1Mask) >> RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsrampms1Shift)
}

// SetDmaapbperishapmsconstrainsrampms1 sha's permission(store,load) in data region1 of SRAM
func (r *RegisterDmaapbperishapmsconstrain1Type) SetDmaapbperishapmsconstrainsrampms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsrampms1Mask)|(uint32(value)<<RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsrampms1Shift))
}

const (
	RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsrampms2Shift = 4
	RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsrampms2Mask  = 0x30
)

// GetDmaapbperishapmsconstrainsrampms2 sha's permission(store,load) in data region2 of SRAM
func (r *RegisterDmaapbperishapmsconstrain1Type) GetDmaapbperishapmsconstrainsrampms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsrampms2Mask) >> RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsrampms2Shift)
}

// SetDmaapbperishapmsconstrainsrampms2 sha's permission(store,load) in data region2 of SRAM
func (r *RegisterDmaapbperishapmsconstrain1Type) SetDmaapbperishapmsconstrainsrampms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsrampms2Mask)|(uint32(value)<<RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsrampms2Shift))
}

const (
	RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsrampms3Shift = 6
	RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsrampms3Mask  = 0xc0
)

// GetDmaapbperishapmsconstrainsrampms3 sha's permission(store,load) in data region3 of SRAM
func (r *RegisterDmaapbperishapmsconstrain1Type) GetDmaapbperishapmsconstrainsrampms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsrampms3Mask) >> RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsrampms3Shift)
}

// SetDmaapbperishapmsconstrainsrampms3 sha's permission(store,load) in data region3 of SRAM
func (r *RegisterDmaapbperishapmsconstrain1Type) SetDmaapbperishapmsconstrainsrampms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsrampms3Mask)|(uint32(value)<<RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsrampms3Shift))
}

const (
	RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramcachedataarraypms0Shift = 8
	RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramcachedataarraypms0Mask  = 0x300
)

// GetDmaapbperishapmsconstrainsramcachedataarraypms0 sha's permission(store,load) in dcache data sram block0
func (r *RegisterDmaapbperishapmsconstrain1Type) GetDmaapbperishapmsconstrainsramcachedataarraypms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramcachedataarraypms0Mask) >> RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramcachedataarraypms0Shift)
}

// SetDmaapbperishapmsconstrainsramcachedataarraypms0 sha's permission(store,load) in dcache data sram block0
func (r *RegisterDmaapbperishapmsconstrain1Type) SetDmaapbperishapmsconstrainsramcachedataarraypms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramcachedataarraypms0Mask)|(uint32(value)<<RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramcachedataarraypms0Shift))
}

const (
	RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramcachedataarraypms1Shift = 10
	RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramcachedataarraypms1Mask  = 0xc00
)

// GetDmaapbperishapmsconstrainsramcachedataarraypms1 sha's permission(store,load) in dcache data sram block1
func (r *RegisterDmaapbperishapmsconstrain1Type) GetDmaapbperishapmsconstrainsramcachedataarraypms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramcachedataarraypms1Mask) >> RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramcachedataarraypms1Shift)
}

// SetDmaapbperishapmsconstrainsramcachedataarraypms1 sha's permission(store,load) in dcache data sram block1
func (r *RegisterDmaapbperishapmsconstrain1Type) SetDmaapbperishapmsconstrainsramcachedataarraypms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramcachedataarraypms1Mask)|(uint32(value)<<RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramcachedataarraypms1Shift))
}

// RegisterDmaapbperiadcdacpmsconstrain0Type adc_dac dma permission configuration register 0.
type RegisterDmaapbperiadcdacpmsconstrain0Type uint32

func (r *RegisterDmaapbperiadcdacpmsconstrain0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperiadcdacpmsconstrain0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperiadcdacpmsconstrain0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperiadcdacpmsconstrain0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperiadcdacpmsconstrain0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperiadcdacpmsconstrain0FieldDmaapbperiadcdacpmsconstrainlockShift = 0
	RegisterDmaapbperiadcdacpmsconstrain0FieldDmaapbperiadcdacpmsconstrainlockMask  = 0x1
)

// GetDmaapbperiadcdacpmsconstrainlock Set 1 to lock adc_dac dma permission Configuration Register.
func (r *RegisterDmaapbperiadcdacpmsconstrain0Type) GetDmaapbperiadcdacpmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiadcdacpmsconstrain0FieldDmaapbperiadcdacpmsconstrainlockMask) != 0
}

// SetDmaapbperiadcdacpmsconstrainlock Set 1 to lock adc_dac dma permission Configuration Register.
func (r *RegisterDmaapbperiadcdacpmsconstrain0Type) SetDmaapbperiadcdacpmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbperiadcdacpmsconstrain0FieldDmaapbperiadcdacpmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiadcdacpmsconstrain0FieldDmaapbperiadcdacpmsconstrainlockMask)
	}
}

// RegisterDmaapbperiadcdacpmsconstrain1Type adc_dac dma permission configuration register 1.
type RegisterDmaapbperiadcdacpmsconstrain1Type uint32

func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsrampms0Shift = 0
	RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsrampms0Mask  = 0x3
)

// GetDmaapbperiadcdacpmsconstrainsrampms0 adc_dac's permission(store,load) in data region0 of SRAM
func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) GetDmaapbperiadcdacpmsconstrainsrampms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsrampms0Mask) >> RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsrampms0Shift)
}

// SetDmaapbperiadcdacpmsconstrainsrampms0 adc_dac's permission(store,load) in data region0 of SRAM
func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) SetDmaapbperiadcdacpmsconstrainsrampms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsrampms0Mask)|(uint32(value)<<RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsrampms0Shift))
}

const (
	RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsrampms1Shift = 2
	RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsrampms1Mask  = 0xc
)

// GetDmaapbperiadcdacpmsconstrainsrampms1 adc_dac's permission(store,load) in data region1 of SRAM
func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) GetDmaapbperiadcdacpmsconstrainsrampms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsrampms1Mask) >> RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsrampms1Shift)
}

// SetDmaapbperiadcdacpmsconstrainsrampms1 adc_dac's permission(store,load) in data region1 of SRAM
func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) SetDmaapbperiadcdacpmsconstrainsrampms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsrampms1Mask)|(uint32(value)<<RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsrampms1Shift))
}

const (
	RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsrampms2Shift = 4
	RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsrampms2Mask  = 0x30
)

// GetDmaapbperiadcdacpmsconstrainsrampms2 adc_dac's permission(store,load) in data region2 of SRAM
func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) GetDmaapbperiadcdacpmsconstrainsrampms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsrampms2Mask) >> RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsrampms2Shift)
}

// SetDmaapbperiadcdacpmsconstrainsrampms2 adc_dac's permission(store,load) in data region2 of SRAM
func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) SetDmaapbperiadcdacpmsconstrainsrampms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsrampms2Mask)|(uint32(value)<<RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsrampms2Shift))
}

const (
	RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsrampms3Shift = 6
	RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsrampms3Mask  = 0xc0
)

// GetDmaapbperiadcdacpmsconstrainsrampms3 adc_dac's permission(store,load) in data region3 of SRAM
func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) GetDmaapbperiadcdacpmsconstrainsrampms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsrampms3Mask) >> RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsrampms3Shift)
}

// SetDmaapbperiadcdacpmsconstrainsrampms3 adc_dac's permission(store,load) in data region3 of SRAM
func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) SetDmaapbperiadcdacpmsconstrainsrampms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsrampms3Mask)|(uint32(value)<<RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsrampms3Shift))
}

const (
	RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramcachedataarraypms0Shift = 8
	RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramcachedataarraypms0Mask  = 0x300
)

// GetDmaapbperiadcdacpmsconstrainsramcachedataarraypms0 adc_dac's permission(store,load) in dcache data sram block0
func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) GetDmaapbperiadcdacpmsconstrainsramcachedataarraypms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramcachedataarraypms0Mask) >> RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramcachedataarraypms0Shift)
}

// SetDmaapbperiadcdacpmsconstrainsramcachedataarraypms0 adc_dac's permission(store,load) in dcache data sram block0
func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) SetDmaapbperiadcdacpmsconstrainsramcachedataarraypms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramcachedataarraypms0Mask)|(uint32(value)<<RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramcachedataarraypms0Shift))
}

const (
	RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramcachedataarraypms1Shift = 10
	RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramcachedataarraypms1Mask  = 0xc00
)

// GetDmaapbperiadcdacpmsconstrainsramcachedataarraypms1 adc_dac's permission(store,load) in dcache data sram block1
func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) GetDmaapbperiadcdacpmsconstrainsramcachedataarraypms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramcachedataarraypms1Mask) >> RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramcachedataarraypms1Shift)
}

// SetDmaapbperiadcdacpmsconstrainsramcachedataarraypms1 adc_dac's permission(store,load) in dcache data sram block1
func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) SetDmaapbperiadcdacpmsconstrainsramcachedataarraypms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramcachedataarraypms1Mask)|(uint32(value)<<RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramcachedataarraypms1Shift))
}

// RegisterDmaapbperirmtpmsconstrain0Type rmt dma permission configuration register 0.
type RegisterDmaapbperirmtpmsconstrain0Type uint32

func (r *RegisterDmaapbperirmtpmsconstrain0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperirmtpmsconstrain0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperirmtpmsconstrain0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperirmtpmsconstrain0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperirmtpmsconstrain0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperirmtpmsconstrain0FieldDmaapbperirmtpmsconstrainlockShift = 0
	RegisterDmaapbperirmtpmsconstrain0FieldDmaapbperirmtpmsconstrainlockMask  = 0x1
)

// GetDmaapbperirmtpmsconstrainlock Set 1 to lock rmt dma permission Configuration Register.
func (r *RegisterDmaapbperirmtpmsconstrain0Type) GetDmaapbperirmtpmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperirmtpmsconstrain0FieldDmaapbperirmtpmsconstrainlockMask) != 0
}

// SetDmaapbperirmtpmsconstrainlock Set 1 to lock rmt dma permission Configuration Register.
func (r *RegisterDmaapbperirmtpmsconstrain0Type) SetDmaapbperirmtpmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbperirmtpmsconstrain0FieldDmaapbperirmtpmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperirmtpmsconstrain0FieldDmaapbperirmtpmsconstrainlockMask)
	}
}

// RegisterDmaapbperirmtpmsconstrain1Type rmt dma permission configuration register 1.
type RegisterDmaapbperirmtpmsconstrain1Type uint32

func (r *RegisterDmaapbperirmtpmsconstrain1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperirmtpmsconstrain1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperirmtpmsconstrain1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperirmtpmsconstrain1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperirmtpmsconstrain1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsrampms0Shift = 0
	RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsrampms0Mask  = 0x3
)

// GetDmaapbperirmtpmsconstrainsrampms0 rmt's permission(store,load) in data region0 of SRAM
func (r *RegisterDmaapbperirmtpmsconstrain1Type) GetDmaapbperirmtpmsconstrainsrampms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsrampms0Mask) >> RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsrampms0Shift)
}

// SetDmaapbperirmtpmsconstrainsrampms0 rmt's permission(store,load) in data region0 of SRAM
func (r *RegisterDmaapbperirmtpmsconstrain1Type) SetDmaapbperirmtpmsconstrainsrampms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsrampms0Mask)|(uint32(value)<<RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsrampms0Shift))
}

const (
	RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsrampms1Shift = 2
	RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsrampms1Mask  = 0xc
)

// GetDmaapbperirmtpmsconstrainsrampms1 rmt's permission(store,load) in data region1 of SRAM
func (r *RegisterDmaapbperirmtpmsconstrain1Type) GetDmaapbperirmtpmsconstrainsrampms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsrampms1Mask) >> RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsrampms1Shift)
}

// SetDmaapbperirmtpmsconstrainsrampms1 rmt's permission(store,load) in data region1 of SRAM
func (r *RegisterDmaapbperirmtpmsconstrain1Type) SetDmaapbperirmtpmsconstrainsrampms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsrampms1Mask)|(uint32(value)<<RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsrampms1Shift))
}

const (
	RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsrampms2Shift = 4
	RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsrampms2Mask  = 0x30
)

// GetDmaapbperirmtpmsconstrainsrampms2 rmt's permission(store,load) in data region2 of SRAM
func (r *RegisterDmaapbperirmtpmsconstrain1Type) GetDmaapbperirmtpmsconstrainsrampms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsrampms2Mask) >> RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsrampms2Shift)
}

// SetDmaapbperirmtpmsconstrainsrampms2 rmt's permission(store,load) in data region2 of SRAM
func (r *RegisterDmaapbperirmtpmsconstrain1Type) SetDmaapbperirmtpmsconstrainsrampms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsrampms2Mask)|(uint32(value)<<RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsrampms2Shift))
}

const (
	RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsrampms3Shift = 6
	RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsrampms3Mask  = 0xc0
)

// GetDmaapbperirmtpmsconstrainsrampms3 rmt's permission(store,load) in data region3 of SRAM
func (r *RegisterDmaapbperirmtpmsconstrain1Type) GetDmaapbperirmtpmsconstrainsrampms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsrampms3Mask) >> RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsrampms3Shift)
}

// SetDmaapbperirmtpmsconstrainsrampms3 rmt's permission(store,load) in data region3 of SRAM
func (r *RegisterDmaapbperirmtpmsconstrain1Type) SetDmaapbperirmtpmsconstrainsrampms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsrampms3Mask)|(uint32(value)<<RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsrampms3Shift))
}

const (
	RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsramcachedataarraypms0Shift = 8
	RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsramcachedataarraypms0Mask  = 0x300
)

// GetDmaapbperirmtpmsconstrainsramcachedataarraypms0 rmt's permission(store,load) in dcache data sram block0
func (r *RegisterDmaapbperirmtpmsconstrain1Type) GetDmaapbperirmtpmsconstrainsramcachedataarraypms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsramcachedataarraypms0Mask) >> RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsramcachedataarraypms0Shift)
}

// SetDmaapbperirmtpmsconstrainsramcachedataarraypms0 rmt's permission(store,load) in dcache data sram block0
func (r *RegisterDmaapbperirmtpmsconstrain1Type) SetDmaapbperirmtpmsconstrainsramcachedataarraypms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsramcachedataarraypms0Mask)|(uint32(value)<<RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsramcachedataarraypms0Shift))
}

const (
	RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsramcachedataarraypms1Shift = 10
	RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsramcachedataarraypms1Mask  = 0xc00
)

// GetDmaapbperirmtpmsconstrainsramcachedataarraypms1 rmt's permission(store,load) in dcache data sram block1
func (r *RegisterDmaapbperirmtpmsconstrain1Type) GetDmaapbperirmtpmsconstrainsramcachedataarraypms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsramcachedataarraypms1Mask) >> RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsramcachedataarraypms1Shift)
}

// SetDmaapbperirmtpmsconstrainsramcachedataarraypms1 rmt's permission(store,load) in dcache data sram block1
func (r *RegisterDmaapbperirmtpmsconstrain1Type) SetDmaapbperirmtpmsconstrainsramcachedataarraypms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsramcachedataarraypms1Mask)|(uint32(value)<<RegisterDmaapbperirmtpmsconstrain1FieldDmaapbperirmtpmsconstrainsramcachedataarraypms1Shift))
}

// RegisterDmaapbperilcdcampmsconstrain0Type lcd_cam dma permission configuration register 0.
type RegisterDmaapbperilcdcampmsconstrain0Type uint32

func (r *RegisterDmaapbperilcdcampmsconstrain0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperilcdcampmsconstrain0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperilcdcampmsconstrain0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperilcdcampmsconstrain0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperilcdcampmsconstrain0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperilcdcampmsconstrain0FieldDmaapbperilcdcampmsconstrainlockShift = 0
	RegisterDmaapbperilcdcampmsconstrain0FieldDmaapbperilcdcampmsconstrainlockMask  = 0x1
)

// GetDmaapbperilcdcampmsconstrainlock Set 1 to lock lcd_cam dma permission Configuration Register.
func (r *RegisterDmaapbperilcdcampmsconstrain0Type) GetDmaapbperilcdcampmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperilcdcampmsconstrain0FieldDmaapbperilcdcampmsconstrainlockMask) != 0
}

// SetDmaapbperilcdcampmsconstrainlock Set 1 to lock lcd_cam dma permission Configuration Register.
func (r *RegisterDmaapbperilcdcampmsconstrain0Type) SetDmaapbperilcdcampmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbperilcdcampmsconstrain0FieldDmaapbperilcdcampmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperilcdcampmsconstrain0FieldDmaapbperilcdcampmsconstrainlockMask)
	}
}

// RegisterDmaapbperilcdcampmsconstrain1Type lcd_cam dma permission configuration register 1.
type RegisterDmaapbperilcdcampmsconstrain1Type uint32

func (r *RegisterDmaapbperilcdcampmsconstrain1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperilcdcampmsconstrain1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperilcdcampmsconstrain1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperilcdcampmsconstrain1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperilcdcampmsconstrain1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsrampms0Shift = 0
	RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsrampms0Mask  = 0x3
)

// GetDmaapbperilcdcampmsconstrainsrampms0 lcd_cam's permission(store,load) in data region0 of SRAM
func (r *RegisterDmaapbperilcdcampmsconstrain1Type) GetDmaapbperilcdcampmsconstrainsrampms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsrampms0Mask) >> RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsrampms0Shift)
}

// SetDmaapbperilcdcampmsconstrainsrampms0 lcd_cam's permission(store,load) in data region0 of SRAM
func (r *RegisterDmaapbperilcdcampmsconstrain1Type) SetDmaapbperilcdcampmsconstrainsrampms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsrampms0Mask)|(uint32(value)<<RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsrampms0Shift))
}

const (
	RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsrampms1Shift = 2
	RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsrampms1Mask  = 0xc
)

// GetDmaapbperilcdcampmsconstrainsrampms1 lcd_cam's permission(store,load) in data region1 of SRAM
func (r *RegisterDmaapbperilcdcampmsconstrain1Type) GetDmaapbperilcdcampmsconstrainsrampms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsrampms1Mask) >> RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsrampms1Shift)
}

// SetDmaapbperilcdcampmsconstrainsrampms1 lcd_cam's permission(store,load) in data region1 of SRAM
func (r *RegisterDmaapbperilcdcampmsconstrain1Type) SetDmaapbperilcdcampmsconstrainsrampms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsrampms1Mask)|(uint32(value)<<RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsrampms1Shift))
}

const (
	RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsrampms2Shift = 4
	RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsrampms2Mask  = 0x30
)

// GetDmaapbperilcdcampmsconstrainsrampms2 lcd_cam's permission(store,load) in data region2 of SRAM
func (r *RegisterDmaapbperilcdcampmsconstrain1Type) GetDmaapbperilcdcampmsconstrainsrampms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsrampms2Mask) >> RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsrampms2Shift)
}

// SetDmaapbperilcdcampmsconstrainsrampms2 lcd_cam's permission(store,load) in data region2 of SRAM
func (r *RegisterDmaapbperilcdcampmsconstrain1Type) SetDmaapbperilcdcampmsconstrainsrampms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsrampms2Mask)|(uint32(value)<<RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsrampms2Shift))
}

const (
	RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsrampms3Shift = 6
	RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsrampms3Mask  = 0xc0
)

// GetDmaapbperilcdcampmsconstrainsrampms3 lcd_cam's permission(store,load) in data region3 of SRAM
func (r *RegisterDmaapbperilcdcampmsconstrain1Type) GetDmaapbperilcdcampmsconstrainsrampms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsrampms3Mask) >> RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsrampms3Shift)
}

// SetDmaapbperilcdcampmsconstrainsrampms3 lcd_cam's permission(store,load) in data region3 of SRAM
func (r *RegisterDmaapbperilcdcampmsconstrain1Type) SetDmaapbperilcdcampmsconstrainsrampms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsrampms3Mask)|(uint32(value)<<RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsrampms3Shift))
}

const (
	RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsramcachedataarraypms0Shift = 8
	RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsramcachedataarraypms0Mask  = 0x300
)

// GetDmaapbperilcdcampmsconstrainsramcachedataarraypms0 lcd_cam's permission(store,load) in dcache data sram block0
func (r *RegisterDmaapbperilcdcampmsconstrain1Type) GetDmaapbperilcdcampmsconstrainsramcachedataarraypms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsramcachedataarraypms0Mask) >> RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsramcachedataarraypms0Shift)
}

// SetDmaapbperilcdcampmsconstrainsramcachedataarraypms0 lcd_cam's permission(store,load) in dcache data sram block0
func (r *RegisterDmaapbperilcdcampmsconstrain1Type) SetDmaapbperilcdcampmsconstrainsramcachedataarraypms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsramcachedataarraypms0Mask)|(uint32(value)<<RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsramcachedataarraypms0Shift))
}

const (
	RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsramcachedataarraypms1Shift = 10
	RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsramcachedataarraypms1Mask  = 0xc00
)

// GetDmaapbperilcdcampmsconstrainsramcachedataarraypms1 lcd_cam's permission(store,load) in dcache data sram block1
func (r *RegisterDmaapbperilcdcampmsconstrain1Type) GetDmaapbperilcdcampmsconstrainsramcachedataarraypms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsramcachedataarraypms1Mask) >> RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsramcachedataarraypms1Shift)
}

// SetDmaapbperilcdcampmsconstrainsramcachedataarraypms1 lcd_cam's permission(store,load) in dcache data sram block1
func (r *RegisterDmaapbperilcdcampmsconstrain1Type) SetDmaapbperilcdcampmsconstrainsramcachedataarraypms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsramcachedataarraypms1Mask)|(uint32(value)<<RegisterDmaapbperilcdcampmsconstrain1FieldDmaapbperilcdcampmsconstrainsramcachedataarraypms1Shift))
}

// RegisterDmaapbperiusbpmsconstrain0Type usb dma permission configuration register 0.
type RegisterDmaapbperiusbpmsconstrain0Type uint32

func (r *RegisterDmaapbperiusbpmsconstrain0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperiusbpmsconstrain0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperiusbpmsconstrain0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperiusbpmsconstrain0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperiusbpmsconstrain0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperiusbpmsconstrain0FieldDmaapbperiusbpmsconstrainlockShift = 0
	RegisterDmaapbperiusbpmsconstrain0FieldDmaapbperiusbpmsconstrainlockMask  = 0x1
)

// GetDmaapbperiusbpmsconstrainlock Set 1 to lock usb dma permission Configuration Register.
func (r *RegisterDmaapbperiusbpmsconstrain0Type) GetDmaapbperiusbpmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiusbpmsconstrain0FieldDmaapbperiusbpmsconstrainlockMask) != 0
}

// SetDmaapbperiusbpmsconstrainlock Set 1 to lock usb dma permission Configuration Register.
func (r *RegisterDmaapbperiusbpmsconstrain0Type) SetDmaapbperiusbpmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbperiusbpmsconstrain0FieldDmaapbperiusbpmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiusbpmsconstrain0FieldDmaapbperiusbpmsconstrainlockMask)
	}
}

// RegisterDmaapbperiusbpmsconstrain1Type usb dma permission configuration register 1.
type RegisterDmaapbperiusbpmsconstrain1Type uint32

func (r *RegisterDmaapbperiusbpmsconstrain1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperiusbpmsconstrain1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperiusbpmsconstrain1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperiusbpmsconstrain1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperiusbpmsconstrain1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsrampms0Shift = 0
	RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsrampms0Mask  = 0x3
)

// GetDmaapbperiusbpmsconstrainsrampms0 usb's permission(store,load) in data region0 of SRAM
func (r *RegisterDmaapbperiusbpmsconstrain1Type) GetDmaapbperiusbpmsconstrainsrampms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsrampms0Mask) >> RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsrampms0Shift)
}

// SetDmaapbperiusbpmsconstrainsrampms0 usb's permission(store,load) in data region0 of SRAM
func (r *RegisterDmaapbperiusbpmsconstrain1Type) SetDmaapbperiusbpmsconstrainsrampms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsrampms0Mask)|(uint32(value)<<RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsrampms0Shift))
}

const (
	RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsrampms1Shift = 2
	RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsrampms1Mask  = 0xc
)

// GetDmaapbperiusbpmsconstrainsrampms1 usb's permission(store,load) in data region1 of SRAM
func (r *RegisterDmaapbperiusbpmsconstrain1Type) GetDmaapbperiusbpmsconstrainsrampms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsrampms1Mask) >> RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsrampms1Shift)
}

// SetDmaapbperiusbpmsconstrainsrampms1 usb's permission(store,load) in data region1 of SRAM
func (r *RegisterDmaapbperiusbpmsconstrain1Type) SetDmaapbperiusbpmsconstrainsrampms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsrampms1Mask)|(uint32(value)<<RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsrampms1Shift))
}

const (
	RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsrampms2Shift = 4
	RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsrampms2Mask  = 0x30
)

// GetDmaapbperiusbpmsconstrainsrampms2 usb's permission(store,load) in data region2 of SRAM
func (r *RegisterDmaapbperiusbpmsconstrain1Type) GetDmaapbperiusbpmsconstrainsrampms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsrampms2Mask) >> RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsrampms2Shift)
}

// SetDmaapbperiusbpmsconstrainsrampms2 usb's permission(store,load) in data region2 of SRAM
func (r *RegisterDmaapbperiusbpmsconstrain1Type) SetDmaapbperiusbpmsconstrainsrampms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsrampms2Mask)|(uint32(value)<<RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsrampms2Shift))
}

const (
	RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsrampms3Shift = 6
	RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsrampms3Mask  = 0xc0
)

// GetDmaapbperiusbpmsconstrainsrampms3 usb's permission(store,load) in data region3 of SRAM
func (r *RegisterDmaapbperiusbpmsconstrain1Type) GetDmaapbperiusbpmsconstrainsrampms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsrampms3Mask) >> RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsrampms3Shift)
}

// SetDmaapbperiusbpmsconstrainsrampms3 usb's permission(store,load) in data region3 of SRAM
func (r *RegisterDmaapbperiusbpmsconstrain1Type) SetDmaapbperiusbpmsconstrainsrampms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsrampms3Mask)|(uint32(value)<<RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsrampms3Shift))
}

const (
	RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsramcachedataarraypms0Shift = 8
	RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsramcachedataarraypms0Mask  = 0x300
)

// GetDmaapbperiusbpmsconstrainsramcachedataarraypms0 usb's permission(store,load) in dcache data sram block0
func (r *RegisterDmaapbperiusbpmsconstrain1Type) GetDmaapbperiusbpmsconstrainsramcachedataarraypms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsramcachedataarraypms0Mask) >> RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsramcachedataarraypms0Shift)
}

// SetDmaapbperiusbpmsconstrainsramcachedataarraypms0 usb's permission(store,load) in dcache data sram block0
func (r *RegisterDmaapbperiusbpmsconstrain1Type) SetDmaapbperiusbpmsconstrainsramcachedataarraypms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsramcachedataarraypms0Mask)|(uint32(value)<<RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsramcachedataarraypms0Shift))
}

const (
	RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsramcachedataarraypms1Shift = 10
	RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsramcachedataarraypms1Mask  = 0xc00
)

// GetDmaapbperiusbpmsconstrainsramcachedataarraypms1 usb's permission(store,load) in dcache data sram block1
func (r *RegisterDmaapbperiusbpmsconstrain1Type) GetDmaapbperiusbpmsconstrainsramcachedataarraypms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsramcachedataarraypms1Mask) >> RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsramcachedataarraypms1Shift)
}

// SetDmaapbperiusbpmsconstrainsramcachedataarraypms1 usb's permission(store,load) in dcache data sram block1
func (r *RegisterDmaapbperiusbpmsconstrain1Type) SetDmaapbperiusbpmsconstrainsramcachedataarraypms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsramcachedataarraypms1Mask)|(uint32(value)<<RegisterDmaapbperiusbpmsconstrain1FieldDmaapbperiusbpmsconstrainsramcachedataarraypms1Shift))
}

// RegisterDmaapbperilcpmsconstrain0Type lc dma permission configuration register 0.
type RegisterDmaapbperilcpmsconstrain0Type uint32

func (r *RegisterDmaapbperilcpmsconstrain0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperilcpmsconstrain0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperilcpmsconstrain0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperilcpmsconstrain0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperilcpmsconstrain0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperilcpmsconstrain0FieldDmaapbperilcpmsconstrainlockShift = 0
	RegisterDmaapbperilcpmsconstrain0FieldDmaapbperilcpmsconstrainlockMask  = 0x1
)

// GetDmaapbperilcpmsconstrainlock Set 1 to lock lc dma permission Configuration Register.
func (r *RegisterDmaapbperilcpmsconstrain0Type) GetDmaapbperilcpmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperilcpmsconstrain0FieldDmaapbperilcpmsconstrainlockMask) != 0
}

// SetDmaapbperilcpmsconstrainlock Set 1 to lock lc dma permission Configuration Register.
func (r *RegisterDmaapbperilcpmsconstrain0Type) SetDmaapbperilcpmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbperilcpmsconstrain0FieldDmaapbperilcpmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperilcpmsconstrain0FieldDmaapbperilcpmsconstrainlockMask)
	}
}

// RegisterDmaapbperilcpmsconstrain1Type lc dma permission configuration register 1.
type RegisterDmaapbperilcpmsconstrain1Type uint32

func (r *RegisterDmaapbperilcpmsconstrain1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperilcpmsconstrain1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperilcpmsconstrain1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperilcpmsconstrain1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperilcpmsconstrain1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsrampms0Shift = 0
	RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsrampms0Mask  = 0x3
)

// GetDmaapbperilcpmsconstrainsrampms0 lc's permission(store,load) in data region0 of SRAM
func (r *RegisterDmaapbperilcpmsconstrain1Type) GetDmaapbperilcpmsconstrainsrampms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsrampms0Mask) >> RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsrampms0Shift)
}

// SetDmaapbperilcpmsconstrainsrampms0 lc's permission(store,load) in data region0 of SRAM
func (r *RegisterDmaapbperilcpmsconstrain1Type) SetDmaapbperilcpmsconstrainsrampms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsrampms0Mask)|(uint32(value)<<RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsrampms0Shift))
}

const (
	RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsrampms1Shift = 2
	RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsrampms1Mask  = 0xc
)

// GetDmaapbperilcpmsconstrainsrampms1 lc's permission(store,load) in data region1 of SRAM
func (r *RegisterDmaapbperilcpmsconstrain1Type) GetDmaapbperilcpmsconstrainsrampms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsrampms1Mask) >> RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsrampms1Shift)
}

// SetDmaapbperilcpmsconstrainsrampms1 lc's permission(store,load) in data region1 of SRAM
func (r *RegisterDmaapbperilcpmsconstrain1Type) SetDmaapbperilcpmsconstrainsrampms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsrampms1Mask)|(uint32(value)<<RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsrampms1Shift))
}

const (
	RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsrampms2Shift = 4
	RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsrampms2Mask  = 0x30
)

// GetDmaapbperilcpmsconstrainsrampms2 lc's permission(store,load) in data region2 of SRAM
func (r *RegisterDmaapbperilcpmsconstrain1Type) GetDmaapbperilcpmsconstrainsrampms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsrampms2Mask) >> RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsrampms2Shift)
}

// SetDmaapbperilcpmsconstrainsrampms2 lc's permission(store,load) in data region2 of SRAM
func (r *RegisterDmaapbperilcpmsconstrain1Type) SetDmaapbperilcpmsconstrainsrampms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsrampms2Mask)|(uint32(value)<<RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsrampms2Shift))
}

const (
	RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsrampms3Shift = 6
	RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsrampms3Mask  = 0xc0
)

// GetDmaapbperilcpmsconstrainsrampms3 lc's permission(store,load) in data region3 of SRAM
func (r *RegisterDmaapbperilcpmsconstrain1Type) GetDmaapbperilcpmsconstrainsrampms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsrampms3Mask) >> RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsrampms3Shift)
}

// SetDmaapbperilcpmsconstrainsrampms3 lc's permission(store,load) in data region3 of SRAM
func (r *RegisterDmaapbperilcpmsconstrain1Type) SetDmaapbperilcpmsconstrainsrampms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsrampms3Mask)|(uint32(value)<<RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsrampms3Shift))
}

const (
	RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramcachedataarraypms0Shift = 8
	RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramcachedataarraypms0Mask  = 0x300
)

// GetDmaapbperilcpmsconstrainsramcachedataarraypms0 lc's permission(store,load) in dcache data sram block0
func (r *RegisterDmaapbperilcpmsconstrain1Type) GetDmaapbperilcpmsconstrainsramcachedataarraypms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramcachedataarraypms0Mask) >> RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramcachedataarraypms0Shift)
}

// SetDmaapbperilcpmsconstrainsramcachedataarraypms0 lc's permission(store,load) in dcache data sram block0
func (r *RegisterDmaapbperilcpmsconstrain1Type) SetDmaapbperilcpmsconstrainsramcachedataarraypms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramcachedataarraypms0Mask)|(uint32(value)<<RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramcachedataarraypms0Shift))
}

const (
	RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramcachedataarraypms1Shift = 10
	RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramcachedataarraypms1Mask  = 0xc00
)

// GetDmaapbperilcpmsconstrainsramcachedataarraypms1 lc's permission(store,load) in dcache data sram block1
func (r *RegisterDmaapbperilcpmsconstrain1Type) GetDmaapbperilcpmsconstrainsramcachedataarraypms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramcachedataarraypms1Mask) >> RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramcachedataarraypms1Shift)
}

// SetDmaapbperilcpmsconstrainsramcachedataarraypms1 lc's permission(store,load) in dcache data sram block1
func (r *RegisterDmaapbperilcpmsconstrain1Type) SetDmaapbperilcpmsconstrainsramcachedataarraypms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramcachedataarraypms1Mask)|(uint32(value)<<RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramcachedataarraypms1Shift))
}

// RegisterDmaapbperisdiopmsconstrain0Type sdio dma permission configuration register 0.
type RegisterDmaapbperisdiopmsconstrain0Type uint32

func (r *RegisterDmaapbperisdiopmsconstrain0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperisdiopmsconstrain0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperisdiopmsconstrain0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperisdiopmsconstrain0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperisdiopmsconstrain0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperisdiopmsconstrain0FieldDmaapbperisdiopmsconstrainlockShift = 0
	RegisterDmaapbperisdiopmsconstrain0FieldDmaapbperisdiopmsconstrainlockMask  = 0x1
)

// GetDmaapbperisdiopmsconstrainlock Set 1 to lock sdio dma permission Configuration Register.
func (r *RegisterDmaapbperisdiopmsconstrain0Type) GetDmaapbperisdiopmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperisdiopmsconstrain0FieldDmaapbperisdiopmsconstrainlockMask) != 0
}

// SetDmaapbperisdiopmsconstrainlock Set 1 to lock sdio dma permission Configuration Register.
func (r *RegisterDmaapbperisdiopmsconstrain0Type) SetDmaapbperisdiopmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbperisdiopmsconstrain0FieldDmaapbperisdiopmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperisdiopmsconstrain0FieldDmaapbperisdiopmsconstrainlockMask)
	}
}

// RegisterDmaapbperisdiopmsconstrain1Type sdio dma permission configuration register 1.
type RegisterDmaapbperisdiopmsconstrain1Type uint32

func (r *RegisterDmaapbperisdiopmsconstrain1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperisdiopmsconstrain1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperisdiopmsconstrain1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperisdiopmsconstrain1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperisdiopmsconstrain1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsrampms0Shift = 0
	RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsrampms0Mask  = 0x3
)

// GetDmaapbperisdiopmsconstrainsrampms0 sdio's permission(store,load) in data region0 of SRAM
func (r *RegisterDmaapbperisdiopmsconstrain1Type) GetDmaapbperisdiopmsconstrainsrampms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsrampms0Mask) >> RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsrampms0Shift)
}

// SetDmaapbperisdiopmsconstrainsrampms0 sdio's permission(store,load) in data region0 of SRAM
func (r *RegisterDmaapbperisdiopmsconstrain1Type) SetDmaapbperisdiopmsconstrainsrampms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsrampms0Mask)|(uint32(value)<<RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsrampms0Shift))
}

const (
	RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsrampms1Shift = 2
	RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsrampms1Mask  = 0xc
)

// GetDmaapbperisdiopmsconstrainsrampms1 sdio's permission(store,load) in data region1 of SRAM
func (r *RegisterDmaapbperisdiopmsconstrain1Type) GetDmaapbperisdiopmsconstrainsrampms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsrampms1Mask) >> RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsrampms1Shift)
}

// SetDmaapbperisdiopmsconstrainsrampms1 sdio's permission(store,load) in data region1 of SRAM
func (r *RegisterDmaapbperisdiopmsconstrain1Type) SetDmaapbperisdiopmsconstrainsrampms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsrampms1Mask)|(uint32(value)<<RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsrampms1Shift))
}

const (
	RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsrampms2Shift = 4
	RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsrampms2Mask  = 0x30
)

// GetDmaapbperisdiopmsconstrainsrampms2 sdio's permission(store,load) in data region2 of SRAM
func (r *RegisterDmaapbperisdiopmsconstrain1Type) GetDmaapbperisdiopmsconstrainsrampms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsrampms2Mask) >> RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsrampms2Shift)
}

// SetDmaapbperisdiopmsconstrainsrampms2 sdio's permission(store,load) in data region2 of SRAM
func (r *RegisterDmaapbperisdiopmsconstrain1Type) SetDmaapbperisdiopmsconstrainsrampms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsrampms2Mask)|(uint32(value)<<RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsrampms2Shift))
}

const (
	RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsrampms3Shift = 6
	RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsrampms3Mask  = 0xc0
)

// GetDmaapbperisdiopmsconstrainsrampms3 sdio's permission(store,load) in data region3 of SRAM
func (r *RegisterDmaapbperisdiopmsconstrain1Type) GetDmaapbperisdiopmsconstrainsrampms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsrampms3Mask) >> RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsrampms3Shift)
}

// SetDmaapbperisdiopmsconstrainsrampms3 sdio's permission(store,load) in data region3 of SRAM
func (r *RegisterDmaapbperisdiopmsconstrain1Type) SetDmaapbperisdiopmsconstrainsrampms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsrampms3Mask)|(uint32(value)<<RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsrampms3Shift))
}

const (
	RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsramcachedataarraypms0Shift = 8
	RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsramcachedataarraypms0Mask  = 0x300
)

// GetDmaapbperisdiopmsconstrainsramcachedataarraypms0 sdio's permission(store,load) in dcache data sram block0
func (r *RegisterDmaapbperisdiopmsconstrain1Type) GetDmaapbperisdiopmsconstrainsramcachedataarraypms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsramcachedataarraypms0Mask) >> RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsramcachedataarraypms0Shift)
}

// SetDmaapbperisdiopmsconstrainsramcachedataarraypms0 sdio's permission(store,load) in dcache data sram block0
func (r *RegisterDmaapbperisdiopmsconstrain1Type) SetDmaapbperisdiopmsconstrainsramcachedataarraypms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsramcachedataarraypms0Mask)|(uint32(value)<<RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsramcachedataarraypms0Shift))
}

const (
	RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsramcachedataarraypms1Shift = 10
	RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsramcachedataarraypms1Mask  = 0xc00
)

// GetDmaapbperisdiopmsconstrainsramcachedataarraypms1 sdio's permission(store,load) in dcache data sram block1
func (r *RegisterDmaapbperisdiopmsconstrain1Type) GetDmaapbperisdiopmsconstrainsramcachedataarraypms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsramcachedataarraypms1Mask) >> RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsramcachedataarraypms1Shift)
}

// SetDmaapbperisdiopmsconstrainsramcachedataarraypms1 sdio's permission(store,load) in dcache data sram block1
func (r *RegisterDmaapbperisdiopmsconstrain1Type) SetDmaapbperisdiopmsconstrainsramcachedataarraypms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsramcachedataarraypms1Mask)|(uint32(value)<<RegisterDmaapbperisdiopmsconstrain1FieldDmaapbperisdiopmsconstrainsramcachedataarraypms1Shift))
}

// RegisterDmaapbperipmsmonitor0Type dma permission monitor configuration register 0.
type RegisterDmaapbperipmsmonitor0Type uint32

func (r *RegisterDmaapbperipmsmonitor0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperipmsmonitor0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperipmsmonitor0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperipmsmonitor0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperipmsmonitor0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperipmsmonitor0FieldDmaapbperipmsmonitorlockShift = 0
	RegisterDmaapbperipmsmonitor0FieldDmaapbperipmsmonitorlockMask  = 0x1
)

// GetDmaapbperipmsmonitorlock Set 1 to lock dma permission monitor Configuration Register.
func (r *RegisterDmaapbperipmsmonitor0Type) GetDmaapbperipmsmonitorlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperipmsmonitor0FieldDmaapbperipmsmonitorlockMask) != 0
}

// SetDmaapbperipmsmonitorlock Set 1 to lock dma permission monitor Configuration Register.
func (r *RegisterDmaapbperipmsmonitor0Type) SetDmaapbperipmsmonitorlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbperipmsmonitor0FieldDmaapbperipmsmonitorlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperipmsmonitor0FieldDmaapbperipmsmonitorlockMask)
	}
}

// RegisterDmaapbperipmsmonitor1Type dma permission monitor configuration register 1.
type RegisterDmaapbperipmsmonitor1Type uint32

func (r *RegisterDmaapbperipmsmonitor1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperipmsmonitor1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperipmsmonitor1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperipmsmonitor1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperipmsmonitor1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperipmsmonitor1FieldDmaapbperipmsmonitorviolateclrShift = 0
	RegisterDmaapbperipmsmonitor1FieldDmaapbperipmsmonitorviolateclrMask  = 0x1
)

// GetDmaapbperipmsmonitorviolateclr Set 1 to clear dma_pms_monitor_violate interrupt
func (r *RegisterDmaapbperipmsmonitor1Type) GetDmaapbperipmsmonitorviolateclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperipmsmonitor1FieldDmaapbperipmsmonitorviolateclrMask) != 0
}

// SetDmaapbperipmsmonitorviolateclr Set 1 to clear dma_pms_monitor_violate interrupt
func (r *RegisterDmaapbperipmsmonitor1Type) SetDmaapbperipmsmonitorviolateclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbperipmsmonitor1FieldDmaapbperipmsmonitorviolateclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperipmsmonitor1FieldDmaapbperipmsmonitorviolateclrMask)
	}
}

const (
	RegisterDmaapbperipmsmonitor1FieldDmaapbperipmsmonitorviolateenShift = 1
	RegisterDmaapbperipmsmonitor1FieldDmaapbperipmsmonitorviolateenMask  = 0x2
)

// GetDmaapbperipmsmonitorviolateen Set 1 to enable dma pms monitor, if dma access violated permission, will trigger interrupt.
func (r *RegisterDmaapbperipmsmonitor1Type) GetDmaapbperipmsmonitorviolateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperipmsmonitor1FieldDmaapbperipmsmonitorviolateenMask) != 0
}

// SetDmaapbperipmsmonitorviolateen Set 1 to enable dma pms monitor, if dma access violated permission, will trigger interrupt.
func (r *RegisterDmaapbperipmsmonitor1Type) SetDmaapbperipmsmonitorviolateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbperipmsmonitor1FieldDmaapbperipmsmonitorviolateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperipmsmonitor1FieldDmaapbperipmsmonitorviolateenMask)
	}
}

// RegisterDmaapbperipmsmonitor2Type dma permission monitor configuration register 2.
type RegisterDmaapbperipmsmonitor2Type uint32

func (r *RegisterDmaapbperipmsmonitor2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperipmsmonitor2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperipmsmonitor2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperipmsmonitor2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperipmsmonitor2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperipmsmonitor2FieldDmaapbperipmsmonitorviolateintrShift = 0
	RegisterDmaapbperipmsmonitor2FieldDmaapbperipmsmonitorviolateintrMask  = 0x1
)

// GetDmaapbperipmsmonitorviolateintr recorded dma's interrupt status when dma access violated permission
func (r *RegisterDmaapbperipmsmonitor2Type) GetDmaapbperipmsmonitorviolateintr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperipmsmonitor2FieldDmaapbperipmsmonitorviolateintrMask) != 0
}

const (
	RegisterDmaapbperipmsmonitor2FieldDmaapbperipmsmonitorviolatestatusworldShift = 1
	RegisterDmaapbperipmsmonitor2FieldDmaapbperipmsmonitorviolatestatusworldMask  = 0x6
)

// GetDmaapbperipmsmonitorviolatestatusworld recorded dma's world status when dma access violated permission
func (r *RegisterDmaapbperipmsmonitor2Type) GetDmaapbperipmsmonitorviolatestatusworld() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperipmsmonitor2FieldDmaapbperipmsmonitorviolatestatusworldMask) >> RegisterDmaapbperipmsmonitor2FieldDmaapbperipmsmonitorviolatestatusworldShift)
}

const (
	RegisterDmaapbperipmsmonitor2FieldDmaapbperipmsmonitorviolatestatusaddrShift = 3
	RegisterDmaapbperipmsmonitor2FieldDmaapbperipmsmonitorviolatestatusaddrMask  = 0x1fffff8
)

// GetDmaapbperipmsmonitorviolatestatusaddr recorded dma's address bit[25:4] status when dma access violated permission, real address is 0x3c00_0000+addr*16
func (r *RegisterDmaapbperipmsmonitor2Type) GetDmaapbperipmsmonitorviolatestatusaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperipmsmonitor2FieldDmaapbperipmsmonitorviolatestatusaddrMask) >> RegisterDmaapbperipmsmonitor2FieldDmaapbperipmsmonitorviolatestatusaddrShift)
}

// RegisterDmaapbperipmsmonitor3Type dma permission monitor configuration register 3.
type RegisterDmaapbperipmsmonitor3Type uint32

func (r *RegisterDmaapbperipmsmonitor3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperipmsmonitor3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperipmsmonitor3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperipmsmonitor3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperipmsmonitor3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperipmsmonitor3FieldDmaapbperipmsmonitorviolatestatuswrShift = 0
	RegisterDmaapbperipmsmonitor3FieldDmaapbperipmsmonitorviolatestatuswrMask  = 0x1
)

// GetDmaapbperipmsmonitorviolatestatuswr recorded dma's write status when dma access violated permission, 1(write), 0(read)
func (r *RegisterDmaapbperipmsmonitor3Type) GetDmaapbperipmsmonitorviolatestatuswr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperipmsmonitor3FieldDmaapbperipmsmonitorviolatestatuswrMask) != 0
}

const (
	RegisterDmaapbperipmsmonitor3FieldDmaapbperipmsmonitorviolatestatusbyteenShift = 1
	RegisterDmaapbperipmsmonitor3FieldDmaapbperipmsmonitorviolatestatusbyteenMask  = 0x1fffe
)

// GetDmaapbperipmsmonitorviolatestatusbyteen recorded dma's byte enable status when dma access violated permission
func (r *RegisterDmaapbperipmsmonitor3Type) GetDmaapbperipmsmonitorviolatestatusbyteen() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperipmsmonitor3FieldDmaapbperipmsmonitorviolatestatusbyteenMask) >> RegisterDmaapbperipmsmonitor3FieldDmaapbperipmsmonitorviolatestatusbyteenShift)
}

// RegisterCorexiram0dram0dmasplitlineconstrain0Type sram split line configuration register 0
type RegisterCorexiram0dram0dmasplitlineconstrain0Type uint32

func (r *RegisterCorexiram0dram0dmasplitlineconstrain0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCorexiram0dram0dmasplitlineconstrain0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCorexiram0dram0dmasplitlineconstrain0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCorexiram0dram0dmasplitlineconstrain0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCorexiram0dram0dmasplitlineconstrain0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain0FieldCorexiram0dram0dmasplitlineconstrainlockShift = 0
	RegisterCorexiram0dram0dmasplitlineconstrain0FieldCorexiram0dram0dmasplitlineconstrainlockMask  = 0x1
)

// GetCorexiram0dram0dmasplitlineconstrainlock Set 1 to lock sram split configuration register
func (r *RegisterCorexiram0dram0dmasplitlineconstrain0Type) GetCorexiram0dram0dmasplitlineconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain0FieldCorexiram0dram0dmasplitlineconstrainlockMask) != 0
}

// SetCorexiram0dram0dmasplitlineconstrainlock Set 1 to lock sram split configuration register
func (r *RegisterCorexiram0dram0dmasplitlineconstrain0Type) SetCorexiram0dram0dmasplitlineconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCorexiram0dram0dmasplitlineconstrain0FieldCorexiram0dram0dmasplitlineconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain0FieldCorexiram0dram0dmasplitlineconstrainlockMask)
	}
}

// RegisterCorexiram0dram0dmasplitlineconstrain1Type sram split line configuration register 1
type RegisterCorexiram0dram0dmasplitlineconstrain1Type uint32

func (r *RegisterCorexiram0dram0dmasplitlineconstrain1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCorexiram0dram0dmasplitlineconstrain1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCorexiram0dram0dmasplitlineconstrain1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCorexiram0dram0dmasplitlineconstrain1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCorexiram0dram0dmasplitlineconstrain1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory0Shift = 0
	RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory0Mask  = 0x3
)

// GetCorexiram0dram0dmasramcategory0 category0 of core_x_iram0_dram_dma_line, if the splitaddress in block0 of SRAM, configured as 0x10, else if the splitaddress below block0 of SRAM, configured as 0x11, else if splitaddress higher than block0 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain1Type) GetCorexiram0dram0dmasramcategory0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory0Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory0Shift)
}

// SetCorexiram0dram0dmasramcategory0 category0 of core_x_iram0_dram_dma_line, if the splitaddress in block0 of SRAM, configured as 0x10, else if the splitaddress below block0 of SRAM, configured as 0x11, else if splitaddress higher than block0 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain1Type) SetCorexiram0dram0dmasramcategory0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory0Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory0Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory1Shift = 2
	RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory1Mask  = 0xc
)

// GetCorexiram0dram0dmasramcategory1 category1 of core_x_iram0_dram_dma_line, if the splitaddress in block1 of SRAM, configured as 0x10, else if the splitaddress below block1 of SRAM, configured as 0x11, else if splitaddress higher than block1 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain1Type) GetCorexiram0dram0dmasramcategory1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory1Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory1Shift)
}

// SetCorexiram0dram0dmasramcategory1 category1 of core_x_iram0_dram_dma_line, if the splitaddress in block1 of SRAM, configured as 0x10, else if the splitaddress below block1 of SRAM, configured as 0x11, else if splitaddress higher than block1 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain1Type) SetCorexiram0dram0dmasramcategory1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory1Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory1Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory2Shift = 4
	RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory2Mask  = 0x30
)

// GetCorexiram0dram0dmasramcategory2 category2 of core_x_iram0_dram_dma_line, if the splitaddress in block2 of SRAM, configured as 0x10, else if the splitaddress below block2 of SRAM, configured as 0x11, else if splitaddress higher than block2 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain1Type) GetCorexiram0dram0dmasramcategory2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory2Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory2Shift)
}

// SetCorexiram0dram0dmasramcategory2 category2 of core_x_iram0_dram_dma_line, if the splitaddress in block2 of SRAM, configured as 0x10, else if the splitaddress below block2 of SRAM, configured as 0x11, else if splitaddress higher than block2 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain1Type) SetCorexiram0dram0dmasramcategory2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory2Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory2Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory3Shift = 6
	RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory3Mask  = 0xc0
)

// GetCorexiram0dram0dmasramcategory3 category3 of core_x_iram0_dram_dma_line, if the splitaddress in block3 of SRAM, configured as 0x10, else if the splitaddress below block3 of SRAM, configured as 0x11, else if splitaddress higher than block3 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain1Type) GetCorexiram0dram0dmasramcategory3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory3Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory3Shift)
}

// SetCorexiram0dram0dmasramcategory3 category3 of core_x_iram0_dram_dma_line, if the splitaddress in block3 of SRAM, configured as 0x10, else if the splitaddress below block3 of SRAM, configured as 0x11, else if splitaddress higher than block3 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain1Type) SetCorexiram0dram0dmasramcategory3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory3Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory3Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory4Shift = 8
	RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory4Mask  = 0x300
)

// GetCorexiram0dram0dmasramcategory4 category4 of core_x_iram0_dram_dma_line, if the splitaddress in block4 of SRAM, configured as 0x10, else if the splitaddress below block4 of SRAM, configured as 0x11, else if splitaddress higher than block4 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain1Type) GetCorexiram0dram0dmasramcategory4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory4Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory4Shift)
}

// SetCorexiram0dram0dmasramcategory4 category4 of core_x_iram0_dram_dma_line, if the splitaddress in block4 of SRAM, configured as 0x10, else if the splitaddress below block4 of SRAM, configured as 0x11, else if splitaddress higher than block4 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain1Type) SetCorexiram0dram0dmasramcategory4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory4Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory4Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory5Shift = 10
	RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory5Mask  = 0xc00
)

// GetCorexiram0dram0dmasramcategory5 category5 of core_x_iram0_dram_dma_line, if the splitaddress in block5 of SRAM, configured as 0x10, else if the splitaddress below block5 of SRAM, configured as 0x11, else if splitaddress higher than block5 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain1Type) GetCorexiram0dram0dmasramcategory5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory5Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory5Shift)
}

// SetCorexiram0dram0dmasramcategory5 category5 of core_x_iram0_dram_dma_line, if the splitaddress in block5 of SRAM, configured as 0x10, else if the splitaddress below block5 of SRAM, configured as 0x11, else if splitaddress higher than block5 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain1Type) SetCorexiram0dram0dmasramcategory5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory5Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory5Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory6Shift = 12
	RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory6Mask  = 0x3000
)

// GetCorexiram0dram0dmasramcategory6 category6 of core_x_iram0_dram_dma_line, if the splitaddress in block6 of SRAM, configured as 0x10, else if the splitaddress below block6 of SRAM, configured as 0x11, else if splitaddress higher than block6 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain1Type) GetCorexiram0dram0dmasramcategory6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory6Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory6Shift)
}

// SetCorexiram0dram0dmasramcategory6 category6 of core_x_iram0_dram_dma_line, if the splitaddress in block6 of SRAM, configured as 0x10, else if the splitaddress below block6 of SRAM, configured as 0x11, else if splitaddress higher than block6 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain1Type) SetCorexiram0dram0dmasramcategory6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory6Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory6Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramsplitaddrShift = 14
	RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramsplitaddrMask  = 0x3fc000
)

// GetCorexiram0dram0dmasramsplitaddr splitaddr of core_x_iram0_dram_dma_line, configured as [15:8]bit of actual address
func (r *RegisterCorexiram0dram0dmasplitlineconstrain1Type) GetCorexiram0dram0dmasramsplitaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramsplitaddrMask) >> RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramsplitaddrShift)
}

// SetCorexiram0dram0dmasramsplitaddr splitaddr of core_x_iram0_dram_dma_line, configured as [15:8]bit of actual address
func (r *RegisterCorexiram0dram0dmasplitlineconstrain1Type) SetCorexiram0dram0dmasramsplitaddr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramsplitaddrMask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramsplitaddrShift))
}

// RegisterCorexiram0dram0dmasplitlineconstrain2Type sram split line configuration register 1
type RegisterCorexiram0dram0dmasplitlineconstrain2Type uint32

func (r *RegisterCorexiram0dram0dmasplitlineconstrain2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCorexiram0dram0dmasplitlineconstrain2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCorexiram0dram0dmasplitlineconstrain2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCorexiram0dram0dmasplitlineconstrain2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCorexiram0dram0dmasplitlineconstrain2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category0Shift = 0
	RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category0Mask  = 0x3
)

// GetCorexiram0sramline0category0 category0 of core_x_iram0_dram_dma_line, if the splitaddress in block0 of SRAM, configured as 0x10, else if the splitaddress below block0 of SRAM, configured as 0x11, else if splitaddress higher than block0 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain2Type) GetCorexiram0sramline0category0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category0Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category0Shift)
}

// SetCorexiram0sramline0category0 category0 of core_x_iram0_dram_dma_line, if the splitaddress in block0 of SRAM, configured as 0x10, else if the splitaddress below block0 of SRAM, configured as 0x11, else if splitaddress higher than block0 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain2Type) SetCorexiram0sramline0category0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category0Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category0Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category1Shift = 2
	RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category1Mask  = 0xc
)

// GetCorexiram0sramline0category1 category1 of core_x_iram0_dram_dma_line, if the splitaddress in block1 of SRAM, configured as 0x10, else if the splitaddress below block1 of SRAM, configured as 0x11, else if splitaddress higher than block1 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain2Type) GetCorexiram0sramline0category1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category1Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category1Shift)
}

// SetCorexiram0sramline0category1 category1 of core_x_iram0_dram_dma_line, if the splitaddress in block1 of SRAM, configured as 0x10, else if the splitaddress below block1 of SRAM, configured as 0x11, else if splitaddress higher than block1 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain2Type) SetCorexiram0sramline0category1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category1Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category1Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category2Shift = 4
	RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category2Mask  = 0x30
)

// GetCorexiram0sramline0category2 category2 of core_x_iram0_dram_dma_line, if the splitaddress in block2 of SRAM, configured as 0x10, else if the splitaddress below block2 of SRAM, configured as 0x11, else if splitaddress higher than block2 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain2Type) GetCorexiram0sramline0category2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category2Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category2Shift)
}

// SetCorexiram0sramline0category2 category2 of core_x_iram0_dram_dma_line, if the splitaddress in block2 of SRAM, configured as 0x10, else if the splitaddress below block2 of SRAM, configured as 0x11, else if splitaddress higher than block2 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain2Type) SetCorexiram0sramline0category2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category2Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category2Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category3Shift = 6
	RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category3Mask  = 0xc0
)

// GetCorexiram0sramline0category3 category3 of core_x_iram0_dram_dma_line, if the splitaddress in block3 of SRAM, configured as 0x10, else if the splitaddress below block3 of SRAM, configured as 0x11, else if splitaddress higher than block3 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain2Type) GetCorexiram0sramline0category3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category3Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category3Shift)
}

// SetCorexiram0sramline0category3 category3 of core_x_iram0_dram_dma_line, if the splitaddress in block3 of SRAM, configured as 0x10, else if the splitaddress below block3 of SRAM, configured as 0x11, else if splitaddress higher than block3 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain2Type) SetCorexiram0sramline0category3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category3Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category3Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category4Shift = 8
	RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category4Mask  = 0x300
)

// GetCorexiram0sramline0category4 category4 of core_x_iram0_dram_dma_line, if the splitaddress in block4 of SRAM, configured as 0x10, else if the splitaddress below block4 of SRAM, configured as 0x11, else if splitaddress higher than block4 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain2Type) GetCorexiram0sramline0category4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category4Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category4Shift)
}

// SetCorexiram0sramline0category4 category4 of core_x_iram0_dram_dma_line, if the splitaddress in block4 of SRAM, configured as 0x10, else if the splitaddress below block4 of SRAM, configured as 0x11, else if splitaddress higher than block4 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain2Type) SetCorexiram0sramline0category4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category4Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category4Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category5Shift = 10
	RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category5Mask  = 0xc00
)

// GetCorexiram0sramline0category5 category5 of core_x_iram0_dram_dma_line, if the splitaddress in block5 of SRAM, configured as 0x10, else if the splitaddress below block5 of SRAM, configured as 0x11, else if splitaddress higher than block5 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain2Type) GetCorexiram0sramline0category5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category5Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category5Shift)
}

// SetCorexiram0sramline0category5 category5 of core_x_iram0_dram_dma_line, if the splitaddress in block5 of SRAM, configured as 0x10, else if the splitaddress below block5 of SRAM, configured as 0x11, else if splitaddress higher than block5 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain2Type) SetCorexiram0sramline0category5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category5Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category5Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category6Shift = 12
	RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category6Mask  = 0x3000
)

// GetCorexiram0sramline0category6 category6 of core_x_iram0_dram_dma_line, if the splitaddress in block6 of SRAM, configured as 0x10, else if the splitaddress below block6 of SRAM, configured as 0x11, else if splitaddress higher than block6 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain2Type) GetCorexiram0sramline0category6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category6Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category6Shift)
}

// SetCorexiram0sramline0category6 category6 of core_x_iram0_dram_dma_line, if the splitaddress in block6 of SRAM, configured as 0x10, else if the splitaddress below block6 of SRAM, configured as 0x11, else if splitaddress higher than block6 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain2Type) SetCorexiram0sramline0category6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category6Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category6Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0splitaddrShift = 14
	RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0splitaddrMask  = 0x3fc000
)

// GetCorexiram0sramline0splitaddr splitaddr of core_x_iram0_dram_dma_line, configured as [15:8]bit of actual address
func (r *RegisterCorexiram0dram0dmasplitlineconstrain2Type) GetCorexiram0sramline0splitaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0splitaddrMask) >> RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0splitaddrShift)
}

// SetCorexiram0sramline0splitaddr splitaddr of core_x_iram0_dram_dma_line, configured as [15:8]bit of actual address
func (r *RegisterCorexiram0dram0dmasplitlineconstrain2Type) SetCorexiram0sramline0splitaddr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0splitaddrMask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0splitaddrShift))
}

// RegisterCorexiram0dram0dmasplitlineconstrain3Type sram split line configuration register 1
type RegisterCorexiram0dram0dmasplitlineconstrain3Type uint32

func (r *RegisterCorexiram0dram0dmasplitlineconstrain3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCorexiram0dram0dmasplitlineconstrain3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCorexiram0dram0dmasplitlineconstrain3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCorexiram0dram0dmasplitlineconstrain3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCorexiram0dram0dmasplitlineconstrain3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category0Shift = 0
	RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category0Mask  = 0x3
)

// GetCorexiram0sramline1category0 category0 of core_x_iram0_dram_dma_line, if the splitaddress in block0 of SRAM, configured as 0x10, else if the splitaddress below block0 of SRAM, configured as 0x11, else if splitaddress higher than block0 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain3Type) GetCorexiram0sramline1category0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category0Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category0Shift)
}

// SetCorexiram0sramline1category0 category0 of core_x_iram0_dram_dma_line, if the splitaddress in block0 of SRAM, configured as 0x10, else if the splitaddress below block0 of SRAM, configured as 0x11, else if splitaddress higher than block0 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain3Type) SetCorexiram0sramline1category0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category0Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category0Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category1Shift = 2
	RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category1Mask  = 0xc
)

// GetCorexiram0sramline1category1 category1 of core_x_iram0_dram_dma_line, if the splitaddress in block1 of SRAM, configured as 0x10, else if the splitaddress below block1 of SRAM, configured as 0x11, else if splitaddress higher than block1 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain3Type) GetCorexiram0sramline1category1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category1Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category1Shift)
}

// SetCorexiram0sramline1category1 category1 of core_x_iram0_dram_dma_line, if the splitaddress in block1 of SRAM, configured as 0x10, else if the splitaddress below block1 of SRAM, configured as 0x11, else if splitaddress higher than block1 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain3Type) SetCorexiram0sramline1category1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category1Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category1Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category2Shift = 4
	RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category2Mask  = 0x30
)

// GetCorexiram0sramline1category2 category2 of core_x_iram0_dram_dma_line, if the splitaddress in block2 of SRAM, configured as 0x10, else if the splitaddress below block2 of SRAM, configured as 0x11, else if splitaddress higher than block2 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain3Type) GetCorexiram0sramline1category2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category2Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category2Shift)
}

// SetCorexiram0sramline1category2 category2 of core_x_iram0_dram_dma_line, if the splitaddress in block2 of SRAM, configured as 0x10, else if the splitaddress below block2 of SRAM, configured as 0x11, else if splitaddress higher than block2 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain3Type) SetCorexiram0sramline1category2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category2Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category2Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category3Shift = 6
	RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category3Mask  = 0xc0
)

// GetCorexiram0sramline1category3 category3 of core_x_iram0_dram_dma_line, if the splitaddress in block3 of SRAM, configured as 0x10, else if the splitaddress below block3 of SRAM, configured as 0x11, else if splitaddress higher than block3 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain3Type) GetCorexiram0sramline1category3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category3Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category3Shift)
}

// SetCorexiram0sramline1category3 category3 of core_x_iram0_dram_dma_line, if the splitaddress in block3 of SRAM, configured as 0x10, else if the splitaddress below block3 of SRAM, configured as 0x11, else if splitaddress higher than block3 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain3Type) SetCorexiram0sramline1category3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category3Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category3Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category4Shift = 8
	RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category4Mask  = 0x300
)

// GetCorexiram0sramline1category4 category4 of core_x_iram0_dram_dma_line, if the splitaddress in block4 of SRAM, configured as 0x10, else if the splitaddress below block4 of SRAM, configured as 0x11, else if splitaddress higher than block4 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain3Type) GetCorexiram0sramline1category4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category4Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category4Shift)
}

// SetCorexiram0sramline1category4 category4 of core_x_iram0_dram_dma_line, if the splitaddress in block4 of SRAM, configured as 0x10, else if the splitaddress below block4 of SRAM, configured as 0x11, else if splitaddress higher than block4 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain3Type) SetCorexiram0sramline1category4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category4Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category4Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category5Shift = 10
	RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category5Mask  = 0xc00
)

// GetCorexiram0sramline1category5 category5 of core_x_iram0_dram_dma_line, if the splitaddress in block5 of SRAM, configured as 0x10, else if the splitaddress below block5 of SRAM, configured as 0x11, else if splitaddress higher than block5 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain3Type) GetCorexiram0sramline1category5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category5Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category5Shift)
}

// SetCorexiram0sramline1category5 category5 of core_x_iram0_dram_dma_line, if the splitaddress in block5 of SRAM, configured as 0x10, else if the splitaddress below block5 of SRAM, configured as 0x11, else if splitaddress higher than block5 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain3Type) SetCorexiram0sramline1category5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category5Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category5Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category6Shift = 12
	RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category6Mask  = 0x3000
)

// GetCorexiram0sramline1category6 category6 of core_x_iram0_dram_dma_line, if the splitaddress in block6 of SRAM, configured as 0x10, else if the splitaddress below block6 of SRAM, configured as 0x11, else if splitaddress higher than block6 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain3Type) GetCorexiram0sramline1category6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category6Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category6Shift)
}

// SetCorexiram0sramline1category6 category6 of core_x_iram0_dram_dma_line, if the splitaddress in block6 of SRAM, configured as 0x10, else if the splitaddress below block6 of SRAM, configured as 0x11, else if splitaddress higher than block6 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain3Type) SetCorexiram0sramline1category6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category6Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category6Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1splitaddrShift = 14
	RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1splitaddrMask  = 0x3fc000
)

// GetCorexiram0sramline1splitaddr splitaddr of core_x_iram0_dram_dma_line, configured as [15:8]bit of actual address
func (r *RegisterCorexiram0dram0dmasplitlineconstrain3Type) GetCorexiram0sramline1splitaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1splitaddrMask) >> RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1splitaddrShift)
}

// SetCorexiram0sramline1splitaddr splitaddr of core_x_iram0_dram_dma_line, configured as [15:8]bit of actual address
func (r *RegisterCorexiram0dram0dmasplitlineconstrain3Type) SetCorexiram0sramline1splitaddr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1splitaddrMask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1splitaddrShift))
}

// RegisterCorexiram0dram0dmasplitlineconstrain4Type sram split line configuration register 1
type RegisterCorexiram0dram0dmasplitlineconstrain4Type uint32

func (r *RegisterCorexiram0dram0dmasplitlineconstrain4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCorexiram0dram0dmasplitlineconstrain4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCorexiram0dram0dmasplitlineconstrain4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCorexiram0dram0dmasplitlineconstrain4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCorexiram0dram0dmasplitlineconstrain4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category0Shift = 0
	RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category0Mask  = 0x3
)

// GetCorexdram0dmasramline0category0 category0 of core_x_iram0_dram_dma_line, if the splitaddress in block0 of SRAM, configured as 0x10, else if the splitaddress below block0 of SRAM, configured as 0x11, else if splitaddress higher than block0 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain4Type) GetCorexdram0dmasramline0category0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category0Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category0Shift)
}

// SetCorexdram0dmasramline0category0 category0 of core_x_iram0_dram_dma_line, if the splitaddress in block0 of SRAM, configured as 0x10, else if the splitaddress below block0 of SRAM, configured as 0x11, else if splitaddress higher than block0 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain4Type) SetCorexdram0dmasramline0category0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category0Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category0Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category1Shift = 2
	RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category1Mask  = 0xc
)

// GetCorexdram0dmasramline0category1 category1 of core_x_iram0_dram_dma_line, if the splitaddress in block1 of SRAM, configured as 0x10, else if the splitaddress below block1 of SRAM, configured as 0x11, else if splitaddress higher than block1 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain4Type) GetCorexdram0dmasramline0category1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category1Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category1Shift)
}

// SetCorexdram0dmasramline0category1 category1 of core_x_iram0_dram_dma_line, if the splitaddress in block1 of SRAM, configured as 0x10, else if the splitaddress below block1 of SRAM, configured as 0x11, else if splitaddress higher than block1 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain4Type) SetCorexdram0dmasramline0category1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category1Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category1Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category2Shift = 4
	RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category2Mask  = 0x30
)

// GetCorexdram0dmasramline0category2 category2 of core_x_iram0_dram_dma_line, if the splitaddress in block2 of SRAM, configured as 0x10, else if the splitaddress below block2 of SRAM, configured as 0x11, else if splitaddress higher than block2 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain4Type) GetCorexdram0dmasramline0category2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category2Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category2Shift)
}

// SetCorexdram0dmasramline0category2 category2 of core_x_iram0_dram_dma_line, if the splitaddress in block2 of SRAM, configured as 0x10, else if the splitaddress below block2 of SRAM, configured as 0x11, else if splitaddress higher than block2 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain4Type) SetCorexdram0dmasramline0category2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category2Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category2Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category3Shift = 6
	RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category3Mask  = 0xc0
)

// GetCorexdram0dmasramline0category3 category3 of core_x_iram0_dram_dma_line, if the splitaddress in block3 of SRAM, configured as 0x10, else if the splitaddress below block3 of SRAM, configured as 0x11, else if splitaddress higher than block3 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain4Type) GetCorexdram0dmasramline0category3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category3Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category3Shift)
}

// SetCorexdram0dmasramline0category3 category3 of core_x_iram0_dram_dma_line, if the splitaddress in block3 of SRAM, configured as 0x10, else if the splitaddress below block3 of SRAM, configured as 0x11, else if splitaddress higher than block3 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain4Type) SetCorexdram0dmasramline0category3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category3Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category3Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category4Shift = 8
	RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category4Mask  = 0x300
)

// GetCorexdram0dmasramline0category4 category4 of core_x_iram0_dram_dma_line, if the splitaddress in block4 of SRAM, configured as 0x10, else if the splitaddress below block4 of SRAM, configured as 0x11, else if splitaddress higher than block4 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain4Type) GetCorexdram0dmasramline0category4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category4Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category4Shift)
}

// SetCorexdram0dmasramline0category4 category4 of core_x_iram0_dram_dma_line, if the splitaddress in block4 of SRAM, configured as 0x10, else if the splitaddress below block4 of SRAM, configured as 0x11, else if splitaddress higher than block4 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain4Type) SetCorexdram0dmasramline0category4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category4Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category4Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category5Shift = 10
	RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category5Mask  = 0xc00
)

// GetCorexdram0dmasramline0category5 category5 of core_x_iram0_dram_dma_line, if the splitaddress in block5 of SRAM, configured as 0x10, else if the splitaddress below block5 of SRAM, configured as 0x11, else if splitaddress higher than block5 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain4Type) GetCorexdram0dmasramline0category5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category5Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category5Shift)
}

// SetCorexdram0dmasramline0category5 category5 of core_x_iram0_dram_dma_line, if the splitaddress in block5 of SRAM, configured as 0x10, else if the splitaddress below block5 of SRAM, configured as 0x11, else if splitaddress higher than block5 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain4Type) SetCorexdram0dmasramline0category5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category5Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category5Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category6Shift = 12
	RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category6Mask  = 0x3000
)

// GetCorexdram0dmasramline0category6 category6 of core_x_iram0_dram_dma_line, if the splitaddress in block6 of SRAM, configured as 0x10, else if the splitaddress below block6 of SRAM, configured as 0x11, else if splitaddress higher than block6 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain4Type) GetCorexdram0dmasramline0category6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category6Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category6Shift)
}

// SetCorexdram0dmasramline0category6 category6 of core_x_iram0_dram_dma_line, if the splitaddress in block6 of SRAM, configured as 0x10, else if the splitaddress below block6 of SRAM, configured as 0x11, else if splitaddress higher than block6 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain4Type) SetCorexdram0dmasramline0category6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category6Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category6Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0splitaddrShift = 14
	RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0splitaddrMask  = 0x3fc000
)

// GetCorexdram0dmasramline0splitaddr splitaddr of core_x_iram0_dram_dma_line, configured as [15:8]bit of actual address
func (r *RegisterCorexiram0dram0dmasplitlineconstrain4Type) GetCorexdram0dmasramline0splitaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0splitaddrMask) >> RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0splitaddrShift)
}

// SetCorexdram0dmasramline0splitaddr splitaddr of core_x_iram0_dram_dma_line, configured as [15:8]bit of actual address
func (r *RegisterCorexiram0dram0dmasplitlineconstrain4Type) SetCorexdram0dmasramline0splitaddr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0splitaddrMask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0splitaddrShift))
}

// RegisterCorexiram0dram0dmasplitlineconstrain5Type sram split line configuration register 1
type RegisterCorexiram0dram0dmasplitlineconstrain5Type uint32

func (r *RegisterCorexiram0dram0dmasplitlineconstrain5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCorexiram0dram0dmasplitlineconstrain5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCorexiram0dram0dmasplitlineconstrain5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCorexiram0dram0dmasplitlineconstrain5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCorexiram0dram0dmasplitlineconstrain5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category0Shift = 0
	RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category0Mask  = 0x3
)

// GetCorexdram0dmasramline1category0 category0 of core_x_iram0_dram_dma_line, if the splitaddress in block0 of SRAM, configured as 0x10, else if the splitaddress below block0 of SRAM, configured as 0x11, else if splitaddress higher than block0 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain5Type) GetCorexdram0dmasramline1category0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category0Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category0Shift)
}

// SetCorexdram0dmasramline1category0 category0 of core_x_iram0_dram_dma_line, if the splitaddress in block0 of SRAM, configured as 0x10, else if the splitaddress below block0 of SRAM, configured as 0x11, else if splitaddress higher than block0 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain5Type) SetCorexdram0dmasramline1category0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category0Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category0Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category1Shift = 2
	RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category1Mask  = 0xc
)

// GetCorexdram0dmasramline1category1 category1 of core_x_iram0_dram_dma_line, if the splitaddress in block1 of SRAM, configured as 0x10, else if the splitaddress below block1 of SRAM, configured as 0x11, else if splitaddress higher than block1 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain5Type) GetCorexdram0dmasramline1category1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category1Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category1Shift)
}

// SetCorexdram0dmasramline1category1 category1 of core_x_iram0_dram_dma_line, if the splitaddress in block1 of SRAM, configured as 0x10, else if the splitaddress below block1 of SRAM, configured as 0x11, else if splitaddress higher than block1 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain5Type) SetCorexdram0dmasramline1category1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category1Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category1Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category2Shift = 4
	RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category2Mask  = 0x30
)

// GetCorexdram0dmasramline1category2 category2 of core_x_iram0_dram_dma_line, if the splitaddress in block2 of SRAM, configured as 0x10, else if the splitaddress below block2 of SRAM, configured as 0x11, else if splitaddress higher than block2 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain5Type) GetCorexdram0dmasramline1category2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category2Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category2Shift)
}

// SetCorexdram0dmasramline1category2 category2 of core_x_iram0_dram_dma_line, if the splitaddress in block2 of SRAM, configured as 0x10, else if the splitaddress below block2 of SRAM, configured as 0x11, else if splitaddress higher than block2 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain5Type) SetCorexdram0dmasramline1category2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category2Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category2Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category3Shift = 6
	RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category3Mask  = 0xc0
)

// GetCorexdram0dmasramline1category3 category3 of core_x_iram0_dram_dma_line, if the splitaddress in block3 of SRAM, configured as 0x10, else if the splitaddress below block3 of SRAM, configured as 0x11, else if splitaddress higher than block3 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain5Type) GetCorexdram0dmasramline1category3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category3Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category3Shift)
}

// SetCorexdram0dmasramline1category3 category3 of core_x_iram0_dram_dma_line, if the splitaddress in block3 of SRAM, configured as 0x10, else if the splitaddress below block3 of SRAM, configured as 0x11, else if splitaddress higher than block3 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain5Type) SetCorexdram0dmasramline1category3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category3Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category3Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category4Shift = 8
	RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category4Mask  = 0x300
)

// GetCorexdram0dmasramline1category4 category4 of core_x_iram0_dram_dma_line, if the splitaddress in block4 of SRAM, configured as 0x10, else if the splitaddress below block4 of SRAM, configured as 0x11, else if splitaddress higher than block4 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain5Type) GetCorexdram0dmasramline1category4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category4Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category4Shift)
}

// SetCorexdram0dmasramline1category4 category4 of core_x_iram0_dram_dma_line, if the splitaddress in block4 of SRAM, configured as 0x10, else if the splitaddress below block4 of SRAM, configured as 0x11, else if splitaddress higher than block4 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain5Type) SetCorexdram0dmasramline1category4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category4Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category4Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category5Shift = 10
	RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category5Mask  = 0xc00
)

// GetCorexdram0dmasramline1category5 category5 of core_x_iram0_dram_dma_line, if the splitaddress in block5 of SRAM, configured as 0x10, else if the splitaddress below block5 of SRAM, configured as 0x11, else if splitaddress higher than block5 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain5Type) GetCorexdram0dmasramline1category5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category5Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category5Shift)
}

// SetCorexdram0dmasramline1category5 category5 of core_x_iram0_dram_dma_line, if the splitaddress in block5 of SRAM, configured as 0x10, else if the splitaddress below block5 of SRAM, configured as 0x11, else if splitaddress higher than block5 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain5Type) SetCorexdram0dmasramline1category5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category5Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category5Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category6Shift = 12
	RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category6Mask  = 0x3000
)

// GetCorexdram0dmasramline1category6 category6 of core_x_iram0_dram_dma_line, if the splitaddress in block6 of SRAM, configured as 0x10, else if the splitaddress below block6 of SRAM, configured as 0x11, else if splitaddress higher than block6 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain5Type) GetCorexdram0dmasramline1category6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category6Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category6Shift)
}

// SetCorexdram0dmasramline1category6 category6 of core_x_iram0_dram_dma_line, if the splitaddress in block6 of SRAM, configured as 0x10, else if the splitaddress below block6 of SRAM, configured as 0x11, else if splitaddress higher than block6 of SRAM, configured as 0x00
func (r *RegisterCorexiram0dram0dmasplitlineconstrain5Type) SetCorexdram0dmasramline1category6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category6Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category6Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1splitaddrShift = 14
	RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1splitaddrMask  = 0x3fc000
)

// GetCorexdram0dmasramline1splitaddr splitaddr of core_x_iram0_dram_dma_line, configured as [15:8]bit of actual address
func (r *RegisterCorexiram0dram0dmasplitlineconstrain5Type) GetCorexdram0dmasramline1splitaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1splitaddrMask) >> RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1splitaddrShift)
}

// SetCorexdram0dmasramline1splitaddr splitaddr of core_x_iram0_dram_dma_line, configured as [15:8]bit of actual address
func (r *RegisterCorexiram0dram0dmasplitlineconstrain5Type) SetCorexdram0dmasramline1splitaddr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1splitaddrMask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1splitaddrShift))
}

// RegisterCorexiram0pmsconstrain0Type corex iram0 permission configuration register 0
type RegisterCorexiram0pmsconstrain0Type uint32

func (r *RegisterCorexiram0pmsconstrain0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCorexiram0pmsconstrain0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCorexiram0pmsconstrain0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCorexiram0pmsconstrain0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCorexiram0pmsconstrain0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCorexiram0pmsconstrain0FieldCorexiram0pmsconstrainlockShift = 0
	RegisterCorexiram0pmsconstrain0FieldCorexiram0pmsconstrainlockMask  = 0x1
)

// GetCorexiram0pmsconstrainlock Set 1 to lock corex iram0 permission configuration register
func (r *RegisterCorexiram0pmsconstrain0Type) GetCorexiram0pmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0pmsconstrain0FieldCorexiram0pmsconstrainlockMask) != 0
}

// SetCorexiram0pmsconstrainlock Set 1 to lock corex iram0 permission configuration register
func (r *RegisterCorexiram0pmsconstrain0Type) SetCorexiram0pmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCorexiram0pmsconstrain0FieldCorexiram0pmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0pmsconstrain0FieldCorexiram0pmsconstrainlockMask)
	}
}

// RegisterCorexiram0pmsconstrain1Type corex iram0 permission configuration register 0
type RegisterCorexiram0pmsconstrain1Type uint32

func (r *RegisterCorexiram0pmsconstrain1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCorexiram0pmsconstrain1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCorexiram0pmsconstrain1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCorexiram0pmsconstrain1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCorexiram0pmsconstrain1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms0Shift = 0
	RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms0Mask  = 0x7
)

// GetCorexiram0pmsconstrainsramworld1pms0 core0/core1's permission of instruction region0 of SRAM in world1
func (r *RegisterCorexiram0pmsconstrain1Type) GetCorexiram0pmsconstrainsramworld1pms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms0Mask) >> RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms0Shift)
}

// SetCorexiram0pmsconstrainsramworld1pms0 core0/core1's permission of instruction region0 of SRAM in world1
func (r *RegisterCorexiram0pmsconstrain1Type) SetCorexiram0pmsconstrainsramworld1pms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms0Mask)|(uint32(value)<<RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms0Shift))
}

const (
	RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms1Shift = 3
	RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms1Mask  = 0x38
)

// GetCorexiram0pmsconstrainsramworld1pms1 core0/core1's permission of instruction region1 of SRAM in world1
func (r *RegisterCorexiram0pmsconstrain1Type) GetCorexiram0pmsconstrainsramworld1pms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms1Mask) >> RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms1Shift)
}

// SetCorexiram0pmsconstrainsramworld1pms1 core0/core1's permission of instruction region1 of SRAM in world1
func (r *RegisterCorexiram0pmsconstrain1Type) SetCorexiram0pmsconstrainsramworld1pms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms1Mask)|(uint32(value)<<RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms1Shift))
}

const (
	RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms2Shift = 6
	RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms2Mask  = 0x1c0
)

// GetCorexiram0pmsconstrainsramworld1pms2 core0/core1's permission of instruction region2 of SRAM in world1
func (r *RegisterCorexiram0pmsconstrain1Type) GetCorexiram0pmsconstrainsramworld1pms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms2Mask) >> RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms2Shift)
}

// SetCorexiram0pmsconstrainsramworld1pms2 core0/core1's permission of instruction region2 of SRAM in world1
func (r *RegisterCorexiram0pmsconstrain1Type) SetCorexiram0pmsconstrainsramworld1pms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms2Mask)|(uint32(value)<<RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms2Shift))
}

const (
	RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms3Shift = 9
	RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms3Mask  = 0xe00
)

// GetCorexiram0pmsconstrainsramworld1pms3 core0/core1's permission of instruction region3 of SRAM in world1
func (r *RegisterCorexiram0pmsconstrain1Type) GetCorexiram0pmsconstrainsramworld1pms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms3Mask) >> RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms3Shift)
}

// SetCorexiram0pmsconstrainsramworld1pms3 core0/core1's permission of instruction region3 of SRAM in world1
func (r *RegisterCorexiram0pmsconstrain1Type) SetCorexiram0pmsconstrainsramworld1pms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms3Mask)|(uint32(value)<<RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms3Shift))
}

const (
	RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1cachedataarraypms0Shift = 12
	RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1cachedataarraypms0Mask  = 0x7000
)

// GetCorexiram0pmsconstrainsramworld1cachedataarraypms0 core0/core1's permission of icache data sram block0 in world1
func (r *RegisterCorexiram0pmsconstrain1Type) GetCorexiram0pmsconstrainsramworld1cachedataarraypms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1cachedataarraypms0Mask) >> RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1cachedataarraypms0Shift)
}

// SetCorexiram0pmsconstrainsramworld1cachedataarraypms0 core0/core1's permission of icache data sram block0 in world1
func (r *RegisterCorexiram0pmsconstrain1Type) SetCorexiram0pmsconstrainsramworld1cachedataarraypms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1cachedataarraypms0Mask)|(uint32(value)<<RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1cachedataarraypms0Shift))
}

const (
	RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1cachedataarraypms1Shift = 15
	RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1cachedataarraypms1Mask  = 0x38000
)

// GetCorexiram0pmsconstrainsramworld1cachedataarraypms1 core0/core1's permission of icache data sram block1 in world1
func (r *RegisterCorexiram0pmsconstrain1Type) GetCorexiram0pmsconstrainsramworld1cachedataarraypms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1cachedataarraypms1Mask) >> RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1cachedataarraypms1Shift)
}

// SetCorexiram0pmsconstrainsramworld1cachedataarraypms1 core0/core1's permission of icache data sram block1 in world1
func (r *RegisterCorexiram0pmsconstrain1Type) SetCorexiram0pmsconstrainsramworld1cachedataarraypms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1cachedataarraypms1Mask)|(uint32(value)<<RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1cachedataarraypms1Shift))
}

const (
	RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainromworld1pmsShift = 18
	RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainromworld1pmsMask  = 0x1c0000
)

// GetCorexiram0pmsconstrainromworld1pms core0/core1's permission of rom in world1
func (r *RegisterCorexiram0pmsconstrain1Type) GetCorexiram0pmsconstrainromworld1pms() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainromworld1pmsMask) >> RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainromworld1pmsShift)
}

// SetCorexiram0pmsconstrainromworld1pms core0/core1's permission of rom in world1
func (r *RegisterCorexiram0pmsconstrain1Type) SetCorexiram0pmsconstrainromworld1pms(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainromworld1pmsMask)|(uint32(value)<<RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainromworld1pmsShift))
}

// RegisterCorexiram0pmsconstrain2Type corex iram0 permission configuration register 1
type RegisterCorexiram0pmsconstrain2Type uint32

func (r *RegisterCorexiram0pmsconstrain2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCorexiram0pmsconstrain2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCorexiram0pmsconstrain2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCorexiram0pmsconstrain2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCorexiram0pmsconstrain2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms0Shift = 0
	RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms0Mask  = 0x7
)

// GetCorexiram0pmsconstrainsramworld0pms0 core0/core1's permission of instruction region0 of SRAM in world1
func (r *RegisterCorexiram0pmsconstrain2Type) GetCorexiram0pmsconstrainsramworld0pms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms0Mask) >> RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms0Shift)
}

// SetCorexiram0pmsconstrainsramworld0pms0 core0/core1's permission of instruction region0 of SRAM in world1
func (r *RegisterCorexiram0pmsconstrain2Type) SetCorexiram0pmsconstrainsramworld0pms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms0Mask)|(uint32(value)<<RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms0Shift))
}

const (
	RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms1Shift = 3
	RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms1Mask  = 0x38
)

// GetCorexiram0pmsconstrainsramworld0pms1 core0/core1's permission of instruction region1 of SRAM in world1
func (r *RegisterCorexiram0pmsconstrain2Type) GetCorexiram0pmsconstrainsramworld0pms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms1Mask) >> RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms1Shift)
}

// SetCorexiram0pmsconstrainsramworld0pms1 core0/core1's permission of instruction region1 of SRAM in world1
func (r *RegisterCorexiram0pmsconstrain2Type) SetCorexiram0pmsconstrainsramworld0pms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms1Mask)|(uint32(value)<<RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms1Shift))
}

const (
	RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms2Shift = 6
	RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms2Mask  = 0x1c0
)

// GetCorexiram0pmsconstrainsramworld0pms2 core0/core1's permission of instruction region2 of SRAM in world1
func (r *RegisterCorexiram0pmsconstrain2Type) GetCorexiram0pmsconstrainsramworld0pms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms2Mask) >> RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms2Shift)
}

// SetCorexiram0pmsconstrainsramworld0pms2 core0/core1's permission of instruction region2 of SRAM in world1
func (r *RegisterCorexiram0pmsconstrain2Type) SetCorexiram0pmsconstrainsramworld0pms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms2Mask)|(uint32(value)<<RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms2Shift))
}

const (
	RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms3Shift = 9
	RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms3Mask  = 0xe00
)

// GetCorexiram0pmsconstrainsramworld0pms3 core0/core1's permission of instruction region3 of SRAM in world1
func (r *RegisterCorexiram0pmsconstrain2Type) GetCorexiram0pmsconstrainsramworld0pms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms3Mask) >> RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms3Shift)
}

// SetCorexiram0pmsconstrainsramworld0pms3 core0/core1's permission of instruction region3 of SRAM in world1
func (r *RegisterCorexiram0pmsconstrain2Type) SetCorexiram0pmsconstrainsramworld0pms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms3Mask)|(uint32(value)<<RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms3Shift))
}

const (
	RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0cachedataarraypms0Shift = 12
	RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0cachedataarraypms0Mask  = 0x7000
)

// GetCorexiram0pmsconstrainsramworld0cachedataarraypms0 core0/core1's permission of icache data sram block0 in world1
func (r *RegisterCorexiram0pmsconstrain2Type) GetCorexiram0pmsconstrainsramworld0cachedataarraypms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0cachedataarraypms0Mask) >> RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0cachedataarraypms0Shift)
}

// SetCorexiram0pmsconstrainsramworld0cachedataarraypms0 core0/core1's permission of icache data sram block0 in world1
func (r *RegisterCorexiram0pmsconstrain2Type) SetCorexiram0pmsconstrainsramworld0cachedataarraypms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0cachedataarraypms0Mask)|(uint32(value)<<RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0cachedataarraypms0Shift))
}

const (
	RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0cachedataarraypms1Shift = 15
	RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0cachedataarraypms1Mask  = 0x38000
)

// GetCorexiram0pmsconstrainsramworld0cachedataarraypms1 core0/core1's permission of icache data sram block1 in world1
func (r *RegisterCorexiram0pmsconstrain2Type) GetCorexiram0pmsconstrainsramworld0cachedataarraypms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0cachedataarraypms1Mask) >> RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0cachedataarraypms1Shift)
}

// SetCorexiram0pmsconstrainsramworld0cachedataarraypms1 core0/core1's permission of icache data sram block1 in world1
func (r *RegisterCorexiram0pmsconstrain2Type) SetCorexiram0pmsconstrainsramworld0cachedataarraypms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0cachedataarraypms1Mask)|(uint32(value)<<RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0cachedataarraypms1Shift))
}

const (
	RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainromworld0pmsShift = 18
	RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainromworld0pmsMask  = 0x1c0000
)

// GetCorexiram0pmsconstrainromworld0pms core0/core1's permission of rom in world1
func (r *RegisterCorexiram0pmsconstrain2Type) GetCorexiram0pmsconstrainromworld0pms() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainromworld0pmsMask) >> RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainromworld0pmsShift)
}

// SetCorexiram0pmsconstrainromworld0pms core0/core1's permission of rom in world1
func (r *RegisterCorexiram0pmsconstrain2Type) SetCorexiram0pmsconstrainromworld0pms(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainromworld0pmsMask)|(uint32(value)<<RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainromworld0pmsShift))
}

// RegisterCore0iram0pmsmonitor0Type core0 iram0 permission monitor configuration register 0
type RegisterCore0iram0pmsmonitor0Type uint32

func (r *RegisterCore0iram0pmsmonitor0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0iram0pmsmonitor0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0iram0pmsmonitor0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0iram0pmsmonitor0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0iram0pmsmonitor0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0iram0pmsmonitor0FieldCore0iram0pmsmonitorlockShift = 0
	RegisterCore0iram0pmsmonitor0FieldCore0iram0pmsmonitorlockMask  = 0x1
)

// GetCore0iram0pmsmonitorlock Set 1 to lock core0 iram0 permission monitor register
func (r *RegisterCore0iram0pmsmonitor0Type) GetCore0iram0pmsmonitorlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0iram0pmsmonitor0FieldCore0iram0pmsmonitorlockMask) != 0
}

// SetCore0iram0pmsmonitorlock Set 1 to lock core0 iram0 permission monitor register
func (r *RegisterCore0iram0pmsmonitor0Type) SetCore0iram0pmsmonitorlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0iram0pmsmonitor0FieldCore0iram0pmsmonitorlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0iram0pmsmonitor0FieldCore0iram0pmsmonitorlockMask)
	}
}

// RegisterCore0iram0pmsmonitor1Type core0 iram0 permission monitor configuration register 1
type RegisterCore0iram0pmsmonitor1Type uint32

func (r *RegisterCore0iram0pmsmonitor1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0iram0pmsmonitor1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0iram0pmsmonitor1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0iram0pmsmonitor1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0iram0pmsmonitor1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0iram0pmsmonitor1FieldCore0iram0pmsmonitorviolateclrShift = 0
	RegisterCore0iram0pmsmonitor1FieldCore0iram0pmsmonitorviolateclrMask  = 0x1
)

// GetCore0iram0pmsmonitorviolateclr Set 1 to clear core0 iram0 permission violated interrupt
func (r *RegisterCore0iram0pmsmonitor1Type) GetCore0iram0pmsmonitorviolateclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0iram0pmsmonitor1FieldCore0iram0pmsmonitorviolateclrMask) != 0
}

// SetCore0iram0pmsmonitorviolateclr Set 1 to clear core0 iram0 permission violated interrupt
func (r *RegisterCore0iram0pmsmonitor1Type) SetCore0iram0pmsmonitorviolateclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0iram0pmsmonitor1FieldCore0iram0pmsmonitorviolateclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0iram0pmsmonitor1FieldCore0iram0pmsmonitorviolateclrMask)
	}
}

const (
	RegisterCore0iram0pmsmonitor1FieldCore0iram0pmsmonitorviolateenShift = 1
	RegisterCore0iram0pmsmonitor1FieldCore0iram0pmsmonitorviolateenMask  = 0x2
)

// GetCore0iram0pmsmonitorviolateen Set 1 to enable core0 iram0 permission monitor, when core0_iram violated permission, will trigger interrupt
func (r *RegisterCore0iram0pmsmonitor1Type) GetCore0iram0pmsmonitorviolateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0iram0pmsmonitor1FieldCore0iram0pmsmonitorviolateenMask) != 0
}

// SetCore0iram0pmsmonitorviolateen Set 1 to enable core0 iram0 permission monitor, when core0_iram violated permission, will trigger interrupt
func (r *RegisterCore0iram0pmsmonitor1Type) SetCore0iram0pmsmonitorviolateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0iram0pmsmonitor1FieldCore0iram0pmsmonitorviolateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0iram0pmsmonitor1FieldCore0iram0pmsmonitorviolateenMask)
	}
}

// RegisterCore0iram0pmsmonitor2Type core0 iram0 permission monitor configuration register 2
type RegisterCore0iram0pmsmonitor2Type uint32

func (r *RegisterCore0iram0pmsmonitor2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0iram0pmsmonitor2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0iram0pmsmonitor2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0iram0pmsmonitor2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0iram0pmsmonitor2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0iram0pmsmonitor2FieldCore0iram0pmsmonitorviolateintrShift = 0
	RegisterCore0iram0pmsmonitor2FieldCore0iram0pmsmonitorviolateintrMask  = 0x1
)

// GetCore0iram0pmsmonitorviolateintr recorded core0 iram0 pms monitor interrupt status.
func (r *RegisterCore0iram0pmsmonitor2Type) GetCore0iram0pmsmonitorviolateintr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0iram0pmsmonitor2FieldCore0iram0pmsmonitorviolateintrMask) != 0
}

const (
	RegisterCore0iram0pmsmonitor2FieldCore0iram0pmsmonitorviolatestatuswrShift = 1
	RegisterCore0iram0pmsmonitor2FieldCore0iram0pmsmonitorviolatestatuswrMask  = 0x2
)

// GetCore0iram0pmsmonitorviolatestatuswr recorded core0 iram0 wr status, only if loadstore is 1 have meaning, 1(store), 0(load).
func (r *RegisterCore0iram0pmsmonitor2Type) GetCore0iram0pmsmonitorviolatestatuswr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0iram0pmsmonitor2FieldCore0iram0pmsmonitorviolatestatuswrMask) != 0
}

const (
	RegisterCore0iram0pmsmonitor2FieldCore0iram0pmsmonitorviolatestatusloadstoreShift = 2
	RegisterCore0iram0pmsmonitor2FieldCore0iram0pmsmonitorviolatestatusloadstoreMask  = 0x4
)

// GetCore0iram0pmsmonitorviolatestatusloadstore recorded core0 iram0 loadstore status, indicated the type of operation, 0(fetch), 1(load/store).
func (r *RegisterCore0iram0pmsmonitor2Type) GetCore0iram0pmsmonitorviolatestatusloadstore() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0iram0pmsmonitor2FieldCore0iram0pmsmonitorviolatestatusloadstoreMask) != 0
}

const (
	RegisterCore0iram0pmsmonitor2FieldCore0iram0pmsmonitorviolatestatusworldShift = 3
	RegisterCore0iram0pmsmonitor2FieldCore0iram0pmsmonitorviolatestatusworldMask  = 0x18
)

// GetCore0iram0pmsmonitorviolatestatusworld recorded core0 iram0 world status, 0x01 means world0, 0x10 means world1.
func (r *RegisterCore0iram0pmsmonitor2Type) GetCore0iram0pmsmonitorviolatestatusworld() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0iram0pmsmonitor2FieldCore0iram0pmsmonitorviolatestatusworldMask) >> RegisterCore0iram0pmsmonitor2FieldCore0iram0pmsmonitorviolatestatusworldShift)
}

const (
	RegisterCore0iram0pmsmonitor2FieldCore0iram0pmsmonitorviolatestatusaddrShift = 5
	RegisterCore0iram0pmsmonitor2FieldCore0iram0pmsmonitorviolatestatusaddrMask  = 0x1fffffe0
)

// GetCore0iram0pmsmonitorviolatestatusaddr recorded core0 iram0 address [25:2] status when core0 iram0 violated permission, the real address is 0x40000000+addr*4
func (r *RegisterCore0iram0pmsmonitor2Type) GetCore0iram0pmsmonitorviolatestatusaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0iram0pmsmonitor2FieldCore0iram0pmsmonitorviolatestatusaddrMask) >> RegisterCore0iram0pmsmonitor2FieldCore0iram0pmsmonitorviolatestatusaddrShift)
}

// RegisterCore1iram0pmsmonitor0Type core1 iram0 permission monitor configuration register 0
type RegisterCore1iram0pmsmonitor0Type uint32

func (r *RegisterCore1iram0pmsmonitor0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1iram0pmsmonitor0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1iram0pmsmonitor0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1iram0pmsmonitor0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1iram0pmsmonitor0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1iram0pmsmonitor0FieldCore1iram0pmsmonitorlockShift = 0
	RegisterCore1iram0pmsmonitor0FieldCore1iram0pmsmonitorlockMask  = 0x1
)

// GetCore1iram0pmsmonitorlock Set 1 to lock core1 iram0 permission monitor register
func (r *RegisterCore1iram0pmsmonitor0Type) GetCore1iram0pmsmonitorlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1iram0pmsmonitor0FieldCore1iram0pmsmonitorlockMask) != 0
}

// SetCore1iram0pmsmonitorlock Set 1 to lock core1 iram0 permission monitor register
func (r *RegisterCore1iram0pmsmonitor0Type) SetCore1iram0pmsmonitorlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1iram0pmsmonitor0FieldCore1iram0pmsmonitorlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1iram0pmsmonitor0FieldCore1iram0pmsmonitorlockMask)
	}
}

// RegisterCore1iram0pmsmonitor1Type core1 iram0 permission monitor configuration register 1
type RegisterCore1iram0pmsmonitor1Type uint32

func (r *RegisterCore1iram0pmsmonitor1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1iram0pmsmonitor1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1iram0pmsmonitor1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1iram0pmsmonitor1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1iram0pmsmonitor1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1iram0pmsmonitor1FieldCore1iram0pmsmonitorviolateclrShift = 0
	RegisterCore1iram0pmsmonitor1FieldCore1iram0pmsmonitorviolateclrMask  = 0x1
)

// GetCore1iram0pmsmonitorviolateclr Set 1 to clear core1 iram0 permission violated interrupt
func (r *RegisterCore1iram0pmsmonitor1Type) GetCore1iram0pmsmonitorviolateclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1iram0pmsmonitor1FieldCore1iram0pmsmonitorviolateclrMask) != 0
}

// SetCore1iram0pmsmonitorviolateclr Set 1 to clear core1 iram0 permission violated interrupt
func (r *RegisterCore1iram0pmsmonitor1Type) SetCore1iram0pmsmonitorviolateclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1iram0pmsmonitor1FieldCore1iram0pmsmonitorviolateclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1iram0pmsmonitor1FieldCore1iram0pmsmonitorviolateclrMask)
	}
}

const (
	RegisterCore1iram0pmsmonitor1FieldCore1iram0pmsmonitorviolateenShift = 1
	RegisterCore1iram0pmsmonitor1FieldCore1iram0pmsmonitorviolateenMask  = 0x2
)

// GetCore1iram0pmsmonitorviolateen Set 1 to enable core1 iram0 permission monitor, when core1_iram violated permission, will trigger interrupt
func (r *RegisterCore1iram0pmsmonitor1Type) GetCore1iram0pmsmonitorviolateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1iram0pmsmonitor1FieldCore1iram0pmsmonitorviolateenMask) != 0
}

// SetCore1iram0pmsmonitorviolateen Set 1 to enable core1 iram0 permission monitor, when core1_iram violated permission, will trigger interrupt
func (r *RegisterCore1iram0pmsmonitor1Type) SetCore1iram0pmsmonitorviolateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1iram0pmsmonitor1FieldCore1iram0pmsmonitorviolateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1iram0pmsmonitor1FieldCore1iram0pmsmonitorviolateenMask)
	}
}

// RegisterCore1iram0pmsmonitor2Type core1 iram0 permission monitor configuration register 2
type RegisterCore1iram0pmsmonitor2Type uint32

func (r *RegisterCore1iram0pmsmonitor2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1iram0pmsmonitor2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1iram0pmsmonitor2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1iram0pmsmonitor2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1iram0pmsmonitor2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1iram0pmsmonitor2FieldCore1iram0pmsmonitorviolateintrShift = 0
	RegisterCore1iram0pmsmonitor2FieldCore1iram0pmsmonitorviolateintrMask  = 0x1
)

// GetCore1iram0pmsmonitorviolateintr recorded core1 iram0 pms monitor interrupt status.
func (r *RegisterCore1iram0pmsmonitor2Type) GetCore1iram0pmsmonitorviolateintr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1iram0pmsmonitor2FieldCore1iram0pmsmonitorviolateintrMask) != 0
}

const (
	RegisterCore1iram0pmsmonitor2FieldCore1iram0pmsmonitorviolatestatuswrShift = 1
	RegisterCore1iram0pmsmonitor2FieldCore1iram0pmsmonitorviolatestatuswrMask  = 0x2
)

// GetCore1iram0pmsmonitorviolatestatuswr recorded core1 iram0 wr status, only if loadstore is 1 have meaning, 1(store), 0(load).
func (r *RegisterCore1iram0pmsmonitor2Type) GetCore1iram0pmsmonitorviolatestatuswr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1iram0pmsmonitor2FieldCore1iram0pmsmonitorviolatestatuswrMask) != 0
}

const (
	RegisterCore1iram0pmsmonitor2FieldCore1iram0pmsmonitorviolatestatusloadstoreShift = 2
	RegisterCore1iram0pmsmonitor2FieldCore1iram0pmsmonitorviolatestatusloadstoreMask  = 0x4
)

// GetCore1iram0pmsmonitorviolatestatusloadstore recorded core1 iram0 loadstore status, indicated the type of operation, 0(fetch), 1(load/store).
func (r *RegisterCore1iram0pmsmonitor2Type) GetCore1iram0pmsmonitorviolatestatusloadstore() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1iram0pmsmonitor2FieldCore1iram0pmsmonitorviolatestatusloadstoreMask) != 0
}

const (
	RegisterCore1iram0pmsmonitor2FieldCore1iram0pmsmonitorviolatestatusworldShift = 3
	RegisterCore1iram0pmsmonitor2FieldCore1iram0pmsmonitorviolatestatusworldMask  = 0x18
)

// GetCore1iram0pmsmonitorviolatestatusworld recorded core1 iram0 world status, 0x01 means world0, 0x10 means world1.
func (r *RegisterCore1iram0pmsmonitor2Type) GetCore1iram0pmsmonitorviolatestatusworld() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1iram0pmsmonitor2FieldCore1iram0pmsmonitorviolatestatusworldMask) >> RegisterCore1iram0pmsmonitor2FieldCore1iram0pmsmonitorviolatestatusworldShift)
}

const (
	RegisterCore1iram0pmsmonitor2FieldCore1iram0pmsmonitorviolatestatusaddrShift = 5
	RegisterCore1iram0pmsmonitor2FieldCore1iram0pmsmonitorviolatestatusaddrMask  = 0x1fffffe0
)

// GetCore1iram0pmsmonitorviolatestatusaddr recorded core1 iram0 address [25:2] status when core1 iram0 violated permission, the real address is 0x40000000+addr*4
func (r *RegisterCore1iram0pmsmonitor2Type) GetCore1iram0pmsmonitorviolatestatusaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1iram0pmsmonitor2FieldCore1iram0pmsmonitorviolatestatusaddrMask) >> RegisterCore1iram0pmsmonitor2FieldCore1iram0pmsmonitorviolatestatusaddrShift)
}

// RegisterCorexdram0pmsconstrain0Type corex dram0 permission configuration register 0
type RegisterCorexdram0pmsconstrain0Type uint32

func (r *RegisterCorexdram0pmsconstrain0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCorexdram0pmsconstrain0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCorexdram0pmsconstrain0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCorexdram0pmsconstrain0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCorexdram0pmsconstrain0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCorexdram0pmsconstrain0FieldCorexdram0pmsconstrainlockShift = 0
	RegisterCorexdram0pmsconstrain0FieldCorexdram0pmsconstrainlockMask  = 0x1
)

// GetCorexdram0pmsconstrainlock Set 1 to lock corex dram0 permission configuration register
func (r *RegisterCorexdram0pmsconstrain0Type) GetCorexdram0pmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCorexdram0pmsconstrain0FieldCorexdram0pmsconstrainlockMask) != 0
}

// SetCorexdram0pmsconstrainlock Set 1 to lock corex dram0 permission configuration register
func (r *RegisterCorexdram0pmsconstrain0Type) SetCorexdram0pmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCorexdram0pmsconstrain0FieldCorexdram0pmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCorexdram0pmsconstrain0FieldCorexdram0pmsconstrainlockMask)
	}
}

// RegisterCorexdram0pmsconstrain1Type corex dram0 permission configuration register 1
type RegisterCorexdram0pmsconstrain1Type uint32

func (r *RegisterCorexdram0pmsconstrain1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCorexdram0pmsconstrain1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCorexdram0pmsconstrain1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCorexdram0pmsconstrain1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCorexdram0pmsconstrain1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms0Shift = 0
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms0Mask  = 0x3
)

// GetCorexdram0pmsconstrainsramworld0pms0 core0/core1's permission of data region0 of SRAM in world0.
func (r *RegisterCorexdram0pmsconstrain1Type) GetCorexdram0pmsconstrainsramworld0pms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms0Mask) >> RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms0Shift)
}

// SetCorexdram0pmsconstrainsramworld0pms0 core0/core1's permission of data region0 of SRAM in world0.
func (r *RegisterCorexdram0pmsconstrain1Type) SetCorexdram0pmsconstrainsramworld0pms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms0Mask)|(uint32(value)<<RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms0Shift))
}

const (
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms1Shift = 2
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms1Mask  = 0xc
)

// GetCorexdram0pmsconstrainsramworld0pms1 core0/core1's permission of data region1 of SRAM in world0.
func (r *RegisterCorexdram0pmsconstrain1Type) GetCorexdram0pmsconstrainsramworld0pms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms1Mask) >> RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms1Shift)
}

// SetCorexdram0pmsconstrainsramworld0pms1 core0/core1's permission of data region1 of SRAM in world0.
func (r *RegisterCorexdram0pmsconstrain1Type) SetCorexdram0pmsconstrainsramworld0pms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms1Mask)|(uint32(value)<<RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms1Shift))
}

const (
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms2Shift = 4
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms2Mask  = 0x30
)

// GetCorexdram0pmsconstrainsramworld0pms2 core0/core1's permission of data region2 of SRAM in world0.
func (r *RegisterCorexdram0pmsconstrain1Type) GetCorexdram0pmsconstrainsramworld0pms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms2Mask) >> RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms2Shift)
}

// SetCorexdram0pmsconstrainsramworld0pms2 core0/core1's permission of data region2 of SRAM in world0.
func (r *RegisterCorexdram0pmsconstrain1Type) SetCorexdram0pmsconstrainsramworld0pms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms2Mask)|(uint32(value)<<RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms2Shift))
}

const (
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms3Shift = 6
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms3Mask  = 0xc0
)

// GetCorexdram0pmsconstrainsramworld0pms3 core0/core1's permission of data region3 of SRAM in world0.
func (r *RegisterCorexdram0pmsconstrain1Type) GetCorexdram0pmsconstrainsramworld0pms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms3Mask) >> RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms3Shift)
}

// SetCorexdram0pmsconstrainsramworld0pms3 core0/core1's permission of data region3 of SRAM in world0.
func (r *RegisterCorexdram0pmsconstrain1Type) SetCorexdram0pmsconstrainsramworld0pms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms3Mask)|(uint32(value)<<RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms3Shift))
}

const (
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0cachedataarraypms0Shift = 8
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0cachedataarraypms0Mask  = 0x300
)

// GetCorexdram0pmsconstrainsramworld0cachedataarraypms0 core0/core1's permission of dcache data sram block0 in world0.
func (r *RegisterCorexdram0pmsconstrain1Type) GetCorexdram0pmsconstrainsramworld0cachedataarraypms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0cachedataarraypms0Mask) >> RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0cachedataarraypms0Shift)
}

// SetCorexdram0pmsconstrainsramworld0cachedataarraypms0 core0/core1's permission of dcache data sram block0 in world0.
func (r *RegisterCorexdram0pmsconstrain1Type) SetCorexdram0pmsconstrainsramworld0cachedataarraypms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0cachedataarraypms0Mask)|(uint32(value)<<RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0cachedataarraypms0Shift))
}

const (
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0cachedataarraypms1Shift = 10
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0cachedataarraypms1Mask  = 0xc00
)

// GetCorexdram0pmsconstrainsramworld0cachedataarraypms1 core0/core1's permission of dcache data sram block1 in world0.
func (r *RegisterCorexdram0pmsconstrain1Type) GetCorexdram0pmsconstrainsramworld0cachedataarraypms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0cachedataarraypms1Mask) >> RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0cachedataarraypms1Shift)
}

// SetCorexdram0pmsconstrainsramworld0cachedataarraypms1 core0/core1's permission of dcache data sram block1 in world0.
func (r *RegisterCorexdram0pmsconstrain1Type) SetCorexdram0pmsconstrainsramworld0cachedataarraypms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0cachedataarraypms1Mask)|(uint32(value)<<RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0cachedataarraypms1Shift))
}

const (
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms0Shift = 12
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms0Mask  = 0x3000
)

// GetCorexdram0pmsconstrainsramworld1pms0 core0/core1's permission of data region0 of SRAM in world1.
func (r *RegisterCorexdram0pmsconstrain1Type) GetCorexdram0pmsconstrainsramworld1pms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms0Mask) >> RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms0Shift)
}

// SetCorexdram0pmsconstrainsramworld1pms0 core0/core1's permission of data region0 of SRAM in world1.
func (r *RegisterCorexdram0pmsconstrain1Type) SetCorexdram0pmsconstrainsramworld1pms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms0Mask)|(uint32(value)<<RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms0Shift))
}

const (
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms1Shift = 14
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms1Mask  = 0xc000
)

// GetCorexdram0pmsconstrainsramworld1pms1 core0/core1's permission of data region1 of SRAM in world1.
func (r *RegisterCorexdram0pmsconstrain1Type) GetCorexdram0pmsconstrainsramworld1pms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms1Mask) >> RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms1Shift)
}

// SetCorexdram0pmsconstrainsramworld1pms1 core0/core1's permission of data region1 of SRAM in world1.
func (r *RegisterCorexdram0pmsconstrain1Type) SetCorexdram0pmsconstrainsramworld1pms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms1Mask)|(uint32(value)<<RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms1Shift))
}

const (
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms2Shift = 16
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms2Mask  = 0x30000
)

// GetCorexdram0pmsconstrainsramworld1pms2 core0/core1's permission of data region2 of SRAM in world1.
func (r *RegisterCorexdram0pmsconstrain1Type) GetCorexdram0pmsconstrainsramworld1pms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms2Mask) >> RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms2Shift)
}

// SetCorexdram0pmsconstrainsramworld1pms2 core0/core1's permission of data region2 of SRAM in world1.
func (r *RegisterCorexdram0pmsconstrain1Type) SetCorexdram0pmsconstrainsramworld1pms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms2Mask)|(uint32(value)<<RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms2Shift))
}

const (
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms3Shift = 18
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms3Mask  = 0xc0000
)

// GetCorexdram0pmsconstrainsramworld1pms3 core0/core1's permission of data region3 of SRAM in world1.
func (r *RegisterCorexdram0pmsconstrain1Type) GetCorexdram0pmsconstrainsramworld1pms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms3Mask) >> RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms3Shift)
}

// SetCorexdram0pmsconstrainsramworld1pms3 core0/core1's permission of data region3 of SRAM in world1.
func (r *RegisterCorexdram0pmsconstrain1Type) SetCorexdram0pmsconstrainsramworld1pms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms3Mask)|(uint32(value)<<RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms3Shift))
}

const (
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1cachedataarraypms0Shift = 20
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1cachedataarraypms0Mask  = 0x300000
)

// GetCorexdram0pmsconstrainsramworld1cachedataarraypms0 core0/core1's permission of dcache data sram block0 in world1.
func (r *RegisterCorexdram0pmsconstrain1Type) GetCorexdram0pmsconstrainsramworld1cachedataarraypms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1cachedataarraypms0Mask) >> RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1cachedataarraypms0Shift)
}

// SetCorexdram0pmsconstrainsramworld1cachedataarraypms0 core0/core1's permission of dcache data sram block0 in world1.
func (r *RegisterCorexdram0pmsconstrain1Type) SetCorexdram0pmsconstrainsramworld1cachedataarraypms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1cachedataarraypms0Mask)|(uint32(value)<<RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1cachedataarraypms0Shift))
}

const (
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1cachedataarraypms1Shift = 22
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1cachedataarraypms1Mask  = 0xc00000
)

// GetCorexdram0pmsconstrainsramworld1cachedataarraypms1 core0/core1's permission of dcache data sram block1 in world1.
func (r *RegisterCorexdram0pmsconstrain1Type) GetCorexdram0pmsconstrainsramworld1cachedataarraypms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1cachedataarraypms1Mask) >> RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1cachedataarraypms1Shift)
}

// SetCorexdram0pmsconstrainsramworld1cachedataarraypms1 core0/core1's permission of dcache data sram block1 in world1.
func (r *RegisterCorexdram0pmsconstrain1Type) SetCorexdram0pmsconstrainsramworld1cachedataarraypms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1cachedataarraypms1Mask)|(uint32(value)<<RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1cachedataarraypms1Shift))
}

const (
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainromworld0pmsShift = 24
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainromworld0pmsMask  = 0x3000000
)

// GetCorexdram0pmsconstrainromworld0pms core0/core1's permission(sotre,load) of rom in world0.
func (r *RegisterCorexdram0pmsconstrain1Type) GetCorexdram0pmsconstrainromworld0pms() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainromworld0pmsMask) >> RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainromworld0pmsShift)
}

// SetCorexdram0pmsconstrainromworld0pms core0/core1's permission(sotre,load) of rom in world0.
func (r *RegisterCorexdram0pmsconstrain1Type) SetCorexdram0pmsconstrainromworld0pms(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainromworld0pmsMask)|(uint32(value)<<RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainromworld0pmsShift))
}

const (
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainromworld1pmsShift = 26
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainromworld1pmsMask  = 0xc000000
)

// GetCorexdram0pmsconstrainromworld1pms core0/core1's permission(sotre,load) of rom in world1.
func (r *RegisterCorexdram0pmsconstrain1Type) GetCorexdram0pmsconstrainromworld1pms() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainromworld1pmsMask) >> RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainromworld1pmsShift)
}

// SetCorexdram0pmsconstrainromworld1pms core0/core1's permission(sotre,load) of rom in world1.
func (r *RegisterCorexdram0pmsconstrain1Type) SetCorexdram0pmsconstrainromworld1pms(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainromworld1pmsMask)|(uint32(value)<<RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainromworld1pmsShift))
}

// RegisterCore0dram0pmsmonitor0Type core0 dram0 permission monitor configuration register 0
type RegisterCore0dram0pmsmonitor0Type uint32

func (r *RegisterCore0dram0pmsmonitor0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0dram0pmsmonitor0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0dram0pmsmonitor0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0dram0pmsmonitor0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0dram0pmsmonitor0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0dram0pmsmonitor0FieldCore0dram0pmsmonitorlockShift = 0
	RegisterCore0dram0pmsmonitor0FieldCore0dram0pmsmonitorlockMask  = 0x1
)

// GetCore0dram0pmsmonitorlock Set 1 to lock core0 dram0 permission monitor configuration register.
func (r *RegisterCore0dram0pmsmonitor0Type) GetCore0dram0pmsmonitorlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0pmsmonitor0FieldCore0dram0pmsmonitorlockMask) != 0
}

// SetCore0dram0pmsmonitorlock Set 1 to lock core0 dram0 permission monitor configuration register.
func (r *RegisterCore0dram0pmsmonitor0Type) SetCore0dram0pmsmonitorlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0dram0pmsmonitor0FieldCore0dram0pmsmonitorlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0dram0pmsmonitor0FieldCore0dram0pmsmonitorlockMask)
	}
}

// RegisterCore0dram0pmsmonitor1Type core0 dram0 permission monitor configuration register 1
type RegisterCore0dram0pmsmonitor1Type uint32

func (r *RegisterCore0dram0pmsmonitor1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0dram0pmsmonitor1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0dram0pmsmonitor1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0dram0pmsmonitor1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0dram0pmsmonitor1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0dram0pmsmonitor1FieldCore0dram0pmsmonitorviolateclrShift = 0
	RegisterCore0dram0pmsmonitor1FieldCore0dram0pmsmonitorviolateclrMask  = 0x1
)

// GetCore0dram0pmsmonitorviolateclr Set 1 to clear core0 dram0 permission monior interrupt.
func (r *RegisterCore0dram0pmsmonitor1Type) GetCore0dram0pmsmonitorviolateclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0pmsmonitor1FieldCore0dram0pmsmonitorviolateclrMask) != 0
}

// SetCore0dram0pmsmonitorviolateclr Set 1 to clear core0 dram0 permission monior interrupt.
func (r *RegisterCore0dram0pmsmonitor1Type) SetCore0dram0pmsmonitorviolateclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0dram0pmsmonitor1FieldCore0dram0pmsmonitorviolateclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0dram0pmsmonitor1FieldCore0dram0pmsmonitorviolateclrMask)
	}
}

const (
	RegisterCore0dram0pmsmonitor1FieldCore0dram0pmsmonitorviolateenShift = 1
	RegisterCore0dram0pmsmonitor1FieldCore0dram0pmsmonitorviolateenMask  = 0x2
)

// GetCore0dram0pmsmonitorviolateen Set 1 to enable core0 dram0 permission monitor interrupt.
func (r *RegisterCore0dram0pmsmonitor1Type) GetCore0dram0pmsmonitorviolateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0pmsmonitor1FieldCore0dram0pmsmonitorviolateenMask) != 0
}

// SetCore0dram0pmsmonitorviolateen Set 1 to enable core0 dram0 permission monitor interrupt.
func (r *RegisterCore0dram0pmsmonitor1Type) SetCore0dram0pmsmonitorviolateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0dram0pmsmonitor1FieldCore0dram0pmsmonitorviolateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0dram0pmsmonitor1FieldCore0dram0pmsmonitorviolateenMask)
	}
}

// RegisterCore0dram0pmsmonitor2Type core0 dram0 permission monitor configuration register 2.
type RegisterCore0dram0pmsmonitor2Type uint32

func (r *RegisterCore0dram0pmsmonitor2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0dram0pmsmonitor2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0dram0pmsmonitor2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0dram0pmsmonitor2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0dram0pmsmonitor2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0dram0pmsmonitor2FieldCore0dram0pmsmonitorviolateintrShift = 0
	RegisterCore0dram0pmsmonitor2FieldCore0dram0pmsmonitorviolateintrMask  = 0x1
)

// GetCore0dram0pmsmonitorviolateintr recorded core0 dram0 permission monitor interrupt status.
func (r *RegisterCore0dram0pmsmonitor2Type) GetCore0dram0pmsmonitorviolateintr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0pmsmonitor2FieldCore0dram0pmsmonitorviolateintrMask) != 0
}

const (
	RegisterCore0dram0pmsmonitor2FieldCore0dram0pmsmonitorviolatestatuslockShift = 1
	RegisterCore0dram0pmsmonitor2FieldCore0dram0pmsmonitorviolatestatuslockMask  = 0x2
)

// GetCore0dram0pmsmonitorviolatestatuslock recorded core0 dram0 lock status, 1 means s32c1i access.
func (r *RegisterCore0dram0pmsmonitor2Type) GetCore0dram0pmsmonitorviolatestatuslock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0pmsmonitor2FieldCore0dram0pmsmonitorviolatestatuslockMask) != 0
}

const (
	RegisterCore0dram0pmsmonitor2FieldCore0dram0pmsmonitorviolatestatusworldShift = 2
	RegisterCore0dram0pmsmonitor2FieldCore0dram0pmsmonitorviolatestatusworldMask  = 0xc
)

// GetCore0dram0pmsmonitorviolatestatusworld recorded core0 dram0 world status, 0x1 means world0, 0x2 means world1.
func (r *RegisterCore0dram0pmsmonitor2Type) GetCore0dram0pmsmonitorviolatestatusworld() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0pmsmonitor2FieldCore0dram0pmsmonitorviolatestatusworldMask) >> RegisterCore0dram0pmsmonitor2FieldCore0dram0pmsmonitorviolatestatusworldShift)
}

const (
	RegisterCore0dram0pmsmonitor2FieldCore0dram0pmsmonitorviolatestatusaddrShift = 4
	RegisterCore0dram0pmsmonitor2FieldCore0dram0pmsmonitorviolatestatusaddrMask  = 0x3fffff0
)

// GetCore0dram0pmsmonitorviolatestatusaddr recorded core0 dram0 address[25:4] status when core0 dram0 violated permission,the real address is 0x3c000000+addr*16
func (r *RegisterCore0dram0pmsmonitor2Type) GetCore0dram0pmsmonitorviolatestatusaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0pmsmonitor2FieldCore0dram0pmsmonitorviolatestatusaddrMask) >> RegisterCore0dram0pmsmonitor2FieldCore0dram0pmsmonitorviolatestatusaddrShift)
}

// RegisterCore0dram0pmsmonitor3Type core0 dram0 permission monitor configuration register 3.
type RegisterCore0dram0pmsmonitor3Type uint32

func (r *RegisterCore0dram0pmsmonitor3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0dram0pmsmonitor3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0dram0pmsmonitor3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0dram0pmsmonitor3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0dram0pmsmonitor3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0dram0pmsmonitor3FieldCore0dram0pmsmonitorviolatestatuswrShift = 0
	RegisterCore0dram0pmsmonitor3FieldCore0dram0pmsmonitorviolatestatuswrMask  = 0x1
)

// GetCore0dram0pmsmonitorviolatestatuswr recorded core0 dram0 wr status, 1 means store, 0 means load.
func (r *RegisterCore0dram0pmsmonitor3Type) GetCore0dram0pmsmonitorviolatestatuswr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0pmsmonitor3FieldCore0dram0pmsmonitorviolatestatuswrMask) != 0
}

const (
	RegisterCore0dram0pmsmonitor3FieldCore0dram0pmsmonitorviolatestatusbyteenShift = 1
	RegisterCore0dram0pmsmonitor3FieldCore0dram0pmsmonitorviolatestatusbyteenMask  = 0x1fffe
)

// GetCore0dram0pmsmonitorviolatestatusbyteen recorded core0 dram0 byteen status.
func (r *RegisterCore0dram0pmsmonitor3Type) GetCore0dram0pmsmonitorviolatestatusbyteen() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0pmsmonitor3FieldCore0dram0pmsmonitorviolatestatusbyteenMask) >> RegisterCore0dram0pmsmonitor3FieldCore0dram0pmsmonitorviolatestatusbyteenShift)
}

// RegisterCore1dram0pmsmonitor0Type core1 dram0 permission monitor configuration register 0
type RegisterCore1dram0pmsmonitor0Type uint32

func (r *RegisterCore1dram0pmsmonitor0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1dram0pmsmonitor0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1dram0pmsmonitor0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1dram0pmsmonitor0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1dram0pmsmonitor0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1dram0pmsmonitor0FieldCore1dram0pmsmonitorlockShift = 0
	RegisterCore1dram0pmsmonitor0FieldCore1dram0pmsmonitorlockMask  = 0x1
)

// GetCore1dram0pmsmonitorlock Set 1 to lock core1 dram0 permission monitor configuration register.
func (r *RegisterCore1dram0pmsmonitor0Type) GetCore1dram0pmsmonitorlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1dram0pmsmonitor0FieldCore1dram0pmsmonitorlockMask) != 0
}

// SetCore1dram0pmsmonitorlock Set 1 to lock core1 dram0 permission monitor configuration register.
func (r *RegisterCore1dram0pmsmonitor0Type) SetCore1dram0pmsmonitorlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1dram0pmsmonitor0FieldCore1dram0pmsmonitorlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1dram0pmsmonitor0FieldCore1dram0pmsmonitorlockMask)
	}
}

// RegisterCore1dram0pmsmonitor1Type core1 dram0 permission monitor configuration register 1
type RegisterCore1dram0pmsmonitor1Type uint32

func (r *RegisterCore1dram0pmsmonitor1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1dram0pmsmonitor1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1dram0pmsmonitor1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1dram0pmsmonitor1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1dram0pmsmonitor1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1dram0pmsmonitor1FieldCore1dram0pmsmonitorviolateclrShift = 0
	RegisterCore1dram0pmsmonitor1FieldCore1dram0pmsmonitorviolateclrMask  = 0x1
)

// GetCore1dram0pmsmonitorviolateclr Set 1 to clear core1 dram0 permission monior interrupt.
func (r *RegisterCore1dram0pmsmonitor1Type) GetCore1dram0pmsmonitorviolateclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1dram0pmsmonitor1FieldCore1dram0pmsmonitorviolateclrMask) != 0
}

// SetCore1dram0pmsmonitorviolateclr Set 1 to clear core1 dram0 permission monior interrupt.
func (r *RegisterCore1dram0pmsmonitor1Type) SetCore1dram0pmsmonitorviolateclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1dram0pmsmonitor1FieldCore1dram0pmsmonitorviolateclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1dram0pmsmonitor1FieldCore1dram0pmsmonitorviolateclrMask)
	}
}

const (
	RegisterCore1dram0pmsmonitor1FieldCore1dram0pmsmonitorviolateenShift = 1
	RegisterCore1dram0pmsmonitor1FieldCore1dram0pmsmonitorviolateenMask  = 0x2
)

// GetCore1dram0pmsmonitorviolateen Set 1 to enable core1 dram0 permission monitor interrupt.
func (r *RegisterCore1dram0pmsmonitor1Type) GetCore1dram0pmsmonitorviolateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1dram0pmsmonitor1FieldCore1dram0pmsmonitorviolateenMask) != 0
}

// SetCore1dram0pmsmonitorviolateen Set 1 to enable core1 dram0 permission monitor interrupt.
func (r *RegisterCore1dram0pmsmonitor1Type) SetCore1dram0pmsmonitorviolateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1dram0pmsmonitor1FieldCore1dram0pmsmonitorviolateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1dram0pmsmonitor1FieldCore1dram0pmsmonitorviolateenMask)
	}
}

// RegisterCore1dram0pmsmonitor2Type core1 dram0 permission monitor configuration register 2.
type RegisterCore1dram0pmsmonitor2Type uint32

func (r *RegisterCore1dram0pmsmonitor2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1dram0pmsmonitor2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1dram0pmsmonitor2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1dram0pmsmonitor2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1dram0pmsmonitor2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1dram0pmsmonitor2FieldCore1dram0pmsmonitorviolateintrShift = 0
	RegisterCore1dram0pmsmonitor2FieldCore1dram0pmsmonitorviolateintrMask  = 0x1
)

// GetCore1dram0pmsmonitorviolateintr recorded core1 dram0 permission monitor interrupt status.
func (r *RegisterCore1dram0pmsmonitor2Type) GetCore1dram0pmsmonitorviolateintr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1dram0pmsmonitor2FieldCore1dram0pmsmonitorviolateintrMask) != 0
}

const (
	RegisterCore1dram0pmsmonitor2FieldCore1dram0pmsmonitorviolatestatuslockShift = 1
	RegisterCore1dram0pmsmonitor2FieldCore1dram0pmsmonitorviolatestatuslockMask  = 0x2
)

// GetCore1dram0pmsmonitorviolatestatuslock recorded core1 dram0 lock status, 1 means s32c1i access.
func (r *RegisterCore1dram0pmsmonitor2Type) GetCore1dram0pmsmonitorviolatestatuslock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1dram0pmsmonitor2FieldCore1dram0pmsmonitorviolatestatuslockMask) != 0
}

const (
	RegisterCore1dram0pmsmonitor2FieldCore1dram0pmsmonitorviolatestatusworldShift = 2
	RegisterCore1dram0pmsmonitor2FieldCore1dram0pmsmonitorviolatestatusworldMask  = 0xc
)

// GetCore1dram0pmsmonitorviolatestatusworld recorded core1 dram0 world status, 0x1 means world0, 0x2 means world1.
func (r *RegisterCore1dram0pmsmonitor2Type) GetCore1dram0pmsmonitorviolatestatusworld() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1dram0pmsmonitor2FieldCore1dram0pmsmonitorviolatestatusworldMask) >> RegisterCore1dram0pmsmonitor2FieldCore1dram0pmsmonitorviolatestatusworldShift)
}

const (
	RegisterCore1dram0pmsmonitor2FieldCore1dram0pmsmonitorviolatestatusaddrShift = 4
	RegisterCore1dram0pmsmonitor2FieldCore1dram0pmsmonitorviolatestatusaddrMask  = 0x3fffff0
)

// GetCore1dram0pmsmonitorviolatestatusaddr recorded core1 dram0 address[25:4] status when core1 dram0 violated permission,the real address is 0x3c000000+addr*16
func (r *RegisterCore1dram0pmsmonitor2Type) GetCore1dram0pmsmonitorviolatestatusaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1dram0pmsmonitor2FieldCore1dram0pmsmonitorviolatestatusaddrMask) >> RegisterCore1dram0pmsmonitor2FieldCore1dram0pmsmonitorviolatestatusaddrShift)
}

// RegisterCore1dram0pmsmonitor3Type core1 dram0 permission monitor configuration register 3.
type RegisterCore1dram0pmsmonitor3Type uint32

func (r *RegisterCore1dram0pmsmonitor3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1dram0pmsmonitor3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1dram0pmsmonitor3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1dram0pmsmonitor3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1dram0pmsmonitor3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1dram0pmsmonitor3FieldCore1dram0pmsmonitorviolatestatuswrShift = 0
	RegisterCore1dram0pmsmonitor3FieldCore1dram0pmsmonitorviolatestatuswrMask  = 0x1
)

// GetCore1dram0pmsmonitorviolatestatuswr recorded core1 dram0 wr status, 1 means store, 0 means load.
func (r *RegisterCore1dram0pmsmonitor3Type) GetCore1dram0pmsmonitorviolatestatuswr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1dram0pmsmonitor3FieldCore1dram0pmsmonitorviolatestatuswrMask) != 0
}

const (
	RegisterCore1dram0pmsmonitor3FieldCore1dram0pmsmonitorviolatestatusbyteenShift = 1
	RegisterCore1dram0pmsmonitor3FieldCore1dram0pmsmonitorviolatestatusbyteenMask  = 0x1fffe
)

// GetCore1dram0pmsmonitorviolatestatusbyteen recorded core1 dram0 byteen status.
func (r *RegisterCore1dram0pmsmonitor3Type) GetCore1dram0pmsmonitorviolatestatusbyteen() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCore1dram0pmsmonitor3FieldCore1dram0pmsmonitorviolatestatusbyteenMask) >> RegisterCore1dram0pmsmonitor3FieldCore1dram0pmsmonitorviolatestatusbyteenShift)
}

// RegisterCore0pifpmsconstrain0Type Core0 access peripherals permission configuration register 0.
type RegisterCore0pifpmsconstrain0Type uint32

func (r *RegisterCore0pifpmsconstrain0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0pifpmsconstrain0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0pifpmsconstrain0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0pifpmsconstrain0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0pifpmsconstrain0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0pifpmsconstrain0FieldCore0pifpmsconstrainlockShift = 0
	RegisterCore0pifpmsconstrain0FieldCore0pifpmsconstrainlockMask  = 0x1
)

// GetCore0pifpmsconstrainlock Set 1 to lock core0 access peripherals permission Configuration Register.
func (r *RegisterCore0pifpmsconstrain0Type) GetCore0pifpmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain0FieldCore0pifpmsconstrainlockMask) != 0
}

// SetCore0pifpmsconstrainlock Set 1 to lock core0 access peripherals permission Configuration Register.
func (r *RegisterCore0pifpmsconstrain0Type) SetCore0pifpmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0pifpmsconstrain0FieldCore0pifpmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain0FieldCore0pifpmsconstrainlockMask)
	}
}

// RegisterCore0pifpmsconstrain1Type Core0 access peripherals permission configuration register 1.
type RegisterCore0pifpmsconstrain1Type uint32

func (r *RegisterCore0pifpmsconstrain1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0pifpmsconstrain1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0pifpmsconstrain1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0pifpmsconstrain1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0pifpmsconstrain1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0uartShift = 0
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0uartMask  = 0x3
)

// GetCore0pifpmsconstrainworld0uart Core0 access uart permission in world0.
func (r *RegisterCore0pifpmsconstrain1Type) GetCore0pifpmsconstrainworld0uart() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0uartMask) >> RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0uartShift)
}

// SetCore0pifpmsconstrainworld0uart Core0 access uart permission in world0.
func (r *RegisterCore0pifpmsconstrain1Type) SetCore0pifpmsconstrainworld0uart(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0uartMask)|(uint32(value)<<RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0uartShift))
}

const (
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0g0spi1Shift = 2
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0g0spi1Mask  = 0xc
)

// GetCore0pifpmsconstrainworld0g0spi1 Core0 access g0spi_1 permission in world0.
func (r *RegisterCore0pifpmsconstrain1Type) GetCore0pifpmsconstrainworld0g0spi1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0g0spi1Mask) >> RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0g0spi1Shift)
}

// SetCore0pifpmsconstrainworld0g0spi1 Core0 access g0spi_1 permission in world0.
func (r *RegisterCore0pifpmsconstrain1Type) SetCore0pifpmsconstrainworld0g0spi1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0g0spi1Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0g0spi1Shift))
}

const (
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0g0spi0Shift = 4
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0g0spi0Mask  = 0x30
)

// GetCore0pifpmsconstrainworld0g0spi0 Core0 access g0spi_0 permission in world0.
func (r *RegisterCore0pifpmsconstrain1Type) GetCore0pifpmsconstrainworld0g0spi0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0g0spi0Mask) >> RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0g0spi0Shift)
}

// SetCore0pifpmsconstrainworld0g0spi0 Core0 access g0spi_0 permission in world0.
func (r *RegisterCore0pifpmsconstrain1Type) SetCore0pifpmsconstrainworld0g0spi0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0g0spi0Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0g0spi0Shift))
}

const (
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0gpioShift = 6
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0gpioMask  = 0xc0
)

// GetCore0pifpmsconstrainworld0gpio Core0 access gpio permission in world0.
func (r *RegisterCore0pifpmsconstrain1Type) GetCore0pifpmsconstrainworld0gpio() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0gpioMask) >> RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0gpioShift)
}

// SetCore0pifpmsconstrainworld0gpio Core0 access gpio permission in world0.
func (r *RegisterCore0pifpmsconstrain1Type) SetCore0pifpmsconstrainworld0gpio(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0gpioMask)|(uint32(value)<<RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0gpioShift))
}

const (
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0fe2Shift = 8
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0fe2Mask  = 0x300
)

// GetCore0pifpmsconstrainworld0fe2 Core0 access fe2 permission in world0.
func (r *RegisterCore0pifpmsconstrain1Type) GetCore0pifpmsconstrainworld0fe2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0fe2Mask) >> RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0fe2Shift)
}

// SetCore0pifpmsconstrainworld0fe2 Core0 access fe2 permission in world0.
func (r *RegisterCore0pifpmsconstrain1Type) SetCore0pifpmsconstrainworld0fe2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0fe2Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0fe2Shift))
}

const (
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0feShift = 10
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0feMask  = 0xc00
)

// GetCore0pifpmsconstrainworld0fe Core0 access fe permission in world0.
func (r *RegisterCore0pifpmsconstrain1Type) GetCore0pifpmsconstrainworld0fe() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0feMask) >> RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0feShift)
}

// SetCore0pifpmsconstrainworld0fe Core0 access fe permission in world0.
func (r *RegisterCore0pifpmsconstrain1Type) SetCore0pifpmsconstrainworld0fe(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0feMask)|(uint32(value)<<RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0feShift))
}

const (
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0rtcShift = 14
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0rtcMask  = 0xc000
)

// GetCore0pifpmsconstrainworld0rtc Core0 access rtc permission in world0.
func (r *RegisterCore0pifpmsconstrain1Type) GetCore0pifpmsconstrainworld0rtc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0rtcMask) >> RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0rtcShift)
}

// SetCore0pifpmsconstrainworld0rtc Core0 access rtc permission in world0.
func (r *RegisterCore0pifpmsconstrain1Type) SetCore0pifpmsconstrainworld0rtc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0rtcMask)|(uint32(value)<<RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0rtcShift))
}

const (
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0iomuxShift = 16
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0iomuxMask  = 0x30000
)

// GetCore0pifpmsconstrainworld0iomux Core0 access io_mux permission in world0.
func (r *RegisterCore0pifpmsconstrain1Type) GetCore0pifpmsconstrainworld0iomux() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0iomuxMask) >> RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0iomuxShift)
}

// SetCore0pifpmsconstrainworld0iomux Core0 access io_mux permission in world0.
func (r *RegisterCore0pifpmsconstrain1Type) SetCore0pifpmsconstrainworld0iomux(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0iomuxMask)|(uint32(value)<<RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0iomuxShift))
}

const (
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0hinfShift = 20
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0hinfMask  = 0x300000
)

// GetCore0pifpmsconstrainworld0hinf Core0 access hinf permission in world0.
func (r *RegisterCore0pifpmsconstrain1Type) GetCore0pifpmsconstrainworld0hinf() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0hinfMask) >> RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0hinfShift)
}

// SetCore0pifpmsconstrainworld0hinf Core0 access hinf permission in world0.
func (r *RegisterCore0pifpmsconstrain1Type) SetCore0pifpmsconstrainworld0hinf(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0hinfMask)|(uint32(value)<<RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0hinfShift))
}

const (
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0miscShift = 24
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0miscMask  = 0x3000000
)

// GetCore0pifpmsconstrainworld0misc Core0 access misc permission in world0.
func (r *RegisterCore0pifpmsconstrain1Type) GetCore0pifpmsconstrainworld0misc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0miscMask) >> RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0miscShift)
}

// SetCore0pifpmsconstrainworld0misc Core0 access misc permission in world0.
func (r *RegisterCore0pifpmsconstrain1Type) SetCore0pifpmsconstrainworld0misc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0miscMask)|(uint32(value)<<RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0miscShift))
}

const (
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0i2cShift = 26
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0i2cMask  = 0xc000000
)

// GetCore0pifpmsconstrainworld0i2c Core0 access i2c permission in world0.
func (r *RegisterCore0pifpmsconstrain1Type) GetCore0pifpmsconstrainworld0i2c() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0i2cMask) >> RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0i2cShift)
}

// SetCore0pifpmsconstrainworld0i2c Core0 access i2c permission in world0.
func (r *RegisterCore0pifpmsconstrain1Type) SetCore0pifpmsconstrainworld0i2c(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0i2cMask)|(uint32(value)<<RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0i2cShift))
}

const (
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0i2s0Shift = 28
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0i2s0Mask  = 0x30000000
)

// GetCore0pifpmsconstrainworld0i2s0 Core0 access i2s0 permission in world0.
func (r *RegisterCore0pifpmsconstrain1Type) GetCore0pifpmsconstrainworld0i2s0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0i2s0Mask) >> RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0i2s0Shift)
}

// SetCore0pifpmsconstrainworld0i2s0 Core0 access i2s0 permission in world0.
func (r *RegisterCore0pifpmsconstrain1Type) SetCore0pifpmsconstrainworld0i2s0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0i2s0Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0i2s0Shift))
}

const (
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0uart1Shift = 30
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0uart1Mask  = 0xc0000000
)

// GetCore0pifpmsconstrainworld0uart1 Core0 access uart1 permission in world0.
func (r *RegisterCore0pifpmsconstrain1Type) GetCore0pifpmsconstrainworld0uart1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0uart1Mask) >> RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0uart1Shift)
}

// SetCore0pifpmsconstrainworld0uart1 Core0 access uart1 permission in world0.
func (r *RegisterCore0pifpmsconstrain1Type) SetCore0pifpmsconstrainworld0uart1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0uart1Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0uart1Shift))
}

// RegisterCore0pifpmsconstrain2Type Core0 access peripherals permission configuration register 2.
type RegisterCore0pifpmsconstrain2Type uint32

func (r *RegisterCore0pifpmsconstrain2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0pifpmsconstrain2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0pifpmsconstrain2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0pifpmsconstrain2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0pifpmsconstrain2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0btShift = 0
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0btMask  = 0x3
)

// GetCore0pifpmsconstrainworld0bt Core0 access bt permission in world0.
func (r *RegisterCore0pifpmsconstrain2Type) GetCore0pifpmsconstrainworld0bt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0btMask) >> RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0btShift)
}

// SetCore0pifpmsconstrainworld0bt Core0 access bt permission in world0.
func (r *RegisterCore0pifpmsconstrain2Type) SetCore0pifpmsconstrainworld0bt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0btMask)|(uint32(value)<<RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0btShift))
}

const (
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0i2cext0Shift = 4
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0i2cext0Mask  = 0x30
)

// GetCore0pifpmsconstrainworld0i2cext0 Core0 access i2c_ext0 permission in world0.
func (r *RegisterCore0pifpmsconstrain2Type) GetCore0pifpmsconstrainworld0i2cext0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0i2cext0Mask) >> RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0i2cext0Shift)
}

// SetCore0pifpmsconstrainworld0i2cext0 Core0 access i2c_ext0 permission in world0.
func (r *RegisterCore0pifpmsconstrain2Type) SetCore0pifpmsconstrainworld0i2cext0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0i2cext0Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0i2cext0Shift))
}

const (
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0uhci0Shift = 6
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0uhci0Mask  = 0xc0
)

// GetCore0pifpmsconstrainworld0uhci0 Core0 access uhci0 permission in world0.
func (r *RegisterCore0pifpmsconstrain2Type) GetCore0pifpmsconstrainworld0uhci0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0uhci0Mask) >> RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0uhci0Shift)
}

// SetCore0pifpmsconstrainworld0uhci0 Core0 access uhci0 permission in world0.
func (r *RegisterCore0pifpmsconstrain2Type) SetCore0pifpmsconstrainworld0uhci0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0uhci0Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0uhci0Shift))
}

const (
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0slchostShift = 8
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0slchostMask  = 0x300
)

// GetCore0pifpmsconstrainworld0slchost Core0 access slchost permission in world0.
func (r *RegisterCore0pifpmsconstrain2Type) GetCore0pifpmsconstrainworld0slchost() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0slchostMask) >> RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0slchostShift)
}

// SetCore0pifpmsconstrainworld0slchost Core0 access slchost permission in world0.
func (r *RegisterCore0pifpmsconstrain2Type) SetCore0pifpmsconstrainworld0slchost(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0slchostMask)|(uint32(value)<<RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0slchostShift))
}

const (
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0rmtShift = 10
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0rmtMask  = 0xc00
)

// GetCore0pifpmsconstrainworld0rmt Core0 access rmt permission in world0.
func (r *RegisterCore0pifpmsconstrain2Type) GetCore0pifpmsconstrainworld0rmt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0rmtMask) >> RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0rmtShift)
}

// SetCore0pifpmsconstrainworld0rmt Core0 access rmt permission in world0.
func (r *RegisterCore0pifpmsconstrain2Type) SetCore0pifpmsconstrainworld0rmt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0rmtMask)|(uint32(value)<<RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0rmtShift))
}

const (
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0pcntShift = 12
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0pcntMask  = 0x3000
)

// GetCore0pifpmsconstrainworld0pcnt Core0 access pcnt permission in world0.
func (r *RegisterCore0pifpmsconstrain2Type) GetCore0pifpmsconstrainworld0pcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0pcntMask) >> RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0pcntShift)
}

// SetCore0pifpmsconstrainworld0pcnt Core0 access pcnt permission in world0.
func (r *RegisterCore0pifpmsconstrain2Type) SetCore0pifpmsconstrainworld0pcnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0pcntMask)|(uint32(value)<<RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0pcntShift))
}

const (
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0slcShift = 14
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0slcMask  = 0xc000
)

// GetCore0pifpmsconstrainworld0slc Core0 access slc permission in world0.
func (r *RegisterCore0pifpmsconstrain2Type) GetCore0pifpmsconstrainworld0slc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0slcMask) >> RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0slcShift)
}

// SetCore0pifpmsconstrainworld0slc Core0 access slc permission in world0.
func (r *RegisterCore0pifpmsconstrain2Type) SetCore0pifpmsconstrainworld0slc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0slcMask)|(uint32(value)<<RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0slcShift))
}

const (
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0ledcShift = 16
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0ledcMask  = 0x30000
)

// GetCore0pifpmsconstrainworld0ledc Core0 access ledc permission in world0.
func (r *RegisterCore0pifpmsconstrain2Type) GetCore0pifpmsconstrainworld0ledc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0ledcMask) >> RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0ledcShift)
}

// SetCore0pifpmsconstrainworld0ledc Core0 access ledc permission in world0.
func (r *RegisterCore0pifpmsconstrain2Type) SetCore0pifpmsconstrainworld0ledc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0ledcMask)|(uint32(value)<<RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0ledcShift))
}

const (
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0backupShift = 18
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0backupMask  = 0xc0000
)

// GetCore0pifpmsconstrainworld0backup Core0 access backup permission in world0.
func (r *RegisterCore0pifpmsconstrain2Type) GetCore0pifpmsconstrainworld0backup() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0backupMask) >> RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0backupShift)
}

// SetCore0pifpmsconstrainworld0backup Core0 access backup permission in world0.
func (r *RegisterCore0pifpmsconstrain2Type) SetCore0pifpmsconstrainworld0backup(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0backupMask)|(uint32(value)<<RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0backupShift))
}

const (
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0bbShift = 22
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0bbMask  = 0xc00000
)

// GetCore0pifpmsconstrainworld0bb Core0 access bb permission in world0.
func (r *RegisterCore0pifpmsconstrain2Type) GetCore0pifpmsconstrainworld0bb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0bbMask) >> RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0bbShift)
}

// SetCore0pifpmsconstrainworld0bb Core0 access bb permission in world0.
func (r *RegisterCore0pifpmsconstrain2Type) SetCore0pifpmsconstrainworld0bb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0bbMask)|(uint32(value)<<RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0bbShift))
}

const (
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0pwm0Shift = 24
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0pwm0Mask  = 0x3000000
)

// GetCore0pifpmsconstrainworld0pwm0 Core0 access pwm0 permission in world0.
func (r *RegisterCore0pifpmsconstrain2Type) GetCore0pifpmsconstrainworld0pwm0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0pwm0Mask) >> RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0pwm0Shift)
}

// SetCore0pifpmsconstrainworld0pwm0 Core0 access pwm0 permission in world0.
func (r *RegisterCore0pifpmsconstrain2Type) SetCore0pifpmsconstrainworld0pwm0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0pwm0Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0pwm0Shift))
}

const (
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0timergroupShift = 26
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0timergroupMask  = 0xc000000
)

// GetCore0pifpmsconstrainworld0timergroup Core0 access timergroup permission in world0.
func (r *RegisterCore0pifpmsconstrain2Type) GetCore0pifpmsconstrainworld0timergroup() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0timergroupMask) >> RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0timergroupShift)
}

// SetCore0pifpmsconstrainworld0timergroup Core0 access timergroup permission in world0.
func (r *RegisterCore0pifpmsconstrain2Type) SetCore0pifpmsconstrainworld0timergroup(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0timergroupMask)|(uint32(value)<<RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0timergroupShift))
}

const (
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0timergroup1Shift = 28
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0timergroup1Mask  = 0x30000000
)

// GetCore0pifpmsconstrainworld0timergroup1 Core0 access timergroup1 permission in world0.
func (r *RegisterCore0pifpmsconstrain2Type) GetCore0pifpmsconstrainworld0timergroup1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0timergroup1Mask) >> RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0timergroup1Shift)
}

// SetCore0pifpmsconstrainworld0timergroup1 Core0 access timergroup1 permission in world0.
func (r *RegisterCore0pifpmsconstrain2Type) SetCore0pifpmsconstrainworld0timergroup1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0timergroup1Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0timergroup1Shift))
}

const (
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0systimerShift = 30
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0systimerMask  = 0xc0000000
)

// GetCore0pifpmsconstrainworld0systimer Core0 access systimer permission in world0.
func (r *RegisterCore0pifpmsconstrain2Type) GetCore0pifpmsconstrainworld0systimer() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0systimerMask) >> RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0systimerShift)
}

// SetCore0pifpmsconstrainworld0systimer Core0 access systimer permission in world0.
func (r *RegisterCore0pifpmsconstrain2Type) SetCore0pifpmsconstrainworld0systimer(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0systimerMask)|(uint32(value)<<RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0systimerShift))
}

// RegisterCore0pifpmsconstrain3Type Core0 access peripherals permission configuration register 3.
type RegisterCore0pifpmsconstrain3Type uint32

func (r *RegisterCore0pifpmsconstrain3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0pifpmsconstrain3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0pifpmsconstrain3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0pifpmsconstrain3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0pifpmsconstrain3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0spi2Shift = 0
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0spi2Mask  = 0x3
)

// GetCore0pifpmsconstrainworld0spi2 Core0 access spi_2 permission in world0.
func (r *RegisterCore0pifpmsconstrain3Type) GetCore0pifpmsconstrainworld0spi2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0spi2Mask) >> RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0spi2Shift)
}

// SetCore0pifpmsconstrainworld0spi2 Core0 access spi_2 permission in world0.
func (r *RegisterCore0pifpmsconstrain3Type) SetCore0pifpmsconstrainworld0spi2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0spi2Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0spi2Shift))
}

const (
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0spi3Shift = 2
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0spi3Mask  = 0xc
)

// GetCore0pifpmsconstrainworld0spi3 Core0 access spi_3 permission in world0.
func (r *RegisterCore0pifpmsconstrain3Type) GetCore0pifpmsconstrainworld0spi3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0spi3Mask) >> RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0spi3Shift)
}

// SetCore0pifpmsconstrainworld0spi3 Core0 access spi_3 permission in world0.
func (r *RegisterCore0pifpmsconstrain3Type) SetCore0pifpmsconstrainworld0spi3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0spi3Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0spi3Shift))
}

const (
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0apbctrlShift = 4
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0apbctrlMask  = 0x30
)

// GetCore0pifpmsconstrainworld0apbctrl Core0 access apb_ctrl permission in world0.
func (r *RegisterCore0pifpmsconstrain3Type) GetCore0pifpmsconstrainworld0apbctrl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0apbctrlMask) >> RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0apbctrlShift)
}

// SetCore0pifpmsconstrainworld0apbctrl Core0 access apb_ctrl permission in world0.
func (r *RegisterCore0pifpmsconstrain3Type) SetCore0pifpmsconstrainworld0apbctrl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0apbctrlMask)|(uint32(value)<<RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0apbctrlShift))
}

const (
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0i2cext1Shift = 6
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0i2cext1Mask  = 0xc0
)

// GetCore0pifpmsconstrainworld0i2cext1 Core0 access i2c_ext1 permission in world0.
func (r *RegisterCore0pifpmsconstrain3Type) GetCore0pifpmsconstrainworld0i2cext1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0i2cext1Mask) >> RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0i2cext1Shift)
}

// SetCore0pifpmsconstrainworld0i2cext1 Core0 access i2c_ext1 permission in world0.
func (r *RegisterCore0pifpmsconstrain3Type) SetCore0pifpmsconstrainworld0i2cext1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0i2cext1Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0i2cext1Shift))
}

const (
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0sdiohostShift = 8
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0sdiohostMask  = 0x300
)

// GetCore0pifpmsconstrainworld0sdiohost Core0 access sdio_host permission in world0.
func (r *RegisterCore0pifpmsconstrain3Type) GetCore0pifpmsconstrainworld0sdiohost() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0sdiohostMask) >> RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0sdiohostShift)
}

// SetCore0pifpmsconstrainworld0sdiohost Core0 access sdio_host permission in world0.
func (r *RegisterCore0pifpmsconstrain3Type) SetCore0pifpmsconstrainworld0sdiohost(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0sdiohostMask)|(uint32(value)<<RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0sdiohostShift))
}

const (
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0canShift = 10
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0canMask  = 0xc00
)

// GetCore0pifpmsconstrainworld0can Core0 access can permission in world0.
func (r *RegisterCore0pifpmsconstrain3Type) GetCore0pifpmsconstrainworld0can() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0canMask) >> RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0canShift)
}

// SetCore0pifpmsconstrainworld0can Core0 access can permission in world0.
func (r *RegisterCore0pifpmsconstrain3Type) SetCore0pifpmsconstrainworld0can(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0canMask)|(uint32(value)<<RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0canShift))
}

const (
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0pwm1Shift = 12
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0pwm1Mask  = 0x3000
)

// GetCore0pifpmsconstrainworld0pwm1 Core0 access pwm1 permission in world0.
func (r *RegisterCore0pifpmsconstrain3Type) GetCore0pifpmsconstrainworld0pwm1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0pwm1Mask) >> RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0pwm1Shift)
}

// SetCore0pifpmsconstrainworld0pwm1 Core0 access pwm1 permission in world0.
func (r *RegisterCore0pifpmsconstrain3Type) SetCore0pifpmsconstrainworld0pwm1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0pwm1Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0pwm1Shift))
}

const (
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0i2s1Shift = 14
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0i2s1Mask  = 0xc000
)

// GetCore0pifpmsconstrainworld0i2s1 Core0 access i2s1 permission in world0.
func (r *RegisterCore0pifpmsconstrain3Type) GetCore0pifpmsconstrainworld0i2s1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0i2s1Mask) >> RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0i2s1Shift)
}

// SetCore0pifpmsconstrainworld0i2s1 Core0 access i2s1 permission in world0.
func (r *RegisterCore0pifpmsconstrain3Type) SetCore0pifpmsconstrainworld0i2s1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0i2s1Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0i2s1Shift))
}

const (
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0uart2Shift = 16
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0uart2Mask  = 0x30000
)

// GetCore0pifpmsconstrainworld0uart2 Core0 access uart2 permission in world0.
func (r *RegisterCore0pifpmsconstrain3Type) GetCore0pifpmsconstrainworld0uart2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0uart2Mask) >> RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0uart2Shift)
}

// SetCore0pifpmsconstrainworld0uart2 Core0 access uart2 permission in world0.
func (r *RegisterCore0pifpmsconstrain3Type) SetCore0pifpmsconstrainworld0uart2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0uart2Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0uart2Shift))
}

const (
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0rwbtShift = 22
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0rwbtMask  = 0xc00000
)

// GetCore0pifpmsconstrainworld0rwbt Core0 access rwbt permission in world0.
func (r *RegisterCore0pifpmsconstrain3Type) GetCore0pifpmsconstrainworld0rwbt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0rwbtMask) >> RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0rwbtShift)
}

// SetCore0pifpmsconstrainworld0rwbt Core0 access rwbt permission in world0.
func (r *RegisterCore0pifpmsconstrain3Type) SetCore0pifpmsconstrainworld0rwbt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0rwbtMask)|(uint32(value)<<RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0rwbtShift))
}

const (
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0wifimacShift = 26
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0wifimacMask  = 0xc000000
)

// GetCore0pifpmsconstrainworld0wifimac Core0 access wifimac permission in world0.
func (r *RegisterCore0pifpmsconstrain3Type) GetCore0pifpmsconstrainworld0wifimac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0wifimacMask) >> RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0wifimacShift)
}

// SetCore0pifpmsconstrainworld0wifimac Core0 access wifimac permission in world0.
func (r *RegisterCore0pifpmsconstrain3Type) SetCore0pifpmsconstrainworld0wifimac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0wifimacMask)|(uint32(value)<<RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0wifimacShift))
}

const (
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0pwrShift = 28
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0pwrMask  = 0x30000000
)

// GetCore0pifpmsconstrainworld0pwr Core0 access pwr permission in world0.
func (r *RegisterCore0pifpmsconstrain3Type) GetCore0pifpmsconstrainworld0pwr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0pwrMask) >> RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0pwrShift)
}

// SetCore0pifpmsconstrainworld0pwr Core0 access pwr permission in world0.
func (r *RegisterCore0pifpmsconstrain3Type) SetCore0pifpmsconstrainworld0pwr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0pwrMask)|(uint32(value)<<RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0pwrShift))
}

// RegisterCore0pifpmsconstrain4Type Core0 access peripherals permission configuration register 4.
type RegisterCore0pifpmsconstrain4Type uint32

func (r *RegisterCore0pifpmsconstrain4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0pifpmsconstrain4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0pifpmsconstrain4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0pifpmsconstrain4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0pifpmsconstrain4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0usbdeviceShift = 0
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0usbdeviceMask  = 0x3
)

// GetCore0pifpmsconstrainworld0usbdevice Core0 access usb_device permission in world0.
func (r *RegisterCore0pifpmsconstrain4Type) GetCore0pifpmsconstrainworld0usbdevice() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0usbdeviceMask) >> RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0usbdeviceShift)
}

// SetCore0pifpmsconstrainworld0usbdevice Core0 access usb_device permission in world0.
func (r *RegisterCore0pifpmsconstrain4Type) SetCore0pifpmsconstrainworld0usbdevice(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0usbdeviceMask)|(uint32(value)<<RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0usbdeviceShift))
}

const (
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0usbwrapShift = 2
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0usbwrapMask  = 0xc
)

// GetCore0pifpmsconstrainworld0usbwrap Core0 access usb_wrap permission in world0.
func (r *RegisterCore0pifpmsconstrain4Type) GetCore0pifpmsconstrainworld0usbwrap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0usbwrapMask) >> RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0usbwrapShift)
}

// SetCore0pifpmsconstrainworld0usbwrap Core0 access usb_wrap permission in world0.
func (r *RegisterCore0pifpmsconstrain4Type) SetCore0pifpmsconstrainworld0usbwrap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0usbwrapMask)|(uint32(value)<<RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0usbwrapShift))
}

const (
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cryptoperiShift = 4
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cryptoperiMask  = 0x30
)

// GetCore0pifpmsconstrainworld0cryptoperi Core0 access crypto_peri permission in world0.
func (r *RegisterCore0pifpmsconstrain4Type) GetCore0pifpmsconstrainworld0cryptoperi() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cryptoperiMask) >> RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cryptoperiShift)
}

// SetCore0pifpmsconstrainworld0cryptoperi Core0 access crypto_peri permission in world0.
func (r *RegisterCore0pifpmsconstrain4Type) SetCore0pifpmsconstrainworld0cryptoperi(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cryptoperiMask)|(uint32(value)<<RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cryptoperiShift))
}

const (
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cryptodmaShift = 6
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cryptodmaMask  = 0xc0
)

// GetCore0pifpmsconstrainworld0cryptodma Core0 access crypto_dma permission in world0.
func (r *RegisterCore0pifpmsconstrain4Type) GetCore0pifpmsconstrainworld0cryptodma() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cryptodmaMask) >> RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cryptodmaShift)
}

// SetCore0pifpmsconstrainworld0cryptodma Core0 access crypto_dma permission in world0.
func (r *RegisterCore0pifpmsconstrain4Type) SetCore0pifpmsconstrainworld0cryptodma(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cryptodmaMask)|(uint32(value)<<RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cryptodmaShift))
}

const (
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0apbadcShift = 8
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0apbadcMask  = 0x300
)

// GetCore0pifpmsconstrainworld0apbadc Core0 access apb_adc permission in world0.
func (r *RegisterCore0pifpmsconstrain4Type) GetCore0pifpmsconstrainworld0apbadc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0apbadcMask) >> RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0apbadcShift)
}

// SetCore0pifpmsconstrainworld0apbadc Core0 access apb_adc permission in world0.
func (r *RegisterCore0pifpmsconstrain4Type) SetCore0pifpmsconstrainworld0apbadc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0apbadcMask)|(uint32(value)<<RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0apbadcShift))
}

const (
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0lcdcamShift = 10
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0lcdcamMask  = 0xc00
)

// GetCore0pifpmsconstrainworld0lcdcam Core0 access lcd_cam permission in world0.
func (r *RegisterCore0pifpmsconstrain4Type) GetCore0pifpmsconstrainworld0lcdcam() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0lcdcamMask) >> RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0lcdcamShift)
}

// SetCore0pifpmsconstrainworld0lcdcam Core0 access lcd_cam permission in world0.
func (r *RegisterCore0pifpmsconstrain4Type) SetCore0pifpmsconstrainworld0lcdcam(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0lcdcamMask)|(uint32(value)<<RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0lcdcamShift))
}

const (
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0btpwrShift = 12
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0btpwrMask  = 0x3000
)

// GetCore0pifpmsconstrainworld0btpwr Core0 access bt_pwr permission in world0.
func (r *RegisterCore0pifpmsconstrain4Type) GetCore0pifpmsconstrainworld0btpwr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0btpwrMask) >> RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0btpwrShift)
}

// SetCore0pifpmsconstrainworld0btpwr Core0 access bt_pwr permission in world0.
func (r *RegisterCore0pifpmsconstrain4Type) SetCore0pifpmsconstrainworld0btpwr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0btpwrMask)|(uint32(value)<<RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0btpwrShift))
}

const (
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0usbShift = 14
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0usbMask  = 0xc000
)

// GetCore0pifpmsconstrainworld0usb Core0 access usb permission in world0.
func (r *RegisterCore0pifpmsconstrain4Type) GetCore0pifpmsconstrainworld0usb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0usbMask) >> RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0usbShift)
}

// SetCore0pifpmsconstrainworld0usb Core0 access usb permission in world0.
func (r *RegisterCore0pifpmsconstrain4Type) SetCore0pifpmsconstrainworld0usb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0usbMask)|(uint32(value)<<RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0usbShift))
}

const (
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0systemShift = 16
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0systemMask  = 0x30000
)

// GetCore0pifpmsconstrainworld0system Core0 access system permission in world0.
func (r *RegisterCore0pifpmsconstrain4Type) GetCore0pifpmsconstrainworld0system() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0systemMask) >> RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0systemShift)
}

// SetCore0pifpmsconstrainworld0system Core0 access system permission in world0.
func (r *RegisterCore0pifpmsconstrain4Type) SetCore0pifpmsconstrainworld0system(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0systemMask)|(uint32(value)<<RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0systemShift))
}

const (
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0sensitiveShift = 18
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0sensitiveMask  = 0xc0000
)

// GetCore0pifpmsconstrainworld0sensitive Core0 access sensitive permission in world0.
func (r *RegisterCore0pifpmsconstrain4Type) GetCore0pifpmsconstrainworld0sensitive() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0sensitiveMask) >> RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0sensitiveShift)
}

// SetCore0pifpmsconstrainworld0sensitive Core0 access sensitive permission in world0.
func (r *RegisterCore0pifpmsconstrain4Type) SetCore0pifpmsconstrainworld0sensitive(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0sensitiveMask)|(uint32(value)<<RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0sensitiveShift))
}

const (
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0interruptShift = 20
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0interruptMask  = 0x300000
)

// GetCore0pifpmsconstrainworld0interrupt Core0 access interrupt permission in world0.
func (r *RegisterCore0pifpmsconstrain4Type) GetCore0pifpmsconstrainworld0interrupt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0interruptMask) >> RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0interruptShift)
}

// SetCore0pifpmsconstrainworld0interrupt Core0 access interrupt permission in world0.
func (r *RegisterCore0pifpmsconstrain4Type) SetCore0pifpmsconstrainworld0interrupt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0interruptMask)|(uint32(value)<<RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0interruptShift))
}

const (
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0dmacopyShift = 22
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0dmacopyMask  = 0xc00000
)

// GetCore0pifpmsconstrainworld0dmacopy Core0 access dma_copy permission in world0.
func (r *RegisterCore0pifpmsconstrain4Type) GetCore0pifpmsconstrainworld0dmacopy() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0dmacopyMask) >> RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0dmacopyShift)
}

// SetCore0pifpmsconstrainworld0dmacopy Core0 access dma_copy permission in world0.
func (r *RegisterCore0pifpmsconstrain4Type) SetCore0pifpmsconstrainworld0dmacopy(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0dmacopyMask)|(uint32(value)<<RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0dmacopyShift))
}

const (
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cacheconfigShift = 24
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cacheconfigMask  = 0x3000000
)

// GetCore0pifpmsconstrainworld0cacheconfig Core0 access cache_config permission in world0.
func (r *RegisterCore0pifpmsconstrain4Type) GetCore0pifpmsconstrainworld0cacheconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cacheconfigMask) >> RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cacheconfigShift)
}

// SetCore0pifpmsconstrainworld0cacheconfig Core0 access cache_config permission in world0.
func (r *RegisterCore0pifpmsconstrain4Type) SetCore0pifpmsconstrainworld0cacheconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cacheconfigMask)|(uint32(value)<<RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cacheconfigShift))
}

const (
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0adShift = 26
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0adMask  = 0xc000000
)

// GetCore0pifpmsconstrainworld0ad Core0 access ad permission in world0.
func (r *RegisterCore0pifpmsconstrain4Type) GetCore0pifpmsconstrainworld0ad() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0adMask) >> RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0adShift)
}

// SetCore0pifpmsconstrainworld0ad Core0 access ad permission in world0.
func (r *RegisterCore0pifpmsconstrain4Type) SetCore0pifpmsconstrainworld0ad(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0adMask)|(uint32(value)<<RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0adShift))
}

const (
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0dioShift = 28
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0dioMask  = 0x30000000
)

// GetCore0pifpmsconstrainworld0dio Core0 access dio permission in world0.
func (r *RegisterCore0pifpmsconstrain4Type) GetCore0pifpmsconstrainworld0dio() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0dioMask) >> RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0dioShift)
}

// SetCore0pifpmsconstrainworld0dio Core0 access dio permission in world0.
func (r *RegisterCore0pifpmsconstrain4Type) SetCore0pifpmsconstrainworld0dio(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0dioMask)|(uint32(value)<<RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0dioShift))
}

const (
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0worldcontrollerShift = 30
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0worldcontrollerMask  = 0xc0000000
)

// GetCore0pifpmsconstrainworld0worldcontroller Core0 access world_controller permission in world0.
func (r *RegisterCore0pifpmsconstrain4Type) GetCore0pifpmsconstrainworld0worldcontroller() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0worldcontrollerMask) >> RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0worldcontrollerShift)
}

// SetCore0pifpmsconstrainworld0worldcontroller Core0 access world_controller permission in world0.
func (r *RegisterCore0pifpmsconstrain4Type) SetCore0pifpmsconstrainworld0worldcontroller(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0worldcontrollerMask)|(uint32(value)<<RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0worldcontrollerShift))
}

// RegisterCore0pifpmsconstrain5Type Core0 access peripherals permission configuration register 5.
type RegisterCore0pifpmsconstrain5Type uint32

func (r *RegisterCore0pifpmsconstrain5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0pifpmsconstrain5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0pifpmsconstrain5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0pifpmsconstrain5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0pifpmsconstrain5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1uartShift = 0
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1uartMask  = 0x3
)

// GetCore0pifpmsconstrainworld1uart Core0 access uart permission in world1.
func (r *RegisterCore0pifpmsconstrain5Type) GetCore0pifpmsconstrainworld1uart() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1uartMask) >> RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1uartShift)
}

// SetCore0pifpmsconstrainworld1uart Core0 access uart permission in world1.
func (r *RegisterCore0pifpmsconstrain5Type) SetCore0pifpmsconstrainworld1uart(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1uartMask)|(uint32(value)<<RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1uartShift))
}

const (
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1g0spi1Shift = 2
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1g0spi1Mask  = 0xc
)

// GetCore0pifpmsconstrainworld1g0spi1 Core0 access g0spi_1 permission in world1.
func (r *RegisterCore0pifpmsconstrain5Type) GetCore0pifpmsconstrainworld1g0spi1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1g0spi1Mask) >> RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1g0spi1Shift)
}

// SetCore0pifpmsconstrainworld1g0spi1 Core0 access g0spi_1 permission in world1.
func (r *RegisterCore0pifpmsconstrain5Type) SetCore0pifpmsconstrainworld1g0spi1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1g0spi1Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1g0spi1Shift))
}

const (
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1g0spi0Shift = 4
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1g0spi0Mask  = 0x30
)

// GetCore0pifpmsconstrainworld1g0spi0 Core0 access g0spi_0 permission in world1.
func (r *RegisterCore0pifpmsconstrain5Type) GetCore0pifpmsconstrainworld1g0spi0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1g0spi0Mask) >> RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1g0spi0Shift)
}

// SetCore0pifpmsconstrainworld1g0spi0 Core0 access g0spi_0 permission in world1.
func (r *RegisterCore0pifpmsconstrain5Type) SetCore0pifpmsconstrainworld1g0spi0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1g0spi0Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1g0spi0Shift))
}

const (
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1gpioShift = 6
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1gpioMask  = 0xc0
)

// GetCore0pifpmsconstrainworld1gpio Core0 access gpio permission in world1.
func (r *RegisterCore0pifpmsconstrain5Type) GetCore0pifpmsconstrainworld1gpio() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1gpioMask) >> RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1gpioShift)
}

// SetCore0pifpmsconstrainworld1gpio Core0 access gpio permission in world1.
func (r *RegisterCore0pifpmsconstrain5Type) SetCore0pifpmsconstrainworld1gpio(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1gpioMask)|(uint32(value)<<RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1gpioShift))
}

const (
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1fe2Shift = 8
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1fe2Mask  = 0x300
)

// GetCore0pifpmsconstrainworld1fe2 Core0 access fe2 permission in world1.
func (r *RegisterCore0pifpmsconstrain5Type) GetCore0pifpmsconstrainworld1fe2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1fe2Mask) >> RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1fe2Shift)
}

// SetCore0pifpmsconstrainworld1fe2 Core0 access fe2 permission in world1.
func (r *RegisterCore0pifpmsconstrain5Type) SetCore0pifpmsconstrainworld1fe2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1fe2Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1fe2Shift))
}

const (
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1feShift = 10
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1feMask  = 0xc00
)

// GetCore0pifpmsconstrainworld1fe Core0 access fe permission in world1.
func (r *RegisterCore0pifpmsconstrain5Type) GetCore0pifpmsconstrainworld1fe() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1feMask) >> RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1feShift)
}

// SetCore0pifpmsconstrainworld1fe Core0 access fe permission in world1.
func (r *RegisterCore0pifpmsconstrain5Type) SetCore0pifpmsconstrainworld1fe(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1feMask)|(uint32(value)<<RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1feShift))
}

const (
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1rtcShift = 14
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1rtcMask  = 0xc000
)

// GetCore0pifpmsconstrainworld1rtc Core0 access rtc permission in world1.
func (r *RegisterCore0pifpmsconstrain5Type) GetCore0pifpmsconstrainworld1rtc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1rtcMask) >> RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1rtcShift)
}

// SetCore0pifpmsconstrainworld1rtc Core0 access rtc permission in world1.
func (r *RegisterCore0pifpmsconstrain5Type) SetCore0pifpmsconstrainworld1rtc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1rtcMask)|(uint32(value)<<RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1rtcShift))
}

const (
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1iomuxShift = 16
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1iomuxMask  = 0x30000
)

// GetCore0pifpmsconstrainworld1iomux Core0 access io_mux permission in world1.
func (r *RegisterCore0pifpmsconstrain5Type) GetCore0pifpmsconstrainworld1iomux() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1iomuxMask) >> RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1iomuxShift)
}

// SetCore0pifpmsconstrainworld1iomux Core0 access io_mux permission in world1.
func (r *RegisterCore0pifpmsconstrain5Type) SetCore0pifpmsconstrainworld1iomux(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1iomuxMask)|(uint32(value)<<RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1iomuxShift))
}

const (
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1hinfShift = 20
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1hinfMask  = 0x300000
)

// GetCore0pifpmsconstrainworld1hinf Core0 access hinf permission in world1.
func (r *RegisterCore0pifpmsconstrain5Type) GetCore0pifpmsconstrainworld1hinf() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1hinfMask) >> RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1hinfShift)
}

// SetCore0pifpmsconstrainworld1hinf Core0 access hinf permission in world1.
func (r *RegisterCore0pifpmsconstrain5Type) SetCore0pifpmsconstrainworld1hinf(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1hinfMask)|(uint32(value)<<RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1hinfShift))
}

const (
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1miscShift = 24
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1miscMask  = 0x3000000
)

// GetCore0pifpmsconstrainworld1misc Core0 access misc permission in world1.
func (r *RegisterCore0pifpmsconstrain5Type) GetCore0pifpmsconstrainworld1misc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1miscMask) >> RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1miscShift)
}

// SetCore0pifpmsconstrainworld1misc Core0 access misc permission in world1.
func (r *RegisterCore0pifpmsconstrain5Type) SetCore0pifpmsconstrainworld1misc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1miscMask)|(uint32(value)<<RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1miscShift))
}

const (
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1i2cShift = 26
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1i2cMask  = 0xc000000
)

// GetCore0pifpmsconstrainworld1i2c Core0 access i2c permission in world1.
func (r *RegisterCore0pifpmsconstrain5Type) GetCore0pifpmsconstrainworld1i2c() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1i2cMask) >> RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1i2cShift)
}

// SetCore0pifpmsconstrainworld1i2c Core0 access i2c permission in world1.
func (r *RegisterCore0pifpmsconstrain5Type) SetCore0pifpmsconstrainworld1i2c(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1i2cMask)|(uint32(value)<<RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1i2cShift))
}

const (
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1i2s0Shift = 28
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1i2s0Mask  = 0x30000000
)

// GetCore0pifpmsconstrainworld1i2s0 Core0 access i2s0 permission in world1.
func (r *RegisterCore0pifpmsconstrain5Type) GetCore0pifpmsconstrainworld1i2s0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1i2s0Mask) >> RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1i2s0Shift)
}

// SetCore0pifpmsconstrainworld1i2s0 Core0 access i2s0 permission in world1.
func (r *RegisterCore0pifpmsconstrain5Type) SetCore0pifpmsconstrainworld1i2s0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1i2s0Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1i2s0Shift))
}

const (
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1uart1Shift = 30
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1uart1Mask  = 0xc0000000
)

// GetCore0pifpmsconstrainworld1uart1 Core0 access uart1 permission in world1.
func (r *RegisterCore0pifpmsconstrain5Type) GetCore0pifpmsconstrainworld1uart1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1uart1Mask) >> RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1uart1Shift)
}

// SetCore0pifpmsconstrainworld1uart1 Core0 access uart1 permission in world1.
func (r *RegisterCore0pifpmsconstrain5Type) SetCore0pifpmsconstrainworld1uart1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1uart1Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1uart1Shift))
}

// RegisterCore0pifpmsconstrain6Type Core0 access peripherals permission configuration register 6.
type RegisterCore0pifpmsconstrain6Type uint32

func (r *RegisterCore0pifpmsconstrain6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0pifpmsconstrain6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0pifpmsconstrain6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0pifpmsconstrain6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0pifpmsconstrain6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1btShift = 0
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1btMask  = 0x3
)

// GetCore0pifpmsconstrainworld1bt Core0 access bt permission in world1.
func (r *RegisterCore0pifpmsconstrain6Type) GetCore0pifpmsconstrainworld1bt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1btMask) >> RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1btShift)
}

// SetCore0pifpmsconstrainworld1bt Core0 access bt permission in world1.
func (r *RegisterCore0pifpmsconstrain6Type) SetCore0pifpmsconstrainworld1bt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1btMask)|(uint32(value)<<RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1btShift))
}

const (
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1i2cext0Shift = 4
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1i2cext0Mask  = 0x30
)

// GetCore0pifpmsconstrainworld1i2cext0 Core0 access i2c_ext0 permission in world1.
func (r *RegisterCore0pifpmsconstrain6Type) GetCore0pifpmsconstrainworld1i2cext0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1i2cext0Mask) >> RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1i2cext0Shift)
}

// SetCore0pifpmsconstrainworld1i2cext0 Core0 access i2c_ext0 permission in world1.
func (r *RegisterCore0pifpmsconstrain6Type) SetCore0pifpmsconstrainworld1i2cext0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1i2cext0Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1i2cext0Shift))
}

const (
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1uhci0Shift = 6
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1uhci0Mask  = 0xc0
)

// GetCore0pifpmsconstrainworld1uhci0 Core0 access uhci0 permission in world1.
func (r *RegisterCore0pifpmsconstrain6Type) GetCore0pifpmsconstrainworld1uhci0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1uhci0Mask) >> RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1uhci0Shift)
}

// SetCore0pifpmsconstrainworld1uhci0 Core0 access uhci0 permission in world1.
func (r *RegisterCore0pifpmsconstrain6Type) SetCore0pifpmsconstrainworld1uhci0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1uhci0Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1uhci0Shift))
}

const (
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1slchostShift = 8
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1slchostMask  = 0x300
)

// GetCore0pifpmsconstrainworld1slchost Core0 access slchost permission in world1.
func (r *RegisterCore0pifpmsconstrain6Type) GetCore0pifpmsconstrainworld1slchost() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1slchostMask) >> RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1slchostShift)
}

// SetCore0pifpmsconstrainworld1slchost Core0 access slchost permission in world1.
func (r *RegisterCore0pifpmsconstrain6Type) SetCore0pifpmsconstrainworld1slchost(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1slchostMask)|(uint32(value)<<RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1slchostShift))
}

const (
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1rmtShift = 10
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1rmtMask  = 0xc00
)

// GetCore0pifpmsconstrainworld1rmt Core0 access rmt permission in world1.
func (r *RegisterCore0pifpmsconstrain6Type) GetCore0pifpmsconstrainworld1rmt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1rmtMask) >> RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1rmtShift)
}

// SetCore0pifpmsconstrainworld1rmt Core0 access rmt permission in world1.
func (r *RegisterCore0pifpmsconstrain6Type) SetCore0pifpmsconstrainworld1rmt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1rmtMask)|(uint32(value)<<RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1rmtShift))
}

const (
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1pcntShift = 12
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1pcntMask  = 0x3000
)

// GetCore0pifpmsconstrainworld1pcnt Core0 access pcnt permission in world1.
func (r *RegisterCore0pifpmsconstrain6Type) GetCore0pifpmsconstrainworld1pcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1pcntMask) >> RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1pcntShift)
}

// SetCore0pifpmsconstrainworld1pcnt Core0 access pcnt permission in world1.
func (r *RegisterCore0pifpmsconstrain6Type) SetCore0pifpmsconstrainworld1pcnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1pcntMask)|(uint32(value)<<RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1pcntShift))
}

const (
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1slcShift = 14
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1slcMask  = 0xc000
)

// GetCore0pifpmsconstrainworld1slc Core0 access slc permission in world1.
func (r *RegisterCore0pifpmsconstrain6Type) GetCore0pifpmsconstrainworld1slc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1slcMask) >> RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1slcShift)
}

// SetCore0pifpmsconstrainworld1slc Core0 access slc permission in world1.
func (r *RegisterCore0pifpmsconstrain6Type) SetCore0pifpmsconstrainworld1slc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1slcMask)|(uint32(value)<<RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1slcShift))
}

const (
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1ledcShift = 16
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1ledcMask  = 0x30000
)

// GetCore0pifpmsconstrainworld1ledc Core0 access ledc permission in world1.
func (r *RegisterCore0pifpmsconstrain6Type) GetCore0pifpmsconstrainworld1ledc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1ledcMask) >> RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1ledcShift)
}

// SetCore0pifpmsconstrainworld1ledc Core0 access ledc permission in world1.
func (r *RegisterCore0pifpmsconstrain6Type) SetCore0pifpmsconstrainworld1ledc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1ledcMask)|(uint32(value)<<RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1ledcShift))
}

const (
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1backupShift = 18
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1backupMask  = 0xc0000
)

// GetCore0pifpmsconstrainworld1backup Core0 access backup permission in world1.
func (r *RegisterCore0pifpmsconstrain6Type) GetCore0pifpmsconstrainworld1backup() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1backupMask) >> RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1backupShift)
}

// SetCore0pifpmsconstrainworld1backup Core0 access backup permission in world1.
func (r *RegisterCore0pifpmsconstrain6Type) SetCore0pifpmsconstrainworld1backup(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1backupMask)|(uint32(value)<<RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1backupShift))
}

const (
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1bbShift = 22
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1bbMask  = 0xc00000
)

// GetCore0pifpmsconstrainworld1bb Core0 access bb permission in world1.
func (r *RegisterCore0pifpmsconstrain6Type) GetCore0pifpmsconstrainworld1bb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1bbMask) >> RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1bbShift)
}

// SetCore0pifpmsconstrainworld1bb Core0 access bb permission in world1.
func (r *RegisterCore0pifpmsconstrain6Type) SetCore0pifpmsconstrainworld1bb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1bbMask)|(uint32(value)<<RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1bbShift))
}

const (
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1pwm0Shift = 24
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1pwm0Mask  = 0x3000000
)

// GetCore0pifpmsconstrainworld1pwm0 Core0 access pwm0 permission in world1.
func (r *RegisterCore0pifpmsconstrain6Type) GetCore0pifpmsconstrainworld1pwm0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1pwm0Mask) >> RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1pwm0Shift)
}

// SetCore0pifpmsconstrainworld1pwm0 Core0 access pwm0 permission in world1.
func (r *RegisterCore0pifpmsconstrain6Type) SetCore0pifpmsconstrainworld1pwm0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1pwm0Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1pwm0Shift))
}

const (
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1timergroupShift = 26
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1timergroupMask  = 0xc000000
)

// GetCore0pifpmsconstrainworld1timergroup Core0 access timergroup permission in world1.
func (r *RegisterCore0pifpmsconstrain6Type) GetCore0pifpmsconstrainworld1timergroup() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1timergroupMask) >> RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1timergroupShift)
}

// SetCore0pifpmsconstrainworld1timergroup Core0 access timergroup permission in world1.
func (r *RegisterCore0pifpmsconstrain6Type) SetCore0pifpmsconstrainworld1timergroup(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1timergroupMask)|(uint32(value)<<RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1timergroupShift))
}

const (
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1timergroup1Shift = 28
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1timergroup1Mask  = 0x30000000
)

// GetCore0pifpmsconstrainworld1timergroup1 Core0 access timergroup1 permission in world1.
func (r *RegisterCore0pifpmsconstrain6Type) GetCore0pifpmsconstrainworld1timergroup1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1timergroup1Mask) >> RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1timergroup1Shift)
}

// SetCore0pifpmsconstrainworld1timergroup1 Core0 access timergroup1 permission in world1.
func (r *RegisterCore0pifpmsconstrain6Type) SetCore0pifpmsconstrainworld1timergroup1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1timergroup1Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1timergroup1Shift))
}

const (
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1systimerShift = 30
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1systimerMask  = 0xc0000000
)

// GetCore0pifpmsconstrainworld1systimer Core0 access systimer permission in world1.
func (r *RegisterCore0pifpmsconstrain6Type) GetCore0pifpmsconstrainworld1systimer() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1systimerMask) >> RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1systimerShift)
}

// SetCore0pifpmsconstrainworld1systimer Core0 access systimer permission in world1.
func (r *RegisterCore0pifpmsconstrain6Type) SetCore0pifpmsconstrainworld1systimer(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1systimerMask)|(uint32(value)<<RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1systimerShift))
}

// RegisterCore0pifpmsconstrain7Type Core0 access peripherals permission configuration register 7.
type RegisterCore0pifpmsconstrain7Type uint32

func (r *RegisterCore0pifpmsconstrain7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0pifpmsconstrain7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0pifpmsconstrain7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0pifpmsconstrain7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0pifpmsconstrain7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1spi2Shift = 0
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1spi2Mask  = 0x3
)

// GetCore0pifpmsconstrainworld1spi2 Core0 access spi_2 permission in world1.
func (r *RegisterCore0pifpmsconstrain7Type) GetCore0pifpmsconstrainworld1spi2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1spi2Mask) >> RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1spi2Shift)
}

// SetCore0pifpmsconstrainworld1spi2 Core0 access spi_2 permission in world1.
func (r *RegisterCore0pifpmsconstrain7Type) SetCore0pifpmsconstrainworld1spi2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1spi2Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1spi2Shift))
}

const (
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1spi3Shift = 2
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1spi3Mask  = 0xc
)

// GetCore0pifpmsconstrainworld1spi3 Core0 access spi_3 permission in world1.
func (r *RegisterCore0pifpmsconstrain7Type) GetCore0pifpmsconstrainworld1spi3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1spi3Mask) >> RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1spi3Shift)
}

// SetCore0pifpmsconstrainworld1spi3 Core0 access spi_3 permission in world1.
func (r *RegisterCore0pifpmsconstrain7Type) SetCore0pifpmsconstrainworld1spi3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1spi3Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1spi3Shift))
}

const (
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1apbctrlShift = 4
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1apbctrlMask  = 0x30
)

// GetCore0pifpmsconstrainworld1apbctrl Core0 access apb_ctrl permission in world1.
func (r *RegisterCore0pifpmsconstrain7Type) GetCore0pifpmsconstrainworld1apbctrl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1apbctrlMask) >> RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1apbctrlShift)
}

// SetCore0pifpmsconstrainworld1apbctrl Core0 access apb_ctrl permission in world1.
func (r *RegisterCore0pifpmsconstrain7Type) SetCore0pifpmsconstrainworld1apbctrl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1apbctrlMask)|(uint32(value)<<RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1apbctrlShift))
}

const (
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1i2cext1Shift = 6
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1i2cext1Mask  = 0xc0
)

// GetCore0pifpmsconstrainworld1i2cext1 Core0 access i2c_ext1 permission in world1.
func (r *RegisterCore0pifpmsconstrain7Type) GetCore0pifpmsconstrainworld1i2cext1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1i2cext1Mask) >> RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1i2cext1Shift)
}

// SetCore0pifpmsconstrainworld1i2cext1 Core0 access i2c_ext1 permission in world1.
func (r *RegisterCore0pifpmsconstrain7Type) SetCore0pifpmsconstrainworld1i2cext1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1i2cext1Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1i2cext1Shift))
}

const (
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1sdiohostShift = 8
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1sdiohostMask  = 0x300
)

// GetCore0pifpmsconstrainworld1sdiohost Core0 access sdio_host permission in world1.
func (r *RegisterCore0pifpmsconstrain7Type) GetCore0pifpmsconstrainworld1sdiohost() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1sdiohostMask) >> RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1sdiohostShift)
}

// SetCore0pifpmsconstrainworld1sdiohost Core0 access sdio_host permission in world1.
func (r *RegisterCore0pifpmsconstrain7Type) SetCore0pifpmsconstrainworld1sdiohost(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1sdiohostMask)|(uint32(value)<<RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1sdiohostShift))
}

const (
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1canShift = 10
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1canMask  = 0xc00
)

// GetCore0pifpmsconstrainworld1can Core0 access can permission in world1.
func (r *RegisterCore0pifpmsconstrain7Type) GetCore0pifpmsconstrainworld1can() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1canMask) >> RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1canShift)
}

// SetCore0pifpmsconstrainworld1can Core0 access can permission in world1.
func (r *RegisterCore0pifpmsconstrain7Type) SetCore0pifpmsconstrainworld1can(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1canMask)|(uint32(value)<<RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1canShift))
}

const (
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1pwm1Shift = 12
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1pwm1Mask  = 0x3000
)

// GetCore0pifpmsconstrainworld1pwm1 Core0 access pwm1 permission in world1.
func (r *RegisterCore0pifpmsconstrain7Type) GetCore0pifpmsconstrainworld1pwm1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1pwm1Mask) >> RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1pwm1Shift)
}

// SetCore0pifpmsconstrainworld1pwm1 Core0 access pwm1 permission in world1.
func (r *RegisterCore0pifpmsconstrain7Type) SetCore0pifpmsconstrainworld1pwm1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1pwm1Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1pwm1Shift))
}

const (
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1i2s1Shift = 14
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1i2s1Mask  = 0xc000
)

// GetCore0pifpmsconstrainworld1i2s1 Core0 access i2s1 permission in world1.
func (r *RegisterCore0pifpmsconstrain7Type) GetCore0pifpmsconstrainworld1i2s1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1i2s1Mask) >> RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1i2s1Shift)
}

// SetCore0pifpmsconstrainworld1i2s1 Core0 access i2s1 permission in world1.
func (r *RegisterCore0pifpmsconstrain7Type) SetCore0pifpmsconstrainworld1i2s1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1i2s1Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1i2s1Shift))
}

const (
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1uart2Shift = 16
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1uart2Mask  = 0x30000
)

// GetCore0pifpmsconstrainworld1uart2 Core0 access uart2 permission in world1.
func (r *RegisterCore0pifpmsconstrain7Type) GetCore0pifpmsconstrainworld1uart2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1uart2Mask) >> RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1uart2Shift)
}

// SetCore0pifpmsconstrainworld1uart2 Core0 access uart2 permission in world1.
func (r *RegisterCore0pifpmsconstrain7Type) SetCore0pifpmsconstrainworld1uart2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1uart2Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1uart2Shift))
}

const (
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1rwbtShift = 22
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1rwbtMask  = 0xc00000
)

// GetCore0pifpmsconstrainworld1rwbt Core0 access rwbt permission in world1.
func (r *RegisterCore0pifpmsconstrain7Type) GetCore0pifpmsconstrainworld1rwbt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1rwbtMask) >> RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1rwbtShift)
}

// SetCore0pifpmsconstrainworld1rwbt Core0 access rwbt permission in world1.
func (r *RegisterCore0pifpmsconstrain7Type) SetCore0pifpmsconstrainworld1rwbt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1rwbtMask)|(uint32(value)<<RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1rwbtShift))
}

const (
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1wifimacShift = 26
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1wifimacMask  = 0xc000000
)

// GetCore0pifpmsconstrainworld1wifimac Core0 access wifimac permission in world1.
func (r *RegisterCore0pifpmsconstrain7Type) GetCore0pifpmsconstrainworld1wifimac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1wifimacMask) >> RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1wifimacShift)
}

// SetCore0pifpmsconstrainworld1wifimac Core0 access wifimac permission in world1.
func (r *RegisterCore0pifpmsconstrain7Type) SetCore0pifpmsconstrainworld1wifimac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1wifimacMask)|(uint32(value)<<RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1wifimacShift))
}

const (
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1pwrShift = 28
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1pwrMask  = 0x30000000
)

// GetCore0pifpmsconstrainworld1pwr Core0 access pwr permission in world1.
func (r *RegisterCore0pifpmsconstrain7Type) GetCore0pifpmsconstrainworld1pwr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1pwrMask) >> RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1pwrShift)
}

// SetCore0pifpmsconstrainworld1pwr Core0 access pwr permission in world1.
func (r *RegisterCore0pifpmsconstrain7Type) SetCore0pifpmsconstrainworld1pwr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1pwrMask)|(uint32(value)<<RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1pwrShift))
}

// RegisterCore0pifpmsconstrain8Type Core0 access peripherals permission configuration register 8.
type RegisterCore0pifpmsconstrain8Type uint32

func (r *RegisterCore0pifpmsconstrain8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0pifpmsconstrain8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0pifpmsconstrain8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0pifpmsconstrain8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0pifpmsconstrain8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1usbdeviceShift = 0
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1usbdeviceMask  = 0x3
)

// GetCore0pifpmsconstrainworld1usbdevice Core0 access usb_device permission in world1.
func (r *RegisterCore0pifpmsconstrain8Type) GetCore0pifpmsconstrainworld1usbdevice() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1usbdeviceMask) >> RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1usbdeviceShift)
}

// SetCore0pifpmsconstrainworld1usbdevice Core0 access usb_device permission in world1.
func (r *RegisterCore0pifpmsconstrain8Type) SetCore0pifpmsconstrainworld1usbdevice(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1usbdeviceMask)|(uint32(value)<<RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1usbdeviceShift))
}

const (
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1usbwrapShift = 2
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1usbwrapMask  = 0xc
)

// GetCore0pifpmsconstrainworld1usbwrap Core0 access usb_wrap permission in world1.
func (r *RegisterCore0pifpmsconstrain8Type) GetCore0pifpmsconstrainworld1usbwrap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1usbwrapMask) >> RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1usbwrapShift)
}

// SetCore0pifpmsconstrainworld1usbwrap Core0 access usb_wrap permission in world1.
func (r *RegisterCore0pifpmsconstrain8Type) SetCore0pifpmsconstrainworld1usbwrap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1usbwrapMask)|(uint32(value)<<RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1usbwrapShift))
}

const (
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cryptoperiShift = 4
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cryptoperiMask  = 0x30
)

// GetCore0pifpmsconstrainworld1cryptoperi Core0 access crypto_peri permission in world1.
func (r *RegisterCore0pifpmsconstrain8Type) GetCore0pifpmsconstrainworld1cryptoperi() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cryptoperiMask) >> RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cryptoperiShift)
}

// SetCore0pifpmsconstrainworld1cryptoperi Core0 access crypto_peri permission in world1.
func (r *RegisterCore0pifpmsconstrain8Type) SetCore0pifpmsconstrainworld1cryptoperi(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cryptoperiMask)|(uint32(value)<<RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cryptoperiShift))
}

const (
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cryptodmaShift = 6
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cryptodmaMask  = 0xc0
)

// GetCore0pifpmsconstrainworld1cryptodma Core0 access crypto_dma permission in world1.
func (r *RegisterCore0pifpmsconstrain8Type) GetCore0pifpmsconstrainworld1cryptodma() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cryptodmaMask) >> RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cryptodmaShift)
}

// SetCore0pifpmsconstrainworld1cryptodma Core0 access crypto_dma permission in world1.
func (r *RegisterCore0pifpmsconstrain8Type) SetCore0pifpmsconstrainworld1cryptodma(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cryptodmaMask)|(uint32(value)<<RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cryptodmaShift))
}

const (
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1apbadcShift = 8
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1apbadcMask  = 0x300
)

// GetCore0pifpmsconstrainworld1apbadc Core0 access apb_adc permission in world1.
func (r *RegisterCore0pifpmsconstrain8Type) GetCore0pifpmsconstrainworld1apbadc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1apbadcMask) >> RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1apbadcShift)
}

// SetCore0pifpmsconstrainworld1apbadc Core0 access apb_adc permission in world1.
func (r *RegisterCore0pifpmsconstrain8Type) SetCore0pifpmsconstrainworld1apbadc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1apbadcMask)|(uint32(value)<<RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1apbadcShift))
}

const (
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1lcdcamShift = 10
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1lcdcamMask  = 0xc00
)

// GetCore0pifpmsconstrainworld1lcdcam Core0 access lcd_cam permission in world1.
func (r *RegisterCore0pifpmsconstrain8Type) GetCore0pifpmsconstrainworld1lcdcam() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1lcdcamMask) >> RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1lcdcamShift)
}

// SetCore0pifpmsconstrainworld1lcdcam Core0 access lcd_cam permission in world1.
func (r *RegisterCore0pifpmsconstrain8Type) SetCore0pifpmsconstrainworld1lcdcam(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1lcdcamMask)|(uint32(value)<<RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1lcdcamShift))
}

const (
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1btpwrShift = 12
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1btpwrMask  = 0x3000
)

// GetCore0pifpmsconstrainworld1btpwr Core0 access bt_pwr permission in world1.
func (r *RegisterCore0pifpmsconstrain8Type) GetCore0pifpmsconstrainworld1btpwr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1btpwrMask) >> RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1btpwrShift)
}

// SetCore0pifpmsconstrainworld1btpwr Core0 access bt_pwr permission in world1.
func (r *RegisterCore0pifpmsconstrain8Type) SetCore0pifpmsconstrainworld1btpwr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1btpwrMask)|(uint32(value)<<RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1btpwrShift))
}

const (
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1usbShift = 14
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1usbMask  = 0xc000
)

// GetCore0pifpmsconstrainworld1usb Core0 access usb permission in world1.
func (r *RegisterCore0pifpmsconstrain8Type) GetCore0pifpmsconstrainworld1usb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1usbMask) >> RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1usbShift)
}

// SetCore0pifpmsconstrainworld1usb Core0 access usb permission in world1.
func (r *RegisterCore0pifpmsconstrain8Type) SetCore0pifpmsconstrainworld1usb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1usbMask)|(uint32(value)<<RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1usbShift))
}

const (
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1systemShift = 16
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1systemMask  = 0x30000
)

// GetCore0pifpmsconstrainworld1system Core0 access system permission in world1.
func (r *RegisterCore0pifpmsconstrain8Type) GetCore0pifpmsconstrainworld1system() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1systemMask) >> RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1systemShift)
}

// SetCore0pifpmsconstrainworld1system Core0 access system permission in world1.
func (r *RegisterCore0pifpmsconstrain8Type) SetCore0pifpmsconstrainworld1system(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1systemMask)|(uint32(value)<<RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1systemShift))
}

const (
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1sensitiveShift = 18
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1sensitiveMask  = 0xc0000
)

// GetCore0pifpmsconstrainworld1sensitive Core0 access sensitive permission in world1.
func (r *RegisterCore0pifpmsconstrain8Type) GetCore0pifpmsconstrainworld1sensitive() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1sensitiveMask) >> RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1sensitiveShift)
}

// SetCore0pifpmsconstrainworld1sensitive Core0 access sensitive permission in world1.
func (r *RegisterCore0pifpmsconstrain8Type) SetCore0pifpmsconstrainworld1sensitive(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1sensitiveMask)|(uint32(value)<<RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1sensitiveShift))
}

const (
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1interruptShift = 20
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1interruptMask  = 0x300000
)

// GetCore0pifpmsconstrainworld1interrupt Core0 access interrupt permission in world1.
func (r *RegisterCore0pifpmsconstrain8Type) GetCore0pifpmsconstrainworld1interrupt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1interruptMask) >> RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1interruptShift)
}

// SetCore0pifpmsconstrainworld1interrupt Core0 access interrupt permission in world1.
func (r *RegisterCore0pifpmsconstrain8Type) SetCore0pifpmsconstrainworld1interrupt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1interruptMask)|(uint32(value)<<RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1interruptShift))
}

const (
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1dmacopyShift = 22
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1dmacopyMask  = 0xc00000
)

// GetCore0pifpmsconstrainworld1dmacopy Core0 access dma_copy permission in world1.
func (r *RegisterCore0pifpmsconstrain8Type) GetCore0pifpmsconstrainworld1dmacopy() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1dmacopyMask) >> RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1dmacopyShift)
}

// SetCore0pifpmsconstrainworld1dmacopy Core0 access dma_copy permission in world1.
func (r *RegisterCore0pifpmsconstrain8Type) SetCore0pifpmsconstrainworld1dmacopy(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1dmacopyMask)|(uint32(value)<<RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1dmacopyShift))
}

const (
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cacheconfigShift = 24
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cacheconfigMask  = 0x3000000
)

// GetCore0pifpmsconstrainworld1cacheconfig Core0 access cache_config permission in world1.
func (r *RegisterCore0pifpmsconstrain8Type) GetCore0pifpmsconstrainworld1cacheconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cacheconfigMask) >> RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cacheconfigShift)
}

// SetCore0pifpmsconstrainworld1cacheconfig Core0 access cache_config permission in world1.
func (r *RegisterCore0pifpmsconstrain8Type) SetCore0pifpmsconstrainworld1cacheconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cacheconfigMask)|(uint32(value)<<RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cacheconfigShift))
}

const (
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1adShift = 26
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1adMask  = 0xc000000
)

// GetCore0pifpmsconstrainworld1ad Core0 access ad permission in world1.
func (r *RegisterCore0pifpmsconstrain8Type) GetCore0pifpmsconstrainworld1ad() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1adMask) >> RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1adShift)
}

// SetCore0pifpmsconstrainworld1ad Core0 access ad permission in world1.
func (r *RegisterCore0pifpmsconstrain8Type) SetCore0pifpmsconstrainworld1ad(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1adMask)|(uint32(value)<<RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1adShift))
}

const (
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1dioShift = 28
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1dioMask  = 0x30000000
)

// GetCore0pifpmsconstrainworld1dio Core0 access dio permission in world1.
func (r *RegisterCore0pifpmsconstrain8Type) GetCore0pifpmsconstrainworld1dio() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1dioMask) >> RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1dioShift)
}

// SetCore0pifpmsconstrainworld1dio Core0 access dio permission in world1.
func (r *RegisterCore0pifpmsconstrain8Type) SetCore0pifpmsconstrainworld1dio(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1dioMask)|(uint32(value)<<RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1dioShift))
}

const (
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1worldcontrollerShift = 30
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1worldcontrollerMask  = 0xc0000000
)

// GetCore0pifpmsconstrainworld1worldcontroller Core0 access world_controller permission in world1.
func (r *RegisterCore0pifpmsconstrain8Type) GetCore0pifpmsconstrainworld1worldcontroller() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1worldcontrollerMask) >> RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1worldcontrollerShift)
}

// SetCore0pifpmsconstrainworld1worldcontroller Core0 access world_controller permission in world1.
func (r *RegisterCore0pifpmsconstrain8Type) SetCore0pifpmsconstrainworld1worldcontroller(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1worldcontrollerMask)|(uint32(value)<<RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1worldcontrollerShift))
}

// RegisterCore0pifpmsconstrain9Type Core0 access peripherals permission configuration register 9.
type RegisterCore0pifpmsconstrain9Type uint32

func (r *RegisterCore0pifpmsconstrain9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0pifpmsconstrain9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0pifpmsconstrain9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0pifpmsconstrain9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0pifpmsconstrain9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0pifpmsconstrain9FieldCore0pifpmsconstrainrtcfastspltaddrworld0Shift = 0
	RegisterCore0pifpmsconstrain9FieldCore0pifpmsconstrainrtcfastspltaddrworld0Mask  = 0x7ff
)

// GetCore0pifpmsconstrainrtcfastspltaddrworld0 RTCFast memory split address in world 0 for core0.
func (r *RegisterCore0pifpmsconstrain9Type) GetCore0pifpmsconstrainrtcfastspltaddrworld0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain9FieldCore0pifpmsconstrainrtcfastspltaddrworld0Mask) >> RegisterCore0pifpmsconstrain9FieldCore0pifpmsconstrainrtcfastspltaddrworld0Shift)
}

// SetCore0pifpmsconstrainrtcfastspltaddrworld0 RTCFast memory split address in world 0 for core0.
func (r *RegisterCore0pifpmsconstrain9Type) SetCore0pifpmsconstrainrtcfastspltaddrworld0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain9FieldCore0pifpmsconstrainrtcfastspltaddrworld0Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain9FieldCore0pifpmsconstrainrtcfastspltaddrworld0Shift))
}

const (
	RegisterCore0pifpmsconstrain9FieldCore0pifpmsconstrainrtcfastspltaddrworld1Shift = 11
	RegisterCore0pifpmsconstrain9FieldCore0pifpmsconstrainrtcfastspltaddrworld1Mask  = 0x3ff800
)

// GetCore0pifpmsconstrainrtcfastspltaddrworld1 RTCFast memory split address in world 1 for core0.
func (r *RegisterCore0pifpmsconstrain9Type) GetCore0pifpmsconstrainrtcfastspltaddrworld1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain9FieldCore0pifpmsconstrainrtcfastspltaddrworld1Mask) >> RegisterCore0pifpmsconstrain9FieldCore0pifpmsconstrainrtcfastspltaddrworld1Shift)
}

// SetCore0pifpmsconstrainrtcfastspltaddrworld1 RTCFast memory split address in world 1 for core0.
func (r *RegisterCore0pifpmsconstrain9Type) SetCore0pifpmsconstrainrtcfastspltaddrworld1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain9FieldCore0pifpmsconstrainrtcfastspltaddrworld1Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain9FieldCore0pifpmsconstrainrtcfastspltaddrworld1Shift))
}

// RegisterCore0pifpmsconstrain10Type Core0 access peripherals permission configuration register 10.
type RegisterCore0pifpmsconstrain10Type uint32

func (r *RegisterCore0pifpmsconstrain10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0pifpmsconstrain10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0pifpmsconstrain10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0pifpmsconstrain10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0pifpmsconstrain10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld0lShift = 0
	RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld0lMask  = 0x7
)

// GetCore0pifpmsconstrainrtcfastworld0l RTCFast memory low region permission in world 0 for core0.
func (r *RegisterCore0pifpmsconstrain10Type) GetCore0pifpmsconstrainrtcfastworld0l() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld0lMask) >> RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld0lShift)
}

// SetCore0pifpmsconstrainrtcfastworld0l RTCFast memory low region permission in world 0 for core0.
func (r *RegisterCore0pifpmsconstrain10Type) SetCore0pifpmsconstrainrtcfastworld0l(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld0lMask)|(uint32(value)<<RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld0lShift))
}

const (
	RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld0hShift = 3
	RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld0hMask  = 0x38
)

// GetCore0pifpmsconstrainrtcfastworld0h RTCFast memory high region permission in world 0 for core0.
func (r *RegisterCore0pifpmsconstrain10Type) GetCore0pifpmsconstrainrtcfastworld0h() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld0hMask) >> RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld0hShift)
}

// SetCore0pifpmsconstrainrtcfastworld0h RTCFast memory high region permission in world 0 for core0.
func (r *RegisterCore0pifpmsconstrain10Type) SetCore0pifpmsconstrainrtcfastworld0h(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld0hMask)|(uint32(value)<<RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld0hShift))
}

const (
	RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld1lShift = 6
	RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld1lMask  = 0x1c0
)

// GetCore0pifpmsconstrainrtcfastworld1l RTCFast memory low region permission in world 1 for core0.
func (r *RegisterCore0pifpmsconstrain10Type) GetCore0pifpmsconstrainrtcfastworld1l() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld1lMask) >> RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld1lShift)
}

// SetCore0pifpmsconstrainrtcfastworld1l RTCFast memory low region permission in world 1 for core0.
func (r *RegisterCore0pifpmsconstrain10Type) SetCore0pifpmsconstrainrtcfastworld1l(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld1lMask)|(uint32(value)<<RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld1lShift))
}

const (
	RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld1hShift = 9
	RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld1hMask  = 0xe00
)

// GetCore0pifpmsconstrainrtcfastworld1h RTCFast memory high region permission in world 1 for core0.
func (r *RegisterCore0pifpmsconstrain10Type) GetCore0pifpmsconstrainrtcfastworld1h() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld1hMask) >> RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld1hShift)
}

// SetCore0pifpmsconstrainrtcfastworld1h RTCFast memory high region permission in world 1 for core0.
func (r *RegisterCore0pifpmsconstrain10Type) SetCore0pifpmsconstrainrtcfastworld1h(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld1hMask)|(uint32(value)<<RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld1hShift))
}

// RegisterCore0pifpmsconstrain11Type Core0 access peripherals permission configuration register 11.
type RegisterCore0pifpmsconstrain11Type uint32

func (r *RegisterCore0pifpmsconstrain11Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0pifpmsconstrain11Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0pifpmsconstrain11Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0pifpmsconstrain11Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0pifpmsconstrain11Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0pifpmsconstrain11FieldCore0pifpmsconstrainrtcslow0spltaddrworld0Shift = 0
	RegisterCore0pifpmsconstrain11FieldCore0pifpmsconstrainrtcslow0spltaddrworld0Mask  = 0x7ff
)

// GetCore0pifpmsconstrainrtcslow0spltaddrworld0 RTCSlow_0 memory split address in world 0 for core0.
func (r *RegisterCore0pifpmsconstrain11Type) GetCore0pifpmsconstrainrtcslow0spltaddrworld0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain11FieldCore0pifpmsconstrainrtcslow0spltaddrworld0Mask) >> RegisterCore0pifpmsconstrain11FieldCore0pifpmsconstrainrtcslow0spltaddrworld0Shift)
}

// SetCore0pifpmsconstrainrtcslow0spltaddrworld0 RTCSlow_0 memory split address in world 0 for core0.
func (r *RegisterCore0pifpmsconstrain11Type) SetCore0pifpmsconstrainrtcslow0spltaddrworld0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain11FieldCore0pifpmsconstrainrtcslow0spltaddrworld0Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain11FieldCore0pifpmsconstrainrtcslow0spltaddrworld0Shift))
}

const (
	RegisterCore0pifpmsconstrain11FieldCore0pifpmsconstrainrtcslow0spltaddrworld1Shift = 11
	RegisterCore0pifpmsconstrain11FieldCore0pifpmsconstrainrtcslow0spltaddrworld1Mask  = 0x3ff800
)

// GetCore0pifpmsconstrainrtcslow0spltaddrworld1 RTCSlow_0 memory split address in world 1 for core0.
func (r *RegisterCore0pifpmsconstrain11Type) GetCore0pifpmsconstrainrtcslow0spltaddrworld1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain11FieldCore0pifpmsconstrainrtcslow0spltaddrworld1Mask) >> RegisterCore0pifpmsconstrain11FieldCore0pifpmsconstrainrtcslow0spltaddrworld1Shift)
}

// SetCore0pifpmsconstrainrtcslow0spltaddrworld1 RTCSlow_0 memory split address in world 1 for core0.
func (r *RegisterCore0pifpmsconstrain11Type) SetCore0pifpmsconstrainrtcslow0spltaddrworld1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain11FieldCore0pifpmsconstrainrtcslow0spltaddrworld1Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain11FieldCore0pifpmsconstrainrtcslow0spltaddrworld1Shift))
}

// RegisterCore0pifpmsconstrain12Type Core0 access peripherals permission configuration register 12.
type RegisterCore0pifpmsconstrain12Type uint32

func (r *RegisterCore0pifpmsconstrain12Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0pifpmsconstrain12Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0pifpmsconstrain12Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0pifpmsconstrain12Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0pifpmsconstrain12Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0pifpmsconstrain12FieldCore0pifpmsconstrainrtcslow0world0lShift = 0
	RegisterCore0pifpmsconstrain12FieldCore0pifpmsconstrainrtcslow0world0lMask  = 0x7
)

// GetCore0pifpmsconstrainrtcslow0world0l RTCSlow_0 memory low region permission in world 0 for core0.
func (r *RegisterCore0pifpmsconstrain12Type) GetCore0pifpmsconstrainrtcslow0world0l() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain12FieldCore0pifpmsconstrainrtcslow0world0lMask) >> RegisterCore0pifpmsconstrain12FieldCore0pifpmsconstrainrtcslow0world0lShift)
}

// SetCore0pifpmsconstrainrtcslow0world0l RTCSlow_0 memory low region permission in world 0 for core0.
func (r *RegisterCore0pifpmsconstrain12Type) SetCore0pifpmsconstrainrtcslow0world0l(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain12FieldCore0pifpmsconstrainrtcslow0world0lMask)|(uint32(value)<<RegisterCore0pifpmsconstrain12FieldCore0pifpmsconstrainrtcslow0world0lShift))
}

const (
	RegisterCore0pifpmsconstrain12FieldCore0pifpmsconstrainrtcslow0world0hShift = 3
	RegisterCore0pifpmsconstrain12FieldCore0pifpmsconstrainrtcslow0world0hMask  = 0x38
)

// GetCore0pifpmsconstrainrtcslow0world0h RTCSlow_0 memory high region permission in world 0 for core0.
func (r *RegisterCore0pifpmsconstrain12Type) GetCore0pifpmsconstrainrtcslow0world0h() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain12FieldCore0pifpmsconstrainrtcslow0world0hMask) >> RegisterCore0pifpmsconstrain12FieldCore0pifpmsconstrainrtcslow0world0hShift)
}

// SetCore0pifpmsconstrainrtcslow0world0h RTCSlow_0 memory high region permission in world 0 for core0.
func (r *RegisterCore0pifpmsconstrain12Type) SetCore0pifpmsconstrainrtcslow0world0h(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain12FieldCore0pifpmsconstrainrtcslow0world0hMask)|(uint32(value)<<RegisterCore0pifpmsconstrain12FieldCore0pifpmsconstrainrtcslow0world0hShift))
}

const (
	RegisterCore0pifpmsconstrain12FieldCore0pifpmsconstrainrtcslow0world1lShift = 6
	RegisterCore0pifpmsconstrain12FieldCore0pifpmsconstrainrtcslow0world1lMask  = 0x1c0
)

// GetCore0pifpmsconstrainrtcslow0world1l RTCSlow_0 memory low region permission in world 1 for core0.
func (r *RegisterCore0pifpmsconstrain12Type) GetCore0pifpmsconstrainrtcslow0world1l() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain12FieldCore0pifpmsconstrainrtcslow0world1lMask) >> RegisterCore0pifpmsconstrain12FieldCore0pifpmsconstrainrtcslow0world1lShift)
}

// SetCore0pifpmsconstrainrtcslow0world1l RTCSlow_0 memory low region permission in world 1 for core0.
func (r *RegisterCore0pifpmsconstrain12Type) SetCore0pifpmsconstrainrtcslow0world1l(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain12FieldCore0pifpmsconstrainrtcslow0world1lMask)|(uint32(value)<<RegisterCore0pifpmsconstrain12FieldCore0pifpmsconstrainrtcslow0world1lShift))
}

const (
	RegisterCore0pifpmsconstrain12FieldCore0pifpmsconstrainrtcslow0world1hShift = 9
	RegisterCore0pifpmsconstrain12FieldCore0pifpmsconstrainrtcslow0world1hMask  = 0xe00
)

// GetCore0pifpmsconstrainrtcslow0world1h RTCSlow_0 memory high region permission in world 1 for core0.
func (r *RegisterCore0pifpmsconstrain12Type) GetCore0pifpmsconstrainrtcslow0world1h() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain12FieldCore0pifpmsconstrainrtcslow0world1hMask) >> RegisterCore0pifpmsconstrain12FieldCore0pifpmsconstrainrtcslow0world1hShift)
}

// SetCore0pifpmsconstrainrtcslow0world1h RTCSlow_0 memory high region permission in world 1 for core0.
func (r *RegisterCore0pifpmsconstrain12Type) SetCore0pifpmsconstrainrtcslow0world1h(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain12FieldCore0pifpmsconstrainrtcslow0world1hMask)|(uint32(value)<<RegisterCore0pifpmsconstrain12FieldCore0pifpmsconstrainrtcslow0world1hShift))
}

// RegisterCore0pifpmsconstrain13Type Core0 access peripherals permission configuration register 13.
type RegisterCore0pifpmsconstrain13Type uint32

func (r *RegisterCore0pifpmsconstrain13Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0pifpmsconstrain13Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0pifpmsconstrain13Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0pifpmsconstrain13Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0pifpmsconstrain13Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0pifpmsconstrain13FieldCore0pifpmsconstrainrtcslow1spltaddrworld0Shift = 0
	RegisterCore0pifpmsconstrain13FieldCore0pifpmsconstrainrtcslow1spltaddrworld0Mask  = 0x7ff
)

// GetCore0pifpmsconstrainrtcslow1spltaddrworld0 RTCSlow_1 memory split address in world 0 for core0.
func (r *RegisterCore0pifpmsconstrain13Type) GetCore0pifpmsconstrainrtcslow1spltaddrworld0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain13FieldCore0pifpmsconstrainrtcslow1spltaddrworld0Mask) >> RegisterCore0pifpmsconstrain13FieldCore0pifpmsconstrainrtcslow1spltaddrworld0Shift)
}

// SetCore0pifpmsconstrainrtcslow1spltaddrworld0 RTCSlow_1 memory split address in world 0 for core0.
func (r *RegisterCore0pifpmsconstrain13Type) SetCore0pifpmsconstrainrtcslow1spltaddrworld0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain13FieldCore0pifpmsconstrainrtcslow1spltaddrworld0Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain13FieldCore0pifpmsconstrainrtcslow1spltaddrworld0Shift))
}

const (
	RegisterCore0pifpmsconstrain13FieldCore0pifpmsconstrainrtcslow1spltaddrworld1Shift = 11
	RegisterCore0pifpmsconstrain13FieldCore0pifpmsconstrainrtcslow1spltaddrworld1Mask  = 0x3ff800
)

// GetCore0pifpmsconstrainrtcslow1spltaddrworld1 RTCSlow_1 memory split address in world 1 for core0.
func (r *RegisterCore0pifpmsconstrain13Type) GetCore0pifpmsconstrainrtcslow1spltaddrworld1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain13FieldCore0pifpmsconstrainrtcslow1spltaddrworld1Mask) >> RegisterCore0pifpmsconstrain13FieldCore0pifpmsconstrainrtcslow1spltaddrworld1Shift)
}

// SetCore0pifpmsconstrainrtcslow1spltaddrworld1 RTCSlow_1 memory split address in world 1 for core0.
func (r *RegisterCore0pifpmsconstrain13Type) SetCore0pifpmsconstrainrtcslow1spltaddrworld1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain13FieldCore0pifpmsconstrainrtcslow1spltaddrworld1Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain13FieldCore0pifpmsconstrainrtcslow1spltaddrworld1Shift))
}

// RegisterCore0pifpmsconstrain14Type Core0 access peripherals permission configuration register 14.
type RegisterCore0pifpmsconstrain14Type uint32

func (r *RegisterCore0pifpmsconstrain14Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0pifpmsconstrain14Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0pifpmsconstrain14Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0pifpmsconstrain14Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0pifpmsconstrain14Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0pifpmsconstrain14FieldCore0pifpmsconstrainrtcslow1world0lShift = 0
	RegisterCore0pifpmsconstrain14FieldCore0pifpmsconstrainrtcslow1world0lMask  = 0x7
)

// GetCore0pifpmsconstrainrtcslow1world0l RTCSlow_1 memory low region permission in world 0 for core0.
func (r *RegisterCore0pifpmsconstrain14Type) GetCore0pifpmsconstrainrtcslow1world0l() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain14FieldCore0pifpmsconstrainrtcslow1world0lMask) >> RegisterCore0pifpmsconstrain14FieldCore0pifpmsconstrainrtcslow1world0lShift)
}

// SetCore0pifpmsconstrainrtcslow1world0l RTCSlow_1 memory low region permission in world 0 for core0.
func (r *RegisterCore0pifpmsconstrain14Type) SetCore0pifpmsconstrainrtcslow1world0l(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain14FieldCore0pifpmsconstrainrtcslow1world0lMask)|(uint32(value)<<RegisterCore0pifpmsconstrain14FieldCore0pifpmsconstrainrtcslow1world0lShift))
}

const (
	RegisterCore0pifpmsconstrain14FieldCore0pifpmsconstrainrtcslow1world0hShift = 3
	RegisterCore0pifpmsconstrain14FieldCore0pifpmsconstrainrtcslow1world0hMask  = 0x38
)

// GetCore0pifpmsconstrainrtcslow1world0h RTCSlow_1 memory high region permission in world 0 for core0.
func (r *RegisterCore0pifpmsconstrain14Type) GetCore0pifpmsconstrainrtcslow1world0h() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain14FieldCore0pifpmsconstrainrtcslow1world0hMask) >> RegisterCore0pifpmsconstrain14FieldCore0pifpmsconstrainrtcslow1world0hShift)
}

// SetCore0pifpmsconstrainrtcslow1world0h RTCSlow_1 memory high region permission in world 0 for core0.
func (r *RegisterCore0pifpmsconstrain14Type) SetCore0pifpmsconstrainrtcslow1world0h(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain14FieldCore0pifpmsconstrainrtcslow1world0hMask)|(uint32(value)<<RegisterCore0pifpmsconstrain14FieldCore0pifpmsconstrainrtcslow1world0hShift))
}

const (
	RegisterCore0pifpmsconstrain14FieldCore0pifpmsconstrainrtcslow1world1lShift = 6
	RegisterCore0pifpmsconstrain14FieldCore0pifpmsconstrainrtcslow1world1lMask  = 0x1c0
)

// GetCore0pifpmsconstrainrtcslow1world1l RTCSlow_1 memory low region permission in world 1 for core0.
func (r *RegisterCore0pifpmsconstrain14Type) GetCore0pifpmsconstrainrtcslow1world1l() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain14FieldCore0pifpmsconstrainrtcslow1world1lMask) >> RegisterCore0pifpmsconstrain14FieldCore0pifpmsconstrainrtcslow1world1lShift)
}

// SetCore0pifpmsconstrainrtcslow1world1l RTCSlow_1 memory low region permission in world 1 for core0.
func (r *RegisterCore0pifpmsconstrain14Type) SetCore0pifpmsconstrainrtcslow1world1l(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain14FieldCore0pifpmsconstrainrtcslow1world1lMask)|(uint32(value)<<RegisterCore0pifpmsconstrain14FieldCore0pifpmsconstrainrtcslow1world1lShift))
}

const (
	RegisterCore0pifpmsconstrain14FieldCore0pifpmsconstrainrtcslow1world1hShift = 9
	RegisterCore0pifpmsconstrain14FieldCore0pifpmsconstrainrtcslow1world1hMask  = 0xe00
)

// GetCore0pifpmsconstrainrtcslow1world1h RTCSlow_1 memory high region permission in world 1 for core0.
func (r *RegisterCore0pifpmsconstrain14Type) GetCore0pifpmsconstrainrtcslow1world1h() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain14FieldCore0pifpmsconstrainrtcslow1world1hMask) >> RegisterCore0pifpmsconstrain14FieldCore0pifpmsconstrainrtcslow1world1hShift)
}

// SetCore0pifpmsconstrainrtcslow1world1h RTCSlow_1 memory high region permission in world 1 for core0.
func (r *RegisterCore0pifpmsconstrain14Type) SetCore0pifpmsconstrainrtcslow1world1h(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain14FieldCore0pifpmsconstrainrtcslow1world1hMask)|(uint32(value)<<RegisterCore0pifpmsconstrain14FieldCore0pifpmsconstrainrtcslow1world1hShift))
}

// RegisterCore0regionpmsconstrain0Type Core0 region permission register 0.
type RegisterCore0regionpmsconstrain0Type uint32

func (r *RegisterCore0regionpmsconstrain0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0regionpmsconstrain0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0regionpmsconstrain0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0regionpmsconstrain0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0regionpmsconstrain0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0regionpmsconstrain0FieldCore0regionpmsconstrainlockShift = 0
	RegisterCore0regionpmsconstrain0FieldCore0regionpmsconstrainlockMask  = 0x1
)

// GetCore0regionpmsconstrainlock Set 1 to lock core0 region permission registers.
func (r *RegisterCore0regionpmsconstrain0Type) GetCore0regionpmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain0FieldCore0regionpmsconstrainlockMask) != 0
}

// SetCore0regionpmsconstrainlock Set 1 to lock core0 region permission registers.
func (r *RegisterCore0regionpmsconstrain0Type) SetCore0regionpmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0regionpmsconstrain0FieldCore0regionpmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain0FieldCore0regionpmsconstrainlockMask)
	}
}

// RegisterCore0regionpmsconstrain1Type Core0 region permission register 1.
type RegisterCore0regionpmsconstrain1Type uint32

func (r *RegisterCore0regionpmsconstrain1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0regionpmsconstrain1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0regionpmsconstrain1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0regionpmsconstrain1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0regionpmsconstrain1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area0Shift = 0
	RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area0Mask  = 0x3
)

// GetCore0regionpmsconstrainworld0area0 Region 0 permission in world 0 for core0.
func (r *RegisterCore0regionpmsconstrain1Type) GetCore0regionpmsconstrainworld0area0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area0Mask) >> RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area0Shift)
}

// SetCore0regionpmsconstrainworld0area0 Region 0 permission in world 0 for core0.
func (r *RegisterCore0regionpmsconstrain1Type) SetCore0regionpmsconstrainworld0area0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area0Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area0Shift))
}

const (
	RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area1Shift = 2
	RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area1Mask  = 0xc
)

// GetCore0regionpmsconstrainworld0area1 Region 1 permission in world 0 for core0.
func (r *RegisterCore0regionpmsconstrain1Type) GetCore0regionpmsconstrainworld0area1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area1Mask) >> RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area1Shift)
}

// SetCore0regionpmsconstrainworld0area1 Region 1 permission in world 0 for core0.
func (r *RegisterCore0regionpmsconstrain1Type) SetCore0regionpmsconstrainworld0area1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area1Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area1Shift))
}

const (
	RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area2Shift = 4
	RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area2Mask  = 0x30
)

// GetCore0regionpmsconstrainworld0area2 Region 2 permission in world 0 for core0.
func (r *RegisterCore0regionpmsconstrain1Type) GetCore0regionpmsconstrainworld0area2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area2Mask) >> RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area2Shift)
}

// SetCore0regionpmsconstrainworld0area2 Region 2 permission in world 0 for core0.
func (r *RegisterCore0regionpmsconstrain1Type) SetCore0regionpmsconstrainworld0area2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area2Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area2Shift))
}

const (
	RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area3Shift = 6
	RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area3Mask  = 0xc0
)

// GetCore0regionpmsconstrainworld0area3 Region 3 permission in world 0 for core0.
func (r *RegisterCore0regionpmsconstrain1Type) GetCore0regionpmsconstrainworld0area3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area3Mask) >> RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area3Shift)
}

// SetCore0regionpmsconstrainworld0area3 Region 3 permission in world 0 for core0.
func (r *RegisterCore0regionpmsconstrain1Type) SetCore0regionpmsconstrainworld0area3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area3Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area3Shift))
}

const (
	RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area4Shift = 8
	RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area4Mask  = 0x300
)

// GetCore0regionpmsconstrainworld0area4 Region 4 permission in world 0 for core0.
func (r *RegisterCore0regionpmsconstrain1Type) GetCore0regionpmsconstrainworld0area4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area4Mask) >> RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area4Shift)
}

// SetCore0regionpmsconstrainworld0area4 Region 4 permission in world 0 for core0.
func (r *RegisterCore0regionpmsconstrain1Type) SetCore0regionpmsconstrainworld0area4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area4Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area4Shift))
}

const (
	RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area5Shift = 10
	RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area5Mask  = 0xc00
)

// GetCore0regionpmsconstrainworld0area5 Region 5 permission in world 0 for core0.
func (r *RegisterCore0regionpmsconstrain1Type) GetCore0regionpmsconstrainworld0area5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area5Mask) >> RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area5Shift)
}

// SetCore0regionpmsconstrainworld0area5 Region 5 permission in world 0 for core0.
func (r *RegisterCore0regionpmsconstrain1Type) SetCore0regionpmsconstrainworld0area5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area5Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area5Shift))
}

const (
	RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area6Shift = 12
	RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area6Mask  = 0x3000
)

// GetCore0regionpmsconstrainworld0area6 Region 6 permission in world 0 for core0.
func (r *RegisterCore0regionpmsconstrain1Type) GetCore0regionpmsconstrainworld0area6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area6Mask) >> RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area6Shift)
}

// SetCore0regionpmsconstrainworld0area6 Region 6 permission in world 0 for core0.
func (r *RegisterCore0regionpmsconstrain1Type) SetCore0regionpmsconstrainworld0area6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area6Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area6Shift))
}

const (
	RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area7Shift = 14
	RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area7Mask  = 0xc000
)

// GetCore0regionpmsconstrainworld0area7 Region 7 permission in world 0 for core0.
func (r *RegisterCore0regionpmsconstrain1Type) GetCore0regionpmsconstrainworld0area7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area7Mask) >> RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area7Shift)
}

// SetCore0regionpmsconstrainworld0area7 Region 7 permission in world 0 for core0.
func (r *RegisterCore0regionpmsconstrain1Type) SetCore0regionpmsconstrainworld0area7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area7Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area7Shift))
}

const (
	RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area8Shift = 16
	RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area8Mask  = 0x30000
)

// GetCore0regionpmsconstrainworld0area8 Region 8 permission in world 0 for core0.
func (r *RegisterCore0regionpmsconstrain1Type) GetCore0regionpmsconstrainworld0area8() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area8Mask) >> RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area8Shift)
}

// SetCore0regionpmsconstrainworld0area8 Region 8 permission in world 0 for core0.
func (r *RegisterCore0regionpmsconstrain1Type) SetCore0regionpmsconstrainworld0area8(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area8Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area8Shift))
}

const (
	RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area9Shift = 18
	RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area9Mask  = 0xc0000
)

// GetCore0regionpmsconstrainworld0area9 Region 9 permission in world 0 for core0.
func (r *RegisterCore0regionpmsconstrain1Type) GetCore0regionpmsconstrainworld0area9() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area9Mask) >> RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area9Shift)
}

// SetCore0regionpmsconstrainworld0area9 Region 9 permission in world 0 for core0.
func (r *RegisterCore0regionpmsconstrain1Type) SetCore0regionpmsconstrainworld0area9(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area9Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area9Shift))
}

const (
	RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area10Shift = 20
	RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area10Mask  = 0x300000
)

// GetCore0regionpmsconstrainworld0area10 Region 10 permission in world 0 for core0.
func (r *RegisterCore0regionpmsconstrain1Type) GetCore0regionpmsconstrainworld0area10() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area10Mask) >> RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area10Shift)
}

// SetCore0regionpmsconstrainworld0area10 Region 10 permission in world 0 for core0.
func (r *RegisterCore0regionpmsconstrain1Type) SetCore0regionpmsconstrainworld0area10(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area10Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain1FieldCore0regionpmsconstrainworld0area10Shift))
}

// RegisterCore0regionpmsconstrain2Type Core0 region permission register 2.
type RegisterCore0regionpmsconstrain2Type uint32

func (r *RegisterCore0regionpmsconstrain2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0regionpmsconstrain2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0regionpmsconstrain2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0regionpmsconstrain2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0regionpmsconstrain2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area0Shift = 0
	RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area0Mask  = 0x3
)

// GetCore0regionpmsconstrainworld1area0 Region 0 permission in world 1 for core0.
func (r *RegisterCore0regionpmsconstrain2Type) GetCore0regionpmsconstrainworld1area0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area0Mask) >> RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area0Shift)
}

// SetCore0regionpmsconstrainworld1area0 Region 0 permission in world 1 for core0.
func (r *RegisterCore0regionpmsconstrain2Type) SetCore0regionpmsconstrainworld1area0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area0Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area0Shift))
}

const (
	RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area1Shift = 2
	RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area1Mask  = 0xc
)

// GetCore0regionpmsconstrainworld1area1 Region 1 permission in world 1 for core0.
func (r *RegisterCore0regionpmsconstrain2Type) GetCore0regionpmsconstrainworld1area1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area1Mask) >> RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area1Shift)
}

// SetCore0regionpmsconstrainworld1area1 Region 1 permission in world 1 for core0.
func (r *RegisterCore0regionpmsconstrain2Type) SetCore0regionpmsconstrainworld1area1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area1Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area1Shift))
}

const (
	RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area2Shift = 4
	RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area2Mask  = 0x30
)

// GetCore0regionpmsconstrainworld1area2 Region 2 permission in world 1 for core0.
func (r *RegisterCore0regionpmsconstrain2Type) GetCore0regionpmsconstrainworld1area2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area2Mask) >> RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area2Shift)
}

// SetCore0regionpmsconstrainworld1area2 Region 2 permission in world 1 for core0.
func (r *RegisterCore0regionpmsconstrain2Type) SetCore0regionpmsconstrainworld1area2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area2Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area2Shift))
}

const (
	RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area3Shift = 6
	RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area3Mask  = 0xc0
)

// GetCore0regionpmsconstrainworld1area3 Region 3 permission in world 1 for core0.
func (r *RegisterCore0regionpmsconstrain2Type) GetCore0regionpmsconstrainworld1area3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area3Mask) >> RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area3Shift)
}

// SetCore0regionpmsconstrainworld1area3 Region 3 permission in world 1 for core0.
func (r *RegisterCore0regionpmsconstrain2Type) SetCore0regionpmsconstrainworld1area3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area3Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area3Shift))
}

const (
	RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area4Shift = 8
	RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area4Mask  = 0x300
)

// GetCore0regionpmsconstrainworld1area4 Region 4 permission in world 1 for core0.
func (r *RegisterCore0regionpmsconstrain2Type) GetCore0regionpmsconstrainworld1area4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area4Mask) >> RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area4Shift)
}

// SetCore0regionpmsconstrainworld1area4 Region 4 permission in world 1 for core0.
func (r *RegisterCore0regionpmsconstrain2Type) SetCore0regionpmsconstrainworld1area4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area4Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area4Shift))
}

const (
	RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area5Shift = 10
	RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area5Mask  = 0xc00
)

// GetCore0regionpmsconstrainworld1area5 Region 5 permission in world 1 for core0.
func (r *RegisterCore0regionpmsconstrain2Type) GetCore0regionpmsconstrainworld1area5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area5Mask) >> RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area5Shift)
}

// SetCore0regionpmsconstrainworld1area5 Region 5 permission in world 1 for core0.
func (r *RegisterCore0regionpmsconstrain2Type) SetCore0regionpmsconstrainworld1area5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area5Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area5Shift))
}

const (
	RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area6Shift = 12
	RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area6Mask  = 0x3000
)

// GetCore0regionpmsconstrainworld1area6 Region 6 permission in world 1 for core0.
func (r *RegisterCore0regionpmsconstrain2Type) GetCore0regionpmsconstrainworld1area6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area6Mask) >> RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area6Shift)
}

// SetCore0regionpmsconstrainworld1area6 Region 6 permission in world 1 for core0.
func (r *RegisterCore0regionpmsconstrain2Type) SetCore0regionpmsconstrainworld1area6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area6Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area6Shift))
}

const (
	RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area7Shift = 14
	RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area7Mask  = 0xc000
)

// GetCore0regionpmsconstrainworld1area7 Region 7 permission in world 1 for core0.
func (r *RegisterCore0regionpmsconstrain2Type) GetCore0regionpmsconstrainworld1area7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area7Mask) >> RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area7Shift)
}

// SetCore0regionpmsconstrainworld1area7 Region 7 permission in world 1 for core0.
func (r *RegisterCore0regionpmsconstrain2Type) SetCore0regionpmsconstrainworld1area7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area7Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area7Shift))
}

const (
	RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area8Shift = 16
	RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area8Mask  = 0x30000
)

// GetCore0regionpmsconstrainworld1area8 Region 8 permission in world 1 for core0.
func (r *RegisterCore0regionpmsconstrain2Type) GetCore0regionpmsconstrainworld1area8() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area8Mask) >> RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area8Shift)
}

// SetCore0regionpmsconstrainworld1area8 Region 8 permission in world 1 for core0.
func (r *RegisterCore0regionpmsconstrain2Type) SetCore0regionpmsconstrainworld1area8(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area8Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area8Shift))
}

const (
	RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area9Shift = 18
	RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area9Mask  = 0xc0000
)

// GetCore0regionpmsconstrainworld1area9 Region 9 permission in world 1 for core0.
func (r *RegisterCore0regionpmsconstrain2Type) GetCore0regionpmsconstrainworld1area9() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area9Mask) >> RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area9Shift)
}

// SetCore0regionpmsconstrainworld1area9 Region 9 permission in world 1 for core0.
func (r *RegisterCore0regionpmsconstrain2Type) SetCore0regionpmsconstrainworld1area9(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area9Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area9Shift))
}

const (
	RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area10Shift = 20
	RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area10Mask  = 0x300000
)

// GetCore0regionpmsconstrainworld1area10 Region 10 permission in world 1 for core0.
func (r *RegisterCore0regionpmsconstrain2Type) GetCore0regionpmsconstrainworld1area10() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area10Mask) >> RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area10Shift)
}

// SetCore0regionpmsconstrainworld1area10 Region 10 permission in world 1 for core0.
func (r *RegisterCore0regionpmsconstrain2Type) SetCore0regionpmsconstrainworld1area10(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area10Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain2FieldCore0regionpmsconstrainworld1area10Shift))
}

// RegisterCore0regionpmsconstrain3Type Core0 region permission register 3.
type RegisterCore0regionpmsconstrain3Type uint32

func (r *RegisterCore0regionpmsconstrain3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0regionpmsconstrain3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0regionpmsconstrain3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0regionpmsconstrain3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0regionpmsconstrain3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0regionpmsconstrain3FieldCore0regionpmsconstrainaddr0Shift = 0
	RegisterCore0regionpmsconstrain3FieldCore0regionpmsconstrainaddr0Mask  = 0x3fffffff
)

// GetCore0regionpmsconstrainaddr0 Region 0 start address for core0.
func (r *RegisterCore0regionpmsconstrain3Type) GetCore0regionpmsconstrainaddr0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain3FieldCore0regionpmsconstrainaddr0Mask) >> RegisterCore0regionpmsconstrain3FieldCore0regionpmsconstrainaddr0Shift)
}

// SetCore0regionpmsconstrainaddr0 Region 0 start address for core0.
func (r *RegisterCore0regionpmsconstrain3Type) SetCore0regionpmsconstrainaddr0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain3FieldCore0regionpmsconstrainaddr0Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain3FieldCore0regionpmsconstrainaddr0Shift))
}

// RegisterCore0regionpmsconstrain4Type Core0 region permission register 4.
type RegisterCore0regionpmsconstrain4Type uint32

func (r *RegisterCore0regionpmsconstrain4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0regionpmsconstrain4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0regionpmsconstrain4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0regionpmsconstrain4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0regionpmsconstrain4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0regionpmsconstrain4FieldCore0regionpmsconstrainaddr1Shift = 0
	RegisterCore0regionpmsconstrain4FieldCore0regionpmsconstrainaddr1Mask  = 0x3fffffff
)

// GetCore0regionpmsconstrainaddr1 Region 0 end address and Region 1 start address for core0.
func (r *RegisterCore0regionpmsconstrain4Type) GetCore0regionpmsconstrainaddr1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain4FieldCore0regionpmsconstrainaddr1Mask) >> RegisterCore0regionpmsconstrain4FieldCore0regionpmsconstrainaddr1Shift)
}

// SetCore0regionpmsconstrainaddr1 Region 0 end address and Region 1 start address for core0.
func (r *RegisterCore0regionpmsconstrain4Type) SetCore0regionpmsconstrainaddr1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain4FieldCore0regionpmsconstrainaddr1Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain4FieldCore0regionpmsconstrainaddr1Shift))
}

// RegisterCore0regionpmsconstrain5Type Core0 region permission register 5.
type RegisterCore0regionpmsconstrain5Type uint32

func (r *RegisterCore0regionpmsconstrain5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0regionpmsconstrain5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0regionpmsconstrain5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0regionpmsconstrain5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0regionpmsconstrain5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0regionpmsconstrain5FieldCore0regionpmsconstrainaddr2Shift = 0
	RegisterCore0regionpmsconstrain5FieldCore0regionpmsconstrainaddr2Mask  = 0x3fffffff
)

// GetCore0regionpmsconstrainaddr2 Region 1 end address and Region 2 start address for core0.
func (r *RegisterCore0regionpmsconstrain5Type) GetCore0regionpmsconstrainaddr2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain5FieldCore0regionpmsconstrainaddr2Mask) >> RegisterCore0regionpmsconstrain5FieldCore0regionpmsconstrainaddr2Shift)
}

// SetCore0regionpmsconstrainaddr2 Region 1 end address and Region 2 start address for core0.
func (r *RegisterCore0regionpmsconstrain5Type) SetCore0regionpmsconstrainaddr2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain5FieldCore0regionpmsconstrainaddr2Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain5FieldCore0regionpmsconstrainaddr2Shift))
}

// RegisterCore0regionpmsconstrain6Type Core0 region permission register 6.
type RegisterCore0regionpmsconstrain6Type uint32

func (r *RegisterCore0regionpmsconstrain6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0regionpmsconstrain6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0regionpmsconstrain6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0regionpmsconstrain6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0regionpmsconstrain6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0regionpmsconstrain6FieldCore0regionpmsconstrainaddr3Shift = 0
	RegisterCore0regionpmsconstrain6FieldCore0regionpmsconstrainaddr3Mask  = 0x3fffffff
)

// GetCore0regionpmsconstrainaddr3 Region 2 end address and Region 3 start address for core0.
func (r *RegisterCore0regionpmsconstrain6Type) GetCore0regionpmsconstrainaddr3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain6FieldCore0regionpmsconstrainaddr3Mask) >> RegisterCore0regionpmsconstrain6FieldCore0regionpmsconstrainaddr3Shift)
}

// SetCore0regionpmsconstrainaddr3 Region 2 end address and Region 3 start address for core0.
func (r *RegisterCore0regionpmsconstrain6Type) SetCore0regionpmsconstrainaddr3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain6FieldCore0regionpmsconstrainaddr3Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain6FieldCore0regionpmsconstrainaddr3Shift))
}

// RegisterCore0regionpmsconstrain7Type Core0 region permission register 7.
type RegisterCore0regionpmsconstrain7Type uint32

func (r *RegisterCore0regionpmsconstrain7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0regionpmsconstrain7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0regionpmsconstrain7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0regionpmsconstrain7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0regionpmsconstrain7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0regionpmsconstrain7FieldCore0regionpmsconstrainaddr4Shift = 0
	RegisterCore0regionpmsconstrain7FieldCore0regionpmsconstrainaddr4Mask  = 0x3fffffff
)

// GetCore0regionpmsconstrainaddr4 Region 3 end address and Region 4 start address for core0.
func (r *RegisterCore0regionpmsconstrain7Type) GetCore0regionpmsconstrainaddr4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain7FieldCore0regionpmsconstrainaddr4Mask) >> RegisterCore0regionpmsconstrain7FieldCore0regionpmsconstrainaddr4Shift)
}

// SetCore0regionpmsconstrainaddr4 Region 3 end address and Region 4 start address for core0.
func (r *RegisterCore0regionpmsconstrain7Type) SetCore0regionpmsconstrainaddr4(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain7FieldCore0regionpmsconstrainaddr4Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain7FieldCore0regionpmsconstrainaddr4Shift))
}

// RegisterCore0regionpmsconstrain8Type Core0 region permission register 8.
type RegisterCore0regionpmsconstrain8Type uint32

func (r *RegisterCore0regionpmsconstrain8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0regionpmsconstrain8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0regionpmsconstrain8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0regionpmsconstrain8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0regionpmsconstrain8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0regionpmsconstrain8FieldCore0regionpmsconstrainaddr5Shift = 0
	RegisterCore0regionpmsconstrain8FieldCore0regionpmsconstrainaddr5Mask  = 0x3fffffff
)

// GetCore0regionpmsconstrainaddr5 Region 4 end address and Region 5 start address for core0.
func (r *RegisterCore0regionpmsconstrain8Type) GetCore0regionpmsconstrainaddr5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain8FieldCore0regionpmsconstrainaddr5Mask) >> RegisterCore0regionpmsconstrain8FieldCore0regionpmsconstrainaddr5Shift)
}

// SetCore0regionpmsconstrainaddr5 Region 4 end address and Region 5 start address for core0.
func (r *RegisterCore0regionpmsconstrain8Type) SetCore0regionpmsconstrainaddr5(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain8FieldCore0regionpmsconstrainaddr5Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain8FieldCore0regionpmsconstrainaddr5Shift))
}

// RegisterCore0regionpmsconstrain9Type Core0 region permission register 9.
type RegisterCore0regionpmsconstrain9Type uint32

func (r *RegisterCore0regionpmsconstrain9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0regionpmsconstrain9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0regionpmsconstrain9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0regionpmsconstrain9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0regionpmsconstrain9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0regionpmsconstrain9FieldCore0regionpmsconstrainaddr6Shift = 0
	RegisterCore0regionpmsconstrain9FieldCore0regionpmsconstrainaddr6Mask  = 0x3fffffff
)

// GetCore0regionpmsconstrainaddr6 Region 5 end address and Region 6 start address for core0.
func (r *RegisterCore0regionpmsconstrain9Type) GetCore0regionpmsconstrainaddr6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain9FieldCore0regionpmsconstrainaddr6Mask) >> RegisterCore0regionpmsconstrain9FieldCore0regionpmsconstrainaddr6Shift)
}

// SetCore0regionpmsconstrainaddr6 Region 5 end address and Region 6 start address for core0.
func (r *RegisterCore0regionpmsconstrain9Type) SetCore0regionpmsconstrainaddr6(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain9FieldCore0regionpmsconstrainaddr6Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain9FieldCore0regionpmsconstrainaddr6Shift))
}

// RegisterCore0regionpmsconstrain10Type Core0 region permission register 10.
type RegisterCore0regionpmsconstrain10Type uint32

func (r *RegisterCore0regionpmsconstrain10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0regionpmsconstrain10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0regionpmsconstrain10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0regionpmsconstrain10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0regionpmsconstrain10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0regionpmsconstrain10FieldCore0regionpmsconstrainaddr7Shift = 0
	RegisterCore0regionpmsconstrain10FieldCore0regionpmsconstrainaddr7Mask  = 0x3fffffff
)

// GetCore0regionpmsconstrainaddr7 Region 6 end address and Region 7 start address for core0.
func (r *RegisterCore0regionpmsconstrain10Type) GetCore0regionpmsconstrainaddr7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain10FieldCore0regionpmsconstrainaddr7Mask) >> RegisterCore0regionpmsconstrain10FieldCore0regionpmsconstrainaddr7Shift)
}

// SetCore0regionpmsconstrainaddr7 Region 6 end address and Region 7 start address for core0.
func (r *RegisterCore0regionpmsconstrain10Type) SetCore0regionpmsconstrainaddr7(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain10FieldCore0regionpmsconstrainaddr7Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain10FieldCore0regionpmsconstrainaddr7Shift))
}

// RegisterCore0regionpmsconstrain11Type Core0 region permission register 11.
type RegisterCore0regionpmsconstrain11Type uint32

func (r *RegisterCore0regionpmsconstrain11Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0regionpmsconstrain11Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0regionpmsconstrain11Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0regionpmsconstrain11Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0regionpmsconstrain11Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0regionpmsconstrain11FieldCore0regionpmsconstrainaddr8Shift = 0
	RegisterCore0regionpmsconstrain11FieldCore0regionpmsconstrainaddr8Mask  = 0x3fffffff
)

// GetCore0regionpmsconstrainaddr8 Region 7 end address and Region 8 start address for core0.
func (r *RegisterCore0regionpmsconstrain11Type) GetCore0regionpmsconstrainaddr8() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain11FieldCore0regionpmsconstrainaddr8Mask) >> RegisterCore0regionpmsconstrain11FieldCore0regionpmsconstrainaddr8Shift)
}

// SetCore0regionpmsconstrainaddr8 Region 7 end address and Region 8 start address for core0.
func (r *RegisterCore0regionpmsconstrain11Type) SetCore0regionpmsconstrainaddr8(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain11FieldCore0regionpmsconstrainaddr8Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain11FieldCore0regionpmsconstrainaddr8Shift))
}

// RegisterCore0regionpmsconstrain12Type Core0 region permission register 12.
type RegisterCore0regionpmsconstrain12Type uint32

func (r *RegisterCore0regionpmsconstrain12Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0regionpmsconstrain12Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0regionpmsconstrain12Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0regionpmsconstrain12Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0regionpmsconstrain12Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0regionpmsconstrain12FieldCore0regionpmsconstrainaddr9Shift = 0
	RegisterCore0regionpmsconstrain12FieldCore0regionpmsconstrainaddr9Mask  = 0x3fffffff
)

// GetCore0regionpmsconstrainaddr9 Region 8 end address and Region 9 start address for core0.
func (r *RegisterCore0regionpmsconstrain12Type) GetCore0regionpmsconstrainaddr9() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain12FieldCore0regionpmsconstrainaddr9Mask) >> RegisterCore0regionpmsconstrain12FieldCore0regionpmsconstrainaddr9Shift)
}

// SetCore0regionpmsconstrainaddr9 Region 8 end address and Region 9 start address for core0.
func (r *RegisterCore0regionpmsconstrain12Type) SetCore0regionpmsconstrainaddr9(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain12FieldCore0regionpmsconstrainaddr9Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain12FieldCore0regionpmsconstrainaddr9Shift))
}

// RegisterCore0regionpmsconstrain13Type Core0 region permission register 13.
type RegisterCore0regionpmsconstrain13Type uint32

func (r *RegisterCore0regionpmsconstrain13Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0regionpmsconstrain13Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0regionpmsconstrain13Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0regionpmsconstrain13Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0regionpmsconstrain13Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0regionpmsconstrain13FieldCore0regionpmsconstrainaddr10Shift = 0
	RegisterCore0regionpmsconstrain13FieldCore0regionpmsconstrainaddr10Mask  = 0x3fffffff
)

// GetCore0regionpmsconstrainaddr10 Region 9 end address and Region 10 start address for core0.
func (r *RegisterCore0regionpmsconstrain13Type) GetCore0regionpmsconstrainaddr10() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain13FieldCore0regionpmsconstrainaddr10Mask) >> RegisterCore0regionpmsconstrain13FieldCore0regionpmsconstrainaddr10Shift)
}

// SetCore0regionpmsconstrainaddr10 Region 9 end address and Region 10 start address for core0.
func (r *RegisterCore0regionpmsconstrain13Type) SetCore0regionpmsconstrainaddr10(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain13FieldCore0regionpmsconstrainaddr10Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain13FieldCore0regionpmsconstrainaddr10Shift))
}

// RegisterCore0regionpmsconstrain14Type Core0 region permission register 14.
type RegisterCore0regionpmsconstrain14Type uint32

func (r *RegisterCore0regionpmsconstrain14Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0regionpmsconstrain14Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0regionpmsconstrain14Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0regionpmsconstrain14Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0regionpmsconstrain14Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0regionpmsconstrain14FieldCore0regionpmsconstrainaddr11Shift = 0
	RegisterCore0regionpmsconstrain14FieldCore0regionpmsconstrainaddr11Mask  = 0x3fffffff
)

// GetCore0regionpmsconstrainaddr11 Region 10 end address for core0.
func (r *RegisterCore0regionpmsconstrain14Type) GetCore0regionpmsconstrainaddr11() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0regionpmsconstrain14FieldCore0regionpmsconstrainaddr11Mask) >> RegisterCore0regionpmsconstrain14FieldCore0regionpmsconstrainaddr11Shift)
}

// SetCore0regionpmsconstrainaddr11 Region 10 end address for core0.
func (r *RegisterCore0regionpmsconstrain14Type) SetCore0regionpmsconstrainaddr11(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0regionpmsconstrain14FieldCore0regionpmsconstrainaddr11Mask)|(uint32(value)<<RegisterCore0regionpmsconstrain14FieldCore0regionpmsconstrainaddr11Shift))
}

// RegisterCore0pifpmsmonitor0Type Core0 permission report register 0.
type RegisterCore0pifpmsmonitor0Type uint32

func (r *RegisterCore0pifpmsmonitor0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0pifpmsmonitor0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0pifpmsmonitor0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0pifpmsmonitor0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0pifpmsmonitor0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0pifpmsmonitor0FieldCore0pifpmsmonitorlockShift = 0
	RegisterCore0pifpmsmonitor0FieldCore0pifpmsmonitorlockMask  = 0x1
)

// GetCore0pifpmsmonitorlock Set 1 to lock core0 permission report registers.
func (r *RegisterCore0pifpmsmonitor0Type) GetCore0pifpmsmonitorlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitor0FieldCore0pifpmsmonitorlockMask) != 0
}

// SetCore0pifpmsmonitorlock Set 1 to lock core0 permission report registers.
func (r *RegisterCore0pifpmsmonitor0Type) SetCore0pifpmsmonitorlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0pifpmsmonitor0FieldCore0pifpmsmonitorlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsmonitor0FieldCore0pifpmsmonitorlockMask)
	}
}

// RegisterCore0pifpmsmonitor1Type Core0 permission report register 1.
type RegisterCore0pifpmsmonitor1Type uint32

func (r *RegisterCore0pifpmsmonitor1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0pifpmsmonitor1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0pifpmsmonitor1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0pifpmsmonitor1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0pifpmsmonitor1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0pifpmsmonitor1FieldCore0pifpmsmonitorviolateclrShift = 0
	RegisterCore0pifpmsmonitor1FieldCore0pifpmsmonitorviolateclrMask  = 0x1
)

// GetCore0pifpmsmonitorviolateclr Set 1 to clear interrupt that core0 initiate illegal PIF bus access.
func (r *RegisterCore0pifpmsmonitor1Type) GetCore0pifpmsmonitorviolateclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitor1FieldCore0pifpmsmonitorviolateclrMask) != 0
}

// SetCore0pifpmsmonitorviolateclr Set 1 to clear interrupt that core0 initiate illegal PIF bus access.
func (r *RegisterCore0pifpmsmonitor1Type) SetCore0pifpmsmonitorviolateclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0pifpmsmonitor1FieldCore0pifpmsmonitorviolateclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsmonitor1FieldCore0pifpmsmonitorviolateclrMask)
	}
}

const (
	RegisterCore0pifpmsmonitor1FieldCore0pifpmsmonitorviolateenShift = 1
	RegisterCore0pifpmsmonitor1FieldCore0pifpmsmonitorviolateenMask  = 0x2
)

// GetCore0pifpmsmonitorviolateen Set 1 to enable interrupt that core0 initiate illegal PIF bus access.
func (r *RegisterCore0pifpmsmonitor1Type) GetCore0pifpmsmonitorviolateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitor1FieldCore0pifpmsmonitorviolateenMask) != 0
}

// SetCore0pifpmsmonitorviolateen Set 1 to enable interrupt that core0 initiate illegal PIF bus access.
func (r *RegisterCore0pifpmsmonitor1Type) SetCore0pifpmsmonitorviolateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0pifpmsmonitor1FieldCore0pifpmsmonitorviolateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsmonitor1FieldCore0pifpmsmonitorviolateenMask)
	}
}

// RegisterCore0pifpmsmonitor2Type Core0 permission report register 2.
type RegisterCore0pifpmsmonitor2Type uint32

func (r *RegisterCore0pifpmsmonitor2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0pifpmsmonitor2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0pifpmsmonitor2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0pifpmsmonitor2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0pifpmsmonitor2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0pifpmsmonitor2FieldCore0pifpmsmonitorviolateintrShift = 0
	RegisterCore0pifpmsmonitor2FieldCore0pifpmsmonitorviolateintrMask  = 0x1
)

// GetCore0pifpmsmonitorviolateintr Record core0 illegal access interrupt state.
func (r *RegisterCore0pifpmsmonitor2Type) GetCore0pifpmsmonitorviolateintr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitor2FieldCore0pifpmsmonitorviolateintrMask) != 0
}

const (
	RegisterCore0pifpmsmonitor2FieldCore0pifpmsmonitorviolatestatushport0Shift = 1
	RegisterCore0pifpmsmonitor2FieldCore0pifpmsmonitorviolatestatushport0Mask  = 0x2
)

// GetCore0pifpmsmonitorviolatestatushport0 Record hport information when core0 initiate illegal access.
func (r *RegisterCore0pifpmsmonitor2Type) GetCore0pifpmsmonitorviolatestatushport0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitor2FieldCore0pifpmsmonitorviolatestatushport0Mask) != 0
}

const (
	RegisterCore0pifpmsmonitor2FieldCore0pifpmsmonitorviolatestatushsizeShift = 2
	RegisterCore0pifpmsmonitor2FieldCore0pifpmsmonitorviolatestatushsizeMask  = 0x1c
)

// GetCore0pifpmsmonitorviolatestatushsize Record access type when core0 initate illegal access.
func (r *RegisterCore0pifpmsmonitor2Type) GetCore0pifpmsmonitorviolatestatushsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitor2FieldCore0pifpmsmonitorviolatestatushsizeMask) >> RegisterCore0pifpmsmonitor2FieldCore0pifpmsmonitorviolatestatushsizeShift)
}

const (
	RegisterCore0pifpmsmonitor2FieldCore0pifpmsmonitorviolatestatushwriteShift = 5
	RegisterCore0pifpmsmonitor2FieldCore0pifpmsmonitorviolatestatushwriteMask  = 0x20
)

// GetCore0pifpmsmonitorviolatestatushwrite Record access direction when core0 initiate illegal access.
func (r *RegisterCore0pifpmsmonitor2Type) GetCore0pifpmsmonitorviolatestatushwrite() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitor2FieldCore0pifpmsmonitorviolatestatushwriteMask) != 0
}

const (
	RegisterCore0pifpmsmonitor2FieldCore0pifpmsmonitorviolatestatushworldShift = 6
	RegisterCore0pifpmsmonitor2FieldCore0pifpmsmonitorviolatestatushworldMask  = 0xc0
)

// GetCore0pifpmsmonitorviolatestatushworld Record world information when core0 initiate illegal access.
func (r *RegisterCore0pifpmsmonitor2Type) GetCore0pifpmsmonitorviolatestatushworld() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitor2FieldCore0pifpmsmonitorviolatestatushworldMask) >> RegisterCore0pifpmsmonitor2FieldCore0pifpmsmonitorviolatestatushworldShift)
}

// RegisterCore0pifpmsmonitor3Type Core0 permission report register 3.
type RegisterCore0pifpmsmonitor3Type uint32

func (r *RegisterCore0pifpmsmonitor3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0pifpmsmonitor3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0pifpmsmonitor3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0pifpmsmonitor3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0pifpmsmonitor3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0pifpmsmonitor3FieldCore0pifpmsmonitorviolatestatushaddrShift = 0
	RegisterCore0pifpmsmonitor3FieldCore0pifpmsmonitorviolatestatushaddrMask  = 0xffffffff
)

// GetCore0pifpmsmonitorviolatestatushaddr Record address information when core0 initiate illegal access.
func (r *RegisterCore0pifpmsmonitor3Type) GetCore0pifpmsmonitorviolatestatushaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitor3FieldCore0pifpmsmonitorviolatestatushaddrMask) >> RegisterCore0pifpmsmonitor3FieldCore0pifpmsmonitorviolatestatushaddrShift)
}

// RegisterCore0pifpmsmonitor4Type Core0 permission report register 4.
type RegisterCore0pifpmsmonitor4Type uint32

func (r *RegisterCore0pifpmsmonitor4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0pifpmsmonitor4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0pifpmsmonitor4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0pifpmsmonitor4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0pifpmsmonitor4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0pifpmsmonitor4FieldCore0pifpmsmonitornonwordviolateclrShift = 0
	RegisterCore0pifpmsmonitor4FieldCore0pifpmsmonitornonwordviolateclrMask  = 0x1
)

// GetCore0pifpmsmonitornonwordviolateclr Set 1 to clear interrupt that core0 initiate unsupported access type.
func (r *RegisterCore0pifpmsmonitor4Type) GetCore0pifpmsmonitornonwordviolateclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitor4FieldCore0pifpmsmonitornonwordviolateclrMask) != 0
}

// SetCore0pifpmsmonitornonwordviolateclr Set 1 to clear interrupt that core0 initiate unsupported access type.
func (r *RegisterCore0pifpmsmonitor4Type) SetCore0pifpmsmonitornonwordviolateclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0pifpmsmonitor4FieldCore0pifpmsmonitornonwordviolateclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsmonitor4FieldCore0pifpmsmonitornonwordviolateclrMask)
	}
}

const (
	RegisterCore0pifpmsmonitor4FieldCore0pifpmsmonitornonwordviolateenShift = 1
	RegisterCore0pifpmsmonitor4FieldCore0pifpmsmonitornonwordviolateenMask  = 0x2
)

// GetCore0pifpmsmonitornonwordviolateen Set 1 to enable interrupt that core0 initiate unsupported access type.
func (r *RegisterCore0pifpmsmonitor4Type) GetCore0pifpmsmonitornonwordviolateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitor4FieldCore0pifpmsmonitornonwordviolateenMask) != 0
}

// SetCore0pifpmsmonitornonwordviolateen Set 1 to enable interrupt that core0 initiate unsupported access type.
func (r *RegisterCore0pifpmsmonitor4Type) SetCore0pifpmsmonitornonwordviolateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0pifpmsmonitor4FieldCore0pifpmsmonitornonwordviolateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsmonitor4FieldCore0pifpmsmonitornonwordviolateenMask)
	}
}

// RegisterCore0pifpmsmonitor5Type Core0 permission report register 5.
type RegisterCore0pifpmsmonitor5Type uint32

func (r *RegisterCore0pifpmsmonitor5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0pifpmsmonitor5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0pifpmsmonitor5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0pifpmsmonitor5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0pifpmsmonitor5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0pifpmsmonitor5FieldCore0pifpmsmonitornonwordviolateintrShift = 0
	RegisterCore0pifpmsmonitor5FieldCore0pifpmsmonitornonwordviolateintrMask  = 0x1
)

// GetCore0pifpmsmonitornonwordviolateintr Record core0 unsupported access type interrupt state.
func (r *RegisterCore0pifpmsmonitor5Type) GetCore0pifpmsmonitornonwordviolateintr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitor5FieldCore0pifpmsmonitornonwordviolateintrMask) != 0
}

const (
	RegisterCore0pifpmsmonitor5FieldCore0pifpmsmonitornonwordviolatestatushsizeShift = 1
	RegisterCore0pifpmsmonitor5FieldCore0pifpmsmonitornonwordviolatestatushsizeMask  = 0x6
)

// GetCore0pifpmsmonitornonwordviolatestatushsize Record access type when core0 initiate unsupported access type.
func (r *RegisterCore0pifpmsmonitor5Type) GetCore0pifpmsmonitornonwordviolatestatushsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitor5FieldCore0pifpmsmonitornonwordviolatestatushsizeMask) >> RegisterCore0pifpmsmonitor5FieldCore0pifpmsmonitornonwordviolatestatushsizeShift)
}

const (
	RegisterCore0pifpmsmonitor5FieldCore0pifpmsmonitornonwordviolatestatushworldShift = 3
	RegisterCore0pifpmsmonitor5FieldCore0pifpmsmonitornonwordviolatestatushworldMask  = 0x18
)

// GetCore0pifpmsmonitornonwordviolatestatushworld Record world information when core0 initiate unsupported access type.
func (r *RegisterCore0pifpmsmonitor5Type) GetCore0pifpmsmonitornonwordviolatestatushworld() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitor5FieldCore0pifpmsmonitornonwordviolatestatushworldMask) >> RegisterCore0pifpmsmonitor5FieldCore0pifpmsmonitornonwordviolatestatushworldShift)
}

// RegisterCore0pifpmsmonitor6Type Core0 permission report register 6.
type RegisterCore0pifpmsmonitor6Type uint32

func (r *RegisterCore0pifpmsmonitor6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0pifpmsmonitor6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0pifpmsmonitor6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0pifpmsmonitor6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0pifpmsmonitor6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0pifpmsmonitor6FieldCore0pifpmsmonitornonwordviolatestatushaddrShift = 0
	RegisterCore0pifpmsmonitor6FieldCore0pifpmsmonitornonwordviolatestatushaddrMask  = 0xffffffff
)

// GetCore0pifpmsmonitornonwordviolatestatushaddr Record address information when core0 initiate unsupported access type.
func (r *RegisterCore0pifpmsmonitor6Type) GetCore0pifpmsmonitornonwordviolatestatushaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitor6FieldCore0pifpmsmonitornonwordviolatestatushaddrMask) >> RegisterCore0pifpmsmonitor6FieldCore0pifpmsmonitornonwordviolatestatushaddrShift)
}

// RegisterCore0vecbaseoverridelockType core0 vecbase override configuration register 0
type RegisterCore0vecbaseoverridelockType uint32

func (r *RegisterCore0vecbaseoverridelockType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0vecbaseoverridelockType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0vecbaseoverridelockType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0vecbaseoverridelockType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0vecbaseoverridelockType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0vecbaseoverridelockFieldCore0vecbaseoverridelockShift = 0
	RegisterCore0vecbaseoverridelockFieldCore0vecbaseoverridelockMask  = 0x1
)

// GetCore0vecbaseoverridelock Set 1 to lock core0 vecbase configuration register
func (r *RegisterCore0vecbaseoverridelockType) GetCore0vecbaseoverridelock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0vecbaseoverridelockFieldCore0vecbaseoverridelockMask) != 0
}

// SetCore0vecbaseoverridelock Set 1 to lock core0 vecbase configuration register
func (r *RegisterCore0vecbaseoverridelockType) SetCore0vecbaseoverridelock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0vecbaseoverridelockFieldCore0vecbaseoverridelockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0vecbaseoverridelockFieldCore0vecbaseoverridelockMask)
	}
}

// RegisterCore0vecbaseoverride0Type core0 vecbase override configuration register 0
type RegisterCore0vecbaseoverride0Type uint32

func (r *RegisterCore0vecbaseoverride0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0vecbaseoverride0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0vecbaseoverride0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0vecbaseoverride0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0vecbaseoverride0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0vecbaseoverride0FieldCore0vecbaseworldmaskShift = 0
	RegisterCore0vecbaseoverride0FieldCore0vecbaseworldmaskMask  = 0x1
)

// GetCore0vecbaseworldmask Set 1 to mask world, then only world0_value will work.
func (r *RegisterCore0vecbaseoverride0Type) GetCore0vecbaseworldmask() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0vecbaseoverride0FieldCore0vecbaseworldmaskMask) != 0
}

// SetCore0vecbaseworldmask Set 1 to mask world, then only world0_value will work.
func (r *RegisterCore0vecbaseoverride0Type) SetCore0vecbaseworldmask(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0vecbaseoverride0FieldCore0vecbaseworldmaskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0vecbaseoverride0FieldCore0vecbaseworldmaskMask)
	}
}

// RegisterCore0vecbaseoverride1Type core0 vecbase override configuration register 1
type RegisterCore0vecbaseoverride1Type uint32

func (r *RegisterCore0vecbaseoverride1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0vecbaseoverride1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0vecbaseoverride1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0vecbaseoverride1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0vecbaseoverride1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0vecbaseoverride1FieldCore0vecbaseoverrideworld0valueShift = 0
	RegisterCore0vecbaseoverride1FieldCore0vecbaseoverrideworld0valueMask  = 0x3fffff
)

// GetCore0vecbaseoverrideworld0value world0 vecbase_override register, when core0 in world0 use this register to override vecbase register.
func (r *RegisterCore0vecbaseoverride1Type) GetCore0vecbaseoverrideworld0value() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0vecbaseoverride1FieldCore0vecbaseoverrideworld0valueMask) >> RegisterCore0vecbaseoverride1FieldCore0vecbaseoverrideworld0valueShift)
}

// SetCore0vecbaseoverrideworld0value world0 vecbase_override register, when core0 in world0 use this register to override vecbase register.
func (r *RegisterCore0vecbaseoverride1Type) SetCore0vecbaseoverrideworld0value(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0vecbaseoverride1FieldCore0vecbaseoverrideworld0valueMask)|(uint32(value)<<RegisterCore0vecbaseoverride1FieldCore0vecbaseoverrideworld0valueShift))
}

const (
	RegisterCore0vecbaseoverride1FieldCore0vecbaseoverrideselShift = 22
	RegisterCore0vecbaseoverride1FieldCore0vecbaseoverrideselMask  = 0xc00000
)

// GetCore0vecbaseoverridesel Set 0x3 to sel vecbase_override to override vecbase register.
func (r *RegisterCore0vecbaseoverride1Type) GetCore0vecbaseoverridesel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0vecbaseoverride1FieldCore0vecbaseoverrideselMask) >> RegisterCore0vecbaseoverride1FieldCore0vecbaseoverrideselShift)
}

// SetCore0vecbaseoverridesel Set 0x3 to sel vecbase_override to override vecbase register.
func (r *RegisterCore0vecbaseoverride1Type) SetCore0vecbaseoverridesel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0vecbaseoverride1FieldCore0vecbaseoverrideselMask)|(uint32(value)<<RegisterCore0vecbaseoverride1FieldCore0vecbaseoverrideselShift))
}

// RegisterCore0vecbaseoverride2Type core0 vecbase override configuration register 1
type RegisterCore0vecbaseoverride2Type uint32

func (r *RegisterCore0vecbaseoverride2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0vecbaseoverride2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0vecbaseoverride2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0vecbaseoverride2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0vecbaseoverride2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0vecbaseoverride2FieldCore0vecbaseoverrideworld1valueShift = 0
	RegisterCore0vecbaseoverride2FieldCore0vecbaseoverrideworld1valueMask  = 0x3fffff
)

// GetCore0vecbaseoverrideworld1value world1 vecbase_override register, when core0 in world1 use this register to override vecbase register.
func (r *RegisterCore0vecbaseoverride2Type) GetCore0vecbaseoverrideworld1value() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0vecbaseoverride2FieldCore0vecbaseoverrideworld1valueMask) >> RegisterCore0vecbaseoverride2FieldCore0vecbaseoverrideworld1valueShift)
}

// SetCore0vecbaseoverrideworld1value world1 vecbase_override register, when core0 in world1 use this register to override vecbase register.
func (r *RegisterCore0vecbaseoverride2Type) SetCore0vecbaseoverrideworld1value(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0vecbaseoverride2FieldCore0vecbaseoverrideworld1valueMask)|(uint32(value)<<RegisterCore0vecbaseoverride2FieldCore0vecbaseoverrideworld1valueShift))
}

// RegisterCore0toomanyexceptionsmoverride0Type core0 toomanyexception override configuration register 0.
type RegisterCore0toomanyexceptionsmoverride0Type uint32

func (r *RegisterCore0toomanyexceptionsmoverride0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0toomanyexceptionsmoverride0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0toomanyexceptionsmoverride0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0toomanyexceptionsmoverride0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0toomanyexceptionsmoverride0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0toomanyexceptionsmoverride0FieldCore0toomanyexceptionsmoverridelockShift = 0
	RegisterCore0toomanyexceptionsmoverride0FieldCore0toomanyexceptionsmoverridelockMask  = 0x1
)

// GetCore0toomanyexceptionsmoverridelock Set 1 to lock core0 toomanyexception override configuration register
func (r *RegisterCore0toomanyexceptionsmoverride0Type) GetCore0toomanyexceptionsmoverridelock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0toomanyexceptionsmoverride0FieldCore0toomanyexceptionsmoverridelockMask) != 0
}

// SetCore0toomanyexceptionsmoverridelock Set 1 to lock core0 toomanyexception override configuration register
func (r *RegisterCore0toomanyexceptionsmoverride0Type) SetCore0toomanyexceptionsmoverridelock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0toomanyexceptionsmoverride0FieldCore0toomanyexceptionsmoverridelockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0toomanyexceptionsmoverride0FieldCore0toomanyexceptionsmoverridelockMask)
	}
}

// RegisterCore0toomanyexceptionsmoverride1Type core0 toomanyexception override configuration register 1.
type RegisterCore0toomanyexceptionsmoverride1Type uint32

func (r *RegisterCore0toomanyexceptionsmoverride1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0toomanyexceptionsmoverride1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0toomanyexceptionsmoverride1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0toomanyexceptionsmoverride1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0toomanyexceptionsmoverride1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0toomanyexceptionsmoverride1FieldCore0toomanyexceptionsmoverrideShift = 0
	RegisterCore0toomanyexceptionsmoverride1FieldCore0toomanyexceptionsmoverrideMask  = 0x1
)

// GetCore0toomanyexceptionsmoverride Set 1 to mask toomanyexception.
func (r *RegisterCore0toomanyexceptionsmoverride1Type) GetCore0toomanyexceptionsmoverride() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0toomanyexceptionsmoverride1FieldCore0toomanyexceptionsmoverrideMask) != 0
}

// SetCore0toomanyexceptionsmoverride Set 1 to mask toomanyexception.
func (r *RegisterCore0toomanyexceptionsmoverride1Type) SetCore0toomanyexceptionsmoverride(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0toomanyexceptionsmoverride1FieldCore0toomanyexceptionsmoverrideMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0toomanyexceptionsmoverride1FieldCore0toomanyexceptionsmoverrideMask)
	}
}

// RegisterCore1pifpmsconstrain0Type Core1 access peripherals permission configuration register 0.
type RegisterCore1pifpmsconstrain0Type uint32

func (r *RegisterCore1pifpmsconstrain0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1pifpmsconstrain0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1pifpmsconstrain0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1pifpmsconstrain0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1pifpmsconstrain0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1pifpmsconstrain0FieldCore1pifpmsconstrainlockShift = 0
	RegisterCore1pifpmsconstrain0FieldCore1pifpmsconstrainlockMask  = 0x1
)

// GetCore1pifpmsconstrainlock Set 1 to lock core1 pif permission configuration register.
func (r *RegisterCore1pifpmsconstrain0Type) GetCore1pifpmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain0FieldCore1pifpmsconstrainlockMask) != 0
}

// SetCore1pifpmsconstrainlock Set 1 to lock core1 pif permission configuration register.
func (r *RegisterCore1pifpmsconstrain0Type) SetCore1pifpmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1pifpmsconstrain0FieldCore1pifpmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain0FieldCore1pifpmsconstrainlockMask)
	}
}

// RegisterCore1pifpmsconstrain1Type Core1 access peripherals permission configuration register 1.
type RegisterCore1pifpmsconstrain1Type uint32

func (r *RegisterCore1pifpmsconstrain1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1pifpmsconstrain1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1pifpmsconstrain1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1pifpmsconstrain1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1pifpmsconstrain1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0uartShift = 0
	RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0uartMask  = 0x3
)

// GetCore1pifpmsconstrainworld0uart Core1 access uart permission in world0.
func (r *RegisterCore1pifpmsconstrain1Type) GetCore1pifpmsconstrainworld0uart() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0uartMask) >> RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0uartShift)
}

// SetCore1pifpmsconstrainworld0uart Core1 access uart permission in world0.
func (r *RegisterCore1pifpmsconstrain1Type) SetCore1pifpmsconstrainworld0uart(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0uartMask)|(uint32(value)<<RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0uartShift))
}

const (
	RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0g0spi1Shift = 2
	RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0g0spi1Mask  = 0xc
)

// GetCore1pifpmsconstrainworld0g0spi1 Core1 access g0spi_1 permission in world0.
func (r *RegisterCore1pifpmsconstrain1Type) GetCore1pifpmsconstrainworld0g0spi1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0g0spi1Mask) >> RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0g0spi1Shift)
}

// SetCore1pifpmsconstrainworld0g0spi1 Core1 access g0spi_1 permission in world0.
func (r *RegisterCore1pifpmsconstrain1Type) SetCore1pifpmsconstrainworld0g0spi1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0g0spi1Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0g0spi1Shift))
}

const (
	RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0g0spi0Shift = 4
	RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0g0spi0Mask  = 0x30
)

// GetCore1pifpmsconstrainworld0g0spi0 Core1 access g0spi_0 permission in world0.
func (r *RegisterCore1pifpmsconstrain1Type) GetCore1pifpmsconstrainworld0g0spi0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0g0spi0Mask) >> RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0g0spi0Shift)
}

// SetCore1pifpmsconstrainworld0g0spi0 Core1 access g0spi_0 permission in world0.
func (r *RegisterCore1pifpmsconstrain1Type) SetCore1pifpmsconstrainworld0g0spi0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0g0spi0Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0g0spi0Shift))
}

const (
	RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0gpioShift = 6
	RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0gpioMask  = 0xc0
)

// GetCore1pifpmsconstrainworld0gpio Core1 access gpio permission in world0.
func (r *RegisterCore1pifpmsconstrain1Type) GetCore1pifpmsconstrainworld0gpio() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0gpioMask) >> RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0gpioShift)
}

// SetCore1pifpmsconstrainworld0gpio Core1 access gpio permission in world0.
func (r *RegisterCore1pifpmsconstrain1Type) SetCore1pifpmsconstrainworld0gpio(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0gpioMask)|(uint32(value)<<RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0gpioShift))
}

const (
	RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0fe2Shift = 8
	RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0fe2Mask  = 0x300
)

// GetCore1pifpmsconstrainworld0fe2 Core1 access fe2 permission in world0.
func (r *RegisterCore1pifpmsconstrain1Type) GetCore1pifpmsconstrainworld0fe2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0fe2Mask) >> RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0fe2Shift)
}

// SetCore1pifpmsconstrainworld0fe2 Core1 access fe2 permission in world0.
func (r *RegisterCore1pifpmsconstrain1Type) SetCore1pifpmsconstrainworld0fe2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0fe2Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0fe2Shift))
}

const (
	RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0feShift = 10
	RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0feMask  = 0xc00
)

// GetCore1pifpmsconstrainworld0fe Core1 access fe permission in world0.
func (r *RegisterCore1pifpmsconstrain1Type) GetCore1pifpmsconstrainworld0fe() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0feMask) >> RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0feShift)
}

// SetCore1pifpmsconstrainworld0fe Core1 access fe permission in world0.
func (r *RegisterCore1pifpmsconstrain1Type) SetCore1pifpmsconstrainworld0fe(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0feMask)|(uint32(value)<<RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0feShift))
}

const (
	RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0rtcShift = 14
	RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0rtcMask  = 0xc000
)

// GetCore1pifpmsconstrainworld0rtc Core1 access rtc permission in world0.
func (r *RegisterCore1pifpmsconstrain1Type) GetCore1pifpmsconstrainworld0rtc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0rtcMask) >> RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0rtcShift)
}

// SetCore1pifpmsconstrainworld0rtc Core1 access rtc permission in world0.
func (r *RegisterCore1pifpmsconstrain1Type) SetCore1pifpmsconstrainworld0rtc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0rtcMask)|(uint32(value)<<RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0rtcShift))
}

const (
	RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0iomuxShift = 16
	RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0iomuxMask  = 0x30000
)

// GetCore1pifpmsconstrainworld0iomux Core1 access io_mux permission in world0.
func (r *RegisterCore1pifpmsconstrain1Type) GetCore1pifpmsconstrainworld0iomux() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0iomuxMask) >> RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0iomuxShift)
}

// SetCore1pifpmsconstrainworld0iomux Core1 access io_mux permission in world0.
func (r *RegisterCore1pifpmsconstrain1Type) SetCore1pifpmsconstrainworld0iomux(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0iomuxMask)|(uint32(value)<<RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0iomuxShift))
}

const (
	RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0hinfShift = 20
	RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0hinfMask  = 0x300000
)

// GetCore1pifpmsconstrainworld0hinf Core1 access hinf permission in world0.
func (r *RegisterCore1pifpmsconstrain1Type) GetCore1pifpmsconstrainworld0hinf() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0hinfMask) >> RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0hinfShift)
}

// SetCore1pifpmsconstrainworld0hinf Core1 access hinf permission in world0.
func (r *RegisterCore1pifpmsconstrain1Type) SetCore1pifpmsconstrainworld0hinf(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0hinfMask)|(uint32(value)<<RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0hinfShift))
}

const (
	RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0miscShift = 24
	RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0miscMask  = 0x3000000
)

// GetCore1pifpmsconstrainworld0misc Core1 access misc permission in world0.
func (r *RegisterCore1pifpmsconstrain1Type) GetCore1pifpmsconstrainworld0misc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0miscMask) >> RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0miscShift)
}

// SetCore1pifpmsconstrainworld0misc Core1 access misc permission in world0.
func (r *RegisterCore1pifpmsconstrain1Type) SetCore1pifpmsconstrainworld0misc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0miscMask)|(uint32(value)<<RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0miscShift))
}

const (
	RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0i2cShift = 26
	RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0i2cMask  = 0xc000000
)

// GetCore1pifpmsconstrainworld0i2c Core1 access i2c permission in world0.
func (r *RegisterCore1pifpmsconstrain1Type) GetCore1pifpmsconstrainworld0i2c() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0i2cMask) >> RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0i2cShift)
}

// SetCore1pifpmsconstrainworld0i2c Core1 access i2c permission in world0.
func (r *RegisterCore1pifpmsconstrain1Type) SetCore1pifpmsconstrainworld0i2c(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0i2cMask)|(uint32(value)<<RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0i2cShift))
}

const (
	RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0i2s0Shift = 28
	RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0i2s0Mask  = 0x30000000
)

// GetCore1pifpmsconstrainworld0i2s0 Core1 access i2s0 permission in world0.
func (r *RegisterCore1pifpmsconstrain1Type) GetCore1pifpmsconstrainworld0i2s0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0i2s0Mask) >> RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0i2s0Shift)
}

// SetCore1pifpmsconstrainworld0i2s0 Core1 access i2s0 permission in world0.
func (r *RegisterCore1pifpmsconstrain1Type) SetCore1pifpmsconstrainworld0i2s0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0i2s0Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0i2s0Shift))
}

const (
	RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0uart1Shift = 30
	RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0uart1Mask  = 0xc0000000
)

// GetCore1pifpmsconstrainworld0uart1 Core1 access uart1 permission in world0.
func (r *RegisterCore1pifpmsconstrain1Type) GetCore1pifpmsconstrainworld0uart1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0uart1Mask) >> RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0uart1Shift)
}

// SetCore1pifpmsconstrainworld0uart1 Core1 access uart1 permission in world0.
func (r *RegisterCore1pifpmsconstrain1Type) SetCore1pifpmsconstrainworld0uart1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0uart1Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain1FieldCore1pifpmsconstrainworld0uart1Shift))
}

// RegisterCore1pifpmsconstrain2Type Core1 access peripherals permission configuration register 2.
type RegisterCore1pifpmsconstrain2Type uint32

func (r *RegisterCore1pifpmsconstrain2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1pifpmsconstrain2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1pifpmsconstrain2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1pifpmsconstrain2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1pifpmsconstrain2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0btShift = 0
	RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0btMask  = 0x3
)

// GetCore1pifpmsconstrainworld0bt Core1 access bt permission in world0.
func (r *RegisterCore1pifpmsconstrain2Type) GetCore1pifpmsconstrainworld0bt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0btMask) >> RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0btShift)
}

// SetCore1pifpmsconstrainworld0bt Core1 access bt permission in world0.
func (r *RegisterCore1pifpmsconstrain2Type) SetCore1pifpmsconstrainworld0bt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0btMask)|(uint32(value)<<RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0btShift))
}

const (
	RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0i2cext0Shift = 4
	RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0i2cext0Mask  = 0x30
)

// GetCore1pifpmsconstrainworld0i2cext0 Core1 access i2c_ext0 permission in world0.
func (r *RegisterCore1pifpmsconstrain2Type) GetCore1pifpmsconstrainworld0i2cext0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0i2cext0Mask) >> RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0i2cext0Shift)
}

// SetCore1pifpmsconstrainworld0i2cext0 Core1 access i2c_ext0 permission in world0.
func (r *RegisterCore1pifpmsconstrain2Type) SetCore1pifpmsconstrainworld0i2cext0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0i2cext0Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0i2cext0Shift))
}

const (
	RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0uhci0Shift = 6
	RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0uhci0Mask  = 0xc0
)

// GetCore1pifpmsconstrainworld0uhci0 Core1 access uhci0 permission in world0.
func (r *RegisterCore1pifpmsconstrain2Type) GetCore1pifpmsconstrainworld0uhci0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0uhci0Mask) >> RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0uhci0Shift)
}

// SetCore1pifpmsconstrainworld0uhci0 Core1 access uhci0 permission in world0.
func (r *RegisterCore1pifpmsconstrain2Type) SetCore1pifpmsconstrainworld0uhci0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0uhci0Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0uhci0Shift))
}

const (
	RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0slchostShift = 8
	RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0slchostMask  = 0x300
)

// GetCore1pifpmsconstrainworld0slchost Core1 access slchost permission in world0.
func (r *RegisterCore1pifpmsconstrain2Type) GetCore1pifpmsconstrainworld0slchost() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0slchostMask) >> RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0slchostShift)
}

// SetCore1pifpmsconstrainworld0slchost Core1 access slchost permission in world0.
func (r *RegisterCore1pifpmsconstrain2Type) SetCore1pifpmsconstrainworld0slchost(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0slchostMask)|(uint32(value)<<RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0slchostShift))
}

const (
	RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0rmtShift = 10
	RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0rmtMask  = 0xc00
)

// GetCore1pifpmsconstrainworld0rmt Core1 access rmt permission in world0.
func (r *RegisterCore1pifpmsconstrain2Type) GetCore1pifpmsconstrainworld0rmt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0rmtMask) >> RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0rmtShift)
}

// SetCore1pifpmsconstrainworld0rmt Core1 access rmt permission in world0.
func (r *RegisterCore1pifpmsconstrain2Type) SetCore1pifpmsconstrainworld0rmt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0rmtMask)|(uint32(value)<<RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0rmtShift))
}

const (
	RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0pcntShift = 12
	RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0pcntMask  = 0x3000
)

// GetCore1pifpmsconstrainworld0pcnt Core1 access pcnt permission in world0.
func (r *RegisterCore1pifpmsconstrain2Type) GetCore1pifpmsconstrainworld0pcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0pcntMask) >> RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0pcntShift)
}

// SetCore1pifpmsconstrainworld0pcnt Core1 access pcnt permission in world0.
func (r *RegisterCore1pifpmsconstrain2Type) SetCore1pifpmsconstrainworld0pcnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0pcntMask)|(uint32(value)<<RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0pcntShift))
}

const (
	RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0slcShift = 14
	RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0slcMask  = 0xc000
)

// GetCore1pifpmsconstrainworld0slc Core1 access slc permission in world0.
func (r *RegisterCore1pifpmsconstrain2Type) GetCore1pifpmsconstrainworld0slc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0slcMask) >> RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0slcShift)
}

// SetCore1pifpmsconstrainworld0slc Core1 access slc permission in world0.
func (r *RegisterCore1pifpmsconstrain2Type) SetCore1pifpmsconstrainworld0slc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0slcMask)|(uint32(value)<<RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0slcShift))
}

const (
	RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0ledcShift = 16
	RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0ledcMask  = 0x30000
)

// GetCore1pifpmsconstrainworld0ledc Core1 access ledc permission in world0.
func (r *RegisterCore1pifpmsconstrain2Type) GetCore1pifpmsconstrainworld0ledc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0ledcMask) >> RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0ledcShift)
}

// SetCore1pifpmsconstrainworld0ledc Core1 access ledc permission in world0.
func (r *RegisterCore1pifpmsconstrain2Type) SetCore1pifpmsconstrainworld0ledc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0ledcMask)|(uint32(value)<<RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0ledcShift))
}

const (
	RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0backupShift = 18
	RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0backupMask  = 0xc0000
)

// GetCore1pifpmsconstrainworld0backup Core1 access backup permission in world0.
func (r *RegisterCore1pifpmsconstrain2Type) GetCore1pifpmsconstrainworld0backup() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0backupMask) >> RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0backupShift)
}

// SetCore1pifpmsconstrainworld0backup Core1 access backup permission in world0.
func (r *RegisterCore1pifpmsconstrain2Type) SetCore1pifpmsconstrainworld0backup(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0backupMask)|(uint32(value)<<RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0backupShift))
}

const (
	RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0bbShift = 22
	RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0bbMask  = 0xc00000
)

// GetCore1pifpmsconstrainworld0bb Core1 access bb permission in world0.
func (r *RegisterCore1pifpmsconstrain2Type) GetCore1pifpmsconstrainworld0bb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0bbMask) >> RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0bbShift)
}

// SetCore1pifpmsconstrainworld0bb Core1 access bb permission in world0.
func (r *RegisterCore1pifpmsconstrain2Type) SetCore1pifpmsconstrainworld0bb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0bbMask)|(uint32(value)<<RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0bbShift))
}

const (
	RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0pwm0Shift = 24
	RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0pwm0Mask  = 0x3000000
)

// GetCore1pifpmsconstrainworld0pwm0 Core1 access pwm0 permission in world0.
func (r *RegisterCore1pifpmsconstrain2Type) GetCore1pifpmsconstrainworld0pwm0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0pwm0Mask) >> RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0pwm0Shift)
}

// SetCore1pifpmsconstrainworld0pwm0 Core1 access pwm0 permission in world0.
func (r *RegisterCore1pifpmsconstrain2Type) SetCore1pifpmsconstrainworld0pwm0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0pwm0Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0pwm0Shift))
}

const (
	RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0timergroupShift = 26
	RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0timergroupMask  = 0xc000000
)

// GetCore1pifpmsconstrainworld0timergroup Core1 access timergroup permission in world0.
func (r *RegisterCore1pifpmsconstrain2Type) GetCore1pifpmsconstrainworld0timergroup() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0timergroupMask) >> RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0timergroupShift)
}

// SetCore1pifpmsconstrainworld0timergroup Core1 access timergroup permission in world0.
func (r *RegisterCore1pifpmsconstrain2Type) SetCore1pifpmsconstrainworld0timergroup(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0timergroupMask)|(uint32(value)<<RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0timergroupShift))
}

const (
	RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0timergroup1Shift = 28
	RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0timergroup1Mask  = 0x30000000
)

// GetCore1pifpmsconstrainworld0timergroup1 Core1 access timergroup1 permission in world0.
func (r *RegisterCore1pifpmsconstrain2Type) GetCore1pifpmsconstrainworld0timergroup1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0timergroup1Mask) >> RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0timergroup1Shift)
}

// SetCore1pifpmsconstrainworld0timergroup1 Core1 access timergroup1 permission in world0.
func (r *RegisterCore1pifpmsconstrain2Type) SetCore1pifpmsconstrainworld0timergroup1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0timergroup1Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0timergroup1Shift))
}

const (
	RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0systimerShift = 30
	RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0systimerMask  = 0xc0000000
)

// GetCore1pifpmsconstrainworld0systimer Core1 access systimer permission in world0.
func (r *RegisterCore1pifpmsconstrain2Type) GetCore1pifpmsconstrainworld0systimer() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0systimerMask) >> RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0systimerShift)
}

// SetCore1pifpmsconstrainworld0systimer Core1 access systimer permission in world0.
func (r *RegisterCore1pifpmsconstrain2Type) SetCore1pifpmsconstrainworld0systimer(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0systimerMask)|(uint32(value)<<RegisterCore1pifpmsconstrain2FieldCore1pifpmsconstrainworld0systimerShift))
}

// RegisterCore1pifpmsconstrain3Type Core1 access peripherals permission configuration register 3.
type RegisterCore1pifpmsconstrain3Type uint32

func (r *RegisterCore1pifpmsconstrain3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1pifpmsconstrain3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1pifpmsconstrain3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1pifpmsconstrain3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1pifpmsconstrain3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0spi2Shift = 0
	RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0spi2Mask  = 0x3
)

// GetCore1pifpmsconstrainworld0spi2 Core1 access spi_2 permission in world0.
func (r *RegisterCore1pifpmsconstrain3Type) GetCore1pifpmsconstrainworld0spi2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0spi2Mask) >> RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0spi2Shift)
}

// SetCore1pifpmsconstrainworld0spi2 Core1 access spi_2 permission in world0.
func (r *RegisterCore1pifpmsconstrain3Type) SetCore1pifpmsconstrainworld0spi2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0spi2Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0spi2Shift))
}

const (
	RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0spi3Shift = 2
	RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0spi3Mask  = 0xc
)

// GetCore1pifpmsconstrainworld0spi3 Core1 access spi_3 permission in world0.
func (r *RegisterCore1pifpmsconstrain3Type) GetCore1pifpmsconstrainworld0spi3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0spi3Mask) >> RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0spi3Shift)
}

// SetCore1pifpmsconstrainworld0spi3 Core1 access spi_3 permission in world0.
func (r *RegisterCore1pifpmsconstrain3Type) SetCore1pifpmsconstrainworld0spi3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0spi3Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0spi3Shift))
}

const (
	RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0apbctrlShift = 4
	RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0apbctrlMask  = 0x30
)

// GetCore1pifpmsconstrainworld0apbctrl Core1 access apb_ctrl permission in world0.
func (r *RegisterCore1pifpmsconstrain3Type) GetCore1pifpmsconstrainworld0apbctrl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0apbctrlMask) >> RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0apbctrlShift)
}

// SetCore1pifpmsconstrainworld0apbctrl Core1 access apb_ctrl permission in world0.
func (r *RegisterCore1pifpmsconstrain3Type) SetCore1pifpmsconstrainworld0apbctrl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0apbctrlMask)|(uint32(value)<<RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0apbctrlShift))
}

const (
	RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0i2cext1Shift = 6
	RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0i2cext1Mask  = 0xc0
)

// GetCore1pifpmsconstrainworld0i2cext1 Core1 access i2c_ext1 permission in world0.
func (r *RegisterCore1pifpmsconstrain3Type) GetCore1pifpmsconstrainworld0i2cext1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0i2cext1Mask) >> RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0i2cext1Shift)
}

// SetCore1pifpmsconstrainworld0i2cext1 Core1 access i2c_ext1 permission in world0.
func (r *RegisterCore1pifpmsconstrain3Type) SetCore1pifpmsconstrainworld0i2cext1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0i2cext1Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0i2cext1Shift))
}

const (
	RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0sdiohostShift = 8
	RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0sdiohostMask  = 0x300
)

// GetCore1pifpmsconstrainworld0sdiohost Core1 access sdio_host permission in world0.
func (r *RegisterCore1pifpmsconstrain3Type) GetCore1pifpmsconstrainworld0sdiohost() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0sdiohostMask) >> RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0sdiohostShift)
}

// SetCore1pifpmsconstrainworld0sdiohost Core1 access sdio_host permission in world0.
func (r *RegisterCore1pifpmsconstrain3Type) SetCore1pifpmsconstrainworld0sdiohost(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0sdiohostMask)|(uint32(value)<<RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0sdiohostShift))
}

const (
	RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0canShift = 10
	RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0canMask  = 0xc00
)

// GetCore1pifpmsconstrainworld0can Core1 access can permission in world0.
func (r *RegisterCore1pifpmsconstrain3Type) GetCore1pifpmsconstrainworld0can() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0canMask) >> RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0canShift)
}

// SetCore1pifpmsconstrainworld0can Core1 access can permission in world0.
func (r *RegisterCore1pifpmsconstrain3Type) SetCore1pifpmsconstrainworld0can(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0canMask)|(uint32(value)<<RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0canShift))
}

const (
	RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0pwm1Shift = 12
	RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0pwm1Mask  = 0x3000
)

// GetCore1pifpmsconstrainworld0pwm1 Core1 access pwm1 permission in world0.
func (r *RegisterCore1pifpmsconstrain3Type) GetCore1pifpmsconstrainworld0pwm1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0pwm1Mask) >> RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0pwm1Shift)
}

// SetCore1pifpmsconstrainworld0pwm1 Core1 access pwm1 permission in world0.
func (r *RegisterCore1pifpmsconstrain3Type) SetCore1pifpmsconstrainworld0pwm1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0pwm1Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0pwm1Shift))
}

const (
	RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0i2s1Shift = 14
	RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0i2s1Mask  = 0xc000
)

// GetCore1pifpmsconstrainworld0i2s1 Core1 access i2s1 permission in world0.
func (r *RegisterCore1pifpmsconstrain3Type) GetCore1pifpmsconstrainworld0i2s1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0i2s1Mask) >> RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0i2s1Shift)
}

// SetCore1pifpmsconstrainworld0i2s1 Core1 access i2s1 permission in world0.
func (r *RegisterCore1pifpmsconstrain3Type) SetCore1pifpmsconstrainworld0i2s1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0i2s1Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0i2s1Shift))
}

const (
	RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0uart2Shift = 16
	RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0uart2Mask  = 0x30000
)

// GetCore1pifpmsconstrainworld0uart2 Core1 access uart2 permission in world0.
func (r *RegisterCore1pifpmsconstrain3Type) GetCore1pifpmsconstrainworld0uart2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0uart2Mask) >> RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0uart2Shift)
}

// SetCore1pifpmsconstrainworld0uart2 Core1 access uart2 permission in world0.
func (r *RegisterCore1pifpmsconstrain3Type) SetCore1pifpmsconstrainworld0uart2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0uart2Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0uart2Shift))
}

const (
	RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0rwbtShift = 22
	RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0rwbtMask  = 0xc00000
)

// GetCore1pifpmsconstrainworld0rwbt Core1 access rwbt permission in world0.
func (r *RegisterCore1pifpmsconstrain3Type) GetCore1pifpmsconstrainworld0rwbt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0rwbtMask) >> RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0rwbtShift)
}

// SetCore1pifpmsconstrainworld0rwbt Core1 access rwbt permission in world0.
func (r *RegisterCore1pifpmsconstrain3Type) SetCore1pifpmsconstrainworld0rwbt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0rwbtMask)|(uint32(value)<<RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0rwbtShift))
}

const (
	RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0wifimacShift = 26
	RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0wifimacMask  = 0xc000000
)

// GetCore1pifpmsconstrainworld0wifimac Core1 access wifimac permission in world0.
func (r *RegisterCore1pifpmsconstrain3Type) GetCore1pifpmsconstrainworld0wifimac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0wifimacMask) >> RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0wifimacShift)
}

// SetCore1pifpmsconstrainworld0wifimac Core1 access wifimac permission in world0.
func (r *RegisterCore1pifpmsconstrain3Type) SetCore1pifpmsconstrainworld0wifimac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0wifimacMask)|(uint32(value)<<RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0wifimacShift))
}

const (
	RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0pwrShift = 28
	RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0pwrMask  = 0x30000000
)

// GetCore1pifpmsconstrainworld0pwr Core1 access pwr permission in world0.
func (r *RegisterCore1pifpmsconstrain3Type) GetCore1pifpmsconstrainworld0pwr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0pwrMask) >> RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0pwrShift)
}

// SetCore1pifpmsconstrainworld0pwr Core1 access pwr permission in world0.
func (r *RegisterCore1pifpmsconstrain3Type) SetCore1pifpmsconstrainworld0pwr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0pwrMask)|(uint32(value)<<RegisterCore1pifpmsconstrain3FieldCore1pifpmsconstrainworld0pwrShift))
}

// RegisterCore1pifpmsconstrain4Type Core1 access peripherals permission configuration register 4.
type RegisterCore1pifpmsconstrain4Type uint32

func (r *RegisterCore1pifpmsconstrain4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1pifpmsconstrain4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1pifpmsconstrain4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1pifpmsconstrain4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1pifpmsconstrain4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0usbdeviceShift = 0
	RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0usbdeviceMask  = 0x3
)

// GetCore1pifpmsconstrainworld0usbdevice Core1 access usb_device permission in world0.
func (r *RegisterCore1pifpmsconstrain4Type) GetCore1pifpmsconstrainworld0usbdevice() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0usbdeviceMask) >> RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0usbdeviceShift)
}

// SetCore1pifpmsconstrainworld0usbdevice Core1 access usb_device permission in world0.
func (r *RegisterCore1pifpmsconstrain4Type) SetCore1pifpmsconstrainworld0usbdevice(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0usbdeviceMask)|(uint32(value)<<RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0usbdeviceShift))
}

const (
	RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0usbwrapShift = 2
	RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0usbwrapMask  = 0xc
)

// GetCore1pifpmsconstrainworld0usbwrap Core1 access usb_wrap permission in world0.
func (r *RegisterCore1pifpmsconstrain4Type) GetCore1pifpmsconstrainworld0usbwrap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0usbwrapMask) >> RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0usbwrapShift)
}

// SetCore1pifpmsconstrainworld0usbwrap Core1 access usb_wrap permission in world0.
func (r *RegisterCore1pifpmsconstrain4Type) SetCore1pifpmsconstrainworld0usbwrap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0usbwrapMask)|(uint32(value)<<RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0usbwrapShift))
}

const (
	RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0cryptoperiShift = 4
	RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0cryptoperiMask  = 0x30
)

// GetCore1pifpmsconstrainworld0cryptoperi Core1 access crypto_peri permission in world0.
func (r *RegisterCore1pifpmsconstrain4Type) GetCore1pifpmsconstrainworld0cryptoperi() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0cryptoperiMask) >> RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0cryptoperiShift)
}

// SetCore1pifpmsconstrainworld0cryptoperi Core1 access crypto_peri permission in world0.
func (r *RegisterCore1pifpmsconstrain4Type) SetCore1pifpmsconstrainworld0cryptoperi(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0cryptoperiMask)|(uint32(value)<<RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0cryptoperiShift))
}

const (
	RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0cryptodmaShift = 6
	RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0cryptodmaMask  = 0xc0
)

// GetCore1pifpmsconstrainworld0cryptodma Core1 access crypto_dma permission in world0.
func (r *RegisterCore1pifpmsconstrain4Type) GetCore1pifpmsconstrainworld0cryptodma() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0cryptodmaMask) >> RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0cryptodmaShift)
}

// SetCore1pifpmsconstrainworld0cryptodma Core1 access crypto_dma permission in world0.
func (r *RegisterCore1pifpmsconstrain4Type) SetCore1pifpmsconstrainworld0cryptodma(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0cryptodmaMask)|(uint32(value)<<RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0cryptodmaShift))
}

const (
	RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0apbadcShift = 8
	RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0apbadcMask  = 0x300
)

// GetCore1pifpmsconstrainworld0apbadc Core1 access apb_adc permission in world0.
func (r *RegisterCore1pifpmsconstrain4Type) GetCore1pifpmsconstrainworld0apbadc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0apbadcMask) >> RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0apbadcShift)
}

// SetCore1pifpmsconstrainworld0apbadc Core1 access apb_adc permission in world0.
func (r *RegisterCore1pifpmsconstrain4Type) SetCore1pifpmsconstrainworld0apbadc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0apbadcMask)|(uint32(value)<<RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0apbadcShift))
}

const (
	RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0lcdcamShift = 10
	RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0lcdcamMask  = 0xc00
)

// GetCore1pifpmsconstrainworld0lcdcam Core1 access lcd_cam permission in world0.
func (r *RegisterCore1pifpmsconstrain4Type) GetCore1pifpmsconstrainworld0lcdcam() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0lcdcamMask) >> RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0lcdcamShift)
}

// SetCore1pifpmsconstrainworld0lcdcam Core1 access lcd_cam permission in world0.
func (r *RegisterCore1pifpmsconstrain4Type) SetCore1pifpmsconstrainworld0lcdcam(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0lcdcamMask)|(uint32(value)<<RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0lcdcamShift))
}

const (
	RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0btpwrShift = 12
	RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0btpwrMask  = 0x3000
)

// GetCore1pifpmsconstrainworld0btpwr Core1 access bt_pwr permission in world0.
func (r *RegisterCore1pifpmsconstrain4Type) GetCore1pifpmsconstrainworld0btpwr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0btpwrMask) >> RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0btpwrShift)
}

// SetCore1pifpmsconstrainworld0btpwr Core1 access bt_pwr permission in world0.
func (r *RegisterCore1pifpmsconstrain4Type) SetCore1pifpmsconstrainworld0btpwr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0btpwrMask)|(uint32(value)<<RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0btpwrShift))
}

const (
	RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0usbShift = 14
	RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0usbMask  = 0xc000
)

// GetCore1pifpmsconstrainworld0usb Core1 access usb permission in world0.
func (r *RegisterCore1pifpmsconstrain4Type) GetCore1pifpmsconstrainworld0usb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0usbMask) >> RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0usbShift)
}

// SetCore1pifpmsconstrainworld0usb Core1 access usb permission in world0.
func (r *RegisterCore1pifpmsconstrain4Type) SetCore1pifpmsconstrainworld0usb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0usbMask)|(uint32(value)<<RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0usbShift))
}

const (
	RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0systemShift = 16
	RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0systemMask  = 0x30000
)

// GetCore1pifpmsconstrainworld0system Core1 access system permission in world0.
func (r *RegisterCore1pifpmsconstrain4Type) GetCore1pifpmsconstrainworld0system() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0systemMask) >> RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0systemShift)
}

// SetCore1pifpmsconstrainworld0system Core1 access system permission in world0.
func (r *RegisterCore1pifpmsconstrain4Type) SetCore1pifpmsconstrainworld0system(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0systemMask)|(uint32(value)<<RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0systemShift))
}

const (
	RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0sensitiveShift = 18
	RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0sensitiveMask  = 0xc0000
)

// GetCore1pifpmsconstrainworld0sensitive Core1 access sensitive permission in world0.
func (r *RegisterCore1pifpmsconstrain4Type) GetCore1pifpmsconstrainworld0sensitive() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0sensitiveMask) >> RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0sensitiveShift)
}

// SetCore1pifpmsconstrainworld0sensitive Core1 access sensitive permission in world0.
func (r *RegisterCore1pifpmsconstrain4Type) SetCore1pifpmsconstrainworld0sensitive(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0sensitiveMask)|(uint32(value)<<RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0sensitiveShift))
}

const (
	RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0interruptShift = 20
	RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0interruptMask  = 0x300000
)

// GetCore1pifpmsconstrainworld0interrupt Core1 access interrupt permission in world0.
func (r *RegisterCore1pifpmsconstrain4Type) GetCore1pifpmsconstrainworld0interrupt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0interruptMask) >> RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0interruptShift)
}

// SetCore1pifpmsconstrainworld0interrupt Core1 access interrupt permission in world0.
func (r *RegisterCore1pifpmsconstrain4Type) SetCore1pifpmsconstrainworld0interrupt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0interruptMask)|(uint32(value)<<RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0interruptShift))
}

const (
	RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0dmacopyShift = 22
	RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0dmacopyMask  = 0xc00000
)

// GetCore1pifpmsconstrainworld0dmacopy Core1 access dma_copy permission in world0.
func (r *RegisterCore1pifpmsconstrain4Type) GetCore1pifpmsconstrainworld0dmacopy() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0dmacopyMask) >> RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0dmacopyShift)
}

// SetCore1pifpmsconstrainworld0dmacopy Core1 access dma_copy permission in world0.
func (r *RegisterCore1pifpmsconstrain4Type) SetCore1pifpmsconstrainworld0dmacopy(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0dmacopyMask)|(uint32(value)<<RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0dmacopyShift))
}

const (
	RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0cacheconfigShift = 24
	RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0cacheconfigMask  = 0x3000000
)

// GetCore1pifpmsconstrainworld0cacheconfig Core1 access cache_config permission in world0.
func (r *RegisterCore1pifpmsconstrain4Type) GetCore1pifpmsconstrainworld0cacheconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0cacheconfigMask) >> RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0cacheconfigShift)
}

// SetCore1pifpmsconstrainworld0cacheconfig Core1 access cache_config permission in world0.
func (r *RegisterCore1pifpmsconstrain4Type) SetCore1pifpmsconstrainworld0cacheconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0cacheconfigMask)|(uint32(value)<<RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0cacheconfigShift))
}

const (
	RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0adShift = 26
	RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0adMask  = 0xc000000
)

// GetCore1pifpmsconstrainworld0ad Core1 access ad permission in world0.
func (r *RegisterCore1pifpmsconstrain4Type) GetCore1pifpmsconstrainworld0ad() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0adMask) >> RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0adShift)
}

// SetCore1pifpmsconstrainworld0ad Core1 access ad permission in world0.
func (r *RegisterCore1pifpmsconstrain4Type) SetCore1pifpmsconstrainworld0ad(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0adMask)|(uint32(value)<<RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0adShift))
}

const (
	RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0dioShift = 28
	RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0dioMask  = 0x30000000
)

// GetCore1pifpmsconstrainworld0dio Core1 access dio permission in world0.
func (r *RegisterCore1pifpmsconstrain4Type) GetCore1pifpmsconstrainworld0dio() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0dioMask) >> RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0dioShift)
}

// SetCore1pifpmsconstrainworld0dio Core1 access dio permission in world0.
func (r *RegisterCore1pifpmsconstrain4Type) SetCore1pifpmsconstrainworld0dio(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0dioMask)|(uint32(value)<<RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0dioShift))
}

const (
	RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0worldcontrollerShift = 30
	RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0worldcontrollerMask  = 0xc0000000
)

// GetCore1pifpmsconstrainworld0worldcontroller Core1 access world_controller permission in world0.
func (r *RegisterCore1pifpmsconstrain4Type) GetCore1pifpmsconstrainworld0worldcontroller() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0worldcontrollerMask) >> RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0worldcontrollerShift)
}

// SetCore1pifpmsconstrainworld0worldcontroller Core1 access world_controller permission in world0.
func (r *RegisterCore1pifpmsconstrain4Type) SetCore1pifpmsconstrainworld0worldcontroller(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0worldcontrollerMask)|(uint32(value)<<RegisterCore1pifpmsconstrain4FieldCore1pifpmsconstrainworld0worldcontrollerShift))
}

// RegisterCore1pifpmsconstrain5Type Core1 access peripherals permission configuration register 5.
type RegisterCore1pifpmsconstrain5Type uint32

func (r *RegisterCore1pifpmsconstrain5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1pifpmsconstrain5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1pifpmsconstrain5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1pifpmsconstrain5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1pifpmsconstrain5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1uartShift = 0
	RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1uartMask  = 0x3
)

// GetCore1pifpmsconstrainworld1uart Core1 access uart permission in world1.
func (r *RegisterCore1pifpmsconstrain5Type) GetCore1pifpmsconstrainworld1uart() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1uartMask) >> RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1uartShift)
}

// SetCore1pifpmsconstrainworld1uart Core1 access uart permission in world1.
func (r *RegisterCore1pifpmsconstrain5Type) SetCore1pifpmsconstrainworld1uart(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1uartMask)|(uint32(value)<<RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1uartShift))
}

const (
	RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1g0spi1Shift = 2
	RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1g0spi1Mask  = 0xc
)

// GetCore1pifpmsconstrainworld1g0spi1 Core1 access g0spi_1 permission in world1.
func (r *RegisterCore1pifpmsconstrain5Type) GetCore1pifpmsconstrainworld1g0spi1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1g0spi1Mask) >> RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1g0spi1Shift)
}

// SetCore1pifpmsconstrainworld1g0spi1 Core1 access g0spi_1 permission in world1.
func (r *RegisterCore1pifpmsconstrain5Type) SetCore1pifpmsconstrainworld1g0spi1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1g0spi1Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1g0spi1Shift))
}

const (
	RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1g0spi0Shift = 4
	RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1g0spi0Mask  = 0x30
)

// GetCore1pifpmsconstrainworld1g0spi0 Core1 access g0spi_0 permission in world1.
func (r *RegisterCore1pifpmsconstrain5Type) GetCore1pifpmsconstrainworld1g0spi0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1g0spi0Mask) >> RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1g0spi0Shift)
}

// SetCore1pifpmsconstrainworld1g0spi0 Core1 access g0spi_0 permission in world1.
func (r *RegisterCore1pifpmsconstrain5Type) SetCore1pifpmsconstrainworld1g0spi0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1g0spi0Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1g0spi0Shift))
}

const (
	RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1gpioShift = 6
	RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1gpioMask  = 0xc0
)

// GetCore1pifpmsconstrainworld1gpio Core1 access gpio permission in world1.
func (r *RegisterCore1pifpmsconstrain5Type) GetCore1pifpmsconstrainworld1gpio() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1gpioMask) >> RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1gpioShift)
}

// SetCore1pifpmsconstrainworld1gpio Core1 access gpio permission in world1.
func (r *RegisterCore1pifpmsconstrain5Type) SetCore1pifpmsconstrainworld1gpio(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1gpioMask)|(uint32(value)<<RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1gpioShift))
}

const (
	RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1fe2Shift = 8
	RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1fe2Mask  = 0x300
)

// GetCore1pifpmsconstrainworld1fe2 Core1 access fe2 permission in world1.
func (r *RegisterCore1pifpmsconstrain5Type) GetCore1pifpmsconstrainworld1fe2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1fe2Mask) >> RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1fe2Shift)
}

// SetCore1pifpmsconstrainworld1fe2 Core1 access fe2 permission in world1.
func (r *RegisterCore1pifpmsconstrain5Type) SetCore1pifpmsconstrainworld1fe2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1fe2Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1fe2Shift))
}

const (
	RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1feShift = 10
	RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1feMask  = 0xc00
)

// GetCore1pifpmsconstrainworld1fe Core1 access fe permission in world1.
func (r *RegisterCore1pifpmsconstrain5Type) GetCore1pifpmsconstrainworld1fe() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1feMask) >> RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1feShift)
}

// SetCore1pifpmsconstrainworld1fe Core1 access fe permission in world1.
func (r *RegisterCore1pifpmsconstrain5Type) SetCore1pifpmsconstrainworld1fe(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1feMask)|(uint32(value)<<RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1feShift))
}

const (
	RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1rtcShift = 14
	RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1rtcMask  = 0xc000
)

// GetCore1pifpmsconstrainworld1rtc Core1 access rtc permission in world1.
func (r *RegisterCore1pifpmsconstrain5Type) GetCore1pifpmsconstrainworld1rtc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1rtcMask) >> RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1rtcShift)
}

// SetCore1pifpmsconstrainworld1rtc Core1 access rtc permission in world1.
func (r *RegisterCore1pifpmsconstrain5Type) SetCore1pifpmsconstrainworld1rtc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1rtcMask)|(uint32(value)<<RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1rtcShift))
}

const (
	RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1iomuxShift = 16
	RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1iomuxMask  = 0x30000
)

// GetCore1pifpmsconstrainworld1iomux Core1 access io_mux permission in world1.
func (r *RegisterCore1pifpmsconstrain5Type) GetCore1pifpmsconstrainworld1iomux() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1iomuxMask) >> RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1iomuxShift)
}

// SetCore1pifpmsconstrainworld1iomux Core1 access io_mux permission in world1.
func (r *RegisterCore1pifpmsconstrain5Type) SetCore1pifpmsconstrainworld1iomux(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1iomuxMask)|(uint32(value)<<RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1iomuxShift))
}

const (
	RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1hinfShift = 20
	RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1hinfMask  = 0x300000
)

// GetCore1pifpmsconstrainworld1hinf Core1 access hinf permission in world1.
func (r *RegisterCore1pifpmsconstrain5Type) GetCore1pifpmsconstrainworld1hinf() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1hinfMask) >> RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1hinfShift)
}

// SetCore1pifpmsconstrainworld1hinf Core1 access hinf permission in world1.
func (r *RegisterCore1pifpmsconstrain5Type) SetCore1pifpmsconstrainworld1hinf(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1hinfMask)|(uint32(value)<<RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1hinfShift))
}

const (
	RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1miscShift = 24
	RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1miscMask  = 0x3000000
)

// GetCore1pifpmsconstrainworld1misc Core1 access misc permission in world1.
func (r *RegisterCore1pifpmsconstrain5Type) GetCore1pifpmsconstrainworld1misc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1miscMask) >> RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1miscShift)
}

// SetCore1pifpmsconstrainworld1misc Core1 access misc permission in world1.
func (r *RegisterCore1pifpmsconstrain5Type) SetCore1pifpmsconstrainworld1misc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1miscMask)|(uint32(value)<<RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1miscShift))
}

const (
	RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1i2cShift = 26
	RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1i2cMask  = 0xc000000
)

// GetCore1pifpmsconstrainworld1i2c Core1 access i2c permission in world1.
func (r *RegisterCore1pifpmsconstrain5Type) GetCore1pifpmsconstrainworld1i2c() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1i2cMask) >> RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1i2cShift)
}

// SetCore1pifpmsconstrainworld1i2c Core1 access i2c permission in world1.
func (r *RegisterCore1pifpmsconstrain5Type) SetCore1pifpmsconstrainworld1i2c(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1i2cMask)|(uint32(value)<<RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1i2cShift))
}

const (
	RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1i2s0Shift = 28
	RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1i2s0Mask  = 0x30000000
)

// GetCore1pifpmsconstrainworld1i2s0 Core1 access i2s0 permission in world1.
func (r *RegisterCore1pifpmsconstrain5Type) GetCore1pifpmsconstrainworld1i2s0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1i2s0Mask) >> RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1i2s0Shift)
}

// SetCore1pifpmsconstrainworld1i2s0 Core1 access i2s0 permission in world1.
func (r *RegisterCore1pifpmsconstrain5Type) SetCore1pifpmsconstrainworld1i2s0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1i2s0Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1i2s0Shift))
}

const (
	RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1uart1Shift = 30
	RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1uart1Mask  = 0xc0000000
)

// GetCore1pifpmsconstrainworld1uart1 Core1 access uart1 permission in world1.
func (r *RegisterCore1pifpmsconstrain5Type) GetCore1pifpmsconstrainworld1uart1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1uart1Mask) >> RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1uart1Shift)
}

// SetCore1pifpmsconstrainworld1uart1 Core1 access uart1 permission in world1.
func (r *RegisterCore1pifpmsconstrain5Type) SetCore1pifpmsconstrainworld1uart1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1uart1Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain5FieldCore1pifpmsconstrainworld1uart1Shift))
}

// RegisterCore1pifpmsconstrain6Type Core1 access peripherals permission configuration register 6.
type RegisterCore1pifpmsconstrain6Type uint32

func (r *RegisterCore1pifpmsconstrain6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1pifpmsconstrain6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1pifpmsconstrain6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1pifpmsconstrain6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1pifpmsconstrain6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1btShift = 0
	RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1btMask  = 0x3
)

// GetCore1pifpmsconstrainworld1bt Core1 access bt permission in world1.
func (r *RegisterCore1pifpmsconstrain6Type) GetCore1pifpmsconstrainworld1bt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1btMask) >> RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1btShift)
}

// SetCore1pifpmsconstrainworld1bt Core1 access bt permission in world1.
func (r *RegisterCore1pifpmsconstrain6Type) SetCore1pifpmsconstrainworld1bt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1btMask)|(uint32(value)<<RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1btShift))
}

const (
	RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1i2cext0Shift = 4
	RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1i2cext0Mask  = 0x30
)

// GetCore1pifpmsconstrainworld1i2cext0 Core1 access i2c_ext0 permission in world1.
func (r *RegisterCore1pifpmsconstrain6Type) GetCore1pifpmsconstrainworld1i2cext0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1i2cext0Mask) >> RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1i2cext0Shift)
}

// SetCore1pifpmsconstrainworld1i2cext0 Core1 access i2c_ext0 permission in world1.
func (r *RegisterCore1pifpmsconstrain6Type) SetCore1pifpmsconstrainworld1i2cext0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1i2cext0Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1i2cext0Shift))
}

const (
	RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1uhci0Shift = 6
	RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1uhci0Mask  = 0xc0
)

// GetCore1pifpmsconstrainworld1uhci0 Core1 access uhci0 permission in world1.
func (r *RegisterCore1pifpmsconstrain6Type) GetCore1pifpmsconstrainworld1uhci0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1uhci0Mask) >> RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1uhci0Shift)
}

// SetCore1pifpmsconstrainworld1uhci0 Core1 access uhci0 permission in world1.
func (r *RegisterCore1pifpmsconstrain6Type) SetCore1pifpmsconstrainworld1uhci0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1uhci0Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1uhci0Shift))
}

const (
	RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1slchostShift = 8
	RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1slchostMask  = 0x300
)

// GetCore1pifpmsconstrainworld1slchost Core1 access slchost permission in world1.
func (r *RegisterCore1pifpmsconstrain6Type) GetCore1pifpmsconstrainworld1slchost() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1slchostMask) >> RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1slchostShift)
}

// SetCore1pifpmsconstrainworld1slchost Core1 access slchost permission in world1.
func (r *RegisterCore1pifpmsconstrain6Type) SetCore1pifpmsconstrainworld1slchost(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1slchostMask)|(uint32(value)<<RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1slchostShift))
}

const (
	RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1rmtShift = 10
	RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1rmtMask  = 0xc00
)

// GetCore1pifpmsconstrainworld1rmt Core1 access rmt permission in world1.
func (r *RegisterCore1pifpmsconstrain6Type) GetCore1pifpmsconstrainworld1rmt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1rmtMask) >> RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1rmtShift)
}

// SetCore1pifpmsconstrainworld1rmt Core1 access rmt permission in world1.
func (r *RegisterCore1pifpmsconstrain6Type) SetCore1pifpmsconstrainworld1rmt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1rmtMask)|(uint32(value)<<RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1rmtShift))
}

const (
	RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1pcntShift = 12
	RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1pcntMask  = 0x3000
)

// GetCore1pifpmsconstrainworld1pcnt Core1 access pcnt permission in world1.
func (r *RegisterCore1pifpmsconstrain6Type) GetCore1pifpmsconstrainworld1pcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1pcntMask) >> RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1pcntShift)
}

// SetCore1pifpmsconstrainworld1pcnt Core1 access pcnt permission in world1.
func (r *RegisterCore1pifpmsconstrain6Type) SetCore1pifpmsconstrainworld1pcnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1pcntMask)|(uint32(value)<<RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1pcntShift))
}

const (
	RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1slcShift = 14
	RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1slcMask  = 0xc000
)

// GetCore1pifpmsconstrainworld1slc Core1 access slc permission in world1.
func (r *RegisterCore1pifpmsconstrain6Type) GetCore1pifpmsconstrainworld1slc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1slcMask) >> RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1slcShift)
}

// SetCore1pifpmsconstrainworld1slc Core1 access slc permission in world1.
func (r *RegisterCore1pifpmsconstrain6Type) SetCore1pifpmsconstrainworld1slc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1slcMask)|(uint32(value)<<RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1slcShift))
}

const (
	RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1ledcShift = 16
	RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1ledcMask  = 0x30000
)

// GetCore1pifpmsconstrainworld1ledc Core1 access ledc permission in world1.
func (r *RegisterCore1pifpmsconstrain6Type) GetCore1pifpmsconstrainworld1ledc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1ledcMask) >> RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1ledcShift)
}

// SetCore1pifpmsconstrainworld1ledc Core1 access ledc permission in world1.
func (r *RegisterCore1pifpmsconstrain6Type) SetCore1pifpmsconstrainworld1ledc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1ledcMask)|(uint32(value)<<RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1ledcShift))
}

const (
	RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1backupShift = 18
	RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1backupMask  = 0xc0000
)

// GetCore1pifpmsconstrainworld1backup Core1 access backup permission in world1.
func (r *RegisterCore1pifpmsconstrain6Type) GetCore1pifpmsconstrainworld1backup() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1backupMask) >> RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1backupShift)
}

// SetCore1pifpmsconstrainworld1backup Core1 access backup permission in world1.
func (r *RegisterCore1pifpmsconstrain6Type) SetCore1pifpmsconstrainworld1backup(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1backupMask)|(uint32(value)<<RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1backupShift))
}

const (
	RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1bbShift = 22
	RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1bbMask  = 0xc00000
)

// GetCore1pifpmsconstrainworld1bb Core1 access bb permission in world1.
func (r *RegisterCore1pifpmsconstrain6Type) GetCore1pifpmsconstrainworld1bb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1bbMask) >> RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1bbShift)
}

// SetCore1pifpmsconstrainworld1bb Core1 access bb permission in world1.
func (r *RegisterCore1pifpmsconstrain6Type) SetCore1pifpmsconstrainworld1bb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1bbMask)|(uint32(value)<<RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1bbShift))
}

const (
	RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1pwm0Shift = 24
	RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1pwm0Mask  = 0x3000000
)

// GetCore1pifpmsconstrainworld1pwm0 Core1 access pwm0 permission in world1.
func (r *RegisterCore1pifpmsconstrain6Type) GetCore1pifpmsconstrainworld1pwm0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1pwm0Mask) >> RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1pwm0Shift)
}

// SetCore1pifpmsconstrainworld1pwm0 Core1 access pwm0 permission in world1.
func (r *RegisterCore1pifpmsconstrain6Type) SetCore1pifpmsconstrainworld1pwm0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1pwm0Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1pwm0Shift))
}

const (
	RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1timergroupShift = 26
	RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1timergroupMask  = 0xc000000
)

// GetCore1pifpmsconstrainworld1timergroup Core1 access timergroup permission in world1.
func (r *RegisterCore1pifpmsconstrain6Type) GetCore1pifpmsconstrainworld1timergroup() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1timergroupMask) >> RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1timergroupShift)
}

// SetCore1pifpmsconstrainworld1timergroup Core1 access timergroup permission in world1.
func (r *RegisterCore1pifpmsconstrain6Type) SetCore1pifpmsconstrainworld1timergroup(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1timergroupMask)|(uint32(value)<<RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1timergroupShift))
}

const (
	RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1timergroup1Shift = 28
	RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1timergroup1Mask  = 0x30000000
)

// GetCore1pifpmsconstrainworld1timergroup1 Core1 access timergroup1 permission in world1.
func (r *RegisterCore1pifpmsconstrain6Type) GetCore1pifpmsconstrainworld1timergroup1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1timergroup1Mask) >> RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1timergroup1Shift)
}

// SetCore1pifpmsconstrainworld1timergroup1 Core1 access timergroup1 permission in world1.
func (r *RegisterCore1pifpmsconstrain6Type) SetCore1pifpmsconstrainworld1timergroup1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1timergroup1Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1timergroup1Shift))
}

const (
	RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1systimerShift = 30
	RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1systimerMask  = 0xc0000000
)

// GetCore1pifpmsconstrainworld1systimer Core1 access systimer permission in world1.
func (r *RegisterCore1pifpmsconstrain6Type) GetCore1pifpmsconstrainworld1systimer() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1systimerMask) >> RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1systimerShift)
}

// SetCore1pifpmsconstrainworld1systimer Core1 access systimer permission in world1.
func (r *RegisterCore1pifpmsconstrain6Type) SetCore1pifpmsconstrainworld1systimer(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1systimerMask)|(uint32(value)<<RegisterCore1pifpmsconstrain6FieldCore1pifpmsconstrainworld1systimerShift))
}

// RegisterCore1pifpmsconstrain7Type Core1 access peripherals permission configuration register 7.
type RegisterCore1pifpmsconstrain7Type uint32

func (r *RegisterCore1pifpmsconstrain7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1pifpmsconstrain7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1pifpmsconstrain7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1pifpmsconstrain7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1pifpmsconstrain7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1spi2Shift = 0
	RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1spi2Mask  = 0x3
)

// GetCore1pifpmsconstrainworld1spi2 Core1 access spi_2 permission in world1.
func (r *RegisterCore1pifpmsconstrain7Type) GetCore1pifpmsconstrainworld1spi2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1spi2Mask) >> RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1spi2Shift)
}

// SetCore1pifpmsconstrainworld1spi2 Core1 access spi_2 permission in world1.
func (r *RegisterCore1pifpmsconstrain7Type) SetCore1pifpmsconstrainworld1spi2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1spi2Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1spi2Shift))
}

const (
	RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1spi3Shift = 2
	RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1spi3Mask  = 0xc
)

// GetCore1pifpmsconstrainworld1spi3 Core1 access spi_3 permission in world1.
func (r *RegisterCore1pifpmsconstrain7Type) GetCore1pifpmsconstrainworld1spi3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1spi3Mask) >> RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1spi3Shift)
}

// SetCore1pifpmsconstrainworld1spi3 Core1 access spi_3 permission in world1.
func (r *RegisterCore1pifpmsconstrain7Type) SetCore1pifpmsconstrainworld1spi3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1spi3Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1spi3Shift))
}

const (
	RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1apbctrlShift = 4
	RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1apbctrlMask  = 0x30
)

// GetCore1pifpmsconstrainworld1apbctrl Core1 access apb_ctrl permission in world1.
func (r *RegisterCore1pifpmsconstrain7Type) GetCore1pifpmsconstrainworld1apbctrl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1apbctrlMask) >> RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1apbctrlShift)
}

// SetCore1pifpmsconstrainworld1apbctrl Core1 access apb_ctrl permission in world1.
func (r *RegisterCore1pifpmsconstrain7Type) SetCore1pifpmsconstrainworld1apbctrl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1apbctrlMask)|(uint32(value)<<RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1apbctrlShift))
}

const (
	RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1i2cext1Shift = 6
	RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1i2cext1Mask  = 0xc0
)

// GetCore1pifpmsconstrainworld1i2cext1 Core1 access i2c_ext1 permission in world1.
func (r *RegisterCore1pifpmsconstrain7Type) GetCore1pifpmsconstrainworld1i2cext1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1i2cext1Mask) >> RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1i2cext1Shift)
}

// SetCore1pifpmsconstrainworld1i2cext1 Core1 access i2c_ext1 permission in world1.
func (r *RegisterCore1pifpmsconstrain7Type) SetCore1pifpmsconstrainworld1i2cext1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1i2cext1Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1i2cext1Shift))
}

const (
	RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1sdiohostShift = 8
	RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1sdiohostMask  = 0x300
)

// GetCore1pifpmsconstrainworld1sdiohost Core1 access sdio_host permission in world1.
func (r *RegisterCore1pifpmsconstrain7Type) GetCore1pifpmsconstrainworld1sdiohost() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1sdiohostMask) >> RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1sdiohostShift)
}

// SetCore1pifpmsconstrainworld1sdiohost Core1 access sdio_host permission in world1.
func (r *RegisterCore1pifpmsconstrain7Type) SetCore1pifpmsconstrainworld1sdiohost(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1sdiohostMask)|(uint32(value)<<RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1sdiohostShift))
}

const (
	RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1canShift = 10
	RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1canMask  = 0xc00
)

// GetCore1pifpmsconstrainworld1can Core1 access can permission in world1.
func (r *RegisterCore1pifpmsconstrain7Type) GetCore1pifpmsconstrainworld1can() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1canMask) >> RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1canShift)
}

// SetCore1pifpmsconstrainworld1can Core1 access can permission in world1.
func (r *RegisterCore1pifpmsconstrain7Type) SetCore1pifpmsconstrainworld1can(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1canMask)|(uint32(value)<<RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1canShift))
}

const (
	RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1pwm1Shift = 12
	RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1pwm1Mask  = 0x3000
)

// GetCore1pifpmsconstrainworld1pwm1 Core1 access pwm1 permission in world1.
func (r *RegisterCore1pifpmsconstrain7Type) GetCore1pifpmsconstrainworld1pwm1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1pwm1Mask) >> RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1pwm1Shift)
}

// SetCore1pifpmsconstrainworld1pwm1 Core1 access pwm1 permission in world1.
func (r *RegisterCore1pifpmsconstrain7Type) SetCore1pifpmsconstrainworld1pwm1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1pwm1Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1pwm1Shift))
}

const (
	RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1i2s1Shift = 14
	RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1i2s1Mask  = 0xc000
)

// GetCore1pifpmsconstrainworld1i2s1 Core1 access i2s1 permission in world1.
func (r *RegisterCore1pifpmsconstrain7Type) GetCore1pifpmsconstrainworld1i2s1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1i2s1Mask) >> RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1i2s1Shift)
}

// SetCore1pifpmsconstrainworld1i2s1 Core1 access i2s1 permission in world1.
func (r *RegisterCore1pifpmsconstrain7Type) SetCore1pifpmsconstrainworld1i2s1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1i2s1Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1i2s1Shift))
}

const (
	RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1uart2Shift = 16
	RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1uart2Mask  = 0x30000
)

// GetCore1pifpmsconstrainworld1uart2 Core1 access uart2 permission in world1.
func (r *RegisterCore1pifpmsconstrain7Type) GetCore1pifpmsconstrainworld1uart2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1uart2Mask) >> RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1uart2Shift)
}

// SetCore1pifpmsconstrainworld1uart2 Core1 access uart2 permission in world1.
func (r *RegisterCore1pifpmsconstrain7Type) SetCore1pifpmsconstrainworld1uart2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1uart2Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1uart2Shift))
}

const (
	RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1rwbtShift = 22
	RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1rwbtMask  = 0xc00000
)

// GetCore1pifpmsconstrainworld1rwbt Core1 access rwbt permission in world1.
func (r *RegisterCore1pifpmsconstrain7Type) GetCore1pifpmsconstrainworld1rwbt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1rwbtMask) >> RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1rwbtShift)
}

// SetCore1pifpmsconstrainworld1rwbt Core1 access rwbt permission in world1.
func (r *RegisterCore1pifpmsconstrain7Type) SetCore1pifpmsconstrainworld1rwbt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1rwbtMask)|(uint32(value)<<RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1rwbtShift))
}

const (
	RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1wifimacShift = 26
	RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1wifimacMask  = 0xc000000
)

// GetCore1pifpmsconstrainworld1wifimac Core1 access wifimac permission in world1.
func (r *RegisterCore1pifpmsconstrain7Type) GetCore1pifpmsconstrainworld1wifimac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1wifimacMask) >> RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1wifimacShift)
}

// SetCore1pifpmsconstrainworld1wifimac Core1 access wifimac permission in world1.
func (r *RegisterCore1pifpmsconstrain7Type) SetCore1pifpmsconstrainworld1wifimac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1wifimacMask)|(uint32(value)<<RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1wifimacShift))
}

const (
	RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1pwrShift = 28
	RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1pwrMask  = 0x30000000
)

// GetCore1pifpmsconstrainworld1pwr Core1 access pwr permission in world1.
func (r *RegisterCore1pifpmsconstrain7Type) GetCore1pifpmsconstrainworld1pwr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1pwrMask) >> RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1pwrShift)
}

// SetCore1pifpmsconstrainworld1pwr Core1 access pwr permission in world1.
func (r *RegisterCore1pifpmsconstrain7Type) SetCore1pifpmsconstrainworld1pwr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1pwrMask)|(uint32(value)<<RegisterCore1pifpmsconstrain7FieldCore1pifpmsconstrainworld1pwrShift))
}

// RegisterCore1pifpmsconstrain8Type Core1 access peripherals permission configuration register 8.
type RegisterCore1pifpmsconstrain8Type uint32

func (r *RegisterCore1pifpmsconstrain8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1pifpmsconstrain8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1pifpmsconstrain8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1pifpmsconstrain8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1pifpmsconstrain8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1usbdeviceShift = 0
	RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1usbdeviceMask  = 0x3
)

// GetCore1pifpmsconstrainworld1usbdevice Core1 access usb_device permission in world1.
func (r *RegisterCore1pifpmsconstrain8Type) GetCore1pifpmsconstrainworld1usbdevice() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1usbdeviceMask) >> RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1usbdeviceShift)
}

// SetCore1pifpmsconstrainworld1usbdevice Core1 access usb_device permission in world1.
func (r *RegisterCore1pifpmsconstrain8Type) SetCore1pifpmsconstrainworld1usbdevice(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1usbdeviceMask)|(uint32(value)<<RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1usbdeviceShift))
}

const (
	RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1usbwrapShift = 2
	RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1usbwrapMask  = 0xc
)

// GetCore1pifpmsconstrainworld1usbwrap Core1 access usb_wrap permission in world1.
func (r *RegisterCore1pifpmsconstrain8Type) GetCore1pifpmsconstrainworld1usbwrap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1usbwrapMask) >> RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1usbwrapShift)
}

// SetCore1pifpmsconstrainworld1usbwrap Core1 access usb_wrap permission in world1.
func (r *RegisterCore1pifpmsconstrain8Type) SetCore1pifpmsconstrainworld1usbwrap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1usbwrapMask)|(uint32(value)<<RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1usbwrapShift))
}

const (
	RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1cryptoperiShift = 4
	RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1cryptoperiMask  = 0x30
)

// GetCore1pifpmsconstrainworld1cryptoperi Core1 access crypto_peri permission in world1.
func (r *RegisterCore1pifpmsconstrain8Type) GetCore1pifpmsconstrainworld1cryptoperi() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1cryptoperiMask) >> RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1cryptoperiShift)
}

// SetCore1pifpmsconstrainworld1cryptoperi Core1 access crypto_peri permission in world1.
func (r *RegisterCore1pifpmsconstrain8Type) SetCore1pifpmsconstrainworld1cryptoperi(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1cryptoperiMask)|(uint32(value)<<RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1cryptoperiShift))
}

const (
	RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1cryptodmaShift = 6
	RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1cryptodmaMask  = 0xc0
)

// GetCore1pifpmsconstrainworld1cryptodma Core1 access crypto_dma permission in world1.
func (r *RegisterCore1pifpmsconstrain8Type) GetCore1pifpmsconstrainworld1cryptodma() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1cryptodmaMask) >> RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1cryptodmaShift)
}

// SetCore1pifpmsconstrainworld1cryptodma Core1 access crypto_dma permission in world1.
func (r *RegisterCore1pifpmsconstrain8Type) SetCore1pifpmsconstrainworld1cryptodma(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1cryptodmaMask)|(uint32(value)<<RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1cryptodmaShift))
}

const (
	RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1apbadcShift = 8
	RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1apbadcMask  = 0x300
)

// GetCore1pifpmsconstrainworld1apbadc Core1 access apb_adc permission in world1.
func (r *RegisterCore1pifpmsconstrain8Type) GetCore1pifpmsconstrainworld1apbadc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1apbadcMask) >> RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1apbadcShift)
}

// SetCore1pifpmsconstrainworld1apbadc Core1 access apb_adc permission in world1.
func (r *RegisterCore1pifpmsconstrain8Type) SetCore1pifpmsconstrainworld1apbadc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1apbadcMask)|(uint32(value)<<RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1apbadcShift))
}

const (
	RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1lcdcamShift = 10
	RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1lcdcamMask  = 0xc00
)

// GetCore1pifpmsconstrainworld1lcdcam Core1 access lcd_cam permission in world1.
func (r *RegisterCore1pifpmsconstrain8Type) GetCore1pifpmsconstrainworld1lcdcam() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1lcdcamMask) >> RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1lcdcamShift)
}

// SetCore1pifpmsconstrainworld1lcdcam Core1 access lcd_cam permission in world1.
func (r *RegisterCore1pifpmsconstrain8Type) SetCore1pifpmsconstrainworld1lcdcam(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1lcdcamMask)|(uint32(value)<<RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1lcdcamShift))
}

const (
	RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1btpwrShift = 12
	RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1btpwrMask  = 0x3000
)

// GetCore1pifpmsconstrainworld1btpwr Core1 access bt_pwr permission in world1.
func (r *RegisterCore1pifpmsconstrain8Type) GetCore1pifpmsconstrainworld1btpwr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1btpwrMask) >> RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1btpwrShift)
}

// SetCore1pifpmsconstrainworld1btpwr Core1 access bt_pwr permission in world1.
func (r *RegisterCore1pifpmsconstrain8Type) SetCore1pifpmsconstrainworld1btpwr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1btpwrMask)|(uint32(value)<<RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1btpwrShift))
}

const (
	RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1usbShift = 14
	RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1usbMask  = 0xc000
)

// GetCore1pifpmsconstrainworld1usb Core1 access usb permission in world1.
func (r *RegisterCore1pifpmsconstrain8Type) GetCore1pifpmsconstrainworld1usb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1usbMask) >> RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1usbShift)
}

// SetCore1pifpmsconstrainworld1usb Core1 access usb permission in world1.
func (r *RegisterCore1pifpmsconstrain8Type) SetCore1pifpmsconstrainworld1usb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1usbMask)|(uint32(value)<<RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1usbShift))
}

const (
	RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1systemShift = 16
	RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1systemMask  = 0x30000
)

// GetCore1pifpmsconstrainworld1system Core1 access system permission in world1.
func (r *RegisterCore1pifpmsconstrain8Type) GetCore1pifpmsconstrainworld1system() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1systemMask) >> RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1systemShift)
}

// SetCore1pifpmsconstrainworld1system Core1 access system permission in world1.
func (r *RegisterCore1pifpmsconstrain8Type) SetCore1pifpmsconstrainworld1system(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1systemMask)|(uint32(value)<<RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1systemShift))
}

const (
	RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1sensitiveShift = 18
	RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1sensitiveMask  = 0xc0000
)

// GetCore1pifpmsconstrainworld1sensitive Core1 access sensitive permission in world1.
func (r *RegisterCore1pifpmsconstrain8Type) GetCore1pifpmsconstrainworld1sensitive() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1sensitiveMask) >> RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1sensitiveShift)
}

// SetCore1pifpmsconstrainworld1sensitive Core1 access sensitive permission in world1.
func (r *RegisterCore1pifpmsconstrain8Type) SetCore1pifpmsconstrainworld1sensitive(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1sensitiveMask)|(uint32(value)<<RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1sensitiveShift))
}

const (
	RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1interruptShift = 20
	RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1interruptMask  = 0x300000
)

// GetCore1pifpmsconstrainworld1interrupt Core1 access interrupt permission in world1.
func (r *RegisterCore1pifpmsconstrain8Type) GetCore1pifpmsconstrainworld1interrupt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1interruptMask) >> RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1interruptShift)
}

// SetCore1pifpmsconstrainworld1interrupt Core1 access interrupt permission in world1.
func (r *RegisterCore1pifpmsconstrain8Type) SetCore1pifpmsconstrainworld1interrupt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1interruptMask)|(uint32(value)<<RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1interruptShift))
}

const (
	RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1dmacopyShift = 22
	RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1dmacopyMask  = 0xc00000
)

// GetCore1pifpmsconstrainworld1dmacopy Core1 access dma_copy permission in world1.
func (r *RegisterCore1pifpmsconstrain8Type) GetCore1pifpmsconstrainworld1dmacopy() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1dmacopyMask) >> RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1dmacopyShift)
}

// SetCore1pifpmsconstrainworld1dmacopy Core1 access dma_copy permission in world1.
func (r *RegisterCore1pifpmsconstrain8Type) SetCore1pifpmsconstrainworld1dmacopy(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1dmacopyMask)|(uint32(value)<<RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1dmacopyShift))
}

const (
	RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1cacheconfigShift = 24
	RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1cacheconfigMask  = 0x3000000
)

// GetCore1pifpmsconstrainworld1cacheconfig Core1 access cache_config permission in world1.
func (r *RegisterCore1pifpmsconstrain8Type) GetCore1pifpmsconstrainworld1cacheconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1cacheconfigMask) >> RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1cacheconfigShift)
}

// SetCore1pifpmsconstrainworld1cacheconfig Core1 access cache_config permission in world1.
func (r *RegisterCore1pifpmsconstrain8Type) SetCore1pifpmsconstrainworld1cacheconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1cacheconfigMask)|(uint32(value)<<RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1cacheconfigShift))
}

const (
	RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1adShift = 26
	RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1adMask  = 0xc000000
)

// GetCore1pifpmsconstrainworld1ad Core1 access ad permission in world1.
func (r *RegisterCore1pifpmsconstrain8Type) GetCore1pifpmsconstrainworld1ad() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1adMask) >> RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1adShift)
}

// SetCore1pifpmsconstrainworld1ad Core1 access ad permission in world1.
func (r *RegisterCore1pifpmsconstrain8Type) SetCore1pifpmsconstrainworld1ad(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1adMask)|(uint32(value)<<RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1adShift))
}

const (
	RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1dioShift = 28
	RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1dioMask  = 0x30000000
)

// GetCore1pifpmsconstrainworld1dio Core1 access dio permission in world1.
func (r *RegisterCore1pifpmsconstrain8Type) GetCore1pifpmsconstrainworld1dio() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1dioMask) >> RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1dioShift)
}

// SetCore1pifpmsconstrainworld1dio Core1 access dio permission in world1.
func (r *RegisterCore1pifpmsconstrain8Type) SetCore1pifpmsconstrainworld1dio(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1dioMask)|(uint32(value)<<RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1dioShift))
}

const (
	RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1worldcontrollerShift = 30
	RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1worldcontrollerMask  = 0xc0000000
)

// GetCore1pifpmsconstrainworld1worldcontroller Core1 access world_controller permission in world1.
func (r *RegisterCore1pifpmsconstrain8Type) GetCore1pifpmsconstrainworld1worldcontroller() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1worldcontrollerMask) >> RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1worldcontrollerShift)
}

// SetCore1pifpmsconstrainworld1worldcontroller Core1 access world_controller permission in world1.
func (r *RegisterCore1pifpmsconstrain8Type) SetCore1pifpmsconstrainworld1worldcontroller(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1worldcontrollerMask)|(uint32(value)<<RegisterCore1pifpmsconstrain8FieldCore1pifpmsconstrainworld1worldcontrollerShift))
}

// RegisterCore1pifpmsconstrain9Type Core1 access peripherals permission configuration register 9.
type RegisterCore1pifpmsconstrain9Type uint32

func (r *RegisterCore1pifpmsconstrain9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1pifpmsconstrain9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1pifpmsconstrain9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1pifpmsconstrain9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1pifpmsconstrain9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1pifpmsconstrain9FieldCore1pifpmsconstrainrtcfastspltaddrworld0Shift = 0
	RegisterCore1pifpmsconstrain9FieldCore1pifpmsconstrainrtcfastspltaddrworld0Mask  = 0x7ff
)

// GetCore1pifpmsconstrainrtcfastspltaddrworld0 RTCFast memory split address in world 0 for core1.
func (r *RegisterCore1pifpmsconstrain9Type) GetCore1pifpmsconstrainrtcfastspltaddrworld0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain9FieldCore1pifpmsconstrainrtcfastspltaddrworld0Mask) >> RegisterCore1pifpmsconstrain9FieldCore1pifpmsconstrainrtcfastspltaddrworld0Shift)
}

// SetCore1pifpmsconstrainrtcfastspltaddrworld0 RTCFast memory split address in world 0 for core1.
func (r *RegisterCore1pifpmsconstrain9Type) SetCore1pifpmsconstrainrtcfastspltaddrworld0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain9FieldCore1pifpmsconstrainrtcfastspltaddrworld0Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain9FieldCore1pifpmsconstrainrtcfastspltaddrworld0Shift))
}

const (
	RegisterCore1pifpmsconstrain9FieldCore1pifpmsconstrainrtcfastspltaddrworld1Shift = 11
	RegisterCore1pifpmsconstrain9FieldCore1pifpmsconstrainrtcfastspltaddrworld1Mask  = 0x3ff800
)

// GetCore1pifpmsconstrainrtcfastspltaddrworld1 RTCFast memory split address in world 1 for core1.
func (r *RegisterCore1pifpmsconstrain9Type) GetCore1pifpmsconstrainrtcfastspltaddrworld1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain9FieldCore1pifpmsconstrainrtcfastspltaddrworld1Mask) >> RegisterCore1pifpmsconstrain9FieldCore1pifpmsconstrainrtcfastspltaddrworld1Shift)
}

// SetCore1pifpmsconstrainrtcfastspltaddrworld1 RTCFast memory split address in world 1 for core1.
func (r *RegisterCore1pifpmsconstrain9Type) SetCore1pifpmsconstrainrtcfastspltaddrworld1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain9FieldCore1pifpmsconstrainrtcfastspltaddrworld1Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain9FieldCore1pifpmsconstrainrtcfastspltaddrworld1Shift))
}

// RegisterCore1pifpmsconstrain10Type core1 access peripherals permission configuration register 10.
type RegisterCore1pifpmsconstrain10Type uint32

func (r *RegisterCore1pifpmsconstrain10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1pifpmsconstrain10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1pifpmsconstrain10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1pifpmsconstrain10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1pifpmsconstrain10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1pifpmsconstrain10FieldCore1pifpmsconstrainrtcfastworld0lShift = 0
	RegisterCore1pifpmsconstrain10FieldCore1pifpmsconstrainrtcfastworld0lMask  = 0x7
)

// GetCore1pifpmsconstrainrtcfastworld0l RTCFast memory low region permission in world 0 for core1.
func (r *RegisterCore1pifpmsconstrain10Type) GetCore1pifpmsconstrainrtcfastworld0l() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain10FieldCore1pifpmsconstrainrtcfastworld0lMask) >> RegisterCore1pifpmsconstrain10FieldCore1pifpmsconstrainrtcfastworld0lShift)
}

// SetCore1pifpmsconstrainrtcfastworld0l RTCFast memory low region permission in world 0 for core1.
func (r *RegisterCore1pifpmsconstrain10Type) SetCore1pifpmsconstrainrtcfastworld0l(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain10FieldCore1pifpmsconstrainrtcfastworld0lMask)|(uint32(value)<<RegisterCore1pifpmsconstrain10FieldCore1pifpmsconstrainrtcfastworld0lShift))
}

const (
	RegisterCore1pifpmsconstrain10FieldCore1pifpmsconstrainrtcfastworld0hShift = 3
	RegisterCore1pifpmsconstrain10FieldCore1pifpmsconstrainrtcfastworld0hMask  = 0x38
)

// GetCore1pifpmsconstrainrtcfastworld0h RTCFast memory high region permission in world 0 for core1.
func (r *RegisterCore1pifpmsconstrain10Type) GetCore1pifpmsconstrainrtcfastworld0h() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain10FieldCore1pifpmsconstrainrtcfastworld0hMask) >> RegisterCore1pifpmsconstrain10FieldCore1pifpmsconstrainrtcfastworld0hShift)
}

// SetCore1pifpmsconstrainrtcfastworld0h RTCFast memory high region permission in world 0 for core1.
func (r *RegisterCore1pifpmsconstrain10Type) SetCore1pifpmsconstrainrtcfastworld0h(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain10FieldCore1pifpmsconstrainrtcfastworld0hMask)|(uint32(value)<<RegisterCore1pifpmsconstrain10FieldCore1pifpmsconstrainrtcfastworld0hShift))
}

const (
	RegisterCore1pifpmsconstrain10FieldCore1pifpmsconstrainrtcfastworld1lShift = 6
	RegisterCore1pifpmsconstrain10FieldCore1pifpmsconstrainrtcfastworld1lMask  = 0x1c0
)

// GetCore1pifpmsconstrainrtcfastworld1l RTCFast memory low region permission in world 1 for core1.
func (r *RegisterCore1pifpmsconstrain10Type) GetCore1pifpmsconstrainrtcfastworld1l() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain10FieldCore1pifpmsconstrainrtcfastworld1lMask) >> RegisterCore1pifpmsconstrain10FieldCore1pifpmsconstrainrtcfastworld1lShift)
}

// SetCore1pifpmsconstrainrtcfastworld1l RTCFast memory low region permission in world 1 for core1.
func (r *RegisterCore1pifpmsconstrain10Type) SetCore1pifpmsconstrainrtcfastworld1l(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain10FieldCore1pifpmsconstrainrtcfastworld1lMask)|(uint32(value)<<RegisterCore1pifpmsconstrain10FieldCore1pifpmsconstrainrtcfastworld1lShift))
}

const (
	RegisterCore1pifpmsconstrain10FieldCore1pifpmsconstrainrtcfastworld1hShift = 9
	RegisterCore1pifpmsconstrain10FieldCore1pifpmsconstrainrtcfastworld1hMask  = 0xe00
)

// GetCore1pifpmsconstrainrtcfastworld1h RTCFast memory high region permission in world 1 for core1.
func (r *RegisterCore1pifpmsconstrain10Type) GetCore1pifpmsconstrainrtcfastworld1h() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain10FieldCore1pifpmsconstrainrtcfastworld1hMask) >> RegisterCore1pifpmsconstrain10FieldCore1pifpmsconstrainrtcfastworld1hShift)
}

// SetCore1pifpmsconstrainrtcfastworld1h RTCFast memory high region permission in world 1 for core1.
func (r *RegisterCore1pifpmsconstrain10Type) SetCore1pifpmsconstrainrtcfastworld1h(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain10FieldCore1pifpmsconstrainrtcfastworld1hMask)|(uint32(value)<<RegisterCore1pifpmsconstrain10FieldCore1pifpmsconstrainrtcfastworld1hShift))
}

// RegisterCore1pifpmsconstrain11Type core1 access peripherals permission configuration register 11.
type RegisterCore1pifpmsconstrain11Type uint32

func (r *RegisterCore1pifpmsconstrain11Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1pifpmsconstrain11Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1pifpmsconstrain11Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1pifpmsconstrain11Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1pifpmsconstrain11Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1pifpmsconstrain11FieldCore1pifpmsconstrainrtcslow0spltaddrworld0Shift = 0
	RegisterCore1pifpmsconstrain11FieldCore1pifpmsconstrainrtcslow0spltaddrworld0Mask  = 0x7ff
)

// GetCore1pifpmsconstrainrtcslow0spltaddrworld0 RTCSlow_0 memory split address in world 0 for core1.
func (r *RegisterCore1pifpmsconstrain11Type) GetCore1pifpmsconstrainrtcslow0spltaddrworld0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain11FieldCore1pifpmsconstrainrtcslow0spltaddrworld0Mask) >> RegisterCore1pifpmsconstrain11FieldCore1pifpmsconstrainrtcslow0spltaddrworld0Shift)
}

// SetCore1pifpmsconstrainrtcslow0spltaddrworld0 RTCSlow_0 memory split address in world 0 for core1.
func (r *RegisterCore1pifpmsconstrain11Type) SetCore1pifpmsconstrainrtcslow0spltaddrworld0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain11FieldCore1pifpmsconstrainrtcslow0spltaddrworld0Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain11FieldCore1pifpmsconstrainrtcslow0spltaddrworld0Shift))
}

const (
	RegisterCore1pifpmsconstrain11FieldCore1pifpmsconstrainrtcslow0spltaddrworld1Shift = 11
	RegisterCore1pifpmsconstrain11FieldCore1pifpmsconstrainrtcslow0spltaddrworld1Mask  = 0x3ff800
)

// GetCore1pifpmsconstrainrtcslow0spltaddrworld1 RTCSlow_0 memory split address in world 1 for core1.
func (r *RegisterCore1pifpmsconstrain11Type) GetCore1pifpmsconstrainrtcslow0spltaddrworld1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain11FieldCore1pifpmsconstrainrtcslow0spltaddrworld1Mask) >> RegisterCore1pifpmsconstrain11FieldCore1pifpmsconstrainrtcslow0spltaddrworld1Shift)
}

// SetCore1pifpmsconstrainrtcslow0spltaddrworld1 RTCSlow_0 memory split address in world 1 for core1.
func (r *RegisterCore1pifpmsconstrain11Type) SetCore1pifpmsconstrainrtcslow0spltaddrworld1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain11FieldCore1pifpmsconstrainrtcslow0spltaddrworld1Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain11FieldCore1pifpmsconstrainrtcslow0spltaddrworld1Shift))
}

// RegisterCore1pifpmsconstrain12Type core1 access peripherals permission configuration register 12.
type RegisterCore1pifpmsconstrain12Type uint32

func (r *RegisterCore1pifpmsconstrain12Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1pifpmsconstrain12Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1pifpmsconstrain12Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1pifpmsconstrain12Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1pifpmsconstrain12Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1pifpmsconstrain12FieldCore1pifpmsconstrainrtcslow0world0lShift = 0
	RegisterCore1pifpmsconstrain12FieldCore1pifpmsconstrainrtcslow0world0lMask  = 0x7
)

// GetCore1pifpmsconstrainrtcslow0world0l RTCSlow_0 memory low region permission in world 0 for core1.
func (r *RegisterCore1pifpmsconstrain12Type) GetCore1pifpmsconstrainrtcslow0world0l() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain12FieldCore1pifpmsconstrainrtcslow0world0lMask) >> RegisterCore1pifpmsconstrain12FieldCore1pifpmsconstrainrtcslow0world0lShift)
}

// SetCore1pifpmsconstrainrtcslow0world0l RTCSlow_0 memory low region permission in world 0 for core1.
func (r *RegisterCore1pifpmsconstrain12Type) SetCore1pifpmsconstrainrtcslow0world0l(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain12FieldCore1pifpmsconstrainrtcslow0world0lMask)|(uint32(value)<<RegisterCore1pifpmsconstrain12FieldCore1pifpmsconstrainrtcslow0world0lShift))
}

const (
	RegisterCore1pifpmsconstrain12FieldCore1pifpmsconstrainrtcslow0world0hShift = 3
	RegisterCore1pifpmsconstrain12FieldCore1pifpmsconstrainrtcslow0world0hMask  = 0x38
)

// GetCore1pifpmsconstrainrtcslow0world0h RTCSlow_0 memory high region permission in world 0 for core1.
func (r *RegisterCore1pifpmsconstrain12Type) GetCore1pifpmsconstrainrtcslow0world0h() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain12FieldCore1pifpmsconstrainrtcslow0world0hMask) >> RegisterCore1pifpmsconstrain12FieldCore1pifpmsconstrainrtcslow0world0hShift)
}

// SetCore1pifpmsconstrainrtcslow0world0h RTCSlow_0 memory high region permission in world 0 for core1.
func (r *RegisterCore1pifpmsconstrain12Type) SetCore1pifpmsconstrainrtcslow0world0h(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain12FieldCore1pifpmsconstrainrtcslow0world0hMask)|(uint32(value)<<RegisterCore1pifpmsconstrain12FieldCore1pifpmsconstrainrtcslow0world0hShift))
}

const (
	RegisterCore1pifpmsconstrain12FieldCore1pifpmsconstrainrtcslow0world1lShift = 6
	RegisterCore1pifpmsconstrain12FieldCore1pifpmsconstrainrtcslow0world1lMask  = 0x1c0
)

// GetCore1pifpmsconstrainrtcslow0world1l RTCSlow_0 memory low region permission in world 1 for core1.
func (r *RegisterCore1pifpmsconstrain12Type) GetCore1pifpmsconstrainrtcslow0world1l() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain12FieldCore1pifpmsconstrainrtcslow0world1lMask) >> RegisterCore1pifpmsconstrain12FieldCore1pifpmsconstrainrtcslow0world1lShift)
}

// SetCore1pifpmsconstrainrtcslow0world1l RTCSlow_0 memory low region permission in world 1 for core1.
func (r *RegisterCore1pifpmsconstrain12Type) SetCore1pifpmsconstrainrtcslow0world1l(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain12FieldCore1pifpmsconstrainrtcslow0world1lMask)|(uint32(value)<<RegisterCore1pifpmsconstrain12FieldCore1pifpmsconstrainrtcslow0world1lShift))
}

const (
	RegisterCore1pifpmsconstrain12FieldCore1pifpmsconstrainrtcslow0world1hShift = 9
	RegisterCore1pifpmsconstrain12FieldCore1pifpmsconstrainrtcslow0world1hMask  = 0xe00
)

// GetCore1pifpmsconstrainrtcslow0world1h RTCSlow_0 memory high region permission in world 1 for core1.
func (r *RegisterCore1pifpmsconstrain12Type) GetCore1pifpmsconstrainrtcslow0world1h() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain12FieldCore1pifpmsconstrainrtcslow0world1hMask) >> RegisterCore1pifpmsconstrain12FieldCore1pifpmsconstrainrtcslow0world1hShift)
}

// SetCore1pifpmsconstrainrtcslow0world1h RTCSlow_0 memory high region permission in world 1 for core1.
func (r *RegisterCore1pifpmsconstrain12Type) SetCore1pifpmsconstrainrtcslow0world1h(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain12FieldCore1pifpmsconstrainrtcslow0world1hMask)|(uint32(value)<<RegisterCore1pifpmsconstrain12FieldCore1pifpmsconstrainrtcslow0world1hShift))
}

// RegisterCore1pifpmsconstrain13Type core1 access peripherals permission configuration register 13.
type RegisterCore1pifpmsconstrain13Type uint32

func (r *RegisterCore1pifpmsconstrain13Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1pifpmsconstrain13Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1pifpmsconstrain13Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1pifpmsconstrain13Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1pifpmsconstrain13Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1pifpmsconstrain13FieldCore1pifpmsconstrainrtcslow1spltaddrworld0Shift = 0
	RegisterCore1pifpmsconstrain13FieldCore1pifpmsconstrainrtcslow1spltaddrworld0Mask  = 0x7ff
)

// GetCore1pifpmsconstrainrtcslow1spltaddrworld0 RTCSlow_1 memory split address in world 0 for core1.
func (r *RegisterCore1pifpmsconstrain13Type) GetCore1pifpmsconstrainrtcslow1spltaddrworld0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain13FieldCore1pifpmsconstrainrtcslow1spltaddrworld0Mask) >> RegisterCore1pifpmsconstrain13FieldCore1pifpmsconstrainrtcslow1spltaddrworld0Shift)
}

// SetCore1pifpmsconstrainrtcslow1spltaddrworld0 RTCSlow_1 memory split address in world 0 for core1.
func (r *RegisterCore1pifpmsconstrain13Type) SetCore1pifpmsconstrainrtcslow1spltaddrworld0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain13FieldCore1pifpmsconstrainrtcslow1spltaddrworld0Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain13FieldCore1pifpmsconstrainrtcslow1spltaddrworld0Shift))
}

const (
	RegisterCore1pifpmsconstrain13FieldCore1pifpmsconstrainrtcslow1spltaddrworld1Shift = 11
	RegisterCore1pifpmsconstrain13FieldCore1pifpmsconstrainrtcslow1spltaddrworld1Mask  = 0x3ff800
)

// GetCore1pifpmsconstrainrtcslow1spltaddrworld1 RTCSlow_1 memory split address in world 1 for core1.
func (r *RegisterCore1pifpmsconstrain13Type) GetCore1pifpmsconstrainrtcslow1spltaddrworld1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain13FieldCore1pifpmsconstrainrtcslow1spltaddrworld1Mask) >> RegisterCore1pifpmsconstrain13FieldCore1pifpmsconstrainrtcslow1spltaddrworld1Shift)
}

// SetCore1pifpmsconstrainrtcslow1spltaddrworld1 RTCSlow_1 memory split address in world 1 for core1.
func (r *RegisterCore1pifpmsconstrain13Type) SetCore1pifpmsconstrainrtcslow1spltaddrworld1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain13FieldCore1pifpmsconstrainrtcslow1spltaddrworld1Mask)|(uint32(value)<<RegisterCore1pifpmsconstrain13FieldCore1pifpmsconstrainrtcslow1spltaddrworld1Shift))
}

// RegisterCore1pifpmsconstrain14Type core1 access peripherals permission configuration register 14.
type RegisterCore1pifpmsconstrain14Type uint32

func (r *RegisterCore1pifpmsconstrain14Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1pifpmsconstrain14Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1pifpmsconstrain14Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1pifpmsconstrain14Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1pifpmsconstrain14Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1pifpmsconstrain14FieldCore1pifpmsconstrainrtcslow1world0lShift = 0
	RegisterCore1pifpmsconstrain14FieldCore1pifpmsconstrainrtcslow1world0lMask  = 0x7
)

// GetCore1pifpmsconstrainrtcslow1world0l RTCSlow_1 memory low region permission in world 0 for core1.
func (r *RegisterCore1pifpmsconstrain14Type) GetCore1pifpmsconstrainrtcslow1world0l() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain14FieldCore1pifpmsconstrainrtcslow1world0lMask) >> RegisterCore1pifpmsconstrain14FieldCore1pifpmsconstrainrtcslow1world0lShift)
}

// SetCore1pifpmsconstrainrtcslow1world0l RTCSlow_1 memory low region permission in world 0 for core1.
func (r *RegisterCore1pifpmsconstrain14Type) SetCore1pifpmsconstrainrtcslow1world0l(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain14FieldCore1pifpmsconstrainrtcslow1world0lMask)|(uint32(value)<<RegisterCore1pifpmsconstrain14FieldCore1pifpmsconstrainrtcslow1world0lShift))
}

const (
	RegisterCore1pifpmsconstrain14FieldCore1pifpmsconstrainrtcslow1world0hShift = 3
	RegisterCore1pifpmsconstrain14FieldCore1pifpmsconstrainrtcslow1world0hMask  = 0x38
)

// GetCore1pifpmsconstrainrtcslow1world0h RTCSlow_1 memory high region permission in world 0 for core1.
func (r *RegisterCore1pifpmsconstrain14Type) GetCore1pifpmsconstrainrtcslow1world0h() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain14FieldCore1pifpmsconstrainrtcslow1world0hMask) >> RegisterCore1pifpmsconstrain14FieldCore1pifpmsconstrainrtcslow1world0hShift)
}

// SetCore1pifpmsconstrainrtcslow1world0h RTCSlow_1 memory high region permission in world 0 for core1.
func (r *RegisterCore1pifpmsconstrain14Type) SetCore1pifpmsconstrainrtcslow1world0h(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain14FieldCore1pifpmsconstrainrtcslow1world0hMask)|(uint32(value)<<RegisterCore1pifpmsconstrain14FieldCore1pifpmsconstrainrtcslow1world0hShift))
}

const (
	RegisterCore1pifpmsconstrain14FieldCore1pifpmsconstrainrtcslow1world1lShift = 6
	RegisterCore1pifpmsconstrain14FieldCore1pifpmsconstrainrtcslow1world1lMask  = 0x1c0
)

// GetCore1pifpmsconstrainrtcslow1world1l RTCSlow_1 memory low region permission in world 1 for core1.
func (r *RegisterCore1pifpmsconstrain14Type) GetCore1pifpmsconstrainrtcslow1world1l() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain14FieldCore1pifpmsconstrainrtcslow1world1lMask) >> RegisterCore1pifpmsconstrain14FieldCore1pifpmsconstrainrtcslow1world1lShift)
}

// SetCore1pifpmsconstrainrtcslow1world1l RTCSlow_1 memory low region permission in world 1 for core1.
func (r *RegisterCore1pifpmsconstrain14Type) SetCore1pifpmsconstrainrtcslow1world1l(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain14FieldCore1pifpmsconstrainrtcslow1world1lMask)|(uint32(value)<<RegisterCore1pifpmsconstrain14FieldCore1pifpmsconstrainrtcslow1world1lShift))
}

const (
	RegisterCore1pifpmsconstrain14FieldCore1pifpmsconstrainrtcslow1world1hShift = 9
	RegisterCore1pifpmsconstrain14FieldCore1pifpmsconstrainrtcslow1world1hMask  = 0xe00
)

// GetCore1pifpmsconstrainrtcslow1world1h RTCSlow_1 memory high region permission in world 1 for core1.
func (r *RegisterCore1pifpmsconstrain14Type) GetCore1pifpmsconstrainrtcslow1world1h() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsconstrain14FieldCore1pifpmsconstrainrtcslow1world1hMask) >> RegisterCore1pifpmsconstrain14FieldCore1pifpmsconstrainrtcslow1world1hShift)
}

// SetCore1pifpmsconstrainrtcslow1world1h RTCSlow_1 memory high region permission in world 1 for core1.
func (r *RegisterCore1pifpmsconstrain14Type) SetCore1pifpmsconstrainrtcslow1world1h(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsconstrain14FieldCore1pifpmsconstrainrtcslow1world1hMask)|(uint32(value)<<RegisterCore1pifpmsconstrain14FieldCore1pifpmsconstrainrtcslow1world1hShift))
}

// RegisterCore1regionpmsconstrain0Type core1 region permission register 0.
type RegisterCore1regionpmsconstrain0Type uint32

func (r *RegisterCore1regionpmsconstrain0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1regionpmsconstrain0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1regionpmsconstrain0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1regionpmsconstrain0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1regionpmsconstrain0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1regionpmsconstrain0FieldCore1regionpmsconstrainlockShift = 0
	RegisterCore1regionpmsconstrain0FieldCore1regionpmsconstrainlockMask  = 0x1
)

// GetCore1regionpmsconstrainlock Set 1 to lock core1 region permission registers.
func (r *RegisterCore1regionpmsconstrain0Type) GetCore1regionpmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain0FieldCore1regionpmsconstrainlockMask) != 0
}

// SetCore1regionpmsconstrainlock Set 1 to lock core1 region permission registers.
func (r *RegisterCore1regionpmsconstrain0Type) SetCore1regionpmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1regionpmsconstrain0FieldCore1regionpmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain0FieldCore1regionpmsconstrainlockMask)
	}
}

// RegisterCore1regionpmsconstrain1Type core1 region permission register 1.
type RegisterCore1regionpmsconstrain1Type uint32

func (r *RegisterCore1regionpmsconstrain1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1regionpmsconstrain1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1regionpmsconstrain1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1regionpmsconstrain1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1regionpmsconstrain1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area0Shift = 0
	RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area0Mask  = 0x3
)

// GetCore1regionpmsconstrainworld0area0 Region 0 permission in world 0 for core1.
func (r *RegisterCore1regionpmsconstrain1Type) GetCore1regionpmsconstrainworld0area0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area0Mask) >> RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area0Shift)
}

// SetCore1regionpmsconstrainworld0area0 Region 0 permission in world 0 for core1.
func (r *RegisterCore1regionpmsconstrain1Type) SetCore1regionpmsconstrainworld0area0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area0Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area0Shift))
}

const (
	RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area1Shift = 2
	RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area1Mask  = 0xc
)

// GetCore1regionpmsconstrainworld0area1 Region 1 permission in world 0 for core1.
func (r *RegisterCore1regionpmsconstrain1Type) GetCore1regionpmsconstrainworld0area1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area1Mask) >> RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area1Shift)
}

// SetCore1regionpmsconstrainworld0area1 Region 1 permission in world 0 for core1.
func (r *RegisterCore1regionpmsconstrain1Type) SetCore1regionpmsconstrainworld0area1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area1Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area1Shift))
}

const (
	RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area2Shift = 4
	RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area2Mask  = 0x30
)

// GetCore1regionpmsconstrainworld0area2 Region 2 permission in world 0 for core1.
func (r *RegisterCore1regionpmsconstrain1Type) GetCore1regionpmsconstrainworld0area2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area2Mask) >> RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area2Shift)
}

// SetCore1regionpmsconstrainworld0area2 Region 2 permission in world 0 for core1.
func (r *RegisterCore1regionpmsconstrain1Type) SetCore1regionpmsconstrainworld0area2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area2Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area2Shift))
}

const (
	RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area3Shift = 6
	RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area3Mask  = 0xc0
)

// GetCore1regionpmsconstrainworld0area3 Region 3 permission in world 0 for core1.
func (r *RegisterCore1regionpmsconstrain1Type) GetCore1regionpmsconstrainworld0area3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area3Mask) >> RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area3Shift)
}

// SetCore1regionpmsconstrainworld0area3 Region 3 permission in world 0 for core1.
func (r *RegisterCore1regionpmsconstrain1Type) SetCore1regionpmsconstrainworld0area3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area3Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area3Shift))
}

const (
	RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area4Shift = 8
	RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area4Mask  = 0x300
)

// GetCore1regionpmsconstrainworld0area4 Region 4 permission in world 0 for core1.
func (r *RegisterCore1regionpmsconstrain1Type) GetCore1regionpmsconstrainworld0area4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area4Mask) >> RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area4Shift)
}

// SetCore1regionpmsconstrainworld0area4 Region 4 permission in world 0 for core1.
func (r *RegisterCore1regionpmsconstrain1Type) SetCore1regionpmsconstrainworld0area4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area4Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area4Shift))
}

const (
	RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area5Shift = 10
	RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area5Mask  = 0xc00
)

// GetCore1regionpmsconstrainworld0area5 Region 5 permission in world 0 for core1.
func (r *RegisterCore1regionpmsconstrain1Type) GetCore1regionpmsconstrainworld0area5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area5Mask) >> RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area5Shift)
}

// SetCore1regionpmsconstrainworld0area5 Region 5 permission in world 0 for core1.
func (r *RegisterCore1regionpmsconstrain1Type) SetCore1regionpmsconstrainworld0area5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area5Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area5Shift))
}

const (
	RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area6Shift = 12
	RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area6Mask  = 0x3000
)

// GetCore1regionpmsconstrainworld0area6 Region 6 permission in world 0 for core1.
func (r *RegisterCore1regionpmsconstrain1Type) GetCore1regionpmsconstrainworld0area6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area6Mask) >> RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area6Shift)
}

// SetCore1regionpmsconstrainworld0area6 Region 6 permission in world 0 for core1.
func (r *RegisterCore1regionpmsconstrain1Type) SetCore1regionpmsconstrainworld0area6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area6Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area6Shift))
}

const (
	RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area7Shift = 14
	RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area7Mask  = 0xc000
)

// GetCore1regionpmsconstrainworld0area7 Region 7 permission in world 0 for core1.
func (r *RegisterCore1regionpmsconstrain1Type) GetCore1regionpmsconstrainworld0area7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area7Mask) >> RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area7Shift)
}

// SetCore1regionpmsconstrainworld0area7 Region 7 permission in world 0 for core1.
func (r *RegisterCore1regionpmsconstrain1Type) SetCore1regionpmsconstrainworld0area7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area7Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area7Shift))
}

const (
	RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area8Shift = 16
	RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area8Mask  = 0x30000
)

// GetCore1regionpmsconstrainworld0area8 Region 8 permission in world 0 for core1.
func (r *RegisterCore1regionpmsconstrain1Type) GetCore1regionpmsconstrainworld0area8() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area8Mask) >> RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area8Shift)
}

// SetCore1regionpmsconstrainworld0area8 Region 8 permission in world 0 for core1.
func (r *RegisterCore1regionpmsconstrain1Type) SetCore1regionpmsconstrainworld0area8(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area8Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area8Shift))
}

const (
	RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area9Shift = 18
	RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area9Mask  = 0xc0000
)

// GetCore1regionpmsconstrainworld0area9 Region 9 permission in world 0 for core1.
func (r *RegisterCore1regionpmsconstrain1Type) GetCore1regionpmsconstrainworld0area9() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area9Mask) >> RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area9Shift)
}

// SetCore1regionpmsconstrainworld0area9 Region 9 permission in world 0 for core1.
func (r *RegisterCore1regionpmsconstrain1Type) SetCore1regionpmsconstrainworld0area9(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area9Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area9Shift))
}

const (
	RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area10Shift = 20
	RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area10Mask  = 0x300000
)

// GetCore1regionpmsconstrainworld0area10 Region 10 permission in world 0 for core1.
func (r *RegisterCore1regionpmsconstrain1Type) GetCore1regionpmsconstrainworld0area10() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area10Mask) >> RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area10Shift)
}

// SetCore1regionpmsconstrainworld0area10 Region 10 permission in world 0 for core1.
func (r *RegisterCore1regionpmsconstrain1Type) SetCore1regionpmsconstrainworld0area10(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area10Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain1FieldCore1regionpmsconstrainworld0area10Shift))
}

// RegisterCore1regionpmsconstrain2Type core1 region permission register 2.
type RegisterCore1regionpmsconstrain2Type uint32

func (r *RegisterCore1regionpmsconstrain2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1regionpmsconstrain2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1regionpmsconstrain2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1regionpmsconstrain2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1regionpmsconstrain2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area0Shift = 0
	RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area0Mask  = 0x3
)

// GetCore1regionpmsconstrainworld1area0 Region 0 permission in world 1 for core1.
func (r *RegisterCore1regionpmsconstrain2Type) GetCore1regionpmsconstrainworld1area0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area0Mask) >> RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area0Shift)
}

// SetCore1regionpmsconstrainworld1area0 Region 0 permission in world 1 for core1.
func (r *RegisterCore1regionpmsconstrain2Type) SetCore1regionpmsconstrainworld1area0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area0Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area0Shift))
}

const (
	RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area1Shift = 2
	RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area1Mask  = 0xc
)

// GetCore1regionpmsconstrainworld1area1 Region 1 permission in world 1 for core1.
func (r *RegisterCore1regionpmsconstrain2Type) GetCore1regionpmsconstrainworld1area1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area1Mask) >> RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area1Shift)
}

// SetCore1regionpmsconstrainworld1area1 Region 1 permission in world 1 for core1.
func (r *RegisterCore1regionpmsconstrain2Type) SetCore1regionpmsconstrainworld1area1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area1Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area1Shift))
}

const (
	RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area2Shift = 4
	RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area2Mask  = 0x30
)

// GetCore1regionpmsconstrainworld1area2 Region 2 permission in world 1 for core1.
func (r *RegisterCore1regionpmsconstrain2Type) GetCore1regionpmsconstrainworld1area2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area2Mask) >> RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area2Shift)
}

// SetCore1regionpmsconstrainworld1area2 Region 2 permission in world 1 for core1.
func (r *RegisterCore1regionpmsconstrain2Type) SetCore1regionpmsconstrainworld1area2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area2Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area2Shift))
}

const (
	RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area3Shift = 6
	RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area3Mask  = 0xc0
)

// GetCore1regionpmsconstrainworld1area3 Region 3 permission in world 1 for core1.
func (r *RegisterCore1regionpmsconstrain2Type) GetCore1regionpmsconstrainworld1area3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area3Mask) >> RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area3Shift)
}

// SetCore1regionpmsconstrainworld1area3 Region 3 permission in world 1 for core1.
func (r *RegisterCore1regionpmsconstrain2Type) SetCore1regionpmsconstrainworld1area3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area3Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area3Shift))
}

const (
	RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area4Shift = 8
	RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area4Mask  = 0x300
)

// GetCore1regionpmsconstrainworld1area4 Region 4 permission in world 1 for core1.
func (r *RegisterCore1regionpmsconstrain2Type) GetCore1regionpmsconstrainworld1area4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area4Mask) >> RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area4Shift)
}

// SetCore1regionpmsconstrainworld1area4 Region 4 permission in world 1 for core1.
func (r *RegisterCore1regionpmsconstrain2Type) SetCore1regionpmsconstrainworld1area4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area4Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area4Shift))
}

const (
	RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area5Shift = 10
	RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area5Mask  = 0xc00
)

// GetCore1regionpmsconstrainworld1area5 Region 5 permission in world 1 for core1.
func (r *RegisterCore1regionpmsconstrain2Type) GetCore1regionpmsconstrainworld1area5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area5Mask) >> RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area5Shift)
}

// SetCore1regionpmsconstrainworld1area5 Region 5 permission in world 1 for core1.
func (r *RegisterCore1regionpmsconstrain2Type) SetCore1regionpmsconstrainworld1area5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area5Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area5Shift))
}

const (
	RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area6Shift = 12
	RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area6Mask  = 0x3000
)

// GetCore1regionpmsconstrainworld1area6 Region 6 permission in world 1 for core1.
func (r *RegisterCore1regionpmsconstrain2Type) GetCore1regionpmsconstrainworld1area6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area6Mask) >> RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area6Shift)
}

// SetCore1regionpmsconstrainworld1area6 Region 6 permission in world 1 for core1.
func (r *RegisterCore1regionpmsconstrain2Type) SetCore1regionpmsconstrainworld1area6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area6Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area6Shift))
}

const (
	RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area7Shift = 14
	RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area7Mask  = 0xc000
)

// GetCore1regionpmsconstrainworld1area7 Region 7 permission in world 1 for core1.
func (r *RegisterCore1regionpmsconstrain2Type) GetCore1regionpmsconstrainworld1area7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area7Mask) >> RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area7Shift)
}

// SetCore1regionpmsconstrainworld1area7 Region 7 permission in world 1 for core1.
func (r *RegisterCore1regionpmsconstrain2Type) SetCore1regionpmsconstrainworld1area7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area7Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area7Shift))
}

const (
	RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area8Shift = 16
	RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area8Mask  = 0x30000
)

// GetCore1regionpmsconstrainworld1area8 Region 8 permission in world 1 for core1.
func (r *RegisterCore1regionpmsconstrain2Type) GetCore1regionpmsconstrainworld1area8() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area8Mask) >> RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area8Shift)
}

// SetCore1regionpmsconstrainworld1area8 Region 8 permission in world 1 for core1.
func (r *RegisterCore1regionpmsconstrain2Type) SetCore1regionpmsconstrainworld1area8(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area8Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area8Shift))
}

const (
	RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area9Shift = 18
	RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area9Mask  = 0xc0000
)

// GetCore1regionpmsconstrainworld1area9 Region 9 permission in world 1 for core1.
func (r *RegisterCore1regionpmsconstrain2Type) GetCore1regionpmsconstrainworld1area9() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area9Mask) >> RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area9Shift)
}

// SetCore1regionpmsconstrainworld1area9 Region 9 permission in world 1 for core1.
func (r *RegisterCore1regionpmsconstrain2Type) SetCore1regionpmsconstrainworld1area9(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area9Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area9Shift))
}

const (
	RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area10Shift = 20
	RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area10Mask  = 0x300000
)

// GetCore1regionpmsconstrainworld1area10 Region 10 permission in world 1 for core1.
func (r *RegisterCore1regionpmsconstrain2Type) GetCore1regionpmsconstrainworld1area10() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area10Mask) >> RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area10Shift)
}

// SetCore1regionpmsconstrainworld1area10 Region 10 permission in world 1 for core1.
func (r *RegisterCore1regionpmsconstrain2Type) SetCore1regionpmsconstrainworld1area10(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area10Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain2FieldCore1regionpmsconstrainworld1area10Shift))
}

// RegisterCore1regionpmsconstrain3Type core1 region permission register 3.
type RegisterCore1regionpmsconstrain3Type uint32

func (r *RegisterCore1regionpmsconstrain3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1regionpmsconstrain3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1regionpmsconstrain3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1regionpmsconstrain3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1regionpmsconstrain3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1regionpmsconstrain3FieldCore1regionpmsconstrainaddr0Shift = 0
	RegisterCore1regionpmsconstrain3FieldCore1regionpmsconstrainaddr0Mask  = 0x3fffffff
)

// GetCore1regionpmsconstrainaddr0 Region 0 start address for core1.
func (r *RegisterCore1regionpmsconstrain3Type) GetCore1regionpmsconstrainaddr0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain3FieldCore1regionpmsconstrainaddr0Mask) >> RegisterCore1regionpmsconstrain3FieldCore1regionpmsconstrainaddr0Shift)
}

// SetCore1regionpmsconstrainaddr0 Region 0 start address for core1.
func (r *RegisterCore1regionpmsconstrain3Type) SetCore1regionpmsconstrainaddr0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain3FieldCore1regionpmsconstrainaddr0Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain3FieldCore1regionpmsconstrainaddr0Shift))
}

// RegisterCore1regionpmsconstrain4Type core1 region permission register 4.
type RegisterCore1regionpmsconstrain4Type uint32

func (r *RegisterCore1regionpmsconstrain4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1regionpmsconstrain4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1regionpmsconstrain4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1regionpmsconstrain4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1regionpmsconstrain4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1regionpmsconstrain4FieldCore1regionpmsconstrainaddr1Shift = 0
	RegisterCore1regionpmsconstrain4FieldCore1regionpmsconstrainaddr1Mask  = 0x3fffffff
)

// GetCore1regionpmsconstrainaddr1 Region 0 end address and Region 1 start address for core1.
func (r *RegisterCore1regionpmsconstrain4Type) GetCore1regionpmsconstrainaddr1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain4FieldCore1regionpmsconstrainaddr1Mask) >> RegisterCore1regionpmsconstrain4FieldCore1regionpmsconstrainaddr1Shift)
}

// SetCore1regionpmsconstrainaddr1 Region 0 end address and Region 1 start address for core1.
func (r *RegisterCore1regionpmsconstrain4Type) SetCore1regionpmsconstrainaddr1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain4FieldCore1regionpmsconstrainaddr1Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain4FieldCore1regionpmsconstrainaddr1Shift))
}

// RegisterCore1regionpmsconstrain5Type core1 region permission register 5.
type RegisterCore1regionpmsconstrain5Type uint32

func (r *RegisterCore1regionpmsconstrain5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1regionpmsconstrain5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1regionpmsconstrain5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1regionpmsconstrain5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1regionpmsconstrain5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1regionpmsconstrain5FieldCore1regionpmsconstrainaddr2Shift = 0
	RegisterCore1regionpmsconstrain5FieldCore1regionpmsconstrainaddr2Mask  = 0x3fffffff
)

// GetCore1regionpmsconstrainaddr2 Region 1 end address and Region 2 start address for core1.
func (r *RegisterCore1regionpmsconstrain5Type) GetCore1regionpmsconstrainaddr2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain5FieldCore1regionpmsconstrainaddr2Mask) >> RegisterCore1regionpmsconstrain5FieldCore1regionpmsconstrainaddr2Shift)
}

// SetCore1regionpmsconstrainaddr2 Region 1 end address and Region 2 start address for core1.
func (r *RegisterCore1regionpmsconstrain5Type) SetCore1regionpmsconstrainaddr2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain5FieldCore1regionpmsconstrainaddr2Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain5FieldCore1regionpmsconstrainaddr2Shift))
}

// RegisterCore1regionpmsconstrain6Type core1 region permission register 6.
type RegisterCore1regionpmsconstrain6Type uint32

func (r *RegisterCore1regionpmsconstrain6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1regionpmsconstrain6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1regionpmsconstrain6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1regionpmsconstrain6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1regionpmsconstrain6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1regionpmsconstrain6FieldCore1regionpmsconstrainaddr3Shift = 0
	RegisterCore1regionpmsconstrain6FieldCore1regionpmsconstrainaddr3Mask  = 0x3fffffff
)

// GetCore1regionpmsconstrainaddr3 Region 2 end address and Region 3 start address for core1.
func (r *RegisterCore1regionpmsconstrain6Type) GetCore1regionpmsconstrainaddr3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain6FieldCore1regionpmsconstrainaddr3Mask) >> RegisterCore1regionpmsconstrain6FieldCore1regionpmsconstrainaddr3Shift)
}

// SetCore1regionpmsconstrainaddr3 Region 2 end address and Region 3 start address for core1.
func (r *RegisterCore1regionpmsconstrain6Type) SetCore1regionpmsconstrainaddr3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain6FieldCore1regionpmsconstrainaddr3Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain6FieldCore1regionpmsconstrainaddr3Shift))
}

// RegisterCore1regionpmsconstrain7Type core1 region permission register 7.
type RegisterCore1regionpmsconstrain7Type uint32

func (r *RegisterCore1regionpmsconstrain7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1regionpmsconstrain7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1regionpmsconstrain7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1regionpmsconstrain7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1regionpmsconstrain7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1regionpmsconstrain7FieldCore1regionpmsconstrainaddr4Shift = 0
	RegisterCore1regionpmsconstrain7FieldCore1regionpmsconstrainaddr4Mask  = 0x3fffffff
)

// GetCore1regionpmsconstrainaddr4 Region 3 end address and Region 4 start address for core1.
func (r *RegisterCore1regionpmsconstrain7Type) GetCore1regionpmsconstrainaddr4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain7FieldCore1regionpmsconstrainaddr4Mask) >> RegisterCore1regionpmsconstrain7FieldCore1regionpmsconstrainaddr4Shift)
}

// SetCore1regionpmsconstrainaddr4 Region 3 end address and Region 4 start address for core1.
func (r *RegisterCore1regionpmsconstrain7Type) SetCore1regionpmsconstrainaddr4(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain7FieldCore1regionpmsconstrainaddr4Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain7FieldCore1regionpmsconstrainaddr4Shift))
}

// RegisterCore1regionpmsconstrain8Type core1 region permission register 8.
type RegisterCore1regionpmsconstrain8Type uint32

func (r *RegisterCore1regionpmsconstrain8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1regionpmsconstrain8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1regionpmsconstrain8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1regionpmsconstrain8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1regionpmsconstrain8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1regionpmsconstrain8FieldCore1regionpmsconstrainaddr5Shift = 0
	RegisterCore1regionpmsconstrain8FieldCore1regionpmsconstrainaddr5Mask  = 0x3fffffff
)

// GetCore1regionpmsconstrainaddr5 Region 4 end address and Region 5 start address for core1.
func (r *RegisterCore1regionpmsconstrain8Type) GetCore1regionpmsconstrainaddr5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain8FieldCore1regionpmsconstrainaddr5Mask) >> RegisterCore1regionpmsconstrain8FieldCore1regionpmsconstrainaddr5Shift)
}

// SetCore1regionpmsconstrainaddr5 Region 4 end address and Region 5 start address for core1.
func (r *RegisterCore1regionpmsconstrain8Type) SetCore1regionpmsconstrainaddr5(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain8FieldCore1regionpmsconstrainaddr5Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain8FieldCore1regionpmsconstrainaddr5Shift))
}

// RegisterCore1regionpmsconstrain9Type core1 region permission register 9.
type RegisterCore1regionpmsconstrain9Type uint32

func (r *RegisterCore1regionpmsconstrain9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1regionpmsconstrain9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1regionpmsconstrain9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1regionpmsconstrain9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1regionpmsconstrain9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1regionpmsconstrain9FieldCore1regionpmsconstrainaddr6Shift = 0
	RegisterCore1regionpmsconstrain9FieldCore1regionpmsconstrainaddr6Mask  = 0x3fffffff
)

// GetCore1regionpmsconstrainaddr6 Region 5 end address and Region 6 start address for core1.
func (r *RegisterCore1regionpmsconstrain9Type) GetCore1regionpmsconstrainaddr6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain9FieldCore1regionpmsconstrainaddr6Mask) >> RegisterCore1regionpmsconstrain9FieldCore1regionpmsconstrainaddr6Shift)
}

// SetCore1regionpmsconstrainaddr6 Region 5 end address and Region 6 start address for core1.
func (r *RegisterCore1regionpmsconstrain9Type) SetCore1regionpmsconstrainaddr6(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain9FieldCore1regionpmsconstrainaddr6Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain9FieldCore1regionpmsconstrainaddr6Shift))
}

// RegisterCore1regionpmsconstrain10Type core1 region permission register 10.
type RegisterCore1regionpmsconstrain10Type uint32

func (r *RegisterCore1regionpmsconstrain10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1regionpmsconstrain10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1regionpmsconstrain10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1regionpmsconstrain10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1regionpmsconstrain10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1regionpmsconstrain10FieldCore1regionpmsconstrainaddr7Shift = 0
	RegisterCore1regionpmsconstrain10FieldCore1regionpmsconstrainaddr7Mask  = 0x3fffffff
)

// GetCore1regionpmsconstrainaddr7 Region 6 end address and Region 7 start address for core1.
func (r *RegisterCore1regionpmsconstrain10Type) GetCore1regionpmsconstrainaddr7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain10FieldCore1regionpmsconstrainaddr7Mask) >> RegisterCore1regionpmsconstrain10FieldCore1regionpmsconstrainaddr7Shift)
}

// SetCore1regionpmsconstrainaddr7 Region 6 end address and Region 7 start address for core1.
func (r *RegisterCore1regionpmsconstrain10Type) SetCore1regionpmsconstrainaddr7(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain10FieldCore1regionpmsconstrainaddr7Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain10FieldCore1regionpmsconstrainaddr7Shift))
}

// RegisterCore1regionpmsconstrain11Type core1 region permission register 11.
type RegisterCore1regionpmsconstrain11Type uint32

func (r *RegisterCore1regionpmsconstrain11Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1regionpmsconstrain11Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1regionpmsconstrain11Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1regionpmsconstrain11Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1regionpmsconstrain11Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1regionpmsconstrain11FieldCore1regionpmsconstrainaddr8Shift = 0
	RegisterCore1regionpmsconstrain11FieldCore1regionpmsconstrainaddr8Mask  = 0x3fffffff
)

// GetCore1regionpmsconstrainaddr8 Region 7 end address and Region 8 start address for core1.
func (r *RegisterCore1regionpmsconstrain11Type) GetCore1regionpmsconstrainaddr8() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain11FieldCore1regionpmsconstrainaddr8Mask) >> RegisterCore1regionpmsconstrain11FieldCore1regionpmsconstrainaddr8Shift)
}

// SetCore1regionpmsconstrainaddr8 Region 7 end address and Region 8 start address for core1.
func (r *RegisterCore1regionpmsconstrain11Type) SetCore1regionpmsconstrainaddr8(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain11FieldCore1regionpmsconstrainaddr8Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain11FieldCore1regionpmsconstrainaddr8Shift))
}

// RegisterCore1regionpmsconstrain12Type core1 region permission register 12.
type RegisterCore1regionpmsconstrain12Type uint32

func (r *RegisterCore1regionpmsconstrain12Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1regionpmsconstrain12Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1regionpmsconstrain12Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1regionpmsconstrain12Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1regionpmsconstrain12Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1regionpmsconstrain12FieldCore1regionpmsconstrainaddr9Shift = 0
	RegisterCore1regionpmsconstrain12FieldCore1regionpmsconstrainaddr9Mask  = 0x3fffffff
)

// GetCore1regionpmsconstrainaddr9 Region 8 end address and Region 9 start address for core1.
func (r *RegisterCore1regionpmsconstrain12Type) GetCore1regionpmsconstrainaddr9() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain12FieldCore1regionpmsconstrainaddr9Mask) >> RegisterCore1regionpmsconstrain12FieldCore1regionpmsconstrainaddr9Shift)
}

// SetCore1regionpmsconstrainaddr9 Region 8 end address and Region 9 start address for core1.
func (r *RegisterCore1regionpmsconstrain12Type) SetCore1regionpmsconstrainaddr9(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain12FieldCore1regionpmsconstrainaddr9Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain12FieldCore1regionpmsconstrainaddr9Shift))
}

// RegisterCore1regionpmsconstrain13Type core1 region permission register 13.
type RegisterCore1regionpmsconstrain13Type uint32

func (r *RegisterCore1regionpmsconstrain13Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1regionpmsconstrain13Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1regionpmsconstrain13Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1regionpmsconstrain13Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1regionpmsconstrain13Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1regionpmsconstrain13FieldCore1regionpmsconstrainaddr10Shift = 0
	RegisterCore1regionpmsconstrain13FieldCore1regionpmsconstrainaddr10Mask  = 0x3fffffff
)

// GetCore1regionpmsconstrainaddr10 Region 9 end address and Region 10 start address for core1.
func (r *RegisterCore1regionpmsconstrain13Type) GetCore1regionpmsconstrainaddr10() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain13FieldCore1regionpmsconstrainaddr10Mask) >> RegisterCore1regionpmsconstrain13FieldCore1regionpmsconstrainaddr10Shift)
}

// SetCore1regionpmsconstrainaddr10 Region 9 end address and Region 10 start address for core1.
func (r *RegisterCore1regionpmsconstrain13Type) SetCore1regionpmsconstrainaddr10(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain13FieldCore1regionpmsconstrainaddr10Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain13FieldCore1regionpmsconstrainaddr10Shift))
}

// RegisterCore1regionpmsconstrain14Type core1 region permission register 14.
type RegisterCore1regionpmsconstrain14Type uint32

func (r *RegisterCore1regionpmsconstrain14Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1regionpmsconstrain14Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1regionpmsconstrain14Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1regionpmsconstrain14Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1regionpmsconstrain14Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1regionpmsconstrain14FieldCore1regionpmsconstrainaddr11Shift = 0
	RegisterCore1regionpmsconstrain14FieldCore1regionpmsconstrainaddr11Mask  = 0x3fffffff
)

// GetCore1regionpmsconstrainaddr11 Region 10 end address for core1.
func (r *RegisterCore1regionpmsconstrain14Type) GetCore1regionpmsconstrainaddr11() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1regionpmsconstrain14FieldCore1regionpmsconstrainaddr11Mask) >> RegisterCore1regionpmsconstrain14FieldCore1regionpmsconstrainaddr11Shift)
}

// SetCore1regionpmsconstrainaddr11 Region 10 end address for core1.
func (r *RegisterCore1regionpmsconstrain14Type) SetCore1regionpmsconstrainaddr11(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1regionpmsconstrain14FieldCore1regionpmsconstrainaddr11Mask)|(uint32(value)<<RegisterCore1regionpmsconstrain14FieldCore1regionpmsconstrainaddr11Shift))
}

// RegisterCore1pifpmsmonitor0Type core1 permission report register 0.
type RegisterCore1pifpmsmonitor0Type uint32

func (r *RegisterCore1pifpmsmonitor0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1pifpmsmonitor0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1pifpmsmonitor0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1pifpmsmonitor0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1pifpmsmonitor0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1pifpmsmonitor0FieldCore1pifpmsmonitorlockShift = 0
	RegisterCore1pifpmsmonitor0FieldCore1pifpmsmonitorlockMask  = 0x1
)

// GetCore1pifpmsmonitorlock Set 1 to lock core1 permission report registers.
func (r *RegisterCore1pifpmsmonitor0Type) GetCore1pifpmsmonitorlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsmonitor0FieldCore1pifpmsmonitorlockMask) != 0
}

// SetCore1pifpmsmonitorlock Set 1 to lock core1 permission report registers.
func (r *RegisterCore1pifpmsmonitor0Type) SetCore1pifpmsmonitorlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1pifpmsmonitor0FieldCore1pifpmsmonitorlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsmonitor0FieldCore1pifpmsmonitorlockMask)
	}
}

// RegisterCore1pifpmsmonitor1Type core1 permission report register 1.
type RegisterCore1pifpmsmonitor1Type uint32

func (r *RegisterCore1pifpmsmonitor1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1pifpmsmonitor1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1pifpmsmonitor1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1pifpmsmonitor1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1pifpmsmonitor1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1pifpmsmonitor1FieldCore1pifpmsmonitorviolateclrShift = 0
	RegisterCore1pifpmsmonitor1FieldCore1pifpmsmonitorviolateclrMask  = 0x1
)

// GetCore1pifpmsmonitorviolateclr Set 1 to clear interrupt that core1 initiate illegal PIF bus access.
func (r *RegisterCore1pifpmsmonitor1Type) GetCore1pifpmsmonitorviolateclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsmonitor1FieldCore1pifpmsmonitorviolateclrMask) != 0
}

// SetCore1pifpmsmonitorviolateclr Set 1 to clear interrupt that core1 initiate illegal PIF bus access.
func (r *RegisterCore1pifpmsmonitor1Type) SetCore1pifpmsmonitorviolateclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1pifpmsmonitor1FieldCore1pifpmsmonitorviolateclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsmonitor1FieldCore1pifpmsmonitorviolateclrMask)
	}
}

const (
	RegisterCore1pifpmsmonitor1FieldCore1pifpmsmonitorviolateenShift = 1
	RegisterCore1pifpmsmonitor1FieldCore1pifpmsmonitorviolateenMask  = 0x2
)

// GetCore1pifpmsmonitorviolateen Set 1 to enable interrupt that core1 initiate illegal PIF bus access.
func (r *RegisterCore1pifpmsmonitor1Type) GetCore1pifpmsmonitorviolateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsmonitor1FieldCore1pifpmsmonitorviolateenMask) != 0
}

// SetCore1pifpmsmonitorviolateen Set 1 to enable interrupt that core1 initiate illegal PIF bus access.
func (r *RegisterCore1pifpmsmonitor1Type) SetCore1pifpmsmonitorviolateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1pifpmsmonitor1FieldCore1pifpmsmonitorviolateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsmonitor1FieldCore1pifpmsmonitorviolateenMask)
	}
}

// RegisterCore1pifpmsmonitor2Type core1 permission report register 2.
type RegisterCore1pifpmsmonitor2Type uint32

func (r *RegisterCore1pifpmsmonitor2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1pifpmsmonitor2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1pifpmsmonitor2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1pifpmsmonitor2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1pifpmsmonitor2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1pifpmsmonitor2FieldCore1pifpmsmonitorviolateintrShift = 0
	RegisterCore1pifpmsmonitor2FieldCore1pifpmsmonitorviolateintrMask  = 0x1
)

// GetCore1pifpmsmonitorviolateintr Record core1 illegal access interrupt state.
func (r *RegisterCore1pifpmsmonitor2Type) GetCore1pifpmsmonitorviolateintr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsmonitor2FieldCore1pifpmsmonitorviolateintrMask) != 0
}

const (
	RegisterCore1pifpmsmonitor2FieldCore1pifpmsmonitorviolatestatushport0Shift = 1
	RegisterCore1pifpmsmonitor2FieldCore1pifpmsmonitorviolatestatushport0Mask  = 0x2
)

// GetCore1pifpmsmonitorviolatestatushport0 Record hport information when core1 initiate illegal access.
func (r *RegisterCore1pifpmsmonitor2Type) GetCore1pifpmsmonitorviolatestatushport0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsmonitor2FieldCore1pifpmsmonitorviolatestatushport0Mask) != 0
}

const (
	RegisterCore1pifpmsmonitor2FieldCore1pifpmsmonitorviolatestatushsizeShift = 2
	RegisterCore1pifpmsmonitor2FieldCore1pifpmsmonitorviolatestatushsizeMask  = 0x1c
)

// GetCore1pifpmsmonitorviolatestatushsize Record access type when core1 initate illegal access.
func (r *RegisterCore1pifpmsmonitor2Type) GetCore1pifpmsmonitorviolatestatushsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsmonitor2FieldCore1pifpmsmonitorviolatestatushsizeMask) >> RegisterCore1pifpmsmonitor2FieldCore1pifpmsmonitorviolatestatushsizeShift)
}

const (
	RegisterCore1pifpmsmonitor2FieldCore1pifpmsmonitorviolatestatushwriteShift = 5
	RegisterCore1pifpmsmonitor2FieldCore1pifpmsmonitorviolatestatushwriteMask  = 0x20
)

// GetCore1pifpmsmonitorviolatestatushwrite Record access direction when core1 initiate illegal access.
func (r *RegisterCore1pifpmsmonitor2Type) GetCore1pifpmsmonitorviolatestatushwrite() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsmonitor2FieldCore1pifpmsmonitorviolatestatushwriteMask) != 0
}

const (
	RegisterCore1pifpmsmonitor2FieldCore1pifpmsmonitorviolatestatushworldShift = 6
	RegisterCore1pifpmsmonitor2FieldCore1pifpmsmonitorviolatestatushworldMask  = 0xc0
)

// GetCore1pifpmsmonitorviolatestatushworld Record world information when core1 initiate illegal access.
func (r *RegisterCore1pifpmsmonitor2Type) GetCore1pifpmsmonitorviolatestatushworld() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsmonitor2FieldCore1pifpmsmonitorviolatestatushworldMask) >> RegisterCore1pifpmsmonitor2FieldCore1pifpmsmonitorviolatestatushworldShift)
}

// RegisterCore1pifpmsmonitor3Type core1 permission report register 3.
type RegisterCore1pifpmsmonitor3Type uint32

func (r *RegisterCore1pifpmsmonitor3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1pifpmsmonitor3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1pifpmsmonitor3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1pifpmsmonitor3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1pifpmsmonitor3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1pifpmsmonitor3FieldCore1pifpmsmonitorviolatestatushaddrShift = 0
	RegisterCore1pifpmsmonitor3FieldCore1pifpmsmonitorviolatestatushaddrMask  = 0xffffffff
)

// GetCore1pifpmsmonitorviolatestatushaddr Record address information when core1 initiate illegal access.
func (r *RegisterCore1pifpmsmonitor3Type) GetCore1pifpmsmonitorviolatestatushaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsmonitor3FieldCore1pifpmsmonitorviolatestatushaddrMask) >> RegisterCore1pifpmsmonitor3FieldCore1pifpmsmonitorviolatestatushaddrShift)
}

// RegisterCore1pifpmsmonitor4Type core1 permission report register 4.
type RegisterCore1pifpmsmonitor4Type uint32

func (r *RegisterCore1pifpmsmonitor4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1pifpmsmonitor4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1pifpmsmonitor4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1pifpmsmonitor4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1pifpmsmonitor4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1pifpmsmonitor4FieldCore1pifpmsmonitornonwordviolateclrShift = 0
	RegisterCore1pifpmsmonitor4FieldCore1pifpmsmonitornonwordviolateclrMask  = 0x1
)

// GetCore1pifpmsmonitornonwordviolateclr Set 1 to clear interrupt that core1 initiate unsupported access type.
func (r *RegisterCore1pifpmsmonitor4Type) GetCore1pifpmsmonitornonwordviolateclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsmonitor4FieldCore1pifpmsmonitornonwordviolateclrMask) != 0
}

// SetCore1pifpmsmonitornonwordviolateclr Set 1 to clear interrupt that core1 initiate unsupported access type.
func (r *RegisterCore1pifpmsmonitor4Type) SetCore1pifpmsmonitornonwordviolateclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1pifpmsmonitor4FieldCore1pifpmsmonitornonwordviolateclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsmonitor4FieldCore1pifpmsmonitornonwordviolateclrMask)
	}
}

const (
	RegisterCore1pifpmsmonitor4FieldCore1pifpmsmonitornonwordviolateenShift = 1
	RegisterCore1pifpmsmonitor4FieldCore1pifpmsmonitornonwordviolateenMask  = 0x2
)

// GetCore1pifpmsmonitornonwordviolateen Set 1 to enable interrupt that core1 initiate unsupported access type.
func (r *RegisterCore1pifpmsmonitor4Type) GetCore1pifpmsmonitornonwordviolateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsmonitor4FieldCore1pifpmsmonitornonwordviolateenMask) != 0
}

// SetCore1pifpmsmonitornonwordviolateen Set 1 to enable interrupt that core1 initiate unsupported access type.
func (r *RegisterCore1pifpmsmonitor4Type) SetCore1pifpmsmonitornonwordviolateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1pifpmsmonitor4FieldCore1pifpmsmonitornonwordviolateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1pifpmsmonitor4FieldCore1pifpmsmonitornonwordviolateenMask)
	}
}

// RegisterCore1pifpmsmonitor5Type core1 permission report register 5.
type RegisterCore1pifpmsmonitor5Type uint32

func (r *RegisterCore1pifpmsmonitor5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1pifpmsmonitor5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1pifpmsmonitor5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1pifpmsmonitor5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1pifpmsmonitor5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1pifpmsmonitor5FieldCore1pifpmsmonitornonwordviolateintrShift = 0
	RegisterCore1pifpmsmonitor5FieldCore1pifpmsmonitornonwordviolateintrMask  = 0x1
)

// GetCore1pifpmsmonitornonwordviolateintr Record core1 unsupported access type interrupt state.
func (r *RegisterCore1pifpmsmonitor5Type) GetCore1pifpmsmonitornonwordviolateintr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsmonitor5FieldCore1pifpmsmonitornonwordviolateintrMask) != 0
}

const (
	RegisterCore1pifpmsmonitor5FieldCore1pifpmsmonitornonwordviolatestatushsizeShift = 1
	RegisterCore1pifpmsmonitor5FieldCore1pifpmsmonitornonwordviolatestatushsizeMask  = 0x6
)

// GetCore1pifpmsmonitornonwordviolatestatushsize Record access type when core1 initiate unsupported access type.
func (r *RegisterCore1pifpmsmonitor5Type) GetCore1pifpmsmonitornonwordviolatestatushsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsmonitor5FieldCore1pifpmsmonitornonwordviolatestatushsizeMask) >> RegisterCore1pifpmsmonitor5FieldCore1pifpmsmonitornonwordviolatestatushsizeShift)
}

const (
	RegisterCore1pifpmsmonitor5FieldCore1pifpmsmonitornonwordviolatestatushworldShift = 3
	RegisterCore1pifpmsmonitor5FieldCore1pifpmsmonitornonwordviolatestatushworldMask  = 0x18
)

// GetCore1pifpmsmonitornonwordviolatestatushworld Record world information when core1 initiate unsupported access type.
func (r *RegisterCore1pifpmsmonitor5Type) GetCore1pifpmsmonitornonwordviolatestatushworld() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsmonitor5FieldCore1pifpmsmonitornonwordviolatestatushworldMask) >> RegisterCore1pifpmsmonitor5FieldCore1pifpmsmonitornonwordviolatestatushworldShift)
}

// RegisterCore1pifpmsmonitor6Type core1 permission report register 6.
type RegisterCore1pifpmsmonitor6Type uint32

func (r *RegisterCore1pifpmsmonitor6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1pifpmsmonitor6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1pifpmsmonitor6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1pifpmsmonitor6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1pifpmsmonitor6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1pifpmsmonitor6FieldCore1pifpmsmonitornonwordviolatestatushaddrShift = 0
	RegisterCore1pifpmsmonitor6FieldCore1pifpmsmonitornonwordviolatestatushaddrMask  = 0xffffffff
)

// GetCore1pifpmsmonitornonwordviolatestatushaddr Record address information when core1 initiate unsupported access type.
func (r *RegisterCore1pifpmsmonitor6Type) GetCore1pifpmsmonitornonwordviolatestatushaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1pifpmsmonitor6FieldCore1pifpmsmonitornonwordviolatestatushaddrMask) >> RegisterCore1pifpmsmonitor6FieldCore1pifpmsmonitornonwordviolatestatushaddrShift)
}

// RegisterCore1vecbaseoverridelockType core1 vecbase override configuration register 0
type RegisterCore1vecbaseoverridelockType uint32

func (r *RegisterCore1vecbaseoverridelockType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1vecbaseoverridelockType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1vecbaseoverridelockType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1vecbaseoverridelockType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1vecbaseoverridelockType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1vecbaseoverridelockFieldCore1vecbaseoverridelockShift = 0
	RegisterCore1vecbaseoverridelockFieldCore1vecbaseoverridelockMask  = 0x1
)

// GetCore1vecbaseoverridelock Set 1 to lock core1 vecbase configuration register
func (r *RegisterCore1vecbaseoverridelockType) GetCore1vecbaseoverridelock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1vecbaseoverridelockFieldCore1vecbaseoverridelockMask) != 0
}

// SetCore1vecbaseoverridelock Set 1 to lock core1 vecbase configuration register
func (r *RegisterCore1vecbaseoverridelockType) SetCore1vecbaseoverridelock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1vecbaseoverridelockFieldCore1vecbaseoverridelockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1vecbaseoverridelockFieldCore1vecbaseoverridelockMask)
	}
}

// RegisterCore1vecbaseoverride0Type core1 vecbase override configuration register 0
type RegisterCore1vecbaseoverride0Type uint32

func (r *RegisterCore1vecbaseoverride0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1vecbaseoverride0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1vecbaseoverride0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1vecbaseoverride0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1vecbaseoverride0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1vecbaseoverride0FieldCore1vecbaseworldmaskShift = 0
	RegisterCore1vecbaseoverride0FieldCore1vecbaseworldmaskMask  = 0x1
)

// GetCore1vecbaseworldmask Set 1 to mask world, then only world0_value will work.
func (r *RegisterCore1vecbaseoverride0Type) GetCore1vecbaseworldmask() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1vecbaseoverride0FieldCore1vecbaseworldmaskMask) != 0
}

// SetCore1vecbaseworldmask Set 1 to mask world, then only world0_value will work.
func (r *RegisterCore1vecbaseoverride0Type) SetCore1vecbaseworldmask(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1vecbaseoverride0FieldCore1vecbaseworldmaskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1vecbaseoverride0FieldCore1vecbaseworldmaskMask)
	}
}

// RegisterCore1vecbaseoverride1Type core1 vecbase override configuration register 1
type RegisterCore1vecbaseoverride1Type uint32

func (r *RegisterCore1vecbaseoverride1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1vecbaseoverride1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1vecbaseoverride1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1vecbaseoverride1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1vecbaseoverride1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1vecbaseoverride1FieldCore1vecbaseoverrideworld0valueShift = 0
	RegisterCore1vecbaseoverride1FieldCore1vecbaseoverrideworld0valueMask  = 0x3fffff
)

// GetCore1vecbaseoverrideworld0value world0 vecbase_override register, when core1 in world0 use this register to override vecbase register.
func (r *RegisterCore1vecbaseoverride1Type) GetCore1vecbaseoverrideworld0value() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1vecbaseoverride1FieldCore1vecbaseoverrideworld0valueMask) >> RegisterCore1vecbaseoverride1FieldCore1vecbaseoverrideworld0valueShift)
}

// SetCore1vecbaseoverrideworld0value world0 vecbase_override register, when core1 in world0 use this register to override vecbase register.
func (r *RegisterCore1vecbaseoverride1Type) SetCore1vecbaseoverrideworld0value(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1vecbaseoverride1FieldCore1vecbaseoverrideworld0valueMask)|(uint32(value)<<RegisterCore1vecbaseoverride1FieldCore1vecbaseoverrideworld0valueShift))
}

const (
	RegisterCore1vecbaseoverride1FieldCore1vecbaseoverrideselShift = 22
	RegisterCore1vecbaseoverride1FieldCore1vecbaseoverrideselMask  = 0xc00000
)

// GetCore1vecbaseoverridesel Set 0x3 to sel vecbase_override to override vecbase register.
func (r *RegisterCore1vecbaseoverride1Type) GetCore1vecbaseoverridesel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1vecbaseoverride1FieldCore1vecbaseoverrideselMask) >> RegisterCore1vecbaseoverride1FieldCore1vecbaseoverrideselShift)
}

// SetCore1vecbaseoverridesel Set 0x3 to sel vecbase_override to override vecbase register.
func (r *RegisterCore1vecbaseoverride1Type) SetCore1vecbaseoverridesel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1vecbaseoverride1FieldCore1vecbaseoverrideselMask)|(uint32(value)<<RegisterCore1vecbaseoverride1FieldCore1vecbaseoverrideselShift))
}

// RegisterCore1vecbaseoverride2Type core1 vecbase override configuration register 1
type RegisterCore1vecbaseoverride2Type uint32

func (r *RegisterCore1vecbaseoverride2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1vecbaseoverride2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1vecbaseoverride2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1vecbaseoverride2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1vecbaseoverride2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1vecbaseoverride2FieldCore1vecbaseoverrideworld1valueShift = 0
	RegisterCore1vecbaseoverride2FieldCore1vecbaseoverrideworld1valueMask  = 0x3fffff
)

// GetCore1vecbaseoverrideworld1value world1 vecbase_override register, when core1 in world1 use this register to override vecbase register.
func (r *RegisterCore1vecbaseoverride2Type) GetCore1vecbaseoverrideworld1value() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1vecbaseoverride2FieldCore1vecbaseoverrideworld1valueMask) >> RegisterCore1vecbaseoverride2FieldCore1vecbaseoverrideworld1valueShift)
}

// SetCore1vecbaseoverrideworld1value world1 vecbase_override register, when core1 in world1 use this register to override vecbase register.
func (r *RegisterCore1vecbaseoverride2Type) SetCore1vecbaseoverrideworld1value(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1vecbaseoverride2FieldCore1vecbaseoverrideworld1valueMask)|(uint32(value)<<RegisterCore1vecbaseoverride2FieldCore1vecbaseoverrideworld1valueShift))
}

// RegisterCore1toomanyexceptionsmoverride0Type core1 toomanyexception override configuration register 0.
type RegisterCore1toomanyexceptionsmoverride0Type uint32

func (r *RegisterCore1toomanyexceptionsmoverride0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1toomanyexceptionsmoverride0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1toomanyexceptionsmoverride0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1toomanyexceptionsmoverride0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1toomanyexceptionsmoverride0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1toomanyexceptionsmoverride0FieldCore1toomanyexceptionsmoverridelockShift = 0
	RegisterCore1toomanyexceptionsmoverride0FieldCore1toomanyexceptionsmoverridelockMask  = 0x1
)

// GetCore1toomanyexceptionsmoverridelock Set 1 to lock core1 toomanyexception override configuration register
func (r *RegisterCore1toomanyexceptionsmoverride0Type) GetCore1toomanyexceptionsmoverridelock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1toomanyexceptionsmoverride0FieldCore1toomanyexceptionsmoverridelockMask) != 0
}

// SetCore1toomanyexceptionsmoverridelock Set 1 to lock core1 toomanyexception override configuration register
func (r *RegisterCore1toomanyexceptionsmoverride0Type) SetCore1toomanyexceptionsmoverridelock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1toomanyexceptionsmoverride0FieldCore1toomanyexceptionsmoverridelockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1toomanyexceptionsmoverride0FieldCore1toomanyexceptionsmoverridelockMask)
	}
}

// RegisterCore1toomanyexceptionsmoverride1Type core1 toomanyexception override configuration register 1.
type RegisterCore1toomanyexceptionsmoverride1Type uint32

func (r *RegisterCore1toomanyexceptionsmoverride1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1toomanyexceptionsmoverride1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1toomanyexceptionsmoverride1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1toomanyexceptionsmoverride1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1toomanyexceptionsmoverride1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1toomanyexceptionsmoverride1FieldCore1toomanyexceptionsmoverrideShift = 0
	RegisterCore1toomanyexceptionsmoverride1FieldCore1toomanyexceptionsmoverrideMask  = 0x1
)

// GetCore1toomanyexceptionsmoverride Set 1 to mask toomanyexception.
func (r *RegisterCore1toomanyexceptionsmoverride1Type) GetCore1toomanyexceptionsmoverride() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1toomanyexceptionsmoverride1FieldCore1toomanyexceptionsmoverrideMask) != 0
}

// SetCore1toomanyexceptionsmoverride Set 1 to mask toomanyexception.
func (r *RegisterCore1toomanyexceptionsmoverride1Type) SetCore1toomanyexceptionsmoverride(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1toomanyexceptionsmoverride1FieldCore1toomanyexceptionsmoverrideMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1toomanyexceptionsmoverride1FieldCore1toomanyexceptionsmoverrideMask)
	}
}

// RegisterBackupbuspmsconstrain0Type BackUp access peripherals permission configuration register 0.
type RegisterBackupbuspmsconstrain0Type uint32

func (r *RegisterBackupbuspmsconstrain0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBackupbuspmsconstrain0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBackupbuspmsconstrain0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBackupbuspmsconstrain0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBackupbuspmsconstrain0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBackupbuspmsconstrain0FieldBackupbuspmsconstrainlockShift = 0
	RegisterBackupbuspmsconstrain0FieldBackupbuspmsconstrainlockMask  = 0x1
)

// GetBackupbuspmsconstrainlock Set 1 to lock BackUp permission configuration registers.
func (r *RegisterBackupbuspmsconstrain0Type) GetBackupbuspmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain0FieldBackupbuspmsconstrainlockMask) != 0
}

// SetBackupbuspmsconstrainlock Set 1 to lock BackUp permission configuration registers.
func (r *RegisterBackupbuspmsconstrain0Type) SetBackupbuspmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBackupbuspmsconstrain0FieldBackupbuspmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain0FieldBackupbuspmsconstrainlockMask)
	}
}

// RegisterBackupbuspmsconstrain1Type BackUp access peripherals permission configuration register 1.
type RegisterBackupbuspmsconstrain1Type uint32

func (r *RegisterBackupbuspmsconstrain1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBackupbuspmsconstrain1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBackupbuspmsconstrain1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBackupbuspmsconstrain1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBackupbuspmsconstrain1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainuartShift = 0
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainuartMask  = 0x3
)

// GetBackupbuspmsconstrainuart BackUp access uart permission.
func (r *RegisterBackupbuspmsconstrain1Type) GetBackupbuspmsconstrainuart() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainuartMask) >> RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainuartShift)
}

// SetBackupbuspmsconstrainuart BackUp access uart permission.
func (r *RegisterBackupbuspmsconstrain1Type) SetBackupbuspmsconstrainuart(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainuartMask)|(uint32(value)<<RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainuartShift))
}

const (
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraing0spi1Shift = 2
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraing0spi1Mask  = 0xc
)

// GetBackupbuspmsconstraing0spi1 BackUp access g0spi_1 permission.
func (r *RegisterBackupbuspmsconstrain1Type) GetBackupbuspmsconstraing0spi1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraing0spi1Mask) >> RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraing0spi1Shift)
}

// SetBackupbuspmsconstraing0spi1 BackUp access g0spi_1 permission.
func (r *RegisterBackupbuspmsconstrain1Type) SetBackupbuspmsconstraing0spi1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraing0spi1Mask)|(uint32(value)<<RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraing0spi1Shift))
}

const (
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraing0spi0Shift = 4
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraing0spi0Mask  = 0x30
)

// GetBackupbuspmsconstraing0spi0 BackUp access g0spi_0 permission.
func (r *RegisterBackupbuspmsconstrain1Type) GetBackupbuspmsconstraing0spi0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraing0spi0Mask) >> RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraing0spi0Shift)
}

// SetBackupbuspmsconstraing0spi0 BackUp access g0spi_0 permission.
func (r *RegisterBackupbuspmsconstrain1Type) SetBackupbuspmsconstraing0spi0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraing0spi0Mask)|(uint32(value)<<RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraing0spi0Shift))
}

const (
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraingpioShift = 6
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraingpioMask  = 0xc0
)

// GetBackupbuspmsconstraingpio BackUp access gpio permission.
func (r *RegisterBackupbuspmsconstrain1Type) GetBackupbuspmsconstraingpio() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraingpioMask) >> RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraingpioShift)
}

// SetBackupbuspmsconstraingpio BackUp access gpio permission.
func (r *RegisterBackupbuspmsconstrain1Type) SetBackupbuspmsconstraingpio(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraingpioMask)|(uint32(value)<<RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraingpioShift))
}

const (
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainfe2Shift = 8
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainfe2Mask  = 0x300
)

// GetBackupbuspmsconstrainfe2 BackUp access fe2 permission.
func (r *RegisterBackupbuspmsconstrain1Type) GetBackupbuspmsconstrainfe2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainfe2Mask) >> RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainfe2Shift)
}

// SetBackupbuspmsconstrainfe2 BackUp access fe2 permission.
func (r *RegisterBackupbuspmsconstrain1Type) SetBackupbuspmsconstrainfe2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainfe2Mask)|(uint32(value)<<RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainfe2Shift))
}

const (
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainfeShift = 10
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainfeMask  = 0xc00
)

// GetBackupbuspmsconstrainfe BackUp access fe permission.
func (r *RegisterBackupbuspmsconstrain1Type) GetBackupbuspmsconstrainfe() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainfeMask) >> RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainfeShift)
}

// SetBackupbuspmsconstrainfe BackUp access fe permission.
func (r *RegisterBackupbuspmsconstrain1Type) SetBackupbuspmsconstrainfe(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainfeMask)|(uint32(value)<<RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainfeShift))
}

const (
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainrtcShift = 14
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainrtcMask  = 0xc000
)

// GetBackupbuspmsconstrainrtc BackUp access rtc permission.
func (r *RegisterBackupbuspmsconstrain1Type) GetBackupbuspmsconstrainrtc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainrtcMask) >> RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainrtcShift)
}

// SetBackupbuspmsconstrainrtc BackUp access rtc permission.
func (r *RegisterBackupbuspmsconstrain1Type) SetBackupbuspmsconstrainrtc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainrtcMask)|(uint32(value)<<RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainrtcShift))
}

const (
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainiomuxShift = 16
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainiomuxMask  = 0x30000
)

// GetBackupbuspmsconstrainiomux BackUp access io_mux permission.
func (r *RegisterBackupbuspmsconstrain1Type) GetBackupbuspmsconstrainiomux() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainiomuxMask) >> RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainiomuxShift)
}

// SetBackupbuspmsconstrainiomux BackUp access io_mux permission.
func (r *RegisterBackupbuspmsconstrain1Type) SetBackupbuspmsconstrainiomux(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainiomuxMask)|(uint32(value)<<RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainiomuxShift))
}

const (
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainhinfShift = 20
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainhinfMask  = 0x300000
)

// GetBackupbuspmsconstrainhinf BackUp access hinf permission.
func (r *RegisterBackupbuspmsconstrain1Type) GetBackupbuspmsconstrainhinf() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainhinfMask) >> RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainhinfShift)
}

// SetBackupbuspmsconstrainhinf BackUp access hinf permission.
func (r *RegisterBackupbuspmsconstrain1Type) SetBackupbuspmsconstrainhinf(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainhinfMask)|(uint32(value)<<RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainhinfShift))
}

const (
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainmiscShift = 24
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainmiscMask  = 0x3000000
)

// GetBackupbuspmsconstrainmisc BackUp access misc permission.
func (r *RegisterBackupbuspmsconstrain1Type) GetBackupbuspmsconstrainmisc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainmiscMask) >> RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainmiscShift)
}

// SetBackupbuspmsconstrainmisc BackUp access misc permission.
func (r *RegisterBackupbuspmsconstrain1Type) SetBackupbuspmsconstrainmisc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainmiscMask)|(uint32(value)<<RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainmiscShift))
}

const (
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraini2cShift = 26
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraini2cMask  = 0xc000000
)

// GetBackupbuspmsconstraini2c BackUp access i2c permission.
func (r *RegisterBackupbuspmsconstrain1Type) GetBackupbuspmsconstraini2c() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraini2cMask) >> RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraini2cShift)
}

// SetBackupbuspmsconstraini2c BackUp access i2c permission.
func (r *RegisterBackupbuspmsconstrain1Type) SetBackupbuspmsconstraini2c(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraini2cMask)|(uint32(value)<<RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraini2cShift))
}

const (
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraini2s0Shift = 28
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraini2s0Mask  = 0x30000000
)

// GetBackupbuspmsconstraini2s0 BackUp access i2s0 permission.
func (r *RegisterBackupbuspmsconstrain1Type) GetBackupbuspmsconstraini2s0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraini2s0Mask) >> RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraini2s0Shift)
}

// SetBackupbuspmsconstraini2s0 BackUp access i2s0 permission.
func (r *RegisterBackupbuspmsconstrain1Type) SetBackupbuspmsconstraini2s0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraini2s0Mask)|(uint32(value)<<RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraini2s0Shift))
}

const (
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainuart1Shift = 30
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainuart1Mask  = 0xc0000000
)

// GetBackupbuspmsconstrainuart1 BackUp access uart1 permission.
func (r *RegisterBackupbuspmsconstrain1Type) GetBackupbuspmsconstrainuart1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainuart1Mask) >> RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainuart1Shift)
}

// SetBackupbuspmsconstrainuart1 BackUp access uart1 permission.
func (r *RegisterBackupbuspmsconstrain1Type) SetBackupbuspmsconstrainuart1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainuart1Mask)|(uint32(value)<<RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainuart1Shift))
}

// RegisterBackupbuspmsconstrain2Type BackUp access peripherals permission configuration register 2.
type RegisterBackupbuspmsconstrain2Type uint32

func (r *RegisterBackupbuspmsconstrain2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBackupbuspmsconstrain2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBackupbuspmsconstrain2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBackupbuspmsconstrain2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBackupbuspmsconstrain2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainbtShift = 0
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainbtMask  = 0x3
)

// GetBackupbuspmsconstrainbt BackUp access bt permission.
func (r *RegisterBackupbuspmsconstrain2Type) GetBackupbuspmsconstrainbt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainbtMask) >> RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainbtShift)
}

// SetBackupbuspmsconstrainbt BackUp access bt permission.
func (r *RegisterBackupbuspmsconstrain2Type) SetBackupbuspmsconstrainbt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainbtMask)|(uint32(value)<<RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainbtShift))
}

const (
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraini2cext0Shift = 4
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraini2cext0Mask  = 0x30
)

// GetBackupbuspmsconstraini2cext0 BackUp access i2c_ext0 permission.
func (r *RegisterBackupbuspmsconstrain2Type) GetBackupbuspmsconstraini2cext0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraini2cext0Mask) >> RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraini2cext0Shift)
}

// SetBackupbuspmsconstraini2cext0 BackUp access i2c_ext0 permission.
func (r *RegisterBackupbuspmsconstrain2Type) SetBackupbuspmsconstraini2cext0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraini2cext0Mask)|(uint32(value)<<RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraini2cext0Shift))
}

const (
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainuhci0Shift = 6
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainuhci0Mask  = 0xc0
)

// GetBackupbuspmsconstrainuhci0 BackUp access uhci0 permission.
func (r *RegisterBackupbuspmsconstrain2Type) GetBackupbuspmsconstrainuhci0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainuhci0Mask) >> RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainuhci0Shift)
}

// SetBackupbuspmsconstrainuhci0 BackUp access uhci0 permission.
func (r *RegisterBackupbuspmsconstrain2Type) SetBackupbuspmsconstrainuhci0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainuhci0Mask)|(uint32(value)<<RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainuhci0Shift))
}

const (
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainslchostShift = 8
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainslchostMask  = 0x300
)

// GetBackupbuspmsconstrainslchost BackUp access slchost permission.
func (r *RegisterBackupbuspmsconstrain2Type) GetBackupbuspmsconstrainslchost() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainslchostMask) >> RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainslchostShift)
}

// SetBackupbuspmsconstrainslchost BackUp access slchost permission.
func (r *RegisterBackupbuspmsconstrain2Type) SetBackupbuspmsconstrainslchost(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainslchostMask)|(uint32(value)<<RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainslchostShift))
}

const (
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainrmtShift = 10
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainrmtMask  = 0xc00
)

// GetBackupbuspmsconstrainrmt BackUp access rmt permission.
func (r *RegisterBackupbuspmsconstrain2Type) GetBackupbuspmsconstrainrmt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainrmtMask) >> RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainrmtShift)
}

// SetBackupbuspmsconstrainrmt BackUp access rmt permission.
func (r *RegisterBackupbuspmsconstrain2Type) SetBackupbuspmsconstrainrmt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainrmtMask)|(uint32(value)<<RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainrmtShift))
}

const (
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainpcntShift = 12
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainpcntMask  = 0x3000
)

// GetBackupbuspmsconstrainpcnt BackUp access pcnt permission.
func (r *RegisterBackupbuspmsconstrain2Type) GetBackupbuspmsconstrainpcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainpcntMask) >> RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainpcntShift)
}

// SetBackupbuspmsconstrainpcnt BackUp access pcnt permission.
func (r *RegisterBackupbuspmsconstrain2Type) SetBackupbuspmsconstrainpcnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainpcntMask)|(uint32(value)<<RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainpcntShift))
}

const (
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainslcShift = 14
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainslcMask  = 0xc000
)

// GetBackupbuspmsconstrainslc BackUp access slc permission.
func (r *RegisterBackupbuspmsconstrain2Type) GetBackupbuspmsconstrainslc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainslcMask) >> RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainslcShift)
}

// SetBackupbuspmsconstrainslc BackUp access slc permission.
func (r *RegisterBackupbuspmsconstrain2Type) SetBackupbuspmsconstrainslc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainslcMask)|(uint32(value)<<RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainslcShift))
}

const (
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainledcShift = 16
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainledcMask  = 0x30000
)

// GetBackupbuspmsconstrainledc BackUp access ledc permission.
func (r *RegisterBackupbuspmsconstrain2Type) GetBackupbuspmsconstrainledc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainledcMask) >> RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainledcShift)
}

// SetBackupbuspmsconstrainledc BackUp access ledc permission.
func (r *RegisterBackupbuspmsconstrain2Type) SetBackupbuspmsconstrainledc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainledcMask)|(uint32(value)<<RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainledcShift))
}

const (
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainbackupShift = 18
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainbackupMask  = 0xc0000
)

// GetBackupbuspmsconstrainbackup BackUp access backup permission.
func (r *RegisterBackupbuspmsconstrain2Type) GetBackupbuspmsconstrainbackup() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainbackupMask) >> RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainbackupShift)
}

// SetBackupbuspmsconstrainbackup BackUp access backup permission.
func (r *RegisterBackupbuspmsconstrain2Type) SetBackupbuspmsconstrainbackup(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainbackupMask)|(uint32(value)<<RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainbackupShift))
}

const (
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainbbShift = 22
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainbbMask  = 0xc00000
)

// GetBackupbuspmsconstrainbb BackUp access bb permission.
func (r *RegisterBackupbuspmsconstrain2Type) GetBackupbuspmsconstrainbb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainbbMask) >> RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainbbShift)
}

// SetBackupbuspmsconstrainbb BackUp access bb permission.
func (r *RegisterBackupbuspmsconstrain2Type) SetBackupbuspmsconstrainbb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainbbMask)|(uint32(value)<<RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainbbShift))
}

const (
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainpwm0Shift = 24
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainpwm0Mask  = 0x3000000
)

// GetBackupbuspmsconstrainpwm0 BackUp access pwm0 permission.
func (r *RegisterBackupbuspmsconstrain2Type) GetBackupbuspmsconstrainpwm0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainpwm0Mask) >> RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainpwm0Shift)
}

// SetBackupbuspmsconstrainpwm0 BackUp access pwm0 permission.
func (r *RegisterBackupbuspmsconstrain2Type) SetBackupbuspmsconstrainpwm0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainpwm0Mask)|(uint32(value)<<RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainpwm0Shift))
}

const (
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraintimergroupShift = 26
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraintimergroupMask  = 0xc000000
)

// GetBackupbuspmsconstraintimergroup BackUp access timergroup permission.
func (r *RegisterBackupbuspmsconstrain2Type) GetBackupbuspmsconstraintimergroup() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraintimergroupMask) >> RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraintimergroupShift)
}

// SetBackupbuspmsconstraintimergroup BackUp access timergroup permission.
func (r *RegisterBackupbuspmsconstrain2Type) SetBackupbuspmsconstraintimergroup(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraintimergroupMask)|(uint32(value)<<RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraintimergroupShift))
}

const (
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraintimergroup1Shift = 28
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraintimergroup1Mask  = 0x30000000
)

// GetBackupbuspmsconstraintimergroup1 BackUp access timergroup1 permission.
func (r *RegisterBackupbuspmsconstrain2Type) GetBackupbuspmsconstraintimergroup1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraintimergroup1Mask) >> RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraintimergroup1Shift)
}

// SetBackupbuspmsconstraintimergroup1 BackUp access timergroup1 permission.
func (r *RegisterBackupbuspmsconstrain2Type) SetBackupbuspmsconstraintimergroup1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraintimergroup1Mask)|(uint32(value)<<RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraintimergroup1Shift))
}

const (
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainsystimerShift = 30
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainsystimerMask  = 0xc0000000
)

// GetBackupbuspmsconstrainsystimer BackUp access systimer permission.
func (r *RegisterBackupbuspmsconstrain2Type) GetBackupbuspmsconstrainsystimer() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainsystimerMask) >> RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainsystimerShift)
}

// SetBackupbuspmsconstrainsystimer BackUp access systimer permission.
func (r *RegisterBackupbuspmsconstrain2Type) SetBackupbuspmsconstrainsystimer(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainsystimerMask)|(uint32(value)<<RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainsystimerShift))
}

// RegisterBackupbuspmsconstrain3Type BackUp access peripherals permission configuration register 3.
type RegisterBackupbuspmsconstrain3Type uint32

func (r *RegisterBackupbuspmsconstrain3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBackupbuspmsconstrain3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBackupbuspmsconstrain3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBackupbuspmsconstrain3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBackupbuspmsconstrain3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainspi2Shift = 0
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainspi2Mask  = 0x3
)

// GetBackupbuspmsconstrainspi2 BackUp access spi_2 permission.
func (r *RegisterBackupbuspmsconstrain3Type) GetBackupbuspmsconstrainspi2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainspi2Mask) >> RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainspi2Shift)
}

// SetBackupbuspmsconstrainspi2 BackUp access spi_2 permission.
func (r *RegisterBackupbuspmsconstrain3Type) SetBackupbuspmsconstrainspi2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainspi2Mask)|(uint32(value)<<RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainspi2Shift))
}

const (
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainspi3Shift = 2
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainspi3Mask  = 0xc
)

// GetBackupbuspmsconstrainspi3 BackUp access spi_3 permission.
func (r *RegisterBackupbuspmsconstrain3Type) GetBackupbuspmsconstrainspi3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainspi3Mask) >> RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainspi3Shift)
}

// SetBackupbuspmsconstrainspi3 BackUp access spi_3 permission.
func (r *RegisterBackupbuspmsconstrain3Type) SetBackupbuspmsconstrainspi3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainspi3Mask)|(uint32(value)<<RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainspi3Shift))
}

const (
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainapbctrlShift = 4
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainapbctrlMask  = 0x30
)

// GetBackupbuspmsconstrainapbctrl BackUp access apb_ctrl permission.
func (r *RegisterBackupbuspmsconstrain3Type) GetBackupbuspmsconstrainapbctrl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainapbctrlMask) >> RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainapbctrlShift)
}

// SetBackupbuspmsconstrainapbctrl BackUp access apb_ctrl permission.
func (r *RegisterBackupbuspmsconstrain3Type) SetBackupbuspmsconstrainapbctrl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainapbctrlMask)|(uint32(value)<<RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainapbctrlShift))
}

const (
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstraini2cext1Shift = 6
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstraini2cext1Mask  = 0xc0
)

// GetBackupbuspmsconstraini2cext1 BackUp access i2c_ext1 permission.
func (r *RegisterBackupbuspmsconstrain3Type) GetBackupbuspmsconstraini2cext1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstraini2cext1Mask) >> RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstraini2cext1Shift)
}

// SetBackupbuspmsconstraini2cext1 BackUp access i2c_ext1 permission.
func (r *RegisterBackupbuspmsconstrain3Type) SetBackupbuspmsconstraini2cext1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstraini2cext1Mask)|(uint32(value)<<RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstraini2cext1Shift))
}

const (
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainsdiohostShift = 8
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainsdiohostMask  = 0x300
)

// GetBackupbuspmsconstrainsdiohost BackUp access sdio_host permission.
func (r *RegisterBackupbuspmsconstrain3Type) GetBackupbuspmsconstrainsdiohost() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainsdiohostMask) >> RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainsdiohostShift)
}

// SetBackupbuspmsconstrainsdiohost BackUp access sdio_host permission.
func (r *RegisterBackupbuspmsconstrain3Type) SetBackupbuspmsconstrainsdiohost(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainsdiohostMask)|(uint32(value)<<RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainsdiohostShift))
}

const (
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstraincanShift = 10
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstraincanMask  = 0xc00
)

// GetBackupbuspmsconstraincan BackUp access can permission.
func (r *RegisterBackupbuspmsconstrain3Type) GetBackupbuspmsconstraincan() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstraincanMask) >> RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstraincanShift)
}

// SetBackupbuspmsconstraincan BackUp access can permission.
func (r *RegisterBackupbuspmsconstrain3Type) SetBackupbuspmsconstraincan(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstraincanMask)|(uint32(value)<<RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstraincanShift))
}

const (
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainpwm1Shift = 12
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainpwm1Mask  = 0x3000
)

// GetBackupbuspmsconstrainpwm1 BackUp access pwm1 permission.
func (r *RegisterBackupbuspmsconstrain3Type) GetBackupbuspmsconstrainpwm1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainpwm1Mask) >> RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainpwm1Shift)
}

// SetBackupbuspmsconstrainpwm1 BackUp access pwm1 permission.
func (r *RegisterBackupbuspmsconstrain3Type) SetBackupbuspmsconstrainpwm1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainpwm1Mask)|(uint32(value)<<RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainpwm1Shift))
}

const (
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstraini2s1Shift = 14
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstraini2s1Mask  = 0xc000
)

// GetBackupbuspmsconstraini2s1 BackUp access i2s1 permission.
func (r *RegisterBackupbuspmsconstrain3Type) GetBackupbuspmsconstraini2s1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstraini2s1Mask) >> RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstraini2s1Shift)
}

// SetBackupbuspmsconstraini2s1 BackUp access i2s1 permission.
func (r *RegisterBackupbuspmsconstrain3Type) SetBackupbuspmsconstraini2s1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstraini2s1Mask)|(uint32(value)<<RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstraini2s1Shift))
}

const (
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainuart2Shift = 16
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainuart2Mask  = 0x30000
)

// GetBackupbuspmsconstrainuart2 BackUp access uart2 permission.
func (r *RegisterBackupbuspmsconstrain3Type) GetBackupbuspmsconstrainuart2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainuart2Mask) >> RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainuart2Shift)
}

// SetBackupbuspmsconstrainuart2 BackUp access uart2 permission.
func (r *RegisterBackupbuspmsconstrain3Type) SetBackupbuspmsconstrainuart2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainuart2Mask)|(uint32(value)<<RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainuart2Shift))
}

const (
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainrwbtShift = 22
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainrwbtMask  = 0xc00000
)

// GetBackupbuspmsconstrainrwbt BackUp access rwbt permission.
func (r *RegisterBackupbuspmsconstrain3Type) GetBackupbuspmsconstrainrwbt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainrwbtMask) >> RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainrwbtShift)
}

// SetBackupbuspmsconstrainrwbt BackUp access rwbt permission.
func (r *RegisterBackupbuspmsconstrain3Type) SetBackupbuspmsconstrainrwbt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainrwbtMask)|(uint32(value)<<RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainrwbtShift))
}

const (
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainwifimacShift = 26
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainwifimacMask  = 0xc000000
)

// GetBackupbuspmsconstrainwifimac BackUp access wifimac permission.
func (r *RegisterBackupbuspmsconstrain3Type) GetBackupbuspmsconstrainwifimac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainwifimacMask) >> RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainwifimacShift)
}

// SetBackupbuspmsconstrainwifimac BackUp access wifimac permission.
func (r *RegisterBackupbuspmsconstrain3Type) SetBackupbuspmsconstrainwifimac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainwifimacMask)|(uint32(value)<<RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainwifimacShift))
}

const (
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainpwrShift = 28
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainpwrMask  = 0x30000000
)

// GetBackupbuspmsconstrainpwr BackUp access pwr permission.
func (r *RegisterBackupbuspmsconstrain3Type) GetBackupbuspmsconstrainpwr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainpwrMask) >> RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainpwrShift)
}

// SetBackupbuspmsconstrainpwr BackUp access pwr permission.
func (r *RegisterBackupbuspmsconstrain3Type) SetBackupbuspmsconstrainpwr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainpwrMask)|(uint32(value)<<RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainpwrShift))
}

// RegisterBackupbuspmsconstrain4Type BackUp access peripherals permission configuration register 4.
type RegisterBackupbuspmsconstrain4Type uint32

func (r *RegisterBackupbuspmsconstrain4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBackupbuspmsconstrain4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBackupbuspmsconstrain4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBackupbuspmsconstrain4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBackupbuspmsconstrain4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainusbdeviceShift = 0
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainusbdeviceMask  = 0x3
)

// GetBackupbuspmsconstrainusbdevice BackUp access usb_device permission.
func (r *RegisterBackupbuspmsconstrain4Type) GetBackupbuspmsconstrainusbdevice() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainusbdeviceMask) >> RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainusbdeviceShift)
}

// SetBackupbuspmsconstrainusbdevice BackUp access usb_device permission.
func (r *RegisterBackupbuspmsconstrain4Type) SetBackupbuspmsconstrainusbdevice(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainusbdeviceMask)|(uint32(value)<<RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainusbdeviceShift))
}

const (
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainusbwrapShift = 2
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainusbwrapMask  = 0xc
)

// GetBackupbuspmsconstrainusbwrap BackUp access usb_wrap permission.
func (r *RegisterBackupbuspmsconstrain4Type) GetBackupbuspmsconstrainusbwrap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainusbwrapMask) >> RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainusbwrapShift)
}

// SetBackupbuspmsconstrainusbwrap BackUp access usb_wrap permission.
func (r *RegisterBackupbuspmsconstrain4Type) SetBackupbuspmsconstrainusbwrap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainusbwrapMask)|(uint32(value)<<RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainusbwrapShift))
}

const (
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraincryptoperiShift = 4
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraincryptoperiMask  = 0x30
)

// GetBackupbuspmsconstraincryptoperi BackUp access crypto_peri permission.
func (r *RegisterBackupbuspmsconstrain4Type) GetBackupbuspmsconstraincryptoperi() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraincryptoperiMask) >> RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraincryptoperiShift)
}

// SetBackupbuspmsconstraincryptoperi BackUp access crypto_peri permission.
func (r *RegisterBackupbuspmsconstrain4Type) SetBackupbuspmsconstraincryptoperi(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraincryptoperiMask)|(uint32(value)<<RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraincryptoperiShift))
}

const (
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraincryptodmaShift = 6
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraincryptodmaMask  = 0xc0
)

// GetBackupbuspmsconstraincryptodma BackUp access crypto_dma permission.
func (r *RegisterBackupbuspmsconstrain4Type) GetBackupbuspmsconstraincryptodma() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraincryptodmaMask) >> RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraincryptodmaShift)
}

// SetBackupbuspmsconstraincryptodma BackUp access crypto_dma permission.
func (r *RegisterBackupbuspmsconstrain4Type) SetBackupbuspmsconstraincryptodma(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraincryptodmaMask)|(uint32(value)<<RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraincryptodmaShift))
}

const (
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainapbadcShift = 8
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainapbadcMask  = 0x300
)

// GetBackupbuspmsconstrainapbadc BackUp access apb_adc permission.
func (r *RegisterBackupbuspmsconstrain4Type) GetBackupbuspmsconstrainapbadc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainapbadcMask) >> RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainapbadcShift)
}

// SetBackupbuspmsconstrainapbadc BackUp access apb_adc permission.
func (r *RegisterBackupbuspmsconstrain4Type) SetBackupbuspmsconstrainapbadc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainapbadcMask)|(uint32(value)<<RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainapbadcShift))
}

const (
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainlcdcamShift = 10
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainlcdcamMask  = 0xc00
)

// GetBackupbuspmsconstrainlcdcam BackUp access lcd_cam permission.
func (r *RegisterBackupbuspmsconstrain4Type) GetBackupbuspmsconstrainlcdcam() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainlcdcamMask) >> RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainlcdcamShift)
}

// SetBackupbuspmsconstrainlcdcam BackUp access lcd_cam permission.
func (r *RegisterBackupbuspmsconstrain4Type) SetBackupbuspmsconstrainlcdcam(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainlcdcamMask)|(uint32(value)<<RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainlcdcamShift))
}

const (
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainbtpwrShift = 12
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainbtpwrMask  = 0x3000
)

// GetBackupbuspmsconstrainbtpwr BackUp access bt_pwr permission.
func (r *RegisterBackupbuspmsconstrain4Type) GetBackupbuspmsconstrainbtpwr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainbtpwrMask) >> RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainbtpwrShift)
}

// SetBackupbuspmsconstrainbtpwr BackUp access bt_pwr permission.
func (r *RegisterBackupbuspmsconstrain4Type) SetBackupbuspmsconstrainbtpwr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainbtpwrMask)|(uint32(value)<<RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainbtpwrShift))
}

const (
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainusbShift = 14
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainusbMask  = 0xc000
)

// GetBackupbuspmsconstrainusb BackUp access usb permission.
func (r *RegisterBackupbuspmsconstrain4Type) GetBackupbuspmsconstrainusb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainusbMask) >> RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainusbShift)
}

// SetBackupbuspmsconstrainusb BackUp access usb permission.
func (r *RegisterBackupbuspmsconstrain4Type) SetBackupbuspmsconstrainusb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainusbMask)|(uint32(value)<<RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainusbShift))
}

const (
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainsystemShift = 16
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainsystemMask  = 0x30000
)

// GetBackupbuspmsconstrainsystem BackUp access system permission.
func (r *RegisterBackupbuspmsconstrain4Type) GetBackupbuspmsconstrainsystem() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainsystemMask) >> RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainsystemShift)
}

// SetBackupbuspmsconstrainsystem BackUp access system permission.
func (r *RegisterBackupbuspmsconstrain4Type) SetBackupbuspmsconstrainsystem(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainsystemMask)|(uint32(value)<<RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainsystemShift))
}

const (
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainsensitiveShift = 18
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainsensitiveMask  = 0xc0000
)

// GetBackupbuspmsconstrainsensitive BackUp access sensitive permission.
func (r *RegisterBackupbuspmsconstrain4Type) GetBackupbuspmsconstrainsensitive() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainsensitiveMask) >> RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainsensitiveShift)
}

// SetBackupbuspmsconstrainsensitive BackUp access sensitive permission.
func (r *RegisterBackupbuspmsconstrain4Type) SetBackupbuspmsconstrainsensitive(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainsensitiveMask)|(uint32(value)<<RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainsensitiveShift))
}

const (
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraininterruptShift = 20
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraininterruptMask  = 0x300000
)

// GetBackupbuspmsconstraininterrupt BackUp access interrupt permission.
func (r *RegisterBackupbuspmsconstrain4Type) GetBackupbuspmsconstraininterrupt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraininterruptMask) >> RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraininterruptShift)
}

// SetBackupbuspmsconstraininterrupt BackUp access interrupt permission.
func (r *RegisterBackupbuspmsconstrain4Type) SetBackupbuspmsconstraininterrupt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraininterruptMask)|(uint32(value)<<RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraininterruptShift))
}

const (
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraindmacopyShift = 22
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraindmacopyMask  = 0xc00000
)

// GetBackupbuspmsconstraindmacopy BackUp access dma_copy permission.
func (r *RegisterBackupbuspmsconstrain4Type) GetBackupbuspmsconstraindmacopy() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraindmacopyMask) >> RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraindmacopyShift)
}

// SetBackupbuspmsconstraindmacopy BackUp access dma_copy permission.
func (r *RegisterBackupbuspmsconstrain4Type) SetBackupbuspmsconstraindmacopy(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraindmacopyMask)|(uint32(value)<<RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraindmacopyShift))
}

const (
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraincacheconfigShift = 24
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraincacheconfigMask  = 0x3000000
)

// GetBackupbuspmsconstraincacheconfig BackUp access cache_config permission.
func (r *RegisterBackupbuspmsconstrain4Type) GetBackupbuspmsconstraincacheconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraincacheconfigMask) >> RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraincacheconfigShift)
}

// SetBackupbuspmsconstraincacheconfig BackUp access cache_config permission.
func (r *RegisterBackupbuspmsconstrain4Type) SetBackupbuspmsconstraincacheconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraincacheconfigMask)|(uint32(value)<<RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraincacheconfigShift))
}

const (
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainadShift = 26
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainadMask  = 0xc000000
)

// GetBackupbuspmsconstrainad BackUp access ad permission.
func (r *RegisterBackupbuspmsconstrain4Type) GetBackupbuspmsconstrainad() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainadMask) >> RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainadShift)
}

// SetBackupbuspmsconstrainad BackUp access ad permission.
func (r *RegisterBackupbuspmsconstrain4Type) SetBackupbuspmsconstrainad(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainadMask)|(uint32(value)<<RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainadShift))
}

const (
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraindioShift = 28
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraindioMask  = 0x30000000
)

// GetBackupbuspmsconstraindio BackUp access dio permission.
func (r *RegisterBackupbuspmsconstrain4Type) GetBackupbuspmsconstraindio() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraindioMask) >> RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraindioShift)
}

// SetBackupbuspmsconstraindio BackUp access dio permission.
func (r *RegisterBackupbuspmsconstrain4Type) SetBackupbuspmsconstraindio(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraindioMask)|(uint32(value)<<RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraindioShift))
}

const (
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainworldcontrollerShift = 30
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainworldcontrollerMask  = 0xc0000000
)

// GetBackupbuspmsconstrainworldcontroller BackUp access world_controller permission.
func (r *RegisterBackupbuspmsconstrain4Type) GetBackupbuspmsconstrainworldcontroller() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainworldcontrollerMask) >> RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainworldcontrollerShift)
}

// SetBackupbuspmsconstrainworldcontroller BackUp access world_controller permission.
func (r *RegisterBackupbuspmsconstrain4Type) SetBackupbuspmsconstrainworldcontroller(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainworldcontrollerMask)|(uint32(value)<<RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainworldcontrollerShift))
}

// RegisterBackupbuspmsconstrain5Type BackUp access peripherals permission configuration register 5.
type RegisterBackupbuspmsconstrain5Type uint32

func (r *RegisterBackupbuspmsconstrain5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBackupbuspmsconstrain5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBackupbuspmsconstrain5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBackupbuspmsconstrain5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBackupbuspmsconstrain5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBackupbuspmsconstrain5FieldBackupbuspmsconstrainrtcfastspltaddrShift = 0
	RegisterBackupbuspmsconstrain5FieldBackupbuspmsconstrainrtcfastspltaddrMask  = 0x7ff
)

// GetBackupbuspmsconstrainrtcfastspltaddr BackUp access rtcfast_spltaddr permission.
func (r *RegisterBackupbuspmsconstrain5Type) GetBackupbuspmsconstrainrtcfastspltaddr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain5FieldBackupbuspmsconstrainrtcfastspltaddrMask) >> RegisterBackupbuspmsconstrain5FieldBackupbuspmsconstrainrtcfastspltaddrShift)
}

// SetBackupbuspmsconstrainrtcfastspltaddr BackUp access rtcfast_spltaddr permission.
func (r *RegisterBackupbuspmsconstrain5Type) SetBackupbuspmsconstrainrtcfastspltaddr(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain5FieldBackupbuspmsconstrainrtcfastspltaddrMask)|(uint32(value)<<RegisterBackupbuspmsconstrain5FieldBackupbuspmsconstrainrtcfastspltaddrShift))
}

// RegisterBackupbuspmsconstrain6Type BackUp access peripherals permission configuration register 6.
type RegisterBackupbuspmsconstrain6Type uint32

func (r *RegisterBackupbuspmsconstrain6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBackupbuspmsconstrain6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBackupbuspmsconstrain6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBackupbuspmsconstrain6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBackupbuspmsconstrain6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBackupbuspmsconstrain6FieldBackupbuspmsconstrainrtcfastlShift = 0
	RegisterBackupbuspmsconstrain6FieldBackupbuspmsconstrainrtcfastlMask  = 0x7
)

// GetBackupbuspmsconstrainrtcfastl BackUp access rtcfast_l permission.
func (r *RegisterBackupbuspmsconstrain6Type) GetBackupbuspmsconstrainrtcfastl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain6FieldBackupbuspmsconstrainrtcfastlMask) >> RegisterBackupbuspmsconstrain6FieldBackupbuspmsconstrainrtcfastlShift)
}

// SetBackupbuspmsconstrainrtcfastl BackUp access rtcfast_l permission.
func (r *RegisterBackupbuspmsconstrain6Type) SetBackupbuspmsconstrainrtcfastl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain6FieldBackupbuspmsconstrainrtcfastlMask)|(uint32(value)<<RegisterBackupbuspmsconstrain6FieldBackupbuspmsconstrainrtcfastlShift))
}

const (
	RegisterBackupbuspmsconstrain6FieldBackupbuspmsconstrainrtcfasthShift = 3
	RegisterBackupbuspmsconstrain6FieldBackupbuspmsconstrainrtcfasthMask  = 0x38
)

// GetBackupbuspmsconstrainrtcfasth BackUp access rtcfast_h permission.
func (r *RegisterBackupbuspmsconstrain6Type) GetBackupbuspmsconstrainrtcfasth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain6FieldBackupbuspmsconstrainrtcfasthMask) >> RegisterBackupbuspmsconstrain6FieldBackupbuspmsconstrainrtcfasthShift)
}

// SetBackupbuspmsconstrainrtcfasth BackUp access rtcfast_h permission.
func (r *RegisterBackupbuspmsconstrain6Type) SetBackupbuspmsconstrainrtcfasth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain6FieldBackupbuspmsconstrainrtcfasthMask)|(uint32(value)<<RegisterBackupbuspmsconstrain6FieldBackupbuspmsconstrainrtcfasthShift))
}

// RegisterBackupbuspmsmonitor0Type BackUp permission report register 0.
type RegisterBackupbuspmsmonitor0Type uint32

func (r *RegisterBackupbuspmsmonitor0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBackupbuspmsmonitor0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBackupbuspmsmonitor0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBackupbuspmsmonitor0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBackupbuspmsmonitor0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBackupbuspmsmonitor0FieldBackupbuspmsmonitorlockShift = 0
	RegisterBackupbuspmsmonitor0FieldBackupbuspmsmonitorlockMask  = 0x1
)

// GetBackupbuspmsmonitorlock Set 1 to lock BackUp permission report registers.
func (r *RegisterBackupbuspmsmonitor0Type) GetBackupbuspmsmonitorlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsmonitor0FieldBackupbuspmsmonitorlockMask) != 0
}

// SetBackupbuspmsmonitorlock Set 1 to lock BackUp permission report registers.
func (r *RegisterBackupbuspmsmonitor0Type) SetBackupbuspmsmonitorlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBackupbuspmsmonitor0FieldBackupbuspmsmonitorlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsmonitor0FieldBackupbuspmsmonitorlockMask)
	}
}

// RegisterBackupbuspmsmonitor1Type BackUp permission report register 1.
type RegisterBackupbuspmsmonitor1Type uint32

func (r *RegisterBackupbuspmsmonitor1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBackupbuspmsmonitor1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBackupbuspmsmonitor1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBackupbuspmsmonitor1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBackupbuspmsmonitor1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBackupbuspmsmonitor1FieldBackupbuspmsmonitorviolateclrShift = 0
	RegisterBackupbuspmsmonitor1FieldBackupbuspmsmonitorviolateclrMask  = 0x1
)

// GetBackupbuspmsmonitorviolateclr Set 1 to clear interrupt that BackUp initiate illegal access.
func (r *RegisterBackupbuspmsmonitor1Type) GetBackupbuspmsmonitorviolateclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsmonitor1FieldBackupbuspmsmonitorviolateclrMask) != 0
}

// SetBackupbuspmsmonitorviolateclr Set 1 to clear interrupt that BackUp initiate illegal access.
func (r *RegisterBackupbuspmsmonitor1Type) SetBackupbuspmsmonitorviolateclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBackupbuspmsmonitor1FieldBackupbuspmsmonitorviolateclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsmonitor1FieldBackupbuspmsmonitorviolateclrMask)
	}
}

const (
	RegisterBackupbuspmsmonitor1FieldBackupbuspmsmonitorviolateenShift = 1
	RegisterBackupbuspmsmonitor1FieldBackupbuspmsmonitorviolateenMask  = 0x2
)

// GetBackupbuspmsmonitorviolateen Set 1 to enable interrupt that BackUp initiate illegal access.
func (r *RegisterBackupbuspmsmonitor1Type) GetBackupbuspmsmonitorviolateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsmonitor1FieldBackupbuspmsmonitorviolateenMask) != 0
}

// SetBackupbuspmsmonitorviolateen Set 1 to enable interrupt that BackUp initiate illegal access.
func (r *RegisterBackupbuspmsmonitor1Type) SetBackupbuspmsmonitorviolateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBackupbuspmsmonitor1FieldBackupbuspmsmonitorviolateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsmonitor1FieldBackupbuspmsmonitorviolateenMask)
	}
}

// RegisterBackupbuspmsmonitor2Type BackUp permission report register 2.
type RegisterBackupbuspmsmonitor2Type uint32

func (r *RegisterBackupbuspmsmonitor2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBackupbuspmsmonitor2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBackupbuspmsmonitor2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBackupbuspmsmonitor2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBackupbuspmsmonitor2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBackupbuspmsmonitor2FieldBackupbuspmsmonitorviolateintrShift = 0
	RegisterBackupbuspmsmonitor2FieldBackupbuspmsmonitorviolateintrMask  = 0x1
)

// GetBackupbuspmsmonitorviolateintr Record BackUp illegal access interrupt state.
func (r *RegisterBackupbuspmsmonitor2Type) GetBackupbuspmsmonitorviolateintr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsmonitor2FieldBackupbuspmsmonitorviolateintrMask) != 0
}

const (
	RegisterBackupbuspmsmonitor2FieldBackupbuspmsmonitorviolatestatushtransShift = 1
	RegisterBackupbuspmsmonitor2FieldBackupbuspmsmonitorviolatestatushtransMask  = 0x6
)

// GetBackupbuspmsmonitorviolatestatushtrans Record htrans when BackUp initate illegal access.
func (r *RegisterBackupbuspmsmonitor2Type) GetBackupbuspmsmonitorviolatestatushtrans() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsmonitor2FieldBackupbuspmsmonitorviolatestatushtransMask) >> RegisterBackupbuspmsmonitor2FieldBackupbuspmsmonitorviolatestatushtransShift)
}

const (
	RegisterBackupbuspmsmonitor2FieldBackupbuspmsmonitorviolatestatushsizeShift = 3
	RegisterBackupbuspmsmonitor2FieldBackupbuspmsmonitorviolatestatushsizeMask  = 0x38
)

// GetBackupbuspmsmonitorviolatestatushsize Record access type when BackUp initate illegal access.
func (r *RegisterBackupbuspmsmonitor2Type) GetBackupbuspmsmonitorviolatestatushsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsmonitor2FieldBackupbuspmsmonitorviolatestatushsizeMask) >> RegisterBackupbuspmsmonitor2FieldBackupbuspmsmonitorviolatestatushsizeShift)
}

const (
	RegisterBackupbuspmsmonitor2FieldBackupbuspmsmonitorviolatestatushwriteShift = 6
	RegisterBackupbuspmsmonitor2FieldBackupbuspmsmonitorviolatestatushwriteMask  = 0x40
)

// GetBackupbuspmsmonitorviolatestatushwrite Record access direction when BackUp initiate illegal access.
func (r *RegisterBackupbuspmsmonitor2Type) GetBackupbuspmsmonitorviolatestatushwrite() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsmonitor2FieldBackupbuspmsmonitorviolatestatushwriteMask) != 0
}

// RegisterBackupbuspmsmonitor3Type BackUp permission report register 3.
type RegisterBackupbuspmsmonitor3Type uint32

func (r *RegisterBackupbuspmsmonitor3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBackupbuspmsmonitor3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBackupbuspmsmonitor3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBackupbuspmsmonitor3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBackupbuspmsmonitor3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBackupbuspmsmonitor3FieldBackupbuspmsmonitorviolatehaddrShift = 0
	RegisterBackupbuspmsmonitor3FieldBackupbuspmsmonitorviolatehaddrMask  = 0xffffffff
)

// GetBackupbuspmsmonitorviolatehaddr Record address information when BackUp initiate illegal access.
func (r *RegisterBackupbuspmsmonitor3Type) GetBackupbuspmsmonitorviolatehaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsmonitor3FieldBackupbuspmsmonitorviolatehaddrMask) >> RegisterBackupbuspmsmonitor3FieldBackupbuspmsmonitorviolatehaddrShift)
}

// RegisterEdmaboundarylockType EDMA boundary lock register.
type RegisterEdmaboundarylockType uint32

func (r *RegisterEdmaboundarylockType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEdmaboundarylockType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEdmaboundarylockType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEdmaboundarylockType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEdmaboundarylockType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEdmaboundarylockFieldEdmaboundarylockShift = 0
	RegisterEdmaboundarylockFieldEdmaboundarylockMask  = 0x1
)

// GetEdmaboundarylock Set 1 to lock EDMA boundary registers.
func (r *RegisterEdmaboundarylockType) GetEdmaboundarylock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEdmaboundarylockFieldEdmaboundarylockMask) != 0
}

// SetEdmaboundarylock Set 1 to lock EDMA boundary registers.
func (r *RegisterEdmaboundarylockType) SetEdmaboundarylock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEdmaboundarylockFieldEdmaboundarylockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEdmaboundarylockFieldEdmaboundarylockMask)
	}
}

// RegisterEdmaboundary0Type EDMA boundary 0 configuration
type RegisterEdmaboundary0Type uint32

func (r *RegisterEdmaboundary0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEdmaboundary0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEdmaboundary0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEdmaboundary0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEdmaboundary0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEdmaboundary0FieldEdmaboundary0Shift = 0
	RegisterEdmaboundary0FieldEdmaboundary0Mask  = 0x3fff
)

// GetEdmaboundary0 This field is used to configure the boundary 0 of external RAM. The unit is 4K. For example, set this field to 0x80, then the address boundary 0 would be 0x3C080000 (0x3C000000 + 0x80 * 4K).
func (r *RegisterEdmaboundary0Type) GetEdmaboundary0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEdmaboundary0FieldEdmaboundary0Mask) >> RegisterEdmaboundary0FieldEdmaboundary0Shift)
}

// SetEdmaboundary0 This field is used to configure the boundary 0 of external RAM. The unit is 4K. For example, set this field to 0x80, then the address boundary 0 would be 0x3C080000 (0x3C000000 + 0x80 * 4K).
func (r *RegisterEdmaboundary0Type) SetEdmaboundary0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEdmaboundary0FieldEdmaboundary0Mask)|(uint32(value)<<RegisterEdmaboundary0FieldEdmaboundary0Shift))
}

// RegisterEdmaboundary1Type EDMA boundary 1 configuration
type RegisterEdmaboundary1Type uint32

func (r *RegisterEdmaboundary1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEdmaboundary1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEdmaboundary1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEdmaboundary1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEdmaboundary1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEdmaboundary1FieldEdmaboundary1Shift = 0
	RegisterEdmaboundary1FieldEdmaboundary1Mask  = 0x3fff
)

// GetEdmaboundary1 This field is used to configure the boundary 1 of external RAM. The unit is 4K. For example, set this field to 0x80, then the address boundary 0 would be 0x3C080000 (0x3C000000 + 0x80 * 4K).
func (r *RegisterEdmaboundary1Type) GetEdmaboundary1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEdmaboundary1FieldEdmaboundary1Mask) >> RegisterEdmaboundary1FieldEdmaboundary1Shift)
}

// SetEdmaboundary1 This field is used to configure the boundary 1 of external RAM. The unit is 4K. For example, set this field to 0x80, then the address boundary 0 would be 0x3C080000 (0x3C000000 + 0x80 * 4K).
func (r *RegisterEdmaboundary1Type) SetEdmaboundary1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEdmaboundary1FieldEdmaboundary1Mask)|(uint32(value)<<RegisterEdmaboundary1FieldEdmaboundary1Shift))
}

// RegisterEdmaboundary2Type EDMA boundary 2 configuration
type RegisterEdmaboundary2Type uint32

func (r *RegisterEdmaboundary2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEdmaboundary2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEdmaboundary2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEdmaboundary2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEdmaboundary2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEdmaboundary2FieldEdmaboundary2Shift = 0
	RegisterEdmaboundary2FieldEdmaboundary2Mask  = 0x3fff
)

// GetEdmaboundary2 This field is used to configure the boundary 2 of external RAM. The unit is 4K. For example, set this field to 0x80, then the address boundary 0 would be 0x3C080000 (0x3C000000 + 0x80 * 4K).
func (r *RegisterEdmaboundary2Type) GetEdmaboundary2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterEdmaboundary2FieldEdmaboundary2Mask) >> RegisterEdmaboundary2FieldEdmaboundary2Shift)
}

// SetEdmaboundary2 This field is used to configure the boundary 2 of external RAM. The unit is 4K. For example, set this field to 0x80, then the address boundary 0 would be 0x3C080000 (0x3C000000 + 0x80 * 4K).
func (r *RegisterEdmaboundary2Type) SetEdmaboundary2(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEdmaboundary2FieldEdmaboundary2Mask)|(uint32(value)<<RegisterEdmaboundary2FieldEdmaboundary2Shift))
}

// RegisterEdmapmsspi2lockType EDMA-SPI2 permission lock register.
type RegisterEdmapmsspi2lockType uint32

func (r *RegisterEdmapmsspi2lockType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEdmapmsspi2lockType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEdmapmsspi2lockType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEdmapmsspi2lockType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEdmapmsspi2lockType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEdmapmsspi2lockFieldEdmapmsspi2lockShift = 0
	RegisterEdmapmsspi2lockFieldEdmapmsspi2lockMask  = 0x1
)

// GetEdmapmsspi2lock Set 1 to lock EDMA-SPI2 permission control registers.
func (r *RegisterEdmapmsspi2lockType) GetEdmapmsspi2lock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEdmapmsspi2lockFieldEdmapmsspi2lockMask) != 0
}

// SetEdmapmsspi2lock Set 1 to lock EDMA-SPI2 permission control registers.
func (r *RegisterEdmapmsspi2lockType) SetEdmapmsspi2lock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEdmapmsspi2lockFieldEdmapmsspi2lockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEdmapmsspi2lockFieldEdmapmsspi2lockMask)
	}
}

// RegisterEdmapmsspi2Type EDMA-SPI2 permission control register.
type RegisterEdmapmsspi2Type uint32

func (r *RegisterEdmapmsspi2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEdmapmsspi2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEdmapmsspi2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEdmapmsspi2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEdmapmsspi2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEdmapmsspi2FieldAttr1Shift = 0
	RegisterEdmapmsspi2FieldAttr1Mask  = 0x3
)

// GetAttr1 This field is used to configure the permission of SPI2 accessing address, which is larger than boundary 0 and less than boundary 1, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsspi2Type) GetAttr1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEdmapmsspi2FieldAttr1Mask) >> RegisterEdmapmsspi2FieldAttr1Shift)
}

// SetAttr1 This field is used to configure the permission of SPI2 accessing address, which is larger than boundary 0 and less than boundary 1, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsspi2Type) SetAttr1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEdmapmsspi2FieldAttr1Mask)|(uint32(value)<<RegisterEdmapmsspi2FieldAttr1Shift))
}

const (
	RegisterEdmapmsspi2FieldAttr2Shift = 2
	RegisterEdmapmsspi2FieldAttr2Mask  = 0xc
)

// GetAttr2 This field is used to configure the permission of SPI2 accessing address, which is larger than boundary 1 and less than boundary 2, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsspi2Type) GetAttr2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEdmapmsspi2FieldAttr2Mask) >> RegisterEdmapmsspi2FieldAttr2Shift)
}

// SetAttr2 This field is used to configure the permission of SPI2 accessing address, which is larger than boundary 1 and less than boundary 2, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsspi2Type) SetAttr2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEdmapmsspi2FieldAttr2Mask)|(uint32(value)<<RegisterEdmapmsspi2FieldAttr2Shift))
}

// RegisterEdmapmsspi3lockType EDMA-SPI3 permission lock register.
type RegisterEdmapmsspi3lockType uint32

func (r *RegisterEdmapmsspi3lockType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEdmapmsspi3lockType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEdmapmsspi3lockType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEdmapmsspi3lockType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEdmapmsspi3lockType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEdmapmsspi3lockFieldEdmapmsspi3lockShift = 0
	RegisterEdmapmsspi3lockFieldEdmapmsspi3lockMask  = 0x1
)

// GetEdmapmsspi3lock Set 1 to lock EDMA-SPI3 permission control registers.
func (r *RegisterEdmapmsspi3lockType) GetEdmapmsspi3lock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEdmapmsspi3lockFieldEdmapmsspi3lockMask) != 0
}

// SetEdmapmsspi3lock Set 1 to lock EDMA-SPI3 permission control registers.
func (r *RegisterEdmapmsspi3lockType) SetEdmapmsspi3lock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEdmapmsspi3lockFieldEdmapmsspi3lockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEdmapmsspi3lockFieldEdmapmsspi3lockMask)
	}
}

// RegisterEdmapmsspi3Type EDMA-SPI3 permission control register.
type RegisterEdmapmsspi3Type uint32

func (r *RegisterEdmapmsspi3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEdmapmsspi3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEdmapmsspi3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEdmapmsspi3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEdmapmsspi3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEdmapmsspi3FieldAttr1Shift = 0
	RegisterEdmapmsspi3FieldAttr1Mask  = 0x3
)

// GetAttr1 This field is used to configure the permission of SPI3 accessing address, which is larger than boundary 0 and less than boundary 1, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsspi3Type) GetAttr1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEdmapmsspi3FieldAttr1Mask) >> RegisterEdmapmsspi3FieldAttr1Shift)
}

// SetAttr1 This field is used to configure the permission of SPI3 accessing address, which is larger than boundary 0 and less than boundary 1, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsspi3Type) SetAttr1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEdmapmsspi3FieldAttr1Mask)|(uint32(value)<<RegisterEdmapmsspi3FieldAttr1Shift))
}

const (
	RegisterEdmapmsspi3FieldAttr2Shift = 2
	RegisterEdmapmsspi3FieldAttr2Mask  = 0xc
)

// GetAttr2 This field is used to configure the permission of SPI3 accessing address, which is larger than boundary 1 and less than boundary 2, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsspi3Type) GetAttr2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEdmapmsspi3FieldAttr2Mask) >> RegisterEdmapmsspi3FieldAttr2Shift)
}

// SetAttr2 This field is used to configure the permission of SPI3 accessing address, which is larger than boundary 1 and less than boundary 2, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsspi3Type) SetAttr2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEdmapmsspi3FieldAttr2Mask)|(uint32(value)<<RegisterEdmapmsspi3FieldAttr2Shift))
}

// RegisterEdmapmsuhci0lockType EDMA-UHCI0 permission lock register.
type RegisterEdmapmsuhci0lockType uint32

func (r *RegisterEdmapmsuhci0lockType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEdmapmsuhci0lockType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEdmapmsuhci0lockType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEdmapmsuhci0lockType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEdmapmsuhci0lockType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEdmapmsuhci0lockFieldEdmapmsuhci0lockShift = 0
	RegisterEdmapmsuhci0lockFieldEdmapmsuhci0lockMask  = 0x1
)

// GetEdmapmsuhci0lock Set 1 to lock EDMA-UHCI0 permission control registers.
func (r *RegisterEdmapmsuhci0lockType) GetEdmapmsuhci0lock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEdmapmsuhci0lockFieldEdmapmsuhci0lockMask) != 0
}

// SetEdmapmsuhci0lock Set 1 to lock EDMA-UHCI0 permission control registers.
func (r *RegisterEdmapmsuhci0lockType) SetEdmapmsuhci0lock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEdmapmsuhci0lockFieldEdmapmsuhci0lockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEdmapmsuhci0lockFieldEdmapmsuhci0lockMask)
	}
}

// RegisterEdmapmsuhci0Type EDMA-UHCI0 permission control register.
type RegisterEdmapmsuhci0Type uint32

func (r *RegisterEdmapmsuhci0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEdmapmsuhci0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEdmapmsuhci0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEdmapmsuhci0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEdmapmsuhci0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEdmapmsuhci0FieldAttr1Shift = 0
	RegisterEdmapmsuhci0FieldAttr1Mask  = 0x3
)

// GetAttr1 This field is used to configure the permission of UHCI0 accessing address, which is larger than boundary 0 and less than boundary 1, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsuhci0Type) GetAttr1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEdmapmsuhci0FieldAttr1Mask) >> RegisterEdmapmsuhci0FieldAttr1Shift)
}

// SetAttr1 This field is used to configure the permission of UHCI0 accessing address, which is larger than boundary 0 and less than boundary 1, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsuhci0Type) SetAttr1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEdmapmsuhci0FieldAttr1Mask)|(uint32(value)<<RegisterEdmapmsuhci0FieldAttr1Shift))
}

const (
	RegisterEdmapmsuhci0FieldAttr2Shift = 2
	RegisterEdmapmsuhci0FieldAttr2Mask  = 0xc
)

// GetAttr2 This field is used to configure the permission of UHCI0 accessing address, which is larger than boundary 1 and less than boundary 2, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsuhci0Type) GetAttr2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEdmapmsuhci0FieldAttr2Mask) >> RegisterEdmapmsuhci0FieldAttr2Shift)
}

// SetAttr2 This field is used to configure the permission of UHCI0 accessing address, which is larger than boundary 1 and less than boundary 2, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsuhci0Type) SetAttr2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEdmapmsuhci0FieldAttr2Mask)|(uint32(value)<<RegisterEdmapmsuhci0FieldAttr2Shift))
}

// RegisterEdmapmsi2s0lockType EDMA-I2S0 permission lock register.
type RegisterEdmapmsi2s0lockType uint32

func (r *RegisterEdmapmsi2s0lockType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEdmapmsi2s0lockType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEdmapmsi2s0lockType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEdmapmsi2s0lockType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEdmapmsi2s0lockType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEdmapmsi2s0lockFieldEdmapmsi2s0lockShift = 0
	RegisterEdmapmsi2s0lockFieldEdmapmsi2s0lockMask  = 0x1
)

// GetEdmapmsi2s0lock Set 1 to lock EDMA-I2S0 permission control registers.
func (r *RegisterEdmapmsi2s0lockType) GetEdmapmsi2s0lock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEdmapmsi2s0lockFieldEdmapmsi2s0lockMask) != 0
}

// SetEdmapmsi2s0lock Set 1 to lock EDMA-I2S0 permission control registers.
func (r *RegisterEdmapmsi2s0lockType) SetEdmapmsi2s0lock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEdmapmsi2s0lockFieldEdmapmsi2s0lockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEdmapmsi2s0lockFieldEdmapmsi2s0lockMask)
	}
}

// RegisterEdmapmsi2s0Type EDMA-I2S0 permission control register.
type RegisterEdmapmsi2s0Type uint32

func (r *RegisterEdmapmsi2s0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEdmapmsi2s0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEdmapmsi2s0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEdmapmsi2s0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEdmapmsi2s0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEdmapmsi2s0FieldAttr1Shift = 0
	RegisterEdmapmsi2s0FieldAttr1Mask  = 0x3
)

// GetAttr1 This field is used to configure the permission of I2S0 accessing address, which is larger than boundary 0 and less than boundary 1, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsi2s0Type) GetAttr1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEdmapmsi2s0FieldAttr1Mask) >> RegisterEdmapmsi2s0FieldAttr1Shift)
}

// SetAttr1 This field is used to configure the permission of I2S0 accessing address, which is larger than boundary 0 and less than boundary 1, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsi2s0Type) SetAttr1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEdmapmsi2s0FieldAttr1Mask)|(uint32(value)<<RegisterEdmapmsi2s0FieldAttr1Shift))
}

const (
	RegisterEdmapmsi2s0FieldAttr2Shift = 2
	RegisterEdmapmsi2s0FieldAttr2Mask  = 0xc
)

// GetAttr2 This field is used to configure the permission of I2S0 accessing address, which is larger than boundary 1 and less than boundary 2, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsi2s0Type) GetAttr2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEdmapmsi2s0FieldAttr2Mask) >> RegisterEdmapmsi2s0FieldAttr2Shift)
}

// SetAttr2 This field is used to configure the permission of I2S0 accessing address, which is larger than boundary 1 and less than boundary 2, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsi2s0Type) SetAttr2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEdmapmsi2s0FieldAttr2Mask)|(uint32(value)<<RegisterEdmapmsi2s0FieldAttr2Shift))
}

// RegisterEdmapmsi2s1lockType EDMA-I2S1 permission lock register.
type RegisterEdmapmsi2s1lockType uint32

func (r *RegisterEdmapmsi2s1lockType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEdmapmsi2s1lockType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEdmapmsi2s1lockType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEdmapmsi2s1lockType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEdmapmsi2s1lockType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEdmapmsi2s1lockFieldEdmapmsi2s1lockShift = 0
	RegisterEdmapmsi2s1lockFieldEdmapmsi2s1lockMask  = 0x1
)

// GetEdmapmsi2s1lock Set 1 to lock EDMA-I2S1 permission control registers.
func (r *RegisterEdmapmsi2s1lockType) GetEdmapmsi2s1lock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEdmapmsi2s1lockFieldEdmapmsi2s1lockMask) != 0
}

// SetEdmapmsi2s1lock Set 1 to lock EDMA-I2S1 permission control registers.
func (r *RegisterEdmapmsi2s1lockType) SetEdmapmsi2s1lock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEdmapmsi2s1lockFieldEdmapmsi2s1lockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEdmapmsi2s1lockFieldEdmapmsi2s1lockMask)
	}
}

// RegisterEdmapmsi2s1Type EDMA-I2S1 permission control register.
type RegisterEdmapmsi2s1Type uint32

func (r *RegisterEdmapmsi2s1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEdmapmsi2s1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEdmapmsi2s1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEdmapmsi2s1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEdmapmsi2s1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEdmapmsi2s1FieldAttr1Shift = 0
	RegisterEdmapmsi2s1FieldAttr1Mask  = 0x3
)

// GetAttr1 This field is used to configure the permission of I2S1 accessing address, which is larger than boundary 0 and less than boundary 1, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsi2s1Type) GetAttr1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEdmapmsi2s1FieldAttr1Mask) >> RegisterEdmapmsi2s1FieldAttr1Shift)
}

// SetAttr1 This field is used to configure the permission of I2S1 accessing address, which is larger than boundary 0 and less than boundary 1, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsi2s1Type) SetAttr1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEdmapmsi2s1FieldAttr1Mask)|(uint32(value)<<RegisterEdmapmsi2s1FieldAttr1Shift))
}

const (
	RegisterEdmapmsi2s1FieldAttr2Shift = 2
	RegisterEdmapmsi2s1FieldAttr2Mask  = 0xc
)

// GetAttr2 This field is used to configure the permission of I2S1 accessing address, which is larger than boundary 1 and less than boundary 2, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsi2s1Type) GetAttr2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEdmapmsi2s1FieldAttr2Mask) >> RegisterEdmapmsi2s1FieldAttr2Shift)
}

// SetAttr2 This field is used to configure the permission of I2S1 accessing address, which is larger than boundary 1 and less than boundary 2, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsi2s1Type) SetAttr2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEdmapmsi2s1FieldAttr2Mask)|(uint32(value)<<RegisterEdmapmsi2s1FieldAttr2Shift))
}

// RegisterEdmapmslcdcamlockType EDMA-LCD/CAM permission lock register.
type RegisterEdmapmslcdcamlockType uint32

func (r *RegisterEdmapmslcdcamlockType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEdmapmslcdcamlockType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEdmapmslcdcamlockType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEdmapmslcdcamlockType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEdmapmslcdcamlockType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEdmapmslcdcamlockFieldEdmapmslcdcamlockShift = 0
	RegisterEdmapmslcdcamlockFieldEdmapmslcdcamlockMask  = 0x1
)

// GetEdmapmslcdcamlock Set 1 to lock EDMA-LCD/CAM permission control registers.
func (r *RegisterEdmapmslcdcamlockType) GetEdmapmslcdcamlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEdmapmslcdcamlockFieldEdmapmslcdcamlockMask) != 0
}

// SetEdmapmslcdcamlock Set 1 to lock EDMA-LCD/CAM permission control registers.
func (r *RegisterEdmapmslcdcamlockType) SetEdmapmslcdcamlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEdmapmslcdcamlockFieldEdmapmslcdcamlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEdmapmslcdcamlockFieldEdmapmslcdcamlockMask)
	}
}

// RegisterEdmapmslcdcamType EDMA-LCD/CAM permission control register.
type RegisterEdmapmslcdcamType uint32

func (r *RegisterEdmapmslcdcamType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEdmapmslcdcamType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEdmapmslcdcamType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEdmapmslcdcamType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEdmapmslcdcamType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEdmapmslcdcamFieldAttr1Shift = 0
	RegisterEdmapmslcdcamFieldAttr1Mask  = 0x3
)

// GetAttr1 This field is used to configure the permission of LCD/CAM accessing address, which is larger than boundary 0 and less than boundary 1, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmslcdcamType) GetAttr1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEdmapmslcdcamFieldAttr1Mask) >> RegisterEdmapmslcdcamFieldAttr1Shift)
}

// SetAttr1 This field is used to configure the permission of LCD/CAM accessing address, which is larger than boundary 0 and less than boundary 1, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmslcdcamType) SetAttr1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEdmapmslcdcamFieldAttr1Mask)|(uint32(value)<<RegisterEdmapmslcdcamFieldAttr1Shift))
}

const (
	RegisterEdmapmslcdcamFieldAttr2Shift = 2
	RegisterEdmapmslcdcamFieldAttr2Mask  = 0xc
)

// GetAttr2 This field is used to configure the permission of LCD/CAM accessing address, which is larger than boundary 1 and less than boundary 2, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmslcdcamType) GetAttr2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEdmapmslcdcamFieldAttr2Mask) >> RegisterEdmapmslcdcamFieldAttr2Shift)
}

// SetAttr2 This field is used to configure the permission of LCD/CAM accessing address, which is larger than boundary 1 and less than boundary 2, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmslcdcamType) SetAttr2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEdmapmslcdcamFieldAttr2Mask)|(uint32(value)<<RegisterEdmapmslcdcamFieldAttr2Shift))
}

// RegisterEdmapmsaeslockType EDMA-AES permission lock register.
type RegisterEdmapmsaeslockType uint32

func (r *RegisterEdmapmsaeslockType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEdmapmsaeslockType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEdmapmsaeslockType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEdmapmsaeslockType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEdmapmsaeslockType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEdmapmsaeslockFieldEdmapmsaeslockShift = 0
	RegisterEdmapmsaeslockFieldEdmapmsaeslockMask  = 0x1
)

// GetEdmapmsaeslock Set 1 to lock EDMA-AES permission control registers.
func (r *RegisterEdmapmsaeslockType) GetEdmapmsaeslock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEdmapmsaeslockFieldEdmapmsaeslockMask) != 0
}

// SetEdmapmsaeslock Set 1 to lock EDMA-AES permission control registers.
func (r *RegisterEdmapmsaeslockType) SetEdmapmsaeslock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEdmapmsaeslockFieldEdmapmsaeslockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEdmapmsaeslockFieldEdmapmsaeslockMask)
	}
}

// RegisterEdmapmsaesType EDMA-AES permission control register.
type RegisterEdmapmsaesType uint32

func (r *RegisterEdmapmsaesType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEdmapmsaesType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEdmapmsaesType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEdmapmsaesType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEdmapmsaesType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEdmapmsaesFieldAttr1Shift = 0
	RegisterEdmapmsaesFieldAttr1Mask  = 0x3
)

// GetAttr1 This field is used to configure the permission of AES accessing address, which is larger than boundary 0 and less than boundary 1, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsaesType) GetAttr1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEdmapmsaesFieldAttr1Mask) >> RegisterEdmapmsaesFieldAttr1Shift)
}

// SetAttr1 This field is used to configure the permission of AES accessing address, which is larger than boundary 0 and less than boundary 1, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsaesType) SetAttr1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEdmapmsaesFieldAttr1Mask)|(uint32(value)<<RegisterEdmapmsaesFieldAttr1Shift))
}

const (
	RegisterEdmapmsaesFieldAttr2Shift = 2
	RegisterEdmapmsaesFieldAttr2Mask  = 0xc
)

// GetAttr2 This field is used to configure the permission of AES accessing address, which is larger than boundary 1 and less than boundary 2, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsaesType) GetAttr2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEdmapmsaesFieldAttr2Mask) >> RegisterEdmapmsaesFieldAttr2Shift)
}

// SetAttr2 This field is used to configure the permission of AES accessing address, which is larger than boundary 1 and less than boundary 2, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsaesType) SetAttr2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEdmapmsaesFieldAttr2Mask)|(uint32(value)<<RegisterEdmapmsaesFieldAttr2Shift))
}

// RegisterEdmapmsshalockType EDMA-SHA permission lock register.
type RegisterEdmapmsshalockType uint32

func (r *RegisterEdmapmsshalockType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEdmapmsshalockType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEdmapmsshalockType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEdmapmsshalockType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEdmapmsshalockType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEdmapmsshalockFieldEdmapmsshalockShift = 0
	RegisterEdmapmsshalockFieldEdmapmsshalockMask  = 0x1
)

// GetEdmapmsshalock Set 1 to lock EDMA-SHA permission control registers.
func (r *RegisterEdmapmsshalockType) GetEdmapmsshalock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEdmapmsshalockFieldEdmapmsshalockMask) != 0
}

// SetEdmapmsshalock Set 1 to lock EDMA-SHA permission control registers.
func (r *RegisterEdmapmsshalockType) SetEdmapmsshalock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEdmapmsshalockFieldEdmapmsshalockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEdmapmsshalockFieldEdmapmsshalockMask)
	}
}

// RegisterEdmapmsshaType EDMA-SHA permission control register.
type RegisterEdmapmsshaType uint32

func (r *RegisterEdmapmsshaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEdmapmsshaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEdmapmsshaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEdmapmsshaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEdmapmsshaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEdmapmsshaFieldAttr1Shift = 0
	RegisterEdmapmsshaFieldAttr1Mask  = 0x3
)

// GetAttr1 This field is used to configure the permission of SHA accessing address, which is larger than boundary 0 and less than boundary 1, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsshaType) GetAttr1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEdmapmsshaFieldAttr1Mask) >> RegisterEdmapmsshaFieldAttr1Shift)
}

// SetAttr1 This field is used to configure the permission of SHA accessing address, which is larger than boundary 0 and less than boundary 1, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsshaType) SetAttr1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEdmapmsshaFieldAttr1Mask)|(uint32(value)<<RegisterEdmapmsshaFieldAttr1Shift))
}

const (
	RegisterEdmapmsshaFieldAttr2Shift = 2
	RegisterEdmapmsshaFieldAttr2Mask  = 0xc
)

// GetAttr2 This field is used to configure the permission of SHA accessing address, which is larger than boundary 1 and less than boundary 2, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsshaType) GetAttr2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEdmapmsshaFieldAttr2Mask) >> RegisterEdmapmsshaFieldAttr2Shift)
}

// SetAttr2 This field is used to configure the permission of SHA accessing address, which is larger than boundary 1 and less than boundary 2, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsshaType) SetAttr2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEdmapmsshaFieldAttr2Mask)|(uint32(value)<<RegisterEdmapmsshaFieldAttr2Shift))
}

// RegisterEdmapmsadcdaclockType EDMA-ADC/DAC permission lock register.
type RegisterEdmapmsadcdaclockType uint32

func (r *RegisterEdmapmsadcdaclockType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEdmapmsadcdaclockType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEdmapmsadcdaclockType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEdmapmsadcdaclockType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEdmapmsadcdaclockType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEdmapmsadcdaclockFieldEdmapmsadcdaclockShift = 0
	RegisterEdmapmsadcdaclockFieldEdmapmsadcdaclockMask  = 0x1
)

// GetEdmapmsadcdaclock Set 1 to lock EDMA-ADC/DAC permission control registers.
func (r *RegisterEdmapmsadcdaclockType) GetEdmapmsadcdaclock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEdmapmsadcdaclockFieldEdmapmsadcdaclockMask) != 0
}

// SetEdmapmsadcdaclock Set 1 to lock EDMA-ADC/DAC permission control registers.
func (r *RegisterEdmapmsadcdaclockType) SetEdmapmsadcdaclock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEdmapmsadcdaclockFieldEdmapmsadcdaclockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEdmapmsadcdaclockFieldEdmapmsadcdaclockMask)
	}
}

// RegisterEdmapmsadcdacType EDMA-ADC/DAC permission control register.
type RegisterEdmapmsadcdacType uint32

func (r *RegisterEdmapmsadcdacType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEdmapmsadcdacType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEdmapmsadcdacType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEdmapmsadcdacType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEdmapmsadcdacType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEdmapmsadcdacFieldAttr1Shift = 0
	RegisterEdmapmsadcdacFieldAttr1Mask  = 0x3
)

// GetAttr1 This field is used to configure the permission of ADC/DAC accessing address, which is larger than boundary 0 and less than boundary 1, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsadcdacType) GetAttr1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEdmapmsadcdacFieldAttr1Mask) >> RegisterEdmapmsadcdacFieldAttr1Shift)
}

// SetAttr1 This field is used to configure the permission of ADC/DAC accessing address, which is larger than boundary 0 and less than boundary 1, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsadcdacType) SetAttr1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEdmapmsadcdacFieldAttr1Mask)|(uint32(value)<<RegisterEdmapmsadcdacFieldAttr1Shift))
}

const (
	RegisterEdmapmsadcdacFieldAttr2Shift = 2
	RegisterEdmapmsadcdacFieldAttr2Mask  = 0xc
)

// GetAttr2 This field is used to configure the permission of ADC/DAC accessing address, which is larger than boundary 1 and less than boundary 2, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsadcdacType) GetAttr2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEdmapmsadcdacFieldAttr2Mask) >> RegisterEdmapmsadcdacFieldAttr2Shift)
}

// SetAttr2 This field is used to configure the permission of ADC/DAC accessing address, which is larger than boundary 1 and less than boundary 2, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsadcdacType) SetAttr2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEdmapmsadcdacFieldAttr2Mask)|(uint32(value)<<RegisterEdmapmsadcdacFieldAttr2Shift))
}

// RegisterEdmapmsrmtlockType EDMA-RMT permission lock register.
type RegisterEdmapmsrmtlockType uint32

func (r *RegisterEdmapmsrmtlockType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEdmapmsrmtlockType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEdmapmsrmtlockType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEdmapmsrmtlockType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEdmapmsrmtlockType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEdmapmsrmtlockFieldEdmapmsrmtlockShift = 0
	RegisterEdmapmsrmtlockFieldEdmapmsrmtlockMask  = 0x1
)

// GetEdmapmsrmtlock Set 1 to lock EDMA-RMT permission control registers.
func (r *RegisterEdmapmsrmtlockType) GetEdmapmsrmtlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEdmapmsrmtlockFieldEdmapmsrmtlockMask) != 0
}

// SetEdmapmsrmtlock Set 1 to lock EDMA-RMT permission control registers.
func (r *RegisterEdmapmsrmtlockType) SetEdmapmsrmtlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEdmapmsrmtlockFieldEdmapmsrmtlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEdmapmsrmtlockFieldEdmapmsrmtlockMask)
	}
}

// RegisterEdmapmsrmtType EDMA-RMT permission control register.
type RegisterEdmapmsrmtType uint32

func (r *RegisterEdmapmsrmtType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEdmapmsrmtType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEdmapmsrmtType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEdmapmsrmtType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEdmapmsrmtType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEdmapmsrmtFieldAttr1Shift = 0
	RegisterEdmapmsrmtFieldAttr1Mask  = 0x3
)

// GetAttr1 This field is used to configure the permission of RMT accessing address, which is larger than boundary 0 and less than boundary 1, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsrmtType) GetAttr1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEdmapmsrmtFieldAttr1Mask) >> RegisterEdmapmsrmtFieldAttr1Shift)
}

// SetAttr1 This field is used to configure the permission of RMT accessing address, which is larger than boundary 0 and less than boundary 1, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsrmtType) SetAttr1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEdmapmsrmtFieldAttr1Mask)|(uint32(value)<<RegisterEdmapmsrmtFieldAttr1Shift))
}

const (
	RegisterEdmapmsrmtFieldAttr2Shift = 2
	RegisterEdmapmsrmtFieldAttr2Mask  = 0xc
)

// GetAttr2 This field is used to configure the permission of RMT accessing address, which is larger than boundary 1 and less than boundary 2, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsrmtType) GetAttr2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEdmapmsrmtFieldAttr2Mask) >> RegisterEdmapmsrmtFieldAttr2Shift)
}

// SetAttr2 This field is used to configure the permission of RMT accessing address, which is larger than boundary 1 and less than boundary 2, through EDMA. Bit 0: set this bit to enable read permission. Bit 1: set this bit to enable write permission.
func (r *RegisterEdmapmsrmtType) SetAttr2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEdmapmsrmtFieldAttr2Mask)|(uint32(value)<<RegisterEdmapmsrmtFieldAttr2Shift))
}

// RegisterClockgateType Sensitive module clock gate configuration register.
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

// GetRegclken Set 1 to enable clock gate function.
func (r *RegisterClockgateType) GetRegclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClockgateFieldRegclkenMask) != 0
}

// SetRegclken Set 1 to enable clock gate function.
func (r *RegisterClockgateType) SetRegclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClockgateFieldRegclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClockgateFieldRegclkenMask)
	}
}

// RegisterRtcpmsType RTC coprocessor permission register.
type RegisterRtcpmsType uint32

func (r *RegisterRtcpmsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRtcpmsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRtcpmsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRtcpmsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRtcpmsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRtcpmsFieldDisrtccpuShift = 0
	RegisterRtcpmsFieldDisrtccpuMask  = 0x1
)

// GetDisrtccpu Set 1 to disable rtc coprocessor.
func (r *RegisterRtcpmsType) GetDisrtccpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRtcpmsFieldDisrtccpuMask) != 0
}

// SetDisrtccpu Set 1 to disable rtc coprocessor.
func (r *RegisterRtcpmsType) SetDisrtccpu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRtcpmsFieldDisrtccpuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRtcpmsFieldDisrtccpuMask)
	}
}

// RegisterDateType Sensitive version register.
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

// GetDate Sensitive Date register.
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate Sensitive Date register.
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
