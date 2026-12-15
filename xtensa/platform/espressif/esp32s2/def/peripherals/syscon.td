#ifndef _PERIPHERALS_SYSCON_TD
#define _PERIPHERALS_SYSCON_TD

include "base.td"

def SYSCONPeripheral : PeripheralType<"SYSCON", "SYSCON Peripheral"> {
  let accessWidth = 32;
  let registers = [
    Register<"SYSCLK_CONF", 0x0, 32, [
      Field<"CLK_320M_EN", 10, 1, ReadWrite>,
      Field<"CLK_EN", 11, 1, ReadWrite>,
      Field<"RST_TICK_CNT", 12, 1, ReadWrite>,
    ], "">,
    Register<"TICK_CONF", 0x4, 32, [
      Field<"XTAL_TICK_NUM", 0, 8, ReadWrite>,
      Field<"CK8M_TICK_NUM", 8, 8, ReadWrite>,
      Field<"TICK_ENABLE", 16, 1, ReadWrite>,
    ], "">,
    Register<"CLK_OUT_EN", 0x8, 32, [
      Field<"CLK20_OEN", 0, 1, ReadWrite>,
      Field<"CLK22_OEN", 1, 1, ReadWrite>,
      Field<"CLK44_OEN", 2, 1, ReadWrite>,
      Field<"CLK_BB_OEN", 3, 1, ReadWrite>,
      Field<"CLK80_OEN", 4, 1, ReadWrite>,
      Field<"CLK160_OEN", 5, 1, ReadWrite>,
      Field<"CLK_320M_OEN", 6, 1, ReadWrite>,
      Field<"CLK_ADC_INF_OEN", 7, 1, ReadWrite>,
      Field<"CLK_DAC_CPU_OEN", 8, 1, ReadWrite>,
      Field<"CLK40X_BB_OEN", 9, 1, ReadWrite>,
      Field<"CLK_XTAL_OEN", 10, 1, ReadWrite>,
    ], "">,
    Register<"HOST_INF_SEL", 0xc, 32, [
      Field<"PERI_IO_SWAP", 0, 8, ReadWrite>,
    ], "">,
    Register<"EXT_MEM_PMS_LOCK", 0x10, 32, [
      Field<"EXT_MEM_PMS_LOCK", 0, 1, ReadWrite>,
    ], "">,
    Register<"FLASH_ACE0_ATTR", 0x14, 32, [
      Field<"FLASH_ACE0_ATTR", 0, 3, ReadWrite>,
    ], "">,
    Register<"FLASH_ACE1_ATTR", 0x18, 32, [
      Field<"FLASH_ACE1_ATTR", 0, 3, ReadWrite>,
    ], "">,
    Register<"FLASH_ACE2_ATTR", 0x1c, 32, [
      Field<"FLASH_ACE2_ATTR", 0, 3, ReadWrite>,
    ], "">,
    Register<"FLASH_ACE3_ATTR", 0x20, 32, [
      Field<"FLASH_ACE3_ATTR", 0, 3, ReadWrite>,
    ], "">,
    Register<"FLASH_ACE0_ADDR", 0x24, 32, [
      Field<"S", 0, 32, ReadWrite>,
    ], "">,
    Register<"FLASH_ACE1_ADDR", 0x28, 32, [
      Field<"S", 0, 32, ReadWrite>,
    ], "">,
    Register<"FLASH_ACE2_ADDR", 0x2c, 32, [
      Field<"S", 0, 32, ReadWrite>,
    ], "">,
    Register<"FLASH_ACE3_ADDR", 0x30, 32, [
      Field<"S", 0, 32, ReadWrite>,
    ], "">,
    Register<"FLASH_ACE0_SIZE", 0x34, 32, [
      Field<"FLASH_ACE0_SIZE", 0, 16, ReadWrite>,
    ], "">,
    Register<"FLASH_ACE1_SIZE", 0x38, 32, [
      Field<"FLASH_ACE1_SIZE", 0, 16, ReadWrite>,
    ], "">,
    Register<"FLASH_ACE2_SIZE", 0x3c, 32, [
      Field<"FLASH_ACE2_SIZE", 0, 16, ReadWrite>,
    ], "">,
    Register<"FLASH_ACE3_SIZE", 0x40, 32, [
      Field<"FLASH_ACE3_SIZE", 0, 16, ReadWrite>,
    ], "">,
    Register<"SRAM_ACE0_ATTR", 0x44, 32, [
      Field<"SRAM_ACE0_ATTR", 0, 3, ReadWrite>,
    ], "">,
    Register<"SRAM_ACE1_ATTR", 0x48, 32, [
      Field<"SRAM_ACE1_ATTR", 0, 3, ReadWrite>,
    ], "">,
    Register<"SRAM_ACE2_ATTR", 0x4c, 32, [
      Field<"SRAM_ACE2_ATTR", 0, 3, ReadWrite>,
    ], "">,
    Register<"SRAM_ACE3_ATTR", 0x50, 32, [
      Field<"SRAM_ACE3_ATTR", 0, 3, ReadWrite>,
    ], "">,
    Register<"SRAM_ACE0_ADDR", 0x54, 32, [
      Field<"S", 0, 32, ReadWrite>,
    ], "">,
    Register<"SRAM_ACE1_ADDR", 0x58, 32, [
      Field<"S", 0, 32, ReadWrite>,
    ], "">,
    Register<"SRAM_ACE2_ADDR", 0x5c, 32, [
      Field<"S", 0, 32, ReadWrite>,
    ], "">,
    Register<"SRAM_ACE3_ADDR", 0x60, 32, [
      Field<"S", 0, 32, ReadWrite>,
    ], "">,
    Register<"SRAM_ACE0_SIZE", 0x64, 32, [
      Field<"SRAM_ACE0_SIZE", 0, 16, ReadWrite>,
    ], "">,
    Register<"SRAM_ACE1_SIZE", 0x68, 32, [
      Field<"SRAM_ACE1_SIZE", 0, 16, ReadWrite>,
    ], "">,
    Register<"SRAM_ACE2_SIZE", 0x6c, 32, [
      Field<"SRAM_ACE2_SIZE", 0, 16, ReadWrite>,
    ], "">,
    Register<"SRAM_ACE3_SIZE", 0x70, 32, [
      Field<"SRAM_ACE3_SIZE", 0, 16, ReadWrite>,
    ], "">,
    Register<"SPI_MEM_PMS_CTRL", 0x74, 32, [
      Field<"SPI_MEM_REJECT_INT", 0, 1, Read>,
      Field<"SPI_MEM_REJECT_CLR", 1, 1, Write>,
      Field<"SPI_MEM_REJECT_CDE", 2, 5, Read>,
    ], "">,
    Register<"SPI_MEM_REJECT_ADDR", 0x78, 32, [
      Field<"SPI_MEM_REJECT_ADDR", 0, 32, Read>,
    ], "">,
    Register<"SDIO_CTRL", 0x7c, 32, [
      Field<"SDIO_WIN_ACCESS_EN", 0, 1, ReadWrite>,
    ], "">,
    Register<"REDCY_SIG0", 0x80, 32, [
      Field<"REDCY_SIG0", 0, 31, ReadWrite>,
      Field<"REDCY_ANDOR", 31, 1, Read>,
    ], "">,
    Register<"REDCY_SIG1", 0x84, 32, [
      Field<"REDCY_SIG1", 0, 31, ReadWrite>,
      Field<"REDCY_NANDOR", 31, 1, Read>,
    ], "">,
    Register<"WIFI_BB_CFG", 0x88, 32, [
      Field<"WIFI_BB_CFG", 0, 32, ReadWrite>,
    ], "">,
    Register<"WIFI_BB_CFG_2", 0x8c, 32, [
      Field<"WIFI_BB_CFG_2", 0, 32, ReadWrite>,
    ], "">,
    Register<"WIFI_CLK_EN", 0x90, 32, [
      Field<"WIFI_CLK_EN", 0, 32, ReadWrite>,
    ], "">,
    Register<"WIFI_RST_EN", 0x94, 32, [
      Field<"WIFI_RST", 0, 32, ReadWrite>,
    ], "">,
    Register<"FRONT_END_MEM_PD", 0x98, 32, [
      Field<"AGC_MEM_FORCE_PU", 0, 1, ReadWrite>,
      Field<"AGC_MEM_FORCE_PD", 1, 1, ReadWrite>,
      Field<"PBUS_MEM_FORCE_PU", 2, 1, ReadWrite>,
      Field<"PBUS_MEM_FORCE_PD", 3, 1, ReadWrite>,
      Field<"DC_MEM_FORCE_PU", 4, 1, ReadWrite>,
      Field<"DC_MEM_FORCE_PD", 5, 1, ReadWrite>,
    ], "">,
    Register<"DATE", 0x3fc, 32, [
      Field<"DATE", 0, 32, ReadWrite>,
    ], "">,
  ];
}

class SYSCONInstance<string Name, int Base> : PeripheralInstance<Name, Base, SYSCONPeripheral>;
def SYSCON : SYSCONInstance<"SYSCON", 0x3f426000>;

#endif // _PERIPHERALS_SYSCON_TD
