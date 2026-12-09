#ifndef _PERIPHERALS_EXTMEM_TD
#define _PERIPHERALS_EXTMEM_TD

include "base.td"

def EXTMEMPeripheral : PeripheralType<"EXTMEM", "External Memory"> {
  let accessWidth = 32;
  let registers = [
    Register<"DCACHE_CTRL", 0x0, 32, [
      Field<"DCACHE_ENABLE", 0, 1, ReadWrite, "The bit is used to activate the data cache. 0: disable, 1: enable">,
      Field<"DCACHE_SIZE_MODE", 2, 1, ReadWrite, "The bit is used to configure cache memory size.0: 32KB, 1: 64KB">,
      Field<"DCACHE_BLOCKSIZE_MODE", 3, 2, ReadWrite, "The bit is used to configure cache block size.0: 16 bytes, 1: 32 bytes,2: 64 bytes">,
    ], "******* Description ***********">,
    Register<"DCACHE_CTRL1", 0x4, 32, [
      Field<"DCACHE_SHUT_CORE0_BUS", 0, 1, ReadWrite, "The bit is used to disable core0 dbus, 0: enable, 1: disable">,
      Field<"DCACHE_SHUT_CORE1_BUS", 1, 1, ReadWrite, "The bit is used to disable core1 dbus, 0: enable, 1: disable">,
    ], "******* Description ***********">,
    Register<"DCACHE_TAG_POWER_CTRL", 0x8, 32, [
      Field<"DCACHE_TAG_MEM_FORCE_ON", 0, 1, ReadWrite, "The bit is used to close clock gating of dcache tag memory. 1: close gating, 0: open clock gating.">,
      Field<"DCACHE_TAG_MEM_FORCE_PD", 1, 1, ReadWrite, "The bit is used to power dcache tag memory down, 0: follow rtc_lslp_pd, 1: power down">,
      Field<"DCACHE_TAG_MEM_FORCE_PU", 2, 1, ReadWrite, "The bit is used to power dcache tag memory up, 0: follow rtc_lslp_pd, 1: power up">,
    ], "******* Description ***********">,
    Register<"DCACHE_PRELOCK_CTRL", 0xc, 32, [
      Field<"DCACHE_PRELOCK_SCT0_EN", 0, 1, ReadWrite, "The bit is used to enable the first section of prelock function.">,
      Field<"DCACHE_PRELOCK_SCT1_EN", 1, 1, ReadWrite, "The bit is used to enable the second section of prelock function.">,
    ], "******* Description ***********">,
    Register<"DCACHE_PRELOCK_SCT0_ADDR", 0x10, 32, [
      Field<"DCACHE_PRELOCK_SCT0_ADDR", 0, 32, ReadWrite, "The bits are used to configure the first start virtual address of data prelock, which is combined with DCACHE_PRELOCK_SCT0_SIZE_REG">,
    ], "******* Description ***********">,
    Register<"DCACHE_PRELOCK_SCT1_ADDR", 0x14, 32, [
      Field<"DCACHE_PRELOCK_SCT1_ADDR", 0, 32, ReadWrite, "The bits are used to configure the second start virtual address of data prelock, which is combined with DCACHE_PRELOCK_SCT1_SIZE_REG">,
    ], "******* Description ***********">,
    Register<"DCACHE_PRELOCK_SCT_SIZE", 0x18, 32, [
      Field<"DCACHE_PRELOCK_SCT1_SIZE", 0, 16, ReadWrite, "The bits are used to configure the second length of data locking, which is combined with DCACHE_PRELOCK_SCT1_ADDR_REG">,
      Field<"DCACHE_PRELOCK_SCT0_SIZE", 16, 16, ReadWrite, "The bits are used to configure the first length of data locking, which is combined with DCACHE_PRELOCK_SCT0_ADDR_REG">,
    ], "******* Description ***********">,
    Register<"DCACHE_LOCK_CTRL", 0x1c, 32, [
      Field<"DCACHE_LOCK_ENA", 0, 1, ReadWrite, "The bit is used to enable lock operation. It will be cleared by hardware after lock operation done.">,
      Field<"DCACHE_UNLOCK_ENA", 1, 1, ReadWrite, "The bit is used to enable unlock operation. It will be cleared by hardware after unlock operation done.">,
      Field<"DCACHE_LOCK_DONE", 2, 1, Read, "The bit is used to indicate unlock/lock operation is finished.">,
    ], "******* Description ***********">,
    Register<"DCACHE_LOCK_ADDR", 0x20, 32, [
      Field<"DCACHE_LOCK_ADDR", 0, 32, ReadWrite, "The bits are used to configure the start virtual address for lock operations. It should be combined with DCACHE_LOCK_SIZE_REG.">,
    ], "******* Description ***********">,
    Register<"DCACHE_LOCK_SIZE", 0x24, 32, [
      Field<"DCACHE_LOCK_SIZE", 0, 16, ReadWrite, "The bits are used to configure the length for lock operations. The bits are the counts of cache block. It should be combined with DCACHE_LOCK_ADDR_REG.">,
    ], "******* Description ***********">,
    Register<"DCACHE_SYNC_CTRL", 0x28, 32, [
      Field<"DCACHE_INVALIDATE_ENA", 0, 1, ReadWrite, "The bit is used to enable invalidate operation. It will be cleared by hardware after invalidate operation done.">,
      Field<"DCACHE_WRITEBACK_ENA", 1, 1, ReadWrite, "The bit is used to enable writeback operation. It will be cleared by hardware after writeback operation done.">,
      Field<"DCACHE_CLEAN_ENA", 2, 1, ReadWrite, "The bit is used to enable clean operation. It will be cleared by hardware after clean operation done.">,
      Field<"DCACHE_SYNC_DONE", 3, 1, Read, "The bit is used to indicate clean/writeback/invalidate operation is finished.">,
    ], "******* Description ***********">,
    Register<"DCACHE_SYNC_ADDR", 0x2c, 32, [
      Field<"DCACHE_SYNC_ADDR", 0, 32, ReadWrite, "The bits are used to configure the start virtual address for clean operations. It should be combined with DCACHE_SYNC_SIZE_REG.">,
    ], "******* Description ***********">,
    Register<"DCACHE_SYNC_SIZE", 0x30, 32, [
      Field<"DCACHE_SYNC_SIZE", 0, 23, ReadWrite, "The bits are used to configure the length for sync operations. The bits are the counts of cache block. It should be combined with DCACHE_SYNC_ADDR_REG.">,
    ], "******* Description ***********">,
    Register<"DCACHE_OCCUPY_CTRL", 0x34, 32, [
      Field<"DCACHE_OCCUPY_ENA", 0, 1, ReadWrite, "The bit is used to enable occupy operation. It will be cleared by hardware after issuing Auot-Invalidate Operation.">,
      Field<"DCACHE_OCCUPY_DONE", 1, 1, Read, "The bit is used to indicate occupy operation is finished.">,
    ], "******* Description ***********">,
    Register<"DCACHE_OCCUPY_ADDR", 0x38, 32, [
      Field<"DCACHE_OCCUPY_ADDR", 0, 32, ReadWrite, "The bits are used to configure the start virtual address for occupy operation. It should be combined with DCACHE_OCCUPY_SIZE_REG.">,
    ], "******* Description ***********">,
    Register<"DCACHE_OCCUPY_SIZE", 0x3c, 32, [
      Field<"DCACHE_OCCUPY_SIZE", 0, 16, ReadWrite, "The bits are used to configure the length for occupy operation. The bits are the counts of cache block. It should be combined with DCACHE_OCCUPY_ADDR_REG.">,
    ], "******* Description ***********">,
    Register<"DCACHE_PRELOAD_CTRL", 0x40, 32, [
      Field<"DCACHE_PRELOAD_ENA", 0, 1, ReadWrite, "The bit is used to enable preload operation. It will be cleared by hardware after preload operation done.">,
      Field<"DCACHE_PRELOAD_DONE", 1, 1, Read, "The bit is used to indicate preload operation is finished.">,
      Field<"DCACHE_PRELOAD_ORDER", 2, 1, ReadWrite, "The bit is used to configure the direction of preload operation. 1: descending, 0: ascending.">,
    ], "******* Description ***********">,
    Register<"DCACHE_PRELOAD_ADDR", 0x44, 32, [
      Field<"DCACHE_PRELOAD_ADDR", 0, 32, ReadWrite, "The bits are used to configure the start virtual address for preload operation. It should be combined with DCACHE_PRELOAD_SIZE_REG.">,
    ], "******* Description ***********">,
    Register<"DCACHE_PRELOAD_SIZE", 0x48, 32, [
      Field<"DCACHE_PRELOAD_SIZE", 0, 16, ReadWrite, "The bits are used to configure the length for preload operation. The bits are the counts of cache block. It should be combined with DCACHE_PRELOAD_ADDR_REG..">,
    ], "******* Description ***********">,
    Register<"DCACHE_AUTOLOAD_CTRL", 0x4c, 32, [
      Field<"DCACHE_AUTOLOAD_SCT0_ENA", 0, 1, ReadWrite, "The bits are used to enable the first section for autoload operation.">,
      Field<"DCACHE_AUTOLOAD_SCT1_ENA", 1, 1, ReadWrite, "The bits are used to enable the second section for autoload operation.">,
      Field<"DCACHE_AUTOLOAD_ENA", 2, 1, ReadWrite, "The bit is used to enable and disable autoload operation. It is combined with dcache_autoload_done. 1: enable, 0: disable.">,
      Field<"DCACHE_AUTOLOAD_DONE", 3, 1, Read, "The bit is used to indicate autoload operation is finished.">,
      Field<"DCACHE_AUTOLOAD_ORDER", 4, 1, ReadWrite, "The bits are used to configure the direction of autoload. 1: descending, 0: ascending.">,
      Field<"DCACHE_AUTOLOAD_RQST", 5, 2, ReadWrite, "The bits are used to configure trigger conditions for autoload. 0/3: cache miss, 1: cache hit, 2: both cache miss and hit.">,
      Field<"DCACHE_AUTOLOAD_SIZE", 7, 2, ReadWrite, "The bits are used to configure the numbers of the cache block for the issuing autoload operation.">,
      Field<"DCACHE_AUTOLOAD_BUFFER_CLEAR", 9, 1, ReadWrite, "The bit is used to clear autoload buffer in dcache.">,
    ], "******* Description ***********">,
    Register<"DCACHE_AUTOLOAD_SCT0_ADDR", 0x50, 32, [
      Field<"DCACHE_AUTOLOAD_SCT0_ADDR", 0, 32, ReadWrite, "The bits are used to configure the start virtual address of the first section for autoload operation. It should be combined with dcache_autoload_sct0_ena.">,
    ], "******* Description ***********">,
    Register<"DCACHE_AUTOLOAD_SCT0_SIZE", 0x54, 32, [
      Field<"DCACHE_AUTOLOAD_SCT0_SIZE", 0, 27, ReadWrite, "The bits are used to configure the length of the first section for autoload operation. It should be combined with dcache_autoload_sct0_ena.">,
    ], "******* Description ***********">,
    Register<"DCACHE_AUTOLOAD_SCT1_ADDR", 0x58, 32, [
      Field<"DCACHE_AUTOLOAD_SCT1_ADDR", 0, 32, ReadWrite, "The bits are used to configure the start virtual address of the second section for autoload operation. It should be combined with dcache_autoload_sct1_ena.">,
    ], "******* Description ***********">,
    Register<"DCACHE_AUTOLOAD_SCT1_SIZE", 0x5c, 32, [
      Field<"DCACHE_AUTOLOAD_SCT1_SIZE", 0, 27, ReadWrite, "The bits are used to configure the length of the second section for autoload operation. It should be combined with dcache_autoload_sct1_ena.">,
    ], "******* Description ***********">,
    Register<"ICACHE_CTRL", 0x60, 32, [
      Field<"ICACHE_ENABLE", 0, 1, ReadWrite, "The bit is used to activate the data cache. 0: disable, 1: enable">,
      Field<"ICACHE_WAY_MODE", 1, 1, ReadWrite, "The bit is used to configure cache way mode.0: 4-way, 1: 8-way">,
      Field<"ICACHE_SIZE_MODE", 2, 1, ReadWrite, "The bit is used to configure cache memory size.0: 16KB, 1: 32KB">,
      Field<"ICACHE_BLOCKSIZE_MODE", 3, 1, ReadWrite, "The bit is used to configure cache block size.0: 16 bytes, 1: 32 bytes">,
    ], "******* Description ***********">,
    Register<"ICACHE_CTRL1", 0x64, 32, [
      Field<"ICACHE_SHUT_CORE0_BUS", 0, 1, ReadWrite, "The bit is used to disable core0 ibus, 0: enable, 1: disable">,
      Field<"ICACHE_SHUT_CORE1_BUS", 1, 1, ReadWrite, "The bit is used to disable core1 ibus, 0: enable, 1: disable">,
    ], "******* Description ***********">,
    Register<"ICACHE_TAG_POWER_CTRL", 0x68, 32, [
      Field<"ICACHE_TAG_MEM_FORCE_ON", 0, 1, ReadWrite, "The bit is used to close clock gating of icache tag memory. 1: close gating, 0: open clock gating.">,
      Field<"ICACHE_TAG_MEM_FORCE_PD", 1, 1, ReadWrite, "The bit is used to power icache tag memory down, 0: follow rtc_lslp, 1: power down">,
      Field<"ICACHE_TAG_MEM_FORCE_PU", 2, 1, ReadWrite, "The bit is used to power icache tag memory up, 0: follow rtc_lslp, 1: power up">,
    ], "******* Description ***********">,
    Register<"ICACHE_PRELOCK_CTRL", 0x6c, 32, [
      Field<"ICACHE_PRELOCK_SCT0_EN", 0, 1, ReadWrite, "The bit is used to enable the first section of prelock function.">,
      Field<"ICACHE_PRELOCK_SCT1_EN", 1, 1, ReadWrite, "The bit is used to enable the second section of prelock function.">,
    ], "******* Description ***********">,
    Register<"ICACHE_PRELOCK_SCT0_ADDR", 0x70, 32, [
      Field<"ICACHE_PRELOCK_SCT0_ADDR", 0, 32, ReadWrite, "The bits are used to configure the first start virtual address of data prelock, which is combined with ICACHE_PRELOCK_SCT0_SIZE_REG">,
    ], "******* Description ***********">,
    Register<"ICACHE_PRELOCK_SCT1_ADDR", 0x74, 32, [
      Field<"ICACHE_PRELOCK_SCT1_ADDR", 0, 32, ReadWrite, "The bits are used to configure the second start virtual address of data prelock, which is combined with ICACHE_PRELOCK_SCT1_SIZE_REG">,
    ], "******* Description ***********">,
    Register<"ICACHE_PRELOCK_SCT_SIZE", 0x78, 32, [
      Field<"ICACHE_PRELOCK_SCT1_SIZE", 0, 16, ReadWrite, "The bits are used to configure the second length of data locking, which is combined with ICACHE_PRELOCK_SCT1_ADDR_REG">,
      Field<"ICACHE_PRELOCK_SCT0_SIZE", 16, 16, ReadWrite, "The bits are used to configure the first length of data locking, which is combined with ICACHE_PRELOCK_SCT0_ADDR_REG">,
    ], "******* Description ***********">,
    Register<"ICACHE_LOCK_CTRL", 0x7c, 32, [
      Field<"ICACHE_LOCK_ENA", 0, 1, ReadWrite, "The bit is used to enable lock operation. It will be cleared by hardware after lock operation done.">,
      Field<"ICACHE_UNLOCK_ENA", 1, 1, ReadWrite, "The bit is used to enable unlock operation. It will be cleared by hardware after unlock operation done.">,
      Field<"ICACHE_LOCK_DONE", 2, 1, Read, "The bit is used to indicate unlock/lock operation is finished.">,
    ], "******* Description ***********">,
    Register<"ICACHE_LOCK_ADDR", 0x80, 32, [
      Field<"ICACHE_LOCK_ADDR", 0, 32, ReadWrite, "The bits are used to configure the start virtual address for lock operations. It should be combined with ICACHE_LOCK_SIZE_REG.">,
    ], "******* Description ***********">,
    Register<"ICACHE_LOCK_SIZE", 0x84, 32, [
      Field<"ICACHE_LOCK_SIZE", 0, 16, ReadWrite, "The bits are used to configure the length for lock operations. The bits are the counts of cache block. It should be combined with ICACHE_LOCK_ADDR_REG.">,
    ], "******* Description ***********">,
    Register<"ICACHE_SYNC_CTRL", 0x88, 32, [
      Field<"ICACHE_INVALIDATE_ENA", 0, 1, ReadWrite, "The bit is used to enable invalidate operation. It will be cleared by hardware after invalidate operation done.">,
      Field<"ICACHE_SYNC_DONE", 1, 1, Read, "The bit is used to indicate invalidate operation is finished.">,
    ], "******* Description ***********">,
    Register<"ICACHE_SYNC_ADDR", 0x8c, 32, [
      Field<"ICACHE_SYNC_ADDR", 0, 32, ReadWrite, "The bits are used to configure the start virtual address for clean operations. It should be combined with ICACHE_SYNC_SIZE_REG.">,
    ], "******* Description ***********">,
    Register<"ICACHE_SYNC_SIZE", 0x90, 32, [
      Field<"ICACHE_SYNC_SIZE", 0, 23, ReadWrite, "The bits are used to configure the length for sync operations. The bits are the counts of cache block. It should be combined with ICACHE_SYNC_ADDR_REG.">,
    ], "******* Description ***********">,
    Register<"ICACHE_PRELOAD_CTRL", 0x94, 32, [
      Field<"ICACHE_PRELOAD_ENA", 0, 1, ReadWrite, "The bit is used to enable preload operation. It will be cleared by hardware after preload operation done.">,
      Field<"ICACHE_PRELOAD_DONE", 1, 1, Read, "The bit is used to indicate preload operation is finished.">,
      Field<"ICACHE_PRELOAD_ORDER", 2, 1, ReadWrite, "The bit is used to configure the direction of preload operation. 1: descending, 0: ascending.">,
    ], "******* Description ***********">,
    Register<"ICACHE_PRELOAD_ADDR", 0x98, 32, [
      Field<"ICACHE_PRELOAD_ADDR", 0, 32, ReadWrite, "The bits are used to configure the start virtual address for preload operation. It should be combined with ICACHE_PRELOAD_SIZE_REG.">,
    ], "******* Description ***********">,
    Register<"ICACHE_PRELOAD_SIZE", 0x9c, 32, [
      Field<"ICACHE_PRELOAD_SIZE", 0, 16, ReadWrite, "The bits are used to configure the length for preload operation. The bits are the counts of cache block. It should be combined with ICACHE_PRELOAD_ADDR_REG..">,
    ], "******* Description ***********">,
    Register<"ICACHE_AUTOLOAD_CTRL", 0xa0, 32, [
      Field<"ICACHE_AUTOLOAD_SCT0_ENA", 0, 1, ReadWrite, "The bits are used to enable the first section for autoload operation.">,
      Field<"ICACHE_AUTOLOAD_SCT1_ENA", 1, 1, ReadWrite, "The bits are used to enable the second section for autoload operation.">,
      Field<"ICACHE_AUTOLOAD_ENA", 2, 1, ReadWrite, "The bit is used to enable and disable autoload operation. It is combined with icache_autoload_done. 1: enable, 0: disable.">,
      Field<"ICACHE_AUTOLOAD_DONE", 3, 1, Read, "The bit is used to indicate autoload operation is finished.">,
      Field<"ICACHE_AUTOLOAD_ORDER", 4, 1, ReadWrite, "The bits are used to configure the direction of autoload. 1: descending, 0: ascending.">,
      Field<"ICACHE_AUTOLOAD_RQST", 5, 2, ReadWrite, "The bits are used to configure trigger conditions for autoload. 0/3: cache miss, 1: cache hit, 2: both cache miss and hit.">,
      Field<"ICACHE_AUTOLOAD_SIZE", 7, 2, ReadWrite, "The bits are used to configure the numbers of the cache block for the issuing autoload operation.">,
      Field<"ICACHE_AUTOLOAD_BUFFER_CLEAR", 9, 1, ReadWrite, "The bit is used to clear autoload buffer in icache.">,
    ], "******* Description ***********">,
    Register<"ICACHE_AUTOLOAD_SCT0_ADDR", 0xa4, 32, [
      Field<"ICACHE_AUTOLOAD_SCT0_ADDR", 0, 32, ReadWrite, "The bits are used to configure the start virtual address of the first section for autoload operation. It should be combined with icache_autoload_sct0_ena.">,
    ], "******* Description ***********">,
    Register<"ICACHE_AUTOLOAD_SCT0_SIZE", 0xa8, 32, [
      Field<"ICACHE_AUTOLOAD_SCT0_SIZE", 0, 27, ReadWrite, "The bits are used to configure the length of the first section for autoload operation. It should be combined with icache_autoload_sct0_ena.">,
    ], "******* Description ***********">,
    Register<"ICACHE_AUTOLOAD_SCT1_ADDR", 0xac, 32, [
      Field<"ICACHE_AUTOLOAD_SCT1_ADDR", 0, 32, ReadWrite, "The bits are used to configure the start virtual address of the second section for autoload operation. It should be combined with icache_autoload_sct1_ena.">,
    ], "******* Description ***********">,
    Register<"ICACHE_AUTOLOAD_SCT1_SIZE", 0xb0, 32, [
      Field<"ICACHE_AUTOLOAD_SCT1_SIZE", 0, 27, ReadWrite, "The bits are used to configure the length of the second section for autoload operation. It should be combined with icache_autoload_sct1_ena.">,
    ], "******* Description ***********">,
    Register<"IBUS_TO_FLASH_START_VADDR", 0xb4, 32, [
      Field<"IBUS_TO_FLASH_START_VADDR", 0, 32, ReadWrite, "The bits are used to configure the start virtual address of ibus to access flash. The register is used to give constraints to ibus access counter.">,
    ], "******* Description ***********">,
    Register<"IBUS_TO_FLASH_END_VADDR", 0xb8, 32, [
      Field<"IBUS_TO_FLASH_END_VADDR", 0, 32, ReadWrite, "The bits are used to configure the end virtual address of ibus to access flash. The register is used to give constraints to ibus access counter.">,
    ], "******* Description ***********">,
    Register<"DBUS_TO_FLASH_START_VADDR", 0xbc, 32, [
      Field<"DBUS_TO_FLASH_START_VADDR", 0, 32, ReadWrite, "The bits are used to configure the start virtual address of dbus to access flash. The register is used to give constraints to dbus access counter.">,
    ], "******* Description ***********">,
    Register<"DBUS_TO_FLASH_END_VADDR", 0xc0, 32, [
      Field<"DBUS_TO_FLASH_END_VADDR", 0, 32, ReadWrite, "The bits are used to configure the end virtual address of dbus to access flash. The register is used to give constraints to dbus access counter.">,
    ], "******* Description ***********">,
    Register<"CACHE_ACS_CNT_CLR", 0xc4, 32, [
      Field<"DCACHE_ACS_CNT_CLR", 0, 1, Write, "The bit is used to clear dcache counter.">,
      Field<"ICACHE_ACS_CNT_CLR", 1, 1, Write, "The bit is used to clear icache counter.">,
    ], "******* Description ***********">,
    Register<"IBUS_ACS_MISS_CNT", 0xc8, 32, [
      Field<"IBUS_ACS_MISS_CNT", 0, 32, Read, "The bits are used to count the number of the cache miss caused by ibus access flash/spiram.">,
    ], "******* Description ***********">,
    Register<"IBUS_ACS_CNT", 0xcc, 32, [
      Field<"IBUS_ACS_CNT", 0, 32, Read, "The bits are used to count the number of ibus access flash/spiram through icache.">,
    ], "******* Description ***********">,
    Register<"DBUS_ACS_FLASH_MISS_CNT", 0xd0, 32, [
      Field<"DBUS_ACS_FLASH_MISS_CNT", 0, 32, Read, "The bits are used to count the number of the cache miss caused by dbus access flash.">,
    ], "******* Description ***********">,
    Register<"DBUS_ACS_SPIRAM_MISS_CNT", 0xd4, 32, [
      Field<"DBUS_ACS_SPIRAM_MISS_CNT", 0, 32, Read, "The bits are used to count the number of the cache miss caused by dbus access spiram.">,
    ], "******* Description ***********">,
    Register<"DBUS_ACS_CNT", 0xd8, 32, [
      Field<"DBUS_ACS_CNT", 0, 32, Read, "The bits are used to count the number of dbus access flash/spiram through dcache.">,
    ], "******* Description ***********">,
    Register<"CACHE_ILG_INT_ENA", 0xdc, 32, [
      Field<"ICACHE_SYNC_OP_FAULT_INT_ENA", 0, 1, ReadWrite, "The bit is used to enable interrupt by sync configurations fault.">,
      Field<"ICACHE_PRELOAD_OP_FAULT_INT_ENA", 1, 1, ReadWrite, "The bit is used to enable interrupt by preload configurations fault.">,
      Field<"DCACHE_SYNC_OP_FAULT_INT_ENA", 2, 1, ReadWrite, "The bit is used to enable interrupt by sync configurations fault.">,
      Field<"DCACHE_PRELOAD_OP_FAULT_INT_ENA", 3, 1, ReadWrite, "The bit is used to enable interrupt by preload configurations fault.">,
      Field<"DCACHE_WRITE_FLASH_INT_ENA", 4, 1, ReadWrite, "The bit is used to enable interrupt by dcache trying to write flash.">,
      Field<"MMU_ENTRY_FAULT_INT_ENA", 5, 1, ReadWrite, "The bit is used to enable interrupt by mmu entry fault.">,
      Field<"DCACHE_OCCUPY_EXC_INT_ENA", 6, 1, ReadWrite, "The bit is used to enable interrupt by dcache trying to replace a line whose blocks all have been occupied by occupy-mode.">,
      Field<"IBUS_CNT_OVF_INT_ENA", 7, 1, ReadWrite, "The bit is used to enable interrupt by ibus counter overflow.">,
      Field<"DBUS_CNT_OVF_INT_ENA", 8, 1, ReadWrite, "The bit is used to enable interrupt by dbus counter overflow.">,
    ], "******* Description ***********">,
    Register<"CACHE_ILG_INT_CLR", 0xe0, 32, [
      Field<"ICACHE_SYNC_OP_FAULT_INT_CLR", 0, 1, Write, "The bit is used to clear interrupt by sync configurations fault.">,
      Field<"ICACHE_PRELOAD_OP_FAULT_INT_CLR", 1, 1, Write, "The bit is used to clear interrupt by preload configurations fault.">,
      Field<"DCACHE_SYNC_OP_FAULT_INT_CLR", 2, 1, Write, "The bit is used to clear interrupt by sync configurations fault.">,
      Field<"DCACHE_PRELOAD_OP_FAULT_INT_CLR", 3, 1, Write, "The bit is used to clear interrupt by preload configurations fault.">,
      Field<"DCACHE_WRITE_FLASH_INT_CLR", 4, 1, Write, "The bit is used to clear interrupt by dcache trying to write flash.">,
      Field<"MMU_ENTRY_FAULT_INT_CLR", 5, 1, Write, "The bit is used to clear interrupt by mmu entry fault.">,
      Field<"DCACHE_OCCUPY_EXC_INT_CLR", 6, 1, Write, "The bit is used to clear interrupt by dcache trying to replace a line whose blocks all have been occupied by occupy-mode.">,
      Field<"IBUS_CNT_OVF_INT_CLR", 7, 1, Write, "The bit is used to clear interrupt by ibus counter overflow.">,
      Field<"DBUS_CNT_OVF_INT_CLR", 8, 1, Write, "The bit is used to clear interrupt by dbus counter overflow.">,
    ], "******* Description ***********">,
    Register<"CACHE_ILG_INT_ST", 0xe4, 32, [
      Field<"ICACHE_SYNC_OP_FAULT_ST", 0, 1, Read, "The bit is used to indicate interrupt by sync configurations fault.">,
      Field<"ICACHE_PRELOAD_OP_FAULT_ST", 1, 1, Read, "The bit is used to indicate interrupt by preload configurations fault.">,
      Field<"DCACHE_SYNC_OP_FAULT_ST", 2, 1, Read, "The bit is used to indicate interrupt by sync configurations fault.">,
      Field<"DCACHE_PRELOAD_OP_FAULT_ST", 3, 1, Read, "The bit is used to indicate interrupt by preload configurations fault.">,
      Field<"DCACHE_WRITE_FLASH_ST", 4, 1, Read, "The bit is used to indicate interrupt by dcache trying to write flash.">,
      Field<"MMU_ENTRY_FAULT_ST", 5, 1, Read, "The bit is used to indicate interrupt by mmu entry fault.">,
      Field<"DCACHE_OCCUPY_EXC_ST", 6, 1, Read, "The bit is used to indicate interrupt by dcache trying to replace a line whose blocks all have been occupied by occupy-mode.">,
      Field<"IBUS_ACS_CNT_OVF_ST", 7, 1, Read, "The bit is used to indicate interrupt by ibus access flash/spiram counter overflow.">,
      Field<"IBUS_ACS_MISS_CNT_OVF_ST", 8, 1, Read, "The bit is used to indicate interrupt by ibus access flash/spiram miss counter overflow.">,
      Field<"DBUS_ACS_CNT_OVF_ST", 9, 1, Read, "The bit is used to indicate interrupt by dbus access flash/spiram counter overflow.">,
      Field<"DBUS_ACS_FLASH_MISS_CNT_OVF_ST", 10, 1, Read, "The bit is used to indicate interrupt by dbus access flash miss counter overflow.">,
      Field<"DBUS_ACS_SPIRAM_MISS_CNT_OVF_ST", 11, 1, Read, "The bit is used to indicate interrupt by dbus access spiram miss counter overflow.">,
    ], "******* Description ***********">,
    Register<"CORE0_ACS_CACHE_INT_ENA", 0xe8, 32, [
      Field<"CORE0_IBUS_ACS_MSK_IC_INT_ENA", 0, 1, ReadWrite, "The bit is used to enable interrupt by cpu access icache while the corresponding ibus is disabled which include speculative access.">,
      Field<"CORE0_IBUS_WR_IC_INT_ENA", 1, 1, ReadWrite, "The bit is used to enable interrupt by ibus trying to write icache">,
      Field<"CORE0_IBUS_REJECT_INT_ENA", 2, 1, ReadWrite, "The bit is used to enable interrupt by authentication fail.">,
      Field<"CORE0_DBUS_ACS_MSK_DC_INT_ENA", 3, 1, ReadWrite, "The bit is used to enable interrupt by cpu access dcache while the corresponding dbus is disabled which include speculative access.">,
      Field<"CORE0_DBUS_REJECT_INT_ENA", 4, 1, ReadWrite, "The bit is used to enable interrupt by authentication fail.">,
    ], "******* Description ***********">,
    Register<"CORE0_ACS_CACHE_INT_CLR", 0xec, 32, [
      Field<"CORE0_IBUS_ACS_MSK_IC_INT_CLR", 0, 1, Write, "The bit is used to clear interrupt by cpu access icache while the corresponding ibus is disabled or icache is disabled which include speculative access.">,
      Field<"CORE0_IBUS_WR_IC_INT_CLR", 1, 1, Write, "The bit is used to clear interrupt by ibus trying to write icache">,
      Field<"CORE0_IBUS_REJECT_INT_CLR", 2, 1, Write, "The bit is used to clear interrupt by authentication fail.">,
      Field<"CORE0_DBUS_ACS_MSK_DC_INT_CLR", 3, 1, Write, "The bit is used to clear interrupt by cpu access dcache while the corresponding dbus is disabled or dcache is disabled which include speculative access.">,
      Field<"CORE0_DBUS_REJECT_INT_CLR", 4, 1, Write, "The bit is used to clear interrupt by authentication fail.">,
    ], "******* Description ***********">,
    Register<"CORE0_ACS_CACHE_INT_ST", 0xf0, 32, [
      Field<"CORE0_IBUS_ACS_MSK_ICACHE_ST", 0, 1, Read, "The bit is used to indicate interrupt by cpu access icache while the core0_ibus is disabled or icache is disabled which include speculative access.">,
      Field<"CORE0_IBUS_WR_ICACHE_ST", 1, 1, Read, "The bit is used to indicate interrupt by ibus trying to write icache">,
      Field<"CORE0_IBUS_REJECT_ST", 2, 1, Read, "The bit is used to indicate interrupt by authentication fail.">,
      Field<"CORE0_DBUS_ACS_MSK_DCACHE_ST", 3, 1, Read, "The bit is used to indicate interrupt by cpu access dcache while the core0_dbus is disabled or dcache is disabled which include speculative access.">,
      Field<"CORE0_DBUS_REJECT_ST", 4, 1, Read, "The bit is used to indicate interrupt by authentication fail.">,
    ], "******* Description ***********">,
    Register<"CORE1_ACS_CACHE_INT_ENA", 0xf4, 32, [
      Field<"CORE1_IBUS_ACS_MSK_IC_INT_ENA", 0, 1, ReadWrite, "The bit is used to enable interrupt by cpu access icache while the corresponding ibus is disabled which include speculative access.">,
      Field<"CORE1_IBUS_WR_IC_INT_ENA", 1, 1, ReadWrite, "The bit is used to enable interrupt by ibus trying to write icache">,
      Field<"CORE1_IBUS_REJECT_INT_ENA", 2, 1, ReadWrite, "The bit is used to enable interrupt by authentication fail.">,
      Field<"CORE1_DBUS_ACS_MSK_DC_INT_ENA", 3, 1, ReadWrite, "The bit is used to enable interrupt by cpu access dcache while the corresponding dbus is disabled which include speculative access.">,
      Field<"CORE1_DBUS_REJECT_INT_ENA", 4, 1, ReadWrite, "The bit is used to enable interrupt by authentication fail.">,
    ], "******* Description ***********">,
    Register<"CORE1_ACS_CACHE_INT_CLR", 0xf8, 32, [
      Field<"CORE1_IBUS_ACS_MSK_IC_INT_CLR", 0, 1, Write, "The bit is used to clear interrupt by cpu access icache while the corresponding ibus is disabled or icache is disabled which include speculative access.">,
      Field<"CORE1_IBUS_WR_IC_INT_CLR", 1, 1, Write, "The bit is used to clear interrupt by ibus trying to write icache">,
      Field<"CORE1_IBUS_REJECT_INT_CLR", 2, 1, Write, "The bit is used to clear interrupt by authentication fail.">,
      Field<"CORE1_DBUS_ACS_MSK_DC_INT_CLR", 3, 1, Write, "The bit is used to clear interrupt by cpu access dcache while the corresponding dbus is disabled or dcache is disabled which include speculative access.">,
      Field<"CORE1_DBUS_REJECT_INT_CLR", 4, 1, Write, "The bit is used to clear interrupt by authentication fail.">,
    ], "******* Description ***********">,
    Register<"CORE1_ACS_CACHE_INT_ST", 0xfc, 32, [
      Field<"CORE1_IBUS_ACS_MSK_ICACHE_ST", 0, 1, Read, "The bit is used to indicate interrupt by cpu access icache while the core1_ibus is disabled or icache is disabled which include speculative access.">,
      Field<"CORE1_IBUS_WR_ICACHE_ST", 1, 1, Read, "The bit is used to indicate interrupt by ibus trying to write icache">,
      Field<"CORE1_IBUS_REJECT_ST", 2, 1, Read, "The bit is used to indicate interrupt by authentication fail.">,
      Field<"CORE1_DBUS_ACS_MSK_DCACHE_ST", 3, 1, Read, "The bit is used to indicate interrupt by cpu access dcache while the core1_dbus is disabled or dcache is disabled which include speculative access.">,
      Field<"CORE1_DBUS_REJECT_ST", 4, 1, Read, "The bit is used to indicate interrupt by authentication fail.">,
    ], "******* Description ***********">,
    Register<"CORE0_DBUS_REJECT_ST", 0x100, 32, [
      Field<"CORE0_DBUS_TAG_ATTR", 0, 3, Read, "The bits are used to indicate the attribute of data from external memory when authentication fail. 0: invalidate, 1: execute-able, 2: read-able, 4: write-able.">,
      Field<"CORE0_DBUS_ATTR", 3, 3, Read, "The bits are used to indicate the attribute of CPU access dbus when authentication fail. 0: invalidate, 1: execute-able, 2: read-able, 4: write-able.">,
      Field<"CORE0_DBUS_WORLD", 6, 1, Read, "The bit is used to indicate the world of CPU access dbus when authentication fail. 0: WORLD0, 1: WORLD1">,
    ], "******* Description ***********">,
    Register<"CORE0_DBUS_REJECT_VADDR", 0x104, 32, [
      Field<"CORE0_DBUS_VADDR", 0, 32, Read, "The bits are used to indicate the virtual address of CPU access dbus when authentication fail.">,
    ], "******* Description ***********">,
    Register<"CORE0_IBUS_REJECT_ST", 0x108, 32, [
      Field<"CORE0_IBUS_TAG_ATTR", 0, 3, Read, "The bits are used to indicate the attribute of data from external memory when authentication fail. 0: invalidate, 1: execute-able, 2: read-able, 4: write-able.">,
      Field<"CORE0_IBUS_ATTR", 3, 3, Read, "The bits are used to indicate the attribute of CPU access ibus when authentication fail. 0: invalidate, 1: execute-able, 2: read-able">,
      Field<"CORE0_IBUS_WORLD", 6, 1, Read, "The bit is used to indicate the world of CPU access ibus when authentication fail. 0: WORLD0, 1: WORLD1">,
    ], "******* Description ***********">,
    Register<"CORE0_IBUS_REJECT_VADDR", 0x10c, 32, [
      Field<"CORE0_IBUS_VADDR", 0, 32, Read, "The bits are used to indicate the virtual address of CPU access ibus when authentication fail.">,
    ], "******* Description ***********">,
    Register<"CORE1_DBUS_REJECT_ST", 0x110, 32, [
      Field<"CORE1_DBUS_TAG_ATTR", 0, 3, Read, "The bits are used to indicate the attribute of data from external memory when authentication fail. 0: invalidate, 1: execute-able, 2: read-able, 4: write-able.">,
      Field<"CORE1_DBUS_ATTR", 3, 3, Read, "The bits are used to indicate the attribute of CPU access dbus when authentication fail. 0: invalidate, 1: execute-able, 2: read-able, 4: write-able.">,
      Field<"CORE1_DBUS_WORLD", 6, 1, Read, "The bit is used to indicate the world of CPU access dbus when authentication fail. 0: WORLD0, 1: WORLD1">,
    ], "******* Description ***********">,
    Register<"CORE1_DBUS_REJECT_VADDR", 0x114, 32, [
      Field<"CORE1_DBUS_VADDR", 0, 32, Read, "The bits are used to indicate the virtual address of CPU access dbus when authentication fail.">,
    ], "******* Description ***********">,
    Register<"CORE1_IBUS_REJECT_ST", 0x118, 32, [
      Field<"CORE1_IBUS_TAG_ATTR", 0, 3, Read, "The bits are used to indicate the attribute of data from external memory when authentication fail. 0: invalidate, 1: execute-able, 2: read-able, 4: write-able.">,
      Field<"CORE1_IBUS_ATTR", 3, 3, Read, "The bits are used to indicate the attribute of CPU access ibus when authentication fail. 0: invalidate, 1: execute-able, 2: read-able">,
      Field<"CORE1_IBUS_WORLD", 6, 1, Read, "The bit is used to indicate the world of CPU access ibus when authentication fail. 0: WORLD0, 1: WORLD1">,
    ], "******* Description ***********">,
    Register<"CORE1_IBUS_REJECT_VADDR", 0x11c, 32, [
      Field<"CORE1_IBUS_VADDR", 0, 32, Read, "The bits are used to indicate the virtual address of CPU access ibus when authentication fail.">,
    ], "******* Description ***********">,
    Register<"CACHE_MMU_FAULT_CONTENT", 0x120, 32, [
      Field<"CACHE_MMU_FAULT_CONTENT", 0, 16, Read, "The bits are used to indicate the content of mmu entry which cause mmu fault..">,
      Field<"CACHE_MMU_FAULT_CODE", 16, 4, Read, "The right-most 3 bits are used to indicate the operations which cause mmu fault occurrence. 0: default, 1: cpu miss, 2: preload miss, 3: writeback, 4: cpu miss evict recovery address, 5: load miss evict recovery address, 6: external dma tx, 7: external dma rx. The most significant bit is used to indicate this operation occurs in which one icache.">,
    ], "******* Description ***********">,
    Register<"CACHE_MMU_FAULT_VADDR", 0x124, 32, [
      Field<"CACHE_MMU_FAULT_VADDR", 0, 32, Read, "The bits are used to indicate the virtual address which cause mmu fault..">,
    ], "******* Description ***********">,
    Register<"CACHE_WRAP_AROUND_CTRL", 0x128, 32, [
      Field<"CACHE_FLASH_WRAP_AROUND", 0, 1, ReadWrite, "The bit is used to enable wrap around mode when read data from flash.">,
      Field<"CACHE_SRAM_RD_WRAP_AROUND", 1, 1, ReadWrite, "The bit is used to enable wrap around mode when read data from spiram.">,
    ], "******* Description ***********">,
    Register<"CACHE_MMU_POWER_CTRL", 0x12c, 32, [
      Field<"CACHE_MMU_MEM_FORCE_ON", 0, 1, ReadWrite, "The bit is used to enable clock gating to save power when access mmu memory, 0: enable, 1: disable">,
      Field<"CACHE_MMU_MEM_FORCE_PD", 1, 1, ReadWrite, "The bit is used to power mmu memory down, 0: follow_rtc_lslp_pd, 1: power down">,
      Field<"CACHE_MMU_MEM_FORCE_PU", 2, 1, ReadWrite, "The bit is used to power mmu memory down, 0: follow_rtc_lslp_pd, 1: power up">,
    ], "******* Description ***********">,
    Register<"CACHE_STATE", 0x130, 32, [
      Field<"ICACHE_STATE", 0, 12, Read, "The bit is used to indicate whether icache main fsm is in idle state or not. 1: in idle state, 0: not in idle state">,
      Field<"DCACHE_STATE", 12, 12, Read, "The bit is used to indicate whether dcache main fsm is in idle state or not. 1: in idle state, 0: not in idle state">,
    ], "******* Description ***********">,
    Register<"CACHE_ENCRYPT_DECRYPT_RECORD_DISABLE", 0x134, 32, [
      Field<"RECORD_DISABLE_DB_ENCRYPT", 0, 1, ReadWrite, "Reserved">,
      Field<"RECORD_DISABLE_G0CB_DECRYPT", 1, 1, ReadWrite, "Reserved">,
    ], "******* Description ***********">,
    Register<"CACHE_ENCRYPT_DECRYPT_CLK_FORCE_ON", 0x138, 32, [
      Field<"CLK_FORCE_ON_MANUAL_CRYPT", 0, 1, ReadWrite, "The bit is used to close clock gating of manual crypt clock. 1: close gating, 0: open clock gating.">,
      Field<"CLK_FORCE_ON_AUTO_CRYPT", 1, 1, ReadWrite, "The bit is used to close clock gating of automatic crypt clock. 1: close gating, 0: open clock gating.">,
      Field<"CLK_FORCE_ON_CRYPT", 2, 1, ReadWrite, "The bit is used to close clock gating of external memory encrypt and decrypt clock. 1: close gating, 0: open clock gating.">,
    ], "******* Description ***********">,
    Register<"CACHE_BRIDGE_ARBITER_CTRL", 0x13c, 32, [
      Field<"ALLOC_WB_HOLD_ARBITER", 0, 1, ReadWrite, "Reserved">,
    ], "******* Description ***********">,
    Register<"CACHE_PRELOAD_INT_CTRL", 0x140, 32, [
      Field<"ICACHE_PRELOAD_INT_ST", 0, 1, Read, "The bit is used to indicate the interrupt by icache pre-load done.">,
      Field<"ICACHE_PRELOAD_INT_ENA", 1, 1, ReadWrite, "The bit is used to enable the interrupt by icache pre-load done.">,
      Field<"ICACHE_PRELOAD_INT_CLR", 2, 1, Write, "The bit is used to clear the interrupt by icache pre-load done.">,
      Field<"DCACHE_PRELOAD_INT_ST", 3, 1, Read, "The bit is used to indicate the interrupt by dcache pre-load done.">,
      Field<"DCACHE_PRELOAD_INT_ENA", 4, 1, ReadWrite, "The bit is used to enable the interrupt by dcache pre-load done.">,
      Field<"DCACHE_PRELOAD_INT_CLR", 5, 1, Write, "The bit is used to clear the interrupt by dcache pre-load done.">,
    ], "******* Description ***********">,
    Register<"CACHE_SYNC_INT_CTRL", 0x144, 32, [
      Field<"ICACHE_SYNC_INT_ST", 0, 1, Read, "The bit is used to indicate the interrupt by icache sync done.">,
      Field<"ICACHE_SYNC_INT_ENA", 1, 1, ReadWrite, "The bit is used to enable the interrupt by icache sync done.">,
      Field<"ICACHE_SYNC_INT_CLR", 2, 1, Write, "The bit is used to clear the interrupt by icache sync done.">,
      Field<"DCACHE_SYNC_INT_ST", 3, 1, Read, "The bit is used to indicate the interrupt by dcache sync done.">,
      Field<"DCACHE_SYNC_INT_ENA", 4, 1, ReadWrite, "The bit is used to enable the interrupt by dcache sync done.">,
      Field<"DCACHE_SYNC_INT_CLR", 5, 1, Write, "The bit is used to clear the interrupt by dcache sync done.">,
    ], "******* Description ***********">,
    Register<"CACHE_MMU_OWNER", 0x148, 32, [
      Field<"CACHE_MMU_OWNER", 0, 24, ReadWrite, "The bits are used to specify the owner of MMU.bit0: icache, bit1: dcache, bit2: dma, bit3: reserved.">,
    ], "******* Description ***********">,
    Register<"CACHE_CONF_MISC", 0x14c, 32, [
      Field<"CACHE_IGNORE_PRELOAD_MMU_ENTRY_FAULT", 0, 1, ReadWrite, "The bit is used to disable checking mmu entry fault by preload operation.">,
      Field<"CACHE_IGNORE_SYNC_MMU_ENTRY_FAULT", 1, 1, ReadWrite, "The bit is used to disable checking mmu entry fault by sync operation.">,
      Field<"CACHE_TRACE_ENA", 2, 1, ReadWrite, "The bit is used to enable cache trace function.">,
    ], "******* Description ***********">,
    Register<"DCACHE_FREEZE", 0x150, 32, [
      Field<"ENA", 0, 1, ReadWrite, "The bit is used to enable dcache freeze mode">,
      Field<"MODE", 1, 1, ReadWrite, "The bit is used to configure freeze mode, 0: assert busy if CPU miss 1: assert hit if CPU miss">,
      Field<"DONE", 2, 1, Read, "The bit is used to indicate dcache freeze success">,
    ], "******* Description ***********">,
    Register<"ICACHE_FREEZE", 0x154, 32, [
      Field<"ENA", 0, 1, ReadWrite, "The bit is used to enable icache freeze mode">,
      Field<"MODE", 1, 1, ReadWrite, "The bit is used to configure freeze mode, 0: assert busy if CPU miss 1: assert hit if CPU miss">,
      Field<"DONE", 2, 1, Read, "The bit is used to indicate icache freeze success">,
    ], "******* Description ***********">,
    Register<"ICACHE_ATOMIC_OPERATE_ENA", 0x158, 32, [
      Field<"ICACHE_ATOMIC_OPERATE_ENA", 0, 1, ReadWrite, "The bit is used to activate icache atomic operation protection. In this case, sync/lock operation can not interrupt miss-work. This feature does not work during invalidateAll operation.">,
    ], "******* Description ***********">,
    Register<"DCACHE_ATOMIC_OPERATE_ENA", 0x15c, 32, [
      Field<"DCACHE_ATOMIC_OPERATE_ENA", 0, 1, ReadWrite, "The bit is used to activate dcache atomic operation protection. In this case, sync/lock/occupy operation can not interrupt miss-work. This feature does not work during invalidateAll operation.">,
    ], "******* Description ***********">,
    Register<"CACHE_REQUEST", 0x160, 32, [
      Field<"BYPASS", 0, 1, ReadWrite, "The bit is used to disable request recording which could cause performance issue">,
    ], "******* Description ***********">,
    Register<"CLOCK_GATE", 0x164, 32, [
      Field<"CLK_EN", 0, 1, ReadWrite, "Reserved">,
    ], "******* Description ***********">,
    Register<"CACHE_TAG_OBJECT_CTRL", 0x180, 32, [
      Field<"ICACHE_TAG_OBJECT", 0, 1, ReadWrite, "Set this bit to set icache tag memory as object. This bit should be onehot with the others fields inside this register.">,
      Field<"DCACHE_TAG_OBJECT", 1, 1, ReadWrite, "Set this bit to set dcache tag memory as object. This bit should be onehot with the others fields inside this register.">,
    ], "******* Description ***********">,
    Register<"CACHE_TAG_WAY_OBJECT", 0x184, 32, [
      Field<"CACHE_TAG_WAY_OBJECT", 0, 3, ReadWrite, "Set this bits to select which way of the tag-object will be accessed. 0: way0, 1: way1, 2: way2, 3: way3, .., 7: way7.">,
    ], "******* Description ***********">,
    Register<"CACHE_VADDR", 0x188, 32, [
      Field<"CACHE_VADDR", 0, 32, ReadWrite, "Those bits stores the virtual address which will decide where inside the specified tag memory object will be accessed.">,
    ], "******* Description ***********">,
    Register<"CACHE_TAG_CONTENT", 0x18c, 32, [
      Field<"CACHE_TAG_CONTENT", 0, 32, ReadWrite, "This is a constant place where we can write data to or read data from the tag memory on the specified cache.">,
    ], "******* Description ***********">,
    Register<"DATE", 0x3fc, 32, [
      Field<"DATE", 0, 28, ReadWrite, "version information.">,
    ], "******* Description ***********">,
  ];
}

class EXTMEMInstance<string Name, int Base> : PeripheralInstance<Name, Base, EXTMEMPeripheral>;
def EXTMEM : EXTMEMInstance<"EXTMEM", 0x600c4000>;

#endif // _PERIPHERALS_EXTMEM_TD
