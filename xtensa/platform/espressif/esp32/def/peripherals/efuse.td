#ifndef _PERIPHERALS_EFUSE_TD
#define _PERIPHERALS_EFUSE_TD

include "base.td"

def EFUSEPeripheral : PeripheralType<"EFUSE", "eFuse Controller"> {
  let accessWidth = 32;
  let registers = [
    Register<"BLK0_RDATA0", 0x0, 32, [
      Field<"RD_EFUSE_WR_DIS", 0, 16, Read>,
      Field<"RD_EFUSE_RD_DIS", 16, 4, Read>,
      Field<"RD_FLASH_CRYPT_CNT", 20, 7, Read>,
      Field<"RD_UART_DOWNLOAD_DIS", 27, 1, Read>,
      Field<"RESERVED_0_28", 28, 4, Read>,
    ], "">,
    Register<"BLK0_RDATA1", 0x4, 32, [
      Field<"RD_MAC", 0, 32, Read>,
    ], "">,
    Register<"BLK0_RDATA2", 0x8, 32, [
      Field<"RD_MAC_1", 0, 16, Read>,
      Field<"RD_MAC_CRC", 16, 8, Read>,
      Field<"RD_RESERVE_0_88", 24, 8, ReadWrite>,
    ], "">,
    Register<"BLK0_RDATA3", 0xc, 32, [
      Field<"RD_DISABLE_APP_CPU", 0, 1, Read>,
      Field<"RD_DISABLE_BT", 1, 1, Read>,
      Field<"RD_CHIP_PACKAGE_4BIT", 2, 1, Read>,
      Field<"RD_DIS_CACHE", 3, 1, Read>,
      Field<"RD_SPI_PAD_CONFIG_HD", 4, 5, Read>,
      Field<"RD_CHIP_PACKAGE", 9, 3, ReadWrite>,
      Field<"RD_CHIP_CPU_FREQ_LOW", 12, 1, ReadWrite>,
      Field<"RD_CHIP_CPU_FREQ_RATED", 13, 1, ReadWrite>,
      Field<"RD_BLK3_PART_RESERVE", 14, 1, ReadWrite>,
      Field<"RD_CHIP_VER_REV1", 15, 1, ReadWrite>,
      Field<"RD_RESERVE_0_112", 16, 16, ReadWrite>,
    ], "">,
    Register<"BLK0_RDATA4", 0x10, 32, [
      Field<"RD_CLK8M_FREQ", 0, 8, Read>,
      Field<"RD_ADC_VREF", 8, 5, ReadWrite>,
      Field<"RD_RESERVE_0_141", 13, 1, ReadWrite>,
      Field<"RD_XPD_SDIO", 14, 1, Read>,
      Field<"RD_XPD_SDIO_TIEH", 15, 1, Read>,
      Field<"RD_XPD_SDIO_FORCE", 16, 1, Read>,
      Field<"RD_RESERVE_0_145", 17, 15, ReadWrite>,
    ], "">,
    Register<"BLK0_RDATA5", 0x14, 32, [
      Field<"RD_SPI_PAD_CONFIG_CLK", 0, 5, Read>,
      Field<"RD_SPI_PAD_CONFIG_Q", 5, 5, Read>,
      Field<"RD_SPI_PAD_CONFIG_D", 10, 5, Read>,
      Field<"RD_SPI_PAD_CONFIG_CS0", 15, 5, Read>,
      Field<"RD_CHIP_VER_REV2", 20, 1, Read>,
      Field<"RD_RESERVE_0_181", 21, 1, ReadWrite>,
      Field<"RD_VOL_LEVEL_HP_INV", 22, 2, Read>,
      Field<"RD_WAFER_VERSION_MINOR", 24, 2, Read>,
      Field<"RD_RESERVE_0_186", 26, 2, ReadWrite>,
      Field<"RD_FLASH_CRYPT_CONFIG", 28, 4, Read>,
    ], "">,
    Register<"BLK0_RDATA6", 0x18, 32, [
      Field<"RD_CODING_SCHEME", 0, 2, Read>,
      Field<"RD_CONSOLE_DEBUG_DISABLE", 2, 1, Read>,
      Field<"RD_DISABLE_SDIO_HOST", 3, 1, Read>,
      Field<"RD_ABS_DONE_0", 4, 1, Read>,
      Field<"RD_ABS_DONE_1", 5, 1, Read>,
      Field<"RD_JTAG_DISABLE", 6, 1, Read>,
      Field<"RD_DISABLE_DL_ENCRYPT", 7, 1, Read>,
      Field<"RD_DISABLE_DL_DECRYPT", 8, 1, Read>,
      Field<"RD_DISABLE_DL_CACHE", 9, 1, Read>,
      Field<"RD_KEY_STATUS", 10, 1, Read>,
      Field<"RD_RESERVE_0_203", 11, 21, ReadWrite>,
    ], "">,
    Register<"BLK0_WDATA0", 0x1c, 32, [
      Field<"WR_DIS", 0, 16, ReadWrite>,
      Field<"RD_DIS", 16, 4, ReadWrite>,
      Field<"FLASH_CRYPT_CNT", 20, 7, ReadWrite>,
    ], "">,
    Register<"BLK0_WDATA1", 0x20, 32, [
      Field<"WIFI_MAC_CRC_LOW", 0, 32, ReadWrite>,
    ], "">,
    Register<"BLK0_WDATA2", 0x24, 32, [
      Field<"WIFI_MAC_CRC_HIGH", 0, 24, ReadWrite>,
    ], "">,
    Register<"BLK0_WDATA3", 0x28, 32, [
      Field<"DISABLE_APP_CPU", 0, 1, Read>,
      Field<"DISABLE_BT", 1, 1, Read>,
      Field<"CHIP_PACKAGE_4BIT", 2, 1, Read>,
      Field<"DIS_CACHE", 3, 1, Read>,
      Field<"SPI_PAD_CONFIG_HD", 4, 5, Read>,
      Field<"CHIP_PACKAGE", 9, 3, ReadWrite>,
      Field<"CHIP_CPU_FREQ_LOW", 12, 1, ReadWrite>,
      Field<"CHIP_CPU_FREQ_RATED", 13, 1, ReadWrite>,
      Field<"BLK3_PART_RESERVE", 14, 1, ReadWrite>,
      Field<"CHIP_VER_REV1", 15, 1, ReadWrite>,
      Field<"RESERVE_0_112", 16, 16, ReadWrite>,
    ], "">,
    Register<"BLK0_WDATA4", 0x2c, 32, [
      Field<"CLK8M_FREQ", 0, 8, Read>,
      Field<"ADC_VREF", 8, 5, ReadWrite>,
      Field<"RESERVE_0_141", 13, 1, ReadWrite>,
      Field<"XPD_SDIO", 14, 1, Read>,
      Field<"XPD_SDIO_TIEH", 15, 1, Read>,
      Field<"XPD_SDIO_FORCE", 16, 1, Read>,
      Field<"RESERVE_0_145", 17, 15, ReadWrite>,
    ], "">,
    Register<"BLK0_WDATA5", 0x30, 32, [
      Field<"SPI_PAD_CONFIG_CLK", 0, 5, Read>,
      Field<"SPI_PAD_CONFIG_Q", 5, 5, Read>,
      Field<"SPI_PAD_CONFIG_D", 10, 5, Read>,
      Field<"SPI_PAD_CONFIG_CS0", 15, 5, Read>,
      Field<"CHIP_VER_REV2", 20, 1, Read>,
      Field<"RESERVE_0_181", 21, 1, ReadWrite>,
      Field<"VOL_LEVEL_HP_INV", 22, 2, Read>,
      Field<"WAFER_VERSION_MINOR", 24, 2, Read>,
      Field<"RESERVE_0_186", 26, 2, ReadWrite>,
      Field<"FLASH_CRYPT_CONFIG", 28, 4, Read>,
    ], "">,
    Register<"BLK0_WDATA6", 0x34, 32, [
      Field<"CODING_SCHEME", 0, 2, ReadWrite>,
      Field<"CONSOLE_DEBUG_DISABLE", 2, 1, ReadWrite>,
      Field<"DISABLE_SDIO_HOST", 3, 1, ReadWrite>,
      Field<"ABS_DONE_0", 4, 1, ReadWrite>,
      Field<"ABS_DONE_1", 5, 1, ReadWrite>,
      Field<"DISABLE_JTAG", 6, 1, ReadWrite>,
      Field<"DISABLE_DL_ENCRYPT", 7, 1, ReadWrite>,
      Field<"DISABLE_DL_DECRYPT", 8, 1, ReadWrite>,
      Field<"DISABLE_DL_CACHE", 9, 1, ReadWrite>,
      Field<"KEY_STATUS", 10, 1, ReadWrite>,
    ], "">,
    Register<"BLK1_RDATA0", 0x38, 32, [
      Field<"RD_BLOCK1", 0, 32, Read>,
    ], "">,
    Register<"BLK1_RDATA1", 0x3c, 32, [
      Field<"RD_BLOCK1_1", 0, 32, Read>,
    ], "">,
    Register<"BLK1_RDATA2", 0x40, 32, [
      Field<"RD_BLOCK1_2", 0, 32, Read>,
    ], "">,
    Register<"BLK1_RDATA3", 0x44, 32, [
      Field<"RD_BLOCK1_3", 0, 32, Read>,
    ], "">,
    Register<"BLK1_RDATA4", 0x48, 32, [
      Field<"RD_BLOCK1_4", 0, 32, Read>,
    ], "">,
    Register<"BLK1_RDATA5", 0x4c, 32, [
      Field<"RD_BLOCK1_5", 0, 32, Read>,
    ], "">,
    Register<"BLK1_RDATA6", 0x50, 32, [
      Field<"RD_BLOCK1_6", 0, 32, Read>,
    ], "">,
    Register<"BLK1_RDATA7", 0x54, 32, [
      Field<"RD_BLOCK1_7", 0, 32, Read>,
    ], "">,
    Register<"BLK2_RDATA0", 0x58, 32, [
      Field<"RD_BLOCK2", 0, 32, Read>,
    ], "">,
    Register<"BLK2_RDATA1", 0x5c, 32, [
      Field<"RD_BLOCK2_1", 0, 32, Read>,
    ], "">,
    Register<"BLK2_RDATA2", 0x60, 32, [
      Field<"RD_BLOCK2_2", 0, 32, Read>,
    ], "">,
    Register<"BLK2_RDATA3", 0x64, 32, [
      Field<"RD_BLOCK2_3", 0, 32, Read>,
    ], "">,
    Register<"BLK2_RDATA4", 0x68, 32, [
      Field<"RD_BLOCK2_4", 0, 32, Read>,
    ], "">,
    Register<"BLK2_RDATA5", 0x6c, 32, [
      Field<"RD_BLOCK2_5", 0, 32, Read>,
    ], "">,
    Register<"BLK2_RDATA6", 0x70, 32, [
      Field<"RD_BLOCK2_6", 0, 32, Read>,
    ], "">,
    Register<"BLK2_RDATA7", 0x74, 32, [
      Field<"RD_BLOCK2_7", 0, 32, Read>,
    ], "">,
    Register<"BLK3_RDATA0", 0x78, 32, [
      Field<"RD_CUSTOM_MAC_CRC", 0, 8, Read>,
      Field<"RD_CUSTOM_MAC", 8, 24, Read>,
    ], "">,
    Register<"BLK3_RDATA1", 0x7c, 32, [
      Field<"RD_CUSTOM_MAC_1", 0, 24, Read>,
      Field<"RESERVED_3_56", 24, 8, Read>,
    ], "">,
    Register<"BLK3_RDATA2", 0x80, 32, [
      Field<"RD_BLK3_RESERVED_2", 0, 32, Read>,
    ], "">,
    Register<"BLK3_RDATA3", 0x84, 32, [
      Field<"RD_ADC1_TP_LOW", 0, 7, ReadWrite>,
      Field<"RD_ADC1_TP_HIGH", 7, 9, ReadWrite>,
      Field<"RD_ADC2_TP_LOW", 16, 7, ReadWrite>,
      Field<"RD_ADC2_TP_HIGH", 23, 9, ReadWrite>,
    ], "">,
    Register<"BLK3_RDATA4", 0x88, 32, [
      Field<"RD_SECURE_VERSION", 0, 32, Read>,
    ], "">,
    Register<"BLK3_RDATA5", 0x8c, 32, [
      Field<"RESERVED_3_160", 0, 24, Read>,
      Field<"RD_MAC_VERSION", 24, 8, Read>,
    ], "">,
    Register<"BLK3_RDATA6", 0x90, 32, [
      Field<"RD_BLK3_RESERVED_6", 0, 32, Read>,
    ], "">,
    Register<"BLK3_RDATA7", 0x94, 32, [
      Field<"RD_BLK3_RESERVED_7", 0, 32, Read>,
    ], "">,
    Register<"BLK1_WDATA0", 0x98, 32, [
      Field<"BLK1_DIN0", 0, 32, ReadWrite>,
    ], "">,
    Register<"BLK1_WDATA1", 0x9c, 32, [
      Field<"BLK1_DIN1", 0, 32, ReadWrite>,
    ], "">,
    Register<"BLK1_WDATA2", 0xa0, 32, [
      Field<"BLK1_DIN2", 0, 32, ReadWrite>,
    ], "">,
    Register<"BLK1_WDATA3", 0xa4, 32, [
      Field<"BLK1_DIN3", 0, 32, ReadWrite>,
    ], "">,
    Register<"BLK1_WDATA4", 0xa8, 32, [
      Field<"BLK1_DIN4", 0, 32, ReadWrite>,
    ], "">,
    Register<"BLK1_WDATA5", 0xac, 32, [
      Field<"BLK1_DIN5", 0, 32, ReadWrite>,
    ], "">,
    Register<"BLK1_WDATA6", 0xb0, 32, [
      Field<"BLK1_DIN6", 0, 32, ReadWrite>,
    ], "">,
    Register<"BLK1_WDATA7", 0xb4, 32, [
      Field<"BLK1_DIN7", 0, 32, ReadWrite>,
    ], "">,
    Register<"BLK2_WDATA0", 0xb8, 32, [
      Field<"BLK2_DIN0", 0, 32, ReadWrite>,
    ], "">,
    Register<"BLK2_WDATA1", 0xbc, 32, [
      Field<"BLK2_DIN1", 0, 32, ReadWrite>,
    ], "">,
    Register<"BLK2_WDATA2", 0xc0, 32, [
      Field<"BLK2_DIN2", 0, 32, ReadWrite>,
    ], "">,
    Register<"BLK2_WDATA3", 0xc4, 32, [
      Field<"BLK2_DIN3", 0, 32, ReadWrite>,
    ], "">,
    Register<"BLK2_WDATA4", 0xc8, 32, [
      Field<"BLK2_DIN4", 0, 32, ReadWrite>,
    ], "">,
    Register<"BLK2_WDATA5", 0xcc, 32, [
      Field<"BLK2_DIN5", 0, 32, ReadWrite>,
    ], "">,
    Register<"BLK2_WDATA6", 0xd0, 32, [
      Field<"BLK2_DIN6", 0, 32, ReadWrite>,
    ], "">,
    Register<"BLK2_WDATA7", 0xd4, 32, [
      Field<"BLK2_DIN7", 0, 32, ReadWrite>,
    ], "">,
    Register<"BLK3_WDATA0", 0xd8, 32, [
      Field<"BLK3_DIN0", 0, 32, ReadWrite>,
    ], "">,
    Register<"BLK3_WDATA1", 0xdc, 32, [
      Field<"BLK3_DIN1", 0, 32, ReadWrite>,
    ], "">,
    Register<"BLK3_WDATA2", 0xe0, 32, [
      Field<"BLK3_DIN2", 0, 32, ReadWrite>,
    ], "">,
    Register<"BLK3_WDATA3", 0xe4, 32, [
      Field<"ADC1_TP_LOW", 0, 7, ReadWrite>,
      Field<"ADC1_TP_HIGH", 7, 9, ReadWrite>,
      Field<"ADC2_TP_LOW", 16, 7, ReadWrite>,
      Field<"ADC2_TP_HIGH", 23, 9, ReadWrite>,
    ], "">,
    Register<"BLK3_WDATA4", 0xe8, 32, [
      Field<"SECURE_VERSION", 0, 32, Read>,
    ], "">,
    Register<"BLK3_WDATA5", 0xec, 32, [
      Field<"BLK3_DIN5", 0, 32, ReadWrite>,
    ], "">,
    Register<"BLK3_WDATA6", 0xf0, 32, [
      Field<"BLK3_DIN6", 0, 32, ReadWrite>,
    ], "">,
    Register<"BLK3_WDATA7", 0xf4, 32, [
      Field<"BLK3_DIN7", 0, 32, ReadWrite>,
    ], "">,
    Register<"CLK", 0xf8, 32, [
      Field<"SEL0", 0, 8, ReadWrite>,
      Field<"SEL1", 8, 8, ReadWrite>,
      Field<"EN", 16, 1, ReadWrite>,
    ], "">,
    Register<"CONF", 0xfc, 32, [
      Field<"OP_CODE", 0, 16, ReadWrite>,
      Field<"FORCE_NO_WR_RD_DIS", 16, 1, ReadWrite>,
    ], "">,
    Register<"STATUS", 0x100, 32, [
      Field<"DEBUG", 0, 32, Read>,
    ], "">,
    Register<"CMD", 0x104, 32, [
      Field<"READ_CMD", 0, 1, ReadWrite>,
      Field<"PGM_CMD", 1, 1, ReadWrite>,
    ], "">,
    Register<"INT_RAW", 0x108, 32, [
      Field<"READ_DONE_INT_RAW", 0, 1, Read>,
      Field<"PGM_DONE_INT_RAW", 1, 1, Read>,
    ], "">,
    Register<"INT_ST", 0x10c, 32, [
      Field<"READ_DONE_INT_ST", 0, 1, Read>,
      Field<"PGM_DONE_INT_ST", 1, 1, Read>,
    ], "">,
    Register<"INT_ENA", 0x110, 32, [
      Field<"READ_DONE_INT_ENA", 0, 1, ReadWrite>,
      Field<"PGM_DONE_INT_ENA", 1, 1, ReadWrite>,
    ], "">,
    Register<"INT_CLR", 0x114, 32, [
      Field<"READ_DONE_INT_CLR", 0, 1, Write>,
      Field<"PGM_DONE_INT_CLR", 1, 1, Write>,
    ], "">,
    Register<"DAC_CONF", 0x118, 32, [
      Field<"DAC_CLK_DIV", 0, 8, ReadWrite>,
      Field<"DAC_CLK_PAD_SEL", 8, 1, ReadWrite>,
    ], "">,
    Register<"DEC_STATUS", 0x11c, 32, [
      Field<"DEC_WARNINGS", 0, 12, Read>,
    ], "">,
    Register<"DATE", 0x1fc, 32, [
      Field<"DATE", 0, 32, ReadWrite>,
    ], "">,
  ];
}

class EFUSEInstance<string Name, int Base> : PeripheralInstance<Name, Base, EFUSEPeripheral>;
def EFUSE : EFUSEInstance<"EFUSE", 0x3ff5a000>;

#endif // _PERIPHERALS_EFUSE_TD
