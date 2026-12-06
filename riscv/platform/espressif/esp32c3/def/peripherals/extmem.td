#ifndef _PERIPHERALS_EXTMEM_TD
#define _PERIPHERALS_EXTMEM_TD

include "base.td"

def EXTMEMPeripheral : PeripheralType<"EXTMEM", "External Memory"> {
  let accessWidth = 32;
  let registers = [
    Register<"ICACHE_CTRL", 0x0, 32, [
      Field<"ICACHE_ENABLE", 0, 1, ReadWrite, "The bit is used to activate the data cache. 0: disable, 1: enable">,
    ], "This description will be updated in the near future.">,
    Register<"ICACHE_CTRL1", 0x4, 32, [
      Field<"ICACHE_SHUT_IBUS", 0, 1, ReadWrite, "The bit is used to disable core0 ibus, 0: enable, 1: disable">,
      Field<"ICACHE_SHUT_DBUS", 1, 1, ReadWrite, "The bit is used to disable core1 ibus, 0: enable, 1: disable">,
    ], "This description will be updated in the near future.">,
    Register<"ICACHE_TAG_POWER_CTRL", 0x8, 32, [
      Field<"ICACHE_TAG_MEM_FORCE_ON", 0, 1, ReadWrite, "The bit is used to close clock gating of icache tag memory. 1: close gating, 0: open clock gating.">,
      Field<"ICACHE_TAG_MEM_FORCE_PD", 1, 1, ReadWrite, "The bit is used to power icache tag memory down, 0: follow rtc_lslp, 1: power down">,
      Field<"ICACHE_TAG_MEM_FORCE_PU", 2, 1, ReadWrite, "The bit is used to power icache tag memory up, 0: follow rtc_lslp, 1: power up">,
    ], "This description will be updated in the near future.">,
    Register<"ICACHE_PRELOCK_CTRL", 0xc, 32, [
      Field<"ICACHE_PRELOCK_SCT0_EN", 0, 1, ReadWrite, "The bit is used to enable the first section of prelock function.">,
      Field<"ICACHE_PRELOCK_SCT1_EN", 1, 1, ReadWrite, "The bit is used to enable the second section of prelock function.">,
    ], "This description will be updated in the near future.">,
    Register<"ICACHE_PRELOCK_SCT0_ADDR", 0x10, 32, [
      Field<"ICACHE_PRELOCK_SCT0_ADDR", 0, 32, ReadWrite, "The bits are used to configure the first start virtual address of data prelock, which is combined with ICACHE_PRELOCK_SCT0_SIZE_REG">,
    ], "This description will be updated in the near future.">,
    Register<"ICACHE_PRELOCK_SCT1_ADDR", 0x14, 32, [
      Field<"ICACHE_PRELOCK_SCT1_ADDR", 0, 32, ReadWrite, "The bits are used to configure the second start virtual address of data prelock, which is combined with ICACHE_PRELOCK_SCT1_SIZE_REG">,
    ], "This description will be updated in the near future.">,
    Register<"ICACHE_PRELOCK_SCT_SIZE", 0x18, 32, [
      Field<"ICACHE_PRELOCK_SCT1_SIZE", 0, 16, ReadWrite, "The bits are used to configure the second length of data locking, which is combined with ICACHE_PRELOCK_SCT1_ADDR_REG">,
      Field<"ICACHE_PRELOCK_SCT0_SIZE", 16, 16, ReadWrite, "The bits are used to configure the first length of data locking, which is combined with ICACHE_PRELOCK_SCT0_ADDR_REG">,
    ], "This description will be updated in the near future.">,
    Register<"ICACHE_LOCK_CTRL", 0x1c, 32, [
      Field<"ICACHE_LOCK_ENA", 0, 1, ReadWrite, "The bit is used to enable lock operation. It will be cleared by hardware after lock operation done.">,
      Field<"ICACHE_UNLOCK_ENA", 1, 1, ReadWrite, "The bit is used to enable unlock operation. It will be cleared by hardware after unlock operation done.">,
      Field<"ICACHE_LOCK_DONE", 2, 1, Read, "The bit is used to indicate unlock/lock operation is finished.">,
    ], "This description will be updated in the near future.">,
    Register<"ICACHE_LOCK_ADDR", 0x20, 32, [
      Field<"ICACHE_LOCK_ADDR", 0, 32, ReadWrite, "The bits are used to configure the start virtual address for lock operations. It should be combined with ICACHE_LOCK_SIZE_REG.">,
    ], "This description will be updated in the near future.">,
    Register<"ICACHE_LOCK_SIZE", 0x24, 32, [
      Field<"ICACHE_LOCK_SIZE", 0, 16, ReadWrite, "The bits are used to configure the length for lock operations. The bits are the counts of cache block. It should be combined with ICACHE_LOCK_ADDR_REG.">,
    ], "This description will be updated in the near future.">,
    Register<"ICACHE_SYNC_CTRL", 0x28, 32, [
      Field<"ICACHE_INVALIDATE_ENA", 0, 1, ReadWrite, "The bit is used to enable invalidate operation. It will be cleared by hardware after invalidate operation done.">,
      Field<"ICACHE_SYNC_DONE", 1, 1, Read, "The bit is used to indicate invalidate operation is finished.">,
    ], "This description will be updated in the near future.">,
    Register<"ICACHE_SYNC_ADDR", 0x2c, 32, [
      Field<"ICACHE_SYNC_ADDR", 0, 32, ReadWrite, "The bits are used to configure the start virtual address for clean operations. It should be combined with ICACHE_SYNC_SIZE_REG.">,
    ], "This description will be updated in the near future.">,
    Register<"ICACHE_SYNC_SIZE", 0x30, 32, [
      Field<"ICACHE_SYNC_SIZE", 0, 23, ReadWrite, "The bits are used to configure the length for sync operations. The bits are the counts of cache block. It should be combined with ICACHE_SYNC_ADDR_REG.">,
    ], "This description will be updated in the near future.">,
    Register<"ICACHE_PRELOAD_CTRL", 0x34, 32, [
      Field<"ICACHE_PRELOAD_ENA", 0, 1, ReadWrite, "The bit is used to enable preload operation. It will be cleared by hardware after preload operation done.">,
      Field<"ICACHE_PRELOAD_DONE", 1, 1, Read, "The bit is used to indicate preload operation is finished.">,
      Field<"ICACHE_PRELOAD_ORDER", 2, 1, ReadWrite, "The bit is used to configure the direction of preload operation. 1: descending, 0: ascending.">,
    ], "This description will be updated in the near future.">,
    Register<"ICACHE_PRELOAD_ADDR", 0x38, 32, [
      Field<"ICACHE_PRELOAD_ADDR", 0, 32, ReadWrite, "The bits are used to configure the start virtual address for preload operation. It should be combined with ICACHE_PRELOAD_SIZE_REG.">,
    ], "This description will be updated in the near future.">,
    Register<"ICACHE_PRELOAD_SIZE", 0x3c, 32, [
      Field<"ICACHE_PRELOAD_SIZE", 0, 16, ReadWrite, "The bits are used to configure the length for preload operation. The bits are the counts of cache block. It should be combined with ICACHE_PRELOAD_ADDR_REG..">,
    ], "This description will be updated in the near future.">,
    Register<"ICACHE_AUTOLOAD_CTRL", 0x40, 32, [
      Field<"ICACHE_AUTOLOAD_SCT0_ENA", 0, 1, ReadWrite, "The bits are used to enable the first section for autoload operation.">,
      Field<"ICACHE_AUTOLOAD_SCT1_ENA", 1, 1, ReadWrite, "The bits are used to enable the second section for autoload operation.">,
      Field<"ICACHE_AUTOLOAD_ENA", 2, 1, ReadWrite, "The bit is used to enable and disable autoload operation. It is combined with icache_autoload_done. 1: enable, 0: disable.">,
      Field<"ICACHE_AUTOLOAD_DONE", 3, 1, Read, "The bit is used to indicate autoload operation is finished.">,
      Field<"ICACHE_AUTOLOAD_ORDER", 4, 1, ReadWrite, "The bits are used to configure the direction of autoload. 1: descending, 0: ascending.">,
      Field<"ICACHE_AUTOLOAD_RQST", 5, 2, ReadWrite, "The bits are used to configure trigger conditions for autoload. 0/3: cache miss, 1: cache hit, 2: both cache miss and hit.">,
    ], "This description will be updated in the near future.">,
    Register<"ICACHE_AUTOLOAD_SCT0_ADDR", 0x44, 32, [
      Field<"ICACHE_AUTOLOAD_SCT0_ADDR", 0, 32, ReadWrite, "The bits are used to configure the start virtual address of the first section for autoload operation. It should be combined with icache_autoload_sct0_ena.">,
    ], "This description will be updated in the near future.">,
    Register<"ICACHE_AUTOLOAD_SCT0_SIZE", 0x48, 32, [
      Field<"ICACHE_AUTOLOAD_SCT0_SIZE", 0, 27, ReadWrite, "The bits are used to configure the length of the first section for autoload operation. It should be combined with icache_autoload_sct0_ena.">,
    ], "This description will be updated in the near future.">,
    Register<"ICACHE_AUTOLOAD_SCT1_ADDR", 0x4c, 32, [
      Field<"ICACHE_AUTOLOAD_SCT1_ADDR", 0, 32, ReadWrite, "The bits are used to configure the start virtual address of the second section for autoload operation. It should be combined with icache_autoload_sct1_ena.">,
    ], "This description will be updated in the near future.">,
    Register<"ICACHE_AUTOLOAD_SCT1_SIZE", 0x50, 32, [
      Field<"ICACHE_AUTOLOAD_SCT1_SIZE", 0, 27, ReadWrite, "The bits are used to configure the length of the second section for autoload operation. It should be combined with icache_autoload_sct1_ena.">,
    ], "This description will be updated in the near future.">,
    Register<"IBUS_TO_FLASH_START_VADDR", 0x54, 32, [
      Field<"IBUS_TO_FLASH_START_VADDR", 0, 32, ReadWrite, "The bits are used to configure the start virtual address of ibus to access flash. The register is used to give constraints to ibus access counter.">,
    ], "This description will be updated in the near future.">,
    Register<"IBUS_TO_FLASH_END_VADDR", 0x58, 32, [
      Field<"IBUS_TO_FLASH_END_VADDR", 0, 32, ReadWrite, "The bits are used to configure the end virtual address of ibus to access flash. The register is used to give constraints to ibus access counter.">,
    ], "This description will be updated in the near future.">,
    Register<"DBUS_TO_FLASH_START_VADDR", 0x5c, 32, [
      Field<"DBUS_TO_FLASH_START_VADDR", 0, 32, ReadWrite, "The bits are used to configure the start virtual address of dbus to access flash. The register is used to give constraints to dbus access counter.">,
    ], "This description will be updated in the near future.">,
    Register<"DBUS_TO_FLASH_END_VADDR", 0x60, 32, [
      Field<"DBUS_TO_FLASH_END_VADDR", 0, 32, ReadWrite, "The bits are used to configure the end virtual address of dbus to access flash. The register is used to give constraints to dbus access counter.">,
    ], "This description will be updated in the near future.">,
    Register<"CACHE_ACS_CNT_CLR", 0x64, 32, [
      Field<"IBUS_ACS_CNT_CLR", 0, 1, Write, "The bit is used to clear ibus counter.">,
      Field<"DBUS_ACS_CNT_CLR", 1, 1, Write, "The bit is used to clear dbus counter.">,
    ], "This description will be updated in the near future.">,
    Register<"IBUS_ACS_MISS_CNT", 0x68, 32, [
      Field<"IBUS_ACS_MISS_CNT", 0, 32, Read, "The bits are used to count the number of the cache miss caused by ibus access flash.">,
    ], "This description will be updated in the near future.">,
    Register<"IBUS_ACS_CNT", 0x6c, 32, [
      Field<"IBUS_ACS_CNT", 0, 32, Read, "The bits are used to count the number of ibus access flash through icache.">,
    ], "This description will be updated in the near future.">,
    Register<"DBUS_ACS_FLASH_MISS_CNT", 0x70, 32, [
      Field<"DBUS_ACS_FLASH_MISS_CNT", 0, 32, Read, "The bits are used to count the number of the cache miss caused by dbus access flash.">,
    ], "This description will be updated in the near future.">,
    Register<"DBUS_ACS_CNT", 0x74, 32, [
      Field<"DBUS_ACS_CNT", 0, 32, Read, "The bits are used to count the number of dbus access flash through icache.">,
    ], "This description will be updated in the near future.">,
    Register<"CACHE_ILG_INT_ENA", 0x78, 32, [
      Field<"ICACHE_SYNC_OP_FAULT_INT_ENA", 0, 1, ReadWrite, "The bit is used to enable interrupt by sync configurations fault.">,
      Field<"ICACHE_PRELOAD_OP_FAULT_INT_ENA", 1, 1, ReadWrite, "The bit is used to enable interrupt by preload configurations fault.">,
      Field<"MMU_ENTRY_FAULT_INT_ENA", 5, 1, ReadWrite, "The bit is used to enable interrupt by mmu entry fault.">,
      Field<"IBUS_CNT_OVF_INT_ENA", 7, 1, ReadWrite, "The bit is used to enable interrupt by ibus counter overflow.">,
      Field<"DBUS_CNT_OVF_INT_ENA", 8, 1, ReadWrite, "The bit is used to enable interrupt by dbus counter overflow.">,
    ], "This description will be updated in the near future.">,
    Register<"CACHE_ILG_INT_CLR", 0x7c, 32, [
      Field<"ICACHE_SYNC_OP_FAULT_INT_CLR", 0, 1, Write, "The bit is used to clear interrupt by sync configurations fault.">,
      Field<"ICACHE_PRELOAD_OP_FAULT_INT_CLR", 1, 1, Write, "The bit is used to clear interrupt by preload configurations fault.">,
      Field<"MMU_ENTRY_FAULT_INT_CLR", 5, 1, Write, "The bit is used to clear interrupt by mmu entry fault.">,
      Field<"IBUS_CNT_OVF_INT_CLR", 7, 1, Write, "The bit is used to clear interrupt by ibus counter overflow.">,
      Field<"DBUS_CNT_OVF_INT_CLR", 8, 1, Write, "The bit is used to clear interrupt by dbus counter overflow.">,
    ], "This description will be updated in the near future.">,
    Register<"CACHE_ILG_INT_ST", 0x80, 32, [
      Field<"ICACHE_SYNC_OP_FAULT_ST", 0, 1, Read, "The bit is used to indicate interrupt by sync configurations fault.">,
      Field<"ICACHE_PRELOAD_OP_FAULT_ST", 1, 1, Read, "The bit is used to indicate interrupt by preload configurations fault.">,
      Field<"MMU_ENTRY_FAULT_ST", 5, 1, Read, "The bit is used to indicate interrupt by mmu entry fault.">,
      Field<"IBUS_ACS_CNT_OVF_ST", 7, 1, Read, "The bit is used to indicate interrupt by ibus access flash/spiram counter overflow.">,
      Field<"IBUS_ACS_MISS_CNT_OVF_ST", 8, 1, Read, "The bit is used to indicate interrupt by ibus access flash/spiram miss counter overflow.">,
      Field<"DBUS_ACS_CNT_OVF_ST", 9, 1, Read, "The bit is used to indicate interrupt by dbus access flash/spiram counter overflow.">,
      Field<"DBUS_ACS_FLASH_MISS_CNT_OVF_ST", 10, 1, Read, "The bit is used to indicate interrupt by dbus access flash miss counter overflow.">,
    ], "This description will be updated in the near future.">,
    Register<"CORE0_ACS_CACHE_INT_ENA", 0x84, 32, [
      Field<"CORE0_IBUS_ACS_MSK_IC_INT_ENA", 0, 1, ReadWrite, "The bit is used to enable interrupt by cpu access icache while the corresponding ibus is disabled which include speculative access.">,
      Field<"CORE0_IBUS_WR_IC_INT_ENA", 1, 1, ReadWrite, "The bit is used to enable interrupt by ibus trying to write icache">,
      Field<"CORE0_IBUS_REJECT_INT_ENA", 2, 1, ReadWrite, "The bit is used to enable interrupt by authentication fail.">,
      Field<"CORE0_DBUS_ACS_MSK_IC_INT_ENA", 3, 1, ReadWrite, "The bit is used to enable interrupt by cpu access icache while the corresponding dbus is disabled which include speculative access.">,
      Field<"CORE0_DBUS_REJECT_INT_ENA", 4, 1, ReadWrite, "The bit is used to enable interrupt by authentication fail.">,
      Field<"CORE0_DBUS_WR_IC_INT_ENA", 5, 1, ReadWrite, "The bit is used to enable interrupt by dbus trying to write icache">,
    ], "This description will be updated in the near future.">,
    Register<"CORE0_ACS_CACHE_INT_CLR", 0x88, 32, [
      Field<"CORE0_IBUS_ACS_MSK_IC_INT_CLR", 0, 1, Write, "The bit is used to clear interrupt by cpu access icache while the corresponding ibus is disabled or icache is disabled which include speculative access.">,
      Field<"CORE0_IBUS_WR_IC_INT_CLR", 1, 1, Write, "The bit is used to clear interrupt by ibus trying to write icache">,
      Field<"CORE0_IBUS_REJECT_INT_CLR", 2, 1, Write, "The bit is used to clear interrupt by authentication fail.">,
      Field<"CORE0_DBUS_ACS_MSK_IC_INT_CLR", 3, 1, Write, "The bit is used to clear interrupt by cpu access icache while the corresponding dbus is disabled or icache is disabled which include speculative access.">,
      Field<"CORE0_DBUS_REJECT_INT_CLR", 4, 1, Write, "The bit is used to clear interrupt by authentication fail.">,
      Field<"CORE0_DBUS_WR_IC_INT_CLR", 5, 1, Write, "The bit is used to clear interrupt by dbus trying to write icache">,
    ], "This description will be updated in the near future.">,
    Register<"CORE0_ACS_CACHE_INT_ST", 0x8c, 32, [
      Field<"CORE0_IBUS_ACS_MSK_ICACHE_ST", 0, 1, Read, "The bit is used to indicate interrupt by cpu access icache while the core0_ibus is disabled or icache is disabled which include speculative access.">,
      Field<"CORE0_IBUS_WR_ICACHE_ST", 1, 1, Read, "The bit is used to indicate interrupt by ibus trying to write icache">,
      Field<"CORE0_IBUS_REJECT_ST", 2, 1, Read, "The bit is used to indicate interrupt by authentication fail.">,
      Field<"CORE0_DBUS_ACS_MSK_ICACHE_ST", 3, 1, Read, "The bit is used to indicate interrupt by cpu access icache while the core0_dbus is disabled or icache is disabled which include speculative access.">,
      Field<"CORE0_DBUS_REJECT_ST", 4, 1, Read, "The bit is used to indicate interrupt by authentication fail.">,
      Field<"CORE0_DBUS_WR_ICACHE_ST", 5, 1, Read, "The bit is used to indicate interrupt by dbus trying to write icache">,
    ], "This description will be updated in the near future.">,
    Register<"CORE0_DBUS_REJECT_ST", 0x90, 32, [
      Field<"CORE0_DBUS_ATTR", 0, 3, Read, "The bits are used to indicate the attribute of CPU access dbus when authentication fail. 0: invalidate, 1: execute-able, 2: read-able, 4: write-able.">,
      Field<"CORE0_DBUS_WORLD", 3, 1, Read, "The bit is used to indicate the world of CPU access dbus when authentication fail. 0: WORLD0, 1: WORLD1">,
    ], "This description will be updated in the near future.">,
    Register<"CORE0_DBUS_REJECT_VADDR", 0x94, 32, [
      Field<"CORE0_DBUS_VADDR", 0, 32, Read, "The bits are used to indicate the virtual address of CPU access dbus when authentication fail.">,
    ], "This description will be updated in the near future.">,
    Register<"CORE0_IBUS_REJECT_ST", 0x98, 32, [
      Field<"CORE0_IBUS_ATTR", 0, 3, Read, "The bits are used to indicate the attribute of CPU access ibus when authentication fail. 0: invalidate, 1: execute-able, 2: read-able">,
      Field<"CORE0_IBUS_WORLD", 3, 1, Read, "The bit is used to indicate the world of CPU access ibus when authentication fail. 0: WORLD0, 1: WORLD1">,
    ], "This description will be updated in the near future.">,
    Register<"CORE0_IBUS_REJECT_VADDR", 0x9c, 32, [
      Field<"CORE0_IBUS_VADDR", 0, 32, Read, "The bits are used to indicate the virtual address of CPU access ibus when authentication fail.">,
    ], "This description will be updated in the near future.">,
    Register<"CACHE_MMU_FAULT_CONTENT", 0xa0, 32, [
      Field<"CACHE_MMU_FAULT_CONTENT", 0, 10, Read, "The bits are used to indicate the content of mmu entry which cause mmu fault..">,
      Field<"CACHE_MMU_FAULT_CODE", 10, 4, Read, "The right-most 3 bits are used to indicate the operations which cause mmu fault occurrence. 0: default, 1: cpu miss, 2: preload miss, 3: writeback, 4: cpu miss evict recovery address, 5: load miss evict recovery address, 6: external dma tx, 7: external dma rx. The most significant bit is used to indicate this operation occurs in which one icache.">,
    ], "This description will be updated in the near future.">,
    Register<"CACHE_MMU_FAULT_VADDR", 0xa4, 32, [
      Field<"CACHE_MMU_FAULT_VADDR", 0, 32, Read, "The bits are used to indicate the virtual address which cause mmu fault..">,
    ], "This description will be updated in the near future.">,
    Register<"CACHE_WRAP_AROUND_CTRL", 0xa8, 32, [
      Field<"CACHE_FLASH_WRAP_AROUND", 0, 1, ReadWrite, "The bit is used to enable wrap around mode when read data from flash.">,
    ], "This description will be updated in the near future.">,
    Register<"CACHE_MMU_POWER_CTRL", 0xac, 32, [
      Field<"CACHE_MMU_MEM_FORCE_ON", 0, 1, ReadWrite, "The bit is used to enable clock gating to save power when access mmu memory, 0: enable, 1: disable">,
      Field<"CACHE_MMU_MEM_FORCE_PD", 1, 1, ReadWrite, "The bit is used to power mmu memory down, 0: follow_rtc_lslp_pd, 1: power down">,
      Field<"CACHE_MMU_MEM_FORCE_PU", 2, 1, ReadWrite, "The bit is used to power mmu memory down, 0: follow_rtc_lslp_pd, 1: power up">,
    ], "This description will be updated in the near future.">,
    Register<"CACHE_STATE", 0xb0, 32, [
      Field<"ICACHE_STATE", 0, 12, Read, "The bit is used to indicate whether icache main fsm is in idle state or not. 1: in idle state, 0: not in idle state">,
    ], "This description will be updated in the near future.">,
    Register<"CACHE_ENCRYPT_DECRYPT_RECORD_DISABLE", 0xb4, 32, [
      Field<"RECORD_DISABLE_DB_ENCRYPT", 0, 1, ReadWrite, "Reserved.">,
      Field<"RECORD_DISABLE_G0CB_DECRYPT", 1, 1, ReadWrite, "Reserved.">,
    ], "This description will be updated in the near future.">,
    Register<"CACHE_ENCRYPT_DECRYPT_CLK_FORCE_ON", 0xb8, 32, [
      Field<"CLK_FORCE_ON_MANUAL_CRYPT", 0, 1, ReadWrite, "The bit is used to close clock gating of manual crypt clock. 1: close gating, 0: open clock gating.">,
      Field<"CLK_FORCE_ON_AUTO_CRYPT", 1, 1, ReadWrite, "The bit is used to close clock gating of automatic crypt clock. 1: close gating, 0: open clock gating.">,
      Field<"CLK_FORCE_ON_CRYPT", 2, 1, ReadWrite, "The bit is used to close clock gating of external memory encrypt and decrypt clock. 1: close gating, 0: open clock gating.">,
    ], "This description will be updated in the near future.">,
    Register<"CACHE_PRELOAD_INT_CTRL", 0xbc, 32, [
      Field<"ICACHE_PRELOAD_INT_ST", 0, 1, Read, "The bit is used to indicate the interrupt by icache pre-load done.">,
      Field<"ICACHE_PRELOAD_INT_ENA", 1, 1, ReadWrite, "The bit is used to enable the interrupt by icache pre-load done.">,
      Field<"ICACHE_PRELOAD_INT_CLR", 2, 1, Write, "The bit is used to clear the interrupt by icache pre-load done.">,
    ], "This description will be updated in the near future.">,
    Register<"CACHE_SYNC_INT_CTRL", 0xc0, 32, [
      Field<"ICACHE_SYNC_INT_ST", 0, 1, Read, "The bit is used to indicate the interrupt by icache sync done.">,
      Field<"ICACHE_SYNC_INT_ENA", 1, 1, ReadWrite, "The bit is used to enable the interrupt by icache sync done.">,
      Field<"ICACHE_SYNC_INT_CLR", 2, 1, Write, "The bit is used to clear the interrupt by icache sync done.">,
    ], "This description will be updated in the near future.">,
    Register<"CACHE_MMU_OWNER", 0xc4, 32, [
      Field<"CACHE_MMU_OWNER", 0, 4, ReadWrite, "The bits are used to specify the owner of MMU.bit0/bit2: ibus, bit1/bit3: dbus">,
    ], "This description will be updated in the near future.">,
    Register<"CACHE_CONF_MISC", 0xc8, 32, [
      Field<"CACHE_IGNORE_PRELOAD_MMU_ENTRY_FAULT", 0, 1, ReadWrite, "The bit is used to disable checking mmu entry fault by preload operation.">,
      Field<"CACHE_IGNORE_SYNC_MMU_ENTRY_FAULT", 1, 1, ReadWrite, "The bit is used to disable checking mmu entry fault by sync operation.">,
      Field<"CACHE_TRACE_ENA", 2, 1, ReadWrite, "The bit is used to enable cache trace function.">,
    ], "This description will be updated in the near future.">,
    Register<"ICACHE_FREEZE", 0xcc, 32, [
      Field<"ENA", 0, 1, ReadWrite, "The bit is used to enable icache freeze mode">,
      Field<"MODE", 1, 1, ReadWrite, "The bit is used to configure freeze mode, 0: assert busy if CPU miss 1: assert hit if CPU miss">,
      Field<"DONE", 2, 1, Read, "The bit is used to indicate icache freeze success">,
    ], "This description will be updated in the near future.">,
    Register<"ICACHE_ATOMIC_OPERATE_ENA", 0xd0, 32, [
      Field<"ICACHE_ATOMIC_OPERATE_ENA", 0, 1, ReadWrite, "The bit is used to activate icache atomic operation protection. In this case, sync/lock operation can not interrupt miss-work. This feature does not work during invalidateAll operation.">,
    ], "This description will be updated in the near future.">,
    Register<"CACHE_REQUEST", 0xd4, 32, [
      Field<"BYPASS", 0, 1, ReadWrite, "The bit is used to disable request recording which could cause performance issue">,
    ], "This description will be updated in the near future.">,
    Register<"IBUS_PMS_TBL_LOCK", 0xd8, 32, [
      Field<"IBUS_PMS_LOCK", 0, 1, ReadWrite, "The bit is used to configure the ibus permission control section boundary0">,
    ], "This description will be updated in the near future.">,
    Register<"IBUS_PMS_TBL_BOUNDARY0", 0xdc, 32, [
      Field<"IBUS_PMS_BOUNDARY0", 0, 12, ReadWrite, "The bit is used to configure the ibus permission control section boundary0">,
    ], "This description will be updated in the near future.">,
    Register<"IBUS_PMS_TBL_BOUNDARY1", 0xe0, 32, [
      Field<"IBUS_PMS_BOUNDARY1", 0, 12, ReadWrite, "The bit is used to configure the ibus permission control section boundary1">,
    ], "This description will be updated in the near future.">,
    Register<"IBUS_PMS_TBL_BOUNDARY2", 0xe4, 32, [
      Field<"IBUS_PMS_BOUNDARY2", 0, 12, ReadWrite, "The bit is used to configure the ibus permission control section boundary2">,
    ], "This description will be updated in the near future.">,
    Register<"IBUS_PMS_TBL_ATTR", 0xe8, 32, [
      Field<"IBUS_PMS_SCT1_ATTR", 0, 4, ReadWrite, "The bit is used to configure attribute of the ibus permission control section1, bit0: fetch in world0, bit1: load in world0, bit2: fetch in world1, bit3: load in world1">,
      Field<"IBUS_PMS_SCT2_ATTR", 4, 4, ReadWrite, "The bit is used to configure attribute of the ibus permission control section2, bit0: fetch in world0, bit1: load in world0, bit2: fetch in world1, bit3: load in world1">,
    ], "This description will be updated in the near future.">,
    Register<"DBUS_PMS_TBL_LOCK", 0xec, 32, [
      Field<"DBUS_PMS_LOCK", 0, 1, ReadWrite, "The bit is used to configure the ibus permission control section boundary0">,
    ], "This description will be updated in the near future.">,
    Register<"DBUS_PMS_TBL_BOUNDARY0", 0xf0, 32, [
      Field<"DBUS_PMS_BOUNDARY0", 0, 12, ReadWrite, "The bit is used to configure the dbus permission control section boundary0">,
    ], "This description will be updated in the near future.">,
    Register<"DBUS_PMS_TBL_BOUNDARY1", 0xf4, 32, [
      Field<"DBUS_PMS_BOUNDARY1", 0, 12, ReadWrite, "The bit is used to configure the dbus permission control section boundary1">,
    ], "This description will be updated in the near future.">,
    Register<"DBUS_PMS_TBL_BOUNDARY2", 0xf8, 32, [
      Field<"DBUS_PMS_BOUNDARY2", 0, 12, ReadWrite, "The bit is used to configure the dbus permission control section boundary2">,
    ], "This description will be updated in the near future.">,
    Register<"DBUS_PMS_TBL_ATTR", 0xfc, 32, [
      Field<"DBUS_PMS_SCT1_ATTR", 0, 2, ReadWrite, "The bit is used to configure attribute of the dbus permission control section1, bit0: load in world0, bit2: load in world1">,
      Field<"DBUS_PMS_SCT2_ATTR", 2, 2, ReadWrite, "The bit is used to configure attribute of the dbus permission control section2, bit0: load in world0, bit2: load in world1">,
    ], "This description will be updated in the near future.">,
    Register<"CLOCK_GATE", 0x100, 32, [
      Field<"CLK_EN", 0, 1, ReadWrite, "clock gate enable.">,
    ], "This description will be updated in the near future.">,
    Register<"REG_DATE", 0x3fc, 32, [
      Field<"DATE", 0, 28, ReadWrite, "version information">,
    ], "This description will be updated in the near future.">,
  ];
}

class EXTMEMInstance<string Name, int Base> : PeripheralInstance<Name, Base, EXTMEMPeripheral>;
def EXTMEM : EXTMEMInstance<"EXTMEM", 0x600c4000>;

#endif // _PERIPHERALS_EXTMEM_TD
