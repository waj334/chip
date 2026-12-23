#ifndef _PERIPHERALS_DPORT_TD
#define _PERIPHERALS_DPORT_TD

include "base.td"

def DPORTPeripheral : PeripheralType<"DPORT", "DPORT Peripheral"> {
  let accessWidth = 32;
  let registers = [
    Register<"PRO_BOOT_REMAP_CTRL", 0x0, 32, [
      Field<"PRO_BOOT_REMAP", 0, 1, ReadWrite>,
    ], "">,
    Register<"APP_BOOT_REMAP_CTRL", 0x4, 32, [
      Field<"APP_BOOT_REMAP", 0, 1, ReadWrite>,
    ], "">,
    Register<"ACCESS_CHECK", 0x8, 32, [
      Field<"PRO", 0, 1, Read>,
      Field<"APP", 8, 1, Read>,
    ], "">,
    Register<"PRO_DPORT_APB_MASK0", 0xc, 32, [
      Field<"PRODPORT_APB_MASK0", 0, 32, ReadWrite>,
    ], "">,
    Register<"PRO_DPORT_APB_MASK1", 0x10, 32, [
      Field<"PRODPORT_APB_MASK1", 0, 32, ReadWrite>,
    ], "">,
    Register<"APP_DPORT_APB_MASK0", 0x14, 32, [
      Field<"APPDPORT_APB_MASK0", 0, 32, ReadWrite>,
    ], "">,
    Register<"APP_DPORT_APB_MASK1", 0x18, 32, [
      Field<"APPDPORT_APB_MASK1", 0, 32, ReadWrite>,
    ], "">,
    Register<"PERI_CLK_EN", 0x1c, 32, [
      Field<"PERI_CLK_EN", 0, 32, ReadWrite>,
    ], "">,
    Register<"PERI_RST_EN", 0x20, 32, [
      Field<"PERI_RST_EN", 0, 32, ReadWrite>,
    ], "">,
    Register<"WIFI_BB_CFG", 0x24, 32, [
      Field<"WIFI_BB_CFG", 0, 32, ReadWrite>,
    ], "">,
    Register<"WIFI_BB_CFG_2", 0x28, 32, [
      Field<"WIFI_BB_CFG_2", 0, 32, ReadWrite>,
    ], "">,
    Register<"APPCPU_CTRL_A", 0x2c, 32, [
      Field<"APPCPU_RESETTING", 0, 1, ReadWrite>,
    ], "">,
    Register<"APPCPU_CTRL_B", 0x30, 32, [
      Field<"APPCPU_CLKGATE_EN", 0, 1, ReadWrite>,
    ], "">,
    Register<"APPCPU_CTRL_C", 0x34, 32, [
      Field<"APPCPU_RUNSTALL", 0, 1, ReadWrite>,
    ], "">,
    Register<"APPCPU_CTRL_D", 0x38, 32, [
      Field<"APPCPU_BOOT_ADDR", 0, 32, ReadWrite>,
    ], "">,
    Register<"CPU_PER_CONF", 0x3c, 32, [
      Field<"CPUPERIOD_SEL", 0, 2, ReadWrite>,
      Field<"LOWSPEED_CLK_SEL", 2, 1, ReadWrite>,
      Field<"FAST_CLK_RTC_SEL", 3, 1, ReadWrite>,
    ], "">,
    Register<"PRO_CACHE_CTRL", 0x40, 32, [
      Field<"PRO_CACHE_MODE", 2, 1, ReadWrite>,
      Field<"PRO_CACHE_ENABLE", 3, 1, ReadWrite>,
      Field<"PRO_CACHE_FLUSH_ENA", 4, 1, ReadWrite>,
      Field<"PRO_CACHE_FLUSH_DONE", 5, 1, Read>,
      Field<"PRO_CACHE_LOCK_0_EN", 6, 1, ReadWrite>,
      Field<"PRO_CACHE_LOCK_1_EN", 7, 1, ReadWrite>,
      Field<"PRO_CACHE_LOCK_2_EN", 8, 1, ReadWrite>,
      Field<"PRO_CACHE_LOCK_3_EN", 9, 1, ReadWrite>,
      Field<"PRO_SINGLE_IRAM_ENA", 10, 1, ReadWrite>,
      Field<"PRO_DRAM_SPLIT", 11, 1, ReadWrite>,
      Field<"PRO_AHB_SPI_REQ", 12, 1, Read>,
      Field<"PRO_SLAVE_REQ", 13, 1, Read>,
      Field<"AHB_SPI_REQ", 14, 1, Read>,
      Field<"SLAVE_REQ", 15, 1, Read>,
      Field<"PRO_DRAM_HL", 16, 1, ReadWrite>,
    ], "">,
    Register<"PRO_CACHE_CTRL1", 0x44, 32, [
      Field<"PRO_CACHE_MASK_IRAM0", 0, 1, ReadWrite>,
      Field<"PRO_CACHE_MASK_IRAM1", 1, 1, ReadWrite>,
      Field<"PRO_CACHE_MASK_IROM0", 2, 1, ReadWrite>,
      Field<"PRO_CACHE_MASK_DRAM1", 3, 1, ReadWrite>,
      Field<"PRO_CACHE_MASK_DROM0", 4, 1, ReadWrite>,
      Field<"PRO_CACHE_MASK_OPSDRAM", 5, 1, ReadWrite>,
      Field<"PRO_CMMU_SRAM_PAGE_MODE", 6, 3, ReadWrite>,
      Field<"PRO_CMMU_FLASH_PAGE_MODE", 9, 2, ReadWrite>,
      Field<"PRO_CMMU_FORCE_ON", 11, 1, ReadWrite>,
      Field<"PRO_CMMU_PD", 12, 1, ReadWrite>,
      Field<"PRO_CACHE_MMU_IA_CLR", 13, 1, ReadWrite>,
    ], "">,
    Register<"PRO_CACHE_LOCK_0_ADDR", 0x48, 32, [
      Field<"PRE", 0, 14, ReadWrite>,
      Field<"MIN", 14, 4, ReadWrite>,
      Field<"MAX", 18, 4, ReadWrite>,
    ], "">,
    Register<"PRO_CACHE_LOCK_1_ADDR", 0x4c, 32, [
      Field<"PRE", 0, 14, ReadWrite>,
      Field<"MIN", 14, 4, ReadWrite>,
      Field<"MAX", 18, 4, ReadWrite>,
    ], "">,
    Register<"PRO_CACHE_LOCK_2_ADDR", 0x50, 32, [
      Field<"PRE", 0, 14, ReadWrite>,
      Field<"MIN", 14, 4, ReadWrite>,
      Field<"MAX", 18, 4, ReadWrite>,
    ], "">,
    Register<"PRO_CACHE_LOCK_3_ADDR", 0x54, 32, [
      Field<"PRE", 0, 14, ReadWrite>,
      Field<"MIN", 14, 4, ReadWrite>,
      Field<"MAX", 18, 4, ReadWrite>,
    ], "">,
    Register<"APP_CACHE_CTRL", 0x58, 32, [
      Field<"APP_CACHE_MODE", 2, 1, ReadWrite>,
      Field<"APP_CACHE_ENABLE", 3, 1, ReadWrite>,
      Field<"APP_CACHE_FLUSH_ENA", 4, 1, ReadWrite>,
      Field<"APP_CACHE_FLUSH_DONE", 5, 1, Read>,
      Field<"APP_CACHE_LOCK_0_EN", 6, 1, ReadWrite>,
      Field<"APP_CACHE_LOCK_1_EN", 7, 1, ReadWrite>,
      Field<"APP_CACHE_LOCK_2_EN", 8, 1, ReadWrite>,
      Field<"APP_CACHE_LOCK_3_EN", 9, 1, ReadWrite>,
      Field<"APP_SINGLE_IRAM_ENA", 10, 1, ReadWrite>,
      Field<"APP_DRAM_SPLIT", 11, 1, ReadWrite>,
      Field<"APP_AHB_SPI_REQ", 12, 1, Read>,
      Field<"APP_SLAVE_REQ", 13, 1, Read>,
      Field<"APP_DRAM_HL", 14, 1, ReadWrite>,
    ], "">,
    Register<"APP_CACHE_CTRL1", 0x5c, 32, [
      Field<"APP_CACHE_MASK_IRAM0", 0, 1, ReadWrite>,
      Field<"APP_CACHE_MASK_IRAM1", 1, 1, ReadWrite>,
      Field<"APP_CACHE_MASK_IROM0", 2, 1, ReadWrite>,
      Field<"APP_CACHE_MASK_DRAM1", 3, 1, ReadWrite>,
      Field<"APP_CACHE_MASK_DROM0", 4, 1, ReadWrite>,
      Field<"APP_CACHE_MASK_OPSDRAM", 5, 1, ReadWrite>,
      Field<"APP_CMMU_SRAM_PAGE_MODE", 6, 3, ReadWrite>,
      Field<"APP_CMMU_FLASH_PAGE_MODE", 9, 2, ReadWrite>,
      Field<"APP_CMMU_FORCE_ON", 11, 1, ReadWrite>,
      Field<"APP_CMMU_PD", 12, 1, ReadWrite>,
      Field<"APP_CACHE_MMU_IA_CLR", 13, 1, ReadWrite>,
    ], "">,
    Register<"APP_CACHE_LOCK_0_ADDR", 0x60, 32, [
      Field<"PRE", 0, 14, ReadWrite>,
      Field<"MIN", 14, 4, ReadWrite>,
      Field<"MAX", 18, 4, ReadWrite>,
    ], "">,
    Register<"APP_CACHE_LOCK_1_ADDR", 0x64, 32, [
      Field<"PRE", 0, 14, ReadWrite>,
      Field<"MIN", 14, 4, ReadWrite>,
      Field<"MAX", 18, 4, ReadWrite>,
    ], "">,
    Register<"APP_CACHE_LOCK_2_ADDR", 0x68, 32, [
      Field<"PRE", 0, 14, ReadWrite>,
      Field<"MIN", 14, 4, ReadWrite>,
      Field<"MAX", 18, 4, ReadWrite>,
    ], "">,
    Register<"APP_CACHE_LOCK_3_ADDR", 0x6c, 32, [
      Field<"PRE", 0, 14, ReadWrite>,
      Field<"MIN", 14, 4, ReadWrite>,
      Field<"MAX", 18, 4, ReadWrite>,
    ], "">,
    Register<"TRACEMEM_MUX_MODE", 0x70, 32, [
      Field<"TRACEMEM_MUX_MODE", 0, 2, ReadWrite>,
    ], "">,
    Register<"PRO_TRACEMEM_ENA", 0x74, 32, [
      Field<"PRO_TRACEMEM_ENA", 0, 1, ReadWrite>,
    ], "">,
    Register<"APP_TRACEMEM_ENA", 0x78, 32, [
      Field<"APP_TRACEMEM_ENA", 0, 1, ReadWrite>,
    ], "">,
    Register<"CACHE_MUX_MODE", 0x7c, 32, [
      Field<"CACHE_MUX_MODE", 0, 2, ReadWrite>,
    ], "">,
    Register<"IMMU_PAGE_MODE", 0x80, 32, [
      Field<"INTERNAL_SRAM_IMMU_ENA", 0, 1, ReadWrite>,
      Field<"IMMU_PAGE_MODE", 1, 2, ReadWrite>,
    ], "">,
    Register<"DMMU_PAGE_MODE", 0x84, 32, [
      Field<"INTERNAL_SRAM_DMMU_ENA", 0, 1, ReadWrite>,
      Field<"DMMU_PAGE_MODE", 1, 2, ReadWrite>,
    ], "">,
    Register<"ROM_MPU_ENA", 0x88, 32, [
      Field<"SHARE_ROM_MPU_ENA", 0, 1, ReadWrite>,
      Field<"PRO_ROM_MPU_ENA", 1, 1, ReadWrite>,
      Field<"APP_ROM_MPU_ENA", 2, 1, ReadWrite>,
    ], "">,
    Register<"MEM_PD_MASK", 0x8c, 32, [
      Field<"LSLP_MEM_PD_MASK", 0, 1, ReadWrite>,
    ], "">,
    Register<"ROM_PD_CTRL", 0x90, 32, [
      Field<"PRO_ROM_PD", 0, 1, ReadWrite>,
      Field<"APP_ROM_PD", 1, 1, ReadWrite>,
      Field<"SHARE_ROM_PD", 2, 6, ReadWrite>,
    ], "">,
    Register<"ROM_FO_CTRL", 0x94, 32, [
      Field<"PRO_ROM_FO", 0, 1, ReadWrite>,
      Field<"APP_ROM_FO", 1, 1, ReadWrite>,
      Field<"SHARE_ROM_FO", 2, 6, ReadWrite>,
    ], "">,
    Register<"SRAM_PD_CTRL_0", 0x98, 32, [
      Field<"SRAM_PD_0", 0, 32, ReadWrite>,
    ], "">,
    Register<"SRAM_PD_CTRL_1", 0x9c, 32, [
      Field<"SRAM_PD_1", 0, 1, ReadWrite>,
    ], "">,
    Register<"SRAM_FO_CTRL_0", 0xa0, 32, [
      Field<"SRAM_FO_0", 0, 32, ReadWrite>,
    ], "">,
    Register<"SRAM_FO_CTRL_1", 0xa4, 32, [
      Field<"SRAM_FO_1", 0, 1, ReadWrite>,
    ], "">,
    Register<"IRAM_DRAM_AHB_SEL", 0xa8, 32, [
      Field<"MASK_PRO_IRAM", 0, 1, ReadWrite>,
      Field<"MASK_APP_IRAM", 1, 1, ReadWrite>,
      Field<"MASK_PRO_DRAM", 2, 1, ReadWrite>,
      Field<"MASK_APP_DRAM", 3, 1, ReadWrite>,
      Field<"MASK_AHB", 4, 1, ReadWrite>,
      Field<"MAC_DUMP_MODE", 5, 2, ReadWrite>,
    ], "">,
    Register<"TAG_FO_CTRL", 0xac, 32, [
      Field<"PRO_CACHE_TAG_FORCE_ON", 0, 1, ReadWrite>,
      Field<"PRO_CACHE_TAG_PD", 1, 1, ReadWrite>,
      Field<"APP_CACHE_TAG_FORCE_ON", 8, 1, ReadWrite>,
      Field<"APP_CACHE_TAG_PD", 9, 1, ReadWrite>,
    ], "">,
    Register<"AHB_LITE_MASK", 0xb0, 32, [
      Field<"PRO", 0, 1, ReadWrite>,
      Field<"APP", 4, 1, ReadWrite>,
      Field<"SDIO", 8, 1, ReadWrite>,
      Field<"PRODPORT", 9, 1, ReadWrite>,
      Field<"APPDPORT", 10, 1, ReadWrite>,
      Field<"AHB_LITE_SDHOST_PID", 11, 3, ReadWrite>,
    ], "">,
    Register<"AHB_MPU_TABLE_0", 0xb4, 32, [
      Field<"AHB_ACCESS_GRANT_0", 0, 32, ReadWrite>,
    ], "">,
    Register<"AHB_MPU_TABLE_1", 0xb8, 32, [
      Field<"AHB_ACCESS_GRANT_1", 0, 9, ReadWrite>,
    ], "">,
    Register<"HOST_INF_SEL", 0xbc, 32, [
      Field<"PERI_IO_SWAP", 0, 8, ReadWrite>,
      Field<"LINK_DEVICE_SEL", 8, 8, ReadWrite>,
    ], "">,
    Register<"PERIP_CLK_EN", 0xc0, 32, [
      Field<"TIMERS_CLK_EN", 0, 1, ReadWrite>,
      Field<"SPI01_CLK_EN", 1, 1, ReadWrite>,
      Field<"UART_CLK_EN", 2, 1, ReadWrite>,
      Field<"WDG_CLK_EN", 3, 1, ReadWrite>,
      Field<"I2S0_CLK_EN", 4, 1, ReadWrite>,
      Field<"UART1_CLK_EN", 5, 1, ReadWrite>,
      Field<"SPI2_CLK_EN", 6, 1, ReadWrite>,
      Field<"I2C0_EXT0_CLK_EN", 7, 1, ReadWrite>,
      Field<"UHCI0_CLK_EN", 8, 1, ReadWrite>,
      Field<"RMT_CLK_EN", 9, 1, ReadWrite>,
      Field<"PCNT_CLK_EN", 10, 1, ReadWrite>,
      Field<"LEDC_CLK_EN", 11, 1, ReadWrite>,
      Field<"UHCI1_CLK_EN", 12, 1, ReadWrite>,
      Field<"TIMERGROUP_CLK_EN", 13, 1, ReadWrite>,
      Field<"EFUSE_CLK_EN", 14, 1, ReadWrite>,
      Field<"TIMERGROUP1_CLK_EN", 15, 1, ReadWrite>,
      Field<"SPI3_CLK_EN", 16, 1, ReadWrite>,
      Field<"PWM0_CLK_EN", 17, 1, ReadWrite>,
      Field<"I2C_EXT1_CLK_EN", 18, 1, ReadWrite>,
      Field<"TWAI_CLK_EN", 19, 1, ReadWrite>,
      Field<"PWM1_CLK_EN", 20, 1, ReadWrite>,
      Field<"I2S1_CLK_EN", 21, 1, ReadWrite>,
      Field<"SPI_DMA_CLK_EN", 22, 1, ReadWrite>,
      Field<"UART2_CLK_EN", 23, 1, ReadWrite>,
      Field<"UART_MEM_CLK_EN", 24, 1, ReadWrite>,
      Field<"PWM2_CLK_EN", 25, 1, ReadWrite>,
      Field<"PWM3_CLK_EN", 26, 1, ReadWrite>,
    ], "">,
    Register<"PERIP_RST_EN", 0xc4, 32, [
      Field<"TIMERS_RST", 0, 1, ReadWrite>,
      Field<"SPI01_RST", 1, 1, ReadWrite>,
      Field<"UART_RST", 2, 1, ReadWrite>,
      Field<"WDG_RST", 3, 1, ReadWrite>,
      Field<"I2S0_RST", 4, 1, ReadWrite>,
      Field<"UART1_RST", 5, 1, ReadWrite>,
      Field<"SPI2_RST", 6, 1, ReadWrite>,
      Field<"I2C0_EXT0_RST", 7, 1, ReadWrite>,
      Field<"UHCI0_RST", 8, 1, ReadWrite>,
      Field<"RMT_RST", 9, 1, ReadWrite>,
      Field<"PCNT_RST", 10, 1, ReadWrite>,
      Field<"LEDC_RST", 11, 1, ReadWrite>,
      Field<"UHCI1_RST", 12, 1, ReadWrite>,
      Field<"TIMERGROUP_RST", 13, 1, ReadWrite>,
      Field<"EFUSE_RST", 14, 1, ReadWrite>,
      Field<"TIMERGROUP1_RST", 15, 1, ReadWrite>,
      Field<"SPI3_RST", 16, 1, ReadWrite>,
      Field<"PWM0_RST", 17, 1, ReadWrite>,
      Field<"I2C_EXT1_RST", 18, 1, ReadWrite>,
      Field<"TWAI_RST", 19, 1, ReadWrite>,
      Field<"PWM1_RST", 20, 1, ReadWrite>,
      Field<"I2S1_RST", 21, 1, ReadWrite>,
      Field<"SPI_DMA_RST", 22, 1, ReadWrite>,
      Field<"UART2_RST", 23, 1, ReadWrite>,
      Field<"UART_MEM_RST", 24, 1, ReadWrite>,
      Field<"PWM2_RST", 25, 1, ReadWrite>,
      Field<"PWM3_RST", 26, 1, ReadWrite>,
    ], "">,
    Register<"SLAVE_SPI_CONFIG", 0xc8, 32, [
      Field<"SLAVE_SPI_MASK_PRO", 0, 1, ReadWrite>,
      Field<"SLAVE_SPI_MASK_APP", 4, 1, ReadWrite>,
      Field<"SPI_ENCRYPT_ENABLE", 8, 1, ReadWrite>,
      Field<"SPI_DECRYPT_ENABLE", 12, 1, ReadWrite>,
    ], "">,
    Register<"WIFI_CLK_EN", 0xcc, 32, [
      Field<"WIFI_CLK_EN", 0, 32, ReadWrite>,
      Field<"WIFI_CLK_WIFI_EN", 0, 3, ReadWrite>,
      Field<"WIFI_CLK_WIFI_BT_COMMON", 0, 6, ReadWrite>,
      Field<"WIFI_CLK_BT_EN", 11, 3, ReadWrite>,
    ], "">,
    Register<"CORE_RST_EN", 0xd0, 32, [
      Field<"CORE_RST", 0, 8, ReadWrite>,
    ], "">,
    Register<"BT_LPCK_DIV_INT", 0xd4, 32, [
      Field<"BT_LPCK_DIV_NUM", 0, 12, ReadWrite>,
      Field<"BTEXTWAKEUP_REQ", 12, 1, ReadWrite>,
    ], "">,
    Register<"BT_LPCK_DIV_FRAC", 0xd8, 32, [
      Field<"BT_LPCK_DIV_B", 0, 12, ReadWrite>,
      Field<"BT_LPCK_DIV_A", 12, 12, ReadWrite>,
      Field<"LPCLK_SEL_RTC_SLOW", 24, 1, ReadWrite>,
      Field<"LPCLK_SEL_8M", 25, 1, ReadWrite>,
      Field<"LPCLK_SEL_XTAL", 26, 1, ReadWrite>,
      Field<"LPCLK_SEL_XTAL32K", 27, 1, ReadWrite>,
    ], "">,
    Register<"CPU_INTR_FROM_CPU_0", 0xdc, 32, [
      Field<"CPU_INTR_FROM_CPU_0", 0, 1, ReadWrite>,
    ], "">,
    Register<"CPU_INTR_FROM_CPU_1", 0xe0, 32, [
      Field<"CPU_INTR_FROM_CPU_1", 0, 1, ReadWrite>,
    ], "">,
    Register<"CPU_INTR_FROM_CPU_2", 0xe4, 32, [
      Field<"CPU_INTR_FROM_CPU_2", 0, 1, ReadWrite>,
    ], "">,
    Register<"CPU_INTR_FROM_CPU_3", 0xe8, 32, [
      Field<"CPU_INTR_FROM_CPU_3", 0, 1, ReadWrite>,
    ], "">,
    Register<"PRO_INTR_STATUS_0", 0xec, 32, [
      Field<"PRO_INTR_STATUS_0", 0, 32, Read>,
    ], "">,
    Register<"PRO_INTR_STATUS_1", 0xf0, 32, [
      Field<"PRO_INTR_STATUS_1", 0, 32, Read>,
    ], "">,
    Register<"PRO_INTR_STATUS_2", 0xf4, 32, [
      Field<"PRO_INTR_STATUS_2", 0, 32, Read>,
    ], "">,
    Register<"APP_INTR_STATUS_0", 0xf8, 32, [
      Field<"APP_INTR_STATUS_0", 0, 32, Read>,
    ], "">,
    Register<"APP_INTR_STATUS_1", 0xfc, 32, [
      Field<"APP_INTR_STATUS_1", 0, 32, Read>,
    ], "">,
    Register<"APP_INTR_STATUS_2", 0x100, 32, [
      Field<"APP_INTR_STATUS_2", 0, 32, Read>,
    ], "">,
    Register<"PRO_MAC_INTR_MAP", 0x104, 32, [
      Field<"PRO_MAC_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_MAC_NMI_MAP", 0x108, 32, [
      Field<"PRO_MAC_NMI_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_BB_INT_MAP", 0x10c, 32, [
      Field<"PRO_BB_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_BT_MAC_INT_MAP", 0x110, 32, [
      Field<"PRO_BT_MAC_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_BT_BB_INT_MAP", 0x114, 32, [
      Field<"PRO_BT_BB_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_BT_BB_NMI_MAP", 0x118, 32, [
      Field<"PRO_BT_BB_NMI_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_RWBT_IRQ_MAP", 0x11c, 32, [
      Field<"PRO_RWBT_IRQ_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_RWBLE_IRQ_MAP", 0x120, 32, [
      Field<"PRO_RWBLE_IRQ_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_RWBT_NMI_MAP", 0x124, 32, [
      Field<"PRO_RWBT_NMI_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_RWBLE_NMI_MAP", 0x128, 32, [
      Field<"PRO_RWBLE_NMI_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_SLC0_INTR_MAP", 0x12c, 32, [
      Field<"PRO_SLC0_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_SLC1_INTR_MAP", 0x130, 32, [
      Field<"PRO_SLC1_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_UHCI0_INTR_MAP", 0x134, 32, [
      Field<"PRO_UHCI0_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_UHCI1_INTR_MAP", 0x138, 32, [
      Field<"PRO_UHCI1_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_TG_T0_LEVEL_INT_MAP", 0x13c, 32, [
      Field<"PRO_TG_T0_LEVEL_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_TG_T1_LEVEL_INT_MAP", 0x140, 32, [
      Field<"PRO_TG_T1_LEVEL_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_TG_WDT_LEVEL_INT_MAP", 0x144, 32, [
      Field<"PRO_TG_WDT_LEVEL_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_TG_LACT_LEVEL_INT_MAP", 0x148, 32, [
      Field<"PRO_TG_LACT_LEVEL_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_TG1_T0_LEVEL_INT_MAP", 0x14c, 32, [
      Field<"PRO_TG1_T0_LEVEL_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_TG1_T1_LEVEL_INT_MAP", 0x150, 32, [
      Field<"PRO_TG1_T1_LEVEL_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_TG1_WDT_LEVEL_INT_MAP", 0x154, 32, [
      Field<"PRO_TG1_WDT_LEVEL_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_TG1_LACT_LEVEL_INT_MAP", 0x158, 32, [
      Field<"PRO_TG1_LACT_LEVEL_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_GPIO_INTERRUPT_MAP", 0x15c, 32, [
      Field<"PRO_GPIO_INTERRUPT_PRO_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_GPIO_INTERRUPT_NMI_MAP", 0x160, 32, [
      Field<"PRO_GPIO_INTERRUPT_PRO_NMI_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_CPU_INTR_FROM_CPU_0_MAP", 0x164, 32, [
      Field<"PRO_CPU_INTR_FROM_CPU_0_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_CPU_INTR_FROM_CPU_1_MAP", 0x168, 32, [
      Field<"PRO_CPU_INTR_FROM_CPU_1_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_CPU_INTR_FROM_CPU_2_MAP", 0x16c, 32, [
      Field<"PRO_CPU_INTR_FROM_CPU_2_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_CPU_INTR_FROM_CPU_3_MAP", 0x170, 32, [
      Field<"PRO_CPU_INTR_FROM_CPU_3_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_SPI_INTR_0_MAP", 0x174, 32, [
      Field<"PRO_SPI_INTR_0_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_SPI_INTR_1_MAP", 0x178, 32, [
      Field<"PRO_SPI_INTR_1_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_SPI_INTR_2_MAP", 0x17c, 32, [
      Field<"PRO_SPI_INTR_2_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_SPI_INTR_3_MAP", 0x180, 32, [
      Field<"PRO_SPI_INTR_3_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_I2S0_INT_MAP", 0x184, 32, [
      Field<"PRO_I2S0_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_I2S1_INT_MAP", 0x188, 32, [
      Field<"PRO_I2S1_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_UART_INTR_MAP", 0x18c, 32, [
      Field<"PRO_UART_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_UART1_INTR_MAP", 0x190, 32, [
      Field<"PRO_UART1_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_UART2_INTR_MAP", 0x194, 32, [
      Field<"PRO_UART2_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_SDIO_HOST_INTERRUPT_MAP", 0x198, 32, [
      Field<"PRO_SDIO_HOST_INTERRUPT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_EMAC_INT_MAP", 0x19c, 32, [
      Field<"PRO_EMAC_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_PWM0_INTR_MAP", 0x1a0, 32, [
      Field<"PRO_PWM0_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_PWM1_INTR_MAP", 0x1a4, 32, [
      Field<"PRO_PWM1_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_PWM2_INTR_MAP", 0x1a8, 32, [
      Field<"PRO_PWM2_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_PWM3_INTR_MAP", 0x1ac, 32, [
      Field<"PRO_PWM3_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_LEDC_INT_MAP", 0x1b0, 32, [
      Field<"PRO_LEDC_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_EFUSE_INT_MAP", 0x1b4, 32, [
      Field<"PRO_EFUSE_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_CAN_INT_MAP", 0x1b8, 32, [
      Field<"PRO_CAN_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_RTC_CORE_INTR_MAP", 0x1bc, 32, [
      Field<"PRO_RTC_CORE_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_RMT_INTR_MAP", 0x1c0, 32, [
      Field<"PRO_RMT_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_PCNT_INTR_MAP", 0x1c4, 32, [
      Field<"PRO_PCNT_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_I2C_EXT0_INTR_MAP", 0x1c8, 32, [
      Field<"PRO_I2C_EXT0_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_I2C_EXT1_INTR_MAP", 0x1cc, 32, [
      Field<"PRO_I2C_EXT1_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_RSA_INTR_MAP", 0x1d0, 32, [
      Field<"PRO_RSA_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_SPI1_DMA_INT_MAP", 0x1d4, 32, [
      Field<"PRO_SPI1_DMA_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_SPI2_DMA_INT_MAP", 0x1d8, 32, [
      Field<"PRO_SPI2_DMA_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_SPI3_DMA_INT_MAP", 0x1dc, 32, [
      Field<"PRO_SPI3_DMA_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_WDG_INT_MAP", 0x1e0, 32, [
      Field<"PRO_WDG_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_TIMER_INT1_MAP", 0x1e4, 32, [
      Field<"PRO_TIMER_INT1_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_TIMER_INT2_MAP", 0x1e8, 32, [
      Field<"PRO_TIMER_INT2_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_TG_T0_EDGE_INT_MAP", 0x1ec, 32, [
      Field<"PRO_TG_T0_EDGE_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_TG_T1_EDGE_INT_MAP", 0x1f0, 32, [
      Field<"PRO_TG_T1_EDGE_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_TG_WDT_EDGE_INT_MAP", 0x1f4, 32, [
      Field<"PRO_TG_WDT_EDGE_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_TG_LACT_EDGE_INT_MAP", 0x1f8, 32, [
      Field<"PRO_TG_LACT_EDGE_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_TG1_T0_EDGE_INT_MAP", 0x1fc, 32, [
      Field<"PRO_TG1_T0_EDGE_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_TG1_T1_EDGE_INT_MAP", 0x200, 32, [
      Field<"PRO_TG1_T1_EDGE_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_TG1_WDT_EDGE_INT_MAP", 0x204, 32, [
      Field<"PRO_TG1_WDT_EDGE_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_TG1_LACT_EDGE_INT_MAP", 0x208, 32, [
      Field<"PRO_TG1_LACT_EDGE_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_MMU_IA_INT_MAP", 0x20c, 32, [
      Field<"PRO_MMU_IA_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_MPU_IA_INT_MAP", 0x210, 32, [
      Field<"PRO_MPU_IA_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"PRO_CACHE_IA_INT_MAP", 0x214, 32, [
      Field<"PRO_CACHE_IA_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_MAC_INTR_MAP", 0x218, 32, [
      Field<"APP_MAC_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_MAC_NMI_MAP", 0x21c, 32, [
      Field<"APP_MAC_NMI_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_BB_INT_MAP", 0x220, 32, [
      Field<"APP_BB_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_BT_MAC_INT_MAP", 0x224, 32, [
      Field<"APP_BT_MAC_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_BT_BB_INT_MAP", 0x228, 32, [
      Field<"APP_BT_BB_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_BT_BB_NMI_MAP", 0x22c, 32, [
      Field<"APP_BT_BB_NMI_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_RWBT_IRQ_MAP", 0x230, 32, [
      Field<"APP_RWBT_IRQ_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_RWBLE_IRQ_MAP", 0x234, 32, [
      Field<"APP_RWBLE_IRQ_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_RWBT_NMI_MAP", 0x238, 32, [
      Field<"APP_RWBT_NMI_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_RWBLE_NMI_MAP", 0x23c, 32, [
      Field<"APP_RWBLE_NMI_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_SLC0_INTR_MAP", 0x240, 32, [
      Field<"APP_SLC0_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_SLC1_INTR_MAP", 0x244, 32, [
      Field<"APP_SLC1_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_UHCI0_INTR_MAP", 0x248, 32, [
      Field<"APP_UHCI0_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_UHCI1_INTR_MAP", 0x24c, 32, [
      Field<"APP_UHCI1_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_TG_T0_LEVEL_INT_MAP", 0x250, 32, [
      Field<"APP_TG_T0_LEVEL_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_TG_T1_LEVEL_INT_MAP", 0x254, 32, [
      Field<"APP_TG_T1_LEVEL_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_TG_WDT_LEVEL_INT_MAP", 0x258, 32, [
      Field<"APP_TG_WDT_LEVEL_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_TG_LACT_LEVEL_INT_MAP", 0x25c, 32, [
      Field<"APP_TG_LACT_LEVEL_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_TG1_T0_LEVEL_INT_MAP", 0x260, 32, [
      Field<"APP_TG1_T0_LEVEL_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_TG1_T1_LEVEL_INT_MAP", 0x264, 32, [
      Field<"APP_TG1_T1_LEVEL_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_TG1_WDT_LEVEL_INT_MAP", 0x268, 32, [
      Field<"APP_TG1_WDT_LEVEL_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_TG1_LACT_LEVEL_INT_MAP", 0x26c, 32, [
      Field<"APP_TG1_LACT_LEVEL_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_GPIO_INTERRUPT_MAP", 0x270, 32, [
      Field<"APP_GPIO_INTERRUPT_APP_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_GPIO_INTERRUPT_NMI_MAP", 0x274, 32, [
      Field<"APP_GPIO_INTERRUPT_APP_NMI_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_CPU_INTR_FROM_CPU_0_MAP", 0x278, 32, [
      Field<"APP_CPU_INTR_FROM_CPU_0_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_CPU_INTR_FROM_CPU_1_MAP", 0x27c, 32, [
      Field<"APP_CPU_INTR_FROM_CPU_1_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_CPU_INTR_FROM_CPU_2_MAP", 0x280, 32, [
      Field<"APP_CPU_INTR_FROM_CPU_2_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_CPU_INTR_FROM_CPU_3_MAP", 0x284, 32, [
      Field<"APP_CPU_INTR_FROM_CPU_3_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_SPI_INTR_0_MAP", 0x288, 32, [
      Field<"APP_SPI_INTR_0_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_SPI_INTR_1_MAP", 0x28c, 32, [
      Field<"APP_SPI_INTR_1_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_SPI_INTR_2_MAP", 0x290, 32, [
      Field<"APP_SPI_INTR_2_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_SPI_INTR_3_MAP", 0x294, 32, [
      Field<"APP_SPI_INTR_3_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_I2S0_INT_MAP", 0x298, 32, [
      Field<"APP_I2S0_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_I2S1_INT_MAP", 0x29c, 32, [
      Field<"APP_I2S1_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_UART_INTR_MAP", 0x2a0, 32, [
      Field<"APP_UART_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_UART1_INTR_MAP", 0x2a4, 32, [
      Field<"APP_UART1_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_UART2_INTR_MAP", 0x2a8, 32, [
      Field<"APP_UART2_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_SDIO_HOST_INTERRUPT_MAP", 0x2ac, 32, [
      Field<"APP_SDIO_HOST_INTERRUPT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_EMAC_INT_MAP", 0x2b0, 32, [
      Field<"APP_EMAC_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_PWM0_INTR_MAP", 0x2b4, 32, [
      Field<"APP_PWM0_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_PWM1_INTR_MAP", 0x2b8, 32, [
      Field<"APP_PWM1_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_PWM2_INTR_MAP", 0x2bc, 32, [
      Field<"APP_PWM2_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_PWM3_INTR_MAP", 0x2c0, 32, [
      Field<"APP_PWM3_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_LEDC_INT_MAP", 0x2c4, 32, [
      Field<"APP_LEDC_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_EFUSE_INT_MAP", 0x2c8, 32, [
      Field<"APP_EFUSE_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_CAN_INT_MAP", 0x2cc, 32, [
      Field<"APP_CAN_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_RTC_CORE_INTR_MAP", 0x2d0, 32, [
      Field<"APP_RTC_CORE_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_RMT_INTR_MAP", 0x2d4, 32, [
      Field<"APP_RMT_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_PCNT_INTR_MAP", 0x2d8, 32, [
      Field<"APP_PCNT_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_I2C_EXT0_INTR_MAP", 0x2dc, 32, [
      Field<"APP_I2C_EXT0_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_I2C_EXT1_INTR_MAP", 0x2e0, 32, [
      Field<"APP_I2C_EXT1_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_RSA_INTR_MAP", 0x2e4, 32, [
      Field<"APP_RSA_INTR_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_SPI1_DMA_INT_MAP", 0x2e8, 32, [
      Field<"APP_SPI1_DMA_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_SPI2_DMA_INT_MAP", 0x2ec, 32, [
      Field<"APP_SPI2_DMA_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_SPI3_DMA_INT_MAP", 0x2f0, 32, [
      Field<"APP_SPI3_DMA_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_WDG_INT_MAP", 0x2f4, 32, [
      Field<"APP_WDG_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_TIMER_INT1_MAP", 0x2f8, 32, [
      Field<"APP_TIMER_INT1_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_TIMER_INT2_MAP", 0x2fc, 32, [
      Field<"APP_TIMER_INT2_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_TG_T0_EDGE_INT_MAP", 0x300, 32, [
      Field<"APP_TG_T0_EDGE_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_TG_T1_EDGE_INT_MAP", 0x304, 32, [
      Field<"APP_TG_T1_EDGE_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_TG_WDT_EDGE_INT_MAP", 0x308, 32, [
      Field<"APP_TG_WDT_EDGE_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_TG_LACT_EDGE_INT_MAP", 0x30c, 32, [
      Field<"APP_TG_LACT_EDGE_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_TG1_T0_EDGE_INT_MAP", 0x310, 32, [
      Field<"APP_TG1_T0_EDGE_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_TG1_T1_EDGE_INT_MAP", 0x314, 32, [
      Field<"APP_TG1_T1_EDGE_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_TG1_WDT_EDGE_INT_MAP", 0x318, 32, [
      Field<"APP_TG1_WDT_EDGE_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_TG1_LACT_EDGE_INT_MAP", 0x31c, 32, [
      Field<"APP_TG1_LACT_EDGE_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_MMU_IA_INT_MAP", 0x320, 32, [
      Field<"APP_MMU_IA_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_MPU_IA_INT_MAP", 0x324, 32, [
      Field<"APP_MPU_IA_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"APP_CACHE_IA_INT_MAP", 0x328, 32, [
      Field<"APP_CACHE_IA_INT_MAP", 0, 5, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_UART", 0x32c, 32, [
      Field<"UART_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_SPI1", 0x330, 32, [
      Field<"SPI1_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_SPI0", 0x334, 32, [
      Field<"SPI0_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_GPIO", 0x338, 32, [
      Field<"GPIO_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_FE2", 0x33c, 32, [
      Field<"FE2_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_FE", 0x340, 32, [
      Field<"FE_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_TIMER", 0x344, 32, [
      Field<"TIMER_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_RTC", 0x348, 32, [
      Field<"RTC_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_IO_MUX", 0x34c, 32, [
      Field<"IOMUX_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_WDG", 0x350, 32, [
      Field<"WDG_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_HINF", 0x354, 32, [
      Field<"HINF_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_UHCI1", 0x358, 32, [
      Field<"UHCI1_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_MISC", 0x35c, 32, [
      Field<"MISC_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_I2C", 0x360, 32, [
      Field<"I2C_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_I2S0", 0x364, 32, [
      Field<"I2S0_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_UART1", 0x368, 32, [
      Field<"UART1_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_BT", 0x36c, 32, [
      Field<"BT_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_BT_BUFFER", 0x370, 32, [
      Field<"BTBUFFER_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_I2C_EXT0", 0x374, 32, [
      Field<"I2CEXT0_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_UHCI0", 0x378, 32, [
      Field<"UHCI0_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_SLCHOST", 0x37c, 32, [
      Field<"SLCHOST_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_RMT", 0x380, 32, [
      Field<"RMT_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_PCNT", 0x384, 32, [
      Field<"PCNT_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_SLC", 0x388, 32, [
      Field<"SLC_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_LEDC", 0x38c, 32, [
      Field<"LEDC_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_EFUSE", 0x390, 32, [
      Field<"EFUSE_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_SPI_ENCRYPT", 0x394, 32, [
      Field<"SPI_ENCRYPY_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_BB", 0x398, 32, [
      Field<"BB_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_PWM0", 0x39c, 32, [
      Field<"PWM0_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_TIMERGROUP", 0x3a0, 32, [
      Field<"TIMERGROUP_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_TIMERGROUP1", 0x3a4, 32, [
      Field<"TIMERGROUP1_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_SPI2", 0x3a8, 32, [
      Field<"SPI2_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_SPI3", 0x3ac, 32, [
      Field<"SPI3_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_APB_CTRL", 0x3b0, 32, [
      Field<"APBCTRL_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_I2C_EXT1", 0x3b4, 32, [
      Field<"I2CEXT1_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_SDIO_HOST", 0x3b8, 32, [
      Field<"SDIOHOST_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_EMAC", 0x3bc, 32, [
      Field<"EMAC_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_CAN", 0x3c0, 32, [
      Field<"CAN_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_PWM1", 0x3c4, 32, [
      Field<"PWM1_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_I2S1", 0x3c8, 32, [
      Field<"I2S1_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_UART2", 0x3cc, 32, [
      Field<"UART2_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_PWM2", 0x3d0, 32, [
      Field<"PWM2_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_PWM3", 0x3d4, 32, [
      Field<"PWM3_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_RWBT", 0x3d8, 32, [
      Field<"RWBT_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_BTMAC", 0x3dc, 32, [
      Field<"BTMAC_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_WIFIMAC", 0x3e0, 32, [
      Field<"WIFIMAC_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"AHBLITE_MPU_TABLE_PWR", 0x3e4, 32, [
      Field<"PWR_ACCESS_GRANT_CONFIG", 0, 6, ReadWrite>,
    ], "">,
    Register<"MEM_ACCESS_DBUG0", 0x3e8, 32, [
      Field<"PRO_ROM_MPU_AD", 0, 1, Read>,
      Field<"PRO_ROM_IA", 1, 1, Read>,
      Field<"APP_ROM_MPU_AD", 2, 1, Read>,
      Field<"APP_ROM_IA", 3, 1, Read>,
      Field<"SHARE_ROM_MPU_AD", 4, 2, Read>,
      Field<"SHARE_ROM_IA", 6, 4, Read>,
      Field<"INTERNAL_SRAM_MMU_AD", 10, 4, Read>,
      Field<"INTERNAL_SRAM_IA", 14, 12, Read>,
      Field<"INTERNAL_SRAM_MMU_MULTI_HIT", 26, 4, Read>,
    ], "">,
    Register<"MEM_ACCESS_DBUG1", 0x3ec, 32, [
      Field<"INTERNAL_SRAM_MMU_MISS", 0, 4, Read>,
      Field<"ARB_IA", 4, 2, Read>,
      Field<"PIDGEN_IA", 6, 2, Read>,
      Field<"AHB_ACCESS_DENY", 8, 1, Read>,
      Field<"AHBLITE_ACCESS_DENY", 9, 1, Read>,
      Field<"AHBLITE_IA", 10, 1, Read>,
    ], "">,
    Register<"PRO_DCACHE_DBUG0", 0x3f0, 32, [
      Field<"PRO_SLAVE_WDATA", 0, 1, ReadWrite>,
      Field<"PRO_CACHE_MMU_IA", 0, 1, Read>,
      Field<"PRO_CACHE_IA", 1, 6, Read>,
      Field<"PRO_CACHE_STATE", 7, 12, Read>,
      Field<"PRO_WR_BAK_TO_READ", 19, 1, Read>,
      Field<"PRO_TX_END", 20, 1, Read>,
      Field<"PRO_SLAVE_WR", 21, 1, Read>,
      Field<"PRO_SLAVE_WDATA_V", 22, 1, Read>,
      Field<"PRO_RX_END", 23, 1, Read>,
    ], "">,
    Register<"PRO_DCACHE_DBUG1", 0x3f4, 32, [
      Field<"PRO_CTAG_RAM_RDATA", 0, 32, Read>,
    ], "">,
    Register<"PRO_DCACHE_DBUG2", 0x3f8, 32, [
      Field<"PRO_CACHE_VADDR", 0, 27, Read>,
    ], "">,
    Register<"PRO_DCACHE_DBUG3", 0x3fc, 32, [
      Field<"PRO_MMU_RDATA", 0, 9, Read>,
      Field<"PRO_CPU_DISABLED_CACHE_IA", 9, 6, Read>,
      Field<"PRO_CPU_DISABLED_CACHE_IA_OPPOSITE", 9, 1, ReadWrite>,
      Field<"PRO_CPU_DISABLED_CACHE_IA_DRAM1", 10, 1, ReadWrite>,
      Field<"PRO_CPU_DISABLED_CACHE_IA_IROM0", 11, 1, ReadWrite>,
      Field<"PRO_CPU_DISABLED_CACHE_IA_IRAM1", 12, 1, ReadWrite>,
      Field<"PRO_CPU_DISABLED_CACHE_IA_IRAM0", 13, 1, ReadWrite>,
      Field<"PRO_CPU_DISABLED_CACHE_IA_DROM0", 14, 1, ReadWrite>,
      Field<"PRO_CACHE_IRAM0_PID_ERROR", 15, 1, Read>,
    ], "">,
    Register<"PRO_DCACHE_DBUG4", 0x400, 32, [
      Field<"PRO_DRAM1ADDR0_IA", 0, 20, Read>,
    ], "">,
    Register<"PRO_DCACHE_DBUG5", 0x404, 32, [
      Field<"PRO_DROM0ADDR0_IA", 0, 20, Read>,
    ], "">,
    Register<"PRO_DCACHE_DBUG6", 0x408, 32, [
      Field<"PRO_IRAM0ADDR_IA", 0, 20, Read>,
    ], "">,
    Register<"PRO_DCACHE_DBUG7", 0x40c, 32, [
      Field<"PRO_IRAM1ADDR_IA", 0, 20, Read>,
    ], "">,
    Register<"PRO_DCACHE_DBUG8", 0x410, 32, [
      Field<"PRO_IROM0ADDR_IA", 0, 20, Read>,
    ], "">,
    Register<"PRO_DCACHE_DBUG9", 0x414, 32, [
      Field<"PRO_OPSDRAMADDR_IA", 0, 20, Read>,
    ], "">,
    Register<"APP_DCACHE_DBUG0", 0x418, 32, [
      Field<"APP_SLAVE_WDATA", 0, 1, ReadWrite>,
      Field<"APP_CACHE_MMU_IA", 0, 1, Read>,
      Field<"APP_CACHE_IA", 1, 6, Read>,
      Field<"APP_CACHE_STATE", 7, 12, Read>,
      Field<"APP_WR_BAK_TO_READ", 19, 1, Read>,
      Field<"APP_TX_END", 20, 1, Read>,
      Field<"APP_SLAVE_WR", 21, 1, Read>,
      Field<"APP_SLAVE_WDATA_V", 22, 1, Read>,
      Field<"APP_RX_END", 23, 1, Read>,
    ], "">,
    Register<"APP_DCACHE_DBUG1", 0x41c, 32, [
      Field<"APP_CTAG_RAM_RDATA", 0, 32, Read>,
    ], "">,
    Register<"APP_DCACHE_DBUG2", 0x420, 32, [
      Field<"APP_CACHE_VADDR", 0, 27, Read>,
    ], "">,
    Register<"APP_DCACHE_DBUG3", 0x424, 32, [
      Field<"APP_MMU_RDATA", 0, 9, Read>,
      Field<"APP_CPU_DISABLED_CACHE_IA", 9, 6, Read>,
      Field<"APP_CPU_DISABLED_CACHE_IA_OPPOSITE", 9, 1, ReadWrite>,
      Field<"APP_CPU_DISABLED_CACHE_IA_DRAM1", 10, 1, ReadWrite>,
      Field<"APP_CPU_DISABLED_CACHE_IA_IROM0", 11, 1, ReadWrite>,
      Field<"APP_CPU_DISABLED_CACHE_IA_IRAM1", 12, 1, ReadWrite>,
      Field<"APP_CPU_DISABLED_CACHE_IA_IRAM0", 13, 1, ReadWrite>,
      Field<"APP_CPU_DISABLED_CACHE_IA_DROM0", 14, 1, ReadWrite>,
      Field<"APP_CACHE_IRAM0_PID_ERROR", 15, 1, Read>,
    ], "">,
    Register<"APP_DCACHE_DBUG4", 0x428, 32, [
      Field<"APP_DRAM1ADDR0_IA", 0, 20, Read>,
    ], "">,
    Register<"APP_DCACHE_DBUG5", 0x42c, 32, [
      Field<"APP_DROM0ADDR0_IA", 0, 20, Read>,
    ], "">,
    Register<"APP_DCACHE_DBUG6", 0x430, 32, [
      Field<"APP_IRAM0ADDR_IA", 0, 20, Read>,
    ], "">,
    Register<"APP_DCACHE_DBUG7", 0x434, 32, [
      Field<"APP_IRAM1ADDR_IA", 0, 20, Read>,
    ], "">,
    Register<"APP_DCACHE_DBUG8", 0x438, 32, [
      Field<"APP_IROM0ADDR_IA", 0, 20, Read>,
    ], "">,
    Register<"APP_DCACHE_DBUG9", 0x43c, 32, [
      Field<"APP_OPSDRAMADDR_IA", 0, 20, Read>,
    ], "">,
    Register<"PRO_CPU_RECORD_CTRL", 0x440, 32, [
      Field<"PRO_CPU_RECORD_ENABLE", 0, 1, ReadWrite>,
      Field<"PRO_CPU_RECORD_DISABLE", 4, 1, ReadWrite>,
      Field<"PRO_CPU_PDEBUG_ENABLE", 8, 1, ReadWrite>,
    ], "">,
    Register<"PRO_CPU_RECORD_STATUS", 0x444, 32, [
      Field<"PRO_CPU_RECORDING", 0, 1, Read>,
    ], "">,
    Register<"PRO_CPU_RECORD_PID", 0x448, 32, [
      Field<"RECORD_PRO_PID", 0, 3, Read>,
    ], "">,
    Register<"PRO_CPU_RECORD_PDEBUGINST", 0x44c, 32, [
      Field<"RECORD_PRO_PDEBUGINST", 0, 32, Read>,
      Field<"RECORD_PDEBUGINST_SZ", 0, 8, ReadWrite>,
      Field<"RECORD_PDEBUGINST_ISRC", 12, 3, ReadWrite>,
      Field<"RECORD_PDEBUGINST_LOOP_REP", 20, 1, ReadWrite>,
      Field<"RECORD_PDEBUGINST_LOOP", 21, 1, ReadWrite>,
      Field<"RECORD_PDEBUGINST_CINTL", 24, 4, ReadWrite>,
    ], "">,
    Register<"PRO_CPU_RECORD_PDEBUGSTATUS", 0x450, 32, [
      Field<"RECORD_PRO_PDEBUGSTATUS", 0, 8, Read>,
      Field<"RECORD_PDEBUGSTATUS_BBCAUSE", 0, 6, ReadWrite>,
      Field<"RECORD_PDEBUGSTATUS_INSNTYPE", 0, 6, ReadWrite>,
    ], "">,
    Register<"PRO_CPU_RECORD_PDEBUGDATA", 0x454, 32, [
      Field<"RECORD_PRO_PDEBUGDATA", 0, 32, Read>,
      Field<"RECORD_PDEBUGDATA_DEP_OTHER", 0, 1, ReadWrite>,
      Field<"RECORD_PDEBUGDATA_EXCVEC", 0, 5, ReadWrite>,
      Field<"RECORD_PDEBUGDATA_INSNTYPE_SR", 0, 8, ReadWrite>,
      Field<"RECORD_PDEBUGDATA_INSNTYPE_RER", 0, 1, ReadWrite>,
      Field<"RECORD_PDEBUGDATA_STALL_BUFF", 1, 1, ReadWrite>,
      Field<"RECORD_PDEBUGDATA_INSNTYPE_WER", 1, 1, ReadWrite>,
      Field<"RECORD_PDEBUGDATA_STALL_BUFFCONFL", 2, 1, ReadWrite>,
      Field<"RECORD_PDEBUGDATA_INSNTYPE_ER", 2, 12, ReadWrite>,
      Field<"RECORD_PDEBUGDATA_STALL_DCM", 3, 1, ReadWrite>,
      Field<"RECORD_PDEBUGDATA_STALL_LSU", 4, 1, ReadWrite>,
      Field<"RECORD_PDEBUGDATA_STALL_ICM", 6, 1, ReadWrite>,
      Field<"RECORD_PDEBUGDATA_STALL_IRAMBUSY", 7, 1, ReadWrite>,
      Field<"RECORD_PDEBUGDATA_DEP_LSU", 8, 1, ReadWrite>,
      Field<"RECORD_PDEBUGDATA_STALL_IPIF", 8, 1, ReadWrite>,
      Field<"RECORD_PDEBUGDATA_INSNTYPE_RSR", 8, 1, ReadWrite>,
      Field<"RECORD_PDEBUGDATA_STALL_TIE", 9, 1, ReadWrite>,
      Field<"RECORD_PDEBUGDATA_INSNTYPE_WSR", 9, 1, ReadWrite>,
      Field<"RECORD_PDEBUGDATA_STALL_RUN", 10, 1, ReadWrite>,
      Field<"RECORD_PDEBUGDATA_INSNTYPE_XSR", 10, 1, ReadWrite>,
      Field<"RECORD_PDEBUGDATA_DEP_STR", 11, 1, ReadWrite>,
      Field<"RECORD_PDEBUGDATA_DEP", 12, 1, ReadWrite>,
      Field<"RECORD_PDEBUGDATA_STALL_BPIFETCH", 12, 1, ReadWrite>,
      Field<"RECORD_PDEBUGDATA_STALL_L32R", 13, 1, ReadWrite>,
      Field<"RECORD_PDEBUGDATA_STALL_LSPROC", 14, 1, ReadWrite>,
      Field<"RECORD_PDEBUGDATA_STALL_BPLOAD", 15, 1, ReadWrite>,
      Field<"RECORD_PDEBUGDATA_DEP_MEMW", 16, 1, ReadWrite>,
      Field<"RECORD_PDEBUGDATA_EXCCAUSE", 16, 6, ReadWrite>,
      Field<"RECORD_PDEBUGDATA_STALL_BANKCONFL", 16, 1, ReadWrite>,
      Field<"RECORD_PDEBUGDATA_DEP_HALT", 17, 1, ReadWrite>,
      Field<"RECORD_PDEBUGDATA_STALL_ITERMUL", 18, 1, ReadWrite>,
      Field<"RECORD_PDEBUGDATA_STALL_ITERDIV", 19, 1, ReadWrite>,
    ], "">,
    Register<"PRO_CPU_RECORD_PDEBUGPC", 0x458, 32, [
      Field<"RECORD_PRO_PDEBUGPC", 0, 32, Read>,
    ], "">,
    Register<"PRO_CPU_RECORD_PDEBUGLS0STAT", 0x45c, 32, [
      Field<"RECORD_PRO_PDEBUGLS0STAT", 0, 32, Read>,
      Field<"RECORD_PDEBUGLS0STAT_TYPE", 0, 4, ReadWrite>,
      Field<"RECORD_PDEBUGLS0STAT_SZ", 4, 4, ReadWrite>,
      Field<"RECORD_PDEBUGLS0STAT_DTLBM", 8, 1, ReadWrite>,
      Field<"RECORD_PDEBUGLS0STAT_DCM", 9, 1, ReadWrite>,
      Field<"RECORD_PDEBUGLS0STAT_DCH", 10, 1, ReadWrite>,
      Field<"RECORD_PDEBUGLS0STAT_UC", 12, 1, ReadWrite>,
      Field<"RECORD_PDEBUGLS0STAT_WB", 13, 1, ReadWrite>,
      Field<"RECORD_PDEBUGLS0STAT_COH", 16, 1, ReadWrite>,
      Field<"RECORD_PDEBUGLS0STAT_STCOH", 17, 2, ReadWrite>,
      Field<"RECORD_PDEBUGLS0STAT_TGT", 20, 4, ReadWrite>,
    ], "">,
    Register<"PRO_CPU_RECORD_PDEBUGLS0ADDR", 0x460, 32, [
      Field<"RECORD_PRO_PDEBUGLS0ADDR", 0, 32, Read>,
    ], "">,
    Register<"PRO_CPU_RECORD_PDEBUGLS0DATA", 0x464, 32, [
      Field<"RECORD_PRO_PDEBUGLS0DATA", 0, 32, Read>,
    ], "">,
    Register<"APP_CPU_RECORD_CTRL", 0x468, 32, [
      Field<"APP_CPU_RECORD_ENABLE", 0, 1, ReadWrite>,
      Field<"APP_CPU_RECORD_DISABLE", 4, 1, ReadWrite>,
      Field<"APP_CPU_PDEBUG_ENABLE", 8, 1, ReadWrite>,
    ], "">,
    Register<"APP_CPU_RECORD_STATUS", 0x46c, 32, [
      Field<"APP_CPU_RECORDING", 0, 1, Read>,
    ], "">,
    Register<"APP_CPU_RECORD_PID", 0x470, 32, [
      Field<"RECORD_APP_PID", 0, 3, Read>,
    ], "">,
    Register<"APP_CPU_RECORD_PDEBUGINST", 0x474, 32, [
      Field<"RECORD_APP_PDEBUGINST", 0, 32, Read>,
    ], "">,
    Register<"APP_CPU_RECORD_PDEBUGSTATUS", 0x478, 32, [
      Field<"RECORD_APP_PDEBUGSTATUS", 0, 8, Read>,
    ], "">,
    Register<"APP_CPU_RECORD_PDEBUGDATA", 0x47c, 32, [
      Field<"RECORD_APP_PDEBUGDATA", 0, 32, Read>,
    ], "">,
    Register<"APP_CPU_RECORD_PDEBUGPC", 0x480, 32, [
      Field<"RECORD_APP_PDEBUGPC", 0, 32, Read>,
    ], "">,
    Register<"APP_CPU_RECORD_PDEBUGLS0STAT", 0x484, 32, [
      Field<"RECORD_APP_PDEBUGLS0STAT", 0, 32, Read>,
    ], "">,
    Register<"APP_CPU_RECORD_PDEBUGLS0ADDR", 0x488, 32, [
      Field<"RECORD_APP_PDEBUGLS0ADDR", 0, 32, Read>,
    ], "">,
    Register<"APP_CPU_RECORD_PDEBUGLS0DATA", 0x48c, 32, [
      Field<"RECORD_APP_PDEBUGLS0DATA", 0, 32, Read>,
    ], "">,
    Register<"RSA_PD_CTRL", 0x490, 32, [
      Field<"RSA_PD", 0, 1, ReadWrite>,
    ], "">,
    Register<"ROM_MPU_TABLE0", 0x494, 32, [
      Field<"ROM_MPU_TABLE0", 0, 2, ReadWrite>,
    ], "">,
    Register<"ROM_MPU_TABLE1", 0x498, 32, [
      Field<"ROM_MPU_TABLE1", 0, 2, ReadWrite>,
    ], "">,
    Register<"ROM_MPU_TABLE2", 0x49c, 32, [
      Field<"ROM_MPU_TABLE2", 0, 2, ReadWrite>,
    ], "">,
    Register<"ROM_MPU_TABLE3", 0x4a0, 32, [
      Field<"ROM_MPU_TABLE3", 0, 2, ReadWrite>,
    ], "">,
    Register<"SHROM_MPU_TABLE0", 0x4a4, 32, [
      Field<"SHROM_MPU_TABLE0", 0, 2, ReadWrite>,
    ], "">,
    Register<"SHROM_MPU_TABLE1", 0x4a8, 32, [
      Field<"SHROM_MPU_TABLE1", 0, 2, ReadWrite>,
    ], "">,
    Register<"SHROM_MPU_TABLE2", 0x4ac, 32, [
      Field<"SHROM_MPU_TABLE2", 0, 2, ReadWrite>,
    ], "">,
    Register<"SHROM_MPU_TABLE3", 0x4b0, 32, [
      Field<"SHROM_MPU_TABLE3", 0, 2, ReadWrite>,
    ], "">,
    Register<"SHROM_MPU_TABLE4", 0x4b4, 32, [
      Field<"SHROM_MPU_TABLE4", 0, 2, ReadWrite>,
    ], "">,
    Register<"SHROM_MPU_TABLE5", 0x4b8, 32, [
      Field<"SHROM_MPU_TABLE5", 0, 2, ReadWrite>,
    ], "">,
    Register<"SHROM_MPU_TABLE6", 0x4bc, 32, [
      Field<"SHROM_MPU_TABLE6", 0, 2, ReadWrite>,
    ], "">,
    Register<"SHROM_MPU_TABLE7", 0x4c0, 32, [
      Field<"SHROM_MPU_TABLE7", 0, 2, ReadWrite>,
    ], "">,
    Register<"SHROM_MPU_TABLE8", 0x4c4, 32, [
      Field<"SHROM_MPU_TABLE8", 0, 2, ReadWrite>,
    ], "">,
    Register<"SHROM_MPU_TABLE9", 0x4c8, 32, [
      Field<"SHROM_MPU_TABLE9", 0, 2, ReadWrite>,
    ], "">,
    Register<"SHROM_MPU_TABLE10", 0x4cc, 32, [
      Field<"SHROM_MPU_TABLE10", 0, 2, ReadWrite>,
    ], "">,
    Register<"SHROM_MPU_TABLE11", 0x4d0, 32, [
      Field<"SHROM_MPU_TABLE11", 0, 2, ReadWrite>,
    ], "">,
    Register<"SHROM_MPU_TABLE12", 0x4d4, 32, [
      Field<"SHROM_MPU_TABLE12", 0, 2, ReadWrite>,
    ], "">,
    Register<"SHROM_MPU_TABLE13", 0x4d8, 32, [
      Field<"SHROM_MPU_TABLE13", 0, 2, ReadWrite>,
    ], "">,
    Register<"SHROM_MPU_TABLE14", 0x4dc, 32, [
      Field<"SHROM_MPU_TABLE14", 0, 2, ReadWrite>,
    ], "">,
    Register<"SHROM_MPU_TABLE15", 0x4e0, 32, [
      Field<"SHROM_MPU_TABLE15", 0, 2, ReadWrite>,
    ], "">,
    Register<"SHROM_MPU_TABLE16", 0x4e4, 32, [
      Field<"SHROM_MPU_TABLE16", 0, 2, ReadWrite>,
    ], "">,
    Register<"SHROM_MPU_TABLE17", 0x4e8, 32, [
      Field<"SHROM_MPU_TABLE17", 0, 2, ReadWrite>,
    ], "">,
    Register<"SHROM_MPU_TABLE18", 0x4ec, 32, [
      Field<"SHROM_MPU_TABLE18", 0, 2, ReadWrite>,
    ], "">,
    Register<"SHROM_MPU_TABLE19", 0x4f0, 32, [
      Field<"SHROM_MPU_TABLE19", 0, 2, ReadWrite>,
    ], "">,
    Register<"SHROM_MPU_TABLE20", 0x4f4, 32, [
      Field<"SHROM_MPU_TABLE20", 0, 2, ReadWrite>,
    ], "">,
    Register<"SHROM_MPU_TABLE21", 0x4f8, 32, [
      Field<"SHROM_MPU_TABLE21", 0, 2, ReadWrite>,
    ], "">,
    Register<"SHROM_MPU_TABLE22", 0x4fc, 32, [
      Field<"SHROM_MPU_TABLE22", 0, 2, ReadWrite>,
    ], "">,
    Register<"SHROM_MPU_TABLE23", 0x500, 32, [
      Field<"SHROM_MPU_TABLE23", 0, 2, ReadWrite>,
    ], "">,
    Register<"IMMU_TABLE0", 0x504, 32, [
      Field<"IMMU_TABLE0", 0, 7, ReadWrite>,
    ], "">,
    Register<"IMMU_TABLE1", 0x508, 32, [
      Field<"IMMU_TABLE1", 0, 7, ReadWrite>,
    ], "">,
    Register<"IMMU_TABLE2", 0x50c, 32, [
      Field<"IMMU_TABLE2", 0, 7, ReadWrite>,
    ], "">,
    Register<"IMMU_TABLE3", 0x510, 32, [
      Field<"IMMU_TABLE3", 0, 7, ReadWrite>,
    ], "">,
    Register<"IMMU_TABLE4", 0x514, 32, [
      Field<"IMMU_TABLE4", 0, 7, ReadWrite>,
    ], "">,
    Register<"IMMU_TABLE5", 0x518, 32, [
      Field<"IMMU_TABLE5", 0, 7, ReadWrite>,
    ], "">,
    Register<"IMMU_TABLE6", 0x51c, 32, [
      Field<"IMMU_TABLE6", 0, 7, ReadWrite>,
    ], "">,
    Register<"IMMU_TABLE7", 0x520, 32, [
      Field<"IMMU_TABLE7", 0, 7, ReadWrite>,
    ], "">,
    Register<"IMMU_TABLE8", 0x524, 32, [
      Field<"IMMU_TABLE8", 0, 7, ReadWrite>,
    ], "">,
    Register<"IMMU_TABLE9", 0x528, 32, [
      Field<"IMMU_TABLE9", 0, 7, ReadWrite>,
    ], "">,
    Register<"IMMU_TABLE10", 0x52c, 32, [
      Field<"IMMU_TABLE10", 0, 7, ReadWrite>,
    ], "">,
    Register<"IMMU_TABLE11", 0x530, 32, [
      Field<"IMMU_TABLE11", 0, 7, ReadWrite>,
    ], "">,
    Register<"IMMU_TABLE12", 0x534, 32, [
      Field<"IMMU_TABLE12", 0, 7, ReadWrite>,
    ], "">,
    Register<"IMMU_TABLE13", 0x538, 32, [
      Field<"IMMU_TABLE13", 0, 7, ReadWrite>,
    ], "">,
    Register<"IMMU_TABLE14", 0x53c, 32, [
      Field<"IMMU_TABLE14", 0, 7, ReadWrite>,
    ], "">,
    Register<"IMMU_TABLE15", 0x540, 32, [
      Field<"IMMU_TABLE15", 0, 7, ReadWrite>,
    ], "">,
    Register<"DMMU_TABLE0", 0x544, 32, [
      Field<"DMMU_TABLE0", 0, 7, ReadWrite>,
    ], "">,
    Register<"DMMU_TABLE1", 0x548, 32, [
      Field<"DMMU_TABLE1", 0, 7, ReadWrite>,
    ], "">,
    Register<"DMMU_TABLE2", 0x54c, 32, [
      Field<"DMMU_TABLE2", 0, 7, ReadWrite>,
    ], "">,
    Register<"DMMU_TABLE3", 0x550, 32, [
      Field<"DMMU_TABLE3", 0, 7, ReadWrite>,
    ], "">,
    Register<"DMMU_TABLE4", 0x554, 32, [
      Field<"DMMU_TABLE4", 0, 7, ReadWrite>,
    ], "">,
    Register<"DMMU_TABLE5", 0x558, 32, [
      Field<"DMMU_TABLE5", 0, 7, ReadWrite>,
    ], "">,
    Register<"DMMU_TABLE6", 0x55c, 32, [
      Field<"DMMU_TABLE6", 0, 7, ReadWrite>,
    ], "">,
    Register<"DMMU_TABLE7", 0x560, 32, [
      Field<"DMMU_TABLE7", 0, 7, ReadWrite>,
    ], "">,
    Register<"DMMU_TABLE8", 0x564, 32, [
      Field<"DMMU_TABLE8", 0, 7, ReadWrite>,
    ], "">,
    Register<"DMMU_TABLE9", 0x568, 32, [
      Field<"DMMU_TABLE9", 0, 7, ReadWrite>,
    ], "">,
    Register<"DMMU_TABLE10", 0x56c, 32, [
      Field<"DMMU_TABLE10", 0, 7, ReadWrite>,
    ], "">,
    Register<"DMMU_TABLE11", 0x570, 32, [
      Field<"DMMU_TABLE11", 0, 7, ReadWrite>,
    ], "">,
    Register<"DMMU_TABLE12", 0x574, 32, [
      Field<"DMMU_TABLE12", 0, 7, ReadWrite>,
    ], "">,
    Register<"DMMU_TABLE13", 0x578, 32, [
      Field<"DMMU_TABLE13", 0, 7, ReadWrite>,
    ], "">,
    Register<"DMMU_TABLE14", 0x57c, 32, [
      Field<"DMMU_TABLE14", 0, 7, ReadWrite>,
    ], "">,
    Register<"DMMU_TABLE15", 0x580, 32, [
      Field<"DMMU_TABLE15", 0, 7, ReadWrite>,
    ], "">,
    Register<"PRO_INTRUSION_CTRL", 0x584, 32, [
      Field<"PRO_INTRUSION_RECORD_RESET_N", 0, 1, ReadWrite>,
    ], "">,
    Register<"PRO_INTRUSION_STATUS", 0x588, 32, [
      Field<"PRO_INTRUSION_RECORD", 0, 4, Read>,
    ], "">,
    Register<"APP_INTRUSION_CTRL", 0x58c, 32, [
      Field<"APP_INTRUSION_RECORD_RESET_N", 0, 1, ReadWrite>,
    ], "">,
    Register<"APP_INTRUSION_STATUS", 0x590, 32, [
      Field<"APP_INTRUSION_RECORD", 0, 4, Read>,
    ], "">,
    Register<"FRONT_END_MEM_PD", 0x594, 32, [
      Field<"AGC_MEM_FORCE_PU", 0, 1, ReadWrite>,
      Field<"AGC_MEM_FORCE_PD", 1, 1, ReadWrite>,
      Field<"PBUS_MEM_FORCE_PU", 2, 1, ReadWrite>,
      Field<"PBUS_MEM_FORCE_PD", 3, 1, ReadWrite>,
    ], "">,
    Register<"MMU_IA_INT_EN", 0x598, 32, [
      Field<"MMU_IA_INT_EN", 0, 24, ReadWrite>,
    ], "">,
    Register<"MPU_IA_INT_EN", 0x59c, 32, [
      Field<"MPU_IA_INT_EN", 0, 17, ReadWrite>,
    ], "">,
    Register<"CACHE_IA_INT_EN", 0x5a0, 32, [
      Field<"CACHE_IA_INT_EN", 0, 28, ReadWrite, "Interrupt enable bits for various invalid cache access reasons">,
      Field<"CACHE_IA_INT_APP_DROM0", 0, 1, ReadWrite, "APP CPU invalid access to DROM0 when cache is disabled">,
      Field<"CACHE_IA_INT_APP_IRAM0", 1, 1, ReadWrite, "APP CPU invalid access to IRAM0 when cache is disabled">,
      Field<"CACHE_IA_INT_APP_IRAM1", 2, 1, ReadWrite, "APP CPU invalid access to IRAM1 when cache is disabled">,
      Field<"CACHE_IA_INT_APP_IROM0", 3, 1, ReadWrite, "APP CPU invalid access to IROM0 when cache is disabled">,
      Field<"CACHE_IA_INT_APP_DRAM1", 4, 1, ReadWrite, "APP CPU invalid access to DRAM1 when cache is disabled">,
      Field<"CACHE_IA_INT_APP_OPPOSITE", 5, 1, ReadWrite, "APP CPU invalid access to APP CPU cache when cache disabled">,
      Field<"CACHE_IA_INT_PRO_DROM0", 14, 1, ReadWrite, "PRO CPU invalid access to DROM0 when cache is disabled">,
      Field<"CACHE_IA_INT_PRO_IRAM0", 15, 1, ReadWrite, "PRO CPU invalid access to IRAM0 when cache is disabled">,
      Field<"CACHE_IA_INT_PRO_IRAM1", 16, 1, ReadWrite, "PRO CPU invalid access to IRAM1 when cache is disabled">,
      Field<"CACHE_IA_INT_PRO_IROM0", 17, 1, ReadWrite, "PRO CPU invalid access to IROM0 when cache is disabled">,
      Field<"CACHE_IA_INT_PRO_DRAM1", 18, 1, ReadWrite, "PRO CPU invalid access to DRAM1 when cache is disabled">,
      Field<"CACHE_IA_INT_PRO_OPPOSITE", 19, 1, ReadWrite, "PRO CPU invalid access to APP CPU cache when cache disabled">,
    ], "">,
    Register<"SECURE_BOOT_CTRL", 0x5a4, 32, [
      Field<"SW_BOOTLOADER_SEL", 0, 1, ReadWrite>,
    ], "">,
    Register<"SPI_DMA_CHAN_SEL", 0x5a8, 32, [
      Field<"SPI1_DMA_CHAN_SEL", 0, 2, ReadWrite>,
      Field<"SPI2_DMA_CHAN_SEL", 2, 2, ReadWrite>,
      Field<"SPI3_DMA_CHAN_SEL", 4, 2, ReadWrite>,
    ], "">,
    Register<"PRO_VECBASE_CTRL", 0x5ac, 32, [
      Field<"PRO_OUT_VECBASE_SEL", 0, 2, ReadWrite>,
    ], "">,
    Register<"PRO_VECBASE_SET", 0x5b0, 32, [
      Field<"PRO_OUT_VECBASE", 0, 22, ReadWrite>,
    ], "">,
    Register<"APP_VECBASE_CTRL", 0x5b4, 32, [
      Field<"APP_OUT_VECBASE_SEL", 0, 2, ReadWrite>,
    ], "">,
    Register<"APP_VECBASE_SET", 0x5b8, 32, [
      Field<"APP_OUT_VECBASE", 0, 22, ReadWrite>,
    ], "">,
    Register<"DATE", 0xffc, 32, [
      Field<"DATE", 0, 28, ReadWrite>,
    ], "">,
  ];
}

class DPORTInstance<string Name, int Base> : PeripheralInstance<Name, Base, DPORTPeripheral>;
def DPORT : DPORTInstance<"DPORT", 0x3ff00000>;

#endif // _PERIPHERALS_DPORT_TD
