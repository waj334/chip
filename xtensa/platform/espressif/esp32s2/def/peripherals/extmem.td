#ifndef _PERIPHERALS_EXTMEM_TD
#define _PERIPHERALS_EXTMEM_TD

include "base.td"

def EXTMEMPeripheral : PeripheralType<"EXTMEM", "External Memory"> {
  let accessWidth = 32;
  let registers = [
    Register<"PRO_DCACHE_CTRL", 0x0, 32, [
      Field<"PRO_DCACHE_ENABLE", 0, 1, ReadWrite, "The bit is used to activate the data cache. 0: disable, 1: enable">,
      Field<"PRO_DCACHE_SETSIZE_MODE", 2, 1, ReadWrite, "The bit is used to configure cache memory size.0: 8KB, 1: 16KB">,
      Field<"PRO_DCACHE_BLOCKSIZE_MODE", 3, 1, ReadWrite, "The bit is used to configure cache block size.0: 16 bytes, 1: 32 bytes">,
      Field<"PRO_DCACHE_INVALIDATE_ENA", 8, 1, ReadWrite, "The bit is used to enable invalidate operation. It will be cleared by hardware after invalidate operation done.">,
      Field<"PRO_DCACHE_INVALIDATE_DONE", 9, 1, Read, "The bit is used to indicate invalidate operation is finished.">,
      Field<"PRO_DCACHE_FLUSH_ENA", 10, 1, ReadWrite, "The bit is used to enable flush operation. It will be cleared by hardware after flush operation done.">,
      Field<"PRO_DCACHE_FLUSH_DONE", 11, 1, Read, "The bit is used to indicate flush operation is finished.">,
      Field<"PRO_DCACHE_CLEAN_ENA", 12, 1, ReadWrite, "The bit is used to enable clean operation. It will be cleared by hardware after clean operation done.">,
      Field<"PRO_DCACHE_CLEAN_DONE", 13, 1, Read, "The bit is used to indicate clean operation is finished.">,
      Field<"PRO_DCACHE_LOCK0_EN", 14, 1, ReadWrite, "The bit is used to enable pre-lock operation which is combined with PRO_DCACHE_LOCK0_ADDR_REG and PRO_DCACHE_LOCK0_SIZE_REG.">,
      Field<"PRO_DCACHE_LOCK1_EN", 15, 1, ReadWrite, "The bit is used to enable pre-lock operation which is combined with PRO_DCACHE_LOCK1_ADDR_REG and PRO_DCACHE_LOCK1_SIZE_REG.">,
      Field<"PRO_DCACHE_AUTOLOAD_ENA", 18, 1, ReadWrite, "The bit is used to enable and disable conditional-preload operation. It is combined with pre_dcache_autoload_done. 1: enable, 0: disable.">,
      Field<"PRO_DCACHE_AUTOLOAD_DONE", 19, 1, Read, "The bit is used to indicate conditional-preload operation is finished.">,
      Field<"PRO_DCACHE_PRELOAD_ENA", 20, 1, ReadWrite, "The bit is used to enable preload operation. It will be cleared by hardware after preload operation done.">,
      Field<"PRO_DCACHE_PRELOAD_DONE", 21, 1, Read, "The bit is used to indicate preload operation is finished.">,
      Field<"PRO_DCACHE_UNLOCK_ENA", 22, 1, ReadWrite, "The bit is used to enable unlock operation. It will be cleared by hardware after unlock operation done.">,
      Field<"PRO_DCACHE_UNLOCK_DONE", 23, 1, Read, "The bit is used to indicate unlock operation is finished.">,
      Field<"PRO_DCACHE_LOCK_ENA", 24, 1, ReadWrite, "The bit is used to enable lock operation. It will be cleared by hardware after lock operation done.">,
      Field<"PRO_DCACHE_LOCK_DONE", 25, 1, Read, "The bit is used to indicate lock operation is finished.">,
    ], "register description">,
    Register<"PRO_DCACHE_CTRL1", 0x4, 32, [
      Field<"PRO_DCACHE_MASK_BUS0", 0, 1, ReadWrite, "The bit is used to disable dbus0, 0: enable, 1: disable">,
      Field<"PRO_DCACHE_MASK_BUS1", 1, 1, ReadWrite, "The bit is used to disable dbus1, 0: enable, 1: disable">,
      Field<"PRO_DCACHE_MASK_BUS2", 2, 1, ReadWrite, "The bit is used to disable dbus2, 0: enable, 1: disable">,
    ], "register description">,
    Register<"PRO_DCACHE_TAG_POWER_CTRL", 0x8, 32, [
      Field<"PRO_DCACHE_TAG_MEM_FORCE_ON", 0, 1, ReadWrite, "The bit is used to close clock gating of dcache tag memory. 1: close gating, 0: open clock gating.">,
      Field<"PRO_DCACHE_TAG_MEM_FORCE_PD", 1, 1, ReadWrite, "The bit is used to power dcache tag memory down, 0: follow rtc_lslp_pd, 1: power down">,
      Field<"PRO_DCACHE_TAG_MEM_FORCE_PU", 2, 1, ReadWrite, "The bit is used to power dcache tag memory down, 0: follow rtc_lslp_pd, 1: power up">,
    ], "register description">,
    Register<"PRO_DCACHE_LOCK0_ADDR", 0xc, 32, [
      Field<"PRO_DCACHE_LOCK0_ADDR", 0, 32, ReadWrite, "The bits are used to configure the first start virtual address of data locking, which is combined with PRO_DCACHE_LOCK0_SIZE_REG">,
    ], "register description">,
    Register<"PRO_DCACHE_LOCK0_SIZE", 0x10, 32, [
      Field<"PRO_DCACHE_LOCK0_SIZE", 0, 16, ReadWrite, "The bits are used to configure the first length of data locking, which is combined with PRO_DCACHE_LOCK0_ADDR_REG">,
    ], "register description">,
    Register<"PRO_DCACHE_LOCK1_ADDR", 0x14, 32, [
      Field<"PRO_DCACHE_LOCK1_ADDR", 0, 32, ReadWrite, "The bits are used to configure the second start virtual address of data locking, which is combined with PRO_DCACHE_LOCK1_SIZE_REG">,
    ], "register description">,
    Register<"PRO_DCACHE_LOCK1_SIZE", 0x18, 32, [
      Field<"PRO_DCACHE_LOCK1_SIZE", 0, 16, ReadWrite, "The bits are used to configure the second length of data locking, which is combined with PRO_DCACHE_LOCK1_ADDR_REG">,
    ], "register description">,
    Register<"PRO_DCACHE_MEM_SYNC0", 0x1c, 32, [
      Field<"PRO_DCACHE_MEMSYNC_ADDR", 0, 32, ReadWrite, "The bits are used to configure the start virtual address for invalidate, flush, clean, lock and unlock operations. The manual operations will be issued if the address is validate. The auto operations will be issued if the address is invalidate. It should be combined with PRO_DCACHE_MEM_SYNC1.">,
    ], "register description">,
    Register<"PRO_DCACHE_MEM_SYNC1", 0x20, 32, [
      Field<"PRO_DCACHE_MEMSYNC_SIZE", 0, 19, ReadWrite, "The bits are used to configure the length for invalidate, flush, clean, lock and unlock operations. The manual operations will be issued if it is validate. The auto operations will be issued if it is invalidate. It should be combined with PRO_DCACHE_MEM_SYNC0.">,
    ], "register description">,
    Register<"PRO_DCACHE_PRELOAD_ADDR", 0x24, 32, [
      Field<"PRO_DCACHE_PRELOAD_ADDR", 0, 32, ReadWrite, "The bits are used to configure the start virtual address for manual pre-load operation. It should be combined with PRO_DCACHE_PRELOAD_SIZE_REG.">,
    ], "register description">,
    Register<"PRO_DCACHE_PRELOAD_SIZE", 0x28, 32, [
      Field<"PRO_DCACHE_PRELOAD_SIZE", 0, 10, ReadWrite, "The bits are used to configure the length for manual pre-load operation. It should be combined with PRO_DCACHE_PRELOAD_ADDR_REG..">,
      Field<"PRO_DCACHE_PRELOAD_ORDER", 10, 1, ReadWrite, "The bits are used to configure the direction of manual pre-load operation. 1: descending, 0: ascending.">,
    ], "register description">,
    Register<"PRO_DCACHE_AUTOLOAD_CFG", 0x2c, 32, [
      Field<"PRO_DCACHE_AUTOLOAD_MODE", 0, 1, ReadWrite, "Reserved.">,
      Field<"PRO_DCACHE_AUTOLOAD_STEP", 1, 2, ReadWrite, "Reserved.">,
      Field<"PRO_DCACHE_AUTOLOAD_ORDER", 3, 1, ReadWrite, "The bits are used to configure the direction of conditional pre-load operation. 1: descending, 0: ascending.">,
      Field<"PRO_DCACHE_AUTOLOAD_RQST", 4, 2, ReadWrite, "The bits are used to configure trigger conditions for conditional pre-load. 0/3: cache miss, 1: cache hit, 2: both cache miss and hit.">,
      Field<"PRO_DCACHE_AUTOLOAD_SIZE", 6, 2, ReadWrite, "The bits are used to configure the numbers of the cache block for the issuing conditional pre-load operation.">,
      Field<"PRO_DCACHE_AUTOLOAD_SCT0_ENA", 8, 1, ReadWrite, "The bits are used to enable the second section for conditional pre-load operation.">,
      Field<"PRO_DCACHE_AUTOLOAD_SCT1_ENA", 9, 1, ReadWrite, "The bits are used to enable the first section for conditional pre-load operation.">,
    ], "register description">,
    Register<"PRO_DCACHE_AUTOLOAD_SECTION0_ADDR", 0x30, 32, [
      Field<"PRO_DCACHE_AUTOLOAD_SCT0_ADDR", 0, 32, ReadWrite, "The bits are used to configure the start virtual address of the first section for conditional pre-load operation. It should be combined with pro_dcache_autoload_sct0_ena.">,
    ], "register description">,
    Register<"PRO_DCACHE_AUTOLOAD_SECTION0_SIZE", 0x34, 32, [
      Field<"PRO_DCACHE_AUTOLOAD_SCT0_SIZE", 0, 24, ReadWrite, "The bits are used to configure the length of the first section for conditional pre-load operation. It should be combined with pro_dcache_autoload_sct0_ena.">,
    ], "register description">,
    Register<"PRO_DCACHE_AUTOLOAD_SECTION1_ADDR", 0x38, 32, [
      Field<"PRO_DCACHE_AUTOLOAD_SCT1_ADDR", 0, 32, ReadWrite, "The bits are used to configure the start virtual address of the second section for conditional pre-load operation. It should be combined with pro_dcache_autoload_sct1_ena.">,
    ], "register description">,
    Register<"PRO_DCACHE_AUTOLOAD_SECTION1_SIZE", 0x3c, 32, [
      Field<"PRO_DCACHE_AUTOLOAD_SCT1_SIZE", 0, 24, ReadWrite, "The bits are used to configure the length of the second section for conditional pre-load operation. It should be combined with pro_dcache_autoload_sct1_ena.">,
    ], "register description">,
    Register<"PRO_ICACHE_CTRL", 0x40, 32, [
      Field<"PRO_ICACHE_ENABLE", 0, 1, ReadWrite, "The bit is used to activate the data cache. 0: disable, 1: enable">,
      Field<"PRO_ICACHE_SETSIZE_MODE", 2, 1, ReadWrite, "The bit is used to configure cache memory size.0: 8KB, 1: 16KB">,
      Field<"PRO_ICACHE_BLOCKSIZE_MODE", 3, 1, ReadWrite, "The bit is used to configure cache block size.0: 16 bytes, 1: 32 bytes">,
      Field<"PRO_ICACHE_INVALIDATE_ENA", 8, 1, ReadWrite, "The bit is used to enable invalidate operation. It will be cleared by hardware after invalidate operation done.">,
      Field<"PRO_ICACHE_INVALIDATE_DONE", 9, 1, Read, "The bit is used to indicate invalidate operation is finished.">,
      Field<"PRO_ICACHE_LOCK0_EN", 14, 1, ReadWrite, "The bit is used to enable pre-lock operation which is combined with PRO_ICACHE_LOCK0_ADDR_REG and PRO_ICACHE_LOCK0_SIZE_REG.">,
      Field<"PRO_ICACHE_LOCK1_EN", 15, 1, ReadWrite, "The bit is used to enable pre-lock operation which is combined with PRO_ICACHE_LOCK1_ADDR_REG and PRO_ICACHE_LOCK1_SIZE_REG.">,
      Field<"PRO_ICACHE_AUTOLOAD_ENA", 18, 1, ReadWrite, "The bit is used to enable and disable conditional-preload operation. It is combined with pre_dcache_autoload_done. 1: enable, 0: disable.">,
      Field<"PRO_ICACHE_AUTOLOAD_DONE", 19, 1, Read, "The bit is used to indicate conditional-preload operation is finished.">,
      Field<"PRO_ICACHE_PRELOAD_ENA", 20, 1, ReadWrite, "The bit is used to enable preload operation. It will be cleared by hardware after preload operation done.">,
      Field<"PRO_ICACHE_PRELOAD_DONE", 21, 1, Read, "The bit is used to indicate preload operation is finished.">,
      Field<"PRO_ICACHE_UNLOCK_ENA", 22, 1, ReadWrite, "The bit is used to enable unlock operation. It will be cleared by hardware after unlock operation done.">,
      Field<"PRO_ICACHE_UNLOCK_DONE", 23, 1, Read, "The bit is used to indicate unlock operation is finished.">,
      Field<"PRO_ICACHE_LOCK_ENA", 24, 1, ReadWrite, "The bit is used to enable lock operation. It will be cleared by hardware after lock operation done.">,
      Field<"PRO_ICACHE_LOCK_DONE", 25, 1, Read, "The bit is used to indicate lock operation is finished.">,
    ], "register description">,
    Register<"PRO_ICACHE_CTRL1", 0x44, 32, [
      Field<"PRO_ICACHE_MASK_BUS0", 0, 1, ReadWrite, "The bit is used to disable ibus0, 0: enable, 1: disable">,
      Field<"PRO_ICACHE_MASK_BUS1", 1, 1, ReadWrite, "The bit is used to disable ibus1, 0: enable, 1: disable">,
      Field<"PRO_ICACHE_MASK_BUS2", 2, 1, ReadWrite, "The bit is used to disable ibus2, 0: enable, 1: disable">,
    ], "register description">,
    Register<"PRO_ICACHE_TAG_POWER_CTRL", 0x48, 32, [
      Field<"PRO_ICACHE_TAG_MEM_FORCE_ON", 0, 1, ReadWrite, "The bit is used to close clock gating of icache tag memory. 1: close gating, 0: open clock gating.">,
      Field<"PRO_ICACHE_TAG_MEM_FORCE_PD", 1, 1, ReadWrite, "The bit is used to power icache tag memory down, 0: follow rtc_lslp, 1: power down">,
      Field<"PRO_ICACHE_TAG_MEM_FORCE_PU", 2, 1, ReadWrite, "The bit is used to power icache tag memory down, 0: follow rtc_lslp, 1: power up">,
    ], "register description">,
    Register<"PRO_ICACHE_LOCK0_ADDR", 0x4c, 32, [
      Field<"PRO_ICACHE_LOCK0_ADDR", 0, 32, ReadWrite, "The bits are used to configure the first start virtual address of data locking, which is combined with PRO_ICACHE_LOCK0_SIZE_REG">,
    ], "register description">,
    Register<"PRO_ICACHE_LOCK0_SIZE", 0x50, 32, [
      Field<"PRO_ICACHE_LOCK0_SIZE", 0, 16, ReadWrite, "The bits are used to configure the first length of data locking, which is combined with PRO_ICACHE_LOCK0_ADDR_REG">,
    ], "register description">,
    Register<"PRO_ICACHE_LOCK1_ADDR", 0x54, 32, [
      Field<"PRO_ICACHE_LOCK1_ADDR", 0, 32, ReadWrite, "The bits are used to configure the second start virtual address of data locking, which is combined with PRO_ICACHE_LOCK1_SIZE_REG">,
    ], "register description">,
    Register<"PRO_ICACHE_LOCK1_SIZE", 0x58, 32, [
      Field<"PRO_ICACHE_LOCK1_SIZE", 0, 16, ReadWrite, "The bits are used to configure the second length of data locking, which is combined with PRO_ICACHE_LOCK1_ADDR_REG">,
    ], "register description">,
    Register<"PRO_ICACHE_MEM_SYNC0", 0x5c, 32, [
      Field<"PRO_ICACHE_MEMSYNC_ADDR", 0, 32, ReadWrite, "The bits are used to configure the start virtual address for invalidate, flush, clean, lock and unlock operations. The manual operations will be issued if the address is validate. The auto operations will be issued if the address is invalidate. It should be combined with PRO_ICACHE_MEM_SYNC1.">,
    ], "register description">,
    Register<"PRO_ICACHE_MEM_SYNC1", 0x60, 32, [
      Field<"PRO_ICACHE_MEMSYNC_SIZE", 0, 19, ReadWrite, "The bits are used to configure the length for invalidate, flush, clean, lock and unlock operations. The manual operations will be issued if it is validate. The auto operations will be issued if it is invalidate. It should be combined with PRO_ICACHE_MEM_SYNC0.">,
    ], "register description">,
    Register<"PRO_ICACHE_PRELOAD_ADDR", 0x64, 32, [
      Field<"PRO_ICACHE_PRELOAD_ADDR", 0, 32, ReadWrite, "The bits are used to configure the start virtual address for manual pre-load operation. It should be combined with PRO_ICACHE_PRELOAD_SIZE_REG.">,
    ], "register description">,
    Register<"PRO_ICACHE_PRELOAD_SIZE", 0x68, 32, [
      Field<"PRO_ICACHE_PRELOAD_SIZE", 0, 10, ReadWrite, "The bits are used to configure the length for manual pre-load operation. It should be combined with PRO_ICACHE_PRELOAD_ADDR_REG..">,
      Field<"PRO_ICACHE_PRELOAD_ORDER", 10, 1, ReadWrite, "The bits are used to configure the direction of manual pre-load operation. 1: descending, 0: ascending.">,
    ], "register description">,
    Register<"PRO_ICACHE_AUTOLOAD_CFG", 0x6c, 32, [
      Field<"PRO_ICACHE_AUTOLOAD_MODE", 0, 1, ReadWrite, "Reserved.">,
      Field<"PRO_ICACHE_AUTOLOAD_STEP", 1, 2, ReadWrite, "Reserved.">,
      Field<"PRO_ICACHE_AUTOLOAD_ORDER", 3, 1, ReadWrite, "The bits are used to configure the direction of conditional pre-load operation. 1: descending, 0: ascending.">,
      Field<"PRO_ICACHE_AUTOLOAD_RQST", 4, 2, ReadWrite, "The bits are used to configure trigger conditions for conditional pre-load. 0/3: cache miss, 1: cache hit, 2: both cache miss and hit.">,
      Field<"PRO_ICACHE_AUTOLOAD_SIZE", 6, 2, ReadWrite, "The bits are used to configure the numbers of the cache block for the issuing conditional pre-load operation.">,
      Field<"PRO_ICACHE_AUTOLOAD_SCT0_ENA", 8, 1, ReadWrite, "The bits are used to enable the second section for conditional pre-load operation.">,
      Field<"PRO_ICACHE_AUTOLOAD_SCT1_ENA", 9, 1, ReadWrite, "The bits are used to enable the first section for conditional pre-load operation.">,
    ], "register description">,
    Register<"PRO_ICACHE_AUTOLOAD_SECTION0_ADDR", 0x70, 32, [
      Field<"PRO_ICACHE_AUTOLOAD_SCT0_ADDR", 0, 32, ReadWrite, "The bits are used to configure the start virtual address of the first section for conditional pre-load operation. It should be combined with pro_icache_autoload_sct0_ena.">,
    ], "register description">,
    Register<"PRO_ICACHE_AUTOLOAD_SECTION0_SIZE", 0x74, 32, [
      Field<"PRO_ICACHE_AUTOLOAD_SCT0_SIZE", 0, 24, ReadWrite, "The bits are used to configure the length of the first section for conditional pre-load operation. It should be combined with pro_icache_autoload_sct0_ena.">,
    ], "register description">,
    Register<"PRO_ICACHE_AUTOLOAD_SECTION1_ADDR", 0x78, 32, [
      Field<"PRO_ICACHE_AUTOLOAD_SCT1_ADDR", 0, 32, ReadWrite, "The bits are used to configure the start virtual address of the second section for conditional pre-load operation. It should be combined with pro_icache_autoload_sct1_ena.">,
    ], "register description">,
    Register<"PRO_ICACHE_AUTOLOAD_SECTION1_SIZE", 0x7c, 32, [
      Field<"PRO_ICACHE_AUTOLOAD_SCT1_SIZE", 0, 24, ReadWrite, "The bits are used to configure the length of the second section for conditional pre-load operation. It should be combined with pro_icache_autoload_sct1_ena.">,
    ], "register description">,
    Register<"IC_PRELOAD_CNT", 0x80, 32, [
      Field<"IC_PRELOAD_CNT", 0, 16, Read, "The bits are used to count the number of issued pre-load which include manual pre-load and conditional pre-load.">,
    ], "register description">,
    Register<"IC_PRELOAD_MISS_CNT", 0x84, 32, [
      Field<"IC_PRELOAD_MISS_CNT", 0, 16, Read, "The bits are used to count the number of missed pre-load which include manual pre-load and conditional pre-load.">,
    ], "register description">,
    Register<"IBUS2_ABANDON_CNT", 0x88, 32, [
      Field<"IBUS2_ABANDON_CNT", 0, 16, Read, "The bits are used to count the number of the abandoned ibus2 access.">,
    ], "register description">,
    Register<"IBUS1_ABANDON_CNT", 0x8c, 32, [
      Field<"IBUS1_ABANDON_CNT", 0, 16, Read, "The bits are used to count the number of the abandoned ibus1 access.">,
    ], "register description">,
    Register<"IBUS0_ABANDON_CNT", 0x90, 32, [
      Field<"IBUS0_ABANDON_CNT", 0, 16, Read, "The bits are used to count the number of the abandoned ibus0 access.">,
    ], "register description">,
    Register<"IBUS2_ACS_MISS_CNT", 0x94, 32, [
      Field<"IBUS2_ACS_MISS_CNT", 0, 32, Read, "The bits are used to count the number of the cache miss caused by ibus2 access.">,
    ], "register description">,
    Register<"IBUS1_ACS_MISS_CNT", 0x98, 32, [
      Field<"IBUS1_ACS_MISS_CNT", 0, 32, Read, "The bits are used to count the number of the cache miss caused by ibus1 access.">,
    ], "register description">,
    Register<"IBUS0_ACS_MISS_CNT", 0x9c, 32, [
      Field<"IBUS0_ACS_MISS_CNT", 0, 32, Read, "The bits are used to count the number of the cache miss caused by ibus0 access.">,
    ], "register description">,
    Register<"IBUS2_ACS_CNT", 0xa0, 32, [
      Field<"IBUS2_ACS_CNT", 0, 32, Read, "The bits are used to count the number of ibus2 access icache.">,
    ], "register description">,
    Register<"IBUS1_ACS_CNT", 0xa4, 32, [
      Field<"IBUS1_ACS_CNT", 0, 32, Read, "The bits are used to count the number of ibus1 access icache.">,
    ], "register description">,
    Register<"IBUS0_ACS_CNT", 0xa8, 32, [
      Field<"IBUS0_ACS_CNT", 0, 32, Read, "The bits are used to count the number of ibus0 access icache.">,
    ], "register description">,
    Register<"DC_PRELOAD_CNT", 0xac, 32, [
      Field<"DC_PRELOAD_CNT", 0, 16, Read, "The bits are used to count the number of issued pre-load which include manual pre-load and conditional pre-load.">,
    ], "register description">,
    Register<"DC_PRELOAD_EVICT_CNT", 0xb0, 32, [
      Field<"DC_PRELOAD_EVICT_CNT", 0, 16, Read, "The bits are used to count the number of cache evictions by pre-load which include manual pre-load and conditional pre-load.">,
    ], "register description">,
    Register<"DC_PRELOAD_MISS_CNT", 0xb4, 32, [
      Field<"DC_PRELOAD_MISS_CNT", 0, 16, Read, "The bits are used to count the number of missed pre-load which include manual pre-load and conditional pre-load.">,
    ], "register description">,
    Register<"DBUS2_ABANDON_CNT", 0xb8, 32, [
      Field<"DBUS2_ABANDON_CNT", 0, 16, Read, "The bits are used to count the number of the abandoned dbus2 access.">,
    ], "register description">,
    Register<"DBUS1_ABANDON_CNT", 0xbc, 32, [
      Field<"DBUS1_ABANDON_CNT", 0, 16, Read, "The bits are used to count the number of the abandoned dbus1 access.">,
    ], "register description">,
    Register<"DBUS0_ABANDON_CNT", 0xc0, 32, [
      Field<"DBUS0_ABANDON_CNT", 0, 16, Read, "The bits are used to count the number of the abandoned dbus0 access.">,
    ], "register description">,
    Register<"DBUS2_ACS_WB_CNT", 0xc4, 32, [
      Field<"DBUS2_ACS_WB_CNT", 0, 20, Read, "The bits are used to count the number of cache evictions by dbus2 access cache.">,
    ], "register description">,
    Register<"DBUS1_ACS_WB_CNT", 0xc8, 32, [
      Field<"DBUS1_ACS_WB_CNT", 0, 20, Read, "The bits are used to count the number of cache evictions by dbus1 access cache.">,
    ], "register description">,
    Register<"DBUS0_ACS_WB_CNT", 0xcc, 32, [
      Field<"DBUS0_ACS_WB_CNT", 0, 20, Read, "The bits are used to count the number of cache evictions by dbus0 access cache.">,
    ], "register description">,
    Register<"DBUS2_ACS_MISS_CNT", 0xd0, 32, [
      Field<"DBUS2_ACS_MISS_CNT", 0, 32, Read, "The bits are used to count the number of the cache miss caused by dbus2 access.">,
    ], "register description">,
    Register<"DBUS1_ACS_MISS_CNT", 0xd4, 32, [
      Field<"DBUS1_ACS_MISS_CNT", 0, 32, Read, "The bits are used to count the number of the cache miss caused by dbus1 access.">,
    ], "register description">,
    Register<"DBUS0_ACS_MISS_CNT", 0xd8, 32, [
      Field<"DBUS0_ACS_MISS_CNT", 0, 32, Read, "The bits are used to count the number of the cache miss caused by dbus0 access.">,
    ], "register description">,
    Register<"DBUS2_ACS_CNT", 0xdc, 32, [
      Field<"DBUS2_ACS_CNT", 0, 32, Read, "The bits are used to count the number of dbus2 access dcache.">,
    ], "register description">,
    Register<"DBUS1_ACS_CNT", 0xe0, 32, [
      Field<"DBUS1_ACS_CNT", 0, 32, Read, "The bits are used to count the number of dbus1 access dcache.">,
    ], "register description">,
    Register<"DBUS0_ACS_CNT", 0xe4, 32, [
      Field<"DBUS0_ACS_CNT", 0, 32, Read, "The bits are used to count the number of dbus0 access dcache.">,
    ], "register description">,
    Register<"CACHE_DBG_INT_ENA", 0xe8, 32, [
      Field<"CACHE_DBG_EN", 0, 1, ReadWrite, "The bit is used to activate the cache track function. 1: enable, 0: disable.">,
      Field<"IBUS_ACS_MSK_IC_INT_ENA", 2, 1, ReadWrite, "The bit is used to enable interrupt by cpu access icache while the corresponding ibus is disabled which include speculative access.">,
      Field<"IBUS_CNT_OVF_INT_ENA", 3, 1, ReadWrite, "The bit is used to enable interrupt by ibus counter overflow.">,
      Field<"IC_SYNC_SIZE_FAULT_INT_ENA", 4, 1, ReadWrite, "The bit is used to enable interrupt by manual sync configurations fault.">,
      Field<"IC_PRELOAD_SIZE_FAULT_INT_ENA", 5, 1, ReadWrite, "The bit is used to enable interrupt by manual pre-load configurations fault.">,
      Field<"ICACHE_REJECT_INT_ENA", 6, 1, ReadWrite, "The bit is used to enable interrupt by authentication fail.">,
      Field<"ICACHE_SET_PRELOAD_ILG_INT_ENA", 7, 1, ReadWrite, "The bit is used to enable interrupt by illegal writing preload registers of icache while icache is busy to issue lock,sync and pre-load operations.">,
      Field<"ICACHE_SET_SYNC_ILG_INT_ENA", 8, 1, ReadWrite, "The bit is used to enable interrupt by illegal writing sync registers of icache while icache is busy to issue lock,sync and pre-load operations.">,
      Field<"ICACHE_SET_LOCK_ILG_INT_ENA", 9, 1, ReadWrite, "The bit is used to enable interrupt by illegal writing lock registers of icache while icache is busy to issue lock,sync or pre-load operations.">,
      Field<"DBUS_ACS_MSK_DC_INT_ENA", 10, 1, ReadWrite, "The bit is used to enable interrupt by cpu access dcache while the corresponding dbus is disabled which include speculative access.">,
      Field<"DBUS_CNT_OVF_INT_ENA", 11, 1, ReadWrite, "The bit is used to enable interrupt by dbus counter overflow.">,
      Field<"DC_SYNC_SIZE_FAULT_INT_ENA", 12, 1, ReadWrite, "The bit is used to enable interrupt by manual sync configurations fault.">,
      Field<"DC_PRELOAD_SIZE_FAULT_INT_ENA", 13, 1, ReadWrite, "The bit is used to enable interrupt by manual pre-load configurations fault.">,
      Field<"DCACHE_WRITE_FLASH_INT_ENA", 14, 1, ReadWrite, "The bit is used to enable interrupt by dcache trying to write flash.">,
      Field<"DCACHE_REJECT_INT_ENA", 15, 1, ReadWrite, "The bit is used to enable interrupt by authentication fail.">,
      Field<"DCACHE_SET_PRELOAD_ILG_INT_ENA", 16, 1, ReadWrite, "The bit is used to enable interrupt by illegal writing preload registers of dcache while dcache is busy to issue lock,sync and pre-load operations.">,
      Field<"DCACHE_SET_SYNC_ILG_INT_ENA", 17, 1, ReadWrite, "The bit is used to enable interrupt by illegal writing sync registers of dcache while dcache is busy to issue lock,sync and pre-load operations.">,
      Field<"DCACHE_SET_LOCK_ILG_INT_ENA", 18, 1, ReadWrite, "The bit is used to enable interrupt by illegal writing lock registers of dcache while dcache is busy to issue lock,sync or pre-load operations.">,
      Field<"MMU_ENTRY_FAULT_INT_ENA", 19, 1, ReadWrite, "The bit is used to enable interrupt by mmu entry fault.">,
    ], "register description">,
    Register<"CACHE_DBG_INT_CLR", 0xec, 32, [
      Field<"IBUS_ACS_MSK_IC_INT_CLR", 0, 1, Write, "The bit is used to clear interrupt by cpu access icache while the corresponding ibus is disabled or icache is disabled which include speculative access.">,
      Field<"IBUS_CNT_OVF_INT_CLR", 1, 1, Write, "The bit is used to clear interrupt by ibus counter overflow.">,
      Field<"IC_SYNC_SIZE_FAULT_INT_CLR", 2, 1, Write, "The bit is used to clear interrupt by manual sync configurations fault.">,
      Field<"IC_PRELOAD_SIZE_FAULT_INT_CLR", 3, 1, Write, "The bit is used to clear interrupt by manual pre-load configurations fault.">,
      Field<"ICACHE_REJECT_INT_CLR", 4, 1, Write, "The bit is used to clear interrupt by authentication fail.">,
      Field<"ICACHE_SET_ILG_INT_CLR", 5, 1, Write, "The bit is used to clear interrupt by illegal writing lock registers of icache while icache is busy to issue lock,sync or pre-load operations.">,
      Field<"DBUS_ACS_MSK_DC_INT_CLR", 6, 1, Write, "The bit is used to clear interrupt by cpu access dcache while the corresponding dbus is disabled or dcache is disabled which include speculative access.">,
      Field<"DBUS_CNT_OVF_INT_CLR", 7, 1, Write, "The bit is used to clear interrupt by dbus counter overflow.">,
      Field<"DC_SYNC_SIZE_FAULT_INT_CLR", 8, 1, Write, "The bit is used to clear interrupt by manual sync configurations fault.">,
      Field<"DC_PRELOAD_SIZE_FAULT_INT_CLR", 9, 1, Write, "The bit is used to clear interrupt by manual pre-load configurations fault.">,
      Field<"DCACHE_WRITE_FLASH_INT_CLR", 10, 1, Write, "The bit is used to clear interrupt by dcache trying to write flash.">,
      Field<"DCACHE_REJECT_INT_CLR", 11, 1, Write, "The bit is used to clear interrupt by authentication fail.">,
      Field<"DCACHE_SET_ILG_INT_CLR", 12, 1, Write, "The bit is used to clear interrupt by illegal writing lock registers of dcache while dcache is busy to issue lock,sync or pre-load operations.">,
      Field<"MMU_ENTRY_FAULT_INT_CLR", 13, 1, Write, "The bit is used to clear interrupt by mmu entry fault.">,
    ], "register description">,
    Register<"CACHE_DBG_STATUS0", 0xf0, 32, [
      Field<"IBUS0_ACS_MSK_ICACHE_ST", 0, 1, Read, "The bit is used to indicate interrupt by cpu access icache while the ibus0 is disabled or icache is disabled which include speculative access.">,
      Field<"IBUS1_ACS_MSK_ICACHE_ST", 1, 1, Read, "The bit is used to indicate interrupt by cpu access icache while the ibus1 is disabled or icache is disabled which include speculative access.">,
      Field<"IBUS2_ACS_MSK_ICACHE_ST", 2, 1, Read, "The bit is used to indicate interrupt by cpu access icache while the ibus2 is disabled or icache is disabled which include speculative access.">,
      Field<"IBUS0_ACS_CNT_OVF_ST", 4, 1, Read, "The bit is used to indicate interrupt by ibus0 counter overflow.">,
      Field<"IBUS1_ACS_CNT_OVF_ST", 5, 1, Read, "The bit is used to indicate interrupt by ibus1 counter overflow.">,
      Field<"IBUS2_ACS_CNT_OVF_ST", 6, 1, Read, "The bit is used to indicate interrupt by ibus2 counter overflow.">,
      Field<"IBUS0_ACS_MISS_CNT_OVF_ST", 8, 1, Read, "The bit is used to indicate interrupt by ibus0 miss counter overflow.">,
      Field<"IBUS1_ACS_MISS_CNT_OVF_ST", 9, 1, Read, "The bit is used to indicate interrupt by ibus1 miss counter overflow.">,
      Field<"IBUS2_ACS_MISS_CNT_OVF_ST", 10, 1, Read, "The bit is used to indicate interrupt by ibus2 miss counter overflow.">,
      Field<"IBUS0_ABANDON_CNT_OVF_ST", 12, 1, Read, "The bit is used to indicate interrupt by ibus0 abandon counter overflow.">,
      Field<"IBUS1_ABANDON_CNT_OVF_ST", 13, 1, Read, "The bit is used to indicate interrupt by ibus1 abandon counter overflow.">,
      Field<"IBUS2_ABANDON_CNT_OVF_ST", 14, 1, Read, "The bit is used to indicate interrupt by ibus2 abandon counter overflow.">,
      Field<"IC_PRELOAD_MISS_CNT_OVF_ST", 16, 1, Read, "The bit is used to indicate interrupt by pre-load miss counter overflow.">,
      Field<"IC_PRELOAD_CNT_OVF_ST", 18, 1, Read, "The bit is used to indicate interrupt by pre-load counter overflow.">,
      Field<"IC_SYNC_SIZE_FAULT_ST", 19, 1, Read, "The bit is used to indicate interrupt by manual sync configurations fault.">,
      Field<"IC_PRELOAD_SIZE_FAULT_ST", 20, 1, Read, "The bit is used to indicate interrupt by manual pre-load configurations fault.">,
      Field<"ICACHE_REJECT_ST", 21, 1, Read, "The bit is used to indicate interrupt by authentication fail.">,
      Field<"ICACHE_SET_PRELOAD_ILG_ST", 22, 1, Read, "The bit is used to indicate interrupt by illegal writing preload registers of icache while icache is busy to issue lock,sync and pre-load operations.">,
      Field<"ICACHE_SET_SYNC_ILG_ST", 23, 1, Read, "The bit is used to indicate interrupt by illegal writing sync registers of icache while icache is busy to issue lock,sync and pre-load operations.">,
      Field<"ICACHE_SET_LOCK_ILG_ST", 24, 1, Read, "The bit is used to indicate interrupt by illegal writing lock registers of icache while icache is busy to issue lock,sync or pre-load operations.">,
    ], "register description">,
    Register<"CACHE_DBG_STATUS1", 0xf4, 32, [
      Field<"DBUS0_ACS_MSK_DCACHE_ST", 0, 1, Read, "The bit is used to indicate interrupt by cpu access dcache while the dbus0 is disabled or dcache is disabled which include speculative access.">,
      Field<"DBUS1_ACS_MSK_DCACHE_ST", 1, 1, Read, "The bit is used to indicate interrupt by cpu access dcache while the dbus1 is disabled or dcache is disabled which include speculative access.">,
      Field<"DBUS2_ACS_MSK_DCACHE_ST", 2, 1, Read, "The bit is used to indicate interrupt by cpu access dcache while the dbus2 is disabled or dcache is disabled which include speculative access.">,
      Field<"DBUS0_ACS_CNT_OVF_ST", 4, 1, Read, "The bit is used to indicate interrupt by dbus0 counter overflow.">,
      Field<"DBUS1_ACS_CNT_OVF_ST", 5, 1, Read, "The bit is used to indicate interrupt by dbus1 counter overflow.">,
      Field<"DBUS2_ACS_CNT_OVF_ST", 6, 1, Read, "The bit is used to indicate interrupt by dbus2 counter overflow.">,
      Field<"DBUS0_ACS_MISS_CNT_OVF_ST", 8, 1, Read, "The bit is used to indicate interrupt by dbus0 miss counter overflow.">,
      Field<"DBUS1_ACS_MISS_CNT_OVF_ST", 9, 1, Read, "The bit is used to indicate interrupt by dbus1 miss counter overflow.">,
      Field<"DBUS2_ACS_MISS_CNT_OVF_ST", 10, 1, Read, "The bit is used to indicate interrupt by dbus2 miss counter overflow.">,
      Field<"DBUS0_ACS_WB_CNT_OVF_ST", 12, 1, Read, "The bit is used to indicate interrupt by dbus0 eviction counter overflow.">,
      Field<"DBUS1_ACS_WB_CNT_OVF_ST", 13, 1, Read, "The bit is used to indicate interrupt by dbus1 eviction counter overflow.">,
      Field<"DBUS2_ACS_WB_CNT_OVF_ST", 14, 1, Read, "The bit is used to indicate interrupt by dbus2 eviction counter overflow.">,
      Field<"DBUS0_ABANDON_CNT_OVF_ST", 16, 1, Read, "The bit is used to indicate interrupt by dbus0 abandon counter overflow.">,
      Field<"DBUS1_ABANDON_CNT_OVF_ST", 17, 1, Read, "The bit is used to indicate interrupt by dbus1 abandon counter overflow.">,
      Field<"DBUS2_ABANDON_CNT_OVF_ST", 18, 1, Read, "The bit is used to indicate interrupt by dbus2 abandon counter overflow.">,
      Field<"DC_PRELOAD_MISS_CNT_OVF_ST", 20, 1, Read, "The bit is used to indicate interrupt by pre-load miss counter overflow.">,
      Field<"DC_PRELOAD_EVICT_CNT_OVF_ST", 21, 1, Read, "The bit is used to indicate interrupt by pre-load eviction counter overflow.">,
      Field<"DC_PRELOAD_CNT_OVF_ST", 22, 1, Read, "The bit is used to indicate interrupt by pre-load counter overflow.">,
      Field<"DC_SYNC_SIZE_FAULT_ST", 23, 1, Read, "The bit is used to indicate interrupt by manual sync configurations fault.">,
      Field<"DC_PRELOAD_SIZE_FAULT_ST", 24, 1, Read, "The bit is used to indicate interrupt by manual pre-load configurations fault.">,
      Field<"DCACHE_WRITE_FLASH_ST", 25, 1, Read, "The bit is used to indicate interrupt by dcache trying to write flash.">,
      Field<"DCACHE_REJECT_ST", 26, 1, Read, "The bit is used to indicate interrupt by authentication fail.">,
      Field<"DCACHE_SET_PRELOAD_ILG_ST", 27, 1, Read, "The bit is used to indicate interrupt by illegal writing preload registers of icache while icache is busy to issue lock,sync and pre-load operations.">,
      Field<"DCACHE_SET_SYNC_ILG_ST", 28, 1, Read, "The bit is used to indicate interrupt by illegal writing sync registers of icache while icache is busy to issue lock,sync and pre-load operations.">,
      Field<"DCACHE_SET_LOCK_ILG_ST", 29, 1, Read, "The bit is used to indicate interrupt by illegal writing lock registers of icache while icache is busy to issue lock,sync or pre-load operations.">,
      Field<"MMU_ENTRY_FAULT_ST", 30, 1, Read, "The bit is used to indicate interrupt by mmu entry fault.">,
    ], "register description">,
    Register<"PRO_CACHE_ACS_CNT_CLR", 0xf8, 32, [
      Field<"PRO_DCACHE_ACS_CNT_CLR", 0, 1, Write, "The bit is used to clear dcache counter which include DC_PRELOAD_CNT_REG, DC_PRELOAD_EVICT_CNT_REG, DC_PRELOAD_MISS_CNT_REG, DBUS0-2_ABANDON_CNT_REG, DBUS0-2_ACS_WB_CNT_REG, DBUS0-2_ACS_MISS_CNT_REG and DBUS0-2_ACS_CNT_REG.">,
      Field<"PRO_ICACHE_ACS_CNT_CLR", 1, 1, Write, "The bit is used to clear icache counter which include IC_PRELOAD_CNT_REG, IC_PRELOAD_MISS_CNT_REG, IBUS0-2_ABANDON_CNT_REG, IBUS0-2_ACS_MISS_CNT_REG and IBUS0-2_ACS_CNT_REG.">,
    ], "register description">,
    Register<"PRO_DCACHE_REJECT_ST", 0xfc, 32, [
      Field<"PRO_DCACHE_TAG_ATTR", 0, 3, Read, "The bits are used to indicate the attribute of data from external memory when authentication fail. 0: invalidate, 1: execute-able, 2: read-able, 4: write-able.">,
      Field<"PRO_DCACHE_CPU_ATTR", 3, 3, Read, "The bits are used to indicate the attribute of CPU access dcache when authentication fail. 0: invalidate, 1: execute-able, 2: read-able, 4: write-able.">,
    ], "register description">,
    Register<"PRO_DCACHE_REJECT_VADDR", 0x100, 32, [
      Field<"PRO_DCACHE_CPU_VADDR", 0, 32, Read, "The bits are used to indicate the virtual address of CPU access dcache when authentication fail.">,
    ], "register description">,
    Register<"PRO_ICACHE_REJECT_ST", 0x104, 32, [
      Field<"PRO_ICACHE_TAG_ATTR", 0, 3, Read, "The bits are used to indicate the attribute of data from external memory when authentication fail. 0: invalidate, 1: execute-able, 2: read-able, 4: write-able.">,
      Field<"PRO_ICACHE_CPU_ATTR", 3, 3, Read, "The bits are used to indicate the attribute of CPU access icache when authentication fail. 0: invalidate, 1: execute-able, 2: read-able">,
    ], "register description">,
    Register<"PRO_ICACHE_REJECT_VADDR", 0x108, 32, [
      Field<"PRO_ICACHE_CPU_VADDR", 0, 32, Read, "The bits are used to indicate the virtual address of CPU access icache when authentication fail.">,
    ], "register description">,
    Register<"PRO_CACHE_MMU_FAULT_CONTENT", 0x10c, 32, [
      Field<"PRO_CACHE_MMU_FAULT_CONTENT", 0, 17, Read, "The bits are used to indicate the content of mmu entry which cause mmu fault..">,
      Field<"PRO_CACHE_MMU_FAULT_CODE", 17, 3, Read, "The bits are used to indicate the operations which cause mmu fault occurrence. 0: default, 1: cpu miss, 2: preload miss, 3: flush, 4: cpu miss evict recovery address, 5: load miss evict recovery address, 6: external dma tx, 7: external dma rx">,
    ], "register description">,
    Register<"PRO_CACHE_MMU_FAULT_VADDR", 0x110, 32, [
      Field<"PRO_CACHE_MMU_FAULT_VADDR", 0, 32, Read, "The bits are used to indicate the virtual address which cause mmu fault..">,
    ], "register description">,
    Register<"PRO_CACHE_WRAP_AROUND_CTRL", 0x114, 32, [
      Field<"PRO_CACHE_FLASH_WRAP_AROUND", 0, 1, ReadWrite, "The bit is used to enable wrap around mode when read data from flash.">,
      Field<"PRO_CACHE_SRAM_RD_WRAP_AROUND", 1, 1, ReadWrite, "The bit is used to enable wrap around mode when read data from spiram.">,
    ], "register description">,
    Register<"PRO_CACHE_MMU_POWER_CTRL", 0x118, 32, [
      Field<"PRO_CACHE_MMU_MEM_FORCE_ON", 0, 1, ReadWrite, "The bit is used to enable clock gating to save power when access mmu memory, 0: enable, 1: disable">,
      Field<"PRO_CACHE_MMU_MEM_FORCE_PD", 1, 1, ReadWrite, "The bit is used to power mmu memory down, 0: follow_rtc_lslp_pd, 1: power down">,
      Field<"PRO_CACHE_MMU_MEM_FORCE_PU", 2, 1, ReadWrite, "The bit is used to power mmu memory down, 0: follow_rtc_lslp_pd, 1: power up">,
    ], "register description">,
    Register<"PRO_CACHE_STATE", 0x11c, 32, [
      Field<"PRO_ICACHE_STATE", 0, 12, Read, "The bit is used to indicate icache main fsm is in idle state or not. 1: in idle state, 0: not in idle state">,
      Field<"PRO_DCACHE_STATE", 12, 12, Read, "The bit is used to indicate dcache main fsm is in idle state or not. 1: in idle state, 0: not in idle state">,
    ], "register description">,
    Register<"CACHE_ENCRYPT_DECRYPT_RECORD_DISABLE", 0x120, 32, [
      Field<"RECORD_DISABLE_DB_ENCRYPT", 0, 1, ReadWrite, "Reserved.">,
      Field<"RECORD_DISABLE_G0CB_DECRYPT", 1, 1, ReadWrite, "Reserved.">,
    ], "register description">,
    Register<"CACHE_ENCRYPT_DECRYPT_CLK_FORCE_ON", 0x124, 32, [
      Field<"CLK_FORCE_ON_DB_ENCRYPT", 0, 1, ReadWrite, "The bit is used to close clock gating of encrypt clock. 1: close gating, 0: open clock gating.">,
      Field<"CLK_FORCE_ON_G0CB_DECRYPT", 1, 1, ReadWrite, "The bit is used to close clock gating of decrypt clock. 1: close gating, 0: open clock gating.">,
      Field<"CLK_FORCE_ON_AUTOMATIC_ENCRYPT_DECRYPT", 2, 1, ReadWrite, "The bit is used to close clock gating of encrypt and decrypt clock. 1: close gating, 0: open clock gating.">,
    ], "register description">,
    Register<"CACHE_BRIDGE_ARBITER_CTRL", 0x128, 32, [
      Field<"ALLOC_WB_HOLD_ARBITER", 0, 1, ReadWrite, "Reserved.">,
    ], "register description">,
    Register<"CACHE_PRELOAD_INT_CTRL", 0x12c, 32, [
      Field<"PRO_ICACHE_PRELOAD_INT_ST", 0, 1, Read, "The bit is used to indicate the interrupt by icache pre-load done.">,
      Field<"PRO_ICACHE_PRELOAD_INT_ENA", 1, 1, ReadWrite, "The bit is used to enable the interrupt by icache pre-load done.">,
      Field<"PRO_ICACHE_PRELOAD_INT_CLR", 2, 1, Write, "The bit is used to clear the interrupt by icache pre-load done.">,
      Field<"PRO_DCACHE_PRELOAD_INT_ST", 3, 1, Read, "The bit is used to indicate the interrupt by dcache pre-load done.">,
      Field<"PRO_DCACHE_PRELOAD_INT_ENA", 4, 1, ReadWrite, "The bit is used to enable the interrupt by dcache pre-load done.">,
      Field<"PRO_DCACHE_PRELOAD_INT_CLR", 5, 1, Write, "The bit is used to clear the interrupt by dcache pre-load done.">,
    ], "register description">,
    Register<"CACHE_SYNC_INT_CTRL", 0x130, 32, [
      Field<"PRO_ICACHE_SYNC_INT_ST", 0, 1, Read, "The bit is used to indicate the interrupt by icache sync done.">,
      Field<"PRO_ICACHE_SYNC_INT_ENA", 1, 1, ReadWrite, "The bit is used to enable the interrupt by icache sync done.">,
      Field<"PRO_ICACHE_SYNC_INT_CLR", 2, 1, Write, "The bit is used to clear the interrupt by icache sync done.">,
      Field<"PRO_DCACHE_SYNC_INT_ST", 3, 1, Read, "The bit is used to indicate the interrupt by dcache sync done.">,
      Field<"PRO_DCACHE_SYNC_INT_ENA", 4, 1, ReadWrite, "The bit is used to enable the interrupt by dcache sync done.">,
      Field<"PRO_DCACHE_SYNC_INT_CLR", 5, 1, Write, "The bit is used to clear the interrupt by dcache sync done.">,
    ], "register description">,
    Register<"CACHE_CONF_MISC", 0x134, 32, [
      Field<"PRO_CACHE_IGNORE_PRELOAD_MMU_ENTRY_FAULT", 0, 1, ReadWrite, "The bit is used to disable checking mmu entry fault by preload operation.">,
      Field<"PRO_CACHE_IGNORE_SYNC_MMU_ENTRY_FAULT", 1, 1, ReadWrite, "The bit is used to disable checking mmu entry fault by sync operation.">,
    ], "register description">,
    Register<"CLOCK_GATE", 0x138, 32, [
      Field<"CLK_EN", 0, 1, ReadWrite, "Reserved.">,
    ], "register description">,
    Register<"PRO_EXTMEM_REG_DATE", 0x3fc, 32, [
      Field<"PRO_EXTMEM_REG_DATE", 0, 28, ReadWrite, "Reserved.">,
    ], "register description">,
  ];
}

class EXTMEMInstance<string Name, int Base> : PeripheralInstance<Name, Base, EXTMEMPeripheral>;
def EXTMEM : EXTMEMInstance<"EXTMEM", 0x61800000>;

#endif // _PERIPHERALS_EXTMEM_TD
