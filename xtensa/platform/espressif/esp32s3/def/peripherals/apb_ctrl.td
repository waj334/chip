#ifndef _PERIPHERALS_APB_CTRL_TD
#define _PERIPHERALS_APB_CTRL_TD

include "base.td"

def APB_CTRLPeripheral : PeripheralType<"APB_CTRL", "APB (Advanced Peripheral Bus) Controller"> {
  let accessWidth = 32;
  let registers = [
    Register<"SYSCLK_CONF", 0x0, 32, [
      Field<"PRE_DIV_CNT", 0, 10, ReadWrite, "******* Description ***********">,
      Field<"CLK_320M_EN", 10, 1, ReadWrite, "******* Description ***********">,
      Field<"CLK_EN", 11, 1, ReadWrite, "******* Description ***********">,
      Field<"RST_TICK_CNT", 12, 1, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"TICK_CONF", 0x4, 32, [
      Field<"XTAL_TICK_NUM", 0, 8, ReadWrite, "******* Description ***********">,
      Field<"CK8M_TICK_NUM", 8, 8, ReadWrite, "******* Description ***********">,
      Field<"TICK_ENABLE", 16, 1, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"CLK_OUT_EN", 0x8, 32, [
      Field<"CLK20_OEN", 0, 1, ReadWrite, "******* Description ***********">,
      Field<"CLK22_OEN", 1, 1, ReadWrite, "******* Description ***********">,
      Field<"CLK44_OEN", 2, 1, ReadWrite, "******* Description ***********">,
      Field<"CLK_BB_OEN", 3, 1, ReadWrite, "******* Description ***********">,
      Field<"CLK80_OEN", 4, 1, ReadWrite, "******* Description ***********">,
      Field<"CLK160_OEN", 5, 1, ReadWrite, "******* Description ***********">,
      Field<"CLK_320M_OEN", 6, 1, ReadWrite, "******* Description ***********">,
      Field<"CLK_ADC_INF_OEN", 7, 1, ReadWrite, "******* Description ***********">,
      Field<"CLK_DAC_CPU_OEN", 8, 1, ReadWrite, "******* Description ***********">,
      Field<"CLK40X_BB_OEN", 9, 1, ReadWrite, "******* Description ***********">,
      Field<"CLK_XTAL_OEN", 10, 1, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"WIFI_BB_CFG", 0xc, 32, [
      Field<"WIFI_BB_CFG", 0, 32, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"WIFI_BB_CFG_2", 0x10, 32, [
      Field<"WIFI_BB_CFG_2", 0, 32, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"WIFI_CLK_EN", 0x14, 32, [
      Field<"WIFI_CLK_EN", 0, 32, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"WIFI_RST_EN", 0x18, 32, [
      Field<"WIFI_RST", 0, 32, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"HOST_INF_SEL", 0x1c, 32, [
      Field<"PERI_IO_SWAP", 0, 8, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"EXT_MEM_PMS_LOCK", 0x20, 32, [
      Field<"EXT_MEM_PMS_LOCK", 0, 1, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"EXT_MEM_WRITEBACK_BYPASS", 0x24, 32, [
      Field<"WRITEBACK_BYPASS", 0, 1, ReadWrite, "Set 1 to bypass cache writeback request to external memory so that spi will not check its attribute.">,
    ], "******* Description ***********">,
    Register<"FLASH_ACE0_ATTR", 0x28, 32, [
      Field<"FLASH_ACE0_ATTR", 0, 9, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"FLASH_ACE1_ATTR", 0x2c, 32, [
      Field<"FLASH_ACE1_ATTR", 0, 9, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"FLASH_ACE2_ATTR", 0x30, 32, [
      Field<"FLASH_ACE2_ATTR", 0, 9, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"FLASH_ACE3_ATTR", 0x34, 32, [
      Field<"FLASH_ACE3_ATTR", 0, 9, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"FLASH_ACE0_ADDR", 0x38, 32, [
      Field<"S", 0, 32, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"FLASH_ACE1_ADDR", 0x3c, 32, [
      Field<"S", 0, 32, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"FLASH_ACE2_ADDR", 0x40, 32, [
      Field<"S", 0, 32, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"FLASH_ACE3_ADDR", 0x44, 32, [
      Field<"S", 0, 32, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"FLASH_ACE0_SIZE", 0x48, 32, [
      Field<"FLASH_ACE0_SIZE", 0, 16, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"FLASH_ACE1_SIZE", 0x4c, 32, [
      Field<"FLASH_ACE1_SIZE", 0, 16, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"FLASH_ACE2_SIZE", 0x50, 32, [
      Field<"FLASH_ACE2_SIZE", 0, 16, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"FLASH_ACE3_SIZE", 0x54, 32, [
      Field<"FLASH_ACE3_SIZE", 0, 16, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"SRAM_ACE0_ATTR", 0x58, 32, [
      Field<"SRAM_ACE0_ATTR", 0, 9, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"SRAM_ACE1_ATTR", 0x5c, 32, [
      Field<"SRAM_ACE1_ATTR", 0, 9, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"SRAM_ACE2_ATTR", 0x60, 32, [
      Field<"SRAM_ACE2_ATTR", 0, 9, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"SRAM_ACE3_ATTR", 0x64, 32, [
      Field<"SRAM_ACE3_ATTR", 0, 9, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"SRAM_ACE0_ADDR", 0x68, 32, [
      Field<"S", 0, 32, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"SRAM_ACE1_ADDR", 0x6c, 32, [
      Field<"S", 0, 32, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"SRAM_ACE2_ADDR", 0x70, 32, [
      Field<"S", 0, 32, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"SRAM_ACE3_ADDR", 0x74, 32, [
      Field<"S", 0, 32, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"SRAM_ACE0_SIZE", 0x78, 32, [
      Field<"SRAM_ACE0_SIZE", 0, 16, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"SRAM_ACE1_SIZE", 0x7c, 32, [
      Field<"SRAM_ACE1_SIZE", 0, 16, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"SRAM_ACE2_SIZE", 0x80, 32, [
      Field<"SRAM_ACE2_SIZE", 0, 16, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"SRAM_ACE3_SIZE", 0x84, 32, [
      Field<"SRAM_ACE3_SIZE", 0, 16, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"SPI_MEM_PMS_CTRL", 0x88, 32, [
      Field<"SPI_MEM_REJECT_INT", 0, 1, Read, "******* Description ***********">,
      Field<"SPI_MEM_REJECT_CLR", 1, 1, Write, "******* Description ***********">,
      Field<"SPI_MEM_REJECT_CDE", 2, 5, Read, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"SPI_MEM_REJECT_ADDR", 0x8c, 32, [
      Field<"SPI_MEM_REJECT_ADDR", 0, 32, Read, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"SDIO_CTRL", 0x90, 32, [
      Field<"SDIO_WIN_ACCESS_EN", 0, 1, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"REDCY_SIG0", 0x94, 32, [
      Field<"REDCY_SIG0", 0, 31, ReadWrite, "******* Description ***********">,
      Field<"REDCY_ANDOR", 31, 1, Read, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"REDCY_SIG1", 0x98, 32, [
      Field<"REDCY_SIG1", 0, 31, ReadWrite, "******* Description ***********">,
      Field<"REDCY_NANDOR", 31, 1, Read, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"FRONT_END_MEM_PD", 0x9c, 32, [
      Field<"AGC_MEM_FORCE_PU", 0, 1, ReadWrite, "******* Description ***********">,
      Field<"AGC_MEM_FORCE_PD", 1, 1, ReadWrite, "******* Description ***********">,
      Field<"PBUS_MEM_FORCE_PU", 2, 1, ReadWrite, "******* Description ***********">,
      Field<"PBUS_MEM_FORCE_PD", 3, 1, ReadWrite, "******* Description ***********">,
      Field<"DC_MEM_FORCE_PU", 4, 1, ReadWrite, "******* Description ***********">,
      Field<"DC_MEM_FORCE_PD", 5, 1, ReadWrite, "******* Description ***********">,
      Field<"FREQ_MEM_FORCE_PU", 6, 1, ReadWrite, "******* Description ***********">,
      Field<"FREQ_MEM_FORCE_PD", 7, 1, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"SPI_MEM_ECC_CTRL", 0xa0, 32, [
      Field<"FLASH_PAGE_SIZE", 18, 2, ReadWrite, "Set the page size of the used MSPI flash. 0: 256 bytes. 1: 512 bytes. 2: 1024 bytes. 3: 2048 bytes.">,
      Field<"SRAM_PAGE_SIZE", 20, 2, ReadWrite, "Set the page size of the used MSPI external RAM. 0: 256 bytes. 1: 512 bytes. 2: 1024 bytes. 3: 2048 bytes.">,
    ], "******* Description ***********">,
    Register<"CLKGATE_FORCE_ON", 0xa8, 32, [
      Field<"ROM_CLKGATE_FORCE_ON", 0, 3, ReadWrite, "******* Description ***********">,
      Field<"SRAM_CLKGATE_FORCE_ON", 3, 11, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"MEM_POWER_DOWN", 0xac, 32, [
      Field<"ROM_POWER_DOWN", 0, 3, ReadWrite, "******* Description ***********">,
      Field<"SRAM_POWER_DOWN", 3, 11, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"MEM_POWER_UP", 0xb0, 32, [
      Field<"ROM_POWER_UP", 0, 3, ReadWrite, "******* Description ***********">,
      Field<"SRAM_POWER_UP", 3, 11, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"RETENTION_CTRL", 0xb4, 32, [
      Field<"RETENTION_CPU_LINK_ADDR", 0, 27, ReadWrite, "******* Description ***********">,
      Field<"NOBYPASS_CPU_ISO_RST", 27, 1, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"RETENTION_CTRL1", 0xb8, 32, [
      Field<"RETENTION_TAG_LINK_ADDR", 0, 27, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"RETENTION_CTRL2", 0xbc, 32, [
      Field<"RET_ICACHE_SIZE", 4, 8, ReadWrite, "******* Description ***********">,
      Field<"RET_ICACHE_VLD_SIZE", 13, 8, ReadWrite, "******* Description ***********">,
      Field<"RET_ICACHE_START_POINT", 22, 8, ReadWrite, "******* Description ***********">,
      Field<"RET_ICACHE_ENABLE", 31, 1, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"RETENTION_CTRL3", 0xc0, 32, [
      Field<"RET_DCACHE_SIZE", 4, 9, ReadWrite, "******* Description ***********">,
      Field<"RET_DCACHE_VLD_SIZE", 13, 9, ReadWrite, "******* Description ***********">,
      Field<"RET_DCACHE_START_POINT", 22, 9, ReadWrite, "******* Description ***********">,
      Field<"RET_DCACHE_ENABLE", 31, 1, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"RETENTION_CTRL4", 0xc4, 32, [
      Field<"RETENTION_INV_CFG", 0, 32, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"RETENTION_CTRL5", 0xc8, 32, [
      Field<"RETENTION_DISABLE", 0, 1, ReadWrite, "******* Description ***********">,
    ], "******* Description ***********">,
    Register<"DATE", 0x3fc, 32, [
      Field<"DATE", 0, 32, ReadWrite, "Version control">,
    ], "******* Description ***********">,
  ];
}

class APB_CTRLInstance<string Name, int Base> : PeripheralInstance<Name, Base, APB_CTRLPeripheral>;
def APB_CTRL : APB_CTRLInstance<"APB_CTRL", 0x60026000>;

#endif // _PERIPHERALS_APB_CTRL_TD
