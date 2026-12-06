//go:build riscv && rv32 && rv32imc && esp32c3

package sensitive

import (
	"unsafe"
	"volatile"
)

var (
	Sensitive = (*_sensitive)(unsafe.Pointer(uintptr(0x600c1000)))
)

type _sensitive struct {
	Romtablelock                          RegisterRomtablelockType
	Romtable                              RegisterRomtableType
	Privilegemodesellock                  RegisterPrivilegemodesellockType
	Privilegemodesel                      RegisterPrivilegemodeselType
	Apbperipheralaccess0                  RegisterApbperipheralaccess0Type
	Apbperipheralaccess1                  RegisterApbperipheralaccess1Type
	Internalsramusage0                    RegisterInternalsramusage0Type
	Internalsramusage1                    RegisterInternalsramusage1Type
	Internalsramusage3                    RegisterInternalsramusage3Type
	Internalsramusage4                    RegisterInternalsramusage4Type
	Cachetagaccess0                       RegisterCachetagaccess0Type
	Cachetagaccess1                       RegisterCachetagaccess1Type
	Cachemmuaccess0                       RegisterCachemmuaccess0Type
	Cachemmuaccess1                       RegisterCachemmuaccess1Type
	Dmaapbperispi2pmsconstrain0           RegisterDmaapbperispi2pmsconstrain0Type
	Dmaapbperispi2pmsconstrain1           RegisterDmaapbperispi2pmsconstrain1Type
	Dmaapbperiuchi0pmsconstrain0          RegisterDmaapbperiuchi0pmsconstrain0Type
	Dmaapbperiuchi0pmsconstrain1          RegisterDmaapbperiuchi0pmsconstrain1Type
	Dmaapbperii2s0pmsconstrain0           RegisterDmaapbperii2s0pmsconstrain0Type
	Dmaapbperii2s0pmsconstrain1           RegisterDmaapbperii2s0pmsconstrain1Type
	Dmaapbperimacpmsconstrain0            RegisterDmaapbperimacpmsconstrain0Type
	Dmaapbperimacpmsconstrain1            RegisterDmaapbperimacpmsconstrain1Type
	Dmaapbperibackuppmsconstrain0         RegisterDmaapbperibackuppmsconstrain0Type
	Dmaapbperibackuppmsconstrain1         RegisterDmaapbperibackuppmsconstrain1Type
	Dmaapbperilcpmsconstrain0             RegisterDmaapbperilcpmsconstrain0Type
	Dmaapbperilcpmsconstrain1             RegisterDmaapbperilcpmsconstrain1Type
	Dmaapbperiaespmsconstrain0            RegisterDmaapbperiaespmsconstrain0Type
	Dmaapbperiaespmsconstrain1            RegisterDmaapbperiaespmsconstrain1Type
	Dmaapbperishapmsconstrain0            RegisterDmaapbperishapmsconstrain0Type
	Dmaapbperishapmsconstrain1            RegisterDmaapbperishapmsconstrain1Type
	Dmaapbperiadcdacpmsconstrain0         RegisterDmaapbperiadcdacpmsconstrain0Type
	Dmaapbperiadcdacpmsconstrain1         RegisterDmaapbperiadcdacpmsconstrain1Type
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
	Corexdram0pmsconstrain0               RegisterCorexdram0pmsconstrain0Type
	Corexdram0pmsconstrain1               RegisterCorexdram0pmsconstrain1Type
	Core0dram0pmsmonitor0                 RegisterCore0dram0pmsmonitor0Type
	Core0dram0pmsmonitor1                 RegisterCore0dram0pmsmonitor1Type
	Core0dram0pmsmonitor2                 RegisterCore0dram0pmsmonitor2Type
	Core0dram0pmsmonitor3                 RegisterCore0dram0pmsmonitor3Type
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
	Regionpmsconstrain0                   RegisterRegionpmsconstrain0Type
	Regionpmsconstrain1                   RegisterRegionpmsconstrain1Type
	Regionpmsconstrain2                   RegisterRegionpmsconstrain2Type
	Regionpmsconstrain3                   RegisterRegionpmsconstrain3Type
	Regionpmsconstrain4                   RegisterRegionpmsconstrain4Type
	Regionpmsconstrain5                   RegisterRegionpmsconstrain5Type
	Regionpmsconstrain6                   RegisterRegionpmsconstrain6Type
	Regionpmsconstrain7                   RegisterRegionpmsconstrain7Type
	Regionpmsconstrain8                   RegisterRegionpmsconstrain8Type
	Regionpmsconstrain9                   RegisterRegionpmsconstrain9Type
	Regionpmsconstrain10                  RegisterRegionpmsconstrain10Type
	Core0pifpmsmonitor0                   RegisterCore0pifpmsmonitor0Type
	Core0pifpmsmonitor1                   RegisterCore0pifpmsmonitor1Type
	Core0pifpmsmonitor2                   RegisterCore0pifpmsmonitor2Type
	Core0pifpmsmonitor3                   RegisterCore0pifpmsmonitor3Type
	Core0pifpmsmonitor4                   RegisterCore0pifpmsmonitor4Type
	Core0pifpmsmonitor5                   RegisterCore0pifpmsmonitor5Type
	Core0pifpmsmonitor6                   RegisterCore0pifpmsmonitor6Type
	Backupbuspmsconstrain0                RegisterBackupbuspmsconstrain0Type
	Backupbuspmsconstrain1                RegisterBackupbuspmsconstrain1Type
	Backupbuspmsconstrain2                RegisterBackupbuspmsconstrain2Type
	Backupbuspmsconstrain3                RegisterBackupbuspmsconstrain3Type
	Backupbuspmsconstrain4                RegisterBackupbuspmsconstrain4Type
	Backupbuspmsmonitor0                  RegisterBackupbuspmsmonitor0Type
	Backupbuspmsmonitor1                  RegisterBackupbuspmsmonitor1Type
	Backupbuspmsmonitor2                  RegisterBackupbuspmsmonitor2Type
	Backupbuspmsmonitor3                  RegisterBackupbuspmsmonitor3Type
	Clockgate                             RegisterClockgateType
	_                                     [3720]byte
	Date                                  RegisterDateType
}

// RegisterRomtablelockType SENSITIVE_ROM_TABLE_LOCK_REG
type RegisterRomtablelockType uint32

func (r *RegisterRomtablelockType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRomtablelockType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRomtablelockType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRomtablelockType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRomtablelockType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRomtablelockFieldRomtablelockShift = 0
	RegisterRomtablelockFieldRomtablelockMask  = 0x1
)

// GetRomtablelock rom_table_lock
func (r *RegisterRomtablelockType) GetRomtablelock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRomtablelockFieldRomtablelockMask) != 0
}

// SetRomtablelock rom_table_lock
func (r *RegisterRomtablelockType) SetRomtablelock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRomtablelockFieldRomtablelockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRomtablelockFieldRomtablelockMask)
	}
}

// RegisterRomtableType SENSITIVE_ROM_TABLE_REG
type RegisterRomtableType uint32

func (r *RegisterRomtableType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRomtableType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRomtableType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRomtableType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRomtableType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRomtableFieldRomtableShift = 0
	RegisterRomtableFieldRomtableMask  = 0xffffffff
)

// GetRomtable rom_table
func (r *RegisterRomtableType) GetRomtable() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRomtableFieldRomtableMask) >> RegisterRomtableFieldRomtableShift)
}

// SetRomtable rom_table
func (r *RegisterRomtableType) SetRomtable(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRomtableFieldRomtableMask)|(uint32(value)<<RegisterRomtableFieldRomtableShift))
}

// RegisterPrivilegemodesellockType SENSITIVE_PRIVILEGE_MODE_SEL_LOCK_REG
type RegisterPrivilegemodesellockType uint32

func (r *RegisterPrivilegemodesellockType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPrivilegemodesellockType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPrivilegemodesellockType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPrivilegemodesellockType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPrivilegemodesellockType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPrivilegemodesellockFieldPrivilegemodesellockShift = 0
	RegisterPrivilegemodesellockFieldPrivilegemodesellockMask  = 0x1
)

// GetPrivilegemodesellock privilege_mode_sel_lock
func (r *RegisterPrivilegemodesellockType) GetPrivilegemodesellock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPrivilegemodesellockFieldPrivilegemodesellockMask) != 0
}

// SetPrivilegemodesellock privilege_mode_sel_lock
func (r *RegisterPrivilegemodesellockType) SetPrivilegemodesellock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPrivilegemodesellockFieldPrivilegemodesellockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPrivilegemodesellockFieldPrivilegemodesellockMask)
	}
}

// RegisterPrivilegemodeselType SENSITIVE_PRIVILEGE_MODE_SEL_REG
type RegisterPrivilegemodeselType uint32

func (r *RegisterPrivilegemodeselType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPrivilegemodeselType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPrivilegemodeselType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPrivilegemodeselType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPrivilegemodeselType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPrivilegemodeselFieldPrivilegemodeselShift = 0
	RegisterPrivilegemodeselFieldPrivilegemodeselMask  = 0x1
)

// GetPrivilegemodesel privilege_mode_sel
func (r *RegisterPrivilegemodeselType) GetPrivilegemodesel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPrivilegemodeselFieldPrivilegemodeselMask) != 0
}

// SetPrivilegemodesel privilege_mode_sel
func (r *RegisterPrivilegemodeselType) SetPrivilegemodesel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPrivilegemodeselFieldPrivilegemodeselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPrivilegemodeselFieldPrivilegemodeselMask)
	}
}

// RegisterApbperipheralaccess0Type SENSITIVE_APB_PERIPHERAL_ACCESS_0_REG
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

// GetApbperipheralaccesslock apb_peripheral_access_lock
func (r *RegisterApbperipheralaccess0Type) GetApbperipheralaccesslock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbperipheralaccess0FieldApbperipheralaccesslockMask) != 0
}

// SetApbperipheralaccesslock apb_peripheral_access_lock
func (r *RegisterApbperipheralaccess0Type) SetApbperipheralaccesslock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbperipheralaccess0FieldApbperipheralaccesslockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbperipheralaccess0FieldApbperipheralaccesslockMask)
	}
}

// RegisterApbperipheralaccess1Type SENSITIVE_APB_PERIPHERAL_ACCESS_1_REG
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

// GetApbperipheralaccesssplitburst apb_peripheral_access_split_burst
func (r *RegisterApbperipheralaccess1Type) GetApbperipheralaccesssplitburst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApbperipheralaccess1FieldApbperipheralaccesssplitburstMask) != 0
}

// SetApbperipheralaccesssplitburst apb_peripheral_access_split_burst
func (r *RegisterApbperipheralaccess1Type) SetApbperipheralaccesssplitburst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApbperipheralaccess1FieldApbperipheralaccesssplitburstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApbperipheralaccess1FieldApbperipheralaccesssplitburstMask)
	}
}

// RegisterInternalsramusage0Type SENSITIVE_INTERNAL_SRAM_USAGE_0_REG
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

// GetInternalsramusagelock internal_sram_usage_lock
func (r *RegisterInternalsramusage0Type) GetInternalsramusagelock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInternalsramusage0FieldInternalsramusagelockMask) != 0
}

// SetInternalsramusagelock internal_sram_usage_lock
func (r *RegisterInternalsramusage0Type) SetInternalsramusagelock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInternalsramusage0FieldInternalsramusagelockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInternalsramusage0FieldInternalsramusagelockMask)
	}
}

// RegisterInternalsramusage1Type SENSITIVE_INTERNAL_SRAM_USAGE_1_REG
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
	RegisterInternalsramusage1FieldInternalsramusagecpucacheShift = 0
	RegisterInternalsramusage1FieldInternalsramusagecpucacheMask  = 0x1
)

// GetInternalsramusagecpucache internal_sram_usage_cpu_cache
func (r *RegisterInternalsramusage1Type) GetInternalsramusagecpucache() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInternalsramusage1FieldInternalsramusagecpucacheMask) != 0
}

// SetInternalsramusagecpucache internal_sram_usage_cpu_cache
func (r *RegisterInternalsramusage1Type) SetInternalsramusagecpucache(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInternalsramusage1FieldInternalsramusagecpucacheMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInternalsramusage1FieldInternalsramusagecpucacheMask)
	}
}

const (
	RegisterInternalsramusage1FieldInternalsramusagecpusramShift = 1
	RegisterInternalsramusage1FieldInternalsramusagecpusramMask  = 0xe
)

// GetInternalsramusagecpusram internal_sram_usage_cpu_sram
func (r *RegisterInternalsramusage1Type) GetInternalsramusagecpusram() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInternalsramusage1FieldInternalsramusagecpusramMask) >> RegisterInternalsramusage1FieldInternalsramusagecpusramShift)
}

// SetInternalsramusagecpusram internal_sram_usage_cpu_sram
func (r *RegisterInternalsramusage1Type) SetInternalsramusagecpusram(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInternalsramusage1FieldInternalsramusagecpusramMask)|(uint32(value)<<RegisterInternalsramusage1FieldInternalsramusagecpusramShift))
}

// RegisterInternalsramusage3Type SENSITIVE_INTERNAL_SRAM_USAGE_3_REG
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
	RegisterInternalsramusage3FieldInternalsramusagemacdumpsramShift = 0
	RegisterInternalsramusage3FieldInternalsramusagemacdumpsramMask  = 0x7
)

// GetInternalsramusagemacdumpsram internal_sram_usage_mac_dump_sram
func (r *RegisterInternalsramusage3Type) GetInternalsramusagemacdumpsram() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInternalsramusage3FieldInternalsramusagemacdumpsramMask) >> RegisterInternalsramusage3FieldInternalsramusagemacdumpsramShift)
}

// SetInternalsramusagemacdumpsram internal_sram_usage_mac_dump_sram
func (r *RegisterInternalsramusage3Type) SetInternalsramusagemacdumpsram(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInternalsramusage3FieldInternalsramusagemacdumpsramMask)|(uint32(value)<<RegisterInternalsramusage3FieldInternalsramusagemacdumpsramShift))
}

const (
	RegisterInternalsramusage3FieldInternalsramallocmacdumpShift = 3
	RegisterInternalsramusage3FieldInternalsramallocmacdumpMask  = 0x8
)

// GetInternalsramallocmacdump internal_sram_alloc_mac_dump
func (r *RegisterInternalsramusage3Type) GetInternalsramallocmacdump() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInternalsramusage3FieldInternalsramallocmacdumpMask) != 0
}

// SetInternalsramallocmacdump internal_sram_alloc_mac_dump
func (r *RegisterInternalsramusage3Type) SetInternalsramallocmacdump(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInternalsramusage3FieldInternalsramallocmacdumpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInternalsramusage3FieldInternalsramallocmacdumpMask)
	}
}

// RegisterInternalsramusage4Type SENSITIVE_INTERNAL_SRAM_USAGE_4_REG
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
	RegisterInternalsramusage4FieldInternalsramusagelogsramShift = 0
	RegisterInternalsramusage4FieldInternalsramusagelogsramMask  = 0x1
)

// GetInternalsramusagelogsram internal_sram_usage_log_sram
func (r *RegisterInternalsramusage4Type) GetInternalsramusagelogsram() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInternalsramusage4FieldInternalsramusagelogsramMask) != 0
}

// SetInternalsramusagelogsram internal_sram_usage_log_sram
func (r *RegisterInternalsramusage4Type) SetInternalsramusagelogsram(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInternalsramusage4FieldInternalsramusagelogsramMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInternalsramusage4FieldInternalsramusagelogsramMask)
	}
}

// RegisterCachetagaccess0Type SENSITIVE_CACHE_TAG_ACCESS_0_REG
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

// GetCachetagaccesslock cache_tag_access_lock
func (r *RegisterCachetagaccess0Type) GetCachetagaccesslock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachetagaccess0FieldCachetagaccesslockMask) != 0
}

// SetCachetagaccesslock cache_tag_access_lock
func (r *RegisterCachetagaccess0Type) SetCachetagaccesslock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachetagaccess0FieldCachetagaccesslockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachetagaccess0FieldCachetagaccesslockMask)
	}
}

// RegisterCachetagaccess1Type SENSITIVE_CACHE_TAG_ACCESS_1_REG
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

// GetProitagrdacs pro_i_tag_rd_acs
func (r *RegisterCachetagaccess1Type) GetProitagrdacs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachetagaccess1FieldProitagrdacsMask) != 0
}

// SetProitagrdacs pro_i_tag_rd_acs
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

// GetProitagwracs pro_i_tag_wr_acs
func (r *RegisterCachetagaccess1Type) GetProitagwracs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachetagaccess1FieldProitagwracsMask) != 0
}

// SetProitagwracs pro_i_tag_wr_acs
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

// GetProdtagrdacs pro_d_tag_rd_acs
func (r *RegisterCachetagaccess1Type) GetProdtagrdacs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachetagaccess1FieldProdtagrdacsMask) != 0
}

// SetProdtagrdacs pro_d_tag_rd_acs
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

// GetProdtagwracs pro_d_tag_wr_acs
func (r *RegisterCachetagaccess1Type) GetProdtagwracs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachetagaccess1FieldProdtagwracsMask) != 0
}

// SetProdtagwracs pro_d_tag_wr_acs
func (r *RegisterCachetagaccess1Type) SetProdtagwracs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachetagaccess1FieldProdtagwracsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachetagaccess1FieldProdtagwracsMask)
	}
}

// RegisterCachemmuaccess0Type SENSITIVE_CACHE_MMU_ACCESS_0_REG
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

// GetCachemmuaccesslock cache_mmu_access_lock
func (r *RegisterCachemmuaccess0Type) GetCachemmuaccesslock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachemmuaccess0FieldCachemmuaccesslockMask) != 0
}

// SetCachemmuaccesslock cache_mmu_access_lock
func (r *RegisterCachemmuaccess0Type) SetCachemmuaccesslock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachemmuaccess0FieldCachemmuaccesslockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachemmuaccess0FieldCachemmuaccesslockMask)
	}
}

// RegisterCachemmuaccess1Type SENSITIVE_CACHE_MMU_ACCESS_1_REG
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

// GetPrommurdacs pro_mmu_rd_acs
func (r *RegisterCachemmuaccess1Type) GetPrommurdacs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachemmuaccess1FieldPrommurdacsMask) != 0
}

// SetPrommurdacs pro_mmu_rd_acs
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

// GetPrommuwracs pro_mmu_wr_acs
func (r *RegisterCachemmuaccess1Type) GetPrommuwracs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCachemmuaccess1FieldPrommuwracsMask) != 0
}

// SetPrommuwracs pro_mmu_wr_acs
func (r *RegisterCachemmuaccess1Type) SetPrommuwracs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCachemmuaccess1FieldPrommuwracsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCachemmuaccess1FieldPrommuwracsMask)
	}
}

// RegisterDmaapbperispi2pmsconstrain0Type SENSITIVE_DMA_APBPERI_SPI2_PMS_CONSTRAIN_0_REG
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

// GetDmaapbperispi2pmsconstrainlock dma_apbperi_spi2_pms_constrain_lock
func (r *RegisterDmaapbperispi2pmsconstrain0Type) GetDmaapbperispi2pmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperispi2pmsconstrain0FieldDmaapbperispi2pmsconstrainlockMask) != 0
}

// SetDmaapbperispi2pmsconstrainlock dma_apbperi_spi2_pms_constrain_lock
func (r *RegisterDmaapbperispi2pmsconstrain0Type) SetDmaapbperispi2pmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbperispi2pmsconstrain0FieldDmaapbperispi2pmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperispi2pmsconstrain0FieldDmaapbperispi2pmsconstrainlockMask)
	}
}

// RegisterDmaapbperispi2pmsconstrain1Type SENSITIVE_DMA_APBPERI_SPI2_PMS_CONSTRAIN_1_REG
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
	RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld0pms0Shift = 0
	RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld0pms0Mask  = 0x3
)

// GetDmaapbperispi2pmsconstrainsramworld0pms0 dma_apbperi_spi2_pms_constrain_sram_world_0_pms_0
func (r *RegisterDmaapbperispi2pmsconstrain1Type) GetDmaapbperispi2pmsconstrainsramworld0pms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld0pms0Mask) >> RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld0pms0Shift)
}

// SetDmaapbperispi2pmsconstrainsramworld0pms0 dma_apbperi_spi2_pms_constrain_sram_world_0_pms_0
func (r *RegisterDmaapbperispi2pmsconstrain1Type) SetDmaapbperispi2pmsconstrainsramworld0pms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld0pms0Mask)|(uint32(value)<<RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld0pms0Shift))
}

const (
	RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld0pms1Shift = 2
	RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld0pms1Mask  = 0xc
)

// GetDmaapbperispi2pmsconstrainsramworld0pms1 dma_apbperi_spi2_pms_constrain_sram_world_0_pms_1
func (r *RegisterDmaapbperispi2pmsconstrain1Type) GetDmaapbperispi2pmsconstrainsramworld0pms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld0pms1Mask) >> RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld0pms1Shift)
}

// SetDmaapbperispi2pmsconstrainsramworld0pms1 dma_apbperi_spi2_pms_constrain_sram_world_0_pms_1
func (r *RegisterDmaapbperispi2pmsconstrain1Type) SetDmaapbperispi2pmsconstrainsramworld0pms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld0pms1Mask)|(uint32(value)<<RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld0pms1Shift))
}

const (
	RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld0pms2Shift = 4
	RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld0pms2Mask  = 0x30
)

// GetDmaapbperispi2pmsconstrainsramworld0pms2 dma_apbperi_spi2_pms_constrain_sram_world_0_pms_2
func (r *RegisterDmaapbperispi2pmsconstrain1Type) GetDmaapbperispi2pmsconstrainsramworld0pms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld0pms2Mask) >> RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld0pms2Shift)
}

// SetDmaapbperispi2pmsconstrainsramworld0pms2 dma_apbperi_spi2_pms_constrain_sram_world_0_pms_2
func (r *RegisterDmaapbperispi2pmsconstrain1Type) SetDmaapbperispi2pmsconstrainsramworld0pms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld0pms2Mask)|(uint32(value)<<RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld0pms2Shift))
}

const (
	RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld0pms3Shift = 6
	RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld0pms3Mask  = 0xc0
)

// GetDmaapbperispi2pmsconstrainsramworld0pms3 dma_apbperi_spi2_pms_constrain_sram_world_0_pms_3
func (r *RegisterDmaapbperispi2pmsconstrain1Type) GetDmaapbperispi2pmsconstrainsramworld0pms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld0pms3Mask) >> RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld0pms3Shift)
}

// SetDmaapbperispi2pmsconstrainsramworld0pms3 dma_apbperi_spi2_pms_constrain_sram_world_0_pms_3
func (r *RegisterDmaapbperispi2pmsconstrain1Type) SetDmaapbperispi2pmsconstrainsramworld0pms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld0pms3Mask)|(uint32(value)<<RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld0pms3Shift))
}

const (
	RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld1pms0Shift = 12
	RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld1pms0Mask  = 0x3000
)

// GetDmaapbperispi2pmsconstrainsramworld1pms0 dma_apbperi_spi2_pms_constrain_sram_world_1_pms_0
func (r *RegisterDmaapbperispi2pmsconstrain1Type) GetDmaapbperispi2pmsconstrainsramworld1pms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld1pms0Mask) >> RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld1pms0Shift)
}

// SetDmaapbperispi2pmsconstrainsramworld1pms0 dma_apbperi_spi2_pms_constrain_sram_world_1_pms_0
func (r *RegisterDmaapbperispi2pmsconstrain1Type) SetDmaapbperispi2pmsconstrainsramworld1pms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld1pms0Mask)|(uint32(value)<<RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld1pms0Shift))
}

const (
	RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld1pms1Shift = 14
	RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld1pms1Mask  = 0xc000
)

// GetDmaapbperispi2pmsconstrainsramworld1pms1 dma_apbperi_spi2_pms_constrain_sram_world_1_pms_1
func (r *RegisterDmaapbperispi2pmsconstrain1Type) GetDmaapbperispi2pmsconstrainsramworld1pms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld1pms1Mask) >> RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld1pms1Shift)
}

// SetDmaapbperispi2pmsconstrainsramworld1pms1 dma_apbperi_spi2_pms_constrain_sram_world_1_pms_1
func (r *RegisterDmaapbperispi2pmsconstrain1Type) SetDmaapbperispi2pmsconstrainsramworld1pms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld1pms1Mask)|(uint32(value)<<RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld1pms1Shift))
}

const (
	RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld1pms2Shift = 16
	RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld1pms2Mask  = 0x30000
)

// GetDmaapbperispi2pmsconstrainsramworld1pms2 dma_apbperi_spi2_pms_constrain_sram_world_1_pms_2
func (r *RegisterDmaapbperispi2pmsconstrain1Type) GetDmaapbperispi2pmsconstrainsramworld1pms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld1pms2Mask) >> RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld1pms2Shift)
}

// SetDmaapbperispi2pmsconstrainsramworld1pms2 dma_apbperi_spi2_pms_constrain_sram_world_1_pms_2
func (r *RegisterDmaapbperispi2pmsconstrain1Type) SetDmaapbperispi2pmsconstrainsramworld1pms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld1pms2Mask)|(uint32(value)<<RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld1pms2Shift))
}

const (
	RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld1pms3Shift = 18
	RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld1pms3Mask  = 0xc0000
)

// GetDmaapbperispi2pmsconstrainsramworld1pms3 dma_apbperi_spi2_pms_constrain_sram_world_1_pms_3
func (r *RegisterDmaapbperispi2pmsconstrain1Type) GetDmaapbperispi2pmsconstrainsramworld1pms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld1pms3Mask) >> RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld1pms3Shift)
}

// SetDmaapbperispi2pmsconstrainsramworld1pms3 dma_apbperi_spi2_pms_constrain_sram_world_1_pms_3
func (r *RegisterDmaapbperispi2pmsconstrain1Type) SetDmaapbperispi2pmsconstrainsramworld1pms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld1pms3Mask)|(uint32(value)<<RegisterDmaapbperispi2pmsconstrain1FieldDmaapbperispi2pmsconstrainsramworld1pms3Shift))
}

// RegisterDmaapbperiuchi0pmsconstrain0Type SENSITIVE_DMA_APBPERI_UCHI0_PMS_CONSTRAIN_0_REG
type RegisterDmaapbperiuchi0pmsconstrain0Type uint32

func (r *RegisterDmaapbperiuchi0pmsconstrain0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperiuchi0pmsconstrain0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperiuchi0pmsconstrain0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperiuchi0pmsconstrain0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperiuchi0pmsconstrain0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperiuchi0pmsconstrain0FieldDmaapbperiuchi0pmsconstrainlockShift = 0
	RegisterDmaapbperiuchi0pmsconstrain0FieldDmaapbperiuchi0pmsconstrainlockMask  = 0x1
)

// GetDmaapbperiuchi0pmsconstrainlock dma_apbperi_uchi0_pms_constrain_lock
func (r *RegisterDmaapbperiuchi0pmsconstrain0Type) GetDmaapbperiuchi0pmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiuchi0pmsconstrain0FieldDmaapbperiuchi0pmsconstrainlockMask) != 0
}

// SetDmaapbperiuchi0pmsconstrainlock dma_apbperi_uchi0_pms_constrain_lock
func (r *RegisterDmaapbperiuchi0pmsconstrain0Type) SetDmaapbperiuchi0pmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbperiuchi0pmsconstrain0FieldDmaapbperiuchi0pmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiuchi0pmsconstrain0FieldDmaapbperiuchi0pmsconstrainlockMask)
	}
}

// RegisterDmaapbperiuchi0pmsconstrain1Type SENSITIVE_DMA_APBPERI_UCHI0_PMS_CONSTRAIN_1_REG
type RegisterDmaapbperiuchi0pmsconstrain1Type uint32

func (r *RegisterDmaapbperiuchi0pmsconstrain1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmaapbperiuchi0pmsconstrain1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmaapbperiuchi0pmsconstrain1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmaapbperiuchi0pmsconstrain1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmaapbperiuchi0pmsconstrain1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld0pms0Shift = 0
	RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld0pms0Mask  = 0x3
)

// GetDmaapbperiuchi0pmsconstrainsramworld0pms0 dma_apbperi_uchi0_pms_constrain_sram_world_0_pms_0
func (r *RegisterDmaapbperiuchi0pmsconstrain1Type) GetDmaapbperiuchi0pmsconstrainsramworld0pms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld0pms0Mask) >> RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld0pms0Shift)
}

// SetDmaapbperiuchi0pmsconstrainsramworld0pms0 dma_apbperi_uchi0_pms_constrain_sram_world_0_pms_0
func (r *RegisterDmaapbperiuchi0pmsconstrain1Type) SetDmaapbperiuchi0pmsconstrainsramworld0pms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld0pms0Mask)|(uint32(value)<<RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld0pms0Shift))
}

const (
	RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld0pms1Shift = 2
	RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld0pms1Mask  = 0xc
)

// GetDmaapbperiuchi0pmsconstrainsramworld0pms1 dma_apbperi_uchi0_pms_constrain_sram_world_0_pms_1
func (r *RegisterDmaapbperiuchi0pmsconstrain1Type) GetDmaapbperiuchi0pmsconstrainsramworld0pms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld0pms1Mask) >> RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld0pms1Shift)
}

// SetDmaapbperiuchi0pmsconstrainsramworld0pms1 dma_apbperi_uchi0_pms_constrain_sram_world_0_pms_1
func (r *RegisterDmaapbperiuchi0pmsconstrain1Type) SetDmaapbperiuchi0pmsconstrainsramworld0pms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld0pms1Mask)|(uint32(value)<<RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld0pms1Shift))
}

const (
	RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld0pms2Shift = 4
	RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld0pms2Mask  = 0x30
)

// GetDmaapbperiuchi0pmsconstrainsramworld0pms2 dma_apbperi_uchi0_pms_constrain_sram_world_0_pms_2
func (r *RegisterDmaapbperiuchi0pmsconstrain1Type) GetDmaapbperiuchi0pmsconstrainsramworld0pms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld0pms2Mask) >> RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld0pms2Shift)
}

// SetDmaapbperiuchi0pmsconstrainsramworld0pms2 dma_apbperi_uchi0_pms_constrain_sram_world_0_pms_2
func (r *RegisterDmaapbperiuchi0pmsconstrain1Type) SetDmaapbperiuchi0pmsconstrainsramworld0pms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld0pms2Mask)|(uint32(value)<<RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld0pms2Shift))
}

const (
	RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld0pms3Shift = 6
	RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld0pms3Mask  = 0xc0
)

// GetDmaapbperiuchi0pmsconstrainsramworld0pms3 dma_apbperi_uchi0_pms_constrain_sram_world_0_pms_3
func (r *RegisterDmaapbperiuchi0pmsconstrain1Type) GetDmaapbperiuchi0pmsconstrainsramworld0pms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld0pms3Mask) >> RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld0pms3Shift)
}

// SetDmaapbperiuchi0pmsconstrainsramworld0pms3 dma_apbperi_uchi0_pms_constrain_sram_world_0_pms_3
func (r *RegisterDmaapbperiuchi0pmsconstrain1Type) SetDmaapbperiuchi0pmsconstrainsramworld0pms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld0pms3Mask)|(uint32(value)<<RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld0pms3Shift))
}

const (
	RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld1pms0Shift = 12
	RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld1pms0Mask  = 0x3000
)

// GetDmaapbperiuchi0pmsconstrainsramworld1pms0 dma_apbperi_uchi0_pms_constrain_sram_world_1_pms_0
func (r *RegisterDmaapbperiuchi0pmsconstrain1Type) GetDmaapbperiuchi0pmsconstrainsramworld1pms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld1pms0Mask) >> RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld1pms0Shift)
}

// SetDmaapbperiuchi0pmsconstrainsramworld1pms0 dma_apbperi_uchi0_pms_constrain_sram_world_1_pms_0
func (r *RegisterDmaapbperiuchi0pmsconstrain1Type) SetDmaapbperiuchi0pmsconstrainsramworld1pms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld1pms0Mask)|(uint32(value)<<RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld1pms0Shift))
}

const (
	RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld1pms1Shift = 14
	RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld1pms1Mask  = 0xc000
)

// GetDmaapbperiuchi0pmsconstrainsramworld1pms1 dma_apbperi_uchi0_pms_constrain_sram_world_1_pms_1
func (r *RegisterDmaapbperiuchi0pmsconstrain1Type) GetDmaapbperiuchi0pmsconstrainsramworld1pms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld1pms1Mask) >> RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld1pms1Shift)
}

// SetDmaapbperiuchi0pmsconstrainsramworld1pms1 dma_apbperi_uchi0_pms_constrain_sram_world_1_pms_1
func (r *RegisterDmaapbperiuchi0pmsconstrain1Type) SetDmaapbperiuchi0pmsconstrainsramworld1pms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld1pms1Mask)|(uint32(value)<<RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld1pms1Shift))
}

const (
	RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld1pms2Shift = 16
	RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld1pms2Mask  = 0x30000
)

// GetDmaapbperiuchi0pmsconstrainsramworld1pms2 dma_apbperi_uchi0_pms_constrain_sram_world_1_pms_2
func (r *RegisterDmaapbperiuchi0pmsconstrain1Type) GetDmaapbperiuchi0pmsconstrainsramworld1pms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld1pms2Mask) >> RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld1pms2Shift)
}

// SetDmaapbperiuchi0pmsconstrainsramworld1pms2 dma_apbperi_uchi0_pms_constrain_sram_world_1_pms_2
func (r *RegisterDmaapbperiuchi0pmsconstrain1Type) SetDmaapbperiuchi0pmsconstrainsramworld1pms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld1pms2Mask)|(uint32(value)<<RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld1pms2Shift))
}

const (
	RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld1pms3Shift = 18
	RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld1pms3Mask  = 0xc0000
)

// GetDmaapbperiuchi0pmsconstrainsramworld1pms3 dma_apbperi_uchi0_pms_constrain_sram_world_1_pms_3
func (r *RegisterDmaapbperiuchi0pmsconstrain1Type) GetDmaapbperiuchi0pmsconstrainsramworld1pms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld1pms3Mask) >> RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld1pms3Shift)
}

// SetDmaapbperiuchi0pmsconstrainsramworld1pms3 dma_apbperi_uchi0_pms_constrain_sram_world_1_pms_3
func (r *RegisterDmaapbperiuchi0pmsconstrain1Type) SetDmaapbperiuchi0pmsconstrainsramworld1pms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld1pms3Mask)|(uint32(value)<<RegisterDmaapbperiuchi0pmsconstrain1FieldDmaapbperiuchi0pmsconstrainsramworld1pms3Shift))
}

// RegisterDmaapbperii2s0pmsconstrain0Type SENSITIVE_DMA_APBPERI_I2S0_PMS_CONSTRAIN_0_REG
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

// GetDmaapbperii2s0pmsconstrainlock dma_apbperi_i2s0_pms_constrain_lock
func (r *RegisterDmaapbperii2s0pmsconstrain0Type) GetDmaapbperii2s0pmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperii2s0pmsconstrain0FieldDmaapbperii2s0pmsconstrainlockMask) != 0
}

// SetDmaapbperii2s0pmsconstrainlock dma_apbperi_i2s0_pms_constrain_lock
func (r *RegisterDmaapbperii2s0pmsconstrain0Type) SetDmaapbperii2s0pmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbperii2s0pmsconstrain0FieldDmaapbperii2s0pmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperii2s0pmsconstrain0FieldDmaapbperii2s0pmsconstrainlockMask)
	}
}

// RegisterDmaapbperii2s0pmsconstrain1Type SENSITIVE_DMA_APBPERI_I2S0_PMS_CONSTRAIN_1_REG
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
	RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld0pms0Shift = 0
	RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld0pms0Mask  = 0x3
)

// GetDmaapbperii2s0pmsconstrainsramworld0pms0 dma_apbperi_i2s0_pms_constrain_sram_world_0_pms_0
func (r *RegisterDmaapbperii2s0pmsconstrain1Type) GetDmaapbperii2s0pmsconstrainsramworld0pms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld0pms0Mask) >> RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld0pms0Shift)
}

// SetDmaapbperii2s0pmsconstrainsramworld0pms0 dma_apbperi_i2s0_pms_constrain_sram_world_0_pms_0
func (r *RegisterDmaapbperii2s0pmsconstrain1Type) SetDmaapbperii2s0pmsconstrainsramworld0pms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld0pms0Mask)|(uint32(value)<<RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld0pms0Shift))
}

const (
	RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld0pms1Shift = 2
	RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld0pms1Mask  = 0xc
)

// GetDmaapbperii2s0pmsconstrainsramworld0pms1 dma_apbperi_i2s0_pms_constrain_sram_world_0_pms_1
func (r *RegisterDmaapbperii2s0pmsconstrain1Type) GetDmaapbperii2s0pmsconstrainsramworld0pms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld0pms1Mask) >> RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld0pms1Shift)
}

// SetDmaapbperii2s0pmsconstrainsramworld0pms1 dma_apbperi_i2s0_pms_constrain_sram_world_0_pms_1
func (r *RegisterDmaapbperii2s0pmsconstrain1Type) SetDmaapbperii2s0pmsconstrainsramworld0pms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld0pms1Mask)|(uint32(value)<<RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld0pms1Shift))
}

const (
	RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld0pms2Shift = 4
	RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld0pms2Mask  = 0x30
)

// GetDmaapbperii2s0pmsconstrainsramworld0pms2 dma_apbperi_i2s0_pms_constrain_sram_world_0_pms_2
func (r *RegisterDmaapbperii2s0pmsconstrain1Type) GetDmaapbperii2s0pmsconstrainsramworld0pms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld0pms2Mask) >> RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld0pms2Shift)
}

// SetDmaapbperii2s0pmsconstrainsramworld0pms2 dma_apbperi_i2s0_pms_constrain_sram_world_0_pms_2
func (r *RegisterDmaapbperii2s0pmsconstrain1Type) SetDmaapbperii2s0pmsconstrainsramworld0pms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld0pms2Mask)|(uint32(value)<<RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld0pms2Shift))
}

const (
	RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld0pms3Shift = 6
	RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld0pms3Mask  = 0xc0
)

// GetDmaapbperii2s0pmsconstrainsramworld0pms3 dma_apbperi_i2s0_pms_constrain_sram_world_0_pms_3
func (r *RegisterDmaapbperii2s0pmsconstrain1Type) GetDmaapbperii2s0pmsconstrainsramworld0pms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld0pms3Mask) >> RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld0pms3Shift)
}

// SetDmaapbperii2s0pmsconstrainsramworld0pms3 dma_apbperi_i2s0_pms_constrain_sram_world_0_pms_3
func (r *RegisterDmaapbperii2s0pmsconstrain1Type) SetDmaapbperii2s0pmsconstrainsramworld0pms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld0pms3Mask)|(uint32(value)<<RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld0pms3Shift))
}

const (
	RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld1pms0Shift = 12
	RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld1pms0Mask  = 0x3000
)

// GetDmaapbperii2s0pmsconstrainsramworld1pms0 dma_apbperi_i2s0_pms_constrain_sram_world_1_pms_0
func (r *RegisterDmaapbperii2s0pmsconstrain1Type) GetDmaapbperii2s0pmsconstrainsramworld1pms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld1pms0Mask) >> RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld1pms0Shift)
}

// SetDmaapbperii2s0pmsconstrainsramworld1pms0 dma_apbperi_i2s0_pms_constrain_sram_world_1_pms_0
func (r *RegisterDmaapbperii2s0pmsconstrain1Type) SetDmaapbperii2s0pmsconstrainsramworld1pms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld1pms0Mask)|(uint32(value)<<RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld1pms0Shift))
}

const (
	RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld1pms1Shift = 14
	RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld1pms1Mask  = 0xc000
)

// GetDmaapbperii2s0pmsconstrainsramworld1pms1 dma_apbperi_i2s0_pms_constrain_sram_world_1_pms_1
func (r *RegisterDmaapbperii2s0pmsconstrain1Type) GetDmaapbperii2s0pmsconstrainsramworld1pms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld1pms1Mask) >> RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld1pms1Shift)
}

// SetDmaapbperii2s0pmsconstrainsramworld1pms1 dma_apbperi_i2s0_pms_constrain_sram_world_1_pms_1
func (r *RegisterDmaapbperii2s0pmsconstrain1Type) SetDmaapbperii2s0pmsconstrainsramworld1pms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld1pms1Mask)|(uint32(value)<<RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld1pms1Shift))
}

const (
	RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld1pms2Shift = 16
	RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld1pms2Mask  = 0x30000
)

// GetDmaapbperii2s0pmsconstrainsramworld1pms2 dma_apbperi_i2s0_pms_constrain_sram_world_1_pms_2
func (r *RegisterDmaapbperii2s0pmsconstrain1Type) GetDmaapbperii2s0pmsconstrainsramworld1pms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld1pms2Mask) >> RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld1pms2Shift)
}

// SetDmaapbperii2s0pmsconstrainsramworld1pms2 dma_apbperi_i2s0_pms_constrain_sram_world_1_pms_2
func (r *RegisterDmaapbperii2s0pmsconstrain1Type) SetDmaapbperii2s0pmsconstrainsramworld1pms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld1pms2Mask)|(uint32(value)<<RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld1pms2Shift))
}

const (
	RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld1pms3Shift = 18
	RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld1pms3Mask  = 0xc0000
)

// GetDmaapbperii2s0pmsconstrainsramworld1pms3 dma_apbperi_i2s0_pms_constrain_sram_world_1_pms_3
func (r *RegisterDmaapbperii2s0pmsconstrain1Type) GetDmaapbperii2s0pmsconstrainsramworld1pms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld1pms3Mask) >> RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld1pms3Shift)
}

// SetDmaapbperii2s0pmsconstrainsramworld1pms3 dma_apbperi_i2s0_pms_constrain_sram_world_1_pms_3
func (r *RegisterDmaapbperii2s0pmsconstrain1Type) SetDmaapbperii2s0pmsconstrainsramworld1pms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld1pms3Mask)|(uint32(value)<<RegisterDmaapbperii2s0pmsconstrain1FieldDmaapbperii2s0pmsconstrainsramworld1pms3Shift))
}

// RegisterDmaapbperimacpmsconstrain0Type SENSITIVE_DMA_APBPERI_MAC_PMS_CONSTRAIN_0_REG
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

// GetDmaapbperimacpmsconstrainlock dma_apbperi_mac_pms_constrain_lock
func (r *RegisterDmaapbperimacpmsconstrain0Type) GetDmaapbperimacpmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperimacpmsconstrain0FieldDmaapbperimacpmsconstrainlockMask) != 0
}

// SetDmaapbperimacpmsconstrainlock dma_apbperi_mac_pms_constrain_lock
func (r *RegisterDmaapbperimacpmsconstrain0Type) SetDmaapbperimacpmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbperimacpmsconstrain0FieldDmaapbperimacpmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperimacpmsconstrain0FieldDmaapbperimacpmsconstrainlockMask)
	}
}

// RegisterDmaapbperimacpmsconstrain1Type SENSITIVE_DMA_APBPERI_MAC_PMS_CONSTRAIN_1_REG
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
	RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld0pms0Shift = 0
	RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld0pms0Mask  = 0x3
)

// GetDmaapbperimacpmsconstrainsramworld0pms0 dma_apbperi_mac_pms_constrain_sram_world_0_pms_0
func (r *RegisterDmaapbperimacpmsconstrain1Type) GetDmaapbperimacpmsconstrainsramworld0pms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld0pms0Mask) >> RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld0pms0Shift)
}

// SetDmaapbperimacpmsconstrainsramworld0pms0 dma_apbperi_mac_pms_constrain_sram_world_0_pms_0
func (r *RegisterDmaapbperimacpmsconstrain1Type) SetDmaapbperimacpmsconstrainsramworld0pms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld0pms0Mask)|(uint32(value)<<RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld0pms0Shift))
}

const (
	RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld0pms1Shift = 2
	RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld0pms1Mask  = 0xc
)

// GetDmaapbperimacpmsconstrainsramworld0pms1 dma_apbperi_mac_pms_constrain_sram_world_0_pms_1
func (r *RegisterDmaapbperimacpmsconstrain1Type) GetDmaapbperimacpmsconstrainsramworld0pms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld0pms1Mask) >> RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld0pms1Shift)
}

// SetDmaapbperimacpmsconstrainsramworld0pms1 dma_apbperi_mac_pms_constrain_sram_world_0_pms_1
func (r *RegisterDmaapbperimacpmsconstrain1Type) SetDmaapbperimacpmsconstrainsramworld0pms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld0pms1Mask)|(uint32(value)<<RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld0pms1Shift))
}

const (
	RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld0pms2Shift = 4
	RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld0pms2Mask  = 0x30
)

// GetDmaapbperimacpmsconstrainsramworld0pms2 dma_apbperi_mac_pms_constrain_sram_world_0_pms_2
func (r *RegisterDmaapbperimacpmsconstrain1Type) GetDmaapbperimacpmsconstrainsramworld0pms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld0pms2Mask) >> RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld0pms2Shift)
}

// SetDmaapbperimacpmsconstrainsramworld0pms2 dma_apbperi_mac_pms_constrain_sram_world_0_pms_2
func (r *RegisterDmaapbperimacpmsconstrain1Type) SetDmaapbperimacpmsconstrainsramworld0pms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld0pms2Mask)|(uint32(value)<<RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld0pms2Shift))
}

const (
	RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld0pms3Shift = 6
	RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld0pms3Mask  = 0xc0
)

// GetDmaapbperimacpmsconstrainsramworld0pms3 dma_apbperi_mac_pms_constrain_sram_world_0_pms_3
func (r *RegisterDmaapbperimacpmsconstrain1Type) GetDmaapbperimacpmsconstrainsramworld0pms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld0pms3Mask) >> RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld0pms3Shift)
}

// SetDmaapbperimacpmsconstrainsramworld0pms3 dma_apbperi_mac_pms_constrain_sram_world_0_pms_3
func (r *RegisterDmaapbperimacpmsconstrain1Type) SetDmaapbperimacpmsconstrainsramworld0pms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld0pms3Mask)|(uint32(value)<<RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld0pms3Shift))
}

const (
	RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld1pms0Shift = 12
	RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld1pms0Mask  = 0x3000
)

// GetDmaapbperimacpmsconstrainsramworld1pms0 dma_apbperi_mac_pms_constrain_sram_world_1_pms_0
func (r *RegisterDmaapbperimacpmsconstrain1Type) GetDmaapbperimacpmsconstrainsramworld1pms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld1pms0Mask) >> RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld1pms0Shift)
}

// SetDmaapbperimacpmsconstrainsramworld1pms0 dma_apbperi_mac_pms_constrain_sram_world_1_pms_0
func (r *RegisterDmaapbperimacpmsconstrain1Type) SetDmaapbperimacpmsconstrainsramworld1pms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld1pms0Mask)|(uint32(value)<<RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld1pms0Shift))
}

const (
	RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld1pms1Shift = 14
	RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld1pms1Mask  = 0xc000
)

// GetDmaapbperimacpmsconstrainsramworld1pms1 dma_apbperi_mac_pms_constrain_sram_world_1_pms_1
func (r *RegisterDmaapbperimacpmsconstrain1Type) GetDmaapbperimacpmsconstrainsramworld1pms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld1pms1Mask) >> RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld1pms1Shift)
}

// SetDmaapbperimacpmsconstrainsramworld1pms1 dma_apbperi_mac_pms_constrain_sram_world_1_pms_1
func (r *RegisterDmaapbperimacpmsconstrain1Type) SetDmaapbperimacpmsconstrainsramworld1pms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld1pms1Mask)|(uint32(value)<<RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld1pms1Shift))
}

const (
	RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld1pms2Shift = 16
	RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld1pms2Mask  = 0x30000
)

// GetDmaapbperimacpmsconstrainsramworld1pms2 dma_apbperi_mac_pms_constrain_sram_world_1_pms_2
func (r *RegisterDmaapbperimacpmsconstrain1Type) GetDmaapbperimacpmsconstrainsramworld1pms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld1pms2Mask) >> RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld1pms2Shift)
}

// SetDmaapbperimacpmsconstrainsramworld1pms2 dma_apbperi_mac_pms_constrain_sram_world_1_pms_2
func (r *RegisterDmaapbperimacpmsconstrain1Type) SetDmaapbperimacpmsconstrainsramworld1pms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld1pms2Mask)|(uint32(value)<<RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld1pms2Shift))
}

const (
	RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld1pms3Shift = 18
	RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld1pms3Mask  = 0xc0000
)

// GetDmaapbperimacpmsconstrainsramworld1pms3 dma_apbperi_mac_pms_constrain_sram_world_1_pms_3
func (r *RegisterDmaapbperimacpmsconstrain1Type) GetDmaapbperimacpmsconstrainsramworld1pms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld1pms3Mask) >> RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld1pms3Shift)
}

// SetDmaapbperimacpmsconstrainsramworld1pms3 dma_apbperi_mac_pms_constrain_sram_world_1_pms_3
func (r *RegisterDmaapbperimacpmsconstrain1Type) SetDmaapbperimacpmsconstrainsramworld1pms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld1pms3Mask)|(uint32(value)<<RegisterDmaapbperimacpmsconstrain1FieldDmaapbperimacpmsconstrainsramworld1pms3Shift))
}

// RegisterDmaapbperibackuppmsconstrain0Type SENSITIVE_DMA_APBPERI_BACKUP_PMS_CONSTRAIN_0_REG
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

// GetDmaapbperibackuppmsconstrainlock dma_apbperi_backup_pms_constrain_lock
func (r *RegisterDmaapbperibackuppmsconstrain0Type) GetDmaapbperibackuppmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperibackuppmsconstrain0FieldDmaapbperibackuppmsconstrainlockMask) != 0
}

// SetDmaapbperibackuppmsconstrainlock dma_apbperi_backup_pms_constrain_lock
func (r *RegisterDmaapbperibackuppmsconstrain0Type) SetDmaapbperibackuppmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbperibackuppmsconstrain0FieldDmaapbperibackuppmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperibackuppmsconstrain0FieldDmaapbperibackuppmsconstrainlockMask)
	}
}

// RegisterDmaapbperibackuppmsconstrain1Type SENSITIVE_DMA_APBPERI_BACKUP_PMS_CONSTRAIN_1_REG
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
	RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld0pms0Shift = 0
	RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld0pms0Mask  = 0x3
)

// GetDmaapbperibackuppmsconstrainsramworld0pms0 dma_apbperi_backup_pms_constrain_sram_world_0_pms_0
func (r *RegisterDmaapbperibackuppmsconstrain1Type) GetDmaapbperibackuppmsconstrainsramworld0pms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld0pms0Mask) >> RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld0pms0Shift)
}

// SetDmaapbperibackuppmsconstrainsramworld0pms0 dma_apbperi_backup_pms_constrain_sram_world_0_pms_0
func (r *RegisterDmaapbperibackuppmsconstrain1Type) SetDmaapbperibackuppmsconstrainsramworld0pms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld0pms0Mask)|(uint32(value)<<RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld0pms0Shift))
}

const (
	RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld0pms1Shift = 2
	RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld0pms1Mask  = 0xc
)

// GetDmaapbperibackuppmsconstrainsramworld0pms1 dma_apbperi_backup_pms_constrain_sram_world_0_pms_1
func (r *RegisterDmaapbperibackuppmsconstrain1Type) GetDmaapbperibackuppmsconstrainsramworld0pms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld0pms1Mask) >> RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld0pms1Shift)
}

// SetDmaapbperibackuppmsconstrainsramworld0pms1 dma_apbperi_backup_pms_constrain_sram_world_0_pms_1
func (r *RegisterDmaapbperibackuppmsconstrain1Type) SetDmaapbperibackuppmsconstrainsramworld0pms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld0pms1Mask)|(uint32(value)<<RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld0pms1Shift))
}

const (
	RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld0pms2Shift = 4
	RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld0pms2Mask  = 0x30
)

// GetDmaapbperibackuppmsconstrainsramworld0pms2 dma_apbperi_backup_pms_constrain_sram_world_0_pms_2
func (r *RegisterDmaapbperibackuppmsconstrain1Type) GetDmaapbperibackuppmsconstrainsramworld0pms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld0pms2Mask) >> RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld0pms2Shift)
}

// SetDmaapbperibackuppmsconstrainsramworld0pms2 dma_apbperi_backup_pms_constrain_sram_world_0_pms_2
func (r *RegisterDmaapbperibackuppmsconstrain1Type) SetDmaapbperibackuppmsconstrainsramworld0pms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld0pms2Mask)|(uint32(value)<<RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld0pms2Shift))
}

const (
	RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld0pms3Shift = 6
	RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld0pms3Mask  = 0xc0
)

// GetDmaapbperibackuppmsconstrainsramworld0pms3 dma_apbperi_backup_pms_constrain_sram_world_0_pms_3
func (r *RegisterDmaapbperibackuppmsconstrain1Type) GetDmaapbperibackuppmsconstrainsramworld0pms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld0pms3Mask) >> RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld0pms3Shift)
}

// SetDmaapbperibackuppmsconstrainsramworld0pms3 dma_apbperi_backup_pms_constrain_sram_world_0_pms_3
func (r *RegisterDmaapbperibackuppmsconstrain1Type) SetDmaapbperibackuppmsconstrainsramworld0pms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld0pms3Mask)|(uint32(value)<<RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld0pms3Shift))
}

const (
	RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld1pms0Shift = 12
	RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld1pms0Mask  = 0x3000
)

// GetDmaapbperibackuppmsconstrainsramworld1pms0 dma_apbperi_backup_pms_constrain_sram_world_1_pms_0
func (r *RegisterDmaapbperibackuppmsconstrain1Type) GetDmaapbperibackuppmsconstrainsramworld1pms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld1pms0Mask) >> RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld1pms0Shift)
}

// SetDmaapbperibackuppmsconstrainsramworld1pms0 dma_apbperi_backup_pms_constrain_sram_world_1_pms_0
func (r *RegisterDmaapbperibackuppmsconstrain1Type) SetDmaapbperibackuppmsconstrainsramworld1pms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld1pms0Mask)|(uint32(value)<<RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld1pms0Shift))
}

const (
	RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld1pms1Shift = 14
	RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld1pms1Mask  = 0xc000
)

// GetDmaapbperibackuppmsconstrainsramworld1pms1 dma_apbperi_backup_pms_constrain_sram_world_1_pms_1
func (r *RegisterDmaapbperibackuppmsconstrain1Type) GetDmaapbperibackuppmsconstrainsramworld1pms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld1pms1Mask) >> RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld1pms1Shift)
}

// SetDmaapbperibackuppmsconstrainsramworld1pms1 dma_apbperi_backup_pms_constrain_sram_world_1_pms_1
func (r *RegisterDmaapbperibackuppmsconstrain1Type) SetDmaapbperibackuppmsconstrainsramworld1pms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld1pms1Mask)|(uint32(value)<<RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld1pms1Shift))
}

const (
	RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld1pms2Shift = 16
	RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld1pms2Mask  = 0x30000
)

// GetDmaapbperibackuppmsconstrainsramworld1pms2 dma_apbperi_backup_pms_constrain_sram_world_1_pms_2
func (r *RegisterDmaapbperibackuppmsconstrain1Type) GetDmaapbperibackuppmsconstrainsramworld1pms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld1pms2Mask) >> RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld1pms2Shift)
}

// SetDmaapbperibackuppmsconstrainsramworld1pms2 dma_apbperi_backup_pms_constrain_sram_world_1_pms_2
func (r *RegisterDmaapbperibackuppmsconstrain1Type) SetDmaapbperibackuppmsconstrainsramworld1pms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld1pms2Mask)|(uint32(value)<<RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld1pms2Shift))
}

const (
	RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld1pms3Shift = 18
	RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld1pms3Mask  = 0xc0000
)

// GetDmaapbperibackuppmsconstrainsramworld1pms3 dma_apbperi_backup_pms_constrain_sram_world_1_pms_3
func (r *RegisterDmaapbperibackuppmsconstrain1Type) GetDmaapbperibackuppmsconstrainsramworld1pms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld1pms3Mask) >> RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld1pms3Shift)
}

// SetDmaapbperibackuppmsconstrainsramworld1pms3 dma_apbperi_backup_pms_constrain_sram_world_1_pms_3
func (r *RegisterDmaapbperibackuppmsconstrain1Type) SetDmaapbperibackuppmsconstrainsramworld1pms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld1pms3Mask)|(uint32(value)<<RegisterDmaapbperibackuppmsconstrain1FieldDmaapbperibackuppmsconstrainsramworld1pms3Shift))
}

// RegisterDmaapbperilcpmsconstrain0Type SENSITIVE_DMA_APBPERI_LC_PMS_CONSTRAIN_0_REG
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

// GetDmaapbperilcpmsconstrainlock dma_apbperi_lc_pms_constrain_lock
func (r *RegisterDmaapbperilcpmsconstrain0Type) GetDmaapbperilcpmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperilcpmsconstrain0FieldDmaapbperilcpmsconstrainlockMask) != 0
}

// SetDmaapbperilcpmsconstrainlock dma_apbperi_lc_pms_constrain_lock
func (r *RegisterDmaapbperilcpmsconstrain0Type) SetDmaapbperilcpmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbperilcpmsconstrain0FieldDmaapbperilcpmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperilcpmsconstrain0FieldDmaapbperilcpmsconstrainlockMask)
	}
}

// RegisterDmaapbperilcpmsconstrain1Type SENSITIVE_DMA_APBPERI_LC_PMS_CONSTRAIN_1_REG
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
	RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld0pms0Shift = 0
	RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld0pms0Mask  = 0x3
)

// GetDmaapbperilcpmsconstrainsramworld0pms0 dma_apbperi_lc_pms_constrain_sram_world_0_pms_0
func (r *RegisterDmaapbperilcpmsconstrain1Type) GetDmaapbperilcpmsconstrainsramworld0pms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld0pms0Mask) >> RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld0pms0Shift)
}

// SetDmaapbperilcpmsconstrainsramworld0pms0 dma_apbperi_lc_pms_constrain_sram_world_0_pms_0
func (r *RegisterDmaapbperilcpmsconstrain1Type) SetDmaapbperilcpmsconstrainsramworld0pms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld0pms0Mask)|(uint32(value)<<RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld0pms0Shift))
}

const (
	RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld0pms1Shift = 2
	RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld0pms1Mask  = 0xc
)

// GetDmaapbperilcpmsconstrainsramworld0pms1 dma_apbperi_lc_pms_constrain_sram_world_0_pms_1
func (r *RegisterDmaapbperilcpmsconstrain1Type) GetDmaapbperilcpmsconstrainsramworld0pms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld0pms1Mask) >> RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld0pms1Shift)
}

// SetDmaapbperilcpmsconstrainsramworld0pms1 dma_apbperi_lc_pms_constrain_sram_world_0_pms_1
func (r *RegisterDmaapbperilcpmsconstrain1Type) SetDmaapbperilcpmsconstrainsramworld0pms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld0pms1Mask)|(uint32(value)<<RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld0pms1Shift))
}

const (
	RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld0pms2Shift = 4
	RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld0pms2Mask  = 0x30
)

// GetDmaapbperilcpmsconstrainsramworld0pms2 dma_apbperi_lc_pms_constrain_sram_world_0_pms_2
func (r *RegisterDmaapbperilcpmsconstrain1Type) GetDmaapbperilcpmsconstrainsramworld0pms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld0pms2Mask) >> RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld0pms2Shift)
}

// SetDmaapbperilcpmsconstrainsramworld0pms2 dma_apbperi_lc_pms_constrain_sram_world_0_pms_2
func (r *RegisterDmaapbperilcpmsconstrain1Type) SetDmaapbperilcpmsconstrainsramworld0pms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld0pms2Mask)|(uint32(value)<<RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld0pms2Shift))
}

const (
	RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld0pms3Shift = 6
	RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld0pms3Mask  = 0xc0
)

// GetDmaapbperilcpmsconstrainsramworld0pms3 dma_apbperi_lc_pms_constrain_sram_world_0_pms_3
func (r *RegisterDmaapbperilcpmsconstrain1Type) GetDmaapbperilcpmsconstrainsramworld0pms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld0pms3Mask) >> RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld0pms3Shift)
}

// SetDmaapbperilcpmsconstrainsramworld0pms3 dma_apbperi_lc_pms_constrain_sram_world_0_pms_3
func (r *RegisterDmaapbperilcpmsconstrain1Type) SetDmaapbperilcpmsconstrainsramworld0pms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld0pms3Mask)|(uint32(value)<<RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld0pms3Shift))
}

const (
	RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld1pms0Shift = 12
	RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld1pms0Mask  = 0x3000
)

// GetDmaapbperilcpmsconstrainsramworld1pms0 dma_apbperi_lc_pms_constrain_sram_world_1_pms_0
func (r *RegisterDmaapbperilcpmsconstrain1Type) GetDmaapbperilcpmsconstrainsramworld1pms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld1pms0Mask) >> RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld1pms0Shift)
}

// SetDmaapbperilcpmsconstrainsramworld1pms0 dma_apbperi_lc_pms_constrain_sram_world_1_pms_0
func (r *RegisterDmaapbperilcpmsconstrain1Type) SetDmaapbperilcpmsconstrainsramworld1pms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld1pms0Mask)|(uint32(value)<<RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld1pms0Shift))
}

const (
	RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld1pms1Shift = 14
	RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld1pms1Mask  = 0xc000
)

// GetDmaapbperilcpmsconstrainsramworld1pms1 dma_apbperi_lc_pms_constrain_sram_world_1_pms_1
func (r *RegisterDmaapbperilcpmsconstrain1Type) GetDmaapbperilcpmsconstrainsramworld1pms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld1pms1Mask) >> RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld1pms1Shift)
}

// SetDmaapbperilcpmsconstrainsramworld1pms1 dma_apbperi_lc_pms_constrain_sram_world_1_pms_1
func (r *RegisterDmaapbperilcpmsconstrain1Type) SetDmaapbperilcpmsconstrainsramworld1pms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld1pms1Mask)|(uint32(value)<<RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld1pms1Shift))
}

const (
	RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld1pms2Shift = 16
	RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld1pms2Mask  = 0x30000
)

// GetDmaapbperilcpmsconstrainsramworld1pms2 dma_apbperi_lc_pms_constrain_sram_world_1_pms_2
func (r *RegisterDmaapbperilcpmsconstrain1Type) GetDmaapbperilcpmsconstrainsramworld1pms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld1pms2Mask) >> RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld1pms2Shift)
}

// SetDmaapbperilcpmsconstrainsramworld1pms2 dma_apbperi_lc_pms_constrain_sram_world_1_pms_2
func (r *RegisterDmaapbperilcpmsconstrain1Type) SetDmaapbperilcpmsconstrainsramworld1pms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld1pms2Mask)|(uint32(value)<<RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld1pms2Shift))
}

const (
	RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld1pms3Shift = 18
	RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld1pms3Mask  = 0xc0000
)

// GetDmaapbperilcpmsconstrainsramworld1pms3 dma_apbperi_lc_pms_constrain_sram_world_1_pms_3
func (r *RegisterDmaapbperilcpmsconstrain1Type) GetDmaapbperilcpmsconstrainsramworld1pms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld1pms3Mask) >> RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld1pms3Shift)
}

// SetDmaapbperilcpmsconstrainsramworld1pms3 dma_apbperi_lc_pms_constrain_sram_world_1_pms_3
func (r *RegisterDmaapbperilcpmsconstrain1Type) SetDmaapbperilcpmsconstrainsramworld1pms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld1pms3Mask)|(uint32(value)<<RegisterDmaapbperilcpmsconstrain1FieldDmaapbperilcpmsconstrainsramworld1pms3Shift))
}

// RegisterDmaapbperiaespmsconstrain0Type SENSITIVE_DMA_APBPERI_AES_PMS_CONSTRAIN_0_REG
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

// GetDmaapbperiaespmsconstrainlock dma_apbperi_aes_pms_constrain_lock
func (r *RegisterDmaapbperiaespmsconstrain0Type) GetDmaapbperiaespmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiaespmsconstrain0FieldDmaapbperiaespmsconstrainlockMask) != 0
}

// SetDmaapbperiaespmsconstrainlock dma_apbperi_aes_pms_constrain_lock
func (r *RegisterDmaapbperiaespmsconstrain0Type) SetDmaapbperiaespmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbperiaespmsconstrain0FieldDmaapbperiaespmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiaespmsconstrain0FieldDmaapbperiaespmsconstrainlockMask)
	}
}

// RegisterDmaapbperiaespmsconstrain1Type SENSITIVE_DMA_APBPERI_AES_PMS_CONSTRAIN_1_REG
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
	RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld0pms0Shift = 0
	RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld0pms0Mask  = 0x3
)

// GetDmaapbperiaespmsconstrainsramworld0pms0 dma_apbperi_aes_pms_constrain_sram_world_0_pms_0
func (r *RegisterDmaapbperiaespmsconstrain1Type) GetDmaapbperiaespmsconstrainsramworld0pms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld0pms0Mask) >> RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld0pms0Shift)
}

// SetDmaapbperiaespmsconstrainsramworld0pms0 dma_apbperi_aes_pms_constrain_sram_world_0_pms_0
func (r *RegisterDmaapbperiaespmsconstrain1Type) SetDmaapbperiaespmsconstrainsramworld0pms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld0pms0Mask)|(uint32(value)<<RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld0pms0Shift))
}

const (
	RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld0pms1Shift = 2
	RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld0pms1Mask  = 0xc
)

// GetDmaapbperiaespmsconstrainsramworld0pms1 dma_apbperi_aes_pms_constrain_sram_world_0_pms_1
func (r *RegisterDmaapbperiaespmsconstrain1Type) GetDmaapbperiaespmsconstrainsramworld0pms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld0pms1Mask) >> RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld0pms1Shift)
}

// SetDmaapbperiaespmsconstrainsramworld0pms1 dma_apbperi_aes_pms_constrain_sram_world_0_pms_1
func (r *RegisterDmaapbperiaespmsconstrain1Type) SetDmaapbperiaespmsconstrainsramworld0pms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld0pms1Mask)|(uint32(value)<<RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld0pms1Shift))
}

const (
	RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld0pms2Shift = 4
	RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld0pms2Mask  = 0x30
)

// GetDmaapbperiaespmsconstrainsramworld0pms2 dma_apbperi_aes_pms_constrain_sram_world_0_pms_2
func (r *RegisterDmaapbperiaespmsconstrain1Type) GetDmaapbperiaespmsconstrainsramworld0pms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld0pms2Mask) >> RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld0pms2Shift)
}

// SetDmaapbperiaespmsconstrainsramworld0pms2 dma_apbperi_aes_pms_constrain_sram_world_0_pms_2
func (r *RegisterDmaapbperiaespmsconstrain1Type) SetDmaapbperiaespmsconstrainsramworld0pms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld0pms2Mask)|(uint32(value)<<RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld0pms2Shift))
}

const (
	RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld0pms3Shift = 6
	RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld0pms3Mask  = 0xc0
)

// GetDmaapbperiaespmsconstrainsramworld0pms3 dma_apbperi_aes_pms_constrain_sram_world_0_pms_3
func (r *RegisterDmaapbperiaespmsconstrain1Type) GetDmaapbperiaespmsconstrainsramworld0pms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld0pms3Mask) >> RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld0pms3Shift)
}

// SetDmaapbperiaespmsconstrainsramworld0pms3 dma_apbperi_aes_pms_constrain_sram_world_0_pms_3
func (r *RegisterDmaapbperiaespmsconstrain1Type) SetDmaapbperiaespmsconstrainsramworld0pms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld0pms3Mask)|(uint32(value)<<RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld0pms3Shift))
}

const (
	RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld1pms0Shift = 12
	RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld1pms0Mask  = 0x3000
)

// GetDmaapbperiaespmsconstrainsramworld1pms0 dma_apbperi_aes_pms_constrain_sram_world_1_pms_0
func (r *RegisterDmaapbperiaespmsconstrain1Type) GetDmaapbperiaespmsconstrainsramworld1pms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld1pms0Mask) >> RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld1pms0Shift)
}

// SetDmaapbperiaespmsconstrainsramworld1pms0 dma_apbperi_aes_pms_constrain_sram_world_1_pms_0
func (r *RegisterDmaapbperiaespmsconstrain1Type) SetDmaapbperiaespmsconstrainsramworld1pms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld1pms0Mask)|(uint32(value)<<RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld1pms0Shift))
}

const (
	RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld1pms1Shift = 14
	RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld1pms1Mask  = 0xc000
)

// GetDmaapbperiaespmsconstrainsramworld1pms1 dma_apbperi_aes_pms_constrain_sram_world_1_pms_1
func (r *RegisterDmaapbperiaespmsconstrain1Type) GetDmaapbperiaespmsconstrainsramworld1pms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld1pms1Mask) >> RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld1pms1Shift)
}

// SetDmaapbperiaespmsconstrainsramworld1pms1 dma_apbperi_aes_pms_constrain_sram_world_1_pms_1
func (r *RegisterDmaapbperiaespmsconstrain1Type) SetDmaapbperiaespmsconstrainsramworld1pms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld1pms1Mask)|(uint32(value)<<RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld1pms1Shift))
}

const (
	RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld1pms2Shift = 16
	RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld1pms2Mask  = 0x30000
)

// GetDmaapbperiaespmsconstrainsramworld1pms2 dma_apbperi_aes_pms_constrain_sram_world_1_pms_2
func (r *RegisterDmaapbperiaespmsconstrain1Type) GetDmaapbperiaespmsconstrainsramworld1pms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld1pms2Mask) >> RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld1pms2Shift)
}

// SetDmaapbperiaespmsconstrainsramworld1pms2 dma_apbperi_aes_pms_constrain_sram_world_1_pms_2
func (r *RegisterDmaapbperiaespmsconstrain1Type) SetDmaapbperiaespmsconstrainsramworld1pms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld1pms2Mask)|(uint32(value)<<RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld1pms2Shift))
}

const (
	RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld1pms3Shift = 18
	RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld1pms3Mask  = 0xc0000
)

// GetDmaapbperiaespmsconstrainsramworld1pms3 dma_apbperi_aes_pms_constrain_sram_world_1_pms_3
func (r *RegisterDmaapbperiaespmsconstrain1Type) GetDmaapbperiaespmsconstrainsramworld1pms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld1pms3Mask) >> RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld1pms3Shift)
}

// SetDmaapbperiaespmsconstrainsramworld1pms3 dma_apbperi_aes_pms_constrain_sram_world_1_pms_3
func (r *RegisterDmaapbperiaespmsconstrain1Type) SetDmaapbperiaespmsconstrainsramworld1pms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld1pms3Mask)|(uint32(value)<<RegisterDmaapbperiaespmsconstrain1FieldDmaapbperiaespmsconstrainsramworld1pms3Shift))
}

// RegisterDmaapbperishapmsconstrain0Type SENSITIVE_DMA_APBPERI_SHA_PMS_CONSTRAIN_0_REG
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

// GetDmaapbperishapmsconstrainlock dma_apbperi_sha_pms_constrain_lock
func (r *RegisterDmaapbperishapmsconstrain0Type) GetDmaapbperishapmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperishapmsconstrain0FieldDmaapbperishapmsconstrainlockMask) != 0
}

// SetDmaapbperishapmsconstrainlock dma_apbperi_sha_pms_constrain_lock
func (r *RegisterDmaapbperishapmsconstrain0Type) SetDmaapbperishapmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbperishapmsconstrain0FieldDmaapbperishapmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperishapmsconstrain0FieldDmaapbperishapmsconstrainlockMask)
	}
}

// RegisterDmaapbperishapmsconstrain1Type SENSITIVE_DMA_APBPERI_SHA_PMS_CONSTRAIN_1_REG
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
	RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld0pms0Shift = 0
	RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld0pms0Mask  = 0x3
)

// GetDmaapbperishapmsconstrainsramworld0pms0 dma_apbperi_sha_pms_constrain_sram_world_0_pms_0
func (r *RegisterDmaapbperishapmsconstrain1Type) GetDmaapbperishapmsconstrainsramworld0pms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld0pms0Mask) >> RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld0pms0Shift)
}

// SetDmaapbperishapmsconstrainsramworld0pms0 dma_apbperi_sha_pms_constrain_sram_world_0_pms_0
func (r *RegisterDmaapbperishapmsconstrain1Type) SetDmaapbperishapmsconstrainsramworld0pms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld0pms0Mask)|(uint32(value)<<RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld0pms0Shift))
}

const (
	RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld0pms1Shift = 2
	RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld0pms1Mask  = 0xc
)

// GetDmaapbperishapmsconstrainsramworld0pms1 dma_apbperi_sha_pms_constrain_sram_world_0_pms_1
func (r *RegisterDmaapbperishapmsconstrain1Type) GetDmaapbperishapmsconstrainsramworld0pms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld0pms1Mask) >> RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld0pms1Shift)
}

// SetDmaapbperishapmsconstrainsramworld0pms1 dma_apbperi_sha_pms_constrain_sram_world_0_pms_1
func (r *RegisterDmaapbperishapmsconstrain1Type) SetDmaapbperishapmsconstrainsramworld0pms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld0pms1Mask)|(uint32(value)<<RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld0pms1Shift))
}

const (
	RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld0pms2Shift = 4
	RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld0pms2Mask  = 0x30
)

// GetDmaapbperishapmsconstrainsramworld0pms2 dma_apbperi_sha_pms_constrain_sram_world_0_pms_2
func (r *RegisterDmaapbperishapmsconstrain1Type) GetDmaapbperishapmsconstrainsramworld0pms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld0pms2Mask) >> RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld0pms2Shift)
}

// SetDmaapbperishapmsconstrainsramworld0pms2 dma_apbperi_sha_pms_constrain_sram_world_0_pms_2
func (r *RegisterDmaapbperishapmsconstrain1Type) SetDmaapbperishapmsconstrainsramworld0pms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld0pms2Mask)|(uint32(value)<<RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld0pms2Shift))
}

const (
	RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld0pms3Shift = 6
	RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld0pms3Mask  = 0xc0
)

// GetDmaapbperishapmsconstrainsramworld0pms3 dma_apbperi_sha_pms_constrain_sram_world_0_pms_3
func (r *RegisterDmaapbperishapmsconstrain1Type) GetDmaapbperishapmsconstrainsramworld0pms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld0pms3Mask) >> RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld0pms3Shift)
}

// SetDmaapbperishapmsconstrainsramworld0pms3 dma_apbperi_sha_pms_constrain_sram_world_0_pms_3
func (r *RegisterDmaapbperishapmsconstrain1Type) SetDmaapbperishapmsconstrainsramworld0pms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld0pms3Mask)|(uint32(value)<<RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld0pms3Shift))
}

const (
	RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld1pms0Shift = 12
	RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld1pms0Mask  = 0x3000
)

// GetDmaapbperishapmsconstrainsramworld1pms0 dma_apbperi_sha_pms_constrain_sram_world_1_pms_0
func (r *RegisterDmaapbperishapmsconstrain1Type) GetDmaapbperishapmsconstrainsramworld1pms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld1pms0Mask) >> RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld1pms0Shift)
}

// SetDmaapbperishapmsconstrainsramworld1pms0 dma_apbperi_sha_pms_constrain_sram_world_1_pms_0
func (r *RegisterDmaapbperishapmsconstrain1Type) SetDmaapbperishapmsconstrainsramworld1pms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld1pms0Mask)|(uint32(value)<<RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld1pms0Shift))
}

const (
	RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld1pms1Shift = 14
	RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld1pms1Mask  = 0xc000
)

// GetDmaapbperishapmsconstrainsramworld1pms1 dma_apbperi_sha_pms_constrain_sram_world_1_pms_1
func (r *RegisterDmaapbperishapmsconstrain1Type) GetDmaapbperishapmsconstrainsramworld1pms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld1pms1Mask) >> RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld1pms1Shift)
}

// SetDmaapbperishapmsconstrainsramworld1pms1 dma_apbperi_sha_pms_constrain_sram_world_1_pms_1
func (r *RegisterDmaapbperishapmsconstrain1Type) SetDmaapbperishapmsconstrainsramworld1pms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld1pms1Mask)|(uint32(value)<<RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld1pms1Shift))
}

const (
	RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld1pms2Shift = 16
	RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld1pms2Mask  = 0x30000
)

// GetDmaapbperishapmsconstrainsramworld1pms2 dma_apbperi_sha_pms_constrain_sram_world_1_pms_2
func (r *RegisterDmaapbperishapmsconstrain1Type) GetDmaapbperishapmsconstrainsramworld1pms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld1pms2Mask) >> RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld1pms2Shift)
}

// SetDmaapbperishapmsconstrainsramworld1pms2 dma_apbperi_sha_pms_constrain_sram_world_1_pms_2
func (r *RegisterDmaapbperishapmsconstrain1Type) SetDmaapbperishapmsconstrainsramworld1pms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld1pms2Mask)|(uint32(value)<<RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld1pms2Shift))
}

const (
	RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld1pms3Shift = 18
	RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld1pms3Mask  = 0xc0000
)

// GetDmaapbperishapmsconstrainsramworld1pms3 dma_apbperi_sha_pms_constrain_sram_world_1_pms_3
func (r *RegisterDmaapbperishapmsconstrain1Type) GetDmaapbperishapmsconstrainsramworld1pms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld1pms3Mask) >> RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld1pms3Shift)
}

// SetDmaapbperishapmsconstrainsramworld1pms3 dma_apbperi_sha_pms_constrain_sram_world_1_pms_3
func (r *RegisterDmaapbperishapmsconstrain1Type) SetDmaapbperishapmsconstrainsramworld1pms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld1pms3Mask)|(uint32(value)<<RegisterDmaapbperishapmsconstrain1FieldDmaapbperishapmsconstrainsramworld1pms3Shift))
}

// RegisterDmaapbperiadcdacpmsconstrain0Type SENSITIVE_DMA_APBPERI_ADC_DAC_PMS_CONSTRAIN_0_REG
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

// GetDmaapbperiadcdacpmsconstrainlock dma_apbperi_adc_dac_pms_constrain_lock
func (r *RegisterDmaapbperiadcdacpmsconstrain0Type) GetDmaapbperiadcdacpmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiadcdacpmsconstrain0FieldDmaapbperiadcdacpmsconstrainlockMask) != 0
}

// SetDmaapbperiadcdacpmsconstrainlock dma_apbperi_adc_dac_pms_constrain_lock
func (r *RegisterDmaapbperiadcdacpmsconstrain0Type) SetDmaapbperiadcdacpmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbperiadcdacpmsconstrain0FieldDmaapbperiadcdacpmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiadcdacpmsconstrain0FieldDmaapbperiadcdacpmsconstrainlockMask)
	}
}

// RegisterDmaapbperiadcdacpmsconstrain1Type SENSITIVE_DMA_APBPERI_ADC_DAC_PMS_CONSTRAIN_1_REG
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
	RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld0pms0Shift = 0
	RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld0pms0Mask  = 0x3
)

// GetDmaapbperiadcdacpmsconstrainsramworld0pms0 dma_apbperi_adc_dac_pms_constrain_sram_world_0_pms_0
func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) GetDmaapbperiadcdacpmsconstrainsramworld0pms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld0pms0Mask) >> RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld0pms0Shift)
}

// SetDmaapbperiadcdacpmsconstrainsramworld0pms0 dma_apbperi_adc_dac_pms_constrain_sram_world_0_pms_0
func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) SetDmaapbperiadcdacpmsconstrainsramworld0pms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld0pms0Mask)|(uint32(value)<<RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld0pms0Shift))
}

const (
	RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld0pms1Shift = 2
	RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld0pms1Mask  = 0xc
)

// GetDmaapbperiadcdacpmsconstrainsramworld0pms1 dma_apbperi_adc_dac_pms_constrain_sram_world_0_pms_1
func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) GetDmaapbperiadcdacpmsconstrainsramworld0pms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld0pms1Mask) >> RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld0pms1Shift)
}

// SetDmaapbperiadcdacpmsconstrainsramworld0pms1 dma_apbperi_adc_dac_pms_constrain_sram_world_0_pms_1
func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) SetDmaapbperiadcdacpmsconstrainsramworld0pms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld0pms1Mask)|(uint32(value)<<RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld0pms1Shift))
}

const (
	RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld0pms2Shift = 4
	RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld0pms2Mask  = 0x30
)

// GetDmaapbperiadcdacpmsconstrainsramworld0pms2 dma_apbperi_adc_dac_pms_constrain_sram_world_0_pms_2
func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) GetDmaapbperiadcdacpmsconstrainsramworld0pms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld0pms2Mask) >> RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld0pms2Shift)
}

// SetDmaapbperiadcdacpmsconstrainsramworld0pms2 dma_apbperi_adc_dac_pms_constrain_sram_world_0_pms_2
func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) SetDmaapbperiadcdacpmsconstrainsramworld0pms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld0pms2Mask)|(uint32(value)<<RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld0pms2Shift))
}

const (
	RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld0pms3Shift = 6
	RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld0pms3Mask  = 0xc0
)

// GetDmaapbperiadcdacpmsconstrainsramworld0pms3 dma_apbperi_adc_dac_pms_constrain_sram_world_0_pms_3
func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) GetDmaapbperiadcdacpmsconstrainsramworld0pms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld0pms3Mask) >> RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld0pms3Shift)
}

// SetDmaapbperiadcdacpmsconstrainsramworld0pms3 dma_apbperi_adc_dac_pms_constrain_sram_world_0_pms_3
func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) SetDmaapbperiadcdacpmsconstrainsramworld0pms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld0pms3Mask)|(uint32(value)<<RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld0pms3Shift))
}

const (
	RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld1pms0Shift = 12
	RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld1pms0Mask  = 0x3000
)

// GetDmaapbperiadcdacpmsconstrainsramworld1pms0 dma_apbperi_adc_dac_pms_constrain_sram_world_1_pms_0
func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) GetDmaapbperiadcdacpmsconstrainsramworld1pms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld1pms0Mask) >> RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld1pms0Shift)
}

// SetDmaapbperiadcdacpmsconstrainsramworld1pms0 dma_apbperi_adc_dac_pms_constrain_sram_world_1_pms_0
func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) SetDmaapbperiadcdacpmsconstrainsramworld1pms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld1pms0Mask)|(uint32(value)<<RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld1pms0Shift))
}

const (
	RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld1pms1Shift = 14
	RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld1pms1Mask  = 0xc000
)

// GetDmaapbperiadcdacpmsconstrainsramworld1pms1 dma_apbperi_adc_dac_pms_constrain_sram_world_1_pms_1
func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) GetDmaapbperiadcdacpmsconstrainsramworld1pms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld1pms1Mask) >> RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld1pms1Shift)
}

// SetDmaapbperiadcdacpmsconstrainsramworld1pms1 dma_apbperi_adc_dac_pms_constrain_sram_world_1_pms_1
func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) SetDmaapbperiadcdacpmsconstrainsramworld1pms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld1pms1Mask)|(uint32(value)<<RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld1pms1Shift))
}

const (
	RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld1pms2Shift = 16
	RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld1pms2Mask  = 0x30000
)

// GetDmaapbperiadcdacpmsconstrainsramworld1pms2 dma_apbperi_adc_dac_pms_constrain_sram_world_1_pms_2
func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) GetDmaapbperiadcdacpmsconstrainsramworld1pms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld1pms2Mask) >> RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld1pms2Shift)
}

// SetDmaapbperiadcdacpmsconstrainsramworld1pms2 dma_apbperi_adc_dac_pms_constrain_sram_world_1_pms_2
func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) SetDmaapbperiadcdacpmsconstrainsramworld1pms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld1pms2Mask)|(uint32(value)<<RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld1pms2Shift))
}

const (
	RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld1pms3Shift = 18
	RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld1pms3Mask  = 0xc0000
)

// GetDmaapbperiadcdacpmsconstrainsramworld1pms3 dma_apbperi_adc_dac_pms_constrain_sram_world_1_pms_3
func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) GetDmaapbperiadcdacpmsconstrainsramworld1pms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld1pms3Mask) >> RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld1pms3Shift)
}

// SetDmaapbperiadcdacpmsconstrainsramworld1pms3 dma_apbperi_adc_dac_pms_constrain_sram_world_1_pms_3
func (r *RegisterDmaapbperiadcdacpmsconstrain1Type) SetDmaapbperiadcdacpmsconstrainsramworld1pms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld1pms3Mask)|(uint32(value)<<RegisterDmaapbperiadcdacpmsconstrain1FieldDmaapbperiadcdacpmsconstrainsramworld1pms3Shift))
}

// RegisterDmaapbperipmsmonitor0Type SENSITIVE_DMA_APBPERI_PMS_MONITOR_0_REG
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

// GetDmaapbperipmsmonitorlock dma_apbperi_pms_monitor_lock
func (r *RegisterDmaapbperipmsmonitor0Type) GetDmaapbperipmsmonitorlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperipmsmonitor0FieldDmaapbperipmsmonitorlockMask) != 0
}

// SetDmaapbperipmsmonitorlock dma_apbperi_pms_monitor_lock
func (r *RegisterDmaapbperipmsmonitor0Type) SetDmaapbperipmsmonitorlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbperipmsmonitor0FieldDmaapbperipmsmonitorlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperipmsmonitor0FieldDmaapbperipmsmonitorlockMask)
	}
}

// RegisterDmaapbperipmsmonitor1Type SENSITIVE_DMA_APBPERI_PMS_MONITOR_1_REG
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

// GetDmaapbperipmsmonitorviolateclr dma_apbperi_pms_monitor_violate_clr
func (r *RegisterDmaapbperipmsmonitor1Type) GetDmaapbperipmsmonitorviolateclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperipmsmonitor1FieldDmaapbperipmsmonitorviolateclrMask) != 0
}

// SetDmaapbperipmsmonitorviolateclr dma_apbperi_pms_monitor_violate_clr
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

// GetDmaapbperipmsmonitorviolateen dma_apbperi_pms_monitor_violate_en
func (r *RegisterDmaapbperipmsmonitor1Type) GetDmaapbperipmsmonitorviolateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperipmsmonitor1FieldDmaapbperipmsmonitorviolateenMask) != 0
}

// SetDmaapbperipmsmonitorviolateen dma_apbperi_pms_monitor_violate_en
func (r *RegisterDmaapbperipmsmonitor1Type) SetDmaapbperipmsmonitorviolateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmaapbperipmsmonitor1FieldDmaapbperipmsmonitorviolateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmaapbperipmsmonitor1FieldDmaapbperipmsmonitorviolateenMask)
	}
}

// RegisterDmaapbperipmsmonitor2Type SENSITIVE_DMA_APBPERI_PMS_MONITOR_2_REG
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

// GetDmaapbperipmsmonitorviolateintr dma_apbperi_pms_monitor_violate_intr
func (r *RegisterDmaapbperipmsmonitor2Type) GetDmaapbperipmsmonitorviolateintr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperipmsmonitor2FieldDmaapbperipmsmonitorviolateintrMask) != 0
}

const (
	RegisterDmaapbperipmsmonitor2FieldDmaapbperipmsmonitorviolatestatusworldShift = 1
	RegisterDmaapbperipmsmonitor2FieldDmaapbperipmsmonitorviolatestatusworldMask  = 0x6
)

// GetDmaapbperipmsmonitorviolatestatusworld dma_apbperi_pms_monitor_violate_status_world
func (r *RegisterDmaapbperipmsmonitor2Type) GetDmaapbperipmsmonitorviolatestatusworld() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperipmsmonitor2FieldDmaapbperipmsmonitorviolatestatusworldMask) >> RegisterDmaapbperipmsmonitor2FieldDmaapbperipmsmonitorviolatestatusworldShift)
}

const (
	RegisterDmaapbperipmsmonitor2FieldDmaapbperipmsmonitorviolatestatusaddrShift = 3
	RegisterDmaapbperipmsmonitor2FieldDmaapbperipmsmonitorviolatestatusaddrMask  = 0x7fffff8
)

// GetDmaapbperipmsmonitorviolatestatusaddr dma_apbperi_pms_monitor_violate_status_addr
func (r *RegisterDmaapbperipmsmonitor2Type) GetDmaapbperipmsmonitorviolatestatusaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperipmsmonitor2FieldDmaapbperipmsmonitorviolatestatusaddrMask) >> RegisterDmaapbperipmsmonitor2FieldDmaapbperipmsmonitorviolatestatusaddrShift)
}

// RegisterDmaapbperipmsmonitor3Type SENSITIVE_DMA_APBPERI_PMS_MONITOR_3_REG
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

// GetDmaapbperipmsmonitorviolatestatuswr dma_apbperi_pms_monitor_violate_status_wr
func (r *RegisterDmaapbperipmsmonitor3Type) GetDmaapbperipmsmonitorviolatestatuswr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperipmsmonitor3FieldDmaapbperipmsmonitorviolatestatuswrMask) != 0
}

const (
	RegisterDmaapbperipmsmonitor3FieldDmaapbperipmsmonitorviolatestatusbyteenShift = 1
	RegisterDmaapbperipmsmonitor3FieldDmaapbperipmsmonitorviolatestatusbyteenMask  = 0x1e
)

// GetDmaapbperipmsmonitorviolatestatusbyteen dma_apbperi_pms_monitor_violate_status_byteen
func (r *RegisterDmaapbperipmsmonitor3Type) GetDmaapbperipmsmonitorviolatestatusbyteen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmaapbperipmsmonitor3FieldDmaapbperipmsmonitorviolatestatusbyteenMask) >> RegisterDmaapbperipmsmonitor3FieldDmaapbperipmsmonitorviolatestatusbyteenShift)
}

// RegisterCorexiram0dram0dmasplitlineconstrain0Type SENSITIVE_CORE_X_IRAM0_DRAM0_DMA_SPLIT_LINE_CONSTRAIN_0_REG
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

// GetCorexiram0dram0dmasplitlineconstrainlock core_x_iram0_dram0_dma_split_line_constrain_lock
func (r *RegisterCorexiram0dram0dmasplitlineconstrain0Type) GetCorexiram0dram0dmasplitlineconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain0FieldCorexiram0dram0dmasplitlineconstrainlockMask) != 0
}

// SetCorexiram0dram0dmasplitlineconstrainlock core_x_iram0_dram0_dma_split_line_constrain_lock
func (r *RegisterCorexiram0dram0dmasplitlineconstrain0Type) SetCorexiram0dram0dmasplitlineconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCorexiram0dram0dmasplitlineconstrain0FieldCorexiram0dram0dmasplitlineconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain0FieldCorexiram0dram0dmasplitlineconstrainlockMask)
	}
}

// RegisterCorexiram0dram0dmasplitlineconstrain1Type SENSITIVE_CORE_X_IRAM0_DRAM0_DMA_SPLIT_LINE_CONSTRAIN_1_REG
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

// GetCorexiram0dram0dmasramcategory0 core_x_iram0_dram0_dma_sram_category_0
func (r *RegisterCorexiram0dram0dmasplitlineconstrain1Type) GetCorexiram0dram0dmasramcategory0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory0Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory0Shift)
}

// SetCorexiram0dram0dmasramcategory0 core_x_iram0_dram0_dma_sram_category_0
func (r *RegisterCorexiram0dram0dmasplitlineconstrain1Type) SetCorexiram0dram0dmasramcategory0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory0Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory0Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory1Shift = 2
	RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory1Mask  = 0xc
)

// GetCorexiram0dram0dmasramcategory1 core_x_iram0_dram0_dma_sram_category_1
func (r *RegisterCorexiram0dram0dmasplitlineconstrain1Type) GetCorexiram0dram0dmasramcategory1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory1Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory1Shift)
}

// SetCorexiram0dram0dmasramcategory1 core_x_iram0_dram0_dma_sram_category_1
func (r *RegisterCorexiram0dram0dmasplitlineconstrain1Type) SetCorexiram0dram0dmasramcategory1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory1Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory1Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory2Shift = 4
	RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory2Mask  = 0x30
)

// GetCorexiram0dram0dmasramcategory2 core_x_iram0_dram0_dma_sram_category_2
func (r *RegisterCorexiram0dram0dmasplitlineconstrain1Type) GetCorexiram0dram0dmasramcategory2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory2Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory2Shift)
}

// SetCorexiram0dram0dmasramcategory2 core_x_iram0_dram0_dma_sram_category_2
func (r *RegisterCorexiram0dram0dmasplitlineconstrain1Type) SetCorexiram0dram0dmasramcategory2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory2Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramcategory2Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramsplitaddrShift = 14
	RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramsplitaddrMask  = 0x3fc000
)

// GetCorexiram0dram0dmasramsplitaddr core_x_iram0_dram0_dma_sram_splitaddr
func (r *RegisterCorexiram0dram0dmasplitlineconstrain1Type) GetCorexiram0dram0dmasramsplitaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramsplitaddrMask) >> RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramsplitaddrShift)
}

// SetCorexiram0dram0dmasramsplitaddr core_x_iram0_dram0_dma_sram_splitaddr
func (r *RegisterCorexiram0dram0dmasplitlineconstrain1Type) SetCorexiram0dram0dmasramsplitaddr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramsplitaddrMask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain1FieldCorexiram0dram0dmasramsplitaddrShift))
}

// RegisterCorexiram0dram0dmasplitlineconstrain2Type SENSITIVE_CORE_X_IRAM0_DRAM0_DMA_SPLIT_LINE_CONSTRAIN_2_REG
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

// GetCorexiram0sramline0category0 core_x_iram0_sram_line_0_category_0
func (r *RegisterCorexiram0dram0dmasplitlineconstrain2Type) GetCorexiram0sramline0category0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category0Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category0Shift)
}

// SetCorexiram0sramline0category0 core_x_iram0_sram_line_0_category_0
func (r *RegisterCorexiram0dram0dmasplitlineconstrain2Type) SetCorexiram0sramline0category0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category0Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category0Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category1Shift = 2
	RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category1Mask  = 0xc
)

// GetCorexiram0sramline0category1 core_x_iram0_sram_line_0_category_1
func (r *RegisterCorexiram0dram0dmasplitlineconstrain2Type) GetCorexiram0sramline0category1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category1Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category1Shift)
}

// SetCorexiram0sramline0category1 core_x_iram0_sram_line_0_category_1
func (r *RegisterCorexiram0dram0dmasplitlineconstrain2Type) SetCorexiram0sramline0category1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category1Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category1Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category2Shift = 4
	RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category2Mask  = 0x30
)

// GetCorexiram0sramline0category2 core_x_iram0_sram_line_0_category_2
func (r *RegisterCorexiram0dram0dmasplitlineconstrain2Type) GetCorexiram0sramline0category2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category2Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category2Shift)
}

// SetCorexiram0sramline0category2 core_x_iram0_sram_line_0_category_2
func (r *RegisterCorexiram0dram0dmasplitlineconstrain2Type) SetCorexiram0sramline0category2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category2Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0category2Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0splitaddrShift = 14
	RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0splitaddrMask  = 0x3fc000
)

// GetCorexiram0sramline0splitaddr core_x_iram0_sram_line_0_splitaddr
func (r *RegisterCorexiram0dram0dmasplitlineconstrain2Type) GetCorexiram0sramline0splitaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0splitaddrMask) >> RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0splitaddrShift)
}

// SetCorexiram0sramline0splitaddr core_x_iram0_sram_line_0_splitaddr
func (r *RegisterCorexiram0dram0dmasplitlineconstrain2Type) SetCorexiram0sramline0splitaddr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0splitaddrMask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain2FieldCorexiram0sramline0splitaddrShift))
}

// RegisterCorexiram0dram0dmasplitlineconstrain3Type SENSITIVE_CORE_X_IRAM0_DRAM0_DMA_SPLIT_LINE_CONSTRAIN_3_REG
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

// GetCorexiram0sramline1category0 core_x_iram0_sram_line_1_category_0
func (r *RegisterCorexiram0dram0dmasplitlineconstrain3Type) GetCorexiram0sramline1category0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category0Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category0Shift)
}

// SetCorexiram0sramline1category0 core_x_iram0_sram_line_1_category_0
func (r *RegisterCorexiram0dram0dmasplitlineconstrain3Type) SetCorexiram0sramline1category0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category0Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category0Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category1Shift = 2
	RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category1Mask  = 0xc
)

// GetCorexiram0sramline1category1 core_x_iram0_sram_line_1_category_1
func (r *RegisterCorexiram0dram0dmasplitlineconstrain3Type) GetCorexiram0sramline1category1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category1Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category1Shift)
}

// SetCorexiram0sramline1category1 core_x_iram0_sram_line_1_category_1
func (r *RegisterCorexiram0dram0dmasplitlineconstrain3Type) SetCorexiram0sramline1category1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category1Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category1Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category2Shift = 4
	RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category2Mask  = 0x30
)

// GetCorexiram0sramline1category2 core_x_iram0_sram_line_1_category_2
func (r *RegisterCorexiram0dram0dmasplitlineconstrain3Type) GetCorexiram0sramline1category2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category2Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category2Shift)
}

// SetCorexiram0sramline1category2 core_x_iram0_sram_line_1_category_2
func (r *RegisterCorexiram0dram0dmasplitlineconstrain3Type) SetCorexiram0sramline1category2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category2Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1category2Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1splitaddrShift = 14
	RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1splitaddrMask  = 0x3fc000
)

// GetCorexiram0sramline1splitaddr core_x_iram0_sram_line_1_splitaddr
func (r *RegisterCorexiram0dram0dmasplitlineconstrain3Type) GetCorexiram0sramline1splitaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1splitaddrMask) >> RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1splitaddrShift)
}

// SetCorexiram0sramline1splitaddr core_x_iram0_sram_line_1_splitaddr
func (r *RegisterCorexiram0dram0dmasplitlineconstrain3Type) SetCorexiram0sramline1splitaddr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1splitaddrMask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain3FieldCorexiram0sramline1splitaddrShift))
}

// RegisterCorexiram0dram0dmasplitlineconstrain4Type SENSITIVE_CORE_X_IRAM0_DRAM0_DMA_SPLIT_LINE_CONSTRAIN_4_REG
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

// GetCorexdram0dmasramline0category0 core_x_dram0_dma_sram_line_0_category_0
func (r *RegisterCorexiram0dram0dmasplitlineconstrain4Type) GetCorexdram0dmasramline0category0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category0Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category0Shift)
}

// SetCorexdram0dmasramline0category0 core_x_dram0_dma_sram_line_0_category_0
func (r *RegisterCorexiram0dram0dmasplitlineconstrain4Type) SetCorexdram0dmasramline0category0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category0Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category0Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category1Shift = 2
	RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category1Mask  = 0xc
)

// GetCorexdram0dmasramline0category1 core_x_dram0_dma_sram_line_0_category_1
func (r *RegisterCorexiram0dram0dmasplitlineconstrain4Type) GetCorexdram0dmasramline0category1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category1Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category1Shift)
}

// SetCorexdram0dmasramline0category1 core_x_dram0_dma_sram_line_0_category_1
func (r *RegisterCorexiram0dram0dmasplitlineconstrain4Type) SetCorexdram0dmasramline0category1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category1Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category1Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category2Shift = 4
	RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category2Mask  = 0x30
)

// GetCorexdram0dmasramline0category2 core_x_dram0_dma_sram_line_0_category_2
func (r *RegisterCorexiram0dram0dmasplitlineconstrain4Type) GetCorexdram0dmasramline0category2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category2Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category2Shift)
}

// SetCorexdram0dmasramline0category2 core_x_dram0_dma_sram_line_0_category_2
func (r *RegisterCorexiram0dram0dmasplitlineconstrain4Type) SetCorexdram0dmasramline0category2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category2Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0category2Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0splitaddrShift = 14
	RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0splitaddrMask  = 0x3fc000
)

// GetCorexdram0dmasramline0splitaddr core_x_dram0_dma_sram_line_0_splitaddr
func (r *RegisterCorexiram0dram0dmasplitlineconstrain4Type) GetCorexdram0dmasramline0splitaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0splitaddrMask) >> RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0splitaddrShift)
}

// SetCorexdram0dmasramline0splitaddr core_x_dram0_dma_sram_line_0_splitaddr
func (r *RegisterCorexiram0dram0dmasplitlineconstrain4Type) SetCorexdram0dmasramline0splitaddr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0splitaddrMask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain4FieldCorexdram0dmasramline0splitaddrShift))
}

// RegisterCorexiram0dram0dmasplitlineconstrain5Type SENSITIVE_CORE_X_IRAM0_DRAM0_DMA_SPLIT_LINE_CONSTRAIN_5_REG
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

// GetCorexdram0dmasramline1category0 core_x_dram0_dma_sram_line_1_category_0
func (r *RegisterCorexiram0dram0dmasplitlineconstrain5Type) GetCorexdram0dmasramline1category0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category0Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category0Shift)
}

// SetCorexdram0dmasramline1category0 core_x_dram0_dma_sram_line_1_category_0
func (r *RegisterCorexiram0dram0dmasplitlineconstrain5Type) SetCorexdram0dmasramline1category0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category0Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category0Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category1Shift = 2
	RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category1Mask  = 0xc
)

// GetCorexdram0dmasramline1category1 core_x_dram0_dma_sram_line_1_category_1
func (r *RegisterCorexiram0dram0dmasplitlineconstrain5Type) GetCorexdram0dmasramline1category1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category1Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category1Shift)
}

// SetCorexdram0dmasramline1category1 core_x_dram0_dma_sram_line_1_category_1
func (r *RegisterCorexiram0dram0dmasplitlineconstrain5Type) SetCorexdram0dmasramline1category1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category1Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category1Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category2Shift = 4
	RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category2Mask  = 0x30
)

// GetCorexdram0dmasramline1category2 core_x_dram0_dma_sram_line_1_category_2
func (r *RegisterCorexiram0dram0dmasplitlineconstrain5Type) GetCorexdram0dmasramline1category2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category2Mask) >> RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category2Shift)
}

// SetCorexdram0dmasramline1category2 core_x_dram0_dma_sram_line_1_category_2
func (r *RegisterCorexiram0dram0dmasplitlineconstrain5Type) SetCorexdram0dmasramline1category2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category2Mask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1category2Shift))
}

const (
	RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1splitaddrShift = 14
	RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1splitaddrMask  = 0x3fc000
)

// GetCorexdram0dmasramline1splitaddr core_x_dram0_dma_sram_line_1_splitaddr
func (r *RegisterCorexiram0dram0dmasplitlineconstrain5Type) GetCorexdram0dmasramline1splitaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1splitaddrMask) >> RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1splitaddrShift)
}

// SetCorexdram0dmasramline1splitaddr core_x_dram0_dma_sram_line_1_splitaddr
func (r *RegisterCorexiram0dram0dmasplitlineconstrain5Type) SetCorexdram0dmasramline1splitaddr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1splitaddrMask)|(uint32(value)<<RegisterCorexiram0dram0dmasplitlineconstrain5FieldCorexdram0dmasramline1splitaddrShift))
}

// RegisterCorexiram0pmsconstrain0Type SENSITIVE_CORE_X_IRAM0_PMS_CONSTRAIN_0_REG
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

// GetCorexiram0pmsconstrainlock core_x_iram0_pms_constrain_lock
func (r *RegisterCorexiram0pmsconstrain0Type) GetCorexiram0pmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0pmsconstrain0FieldCorexiram0pmsconstrainlockMask) != 0
}

// SetCorexiram0pmsconstrainlock core_x_iram0_pms_constrain_lock
func (r *RegisterCorexiram0pmsconstrain0Type) SetCorexiram0pmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCorexiram0pmsconstrain0FieldCorexiram0pmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0pmsconstrain0FieldCorexiram0pmsconstrainlockMask)
	}
}

// RegisterCorexiram0pmsconstrain1Type SENSITIVE_CORE_X_IRAM0_PMS_CONSTRAIN_1_REG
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

// GetCorexiram0pmsconstrainsramworld1pms0 core_x_iram0_pms_constrain_sram_world_1_pms_0
func (r *RegisterCorexiram0pmsconstrain1Type) GetCorexiram0pmsconstrainsramworld1pms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms0Mask) >> RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms0Shift)
}

// SetCorexiram0pmsconstrainsramworld1pms0 core_x_iram0_pms_constrain_sram_world_1_pms_0
func (r *RegisterCorexiram0pmsconstrain1Type) SetCorexiram0pmsconstrainsramworld1pms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms0Mask)|(uint32(value)<<RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms0Shift))
}

const (
	RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms1Shift = 3
	RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms1Mask  = 0x38
)

// GetCorexiram0pmsconstrainsramworld1pms1 core_x_iram0_pms_constrain_sram_world_1_pms_1
func (r *RegisterCorexiram0pmsconstrain1Type) GetCorexiram0pmsconstrainsramworld1pms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms1Mask) >> RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms1Shift)
}

// SetCorexiram0pmsconstrainsramworld1pms1 core_x_iram0_pms_constrain_sram_world_1_pms_1
func (r *RegisterCorexiram0pmsconstrain1Type) SetCorexiram0pmsconstrainsramworld1pms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms1Mask)|(uint32(value)<<RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms1Shift))
}

const (
	RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms2Shift = 6
	RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms2Mask  = 0x1c0
)

// GetCorexiram0pmsconstrainsramworld1pms2 core_x_iram0_pms_constrain_sram_world_1_pms_2
func (r *RegisterCorexiram0pmsconstrain1Type) GetCorexiram0pmsconstrainsramworld1pms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms2Mask) >> RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms2Shift)
}

// SetCorexiram0pmsconstrainsramworld1pms2 core_x_iram0_pms_constrain_sram_world_1_pms_2
func (r *RegisterCorexiram0pmsconstrain1Type) SetCorexiram0pmsconstrainsramworld1pms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms2Mask)|(uint32(value)<<RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms2Shift))
}

const (
	RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms3Shift = 9
	RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms3Mask  = 0xe00
)

// GetCorexiram0pmsconstrainsramworld1pms3 core_x_iram0_pms_constrain_sram_world_1_pms_3
func (r *RegisterCorexiram0pmsconstrain1Type) GetCorexiram0pmsconstrainsramworld1pms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms3Mask) >> RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms3Shift)
}

// SetCorexiram0pmsconstrainsramworld1pms3 core_x_iram0_pms_constrain_sram_world_1_pms_3
func (r *RegisterCorexiram0pmsconstrain1Type) SetCorexiram0pmsconstrainsramworld1pms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms3Mask)|(uint32(value)<<RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1pms3Shift))
}

const (
	RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1cachedataarraypms0Shift = 12
	RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1cachedataarraypms0Mask  = 0x7000
)

// GetCorexiram0pmsconstrainsramworld1cachedataarraypms0 core_x_iram0_pms_constrain_sram_world_1_cachedataarray_pms_0
func (r *RegisterCorexiram0pmsconstrain1Type) GetCorexiram0pmsconstrainsramworld1cachedataarraypms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1cachedataarraypms0Mask) >> RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1cachedataarraypms0Shift)
}

// SetCorexiram0pmsconstrainsramworld1cachedataarraypms0 core_x_iram0_pms_constrain_sram_world_1_cachedataarray_pms_0
func (r *RegisterCorexiram0pmsconstrain1Type) SetCorexiram0pmsconstrainsramworld1cachedataarraypms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1cachedataarraypms0Mask)|(uint32(value)<<RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainsramworld1cachedataarraypms0Shift))
}

const (
	RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainromworld1pmsShift = 18
	RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainromworld1pmsMask  = 0x1c0000
)

// GetCorexiram0pmsconstrainromworld1pms core_x_iram0_pms_constrain_rom_world_1_pms
func (r *RegisterCorexiram0pmsconstrain1Type) GetCorexiram0pmsconstrainromworld1pms() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainromworld1pmsMask) >> RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainromworld1pmsShift)
}

// SetCorexiram0pmsconstrainromworld1pms core_x_iram0_pms_constrain_rom_world_1_pms
func (r *RegisterCorexiram0pmsconstrain1Type) SetCorexiram0pmsconstrainromworld1pms(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainromworld1pmsMask)|(uint32(value)<<RegisterCorexiram0pmsconstrain1FieldCorexiram0pmsconstrainromworld1pmsShift))
}

// RegisterCorexiram0pmsconstrain2Type SENSITIVE_CORE_X_IRAM0_PMS_CONSTRAIN_2_REG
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

// GetCorexiram0pmsconstrainsramworld0pms0 core_x_iram0_pms_constrain_sram_world_0_pms_0
func (r *RegisterCorexiram0pmsconstrain2Type) GetCorexiram0pmsconstrainsramworld0pms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms0Mask) >> RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms0Shift)
}

// SetCorexiram0pmsconstrainsramworld0pms0 core_x_iram0_pms_constrain_sram_world_0_pms_0
func (r *RegisterCorexiram0pmsconstrain2Type) SetCorexiram0pmsconstrainsramworld0pms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms0Mask)|(uint32(value)<<RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms0Shift))
}

const (
	RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms1Shift = 3
	RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms1Mask  = 0x38
)

// GetCorexiram0pmsconstrainsramworld0pms1 core_x_iram0_pms_constrain_sram_world_0_pms_1
func (r *RegisterCorexiram0pmsconstrain2Type) GetCorexiram0pmsconstrainsramworld0pms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms1Mask) >> RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms1Shift)
}

// SetCorexiram0pmsconstrainsramworld0pms1 core_x_iram0_pms_constrain_sram_world_0_pms_1
func (r *RegisterCorexiram0pmsconstrain2Type) SetCorexiram0pmsconstrainsramworld0pms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms1Mask)|(uint32(value)<<RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms1Shift))
}

const (
	RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms2Shift = 6
	RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms2Mask  = 0x1c0
)

// GetCorexiram0pmsconstrainsramworld0pms2 core_x_iram0_pms_constrain_sram_world_0_pms_2
func (r *RegisterCorexiram0pmsconstrain2Type) GetCorexiram0pmsconstrainsramworld0pms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms2Mask) >> RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms2Shift)
}

// SetCorexiram0pmsconstrainsramworld0pms2 core_x_iram0_pms_constrain_sram_world_0_pms_2
func (r *RegisterCorexiram0pmsconstrain2Type) SetCorexiram0pmsconstrainsramworld0pms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms2Mask)|(uint32(value)<<RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms2Shift))
}

const (
	RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms3Shift = 9
	RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms3Mask  = 0xe00
)

// GetCorexiram0pmsconstrainsramworld0pms3 core_x_iram0_pms_constrain_sram_world_0_pms_3
func (r *RegisterCorexiram0pmsconstrain2Type) GetCorexiram0pmsconstrainsramworld0pms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms3Mask) >> RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms3Shift)
}

// SetCorexiram0pmsconstrainsramworld0pms3 core_x_iram0_pms_constrain_sram_world_0_pms_3
func (r *RegisterCorexiram0pmsconstrain2Type) SetCorexiram0pmsconstrainsramworld0pms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms3Mask)|(uint32(value)<<RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0pms3Shift))
}

const (
	RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0cachedataarraypms0Shift = 12
	RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0cachedataarraypms0Mask  = 0x7000
)

// GetCorexiram0pmsconstrainsramworld0cachedataarraypms0 core_x_iram0_pms_constrain_sram_world_0_cachedataarray_pms_0
func (r *RegisterCorexiram0pmsconstrain2Type) GetCorexiram0pmsconstrainsramworld0cachedataarraypms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0cachedataarraypms0Mask) >> RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0cachedataarraypms0Shift)
}

// SetCorexiram0pmsconstrainsramworld0cachedataarraypms0 core_x_iram0_pms_constrain_sram_world_0_cachedataarray_pms_0
func (r *RegisterCorexiram0pmsconstrain2Type) SetCorexiram0pmsconstrainsramworld0cachedataarraypms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0cachedataarraypms0Mask)|(uint32(value)<<RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainsramworld0cachedataarraypms0Shift))
}

const (
	RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainromworld0pmsShift = 18
	RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainromworld0pmsMask  = 0x1c0000
)

// GetCorexiram0pmsconstrainromworld0pms core_x_iram0_pms_constrain_rom_world_0_pms
func (r *RegisterCorexiram0pmsconstrain2Type) GetCorexiram0pmsconstrainromworld0pms() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainromworld0pmsMask) >> RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainromworld0pmsShift)
}

// SetCorexiram0pmsconstrainromworld0pms core_x_iram0_pms_constrain_rom_world_0_pms
func (r *RegisterCorexiram0pmsconstrain2Type) SetCorexiram0pmsconstrainromworld0pms(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainromworld0pmsMask)|(uint32(value)<<RegisterCorexiram0pmsconstrain2FieldCorexiram0pmsconstrainromworld0pmsShift))
}

// RegisterCore0iram0pmsmonitor0Type SENSITIVE_CORE_0_IRAM0_PMS_MONITOR_0_REG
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

// GetCore0iram0pmsmonitorlock core_0_iram0_pms_monitor_lock
func (r *RegisterCore0iram0pmsmonitor0Type) GetCore0iram0pmsmonitorlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0iram0pmsmonitor0FieldCore0iram0pmsmonitorlockMask) != 0
}

// SetCore0iram0pmsmonitorlock core_0_iram0_pms_monitor_lock
func (r *RegisterCore0iram0pmsmonitor0Type) SetCore0iram0pmsmonitorlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0iram0pmsmonitor0FieldCore0iram0pmsmonitorlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0iram0pmsmonitor0FieldCore0iram0pmsmonitorlockMask)
	}
}

// RegisterCore0iram0pmsmonitor1Type SENSITIVE_CORE_0_IRAM0_PMS_MONITOR_1_REG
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

// GetCore0iram0pmsmonitorviolateclr core_0_iram0_pms_monitor_violate_clr
func (r *RegisterCore0iram0pmsmonitor1Type) GetCore0iram0pmsmonitorviolateclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0iram0pmsmonitor1FieldCore0iram0pmsmonitorviolateclrMask) != 0
}

// SetCore0iram0pmsmonitorviolateclr core_0_iram0_pms_monitor_violate_clr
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

// GetCore0iram0pmsmonitorviolateen core_0_iram0_pms_monitor_violate_en
func (r *RegisterCore0iram0pmsmonitor1Type) GetCore0iram0pmsmonitorviolateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0iram0pmsmonitor1FieldCore0iram0pmsmonitorviolateenMask) != 0
}

// SetCore0iram0pmsmonitorviolateen core_0_iram0_pms_monitor_violate_en
func (r *RegisterCore0iram0pmsmonitor1Type) SetCore0iram0pmsmonitorviolateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0iram0pmsmonitor1FieldCore0iram0pmsmonitorviolateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0iram0pmsmonitor1FieldCore0iram0pmsmonitorviolateenMask)
	}
}

// RegisterCore0iram0pmsmonitor2Type SENSITIVE_CORE_0_IRAM0_PMS_MONITOR_2_REG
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

// GetCore0iram0pmsmonitorviolateintr core_0_iram0_pms_monitor_violate_intr
func (r *RegisterCore0iram0pmsmonitor2Type) GetCore0iram0pmsmonitorviolateintr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0iram0pmsmonitor2FieldCore0iram0pmsmonitorviolateintrMask) != 0
}

const (
	RegisterCore0iram0pmsmonitor2FieldCore0iram0pmsmonitorviolatestatuswrShift = 1
	RegisterCore0iram0pmsmonitor2FieldCore0iram0pmsmonitorviolatestatuswrMask  = 0x2
)

// GetCore0iram0pmsmonitorviolatestatuswr core_0_iram0_pms_monitor_violate_status_wr
func (r *RegisterCore0iram0pmsmonitor2Type) GetCore0iram0pmsmonitorviolatestatuswr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0iram0pmsmonitor2FieldCore0iram0pmsmonitorviolatestatuswrMask) != 0
}

const (
	RegisterCore0iram0pmsmonitor2FieldCore0iram0pmsmonitorviolatestatusloadstoreShift = 2
	RegisterCore0iram0pmsmonitor2FieldCore0iram0pmsmonitorviolatestatusloadstoreMask  = 0x4
)

// GetCore0iram0pmsmonitorviolatestatusloadstore core_0_iram0_pms_monitor_violate_status_loadstore
func (r *RegisterCore0iram0pmsmonitor2Type) GetCore0iram0pmsmonitorviolatestatusloadstore() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0iram0pmsmonitor2FieldCore0iram0pmsmonitorviolatestatusloadstoreMask) != 0
}

const (
	RegisterCore0iram0pmsmonitor2FieldCore0iram0pmsmonitorviolatestatusworldShift = 3
	RegisterCore0iram0pmsmonitor2FieldCore0iram0pmsmonitorviolatestatusworldMask  = 0x18
)

// GetCore0iram0pmsmonitorviolatestatusworld core_0_iram0_pms_monitor_violate_status_world
func (r *RegisterCore0iram0pmsmonitor2Type) GetCore0iram0pmsmonitorviolatestatusworld() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0iram0pmsmonitor2FieldCore0iram0pmsmonitorviolatestatusworldMask) >> RegisterCore0iram0pmsmonitor2FieldCore0iram0pmsmonitorviolatestatusworldShift)
}

const (
	RegisterCore0iram0pmsmonitor2FieldCore0iram0pmsmonitorviolatestatusaddrShift = 5
	RegisterCore0iram0pmsmonitor2FieldCore0iram0pmsmonitorviolatestatusaddrMask  = 0x1fffffe0
)

// GetCore0iram0pmsmonitorviolatestatusaddr core_0_iram0_pms_monitor_violate_status_addr
func (r *RegisterCore0iram0pmsmonitor2Type) GetCore0iram0pmsmonitorviolatestatusaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0iram0pmsmonitor2FieldCore0iram0pmsmonitorviolatestatusaddrMask) >> RegisterCore0iram0pmsmonitor2FieldCore0iram0pmsmonitorviolatestatusaddrShift)
}

// RegisterCorexdram0pmsconstrain0Type SENSITIVE_CORE_X_DRAM0_PMS_CONSTRAIN_0_REG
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

// GetCorexdram0pmsconstrainlock core_x_dram0_pms_constrain_lock
func (r *RegisterCorexdram0pmsconstrain0Type) GetCorexdram0pmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCorexdram0pmsconstrain0FieldCorexdram0pmsconstrainlockMask) != 0
}

// SetCorexdram0pmsconstrainlock core_x_dram0_pms_constrain_lock
func (r *RegisterCorexdram0pmsconstrain0Type) SetCorexdram0pmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCorexdram0pmsconstrain0FieldCorexdram0pmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCorexdram0pmsconstrain0FieldCorexdram0pmsconstrainlockMask)
	}
}

// RegisterCorexdram0pmsconstrain1Type SENSITIVE_CORE_X_DRAM0_PMS_CONSTRAIN_1_REG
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

// GetCorexdram0pmsconstrainsramworld0pms0 core_x_dram0_pms_constrain_sram_world_0_pms_0
func (r *RegisterCorexdram0pmsconstrain1Type) GetCorexdram0pmsconstrainsramworld0pms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms0Mask) >> RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms0Shift)
}

// SetCorexdram0pmsconstrainsramworld0pms0 core_x_dram0_pms_constrain_sram_world_0_pms_0
func (r *RegisterCorexdram0pmsconstrain1Type) SetCorexdram0pmsconstrainsramworld0pms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms0Mask)|(uint32(value)<<RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms0Shift))
}

const (
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms1Shift = 2
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms1Mask  = 0xc
)

// GetCorexdram0pmsconstrainsramworld0pms1 core_x_dram0_pms_constrain_sram_world_0_pms_1
func (r *RegisterCorexdram0pmsconstrain1Type) GetCorexdram0pmsconstrainsramworld0pms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms1Mask) >> RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms1Shift)
}

// SetCorexdram0pmsconstrainsramworld0pms1 core_x_dram0_pms_constrain_sram_world_0_pms_1
func (r *RegisterCorexdram0pmsconstrain1Type) SetCorexdram0pmsconstrainsramworld0pms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms1Mask)|(uint32(value)<<RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms1Shift))
}

const (
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms2Shift = 4
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms2Mask  = 0x30
)

// GetCorexdram0pmsconstrainsramworld0pms2 core_x_dram0_pms_constrain_sram_world_0_pms_2
func (r *RegisterCorexdram0pmsconstrain1Type) GetCorexdram0pmsconstrainsramworld0pms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms2Mask) >> RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms2Shift)
}

// SetCorexdram0pmsconstrainsramworld0pms2 core_x_dram0_pms_constrain_sram_world_0_pms_2
func (r *RegisterCorexdram0pmsconstrain1Type) SetCorexdram0pmsconstrainsramworld0pms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms2Mask)|(uint32(value)<<RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms2Shift))
}

const (
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms3Shift = 6
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms3Mask  = 0xc0
)

// GetCorexdram0pmsconstrainsramworld0pms3 core_x_dram0_pms_constrain_sram_world_0_pms_3
func (r *RegisterCorexdram0pmsconstrain1Type) GetCorexdram0pmsconstrainsramworld0pms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms3Mask) >> RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms3Shift)
}

// SetCorexdram0pmsconstrainsramworld0pms3 core_x_dram0_pms_constrain_sram_world_0_pms_3
func (r *RegisterCorexdram0pmsconstrain1Type) SetCorexdram0pmsconstrainsramworld0pms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms3Mask)|(uint32(value)<<RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld0pms3Shift))
}

const (
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms0Shift = 12
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms0Mask  = 0x3000
)

// GetCorexdram0pmsconstrainsramworld1pms0 core_x_dram0_pms_constrain_sram_world_1_pms_0
func (r *RegisterCorexdram0pmsconstrain1Type) GetCorexdram0pmsconstrainsramworld1pms0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms0Mask) >> RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms0Shift)
}

// SetCorexdram0pmsconstrainsramworld1pms0 core_x_dram0_pms_constrain_sram_world_1_pms_0
func (r *RegisterCorexdram0pmsconstrain1Type) SetCorexdram0pmsconstrainsramworld1pms0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms0Mask)|(uint32(value)<<RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms0Shift))
}

const (
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms1Shift = 14
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms1Mask  = 0xc000
)

// GetCorexdram0pmsconstrainsramworld1pms1 core_x_dram0_pms_constrain_sram_world_1_pms_1
func (r *RegisterCorexdram0pmsconstrain1Type) GetCorexdram0pmsconstrainsramworld1pms1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms1Mask) >> RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms1Shift)
}

// SetCorexdram0pmsconstrainsramworld1pms1 core_x_dram0_pms_constrain_sram_world_1_pms_1
func (r *RegisterCorexdram0pmsconstrain1Type) SetCorexdram0pmsconstrainsramworld1pms1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms1Mask)|(uint32(value)<<RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms1Shift))
}

const (
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms2Shift = 16
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms2Mask  = 0x30000
)

// GetCorexdram0pmsconstrainsramworld1pms2 core_x_dram0_pms_constrain_sram_world_1_pms_2
func (r *RegisterCorexdram0pmsconstrain1Type) GetCorexdram0pmsconstrainsramworld1pms2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms2Mask) >> RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms2Shift)
}

// SetCorexdram0pmsconstrainsramworld1pms2 core_x_dram0_pms_constrain_sram_world_1_pms_2
func (r *RegisterCorexdram0pmsconstrain1Type) SetCorexdram0pmsconstrainsramworld1pms2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms2Mask)|(uint32(value)<<RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms2Shift))
}

const (
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms3Shift = 18
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms3Mask  = 0xc0000
)

// GetCorexdram0pmsconstrainsramworld1pms3 core_x_dram0_pms_constrain_sram_world_1_pms_3
func (r *RegisterCorexdram0pmsconstrain1Type) GetCorexdram0pmsconstrainsramworld1pms3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms3Mask) >> RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms3Shift)
}

// SetCorexdram0pmsconstrainsramworld1pms3 core_x_dram0_pms_constrain_sram_world_1_pms_3
func (r *RegisterCorexdram0pmsconstrain1Type) SetCorexdram0pmsconstrainsramworld1pms3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms3Mask)|(uint32(value)<<RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainsramworld1pms3Shift))
}

const (
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainromworld0pmsShift = 24
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainromworld0pmsMask  = 0x3000000
)

// GetCorexdram0pmsconstrainromworld0pms core_x_dram0_pms_constrain_rom_world_0_pms
func (r *RegisterCorexdram0pmsconstrain1Type) GetCorexdram0pmsconstrainromworld0pms() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainromworld0pmsMask) >> RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainromworld0pmsShift)
}

// SetCorexdram0pmsconstrainromworld0pms core_x_dram0_pms_constrain_rom_world_0_pms
func (r *RegisterCorexdram0pmsconstrain1Type) SetCorexdram0pmsconstrainromworld0pms(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainromworld0pmsMask)|(uint32(value)<<RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainromworld0pmsShift))
}

const (
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainromworld1pmsShift = 26
	RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainromworld1pmsMask  = 0xc000000
)

// GetCorexdram0pmsconstrainromworld1pms core_x_dram0_pms_constrain_rom_world_1_pms
func (r *RegisterCorexdram0pmsconstrain1Type) GetCorexdram0pmsconstrainromworld1pms() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainromworld1pmsMask) >> RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainromworld1pmsShift)
}

// SetCorexdram0pmsconstrainromworld1pms core_x_dram0_pms_constrain_rom_world_1_pms
func (r *RegisterCorexdram0pmsconstrain1Type) SetCorexdram0pmsconstrainromworld1pms(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainromworld1pmsMask)|(uint32(value)<<RegisterCorexdram0pmsconstrain1FieldCorexdram0pmsconstrainromworld1pmsShift))
}

// RegisterCore0dram0pmsmonitor0Type SENSITIVE_CORE_0_DRAM0_PMS_MONITOR_0_REG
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

// GetCore0dram0pmsmonitorlock core_0_dram0_pms_monitor_lock
func (r *RegisterCore0dram0pmsmonitor0Type) GetCore0dram0pmsmonitorlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0pmsmonitor0FieldCore0dram0pmsmonitorlockMask) != 0
}

// SetCore0dram0pmsmonitorlock core_0_dram0_pms_monitor_lock
func (r *RegisterCore0dram0pmsmonitor0Type) SetCore0dram0pmsmonitorlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0dram0pmsmonitor0FieldCore0dram0pmsmonitorlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0dram0pmsmonitor0FieldCore0dram0pmsmonitorlockMask)
	}
}

// RegisterCore0dram0pmsmonitor1Type SENSITIVE_CORE_0_DRAM0_PMS_MONITOR_1_REG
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

// GetCore0dram0pmsmonitorviolateclr core_0_dram0_pms_monitor_violate_clr
func (r *RegisterCore0dram0pmsmonitor1Type) GetCore0dram0pmsmonitorviolateclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0pmsmonitor1FieldCore0dram0pmsmonitorviolateclrMask) != 0
}

// SetCore0dram0pmsmonitorviolateclr core_0_dram0_pms_monitor_violate_clr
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

// GetCore0dram0pmsmonitorviolateen core_0_dram0_pms_monitor_violate_en
func (r *RegisterCore0dram0pmsmonitor1Type) GetCore0dram0pmsmonitorviolateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0pmsmonitor1FieldCore0dram0pmsmonitorviolateenMask) != 0
}

// SetCore0dram0pmsmonitorviolateen core_0_dram0_pms_monitor_violate_en
func (r *RegisterCore0dram0pmsmonitor1Type) SetCore0dram0pmsmonitorviolateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0dram0pmsmonitor1FieldCore0dram0pmsmonitorviolateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0dram0pmsmonitor1FieldCore0dram0pmsmonitorviolateenMask)
	}
}

// RegisterCore0dram0pmsmonitor2Type SENSITIVE_CORE_0_DRAM0_PMS_MONITOR_2_REG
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

// GetCore0dram0pmsmonitorviolateintr core_0_dram0_pms_monitor_violate_intr
func (r *RegisterCore0dram0pmsmonitor2Type) GetCore0dram0pmsmonitorviolateintr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0pmsmonitor2FieldCore0dram0pmsmonitorviolateintrMask) != 0
}

const (
	RegisterCore0dram0pmsmonitor2FieldCore0dram0pmsmonitorviolatestatuslockShift = 1
	RegisterCore0dram0pmsmonitor2FieldCore0dram0pmsmonitorviolatestatuslockMask  = 0x2
)

// GetCore0dram0pmsmonitorviolatestatuslock core_0_dram0_pms_monitor_violate_status_lock
func (r *RegisterCore0dram0pmsmonitor2Type) GetCore0dram0pmsmonitorviolatestatuslock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0pmsmonitor2FieldCore0dram0pmsmonitorviolatestatuslockMask) != 0
}

const (
	RegisterCore0dram0pmsmonitor2FieldCore0dram0pmsmonitorviolatestatusworldShift = 2
	RegisterCore0dram0pmsmonitor2FieldCore0dram0pmsmonitorviolatestatusworldMask  = 0xc
)

// GetCore0dram0pmsmonitorviolatestatusworld core_0_dram0_pms_monitor_violate_status_world
func (r *RegisterCore0dram0pmsmonitor2Type) GetCore0dram0pmsmonitorviolatestatusworld() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0pmsmonitor2FieldCore0dram0pmsmonitorviolatestatusworldMask) >> RegisterCore0dram0pmsmonitor2FieldCore0dram0pmsmonitorviolatestatusworldShift)
}

const (
	RegisterCore0dram0pmsmonitor2FieldCore0dram0pmsmonitorviolatestatusaddrShift = 4
	RegisterCore0dram0pmsmonitor2FieldCore0dram0pmsmonitorviolatestatusaddrMask  = 0xffffff0
)

// GetCore0dram0pmsmonitorviolatestatusaddr core_0_dram0_pms_monitor_violate_status_addr
func (r *RegisterCore0dram0pmsmonitor2Type) GetCore0dram0pmsmonitorviolatestatusaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0pmsmonitor2FieldCore0dram0pmsmonitorviolatestatusaddrMask) >> RegisterCore0dram0pmsmonitor2FieldCore0dram0pmsmonitorviolatestatusaddrShift)
}

// RegisterCore0dram0pmsmonitor3Type SENSITIVE_CORE_0_DRAM0_PMS_MONITOR_3_REG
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

// GetCore0dram0pmsmonitorviolatestatuswr core_0_dram0_pms_monitor_violate_status_wr
func (r *RegisterCore0dram0pmsmonitor3Type) GetCore0dram0pmsmonitorviolatestatuswr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0pmsmonitor3FieldCore0dram0pmsmonitorviolatestatuswrMask) != 0
}

const (
	RegisterCore0dram0pmsmonitor3FieldCore0dram0pmsmonitorviolatestatusbyteenShift = 1
	RegisterCore0dram0pmsmonitor3FieldCore0dram0pmsmonitorviolatestatusbyteenMask  = 0x1e
)

// GetCore0dram0pmsmonitorviolatestatusbyteen core_0_dram0_pms_monitor_violate_status_byteen
func (r *RegisterCore0dram0pmsmonitor3Type) GetCore0dram0pmsmonitorviolatestatusbyteen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0dram0pmsmonitor3FieldCore0dram0pmsmonitorviolatestatusbyteenMask) >> RegisterCore0dram0pmsmonitor3FieldCore0dram0pmsmonitorviolatestatusbyteenShift)
}

// RegisterCore0pifpmsconstrain0Type SENSITIVE_CORE_0_PIF_PMS_CONSTRAIN_0_REG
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

// GetCore0pifpmsconstrainlock core_0_pif_pms_constrain_lock
func (r *RegisterCore0pifpmsconstrain0Type) GetCore0pifpmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain0FieldCore0pifpmsconstrainlockMask) != 0
}

// SetCore0pifpmsconstrainlock core_0_pif_pms_constrain_lock
func (r *RegisterCore0pifpmsconstrain0Type) SetCore0pifpmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0pifpmsconstrain0FieldCore0pifpmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain0FieldCore0pifpmsconstrainlockMask)
	}
}

// RegisterCore0pifpmsconstrain1Type SENSITIVE_CORE_0_PIF_PMS_CONSTRAIN_1_REG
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

// GetCore0pifpmsconstrainworld0uart core_0_pif_pms_constrain_world_0_uart
func (r *RegisterCore0pifpmsconstrain1Type) GetCore0pifpmsconstrainworld0uart() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0uartMask) >> RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0uartShift)
}

// SetCore0pifpmsconstrainworld0uart core_0_pif_pms_constrain_world_0_uart
func (r *RegisterCore0pifpmsconstrain1Type) SetCore0pifpmsconstrainworld0uart(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0uartMask)|(uint32(value)<<RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0uartShift))
}

const (
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0g0spi1Shift = 2
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0g0spi1Mask  = 0xc
)

// GetCore0pifpmsconstrainworld0g0spi1 core_0_pif_pms_constrain_world_0_g0spi_1
func (r *RegisterCore0pifpmsconstrain1Type) GetCore0pifpmsconstrainworld0g0spi1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0g0spi1Mask) >> RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0g0spi1Shift)
}

// SetCore0pifpmsconstrainworld0g0spi1 core_0_pif_pms_constrain_world_0_g0spi_1
func (r *RegisterCore0pifpmsconstrain1Type) SetCore0pifpmsconstrainworld0g0spi1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0g0spi1Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0g0spi1Shift))
}

const (
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0g0spi0Shift = 4
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0g0spi0Mask  = 0x30
)

// GetCore0pifpmsconstrainworld0g0spi0 core_0_pif_pms_constrain_world_0_g0spi_0
func (r *RegisterCore0pifpmsconstrain1Type) GetCore0pifpmsconstrainworld0g0spi0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0g0spi0Mask) >> RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0g0spi0Shift)
}

// SetCore0pifpmsconstrainworld0g0spi0 core_0_pif_pms_constrain_world_0_g0spi_0
func (r *RegisterCore0pifpmsconstrain1Type) SetCore0pifpmsconstrainworld0g0spi0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0g0spi0Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0g0spi0Shift))
}

const (
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0gpioShift = 6
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0gpioMask  = 0xc0
)

// GetCore0pifpmsconstrainworld0gpio core_0_pif_pms_constrain_world_0_gpio
func (r *RegisterCore0pifpmsconstrain1Type) GetCore0pifpmsconstrainworld0gpio() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0gpioMask) >> RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0gpioShift)
}

// SetCore0pifpmsconstrainworld0gpio core_0_pif_pms_constrain_world_0_gpio
func (r *RegisterCore0pifpmsconstrain1Type) SetCore0pifpmsconstrainworld0gpio(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0gpioMask)|(uint32(value)<<RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0gpioShift))
}

const (
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0fe2Shift = 8
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0fe2Mask  = 0x300
)

// GetCore0pifpmsconstrainworld0fe2 core_0_pif_pms_constrain_world_0_fe2
func (r *RegisterCore0pifpmsconstrain1Type) GetCore0pifpmsconstrainworld0fe2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0fe2Mask) >> RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0fe2Shift)
}

// SetCore0pifpmsconstrainworld0fe2 core_0_pif_pms_constrain_world_0_fe2
func (r *RegisterCore0pifpmsconstrain1Type) SetCore0pifpmsconstrainworld0fe2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0fe2Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0fe2Shift))
}

const (
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0feShift = 10
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0feMask  = 0xc00
)

// GetCore0pifpmsconstrainworld0fe core_0_pif_pms_constrain_world_0_fe
func (r *RegisterCore0pifpmsconstrain1Type) GetCore0pifpmsconstrainworld0fe() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0feMask) >> RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0feShift)
}

// SetCore0pifpmsconstrainworld0fe core_0_pif_pms_constrain_world_0_fe
func (r *RegisterCore0pifpmsconstrain1Type) SetCore0pifpmsconstrainworld0fe(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0feMask)|(uint32(value)<<RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0feShift))
}

const (
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0timerShift = 12
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0timerMask  = 0x3000
)

// GetCore0pifpmsconstrainworld0timer core_0_pif_pms_constrain_world_0_timer
func (r *RegisterCore0pifpmsconstrain1Type) GetCore0pifpmsconstrainworld0timer() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0timerMask) >> RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0timerShift)
}

// SetCore0pifpmsconstrainworld0timer core_0_pif_pms_constrain_world_0_timer
func (r *RegisterCore0pifpmsconstrain1Type) SetCore0pifpmsconstrainworld0timer(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0timerMask)|(uint32(value)<<RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0timerShift))
}

const (
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0rtcShift = 14
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0rtcMask  = 0xc000
)

// GetCore0pifpmsconstrainworld0rtc core_0_pif_pms_constrain_world_0_rtc
func (r *RegisterCore0pifpmsconstrain1Type) GetCore0pifpmsconstrainworld0rtc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0rtcMask) >> RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0rtcShift)
}

// SetCore0pifpmsconstrainworld0rtc core_0_pif_pms_constrain_world_0_rtc
func (r *RegisterCore0pifpmsconstrain1Type) SetCore0pifpmsconstrainworld0rtc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0rtcMask)|(uint32(value)<<RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0rtcShift))
}

const (
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0iomuxShift = 16
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0iomuxMask  = 0x30000
)

// GetCore0pifpmsconstrainworld0iomux core_0_pif_pms_constrain_world_0_io_mux
func (r *RegisterCore0pifpmsconstrain1Type) GetCore0pifpmsconstrainworld0iomux() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0iomuxMask) >> RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0iomuxShift)
}

// SetCore0pifpmsconstrainworld0iomux core_0_pif_pms_constrain_world_0_io_mux
func (r *RegisterCore0pifpmsconstrain1Type) SetCore0pifpmsconstrainworld0iomux(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0iomuxMask)|(uint32(value)<<RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0iomuxShift))
}

const (
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0wdgShift = 18
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0wdgMask  = 0xc0000
)

// GetCore0pifpmsconstrainworld0wdg core_0_pif_pms_constrain_world_0_wdg
func (r *RegisterCore0pifpmsconstrain1Type) GetCore0pifpmsconstrainworld0wdg() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0wdgMask) >> RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0wdgShift)
}

// SetCore0pifpmsconstrainworld0wdg core_0_pif_pms_constrain_world_0_wdg
func (r *RegisterCore0pifpmsconstrain1Type) SetCore0pifpmsconstrainworld0wdg(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0wdgMask)|(uint32(value)<<RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0wdgShift))
}

const (
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0miscShift = 24
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0miscMask  = 0x3000000
)

// GetCore0pifpmsconstrainworld0misc core_0_pif_pms_constrain_world_0_misc
func (r *RegisterCore0pifpmsconstrain1Type) GetCore0pifpmsconstrainworld0misc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0miscMask) >> RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0miscShift)
}

// SetCore0pifpmsconstrainworld0misc core_0_pif_pms_constrain_world_0_misc
func (r *RegisterCore0pifpmsconstrain1Type) SetCore0pifpmsconstrainworld0misc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0miscMask)|(uint32(value)<<RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0miscShift))
}

const (
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0i2cShift = 26
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0i2cMask  = 0xc000000
)

// GetCore0pifpmsconstrainworld0i2c core_0_pif_pms_constrain_world_0_i2c
func (r *RegisterCore0pifpmsconstrain1Type) GetCore0pifpmsconstrainworld0i2c() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0i2cMask) >> RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0i2cShift)
}

// SetCore0pifpmsconstrainworld0i2c core_0_pif_pms_constrain_world_0_i2c
func (r *RegisterCore0pifpmsconstrain1Type) SetCore0pifpmsconstrainworld0i2c(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0i2cMask)|(uint32(value)<<RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0i2cShift))
}

const (
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0uart1Shift = 30
	RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0uart1Mask  = 0xc0000000
)

// GetCore0pifpmsconstrainworld0uart1 core_0_pif_pms_constrain_world_0_uart1
func (r *RegisterCore0pifpmsconstrain1Type) GetCore0pifpmsconstrainworld0uart1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0uart1Mask) >> RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0uart1Shift)
}

// SetCore0pifpmsconstrainworld0uart1 core_0_pif_pms_constrain_world_0_uart1
func (r *RegisterCore0pifpmsconstrain1Type) SetCore0pifpmsconstrainworld0uart1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0uart1Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain1FieldCore0pifpmsconstrainworld0uart1Shift))
}

// RegisterCore0pifpmsconstrain2Type SENSITIVE_CORE_0_PIF_PMS_CONSTRAIN_2_REG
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

// GetCore0pifpmsconstrainworld0bt core_0_pif_pms_constrain_world_0_bt
func (r *RegisterCore0pifpmsconstrain2Type) GetCore0pifpmsconstrainworld0bt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0btMask) >> RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0btShift)
}

// SetCore0pifpmsconstrainworld0bt core_0_pif_pms_constrain_world_0_bt
func (r *RegisterCore0pifpmsconstrain2Type) SetCore0pifpmsconstrainworld0bt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0btMask)|(uint32(value)<<RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0btShift))
}

const (
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0i2cext0Shift = 4
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0i2cext0Mask  = 0x30
)

// GetCore0pifpmsconstrainworld0i2cext0 core_0_pif_pms_constrain_world_0_i2c_ext0
func (r *RegisterCore0pifpmsconstrain2Type) GetCore0pifpmsconstrainworld0i2cext0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0i2cext0Mask) >> RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0i2cext0Shift)
}

// SetCore0pifpmsconstrainworld0i2cext0 core_0_pif_pms_constrain_world_0_i2c_ext0
func (r *RegisterCore0pifpmsconstrain2Type) SetCore0pifpmsconstrainworld0i2cext0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0i2cext0Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0i2cext0Shift))
}

const (
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0uhci0Shift = 6
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0uhci0Mask  = 0xc0
)

// GetCore0pifpmsconstrainworld0uhci0 core_0_pif_pms_constrain_world_0_uhci0
func (r *RegisterCore0pifpmsconstrain2Type) GetCore0pifpmsconstrainworld0uhci0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0uhci0Mask) >> RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0uhci0Shift)
}

// SetCore0pifpmsconstrainworld0uhci0 core_0_pif_pms_constrain_world_0_uhci0
func (r *RegisterCore0pifpmsconstrain2Type) SetCore0pifpmsconstrainworld0uhci0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0uhci0Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0uhci0Shift))
}

const (
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0rmtShift = 10
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0rmtMask  = 0xc00
)

// GetCore0pifpmsconstrainworld0rmt core_0_pif_pms_constrain_world_0_rmt
func (r *RegisterCore0pifpmsconstrain2Type) GetCore0pifpmsconstrainworld0rmt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0rmtMask) >> RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0rmtShift)
}

// SetCore0pifpmsconstrainworld0rmt core_0_pif_pms_constrain_world_0_rmt
func (r *RegisterCore0pifpmsconstrain2Type) SetCore0pifpmsconstrainworld0rmt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0rmtMask)|(uint32(value)<<RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0rmtShift))
}

const (
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0ledcShift = 16
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0ledcMask  = 0x30000
)

// GetCore0pifpmsconstrainworld0ledc core_0_pif_pms_constrain_world_0_ledc
func (r *RegisterCore0pifpmsconstrain2Type) GetCore0pifpmsconstrainworld0ledc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0ledcMask) >> RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0ledcShift)
}

// SetCore0pifpmsconstrainworld0ledc core_0_pif_pms_constrain_world_0_ledc
func (r *RegisterCore0pifpmsconstrain2Type) SetCore0pifpmsconstrainworld0ledc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0ledcMask)|(uint32(value)<<RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0ledcShift))
}

const (
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0bbShift = 22
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0bbMask  = 0xc00000
)

// GetCore0pifpmsconstrainworld0bb core_0_pif_pms_constrain_world_0_bb
func (r *RegisterCore0pifpmsconstrain2Type) GetCore0pifpmsconstrainworld0bb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0bbMask) >> RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0bbShift)
}

// SetCore0pifpmsconstrainworld0bb core_0_pif_pms_constrain_world_0_bb
func (r *RegisterCore0pifpmsconstrain2Type) SetCore0pifpmsconstrainworld0bb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0bbMask)|(uint32(value)<<RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0bbShift))
}

const (
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0timergroupShift = 26
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0timergroupMask  = 0xc000000
)

// GetCore0pifpmsconstrainworld0timergroup core_0_pif_pms_constrain_world_0_timergroup
func (r *RegisterCore0pifpmsconstrain2Type) GetCore0pifpmsconstrainworld0timergroup() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0timergroupMask) >> RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0timergroupShift)
}

// SetCore0pifpmsconstrainworld0timergroup core_0_pif_pms_constrain_world_0_timergroup
func (r *RegisterCore0pifpmsconstrain2Type) SetCore0pifpmsconstrainworld0timergroup(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0timergroupMask)|(uint32(value)<<RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0timergroupShift))
}

const (
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0timergroup1Shift = 28
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0timergroup1Mask  = 0x30000000
)

// GetCore0pifpmsconstrainworld0timergroup1 core_0_pif_pms_constrain_world_0_timergroup1
func (r *RegisterCore0pifpmsconstrain2Type) GetCore0pifpmsconstrainworld0timergroup1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0timergroup1Mask) >> RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0timergroup1Shift)
}

// SetCore0pifpmsconstrainworld0timergroup1 core_0_pif_pms_constrain_world_0_timergroup1
func (r *RegisterCore0pifpmsconstrain2Type) SetCore0pifpmsconstrainworld0timergroup1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0timergroup1Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0timergroup1Shift))
}

const (
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0systimerShift = 30
	RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0systimerMask  = 0xc0000000
)

// GetCore0pifpmsconstrainworld0systimer core_0_pif_pms_constrain_world_0_systimer
func (r *RegisterCore0pifpmsconstrain2Type) GetCore0pifpmsconstrainworld0systimer() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0systimerMask) >> RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0systimerShift)
}

// SetCore0pifpmsconstrainworld0systimer core_0_pif_pms_constrain_world_0_systimer
func (r *RegisterCore0pifpmsconstrain2Type) SetCore0pifpmsconstrainworld0systimer(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0systimerMask)|(uint32(value)<<RegisterCore0pifpmsconstrain2FieldCore0pifpmsconstrainworld0systimerShift))
}

// RegisterCore0pifpmsconstrain3Type SENSITIVE_CORE_0_PIF_PMS_CONSTRAIN_3_REG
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

// GetCore0pifpmsconstrainworld0spi2 core_0_pif_pms_constrain_world_0_spi_2
func (r *RegisterCore0pifpmsconstrain3Type) GetCore0pifpmsconstrainworld0spi2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0spi2Mask) >> RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0spi2Shift)
}

// SetCore0pifpmsconstrainworld0spi2 core_0_pif_pms_constrain_world_0_spi_2
func (r *RegisterCore0pifpmsconstrain3Type) SetCore0pifpmsconstrainworld0spi2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0spi2Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0spi2Shift))
}

const (
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0apbctrlShift = 4
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0apbctrlMask  = 0x30
)

// GetCore0pifpmsconstrainworld0apbctrl core_0_pif_pms_constrain_world_0_apb_ctrl
func (r *RegisterCore0pifpmsconstrain3Type) GetCore0pifpmsconstrainworld0apbctrl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0apbctrlMask) >> RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0apbctrlShift)
}

// SetCore0pifpmsconstrainworld0apbctrl core_0_pif_pms_constrain_world_0_apb_ctrl
func (r *RegisterCore0pifpmsconstrain3Type) SetCore0pifpmsconstrainworld0apbctrl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0apbctrlMask)|(uint32(value)<<RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0apbctrlShift))
}

const (
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0canShift = 10
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0canMask  = 0xc00
)

// GetCore0pifpmsconstrainworld0can core_0_pif_pms_constrain_world_0_can
func (r *RegisterCore0pifpmsconstrain3Type) GetCore0pifpmsconstrainworld0can() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0canMask) >> RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0canShift)
}

// SetCore0pifpmsconstrainworld0can core_0_pif_pms_constrain_world_0_can
func (r *RegisterCore0pifpmsconstrain3Type) SetCore0pifpmsconstrainworld0can(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0canMask)|(uint32(value)<<RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0canShift))
}

const (
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0i2s1Shift = 14
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0i2s1Mask  = 0xc000
)

// GetCore0pifpmsconstrainworld0i2s1 core_0_pif_pms_constrain_world_0_i2s1
func (r *RegisterCore0pifpmsconstrain3Type) GetCore0pifpmsconstrainworld0i2s1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0i2s1Mask) >> RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0i2s1Shift)
}

// SetCore0pifpmsconstrainworld0i2s1 core_0_pif_pms_constrain_world_0_i2s1
func (r *RegisterCore0pifpmsconstrain3Type) SetCore0pifpmsconstrainworld0i2s1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0i2s1Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0i2s1Shift))
}

const (
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0rwbtShift = 22
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0rwbtMask  = 0xc00000
)

// GetCore0pifpmsconstrainworld0rwbt core_0_pif_pms_constrain_world_0_rwbt
func (r *RegisterCore0pifpmsconstrain3Type) GetCore0pifpmsconstrainworld0rwbt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0rwbtMask) >> RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0rwbtShift)
}

// SetCore0pifpmsconstrainworld0rwbt core_0_pif_pms_constrain_world_0_rwbt
func (r *RegisterCore0pifpmsconstrain3Type) SetCore0pifpmsconstrainworld0rwbt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0rwbtMask)|(uint32(value)<<RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0rwbtShift))
}

const (
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0wifimacShift = 26
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0wifimacMask  = 0xc000000
)

// GetCore0pifpmsconstrainworld0wifimac core_0_pif_pms_constrain_world_0_wifimac
func (r *RegisterCore0pifpmsconstrain3Type) GetCore0pifpmsconstrainworld0wifimac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0wifimacMask) >> RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0wifimacShift)
}

// SetCore0pifpmsconstrainworld0wifimac core_0_pif_pms_constrain_world_0_wifimac
func (r *RegisterCore0pifpmsconstrain3Type) SetCore0pifpmsconstrainworld0wifimac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0wifimacMask)|(uint32(value)<<RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0wifimacShift))
}

const (
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0pwrShift = 28
	RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0pwrMask  = 0x30000000
)

// GetCore0pifpmsconstrainworld0pwr core_0_pif_pms_constrain_world_0_pwr
func (r *RegisterCore0pifpmsconstrain3Type) GetCore0pifpmsconstrainworld0pwr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0pwrMask) >> RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0pwrShift)
}

// SetCore0pifpmsconstrainworld0pwr core_0_pif_pms_constrain_world_0_pwr
func (r *RegisterCore0pifpmsconstrain3Type) SetCore0pifpmsconstrainworld0pwr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0pwrMask)|(uint32(value)<<RegisterCore0pifpmsconstrain3FieldCore0pifpmsconstrainworld0pwrShift))
}

// RegisterCore0pifpmsconstrain4Type SENSITIVE_CORE_0_PIF_PMS_CONSTRAIN_4_REG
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
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0usbwrapShift = 2
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0usbwrapMask  = 0xc
)

// GetCore0pifpmsconstrainworld0usbwrap core_0_pif_pms_constrain_world_0_usb_wrap
func (r *RegisterCore0pifpmsconstrain4Type) GetCore0pifpmsconstrainworld0usbwrap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0usbwrapMask) >> RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0usbwrapShift)
}

// SetCore0pifpmsconstrainworld0usbwrap core_0_pif_pms_constrain_world_0_usb_wrap
func (r *RegisterCore0pifpmsconstrain4Type) SetCore0pifpmsconstrainworld0usbwrap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0usbwrapMask)|(uint32(value)<<RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0usbwrapShift))
}

const (
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cryptoperiShift = 4
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cryptoperiMask  = 0x30
)

// GetCore0pifpmsconstrainworld0cryptoperi core_0_pif_pms_constrain_world_0_crypto_peri
func (r *RegisterCore0pifpmsconstrain4Type) GetCore0pifpmsconstrainworld0cryptoperi() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cryptoperiMask) >> RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cryptoperiShift)
}

// SetCore0pifpmsconstrainworld0cryptoperi core_0_pif_pms_constrain_world_0_crypto_peri
func (r *RegisterCore0pifpmsconstrain4Type) SetCore0pifpmsconstrainworld0cryptoperi(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cryptoperiMask)|(uint32(value)<<RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cryptoperiShift))
}

const (
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cryptodmaShift = 6
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cryptodmaMask  = 0xc0
)

// GetCore0pifpmsconstrainworld0cryptodma core_0_pif_pms_constrain_world_0_crypto_dma
func (r *RegisterCore0pifpmsconstrain4Type) GetCore0pifpmsconstrainworld0cryptodma() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cryptodmaMask) >> RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cryptodmaShift)
}

// SetCore0pifpmsconstrainworld0cryptodma core_0_pif_pms_constrain_world_0_crypto_dma
func (r *RegisterCore0pifpmsconstrain4Type) SetCore0pifpmsconstrainworld0cryptodma(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cryptodmaMask)|(uint32(value)<<RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cryptodmaShift))
}

const (
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0apbadcShift = 8
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0apbadcMask  = 0x300
)

// GetCore0pifpmsconstrainworld0apbadc core_0_pif_pms_constrain_world_0_apb_adc
func (r *RegisterCore0pifpmsconstrain4Type) GetCore0pifpmsconstrainworld0apbadc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0apbadcMask) >> RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0apbadcShift)
}

// SetCore0pifpmsconstrainworld0apbadc core_0_pif_pms_constrain_world_0_apb_adc
func (r *RegisterCore0pifpmsconstrain4Type) SetCore0pifpmsconstrainworld0apbadc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0apbadcMask)|(uint32(value)<<RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0apbadcShift))
}

const (
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0btpwrShift = 12
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0btpwrMask  = 0x3000
)

// GetCore0pifpmsconstrainworld0btpwr core_0_pif_pms_constrain_world_0_bt_pwr
func (r *RegisterCore0pifpmsconstrain4Type) GetCore0pifpmsconstrainworld0btpwr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0btpwrMask) >> RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0btpwrShift)
}

// SetCore0pifpmsconstrainworld0btpwr core_0_pif_pms_constrain_world_0_bt_pwr
func (r *RegisterCore0pifpmsconstrain4Type) SetCore0pifpmsconstrainworld0btpwr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0btpwrMask)|(uint32(value)<<RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0btpwrShift))
}

const (
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0usbdeviceShift = 14
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0usbdeviceMask  = 0xc000
)

// GetCore0pifpmsconstrainworld0usbdevice core_0_pif_pms_constrain_world_0_usb_device
func (r *RegisterCore0pifpmsconstrain4Type) GetCore0pifpmsconstrainworld0usbdevice() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0usbdeviceMask) >> RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0usbdeviceShift)
}

// SetCore0pifpmsconstrainworld0usbdevice core_0_pif_pms_constrain_world_0_usb_device
func (r *RegisterCore0pifpmsconstrain4Type) SetCore0pifpmsconstrainworld0usbdevice(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0usbdeviceMask)|(uint32(value)<<RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0usbdeviceShift))
}

const (
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0systemShift = 16
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0systemMask  = 0x30000
)

// GetCore0pifpmsconstrainworld0system core_0_pif_pms_constrain_world_0_system
func (r *RegisterCore0pifpmsconstrain4Type) GetCore0pifpmsconstrainworld0system() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0systemMask) >> RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0systemShift)
}

// SetCore0pifpmsconstrainworld0system core_0_pif_pms_constrain_world_0_system
func (r *RegisterCore0pifpmsconstrain4Type) SetCore0pifpmsconstrainworld0system(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0systemMask)|(uint32(value)<<RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0systemShift))
}

const (
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0sensitiveShift = 18
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0sensitiveMask  = 0xc0000
)

// GetCore0pifpmsconstrainworld0sensitive core_0_pif_pms_constrain_world_0_sensitive
func (r *RegisterCore0pifpmsconstrain4Type) GetCore0pifpmsconstrainworld0sensitive() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0sensitiveMask) >> RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0sensitiveShift)
}

// SetCore0pifpmsconstrainworld0sensitive core_0_pif_pms_constrain_world_0_sensitive
func (r *RegisterCore0pifpmsconstrain4Type) SetCore0pifpmsconstrainworld0sensitive(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0sensitiveMask)|(uint32(value)<<RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0sensitiveShift))
}

const (
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0interruptShift = 20
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0interruptMask  = 0x300000
)

// GetCore0pifpmsconstrainworld0interrupt core_0_pif_pms_constrain_world_0_interrupt
func (r *RegisterCore0pifpmsconstrain4Type) GetCore0pifpmsconstrainworld0interrupt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0interruptMask) >> RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0interruptShift)
}

// SetCore0pifpmsconstrainworld0interrupt core_0_pif_pms_constrain_world_0_interrupt
func (r *RegisterCore0pifpmsconstrain4Type) SetCore0pifpmsconstrainworld0interrupt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0interruptMask)|(uint32(value)<<RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0interruptShift))
}

const (
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0dmacopyShift = 22
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0dmacopyMask  = 0xc00000
)

// GetCore0pifpmsconstrainworld0dmacopy core_0_pif_pms_constrain_world_0_dma_copy
func (r *RegisterCore0pifpmsconstrain4Type) GetCore0pifpmsconstrainworld0dmacopy() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0dmacopyMask) >> RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0dmacopyShift)
}

// SetCore0pifpmsconstrainworld0dmacopy core_0_pif_pms_constrain_world_0_dma_copy
func (r *RegisterCore0pifpmsconstrain4Type) SetCore0pifpmsconstrainworld0dmacopy(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0dmacopyMask)|(uint32(value)<<RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0dmacopyShift))
}

const (
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cacheconfigShift = 24
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cacheconfigMask  = 0x3000000
)

// GetCore0pifpmsconstrainworld0cacheconfig core_0_pif_pms_constrain_world_0_cache_config
func (r *RegisterCore0pifpmsconstrain4Type) GetCore0pifpmsconstrainworld0cacheconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cacheconfigMask) >> RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cacheconfigShift)
}

// SetCore0pifpmsconstrainworld0cacheconfig core_0_pif_pms_constrain_world_0_cache_config
func (r *RegisterCore0pifpmsconstrain4Type) SetCore0pifpmsconstrainworld0cacheconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cacheconfigMask)|(uint32(value)<<RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0cacheconfigShift))
}

const (
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0adShift = 26
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0adMask  = 0xc000000
)

// GetCore0pifpmsconstrainworld0ad core_0_pif_pms_constrain_world_0_ad
func (r *RegisterCore0pifpmsconstrain4Type) GetCore0pifpmsconstrainworld0ad() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0adMask) >> RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0adShift)
}

// SetCore0pifpmsconstrainworld0ad core_0_pif_pms_constrain_world_0_ad
func (r *RegisterCore0pifpmsconstrain4Type) SetCore0pifpmsconstrainworld0ad(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0adMask)|(uint32(value)<<RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0adShift))
}

const (
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0dioShift = 28
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0dioMask  = 0x30000000
)

// GetCore0pifpmsconstrainworld0dio core_0_pif_pms_constrain_world_0_dio
func (r *RegisterCore0pifpmsconstrain4Type) GetCore0pifpmsconstrainworld0dio() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0dioMask) >> RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0dioShift)
}

// SetCore0pifpmsconstrainworld0dio core_0_pif_pms_constrain_world_0_dio
func (r *RegisterCore0pifpmsconstrain4Type) SetCore0pifpmsconstrainworld0dio(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0dioMask)|(uint32(value)<<RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0dioShift))
}

const (
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0worldcontrollerShift = 30
	RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0worldcontrollerMask  = 0xc0000000
)

// GetCore0pifpmsconstrainworld0worldcontroller core_0_pif_pms_constrain_world_0_world_controller
func (r *RegisterCore0pifpmsconstrain4Type) GetCore0pifpmsconstrainworld0worldcontroller() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0worldcontrollerMask) >> RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0worldcontrollerShift)
}

// SetCore0pifpmsconstrainworld0worldcontroller core_0_pif_pms_constrain_world_0_world_controller
func (r *RegisterCore0pifpmsconstrain4Type) SetCore0pifpmsconstrainworld0worldcontroller(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0worldcontrollerMask)|(uint32(value)<<RegisterCore0pifpmsconstrain4FieldCore0pifpmsconstrainworld0worldcontrollerShift))
}

// RegisterCore0pifpmsconstrain5Type SENSITIVE_CORE_0_PIF_PMS_CONSTRAIN_5_REG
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

// GetCore0pifpmsconstrainworld1uart core_0_pif_pms_constrain_world_1_uart
func (r *RegisterCore0pifpmsconstrain5Type) GetCore0pifpmsconstrainworld1uart() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1uartMask) >> RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1uartShift)
}

// SetCore0pifpmsconstrainworld1uart core_0_pif_pms_constrain_world_1_uart
func (r *RegisterCore0pifpmsconstrain5Type) SetCore0pifpmsconstrainworld1uart(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1uartMask)|(uint32(value)<<RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1uartShift))
}

const (
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1g0spi1Shift = 2
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1g0spi1Mask  = 0xc
)

// GetCore0pifpmsconstrainworld1g0spi1 core_0_pif_pms_constrain_world_1_g0spi_1
func (r *RegisterCore0pifpmsconstrain5Type) GetCore0pifpmsconstrainworld1g0spi1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1g0spi1Mask) >> RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1g0spi1Shift)
}

// SetCore0pifpmsconstrainworld1g0spi1 core_0_pif_pms_constrain_world_1_g0spi_1
func (r *RegisterCore0pifpmsconstrain5Type) SetCore0pifpmsconstrainworld1g0spi1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1g0spi1Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1g0spi1Shift))
}

const (
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1g0spi0Shift = 4
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1g0spi0Mask  = 0x30
)

// GetCore0pifpmsconstrainworld1g0spi0 core_0_pif_pms_constrain_world_1_g0spi_0
func (r *RegisterCore0pifpmsconstrain5Type) GetCore0pifpmsconstrainworld1g0spi0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1g0spi0Mask) >> RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1g0spi0Shift)
}

// SetCore0pifpmsconstrainworld1g0spi0 core_0_pif_pms_constrain_world_1_g0spi_0
func (r *RegisterCore0pifpmsconstrain5Type) SetCore0pifpmsconstrainworld1g0spi0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1g0spi0Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1g0spi0Shift))
}

const (
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1gpioShift = 6
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1gpioMask  = 0xc0
)

// GetCore0pifpmsconstrainworld1gpio core_0_pif_pms_constrain_world_1_gpio
func (r *RegisterCore0pifpmsconstrain5Type) GetCore0pifpmsconstrainworld1gpio() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1gpioMask) >> RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1gpioShift)
}

// SetCore0pifpmsconstrainworld1gpio core_0_pif_pms_constrain_world_1_gpio
func (r *RegisterCore0pifpmsconstrain5Type) SetCore0pifpmsconstrainworld1gpio(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1gpioMask)|(uint32(value)<<RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1gpioShift))
}

const (
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1fe2Shift = 8
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1fe2Mask  = 0x300
)

// GetCore0pifpmsconstrainworld1fe2 core_0_pif_pms_constrain_world_1_fe2
func (r *RegisterCore0pifpmsconstrain5Type) GetCore0pifpmsconstrainworld1fe2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1fe2Mask) >> RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1fe2Shift)
}

// SetCore0pifpmsconstrainworld1fe2 core_0_pif_pms_constrain_world_1_fe2
func (r *RegisterCore0pifpmsconstrain5Type) SetCore0pifpmsconstrainworld1fe2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1fe2Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1fe2Shift))
}

const (
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1feShift = 10
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1feMask  = 0xc00
)

// GetCore0pifpmsconstrainworld1fe core_0_pif_pms_constrain_world_1_fe
func (r *RegisterCore0pifpmsconstrain5Type) GetCore0pifpmsconstrainworld1fe() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1feMask) >> RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1feShift)
}

// SetCore0pifpmsconstrainworld1fe core_0_pif_pms_constrain_world_1_fe
func (r *RegisterCore0pifpmsconstrain5Type) SetCore0pifpmsconstrainworld1fe(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1feMask)|(uint32(value)<<RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1feShift))
}

const (
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1timerShift = 12
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1timerMask  = 0x3000
)

// GetCore0pifpmsconstrainworld1timer core_0_pif_pms_constrain_world_1_timer
func (r *RegisterCore0pifpmsconstrain5Type) GetCore0pifpmsconstrainworld1timer() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1timerMask) >> RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1timerShift)
}

// SetCore0pifpmsconstrainworld1timer core_0_pif_pms_constrain_world_1_timer
func (r *RegisterCore0pifpmsconstrain5Type) SetCore0pifpmsconstrainworld1timer(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1timerMask)|(uint32(value)<<RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1timerShift))
}

const (
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1rtcShift = 14
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1rtcMask  = 0xc000
)

// GetCore0pifpmsconstrainworld1rtc core_0_pif_pms_constrain_world_1_rtc
func (r *RegisterCore0pifpmsconstrain5Type) GetCore0pifpmsconstrainworld1rtc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1rtcMask) >> RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1rtcShift)
}

// SetCore0pifpmsconstrainworld1rtc core_0_pif_pms_constrain_world_1_rtc
func (r *RegisterCore0pifpmsconstrain5Type) SetCore0pifpmsconstrainworld1rtc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1rtcMask)|(uint32(value)<<RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1rtcShift))
}

const (
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1iomuxShift = 16
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1iomuxMask  = 0x30000
)

// GetCore0pifpmsconstrainworld1iomux core_0_pif_pms_constrain_world_1_io_mux
func (r *RegisterCore0pifpmsconstrain5Type) GetCore0pifpmsconstrainworld1iomux() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1iomuxMask) >> RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1iomuxShift)
}

// SetCore0pifpmsconstrainworld1iomux core_0_pif_pms_constrain_world_1_io_mux
func (r *RegisterCore0pifpmsconstrain5Type) SetCore0pifpmsconstrainworld1iomux(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1iomuxMask)|(uint32(value)<<RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1iomuxShift))
}

const (
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1wdgShift = 18
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1wdgMask  = 0xc0000
)

// GetCore0pifpmsconstrainworld1wdg core_0_pif_pms_constrain_world_1_wdg
func (r *RegisterCore0pifpmsconstrain5Type) GetCore0pifpmsconstrainworld1wdg() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1wdgMask) >> RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1wdgShift)
}

// SetCore0pifpmsconstrainworld1wdg core_0_pif_pms_constrain_world_1_wdg
func (r *RegisterCore0pifpmsconstrain5Type) SetCore0pifpmsconstrainworld1wdg(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1wdgMask)|(uint32(value)<<RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1wdgShift))
}

const (
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1miscShift = 24
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1miscMask  = 0x3000000
)

// GetCore0pifpmsconstrainworld1misc core_0_pif_pms_constrain_world_1_misc
func (r *RegisterCore0pifpmsconstrain5Type) GetCore0pifpmsconstrainworld1misc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1miscMask) >> RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1miscShift)
}

// SetCore0pifpmsconstrainworld1misc core_0_pif_pms_constrain_world_1_misc
func (r *RegisterCore0pifpmsconstrain5Type) SetCore0pifpmsconstrainworld1misc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1miscMask)|(uint32(value)<<RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1miscShift))
}

const (
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1i2cShift = 26
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1i2cMask  = 0xc000000
)

// GetCore0pifpmsconstrainworld1i2c core_0_pif_pms_constrain_world_1_i2c
func (r *RegisterCore0pifpmsconstrain5Type) GetCore0pifpmsconstrainworld1i2c() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1i2cMask) >> RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1i2cShift)
}

// SetCore0pifpmsconstrainworld1i2c core_0_pif_pms_constrain_world_1_i2c
func (r *RegisterCore0pifpmsconstrain5Type) SetCore0pifpmsconstrainworld1i2c(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1i2cMask)|(uint32(value)<<RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1i2cShift))
}

const (
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1uart1Shift = 30
	RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1uart1Mask  = 0xc0000000
)

// GetCore0pifpmsconstrainworld1uart1 core_0_pif_pms_constrain_world_1_uart1
func (r *RegisterCore0pifpmsconstrain5Type) GetCore0pifpmsconstrainworld1uart1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1uart1Mask) >> RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1uart1Shift)
}

// SetCore0pifpmsconstrainworld1uart1 core_0_pif_pms_constrain_world_1_uart1
func (r *RegisterCore0pifpmsconstrain5Type) SetCore0pifpmsconstrainworld1uart1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1uart1Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain5FieldCore0pifpmsconstrainworld1uart1Shift))
}

// RegisterCore0pifpmsconstrain6Type SENSITIVE_CORE_0_PIF_PMS_CONSTRAIN_6_REG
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

// GetCore0pifpmsconstrainworld1bt core_0_pif_pms_constrain_world_1_bt
func (r *RegisterCore0pifpmsconstrain6Type) GetCore0pifpmsconstrainworld1bt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1btMask) >> RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1btShift)
}

// SetCore0pifpmsconstrainworld1bt core_0_pif_pms_constrain_world_1_bt
func (r *RegisterCore0pifpmsconstrain6Type) SetCore0pifpmsconstrainworld1bt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1btMask)|(uint32(value)<<RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1btShift))
}

const (
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1i2cext0Shift = 4
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1i2cext0Mask  = 0x30
)

// GetCore0pifpmsconstrainworld1i2cext0 core_0_pif_pms_constrain_world_1_i2c_ext0
func (r *RegisterCore0pifpmsconstrain6Type) GetCore0pifpmsconstrainworld1i2cext0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1i2cext0Mask) >> RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1i2cext0Shift)
}

// SetCore0pifpmsconstrainworld1i2cext0 core_0_pif_pms_constrain_world_1_i2c_ext0
func (r *RegisterCore0pifpmsconstrain6Type) SetCore0pifpmsconstrainworld1i2cext0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1i2cext0Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1i2cext0Shift))
}

const (
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1uhci0Shift = 6
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1uhci0Mask  = 0xc0
)

// GetCore0pifpmsconstrainworld1uhci0 core_0_pif_pms_constrain_world_1_uhci0
func (r *RegisterCore0pifpmsconstrain6Type) GetCore0pifpmsconstrainworld1uhci0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1uhci0Mask) >> RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1uhci0Shift)
}

// SetCore0pifpmsconstrainworld1uhci0 core_0_pif_pms_constrain_world_1_uhci0
func (r *RegisterCore0pifpmsconstrain6Type) SetCore0pifpmsconstrainworld1uhci0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1uhci0Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1uhci0Shift))
}

const (
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1rmtShift = 10
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1rmtMask  = 0xc00
)

// GetCore0pifpmsconstrainworld1rmt core_0_pif_pms_constrain_world_1_rmt
func (r *RegisterCore0pifpmsconstrain6Type) GetCore0pifpmsconstrainworld1rmt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1rmtMask) >> RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1rmtShift)
}

// SetCore0pifpmsconstrainworld1rmt core_0_pif_pms_constrain_world_1_rmt
func (r *RegisterCore0pifpmsconstrain6Type) SetCore0pifpmsconstrainworld1rmt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1rmtMask)|(uint32(value)<<RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1rmtShift))
}

const (
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1ledcShift = 16
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1ledcMask  = 0x30000
)

// GetCore0pifpmsconstrainworld1ledc core_0_pif_pms_constrain_world_1_ledc
func (r *RegisterCore0pifpmsconstrain6Type) GetCore0pifpmsconstrainworld1ledc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1ledcMask) >> RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1ledcShift)
}

// SetCore0pifpmsconstrainworld1ledc core_0_pif_pms_constrain_world_1_ledc
func (r *RegisterCore0pifpmsconstrain6Type) SetCore0pifpmsconstrainworld1ledc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1ledcMask)|(uint32(value)<<RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1ledcShift))
}

const (
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1bbShift = 22
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1bbMask  = 0xc00000
)

// GetCore0pifpmsconstrainworld1bb core_0_pif_pms_constrain_world_1_bb
func (r *RegisterCore0pifpmsconstrain6Type) GetCore0pifpmsconstrainworld1bb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1bbMask) >> RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1bbShift)
}

// SetCore0pifpmsconstrainworld1bb core_0_pif_pms_constrain_world_1_bb
func (r *RegisterCore0pifpmsconstrain6Type) SetCore0pifpmsconstrainworld1bb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1bbMask)|(uint32(value)<<RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1bbShift))
}

const (
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1timergroupShift = 26
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1timergroupMask  = 0xc000000
)

// GetCore0pifpmsconstrainworld1timergroup core_0_pif_pms_constrain_world_1_timergroup
func (r *RegisterCore0pifpmsconstrain6Type) GetCore0pifpmsconstrainworld1timergroup() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1timergroupMask) >> RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1timergroupShift)
}

// SetCore0pifpmsconstrainworld1timergroup core_0_pif_pms_constrain_world_1_timergroup
func (r *RegisterCore0pifpmsconstrain6Type) SetCore0pifpmsconstrainworld1timergroup(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1timergroupMask)|(uint32(value)<<RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1timergroupShift))
}

const (
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1timergroup1Shift = 28
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1timergroup1Mask  = 0x30000000
)

// GetCore0pifpmsconstrainworld1timergroup1 core_0_pif_pms_constrain_world_1_timergroup1
func (r *RegisterCore0pifpmsconstrain6Type) GetCore0pifpmsconstrainworld1timergroup1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1timergroup1Mask) >> RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1timergroup1Shift)
}

// SetCore0pifpmsconstrainworld1timergroup1 core_0_pif_pms_constrain_world_1_timergroup1
func (r *RegisterCore0pifpmsconstrain6Type) SetCore0pifpmsconstrainworld1timergroup1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1timergroup1Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1timergroup1Shift))
}

const (
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1systimerShift = 30
	RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1systimerMask  = 0xc0000000
)

// GetCore0pifpmsconstrainworld1systimer core_0_pif_pms_constrain_world_1_systimer
func (r *RegisterCore0pifpmsconstrain6Type) GetCore0pifpmsconstrainworld1systimer() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1systimerMask) >> RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1systimerShift)
}

// SetCore0pifpmsconstrainworld1systimer core_0_pif_pms_constrain_world_1_systimer
func (r *RegisterCore0pifpmsconstrain6Type) SetCore0pifpmsconstrainworld1systimer(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1systimerMask)|(uint32(value)<<RegisterCore0pifpmsconstrain6FieldCore0pifpmsconstrainworld1systimerShift))
}

// RegisterCore0pifpmsconstrain7Type SENSITIVE_CORE_0_PIF_PMS_CONSTRAIN_7_REG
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

// GetCore0pifpmsconstrainworld1spi2 core_0_pif_pms_constrain_world_1_spi_2
func (r *RegisterCore0pifpmsconstrain7Type) GetCore0pifpmsconstrainworld1spi2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1spi2Mask) >> RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1spi2Shift)
}

// SetCore0pifpmsconstrainworld1spi2 core_0_pif_pms_constrain_world_1_spi_2
func (r *RegisterCore0pifpmsconstrain7Type) SetCore0pifpmsconstrainworld1spi2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1spi2Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1spi2Shift))
}

const (
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1apbctrlShift = 4
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1apbctrlMask  = 0x30
)

// GetCore0pifpmsconstrainworld1apbctrl core_0_pif_pms_constrain_world_1_apb_ctrl
func (r *RegisterCore0pifpmsconstrain7Type) GetCore0pifpmsconstrainworld1apbctrl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1apbctrlMask) >> RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1apbctrlShift)
}

// SetCore0pifpmsconstrainworld1apbctrl core_0_pif_pms_constrain_world_1_apb_ctrl
func (r *RegisterCore0pifpmsconstrain7Type) SetCore0pifpmsconstrainworld1apbctrl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1apbctrlMask)|(uint32(value)<<RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1apbctrlShift))
}

const (
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1canShift = 10
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1canMask  = 0xc00
)

// GetCore0pifpmsconstrainworld1can core_0_pif_pms_constrain_world_1_can
func (r *RegisterCore0pifpmsconstrain7Type) GetCore0pifpmsconstrainworld1can() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1canMask) >> RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1canShift)
}

// SetCore0pifpmsconstrainworld1can core_0_pif_pms_constrain_world_1_can
func (r *RegisterCore0pifpmsconstrain7Type) SetCore0pifpmsconstrainworld1can(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1canMask)|(uint32(value)<<RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1canShift))
}

const (
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1i2s1Shift = 14
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1i2s1Mask  = 0xc000
)

// GetCore0pifpmsconstrainworld1i2s1 core_0_pif_pms_constrain_world_1_i2s1
func (r *RegisterCore0pifpmsconstrain7Type) GetCore0pifpmsconstrainworld1i2s1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1i2s1Mask) >> RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1i2s1Shift)
}

// SetCore0pifpmsconstrainworld1i2s1 core_0_pif_pms_constrain_world_1_i2s1
func (r *RegisterCore0pifpmsconstrain7Type) SetCore0pifpmsconstrainworld1i2s1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1i2s1Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1i2s1Shift))
}

const (
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1rwbtShift = 22
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1rwbtMask  = 0xc00000
)

// GetCore0pifpmsconstrainworld1rwbt core_0_pif_pms_constrain_world_1_rwbt
func (r *RegisterCore0pifpmsconstrain7Type) GetCore0pifpmsconstrainworld1rwbt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1rwbtMask) >> RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1rwbtShift)
}

// SetCore0pifpmsconstrainworld1rwbt core_0_pif_pms_constrain_world_1_rwbt
func (r *RegisterCore0pifpmsconstrain7Type) SetCore0pifpmsconstrainworld1rwbt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1rwbtMask)|(uint32(value)<<RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1rwbtShift))
}

const (
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1wifimacShift = 26
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1wifimacMask  = 0xc000000
)

// GetCore0pifpmsconstrainworld1wifimac core_0_pif_pms_constrain_world_1_wifimac
func (r *RegisterCore0pifpmsconstrain7Type) GetCore0pifpmsconstrainworld1wifimac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1wifimacMask) >> RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1wifimacShift)
}

// SetCore0pifpmsconstrainworld1wifimac core_0_pif_pms_constrain_world_1_wifimac
func (r *RegisterCore0pifpmsconstrain7Type) SetCore0pifpmsconstrainworld1wifimac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1wifimacMask)|(uint32(value)<<RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1wifimacShift))
}

const (
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1pwrShift = 28
	RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1pwrMask  = 0x30000000
)

// GetCore0pifpmsconstrainworld1pwr core_0_pif_pms_constrain_world_1_pwr
func (r *RegisterCore0pifpmsconstrain7Type) GetCore0pifpmsconstrainworld1pwr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1pwrMask) >> RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1pwrShift)
}

// SetCore0pifpmsconstrainworld1pwr core_0_pif_pms_constrain_world_1_pwr
func (r *RegisterCore0pifpmsconstrain7Type) SetCore0pifpmsconstrainworld1pwr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1pwrMask)|(uint32(value)<<RegisterCore0pifpmsconstrain7FieldCore0pifpmsconstrainworld1pwrShift))
}

// RegisterCore0pifpmsconstrain8Type SENSITIVE_CORE_0_PIF_PMS_CONSTRAIN_8_REG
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
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1usbwrapShift = 2
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1usbwrapMask  = 0xc
)

// GetCore0pifpmsconstrainworld1usbwrap core_0_pif_pms_constrain_world_1_usb_wrap
func (r *RegisterCore0pifpmsconstrain8Type) GetCore0pifpmsconstrainworld1usbwrap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1usbwrapMask) >> RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1usbwrapShift)
}

// SetCore0pifpmsconstrainworld1usbwrap core_0_pif_pms_constrain_world_1_usb_wrap
func (r *RegisterCore0pifpmsconstrain8Type) SetCore0pifpmsconstrainworld1usbwrap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1usbwrapMask)|(uint32(value)<<RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1usbwrapShift))
}

const (
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cryptoperiShift = 4
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cryptoperiMask  = 0x30
)

// GetCore0pifpmsconstrainworld1cryptoperi core_0_pif_pms_constrain_world_1_crypto_peri
func (r *RegisterCore0pifpmsconstrain8Type) GetCore0pifpmsconstrainworld1cryptoperi() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cryptoperiMask) >> RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cryptoperiShift)
}

// SetCore0pifpmsconstrainworld1cryptoperi core_0_pif_pms_constrain_world_1_crypto_peri
func (r *RegisterCore0pifpmsconstrain8Type) SetCore0pifpmsconstrainworld1cryptoperi(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cryptoperiMask)|(uint32(value)<<RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cryptoperiShift))
}

const (
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cryptodmaShift = 6
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cryptodmaMask  = 0xc0
)

// GetCore0pifpmsconstrainworld1cryptodma core_0_pif_pms_constrain_world_1_crypto_dma
func (r *RegisterCore0pifpmsconstrain8Type) GetCore0pifpmsconstrainworld1cryptodma() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cryptodmaMask) >> RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cryptodmaShift)
}

// SetCore0pifpmsconstrainworld1cryptodma core_0_pif_pms_constrain_world_1_crypto_dma
func (r *RegisterCore0pifpmsconstrain8Type) SetCore0pifpmsconstrainworld1cryptodma(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cryptodmaMask)|(uint32(value)<<RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cryptodmaShift))
}

const (
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1apbadcShift = 8
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1apbadcMask  = 0x300
)

// GetCore0pifpmsconstrainworld1apbadc core_0_pif_pms_constrain_world_1_apb_adc
func (r *RegisterCore0pifpmsconstrain8Type) GetCore0pifpmsconstrainworld1apbadc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1apbadcMask) >> RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1apbadcShift)
}

// SetCore0pifpmsconstrainworld1apbadc core_0_pif_pms_constrain_world_1_apb_adc
func (r *RegisterCore0pifpmsconstrain8Type) SetCore0pifpmsconstrainworld1apbadc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1apbadcMask)|(uint32(value)<<RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1apbadcShift))
}

const (
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1btpwrShift = 12
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1btpwrMask  = 0x3000
)

// GetCore0pifpmsconstrainworld1btpwr core_0_pif_pms_constrain_world_1_bt_pwr
func (r *RegisterCore0pifpmsconstrain8Type) GetCore0pifpmsconstrainworld1btpwr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1btpwrMask) >> RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1btpwrShift)
}

// SetCore0pifpmsconstrainworld1btpwr core_0_pif_pms_constrain_world_1_bt_pwr
func (r *RegisterCore0pifpmsconstrain8Type) SetCore0pifpmsconstrainworld1btpwr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1btpwrMask)|(uint32(value)<<RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1btpwrShift))
}

const (
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1usbdeviceShift = 14
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1usbdeviceMask  = 0xc000
)

// GetCore0pifpmsconstrainworld1usbdevice core_0_pif_pms_constrain_world_1_usb_device
func (r *RegisterCore0pifpmsconstrain8Type) GetCore0pifpmsconstrainworld1usbdevice() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1usbdeviceMask) >> RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1usbdeviceShift)
}

// SetCore0pifpmsconstrainworld1usbdevice core_0_pif_pms_constrain_world_1_usb_device
func (r *RegisterCore0pifpmsconstrain8Type) SetCore0pifpmsconstrainworld1usbdevice(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1usbdeviceMask)|(uint32(value)<<RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1usbdeviceShift))
}

const (
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1systemShift = 16
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1systemMask  = 0x30000
)

// GetCore0pifpmsconstrainworld1system core_0_pif_pms_constrain_world_1_system
func (r *RegisterCore0pifpmsconstrain8Type) GetCore0pifpmsconstrainworld1system() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1systemMask) >> RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1systemShift)
}

// SetCore0pifpmsconstrainworld1system core_0_pif_pms_constrain_world_1_system
func (r *RegisterCore0pifpmsconstrain8Type) SetCore0pifpmsconstrainworld1system(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1systemMask)|(uint32(value)<<RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1systemShift))
}

const (
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1sensitiveShift = 18
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1sensitiveMask  = 0xc0000
)

// GetCore0pifpmsconstrainworld1sensitive core_0_pif_pms_constrain_world_1_sensitive
func (r *RegisterCore0pifpmsconstrain8Type) GetCore0pifpmsconstrainworld1sensitive() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1sensitiveMask) >> RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1sensitiveShift)
}

// SetCore0pifpmsconstrainworld1sensitive core_0_pif_pms_constrain_world_1_sensitive
func (r *RegisterCore0pifpmsconstrain8Type) SetCore0pifpmsconstrainworld1sensitive(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1sensitiveMask)|(uint32(value)<<RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1sensitiveShift))
}

const (
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1interruptShift = 20
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1interruptMask  = 0x300000
)

// GetCore0pifpmsconstrainworld1interrupt core_0_pif_pms_constrain_world_1_interrupt
func (r *RegisterCore0pifpmsconstrain8Type) GetCore0pifpmsconstrainworld1interrupt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1interruptMask) >> RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1interruptShift)
}

// SetCore0pifpmsconstrainworld1interrupt core_0_pif_pms_constrain_world_1_interrupt
func (r *RegisterCore0pifpmsconstrain8Type) SetCore0pifpmsconstrainworld1interrupt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1interruptMask)|(uint32(value)<<RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1interruptShift))
}

const (
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1dmacopyShift = 22
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1dmacopyMask  = 0xc00000
)

// GetCore0pifpmsconstrainworld1dmacopy core_0_pif_pms_constrain_world_1_dma_copy
func (r *RegisterCore0pifpmsconstrain8Type) GetCore0pifpmsconstrainworld1dmacopy() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1dmacopyMask) >> RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1dmacopyShift)
}

// SetCore0pifpmsconstrainworld1dmacopy core_0_pif_pms_constrain_world_1_dma_copy
func (r *RegisterCore0pifpmsconstrain8Type) SetCore0pifpmsconstrainworld1dmacopy(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1dmacopyMask)|(uint32(value)<<RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1dmacopyShift))
}

const (
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cacheconfigShift = 24
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cacheconfigMask  = 0x3000000
)

// GetCore0pifpmsconstrainworld1cacheconfig core_0_pif_pms_constrain_world_1_cache_config
func (r *RegisterCore0pifpmsconstrain8Type) GetCore0pifpmsconstrainworld1cacheconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cacheconfigMask) >> RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cacheconfigShift)
}

// SetCore0pifpmsconstrainworld1cacheconfig core_0_pif_pms_constrain_world_1_cache_config
func (r *RegisterCore0pifpmsconstrain8Type) SetCore0pifpmsconstrainworld1cacheconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cacheconfigMask)|(uint32(value)<<RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1cacheconfigShift))
}

const (
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1adShift = 26
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1adMask  = 0xc000000
)

// GetCore0pifpmsconstrainworld1ad core_0_pif_pms_constrain_world_1_ad
func (r *RegisterCore0pifpmsconstrain8Type) GetCore0pifpmsconstrainworld1ad() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1adMask) >> RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1adShift)
}

// SetCore0pifpmsconstrainworld1ad core_0_pif_pms_constrain_world_1_ad
func (r *RegisterCore0pifpmsconstrain8Type) SetCore0pifpmsconstrainworld1ad(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1adMask)|(uint32(value)<<RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1adShift))
}

const (
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1dioShift = 28
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1dioMask  = 0x30000000
)

// GetCore0pifpmsconstrainworld1dio core_0_pif_pms_constrain_world_1_dio
func (r *RegisterCore0pifpmsconstrain8Type) GetCore0pifpmsconstrainworld1dio() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1dioMask) >> RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1dioShift)
}

// SetCore0pifpmsconstrainworld1dio core_0_pif_pms_constrain_world_1_dio
func (r *RegisterCore0pifpmsconstrain8Type) SetCore0pifpmsconstrainworld1dio(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1dioMask)|(uint32(value)<<RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1dioShift))
}

const (
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1worldcontrollerShift = 30
	RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1worldcontrollerMask  = 0xc0000000
)

// GetCore0pifpmsconstrainworld1worldcontroller core_0_pif_pms_constrain_world_1_world_controller
func (r *RegisterCore0pifpmsconstrain8Type) GetCore0pifpmsconstrainworld1worldcontroller() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1worldcontrollerMask) >> RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1worldcontrollerShift)
}

// SetCore0pifpmsconstrainworld1worldcontroller core_0_pif_pms_constrain_world_1_world_controller
func (r *RegisterCore0pifpmsconstrain8Type) SetCore0pifpmsconstrainworld1worldcontroller(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1worldcontrollerMask)|(uint32(value)<<RegisterCore0pifpmsconstrain8FieldCore0pifpmsconstrainworld1worldcontrollerShift))
}

// RegisterCore0pifpmsconstrain9Type SENSITIVE_CORE_0_PIF_PMS_CONSTRAIN_9_REG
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

// GetCore0pifpmsconstrainrtcfastspltaddrworld0 core_0_pif_pms_constrain_rtcfast_spltaddr_world_0
func (r *RegisterCore0pifpmsconstrain9Type) GetCore0pifpmsconstrainrtcfastspltaddrworld0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain9FieldCore0pifpmsconstrainrtcfastspltaddrworld0Mask) >> RegisterCore0pifpmsconstrain9FieldCore0pifpmsconstrainrtcfastspltaddrworld0Shift)
}

// SetCore0pifpmsconstrainrtcfastspltaddrworld0 core_0_pif_pms_constrain_rtcfast_spltaddr_world_0
func (r *RegisterCore0pifpmsconstrain9Type) SetCore0pifpmsconstrainrtcfastspltaddrworld0(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain9FieldCore0pifpmsconstrainrtcfastspltaddrworld0Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain9FieldCore0pifpmsconstrainrtcfastspltaddrworld0Shift))
}

const (
	RegisterCore0pifpmsconstrain9FieldCore0pifpmsconstrainrtcfastspltaddrworld1Shift = 11
	RegisterCore0pifpmsconstrain9FieldCore0pifpmsconstrainrtcfastspltaddrworld1Mask  = 0x3ff800
)

// GetCore0pifpmsconstrainrtcfastspltaddrworld1 core_0_pif_pms_constrain_rtcfast_spltaddr_world_1
func (r *RegisterCore0pifpmsconstrain9Type) GetCore0pifpmsconstrainrtcfastspltaddrworld1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain9FieldCore0pifpmsconstrainrtcfastspltaddrworld1Mask) >> RegisterCore0pifpmsconstrain9FieldCore0pifpmsconstrainrtcfastspltaddrworld1Shift)
}

// SetCore0pifpmsconstrainrtcfastspltaddrworld1 core_0_pif_pms_constrain_rtcfast_spltaddr_world_1
func (r *RegisterCore0pifpmsconstrain9Type) SetCore0pifpmsconstrainrtcfastspltaddrworld1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain9FieldCore0pifpmsconstrainrtcfastspltaddrworld1Mask)|(uint32(value)<<RegisterCore0pifpmsconstrain9FieldCore0pifpmsconstrainrtcfastspltaddrworld1Shift))
}

// RegisterCore0pifpmsconstrain10Type SENSITIVE_CORE_0_PIF_PMS_CONSTRAIN_10_REG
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

// GetCore0pifpmsconstrainrtcfastworld0l core_0_pif_pms_constrain_rtcfast_world_0_l
func (r *RegisterCore0pifpmsconstrain10Type) GetCore0pifpmsconstrainrtcfastworld0l() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld0lMask) >> RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld0lShift)
}

// SetCore0pifpmsconstrainrtcfastworld0l core_0_pif_pms_constrain_rtcfast_world_0_l
func (r *RegisterCore0pifpmsconstrain10Type) SetCore0pifpmsconstrainrtcfastworld0l(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld0lMask)|(uint32(value)<<RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld0lShift))
}

const (
	RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld0hShift = 3
	RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld0hMask  = 0x38
)

// GetCore0pifpmsconstrainrtcfastworld0h core_0_pif_pms_constrain_rtcfast_world_0_h
func (r *RegisterCore0pifpmsconstrain10Type) GetCore0pifpmsconstrainrtcfastworld0h() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld0hMask) >> RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld0hShift)
}

// SetCore0pifpmsconstrainrtcfastworld0h core_0_pif_pms_constrain_rtcfast_world_0_h
func (r *RegisterCore0pifpmsconstrain10Type) SetCore0pifpmsconstrainrtcfastworld0h(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld0hMask)|(uint32(value)<<RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld0hShift))
}

const (
	RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld1lShift = 6
	RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld1lMask  = 0x1c0
)

// GetCore0pifpmsconstrainrtcfastworld1l core_0_pif_pms_constrain_rtcfast_world_1_l
func (r *RegisterCore0pifpmsconstrain10Type) GetCore0pifpmsconstrainrtcfastworld1l() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld1lMask) >> RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld1lShift)
}

// SetCore0pifpmsconstrainrtcfastworld1l core_0_pif_pms_constrain_rtcfast_world_1_l
func (r *RegisterCore0pifpmsconstrain10Type) SetCore0pifpmsconstrainrtcfastworld1l(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld1lMask)|(uint32(value)<<RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld1lShift))
}

const (
	RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld1hShift = 9
	RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld1hMask  = 0xe00
)

// GetCore0pifpmsconstrainrtcfastworld1h core_0_pif_pms_constrain_rtcfast_world_1_h
func (r *RegisterCore0pifpmsconstrain10Type) GetCore0pifpmsconstrainrtcfastworld1h() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld1hMask) >> RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld1hShift)
}

// SetCore0pifpmsconstrainrtcfastworld1h core_0_pif_pms_constrain_rtcfast_world_1_h
func (r *RegisterCore0pifpmsconstrain10Type) SetCore0pifpmsconstrainrtcfastworld1h(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld1hMask)|(uint32(value)<<RegisterCore0pifpmsconstrain10FieldCore0pifpmsconstrainrtcfastworld1hShift))
}

// RegisterRegionpmsconstrain0Type SENSITIVE_REGION_PMS_CONSTRAIN_0_REG
type RegisterRegionpmsconstrain0Type uint32

func (r *RegisterRegionpmsconstrain0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegionpmsconstrain0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegionpmsconstrain0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegionpmsconstrain0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegionpmsconstrain0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegionpmsconstrain0FieldRegionpmsconstrainlockShift = 0
	RegisterRegionpmsconstrain0FieldRegionpmsconstrainlockMask  = 0x1
)

// GetRegionpmsconstrainlock region_pms_constrain_lock
func (r *RegisterRegionpmsconstrain0Type) GetRegionpmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRegionpmsconstrain0FieldRegionpmsconstrainlockMask) != 0
}

// SetRegionpmsconstrainlock region_pms_constrain_lock
func (r *RegisterRegionpmsconstrain0Type) SetRegionpmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRegionpmsconstrain0FieldRegionpmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRegionpmsconstrain0FieldRegionpmsconstrainlockMask)
	}
}

// RegisterRegionpmsconstrain1Type SENSITIVE_REGION_PMS_CONSTRAIN_1_REG
type RegisterRegionpmsconstrain1Type uint32

func (r *RegisterRegionpmsconstrain1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegionpmsconstrain1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegionpmsconstrain1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegionpmsconstrain1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegionpmsconstrain1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area0Shift = 0
	RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area0Mask  = 0x3
)

// GetRegionpmsconstrainworld0area0 region_pms_constrain_world_0_area_0
func (r *RegisterRegionpmsconstrain1Type) GetRegionpmsconstrainworld0area0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area0Mask) >> RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area0Shift)
}

// SetRegionpmsconstrainworld0area0 region_pms_constrain_world_0_area_0
func (r *RegisterRegionpmsconstrain1Type) SetRegionpmsconstrainworld0area0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area0Mask)|(uint32(value)<<RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area0Shift))
}

const (
	RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area1Shift = 2
	RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area1Mask  = 0xc
)

// GetRegionpmsconstrainworld0area1 region_pms_constrain_world_0_area_1
func (r *RegisterRegionpmsconstrain1Type) GetRegionpmsconstrainworld0area1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area1Mask) >> RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area1Shift)
}

// SetRegionpmsconstrainworld0area1 region_pms_constrain_world_0_area_1
func (r *RegisterRegionpmsconstrain1Type) SetRegionpmsconstrainworld0area1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area1Mask)|(uint32(value)<<RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area1Shift))
}

const (
	RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area2Shift = 4
	RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area2Mask  = 0x30
)

// GetRegionpmsconstrainworld0area2 region_pms_constrain_world_0_area_2
func (r *RegisterRegionpmsconstrain1Type) GetRegionpmsconstrainworld0area2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area2Mask) >> RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area2Shift)
}

// SetRegionpmsconstrainworld0area2 region_pms_constrain_world_0_area_2
func (r *RegisterRegionpmsconstrain1Type) SetRegionpmsconstrainworld0area2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area2Mask)|(uint32(value)<<RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area2Shift))
}

const (
	RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area3Shift = 6
	RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area3Mask  = 0xc0
)

// GetRegionpmsconstrainworld0area3 region_pms_constrain_world_0_area_3
func (r *RegisterRegionpmsconstrain1Type) GetRegionpmsconstrainworld0area3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area3Mask) >> RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area3Shift)
}

// SetRegionpmsconstrainworld0area3 region_pms_constrain_world_0_area_3
func (r *RegisterRegionpmsconstrain1Type) SetRegionpmsconstrainworld0area3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area3Mask)|(uint32(value)<<RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area3Shift))
}

const (
	RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area4Shift = 8
	RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area4Mask  = 0x300
)

// GetRegionpmsconstrainworld0area4 region_pms_constrain_world_0_area_4
func (r *RegisterRegionpmsconstrain1Type) GetRegionpmsconstrainworld0area4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area4Mask) >> RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area4Shift)
}

// SetRegionpmsconstrainworld0area4 region_pms_constrain_world_0_area_4
func (r *RegisterRegionpmsconstrain1Type) SetRegionpmsconstrainworld0area4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area4Mask)|(uint32(value)<<RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area4Shift))
}

const (
	RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area5Shift = 10
	RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area5Mask  = 0xc00
)

// GetRegionpmsconstrainworld0area5 region_pms_constrain_world_0_area_5
func (r *RegisterRegionpmsconstrain1Type) GetRegionpmsconstrainworld0area5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area5Mask) >> RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area5Shift)
}

// SetRegionpmsconstrainworld0area5 region_pms_constrain_world_0_area_5
func (r *RegisterRegionpmsconstrain1Type) SetRegionpmsconstrainworld0area5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area5Mask)|(uint32(value)<<RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area5Shift))
}

const (
	RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area6Shift = 12
	RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area6Mask  = 0x3000
)

// GetRegionpmsconstrainworld0area6 region_pms_constrain_world_0_area_6
func (r *RegisterRegionpmsconstrain1Type) GetRegionpmsconstrainworld0area6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area6Mask) >> RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area6Shift)
}

// SetRegionpmsconstrainworld0area6 region_pms_constrain_world_0_area_6
func (r *RegisterRegionpmsconstrain1Type) SetRegionpmsconstrainworld0area6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area6Mask)|(uint32(value)<<RegisterRegionpmsconstrain1FieldRegionpmsconstrainworld0area6Shift))
}

// RegisterRegionpmsconstrain2Type SENSITIVE_REGION_PMS_CONSTRAIN_2_REG
type RegisterRegionpmsconstrain2Type uint32

func (r *RegisterRegionpmsconstrain2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegionpmsconstrain2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegionpmsconstrain2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegionpmsconstrain2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegionpmsconstrain2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area0Shift = 0
	RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area0Mask  = 0x3
)

// GetRegionpmsconstrainworld1area0 region_pms_constrain_world_1_area_0
func (r *RegisterRegionpmsconstrain2Type) GetRegionpmsconstrainworld1area0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area0Mask) >> RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area0Shift)
}

// SetRegionpmsconstrainworld1area0 region_pms_constrain_world_1_area_0
func (r *RegisterRegionpmsconstrain2Type) SetRegionpmsconstrainworld1area0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area0Mask)|(uint32(value)<<RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area0Shift))
}

const (
	RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area1Shift = 2
	RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area1Mask  = 0xc
)

// GetRegionpmsconstrainworld1area1 region_pms_constrain_world_1_area_1
func (r *RegisterRegionpmsconstrain2Type) GetRegionpmsconstrainworld1area1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area1Mask) >> RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area1Shift)
}

// SetRegionpmsconstrainworld1area1 region_pms_constrain_world_1_area_1
func (r *RegisterRegionpmsconstrain2Type) SetRegionpmsconstrainworld1area1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area1Mask)|(uint32(value)<<RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area1Shift))
}

const (
	RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area2Shift = 4
	RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area2Mask  = 0x30
)

// GetRegionpmsconstrainworld1area2 region_pms_constrain_world_1_area_2
func (r *RegisterRegionpmsconstrain2Type) GetRegionpmsconstrainworld1area2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area2Mask) >> RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area2Shift)
}

// SetRegionpmsconstrainworld1area2 region_pms_constrain_world_1_area_2
func (r *RegisterRegionpmsconstrain2Type) SetRegionpmsconstrainworld1area2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area2Mask)|(uint32(value)<<RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area2Shift))
}

const (
	RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area3Shift = 6
	RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area3Mask  = 0xc0
)

// GetRegionpmsconstrainworld1area3 region_pms_constrain_world_1_area_3
func (r *RegisterRegionpmsconstrain2Type) GetRegionpmsconstrainworld1area3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area3Mask) >> RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area3Shift)
}

// SetRegionpmsconstrainworld1area3 region_pms_constrain_world_1_area_3
func (r *RegisterRegionpmsconstrain2Type) SetRegionpmsconstrainworld1area3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area3Mask)|(uint32(value)<<RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area3Shift))
}

const (
	RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area4Shift = 8
	RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area4Mask  = 0x300
)

// GetRegionpmsconstrainworld1area4 region_pms_constrain_world_1_area_4
func (r *RegisterRegionpmsconstrain2Type) GetRegionpmsconstrainworld1area4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area4Mask) >> RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area4Shift)
}

// SetRegionpmsconstrainworld1area4 region_pms_constrain_world_1_area_4
func (r *RegisterRegionpmsconstrain2Type) SetRegionpmsconstrainworld1area4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area4Mask)|(uint32(value)<<RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area4Shift))
}

const (
	RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area5Shift = 10
	RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area5Mask  = 0xc00
)

// GetRegionpmsconstrainworld1area5 region_pms_constrain_world_1_area_5
func (r *RegisterRegionpmsconstrain2Type) GetRegionpmsconstrainworld1area5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area5Mask) >> RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area5Shift)
}

// SetRegionpmsconstrainworld1area5 region_pms_constrain_world_1_area_5
func (r *RegisterRegionpmsconstrain2Type) SetRegionpmsconstrainworld1area5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area5Mask)|(uint32(value)<<RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area5Shift))
}

const (
	RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area6Shift = 12
	RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area6Mask  = 0x3000
)

// GetRegionpmsconstrainworld1area6 region_pms_constrain_world_1_area_6
func (r *RegisterRegionpmsconstrain2Type) GetRegionpmsconstrainworld1area6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area6Mask) >> RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area6Shift)
}

// SetRegionpmsconstrainworld1area6 region_pms_constrain_world_1_area_6
func (r *RegisterRegionpmsconstrain2Type) SetRegionpmsconstrainworld1area6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area6Mask)|(uint32(value)<<RegisterRegionpmsconstrain2FieldRegionpmsconstrainworld1area6Shift))
}

// RegisterRegionpmsconstrain3Type SENSITIVE_REGION_PMS_CONSTRAIN_3_REG
type RegisterRegionpmsconstrain3Type uint32

func (r *RegisterRegionpmsconstrain3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegionpmsconstrain3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegionpmsconstrain3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegionpmsconstrain3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegionpmsconstrain3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegionpmsconstrain3FieldRegionpmsconstrainaddr0Shift = 0
	RegisterRegionpmsconstrain3FieldRegionpmsconstrainaddr0Mask  = 0x3fffffff
)

// GetRegionpmsconstrainaddr0 region_pms_constrain_addr_0
func (r *RegisterRegionpmsconstrain3Type) GetRegionpmsconstrainaddr0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegionpmsconstrain3FieldRegionpmsconstrainaddr0Mask) >> RegisterRegionpmsconstrain3FieldRegionpmsconstrainaddr0Shift)
}

// SetRegionpmsconstrainaddr0 region_pms_constrain_addr_0
func (r *RegisterRegionpmsconstrain3Type) SetRegionpmsconstrainaddr0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegionpmsconstrain3FieldRegionpmsconstrainaddr0Mask)|(uint32(value)<<RegisterRegionpmsconstrain3FieldRegionpmsconstrainaddr0Shift))
}

// RegisterRegionpmsconstrain4Type SENSITIVE_REGION_PMS_CONSTRAIN_4_REG
type RegisterRegionpmsconstrain4Type uint32

func (r *RegisterRegionpmsconstrain4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegionpmsconstrain4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegionpmsconstrain4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegionpmsconstrain4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegionpmsconstrain4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegionpmsconstrain4FieldRegionpmsconstrainaddr1Shift = 0
	RegisterRegionpmsconstrain4FieldRegionpmsconstrainaddr1Mask  = 0x3fffffff
)

// GetRegionpmsconstrainaddr1 region_pms_constrain_addr_1
func (r *RegisterRegionpmsconstrain4Type) GetRegionpmsconstrainaddr1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegionpmsconstrain4FieldRegionpmsconstrainaddr1Mask) >> RegisterRegionpmsconstrain4FieldRegionpmsconstrainaddr1Shift)
}

// SetRegionpmsconstrainaddr1 region_pms_constrain_addr_1
func (r *RegisterRegionpmsconstrain4Type) SetRegionpmsconstrainaddr1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegionpmsconstrain4FieldRegionpmsconstrainaddr1Mask)|(uint32(value)<<RegisterRegionpmsconstrain4FieldRegionpmsconstrainaddr1Shift))
}

// RegisterRegionpmsconstrain5Type SENSITIVE_REGION_PMS_CONSTRAIN_5_REG
type RegisterRegionpmsconstrain5Type uint32

func (r *RegisterRegionpmsconstrain5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegionpmsconstrain5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegionpmsconstrain5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegionpmsconstrain5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegionpmsconstrain5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegionpmsconstrain5FieldRegionpmsconstrainaddr2Shift = 0
	RegisterRegionpmsconstrain5FieldRegionpmsconstrainaddr2Mask  = 0x3fffffff
)

// GetRegionpmsconstrainaddr2 region_pms_constrain_addr_2
func (r *RegisterRegionpmsconstrain5Type) GetRegionpmsconstrainaddr2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegionpmsconstrain5FieldRegionpmsconstrainaddr2Mask) >> RegisterRegionpmsconstrain5FieldRegionpmsconstrainaddr2Shift)
}

// SetRegionpmsconstrainaddr2 region_pms_constrain_addr_2
func (r *RegisterRegionpmsconstrain5Type) SetRegionpmsconstrainaddr2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegionpmsconstrain5FieldRegionpmsconstrainaddr2Mask)|(uint32(value)<<RegisterRegionpmsconstrain5FieldRegionpmsconstrainaddr2Shift))
}

// RegisterRegionpmsconstrain6Type SENSITIVE_REGION_PMS_CONSTRAIN_6_REG
type RegisterRegionpmsconstrain6Type uint32

func (r *RegisterRegionpmsconstrain6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegionpmsconstrain6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegionpmsconstrain6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegionpmsconstrain6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegionpmsconstrain6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegionpmsconstrain6FieldRegionpmsconstrainaddr3Shift = 0
	RegisterRegionpmsconstrain6FieldRegionpmsconstrainaddr3Mask  = 0x3fffffff
)

// GetRegionpmsconstrainaddr3 region_pms_constrain_addr_3
func (r *RegisterRegionpmsconstrain6Type) GetRegionpmsconstrainaddr3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegionpmsconstrain6FieldRegionpmsconstrainaddr3Mask) >> RegisterRegionpmsconstrain6FieldRegionpmsconstrainaddr3Shift)
}

// SetRegionpmsconstrainaddr3 region_pms_constrain_addr_3
func (r *RegisterRegionpmsconstrain6Type) SetRegionpmsconstrainaddr3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegionpmsconstrain6FieldRegionpmsconstrainaddr3Mask)|(uint32(value)<<RegisterRegionpmsconstrain6FieldRegionpmsconstrainaddr3Shift))
}

// RegisterRegionpmsconstrain7Type SENSITIVE_REGION_PMS_CONSTRAIN_7_REG
type RegisterRegionpmsconstrain7Type uint32

func (r *RegisterRegionpmsconstrain7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegionpmsconstrain7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegionpmsconstrain7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegionpmsconstrain7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegionpmsconstrain7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegionpmsconstrain7FieldRegionpmsconstrainaddr4Shift = 0
	RegisterRegionpmsconstrain7FieldRegionpmsconstrainaddr4Mask  = 0x3fffffff
)

// GetRegionpmsconstrainaddr4 region_pms_constrain_addr_4
func (r *RegisterRegionpmsconstrain7Type) GetRegionpmsconstrainaddr4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegionpmsconstrain7FieldRegionpmsconstrainaddr4Mask) >> RegisterRegionpmsconstrain7FieldRegionpmsconstrainaddr4Shift)
}

// SetRegionpmsconstrainaddr4 region_pms_constrain_addr_4
func (r *RegisterRegionpmsconstrain7Type) SetRegionpmsconstrainaddr4(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegionpmsconstrain7FieldRegionpmsconstrainaddr4Mask)|(uint32(value)<<RegisterRegionpmsconstrain7FieldRegionpmsconstrainaddr4Shift))
}

// RegisterRegionpmsconstrain8Type SENSITIVE_REGION_PMS_CONSTRAIN_8_REG
type RegisterRegionpmsconstrain8Type uint32

func (r *RegisterRegionpmsconstrain8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegionpmsconstrain8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegionpmsconstrain8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegionpmsconstrain8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegionpmsconstrain8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegionpmsconstrain8FieldRegionpmsconstrainaddr5Shift = 0
	RegisterRegionpmsconstrain8FieldRegionpmsconstrainaddr5Mask  = 0x3fffffff
)

// GetRegionpmsconstrainaddr5 region_pms_constrain_addr_5
func (r *RegisterRegionpmsconstrain8Type) GetRegionpmsconstrainaddr5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegionpmsconstrain8FieldRegionpmsconstrainaddr5Mask) >> RegisterRegionpmsconstrain8FieldRegionpmsconstrainaddr5Shift)
}

// SetRegionpmsconstrainaddr5 region_pms_constrain_addr_5
func (r *RegisterRegionpmsconstrain8Type) SetRegionpmsconstrainaddr5(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegionpmsconstrain8FieldRegionpmsconstrainaddr5Mask)|(uint32(value)<<RegisterRegionpmsconstrain8FieldRegionpmsconstrainaddr5Shift))
}

// RegisterRegionpmsconstrain9Type SENSITIVE_REGION_PMS_CONSTRAIN_9_REG
type RegisterRegionpmsconstrain9Type uint32

func (r *RegisterRegionpmsconstrain9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegionpmsconstrain9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegionpmsconstrain9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegionpmsconstrain9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegionpmsconstrain9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegionpmsconstrain9FieldRegionpmsconstrainaddr6Shift = 0
	RegisterRegionpmsconstrain9FieldRegionpmsconstrainaddr6Mask  = 0x3fffffff
)

// GetRegionpmsconstrainaddr6 region_pms_constrain_addr_6
func (r *RegisterRegionpmsconstrain9Type) GetRegionpmsconstrainaddr6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegionpmsconstrain9FieldRegionpmsconstrainaddr6Mask) >> RegisterRegionpmsconstrain9FieldRegionpmsconstrainaddr6Shift)
}

// SetRegionpmsconstrainaddr6 region_pms_constrain_addr_6
func (r *RegisterRegionpmsconstrain9Type) SetRegionpmsconstrainaddr6(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegionpmsconstrain9FieldRegionpmsconstrainaddr6Mask)|(uint32(value)<<RegisterRegionpmsconstrain9FieldRegionpmsconstrainaddr6Shift))
}

// RegisterRegionpmsconstrain10Type SENSITIVE_REGION_PMS_CONSTRAIN_10_REG
type RegisterRegionpmsconstrain10Type uint32

func (r *RegisterRegionpmsconstrain10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRegionpmsconstrain10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRegionpmsconstrain10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRegionpmsconstrain10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRegionpmsconstrain10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRegionpmsconstrain10FieldRegionpmsconstrainaddr7Shift = 0
	RegisterRegionpmsconstrain10FieldRegionpmsconstrainaddr7Mask  = 0x3fffffff
)

// GetRegionpmsconstrainaddr7 region_pms_constrain_addr_7
func (r *RegisterRegionpmsconstrain10Type) GetRegionpmsconstrainaddr7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRegionpmsconstrain10FieldRegionpmsconstrainaddr7Mask) >> RegisterRegionpmsconstrain10FieldRegionpmsconstrainaddr7Shift)
}

// SetRegionpmsconstrainaddr7 region_pms_constrain_addr_7
func (r *RegisterRegionpmsconstrain10Type) SetRegionpmsconstrainaddr7(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRegionpmsconstrain10FieldRegionpmsconstrainaddr7Mask)|(uint32(value)<<RegisterRegionpmsconstrain10FieldRegionpmsconstrainaddr7Shift))
}

// RegisterCore0pifpmsmonitor0Type SENSITIVE_CORE_0_PIF_PMS_MONITOR_0_REG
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

// GetCore0pifpmsmonitorlock core_0_pif_pms_monitor_lock
func (r *RegisterCore0pifpmsmonitor0Type) GetCore0pifpmsmonitorlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitor0FieldCore0pifpmsmonitorlockMask) != 0
}

// SetCore0pifpmsmonitorlock core_0_pif_pms_monitor_lock
func (r *RegisterCore0pifpmsmonitor0Type) SetCore0pifpmsmonitorlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0pifpmsmonitor0FieldCore0pifpmsmonitorlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsmonitor0FieldCore0pifpmsmonitorlockMask)
	}
}

// RegisterCore0pifpmsmonitor1Type SENSITIVE_CORE_0_PIF_PMS_MONITOR_1_REG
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

// GetCore0pifpmsmonitorviolateclr core_0_pif_pms_monitor_violate_clr
func (r *RegisterCore0pifpmsmonitor1Type) GetCore0pifpmsmonitorviolateclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitor1FieldCore0pifpmsmonitorviolateclrMask) != 0
}

// SetCore0pifpmsmonitorviolateclr core_0_pif_pms_monitor_violate_clr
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

// GetCore0pifpmsmonitorviolateen core_0_pif_pms_monitor_violate_en
func (r *RegisterCore0pifpmsmonitor1Type) GetCore0pifpmsmonitorviolateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitor1FieldCore0pifpmsmonitorviolateenMask) != 0
}

// SetCore0pifpmsmonitorviolateen core_0_pif_pms_monitor_violate_en
func (r *RegisterCore0pifpmsmonitor1Type) SetCore0pifpmsmonitorviolateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0pifpmsmonitor1FieldCore0pifpmsmonitorviolateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsmonitor1FieldCore0pifpmsmonitorviolateenMask)
	}
}

// RegisterCore0pifpmsmonitor2Type SENSITIVE_CORE_0_PIF_PMS_MONITOR_2_REG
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

// GetCore0pifpmsmonitorviolateintr core_0_pif_pms_monitor_violate_intr
func (r *RegisterCore0pifpmsmonitor2Type) GetCore0pifpmsmonitorviolateintr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitor2FieldCore0pifpmsmonitorviolateintrMask) != 0
}

const (
	RegisterCore0pifpmsmonitor2FieldCore0pifpmsmonitorviolatestatushport0Shift = 1
	RegisterCore0pifpmsmonitor2FieldCore0pifpmsmonitorviolatestatushport0Mask  = 0x2
)

// GetCore0pifpmsmonitorviolatestatushport0 core_0_pif_pms_monitor_violate_status_hport_0
func (r *RegisterCore0pifpmsmonitor2Type) GetCore0pifpmsmonitorviolatestatushport0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitor2FieldCore0pifpmsmonitorviolatestatushport0Mask) != 0
}

const (
	RegisterCore0pifpmsmonitor2FieldCore0pifpmsmonitorviolatestatushsizeShift = 2
	RegisterCore0pifpmsmonitor2FieldCore0pifpmsmonitorviolatestatushsizeMask  = 0x1c
)

// GetCore0pifpmsmonitorviolatestatushsize core_0_pif_pms_monitor_violate_status_hsize
func (r *RegisterCore0pifpmsmonitor2Type) GetCore0pifpmsmonitorviolatestatushsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitor2FieldCore0pifpmsmonitorviolatestatushsizeMask) >> RegisterCore0pifpmsmonitor2FieldCore0pifpmsmonitorviolatestatushsizeShift)
}

const (
	RegisterCore0pifpmsmonitor2FieldCore0pifpmsmonitorviolatestatushwriteShift = 5
	RegisterCore0pifpmsmonitor2FieldCore0pifpmsmonitorviolatestatushwriteMask  = 0x20
)

// GetCore0pifpmsmonitorviolatestatushwrite core_0_pif_pms_monitor_violate_status_hwrite
func (r *RegisterCore0pifpmsmonitor2Type) GetCore0pifpmsmonitorviolatestatushwrite() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitor2FieldCore0pifpmsmonitorviolatestatushwriteMask) != 0
}

const (
	RegisterCore0pifpmsmonitor2FieldCore0pifpmsmonitorviolatestatushworldShift = 6
	RegisterCore0pifpmsmonitor2FieldCore0pifpmsmonitorviolatestatushworldMask  = 0xc0
)

// GetCore0pifpmsmonitorviolatestatushworld core_0_pif_pms_monitor_violate_status_hworld
func (r *RegisterCore0pifpmsmonitor2Type) GetCore0pifpmsmonitorviolatestatushworld() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitor2FieldCore0pifpmsmonitorviolatestatushworldMask) >> RegisterCore0pifpmsmonitor2FieldCore0pifpmsmonitorviolatestatushworldShift)
}

// RegisterCore0pifpmsmonitor3Type SENSITIVE_CORE_0_PIF_PMS_MONITOR_3_REG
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

// GetCore0pifpmsmonitorviolatestatushaddr core_0_pif_pms_monitor_violate_status_haddr
func (r *RegisterCore0pifpmsmonitor3Type) GetCore0pifpmsmonitorviolatestatushaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitor3FieldCore0pifpmsmonitorviolatestatushaddrMask) >> RegisterCore0pifpmsmonitor3FieldCore0pifpmsmonitorviolatestatushaddrShift)
}

// RegisterCore0pifpmsmonitor4Type SENSITIVE_CORE_0_PIF_PMS_MONITOR_4_REG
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

// GetCore0pifpmsmonitornonwordviolateclr core_0_pif_pms_monitor_nonword_violate_clr
func (r *RegisterCore0pifpmsmonitor4Type) GetCore0pifpmsmonitornonwordviolateclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitor4FieldCore0pifpmsmonitornonwordviolateclrMask) != 0
}

// SetCore0pifpmsmonitornonwordviolateclr core_0_pif_pms_monitor_nonword_violate_clr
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

// GetCore0pifpmsmonitornonwordviolateen core_0_pif_pms_monitor_nonword_violate_en
func (r *RegisterCore0pifpmsmonitor4Type) GetCore0pifpmsmonitornonwordviolateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitor4FieldCore0pifpmsmonitornonwordviolateenMask) != 0
}

// SetCore0pifpmsmonitornonwordviolateen core_0_pif_pms_monitor_nonword_violate_en
func (r *RegisterCore0pifpmsmonitor4Type) SetCore0pifpmsmonitornonwordviolateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0pifpmsmonitor4FieldCore0pifpmsmonitornonwordviolateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0pifpmsmonitor4FieldCore0pifpmsmonitornonwordviolateenMask)
	}
}

// RegisterCore0pifpmsmonitor5Type SENSITIVE_CORE_0_PIF_PMS_MONITOR_5_REG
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

// GetCore0pifpmsmonitornonwordviolateintr core_0_pif_pms_monitor_nonword_violate_intr
func (r *RegisterCore0pifpmsmonitor5Type) GetCore0pifpmsmonitornonwordviolateintr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitor5FieldCore0pifpmsmonitornonwordviolateintrMask) != 0
}

const (
	RegisterCore0pifpmsmonitor5FieldCore0pifpmsmonitornonwordviolatestatushsizeShift = 1
	RegisterCore0pifpmsmonitor5FieldCore0pifpmsmonitornonwordviolatestatushsizeMask  = 0x6
)

// GetCore0pifpmsmonitornonwordviolatestatushsize core_0_pif_pms_monitor_nonword_violate_status_hsize
func (r *RegisterCore0pifpmsmonitor5Type) GetCore0pifpmsmonitornonwordviolatestatushsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitor5FieldCore0pifpmsmonitornonwordviolatestatushsizeMask) >> RegisterCore0pifpmsmonitor5FieldCore0pifpmsmonitornonwordviolatestatushsizeShift)
}

const (
	RegisterCore0pifpmsmonitor5FieldCore0pifpmsmonitornonwordviolatestatushworldShift = 3
	RegisterCore0pifpmsmonitor5FieldCore0pifpmsmonitornonwordviolatestatushworldMask  = 0x18
)

// GetCore0pifpmsmonitornonwordviolatestatushworld core_0_pif_pms_monitor_nonword_violate_status_hworld
func (r *RegisterCore0pifpmsmonitor5Type) GetCore0pifpmsmonitornonwordviolatestatushworld() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitor5FieldCore0pifpmsmonitornonwordviolatestatushworldMask) >> RegisterCore0pifpmsmonitor5FieldCore0pifpmsmonitornonwordviolatestatushworldShift)
}

// RegisterCore0pifpmsmonitor6Type SENSITIVE_CORE_0_PIF_PMS_MONITOR_6_REG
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

// GetCore0pifpmsmonitornonwordviolatestatushaddr core_0_pif_pms_monitor_nonword_violate_status_haddr
func (r *RegisterCore0pifpmsmonitor6Type) GetCore0pifpmsmonitornonwordviolatestatushaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0pifpmsmonitor6FieldCore0pifpmsmonitornonwordviolatestatushaddrMask) >> RegisterCore0pifpmsmonitor6FieldCore0pifpmsmonitornonwordviolatestatushaddrShift)
}

// RegisterBackupbuspmsconstrain0Type SENSITIVE_BACKUP_BUS_PMS_CONSTRAIN_0_REG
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

// GetBackupbuspmsconstrainlock backup_bus_pms_constrain_lock
func (r *RegisterBackupbuspmsconstrain0Type) GetBackupbuspmsconstrainlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain0FieldBackupbuspmsconstrainlockMask) != 0
}

// SetBackupbuspmsconstrainlock backup_bus_pms_constrain_lock
func (r *RegisterBackupbuspmsconstrain0Type) SetBackupbuspmsconstrainlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBackupbuspmsconstrain0FieldBackupbuspmsconstrainlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain0FieldBackupbuspmsconstrainlockMask)
	}
}

// RegisterBackupbuspmsconstrain1Type SENSITIVE_BACKUP_BUS_PMS_CONSTRAIN_1_REG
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

// GetBackupbuspmsconstrainuart backup_bus_pms_constrain_uart
func (r *RegisterBackupbuspmsconstrain1Type) GetBackupbuspmsconstrainuart() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainuartMask) >> RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainuartShift)
}

// SetBackupbuspmsconstrainuart backup_bus_pms_constrain_uart
func (r *RegisterBackupbuspmsconstrain1Type) SetBackupbuspmsconstrainuart(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainuartMask)|(uint32(value)<<RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainuartShift))
}

const (
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraing0spi1Shift = 2
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraing0spi1Mask  = 0xc
)

// GetBackupbuspmsconstraing0spi1 backup_bus_pms_constrain_g0spi_1
func (r *RegisterBackupbuspmsconstrain1Type) GetBackupbuspmsconstraing0spi1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraing0spi1Mask) >> RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraing0spi1Shift)
}

// SetBackupbuspmsconstraing0spi1 backup_bus_pms_constrain_g0spi_1
func (r *RegisterBackupbuspmsconstrain1Type) SetBackupbuspmsconstraing0spi1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraing0spi1Mask)|(uint32(value)<<RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraing0spi1Shift))
}

const (
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraing0spi0Shift = 4
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraing0spi0Mask  = 0x30
)

// GetBackupbuspmsconstraing0spi0 backup_bus_pms_constrain_g0spi_0
func (r *RegisterBackupbuspmsconstrain1Type) GetBackupbuspmsconstraing0spi0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraing0spi0Mask) >> RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraing0spi0Shift)
}

// SetBackupbuspmsconstraing0spi0 backup_bus_pms_constrain_g0spi_0
func (r *RegisterBackupbuspmsconstrain1Type) SetBackupbuspmsconstraing0spi0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraing0spi0Mask)|(uint32(value)<<RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraing0spi0Shift))
}

const (
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraingpioShift = 6
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraingpioMask  = 0xc0
)

// GetBackupbuspmsconstraingpio backup_bus_pms_constrain_gpio
func (r *RegisterBackupbuspmsconstrain1Type) GetBackupbuspmsconstraingpio() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraingpioMask) >> RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraingpioShift)
}

// SetBackupbuspmsconstraingpio backup_bus_pms_constrain_gpio
func (r *RegisterBackupbuspmsconstrain1Type) SetBackupbuspmsconstraingpio(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraingpioMask)|(uint32(value)<<RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraingpioShift))
}

const (
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainfe2Shift = 8
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainfe2Mask  = 0x300
)

// GetBackupbuspmsconstrainfe2 backup_bus_pms_constrain_fe2
func (r *RegisterBackupbuspmsconstrain1Type) GetBackupbuspmsconstrainfe2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainfe2Mask) >> RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainfe2Shift)
}

// SetBackupbuspmsconstrainfe2 backup_bus_pms_constrain_fe2
func (r *RegisterBackupbuspmsconstrain1Type) SetBackupbuspmsconstrainfe2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainfe2Mask)|(uint32(value)<<RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainfe2Shift))
}

const (
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainfeShift = 10
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainfeMask  = 0xc00
)

// GetBackupbuspmsconstrainfe backup_bus_pms_constrain_fe
func (r *RegisterBackupbuspmsconstrain1Type) GetBackupbuspmsconstrainfe() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainfeMask) >> RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainfeShift)
}

// SetBackupbuspmsconstrainfe backup_bus_pms_constrain_fe
func (r *RegisterBackupbuspmsconstrain1Type) SetBackupbuspmsconstrainfe(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainfeMask)|(uint32(value)<<RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainfeShift))
}

const (
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraintimerShift = 12
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraintimerMask  = 0x3000
)

// GetBackupbuspmsconstraintimer backup_bus_pms_constrain_timer
func (r *RegisterBackupbuspmsconstrain1Type) GetBackupbuspmsconstraintimer() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraintimerMask) >> RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraintimerShift)
}

// SetBackupbuspmsconstraintimer backup_bus_pms_constrain_timer
func (r *RegisterBackupbuspmsconstrain1Type) SetBackupbuspmsconstraintimer(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraintimerMask)|(uint32(value)<<RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraintimerShift))
}

const (
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainrtcShift = 14
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainrtcMask  = 0xc000
)

// GetBackupbuspmsconstrainrtc backup_bus_pms_constrain_rtc
func (r *RegisterBackupbuspmsconstrain1Type) GetBackupbuspmsconstrainrtc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainrtcMask) >> RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainrtcShift)
}

// SetBackupbuspmsconstrainrtc backup_bus_pms_constrain_rtc
func (r *RegisterBackupbuspmsconstrain1Type) SetBackupbuspmsconstrainrtc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainrtcMask)|(uint32(value)<<RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainrtcShift))
}

const (
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainiomuxShift = 16
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainiomuxMask  = 0x30000
)

// GetBackupbuspmsconstrainiomux backup_bus_pms_constrain_io_mux
func (r *RegisterBackupbuspmsconstrain1Type) GetBackupbuspmsconstrainiomux() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainiomuxMask) >> RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainiomuxShift)
}

// SetBackupbuspmsconstrainiomux backup_bus_pms_constrain_io_mux
func (r *RegisterBackupbuspmsconstrain1Type) SetBackupbuspmsconstrainiomux(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainiomuxMask)|(uint32(value)<<RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainiomuxShift))
}

const (
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainwdgShift = 18
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainwdgMask  = 0xc0000
)

// GetBackupbuspmsconstrainwdg backup_bus_pms_constrain_wdg
func (r *RegisterBackupbuspmsconstrain1Type) GetBackupbuspmsconstrainwdg() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainwdgMask) >> RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainwdgShift)
}

// SetBackupbuspmsconstrainwdg backup_bus_pms_constrain_wdg
func (r *RegisterBackupbuspmsconstrain1Type) SetBackupbuspmsconstrainwdg(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainwdgMask)|(uint32(value)<<RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainwdgShift))
}

const (
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainmiscShift = 24
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainmiscMask  = 0x3000000
)

// GetBackupbuspmsconstrainmisc backup_bus_pms_constrain_misc
func (r *RegisterBackupbuspmsconstrain1Type) GetBackupbuspmsconstrainmisc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainmiscMask) >> RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainmiscShift)
}

// SetBackupbuspmsconstrainmisc backup_bus_pms_constrain_misc
func (r *RegisterBackupbuspmsconstrain1Type) SetBackupbuspmsconstrainmisc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainmiscMask)|(uint32(value)<<RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainmiscShift))
}

const (
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraini2cShift = 26
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraini2cMask  = 0xc000000
)

// GetBackupbuspmsconstraini2c backup_bus_pms_constrain_i2c
func (r *RegisterBackupbuspmsconstrain1Type) GetBackupbuspmsconstraini2c() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraini2cMask) >> RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraini2cShift)
}

// SetBackupbuspmsconstraini2c backup_bus_pms_constrain_i2c
func (r *RegisterBackupbuspmsconstrain1Type) SetBackupbuspmsconstraini2c(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraini2cMask)|(uint32(value)<<RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstraini2cShift))
}

const (
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainuart1Shift = 30
	RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainuart1Mask  = 0xc0000000
)

// GetBackupbuspmsconstrainuart1 backup_bus_pms_constrain_uart1
func (r *RegisterBackupbuspmsconstrain1Type) GetBackupbuspmsconstrainuart1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainuart1Mask) >> RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainuart1Shift)
}

// SetBackupbuspmsconstrainuart1 backup_bus_pms_constrain_uart1
func (r *RegisterBackupbuspmsconstrain1Type) SetBackupbuspmsconstrainuart1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainuart1Mask)|(uint32(value)<<RegisterBackupbuspmsconstrain1FieldBackupbuspmsconstrainuart1Shift))
}

// RegisterBackupbuspmsconstrain2Type SENSITIVE_BACKUP_BUS_PMS_CONSTRAIN_2_REG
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

// GetBackupbuspmsconstrainbt backup_bus_pms_constrain_bt
func (r *RegisterBackupbuspmsconstrain2Type) GetBackupbuspmsconstrainbt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainbtMask) >> RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainbtShift)
}

// SetBackupbuspmsconstrainbt backup_bus_pms_constrain_bt
func (r *RegisterBackupbuspmsconstrain2Type) SetBackupbuspmsconstrainbt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainbtMask)|(uint32(value)<<RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainbtShift))
}

const (
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraini2cext0Shift = 4
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraini2cext0Mask  = 0x30
)

// GetBackupbuspmsconstraini2cext0 backup_bus_pms_constrain_i2c_ext0
func (r *RegisterBackupbuspmsconstrain2Type) GetBackupbuspmsconstraini2cext0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraini2cext0Mask) >> RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraini2cext0Shift)
}

// SetBackupbuspmsconstraini2cext0 backup_bus_pms_constrain_i2c_ext0
func (r *RegisterBackupbuspmsconstrain2Type) SetBackupbuspmsconstraini2cext0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraini2cext0Mask)|(uint32(value)<<RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraini2cext0Shift))
}

const (
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainuhci0Shift = 6
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainuhci0Mask  = 0xc0
)

// GetBackupbuspmsconstrainuhci0 backup_bus_pms_constrain_uhci0
func (r *RegisterBackupbuspmsconstrain2Type) GetBackupbuspmsconstrainuhci0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainuhci0Mask) >> RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainuhci0Shift)
}

// SetBackupbuspmsconstrainuhci0 backup_bus_pms_constrain_uhci0
func (r *RegisterBackupbuspmsconstrain2Type) SetBackupbuspmsconstrainuhci0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainuhci0Mask)|(uint32(value)<<RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainuhci0Shift))
}

const (
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainrmtShift = 10
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainrmtMask  = 0xc00
)

// GetBackupbuspmsconstrainrmt backup_bus_pms_constrain_rmt
func (r *RegisterBackupbuspmsconstrain2Type) GetBackupbuspmsconstrainrmt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainrmtMask) >> RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainrmtShift)
}

// SetBackupbuspmsconstrainrmt backup_bus_pms_constrain_rmt
func (r *RegisterBackupbuspmsconstrain2Type) SetBackupbuspmsconstrainrmt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainrmtMask)|(uint32(value)<<RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainrmtShift))
}

const (
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainledcShift = 16
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainledcMask  = 0x30000
)

// GetBackupbuspmsconstrainledc backup_bus_pms_constrain_ledc
func (r *RegisterBackupbuspmsconstrain2Type) GetBackupbuspmsconstrainledc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainledcMask) >> RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainledcShift)
}

// SetBackupbuspmsconstrainledc backup_bus_pms_constrain_ledc
func (r *RegisterBackupbuspmsconstrain2Type) SetBackupbuspmsconstrainledc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainledcMask)|(uint32(value)<<RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainledcShift))
}

const (
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainbbShift = 22
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainbbMask  = 0xc00000
)

// GetBackupbuspmsconstrainbb backup_bus_pms_constrain_bb
func (r *RegisterBackupbuspmsconstrain2Type) GetBackupbuspmsconstrainbb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainbbMask) >> RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainbbShift)
}

// SetBackupbuspmsconstrainbb backup_bus_pms_constrain_bb
func (r *RegisterBackupbuspmsconstrain2Type) SetBackupbuspmsconstrainbb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainbbMask)|(uint32(value)<<RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainbbShift))
}

const (
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraintimergroupShift = 26
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraintimergroupMask  = 0xc000000
)

// GetBackupbuspmsconstraintimergroup backup_bus_pms_constrain_timergroup
func (r *RegisterBackupbuspmsconstrain2Type) GetBackupbuspmsconstraintimergroup() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraintimergroupMask) >> RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraintimergroupShift)
}

// SetBackupbuspmsconstraintimergroup backup_bus_pms_constrain_timergroup
func (r *RegisterBackupbuspmsconstrain2Type) SetBackupbuspmsconstraintimergroup(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraintimergroupMask)|(uint32(value)<<RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraintimergroupShift))
}

const (
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraintimergroup1Shift = 28
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraintimergroup1Mask  = 0x30000000
)

// GetBackupbuspmsconstraintimergroup1 backup_bus_pms_constrain_timergroup1
func (r *RegisterBackupbuspmsconstrain2Type) GetBackupbuspmsconstraintimergroup1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraintimergroup1Mask) >> RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraintimergroup1Shift)
}

// SetBackupbuspmsconstraintimergroup1 backup_bus_pms_constrain_timergroup1
func (r *RegisterBackupbuspmsconstrain2Type) SetBackupbuspmsconstraintimergroup1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraintimergroup1Mask)|(uint32(value)<<RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstraintimergroup1Shift))
}

const (
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainsystimerShift = 30
	RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainsystimerMask  = 0xc0000000
)

// GetBackupbuspmsconstrainsystimer backup_bus_pms_constrain_systimer
func (r *RegisterBackupbuspmsconstrain2Type) GetBackupbuspmsconstrainsystimer() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainsystimerMask) >> RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainsystimerShift)
}

// SetBackupbuspmsconstrainsystimer backup_bus_pms_constrain_systimer
func (r *RegisterBackupbuspmsconstrain2Type) SetBackupbuspmsconstrainsystimer(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainsystimerMask)|(uint32(value)<<RegisterBackupbuspmsconstrain2FieldBackupbuspmsconstrainsystimerShift))
}

// RegisterBackupbuspmsconstrain3Type SENSITIVE_BACKUP_BUS_PMS_CONSTRAIN_3_REG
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

// GetBackupbuspmsconstrainspi2 backup_bus_pms_constrain_spi_2
func (r *RegisterBackupbuspmsconstrain3Type) GetBackupbuspmsconstrainspi2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainspi2Mask) >> RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainspi2Shift)
}

// SetBackupbuspmsconstrainspi2 backup_bus_pms_constrain_spi_2
func (r *RegisterBackupbuspmsconstrain3Type) SetBackupbuspmsconstrainspi2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainspi2Mask)|(uint32(value)<<RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainspi2Shift))
}

const (
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainapbctrlShift = 4
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainapbctrlMask  = 0x30
)

// GetBackupbuspmsconstrainapbctrl backup_bus_pms_constrain_apb_ctrl
func (r *RegisterBackupbuspmsconstrain3Type) GetBackupbuspmsconstrainapbctrl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainapbctrlMask) >> RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainapbctrlShift)
}

// SetBackupbuspmsconstrainapbctrl backup_bus_pms_constrain_apb_ctrl
func (r *RegisterBackupbuspmsconstrain3Type) SetBackupbuspmsconstrainapbctrl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainapbctrlMask)|(uint32(value)<<RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainapbctrlShift))
}

const (
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstraincanShift = 10
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstraincanMask  = 0xc00
)

// GetBackupbuspmsconstraincan backup_bus_pms_constrain_can
func (r *RegisterBackupbuspmsconstrain3Type) GetBackupbuspmsconstraincan() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstraincanMask) >> RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstraincanShift)
}

// SetBackupbuspmsconstraincan backup_bus_pms_constrain_can
func (r *RegisterBackupbuspmsconstrain3Type) SetBackupbuspmsconstraincan(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstraincanMask)|(uint32(value)<<RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstraincanShift))
}

const (
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstraini2s1Shift = 14
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstraini2s1Mask  = 0xc000
)

// GetBackupbuspmsconstraini2s1 backup_bus_pms_constrain_i2s1
func (r *RegisterBackupbuspmsconstrain3Type) GetBackupbuspmsconstraini2s1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstraini2s1Mask) >> RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstraini2s1Shift)
}

// SetBackupbuspmsconstraini2s1 backup_bus_pms_constrain_i2s1
func (r *RegisterBackupbuspmsconstrain3Type) SetBackupbuspmsconstraini2s1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstraini2s1Mask)|(uint32(value)<<RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstraini2s1Shift))
}

const (
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainrwbtShift = 22
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainrwbtMask  = 0xc00000
)

// GetBackupbuspmsconstrainrwbt backup_bus_pms_constrain_rwbt
func (r *RegisterBackupbuspmsconstrain3Type) GetBackupbuspmsconstrainrwbt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainrwbtMask) >> RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainrwbtShift)
}

// SetBackupbuspmsconstrainrwbt backup_bus_pms_constrain_rwbt
func (r *RegisterBackupbuspmsconstrain3Type) SetBackupbuspmsconstrainrwbt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainrwbtMask)|(uint32(value)<<RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainrwbtShift))
}

const (
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainwifimacShift = 26
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainwifimacMask  = 0xc000000
)

// GetBackupbuspmsconstrainwifimac backup_bus_pms_constrain_wifimac
func (r *RegisterBackupbuspmsconstrain3Type) GetBackupbuspmsconstrainwifimac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainwifimacMask) >> RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainwifimacShift)
}

// SetBackupbuspmsconstrainwifimac backup_bus_pms_constrain_wifimac
func (r *RegisterBackupbuspmsconstrain3Type) SetBackupbuspmsconstrainwifimac(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainwifimacMask)|(uint32(value)<<RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainwifimacShift))
}

const (
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainpwrShift = 28
	RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainpwrMask  = 0x30000000
)

// GetBackupbuspmsconstrainpwr backup_bus_pms_constrain_pwr
func (r *RegisterBackupbuspmsconstrain3Type) GetBackupbuspmsconstrainpwr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainpwrMask) >> RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainpwrShift)
}

// SetBackupbuspmsconstrainpwr backup_bus_pms_constrain_pwr
func (r *RegisterBackupbuspmsconstrain3Type) SetBackupbuspmsconstrainpwr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainpwrMask)|(uint32(value)<<RegisterBackupbuspmsconstrain3FieldBackupbuspmsconstrainpwrShift))
}

// RegisterBackupbuspmsconstrain4Type SENSITIVE_BACKUP_BUS_PMS_CONSTRAIN_4_REG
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
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainusbwrapShift = 2
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainusbwrapMask  = 0xc
)

// GetBackupbuspmsconstrainusbwrap backup_bus_pms_constrain_usb_wrap
func (r *RegisterBackupbuspmsconstrain4Type) GetBackupbuspmsconstrainusbwrap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainusbwrapMask) >> RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainusbwrapShift)
}

// SetBackupbuspmsconstrainusbwrap backup_bus_pms_constrain_usb_wrap
func (r *RegisterBackupbuspmsconstrain4Type) SetBackupbuspmsconstrainusbwrap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainusbwrapMask)|(uint32(value)<<RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainusbwrapShift))
}

const (
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraincryptoperiShift = 4
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraincryptoperiMask  = 0x30
)

// GetBackupbuspmsconstraincryptoperi backup_bus_pms_constrain_crypto_peri
func (r *RegisterBackupbuspmsconstrain4Type) GetBackupbuspmsconstraincryptoperi() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraincryptoperiMask) >> RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraincryptoperiShift)
}

// SetBackupbuspmsconstraincryptoperi backup_bus_pms_constrain_crypto_peri
func (r *RegisterBackupbuspmsconstrain4Type) SetBackupbuspmsconstraincryptoperi(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraincryptoperiMask)|(uint32(value)<<RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraincryptoperiShift))
}

const (
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraincryptodmaShift = 6
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraincryptodmaMask  = 0xc0
)

// GetBackupbuspmsconstraincryptodma backup_bus_pms_constrain_crypto_dma
func (r *RegisterBackupbuspmsconstrain4Type) GetBackupbuspmsconstraincryptodma() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraincryptodmaMask) >> RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraincryptodmaShift)
}

// SetBackupbuspmsconstraincryptodma backup_bus_pms_constrain_crypto_dma
func (r *RegisterBackupbuspmsconstrain4Type) SetBackupbuspmsconstraincryptodma(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraincryptodmaMask)|(uint32(value)<<RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstraincryptodmaShift))
}

const (
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainapbadcShift = 8
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainapbadcMask  = 0x300
)

// GetBackupbuspmsconstrainapbadc backup_bus_pms_constrain_apb_adc
func (r *RegisterBackupbuspmsconstrain4Type) GetBackupbuspmsconstrainapbadc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainapbadcMask) >> RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainapbadcShift)
}

// SetBackupbuspmsconstrainapbadc backup_bus_pms_constrain_apb_adc
func (r *RegisterBackupbuspmsconstrain4Type) SetBackupbuspmsconstrainapbadc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainapbadcMask)|(uint32(value)<<RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainapbadcShift))
}

const (
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainbtpwrShift = 12
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainbtpwrMask  = 0x3000
)

// GetBackupbuspmsconstrainbtpwr backup_bus_pms_constrain_bt_pwr
func (r *RegisterBackupbuspmsconstrain4Type) GetBackupbuspmsconstrainbtpwr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainbtpwrMask) >> RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainbtpwrShift)
}

// SetBackupbuspmsconstrainbtpwr backup_bus_pms_constrain_bt_pwr
func (r *RegisterBackupbuspmsconstrain4Type) SetBackupbuspmsconstrainbtpwr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainbtpwrMask)|(uint32(value)<<RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainbtpwrShift))
}

const (
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainusbdeviceShift = 14
	RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainusbdeviceMask  = 0xc000
)

// GetBackupbuspmsconstrainusbdevice backup_bus_pms_constrain_usb_device
func (r *RegisterBackupbuspmsconstrain4Type) GetBackupbuspmsconstrainusbdevice() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainusbdeviceMask) >> RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainusbdeviceShift)
}

// SetBackupbuspmsconstrainusbdevice backup_bus_pms_constrain_usb_device
func (r *RegisterBackupbuspmsconstrain4Type) SetBackupbuspmsconstrainusbdevice(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainusbdeviceMask)|(uint32(value)<<RegisterBackupbuspmsconstrain4FieldBackupbuspmsconstrainusbdeviceShift))
}

// RegisterBackupbuspmsmonitor0Type SENSITIVE_BACKUP_BUS_PMS_MONITOR_0_REG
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

// GetBackupbuspmsmonitorlock backup_bus_pms_monitor_lock
func (r *RegisterBackupbuspmsmonitor0Type) GetBackupbuspmsmonitorlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsmonitor0FieldBackupbuspmsmonitorlockMask) != 0
}

// SetBackupbuspmsmonitorlock backup_bus_pms_monitor_lock
func (r *RegisterBackupbuspmsmonitor0Type) SetBackupbuspmsmonitorlock(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBackupbuspmsmonitor0FieldBackupbuspmsmonitorlockMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsmonitor0FieldBackupbuspmsmonitorlockMask)
	}
}

// RegisterBackupbuspmsmonitor1Type SENSITIVE_BACKUP_BUS_PMS_MONITOR_1_REG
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

// GetBackupbuspmsmonitorviolateclr backup_bus_pms_monitor_violate_clr
func (r *RegisterBackupbuspmsmonitor1Type) GetBackupbuspmsmonitorviolateclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsmonitor1FieldBackupbuspmsmonitorviolateclrMask) != 0
}

// SetBackupbuspmsmonitorviolateclr backup_bus_pms_monitor_violate_clr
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

// GetBackupbuspmsmonitorviolateen backup_bus_pms_monitor_violate_en
func (r *RegisterBackupbuspmsmonitor1Type) GetBackupbuspmsmonitorviolateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsmonitor1FieldBackupbuspmsmonitorviolateenMask) != 0
}

// SetBackupbuspmsmonitorviolateen backup_bus_pms_monitor_violate_en
func (r *RegisterBackupbuspmsmonitor1Type) SetBackupbuspmsmonitorviolateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBackupbuspmsmonitor1FieldBackupbuspmsmonitorviolateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBackupbuspmsmonitor1FieldBackupbuspmsmonitorviolateenMask)
	}
}

// RegisterBackupbuspmsmonitor2Type SENSITIVE_BACKUP_BUS_PMS_MONITOR_2_REG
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

// GetBackupbuspmsmonitorviolateintr backup_bus_pms_monitor_violate_intr
func (r *RegisterBackupbuspmsmonitor2Type) GetBackupbuspmsmonitorviolateintr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsmonitor2FieldBackupbuspmsmonitorviolateintrMask) != 0
}

const (
	RegisterBackupbuspmsmonitor2FieldBackupbuspmsmonitorviolatestatushtransShift = 1
	RegisterBackupbuspmsmonitor2FieldBackupbuspmsmonitorviolatestatushtransMask  = 0x6
)

// GetBackupbuspmsmonitorviolatestatushtrans backup_bus_pms_monitor_violate_status_htrans
func (r *RegisterBackupbuspmsmonitor2Type) GetBackupbuspmsmonitorviolatestatushtrans() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsmonitor2FieldBackupbuspmsmonitorviolatestatushtransMask) >> RegisterBackupbuspmsmonitor2FieldBackupbuspmsmonitorviolatestatushtransShift)
}

const (
	RegisterBackupbuspmsmonitor2FieldBackupbuspmsmonitorviolatestatushsizeShift = 3
	RegisterBackupbuspmsmonitor2FieldBackupbuspmsmonitorviolatestatushsizeMask  = 0x38
)

// GetBackupbuspmsmonitorviolatestatushsize backup_bus_pms_monitor_violate_status_hsize
func (r *RegisterBackupbuspmsmonitor2Type) GetBackupbuspmsmonitorviolatestatushsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsmonitor2FieldBackupbuspmsmonitorviolatestatushsizeMask) >> RegisterBackupbuspmsmonitor2FieldBackupbuspmsmonitorviolatestatushsizeShift)
}

const (
	RegisterBackupbuspmsmonitor2FieldBackupbuspmsmonitorviolatestatushwriteShift = 6
	RegisterBackupbuspmsmonitor2FieldBackupbuspmsmonitorviolatestatushwriteMask  = 0x40
)

// GetBackupbuspmsmonitorviolatestatushwrite backup_bus_pms_monitor_violate_status_hwrite
func (r *RegisterBackupbuspmsmonitor2Type) GetBackupbuspmsmonitorviolatestatushwrite() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsmonitor2FieldBackupbuspmsmonitorviolatestatushwriteMask) != 0
}

// RegisterBackupbuspmsmonitor3Type SENSITIVE_BACKUP_BUS_PMS_MONITOR_3_REG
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

// GetBackupbuspmsmonitorviolatehaddr backup_bus_pms_monitor_violate_haddr
func (r *RegisterBackupbuspmsmonitor3Type) GetBackupbuspmsmonitorviolatehaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBackupbuspmsmonitor3FieldBackupbuspmsmonitorviolatehaddrMask) >> RegisterBackupbuspmsmonitor3FieldBackupbuspmsmonitorviolatehaddrShift)
}

// RegisterClockgateType SENSITIVE_CLOCK_GATE_REG_REG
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

// GetClken clk_en
func (r *RegisterClockgateType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClockgateFieldClkenMask) != 0
}

// SetClken clk_en
func (r *RegisterClockgateType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClockgateFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClockgateFieldClkenMask)
	}
}

// RegisterDateType SENSITIVE_DATE_REG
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

// GetDate reg_date
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate reg_date
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
